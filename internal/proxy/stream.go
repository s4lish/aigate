package proxy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"aigate/internal/config"
)

type sseReader struct {
	br *bufio.Reader
}

func newSSEReader(r io.Reader) *sseReader {
	return &sseReader{br: bufio.NewReaderSize(r, 64*1024)}
}

func (s *sseReader) next() (event, data string, err error) {
	var ev string
	var dataLines []string
	for {
		line, readErr := s.br.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case line == "":
				if len(dataLines) > 0 {
					return ev, strings.Join(dataLines, "\n"), nil
				}
				ev = ""
			case strings.HasPrefix(line, "event:"):
				ev = strings.TrimSpace(line[len("event:"):])
			case strings.HasPrefix(line, "data:"):
				d := strings.TrimPrefix(line[len("data:"):], " ")
				dataLines = append(dataLines, d)
			}
		}
		if readErr != nil {
			if len(dataLines) > 0 {
				return ev, strings.Join(dataLines, "\n"), nil
			}
			return "", "", readErr
		}
	}
}

type sseWriter struct {
	w http.ResponseWriter
	f http.Flusher
}

func newSSEWriter(w http.ResponseWriter) *sseWriter {
	f, _ := w.(http.Flusher)
	return &sseWriter{w: w, f: f}
}

func (s *sseWriter) event(name string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if name != "" {
		if _, err := fmt.Fprintf(s.w, "event: %s\n", name); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", b); err != nil {
		return err
	}
	if s.f != nil {
		s.f.Flush()
	}
	return nil
}

func (s *sseWriter) data(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", b); err != nil {
		return err
	}
	if s.f != nil {
		s.f.Flush()
	}
	return nil
}

func (s *sseWriter) raw(line string) error {
	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", line); err != nil {
		return err
	}
	if s.f != nil {
		s.f.Flush()
	}
	return nil
}

type oaiStreamChunk struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Role             string          `json:"role"`
			Content          json.RawMessage `json:"content"`
			ReasoningContent string          `json:"reasoning_content"`
			Reasoning        string          `json:"reasoning"`
			ToolCalls        []OAIToolCall   `json:"tool_calls"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *OAIUsage       `json:"usage"`
	Error json.RawMessage `json:"error"`
}

type oaiToolBlock struct {
	oaiIdx  int
	idx     int
	id      string
	name    string
	started bool
	closed  bool
	pending strings.Builder
}

type oaiToAnthStream struct {
	sw        *sseWriter
	model     string
	msgID     string
	nextIdx   int
	textIdx   int
	thinkIdx  int
	tools     map[int]*oaiToolBlock
	toolOrder []*oaiToolBlock
	finish    string
}

func streamOpenAIToAnthropic(w http.ResponseWriter, r io.Reader, requestedModel string) (Usage, error) {
	sw := newSSEWriter(w)
	rd := newSSEReader(r)
	st := &oaiToAnthStream{
		sw:       sw,
		model:    requestedModel,
		msgID:    "msg_" + config.RandomHex(12),
		textIdx:  -1,
		thinkIdx: -1,
		tools:    map[int]*oaiToolBlock{},
	}
	if err := sw.event("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id":            st.msgID,
			"type":          "message",
			"role":          "assistant",
			"model":         requestedModel,
			"content":       []any{},
			"stop_reason":   nil,
			"stop_sequence": nil,
			"usage":         map[string]any{"input_tokens": 0, "output_tokens": 0},
		},
	}); err != nil {
		return Usage{}, err
	}

	var usage Usage
	for {
		_, data, err := rd.next()
		if err != nil {
			if err == io.EOF {
				break
			}
			_ = sw.event("error", map[string]any{
				"type":  "error",
				"error": map[string]any{"type": "api_error", "message": "upstream stream interrupted"},
			})
			return usage, fmt.Errorf("read upstream stream: %w", err)
		}
		data = strings.TrimSpace(data)
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			break
		}
		var chunk oaiStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Error) > 0 && strings.TrimSpace(string(chunk.Error)) != "null" {
			msg := extractErrorMessage(chunk.Error)
			if msg == "" {
				msg = "upstream stream error"
			}
			_ = sw.event("error", map[string]any{
				"type":  "error",
				"error": map[string]any{"type": "api_error", "message": msg},
			})
			return usage, fmt.Errorf("%s", msg)
		}
		if chunk.Usage != nil {
			usage.InputTokens = chunk.Usage.PromptTokens
			usage.OutputTokens = chunk.Usage.CompletionTokens
		}
		for _, ch := range chunk.Choices {
			if ch.Index != 0 {
				continue
			}
			reasoning := ch.Delta.ReasoningContent
			if reasoning == "" {
				reasoning = ch.Delta.Reasoning
			}
			if reasoning != "" {
				if err := st.ensureThinking(); err != nil {
					return usage, err
				}
				if err := sw.event("content_block_delta", map[string]any{
					"type":  "content_block_delta",
					"index": st.thinkIdx,
					"delta": map[string]any{"type": "thinking_delta", "thinking": reasoning},
				}); err != nil {
					return usage, err
				}
			}
			if text := contentToText(ch.Delta.Content); text != "" {
				if err := st.ensureText(); err != nil {
					return usage, err
				}
				if err := sw.event("content_block_delta", map[string]any{
					"type":  "content_block_delta",
					"index": st.textIdx,
					"delta": map[string]any{"type": "text_delta", "text": text},
				}); err != nil {
					return usage, err
				}
			}
			for _, tc := range ch.Delta.ToolCalls {
				if err := st.handleToolCall(tc); err != nil {
					return usage, err
				}
			}
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				st.finish = *ch.FinishReason
			}
		}
	}

	// Any tool call that never received a name/id still becomes a valid block.
	for _, ts := range st.toolOrder {
		if !ts.started {
			if ts.name == "" {
				ts.name = "tool"
			}
			if err := st.startTool(ts); err != nil {
				return usage, err
			}
		}
	}
	if st.textIdx >= 0 {
		if err := st.closeBlock(st.textIdx); err != nil {
			return usage, err
		}
		st.textIdx = -1
	}
	if err := st.closeThinking(); err != nil {
		return usage, err
	}
	for _, ts := range st.toolOrder {
		if ts.started && !ts.closed {
			if err := st.closeBlock(ts.idx); err != nil {
				return usage, err
			}
			ts.closed = true
		}
	}
	stopReason := mapOpenAIFinishToAnthropic(st.finish, len(st.toolOrder) > 0)
	if err := sw.event("message_delta", map[string]any{
		"type":  "message_delta",
		"delta": map[string]any{"stop_reason": stopReason, "stop_sequence": nil},
		"usage": map[string]any{"input_tokens": usage.InputTokens, "output_tokens": usage.OutputTokens},
	}); err != nil {
		return usage, err
	}
	if err := sw.event("message_stop", map[string]any{"type": "message_stop"}); err != nil {
		return usage, err
	}
	return usage, nil
}

func (st *oaiToAnthStream) closeBlock(idx int) error {
	return st.sw.event("content_block_stop", map[string]any{"type": "content_block_stop", "index": idx})
}

func (st *oaiToAnthStream) closeThinking() error {
	if st.thinkIdx < 0 {
		return nil
	}
	if err := st.sw.event("content_block_delta", map[string]any{
		"type":  "content_block_delta",
		"index": st.thinkIdx,
		"delta": map[string]any{"type": "signature_delta", "signature": "aigate"},
	}); err != nil {
		return err
	}
	if err := st.closeBlock(st.thinkIdx); err != nil {
		return err
	}
	st.thinkIdx = -1
	return nil
}

func (st *oaiToAnthStream) closeTools() error {
	for _, ts := range st.toolOrder {
		if ts.started && !ts.closed {
			if err := st.closeBlock(ts.idx); err != nil {
				return err
			}
			ts.closed = true
		}
	}
	return nil
}

func (st *oaiToAnthStream) ensureThinking() error {
	if st.thinkIdx >= 0 {
		return nil
	}
	if st.textIdx >= 0 {
		if err := st.closeBlock(st.textIdx); err != nil {
			return err
		}
		st.textIdx = -1
	}
	if err := st.closeTools(); err != nil {
		return err
	}
	st.thinkIdx = st.nextIdx
	st.nextIdx++
	return st.sw.event("content_block_start", map[string]any{
		"type":          "content_block_start",
		"index":         st.thinkIdx,
		"content_block": map[string]any{"type": "thinking", "thinking": ""},
	})
}

func (st *oaiToAnthStream) ensureText() error {
	if st.textIdx >= 0 {
		return nil
	}
	if err := st.closeThinking(); err != nil {
		return err
	}
	if err := st.closeTools(); err != nil {
		return err
	}
	st.textIdx = st.nextIdx
	st.nextIdx++
	return st.sw.event("content_block_start", map[string]any{
		"type":          "content_block_start",
		"index":         st.textIdx,
		"content_block": map[string]any{"type": "text", "text": ""},
	})
}

func (st *oaiToAnthStream) startTool(ts *oaiToolBlock) error {
	if st.textIdx >= 0 {
		if err := st.closeBlock(st.textIdx); err != nil {
			return err
		}
		st.textIdx = -1
	}
	if err := st.closeThinking(); err != nil {
		return err
	}
	if ts.id == "" {
		ts.id = "toolu_" + config.RandomHex(12)
	}
	ts.idx = st.nextIdx
	st.nextIdx++
	if err := st.sw.event("content_block_start", map[string]any{
		"type":  "content_block_start",
		"index": ts.idx,
		"content_block": map[string]any{
			"type":  "tool_use",
			"id":    ts.id,
			"name":  ts.name,
			"input": map[string]any{},
		},
	}); err != nil {
		return err
	}
	ts.started = true
	if ts.pending.Len() > 0 {
		args := ts.pending.String()
		ts.pending.Reset()
		if err := st.sw.event("content_block_delta", map[string]any{
			"type":  "content_block_delta",
			"index": ts.idx,
			"delta": map[string]any{"type": "input_json_delta", "partial_json": args},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (st *oaiToAnthStream) handleToolCall(tc OAIToolCall) error {
	ts := st.tools[tc.Index]
	if ts == nil {
		ts = &oaiToolBlock{oaiIdx: tc.Index, idx: -1}
		st.tools[tc.Index] = ts
		st.toolOrder = append(st.toolOrder, ts)
	}
	if tc.ID != "" && ts.id == "" {
		ts.id = tc.ID
	}
	if !ts.started && tc.Function.Name != "" {
		ts.name += tc.Function.Name
	}
	if !ts.started {
		args := tc.Function.Arguments
		if ts.name != "" && (ts.id != "" || ts.pending.Len() > 0 || args != "") {
			if args != "" {
				ts.pending.WriteString(args)
			}
			return st.startTool(ts)
		}
		if args != "" {
			ts.pending.WriteString(args)
		}
		return nil
	}
	if tc.Function.Arguments != "" {
		return st.sw.event("content_block_delta", map[string]any{
			"type":  "content_block_delta",
			"index": ts.idx,
			"delta": map[string]any{"type": "input_json_delta", "partial_json": tc.Function.Arguments},
		})
	}
	return nil
}

type anthStreamEvent struct {
	Type    string `json:"type"`
	Index   int    `json:"index"`
	Message *struct {
		ID    string         `json:"id"`
		Model string         `json:"model"`
		Usage AnthropicUsage `json:"usage"`
	} `json:"message"`
	ContentBlock *AnthropicBlock `json:"content_block"`
	Delta        *struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		PartialJSON string `json:"partial_json"`
		Thinking    string `json:"thinking"`
		Signature   string `json:"signature"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
	Usage *AnthropicUsage `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

type oaiOutUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type oaiOutChunk struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []any        `json:"choices"`
	Usage   *oaiOutUsage `json:"usage,omitempty"`
}

type anthToOAIStream struct {
	sw          *sseWriter
	model       string
	id          string
	created     int64
	started     bool
	toolByBlock map[int]int
	toolCounter int
	stopReason  string
}

func anthropicTotalInput(u AnthropicUsage) int {
	return u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
}

func streamAnthropicToOpenAI(w http.ResponseWriter, r io.Reader, requestedModel string) (Usage, error) {
	sw := newSSEWriter(w)
	rd := newSSEReader(r)
	st := &anthToOAIStream{
		sw:          sw,
		model:       requestedModel,
		id:          "chatcmpl-" + config.RandomHex(12),
		created:     time.Now().Unix(),
		toolByBlock: map[int]int{},
	}
	var usage Usage
	finished := false
	for {
		evName, data, err := rd.next()
		if err != nil {
			if err == io.EOF {
				break
			}
			_ = sw.data(map[string]any{"error": map[string]any{"message": "upstream stream interrupted", "type": "api_error"}})
			_ = sw.raw("[DONE]")
			return usage, fmt.Errorf("read upstream stream: %w", err)
		}
		data = strings.TrimSpace(data)
		if data == "" {
			continue
		}
		var ev anthStreamEvent
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			continue
		}
		typ := ev.Type
		if typ == "" {
			typ = evName
		}
		switch typ {
		case "message_start":
			if ev.Message != nil {
				if ev.Message.ID != "" {
					st.id = ev.Message.ID
				}
				usage.InputTokens = anthropicTotalInput(ev.Message.Usage)
			}
			if err := st.ensureStarted(); err != nil {
				return usage, err
			}
		case "content_block_start":
			if err := st.ensureStarted(); err != nil {
				return usage, err
			}
			if ev.ContentBlock == nil {
				continue
			}
			switch ev.ContentBlock.Type {
			case "text":
				if ev.ContentBlock.Text != "" {
					if err := st.delta(map[string]any{"content": ev.ContentBlock.Text}); err != nil {
						return usage, err
					}
				}
			case "thinking":
				if ev.ContentBlock.Thinking != "" {
					if err := st.delta(map[string]any{"reasoning_content": ev.ContentBlock.Thinking}); err != nil {
						return usage, err
					}
				}
			case "tool_use":
				oaiIdx := st.toolCounter
				st.toolCounter++
				st.toolByBlock[ev.Index] = oaiIdx
				args := ""
				if len(ev.ContentBlock.Input) > 0 {
					raw := strings.TrimSpace(string(ev.ContentBlock.Input))
					if raw != "" && raw != "null" && raw != "{}" {
						args = raw
					}
				}
				id := ev.ContentBlock.ID
				if id == "" {
					id = "call_" + config.RandomHex(8)
				}
				if err := st.delta(map[string]any{"tool_calls": []any{map[string]any{
					"index": oaiIdx,
					"id":    id,
					"type":  "function",
					"function": map[string]any{
						"name":      ev.ContentBlock.Name,
						"arguments": args,
					},
				}}}); err != nil {
					return usage, err
				}
			}
		case "content_block_delta":
			if ev.Delta == nil {
				continue
			}
			if err := st.ensureStarted(); err != nil {
				return usage, err
			}
			switch ev.Delta.Type {
			case "text_delta":
				if ev.Delta.Text != "" {
					if err := st.delta(map[string]any{"content": ev.Delta.Text}); err != nil {
						return usage, err
					}
				}
			case "thinking_delta":
				if ev.Delta.Thinking != "" {
					if err := st.delta(map[string]any{"reasoning_content": ev.Delta.Thinking}); err != nil {
						return usage, err
					}
				}
			case "input_json_delta":
				if ev.Delta.PartialJSON != "" {
					if oaiIdx, ok := st.toolByBlock[ev.Index]; ok {
						if err := st.delta(map[string]any{"tool_calls": []any{map[string]any{
							"index":    oaiIdx,
							"function": map[string]any{"arguments": ev.Delta.PartialJSON},
						}}}); err != nil {
							return usage, err
						}
					}
				}
			}
		case "message_delta":
			if ev.Delta != nil && ev.Delta.StopReason != "" {
				st.stopReason = ev.Delta.StopReason
			}
			if ev.Usage != nil {
				if in := anthropicTotalInput(*ev.Usage); in > 0 {
					usage.InputTokens = in
				}
				if ev.Usage.OutputTokens > 0 {
					usage.OutputTokens = ev.Usage.OutputTokens
				}
			}
		case "message_stop":
			finished = true
		case "error":
			msg := "upstream stream error"
			if ev.Error != nil && ev.Error.Message != "" {
				msg = ev.Error.Message
			}
			_ = sw.data(map[string]any{"error": map[string]any{"message": msg, "type": "api_error"}})
			_ = sw.raw("[DONE]")
			return usage, fmt.Errorf("%s", msg)
		}
		if finished {
			break
		}
	}

	if !st.started {
		if err := st.ensureStarted(); err != nil {
			return usage, err
		}
	}
	finishReason := mapAnthropicStopToOpenAI(st.stopReason, st.toolCounter > 0)
	finishChunk := st.baseChunk()
	finishChunk.Choices = []any{map[string]any{
		"index":         0,
		"delta":         map[string]any{},
		"finish_reason": finishReason,
	}}
	if err := sw.data(finishChunk); err != nil {
		return usage, err
	}
	usageChunk := st.baseChunk()
	usageChunk.Choices = []any{}
	usageChunk.Usage = &oaiOutUsage{
		PromptTokens:     usage.InputTokens,
		CompletionTokens: usage.OutputTokens,
		TotalTokens:      usage.InputTokens + usage.OutputTokens,
	}
	if err := sw.data(usageChunk); err != nil {
		return usage, err
	}
	if err := sw.raw("[DONE]"); err != nil {
		return usage, err
	}
	return usage, nil
}

func (st *anthToOAIStream) baseChunk() oaiOutChunk {
	return oaiOutChunk{
		ID:      st.id,
		Object:  "chat.completion.chunk",
		Created: st.created,
		Model:   st.model,
	}
}

func (st *anthToOAIStream) ensureStarted() error {
	if st.started {
		return nil
	}
	st.started = true
	chunk := st.baseChunk()
	chunk.Choices = []any{map[string]any{
		"index":         0,
		"delta":         map[string]any{"role": "assistant", "content": ""},
		"finish_reason": nil,
	}}
	return st.sw.data(chunk)
}

func (st *anthToOAIStream) delta(delta map[string]any) error {
	chunk := st.baseChunk()
	chunk.Choices = []any{map[string]any{
		"index":         0,
		"delta":         delta,
		"finish_reason": nil,
	}}
	return st.sw.data(chunk)
}

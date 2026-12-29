package proxy

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnthropicToOpenAIRequest(t *testing.T) {
	req := AnthropicRequest{
		Model:     "anthropic/claude-sonnet-5.5",
		MaxTokens: 512,
		System:    json.RawMessage(`[{"type":"text","text":"You are helpful."},{"type":"text","text":"Be brief."}]`),
		Stream:    true,
		Messages: []AnthropicMessage{
			{Role: "user", Content: json.RawMessage(`[{"type":"text","text":"سلام"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AAAA"}}]`)},
			{Role: "assistant", Content: json.RawMessage(`[{"type":"thinking","thinking":"let me check"},{"type":"text","text":"Checking..."},{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{"city":"Tehran"}}]`)},
			{Role: "user", Content: json.RawMessage(`[{"type":"tool_result","tool_use_id":"toolu_1","content":[{"type":"text","text":"Sunny 25C"}]},{"type":"text","text":"Thanks"}]`)},
		},
		Tools: []AnthropicTool{{
			Name:        "get_weather",
			Description: "Get weather",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}}}`),
		}},
		ToolChoice: &AnthropicToolChoice{Type: "tool", Name: "get_weather", DisableParallelToolUse: boolPtr(true)},
	}
	out, err := anthropicToOpenAIRequest(req, "upstream/model", 4096)
	if err != nil {
		t.Fatalf("translate failed: %v", err)
	}
	if out.Model != "upstream/model" || !out.Stream || out.MaxTokens != 512 {
		t.Fatalf("unexpected basic fields: %+v", out)
	}
	if out.StreamOptions == nil || !out.StreamOptions.IncludeUsage {
		t.Fatalf("stream_options.include_usage not set")
	}
	if len(out.Messages) != 5 {
		t.Fatalf("want 5 messages, got %d: %+v", len(out.Messages), out.Messages)
	}
	if out.Messages[0].Role != "system" || out.Messages[0].Content != "You are helpful.\n\nBe brief." {
		t.Fatalf("bad system message: %+v", out.Messages[0])
	}
	if out.Messages[1].Role != "user" {
		t.Fatalf("expected user message")
	}
	parts, ok := out.Messages[1].Content.([]any)
	if !ok || len(parts) != 2 {
		t.Fatalf("expected 2 user parts, got %#v", out.Messages[1].Content)
	}
	img := parts[1].(map[string]any)["image_url"].(map[string]any)["url"].(string)
	if img != "data:image/png;base64,AAAA" {
		t.Fatalf("bad image url: %s", img)
	}
	assistant := out.Messages[2]
	if assistant.Role != "assistant" || assistant.Content != "Checking..." {
		t.Fatalf("bad assistant message: %+v", assistant)
	}
	if len(assistant.ToolCalls) != 1 || assistant.ToolCalls[0].ID != "toolu_1" || assistant.ToolCalls[0].Function.Name != "get_weather" {
		t.Fatalf("bad tool calls: %+v", assistant.ToolCalls)
	}
	if assistant.ReasoningContent != "let me check" {
		t.Fatalf("missing reasoning_content")
	}
	if out.Messages[3].Role != "tool" || out.Messages[3].ToolCallID != "toolu_1" || out.Messages[3].Content != "Sunny 25C" {
		t.Fatalf("bad tool message: %+v", out.Messages[3])
	}
	if out.Messages[4].Role != "user" || out.Messages[4].Content != "Thanks" {
		t.Fatalf("bad follow-up user message: %+v", out.Messages[4])
	}
	if len(out.Tools) != 1 || out.Tools[0].Function.Name != "get_weather" || out.Tools[0].Type != "function" {
		t.Fatalf("bad tools: %+v", out.Tools)
	}
	choice, ok := out.ToolChoice.(map[string]any)
	if !ok || choice["type"] != "function" {
		t.Fatalf("bad tool choice: %#v", out.ToolChoice)
	}
	if out.ParallelToolCalls == nil || *out.ParallelToolCalls {
		t.Fatalf("parallel_tool_calls should be false")
	}
}

func TestOpenAIToAnthropicRequest(t *testing.T) {
	req := OAIChatRequest{
		Model: "gpt-x",
		Messages: []OAIMessage{
			{Role: "system", Content: json.RawMessage(`"System prompt"`)},
			{Role: "user", Content: json.RawMessage(`[{"type":"text","text":"سلام"},{"type":"image_url","image_url":{"url":"data:image/jpeg;base64,BBBB"}}]`)},
			{Role: "assistant", Content: nil, ToolCalls: []OAIToolCall{{
				ID: "call_1", Type: "function", Function: OAIFunction{Name: "lookup", Arguments: `{"q":"test"}`},
			}}},
			{Role: "tool", ToolCallID: "call_1", Content: json.RawMessage(`"result text"`)},
			{Role: "user", Content: json.RawMessage(`"follow up"`)},
		},
		Stop:       json.RawMessage(`["END","STOP"]`),
		Tools:      []OAITool{{Type: "function", Function: OAIFunction{Name: "lookup", Description: "Lookup", Parameters: json.RawMessage(`{"type":"object"}`)}}},
		ToolChoice: json.RawMessage(`"required"`),
	}
	out, err := openAIToAnthropicRequest(req, "claude-upstream", 2048)
	if err != nil {
		t.Fatalf("translate failed: %v", err)
	}
	if out.Model != "claude-upstream" || out.MaxTokens != 2048 || out.System != "System prompt" {
		t.Fatalf("unexpected fields: %+v", out)
	}
	if len(out.StopSequences) != 2 || out.StopSequences[0] != "END" {
		t.Fatalf("bad stop sequences: %+v", out.StopSequences)
	}
	if len(out.Messages) != 3 {
		t.Fatalf("want 3 anthropic messages, got %d: %+v", len(out.Messages), out.Messages)
	}
	if out.Messages[0].Role != "user" || len(out.Messages[0].Content) != 2 {
		t.Fatalf("bad first user message: %+v", out.Messages[0])
	}
	imgBlock := out.Messages[0].Content[1]
	src := imgBlock["source"].(map[string]any)
	if src["type"] != "base64" || src["media_type"] != "image/jpeg" || src["data"] != "BBBB" {
		t.Fatalf("bad image source: %#v", src)
	}
	if out.Messages[1].Role != "assistant" || len(out.Messages[1].Content) != 1 {
		t.Fatalf("bad assistant message: %+v", out.Messages[1])
	}
	toolUse := out.Messages[1].Content[0]
	if toolUse["type"] != "tool_use" || toolUse["name"] != "lookup" || toolUse["id"] != "call_1" {
		t.Fatalf("bad tool_use block: %#v", toolUse)
	}
	if inp, ok := toolUse["input"].(map[string]any); !ok || inp["q"] != "test" {
		t.Fatalf("bad tool_use input: %#v", toolUse["input"])
	}
	if out.Messages[2].Role != "user" || len(out.Messages[2].Content) != 2 {
		t.Fatalf("tool result and follow-up should merge into one user message: %+v", out.Messages[2])
	}
	tr := out.Messages[2].Content[0]
	if tr["type"] != "tool_result" || tr["tool_use_id"] != "call_1" || tr["content"] != "result text" {
		t.Fatalf("bad tool_result block: %#v", tr)
	}
	if out.Messages[2].Content[1]["type"] != "text" || out.Messages[2].Content[1]["text"] != "follow up" {
		t.Fatalf("bad follow-up block: %#v", out.Messages[2].Content[1])
	}
	if len(out.Tools) != 1 || out.Tools[0].Name != "lookup" {
		t.Fatalf("bad tools: %+v", out.Tools)
	}
	if out.ToolChoice == nil || out.ToolChoice.Type != "any" {
		t.Fatalf("bad tool choice: %+v", out.ToolChoice)
	}
}

func TestParallelToolCallsWithoutToolChoice(t *testing.T) {
	req := OAIChatRequest{
		Model:             "gpt-x",
		Messages:          []OAIMessage{{Role: "user", Content: json.RawMessage(`"hi"`)}},
		Tools:             []OAITool{{Type: "function", Function: OAIFunction{Name: "lookup", Parameters: json.RawMessage(`{"type":"object"}`)}}},
		ParallelToolCalls: boolPtr(false),
	}
	out, err := openAIToAnthropicRequest(req, "claude-x", 1024)
	if err != nil {
		t.Fatalf("translate failed: %v", err)
	}
	if out.ToolChoice == nil || out.ToolChoice.Type != "auto" || out.ToolChoice.DisableParallelToolUse == nil || !*out.ToolChoice.DisableParallelToolUse {
		t.Fatalf("parallel_tool_calls=false should map to tool_choice auto + disable_parallel_tool_use: %+v", out.ToolChoice)
	}
}

func TestResponseTranslations(t *testing.T) {
	raw := `{"id":"chatcmpl-1","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"سلام","reasoning_content":"فکر","tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Tehran\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":7}}`
	var oaiResp OAIChatResponse
	if err := json.Unmarshal([]byte(raw), &oaiResp); err != nil {
		t.Fatal(err)
	}
	anth := openAIToAnthropicResponse(oaiResp, "requested-model")
	if anth["stop_reason"] != "tool_use" || anth["model"] != "requested-model" {
		t.Fatalf("bad anthropic response header: %#v", anth)
	}
	blocks := anth["content"].([]any)
	if len(blocks) != 3 {
		t.Fatalf("want thinking, text, tool_use; got %#v", blocks)
	}
	toolBlock := blocks[2].(map[string]any)
	if toolBlock["type"] != "tool_use" || toolBlock["name"] != "get_weather" {
		t.Fatalf("bad tool block: %#v", toolBlock)
	}
	if toolBlock["input"].(map[string]any)["city"] != "Tehran" {
		t.Fatalf("bad tool input: %#v", toolBlock["input"])
	}

	anthRaw := `{"id":"msg_1","type":"message","role":"assistant","model":"claude","content":[{"type":"text","text":"سلام"},{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{"city":"Tehran"}}],"stop_reason":"tool_use","stop_sequence":null,"usage":{"input_tokens":10,"output_tokens":7,"cache_read_input_tokens":3}}`
	var anthResp AnthropicResponse
	if err := json.Unmarshal([]byte(anthRaw), &anthResp); err != nil {
		t.Fatal(err)
	}
	oaiMap := anthropicToOpenAIResponse(anthResp, "requested-model")
	if oaiMap["model"] != "requested-model" {
		t.Fatalf("bad model")
	}
	choice := oaiMap["choices"].([]any)[0].(map[string]any)
	if choice["finish_reason"] != "tool_calls" {
		t.Fatalf("bad finish reason: %#v", choice["finish_reason"])
	}
	msg := choice["message"].(map[string]any)
	if msg["content"] != "سلام" {
		t.Fatalf("bad content: %#v", msg["content"])
	}
	tcs := msg["tool_calls"].([]any)
	if len(tcs) != 1 || tcs[0].(map[string]any)["function"].(map[string]any)["name"] != "get_weather" {
		t.Fatalf("bad tool calls: %#v", tcs)
	}
	usage := oaiMap["usage"].(map[string]any)
	if usage["prompt_tokens"] != 13 || usage["completion_tokens"] != 7 || usage["total_tokens"] != 20 {
		t.Fatalf("bad usage mapping: %#v", usage)
	}
}

func readTestEvents(t *testing.T, body string) []map[string]any {
	t.Helper()
	rd := newSSEReader(strings.NewReader(body))
	var events []map[string]any
	for {
		ev, data, err := rd.next()
		if err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("read SSE: %v", err)
		}
		if strings.TrimSpace(data) == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(data), &m); err != nil {
			t.Fatalf("invalid SSE json %q: %v", data, err)
		}
		if ev != "" {
			if _, ok := m["_event"]; !ok {
				m["_event"] = ev
			}
		}
		events = append(events, m)
	}
	return events
}

func TestStreamOpenAIToAnthropic(t *testing.T) {
	chunks := []string{
		`{"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"فکر"}}]}`,
		`{"id":"c1","choices":[{"index":0,"delta":{"content":"سلام "}}]}`,
		`{"id":"c1","choices":[{"index":0,"delta":{"content":"دنیا"}}]}`,
		`{"id":"c1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}`,
		`{"id":"c1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"city\":"}}]}}]}`,
		`{"id":"c1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"Tehran\"}"}}]}}]}`,
		`{"id":"c1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":20,"completion_tokens":9}}`,
	}
	var sb strings.Builder
	for _, c := range chunks {
		sb.WriteString("data: " + c + "\n\n")
	}
	sb.WriteString("data: [DONE]\n\n")

	rec := httptest.NewRecorder()
	usage, err := streamOpenAIToAnthropic(rec, strings.NewReader(sb.String()), "anthropic/claude-sonnet-5.5")
	if err != nil {
		t.Fatalf("stream translation failed: %v", err)
	}
	if usage.InputTokens != 20 || usage.OutputTokens != 9 {
		t.Fatalf("unexpected usage: %+v", usage)
	}
	events := readTestEvents(t, rec.Body.String())
	var types []string
	var text, thinking, partial strings.Builder
	var stopReason string
	var toolName, toolID, signature string
	for _, e := range events {
		typ, _ := e["type"].(string)
		types = append(types, typ)
		switch typ {
		case "content_block_start":
			cb := e["content_block"].(map[string]any)
			if cb["type"] == "tool_use" {
				toolName, _ = cb["name"].(string)
				toolID, _ = cb["id"].(string)
			}
		case "content_block_delta":
			d := e["delta"].(map[string]any)
			switch d["type"] {
			case "text_delta":
				text.WriteString(d["text"].(string))
			case "thinking_delta":
				thinking.WriteString(d["thinking"].(string))
			case "input_json_delta":
				partial.WriteString(d["partial_json"].(string))
			case "signature_delta":
				signature = d["signature"].(string)
			}
		case "message_delta":
			stopReason = e["delta"].(map[string]any)["stop_reason"].(string)
		}
	}
	if text.String() != "سلام دنیا" {
		t.Fatalf("bad text: %q", text.String())
	}
	if thinking.String() != "فکر" {
		t.Fatalf("bad thinking: %q", thinking.String())
	}
	if signature == "" {
		t.Fatalf("missing signature_delta for thinking block")
	}
	if toolName != "get_weather" || toolID != "call_1" {
		t.Fatalf("bad tool: %q %q", toolName, toolID)
	}
	if partial.String() != `{"city":"Tehran"}` {
		t.Fatalf("bad tool arguments: %q", partial.String())
	}
	if stopReason != "tool_use" {
		t.Fatalf("bad stop reason: %q", stopReason)
	}
	wantTypes := []string{
		"message_start",
		"content_block_start", "content_block_delta", "content_block_delta", "content_block_stop",
		"content_block_start", "content_block_delta", "content_block_delta", "content_block_stop",
		"content_block_start", "content_block_delta", "content_block_delta", "content_block_stop",
		"message_delta", "message_stop",
	}
	if strings.Join(types, ",") != strings.Join(wantTypes, ",") {
		t.Fatalf("event sequence mismatch:\n got: %v\nwant: %v", types, wantTypes)
	}
}

func TestStreamAnthropicToOpenAI(t *testing.T) {
	sse := strings.Join([]string{
		"event: message_start",
		`data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude","content":[],"usage":{"input_tokens":12,"output_tokens":0}}}`,
		"",
		"event: content_block_start",
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		"",
		"event: content_block_delta",
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"سلام "}}`,
		"",
		"event: content_block_delta",
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"دنیا"}}`,
		"",
		"event: content_block_stop",
		`data: {"type":"content_block_stop","index":0}`,
		"",
		"event: content_block_start",
		`data: {"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{}}}`,
		"",
		"event: content_block_delta",
		`data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"city\":\"Tehran\"}"}}`,
		"",
		"event: content_block_stop",
		`data: {"type":"content_block_stop","index":1}`,
		"",
		"event: message_delta",
		`data: {"type":"message_delta","delta":{"stop_reason":"tool_use","stop_sequence":null},"usage":{"output_tokens":8}}`,
		"",
		"event: message_stop",
		`data: {"type":"message_stop"}`,
		"",
	}, "\n")

	rec := httptest.NewRecorder()
	usage, err := streamAnthropicToOpenAI(rec, strings.NewReader(sse), "gpt-requested")
	if err != nil {
		t.Fatalf("stream translation failed: %v", err)
	}
	if usage.InputTokens != 12 || usage.OutputTokens != 8 {
		t.Fatalf("unexpected usage: %+v", usage)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "data: [DONE]") {
		t.Fatalf("missing [DONE]: %s", body)
	}
	var text strings.Builder
	var toolName, toolArgs, finishReason string
	var promptTokens, completionTokens float64
	var role string
	rd := newSSEReader(strings.NewReader(body))
	for {
		_, data, err := rd.next()
		if err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("read output: %v", err)
		}
		data = strings.TrimSpace(data)
		if data == "" || data == "[DONE]" {
			continue
		}
		var chunk map[string]any
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			t.Fatalf("bad chunk %q: %v", data, err)
		}
		if chunk["id"] != "msg_1" || chunk["model"] != "gpt-requested" {
			t.Fatalf("bad chunk metadata: %#v", chunk)
		}
		choices, _ := chunk["choices"].([]any)
		if len(choices) == 0 {
			if u, ok := chunk["usage"].(map[string]any); ok {
				promptTokens, _ = u["prompt_tokens"].(float64)
				completionTokens, _ = u["completion_tokens"].(float64)
			}
			continue
		}
		ch := choices[0].(map[string]any)
		delta, _ := ch["delta"].(map[string]any)
		if r, ok := delta["role"].(string); ok && r != "" {
			role = r
		}
		if c, ok := delta["content"].(string); ok {
			text.WriteString(c)
		}
		if tcs, ok := delta["tool_calls"].([]any); ok {
			for _, rawTC := range tcs {
				tc := rawTC.(map[string]any)
				fn := tc["function"].(map[string]any)
				if n, ok := fn["name"].(string); ok && n != "" {
					toolName = n
				}
				if a, ok := fn["arguments"].(string); ok {
					toolArgs += a
				}
			}
		}
		if fr, ok := ch["finish_reason"].(string); ok && fr != "" {
			finishReason = fr
		}
	}
	if role != "assistant" || text.String() != "سلام دنیا" {
		t.Fatalf("bad role/text: %q %q", role, text.String())
	}
	if toolName != "get_weather" || toolArgs != `{"city":"Tehran"}` {
		t.Fatalf("bad tool call: %q %q", toolName, toolArgs)
	}
	if finishReason != "tool_calls" {
		t.Fatalf("bad finish reason: %q", finishReason)
	}
	if promptTokens != 12 || completionTokens != 8 {
		t.Fatalf("bad usage chunk: %v %v", promptTokens, completionTokens)
	}
}

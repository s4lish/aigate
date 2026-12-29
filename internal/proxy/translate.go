package proxy

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"aigate/internal/config"
)

func systemText(raw json.RawMessage) string {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	if raw[0] == '[' {
		var blocks []AnthropicBlock
		if json.Unmarshal(raw, &blocks) == nil {
			var parts []string
			for _, b := range blocks {
				if b.Type == "text" && strings.TrimSpace(b.Text) != "" {
					parts = append(parts, b.Text)
				}
			}
			return strings.Join(parts, "\n\n")
		}
	}
	return contentToText(raw)
}

func anthropicImageURL(src *AnthropicSource) string {
	if src == nil {
		return ""
	}
	switch src.Type {
	case "base64":
		mt := src.MediaType
		if mt == "" {
			mt = "image/png"
		}
		return "data:" + mt + ";base64," + src.Data
	case "url":
		return src.URL
	default:
		if src.URL != "" {
			return src.URL
		}
		return ""
	}
}

func anthropicToolResultContent(raw json.RawMessage) (string, []any) {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s, nil
		}
		return "", nil
	}
	if raw[0] == '[' {
		var blocks []AnthropicBlock
		if json.Unmarshal(raw, &blocks) == nil {
			var texts []string
			var images []any
			for _, b := range blocks {
				switch b.Type {
				case "text":
					if b.Text != "" {
						texts = append(texts, b.Text)
					}
				case "image":
					if u := anthropicImageURL(b.Source); u != "" {
						images = append(images, map[string]any{
							"type":      "image_url",
							"image_url": map[string]any{"url": u},
						})
					}
				}
			}
			return strings.Join(texts, "\n"), images
		}
	}
	return contentToText(raw), nil
}

func anthropicToOpenAIRequest(req AnthropicRequest, upstreamModel string, defaultMaxTokens int) (*oaiOutRequest, error) {
	out := &oaiOutRequest{
		Model:       upstreamModel,
		Stream:      req.Stream,
		Temperature: req.Temperature,
		TopP:        req.TopP,
		Stop:        req.StopSequences,
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	out.MaxTokens = maxTokens
	if req.Stream {
		out.StreamOptions = &OAIStreamOptions{IncludeUsage: true}
	}

	if sys := strings.TrimSpace(systemText(req.System)); sys != "" {
		out.Messages = append(out.Messages, oaiOutMessage{Role: "system", Content: sys})
	}

	for _, m := range req.Messages {
		blocks, err := parseAnthropicBlocks(m.Content)
		if err != nil {
			return nil, fmt.Errorf("parse %s message content: %w", m.Role, err)
		}
		switch m.Role {
		case "assistant":
			msg := oaiOutMessage{Role: "assistant"}
			var texts []string
			var thinking []string
			var toolCalls []OAIToolCall
			for _, b := range blocks {
				switch b.Type {
				case "text":
					texts = append(texts, b.Text)
				case "thinking":
					if b.Thinking != "" {
						thinking = append(thinking, b.Thinking)
					}
				case "tool_use":
					args := "{}"
					if len(b.Input) > 0 && strings.TrimSpace(string(b.Input)) != "null" {
						args = string(b.Input)
					}
					id := b.ID
					if id == "" {
						id = "call_" + config.RandomHex(8)
					}
					toolCalls = append(toolCalls, OAIToolCall{
						ID:       id,
						Type:     "function",
						Function: OAIFunction{Name: b.Name, Arguments: args},
					})
				}
			}
			text := strings.Join(texts, "")
			if text != "" {
				msg.Content = text
			} else if len(toolCalls) == 0 {
				msg.Content = ""
			}
			if len(toolCalls) > 0 {
				msg.ToolCalls = toolCalls
			}
			if len(thinking) > 0 {
				msg.ReasoningContent = strings.Join(thinking, "\n")
			}
			out.Messages = append(out.Messages, msg)

		case "user":
			var parts []any
			var toolMsgs []oaiOutMessage
			var toolImages []any
			for _, b := range blocks {
				switch b.Type {
				case "text":
					if b.Text != "" {
						parts = append(parts, map[string]any{"type": "text", "text": b.Text})
					}
				case "image":
					if u := anthropicImageURL(b.Source); u != "" {
						parts = append(parts, map[string]any{
							"type":      "image_url",
							"image_url": map[string]any{"url": u},
						})
					}
				case "tool_result":
					text, images := anthropicToolResultContent(b.Content)
					if text == "" {
						text = "(empty result)"
					}
					toolMsgs = append(toolMsgs, oaiOutMessage{
						Role:       "tool",
						ToolCallID: b.ToolUseID,
						Content:    text,
					})
					toolImages = append(toolImages, images...)
				}
			}
			out.Messages = append(out.Messages, toolMsgs...)
			if len(toolImages) > 0 {
				follow := []any{map[string]any{"type": "text", "text": "Images returned by the tool:"}}
				follow = append(follow, toolImages...)
				out.Messages = append(out.Messages, oaiOutMessage{Role: "user", Content: follow})
			}
			if len(parts) > 0 {
				if allTextParts(parts) {
					var sb strings.Builder
					for _, p := range parts {
						if m, ok := p.(map[string]any); ok {
							if t, ok := m["text"].(string); ok {
								sb.WriteString(t)
							}
						}
					}
					out.Messages = append(out.Messages, oaiOutMessage{Role: "user", Content: sb.String()})
				} else {
					out.Messages = append(out.Messages, oaiOutMessage{Role: "user", Content: parts})
				}
			}

		case "system":
			if t := strings.TrimSpace(contentToText(m.Content)); t != "" {
				out.Messages = append(out.Messages, oaiOutMessage{Role: "system", Content: t})
			}
		}
	}

	for _, t := range req.Tools {
		schema := t.InputSchema
		if len(schema) == 0 || strings.TrimSpace(string(schema)) == "null" {
			schema = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		out.Tools = append(out.Tools, OAITool{
			Type: "function",
			Function: OAIFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  schema,
			},
		})
	}
	if len(req.Tools) > 0 && req.ToolChoice != nil {
		switch req.ToolChoice.Type {
		case "auto":
			out.ToolChoice = "auto"
		case "any":
			out.ToolChoice = "required"
		case "none":
			out.ToolChoice = "none"
		case "tool":
			if req.ToolChoice.Name != "" {
				out.ToolChoice = map[string]any{
					"type":     "function",
					"function": map[string]any{"name": req.ToolChoice.Name},
				}
			}
		}
		if req.ToolChoice.DisableParallelToolUse != nil && *req.ToolChoice.DisableParallelToolUse {
			out.ParallelToolCalls = boolPtr(false)
		}
	}
	if req.Metadata != nil {
		if uid, ok := req.Metadata["user_id"].(string); ok {
			out.User = uid
		}
	}
	return out, nil
}

func allTextParts(parts []any) bool {
	for _, p := range parts {
		m, ok := p.(map[string]any)
		if !ok || m["type"] != "text" {
			return false
		}
	}
	return true
}

func parseDataURL(u string) (mediaType, data string, ok bool) {
	if !strings.HasPrefix(u, "data:") {
		return "", "", false
	}
	rest := strings.TrimPrefix(u, "data:")
	comma := strings.IndexByte(rest, ',')
	if comma < 0 {
		return "", "", false
	}
	meta := rest[:comma]
	data = rest[comma+1:]
	if !strings.HasSuffix(meta, ";base64") {
		return "", "", false
	}
	mediaType = strings.TrimSuffix(meta, ";base64")
	if mediaType == "" {
		mediaType = "image/png"
	}
	return mediaType, data, true
}

func openAIUserBlocks(raw json.RawMessage) []map[string]any {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	var blocks []map[string]any
	if len(raw) > 0 && raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			blocks = append(blocks, map[string]any{"type": "text", "text": s})
		}
	} else if len(raw) > 0 && raw[0] == '[' {
		var parts []struct {
			Type     string          `json:"type"`
			Text     string          `json:"text"`
			ImageURL json.RawMessage `json:"image_url"`
		}
		if json.Unmarshal(raw, &parts) == nil {
			for _, p := range parts {
				switch p.Type {
				case "text":
					if p.Text != "" {
						blocks = append(blocks, map[string]any{"type": "text", "text": p.Text})
					}
				case "image_url":
					u := ""
					rawURL := strings.TrimSpace(string(p.ImageURL))
					if len(rawURL) > 0 && rawURL[0] == '"' {
						_ = json.Unmarshal(p.ImageURL, &u)
					} else if len(rawURL) > 0 {
						var obj struct {
							URL string `json:"url"`
						}
						if json.Unmarshal(p.ImageURL, &obj) == nil {
							u = obj.URL
						}
					}
					if u == "" {
						continue
					}
					if mt, data, ok := parseDataURL(u); ok {
						blocks = append(blocks, map[string]any{
							"type":   "image",
							"source": map[string]any{"type": "base64", "media_type": mt, "data": data},
						})
					} else {
						blocks = append(blocks, map[string]any{
							"type":   "image",
							"source": map[string]any{"type": "url", "url": u},
						})
					}
				case "input_audio", "file":
					blocks = append(blocks, map[string]any{"type": "text", "text": "[unsupported non-text content omitted]"})
				}
			}
		}
	}
	if len(blocks) == 0 {
		blocks = append(blocks, map[string]any{"type": "text", "text": "(empty message)"})
	}
	return blocks
}

func parseStopSequences(raw json.RawMessage) []string {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			return []string{s}
		}
		return nil
	}
	var arr []string
	if json.Unmarshal(raw, &arr) == nil {
		out := make([]string, 0, len(arr))
		for _, s := range arr {
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func openAIToAnthropicRequest(req OAIChatRequest, upstreamModel string, defaultMaxTokens int) (*anthOutRequest, error) {
	out := &anthOutRequest{
		Model:         upstreamModel,
		Stream:        req.Stream,
		Temperature:   req.Temperature,
		TopP:          req.TopP,
		StopSequences: parseStopSequences(req.Stop),
	}
	maxTokens := 0
	if req.MaxCompletionTokens != nil && *req.MaxCompletionTokens > 0 {
		maxTokens = *req.MaxCompletionTokens
	} else if req.MaxTokens != nil && *req.MaxTokens > 0 {
		maxTokens = *req.MaxTokens
	}
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	out.MaxTokens = maxTokens

	var systemParts []string
	var msgs []anthOutMessage
	appendMsg := func(role string, blocks []map[string]any) {
		if len(blocks) == 0 {
			return
		}
		if n := len(msgs); n > 0 && msgs[n-1].Role == role {
			msgs[n-1].Content = append(msgs[n-1].Content, blocks...)
			return
		}
		msgs = append(msgs, anthOutMessage{Role: role, Content: blocks})
	}

	for _, m := range req.Messages {
		switch m.Role {
		case "system", "developer":
			if t := strings.TrimSpace(contentToText(m.Content)); t != "" {
				systemParts = append(systemParts, t)
			}
		case "user":
			appendMsg("user", openAIUserBlocks(m.Content))
		case "assistant":
			var blocks []map[string]any
			if t := contentToText(m.Content); t != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": t})
			}
			for _, tc := range m.ToolCalls {
				id := tc.ID
				if id == "" {
					id = "toolu_" + config.RandomHex(8)
				}
				blocks = append(blocks, map[string]any{
					"type":  "tool_use",
					"id":    id,
					"name":  tc.Function.Name,
					"input": parseJSONObject(tc.Function.Arguments),
				})
			}
			appendMsg("assistant", blocks)
		case "tool", "function":
			id := m.ToolCallID
			if id == "" {
				id = m.Name
			}
			text := contentToText(m.Content)
			if text == "" {
				text = "(empty result)"
			}
			appendMsg("user", []map[string]any{{
				"type":        "tool_result",
				"tool_use_id": id,
				"content":     text,
			}})
		}
	}
	out.System = strings.Join(systemParts, "\n\n")
	out.Messages = msgs

	for _, t := range req.Tools {
		if t.Type != "" && t.Type != "function" {
			continue
		}
		schema := t.Function.Parameters
		if len(schema) == 0 || strings.TrimSpace(string(schema)) == "null" {
			schema = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		out.Tools = append(out.Tools, AnthropicTool{
			Name:        t.Function.Name,
			Description: t.Function.Description,
			InputSchema: schema,
		})
	}

	if len(out.Tools) > 0 && len(req.ToolChoice) > 0 {
		rawChoice := strings.TrimSpace(string(req.ToolChoice))
		if rawChoice != "" && rawChoice != "null" {
			var s string
			if json.Unmarshal(req.ToolChoice, &s) == nil {
				switch s {
				case "auto":
					out.ToolChoice = &AnthropicToolChoice{Type: "auto"}
				case "required":
					out.ToolChoice = &AnthropicToolChoice{Type: "any"}
				case "none":
					out.ToolChoice = &AnthropicToolChoice{Type: "none"}
				}
			} else {
				var obj struct {
					Type     string `json:"type"`
					Function struct {
						Name string `json:"name"`
					} `json:"function"`
				}
				if json.Unmarshal(req.ToolChoice, &obj) == nil && obj.Function.Name != "" {
					out.ToolChoice = &AnthropicToolChoice{Type: "tool", Name: obj.Function.Name}
				}
			}
		}
	}
	if len(out.Tools) > 0 && req.ParallelToolCalls != nil && !*req.ParallelToolCalls {
		if out.ToolChoice == nil {
			out.ToolChoice = &AnthropicToolChoice{Type: "auto"}
		}
		out.ToolChoice.DisableParallelToolUse = boolPtr(true)
	}
	return out, nil
}

func mapOpenAIFinishToAnthropic(fr string, hasTools bool) string {
	switch fr {
	case "tool_calls", "function_call":
		return "tool_use"
	case "length":
		return "max_tokens"
	case "content_filter":
		return "refusal"
	case "stop":
		if hasTools {
			return "tool_use"
		}
		return "end_turn"
	default:
		if hasTools {
			return "tool_use"
		}
		return "end_turn"
	}
}

func mapAnthropicStopToOpenAI(sr string, hasTools bool) string {
	switch sr {
	case "tool_use":
		return "tool_calls"
	case "max_tokens", "model_context_window_exceeded":
		return "length"
	case "refusal":
		return "content_filter"
	case "end_turn", "stop_sequence", "pause_turn", "":
		if hasTools {
			return "tool_calls"
		}
		return "stop"
	default:
		if hasTools {
			return "tool_calls"
		}
		return "stop"
	}
}

func openAIToAnthropicResponse(resp OAIChatResponse, requestedModel string) map[string]any {
	id := resp.ID
	if id == "" {
		id = "msg_" + config.RandomHex(12)
	}
	content := make([]any, 0, 4)
	stopReason := "end_turn"
	inputTokens, outputTokens := 0, 0
	if resp.Usage != nil {
		inputTokens = resp.Usage.PromptTokens
		outputTokens = resp.Usage.CompletionTokens
	}
	if len(resp.Choices) > 0 {
		ch := resp.Choices[0]
		reasoning := ch.Message.ReasoningContent
		if reasoning == "" {
			reasoning = ch.Message.Reasoning
		}
		if reasoning != "" {
			content = append(content, map[string]any{"type": "thinking", "thinking": reasoning, "signature": "aigate"})
		}
		if text := contentToText(ch.Message.Content); text != "" {
			content = append(content, map[string]any{"type": "text", "text": text})
		}
		for _, tc := range ch.Message.ToolCalls {
			tid := tc.ID
			if tid == "" {
				tid = "toolu_" + config.RandomHex(12)
			}
			content = append(content, map[string]any{
				"type":  "tool_use",
				"id":    tid,
				"name":  tc.Function.Name,
				"input": parseJSONObject(tc.Function.Arguments),
			})
		}
		stopReason = mapOpenAIFinishToAnthropic(ch.FinishReason, len(ch.Message.ToolCalls) > 0)
	}
	if len(content) == 0 {
		content = append(content, map[string]any{"type": "text", "text": ""})
	}
	return map[string]any{
		"id":            id,
		"type":          "message",
		"role":          "assistant",
		"model":         requestedModel,
		"content":       content,
		"stop_reason":   stopReason,
		"stop_sequence": nil,
		"usage": map[string]any{
			"input_tokens":  inputTokens,
			"output_tokens": outputTokens,
		},
	}
}

func anthropicToOpenAIResponse(resp AnthropicResponse, requestedModel string) map[string]any {
	var text, thinking strings.Builder
	toolCalls := make([]any, 0)
	for _, b := range resp.Content {
		switch b.Type {
		case "text":
			text.WriteString(b.Text)
		case "thinking":
			thinking.WriteString(b.Thinking)
		case "tool_use":
			args := "{}"
			if len(b.Input) > 0 && strings.TrimSpace(string(b.Input)) != "null" {
				args = string(b.Input)
			}
			tid := b.ID
			if tid == "" {
				tid = "call_" + config.RandomHex(8)
			}
			toolCalls = append(toolCalls, map[string]any{
				"id":   tid,
				"type": "function",
				"function": map[string]any{
					"name":      b.Name,
					"arguments": args,
				},
			})
		}
	}
	msg := map[string]any{"role": "assistant"}
	if text.Len() > 0 {
		msg["content"] = text.String()
	} else {
		msg["content"] = nil
	}
	if thinking.Len() > 0 {
		msg["reasoning_content"] = thinking.String()
	}
	if len(toolCalls) > 0 {
		msg["tool_calls"] = toolCalls
	}
	promptTokens := resp.Usage.InputTokens + resp.Usage.CacheCreationInputTokens + resp.Usage.CacheReadInputTokens
	completionTokens := resp.Usage.OutputTokens
	id := resp.ID
	if id == "" {
		id = "chatcmpl-" + config.RandomHex(12)
	}
	return map[string]any{
		"id":      id,
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   requestedModel,
		"choices": []any{map[string]any{
			"index":         0,
			"message":       msg,
			"finish_reason": mapAnthropicStopToOpenAI(resp.StopReason, len(toolCalls) > 0),
		}},
		"usage": map[string]any{
			"prompt_tokens":     promptTokens,
			"completion_tokens": completionTokens,
			"total_tokens":      promptTokens + completionTokens,
		},
	}
}

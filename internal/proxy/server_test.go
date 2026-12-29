package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aigate/internal/config"
)

type testEnv struct {
	t     *testing.T
	app   *App
	store *config.Store
	stats *Stats
	key   string
	dir   string
}

func newTestEnv(t *testing.T, providers []config.Provider, mutate func(*config.Config)) *testEnv {
	t.Helper()
	dir, err := os.MkdirTemp("", "aigate-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() {
		for i := 0; i < 10; i++ {
			if err := os.RemoveAll(dir); err == nil {
				return
			}
			time.Sleep(40 * time.Millisecond)
		}
	})
	store, _, err := config.Open(dir)
	if err != nil {
		t.Fatalf("config.Open: %v", err)
	}
	err = store.Update(func(c *config.Config) error {
		c.Providers = providers
		if mutate != nil {
			mutate(c)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("store.Update: %v", err)
	}
	stats, err := NewStats(filepath.Join(dir, "stats.json"))
	if err != nil {
		t.Fatalf("NewStats: %v", err)
	}
	app := NewApp(store, stats, nil)
	return &testEnv{t: t, app: app, store: store, stats: stats, key: store.Snapshot().AccessKeys[0].Key, dir: dir}
}

func doRequest(t *testing.T, app *App, method, target string, body []byte, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:45678"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func doJSONRequest(t *testing.T, app *App, method, target string, payload any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
	}
	return doRequest(t, app, method, target, body, headers)
}

func bearer(key string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + key, "Content-Type": "application/json"}
}

func anthropicHeaders(key string) map[string]string {
	return map[string]string{
		"x-api-key":         key,
		"anthropic-version": "2023-06-01",
		"Content-Type":      "application/json",
	}
}

// ---- mock OpenAI-compatible upstream ----

type openAIMock struct {
	name       string
	server     *httptest.Server
	mu         sync.Mutex
	chatCalls  int
	modelsCall int
	failStatus int
	lastBody   map[string]any
	lastAuth   string
	lastPath   string
	models     []string
}

func newOpenAIMock(t *testing.T, name string, models []string) *openAIMock {
	t.Helper()
	m := &openAIMock{name: name, models: models}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.modelsCall++
		list := append([]string{}, m.models...)
		m.mu.Unlock()
		data := make([]map[string]any, 0, len(list))
		for _, id := range list {
			data = append(data, map[string]any{"id": id, "object": "model"})
		}
		writeJSON(w, 200, map[string]any{"object": "list", "data": data})
	})
	mux.HandleFunc("/v1/chat/completions", m.handleChat)
	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func (m *openAIMock) handleChat(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req map[string]any
	_ = json.Unmarshal(body, &req)
	m.mu.Lock()
	m.chatCalls++
	m.lastBody = req
	m.lastAuth = r.Header.Get("Authorization")
	m.lastPath = r.URL.Path
	fail := m.failStatus
	m.mu.Unlock()

	if fail != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(fail)
		fmt.Fprintf(w, `{"error":{"message":"upstream %s failed","type":"server_error"}}`, m.name)
		return
	}
	model, _ := req["model"].(string)
	stream, _ := req["stream"].(bool)
	tools, _ := req["tools"].([]any)
	hasTools := len(tools) > 0

	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		send := func(v any) {
			b, _ := json.Marshal(v)
			fmt.Fprintf(w, "data: %s\n\n", b)
			if flusher != nil {
				flusher.Flush()
			}
		}
		chunk := func(delta map[string]any, finish any, usage map[string]any) {
			c := map[string]any{
				"id": "chatcmpl-" + m.name, "object": "chat.completion.chunk", "created": 1, "model": model,
				"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
			}
			if usage != nil {
				c["usage"] = usage
			}
			send(c)
		}
		chunk(map[string]any{"role": "assistant", "content": ""}, nil, nil)
		if hasTools {
			chunk(map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": "call_1", "type": "function", "function": map[string]any{"name": "get_weather", "arguments": ""}}}}, nil, nil)
			chunk(map[string]any{"tool_calls": []any{map[string]any{"index": 0, "function": map[string]any{"arguments": `{"city":`}}}}, nil, nil)
			chunk(map[string]any{"tool_calls": []any{map[string]any{"index": 0, "function": map[string]any{"arguments": `"Tehran"}`}}}}, nil, nil)
			chunk(map[string]any{}, "tool_calls", map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15})
		} else {
			chunk(map[string]any{"content": "سلام "}, nil, nil)
			chunk(map[string]any{"content": "از " + m.name}, nil, nil)
			chunk(map[string]any{}, "stop", map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15})
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
		if flusher != nil {
			flusher.Flush()
		}
		return
	}

	msg := map[string]any{"role": "assistant"}
	finish := "stop"
	usage := map[string]any{"prompt_tokens": 10, "completion_tokens": 4, "total_tokens": 14}
	if hasTools {
		msg["content"] = nil
		msg["tool_calls"] = []any{map[string]any{
			"id": "call_1", "type": "function",
			"function": map[string]any{"name": "get_weather", "arguments": `{"city":"Tehran"}`},
		}}
		finish = "tool_calls"
		usage = map[string]any{"prompt_tokens": 12, "completion_tokens": 7, "total_tokens": 19}
	} else {
		msg["content"] = "پاسخ از " + m.name
	}
	writeJSON(w, 200, map[string]any{
		"id": "chatcmpl-" + m.name, "object": "chat.completion", "created": 1, "model": model,
		"choices": []any{map[string]any{"index": 0, "message": msg, "finish_reason": finish}},
		"usage":   usage,
	})
}

// ---- mock Anthropic-compatible upstream ----

type anthropicMock struct {
	name        string
	server      *httptest.Server
	mu          sync.Mutex
	calls       int
	failStatus  int
	lastBody    map[string]any
	lastXAPIKey string
	lastAuth    string
	lastVersion string
	lastPath    string
}

func newAnthropicMock(t *testing.T, name string) *anthropicMock {
	t.Helper()
	m := &anthropicMock{name: name}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"data":     []any{map[string]any{"type": "model", "id": "claude-x", "display_name": "claude-x"}},
			"has_more": false, "first_id": "claude-x", "last_id": "claude-x",
		})
	})
	mux.HandleFunc("/v1/messages", m.handleMessages)
	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func (m *anthropicMock) handleMessages(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req map[string]any
	_ = json.Unmarshal(body, &req)
	m.mu.Lock()
	m.calls++
	m.lastBody = req
	m.lastXAPIKey = r.Header.Get("x-api-key")
	m.lastAuth = r.Header.Get("Authorization")
	m.lastVersion = r.Header.Get("anthropic-version")
	m.lastPath = r.URL.Path
	fail := m.failStatus
	m.mu.Unlock()

	if fail != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(fail)
		fmt.Fprintf(w, `{"type":"error","error":{"type":"api_error","message":"anthropic %s failed"}}`, m.name)
		return
	}
	model, _ := req["model"].(string)
	stream, _ := req["stream"].(bool)
	tools, _ := req["tools"].([]any)
	hasTools := len(tools) > 0

	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		send := func(event string, payload any) {
			b, _ := json.Marshal(payload)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
			if flusher != nil {
				flusher.Flush()
			}
		}
		send("message_start", map[string]any{"type": "message_start", "message": map[string]any{
			"id": "msg_" + m.name, "type": "message", "role": "assistant", "model": model, "content": []any{},
			"usage": map[string]any{"input_tokens": 11, "output_tokens": 0},
		}})
		if hasTools {
			send("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
			send("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": "باشه"}})
			send("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
			send("content_block_start", map[string]any{"type": "content_block_start", "index": 1, "content_block": map[string]any{"type": "tool_use", "id": "toolu_1", "name": "get_weather", "input": map[string]any{}}})
			send("content_block_delta", map[string]any{"type": "content_block_delta", "index": 1, "delta": map[string]any{"type": "input_json_delta", "partial_json": `{"city":`}})
			send("content_block_delta", map[string]any{"type": "content_block_delta", "index": 1, "delta": map[string]any{"type": "input_json_delta", "partial_json": `"Tehran"}`}})
			send("content_block_stop", map[string]any{"type": "content_block_stop", "index": 1})
			send("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "tool_use", "stop_sequence": nil}, "usage": map[string]any{"output_tokens": 6}})
		} else {
			send("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
			send("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": "سلام "}})
			send("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": "از " + m.name}})
			send("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
			send("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]any{"output_tokens": 6}})
		}
		send("message_stop", map[string]any{"type": "message_stop"})
		return
	}

	content := []any{map[string]any{"type": "text", "text": "پاسخ از " + m.name}}
	stopReason := "end_turn"
	if hasTools {
		content = []any{
			map[string]any{"type": "text", "text": "باشه"},
			map[string]any{"type": "tool_use", "id": "toolu_1", "name": "get_weather", "input": map[string]any{"city": "Tehran"}},
		}
		stopReason = "tool_use"
	}
	writeJSON(w, 200, map[string]any{
		"id": "msg_" + m.name, "type": "message", "role": "assistant", "model": model,
		"content": content, "stop_reason": stopReason, "stop_sequence": nil,
		"usage": map[string]any{"input_tokens": 11, "output_tokens": 6},
	})
}

// ---- helpers for upstream providers ----

func openAIProvider(id, name, baseURL, key string, models ...string) config.Provider {
	mms := make([]config.ModelMap, 0, len(models))
	for _, m := range models {
		mms = append(mms, config.ModelMap{Name: m})
	}
	return config.Provider{
		ID: id, Name: name, Type: "openai", BaseURL: baseURL + "/v1", APIKey: key,
		Models: mms, Enabled: true, CreatedAt: time.Now().UTC(),
	}
}

func anthropicProvider(id, name, baseURL, key string, models ...string) config.Provider {
	mms := make([]config.ModelMap, 0, len(models))
	for _, m := range models {
		mms = append(mms, config.ModelMap{Name: m})
	}
	return config.Provider{
		ID: id, Name: name, Type: "anthropic", BaseURL: baseURL, APIKey: key,
		Models: mms, Enabled: true, CreatedAt: time.Now().UTC(),
	}
}

// ---- tests ----

func TestOpenAIPassthroughAuthAndStream(t *testing.T) {
	mock := newOpenAIMock(t, "A", []string{"shared"})
	provider := openAIProvider("prv_a", "Provider A", mock.server.URL, "provider-key-A", "shared")
	provider.Models[0].Upstream = "upstream/shared"
	env := newTestEnv(t, []config.Provider{provider}, nil)

	// Missing key -> 401
	rec := doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
		"model": "shared", "messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without key, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "authentication_error") {
		t.Fatalf("bad error format: %s", rec.Body.String())
	}

	// Non-stream passthrough
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
		"model": "shared", "messages": []any{map[string]any{"role": "user", "content": "hi"}},
		"extra_provider_field": map[string]any{"keep": true},
	}, bearer(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "پاسخ از A") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
	mock.mu.Lock()
	if mock.lastBody["model"] != "upstream/shared" {
		t.Fatalf("model not rewritten: %#v", mock.lastBody["model"])
	}
	if mock.lastAuth != "Bearer provider-key-A" {
		t.Fatalf("bad upstream auth: %q", mock.lastAuth)
	}
	if _, ok := mock.lastBody["extra_provider_field"]; !ok {
		t.Fatalf("unknown fields were not preserved in passthrough")
	}
	mock.mu.Unlock()

	// Stream passthrough
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
		"model": "shared", "stream": true, "messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, bearer(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 stream, got %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("bad content type: %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "data: [DONE]") || !strings.Contains(body, "از A") {
		t.Fatalf("unexpected stream body: %s", body)
	}

	totals := env.stats.Totals()
	if totals.Requests != 2 || totals.Successes != 2 || totals.InputTokens != 20 || totals.OutputTokens != 9 {
		t.Fatalf("unexpected totals: %+v", totals)
	}
	ps := env.stats.Provider("prv_a")
	if ps.Requests != 2 || ps.Successes != 2 || ps.InputTokens != 20 || ps.OutputTokens != 9 {
		t.Fatalf("unexpected provider stats: %+v", ps)
	}
	recent := env.stats.Recent()
	if len(recent) != 2 || !recent[0].Stream || !recent[0].Success || recent[0].ProviderName != "Provider A" {
		t.Fatalf("unexpected recent logs: %+v", recent)
	}
}

func TestAnthropicMessagesViaOpenAIProvider(t *testing.T) {
	mock := newOpenAIMock(t, "A", []string{"anthropic/claude-sonnet-5.5"})
	provider := openAIProvider("prv_a", "Provider A", mock.server.URL, "provider-key-A", "anthropic/claude-sonnet-5.5")
	env := newTestEnv(t, []config.Provider{provider}, nil)

	// Non-stream with tools
	payload := map[string]any{
		"model":      "anthropic/claude-sonnet-5.5",
		"max_tokens": 256,
		"system":     "You are helpful.",
		"messages": []any{
			map[string]any{"role": "user", "content": "هوای تهران چطور است؟"},
		},
		"tools": []any{map[string]any{
			"name": "get_weather", "description": "Get weather",
			"input_schema": map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}},
		}},
		"tool_choice": map[string]any{"type": "auto"},
	}
	rec := doJSONRequest(t, env.app, http.MethodPost, "/v1/messages", payload, anthropicHeaders(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Type       string `json:"type"`
		Role       string `json:"role"`
		Model      string `json:"model"`
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type  string         `json:"type"`
			Text  string         `json:"text"`
			ID    string         `json:"id"`
			Name  string         `json:"name"`
			Input map[string]any `json:"input"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Type != "message" || resp.Role != "assistant" || resp.StopReason != "tool_use" || resp.Model != "anthropic/claude-sonnet-5.5" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if len(resp.Content) != 1 || resp.Content[0].Type != "tool_use" || resp.Content[0].Name != "get_weather" || resp.Content[0].Input["city"] != "Tehran" {
		t.Fatalf("unexpected content: %+v", resp.Content)
	}
	if resp.Usage.InputTokens != 12 || resp.Usage.OutputTokens != 7 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	mock.mu.Lock()
	msgs, _ := mock.lastBody["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("expected system + user message upstream, got %#v", mock.lastBody["messages"])
	}
	if msgs[0].(map[string]any)["role"] != "system" {
		t.Fatalf("system message missing: %#v", msgs[0])
	}
	if mock.lastBody["tool_choice"] != "auto" {
		t.Fatalf("bad tool_choice upstream: %#v", mock.lastBody["tool_choice"])
	}
	if _, ok := mock.lastBody["stream_options"]; ok {
		t.Fatalf("stream_options should not be set for non-stream")
	}
	mock.mu.Unlock()

	// Stream without tools
	payload = map[string]any{
		"model":      "anthropic/claude-sonnet-5.5",
		"max_tokens": 128,
		"stream":     true,
		"messages":   []any{map[string]any{"role": "user", "content": "سلام"}},
	}
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/messages", payload, anthropicHeaders(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 stream, got %d: %s", rec.Code, rec.Body.String())
	}
	events := readTestEvents(t, rec.Body.String())
	var text strings.Builder
	var stopReason string
	var sawStop bool
	for _, e := range events {
		switch e["type"] {
		case "message_start":
			msg := e["message"].(map[string]any)
			if msg["model"] != "anthropic/claude-sonnet-5.5" {
				t.Fatalf("bad message_start model: %#v", msg["model"])
			}
		case "content_block_delta":
			d := e["delta"].(map[string]any)
			if d["type"] == "text_delta" {
				text.WriteString(d["text"].(string))
			}
		case "message_delta":
			stopReason = e["delta"].(map[string]any)["stop_reason"].(string)
			u := e["usage"].(map[string]any)
			if u["input_tokens"].(float64) != 10 || u["output_tokens"].(float64) != 5 {
				t.Fatalf("bad final usage: %#v", u)
			}
		case "message_stop":
			sawStop = true
		}
	}
	if text.String() != "سلام از A" || stopReason != "end_turn" || !sawStop {
		t.Fatalf("unexpected stream: text=%q stop=%q sawStop=%v", text.String(), stopReason, sawStop)
	}
	mock.mu.Lock()
	if mock.lastBody["stream"] != true {
		t.Fatalf("stream not set upstream")
	}
	if _, ok := mock.lastBody["stream_options"]; !ok {
		t.Fatalf("stream_options.include_usage should be sent upstream for streaming")
	}
	mock.mu.Unlock()

	if env.stats.Totals().Requests != 2 || env.stats.Totals().Successes != 2 {
		t.Fatalf("unexpected totals: %+v", env.stats.Totals())
	}
}

func TestOpenAIViaAnthropicProvider(t *testing.T) {
	mock := newAnthropicMock(t, "B")
	provider := anthropicProvider("prv_b", "Provider B", mock.server.URL, "anth-key-B", "claude-x")
	env := newTestEnv(t, []config.Provider{provider}, nil)

	// Non-stream with tools
	payload := map[string]any{
		"model":    "claude-x",
		"messages": []any{map[string]any{"role": "system", "content": "sys"}, map[string]any{"role": "user", "content": "هوا؟"}},
		"tools": []any{map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": "get_weather", "description": "Get weather",
				"parameters": map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}},
			},
		}},
		"tool_choice": "auto",
	}
	rec := doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", payload, bearer(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		ID      string `json:"id"`
		Object  string `json:"object"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Role      string `json:"role"`
				Content   string `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Type     string `json:"type"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if resp.Object != "chat.completion" || resp.Model != "claude-x" || len(resp.Choices) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	ch := resp.Choices[0]
	if ch.FinishReason != "tool_calls" || ch.Message.Content != "باشه" || len(ch.Message.ToolCalls) != 1 {
		t.Fatalf("unexpected choice: %+v", ch)
	}
	if ch.Message.ToolCalls[0].Function.Name != "get_weather" || ch.Message.ToolCalls[0].Function.Arguments != `{"city":"Tehran"}` {
		t.Fatalf("unexpected tool call: %+v", ch.Message.ToolCalls[0])
	}
	if resp.Usage.PromptTokens != 11 || resp.Usage.CompletionTokens != 6 || resp.Usage.TotalTokens != 17 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	mock.mu.Lock()
	if mock.lastXAPIKey != "anth-key-B" || mock.lastVersion != "2023-06-01" {
		t.Fatalf("bad upstream headers: key=%q version=%q", mock.lastXAPIKey, mock.lastVersion)
	}
	if mock.lastPath != "/v1/messages" {
		t.Fatalf("bad upstream path: %q", mock.lastPath)
	}
	if mock.lastBody["model"] != "claude-x" || mock.lastBody["system"] != "sys" {
		t.Fatalf("bad upstream body: %#v", mock.lastBody)
	}
	if mock.lastBody["max_tokens"].(float64) != 4096 {
		t.Fatalf("default max_tokens not applied: %#v", mock.lastBody["max_tokens"])
	}
	if _, ok := mock.lastBody["stream_options"]; ok {
		t.Fatalf("OpenAI-only field leaked to Anthropic upstream")
	}
	tc, _ := mock.lastBody["tool_choice"].(map[string]any)
	if tc["type"] != "auto" {
		t.Fatalf("bad tool_choice upstream: %#v", mock.lastBody["tool_choice"])
	}
	mock.mu.Unlock()

	// Stream without tools
	payload = map[string]any{
		"model":    "claude-x",
		"stream":   true,
		"messages": []any{map[string]any{"role": "user", "content": "سلام"}},
	}
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", payload, bearer(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 stream, got %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "data: [DONE]") {
		t.Fatalf("missing [DONE]: %s", body)
	}
	var text strings.Builder
	var finishReason string
	var promptTokens, completionTokens float64
	rd := newSSEReader(strings.NewReader(body))
	for {
		_, data, err := rd.next()
		if err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("read stream: %v", err)
		}
		data = strings.TrimSpace(data)
		if data == "" || data == "[DONE]" {
			continue
		}
		var chunk struct {
			ID      string `json:"id"`
			Model   string `json:"model"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage *OAIUsage `json:"usage"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			t.Fatalf("bad chunk %q: %v", data, err)
		}
		if chunk.ID != "msg_B" || chunk.Model != "claude-x" {
			t.Fatalf("bad chunk metadata: %+v", chunk)
		}
		if len(chunk.Choices) > 0 {
			text.WriteString(chunk.Choices[0].Delta.Content)
			if chunk.Choices[0].FinishReason != nil {
				finishReason = *chunk.Choices[0].FinishReason
			}
		}
		if chunk.Usage != nil {
			promptTokens = float64(chunk.Usage.PromptTokens)
			completionTokens = float64(chunk.Usage.CompletionTokens)
		}
	}
	if text.String() != "سلام از B" || finishReason != "stop" {
		t.Fatalf("unexpected stream text=%q finish=%q", text.String(), finishReason)
	}
	if promptTokens != 11 || completionTokens != 6 {
		t.Fatalf("bad stream usage: %v %v", promptTokens, completionTokens)
	}
	mock.mu.Lock()
	if mock.lastBody["stream"] != true {
		t.Fatalf("stream not forwarded upstream")
	}
	mock.mu.Unlock()
}

func TestRoundRobinAcrossProviders(t *testing.T) {
	mockA := newOpenAIMock(t, "A", []string{"shared"})
	mockB := newOpenAIMock(t, "B", []string{"shared"})
	providers := []config.Provider{
		openAIProvider("prv_a", "Provider A", mockA.server.URL, "key-a", "shared"),
		openAIProvider("prv_b", "Provider B", mockB.server.URL, "key-b", "shared"),
	}
	env := newTestEnv(t, providers, nil)

	var order []string
	for i := 0; i < 4; i++ {
		rec := doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
			"model": "shared", "messages": []any{map[string]any{"role": "user", "content": fmt.Sprintf("req %d", i)}},
		}, bearer(env.key))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d failed: %d %s", i, rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		switch {
		case strings.Contains(body, "پاسخ از A"):
			order = append(order, "A")
		case strings.Contains(body, "پاسخ از B"):
			order = append(order, "B")
		default:
			t.Fatalf("unexpected body: %s", body)
		}
	}
	if strings.Join(order, ",") != "A,B,A,B" {
		t.Fatalf("round robin order mismatch: %v", order)
	}
	mockA.mu.Lock()
	callsA := mockA.chatCalls
	mockA.mu.Unlock()
	mockB.mu.Lock()
	callsB := mockB.chatCalls
	mockB.mu.Unlock()
	if callsA != 2 || callsB != 2 {
		t.Fatalf("expected 2 calls each, got A=%d B=%d", callsA, callsB)
	}
	if ps := env.stats.Provider("prv_a"); ps.Requests != 2 || ps.Successes != 2 {
		t.Fatalf("unexpected A stats: %+v", ps)
	}
	if ps := env.stats.Provider("prv_b"); ps.Requests != 2 || ps.Successes != 2 {
		t.Fatalf("unexpected B stats: %+v", ps)
	}
	if totals := env.stats.Totals(); totals.Requests != 4 || totals.Successes != 4 {
		t.Fatalf("unexpected totals: %+v", totals)
	}
}

func TestFailoverAndCooldown(t *testing.T) {
	mockA := newOpenAIMock(t, "A", []string{"shared"})
	mockB := newOpenAIMock(t, "B", []string{"shared"})
	mockA.failStatus = http.StatusInternalServerError
	providers := []config.Provider{
		openAIProvider("prv_a", "Provider A", mockA.server.URL, "key-a", "shared"),
		openAIProvider("prv_b", "Provider B", mockB.server.URL, "key-b", "shared"),
	}
	env := newTestEnv(t, providers, func(c *config.Config) {
		c.Settings.FailureThreshold = 1
	})

	rec := doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
		"model": "shared", "messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, bearer(env.key))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "پاسخ از B") {
		t.Fatalf("failover failed: %d %s", rec.Code, rec.Body.String())
	}
	recent := env.stats.Recent()
	if len(recent) != 1 || recent[0].Attempts != 2 || recent[0].ProviderName != "Provider B" || !recent[0].Success {
		t.Fatalf("unexpected recent log: %+v", recent)
	}
	if ps := env.stats.Provider("prv_a"); ps.Failures != 1 || ps.Successes != 0 {
		t.Fatalf("unexpected A stats: %+v", ps)
	}
	if h := env.stats.Health("prv_a", time.Now()); h.Status != "cooldown" {
		t.Fatalf("provider A should be cooling down: %+v", h)
	}

	// Third request would otherwise start at A, but A is cooling -> B should be tried first and A skipped.
	for i := 0; i < 2; i++ {
		rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
			"model": "shared", "messages": []any{map[string]any{"role": "user", "content": "hi"}},
		}, bearer(env.key))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d failed: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	mockA.mu.Lock()
	callsA := mockA.chatCalls
	mockA.mu.Unlock()
	if callsA != 1 {
		t.Fatalf("cooling provider A should not be called again, calls=%d", callsA)
	}
}

func TestAllProvidersFailReturnsCombinedError(t *testing.T) {
	mockA := newOpenAIMock(t, "A", []string{"shared"})
	mockB := newOpenAIMock(t, "B", []string{"shared"})
	mockA.failStatus = http.StatusInternalServerError
	mockB.failStatus = http.StatusBadGateway
	providers := []config.Provider{
		openAIProvider("prv_a", "Provider A", mockA.server.URL, "key-a", "shared"),
		openAIProvider("prv_b", "Provider B", mockB.server.URL, "key-b", "shared"),
	}
	env := newTestEnv(t, providers, nil)
	rec := doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
		"model": "shared", "messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, bearer(env.key))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Provider A") || !strings.Contains(body, "Provider B") || !strings.Contains(body, "همه تلاشها") {
		t.Fatalf("error should mention both providers: %s", body)
	}
	recent := env.stats.Recent()
	if len(recent) != 1 || recent[0].Attempts != 2 || recent[0].Success {
		t.Fatalf("unexpected log: %+v", recent)
	}
}

func TestDiscoveryFallbackAndProviderAdminLifecycle(t *testing.T) {
	var mu sync.Mutex
	models := []string{"anthropic/claude-haiku-5.5", "anthropic/claude-sonnet-5.5"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/models":
			mu.Lock()
			list := append([]string{}, models...)
			mu.Unlock()
			data := make([]map[string]any, 0, len(list))
			for _, id := range list {
				data = append(data, map[string]any{"id": id})
			}
			writeJSON(w, 200, map[string]any{"object": "list", "data": data})
		default:
			writeJSON(w, 404, map[string]any{"error": "Not found"})
		}
	}))
	defer srv.Close()

	env := newTestEnv(t, nil, nil)
	const secretKey = "ctai_super_secret_value_1234567890"

	// Probe should fall back to /api/v1/models
	rec := doJSONRequest(t, env.app, http.MethodPost, "/api/providers/probe", map[string]any{
		"type": "openai", "base_url": srv.URL + "/v1", "api_key": secretKey,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("probe failed: %d %s", rec.Code, rec.Body.String())
	}
	var probe struct {
		OK       bool     `json:"ok"`
		Models   []string `json:"models"`
		Endpoint string   `json:"endpoint"`
		Error    string   `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &probe); err != nil {
		t.Fatalf("bad probe json: %v", err)
	}
	if !probe.OK || len(probe.Models) != 2 || !strings.HasSuffix(probe.Endpoint, "/api/v1/models") {
		t.Fatalf("unexpected probe result: %+v", probe)
	}
	if strings.Contains(rec.Body.String(), secretKey) {
		t.Fatalf("probe leaked api key")
	}

	// Create without models -> auto discovery
	rec = doJSONRequest(t, env.app, http.MethodPost, "/api/providers", map[string]any{
		"name": "CanTrust", "type": "openai", "base_url": srv.URL + "/v1", "api_key": secretKey,
	}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secretKey) {
		t.Fatalf("create response leaked api key")
	}
	var created struct {
		Provider struct {
			ID           string `json:"id"`
			ModelsCount  int    `json:"models_count"`
			APIKeyMasked string `json:"api_key_masked"`
			Enabled      bool   `json:"enabled"`
		} `json:"provider"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad create json: %v", err)
	}
	if created.Provider.ID == "" || created.Provider.ModelsCount != 2 || !created.Provider.Enabled || created.Provider.APIKeyMasked == "" {
		t.Fatalf("unexpected created provider: %+v", created.Provider)
	}
	providerID := created.Provider.ID
	cfg := env.store.Snapshot()
	if len(cfg.Providers) != 1 || cfg.Providers[0].APIKey != secretKey {
		t.Fatalf("stored provider key mismatch")
	}

	// Overview must not leak the secret
	rec = doJSONRequest(t, env.app, http.MethodGet, "/api/overview", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("overview failed: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secretKey) {
		t.Fatalf("overview leaked api key")
	}
	var overview struct {
		ProviderCount int `json:"provider_count"`
		ModelCount    int `json:"model_count"`
		Models        []struct {
			ID string `json:"id"`
		} `json:"models"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &overview); err != nil {
		t.Fatalf("bad overview json: %v", err)
	}
	if overview.ProviderCount != 1 || overview.ModelCount != 2 {
		t.Fatalf("unexpected overview: %+v", overview)
	}

	// Update with empty api_key keeps the stored key, supports alias mapping
	rec = doJSONRequest(t, env.app, http.MethodPut, "/api/providers/"+providerID, map[string]any{
		"name": "CanTrust AI", "type": "openai", "base_url": srv.URL + "/v1", "api_key": "",
		"models": []any{"anthropic/claude-haiku-5.5", "claude-sonnet => anthropic/claude-sonnet-5.5"},
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("update failed: %d %s", rec.Code, rec.Body.String())
	}
	cfg = env.store.Snapshot()
	if cfg.Providers[0].APIKey != secretKey {
		t.Fatalf("empty api_key overwrote stored key")
	}
	if cfg.Providers[0].Name != "CanTrust AI" || len(cfg.Providers[0].Models) != 2 {
		t.Fatalf("unexpected updated provider: %+v", cfg.Providers[0])
	}
	if target, ok := cfg.Providers[0].ModelTarget("claude-sonnet"); !ok || target != "anthropic/claude-sonnet-5.5" {
		t.Fatalf("alias mapping not saved: %q %v", target, ok)
	}

	// Refresh models merges new models and keeps aliases
	mu.Lock()
	models = append(models, "new/model-1")
	mu.Unlock()
	rec = doJSONRequest(t, env.app, http.MethodPost, "/api/providers/"+providerID+"/refresh-models", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh failed: %d %s", rec.Code, rec.Body.String())
	}
	var refreshed struct {
		Added int `json:"added"`
		Total int `json:"total"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &refreshed)
	if refreshed.Added != 1 || refreshed.Total != 3 {
		t.Fatalf("unexpected refresh result: %+v", refreshed)
	}

	// Toggle
	rec = doJSONRequest(t, env.app, http.MethodPost, "/api/providers/"+providerID+"/toggle", map[string]any{"enabled": false}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("toggle failed: %d %s", rec.Code, rec.Body.String())
	}
	if env.store.Snapshot().Providers[0].Enabled {
		t.Fatalf("provider should be disabled")
	}
	// Disabled provider should not expose models via API
	rec = doRequest(t, env.app, http.MethodGet, "/v1/models", nil, bearer(env.key))
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "claude-sonnet") {
		t.Fatalf("disabled provider models should not be listed: %s", rec.Body.String())
	}

	// Delete
	rec = doJSONRequest(t, env.app, http.MethodDelete, "/api/providers/"+providerID, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete failed: %d %s", rec.Code, rec.Body.String())
	}
	if len(env.store.Snapshot().Providers) != 0 {
		t.Fatalf("provider not deleted")
	}

	// Access keys lifecycle
	rec = doJSONRequest(t, env.app, http.MethodPost, "/api/keys", map[string]any{"name": "دوم"}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create key failed: %d %s", rec.Code, rec.Body.String())
	}
	var keyResp struct {
		Key config.AccessKey `json:"key"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &keyResp)
	rec = doJSONRequest(t, env.app, http.MethodPost, "/api/keys/"+keyResp.Key.ID+"/rotate", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("rotate key failed: %d %s", rec.Code, rec.Body.String())
	}
	var rotated struct {
		Key config.AccessKey `json:"key"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rotated)
	if rotated.Key.Key == keyResp.Key.Key || rotated.Key.Key == "" {
		t.Fatalf("rotate did not change key")
	}
	keys := env.store.Snapshot().AccessKeys
	rec = doJSONRequest(t, env.app, http.MethodDelete, "/api/keys/"+keys[0].ID, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete first key failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSONRequest(t, env.app, http.MethodDelete, "/api/keys/"+keys[1].ID, nil, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("deleting last key should fail with 400, got %d", rec.Code)
	}

	// Settings validation
	rec = doJSONRequest(t, env.app, http.MethodPut, "/api/settings", map[string]any{
		"max_retries": 1, "cooldown_seconds": 0, "failure_threshold": 2, "default_max_tokens": 4096,
	}, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid settings should fail, got %d", rec.Code)
	}
	rec = doJSONRequest(t, env.app, http.MethodPut, "/api/settings", map[string]any{
		"max_retries": 1, "cooldown_seconds": 10, "failure_threshold": 2, "default_max_tokens": 2048,
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid settings failed: %d %s", rec.Code, rec.Body.String())
	}
	if env.store.Snapshot().Settings.DefaultMaxTokens != 2048 {
		t.Fatalf("settings not saved")
	}
}

func TestAdminAuthNonLoopback(t *testing.T) {
	env := newTestEnv(t, nil, nil)
	adminToken := env.store.AdminToken()

	external := func(method, target string, payload any, headers map[string]string) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			body, _ = json.Marshal(payload)
		}
		req := httptest.NewRequest(method, target, bytes.NewReader(body))
		req.RemoteAddr = "203.0.113.7:5000"
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		env.app.ServeHTTP(rec, req)
		return rec
	}

	rec := external(http.MethodGet, "/api/overview", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("external admin request should be 401, got %d", rec.Code)
	}
	rec = external(http.MethodGet, "/api/auth/status", nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"requires_login":true`) || !strings.Contains(rec.Body.String(), `"authenticated":false`) {
		t.Fatalf("unexpected auth status: %s", rec.Body.String())
	}
	rec = external(http.MethodPost, "/api/auth/login", map[string]any{"token": "wrong"}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token should be 401, got %d", rec.Code)
	}
	rec = external(http.MethodPost, "/api/auth/login", map[string]any{"token": adminToken}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == adminCookieName {
			cookie = c
		}
	}
	if cookie == nil || cookie.Value == "" {
		t.Fatalf("login did not set session cookie")
	}
	rec = external(http.MethodGet, "/api/overview", nil, map[string]string{"Cookie": cookie.Name + "=" + cookie.Value})
	if rec.Code != http.StatusOK {
		t.Fatalf("cookie auth failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = external(http.MethodPost, "/api/stats/reset", nil, map[string]string{"Cookie": cookie.Name + "=" + cookie.Value, "Origin": "http://evil.example"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin mutation should be 403, got %d", rec.Code)
	}
	rec = external(http.MethodGet, "/api/overview", nil, map[string]string{"X-Admin-Token": adminToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("admin token header auth failed: %d", rec.Code)
	}

	// Admin token endpoint is protected and returns the token to authenticated admins
	rec = external(http.MethodGet, "/api/admin-token", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("external admin-token request should be 401, got %d", rec.Code)
	}
	rec = external(http.MethodGet, "/api/admin-token", nil, map[string]string{"X-Admin-Token": adminToken})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), adminToken) {
		t.Fatalf("admin-token endpoint failed: %d", rec.Code)
	}

	// Loopback status should not require login
	rec = doJSONRequest(t, env.app, http.MethodGet, "/api/auth/status", nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"requires_login":false`) || !strings.Contains(rec.Body.String(), `"authenticated":true`) {
		t.Fatalf("unexpected loopback auth status: %s", rec.Body.String())
	}
}

func TestModelsAndCountTokens(t *testing.T) {
	provider := openAIProvider("prv_a", "Provider A", "http://127.0.0.1:1", "key-a", "anthropic/claude-haiku-5.5", "anthropic/claude-sonnet-5.5")
	env := newTestEnv(t, []config.Provider{provider}, nil)

	// OpenAI model list
	rec := doRequest(t, env.app, http.MethodGet, "/v1/models", nil, bearer(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("openai models failed: %d %s", rec.Code, rec.Body.String())
	}
	var oaiList struct {
		Object string `json:"object"`
		Data   []struct {
			ID     string `json:"id"`
			Object string `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &oaiList); err != nil {
		t.Fatalf("bad models json: %v", err)
	}
	if oaiList.Object != "list" || len(oaiList.Data) != 2 || oaiList.Data[0].ID != "anthropic/claude-haiku-5.5" {
		t.Fatalf("unexpected openai models: %+v", oaiList)
	}

	// Anthropic model list
	rec = doRequest(t, env.app, http.MethodGet, "/v1/models", nil, anthropicHeaders(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("anthropic models failed: %d %s", rec.Code, rec.Body.String())
	}
	var anthList struct {
		Data []struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		} `json:"data"`
		HasMore bool   `json:"has_more"`
		FirstID string `json:"first_id"`
		LastID  string `json:"last_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &anthList); err != nil {
		t.Fatalf("bad anthropic models json: %v", err)
	}
	if len(anthList.Data) != 2 || anthList.Data[0].Type != "model" || anthList.HasMore || anthList.FirstID != "anthropic/claude-haiku-5.5" || anthList.LastID != "anthropic/claude-sonnet-5.5" {
		t.Fatalf("unexpected anthropic models: %+v", anthList)
	}

	// Tolerant /v1/v1 alias (for clients configured with a base URL that already ends in /v1)
	rec = doRequest(t, env.app, http.MethodGet, "/v1/v1/models", nil, anthropicHeaders(env.key))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"type":"model"`) {
		t.Fatalf("/v1/v1/models alias failed: %d %s", rec.Code, rec.Body.String())
	}

	// Model by ID with slash
	rec = doRequest(t, env.app, http.MethodGet, "/v1/models/anthropic/claude-sonnet-5.5", nil, bearer(env.key))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":"anthropic/claude-sonnet-5.5"`) {
		t.Fatalf("model by id failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(t, env.app, http.MethodGet, "/v1/models/anthropic/claude-sonnet-5.5", nil, anthropicHeaders(env.key))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"type":"model"`) {
		t.Fatalf("anthropic model by id failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(t, env.app, http.MethodGet, "/v1/models/nope", nil, bearer(env.key))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown model should 404, got %d", rec.Code)
	}

	// Count tokens
	countPayload := map[string]any{
		"model":  "anthropic/claude-sonnet-5.5",
		"system": "You are a helpful assistant.",
		"messages": []any{
			map[string]any{"role": "user", "content": "سلام! این یک پیام آزمایشی برای شمارش توکن است."},
		},
	}
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/messages/count_tokens", countPayload, anthropicHeaders(env.key))
	if rec.Code != http.StatusOK {
		t.Fatalf("count tokens failed: %d %s", rec.Code, rec.Body.String())
	}
	var countResp struct {
		InputTokens int `json:"input_tokens"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &countResp)
	if countResp.InputTokens <= 0 {
		t.Fatalf("bad token count: %+v", countResp)
	}
	countPayload["model"] = "nope"
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/messages/count_tokens", countPayload, anthropicHeaders(env.key))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown model count tokens should 404, got %d", rec.Code)
	}

	// Unknown model chat errors for both protocols
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/chat/completions", map[string]any{
		"model": "nope", "messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, bearer(env.key))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "model_not_found") {
		t.Fatalf("unexpected openai unknown-model response: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/messages", map[string]any{
		"model": "nope", "max_tokens": 10, "messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}, anthropicHeaders(env.key))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"type":"error"`) {
		t.Fatalf("unexpected anthropic unknown-model response: %d %s", rec.Code, rec.Body.String())
	}

	// Wrong key for anthropic uses Anthropic error envelope
	rec = doJSONRequest(t, env.app, http.MethodPost, "/v1/messages", map[string]any{"model": "nope"}, anthropicHeaders("bad-key"))
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"type":"error"`) {
		t.Fatalf("unexpected anthropic auth error: %d %s", rec.Code, rec.Body.String())
	}
}

func TestStaticDashboardServed(t *testing.T) {
	env := newTestEnv(t, nil, nil)
	rec := doRequest(t, env.app, http.MethodGet, "/", nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("dashboard not served: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("missing CSP header")
	}
}

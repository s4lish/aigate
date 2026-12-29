package proxy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"aigate/internal/config"
)

type proxyInput struct {
	Protocol         string
	Endpoint         string
	Model            string
	Stream           bool
	RawBody          []byte
	AnthropicVersion string
	AnthropicBeta    string
}

type attemptOutcome struct {
	success   bool
	committed bool
	usage     Usage
	status    int
	errMsg    string
	retryable bool
	penalize  bool
	immediate bool
	cooldown  time.Duration
}

func (a *App) handleOpenAIChat(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.authenticateAPI(r); !ok {
		writeOpenAIError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است", "invalid_api_key")
		return
	}
	body, status, err := readRequestBody(w, r)
	if err != nil {
		writeOpenAIError(w, status, err.Error(), "invalid_request")
		return
	}
	var env struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "بدنه درخواست JSON معتبر نیست", "invalid_json")
		return
	}
	env.Model = strings.TrimSpace(env.Model)
	if env.Model == "" {
		writeOpenAIError(w, http.StatusBadRequest, "فیلد model الزامی است", "invalid_request")
		return
	}
	ctx := r.Context()
	if !env.Stream {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
	}
	a.proxyChat(ctx, w, proxyInput{
		Protocol: protoOpenAI,
		Endpoint: "/v1/chat/completions",
		Model:    env.Model,
		Stream:   env.Stream,
		RawBody:  body,
	})
}

func (a *App) handleAnthropicMessages(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.authenticateAPI(r); !ok {
		writeAnthropicError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است")
		return
	}
	body, status, err := readRequestBody(w, r)
	if err != nil {
		writeAnthropicError(w, status, err.Error())
		return
	}
	var env struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		writeAnthropicError(w, http.StatusBadRequest, "بدنه درخواست JSON معتبر نیست")
		return
	}
	env.Model = strings.TrimSpace(env.Model)
	if env.Model == "" {
		writeAnthropicError(w, http.StatusBadRequest, "فیلد model الزامی است")
		return
	}
	ctx := r.Context()
	if !env.Stream {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
	}
	a.proxyChat(ctx, w, proxyInput{
		Protocol:         protoAnthropic,
		Endpoint:         r.URL.Path,
		Model:            env.Model,
		Stream:           env.Stream,
		RawBody:          body,
		AnthropicVersion: r.Header.Get("anthropic-version"),
		AnthropicBeta:    r.Header.Get("anthropic-beta"),
	})
}

func (a *App) proxyChat(ctx context.Context, w http.ResponseWriter, in proxyInput) {
	started := time.Now()
	logEntry := RequestLog{
		ID:       "req_" + config.RandomHex(6),
		Time:     started.UTC(),
		Protocol: in.Protocol,
		Endpoint: in.Endpoint,
		Model:    in.Model,
		Stream:   in.Stream,
	}
	cands := a.candidates(in.Model)
	if len(cands) == 0 {
		msg := fmt.Sprintf("مدل «%s» در هیچ پرووایدر فعالی یافت نشد.", in.Model)
		if avail := a.availableModelIDs(8); len(avail) > 0 {
			msg += " مدلهای موجود: " + strings.Join(avail, "، ")
		}
		writeProtocolError(w, in.Protocol, http.StatusNotFound, msg, "model_not_found")
		logEntry.Status = http.StatusNotFound
		logEntry.Error = msg
		logEntry.LatencyMs = time.Since(started).Milliseconds()
		a.stats.RecordRequest(logEntry)
		return
	}

	startIdx := a.nextRoundRobin(in.Model, len(cands))
	now := time.Now()
	var healthy, cooling []candidate
	for i := 0; i < len(cands); i++ {
		c := cands[(startIdx+i)%len(cands)]
		if a.stats.InCooldown(c.Provider.ID, now) {
			cooling = append(cooling, c)
		} else {
			healthy = append(healthy, c)
		}
	}
	ordered := append(healthy, cooling...)

	settings := a.store.Snapshot().Settings
	maxAttempts := settings.MaxRetries + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if maxAttempts > len(ordered) {
		maxAttempts = len(ordered)
	}

	var failures []string
	lastStatus := 0
	lastErr := ""
	attempts := 0
	committed := false

	for i := 0; i < maxAttempts; i++ {
		cand := ordered[i]
		attempts++
		attemptStart := time.Now()
		res := a.tryCandidate(ctx, w, in, cand, settings, &committed)
		attemptLatency := time.Since(attemptStart)

		logEntry.ProviderID = cand.Provider.ID
		logEntry.ProviderName = cand.Provider.Name
		logEntry.InputTokens = res.usage.InputTokens
		logEntry.OutputTokens = res.usage.OutputTokens

		a.stats.RecordAttempt(AttemptResult{
			ProviderID: cand.Provider.ID,
			Success:    res.success,
			Retryable:  res.retryable,
			Penalize:   res.penalize,
			Immediate:  res.immediate,
			Cooldown:   res.cooldown,
			Threshold:  settings.FailureThreshold,
			Status:     res.status,
			Error:      res.errMsg,
			Latency:    attemptLatency,
			Usage:      res.usage,
		})

		if res.success {
			logEntry.Success = true
			logEntry.Status = res.status
			logEntry.Attempts = attempts
			logEntry.LatencyMs = time.Since(started).Milliseconds()
			a.stats.RecordRequest(logEntry)
			return
		}

		lastStatus = res.status
		lastErr = res.errMsg
		if res.errMsg != "" {
			failures = append(failures, fmt.Sprintf("%s: %s", cand.Provider.Name, truncate(res.errMsg, 220)))
		}
		if committed || ctx.Err() != nil || !res.retryable {
			break
		}
	}

	status := lastStatus
	if status < 400 {
		status = http.StatusBadGateway
	}
	msg := lastErr
	if len(failures) > 1 {
		msg = fmt.Sprintf("همه تلاشها ناموفق بود (%d تلاش) — %s", attempts, strings.Join(failures, "؛ "))
	} else if msg == "" {
		msg = "درخواست به پرووایدرهای بالادستی ناموفق بود"
	}
	if !committed {
		code := "upstream_error"
		if lastStatus == http.StatusTooManyRequests {
			code = "rate_limit_exceeded"
		}
		writeProtocolError(w, in.Protocol, status, truncate(msg, 1200), code)
	}
	logEntry.Success = false
	if committed {
		logEntry.Status = http.StatusOK
	} else {
		logEntry.Status = normalizeStatusForProtocol(in.Protocol, status)
	}
	logEntry.Attempts = attempts
	logEntry.Error = truncate(msg, 500)
	logEntry.LatencyMs = time.Since(started).Milliseconds()
	a.stats.RecordRequest(logEntry)
}

func (a *App) tryCandidate(ctx context.Context, w http.ResponseWriter, in proxyInput, cand candidate, settings config.Settings, committed *bool) attemptOutcome {
	p := cand.Provider
	sameProto := in.Protocol == p.Type
	var upstreamBody []byte
	var anthropicVersion, anthropicBeta string

	if sameProto {
		var err error
		if in.Protocol == protoAnthropic {
			upstreamBody, err = rewriteAnthropicPassthrough(in.RawBody, cand.Upstream, settings.DefaultMaxTokens)
			anthropicVersion = in.AnthropicVersion
			anthropicBeta = in.AnthropicBeta
		} else {
			upstreamBody, err = rewriteModel(in.RawBody, cand.Upstream)
		}
		if err != nil {
			return attemptOutcome{status: http.StatusBadRequest, errMsg: "بدنه درخواست برای ارسال به پرووایدر معتبر نیست: " + err.Error()}
		}
	} else if in.Protocol == protoAnthropic {
		var req AnthropicRequest
		if err := json.Unmarshal(in.RawBody, &req); err != nil {
			return attemptOutcome{status: http.StatusBadRequest, errMsg: "ساختار درخواست Anthropic معتبر نیست: " + err.Error()}
		}
		outReq, err := anthropicToOpenAIRequest(req, cand.Upstream, settings.DefaultMaxTokens)
		if err != nil {
			return attemptOutcome{status: http.StatusBadRequest, errMsg: "تبدیل درخواست ناموفق بود: " + err.Error()}
		}
		upstreamBody, err = json.Marshal(outReq)
		if err != nil {
			return attemptOutcome{status: http.StatusInternalServerError, errMsg: "تبدیل درخواست ناموفق بود"}
		}
	} else {
		var req OAIChatRequest
		if err := json.Unmarshal(in.RawBody, &req); err != nil {
			return attemptOutcome{status: http.StatusBadRequest, errMsg: "ساختار درخواست OpenAI معتبر نیست: " + err.Error()}
		}
		outReq, err := openAIToAnthropicRequest(req, cand.Upstream, settings.DefaultMaxTokens)
		if err != nil {
			return attemptOutcome{status: http.StatusBadRequest, errMsg: "تبدیل درخواست ناموفق بود: " + err.Error()}
		}
		upstreamBody, err = json.Marshal(outReq)
		if err != nil {
			return attemptOutcome{status: http.StatusInternalServerError, errMsg: "تبدیل درخواست ناموفق بود"}
		}
		anthropicVersion = "2023-06-01"
	}

	endpoint := chatEndpoint(p)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(upstreamBody))
	if err != nil {
		return attemptOutcome{status: http.StatusBadGateway, errMsg: "ساخت درخواست بالادستی ناموفق بود: " + err.Error(), retryable: true, penalize: false}
	}
	setChatHeaders(req, p, in.Stream, anthropicVersion, anthropicBeta)

	resp, err := a.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return attemptOutcome{status: 499, errMsg: "درخواست توسط کلاینت لغو شد"}
		}
		return attemptOutcome{
			status:    http.StatusBadGateway,
			errMsg:    "خطای اتصال به پرووایدر: " + err.Error(),
			retryable: true,
			penalize:  true,
			cooldown:  time.Duration(settings.CooldownSeconds) * time.Second,
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		msg := extractErrorMessage(errBody)
		if msg == "" {
			msg = fmt.Sprintf("پرووایدر HTTP %d برگرداند", resp.StatusCode)
		}
		out := attemptOutcome{
			status:    resp.StatusCode,
			errMsg:    msg,
			retryable: isRetryableStatus(resp.StatusCode),
			penalize:  resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500,
		}
		switch {
		case resp.StatusCode == http.StatusTooManyRequests:
			out.immediate = true
			out.cooldown = parseRetryAfter(resp.Header.Get("Retry-After"))
			if out.cooldown < 15*time.Second {
				out.cooldown = 15 * time.Second
			}
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			out.immediate = true
			out.cooldown = 2 * time.Minute
		case out.penalize:
			out.cooldown = time.Duration(settings.CooldownSeconds) * time.Second
		}
		return out
	}

	if !in.Stream {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxRequestBodyBytes))
		if err != nil {
			return attemptOutcome{status: http.StatusBadGateway, errMsg: "خواندن پاسخ پرووایدر ناموفق بود", retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
		}
		if sameProto {
			if msg := detectErrorInBody(in.Protocol, body); msg != "" {
				return attemptOutcome{status: http.StatusBadGateway, errMsg: msg, retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
			}
			usage := extractUsageFromBody(in.Protocol, body)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body)
			return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
		}
		if in.Protocol == protoAnthropic {
			var oaiResp OAIChatResponse
			if err := json.Unmarshal(body, &oaiResp); err != nil {
				return attemptOutcome{status: http.StatusBadGateway, errMsg: "پاسخ پرووایدر JSON معتبر نیست", retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
			}
			if msg := detectErrorInBody(protoOpenAI, body); msg != "" {
				return attemptOutcome{status: http.StatusBadGateway, errMsg: msg, retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
			}
			translated := openAIToAnthropicResponse(oaiResp, in.Model)
			usage := Usage{}
			if oaiResp.Usage != nil {
				usage.InputTokens = oaiResp.Usage.PromptTokens
				usage.OutputTokens = oaiResp.Usage.CompletionTokens
			}
			writeJSON(w, http.StatusOK, translated)
			return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
		}
		var anthResp AnthropicResponse
		if err := json.Unmarshal(body, &anthResp); err != nil {
			return attemptOutcome{status: http.StatusBadGateway, errMsg: "پاسخ پرووایدر JSON معتبر نیست", retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
		}
		if msg := detectErrorInBody(protoAnthropic, body); msg != "" {
			return attemptOutcome{status: http.StatusBadGateway, errMsg: msg, retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
		}
		translated := anthropicToOpenAIResponse(anthResp, in.Model)
		usage := Usage{
			InputTokens:  anthropicTotalInput(anthResp.Usage),
			OutputTokens: anthResp.Usage.OutputTokens,
		}
		writeJSON(w, http.StatusOK, translated)
		return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
	}

	// Streaming request.
	if !isEventStream(resp) {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxRequestBodyBytes))
		if err != nil {
			return attemptOutcome{status: http.StatusBadGateway, errMsg: "خواندن پاسخ پرووایدر ناموفق بود", retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
		}
		if msg := detectErrorInBody(p.Type, body); msg != "" {
			return attemptOutcome{status: http.StatusBadGateway, errMsg: msg, retryable: true, penalize: true, cooldown: time.Duration(settings.CooldownSeconds) * time.Second}
		}
		*committed = true
		if in.Protocol == protoAnthropic {
			var anthResp AnthropicResponse
			if p.Type == protoAnthropic {
				if err := json.Unmarshal(body, &anthResp); err != nil {
					return attemptOutcome{status: http.StatusBadGateway, errMsg: "پاسخ پرووایدر JSON معتبر نیست", committed: true}
				}
			} else {
				var oaiResp OAIChatResponse
				if err := json.Unmarshal(body, &oaiResp); err != nil {
					return attemptOutcome{status: http.StatusBadGateway, errMsg: "پاسخ پرووایدر JSON معتبر نیست", committed: true}
				}
				raw, _ := json.Marshal(openAIToAnthropicResponse(oaiResp, in.Model))
				_ = json.Unmarshal(raw, &anthResp)
			}
			usage, err := synthesizeAnthropicStream(w, anthResp, in.Model)
			if err != nil {
				return attemptOutcome{status: http.StatusOK, errMsg: "ارسال استریم ناموفق بود: " + err.Error(), committed: true, usage: usage}
			}
			return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
		}
		var oaiResp OAIChatResponse
		if p.Type == protoOpenAI {
			if err := json.Unmarshal(body, &oaiResp); err != nil {
				return attemptOutcome{status: http.StatusBadGateway, errMsg: "پاسخ پرووایدر JSON معتبر نیست", committed: true}
			}
		} else {
			var anthResp AnthropicResponse
			if err := json.Unmarshal(body, &anthResp); err != nil {
				return attemptOutcome{status: http.StatusBadGateway, errMsg: "پاسخ پرووایدر JSON معتبر نیست", committed: true}
			}
			raw, _ := json.Marshal(anthropicToOpenAIResponse(anthResp, in.Model))
			_ = json.Unmarshal(raw, &oaiResp)
		}
		usage, err := synthesizeOpenAIStream(w, oaiResp, in.Model)
		if err != nil {
			return attemptOutcome{status: http.StatusOK, errMsg: "ارسال استریم ناموفق بود: " + err.Error(), committed: true, usage: usage}
		}
		return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
	}

	// Real SSE stream from upstream.
	*committed = true
	if sameProto {
		usage, err := passthroughSSE(w, resp.Body, p.Type)
		if err != nil {
			return attemptOutcome{status: http.StatusOK, errMsg: "خطا در استریم بالادستی: " + err.Error(), committed: true, usage: usage}
		}
		return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
	}
	if in.Protocol == protoAnthropic {
		beginSSE(w)
		usage, err := streamOpenAIToAnthropic(w, resp.Body, in.Model)
		if err != nil {
			return attemptOutcome{status: http.StatusOK, errMsg: "خطا در استریم بالادستی: " + err.Error(), committed: true, usage: usage}
		}
		return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
	}
	beginSSE(w)
	usage, err := streamAnthropicToOpenAI(w, resp.Body, in.Model)
	if err != nil {
		return attemptOutcome{status: http.StatusOK, errMsg: "خطا در استریم بالادستی: " + err.Error(), committed: true, usage: usage}
	}
	return attemptOutcome{success: true, committed: true, status: http.StatusOK, usage: usage}
}

func rewriteModel(body []byte, target string) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	mb, err := json.Marshal(target)
	if err != nil {
		return nil, err
	}
	m["model"] = mb
	return json.Marshal(m)
}

func rewriteAnthropicPassthrough(body []byte, target string, defaultMaxTokens int) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	mb, err := json.Marshal(target)
	if err != nil {
		return nil, err
	}
	m["model"] = mb
	needMax := true
	if raw, ok := m["max_tokens"]; ok {
		var n int
		if json.Unmarshal(raw, &n) == nil && n > 0 {
			needMax = false
		}
	}
	if needMax {
		if defaultMaxTokens <= 0 {
			defaultMaxTokens = 4096
		}
		m["max_tokens"], _ = json.Marshal(defaultMaxTokens)
	}
	return json.Marshal(m)
}

func detectErrorInBody(protocol string, body []byte) string {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return ""
	}
	if protocol == protoOpenAI {
		var v struct {
			Error json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal(trimmed, &v); err == nil && len(v.Error) > 0 && strings.TrimSpace(string(v.Error)) != "null" {
			msg := extractErrorMessage(v.Error)
			if msg == "" {
				msg = "پرووایدر خطای نامشخصی برگرداند"
			}
			return msg
		}
		return ""
	}
	var v struct {
		Type  string          `json:"type"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(trimmed, &v); err == nil && v.Type == "error" {
		msg := extractErrorMessage(v.Error)
		if msg == "" {
			msg = extractErrorMessage(trimmed)
		}
		if msg == "" {
			msg = "پرووایدر خطای نامشخصی برگرداند"
		}
		return msg
	}
	return ""
}

func extractUsageFromBody(protocol string, body []byte) Usage {
	if protocol == protoOpenAI {
		var v struct {
			Usage *OAIUsage `json:"usage"`
		}
		if json.Unmarshal(body, &v) == nil && v.Usage != nil {
			return Usage{InputTokens: v.Usage.PromptTokens, OutputTokens: v.Usage.CompletionTokens}
		}
		return Usage{}
	}
	var v struct {
		Usage AnthropicUsage `json:"usage"`
	}
	if json.Unmarshal(body, &v) == nil {
		return Usage{InputTokens: anthropicTotalInput(v.Usage), OutputTokens: v.Usage.OutputTokens}
	}
	return Usage{}
}

func beginSSE(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func passthroughSSE(w http.ResponseWriter, body io.Reader, protocol string) (Usage, error) {
	beginSSE(w)
	flusher, _ := w.(http.Flusher)
	br := bufio.NewReaderSize(body, 64*1024)
	var usage Usage
	var streamErr error
	for {
		line, err := br.ReadString('\n')
		if len(line) > 0 {
			if _, werr := io.WriteString(w, line); werr != nil {
				return usage, werr
			}
			if flusher != nil {
				flusher.Flush()
			}
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "data:") {
				data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
				if data != "" && data != "[DONE]" {
					if protocol == protoOpenAI {
						sniffOpenAIStreamData([]byte(data), &usage, &streamErr)
					} else {
						sniffAnthropicStreamData([]byte(data), &usage, &streamErr)
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return usage, err
		}
	}
	return usage, streamErr
}

func sniffOpenAIStreamData(data []byte, usage *Usage, streamErr *error) {
	var chunk struct {
		Usage *OAIUsage       `json:"usage"`
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(data, &chunk) != nil {
		return
	}
	if chunk.Usage != nil {
		usage.InputTokens = chunk.Usage.PromptTokens
		usage.OutputTokens = chunk.Usage.CompletionTokens
	}
	if len(chunk.Error) > 0 && strings.TrimSpace(string(chunk.Error)) != "null" && *streamErr == nil {
		msg := extractErrorMessage(chunk.Error)
		if msg == "" {
			msg = "upstream stream error"
		}
		*streamErr = errors.New(msg)
	}
}

func sniffAnthropicStreamData(data []byte, usage *Usage, streamErr *error) {
	var ev anthStreamEvent
	if json.Unmarshal(data, &ev) != nil {
		return
	}
	switch ev.Type {
	case "message_start":
		if ev.Message != nil {
			usage.InputTokens = anthropicTotalInput(ev.Message.Usage)
		}
	case "message_delta":
		if ev.Usage != nil {
			if in := anthropicTotalInput(*ev.Usage); in > 0 {
				usage.InputTokens = in
			}
			if ev.Usage.OutputTokens > 0 {
				usage.OutputTokens = ev.Usage.OutputTokens
			}
		}
	case "error":
		if ev.Error != nil && ev.Error.Message != "" && *streamErr == nil {
			*streamErr = errors.New(ev.Error.Message)
		}
	}
}

func synthesizeOpenAIStream(w http.ResponseWriter, resp OAIChatResponse, requestedModel string) (Usage, error) {
	beginSSE(w)
	sw := newSSEWriter(w)
	id := resp.ID
	if id == "" {
		id = "chatcmpl-" + config.RandomHex(12)
	}
	chunk := oaiOutChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: time.Now().Unix(),
		Model:   requestedModel,
	}
	usage := Usage{}
	if resp.Usage != nil {
		usage.InputTokens = resp.Usage.PromptTokens
		usage.OutputTokens = resp.Usage.CompletionTokens
	}
	sendDelta := func(delta map[string]any, finish any) error {
		c := chunk
		c.Choices = []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}
		return sw.data(c)
	}
	if err := sendDelta(map[string]any{"role": "assistant", "content": ""}, nil); err != nil {
		return usage, err
	}
	finishReason := "stop"
	hasTools := false
	if len(resp.Choices) > 0 {
		ch := resp.Choices[0]
		reasoning := ch.Message.ReasoningContent
		if reasoning == "" {
			reasoning = ch.Message.Reasoning
		}
		if reasoning != "" {
			if err := sendDelta(map[string]any{"reasoning_content": reasoning}, nil); err != nil {
				return usage, err
			}
		}
		if text := contentToText(ch.Message.Content); text != "" {
			if err := sendDelta(map[string]any{"content": text}, nil); err != nil {
				return usage, err
			}
		}
		for i, tc := range ch.Message.ToolCalls {
			hasTools = true
			tid := tc.ID
			if tid == "" {
				tid = "call_" + config.RandomHex(8)
			}
			if err := sendDelta(map[string]any{"tool_calls": []any{map[string]any{
				"index": i,
				"id":    tid,
				"type":  "function",
				"function": map[string]any{
					"name":      tc.Function.Name,
					"arguments": tc.Function.Arguments,
				},
			}}}, nil); err != nil {
				return usage, err
			}
		}
		finishReason = mapAnthropicStopToOpenAI(mapOpenAIFinishToAnthropic(ch.FinishReason, hasTools), hasTools)
	}
	if err := sendDelta(map[string]any{}, finishReason); err != nil {
		return usage, err
	}
	usageChunk := chunk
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

func synthesizeAnthropicStream(w http.ResponseWriter, resp AnthropicResponse, requestedModel string) (Usage, error) {
	beginSSE(w)
	sw := newSSEWriter(w)
	id := resp.ID
	if id == "" {
		id = "msg_" + config.RandomHex(12)
	}
	usage := Usage{
		InputTokens:  anthropicTotalInput(resp.Usage),
		OutputTokens: resp.Usage.OutputTokens,
	}
	if err := sw.event("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id":            id,
			"type":          "message",
			"role":          "assistant",
			"model":         requestedModel,
			"content":       []any{},
			"stop_reason":   nil,
			"stop_sequence": nil,
			"usage":         map[string]any{"input_tokens": usage.InputTokens, "output_tokens": 0},
		},
	}); err != nil {
		return usage, err
	}
	hasTools := false
	for i, b := range resp.Content {
		switch b.Type {
		case "thinking":
			if err := sw.event("content_block_start", map[string]any{
				"type": "content_block_start", "index": i,
				"content_block": map[string]any{"type": "thinking", "thinking": ""},
			}); err != nil {
				return usage, err
			}
			if b.Thinking != "" {
				if err := sw.event("content_block_delta", map[string]any{
					"type": "content_block_delta", "index": i,
					"delta": map[string]any{"type": "thinking_delta", "thinking": b.Thinking},
				}); err != nil {
					return usage, err
				}
			}
			sig := b.Signature
			if sig == "" {
				sig = "aigate"
			}
			if err := sw.event("content_block_delta", map[string]any{
				"type": "content_block_delta", "index": i,
				"delta": map[string]any{"type": "signature_delta", "signature": sig},
			}); err != nil {
				return usage, err
			}
			if err := sw.event("content_block_stop", map[string]any{"type": "content_block_stop", "index": i}); err != nil {
				return usage, err
			}
		case "text":
			if err := sw.event("content_block_start", map[string]any{
				"type": "content_block_start", "index": i,
				"content_block": map[string]any{"type": "text", "text": ""},
			}); err != nil {
				return usage, err
			}
			if b.Text != "" {
				if err := sw.event("content_block_delta", map[string]any{
					"type": "content_block_delta", "index": i,
					"delta": map[string]any{"type": "text_delta", "text": b.Text},
				}); err != nil {
					return usage, err
				}
			}
			if err := sw.event("content_block_stop", map[string]any{"type": "content_block_stop", "index": i}); err != nil {
				return usage, err
			}
		case "tool_use":
			hasTools = true
			tid := b.ID
			if tid == "" {
				tid = "toolu_" + config.RandomHex(12)
			}
			if err := sw.event("content_block_start", map[string]any{
				"type": "content_block_start", "index": i,
				"content_block": map[string]any{"type": "tool_use", "id": tid, "name": b.Name, "input": map[string]any{}},
			}); err != nil {
				return usage, err
			}
			args := "{}"
			if len(b.Input) > 0 && strings.TrimSpace(string(b.Input)) != "null" {
				args = string(b.Input)
			}
			if err := sw.event("content_block_delta", map[string]any{
				"type": "content_block_delta", "index": i,
				"delta": map[string]any{"type": "input_json_delta", "partial_json": args},
			}); err != nil {
				return usage, err
			}
			if err := sw.event("content_block_stop", map[string]any{"type": "content_block_stop", "index": i}); err != nil {
				return usage, err
			}
		}
	}
	stopReason := resp.StopReason
	if stopReason == "" {
		stopReason = mapOpenAIFinishToAnthropic("", hasTools)
	}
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

package proxy

import (
	"encoding/json"
	"net/http"
	"strings"
)

const (
	protoOpenAI    = "openai"
	protoAnthropic = "anthropic"
)

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func messageFromAny(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case map[string]any:
		for _, k := range []string{"error", "message", "detail", "msg", "error_description"} {
			if val, ok := t[k]; ok {
				if m := messageFromAny(val); m != "" {
					return m
				}
			}
		}
		b, err := json.Marshal(t)
		if err == nil {
			return truncate(string(b), 600)
		}
	case []any:
		var parts []string
		for _, item := range t {
			if m := messageFromAny(item); m != "" {
				parts = append(parts, m)
			}
		}
		return strings.Join(parts, "; ")
	}
	return ""
}

func extractErrorMessage(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return ""
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return truncate(s, 600)
	}
	if m := messageFromAny(v); m != "" {
		return m
	}
	return truncate(s, 600)
}

func openAIErrorType(status int) string {
	switch {
	case status == 400 || status == 413 || status == 422:
		return "invalid_request_error"
	case status == 401:
		return "authentication_error"
	case status == 403:
		return "permission_error"
	case status == 404:
		return "not_found_error"
	case status == 429:
		return "rate_limit_error"
	case status >= 500:
		return "api_error"
	default:
		return "invalid_request_error"
	}
}

func anthropicErrorType(status int) string {
	switch {
	case status == 400 || status == 422:
		return "invalid_request_error"
	case status == 401:
		return "authentication_error"
	case status == 403:
		return "permission_error"
	case status == 404:
		return "not_found_error"
	case status == 413:
		return "request_too_large"
	case status == 429:
		return "rate_limit_error"
	case status == 529:
		return "overloaded_error"
	case status >= 500:
		return "api_error"
	default:
		return "invalid_request_error"
	}
}

func normalizeStatusForProtocol(protocol string, status int) int {
	if status < 400 {
		status = 502
	}
	if protocol == protoOpenAI && status == 529 {
		return 503
	}
	return status
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeOpenAIError(w http.ResponseWriter, status int, message, code string) {
	if message == "" {
		message = http.StatusText(status)
	}
	errObj := map[string]any{
		"message": message,
		"type":    openAIErrorType(status),
	}
	if code != "" {
		errObj["code"] = code
	}
	writeJSON(w, status, map[string]any{"error": errObj})
}

func writeAnthropicError(w http.ResponseWriter, status int, message string) {
	if message == "" {
		message = http.StatusText(status)
	}
	writeJSON(w, status, map[string]any{
		"type": "error",
		"error": map[string]any{
			"type":    anthropicErrorType(status),
			"message": message,
		},
	})
}

func writeProtocolError(w http.ResponseWriter, protocol string, status int, message, code string) {
	status = normalizeStatusForProtocol(protocol, status)
	if protocol == protoAnthropic {
		writeAnthropicError(w, status, message)
		return
	}
	writeOpenAIError(w, status, message, code)
}

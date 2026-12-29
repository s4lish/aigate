package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"aigate/internal/config"
)

func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("آدرس Base URL الزامی است")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("آدرس Base URL معتبر نیست")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func openAIEndpoints(base string) (chat, root string) {
	if strings.HasSuffix(base, "/chat/completions") {
		root = strings.TrimSuffix(base, "/chat/completions")
		return base, root
	}
	u, err := url.Parse(base)
	if err != nil || strings.Trim(u.Path, "/") == "" {
		root = base + "/v1"
		return root + "/chat/completions", root
	}
	return base + "/chat/completions", base
}

func anthropicEndpoints(base string) (messages, root string) {
	if strings.HasSuffix(base, "/messages") {
		root = strings.TrimSuffix(base, "/messages")
		return base, root
	}
	u, err := url.Parse(base)
	p := ""
	if err == nil {
		p = strings.TrimRight(u.Path, "/")
	}
	if p == "" {
		root = base + "/v1"
		return root + "/messages", root
	}
	if strings.HasSuffix(p, "/v1") {
		return base + "/messages", base
	}
	root = base + "/v1"
	return root + "/messages", root
}

func chatEndpoint(p config.Provider) string {
	base := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	if p.Type == "anthropic" {
		m, _ := anthropicEndpoints(base)
		return m
	}
	c, _ := openAIEndpoints(base)
	return c
}

func modelEndpointCandidates(base, providerType string) []string {
	u, err := url.Parse(base)
	if err != nil {
		return nil
	}
	origin := u.Scheme + "://" + u.Host
	var root string
	if providerType == "anthropic" {
		_, root = anthropicEndpoints(base)
	} else {
		_, root = openAIEndpoints(base)
	}
	raw := []string{
		root + "/models",
		origin + "/api/v1/models",
		origin + "/v1/models",
		base + "/models",
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, c := range raw {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

func newHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{Transport: transport}
}

func setDiscoveryHeaders(req *http.Request, p config.Provider) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "AIGate/"+config.Version)
	key := strings.TrimSpace(p.APIKey)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("x-api-key", key)
	}
	if p.Type == "anthropic" {
		req.Header.Set("anthropic-version", "2023-06-01")
	}
}

func setChatHeaders(req *http.Request, p config.Provider, stream bool, anthropicVersion, anthropicBeta string) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AIGate/"+config.Version)
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	key := strings.TrimSpace(p.APIKey)
	if p.Type == "anthropic" {
		if key != "" {
			req.Header.Set("x-api-key", key)
			if !strings.EqualFold(req.URL.Hostname(), "api.anthropic.com") {
				req.Header.Set("Authorization", "Bearer "+key)
			}
		}
		ver := strings.TrimSpace(anthropicVersion)
		if ver == "" {
			ver = "2023-06-01"
		}
		req.Header.Set("anthropic-version", ver)
		if beta := strings.TrimSpace(anthropicBeta); beta != "" {
			req.Header.Set("anthropic-beta", beta)
		}
		return
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
}

func parseModelIDs(body []byte) []string {
	var ids []string
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		for _, existing := range ids {
			if existing == id {
				return
			}
		}
		ids = append(ids, id)
	}
	type modelItem struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	collect := func(items []modelItem) {
		for _, m := range items {
			if m.ID != "" {
				add(m.ID)
			} else {
				add(m.Name)
			}
		}
	}
	var obj struct {
		Data   []modelItem `json:"data"`
		Models []modelItem `json:"models"`
	}
	if err := json.Unmarshal(body, &obj); err == nil {
		collect(obj.Data)
		collect(obj.Models)
	}
	if len(ids) == 0 {
		var arr []modelItem
		if err := json.Unmarshal(body, &arr); err == nil {
			collect(arr)
		}
	}
	return ids
}

func discoverModels(ctx context.Context, client *http.Client, p config.Provider) ([]string, string, error) {
	base := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	if base == "" {
		return nil, "", errors.New("آدرس Base URL خالی است")
	}
	candidates := modelEndpointCandidates(base, p.Type)
	if len(candidates) == 0 {
		return nil, "", errors.New("آدرس Base URL معتبر نیست")
	}
	var failures []string
	for _, endpoint := range candidates {
		reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
		if err != nil {
			cancel()
			failures = append(failures, err.Error())
			continue
		}
		setDiscoveryHeaders(req, p)
		resp, err := client.Do(req)
		if err != nil {
			cancel()
			failures = append(failures, fmt.Sprintf("%s: %v", endpoint, err))
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		cancel()
		if readErr != nil {
			failures = append(failures, fmt.Sprintf("%s: read error", endpoint))
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			msg := extractErrorMessage(body)
			if msg == "" {
				msg = http.StatusText(resp.StatusCode)
			}
			failures = append(failures, fmt.Sprintf("%s → HTTP %d: %s", endpoint, resp.StatusCode, truncate(msg, 160)))
			continue
		}
		ids := parseModelIDs(body)
		if len(ids) == 0 {
			failures = append(failures, fmt.Sprintf("%s → پاسخ بدون مدل", endpoint))
			continue
		}
		return ids, endpoint, nil
	}
	return nil, "", fmt.Errorf("کشف مدلها ناموفق بود: %s", strings.Join(failures, " | "))
}

func parseRetryAfter(h string) time.Duration {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0
	}
	if secs, err := time.ParseDuration(h + "s"); err == nil {
		if secs < 0 {
			return 0
		}
		if secs > 5*time.Minute {
			return 5 * time.Minute
		}
		return secs
	}
	if t, err := http.ParseTime(h); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0
		}
		if d > 5*time.Minute {
			return 5 * time.Minute
		}
		return d
	}
	return 0
}

func isRetryableStatus(status int) bool {
	switch status {
	case 401, 403, 404, 408, 409, 425, 429:
		return true
	}
	return status >= 500
}

func isEventStream(resp *http.Response) bool {
	return strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream")
}

package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aigate/internal/config"
)

func fp(v float64) *float64 { return &v }

func TestCanTrustBillingWithSessionCookie(t *testing.T) {
	var mu sync.Mutex
	queriesServed := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "session=valid-cookie") {
			writeJSON(w, 401, map[string]any{"error": "Authentication failed"})
			return
		}
		switch r.URL.Path {
		case "/api/credits/balance":
			writeJSON(w, 200, map[string]any{"computeTokens": map[string]any{"available": "964.5"}})
		case "/api/queries":
			mu.Lock()
			queriesServed++
			mu.Unlock()
			if r.URL.Query().Get("page") == "1" {
				writeJSON(w, 200, map[string]any{
					"queries": []any{
						map[string]any{"costComputeTokens": "1.5", "promptTokens": 100, "completionTokens": 50, "status": "completed"},
						map[string]any{"costComputeTokens": 2, "promptTokens": "200", "completionTokens": 70, "status": "completed"},
					},
					"total": 2, "page": 1,
				})
				return
			}
			writeJSON(w, 200, map[string]any{"queries": []any{}, "total": 2, "page": 2})
		default:
			writeJSON(w, 404, map[string]any{"error": "not found"})
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	p := config.Provider{ID: "prv_can", Type: "openai", BaseURL: srv.URL + "/v1", APIKey: "ctai_key", SessionCookie: "Cookie: session=valid-cookie"}
	b := fetchCanTrustBilling(ctx, srv.Client(), p)
	if !b.OK || b.Source != "cantrust" || b.Currency != "credits" {
		t.Fatalf("unexpected billing: %+v", b)
	}
	if b.CreditsRemaining == nil || *b.CreditsRemaining != 964.5 {
		t.Fatalf("bad remaining: %+v", b.CreditsRemaining)
	}
	if b.CreditsUsed == nil || *b.CreditsUsed != 3.5 {
		t.Fatalf("bad used: %+v", b.CreditsUsed)
	}
	if b.CreditsTotal == nil || *b.CreditsTotal != 968 {
		t.Fatalf("bad total: %+v", b.CreditsTotal)
	}
	if b.UsageRequests == nil || *b.UsageRequests != 2 || b.UsageInputTokens == nil || *b.UsageInputTokens != 300 || b.UsageOutputTokens == nil || *b.UsageOutputTokens != 120 {
		t.Fatalf("bad usage: %+v", b)
	}

	// Missing cookie -> asks for session cookie
	p.SessionCookie = ""
	b = fetchCanTrustBilling(ctx, srv.Client(), p)
	if b.OK || !b.NeedsSession || !strings.Contains(b.Note, "کوکی") {
		t.Fatalf("expected needs_session without cookie: %+v", b)
	}

	// Invalid cookie -> needs_session with error
	p.SessionCookie = "session=expired"
	b = fetchCanTrustBilling(ctx, srv.Client(), p)
	if b.OK || !b.NeedsSession || !strings.Contains(b.Error, "منقضی") {
		t.Fatalf("expected expired session error: %+v", b)
	}
}

func TestOpenRouterAndOpenAIBilling(t *testing.T) {
	ctx := context.Background()

	// OpenRouter /api/v1/credits
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer or-key" {
			writeJSON(w, 401, map[string]any{"error": "unauthorized"})
			return
		}
		switch r.URL.Path {
		case "/api/v1/credits":
			writeJSON(w, 200, map[string]any{"data": map[string]any{"total_credits": 100.0, "total_usage": 25.5}})
		case "/api/v1/key":
			writeJSON(w, 200, map[string]any{"data": map[string]any{"limit": 50.0, "usage": 12.5, "limit_remaining": 37.5}})
		default:
			writeJSON(w, 404, map[string]any{"error": "not found"})
		}
	}))
	defer srv.Close()

	p := config.Provider{ID: "prv_or", Type: "openai", BaseURL: srv.URL + "/api/v1", APIKey: "or-key"}
	b, ok := fetchOpenRouterBilling(ctx, srv.Client(), p)
	if !ok || !b.OK || b.Currency != "USD" || b.Source != "openrouter" {
		t.Fatalf("unexpected openrouter billing: %+v ok=%v", b, ok)
	}
	if *b.CreditsTotal != 100 || *b.CreditsUsed != 25.5 || *b.CreditsRemaining != 74.5 {
		t.Fatalf("unexpected openrouter values: %+v", b)
	}

	// OpenRouter key fallback when /credits is unavailable
	srvKey := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/key":
			writeJSON(w, 200, map[string]any{"data": map[string]any{"limit": 50.0, "usage": 12.5, "limit_remaining": 37.5}})
		default:
			writeJSON(w, 404, map[string]any{"error": "not found"})
		}
	}))
	defer srvKey.Close()
	p.BaseURL = srvKey.URL + "/api/v1"
	b, ok = fetchOpenRouterBilling(ctx, srvKey.Client(), p)
	if !ok || !b.OK || b.CreditsRemaining == nil || *b.CreditsRemaining != 37.5 {
		t.Fatalf("openrouter key fallback failed: %+v ok=%v", b, ok)
	}

	// OpenAI-compatible billing endpoints
	srvBilling := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer billing-key" {
			writeJSON(w, 401, map[string]any{"error": "unauthorized"})
			return
		}
		switch r.URL.Path {
		case "/v1/dashboard/billing/subscription":
			writeJSON(w, 200, map[string]any{"hard_limit_usd": 100.0})
		case "/v1/dashboard/billing/usage":
			if r.URL.Query().Get("start_date") == "" || r.URL.Query().Get("end_date") == "" {
				writeJSON(w, 400, map[string]any{"error": "missing dates"})
				return
			}
			writeJSON(w, 200, map[string]any{"total_usage": 2550.0})
		default:
			writeJSON(w, 404, map[string]any{"error": "not found"})
		}
	}))
	defer srvBilling.Close()

	bp := config.Provider{ID: "prv_bill", Type: "openai", BaseURL: srvBilling.URL + "/v1", APIKey: "billing-key"}
	b, ok = fetchOpenAIBilling(ctx, srvBilling.Client(), bp)
	if !ok || !b.OK || b.Source != "openai-billing" || b.Currency != "USD" {
		t.Fatalf("unexpected openai billing: %+v ok=%v", b, ok)
	}
	if *b.CreditsTotal != 100 || *b.CreditsUsed != 25.5 || *b.CreditsRemaining != 74.5 {
		t.Fatalf("unexpected openai billing values: %+v", b)
	}
	// Generic provider dispatch should select openai-billing
	b = fetchProviderBilling(ctx, srvBilling.Client(), bp)
	if !b.OK || b.Source != "openai-billing" {
		t.Fatalf("dispatch did not pick openai billing: %+v", b)
	}

	// Unsupported provider: billing endpoints 404 -> graceful note
	srvNone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 404, map[string]any{"error": "not found"})
	}))
	defer srvNone.Close()
	np := config.Provider{ID: "prv_none", Type: "openai", BaseURL: srvNone.URL + "/v1", APIKey: "k"}
	b = fetchProviderBilling(ctx, srvNone.Client(), np)
	if b.OK || b.Source != "unsupported" || b.Note == "" {
		t.Fatalf("unexpected unsupported billing: %+v", b)
	}
}

func TestSessionCookieHiddenAndBillingRefreshAPI(t *testing.T) {
	var mu sync.Mutex
	var gotCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotCookie = r.Header.Get("Cookie")
		mu.Unlock()
		if !strings.Contains(r.Header.Get("Cookie"), "session=api-cookie") {
			writeJSON(w, 401, map[string]any{"error": "Authentication failed"})
			return
		}
		switch r.URL.Path {
		case "/api/credits/balance":
			writeJSON(w, 200, map[string]any{"computeTokens": map[string]any{"available": 1200}})
		case "/api/queries":
			writeJSON(w, 200, map[string]any{"queries": []any{}, "total": 0, "page": 1})
		default:
			writeJSON(w, 404, map[string]any{"error": "not found"})
		}
	}))
	defer srv.Close()

	env := newTestEnv(t, nil, nil)
	const secretCookie = "session=api-cookie"
	rec := doJSONRequest(t, env.app, http.MethodPost, "/api/providers", map[string]any{
		"name": "CanTrust Mock", "type": "openai", "base_url": srv.URL + "/v1", "api_key": "k",
		"models": []any{"m1"}, "session_cookie": "Cookie: " + secretCookie,
	}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secretCookie) {
		t.Fatalf("create response leaked session cookie")
	}
	var created struct {
		Provider struct {
			ID               string `json:"id"`
			HasSessionCookie bool   `json:"has_session_cookie"`
		} `json:"provider"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if !created.Provider.HasSessionCookie {
		t.Fatalf("has_session_cookie should be true")
	}
	id := created.Provider.ID
	cfg := env.store.Snapshot()
	if cfg.Providers[0].SessionCookie != secretCookie {
		t.Fatalf("session cookie not stored sanitized: %q", cfg.Providers[0].SessionCookie)
	}

	// Refresh billing via admin API
	rec = doJSONRequest(t, env.app, http.MethodPost, "/api/providers/"+id+"/billing/refresh", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("billing refresh failed: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secretCookie) {
		t.Fatalf("billing refresh leaked session cookie")
	}
	var refreshed struct {
		Billing ProviderBilling `json:"billing"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &refreshed); err != nil {
		t.Fatalf("bad billing json: %v", err)
	}
	if !refreshed.Billing.OK || refreshed.Billing.CreditsRemaining == nil || *refreshed.Billing.CreditsRemaining != 1200 {
		t.Fatalf("unexpected refreshed billing: %+v", refreshed.Billing)
	}
	mu.Lock()
	cookieSent := gotCookie
	mu.Unlock()
	if !strings.Contains(cookieSent, secretCookie) {
		t.Fatalf("billing request did not send cookie: %q", cookieSent)
	}

	// Overview includes billing but never the cookie
	rec = doJSONRequest(t, env.app, http.MethodGet, "/api/overview", nil, nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), secretCookie) || !strings.Contains(rec.Body.String(), `"billing"`) {
		t.Fatalf("overview billing/safety check failed: %s", rec.Body.String())
	}

	// Update with empty cookie keeps existing; clear_session_cookie removes it
	rec = doJSONRequest(t, env.app, http.MethodPut, "/api/providers/"+id, map[string]any{
		"name": "CanTrust Mock", "type": "openai", "base_url": srv.URL + "/v1", "session_cookie": "",
		"models": []any{"m1"},
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("update failed: %d %s", rec.Code, rec.Body.String())
	}
	if env.store.Snapshot().Providers[0].SessionCookie != secretCookie {
		t.Fatalf("blank session_cookie should preserve stored value")
	}
	rec = doJSONRequest(t, env.app, http.MethodPut, "/api/providers/"+id, map[string]any{
		"name": "CanTrust Mock", "type": "openai", "base_url": srv.URL + "/v1", "clear_session_cookie": true,
		"models": []any{"m1"},
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("clear cookie update failed: %d %s", rec.Code, rec.Body.String())
	}
	if env.store.Snapshot().Providers[0].SessionCookie != "" {
		t.Fatalf("clear_session_cookie did not clear cookie")
	}
}

func TestBillingPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "billing.json")
	m1 := NewBillingManager(nil)
	m1.SetPath(path)
	m1.set("prv_1", ProviderBilling{Source: "cantrust", OK: true, Currency: "credits", UpdatedAt: time.Now().UTC()})
	if err := m1.Save(); err != nil {
		t.Fatalf("save billing: %v", err)
	}
	m2 := NewBillingManager(nil)
	m2.SetPath(path)
	got := m2.Get("prv_1")
	if got == nil || !got.OK || got.Source != "cantrust" {
		t.Fatalf("billing not persisted: %+v", got)
	}
	m2.Delete("prv_1")
	if m2.Get("prv_1") != nil {
		t.Fatalf("billing not deleted")
	}
}

func TestExtractBalanceFieldsVariants(t *testing.T) {
	cases := []struct {
		body      string
		remaining *float64
	}{
		{`123.45`, fp(123.45)},
		{`"88.5"`, fp(88.5)},
		{`{"computeTokens":{"available":"964.5000"}}`, fp(964.5)},
		{`{"data":{"total_credits":10,"total_usage":4}}`, fp(6)},
		{`{"balance":"12.5"}`, fp(12.5)},
		{`{"available":7}`, fp(7)},
	}
	for _, tc := range cases {
		r, _, _, ok := parseFlexibleBalance([]byte(tc.body))
		if !ok || r == nil {
			t.Fatalf("could not parse %s: %+v", tc.body, r)
		}
		if fmt.Sprintf("%.2f", *r) != fmt.Sprintf("%.2f", *tc.remaining) {
			t.Fatalf("parse %s: got %v want %v", tc.body, *r, *tc.remaining)
		}
	}
}

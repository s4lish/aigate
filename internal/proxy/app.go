package proxy

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"aigate/internal/config"
)

const (
	maxRequestBodyBytes = 64 << 20
	adminCookieName     = "aigate_admin"
)

type App struct {
	store     *config.Store
	stats     *Stats
	billing   *BillingManager
	client    *http.Client
	startedAt time.Time

	rrMu sync.Mutex
	rr   map[string]uint64

	handler http.Handler
}

func NewApp(store *config.Store, stats *Stats, client *http.Client) *App {
	if client == nil {
		client = newHTTPClient()
	}
	a := &App{
		store:     store,
		stats:     stats,
		billing:   NewBillingManager(client),
		client:    client,
		startedAt: time.Now(),
		rr:        map[string]uint64{},
	}
	a.handler = a.buildHandler()
	return a
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.handler.ServeHTTP(w, r)
}

func (a *App) buildHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", a.handleHealthz)

	mux.HandleFunc("OPTIONS /v1/{rest...}", a.handleOptions)
	mux.HandleFunc("OPTIONS /v1", a.handleOptions)
	mux.HandleFunc("POST /v1/chat/completions", a.handleOpenAIChat)
	mux.HandleFunc("GET /v1/models", a.handleModels)
	mux.HandleFunc("GET /v1/models/{id...}", a.handleModelByID)
	mux.HandleFunc("GET /v1/v1/models", a.handleModels)
	mux.HandleFunc("GET /v1/v1/models/{id...}", a.handleModelByID)
	mux.HandleFunc("POST /v1/messages", a.handleAnthropicMessages)
	mux.HandleFunc("POST /v1/messages/count_tokens", a.handleAnthropicCountTokens)
	mux.HandleFunc("POST /v1/v1/messages", a.handleAnthropicMessages)
	mux.HandleFunc("POST /v1/v1/messages/count_tokens", a.handleAnthropicCountTokens)
	mux.HandleFunc("POST /claude/v1/messages", a.handleAnthropicMessages)
	mux.HandleFunc("POST /claude/v1/messages/count_tokens", a.handleAnthropicCountTokens)
	mux.HandleFunc("/v1/", a.handleV1NotFound)

	mux.HandleFunc("GET /api/auth/status", a.handleAuthStatus)
	mux.HandleFunc("POST /api/auth/login", a.handleAuthLogin)
	mux.HandleFunc("POST /api/auth/logout", a.handleAuthLogout)

	mux.HandleFunc("GET /api/overview", a.admin(a.handleOverview))
	mux.HandleFunc("GET /api/providers", a.admin(a.handleListProviders))
	mux.HandleFunc("POST /api/providers", a.admin(a.handleCreateProvider))
	mux.HandleFunc("POST /api/providers/probe", a.admin(a.handleProbeProvider))
	mux.HandleFunc("PUT /api/providers/{id}", a.admin(a.handleUpdateProvider))
	mux.HandleFunc("DELETE /api/providers/{id}", a.admin(a.handleDeleteProvider))
	mux.HandleFunc("POST /api/providers/{id}/toggle", a.admin(a.handleToggleProvider))
	mux.HandleFunc("POST /api/providers/{id}/refresh-models", a.admin(a.handleRefreshProviderModels))
	mux.HandleFunc("POST /api/providers/{id}/billing/refresh", a.admin(a.handleRefreshProviderBilling))
	mux.HandleFunc("GET /api/keys", a.admin(a.handleListKeys))
	mux.HandleFunc("POST /api/keys", a.admin(a.handleCreateKey))
	mux.HandleFunc("POST /api/keys/{id}/rotate", a.admin(a.handleRotateKey))
	mux.HandleFunc("DELETE /api/keys/{id}", a.admin(a.handleDeleteKey))
	mux.HandleFunc("GET /api/admin-token", a.admin(a.handleAdminToken))
	mux.HandleFunc("PUT /api/settings", a.admin(a.handleUpdateSettings))
	mux.HandleFunc("POST /api/stats/reset", a.admin(a.handleResetStats))
	mux.HandleFunc("/api/", a.handleAPINotFound)

	mux.Handle("/", a.staticHandler())

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			allowHeaders := "Authorization, Content-Type, x-api-key, api-key, anthropic-version, anthropic-beta, x-stainless-lang, x-stainless-package-version, x-stainless-os, x-stainless-arch, x-stainless-runtime, x-stainless-runtime-version, x-stainless-retry-count, x-stainless-timeout"
			if reqHeaders := r.Header.Get("Access-Control-Request-Headers"); reqHeaders != "" {
				allowHeaders = reqHeaders
			}
			w.Header().Set("Access-Control-Allow-Headers", allowHeaders)
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *App) handleOptions(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"version":        config.Version,
		"uptime_seconds": int64(time.Since(a.startedAt).Seconds()),
	})
}

func (a *App) handleAPINotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
}

func (a *App) handleV1NotFound(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if _, ok := a.authenticateAPI(r); !ok {
		writeProtocolError(w, protocolForPath(r), http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است", "invalid_api_key")
		return
	}
	writeProtocolError(w, protocolForPath(r), http.StatusNotFound, "این مسیر در AIGate پشتیبانی نمیشود", "not_found")
}

func (a *App) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.isAdmin(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "برای دسترسی به پنل مدیریت وارد شوید"})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "درخواست از مبدأ نامعتبر رد شد"})
			return
		}
		next(w, r)
	}
}

func (a *App) isAdmin(r *http.Request) bool {
	if isLoopbackAddr(r.RemoteAddr) {
		return true
	}
	if token := strings.TrimSpace(r.Header.Get("X-Admin-Token")); token != "" && a.store.CheckAdminToken(token) {
		return true
	}
	c, err := r.Cookie(adminCookieName)
	if err == nil && c.Value != "" {
		expected := sessionValue(a.store.AdminToken())
		if subtle.ConstantTimeCompare([]byte(c.Value), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

func sessionValue(adminToken string) string {
	mac := hmac.New(sha256.New, []byte(adminToken))
	mac.Write([]byte("aigate-admin-session-v1"))
	return hex.EncodeToString(mac.Sum(nil))
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func sameOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func (a *App) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	loopback := isLoopbackAddr(r.RemoteAddr)
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated":  a.isAdmin(r),
		"requires_login": !loopback && !a.isAdmin(r),
		"loopback":       loopback,
		"version":        config.Version,
	})
}

func (a *App) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if err := decodeJSONBody(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "بدنه درخواست معتبر نیست"})
		return
	}
	if !a.store.CheckAdminToken(strings.TrimSpace(in.Token)) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "توکن مدیریت نادرست است"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    sessionValue(a.store.AdminToken()),
		Path:     "/",
		MaxAge:   30 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) authenticateAPI(r *http.Request) (config.AccessKey, bool) {
	var candidates []string
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			candidates = append(candidates, strings.TrimSpace(parts[1]))
		} else {
			candidates = append(candidates, auth)
		}
	}
	for _, h := range []string{"x-api-key", "api-key"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" {
			candidates = append(candidates, v)
		}
	}
	q := r.URL.Query()
	for _, k := range []string{"key", "api_key"} {
		if v := strings.TrimSpace(q.Get(k)); v != "" {
			candidates = append(candidates, v)
		}
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if key, ok := a.store.ValidateAccessKey(c); ok {
			a.store.TouchAccessKey(key.ID, time.Now())
			return key, true
		}
	}
	return config.AccessKey{}, false
}

func protocolForPath(r *http.Request) string {
	p := r.URL.Path
	if strings.HasPrefix(p, "/v1/messages") || strings.HasPrefix(p, "/v1/v1/messages") || strings.HasPrefix(p, "/claude/") {
		return protoAnthropic
	}
	return protoOpenAI
}

func isAnthropicModelsRequest(r *http.Request) bool {
	if strings.TrimSpace(r.Header.Get("anthropic-version")) != "" {
		return true
	}
	if strings.TrimSpace(r.Header.Get("x-api-key")) != "" && strings.TrimSpace(r.Header.Get("Authorization")) == "" {
		return true
	}
	return false
}

func decodeJSONBody(r *http.Request, dst any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return errors.New("empty body")
	}
	return json.Unmarshal(body, dst)
}

func readRequestBody(w http.ResponseWriter, r *http.Request) ([]byte, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, http.StatusRequestEntityTooLarge, errors.New("حجم درخواست بیش از حد مجاز است")
		}
		return nil, http.StatusBadRequest, errors.New("خواندن بدنه درخواست ناموفق بود")
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil, http.StatusBadRequest, errors.New("بدنه درخواست خالی است")
	}
	return body, 0, nil
}

func (a *App) nextRoundRobin(model string, n int) int {
	if n <= 1 {
		return 0
	}
	a.rrMu.Lock()
	defer a.rrMu.Unlock()
	idx := a.rr[model] % uint64(n)
	a.rr[model]++
	return int(idx)
}

type candidate struct {
	Provider config.Provider
	Upstream string
}

func (a *App) candidates(model string) []candidate {
	cfg := a.store.Snapshot()
	var out []candidate
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		if target, ok := p.ModelTarget(model); ok {
			out = append(out, candidate{Provider: p, Upstream: target})
		}
	}
	return out
}

func (a *App) availableModelIDs(limit int) []string {
	cfg := a.store.Snapshot()
	seen := map[string]bool{}
	var out []string
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !seen[m.Name] {
				seen[m.Name] = true
				out = append(out, m.Name)
			}
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func withTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if d <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, d)
}

package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"aigate/internal/config"
)

var (
	errProviderNotFound = errors.New("پرووایدر یافت نشد")
	errKeyNotFound      = errors.New("کلید دسترسی یافت نشد")
)

type providerInput struct {
	Name               string          `json:"name"`
	Type               string          `json:"type"`
	BaseURL            string          `json:"base_url"`
	APIKey             string          `json:"api_key"`
	ClearAPIKey        bool            `json:"clear_api_key"`
	SessionCookie      string          `json:"session_cookie"`
	ClearSessionCookie bool            `json:"clear_session_cookie"`
	Models             json.RawMessage `json:"models"`
	Enabled            *bool           `json:"enabled"`
}

func normalizeProviderType(t string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "", "openai", "openai-compatible", "openai_compatible":
		return "openai", nil
	case "anthropic", "claude", "anthropic-compatible", "anthropic_compatible":
		return "anthropic", nil
	default:
		return "", errors.New("نوع پرووایدر باید openai یا anthropic باشد")
	}
}

func parseModelLines(lines []string) []config.ModelMap {
	seen := map[string]bool{}
	var out []config.ModelMap
	add := func(name, upstream string) {
		name = strings.TrimSpace(name)
		upstream = strings.TrimSpace(upstream)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		if upstream == name {
			upstream = ""
		}
		out = append(out, config.ModelMap{Name: name, Upstream: upstream})
	}
	for _, chunk := range lines {
		for _, line := range strings.Split(chunk, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			for _, part := range strings.Split(line, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				if i := strings.Index(part, "=>"); i >= 0 {
					add(part[:i], part[i+2:])
				} else {
					add(part, "")
				}
			}
		}
	}
	return out
}

func parseModelsInput(raw json.RawMessage) ([]config.ModelMap, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, errors.New("فهرست مدلها معتبر نیست")
		}
		return parseModelLines([]string{s}), nil
	}
	if trimmed[0] != '[' {
		return nil, errors.New("فهرست مدلها باید آرایهای از شناسهها یا اشیای {name, upstream} باشد")
	}
	var objs []struct {
		Name     string `json:"name"`
		Upstream string `json:"upstream"`
	}
	if err := json.Unmarshal(trimmed, &objs); err == nil {
		seen := map[string]bool{}
		var out []config.ModelMap
		for _, o := range objs {
			name := strings.TrimSpace(o.Name)
			upstream := strings.TrimSpace(o.Upstream)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			if upstream == name {
				upstream = ""
			}
			out = append(out, config.ModelMap{Name: name, Upstream: upstream})
		}
		return out, nil
	}
	var strs []string
	if err := json.Unmarshal(trimmed, &strs); err != nil {
		return nil, errors.New("فهرست مدلها معتبر نیست")
	}
	return parseModelLines(strs), nil
}

func (a *App) providerView(p config.Provider, now time.Time) map[string]any {
	models := make([]map[string]any, 0, len(p.Models))
	for _, m := range p.Models {
		target := m.Target()
		models = append(models, map[string]any{
			"name":     m.Name,
			"upstream": target,
			"aliased":  target != m.Name,
		})
	}
	return map[string]any{
		"id":                 p.ID,
		"name":               p.Name,
		"type":               p.Type,
		"base_url":           p.BaseURL,
		"api_key_masked":     config.MaskKey(p.APIKey),
		"has_api_key":        strings.TrimSpace(p.APIKey) != "",
		"has_session_cookie": strings.TrimSpace(p.SessionCookie) != "",
		"billing":            a.billing.Get(p.ID),
		"models":             models,
		"models_count":       len(p.Models),
		"enabled":            p.Enabled,
		"created_at":         p.CreatedAt,
		"chat_endpoint":      chatEndpoint(p),
		"stats":              a.stats.Provider(p.ID),
		"health":             a.stats.Health(p.ID, now),
	}
}

func (a *App) handleListProviders(w http.ResponseWriter, r *http.Request) {
	cfg := a.store.Snapshot()
	now := time.Now()
	views := make([]map[string]any, 0, len(cfg.Providers))
	for _, p := range cfg.Providers {
		views = append(views, a.providerView(p, now))
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": views})
}

func (a *App) handleCreateProvider(w http.ResponseWriter, r *http.Request) {
	var in providerInput
	if err := decodeJSONBody(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "بدنه درخواست معتبر نیست"})
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "نام پرووایدر الزامی است"})
		return
	}
	if utf8.RuneCountInString(name) > 80 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "نام پرووایدر حداکثر ۸۰ کاراکتر است"})
		return
	}
	typ, err := normalizeProviderType(in.Type)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	base, err := normalizeBaseURL(in.BaseURL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	apiKey := strings.TrimSpace(in.APIKey)
	models, err := parseModelsInput(in.Models)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if len(models) == 0 {
		probeProvider := config.Provider{Type: typ, BaseURL: base, APIKey: apiKey}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		ids, _, derr := discoverModels(ctx, a.client, probeProvider)
		cancel()
		if derr != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "کشف خودکار مدلها ناموفق بود؛ مدلها را دستی وارد کنید یا اتصال را بررسی کنید. " + derr.Error()})
			return
		}
		for _, id := range ids {
			models = append(models, config.ModelMap{Name: id})
		}
	}
	if len(models) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "حداقل یک مدل برای پرووایدر لازم است"})
		return
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	provider := config.Provider{
		ID:            config.NewID("prv_"),
		Name:          name,
		Type:          typ,
		BaseURL:       base,
		APIKey:        apiKey,
		SessionCookie: sanitizeCookie(in.SessionCookie),
		Models:        models,
		Enabled:       enabled,
		CreatedAt:     time.Now().UTC(),
	}
	err = a.store.Update(func(cfg *config.Config) error {
		for _, existing := range cfg.Providers {
			if strings.EqualFold(existing.Name, name) {
				return fmt.Errorf("پرووایدری با نام «%s» از قبل وجود دارد", name)
			}
		}
		cfg.Providers = append(cfg.Providers, provider)
		return nil
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"provider": a.providerView(provider, time.Now())})
}

func (a *App) handleUpdateProvider(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cfg := a.store.Snapshot()
	var existing *config.Provider
	for i := range cfg.Providers {
		if cfg.Providers[i].ID == id {
			cp := cfg.Providers[i]
			existing = &cp
			break
		}
	}
	if existing == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": errProviderNotFound.Error()})
		return
	}
	var in providerInput
	if err := decodeJSONBody(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "بدنه درخواست معتبر نیست"})
		return
	}
	updated := *existing
	billingAffecting := false
	if strings.TrimSpace(in.Name) != "" {
		name := strings.TrimSpace(in.Name)
		if utf8.RuneCountInString(name) > 80 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "نام پرووایدر حداکثر ۸۰ کاراکتر است"})
			return
		}
		updated.Name = name
	}
	if strings.TrimSpace(in.Type) != "" {
		typ, err := normalizeProviderType(in.Type)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if updated.Type != typ {
			billingAffecting = true
		}
		updated.Type = typ
	}
	if strings.TrimSpace(in.BaseURL) != "" {
		base, err := normalizeBaseURL(in.BaseURL)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if updated.BaseURL != base {
			billingAffecting = true
		}
		updated.BaseURL = base
	}
	if in.ClearAPIKey {
		if updated.APIKey != "" {
			billingAffecting = true
		}
		updated.APIKey = ""
	} else if key := strings.TrimSpace(in.APIKey); key != "" {
		if updated.APIKey != key {
			billingAffecting = true
		}
		updated.APIKey = key
	}
	if in.ClearSessionCookie {
		if updated.SessionCookie != "" {
			billingAffecting = true
		}
		updated.SessionCookie = ""
	} else if cookie := sanitizeCookie(in.SessionCookie); cookie != "" {
		if updated.SessionCookie != cookie {
			billingAffecting = true
		}
		updated.SessionCookie = cookie
	}
	if trimmed := bytes.TrimSpace(in.Models); len(trimmed) > 0 && string(trimmed) != "null" {
		models, err := parseModelsInput(in.Models)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if len(models) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "حداقل یک مدل برای پرووایدر لازم است"})
			return
		}
		updated.Models = models
	}
	if in.Enabled != nil {
		updated.Enabled = *in.Enabled
	}
	err := a.store.Update(func(c *config.Config) error {
		for i := range c.Providers {
			if c.Providers[i].ID != id {
				continue
			}
			for j, other := range c.Providers {
				if j != i && strings.EqualFold(other.Name, updated.Name) {
					return fmt.Errorf("پرووایدری با نام «%s» از قبل وجود دارد", updated.Name)
				}
			}
			c.Providers[i] = updated
			return nil
		}
		return errProviderNotFound
	})
	if err != nil {
		if errors.Is(err, errProviderNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	if billingAffecting {
		a.billing.Delete(id)
	}
	writeJSON(w, http.StatusOK, map[string]any{"provider": a.providerView(updated, time.Now())})
}

func (a *App) handleDeleteProvider(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := a.store.Update(func(c *config.Config) error {
		for i := range c.Providers {
			if c.Providers[i].ID == id {
				c.Providers = append(c.Providers[:i], c.Providers[i+1:]...)
				return nil
			}
		}
		return errProviderNotFound
	})
	if err != nil {
		if errors.Is(err, errProviderNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	a.stats.DeleteProvider(id)
	a.billing.Delete(id)
	a.rrMu.Lock()
	a.rr = map[string]uint64{}
	a.rrMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) handleToggleProvider(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	_ = decodeJSONBody(r, &in)
	var updated config.Provider
	err := a.store.Update(func(c *config.Config) error {
		for i := range c.Providers {
			if c.Providers[i].ID == id {
				if in.Enabled != nil {
					c.Providers[i].Enabled = *in.Enabled
				} else {
					c.Providers[i].Enabled = !c.Providers[i].Enabled
				}
				updated = c.Providers[i]
				return nil
			}
		}
		return errProviderNotFound
	})
	if err != nil {
		if errors.Is(err, errProviderNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"provider": a.providerView(updated, time.Now())})
}

func (a *App) handleRefreshProviderModels(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cfg := a.store.Snapshot()
	var provider *config.Provider
	for i := range cfg.Providers {
		if cfg.Providers[i].ID == id {
			cp := cfg.Providers[i]
			provider = &cp
			break
		}
	}
	if provider == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": errProviderNotFound.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	ids, _, err := discoverModels(ctx, a.client, *provider)
	cancel()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	existing := map[string]bool{}
	for _, m := range provider.Models {
		existing[m.Name] = true
		existing[m.Target()] = true
	}
	added := 0
	merged := append([]config.ModelMap{}, provider.Models...)
	for _, mid := range ids {
		if !existing[mid] {
			existing[mid] = true
			merged = append(merged, config.ModelMap{Name: mid})
			added++
		}
	}
	var updated config.Provider
	err = a.store.Update(func(c *config.Config) error {
		for i := range c.Providers {
			if c.Providers[i].ID == id {
				c.Providers[i].Models = merged
				updated = c.Providers[i]
				return nil
			}
		}
		return errProviderNotFound
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"added":      added,
		"discovered": len(ids),
		"total":      len(merged),
		"provider":   a.providerView(updated, time.Now()),
	})
}

func (a *App) handleRefreshProviderBilling(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cfg := a.store.Snapshot()
	var provider *config.Provider
	for i := range cfg.Providers {
		if cfg.Providers[i].ID == id {
			cp := cfg.Providers[i]
			provider = &cp
			break
		}
	}
	if provider == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": errProviderNotFound.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	b := a.billing.RefreshProvider(ctx, *provider)
	writeJSON(w, http.StatusOK, map[string]any{
		"billing":  b,
		"provider": a.providerView(*provider, time.Now()),
	})
}

func (a *App) handleProbeProvider(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		BaseURL string `json:"base_url"`
		APIKey  string `json:"api_key"`
	}
	if err := decodeJSONBody(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "بدنه درخواست معتبر نیست"})
		return
	}
	if in.ID != "" {
		cfg := a.store.Snapshot()
		for _, p := range cfg.Providers {
			if p.ID == in.ID {
				if strings.TrimSpace(in.Type) == "" {
					in.Type = p.Type
				}
				if strings.TrimSpace(in.BaseURL) == "" {
					in.BaseURL = p.BaseURL
				}
				if strings.TrimSpace(in.APIKey) == "" {
					in.APIKey = p.APIKey
				}
				break
			}
		}
	}
	typ, err := normalizeProviderType(in.Type)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	base, err := normalizeBaseURL(in.BaseURL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	p := config.Provider{Type: typ, BaseURL: base, APIKey: strings.TrimSpace(in.APIKey)}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	started := time.Now()
	ids, endpoint, derr := discoverModels(ctx, a.client, p)
	latency := time.Since(started).Milliseconds()
	if derr != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":            false,
			"error":         derr.Error(),
			"latency_ms":    latency,
			"chat_endpoint": chatEndpoint(p),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"models":        ids,
		"count":         len(ids),
		"endpoint":      endpoint,
		"latency_ms":    latency,
		"chat_endpoint": chatEndpoint(p),
	})
}

func (a *App) handleOverview(w http.ResponseWriter, r *http.Request) {
	cfg := a.store.Snapshot()
	now := time.Now()
	views := make([]map[string]any, 0, len(cfg.Providers))
	enabledCount := 0
	for _, p := range cfg.Providers {
		if p.Enabled {
			enabledCount++
		}
		views = append(views, a.providerView(p, now))
	}

	type modelAgg struct {
		ID        string
		Providers []map[string]any
	}
	index := map[string]int{}
	var models []modelAgg
	for _, p := range cfg.Providers {
		for _, m := range p.Models {
			idx, ok := index[m.Name]
			if !ok {
				idx = len(models)
				index[m.Name] = idx
				models = append(models, modelAgg{ID: m.Name})
			}
			models[idx].Providers = append(models[idx].Providers, map[string]any{
				"id":       p.ID,
				"name":     p.Name,
				"type":     p.Type,
				"enabled":  p.Enabled,
				"upstream": m.Target(),
			})
		}
	}
	modelViews := make([]map[string]any, 0, len(models))
	for _, m := range models {
		enabledProviders := 0
		for _, p := range m.Providers {
			if enabled, _ := p["enabled"].(bool); enabled {
				enabledProviders++
			}
		}
		modelViews = append(modelViews, map[string]any{
			"id":                m.ID,
			"providers":         m.Providers,
			"enabled_providers": enabledProviders,
			"rr":                enabledProviders > 1,
		})
	}

	totals := a.stats.Totals()
	avgLatency := int64(0)
	if totals.Requests > 0 {
		avgLatency = totals.TotalLatencyMs / totals.Requests
	}
	recent := a.stats.Recent()
	if len(recent) > 60 {
		recent = recent[:60]
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":           config.Version,
		"uptime_seconds":    int64(time.Since(a.startedAt).Seconds()),
		"providers":         views,
		"provider_count":    len(cfg.Providers),
		"enabled_providers": enabledCount,
		"models":            modelViews,
		"model_count":       len(modelViews),
		"totals":            totals,
		"avg_latency_ms":    avgLatency,
		"buckets":           a.stats.Last24Hours(now),
		"recent":            recent,
		"settings":          cfg.Settings,
		"keys_count":        len(cfg.AccessKeys),
	})
}

func (a *App) handleAdminToken(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"admin_token": a.store.AdminToken()})
}

func (a *App) handleListKeys(w http.ResponseWriter, r *http.Request) {
	cfg := a.store.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{"keys": cfg.AccessKeys})
}

func (a *App) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	_ = decodeJSONBody(r, &in)
	if utf8.RuneCountInString(strings.TrimSpace(in.Name)) > 60 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "نام کلید حداکثر ۶۰ کاراکتر است"})
		return
	}
	entry := config.NewAccessKeyEntry(in.Name)
	err := a.store.Update(func(c *config.Config) error {
		c.AccessKeys = append(c.AccessKeys, entry)
		return nil
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"key": entry})
}

func (a *App) handleRotateKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var updated config.AccessKey
	err := a.store.Update(func(c *config.Config) error {
		for i := range c.AccessKeys {
			if c.AccessKeys[i].ID == id {
				c.AccessKeys[i].Key = config.NewAccessKey()
				c.AccessKeys[i].LastUsedAt = nil
				updated = c.AccessKeys[i]
				return nil
			}
		}
		return errKeyNotFound
	})
	if err != nil {
		if errors.Is(err, errKeyNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": updated})
}

func (a *App) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := a.store.Update(func(c *config.Config) error {
		for i := range c.AccessKeys {
			if c.AccessKeys[i].ID == id {
				if len(c.AccessKeys) <= 1 {
					return errors.New("حداقل یک کلید دسترسی باید باقی بماند")
				}
				c.AccessKeys = append(c.AccessKeys[:i], c.AccessKeys[i+1:]...)
				return nil
			}
		}
		return errKeyNotFound
	})
	if err != nil {
		if errors.Is(err, errKeyNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var in config.Settings
	if err := decodeJSONBody(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "بدنه درخواست معتبر نیست"})
		return
	}
	if in.MaxRetries < 0 || in.MaxRetries > 10 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "تعداد تلاش مجدد باید بین ۰ تا ۱۰ باشد"})
		return
	}
	if in.CooldownSeconds < 1 || in.CooldownSeconds > 600 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "مدت استراحت پرووایدر باید بین ۱ تا ۶۰۰ ثانیه باشد"})
		return
	}
	if in.FailureThreshold < 1 || in.FailureThreshold > 20 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "آستانه خطا باید بین ۱ تا ۲۰ باشد"})
		return
	}
	if in.DefaultMaxTokens < 1 || in.DefaultMaxTokens > 200000 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "حداکثر توکن پیشفرض باید بین ۱ تا ۲۰۰۰۰۰ باشد"})
		return
	}
	err := a.store.Update(func(c *config.Config) error {
		c.Settings = in
		return nil
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": in})
}

func (a *App) handleResetStats(w http.ResponseWriter, r *http.Request) {
	if err := a.stats.Reset(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "پاکسازی آمار ناموفق بود"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

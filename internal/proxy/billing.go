package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"aigate/internal/config"
)

type ProviderBilling struct {
	Source            string    `json:"source,omitempty"`
	OK                bool      `json:"ok"`
	NeedsSession      bool      `json:"needs_session,omitempty"`
	Currency          string    `json:"currency,omitempty"`
	CreditsRemaining  *float64  `json:"credits_remaining,omitempty"`
	CreditsUsed       *float64  `json:"credits_used,omitempty"`
	CreditsTotal      *float64  `json:"credits_total,omitempty"`
	UsageRequests     *int64    `json:"usage_requests,omitempty"`
	UsageInputTokens  *int64    `json:"usage_input_tokens,omitempty"`
	UsageOutputTokens *int64    `json:"usage_output_tokens,omitempty"`
	UpdatedAt         time.Time `json:"updated_at"`
	Error             string    `json:"error,omitempty"`
	Note              string    `json:"note,omitempty"`
}

func cloneBilling(b ProviderBilling) ProviderBilling {
	out := b
	if b.CreditsRemaining != nil {
		v := *b.CreditsRemaining
		out.CreditsRemaining = &v
	}
	if b.CreditsUsed != nil {
		v := *b.CreditsUsed
		out.CreditsUsed = &v
	}
	if b.CreditsTotal != nil {
		v := *b.CreditsTotal
		out.CreditsTotal = &v
	}
	if b.UsageRequests != nil {
		v := *b.UsageRequests
		out.UsageRequests = &v
	}
	if b.UsageInputTokens != nil {
		v := *b.UsageInputTokens
		out.UsageInputTokens = &v
	}
	if b.UsageOutputTokens != nil {
		v := *b.UsageOutputTokens
		out.UsageOutputTokens = &v
	}
	return out
}

type BillingManager struct {
	mu     sync.RWMutex
	client *http.Client
	path   string
	data   map[string]ProviderBilling
}

func NewBillingManager(client *http.Client) *BillingManager {
	if client == nil {
		client = newHTTPClient()
	}
	return &BillingManager{client: client, data: map[string]ProviderBilling{}}
}

func (m *BillingManager) SetPath(path string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.path = path
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var loaded map[string]ProviderBilling
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return
	}
	for id, b := range loaded {
		m.data[id] = cloneBilling(b)
	}
}

func (m *BillingManager) Get(providerID string) *ProviderBilling {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.data[providerID]
	if !ok {
		return nil
	}
	cp := cloneBilling(b)
	return &cp
}

func (m *BillingManager) Delete(providerID string) {
	m.mu.Lock()
	delete(m.data, providerID)
	m.mu.Unlock()
	_ = m.Save()
}

func (m *BillingManager) set(providerID string, b ProviderBilling) {
	m.mu.Lock()
	m.data[providerID] = cloneBilling(b)
	m.mu.Unlock()
	_ = m.Save()
}

func (m *BillingManager) Save() error {
	m.mu.RLock()
	path := m.path
	raw, err := json.MarshalIndent(m.data, "", "  ")
	m.mu.RUnlock()
	if err != nil || path == "" {
		return err
	}
	raw = append(raw, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "billing-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		if writeErr := os.WriteFile(path, raw, 0o600); writeErr != nil {
			return writeErr
		}
	}
	return nil
}

func (m *BillingManager) RefreshProvider(ctx context.Context, p config.Provider) ProviderBilling {
	b := fetchProviderBilling(ctx, m.client, p)
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = time.Now().UTC()
	}
	m.set(p.ID, b)
	return b
}

func (a *App) LoadBilling(path string) {
	a.billing.SetPath(path)
}

func (a *App) SaveBilling() {
	_ = a.billing.Save()
}

func (a *App) RunBilling(ctx context.Context) {
	refreshAll := func() {
		cfg := a.store.Snapshot()
		var wg sync.WaitGroup
		for _, p := range cfg.Providers {
			p := p
			wg.Add(1)
			go func() {
				defer wg.Done()
				rctx, cancel := context.WithTimeout(ctx, 25*time.Second)
				defer cancel()
				_ = a.billing.RefreshProvider(rctx, p)
			}()
		}
		wg.Wait()
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(700 * time.Millisecond):
	}
	refreshAll()
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refreshAll()
		}
	}
}

type flexNumber struct {
	Set   bool
	Value float64
}

func (n *flexNumber) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		return nil
	}
	s = strings.Trim(s, "\"")
	s = strings.ReplaceAll(s, ",", "")
	if s == "" {
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	n.Set = true
	n.Value = f
	return nil
}

func toFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	case string:
		s := strings.ReplaceAll(strings.TrimSpace(t), ",", "")
		f, err := strconv.ParseFloat(s, 64)
		return f, err == nil
	}
	return 0, false
}

func lookupFold(m map[string]any, keys ...string) (any, bool) {
	for k, v := range m {
		lk := strings.ToLower(k)
		for _, want := range keys {
			if lk == strings.ToLower(want) {
				return v, true
			}
		}
	}
	return nil, false
}

func extractBalanceFields(v any) (remaining, used, total *float64) {
	merge := func(r, u, t *float64) {
		if remaining == nil && r != nil {
			remaining = r
		}
		if used == nil && u != nil {
			used = u
		}
		if total == nil && t != nil {
			total = t
		}
	}
	switch t := v.(type) {
	case float64:
		x := t
		return &x, nil, nil
	case string:
		if f, ok := toFloat(t); ok {
			return &f, nil, nil
		}
		return nil, nil, nil
	case map[string]any:
		for _, nestedKey := range []string{"data", "computeTokens", "credits", "balance", "quota", "wallet"} {
			if nested, ok := lookupFold(t, nestedKey); ok {
				if _, isMap := nested.(map[string]any); isMap {
					r, u, tot := extractBalanceFields(nested)
					merge(r, u, tot)
				}
			}
		}
		if val, ok := lookupFold(t, "available", "remaining", "credits_remaining", "credit_balance", "available_credits", "credits_available"); ok {
			if f, ok := toFloat(val); ok {
				merge(&f, nil, nil)
			}
		}
		if val, ok := lookupFold(t, "balance", "credits"); ok {
			if f, ok := toFloat(val); ok {
				merge(&f, nil, nil)
			}
		}
		if val, ok := lookupFold(t, "used", "spent", "consumed", "credits_used", "used_credits", "total_usage", "usage"); ok {
			if f, ok := toFloat(val); ok {
				merge(nil, &f, nil)
			}
		}
		if val, ok := lookupFold(t, "total", "total_credits", "credits_total", "limit", "hard_limit_usd"); ok {
			if f, ok := toFloat(val); ok {
				merge(nil, nil, &f)
			}
		}
		if remaining == nil && total != nil && used != nil {
			r := *total - *used
			if r < 0 {
				r = 0
			}
			remaining = &r
		}
	}
	return remaining, used, total
}

func parseFlexibleBalance(body []byte) (*float64, *float64, *float64, bool) {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, nil, nil, false
	}
	r, u, t := extractBalanceFields(v)
	if r == nil && u == nil && t == nil {
		return nil, nil, nil, false
	}
	return r, u, t, true
}

func hostOf(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func apiOrigin(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func sanitizeCookie(raw string) string {
	c := strings.TrimSpace(raw)
	lower := strings.ToLower(c)
	if strings.HasPrefix(lower, "cookie:") {
		c = strings.TrimSpace(c[len("cookie:"):])
	}
	c = strings.ReplaceAll(c, "\r", " ")
	c = strings.ReplaceAll(c, "\n", " ")
	return strings.TrimSpace(c)
}

func billingGet(ctx context.Context, client *http.Client, endpoint string, headers map[string]string) (int, []byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "AIGate/"+config.Version)
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

func fetchProviderBilling(ctx context.Context, client *http.Client, p config.Provider) ProviderBilling {
	now := time.Now().UTC()
	host := strings.ToLower(hostOf(p.BaseURL))
	if strings.Contains(host, "cantrustai") || sanitizeCookie(p.SessionCookie) != "" {
		b := fetchCanTrustBilling(ctx, client, p)
		b.UpdatedAt = now
		return b
	}
	if strings.Contains(host, "openrouter.ai") {
		b, _ := fetchOpenRouterBilling(ctx, client, p)
		b.UpdatedAt = now
		return b
	}
	if p.Type == "openai" {
		if b, ok := fetchOpenAIBilling(ctx, client, p); ok {
			b.UpdatedAt = now
			return b
		}
		if b, ok := fetchOpenRouterBilling(ctx, client, p); ok {
			b.UpdatedAt = now
			return b
		}
		return ProviderBilling{
			Source:    "unsupported",
			UpdatedAt: now,
			Note:      "این پرووایدر API اعتبار/مصرف سازگار ارائه نمی‌کند؛ مصرف محلی AIGate نمایش داده می‌شود.",
		}
	}
	return ProviderBilling{
		Source:    "unsupported",
		UpdatedAt: now,
		Note:      "API این پرووایدر اعتبار حساب را برنمی‌گرداند؛ مصرف توکن از آمار محلی AIGate نمایش داده می‌شود.",
	}
}

func fetchCanTrustBilling(ctx context.Context, client *http.Client, p config.Provider) ProviderBilling {
	out := ProviderBilling{Source: "cantrust", Currency: "credits"}
	cookie := sanitizeCookie(p.SessionCookie)
	if cookie == "" {
		out.NeedsSession = true
		out.Note = "برای نمایش اعتبار و مصرف CanTrust، کوکی نشست وب را در ویرایش پرووایدر وارد کنید."
		return out
	}
	origin := apiOrigin(p.BaseURL)
	if origin == "" {
		out.Error = "آدرس پرووایدر معتبر نیست"
		return out
	}
	headers := map[string]string{
		"Cookie":  cookie,
		"Origin":  "https://cantrustai.xyz",
		"Referer": "https://cantrustai.xyz/dashboard",
	}
	status, body, err := billingGet(ctx, client, origin+"/api/credits/balance", headers)
	if err != nil {
		out.Error = "خطای اتصال به CanTrust: " + err.Error()
		return out
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		out.NeedsSession = true
		out.Error = "نشست وب CanTrust منقضی یا نامعتبر است؛ کوکی جدید را وارد کنید."
		return out
	}
	if status < 200 || status >= 300 {
		out.Error = fmt.Sprintf("خطای دریافت اعتبار CanTrust (HTTP %d)", status)
		return out
	}
	rem, used, total, ok := parseFlexibleBalance(body)
	if !ok {
		out.Error = "ساختار پاسخ اعتبار CanTrust قابل تشخیص نبود"
		return out
	}
	out.CreditsRemaining = rem
	out.CreditsUsed = used
	out.CreditsTotal = total
	out.OK = true

	reqs, inTok, outTok, costSum, partial, qerr := fetchCanTrustUsage(ctx, client, origin, headers)
	if qerr != nil {
		if out.CreditsUsed == nil {
			out.Note = "اعتبار باقی‌مانده دریافت شد؛ تاریخچهٔ مصرف در دسترس نبود."
		}
		return out
	}
	out.UsageRequests = &reqs
	out.UsageInputTokens = &inTok
	out.UsageOutputTokens = &outTok
	if out.CreditsUsed == nil {
		out.CreditsUsed = &costSum
	}
	if partial && reqs > 0 {
		out.Note = fmt.Sprintf("مصرف از %d درخواست اخیر محاسبه شده است.", reqs)
	}
	if out.CreditsTotal == nil && !partial && out.CreditsRemaining != nil && out.CreditsUsed != nil {
		t := *out.CreditsRemaining + *out.CreditsUsed
		out.CreditsTotal = &t
	}
	return out
}

func fetchCanTrustUsage(ctx context.Context, client *http.Client, origin string, headers map[string]string) (requests, inputTokens, outputTokens int64, costSum float64, partial bool, err error) {
	const pageSize = 100
	const maxPages = 20
	var fetched int64
	var total int64
	var totalSet bool
	var lastErr error
	for page := 1; page <= maxPages; page++ {
		endpoint := fmt.Sprintf("%s/api/queries?page=%d&pageSize=%d", origin, page, pageSize)
		status, body, reqErr := billingGet(ctx, client, endpoint, headers)
		if reqErr != nil {
			lastErr = reqErr
			break
		}
		if status == http.StatusUnauthorized || status == http.StatusForbidden {
			lastErr = fmt.Errorf("unauthorized")
			break
		}
		if status < 200 || status >= 300 {
			lastErr = fmt.Errorf("HTTP %d", status)
			break
		}
		var resp struct {
			Queries []struct {
				Cost       flexNumber `json:"costComputeTokens"`
				Prompt     flexNumber `json:"promptTokens"`
				Completion flexNumber `json:"completionTokens"`
			} `json:"queries"`
			Total flexNumber `json:"total"`
		}
		if json.Unmarshal(body, &resp) != nil {
			lastErr = fmt.Errorf("invalid response")
			break
		}
		if resp.Total.Set {
			total = int64(resp.Total.Value)
			totalSet = true
		}
		if len(resp.Queries) == 0 {
			break
		}
		for _, q := range resp.Queries {
			costSum += q.Cost.Value
			inputTokens += int64(q.Prompt.Value)
			outputTokens += int64(q.Completion.Value)
		}
		fetched += int64(len(resp.Queries))
		if totalSet && fetched >= total {
			break
		}
		if len(resp.Queries) < pageSize {
			break
		}
	}
	if fetched == 0 && lastErr != nil {
		return 0, 0, 0, 0, false, lastErr
	}
	requests = fetched
	if totalSet {
		requests = total
	}
	partial = totalSet && fetched < total
	if !totalSet && fetched >= pageSize*maxPages {
		partial = true
	}
	return requests, inputTokens, outputTokens, costSum, partial, nil
}

func fetchOpenRouterBilling(ctx context.Context, client *http.Client, p config.Provider) (ProviderBilling, bool) {
	out := ProviderBilling{Source: "openrouter", Currency: "USD"}
	key := strings.TrimSpace(p.APIKey)
	if key == "" {
		out.Error = "کلید API ثبت نشده است"
		return out, false
	}
	origin := apiOrigin(p.BaseURL)
	if origin == "" {
		out.Error = "آدرس پرووایدر معتبر نیست"
		return out, false
	}
	headers := map[string]string{"Authorization": "Bearer " + key}
	status, body, err := billingGet(ctx, client, origin+"/api/v1/credits", headers)
	if err != nil {
		out.Error = "خطای اتصال به پرووایدر: " + err.Error()
		return out, false
	}
	if status == 200 {
		var v struct {
			Data struct {
				TotalCredits flexNumber `json:"total_credits"`
				TotalUsage   flexNumber `json:"total_usage"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &v) == nil && (v.Data.TotalCredits.Set || v.Data.TotalUsage.Set) {
			total := v.Data.TotalCredits.Value
			used := v.Data.TotalUsage.Value
			rem := total - used
			if rem < 0 {
				rem = 0
			}
			out.CreditsTotal = &total
			out.CreditsUsed = &used
			out.CreditsRemaining = &rem
			out.OK = true
			return out, true
		}
	}
	status, body, err = billingGet(ctx, client, origin+"/api/v1/key", headers)
	if err != nil {
		out.Error = "خطای اتصال به پرووایدر: " + err.Error()
		return out, false
	}
	if status == 200 {
		var v struct {
			Data struct {
				Limit          *flexNumber `json:"limit"`
				Usage          flexNumber  `json:"usage"`
				LimitRemaining *flexNumber `json:"limit_remaining"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &v) == nil && (v.Data.Usage.Set || v.Data.LimitRemaining != nil || v.Data.Limit != nil) {
			if v.Data.Limit != nil && v.Data.Limit.Set {
				t := v.Data.Limit.Value
				out.CreditsTotal = &t
			}
			if v.Data.Usage.Set {
				u := v.Data.Usage.Value
				out.CreditsUsed = &u
			}
			if v.Data.LimitRemaining != nil && v.Data.LimitRemaining.Set {
				r := v.Data.LimitRemaining.Value
				out.CreditsRemaining = &r
			} else if out.CreditsTotal != nil && out.CreditsUsed != nil {
				r := *out.CreditsTotal - *out.CreditsUsed
				if r < 0 {
					r = 0
				}
				out.CreditsRemaining = &r
			}
			out.OK = true
			return out, true
		}
	}
	if status == 401 || status == 403 {
		out.Error = "کلید API نامعتبر است"
	} else {
		out.Error = fmt.Sprintf("HTTP %d", status)
	}
	return out, false
}

func fetchOpenAIBilling(ctx context.Context, client *http.Client, p config.Provider) (ProviderBilling, bool) {
	out := ProviderBilling{Source: "openai-billing", Currency: "USD"}
	key := strings.TrimSpace(p.APIKey)
	if key == "" {
		out.Error = "کلید API ثبت نشده است"
		return out, false
	}
	base := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	_, root := openAIEndpoints(base)
	if root == "" {
		return out, false
	}
	headers := map[string]string{"Authorization": "Bearer " + key}
	status, body, err := billingGet(ctx, client, root+"/dashboard/billing/subscription", headers)
	subOK := false
	if err == nil && status == 200 {
		var sub struct {
			HardLimitUSD       flexNumber `json:"hard_limit_usd"`
			SystemHardLimitUSD flexNumber `json:"system_hard_limit_usd"`
		}
		if json.Unmarshal(body, &sub) == nil {
			if sub.HardLimitUSD.Set {
				t := sub.HardLimitUSD.Value
				out.CreditsTotal = &t
				subOK = true
			} else if sub.SystemHardLimitUSD.Set {
				t := sub.SystemHardLimitUSD.Value
				out.CreditsTotal = &t
				subOK = true
			}
		}
	}
	now := time.Now().UTC()
	start := now.AddDate(0, 0, -99).Format("2006-01-02")
	end := now.AddDate(0, 0, 1).Format("2006-01-02")
	usageEndpoint := fmt.Sprintf("%s/dashboard/billing/usage?start_date=%s&end_date=%s", root, start, end)
	status, body, err = billingGet(ctx, client, usageEndpoint, headers)
	usageOK := false
	if err == nil && status == 200 {
		var u struct {
			TotalUsage flexNumber `json:"total_usage"`
		}
		if json.Unmarshal(body, &u) == nil && u.TotalUsage.Set {
			used := u.TotalUsage.Value / 100.0
			out.CreditsUsed = &used
			usageOK = true
		}
	}
	if !subOK && !usageOK {
		return out, false
	}
	if subOK && usageOK && out.CreditsTotal != nil && out.CreditsUsed != nil {
		rem := *out.CreditsTotal - *out.CreditsUsed
		if rem < 0 {
			rem = 0
		}
		out.CreditsRemaining = &rem
	}
	out.OK = true
	if !usageOK {
		out.Note = "سقف اعتبار دریافت شد؛ مصرف از endpoint usage در دسترس نبود."
	} else if !subOK {
		out.Note = "مصرف دریافت شد؛ سقف اعتبار از endpoint subscription در دسترس نبود."
	}
	return out, true
}

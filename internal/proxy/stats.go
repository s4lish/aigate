package proxy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"aigate/internal/config"
)

type ProviderStats struct {
	Requests       int64      `json:"requests"`
	Successes      int64      `json:"successes"`
	Failures       int64      `json:"failures"`
	InputTokens    int64      `json:"input_tokens"`
	OutputTokens   int64      `json:"output_tokens"`
	TotalLatencyMs int64      `json:"total_latency_ms"`
	LastLatencyMs  int64      `json:"last_latency_ms"`
	LastError      string     `json:"last_error,omitempty"`
	LastErrorAt    *time.Time `json:"last_error_at,omitempty"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
}

type Totals struct {
	Requests       int64 `json:"requests"`
	Successes      int64 `json:"successes"`
	Failures       int64 `json:"failures"`
	InputTokens    int64 `json:"input_tokens"`
	OutputTokens   int64 `json:"output_tokens"`
	TotalLatencyMs int64 `json:"total_latency_ms"`
}

type Bucket struct {
	Hour         int64 `json:"hour"`
	Requests     int64 `json:"requests"`
	Successes    int64 `json:"successes"`
	Failures     int64 `json:"failures"`
	InputTokens  int64 `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
}

type RequestLog struct {
	ID           string    `json:"id"`
	Time         time.Time `json:"time"`
	Protocol     string    `json:"protocol"`
	Endpoint     string    `json:"endpoint"`
	Model        string    `json:"model"`
	ProviderID   string    `json:"provider_id,omitempty"`
	ProviderName string    `json:"provider_name,omitempty"`
	Stream       bool      `json:"stream"`
	Status       int       `json:"status"`
	Success      bool      `json:"success"`
	LatencyMs    int64     `json:"latency_ms"`
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`
	Attempts     int       `json:"attempts"`
	Error        string    `json:"error,omitempty"`
}

type HealthView struct {
	Status              string     `json:"status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	CooldownUntil       *time.Time `json:"cooldown_until,omitempty"`
	LastStatus          int        `json:"last_status,omitempty"`
	LastError           string     `json:"last_error,omitempty"`
	LastErrorAt         *time.Time `json:"last_error_at,omitempty"`
	LastAttemptAt       *time.Time `json:"last_attempt_at,omitempty"`
}

type providerHealth struct {
	ConsecutiveFailures int
	CooldownUntil       time.Time
	LastStatus          int
	LastError           string
	LastErrorAt         time.Time
	LastAttemptAt       time.Time
}

type AttemptResult struct {
	ProviderID string
	Success    bool
	Retryable  bool
	Penalize   bool
	Immediate  bool
	Cooldown   time.Duration
	Threshold  int
	Status     int
	Error      string
	Latency    time.Duration
	Usage      Usage
}

type Stats struct {
	mu        sync.Mutex
	path      string
	providers map[string]*ProviderStats
	health    map[string]*providerHealth
	totals    Totals
	buckets   map[int64]*Bucket
	recent    []RequestLog
	dirty     bool
}

type statsFile struct {
	Providers map[string]*ProviderStats `json:"providers"`
	Totals    Totals                    `json:"totals"`
	Buckets   map[string]*Bucket        `json:"buckets"`
	Recent    []RequestLog              `json:"recent"`
}

const maxRecentLogs = 200

func NewStats(path string) (*Stats, error) {
	s := &Stats{
		path:      path,
		providers: map[string]*ProviderStats{},
		health:    map[string]*providerHealth{},
		buckets:   map[int64]*Bucket{},
		recent:    []RequestLog{},
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	var file statsFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return s, err
	}
	if file.Providers != nil {
		s.providers = file.Providers
	}
	s.totals = file.Totals
	for k, b := range file.Buckets {
		hour, convErr := strconv.ParseInt(k, 10, 64)
		if convErr == nil && b != nil {
			b.Hour = hour
			s.buckets[hour] = b
		}
	}
	if file.Recent != nil {
		s.recent = file.Recent
		if len(s.recent) > maxRecentLogs {
			s.recent = s.recent[len(s.recent)-maxRecentLogs:]
		}
	}
	nowHour := time.Now().UTC().Truncate(time.Hour).Unix()
	for h := range s.buckets {
		if h < nowHour-48*3600 {
			delete(s.buckets, h)
		}
	}
	return s, nil
}

func (s *Stats) RecordAttempt(res AttemptResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	ps := s.providers[res.ProviderID]
	if ps == nil {
		ps = &ProviderStats{}
		s.providers[res.ProviderID] = ps
	}
	ps.Requests++
	ms := res.Latency.Milliseconds()
	ps.LastLatencyMs = ms
	ps.TotalLatencyMs += ms
	t := now
	ps.LastUsedAt = &t
	h := s.health[res.ProviderID]
	if h == nil {
		h = &providerHealth{}
		s.health[res.ProviderID] = h
	}
	h.LastAttemptAt = now
	h.LastStatus = res.Status
	if res.Success {
		ps.Successes++
		ps.InputTokens += int64(res.Usage.InputTokens)
		ps.OutputTokens += int64(res.Usage.OutputTokens)
		h.ConsecutiveFailures = 0
		h.CooldownUntil = time.Time{}
		h.LastError = ""
		h.LastErrorAt = time.Time{}
		s.dirty = true
		return
	}
	ps.Failures++
	if res.Error != "" {
		ps.LastError = truncate(res.Error, 400)
		et := now
		ps.LastErrorAt = &et
		h.LastError = truncate(res.Error, 400)
		h.LastErrorAt = now
	}
	if res.Penalize {
		h.ConsecutiveFailures++
		threshold := res.Threshold
		if threshold <= 0 {
			threshold = 1
		}
		if res.Immediate || h.ConsecutiveFailures >= threshold {
			cd := res.Cooldown
			if cd <= 0 {
				cd = 30 * time.Second
			}
			if cd > 5*time.Minute {
				cd = 5 * time.Minute
			}
			h.CooldownUntil = now.Add(cd)
		}
	}
	s.dirty = true
}

func (s *Stats) RecordRequest(logEntry RequestLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if logEntry.ID == "" {
		logEntry.ID = "req_" + config.RandomHex(6)
	}
	if logEntry.Time.IsZero() {
		logEntry.Time = time.Now().UTC()
	}
	s.totals.Requests++
	if logEntry.Success {
		s.totals.Successes++
	} else {
		s.totals.Failures++
	}
	s.totals.InputTokens += int64(logEntry.InputTokens)
	s.totals.OutputTokens += int64(logEntry.OutputTokens)
	s.totals.TotalLatencyMs += logEntry.LatencyMs
	hour := logEntry.Time.UTC().Truncate(time.Hour).Unix()
	b := s.buckets[hour]
	if b == nil {
		b = &Bucket{Hour: hour}
		s.buckets[hour] = b
	}
	b.Requests++
	if logEntry.Success {
		b.Successes++
	} else {
		b.Failures++
	}
	b.InputTokens += int64(logEntry.InputTokens)
	b.OutputTokens += int64(logEntry.OutputTokens)
	nowHour := time.Now().UTC().Truncate(time.Hour).Unix()
	for h := range s.buckets {
		if h < nowHour-48*3600 {
			delete(s.buckets, h)
		}
	}
	s.recent = append(s.recent, logEntry)
	if len(s.recent) > maxRecentLogs {
		s.recent = s.recent[len(s.recent)-maxRecentLogs:]
	}
	s.dirty = true
}

func (s *Stats) InCooldown(providerID string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.health[providerID]
	return h != nil && h.CooldownUntil.After(now)
}

func (s *Stats) Health(providerID string, now time.Time) HealthView {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.health[providerID]
	v := HealthView{Status: "idle"}
	if h == nil {
		return v
	}
	if !h.LastAttemptAt.IsZero() {
		t := h.LastAttemptAt
		v.LastAttemptAt = &t
		v.LastStatus = h.LastStatus
	}
	if h.LastError != "" {
		v.LastError = h.LastError
	}
	if !h.LastErrorAt.IsZero() {
		t := h.LastErrorAt
		v.LastErrorAt = &t
	}
	v.ConsecutiveFailures = h.ConsecutiveFailures
	switch {
	case h.CooldownUntil.After(now):
		v.Status = "cooldown"
		t := h.CooldownUntil
		v.CooldownUntil = &t
	case h.ConsecutiveFailures > 0:
		v.Status = "degraded"
	case !h.LastAttemptAt.IsZero():
		v.Status = "healthy"
	}
	return v
}

func (s *Stats) Provider(providerID string) ProviderStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ps := s.providers[providerID]; ps != nil {
		return *ps
	}
	return ProviderStats{}
}

func (s *Stats) Totals() Totals {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.totals
}

func (s *Stats) Last24Hours(now time.Time) []Bucket {
	s.mu.Lock()
	defer s.mu.Unlock()
	nowHour := now.UTC().Truncate(time.Hour).Unix()
	out := make([]Bucket, 0, 24)
	for i := 23; i >= 0; i-- {
		h := nowHour - int64(i)*3600
		if b := s.buckets[h]; b != nil {
			out = append(out, *b)
		} else {
			out = append(out, Bucket{Hour: h})
		}
	}
	return out
}

func (s *Stats) Recent() []RequestLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RequestLog, 0, len(s.recent))
	for i := len(s.recent) - 1; i >= 0; i-- {
		out = append(out, s.recent[i])
	}
	return out
}

func (s *Stats) DeleteProvider(providerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.providers, providerID)
	delete(s.health, providerID)
	s.dirty = true
}

func (s *Stats) Reset() error {
	s.mu.Lock()
	s.providers = map[string]*ProviderStats{}
	s.health = map[string]*providerHealth{}
	s.totals = Totals{}
	s.buckets = map[int64]*Bucket{}
	s.recent = []RequestLog{}
	s.dirty = true
	s.mu.Unlock()
	return s.Save()
}

func (s *Stats) snapshotFile() statsFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	file := statsFile{
		Providers: map[string]*ProviderStats{},
		Totals:    s.totals,
		Buckets:   map[string]*Bucket{},
		Recent:    append([]RequestLog{}, s.recent...),
	}
	for id, ps := range s.providers {
		cp := *ps
		file.Providers[id] = &cp
	}
	for h, b := range s.buckets {
		cp := *b
		file.Buckets[strconv.FormatInt(h, 10)] = &cp
	}
	return file
}

func (s *Stats) Save() error {
	if s.path == "" {
		return nil
	}
	file := s.snapshotFile()
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "stats-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		if writeErr := os.WriteFile(s.path, data, 0o600); writeErr != nil {
			return writeErr
		}
	}
	s.mu.Lock()
	s.dirty = false
	s.mu.Unlock()
	return nil
}

func (s *Stats) saveIfDirty() {
	s.mu.Lock()
	dirty := s.dirty
	s.mu.Unlock()
	if dirty {
		_ = s.Save()
	}
}

func (s *Stats) RunSaver(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = s.Save()
			return
		case <-ticker.C:
			s.saveIfDirty()
		}
	}
}

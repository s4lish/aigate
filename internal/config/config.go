package config

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const Version = "1.0.0"

type ModelMap struct {
	Name     string `json:"name"`
	Upstream string `json:"upstream,omitempty"`
}

func (m ModelMap) Target() string {
	if strings.TrimSpace(m.Upstream) != "" {
		return strings.TrimSpace(m.Upstream)
	}
	return m.Name
}

type Provider struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Type          string     `json:"type"`
	BaseURL       string     `json:"base_url"`
	APIKey        string     `json:"api_key"`
	SessionCookie string     `json:"session_cookie,omitempty"`
	Models        []ModelMap `json:"models"`
	Enabled       bool       `json:"enabled"`
	CreatedAt     time.Time  `json:"created_at"`
}

func (p Provider) HasModel(name string) bool {
	_, ok := p.ModelTarget(name)
	return ok
}

func (p Provider) ModelTarget(name string) (string, bool) {
	for _, m := range p.Models {
		if m.Name == name {
			return m.Target(), true
		}
	}
	return "", false
}

type Settings struct {
	MaxRetries       int `json:"max_retries"`
	CooldownSeconds  int `json:"cooldown_seconds"`
	FailureThreshold int `json:"failure_threshold"`
	DefaultMaxTokens int `json:"default_max_tokens"`
}

func DefaultSettings() Settings {
	return Settings{
		MaxRetries:       2,
		CooldownSeconds:  30,
		FailureThreshold: 2,
		DefaultMaxTokens: 4096,
	}
}

type AccessKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Key        string     `json:"key"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

type Config struct {
	Version    int         `json:"version"`
	AdminToken string      `json:"admin_token"`
	AccessKeys []AccessKey `json:"access_keys"`
	Providers  []Provider  `json:"providers"`
	Settings   Settings    `json:"settings"`
	CreatedAt  time.Time   `json:"created_at"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	cfg  Config
}

func RandomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}
	return hex.EncodeToString(b)
}

func NewID(prefix string) string {
	return prefix + RandomHex(6)
}

func NewAccessKey() string {
	return "sk-aigate-" + RandomHex(24)
}

func NewAdminToken() string {
	return "adm_" + RandomHex(20)
}

func NewAccessKeyEntry(name string) AccessKey {
	if strings.TrimSpace(name) == "" {
		name = "کلید دسترسی"
	}
	return AccessKey{
		ID:        NewID("key_"),
		Name:      strings.TrimSpace(name),
		Key:       NewAccessKey(),
		CreatedAt: time.Now().UTC(),
	}
}

func cloneConfig(c Config) Config {
	b, err := json.Marshal(c)
	if err != nil {
		return c
	}
	var out Config
	if err := json.Unmarshal(b, &out); err != nil {
		return c
	}
	return out
}

func Open(dir string) (*Store, bool, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "data"
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, false, fmt.Errorf("create data dir: %w", err)
	}
	path := filepath.Join(dir, "config.json")
	created := false
	var cfg Config
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		cfg = Config{
			Version:    1,
			AdminToken: NewAdminToken(),
			AccessKeys: []AccessKey{NewAccessKeyEntry("کلید اصلی")},
			Providers:  []Provider{},
			Settings:   DefaultSettings(),
			CreatedAt:  time.Now().UTC(),
		}
		created = true
	case err != nil:
		return nil, false, fmt.Errorf("read config: %w", err)
	default:
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, false, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	changed := normalizeConfig(&cfg)
	s := &Store{path: path, cfg: cfg}
	if created || changed {
		if err := s.persist(cfg); err != nil {
			return nil, false, err
		}
	}
	return s, created, nil
}

func normalizeConfig(cfg *Config) bool {
	changed := false
	if cfg.Version == 0 {
		cfg.Version = 1
		changed = true
	}
	if cfg.AdminToken == "" {
		cfg.AdminToken = NewAdminToken()
		changed = true
	}
	if len(cfg.AccessKeys) == 0 {
		cfg.AccessKeys = []AccessKey{NewAccessKeyEntry("کلید اصلی")}
		changed = true
	}
	if cfg.Providers == nil {
		cfg.Providers = []Provider{}
		changed = true
	}
	if cfg.CreatedAt.IsZero() {
		cfg.CreatedAt = time.Now().UTC()
		changed = true
	}
	if cfg.Settings.CooldownSeconds <= 0 || cfg.Settings.DefaultMaxTokens <= 0 || cfg.Settings.FailureThreshold <= 0 {
		cfg.Settings = DefaultSettings()
		changed = true
	}
	for i := range cfg.Providers {
		p := &cfg.Providers[i]
		if p.Type == "" {
			p.Type = "openai"
			changed = true
		}
		if p.Models == nil {
			p.Models = []ModelMap{}
			changed = true
		}
	}
	return changed
}

func (s *Store) Path() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.path
}

func (s *Store) Snapshot() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneConfig(s.cfg)
}

func (s *Store) Update(fn func(*Config) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := cloneConfig(s.cfg)
	if err := fn(&next); err != nil {
		return err
	}
	if next.AdminToken == "" {
		next.AdminToken = s.cfg.AdminToken
	}
	if len(next.AccessKeys) == 0 {
		return errors.New("حداقل یک کلید دسترسی باید وجود داشته باشد")
	}
	if err := s.persist(next); err != nil {
		return err
	}
	s.cfg = next
	return nil
}

func (s *Store) persist(cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp config: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		if writeErr := os.WriteFile(s.path, data, 0o600); writeErr != nil {
			return fmt.Errorf("save config: %w", writeErr)
		}
	}
	return nil
}

func (s *Store) TouchAccessKey(id string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.cfg.AccessKeys {
		if s.cfg.AccessKeys[i].ID == id {
			t := at.UTC()
			s.cfg.AccessKeys[i].LastUsedAt = &t
			return
		}
	}
}

func (s *Store) ValidateAccessKey(key string) (AccessKey, bool) {
	key = strings.TrimSpace(key)
	if key == "" {
		return AccessKey{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, k := range s.cfg.AccessKeys {
		if subtle.ConstantTimeCompare([]byte(k.Key), []byte(key)) == 1 {
			return k, true
		}
	}
	return AccessKey{}, false
}

func (s *Store) CheckAdminToken(token string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return token != "" && subtle.ConstantTimeCompare([]byte(s.cfg.AdminToken), []byte(token)) == 1
}

func MaskKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	if len(key) <= 10 {
		return strings.Repeat("•", len(key))
	}
	return key[:4] + "••••••••" + key[len(key)-4:]
}

func (s *Store) AdminToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.AdminToken
}

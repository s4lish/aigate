package proxy

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type modelListing struct {
	Name      string
	Providers int
}

func (a *App) enabledModelListings() []modelListing {
	cfg := a.store.Snapshot()
	seen := map[string]int{}
	var out []modelListing
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if idx, ok := seen[m.Name]; ok {
				out[idx].Providers++
				continue
			}
			seen[m.Name] = len(out)
			out = append(out, modelListing{Name: m.Name, Providers: 1})
		}
	}
	return out
}

func (a *App) handleModels(w http.ResponseWriter, r *http.Request) {
	anthropicFormat := isAnthropicModelsRequest(r)
	if _, ok := a.authenticateAPI(r); !ok {
		if anthropicFormat {
			writeAnthropicError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است")
		} else {
			writeOpenAIError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است", "invalid_api_key")
		}
		return
	}
	list := a.enabledModelListings()
	if anthropicFormat {
		limit := 1000
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				limit = n
				if limit > 1000 {
					limit = 1000
				}
			}
		}
		start := 0
		if after := r.URL.Query().Get("after_id"); after != "" {
			for i, m := range list {
				if m.Name == after {
					start = i + 1
					break
				}
			}
		}
		end := start + limit
		if end > len(list) {
			end = len(list)
		}
		if start > len(list) {
			start = len(list)
		}
		page := list[start:end]
		createdAt := a.startedAt.UTC().Format(time.RFC3339)
		data := make([]map[string]any, 0, len(page))
		for _, m := range page {
			data = append(data, map[string]any{
				"type":         "model",
				"id":           m.Name,
				"display_name": m.Name,
				"created_at":   createdAt,
			})
		}
		var firstID, lastID any
		if len(page) > 0 {
			firstID = page[0].Name
			lastID = page[len(page)-1].Name
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"data":     data,
			"has_more": end < len(list),
			"first_id": firstID,
			"last_id":  lastID,
		})
		return
	}
	created := a.startedAt.Unix()
	data := make([]map[string]any, 0, len(list))
	for _, m := range list {
		data = append(data, map[string]any{
			"id":       m.Name,
			"object":   "model",
			"created":  created,
			"owned_by": "aigate",
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   data,
	})
}

func (a *App) handleModelByID(w http.ResponseWriter, r *http.Request) {
	anthropicFormat := isAnthropicModelsRequest(r)
	if _, ok := a.authenticateAPI(r); !ok {
		if anthropicFormat {
			writeAnthropicError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است")
		} else {
			writeOpenAIError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است", "invalid_api_key")
		}
		return
	}
	id := r.PathValue("id")
	if id == "" {
		id = strings.TrimPrefix(r.URL.Path, "/v1/models/")
	}
	if decoded, err := url.PathUnescape(id); err == nil {
		id = decoded
	}
	id = strings.TrimSuffix(id, "/")
	var found *modelListing
	list := a.enabledModelListings()
	for i := range list {
		if list[i].Name == id {
			found = &list[i]
			break
		}
	}
	if found == nil {
		if anthropicFormat {
			writeAnthropicError(w, http.StatusNotFound, "مدل «"+id+"» یافت نشد")
		} else {
			writeOpenAIError(w, http.StatusNotFound, "مدل «"+id+"» یافت نشد", "model_not_found")
		}
		return
	}
	if anthropicFormat {
		writeJSON(w, http.StatusOK, map[string]any{
			"type":         "model",
			"id":           found.Name,
			"display_name": found.Name,
			"created_at":   a.startedAt.UTC().Format(time.RFC3339),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":       found.Name,
		"object":   "model",
		"created":  a.startedAt.Unix(),
		"owned_by": "aigate",
	})
}

func (a *App) handleAnthropicCountTokens(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.authenticateAPI(r); !ok {
		writeAnthropicError(w, http.StatusUnauthorized, "کلید دسترسی نامعتبر یا ارسال نشده است")
		return
	}
	body, status, err := readRequestBody(w, r)
	if err != nil {
		writeAnthropicError(w, status, err.Error())
		return
	}
	var req struct {
		Model    string             `json:"model"`
		System   json.RawMessage    `json:"system"`
		Messages []AnthropicMessage `json:"messages"`
		Tools    []AnthropicTool    `json:"tools"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeAnthropicError(w, http.StatusBadRequest, "بدنه درخواست JSON معتبر نیست")
		return
	}
	req.Model = strings.TrimSpace(req.Model)
	if req.Model == "" {
		writeAnthropicError(w, http.StatusBadRequest, "فیلد model الزامی است")
		return
	}
	if len(a.candidates(req.Model)) == 0 {
		writeAnthropicError(w, http.StatusNotFound, "مدل «"+req.Model+"» در هیچ پرووایدر فعالی یافت نشد")
		return
	}
	tokens := estimateAnthropicInputTokens(req.Model, req.System, req.Messages, req.Tools)
	writeJSON(w, http.StatusOK, map[string]any{"input_tokens": tokens})
}

func estimateAnthropicInputTokens(model string, system json.RawMessage, messages []AnthropicMessage, tools []AnthropicTool) int {
	chars := utf8.RuneCountInString(contentToText(system)) + utf8.RuneCountInString(model)
	extra := 0
	for _, m := range messages {
		chars += 4
		blocks, _ := parseAnthropicBlocks(m.Content)
		for _, b := range blocks {
			switch b.Type {
			case "text":
				chars += utf8.RuneCountInString(b.Text)
			case "thinking":
				chars += utf8.RuneCountInString(b.Thinking)
			case "tool_use":
				chars += utf8.RuneCountInString(b.Name) + len(b.Input)
			case "tool_result":
				text, images := anthropicToolResultContent(b.Content)
				chars += utf8.RuneCountInString(text) + 6
				extra += len(images) * 800
			case "image":
				extra += 800
			case "document":
				extra += 1200
			}
		}
	}
	for _, t := range tools {
		chars += utf8.RuneCountInString(t.Name) + utf8.RuneCountInString(t.Description) + len(t.InputSchema)
		extra += 8
	}
	tokens := int(math.Ceil(float64(chars)/3.5)) + extra + 4
	if tokens < 1 {
		tokens = 1
	}
	return tokens
}

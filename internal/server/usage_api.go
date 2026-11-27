package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// UsageSessionFilter holds parsed query parameters for GET /api/usage/sessions.
type UsageSessionFilter struct {
	Source  string
	Model   string
	Project string
	Since   time.Time
	Until   time.Time
}

// UsageDataProvider supplies read-only usage payloads without coupling server to usagereport.
type UsageDataProvider interface {
	Sessions(filter UsageSessionFilter) (any, error)
	SessionCalls(id string) (any, bool, error)
}

// UsageAPIHandler serves read-only usage dashboard endpoints over HTTP.
// It registers no write or shutdown routes so M2 can mount it on a TCP mux as is.
type UsageAPIHandler struct {
	Provider UsageDataProvider
}

// RegisterRoutes mounts the read-only usage API routes on mux.
func (h *UsageAPIHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/usage/sessions", h.handleSessions)
	mux.HandleFunc("GET /api/usage/sessions/{id}/calls", h.handleSessionCalls)
}

func (h *UsageAPIHandler) handleSessions(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Provider == nil {
		http.Error(w, "usage api unavailable", http.StatusInternalServerError)
		return
	}
	q := r.URL.Query()
	filter := UsageSessionFilter{
		Source:  strings.TrimSpace(q.Get("source")),
		Model:   strings.TrimSpace(q.Get("model")),
		Project: strings.TrimSpace(q.Get("project")),
	}
	if raw := strings.TrimSpace(q.Get("since")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			http.Error(w, "invalid since timestamp", http.StatusBadRequest)
			return
		}
		filter.Since = t
	}
	if raw := strings.TrimSpace(q.Get("until")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			http.Error(w, "invalid until timestamp", http.StatusBadRequest)
			return
		}
		filter.Until = t
	}
	resp, err := h.Provider.Sessions(filter)
	if err != nil {
		http.Error(w, "failed to load usage data", http.StatusInternalServerError)
		return
	}
	writeUsageJSON(w, resp)
}

func (h *UsageAPIHandler) handleSessionCalls(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Provider == nil {
		http.Error(w, "usage api unavailable", http.StatusInternalServerError)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	resp, found, err := h.Provider.SessionCalls(id)
	if err != nil {
		http.Error(w, "failed to load usage data", http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	writeUsageJSON(w, resp)
}

func writeUsageJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	_ = enc.Encode(v)
}

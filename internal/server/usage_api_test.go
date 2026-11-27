package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubUsageProvider struct {
	sessionsFn func(UsageSessionFilter) (any, error)
	callsFn    func(string) (any, bool, error)
}

func (s stubUsageProvider) Sessions(f UsageSessionFilter) (any, error) {
	return s.sessionsFn(f)
}

func (s stubUsageProvider) SessionCalls(id string) (any, bool, error) {
	return s.callsFn(id)
}

func TestUsageAPIHandlerRoutesAndResponses(t *testing.T) {
	var gotFilter UsageSessionFilter
	h := &UsageAPIHandler{
		Provider: stubUsageProvider{
			sessionsFn: func(f UsageSessionFilter) (any, error) {
				gotFilter = f
				return map[string]any{"sessions": []string{"s1"}}, nil
			},
			callsFn: func(id string) (any, bool, error) {
				if id != "s1" {
					return nil, false, nil
				}
				return map[string]any{"id": "s1"}, true, nil
			},
		},
	}
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// GET /api/usage/sessions with filters
	req := httptest.NewRequest(http.MethodGet, "/api/usage/sessions?project=demo&model=claude-haiku-5-5&since=2026-11-27T00:00:00Z", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/usage/sessions status=%d, body=%s", rec.Code, rec.Body.String())
	}
	if gotFilter.Project != "demo" || gotFilter.Model != "claude-haiku-5-5" || gotFilter.Since.IsZero() {
		t.Fatalf("unexpected filter: %+v", gotFilter)
	}

	// Bad since timestamp -> 400.
	req = httptest.NewRequest(http.MethodGet, "/api/usage/sessions?since=not-a-time", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad since status=%d, want 400", rec.Code)
	}

	// GET /api/usage/sessions/s1/calls -> 200.
	req = httptest.NewRequest(http.MethodGet, "/api/usage/sessions/s1/calls", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/usage/sessions/s1/calls status=%d", rec.Code)
	}
	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil || payload["id"] != "s1" {
		t.Fatalf("calls payload=%+v err=%v", payload, err)
	}

	// Unknown session -> 404.
	req = httptest.NewRequest(http.MethodGet, "/api/usage/sessions/missing/calls", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown session status=%d, want 404", rec.Code)
	}

	// Write methods rejected (405).
	req = httptest.NewRequest(http.MethodPost, "/api/usage/sessions", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/usage/sessions status=%d, want 405", rec.Code)
	}
}

func TestUsageAPIHandlerScanErrorOmitsPaths(t *testing.T) {
	h := &UsageAPIHandler{
		Provider: stubUsageProvider{
			sessionsFn: func(UsageSessionFilter) (any, error) {
				return nil, errors.New("boom reading /home/secret/.claude/projects")
			},
			callsFn: func(string) (any, bool, error) {
				return nil, false, errors.New("boom reading /home/secret/.claude/projects/s1.jsonl")
			},
		},
	}
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	for _, path := range []string{"/api/usage/sessions", "/api/usage/sessions/s1/calls"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("%s status=%d, want 500", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "/home/secret") {
			t.Fatalf("%s leaked file path in error body: %s", path, rec.Body.String())
		}
	}
}

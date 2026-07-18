package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewServerDoesNotMountRESTPayloadGenerationRoute_whenPhaseElevenGenerateIsRoadmap(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			// Given: a default server with REST mounted but payload generation still roadmap-only.
			srv, err := NewServer(Config{ListenAddr: ":0"})
			if err != nil {
				t.Fatalf("NewServer: %v", err)
			}

			// When: the Phase 11 roadmap generation route is requested through REST.
			req := httptest.NewRequest(method, "/api/v1/youmu/generate", nil)
			addRESTAuth(t, srv, req)
			w := httptest.NewRecorder()
			srv.HTTPServer.Handler.ServeHTTP(w, req)

			// Then: the default server returns the REST JSON 404 instead of invoking generation.
			if w.Code != http.StatusNotFound {
				t.Fatalf("expected 404, got %d", w.Code)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("expected JSON content type, got %q", got)
			}

			var body struct {
				Error string `json:"error"`
			}
			if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if body.Error != "not found" {
				t.Fatalf("expected not found error, got %q", body.Error)
			}
		})
	}
}

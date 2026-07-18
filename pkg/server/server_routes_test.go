package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"youmu/shared"
)

func TestNewServerMountsRESTStatusRoute_whenDefaultConfig(t *testing.T) {
	// Given: a default server with no sessions.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: the operator status route is requested through the server handler.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	addRESTAuth(t, srv, req)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: the REST status JSON is returned.
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var body struct {
		Status         string `json:"status"`
		TotalSessions  int    `json:"total_sessions"`
		ActiveSessions int    `json:"active_sessions"`
	}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if body.Status != "running" {
		t.Fatalf("expected running status, got %q", body.Status)
	}
	if body.TotalSessions != 0 || body.ActiveSessions != 0 {
		t.Fatalf("expected no sessions, got total=%d active=%d", body.TotalSessions, body.ActiveSessions)
	}
}

func TestNewServerMountsRESTSessionsRoute_whenDefaultConfig(t *testing.T) {
	// Given: a default server with no sessions.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: the operator sessions route is requested through the server handler.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions", nil)
	addRESTAuth(t, srv, req)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: an empty JSON session list is returned.
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var body []struct {
		ID uint32 `json:"id"`
	}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode sessions response: %v", err)
	}
	if len(body) != 0 {
		t.Fatalf("expected no sessions, got %d", len(body))
	}
}

func TestNewServerRoutesAPIUnknownPathToRESTNotFound(t *testing.T) {
	// Given: a default server.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: an unknown API route is requested through the server handler.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil)
	addRESTAuth(t, srv, req)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: the REST namespace returns a JSON 404 instead of beacon decoy content.
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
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
}

func TestNewServerDoesNotMountStagedRouteByDefault(t *testing.T) {
	// Given: a default server with no staged payload handler mounted.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: a conventional staged payload path is requested.
	req := httptest.NewRequest(http.MethodGet, "/stage.woff", nil)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: the default server does not expose staged payload content.
	if got := w.Header().Get("Content-Type"); got == "application/octet-stream" {
		t.Fatalf("staged route should not be mounted by default, got content type %q", got)
	}
	if bytes.Equal(w.Body.Bytes(), []byte("registered stage bytes")) {
		t.Fatal("staged route should not serve registered stage bytes by default")
	}
}

func TestNewServerRequiresRESTBearerToken_whenDefaultConfig(t *testing.T) {
	// Given: a default server with REST mounted.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	if srv.RESTAPIKey == "" {
		t.Fatal("expected default server to generate a REST API key")
	}

	// When: the REST API is requested without credentials.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: operator routes reject unauthenticated access by default.
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestNewServerAllowsUnauthenticatedREST_whenLoopbackDevelopmentModeEnabled(t *testing.T) {
	// Given: an explicit loopback-only development server.
	srv, err := NewServer(Config{ListenAddr: "127.0.0.1:0", AllowUnauthenticatedREST: true})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: the REST API is requested without credentials.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: explicit local development mode permits unauthenticated REST.
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestNewServerRejectsUnauthenticatedREST_whenListenAddressIsNotLoopback(t *testing.T) {
	// Given: unauthenticated REST was requested on a non-loopback bind address.
	_, err := NewServer(Config{ListenAddr: ":0", AllowUnauthenticatedREST: true})

	// Then: the unsafe configuration is rejected.
	if err == nil {
		t.Fatal("expected non-loopback unauthenticated REST to fail")
	}
}

func TestRESTCreateTaskRejectsUnsupportedCommand_whenCommandIsReservedHighRisk(t *testing.T) {
	// Given: a registered session and a reserved command ID without a dispatcher handler.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	const sessionID uint32 = 4242
	srv.Handler.GetSessions().Register(shared.BeaconMeta{BeaconID: sessionID})
	body := bytes.NewBufferString(fmt.Sprintf(
		`{"session_id":%d,"cmd_type":%d,"args":"ignored"}`,
		sessionID,
		shared.CMD_TYPE_INJECT,
	))

	// When: the operator REST API is asked to queue the unsupported command.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", body)
	addRESTAuth(t, srv, req)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: the request is rejected before the command reaches the task queue.
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if tasks := srv.Handler.GetSessions().DequeueTasks(sessionID); len(tasks) != 0 {
		t.Fatalf("expected no queued tasks, got %d", len(tasks))
	}
}

func TestRESTCreateTaskQueuesTask_whenCommandIsRegistered(t *testing.T) {
	// Given: a registered session and a command supported by the dispatcher.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	const sessionID uint32 = 4343
	srv.Handler.GetSessions().Register(shared.BeaconMeta{BeaconID: sessionID})
	body := bytes.NewBufferString(fmt.Sprintf(
		`{"session_id":%d,"cmd_type":%d,"args":"whoami"}`,
		sessionID,
		shared.CMD_TYPE_SHELL,
	))

	// When: the operator REST API queues the supported command.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", body)
	addRESTAuth(t, srv, req)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: the task is accepted and stored for the session.
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	tasks := srv.Handler.GetSessions().DequeueTasks(sessionID)
	if len(tasks) != 1 {
		t.Fatalf("expected one queued task, got %d", len(tasks))
	}
	if tasks[0].CmdType != shared.CMD_TYPE_SHELL {
		t.Fatalf("expected shell command, got %d", tasks[0].CmdType)
	}
}

func addRESTAuth(t *testing.T, srv *Server, req *http.Request) {
	t.Helper()
	if srv.RESTAPIKey == "" {
		t.Fatal("expected REST API key")
	}
	req.Header.Set("Authorization", "Bearer "+srv.RESTAPIKey)
}

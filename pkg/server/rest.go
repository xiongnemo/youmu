package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"youmu/shared"
)

// RESTHandler provides a REST API for operator interaction.
type RESTHandler struct {
	handler *Handler
	apiKey  string // Simple API key auth
}

// NewRESTHandler creates a new REST API handler.
func NewRESTHandler(handler *Handler, apiKey string) *RESTHandler {
	return &RESTHandler{
		handler: handler,
		apiKey:  apiKey,
	}
}

// ServeHTTP implements http.Handler for the REST API.
func (rh *RESTHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Simple API key auth
	if rh.apiKey != "" {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != rh.apiKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}
	}

	path := r.URL.Path

	switch {
	case path == "/api/v1/sessions" && r.Method == "GET":
		rh.handleListSessions(w, r)
	case strings.HasPrefix(path, "/api/v1/sessions/") && r.Method == "GET":
		rh.handleGetSession(w, r)
	case path == "/api/v1/tasks" && r.Method == "POST":
		rh.handleCreateTask(w, r)
	case strings.HasPrefix(path, "/api/v1/tasks/") && strings.HasSuffix(path, "/result") && r.Method == "GET":
		rh.handleGetResult(w, r)
	case path == "/api/v1/status" && r.Method == "GET":
		rh.handleStatus(w, r)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}
}

// handleListSessions returns all active sessions.
func (rh *RESTHandler) handleListSessions(w http.ResponseWriter, _ *http.Request) {
	sessions := rh.handler.GetSessions().List()

	type SessionInfo struct {
		ID       uint32 `json:"id"`
		Computer string `json:"computer"`
		Username string `json:"username"`
		IP       string `json:"ip"`
		PID      uint32 `json:"pid"`
		OS       string `json:"os"`
		Arch     string `json:"arch"`
		LastSeen string `json:"last_seen"`
		Alive    bool   `json:"alive"`
		SleepMs  int    `json:"sleep_ms"`
		Jitter   int    `json:"jitter"`
	}

	result := make([]SessionInfo, 0, len(sessions))
	for _, s := range sessions {
		arch := "x86"
		if s.Meta.Flags&shared.FLAG_X64 != 0 {
			arch = "x64"
		}
		result = append(result, SessionInfo{
			ID:       s.ID,
			Computer: s.Meta.Computer,
			Username: s.Meta.Username,
			IP:       s.Meta.InternalIP.String(),
			PID:      s.Meta.PID,
			OS:       fmt.Sprintf("%d.%d.%d", s.Meta.OSMajor, s.Meta.OSMinor, s.Meta.OSBuild),
			Arch:     arch,
			LastSeen: s.LastSeen.Format("2006-01-02T15:04:05Z"),
			Alive:    s.Alive,
			SleepMs:  s.SleepMs,
			Jitter:   s.Jitter,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleGetSession returns a specific session.
func (rh *RESTHandler) handleGetSession(w http.ResponseWriter, r *http.Request) {
	// Extract session ID from path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var sessionID uint32
	fmt.Sscanf(parts[4], "%d", &sessionID)

	sess, ok := rh.handler.GetSessions().Get(sessionID)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "session not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"id":       sess.ID,
		"computer": sess.Meta.Computer,
		"username": sess.Meta.Username,
		"ip":       sess.Meta.InternalIP.String(),
		"pid":      sess.Meta.PID,
		"alive":    sess.Alive,
	})
}

// handleCreateTask creates a new task for a session.
func (rh *RESTHandler) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID uint32 `json:"session_id"`
		CmdType   uint32 `json:"cmd_type"`
		Args      string `json:"args"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}
	if !isTaskCommandSupported(req.CmdType) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "unsupported command type"})
		return
	}

	task, err := rh.handler.GetSessions().EnqueueTask(req.SessionID, req.CmdType, []byte(req.Args))
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"task_id":    task.ID,
		"session_id": task.BeaconID,
		"cmd_type":   task.CmdType,
		"status":     "queued",
	})
}

// handleGetResult returns the result of a task.
func (rh *RESTHandler) handleGetResult(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var taskID uint32
	fmt.Sscanf(parts[4], "%d", &taskID)

	result, ok := rh.handler.GetResults().Get(taskID)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "result not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"task_id":    result.TaskID,
		"session_id": result.BeaconID,
		"output":     string(result.Output),
		"callback":   result.CallbackType,
	})
}

// handleStatus returns server status.
func (rh *RESTHandler) handleStatus(w http.ResponseWriter, _ *http.Request) {
	sessions := rh.handler.GetSessions().List()
	alive := 0
	for _, s := range sessions {
		if s.Alive {
			alive++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status":              "running",
		"total_sessions":      len(sessions),
		"active_sessions":     alive,
		"rest_auth_required":  rh.apiKey != "",
		"task_policy":         taskPolicyName,
		"allowed_task_count":  len(allowedTaskTypes()),
		"reserved_task_count": len(reservedTaskTypes()),
	})
}

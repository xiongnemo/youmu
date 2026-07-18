package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"youmu/shared"
)

func TestRESTCreateTaskRejectsReservedCommands_whenCommandsAreNotRESTAllowed(t *testing.T) {
	for _, cmdType := range reservedTaskTypes() {
		t.Run(fmt.Sprintf("cmd_%d", cmdType), func(t *testing.T) {
			// Given: a registered session and a reserved command ID.
			srv, err := NewServer(Config{ListenAddr: ":0"})
			if err != nil {
				t.Fatalf("NewServer: %v", err)
			}
			const sessionID uint32 = 5001
			srv.Handler.GetSessions().Register(shared.BeaconMeta{BeaconID: sessionID})
			body := bytes.NewBufferString(fmt.Sprintf(
				`{"session_id":%d,"cmd_type":%d,"args":"ignored"}`,
				sessionID,
				cmdType,
			))

			// When: REST tasking is asked to queue the reserved command.
			req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", body)
			addRESTAuth(t, srv, req)
			w := httptest.NewRecorder()
			srv.HTTPServer.Handler.ServeHTTP(w, req)

			// Then: the command is rejected before it reaches the task queue.
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", w.Code)
			}
			if tasks := srv.Handler.GetSessions().DequeueTasks(sessionID); len(tasks) != 0 {
				t.Fatalf("expected no queued tasks, got %d", len(tasks))
			}
		})
	}
}

func TestRESTTaskPolicyPartitionsKnownCommands_whenSharedCommandTypesChange(t *testing.T) {
	// Given: all command IDs currently declared in the shared protocol constants.
	knownCommands := []uint32{
		shared.CMD_TYPE_SHELL,
		shared.CMD_TYPE_SHELL_ANSI,
		shared.CMD_TYPE_SLEEP,
		shared.CMD_TYPE_EXIT,
		shared.CMD_TYPE_UPLOAD_START,
		shared.CMD_TYPE_UPLOAD_CHUNK,
		shared.CMD_TYPE_DOWNLOAD,
		shared.CMD_TYPE_CANCEL_DOWNLOAD,
		shared.CMD_TYPE_LS,
		shared.CMD_TYPE_CD,
		shared.CMD_TYPE_PWD,
		shared.CMD_TYPE_MKDIR,
		shared.CMD_TYPE_RM,
		shared.CMD_TYPE_CP,
		shared.CMD_TYPE_MV,
		shared.CMD_TYPE_PS,
		shared.CMD_TYPE_KILL,
		shared.CMD_TYPE_INJECT,
		shared.CMD_TYPE_SPAWN,
		shared.CMD_TYPE_SPAWNAS,
		shared.CMD_TYPE_SPAWNU,
		shared.CMD_TYPE_KEYLOGGER_START,
		shared.CMD_TYPE_KEYLOGGER_STOP,
		shared.CMD_TYPE_KEYLOGGER_DUMP,
		shared.CMD_TYPE_SCREENSHOT,
		shared.CMD_TYPE_STEAL_TOKEN,
		shared.CMD_TYPE_MAKE_TOKEN,
		shared.CMD_TYPE_REV2SELF,
		shared.CMD_TYPE_GETSYSTEM,
		shared.CMD_TYPE_HASHDUMP,
		shared.CMD_TYPE_PORTSCAN,
		shared.CMD_TYPE_NET_VIEW,
		shared.CMD_TYPE_JOB_LIST,
		shared.CMD_TYPE_JOB_KILL,
		shared.CMD_TYPE_BOF_EXECUTE,
		shared.CMD_TYPE_INLINE_EXECUTE,
		shared.CMD_TYPE_EXEC_ASM,
		shared.CMD_TYPE_SOCKS_START,
		shared.CMD_TYPE_SOCKS_STOP,
		shared.CMD_TYPE_LINK,
		shared.CMD_TYPE_UNLINK,
		shared.CMD_TYPE_MODE,
	}
	covered := make(map[uint32]string, len(knownCommands))

	// When: the server task policy allowlist and reserved list are checked as a partition.
	for _, cmdType := range allowedTaskTypes() {
		if !slices.Contains(knownCommands, cmdType) {
			t.Fatalf("task policy allows unknown command type %d", cmdType)
		}
		if owner, ok := covered[cmdType]; ok {
			t.Fatalf("command type %d appears in both %s and allowed", cmdType, owner)
		}
		covered[cmdType] = "allowed"
	}
	for _, cmdType := range reservedTaskTypes() {
		if !slices.Contains(knownCommands, cmdType) {
			t.Fatalf("task policy reserves unknown command type %d", cmdType)
		}
		if owner, ok := covered[cmdType]; ok {
			t.Fatalf("command type %d appears in both %s and reserved", cmdType, owner)
		}
		covered[cmdType] = "reserved"
	}

	// Then: every known command is explicitly allowed or explicitly reserved.
	for _, cmdType := range knownCommands {
		if _, ok := covered[cmdType]; !ok {
			t.Fatalf("command type %d is missing from task policy", cmdType)
		}
	}
	if len(covered) != len(knownCommands) {
		t.Fatalf("expected %d policy entries, got %d", len(knownCommands), len(covered))
	}
}

func TestRESTStatusReportsTaskPolicy_whenDefaultConfig(t *testing.T) {
	// Given: a default REST-enabled server.
	srv, err := NewServer(Config{ListenAddr: ":0"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: status is requested with the generated bearer token.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	addRESTAuth(t, srv, req)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: status reports safe task policy metadata.
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var body restStatusResponse
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if !body.RestAuthRequired {
		t.Fatal("expected REST auth to be required by default")
	}
	assertRestTaskPolicyStatus(t, body)
}

func TestRESTStatusReportsUnauthenticatedMode_whenLoopbackDevelopmentModeEnabled(t *testing.T) {
	// Given: explicit unauthenticated REST on a loopback development listener.
	srv, err := NewServer(Config{ListenAddr: "127.0.0.1:0", AllowUnauthenticatedREST: true})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// When: status is requested without a bearer token.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	w := httptest.NewRecorder()
	srv.HTTPServer.Handler.ServeHTTP(w, req)

	// Then: status reports unauthenticated mode and the same task policy.
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var body restStatusResponse
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if body.RestAuthRequired {
		t.Fatal("expected REST auth to be disabled in loopback development mode")
	}
	assertRestTaskPolicyStatus(t, body)
}

type restStatusResponse struct {
	Status            string `json:"status"`
	TaskPolicy        string `json:"task_policy"`
	AllowedTaskCount  int    `json:"allowed_task_count"`
	ReservedTaskCount int    `json:"reserved_task_count"`
	RestAuthRequired  bool   `json:"rest_auth_required"`
}

func assertRestTaskPolicyStatus(t *testing.T, body restStatusResponse) {
	t.Helper()
	if body.Status != "running" {
		t.Fatalf("expected running status, got %q", body.Status)
	}
	if body.TaskPolicy != taskPolicyName {
		t.Fatalf("expected %s policy, got %q", taskPolicyName, body.TaskPolicy)
	}
	if body.AllowedTaskCount != len(allowedTaskTypes()) {
		t.Fatalf("expected %d allowed tasks, got %d", len(allowedTaskTypes()), body.AllowedTaskCount)
	}
	if body.ReservedTaskCount != len(reservedTaskTypes()) {
		t.Fatalf("expected %d reserved tasks, got %d", len(reservedTaskTypes()), body.ReservedTaskCount)
	}
}

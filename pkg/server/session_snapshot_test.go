package server

import (
	"bytes"
	"testing"

	"youmu/shared"
)

func TestSessionManagerSnapshotsRejectTaskQueueInjection(t *testing.T) {
	tests := []struct {
		name     string
		snapshot func(*SessionManager) *shared.Session
	}{
		{
			name: "register",
			snapshot: func(sm *SessionManager) *shared.Session {
				return sm.Register(shared.BeaconMeta{BeaconID: 1})
			},
		},
		{
			name: "get",
			snapshot: func(sm *SessionManager) *shared.Session {
				sm.Register(shared.BeaconMeta{BeaconID: 1})
				sess, ok := sm.Get(1)
				if !ok {
					t.Fatal("session not found")
				}
				return sess
			},
		},
		{
			name: "list",
			snapshot: func(sm *SessionManager) *shared.Session {
				sm.Register(shared.BeaconMeta{BeaconID: 1})
				return sm.List()[0]
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: a session snapshot returned through a public SessionManager accessor.
			sm := NewSessionManager()
			sess := tt.snapshot(sm)

			// When: caller code tries to bypass EnqueueTask by mutating the exported TaskQueue.
			sess.TaskQueue = append(sess.TaskQueue, &shared.Task{CmdType: shared.CMD_TYPE_INJECT})

			// Then: the internal queue remains unchanged.
			if tasks := sm.DequeueTasks(1); len(tasks) != 0 {
				t.Fatalf("expected no queued tasks, got %d", len(tasks))
			}
		})
	}
}

func TestSessionManagerSnapshotsDoNotExposeQueuedTaskPointers(t *testing.T) {
	tests := []struct {
		name     string
		snapshot func(*SessionManager) *shared.Session
	}{
		{
			name: "get",
			snapshot: func(sm *SessionManager) *shared.Session {
				sess, ok := sm.Get(1)
				if !ok {
					t.Fatal("session not found")
				}
				return sess
			},
		},
		{
			name: "list",
			snapshot: func(sm *SessionManager) *shared.Session {
				return sm.List()[0]
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: a queued allowed task and a session snapshot that includes pending tasks.
			sm := NewSessionManager()
			sm.Register(shared.BeaconMeta{BeaconID: 1})
			_, err := sm.EnqueueTask(1, shared.CMD_TYPE_SHELL, []byte("whoami"))
			if err != nil {
				t.Fatalf("EnqueueTask: %v", err)
			}
			sess := tt.snapshot(sm)
			if len(sess.TaskQueue) != 1 {
				t.Fatalf("expected one task in snapshot, got %d", len(sess.TaskQueue))
			}

			// When: caller code mutates the task visible through the snapshot.
			sess.TaskQueue[0].CmdType = shared.CMD_TYPE_INJECT
			sess.TaskQueue[0].Args[0] = 'x'

			// Then: the internal queued task remains the original allowed task.
			tasks := sm.DequeueTasks(1)
			if len(tasks) != 1 {
				t.Fatalf("expected one queued task, got %d", len(tasks))
			}
			if tasks[0].CmdType != shared.CMD_TYPE_SHELL {
				t.Fatalf("expected shell command, got %d", tasks[0].CmdType)
			}
			if !bytes.Equal(tasks[0].Args, []byte("whoami")) {
				t.Fatalf("task args mutated: %q", tasks[0].Args)
			}
		})
	}
}

func TestSessionManagerEnqueueTaskReturnsSnapshot(t *testing.T) {
	// Given: a queued allowed task created from caller-owned args.
	sm := NewSessionManager()
	sm.Register(shared.BeaconMeta{BeaconID: 1})
	args := []byte("whoami")
	task, err := sm.EnqueueTask(1, shared.CMD_TYPE_SHELL, args)
	if err != nil {
		t.Fatalf("EnqueueTask: %v", err)
	}

	// When: caller code mutates both the returned task and original args slice.
	task.CmdType = shared.CMD_TYPE_INJECT
	task.Args[0] = 'x'
	args[1] = 'x'

	// Then: the internal queued task remains the original allowed task.
	tasks := sm.DequeueTasks(1)
	if len(tasks) != 1 {
		t.Fatalf("expected one queued task, got %d", len(tasks))
	}
	if tasks[0].CmdType != shared.CMD_TYPE_SHELL {
		t.Fatalf("expected shell command, got %d", tasks[0].CmdType)
	}
	if !bytes.Equal(tasks[0].Args, []byte("whoami")) {
		t.Fatalf("task args mutated: %q", tasks[0].Args)
	}
}

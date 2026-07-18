package server

import (
	"fmt"
	"sync"
	"time"

	"youmu/shared"
)

// SessionManager manages active youmu sessions.
type SessionManager struct {
	mu       sync.RWMutex
	sessions map[uint32]*shared.Session
}

// NewSessionManager creates a new session manager.
func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[uint32]*shared.Session),
	}
}

// Register adds a new session from metadata.
func (sm *SessionManager) Register(meta shared.BeaconMeta) *shared.Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	s := &shared.Session{
		ID:        meta.BeaconID,
		Meta:      meta,
		SleepMs:   shared.DefaultSleepMs,
		Jitter:    shared.DefaultJitter,
		LastSeen:  time.Now(),
		TaskQueue: make([]*shared.Task, 0),
		Alive:     true,
		StartedAt: time.Now(),
	}
	sm.sessions[s.ID] = s
	return cloneSession(s)
}

// Get returns a session by ID.
func (sm *SessionManager) Get(id uint32) (*shared.Session, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	s, ok := sm.sessions[id]
	if !ok {
		return nil, false
	}
	return cloneSession(s), true
}

// Touch updates the last seen time for a session.
func (sm *SessionManager) Touch(id uint32) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if s, ok := sm.sessions[id]; ok {
		s.LastSeen = time.Now()
	}
}

// EnqueueTask adds a task to a session's queue.
func (sm *SessionManager) EnqueueTask(beaconID uint32, cmdType uint32, args []byte) (*shared.Task, error) {
	if !isTaskCommandSupported(cmdType) {
		return nil, fmt.Errorf("unsupported command type %d", cmdType)
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	s, ok := sm.sessions[beaconID]
	if !ok {
		return nil, fmt.Errorf("session %d not found", beaconID)
	}

	task := &shared.Task{
		ID:        generateTaskID(),
		BeaconID:  beaconID,
		CmdType:   cmdType,
		Args:      append([]byte(nil), args...),
		CreatedAt: time.Now(),
	}
	s.TaskQueue = append(s.TaskQueue, task)
	return cloneTask(task), nil
}

// DequeueTasks removes and returns all pending tasks for a session.
func (sm *SessionManager) DequeueTasks(beaconID uint32) []*shared.Task {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	s, ok := sm.sessions[beaconID]
	if !ok {
		return nil
	}

	tasks := cloneTaskQueue(s.TaskQueue)
	s.TaskQueue = make([]*shared.Task, 0)
	return tasks
}

// List returns all active sessions.
func (sm *SessionManager) List() []*shared.Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make([]*shared.Session, 0, len(sm.sessions))
	for _, s := range sm.sessions {
		result = append(result, cloneSession(s))
	}
	return result
}

// Remove marks a session as dead.
func (sm *SessionManager) Remove(id uint32) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if s, ok := sm.sessions[id]; ok {
		s.Alive = false
		delete(sm.sessions, id)
	}
}

// PruneDead removes sessions that haven't checked in within the timeout.
func (sm *SessionManager) PruneDead(timeout time.Duration) int {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	pruned := 0
	for id, s := range sm.sessions {
		if time.Since(s.LastSeen) > timeout {
			s.Alive = false
			delete(sm.sessions, id)
			pruned++
		}
	}
	return pruned
}

// generateTaskID generates a unique task ID.
var taskIDCounter uint32

func generateTaskID() uint32 {
	taskIDCounter++
	return taskIDCounter
}

func cloneSession(s *shared.Session) *shared.Session {
	if s == nil {
		return nil
	}
	clone := *s
	clone.Meta.InternalIP = append([]byte(nil), s.Meta.InternalIP...)
	clone.TaskQueue = cloneTaskQueue(s.TaskQueue)
	return &clone
}

func cloneTaskQueue(tasks []*shared.Task) []*shared.Task {
	clone := make([]*shared.Task, len(tasks))
	for i, task := range tasks {
		clone[i] = cloneTask(task)
	}
	return clone
}

func cloneTask(task *shared.Task) *shared.Task {
	if task == nil {
		return nil
	}
	clone := *task
	clone.Args = append([]byte(nil), task.Args...)
	return &clone
}

package shared

import (
	"net"
	"time"
)

// BeaconMeta holds metadata about a beacon session.
// Sent encrypted during initial check-in.
type BeaconMeta struct {
	// AES key for this session (16 bytes, random)
	AESKey [16]byte
	// Charset (code page)
	Charset uint16
	// Unique beacon ID (random, assigned at compile time or generated)
	BeaconID uint32
	// Process ID
	PID uint32
	// Port (0 if not applicable)
	Port uint16
	// Flags (bit 0: x64, bit 1: high integrity, etc.)
	Flags uint32
	// OS version
	OSMajor uint16
	OSMinor uint16
	OSBuild uint16
	// Internal IP address
	InternalIP net.IP
	// Computer name
	Computer string
	// Username
	Username string
	// Process name
	ProcessName string
}

// Task represents a command to be executed by a beacon.
type Task struct {
	// Unique task ID
	ID uint32
	// Beacon ID this task is for
	BeaconID uint32
	// Command type (CMD_TYPE_*)
	CmdType uint32
	// Raw arguments/data for the command
	Args []byte
	// Timestamp when task was created
	CreatedAt time.Time
}

// TaskResult represents the output of a task execution.
type TaskResult struct {
	// Task ID this result is for
	TaskID uint32
	// Beacon ID
	BeaconID uint32
	// Callback type (CALLBACK_*)
	CallbackType uint32
	// Output data
	Output []byte
	// Error message (empty if success)
	Error string
}

// Session represents an active beacon session on the server side.
type Session struct {
	// Unique beacon ID
	ID uint32
	// Metadata from initial check-in
	Meta BeaconMeta
	// Current sleep time in milliseconds
	SleepMs int
	// Current jitter percentage (0-100)
	Jitter int
	// Last check-in time
	LastSeen time.Time
	// Pending tasks to send
	TaskQueue []*Task
	// Whether session is alive
	Alive bool
	// Session start time
	StartedAt time.Time
}

// Frame is the wire format for beacon <-> server communication.
//
// Binary layout:
//   [4B total_len] [AES_CBC([4B counter][4B data_len][4B reply_type][data])] [16B HMAC]
//
// On first check-in, the AES key is RSA-encrypted in the Cookie/Header.
type Frame struct {
	// Monotonically increasing counter (anti-replay)
	Counter uint32
	// Reply/callback type
	ReplyType uint32
	// Payload data
	Data []byte
}

// Config holds beacon compile-time configuration, injected via -ldflags.
type Config struct {
	// C2 server URL(s), comma-separated
	ServerURLs []string
	// RSA public key (PEM, base64-encoded)
	RSAPublicKey string
	// Initial sleep time in milliseconds
	SleepMs int
	// Initial jitter percentage (0-100)
	Jitter int
	// Kill date (RFC3339 format, empty = no kill date)
	KillDate string
	// User-Agent string
	UserAgent string
	// Submit URI (default: /submit.php)
	SubmitURI string
	// Get URI (default: /load)
	GetURI string
}

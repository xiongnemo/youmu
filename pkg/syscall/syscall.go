// Package syscall contains low-level syscall wrapper scaffolding for platform experiments.
// Higher-level process injection and fileless execution remain roadmap work.
//
// On Windows, this uses indirect syscalls via ntdll.dll SSN resolution.
// On Linux/BSD, this uses syscall.Syscall() directly.
package syscall

import "errors"

var (
	ErrNotImplemented = errors.New("syscall: not implemented on this platform")
	ErrSSNNotFound    = errors.New("syscall: SSN not found for function")
	ErrHookDetection  = errors.New("syscall: function is hooked and fallback failed")
)

// Memory protection constants (cross-platform)
const (
	PROT_NONE  = 0x0
	PROT_READ  = 0x1
	PROT_WRITE = 0x2
	PROT_EXEC  = 0x4
)

// mmap flags (Linux/BSD)
const (
	MAP_PRIVATE   = 0x02
	MAP_ANONYMOUS = 0x20
	MAP_FIXED     = 0x10
)

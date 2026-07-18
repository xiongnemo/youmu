package reflector

import (
	"errors"
	"fmt"
	"runtime"
)

var (
	ErrUnsupportedArch = errors.New("reflector: unsupported architecture for this platform")
)

// Loader is the interface for platform-specific reflective loaders.
type Loader interface {
	// Load loads a binary from memory and returns the entry point address.
	Load(data []byte) (entryPoint uintptr, err error)
	// Execute calls the entry point.
	Execute(entryPoint uintptr, args ...uintptr) error
	// Cleanup frees memory allocated during loading.
	Cleanup() error
}

// BinaryType represents the type of binary format.
type BinaryType int

const (
	BinaryTypePE  BinaryType = iota
	BinaryTypeELF
	BinaryTypeMachO
)

// DetectBinaryType detects the binary format from the first few bytes.
func DetectBinaryType(data []byte) BinaryType {
	if len(data) < 4 {
		return BinaryTypePE
	}
	if data[0] == 'M' && data[1] == 'Z' {
		return BinaryTypePE
	}
	if data[0] == 0x7f && data[1] == 'E' && data[2] == 'L' && data[3] == 'F' {
		return BinaryTypeELF
	}
	return BinaryTypePE
}

// NewLoader creates a platform-appropriate loader for the given binary.
func NewLoader(data []byte) (Loader, error) {
	binType := DetectBinaryType(data)
	switch binType {
	case BinaryTypePE:
		if runtime.GOOS != "windows" {
			return nil, fmt.Errorf("PE loading only supported on Windows")
		}
		return newPELoader(), nil
	case BinaryTypeELF:
		if runtime.GOOS == "windows" {
			return nil, fmt.Errorf("ELF loading not supported on Windows")
		}
		return newELFLoader(), nil
	default:
		return nil, fmt.Errorf("unsupported binary type")
	}
}

// Section represents a loaded binary section.
type Section struct {
	Name            string
	VirtualAddr     uintptr
	VirtualSize     uint32
	Characteristics uint32
}

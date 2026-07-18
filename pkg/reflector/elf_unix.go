//go:build linux || darwin || freebsd

package reflector

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unsafe"

	gosyscall "syscall"
)

var (
	ErrInvalidFormat   = errors.New("reflector: invalid ELF format")
	ErrAllocateFailed  = errors.New("reflector: memory allocation failed")
)

// elfLoader loads an ELF file from memory on Linux/macOS/BSD.
type elfLoader struct {
	baseAddr   uintptr
	entryPoint uintptr
	size       int
	mapped     []byte
}

func newELFLoader() *elfLoader {
	return &elfLoader{}
}

// Load loads an ELF from memory into the current process.
func (l *elfLoader) Load(data []byte) (uintptr, error) {
	if len(data) < 64 {
		return 0, ErrInvalidFormat
	}

	// Verify ELF magic
	if data[0] != 0x7f || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
		return 0, ErrInvalidFormat
	}

	// Check 64-bit
	if data[4] != 2 { // ELFCLASS64
		return 0, ErrUnsupportedArch
	}

	// Parse ELF header
	entry := binary.LittleEndian.Uint64(data[24:32])
	phOff := binary.LittleEndian.Uint64(data[32:40])
	phNum := binary.LittleEndian.Uint16(data[56:58])
	phEntSize := binary.LittleEndian.Uint16(data[54:56])

	// Find total memory size needed
	var maxAddr uint64
	for i := uint16(0); i < phNum; i++ {
		ph := phOff + uint64(i)*uint64(phEntSize)
		if ph+56 > uint64(len(data)) {
			break
		}
		pType := binary.LittleEndian.Uint32(data[ph : ph+4])
		if pType != 1 { // PT_LOAD
			continue
		}
		pVaddr := binary.LittleEndian.Uint64(data[ph+16 : ph+24])
		pMemsz := binary.LittleEndian.Uint64(data[ph+32 : ph+40])
		end := pVaddr + pMemsz
		if end > maxAddr {
			maxAddr = end
		}
	}

	if maxAddr == 0 {
		return 0, ErrInvalidFormat
	}

	// Allocate memory via mmap
	size := int(maxAddr)
	addr, err := mmap(0, size, gosyscall.PROT_READ|gosyscall.PROT_WRITE,
		gosyscall.MAP_PRIVATE|0x20 /* MAP_ANONYMOUS */, -1, 0)
	if err != nil {
		return 0, fmt.Errorf("mmap: %w", err)
	}

	l.baseAddr = addr
	l.size = size
	l.mapped = unsafe.Slice((*byte)(unsafe.Pointer(addr)), size)

	// Load PT_LOAD segments
	for i := uint16(0); i < phNum; i++ {
		ph := phOff + uint64(i)*uint64(phEntSize)
		if ph+56 > uint64(len(data)) {
			break
		}
		pType := binary.LittleEndian.Uint32(data[ph : ph+4])
		if pType != 1 { // PT_LOAD
			continue
		}

		pOffset := binary.LittleEndian.Uint64(data[ph+8 : ph+16])
		pVaddr := binary.LittleEndian.Uint64(data[ph+16 : ph+24])
		pFilesz := binary.LittleEndian.Uint64(data[ph+32 : ph+40])
		pMemsz := binary.LittleEndian.Uint64(data[ph+40 : ph+48])
		pFlags := binary.LittleEndian.Uint32(data[ph+4 : ph+8])

		// Copy file data
		if pFilesz > 0 && pOffset+pFilesz <= uint64(len(data)) {
			copy(l.mapped[pVaddr:pVaddr+pFilesz], data[pOffset:pOffset+pFilesz])
		}

		// Set memory protection
		prot := 0
		if pFlags&0x1 != 0 { // PF_X
			prot |= gosyscall.PROT_EXEC
		}
		if pFlags&0x2 != 0 { // PF_W
			prot |= gosyscall.PROT_WRITE
		}
		if pFlags&0x4 != 0 { // PF_R
			prot |= gosyscall.PROT_READ
		}

		// Align to page boundary
		pageSize := 4096
		pageAddr := (addr + uintptr(pVaddr)) & ^uintptr(pageSize-1)
		pageEnd := ((addr + uintptr(pVaddr) + uintptr(pMemsz)) + uintptr(pageSize-1)) & ^uintptr(pageSize-1)
		mprotect(pageAddr, int(pageEnd-pageAddr), prot)
	}

	l.entryPoint = addr + uintptr(entry)
	return l.entryPoint, nil
}

// Execute calls the entry point as a function.
func (l *elfLoader) Execute(entryPoint uintptr, args ...uintptr) error {
	// Create a new thread to execute the entry point
	// Use clone syscall on Linux
	// For simplicity, we'll call it directly (blocking)
	if len(args) > 0 {
		// Call as: int entry(void* arg)
		ret, _, errno := gosyscall.Syscall(entryPoint, args[0], 0, 0)
		if ret != 0 && errno != 0 {
			return fmt.Errorf("entry returned %d, errno: %v", ret, errno)
		}
	} else {
		ret, _, errno := gosyscall.Syscall(entryPoint, 0, 0, 0)
		if ret != 0 && errno != 0 {
			return fmt.Errorf("entry returned %d, errno: %v", ret, errno)
		}
	}
	return nil
}

// Cleanup frees the mapped memory.
func (l *elfLoader) Cleanup() error {
	if l.baseAddr == 0 || l.size == 0 {
		return nil
	}
	return munmap(l.baseAddr, l.size)
}

// mmap wraps the mmap syscall.
func mmap(addr uintptr, length int, prot, flags int, fd int, offset int) (uintptr, error) {
	r1, _, errno := gosyscall.Syscall6(
		9, // SYS_MMAP
		addr,
		uintptr(length),
		uintptr(prot),
		uintptr(flags),
		uintptr(fd),
		uintptr(offset),
	)
	if errno != 0 {
		return 0, errno
	}
	return r1, nil
}

// munmap wraps the munmap syscall.
func munmap(addr uintptr, length int) error {
	_, _, errno := gosyscall.Syscall(
		11, // SYS_MUNMAP
		addr,
		uintptr(length),
		0,
	)
	if errno != 0 {
		return errno
	}
	return nil
}

// mprotect wraps the mprotect syscall.
func mprotect(addr uintptr, length int, prot int) error {
	_, _, errno := gosyscall.Syscall(
		10, // SYS_MPROTECT
		addr,
		uintptr(length),
		uintptr(prot),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

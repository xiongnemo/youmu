//go:build windows

package reflector

import (
	"encoding/binary"
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	ErrInvalidFormat    = errors.New("reflector: invalid PE format")
	ErrAllocateFailed   = errors.New("reflector: memory allocation failed")
	ErrSectionTooSmall  = errors.New("reflector: section data too small")
)

// peLoader loads a PE file from memory on Windows.
type peLoader struct {
	baseAddr   uintptr
	entryPoint uintptr
	size       uint32
}

func newPELoader() *peLoader {
	return &peLoader{}
}

// Load loads a PE from memory into the current process.
func (l *peLoader) Load(data []byte) (uintptr, error) {
	if len(data) < 64 {
		return 0, ErrInvalidFormat
	}

	// Verify MZ header
	if data[0] != 'M' || data[1] != 'Z' {
		return 0, ErrInvalidFormat
	}

	// Get PE offset from DOS header (at 0x3C)
	peOff := binary.LittleEndian.Uint32(data[0x3C:0x40])
	if uint64(peOff)+24 > uint64(len(data)) {
		return 0, ErrInvalidFormat
	}

	// Verify PE signature
	if data[peOff] != 'P' || data[peOff+1] != 'E' || data[peOff+2] != 0 || data[peOff+3] != 0 {
		return 0, ErrInvalidFormat
	}

	// Parse NT headers
	nt := peOff + 4
	numSections := binary.LittleEndian.Uint16(data[nt+2 : nt+4])
	optHdrSize := binary.LittleEndian.Uint16(data[nt+16 : nt+18])

	// Parse optional header (PE32+)
	opt := nt + 20
	if binary.LittleEndian.Uint16(data[opt:opt+2]) != 0x20b {
		return 0, fmt.Errorf("not a PE32+ image")
	}

	sizeOfImage := binary.LittleEndian.Uint32(data[opt+56 : opt+60])
	entryRVA := binary.LittleEndian.Uint32(data[opt+16 : opt+20])

	// Allocate memory
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	virtualAlloc := kernel32.NewProc("VirtualAlloc")

	addr, _, _ := virtualAlloc.Call(0, uintptr(sizeOfImage), 0x3000, 0x04) // MEM_COMMIT|MEM_RESERVE, PAGE_READWRITE
	if addr == 0 {
		return 0, ErrAllocateFailed
	}

	l.baseAddr = addr
	l.size = sizeOfImage

	// Copy headers
	headerSize := binary.LittleEndian.Uint32(data[opt+60 : opt+64])
	if headerSize > uint32(len(data)) {
		headerSize = uint32(len(data))
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(addr)), headerSize), data[:headerSize])

	// Copy sections
	secStart := opt + uint32(optHdrSize)
	for i := uint16(0); i < numSections; i++ {
		sec := secStart + uint32(i)*40
		if sec+40 > uint32(len(data)) {
			break
		}

		virtSize := binary.LittleEndian.Uint32(data[sec+8 : sec+12])
		virtAddr := binary.LittleEndian.Uint32(data[sec+12 : sec+16])
		rawSize := binary.LittleEndian.Uint32(data[sec+16 : sec+20])
		rawOff := binary.LittleEndian.Uint32(data[sec+20 : sec+24])

		if rawSize > 0 && rawOff+rawSize <= uint32(len(data)) && virtAddr+virtSize <= sizeOfImage {
			dst := addr + uintptr(virtAddr)
			copy(unsafe.Slice((*byte)(unsafe.Pointer(dst)), virtSize), data[rawOff:rawOff+rawSize])
		}
	}

	// Process relocations (simplified - handle DIR64 type)
	relocRVA := binary.LittleEndian.Uint32(data[opt+120 : opt+124])
	relocSize := binary.LittleEndian.Uint32(data[opt+124 : opt+128])
	if relocRVA > 0 && relocSize > 0 {
		imageBase := binary.LittleEndian.Uint64(data[opt+24 : opt+32])
		delta := int64(addr) - int64(imageBase)
		if delta != 0 {
			l.processRelocations(data, relocRVA, relocSize, addr, delta)
		}
	}

	// Set entry point
	l.entryPoint = addr + uintptr(entryRVA)
	return l.entryPoint, nil
}

// processRelocations applies base relocations.
func (l *peLoader) processRelocations(data []byte, relocRVA, relocSize uint32, baseAddr uintptr, delta int64) {
	offset := relocRVA
	end := relocRVA + relocSize

	for offset < end && uint64(offset)+8 <= uint64(len(data)) {
		pageRVA := binary.LittleEndian.Uint32(data[offset : offset+4])
		blockSize := binary.LittleEndian.Uint32(data[offset+4 : offset+8])

		if blockSize < 8 {
			break
		}

		numEntries := (blockSize - 8) / 2
		for j := uint32(0); j < numEntries; j++ {
			entryOff := offset + 8 + j*2
			if entryOff+2 > uint32(len(data)) {
				break
			}
			entry := binary.LittleEndian.Uint16(data[entryOff : entryOff+2])
			entryType := entry >> 12
			entryOffset := entry & 0x0FFF

			if entryType == 0 { // ABSOLUTE
				continue
			}
			if entryType == 10 { // DIR64
				patchAddr := baseAddr + uintptr(pageRVA) + uintptr(entryOffset)
				old := *(*int64)(unsafe.Pointer(patchAddr))
				*(*int64)(unsafe.Pointer(patchAddr)) = old + delta
			}
		}

		if blockSize == 0 {
			break
		}
		offset += blockSize
	}
}

// Execute calls the entry point as DllMain(NULL, DLL_PROCESS_ATTACH, NULL).
func (l *peLoader) Execute(entryPoint uintptr, args ...uintptr) error {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createThread := kernel32.NewProc("CreateThread")

	var threadID uintptr
	handle, _, _ := createThread.Call(0, 0, entryPoint, 0, 0, threadID)
	if handle == 0 {
		return fmt.Errorf("CreateThread failed")
	}

	// Wait for thread to complete (optional)
	if len(args) > 0 && args[0] != 0 {
		kernel32.NewProc("WaitForSingleObject").Call(handle, args[0])
	}

	return nil
}

// Cleanup frees the loaded image.
func (l *peLoader) Cleanup() error {
	if l.baseAddr == 0 {
		return nil
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	virtualFree := kernel32.NewProc("VirtualFree")
	virtualFree.Call(l.baseAddr, 0, 0x8000) // MEM_RELEASE
	l.baseAddr = 0
	return nil
}

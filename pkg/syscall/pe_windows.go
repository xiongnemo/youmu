//go:build windows

package syscall

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// PE structures for parsing ntdll.dll export table.

type dosHeader struct {
	Signature    uint16
	_            [58]byte
	PEOffset     uint32
}

type peHeader struct {
	Signature    uint32
	Machine      uint16
	NumSections  uint16
	_            [12]byte
	OptHdrSize   uint16
	Characteristics uint16
}

type optionalHeader64 struct {
	Magic               uint16
	_                   [22]byte
	ImageBase           uint64
	_                   [60]byte
	NumberOfRvaAndSizes uint32
	_                   [16]byte
	ExportDirRVA        uint32
	ExportDirSize       uint32
}

type exportDirectory struct {
	_                  uint32 // Characteristics
	_                  uint32 // TimeDateStamp
	_                  uint16 // MajorVersion
	_                  uint16 // MinorVersion
	NameRVA            uint32
	OrdinalBase        uint32
	NumberOfFunctions  uint32
	NumberOfNames      uint32
	AddressOfFunctions uint32
	NumberOfNamesPtr   uint32
	AddressOfNameOrdinals uint32
}

// exportEntry holds a resolved ntdll export.
type exportEntry struct {
	Name    string
	Addr    uintptr // Absolute address in memory
	Ordinal uint16
}

// parseExports parses the PE export table of a mapped DLL and returns all exports.
func parseExports(base uintptr) ([]exportEntry, error) {
	// Read DOS header
	dos := (*dosHeader)(unsafe.Pointer(base))
	if dos.Signature != 0x5A4D { // "MZ"
		return nil, fmt.Errorf("invalid DOS signature: 0x%x", dos.Signature)
	}

	// Read PE header
	peBase := base + uintptr(dos.PEOffset)
	pe := (*peHeader)(unsafe.Pointer(peBase))
	if pe.Signature != 0x00004550 { // "PE\0\0"
		return nil, fmt.Errorf("invalid PE signature: 0x%x", pe.Signature)
	}

	// Read optional header
	optBase := peBase + unsafe.Sizeof(*pe)
	opt := (*optionalHeader64)(unsafe.Pointer(optBase))
	if opt.Magic != 0x20b { // PE32+
		return nil, fmt.Errorf("not a PE32+ image: 0x%x", opt.Magic)
	}

	// Read export directory
	if opt.ExportDirRVA == 0 {
		return nil, fmt.Errorf("no export directory")
	}
	exportDir := (*exportDirectory)(unsafe.Pointer(base + uintptr(opt.ExportDirRVA)))

	// Parse export entries
	numNames := int(exportDir.NumberOfNames)
	if numNames == 0 {
		return nil, fmt.Errorf("no named exports")
	}

	// Arrays are RVAs, need to add base
	nameRVAs := (*[1 << 20]uint32)(unsafe.Pointer(base + uintptr(exportDir.NumberOfNamesPtr)))[:numNames:numNames]
	ordinals := (*[1 << 20]uint16)(unsafe.Pointer(base + uintptr(exportDir.AddressOfNameOrdinals)))[:numNames:numNames]
	funcRVAs := (*[1 << 20]uint32)(unsafe.Pointer(base + uintptr(exportDir.AddressOfFunctions)))[:int(exportDir.NumberOfFunctions):int(exportDir.NumberOfFunctions)]

	exports := make([]exportEntry, 0, numNames)
	for i := 0; i < numNames; i++ {
		namePtr := base + uintptr(nameRVAs[i])
		name := goStringFromPtr(namePtr)
		ordinal := ordinals[i]
		funcRVA := funcRVAs[ordinal]
		addr := base + uintptr(funcRVA)

		exports = append(exports, exportEntry{
			Name:    name,
			Addr:    addr,
			Ordinal: ordinal,
		})
	}
	return exports, nil
}

// goStringFromPtr reads a null-terminated C string from memory.
func goStringFromPtr(addr uintptr) string {
	// Walk until null terminator
	end := addr
	for *(*byte)(unsafe.Pointer(end)) != 0 {
		end++
	}
	length := int(end - addr)
	if length == 0 {
		return ""
	}
	buf := make([]byte, length)
	for i := 0; i < length; i++ {
		buf[i] = *(*byte)(unsafe.Pointer(addr + uintptr(i)))
	}
	return string(buf)
}

// mapNtdll maps a clean copy of ntdll.dll from disk into memory.
// This is used as a fallback when the in-memory ntdll is hooked.
func mapNtdll() (uintptr, []byte, error) {
	windir := os.Getenv("SystemRoot")
	if windir == "" {
		windir = `C:\Windows`
	}
	path := windir + `\System32\ntdll.dll`
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, fmt.Errorf("read ntdll.dll: %w", err)
	}
	if len(data) < 0x1000 {
		return 0, nil, fmt.Errorf("ntdll.dll too small: %d bytes", len(data))
	}
	return uintptr(unsafe.Pointer(&data[0])), data, nil
}

// getNtdllBase returns the base address of ntdll.dll loaded in the current process.
func getNtdllBase() (uintptr, error) {
	// Use PEB to find ntdll
	// On x64 Windows, PEB is at gs:[0x60]
	// PEB → Ldr → InMemoryOrderModuleList → ntdll.dll
	//
	// For simplicity, we use the Windows API approach:
	// GetModuleHandle("ntdll.dll")
	modHandle, err := syscall.LoadDLL("ntdll.dll")
	if err != nil {
		return 0, fmt.Errorf("load ntdll.dll: %w", err)
	}
	return uintptr(modHandle.Handle), nil
}

// Package bof contains partial Beacon Object File (BOF/COFF) parser scaffolding.
// Complete BOF execution, Beacon API callbacks, and cross-platform runtime support
// remain roadmap work.
//
// Platform support:
//   - Windows: partial COFF parsing and import-resolution study code
//   - Linux/macOS: partial parser scaffolding; runtime support is incomplete
package bof

import (
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
)

var (
	ErrInvalidCOFF     = errors.New("bof: invalid COFF format")
	ErrUnsupportedArch = errors.New("bof: unsupported architecture")
	ErrSymbolNotFound  = errors.New("bof: symbol not found")
)

// COFFHeader represents a COFF file header.
type COFFHeader struct {
	Machine              uint16
	NumberOfSections     uint16
	TimeDateStamp        uint32
	PointerToSymbolTable uint32
	NumberOfSymbols      uint32
	SizeOfOptionalHeader uint16
	Characteristics      uint16
}

// SectionHeader represents a COFF section header.
type SectionHeader struct {
	Name                 [8]byte
	VirtualSize          uint32
	VirtualAddress       uint32
	SizeOfRawData        uint32
	PointerToRawData     uint32
	PointerToRelocations uint32
	PointerToLinenumbers uint32
	NumberOfRelocations  uint16
	NumberOfLinenumbers  uint16
	Characteristics      uint32
}

// COFFSymbol represents a COFF symbol table entry.
type COFFSymbol struct {
	Name               [8]byte
	Value              uint32
	SectionNumber      int16
	Type               uint16
	StorageClass       uint8
	NumberOfAuxSymbols uint8
}

// Relocation represents a COFF relocation entry.
type Relocation struct {
	VirtualAddress   uint32
	SymbolTableIndex uint32
	Type             uint16
}

// COFFLoader parses COFF (BOF) files and holds partial loader state.
type COFFLoader struct {
	data         []byte
	header       COFFHeader
	sections     []SectionHeader
	symbols      []COFFSymbol
	relocations  map[uint16][]Relocation
	stringTable  []byte
	textData     []byte
	textAddr     uintptr
	symbolMap    map[string]uintptr // Resolved symbol addresses
	got          []uintptr          // Global Offset Table
	outputBuffer []byte             // Buffer for BOF output
}

// NewCOFFLoader creates a new COFF loader.
func NewCOFFLoader() *COFFLoader {
	return &COFFLoader{
		symbolMap:   make(map[string]uintptr),
		relocations: make(map[uint16][]Relocation),
	}
}

// Load loads a COFF file from memory.
func (l *COFFLoader) Load(data []byte) error {
	if len(data) < 20 {
		return ErrInvalidCOFF
	}

	l.data = data

	// Parse COFF header
	l.header = COFFHeader{
		Machine:              binary.LittleEndian.Uint16(data[0:2]),
		NumberOfSections:     binary.LittleEndian.Uint16(data[2:4]),
		TimeDateStamp:        binary.LittleEndian.Uint32(data[4:8]),
		PointerToSymbolTable: binary.LittleEndian.Uint32(data[8:12]),
		NumberOfSymbols:      binary.LittleEndian.Uint32(data[12:16]),
		SizeOfOptionalHeader: binary.LittleEndian.Uint16(data[16:18]),
		Characteristics:      binary.LittleEndian.Uint16(data[18:20]),
	}

	// Verify machine type
	if l.header.Machine != 0x8664 { // AMD64
		return fmt.Errorf("%w: machine=0x%x", ErrUnsupportedArch, l.header.Machine)
	}

	// Parse section headers
	secStart := 20 + uint32(l.header.SizeOfOptionalHeader)
	for i := uint16(0); i < l.header.NumberOfSections; i++ {
		off := secStart + uint32(i)*40
		if off+40 > uint32(len(data)) {
			break
		}
		var sec SectionHeader
		copy(sec.Name[:], data[off:off+8])
		sec.VirtualSize = binary.LittleEndian.Uint32(data[off+8 : off+12])
		sec.VirtualAddress = binary.LittleEndian.Uint32(data[off+12 : off+16])
		sec.SizeOfRawData = binary.LittleEndian.Uint32(data[off+16 : off+20])
		sec.PointerToRawData = binary.LittleEndian.Uint32(data[off+20 : off+24])
		sec.PointerToRelocations = binary.LittleEndian.Uint32(data[off+24 : off+28])
		sec.NumberOfRelocations = binary.LittleEndian.Uint16(data[off+32 : off+34])
		sec.Characteristics = binary.LittleEndian.Uint32(data[off+36 : off+40])
		l.sections = append(l.sections, sec)
	}

	// Parse symbol table
	if l.header.PointerToSymbolTable > 0 && l.header.NumberOfSymbols > 0 {
		symOff := l.header.PointerToSymbolTable
		for i := uint32(0); i < l.header.NumberOfSymbols; i++ {
			off := symOff + i*18
			if off+18 > uint32(len(data)) {
				break
			}
			var sym COFFSymbol
			copy(sym.Name[:], data[off:off+8])
			sym.Value = binary.LittleEndian.Uint32(data[off+8 : off+12])
			sym.SectionNumber = int16(binary.LittleEndian.Uint16(data[off+12 : off+14]))
			sym.Type = binary.LittleEndian.Uint16(data[off+14 : off+16])
			sym.StorageClass = data[off+16]
			sym.NumberOfAuxSymbols = data[off+17]
			l.symbols = append(l.symbols, sym)

			// Skip auxiliary symbols
			i += uint32(sym.NumberOfAuxSymbols)
		}
	}

	// Parse string table
	strOff := l.header.PointerToSymbolTable + l.header.NumberOfSymbols*18
	if strOff+4 <= uint32(len(data)) {
		strLen := binary.LittleEndian.Uint32(data[strOff : strOff+4])
		if strOff+strLen <= uint32(len(data)) {
			l.stringTable = data[strOff : strOff+strLen]
		}
	}

	// Parse relocations for each section
	for i, sec := range l.sections {
		if sec.PointerToRelocations == 0 || sec.NumberOfRelocations == 0 {
			continue
		}
		for j := uint16(0); j < sec.NumberOfRelocations; j++ {
			off := sec.PointerToRelocations + uint32(j)*10
			if off+10 > uint32(len(data)) {
				break
			}
			rel := Relocation{
				VirtualAddress:   binary.LittleEndian.Uint32(data[off : off+4]),
				SymbolTableIndex: binary.LittleEndian.Uint32(data[off+4 : off+8]),
				Type:             binary.LittleEndian.Uint16(data[off+8 : off+10]),
			}
			l.relocations[uint16(i)] = append(l.relocations[uint16(i)], rel)
		}
	}

	return nil
}

// GetSymbolName resolves a symbol name from the symbol table.
func (l *COFFLoader) GetSymbolName(symIdx uint32) string {
	if symIdx >= uint32(len(l.symbols)) {
		return ""
	}
	sym := l.symbols[symIdx]

	// Check if name is in string table
	if sym.Name[0] == 0 && sym.Name[1] == 0 && sym.Name[2] == 0 && sym.Name[3] == 0 {
		strOffset := binary.LittleEndian.Uint32(sym.Name[4:8])
		if strOffset < uint32(len(l.stringTable)) {
			end := strOffset
			for end < uint32(len(l.stringTable)) && l.stringTable[end] != 0 {
				end++
			}
			return string(l.stringTable[strOffset:end])
		}
	}

	// Inline name (up to 8 bytes)
	end := 0
	for end < 8 && sym.Name[end] != 0 {
		end++
	}
	return string(sym.Name[:end])
}

// GetSectionName returns the name of a section.
func (l *COFFLoader) GetSectionName(secIdx uint16) string {
	if secIdx >= uint16(len(l.sections)) {
		return ""
	}
	sec := l.sections[secIdx]
	end := 0
	for end < 8 && sec.Name[end] != 0 {
		end++
	}
	return string(sec.Name[:end])
}

// ResolveImports records resolvable external symbols for the partial loader.
// Windows import lookup is partial; Unix import lookup is not implemented.
func (l *COFFLoader) ResolveImports() error {
	for i, sym := range l.symbols {
		if sym.SectionNumber != 0 || sym.StorageClass != 2 { // EXTERNAL
			continue
		}

		name := l.GetSymbolName(uint32(i))
		if name == "" {
			continue
		}

		// Parse DLL$Function format (e.g., "kernel32$CreateFileA")
		addr, err := l.resolveSymbol(name)
		if err != nil {
			// Not critical - some symbols are internal
			continue
		}
		l.symbolMap[name] = addr
	}

	return nil
}

// resolveSymbol resolves a single symbol address.
func (l *COFFLoader) resolveSymbol(name string) (uintptr, error) {
	if runtime.GOOS == "windows" {
		return l.resolveSymbolWindows(name)
	}
	return l.resolveSymbolUnix(name)
}

// resolveSymbolWindows resolves a symbol on Windows using GetProcAddress.
func (l *COFFLoader) resolveSymbolWindows(name string) (uintptr, error) {
	// Parse "dll$function" format
	dll, funcName := parseDLLFunction(name)
	if dll == "" || funcName == "" {
		return 0, ErrSymbolNotFound
	}

	// Load the DLL
	mod, err := loadDLL(dll)
	if err != nil {
		return 0, err
	}

	// Get the function address
	addr, err := getProcAddress(mod, funcName)
	if err != nil {
		return 0, err
	}

	return addr, nil
}

// resolveSymbolUnix is a placeholder for future Linux/macOS symbol resolution.
func (l *COFFLoader) resolveSymbolUnix(_ string) (uintptr, error) {
	// On Unix, BOFs typically use a different naming convention
	// For now, return an error - full implementation would use dlsym
	return 0, ErrSymbolNotFound
}

// parseDLLFunction splits "dll$function" into (dll, function).
func parseDLLFunction(name string) (string, string) {
	for i, c := range name {
		if c == '$' {
			return name[:i], name[i+1:]
		}
	}
	return "", name
}

// Execute prepares placeholder output for a loaded BOF without invoking BOF code.
func (l *COFFLoader) Execute(entryFunc string, args []byte) ([]byte, error) {
	// Find the entry function
	entryAddr, ok := l.symbolMap[entryFunc]
	if !ok {
		// Try to find it in the text section
		return nil, fmt.Errorf("entry function %q not found", entryFunc)
	}

	// Set up output buffer
	l.outputBuffer = make([]byte, 65536)

	// Real BOF execution still needs
	// setting up the GOT, handling relocations, and passing beacon API callbacks
	_ = entryAddr

	return l.outputBuffer, nil
}

// GetOutput returns the BOF output buffer.
func (l *COFFLoader) GetOutput() []byte {
	return l.outputBuffer
}

// Helper functions for Windows DLL loading
func loadDLL(name string) (uintptr, error) {
	if runtime.GOOS != "windows" {
		return 0, ErrUnsupportedArch
	}
	return loadDLLWindows(name)
}

func getProcAddress(module uintptr, name string) (uintptr, error) {
	if runtime.GOOS != "windows" {
		return 0, ErrUnsupportedArch
	}
	return getProcAddressWindows(module, name)
}

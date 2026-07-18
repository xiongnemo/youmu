//go:build windows

package syscall

// DJB2Hash computes the djb2 hash of a string (case-insensitive).
// Used for API hash resolution to avoid plaintext function names in the binary.
func DJB2Hash(s string) uint32 {
	var hash uint32 = 5381
	for i := 0; i < len(s); i++ {
		c := s[i]
		// Convert to lowercase for case-insensitive comparison
		if c >= 'A' && c <= 'Z' {
			c = c + 32
		}
		hash = ((hash << 5) + hash) + uint32(c)
	}
	return hash
}

// ROR13Hash computes the ROR13 hash of a string (case-insensitive).
// Another common hash used in shellcode for API resolution.
func ROR13Hash(s string) uint32 {
	var hash uint32 = 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c + 32
		}
		hash = (hash >> 13) | (hash << 19) // ROR 13
		hash += uint32(c)
	}
	return hash
}

// ResolveByHash resolves a function address by its hash.
// Uses the DJB2 or ROR13 hash of the function name to look it up
// in the ntdll export table without storing plaintext strings.
func ResolveByHash(funcName string, exports []exportEntry) uintptr {
	hash := DJB2Hash(funcName)
	for _, e := range exports {
		if DJB2Hash(e.Name) == hash {
			return e.Addr
		}
	}
	return 0
}

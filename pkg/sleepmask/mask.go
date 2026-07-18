// Package sleepmask contains experimental helpers for XOR-masking registered memory regions.
// The package is not integrated as a complete beacon sleep-mask implementation.
package sleepmask

import (
	"crypto/rand"
	"time"
	"unsafe"
)

// Mask is a sleep mask that encrypts/decrypts memory regions.
type Mask struct {
	regions []Region
	key     [32]byte
}

// Region represents a memory region to be masked.
type Region struct {
	Addr unsafe.Pointer
	Size int
}

// New creates a new sleep mask.
func New() *Mask {
	m := &Mask{}
	rand.Read(m.key[:])
	return m
}

// AddRegion adds a memory region to be masked.
func (m *Mask) AddRegion(addr unsafe.Pointer, size int) {
	m.regions = append(m.regions, Region{Addr: addr, Size: size})
}

// Sleep encrypts all registered regions, sleeps, then decrypts.
func (m *Mask) Sleep(duration time.Duration) {
	m.MaskAll()
	time.Sleep(duration)
	m.UnmaskAll()
}

// MaskAll encrypts all registered regions with XOR.
func (m *Mask) MaskAll() {
	for _, r := range m.regions {
		xorRegion(r.Addr, r.Size, m.key[:])
	}
}

// UnmaskAll decrypts all registered regions (XOR is its own inverse).
func (m *Mask) UnmaskAll() {
	for _, r := range m.regions {
		xorRegion(r.Addr, r.Size, m.key[:])
	}
}

// xorRegion XORs a memory region with a key.
// The key rotates through the region.
func xorRegion(addr unsafe.Pointer, size int, key []byte) {
	if size <= 0 || len(key) == 0 {
		return
	}

	keyLen := len(key)

	for i := range size {
		p := (*byte)(unsafe.Add(addr, i))
		*p ^= key[i%keyLen]
	}
}

// RandomKey generates a random 32-byte key.
func RandomKey() [32]byte {
	var key [32]byte
	rand.Read(key[:])
	return key
}

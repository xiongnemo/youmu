package sleepmask

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestMaskAll_thenUnmaskAllRoundTripsRegisteredRegion(t *testing.T) {
	// Given: a deterministic mask key and one registered memory region.
	original := []byte("youmu sleepmask test region")
	buf := append([]byte(nil), original...)
	mask := &Mask{}
	for i := range mask.key {
		mask.key[i] = byte(i + 1)
	}
	mask.AddRegion(unsafe.Pointer(&buf[0]), len(buf))

	// When: the region is masked and then unmasked.
	mask.MaskAll()
	if bytes.Equal(buf, original) {
		t.Fatal("expected registered region to be changed after masking")
	}
	mask.UnmaskAll()

	// Then: XOR masking round-trips the original bytes.
	if !bytes.Equal(buf, original) {
		t.Fatalf("expected unmasked region to equal original bytes")
	}
}

package protocol

import (
	"bytes"
	"testing"

	youmucrypto "youmu/pkg/crypto"
)

func TestFrameCodecRoundTrip(t *testing.T) {
	var aesKey, hmacKey [16]byte
	copy(aesKey[:], []byte("0123456789abcdef"))
	copy(hmacKey[:], []byte("fedcba9876543210"))

	sender := NewFrameCodec(aesKey, hmacKey)
	receiver := NewFrameCodec(aesKey, hmacKey)

	testData := []byte("hello youmu, this is a test payload")
	replyType := uint32(0) // CALLBACK_OUTPUT

	// Encode
	wire, err := sender.Encode(replyType, testData)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// Decode
	gotType, gotData, err := receiver.Decode(wire)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	if gotType != replyType {
		t.Fatalf("reply type mismatch: expected %d, got %d", replyType, gotType)
	}
	if !bytes.Equal(testData, gotData) {
		t.Fatalf("data mismatch: expected %q, got %q", testData, gotData)
	}
}

func TestFrameCodecHMACTamper(t *testing.T) {
	var aesKey, hmacKey [16]byte
	copy(aesKey[:], []byte("0123456789abcdef"))
	copy(hmacKey[:], []byte("fedcba9876543210"))

	codec := NewFrameCodec(aesKey, hmacKey)

	wire, _ := codec.Encode(0, []byte("test"))

	// Tamper with the data
	wire[len(wire)-1] ^= 0xFF

	_, _, err := codec.Decode(wire)
	if err == nil {
		t.Fatal("expected HMAC verification failure, got nil")
	}
}

func TestMetadataRoundTrip(t *testing.T) {
	// Generate keys
	privKey, err := youmucrypto.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	pubKeyPEM, _ := youmucrypto.MarshalPublicKeyPEM(&privKey.PublicKey)
	privKeyPEM, _ := youmucrypto.MarshalPrivateKeyPEM(privKey)

	// Create metadata
	m := &Metadata{
		GlobalKey:   NewRandomGlobalKey(),
		CharsetANSI: 1252,
		CharsetOEM:  437,
		BeaconID:    12345,
		PID:         6789,
		Port:        0,
		Flags:       0x03, // x64 + high integrity
		OSMajor:     10,
		OSMinor:     0,
		OSBuild:     19044,
		InternalIP:  []byte{192, 168, 1, 100},
		Computer:    "DESKTOP-TEST",
		Username:    "testuser",
		ProcessName: "test.exe",
	}

	// Encode
	encoded := m.Encode()

	// Check magic
	if encoded[0] != 0xBE || encoded[1] != 0xEF {
		t.Fatalf("invalid magic: 0x%02x%02x", encoded[0], encoded[1])
	}

	// Encrypt and base64
	b64, err := m.EncryptAndEncode(pubKeyPEM)
	if err != nil {
		t.Fatalf("EncryptAndEncode: %v", err)
	}
	if len(b64) == 0 {
		t.Fatal("empty base64 output")
	}

	// Decrypt and parse
	decrypted, err := DecryptMetadata(b64, privKeyPEM)
	if err != nil {
		t.Fatalf("DecryptMetadata: %v", err)
	}

	// Verify fields
	if decrypted.BeaconID != m.BeaconID {
		t.Fatalf("BeaconID mismatch: %d != %d", decrypted.BeaconID, m.BeaconID)
	}
	if decrypted.PID != m.PID {
		t.Fatalf("PID mismatch: %d != %d", decrypted.PID, m.PID)
	}
	if decrypted.Computer != m.Computer {
		t.Fatalf("Computer mismatch: %q != %q", decrypted.Computer, m.Computer)
	}
	if decrypted.Username != m.Username {
		t.Fatalf("Username mismatch: %q != %q", decrypted.Username, m.Username)
	}
	if decrypted.ProcessName != m.ProcessName {
		t.Fatalf("ProcessName mismatch: %q != %q", decrypted.ProcessName, m.ProcessName)
	}
	if decrypted.OSMajor != m.OSMajor {
		t.Fatalf("OSMajor mismatch: %d != %d", decrypted.OSMajor, m.OSMajor)
	}
	if decrypted.GlobalKey != m.GlobalKey {
		t.Fatal("GlobalKey mismatch")
	}
}

func TestCodecRoundTrip(t *testing.T) {
	c := &Codec{}
	testData := []byte("hello youmu codec test")

	tests := []struct {
		name    string
		encoder uint32
	}{
		{"Base64", 0},
		{"Base64URL", 1},
		{"NetBIOS", 2},
		{"NetBIOSU", 3},
		{"Mask", 4},
		{"Hex", 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := c.EncodeWith(tt.encoder, testData)
			if err != nil {
				t.Fatalf("EncodeWith(%d): %v", tt.encoder, err)
			}
			decoded, err := c.DecodeWith(tt.encoder, encoded)
			if err != nil {
				t.Fatalf("DecodeWith(%d): %v", tt.encoder, err)
			}
			if !bytes.Equal(testData, decoded) {
				t.Fatalf("%s round-trip failed: %q != %q", tt.name, testData, decoded)
			}
		})
	}
}

package crypto

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	if priv.N.BitLen() != 2048 {
		t.Fatalf("expected 2048-bit key, got %d", priv.N.BitLen())
	}
}

func TestRSARoundTrip(t *testing.T) {
	priv, _ := GenerateKeyPair()
	plaintext := []byte("hello youmu")
	ciphertext, err := RSAEncrypt(&priv.PublicKey, plaintext)
	if err != nil {
		t.Fatalf("RSAEncrypt: %v", err)
	}
	decrypted, err := RSADecrypt(priv, ciphertext)
	if err != nil {
		t.Fatalf("RSADecrypt: %v", err)
	}
	if !bytes.Equal(plaintext, decrypted) {
		t.Fatalf("RSA round-trip failed: %q != %q", plaintext, decrypted)
	}
}

func TestKeyMarshalRoundTrip(t *testing.T) {
	priv, _ := GenerateKeyPair()
	pubPEM, _ := MarshalPublicKeyPEM(&priv.PublicKey)
	privPEM, _ := MarshalPrivateKeyPEM(priv)

	pub2, err := ParsePublicKeyPEM(pubPEM)
	if err != nil {
		t.Fatalf("ParsePublicKeyPEM: %v", err)
	}
	priv2, err := ParsePrivateKeyPEM(privPEM)
	if err != nil {
		t.Fatalf("ParsePrivateKeyPEM: %v", err)
	}
	if pub2.N.Cmp(priv.PublicKey.N) != 0 {
		t.Fatal("public key mismatch")
	}
	if priv2.N.Cmp(priv.N) != 0 {
		t.Fatal("private key mismatch")
	}
}

func TestAESCBCEncryptDecrypt(t *testing.T) {
	key := make([]byte, 16)
	rand.Read(key)
	iv := []byte("abcdefghijklmnop")
	plaintext := []byte("hello youmu, this is a test message")

	ciphertext, err := AESCBCEncrypt(key, iv, plaintext)
	if err != nil {
		t.Fatalf("AESCBCEncrypt: %v", err)
	}
	if len(ciphertext)%16 != 0 {
		t.Fatalf("ciphertext not aligned: len=%d", len(ciphertext))
	}

	decrypted, err := AESCBCDecrypt(key, iv, ciphertext)
	if err != nil {
		t.Fatalf("AESCBCDecrypt: %v", err)
	}
	// Trim padding 'A's
	decrypted = bytes.TrimRight(decrypted, "A")
	if !bytes.Equal(plaintext, decrypted) {
		t.Fatalf("AES round-trip failed: %q != %q", plaintext, decrypted)
	}
}

func TestAESCBCEncryptDecryptRaw(t *testing.T) {
	key := make([]byte, 16)
	rand.Read(key)
	iv := []byte("abcdefghijklmnop")
	plaintext := []byte("hello youmu raw")

	ciphertext, err := AESCBCEncryptRaw(key, iv, plaintext)
	if err != nil {
		t.Fatalf("AESCBCEncryptRaw: %v", err)
	}

	decrypted, err := AESCBCDecryptRaw(key, iv, ciphertext)
	if err != nil {
		t.Fatalf("AESCBCDecryptRaw: %v", err)
	}
	if !bytes.Equal(plaintext, decrypted) {
		t.Fatalf("AES raw round-trip failed: %q != %q", plaintext, decrypted)
	}
}

func TestHMACSHA256(t *testing.T) {
	key := make([]byte, 16)
	rand.Read(key)
	data := []byte("test data")

	mac := HMACSHA256(key, data)
	if len(mac) != HMACHashLen {
		t.Fatalf("HMAC length: expected %d, got %d", HMACHashLen, len(mac))
	}
	if !HMACVerify(key, data, mac) {
		t.Fatal("HMACVerify failed for valid MAC")
	}
	if HMACVerify(key, []byte("wrong data"), mac) {
		t.Fatal("HMACVerify passed for invalid MAC")
	}
}

func TestDeriveKeys(t *testing.T) {
	var globalKey [16]byte
	rand.Read(globalKey[:])

	aesKey, hmacKey := DeriveKeys(globalKey)
	if aesKey == hmacKey {
		t.Fatal("AES key and HMAC key should be different")
	}
	if aesKey == globalKey {
		t.Fatal("AES key should not equal global key")
	}

	// Deterministic: same input → same output
	aesKey2, hmacKey2 := DeriveKeys(globalKey)
	if aesKey != aesKey2 || hmacKey != hmacKey2 {
		t.Fatal("DeriveKeys not deterministic")
	}
}

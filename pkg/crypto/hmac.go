package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
)

// HMACHashLen is the truncated HMAC output length (16 bytes, CS compatible).
const HMACHashLen = 16

// HMACSHA256 computes HMAC-SHA256 and returns the first 16 bytes.
// This matches Cobalt Strike's HMAC behavior.
func HMACSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)[:HMACHashLen]
}

// HMACSHA256Full computes HMAC-SHA256 and returns the full 32 bytes.
func HMACSHA256Full(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

// HMACVerify verifies an HMAC-SHA256 (16-byte truncated).
func HMACVerify(key, data, expectedMAC []byte) bool {
	actualMAC := HMACSHA256(key, data)
	return hmac.Equal(actualMAC, expectedMAC)
}

// DeriveKeys derives AES key and HMAC key from a 16-byte random global key.
// This matches Cobalt Strike's key derivation:
//
//	sha256(globalKey) → first 16 bytes = HMAC key, last 16 bytes = AES key
func DeriveKeys(globalKey [16]byte) (aesKey, hmacKey [16]byte) {
	hash := sha256.Sum256(globalKey[:])
	copy(hmacKey[:], hash[:16])
	copy(aesKey[:], hash[16:])
	return
}

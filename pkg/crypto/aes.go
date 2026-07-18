package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// Static IV used by Cobalt Strike protocol (for compatibility).
// In a custom protocol, this should be random per-message.
var DefaultIV = []byte("abcdefghijklmnop")

var (
	ErrCiphertextTooShort = errors.New("crypto: ciphertext too short")
	ErrNotMultipleBlock   = errors.New("crypto: ciphertext is not a multiple of block size")
)

// PadWithA pads data to a multiple of 16 bytes using 'A' characters.
// This matches Cobalt Strike's default padding behavior.
func PadWithA(data []byte) []byte {
	padLen := 16 - (len(data) % 16)
	if padLen == 16 {
		return data
	}
	return append(data, bytes.Repeat([]byte("A"), padLen)...)
}

// PKCS7Pad pads data using PKCS7 padding.
func PKCS7Pad(data []byte, blockSize int) []byte {
	padLen := blockSize - (len(data) % blockSize)
	pad := bytes.Repeat([]byte{byte(padLen)}, padLen)
	return append(data, pad...)
}

// PKCS7Unpad removes PKCS7 padding.
func PKCS7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, ErrNotMultipleBlock
	}
	padLen := int(data[len(data)-1])
	if padLen == 0 || padLen > blockSize {
		return nil, errors.New("crypto: invalid PKCS7 padding")
	}
	return data[:len(data)-padLen], nil
}

// AESCBCEncrypt encrypts data using AES-CBC with the given key and IV.
// Data is padded with 'A' to align to block size (CS compatible).
// Returns ciphertext with a leading block of random data (CS behavior).
func AESCBCEncrypt(key, iv, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	data = PadWithA(data)
	// CS prepends one block of random data before the actual ciphertext
	ciphertext := make([]byte, aes.BlockSize+len(data))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], data)
	return ciphertext, nil
}

// AESCBCDecrypt decrypts data using AES-CBC with the given key and IV.
// Input should include the leading random block (CS compatible).
func AESCBCDecrypt(key, iv, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < aes.BlockSize {
		return nil, ErrCiphertextTooShort
	}
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, ErrNotMultipleBlock
	}
	// Skip the leading random block
	plaintext := make([]byte, len(ciphertext)-aes.BlockSize)
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plaintext, ciphertext[aes.BlockSize:])
	return plaintext, nil
}

// AESCBCEncryptRaw encrypts data without the leading random block.
// Use for custom protocol where the random block is not needed.
func AESCBCEncryptRaw(key, iv, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	data = PKCS7Pad(data, aes.BlockSize)
	ciphertext := make([]byte, len(data))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, data)
	return ciphertext, nil
}

// AESCBCDecryptRaw decrypts data without the leading random block.
func AESCBCDecryptRaw(key, iv, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < aes.BlockSize {
		return nil, ErrCiphertextTooShort
	}
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, ErrNotMultipleBlock
	}
	plaintext := make([]byte, len(ciphertext))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plaintext, ciphertext)
	return PKCS7Unpad(plaintext, aes.BlockSize)
}

package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"

	youmucrypto "youmu/pkg/crypto"
)

// Frame is the wire format for youmu <-> server communication.
//
// Binary layout (all integers are big-endian):
//
//	[4B send_len] [AES_CBC([4B counter][4B data_len+4][4B reply_type][data])] [16B HMAC]
//
// send_len = len(encrypted) + HMACHashLen
// data_len+4 = len(data) + 4 (includes reply_type size)
// The AES-CBC uses a leading random block (CS compatible).
type FrameCodec struct {
	AESKey  [16]byte
	HMACKey [16]byte
	Counter uint32
}

// NewFrameCodec creates a new frame codec with the given keys.
func NewFrameCodec(aesKey, hmacKey [16]byte) *FrameCodec {
	return &FrameCodec{
		AESKey:  aesKey,
		HMACKey: hmacKey,
	}
}

// Encode creates an encrypted frame from a reply type and data.
// Returns the complete wire format ready to send.
func (fc *FrameCodec) Encode(replyType uint32, data []byte) ([]byte, error) {
	fc.Counter++

	// Build plaintext payload: [counter][data_len+4][reply_type][data]
	buf := new(bytes.Buffer)

	// Counter (4 bytes, big-endian)
	counterBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(counterBytes, fc.Counter)
	buf.Write(counterBytes)

	// Data length + 4 (4 bytes, big-endian)
	dataLen := uint32(len(data) + 4)
	dataLenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(dataLenBytes, dataLen)
	buf.Write(dataLenBytes)

	// Reply type (4 bytes, big-endian)
	replyBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(replyBytes, replyType)
	buf.Write(replyBytes)

	// Data
	buf.Write(data)

	// Encrypt with AES-CBC (CS compatible: leading random block)
	encrypted, err := youmucrypto.AESCBCEncrypt(fc.AESKey[:], youmucrypto.DefaultIV, buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("frame encrypt: %w", err)
	}

	// Remove the leading random block (CS behavior: first 16 bytes are the IV/random)
	encrypted = encrypted[16:]

	// Build final wire format: [send_len][encrypted][hmac]
	hmacHash := youmucrypto.HMACSHA256(fc.HMACKey[:], encrypted)
	sendLen := uint32(len(encrypted) + youmucrypto.HMACHashLen)

	result := new(bytes.Buffer)
	sendLenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(sendLenBytes, sendLen)
	result.Write(sendLenBytes)
	result.Write(encrypted)
	result.Write(hmacHash)

	return result.Bytes(), nil
}

// Decode decrypts a frame from the wire format.
// Returns the reply type and data.
func (fc *FrameCodec) Decode(wire []byte) (uint32, []byte, error) {
	if len(wire) < 4 {
		return 0, nil, fmt.Errorf("frame too short: %d bytes", len(wire))
	}

	// Read send length
	sendLen := binary.BigEndian.Uint32(wire[:4])
	expectedLen := uint32(len(wire) - 4)
	if sendLen != expectedLen {
		return 0, nil, fmt.Errorf("frame length mismatch: header says %d, got %d", sendLen, expectedLen)
	}

	// Split encrypted data and HMAC
	encrypted := wire[4 : len(wire)-youmucrypto.HMACHashLen]
	receivedHMAC := wire[len(wire)-youmucrypto.HMACHashLen:]

	// Verify HMAC
	if !youmucrypto.HMACVerify(fc.HMACKey[:], encrypted, receivedHMAC) {
		return 0, nil, fmt.Errorf("frame HMAC verification failed")
	}

	// Decrypt (add back the leading random block for CS-compatible decryption)
	padded := make([]byte, 16+len(encrypted))
	copy(padded[16:], encrypted)
	decrypted, err := youmucrypto.AESCBCDecrypt(fc.AESKey[:], youmucrypto.DefaultIV, padded)
	if err != nil {
		return 0, nil, fmt.Errorf("frame decrypt: %w", err)
	}

	// Parse payload: [counter][data_len+4][reply_type][data]
	if len(decrypted) < 12 {
		return 0, nil, fmt.Errorf("decrypted payload too short: %d bytes", len(decrypted))
	}

	// Skip counter (4 bytes)
	// Read data_len (4 bytes)
	dataLen := binary.BigEndian.Uint32(decrypted[4:8])

	// Read reply_type (4 bytes)
	replyType := binary.BigEndian.Uint32(decrypted[8:12])

	// Read data (dataLen - 4 bytes, since dataLen includes reply_type)
	dataEnd := 8 + dataLen
	if dataEnd > uint32(len(decrypted)) {
		return 0, nil, fmt.Errorf("data length exceeds buffer: %d > %d", dataEnd, len(decrypted))
	}
	data := decrypted[12:dataEnd]

	return replyType, data, nil
}

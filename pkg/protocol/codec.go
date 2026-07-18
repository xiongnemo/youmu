package protocol

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"

	"youmu/shared"
)

var (
	ErrInvalidNetBIOS  = errors.New("protocol: invalid NetBIOS encoded data")
	ErrInvalidMask     = errors.New("protocol: invalid mask encoded data")
	ErrUnknownEncoder  = errors.New("protocol: unknown encoder type")
)

// Codec provides encoding/decoding for C2 data transformations.
// Supports Base64, Base64URL, NetBIOS, NetBIOSU, Mask, and Hex.
type Codec struct{}

// EncodeBase64 encodes data using standard Base64.
func (c *Codec) EncodeBase64(data []byte) []byte {
	encoded := base64.StdEncoding.EncodeToString(data)
	return []byte(encoded)
}

// DecodeBase64 decodes standard Base64 data.
func (c *Codec) DecodeBase64(data []byte) ([]byte, error) {
	return base64.StdEncoding.DecodeString(string(data))
}

// EncodeBase64URL encodes data using URL-safe Base64 (no padding).
func (c *Codec) EncodeBase64URL(data []byte) []byte {
	encoded := base64.RawURLEncoding.EncodeToString(data)
	return []byte(encoded)
}

// DecodeBase64URL decodes URL-safe Base64 data.
func (c *Codec) DecodeBase64URL(data []byte) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(string(data))
}

// EncodeNetBIOS encodes data using NetBIOS encoding.
// Each byte is split into two nibbles, each offset by 'A' (0x41).
func (c *Codec) EncodeNetBIOS(data []byte) []byte {
	result := make([]byte, len(data)*2)
	for i, b := range data {
		result[i*2] = 'A' + (b >> 4)
		result[i*2+1] = 'A' + (b & 0x0F)
	}
	return result
}

// DecodeNetBIOS decodes NetBIOS-encoded data.
func (c *Codec) DecodeNetBIOS(data []byte) ([]byte, error) {
	if len(data)%2 != 0 {
		return nil, ErrInvalidNetBIOS
	}
	result := make([]byte, len(data)/2)
	for i := 0; i < len(data); i += 2 {
		result[i/2] = ((data[i] - 'A') << 4) | (data[i+1] - 'A')
	}
	return result, nil
}

// EncodeNetBIOSU encodes data using NetBIOS uppercase encoding.
// Same as NetBIOS but using uppercase character set.
func (c *Codec) EncodeNetBIOSU(data []byte) []byte {
	result := make([]byte, len(data)*2)
	for i, b := range data {
		result[i*2] = 'A' + (b >> 4)
		result[i*2+1] = 'A' + (b & 0x0F)
	}
	return []byte(strings.ToUpper(string(result)))
}

// DecodeNetBIOSU decodes NetBIOS uppercase encoded data.
func (c *Codec) DecodeNetBIOSU(data []byte) ([]byte, error) {
	return c.DecodeNetBIOS(data)
}

// EncodeMask encodes data using XOR mask encoding.
// Generates a random 4-byte mask, XORs the data, and prepends the mask.
func (c *Codec) EncodeMask(data []byte) []byte {
	mask := make([]byte, 4)
	// Use a simple rotating mask for deterministic behavior
	for i := range mask {
		mask[i] = byte(i*37 + 0x55)
	}
	result := make([]byte, 4+len(data))
	copy(result, mask)
	for i, b := range data {
		result[4+i] = b ^ mask[i%4]
	}
	return result
}

// EncodeMaskWithKey encodes data using XOR mask with a specific 4-byte key.
func (c *Codec) EncodeMaskWithKey(data []byte, maskKey [4]byte) []byte {
	result := make([]byte, 4+len(data))
	copy(result, maskKey[:])
	for i, b := range data {
		result[4+i] = b ^ maskKey[i%4]
	}
	return result
}

// DecodeMask decodes XOR mask encoded data.
func (c *Codec) DecodeMask(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, ErrInvalidMask
	}
	mask := data[:4]
	result := make([]byte, len(data)-4)
	for i, b := range data[4:] {
		result[i] = b ^ mask[i%4]
	}
	return result, nil
}

// EncodeHex encodes data as hexadecimal string.
func (c *Codec) EncodeHex(data []byte) []byte {
	result := make([]byte, hex.EncodedLen(len(data)))
	hex.Encode(result, data)
	return result
}

// DecodeHex decodes hexadecimal encoded data.
func (c *Codec) DecodeHex(data []byte) ([]byte, error) {
	result := make([]byte, hex.DecodedLen(len(data)))
	n, err := hex.Decode(result, data)
	if err != nil {
		return nil, err
	}
	return result[:n], nil
}

// EncodeWith encodes data using the specified encoder type.
func (c *Codec) EncodeWith(encoderType uint32, data []byte) ([]byte, error) {
	switch encoderType {
	case shared.ENCODER_BASE64:
		return c.EncodeBase64(data), nil
	case shared.ENCODER_BASE64URL:
		return c.EncodeBase64URL(data), nil
	case shared.ENCODER_NETBIOS:
		return c.EncodeNetBIOS(data), nil
	case shared.ENCODER_NETBIOSU:
		return c.EncodeNetBIOSU(data), nil
	case shared.ENCODER_MASK:
		return c.EncodeMask(data), nil
	case shared.ENCODER_HEX:
		return c.EncodeHex(data), nil
	default:
		return nil, ErrUnknownEncoder
	}
}

// DecodeWith decodes data using the specified encoder type.
func (c *Codec) DecodeWith(encoderType uint32, data []byte) ([]byte, error) {
	switch encoderType {
	case shared.ENCODER_BASE64:
		return c.DecodeBase64(data)
	case shared.ENCODER_BASE64URL:
		return c.DecodeBase64URL(data)
	case shared.ENCODER_NETBIOS:
		return c.DecodeNetBIOS(data)
	case shared.ENCODER_NETBIOSU:
		return c.DecodeNetBIOSU(data)
	case shared.ENCODER_MASK:
		return c.DecodeMask(data)
	case shared.ENCODER_HEX:
		return c.DecodeHex(data)
	default:
		return nil, ErrUnknownEncoder
	}
}

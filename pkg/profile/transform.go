package profile

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
)

var (
	ErrInvalidEncoding = errors.New("profile: invalid encoding")
)

// Transform applies the profile's HTTP transformations to a request.
type Transform struct {
	profile *Profile
	codec   *Codec
}

// NewTransform creates a new HTTP transform engine.
func NewTransform(p *Profile) *Transform {
	return &Transform{
		profile: p,
		codec:   &Codec{},
	}
}

// TransformGetRequest applies http-get profile transformations to a request.
func (t *Transform) TransformGetRequest(req *http.Request, metadata []byte) {
	block := t.profile.HttpGet

	for _, h := range block.Client.Headers {
		req.Header.Set(h.Name, h.Value)
	}

	encoded := t.codec.Encode(block.Client.Metadata.Encoding, metadata)
	encoded = t.codec.PrependAppend(encoded, block.Client.Metadata.Prepend, block.Client.Metadata.Append)

	switch block.Client.Metadata.Location {
	case "cookie":
		req.AddCookie(&http.Cookie{
			Name:  block.Client.Metadata.Name,
			Value: string(encoded),
		})
	case "header":
		req.Header.Set(block.Client.Metadata.Name, string(encoded))
	case "parameter":
		q := req.URL.Query()
		q.Set(block.Client.Metadata.Name, string(encoded))
		req.URL.RawQuery = q.Encode()
	case "uri-append":
		req.URL.Path += string(encoded)
	}
}

// TransformPostRequest applies http-post profile transformations to a request.
func (t *Transform) TransformPostRequest(req *http.Request, output []byte) {
	block := t.profile.HttpPost

	for _, h := range block.Client.Headers {
		req.Header.Set(h.Name, h.Value)
	}

	encoded := t.codec.Encode(block.Client.Output.Encoding, output)
	encoded = t.codec.PrependAppend(encoded, block.Client.Output.Prepend, block.Client.Output.Append)

	switch block.Client.Output.Location {
	case "body", "print":
		req.Body = io.NopCloser(bytes.NewReader(encoded))
		req.ContentLength = int64(len(encoded))
	case "parameter":
		q := req.URL.Query()
		q.Set(block.Client.Output.Name, string(encoded))
		req.URL.RawQuery = q.Encode()
	}
}

// TransformGetResponse applies http-get profile transformations to a response.
func (t *Transform) TransformGetResponse(body []byte) ([]byte, error) {
	block := t.profile.HttpGet
	body = t.codec.TrimPrependAppend(body, block.Server.Output.Prepend, block.Server.Output.Append)
	return t.codec.Decode(block.Server.Output.Encoding, body)
}

// TransformPostResponse applies http-post profile transformations to a response.
func (t *Transform) TransformPostResponse(body []byte) ([]byte, error) {
	block := t.profile.HttpPost
	body = t.codec.TrimPrependAppend(body, block.Server.Output.Prepend, block.Server.Output.Append)
	return t.codec.Decode(block.Server.Output.Encoding, body)
}

// GetURIs returns the URIs for GET requests.
func (t *Transform) GetURIs() []string {
	return t.profile.HttpGet.Client.URIs
}

// GetPostURIs returns the URIs for POST requests.
func (t *Transform) GetPostURIs() []string {
	return t.profile.HttpPost.Client.URIs
}

// Codec handles encoding/decoding for the profile.
type Codec struct{}

// Encode encodes data using the specified encoding.
func (c *Codec) Encode(encoding string, data []byte) []byte {
	switch encoding {
	case "base64":
		buf := make([]byte, base64.StdEncoding.EncodedLen(len(data)))
		base64.StdEncoding.Encode(buf, data)
		return buf
	case "base64url":
		buf := make([]byte, base64.RawURLEncoding.EncodedLen(len(data)))
		base64.RawURLEncoding.Encode(buf, data)
		return buf
	case "netbios":
		return encodeNetBIOS(data)
	case "netbiosu":
		return encodeNetBIOSU(data)
	case "mask":
		return encodeMask(data)
	case "print", "":
		return data
	default:
		return data
	}
}

// Decode decodes data using the specified encoding.
func (c *Codec) Decode(encoding string, data []byte) ([]byte, error) {
	switch encoding {
	case "base64":
		return base64.StdEncoding.DecodeString(string(data))
	case "base64url":
		return base64.RawURLEncoding.DecodeString(string(data))
	case "netbios":
		return decodeNetBIOS(data)
	case "netbiosu":
		return decodeNetBIOSU(data)
	case "mask":
		return decodeMask(data)
	case "print", "":
		return data, nil
	default:
		return data, nil
	}
}

// PrependAppend adds prepend/append strings to data.
func (c *Codec) PrependAppend(data []byte, prepend, appendStr string) []byte {
	result := make([]byte, 0, len(prepend)+len(data)+len(appendStr))
	if prepend != "" {
		result = append(result, []byte(prepend)...)
	}
	result = append(result, data...)
	if appendStr != "" {
		result = append(result, []byte(appendStr)...)
	}
	return result
}

// TrimPrependAppend removes prepend/append strings from data.
func (c *Codec) TrimPrependAppend(data []byte, prepend, appendStr string) []byte {
	if prepend != "" && bytes.HasPrefix(data, []byte(prepend)) {
		data = data[len(prepend):]
	}
	if appendStr != "" && bytes.HasSuffix(data, []byte(appendStr)) {
		data = data[:len(data)-len(appendStr)]
	}
	return data
}

func encodeNetBIOS(data []byte) []byte {
	result := make([]byte, len(data)*2)
	for i, b := range data {
		result[i*2] = 'A' + (b >> 4)
		result[i*2+1] = 'A' + (b & 0x0F)
	}
	return result
}

func encodeNetBIOSU(data []byte) []byte {
	result := encodeNetBIOS(data)
	for i, b := range result {
		if b >= 'a' && b <= 'z' {
			result[i] = b - 32
		}
	}
	return result
}

func encodeMask(data []byte) []byte {
	mask := []byte{0xAA, 0xBB, 0xCC, 0xDD}
	result := make([]byte, 4+len(data))
	copy(result, mask)
	for i, b := range data {
		result[4+i] = b ^ mask[i%4]
	}
	return result
}

func decodeNetBIOS(data []byte) ([]byte, error) {
	if len(data)%2 != 0 {
		return nil, ErrInvalidEncoding
	}
	result := make([]byte, len(data)/2)
	for i := 0; i < len(data); i += 2 {
		result[i/2] = ((data[i] - 'A') << 4) | (data[i+1] - 'A')
	}
	return result, nil
}

func decodeNetBIOSU(data []byte) ([]byte, error) {
	return decodeNetBIOS(data)
}

func decodeMask(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, ErrInvalidEncoding
	}
	mask := data[:4]
	result := make([]byte, len(data)-4)
	for i, b := range data[4:] {
		result[i] = b ^ mask[i%4]
	}
	return result, nil
}

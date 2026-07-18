package youmu

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"time"
)

var (
	ErrInvalidPEM      = errors.New("invalid PEM block")
	ErrNotRSAPublicKey = errors.New("not an RSA public key")
)

// BuildConfig holds compile-time configuration injected via -ldflags.
// Example:
//
//	go build -ldflags "-X youmu/pkg/youmu.BuildServerURL=https://c2.example.com:443
//	  -X youmu/pkg/youmu.BuildRSAPublicKey=MIIBIjANBg..."
type BuildConfig struct {
	ServerURL    string // C2 server URL
	RSAPublicKey string // RSA public key (PEM, base64)
	SleepMs      string // Initial sleep time in ms
	Jitter       string // Initial jitter percentage
	KillDate     string // Kill date (RFC3339)
	UserAgent    string // HTTP User-Agent
	GetURI       string // GET request URI path
	SubmitURI    string // POST request URI path
}

// Package-level strings are valid targets for `go build -ldflags -X`.
var (
	BuildServerURL    = "http://127.0.0.1:8443"
	BuildRSAPublicKey = ""
	BuildSleepMs      = "60000"
	BuildJitter       = "30"
	BuildKillDate     = ""
	BuildUserAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
	BuildGetURI       = "/load"
	BuildSubmitURI    = "/submit.php"
)

// Default build config values derived from ldflags-compatible string variables.
var BuildCfg = BuildConfig{
	ServerURL:    BuildServerURL,
	RSAPublicKey: BuildRSAPublicKey,
	SleepMs:      BuildSleepMs,
	Jitter:       BuildJitter,
	KillDate:     BuildKillDate,
	UserAgent:    BuildUserAgent,
	GetURI:       BuildGetURI,
	SubmitURI:    BuildSubmitURI,
}

// ParseRSAPublicKey decodes the PEM-encoded RSA public key from build config.
func (c *BuildConfig) ParseRSAPublicKey() (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(c.RSAPublicKey))
	if block == nil {
		return nil, ErrInvalidPEM
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, ErrNotRSAPublicKey
	}
	return rsaPub, nil
}

// ParseKillDate parses the kill date string. Returns zero time if not set.
func (c *BuildConfig) ParseKillDate() time.Time {
	if c.KillDate == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, c.KillDate)
	if err != nil {
		return time.Time{}
	}
	return t
}

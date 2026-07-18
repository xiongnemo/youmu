package youmu

import (
	"fmt"
	"math/rand"
	"net/http"
	"path/filepath"
	"time"
)

// EvasionConfig holds evasion-related configuration.
type EvasionConfig struct {
	// Procedural HTTP settings
	URIPrefixes []string // Random URI path prefixes
	URISuffixes []string // Random URI file extensions
	UserAgents  []string // Rotating User-Agent strings

	// Process settings
	SpawnTo     string // Process to spawn for fork&run
	PPIDSpoof   int    // Parent PID to spoof (0 = no spoof)
	BlockDll    bool   // Block non-Microsoft DLLs
}

// DefaultEvasionConfig returns a sensible default evasion config.
func DefaultEvasionConfig() *EvasionConfig {
	return &EvasionConfig{
		URIPrefixes: []string{
			"/api/v1", "/static", "/assets", "/content",
			"/wp-content", "/uploads", "/files", "/media",
			"/cdn", "/images", "/css", "/js",
		},
		URISuffixes: []string{
			".php", ".html", ".js", ".css", ".png",
			".jpg", ".gif", ".woff", ".woff2", ".ttf",
			".json", ".xml", ".txt", ".ico",
		},
		UserAgents: []string{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
			"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Safari/605.1.15",
			"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0",
		},
		SpawnTo:   "rundll32.exe",
		PPIDSpoof: 0,
		BlockDll:  false,
	}
}

// ProceduralURL generates a random URL path that looks like legitimate web traffic.
func (ec *EvasionConfig) ProceduralURL() string {
	prefix := ec.URIPrefixes[rand.Intn(len(ec.URIPrefixes))]
	suffix := ec.URISuffixes[rand.Intn(len(ec.URISuffixes))]

	// Generate random path segments
	segments := []string{
		randomString(4 + rand.Intn(8)),
		randomString(3 + rand.Intn(6)),
	}

	return fmt.Sprintf("%s/%s/%s%s", prefix, segments[0], segments[1], suffix)
}

// RandomUserAgent returns a random User-Agent from the configured list.
func (ec *EvasionConfig) RandomUserAgent() string {
	return ec.UserAgents[rand.Intn(len(ec.UserAgents))]
}

// ApplyHeaders applies procedural headers to an HTTP request.
func (ec *EvasionConfig) ApplyHeaders(req *http.Request) {
	req.Header.Set("User-Agent", ec.RandomUserAgent())
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Cache-Control", "no-cache")

	// Add random headers to vary the request fingerprint
	if rand.Intn(2) == 0 {
		req.Header.Set("X-Forwarded-For", randomIP())
	}
	if rand.Intn(2) == 0 {
		req.Header.Set("X-Request-ID", randomHex(16))
	}
}

// randomString generates a random lowercase string.
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

// randomHex generates a random hex string.
func randomHex(n int) string {
	const hex = "0123456789abcdef"
	b := make([]byte, n)
	for i := range b {
		b[i] = hex[rand.Intn(len(hex))]
	}
	return string(b)
}

// randomIP generates a random private-looking IP address.
func randomIP() string {
	return fmt.Sprintf("10.%d.%d.%d",
		rand.Intn(255),
		rand.Intn(255),
		rand.Intn(255)+1)
}

// InitEvasion initializes the random seed for evasion features.
func InitEvasion() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateSpawnTo returns the configured spawn-to process path.
func GenerateSpawnTo(spawnTo string) string {
	if spawnTo == "" {
		return filepath.Join("C:\\Windows\\System32", "rundll32.exe")
	}
	return spawnTo
}

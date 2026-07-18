package youmu

import (
	"fmt"
	"net"
	"slices"
	"strings"
	"time"
)

// DNSChannel is partial DNS availability-check helper scaffolding.
// The default server does not mount or run a DNS task transport.
//
// Current scope:
//  1. Query one configured A record name.
//  2. Interpret a convention-based response as task availability.
//  3. Leave task transport and server-side DNS handling to future work.
type DNSChannel struct {
	Domain    string // C2 domain (e.g., "c2.example.com")
	Resolver  string // DNS resolver (empty = system default)
	CheckSub  string // Subdomain prefix for check-in (default: "www")
	Available bool   // Whether tasks are available
}

// NewDNSChannel creates a new partial DNS helper.
func NewDNSChannel(domain string) *DNSChannel {
	return &DNSChannel{
		Domain:   domain,
		CheckSub: "www",
	}
}

// CheckIn queries the DNS server to check if tasks are available.
// Returns true if the server indicates tasks are pending.
func (d *DNSChannel) CheckIn() (bool, error) {
	// Build the check-in domain
	checkDomain := fmt.Sprintf("%s.%s", d.CheckSub, d.Domain)

	// Resolve the A record
	ips, err := net.LookupHost(checkDomain)
	if err != nil {
		// DNS failure - server might be down
		return false, fmt.Errorf("DNS lookup failed: %w", err)
	}

	if len(ips) == 0 {
		return false, nil
	}

	// Convention: 1.2.3.4 = tasks available, other = no tasks.
	if slices.Contains(ips, "1.2.3.4") {
		d.Available = true
		return true, nil
	}

	d.Available = false
	return false, nil
}

// RunCheckLoop periodically checks DNS for task availability.
// Calls the callback when tasks become available.
func (d *DNSChannel) RunCheckLoop(interval time.Duration, callback func()) {
	for {
		available, err := d.CheckIn()
		if err == nil && available {
			callback()
		}
		time.Sleep(interval)
	}
}

// EncodeDataToSubdomain encodes data into DNS-safe subdomain labels.
// Each label is max 63 chars, total domain max 253 chars.
func EncodeDataToSubdomain(data []byte) string {
	// Base32 encode (DNS-safe characters)
	const alphabet = "abcdefghijklmnopqrstuvwxyz012345"
	var sb strings.Builder
	for i := 0; i < len(data); i += 5 {
		end := min(i+5, len(data))
		chunk := data[i:end]
		for _, b := range chunk {
			sb.WriteByte(alphabet[b>>3])
			sb.WriteByte(alphabet[b&0x07])
		}
		sb.WriteByte('.')
	}
	return sb.String()
}

// DecodeSubdomainToData decodes data from DNS subdomain labels.
func DecodeSubdomainToData(subdomain string) ([]byte, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyz012345"
	labels := strings.Split(subdomain, ".")
	var result []byte

	for _, label := range labels {
		for i := 0; i+1 < len(label); i += 2 {
			high := strings.IndexByte(alphabet, label[i])
			low := strings.IndexByte(alphabet, label[i+1])
			if high < 0 || low < 0 {
				return nil, fmt.Errorf("invalid character in subdomain")
			}
			result = append(result, byte(high<<3|low))
		}
	}
	return result, nil
}

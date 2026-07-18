package profile

import (
	"fmt"
	"strings"
)

// Profile represents a parsed Malleable C2 profile.
type Profile struct {
	// HTTP GET block (beacon -> server check-in)
	HttpGet HttpBlock
	// HTTP POST block (beacon -> server result submission)
	HttpPost HttpBlock
	// HTTP Stager block (stager download)
	HttpStager HttpBlock
	// Global settings
	Settings ProfileSettings
}

// HttpBlock defines HTTP request/response transformations.
type HttpBlock struct {
	// Client-side (request) transformations
	Client ClientBlock
	// Server-side (response) transformations
	Server ServerBlock
}

// ClientBlock defines how the beacon constructs HTTP requests.
type ClientBlock struct {
	// Headers to add (name: value)
	Headers []Header
	// Where to put metadata in the request
	Metadata MetadataPlacement
	// Where to put output data in the request
	Output OutputPlacement
	// URI paths
	URIs []string
}

// ServerBlock defines how the server constructs HTTP responses.
type ServerBlock struct {
	// Headers to add
	Headers []Header
	// How to encode the response body
	Output OutputTransform
}

// Header is a key-value HTTP header.
type Header struct {
	Name  string
	Value string
}

// MetadataPlacement describes where beacon metadata is placed in the request.
type MetadataPlacement struct {
	// Where: "header", "parameter", "cookie", "uri-append", "print"
	Location string
	// Which header/parameter name
	Name string
	// Encoding: "base64", "base64url", "netbios", "netbiosu", "mask"
	Encoding string
	// Prepend/append strings
	Prepend string
	Append  string
}

// OutputPlacement describes where task output is placed in the POST request.
type OutputPlacement struct {
	Location string
	Name     string
	Encoding string
	Prepend  string
	Append   string
}

// OutputTransform describes how to transform the response body.
type OutputTransform struct {
	// Encoding: "base64", "base64url", "netbios", "netbiosu", "mask", "print"
	Encoding string
	// Prepend/append strings
	Prepend string
	Append  string
}

// ProfileSettings holds global profile settings.
type ProfileSettings struct {
	// Sleep time in milliseconds
	SleepTime int
	// Jitter percentage
	Jitter int
	// User-Agent string
	UserAgent string
	// Submit URI
	SubmitURI string
	// Spawn-to processes
	SpawnToX86 string
	SpawnToX64 string
	// Pipe name for SMB beacon
	PipeName string
}

// Parse parses a Malleable C2 profile from a string.
// This is a simplified parser that handles the most common directives.
func Parse(data string) (*Profile, error) {
	p := &Profile{
		Settings: ProfileSettings{
			SleepTime: 60000,
			Jitter:    30,
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			SubmitURI: "/submit.php",
			SpawnToX86: "%windir%\\syswow64\\rundll32.exe",
			SpawnToX64: "%windir%\\system32\\rundll32.exe",
		},
	}

	lines := strings.Split(data, "\n")
	blockPath := []string{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}

		// Block open
		if strings.HasSuffix(line, "{") {
			blockName := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			blockPath = append(blockPath, blockName)
			continue
		}

		// Block close
		if line == "}" {
			if len(blockPath) > 0 {
				blockPath = blockPath[:len(blockPath)-1]
			}
			continue
		}

		// Parse directive
		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), "\";")

		path := strings.Join(blockPath, ".")
		p.applyDirective(path, key, value)
	}

	return p, nil
}

// applyDirective applies a parsed directive to the profile.
func (p *Profile) applyDirective(path, key, value string) {
	switch {
	// Global settings
	case path == "" && key == "set":
		p.applySetting(key, value)
	case strings.HasPrefix(path, "http-get"):
		p.applyHttpGet(path, key, value)
	case strings.HasPrefix(path, "http-post"):
		p.applyHttpPost(path, key, value)
	}
}

// applySetting applies a global setting.
func (p *Profile) applySetting(key, value string) {
	// Settings are typically in the form "set setting_name "value";"
	// We handle them in the caller
}

// applyHttpGet applies a directive to the http-get block.
func (p *Profile) applyHttpGet(path, key, value string) {
	switch {
	case path == "http-get.client" && key == "uri":
		p.HttpGet.Client.URIs = append(p.HttpGet.Client.URIs, value)
	case strings.HasPrefix(path, "http-get.client.metadata"):
		p.applyMetadata(&p.HttpGet.Client.Metadata, key, value)
	case strings.HasPrefix(path, "http-get.client.header"):
		p.HttpGet.Client.Headers = append(p.HttpGet.Client.Headers, Header{Name: key, Value: value})
	case path == "http-get.server" && key == "output":
		p.HttpGet.Server.Output.Encoding = value
	}
}

// applyHttpPost applies a directive to the http-post block.
func (p *Profile) applyHttpPost(path, key, value string) {
	switch {
	case strings.HasPrefix(path, "http-post.client.output"):
		p.applyOutput(&p.HttpPost.Client.Output, key, value)
	case strings.HasPrefix(path, "http-post.client.id"):
		// ID placement
	case strings.HasPrefix(path, "http-post.client.header"):
		p.HttpPost.Client.Headers = append(p.HttpPost.Client.Headers, Header{Name: key, Value: value})
	case path == "http-post.server" && key == "output":
		p.HttpPost.Server.Output.Encoding = value
	}
}

// applyMetadata applies a metadata placement directive.
func (p *Profile) applyMetadata(m *MetadataPlacement, key, value string) {
	switch key {
	case "header":
		m.Location = "header"
		m.Name = value
	case "parameter":
		m.Location = "parameter"
		m.Name = value
	case "cookie":
		m.Location = "cookie"
		m.Name = value
	case "uri-append":
		m.Location = "uri-append"
	case "print":
		m.Location = "print"
	case "base64":
		m.Encoding = "base64"
	case "base64url":
		m.Encoding = "base64url"
	case "netbios":
		m.Encoding = "netbios"
	case "netbiosu":
		m.Encoding = "netbiosu"
	case "mask":
		m.Encoding = "mask"
	case "prepend":
		m.Prepend = value
	case "append":
		m.Append = value
	}
}

// applyOutput applies an output placement directive.
func (p *Profile) applyOutput(o *OutputPlacement, key, value string) {
	switch key {
	case "header":
		o.Location = "header"
		o.Name = value
	case "parameter":
		o.Location = "parameter"
		o.Name = value
	case "print":
		o.Location = "print"
	case "base64":
		o.Encoding = "base64"
	case "base64url":
		o.Encoding = "base64url"
	case "netbios":
		o.Encoding = "netbios"
	case "netbiosu":
		o.Encoding = "netbiosu"
	case "mask":
		o.Encoding = "mask"
	case "prepend":
		o.Prepend = value
	case "append":
		o.Append = value
	}
}

// DefaultProfile returns a sensible default profile.
func DefaultProfile() *Profile {
	return &Profile{
		HttpGet: HttpBlock{
			Client: ClientBlock{
				Headers: []Header{
					{Name: "User-Agent", Value: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"},
					{Name: "Accept", Value: "*/*"},
					{Name: "Connection", Value: "Keep-Alive"},
					{Name: "Cache-Control", Value: "no-cache"},
				},
				Metadata: MetadataPlacement{
					Location: "cookie",
					Name:     "session",
					Encoding: "base64",
				},
				URIs: []string{"/load"},
			},
			Server: ServerBlock{
				Headers: []Header{
					{Name: "Content-Type", Value: "application/octet-stream"},
				},
				Output: OutputTransform{
					Encoding: "print",
				},
			},
		},
		HttpPost: HttpBlock{
			Client: ClientBlock{
				Headers: []Header{
					{Name: "Content-Type", Value: "application/octet-stream"},
				},
				Output: OutputPlacement{
					Location: "print",
					Encoding: "print",
				},
				URIs: []string{"/submit.php"},
			},
			Server: ServerBlock{
				Output: OutputTransform{
					Encoding: "print",
				},
			},
		},
		Settings: ProfileSettings{
			SleepTime:  60000,
			Jitter:     30,
			UserAgent:  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			SubmitURI:  "/submit.php",
			SpawnToX86: "%windir%\\syswow64\\rundll32.exe",
			SpawnToX64: "%windir%\\system32\\rundll32.exe",
			PipeName:   "\\msagent_%x",
		},
	}
}

// Validate checks if a profile is valid.
func (p *Profile) Validate() error {
	if len(p.HttpGet.Client.URIs) == 0 {
		return fmt.Errorf("http-get.client: at least one URI required")
	}
	if len(p.HttpPost.Client.URIs) == 0 {
		return fmt.Errorf("http-post.client: at least one URI required")
	}
	return nil
}

package profile

import (
	"net/http"
	"net/url"
	"testing"
)

func TestParseDefaultProfile(t *testing.T) {
	p := DefaultProfile()

	if len(p.HttpGet.Client.URIs) == 0 {
		t.Fatal("expected at least one GET URI")
	}
	if len(p.HttpPost.Client.URIs) == 0 {
		t.Fatal("expected at least one POST URI")
	}
	if p.Settings.UserAgent == "" {
		t.Fatal("expected non-empty User-Agent")
	}
}

func TestValidateProfile(t *testing.T) {
	p := DefaultProfile()
	if err := p.Validate(); err != nil {
		t.Fatalf("default profile should be valid: %v", err)
	}

	// Invalid profile: no URIs
	invalid := &Profile{}
	if err := invalid.Validate(); err == nil {
		t.Fatal("expected validation error for empty profile")
	}
}

func TestCodecEncodeDecode(t *testing.T) {
	c := &Codec{}
	testData := []byte("hello youmu profile test")

	tests := []struct {
		name    string
		encoder string
	}{
		{"base64", "base64"},
		{"base64url", "base64url"},
		{"netbios", "netbios"},
		{"netbiosu", "netbiosu"},
		{"mask", "mask"},
		{"print", "print"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := c.Encode(tt.encoder, testData)
			if len(encoded) == 0 {
				t.Fatal("empty encoded output")
			}

			decoded, err := c.Decode(tt.encoder, encoded)
			if err != nil {
				t.Fatalf("Decode(%s): %v", tt.encoder, err)
			}

			if string(decoded) != string(testData) {
				t.Fatalf("%s round-trip failed: %q != %q", tt.name, testData, decoded)
			}
		})
	}
}

func TestCodecPrependAppend(t *testing.T) {
	c := &Codec{}

	data := []byte("data")
	result := c.PrependAppend(data, "PRE", "POST")
	if string(result) != "PREdataPOST" {
		t.Fatalf("expected 'PREdataPOST', got %q", result)
	}

	trimmed := c.TrimPrependAppend(result, "PRE", "POST")
	if string(trimmed) != "data" {
		t.Fatalf("expected 'data', got %q", trimmed)
	}
}

func TestTransformGetRequest(t *testing.T) {
	p := DefaultProfile()
	tr := NewTransform(p)

	// Create a mock request
	req := &http.Request{
		Header: make(http.Header),
		URL:    &url.URL{Path: "/load"},
	}

	tr.TransformGetRequest(req, []byte("test metadata"))

	// Check that cookie was set
	cookies := req.Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == "session" {
			found = true
			if c.Value == "" {
				t.Fatal("expected non-empty cookie value")
			}
		}
	}
	if !found {
		t.Fatal("expected 'session' cookie")
	}
}

func TestTransformGetResponse(t *testing.T) {
	p := DefaultProfile()
	tr := NewTransform(p)

	// Default profile uses "print" encoding (no transformation)
	testData := []byte("response data")
	result, err := tr.TransformGetResponse(testData)
	if err != nil {
		t.Fatalf("TransformGetResponse: %v", err)
	}
	if string(result) != string(testData) {
		t.Fatalf("expected %q, got %q", testData, result)
	}
}

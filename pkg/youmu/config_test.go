package youmu

import (
	"os"
	"testing"
)

func TestBuildCfgDefaultServerURLMatchesDefaultPlainHTTPServer(t *testing.T) {
	// Given: the server default starts without TLS unless cert/key files are set.
	if os.Getenv("YOUMU_TEST_EXPECT_SERVER_URL") != "" {
		t.Skip("ldflags override test controls BuildCfg.ServerURL")
	}
	const want = "http://127.0.0.1:8443"

	// When: the build-time youmu defaults are read.
	got := BuildCfg.ServerURL

	// Then: the local default URL matches the plain HTTP server default.
	if got != want {
		t.Fatalf("expected default server URL %q, got %q", want, got)
	}
}

func TestBuildCfgServerURLCanBeSetByLdflags(t *testing.T) {
	// Given: the test process was built with a BuildServerURL ldflags override.
	expected := os.Getenv("YOUMU_TEST_EXPECT_SERVER_URL")
	if expected == "" {
		t.Skip("set YOUMU_TEST_EXPECT_SERVER_URL and pass -ldflags -X youmu/pkg/youmu.BuildServerURL=... to exercise this test")
	}

	// When: the build-time config is read.
	got := BuildCfg.ServerURL

	// Then: the public package-level ldflags target controls BuildCfg.ServerURL.
	if got != expected {
		t.Fatalf("expected ldflags server URL %q, got %q", expected, got)
	}
}

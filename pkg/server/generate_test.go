package server

import (
	"strings"
	"testing"
)

func TestPayloadGeneratorLdflagsUseBuildTargets(t *testing.T) {
	// Given: payload generation config values that must be injected via ldflags.
	pg := NewPayloadGenerator("youmu", "build")
	cfg := GenerateConfig{
		ServerURL:    "http://c2.local:8443",
		RSAPublicKey: "public-key",
		SleepMs:      12000,
		Jitter:       17,
		UserAgent:    "test-agent",
		GetURI:       "/get",
		SubmitURI:    "/submit",
		KillDate:     "2026-07-08T09:10:11Z",
		TargetOS:     "windows",
	}

	// When: generator ldflags are constructed without running a build.
	ldflags := pg.buildLdflags(cfg)

	// Then: only package-level Build* variables are used as -X targets.
	if strings.Contains(ldflags, "BuildCfg.") {
		t.Fatalf("ldflags must not contain struct-field targets: %s", ldflags)
	}
	for _, want := range []string{
		"-X youmu/pkg/youmu.BuildServerURL=http://c2.local:8443",
		"-X youmu/pkg/youmu.BuildRSAPublicKey=public-key",
		"-X youmu/pkg/youmu.BuildSleepMs=12000",
		"-X youmu/pkg/youmu.BuildJitter=17",
		"-X youmu/pkg/youmu.BuildUserAgent=test-agent",
		"-X youmu/pkg/youmu.BuildGetURI=/get",
		"-X youmu/pkg/youmu.BuildSubmitURI=/submit",
		"-X youmu/pkg/youmu.BuildKillDate=2026-07-08T09:10:11Z",
	} {
		if !strings.Contains(ldflags, want) {
			t.Fatalf("expected ldflags to contain %q, got %s", want, ldflags)
		}
	}
}

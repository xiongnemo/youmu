package main

import (
	"testing"
	"time"

	"youmu/pkg/youmu"
)

func TestParseConfigUsesBuildCfgDefaults_whenNoFlagsProvided(t *testing.T) {
	original := youmu.BuildCfg
	t.Cleanup(func() { youmu.BuildCfg = original })
	youmu.BuildCfg = youmu.BuildConfig{
		ServerURL:    "http://build.local:8443",
		RSAPublicKey: "build-pubkey",
		SleepMs:      "12000",
		Jitter:       "17",
		KillDate:     "2026-07-08T09:10:11Z",
		UserAgent:    "build-agent",
		GetURI:       "/build-get",
		SubmitURI:    "/build-submit",
	}

	// Given: build-time defaults and no runtime flags.
	getenv := func(string) string { return "" }

	// When: config is parsed through the pure CLI seam.
	cfg, err := parseConfig([]string{}, getenv)
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}

	// Then: all runtime config values come from BuildCfg.
	if cfg.ServerURL != "http://build.local:8443" {
		t.Fatalf("expected build server URL, got %q", cfg.ServerURL)
	}
	if cfg.RSAPublicKey != "build-pubkey" {
		t.Fatalf("expected build public key, got %q", cfg.RSAPublicKey)
	}
	if cfg.SleepMs != 12000 || cfg.Jitter != 17 {
		t.Fatalf("expected build timing, got sleep=%d jitter=%d", cfg.SleepMs, cfg.Jitter)
	}
	if cfg.KillDate.Format(time.RFC3339) != "2026-07-08T09:10:11Z" {
		t.Fatalf("expected build kill date, got %q", cfg.KillDate.Format(time.RFC3339))
	}
	if cfg.UserAgent != "build-agent" || cfg.GetURI != "/build-get" || cfg.SubmitURI != "/build-submit" {
		t.Fatalf("expected build HTTP profile, got ua=%q get=%q submit=%q", cfg.UserAgent, cfg.GetURI, cfg.SubmitURI)
	}
}

func TestParseConfigFlagsOverrideBuildCfg_whenProvided(t *testing.T) {
	original := youmu.BuildCfg
	t.Cleanup(func() { youmu.BuildCfg = original })
	youmu.BuildCfg = youmu.BuildConfig{
		ServerURL:    "http://build.local:8443",
		RSAPublicKey: "build-pubkey",
		SleepMs:      "12000",
		Jitter:       "17",
		KillDate:     "2026-07-08T09:10:11Z",
		UserAgent:    "build-agent",
		GetURI:       "/build-get",
		SubmitURI:    "/build-submit",
	}

	// Given: build-time defaults and explicit runtime flags.
	args := []string{
		"-server", "http://flag.local:8443",
		"-pubkey", "flag-pubkey",
		"-sleep", "34000",
		"-jitter", "9",
		"-kill-date", "2026-07-09T10:11:12Z",
		"-ua", "flag-agent",
		"-get-uri", "/flag-get",
		"-submit-uri", "/flag-submit",
	}

	// When: config is parsed through the pure CLI seam.
	cfg, err := parseConfig(args, func(string) string { return "" })
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}

	// Then: runtime flags take precedence over BuildCfg.
	if cfg.ServerURL != "http://flag.local:8443" {
		t.Fatalf("expected flag server URL, got %q", cfg.ServerURL)
	}
	if cfg.RSAPublicKey != "flag-pubkey" {
		t.Fatalf("expected flag public key, got %q", cfg.RSAPublicKey)
	}
	if cfg.SleepMs != 34000 || cfg.Jitter != 9 {
		t.Fatalf("expected flag timing, got sleep=%d jitter=%d", cfg.SleepMs, cfg.Jitter)
	}
	if cfg.KillDate.Format(time.RFC3339) != "2026-07-09T10:11:12Z" {
		t.Fatalf("expected flag kill date, got %q", cfg.KillDate.Format(time.RFC3339))
	}
	if cfg.UserAgent != "flag-agent" || cfg.GetURI != "/flag-get" || cfg.SubmitURI != "/flag-submit" {
		t.Fatalf("expected flag HTTP profile, got ua=%q get=%q submit=%q", cfg.UserAgent, cfg.GetURI, cfg.SubmitURI)
	}
}

func TestParseConfigUsesEnvironmentPublicKey_whenFlagAndBuildCfgEmpty(t *testing.T) {
	original := youmu.BuildCfg
	t.Cleanup(func() { youmu.BuildCfg = original })
	youmu.BuildCfg = youmu.BuildConfig{
		ServerURL:    "http://build.local:8443",
		RSAPublicKey: "",
		SleepMs:      "12000",
		Jitter:       "17",
		KillDate:     "",
		UserAgent:    "build-agent",
		GetURI:       "/build-get",
		SubmitURI:    "/build-submit",
	}

	// Given: no build-time public key and a YOUMU_PUBKEY environment value.
	getenv := func(name string) string {
		if name == "YOUMU_PUBKEY" {
			return "env-pubkey"
		}
		return ""
	}

	// When: config is parsed with no -pubkey flag.
	cfg, err := parseConfig([]string{}, getenv)
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}

	// Then: the environment public key is used as the fallback.
	if cfg.RSAPublicKey != "env-pubkey" {
		t.Fatalf("expected env public key, got %q", cfg.RSAPublicKey)
	}
}

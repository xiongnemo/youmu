package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"youmu/pkg/youmu"
)

func main() {
	cfg, err := parseConfig(os.Args[1:], os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid config: %v\n", err)
		os.Exit(1)
	}

	y := youmu.New(cfg)
	if err := y.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Youmu error: %v\n", err)
		os.Exit(1)
	}
}

func parseConfig(args []string, getenv func(string) string) (*youmu.Config, error) {
	sleepDefault, err := parseBuildInt("sleep", youmu.BuildCfg.SleepMs)
	if err != nil {
		return nil, err
	}
	jitterDefault, err := parseBuildInt("jitter", youmu.BuildCfg.Jitter)
	if err != nil {
		return nil, err
	}

	flags := flag.NewFlagSet("youmu", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	serverURL := flags.String("server", youmu.BuildCfg.ServerURL, "C2 server URL")
	pubKey := flags.String("pubkey", youmu.BuildCfg.RSAPublicKey, "RSA public key (PEM)")
	sleepMs := flags.Int("sleep", sleepDefault, "Sleep time in ms")
	jitter := flags.Int("jitter", jitterDefault, "Jitter percentage (0-100)")
	killDate := flags.String("kill-date", youmu.BuildCfg.KillDate, "Kill date (RFC3339)")
	userAgent := flags.String("ua", youmu.BuildCfg.UserAgent, "User-Agent")
	getURI := flags.String("get-uri", youmu.BuildCfg.GetURI, "GET request URI")
	submitURI := flags.String("submit-uri", youmu.BuildCfg.SubmitURI, "POST request URI")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}

	var kd time.Time
	if *killDate != "" {
		kd, err = time.Parse(time.RFC3339, *killDate)
		if err != nil {
			return nil, fmt.Errorf("parse kill date: %w", err)
		}
	}

	pubKeyPEM := *pubKey
	if pubKeyPEM == "" {
		pubKeyPEM = getenv("YOUMU_PUBKEY")
	}

	return &youmu.Config{
		ServerURL:    *serverURL,
		RSAPublicKey: pubKeyPEM,
		SleepMs:      *sleepMs,
		Jitter:       *jitter,
		KillDate:     kd,
		UserAgent:    *userAgent,
		GetURI:       *getURI,
		SubmitURI:    *submitURI,
	}, nil
}

func parseBuildInt(name, value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse build %s: %w", name, err)
	}
	return parsed, nil
}

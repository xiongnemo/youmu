//go:build e2e

package youmu_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"youmu/pkg/server"
	beacon "youmu/pkg/youmu"
	"youmu/shared"
)

func Test_E2E_LoopbackExitTaskCompletesAndStopsBeacon(t *testing.T) {
	// Given: a real server serving only on a random IPv4 loopback port.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on IPv4 loopback: %v", err)
	}
	t.Cleanup(func() {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("close loopback listener: %v", err)
		}
	})
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("expected TCP listener address, got %T", listener.Addr())
	}
	if !tcpAddr.IP.IsLoopback() {
		t.Fatalf("listener IP is not loopback: %s", tcpAddr.IP)
	}

	srv, err := server.NewServer(server.Config{
		ListenAddr:               "127.0.0.1:0",
		GetURI:                   "/load",
		SubmitURI:                "/submit.php",
		AllowUnauthenticatedREST: true,
	})
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	serveErr := make(chan error, 1)
	go func() {
		err := srv.HTTPServer.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveErr <- err
		close(serveErr)
	}()
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := srv.HTTPServer.Shutdown(shutdownCtx); err != nil {
			t.Errorf("shutdown server: %v", err)
			if err := srv.HTTPServer.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
				t.Errorf("force close server: %v", err)
			}
		}
		select {
		case err := <-serveErr:
			if err != nil {
				t.Errorf("serve server: %v", err)
			}
		case <-shutdownCtx.Done():
			t.Error("server Serve goroutine did not stop within 2s")
		}
	})

	baseURL := "http://" + listener.Addr().String()
	client := &http.Client{
		Transport: &http.Transport{Proxy: nil},
		Timeout:   time.Second,
	}
	t.Cleanup(client.CloseIdleConnections)
	overallCtx, cancelOverall := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancelOverall()
	y := beacon.New(&beacon.Config{
		ServerURL:    baseURL,
		RSAPublicKey: string(srv.PubKey),
		SleepMs:      10,
		Jitter:       50,
		KillDate:     time.Now().Add(8 * time.Second),
		GetURI:       "/load",
		SubmitURI:    "/submit.php",
	})
	beaconErr := make(chan error, 1)
	go func() {
		beaconErr <- y.Run()
		close(beaconErr)
	}()
	t.Cleanup(func() {
		beaconTimer := time.NewTimer(10 * time.Second)
		defer beaconTimer.Stop()
		select {
		case err := <-beaconErr:
			if err != nil {
				t.Errorf("beacon cleanup: %v", err)
			}
		case <-beaconTimer.C:
			t.Error("beacon Run goroutine did not stop within 10s")
		}
	})

	registrationTicker := time.NewTicker(20 * time.Millisecond)
	defer registrationTicker.Stop()
	var sessionID uint32
	registered := false
	registrationErr := errors.New("session is not registered")
	for !registered {
		req, err := http.NewRequestWithContext(overallCtx, http.MethodGet, baseURL+"/api/v1/sessions", nil)
		if err != nil {
			t.Fatalf("create sessions request: %v", err)
		}
		resp, err := client.Do(req)
		if err != nil {
			registrationErr = fmt.Errorf("request sessions: %w", err)
		} else {
			body, bodyErr := readAndCloseE2EResponse(resp)
			switch {
			case bodyErr != nil:
				registrationErr = fmt.Errorf("read sessions response: %w", bodyErr)
			case resp.StatusCode != http.StatusOK:
				registrationErr = fmt.Errorf("sessions status %d: %s", resp.StatusCode, body)
			default:
				var sessions []struct {
					ID uint32 `json:"id"`
				}
				if err := json.Unmarshal(body, &sessions); err != nil {
					registrationErr = fmt.Errorf("decode sessions response: %w", err)
				} else if len(sessions) > 0 {
					sessionID = sessions[0].ID
					registered = true
				}
			}
		}
		if registered {
			break
		}
		select {
		case <-overallCtx.Done():
			t.Fatalf("wait for session registration: %v (last error: %v)", overallCtx.Err(), registrationErr)
		case <-registrationTicker.C:
		}
	}

	// When: the operator queues only EXIT through the real loopback REST route.
	taskBody, err := json.Marshal(struct {
		SessionID uint32 `json:"session_id"`
		CmdType   uint32 `json:"cmd_type"`
		Args      string `json:"args"`
	}{SessionID: sessionID, CmdType: shared.CMD_TYPE_EXIT, Args: ""})
	if err != nil {
		t.Fatalf("encode EXIT task: %v", err)
	}
	req, err := http.NewRequestWithContext(overallCtx, http.MethodPost, baseURL+"/api/v1/tasks", bytes.NewReader(taskBody))
	if err != nil {
		t.Fatalf("create EXIT task request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("queue EXIT task: %v", err)
	}
	responseBody, err := readAndCloseE2EResponse(resp)
	if err != nil {
		t.Fatalf("read EXIT task response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("queue EXIT task status %d: %s", resp.StatusCode, responseBody)
	}

	// Then: the real result arrives with output "exit" and Run returns nil.
	resultCtx, cancelResult := context.WithTimeout(overallCtx, 5*time.Second)
	defer cancelResult()
	select {
	case result := <-srv.Handler.GetResultChan():
		if result == nil {
			t.Fatal("server returned a nil task result")
		}
		if output := string(result.Output); output != "exit" {
			t.Fatalf("expected EXIT output %q, got %q", "exit", output)
		}
	case <-resultCtx.Done():
		t.Fatalf("wait for EXIT result: %v", resultCtx.Err())
	}

	beaconCtx, cancelBeacon := context.WithTimeout(overallCtx, 2*time.Second)
	defer cancelBeacon()
	select {
	case err := <-beaconErr:
		if err != nil {
			t.Fatalf("beacon Run returned an error: %v", err)
		}
	case <-beaconCtx.Done():
		t.Fatalf("wait for beacon Run completion: %v", beaconCtx.Err())
	}
}

func readAndCloseE2EResponse(resp *http.Response) ([]byte, error) {
	body, readErr := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	return body, errors.Join(readErr, closeErr)
}

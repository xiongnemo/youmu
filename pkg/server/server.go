package server

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	youmucrypto "youmu/pkg/crypto"
)

// Server is the C2 team server.
type Server struct {
	Handler    *Handler
	HTTPServer *http.Server
	PrivKey    []byte
	PubKey     []byte
	RESTAPIKey string
}

// Config holds server configuration.
type Config struct {
	ListenAddr string // e.g., ":8443"
	GetURI     string // GET request path (default: /load)
	SubmitURI  string // POST request path (default: /submit.php)
	TLSCert    string // TLS cert file (empty = no TLS)
	TLSKey     string // TLS key file
	RESTAPIKey string // REST bearer token (generated when empty)

	// AllowUnauthenticatedREST permits REST without a bearer token only for loopback development listeners.
	AllowUnauthenticatedREST bool
}

// NewServer creates a new C2 server.
func NewServer(cfg Config) (*Server, error) {
	if cfg.GetURI == "" {
		cfg.GetURI = "/load"
	}
	if cfg.SubmitURI == "" {
		cfg.SubmitURI = "/submit.php"
	}

	// Generate RSA key pair
	privKey, err := youmucrypto.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("generate RSA key: %w", err)
	}

	privPEM, err := youmucrypto.MarshalPrivateKeyPEM(privKey)
	if err != nil {
		return nil, fmt.Errorf("marshal private key: %w", err)
	}
	pubPEM, err := youmucrypto.MarshalPublicKeyPEM(&privKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("marshal public key: %w", err)
	}

	restAPIKey, err := restAPIKeyForConfig(cfg)
	if err != nil {
		return nil, err
	}

	handler := NewHandler(privPEM, cfg.GetURI, cfg.SubmitURI)
	restHandler := NewRESTHandler(handler, restAPIKey)
	mux := http.NewServeMux()
	mux.Handle("/api/v1/", restHandler)
	mux.Handle("/", handler)

	srv := &Server{
		Handler:    handler,
		PrivKey:    privPEM,
		PubKey:     pubPEM,
		RESTAPIKey: restAPIKey,
	}

	httpSrv := &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: mux,
	}

	// Configure TLS if cert/key provided
	if cfg.TLSCert != "" && cfg.TLSKey != "" {
		cert, err := tls.LoadX509KeyPair(cfg.TLSCert, cfg.TLSKey)
		if err != nil {
			return nil, fmt.Errorf("load TLS cert: %w", err)
		}
		httpSrv.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}
	}

	srv.HTTPServer = httpSrv
	return srv, nil
}

func restAPIKeyForConfig(cfg Config) (string, error) {
	if cfg.AllowUnauthenticatedREST {
		if !isLoopbackListenAddr(cfg.ListenAddr) {
			return "", fmt.Errorf("unauthenticated REST requires loopback listen address")
		}
		return "", nil
	}
	if cfg.RESTAPIKey != "" {
		return cfg.RESTAPIKey, nil
	}
	return randomRESTAPIKey()
}

func randomRESTAPIKey() (string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("generate REST API key: %w", err)
	}
	return hex.EncodeToString(key), nil
}

func isLoopbackListenAddr(addr string) bool {
	if addr == "" || strings.HasPrefix(addr, ":") {
		return false
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return host == "localhost"
	}
	return ip.IsLoopback()
}

// Start starts the server and blocks until context is cancelled.
func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		if s.HTTPServer.TLSConfig != nil {
			fmt.Printf("[*] HTTPS listener started on %s\n", s.HTTPServer.Addr)
			errCh <- s.HTTPServer.ListenAndServeTLS("", "")
		} else {
			fmt.Printf("[*] HTTP listener started on %s\n", s.HTTPServer.Addr)
			errCh <- s.HTTPServer.ListenAndServe()
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.HTTPServer.Shutdown(shutdownCtx)
	}
}

// StartWithSignal starts the server and handles OS signals for graceful shutdown.
func (s *Server) StartWithSignal() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return s.Start(ctx)
}

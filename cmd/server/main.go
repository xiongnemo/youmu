package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"youmu/pkg/server"
)

func main() {
	addr := flag.String("addr", ":8443", "Listen address")
	cert := flag.String("cert", "", "TLS certificate file")
	key := flag.String("key", "", "TLS key file")
	getURI := flag.String("get-uri", "/load", "GET request URI")
	submitURI := flag.String("submit-uri", "/submit.php", "POST request URI")
	restAPIKey := flag.String("rest-api-key", os.Getenv("YOUMU_REST_API_KEY"), "REST API bearer token (generated when empty)")
	allowUnauthREST := flag.Bool("allow-unauth-rest", false, "Allow unauthenticated REST only on loopback listeners")
	flag.Parse()

	cfg := server.Config{
		ListenAddr:               *addr,
		GetURI:                   *getURI,
		SubmitURI:                *submitURI,
		TLSCert:                  *cert,
		TLSKey:                   *key,
		RESTAPIKey:               *restAPIKey,
		AllowUnauthenticatedREST: *allowUnauthREST,
	}

	srv, err := server.NewServer(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Print server info
	fmt.Println("=== Youmu C2 Server ===")
	fmt.Printf("Listen: %s\n", *addr)
	fmt.Printf("GET URI: %s\n", *getURI)
	fmt.Printf("POST URI: %s\n", *submitURI)
	if srv.RESTAPIKey != "" {
		fmt.Printf("REST API key: %s\n", srv.RESTAPIKey)
	} else {
		fmt.Println("REST API key: disabled (loopback unauthenticated development mode)")
	}
	if *cert != "" {
		fmt.Println("TLS: enabled")
	} else {
		fmt.Println("TLS: disabled (plaintext HTTP)")
	}
	fmt.Printf("\nPublic key (for youmu compilation):\n%s\n", string(srv.PubKey))
	fmt.Println("[*] Waiting for youmu connections...")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := srv.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("[*] Server stopped")
}

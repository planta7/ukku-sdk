package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

func start(ctx context.Context) (*ukku.Runtime, error) {
	ca := os.Getenv("UKKU_VALIDATOR_CA_FILE")
	cert := os.Getenv("UKKU_VALIDATOR_CLIENT_CERT_FILE")
	key := os.Getenv("UKKU_VALIDATOR_CLIENT_KEY_FILE")
	if ca == "" && cert == "" && key == "" {
		return ukku.Start(ctx)
	}
	if os.Getenv("UKKU_VALIDATOR_SOCKET") != "" || (cert == "") != (key == "") {
		return nil, errors.New("use TLS over HTTPS with both client files or neither")
	}
	config := &tls.Config{MinVersion: tls.VersionTLS12}
	if ca != "" {
		pem, err := os.ReadFile(ca)
		if err != nil {
			return nil, err
		}
		config.RootCAs = x509.NewCertPool()
		if !config.RootCAs.AppendCertsFromPEM(pem) {
			return nil, errors.New("invalid CA file")
		}
	}
	if cert != "" {
		pair, err := tls.LoadX509KeyPair(cert, key)
		if err != nil {
			return nil, err
		}
		config.Certificates = []tls.Certificate{pair}
	}
	return ukku.Start(ctx, ukku.StartOptions{TLS: config})
}

func run() error {
	port := os.Getenv("UKKU_EXAMPLE_PORT")
	if port == "" {
		port = "8080"
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client, err := start(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	listener, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: inventory(client), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second}
	fmt.Printf("Listening on http://%s\n", listener.Addr())
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	select {
	case <-ctx.Done():
		return server.Shutdown(context.Background())
	case err := <-stopped:
		server.Shutdown(context.Background())
		return err
	}
}

func main() {
	if run() != nil {
		fmt.Fprintln(os.Stderr, "Inventory server failed. Check the port, ukku credentials and validator settings.")
		os.Exit(1)
	}
}

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	for _, name := range []string{"UKKU_EXAMPLE_PORT", "UKKU_VALIDATOR_URL", "UKKU_EXAMPLE_BUNDLE_DIR", "UKKU_RUNTIME_INSTANCE_ID"} {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return fmt.Errorf("%s is required", name)
		}
	}
	port, err := strconv.ParseUint(os.Getenv("UKKU_EXAMPLE_PORT"), 10, 16)
	if err != nil || port == 0 {
		return errors.New("invalid UKKU_EXAMPLE_PORT")
	}
	origin, err := url.Parse(os.Getenv("UKKU_VALIDATOR_URL"))
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil || (origin.Path != "" && origin.Path != "/") || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" {
		return errors.New("UKKU_VALIDATOR_URL must be an HTTPS origin")
	}
	bundle := os.Getenv("UKKU_EXAMPLE_BUNDLE_DIR")
	replica := filepath.Join(bundle, "replica-a")
	enrollment, err := ukku.LoadSigner(filepath.Join(bundle, "enrollment.pem"))
	if err != nil {
		return errors.New("cannot load enrollment.pem")
	}
	instance, err := ukku.LoadSigner(filepath.Join(replica, "instance.pem"))
	if err != nil {
		return errors.New("cannot load replica-a/instance.pem")
	}
	cfg := ukku.Config{
		ValidatorURL:     origin.String(),
		LicenseFile:      filepath.Join(bundle, "license.json"),
		InstanceID:       os.Getenv("UKKU_RUNTIME_INSTANCE_ID"),
		EnrollmentSigner: enrollment,
		InstanceSigner:   instance,
		State:            ukku.FileStateStore{Path: filepath.Join(replica, "lease.json")},
	}
	if path := os.Getenv("UKKU_VALIDATOR_CA_FILE"); path != "" {
		pem, err := os.ReadFile(path)
		roots := x509.NewCertPool()
		if err != nil || !roots.AppendCertsFromPEM(pem) {
			return errors.New("cannot load UKKU_VALIDATOR_CA_FILE")
		}
		cfg.TLS = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	}
	client, err := ukku.NewClient(cfg)
	if err != nil {
		return errors.New("cannot initialize ukku runtime")
	}
	defer client.CloseIdleConnections()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	_, err = client.EnsureLease(startup)
	cancel()
	if err != nil {
		return errors.New("cannot obtain ukku lease")
	}
	server := &http.Server{
		Addr:        fmt.Sprintf("127.0.0.1:%d", port),
		Handler:     routes(client.Validate, http.HandlerFunc(listInventory)),
		ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	maintenance, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- client.MaintainLease(maintenance); close(done) }()
	served := make(chan error, 1)
	go func() { served <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
	case <-done:
		err = errors.New("lease maintenance stopped")
	case err = <-served:
	}
	drain, finish := context.WithTimeout(context.Background(), 15*time.Second)
	defer finish()
	drainErr := server.Shutdown(drain)
	stop()
	<-done
	if drainErr != nil {
		return errors.Join(err, drainErr)
	}
	release, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	if client.Release(release) != nil {
		return errors.Join(err, errors.New("lease release failed"))
	}
	return err
}

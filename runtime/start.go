package runtime

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/planta7/ukku-sdk/internal/runtimeauth"
)

const hosted = "https://api.ukku.io"

// StartOptions describes one replica. With zero options, Start reads the
// UKKU_* settings and opens ./ukku.json. Use NewClient for custom signers.
type StartOptions struct {
	Credentials, InstanceID, StateDir string
	LicenseFile, EnrollmentKey        string
	ValidatorURL, ResponseJWKS        string
	UnixSocket, SocketOrigin          string
	TLS                               *tls.Config
	Timeout                           time.Duration
	InstanceMetadata                  map[string]string
	RetainLease                       bool
}

// Runtime manages a single replica. Close it once application requests drain.
type Runtime struct {
	raw       *Client
	cancel    context.CancelFunc
	done      chan struct{}
	retain    bool
	mu        sync.RWMutex
	closed    bool
	failure   error
	closeOnce sync.Once
	closeErr  error
}

// Start obtains a verified lease before returning. The startup context bounds
// initial enrollment. Background maintenance runs until Close.
func Start(ctx context.Context, options ...StartOptions) (*Runtime, error) {
	var opt StartOptions
	if len(options) > 1 {
		return nil, fmt.Errorf("%w: expected at most one StartOptions", ErrConfiguration)
	}
	if len(options) == 1 {
		opt = options[0]
	}
	cfg, err := startupConfig(opt)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfiguration, err)
	}
	c, err := NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfiguration, err)
	}
	if _, err = c.EnsureLease(ctx); err != nil {
		c.CloseIdleConnections()
		return nil, classify(err, ErrInstance)
	}
	life, cancel := context.WithCancel(context.Background())
	r := &Runtime{raw: c, cancel: cancel, done: make(chan struct{}), retain: opt.RetainLease}
	go func() {
		defer close(r.done)
		for {
			err := c.MaintainLease(life)
			if life.Err() != nil {
				return
			}
			r.mu.Lock()
			r.failure = classify(err, ErrInstance)
			r.mu.Unlock()
			for {
				select {
				case <-life.Done():
					return
				case <-time.After(5 * time.Second):
				}
				if _, err = c.EnsureLease(life); err == nil {
					r.mu.Lock()
					r.failure = nil
					r.mu.Unlock()
					break
				}
			}
		}
	}()
	return r, nil
}

func hasResponseOverride() bool {
	_, ok := os.LookupEnv("UKKU_RUNTIME_RESPONSE_JWKS")
	return ok
}

func startupConfig(opt StartOptions) (Config, error) {
	cfg := Config{
		InstanceID:   cmp.Or(opt.InstanceID, os.Getenv("UKKU_INSTANCE_ID")),
		ValidatorURL: cmp.Or(opt.ValidatorURL, os.Getenv("UKKU_VALIDATOR_URL")),
		UnixSocket:   cmp.Or(opt.UnixSocket, os.Getenv("UKKU_VALIDATOR_SOCKET")),
		SocketOrigin: cmp.Or(opt.SocketOrigin, os.Getenv("UKKU_VALIDATOR_SOCKET_ORIGIN")),
		ResponseJWKS: cmp.Or(opt.ResponseJWKS, os.Getenv("UKKU_RUNTIME_RESPONSE_JWKS")),
		TLS:          opt.TLS, Timeout: opt.Timeout, InstanceMetadata: opt.InstanceMetadata,
	}
	if cfg.UnixSocket != "" || cfg.SocketOrigin != "" {
		if cfg.ValidatorURL != "" || cfg.TLS != nil || !filepath.IsAbs(cfg.UnixSocket) || !strings.HasPrefix(cfg.SocketOrigin, "https://") {
			return cfg, errors.New("use a protected socket and HTTPS signing origin without URL or TLS options")
		}
	}
	if !instanceID.MatchString(cfg.InstanceID) {
		return cfg, errors.New("set a stable UKKU_INSTANCE_ID")
	}
	var err error
	var license json.RawMessage
	var jwks json.RawMessage
	var issuer, primary string
	if opt.LicenseFile != "" || opt.EnrollmentKey != "" {
		if opt.Credentials != "" || opt.LicenseFile == "" || opt.EnrollmentKey == "" {
			return cfg, errors.New("use credentials or a license and enrollment key pair")
		}
		license, err = readFile(opt.LicenseFile, runtimeauth.MaxResponseBody)
		if err != nil {
			return cfg, err
		}
		defer clear(license)
		cfg.EnrollmentSigner, err = LoadSigner(opt.EnrollmentKey)
	} else {
		raw, e := readFile(cmp.Or(opt.Credentials, os.Getenv("UKKU_CREDENTIALS"), "ukku.json"), runtimeauth.MaxResponseBody+256*1024)
		if e != nil {
			return cfg, e
		}
		defer clear(raw)
		var file struct {
			Version string          `json:"version"`
			License json.RawMessage `json:"license"`
			PEM     string          `json:"enrollment_private_key"`
			Keys    json.RawMessage `json:"response_jwks"`
			Issuer  string          `json:"issuer_key"`
			Primary string          `json:"validator_url"`
		}
		if json.Unmarshal(raw, &file) != nil || file.Version != "ukku-credentials/v1" || !strings.HasPrefix(file.PEM, "-----BEGIN PRIVATE KEY-----") || len(file.PEM) > 16384 || len(file.License) > runtimeauth.MaxResponseBody {
			return cfg, errors.New("invalid ukku credentials")
		}
		license, jwks = file.License, file.Keys
		issuer, primary = file.Issuer, file.Primary
		cfg.EnrollmentSigner, err = parseSigner([]byte(file.PEM))
	}
	if err != nil {
		return cfg, err
	}
	var mode string
	cfg.License, err = readIdentity(license, &mode)
	if err != nil {
		return cfg, err
	}
	if mode != "online" && mode != "outpost" {
		return cfg, errors.New("invalid ukku license mode")
	}
	if mode == "outpost" {
		if err = outpostSettings(&cfg, license, issuer, primary, jwks, opt.LicenseFile == ""); err != nil {
			return cfg, err
		}
	} else if cfg.UnixSocket == "" && cfg.ValidatorURL == "" {
		cfg.ValidatorURL = hosted
	}
	if strings.EqualFold(strings.TrimSuffix(cfg.ValidatorURL, "/"), hosted) || strings.EqualFold(strings.TrimSuffix(cfg.ValidatorURL, "/"), hosted+":443") {
		if mode == "outpost" {
			return cfg, errors.New("set the Outpost endpoint for this offline license")
		}
		if cfg.ResponseJWKS == "" && mode == "online" && !hasResponseOverride() {
			cfg.ResponseJWKS = string(jwks)
		}
	}
	if _, err = responseKeys([]byte(cfg.ResponseJWKS)); err != nil {
		return cfg, err
	}
	_, _, thumb, err := signerPublic(cfg.EnrollmentSigner)
	if err != nil || thumb != cfg.License.EnrollmentThumbprint {
		return cfg, errors.New("enrollment signer does not match the license identity")
	}
	dir := filepath.Join(cmp.Or(opt.StateDir, os.Getenv("UKKU_STATE_DIR"), ".ukku-state"), cfg.InstanceID)
	cfg.State = FileStateStore{Path: filepath.Join(dir, "lease.json")}
	cfg.InstanceSigner, err = instanceKey(dir)
	return cfg, err
}

// The activation file is provisioned out of band. Never learn the issuer,
// response keys or approved HTTPS origins from a validator connection.
func outpostSettings(cfg *Config, raw []byte, issuer, primary string, embedded []byte, managed bool) error {
	invalid := errors.New("check the signed Outpost origins and response keys")
	var envelope struct {
		KeyID              string `json:"key_id"`
		Payload, Signature string
	}
	if json.Unmarshal(raw, &envelope) != nil {
		return invalid
	}
	payload, err := base64url.DecodeString(envelope.Payload)
	if err != nil {
		return invalid
	}
	defer clear(payload)
	var policy struct {
		URLs  []string `json:"validator_urls"`
		Trust struct {
			Keys []struct {
				ID  string    `json:"key_id"`
				JWK publicJWK `json:"public_jwk"`
			} `json:"runtime_response_signing_keys"`
		} `json:"ukku_trust"`
	}
	if json.Unmarshal(payload, &policy) != nil || len(policy.URLs) == 0 {
		return invalid
	}
	if managed {
		public, err := base64url.DecodeString(issuer)
		sig, _ := base64url.DecodeString(envelope.Signature)
		input := append([]byte("ukku:license:v1\x00ukku-signed-envelope/v1\x00Ed25519\x00"+envelope.KeyID+"\x00"), payload...)
		if err != nil || len(public) != 32 || !keyID.MatchString(envelope.KeyID) || !ed25519.Verify(public, input, sig) || primary != policy.URLs[0] {
			return invalid
		}
		if cfg.ResponseJWKS == "" && !hasResponseOverride() {
			cfg.ResponseJWKS = string(embedded)
		}
	}
	keys, err := responseKeys([]byte(cfg.ResponseJWKS))
	if err != nil || len(keys) != len(policy.Trust.Keys) {
		return invalid
	}
	for _, key := range policy.Trust.Keys {
		if keys[key.ID].X != key.JWK.X {
			return invalid
		}
	}
	if managed {
		pins, err := responseKeys(embedded)
		if err != nil || !maps.Equal(keys, pins) {
			return invalid
		}
	}
	if cfg.UnixSocket == "" && cfg.ValidatorURL == "" {
		cfg.ValidatorURL = primary
	}
	target := cmp.Or(cfg.SocketOrigin, cfg.ValidatorURL)
	if !strings.HasPrefix(target, "https://") || strings.EqualFold(strings.Split(strings.TrimPrefix(target, "https://"), ":")[0], "api.ukku.io") {
		return invalid
	}
	approval, provided := os.LookupEnv("UKKU_VALIDATOR_APPROVAL")
	if !provided && slices.Contains(policy.URLs, target) {
		return nil
	}
	kid, token, ok := strings.Cut(approval, ":")
	sig, e := base64url.DecodeString(token)
	public, _ := base64url.DecodeString(keys[kid].X)
	if !ok || e != nil || len(public) != 32 || !ed25519.Verify(public, []byte("ukku:outpost-url:v1\x00"+cfg.License.LicenseID+"\x00"+target), sig) {
		return errors.New("Outpost origin is not approved for this license")
	}
	return nil
}

func instanceKey(dir string) (ed25519.PrivateKey, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || runtime.GOOS != "windows" && info.Mode().Perm()&0022 != 0 {
		return nil, fmt.Errorf("%w: use a private replica directory", ErrState)
	}
	name := filepath.Join(dir, "instance.pem")
	if _, err = os.Lstat(name); errors.Is(err, os.ErrNotExist) {
		if _, e := os.Lstat(filepath.Join(dir, "lease.json")); !errors.Is(e, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: restore the original instance key", ErrState)
		}
		if err = writeInstanceKey(dir, name); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	info, err = os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%w: use a private instance key file", ErrState)
	}
	signer, err := LoadSigner(name)
	if err != nil {
		return nil, err
	}
	return signer.(ed25519.PrivateKey), nil
}

// Link a complete file exclusively, so concurrent starts cannot overwrite the identity.
func writeInstanceKey(dir, name string) error {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	defer clear(key)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	defer clear(der)
	file, err := os.CreateTemp(dir, ".instance-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = pem.Encode(file, &pem.Block{Type: "PRIVATE KEY", Bytes: der})
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Link(file.Name(), name)
}

// Raw exposes manual lease, configuration and signed validation operations.
func (r *Runtime) Raw() *Client { return r.raw }

type InstanceStatus struct {
	ID        string
	ExpiresAt time.Time
	Active    bool
	Err       error
}

func (r *Runtime) Status() InstanceStatus {
	r.raw.mu.Lock()
	expires := r.raw.state.Lease.ExpiresAt
	r.raw.mu.Unlock()
	err := r.ready()
	return InstanceStatus{ID: r.raw.instanceID, ExpiresAt: expires, Active: err == nil && expires.After(r.raw.now()), Err: err}
}
func (r *Runtime) ready() error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed {
		return fmt.Errorf("%w: client closed", ErrInstance)
	}
	return r.failure
}

// Close stops renewal and releases the lease unless RetainLease was set.
func (r *Runtime) Close() error {
	r.closeOnce.Do(func() {
		r.mu.Lock()
		r.closed = true
		r.mu.Unlock()
		r.cancel()
		<-r.done
		defer r.raw.CloseIdleConnections()
		if !r.retain {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			r.closeErr = classify(r.raw.Release(ctx), ErrInstance)
		}
	})
	return r.closeErr
}

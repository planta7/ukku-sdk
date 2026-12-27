// Package runtime provides a signed ukku validator client for licensed workloads.
package runtime

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/planta7/ukku-sdk/internal/keymeta"
	"github.com/planta7/ukku-sdk/internal/runtimeauth"
)

var (
	ErrAuthentication = errors.New("ukku runtime authentication failed")
	ErrState          = errors.New("ukku runtime lease state unavailable")
	errBodyTooLarge   = errors.New("ukku runtime message exceeds its size limit")
	uuid              = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	instanceID        = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)
	keyID             = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	base64url         = base64.RawURLEncoding.Strict()
)

// LicenseIdentity contains the routing identifiers in an activated license.
type LicenseIdentity struct {
	LicenseID            string
	LineageID            string
	EnrollmentKeyID      string
	EnrollmentThumbprint string
}

// Config selects one validator transport and the identities of one replica.
// A Unix socket uses SocketOrigin as the logical HTTP signature origin.
type Config struct {
	// ResponseJWKS contains independently provisioned public verification keys.
	// When empty, NewClient uses UKKU_RUNTIME_RESPONSE_JWKS.
	ResponseJWKS string
	// Traceparent optionally returns the W3C trace header for the current validator call.
	Traceparent  func(context.Context) string
	ValidatorURL string
	UnixSocket   string
	SocketOrigin string
	TLS          *tls.Config
	Timeout      time.Duration

	LicenseFile      string
	License          LicenseIdentity
	EnrollmentSigner crypto.Signer
	InstanceSigner   crypto.Signer
	InstanceID       string
	InstanceMetadata map[string]string
	State            StateStore
}

// LoadSigner loads an unencrypted Ed25519 PKCS#8 private key from PEM or DER.
func LoadSigner(path string) (crypto.Signer, error) {
	raw, err := readFile(path, 16384)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	return parseSigner(raw)
}

func parseSigner(raw []byte) (crypto.Signer, error) {
	der := raw
	if block, rest := pem.Decode(raw); block != nil {
		defer clear(block.Bytes)
		if block.Type != "PRIVATE KEY" || len(bytes.TrimSpace(rest)) != 0 {
			return nil, errors.New("expected one PKCS#8 PRIVATE KEY block")
		}
		der = block.Bytes
	}
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, errors.New("invalid PKCS#8 private key")
	}
	private, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("runtime signer must use Ed25519")
	}
	return private, nil
}

// ReadLicenseIdentity extracts identifiers for the validator to authenticate.
// The validator authenticates these identifiers on every runtime request.
func ReadLicenseIdentity(path string) (LicenseIdentity, error) {
	raw, err := readFile(path, runtimeauth.MaxResponseBody)
	if err != nil {
		return LicenseIdentity{}, err
	}
	defer clear(raw)
	return readIdentity(raw, nil)
}

func readIdentity(raw []byte, mode *string) (LicenseIdentity, error) {
	var envelope struct {
		Version   string `json:"version"`
		Algorithm string `json:"algorithm"`
		Payload   string `json:"payload"`
		Signature string `json:"signature"`
	}
	if json.Unmarshal(raw, &envelope) != nil || envelope.Version != "ukku-signed-envelope/v1" || envelope.Algorithm != "Ed25519" ||
		!decodedSize(envelope.Signature, ed25519.SignatureSize) {
		return LicenseIdentity{}, errors.New("invalid runtime license envelope")
	}
	payload, err := base64url.DecodeString(envelope.Payload)
	if err != nil || base64url.EncodeToString(payload) != envelope.Payload {
		return LicenseIdentity{}, errors.New("invalid runtime license payload")
	}
	defer clear(payload)
	var data struct {
		Mode    string `json:"mode"`
		ID      string `json:"id"`
		Lineage string `json:"license_lineage_id"`
		Auth    struct {
			KeyID      string `json:"key_id"`
			Thumbprint string `json:"thumbprint"`
		} `json:"deployment_authentication"`
	}
	if err := json.Unmarshal(payload, &data); err != nil {
		return LicenseIdentity{}, errors.New("invalid runtime license payload")
	}
	if mode != nil {
		*mode = data.Mode
	}
	return checkedIdentity(LicenseIdentity{data.ID, data.Lineage, data.Auth.KeyID, data.Auth.Thumbprint})
}

func checkedIdentity(id LicenseIdentity) (LicenseIdentity, error) {
	if !uuid.MatchString(id.LicenseID) || !uuid.MatchString(id.LineageID) || !uuid.MatchString(id.EnrollmentKeyID) ||
		!decodedSize(id.EnrollmentThumbprint, sha256.Size) {
		return LicenseIdentity{}, errors.New("invalid or missing runtime license identifiers")
	}
	return id, nil
}

func decodedSize(value string, length int) bool {
	if len(value) != base64url.EncodedLen(length) {
		return false
	}
	decoded, err := base64url.DecodeString(value)
	return err == nil && len(decoded) == length && base64url.EncodeToString(decoded) == value
}

func signerPublic(signer crypto.Signer) (publicJWK, ed25519.PublicKey, string, error) {
	if signer == nil {
		return publicJWK{}, nil, "", errors.New("runtime signer is required")
	}
	if private, ok := signer.(ed25519.PrivateKey); ok && len(private) != ed25519.PrivateKeySize {
		return publicJWK{}, nil, "", errors.New("invalid Ed25519 private key length")
	}
	public, ok := signer.Public().(ed25519.PublicKey)
	if !ok || len(public) != ed25519.PublicKeySize {
		return publicJWK{}, nil, "", errors.New("runtime signer must use Ed25519")
	}
	x := base64url.EncodeToString(public)
	thumb := sha256.Sum256([]byte(`{"crv":"Ed25519","kty":"OKP","x":"` + x + `"}`))
	return publicJWK{KeyType: "OKP", Curve: "Ed25519", X: x}, slices.Clone(public), base64url.EncodeToString(thumb[:]), nil
}

// NewClient creates a validator client. The first lease operation loads State.
func NewClient(cfg Config) (*Client, error) {
	if cfg.State == nil || !instanceID.MatchString(cfg.InstanceID) {
		return nil, errors.New("a state store and canonical runtime instance ID are required")
	}
	var err error
	id := cfg.License
	if cfg.LicenseFile != "" {
		if id != (LicenseIdentity{}) {
			return nil, errors.New("configure one license identity source")
		}
		id, err = ReadLicenseIdentity(cfg.LicenseFile)
	} else {
		id, err = checkedIdentity(id)
	}
	if err != nil {
		return nil, err
	}
	_, _, enrollmentThumb, err := signerPublic(cfg.EnrollmentSigner)
	if err != nil {
		return nil, fmt.Errorf("enrollment signer: %w", err)
	}
	if enrollmentThumb != id.EnrollmentThumbprint {
		return nil, errors.New("enrollment signer does not match the license identity")
	}
	jwk, public, thumb, err := signerPublic(cfg.InstanceSigner)
	if err != nil {
		return nil, fmt.Errorf("instance signer: %w", err)
	}
	if thumb == enrollmentThumb {
		return nil, errors.New("enrollment and instance signers must be distinct")
	}
	metadata, err := keymeta.Normalize(cfg.InstanceMetadata)
	if err != nil {
		return nil, err
	}
	if cfg.ResponseJWKS == "" {
		cfg.ResponseJWKS = os.Getenv("UKKU_RUNTIME_RESPONSE_JWKS")
	}
	keys, err := responseKeys([]byte(cfg.ResponseJWKS))
	if err != nil {
		return nil, err
	}
	httpClient, base, origin, err := transport(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{keys: keys, traceparent: cfg.Traceparent, http: httpClient, base: base, origin: origin, socket: cfg.UnixSocket != "", license: id, store: cfg.State,
		enrollment: cfg.EnrollmentSigner, instance: cfg.InstanceSigner, instanceID: cfg.InstanceID, thumbprint: thumb,
		jwk: jwk, public: public, metadata: metadata, now: time.Now}, nil
}

func transport(cfg Config) (*http.Client, string, runtimeauth.Origin, error) {
	if (cfg.ValidatorURL == "") == (cfg.UnixSocket == "") || (cfg.UnixSocket == "" && cfg.SocketOrigin != "") {
		return nil, "", runtimeauth.Origin{}, errors.New("configure one validator URL or Unix socket")
	}
	base := cfg.ValidatorURL
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	dial := dialer.DialContext
	if cfg.UnixSocket != "" {
		if !filepath.IsAbs(cfg.UnixSocket) || cfg.TLS != nil {
			return nil, "", runtimeauth.Origin{}, errors.New("Unix transport requires an absolute socket path and its configured origin")
		}
		base = cfg.SocketOrigin
		dial = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", cfg.UnixSocket)
		}
	}
	origin, err := runtimeauth.ParseOrigin(base)
	if err != nil {
		return nil, "", origin, err
	}
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if cfg.TLS != nil {
		tlsConfig = cfg.TLS.Clone()
		if tlsConfig.InsecureSkipVerify {
			return nil, "", origin, errors.New("runtime TLS requires certificate verification")
		}
		tlsConfig.MinVersion = max(tlsConfig.MinVersion, tls.VersionTLS12)
	}
	u, _ := url.Parse(base)
	base = u.Scheme + "://" + strings.ToLower(u.Host)
	if cfg.Timeout < 0 {
		return nil, "", origin, errors.New("runtime timeout must be nonnegative")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 20 * time.Second
	}
	client := &http.Client{
		Transport: &http.Transport{
			DialContext: dial, TLSClientConfig: tlsConfig, ForceAttemptHTTP2: true, DisableCompression: true,
			MaxIdleConnsPerHost: 16, IdleConnTimeout: 90 * time.Second, TLSHandshakeTimeout: 5 * time.Second,
		},
		Timeout:       cfg.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return client, base, origin, nil
}

func readFile(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return bounded(file, limit)
}

func bounded(reader io.Reader, limit int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err == nil && int64(len(raw)) > limit {
		return nil, errBodyTooLarge
	}
	return raw, err
}

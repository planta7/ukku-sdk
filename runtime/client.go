package runtime

import (
	"cmp"
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/planta7/ukku-sdk/internal/runtimeauth"
)

// Client is a concurrency-safe runtime validator for a single replica.
// For offline validation, configure the client to use Outpost.
type Client struct {
	http        *http.Client
	traceparent func(context.Context) string
	base        string
	origin      runtimeauth.Origin
	socket      bool
	license     LicenseIdentity
	enrollment  crypto.Signer
	instance    crypto.Signer
	instanceID  string
	thumbprint  string
	jwk         publicJWK
	public      ed25519.PublicKey
	metadata    map[string]string
	store       StateStore
	now         func() time.Time

	keys   map[string]runtimeauth.ResponseJWK
	mu     sync.Mutex
	loaded bool
	state  LeaseState
}

// ValidationRequest describes one authorization decision. SourceIP is sent as
// proxy evidence. RemoteIP is included in the signed request body.
type ValidationRequest struct {
	Origin                    string
	ClientIP                  netip.Addr
	OperationID               string
	AuthorizationToken        string
	IssueAuthorizationSeconds int64
	// KeyKind is fixed by the server route. The default is secret.
	KeyKind    ValidationRequestBodyKeyKind
	ConsumerID string
	APIKey     string
	Scope      string
	SourceIP   netip.Addr
	RemoteIP   netip.Addr
}

// Decision is the verified result of one validation request.
type Decision struct {
	AuthorizationToken string        `json:"-"`
	KeyKind            string        `json:"key_kind,omitempty"`
	ConsumerID         string        `json:"consumer_id,omitempty"`
	Valid              bool          `json:"valid"`
	Reason             string        `json:"reason"`
	KeyID              string        `json:"key_id,omitempty"`
	RateLimit          string        `json:"-"`
	RetryAfter         time.Duration `json:"-"`
}

var authorizationTokenPattern = regexp.MustCompile("^ua_[A-Za-z0-9_-]{43}$")

// Validate checks a consumer API key and a requested product scope.
// A verified rate denial is a Decision with reason rate_limited, alongside its
// signed rate headers. Transport and runtime identity failures return an error.
func (c *Client) Validate(ctx context.Context, input ValidationRequest) (Decision, error) {
	kind := cmp.Or(input.KeyKind, ValidationRequestBodyKeyKindSecret)
	if !kind.Valid() || strings.TrimSpace(input.APIKey) == "" || strings.TrimSpace(input.Scope) == "" || len(input.Scope) > 256 ||
		strings.ContainsRune(input.Scope, 0) || input.SourceIP.Zone() != "" || input.RemoteIP.Zone() != "" || input.ClientIP.Zone() != "" {
		return Decision{}, errors.New("invalid validation inputs")
	}
	payload := ValidationRequestBody{KeyKind: &kind, ConsumerID: input.ConsumerID, APIKey: input.APIKey, Scope: input.Scope}
	payload.Origin, payload.OperationID, payload.AuthorizationToken = input.Origin, input.OperationID, input.AuthorizationToken
	if input.ClientIP.IsValid() {
		payload.ClientIP = input.ClientIP.Unmap().String()
	}
	if input.IssueAuthorizationSeconds != 0 {
		if input.IssueAuthorizationSeconds < 1 || input.IssueAuthorizationSeconds > 300 || input.OperationID == "" || input.AuthorizationToken != "" || kind != "publishable" {
			return Decision{}, errors.New("invalid authorization request")
		}
		payload.IssueAuthorizationSeconds = &input.IssueAuthorizationSeconds
	}
	if input.RemoteIP.IsValid() {
		payload.RemoteIP = input.RemoteIP.Unmap().String()
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Decision{}, err
	}
	res, err := c.instanceCall(ctx, validatePath, body, input.SourceIP)
	if err != nil {
		var denied *HTTPError
		if errors.As(err, &denied) && denied.StatusCode == http.StatusTooManyRequests && (denied.Reason == "rate_limited" || denied.Reason == "ip_rate_limited") {
			return Decision{Reason: denied.Reason, RateLimit: denied.RateLimit, RetryAfter: denied.RetryAfter}, nil
		}
		return Decision{}, err
	}
	var decision ValidationDecision
	if json.Unmarshal(res.body, &decision) != nil || decision.Valid == nil || !keyID.MatchString(decision.Reason) ||
		*decision.Valid != (decision.Reason == "valid") || (*decision.Valid && (!uuid.MatchString(decision.KeyID) || decision.KeyKind == nil || string(*decision.KeyKind) != string(kind) || decision.ConsumerID != input.ConsumerID)) ||
		(!*decision.Valid && (decision.KeyID != "" || decision.KeyKind != nil || decision.ConsumerID != "")) {
		return Decision{}, fmt.Errorf("%w: malformed validation decision", ErrAuthentication)
	}
	issuing := input.IssueAuthorizationSeconds != 0
	token := decision.AuthorizationToken
	if (decision.Reason == "authorization_issued") != (token != "") ||
		token != "" && (!issuing || !authorizationTokenPattern.MatchString(token)) ||
		issuing && *decision.Valid {
		return Decision{}, fmt.Errorf("%w: unexpected authorization result", ErrAuthentication)
	}
	var verifiedKind string
	if decision.KeyKind != nil {
		verifiedKind = string(*decision.KeyKind)
	}
	return Decision{AuthorizationToken: decision.AuthorizationToken, KeyKind: verifiedKind, ConsumerID: decision.ConsumerID, Valid: *decision.Valid, Reason: decision.Reason, KeyID: decision.KeyID,
		RateLimit: res.rateLimit, RetryAfter: res.retryAfter}, nil
}

// LicenseConfiguration returns configuration for the current license.
func (c *Client) LicenseConfiguration(ctx context.Context) (Configuration, error) {
	return c.configuration(ctx, licenseConfigPath, []byte("{}"), netip.Addr{})
}

// APIKeyConfiguration returns configuration for an API key in the deployment.
func (c *Client) APIKeyConfiguration(ctx context.Context, key string, source netip.Addr) (Configuration, error) {
	if strings.TrimSpace(key) == "" || source.Zone() != "" {
		return Configuration{}, errors.New("invalid key configuration inputs")
	}
	body, err := json.Marshal(KeyConfigurationRequest{APIKey: key})
	if err != nil {
		return Configuration{}, err
	}
	return c.configuration(ctx, keyConfigPath, body, source)
}

func (c *Client) configuration(ctx context.Context, path string, body []byte, source netip.Addr) (Configuration, error) {
	res, err := c.instanceCall(ctx, path, body, source)
	if err != nil {
		return Configuration{}, err
	}
	var out Configuration
	if json.Unmarshal(res.body, &out) != nil || !uuid.MatchString(out.ProductID) || out.GeneratedAt.IsZero() || out.Entries == nil {
		return Configuration{}, fmt.Errorf("%w: malformed configuration snapshot", ErrAuthentication)
	}
	if (path == licenseConfigPath && (out.LicenseID != c.license.LicenseID || out.APIKeyID != "")) ||
		(path == keyConfigPath && (out.LicenseID != "" || !uuid.MatchString(out.APIKeyID))) {
		return Configuration{}, fmt.Errorf("%w: configuration is bound to another resource", ErrAuthentication)
	}
	for _, entry := range out.Entries {
		if entry.ProductID != out.ProductID || !entry.Source.Valid() || !entry.ValueType.Valid() {
			return Configuration{}, fmt.Errorf("%w: invalid configuration entry", ErrAuthentication)
		}
	}
	return out, nil
}

func (c *Client) instanceCall(ctx context.Context, path string, body []byte, source netip.Addr) (reply, error) {
	lease, err := c.EnsureLease(ctx)
	if err != nil {
		return reply{}, err
	}
	op := signedOperation{path: path, lease: lease, payload: body, forwarded: source, wantStatus: http.StatusOK}
	res, err := c.signedCall(ctx, op)
	if !leaseExpired(err) {
		return res, err
	}
	// The validator rejected the lease before it evaluated the operation.
	lease, err = c.ensureLease(ctx, lease.ID, false)
	if err != nil {
		return reply{}, err
	}
	op.lease = lease
	return c.signedCall(ctx, op)
}

func leaseExpired(err error) bool {
	var denial *HTTPError
	return errors.As(err, &denial) && denial.StatusCode == http.StatusForbidden && denial.Reason == "runtime_lease_expired"
}

// EnsureLease enrolls the replica as needed and renews its lease on schedule.
func (c *Client) EnsureLease(ctx context.Context) (Lease, error) {
	return c.ensureLease(ctx, "", false)
}

// RenewLease contacts the validator now to obtain or renew a live lease.
func (c *Client) RenewLease(ctx context.Context) (Lease, error) {
	return c.ensureLease(ctx, "", true)
}

func (c *Client) ensureLease(ctx context.Context, rejected string, force bool) (Lease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.load(ctx); err != nil {
		return Lease{}, err
	}
	now := c.now()
	lease := c.state.Lease
	next := signedOperation{path: enrollPath, purpose: runtimeauth.Enrollment, wantStatus: http.StatusCreated}
	if lease.LicenseID == c.license.LicenseID && lease.ExpiresAt.After(now) && lease.ID != rejected {
		if !force && now.Before(c.state.RenewAt) {
			return lease, nil
		}
		next = signedOperation{path: leasePath(renewPath, c.instanceID), lease: lease, payload: []byte("{}"), wantStatus: http.StatusOK}
	}
	res, err := c.signedCall(ctx, next)
	if next.purpose != runtimeauth.Enrollment && leaseExpired(err) {
		next = signedOperation{path: enrollPath, purpose: runtimeauth.Enrollment, wantStatus: http.StatusCreated}
		res, err = c.signedCall(ctx, next)
	}
	if err != nil {
		return Lease{}, err
	}
	var out LeaseResponse
	now = c.now()
	if json.Unmarshal(res.body, &out) != nil || out.Instance.ID != c.instanceID || out.Instance.LineageID != c.license.LineageID ||
		out.Instance.Thumbprint != c.thumbprint || out.Instance.PublicJWK != c.jwk || out.Instance.Status != RuntimeInstanceStatusActive ||
		!c.validBinding(out.Lease) || out.Lease.LicenseID != c.license.LicenseID || !out.Lease.ExpiresAt.After(now) ||
		(next.purpose != runtimeauth.Enrollment && out.Lease.ID != lease.ID) {
		return Lease{}, fmt.Errorf("%w: lease response does not match the deployment identity", ErrAuthentication)
	}
	state := LeaseState{Lease: out.Lease, Thumbprint: c.thumbprint, RenewAt: c.renewAt(now, out.Lease.ExpiresAt)}
	if err := c.store.Save(ctx, state); err != nil {
		return Lease{}, fmt.Errorf("%w: save lease: %w", ErrState, err)
	}
	c.state = state
	return out.Lease, nil
}

func (c *Client) load(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.loaded {
		return nil
	}
	state, err := c.store.Load(ctx)
	if err != nil {
		return fmt.Errorf("%w: load lease: %w", ErrState, err)
	}
	if state != (LeaseState{}) && (state.Thumbprint != c.thumbprint || !c.validBinding(state.Lease) ||
		state.RenewAt.IsZero() || !state.RenewAt.Before(state.Lease.ExpiresAt)) {
		return fmt.Errorf("%w: stored lease does not match the replica identity", ErrState)
	}
	c.state, c.loaded = state, true
	return nil
}

func (c *Client) validBinding(lease Lease) bool {
	return uuid.MatchString(lease.ID) && uuid.MatchString(lease.LicenseID) && lease.LineageID == c.license.LineageID &&
		lease.InstanceID == c.instanceID && !lease.IssuedAt.IsZero() && lease.ExpiresAt.After(lease.IssuedAt)
}

func (c *Client) renewAt(now, expires time.Time) time.Time {
	seed := sha256.Sum256([]byte(c.license.LineageID + "/" + c.instanceID))
	margin := 0.1 + float64(seed[0])/2550
	return expires.Add(-time.Duration(float64(expires.Sub(now)) * margin))
}

func (c *Client) enrollmentBody(nonce string) ([]byte, error) {
	challenge, err := base64url.DecodeString(nonce)
	if err != nil {
		return nil, err
	}
	proofMessage := append([]byte("ukku:runtime-instance-enrollment:v1\x00"), challenge...)
	proofMessage = append(proofMessage, c.license.LineageID...)
	proofMessage = append(proofMessage, c.license.LicenseID...)
	proofMessage = append(proofMessage, c.instanceID...)
	proofMessage = append(proofMessage, c.public...)
	proof, err := c.instance.Sign(rand.Reader, proofMessage, crypto.Hash(0))
	if err != nil {
		return nil, err
	}
	if len(proof) != ed25519.SignatureSize {
		return nil, errors.New("instance signer returned an invalid Ed25519 proof")
	}
	return json.Marshal(InstanceEnrollment{InstanceID: c.instanceID, PublicJWK: c.jwk, Thumbprint: c.thumbprint, Proof: base64url.EncodeToString(proof), Metadata: c.metadata})
}

// MaintainLease renews the lease during idle periods until a failure or cancellation.
func (c *Client) MaintainLease(ctx context.Context) error {
	for {
		if _, err := c.EnsureLease(ctx); err != nil {
			return err
		}
		c.mu.Lock()
		wait := c.state.RenewAt.Sub(c.now())
		c.mu.Unlock()
		timer := time.NewTimer(max(wait, 10*time.Millisecond))
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
}

// Release releases the current lease and clears the saved binding on success.
// Call it during shutdown after stopping maintenance and request handling.
func (c *Client) Release(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.load(ctx); err != nil {
		return err
	}
	lease := c.state.Lease
	if lease.ID == "" {
		return nil
	}
	if lease.LicenseID != c.license.LicenseID {
		return fmt.Errorf("%w: ensure a lease for the current license before releasing", ErrState)
	}
	if lease.ExpiresAt.After(c.now()) {
		res, err := c.signedCall(ctx, signedOperation{path: leasePath(releasePath, c.instanceID), lease: lease,
			payload: []byte("{}"), wantStatus: http.StatusOK})
		if err != nil && !leaseExpired(err) {
			return err
		}
		var released ReleasedLease
		if err == nil && (json.Unmarshal(res.body, &released) != nil || !released.Released) {
			return fmt.Errorf("%w: malformed lease release confirmation", ErrAuthentication)
		}
	}
	c.state = LeaseState{}
	if err := c.store.Save(ctx, c.state); err != nil {
		return fmt.Errorf("%w: clear released lease: %w", ErrState, err)
	}
	return nil
}

// CloseIdleConnections closes currently idle validator connections.
func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

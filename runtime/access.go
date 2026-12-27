package runtime

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"
)

// Access contains verified decision details. A technical error never grants access.
type Access struct {
	Allowed                                       bool
	Reason, KeyID, KeyKind, ConsumerID, RateLimit string
	RetryAfter                                    time.Duration
}

type CheckOptions struct {
	ConsumerID, Origin           string
	ClientIP, SourceIP, RemoteIP netip.Addr
}

type Authorization struct {
	APIKey, Scope, OperationID string
	Context                    CheckOptions
}
type Approval struct{ Token string }

var (
	ErrAccessDenied  = errors.New("ukku access denied")
	ErrRateLimit     = errors.New("ukku rate limit reached")
	ErrUsageLimit    = errors.New("ukku usage limit reached")
	ErrLicense       = errors.New("ukku license unavailable")
	ErrInstance      = errors.New("ukku instance unavailable")
	ErrConfiguration = errors.New("invalid ukku configuration")
	ErrConnection    = errors.New("ukku validator unavailable")
	ErrVerification  = ErrAuthentication
)

type AccessDeniedError struct{ Decision Access }

func (e *AccessDeniedError) Error() string { return "ukku access denied: " + e.Decision.Reason }
func (e *AccessDeniedError) Is(target error) bool {
	if target == ErrAccessDenied {
		return true
	}
	switch e.Decision.Reason {
	case "rate_limited", "ip_rate_limited":
		return target == ErrRateLimit
	case "usage_limit_exceeded":
		return target == ErrUsageLimit
	}
	return strings.HasPrefix(e.Decision.Reason, "license_") && target == ErrLicense
}
func classify(err, fallback error) error {
	if err == nil || errors.Is(err, ErrAuthentication) {
		return err
	}
	var failure networkFailure
	var denied *HTTPError
	switch {
	case errors.As(err, &failure):
		fallback = ErrConnection
	case errors.Is(err, ErrState):
		fallback = ErrInstance
	case errors.As(err, &denied):
		fallback = ErrInstance
		if strings.HasPrefix(denied.Reason, "license_") {
			fallback = ErrLicense
		}
	}
	return fmt.Errorf("%w: %w", fallback, err)
}
func (r *Runtime) decide(ctx context.Context, in ValidationRequest, opts []CheckOptions) (Access, string, error) {
	if err := r.ready(); err != nil {
		return Access{}, "", err
	}
	if len(opts) > 1 {
		return Access{}, "", ErrConfiguration
	}
	if len(opts) == 1 {
		o := opts[0]
		in.ConsumerID, in.Origin, in.ClientIP, in.SourceIP, in.RemoteIP = o.ConsumerID, o.Origin, o.ClientIP, o.SourceIP, o.RemoteIP
	}
	d, err := r.raw.Validate(ctx, in)
	if err != nil {
		return Access{}, "", classify(err, ErrConfiguration)
	}
	return Access{Allowed: d.Valid, Reason: d.Reason, KeyID: d.KeyID, KeyKind: d.KeyKind, ConsumerID: d.ConsumerID, RateLimit: d.RateLimit, RetryAfter: d.RetryAfter}, d.AuthorizationToken, nil
}

// Check requires a secret key. Choose the key kind on the server.
func (r *Runtime) Check(ctx context.Context, key, scope string, opts ...CheckOptions) (Access, error) {
	d, _, err := r.decide(ctx, ValidationRequest{APIKey: key, Scope: scope, KeyKind: ValidationRequestBodyKeyKindSecret}, opts)
	return d, err
}

func (r *Runtime) Require(ctx context.Context, key, scope string, opts ...CheckOptions) error {
	d, err := r.Check(ctx, key, scope, opts...)
	if err == nil && !d.Allowed {
		return &AccessDeniedError{d}
	}
	return err
}

func (r *Runtime) CheckPublic(ctx context.Context, key, scope string, opts ...CheckOptions) (Access, error) {
	d, _, err := r.decide(ctx, ValidationRequest{APIKey: key, Scope: scope, KeyKind: ValidationRequestBodyKeyKindPublishable}, opts)
	return d, err
}

func (a Authorization) request() ValidationRequest {
	return ValidationRequest{APIKey: a.APIKey, Scope: a.Scope, OperationID: a.OperationID, KeyKind: ValidationRequestBodyKeyKindPublishable}
}

// IssueAuthorization returns a token for a previously approved operation, never permission to run it.
func (r *Runtime) IssueAuthorization(ctx context.Context, a Authorization, seconds int64) (Approval, error) {
	if seconds < 1 || seconds > 300 || strings.TrimSpace(a.OperationID) == "" {
		return Approval{}, ErrConfiguration
	}
	in := a.request()
	in.IssueAuthorizationSeconds = seconds
	d, token, err := r.decide(ctx, in, []CheckOptions{a.Context})
	if err != nil {
		return Approval{}, err
	}
	if token == "" {
		return Approval{}, &AccessDeniedError{d}
	}
	return Approval{token}, nil
}

// RedeemAuthorization returns nil only for a verified positive decision.
func (r *Runtime) RedeemAuthorization(ctx context.Context, a Authorization, token string) error {
	if !authorizationTokenPattern.MatchString(token) || strings.TrimSpace(a.OperationID) == "" {
		return ErrConfiguration
	}
	in := a.request()
	in.AuthorizationToken = token
	d, _, err := r.decide(ctx, in, []CheckOptions{a.Context})
	if err == nil && !d.Allowed {
		return &AccessDeniedError{d}
	}
	return err
}

// Config reads license configuration or the effective configuration for one API key.
func (r *Runtime) Config(ctx context.Context, key ...string) (Configuration, error) {
	if err := r.ready(); err != nil {
		return Configuration{}, err
	}
	var config Configuration
	var err error
	switch len(key) {
	case 0:
		config, err = r.raw.LicenseConfiguration(ctx)
	case 1:
		config, err = r.raw.APIKeyConfiguration(ctx, key[0], netip.Addr{})
	default:
		return Configuration{}, ErrConfiguration
	}
	return config, classify(err, ErrConfiguration)
}

// Get preserves the entry's source, type, masking flags and exact JSON value.
func (c RuntimeConfiguration) Get(key string) (ConfigurationEntry, bool) {
	for _, entry := range c.Entries {
		if entry.Key == key {
			return entry, true
		}
	}
	return ConfigurationEntry{}, false
}

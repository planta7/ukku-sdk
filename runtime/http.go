package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/planta7/ukku-sdk/internal/runtimeauth"
)

// HTTPError is a verified protocol denial. Authentication failures are errors
// that match ErrAuthentication and contain no decision or retry metadata.
type HTTPError struct {
	StatusCode int
	Reason     string
	RateLimit  string
	RetryAfter time.Duration
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("ukku runtime returned HTTP %d (%s)", e.StatusCode, e.Reason)
}

type reply struct {
	body       []byte
	rateLimit  string
	retryAfter time.Duration
}

type signedOperation struct {
	path       string
	purpose    runtimeauth.Purpose
	lease      Lease
	payload    []byte
	forwarded  netip.Addr
	wantStatus int
}

func (c *Client) signedCall(ctx context.Context, operation signedOperation) (reply, error) {
	result, err := c.callOnce(ctx, operation)
	if err != nil && ctx.Err() == nil && ambiguous(err) {
		return c.callOnce(ctx, operation)
	}
	return result, err
}

type networkFailure struct{ cause error }

func (e networkFailure) Error() string { return e.cause.Error() }
func (e networkFailure) Unwrap() error { return e.cause }

func ambiguous(err error) bool {
	var failure networkFailure
	if !errors.As(err, &failure) {
		return false
	}
	var netErr net.Error
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EPIPE) || (errors.As(err, &netErr) && netErr.Timeout())
}

func (c *Client) callOnce(ctx context.Context, op signedOperation) (reply, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+op.path, nil)
	if err != nil {
		return reply{}, err
	}
	r.Header.Set(versionHeader, APIVersion)
	r.Header.Set(runtimeauth.LineageHeader, c.license.LineageID)
	r.Header.Set(runtimeauth.LicenseHeader, c.license.LicenseID)
	if op.forwarded.IsValid() {
		r.Header.Set("X-Forwarded-For", op.forwarded.Unmap().String())
	}
	body := op.payload
	var binding runtimeauth.Binding
	if op.purpose == runtimeauth.Enrollment {
		body, binding, err = runtimeauth.SignEnrollmentRequest(r, c.origin, c.license.EnrollmentKeyID, c.enrollment, c.now(), c.enrollmentBody)
	} else {
		r.Header.Set(runtimeauth.InstanceHeader, c.instanceID)
		r.Header.Set(runtimeauth.LeaseHeader, op.lease.ID)
		binding, err = runtimeauth.SignRequest(r, body, c.origin, runtimeauth.Instance, c.thumbprint, c.instance, c.now())
	}
	if err != nil {
		return reply{}, fmt.Errorf("sign runtime request: %w", err)
	}
	r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	c.route(r)
	if c.traceparent != nil {
		if parent := c.traceparent(r.Context()); parent != "" {
			r.Header.Set("Traceparent", parent)
		}
	}
	res, err := c.http.Do(r)
	if err != nil {
		return reply{}, networkFailure{err}
	}
	defer res.Body.Close()
	raw, err := bounded(res.Body, runtimeauth.MaxResponseBody)
	if errors.Is(err, errBodyTooLarge) {
		return reply{}, fmt.Errorf("%w: %w", ErrAuthentication, err)
	}
	if err != nil {
		return reply{}, networkFailure{err}
	}
	err = runtimeauth.VerifyResponseWith(binding, res.StatusCode, res.Header, raw, c.now(), func(id string) (runtimeauth.ResponseJWK, error) {
		key, ok := c.keys[id]
		if !ok {
			return key, ErrAuthentication
		}
		return key, nil
	})
	if err != nil {
		return reply{}, fmt.Errorf("%w: response verification: %w", ErrAuthentication, err)
	}
	rateLimit, retry := res.Header.Get("RateLimit"), retryAfter(res.Header.Get("Retry-After"))
	if res.StatusCode != op.wantStatus {
		var denied struct {
			Reason string `json:"reason"`
		}
		if res.StatusCode < 400 || json.Unmarshal(raw, &denied) != nil || !keyID.MatchString(denied.Reason) {
			return reply{}, fmt.Errorf("%w: unexpected signed HTTP status %d", ErrAuthentication, res.StatusCode)
		}
		return reply{}, &HTTPError{res.StatusCode, denied.Reason, rateLimit, retry}
	}
	return reply{raw, rateLimit, retry}, nil
}

func retryAfter(raw string) time.Duration {
	seconds, err := strconv.ParseUint(raw, 10, 63)
	if err != nil || seconds > uint64((1<<63-1)/time.Second) {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func (c *Client) route(req *http.Request) {
	if c.socket {
		// Unix sockets carry clear HTTP while Host and the signed logical
		// origin continue to identify the configured validator.
		req.URL.Scheme = "http"
	}
}

func responseKeys(raw []byte) (map[string]runtimeauth.ResponseJWK, error) {
	if len(raw) == 0 || len(raw) > 128<<10 {
		return nil, errors.New("configure trusted UKKU_RUNTIME_RESPONSE_JWKS")
	}
	var set RuntimeKeySet
	if json.Unmarshal(raw, &set) != nil || len(set.Keys) == 0 {
		return nil, errors.New("invalid runtime key set")
	}
	keys := make(map[string]runtimeauth.ResponseJWK, len(set.Keys))
	for _, key := range set.Keys {
		if _, duplicate := keys[key.KeyID]; duplicate || !keyID.MatchString(key.KeyID) || !decodedSize(key.X, 32) ||
			key.KeyType != "OKP" || key.Curve != "Ed25519" || key.Algorithm != "Ed25519" || key.Use != "sig" {
			return nil, errors.New("invalid runtime verification key")
		}
		keys[key.KeyID] = runtimeauth.ResponseJWK{KeyID: key.KeyID, KeyType: key.KeyType, Curve: key.Curve, X: key.X, Algorithm: key.Algorithm, Use: key.Use}
	}
	return keys, nil
}

func leasePath(pattern, id string) string { return strings.Replace(pattern, "{id}", id, 1) }

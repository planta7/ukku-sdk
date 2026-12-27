// Package control provides access to the ukku Control API.
package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const maxResponseBytes = 64 << 20

var organizationUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// TokenSource supplies the operator's bearer token for an authenticated request.
type TokenSource interface {
	Token(context.Context) (string, error)
}

// TokenSourceFunc is the function adapter for TokenSource.
type TokenSourceFunc func(context.Context) (string, error)

func (f TokenSourceFunc) Token(ctx context.Context) (string, error) { return f(ctx) }

// ResponseMetadata is populated whenever the server returns HTTP headers.
// Use a separate value for each concurrent call.
type ResponseMetadata struct {
	StatusCode int
	Header     http.Header
}

// CallOptions supplies per-request credentials, tracing and response metadata.
type CallOptions struct {
	BearerToken      string
	Traceparent      string
	Origin           string
	ResponseMetadata *ResponseMetadata
}

// HTTPError contains an unsuccessful HTTP status and the server's diagnostic fields.
type HTTPError struct {
	StatusCode int
	Header     http.Header
	Message    string
	Reason     string
	Level      APIErrorLevel
}

func (e *HTTPError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("ukku returned HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("ukku returned HTTP %d", e.StatusCode)
}

// Download holds the export representation returned by the server.
type Download[T any] struct {
	MediaType string
	JSON      *T
	CSV       []byte
}

// Client can be shared by concurrent Control API calls.
type Client struct {
	baseURL string
	http    *http.Client
	token   TokenSource
	timeout time.Duration
}

type Option func(*Client)

// WithHTTPClient configures transport, TLS and an optional session cookie jar.
// The SDK uses its own redirect policy.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) { c.http = client }
}

// Hosted connects to the hosted Control API using a fixed operator token.
func Hosted(token string) (*Client, error) {
	if !validToken(token) {
		return nil, errors.New("expected a nonblank operator token")
	}
	return NewClient("https://console.ukku.io", WithToken(token))
}

func validToken(token string) bool {
	return token != "" && !strings.ContainsAny(token, " \t\n\r")
}

// WithToken supplies a fixed bearer token. Use WithTokenSource for rotation.
func WithToken(token string) Option {
	return WithTokenSource(TokenSourceFunc(func(context.Context) (string, error) {
		if !validToken(token) {
			return "", errors.New("expected a nonblank operator token")
		}
		return token, nil
	}))
}

// WithTokenSource configures credentials when a call supplies no bearer token.
func WithTokenSource(source TokenSource) Option {
	return func(c *Client) { c.token = source }
}

// WithTimeout bounds a request including token acquisition and download.
// A zero timeout delegates cancellation to the caller's context and HTTP client.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.timeout = timeout }
}

// NewClient accepts an HTTPS API base URL or an HTTP loopback development URL.
func NewClient(baseURL string, options ...Option) (*Client, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Hostname() == "" || base.User != nil || base.RawQuery != "" ||
		base.ForceQuery || base.Fragment != "" || strings.Contains(baseURL, "#") {
		return nil, errors.New("invalid ukku Control API URL")
	}
	host := base.Hostname()
	if base.Scheme != "https" && !(base.Scheme == "http" && (strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback())) {
		return nil, errors.New("ukku Control API requires HTTPS or loopback HTTP")
	}
	client := &Client{baseURL: strings.TrimRight(base.String(), "/"), http: &http.Client{}, timeout: 10 * time.Second}
	for _, apply := range options {
		apply(client)
	}
	if client.http == nil || client.timeout < 0 {
		return nil, errors.New("invalid ukku Control client configuration")
	}
	transport := *client.http
	transport.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client.http = &transport
	return client, nil
}

func segment(value string) string {
	switch value {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	default:
		return url.PathEscape(value)
	}
}

func exchange(ctx context.Context, c *Client, method, path string, query url.Values, headers http.Header,
	body any, authenticated bool, statuses []int, options []CallOptions, accept string,
) ([]byte, string, error) {
	var opts CallOptions
	switch len(options) {
	case 0:
	case 1:
		opts = options[0]
	default:
		return nil, "", errors.New("expected at most one ukku CallOptions")
	}
	if values := headers.Values("Ukku-Organization"); len(values) != 0 && (len(values) != 1 || !organizationUUID.MatchString(values[0])) {
		return nil, "", errors.New("Ukku-Organization must be an explicit UUID")
	}
	if opts.ResponseMetadata != nil {
		*opts.ResponseMetadata = ResponseMetadata{}
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, "", fmt.Errorf("encode ukku request: %w", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, "", errors.New("invalid ukku Control request URL")
	}
	if headers != nil {
		req.Header = headers
	}
	req.Header.Set(versionHeader, APIVersion)
	req.Header.Set("Accept", accept)
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if opts.Traceparent != "" {
		req.Header.Set("Traceparent", opts.Traceparent)
	}
	if opts.Origin != "" {
		req.Header.Set("Origin", opts.Origin)
	}
	if authenticated {
		token := opts.BearerToken
		if token == "" && c.token != nil {
			token, err = c.token.Token(ctx)
			if err != nil {
				return nil, "", fmt.Errorf("get ukku operator token: %w", err)
			}
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	res, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, "", fmt.Errorf("send ukku Control request: %w", err)
	}
	defer res.Body.Close()
	if opts.ResponseMetadata != nil {
		opts.ResponseMetadata.StatusCode = res.StatusCode
		opts.ResponseMetadata.Header = res.Header.Clone()
	}
	mediaType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		failed := &HTTPError{StatusCode: res.StatusCode, Header: res.Header.Clone()}
		if mediaType == "application/json" {
			var data APIError
			if raw, err := readResponse(res.Body); err == nil && json.Unmarshal(raw, &data) == nil {
				failed.Message = data.Message
				if data.Level != nil {
					failed.Level = *data.Level
				}
				if data.Reason != nil {
					failed.Reason = *data.Reason
				}
			}
		}
		return nil, "", failed
	}
	if !slices.Contains(statuses, res.StatusCode) {
		return nil, "", fmt.Errorf("unexpected ukku response status %d", res.StatusCode)
	}
	if res.Header.Get(versionHeader) != APIVersion {
		return nil, "", errors.New("ukku response did not confirm the requested API version")
	}
	if res.StatusCode == http.StatusNoContent {
		return nil, "", nil
	}
	raw, err := readResponse(res.Body)
	return raw, mediaType, err
}

func readResponse(body io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read ukku response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return nil, errors.New("ukku response exceeds 64 MiB")
	}
	return data, nil
}

func decodeJSON[T any](raw []byte, mediaType string) (T, error) {
	var out T
	if mediaType != "application/json" {
		return out, errors.New("expected a JSON response from ukku")
	}
	if raw = bytes.TrimSpace(raw); len(raw) == 0 || raw[0] != '{' {
		return out, errors.New("expected a JSON object from ukku")
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("decode ukku response: %w", err)
	}
	return out, nil
}

func requestJSON[T any](ctx context.Context, c *Client, method, path string, query url.Values, headers http.Header,
	body any, authenticated bool, statuses []int, options []CallOptions,
) (T, error) {
	raw, media, err := exchange(ctx, c, method, path, query, headers, body, authenticated, statuses, options, "application/json")
	if err != nil {
		var zero T
		return zero, err
	}
	return decodeJSON[T](raw, media)
}

func download[T any](ctx context.Context, c *Client, method, path string, query url.Values, headers http.Header,
	body any, authenticated bool, statuses []int, options []CallOptions,
) (Download[T], error) {
	raw, media, err := exchange(ctx, c, method, path, query, headers, body, authenticated, statuses, options,
		"text/csv, application/json")
	if err != nil {
		return Download[T]{}, err
	}
	if media == "text/csv" {
		return Download[T]{MediaType: media, CSV: raw}, nil
	}
	data, err := decodeJSON[T](raw, media)
	if err != nil {
		return Download[T]{}, err
	}
	return Download[T]{MediaType: media, JSON: &data}, nil
}

func noContent(ctx context.Context, c *Client, method, path string, query url.Values, headers http.Header,
	body any, authenticated bool, statuses []int, options []CallOptions,
) error {
	_, _, err := exchange(ctx, c, method, path, query, headers, body, authenticated, statuses, options, "application/json")
	return err
}

// Resource groups keep the caller's identity fixed. Raw operations still
// support per-call bearer tokens for advanced integrations.
func boundOptions(options []CallOptions) []CallOptions {
	if len(options) != 1 || options[0].BearerToken == "" {
		return options
	}
	opts := options[0]
	opts.BearerToken = ""
	return []CallOptions{opts}
}

var strongETag = regexp.MustCompile(`^"[!#-~]+"$`)

// Revision returns the original quoted ETag. A conflict response never
// supplies the revision for the next edit without another successful read.
func (m ResponseMetadata) Revision() (StrongEntityTag, error) {
	tags := m.Header.Values("ETag")
	if m.StatusCode < 200 || m.StatusCode >= 300 || len(tags) != 1 || !strongETag.MatchString(tags[0]) {
		return "", errors.New("expected a strong ETag from the original read")
	}
	return StrongEntityTag(tags[0]), nil
}

// Approval contains only the choices the operator has explicitly made.
// A zero value requests the change with no confirmation or justification.
type Approval struct {
	Confirmed bool
	Reason    string
}

// ReviewedChange binds an edit to the revision that the operator saw.
type ReviewedChange struct {
	revision     StrongEntityTag
	confirmation *UkkuConfirm
	audit        AuditInput
}

// Change prepares the headers and body for a conditional write. It never
// performs the write, fills in confirmation or retries an approval challenge.
func (m ResponseMetadata) Change(approval Approval) (ReviewedChange, error) {
	rev, err := m.Revision()
	if err != nil {
		return ReviewedChange{}, err
	}
	c := ReviewedChange{revision: rev}
	if approval.Confirmed {
		c.confirmation = new(UkkuConfirmTrue)
	}
	if approval.Reason != "" {
		reason := strings.TrimSpace(approval.Reason)
		if reason == "" {
			return ReviewedChange{}, errors.New("expected a nonblank reason")
		}
		c.audit.Reason = &reason
	}
	return c, nil
}

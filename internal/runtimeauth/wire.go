// SPDX-License-Identifier: MIT
// Shared Go SDK component. See LICENSE.

// Package runtimeauth implements the ukku runtime HTTP signature profile.
package runtimeauth

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"github.com/planta7/ukku-sdk/internal/apiversion"
)

const (
	LineageHeader  = "Ukku-License-Lineage-Id"
	LicenseHeader  = "Ukku-License-Id"
	InstanceHeader = "Ukku-Runtime-Instance-Id"
	LeaseHeader    = "Ukku-Runtime-Lease-Id"

	requestTag    = "ukku-runtime-request-v1"
	enrollmentTag = "ukku-runtime-enrollment-v1"
	responseTag   = "ukku-runtime-response-v1"

	Lifetime  = time.Minute
	ClockSkew = 30 * time.Second
	MaxBody   = 256 << 10
)

var ErrUnauthenticated = errors.New("invalid runtime signature")

var (
	padded     = base64.StdEncoding.Strict()
	rawURL     = base64.RawURLEncoding.Strict()
	validLabel = regexp.MustCompile(`^[a-z*][a-z0-9_.*-]{0,31}$`)
	validID    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	decimal    = regexp.MustCompile(`^[1-9][0-9]{0,14}$`)
)

type Purpose uint8

const (
	Enrollment Purpose = iota + 1
	Instance
)

func (p Purpose) profile() ([]component, string, error) {
	components := []component{{name: "@method"}, {name: "@target-uri"}, {name: "content-type"}, {name: "content-digest"},
		{name: strings.ToLower(LineageHeader)}, {name: strings.ToLower(LicenseHeader)}}
	switch p {
	case Enrollment:
		return components, enrollmentTag, nil
	case Instance:
		return append(components, component{name: strings.ToLower(InstanceHeader)}, component{name: strings.ToLower(LeaseHeader)}), requestTag, nil
	default:
		return nil, "", ErrUnauthenticated
	}
}

type Origin struct{ value string }

// ParseOrigin accepts an HTTPS public origin, or an explicit loopback development
// listener. The configured origin determines the authenticated target URI.
func ParseOrigin(value string) (Origin, error) {
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Opaque != "" || (u.Path != "" && u.Path != "/") ||
		u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(value, "#") {
		return Origin{}, errors.New("invalid runtime origin")
	}
	host := strings.ToLower(u.Host)
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")) {
		return Origin{}, errors.New("runtime origin requires HTTPS")
	}
	return Origin{value: u.Scheme + "://" + host}, nil
}

type component struct {
	name    string
	request bool
}

func (c component) item() string {
	v := strconv.Quote(c.name)
	if c.request {
		v += ";req"
	}
	return v
}

type field struct {
	component
	value string
}

type parameters struct {
	created, expires                     time.Time
	nonce, keyID, tag, label, serialized string
	signature                            []byte
}

func parseSignature(h http.Header, covered []field, tag string, now time.Time) (parameters, error) {
	var p parameters
	header, err := single(h, "Signature-Input")
	if err != nil || len(header) > 4096 {
		return p, ErrUnauthenticated
	}
	label, input, ok := strings.Cut(header, "=")
	if !ok || !validLabel.MatchString(label) {
		return p, ErrUnauthenticated
	}
	list, suffix, ok := strings.Cut(input, ")")
	if !ok || list+")" != componentList(covered) {
		return p, ErrUnauthenticated
	}

	seen := map[string]bool{}
	for _, part := range strings.Split(strings.TrimPrefix(suffix, ";"), ";") {
		k, v, ok := strings.Cut(part, "=")
		if !ok || seen[k] {
			return p, ErrUnauthenticated
		}
		seen[k] = true
		switch k {
		case "created", "expires":
			if !decimal.MatchString(v) {
				return p, ErrUnauthenticated
			}
			unix, _ := strconv.ParseInt(v, 10, 64)
			if k == "created" {
				p.created = time.Unix(unix, 0)
			} else {
				p.expires = time.Unix(unix, 0)
			}
		case "keyid", "tag", "alg", "nonce":
			if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
				return p, ErrUnauthenticated
			}
			v = v[1 : len(v)-1]
			switch k {
			case "keyid":
				if !validID.MatchString(v) {
					return p, ErrUnauthenticated
				}
				p.keyID = v
			case "tag":
				if v != tag {
					return p, ErrUnauthenticated
				}
				p.tag = v
			case "alg":
				if v != "ed25519" {
					return p, ErrUnauthenticated
				}
			case "nonce":
				raw, err := rawURL.DecodeString(v)
				if err != nil || len(raw) != 32 || rawURL.EncodeToString(raw) != v {
					return p, ErrUnauthenticated
				}
				p.nonce = v
			}
		default:
			return p, ErrUnauthenticated
		}
	}

	if !strings.HasPrefix(suffix, ";") || len(seen) != 6 || !p.expires.Equal(p.created.Add(Lifetime)) ||
		p.created.After(now.Add(ClockSkew)) || !p.expires.After(now) {
		return p, ErrUnauthenticated
	}

	sig, err := single(h, "Signature")
	prefix := label + "=:"
	if err != nil || len(sig) != len(prefix)+base64.StdEncoding.EncodedLen(ed25519.SignatureSize)+1 || !strings.HasPrefix(sig, prefix) || !strings.HasSuffix(sig, ":") {
		return p, ErrUnauthenticated
	}
	encoded := sig[len(prefix) : len(sig)-1]
	p.signature, err = padded.DecodeString(encoded)
	if err != nil || len(p.signature) != ed25519.SignatureSize || padded.EncodeToString(p.signature) != encoded {
		return p, ErrUnauthenticated
	}
	p.label, p.serialized = label, input
	return p, nil
}

func single(h http.Header, name string) (string, error) {
	var values []string
	for k, vs := range h {
		if strings.EqualFold(k, name) {
			values = append(values, vs...)
		}
	}
	if len(values) != 1 || values[0] == "" || strings.TrimSpace(values[0]) != values[0] || strings.ContainsAny(values[0], "\r\n\x00") {
		return "", ErrUnauthenticated
	}
	return values[0], nil
}

func digest(body []byte) string {
	hash := sha256.Sum256(body)
	return "sha-256=:" + padded.EncodeToString(hash[:]) + ":"
}

func componentList(fields []field) string {
	var items []string
	for _, f := range fields {
		items = append(items, f.item())
	}
	return "(" + strings.Join(items, " ") + ")"
}

func signatureBase(fields []field, serialized string) []byte {
	var b strings.Builder
	for _, f := range fields {
		b.WriteString(f.item())
		b.WriteString(": ")
		b.WriteString(f.value)
		b.WriteByte('\n')
	}
	b.WriteString(`"@signature-params": `)
	b.WriteString(serialized)
	return []byte(b.String())
}

func sign(h http.Header, fields []field, keyID, tag, nonce string, now time.Time, key crypto.Signer) error {
	created := now.Unix()
	params := fmt.Sprintf(`%s;created=%d;expires=%d;nonce="%s";keyid="%s";alg="ed25519";tag="%s"`,
		componentList(fields), created, created+int64(Lifetime/time.Second), nonce, keyID, tag)
	sig, err := key.Sign(rand.Reader, signatureBase(fields, params), crypto.Hash(0))
	if err != nil {
		return err
	}
	if len(sig) != ed25519.SignatureSize {
		return ErrUnauthenticated
	}
	h.Set("Signature-Input", "sig1="+params)
	h.Set("Signature", "sig1=:"+padded.EncodeToString(sig)+":")
	return nil
}

func requestFields(r *http.Request, body []byte, origin Origin, purpose Purpose) ([]field, string, error) {
	components, tag, err := purpose.profile()
	if err != nil || origin.value == "" || r.URL == nil || r.Method != http.MethodPost || len(body) > MaxBody || hasHeader(r.Header, "Content-Encoding") ||
		r.URL.Opaque != "" || r.URL.Fragment != "" {
		return nil, "", ErrUnauthenticated
	}

	path := r.URL.RequestURI()
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") ||
		(r.RequestURI != "" && r.RequestURI != path) || strings.ContainsAny(path, "\r\n\x00#") {
		return nil, "", ErrUnauthenticated
	}
	if purpose == Enrollment {
		for _, k := range []string{InstanceHeader, LeaseHeader} {
			if hasHeader(r.Header, k) {
				return nil, "", ErrUnauthenticated
			}
		}
	}

	if hasHeader(r.Header, apiversion.Header) {
		components = append(components, component{name: strings.ToLower(apiversion.Header)})
	}
	fields := make([]field, 0, len(components))
	for _, c := range components {
		var v string
		switch c.name {
		case "@method":
			v = r.Method
		case "@target-uri":
			v = origin.value + path
		default:
			v, err = single(r.Header, c.name)
			if err != nil {
				return nil, "", err
			}
		}
		switch c.name {
		case "content-type":
			if v != "application/json" {
				return nil, "", ErrUnauthenticated
			}
		case "content-digest":
			if v != digest(body) {
				return nil, "", ErrUnauthenticated
			}
		case strings.ToLower(apiversion.Header):
			if !apiversion.Valid(v) {
				return nil, "", ErrUnauthenticated
			}
		case strings.ToLower(LineageHeader), strings.ToLower(LicenseHeader), strings.ToLower(InstanceHeader), strings.ToLower(LeaseHeader):
			if !validID.MatchString(v) {
				return nil, "", ErrUnauthenticated
			}
		}
		fields = append(fields, field{component: c, value: v})
	}
	return fields, tag, nil
}

func hasHeader(h http.Header, name string) bool {
	for key := range h {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}

// SPDX-License-Identifier: MIT
// Shared Go SDK component. See LICENSE.

package runtimeauth

import (
	"crypto/ed25519"
	"net/http"
	"strconv"
	"strings"
	"time"
	"github.com/planta7/ukku-sdk/internal/apiversion"
)

const MaxResponseBody = 4 << 20

type ResponseJWK struct {
	KeyID     string `json:"kid"`
	KeyType   string `json:"kty"`
	Curve     string `json:"crv"`
	X         string `json:"x"`
	Algorithm string `json:"alg"`
	Use       string `json:"use"`
}

// VerifyResponse binds the decision to one signed request before any JSON is
// consumed. The application supplies the expected purpose-specific public key.
func VerifyResponse(binding Binding, status int, h http.Header, body []byte, key ResponseJWK, now time.Time) error {
	return VerifyResponseWith(binding, status, h, body, now, func(string) (ResponseJWK, error) { return key, nil })
}

// VerifyResponseWith resolves a verification key after checking the response
// structure, signed fields and request nonce.
func VerifyResponseWith(binding Binding, status int, h http.Header, body []byte, now time.Time, keyFor func(string) (ResponseJWK, error)) error {
	fields, err := responseFields(binding, status, h, body)
	if err != nil {
		return err
	}
	p, err := parseSignature(h, fields, responseTag, now)
	if err != nil || p.nonce != binding.nonce {
		return ErrUnauthenticated
	}
	key, err := keyFor(p.keyID)
	if err != nil {
		return err
	}
	if key.KeyType != "OKP" || key.Curve != "Ed25519" || key.Algorithm != "Ed25519" || key.Use != "sig" {
		return ErrUnauthenticated
	}
	raw, err := rawURL.DecodeString(key.X)
	if err != nil || len(raw) != ed25519.PublicKeySize || rawURL.EncodeToString(raw) != key.X {
		return ErrUnauthenticated
	}
	if p.keyID != key.KeyID ||
		!ed25519.Verify(ed25519.PublicKey(raw), signatureBase(fields, p.serialized), p.signature) {
		return ErrUnauthenticated
	}
	return nil
}

func responseFields(binding Binding, status int, h http.Header, body []byte) ([]field, error) {
	if len(binding.required) == 0 || len(body) > MaxResponseBody || hasHeader(h, "Content-Encoding") || status < 200 || status > 599 {
		return nil, ErrUnauthenticated
	}
	fields := []field{{component: component{name: "@status"}, value: strconv.Itoa(status)}}
	for _, name := range []string{"content-type", "content-digest", "cache-control", strings.ToLower(apiversion.Header), "ratelimit", "ratelimit-policy", "retry-after"} {
		if !hasHeader(h, name) && (name == strings.ToLower(apiversion.Header) || name == "ratelimit" || name == "ratelimit-policy" || name == "retry-after") {
			continue
		}
		v, err := single(h, name)
		if err != nil {
			return nil, err
		}
		switch name {
		case "content-type":
			if v != "application/json" {
				return nil, ErrUnauthenticated
			}
		case "content-digest":
			if v != digest(body) {
				return nil, ErrUnauthenticated
			}
		case strings.ToLower(apiversion.Header):
			if !apiversion.Valid(v) {
				return nil, ErrUnauthenticated
			}
		case "cache-control":
			if v != "no-store" {
				return nil, ErrUnauthenticated
			}
		}
		fields = append(fields, field{component: component{name: name}, value: v})
	}
	for _, f := range binding.required {
		if f.name == strings.ToLower(apiversion.Header) && h.Get(apiversion.Header) != f.value {
			return nil, ErrUnauthenticated
		}
		f.request = true
		fields = append(fields, f)
	}
	return fields, nil
}

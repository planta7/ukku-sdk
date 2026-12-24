// SPDX-License-Identifier: MIT
// Shared Go SDK component. See LICENSE.

package runtimeauth

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"strings"
	"time"
)

type Binding struct {
	required []field
	nonce    string
}

func (b Binding) Nonce() string { return b.nonce }

// SignRequest attaches a new proof to a runtime request and returns its
// binding for subsequent response verification. The caller sends body unchanged.
func SignRequest(r *http.Request, body []byte, origin Origin, purpose Purpose, keyID string, key crypto.Signer, now time.Time) (Binding, error) {
	var nonce [32]byte
	rand.Read(nonce[:])
	return signRequest(r, body, origin, purpose, keyID, key, now, rawURL.EncodeToString(nonce[:]))
}

// SignEnrollmentRequest gives a client the HTTP nonce before encoding the
// separate instance proof. Both proofs are then bound to the same nonce.
func SignEnrollmentRequest(r *http.Request, origin Origin, keyID string, key crypto.Signer, now time.Time, build func(string) ([]byte, error)) ([]byte, Binding, error) {
	var raw [32]byte
	rand.Read(raw[:])
	nonce := rawURL.EncodeToString(raw[:])
	body, err := build(nonce)
	if err != nil {
		return nil, Binding{}, err
	}
	b, err := signRequest(r, body, origin, Enrollment, keyID, key, now, nonce)
	return body, b, err
}

func signRequest(r *http.Request, body []byte, origin Origin, purpose Purpose, keyID string, key crypto.Signer, now time.Time, nonce string) (Binding, error) {
	if !validID.MatchString(keyID) || key == nil {
		return Binding{}, ErrUnauthenticated
	}
	if private, ok := key.(ed25519.PrivateKey); ok && len(private) != ed25519.PrivateKeySize {
		return Binding{}, ErrUnauthenticated
	}
	if r.URL == nil || r.URL.User != nil || (r.URL.IsAbs() && origin.value != r.URL.Scheme+"://"+strings.ToLower(r.URL.Host)) {
		return Binding{}, ErrUnauthenticated
	}
	if r.Header == nil {
		r.Header = make(http.Header)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Content-Digest", digest(body))
	fields, tag, err := requestFields(r, body, origin, purpose)
	if err != nil {
		return Binding{}, err
	}
	b := Binding{required: fields, nonce: nonce}
	if err := sign(r.Header, fields, keyID, tag, b.nonce, now, key); err != nil {
		return Binding{}, err
	}
	return b, nil
}

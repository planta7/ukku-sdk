// SPDX-License-Identifier: MIT
// Shared Go SDK component. See LICENSE.

// Package keymeta validates descriptive string metadata for managed credentials.
package keymeta

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var validKey = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
var ErrInvalid = errors.New("invalid credential metadata")

func Normalize(input map[string]string) (map[string]string, error) {
	if len(input) > 50 {
		return nil, ErrInvalid
	}
	values := make(map[string]string, len(input))
	for k, v := range input {
		k = strings.TrimSpace(k)
		if _, exists := values[k]; exists || !validKey.MatchString(k) || len(v) > 1024 || strings.ContainsRune(v, 0) {
			return nil, ErrInvalid
		}
		values[k] = v
	}
	var encoded bytes.Buffer
	enc := json.NewEncoder(&encoded)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(values); err != nil || encoded.Len() > 8193 {
		return nil, ErrInvalid
	}
	return values, nil
}

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

func TestInventory(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keys     []string
		decision ukku.Decision
		err      error
		status   int
	}{
		{"allowed", []string{"Bearer test"}, ukku.Decision{Valid: true}, nil, 200},
		{"publishable key with inventory scope", []string{"Bearer test"}, ukku.Decision{Reason: "key_kind_mismatch"}, nil, 403},
		{"expired snapshot", []string{"Bearer test"}, ukku.Decision{Reason: "snapshot_expired"}, nil, 403},
		{"malformed", []string{"Bearer one two"}, ukku.Decision{}, nil, 401},
		{"missing", nil, ukku.Decision{}, nil, 401},
		{"duplicate", []string{"Bearer test", "Bearer other"}, ukku.Decision{}, nil, 401},
		{"HTTP 200 with wrong scope", []string{"Bearer test"}, ukku.Decision{Reason: "wrong_scope"}, nil, 403},
		{"limited", []string{"Bearer test"}, ukku.Decision{Reason: "rate_limited", RateLimit: "remaining=0", RetryAfter: 3 * time.Second}, nil, 429},
		{"unavailable", []string{"Bearer test"}, ukku.Decision{Valid: true}, context.DeadlineExceeded, 503},
		{"failed lease", []string{"Bearer test"}, ukku.Decision{}, errors.New("lease expired"), 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checks, reads := 0, 0
			handler := routes(func(ctx context.Context, req ukku.ValidationRequest) (ukku.Decision, error) {
				checks++
				if req.APIKey != "test" || req.Scope != "inventory:read" || req.KeyKind != "secret" {
					t.Fatal("unexpected validation request")
				}
				return tc.decision, tc.err
			}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reads++; listInventory(w, r) }))
			req := httptest.NewRequest("GET", "/inventory?scope=reports:read", nil)
			for _, key := range tc.keys {
				req.Header.Add("Authorization", key)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			wantChecks, wantReads := 1, 0
			if tc.status == 401 {
				wantChecks = 0
			}
			if tc.status == 200 {
				wantReads = 1
			}
			if w.Code != tc.status || checks != wantChecks || reads != wantReads {
				t.Fatalf("status %d, checks %d, reads %d", w.Code, checks, reads)
			}
			if tc.status == 429 && (w.Header().Get("Retry-After") != "3" || w.Header().Get("RateLimit") != "remaining=0") {
				t.Fatal("missing rate headers")
			}
		})
	}
}

func TestCatalog(t *testing.T) {
	for _, tc := range []struct {
		origin, address, reason string
		status                  int
	}{
		{"https://shop.example", "192.0.2.1", "", 200},
		{"", "192.0.2.1", "origin_denied", 403},
		{"https://other.example", "192.0.2.2", "origin_denied", 403},
		{"https://shop.example", "192.0.2.2", "ip_rate_limited", 429},
		{"https://shop.example", "192.0.2.1", "usage_limit_exceeded", 403},
	} {
		handler := routes(func(_ context.Context, req ukku.ValidationRequest) (ukku.Decision, error) {
			if req.KeyKind != "publishable" || req.Scope != "catalog:read" || req.APIKey != "example" ||
				req.Origin != tc.origin || req.ClientIP.String() != tc.address {
				t.Fatal("incorrect catalog policy or request context")
			}
			return ukku.Decision{Valid: tc.reason == "", Reason: tc.reason}, nil
		}, nil)
		req := httptest.NewRequest("GET", "/catalog?scope=inventory:read", nil)
		req.Header.Set("Authorization", "Bearer example")
		req.Header.Set("X-Forwarded-For", "192.0.2.99")
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		req.RemoteAddr = tc.address + ":1234"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status || (tc.status == 200) != (w.Body.String() == `{"items":[{"sku":"A100"}]}`) {
			t.Errorf("catalog response: %d %q", w.Code, w.Body)
		}
	}
}

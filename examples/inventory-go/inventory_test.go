package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

type fakeChecks struct {
	t            *testing.T
	calls, usage int
	peers        []netip.Addr
}

func (c *fakeChecks) Check(_ context.Context, key, scope string, _ ...ukku.CheckOptions) (ukku.Access, error) {
	c.calls++
	if scope != "inventory:read" {
		c.t.Fatal("incorrect inventory scope")
	}
	switch key {
	case "stock":
		c.usage++
		return ukku.Access{Allowed: true}, nil
	case "lease", "unavailable":
		return ukku.Access{}, errors.New("validation failed")
	case "limited":
		return ukku.Access{Reason: "rate_limited", RetryAfter: 1500 * time.Millisecond}, nil
	default:
		return ukku.Access{Allowed: false}, nil
	}
}

func (c *fakeChecks) CheckPublic(_ context.Context, key, scope string, options ...ukku.CheckOptions) (ukku.Access, error) {
	c.calls++
	if scope != "catalog:read" || len(options) != 1 {
		c.t.Fatal("incorrect catalog scope or context")
	}
	opts := options[0]
	c.peers = append(c.peers, opts.ClientIP)
	if opts.Origin == "https://shop.example" {
		switch key {
		case "catalog":
			c.usage++
			return ukku.Access{Allowed: true}, nil
		case "exhausted":
			return ukku.Access{Reason: "rate_limited"}, nil
		case "ip-limit":
			return ukku.Access{Reason: "ip_rate_limited", RetryAfter: 30 * time.Second}, nil
		}
	}
	return ukku.Access{Allowed: false}, nil
}

func TestInventory(t *testing.T) {
	for _, test := range []struct {
		path, key, origin string
		status            int
		retry             string
	}{
		{"/inventory", "", "", 401, ""},
		{"/inventory", "stock", "", 200, ""},
		{"/inventory", "publishable-same-scope", "", 403, ""},
		{"/inventory", "wrong-scope", "", 403, ""},
		{"/inventory", "limited", "", 429, "2"},
		{"/inventory", "lease", "", 503, ""},
		{"/inventory", "unavailable", "", 503, ""},
		{"/catalog", "catalog", "https://shop.example", 200, ""},
		{"/catalog", "catalog", "", 403, ""},
		{"/catalog", "catalog", "https://other.example", 403, ""},
		{"/catalog", "exhausted", "https://shop.example", 429, ""},
		{"/catalog", "ip-limit", "https://shop.example", 429, "30"},
		{"/exports", "stock", "", 404, ""},
	} {
		t.Run(test.path+"/"+test.key, func(t *testing.T) {
			client := &fakeChecks{t: t}
			r := httptest.NewRequest("GET", test.path+"?scope=ignored", nil)
			if test.key != "" {
				r.Header.Set("Authorization", "Bearer "+test.key)
			}
			if test.origin != "" {
				r.Header.Set("Origin", test.origin)
			}
			w := httptest.NewRecorder()
			inventory(client).ServeHTTP(w, r)
			if w.Code != test.status || w.Header().Get("Retry-After") != test.retry {
				t.Fatal(w.Code, w.Header())
			}
			body := w.Body.String()
			if test.status != 200 {
				if client.usage != 0 || strings.Contains(body, "A100") {
					t.Fatal("data or usage on denial")
				}
				if test.status == 401 && client.calls != 0 {
					t.Fatal("checked without a key")
				}
			} else if client.usage != 1 || !strings.Contains(body, "A100") || strings.Contains(body, "quantity") != (test.path == "/inventory") {
				t.Fatal("incorrect authorized response")
			}
		})
	}
}

func TestSingleBearer(t *testing.T) {
	client := &fakeChecks{t: t}
	for _, values := range [][]string{{"Basic stock"}, {"Bearer stock", "Bearer stock"}, {"Bearer stock,catalog"}, {"Bearer "}, {"Bearer stock extra"}} {
		r := httptest.NewRequest(http.MethodGet, "/inventory", nil)
		r.Header["Authorization"] = values
		w := httptest.NewRecorder()
		inventory(client).ServeHTTP(w, r)
		if w.Code != 401 || client.calls != 0 {
			t.Fatal("expected one Bearer header")
		}
	}
}

func TestPeerAddress(t *testing.T) {
	client := &fakeChecks{t: t}
	for _, peer := range []string{"192.0.2.1", "192.0.2.2"} {
		r := httptest.NewRequest("GET", "/catalog", nil)
		r.Header.Set("Authorization", "Bearer catalog")
		r.Header.Set("Origin", "https://shop.example")
		r.Header.Set("X-Forwarded-For", "192.0.2.3")
		r.RemoteAddr = peer + ":1234"
		inventory(client).ServeHTTP(httptest.NewRecorder(), r)
		if client.peers[len(client.peers)-1].String() != peer {
			t.Fatal("wrong client address")
		}
	}
}

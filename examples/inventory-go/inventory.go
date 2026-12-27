package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

type checker interface {
	Check(context.Context, string, string, ...ukku.CheckOptions) (ukku.Access, error)
	CheckPublic(context.Context, string, string, ...ukku.CheckOptions) (ukku.Access, error)
}

func bearer(h http.Header) string {
	headers := h.Values("Authorization")
	if len(headers) != 1 {
		return ""
	}
	scheme, key, _ := strings.Cut(headers[0], " ")
	if !strings.EqualFold(scheme, "Bearer") || strings.ContainsAny(key, " \t\r\n,") {
		return ""
	}
	return key
}

func checkStock(ctx context.Context, client checker, key string) (ukku.Access, error) {
	return client.Check(ctx, key, "inventory:read")
}

func checkCatalog(ctx context.Context, client checker, key, origin string, ip netip.Addr) (ukku.Access, error) {
	return client.CheckPublic(ctx, key, "catalog:read", ukku.CheckOptions{
		Origin: origin, ClientIP: ip,
	})
}

func inventory(client checker) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		catalog := r.URL.Path == "/catalog"
		if !catalog && r.URL.Path != "/inventory" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		key := bearer(r.Header)
		if key == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		var access ukku.Access
		var err error
		if catalog {
			peer, parseErr := netip.ParseAddrPort(r.RemoteAddr)
			if parseErr != nil || len(r.Header.Values("Origin")) > 1 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			access, err = checkCatalog(r.Context(), client, key, r.Header.Get("Origin"), peer.Addr())
		} else {
			access, err = checkStock(r.Context(), client, key)
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if !access.Allowed {
			if access.Reason == "rate_limited" || access.Reason == "ip_rate_limited" {
				if access.RetryAfter > 0 {
					seconds := math.Ceil(float64(access.RetryAfter) / float64(time.Second))
					w.Header().Set("Retry-After", strconv.Itoa(int(seconds)))
				}
				w.WriteHeader(http.StatusTooManyRequests)
			} else {
				w.WriteHeader(http.StatusForbidden)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if catalog {
			json.NewEncoder(w).Encode(map[string][]string{"products": {"A100"}})
		} else {
			json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"sku": "A100", "quantity": 12}}})
		}
	})
}

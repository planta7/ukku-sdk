package main

import (
	"context"
	"net/http"
	"net/netip"
	"regexp"
	"strconv"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

var bearer = regexp.MustCompile(`^(?i:Bearer) +([A-Za-z0-9._~+/-]+=*)$`)

type validateFunc func(context.Context, ukku.ValidationRequest) (ukku.Decision, error)

func routes(validate validateFunc, inventory http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /inventory", protect(validate, "secret", "inventory:read", inventory))
	mux.Handle("GET /catalog", protect(validate, "publishable", "catalog:read", http.HandlerFunc(listCatalog)))
	return mux
}

func protect(validate validateFunc, kind ukku.ValidationRequestBodyKeyKind, scope string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		keys := r.Header.Values("Authorization")
		var match []string
		if len(keys) == 1 {
			match = bearer.FindStringSubmatch(keys[0])
		}
		if match == nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "A single API key is required", http.StatusUnauthorized)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		request := ukku.ValidationRequest{APIKey: match[1], KeyKind: kind, Scope: scope}
		if kind == "publishable" {
			peer, err := netip.ParseAddrPort(r.RemoteAddr)
			if err != nil || len(r.Header.Values("Origin")) > 1 {
				http.Error(w, "Invalid client address or origin", http.StatusBadRequest)
				return
			}
			request.Origin = r.Header.Get("Origin")
			request.ClientIP = peer.Addr().Unmap()
		}
		decision, err := validate(ctx, request)
		if err != nil || ctx.Err() != nil {
			http.Error(w, "Authorization unavailable", http.StatusServiceUnavailable)
			return
		}
		if decision.RateLimit != "" {
			w.Header().Set("RateLimit", decision.RateLimit)
		}
		if !decision.Valid {
			if decision.Reason == "rate_limited" || decision.Reason == "ip_rate_limited" {
				if decision.RetryAfter > 0 {
					seconds := 1 + (decision.RetryAfter-1)/time.Second
					w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
				}
				http.Error(w, "Rate limit reached", http.StatusTooManyRequests)
				return
			}
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func listInventory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"items":[{"sku":"A100","quantity":12}]}`))
}

func listCatalog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"items":[{"sku":"A100"}]}`))
}

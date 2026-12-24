package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

type ApprovedExport struct {
	ID, OwnerID, ConsumerID string
}

type ExportApp interface {
	Authenticate(*http.Request) string
	ApprovedExport(userID string) (ApprovedExport, bool)
	EnqueueOnce(operationID string) error
}

func singleHeader(r *http.Request, name string) string {
	if values := r.Header.Values(name); len(values) == 1 {
		return values[0]
	}
	return ""
}

func exportHandler(validate validateFunc, app ExportApp) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		issuing := r.URL.Path == "/exports/authorize"
		if r.Method != http.MethodPost || (!issuing && r.URL.Path != "/exports") {
			w.WriteHeader(404)
			return
		}
		user := app.Authenticate(r)
		key := singleHeader(r, "X-API-Key")
		if user == "" || key == "" {
			w.WriteHeader(401)
			return
		}
		job, ok := app.ApprovedExport(user)
		origin := singleHeader(r, "Origin")
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if !ok || job.ID == "" || job.OwnerID != user || job.ConsumerID == "" ||
			origin == "" || origin == "null" || err != nil {
			w.WriteHeader(403)
			return
		}

		input := ukku.ValidationRequest{
			APIKey: key, KeyKind: "publishable", Scope: "exports:create",
			Origin: origin, ClientIP: peer.Addr().Unmap(),
			ConsumerID: job.ConsumerID, OperationID: job.ID,
		}
		if issuing {
			input.IssueAuthorizationSeconds = 60
		} else {
			input.AuthorizationToken = singleHeader(r, "X-Export-Token")
			if input.AuthorizationToken == "" {
				w.WriteHeader(403)
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		decision, err := validate(ctx, input)
		switch {
		case err != nil || ctx.Err() != nil:
			w.WriteHeader(503)
		case decision.Reason == "rate_limited" || decision.Reason == "ip_rate_limited":
			if decision.RetryAfter > 0 {
				seconds := 1 + (decision.RetryAfter-1)/time.Second
				w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
			}
			w.WriteHeader(429)
		case issuing:
			if decision.Valid || decision.Reason != "authorization_issued" || decision.AuthorizationToken == "" {
				w.WriteHeader(403)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"token": decision.AuthorizationToken})
		case !decision.Valid:
			w.WriteHeader(403)
		case app.EnqueueOnce(job.ID) != nil:
			w.WriteHeader(503)
		default:
			w.WriteHeader(202)
		}
	})
}

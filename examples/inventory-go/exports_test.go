package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

type exportApp struct {
	user   string
	job    ApprovedExport
	queued []string
}

func (a *exportApp) Authenticate(*http.Request) string            { return a.user }
func (a *exportApp) ApprovedExport(string) (ApprovedExport, bool) { return a.job, true }
func (a *exportApp) EnqueueOnce(id string) error {
	a.queued = append(a.queued, id)
	return nil
}

func TestExport(t *testing.T) {
	app := &exportApp{job: ApprovedExport{"export-1", "owner", "store"}}
	now, calls := 0, 0
	var approvedID string
	var expires int
	handler := exportHandler(func(_ context.Context, req ukku.ValidationRequest) (ukku.Decision, error) {
		calls++
		if req.APIKey != "example" || req.Scope != "exports:create" || req.KeyKind != "publishable" ||
			req.ConsumerID != "store" || req.OperationID != app.job.ID {
			t.Fatal("unexpected export request")
		}
		if req.Origin != "https://shop.example" {
			return ukku.Decision{Reason: "origin_denied"}, nil
		}
		if req.ClientIP.String() == "192.0.2.2" {
			return ukku.Decision{Reason: "ip_rate_limited", RetryAfter: 2 * time.Second}, nil
		}
		if req.ClientIP.String() != "192.0.2.1" {
			t.Fatal("wrong client address")
		}
		if req.IssueAuthorizationSeconds != 0 {
			if req.IssueAuthorizationSeconds != 60 || req.AuthorizationToken != "" {
				t.Fatal("invalid issuance")
			}
			approvedID, expires = req.OperationID, now+60
			return ukku.Decision{Reason: "authorization_issued", AuthorizationToken: "sample"}, nil
		}
		if req.AuthorizationToken == "timeout" {
			return ukku.Decision{Valid: true}, context.DeadlineExceeded
		}
		if req.AuthorizationToken != "sample" || req.OperationID != approvedID || now >= expires {
			return ukku.Decision{Reason: "authorization_invalid"}, nil
		}
		approvedID = ""
		return ukku.Decision{Valid: true, Reason: "valid"}, nil
	}, app)

	origin, peer := "https://shop.example", "192.0.2.1:1234"
	send := func(path, token string, status int) {
		t.Helper()
		req := httptest.NewRequest("POST", path, nil)
		req.RemoteAddr = peer
		req.Header.Set("X-Forwarded-For", "192.0.2.99")
		req.Header.Set("X-API-Key", "example")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if token != "" {
			req.Header.Set("X-Export-Token", token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s returned %d, want %d", path, w.Code, status)
		}
		if status == 200 {
			var reply struct{ Token string }
			if json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Token != "sample" {
				t.Fatal("missing token")
			}
		} else if w.Body.Len() != 0 {
			t.Fatal("unexpected body")
		}
		if status == 429 && w.Header().Get("Retry-After") != "2" {
			t.Fatal("missing retry interval")
		}
	}
	const approve, start = "/exports/authorize", "/exports"
	send(approve, "", 401)
	app.user = "other"
	send(approve, "", 403)
	app.user, origin = "owner", ""
	send(approve, "", 403)
	origin = "https://shop.example"
	send(start, "", 403)
	if calls != 0 {
		t.Fatal("validation before access checks")
	}
	origin = "https://other.example"
	send(approve, "", 403)
	origin, peer = "https://shop.example", "192.0.2.2:1234"
	send(approve, "", 429)
	peer = "192.0.2.1:1234"
	send(approve, "", 200)
	now += 60
	send(start, "sample", 403)
	send(approve, "", 200)
	app.job.ID = "export-2"
	send(start, "sample", 403)
	app.job.ID, app.user = "export-1", "other"
	send(start, "sample", 403)
	app.user = "owner"
	send(start, "timeout", 503)
	if len(app.queued) != 0 {
		t.Fatal("premature export")
	}
	send(start, "sample", 202)
	send(start, "sample", 403)
	if len(app.queued) != 1 || app.queued[0] != "export-1" {
		t.Fatal("expected one export")
	}
}

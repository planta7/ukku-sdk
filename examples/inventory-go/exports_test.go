package main

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

type fakeAuthorizer struct {
	issued                         ukku.Authorization
	failure                        error
	empty, expired                 bool
	issueCalls, redeemCalls, usage int
	entered, release               chan struct{}
}

func (c *fakeAuthorizer) IssueAuthorization(_ context.Context, a ukku.Authorization, seconds int64) (ukku.Approval, error) {
	c.issueCalls++
	if seconds != 60 || a.Scope != "exports:create" || a.APIKey != "storefront" || a.Context.Origin != "https://shop.example" ||
		a.Context.ClientIP.String() != "192.0.2.1" || a.Context.ConsumerID != "customer" {
		return ukku.Approval{}, ukku.ErrAccessDenied
	}
	if c.failure != nil || c.empty {
		return ukku.Approval{}, c.failure
	}
	c.issued = a
	return ukku.Approval{Token: "sample"}, nil
}
func (c *fakeAuthorizer) RedeemAuthorization(_ context.Context, a ukku.Authorization, token string) error {
	c.redeemCalls++
	if c.entered != nil {
		close(c.entered)
		<-c.release
	}
	if c.failure != nil {
		return c.failure
	}
	if c.expired || token != "sample" || a.OperationID != c.issued.OperationID || a.Scope != c.issued.Scope ||
		a.APIKey != c.issued.APIKey || a.Context.Origin != c.issued.Context.Origin ||
		a.Context.ClientIP != c.issued.Context.ClientIP || a.Context.ConsumerID != c.issued.Context.ConsumerID {
		return ukku.ErrAccessDenied
	}
	c.usage++
	return nil
}

func fixture() (*Exports, *fakeAuthorizer, ExportRequest) {
	client := &fakeAuthorizer{}
	service := NewExports(client)
	owner := Session{"alice", "customer"}
	skus := []string{"A100"}
	id := service.Save(owner, skus)
	skus[0] = "changed"
	return service, client, ExportRequest{owner, id, "storefront", "https://shop.example", netip.MustParseAddr("192.0.2.1")}
}

func TestSingleExport(t *testing.T) {
	s, c, r := fixture()
	ctx := t.Context()
	issued := s.Authorize(ctx, r)
	record := s.records[r.ID]
	if issued.Status != 200 || issued.Token == "" || issued.CacheControl != "no-store" || record.queued || c.usage != 0 || c.issued.OperationID != r.ID {
		t.Fatal("invalid issue")
	}
	second := r
	second.ID = s.Save(r.Session, []string{"B200"})
	if s.Authorize(ctx, second).Status != 429 || c.issueCalls != 1 {
		t.Fatal("missing per-user limit")
	}
	c.entered = make(chan struct{})
	c.release = make(chan struct{})
	result := make(chan ExportReply)
	go func() { result <- s.Submit(ctx, r, issued.Token) }()
	<-c.entered
	if s.Submit(ctx, r, issued.Token).Status != 409 {
		t.Fatal("concurrent job accepted")
	}
	close(c.release)
	if (<-result).Status != 202 || !record.queued || record.skus[0] != "A100" {
		t.Fatal("wrong job")
	}
	if s.Submit(ctx, r, issued.Token).Status != 409 || c.redeemCalls != 1 || c.usage != 1 {
		t.Fatal("replay")
	}
}

func TestExportOwnership(t *testing.T) {
	for _, change := range []func(*ExportRequest){
		func(r *ExportRequest) { r.Session.User = "bob" },
		func(r *ExportRequest) { r.Session.Consumer = "other" },
		func(r *ExportRequest) { r.Session.Consumer = "" },
		func(r *ExportRequest) { r.Key = "" },
		func(r *ExportRequest) { r.Origin = "" },
		func(r *ExportRequest) { r.IP = netip.Addr{} },
	} {
		s, c, r := fixture()
		change(&r)
		if s.Authorize(t.Context(), r).Status < 400 || s.Submit(t.Context(), r, "sample").Status < 400 || c.issueCalls+c.redeemCalls != 0 {
			t.Fatal("invalid caller reached validator")
		}
	}
}

func TestExportFailures(t *testing.T) {
	for _, scenario := range []string{"operation", "key", "origin", "ip", "expired", "missing", "invalid", "unavailable"} {
		t.Run(scenario, func(t *testing.T) {
			s, c, r := fixture()
			token := s.Authorize(t.Context(), r).Token
			want := 403
			switch scenario {
			case "operation":
				r.ID = s.Save(r.Session, []string{"B200"})
			case "key":
				r.Key = "other"
			case "origin":
				r.Origin = "https://other.example"
			case "ip":
				r.IP = netip.MustParseAddr("192.0.2.2")
			case "expired":
				c.expired = true
			case "missing":
				token = ""
				want = 401
			case "invalid":
				token = "invalid"
			case "unavailable":
				c.failure = errors.New("offline")
				want = 503
			}
			if s.Submit(t.Context(), r, token).Status != want || c.usage != 0 || s.records[r.ID].queued || s.records[r.ID].busy {
				t.Fatal("failed redemption started work")
			}
		})
	}
}

func TestIssueFailures(t *testing.T) {
	for _, problem := range []error{nil, errors.New("unavailable"), ukku.ErrRateLimit, ukku.ErrAccessDenied} {
		s, c, r := fixture()
		c.empty = true
		c.failure = problem
		reply := s.Authorize(t.Context(), r)
		if reply.Status < 400 || reply.Token != "" || c.usage != 0 || s.records[r.ID].queued {
			t.Fatal("failed issue returned access")
		}
	}
}

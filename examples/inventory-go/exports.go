package main

import (
	"context"
	"crypto/rand"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	ukku "github.com/planta7/ukku-sdk/runtime"
)

type authorizer interface {
	IssueAuthorization(context.Context, ukku.Authorization, int64) (ukku.Approval, error)
	RedeemAuthorization(context.Context, ukku.Authorization, string) error
}

var _ authorizer = (*ukku.Runtime)(nil)

// Derive both fields from the authenticated application session.
type Session struct{ User, Consumer string }

// Read the publishable key from X-API-Key and the origin and IP from the request.
type ExportRequest struct {
	Session         Session
	ID, Key, Origin string
	IP              netip.Addr
}

type ExportReply struct {
	Status       int
	CacheControl string
	Token        string
}

type selection struct {
	owner        Session
	skus         []string
	busy, queued bool
}

// This in-memory queue is for one process only.
type Exports struct {
	client    authorizer
	mu        sync.Mutex
	records   map[string]*selection
	lastIssue map[string]time.Time
}

func NewExports(client authorizer) *Exports {
	return &Exports{client: client, records: make(map[string]*selection), lastIssue: make(map[string]time.Time)}
}

// Save only the SKUs the session has permission to export.
func (s *Exports) Save(owner Session, skus []string) string {
	id := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[id] = &selection{owner: owner, skus: slices.Clone(skus)}
	return id
}

func (s *Exports) reserve(r ExportRequest, issue bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	record := s.records[r.ID]
	if r.Session.User == "" || strings.TrimSpace(r.Key) == "" {
		return 401
	}
	if record == nil || record.owner != r.Session || r.Session.Consumer == "" ||
		r.Origin == "" || r.Origin == "null" || !r.IP.IsValid() {
		return 403
	}
	if record.busy || record.queued {
		return 409
	}
	if issue {
		now := time.Now()
		if now.Sub(s.lastIssue[r.Session.User]) < time.Minute {
			return 429
		}
		s.lastIssue[r.Session.User] = now
	}
	record.busy = true
	return 0
}

func failure(err error) ExportReply {
	status := 503
	if errors.Is(err, ukku.ErrRateLimit) {
		status = 429
	} else if errors.Is(err, ukku.ErrAccessDenied) {
		status = 403
	}
	return ExportReply{Status: status}
}

func authorizeExport(ctx context.Context, client authorizer, r ExportRequest, issue bool, token string) ExportReply {
	a := ukku.Authorization{
		APIKey: r.Key, Scope: "exports:create", OperationID: r.ID,
		Context: ukku.CheckOptions{Origin: r.Origin, ClientIP: r.IP, ConsumerID: r.Session.Consumer},
	}
	if issue {
		approval, err := client.IssueAuthorization(ctx, a, 60)
		if err != nil || strings.TrimSpace(approval.Token) == "" {
			return failure(err)
		}
		return ExportReply{Status: 200, CacheControl: "no-store", Token: approval.Token}
	}
	if err := client.RedeemAuthorization(ctx, a, token); err != nil {
		return failure(err)
	}
	return ExportReply{Status: 202}
}

func (s *Exports) handle(ctx context.Context, r ExportRequest, issue bool, token string) ExportReply {
	if status := s.reserve(r, issue); status != 0 {
		return ExportReply{Status: status}
	}
	// The SDK verifies that redemption matches the original key and context.
	reply := authorizeExport(ctx, s.client, r, issue, token)
	s.mu.Lock()
	record := s.records[r.ID]
	record.busy = false
	record.queued = reply.Status == 202 // The worker reads record.skus for this ID.
	s.mu.Unlock()
	return reply
}

// Authorize handles POST /exports/authorize.
func (s *Exports) Authorize(ctx context.Context, r ExportRequest) ExportReply {
	return s.handle(ctx, r, true, "")
}

// Submit handles POST /exports. Read token from X-Export-Token.
func (s *Exports) Submit(ctx context.Context, r ExportRequest, token string) ExportReply {
	if strings.TrimSpace(token) == "" {
		return ExportReply{Status: 401}
	}
	return s.handle(ctx, r, false, token)
}

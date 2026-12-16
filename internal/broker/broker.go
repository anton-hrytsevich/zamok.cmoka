// Package broker implements the Unix-socket request dispatch.
// Phase 1: synthetic secrets, fake adapters, in-process dispatch.
package broker

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"time"

	"github.com/palac8cmoka/zamok/internal/adapters"
	"github.com/palac8cmoka/zamok/internal/audit"
	"github.com/palac8cmoka/zamok/internal/policy"
	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/internal/store"
)

// Broker orchestrates policy enforcement, adapter dispatch,
// audit logging, and provider unwrap.
type Broker struct {
	store    *store.Store
	policy   *policy.Enforcer
	provider provider.Provider
	adapters map[string]adapters.Adapter
	logger   *log.Logger
	started  time.Time
}

// New creates a ready broker.
func New(
	st *store.Store,
	pol *policy.Enforcer,
	prov provider.Provider,
	adpts []adapters.Adapter,
	logger *log.Logger,
) *Broker {
	b := &Broker{
		store:    st,
		policy:   pol,
		provider: prov,
		adapters: make(map[string]adapters.Adapter),
		logger:   logger,
		started:  time.Now(),
	}
	for _, a := range adpts {
		b.adapters[string(a.Operation())] = a
	}
	return b
}

// Handle processes one request and returns a Response.
// The caller is responsible for peer identity extraction.
func (b *Broker) Handle(peer PeerIdentity, req Request) Response {
	aid := newAuditID()
	start := time.Now()

	if req.RequestID == "" {
		return errorResp("", ErrClassInput, "missing request_id", aid)
	}

	// Operation allowlist.
	allowed := false
	for _, op := range allowedOps {
		if op == req.Operation {
			allowed = true
			break
		}
	}
	if !allowed {
		b.audit(peer, req, aid, audit.EvResultDenied, start, "")
		return errorResp(req.RequestID, ErrClassInput,
			"operation not allowed: "+req.Operation, aid)
	}

	// Policy authorize.
	if err := b.policy.Authorize(peer.UID, req.Operation, ""); err != nil {
		b.audit(peer, req, aid, audit.EvResultDenied, start, "authorization")
		return errorResp(req.RequestID, ErrClassAuth, err.Error(), aid)
	}

	switch req.Operation {
	case OpHealthRead:
		return b.handleHealth(peer, req, aid, start)

	case OpOperationExec:
		return b.handleExec(peer, req, aid, start)

	case OpSecretRelease:
		return b.handleRelease(peer, req, aid, start)

	case OpMetadataRead:
		return b.handleMetadata(peer, req, aid, start)

	default:
		// rotation.* — accept but no-op in Phase 1
		return Response{
			RequestID: req.RequestID,
			Result:    ResultAccepted,
			AuditID:   aid,
		}
	}
}

func (b *Broker) handleHealth(peer PeerIdentity, req Request, aid string, start time.Time) Response {
	s, err := b.provider.Status()
	ph := ProviderHealthy
	if err != nil {
		ph = ProviderError
	}
	resp := Response{
		RequestID: req.RequestID,
		Result:    ResultAccepted,
		AuditID:   aid,
		Health: &HealthPayload{
			State:          StateReady,
			ProviderHealth: ph,
			BuildVersion:   "0.1.0-phase1",
			ProviderID:     s.ID,
			UptimeSec:      int64(time.Since(b.started).Seconds()),
		},
	}
	b.audit(peer, req, aid, audit.EvResultAllowed, start, "")
	return resp
}

func (b *Broker) handleExec(peer PeerIdentity, req Request, aid string, start time.Time) Response {
	op := req.Parameters["operation"]
	opStr, ok := op.(string)
	if !ok || opStr == "" {
		return errorResp(req.RequestID, ErrClassInput, "missing operation parameter", aid)
	}

	// Authorize the inner operation against policy.
	secretID, _ := req.Parameters["secret_id"].(string)
	if err := b.policy.Authorize(peer.UID, opStr, secretID); err != nil {
		b.audit(peer, req, aid, audit.EvResultDenied, start, "adapter auth")
		return errorResp(req.RequestID, ErrClassAuth,
			"adapter denied: "+err.Error(), aid)
	}

	adapter, exists := b.adapters[opStr]
	if !exists {
		b.audit(peer, req, aid, audit.EvResultDenied, start, "unknown adapter")
		return errorResp(req.RequestID, ErrClassAuth,
			"no adapter for operation: "+opStr, aid)
	}

	// Find secret for this operation.
	var secret []byte
	if secretID != "" {
		rec, err := b.store.GetActive(secretID)
		if err != nil {
			b.audit(peer, req, aid, audit.EvResultDenied, start, "secret unavailable")
			return errorResp(req.RequestID, ErrClassStore,
				"secret unavailable: "+err.Error(), aid)
		}
		plain, err := b.provider.Unwrap(rec.WrappedDEK, []byte(rec.ID))
		if err != nil {
			b.audit(peer, req, aid, audit.EvResultError, start, "unwrap")
			return errorResp(req.RequestID, ErrClassProvider,
				"unwrap failed", aid)
		}
		// Decrypt payload with unwrapped DEK.
		secret = plain
	}

	result, err := adapter.Execute(req.Parameters, secret)
	if err != nil {
		b.audit(peer, req, aid, audit.EvResultError, start, "adapter")
		return errorResp(req.RequestID, ErrClassInternal,
			"adapter error: "+err.Error(), aid)
	}

	b.audit(peer, req, aid, audit.EvResultAllowed, start, "")
	return Response{
		RequestID: req.RequestID,
		Result:    ResultAccepted,
		AuditID:   aid,
		Value:     []byte(result.Status),
	}
}

func (b *Broker) handleRelease(peer PeerIdentity, req Request, aid string, start time.Time) Response {
	secretID, _ := req.Parameters["secret_id"].(string)
	if secretID == "" {
		return errorResp(req.RequestID, ErrClassInput, "missing secret_id", aid)
	}

	val, err := b.store.Leak(secretID)
	if err != nil {
		b.audit(peer, req, aid, audit.EvResultDenied, start, "release denied")
		return errorResp(req.RequestID, ErrClassAuth,
			"release denied: "+err.Error(), aid)
	}

	b.audit(peer, req, aid, audit.EvResultAllowed, start, "")
	return Response{
		RequestID: req.RequestID,
		Result:    ResultAccepted,
		AuditID:   aid,
		Value:     val,
	}
}

func (b *Broker) handleMetadata(peer PeerIdentity, req Request, aid string, start time.Time) Response {
	secretID, _ := req.Parameters["secret_id"].(string)
	if secretID == "" {
		return errorResp(req.RequestID, ErrClassInput, "missing secret_id", aid)
	}

	rec, err := b.store.GetActive(secretID)
	if err != nil {
		b.audit(peer, req, aid, audit.EvResultDenied, start, "metadata denied")
		return errorResp(req.RequestID, ErrClassAuth,
			"metadata denied: "+err.Error(), aid)
	}

	b.audit(peer, req, aid, audit.EvResultAllowed, start, "")
	return Response{
		RequestID: req.RequestID,
		Result:    ResultAccepted,
		AuditID:   aid,
		Version:   rec.Version,
		State:     string(rec.State),
	}
}

func (b *Broker) audit(peer PeerIdentity, req Request, aid string, result audit.EventResult, start time.Time, errClass string) {
	ev := audit.Event{
		Timestamp:  start,
		Sequence:   time.Now().UnixNano(),
		AuditID:    aid,
		RequestID:  req.RequestID,
		PeerUID:    peer.UID,
		Operation:  req.Operation,
		Result:     result,
		Duration:   time.Since(start),
		ErrorClass: errClass,
		Build:      "0.1.0-phase1",
	}
	b.logger.Printf("audit: %s %s uid=%d op=%s result=%s dur=%s",
		aid, req.RequestID, peer.UID, req.Operation, result, ev.Duration)
	_ = ev // TODO(phase4): persist to audit store
}

func newAuditID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic("rand.Read: " + err.Error())
	}
	return "aud-" + hex.EncodeToString(b)
}

func errorResp(requestID string, cls ResponseErrorClass, detail, auditID string) Response {
	return Response{
		RequestID:   requestID,
		Result:      ResultError,
		AuditID:     auditID,
		ErrorClass:  cls,
		ErrorDetail: detail,
	}
}

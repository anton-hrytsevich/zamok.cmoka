// Package audit defines the audit event schema.
package audit

import "time"

type EventResult string

const (
	EvResultAllowed    EventResult = "allowed"
	EvResultDenied     EventResult = "denied"
	EvResultError      EventResult = "error"
	EvResultDelivered  EventResult = "DELIVERED"
	EvResultIndeterminate EventResult = "INDETERMINATE"
)

type Event struct {
	Timestamp   time.Time        `json:"timestamp"`
	Sequence    int64            `json:"sequence"`
	AuditID     string           `json:"audit_id"`
	RequestID   string           `json:"request_id"`
	PeerUID     uint32           `json:"peer_uid"`
	Service     string           `json:"service,omitempty"`
	Operation   string           `json:"operation"`
	SecretID    string           `json:"secret_id,omitempty"`
	Version     int              `json:"version,omitempty"`
	AdapterID   string           `json:"adapter_id,omitempty"`
	EndpointID  string           `json:"endpoint_id,omitempty"`
	Result      EventResult      `json:"result"`
	Duration    time.Duration    `json:"duration_ns"`
	ErrorClass  string           `json:"error_class,omitempty"`
	Build       string           `json:"build"`
	PolicyID    string           `json:"policy_id"`
	ActorRole   string           `json:"actor_role,omitempty"` // "owner" for rotation.*
}
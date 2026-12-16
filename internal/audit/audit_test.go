package audit

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// ---------- serialization ----------

func TestEvent_AllFields(t *testing.T) {
	e := Event{
		Timestamp:  time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
		Sequence:   42,
		AuditID:    "aud-abc123",
		RequestID:  "req-1",
		PeerUID:    1001,
		Service:    "palac-telegram",
		Operation:  "telegram.send-status",
		SecretID:   "telegram.bot.runtime",
		Version:    2,
		AdapterID:  "telegram-api",
		EndpointID: "telegram-api",
		Result:     EvResultAllowed,
		Duration:   150 * time.Millisecond,
		Build:      "0.1.0-phase1",
		PolicyID:   "policy-v1",
		ActorRole:  "owner",
	}
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "synthetic-secret") {
		t.Fatal("audit event must not contain secret values")
	}
	var got Event
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.AuditID != "aud-abc123" {
		t.Fatalf("audit_id roundtrip: got %s", got.AuditID)
	}
	if got.PeerUID != 1001 {
		t.Fatalf("peer_uid roundtrip: got %d", got.PeerUID)
	}
	if got.Result != EvResultAllowed {
		t.Fatalf("result roundtrip: got %s", got.Result)
	}
	if got.Duration != 150*time.Millisecond {
		t.Fatalf("duration roundtrip: got %v", got.Duration)
	}
}

func TestEvent_Minimal(t *testing.T) {
	e := Event{
		Sequence:  1,
		AuditID:   "aud-1",
		Timestamp: time.Now(),
		Result:    EvResultDenied,
		Duration:  0,
		Build:     "0.1.0",
		PolicyID:  "p1",
	}
	data, _ := json.Marshal(e)
	var got Event
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Result != EvResultDenied {
		t.Fatalf("expected denied, got %s", got.Result)
	}
}

// ---------- result constants ----------

func TestEventResultAllowed(t *testing.T) {
	if string(EvResultAllowed) != "allowed" {
		t.Fatalf("unexpected: %s", EvResultAllowed)
	}
}

func TestEventResultDelivered(t *testing.T) {
	if string(EvResultDelivered) != "DELIVERED" {
		t.Fatalf("unexpected: %s", EvResultDelivered)
	}
}

// ---------- no secret leak in marshal ----------

func TestEvent_NoSecretValueInAnyField(t *testing.T) {
	e := Event{
		Sequence:  1,
		AuditID:   "aud-1",
		Timestamp: time.Now(),
		SecretID:  "telegram.bot.runtime",
		Result:    EvResultAllowed,
		Duration:  5 * time.Millisecond,
		Build:     "0.1.0",
		PolicyID:  "p1",
	}
	data, _ := json.Marshal(e)
	raw := string(data)
	// Secret IDs are allowed in audit — but actual values must not appear.
	if strings.Contains(raw, "bot-token") {
		t.Fatal("audit event contains secret value!")
	}
}

// ---------- duration zero ----------

func TestEvent_ZeroDuration(t *testing.T) {
	e := Event{
		Sequence:  1,
		AuditID:   "aud-0dur",
		Timestamp: time.Now(),
		Result:    EvResultAllowed,
		Duration:  0,
		Build:     "test",
		PolicyID:  "p1",
	}
	data, _ := json.Marshal(e)
	var got Event
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Duration != 0 {
		t.Fatalf("expected 0, got %v", got.Duration)
	}
}

// ---------- INDETERMINATE ----------

func TestEventResultIndeterminate(t *testing.T) {
	e := Event{Result: EvResultIndeterminate}
	if e.Result != "INDETERMINATE" {
		t.Fatalf("expected INDETERMINATE, got %s", e.Result)
	}
}

// ---------- empty optional fields ----------

func TestEvent_EmptyOptionalFields(t *testing.T) {
	e := Event{
		Sequence:  1,
		AuditID:   "aud-opt",
		Timestamp: time.Now(),
		Result:    EvResultAllowed,
		Duration:  0,
		Build:     "test",
		PolicyID:  "p1",
	}
	data, _ := json.Marshal(e)
	if strings.Contains(string(data), "secret_id") {
		t.Fatal("optional empty field should be omitted")
	}
	if strings.Contains(string(data), "actor_role") {
		t.Fatal("optional empty field should be omitted")
	}
}

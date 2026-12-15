package policy

import (
	"testing"
)

var testPolicy = &Policy{
	ReleaseEpoch: 1,
	Bindings: []Binding{
		{
			UID:     1001,
			Service: "palac-telegram",
			Allow: []Allow{
				{Operation: "telegram.send-status", SecretID: "telegram.bot.runtime"},
			},
			Deny: []string{"metadata.read"},
		},
		{
			UID:     1002,
			Service: "palac-ups",
			Allow: []Allow{
				{Operation: "ups.poll-readonly", SecretID: "ups.snmp.readonly"},
			},
			Deny: []string{"*write*", "*control*"},
		},
		{
			UID:     1003,
			Service: "hss-gateway",
			Allow: []Allow{
				{Operation: "health.read"},
			},
			Deny: []string{"*secret*", "secret.release"},
		},
	},
}

func TestEnforcer_AllowKnownOperation(t *testing.T) {
	e, err := NewEnforcer(testPolicy)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Authorize(1001, "telegram.send-status", "telegram.bot.runtime"); err != nil {
		t.Fatalf("expected allow, got %v", err)
	}
}

func TestEnforcer_DenyUnknownUID(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	if err := e.Authorize(9999, "health.read", ""); err != ErrDenied {
		t.Fatalf("expected ErrDenied for unknown UID, got %v", err)
	}
}

func TestEnforcer_DenyUnknownOperation(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	if err := e.Authorize(1001, "secret.release", ""); err != ErrDenied {
		t.Fatalf("expected ErrDenied, got %v", err)
	}
}

func TestEnforcer_DenyExplicit(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	if err := e.Authorize(1001, "telegram.send-status", ""); err != ErrDenied {
		t.Fatalf("expected ErrDenied (secret_id mismatch), got %v", err)
	}
}

func TestEnforcer_AllowHealthRead(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	if err := e.Authorize(1003, "health.read", ""); err != nil {
		t.Fatalf("expected allow, got %v", err)
	}
}

func TestEnforcer_NilPolicy(t *testing.T) {
	_, err := NewEnforcer(nil)
	if err == nil {
		t.Fatal("expected error for nil policy")
	}
}

func TestEnforcer_ZeroUIDRejected(t *testing.T) {
	p := &Policy{
		ReleaseEpoch: 1,
		Bindings: []Binding{
			{UID: 0, Service: "root", Allow: []Allow{{Operation: "health.read"}}},
		},
	}
	_, err := NewEnforcer(p)
	if err == nil {
		t.Fatal("expected error for UID 0")
	}
}

func TestEnforcer_AllowedOperations(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	ops := e.AllowedOperations()
	if len(ops) < 3 {
		t.Fatalf("expected >=3 operations, got %d: %v", len(ops), ops)
	}
}

func TestEnforcer_SecretIDsFor(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	ids := e.SecretIDsFor(1001)
	if len(ids) != 1 || ids[0] != "telegram.bot.runtime" {
		t.Fatalf("telegram should see telegram.bot.runtime, got %v", ids)
	}
}

func TestEnforcer_HSSNoSecrets(t *testing.T) {
	e, _ := NewEnforcer(testPolicy)
	ids := e.SecretIDsFor(1003)
	if len(ids) != 0 {
		t.Fatalf("hss-gateway should see no secrets, got %v", ids)
	}
}

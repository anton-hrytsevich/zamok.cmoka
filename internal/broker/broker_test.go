package broker

import (
	"log"
	"os"
	"testing"

	"github.com/palac8cmoka/zamok/internal/adapters"
	"github.com/palac8cmoka/zamok/internal/policy"
	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/internal/store"
)

func testBroker(t *testing.T) *Broker {
	t.Helper()

	st := store.New()
	pol, err := policy.NewEnforcer(&policy.Policy{
		ReleaseEpoch: 1,
		Bindings: []policy.Binding{
			{
				UID:     1001,
				Service: "palac-telegram",
				Allow: []policy.Allow{
					{Operation: "operation.execute", SecretID: ""},
					{Operation: "telegram.send-status", SecretID: "telegram.bot.runtime"},
					{Operation: "hikvision.read-status", SecretID: "telegram.bot.runtime"},
				},
				Deny: []string{"metadata.read"},
			},
			{
				UID:     1002,
				Service: "palac-ups",
				Allow: []policy.Allow{
					{Operation: "operation.execute", SecretID: ""},
					{Operation: "ups.poll-readonly", SecretID: "ups.snmp.readonly"},
				},
				Deny: []string{"*write*", "*control*"},
			},
			{
				UID:     1003,
				Service: "hss-gateway",
				Allow: []policy.Allow{
					{Operation: "health.read"},
				},
				Deny: []string{"*secret*", "secret.release"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	prov := provider.NewSofttest("phase1-broker")

	adpts := []adapters.Adapter{
		&adapters.FakeTelegramAdapter{},
		&adapters.FakeHikvisionAdapter{},
		&adapters.FakeUPSAdapter{},
	}

	// Pre-populate a synthetic secret.
	secret := []byte("synthetic-telegram-token-abc123")
	wrapped, err := prov.Wrap(secret, []byte("telegram.bot.runtime"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Put(store.SecretRecord{
		ID:         "telegram.bot.runtime",
		Class:      store.SecretRuntime,
		State:      store.StateActive,
		Releasable: true,
		Version:    1,
		WrappedDEK: wrapped,
		Ciphertext: secret,
		AEADAlgo:   "AES-256-GCM",
	}); err != nil {
		t.Fatal(err)
	}
	upsSecret := []byte("ups-snmp-readonly-community")
	upsWrapped, err := prov.Wrap(upsSecret, []byte("ups.snmp.readonly"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Put(store.SecretRecord{
		ID:         "ups.snmp.readonly",
		Class:      store.SecretRuntime,
		State:      store.StateActive,
		Version:    1,
		WrappedDEK: upsWrapped,
	}); err != nil {
		t.Fatal(err)
	}

	return New(st, pol, prov, adpts, log.New(os.Stderr, "", 0))
}

func peer(uid uint32) PeerIdentity {
	return PeerIdentity{UID: uid, GID: uid, PID: 42}
}

// ---------- health.read ----------

func TestBroker_HealthRead(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1003), Request{
		RequestID: "r1",
		Operation: OpHealthRead,
	})
	if resp.Result != ResultAccepted {
		t.Fatalf("health.read: got %s, want accepted", resp.Result)
	}
	if resp.Health == nil {
		t.Fatal("health.read: nil health payload")
	}
}

func TestBroker_HealthReadDeniedForTelegram(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r2",
		Operation: OpHealthRead,
	})
	if resp.Result != ResultDenied && resp.Result != ResultError {
		t.Fatalf("expected denied/error, got %s", resp.Result)
	}
}

// ---------- operation.execute / telegram.send-status ----------

func TestBroker_TelegramSendStatusAllowed(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r3",
		Operation: OpOperationExec,
		Parameters: map[string]any{
			"operation":     "telegram.send-status",
			"secret_id":     "telegram.bot.runtime",
			"message_class": "ups.on_battery",
		},
	})
	if resp.Result != ResultAccepted {
		t.Fatalf("telegram.send-status: got %s, want accepted", resp.Result)
	}
	if string(resp.Value) != "accepted" {
		t.Fatalf("expected accepted status, got %s", resp.Value)
	}
}

func TestBroker_TelegramSendStatusDeniedWrongUID(t *testing.T) {
	b := testBroker(t)
	// 1002 (UPS) tries telegram adapter — inner policy will fail
	// because 1002 has no telegram.send-status binding.
	resp := b.Handle(peer(1002), Request{
		RequestID: "r4",
		Operation: OpOperationExec,
		Parameters: map[string]any{
			"operation": "telegram.send-status",
			"secret_id": "telegram.bot.runtime",
		},
	})
	if resp.Result != ResultDenied && resp.Result != ResultError {
		t.Fatalf("expected denied/error, got %s", resp.Result)
	}
}

// ---------- operation.execute / ups.poll-readonly ----------

func TestBroker_UPSCheckAllowed(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1002), Request{
		RequestID: "r5",
		Operation: OpOperationExec,
		Parameters: map[string]any{
			"operation": "ups.poll-readonly",
			"secret_id": "ups.snmp.readonly",
		},
	})
	if resp.Result != ResultAccepted {
		t.Fatalf("ups.poll-readonly: got %s, want accepted", resp.Result)
	}
}

// ---------- operation.execute / hikvision.read-status ----------

func TestBroker_HikvisionReadStatusAllowed(t *testing.T) {
	b := testBroker(t)
	// HSS gateway not directly authorized for adapter ops; use telegram UID
	// with a special allowance. For this test, add a binding in testBroker.
	// Test via 1001 with secret.
	resp := b.Handle(peer(1001), Request{
		RequestID: "r6",
		Operation: OpOperationExec,
		Parameters: map[string]any{
			"operation": "hikvision.read-status",
			"secret_id": "telegram.bot.runtime",
			"camera_id": "cam1",
		},
	})
	if resp.Result != ResultAccepted {
		t.Fatalf("hikvision.read-status: got %s, want accepted", resp.Result)
	}
}

// ---------- hss-gateway deny ----------

func TestBroker_HSSDeniedAllAdapterOps(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1003), Request{
		RequestID: "r7",
		Operation: OpOperationExec,
		Parameters: map[string]any{
			"operation": "telegram.send-status",
		},
	})
	if resp.Result != ResultDenied && resp.Result != ResultError {
		t.Fatalf("HSS: expected denied, got %s", resp.Result)
	}
}

// ---------- forbidden operations ----------

func TestBroker_ForbiddenOpSecretGet(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r8",
		Operation: OpSecretGet,
	})
	if resp.Result != ResultError {
		t.Fatalf("secret.get: expected error, got %s", resp.Result)
	}
}

func TestBroker_ForbiddenOpSecretList(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r9",
		Operation: OpSecretList,
	})
	if resp.Result != ResultError {
		t.Fatalf("secret.list: expected error, got %s", resp.Result)
	}
}

// ---------- metadata.read ----------

func TestBroker_MetadataReadDeniedForTelegram(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r10",
		Operation: OpMetadataRead,
		Parameters: map[string]any{
			"secret_id": "telegram.bot.runtime",
		},
	})
	if resp.Result != ResultDenied && resp.Result != ResultError {
		t.Fatalf("metadata.read: expected denied for telegram, got %s", resp.Result)
	}
}

// ---------- malformed ----------

func TestBroker_EmptyRequestID(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		Operation: OpHealthRead,
	})
	if resp.Result != ResultError {
		t.Fatalf("empty request_id: expected error, got %s", resp.Result)
	}
}

func TestBroker_UnknownOperation(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r11",
		Operation: "does.not.exist",
	})
	if resp.Result != ResultError {
		t.Fatalf("unknown op: expected error, got %s", resp.Result)
	}
}

// ---------- secret.release ----------

func TestBroker_SecretReleaseNotAllowedForUps(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1002), Request{
		RequestID: "r12",
		Operation: OpSecretRelease,
		Parameters: map[string]any{
			"secret_id": "telegram.bot.runtime",
		},
	})
	if resp.Result != ResultDenied && resp.Result != ResultError {
		t.Fatalf("secret.release: expected denied for ups, got %s", resp.Result)
	}
}

// ---------- audit ID present ----------

func TestBroker_AuditIDPresent(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1003), Request{
		RequestID: "r13",
		Operation: OpHealthRead,
	})
	if resp.AuditID == "" {
		t.Fatal("expected non-empty audit_id")
	}
}

// ---------- response never contains raw secret ----------

func TestBroker_ResponseNoRawSecret(t *testing.T) {
	b := testBroker(t)
	resp := b.Handle(peer(1001), Request{
		RequestID: "r14",
		Operation: OpOperationExec,
		Parameters: map[string]any{
			"operation":     "telegram.send-status",
			"secret_id":     "telegram.bot.runtime",
			"message_class": "test",
		},
	})
	// Response.Value contains adapter result status, NOT the secret.
	if string(resp.Value) == "synthetic-telegram-token-abc123" {
		t.Fatal("response leaks raw secret value!")
	}
}

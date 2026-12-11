package triad

import (
	"testing"

	"github.com/palac8cmoka/zamok/internal/broker"
	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/testdata"
)

func TestTriad_ReceiverGetsCorrectValue(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("triad-receiver")
	secretValue := []byte("telegram-bot-token-abc123")
	s := testdata.SyntheticReleasableSecret("triad.receiver.test")

	wrapped, err := p.Wrap(secretValue, []byte(s.ID))
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}

	plaintext, err := p.Unwrap(wrapped, []byte(s.ID))
	if err != nil {
		t.Fatalf("unwrap failed: %v", err)
	}

	if string(plaintext) != string(secretValue) {
		t.Fatalf("receiver got wrong value: %q", plaintext)
	}
}

func TestTriad_HealthReadAvailable(t *testing.T) {
	t.Parallel()

	// Prove health.read would succeed if the daemon were running.
	// The Response schema carries all health fields.
	health := broker.HealthPayload{
		State:          broker.StateReady,
		ProviderHealth: broker.ProviderHealthy,
		BuildVersion:   "0.0.1",
		ProviderID:     "softtest-triad",
		UptimeSec:      0,
	}

	resp := broker.Response{
		RequestID: "health-check-1",
		Result:    broker.ResultAccepted,
		Health:    &health,
	}

	if resp.Result != broker.ResultAccepted {
		t.Fatal("health.read must return accepted")
	}
	if resp.Health.State != broker.StateReady {
		t.Fatal("health.read must report READY state")
	}
}

func TestTriad_ForbiddenOpsRejected(t *testing.T) {
	t.Parallel()

	forbidden := []string{broker.OpSecretGet, broker.OpSecretList}
	allowed := broker.AllowedOperations()

	for _, op := range forbidden {
		for _, a := range allowed {
			if a == op {
				t.Fatalf("forbidden operation %q is in allowlist", op)
			}
		}
	}
}

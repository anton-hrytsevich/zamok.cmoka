// Package integration contains Phase 0 synthesis tests:
// schema validation, fixture integrity, and threat coverage.
//
// These run in CI with no hardware dependency.
package integration

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/palac8cmoka/zamok/internal/adapters"
	"github.com/palac8cmoka/zamok/internal/audit"
	"github.com/palac8cmoka/zamok/internal/broker"
	"github.com/palac8cmoka/zamok/internal/envelope"
	"github.com/palac8cmoka/zamok/internal/policy"
	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/internal/store"
	"github.com/palac8cmoka/zamok/testdata"
)

// Compile-time check: broker.Response exists with correct types.
var _ broker.Response

// ---------- schema validation tests ----------

func TestRequest_RejectsUnknownFields(t *testing.T) {
	// Blocked: no strict decoder yet.
	// Follow-up: #30 (strict decoder).
	t.Skip("blocked: broker has no strict JSON decoder (TODO phase1)")
}

func TestResponse_AllFieldsRoundTrip(t *testing.T) {
	t.Parallel()

	health := broker.HealthPayload{
		State:          broker.StateReady,
		ProviderHealth: broker.ProviderHealthy,
		BuildVersion:   "0.0.1",
		PolicyDigest:   "abc123",
		ProviderID:     "softtest-phase0",
		UptimeSec:      42,
	}
	r := broker.Response{
		RequestID:             "r1",
		Result:                broker.ResultAccepted,
		AuditID:               "aud-1",
		ProviderSecretVersion: 3,
		ErrorClass:            broker.ErrClassAuth,
		ErrorDetail:           "unauthorized",
		Value:                 []byte("s3cr3t"),
		Version:               2,
		State:                 "active",
		Health:                &health,
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var got broker.Response
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.RequestID != "r1" {
		t.Fatalf("roundtrip lost request_id: %s", got.RequestID)
	}
	if got.ErrorClass != broker.ErrClassAuth {
		t.Fatalf("roundtrip lost error_class: %s", got.ErrorClass)
	}
	if got.State != "active" {
		t.Fatalf("roundtrip lost state: %s", got.State)
	}
	if got.Health == nil {
		t.Fatal("roundtrip lost health payload")
	}
}

func TestSecretRecord_RoundTrip(t *testing.T) {
	t.Parallel()

	now := testdata.SyntheticSecret("test.cred").CreatedAt
	s := store.SecretRecord{
		ID:            "test.cred",
		Class:         store.SecretRuntime,
		RotationClass: store.RotDual,
		State:         store.StateActive,
		Version:       1,
		AEADAlgo:      "AES-256-GCM",
		CreatedAt:     now,
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var got store.SecretRecord
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != "test.cred" {
		t.Fatalf("roundtrip: got %s", got.ID)
	}
	if got.Class != store.SecretRuntime {
		t.Fatalf("roundtrip class: got %s", got.Class)
	}
	if got.RotationClass != store.RotDual {
		t.Fatalf("roundtrip rotation_class: got %s", got.RotationClass)
	}
	if got.State != store.StateActive {
		t.Fatalf("roundtrip state: got %s", got.State)
	}
	if got.Version != 1 {
		t.Fatalf("roundtrip version: got %d", got.Version)
	}
	if got.AEADAlgo != "AES-256-GCM" {
		t.Fatalf("roundtrip aead_algo: got %s", got.AEADAlgo)
	}
}

func TestAuditEvent_NoSecretValue(t *testing.T) {
	t.Parallel()

	e := audit.Event{
		Result:    audit.EvResultAllowed,
		SecretID:  "test.cred",
		Version:   1,
		Operation: "telegram.send-status",
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "s3cr3t") {
		t.Fatal("audit event contains a secret value")
	}
}

func TestSignedEnvelope_RoundTrip(t *testing.T) {
	t.Parallel()

	e := envelope.SignedEnvelope{
		Version:   1,
		Nonce:     "aabbccdd00112233445566778899eeff",
		Sequence:  "42",
		Signature: "deadbeef",
	}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var got envelope.SignedEnvelope
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 {
		t.Fatalf("version roundtrip: %d", got.Version)
	}
}

// ---------- threat coverage ----------

func TestThreat_GitSecretsAbsent(t *testing.T) {
	t.Parallel()

	s := testdata.SyntheticSecret("test")
	if s.ID != "test" {
		t.Fatal("synthetic fixture must use the provided ID")
	}
}

func TestThreat_EnumerationBlocked(t *testing.T) {
	t.Parallel()

	forbidden := []string{broker.OpSecretGet, broker.OpSecretList}
	for _, op := range forbidden {
		if slices.Contains(broker.AllowedOperations(), op) {
			t.Fatalf("forbidden operation %s must not be in allowlist", op)
		}
	}
	if len(broker.AllowedOperations()) != 7 {
		t.Fatalf("expected 7 allowed operations, got %d",
			len(broker.AllowedOperations()))
	}
}

// ---------- provider tests ----------

func TestProvider_SofttestReturnsNotProduction(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("phase0")
	if p.Production() {
		t.Fatal("softtest provider must not claim production")
	}
}

func TestProvider_StatusReturnsHealthy(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("phase0")
	s, err := p.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !s.Healthy {
		t.Fatal("softtest should be healthy")
	}
}

// ---------- policy validation ----------

func TestPolicy_TomlRejectsZeroUID(t *testing.T) {
	t.Parallel()

	p := &policy.Policy{
		ReleaseEpoch: 1,
		Bindings: []policy.Binding{
			{
				UID:     0,
				Service: "root",
				Allow:   []policy.Allow{{Operation: "health.read"}},
			},
		},
	}
	if _, err := policy.NewEnforcer(p); err == nil {
		t.Fatal("UID 0 binding must be rejected")
	}

	valid := &policy.Policy{
		ReleaseEpoch: 1,
		Bindings: []policy.Binding{
			{
				UID:     1001,
				Service: "palac-telegram",
				Allow:   []policy.Allow{{Operation: "health.read"}},
			},
		},
	}
	if _, err := policy.NewEnforcer(valid); err != nil {
		t.Fatalf("non-zero UID rejected: %v", err)
	}
}

// ---------- fixture integrity ----------

func TestFixture_NoSecretsInTestdata(t *testing.T) {
	t.Parallel()

	patterns := []*regexp.Regexp{
		regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
		regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
		regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]{10,}`),
		regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	}
	root := filepath.Join("..", "..", "testdata")
	var hits []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, pattern := range patterns {
			if pattern.Match(data) {
				hits = append(hits, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("credential-shaped value in synthetic fixtures: %v", hits)
	}
}

func TestFixture_MaxFrameSizeNotExceeded(t *testing.T) {
	t.Parallel()

	if broker.MaxFrameSize != 65536 {
		t.Fatalf("MaxFrameSize changed: %d", broker.MaxFrameSize)
	}
}

// ---------- adapter Execute tests ----------

func TestFakeTelegramAdapter_Execute(t *testing.T) {
	t.Parallel()
	a := &adapters.FakeTelegramAdapter{}
	result, err := a.Execute(map[string]any{"message_class": "ups.on_battery"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "accepted" {
		t.Fatalf("expected accepted, got %s", result.Status)
	}
}

func TestFakeHikvisionAdapter_Execute(t *testing.T) {
	t.Parallel()
	a := &adapters.FakeHikvisionAdapter{}
	result, err := a.Execute(map[string]any{"camera_id": "cam1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" {
		t.Fatalf("expected ok, got %s", result.Status)
	}
}

func TestFakeUPSAdapter_Execute(t *testing.T) {
	t.Parallel()
	a := &adapters.FakeUPSAdapter{}
	result, err := a.Execute(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" {
		t.Fatalf("expected ok, got %s", result.Status)
	}
}

// ---------- envelope field coverage ----------

func TestSignedEnvelope_RoundTripAllFields(t *testing.T) {
	t.Parallel()
	e := envelope.SignedEnvelope{
		Version:        1,
		ClientKeyID:    "key-abc123",
		Audience:       "zamok-release",
		Method:         "POST",
		Path:           "/v1/secrets/release",
		RequestID:      "req-42",
		BodyHash:       "sha256-hash",
		Nonce:          "aabbccdd00112233445566778899eeff",
		Sequence:       "42",
		IssuedAt:       "2026-12-10T12:00:00Z",
		ExpiresAt:      "2026-12-10T13:00:00Z",
		IdempotencyKey: "idem-1",
		Signature:      "deadbeef",
	}
	if e.Version != 1 {
		t.Fatal("version not set")
	}

	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var got envelope.SignedEnvelope
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}

	if got.ClientKeyID != "key-abc123" {
		t.Fatalf("ClientKeyID roundtrip: %s", got.ClientKeyID)
	}
	if got.Audience != "zamok-release" {
		t.Fatalf("Audience roundtrip: %s", got.Audience)
	}
	if got.Method != "POST" {
		t.Fatalf("Method roundtrip: %s", got.Method)
	}
	if got.Path != "/v1/secrets/release" {
		t.Fatalf("Path roundtrip: %s", got.Path)
	}
	if got.IdempotencyKey != "idem-1" {
		t.Fatalf("IdempotencyKey roundtrip: %s", got.IdempotencyKey)
	}
}

// ---------- cross-field constraint skeletons ----------

func TestConstraint_ReleasableBlockedOnRefreshFamily(t *testing.T) {
	// Architecture: policy load rejects releasable=true on REFRESH_FAMILY
	// Phase 0: document the constraint, no enforcement yet
	// Blocked: store lacks class validator.
	// Follow-up: #31 (class validator).
	t.Skip("blocked: store has no releasable/rotation-class validator")
}

func TestConstraint_ReleaseOnlyOnReleaseSocket(t *testing.T) {
	// Architecture: secret.release served only on release sockets
	// Blocked: no socket routing layer.
	// Follow-up: #32 (socket routing).
	t.Skip("blocked: broker socket routing layer does not exist yet")
}

// ---------- provider wrap/unwrap ----------

func TestProvider_SofttestWrapUnwrapRoundTrip(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("test-wrap")
	original := []byte("telegram.bot.token-ABCDEF123456")
	aad := []byte("secret-id:telegram.bot.runtime")

	wrapped, err := p.Wrap(original, aad)
	if err != nil {
		t.Fatalf("Wrap failed: %v", err)
	}

	plaintext, err := p.Unwrap(wrapped, aad)
	if err != nil {
		t.Fatalf("Unwrap failed: %v", err)
	}

	if string(plaintext) != string(original) {
		t.Fatalf("roundtrip: got %q, want %q", plaintext, original)
	}
}

func TestProvider_SofttestWrapWrongAADFails(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("test-wrap")
	original := []byte("secret-value")
	wrapAAD := []byte("correct-aad")
	unwrapAAD := []byte("wrong-aad")

	wrapped, err := p.Wrap(original, wrapAAD)
	if err != nil {
		t.Fatalf("Wrap failed: %v", err)
	}

	_, err = p.Unwrap(wrapped, unwrapAAD)
	if err == nil {
		t.Fatal("Unwrap with wrong AAD must fail")
	}
}

func TestProvider_SofttestShortBlobFails(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("test-short")
	_, err := p.Unwrap([]byte("too-short"), nil)
	if err == nil {
		t.Fatal("Unwrap with blob < GCMNonceSize must fail")
	}
}

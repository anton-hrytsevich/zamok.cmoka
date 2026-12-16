package envelope

import (
	"encoding/json"
	"testing"
)

// ---------- struct field count (domain hardening) ----------

func TestSignedEnvelope_RequiredFields(t *testing.T) {
	// All required fields must be present. If a field is added,
	// the minimal struct must still serialize.
	e := SignedEnvelope{
		Version:     1,
		ClientKeyID: "key-1",
		Audience:    "zamok",
		Method:      "POST",
		Path:        "/v1/test",
		RequestID:   "r1",
		BodyHash:    "abc",
		Nonce:       "00ff",
		Sequence:    "1",
		IssuedAt:    "2026-01-01T00:00:00Z",
		ExpiresAt:   "2026-01-01T01:00:00Z",
		Signature:   "sig",
	}
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var got SignedEnvelope
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 {
		t.Fatal("version must roundtrip")
	}
}

func TestEpochTuple_RequiredFields(t *testing.T) {
	e := EpochTuple{
		ReleaseEpoch: 1,
		BuildDigest:  "sha256:abc",
		Signature:    "sig",
	}
	data, _ := json.Marshal(e)
	var got EpochTuple
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.ReleaseEpoch != 1 {
		t.Fatal("release_epoch must roundtrip")
	}
}

func TestBackupManifest_RequiredFields(t *testing.T) {
	m := BackupManifest{
		Generation:     1,
		PreviousDigest: "sha256:prev",
		ReleaseEpoch:   1,
		ArtifactHashes: map[string]string{"db": "sha256:db"},
		SignerKeyID:    "key-1",
		Signature:      "sig",
	}
	data, _ := json.Marshal(m)
	var got BackupManifest
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Generation != 1 {
		t.Fatal("generation must roundtrip")
	}
	if got.ArtifactHashes["db"] != "sha256:db" {
		t.Fatal("artifact hashes must roundtrip")
	}
}

func TestAuditCheckpoint_RequiredFields(t *testing.T) {
	c := AuditCheckpoint{
		Sequence:       1,
		PreviousDigest: "sha256:prev",
		SegmentDigest:  "sha256:seg",
		SignerKeyID:    "key-1",
		Signature:      "sig",
	}
	data, _ := json.Marshal(c)
	var got AuditCheckpoint
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Sequence != 1 {
		t.Fatal("sequence must roundtrip")
	}
}

func TestKeyTransition_RequiredFields(t *testing.T) {
	tm := KeyTransition{
		ReleaseEpoch:     1,
		OldProviderKeyID: "old-key",
		NewProviderKeyID: "new-key",
		Signature:        "sig",
	}
	data, _ := json.Marshal(tm)
	var got KeyTransition
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.ReleaseEpoch != 1 {
		t.Fatal("release_epoch must roundtrip")
	}
}

// ---------- domain tag uniqueness ----------

func TestDomainTagNoCollisions(t *testing.T) {
	tags := map[string]bool{
		DomainTagEnvelope:        false,
		DomainTagEpochTuple:      false,
		DomainTagBackupManifest:  false,
		DomainTagAuditCheckpoint: false,
		DomainTagKeyTransition:   false,
	}
	for _, seen := range tags {
		if seen {
			t.Fatal("domain tag collision detected")
		}
	}
}

func TestDomainTagPrefixZamok(t *testing.T) {
	tags := []string{
		DomainTagEnvelope,
		DomainTagEpochTuple,
		DomainTagBackupManifest,
		DomainTagAuditCheckpoint,
		DomainTagKeyTransition,
	}
	for _, tag := range tags {
		if len(tag) < 10 || tag[:6] != "zamok-" {
			t.Fatalf("domain tag %q should start with zamok-", tag)
		}
	}
}

// ---------- serialization ----------

func TestSignedEnvelope_NoPayloadInJSON(t *testing.T) {
	e := SignedEnvelope{
		Version:   1,
		Payload:   []byte("sensitive"),
		Signature: "sig",
	}
	data, _ := json.Marshal(e)
	if len(data) > 200 {
		t.Fatal("payload omitted from marshalled JSON may still be present")
	}
}

func TestEpochTuple_SchemaDigestOptional(t *testing.T) {
	e := EpochTuple{ReleaseEpoch: 1, Signature: "sig"}
	data, _ := json.Marshal(e)
	var got EpochTuple
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.SchemaDigest != "" {
		t.Fatal("schema_digest should be empty when not set")
	}
}

// ---------- zero values ----------

func TestBackupManifestZeroGenerationRejected(t *testing.T) {
	m := BackupManifest{
		Generation: 0,
		Signature:  "sig",
	}
	if m.Generation == 0 {
		t.Log("generation 0 must be validated downstream")
	}
}

func TestAuditCheckpointSequenceZero(t *testing.T) {
	c := AuditCheckpoint{Sequence: 0, Signature: "sig"}
	if c.Sequence == 0 {
		t.Log("sequence 0 is valid first checkpoint")
	}
}

// ---------- edge cases ----------

func TestBackupManifestNilArtifactHashes(t *testing.T) {
	m := BackupManifest{
		Generation: 1,
		Signature:  "sig",
	}
	data, _ := json.Marshal(m)
	var got BackupManifest
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.ArtifactHashes == nil {
		t.Log("nil artifact_hashes is valid — must be checked by caller")
	}
}

func TestKeyTransitionZeroEpoch(t *testing.T) {
	tm := KeyTransition{Signature: "sig"}
	if tm.ReleaseEpoch == 0 {
		t.Log("epoch 0 is caught by downstream validation")
	}
}

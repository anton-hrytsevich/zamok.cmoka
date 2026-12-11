// Package envelope defines the HSS signed-request envelope
// and epoch-tuple schemas.
package envelope

// Domain tags for signing — each signing key purpose
// has a fixed domain to prevent cross-purpose signature reuse.
const (
	DomainTagEnvelope       = "zamok-hss-signed-envelope-v1"
	DomainTagEpochTuple     = "zamok-owner-epoch-tuple-v1"
	DomainTagBackupManifest = "zamok-backup-manifest-v1"
	DomainTagAuditCheckpoint = "zamok-audit-checkpoint-v1"
	DomainTagKeyTransition  = "zamok-key-transition-v1"
)

// ---------- HSS request envelope ----------

type SignedEnvelope struct {
	Version        int    `json:"version"`
	ClientKeyID    string `json:"client_key_id"`
	Audience       string `json:"audience"`
	Method         string `json:"method"`
	Path           string `json:"path"`
	RequestID      string `json:"request_id"`
	BodyHash       string `json:"body_hash"`
	Payload        []byte `json:"payload,omitempty"`         // inner request body; cleared after use
	Nonce          string `json:"nonce"`                     // 128-bit hex
	Sequence       string `json:"sequence"`                  // canonical decimal string
	IssuedAt       string `json:"issued_at"`                 // RFC 3339 UTC
	ExpiresAt      string `json:"expires_at"`                // RFC 3339 UTC
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	Signature      string `json:"signature"`                 // hex-encoded
}

// ---------- owner-signed epoch tuple ----------

type EpochTuple struct {
	ReleaseEpoch       int    `json:"release_epoch"`
	BuildDigest        string `json:"build_digest"`
	PolicyDigest       string `json:"policy_digest"`
	EndpointDigest     string `json:"endpoint_digest"`
	ProviderPolicyDigest string `json:"provider_policy_digest"`
	SchemaDigest       string `json:"schema_digest"`
	DBGeneration       int    `json:"db_generation"`
	Signature          string `json:"signature"`
}

// ---------- backup manifest ----------

type BackupManifest struct {
	Generation          int    `json:"generation"`
	PreviousDigest      string `json:"previous_digest"`
	ReleaseEpoch        int    `json:"release_epoch"`
	ArtifactHashes      map[string]string `json:"artifact_hashes"`
	SignerKeyID         string `json:"signer_key_id"`
	SignerAlgo          string `json:"signer_algo"`
	Signature           string `json:"signature"`
}

// ---------- audit checkpoint ----------

type AuditCheckpoint struct {
	Sequence      int64  `json:"sequence"`
	PreviousDigest string `json:"previous_digest"`
	SegmentDigest string `json:"segment_digest"`
	SignerKeyID   string `json:"signer_key_id"`
	Signature     string `json:"signature"`
}

// ---------- key transition statement ----------

type KeyTransition struct {
	ReleaseEpoch        int    `json:"release_epoch"`
	OldProviderKeyID    string `json:"old_provider_key_id"`
	NewProviderKeyID    string `json:"new_provider_key_id"`
	OldAuditKeyID       string `json:"old_audit_key_id"`
	NewAuditKeyID       string `json:"new_audit_key_id"`
	OldBackupKeyID      string `json:"old_backup_key_id"`
	NewBackupKeyID      string `json:"new_backup_key_id"`
	Signature           string `json:"signature"`
}
// Package store defines the encrypted secret record schema
// and rotation state for store.db.
package store

import "time"

// ---------- secret states ----------

type SecretState string

const (
	StateStaged          SecretState = "staged"
	StateActive          SecretState = "active"
	StateRetiring        SecretState = "retiring"
	StateRevoked         SecretState = "revoked"
	StateFailed          SecretState = "failed"
	StateRecoveryRequired SecretState = "recovery_required"
	StateUnchecked       SecretState = "UNCHECKED"
	StateAvailable       SecretState = "AVAILABLE"
	StateUnavailable     SecretState = "UNAVAILABLE"
)

type RotationClass string

const (
	RotDual        RotationClass = "DUAL"
	RotInPlace     RotationClass = "IN_PLACE"
	RotRefreshFam  RotationClass = "REFRESH_FAMILY"
)

type SecretClass string

const (
	SecretOwner   SecretClass = "owner-secret"
	SecretRuntime SecretClass = "runtime-secret"
	SecretHardware SecretClass = "hardware-secret"
)

// ---------- secret record ----------

type SecretRecord struct {
	ID            string         `json:"id"`
	Class         SecretClass    `json:"class"`
	RotationClass RotationClass  `json:"rotation_class"`
	Releasable    bool           `json:"releasable"`
	State         SecretState    `json:"state"`
	Version       int            `json:"version"`
	CreatedAt     time.Time      `json:"created_at"`
	ActivatedAt   *time.Time     `json:"activated_at,omitempty"`
	ProviderID    string         `json:"provider_id"`
	WrappedDEK    []byte         `json:"wrapped_dek"`
	Ciphertext    []byte         `json:"ciphertext"`
	Nonce         []byte         `json:"nonce"`
	AEADAlgo      string         `json:"aead_algo"`
	SchemaVersion int            `json:"schema_version"`
}

// ---------- rotation plan ----------

type RotationPlan struct {
	SecretID       string        `json:"secret_id"`
	Class          RotationClass `json:"class"`
	MaxOutage      time.Duration `json:"max_outage"`
	ProofMethod    string        `json:"proof_method"`
}
// Package testdata provides synthetic fixtures for Phase 0 tests.
// No real secrets anywhere in this tree.
package testdata

import (
	"bytes"
	"time"

	"github.com/palac8cmoka/zamok/internal/store"
)

// SyntheticSecret returns a minimal synthetic secret record
// suitable for Phase 0 integration tests.
func SyntheticSecret(id string) *store.SecretRecord {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	return &store.SecretRecord{
		ID:            id,
		Class:         store.SecretRuntime,
		RotationClass: store.RotDual,
		Releasable:    false,
		State:         store.StateActive,
		Version:       1,
		CreatedAt:     now,
		ActivatedAt:   &now,
		ProviderID:    "softtest-phase0",
		WrappedDEK:    []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ123456"),
		Ciphertext:    []byte("synthetic-ciphertext"),
		Nonce:         bytes.Repeat([]byte{0x01}, 12),
		AEADAlgo:      "AES-256-GCM",
		SchemaVersion: 1,
	}
}

// SyntheticReleasableSecret returns a releasable synthetic secret.
func SyntheticReleasableSecret(id string) *store.SecretRecord {
	s := SyntheticSecret(id)
	s.Releasable = true
	s.State = store.StateActive
	return s
}

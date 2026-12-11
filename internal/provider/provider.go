// Package provider defines the hardware provider interface
// and the software (softtest) implementation.
package provider

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

// GCMNonceSize is the AES-GCM standard nonce length (12 bytes).
const GCMNonceSize = 12

// ---------- provider interface ----------

type Status struct {
	ID             string `json:"id"`
	Healthy        bool   `json:"healthy"`
	Capability     string `json:"capability"`
	PolicyDigest   string `json:"policy_digest"`
}

type Provider interface {
	// Status returns identity, health, and capability metadata.
	Status() (Status, error)

	// Wrap encrypts plaintext with a fresh DEK and returns
	// the wrapped key blob (nonce || ciphertext).
	Wrap(plaintext, aad []byte) (keyBlob []byte, err error)

	// Unwrap decrypts a wrapped DEK using the hardware key.
	// aad is authenticated additional data from the record.
	Unwrap(keyBlob []byte, aad []byte) ([]byte, error)

	// SignAuditCheckpoint signs a closed audit segment checkpoint.
	SignAuditCheckpoint(keyID, sequence, prevDigest, segmentDigest string) ([]byte, error)

	// SignBackupManifest signs a backup manifest.
	SignBackupManifest(keyID string, releaseEpoch, generation int, prevManifestDigest, manifestDigest string) ([]byte, error)

	// Reseal re-wraps root metadata under a new policy.
	Reseal(policy []byte) ([]byte, error)

	// Production returns true for hardware providers.
	// Softtest provider must return false.
	Production() bool
}

// ---------- softtest provider ----------

// softtestAESKey is a hardcoded 32-byte AES-256 key for
// testing only. SofttestProvider refuses Production()=true.
// Real TPM or PKCS#11 providers never hold this key.
var softtestAESKey = []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ123456")

type SofttestProvider struct {
	id string
}

func NewSofttest(id string) *SofttestProvider {
	return &SofttestProvider{id: id}
}

func (p *SofttestProvider) Status() (Status, error) {
	return Status{
		ID:         p.id,
		Healthy:    true,
		Capability: "softtest-aes256-gcm",
	}, nil
}

func (p *SofttestProvider) Wrap(plaintext, aad []byte) ([]byte, error) {
	nonce := make([]byte, GCMNonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(softtestAESKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	ciphertext := aead.Seal(nil, nonce, plaintext, aad)
	// blob format: nonce || ciphertext
	return append(nonce, ciphertext...), nil
}

func (p *SofttestProvider) Unwrap(blob, aad []byte) ([]byte, error) {
	if len(blob) < GCMNonceSize {
		return nil, errors.New("blob too short")
	}
	nonce := blob[:GCMNonceSize]
	ciphertext := blob[GCMNonceSize:]

	block, err := aes.NewCipher(softtestAESKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plaintext, err := aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

func (p *SofttestProvider) SignAuditCheckpoint(_, _, _, _ string) ([]byte, error) {
	return []byte("softtest-sig"), nil
}

func (p *SofttestProvider) SignBackupManifest(_ string, _, _ int, _, _ string) ([]byte, error) {
	return []byte("softtest-sig"), nil
}

func (p *SofttestProvider) Reseal(policy []byte) ([]byte, error) {
	return policy, nil
}

func (p *SofttestProvider) Production() bool {
	return false
}

// Compile-time interface check.
var _ Provider = (*SofttestProvider)(nil)
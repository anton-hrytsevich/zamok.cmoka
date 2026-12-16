// Package store provides an in-memory secret store
// for the Phase 1 synthetic broker.
package store

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound     = errors.New("store: secret not found")
	ErrNotActive    = errors.New("store: secret version not active")
	ErrInvalidState = errors.New("store: invalid state transition")
	ErrNotStaged    = errors.New("store: record is not staged")
	ErrReleasable   = errors.New("store: secret is not releasable")
)

// Store is an in-memory map of SecretRecords.
// Thread-safe via sync.RWMutex.
type Store struct {
	mu    sync.RWMutex
	items map[string]*SecretRecord
}

func New() *Store {
	return &Store{items: make(map[string]*SecretRecord)}
}

// GetActive returns a copy of the active or AVAILABLE record.
// Returns ErrNotFound or ErrNotActive on mismatch.
func (s *Store) GetActive(id string) (*SecretRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	if r.State != StateActive && r.State != StateAvailable {
		return nil, ErrNotActive
	}
	cpy := r.copy()
	return &cpy, nil
}

// Leak returns ciphertext for releasable secrets.
// Only for secret.release; returns ErrReleasable if blocked.
func (s *Store) Leak(id string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	if !r.Releasable {
		return nil, ErrReleasable
	}
	return r.Ciphertext, nil
}

// List returns copies of every stored record.
func (s *Store) List() []SecretRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]SecretRecord, 0, len(s.items))
	for _, r := range s.items {
		out = append(out, r.copy())
	}
	return out
}

// Put inserts a record. Fails if an active record exists with same ID.
func (s *Store) Put(r SecretRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, exists := s.items[r.ID]
	if exists && existing.State == StateActive {
		return ErrInvalidState
	}
	r.CreatedAt = time.Now().UTC()
	cpy := r.copy()
	s.items[r.ID] = &cpy
	return nil
}

// Stage marks an active record as staged (pre-rotation).
func (s *Store) Stage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.items[id]
	if !ok {
		return ErrNotFound
	}
	if r.State != StateActive {
		return ErrInvalidState
	}
	r.State = StateStaged
	return nil
}

// Activate moves a staged record to active.
func (s *Store) Activate(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.items[id]
	if !ok {
		return ErrNotFound
	}
	if r.State != StateStaged {
		return ErrNotStaged
	}
	r.State = StateActive
	now := time.Now().UTC()
	r.ActivatedAt = &now
	return nil
}

// Revoke marks a record revoked.
func (s *Store) Revoke(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.items[id]
	if !ok {
		return ErrNotFound
	}
	r.State = StateRevoked
	return nil
}

// copy returns a shallow+deep copy safe for concurrent access.
func (r *SecretRecord) copy() SecretRecord {
	cpy := *r
	if r.ActivatedAt != nil {
		cpy.ActivatedAt = new(time.Time)
		*cpy.ActivatedAt = *r.ActivatedAt
	}
	cpy.WrappedDEK = cloneSlice(r.WrappedDEK)
	cpy.Ciphertext = cloneSlice(r.Ciphertext)
	cpy.Nonce = cloneSlice(r.Nonce)
	return cpy
}

func cloneSlice(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

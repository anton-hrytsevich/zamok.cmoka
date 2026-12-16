// Package policy enforces TOML-based authorization rules
// for the broker socket. Phase 1: exact-string matching only.
package policy

import (
	"errors"
	"slices"
)

var ErrDenied = errors.New("policy: operation denied")

// Enforcer loads a Policy and checks caller access.
type Enforcer struct {
	policy *Policy
}

// NewEnforcer validates and wraps a policy.
func NewEnforcer(p *Policy) (*Enforcer, error) {
	if p == nil {
		return nil, errors.New("policy: nil")
	}
	if p.ReleaseEpoch < 1 {
		return nil, errors.New("policy: release_epoch must be >= 1")
	}
	for _, b := range p.Bindings {
		if b.UID == 0 {
			return nil, errors.New("policy: UID 0 is forbidden")
		}
		if b.Service == "" {
			return nil, errors.New("policy: binding missing service name")
		}
	}
	return &Enforcer{policy: p}, nil
}

// Authorize checks whether uid may perform operation on secretID.
// secretID may be empty for operations that don't use secrets.
func (e *Enforcer) Authorize(uid uint32, operation, secretID string) error {
	for _, b := range e.policy.Bindings {
		if b.UID != uid {
			continue
		}
		// Check deny list first.
		for _, d := range b.Deny {
			if d == operation || d == "*" {
				return ErrDenied
			}
			if d == secretID {
				return ErrDenied
			}
		}
		// Check allow list.
		for _, a := range b.Allow {
			if a.Operation == operation {
				if a.SecretID == "" || a.SecretID == secretID {
					return nil
				}
			}
		}
	}
	return ErrDenied
}

// AllowedOperations returns all operations across every binding.
func (e *Enforcer) AllowedOperations() []string {
	var ops []string
	seen := make(map[string]bool)
	for _, b := range e.policy.Bindings {
		for _, a := range b.Allow {
			if !seen[a.Operation] {
				seen[a.Operation] = true
				ops = append(ops, a.Operation)
			}
		}
	}
	slices.Sort(ops)
	return ops
}

// SecretIDsFor returns the secret IDs a UID is allowed to access.
func (e *Enforcer) SecretIDsFor(uid uint32) []string {
	var ids []string
	seen := make(map[string]bool)
	for _, b := range e.policy.Bindings {
		if b.UID != uid {
			continue
		}
		for _, a := range b.Allow {
			if a.SecretID != "" && !seen[a.SecretID] {
				seen[a.SecretID] = true
				ids = append(ids, a.SecretID)
			}
		}
	}
	return ids
}

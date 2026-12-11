// Package triad implements the three-actor security test suite.
//
// Sender (Go)   — legitimate caller, releases a secret
// Receiver (Go) — simulates Python client getting the value
// Thief (Go)    — attacker trying to break the security model
//
// Phase 0: all tests run via SofttestProvider, no hardware needed.
// Phase 1+: real Unix sockets, real daemon, real Python client.
//
// The Thief tests prove: wrong AAD fails, non-releasable stays
// non-releasable, forbidden ops stay forbidden.
package triad

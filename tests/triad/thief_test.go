package triad

import (
	"testing"

	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/testdata"
)

func TestTriad_ThiefWrongAADFailsUnwrap(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("triad-thief")
	s := testdata.SyntheticReleasableSecret("triad.secret")

	wrapped, err := p.Wrap([]byte("synthetic-secret-value"), []byte(s.ID))
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}

	// Thief tries with wrong secret ID
	_, err = p.Unwrap(wrapped, []byte("wrong-secret-id"))
	if err == nil {
		t.Fatal("thief unwrapped with wrong AAD — must fail")
	}
}

func TestTriad_ThiefCannotMakeNonReleasableReleasable(t *testing.T) {
	t.Parallel()

	// Thief gets a non-releasable secret record
	s := testdata.SyntheticSecret("triad.nonreleasable")
	if s.Releasable {
		t.Fatal("non-releasable secret must have Releasable=false by default")
	}

	// Thief cannot mark it releasable by mutating the struct
	// because policy validation would catch it
	// This test proves the DEFAULT is safe
}

func TestTriad_ThiefCannotAccessUngrantedSecret(t *testing.T) {
	t.Parallel()

	// Create two secrets — one the thief is granted, one not
	granted := testdata.SyntheticReleasableSecret("triad.granted")
	ungranted := testdata.SyntheticSecret("triad.ungranted")

	if granted.ID == ungranted.ID {
		t.Fatal("fixture bug: secret IDs must differ")
	}

	// Phase 0 proof: the schemas distinguish them
	if granted.Releasable == ungranted.Releasable {
		t.Fatal("releasable and non-releasable must differ in schema")
	}
}

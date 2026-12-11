package triad

import (
	"testing"

	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/testdata"
)

func TestTriad_SenderCanReleaseSecret(t *testing.T) {
	t.Parallel()

	p := provider.NewSofttest("triad-sender")
	s := testdata.SyntheticReleasableSecret("triad.test.cred")

	wrapped, err := p.Wrap([]byte("synthetic-secret-value"), []byte(s.ID))
	if err != nil {
		t.Fatalf("sender wrap failed: %v", err)
	}

	plaintext, err := p.Unwrap(wrapped, []byte(s.ID))
	if err != nil {
		t.Fatalf("sender unwrap failed: %v", err)
	}

	if string(plaintext) != "synthetic-secret-value" {
		t.Fatalf("sender got wrong value: %q", plaintext)
	}
}
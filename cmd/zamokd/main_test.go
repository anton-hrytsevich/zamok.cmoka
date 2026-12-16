package main

import (
	"os/exec"
	"runtime"
	"testing"
)

// TestZamokd_ExitsNonZero tests that Phase 0 stub exits with 1.
func TestZamokd_ExitsNonZero(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on windows: no exec support in this context")
	}
	cmd := exec.Command("go", "run", ".")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected zamokd to exit non-zero")
	}
	if len(out) == 0 {
		t.Fatal("expected stderr output")
	}
}

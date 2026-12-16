package store

import (
	"fmt"
	"testing"
	"time"
)

func mkSecret(id string) SecretRecord {
	return SecretRecord{
		ID:        id,
		Class:     SecretRuntime,
		State:     StateActive,
		Version:   1,
		CreatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	}
}

func TestStore_GetActiveFound(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("test.cred")); err != nil {
		t.Fatal(err)
	}
	r, err := s.GetActive("test.cred")
	if err != nil {
		t.Fatal(err)
	}
	if r.ID != "test.cred" {
		t.Fatalf("got %s, want test.cred", r.ID)
	}
}

func TestStore_GetActiveNotFound(t *testing.T) {
	s := New()
	_, err := s.GetActive("does.not.exist")
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestStore_GetActiveRevokedFails(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("test.cred")); err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke("test.cred"); err != nil {
		t.Fatal(err)
	}
	_, err := s.GetActive("test.cred")
	if err != ErrNotActive {
		t.Fatalf("expected ErrNotActive, got %v", err)
	}
}

func TestStore_PutSameIDFails(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("dup")); err != nil {
		t.Fatal(err)
	}
	err := s.Put(mkSecret("dup"))
	if err != ErrInvalidState {
		t.Fatalf("expected ErrInvalidState, got %v", err)
	}
}

func TestStore_StagedPutOK(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("dup")); err != nil {
		t.Fatal(err)
	}
	if err := s.Stage("dup"); err != nil {
		t.Fatal(err)
	}
	err := s.Put(mkSecret("dup"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestStore_Activate(t *testing.T) {
	s := New()
	var err error
	if err = s.Put(mkSecret("test")); err != nil {
		t.Fatal(err)
	}
	if err = s.Stage("test"); err != nil {
		t.Fatal(err)
	}
	if err = s.Activate("test"); err != nil {
		t.Fatal(err)
	}
	r, err := s.GetActive("test")
	if err != nil {
		t.Fatal(err)
	}
	if r.ActivatedAt == nil {
		t.Fatal("expected non-nil activated_at")
	}
}

func TestStore_ActivateNotStaged(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("test")); err != nil {
		t.Fatal(err)
	}
	err := s.Activate("test")
	if err != ErrNotStaged {
		t.Fatalf("expected ErrNotStaged, got %v", err)
	}
}

func TestStore_StageNotActive(t *testing.T) {
	s := New()
	var err error
	if err = s.Put(mkSecret("test")); err != nil {
		t.Fatal(err)
	}
	if err = s.Revoke("test"); err != nil {
		t.Fatal(err)
	}
	if err = s.Stage("test"); err != ErrInvalidState {
		t.Fatalf("expected ErrInvalidState, got %v", err)
	}
}

func TestStore_LeakReleasable(t *testing.T) {
	s := New()
	r := mkSecret("releasable.cred")
	r.Releasable = true
	r.Ciphertext = []byte("plain-value")
	if err := s.Put(r); err != nil {
		t.Fatal(err)
	}
	val, err := s.Leak("releasable.cred")
	if err != nil {
		t.Fatal(err)
	}
	if string(val) != "plain-value" {
		t.Fatalf("got %q, want plain-value", val)
	}
}

func TestStore_LeakNonReleasable(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("private.cred")); err != nil {
		t.Fatal(err)
	}
	_, err := s.Leak("private.cred")
	if err != ErrReleasable {
		t.Fatalf("expected ErrReleasable, got %v", err)
	}
}

func TestStore_LeakNotFound(t *testing.T) {
	s := New()
	_, err := s.Leak("nope")
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestStore_List(t *testing.T) {
	s := New()
	if err := s.Put(mkSecret("a")); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(mkSecret("b")); err != nil {
		t.Fatal(err)
	}
	all := s.List()
	if len(all) != 2 {
		t.Fatalf("expected 2, got %d", len(all))
	}
}

func TestStore_ConcurrentSafe(t *testing.T) {
	s := New()
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(n int) {
			id := fmt.Sprintf("conc.%d", n)
			_ = s.Put(mkSecret(id))
			_, _ = s.GetActive(id) // errors expected in concurrent setup
			done <- true
		}(i)
	}
	for i := 0; i < 10; i++ {
		<-done
	}
	all := s.List()
	if len(all) != 10 {
		t.Fatalf("expected 10, got %d", len(all))
	}
}

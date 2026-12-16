package provider

import (
	"testing"
)

// ---------- softtest ----------

func TestSofttest_NewAndID(t *testing.T) {
	p := NewSofttest("my-provider")
	s, err := p.Status()
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "my-provider" {
		t.Fatalf("expected id 'my-provider', got %q", s.ID)
	}
}

func TestSofttest_StatusHealthy(t *testing.T) {
	p := NewSofttest("t")
	s, err := p.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !s.Healthy {
		t.Fatal("softtest should be healthy")
	}
}

func TestSofttest_ProductionFalse(t *testing.T) {
	p := NewSofttest("t")
	if p.Production() {
		t.Fatal("softtest must not be production")
	}
}

func TestSofttest_Capability(t *testing.T) {
	p := NewSofttest("t")
	s, _ := p.Status()
	if s.Capability != "softtest-aes256-gcm" {
		t.Fatalf("expected softtest-aes256-gcm, got %s", s.Capability)
	}
}

// ---------- wrap/unwrap ----------

func TestSofttest_WrapUnwrapRoundTrip(t *testing.T) {
	p := NewSofttest("test-wrap")
	original := []byte("telegram.bot.token-ABCDEF123456")
	aad := []byte("secret-id:telegram.bot.runtime")

	wrapped, err := p.Wrap(original, aad)
	if err != nil {
		t.Fatalf("Wrap failed: %v", err)
	}

	plaintext, err := p.Unwrap(wrapped, aad)
	if err != nil {
		t.Fatalf("Unwrap failed: %v", err)
	}

	if string(plaintext) != string(original) {
		t.Fatalf("roundtrip: got %q, want %q", plaintext, original)
	}
}

func TestSofttest_WrapTwiceDifferentNonces(t *testing.T) {
	p := NewSofttest("t")
	aad := []byte("aad")

	w1, _ := p.Wrap([]byte("secret"), aad)
	w2, _ := p.Wrap([]byte("secret"), aad)

	if len(w1) < 13 || len(w2) < 13 {
		t.Fatal("wrapped blobs too short")
	}
	// Nonces are the first 12 bytes — they must differ (randomly generated).
	nonce1 := w1[:GCMNonceSize]
	nonce2 := w2[:GCMNonceSize]
	if string(nonce1) == string(nonce2) {
		t.Fatal("two wraps produced same nonce — random is broken")
	}
}

// ---------- AAD enforcement ----------

func TestSofttest_WrapWrongAADFails(t *testing.T) {
	p := NewSofttest("test-wrap")
	original := []byte("secret-value")
	wrapAAD := []byte("correct-aad")
	unwrapAAD := []byte("wrong-aad")

	wrapped, err := p.Wrap(original, wrapAAD)
	if err != nil {
		t.Fatalf("Wrap failed: %v", err)
	}

	_, err = p.Unwrap(wrapped, unwrapAAD)
	if err == nil {
		t.Fatal("Unwrap with wrong AAD must fail")
	}
}

func TestSofttest_WrapEmptyAAD(t *testing.T) {
	p := NewSofttest("t")
	wrapped, err := p.Wrap([]byte("secret"), nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := p.Unwrap(wrapped, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "secret" {
		t.Fatalf("got %q", plain)
	}
}

// ---------- blob validation ----------

func TestSofttest_ShortBlobFails(t *testing.T) {
	p := NewSofttest("test-short")
	_, err := p.Unwrap([]byte("too-short"), nil)
	if err == nil {
		t.Fatal("Unwrap with blob < GCMNonceSize must fail")
	}
}

func TestSofttest_EmptyBlobFails(t *testing.T) {
	p := NewSofttest("t")
	_, err := p.Unwrap([]byte{}, nil)
	if err == nil {
		t.Fatal("empty blob must fail")
	}
}

func TestSofttest_NilBlobFails(t *testing.T) {
	p := NewSofttest("t")
	_, err := p.Unwrap(nil, nil)
	if err == nil {
		t.Fatal("nil blob must fail")
	}
}

func TestSofttest_WrongContentFails(t *testing.T) {
	p := NewSofttest("t")
	// Blob with valid 12-byte nonce but garbage ciphertext.
	blob := make([]byte, GCMNonceSize+16)
	_, err := p.Unwrap(blob, []byte("aad"))
	if err == nil {
		t.Fatal("garbage ciphertext must fail AEAD authentication")
	}
}

// ---------- signing ----------

func TestSofttest_SignAuditCheckpoint(t *testing.T) {
	p := NewSofttest("t")
	sig, err := p.SignAuditCheckpoint("aud-key", "1", "prev-digest", "seg-digest")
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) == 0 {
		t.Fatal("signature must not be empty")
	}
}

func TestSofttest_SignBackupManifest(t *testing.T) {
	p := NewSofttest("t")
	sig, err := p.SignBackupManifest("bak-key", 1, 1, "prev", "manifest")
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) == 0 {
		t.Fatal("signature must not be empty")
	}
}

// ---------- reseal ----------

func TestSofttest_ResealReturnsInput(t *testing.T) {
	p := NewSofttest("t")
	policy := []byte("test-policy-data")
	result, err := p.Reseal(policy)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != string(policy) {
		t.Fatal("reseal must return same policy data")
	}
}

// ---------- multiple instances ----------

func TestSofttest_MultipleInstancesIndependent(t *testing.T) {
	p1 := NewSofttest("p1")
	p2 := NewSofttest("p2")

	s1, _ := p1.Status()
	s2, _ := p2.Status()
	if s1.ID != "p1" || s2.ID != "p2" {
		t.Fatal("instances must have independent IDs")
	}
}

// ---------- large payload ----------

func TestSofttest_WrapLargePayload(t *testing.T) {
	p := NewSofttest("t")
	large := make([]byte, 100*1024) // 100 KiB
	for i := range large {
		large[i] = byte(i % 256)
	}
	wrapped, err := p.Wrap(large, []byte("aad"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := p.Unwrap(wrapped, []byte("aad"))
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != len(large) {
		t.Fatalf("length mismatch: %d vs %d", len(plain), len(large))
	}
}

// ---------- multiple wraps/unwraps ----------

func TestSofttest_ManyWraps(t *testing.T) {
	p := NewSofttest("t")
	for i := 0; i < 50; i++ {
		payload := []byte{byte(i), byte(i >> 8), byte(i >> 16)}
		w, err := p.Wrap(payload, []byte("aad"))
		if err != nil {
			t.Fatalf("wrap %d: %v", i, err)
		}
		plain, err := p.Unwrap(w, []byte("aad"))
		if err != nil {
			t.Fatalf("unwrap %d: %v", i, err)
		}
		if len(plain) != 3 {
			t.Fatalf("unwrap %d: length %d", i, len(plain))
		}
	}
}

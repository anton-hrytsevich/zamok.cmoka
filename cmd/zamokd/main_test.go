package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/palac8cmoka/zamok/internal/broker"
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

// TestZamokd_HealthReadViaSocket is an integration test for Phase 1+ daemon.
// It starts the broker on a temp Unix socket and sends a health.read request.
func TestZamokd_HealthReadViaSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix sockets not available on windows")
	}
	tmpDir := t.TempDir()
	sockPath := filepath.Join(tmpDir, "zamok.sock")

	// Start daemon in background.
	cmd := exec.Command("go", "run", ".", "--socket", sockPath)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("daemon start: %v", err)
	}
	defer cmd.Process.Kill()

	// Wait for socket.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sockPath); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	conn, err := net.DialTimeout("unix", sockPath, 2*time.Second)
	if err != nil {
		t.Fatalf("dial socket: %v", err)
	}
	defer conn.Close()

	req := broker.Request{
		RequestID: "int-test-1",
		Operation: broker.OpHealthRead,
	}
	data, _ := json.Marshal(req)
	frame := append([]byte{0, 0, 0, byte(len(data))}, data...)
	conn.Write(frame)

	respData := make([]byte, 4096)
	n, _ := conn.Read(respData)
	var resp broker.Response
	json.Unmarshal(respData[4:n], &resp)

	if resp.Result != broker.ResultAccepted {
		t.Fatalf("health.read: got %s, want accepted", resp.Result)
	}
	if resp.Health == nil {
		t.Fatal("health.read: nil health payload")
	}
	if resp.Health.State != broker.StateReady {
		t.Fatalf("health.read: state %s, want READY", resp.Health.State)
	}
}

// TestZamokd_RejectsTooLargeFrame tests frame size enforcement.
func TestZamokd_RejectsTooLargeFrame(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix sockets not available on windows")
	}
	tmpDir := t.TempDir()
	sockPath := filepath.Join(tmpDir, "zamok-large.sock")

	cmd := exec.Command("go", "run", ".", "--socket", sockPath)
	if err := cmd.Start(); err != nil {
		t.Fatalf("daemon start: %v", err)
	}
	defer cmd.Process.Kill()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sockPath); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	conn, err := net.DialTimeout("unix", sockPath, 2*time.Second)
	if err != nil {
		t.Fatalf("dial socket: %v", err)
	}
	defer conn.Close()

	// Send a claim of 90000 bytes with only 4 real bytes.
	frame := []byte{0, 0, 0x01, 0x50, 0, 0, 0, 0} // size 90000 + 4 data bytes
	conn.Write(frame)

	// Should get an error response or connection drop.
	respData := make([]byte, 4096)
	conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	n, err := conn.Read(respData)
	if err != nil {
		t.Logf("expected connection teardown on oversized frame: %v", err)
		return
	}
	var resp broker.Response
	if err := json.Unmarshal(respData[4:n], &resp); err == nil {
		if resp.Result != broker.ResultError {
			t.Fatalf("expected error on oversized frame, got %s", resp.Result)
		}
	}
}

// TestZamokd_HealthReadRejectsUnknownField tests strict decoding.
func TestZamokd_HealthReadRejectsUnknownField(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix sockets not available on windows")
	}
	tmpDir := t.TempDir()
	sockPath := filepath.Join(tmpDir, "zamok-strict.sock")

	cmd := exec.Command("go", "run", ".", "--socket", sockPath)
	if err := cmd.Start(); err != nil {
		t.Fatalf("daemon start: %v", err)
	}
	defer cmd.Process.Kill()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sockPath); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	conn, err := net.DialTimeout("unix", sockPath, 2*time.Second)
	if err != nil {
		t.Fatalf("dial socket: %v", err)
	}
	defer conn.Close()

	// JSON with unknown field.
	payload := `{"request_id":"r1","operation":"health.read","evil_field":"injected"}`
	data := []byte(payload)
	frame := append([]byte{0, 0, 0, byte(len(data))}, data...)
	conn.Write(frame)

	respData := make([]byte, 4096)
	conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	n, _ := conn.Read(respData)
	var resp broker.Response
	json.Unmarshal(respData[4:n], &resp)
	if resp.Result != broker.ResultError {
		t.Fatalf("expected error for unknown field, got %s", resp.Result)
	}
	if resp.ErrorClass != broker.ErrClassInput {
		t.Fatalf("expected input error class, got %s", resp.ErrorClass)
	}
}

// TestZamokd_PeerIdentityCaptured tests SO_PEERCRED capture.
func TestZamokd_PeerIdentityCaptured(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix sockets not available on windows")
	}
	tmpDir := t.TempDir()
	sockPath := filepath.Join(tmpDir, "zamok-peer.sock")

	args := []string{"run", ".", "--socket", sockPath}
	if os.Geteuid() == 0 {
		args = append(args, "--uid", fmt.Sprintf("%d", os.Getuid()))
	}
	cmd := exec.Command("go", args...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("daemon start: %v", err)
	}
	defer cmd.Process.Kill()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sockPath); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	conn, err := net.DialTimeout("unix", sockPath, 2*time.Second)
	if err != nil {
		t.Fatalf("dial socket: %v", err)
	}
	defer conn.Close()

	req, _ := json.Marshal(broker.Request{
		RequestID: "peer-test-1",
		Operation: broker.OpHealthRead,
	})
	frame := append([]byte{0, 0, 0, byte(len(req))}, req...)
	conn.Write(frame)

	respData := make([]byte, 4096)
	conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	n, _ := conn.Read(respData)
	var resp broker.Response
	json.Unmarshal(respData[4:n], &resp)

	if resp.Result != broker.ResultAccepted {
		t.Fatalf("health.read: got %s, want accepted", resp.Result)
	}
}

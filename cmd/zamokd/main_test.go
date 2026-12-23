package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/palac8cmoka/zamok/internal/broker"
)

var (
	binDir  string
	binPath string
	binErr  error
)

func TestMain(m *testing.M) {
	binDir, binErr = os.MkdirTemp("", "zamokd-test-")
	if binErr == nil {
		name := "zamokd"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		binPath = filepath.Join(binDir, name)
		build := exec.Command("go", "build", "-o", binPath, ".")
		if out, err := build.CombinedOutput(); err != nil {
			binErr = errors.New(string(out))
		}
	}
	code := m.Run()
	_ = os.RemoveAll(binDir)
	os.Exit(code)
}

func binary(t *testing.T) string {
	t.Helper()
	if binErr != nil {
		t.Fatalf("go build failed: %v", binErr)
	}
	return binPath
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(binary(t), args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return 0, stdout.String(), stderr.String()
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("exec failed: %v", err)
	}
	return exitErr.ExitCode(), stdout.String(), stderr.String()
}

func decodeResp(t *testing.T, stdout string) broker.Response {
	t.Helper()
	var resp broker.Response
	if err := json.Unmarshal([]byte(stdout), &resp); err != nil {
		t.Fatalf("decode response %q: %v", stdout, err)
	}
	return resp
}

func TestRun_Help(t *testing.T) {
	for _, arg := range []string{"-h", "--help", "help"} {
		code, stdout, stderr := runCLI(t, arg)
		if code != 0 {
			t.Fatalf("%s: exit = %d, want 0", arg, code)
		}
		if stderr != "" {
			t.Fatalf("%s: unexpected stderr: %q", arg, stderr)
		}
		for _, op := range broker.AllowedOperations() {
			if !strings.Contains(stdout, op) {
				t.Errorf("%s: usage missing %s", arg, op)
			}
		}
	}
}

func TestRun_UsageErrors(t *testing.T) {
	cases := [][]string{
		{},
		{"secret.get", "-uid", "1001"},
		{"secret.list", "-uid", "1001"},
		{"does.not.exist", "-uid", "1001"},
		{broker.OpHealthRead},
		{broker.OpHealthRead, "-uid", "0"},
		{broker.OpHealthRead, "-uid", "4294967296"},
		{broker.OpHealthRead, "-uid", "1001", "-pid", "4294967296"},
		{broker.OpHealthRead, "-uid", "1001", "extra"},
		{broker.OpHealthRead, "-uid", "1001", "-badflag"},
		{broker.OpHealthRead, "-uid", "1001", "-param", "token=abc"},
		{broker.OpHealthRead, "-uid", "1001", "-param", "password=abc"},
		{broker.OpHealthRead, "-uid", "1001", "-param", "unknown=abc"},
		{broker.OpHealthRead, "-uid", "1001", "-param", "secret_id="},
		{broker.OpHealthRead, "-uid", "1001", "-param", "secret_id=a b"},
	}
	for _, args := range cases {
		code, stdout, stderr := runCLI(t, args...)
		if code != 2 {
			t.Errorf("args %v: exit = %d, want 2", args, code)
		}
		if stdout != "" {
			t.Errorf("args %v: unexpected stdout %q", args, stdout)
		}
		if !strings.Contains(stderr, "usage: zamokd") {
			t.Errorf("args %v: missing usage in stderr %q", args, stderr)
		}
	}
}

func TestRun_HealthRead(t *testing.T) {
	code, stdout, stderr := runCLI(t,
		broker.OpHealthRead, "-uid", "1003", "-request-id", "r1")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
	}
	resp := decodeResp(t, stdout)
	if resp.Result != broker.ResultAccepted || resp.RequestID != "r1" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.AuditID == "" || resp.Health == nil {
		t.Fatalf("missing audit/health: %+v", resp)
	}
	if resp.Health.State != broker.StateReady {
		t.Fatalf("state = %s, want READY", resp.Health.State)
	}
	if !strings.Contains(stderr, "audit:") {
		t.Fatalf("missing audit log: %q", stderr)
	}
}

func TestRun_GeneratedRequestID(t *testing.T) {
	code, stdout, _ := runCLI(t, broker.OpHealthRead, "-uid", "1003")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	resp := decodeResp(t, stdout)
	if !strings.HasPrefix(resp.RequestID, "req-") {
		t.Fatalf("unexpected generated request_id: %q", resp.RequestID)
	}
}

func TestRun_OperationExecute(t *testing.T) {
	code, stdout, _ := runCLI(t, broker.OpOperationExec,
		"-uid", "1001", "-request-id", "r2",
		"-param", "operation=telegram.send-status",
		"-param", "secret_id=telegram.bot.runtime",
		"-param", "message_class=ups.on_battery")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	resp := decodeResp(t, stdout)
	if resp.Result != broker.ResultAccepted || string(resp.Value) != "accepted" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if strings.Contains(stdout, "synthetic-telegram-value") {
		t.Fatal("response leaked synthetic secret value")
	}
}

func TestRun_OperationExecuteDenied(t *testing.T) {
	code, stdout, _ := runCLI(t, broker.OpOperationExec,
		"-uid", "1002", "-request-id", "r3",
		"-param", "operation=telegram.send-status",
		"-param", "secret_id=telegram.bot.runtime")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	resp := decodeResp(t, stdout)
	if resp.Result == broker.ResultAccepted {
		t.Fatalf("expected denial: %+v", resp)
	}
}

func TestRun_MetadataAndRotation(t *testing.T) {
	cases := []struct {
		op     string
		params []string
	}{
		{broker.OpMetadataRead, []string{
			"-param", "secret_id=telegram.bot.runtime",
		}},
		{broker.OpRotationStage, nil},
		{broker.OpRotationActivate, nil},
		{broker.OpRotationRevoke, nil},
	}
	for _, tc := range cases {
		args := append([]string{tc.op, "-uid", "1001"}, tc.params...)
		code, stdout, _ := runCLI(t, args...)
		if code != 0 {
			t.Errorf("%s: exit = %d, want 0", tc.op, code)
		}
		resp := decodeResp(t, stdout)
		if resp.Result != broker.ResultAccepted {
			t.Errorf("%s: result = %s", tc.op, resp.Result)
		}
	}
}

func TestRun_SecretReleasePolicy(t *testing.T) {
	code, stdout, _ := runCLI(t, broker.OpSecretRelease,
		"-uid", "1001", "-param", "secret_id=telegram.bot.runtime")
	if code != 0 {
		t.Fatalf("allowed release: exit = %d, want 0", code)
	}
	if decodeResp(t, stdout).Result != broker.ResultAccepted {
		t.Fatal("allowed release denied")
	}

	code, stdout, _ = runCLI(t, broker.OpSecretRelease,
		"-uid", "1003", "-param", "secret_id=telegram.bot.runtime")
	if code != 1 {
		t.Fatalf("denied release: exit = %d, want 1", code)
	}
	if decodeResp(t, stdout).Result == broker.ResultAccepted {
		t.Fatal("denied release accepted")
	}
}

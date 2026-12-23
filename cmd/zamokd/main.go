// zamokd — runtime secret broker for Palac Cmoka.
//
// CLI entry point: parses arguments and dispatches to
// the existing in-process broker handlers. Synthetic
// fixtures only; no sockets, credentials, or hardware.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/palac8cmoka/zamok/internal/adapters"
	"github.com/palac8cmoka/zamok/internal/broker"
	"github.com/palac8cmoka/zamok/internal/policy"
	"github.com/palac8cmoka/zamok/internal/provider"
	"github.com/palac8cmoka/zamok/internal/store"
)

const (
	exitOK        = 0
	exitDenied    = 1
	exitUsage     = 2
	maxParamValue = 128
)

// paramKeys are the only accepted parameter keys.
// No raw secret value may enter via command arguments.
var paramKeys = map[string]bool{
	"operation":          true,
	"secret_id":          true,
	"message_class":      true,
	"rendered_status_id": true,
	"camera_id":          true,
}

type paramFlags map[string]any

func (p paramFlags) String() string { return fmt.Sprint(map[string]any(p)) }

func (p paramFlags) Set(raw string) error {
	key, val, ok := strings.Cut(raw, "=")
	if !ok || !paramKeys[key] {
		return fmt.Errorf("invalid --param %q", raw)
	}
	if len(val) == 0 || len(val) > maxParamValue || !safeValue(val) {
		return fmt.Errorf("invalid value for --param %s", key)
	}
	p[key] = val
	return nil
}

func safeValue(s string) bool {
	for _, r := range s {
		ok := r >= 'a' && r <= 'z' ||
			r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' ||
			strings.ContainsRune("._:-/", r)
		if !ok {
			return false
		}
	}
	return true
}

type uint32Flag uint32

func (v *uint32Flag) String() string {
	return strconv.FormatUint(uint64(*v), 10)
}

func (v *uint32Flag) Set(s string) error {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return err
	}
	*v = uint32Flag(n)
	return nil
}

type options struct {
	operation string
	requestID string
	peer      broker.PeerIdentity
	params    map[string]any
}

func usageText() string {
	var b strings.Builder
	fmt.Fprintln(&b, "usage: zamokd <operation> [flags]")
	fmt.Fprintln(&b, "operations:")
	for _, op := range broker.AllowedOperations() {
		fmt.Fprintf(&b, "  %s\n", op)
	}
	fmt.Fprintln(&b, "flags:")
	fmt.Fprintln(&b, "  -uid uint         caller UID (required, > 0)")
	fmt.Fprintln(&b, "  -gid uint         caller GID (default: uid)")
	fmt.Fprintln(&b, "  -pid uint         caller PID (audit only)")
	fmt.Fprintln(&b, "  -request-id id    request ID (default: generated)")
	fmt.Fprintln(&b, "  -param name=value  repeatable; allowed names:")
	for _, k := range []string{
		"operation", "secret_id", "message_class",
		"rendered_status_id", "camera_id",
	} {
		fmt.Fprintf(&b, "    %s\n", k)
	}
	return b.String()
}

func parseArgs(args []string) (options, error) {
	var opts options
	if len(args) == 0 {
		return opts, errors.New("missing operation")
	}
	opts.operation = args[0]
	if opts.operation == "-h" || opts.operation == "--help" ||
		opts.operation == "help" {
		return opts, nil
	}
	if !allowedOperation(opts.operation) {
		return opts, fmt.Errorf("unknown operation: %s", opts.operation)
	}

	fs := flag.NewFlagSet("zamokd", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var uid, gid, pid uint32Flag
	fs.Var(&uid, "uid", "caller UID")
	fs.Var(&gid, "gid", "caller GID")
	fs.Var(&pid, "pid", "caller PID")
	fs.StringVar(&opts.requestID, "request-id", "", "request ID")
	params := paramFlags{}
	fs.Var(params, "param", "key=value parameter")

	if err := fs.Parse(args[1:]); err != nil {
		return opts, err
	}
	if fs.NArg() != 0 {
		return opts, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if uid == 0 {
		return opts, errors.New("uid must be in 1..4294967295")
	}
	if gid == 0 {
		gid = uid
	}
	opts.peer = broker.PeerIdentity{
		UID: uint32(uid),
		GID: uint32(gid),
		PID: uint32(pid),
	}
	opts.params = params
	return opts, nil
}

func allowedOperation(op string) bool {
	for _, a := range broker.AllowedOperations() {
		if a == op {
			return true
		}
	}
	return false
}

func newRequestID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "req-" + hex.EncodeToString(b), nil
}

// newBroker wires synthetic fixtures to the existing handlers.
func newBroker(logger *log.Logger) (*broker.Broker, error) {
	st := store.New()
	pol, err := policy.NewEnforcer(&policy.Policy{
		ReleaseEpoch: 1,
		Bindings: []policy.Binding{
			{
				UID:     1001,
				Service: "palac-telegram",
				Allow: []policy.Allow{
					{Operation: broker.OpHealthRead},
					{Operation: broker.OpOperationExec},
					{Operation: broker.OpMetadataRead},
					{Operation: broker.OpSecretRelease},
					{Operation: broker.OpRotationStage},
					{Operation: broker.OpRotationActivate},
					{Operation: broker.OpRotationRevoke},
					{Operation: string(adapters.OpTelegramSendStatus),
						SecretID: "telegram.bot.runtime"},
					{Operation: string(adapters.OpHikvisionReadStatus),
						SecretID: "telegram.bot.runtime"},
				},
			},
			{
				UID:     1002,
				Service: "palac-ups",
				Allow: []policy.Allow{
					{Operation: broker.OpHealthRead},
					{Operation: broker.OpOperationExec},
					{Operation: string(adapters.OpUPSPollReadonly),
						SecretID: "ups.snmp.readonly"},
				},
			},
			{
				UID:     1003,
				Service: "hss-gateway",
				Allow: []policy.Allow{
					{Operation: broker.OpHealthRead},
				},
				Deny: []string{broker.OpSecretRelease},
			},
		},
	})
	if err != nil {
		return nil, err
	}

	prov := provider.NewSofttest("zamokd-synthetic")
	records := []struct {
		id         string
		value      string
		releasable bool
	}{
		{"telegram.bot.runtime", "synthetic-telegram-value", true},
		{"ups.snmp.readonly", "synthetic-ups-value", false},
	}
	for _, rec := range records {
		plain := []byte(rec.value)
		var wrapped []byte
		wrapped, err = prov.Wrap(plain, []byte(rec.id))
		if err != nil {
			return nil, err
		}
		if err = st.Put(store.SecretRecord{
			ID:         rec.id,
			Class:      store.SecretRuntime,
			State:      store.StateActive,
			Releasable: rec.releasable,
			Version:    1,
			WrappedDEK: wrapped,
			Ciphertext: plain,
			AEADAlgo:   "AES-256-GCM",
		}); err != nil {
			return nil, err
		}
	}

	adpts := []adapters.Adapter{
		&adapters.FakeTelegramAdapter{},
		&adapters.FakeHikvisionAdapter{},
		&adapters.FakeUPSAdapter{},
	}
	return broker.New(st, pol, prov, adpts, logger), nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "zamokd: %v\n", err)
		fmt.Fprint(stderr, usageText())
		return exitUsage
	}
	if opts.operation == "help" || opts.operation == "-h" ||
		opts.operation == "--help" {
		fmt.Fprint(stdout, usageText())
		return exitOK
	}

	requestID := opts.requestID
	if requestID == "" {
		requestID, err = newRequestID()
		if err != nil {
			fmt.Fprintf(stderr, "zamokd: request id: %v\n", err)
			return exitDenied
		}
	}

	b, err := newBroker(log.New(stderr, "", 0))
	if err != nil {
		fmt.Fprintf(stderr, "zamokd: init: %v\n", err)
		return exitDenied
	}
	resp := b.Handle(opts.peer, broker.Request{
		RequestID:  requestID,
		Operation:  opts.operation,
		Parameters: opts.params,
	})
	if err = json.NewEncoder(stdout).Encode(resp); err != nil {
		fmt.Fprintf(stderr, "zamokd: encode: %v\n", err)
		return exitDenied
	}
	if resp.Result != broker.ResultAccepted {
		return exitDenied
	}
	return exitOK
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// Package broker defines the Unix-socket broker protocol:
// request/response frames and operation dispatch.
package broker

// ---------- transport ----------

// Frame is a length-prefixed UTF-8 JSON message.
// Maximum size: 64 KiB.
const MaxFrameSize = 65536

// ---------- request ----------

// Request is the canonical structure for every operation.
// Unknown fields are rejected.
//
// TODO(phase1): replace Parameters with typed per-operation
// parameter structs + strict decoder that rejects unknown fields.
type Request struct {
	RequestID   string         `json:"request_id"`
	Operation   string         `json:"operation"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

// Required operations.
const (
	OpHealthRead       = "health.read"
	OpMetadataRead     = "metadata.read"
	OpOperationExec    = "operation.execute"
	OpSecretRelease    = "secret.release"
	OpRotationStage    = "rotation.stage"
	OpRotationActivate = "rotation.activate"
	OpRotationRevoke   = "rotation.revoke"
)

// Forbidden operations.
const (
	OpSecretGet  = "secret.get"
	OpSecretList = "secret.list"
)

// allowedOps is the internal set of permitted operations.
var allowedOps = []string{
	OpHealthRead,
	OpMetadataRead,
	OpOperationExec,
	OpSecretRelease,
	OpRotationStage,
	OpRotationActivate,
	OpRotationRevoke,
}

// AllowedOperations returns a copy of the permitted set.
func AllowedOperations() []string {
	return append([]string{}, allowedOps...)
}

// ---------- response ----------

type ResponseResult string

const (
	ResultAccepted      ResponseResult = "accepted"
	ResultDenied        ResponseResult = "denied"
	ResultError         ResponseResult = "error"
	ResultIndeterminate ResponseResult = "indeterminate"
	ResultLocked        ResponseResult = "locked"
)

type ResponseErrorClass string

const (
	ErrClassAuth     ResponseErrorClass = "authorization"
	ErrClassInput    ResponseErrorClass = "input"
	ErrClassProvider ResponseErrorClass = "provider"
	ErrClassStore    ResponseErrorClass = "store"
	ErrClassTimeout  ResponseErrorClass = "timeout"
	ErrClassInternal ResponseErrorClass = "internal"
)

// Response is the canonical response.
type Response struct {
	RequestID            string              `json:"request_id"`
	Result               ResponseResult      `json:"result"`
	AuditID              string              `json:"audit_id,omitempty"`
	ProviderSecretVersion int                `json:"provider_secret_version,omitempty"`
	ErrorClass           ResponseErrorClass  `json:"error_class,omitempty"`
	ErrorDetail          string              `json:"error_detail,omitempty"`
	Value                []byte              `json:"value,omitempty"`        // secret.release only; broker clears after send
	Version              int                 `json:"version,omitempty"`      // secret.release / rotation.*
	State                string              `json:"state,omitempty"`        // metadata.read / rotation.revoke
	Health               *HealthPayload      `json:"health,omitempty"`       // health.read
}

// ---------- health ----------

type BrokerState string

const (
	StateBooting  BrokerState = "BOOTING"
	StateLocked   BrokerState = "LOCKED"
	StateReady    BrokerState = "READY"
	StateDegraded BrokerState = "DEGRADED"
	StateRotating BrokerState = "ROTATING"
	StateRecovery BrokerState = "RECOVERY"
)

type ProviderHealth string

const (
	ProviderHealthy       ProviderHealth = "healthy"
	ProviderUnavailable   ProviderHealth = "unavailable"
	ProviderError         ProviderHealth = "error"
)

type HealthPayload struct {
	State          BrokerState     `json:"state"`
	ProviderHealth ProviderHealth  `json:"provider_health"`
	BuildVersion   string          `json:"build_version"`
	PolicyDigest   string          `json:"policy_digest"`
	ProviderID     string          `json:"provider_id"`
	UptimeSec      int64           `json:"uptime_seconds"`
}

// ---------- peer identity ----------

type PeerIdentity struct {
	UID uint32 `json:"uid"`
	GID uint32 `json:"gid"`
	PID uint32 `json:"pid"`
}
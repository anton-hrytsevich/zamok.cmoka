// Package adapters defines the adapter interface and
// the three Phase 0 fake adapters.
package adapters

type Operation string

const (
	OpTelegramSendStatus     Operation = "telegram.send-status"
	OpHikvisionReadStatus    Operation = "hikvision.read-status"
	OpHikvisionFetchSnapshot Operation = "hikvision.fetch-snapshot"
	OpUPSPollReadonly        Operation = "ups.poll-readonly"
)

type AdapterResult struct {
	Status   string         `json:"status"`
	Redacted map[string]any `json:"redacted"`
}

type Adapter interface {
	Operation() Operation
	Execute(params map[string]any, secret []byte) (*AdapterResult, error)
}

// ---------- fake Telegram adapter ----------

type FakeTelegramAdapter struct{}

func (a *FakeTelegramAdapter) Operation() Operation { return OpTelegramSendStatus }

func (a *FakeTelegramAdapter) Execute(params map[string]any, secret []byte) (*AdapterResult, error) {
	return &AdapterResult{
		Status:   "accepted",
		Redacted: map[string]any{"message_class": params["message_class"]},
	}, nil
}

// ---------- fake Hikvision adapter ----------

type FakeHikvisionAdapter struct{}

func (a *FakeHikvisionAdapter) Operation() Operation { return OpHikvisionReadStatus }

func (a *FakeHikvisionAdapter) Execute(params map[string]any, secret []byte) (*AdapterResult, error) {
	return &AdapterResult{
		Status:   "ok",
		Redacted: map[string]any{"camera_id": params["camera_id"]},
	}, nil
}

// ---------- fake UPS adapter ----------

type FakeUPSAdapter struct{}

func (a *FakeUPSAdapter) Operation() Operation { return OpUPSPollReadonly }

func (a *FakeUPSAdapter) Execute(params map[string]any, secret []byte) (*AdapterResult, error) {
	return &AdapterResult{
		Status:   "ok",
		Redacted: map[string]any{"battery_percent": 85},
	}, nil
}

// Compile-time interface checks.
var _ Adapter = (*FakeTelegramAdapter)(nil)
var _ Adapter = (*FakeHikvisionAdapter)(nil)
var _ Adapter = (*FakeUPSAdapter)(nil)

package adapters

import (
	"testing"
)

// ---------- Telegram ----------

func TestFakeTelegramAdapter_Operation(t *testing.T) {
	a := &FakeTelegramAdapter{}
	if a.Operation() != OpTelegramSendStatus {
		t.Fatalf("expected telegram.send-status, got %s", a.Operation())
	}
}

func TestFakeTelegramAdapter_Execute(t *testing.T) {
	a := &FakeTelegramAdapter{}
	result, err := a.Execute(map[string]any{"message_class": "ups.on_battery"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "accepted" {
		t.Fatalf("expected accepted, got %s", result.Status)
	}
}

func TestFakeTelegramAdapter_ExecuteEmptyParams(t *testing.T) {
	a := &FakeTelegramAdapter{}
	result, err := a.Execute(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "accepted" {
		t.Fatalf("expected accepted, got %s", result.Status)
	}
}

func TestFakeTelegramAdapter_RedactedContainsMessageClass(t *testing.T) {
	a := &FakeTelegramAdapter{}
	result, _ := a.Execute(map[string]any{"message_class": "test.alarm"}, nil)
	if result.Redacted["message_class"] != "test.alarm" {
		t.Fatal("redacted must include message_class")
	}
}

// ---------- Hikvision ----------

func TestFakeHikvisionAdapter_Operation(t *testing.T) {
	a := &FakeHikvisionAdapter{}
	if a.Operation() != OpHikvisionReadStatus {
		t.Fatalf("expected hikvision.read-status, got %s", a.Operation())
	}
}

func TestFakeHikvisionAdapter_Execute(t *testing.T) {
	a := &FakeHikvisionAdapter{}
	result, err := a.Execute(map[string]any{"camera_id": "cam1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" {
		t.Fatalf("expected ok, got %s", result.Status)
	}
}

func TestFakeHikvisionAdapter_RedactedContainsCameraID(t *testing.T) {
	a := &FakeHikvisionAdapter{}
	result, _ := a.Execute(map[string]any{"camera_id": "cam-test"}, nil)
	if result.Redacted["camera_id"] != "cam-test" {
		t.Fatal("redacted must include camera_id")
	}
}

// ---------- UPS ----------

func TestFakeUPSAdapter_Operation(t *testing.T) {
	a := &FakeUPSAdapter{}
	if a.Operation() != OpUPSPollReadonly {
		t.Fatalf("expected ups.poll-readonly, got %s", a.Operation())
	}
}

func TestFakeUPSAdapter_Execute(t *testing.T) {
	a := &FakeUPSAdapter{}
	result, err := a.Execute(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" {
		t.Fatalf("expected ok, got %s", result.Status)
	}
}

func TestFakeUPSAdapter_BatteryPercent(t *testing.T) {
	a := &FakeUPSAdapter{}
	result, _ := a.Execute(nil, nil)
	pct, ok := result.Redacted["battery_percent"].(int)
	if !ok {
		t.Fatal("battery_percent must be int")
	}
	if pct < 0 || pct > 100 {
		t.Fatalf("battery_percent out of range: %d", pct)
	}
}

// ---------- compile-time interface checks ----------

func TestAdapterInterfaceSatisfied(t *testing.T) {
	var tg Adapter = (*FakeTelegramAdapter)(nil)
	var hv Adapter = (*FakeHikvisionAdapter)(nil)
	var ups Adapter = (*FakeUPSAdapter)(nil)
	_ = tg
	_ = hv
	_ = ups
}

// ---------- Hikvision snapshot ----------

func TestFakeHikvisionFetchSnapshot_NotYetImplemented(t *testing.T) {
	// Phase 1 does not implement fetch-snapshot; only read-status.
	a := &FakeHikvisionAdapter{}
	if a.Operation() != OpHikvisionReadStatus {
		t.Fatalf("expected hikvision.read-status as default")
	}
}

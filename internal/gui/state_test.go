package gui

import (
	"encoding/json"
	"testing"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestNewSessionStateDefaults(t *testing.T) {
	s := NewSession(0)
	st := s.State()
	if st.Status != StatusIdle {
		t.Fatalf("Status = %q, want %q", st.Status, StatusIdle)
	}
	if st.Scanning || st.Connected || st.Connecting {
		t.Fatalf("unexpected flags: %+v", st)
	}
	if st.Device != nil || st.Battery != nil || st.Version != nil {
		t.Fatalf("unexpected device snapshot: %+v", st)
	}
	if st.Events == nil || len(st.Events) != 0 {
		t.Fatalf("Events = %#v, want empty non-nil slice", st.Events)
	}

	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["status"] != StatusIdle {
		t.Fatalf("json status = %v", decoded["status"])
	}
	events, ok := decoded["events"].([]any)
	if !ok || len(events) != 0 {
		t.Fatalf("json events = %#v, want []", decoded["events"])
	}
	if _, present := decoded["device"]; present {
		t.Fatal("device key should be omitted when disconnected")
	}
}

func seedConnectedSession() *Session {
	s := NewSession(0)
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.status = StatusConnected
	s.connected = true
	s.device = &DeviceInfo{
		Address: "AA:BB:CC:DD:EE:FF", Name: "Buds", Vendor: "standard",
		Model: "QCY Test", ProductSubtitle: "Test Buds", Category: "earphones",
	}
	s.battery = &BatteryView{
		Left:  BatteryLevel{Level: 80, Charging: true},
		Right: BatteryLevel{Level: 70},
		Case:  BatteryLevel{Level: 55},
	}
	s.version = &VersionView{Left: "1.2.3"}
	s.eventLog.Add(LogEntry{Time: "2026-01-01T00:00:00Z", Source: "device", Type: "0x2F", Raw: "500046"})
	return s
}

func TestSessionStateIncludesSnapshot(t *testing.T) {
	s := seedConnectedSession()
	st := s.State()
	if !st.Connected || st.Status != StatusConnected {
		t.Fatalf("state = %+v", st)
	}
	if st.Device == nil || st.Device.Address != "AA:BB:CC:DD:EE:FF" {
		t.Fatalf("device = %+v", st.Device)
	}
	if st.Product == nil || st.Product.Title != "QCY Test" {
		t.Fatalf("product = %+v", st.Product)
	}
	if st.Battery == nil || st.Battery.Left.Level != 80 || !st.Battery.Left.Charging {
		t.Fatalf("battery = %+v", st.Battery)
	}
	if st.Version == nil || st.Version.Left != "1.2.3" {
		t.Fatalf("version = %+v", st.Version)
	}
	if len(st.Events) != 1 || st.Events[0].Raw != "500046" {
		t.Fatalf("events = %+v", st.Events)
	}
}

func TestSortedScanDevices(t *testing.T) {
	in := map[string]ScanDevice{
		"a": {Address: "a", RSSI: -70},
		"b": {Address: "b", RSSI: -40},
		"c": {Address: "c", RSSI: -40, Name: "Alpha"},
	}
	got := sortedScanDevices(in)
	if len(got) != 3 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].Address != "b" || got[1].Address != "c" || got[2].Address != "a" {
		t.Fatalf("order = %v, %v, %v", got[0].Address, got[1].Address, got[2].Address)
	}
}

func TestScanResultsEmptyIsArray(t *testing.T) {
	s := NewSession(0)
	raw, err := json.Marshal(s.ScanResults())
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"scanning":false,"devices":[]}` {
		t.Fatalf("ScanResults JSON = %s", raw)
	}
}

func TestEventLogEntryClassification(t *testing.T) {
	tests := []struct {
		name  string
		event quicky.Event
		want  LogEntry
	}{
		{
			name:  "disconnected is a lifecycle entry",
			event: quicky.Event{Type: quicky.EventDisconnected},
			want:  LogEntry{Source: "app", Type: "connection", Message: "disconnected"},
		},
		{
			name: "raw notification keeps type and characteristic",
			event: quicky.Event{
				Type:           quicky.EventRawNotification,
				Raw:            []byte{0xAA, 0x01},
				Characteristic: "0000fff1-0000-1000-8000-00805f9b34fb",
			},
			want: LogEntry{
				Source:         "device",
				Type:           "raw-notification",
				Raw:            "aa01",
				Characteristic: "0000fff1-0000-1000-8000-00805f9b34fb",
			},
		},
		{
			name: "unsupported keeps type and characteristic",
			event: quicky.Event{
				Type:           quicky.EventUnsupported,
				Raw:            []byte{0x02},
				Characteristic: "0000fff2-0000-1000-8000-00805f9b34fb",
			},
			want: LogEntry{
				Source:         "device",
				Type:           "unsupported",
				Raw:            "02",
				Characteristic: "0000fff2-0000-1000-8000-00805f9b34fb",
			},
		},
		{
			name:  "known command keeps numeric type and cmd id",
			event: quicky.Event{Type: quicky.EventBattery, CmdID: 0x2F, Raw: []byte{0x50, 0x00, 0x46}},
			want: LogEntry{
				Source: "device",
				Type:   "0x2F",
				CmdID:  0x2F,
				Raw:    "500046",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := eventLogEntry(tc.event)
			if got != tc.want {
				t.Fatalf("eventLogEntry() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestMarkDisconnectedGuardsStaleConnection(t *testing.T) {
	s := NewSession(0)
	s.stateMu.Lock()
	s.connectionID = 7
	s.connected = true
	s.status = StatusConnected
	s.device = &DeviceInfo{Address: "AA:BB:CC:DD:EE:FF"}
	s.battery = &BatteryView{Left: BatteryLevel{Level: 80}}
	s.stateMu.Unlock()

	s.markDisconnected(6)
	stale := s.State()
	if !stale.Connected || stale.Device == nil {
		t.Fatalf("stale disconnect cleared state: %+v", stale)
	}

	s.markDisconnected(7)
	current := s.State()
	if current.Connected || current.Status != StatusIdle {
		t.Fatalf("disconnect did not clear connection: %+v", current)
	}
	if current.Device != nil || current.Battery != nil || current.Version != nil {
		t.Fatalf("disconnect left stale device snapshot: %+v", current)
	}
	if current.LastError != "device disconnected" {
		t.Fatalf("LastError = %q", current.LastError)
	}
}

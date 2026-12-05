package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	quicky "github.com/hui1601/Quicky/lib"
)

func testModel() Model {
	return NewModel(nil, Options{Plain: true})
}

func press(t *testing.T, model Model, keys ...string) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, key := range keys {
		updated, next := model.Update(keyMessage(key))
		var ok bool
		model, ok = updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, want Model", updated)
		}
		if next != nil {
			cmd = next
		}
	}
	return model, cmd
}

func keyMessage(key string) tea.KeyMsg {
	switch key {
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
}

func TestSnapshotDisconnected(t *testing.T) {
	model := testModel()
	out := model.Snapshot(100, 30)

	if !strings.Contains(out, "DASHBOARD") {
		t.Fatal("snapshot missing dashboard")
	}
	if !strings.Contains(out, "No device connected") {
		t.Fatal("snapshot missing disconnected hint")
	}
	if !strings.Contains(out, "disconnected") {
		t.Fatal("snapshot missing status")
	}
	if strings.Contains(out, "\x1b") {
		t.Fatal("snapshot must not contain ANSI escapes")
	}
	if strings.Contains(out, "90%") {
		t.Fatal("snapshot fabricated a battery level")
	}
	if lines := strings.Split(out, "\n"); len(lines) != 30 {
		t.Fatalf("snapshot height = %d, want 30", len(lines))
	}
}

func TestTabNavigation(t *testing.T) {
	model := testModel()
	model, _ = press(t, model, "tab")
	if model.screen != screenDevices {
		t.Fatalf("screen = %v, want devices", model.screen)
	}
	model, _ = press(t, model, "tab")
	if model.screen != screenNoise {
		t.Fatalf("screen = %v, want noise", model.screen)
	}
	model, _ = press(t, model, "shift+tab")
	if model.screen != screenDevices {
		t.Fatalf("screen = %v, want devices after shift+tab", model.screen)
	}
	model, _ = press(t, model, "5")
	if model.screen != screenToggles {
		t.Fatalf("screen = %v, want toggles", model.screen)
	}
	model, _ = press(t, model, "esc")
	if model.screen != screenDashboard {
		t.Fatalf("screen = %v, want dashboard after esc", model.screen)
	}
}

func TestSelectionsClamp(t *testing.T) {
	model := testModel()
	model, _ = press(t, model, "2")
	model, _ = press(t, model, "down", "down")
	if len(model.scan.Entries) == 0 && model.scan.Selected != 0 {
		t.Fatalf("empty scan selection = %d", model.scan.Selected)
	}

	model, _ = press(t, model, "3")
	for range 20 {
		model, _ = press(t, model, "down")
	}
	if model.noise.Selected != noiseRowCount-1 {
		t.Fatalf("noise selection = %d, want %d", model.noise.Selected, noiseRowCount-1)
	}
	for range 20 {
		model, _ = press(t, model, "up")
	}
	if model.noise.Selected != 0 {
		t.Fatalf("noise selection = %d, want 0", model.noise.Selected)
	}

	model, _ = press(t, model, "4")
	for range 30 {
		model, _ = press(t, model, "down")
	}
	if model.audio.Selected != audioRowCount-1 {
		t.Fatalf("audio selection = %d, want %d", model.audio.Selected, audioRowCount-1)
	}
}

func TestWindow(t *testing.T) {
	cases := []struct {
		selected, total, visible int
		wantStart, wantEnd       int
	}{
		{0, 10, 5, 0, 5},
		{4, 10, 5, 2, 7},
		{9, 10, 5, 5, 10},
		{0, 3, 5, 0, 3},
		{0, 0, 5, 0, 0},
	}
	for _, tc := range cases {
		start, end := window(tc.selected, tc.total, tc.visible)
		if start != tc.wantStart || end != tc.wantEnd {
			t.Errorf("window(%d,%d,%d) = (%d,%d), want (%d,%d)",
				tc.selected, tc.total, tc.visible, start, end, tc.wantStart, tc.wantEnd)
		}
	}
}

func TestResetConfirmation(t *testing.T) {
	model := testModel()
	model.status = statusConnected
	model, _ = press(t, model, "R")
	if !model.confirmOpen {
		t.Fatal("R did not open confirmation")
	}

	// Navigation is blocked while confirming.
	model, _ = press(t, model, "2")
	if model.screen != screenDashboard {
		t.Fatal("screen changed while confirmation was open")
	}

	model, _ = press(t, model, "n")
	if model.confirmOpen {
		t.Fatal("n did not cancel confirmation")
	}

	model, _ = press(t, model, "R")
	model, cmd := press(t, model, "y")
	if model.confirmOpen {
		t.Fatal("y did not close confirmation")
	}
	if cmd == nil {
		t.Fatal("confirmed reset returned no command")
	}
	msg := cmd()
	done, ok := msg.(actionDoneMsg)
	if !ok {
		t.Fatalf("reset command returned %T", msg)
	}
	if done.err == nil {
		t.Fatal("reset without a session should fail")
	}
	updated, _ := model.Update(done)
	model = updated.(Model)
	if !strings.Contains(model.errBanner, "no device connected") {
		t.Fatalf("banner = %q, want disconnected error", model.errBanner)
	}
}

func TestEditorGainCommit(t *testing.T) {
	model := testModel()
	model.screen = screenAudio
	model.audio.Selected = audioRowFirstBand + 2

	model, _ = press(t, model, "enter")
	if !model.editorOpen {
		t.Fatal("enter on an EQ band did not open the editor")
	}
	model, _ = press(t, model, "-", "1", ".", "5", "enter")
	if model.editorOpen {
		t.Fatal("editor stayed open after enter")
	}
	if got := model.audio.EQ.Gains[2]; got != -150 {
		t.Fatalf("gain = %d, want -150", got)
	}
}

func TestEditorValidationKeepsEditorOpen(t *testing.T) {
	model := testModel()
	model.screen = screenAudio
	model.audio.Selected = audioRowFirstBand

	model, _ = press(t, model, "enter")
	model, _ = press(t, model, "9", "9", "enter")
	if !model.editorOpen {
		t.Fatal("invalid gain closed the editor")
	}
	if model.editor.Err == "" {
		t.Fatal("invalid gain produced no error")
	}
}

func TestEventLogBoundAndClear(t *testing.T) {
	model := testModel()
	for i := range eventLogLimit + 25 {
		model.addAppLog("test", strings.Repeat("x", i%3))
	}
	if len(model.events.Entries) != eventLogLimit {
		t.Fatalf("log length = %d, want %d", len(model.events.Entries), eventLogLimit)
	}
	model.screen = screenEvents
	model, _ = press(t, model, "c")
	if len(model.events.Entries) != 0 {
		t.Fatal("c did not clear the event log")
	}
}

func TestScrollEventLog(t *testing.T) {
	model := testModel()
	model.width, model.height = 100, 30
	for range 40 {
		model.addAppLog("test", "entry")
	}
	model.screen = screenEvents
	model, _ = press(t, model, "g")
	if model.events.Follow {
		t.Fatal("g should pause following")
	}
	if model.events.Offset == 0 {
		t.Fatal("g should scroll away from the newest entry")
	}
	model, _ = press(t, model, "G")
	if !model.events.Follow || model.events.Offset != 0 {
		t.Fatalf("G = follow %t offset %d, want true/0", model.events.Follow, model.events.Offset)
	}
}

func TestDisconnectedCommandsReportError(t *testing.T) {
	model := testModel()
	model, _ = press(t, model, "?")
	if !model.helpOpen {
		t.Fatal("? did not open help")
	}
	model, _ = press(t, model, "esc")
	if model.helpOpen {
		t.Fatal("esc did not close help")
	}

	model, _ = press(t, model, "r")
	if !strings.Contains(model.errBanner, "no device connected") {
		t.Fatalf("banner = %q", model.errBanner)
	}
	model, _ = press(t, model, "2")
	model, _ = press(t, model, "enter")
	if !strings.Contains(model.errBanner, "select a device") {
		t.Fatalf("banner = %q", model.errBanner)
	}
}

func TestScanEntryFormatting(t *testing.T) {
	product := &quicky.Product{Title: "QCY HT18"}
	result := quicky.ScanResult{
		BLEAddress: "AA:BB:CC:DD:EE:FF",
		Name:       "QCY-HT18",
		RSSI:       -42,
		Vendor:     quicky.VendorBES,
		VendorID:   0xD0,
		Product:    product,
		Advertisement: &quicky.AdvertisementInfo{
			VendorID:        0xD0,
			LeftBattery:     90,
			RightBattery:    80,
			BoxBattery:      70,
			IsRightCharging: true,
		},
	}
	entry := scanEntryFromResult(result)
	if entry.Address != result.BLEAddress || entry.Model != "QCY HT18" {
		t.Fatalf("entry = %+v", entry)
	}
	if entry.Vendor != "bes" {
		t.Fatalf("vendor = %q, want bes", entry.Vendor)
	}
	if !entry.HasBattery || !entry.Battery.Right.Charging {
		t.Fatalf("advertised battery not mapped: %+v", entry.Battery)
	}
	if got := batteryCompact(entry.Battery); got != "L90 R80* C70" {
		t.Fatalf("compact battery = %q", got)
	}
}

func TestScanUpsertMerges(t *testing.T) {
	state := scanState{}
	state.upsert(scanEntry{Address: "AA", Name: "Buds", RSSI: -60, HasBattery: true})
	state.upsert(scanEntry{Address: "AA", RSSI: -40})
	if len(state.Entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(state.Entries))
	}
	if state.Entries[0].Name != "Buds" || state.Entries[0].RSSI != -40 || !state.Entries[0].HasBattery {
		t.Fatalf("merged entry = %+v", state.Entries[0])
	}
}

func TestParseVendor(t *testing.T) {
	cases := map[string]quicky.VendorType{
		"":         quicky.VendorStandard,
		"auto":     quicky.VendorStandard,
		"standard": quicky.VendorStandard,
		"jl":       quicky.VendorJL,
		"jl-new":   quicky.VendorJLNew,
		"zr":       quicky.VendorZR,
		"bes":      quicky.VendorBES,
		"wuqi":     quicky.VendorWuqi,
	}
	for name, want := range cases {
		got, err := ParseVendor(name)
		if err != nil {
			t.Fatalf("ParseVendor(%q): %v", name, err)
		}
		if got != want {
			t.Fatalf("ParseVendor(%q) = %v, want %v", name, got, want)
		}
	}
	if _, err := ParseVendor("nope"); err == nil {
		t.Fatal("unknown vendor accepted")
	}
}

func TestNarrowResize(t *testing.T) {
	model := testModel()
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 50, Height: 14})
	model = updated.(Model)
	out := model.View()
	lines := strings.Split(out, "\n")
	if len(lines) > 14 {
		t.Fatalf("narrow view height = %d, want <=14", len(lines))
	}
	for i, line := range lines {
		if width := ansi.StringWidth(line); width > 50 {
			t.Fatalf("line %d width = %d, want <=50: %q", i, width, line)
		}
	}
}

func TestDeviceEventUpdatesStateAndLog(t *testing.T) {
	model := testModel()
	model.status = statusConnected
	event := quicky.Event{
		Type:  quicky.EventBattery,
		CmdID: 0x03,
		Raw:   []byte{0x5a, 0x50, 0x46},
		Parsed: quicky.Battery{
			Left:  quicky.BatteryInfo{Level: 90},
			Right: quicky.BatteryInfo{Level: 80},
			Case:  quicky.BatteryInfo{Level: 70},
		},
	}
	updated, _ := model.Update(deviceEventMsg{event: event})
	model = updated.(Model)
	if !model.battery.Left.Known || model.battery.Left.Level != 90 {
		t.Fatalf("battery not folded into UI: %+v", model.battery)
	}
	if len(model.events.Entries) != 1 {
		t.Fatalf("events = %d, want 1", len(model.events.Entries))
	}
	if model.events.Entries[0].Raw != "5A 50 46" {
		t.Fatalf("raw = %q", model.events.Entries[0].Raw)
	}
}

func TestConnectFailureBanner(t *testing.T) {
	model := testModel()
	updated, _ := model.Update(connectFailedMsg{
		target: connectTarget{address: "AA:BB"},
		err:    errors.New("timed out"),
	})
	model = updated.(Model)
	if model.status != statusDisconnected {
		t.Fatalf("status = %v", model.status)
	}
	if !strings.Contains(model.errBanner, "connect failed") {
		t.Fatalf("banner = %q", model.errBanner)
	}
}

func TestRemoteDisconnectClearsLiveData(t *testing.T) {
	model := testModel()
	model.status = statusConnected
	model.battery = batteryView{Left: batteryCell{Level: 90, Known: true}}
	model.version = versionView{Left: "1.0", Known: true}
	model.toggles.set(toggleLDAC, true)
	updated, _ := model.Update(remoteDisconnectedMsg{reason: "signal lost"})
	model = updated.(Model)
	if model.status != statusDisconnected {
		t.Fatalf("status = %v", model.status)
	}
	if model.battery.Left.Known || model.version.Known || model.toggles.get(toggleLDAC).Known {
		t.Fatal("live state survived a remote disconnect")
	}
	if model.errBanner != "signal lost" {
		t.Fatalf("banner = %q", model.errBanner)
	}
}

func TestEditorReplaceOnType(t *testing.T) {
	model := testModel()
	model.screen = screenAudio
	model.audio.Selected = audioRowFirstBand
	model.audio.EQ.Gains[0] = 250
	model, _ = press(t, model, "enter")
	if model.editor.Value != "2.5" {
		t.Fatalf("editor value = %q", model.editor.Value)
	}
	model, _ = press(t, model, "1")
	if model.editor.Value != "1" {
		t.Fatalf("replace-on-type value = %q", model.editor.Value)
	}
}

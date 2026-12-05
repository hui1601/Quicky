package tui

import (
	"strings"
	"testing"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestBatteryFormatting(t *testing.T) {
	if got := batteryText(batteryCell{}); got != unknownValue {
		t.Fatalf("unknown battery = %q", got)
	}
	charging := batteryCell{Level: 82, Charging: true, Known: true}
	if got := batteryText(charging); got != "82% chg" {
		t.Fatalf("charging battery = %q", got)
	}
	if got := batteryBar(charging, 10); strings.Count(got, "█") != 8 {
		t.Fatalf("battery bar = %q", got)
	}
	if got := batteryBar(batteryCell{}, 10); strings.Count(got, "░") != 10 {
		t.Fatalf("unknown battery bar = %q", got)
	}
}

func TestVersionFormatting(t *testing.T) {
	if got := versionText(versionView{}); got != unknownValue {
		t.Fatalf("unknown version = %q", got)
	}
	if got := versionText(versionView{Left: "1.0.2", Right: "1.0.3", Known: true}); got != "1.0.2 / 1.0.3" {
		t.Fatalf("version = %q", got)
	}
	if got := versionText(versionView{Left: "1.0.2", Known: true}); got != "1.0.2" {
		t.Fatalf("single version = %q", got)
	}
}

func TestEventFormatting(t *testing.T) {
	at := time.Date(2026, 12, 5, 14, 3, 7, 0, time.Local)
	event := quicky.Event{
		Type:  quicky.EventBattery,
		CmdID: 0x03,
		Raw:   []byte{0x5a, 0x50, 0x46},
		Parsed: quicky.Battery{
			Left:  quicky.BatteryInfo{Level: 90},
			Right: quicky.BatteryInfo{Level: 80, Charging: true},
			Case:  quicky.BatteryInfo{Level: 70},
		},
	}
	entry := newLogEntry(at, event)
	if entry.Kind != "battery" {
		t.Fatalf("kind = %q", entry.Kind)
	}
	if entry.Raw != "5A 50 46" {
		t.Fatalf("raw = %q", entry.Raw)
	}
	if !strings.Contains(entry.Summary, "L 90%") || !strings.Contains(entry.Summary, "R 80% chg") {
		t.Fatalf("summary = %q", entry.Summary)
	}
	line := entry.line()
	if !strings.Contains(line, "14:03:07") || !strings.Contains(line, "0x03") {
		t.Fatalf("line = %q", line)
	}
}

func TestEventFormattingError(t *testing.T) {
	event := quicky.Event{Type: quicky.EventUnknown, Error: errNotConnected}
	entry := newLogEntry(time.Now(), event)
	if entry.Err == "" {
		t.Fatal("event error was dropped")
	}
	if !strings.Contains(entry.line(), "! no device connected") {
		t.Fatalf("line = %q", entry.line())
	}
}

func TestParseNumber(t *testing.T) {
	if value, err := parseNumber("80", 0, 100); err != nil || value != 80 {
		t.Fatalf("parseNumber = %d, %v", value, err)
	}
	for _, raw := range []string{"", "abc", "12.5", "101", "-1"} {
		if _, err := parseNumber(raw, 0, 100); err == nil {
			t.Fatalf("parseNumber(%q) accepted", raw)
		}
	}
}

func TestParseGain(t *testing.T) {
	cases := map[string]int{
		"0":     0,
		"-3.5":  -350,
		"+2.25": 225,
		"12":    1200,
	}
	for raw, want := range cases {
		got, err := parseGain(raw)
		if err != nil {
			t.Fatalf("parseGain(%q): %v", raw, err)
		}
		if got != want {
			t.Fatalf("parseGain(%q) = %d, want %d", raw, got, want)
		}
	}
	for _, raw := range []string{"", "abc", "13", "-12.1"} {
		if _, err := parseGain(raw); err == nil {
			t.Fatalf("parseGain(%q) accepted", raw)
		}
	}
}

func TestValidateName(t *testing.T) {
	if name, err := validateName("  My Buds  "); err != nil || name != "My Buds" {
		t.Fatalf("validateName = %q, %v", name, err)
	}
	if _, err := validateName("   "); err == nil {
		t.Fatal("blank name accepted")
	}
	if _, err := validateName(strings.Repeat("a", 31)); err == nil {
		t.Fatal("long name accepted")
	}
	if _, err := validateName("bad\nname"); err == nil {
		t.Fatal("control character accepted")
	}
}

func TestVolumeAndANCValidation(t *testing.T) {
	if _, err := newVolumeMutation(50, 100); err != nil {
		t.Fatalf("valid volume rejected: %v", err)
	}
	if _, err := newVolumeMutation(-1, 50); err == nil {
		t.Fatal("negative volume accepted")
	}
	if _, err := newANCCustomMutation(ancSceneSilent, 4, 0); err == nil {
		t.Fatal("silent level above 3 accepted")
	}
	if _, err := newANCCustomMutation(ancSceneTrans, 7, 254); err != nil {
		t.Fatalf("transparency level 7 rejected: %v", err)
	}
}

func TestEQBands(t *testing.T) {
	gains := [eqBandCount]int{}
	gains[0] = 300
	gains[1] = -250
	bands := eqBands(gains)
	if len(bands) != eqBandCount {
		t.Fatalf("bands = %d", len(bands))
	}
	if bands[0].Freq != 31 || bands[0].Gain != 300 || bands[0].BandType != 2 {
		t.Fatalf("band 0 = %+v", bands[0])
	}
	if bands[1].Gain != -250 {
		t.Fatalf("band 1 gain = %d", bands[1].Gain)
	}
}

func TestDashboardShowsKnownBatteryOnly(t *testing.T) {
	model := testModel()
	model.status = statusConnected
	model.device = deviceInfo{Address: "AA:BB:CC:DD:EE:FF", Name: "Buds", Vendor: "bes"}
	model.battery = batteryView{
		Left:  batteryCell{Level: 82, Known: true},
		Right: batteryCell{Level: 80, Charging: true, Known: true},
		Case:  batteryCell{Level: 70, Known: true},
	}
	out := model.Snapshot(100, 30)
	for _, want := range []string{"82%", "80% chg", "70%", "AA:BB:CC:DD:EE:FF"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dashboard missing %q", want)
		}
	}
}

func TestMutationContract(t *testing.T) {
	model := testModel()

	game := newGameModeMutation(true)
	if got := game.Label(); got != "game mode true" {
		t.Fatalf("game label = %q", got)
	}
	if game.RefreshesAfter() {
		t.Fatal("game mode must not refresh")
	}
	game.Apply(&model)
	if !model.audio.Game.Known || !model.audio.Game.On {
		t.Fatalf("game state not applied: %+v", model.audio.Game)
	}

	volume, err := newVolumeMutation(70, 65)
	if err != nil {
		t.Fatalf("newVolumeMutation: %v", err)
	}
	if got := volume.Label(); got != "volume L=70 R=65" {
		t.Fatalf("volume label = %q", got)
	}
	volume.Apply(&model)
	if !model.audio.VolumeKnown || model.audio.VolumeLeft != 70 || model.audio.VolumeRight != 65 {
		t.Fatalf("volume state not applied: %+v", model.audio)
	}

	rename, err := newRenameMutation("My Buds")
	if err != nil {
		t.Fatalf("newRenameMutation: %v", err)
	}
	rename.Apply(&model)
	if model.device.Name != "My Buds" {
		t.Fatalf("rename not applied: %q", model.device.Name)
	}

	if !newResetMutation().RefreshesAfter() {
		t.Fatal("reset must refresh after success")
	}
	if newNoiseModeMutation(quicky.NoiseCancelANC).RefreshesAfter() {
		t.Fatal("noise mode must not refresh")
	}
	if got := newNoiseModeMutation(quicky.NoiseCancelANC).Label(); got != "noise ANC" {
		t.Fatalf("noise label = %q", got)
	}
}

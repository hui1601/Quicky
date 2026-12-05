package command

import (
	"bytes"
	"testing"
	"time"
)

func TestPackParsePacket(t *testing.T) {
	cmd := NewCommand(0x0C, []byte{0x03})
	got := cmd.PackPacket()
	want := []byte{0xFF, 0x03, 0x0C, 0x01, 0x03}
	if !bytes.Equal(got, want) {
		t.Fatalf("PackPacket = % X, want % X", got, want)
	}

	parsed, err := ParsePacket([]byte{0xFF, 0x07, 0x01, 0x00, 0x2F, 0x03, 0x01, 0x02, 0x03})
	if err != nil {
		t.Fatalf("ParsePacket: %v", err)
	}
	if len(parsed) != 2 {
		t.Fatalf("got %d blocks, want 2", len(parsed))
	}
	if parsed[0].OperationCode != 0x01 || len(parsed[0].Parameters) != 0 {
		t.Fatalf("block 0 = %+v", parsed[0])
	}
	if parsed[1].OperationCode != 0x2F || !bytes.Equal(parsed[1].Parameters, []byte{1, 2, 3}) {
		t.Fatalf("block 1 = %+v", parsed[1])
	}

	for _, bad := range [][]byte{
		{},
		{0xFE, 0x02, 0x01, 0x00},
		{0xFF, 0x05, 0x01, 0x00},
		{0xFF, 0x03, 0x01, 0x05, 0x00},
	} {
		if _, err := ParsePacket(bad); err == nil {
			t.Errorf("ParsePacket(% X) unexpectedly succeeded", bad)
		}
	}
}

func TestBuildersMatchAndroid(t *testing.T) {
	tests := []struct {
		name string
		got  *Command
		want []byte
	}{
		{"reset", NewResetDefaultCommand(), []byte{0xFF, 0x02, 0x01, 0x00}},
		{"clear pairing", NewResetPairCommand(), []byte{0xFF, 0x02, 0x02, 0x00}},
		{"factory", NewFactoryResetCommand(), []byte{0xFF, 0x02, 0x03, 0x00}},
		{"light flash on", NewLightFlashCommand(true), []byte{0xFF, 0x03, 0x05, 0x01, 0x01}},
		{"in ear on", NewInEarTestCommand(true), []byte{0xFF, 0x03, 0x06, 0x01, 0x01}},
		{"volume", NewVolumeCommand(7, 8), []byte{0xFF, 0x05, 0x08, 0x03, 0x07, 0x08, 0x00}},
		{"low latency off", NewLowLatencyCommand(false), []byte{0xFF, 0x03, 0x09, 0x01, 0x02}},
		{"noise cancel", NewNoiseCancelModeCommand(NoiseCancelTransparency), []byte{0xFF, 0x03, 0x0C, 0x01, 0x03}},
		{"ear tip start", NewEarTipFitStartCommand(), []byte{0xFF, 0x05, 0x11, 0x03, 0x01, 0x01, 0x01}},
		{"ear tip stop", NewEarTipFitStopCommand(), []byte{0xFF, 0x05, 0x11, 0x03, 0x00, 0x00, 0x00}},
		{"power manager", NewPowerManagerCommand(30), []byte{0xFF, 0x06, 0x14, 0x04, 0x1E, 0x00, 0x00, 0x00}},
		{"anc setting", NewANCSettingCommand(0x0A, 0x02, 0x00), []byte{0xFF, 0x05, 0x17, 0x03, 0x0A, 0x02, 0x00}},
		{"rename", NewChangeNameCommand("QCY"), []byte{0xFF, 0x05, 0x18, 0x03, 'Q', 'C', 'Y'}},
		{"tone volume", NewToneVolumeCommand(42), []byte{0xFF, 0x03, 0x1D, 0x01, 0x2A}},
		{"ldac on", NewLDACCommand(true), []byte{0xFF, 0x03, 0x23, 0x01, 0x01}},
		{"adaptive eq off", NewAdaptiveEQCommand(false), []byte{0xFF, 0x03, 0x27, 0x01, 0x02}},
		{"wearing v1", NewWearingDetectionCommand(true, 0x01, 0x02), []byte{0xFF, 0x05, 0x2C, 0x03, 0x01, 0x01, 0x02}},
		{"wearing v2", NewWearingDetectionV2Command(false, 1, 2, true), []byte{0xFF, 0x06, 0x2C, 0x04, 0x02, 0x01, 0x02, 0x01}},
		{"spatial", NewSpatialAudioCommand(true), []byte{0xFF, 0x03, 0x2D, 0x01, 0x01}},
		{"max eq count", NewMaxEQCountCommand(), []byte{0xFF, 0x02, 0x44, 0x00}},
		{"request data", NewRequestDataCommand(0x22), []byte{0xFF, 0x03, 0xFE, 0x01, 0x22}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.got.PackPacket(); !bytes.Equal(got, tt.want) {
				t.Fatalf("got % X, want % X", got, tt.want)
			}
		})
	}
}

func TestMusicStatusAndInfo(t *testing.T) {
	status := NewMusicStatusCommand(0x11223344, true, 0x02)
	want := []byte{0xFF, 0x08, 0x3A, 0x06, 0x44, 0x33, 0x22, 0x11, 0x01, 0x02}
	if got := status.PackPacket(); !bytes.Equal(got, want) {
		t.Fatalf("music status = % X", got)
	}

	info := NewMusicInfoCommand(0, []MusicFile{{MusicID: 0x01020304, Total: 0x0A0B}})
	want = []byte{0xFF, 0x09, 0x3B, 0x07, 0x00, 0x04, 0x03, 0x02, 0x01, 0x0B, 0x0A}
	if got := info.PackPacket(); !bytes.Equal(got, want) {
		t.Fatalf("music info = % X", got)
	}
}

func TestAlarmFrames(t *testing.T) {
	tests := []struct {
		got  *Command
		want []byte
	}{
		{NewAlarmAddCommand(3, 7, 30, 0x03), []byte{0xFF, 0x09, 0x3F, 0x07, 0x01, 0x03, 0x01, 0x07, 0x1E, 0x03, 0x05}},
		{NewAlarmDeleteCommand(3), []byte{0xFF, 0x09, 0x3F, 0x07, 0x02, 0x03, 0, 0, 0, 0, 0}},
		{NewAlarmEditCommand(3, false, 8, 15, 0x7F, 0x09), []byte{0xFF, 0x09, 0x3F, 0x07, 0x03, 0x03, 0x00, 0x08, 0x0F, 0x7F, 0x09}},
	}
	for _, tt := range tests {
		if got := tt.got.PackPacket(); !bytes.Equal(got, tt.want) {
			t.Fatalf("got % X, want % X", got, tt.want)
		}
	}
}

func TestSyncTimeWeekdayBit(t *testing.T) {
	// Sunday 2026-12-06 09:08:07 → year 26, weekday bit 1<<0.
	got := NewSyncTimeCommand(time.Date(2026, 12, 6, 9, 8, 7, 0, time.UTC)).PackPacket()
	want := []byte{0xFF, 0x09, 0x3E, 0x07, 26, 12, 6, 9, 8, 7, 0x01}
	if !bytes.Equal(got, want) {
		t.Fatalf("sync time = % X, want % X", got, want)
	}
	// Monday → 1<<1.
	got = NewSyncTimeCommand(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)).PackPacket()
	if got[len(got)-1] != 0x02 {
		t.Fatalf("Monday weekday bit = %d, want 2", got[len(got)-1])
	}
}

func TestEQV1V2Bodies(t *testing.T) {
	bands := []EQBand{{Freq: 1000, Gain: 350, Q: 150}, {Freq: 2000, Gain: -250, Q: 100, BandType: 3}}
	v1 := NewEQV1Command(2, -50, bands)
	want := []byte{
		0xFF, 0x11, 0x20, 0x0F, 0x02, 0xCE, 0xFF,
		0xE8, 0x03, 0x5E, 0x01, 0x96, 0x00,
		0xD0, 0x07, 0x06, 0xFF, 0x64, 0x00,
	}
	if got := v1.PackPacket(); !bytes.Equal(got, want) {
		t.Fatalf("eq v1 = % X\nwant  % X", got, want)
	}

	v2 := NewEQV2Command(0, 0, bands[:1])
	want = []byte{0xFF, 0x0C, 0x22, 0x0A, 0x00, 0x00, 0x00, 0xE8, 0x03, 0x5E, 0x01, 0x96, 0x00, 0x00}
	if got := v2.PackPacket(); !bytes.Equal(got, want) {
		t.Fatalf("eq v2 = % X\nwant  % X", got, want)
	}

	// Gains are sent unclamped, matching the app.
	unclamped := NewEQV1Command(0, 0, []EQBand{{Gain: 2000}})
	if b := unclamped.Parameters; b[5] != 0xD0 || b[6] != 0x07 { // 2000 = 0x07D0
		t.Fatalf("gain not unclamped: % X", b)
	}
}

func TestKeyFunctionAndLED(t *testing.T) {
	pairs := NewKeyFunctionDirectData([]KeyMapping{
		{Key: KeyMusicLeftSingle, Func: FuncPlayPause},
		{Key: KeyMusicRightLong, Func: FuncNext},
	})
	if want := []byte{0x01, 0x01, 0x0A, 0x03}; !bytes.Equal(pairs, want) {
		t.Fatalf("key pairs = % X", pairs)
	}
	led := NewLEDEffectCommand(1, 2, 3, nil).PackPacket()
	if want := []byte{0xFF, 0x05, 0x36, 0x03, 1, 2, 3}; !bytes.Equal(led, want) {
		t.Fatalf("led = % X", led)
	}
}

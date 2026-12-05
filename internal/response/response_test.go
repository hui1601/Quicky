package response

import (
	"bytes"
	"testing"
)

func TestBatteryAndVersion(t *testing.T) {
	battery, err := ParseBattery([]byte{0x80 | 55, 0x20, 0x80 | 100})
	if err != nil {
		t.Fatal(err)
	}
	if battery.Left.Level != 55 || !battery.Left.Charging {
		t.Fatalf("left = %+v", battery.Left)
	}
	if battery.Right.Level != 0x20 || battery.Right.Charging {
		t.Fatalf("right = %+v", battery.Right)
	}
	if battery.Case.Level != 100 || !battery.Case.Charging {
		t.Fatalf("case = %+v", battery.Case)
	}

	version, err := ParseVersion([]byte{1, 2, 3, 4, 5, 6})
	if err != nil {
		t.Fatal(err)
	}
	if version.Left != "1.2.3" || version.Right != "4.5.6" {
		t.Fatalf("version = %+v", version)
	}
	if _, err := ParseVersion([]byte{1, 2}); err == nil {
		t.Fatal("short version accepted")
	}
}

func TestParametricEQStrictness(t *testing.T) {
	// v1: 1 band, 6 bytes.
	v1 := []byte{
		0x02, 0x9C, 0xFF, // eqIndex 2, master -100
		0xE8, 0x03, 0x5E, 0x01, 0x96, 0x00,
	}
	if len(v1) <= 9 { // pad to satisfy the app's >9 rule with a second band
		v1 = append(v1, 0xD0, 0x07, 0x06, 0xFF, 0x64, 0x00)
	}
	eq, err := ParseParametricEQ(0x20, v1)
	if err != nil {
		t.Fatal(err)
	}
	if eq.EQIndex != 2 || eq.MasterGainDB != -1 {
		t.Fatalf("header = %+v", eq)
	}
	if len(eq.Bands) != 2 {
		t.Fatalf("bands = %d", len(eq.Bands))
	}
	if eq.Bands[0].Freq != 1000 || eq.Bands[0].GainDB != 3.5 || eq.Bands[0].Q != 1.5 {
		t.Fatalf("band 0 = %+v", eq.Bands[0])
	}
	if eq.Bands[1].GainDB != -2.5 {
		t.Fatalf("band 1 = %+v", eq.Bands[1])
	}

	// 7-byte stride with band type.
	v2 := append([]byte{0x00, 0x00, 0x00}, make([]byte, 0, 14)...)
	v2 = append(v2, 0xE8, 0x03, 0x00, 0x00, 0x64, 0x00, 0x03)
	v2 = append(v2, 0xD0, 0x07, 0x00, 0x00, 0x64, 0x00, 0x04)
	eq, err = ParseParametricEQ(0x22, v2)
	if err != nil {
		t.Fatal(err)
	}
	if len(eq.Bands) != 2 || eq.Bands[1].BandType != 4 {
		t.Fatalf("v2 bands = %+v", eq.Bands)
	}

	for _, tt := range []struct {
		cmd    byte
		params []byte
	}{
		{0x20, make([]byte, 9)},
		{0x20, make([]byte, 10)}, // remainder 7 not divisible by 6
		{0x22, make([]byte, 11)}, // remainder 8 not divisible by 7
	} {
		if _, err := ParseParametricEQ(tt.cmd, tt.params); err == nil {
			t.Errorf("ParseParametricEQ(0x%02X,%d bytes) unexpectedly succeeded", tt.cmd, len(tt.params))
		}
	}
}

func TestEQCharacteristic(t *testing.T) {
	value := make([]byte, 13)
	value[0] = 2
	value[1] = 0xF6 // -1.0 dB
	value[2] = 0x0A // 1.0 dB
	for i := 3; i <= 10; i++ {
		value[i] = 0
	}
	value[11] = 7
	value[12] = 5
	eq, err := ParseEQCharacteristic(value)
	if err != nil {
		t.Fatal(err)
	}
	if len(eq.Gains) != 10 {
		t.Fatalf("gains = %d", len(eq.Gains))
	}
	if eq.Gains[0] != -1 || eq.Gains[1] != 1 {
		t.Fatalf("signed gains = %v", eq.Gains[:2])
	}
	if eq.CurrentMode == nil || *eq.CurrentMode != 5 {
		t.Fatalf("current mode = %v", eq.CurrentMode)
	}

	// Non-13-byte values expose every byte after the preset and keep the mode
	// unset.
	eq, err = ParseEQCharacteristic([]byte{2, 0x05, 0xFB})
	if err != nil {
		t.Fatal(err)
	}
	if eq.CurrentMode != nil || len(eq.Gains) != 2 || eq.Gains[1] != -0.5 {
		t.Fatalf("short EQ = %+v", eq)
	}
}

func TestDispatchPreservesUnknown(t *testing.T) {
	ev := Dispatch(0x99, []byte{1, 2, 3})
	if ev.Type != EventType(0x99) || ev.CmdID != 0x99 {
		t.Fatalf("unknown event = %+v", ev)
	}
	if !bytes.Equal(ev.Raw, []byte{1, 2, 3}) {
		t.Fatalf("raw not preserved: % X", ev.Raw)
	}
	if ev.Parsed != nil {
		t.Fatalf("unknown parsed = %+v", ev.Parsed)
	}

	ev = Dispatch(0x24, []byte{2})
	if v, ok := ev.Parsed.(byte); !ok || v != 2 {
		t.Fatalf("single-byte default = %#v", ev.Parsed)
	}
}

func TestMusicAlarmKeyParsing(t *testing.T) {
	status, err := ParseMusicStatus([]byte{0x44, 0x33, 0x22, 0x11, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if status.MusicID != 0x11223344 || !status.IsPlaying || status.PlayMode != 2 {
		t.Fatalf("status = %+v", status)
	}

	start, files, err := ParseMusicInfo([]byte{3, 4, 3, 2, 1, 0x0B, 0x0A})
	if err != nil {
		t.Fatal(err)
	}
	if start != 3 || len(files) != 1 || files[0].MusicID != 0x01020304 || files[0].Total != 0x0A0B {
		t.Fatalf("info = %d %+v", start, files)
	}

	alarms, err := ParseAlarmList([]byte{1, 3, 1, 7, 30, 0x03, 0x05})
	if err != nil {
		t.Fatal(err)
	}
	if len(alarms) != 1 || alarms[0].AlarmID != 3 || !alarms[0].Enabled || alarms[0].Hour != 7 {
		t.Fatalf("alarms = %+v", alarms)
	}

	pairs, err := ParseKeyFunction([]byte{1, 1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 2 || pairs[1].Key != 2 || pairs[1].Func != 3 {
		t.Fatalf("pairs = %+v", pairs)
	}
	if _, err := ParseKeyFunction([]byte{1}); err == nil {
		t.Fatal("odd key data accepted")
	}
}

func TestANCWearDuplicatesSingleByte(t *testing.T) {
	w, err := ParseANCWear([]byte{0x02})
	if err != nil {
		t.Fatal(err)
	}
	if w.Value != 2 || w.Second != 2 {
		t.Fatalf("wear = %+v", w)
	}
	w, _ = ParseANCWear([]byte{2, 3})
	if w.Second != 3 {
		t.Fatalf("wear = %+v", w)
	}
}

func TestDispatchParametricEQ(t *testing.T) {
	params := []byte{0, 0, 0, 0xE8, 0x03, 0, 0, 0x64, 0, 0}
	ev := Dispatch(0x22, params)
	if ev.Error != nil {
		t.Fatalf("dispatch error: %v", ev.Error)
	}
	eq, ok := ev.Parsed.(EQParams)
	if !ok || len(eq.Bands) != 1 || eq.Bands[0].Freq != 1000 {
		t.Fatalf("parsed = %#v", ev.Parsed)
	}
	// The float/band-type decoder remains available for new consumers.
	decoded, err := ParseParametricEQ(ev.CmdID, ev.Raw)
	if err != nil || len(decoded.Bands) != 1 || decoded.Bands[0].Freq != 1000 {
		t.Fatalf("ParametricEQ decode = %+v, %v", decoded, err)
	}
}

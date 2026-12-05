package command

import (
	"bytes"
	"testing"
)

func TestParametricEQBodyStride(t *testing.T) {
	bands := []ParametricBand{
		{Freq: 1000, GainDB: 1.006, Q: 0.707, BandType: 2},
	}
	v1 := ParametricEQBody(0x20, 3, 1.999, bands)
	want := []byte{
		0x03, 0xC7, 0x00, // master 1.999*100 truncated to 199
		0xE8, 0x03, // freq
		0x65, 0x00, // gain 1.006*100 rounded to 101 (0x65)
		0x47, 0x00, // Q 0.707*100 rounded to 71
	}
	if !bytes.Equal(v1, want) {
		t.Fatalf("v1 body = % X\nwant     % X", v1, want)
	}

	v2 := ParametricEQBody(0x22, 3, 0, bands)
	want = []byte{0x03, 0x00, 0x00, 0xE8, 0x03, 0x65, 0x00, 0x47, 0x00, 0x02}
	if !bytes.Equal(v2, want) {
		t.Fatalf("v2 body = % X\nwant     % X", v2, want)
	}
}

func TestSanitizeEQBands(t *testing.T) {
	bands := make([]ParametricBand, 0, 25)
	for i := 0; i < 25; i++ {
		bands = append(bands, ParametricBand{Freq: uint16(20000 - i*100), GainDB: 1, Q: 1})
	}
	bands = append(bands,
		ParametricBand{Freq: 0, GainDB: 1, Q: 1},
		ParametricBand{Freq: 100, GainDB: 1, Q: 0},
		ParametricBand{Freq: 25000, GainDB: 1, Q: 1},
	)
	got := SanitizeEQBands(bands)
	if len(got) != EQMaxBands {
		t.Fatalf("len = %d, want %d", len(got), EQMaxBands)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].Freq > got[i].Freq {
			t.Fatalf("not ascending at %d: %d > %d", i, got[i-1].Freq, got[i].Freq)
		}
	}
	if got[0].Freq != 17600 { // ascending tail of the 25 generated bands
		t.Fatalf("first freq = %d, want 17600", got[0].Freq)
	}

	// Stable ordering for equal frequencies and the invalid entries dropped.
	got = SanitizeEQBands([]ParametricBand{
		{Freq: 100, GainDB: 1, Q: 1},
		{Freq: 50, GainDB: 2, Q: 1},
		{Freq: 100, GainDB: 3, Q: 1},
	})
	if got[0].GainDB != 2 || got[1].GainDB != 1 || got[2].GainDB != 3 {
		t.Fatalf("unexpected stable sort: %+v", got)
	}
}

func TestCustomEQBody(t *testing.T) {
	cmd := NewCustomEQCommand(-3.5, []ParametricBand{
		{Freq: 2000, GainDB: 2, Q: 1},
		{Freq: 100, GainDB: -2, Q: 1},
	})
	if cmd.OperationCode != 0x22 {
		t.Fatalf("opcode = %02X", cmd.OperationCode)
	}
	if cmd.Parameters[0] != EQCustomPresetType {
		t.Fatalf("preset type = %d", cmd.Parameters[0])
	}
	// pre-gain -3.5 dB → -350 = 0xFEA2.
	if cmd.Parameters[1] != 0xA2 || cmd.Parameters[2] != 0xFE {
		t.Fatalf("pre-gain = % X", cmd.Parameters[1:3])
	}
	// bands sorted: 100 first.
	if cmd.Parameters[3] != 100 || cmd.Parameters[3+7] != 2000%256 {
		t.Fatalf("bands not sorted: % X", cmd.Parameters[3:])
	}
}

func TestBESEQSettingRoundTrip(t *testing.T) {
	bands := []ParametricBand{
		{Freq: 1000, GainDB: 3.5, Q: 2},
		{Freq: 31, GainDB: -1.25, Q: 1.5},
	}
	packet := BuildBESEQSetting(2, -2.5, bands)
	if len(packet) != BESEQPacketSize {
		t.Fatalf("len = %d, want %d", len(packet), BESEQPacketSize)
	}
	if packet[0] != 0x20 || packet[1] != 0 || packet[2] != 2 {
		t.Fatalf("header = % X", packet[:3])
	}
	if packet[3] != 0x06 || packet[4] != 0xFF { // -250 = 0xFF06
		t.Fatalf("preamp = % X", packet[3:5])
	}
	// First record is the sorted 31 Hz band.
	if packet[5] != 31 || packet[6] != 0 {
		t.Fatalf("first freq = % X", packet[5:7])
	}
	if packet[7] != 0x83 || packet[8] != 0xFF { // -125 = 0xFF83
		t.Fatalf("first gain = % X", packet[7:9])
	}

	// GET_EQ_SETTING response: FF 7D 20 7B + mode/preamp/bands.
	get := append([]byte{0xFF, 0x7D, 0x20, 0x7B}, packet[2:]...)
	if len(get) != 127 {
		t.Fatalf("get frame len = %d, want 127", len(get))
	}
	eq, err := ParseBESEQSetting(get)
	if err != nil {
		t.Fatalf("ParseBESEQSetting: %v", err)
	}
	if eq.EQIndex != 2 || eq.MasterGainDB != -2.5 {
		t.Fatalf("decoded header = %+v", eq)
	}
	if len(eq.Bands) != 2 || eq.Bands[0].Freq != 31 || eq.Bands[0].GainDB != -1.25 ||
		eq.Bands[1].Freq != 1000 || eq.Bands[1].GainDB != 3.5 {
		t.Fatalf("decoded bands = %+v", eq.Bands)
	}
	if eq.Bands[0].BandType != 2 {
		t.Fatalf("BES band type = %d, want peaking", eq.Bands[0].BandType)
	}
}

func TestParseBESEQSettingRejectsMalformed(t *testing.T) {
	for _, bad := range [][]byte{
		nil,
		{0xFF, 0x7D, 0x20, 0x7B},
		{0xFF, 0x7D, 0x20, 0x7C, 0, 0, 0},
		append([]byte{0xFF, 0x7D, 0x20, 0x7B, 0, 0, 0}, make([]byte, 12)...),
	} {
		if _, err := ParseBESEQSetting(bad); err == nil {
			t.Errorf("ParseBESEQSetting(% X) unexpectedly succeeded", bad)
		}
	}
}

func TestBESFrequenciesTemplate(t *testing.T) {
	want := []uint16{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}
	if len(BESEqFrequencies) != len(want) {
		t.Fatalf("len = %d", len(BESEqFrequencies))
	}
	for i := range want {
		if BESEqFrequencies[i] != want[i] {
			t.Fatalf("freq[%d] = %d, want %d", i, BESEqFrequencies[i], want[i])
		}
	}
}

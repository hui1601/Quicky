package jl

import (
	"bytes"
	"errors"
	"testing"
)

func TestBuildPacket(t *testing.T) {
	got := BuildPacket(OpcodeCustomCmd, 0, []byte{0x20, 0x01, 0x02})
	want := []byte{0xFE, 0xDC, 0xBA, 0xC0, 0xFF, 0x00, 0x04, 0x00, 0x20, 0x01, 0x02, 0xEF}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X\nwant % X", got, want)
	}
}

func TestExtractFrameReassemblyAndResync(t *testing.T) {
	packet := BuildPacket(0xFF, 7, QCYBlock(0x2F, []byte{1, 2, 3}))

	// Incomplete buffer consumes nothing.
	if _, consumed, err := ExtractFrame(packet[:5]); !errors.Is(err, ErrIncomplete) || consumed != 0 {
		t.Fatalf("incomplete: consumed=%d err=%v", consumed, err)
	}

	// Garbage before the magic is skipped.
	buf := append([]byte{0x00, 0xAA}, packet...)
	frame, consumed, err := ExtractFrame(buf)
	if err != nil {
		t.Fatal(err)
	}
	if consumed != len(buf) {
		t.Fatalf("consumed = %d, want %d", consumed, len(buf))
	}
	if frame.Opcode != 0xFF || frame.IsResponse() {
		t.Fatalf("frame = %+v", frame)
	}
	seq, ok := frame.Seq()
	if !ok || seq != 7 {
		t.Fatalf("seq = %d ok=%v", seq, ok)
	}
	cmdID, params, err := ParseCustomCommand(frame.Payload())
	if err != nil {
		t.Fatal(err)
	}
	if cmdID != 0x2F || !bytes.Equal(params, []byte{1, 2, 3}) {
		t.Fatalf("payload = %02X % X", cmdID, params)
	}

	// Bad trailer drops one byte and asks for a rescan.
	bad := append([]byte(nil), packet...)
	bad[len(bad)-1] = 0x00
	if _, consumed, err := ExtractFrame(bad); !errors.Is(err, ErrIncomplete) || consumed != 1 {
		t.Fatalf("bad trailer: consumed=%d err=%v", consumed, err)
	}
}

func TestResponseHeader(t *testing.T) {
	// Response: flags 0x00, opcode 0xFF, paramLen 4 = status, sn, 2 payload.
	raw := []byte{0xFE, 0xDC, 0xBA, 0x00, 0xFF, 0x00, 0x04, 0x00, 0x05, 0x01, 0x02, 0xEF}
	frame, _, err := ExtractFrame(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !frame.IsResponse() {
		t.Fatal("not a response")
	}
	if status, ok := frame.Status(); !ok || status != 0 {
		t.Fatalf("status = %d ok=%v", status, ok)
	}
	if seq, ok := frame.Seq(); !ok || seq != 5 {
		t.Fatalf("seq = %d ok=%v", seq, ok)
	}
	if payload := frame.Payload(); !bytes.Equal(payload, []byte{1, 2}) {
		t.Fatalf("payload = % X", payload)
	}
}

func TestParseCustomCommandStrict(t *testing.T) {
	cmdID, params, err := ParseCustomCommand([]byte{0x18, 0x02, 'a', 'b'})
	if err != nil || cmdID != 0x18 || string(params) != "ab" {
		t.Fatalf("parse = %02X %q %v", cmdID, params, err)
	}
	for _, bad := range [][]byte{
		{},
		{0x18},
		{0x18, 0x03, 'a', 'b'},
		{0x18, 0x01},
	} {
		if _, _, err := ParseCustomCommand(bad); !errors.Is(err, ErrBadQCYBlock) {
			t.Errorf("ParseCustomCommand(% X) err=%v", bad, err)
		}
	}
}

func TestParseAdvInfo(t *testing.T) {
	payload := []byte{
		0x04, 0x00, 0x80 | 55, 60, 70, // battery: len 4 → 3 data bytes
		0x04, 0x01, 'Q', 'C', 'Y', // name
		0x07, 0x02, 1, 1, 7, 2, 1, 3, // two key triplets
		0x02, 0x08, 0x01, // in-ear
		0x09, 0x0B, 0x01, 0x06, 0x00, 0x64, 0x00, 0x96, 0x00, 0x7D, // noise mode
		0x02, 0x0C, 0x32, // balance
		0x02, 0x0A, 0x02, // sleep raw 2
		0x03, 0x09, 'e', 'n', // language
	}
	attrs := ParseAdvInfo(payload)
	if len(attrs) != 8 {
		t.Fatalf("attrs = %d: %+v", len(attrs), attrs)
	}
	if b, ok := attrs[0].(BatteryAttr); !ok || b.Left != 0x80|55 || b.Right != 60 || b.Box != 70 {
		t.Fatalf("battery = %+v", attrs[0])
	}
	if n, ok := attrs[1].(DeviceNameAttr); !ok || n.Name != "QCY" {
		t.Fatalf("name = %+v", attrs[1])
	}
	if k, ok := attrs[2].(KeySettingsAttr); !ok || len(k.Triplets) != 2 || k.Triplets[1][2] != 3 {
		t.Fatalf("keys = %+v", attrs[2])
	}
	if w, ok := attrs[4].(NoiseModeAttr); !ok || w.Mode != 1 || w.MinGain != 100 || w.MaxGain != 150 || w.CurrentGain != 125 {
		t.Fatalf("noise = %+v", attrs[4])
	}
	if s, ok := attrs[6].(SleepModeAttr); !ok || s.Raw != 2 {
		t.Fatalf("sleep = %+v", attrs[6])
	}
	if l, ok := attrs[7].(LanguageAttr); !ok || l.Lang != "en" {
		t.Fatalf("language = %+v", attrs[7])
	}

	// Over-limit length stops parsing.
	if got := ParseAdvInfo([]byte{0xFF, 0xFF}); len(got) != 0 {
		t.Fatalf("over-limit parsed: %+v", got)
	}
}

func TestRouteSettings(t *testing.T) {
	if writes := RouteSettings(0x0C, []byte{1}); len(writes) != 0 {
		t.Fatalf("0x0C should be unsupported, got %+v", writes)
	}

	writes := RouteSettings(0x09, []byte{1})
	if len(writes) != 1 || writes[0].Opcode != 0xC0 ||
		!bytes.Equal(writes[0].Param, []byte{0x02, 0x05, 0x02}) {
		t.Fatalf("game mode writes = %+v", writes)
	}

	writes = RouteSettings(0x10, []byte{1})
	if !bytes.Equal(writes[0].Param, []byte{0x02, 0x0A, 0x02}) {
		t.Fatalf("sleep write = % X", writes[0].Param)
	}

	writes = RouteSettings(0x2B, []byte{1, 0, 2, 3})
	if len(writes) != 2 {
		t.Fatalf("key writes = %d", len(writes))
	}
	if !bytes.Equal(writes[0].Param, []byte{0x04, 0x02, 1, 1, 0x7F}) ||
		!bytes.Equal(writes[1].Param, []byte{0x04, 0x02, 2, 1, 3}) {
		t.Fatalf("key writes = % X / % X", writes[0].Param, writes[1].Param)
	}

	if writes := RouteSettings(0x2B, []byte{0x09, 0x01}); len(writes) != 0 {
		t.Fatalf("quad key should be unsupported, got %+v", writes)
	}

	writes = RouteSettings(0x17, []byte{2, 1, 0})
	if writes[0].Opcode != 0xFF || !bytes.Equal(writes[0].Param, []byte{0x17, 0x03, 2, 1, 0}) {
		t.Fatalf("anc write = %+v", writes[0])
	}
}

func TestEQParamData(t *testing.T) {
	custom := BuildEQParamData(0xFF, []byte{1, 2, 3})
	want := []byte{0xFF, 0x0C, 0x04, 0xFF, 1, 2, 3, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(custom, want) {
		t.Fatalf("custom = % X\nwant    % X", custom, want)
	}
	preset := BuildEQParamData(2, []byte{9, 9})
	if preset[3] != 2 {
		t.Fatalf("mode = %d", preset[3])
	}
	for i := 4; i < len(preset); i++ {
		if preset[i] != 0x7F {
			t.Fatalf("preset slot %d = %02X, want 0x7F", i, preset[i])
		}
	}
}

func TestKeyAndNoiseHelpers(t *testing.T) {
	if side, clicks, ok := KeyIDToSideClicks(4); !ok || side != 2 || clicks != 2 {
		t.Fatalf("key 4 = %d,%d,%v", side, clicks, ok)
	}
	if key, ok := SideClicksToKeyID(1, 3); !ok || key != 5 {
		t.Fatalf("side 1/3 = %d,%v", key, ok)
	}
	if _, _, ok := KeyIDToSideClicks(0x0A); ok {
		t.Fatal("long-press key should have no old-JL encoding")
	}
	if FuncToJL(0) != 0x7F || FuncToJL(3) != 3 || FuncFromJL(0x7F) != 0 {
		t.Fatal("function mapping mismatch")
	}
	if got := NoiseModeData(1, 100, 150, 125); !bytes.Equal(got,
		[]byte{1, 6, 0, 100, 0, 150, 0, 125}) {
		t.Fatalf("noise data = % X", got)
	}
	if got := BuildTimeSyncLTV(0x01020304); !bytes.Equal(got,
		[]byte{5, 7, 1, 2, 3, 4}) {
		t.Fatalf("time ltv = % X", got)
	}
	if got := ModifyAdvLTV(0x05, []byte{1, 2}); !bytes.Equal(got, []byte{3, 5, 1, 2}) {
		t.Fatalf("ltv = % X", got)
	}
	if got := GetAdvMask(0xD21); !bytes.Equal(got, []byte{0, 0, 0x0D, 0x21}) {
		t.Fatalf("mask = % X", got)
	}
}

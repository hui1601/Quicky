package wuqi

import (
	"bytes"
	"errors"
	"testing"
)

func TestBuildPacket(t *testing.T) {
	key := [2]byte{0xA1, 0x53}
	got := BuildPacket(key, nil)
	want := []byte{0x70, 0x33, 0xFF, 0x08, 0x00, 0xA1, 0x53, 0x9E}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X\nwant % X", got, want)
	}

	got = BuildPacket([2]byte{0xA2, 0xF1}, []byte{1, 2, 3})
	if total := int(got[3]) | int(got[4])<<8; total != len(got) {
		t.Fatalf("length field %d != frame %d", total, len(got))
	}
	if got[len(got)-1] != Checksum(got[:len(got)-1]) {
		t.Fatalf("checksum %02X", got[len(got)-1])
	}
}

func TestParseResponse(t *testing.T) {
	// 33 70 FF lenLE status key[2] reserved payload checksum
	payload := []byte{1, 2, 3}
	frame := []byte{0x33, 0x70, 0xFF, 0, 0, 0x01, 0xA1, 0x53, 0x00}
	frame = append(frame, payload...)
	frame = append(frame, 0)
	total := len(frame)
	frame[3] = byte(total)
	frame[4] = byte(total >> 8)
	frame[len(frame)-1] = Checksum(frame[:len(frame)-1])

	resp, err := ParseResponseChecked(frame)
	if err != nil {
		t.Fatal(err)
	}
	if resp.CommandID != 0x02 || !bytes.Equal(resp.Payload, payload) {
		t.Fatalf("response = %+v", resp)
	}

	// Status != 1 is reported as a clean rejection.
	frame[5] = 0x00
	frame[len(frame)-1] = Checksum(frame[:len(frame)-1])
	if _, err := ParseResponse(frame); !errors.Is(err, ErrFailed) {
		t.Fatalf("status failure err = %v", err)
	}

	// Bad header is not a sound frame.
	if _, err := ParseResponse([]byte{0x00, 0x00, 0x00, 0, 0, 1, 0, 0, 0, 0}); !errors.Is(err, ErrNotSoundFrame) {
		t.Fatalf("header err = %v", err)
	}

	// Unknown prefix.
	frame[5] = 0x01
	frame[6], frame[7] = 0x99, 0x99
	frame[len(frame)-1] = Checksum(frame[:len(frame)-1])
	if _, err := ParseResponse(frame); err == nil {
		t.Fatal("unknown prefix accepted")
	}

	// Checksum verification is opt-in.
	frame[6], frame[7] = 0xA1, 0x53
	frame[len(frame)-1] = Checksum(frame[:len(frame)-1])
	frame[len(frame)-1]++
	if _, err := ParseResponseChecked(frame); !errors.Is(err, ErrChecksum) {
		t.Fatalf("checksum err = %v", err)
	}
}

func TestCommandTable(t *testing.T) {
	if len(Commands) != 38 {
		t.Fatalf("commands = %d, want 38", len(Commands))
	}
	if c, ok := CommandByPrefix([2]byte{0xA1, 0xF9}); !ok || c.ID != CMDSetHearingProtectionStatus {
		t.Fatalf("prefix lookup = %+v %v", c, ok)
	}
	if c, ok := CommandByID(0x1F); !ok || c.Prefix != [2]byte{0xA1, 0x59} {
		t.Fatalf("id lookup = %+v %v", c, ok)
	}
}

func TestAdaptParams(t *testing.T) {
	tests := []struct {
		cmd  byte
		in   []byte
		want []byte
	}{
		{0x0C, []byte{0x00}, []byte{0, 0, 0, 0, 0, 0}},
		{0x0C, []byte{0x01}, []byte{1, 0, 0, 0, 0, 0}},
		{0x0C, []byte{0x02}, []byte{1, 0, 0, 0, 1, 0}},
		{0x0C, []byte{0x03}, []byte{2, 0, 1, 0, 0, 0}},
		{0x17, []byte{4, 2, 9}, []byte{4, 2, 9, 0, 0, 0}},
		{0x09, []byte{1}, []byte{1}},
		{0x09, []byte{2}, []byte{0}},
		{0x10, []byte{1}, []byte{0, 0}},
		{0x10, []byte{2}, []byte{1, 0}},
		{0x2D, []byte{1}, []byte{1}},
		{0x23, []byte{2}, []byte{0}},
	}
	for _, tt := range tests {
		if got := AdaptSetParams(tt.cmd, tt.in); !bytes.Equal(got, tt.want) {
			t.Errorf("AdaptSetParams(0x%02X,% X) = % X, want % X", tt.cmd, tt.in, got, tt.want)
		}
	}
}

func TestAdaptResponseParams(t *testing.T) {
	if got := AdaptResponseParams(0x0C, []byte{1, 0, 0, 0, 0, 0}); !bytes.Equal(got, []byte{1}) {
		t.Fatalf("anc on = % X", got)
	}
	if got := AdaptResponseParams(0x0C, []byte{1, 0, 0, 0, 1, 0}); !bytes.Equal(got, []byte{2}) {
		t.Fatalf("outdoor = % X", got)
	}
	if got := AdaptResponseParams(0x0C, []byte{2, 0, 1, 0, 0, 0}); !bytes.Equal(got, []byte{3}) {
		t.Fatalf("transparency = % X", got)
	}
	if got := AdaptResponseParams(0x2F, []byte{50, 60}); !bytes.Equal(got, []byte{50, 60, 0}) {
		t.Fatalf("battery = % X", got)
	}
	if got := AdaptResponseParams(0x2F, []byte{50}); got != nil {
		t.Fatalf("short battery = % X", got)
	}
	if got := AdaptResponseParams(0x09, []byte{1}); !bytes.Equal(got, []byte{1}) {
		t.Fatalf("game = % X", got)
	}
}

func TestEQPayload(t *testing.T) {
	payload := EQPayload(2, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9})
	want := []byte{2, 1, 2, 3, 4, 5, 6, 7, 8, 1, 2, 3, 4, 5, 6, 7, 8}
	if !bytes.Equal(payload, want) {
		t.Fatalf("payload = % X\nwant    % X", payload, want)
	}
}

func TestMappingsAndToggle(t *testing.T) {
	if id, ok := CommandForSet(0x2F); !ok || id != 0x03 {
		t.Fatalf("battery set = %d %v", id, ok)
	}
	if id, ok := CommandForRead(0x2D); !ok || id != 0x1F {
		t.Fatalf("spatial read = %d %v", id, ok)
	}
	if op, ok := QcyOpcodeForResponse(0x22); !ok || op != QCYHearingProtection {
		t.Fatalf("hearing op = %02X %v", op, ok)
	}
	if _, ok := CommandForSet(0x2B); ok {
		t.Fatal("key function should not be mapped")
	}

	op, on, ok := ToggleResponse(Response{CommandID: CMDSetSpatialAudioStatus, Payload: []byte{1}})
	if !ok || op != 0x2D || !on {
		t.Fatalf("toggle = %02X %v %v", op, on, ok)
	}
	op, on, ok = ToggleResponse(Response{CommandID: 0x09, Payload: []byte{1}})
	if ok || op != 0 || on {
		t.Fatalf("unexpected toggle = %02X %v %v", op, on, ok)
	}
}

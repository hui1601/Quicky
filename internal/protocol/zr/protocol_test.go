package zr

import (
	"bytes"
	"testing"
)

func TestTimeSyncAndKeyRemap(t *testing.T) {
	if got := TimeSyncPayload(0x01020304); !bytes.Equal(got, []byte{0, 0, 1, 2, 3, 4}) {
		t.Fatalf("time payload = % X", got)
	}
	for app, wire := range map[int]int{1: 1, 2: 4, 3: 2, 4: 5, 5: 3, 6: 6} {
		if got := KeyIDToZR(app); got != wire {
			t.Errorf("KeyIDToZR(%d) = %d, want %d", app, got, wire)
		}
		if got := KeyIDFromZR(wire); got != app {
			t.Errorf("KeyIDFromZR(%d) = %d, want %d", wire, got, app)
		}
	}
	if KeyIDToZR(9) != 9 || KeyIDFromZR(9) != 9 {
		t.Fatal("unknown key IDs should pass through")
	}
}

func TestCoeffIdentity(t *testing.T) {
	for i, got := range Coeff(0, 1.5, 1000) {
		if got != identity[i] {
			t.Fatalf("zero gain coeff[%d] = %d, want %d", i, got, identity[i])
		}
	}
	coeff := Coeff(6, 1.5, 1000)
	if coeff[3] != 0x200000 {
		t.Fatalf("a0 = %X, want 0x200000", coeff[3])
	}
	if coeff[0] <= 0 || coeff[2] <= 0 {
		t.Fatalf("unexpected peaking numerator: %v", coeff)
	}
	// -a1 and -a2 carry the sign of the denominator coefficients.
	if coeff[4] == 0 || coeff[5] == 0 {
		t.Fatalf("feedback coefficients zero: %v", coeff)
	}
}

func TestBuildEQPacket(t *testing.T) {
	gains := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	packet, err := BuildEQPacket(3, gains, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(packet) != eqPacketSize {
		t.Fatalf("len = %d", len(packet))
	}
	if packet[120] != 3 {
		t.Fatalf("eqType at 120 = %d", packet[120])
	}
	if !bytes.Equal(packet[121:131], gains) {
		t.Fatalf("gains = % X", packet[121:131])
	}
	if packet[131] != 0x5A || packet[132] != 0x5A {
		t.Fatalf("trailer = % X", packet[131:133])
	}

	var sum int
	for _, b := range gains {
		sum += int(b)
	}
	// Per-band checksums are folded in; verify the final byte equals an
	// independently recomputed sum.
	want := byte(0x5A + 0x5A + sum)
	for i := 0; i < 5; i++ {
		var bandSum int
		for j := 0; j < 24; j++ {
			bandSum = (bandSum + int(packet[i*24+j])) & 0xFF
		}
		want = (want + byte(bandSum)) & 0xFF
	}
	if packet[143] != want {
		t.Fatalf("checksum = %02X, want %02X", packet[143], want)
	}

	// Identity preset.
	identityPacket, err := BuildEQPacket(1, gains, nil)
	if err != nil {
		t.Fatal(err)
	}
	for band := 0; band < 5; band++ {
		for i, c := range identity {
			off := band*24 + i*4
			got := int(identityPacket[off]) | int(identityPacket[off+1])<<8 |
				int(identityPacket[off+2])<<16 | int(uint32(identityPacket[off+3])<<24)
			if got != c {
				t.Fatalf("band %d coeff %d = %d, want %d", band, i, got, c)
			}
		}
	}

	// Explicit frequencies are appended as u16 LE after the 0x5A trailer.
	withFreqs, err := BuildEQPacket(3, gains[:5], []int{100, 200, 300, 400, 500})
	if err != nil {
		t.Fatal(err)
	}
	if withFreqs[128] != 100 || withFreqs[129] != 0 || withFreqs[136] != 0xF4 || withFreqs[137] != 0x01 {
		t.Fatalf("freq tail = % X", withFreqs[128:138])
	}

	// Too much gain data cannot fit.
	if _, err := BuildEQPacket(3, make([]byte, 40), nil); err == nil {
		t.Fatal("oversized EQ payload accepted")
	}
}

func TestParseEQRead(t *testing.T) {
	value := make([]byte, 126)
	value[0x78] = 4
	gains := []int8{-10, 0, 5, 12, -3}
	for i, g := range gains {
		value[0x79+i] = byte(g)
	}
	eqType, decoded, err := ParseEQRead(value)
	if err != nil {
		t.Fatal(err)
	}
	if eqType != 4 || len(decoded) != 5 {
		t.Fatalf("eq = %d %v", eqType, decoded)
	}
	want := []float64{-1, 0, 0.5, 1.2, -0.3}
	for i := range want {
		if decoded[i] != want[i] {
			t.Fatalf("gain %d = %v, want %v", i, decoded[i], want[i])
		}
	}
	if _, _, err := ParseEQRead(value[:125]); err == nil {
		t.Fatal("short EQ read accepted")
	}
}

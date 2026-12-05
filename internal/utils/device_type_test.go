package utils

import (
	"testing"
)

func makePayload(vendorID uint16, left, right, box byte) []byte {
	data := make([]byte, 24)
	data[0] = byte(vendorID >> 8)
	data[1] = byte(vendorID)
	data[3] = 0x18
	for i := 4; i < 24; i++ {
		data[i] = byte(0xA0 + i)
	}
	data[5], data[6], data[7] = left, right, box
	return data
}

func TestParseManufacturerData(t *testing.T) {
	data := makePayload(0x4D55, 0x80|55, 0x7F, 0x80|60)
	info, err := ParseManufacturerData(data)
	if err != nil {
		t.Fatal(err)
	}
	if info.VendorID != 0x4D55 {
		t.Fatalf("vendor = %04X", info.VendorID)
	}
	if info.LeftBattery != 55 || !info.IsLeftCharging {
		t.Fatalf("left = %d charging=%v", info.LeftBattery, info.IsLeftCharging)
	}
	// Level 127 is out of range, so the app clears the charging flag.
	if info.RightBattery != 127 || info.IsRightCharging {
		t.Fatalf("right = %d charging=%v", info.RightBattery, info.IsRightCharging)
	}
	if info.BoxBattery != 60 || !info.IsBoxCharging {
		t.Fatalf("box = %d charging=%v", info.BoxBattery, info.IsBoxCharging)
	}
	if info.ColorIndex != (0x18&0x18)>>1 {
		t.Fatalf("color = %d", info.ColorIndex)
	}

	wantControl := "AC:AB:AD:B0:AF:AE"
	if info.ControlMAC != wantControl {
		t.Fatalf("control MAC = %s, want %s", info.ControlMAC, wantControl)
	}
	wantOther := "B3:B2:B4:B7:B6:B5"
	if info.OtherMAC != wantOther {
		t.Fatalf("other MAC = %s, want %s", info.OtherMAC, wantOther)
	}

	if _, err := ParseManufacturerData(data[:19]); err == nil {
		t.Fatal("short payload accepted")
	}
}

func TestManufacturerZeroPadAndFallbacks(t *testing.T) {
	data := makePayload(0x1234, 1, 2, 3)[:20]
	info, err := ParseManufacturerData(data)
	if err != nil {
		t.Fatal(err)
	}
	// Offsets 20..23 and 22..23 are past the payload and become zero.
	if info.OtherMAC != "B3:B2:00:00:00:00" {
		t.Fatalf("padded other MAC = %s", info.OtherMAC)
	}

	data = makePayload(0x1234, 1, 2, 3)
	for i := 18; i < 24; i++ {
		data[i] = 0
	}
	info, _ = ParseManufacturerData(data)
	if info.OtherMAC != info.ControlMAC {
		t.Fatalf("zero other MAC = %s, control = %s", info.OtherMAC, info.ControlMAC)
	}
}

func TestHiddenBoxBattery(t *testing.T) {
	for _, vendor := range []uint16{0x4D17, 0x0BC5} {
		data := makePayload(vendor, 80, 80, 0x80|90)
		info, err := ParseManufacturerData(data)
		if err != nil {
			t.Fatal(err)
		}
		if !info.HideBoxBattery || info.BoxBattery != 0 || info.IsBoxCharging {
			t.Fatalf("vendor %04X box = %d hidden=%v charging=%v", vendor,
				info.BoxBattery, info.HideBoxBattery, info.IsBoxCharging)
		}
	}
}

func TestDetectVendor(t *testing.T) {
	tests := map[uint16]VendorType{
		0x8070: VendorJLNew,
		0x8071: VendorJLNew,
		0x7071: VendorJL,
		0x0200: VendorJL,
		0x9091: VendorZR,
		0xD0D1: VendorBES,
		0x4D55: VendorStandard,
		0x4176: VendorJL,
	}
	for id, want := range tests {
		if got := DetectVendor(id); got != want {
			t.Errorf("DetectVendor(0x%04X) = %v, want %v", id, got, want)
		}
	}
}

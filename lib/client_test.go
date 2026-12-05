package quicky

import "testing"

const testMAC = "AA:BB:CC:DD:EE:FF"

func TestNewFromScanSelectsVendor(t *testing.T) {
	tests := []struct {
		vendor VendorType
		want   VendorType
	}{
		{VendorStandard, VendorStandard},
		{VendorUnknown, VendorStandard},
		{VendorJL, VendorJL},
		{VendorJLNew, VendorJLNew},
		{VendorZR, VendorZR},
		{VendorBES, VendorBES},
		{VendorWuqi, VendorWuqi},
	}
	for _, tt := range tests {
		client, err := NewFromScan(ScanResult{BLEAddress: testMAC, Vendor: tt.vendor})
		if err != nil {
			t.Fatalf("NewFromScan(%v): %v", tt.vendor, err)
		}
		if client.Vendor() != tt.want {
			t.Errorf("vendor = %v, want %v", client.Vendor(), tt.want)
		}
		if client.Connected() {
			t.Errorf("new client reported connected")
		}
		if client.MTU() != 23 || client.MaxPayload() != 20 {
			t.Errorf("disconnected link limits = %d/%d", client.MTU(), client.MaxPayload())
		}
		if err := client.Disconnect(); err != nil {
			t.Errorf("Disconnect on idle client: %v", err)
		}
	}
}

func TestCapabilitiesPerVendor(t *testing.T) {
	standard, _ := NewWithVendor(testMAC, VendorStandard)
	if !standard.SupportsParametricEQ() || !standard.SupportsRawGATT() {
		t.Fatal("standard client should expose parametric EQ and raw GATT")
	}
	jl, _ := NewWithVendor(testMAC, VendorJLNew)
	if jl.SupportsParametricEQ() {
		t.Fatal("JL client should not claim DataBean parametric EQ")
	}
	if !jl.SupportsRawGATT() {
		t.Fatal("JL client should expose raw GATT")
	}
	wuqi, _ := NewWithVendor(testMAC, VendorWuqi)
	if wuqi.SupportsParametricEQ() || !wuqi.SupportsRawGATT() {
		t.Fatal("WuQi capability mismatch")
	}
}

func TestNewRejectsInvalidMAC(t *testing.T) {
	if _, err := NewWithVendor("not-a-mac", VendorStandard); err == nil {
		t.Fatal("invalid MAC accepted")
	}
}

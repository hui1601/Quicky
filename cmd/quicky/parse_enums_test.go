package main

import (
	"testing"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestParseToggle(t *testing.T) {
	tests := []struct {
		in      string
		want    bool
		wantErr bool
	}{
		{"on", true, false},
		{"ON", true, false},
		{"true", true, false},
		{"1", true, false},
		{"off", false, false},
		{"False", false, false},
		{"0", false, false},
		{"", false, true},
		{"maybe", false, true},
	}
	for _, tt := range tests {
		got, err := parseToggle(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseToggle(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseToggle(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParseSwitchState(t *testing.T) {
	tests := []struct {
		in      string
		want    byte
		wantErr bool
	}{
		{"on", 0x01, false},
		{"off", 0x02, false},
		{"0", 0x00, false},
		{"1", 0x01, false},
		{"2", 0x02, false},
		{"0x0A", 0x0A, false},
		{"maybe", 0, true},
	}
	for _, tt := range tests {
		got, err := parseSwitchState(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseSwitchState(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseSwitchState(%q) = %#x, want %#x", tt.in, got, tt.want)
		}
	}
}

func TestParseVendorFlag(t *testing.T) {
	tests := []struct {
		in      string
		want    quicky.VendorType
		wantErr bool
	}{
		{"standard", quicky.VendorStandard, false},
		{"QCY", quicky.VendorStandard, false},
		{"jl", quicky.VendorJL, false},
		{"jieli-new", quicky.VendorJLNew, false},
		{"zr", quicky.VendorZR, false},
		{"bes", quicky.VendorBES, false},
		{"wuqi", quicky.VendorWuqi, false},
		{"airoha", quicky.VendorAiroha, false},
		{"xiaomi", quicky.VendorXiaomi, false},
		{"bogus", 0, true},
	}
	for _, tt := range tests {
		got, err := parseVendorFlag(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseVendorFlag(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseVendorFlag(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParseEnums(t *testing.T) {
	if got, err := parseANCMode("transparency"); err != nil || got != quicky.NoiseCancelTransparency {
		t.Fatalf("parseANCMode transparency = %v, %v", got, err)
	}
	if _, err := parseANCMode("bogus"); err == nil {
		t.Fatal("expected ANC mode error")
	}
	if mode, max, err := parseANCScene("transparency"); err != nil || mode != 0x0A || max != 7 {
		t.Fatalf("parseANCScene transparency = %#x, %d, %v", mode, max, err)
	}
	if mode, max, err := parseANCScene("silent"); err != nil || mode != 0x02 || max != 3 {
		t.Fatalf("parseANCScene silent = %#x, %d, %v", mode, max, err)
	}
	if _, _, err := parseANCScene("bogus"); err == nil {
		t.Fatal("expected ANC scene error")
	}
	if start, err := parseEarTipAction("start"); err != nil || !start {
		t.Fatalf("parseEarTipAction start = %v, %v", start, err)
	}
	if _, err := parseEarTipAction("bogus"); err == nil {
		t.Fatal("expected earfit error")
	}
	if playing, err := parsePlayState("paused"); err != nil || playing {
		t.Fatalf("parsePlayState paused = %v, %v", playing, err)
	}
	if _, err := parsePlayState("bogus"); err == nil {
		t.Fatal("expected play state error")
	}
}

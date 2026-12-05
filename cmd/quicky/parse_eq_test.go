package main

import (
	"testing"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestParseEQBand(t *testing.T) {
	tests := []struct {
		in      string
		want    quicky.EQBand
		wantErr bool
	}{
		{"1000:3:1.5", quicky.EQBand{Freq: 1000, Gain: 300, Q: 150, BandType: 2}, false},
		{"31:-1.5:0.7:low-shelf", quicky.EQBand{Freq: 31, Gain: -150, Q: 70, BandType: 0}, false},
		{"0x64:0:1:high-pass", quicky.EQBand{Freq: 100, Gain: 0, Q: 100, BandType: 3}, false},
		{"1000:0:1:4", quicky.EQBand{Freq: 1000, Gain: 0, Q: 100, BandType: 4}, false},
		{"10:0:1", quicky.EQBand{}, true},
		{"1000:13:1", quicky.EQBand{}, true},
		{"1000:0:0", quicky.EQBand{}, true},
		{"1000:0:1:bad", quicky.EQBand{}, true},
		{"1000:0", quicky.EQBand{}, true},
	}
	for _, tt := range tests {
		got, err := parseEQBand(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseEQBand(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseEQBand(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestParseEQBandsLimits(t *testing.T) {
	if _, err := parseEQBands(nil); err == nil {
		t.Fatal("expected error for no bands")
	}
	valid := make([]string, maxEQBands)
	for i := range valid {
		valid[i] = "1000:0:1"
	}
	if _, err := parseEQBands(valid); err != nil {
		t.Fatalf("parseEQBands(%d bands) error = %v", maxEQBands, err)
	}
	if _, err := parseEQBands(append(valid, "2000:0:1")); err == nil {
		t.Fatal("expected error for too many bands")
	}
}

package main

import "testing"

func TestParseByte(t *testing.T) {
	tests := []struct {
		in      string
		want    byte
		wantErr bool
	}{
		{"0", 0, false},
		{"255", 255, false},
		{"0xff", 255, false},
		{"0X0A", 10, false},
		{"256", 0, true},
		{"-1", 0, true},
		{"", 0, true},
		{"zz", 0, true},
	}
	for _, tt := range tests {
		got, err := parseByte(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseByte(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseByte(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParseByteInRange(t *testing.T) {
	if _, err := parseByteInRange("11", 0, 10); err == nil {
		t.Fatal("expected range error for 11 in 0-10")
	}
	got, err := parseByteInRange("10", 0, 10)
	if err != nil || got != 10 {
		t.Fatalf("parseByteInRange(10) = %d, %v", got, err)
	}
}

func TestParseUint16Range(t *testing.T) {
	tests := []struct {
		in      string
		want    uint16
		wantErr bool
	}{
		{"0", 0, false},
		{"65535", 65535, false},
		{"0xFFFF", 65535, false},
		{"65536", 0, true},
		{"-1", 0, true},
		{"nope", 0, true},
	}
	for _, tt := range tests {
		got, err := parseUint16(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseUint16(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseUint16(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

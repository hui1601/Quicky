package main

import "testing"

func TestParseMAC(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"AA:BB:CC:DD:EE:FF", "AA:BB:CC:DD:EE:FF", false},
		{"aa:bb:cc:dd:ee:ff", "AA:BB:CC:DD:EE:FF", false},
		{"AA-BB-CC-DD-EE-FF", "AA:BB:CC:DD:EE:FF", false},
		{"AA:BB:CC:DD:EE", "", true},
		{"AA:BB:CC:DD:EE:FG", "", true},
		{"AA:BB:CC:DD:EE:FFF", "", true},
		{"", "", true},
	}
	for _, tt := range tests {
		got, err := parseMAC(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseMAC(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && got != tt.want {
			t.Fatalf("parseMAC(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseHexBytes(t *testing.T) {
	tests := []struct {
		in      string
		want    []byte
		wantErr bool
	}{
		{"01 02 ff", []byte{0x01, 0x02, 0xff}, false},
		{"0x01,0x0A", []byte{0x01, 0x0a}, false},
		{"0102ff", []byte{0x01, 0x02, 0xff}, false},
		{"de:ad:be:ef", []byte{0xde, 0xad, 0xbe, 0xef}, false},
		{"0x1", nil, true},
		{"zz", nil, true},
		{"", nil, true},
	}
	for _, tt := range tests {
		got, err := parseHexBytes(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseHexBytes(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && string(got) != string(tt.want) {
			t.Fatalf("parseHexBytes(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParseColor(t *testing.T) {
	got, err := parseColor("255,0,16")
	if err != nil {
		t.Fatal(err)
	}
	if got.R != 255 || got.G != 0 || got.B != 16 || got.A != 0xff {
		t.Fatalf("parseColor = %+v", got)
	}
	for _, in := range []string{"255,0", "256,0,0", "-1,0,0", "a,b,c"} {
		if _, err := parseColor(in); err == nil {
			t.Fatalf("parseColor(%q) expected error", in)
		}
	}
}

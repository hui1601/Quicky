package main

import (
	"testing"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestParseDeviceOptionsDefaults(t *testing.T) {
	rest, opts, err := parseDeviceOptions([]string{"AA:BB:CC:DD:EE:FF", "info"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.vendor != quicky.VendorStandard {
		t.Fatalf("vendor = %v, want standard", opts.vendor)
	}
	if opts.connectTimeout != defaultConnectTimeout {
		t.Fatalf("timeout = %v, want %v", opts.connectTimeout, defaultConnectTimeout)
	}
	if len(rest) != 2 || rest[0] != "AA:BB:CC:DD:EE:FF" || rest[1] != "info" {
		t.Fatalf("rest = %v", rest)
	}
}

func TestParseDeviceOptionsTimeout(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		vendor  quicky.VendorType
		timeout time.Duration
		rest    []string
	}{
		{
			name:    "separate values",
			args:    []string{"--vendor", "jl", "--timeout", "1m", "MAC", "info"},
			vendor:  quicky.VendorJL,
			timeout: time.Minute,
			rest:    []string{"MAC", "info"},
		},
		{
			name:    "equals values",
			args:    []string{"--vendor=bes", "--timeout=2s", "MAC", "anc", "off"},
			vendor:  quicky.VendorBES,
			timeout: 2 * time.Second,
			rest:    []string{"MAC", "anc", "off"},
		},
		{
			name:    "single dash aliases",
			args:    []string{"-vendor", "zr", "-timeout", "500ms", "MAC"},
			vendor:  quicky.VendorZR,
			timeout: 500 * time.Millisecond,
			rest:    []string{"MAC"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rest, opts, err := parseDeviceOptions(tt.args)
			if err != nil {
				t.Fatal(err)
			}
			if opts.vendor != tt.vendor || opts.connectTimeout != tt.timeout {
				t.Fatalf("opts = %+v, want vendor %v timeout %v", opts, tt.vendor, tt.timeout)
			}
			if len(rest) != len(tt.rest) {
				t.Fatalf("rest = %v, want %v", rest, tt.rest)
			}
			for i := range rest {
				if rest[i] != tt.rest[i] {
					t.Fatalf("rest = %v, want %v", rest, tt.rest)
				}
			}
		})
	}
}

func TestParseDeviceOptionsErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--timeout"},
		{"--timeout", "0", "MAC"},
		{"--timeout", "-1s", "MAC"},
		{"--timeout", "soon", "MAC"},
		{"--vendor", "nope", "MAC"},
		{"--unknown", "MAC"},
	} {
		if _, _, err := parseDeviceOptions(args); err == nil || exitCode(err) != 2 {
			t.Fatalf("parseDeviceOptions(%v) error = %v, want usage error", args, err)
		}
	}
}

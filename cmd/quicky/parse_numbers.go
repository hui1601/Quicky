package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseUint(s string, bits int) (uint64, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, errors.New("empty number")
	}
	base := 10
	if strings.HasPrefix(t, "0x") || strings.HasPrefix(t, "0X") {
		base = 16
		t = t[2:]
	}
	return strconv.ParseUint(t, base, bits)
}

func parseByte(s string) (byte, error) {
	v, err := parseUint(s, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid byte %q (expected 0-255 or 0x00-0xFF)", s)
	}
	return byte(v), nil
}

func parseByteInRange(s string, min, max byte) (byte, error) {
	v, err := parseByte(s)
	if err != nil {
		return 0, err
	}
	if v < min || v > max {
		return 0, fmt.Errorf("value %d out of range %d-%d", v, min, max)
	}
	return v, nil
}

func parseUint16(s string) (uint16, error) {
	v, err := parseUint(s, 16)
	if err != nil {
		return 0, fmt.Errorf("invalid 16-bit value %q", s)
	}
	return uint16(v), nil
}

func parseUint32(s string) (uint32, error) {
	v, err := parseUint(s, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid 32-bit value %q", s)
	}
	return uint32(v), nil
}

func parseNonNegativeInt32(s string) (int32, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid non-negative 32-bit value %q", s)
	}
	return int32(v), nil
}

// parseGainDB converts a dB value to the wire representation (dB * 100).
func parseGainDB(s string) (int16, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("invalid gain %q", s)
	}
	v := math.Round(f * 100)
	if v < -1270 || v > 1270 {
		return 0, fmt.Errorf("gain %q out of range (-12.7 to 12.7 dB)", s)
	}
	return int16(v), nil
}

func parseFreq(s string) (uint16, error) {
	v, err := parseUint(s, 16)
	if err != nil || v < 20 || v > 20000 {
		return 0, fmt.Errorf("invalid frequency %q (expected 20-20000 Hz)", s)
	}
	return uint16(v), nil
}

func parseQ(s string) (uint16, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("invalid Q %q", s)
	}
	v := math.Round(f * 100)
	if v < 1 || v > 65535 {
		return 0, fmt.Errorf("Q %q out of range (0.01-655.35)", s)
	}
	return uint16(v), nil
}

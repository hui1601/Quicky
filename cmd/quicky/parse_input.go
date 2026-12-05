package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"image/color"
	"strings"
	"unicode/utf8"
)

func parseMAC(s string) (string, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return "", errors.New("empty MAC address")
	}
	t = strings.ReplaceAll(t, "-", ":")
	parts := strings.Split(t, ":")
	if len(parts) != 6 {
		return "", fmt.Errorf("invalid MAC address %q (expected AA:BB:CC:DD:EE:FF)", s)
	}
	for i, p := range parts {
		if len(p) != 2 {
			return "", fmt.Errorf("invalid MAC address %q (expected AA:BB:CC:DD:EE:FF)", s)
		}
		if _, err := hex.DecodeString(p); err != nil {
			return "", fmt.Errorf("invalid MAC address %q (expected AA:BB:CC:DD:EE:FF)", s)
		}
		parts[i] = strings.ToUpper(p)
	}
	return strings.Join(parts, ":"), nil
}

func parseHexBytes(s string) ([]byte, error) {
	t := strings.TrimSpace(s)
	for _, sep := range []string{" ", "\t", "\n", ",", "_", ":"} {
		t = strings.ReplaceAll(t, sep, "")
	}
	t = strings.ReplaceAll(t, "0x", "")
	t = strings.ReplaceAll(t, "0X", "")
	if t == "" {
		return nil, errors.New("empty hex byte string")
	}
	if len(t)%2 != 0 {
		return nil, fmt.Errorf("odd number of hex digits in %q", s)
	}
	b, err := hex.DecodeString(t)
	if err != nil {
		return nil, fmt.Errorf("invalid hex bytes %q", s)
	}
	return b, nil
}

func parseColor(s string) (color.RGBA, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 3 {
		return color.RGBA{}, fmt.Errorf("invalid color %q (expected r,g,b)", s)
	}
	var c color.RGBA
	values := []*byte{&c.R, &c.G, &c.B}
	for i, p := range parts {
		v, err := parseByte(p)
		if err != nil {
			return color.RGBA{}, fmt.Errorf("invalid color %q: %w", s, err)
		}
		*values[i] = v
	}
	c.A = 0xff
	return c, nil
}

func validName(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("device name must not be empty")
	}
	if !utf8.ValidString(s) {
		return errors.New("device name is not valid UTF-8")
	}
	return nil
}

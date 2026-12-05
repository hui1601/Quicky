package main

import (
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

func parseToggle(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "on", "true", "1", "yes":
		return true, nil
	case "off", "false", "0", "no":
		return false, nil
	default:
		return false, fmt.Errorf("invalid on/off value %q", s)
	}
}

// parseSwitchState accepts on/off (mapped to the protocol's 0x01/0x02) or an
// explicit byte such as 0x01. Numeric input is an explicit state, so "0"
// means 0x00 rather than the on/off boolean alias.
func parseSwitchState(s string) (byte, error) {
	if v, err := parseByte(s); err == nil {
		return v, nil
	}
	on, err := parseToggle(s)
	if err != nil {
		return 0, err
	}
	if on {
		return 0x01, nil
	}
	return 0x02, nil
}

func parseVendorFlag(s string) (quicky.VendorType, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "standard", "qcy":
		return quicky.VendorStandard, nil
	case "jl", "jieli":
		return quicky.VendorJL, nil
	case "jl-new", "jieli-new":
		return quicky.VendorJLNew, nil
	case "zr", "zhongke":
		return quicky.VendorZR, nil
	case "bes":
		return quicky.VendorBES, nil
	case "wuqi":
		return quicky.VendorWuqi, nil
	case "airoha":
		return quicky.VendorAiroha, nil
	case "xiaomi":
		return quicky.VendorXiaomi, nil
	default:
		return quicky.VendorStandard, fmt.Errorf("unknown vendor %q (standard, qcy, jl, jl-new, zr, bes, wuqi, airoha, xiaomi)", s)
	}
}

func parseANCMode(s string) (quicky.NoiseCancelMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "off":
		return quicky.NoiseCancelOff, nil
	case "anc":
		return quicky.NoiseCancelANC, nil
	case "outdoor":
		return quicky.NoiseCancelOutdoor, nil
	case "transparency":
		return quicky.NoiseCancelTransparency, nil
	default:
		return quicky.NoiseCancelOff, fmt.Errorf("invalid ANC mode %q (off, anc, outdoor, transparency)", s)
	}
}

// parseANCScene returns the 0x17 scene mode and the highest allowed level.
func parseANCScene(s string) (mode byte, maxLevel byte, err error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "silent":
		return 0x02, 3, nil
	case "working":
		return 0x03, 3, nil
	case "noisy":
		return 0x04, 3, nil
	case "transparency":
		return 0x0A, 7, nil
	default:
		return 0, 0, fmt.Errorf("invalid ANC scene %q (silent, working, noisy, transparency)", s)
	}
}

func parseEarTipAction(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "start":
		return true, nil
	case "stop":
		return false, nil
	default:
		return false, fmt.Errorf("invalid earfit action %q (start or stop)", s)
	}
}

func parsePlayState(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "playing", "play", "on":
		return true, nil
	case "paused", "pause", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid play state %q (playing or paused)", s)
	}
}

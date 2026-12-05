package main

import (
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

var filterTypes = map[string]byte{
	"low-shelf": 0, "lowshelf": 0, "ls": 0,
	"tilt":    1,
	"peaking": 2, "peak": 2, "pk": 2,
	"high-pass": 3, "highpass": 3, "hp": 3,
	"low-pass": 4, "lowpass": 4, "lp": 4,
}

var filterTypeNames = map[byte]string{
	0: "low-shelf",
	1: "tilt",
	2: "peaking",
	3: "high-pass",
	4: "low-pass",
}

func parseFilterType(s string) (byte, error) {
	t := strings.ToLower(strings.TrimSpace(s))
	if v, ok := filterTypes[t]; ok {
		return v, nil
	}
	v, err := parseByte(t)
	if err != nil || v > 4 {
		return 0, fmt.Errorf("invalid EQ filter type %q (low-shelf, tilt, peaking, high-pass, low-pass or 0-4)", s)
	}
	return v, nil
}

// parseEQBand parses "freq:gain:q[:type]" for the v2 parametric EQ wire
// format. Gains are dB and Q is a plain multiplier; both are scaled by 100.
// The filter type defaults to peaking when omitted.
func parseEQBand(s string) (quicky.EQBand, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 && len(parts) != 4 {
		return quicky.EQBand{}, fmt.Errorf("invalid EQ band %q (expected freq:gain:q[:type])", s)
	}
	freq, err := parseFreq(parts[0])
	if err != nil {
		return quicky.EQBand{}, err
	}
	gain, err := parseGainDB(parts[1])
	if err != nil {
		return quicky.EQBand{}, err
	}
	q, err := parseQ(parts[2])
	if err != nil {
		return quicky.EQBand{}, err
	}
	bandType := byte(2)
	if len(parts) == 4 {
		bandType, err = parseFilterType(parts[3])
		if err != nil {
			return quicky.EQBand{}, err
		}
	}
	return quicky.EQBand{Freq: freq, Gain: gain, Q: q, BandType: bandType}, nil
}

const maxEQBands = 20

func parseEQBands(args []string) ([]quicky.EQBand, error) {
	if len(args) < 1 || len(args) > maxEQBands {
		return nil, fmt.Errorf("expected 1-%d EQ bands", maxEQBands)
	}
	bands := make([]quicky.EQBand, 0, len(args))
	for _, arg := range args {
		band, err := parseEQBand(arg)
		if err != nil {
			return nil, err
		}
		bands = append(bands, band)
	}
	return bands, nil
}

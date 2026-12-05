package main

import (
	"fmt"
	"strings"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

const responseTimeout = 5 * time.Second

func awaitEvent(events <-chan quicky.Event, ids ...byte) (quicky.Event, error) {
	timer := time.NewTimer(responseTimeout)
	defer timer.Stop()
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return quicky.Event{}, fmt.Errorf("event stream closed while waiting for a response")
			}
			for _, id := range ids {
				if ev.CmdID == id {
					if ev.Error != nil {
						return ev, fmt.Errorf("parse 0x%02X response: %w", ev.CmdID, ev.Error)
					}
					return ev, nil
				}
			}
		case <-timer.C:
			return quicky.Event{}, fmt.Errorf("timed out after %s waiting for a response", responseTimeout)
		}
	}
}

func eqReadCommand(args []string) (deviceAction, error) {
	const usage = "eq-read [v1|v2]"
	if err := checkArgs(args, 0, 1, usage); err != nil {
		return nil, err
	}
	request := byte(0x22)
	if len(args) == 1 {
		switch strings.ToLower(args[0]) {
		case "v2":
			request = 0x22
		case "v1":
			request = 0x20
		default:
			return nil, usagef("usage: quicky device <mac> %s\ninvalid version %q (v1 or v2)", usage, args[0])
		}
	}
	return func(c *quicky.Client) error {
		events := c.Events()
		if err := c.RequestData(request); err != nil {
			return fmt.Errorf("request EQ: %w", err)
		}
		ev, err := awaitEvent(events, 0x20, 0x22, 0x46, 0x47)
		if err != nil {
			return err
		}
		eq, ok := ev.Parsed.(quicky.EQParams)
		if !ok {
			return fmt.Errorf("unexpected EQ response for cmd 0x%02X", ev.CmdID)
		}
		fmt.Printf("EQ type=0x%02X masterGain=%.2f dB\n", eq.EQType, float64(eq.MasterGain)/100)
		printed := false
		for _, band := range eq.Bands {
			if band.Freq == 0 {
				continue
			}
			if ev.CmdID == 0x20 {
				fmt.Printf("  freq=%dHz gain=%.2f dB q=%.2f\n", band.Freq, float64(band.Gain)/100, float64(band.Q)/100)
			} else {
				fmt.Printf("  freq=%dHz gain=%.2f dB q=%.2f type=%d(%s)\n",
					band.Freq, float64(band.Gain)/100, float64(band.Q)/100,
					band.BandType, filterTypeNames[band.BandType])
			}
			printed = true
		}
		if !printed {
			fmt.Println("  (no active EQ bands)")
		}
		return nil
	}, nil
}

func eqSetCommand(set func(*quicky.Client, byte, int16, []quicky.EQBand) error, usage string) func([]string) (deviceAction, error) {
	return func(args []string) (deviceAction, error) {
		if err := checkArgs(args, 3, -1, usage); err != nil {
			return nil, err
		}
		index, err := parseByte(args[0])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nindex: %v", usage, err)
		}
		masterGain, err := parseGainDB(args[1])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nmasterGain: %v", usage, err)
		}
		bands, err := parseEQBands(args[2:])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
		}
		return func(c *quicky.Client) error {
			if err := set(c, index, masterGain, bands); err != nil {
				return err
			}
			fmt.Printf("EQ set (index=%d, masterGain=%.2f dB, bands=%d)\n", index, float64(masterGain)/100, len(bands))
			return nil
		}, nil
	}
}

var presetFrequencies = []uint16{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}
var presetQs = []uint16{150, 150, 150, 150, 200, 300, 300, 300, 300, 300}

func eqPresetCommand(args []string) (deviceAction, error) {
	const usage = "eq-preset <index> <masterGain> <gain1..gain10>"
	if err := checkArgs(args, 12, 12, usage); err != nil {
		return nil, err
	}
	index, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nindex: %v", usage, err)
	}
	masterGain, err := parseGainDB(args[1])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nmasterGain: %v", usage, err)
	}
	bands := make([]quicky.EQBand, 0, len(presetFrequencies))
	for i, arg := range args[2:] {
		gain, err := parseGainDB(arg)
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\ngain%d: %v", usage, i+1, err)
		}
		bands = append(bands, quicky.EQBand{Freq: presetFrequencies[i], Gain: gain, Q: presetQs[i], BandType: 2})
	}
	return func(c *quicky.Client) error {
		if err := c.SetEQV1(index, masterGain, bands); err != nil {
			return err
		}
		fmt.Printf("EQ preset sent (index=%d, masterGain=%.2f dB, bands=10)\n", index, float64(masterGain)/100)
		return nil
	}, nil
}

func eqDirectCommand(args []string) (deviceAction, error) {
	const usage = "eq-direct <type> <hex bytes>"
	if err := checkArgs(args, 2, -1, usage); err != nil {
		return nil, err
	}
	eqType, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\ntype: %v", usage, err)
	}
	data, err := parseHexBytes(strings.Join(args[1:], " "))
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	if len(data) > 254 {
		return nil, usagef("usage: quicky device <mac> %s\ntoo many bytes (%d, max 254)", usage, len(data))
	}
	return func(c *quicky.Client) error {
		if err := c.WriteEQDirect(eqType, data); err != nil {
			return err
		}
		fmt.Printf("Raw EQ write sent (type=0x%02X, bytes=%d)\n", eqType, len(data))
		return nil
	}, nil
}

func maxEQCountCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "max-eq-count"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		count, err := c.ReadMaxEQCount()
		if err != nil {
			return fmt.Errorf("read max EQ count: %w", err)
		}
		fmt.Printf("Max EQ bands: %d\n", count)
		return nil
	}, nil
}

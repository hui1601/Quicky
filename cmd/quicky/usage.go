package main

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// deviceCommandGroups controls the order and grouping of device commands in
// the help output. Every command in deviceCommands must appear here exactly
// once; TestDeviceCommandsListed enforces that.
var deviceCommandGroups = []struct {
	Title string
	Names []string
}{
	{"Device information", []string{"info", "version", "battery", "caps"}},
	{"Noise control", []string{"anc", "anc-custom", "noise-value"}},
	{"Audio", []string{
		"volume", "tone-volume", "latency", "low-latency", "ldac",
		"adaptive-eq", "spatial", "focus", "env", "music-mode", "play-mode",
		"balance", "tws", "music-control",
	}},
	{"Wearing and fit", []string{"in-ear", "in-ear-sensitivity", "wearing", "wearing-v2", "earfit"}},
	{"LED and power", []string{"led", "led-mode", "led-effect", "light-flash", "sleep", "standby", "auto-off", "power-manager"}},
	{"Equalizer", []string{"eq-read", "eq-set", "eq-preset", "eq-left", "eq-right", "eq-direct", "max-eq-count"}},
	{"Controls and time", []string{
		"key-read", "key-set", "sync-time", "alarm-add", "alarm-delete",
		"alarm-edit", "ai", "custom-eq-test", "game-config", "tone",
		"take-photo", "test-mode", "audio-language",
	}},
	{"Music library", []string{"music-status", "music-info"}},
	{"Diagnostics", []string{"req", "listen", "raw", "read-state", "read-settings", "read-eq-raw", "read-key-raw"}},
	{"Device administration", []string{"rename", "reset", "pairing-clear", "factory-reset"}},
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Quicky - QCY Bluetooth Earphones Controller")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  quicky scan [--timeout 10s]")
	fmt.Fprintln(w, "  quicky device [--vendor <type>] [--timeout 45s] <mac> <command> [args...]")
	fmt.Fprintln(w, "  quicky help")
	fmt.Fprintln(w, "  quicky device help")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Vendor types: standard (default), qcy, jl, jl-new, zr, bes, wuqi, airoha, xiaomi")
	fmt.Fprintln(w, "Numbers accept decimal or 0x-prefixed hex. EQ gains are dB, Q is a multiplier.")
	fmt.Fprintln(w, "Bad usage exits 2; connection/read/write failures exit 1.")
	printDeviceCommandList(w)
}

func printDeviceUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  quicky device [--vendor <type>] [--timeout 45s] <mac> <command> [args...]")
	fmt.Fprintln(w, "  quicky device help")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Vendor types: standard (default), qcy, jl, jl-new, zr, bes, wuqi, airoha, xiaomi")
	fmt.Fprintln(w, "Connect timeout: --timeout <Go duration> (default 45s)")
	fmt.Fprintln(w, "MAC format: AA:BB:CC:DD:EE:FF (hyphens also accepted)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Numbers accept decimal or 0x-prefixed hex. EQ gains are dB, Q is a multiplier.")
	printDeviceCommandList(w)
}

func printDeviceCommandList(w io.Writer) {
	fmt.Fprintln(w, "\nDevice commands:")
	for _, group := range deviceCommandGroups {
		fmt.Fprintf(w, "\n%s:\n", group.Title)
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		for _, name := range group.Names {
			spec, ok := deviceCommands[name]
			if !ok {
				continue
			}
			fmt.Fprintf(tw, "  %s\t%s\n", spec.usage, spec.summary)
		}
		tw.Flush()
	}
	fmt.Fprintln(w)
}

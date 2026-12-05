package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"github.com/hui1601/Quicky/internal/tui"
)

const usageText = `quicky-tui — interactive QCY earbud console over BLE

Usage:
  quicky-tui [flags]

Flags:
  --device <mac>     connect to this address instead of selecting from a scan
  --vendor <name>    dialect: auto, standard, jl, jl-new, zr, bes, wuqi
                     (default auto; scans use the advertised dialect)
  --timeout <dur>    connection timeout, for example 25s (default 25s)
  --snapshot         print one disconnected dashboard frame and exit
  -h, --help         show this help

The interface is keyboard driven: tab switches panels, enter activates,
? lists every binding, and q quits. Ctrl-C restores the terminal.
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" || arg == "-help" {
			fmt.Print(usageText)
			return 0
		}
	}

	flags := flag.NewFlagSet("quicky-tui", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() { fmt.Fprint(flags.Output(), usageText) }

	device := flags.String("device", "", "device MAC address")
	vendorName := flags.String("vendor", "auto", "vendor dialect")
	timeout := flags.Duration("timeout", 25*time.Second, "connection timeout")
	snapshot := flags.Bool("snapshot", false, "print one frame and exit")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "Error: unexpected argument %q\n\n", flags.Arg(0))
		flags.Usage()
		return 2
	}
	vendor, err := tui.ParseVendor(*vendorName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 2
	}

	if *snapshot {
		width, height := snapshotSize()
		model := tui.NewModel(nil, tui.Options{
			Vendor: vendor,
			Plain:  true,
			Width:  width,
			Height: height,
		})
		fmt.Println(model.Snapshot(width, height))
		return 0
	}

	session := tui.NewSession(*timeout)
	defer session.Close()
	model := tui.NewModel(session, tui.Options{
		Address: *device,
		Vendor:  vendor,
	})
	program := tea.NewProgram(model, tea.WithAltScreen())

	// Bubble Tea catches SIGINT and SIGTERM, restores the terminal, and
	// returns from Run; closing the session then releases the BLE client.
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "quicky-tui: %v\n", err)
		return 1
	}
	return 0
}

func snapshotSize() (int, int) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 || height <= 0 {
		return 100, 30
	}
	return width, height
}

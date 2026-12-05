package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage(os.Stdout)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return 0
	case "scan":
		return reportError(runScan(args[1:]))
	case "device":
		return reportError(runDevice(args[1:]))
	default:
		printError(usagef("unknown subcommand %q\n\nusage: quicky <scan|device|help>", args[0]))
		return 2
	}
}

// reportError prints err and maps it to the process exit code.
func reportError(err error) int {
	if err == nil {
		return 0
	}
	printError(err)
	return exitCode(err)
}

func printError(err error) {
	var ue usageError
	if errors.As(err, &ue) {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "Run 'quicky help' or 'quicky device help' for usage.")
		return
	}
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}

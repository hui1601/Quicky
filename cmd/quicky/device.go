package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

const defaultConnectTimeout = 45 * time.Second

type deviceAction func(*quicky.Client) error

type deviceCommand struct {
	usage     string // e.g. "anc <off|anc|outdoor|transparency>"
	summary   string
	localOnly bool
	build     func(args []string) (deviceAction, error)
}

type deviceOptions struct {
	vendor         quicky.VendorType
	connectTimeout time.Duration
}

func runDevice(args []string) (err error) {
	if len(args) == 0 {
		printDeviceUsage(os.Stderr)
		return usagef("missing device arguments")
	}
	if isHelpArg(args[0]) {
		printDeviceUsage(os.Stdout)
		return nil
	}

	var opts deviceOptions
	args, opts, err = parseDeviceOptions(args)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		printDeviceUsage(os.Stderr)
		return usagef("missing device arguments")
	}
	if isHelpArg(args[0]) {
		printDeviceUsage(os.Stdout)
		return nil
	}

	mac, err := parseMAC(args[0])
	if err != nil {
		return usagef("%v", err)
	}
	if len(args) < 2 {
		return usagef("usage: quicky device [--vendor <type>] [--timeout <duration>] <mac> <command> [args...]")
	}

	name := args[1]
	spec, ok := deviceCommands[name]
	if !ok {
		return usagef("unknown device command %q (see 'quicky device help')", name)
	}
	action, err := spec.build(args[2:])
	if err != nil {
		return err
	}

	if spec.localOnly {
		return action(nil)
	}

	client, err := quicky.NewWithVendor(mac, opts.vendor)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	fmt.Printf("Connecting to %s (vendor: %s)...\n", mac, opts.vendor)
	ctx, cancel := context.WithTimeout(context.Background(), opts.connectTimeout)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer func() {
		// Preserve the command result but surface a meaningful disconnect
		// failure instead of swallowing it.
		if derr := client.Disconnect(); derr != nil {
			err = errors.Join(err, fmt.Errorf("disconnect: %w", derr))
		}
	}()

	return action(client)
}

func parseDeviceOptions(args []string) (rest []string, opts deviceOptions, err error) {
	opts = deviceOptions{
		vendor:         quicky.VendorStandard,
		connectTimeout: defaultConnectTimeout,
	}
	for len(args) > 0 {
		arg := args[0]
		switch {
		case arg == "--":
			return args[1:], opts, nil
		case arg == "--vendor" || arg == "-vendor":
			if len(args) < 2 {
				return nil, opts, usagef("missing value for --vendor")
			}
			opts.vendor, err = parseVendorOption(args[1])
			if err != nil {
				return nil, opts, err
			}
			args = args[2:]
		case strings.HasPrefix(arg, "--vendor=") || strings.HasPrefix(arg, "-vendor="):
			_, value, _ := strings.Cut(arg, "=")
			opts.vendor, err = parseVendorOption(value)
			if err != nil {
				return nil, opts, err
			}
			args = args[1:]
		case arg == "--timeout" || arg == "-timeout":
			if len(args) < 2 {
				return nil, opts, usagef("missing value for --timeout")
			}
			opts.connectTimeout, err = parseConnectTimeout(args[1])
			if err != nil {
				return nil, opts, err
			}
			args = args[2:]
		case strings.HasPrefix(arg, "--timeout=") || strings.HasPrefix(arg, "-timeout="):
			_, value, _ := strings.Cut(arg, "=")
			opts.connectTimeout, err = parseConnectTimeout(value)
			if err != nil {
				return nil, opts, err
			}
			args = args[1:]
		case strings.HasPrefix(arg, "-"):
			return nil, opts, usagef("unknown device option %q", arg)
		default:
			return args, opts, nil
		}
	}
	return args, opts, nil
}

func parseVendorOption(value string) (quicky.VendorType, error) {
	vendor, err := parseVendorFlag(value)
	if err != nil {
		return vendor, usagef("%v", err)
	}
	return vendor, nil
}

func parseConnectTimeout(value string) (time.Duration, error) {
	timeout, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return 0, usagef("invalid --timeout %q (use a Go duration such as 45s)", value)
	}
	if timeout <= 0 {
		return 0, usagef("--timeout must be positive, got %q", value)
	}
	return timeout, nil
}

func isHelpArg(s string) bool {
	switch s {
	case "help", "-h", "--help":
		return true
	default:
		return false
	}
}

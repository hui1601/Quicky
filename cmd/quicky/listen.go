package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func listenCommand(args []string) (deviceAction, error) {
	const usage = "listen [--timeout <duration>]"
	fs := flag.NewFlagSet("listen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	timeout := fs.Duration("timeout", 0, "stop after this duration (0 = until Ctrl-C)")
	if err := fs.Parse(args); err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	if fs.NArg() != 0 {
		return nil, usagef("usage: quicky device <mac> %s", usage)
	}
	if *timeout < 0 {
		return nil, usagef("usage: quicky device <mac> %s\ntimeout must not be negative", usage)
	}
	return func(c *quicky.Client) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		events := c.Events()
		var timer *time.Timer
		var expire <-chan time.Time
		if *timeout > 0 {
			timer = time.NewTimer(*timeout)
			defer timer.Stop()
			expire = timer.C
		}
		fmt.Fprintln(os.Stderr, "Listening for events (Ctrl-C to stop)")
		for {
			select {
			case ev, ok := <-events:
				if !ok {
					return fmt.Errorf("event stream closed")
				}
				line, disconnected := formatEvent(ev)
				if line != "" {
					fmt.Println(line)
				}
				if ev.Error != nil {
					fmt.Fprintf(os.Stderr, "event parse error: %v\n", ev.Error)
				}
				if disconnected {
					return nil
				}
			case <-ctx.Done():
				return nil
			case <-expire:
				return nil
			}
		}
	}, nil
}

// formatEvent renders every event kind explicitly. Transport/synthetic events
// must not masquerade as command 0x00.
func formatEvent(ev quicky.Event) (line string, disconnected bool) {
	switch ev.Type {
	case quicky.EventConnected:
		return "connected", false
	case quicky.EventDisconnected:
		return "disconnected", true
	case quicky.EventRawNotification, quicky.EventUnsupported, quicky.EventEQCharacteristic:
		name := eventTypeName(ev.Type)
		if ev.Characteristic != "" {
			return fmt.Sprintf("type=%s characteristic=%s raw=%X", name, ev.Characteristic, ev.Raw), false
		}
		return fmt.Sprintf("type=%s raw=%X", name, ev.Raw), false
	default:
		return fmt.Sprintf("cmd=0x%02X raw=%X", ev.CmdID, ev.Raw), false
	}
}

func eventTypeName(t quicky.EventType) string {
	switch t {
	case quicky.EventEQCharacteristic:
		return "eq-characteristic"
	case quicky.EventRawNotification:
		return "raw-notification"
	case quicky.EventUnsupported:
		return "unsupported"
	default:
		return fmt.Sprintf("event-0x%02X", byte(t))
	}
}

package main

import (
	"fmt"

	quicky "github.com/hui1601/Quicky/lib"
)

func keyReadCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "key-read"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		events := c.Events()
		if err := c.RequestData(0x2B); err != nil {
			return fmt.Errorf("request key mappings: %w", err)
		}
		ev, err := awaitEvent(events, 0x2B)
		if err != nil {
			return err
		}
		mappings, ok := ev.Parsed.([]quicky.ResponseKeyMapping)
		if !ok {
			return fmt.Errorf("unexpected key mapping response (cmd=0x%02X)", ev.CmdID)
		}
		if len(mappings) == 0 {
			fmt.Println("No key mappings reported")
			return nil
		}
		for _, m := range mappings {
			keyLabel := keyName(m.Key)
			funcLabel := funcName(m.Func)
			if keyLabel != "" || funcLabel != "" {
				fmt.Printf("key=0x%02X func=0x%02X (%s -> %s)\n", m.Key, m.Func, keyLabel, funcLabel)
			} else {
				fmt.Printf("key=0x%02X func=0x%02X\n", m.Key, m.Func)
			}
		}
		return nil
	}, nil
}

func keySetCommand(args []string) (deviceAction, error) {
	const usage = "key-set <key:func> ..."
	if err := checkArgs(args, 1, -1, usage); err != nil {
		return nil, err
	}
	if len(args) > 127 {
		return nil, usagef("usage: quicky device <mac> %s\nat most 127 mappings fit in one command", usage)
	}
	mappings := make([]quicky.KeyMapping, 0, len(args))
	for _, arg := range args {
		m, err := parseKeyMapping(arg)
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
		}
		mappings = append(mappings, m)
	}
	return func(c *quicky.Client) error {
		if err := c.WriteKeyFunctions(mappings); err != nil {
			return err
		}
		fmt.Printf("Wrote %d key mappings\n", len(mappings))
		return nil
	}, nil
}

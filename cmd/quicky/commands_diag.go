package main

import (
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

func reqCommand(args []string) (deviceAction, error) {
	const usage = "req <cmdId>"
	if err := checkArgs(args, 1, 1, usage); err != nil {
		return nil, err
	}
	cmdID, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.RequestData(cmdID); err != nil {
			return err
		}
		fmt.Printf("Requested 0x%02X\n", cmdID)
		return nil
	}, nil
}

// rawCommand sends a raw command frame. The first byte is the command id and
// the remaining bytes are its parameters, matching SendRawCommand's contract.
func rawCommand(args []string) (deviceAction, error) {
	const usage = "raw <hex bytes>"
	if err := checkArgs(args, 1, -1, usage); err != nil {
		return nil, err
	}
	data, err := parseHexBytes(strings.Join(args, " "))
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	cmdID, params := data[0], data[1:]
	return func(c *quicky.Client) error {
		if err := c.SendRawCommand(cmdID, params); err != nil {
			return err
		}
		fmt.Printf("Raw command sent (cmd=0x%02X, params=%X)\n", cmdID, params)
		return nil
	}, nil
}

func readHexCommand(usage, label string, read func(*quicky.Client) ([]byte, error)) func([]string) (deviceAction, error) {
	return func(args []string) (deviceAction, error) {
		if err := checkArgs(args, 0, 0, usage); err != nil {
			return nil, err
		}
		return func(c *quicky.Client) error {
			data, err := read(c)
			if err != nil {
				return fmt.Errorf("read %s: %w", strings.ToLower(label), err)
			}
			if len(data) == 0 {
				fmt.Printf("%s: (empty)\n", label)
				return nil
			}
			fmt.Printf("%s: %X\n", label, data)
			return nil
		}, nil
	}
}

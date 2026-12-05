package main

import (
	"fmt"

	quicky "github.com/hui1601/Quicky/lib"
)

// boolCommand builds the common <on|off> command shape.
func boolCommand(usage, label string, set func(*quicky.Client, bool) error) func([]string) (deviceAction, error) {
	return func(args []string) (deviceAction, error) {
		if err := checkArgs(args, 1, 1, usage); err != nil {
			return nil, err
		}
		on, err := parseToggle(args[0])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
		}
		return func(c *quicky.Client) error {
			if err := set(c, on); err != nil {
				return err
			}
			fmt.Printf("%s set to %s\n", label, onOff(on))
			return nil
		}, nil
	}
}

// byteCommand builds a single numeric argument command with an explicit range.
func byteCommand(usage, label string, min, max byte, set func(*quicky.Client, byte) error) func([]string) (deviceAction, error) {
	return func(args []string) (deviceAction, error) {
		if err := checkArgs(args, 1, 1, usage); err != nil {
			return nil, err
		}
		v, err := parseByteInRange(args[0], min, max)
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
		}
		return func(c *quicky.Client) error {
			if err := set(c, v); err != nil {
				return err
			}
			fmt.Printf("%s set to %d\n", label, v)
			return nil
		}, nil
	}
}

// switchCommand accepts on/off or an explicit protocol state byte.
func switchCommand(usage, label string, set func(*quicky.Client, byte) error) func([]string) (deviceAction, error) {
	return func(args []string) (deviceAction, error) {
		if err := checkArgs(args, 1, 1, usage); err != nil {
			return nil, err
		}
		state, err := parseSwitchState(args[0])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
		}
		return func(c *quicky.Client) error {
			if err := set(c, state); err != nil {
				return err
			}
			fmt.Printf("%s set to 0x%02X\n", label, state)
			return nil
		}, nil
	}
}

func noArgCommand(usage, success string, run func(*quicky.Client) error) func([]string) (deviceAction, error) {
	return func(args []string) (deviceAction, error) {
		if err := checkArgs(args, 0, 0, usage); err != nil {
			return nil, err
		}
		return func(c *quicky.Client) error {
			if err := run(c); err != nil {
				return err
			}
			fmt.Println(success)
			return nil
		}, nil
	}
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

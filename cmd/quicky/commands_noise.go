package main

import (
	"errors"
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

func ancCommand(args []string) (deviceAction, error) {
	const usage = "anc <off|anc|outdoor|transparency>"
	if err := checkArgs(args, 1, 1, usage); err != nil {
		return nil, err
	}
	mode, err := parseANCMode(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	return func(c *quicky.Client) error {
		// Preserve the previous CLI behavior: turn the LED off before
		// switching ANC. Both failures are meaningful.
		ledErr := c.SetLEDMode(false)
		ancErr := c.SetNoiseCancelMode(mode)
		if err := errors.Join(ledErr, ancErr); err != nil {
			return err
		}
		fmt.Printf("ANC mode set to %s\n", args[0])
		return nil
	}, nil
}

func ancCustomCommand(args []string) (deviceAction, error) {
	const usage = "anc-custom <scene> <level> [depth]"
	if err := checkArgs(args, 2, 3, usage); err != nil {
		return nil, err
	}
	mode, maxLevel, err := parseANCScene(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	level, err := parseByteInRange(args[1], 1, maxLevel)
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nlevel: %v", usage, err)
	}
	depth := byte(0)
	if len(args) == 3 {
		depth, err = parseByteInRange(args[2], 0, 254)
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\ndepth: %v", usage, err)
		}
	}
	return func(c *quicky.Client) error {
		ledErr := c.SetLEDMode(false)
		ancErr := c.SetANCSetting(mode, level, depth)
		if err := errors.Join(ledErr, ancErr); err != nil {
			return err
		}
		fmt.Printf("Custom ANC set to %s level %d (depth %d)\n", args[0], level, depth)
		return nil
	}, nil
}

func volumeCommand(args []string) (deviceAction, error) {
	const usage = "volume <level|left> [right]"
	if err := checkArgs(args, 1, 2, usage); err != nil {
		return nil, err
	}
	left, err := parseByteInRange(args[0], 0, 100)
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nleft: %v", usage, err)
	}
	right := left
	if len(args) == 2 {
		right, err = parseByteInRange(args[1], 0, 100)
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nright: %v", usage, err)
		}
	}
	return func(c *quicky.Client) error {
		if err := c.SetVolume(left, right); err != nil {
			return err
		}
		fmt.Printf("Volume set to L:%d R:%d\n", left, right)
		return nil
	}, nil
}

func renameCommand(args []string) (deviceAction, error) {
	const usage = "rename <name>"
	if err := checkArgs(args, 1, -1, usage); err != nil {
		return nil, err
	}
	name := strings.Join(args, " ")
	if err := validName(name); err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.SetName(name); err != nil {
			return err
		}
		fmt.Printf("Rename command sent: %s\n", name)
		return nil
	}, nil
}

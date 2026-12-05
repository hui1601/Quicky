package main

import (
	"fmt"

	quicky "github.com/hui1601/Quicky/lib"
)

func powerManagerCommand(args []string) (deviceAction, error) {
	const usage = "power-manager <reserveTime> <currentTime>"
	if err := checkArgs(args, 2, 2, usage); err != nil {
		return nil, err
	}
	reserve, err := parseNonNegativeInt32(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nreserveTime: %v", usage, err)
	}
	current, err := parseNonNegativeInt32(args[1])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\ncurrentTime: %v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.SetPowerManager(reserve, current); err != nil {
			return err
		}
		fmt.Printf("Power manager set (reserve=%d, current=%d)\n", reserve, current)
		return nil
	}, nil
}

func autoOffCommand(args []string) (deviceAction, error) {
	const usage = "auto-off <0-65535>"
	if err := checkArgs(args, 1, 1, usage); err != nil {
		return nil, err
	}
	minutes, err := parseUint16(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.SetAutoOffTime(int(minutes)); err != nil {
			return err
		}
		fmt.Printf("Auto power-off time set to %d minutes\n", minutes)
		return nil
	}, nil
}

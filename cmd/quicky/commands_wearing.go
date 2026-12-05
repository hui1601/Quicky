package main

import (
	"fmt"

	quicky "github.com/hui1601/Quicky/lib"
)

func wearingCommand(args []string) (deviceAction, error) {
	const usage = "wearing <on|off> [musicIndex] [ancIndex]"
	if err := checkArgs(args, 1, 3, usage); err != nil {
		return nil, err
	}
	on, err := parseToggle(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	musicIndex, ancIndex := byte(1), byte(1)
	if len(args) >= 2 {
		musicIndex, err = parseByte(args[1])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nmusicIndex: %v", usage, err)
		}
	}
	if len(args) == 3 {
		ancIndex, err = parseByte(args[2])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nancIndex: %v", usage, err)
		}
	}
	return func(c *quicky.Client) error {
		if err := c.SetWearingDetection(on, musicIndex, ancIndex); err != nil {
			return err
		}
		fmt.Printf("Wearing detection set to %s (music=%d, anc=%d)\n", onOff(on), musicIndex, ancIndex)
		return nil
	}, nil
}

func wearingV2Command(args []string) (deviceAction, error) {
	const usage = "wearing-v2 <on|off> [musicIndex] [ancIndex] [tone]"
	if err := checkArgs(args, 1, 4, usage); err != nil {
		return nil, err
	}
	on, err := parseToggle(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	musicIndex, ancIndex := byte(1), byte(1)
	tone := false
	if len(args) >= 2 {
		musicIndex, err = parseByte(args[1])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nmusicIndex: %v", usage, err)
		}
	}
	if len(args) >= 3 {
		ancIndex, err = parseByte(args[2])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\nancIndex: %v", usage, err)
		}
	}
	if len(args) == 4 {
		tone, err = parseToggle(args[3])
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\ntone: %v", usage, err)
		}
	}
	return func(c *quicky.Client) error {
		if err := c.SetWearingDetectionV2(on, musicIndex, ancIndex, tone); err != nil {
			return err
		}
		fmt.Printf("Wearing detection v2 set to %s (music=%d, anc=%d, tone=%s)\n", onOff(on), musicIndex, ancIndex, onOff(tone))
		return nil
	}, nil
}

func earfitCommand(args []string) (deviceAction, error) {
	const usage = "earfit <start|stop>"
	if err := checkArgs(args, 1, 1, usage); err != nil {
		return nil, err
	}
	start, err := parseEarTipAction(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	return func(c *quicky.Client) error {
		var fitErr error
		if start {
			fitErr = c.StartEarTipFitTest()
		} else {
			fitErr = c.StopEarTipFitTest()
		}
		if fitErr != nil {
			return fitErr
		}
		if start {
			fmt.Println("Ear-tip fit test started")
		} else {
			fmt.Println("Ear-tip fit test stopped")
		}
		return nil
	}, nil
}

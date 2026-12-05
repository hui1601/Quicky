package main

import (
	"fmt"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func syncTimeCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "sync-time"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		if err := c.SyncTime(time.Now()); err != nil {
			return err
		}
		fmt.Println("Time synchronized")
		return nil
	}, nil
}

func alarmAddCommand(args []string) (deviceAction, error) {
	const usage = "alarm-add <id> <hour> <minute> <cycle>"
	if err := checkArgs(args, 4, 4, usage); err != nil {
		return nil, err
	}
	id, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nid: %v", usage, err)
	}
	hour, err := parseByteInRange(args[1], 0, 23)
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nhour: %v", usage, err)
	}
	minute, err := parseByteInRange(args[2], 0, 59)
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nminute: %v", usage, err)
	}
	cycle, err := parseByte(args[3])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\ncycle: %v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.AddAlarm(id, hour, minute, cycle); err != nil {
			return err
		}
		fmt.Printf("Alarm %d added (%02d:%02d, cycle=%d)\n", id, hour, minute, cycle)
		return nil
	}, nil
}

func alarmDeleteCommand(args []string) (deviceAction, error) {
	const usage = "alarm-delete <id>"
	if err := checkArgs(args, 1, 1, usage); err != nil {
		return nil, err
	}
	id, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nid: %v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.DeleteAlarm(id); err != nil {
			return err
		}
		fmt.Printf("Alarm %d deleted\n", id)
		return nil
	}, nil
}

func alarmEditCommand(args []string) (deviceAction, error) {
	const usage = "alarm-edit <id> <on|off> <hour> <minute> <cycle> <index>"
	if err := checkArgs(args, 6, 6, usage); err != nil {
		return nil, err
	}
	id, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nid: %v", usage, err)
	}
	enable, err := parseToggle(args[1])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
	}
	hour, err := parseByteInRange(args[2], 0, 23)
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nhour: %v", usage, err)
	}
	minute, err := parseByteInRange(args[3], 0, 59)
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nminute: %v", usage, err)
	}
	cycle, err := parseByte(args[4])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\ncycle: %v", usage, err)
	}
	index, err := parseByte(args[5])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nindex: %v", usage, err)
	}
	return func(c *quicky.Client) error {
		if err := c.EditAlarm(id, enable, hour, minute, cycle, index); err != nil {
			return err
		}
		fmt.Printf("Alarm %d edited (enabled=%v, %02d:%02d, cycle=%d, index=%d)\n", id, enable, hour, minute, cycle, index)
		return nil
	}, nil
}

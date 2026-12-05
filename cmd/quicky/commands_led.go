package main

import (
	"fmt"
	"image/color"

	quicky "github.com/hui1601/Quicky/lib"
)

func ledEffectCommand(args []string) (deviceAction, error) {
	const usage = "led-effect <speed> <brightness> <effect> <r,g,b>..."
	if err := checkArgs(args, 4, -1, usage); err != nil {
		return nil, err
	}
	speed, err := parseByte(args[0])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nspeed: %v", usage, err)
	}
	brightness, err := parseByte(args[1])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\nbrightness: %v", usage, err)
	}
	effect, err := parseByte(args[2])
	if err != nil {
		return nil, usagef("usage: quicky device <mac> %s\neffect: %v", usage, err)
	}
	if len(args)-3 > 84 {
		return nil, usagef("usage: quicky device <mac> %s\nat most 84 colors fit in one command", usage)
	}
	colors := make([]color.RGBA, 0, len(args)-3)
	for _, arg := range args[3:] {
		c, err := parseColor(arg)
		if err != nil {
			return nil, usagef("usage: quicky device <mac> %s\n%v", usage, err)
		}
		colors = append(colors, c)
	}
	return func(c *quicky.Client) error {
		if err := c.SetLEDEffect(speed, brightness, effect, colors); err != nil {
			return err
		}
		fmt.Printf("LED effect set (speed=%d, brightness=%d, effect=%d, colors=%d)\n", speed, brightness, effect, len(colors))
		return nil
	}, nil
}

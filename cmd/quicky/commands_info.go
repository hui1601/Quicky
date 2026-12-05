package main

import (
	"errors"
	"fmt"
	"os"

	quicky "github.com/hui1601/Quicky/lib"
)

func infoCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "info"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		version, versionErr := c.ReadVersion()
		if versionErr != nil {
			fmt.Fprintf(os.Stderr, "Error reading version: %v\n", versionErr)
		} else {
			printVersion(version)
		}
		battery, batteryErr := c.ReadBattery()
		if batteryErr != nil {
			fmt.Fprintf(os.Stderr, "Error reading battery: %v\n", batteryErr)
		} else {
			printBattery(battery)
		}
		return errors.Join(versionErr, batteryErr)
	}, nil
}

func versionCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "version"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		version, err := c.ReadVersion()
		if err != nil {
			return fmt.Errorf("read version: %w", err)
		}
		printVersion(version)
		return nil
	}, nil
}

func batteryCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "battery"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		battery, err := c.ReadBattery()
		if err != nil {
			return fmt.Errorf("read battery: %w", err)
		}
		printBattery(battery)
		return nil
	}, nil
}

func capsCommand(args []string) (deviceAction, error) {
	if err := checkArgs(args, 0, 0, "caps"); err != nil {
		return nil, err
	}
	return func(c *quicky.Client) error {
		fmt.Printf("Vendor: %s\n", c.Vendor())
		fmt.Printf("MTU: %d bytes\n", c.MTU())
		fmt.Printf("Max payload: %d bytes\n", c.MaxPayload())
		fmt.Printf("Parametric EQ: %v\n", c.SupportsParametricEQ())
		fmt.Printf("Raw GATT: %v\n", c.SupportsRawGATT())
		fmt.Printf("Wuqi channel: %v\n", c.HasWuqiChannel())
		return nil
	}, nil
}

func printVersion(version quicky.Version) {
	fmt.Printf("Firmware Version (Left):  %s\n", version.Left)
	if version.Right != "" {
		fmt.Printf("Firmware Version (Right): %s\n", version.Right)
	}
}

func printBattery(battery quicky.Battery) {
	fmt.Println("Battery Levels:")
	fmt.Printf("  Left:  %d%% (Charging: %v)\n", battery.Left.Level, battery.Left.Charging)
	fmt.Printf("  Right: %d%% (Charging: %v)\n", battery.Right.Level, battery.Right.Charging)
	fmt.Printf("  Case:  %d%% (Charging: %v)\n", battery.Case.Level, battery.Case.Charging)
}

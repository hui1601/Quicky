package quicky

import "github.com/hui1601/Quicky/internal/response"

type Battery = response.Battery
type BatteryInfo = response.BatteryInfo
type Version = response.Version

func (c *Client) ReadBattery() (Battery, error) {
	return c.dev.ReadBattery()
}

func (c *Client) ReadVersion() (Version, error) {
	return c.dev.ReadVersion()
}

// ParseParametricEQ decodes a 0x20/0x22/0x46/0x47 response.

package quicky

import "github.com/hui1601/Quicky/internal/device"

func (c *Client) SupportsParametricEQ() bool {
	_, ok := c.dev.(device.ParametricEQDevice)
	return ok
}

// SupportsRawGATT reports whether raw characteristic reads/writes exist.
func (c *Client) SupportsRawGATT() bool {
	_, ok := c.dev.(device.RawGATT)
	return ok
}

// HasWuqiChannel reports the opportunistic 0x7033/0x2001 diagnostics bridge.
func (c *Client) HasWuqiChannel() bool {
	ch, ok := c.dev.(device.WuqiChannel)
	return ok && ch.HasWuqiChannel()
}

// SendWuqiSoundFrame sends a raw SoundProtocol3936 frame over the diagnostics
// bridge.
func (c *Client) SendWuqiSoundFrame(key [2]byte, payload []byte) error {
	ch, ok := c.dev.(device.WuqiChannel)
	if !ok {
		return ErrUnsupported
	}
	return ch.SendWuqiSoundFrame(key, payload)
}

// SendWuqiSoundCommand sends a WuQi firmware command ID over the diagnostics
// bridge or a WuQi-only connection.
func (c *Client) SendWuqiSoundCommand(cmdID int, payload []byte) error {
	ch, ok := c.dev.(device.WuqiChannel)
	if !ok {
		return ErrUnsupported
	}
	return ch.SendWuqiSoundCommand(cmdID, payload)
}

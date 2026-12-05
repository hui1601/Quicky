package quicky

import (
	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/device"
)

func (c *Client) ReadMaxEQCount() (byte, error) {
	eq, ok := c.dev.(device.ParametricEQDevice)
	if !ok {
		return 0, ErrUnsupported
	}
	return eq.ReadMaxEQCount()
}

// MaxEQCount builds the 0x44 query frame (for callers that send it directly).
func (c *Client) MaxEQCount() error {
	return c.send(command.NewMaxEQCountCommand())
}

type EQBand struct {
	Freq     uint16
	Gain     int16
	Q        uint16
	BandType byte
}

// ParametricBand is the float-based band record used by the parametric
// EQ codec.
type ParametricBand = command.ParametricBand

func toInternalBands(bands []EQBand) []command.EQBand {
	out := make([]command.EQBand, len(bands))
	for i, b := range bands {
		out[i] = command.EQBand{Freq: b.Freq, Gain: b.Gain, Q: b.Q, BandType: b.BandType}
	}
	return out
}

func (c *Client) SetEQV1(eqIndex byte, masterGain int16, bands []EQBand) error {
	return c.send(command.NewEQV1Command(eqIndex, masterGain, toInternalBands(bands)))
}

func (c *Client) SetEQV2(eqIndex byte, masterGain int16, bands []EQBand) error {
	return c.send(command.NewEQV2Command(eqIndex, masterGain, toInternalBands(bands)))
}

func (c *Client) SetEQLeft(eqIndex byte, masterGain int16, bands []EQBand) error {
	return c.send(command.NewEQLeftCommand(eqIndex, masterGain, toInternalBands(bands)))
}

func (c *Client) SetEQRight(eqIndex byte, masterGain int16, bands []EQBand) error {
	return c.send(command.NewEQRightCommand(eqIndex, masterGain, toInternalBands(bands)))
}

func (c *Client) WriteEQDirect(eqType byte, data []byte) error {
	return c.dev.WriteEQ(command.NewEQDirectData(eqType, data))
}

// SetParametricEQ writes a custom-band 0x22 curve (sorted, sanitized, capped
// at 20 bands by the codec).
func (c *Client) SetParametricEQ(preGainDB float64, bands []ParametricBand) error {
	eq, ok := c.dev.(device.ParametricEQDevice)
	if !ok {
		return ErrUnsupported
	}
	return eq.SetParametricEQ(preGainDB, bands)
}

// ReadParametricEQ reads the 0x22 curve through the 0xFE request path.
func (c *Client) ReadParametricEQ() (ParametricEQ, error) {
	eq, ok := c.dev.(device.ParametricEQDevice)
	if !ok {
		return ParametricEQ{}, ErrUnsupported
	}
	return eq.ReadParametricEQ()
}

// SetBESEQ writes the fixed 125-byte H4/BES SET_EQ_SETTING value to 0x000B.
func (c *Client) SetBESEQ(presetID int, preGainDB float64, bands []ParametricBand) error {
	eq, ok := c.dev.(device.ParametricEQDevice)
	if !ok {
		return ErrUnsupported
	}
	return eq.SetBESEQ(presetID, preGainDB, bands)
}

// ReadBESEQ reads and decodes the 127-byte GET_EQ_SETTING frame.
func (c *Client) ReadBESEQ() (ParametricEQ, error) {
	eq, ok := c.dev.(device.ParametricEQDevice)
	if !ok {
		return ParametricEQ{}, ErrUnsupported
	}
	return eq.ReadBESEQ()
}

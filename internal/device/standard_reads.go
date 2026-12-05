package device

import (
	"context"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/constant"
	"github.com/hui1601/Quicky/internal/response"
)

// ReadBattery reads 0x0008 (falling back to a 0xFE 0x2F request) and also
// emits the resulting 0x2F event on the client stream.
func (c *StandardClient) ReadBattery() (response.Battery, error) {
	if data, err := c.baseClient.readChar(context.Background(), constant.BatteryUUID.String()); err == nil {
		c.handleRead(constant.BatteryUUID.String(), data)
		return response.ParseBattery(data)
	}
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x2F },
		func() error { return c.SendCommand(command.NewRequestDataCommand(0x2F)) })
	if err != nil {
		return response.Battery{}, err
	}
	if battery, ok := ev.Parsed.(response.Battery); ok {
		return battery, nil
	}
	return response.ParseBattery(ev.Raw)
}

// ReadVersion reads 0x0007 (falling back to a 0xFE 0x30 request) and also
// emits the resulting 0x30 event.
func (c *StandardClient) ReadVersion() (response.Version, error) {
	if data, err := c.baseClient.readChar(context.Background(), constant.VersionUUID.String()); err == nil {
		c.handleRead(constant.VersionUUID.String(), data)
		return response.ParseVersion(data)
	}
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x30 },
		func() error { return c.SendCommand(command.NewRequestDataCommand(0x30)) })
	if err != nil {
		return response.Version{}, err
	}
	if version, ok := ev.Parsed.(response.Version); ok {
		return version, nil
	}
	return response.ParseVersion(ev.Raw)
}

// ReadState reads the bulk state characteristic 0x000F and emits synthetic
// 0x06/0x0A events.
// ReadState reads 0x000F and also emits synthetic 0x06/0x0A events.
func (c *StandardClient) ReadState() ([]byte, error) {
	data, err := c.baseClient.readChar(context.Background(), constant.StateReadUUID.String())
	if err != nil {
		return nil, err
	}
	c.handleRead(constant.StateReadUUID.String(), data)
	return data, nil
}

// ReadSettings reads the ZR settings characteristic 0x000E.
// ReadSettings reads 0x000E and also emits the synthetic 0x06 event.
func (c *StandardClient) ReadSettings() ([]byte, error) {
	data, err := c.baseClient.readChar(context.Background(), constant.SettingsUUID.String())
	if err != nil {
		return nil, err
	}
	c.handleRead(constant.SettingsUUID.String(), data)
	return data, nil
}

// ReadEQ reads characteristic 0x000B and emits an EQ-characteristic event.
// ReadEQ reads 0x000B and also emits an EQ-characteristic event.
func (c *StandardClient) ReadEQ() ([]byte, error) {
	data, err := c.baseClient.readChar(context.Background(), constant.EQUUID.String())
	if err != nil {
		return nil, err
	}
	c.handleRead(constant.EQUUID.String(), data)
	return data, nil
}

// ReadKeyFunction reads characteristic 0x000D into a 0x2B event.
// ReadKeyFunction reads 0x000D and also emits a parsed 0x2B event.
func (c *StandardClient) ReadKeyFunction() ([]byte, error) {
	data, err := c.baseClient.readChar(context.Background(), constant.KeyFuncUUID.String())
	if err != nil {
		return nil, err
	}
	c.handleRead(constant.KeyFuncUUID.String(), data)
	return data, nil
}

// ReadMaxEQCount asks for the custom-EQ slot count (0xFE 0x44) and waits for
// the 0x44 response.

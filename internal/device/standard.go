package device

import (
	"context"
	"errors"
	"time"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/constant"
	"tinygo.org/x/bluetooth"
)

// ErrAlreadyConnected is returned when Connect is called on a live link.
var ErrAlreadyConnected = errors.New("device: already connected")

// StandardClient implements the standard QCY protocol (service 0xA001) and is
// also used for BES devices, whose EQ specifics live in the command codec.
type StandardClient struct {
	Adapter *bluetooth.Adapter
	MAC     bluetooth.MAC

	*baseClient
	eqParser func([]byte) any
}

func NewStandardClient(mac string) (*StandardClient, error) {
	deviceMAC, err := bluetooth.ParseMAC(mac)
	if err != nil {
		return nil, err
	}
	return &StandardClient{
		Adapter:    bluetooth.DefaultAdapter,
		MAC:        deviceMAC,
		baseClient: newBaseClient(deviceMAC.String()),
	}, nil
}

func (c *StandardClient) Connect(ctx context.Context) error {
	c.baseClient.lifecycleMu.Lock()
	defer c.baseClient.lifecycleMu.Unlock()
	if c.baseClient.Connected() {
		return ErrAlreadyConnected
	}
	if c.Adapter != nil {
		_ = c.Adapter.Enable()
	}

	t, err := c.baseClient.dial(ctx, constant.ServiceUUID.String(), constant.WuqiServiceUUID.String())
	if err != nil {
		return err
	}

	standardUUID := constant.ServiceUUID.String()
	if _, err := t.subscribeAll(ctx, standardUUID, c.onNotification); err != nil {
		t.close()
		return err
	}

	// Opportunistic WuQi diagnostics channel: WQ-family firmware can register
	// service 0x7033 with chars 0x2001/0x2002 alongside 0xA001. Subscribe to
	// it so hidden sound-command responses surface as raw notifications.
	if t.hasService(constant.WuqiServiceUUID.String()) {
		_, _ = t.subscribeAll(ctx, constant.WuqiServiceUUID.String(), c.onNotification)
	}

	c.baseClient.activate(t)
	return nil
}

func (c *StandardClient) Disconnect() error {
	c.baseClient.shutdown()
	return nil
}

// SendCommand sends a framed QCY command. Writes are serialized and stale
// queued writes for the same command ID are coalesced, except 0xFE reads.
func (c *StandardClient) SendCommand(cmd *command.Command) error {
	if cmd == nil {
		return errors.New("device: nil command")
	}
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	packet := cmd.PackPacket()
	coalesce := cmd.OperationCode
	if coalesce == 0xFE {
		coalesce = 0
	}
	return c.baseClient.writeFrame(context.Background(), constant.CommandUUID.String(), packet, coalesce)
}

// SendRawCommand builds a command from a raw command ID and parameters.
func (c *StandardClient) SendRawCommand(cmdID byte, params []byte) error {
	return c.SendCommand(command.NewCommand(cmdID, params))
}

func (c *StandardClient) WriteEQ(eqData []byte) error {
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	return c.baseClient.writeEQChar(context.Background(), eqData)
}

func (c *StandardClient) WriteKeyFunction(keyData []byte) error {
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	return c.baseClient.writeKeyFuncChar(context.Background(), keyData)
}

// WriteToCommandChar writes raw bytes to the command characteristic (already
// framed if the caller needs framing).
func (c *StandardClient) WriteToCommandChar(data []byte) error {
	return c.WriteRaw(constant.CommandUUID.String(), data)
}

func (c *StandardClient) WriteToEQChar(data []byte) error {
	return c.WriteRaw(constant.EQUUID.String(), data)
}

func (c *StandardClient) WriteToKeyFuncChar(data []byte) error {
	return c.WriteRaw(constant.KeyFuncUUID.String(), data)
}

func (c *StandardClient) WriteToSettingsChar(data []byte) error {
	return c.WriteRaw(constant.SettingsUUID.String(), data)
}

// SyncTime writes the local clock using the standard 0x3E frame.
func (c *StandardClient) SyncTime(t time.Time) error {
	return c.SendCommand(command.NewSyncTimeCommand(t))
}

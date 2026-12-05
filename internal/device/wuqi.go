package device

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/constant"
	"github.com/hui1601/Quicky/internal/protocol/wuqi"
	"github.com/hui1601/Quicky/internal/response"
	"tinygo.org/x/bluetooth"
)

// WuqiClient implements the WuQi SoundProtocol3936 fallback for devices that
// expose only service 0x7033. The official app's WQ-family settings path uses
// the standard QCY service; this client serves the service layout where
// 0x7033 is all that exists.
type WuqiClient struct {
	Adapter *bluetooth.Adapter
	MAC     bluetooth.MAC
	*baseClient
}

func NewWuqiClient(mac string) (*WuqiClient, error) {
	deviceMAC, err := bluetooth.ParseMAC(mac)
	if err != nil {
		return nil, err
	}
	return &WuqiClient{
		Adapter:    bluetooth.DefaultAdapter,
		MAC:        deviceMAC,
		baseClient: newBaseClient(deviceMAC.String()),
	}, nil
}

func (c *WuqiClient) Connect(ctx context.Context) error {
	c.baseClient.lifecycleMu.Lock()
	defer c.baseClient.lifecycleMu.Unlock()
	if c.baseClient.Connected() {
		return ErrAlreadyConnected
	}
	if c.Adapter != nil {
		_ = c.Adapter.Enable()
	}
	t, err := c.baseClient.dial(ctx, constant.WuqiServiceUUID.String())
	if err != nil {
		return err
	}
	if _, ok := t.char(constant.WuqiCommandUUID.String()); !ok {
		t.close()
		return errors.New("device: WuQi command characteristic (0x2001) not found")
	}
	if _, err := t.subscribeAll(ctx, constant.WuqiServiceUUID.String(), c.onNotification); err != nil {
		t.close()
		return err
	}
	c.baseClient.activate(t)
	return nil
}

func (c *WuqiClient) Disconnect() error {
	c.baseClient.shutdown()
	return nil
}

func (c *WuqiClient) SendCommand(cmd *command.Command) error {
	if cmd == nil {
		return errors.New("device: nil command")
	}
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	var wuqiID int
	var ok bool
	if cmd.OperationCode == 0xFE {
		if len(cmd.Parameters) == 0 {
			return errors.New("device: 0xFE read without a command ID")
		}
		wuqiID, ok = wuqi.CommandForRead(cmd.Parameters[0])
	} else {
		wuqiID, ok = wuqi.CommandForSet(cmd.OperationCode)
	}
	if !ok {
		return fmt.Errorf("device: QCY opcode 0x%02X is not supported on WuQi", cmd.OperationCode)
	}
	return c.sendCommandID(wuqiID, cmd)
}

func (c *WuqiClient) sendCommandID(wuqiID int, cmd *command.Command) error {
	entry, ok := wuqi.CommandByID(wuqiID)
	if !ok {
		return fmt.Errorf("device: WuQi command 0x%02X has no BLE prefix", wuqiID)
	}
	payload := cmd.Parameters
	if cmd.OperationCode == 0xFE {
		payload = nil
	} else {
		payload = wuqi.AdaptSetParams(cmd.OperationCode, cmd.Parameters)
	}
	return c.sendFrame(entry.Prefix, payload)
}

func (c *WuqiClient) sendFrame(key [2]byte, payload []byte) error {
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	return c.baseClient.writeFrame(context.Background(), constant.WuqiCommandUUID.String(),
		wuqi.BuildPacket(key, payload), 0)
}

// SendSoundCommand sends any firmware command ID, including the hidden
// prefixes absent from the retail control panel.
func (c *WuqiClient) SendSoundCommand(wuqiID int, payload []byte) error {
	entry, ok := wuqi.CommandByID(wuqiID)
	if !ok {
		return fmt.Errorf("device: unknown WuQi command 0x%02X", wuqiID)
	}
	return c.sendFrame(entry.Prefix, payload)
}

// WriteEQ writes CHANGE_EQ: eqIndex plus the same 8-byte curve mirrored into
// both channels.
func (c *WuqiClient) WriteEQ(eqData []byte) error {
	if len(eqData) == 0 {
		return errors.New("device: EQ write needs at least the preset byte")
	}
	entry, ok := wuqi.CommandByID(0x0A)
	if !ok {
		return errors.New("device: WuQi CHANGE_EQ command missing")
	}
	return c.sendFrame(entry.Prefix, wuqi.EQPayload(eqData[0], eqData[1:]))
}

// WriteKeyFunction is deliberately unsupported: the WuQi set-key-function
// payload is a 3-byte (side, function, responsive) layout the QCY pair list
// cannot express, and the official client does not map it either.
func (c *WuqiClient) WriteKeyFunction([]byte) error {
	return errors.New("device: key-function writes are not supported on WuQi")
}

func (c *WuqiClient) ReadBattery() (response.Battery, error) {
	return readBatteryVia(c.baseClient, func() error {
		return c.SendCommand(command.NewRequestDataCommand(0x2F))
	})
}

func (c *WuqiClient) ReadVersion() (response.Version, error) {
	return readVersionVia(c.baseClient, func() error {
		return c.SendCommand(command.NewRequestDataCommand(0x30))
	})
}

// SyncTime has no WuQi mapping in the reference client.
func (c *WuqiClient) SyncTime(time.Time) error {
	return errors.New("device: time sync is not supported on WuQi")
}

func (c *WuqiClient) onNotification(_ string, value []byte) {
	resp, err := wuqi.ParseResponse(value)
	if err != nil {
		if errors.Is(err, wuqi.ErrFailed) {
			return // the original gates all callbacks on status == 1
		}
		c.emit(response.Event{
			Type:           response.EventRawNotification,
			Raw:            value,
			Characteristic: canonicalUUID(constant.WuqiNotifyUUID.String()),
		})
		return
	}
	qcyCmd, ok := wuqi.QcyOpcodeForResponse(resp.CommandID)
	if !ok {
		c.emit(response.Event{
			Type:           response.EventRawNotification,
			Raw:            value,
			Characteristic: canonicalUUID(constant.WuqiNotifyUUID.String()),
		})
		return
	}
	adapted := wuqi.AdaptResponseParams(qcyCmd, resp.Payload)
	if adapted == nil {
		return // the original drops responses it cannot represent
	}
	c.emit(response.Dispatch(qcyCmd, adapted))
}

// HasWuqiChannel is always true for a WuQi-only connection.
func (c *WuqiClient) HasWuqiChannel() bool { return c.baseClient.Connected() }

// SendWuqiSoundFrame sends a raw SoundProtocol3936 frame.
func (c *WuqiClient) SendWuqiSoundFrame(key [2]byte, payload []byte) error {
	return c.sendFrame(key, payload)
}

// SendWuqiSoundCommand sends any firmware command ID.
func (c *WuqiClient) SendWuqiSoundCommand(cmdID int, payload []byte) error {
	return c.SendSoundCommand(cmdID, payload)
}

func (c *WuqiClient) emit(ev response.Event) { c.baseClient.emit(ev) }

package device

import (
	"context"
	"errors"
	"fmt"

	"github.com/hui1601/Quicky/internal/constant"
	"github.com/hui1601/Quicky/internal/protocol/wuqi"
)

func (c *StandardClient) HasWuqiChannel() bool {
	t, _, ok := c.baseClient.snapshot()
	if !ok || t == nil {
		return false
	}
	_, hasCmd := t.char(constant.WuqiCommandUUID.String())
	_, hasNotify := t.char(constant.WuqiNotifyUUID.String())
	return hasCmd && hasNotify
}

func (c *StandardClient) SendWuqiSoundFrame(key [2]byte, payload []byte) error {
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	if !c.HasWuqiChannel() {
		return errors.New("device: WuQi diagnostics channel not present")
	}
	return c.baseClient.writeFrame(context.Background(), constant.WuqiCommandUUID.String(),
		wuqi.BuildPacket(key, payload), 0)
}

// SendWuqiSoundCommand sends a WuQi firmware command by command ID.
func (c *StandardClient) SendWuqiSoundCommand(cmdID int, payload []byte) error {
	cmd, ok := wuqi.CommandByID(cmdID)
	if !ok {
		return fmt.Errorf("device: unknown WuQi command 0x%02X", cmdID)
	}
	return c.SendWuqiSoundFrame(cmd.Prefix, payload)
}

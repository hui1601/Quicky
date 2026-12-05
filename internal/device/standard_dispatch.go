package device

import (
	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/constant"
	"github.com/hui1601/Quicky/internal/response"
)

func (c *StandardClient) onNotification(uuid string, value []byte) {
	switch canonicalUUID(uuid) {
	case canonicalUUID(constant.NotifyUUID.String()):
		c.emitPacket(value)
	case canonicalUUID(constant.BatteryUUID.String()):
		c.emit(response.Dispatch(0x2F, value))
	default:
		c.emit(response.Event{
			Type:           response.EventRawNotification,
			Raw:            value,
			Characteristic: canonicalUUID(uuid),
		})
	}
}

func (c *StandardClient) emitPacket(value []byte) {
	commands, err := command.ParsePacket(value)
	if err != nil {
		c.emit(response.Event{
			Type:  response.EventUnknown,
			Raw:   value,
			Error: err,
		})
		return
	}
	for _, cmd := range commands {
		c.emit(response.Dispatch(cmd.OperationCode, cmd.Parameters))
	}
}

// handleRead routes characteristic reads exactly like QcyGattClient.handleRead.
func (c *StandardClient) handleRead(uuid string, value []byte) {
	switch canonicalUUID(uuid) {
	case canonicalUUID(constant.BatteryUUID.String()):
		c.emit(response.Dispatch(0x2F, value))
	case canonicalUUID(constant.VersionUUID.String()):
		c.emit(response.Dispatch(0x30, value))
	case canonicalUUID(constant.NotifyUUID.String()):
		c.emitPacket(value)
	case canonicalUUID(constant.SettingsUUID.String()):
		// ZR settings snapshot: byte[1] & 0x7F == 1 means wearing detection
		// is enabled. Surface it as a synthetic cmd-0x06 response.
		if len(value) > 2 {
			enabled := byte(0x02)
			if value[1]&0x7F == 0x01 {
				enabled = 0x01
			}
			c.emit(response.Dispatch(0x06, []byte{enabled}))
		}
	case canonicalUUID(constant.StateReadUUID.String()):
		// Bulk state snapshot: [inEarDetection, monitoringValue].
		if len(value) > 0 {
			c.emit(response.Dispatch(0x06, []byte{value[0]}))
		}
		if len(value) >= 2 {
			c.emit(response.Dispatch(0x0A, []byte{value[1]}))
		}
	case canonicalUUID(constant.EQUUID.String()):
		ev := response.Event{
			Type:           response.EventEQCharacteristic,
			Raw:            value,
			Characteristic: canonicalUUID(uuid),
		}
		ev.Parsed, ev.Error = c.parseEQCharacteristic(value)
		c.emit(ev)
	case canonicalUUID(constant.KeyFuncUUID.String()):
		ev := response.Dispatch(0x2B, value)
		ev.Characteristic = canonicalUUID(uuid)
		c.emit(ev)
	default:
		c.emit(response.Event{
			Type:           response.EventRawNotification,
			Raw:            value,
			Characteristic: canonicalUUID(uuid),
		})
	}
}

// parseEQCharacteristic applies the vendor parser first, then the BES
// GET_EQ_SETTING frame, then the simple [preset, gains...] layout, matching
// the app's raw EQ handler.
func (c *StandardClient) parseEQCharacteristic(value []byte) (any, error) {
	if c.eqParser != nil {
		return c.eqParser(value), nil
	}
	if bes, err := command.ParseBESEQSetting(value); err == nil {
		return bes, nil
	}
	return response.ParseEQCharacteristic(value)
}

package command

// NewSettingValueCommand drives product-declared single-value settings
// (dual-device 0x24, wind-noise 0x2A, adaptive-volume 0x40, ...), matching
// QCYConnectManager.setSingleValue: [cmdId, 1, 1|2].
func NewSettingValueCommand(cmdID byte, enabled bool) *Command {
	value := byte(0x02)
	if enabled {
		value = 0x01
	}
	return NewCommand(cmdID, []byte{value})
}

package command

type NoiseCancelMode byte

const (
	NoiseCancelOff          NoiseCancelMode = 0x00
	NoiseCancelANC          NoiseCancelMode = 0x01
	NoiseCancelOutdoor      NoiseCancelMode = 0x02
	NoiseCancelTransparency NoiseCancelMode = 0x03
)

// NewNoiseCancelModeCommand creates a simple noise-cancel mode command.
// The QCY app sends the raw mode byte directly via opcode 0x0C for
// simple switching (Off / ANC / Outdoor / Transparency).
// Custom/advanced ANC scenes should use NewANCSettingCommand (0x17).
func NewNoiseCancelModeCommand(mode NoiseCancelMode) *Command {
	return NewCommand(0x0c, []byte{byte(mode)})
}

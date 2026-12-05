package response

import "strings"

// EventType represents the type of notification received from the device.
// For parsed command blocks it is the command ID itself; synthetic values
// below 0xF0 report connection and raw-characteristic activity.
type EventType byte

const (
	EventUnknown          EventType = 0x00
	EventResetDefault     EventType = 0x01
	EventClearPairing     EventType = 0x02
	EventFactoryReset     EventType = 0x03
	EventMusicControl     EventType = 0x04
	EventLightFlash       EventType = 0x05
	EventInEarTest        EventType = 0x06
	EventNoiseValue       EventType = 0x07
	EventVolume           EventType = 0x08
	EventLowLatency       EventType = 0x09
	EventMonitoring       EventType = 0x0A
	EventNoiseCancelMode  EventType = 0x0C
	EventTestMode         EventType = 0x0D
	EventSleepMode        EventType = 0x10
	EventEarTipFit        EventType = 0x11
	EventLEDMode          EventType = 0x12
	EventPowerManager     EventType = 0x14
	EventSoundBalance     EventType = 0x16
	EventANCSetting       EventType = 0x17
	EventRename           EventType = 0x18
	EventAudioLang        EventType = 0x19
	EventHearingProtect   EventType = 0x26 // synthetic opcode for WuQi hearing protection
	EventToneVolume       EventType = 0x1D
	EventTakePhoto        EventType = 0x1E
	EventStandby          EventType = 0x1F
	EventEQV1             EventType = 0x20
	EventEQV2             EventType = 0x22
	EventLDAC             EventType = 0x23
	EventAdaptiveEQ       EventType = 0x27
	EventANCResult        EventType = 0x28
	EventANCWear          EventType = 0x29
	EventKeyFunction      EventType = 0x2B
	EventWearingDetection EventType = 0x2C
	EventSpatialAudio     EventType = 0x2D
	EventMusicMode        EventType = 0x2E
	EventBattery          EventType = 0x2F
	EventVersion          EventType = 0x30
	EventEnvAdaptation    EventType = 0x32
	EventTWSEnable        EventType = 0x34
	EventLEDSwitch        EventType = 0x35
	EventLEDEffect        EventType = 0x36
	EventPlayMode         EventType = 0x37
	EventFocusMode        EventType = 0x39
	EventMusicStatus      EventType = 0x3A
	EventMusicInfo        EventType = 0x3B
	EventTonePlay         EventType = 0x3D
	EventSyncTime         EventType = 0x3E
	EventAlarm            EventType = 0x3F
	EventAI               EventType = 0x43
	EventMaxEQCount       EventType = 0x44
	EventCustomEQTest     EventType = 0x45
	EventEQLeft           EventType = 0x46
	EventEQRight          EventType = 0x47
	EventInEarSensitivity EventType = 0x48
	EventGameConfig       EventType = 0x4A
	EventJLEQ             EventType = 0xA1 // JL native EQ read (synthetic)
	EventJLAncGain        EventType = 0xA2 // JL ADV noise-mode register (synthetic)

	// Synthetic transport events, outside the 8-bit command space used by
	// QCY/JL payloads.
	EventEQCharacteristic EventType = 0xF9
	EventRawNotification  EventType = 0xFA
	EventUnsupported      EventType = 0xFB
	EventConnected        EventType = 0xFC
	EventDisconnected     EventType = 0xFD
)

// Event represents a parsed notification from the device.
type Event struct {
	Type           EventType
	CmdID          byte
	Raw            []byte // raw parameter bytes (copy)
	Parsed         any    // typed parsed value or nil
	Error          error  // parsing error, if any
	Characteristic string // source characteristic UUID for raw reads/notifications
}

// Dispatch parses a command ID and its parameters into a typed Event.
// Unknown command IDs are never discarded: they are surfaced with their
// command ID and raw parameter bytes.
func Dispatch(cmdID byte, params []byte) Event {
	raw := make([]byte, len(params))
	copy(raw, params)

	ev := Event{
		Type:  EventType(cmdID),
		CmdID: cmdID,
		Raw:   raw,
	}

	switch cmdID {
	case 0x2F:
		v, err := ParseBattery(params)
		ev.Parsed, ev.Error = v, err
	case 0x30:
		v, err := ParseVersion(params)
		ev.Parsed, ev.Error = v, err
	case 0x17:
		v, err := ParseANCSetting(params)
		ev.Parsed, ev.Error = v, err
	case 0x14:
		v, err := ParsePowerManager(params)
		ev.Parsed, ev.Error = v, err
	case 0x08:
		v, err := ParseVolume(params)
		ev.Parsed, ev.Error = v, err
	case 0x1D:
		v, err := ParseToneVolume(params)
		ev.Parsed, ev.Error = v, err
	case 0x2C:
		v, err := ParseWearingDetection(params)
		ev.Parsed, ev.Error = v, err
	case 0x11:
		v, err := ParseEarTipFit(params)
		ev.Parsed, ev.Error = v, err
	case 0x29:
		v, err := ParseANCWear(params)
		ev.Parsed, ev.Error = v, err
	case 0x20:
		// Parsed stays the legacy fixed-point EQParams because existing
		// frontends consume that contract; ParseParametricEQ exposes the
		// float/band-type form.
		v, err := ParseEQV1(params)
		ev.Parsed, ev.Error = v, err
	case 0x22, 0x46, 0x47:
		v, err := ParseEQV2(params)
		ev.Parsed, ev.Error = v, err
	case 0x2B:
		v, err := ParseKeyFunction(params)
		ev.Parsed, ev.Error = v, err
	case 0x36:
		v, err := ParseLEDEffect(params)
		ev.Parsed, ev.Error = v, err
	case 0x3F:
		v, err := ParseAlarmList(params)
		ev.Parsed, ev.Error = v, err
	case 0x3A:
		v, err := ParseMusicStatus(params)
		ev.Parsed, ev.Error = v, err
	case 0x3B:
		startID, files, err := ParseMusicInfo(params)
		ev.Parsed = MusicInfoResult{StartToneID: startID, Files: files}
		ev.Error = err

	case 0x18: // rename, NUL-terminated UTF-8
		ev.Parsed = strings.TrimRight(string(params), "\x00")
	case 0x19: // audio language
		ev.Parsed = strings.TrimRight(string(params), "\x00")

	default:
		// The app's default DataBean keeps a single byte as a value and any
		// longer payload as raw hex; preserve both possibilities.
		if len(params) == 1 {
			ev.Parsed = params[0]
		}
	}

	return ev
}

// MusicInfoResult wraps the multi-return ParseMusicInfo result into a single struct.
type MusicInfoResult struct {
	StartToneID byte
	Files       []MusicFile
}

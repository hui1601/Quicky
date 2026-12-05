package tui

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

// batteryText renders one battery level without inventing a value.
func batteryText(cell batteryCell) string {
	if !cell.Known {
		return unknownValue
	}
	text := fmt.Sprintf("%d%%", cell.Level)
	if cell.Charging {
		text += " chg"
	}
	return text
}

// batteryBar renders a 10-cell bar; the caller supplies the width in cells.
func batteryBar(cell batteryCell, width int) string {
	if width <= 0 {
		return ""
	}
	if !cell.Known {
		return strings.Repeat("░", width)
	}
	level := clampInt(cell.Level, 0, 100)
	filled := level * width / 100
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func batterySummary(battery batteryView) string {
	return fmt.Sprintf("L %s  R %s  C %s",
		batteryText(battery.Left),
		batteryText(battery.Right),
		batteryText(battery.Case))
}

func versionText(version versionView) string {
	if !version.Known {
		return unknownValue
	}
	if version.Right == "" {
		return version.Left
	}
	if version.Left == "" {
		return version.Right
	}
	return version.Left + " / " + version.Right
}

func hexSpaced(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	encoded := strings.ToUpper(hex.EncodeToString(raw))
	var builder strings.Builder
	builder.Grow(len(encoded) + len(raw) - 1)
	for i := 0; i < len(encoded); i += 2 {
		if i > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(encoded[i : i+2])
	}
	return builder.String()
}

// eventKindLabel names the synthetic and command event types.
func eventKindLabel(eventType quicky.EventType) string {
	if label, ok := eventLabels[eventType]; ok {
		return label
	}
	return fmt.Sprintf("0x%02X", byte(eventType))
}

var eventLabels = map[quicky.EventType]string{
	quicky.EventConnected:        "connected",
	quicky.EventDisconnected:     "disconnected",
	quicky.EventBattery:          "battery",
	quicky.EventVersion:          "version",
	quicky.EventNoiseCancelMode:  "noise",
	quicky.EventANCSetting:       "anc-setting",
	quicky.EventVolume:           "volume",
	quicky.EventLowLatency:       "low-latency",
	quicky.EventLDAC:             "ldac",
	quicky.EventSpatialAudio:     "spatial",
	quicky.EventAdaptiveEQ:       "adaptive-eq",
	quicky.EventFocusMode:        "focus",
	quicky.EventSleepMode:        "sleep",
	quicky.EventInEarTest:        "in-ear",
	quicky.EventLEDSwitch:        "led",
	quicky.EventWearingDetection: "wearing",
	quicky.EventRename:           "rename",
	quicky.EventEQV1:             "eq-v1",
	quicky.EventEQV2:             "eq-v2",
	quicky.EventEQLeft:           "eq-left",
	quicky.EventEQRight:          "eq-right",
	quicky.EventResetDefault:     "reset",
	quicky.EventRawNotification:  "notification",
	quicky.EventUnsupported:      "unsupported",
}

// summarizeParsed produces a compact human summary of a decoded payload.
func summarizeParsed(parsed any) string {
	switch value := parsed.(type) {
	case nil:
		return ""
	case quicky.Battery:
		return "battery " + batterySummary(batteryFromDevice(value))
	case quicky.Version:
		return "firmware " + versionText(versionFromDevice(value))
	case quicky.ANCSetting:
		return fmt.Sprintf("anc mode=%d scene=%d level=%d", value.Mode, value.SubScene, value.NoiseValue)
	case quicky.Volume:
		return fmt.Sprintf("volume L=%d R=%d max=%d", value.Left, value.Right, value.Max)
	case quicky.WearingDetection:
		return fmt.Sprintf("wearing enabled=%t music=%d anc=%d", value.Enabled, value.MusicIndex, value.ANCIndex)
	case quicky.LEDEffect:
		return fmt.Sprintf("led effect=%d speed=%d brightness=%d colors=%d",
			value.EffectIndex, value.Speed, value.Brightness, len(value.Colors))
	case quicky.EQParams:
		return fmt.Sprintf("eq type=%d master=%+.2f dB bands=%d",
			value.EQType, float64(value.MasterGain)/100, len(value.Bands))
	case quicky.ParametricEQ:
		return fmt.Sprintf("parametric eq index=%d master=%+.2f dB bands=%d",
			value.EQIndex, value.MasterGainDB, len(value.Bands))
	case quicky.JLEQ:
		return fmt.Sprintf("jl eq mode=%d bands=%d", value.Mode, len(value.Gains))
	case quicky.EQCharacteristic:
		if value.CurrentMode != nil {
			return fmt.Sprintf("eq characteristic preset=%d gains=%d", *value.CurrentMode, len(value.Gains))
		}
		return fmt.Sprintf("eq characteristic gains=%d", len(value.Gains))
	default:
		return fmt.Sprintf("%v", value)
	}
}

// newLogEntry converts a library event into one bounded log record.
func newLogEntry(at time.Time, event quicky.Event) logEntry {
	entry := logEntry{
		At:      at,
		Source:  "dev",
		Kind:    eventKindLabel(event.Type),
		CmdID:   event.CmdID,
		HasCmd:  event.CmdID != 0,
		Summary: summarizeParsed(event.Parsed),
		Raw:     hexSpaced(event.Raw),
	}
	if event.Error != nil {
		entry.Err = event.Error.Error()
	}
	return entry
}

func (e logEntry) line() string {
	parts := []string{e.At.Format("15:04:05"), e.Source}
	if e.HasCmd {
		parts = append(parts, fmt.Sprintf("0x%02X", e.CmdID))
	} else {
		parts = append(parts, "  --")
	}
	parts = append(parts, e.Kind)
	if e.Summary != "" {
		parts = append(parts, e.Summary)
	}
	line := strings.Join(parts, "  ")
	if e.Err != "" {
		line += "  ! " + e.Err
	}
	return line
}

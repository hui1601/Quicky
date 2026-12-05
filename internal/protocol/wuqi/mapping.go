package wuqi

// QCY ↔ WuQi command maps and parameter adaptation in both directions,
// matching WuqiGattClient.

// qcyToWuqi maps QCY set opcodes to WuQi command IDs.
var qcyToWuqi = map[byte]int{
	0x01: 0x00, // Reset default → device info ack
	0x0C: 0x11, // Noise cancel mode set
	0x17: 0x11, // ANC setting
	0x09: 0x08, // Game mode set
	0x10: 0x07, // Sleep mode → auto power off
	0x23: 0x16, // LDAC set
	0x2D: 0x21, // Spatial audio set (hidden A1 F8)
	0x26: 0x22, // Hearing protection set (hidden A1 F9)
	0x2F: 0x03, // Battery query
	0x30: 0x04, // Version
}

// qcyReadToWuqi maps QCY 0xFE read requests to WuQi read keys.
var qcyReadToWuqi = map[byte]int{
	0x01: 0x00,
	0x0C: 0x10,
	0x09: 0x17,
	0x23: 0x15,
	0x2D: 0x1F,
	0x26: 0x20,
	0x2F: 0x03,
	0x30: 0x04,
}

// wuqiToQcy maps a WuQi command ID back to the QCY opcode its response should
// surface under. Sets and their reads share the same opcode.
var wuqiToQcy = map[int]byte{
	0x00: 0x01,
	0x03: 0x2F,
	0x04: 0x30,
	0x07: 0x10,
	0x08: 0x09,
	0x10: 0x0C,
	0x11: 0x0C,
	0x15: 0x23,
	0x16: 0x23,
	0x17: 0x09,
	0x1F: 0x2D,
	0x21: 0x2D,
	0x20: QCYHearingProtection,
	0x22: QCYHearingProtection,
}

// CommandForSet returns the WuQi command ID for a QCY set opcode.
func CommandForSet(qcyCmd byte) (int, bool) {
	id, ok := qcyToWuqi[qcyCmd]
	return id, ok
}

// CommandForRead returns the WuQi command ID for a QCY 0xFE read request.
func CommandForRead(qcyCmd byte) (int, bool) {
	id, ok := qcyReadToWuqi[qcyCmd]
	return id, ok
}

// QcyOpcodeForResponse returns the QCY opcode for a WuQi response command ID.
func QcyOpcodeForResponse(wuqiCmd int) (byte, bool) {
	op, ok := wuqiToQcy[wuqiCmd]
	return op, ok
}

// AdaptSetParams converts QCY set parameters to the WuQi payload layout.
func AdaptSetParams(qcyCmd byte, params []byte) []byte {
	switch qcyCmd {
	case 0x0C: // NoiseCancelMode: 1 byte → 6-byte ANC block
		data := make([]byte, 6)
		var mode byte
		if len(params) > 0 {
			mode = params[0]
		}
		switch mode {
		case 0x00: // off: all zero
		case 0x01:
			data[0] = 0x01 // ANC
		case 0x02:
			data[0] = 0x01 // outdoor/wind
			data[4] = 0x01
		case 0x03:
			data[0] = 0x02 // transparency
			data[2] = 0x01
		}
		return data
	case 0x17: // ANCSetting: 3 bytes → 6-byte block
		data := make([]byte, 6)
		copy(data, params[:min(3, len(params))])
		return data
	case 0x09: // Game mode: on=1 / off=0
		if len(params) > 0 && params[0] == 0x01 {
			return []byte{0x01}
		}
		return []byte{0x00}
	case 0x10: // Sleep → auto power off: inverted on/off plus time byte
		if len(params) > 0 && params[0] == 0x01 {
			return []byte{0x00, 0x00}
		}
		return []byte{0x01, 0x00}
	case 0x23, 0x2D, 0x26: // LDAC / spatial / hearing protection
		if len(params) > 0 && params[0] == 0x01 {
			return []byte{0x01}
		}
		return []byte{0x00}
	default:
		return params
	}
}

// AdaptResponseParams converts a WuQi response payload back into the QCY
// parameter shape. A nil return means the payload cannot be represented.
func AdaptResponseParams(qcyCmd byte, params []byte) []byte {
	switch qcyCmd {
	case 0x0C: // ANC state (6 bytes) → QCY mode
		var mode byte
		switch {
		case len(params) >= 6 && params[2] == 0x01:
			mode = 0x03 // transparency
		case len(params) >= 6 && params[4] == 0x01:
			mode = 0x02 // outdoor
		case len(params) >= 1 && params[0] == 0x01:
			mode = 0x01 // ANC
		default:
			mode = 0x00
		}
		return []byte{mode}
	case 0x17: // ANCSetting echo
		if len(params) >= 3 {
			return append([]byte(nil), params[:3]...)
		}
		return append([]byte(nil), params...)
	case 0x09: // Game mode → QCY bool
		return []byte{toggleByte(len(params) > 0 && params[0] == 0x01)}
	case 0x10: // Auto power off → sleep mode
		return []byte{toggleByte(len(params) > 0 && params[0] == 0x00)}
	case 0x23, 0x2D, 0x26:
		return []byte{toggleByte(len(params) > 0 && params[0] == 0x01)}
	case 0x2F: // Battery query answers 2 bytes; pad to the 3-byte QCY shape
		switch {
		case len(params) >= 3:
			return append([]byte(nil), params...)
		case len(params) == 2:
			return []byte{params[0], params[1], 0x00}
		default:
			return nil
		}
	default:
		return append([]byte(nil), params...)
	}
}

func toggleByte(on bool) byte {
	if on {
		return 0x01
	}
	return 0x02
}

// EQPayload builds the CHANGE_EQ payload: eqIndex followed by the same
// 8-byte channel curve mirrored into both left and right.
func EQPayload(eqIndex byte, data []byte) []byte {
	channel := make([]byte, 8)
	copy(channel, data[:min(8, len(data))])
	payload := make([]byte, 1+16)
	payload[0] = eqIndex
	copy(payload[1:9], channel)
	copy(payload[9:17], channel)
	return payload
}

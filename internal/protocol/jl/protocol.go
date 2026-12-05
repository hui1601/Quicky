// Package jl implements the JieLi RCSP dialect used by QCY JL/JL-NEW
// earbuds (service 0xA002, write 0x0001, notify 0x0002).
//
// Frame layout verified against the official app's bundled jl_bt_rcsp library:
//
//	[0-2]  magic FE DC BA
//	[3]    flags: bit7 = type (1 = command), bit6 = hasResponse
//	[4]    opcode (custom-command tunnel = 0xFF)
//	[5-6]  paramLen big-endian, includes the opCodeSn byte
//	[7..]  paramData: [opCodeSn, payload...] for commands,
//	       [status, opCodeSn, payload...] for responses
//	[last] trailer 0xEF
package jl

import (
	"encoding/binary"
	"errors"
)

const (
	magic0  = 0xFE
	magic1  = 0xDC
	magic2  = 0xBA
	trailer = 0xEF

	// FlagsCommand is type=command with hasResponse set.
	FlagsCommand byte = 0xC0

	// OpcodeCustomCmd is the RCSP custom-command tunnel.
	OpcodeCustomCmd byte = 0xFF
)

// BuildPacket builds an RCSP command frame with the given opcode, sequence
// number and payload. The paramLen counts the sequence byte plus the payload.
func BuildPacket(opcode byte, sn byte, payload []byte) []byte {
	paramLen := 1 + len(payload)
	packet := make([]byte, paramLen+8)
	packet[0] = magic0
	packet[1] = magic1
	packet[2] = magic2
	packet[3] = FlagsCommand
	packet[4] = opcode
	binary.BigEndian.PutUint16(packet[5:], uint16(paramLen))
	packet[7] = sn
	copy(packet[8:], payload)
	packet[len(packet)-1] = trailer
	return packet
}

// Frame is a complete RCSP frame with its header fields decoded.
type Frame struct {
	Flags  byte
	Opcode byte
	Param  []byte
	Raw    []byte
}

// IsResponse reports whether the frame is a response (type bit clear).
func (f Frame) IsResponse() bool { return f.Flags&0x80 == 0 }

// Status and Seq decode the response header fields. Responses carry
// [status, opCodeSn, payload...]; device-originated commands carry
// [opCodeSn, payload...].
func (f Frame) Status() (byte, bool) {
	if !f.IsResponse() || len(f.Param) < 1 {
		return 0, false
	}
	return f.Param[0], true
}

func (f Frame) Seq() (byte, bool) {
	if len(f.Param) < 1 {
		return 0, false
	}
	if f.IsResponse() {
		if len(f.Param) < 2 {
			return 0, false
		}
		return f.Param[1], true
	}
	return f.Param[0], true
}

// Payload returns the bytes after the status/sequence header.
func (f Frame) Payload() []byte {
	start := 1
	if f.IsResponse() {
		start = 2
	}
	if len(f.Param) <= start {
		return nil
	}
	return f.Param[start:]
}

// ErrIncomplete indicates the buffer does not yet hold a complete frame.
var ErrIncomplete = errors.New("jl: incomplete frame")

// ExtractFrame pulls one complete RCSP frame out of buf. It resyncs on the
// FE DC BA magic (dropping garbage) and rejects a bad trailer by dropping one
// byte and asking the caller to retry. consumed reports how many leading
// bytes were consumed, which lets callers keep a reassembly buffer.
func ExtractFrame(buf []byte) (frame Frame, consumed int, err error) {
	// Resync on magic.
	start := 0
	for {
		if len(buf)-start < 3 {
			return Frame{}, start, ErrIncomplete
		}
		if buf[start] == magic0 && buf[start+1] == magic1 && buf[start+2] == magic2 {
			break
		}
		start++
	}
	if len(buf)-start < 8 {
		return Frame{}, start, ErrIncomplete
	}
	paramLen := int(binary.BigEndian.Uint16(buf[start+5:]))
	total := paramLen + 8
	if len(buf)-start < total {
		return Frame{}, start, ErrIncomplete
	}
	if buf[start+total-1] != trailer {
		// Bad trailer: drop the magic byte and rescan.
		return Frame{}, start + 1, ErrIncomplete
	}
	raw := append([]byte(nil), buf[start:start+total]...)
	return Frame{
		Flags:  raw[3],
		Opcode: raw[4],
		Param:  append([]byte(nil), raw[7:total-1]...),
		Raw:    raw,
	}, start + total, nil
}

// ErrBadQCYBlock reports a custom-command tunnel payload that is not a strict
// [cmdID, paramLen, params...] block.
var ErrBadQCYBlock = errors.New("jl: malformed custom-command block")

// ParseCustomCommand decodes a custom-command tunnel payload
// [cmdID, paramLen, params...] and enforces the strict length the official app
// uses (it drops mismatched frames rather than truncating).
func ParseCustomCommand(payload []byte) (cmdID byte, params []byte, err error) {
	if len(payload) < 2 {
		return 0, nil, ErrBadQCYBlock
	}
	if int(payload[1]) != len(payload)-2 {
		return 0, nil, ErrBadQCYBlock
	}
	return payload[0], append([]byte(nil), payload[2:]...), nil
}

// QCYBlock builds the custom-command payload [cmdID, len, params...].
func QCYBlock(cmdID byte, params []byte) []byte {
	out := make([]byte, 2+len(params))
	out[0] = cmdID
	out[1] = byte(len(params))
	copy(out[2:], params)
	return out
}

// GetAdvMask encodes a getAdvInfo attribute mask as big-endian u32.
func GetAdvMask(mask uint32) []byte {
	out := make([]byte, 4)
	binary.BigEndian.PutUint32(out, mask)
	return out
}

// ModifyAdvLTV builds [dataLen+1, op, data...] (packLTVPacket).
func ModifyAdvLTV(op byte, data []byte) []byte {
	out := make([]byte, 2+len(data))
	out[0] = byte(len(data) + 1)
	out[1] = op
	copy(out[2:], data)
	return out
}

// MASK values for getAdvInfo.
const (
	MaskBattery uint32 = 0xD21
	MaskAll     uint32 = 0xFFFFFFFF
)

// InvertedBool encodes the old-JL game/sleep polarity (on = 2, off = 1).
func InvertedBool(on bool) byte {
	if on {
		return 0x02
	}
	return 0x01
}

// FuncToJL maps QCY function 0 ("none") to JL 0x7F; other values pass.
func FuncToJL(fn byte) byte {
	if fn == 0 {
		return 0x7F
	}
	return fn
}

// FuncFromJL maps JL 0x7F ("no change") back to QCY 0.
func FuncFromJL(fn byte) byte {
	if fn == 0x7F {
		return 0
	}
	return fn
}

// KeyIDToSideClicks maps a QCY key ID (1..6) to old-JL [side, clicks].
// Quad/long/call-mode IDs have no old-JL encoding.
func KeyIDToSideClicks(keyID byte) (side, clicks int, ok bool) {
	switch keyID {
	case 1:
		return 1, 1, true
	case 2:
		return 2, 1, true
	case 3:
		return 1, 2, true
	case 4:
		return 2, 2, true
	case 5:
		return 1, 3, true
	case 6:
		return 2, 3, true
	default:
		return 0, 0, false
	}
}

// SideClicksToKeyID is the inverse of KeyIDToSideClicks.
func SideClicksToKeyID(side, clicks int) (byte, bool) {
	switch [2]int{side, clicks} {
	case [2]int{1, 1}:
		return 0x01, true
	case [2]int{2, 1}:
		return 0x02, true
	case [2]int{1, 2}:
		return 0x03, true
	case [2]int{2, 2}:
		return 0x04, true
	case [2]int{1, 3}:
		return 0x05, true
	case [2]int{2, 3}:
		return 0x06, true
	default:
		return 0, false
	}
}

// NoiseModeData builds the ADV op 0xB payload
// [mode, 6, minGain BE16, maxGain BE16, currentGain BE16].
func NoiseModeData(mode, minGain, maxGain, currentGain int) []byte {
	out := make([]byte, 8)
	out[0] = byte(mode)
	out[1] = 0x06
	binary.BigEndian.PutUint16(out[2:], uint16(minGain))
	binary.BigEndian.PutUint16(out[4:], uint16(maxGain))
	binary.BigEndian.PutUint16(out[6:], uint16(currentGain))
	return out
}

// BuildEQParamData builds SetSysInfo's paramData for EQ:
// [function 0xFF, len, attr 0x04, mode, gains x10]. Gain slots are always 10;
// preset modes (mode != 0xFF) fill them with 0x7F ("no change").
func BuildEQParamData(eqMode byte, eqData []byte) []byte {
	gains := make([]byte, 10)
	if eqMode == 0xFF {
		copy(gains, eqData[:min(10, len(eqData))])
	} else {
		for i := range gains {
			gains[i] = 0x7F
		}
	}
	attrData := make([]byte, 11)
	attrData[0] = eqMode
	copy(attrData[1:], gains)
	paramData := make([]byte, 3+len(attrData))
	paramData[0] = 0xFF
	paramData[1] = byte(len(attrData) + 1)
	paramData[2] = 0x04
	copy(paramData[3:], attrData)
	return paramData
}

// BuildTimeSyncLTV builds [len 5, op 7, epoch seconds BE32].
func BuildTimeSyncLTV(epochSeconds int64) []byte {
	out := make([]byte, 6)
	out[0] = 0x05
	out[1] = 0x07
	binary.BigEndian.PutUint32(out[2:], uint32(epochSeconds))
	return out
}

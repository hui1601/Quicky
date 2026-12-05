// Package wuqi implements the WuQi SoundProtocol3936 wire format used by
// WQ-family QCY earbuds (service 0x7033, write 0x2001, notify 0x2002).
package wuqi

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Synthetic QCY opcode for the hidden hearing-protection command. DataBean
// 0x26 is not in the QCY command namespace and has no firmware case, so it
// cannot collide with a real device command.
const QCYHearingProtection byte = 0x26

const (
	CMDSpatialAudioStatus         = 0x1F // A1 59 (hidden)
	CMDHearingProtectionStatus    = 0x20 // A1 5A (hidden)
	CMDSetSpatialAudioStatus      = 0x21 // A1 F8 (hidden)
	CMDSetHearingProtectionStatus = 0x22 // A1 F9 (hidden)
)

var (
	// ErrNotSoundFrame reports a frame that is not SoundProtocol3936.
	ErrNotSoundFrame = errors.New("wuqi: not a sound-protocol frame")
	// ErrFailed reports a well-formed frame whose status byte is not 1.
	ErrFailed = errors.New("wuqi: command failed")
	// ErrChecksum reports a frame whose trailing checksum does not match.
	ErrChecksum = errors.New("wuqi: checksum mismatch")
)

// Command is one firmware command ID and its two-byte BLE prefix.
type Command struct {
	ID     int
	Prefix [2]byte
	Name   string
}

// Commands is the full 38-entry ID → prefix table recovered from the HT18
// firmware catalog.
var Commands = []Command{
	{0x00, [2]byte{0xA1, 0x51}, "ALL_DEVICE_INFORMATION"},
	{0x01, [2]byte{0xA1, 0x52}, ""},
	{0x02, [2]byte{0xA1, 0x53}, "DEVICE_ELECTRICAL_VALUE"},
	{0x03, [2]byte{0xA1, 0x54}, "DEVICE_CHARGING_STATUS"},
	{0x04, [2]byte{0xA1, 0x55}, "DEVICE_FIRMWARE_VERSION"},
	{0x05, [2]byte{0xA1, 0xF4}, ""},
	{0x06, [2]byte{0xA1, 0xF3}, ""},
	{0x07, [2]byte{0xA1, 0xF6}, "SETTING_AUTO_POWER_OFF"},
	{0x08, [2]byte{0xA1, 0xF7}, "SETTING_GAME_MODE"},
	{0x09, [2]byte{0xA2, 0x51}, "EQ_INFORMATION"},
	{0x0A, [2]byte{0xA2, 0xF1}, "CHANGE_EQ"},
	{0x0B, [2]byte{0xA4, 0xF1}, ""},
	{0x0C, [2]byte{0xA4, 0xF2}, ""},
	{0x0D, [2]byte{0xA4, 0xF3}, ""},
	{0x0E, [2]byte{0xA5, 0x51}, ""},
	{0x0F, [2]byte{0xA5, 0xF1}, ""},
	{0x10, [2]byte{0xA6, 0x51}, "ACCESS_TO_ANC_STATUS"},
	{0x11, [2]byte{0xA6, 0xF1}, "SETTING_ANC_STATUS"},
	{0x12, [2]byte{0xA6, 0x52}, ""},
	{0x13, [2]byte{0xA6, 0xF2}, ""},
	{0x14, [2]byte{0xA9, 0x51}, ""},
	{0x15, [2]byte{0xA1, 0x57}, "READ_THE_LDAC_STATUS"},
	{0x16, [2]byte{0xA1, 0xFF}, "SET_THE_LDAC_STATUS"},
	{0x17, [2]byte{0xA1, 0x58}, "READ_GAME_MODE"},
	{0x18, [2]byte{0xAB, 0x51}, ""},
	{0x19, [2]byte{0xAB, 0xF1}, ""},
	{0x1A, [2]byte{0xAB, 0xF2}, ""},
	{0x1B, [2]byte{0xAB, 0xF3}, ""},
	{0x1C, [2]byte{0xAB, 0xF4}, ""},
	{0x1D, [2]byte{0xAB, 0xF5}, ""},
	{0x1E, [2]byte{0xAB, 0xF6}, ""},
	{CMDSpatialAudioStatus, [2]byte{0xA1, 0x59}, "SPATIAL_AUDIO_STATUS"},
	{CMDHearingProtectionStatus, [2]byte{0xA1, 0x5A}, "HEARING_PROTECTION_STATUS"},
	{CMDSetSpatialAudioStatus, [2]byte{0xA1, 0xF8}, "SET_SPATIAL_AUDIO_STATUS"},
	{CMDSetHearingProtectionStatus, [2]byte{0xA1, 0xF9}, "SET_HEARING_PROTECTION_STATUS"},
	{0x23, [2]byte{0xAC, 0xF1}, ""},
	{0x24, [2]byte{0xAC, 0xF2}, ""},
	{0x25, [2]byte{0xAC, 0xF3}, ""},
}

var (
	byID     = make(map[int]Command, len(Commands))
	byPrefix = make(map[[2]byte]Command, len(Commands))
)

func init() {
	for _, cmd := range Commands {
		byID[cmd.ID] = cmd
		byPrefix[cmd.Prefix] = cmd
	}
}

// CommandByID returns the command entry for a firmware command ID.
func CommandByID(id int) (Command, bool) {
	c, ok := byID[id]
	return c, ok
}

// CommandByPrefix returns the command entry for a two-byte BLE prefix.
func CommandByPrefix(prefix [2]byte) (Command, bool) {
	c, ok := byPrefix[prefix]
	return c, ok
}

// BuildPacket builds a SoundProtocol3936 frame:
//
//	70 33 FF lenLE key[2] payload... checksum
//
// The length field counts everything after itself, including the checksum
// byte (3 + 2 + payload + 1).
func BuildPacket(key [2]byte, payload []byte) []byte {
	totalLen := 3 + 2 + 2 + len(payload) + 1
	packet := make([]byte, 7+len(payload)+1)
	packet[0] = 0x70
	packet[1] = 0x33
	packet[2] = 0xFF
	binary.LittleEndian.PutUint16(packet[3:], uint16(totalLen))
	packet[5] = key[0]
	packet[6] = key[1]
	copy(packet[7:], payload)
	packet[len(packet)-1] = Checksum(packet[:len(packet)-1])
	return packet
}

// Checksum is the low byte of the unsigned sum of all bytes.
func Checksum(data []byte) byte {
	var sum int
	for _, b := range data {
		sum += int(b)
	}
	return byte(sum)
}

// Response is a decoded device frame.
type Response struct {
	CommandID int
	Key       [2]byte
	Payload   []byte
}

// ParseResponse decodes a response frame:
//
//	33 70 FF lenLE status key[2] ? payload... checksum
//
// The original receive path validates only the three-byte header and a
// minimum size of 8; it does not verify the length field or checksum. This
// parser additionally rejects a bad checksum through ParseResponseChecked, so
// callers can choose the same leniency.
func ParseResponse(value []byte) (Response, error) {
	if len(value) <= 7 || value[0] != 0x33 || value[1] != 0x70 || value[2] != 0xFF {
		return Response{}, ErrNotSoundFrame
	}
	if value[5] != 0x01 {
		return Response{}, ErrFailed
	}
	key := [2]byte{value[6], value[7]}
	cmd, ok := CommandByPrefix(key)
	if !ok {
		return Response{}, fmt.Errorf("wuqi: unknown command prefix %02X %02X", key[0], key[1])
	}
	var payload []byte
	if len(value) > 9 {
		payload = append([]byte(nil), value[9:len(value)-1]...)
	}
	return Response{CommandID: cmd.ID, Key: key, Payload: payload}, nil
}

// ParseResponseChecked is ParseResponse plus checksum verification.
func ParseResponseChecked(value []byte) (Response, error) {
	resp, err := ParseResponse(value)
	if err != nil {
		return resp, err
	}
	if len(value) < 8 || Checksum(value[:len(value)-1]) != value[len(value)-1] {
		return Response{}, ErrChecksum
	}
	return resp, nil
}

// ToggleResponse maps a status response to the QCY toggle space the app
// understands: spatial audio under 0x2D, hearing protection under the
// synthetic hearing-protection opcode. The boolean value is 1 = on.
func ToggleResponse(resp Response) (cmdID byte, on bool, ok bool) {
	switch resp.CommandID {
	case CMDSpatialAudioStatus, CMDSetSpatialAudioStatus:
		cmdID = 0x2D
	case CMDHearingProtectionStatus, CMDSetHearingProtectionStatus:
		cmdID = QCYHearingProtection
	default:
		return 0, false, false
	}
	if len(resp.Payload) == 0 {
		return 0, false, false
	}
	return cmdID, resp.Payload[0] == 0x01, true
}

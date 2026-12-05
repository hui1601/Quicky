package jl

// Old-JL ADV-opcode settings family (JlAdvProtocol).
//
// Settings opcodes:
//   2   = key map  [side, clicks, jlFunc]
//   5   = game mode [on=2/off=1 — INVERTED]
//   7   = time sync [epoch BE32]
//   8   = in-ear detect [on=1/off=2]
//   0xA = sleep mode [on=2/off=1 — INVERTED]
//   0xB = ANC NoiseMode [mode, 6, min/max/cur BE16]
//   0xC = volume balance [0-100]

// AdvAttr is one decoded ADV info attribute.
type AdvAttr interface{ isAdvAttr() }

type BatteryAttr struct{ Left, Right, Box byte }

func (BatteryAttr) isAdvAttr() {}

type DeviceNameAttr struct{ Name string }

func (DeviceNameAttr) isAdvAttr() {}

// KeySettingsAttr carries raw [side, clicks, function] triplets.
type KeySettingsAttr struct{ Triplets [][3]int }

func (KeySettingsAttr) isAdvAttr() {}

type InEarAttr struct{ Value int }

func (InEarAttr) isAdvAttr() {}

type LanguageAttr struct{ Lang string }

func (LanguageAttr) isAdvAttr() {}

// SleepModeAttr keeps the raw JL byte: on = 2, off = 1.
type SleepModeAttr struct{ Raw int }

func (SleepModeAttr) isAdvAttr() {}

type NoiseModeAttr struct {
	Mode, MinGain, MaxGain, CurrentGain int
}

func (NoiseModeAttr) isAdvAttr() {}

type VolumeBalanceAttr struct{ Value int }

func (VolumeBalanceAttr) isAdvAttr() {}

// ParseAdvInfo parses a sequence of [len, type, data(len-1)] LTVs. Unknown
// types are skipped, and a truncated or over-limit LTV stops parsing, matching
// ParseHelper.parseADVInfo.
func ParseAdvInfo(payload []byte) []AdvAttr {
	var out []AdvAttr
	for i := 0; i+2 <= len(payload); {
		length := int(payload[i])
		if length <= 0 || length >= 512 {
			return out
		}
		typ := payload[i+1]
		dataLen := length - 1
		if i+2+dataLen > len(payload) {
			return out
		}
		data := payload[i+2 : i+2+dataLen]
		i += length + 1
		switch typ {
		case 0x00:
			if len(data) > 0 {
				right, box := data[0], data[0]
				if len(data) > 1 {
					right = data[1]
				}
				if len(data) > 2 {
					box = data[2]
				}
				out = append(out, BatteryAttr{Left: data[0], Right: right, Box: box})
			}
		case 0x01:
			out = append(out, DeviceNameAttr{Name: string(data)})
		case 0x02:
			triplets := make([][3]int, 0, len(data)/3)
			for k := 0; k+3 <= len(data); k += 3 {
				triplets = append(triplets, [3]int{int(data[k]), int(data[k+1]), int(data[k+2])})
			}
			out = append(out, KeySettingsAttr{Triplets: triplets})
		case 0x08:
			if len(data) > 0 {
				out = append(out, InEarAttr{Value: int(data[0])})
			}
		case 0x09:
			out = append(out, LanguageAttr{Lang: string(data)})
		case 0x0A:
			if len(data) > 0 {
				out = append(out, SleepModeAttr{Raw: int(data[0])})
			}
		case 0x0B:
			if len(data) > 0 {
				u16 := func(offset int) int {
					if offset+1 >= len(data) {
						return 0
					}
					return int(data[offset])<<8 | int(data[offset+1])
				}
				out = append(out, NoiseModeAttr{
					Mode:        int(data[0]),
					MinGain:     u16(2),
					MaxGain:     u16(4),
					CurrentGain: u16(6),
				})
			}
		case 0x0C:
			if len(data) > 0 {
				out = append(out, VolumeBalanceAttr{Value: int(data[0])})
			}
		}
	}
	return out
}

// AdvWrite is one old-JL write: an RCSP opcode plus its paramData.
type AdvWrite struct {
	Opcode byte
	Param  []byte
}

// RouteSettings maps a QCY command to old-JL writes. An empty result means the
// command is unsupported on this dialect (including plain ANC mode 0x0C,
// which the official app never sends to JL devices).
func RouteSettings(cmdID byte, params []byte) []AdvWrite {
	param := func(i int) byte {
		if i < len(params) {
			return params[i]
		}
		return 0
	}
	switch cmdID {
	case 0x06: // in-ear detection: on=1 / off=2
		return []AdvWrite{{0xC0, ModifyAdvLTV(0x08, []byte{toggle(param(0) == 0x01)})}}
	case 0x09: // game mode: inverted
		return []AdvWrite{{0xC0, ModifyAdvLTV(0x05, []byte{InvertedBool(param(0) == 0x01)})}}
	case 0x10: // sleep mode: inverted
		return []AdvWrite{{0xC0, ModifyAdvLTV(0x0A, []byte{InvertedBool(param(0) == 0x01)})}}
	case 0x16: // volume balance
		return []AdvWrite{{0xC0, ModifyAdvLTV(0x0C, []byte{param(0)})}}
	case 0x17: // ANC setting tunnels through 0xFF with the QCY block
		block := make([]byte, 0, 2+len(params))
		block = append(block, 0x17, 0x03)
		block = append(block, params...)
		return []AdvWrite{{0xFF, block}}
	case 0x2B: // key map expands into one ADV write per pair
		var writes []AdvWrite
		for i := 0; i+1 < len(params); i += 2 {
			side, clicks, ok := KeyIDToSideClicks(params[i])
			if !ok {
				return nil
			}
			writes = append(writes, AdvWrite{
				Opcode: 0xC0,
				Param:  ModifyAdvLTV(0x02, []byte{byte(side), byte(clicks), FuncToJL(params[i+1])}),
			})
		}
		return writes
	default:
		return nil
	}
}

func toggle(on bool) byte {
	if on {
		return 0x01
	}
	return 0x02
}

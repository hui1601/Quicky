package command

import (
	"encoding/binary"
	"errors"
	"math"
	"sort"
)

// ParametricBand is one band of a parametric EQ command, in the units the
// firmware expects: integer Hz, dB and Q as floats. It matches Protocol.EqBand
// in the reference Android app.
type ParametricBand struct {
	Freq     uint16
	GainDB   float64
	Q        float64
	BandType byte
}

// EQValue is a decoded parametric EQ read-back.
type EQValue struct {
	EQIndex      byte
	MasterGainDB float64
	Bands        []ParametricBand
}

const (
	// EQCustomPresetType is the "custom" preset index used for user curves.
	// Preset type 1 selects the volume-guarded factory curve and ignores the
	// band records, so custom writes must use another type (2 is the
	// volume-dependent safe default below volume 0x51).
	EQCustomPresetType byte = 2

	// EQMaxBands is the firmware's multieq slot count.
	EQMaxBands = 20

	EQMinFreqHz = 20
	EQMaxFreqHz = 20000

	// EQProtocolBES0x20 marks products whose EQ is the BES2300P/H4
	// SET_EQ_SETTING surface on characteristic 0x000B.
	EQProtocolBES0x20 = "bes0x20"

	// BESEQPacketSize is the fixed SET_EQ_SETTING length: 5-byte header plus
	// 20 six-byte band records.
	BESEQPacketSize = 125
)

// BESEqFrequencies is the fixed flat 10-band template of the H4 firmware.
var BESEqFrequencies = [10]uint16{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

// BESEqQ is the fixed Q of the same template.
var BESEqQ = [10]float64{1.5, 1.5, 1.5, 1.5, 2, 3, 3, 3, 3, 3}

// ParametricEQBody builds the command body shared by 0x20 (v1, 6-byte bands)
// and 0x22/0x46/0x47 (v2, 7-byte bands): [eqIndex, masterGain s16LE, bands...].
// Master gain is truncated to dB*100; band gain and Q are rounded, matching
// Protocol.buildParametricEqBody.
func ParametricEQBody(cmdID byte, eqIndex byte, masterGainDB float64, bands []ParametricBand) []byte {
	stride := 6
	if cmdID != 0x20 {
		stride = 7
	}
	params := make([]byte, 3+len(bands)*stride)
	params[0] = eqIndex
	masterGain := int(masterGainDB * 100)
	params[1] = byte(masterGain)
	params[2] = byte(masterGain >> 8)
	for i, band := range bands {
		offset := 3 + i*stride
		gain := int(math.Round(band.GainDB * 100))
		q := int(math.Round(band.Q * 100))
		binary.LittleEndian.PutUint16(params[offset:], band.Freq)
		binary.LittleEndian.PutUint16(params[offset+2:], uint16(int16(gain)))
		binary.LittleEndian.PutUint16(params[offset+4:], uint16(int16(q)))
		if stride == 7 {
			params[offset+6] = band.BandType
		}
	}
	return params
}

// NewParametricEQCommand builds a framed 0x20/0x22/0x46/0x47 write.
func NewParametricEQCommand(cmdID byte, eqIndex byte, masterGainDB float64, bands []ParametricBand) *Command {
	return NewCommand(cmdID, ParametricEQBody(cmdID, eqIndex, masterGainDB, bands))
}

// SanitizeEQBands drops structurally invalid bands, sorts ascending by
// frequency and caps the list at EQMaxBands. The firmware's multieq table is
// slot-ordered and assumes ascending frequencies, so insertion order must
// never reach the wire.
func SanitizeEQBands(bands []ParametricBand) []ParametricBand {
	out := make([]ParametricBand, 0, len(bands))
	for _, band := range bands {
		if band.Freq < EQMinFreqHz || band.Freq > EQMaxFreqHz || band.Q <= 0 {
			continue
		}
		out = append(out, band)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Freq < out[j].Freq })
	if len(out) > EQMaxBands {
		out = out[:EQMaxBands]
	}
	return out
}

// NewCustomEQCommand builds the custom-preset 0x22 write: sanitized bands and
// the custom preset type.
func NewCustomEQCommand(preGainDB float64, bands []ParametricBand) *Command {
	return NewParametricEQCommand(0x22, EQCustomPresetType, preGainDB, SanitizeEQBands(bands))
}

func putBESLe16(out []byte, offset int, value int) {
	binary.LittleEndian.PutUint16(out[offset:], uint16(int16(value)))
}

// BuildBESEQSetting builds the fixed 125-byte H4 SET_EQ_SETTING value:
// [0x20, reserved, mode, preamp s16LE, (freq u16, gain s16, q u16) * 20].
// Slots are sorted ascending because the firmware stops at the first freq == 0.
func BuildBESEQSetting(presetID int, preGainDB float64, bands []ParametricBand) []byte {
	out := make([]byte, BESEQPacketSize)
	out[0] = 0x20
	out[2] = byte(presetID)
	putBESLe16(out, 3, int(math.Round(preGainDB*100)))

	sorted := make([]ParametricBand, len(bands))
	copy(sorted, bands)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Freq < sorted[j].Freq })
	if len(sorted) > EQMaxBands {
		sorted = sorted[:EQMaxBands]
	}
	for i, band := range sorted {
		offset := 5 + i*6
		putBESLe16(out, offset, int(band.Freq))
		putBESLe16(out, offset+2, int(math.Round(band.GainDB*100)))
		putBESLe16(out, offset+4, int(math.Round(band.Q*100)))
	}
	return out
}

func signedLE16(data []byte, offset int) int16 {
	return int16(binary.LittleEndian.Uint16(data[offset:]))
}

// ParseBESEQSetting decodes GET_EQ_SETTING: FF 7D 20 7B mode preamp bands[6B].
// It matches Protocol.parseBesEqSetting: bands stop at the first zero
// frequency and must not come back empty.
func ParseBESEQSetting(value []byte) (EQValue, error) {
	if len(value) < 7 ||
		value[0] != 0xFF ||
		value[1] != 0x7D ||
		value[2] != 0x20 ||
		value[3] != 0x7B {
		return EQValue{}, errors.New("bes eq: not a GET_EQ_SETTING frame")
	}
	eq := EQValue{
		EQIndex:      value[4],
		MasterGainDB: float64(signedLE16(value, 5)) / 100,
	}
	for offset := 7; offset+6 <= len(value) && len(eq.Bands) < EQMaxBands; offset += 6 {
		freq := binary.LittleEndian.Uint16(value[offset:])
		if freq == 0 {
			break
		}
		eq.Bands = append(eq.Bands, ParametricBand{
			Freq:     freq,
			GainDB:   float64(signedLE16(value, offset+2)) / 100,
			Q:        float64(binary.LittleEndian.Uint16(value[offset+4:])) / 100,
			BandType: 2, // peaking: the firmware forces every BES band to a biquad
		})
	}
	if len(eq.Bands) == 0 {
		return EQValue{}, errors.New("bes eq: no bands")
	}
	return eq, nil
}

package response

import (
	"encoding/binary"
	"fmt"
	"image/color"
)

type Battery struct {
	Left  BatteryInfo
	Right BatteryInfo
	Case  BatteryInfo
}

type BatteryInfo struct {
	Level    byte
	Charging bool
}

func ParseBattery(params []byte) (Battery, error) {
	if len(params) < 3 {
		return Battery{}, fmt.Errorf("battery: need 3 bytes, got %d", len(params))
	}
	return Battery{
		Left:  parseBatteryByte(params[0]),
		Right: parseBatteryByte(params[1]),
		Case:  parseBatteryByte(params[2]),
	}, nil
}

func parseBatteryByte(b byte) BatteryInfo {
	return BatteryInfo{
		Level:    b & 0x7f,
		Charging: b&0x80 != 0,
	}
}

type Version struct {
	Left  string
	Right string
}

func ParseVersion(params []byte) (Version, error) {
	if len(params) == 3 {
		return Version{
			Left: fmt.Sprintf("%d.%d.%d", params[0], params[1], params[2]),
		}, nil
	}
	if len(params) == 6 {
		return Version{
			Left:  fmt.Sprintf("%d.%d.%d", params[0], params[1], params[2]),
			Right: fmt.Sprintf("%d.%d.%d", params[3], params[4], params[5]),
		}, nil
	}
	return Version{}, fmt.Errorf("version: need 3 or 6 bytes, got %d", len(params))
}

type ANCSetting struct {
	Mode       byte
	SubScene   byte
	NoiseValue byte
}

func ParseANCSetting(params []byte) (ANCSetting, error) {
	if len(params) < 3 {
		return ANCSetting{}, fmt.Errorf("anc setting: need 3 bytes, got %d", len(params))
	}
	return ANCSetting{
		Mode:       params[0],
		SubScene:   params[1],
		NoiseValue: params[2],
	}, nil
}

type PowerManager struct {
	PowerOffTime uint16
	CurrentTime  uint16
}

func ParsePowerManager(params []byte) (PowerManager, error) {
	if len(params) < 4 {
		return PowerManager{}, fmt.Errorf("power manager: need 4 bytes, got %d", len(params))
	}
	return PowerManager{
		PowerOffTime: binary.LittleEndian.Uint16(params[0:2]),
		CurrentTime:  binary.LittleEndian.Uint16(params[2:4]),
	}, nil
}

type Volume struct {
	Left  byte
	Right byte
	Max   byte
}

func ParseVolume(params []byte) (Volume, error) {
	if len(params) < 3 {
		return Volume{}, fmt.Errorf("volume: need 3 bytes, got %d", len(params))
	}
	return Volume{
		Left:  params[0],
		Right: params[1],
		Max:   params[2],
	}, nil
}

type ToneVolume struct {
	Volume    byte
	MaxVolume byte
}

func ParseToneVolume(params []byte) (ToneVolume, error) {
	if len(params) < 1 {
		return ToneVolume{}, fmt.Errorf("tone volume: need at least 1 byte, got %d", len(params))
	}
	tv := ToneVolume{Volume: params[0], MaxVolume: 100}
	if len(params) >= 2 {
		tv.MaxVolume = params[1]
	}
	return tv, nil
}

type WearingDetection struct {
	Enabled    bool
	MusicIndex byte
	ANCIndex   byte
	ToneEnable bool
	HasTone    bool
}

func ParseWearingDetection(params []byte) (WearingDetection, error) {
	if len(params) < 3 {
		return WearingDetection{}, fmt.Errorf("wearing detection: need at least 3 bytes, got %d", len(params))
	}
	wd := WearingDetection{
		Enabled:    params[0] == 0x01,
		MusicIndex: params[1],
		ANCIndex:   params[2],
	}
	if len(params) >= 4 {
		wd.HasTone = true
		wd.ToneEnable = params[3] == 0x01
	}
	return wd, nil
}

type EarTipFitResult struct {
	Status      byte
	LeftResult  byte
	RightResult byte
}

const (
	EarTipFitReady   byte = 0x00
	EarTipFitResult_ byte = 0x02
)

func ParseEarTipFit(params []byte) (EarTipFitResult, error) {
	if len(params) < 3 {
		return EarTipFitResult{}, fmt.Errorf("ear tip fit: need 3 bytes, got %d", len(params))
	}
	return EarTipFitResult{
		Status:      params[0],
		LeftResult:  params[1],
		RightResult: params[2],
	}, nil
}

type EQBand struct {
	Freq     uint16
	Gain     int16
	Q        uint16
	BandType byte
}

type EQParams struct {
	EQType     byte
	MasterGain int16
	Bands      []EQBand
}

func ParseEQV1(params []byte) (EQParams, error) {
	if len(params) < 3 {
		return EQParams{}, fmt.Errorf("eq v1: need at least 3 bytes, got %d", len(params))
	}
	eq := EQParams{
		EQType:     params[0],
		MasterGain: int16(binary.LittleEndian.Uint16(params[1:3])),
	}
	data := params[3:]
	for len(data) >= 6 {
		eq.Bands = append(eq.Bands, EQBand{
			Freq: binary.LittleEndian.Uint16(data[0:2]),
			Gain: int16(binary.LittleEndian.Uint16(data[2:4])),
			Q:    binary.LittleEndian.Uint16(data[4:6]),
		})
		data = data[6:]
	}
	return eq, nil
}

func ParseEQV2(params []byte) (EQParams, error) {
	if len(params) < 3 {
		return EQParams{}, fmt.Errorf("eq v2: need at least 3 bytes, got %d", len(params))
	}
	eq := EQParams{
		EQType:     params[0],
		MasterGain: int16(binary.LittleEndian.Uint16(params[1:3])),
	}
	data := params[3:]
	for len(data) >= 7 {
		eq.Bands = append(eq.Bands, EQBand{
			Freq:     binary.LittleEndian.Uint16(data[0:2]),
			Gain:     int16(binary.LittleEndian.Uint16(data[2:4])),
			Q:        binary.LittleEndian.Uint16(data[4:6]),
			BandType: data[6],
		})
		data = data[7:]
	}
	return eq, nil
}

type KeyMapping struct {
	Key  byte
	Func byte
}

func ParseKeyFunction(params []byte) ([]KeyMapping, error) {
	if len(params)%2 != 0 {
		return nil, fmt.Errorf("key function: odd byte count %d", len(params))
	}
	mappings := make([]KeyMapping, 0, len(params)/2)
	for i := 0; i+1 < len(params); i += 2 {
		mappings = append(mappings, KeyMapping{Key: params[i], Func: params[i+1]})
	}
	return mappings, nil
}

type LEDEffect struct {
	Speed       byte
	Brightness  byte
	EffectIndex byte
	Colors      []color.RGBA
}

func ParseLEDEffect(params []byte) (LEDEffect, error) {
	if len(params) < 3 {
		return LEDEffect{}, fmt.Errorf("led effect: need at least 3 bytes, got %d", len(params))
	}
	effect := LEDEffect{
		Speed:       params[0],
		Brightness:  params[1],
		EffectIndex: params[2],
	}
	data := params[3:]
	for len(data) >= 3 {
		effect.Colors = append(effect.Colors, color.RGBA{R: data[0], G: data[1], B: data[2], A: 0xff})
		data = data[3:]
	}
	return effect, nil
}

type Alarm struct {
	AlarmID byte
	Enabled bool
	Hour    byte
	Minute  byte
	Cycle   byte
}

func ParseAlarmList(params []byte) ([]Alarm, error) {
	if len(params) < 1 {
		return nil, fmt.Errorf("alarm list: need at least 1 byte, got %d", len(params))
	}
	data := params[1:]
	var alarms []Alarm
	for len(data) >= 6 {
		alarms = append(alarms, Alarm{
			AlarmID: data[0],
			Enabled: data[1] == 0x01,
			Hour:    data[2],
			Minute:  data[3],
			Cycle:   data[4],
		})
		data = data[6:]
	}
	return alarms, nil
}

type MusicStatus struct {
	MusicID   uint32
	IsPlaying bool
	PlayMode  byte
}

func ParseMusicStatus(params []byte) (MusicStatus, error) {
	if len(params) < 6 {
		return MusicStatus{}, fmt.Errorf("music status: need 6 bytes, got %d", len(params))
	}
	return MusicStatus{
		MusicID:   binary.LittleEndian.Uint32(params[0:4]),
		IsPlaying: params[4] == 0x01,
		PlayMode:  params[5],
	}, nil
}

type MusicFile struct {
	MusicID uint32
	Total   uint16
}

func ParseMusicInfo(params []byte) (byte, []MusicFile, error) {
	if len(params) < 1 {
		return 0, nil, fmt.Errorf("music info: need at least 1 byte, got %d", len(params))
	}
	startToneID := params[0]
	data := params[1:]
	var files []MusicFile
	for len(data) >= 6 {
		files = append(files, MusicFile{
			MusicID: binary.LittleEndian.Uint32(data[0:4]),
			Total:   binary.LittleEndian.Uint16(data[4:6]),
		})
		data = data[6:]
	}
	return startToneID, files, nil
}

// ParametricBand is one decoded band of a 0x20/0x22/0x46/0x47 parametric-EQ
// response (Protocol.EqBand).
type ParametricBand struct {
	Freq     uint16
	GainDB   float64
	Q        float64
	BandType byte
}

// ParametricEQ is the decoded form of a 0x20/0x22/0x46/0x47 response:
// [eqIndex, masterGain s16LE, bands...]. Bands are 6 bytes on 0x20 and
// 7 bytes on 0x22/0x46/0x47.
type ParametricEQ struct {
	EQIndex      byte
	MasterGainDB float64
	Bands        []ParametricBand
}

// ParseParametricEQ decodes a parametric-EQ response with the exact shape
// checks of Protocol.parseParametricEq: the parameter block must be longer
// than 9 bytes and the remainder must divide evenly into the command's band
// stride.
func ParseParametricEQ(cmdID byte, params []byte) (ParametricEQ, error) {
	stride := 7
	if cmdID == 0x20 {
		stride = 6
	}
	if len(params) <= 9 {
		return ParametricEQ{}, fmt.Errorf("eq 0x%02X: need more than 9 params, got %d", cmdID, len(params))
	}
	remaining := len(params) - 3
	if remaining%stride != 0 {
		return ParametricEQ{}, fmt.Errorf("eq 0x%02X: %d band bytes not a multiple of %d", cmdID, remaining, stride)
	}
	eq := ParametricEQ{
		EQIndex:      params[0],
		MasterGainDB: float64(int16(binary.LittleEndian.Uint16(params[1:3]))) / 100,
		Bands:        make([]ParametricBand, 0, remaining/stride),
	}
	for offset := 3; offset+stride <= len(params); offset += stride {
		band := ParametricBand{
			Freq:   binary.LittleEndian.Uint16(params[offset:]),
			GainDB: float64(int16(binary.LittleEndian.Uint16(params[offset+2:]))) / 100,
			Q:      float64(binary.LittleEndian.Uint16(params[offset+4:])) / 100,
		}
		if stride == 7 {
			band.BandType = params[offset+6]
		}
		eq.Bands = append(eq.Bands, band)
	}
	return eq, nil
}

// EQCharacteristic is a parsed raw read of characteristic 0x000B in the
// standard protocol: [eqType, gains..., gameEQType?, currentMode?]. Gains are
// signed dB*10 bytes (DeviceViewModel divides Byte.toInt() by 10).
type EQCharacteristic struct {
	Gains       []float64
	CurrentMode *byte
}

// ParseEQCharacteristic matches DeviceViewModel.handleRawNotification for the
// EQ characteristic: a 13-byte value carries currentMode in byte 12 and gains
// in bytes 1..10; any other length above one byte exposes bytes 1..end as
// gains and leaves the preset untouched.
func ParseEQCharacteristic(value []byte) (EQCharacteristic, error) {
	if len(value) == 0 {
		return EQCharacteristic{}, fmt.Errorf("eq characteristic: empty value")
	}
	var out EQCharacteristic
	if len(value) == 13 {
		mode := value[12]
		out.CurrentMode = &mode
		value = value[:11]
	}
	if len(value) > 1 {
		out.Gains = make([]float64, 0, len(value)-1)
		for _, b := range value[1:] {
			out.Gains = append(out.Gains, float64(int8(b))/10)
		}
	}
	return out, nil
}

// ANCWear is the decoded 0x29 ANC wear state. A single-byte payload is
// duplicated internally, matching the app.
type ANCWear struct {
	Value  byte
	Second byte
}

func ParseANCWear(params []byte) (ANCWear, error) {
	if len(params) < 1 {
		return ANCWear{}, fmt.Errorf("anc wear: need at least 1 byte, got %d", len(params))
	}
	w := ANCWear{Value: params[0], Second: params[0]}
	if len(params) >= 2 {
		w.Second = params[1]
	}
	return w, nil
}

// JLEQ is the decoded JL native EQ state: [mode, gains...] where gains are
// signed dB*10 bytes and 0x7F means "no change" (0 dB).
type JLEQ struct {
	Mode  byte
	Gains []float64
}

func ParseJLEQ(params []byte) (JLEQ, error) {
	if len(params) < 1 {
		return JLEQ{}, fmt.Errorf("jl eq: need at least the mode byte")
	}
	out := JLEQ{Mode: params[0]}
	for _, b := range params[1:] {
		if b == 0x7F {
			out.Gains = append(out.Gains, 0)
			continue
		}
		out.Gains = append(out.Gains, float64(int8(b))/10)
	}
	return out, nil
}

// JLNoiseMode is the decoded ADV noise-mode register:
// [mode, length 6, min BE16, max BE16, current BE16].
type JLNoiseMode struct {
	Mode        byte
	MinGain     int
	MaxGain     int
	CurrentGain int
}

func ParseJLNoiseMode(params []byte) (JLNoiseMode, error) {
	if len(params) < 8 {
		return JLNoiseMode{}, fmt.Errorf("jl noise mode: need 8 bytes, got %d", len(params))
	}
	return JLNoiseMode{
		Mode:        params[0],
		MinGain:     int(binary.BigEndian.Uint16(params[2:])),
		MaxGain:     int(binary.BigEndian.Uint16(params[4:])),
		CurrentGain: int(binary.BigEndian.Uint16(params[6:])),
	}, nil
}

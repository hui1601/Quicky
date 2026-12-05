package quicky

import (
	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/protocol/wuqi"
	"github.com/hui1601/Quicky/internal/protocol/zr"
	"github.com/hui1601/Quicky/internal/response"
)

// WuqiSoundResponse is a decoded 0x2002 SoundProtocol3936 frame.
type WuqiSoundResponse = wuqi.Response

// BESEQValue is a decoded 127-byte GET_EQ_SETTING frame.
type BESEQValue = command.EQValue

// ParseParametricEQ decodes a 0x20/0x22/0x46/0x47 response.
func ParseParametricEQ(cmdID byte, params []byte) (ParametricEQ, error) {
	return response.ParseParametricEQ(cmdID, params)
}

// ParseBESEQSetting decodes a 127-byte GET_EQ_SETTING frame.
func ParseBESEQSetting(value []byte) (BESEQValue, error) {
	return command.ParseBESEQSetting(value)
}

// ParseEQCharacteristic decodes a standard 0x000B read.
func ParseEQCharacteristic(value []byte) (EQCharacteristic, error) {
	return response.ParseEQCharacteristic(value)
}

// ParseWuqiSoundResponse decodes a 0x2002 SoundProtocol3936 frame.
func ParseWuqiSoundResponse(value []byte) (WuqiSoundResponse, error) {
	return wuqi.ParseResponse(value)
}

// ParseZREQRead decodes a ZR 0x000B read.
func ParseZREQRead(value []byte) (int, []float64, error) {
	return zr.ParseEQRead(value)
}

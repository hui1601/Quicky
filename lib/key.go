package quicky

import (
	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/response"
)

type KeyID = command.KeyID
type FuncID = command.FuncID

const (
	KeyMusicLeftSingle  = command.KeyMusicLeftSingle
	KeyMusicRightSingle = command.KeyMusicRightSingle
	KeyMusicLeftDouble  = command.KeyMusicLeftDouble
	KeyMusicRightDouble = command.KeyMusicRightDouble
	KeyMusicLeftTriple  = command.KeyMusicLeftTriple
	KeyMusicRightTriple = command.KeyMusicRightTriple
	KeyMusicLeftQuad    = command.KeyMusicLeftQuad
	KeyMusicRightQuad   = command.KeyMusicRightQuad
	KeyMusicLeftLong    = command.KeyMusicLeftLong
	KeyMusicRightLong   = command.KeyMusicRightLong

	KeyVoiceLeftSingle  = command.KeyVoiceLeftSingle
	KeyVoiceRightSingle = command.KeyVoiceRightSingle
	KeyVoiceLeftDouble  = command.KeyVoiceLeftDouble
	KeyVoiceRightDouble = command.KeyVoiceRightDouble
	KeyVoiceLeftTriple  = command.KeyVoiceLeftTriple
	KeyVoiceRightTriple = command.KeyVoiceRightTriple
	KeyVoiceLeftQuad    = command.KeyVoiceLeftQuad
	KeyVoiceRightQuad   = command.KeyVoiceRightQuad
	KeyVoiceLeftLong    = command.KeyVoiceLeftLong
	KeyVoiceRightLong   = command.KeyVoiceRightLong

	FuncNone           = command.FuncNone
	FuncPlayPause      = command.FuncPlayPause
	FuncPrevious       = command.FuncPrevious
	FuncNext           = command.FuncNext
	FuncVoiceAssistant = command.FuncVoiceAssistant
	FuncVolumeUp       = command.FuncVolumeUp
	FuncVolumeDown     = command.FuncVolumeDown
	FuncGameMode       = command.FuncGameMode
	FuncAnswerCall     = command.FuncAnswerCall
	FuncRejectCall     = command.FuncRejectCall
	FuncHoldCall       = command.FuncHoldCall
	FuncRedial         = command.FuncRedial
)

type KeyMapping struct {
	Key  KeyID
	Func FuncID
}

func (c *Client) WriteKeyFunctions(mappings []KeyMapping) error {
	internal := make([]command.KeyMapping, len(mappings))
	for i, m := range mappings {
		internal[i] = command.KeyMapping{Key: m.Key, Func: m.Func}
	}
	return c.dev.WriteKeyFunction(command.NewKeyFunctionDirectData(internal))
}

// ReadKeyMappings reads and decodes the key-function pairs.
func (c *Client) ReadKeyMappings() ([]KeyMapping, error) {
	raw, err := c.ReadKeyFunctionRaw()
	if err != nil {
		return nil, err
	}
	pairs, err := response.ParseKeyFunction(raw)
	if err != nil {
		return nil, err
	}
	out := make([]KeyMapping, len(pairs))
	for i, pair := range pairs {
		out[i] = KeyMapping{Key: KeyID(pair.Key), Func: FuncID(pair.Func)}
	}
	return out, nil
}

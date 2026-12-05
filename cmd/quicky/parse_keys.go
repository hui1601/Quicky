package main

import (
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

var keyIDs = map[string]quicky.KeyID{
	"left-single":  quicky.KeyMusicLeftSingle,
	"right-single": quicky.KeyMusicRightSingle,
	"left-double":  quicky.KeyMusicLeftDouble,
	"right-double": quicky.KeyMusicRightDouble,
	"left-triple":  quicky.KeyMusicLeftTriple,
	"right-triple": quicky.KeyMusicRightTriple,
	"left-quad":    quicky.KeyMusicLeftQuad,
	"right-quad":   quicky.KeyMusicRightQuad,
	"left-long":    quicky.KeyMusicLeftLong,
	"right-long":   quicky.KeyMusicRightLong,

	"music-left-single":  quicky.KeyMusicLeftSingle,
	"music-right-single": quicky.KeyMusicRightSingle,
	"music-left-double":  quicky.KeyMusicLeftDouble,
	"music-right-double": quicky.KeyMusicRightDouble,
	"music-left-triple":  quicky.KeyMusicLeftTriple,
	"music-right-triple": quicky.KeyMusicRightTriple,
	"music-left-quad":    quicky.KeyMusicLeftQuad,
	"music-right-quad":   quicky.KeyMusicRightQuad,
	"music-left-long":    quicky.KeyMusicLeftLong,
	"music-right-long":   quicky.KeyMusicRightLong,

	"voice-left-single":  quicky.KeyVoiceLeftSingle,
	"voice-right-single": quicky.KeyVoiceRightSingle,
	"voice-left-double":  quicky.KeyVoiceLeftDouble,
	"voice-right-double": quicky.KeyVoiceRightDouble,
	"voice-left-triple":  quicky.KeyVoiceLeftTriple,
	"voice-right-triple": quicky.KeyVoiceRightTriple,
	"voice-left-quad":    quicky.KeyVoiceLeftQuad,
	"voice-right-quad":   quicky.KeyVoiceRightQuad,
	"voice-left-long":    quicky.KeyVoiceLeftLong,
	"voice-right-long":   quicky.KeyVoiceRightLong,
}

var funcIDs = map[string]quicky.FuncID{
	"none":            quicky.FuncNone,
	"play-pause":      quicky.FuncPlayPause,
	"previous":        quicky.FuncPrevious,
	"prev":            quicky.FuncPrevious,
	"next":            quicky.FuncNext,
	"voice-assistant": quicky.FuncVoiceAssistant,
	"volume-up":       quicky.FuncVolumeUp,
	"volume-down":     quicky.FuncVolumeDown,
	"game-mode":       quicky.FuncGameMode,
	"answer-call":     quicky.FuncAnswerCall,
	"reject-call":     quicky.FuncRejectCall,
	"hold-call":       quicky.FuncHoldCall,
	"redial":          quicky.FuncRedial,
}

func parseKeyID(s string) (quicky.KeyID, error) {
	t := strings.ToLower(strings.TrimSpace(s))
	if v, ok := keyIDs[t]; ok {
		return v, nil
	}
	b, err := parseByte(t)
	if err != nil {
		return 0, fmt.Errorf("invalid key id %q", s)
	}
	return quicky.KeyID(b), nil
}

func parseFuncID(s string) (quicky.FuncID, error) {
	t := strings.ToLower(strings.TrimSpace(s))
	if v, ok := funcIDs[t]; ok {
		return v, nil
	}
	b, err := parseByte(t)
	if err != nil {
		return 0, fmt.Errorf("invalid function id %q", s)
	}
	return quicky.FuncID(b), nil
}

func parseKeyMapping(s string) (quicky.KeyMapping, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return quicky.KeyMapping{}, fmt.Errorf("invalid key mapping %q (expected key:function)", s)
	}
	key, err := parseKeyID(parts[0])
	if err != nil {
		return quicky.KeyMapping{}, err
	}
	fn, err := parseFuncID(parts[1])
	if err != nil {
		return quicky.KeyMapping{}, err
	}
	return quicky.KeyMapping{Key: key, Func: fn}, nil
}

func keyName(id byte) string {
	for name, v := range keyIDs {
		if byte(v) == id && !strings.HasPrefix(name, "music-") {
			return name
		}
	}
	return ""
}

func funcName(id byte) string {
	for name, v := range funcIDs {
		if byte(v) == id && name != "prev" {
			return name
		}
	}
	return ""
}

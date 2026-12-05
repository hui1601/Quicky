package main

import (
	"testing"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestParseKeyMapping(t *testing.T) {
	tests := []struct {
		in      string
		key     quicky.KeyID
		fn      quicky.FuncID
		wantErr bool
	}{
		{"left-single:play-pause", quicky.KeyMusicLeftSingle, quicky.FuncPlayPause, false},
		{"music-right-long:redial", quicky.KeyMusicRightLong, quicky.FuncRedial, false},
		{"voice-left-double:volume-up", quicky.KeyVoiceLeftDouble, quicky.FuncVolumeUp, false},
		{"0x15:0x04", quicky.KeyVoiceLeftSingle, quicky.FuncVoiceAssistant, false},
		{"2:3", quicky.KeyMusicRightSingle, quicky.FuncNext, false},
		{"left-single", 0, 0, true},
		{"bogus:play-pause", 0, 0, true},
		{"left-single:bogus", 0, 0, true},
		{"left-single:", 0, 0, true},
	}
	for _, tt := range tests {
		got, err := parseKeyMapping(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseKeyMapping(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
		}
		if err == nil && (got.Key != tt.key || got.Func != tt.fn) {
			t.Fatalf("parseKeyMapping(%q) = {%#x,%#x}, want {%#x,%#x}", tt.in, got.Key, got.Func, tt.key, tt.fn)
		}
	}
}

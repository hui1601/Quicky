package main

import (
	"testing"

	quicky "github.com/hui1601/Quicky/lib"
)

func TestFormatEvent(t *testing.T) {
	tests := []struct {
		name         string
		ev           quicky.Event
		line         string
		disconnected bool
	}{
		{
			name: "connected",
			ev:   quicky.Event{Type: quicky.EventConnected},
			line: "connected",
		},
		{
			name:         "disconnected",
			ev:           quicky.Event{Type: quicky.EventDisconnected},
			line:         "disconnected",
			disconnected: true,
		},
		{
			name: "raw notification",
			ev:   quicky.Event{Type: quicky.EventRawNotification, Raw: []byte{0x01, 0x02}, Characteristic: "00001002-0000-1000-8000-00805f9b34fb"},
			line: "type=raw-notification characteristic=00001002-0000-1000-8000-00805f9b34fb raw=0102",
		},
		{
			name: "unsupported",
			ev:   quicky.Event{Type: quicky.EventUnsupported, Raw: []byte{0xff}},
			line: "type=unsupported raw=FF",
		},
		{
			name: "eq characteristic",
			ev:   quicky.Event{Type: quicky.EventEQCharacteristic, Raw: []byte{0x20, 0x00}, Characteristic: "0000000b-0000-1000-8000-00805f9b34fb"},
			line: "type=eq-characteristic characteristic=0000000b-0000-1000-8000-00805f9b34fb raw=2000",
		},
		{
			name: "command",
			ev:   quicky.Event{Type: quicky.EventBattery, CmdID: 0x2f, Raw: []byte{0x03, 0x5a, 0x5f}},
			line: "cmd=0x2F raw=035A5F",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line, disconnected := formatEvent(tt.ev)
			if line != tt.line || disconnected != tt.disconnected {
				t.Fatalf("formatEvent() = %q, %v; want %q, %v", line, disconnected, tt.line, tt.disconnected)
			}
		})
	}
}

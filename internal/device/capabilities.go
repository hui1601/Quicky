package device

import (
	"time"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/response"
)

// The base Client interface covers the operations every dialect can perform.
// Optional surfaces are exposed as capability interfaces so lib/ and the
// frontends can probe without forcing no-op methods onto JL or WuQi clients.

// RawGATT exposes unframed characteristic reads and writes by UUID.
type RawGATT interface {
	ReadRaw(uuid string) ([]byte, error)
	WriteRaw(uuid string, data []byte) error
}

// StateReader exposes the standard bulk-state and settings characteristics.
type StateReader interface {
	ReadState() ([]byte, error)
	ReadSettings() ([]byte, error)
}

// EQReader exposes raw EQ and key-function characteristic reads.
type EQReader interface {
	ReadEQ() ([]byte, error)
	ReadKeyFunction() ([]byte, error)
}

// ParametricEQDevice exposes the DataBean parametric EQ (0x20/0x22/0x46/0x47)
// and the BES/H4 125-byte EQ surface.
type ParametricEQDevice interface {
	SetParametricEQ(preGainDB float64, bands []command.ParametricBand) error
	ReadParametricEQ() (response.ParametricEQ, error)
	SetBESEQ(presetID int, preGainDB float64, bands []command.ParametricBand) error
	ReadBESEQ() (response.ParametricEQ, error)
	ReadMaxEQCount() (byte, error)
}

// WuqiChannel exposes the opportunistic 0x7033/0x2001 diagnostics bridge.
type WuqiChannel interface {
	HasWuqiChannel() bool
	SendWuqiSoundFrame(key [2]byte, payload []byte) error
	SendWuqiSoundCommand(cmdID int, payload []byte) error
}

// TimeSyncer writes the device clock using the dialect's native format.
type TimeSyncer interface {
	SyncTime(t time.Time) error
}

// LinkInfo exposes the negotiated ATT MTU.
type LinkInfo interface {
	MTU() int
	MaxPayload() int
}

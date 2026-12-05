package device

import (
	"errors"
	"time"

	"github.com/hui1601/Quicky/internal/protocol/zr"
)

// ZRClient implements the hybrid ZR (Zhongke Ruike) protocol. ZR devices use
// the standard QCY GATT service; only EQ writes, key-function writes and time
// sync differ — they go raw to characteristics 0x000B / 0x000D / 0x000E.
type ZRClient struct {
	*StandardClient
}

func NewZRClient(mac string) (*ZRClient, error) {
	std, err := NewStandardClient(mac)
	if err != nil {
		return nil, err
	}
	std.eqParser = parseZREQ
	return &ZRClient{StandardClient: std}, nil
}

func parseZREQ(value []byte) any {
	eqType, gains, err := zr.ParseEQRead(value)
	if err != nil {
		return nil
	}
	return ZREQ{EQType: eqType, Gains: gains}
}

// ZREQ is the app-facing state of a ZR EQ read.
type ZREQ struct {
	EQType int
	Gains  []float64
}

// WriteEQ builds the 144-byte biquad packet. eqData is [eqType, gains...] as
// produced by command.NewEQDirectData.
func (c *ZRClient) WriteEQ(eqData []byte) error {
	if len(eqData) == 0 {
		return errors.New("device: ZR EQ write needs at least the preset byte")
	}
	packet, err := zr.BuildEQPacket(int(eqData[0]), eqData[1:], nil)
	if err != nil {
		return err
	}
	return c.WriteToEQChar(packet)
}

func (c *ZRClient) WriteKeyFunction(keyData []byte) error {
	if len(keyData)%2 != 0 {
		return errors.New("device: key function data must be key/function pairs")
	}
	remapped := make([]byte, len(keyData))
	copy(remapped, keyData)
	for i := 0; i < len(remapped); i += 2 {
		remapped[i] = byte(zr.KeyIDToZR(int(remapped[i])))
	}
	return c.WriteToKeyFuncChar(remapped)
}

// SyncTime writes [0x00, 0x00, epoch BE32] raw to 0x000E.
func (c *ZRClient) SyncTime(t time.Time) error {
	return c.WriteToSettingsChar(zr.TimeSyncPayload(t.Unix()))
}

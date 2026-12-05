// Package zr implements the ZR (Zhongke Ruike) vendor payload codecs.
//
// ZR devices share the standard QCY GATT service (0xA001); only EQ writes,
// key-function writes and time sync differ — they go raw (unframed) to
// characteristics 0x000B / 0x000D / 0x000E with ZR-specific payloads.
package zr

import (
	"encoding/binary"
	"errors"
	"math"
)

// Key-id remap (converCmdIDToZR / converCmdIDToQCY):
// app IDs 1=L-single 2=R-single 3=L-double 4=R-double 5=L-triple 6=R-triple
// ZR IDs  1=L-single 2=L-double 3=L-triple 4=R-single 5=R-double 6=R-triple
var appToZR = map[int]int{1: 1, 2: 4, 3: 2, 4: 5, 5: 3, 6: 6}
var zrToApp = map[int]int{1: 1, 2: 3, 3: 5, 4: 2, 5: 4, 6: 6}

// KeyIDToZR maps an app key ID to the ZR wire ID (unknown IDs pass through).
func KeyIDToZR(keyID int) int {
	if v, ok := appToZR[keyID]; ok {
		return v
	}
	return keyID
}

// KeyIDFromZR maps a ZR wire key ID back to the app key ID.
func KeyIDFromZR(zrKeyID int) int {
	if v, ok := zrToApp[zrKeyID]; ok {
		return v
	}
	return zrKeyID
}

// TimeSyncPayload is the raw 6-byte 0x000E payload: [0, 0, epoch BE32].
func TimeSyncPayload(epochSeconds int64) []byte {
	out := make([]byte, 6)
	binary.BigEndian.PutUint32(out[2:], uint32(epochSeconds))
	return out
}

const (
	coeffShift   = 21 // Q10.21
	eqPacketSize = 144
)

var (
	defaultQ    = [5]float64{1.5, 1.5, 3.0, 3.0, 3.0}
	defaultFreq = [5]int{62, 250, 1000, 4000, 8000}
	identity    = [6]int{0x200000, 0, 0, 0x200000, 0, 0}
)

// Coeff returns the six peaking-biquad coefficients for one ZR band, in
// fixed-point Q10.21. A zero gain yields the identity filter.
func Coeff(gainDB, q float64, freq int) [6]int {
	if gainDB == 0 {
		return identity
	}
	a := math.Pow(10, gainDB/40)
	w0 := float64(freq) * 2 * math.Pi / 44100
	sinW0 := math.Sin(w0)
	cosW0 := math.Cos(w0)
	alpha := sinW0 / ((10 * q / 7) * math.Sqrt2) * a
	sinOverA := sinW0 / a
	denom := 1 + sinOverA
	return [6]int{
		qconst32((1 + alpha) / denom),
		qconst32((-2 * cosW0) / denom),
		qconst32((1 - alpha) / denom),
		qconst32(1),
		-qconst32((-2 * cosW0) / denom),
		-qconst32((1 - sinOverA) / denom),
	}
}

func qconst32(x float64) int {
	return int(int64(x*(1<<coeffShift) + 0.5))
}

// bandBytes serializes six int coefficients as 24 LE bytes plus a per-band
// running checksum byte.
func bandBytes(coeffs [6]int) (band [24]byte, checksum byte) {
	sum := 0
	for i, c := range coeffs {
		for b := range 4 {
			v := byte(uint32(c) >> (8 * b))
			band[i*4+b] = v
			sum = (sum + int(v)) & 0xFF
		}
	}
	return band, byte(sum)
}

// BuildEQPacket builds the raw 144-byte EQ packet written to 0x000B.
//
// Layout: five 24-byte biquad records (eqType == 1 uses identity), then the
// eqType byte, the raw gain bytes, 0x5A 0x5A, optional 5 u16 LE frequencies,
// and a trailing checksum at byte 143.
func BuildEQPacket(eqType int, eqData []byte, freqs []int) ([]byte, error) {
	packet := make([]byte, eqPacketSize)
	offset := 0
	checksum := 0

	appendBand := func(coeffs [6]int) {
		band, sum := bandBytes(coeffs)
		copy(packet[offset:], band[:])
		checksum = (checksum + int(sum)) & 0xFF
		offset += 24
	}

	if eqType == 1 {
		for range 5 {
			appendBand(identity)
		}
	} else {
		for i, gain := range eqData {
			if offset+24 >= eqPacketSize {
				break
			}
			q := 3.0
			if i < len(defaultQ) {
				q = defaultQ[i]
			}
			freq := i * 1000
			switch {
			case freqs != nil && i < len(freqs):
				freq = freqs[i]
			case freqs == nil && i < len(defaultFreq):
				freq = defaultFreq[i]
			}
			appendBand(Coeff(float64(gain), q, freq))
		}
	}

	if offset+1+len(eqData)+2+2*len(freqs) > eqPacketSize-1 {
		return nil, errors.New("zr: EQ payload does not fit the 144-byte packet")
	}
	packet[offset] = byte(eqType)
	offset++
	copy(packet[offset:], eqData)
	offset += len(eqData)
	packet[offset] = 0x5A
	packet[offset+1] = 0x5A
	offset += 2
	checksum = (checksum + 0x5A + 0x5A) & 0xFF
	for _, b := range eqData {
		checksum = (checksum + int(b)) & 0xFF
	}
	for _, f := range freqs {
		lo := byte(f)
		hi := byte(f >> 8)
		packet[offset] = lo
		packet[offset+1] = hi
		offset += 2
		checksum = (checksum + int(lo) + int(hi)) & 0xFF
	}
	packet[eqPacketSize-1] = byte(checksum)
	return packet, nil
}

// ParseEQRead extracts the app-facing state from a 0x000B read: bytes
// 0x78..0x7D are [eqType, five signed dB*10 gains].
func ParseEQRead(value []byte) (eqType int, gains []float64, err error) {
	if len(value) < 0x7E {
		return 0, nil, errors.New("zr: EQ read shorter than 126 bytes")
	}
	eqType = int(value[0x78])
	gains = make([]float64, 5)
	for i := range 5 {
		gains[i] = float64(int8(value[0x79+i])) / 10
	}
	return eqType, gains, nil
}

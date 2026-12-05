package utils

import (
	"fmt"

	"github.com/hui1601/Quicky/internal/constant"
	"tinygo.org/x/bluetooth"
)

// VendorType identifies the chipset vendor of a QCY device.
type VendorType int

const (
	VendorUnknown VendorType = iota
	VendorStandard
	VendorJL     // Jieli (legacy RCSP)
	VendorJLNew  // Jieli (new custom-command tunneling)
	VendorZR     // Zhongke Ruike
	VendorBES    // BES/Bestechnic
	VendorWuqi   // Wuqi/SoundProtocol3936
	VendorAiroha // Airoha (not yet implemented)
	VendorXiaomi // Xiaomi (not yet implemented)
)

func (v VendorType) String() string {
	switch v {
	case VendorStandard:
		return "standard"
	case VendorJL:
		return "jl"
	case VendorJLNew:
		return "jl-new"
	case VendorZR:
		return "zr"
	case VendorBES:
		return "bes"
	case VendorWuqi:
		return "wuqi"
	case VendorAiroha:
		return "airoha"
	case VendorXiaomi:
		return "xiaomi"
	default:
		return "unknown"
	}
}

// DetectVendor identifies the vendor from a 16-bit vendor ID found in
// manufacturer advertisement data.
func DetectVendor(vendorId uint16) VendorType {
	// New JL: vendorId & 0x80F0 == 0x8070
	if (vendorId & 0x80F0) == 0x8070 {
		return VendorJLNew
	}
	// Legacy JL: high nibble of low byte == 0x70, or exact 0x200
	if (vendorId&0xF0) == 0x70 || vendorId == 0x200 {
		return VendorJL
	}
	// ZR: high nibble of low byte == 0x90
	if (vendorId & 0xF0) == 0x90 {
		return VendorZR
	}
	// BES: high nibble of low byte == 0xD0
	if (vendorId & 0xF0) == 0xD0 {
		return VendorBES
	}
	// Standard QCY devices fall through
	return VendorStandard
}

type AdvertisementInfo struct {
	VendorID        uint16
	ColorIndex      byte
	LeftBattery     byte
	RightBattery    byte
	BoxBattery      byte
	IsLeftCharging  bool
	IsRightCharging bool
	IsBoxCharging   bool
	ControlMAC      string
	OtherMAC        string
	// HideBoxBattery is set for models whose box slot is not a real case
	// battery (0xBC0 family, T11S 0x4D17); BoxBattery is then zero.
	HideBoxBattery bool
}

func GetDeviceType(advertise bluetooth.AdvertisementFields) DeviceType {
	manufacturerData := advertise.ManufacturerData
	if len(manufacturerData) == 0 {
		return DeviceTypeUnknown
	}
	for _, data := range manufacturerData {
		if data.CompanyID == constant.QCYCompanyID {
			return DeviceTypeQCY
		}
	}
	return DeviceTypeUnknown
}

// ParseManufacturerData parses QCY manufacturer data payload (company
// 0x521C). It mirrors AdvertisementParser.parsePayload:
//   - at least 20 bytes are required;
//   - charging flags are cleared when the level is outside 1..100;
//   - the box battery is hidden for the 0xBC0 family and T11S (0x4D17);
//   - MACs are read at fixed offsets and zero-padded when the payload is
//     shorter than 24 bytes (longer payloads are used as-is);
//   - a zero other-MAC falls back to the control MAC.
func ParseManufacturerData(data []byte) (*AdvertisementInfo, error) {
	if len(data) < 20 {
		return nil, fmt.Errorf("manufacturer data too short: got %d bytes, need at least 20", len(data))
	}

	info := &AdvertisementInfo{}

	info.VendorID = uint16(data[0])<<8 | uint16(data[1])
	info.ColorIndex = (data[3] & 0x18) >> 1

	info.LeftBattery = data[5] & 0x7F
	info.RightBattery = data[6] & 0x7F
	boxBattery := data[7] & 0x7F

	info.IsLeftCharging = data[5]&0x80 != 0 && info.LeftBattery >= 1 && info.LeftBattery <= 100
	info.IsRightCharging = data[6]&0x80 != 0 && info.RightBattery >= 1 && info.RightBattery <= 100

	hideBox := (info.VendorID&0xFF0) == 0xBC0 || info.VendorID == 0x4D17
	info.IsBoxCharging = data[7]&0x80 != 0 && !hideBox
	if hideBox {
		info.BoxBattery = 0
		info.HideBoxBattery = true
	} else {
		info.BoxBattery = boxBattery
	}

	info.ControlMAC = formatMAC(data, 12, 11, 13, 16, 15, 14)
	info.OtherMAC = formatMAC(data, 19, 18, 20, 23, 22, 21)
	if info.OtherMAC == "00:00:00:00:00:00" {
		info.OtherMAC = info.ControlMAC
	}

	return info, nil
}

// formatMAC renders the scrambled MAC byte layout, zero-padding offsets past
// the end of the payload (the original stages payloads in a 24-byte buffer).
func formatMAC(data []byte, offsets ...int) string {
	b := make([]byte, len(offsets))
	for i, offset := range offsets {
		if offset < len(data) {
			b[i] = data[offset]
		}
	}
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[0], b[1], b[2], b[3], b[4], b[5])
}

// DeviceType is retained for backward compatibility.
type DeviceType int

const (
	DeviceTypeUnknown DeviceType = iota
	DeviceTypeQCY
)

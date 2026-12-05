package gui

import (
	"encoding/hex"
	"fmt"
	"sort"

	quicky "github.com/hui1601/Quicky/lib"
)

// Connection/scan status values exposed by the JSON API.
const (
	StatusIdle          = "idle"
	StatusScanning      = "scanning"
	StatusConnecting    = "connecting"
	StatusConnected     = "connected"
	StatusDisconnecting = "disconnecting"
	StatusError         = "error"
)

// LogEntry is one line in the bounded event log.
type LogEntry struct {
	Time           string `json:"time"`
	Source         string `json:"source"`
	Type           string `json:"type"`
	CmdID          int    `json:"cmdId,omitempty"`
	Raw            string `json:"raw,omitempty"`
	Characteristic string `json:"characteristic,omitempty"`
	Parsed         string `json:"parsed,omitempty"`
	Message        string `json:"message,omitempty"`
	Error          string `json:"error,omitempty"`
}

// BatteryLevel is the level and charging state for one earbud or the case.
type BatteryLevel struct {
	Level    int  `json:"level"`
	Charging bool `json:"charging"`
}

// BatteryView is the three-part battery snapshot.
type BatteryView struct {
	Left  BatteryLevel `json:"left"`
	Right BatteryLevel `json:"right"`
	Case  BatteryLevel `json:"case"`
}

// VersionView is the firmware version snapshot.
type VersionView struct {
	Left  string `json:"left"`
	Right string `json:"right"`
}

// ProductInfo is the catalogue entry matched from advertisement data.
type ProductInfo struct {
	Title    string `json:"title"`
	SubTitle string `json:"subTitle,omitempty"`
	Category string `json:"category,omitempty"`
}

// DeviceInfo describes the currently connected (or connecting) device.
type DeviceInfo struct {
	Address         string `json:"address"`
	Name            string `json:"name"`
	Vendor          string `json:"vendor"`
	Model           string `json:"model"`
	ProductSubtitle string `json:"productSubtitle,omitempty"`
	Category        string `json:"category,omitempty"`
}

// ScanDevice is one deduplicated scan result.
type ScanDevice struct {
	Address         string       `json:"address"`
	Name            string       `json:"name"`
	Vendor          string       `json:"vendor"`
	Model           string       `json:"model"`
	ProductSubtitle string       `json:"productSubtitle,omitempty"`
	Category        string       `json:"category,omitempty"`
	VendorID        uint16       `json:"vendorId,omitempty"`
	RSSI            int          `json:"rssi"`
	Battery         *BatteryView `json:"battery,omitempty"`
	LastSeen        string       `json:"lastSeen"`
}

// State is the full snapshot returned by GET /api/state.
type State struct {
	Status     string       `json:"status"`
	Scanning   bool         `json:"scanning"`
	Connected  bool         `json:"connected"`
	Connecting bool         `json:"connecting"`
	Device     *DeviceInfo  `json:"device,omitempty"`
	Product    *ProductInfo `json:"product,omitempty"`
	Battery    *BatteryView `json:"battery,omitempty"`
	Version    *VersionView `json:"version,omitempty"`
	Events     []LogEntry   `json:"events"`
	LastError  string       `json:"lastError,omitempty"`
}

// ScanResults is the payload returned by GET /api/scan/results.
type ScanResults struct {
	Scanning bool         `json:"scanning"`
	Devices  []ScanDevice `json:"devices"`
}

func batteryView(b quicky.Battery) *BatteryView {
	return &BatteryView{
		Left:  BatteryLevel{Level: int(b.Left.Level), Charging: b.Left.Charging},
		Right: BatteryLevel{Level: int(b.Right.Level), Charging: b.Right.Charging},
		Case:  BatteryLevel{Level: int(b.Case.Level), Charging: b.Case.Charging},
	}
}

func versionView(v quicky.Version) *VersionView {
	return &VersionView{Left: v.Left, Right: v.Right}
}

func scanDeviceFromResult(r quicky.ScanResult) ScanDevice {
	d := ScanDevice{
		Address:  r.Address.String(),
		Name:     r.Name,
		Vendor:   r.Vendor.String(),
		RSSI:     int(r.RSSI),
		LastSeen: nowStamp(),
	}
	if ad := r.Advertisement; ad != nil {
		d.VendorID = ad.VendorID
		d.Battery = &BatteryView{
			Left:  BatteryLevel{Level: int(ad.LeftBattery), Charging: ad.IsLeftCharging},
			Right: BatteryLevel{Level: int(ad.RightBattery), Charging: ad.IsRightCharging},
			Case:  BatteryLevel{Level: int(ad.BoxBattery), Charging: ad.IsBoxCharging},
		}
	}
	if p, ok := r.GetProductInfo(); ok && p != nil {
		d.Model = p.Title
		d.ProductSubtitle = p.SubTitle
		d.Category = p.Category
	}
	return d
}

func eventLogEntry(event quicky.Event) LogEntry {
	if event.Type == quicky.EventDisconnected {
		return LogEntry{Source: "app", Type: "connection", Message: "disconnected"}
	}
	entry := LogEntry{
		Source:         "device",
		Type:           eventTypeLabel(event.Type),
		CmdID:          int(event.CmdID),
		Raw:            hex.EncodeToString(event.Raw),
		Characteristic: event.Characteristic,
	}
	if event.Parsed != nil {
		entry.Parsed = fmt.Sprintf("%v", event.Parsed)
	}
	if event.Error != nil {
		entry.Error = event.Error.Error()
	}
	return entry
}

func eventTypeLabel(t quicky.EventType) string {
	switch t {
	case quicky.EventRawNotification:
		return "raw-notification"
	case quicky.EventUnsupported:
		return "unsupported"
	case quicky.EventEQCharacteristic:
		return "eq-characteristic"
	default:
		return fmt.Sprintf("0x%02X", byte(t))
	}
}

func sortedScanDevices(m map[string]ScanDevice) []ScanDevice {
	out := make([]ScanDevice, 0, len(m))
	for _, d := range m {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].RSSI != out[j].RSSI {
			return out[i].RSSI > out[j].RSSI
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Address < out[j].Address
	})
	return out
}

package discovery

import (
	"github.com/hui1601/Quicky/internal/constant"
	"github.com/hui1601/Quicky/internal/utils"
	"tinygo.org/x/bluetooth"
)

type ScanResult struct {
	Address       bluetooth.Address
	RSSI          int16
	Name          string
	Advertisement *utils.AdvertisementInfo
	Vendor        utils.VendorType
}

type Scanner struct {
	adapter *bluetooth.Adapter
}

func NewScanner(adapter *bluetooth.Adapter) *Scanner {
	return &Scanner{adapter: adapter}
}

// Scan reports QCY advertisements (company 0x521C). Results are deduplicated
// by address plus advertisement payload: BlueZ replays the same cached
// PropertiesChanged value repeatedly, and the app's UI also updates by
// address instead of appending duplicates. A changed payload (battery, state)
// is still delivered.
//
// Company 0x05D6 (QCY watches) is deliberately ignored: the reference app
// routes watches away from earbud parsing, so parsing them with the earbud
// layout would fabricate fields.
func (s *Scanner) Scan(callback func(ScanResult)) error {
	if err := s.adapter.Enable(); err != nil {
		return err
	}
	seen := make(map[string]string)
	return s.adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		for _, mfr := range result.ManufacturerData() {
			if mfr.CompanyID != constant.QCYCompanyID {
				continue
			}
			info, err := utils.ParseManufacturerData(mfr.Data)
			if err != nil {
				continue
			}
			fingerprint := result.LocalName() + "|" + string(mfr.Data)
			address := result.Address.String()
			if previous, ok := seen[address]; ok && previous == fingerprint {
				return
			}
			seen[address] = fingerprint
			callback(ScanResult{
				Address:       result.Address,
				RSSI:          result.RSSI,
				Name:          result.LocalName(),
				Advertisement: info,
				Vendor:        utils.DetectVendor(info.VendorID),
			})
			return
		}
	})
}

func (s *Scanner) StopScan() error {
	return s.adapter.StopScan()
}

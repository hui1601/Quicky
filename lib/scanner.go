package quicky

import (
	"github.com/hui1601/Quicky/internal/discovery"
	"github.com/hui1601/Quicky/internal/product"
	"github.com/hui1601/Quicky/internal/utils"
	"tinygo.org/x/bluetooth"
)

type VendorType = utils.VendorType

type AdvertisementInfo = utils.AdvertisementInfo
type Product = product.Product

const (
	VendorUnknown  = utils.VendorUnknown
	VendorStandard = utils.VendorStandard
	VendorJL       = utils.VendorJL
	VendorJLNew    = utils.VendorJLNew
	VendorZR       = utils.VendorZR
	VendorBES      = utils.VendorBES
	VendorWuqi     = utils.VendorWuqi
	VendorAiroha   = utils.VendorAiroha
	VendorXiaomi   = utils.VendorXiaomi
)

// ScanResult exposes the stable advertisement fields the app uses:
// BLE address, control MAC, other-bud MAC, vendor dialect and the catalog
// product. Address is kept for source compatibility.
type ScanResult struct {
	Address       bluetooth.Address
	BLEAddress    string
	RSSI          int16
	Name          string
	Advertisement *AdvertisementInfo
	Vendor        VendorType
	VendorID      uint16
	ControlMAC    string
	OtherMAC      string
	Product       *Product
}

func (r ScanResult) GetProductInfo() (*Product, bool) {
	if r.Product != nil {
		return r.Product, true
	}
	if r.Advertisement == nil {
		return nil, false
	}
	return product.Lookup(r.Advertisement.VendorID)
}

type Scanner struct {
	s *discovery.Scanner
}

func NewScanner() *Scanner {
	return &Scanner{s: discovery.NewScanner(bluetooth.DefaultAdapter)}
}

func NewScannerWithAdapter(adapter *bluetooth.Adapter) *Scanner {
	return &Scanner{s: discovery.NewScanner(adapter)}
}

// MustEnable ensures the Bluetooth adapter is enabled before scanning.
// Call this before using NewScanner() if your system requires explicit enablement.
func MustEnable() error {
	return bluetooth.DefaultAdapter.Enable()
}

func (s *Scanner) Scan(callback func(ScanResult)) error {
	return s.s.Scan(func(result discovery.ScanResult) {
		vendor := result.Vendor
		if vendor == utils.VendorUnknown {
			vendor = utils.VendorStandard
		}
		out := ScanResult{
			Address:       result.Address,
			BLEAddress:    result.Address.String(),
			RSSI:          result.RSSI,
			Name:          result.Name,
			Advertisement: result.Advertisement,
			Vendor:        vendor,
		}
		if result.Advertisement != nil {
			out.VendorID = result.Advertisement.VendorID
			out.ControlMAC = result.Advertisement.ControlMAC
			out.OtherMAC = result.Advertisement.OtherMAC
			if p, ok := product.Lookup(out.VendorID); ok {
				out.Product = p
			}
		}
		callback(out)
	})
}

func (s *Scanner) StopScan() error {
	return s.s.StopScan()
}

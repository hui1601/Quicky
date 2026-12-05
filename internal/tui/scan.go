package tui

import (
	"sort"

	quicky "github.com/hui1601/Quicky/lib"
)

// scanEntry is one deduplicated advertisement plus the original scan result
// needed for NewFromScan.
type scanEntry struct {
	Address    string
	Name       string
	Model      string
	Vendor     string
	VendorID   uint16
	RSSI       int16
	Battery    batteryView
	HasBattery bool
	Result     quicky.ScanResult
}

func (e scanEntry) displayName() string {
	if e.Name != "" {
		return e.Name
	}
	if e.Model != "" {
		return e.Model
	}
	return unknownValue
}

// scanState owns the advertising list and its cursor.
type scanState struct {
	Entries  []scanEntry
	Selected int
	Scanning bool
}

func (s *scanState) selectedEntry() (scanEntry, bool) {
	if s.Selected < 0 || s.Selected >= len(s.Entries) {
		return scanEntry{}, false
	}
	return s.Entries[s.Selected], true
}

func (s *scanState) currentAddress() string {
	entry, ok := s.selectedEntry()
	if !ok {
		return ""
	}
	return entry.Address
}

func (s *scanState) selectAddress(address string) {
	if address == "" {
		return
	}
	for i, entry := range s.Entries {
		if entry.Address == address {
			s.Selected = i
			return
		}
	}
}

func (s *scanState) upsert(entry scanEntry) {
	if entry.Address == "" {
		return
	}
	selected := s.currentAddress()
	replaced := false
	for i, existing := range s.Entries {
		if existing.Address != entry.Address {
			continue
		}
		s.Entries[i] = mergeScanEntry(entry, existing)
		replaced = true
		break
	}
	if !replaced {
		s.Entries = append(s.Entries, entry)
	}
	sortScanEntries(s.Entries)
	if selected == "" {
		s.clamp()
		return
	}
	s.selectAddress(selected)
	s.clamp()
}

func mergeScanEntry(current, previous scanEntry) scanEntry {
	if current.Name == "" {
		current.Name = previous.Name
	}
	if current.Model == "" {
		current.Model = previous.Model
	}
	if !current.HasBattery {
		current.Battery = previous.Battery
		current.HasBattery = previous.HasBattery
	}
	return current
}

func (s *scanState) move(delta int) {
	s.Selected += delta
	s.clamp()
}

func (s *scanState) clamp() {
	if len(s.Entries) == 0 {
		s.Selected = 0
		return
	}
	if s.Selected < 0 {
		s.Selected = 0
	}
	if s.Selected >= len(s.Entries) {
		s.Selected = len(s.Entries) - 1
	}
}

func (s *scanState) reset() {
	s.Entries = nil
	s.Selected = 0
}

// scanEntryFromResult maps one library scan result into the UI record.
func scanEntryFromResult(result quicky.ScanResult) scanEntry {
	address := result.BLEAddress
	if address == "" {
		address = result.Address.String()
	}
	entry := scanEntry{
		Address:  address,
		Name:     result.Name,
		Vendor:   result.Vendor.String(),
		VendorID: result.VendorID,
		RSSI:     result.RSSI,
		Result:   result,
	}
	if product, ok := result.GetProductInfo(); ok && product != nil {
		entry.Model = product.Title
	}
	entry.Battery, entry.HasBattery = batteryFromAdvertisement(result.Advertisement)
	return entry
}

func sortScanEntries(entries []scanEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].RSSI != entries[j].RSSI {
			return entries[i].RSSI > entries[j].RSSI
		}
		if entries[i].Name != entries[j].Name {
			return entries[i].Name < entries[j].Name
		}
		return entries[i].Address < entries[j].Address
	})
}

func batteryFromAdvertisement(ad *quicky.AdvertisementInfo) (batteryView, bool) {
	if ad == nil {
		return batteryView{}, false
	}
	caseCell := batteryCell{Level: int(ad.BoxBattery), Charging: ad.IsBoxCharging, Known: true}
	if ad.HideBoxBattery {
		caseCell = batteryCell{}
	}
	return batteryView{
		Left:  batteryCell{Level: int(ad.LeftBattery), Charging: ad.IsLeftCharging, Known: true},
		Right: batteryCell{Level: int(ad.RightBattery), Charging: ad.IsRightCharging, Known: true},
		Case:  caseCell,
	}, true
}

package tui

import (
	"fmt"
	"strings"

	quicky "github.com/hui1601/Quicky/lib"
)

// ParseVendor maps the --vendor flag to a library dialect. "auto" lets a
// scanned advertisement choose the dialect and falls back to the standard
// protocol for an explicit --device.
func ParseVendor(name string) (quicky.VendorType, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "auto", "default":
		return quicky.VendorStandard, nil
	case "standard", "qcy", "unknown":
		return quicky.VendorStandard, nil
	case "jl", "jieli":
		return quicky.VendorJL, nil
	case "jl-new", "jlnew", "jieli-new":
		return quicky.VendorJLNew, nil
	case "zr", "zhongke":
		return quicky.VendorZR, nil
	case "bes":
		return quicky.VendorBES, nil
	case "wuqi":
		return quicky.VendorWuqi, nil
	default:
		return quicky.VendorUnknown, fmt.Errorf("unknown vendor %q", name)
	}
}

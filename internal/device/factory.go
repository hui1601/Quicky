package device

import (
	"github.com/hui1601/Quicky/internal/utils"
)

// NewClient creates a device client for the given MAC address and vendor type.
// For backward compatibility, if vendor is VendorUnknown it defaults to Standard.
func NewClient(mac string, vendor utils.VendorType) (Client, error) {
	switch vendor {
	case utils.VendorJL:
		// Old-JL (vendorId & 0xF0 == 0x70 or 0x200) uses ADV opcodes.
		return NewJLClientWithDialect(mac, JLDialectAdv)
	case utils.VendorJLNew:
		return NewJLClientWithDialect(mac, JLDialectTunnel)
	case utils.VendorZR:
		return NewZRClient(mac)
	case utils.VendorWuqi:
		return NewWuqiClient(mac)
	case utils.VendorBES:
		// BES devices use the standard QCY protocol for normal operations;
		// H4 EQ specifics live in the command codec.
		return NewStandardClient(mac)
	case utils.VendorStandard, utils.VendorUnknown:
		fallthrough
	default:
		return NewStandardClient(mac)
	}
}

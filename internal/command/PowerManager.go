package command

// NewPowerManagerCommand sets the auto power-off timer (minutes, 16-bit LE).
// The app always sends two trailing reserved zero bytes.
func NewPowerManagerCommand(minutes uint16) *Command {
	return NewCommand(0x14, []byte{byte(minutes), byte(minutes >> 8), 0x00, 0x00})
}

// NewBookingRebootCommand is the legacy form that also carries the current
// elapsed time. Prefer NewPowerManagerCommand for the app-equivalent write.
func NewBookingRebootCommand(reserveTime int32, currentTime int32) *Command {
	return NewCommand(0x14, []byte{
		byte(reserveTime & 0xff), byte((reserveTime >> 8) & 0xff),
		byte(currentTime & 0xff), byte((currentTime >> 8) & 0xff),
	})
}

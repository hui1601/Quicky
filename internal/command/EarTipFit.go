package command

// NewEarTipFitStartCommand starts the ear-tip fit (compactness) test.
// QCYConnectManager.setCompactnessEnable sends three identical bytes, 1 =
// start, 0 = stop; the library's two-byte [left?1:2, right?1:2] form is not
// what the app writes.
func NewEarTipFitStartCommand() *Command {
	return NewCommand(0x11, []byte{0x01, 0x01, 0x01})
}

// NewEarTipFitStopCommand stops the ear-tip fit test.
func NewEarTipFitStopCommand() *Command {
	return NewCommand(0x11, []byte{0x00, 0x00, 0x00})
}

package tui

import (
	quicky "github.com/hui1601/Quicky/lib"
)

// Messages produced by the session pump.
type (
	scanFoundMsg struct {
		result quicky.ScanResult
	}
	scanDoneMsg struct {
		err error
	}
	scanStartFailedMsg struct {
		err error
	}
	deviceEventMsg struct {
		event quicky.Event
	}
	remoteDisconnectedMsg struct {
		reason string
	}
)

// Messages produced by one-shot commands.
type (
	connectedMsg struct {
		target connectTarget
		vendor quicky.VendorType
	}
	connectFailedMsg struct {
		target connectTarget
		err    error
	}
	disconnectedMsg struct {
		err error
	}
	actionDoneMsg struct {
		mutation mutation
		err      error
	}
	batteryReadMsg struct {
		battery quicky.Battery
		err     error
	}
	versionReadMsg struct {
		version quicky.Version
		err     error
	}
	stateReadMsg struct {
		label string
		raw   []byte
		err   error
	}
	eqReadMsg struct {
		gains []int
		err   error
	}
)

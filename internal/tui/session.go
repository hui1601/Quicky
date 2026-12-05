package tui

import (
	"context"
	"errors"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	quicky "github.com/hui1601/Quicky/lib"
)

const (
	defaultConnectTimeout = 25 * time.Second
	updateBuffer          = 512
	disconnectPollEvery   = time.Second
)

var errNotConnected = errors.New("no device connected")

// connectTarget selects how to open a client. A scan result preserves the
// control/other MAC split that NewFromScan understands.
type connectTarget struct {
	address string
	vendor  quicky.VendorType
	result  *quicky.ScanResult
}

func (t connectTarget) displayAddress() string {
	if t.address != "" {
		return t.address
	}
	if t.result != nil {
		return t.result.BLEAddress
	}
	return ""
}

// Session owns the BLE scanner and client. Every blocking BLE call is made
// from a tea.Cmd goroutine; the event pump is the only long-lived goroutine.
type Session struct {
	connectTimeout time.Duration
	updates        chan tea.Msg
	done           chan struct{}
	closeOnce      sync.Once

	opMu sync.Mutex

	mu             sync.Mutex
	scanner        *quicky.Scanner
	scanGeneration int
	scanning       bool
	client         *quicky.Client
	connectionID   int
	pumpStop       chan struct{}
	cancelConnect  context.CancelFunc
	connecting     bool
}

// NewSession builds an idle session with a bounded update queue.
func NewSession(connectTimeout time.Duration) *Session {
	if connectTimeout <= 0 {
		connectTimeout = defaultConnectTimeout
	}
	return &Session{
		connectTimeout: connectTimeout,
		updates:        make(chan tea.Msg, updateBuffer),
		done:           make(chan struct{}),
	}
}

// Updates is drained one message at a time by the UI command pump.
func (s *Session) Updates() <-chan tea.Msg {
	return s.updates
}

// Done closes when the session shuts down.
func (s *Session) Done() <-chan struct{} {
	return s.done
}

func (s *Session) emit(msg tea.Msg) {
	if msg == nil {
		return
	}
	select {
	case s.updates <- msg:
	case <-s.done:
	}
}

// StartScan begins an asynchronous adapter scan. It returns once the scan
// goroutine is launched, not when the adapter stops.
func (s *Session) StartScan() error {
	s.mu.Lock()
	if s.scanning {
		s.mu.Unlock()
		return nil
	}
	if s.client != nil {
		s.mu.Unlock()
		return errors.New("disconnect the device before scanning")
	}
	if s.connecting {
		s.mu.Unlock()
		return errors.New("a connection attempt is in progress")
	}
	select {
	case <-s.done:
		s.mu.Unlock()
		return errors.New("session is shutting down")
	default:
	}
	scanner := quicky.NewScanner()
	s.scanGeneration++
	generation := s.scanGeneration
	s.scanner = scanner
	s.scanning = true
	s.mu.Unlock()

	go s.scanLoop(generation, scanner)
	return nil
}

func (s *Session) scanLoop(generation int, scanner *quicky.Scanner) {
	err := scanner.Scan(func(result quicky.ScanResult) {
		s.mu.Lock()
		active := s.scanning && s.scanGeneration == generation
		s.mu.Unlock()
		if !active {
			return
		}
		s.emit(scanFoundMsg{result: result})
	})

	s.mu.Lock()
	current := s.scanning && s.scanGeneration == generation
	if current {
		s.scanning = false
		s.scanner = nil
	}
	s.mu.Unlock()
	if current {
		s.emit(scanDoneMsg{err: err})
	}
}

// StopScan clears scan state and asks the adapter to stop. The adapter call
// may block briefly, so callers run it from a command goroutine.
func (s *Session) StopScan() {
	s.mu.Lock()
	scanner := s.scanner
	s.scanner = nil
	s.scanning = false
	s.scanGeneration++
	s.mu.Unlock()
	if scanner != nil {
		_ = scanner.StopScan()
	}
}

// Connect opens a client, connects with the configured timeout, and starts
// the event pump. The returned vendor reflects any WuQi fallback.
func (s *Session) Connect(target connectTarget) (quicky.VendorType, error) {
	s.StopScan()

	s.mu.Lock()
	if s.connecting || s.client != nil {
		s.mu.Unlock()
		return quicky.VendorUnknown, errors.New("a connection is already active")
	}
	s.connecting = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.connecting = false
		s.mu.Unlock()
	}()

	s.opMu.Lock()
	defer s.opMu.Unlock()

	var (
		client *quicky.Client
		err    error
	)
	if target.result != nil {
		client, err = quicky.NewFromScan(*target.result)
	} else {
		client, err = quicky.NewWithVendor(target.address, target.vendor)
	}
	if err != nil {
		return quicky.VendorUnknown, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.connectTimeout)
	defer cancel()
	s.mu.Lock()
	if s.isClosedLocked() {
		s.mu.Unlock()
		return quicky.VendorUnknown, errors.New("session is shutting down")
	}
	s.cancelConnect = cancel
	s.mu.Unlock()

	if err := client.Connect(ctx); err != nil {
		_ = client.Disconnect()
		s.clearConnectCancel()
		return quicky.VendorUnknown, err
	}
	vendor := client.Vendor()

	s.mu.Lock()
	s.clearConnectCancelLocked()
	if s.isClosedLocked() {
		s.mu.Unlock()
		_ = client.Disconnect()
		return vendor, errors.New("session is shutting down")
	}
	if s.pumpStop != nil {
		close(s.pumpStop)
	}
	s.connectionID++
	connectionID := s.connectionID
	stop := make(chan struct{})
	s.pumpStop = stop
	s.client = client
	s.mu.Unlock()

	go s.pumpEvents(connectionID, client, stop)
	return vendor, nil
}

func (s *Session) clearConnectCancel() {
	s.mu.Lock()
	s.clearConnectCancelLocked()
	s.mu.Unlock()
}

// clearConnectCancelLocked drops the cancel of the attempt that just ended.
// Connect is serialized by opMu, so no newer attempt can own it.
func (s *Session) clearConnectCancelLocked() {
	s.cancelConnect = nil
}

func (s *Session) isClosedLocked() bool {
	select {
	case <-s.done:
		return true
	default:
		return false
	}
}

func (s *Session) pumpEvents(connectionID int, client *quicky.Client, stop <-chan struct{}) {
	events := client.Events()
	ticker := time.NewTicker(disconnectPollEvery)
	defer ticker.Stop()

	for {
		select {
		case event, ok := <-events:
			if !ok {
				s.dropClient(connectionID, client, "event stream closed")
				return
			}
			if event.Type == quicky.EventDisconnected {
				s.emit(deviceEventMsg{event: event})
				s.dropClient(connectionID, client, "device disconnected")
				return
			}
			s.emit(deviceEventMsg{event: event})
		case <-ticker.C:
			if !client.Connected() {
				s.dropClient(connectionID, client, "device disconnected")
				return
			}
		case <-stop:
			return
		case <-s.done:
			return
		}
	}
}

// dropClient clears the session only if this pump still owns the client.
func (s *Session) dropClient(connectionID int, client *quicky.Client, reason string) {
	s.mu.Lock()
	if s.client != client || s.connectionID != connectionID {
		s.mu.Unlock()
		return
	}
	s.client = nil
	s.connectionID++
	if s.pumpStop != nil {
		close(s.pumpStop)
		s.pumpStop = nil
	}
	s.mu.Unlock()
	s.emit(remoteDisconnectedMsg{reason: reason})
}

// Disconnect tears down the current client. It is a no-op when idle.
func (s *Session) Disconnect() error {
	s.mu.Lock()
	client := s.client
	s.client = nil
	s.connectionID++
	if s.pumpStop != nil {
		close(s.pumpStop)
		s.pumpStop = nil
	}
	s.mu.Unlock()
	if client == nil {
		return nil
	}

	s.opMu.Lock()
	defer s.opMu.Unlock()
	return client.Disconnect()
}

// Apply runs one BLE operation against the current client, serialized with
// connect/disconnect and other operations.
func (s *Session) Apply(operation func(*quicky.Client) error) error {
	s.mu.Lock()
	client := s.client
	s.mu.Unlock()
	if client == nil {
		return errNotConnected
	}

	s.opMu.Lock()
	defer s.opMu.Unlock()

	s.mu.Lock()
	current := s.client == client
	s.mu.Unlock()
	if !current {
		return errNotConnected
	}
	return operation(client)
}

// Close cancels pending work, disconnects, and releases the event pump.
func (s *Session) Close() {
	s.closeOnce.Do(func() {
		close(s.done)

		s.mu.Lock()
		cancel := s.cancelConnect
		s.cancelConnect = nil
		s.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		s.StopScan()

		s.mu.Lock()
		client := s.client
		s.client = nil
		s.connectionID++
		if s.pumpStop != nil {
			close(s.pumpStop)
			s.pumpStop = nil
		}
		s.mu.Unlock()
		if client == nil {
			return
		}
		s.opMu.Lock()
		_ = client.Disconnect()
		s.opMu.Unlock()
	})
}

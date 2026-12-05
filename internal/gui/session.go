package gui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

const (
	connectTimeout     = 25 * time.Second
	scanNotifyInterval = 400 * time.Millisecond
	eventLogCapacity   = 200
	subscriberBuffer   = 8
	maxAddressLength   = 64
)

// Session owns the BLE scanner/client and all GUI-visible state. stateMu guards
// the snapshot; bleMu serializes blocking adapter operations. BLE work runs
// off HTTP handler goroutines.
type Session struct {
	stateMu sync.Mutex
	bleMu   sync.Mutex

	defaultVendor quicky.VendorType
	closed        bool
	done          chan struct{}

	status     string
	scanning   bool
	connecting bool
	connected  bool
	lastError  string

	scanner        *quicky.Scanner
	scanSequence   int
	scanResults    map[string]ScanDevice
	lastScanNotify time.Time

	client        *quicky.Client
	connectionID  int
	operationID   int
	cancelConnect context.CancelFunc
	device        *DeviceInfo
	battery       *BatteryView
	version       *VersionView

	eventLog    *EventLog
	subscribers map[chan []byte]struct{}
}

// NewSession creates a session with a bounded event log.
func NewSession(defaultVendor quicky.VendorType) *Session {
	if defaultVendor == quicky.VendorUnknown {
		defaultVendor = quicky.VendorStandard
	}
	return &Session{
		defaultVendor: defaultVendor,
		done:          make(chan struct{}),
		status:        StatusIdle,
		scanResults:   make(map[string]ScanDevice),
		eventLog:      NewEventLog(eventLogCapacity),
		subscribers:   make(map[chan []byte]struct{}),
	}
}

// State returns a consistent snapshot of all GUI-visible state.
func (s *Session) State() State {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return s.snapshotLocked()
}

func (s *Session) snapshotLocked() State {
	state := State{
		Status:     s.status,
		Scanning:   s.scanning,
		Connected:  s.connected,
		Connecting: s.connecting,
		LastError:  s.lastError,
	}
	if state.Status == "" {
		state.Status = StatusIdle
	}
	if s.device != nil {
		device := *s.device
		state.Device = &device
		if device.Model != "" || device.ProductSubtitle != "" || device.Category != "" {
			state.Product = &ProductInfo{
				Title:    device.Model,
				SubTitle: device.ProductSubtitle,
				Category: device.Category,
			}
		}
	}
	if s.battery != nil {
		battery := *s.battery
		state.Battery = &battery
	}
	if s.version != nil {
		version := *s.version
		state.Version = &version
	}
	state.Events = s.eventLog.Snapshot()
	if state.Events == nil {
		state.Events = []LogEntry{}
	}
	return state
}

// ScanResults returns deduplicated devices ordered by RSSI.
func (s *Session) ScanResults() ScanResults {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return ScanResults{
		Scanning: s.scanning,
		Devices:  sortedScanDevices(s.scanResults),
	}
}

// Done is closed when the session shuts down, so streaming handlers can exit.
func (s *Session) Done() <-chan struct{} {
	return s.done
}

// Subscribe registers an SSE subscriber. The returned channel is never closed;
// call cancel to unregister it.
func (s *Session) Subscribe() (<-chan []byte, func()) {
	updates := make(chan []byte, subscriberBuffer)
	s.stateMu.Lock()
	if s.closed {
		s.stateMu.Unlock()
		return updates, func() {}
	}
	s.subscribers[updates] = struct{}{}
	s.stateMu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			s.stateMu.Lock()
			delete(s.subscribers, updates)
			s.stateMu.Unlock()
		})
	}
	return updates, cancel
}

// broadcast offers the current snapshot to every subscriber, dropping updates
// for subscribers whose buffer is full.
func (s *Session) broadcast() {
	data, err := marshalState(s.State())
	if err != nil {
		return
	}
	s.stateMu.Lock()
	targets := make([]chan []byte, 0, len(s.subscribers))
	for updates := range s.subscribers {
		targets = append(targets, updates)
	}
	s.stateMu.Unlock()

	for _, updates := range targets {
		select {
		case updates <- data:
		default:
		}
	}
}

// StartScan starts a BLE scan. It is idempotent while a scan is active.
func (s *Session) StartScan() error {
	s.stateMu.Lock()
	if s.closed {
		s.stateMu.Unlock()
		return ErrShuttingDown
	}
	if s.scanning {
		s.stateMu.Unlock()
		return nil
	}
	if s.connecting {
		s.stateMu.Unlock()
		return ErrConnecting
	}
	s.scanSequence++
	sequence := s.scanSequence
	s.scanning = true
	s.status = StatusScanning
	s.lastError = ""
	s.scanResults = make(map[string]ScanDevice)
	s.scanner = quicky.NewScanner()
	scanner := s.scanner
	s.stateMu.Unlock()

	s.broadcast()
	go s.scanLoop(sequence, scanner)
	return nil
}

func (s *Session) scanLoop(sequence int, scanner *quicky.Scanner) {
	err := scanner.Scan(func(result quicky.ScanResult) {
		s.addScanResult(sequence, result)
	})

	s.stateMu.Lock()
	if s.scanSequence != sequence || !s.scanning {
		s.stateMu.Unlock()
		return
	}
	s.scanning = false
	s.scanner = nil
	if err != nil {
		s.lastError = "scan failed: " + err.Error()
		s.eventLog.Add(LogEntry{Source: "app", Type: "error", Message: s.lastError})
		if s.connected {
			s.status = StatusConnected
		} else {
			s.status = StatusError
		}
	} else if s.connected {
		s.status = StatusConnected
	} else {
		s.status = StatusIdle
	}
	s.stateMu.Unlock()
	s.broadcast()
}

func (s *Session) addScanResult(sequence int, result quicky.ScanResult) {
	device := scanDeviceFromResult(result)
	if device.Address == "" {
		return
	}

	s.stateMu.Lock()
	if s.scanSequence != sequence || !s.scanning {
		s.stateMu.Unlock()
		return
	}
	previous, exists := s.scanResults[device.Address]
	if exists {
		device = mergeScanDevice(device, previous)
	}
	s.scanResults[device.Address] = device
	notify := !exists || time.Since(s.lastScanNotify) >= scanNotifyInterval
	if notify {
		s.lastScanNotify = time.Now()
	}
	s.stateMu.Unlock()

	if notify {
		s.broadcast()
	}
}

func mergeScanDevice(current, previous ScanDevice) ScanDevice {
	if current.Name == "" {
		current.Name = previous.Name
	}
	if current.Model == "" {
		current.Model = previous.Model
		current.ProductSubtitle = previous.ProductSubtitle
		current.Category = previous.Category
	}
	if current.Battery == nil {
		current.Battery = previous.Battery
	}
	return current
}

// detachScanLocked clears scan state and returns the scanner to stop.
func (s *Session) detachScanLocked() *quicky.Scanner {
	if !s.scanning {
		return nil
	}
	scanner := s.scanner
	s.scanner = nil
	s.scanning = false
	s.scanSequence++
	switch {
	case s.connecting:
		s.status = StatusConnecting
	case s.connected:
		s.status = StatusConnected
	default:
		s.status = StatusIdle
	}
	return scanner
}

// StopScan stops an active scan and waits for the adapter call to return.
func (s *Session) StopScan() {
	s.stateMu.Lock()
	scanner := s.detachScanLocked()
	s.stateMu.Unlock()

	if scanner != nil {
		_ = scanner.StopScan()
	}
	s.broadcast()
}

// StopScanAsync clears scan state immediately and stops the adapter in the
// background, so HTTP handlers never block on BLE calls.
func (s *Session) StopScanAsync() {
	s.stateMu.Lock()
	scanner := s.detachScanLocked()
	s.stateMu.Unlock()

	s.broadcast()
	if scanner != nil {
		go func() {
			_ = scanner.StopScan()
		}()
	}
}

// Connect starts an asynchronous connection attempt. Validation errors are
// returned synchronously; BLE failures land in the state's LastError.
func (s *Session) Connect(address, vendorName string) error {
	address, vendor, err := s.resolveTarget(address, vendorName)
	if err != nil {
		return err
	}

	s.stateMu.Lock()
	if err := s.canConnectLocked(); err != nil {
		s.stateMu.Unlock()
		return err
	}
	operationID, ctx, cancel := s.beginConnectLocked(address, vendor)
	s.stateMu.Unlock()

	s.broadcast()
	go s.connectLoop(ctx, cancel, operationID, address, vendor)
	return nil
}

func (s *Session) resolveTarget(address, vendorName string) (string, quicky.VendorType, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", quicky.VendorUnknown, ErrAddressRequired
	}
	if len(address) > maxAddressLength {
		return "", quicky.VendorUnknown, ErrAddressTooLong
	}

	s.stateMu.Lock()
	defaultVendor, closed := s.defaultVendor, s.closed
	s.stateMu.Unlock()
	if closed {
		return "", quicky.VendorUnknown, ErrShuttingDown
	}
	vendor, err := ParseVendor(vendorName, defaultVendor)
	if err != nil {
		return "", quicky.VendorUnknown, err
	}
	return address, vendor, nil
}

func (s *Session) canConnectLocked() error {
	switch {
	case s.closed:
		return ErrShuttingDown
	case s.connecting:
		return ErrConnectBusy
	case s.connected:
		return ErrAlreadyConnected
	default:
		return nil
	}
}

func (s *Session) beginConnectLocked(address string, vendor quicky.VendorType) (int, context.Context, context.CancelFunc) {
	s.operationID++
	operationID := s.operationID
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	s.cancelConnect = cancel
	s.connecting = true
	s.status = StatusConnecting
	s.lastError = ""
	s.device = deviceInfoFor(address, vendor, s.scanResults[address])
	s.eventLog.Add(LogEntry{
		Source:  "app",
		Type:    "connection",
		Message: fmt.Sprintf("connecting to %s (%s)", address, vendor.String()),
	})
	return operationID, ctx, cancel
}

func deviceInfoFor(address string, vendor quicky.VendorType, scanned ScanDevice) *DeviceInfo {
	return &DeviceInfo{
		Address:         address,
		Name:            scanned.Name,
		Vendor:          vendor.String(),
		Model:           scanned.Model,
		ProductSubtitle: scanned.ProductSubtitle,
		Category:        scanned.Category,
	}
}

func (s *Session) connectLoop(ctx context.Context, cancel context.CancelFunc, operationID int, address string, vendor quicky.VendorType) {
	defer cancel()

	// Scanning and connecting at the same time is unreliable on BlueZ. Stop
	// any scan here, off the HTTP handler goroutine.
	s.StopScan()

	s.bleMu.Lock()
	client, err := quicky.NewWithVendor(address, vendor)
	if err == nil {
		err = client.Connect(ctx)
	}
	if err != nil {
		s.bleMu.Unlock()
		s.failConnect(operationID, err)
		return
	}

	s.stateMu.Lock()
	if !s.connectStillWantedLocked(operationID) {
		s.stateMu.Unlock()
		s.bleMu.Unlock()
		_ = client.Disconnect()
		return
	}
	s.connectionID++
	connectionID := s.connectionID
	s.client = client
	s.connected = true
	s.connecting = false
	s.cancelConnect = nil
	s.status = StatusConnected
	s.lastError = ""
	s.eventLog.Add(LogEntry{Source: "app", Type: "connection", Message: "connected to " + address})
	s.stateMu.Unlock()
	s.bleMu.Unlock()

	s.broadcast()
	go s.eventLoop(connectionID, client)
	go s.initialRefresh(connectionID, client)
}

func (s *Session) connectStillWantedLocked(operationID int) bool {
	return s.operationID == operationID && s.connecting && !s.closed
}

func (s *Session) failConnect(operationID int, err error) {
	message := friendlyConnectError(err)
	s.stateMu.Lock()
	if s.operationID != operationID || !s.connecting {
		s.stateMu.Unlock()
		return
	}
	s.connecting = false
	s.cancelConnect = nil
	s.status = StatusError
	s.device = nil
	s.lastError = message
	s.eventLog.Add(LogEntry{Source: "app", Type: "error", Message: message})
	s.stateMu.Unlock()
	s.broadcast()
}

func friendlyConnectError(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Sprintf("connection timed out after %s", connectTimeout)
	case errors.Is(err, context.Canceled):
		return "connection canceled"
	default:
		return "connect failed: " + err.Error()
	}
}

// Disconnect cancels a pending connection or disconnects the current device.
// It is safe to call when nothing is connected.
func (s *Session) Disconnect() {
	s.stateMu.Lock()
	if s.connecting {
		cancel := s.cancelConnect
		s.cancelConnect = nil
		s.operationID++
		s.connecting = false
		s.status = StatusIdle
		s.lastError = "connection canceled"
		s.device = nil
		s.eventLog.Add(LogEntry{Source: "app", Type: "connection", Message: "connection canceled"})
		s.stateMu.Unlock()
		if cancel != nil {
			cancel()
		}
		s.broadcast()
		return
	}

	client := s.client
	if client == nil {
		s.stateMu.Unlock()
		return
	}
	operationID := s.beginDisconnectLocked()
	s.stateMu.Unlock()

	s.broadcast()
	go s.finishDisconnect(client, operationID)
}

func (s *Session) beginDisconnectLocked() int {
	s.client = nil
	s.connected = false
	s.connectionID++
	s.operationID++
	s.status = StatusDisconnecting
	return s.operationID
}

func (s *Session) finishDisconnect(client *quicky.Client, operationID int) {
	s.bleMu.Lock()
	err := client.Disconnect()
	s.bleMu.Unlock()

	s.stateMu.Lock()
	// A new connect/disconnect superseded this one while it was closing.
	if s.operationID != operationID {
		s.stateMu.Unlock()
		return
	}
	s.status = StatusIdle
	s.device = nil
	s.battery = nil
	s.version = nil
	if err != nil {
		s.lastError = "disconnect failed: " + err.Error()
		s.eventLog.Add(LogEntry{Source: "app", Type: "error", Message: s.lastError})
	} else {
		s.eventLog.Add(LogEntry{Source: "app", Type: "connection", Message: "disconnected"})
	}
	s.stateMu.Unlock()
	s.broadcast()
}

// Execute runs one validated command. Refresh commands read device state;
// everything else is applied through the connected client.
func (s *Session) Execute(command Command) error {
	if refresh, ok := command.(refreshCommand); ok {
		return refresh.refresh(s)
	}

	err := s.withClient(command.Apply)
	if err != nil {
		if errors.Is(err, ErrNotConnected) {
			return err
		}
		s.noteError(err)
		return err
	}

	s.stateMu.Lock()
	s.lastError = ""
	s.eventLog.Add(LogEntry{Source: "app", Type: "command", Message: "sent " + command.Describe()})
	s.stateMu.Unlock()
	s.broadcast()
	return nil
}

func (s *Session) refreshBattery() error {
	var battery quicky.Battery
	err := s.withClient(func(client *quicky.Client) error {
		var readErr error
		battery, readErr = client.ReadBattery()
		return readErr
	})
	if err != nil {
		s.noteRefreshError(err)
		return err
	}
	s.stateMu.Lock()
	s.battery = batteryView(battery)
	s.lastError = ""
	s.eventLog.Add(LogEntry{Source: "app", Type: "battery", Message: "battery refreshed"})
	s.stateMu.Unlock()
	s.broadcast()
	return nil
}

func (s *Session) refreshVersion() error {
	var version quicky.Version
	err := s.withClient(func(client *quicky.Client) error {
		var readErr error
		version, readErr = client.ReadVersion()
		return readErr
	})
	if err != nil {
		s.noteRefreshError(err)
		return err
	}
	s.stateMu.Lock()
	s.version = versionView(version)
	s.lastError = ""
	s.eventLog.Add(LogEntry{Source: "app", Type: "version", Message: "version refreshed"})
	s.stateMu.Unlock()
	s.broadcast()
	return nil
}

func (s *Session) noteRefreshError(err error) {
	if !errors.Is(err, ErrNotConnected) {
		s.noteError(err)
	}
}

// initialRefresh populates battery and firmware after a successful connect.
// Failures are logged but do not mark the connection as failed.
func (s *Session) initialRefresh(connectionID int, client *quicky.Client) {
	s.bleMu.Lock()
	s.stateMu.Lock()
	current := s.connectionID == connectionID && s.connected && s.client == client
	s.stateMu.Unlock()
	if !current {
		s.bleMu.Unlock()
		return
	}
	battery, batteryErr := client.ReadBattery()
	version, versionErr := client.ReadVersion()
	s.bleMu.Unlock()

	s.stateMu.Lock()
	if s.connectionID != connectionID {
		s.stateMu.Unlock()
		return
	}
	if batteryErr == nil {
		s.battery = batteryView(battery)
	} else {
		s.eventLog.Add(LogEntry{Source: "app", Type: "battery", Error: batteryErr.Error()})
	}
	if versionErr == nil {
		s.version = versionView(version)
	} else {
		s.eventLog.Add(LogEntry{Source: "app", Type: "version", Error: versionErr.Error()})
	}
	s.stateMu.Unlock()
	s.broadcast()
}

func (s *Session) eventLoop(connectionID int, client *quicky.Client) {
	for event := range client.Events() {
		if event.Type == quicky.EventConnected {
			// The successful connect path already logs this lifecycle entry.
			continue
		}
		s.handleEvent(connectionID, event)
		if event.Type == quicky.EventDisconnected {
			s.markDisconnected(connectionID)
			return
		}
	}
	// The library keeps this channel open across reconnects. If it ever closes,
	// treat that as link loss so the UI cannot remain stuck on "connected".
	s.handleEvent(connectionID, quicky.Event{Type: quicky.EventDisconnected})
	s.markDisconnected(connectionID)
}

func (s *Session) markDisconnected(connectionID int) {
	s.stateMu.Lock()
	if s.connectionID != connectionID || !s.connected {
		s.stateMu.Unlock()
		return
	}
	s.connected = false
	s.client = nil
	s.status = StatusIdle
	s.lastError = "device disconnected"
	s.device = nil
	s.battery = nil
	s.version = nil
	s.stateMu.Unlock()
	s.broadcast()
}

func (s *Session) handleEvent(connectionID int, event quicky.Event) {
	entry := eventLogEntry(event)

	s.stateMu.Lock()
	if s.connectionID != connectionID {
		s.stateMu.Unlock()
		return
	}
	switch value := event.Parsed.(type) {
	case quicky.Battery:
		s.battery = batteryView(value)
	case quicky.Version:
		s.version = versionView(value)
	}
	s.eventLog.Add(entry)
	s.stateMu.Unlock()
	s.broadcast()
}

// withClient runs fn while holding bleMu and verifies the client did not change.
func (s *Session) withClient(fn func(*quicky.Client) error) error {
	s.stateMu.Lock()
	client := s.client
	connectionID := s.connectionID
	available := s.connected && client != nil
	s.stateMu.Unlock()
	if !available {
		return ErrNotConnected
	}

	s.bleMu.Lock()
	defer s.bleMu.Unlock()

	s.stateMu.Lock()
	available = s.connected && s.client == client && s.connectionID == connectionID
	s.stateMu.Unlock()
	if !available {
		return ErrNotConnected
	}
	return fn(client)
}

func (s *Session) noteError(err error) {
	s.stateMu.Lock()
	s.lastError = err.Error()
	s.eventLog.Add(LogEntry{Source: "app", Type: "error", Message: err.Error()})
	s.stateMu.Unlock()
	s.broadcast()
}

// Close stops scanning, cancels a pending connect, and disconnects the device.
func (s *Session) Close() {
	s.stateMu.Lock()
	if s.closed {
		s.stateMu.Unlock()
		return
	}
	s.closed = true
	scanner := s.scanner
	s.scanner = nil
	s.scanning = false
	s.scanSequence++
	cancel := s.cancelConnect
	s.cancelConnect = nil
	s.operationID++
	client := s.client
	s.client = nil
	s.connected = false
	s.connectionID++
	s.stateMu.Unlock()
	close(s.done)

	if cancel != nil {
		cancel()
	}
	if scanner != nil {
		_ = scanner.StopScan()
	}
	if client != nil {
		s.bleMu.Lock()
		_ = client.Disconnect()
		s.bleMu.Unlock()
	}
}

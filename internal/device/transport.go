package device

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// BlueZ transport notes
//
// The first version of this library drove GATT through tinygo.org/x/bluetooth
// v0.10.0. On Linux that package's DeviceCharacteristic calls BlueZ's
// GattCharacteristic1.WriteValue with an empty options dictionary. BlueZ
// (src/gatt-client.c, characteristic_write_value) then picks the procedure
// from the characteristic's properties: "write" → Write Request (with
// response), otherwise "write-without-response" → Write Command. That is
// exactly the Android client's choice
// (PROPERTY_WRITE ? WRITE_TYPE_DEFAULT : WRITE_TYPE_NO_RESPONSE), so the
// tinygo call is not actually forcing a no-response write. tinygo's Connect
// and EnableNotifications wrappers, however, cannot be cancelled, do not
// expose characteristic flags, and swallow connection signals in ways that
// make the app's 2-attempt/40-second flow and CCCD error handling impossible
// to reproduce. This implementation therefore talks to BlueZ directly with godbus,
// which is already a transitive dependency, while scanner and adapter setup
// continue to use tinygo.

var (
	// ErrUnsupportedDevice means the peer exposes the WuQi 0x7033 service but
	// not the service the client dialect requires.
	ErrUnsupportedDevice = errors.New("device: unsupported service layout")
	// ErrServiceNotFound means service discovery never exposed the required
	// service.
	ErrServiceNotFound = errors.New("device: required service not found")
	// ErrDeviceNotFound means BlueZ has no Device1 object for the address.
	ErrDeviceNotFound = errors.New("device: address is not known to BlueZ (scan or pair first)")
	// ErrNotConnected is returned by operations on a closed transport.
	ErrNotConnected = errors.New("device: not connected")
	// ErrDisconnected is used to complete queued operations on teardown.
	ErrDisconnected = errors.New("device: disconnected")
)

const (
	connectAttempts     = 2
	connectAttemptLimit = 20 * time.Second
	connectTotalLimit   = 40 * time.Second
	discoveryAttempts   = 3
	defaultATTMTU       = 23
)

type charInfo struct {
	UUID        string
	ServiceUUID string
	Path        dbus.ObjectPath
	Flags       map[string]bool
}

type gattTransport struct {
	bus        *dbus.Conn
	address    string
	devicePath dbus.ObjectPath
	services   map[string]dbus.ObjectPath
	chars      map[string]*charInfo

	// mu serializes ReadValue/WriteValue because BlueZ rejects an overlapping
	// operation with org.bluez.Error.InProgress.
	mu sync.Mutex

	notifyMu sync.RWMutex
	notify   map[dbus.ObjectPath]func([]byte)
	signals  chan *dbus.Signal
	done     chan struct{}
	loopOnce sync.Once

	mtu      int
	closed   bool
	closeMux sync.Mutex

	// onRemoteDisconnect is invoked asynchronously once with this transport
	// when BlueZ reports the device link lost. It is installed before the
	// signal loop starts so a stale transport cannot tear down a newer link.
	onRemoteDisconnect func(*gattTransport)
	remoteOnce         sync.Once
}

func canonicalUUID(uuid string) string {
	return strings.ToLower(strings.TrimSpace(uuid))
}

// openGATT connects to a BlueZ Device1 object, waits for GATT discovery and
// returns a transport for the required service. extraServices are checked
// only to distinguish ErrUnsupportedDevice from ErrServiceNotFound.
func openGATT(ctx context.Context, mac, requiredService string, onRemoteDisconnect func(*gattTransport), extraServices ...string) (*gattTransport, error) {
	totalCtx, cancel := context.WithTimeout(ctx, connectTotalLimit)
	defer cancel()

	t := &gattTransport{
		address:            normalizeMAC(mac),
		onRemoteDisconnect: onRemoteDisconnect,
		services:           make(map[string]dbus.ObjectPath),
		chars:              make(map[string]*charInfo),
		notify:             make(map[dbus.ObjectPath]func([]byte)),
		signals:            make(chan *dbus.Signal, 64),
		done:               make(chan struct{}),
		mtu:                defaultATTMTU,
	}
	bus, err := dbus.SystemBusPrivate()
	if err != nil {
		return nil, fmt.Errorf("device: system bus: %w", err)
	}
	if err := bus.Auth(nil); err != nil {
		_ = bus.Close()
		return nil, fmt.Errorf("device: authenticate with system bus: %w", err)
	}
	if err := bus.Hello(); err != nil {
		_ = bus.Close()
		return nil, fmt.Errorf("device: say hello to system bus: %w", err)
	}
	t.bus = bus

	if err := t.findDevice(); err != nil {
		_ = bus.Close()
		return nil, err
	}

	var lastErr error
	for attempt := range connectAttempts {
		attemptCtx, attemptCancel := context.WithTimeout(totalCtx, connectAttemptLimit)
		err := t.connectDevice(attemptCtx)
		attemptCancel()
		if err == nil {
			lastErr = nil
			break
		}
		lastErr = err
		if totalCtx.Err() != nil {
			break
		}
		if attempt+1 < connectAttempts {
			select {
			case <-time.After(400 * time.Millisecond):
			case <-totalCtx.Done():
			}
		}
	}
	if lastErr != nil {
		t.forceDisconnect()
		_ = bus.Close()
		return nil, fmt.Errorf("device: connect %s: %w", t.address, lastErr)
	}

	required := canonicalUUID(requiredService)
	if err := t.waitForService(totalCtx, required); err != nil {
		t.forceDisconnect()
		_ = bus.Close()
		for _, extra := range extraServices {
			if t.hasService(extra) {
				return nil, ErrUnsupportedDevice
			}
		}
		return nil, err
	}

	// BlueZ emits PropertiesChanged for characteristic values only to clients
	// that have subscribed to that signal, so install the match before any
	// StartNotify call.
	if err := t.startSignalLoop(); err != nil {
		t.forceDisconnect()
		_ = bus.Close()
		return nil, err
	}
	t.mtu = t.readMTU()
	return t, nil
}

func normalizeMAC(mac string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(mac), "-", ":"))
}

// findDevice locates the Device1 object by address. BlueZ only exposes a
// Device1 object after the device has been seen by a scan or paired, so a
// clear error is better than a fabricated path.
func (t *gattTransport) findDevice() error {
	objects, err := t.managedObjects()
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(objects))
	for path, ifaces := range objects {
		if _, ok := ifaces["org.bluez.Device1"]; ok {
			paths = append(paths, string(path))
		}
	}
	sort.Strings(paths)
	for _, path := range paths {
		props := objects[dbus.ObjectPath(path)]["org.bluez.Device1"]
		if addr, ok := props["Address"]; ok {
			if s, ok := addr.Value().(string); ok && normalizeMAC(s) == t.address {
				t.devicePath = dbus.ObjectPath(path)
				return nil
			}
		}
	}
	return fmt.Errorf("%w: %s", ErrDeviceNotFound, t.address)
}

func (t *gattTransport) managedObjects() (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, error) {
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	err := t.bus.Object("org.bluez", dbus.ObjectPath("/")).
		Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).
		Store(&objects)
	if err != nil {
		return nil, fmt.Errorf("device: enumerate BlueZ objects: %w", err)
	}
	return objects, nil
}

func (t *gattTransport) connectDevice(ctx context.Context) error {
	call := t.bus.Object("org.bluez", t.devicePath).
		CallWithContext(ctx, "org.bluez.Device1.Connect", 0)
	return call.Err
}

func (t *gattTransport) waitForService(ctx context.Context, service string) error {
	for attempt := range discoveryAttempts {
		if err := t.waitServicesResolved(ctx); err != nil && ctx.Err() != nil {
			return fmt.Errorf("device: discover services: %w", err)
		}
		if err := t.loadTopology(); err != nil {
			return err
		}
		if t.hasService(service) {
			return nil
		}
		if attempt+1 < discoveryAttempts {
			select {
			case <-time.After(300 * time.Millisecond):
			case <-ctx.Done():
			}
		}
	}
	return fmt.Errorf("%w: %s", ErrServiceNotFound, service)
}

// waitServicesResolved waits until BlueZ has resolved GATT services but also
// polls the object tree, because the property can stay stale across a cached
// reconnect.
func (t *gattTransport) waitServicesResolved(ctx context.Context) error {
	for {
		var resolved dbus.Variant
		err := t.bus.Object("org.bluez", t.devicePath).
			Call("org.freedesktop.DBus.Properties.Get", 0,
				"org.bluez.Device1", "ServicesResolved").Store(&resolved)
		if err != nil {
			return err
		}
		if v, ok := resolved.Value().(bool); ok && v {
			return nil
		}
		select {
		case <-time.After(100 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (t *gattTransport) loadTopology() error {
	objects, err := t.managedObjects()
	if err != nil {
		return err
	}
	services := make(map[string]dbus.ObjectPath)
	chars := make(map[string]*charInfo)
	for path, ifaces := range objects {
		if props, ok := ifaces["org.bluez.GattService1"]; ok {
			uuid, _ := props["UUID"].Value().(string)
			device, _ := props["Device"].Value().(dbus.ObjectPath)
			if canonicalUUID(uuid) != "" && device == t.devicePath {
				services[canonicalUUID(uuid)] = path
			}
		}
	}
	for path, ifaces := range objects {
		props, ok := ifaces["org.bluez.GattCharacteristic1"]
		if !ok {
			continue
		}
		servicePath, _ := props["Service"].Value().(dbus.ObjectPath)
		serviceUUID := ""
		for uuid, sPath := range services {
			if sPath == servicePath {
				serviceUUID = uuid
				break
			}
		}
		if serviceUUID == "" {
			continue
		}
		uuid, _ := props["UUID"].Value().(string)
		if canonicalUUID(uuid) == "" {
			continue
		}
		flags := make(map[string]bool)
		if raw, ok := props["Flags"].Value().([]string); ok {
			for _, flag := range raw {
				flags[flag] = true
			}
		}
		chars[canonicalUUID(uuid)] = &charInfo{
			UUID:        canonicalUUID(uuid),
			ServiceUUID: serviceUUID,
			Path:        path,
			Flags:       flags,
		}
	}
	t.services = services
	t.chars = chars
	return nil
}

func (t *gattTransport) hasService(uuid string) bool {
	_, ok := t.services[canonicalUUID(uuid)]
	return ok
}

func (t *gattTransport) char(uuid string) (*charInfo, bool) {
	ch, ok := t.chars[canonicalUUID(uuid)]
	return ch, ok
}

// charsOfService returns the characteristics of one service, sorted by path
// so notification subscription order is deterministic.
func (t *gattTransport) charsOfService(uuid string) []*charInfo {
	service := canonicalUUID(uuid)
	out := make([]*charInfo, 0, len(t.chars))
	for _, ch := range t.chars {
		if ch.ServiceUUID == service {
			out = append(out, ch)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func (t *gattTransport) readMTU() int {
	candidates := t.charsOfService(t.primaryServiceForMTU())
	for _, ch := range candidates {
		var variant dbus.Variant
		err := t.bus.Object("org.bluez", ch.Path).
			Call("org.freedesktop.DBus.Properties.Get", 0,
				"org.bluez.GattCharacteristic1", "MTU").Store(&variant)
		if err != nil {
			continue
		}
		switch v := variant.Value().(type) {
		case uint16:
			if v > 0 {
				return int(v)
			}
		case int32:
			if v > 0 {
				return int(v)
			}
		}
	}
	return defaultATTMTU
}

func (t *gattTransport) primaryServiceForMTU() string {
	// Prefer the first service that has characteristics; all characteristics
	// of one connection report the same ATT MTU.
	uuids := make([]string, 0, len(t.services))
	for uuid := range t.services {
		uuids = append(uuids, uuid)
	}
	sort.Strings(uuids)
	for _, uuid := range uuids {
		if len(t.charsOfService(uuid)) > 0 {
			return uuid
		}
	}
	return ""
}

func (t *gattTransport) read(ctx context.Context, uuid string) ([]byte, error) {
	ch, ok := t.char(uuid)
	if !ok {
		return nil, fmt.Errorf("device: characteristic %s not found", uuid)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []byte
	call := t.bus.Object("org.bluez", ch.Path).
		CallWithContext(ctx, "org.bluez.GattCharacteristic1.ReadValue", 0,
			map[string]interface{}{})
	if call.Err != nil {
		return nil, fmt.Errorf("device: read %s: %w", uuid, call.Err)
	}
	if err := call.Store(&out); err != nil {
		return nil, fmt.Errorf("device: decode read %s: %w", uuid, err)
	}
	return out, nil
}

// write chooses the ATT procedure from the characteristic flags, exactly like
// the Android client and BlueZ's own default: write-with-response when the
// characteristic advertises "write", otherwise write-without-response.
func (t *gattTransport) write(ctx context.Context, uuid string, data []byte) error {
	ch, ok := t.char(uuid)
	if !ok {
		return fmt.Errorf("device: characteristic %s not found", uuid)
	}
	writeType := "command"
	if ch.Flags["write"] {
		writeType = "request"
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	call := t.bus.Object("org.bluez", ch.Path).
		CallWithContext(ctx, "org.bluez.GattCharacteristic1.WriteValue", 0,
			data, map[string]interface{}{"type": writeType})
	if call.Err != nil {
		return fmt.Errorf("device: write %s: %w", uuid, call.Err)
	}
	return nil
}

// subscribeAll starts notifications for every notify/indicate characteristic
// of a service. Matches QcyGattClient.onServicesDiscovered: individual
// CCCD failures are collected but do not abort the connection.
func (t *gattTransport) subscribeAll(ctx context.Context, serviceUUID string, handler func(uuid string, value []byte)) ([]error, error) {
	var errs []error
	subscribed := 0
	for _, ch := range t.charsOfService(serviceUUID) {
		if !ch.Flags["notify"] && !ch.Flags["indicate"] {
			continue
		}
		uuid := ch.UUID
		if err := t.subscribe(ctx, ch, func(value []byte) { handler(uuid, value) }); err != nil {
			errs = append(errs, err)
			continue
		}
		subscribed++
	}
	if subscribed == 0 && len(errs) == 0 {
		return nil, fmt.Errorf("device: service %s has no notifiable characteristic", serviceUUID)
	}
	return errs, nil
}

func (t *gattTransport) subscribe(ctx context.Context, ch *charInfo, handler func([]byte)) error {
	t.notifyMu.Lock()
	t.notify[ch.Path] = handler
	t.notifyMu.Unlock()

	call := t.bus.Object("org.bluez", ch.Path).
		CallWithContext(ctx, "org.bluez.GattCharacteristic1.StartNotify", 0)
	if call.Err != nil {
		t.notifyMu.Lock()
		delete(t.notify, ch.Path)
		t.notifyMu.Unlock()
		return fmt.Errorf("device: subscribe %s: %w", ch.UUID, call.Err)
	}
	return nil
}

func (t *gattTransport) startSignalLoop() error {
	if err := t.bus.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.DBus.Properties")); err != nil {
		return fmt.Errorf("device: subscribe to BlueZ properties: %w", err)
	}
	if err := t.bus.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.DBus.ObjectManager")); err != nil {
		return fmt.Errorf("device: subscribe to BlueZ object changes: %w", err)
	}
	t.bus.Signal(t.signals)
	go t.runSignalLoop()
	return nil
}

func (t *gattTransport) runSignalLoop() {
	for {
		select {
		case sig, ok := <-t.signals:
			if !ok {
				return
			}
			t.dispatchSignal(sig)
		case <-t.done:
			return
		}
	}
}

// dispatchSignal keeps the loop non-blocking: remote-loss handling is
// delegated to notifyRemoteDisconnect, which starts teardown in its own
// goroutine.
func (t *gattTransport) dispatchSignal(sig *dbus.Signal) {
	if sig == nil {
		return
	}
	switch sig.Name {
	case "org.freedesktop.DBus.Properties.PropertiesChanged":
		if len(sig.Body) < 2 {
			return
		}
		iface, _ := sig.Body[0].(string)
		changes, ok := sig.Body[1].(map[string]dbus.Variant)
		if !ok {
			return
		}
		t.handlePropertiesChanged(sig.Path, iface, changes)
	case "org.freedesktop.DBus.ObjectManager.InterfacesRemoved":
		if len(sig.Body) < 2 {
			return
		}
		path, _ := sig.Body[0].(dbus.ObjectPath)
		ifaces, _ := sig.Body[1].([]string)
		t.handleInterfacesRemoved(path, ifaces)
	}
}

// handlePropertiesChanged routes both characteristic values and the Device1
// Connected flag. A false Connected value means the peripheral went away.
func (t *gattTransport) handlePropertiesChanged(path dbus.ObjectPath, iface string, changes map[string]dbus.Variant) {
	switch iface {
	case "org.bluez.Device1":
		if path != t.devicePath {
			return
		}
		variant, ok := changes["Connected"]
		if !ok {
			return
		}
		if connected, ok := variant.Value().(bool); ok && !connected {
			t.notifyRemoteDisconnect()
		}
	case "org.bluez.GattCharacteristic1":
		variant, ok := changes["Value"]
		if !ok {
			return
		}
		value, ok := variant.Value().([]byte)
		if !ok {
			return
		}
		t.notifyMu.RLock()
		handler := t.notify[path]
		t.notifyMu.RUnlock()
		if handler != nil {
			handler(append([]byte(nil), value...))
		}
	}
}

// handleInterfacesRemoved treats removal of the Device1 object as link loss.
func (t *gattTransport) handleInterfacesRemoved(path dbus.ObjectPath, ifaces []string) {
	if path != t.devicePath {
		return
	}
	for _, iface := range ifaces {
		if iface == "org.bluez.Device1" {
			t.notifyRemoteDisconnect()
			return
		}
	}
}

// notifyRemoteDisconnect schedules teardown once. It never runs the callback
// on the signal-loop goroutine, and it does nothing after an explicit close.
func (t *gattTransport) notifyRemoteDisconnect() {
	t.remoteOnce.Do(func() {
		t.closeMux.Lock()
		alreadyClosed := t.closed
		t.closeMux.Unlock()
		if alreadyClosed || t.onRemoteDisconnect == nil {
			return
		}
		go t.onRemoteDisconnect(t)
	})
}

func (t *gattTransport) forceDisconnect() {
	t.closeMux.Lock()
	if t.closed {
		t.closeMux.Unlock()
		return
	}
	t.closed = true
	t.closeMux.Unlock()

	t.loopOnce.Do(func() { close(t.done) })
	if t.bus == nil {
		return
	}
	t.bus.RemoveSignal(t.signals)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = t.bus.Object("org.bluez", t.devicePath).
		CallWithContext(ctx, "org.bluez.Device1.Disconnect", 0).Err
	_ = t.bus.Close()
}

func (t *gattTransport) close() {
	t.forceDisconnect()
}

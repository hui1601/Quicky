package device

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/hui1601/Quicky/internal/response"
)

const deviceTestMAC = "AA:BB:CC:DD:EE:FF"

func TestNormalizeMAC(t *testing.T) {
	for input, want := range map[string]string{
		"aa:bb:cc:dd:ee:ff":   "AA:BB:CC:DD:EE:FF",
		"AA-BB-CC-DD-EE-FF":   "AA:BB:CC:DD:EE:FF",
		" aa:bb:cc:dd:ee:ff ": "AA:BB:CC:DD:EE:FF",
	} {
		if got := normalizeMAC(input); got != want {
			t.Errorf("normalizeMAC(%q) = %q, want %q", input, got, want)
		}
	}
}

func waitPending(t *testing.T, q *opQueue, n int) {
	t.Helper()
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.pending) < n {
		q.cond.Wait()
	}
}

func TestOpQueueCoalescesPendingWrites(t *testing.T) {
	q := newOpQueue()
	defer q.close()

	blockerStarted := make(chan struct{})
	release := make(chan struct{})
	blockerDone := make(chan struct{})
	go func() {
		defer close(blockerDone)
		_, _ = q.do(context.Background(), 0, func(context.Context) ([]byte, error) {
			close(blockerStarted)
			<-release
			return nil, nil
		})
	}()
	<-blockerStarted

	var mu sync.Mutex
	var ran []string
	resultA := make(chan error, 1)
	resultB := make(chan error, 1)
	go func() {
		_, err := q.do(context.Background(), 0x20, func(context.Context) ([]byte, error) {
			mu.Lock()
			ran = append(ran, "A")
			mu.Unlock()
			return nil, nil
		})
		resultA <- err
	}()
	// Wait until A is queued behind the blocker before queueing the replacement.
	waitPending(t, q, 1)
	go func() {
		_, err := q.do(context.Background(), 0x20, func(context.Context) ([]byte, error) {
			mu.Lock()
			ran = append(ran, "B")
			mu.Unlock()
			return nil, nil
		})
		resultB <- err
	}()

	// B's enqueue completes A with errCoalesced while the blocker still runs.
	if err := <-resultA; !errors.Is(err, errCoalesced) {
		t.Fatalf("coalesced op err = %v, want errCoalesced", err)
	}
	close(release)
	<-blockerDone
	if err := <-resultB; err != nil {
		t.Fatalf("replacement op returned %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(ran) != 1 || ran[0] != "B" {
		t.Fatalf("executed = %v, want only B", ran)
	}
}

func TestOpQueueCloseDrains(t *testing.T) {
	q := newOpQueue()
	started := make(chan struct{})
	release := make(chan struct{})
	go func() {
		_, _ = q.do(context.Background(), 0, func(context.Context) ([]byte, error) {
			close(started)
			<-release
			return nil, nil
		})
	}()
	<-started

	pending := make(chan error, 1)
	go func() {
		_, err := q.do(context.Background(), 0x01, func(context.Context) ([]byte, error) {
			return nil, nil
		})
		pending <- err
	}()
	waitPending(t, q, 1)
	q.close()
	if err := <-pending; !errors.Is(err, ErrDisconnected) {
		t.Fatalf("pending op err = %v, want ErrDisconnected", err)
	}
	close(release)
}

func TestEventHubPredicate(t *testing.T) {
	hub := newEventHub()
	ch, cancel := hub.subscribe(func(ev response.Event) bool { return ev.CmdID == 0x2F })
	defer cancel()

	hub.publish(response.Event{CmdID: 0x30})
	select {
	case ev := <-ch:
		t.Fatalf("unexpected non-matching event %+v", ev)
	default:
	}
	hub.publish(response.Event{CmdID: 0x2F, Raw: []byte{1}})
	select {
	case ev := <-ch:
		if ev.CmdID != 0x2F {
			t.Fatalf("event = %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("matching event not delivered")
	}
}

func TestParseSysInfoEQ(t *testing.T) {
	payload := []byte{0xFF, 0x05, 0x04, 0x02, 0xF6, 0x7F, 0x0A}
	got := parseSysInfoEQ(payload)
	want := []byte{0x02, 0x02, 0xF6, 0x00, 0x0A}
	if len(got) != len(want) {
		t.Fatalf("got % X, want % X", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got % X, want % X", got, want)
		}
	}
	if parseSysInfoEQ([]byte{0xFF, 0xFF, 0xFF}) != nil {
		t.Fatal("garbage LTV accepted")
	}
}

func TestDevice1PropertiesChangedTearsDownOnce(t *testing.T) {
	b := newBaseClient(deviceTestMAC)
	transport := &gattTransport{
		devicePath: dbus.ObjectPath("/org/bluez/hci0/dev_AA_BB_CC_DD_EE_FF"),
		done:       make(chan struct{}),
	}
	transport.onRemoteDisconnect = b.remoteShutdown
	b.transport = transport
	b.connected = true

	disconnected := map[string]dbus.Variant{"Connected": dbus.MakeVariant(false)}
	transport.handlePropertiesChanged(transport.devicePath, "org.bluez.Device1", disconnected)

	select {
	case ev := <-b.events:
		if ev.Type != response.EventDisconnected {
			t.Fatalf("first event = %v, want EventDisconnected", ev.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("remote disconnect did not emit EventDisconnected")
	}
	if b.Connected() {
		t.Fatal("client still reports connected after remote loss")
	}

	// Repeated remote signals and an explicit disconnect must not double-emit.
	transport.handlePropertiesChanged(transport.devicePath, "org.bluez.Device1", disconnected)
	b.shutdown()
	select {
	case ev := <-b.events:
		t.Fatalf("duplicate event after teardown: %v", ev.Type)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestRemoteDisconnectClosesPendingOperations(t *testing.T) {
	b := newBaseClient(deviceTestMAC)
	transport := &gattTransport{
		devicePath: dbus.ObjectPath("/org/bluez/hci0/dev_AA_BB_CC_DD_EE_FF"),
		done:       make(chan struct{}),
	}
	transport.onRemoteDisconnect = b.remoteShutdown
	queue := newOpQueue()
	b.transport = transport
	b.queue = queue
	b.connected = true

	blockerStarted := make(chan struct{})
	release := make(chan struct{})
	go func() {
		_, _ = queue.do(context.Background(), 0, func(context.Context) ([]byte, error) {
			close(blockerStarted)
			<-release
			return nil, nil
		})
	}()
	<-blockerStarted

	pending := make(chan error, 1)
	go func() {
		_, err := queue.do(context.Background(), 0x01, func(context.Context) ([]byte, error) {
			return nil, nil
		})
		pending <- err
	}()
	waitPending(t, queue, 1)

	transport.handlePropertiesChanged(transport.devicePath, "org.bluez.Device1",
		map[string]dbus.Variant{"Connected": dbus.MakeVariant(false)})

	select {
	case err := <-pending:
		if !errors.Is(err, ErrDisconnected) {
			t.Fatalf("pending op err = %v, want ErrDisconnected", err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending operation was not completed on remote loss")
	}
	close(release)
	select {
	case ev := <-b.events:
		if ev.Type != response.EventDisconnected {
			t.Fatalf("event = %v, want EventDisconnected", ev.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("missing EventDisconnected")
	}
}

func TestDeviceEventClassification(t *testing.T) {
	path := dbus.ObjectPath("/org/bluez/hci0/dev_AA_BB_CC_DD_EE_FF")
	other := dbus.ObjectPath("/org/bluez/hci0/dev_11_22_33_44_55_66")
	calls := make(chan struct{}, 2)
	transport := &gattTransport{devicePath: path, done: make(chan struct{})}
	transport.onRemoteDisconnect = func(*gattTransport) { calls <- struct{}{} }

	connected := map[string]dbus.Variant{"Connected": dbus.MakeVariant(true)}
	disconnected := map[string]dbus.Variant{"Connected": dbus.MakeVariant(false)}

	transport.handlePropertiesChanged(other, "org.bluez.Device1", disconnected)
	transport.handlePropertiesChanged(path, "org.bluez.GattCharacteristic1", disconnected)
	transport.handlePropertiesChanged(path, "org.bluez.Device1", connected)
	transport.handleInterfacesRemoved(path, []string{"org.bluez.GattService1"})
	select {
	case <-calls:
		t.Fatal("unrelated device event triggered teardown")
	case <-time.After(50 * time.Millisecond):
	}

	transport.handleInterfacesRemoved(path, []string{"org.bluez.GattService1", "org.bluez.Device1"})
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("device object removal did not trigger teardown")
	}

	// The one-shot guard covers a later Connected=false signal.
	transport.handlePropertiesChanged(path, "org.bluez.Device1", disconnected)
	select {
	case <-calls:
		t.Fatal("remote teardown ran more than once")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestExplicitShutdownEmitsDisconnectedOnce(t *testing.T) {
	b := newBaseClient(deviceTestMAC)
	b.connected = true
	b.shutdown()
	b.shutdown()

	select {
	case ev := <-b.events:
		if ev.Type != response.EventDisconnected {
			t.Fatalf("event = %v", ev.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("missing EventDisconnected")
	}
	select {
	case ev := <-b.events:
		t.Fatalf("duplicate event: %v", ev.Type)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestStandardDisconnectEmitsDisconnectedOnce(t *testing.T) {
	client, err := NewStandardClient(deviceTestMAC)
	if err != nil {
		t.Fatal(err)
	}
	client.connected = true
	if err := client.Disconnect(); err != nil {
		t.Fatalf("first Disconnect: %v", err)
	}
	if err := client.Disconnect(); err != nil {
		t.Fatalf("second Disconnect: %v", err)
	}
	select {
	case ev := <-client.events:
		if ev.Type != response.EventDisconnected {
			t.Fatalf("event = %v", ev.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("missing EventDisconnected")
	}
	select {
	case ev := <-client.events:
		t.Fatalf("duplicate event: %v", ev.Type)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestStaleRemoteCallbackDoesNotTearDownNewLink(t *testing.T) {
	b := newBaseClient(deviceTestMAC)
	oldTransport := &gattTransport{done: make(chan struct{})}
	activeTransport := &gattTransport{done: make(chan struct{})}
	b.transport = activeTransport
	b.connected = true

	b.remoteShutdown(oldTransport)
	if !b.Connected() {
		t.Fatal("stale transport tore down the active link")
	}
	select {
	case ev := <-b.events:
		t.Fatalf("stale transport emitted %v", ev.Type)
	case <-time.After(50 * time.Millisecond):
	}

	b.remoteShutdown(activeTransport)
	select {
	case ev := <-b.events:
		if ev.Type != response.EventDisconnected {
			t.Fatalf("event = %v, want EventDisconnected", ev.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("active transport teardown did not emit EventDisconnected")
	}
}

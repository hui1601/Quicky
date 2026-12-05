package device

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/hui1601/Quicky/internal/constant"
	"github.com/hui1601/Quicky/internal/response"
)

const (
	opTimeout        = 10 * time.Second
	readTimeout      = 5 * time.Second
	waitEventTimeout = 4 * time.Second
	eventBuffer      = 128
)

var errCoalesced = errors.New("device: write coalesced by a newer command")

// baseClient owns the per-connection state shared by every vendor client:
// the transport, the serialized GATT operation queue, the public event
// channel and the internal waiter hub.
type baseClient struct {
	mac    string
	events chan response.Event
	hub    *eventHub

	lifecycleMu sync.Mutex
	stateMu     sync.RWMutex
	transport   *gattTransport
	queue       *opQueue
	connected   bool
	handshake   context.CancelFunc
	wg          sync.WaitGroup
}

func newBaseClient(mac string) *baseClient {
	return &baseClient{
		mac:    normalizeMAC(mac),
		events: make(chan response.Event, eventBuffer),
		hub:    newEventHub(),
	}
}

func (b *baseClient) Events() <-chan response.Event { return b.events }

func (b *baseClient) Connected() bool {
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	return b.connected
}

func (b *baseClient) MTU() int {
	b.stateMu.RLock()
	t := b.transport
	b.stateMu.RUnlock()
	if t == nil {
		return defaultATTMTU
	}
	return t.mtu
}

// MaxPayload is the usable ATT payload for the negotiated MTU.
func (b *baseClient) MaxPayload() int {
	payload := b.MTU() - 3
	if payload < 20 {
		return 20
	}
	return payload
}

func (b *baseClient) emit(ev response.Event) {
	if ev.Raw != nil {
		ev.Raw = append([]byte(nil), ev.Raw...)
	}
	b.hub.publish(ev)
	select {
	case b.events <- ev:
	default:
		// Keep the BLE callback non-blocking. Waiters still receive the event.
	}
}

// dial opens a BlueZ connection and waits for the required service. Remote
// link loss is delivered through remoteShutdown.
func (b *baseClient) dial(ctx context.Context, required string, extra ...string) (*gattTransport, error) {
	return openGATT(ctx, b.mac, required, b.remoteShutdown, extra...)
}

// remoteShutdown is the transport's asynchronous link-loss callback. It shares
// the lifecycle lock with Connect so a reconnect cannot race the teardown.
func (b *baseClient) remoteShutdown(transport *gattTransport) {
	b.lifecycleMu.Lock()
	defer b.lifecycleMu.Unlock()
	b.stateMu.RLock()
	active := b.transport == transport
	b.stateMu.RUnlock()
	if !active {
		return
	}
	b.shutdown()
}

// activate installs a ready transport and starts the operation worker.
func (b *baseClient) activate(t *gattTransport) {
	q := newOpQueue()
	b.stateMu.Lock()
	b.transport = t
	b.queue = q
	b.connected = true
	b.stateMu.Unlock()
	b.emit(response.Event{Type: response.EventConnected})
}

func (b *baseClient) snapshot() (*gattTransport, *opQueue, bool) {
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	return b.transport, b.queue, b.connected
}

// startBackground runs a vendor handshake that may outlive Connect. The
// context is cancelled by shutdown.
func (b *baseClient) startBackground(fn func(context.Context)) {
	ctx, cancel := context.WithCancel(context.Background())
	b.stateMu.Lock()
	if b.handshake != nil {
		b.handshake()
	}
	b.handshake = cancel
	b.wg.Add(1)
	b.stateMu.Unlock()
	go func() {
		defer b.wg.Done()
		fn(ctx)
	}()
}

// shutdown tears down the connection, completing all queued operations. The
// public event channel survives and can be reused after a reconnect.
func (b *baseClient) shutdown() {
	b.stateMu.Lock()
	t, q := b.transport, b.queue
	wasConnected := b.connected
	b.transport, b.queue, b.connected = nil, nil, false
	if b.handshake != nil {
		b.handshake()
		b.handshake = nil
	}
	b.stateMu.Unlock()

	if q != nil {
		q.close()
	}
	if t != nil {
		t.close()
	}
	if wasConnected {
		b.emit(response.Event{Type: response.EventDisconnected})
	}
}

// enqueue serializes one GATT operation. A non-zero coalesce key replaces an
// older still-queued write with the same key (0xFE is exempt at the caller).
func (b *baseClient) enqueue(ctx context.Context, coalesceKey byte, fn func(context.Context) ([]byte, error)) ([]byte, error) {
	_, q, ok := b.snapshot()
	if !ok || q == nil {
		return nil, ErrNotConnected
	}
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	data, err := q.do(ctx, coalesceKey, fn)
	if errors.Is(err, errCoalesced) {
		return data, nil
	}
	return data, err
}

func (b *baseClient) writeFrame(ctx context.Context, uuid string, data []byte, coalesceKey byte) error {
	_, err := b.enqueue(ctx, coalesceKey, func(qctx context.Context) ([]byte, error) {
		t, _, ok := b.snapshot()
		if !ok || t == nil {
			return nil, ErrNotConnected
		}
		return nil, t.write(qctx, uuid, data)
	})
	return err
}

func (b *baseClient) readChar(ctx context.Context, uuid string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	return b.enqueue(ctx, 0, func(qctx context.Context) ([]byte, error) {
		t, _, ok := b.snapshot()
		if !ok || t == nil {
			return nil, ErrNotConnected
		}
		return t.read(qctx, uuid)
	})
}

// sendAndWait registers a waiter before sending so a very fast response cannot
// race past the caller.
func (b *baseClient) sendAndWait(ctx context.Context, pred func(response.Event) bool, send func() error) (response.Event, error) {
	ch, cancel := b.hub.subscribe(pred)
	defer cancel()
	if err := send(); err != nil {
		return response.Event{}, err
	}
	timer := time.NewTimer(waitEventTimeout)
	defer timer.Stop()
	select {
	case ev := <-ch:
		return ev, nil
	case <-timer.C:
		return response.Event{}, errors.New("device: timed out waiting for response")
	case <-ctx.Done():
		return response.Event{}, ctx.Err()
	}
}

func (b *baseClient) writeEQChar(ctx context.Context, data []byte) error {
	return b.writeFrame(ctx, constant.EQUUID.String(), data, 0)
}

func (b *baseClient) writeKeyFuncChar(ctx context.Context, data []byte) error {
	return b.writeFrame(ctx, constant.KeyFuncUUID.String(), data, 0)
}

// ReadRaw reads a characteristic by UUID string.
func (b *baseClient) ReadRaw(uuid string) ([]byte, error) {
	if !b.Connected() {
		return nil, ErrNotConnected
	}
	return b.readChar(context.Background(), uuid)
}

// WriteRaw writes raw bytes to a characteristic by UUID string, without QCY
// framing.
func (b *baseClient) WriteRaw(uuid string, data []byte) error {
	if !b.Connected() {
		return ErrNotConnected
	}
	return b.writeFrame(context.Background(), uuid, data, 0)
}

// opQueue is a one-outstanding-operation FIFO. BlueZ rejects an overlapping
// GATT operation with InProgress, so every read and write is funnelled here.
type opQueue struct {
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	cond    *sync.Cond
	pending []*queuedOp
	closed  bool
}

type queuedOp struct {
	key  byte
	fn   func(context.Context) ([]byte, error)
	done chan opResult
}

type opResult struct {
	data []byte
	err  error
}

func newOpQueue() *opQueue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &opQueue{ctx: ctx, cancel: cancel}
	q.cond = sync.NewCond(&q.mu)
	go q.run()
	return q
}

func (q *opQueue) do(ctx context.Context, key byte, fn func(context.Context) ([]byte, error)) ([]byte, error) {
	op := &queuedOp{key: key, fn: fn, done: make(chan opResult, 1)}

	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil, ErrDisconnected
	}
	if key != 0 && key != 0xFE {
		kept := q.pending[:0]
		for _, queued := range q.pending {
			if queued.key == key {
				queued.done <- opResult{err: errCoalesced}
				continue
			}
			kept = append(kept, queued)
		}
		q.pending = kept
	}
	q.pending = append(q.pending, op)
	q.cond.Signal()
	q.mu.Unlock()

	select {
	case result := <-op.done:
		return result.data, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (q *opQueue) run() {
	for {
		q.mu.Lock()
		for len(q.pending) == 0 && !q.closed {
			q.cond.Wait()
		}
		if len(q.pending) == 0 && q.closed {
			q.mu.Unlock()
			return
		}
		op := q.pending[0]
		copy(q.pending, q.pending[1:])
		q.pending = q.pending[:len(q.pending)-1]
		q.mu.Unlock()

		data, err := op.fn(q.ctx)
		op.done <- opResult{data: data, err: err}
	}
}

func (q *opQueue) close() {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.closed = true
	pending := q.pending
	q.pending = nil
	q.cond.Broadcast()
	q.mu.Unlock()

	q.cancel()
	for _, op := range pending {
		op.done <- opResult{err: ErrDisconnected}
	}
}

// eventHub fans events out to internal waiters without consuming the public
// channel.
type eventHub struct {
	mu   sync.Mutex
	next int
	subs map[int]*eventWaiter
}

type eventWaiter struct {
	pred func(response.Event) bool
	ch   chan response.Event
}

func newEventHub() *eventHub {
	return &eventHub{subs: make(map[int]*eventWaiter)}
}

func (h *eventHub) subscribe(pred func(response.Event) bool) (<-chan response.Event, func()) {
	ch := make(chan response.Event, 4)
	h.mu.Lock()
	id := h.next
	h.next++
	h.subs[id] = &eventWaiter{pred: pred, ch: ch}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, id)
		h.mu.Unlock()
	}
}

func (h *eventHub) publish(ev response.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, sub := range h.subs {
		if sub.pred != nil && !sub.pred(ev) {
			continue
		}
		select {
		case sub.ch <- ev:
		default:
		}
	}
}

// readBatteryVia sends a vendor-specific battery read and waits for the 0x2F
// event the vendor layer synthesizes from its own response format.
func readBatteryVia(b *baseClient, send func() error) (response.Battery, error) {
	ev, err := b.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x2F },
		send)
	if err != nil {
		return response.Battery{}, err
	}
	if battery, ok := ev.Parsed.(response.Battery); ok {
		return battery, nil
	}
	return response.ParseBattery(ev.Raw)
}

// readVersionVia sends a vendor-specific version read and waits for 0x30.
func readVersionVia(b *baseClient, send func() error) (response.Version, error) {
	ev, err := b.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x30 },
		send)
	if err != nil {
		return response.Version{}, err
	}
	if version, ok := ev.Parsed.(response.Version); ok {
		return version, nil
	}
	return response.ParseVersion(ev.Raw)
}

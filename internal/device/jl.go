package device

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/constant"
	jl "github.com/hui1601/Quicky/internal/protocol/jl"
	"github.com/hui1601/Quicky/internal/response"
	"tinygo.org/x/bluetooth"
)

const (
	jlRetryTimeout = 2 * time.Second
	jlMaxRetries   = 3
)

// JLDialect selects how QCY settings ride RCSP.
type JLDialect byte

const (
	// JLDialectTunnel is new-JL: QCY blocks ride the 0xFF custom command.
	JLDialectTunnel JLDialect = iota
	// JLDialectAdv is old-JL: settings ride ADV opcodes.
	JLDialectAdv
)

// JLClient implements the Jieli RCSP protocol.
type JLClient struct {
	Adapter *bluetooth.Adapter
	MAC     bluetooth.MAC

	*baseClient
	dialect JLDialect

	mu      sync.Mutex
	sn      byte
	pending map[byte]*jlPending

	rxMu sync.Mutex
	rx   []byte
}

type jlPending struct {
	packet []byte
	tries  int
	timer  *time.Timer
}

// NewJLClient creates a new-JL (custom-command tunnel) client.
func NewJLClient(mac string) (*JLClient, error) {
	return NewJLClientWithDialect(mac, JLDialectTunnel)
}

// NewJLClientWithDialect creates a JL client for the selected dialect.
func NewJLClientWithDialect(mac string, dialect JLDialect) (*JLClient, error) {
	deviceMAC, err := bluetooth.ParseMAC(mac)
	if err != nil {
		return nil, err
	}
	return &JLClient{
		Adapter:    bluetooth.DefaultAdapter,
		MAC:        deviceMAC,
		baseClient: newBaseClient(deviceMAC.String()),
		dialect:    dialect,
		pending:    make(map[byte]*jlPending),
	}, nil
}

func (c *JLClient) Connect(ctx context.Context) error {
	c.baseClient.lifecycleMu.Lock()
	defer c.baseClient.lifecycleMu.Unlock()
	if c.baseClient.Connected() {
		return ErrAlreadyConnected
	}
	if c.Adapter != nil {
		_ = c.Adapter.Enable()
	}

	t, err := c.baseClient.dial(ctx, constant.JLServiceUUID.String())
	if err != nil {
		return err
	}
	if _, ok := t.char(constant.JLCommandUUID.String()); !ok {
		t.close()
		return errors.New("device: JL command characteristic (0x0001) not found")
	}
	if _, err := t.subscribeAll(ctx, constant.JLServiceUUID.String(), c.onNotification); err != nil {
		t.close()
		return err
	}

	c.baseClient.activate(t)
	c.baseClient.startBackground(c.runHandshake)
	return nil
}

func (c *JLClient) Disconnect() error {
	c.stopPending()
	c.baseClient.shutdown()
	return nil
}

func (c *JLClient) SendCommand(cmd *command.Command) error {
	if cmd == nil {
		return errors.New("device: nil command")
	}
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	if c.dialect == JLDialectAdv {
		if cmd.OperationCode == 0xFE {
			if len(cmd.Parameters) == 0 {
				return errors.New("device: 0xFE read without a command ID")
			}
			return c.readCommand(cmd.Parameters[0])
		}
		writes := jl.RouteSettings(cmd.OperationCode, cmd.Parameters)
		if len(writes) == 0 {
			return fmt.Errorf("device: QCY opcode 0x%02X is not supported on old-JL", cmd.OperationCode)
		}
		for _, write := range writes {
			if err := c.sendRCSP(write.Opcode, write.Param); err != nil {
				return err
			}
		}
		return nil
	}
	return c.sendRCSP(jl.OpcodeCustomCmd, jl.QCYBlock(cmd.OperationCode, cmd.Parameters))
}

func (c *JLClient) sendRCSP(opcode byte, payload []byte) error {
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	c.mu.Lock()
	sn := c.sn
	c.sn++
	packet := jl.BuildPacket(opcode, sn, payload)
	pending := &jlPending{packet: packet}
	c.pending[sn] = pending
	c.mu.Unlock()

	if err := c.baseClient.writeFrame(context.Background(), constant.JLCommandUUID.String(), packet, 0); err != nil {
		c.mu.Lock()
		if current := c.pending[sn]; current == pending {
			delete(c.pending, sn)
		}
		c.mu.Unlock()
		return err
	}
	c.scheduleRetry(sn, pending)
	return nil
}

func (c *JLClient) scheduleRetry(sn byte, pending *jlPending) {
	c.mu.Lock()
	if current := c.pending[sn]; current != pending {
		c.mu.Unlock()
		return
	}
	pending.timer = time.AfterFunc(jlRetryTimeout, func() { c.retry(sn) })
	c.mu.Unlock()
}

func (c *JLClient) retry(sn byte) {
	c.mu.Lock()
	pending, ok := c.pending[sn]
	if !ok {
		c.mu.Unlock()
		return
	}
	if !c.baseClient.Connected() || pending.tries >= jlMaxRetries {
		delete(c.pending, sn)
		c.mu.Unlock()
		return
	}
	pending.tries++
	packet := pending.packet
	c.mu.Unlock()

	if err := c.baseClient.writeFrame(context.Background(), constant.JLCommandUUID.String(), packet, 0); err != nil {
		c.mu.Lock()
		if current := c.pending[sn]; current == pending {
			delete(c.pending, sn)
		}
		c.mu.Unlock()
		return
	}
	c.scheduleRetry(sn, pending)
}

func (c *JLClient) resolve(sn byte) {
	c.mu.Lock()
	pending, ok := c.pending[sn]
	if ok {
		if pending.timer != nil {
			pending.timer.Stop()
		}
		delete(c.pending, sn)
	}
	c.mu.Unlock()
}

func (c *JLClient) stopPending() {
	c.mu.Lock()
	for sn, pending := range c.pending {
		if pending.timer != nil {
			pending.timer.Stop()
		}
		delete(c.pending, sn)
	}
	c.mu.Unlock()
}

func (c *JLClient) readCommand(cmdID byte) error {
	if c.dialect == JLDialectAdv {
		mask := jl.MaskAll
		if cmdID == 0x2F {
			mask = jl.MaskBattery
		}
		return c.sendRCSP(0xC1, jl.GetAdvMask(mask))
	}
	return c.sendRCSP(jl.OpcodeCustomCmd, []byte{0xFE, 0x01, cmdID})
}

func (c *JLClient) readEQNative() error {
	return c.sendRCSP(0x07, []byte{0xFF, 0x00, 0x00, 0x00, 0x10})
}

func (c *JLClient) WriteEQ(eqData []byte) error {
	if len(eqData) == 0 {
		return errors.New("device: EQ write needs at least the mode byte")
	}
	mode := eqData[0]
	return c.sendRCSP(0x08, jl.BuildEQParamData(mode, eqData[1:]))
}

// WriteKeyFunction sends the raw [keyId, funcId, ...] pairs. New-JL uses a
// framed 0x2B command; old-JL expands them into ADV op-2 writes.
func (c *JLClient) WriteKeyFunction(keyData []byte) error {
	if !c.baseClient.Connected() {
		return ErrNotConnected
	}
	if c.dialect == JLDialectAdv {
		return c.SendCommand(command.NewCommand(0x2B, keyData))
	}
	return c.sendRCSP(jl.OpcodeCustomCmd, jl.QCYBlock(0x2B, keyData))
}

// SetAncGain writes the ADV ANC gain register (old-JL setCurrentNoiseMode).
func (c *JLClient) SetAncGain(mode, minGain, maxGain, currentGain int) error {
	return c.sendRCSP(0xC0, jl.ModifyAdvLTV(0x0B, jl.NoiseModeData(mode, minGain, maxGain, currentGain)))
}

func (c *JLClient) SyncTime(t time.Time) error {
	return c.sendRCSP(0xC0, jl.BuildTimeSyncLTV(t.Unix()))
}

// ReadBattery issues the dialect-specific read and waits for the synthesized
// 0x2F event.
func (c *JLClient) ReadBattery() (response.Battery, error) {
	return readBatteryVia(c.baseClient, func() error { return c.readCommand(0x2F) })
}

func (c *JLClient) ReadVersion() (response.Version, error) {
	return readVersionVia(c.baseClient, func() error { return c.readCommand(0x30) })
}

func (c *JLClient) ReadEQ() ([]byte, error) {
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0xA1 },
		func() error { return c.readEQNative() })
	if err != nil {
		return nil, err
	}
	return ev.Raw, nil
}

func (c *JLClient) ReadKeyFunction() ([]byte, error) {
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x2B },
		func() error { return c.readCommand(0x2B) })
	if err != nil {
		return nil, err
	}
	return ev.Raw, nil
}

func (c *JLClient) ReadMaxEQCount() (byte, error) {
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x44 && len(ev.Raw) > 0 },
		func() error { return c.readCommand(0x44) })
	if err != nil {
		return 0, err
	}
	return ev.Raw[0], nil
}

// runHandshake reproduces QCYConnectManager$12$1: GetTargetInfo, ADV time
// sync, then the dialect-specific settings sweep after one second.
func (c *JLClient) runHandshake(ctx context.Context) {
	_ = c.sendRCSP(0x03, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0x00})
	_ = c.SyncTime(time.Now())

	if !sleepCtx(ctx, time.Second) {
		return
	}
	if c.dialect == JLDialectAdv {
		_ = c.readCommand(0x2F)
		if !sleepCtx(ctx, 20*time.Millisecond) {
			return
		}
		_ = c.readCommand(0x2B)
		return
	}
	_ = c.readCommand(0x44)
	for i, cmd := range []byte{0x2B, 0x2F, 0x10, 0x09, 0x18} {
		if !sleepCtx(ctx, time.Duration(10*(i+1))*time.Millisecond) {
			return
		}
		_ = c.readCommand(cmd)
	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (c *JLClient) onNotification(_ string, value []byte) {
	c.rxMu.Lock()
	c.rx = append(c.rx, value...)
	for {
		frame, consumed, err := jl.ExtractFrame(c.rx)
		if consumed > 0 {
			c.rx = append(c.rx[:0], c.rx[consumed:]...)
		}
		if err != nil {
			// Garbage or a bad trailer was dropped: keep draining. A partial
			// frame with nothing consumed needs more bytes.
			if errors.Is(err, jl.ErrIncomplete) && consumed > 0 {
				continue
			}
			break
		}
		c.rxMu.Unlock()
		c.processFrame(frame)
		c.rxMu.Lock()
	}
	// Bound a corrupt stream: keep only the trailing possible magic.
	if len(c.rx) > 4096 {
		c.rx = append(c.rx[:0], c.rx[len(c.rx)-3:]...)
	}
	c.rxMu.Unlock()
}

func (c *JLClient) processFrame(frame jl.Frame) {
	if frame.IsResponse() {
		if status, ok := frame.Status(); ok && status != 0 {
			// The official app drops non-zero status responses.
			return
		}
		if sn, ok := frame.Seq(); ok {
			c.resolve(sn)
		}
	}
	payload := frame.Payload()
	switch frame.Opcode {
	case jl.OpcodeCustomCmd:
		cmdID, params, err := jl.ParseCustomCommand(payload)
		if err != nil {
			c.emit(response.Event{Type: response.EventUnknown, Raw: frame.Raw, Error: err})
			return
		}
		c.emit(response.Dispatch(cmdID, params))
	case 0x07:
		raw := parseSysInfoEQ(payload)
		ev := response.Event{Type: response.EventJLEQ, CmdID: 0xA1, Raw: raw}
		ev.Parsed, ev.Error = response.ParseJLEQ(raw)
		c.emit(ev)
	case 0xC1, 0xC2:
		c.emitAdv(payload)
	default:
		c.emit(response.Event{Type: response.EventType(frame.Opcode), CmdID: frame.Opcode, Raw: payload})
	}
}

func (c *JLClient) emitAdv(payload []byte) {
	for _, attr := range jl.ParseAdvInfo(payload) {
		switch a := attr.(type) {
		case jl.BatteryAttr:
			c.emit(response.Dispatch(0x2F, []byte{a.Left, a.Right, a.Box}))
		case jl.DeviceNameAttr:
			c.emit(response.Dispatch(0x18, []byte(a.Name)))
		case jl.KeySettingsAttr:
			var pairs []byte
			for _, triplet := range a.Triplets {
				keyID, ok := jl.SideClicksToKeyID(triplet[0], triplet[1])
				if !ok {
					continue
				}
				pairs = append(pairs, keyID, jl.FuncFromJL(byte(triplet[2])))
			}
			if len(pairs) > 0 {
				c.emit(response.Dispatch(0x2B, pairs))
			}
		case jl.InEarAttr:
			c.emit(response.Dispatch(0x06, []byte{byte(a.Value)}))
		case jl.LanguageAttr:
			c.emit(response.Dispatch(0x19, []byte(a.Lang)))
		case jl.SleepModeAttr:
			value := byte(0x02)
			if a.Raw == 2 {
				value = 0x01
			}
			c.emit(response.Dispatch(0x10, []byte{value}))
		case jl.NoiseModeAttr:
			c.emit(response.Dispatch(0x0C, []byte{byte(a.Mode)}))
			raw := jl.NoiseModeData(a.Mode, a.MinGain, a.MaxGain, a.CurrentGain)
			ev := response.Dispatch(0xA2, raw)
			ev.Parsed, ev.Error = response.ParseJLNoiseMode(raw)
			c.emit(ev)
		case jl.VolumeBalanceAttr:
			c.emit(response.Dispatch(0x16, []byte{byte(a.Value)}))
		}
	}
}

// parseSysInfoEQ decodes GetSysInfo's EQ attribute [function, LTVs...] and
// returns [mode, gains...] with 0x7F ("no change") as 0 dB.
func parseSysInfoEQ(payload []byte) []byte {
	for i := 1; i+1 < len(payload); {
		length := int(payload[i])
		typ := payload[i+1]
		if length < 2 || i+length > len(payload) || i+3 > len(payload) {
			break
		}
		if typ == 0x04 {
			mode := payload[i+2]
			out := []byte{mode}
			// The reference implementation slices gains from the literal
			// offset 3 through i+2+length, clamped to the payload. Keep that
			// exact (quirky) window but never index past the buffer.
			start, end := 3, i+2+length
			if end > len(payload) {
				end = len(payload)
			}
			for idx := start; idx < end; idx++ {
				b := payload[idx]
				if b == 0x7F {
					out = append(out, 0)
				} else {
					out = append(out, b)
				}
			}
			return out
		}
		i += 1 + length
	}
	return nil
}

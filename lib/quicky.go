package quicky

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/device"
	"github.com/hui1601/Quicky/internal/utils"
)

// ErrUnsupported is returned when a vendor dialect cannot perform an
// operation.
var ErrUnsupported = errors.New("quicky: operation not supported by this vendor")

type Client struct {
	dev    device.Client
	mac    string
	vendor utils.VendorType

	events chan Event
	fwdMu  sync.Mutex
	stop   chan struct{}
}

// New creates a standard QCY device client.
// For vendor-specific devices, use NewWithVendor or NewFromScan.
func New(mac string) (*Client, error) {
	return NewWithVendor(mac, utils.VendorStandard)
}

// NewWithVendor creates a device client for the specified vendor type.
// The vendor type can be detected from advertisement data during scanning.
func NewWithVendor(mac string, vendor utils.VendorType) (*Client, error) {
	dev, err := device.NewClient(mac, vendor)
	if err != nil {
		return nil, err
	}
	return &Client{
		dev:    dev,
		mac:    mac,
		vendor: vendor,
		events: make(chan Event, 128),
	}, nil
}

// NewFromScan constructs a client from a scan result, selecting the vendor
// dialect and keeping the MAC separate from the control/other advertisement
// addresses.
func NewFromScan(result ScanResult) (*Client, error) {
	vendor := result.Vendor
	if vendor == utils.VendorUnknown {
		vendor = utils.VendorStandard
	}
	mac := result.BLEAddress
	if mac == "" {
		mac = result.Address.String()
	}
	return NewWithVendor(mac, vendor)
}

// Vendor reports the active dialect.
func (c *Client) Vendor() utils.VendorType { return c.vendor }

func (c *Client) Connect(ctx context.Context) error {
	err := c.dev.Connect(ctx)
	if errors.Is(err, device.ErrUnsupportedDevice) && c.vendor == utils.VendorStandard {
		// The peer exposed only the WuQi 0x7033 service. Retry once with the
		// WuQi fallback, like DeviceViewModel's UnsupportedDevice handler.
		if wuqiClient, werr := device.NewWuqiClient(c.mac); werr == nil {
			if cerr := wuqiClient.Connect(ctx); cerr == nil {
				c.dev = wuqiClient
				c.vendor = utils.VendorWuqi
				err = nil
			} else {
				err = cerr
			}
		}
	}
	if err != nil {
		return err
	}
	c.startEventForwarding()
	return nil
}

func (c *Client) Disconnect() error {
	return c.dev.Disconnect()
}

func (c *Client) Connected() bool { return c.dev.Connected() }

// MTU is the negotiated ATT MTU (not the payload size).
func (c *Client) MTU() int {
	if link, ok := c.dev.(device.LinkInfo); ok {
		return link.MTU()
	}
	return 23
}

// MaxPayload is the usable ATT payload for the negotiated MTU.
func (c *Client) MaxPayload() int {
	if link, ok := c.dev.(device.LinkInfo); ok {
		return link.MaxPayload()
	}
	return 20
}

// Events returns the client's event stream. The channel survives reconnects.
// Call it once and keep reading; Connect/Disconnect do not close it.
func (c *Client) Events() <-chan Event { return c.events }

func (c *Client) startEventForwarding() {
	c.fwdMu.Lock()
	if c.stop != nil {
		close(c.stop)
	}
	stop := make(chan struct{})
	c.stop = stop
	source := c.dev.Events()
	c.fwdMu.Unlock()

	go func() {
		for {
			select {
			case ev, ok := <-source:
				if !ok {
					return
				}
				select {
				case c.events <- fromInternalEvent(ev):
				case <-stop:
					return
				}
			case <-stop:
				return
			}
		}
	}()
}

func (c *Client) SyncTime(t time.Time) error {
	if syncer, ok := c.dev.(device.TimeSyncer); ok {
		return syncer.SyncTime(t)
	}
	return c.send(command.NewSyncTimeCommand(t))
}

func (c *Client) send(cmd *command.Command) error {
	return c.dev.SendCommand(cmd)
}

// SendRawCommand sends an arbitrary QCY command with raw parameters.
func (c *Client) SendRawCommand(cmdID byte, params []byte) error {
	return c.send(command.NewCommand(cmdID, params))
}

// ReadRaw reads a characteristic by UUID string (no caching, no framing).
func (c *Client) ReadRaw(uuid string) ([]byte, error) {
	raw, ok := c.dev.(device.RawGATT)
	if !ok {
		return nil, ErrUnsupported
	}
	return raw.ReadRaw(uuid)
}

// WriteRaw writes raw bytes to a characteristic by UUID string.
func (c *Client) WriteRaw(uuid string, data []byte) error {
	raw, ok := c.dev.(device.RawGATT)
	if !ok {
		return ErrUnsupported
	}
	return raw.WriteRaw(uuid, data)
}

// ReadState reads the bulk state characteristic 0x000F (standard/ZR).
func (c *Client) ReadState() ([]byte, error) {
	reader, ok := c.dev.(device.StateReader)
	if !ok {
		return nil, ErrUnsupported
	}
	return reader.ReadState()
}

// ReadSettings reads characteristic 0x000E (standard/ZR).
func (c *Client) ReadSettings() ([]byte, error) {
	reader, ok := c.dev.(device.StateReader)
	if !ok {
		return nil, ErrUnsupported
	}
	return reader.ReadSettings()
}

// ReadEQRaw reads characteristic 0x000B.
func (c *Client) ReadEQRaw() ([]byte, error) {
	reader, ok := c.dev.(device.EQReader)
	if !ok {
		return nil, ErrUnsupported
	}
	return reader.ReadEQ()
}

// ReadKeyFunctionRaw reads characteristic 0x000D (standard/ZR) or the JL
// native key-state read.
func (c *Client) ReadKeyFunctionRaw() ([]byte, error) {
	reader, ok := c.dev.(device.EQReader)
	if !ok {
		return nil, ErrUnsupported
	}
	return reader.ReadKeyFunction()
}

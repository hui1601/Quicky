package device

import (
	"context"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/response"
)

// Client is the common interface for all vendor-specific device clients.
type Client interface {
	Connect(ctx context.Context) error
	Disconnect() error
	Connected() bool
	Events() <-chan response.Event
	SendCommand(cmd *command.Command) error
	WriteEQ(eqData []byte) error
	ReadBattery() (response.Battery, error)
	ReadVersion() (response.Version, error)
	WriteKeyFunction(keyData []byte) error
}

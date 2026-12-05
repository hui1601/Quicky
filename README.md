# QuiCkY

[English](README.md) | [한국어](README.ko.md)

A Go library and three frontends for controlling QCY Bluetooth earbuds on Linux
over BLE GATT. It implements the standard QCY service, the JL/JL-NEW RCSP
dialects, ZR payloads, BES/H4 EQ, and the WuQi SoundProtocol3936 fallback, with
packet codecs matched to the reference Android client.

> **Status: codec parity, not hardware validation.** This project was developed
> without any QCY hardware to test against. Packet/framing behavior is
> unit-tested; live BLE behavior on real earbuds is still unverified. Use at your
> own risk.

## Frontends

| Frontend | Binary | What it is | Run |
|---|---|---|---|
| CLI | `quicky` | One command per connection, plus scanning and diagnostics | `go build -o quicky ./cmd/quicky` |
| TUI | `quicky-tui` | Keyboard-driven Bubble Tea console with six screens | `go build -o quicky-tui ./cmd/quicky-tui` |
| GUI | `quicky-gui` | Local web app on `127.0.0.1:8787` with a JSON API and SSE | `go build -o quicky-gui ./cmd/quicky-gui` |

Install the CLI directly:

```bash
go install github.com/hui1601/Quicky/cmd/quicky@latest
```

Requires Go 1.23.1+ and BlueZ on Linux. The process needs access to the system
D-Bus and the Bluetooth adapter (typically through the `bluetooth` group or as
root).

## Quick start

```bash
# Scan for nearby QCY advertisements
quicky scan --timeout 15s

# Connect, read battery/firmware, set ANC and volume
quicky device AA:BB:CC:DD:EE:FF info
quicky device AA:BB:CC:DD:EE:FF anc anc
quicky device AA:BB:CC:DD:EE:FF volume 70

# TUI
go run ./cmd/quicky-tui --device AA:BB:CC:DD:EE:FF

# GUI (opens http://127.0.0.1:8787)
go run ./cmd/quicky-gui
```

Vendor overrides are available when automatic routing is not enough:

```bash
quicky device --vendor jl-new AA:BB:CC:DD:EE:FF info
```

## Features

- **Discovery** — company ID `0x521C`, battery/charging (including models that
  hide the box slot), control/other MACs, vendor routing,
  duplicate-advertisement suppression.
- **Vendors** — STANDARD (`0xA001`), JL / JL-NEW (RCSP tunnel and ADV dialects),
  ZR (raw EQ/key/time payloads), BES (standard service plus H4 EQ), WuQi
  (SoundProtocol3936, including the `0x7033` fallback).
- **Commands** — ANC (`0x0C`/`0x17`), volume, wearing/ear-tip fit, power manager,
  LED, music/alarm, spatial audio, LDAC, key mappings, time sync, and raw
  command/characteristic I/O.
- **EQ** — parametric v1 (`0x20`) and v2 (`0x22`/`0x46`/`0x47`) writes with the
  reference app’s rounding, sorting and 20-band cap; raw `0x000B` writes; the
  125/127-byte BES H4 codec.
- **Connection lifecycle** — two connect attempts within 40 s, serialized GATT
  operations with per-command coalescing, all notify/indicate characteristics,
  negotiated MTU reporting, and exactly one `EventConnected`/`EventDisconnected`
  per transition, including remote link loss.
- **Catalog** — 248 embedded products keyed by advertisement vendor ID, including
  vendor type and EQ protocol metadata.

## Architecture at a glance

```mermaid
flowchart TD
    CLI["cmd/quicky"] --> LIB["lib<br/>public façade"]
    TUI["cmd/quicky-tui"] --> LIB
    GUI["cmd/quicky-gui"] --> LIB
    LIB --> DEV["internal/device<br/>BlueZ transport · clients · queue"]
    LIB --> DISC["internal/discovery<br/>advertisement scan · vendor routing"]
    LIB --> PROD["internal/product<br/>248-product catalog"]
    DEV --> PROTO["internal/protocol<br/>JL · WuQi · ZR codecs"]
    DEV --> CMD["internal/command + internal/response<br/>QCY builders · typed parsing"]
    DEV --> UTIL["internal/utils<br/>manufacturer data parsing"]
    DISC --> UTIL
```

The library never imports a frontend. Frontends depend only on `lib` and probe
capabilities (`SupportsParametricEQ`, `SupportsRawGATT`, `HasWuqiChannel`,
`MTU`) rather than switching on vendor strings. See
[docs/architecture.md](docs/architecture.md) for transport/lifecycle details.

## Library example

```go
package main

import (
	"context"
	"fmt"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func main() {
	client, err := quicky.NewWithVendor("AA:BB:CC:DD:EE:FF", quicky.VendorStandard)
	if err != nil {
		panic(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		panic(err)
	}
	defer client.Disconnect()

	go func() {
		for ev := range client.Events() {
			if ev.Type == quicky.EventDisconnected {
				return
			}
			fmt.Printf("event cmd=0x%02X raw=%X\n", ev.CmdID, ev.Raw)
		}
	}()

	_ = client.SetNoiseCancelMode(quicky.NoiseCancelANC)
	battery, err := client.ReadBattery()
	if err == nil {
		fmt.Printf("L=%d%% R=%d%% case=%d%%\n",
			battery.Left.Level, battery.Right.Level, battery.Case.Level)
	}
}
```

`NewFromScan(result)` selects the vendor dialect from a scan result. The
library also exposes raw GATT reads/writes, state/settings/EQ/key reads,
parametric and BES EQ helpers, and WuQi sound-command helpers. Existing
`New`/`NewWithVendor` calls remain source-compatible.

## Testing

```bash
gofmt -l cmd internal lib
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./internal/gui ./internal/tui
go run ./cmd/quicky help
go run ./cmd/quicky-tui --snapshot
```

Hardware-free tests cover standard packet builders/parsers, EQ v1/v2/BES codecs,
JL RCSP/ADV frames, WuQi framing/checksums, ZR layout/coefficients,
manufacturer data/MAC scrambling, vendor detection, the product catalog,
transport queues/events, and remote-disconnect state transitions.

## Documentation

- [CLI reference](docs/cli.md) — all commands, flags, exit codes, examples
- [TUI guide](docs/tui.md) — screens, keybindings, lifecycle
- [GUI guide](docs/gui.md) — flags, panels, HTTP API, SSE, security
- [Architecture](docs/architecture.md) — package map, transport, vendor routing
- [Protocol reference](docs/protocol.md) — wire formats and commands
- [GATT services](docs/service.md) — characteristic UUIDs
- [Verification report](VERIFICATION_REPORT.md) — what is tested vs. unverified

## Hardware status

Implemented against the reference Android client and unit-tested: framing,
command payloads, EQ codecs, checksums and parser behavior. Not yet verified on
real hardware: the actual ATT write procedure, CCCD/notify results, MTU
negotiation, firmware acceptance of commands/EQ, JL fragmentation/reassembly,
WuQi status handling, ZR DSP output, and real remote link loss.

## Disclaimer

This is a hobby project, not a product. Hobbies are allowed to be bad.

It contains 248 product entries, five chipset dialects, three frontends, and
zero hardware tests. The ratio is intentional.

AI wrote most of the code. A human read part of it. The tests check the code
against assumptions the same AI made. The tests pass. That is the entire
verification.

This project has never been connected to the earbuds it controls. It has not
made them produce a sound, change a mode, or update a setting. The codec tests
pass; the build passes; the earbuds have not been tested.

The CLI exposes 67 commands. None has changed a setting on real earbuds.

The architecture diagram is accurate: ten arrows, none pointing at an earbud.
This is not a mistake. The project has never connected to one.

The commands are undocumented and reverse-engineered. A wrong command can leave
the earbuds unresponsive or drain the battery.

QCY has not endorsed this project. QCY has not been asked.

If the earbuds stop working, the official QCY app is the recommended recovery
method. That method is also untested here.

No warranty, no liability, no support, no refund. The price is zero; the refund
is zero; the number of hardware tests is zero. This is the only consistent part
of the project.

Licensed under the WTFPL: do what the fuck you want. The author did.

Maintenance happens when the author uses QCY earbuds. When the author stops,
the project stops. There is no plan for this.

## License

WTFPL v2 — Do What The Fuck You Want To Public License. See [LICENSE](LICENSE).

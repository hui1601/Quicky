# Architecture

Quicky is a Go library with three frontends. The dependency direction is
one-way: frontends depend on `lib`, `lib` depends on the internal core, and the
core never imports a frontend.

```mermaid
flowchart TD
    CLI["cmd/quicky"] --> LIB["lib<br/>public façade"]
    TUI["cmd/quicky-tui"] --> LIB
    GUI["cmd/quicky-gui"] --> LIB
    LIB --> DEV["internal/device<br/>BlueZ transport · clients · queue"]
    LIB --> DISC["internal/discovery<br/>advertisement scan · vendor routing"]
    LIB --> PROD["internal/product<br/>248-entry catalog"]
    DEV --> PROTO["internal/protocol<br/>JL · WuQi · ZR codecs"]
    DEV --> CMD["internal/command + internal/response<br/>QCY builders · typed parsing · dispatch"]
    DEV --> UTIL["internal/utils<br/>manufacturer-data parsing"]
    DISC --> UTIL
```

## Package map

| Package | Responsibility |
|---|---|
| `lib` | Public `Client`, scanner, events, capability helpers, codec aliases. Source-compatible façade; no BLE policy of its own. |
| `internal/device` | BlueZ transport, connection lifecycle, operation queue, event hub, vendor clients, routing. |
| `internal/protocol/jl` | JL RCSP framing, ADV LTV parsing, old-JL routing. |
| `internal/protocol/wuqi` | SoundProtocol3936 framing, 38-command table, QCY↔WuQi mapping. |
| `internal/protocol/zr` | ZR 144-byte EQ coefficients, key remap, time payload. |
| `internal/command` | Standard QCY command builders and EQ/BES codecs. |
| `internal/response` | Packet parsing, typed event dispatch, payload decoders. |
| `internal/discovery` | Advertisement scan, deduplication, vendor routing inputs. |
| `internal/utils` | Manufacturer-data parsing and vendor detection. |
| `internal/product` | Embedded 248-entry catalog; tolerant JSON decoding. |
| `internal/gui`, `internal/tui` | Frontend sessions/state/rendering; not imported by the core. |
| `cmd/*` | Process entry points and argument/flag handling. |

## Transport and lifecycle

`internal/device/transport.go` talks to BlueZ over a private godbus system
connection. tinygo is still used for adapter enable/scanning only.

- **Connect**: BlueZ `Device1.Connect` with two attempts inside a 40 s budget,
  then services-resolved polling with discovery retries. Any failure closes the
  bus and device. The negotiated ATT MTU is read from the characteristic `MTU`
  property.
- **Writes**: the ATT procedure is chosen from the BlueZ characteristic flags
  (`write` → Write Request, otherwise Write Command), matching the Android
  reference. Commands are never silently downgraded.
- **Serialization**: one outstanding read/write at a time in `base.go`; framed
  writes coalesce by command ID except `0xFE` reads.
- **Notifications**: every notify/indicate characteristic of the selected
  service is subscribed via `StartNotify`; BlueZ owns the CCCD.
- **Events**: `baseClient` publishes to a public channel and an internal waiter
  hub. The channel survives reconnects. Waiter predicates let read APIs wait
  for a specific command without consuming the public stream.
- **Remote loss**: `Device1.PropertiesChanged` (`Connected:false`) and
  `ObjectManager.InterfacesRemoved` for the Device1 object schedule an
  asynchronous teardown. It closes the queue (`ErrDisconnected`), marks the
  client disconnected, and emits exactly one `EventDisconnected`. Explicit
  disconnect and stale transport callbacks share the same idempotent path.

## Vendor routing

`internal/device/factory.go` selects a client from `utils.DetectVendor`:

| Vendor | Detection | Client |
|---|---|---|
| JL_NEW | `(v & 0x80F0) == 0x8070` | RCSP custom-command tunnel |
| JL | `(v & 0xF0) == 0x70` or `0x0200` | RCSP ADV opcodes |
| ZR | `(v & 0xF0) == 0x90` | Standard client + raw EQ/key/time |
| BES | `(v & 0xF0) == 0xD0` | Standard client + H4 EQ codecs |
| STANDARD | everything else | Service `0xA001` |

The JL dialect is an enum (`JLDialectTunnel`/`JLDialectAdv`), not a boolean
flag. A standard client that finds only the WuQi `0x7033` service returns
`ErrUnsupportedDevice`; `lib.Client.Connect` retries once with `WuqiClient`.
ZR embeds the standard client and overrides EQ, key writes and time sync.

## Codec boundaries

- Builders never know about BLE; they return bytes (`internal/command`).
- Vendor framing lives in `internal/protocol/*` and is unit-tested without a
  device.
- `internal/response` turns payload bytes into typed events and preserves
  unknown payloads raw.
- Device clients are the only code that knows about characteristic UUIDs,
  service layout, queues and connection state.
- `lib` exposes aliases/helpers for these types and hides `internal/**` from
  external imports while keeping the public surface usable.

## Adding a frontend

1. Import `github.com/hui1601/Quicky/lib` only; never `internal/**`.
2. Use `quicky.New`, `NewWithVendor`, or `NewFromScan` (`ScanResult` carries the
   BLE address, control/other MACs, vendor and product).
3. Start one reader for `Client.Events()` after a successful `Connect`. Treat
   `EventConnected`/`EventDisconnected` as state transitions, not errors.
4. Probe capabilities instead of switching on vendor strings:
   `SupportsParametricEQ`, `SupportsRawGATT`, `HasWuqiChannel`, `MTU`,
   `ReadState`, `ReadEQ`, `ReadKeyFunctionRaw`.
5. Serialize user actions at the frontend boundary; the library serializes BLE
   operations internally but does not implement UI retry/backoff or
   auto-reconnect.
6. Keep platform concerns (foreground services, widgets, HTTP, terminal state)
   in the frontend. See [cli.md](cli.md), [tui.md](tui.md), [gui.md](gui.md).

Protocol details are in [protocol.md](protocol.md); characteristic UUIDs are
in [service.md](service.md).

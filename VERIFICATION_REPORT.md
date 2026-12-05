# Verification Report

## Scope

This report covers the Go core (`internal/**`, `lib/**`) and the three
frontends (`cmd/quicky`, `cmd/quicky-tui`, `cmd/quicky-gui`, `internal/tui`,
`internal/gui`) aligned against the reference Android client in
`/data/projects/AndroidStudioProjects/QuickyAndroid`. The core was owned by
this workstream; frontend code is validated as a dependency consumer and is
documented from its source of truth.

No QCY hardware is attached. Everything below is codec/behavior parity plus
hardware-free unit tests. Live BLE behavior on real earbuds remains
unverified; the report separates those claims explicitly.

## Baseline (before edits)

| Command | Result |
|---|---|
| `go build ./...` | pass |
| `go vet ./...` | pass |
| `go test ./...` | pass, but **no test files existed** |
| Working tree | dirty: partially rewritten device stubs, staged deletions from earlier experiments |

The pre-existing `internal/device` vendor clients were stubs (`JL`, `WuQi`,
`ZR`) and the standard client printed debug lines to stderr, only subscribed to
`0x1002`, and used a 10 s hardcoded CLI timeout.

## What was fixed

### Linux / BlueZ transport

- **Write procedure.** Verified against BlueZ 5.85 `src/gatt-client.c`: with an
  empty options dictionary, `WriteValue` selects Write Request when the
  characteristic advertises `write`, otherwise Write Command. tinygo's
  `WriteWithoutResponse` passes empty options, so it was not forcing a
  no-response write. The new transport sets `type` explicitly from the BlueZ
  characteristic flags, matching `QcyGattClient.writeCharacteristic`.
- **Transport ownership.** Replaced tinygo GATT calls with a direct godbus
  transport: cancellable connect, two attempts inside a 40 s budget,
  services-resolved polling with three discovery rounds, full teardown on any
  failure, negotiated MTU read from the `MTU` property, and per-connection
  isolation (private bus connection).
- **Serialization and coalescing.** One-outstanding-operation queue for reads
  and writes; framed writes coalesce by command ID, `0xFE` exempt.
- **Notifications.** Every notify/indicate characteristic of service `0xA001`
  is subscribed through `StartNotify` (BlueZ owns the CCCD); failures are
  collected per characteristic. The opportunistic `0x7033` service is attached
  with its `0x2001`/`0x2002` characters.
- **Read routing.** `0x0007` version, `0x0008` battery, `0x000F` bulk state and
  `0x000E` settings produce the same events as `QcyGattClient.handleRead`
  (settings → synthetic `0x06`, state → `0x06`/`0x0A`).
- **Lifecycle.** Disconnect is idempotent, cancels the operation queue, stops
  retry timers, completes waiters with `ErrDisconnected`, and leaves the public
  event channel usable for reconnect.
- **Remote link loss.** The signal loop also watches
  `org.bluez.Device1.PropertiesChanged` for this device path and
  `ObjectManager.InterfacesRemoved` for the Device1 object. A lost link
  schedules the same teardown as an explicit disconnect in a goroutine (never
  on the signal loop), closes pending operations with `ErrDisconnected`, marks
  the client disconnected, and emits exactly one `EventDisconnected`. A
  one-shot guard plus the `closed`/`wasConnected` state makes repeated remote
  signals and a later explicit disconnect silent.

### Standard protocol

- Ear-tip fit `0x11` is now three identical bytes (`1` start, `0` stop).
- Added the app-equivalent power-manager builder (`0x14`, minutes + two zero
  bytes) and the `0x44` max-EQ-count query.
- Parametric EQ codec matches `Protocol.kt`: 6-byte v1 / 7-byte v2 strides,
  master gain truncated, band gain and Q rounded, unclamped; custom preset type
  `2`; bands sanitized (20 Hz–20 kHz, Q > 0), sorted ascending, capped at 20.
- BES/H4 codec: 125-byte `SET_EQ_SETTING` builder and 127-byte
  `GET_EQ_SETTING` parser; the standard EQ-read path auto-detects the BES frame
  before falling back to the simple layout.
- Typed parsing for every payload the app consumes: battery, version, volume,
  tone volume, ANC setting/wear, wearing detection, ear-tip fit, parametric EQ,
  key functions, LED effect, alarm list, music status/info, sync/rename strings.
  One-byte unknown commands keep their value; longer unknown packets keep their
  raw bytes. Unknown command IDs are never dropped.
- EQ-characteristic reads expose signed dB*10 gains and the 13-byte
  `currentMode` rule; key-function reads expose parsed pairs.

### Vendors

- **JL / JL-NEW.** Real RCSP framing (`FE DC BA … EF`), sequence numbers,
  2 s × 3 retry, notification reassembly with magic resync, strict custom
  command blocks, new-JL 0xFF tunnel, old-JL ADV opcode routing and masks,
  connect handshake, SetSysInfo EQ writes, native EQ reads, ADV attribute
  parsing (battery, name, keys, in-ear, language, sleep, ANC gain, balance).
- **WuQi.** Full 38-entry command table, `70 33 FF` framing with unsigned
  checksum, response parsing with status gating, QCY↔WuQi set/read mappings,
  bidirectional parameter adaptation, ANC six-byte payload, CHANGE_EQ mirroring,
  hidden spatial-audio/hearing-protection commands, and a WuQi-only client plus
  the standard-client diagnostics bridge.
- **ZR.** 144-byte biquad EQ builder (Q10.21 coefficients, per-band checksum,
  `5A 5A` trailer, optional frequencies, trailing checksum), key-id remap, and
  raw `0x000E` epoch time sync over the standard client.
- **BES.** Standard client; H4 EQ specifics are in the command codec.

### Discovery and catalog

- Manufacturer-data parsing matches `AdvertisementParser`: 20-byte minimum,
  charging flag cleared for levels outside 1–100, hidden box battery for the
  0xBC0 family and 0x4D17, zero-padded MAC offsets, other-MAC fallback.
- Scanner reports BLE address, control MAC, other MAC, vendor and product, and
  deduplicates repeated identical advertisements while still forwarding changed
  battery/state payloads. Company `0x05D6` (watches) is ignored, as in the app.
- Product catalog merged from 199 to **248** entries. Added `vendorType`,
  `modelId` (tolerant of the catalog's mixed string/number/null encoding) and
  EQ `protocol`/`presetIndexes`. Images/colors are intentionally omitted.
  `modelId` decoding is collision-free: a string, number or null all load
  without breaking the database.

### Library façade

- `NewFromScan` and automatic standard→WuQi fallback on
  `ErrUnsupportedDevice`.
- Capability helpers: `MTU`/`MaxPayload`, `SupportsParametricEQ`,
  `SupportsRawGATT`, `HasWuqiChannel`, `ReadRaw`/`WriteRaw`,
  `SendRawCommand`, `ReadState`/`ReadSettings`, `ReadEQRaw`,
  `ReadKeyFunctionRaw`/`ReadKeyMappings`, `ReadMaxEQCount`, parametric/BES EQ,
  WuQi sound frames/commands.
- One stable event channel per client, started once per successful connection;
  the channel survives reconnects. Events carry the source characteristic.
- Existing exported methods and constants were kept source-compatible.

## Tests (hardware-free)

| Package | Coverage |
|---|---|
| `internal/command` | packet pack/parse, every standard builder golden frame, EQ v1/v2, parametric rounding/sanitize/custom body, BES 125 build + 127 parse, key/LED |
| `internal/response` | battery/version, strict parametric parsing, EQ-characteristic sign handling, unknown-packet preservation, music/alarm/key, ANC wear |
| `internal/protocol/jl` | RCSP frames, reassembly/resync, response headers, strict custom blocks, ADV LTV parse, old-JL routing, EQ param data, key/noise helpers |
| `internal/protocol/wuqi` | frame/checksum, response/status/checksum/prefix handling, 38-command table, QCY↔WuQi adaptation, EQ payload, toggles |
| `internal/protocol/zr` | time payload, key remap, biquad identity/sign, 144-byte layout/checksum/frequencies, EQ read |
| `internal/device` | MAC normalization, queue coalescing/drain, event-hub predicates, JL EQ window, remote-disconnect classification and exactly-one `EventDisconnected` |
| `internal/utils` | manufacturer data, charging rules, hidden box, MAC scramble/padding, vendor masks |
| `internal/product` | 248 entries, H4 BES protocol, newly merged model |

## Frontends

| Frontend | Entry point | Notes |
|---|---|---|
| CLI | `cmd/quicky` | `registry.go` + `commands_*.go`; 67 device commands; scan and listen; `--vendor`/`--timeout`; exit codes 0/1/2 |
| TUI | `cmd/quicky-tui`, `internal/tui` | Bubble Tea/Lip Gloss; Dashboard/Devices/Noise/Audio/Toggles/Events; `--device`, `--vendor`, `--timeout`, `--snapshot` |
| GUI | `cmd/quicky-gui`, `internal/gui` | Local web app on `127.0.0.1:8787`; JSON API + SSE; embedded assets |

The CLI command surface is generated from `cmd/quicky/registry.go` and
`usage.go`; [docs/cli.md](docs/cli.md) mirrors that table. TUI bindings are
documented from `internal/tui/update.go`/`view.go` in
[docs/tui.md](docs/tui.md). GUI routes, command names and SSE behavior are
documented from `internal/gui/server.go`/`api.go`/`command.go` in
[docs/gui.md](docs/gui.md).

## Final commands and results

Final full-tree verification (all frontends included):

```
gofmt -l cmd internal lib                  # no output
go build ./...                             # exit 0
go vet ./...                               # exit 0
go test -count=1 ./...                     # all packages ok
go test -race -count=1 ./internal/gui ./internal/tui
                                           # both ok
go run ./cmd/quicky help                   # exit 0
go run ./cmd/quicky-tui --snapshot         # exit 0, one frame
go mod tidy -diff                          # clean
```

Documentation added: `docs/cli.md`, `docs/tui.md`, `docs/gui.md`,
`docs/architecture.md`. Updated: `README.md`, `README.ko.md`,
`VERIFICATION_REPORT.md`.

## Hardware-unverified claims

These are implemented from the Android source but have not been exercised on
earbuds:

- Actual ATT write procedure selection per characteristic, and CCCD/StartNotify
  results.
- MTU negotiation: BlueZ exposes the negotiated value; the app's explicit
  `requestMtu(512)` has no client-side BlueZ D-Bus equivalent, so the core reads
  and reports the value BlueZ negotiated.
- Standard commands and EQ writes on real firmware.
- JL RCSP retry/reassembly under fragmented notifications, old-JL ADV paths,
  and JL native EQ parsing (the slice window is intentionally replicated from
  the app, including its quirks).
- WuQi checksum/status acceptance and hidden command behavior.
- ZR coefficient math on the device DSP (only packet layout and math are
  tested).
- Manufacturer-data edge cases beyond the fixtures.

## Behaviors not ported (and why)

- **Foreground service, widget, Compose UI, auto-reconnect loop, battery
  polling, ANC throttle.** These are Android process/UI concerns. The library
  now surfaces remote loss through `EventDisconnected`; scheduling the 3 s
  reconnect loop remains a frontend responsibility.
- **Explicit MTU request.** Not available through BlueZ's client D-Bus API;
  the core reports the negotiated MTU instead.
- **Airoha/RTK OTA surfaces.** The reference router keeps those families on the
  standard settings client; this core does the same and does not implement OTA.
- **WuQi EQ-information response decoding.** The reference ViewModel does not
  decode it either.
- **Automatic WuQi sound-response mapping in the standard client.** The
  reference GATT client emits raw `0x2002` notifications and the ViewModel
  decodes them; this core emits raw notifications and exposes
  `ParseWuqiSoundResponse`/`SendWuqiSoundCommand` so frontends can do the same
  without reimplementing the codec.
- **Product images/colors/animations.** Intentionally excluded to keep the
  embedded catalog small.

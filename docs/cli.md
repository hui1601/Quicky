# CLI reference — `quicky`

`quicky` is the non-interactive frontend. It scans for QCY advertisements,
connects to one device per invocation, runs exactly one command, and exits.

## Build and install

```bash
go install github.com/hui1601/Quicky/cmd/quicky@latest
# or from a checkout
go build -o quicky ./cmd/quicky
```

Requires Linux with BlueZ. See the project README for prerequisites.

## Usage

```
quicky scan [--timeout 10s]
quicky device [--vendor <type>] [--timeout 45s] <mac> <command> [args...]
quicky help
quicky device help
```

- `quicky help` and `quicky device help` exit 0.
- Device options must precede the MAC; everything after the MAC belongs to the
  device command.
- `--vendor` accepts `standard` (default), `qcy`, `jl`, `jieli`, `jl-new`,
  `jieli-new`, `zr`, `zhongke`, `bes`, `wuqi`, `airoha`, `xiaomi`.
  `standard`/`qcy` use service `0xA001`; `jl` selects the old-JL ADV dialect;
  `jl-new` selects the RCSP custom-command tunnel.
- `--timeout` is a Go duration for the connect call (default `45s`).
- Numbers accept decimal or `0x`-prefixed hex.
- EQ gains are dB; Q is a plain multiplier.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Runtime failure: Bluetooth unavailable, connection/read/write failure |
| 2 | Invalid usage: unknown command, bad flag, wrong argument count/range |

## `quicky scan`

```
quicky scan [--timeout 10s]
```

Scans for company ID `0x521C`, prints one line per new BLE address, and stops
after `--timeout` (default `10s`) or Ctrl-C. Output includes RSSI, catalog
model, and advertisement battery when present.

```bash
quicky scan --timeout 15s
```

## `quicky device`

```
quicky device [--vendor <type>] [--timeout 45s] <mac> <command> [args...]
```

Connects to `AA:BB:CC:DD:EE:FF` (hyphens also accepted), executes one command,
then disconnects. A command that only reads or writes on the device prints its
result; connection failures exit 1.

### Device information

| Command | Description |
|---|---|
| `info` | Show firmware version and battery levels |
| `version` | Show firmware version |
| `battery` | Show battery levels |
| `caps` | Show negotiated link limits and protocol capabilities |

### Noise control

| Command | Description |
|---|---|
| `anc <off\|anc\|outdoor\|transparency>` | Set noise cancellation mode |
| `anc-custom <scene> <level> [depth]` | Set custom ANC scene (silent, working, noisy, transparency) |
| `noise-value <0-254>` | Set ANC depth value |

### Audio

| Command | Description |
|---|---|
| `volume <level\|left> [right]` | Set volume (0-100; one value sets both ears) |
| `tone-volume <0-100>` | Set tone/notification volume |
| `latency <on\|off>` | Set low latency mode |
| `low-latency <on\|off>` | Alias for latency |
| `ldac <on\|off>` | Enable or disable LDAC |
| `adaptive-eq <on\|off>` | Enable or disable adaptive EQ |
| `spatial <on\|off>` | Enable or disable spatial audio |
| `focus <on\|off>` | Enable or disable focus mode |
| `env <on\|off\|state>` | Set environment adaptation |
| `music-mode <0-255>` | Set music mode |
| `play-mode <0-255>` | Set play mode |
| `balance <0-100>` | Set sound balance (0 left, 50 center, 100 right) |
| `tws <on\|off>` | Enable or disable TWS |
| `music-control <0-255>` | Send a music control action |

### Wearing and fit

| Command | Description |
|---|---|
| `in-ear <on\|off>` | Enable or disable in-ear detection |
| `in-ear-sensitivity <0-2>` | Set in-ear detection sensitivity (0 low, 1 medium, 2 high) |
| `wearing <on\|off> [musicIndex] [ancIndex]` | Set wearing detection (indices default to 1) |
| `wearing-v2 <on\|off> [musicIndex] [ancIndex] [tone]` | Set wearing detection v2 with tone toggle |
| `earfit <start\|stop>` | Start or stop the ear-tip fit test |

### LED and power

| Command | Description |
|---|---|
| `led <on\|off>` | Enable or disable the LED indicator switch |
| `led-mode <on\|off>` | Set LED mode |
| `led-effect <speed> <brightness> <effect> <r,g,b>...` | Set LED effect speed, brightness, effect and colors |
| `light-flash <on\|off>` | Find earphone / light flash |
| `sleep <on\|off>` | Enable or disable sleep mode |
| `standby <0-255>` | Set standby state |
| `auto-off <0-65535>` | Set auto power-off time in minutes |
| `power-manager <reserveTime> <currentTime>` | Set auto power-off reserve and current time |

`led-effect` takes one or more RGB triplets, for example `255,0,0 0,0,255`.

### Equalizer

| Command | Description |
|---|---|
| `eq-read [v1\|v2]` | Read the parametric EQ (v2 = 0x22, v1 = 0x20) |
| `eq-set <index> <masterGain> <freq:gain:q[:type]> ...` | Set parametric EQ v2 (max 20 bands) |
| `eq-preset <index> <masterGain> <gain1..gain10>` | Set a 10-band parametric preset via EQ v1 |
| `eq-left <index> <masterGain> <freq:gain:q[:type]> ...` | Set left-channel parametric EQ |
| `eq-right <index> <masterGain> <freq:gain:q[:type]> ...` | Set right-channel parametric EQ |
| `eq-direct <type> <hex bytes>` | Write raw bytes to the EQ characteristic |
| `max-eq-count` | Read the device's custom EQ band limit |

`eq-read` waits up to 5 s for a `0x20`/`0x22`/`0x46`/`0x47` response and prints
frequencies, gains in dB, Q and (for v2) the filter type.

Band syntax is `freq:gain:q[:type]`; frequencies are 20–20000 Hz, gains
−12.7…+12.7 dB, Q 0.01–655.35. Filter types: `low-shelf`, `tilt`, `peaking`
(default), `high-pass`, `low-pass`, or numeric `0`–`4`.

```bash
quicky device AA:BB:CC:DD:EE:FF eq-set 0 -2.0 100:3:0.7 1000:-2:1.4:peaking
quicky device AA:BB:CC:DD:EE:FF eq-preset 1 0 3 2 1 0 -1 -2 -2 -1 0 1
quicky device AA:BB:CC:DD:EE:FF eq-read v2
```

### Controls and time

| Command | Description |
|---|---|
| `key-read` | Read key mappings (requests 0x2B) |
| `key-set <key:func> ...` | Write key mappings (names or numeric ids) |
| `sync-time` | Synchronize the device clock to the current time |
| `alarm-add <id> <hour> <minute> <cycle>` | Add an alarm |
| `alarm-delete <id>` | Delete an alarm |
| `alarm-edit <id> <on\|off> <hour> <minute> <cycle> <index>` | Edit an alarm |
| `ai <0-255>` | Trigger an AI action |
| `custom-eq-test <on\|off\|state>` | Set custom EQ test state |
| `game-config <0-255>` | Set game mode configuration |
| `tone <0-255>` | Play a tone by id |
| `take-photo <0-255>` | Send a remote shutter action |
| `test-mode <on\|off>` | Enable or disable test mode |
| `audio-language <language>` | Set the voice prompt language |

`key-set` accepts up to 127 `key:function` pairs. Key names include
`left-single`, `right-single`, `left-double`, `right-double`, `left-triple`,
`right-triple`, `left-quad`, `right-quad`, `left-long`, `right-long`, their
`music-*` aliases, and the `voice-*` call-mode variants. Function names include
`none`, `play-pause`, `previous` (`prev`), `next`, `voice-assistant`,
`volume-up`, `volume-down`, `game-mode`, `answer-call`, `reject-call`,
`hold-call`, `redial`; numeric ids are also accepted.

```bash
quicky device AA:BB:CC:DD:EE:FF key-set left-single:play-pause right-long:next
quicky device AA:BB:CC:DD:EE:FF alarm-add 1 7 30 0x3E
```

### Music library

| Command | Description |
|---|---|
| `music-status <id> <playing\|paused> [playMode]` | Report music playback status |
| `music-info <startToneId> <musicId>:<total>...` | Set music library file metadata |

### Diagnostics

| Command | Description |
|---|---|
| `req <cmdId>` | Send a RequestData (0xFE) command |
| `listen [--timeout <duration>]` | Stream device events until Ctrl-C or timeout |
| `raw <hex bytes>` | Send a raw command (first byte is cmdId, rest are params) |
| `read-state` | Read state characteristic 0x000F |
| `read-settings` | Read settings characteristic 0x000E |
| `read-eq-raw` | Read EQ characteristic 0x000B |
| `read-key-raw` | Read key-function characteristic 0x000D |

`listen` runs until Ctrl-C by default (`--timeout` defaults to `0`). Pass
`--timeout 30s` to stop automatically. It prints one line per event and exits
after `EventDisconnected`.

```bash
quicky device AA:BB:CC:DD:EE:FF listen --timeout 30s
quicky device AA:BB:CC:DD:EE:FF raw 0C 01
quicky device AA:BB:CC:DD:EE:FF req 0x22
quicky device AA:BB:CC:DD:EE:FF read-state
```

### Device administration

| Command | Description |
|---|---|
| `rename <name>` | Rename the device |
| `reset` | Reset to default settings |
| `pairing-clear` | Clear pairing information |
| `factory-reset` | Perform a factory reset |

## Examples

```bash
# Discover and inspect
quicky scan --timeout 15s
quicky device AA:BB:CC:DD:EE:FF info
quicky device AA:BB:CC:DD:EE:FF battery
quicky device AA:BB:CC:DD:EE:FF caps

# Noise and audio
quicky device AA:BB:CC:DD:EE:FF anc anc
quicky device AA:BB:CC:DD:EE:FF anc-custom transparency 7 40
quicky device AA:BB:CC:DD:EE:FF volume 70
quicky device AA:BB:CC:DD:EE:FF latency on

# Vendor override for a direct connection
quicky device --vendor jl-new AA:BB:CC:DD:EE:FF info
```

See [protocol.md](protocol.md) for wire formats and [service.md](service.md)
for characteristic UUIDs.

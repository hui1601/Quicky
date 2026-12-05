# TUI — `quicky-tui`

Keyboard-driven terminal console built with Bubble Tea and Lip Gloss. It owns
one BLE session at a time, scans or accepts a device address, and streams
events into a six-screen interface.

## Build and run

```bash
go build -o quicky-tui ./cmd/quicky-tui
./quicky-tui
```

Run against a known address:

```bash
./quicky-tui --device AA:BB:CC:DD:EE:FF --vendor standard
```

Print one disconnected frame and exit (useful for smoke checks or piping):

```bash
./quicky-tui --snapshot
```

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `--device <mac>` | empty | Connect to this address instead of selecting from a scan |
| `--vendor <name>` | `auto` | Dialect: `auto`, `standard`, `jl`, `jl-new`, `zr`, `bes`, `wuqi` |
| `--timeout <duration>` | `25s` | Connection timeout |
| `--snapshot` | off | Print one disconnected dashboard frame and exit |
| `-h`, `--help` | | Show help and exit |

`auto` maps to the standard dialect for a direct `--device` connection.
Connections made from a scan result use that advertisement’s vendor type.

## Screens

Switch with `tab` / `shift+tab` or jump with `1`–`6`.

| # | Screen | Contents |
|---|---|---|
| 1 | Dashboard | Connection status, device/battery/firmware summary, quick actions |
| 2 | Devices | Scan results, scan start/stop, connect, rename |
| 3 | Noise | Off / ANC / Outdoor / Transparency, custom scene, level, depth |
| 4 | Audio | Game mode, left/right volume, 10-band EQ gains, read/write EQ |
| 5 | Toggles | LDAC, spatial audio, adaptive EQ, focus, sleep, in-ear, LED, wearing |
| 6 | Events | Bounded event log with follow/scroll/clear |

## Keybindings

### Global

| Key | Action |
|---|---|
| `tab` / `shift+tab` | Next / previous screen |
| `1`–`6` | Jump to screen |
| `↑`/`↓`, `k`/`j` | Move selection |
| `←`/`→`, `h`/`l` | Adjust value |
| `enter` / `space` | Activate, apply, or edit |
| `esc` | Back to Dashboard, or close an overlay |
| `r` | Refresh device state (scan toggle on Devices when disconnected) |
| `R` | Reset to defaults (confirmation) |
| `d` | Disconnect |
| `?` | Show keybindings |
| `q` / `ctrl+c` | Quit and release the BLE session |

### Devices

| Key | Action |
|---|---|
| `↑`/`↓`, `k`/`j` | Move through scan results |
| `pgup` / `pgdown` | Page through results |
| `s` | Start or stop scanning |
| `enter` / `space` | Connect to selected device |
| `n` | Rename the selected/connected device |

### Noise

| Key | Action |
|---|---|
| `↑`/`↓`, `k`/`j` | Move between mode, scene, level, depth, apply |
| `←`/`→`, `h`/`l` | Adjust the selected value |
| `enter` / `space` | Apply the selected mode, or edit scene/level/depth |

### Audio

| Key | Action |
|---|---|
| `↑`/`↓`, `k`/`j` | Move between game mode, volumes, EQ bands, write EQ |
| `←`/`→`, `h`/`l` | Adjust volume or the selected EQ band |
| `e` | Read EQ from the device |
| `enter` / `space` | Toggle game mode, edit a value, or write EQ |

### Toggles

| Key | Action |
|---|---|
| `↑`/`↓`, `k`/`j` | Move through toggles |
| `enter` / `space` | Toggle the selected setting |
| `n` | Rename the device |

### Events

| Key | Action |
|---|---|
| `↑`/`k`, `↓`/`j` | Scroll |
| `pgup` / `pgdown` | Page |
| `g` | Oldest entry (stop following) |
| `G` | Newest entry and follow |
| `f` | Toggle follow |
| `c` | Clear the log |

### Overlays

| Context | Keys |
|---|---|
| Help | `?`/`esc` close, `q` quit |
| Editor | `enter` apply, `esc` cancel, `backspace` delete, `ctrl+u` clear |
| Reset confirmation | `y`/`enter` confirm, `n`/`esc` cancel |

## Connection lifecycle

- A session connects with the configured timeout, starts one event pump, and
  serializes BLE operations against connect/disconnect.
- Remote link loss closes the session’s client, clears device/battery/version
  state, logs the disconnect, and leaves the UI on Devices/Dashboard for a
  manual reconnect. There is no automatic reconnect loop.
- `d` disconnects explicitly; `q`/`ctrl+c` disconnects and restores the
  terminal through Bubble Tea.
- Events from the core (`EventConnected`, `EventDisconnected`, notifications,
  raw characteristics) are shown in the Events screen.

## Limitations

- Linux/BlueZ only; no hardware validation has been performed.
- Minimum terminal size is 24×8.
- The EQ screen is a fixed 10-band editor (31 Hz–16 kHz); custom band counts and
  BES/H4-specific curves are available through the library/CLI, not this screen.
- No built-in persistence or auto-reconnect.

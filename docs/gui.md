# GUI — `quicky-gui`

Local web application: a Go server exposes a small JSON API plus a
Server-Sent Events stream, and serves an embedded single-page UI. It binds to
localhost by default and drives one BLE session.

## Build and run

```bash
go build -o quicky-gui ./cmd/quicky-gui
./quicky-gui
```

Open <http://127.0.0.1:8787> (the server opens the browser unless `--no-open`).

Headless or custom bind:

```bash
./quicky-gui --no-open --listen 127.0.0.1:9000 --vendor standard
```

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `--listen <host:port>` | `127.0.0.1:8787` | HTTP listen address |
| `--no-open` | off | Do not launch a browser |
| `--vendor <name>` | `standard` | Default dialect for new connections |

Vendor names: `default`, `standard`, `qcy`, `unknown`, `jl`, `jieli`,
`jl-new`, `jlnew`, `jieli-new`, `zr`, `zhongke`, `bes`, `wuqi`, `airoha`,
`xiaomi`. Unknown names exit 2; an empty name uses the default.

## UI panels

| Panel | Actions |
|---|---|
| Devices | Start/stop scan, list deduplicated results, connect |
| Dashboard | Status, device/model, battery, firmware, disconnect, refresh |
| Controls | Noise mode, custom ANC scene/level/depth, game mode, left/right volume, rename, reset (confirm) |
| Event log | Device events and app actions from the live state stream |

## HTTP API

All responses are JSON except the SSE stream and static assets. Errors use
`{"error":"..."}`. Request bodies are limited to 1 MiB.

| Method | Path | Body | Success | Purpose |
|---|---|---|---|---|
| GET | `/api/state` | — | 200 `State` | Full snapshot |
| POST | `/api/scan/start` | `{}` | 202 `{"ok":true}` | Start scan |
| POST | `/api/scan/stop` | `{}` | 200 `{"ok":true}` | Stop scan |
| GET | `/api/scan/results` | — | 200 `ScanResults` | Current results |
| POST | `/api/connect` | `{"address":"AA:BB:...","vendor":"standard"}` | 202 `{"ok":true}` | Start async connect |
| POST | `/api/disconnect` | `{}` | 202 `{"ok":true}` | Disconnect |
| POST | `/api/command` | `{"name":"anc","args":["anc"]}` | 200 `{"ok":true}` | Validate and run a command |
| GET | `/api/events/stream` | — | 200 `text/event-stream` | State updates + 15 s pings |
| GET | `/` | — | 200 HTML/CSS/JS | Embedded UI |

Status codes: `400` invalid JSON/command, `405` wrong method, `409` not
connected / connect busy / already connected, `502` command execution failure,
`503` shutting down.

### `State`

```json
{
  "status": "connected",
  "scanning": false,
  "connected": true,
  "connecting": false,
  "device": {"address": "AA:BB:CC:DD:EE:FF", "name": "QCY H4", "vendor": "standard", "model": "QCY H4"},
  "product": {"title": "QCY H4", "subTitle": "QCY-H4", "category": "headphones"},
  "battery": {"left": {"level": 80, "charging": false},
              "right": {"level": 80, "charging": false},
              "case": {"level": 60, "charging": true}},
  "version": {"left": "1.2.3", "right": "1.2.3"},
  "events": [],
  "lastError": ""
}
```

`status` is one of `idle`, `scanning`, `connecting`, `connected`,
`disconnecting`, `error`. `events[]` entries expose `time`, `source`, `type`,
`cmdId`, `raw`, `characteristic`, `parsed`, `message` and `error` when present.

`ScanResults` is:

```json
{"scanning": true, "devices": [{"address": "AA:BB:CC:DD:EE:FF", "name": "QCY H4",
  "vendor": "standard", "model": "QCY H4", "vendorId": 16849, "rssi": -52,
  "lastSeen": "12:34:56", "battery": {"left": {}, "right": {}, "case": {}}}]}
```

### Commands (`POST /api/command`)

The HTTP API is intentionally a subset of the CLI. Names are
case-insensitive; `_` is normalized to `-`.

| `name` | `args` |
|---|---|
| `anc` | one of `off`, `anc`, `outdoor`, `transparency` |
| `anc-custom` | `scene`, `level`, optional `depth`; scenes `silent`/`working`/`noisy`/`transparency`, levels 1–3 (1–7 transparency), depth 0–254 |
| `latency` | `on` or `off` (aliases `low-latency`, `lowlatency`, `game-mode`) |
| `volume` | left, right (0–100) |
| `rename` | one or more words, max 30 characters |
| `reset` | none |
| `monitoring` | 0–255 |
| `battery` | none; refreshes battery |
| `version` | none; refreshes firmware |
| `refresh` | none; refreshes battery and version |

`noise`, `noise-cancel`, `noise-cancellation` are aliases for `anc`.

### SSE

`GET /api/events/stream` sends:

```
event: state
data: {"status":"connected", ...}

```

The first event is the current state; later events are sent whenever the
session state or event log changes. A comment line `: ping` is sent every 15 s.
Clients can reconnect with the standard `EventSource` behavior.

## Security

- Default bind is `127.0.0.1`; there is no authentication or TLS. Do not expose
  the listener on a public interface unless you control access to it.
- Responses set `X-Content-Type-Options: nosniff`, `Referrer-Policy:
  no-referrer`, and a restrictive `Content-Security-Policy`.
- Any local process that can reach the port can scan, connect and send the
  listed commands.

## Limitations

- Linux/BlueZ only; no hardware validation has been performed.
- The web API cannot send arbitrary commands, raw frames, key mappings, alarms
  or EQ writes; use `quicky` or the library for the full surface.
- No persistence, authentication, or automatic reconnect; after remote loss the
  UI returns to an idle state for a manual reconnect.

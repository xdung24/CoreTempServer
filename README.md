# CoreTemp temperature monitor

A Windows/amd64 Go standalone monitor that reads Core Temp's documented
`CoreTempMappingObjectEx` shared-memory interface and sends temperature alerts
directly through Telegram or through the local rdpwatcher gRPC notification
server. It reads the shared-memory
structure directly, so it does not depend on the older SDK DLL. The structure
layout follows the [Core Temp developer documentation](https://www.alcpu.com/CoreTemp/developers.html).

The notifier's protobuf contract and generated Go client are copied into this
project under `notify/`. No sibling checkout is needed to build.

## Build

Install Go, then run from this directory:

```powershell
go test ./...
go build -o coretemp-monitor.exe .
```

## Run

Start rdpwatcher with its notification server enabled (the default loopback
address is `127.0.0.1:50061`), then run this on the same Windows machine as
current 64-bit Core Temp. Temperatures are displayed in Celsius.

```powershell
.\coretemp-monitor.exe -format json -threshold 80 -hysteresis 5 -interval 1s
```

`-format text` is the default. `-format json` writes one compact JSON object per
temperature sample to stdout; status and error logs remain on stderr. Example:

```json
{"ts":"2026-12-01T00:00:00Z","max_c":52.5,"cpus":[{"cpu":0,"cores":[{"core":0,"temp_c":42.5},{"core":1,"temp_c":52.5}]}]}
```

Readings are grouped by CPU, with one CPU ID per group and a nested cores array.

Use `-notify-address` to select another loopback address. Passing
`-notify-address ""` disables relay delivery and logs threshold events locally.
In relay mode, configure Telegram credentials only in rdpwatcher.

### Direct Telegram delivery

To run independently of rdpwatcher, select `-notify-mode telegram` and supply
credentials through environment variables (never commit them):

```powershell
$env:TELEGRAM_BOT_TOKEN = "your-bot-token"
$env:TELEGRAM_CHAT_ID = "your-chat-id"
.\coretemp-monitor.exe -notify-mode telegram -format json -threshold 80
```

Both variables are required in Telegram mode. `-notify-mode relay` remains the
default; `-notify-address` applies only to relay mode. Use `-notify-mode log` for
local-only threshold alerts. Only the selected backend receives each alert;
there is no automatic fallback or duplicate delivery.

An alert is sent once when temperature reaches the threshold, then re-armed
after all readings fall at least the hysteresis amount below it. Failed
notification requests are retried every 30 seconds while temperatures
remain high. The program retries reading Core Temp data on each poll, so it can
start before Core Temp; it exits cleanly on Ctrl+C.
# healthchecker

Lightweight availability monitoring daemon written in Go. Runs concurrent TCP and HTTP checks against a list of hosts and sends Telegram alerts on status changes.

Built to monitor a self-hosted infrastructure (Proxmox nodes, databases, internal services) without deploying a full monitoring stack.

## Why

Zabbix or Prometheus are the right tools for a production environment, but they are heavy for a small setup. This daemon is a single binary with one YAML file — it covers the basic question "is the service reachable, and tell me the moment it stops being reachable".

## Features

- **Concurrent checks** — every host is probed in its own goroutine, so one slow target does not delay the round
- **Two check types** — raw TCP connect and HTTP status code
- **Alerts on state change only** — a notification is sent when a host goes down or comes back, not on every cycle, which keeps the channel usable
- **Timeouts everywhere** — both the TCP dialer and the HTTP client are bounded, no hanging goroutines
- **Graceful shutdown** — `SIGINT` / `SIGTERM` are handled through `context`, in-flight checks finish cleanly
- **No external dependencies** beyond a YAML parser

## Requirements

Go 1.25 or newer.

## Build

```bash
git clone https://github.com/WizardOfMeh/healthchecker.git
cd healthchecker
go build -o healthchecker .
```

## Configuration

Copy the example and fill it in: `cp config.example.yaml config.yaml`

```yaml
interval: 30          # seconds between check rounds

telegram:
  token: "123456:ABC-DEF..."   # bot token from @BotFather
  chat_id: "-1001234567890"    # target chat or channel id

hosts:
  - name: "postgres"
    type: "tcp"
    target: "10.0.0.10:5432"

  - name: "redis"
    type: "tcp"
    target: "10.0.0.10:6379"

  - name: "api"
    type: "http"
    target: "https://api.internal/health"
```

**Fields**

| Field | Description |
|---|---|
| `interval` | Seconds between rounds. Must be greater than zero. |
| `telegram.token` | Bot token. Get one from [@BotFather](https://t.me/BotFather). |
| `telegram.chat_id` | Chat or channel the alerts are posted to. |
| `hosts[].name` | Label used in logs and alerts. |
| `hosts[].type` | `tcp` or `http`. |
| `hosts[].target` | `host:port` for `tcp`, full URL for `http`. |

An HTTP check counts as up when the response status is below 500. A TCP check counts as up when the connection is established.

## Run

```bash
./healthchecker
```

Sample output:

```
2026/08/11 09:08:57 healthchecker started: 3 hosts, interval 30s
2026/08/11 09:08:57 TCP check failed "redis" (localhost:6379): connection refused
2026/08/11 09:08:57 status "api": DOWN
2026/08/11 09:08:57 status "redis": DOWN
2026/08/11 09:08:57 status "postgres": DOWN
```

## Run as a systemd service

`/etc/systemd/system/healthchecker.service`:

```ini
[Unit]
Description=Healthchecker monitoring daemon
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=healthchecker
WorkingDirectory=/opt/healthchecker
ExecStart=/opt/healthchecker/healthchecker
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now healthchecker
sudo journalctl -u healthchecker -f
```

## How it works

```
main.go      config loading, ticker loop, signal handling
checker.go   concurrent probing, TCP and HTTP checks
notify.go    state comparison, Telegram delivery
```

Each round `runRound` spawns one goroutine per host, collects results into a map guarded by a mutex, and waits on a `WaitGroup`. `processResults` compares the fresh map against the previous round and fires an alert only where the boolean flipped. The first round establishes a baseline and logs the initial state without alerting.

## Roadmap

- [ ] Structured logging with `log/slog`
- [ ] Config path via CLI flag / environment variable
- [ ] Unit tests for `processResults`
- [ ] Dockerfile
- [ ] Configurable per-host timeout and HTTP status threshold
- [ ] Retry before declaring a host down, to suppress flapping

## License

MIT

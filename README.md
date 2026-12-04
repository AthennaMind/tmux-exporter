# tmux Prometheus Exporter

Prometheus metrics for your tmux sessions, windows and panes

![GitHub License](https://img.shields.io/github/license/AthennaMind/tmux-exporter)
![GitHub Actions Workflow Status](https://img.shields.io/github/actions/workflow/status/AthennaMind/tmux-exporter/ci.yml)
![Integration](https://img.shields.io/github/actions/workflow/status/AthennaMind/tmux-exporter/integration.yml?label=integration)
![GitHub go.mod Go version (branch)](https://img.shields.io/github/go-mod/go-version/AthennaMind/tmux-exporter/main)

> **Status: early.** Server, session, window, pane, client and process metrics work. The process collector is Linux only. See the [roadmap](#roadmap).

## Table of Contents

- **[About](#about)**
- **[Metrics List](./docs/metrics.md)**
- **[Contributing](./CONTRIBUTING.md)**
- **[Usage](#usage)**
  - **[Binary](#binary)**
  - **[Systemd](#systemd)**
  - **[Docker](#docker)**
- **[Configuration](#configuration)**
  - **[tmux](#tmux)**
  - **[Exporters](#exporters)**
  - **[Security](#security)**
  - **[All Options](#all-options)**
- **[Roadmap](#roadmap)**

## About

tmux runs long lived work. Builds, servers, shells on remote boxes and, these days, coding agents. Each one sits in a pane. Nobody can see how many are running, which ones are stuck and which ones died without opening every pane.

This exporter asks the tmux server what is running and exposes it as Prometheus metrics. Run it next to `node_exporter` on every machine where you use tmux.

It drives tmux through the `tmux` binary. No tmux plugin and no tmux config changes are needed. It only reads. It never sends keys or changes your sessions.

The `tmux` Go package in this repository is importable on purpose. [TmuxDE](https://github.com/AthennaMind/tmuxde) can reuse it to serve the same metrics for every host it manages.

## Usage

### Binary

Download a release archive for your platform, or build from source:

```bash
make
./tmux-exporter-local
curl http://localhost:10064/metrics
```

Run the exporter as the same user that runs tmux. By default tmux rejects clients from other users.

### Systemd

A user unit lives in [deploy/systemd/tmux-exporter.service](./deploy/systemd/tmux-exporter.service).

```bash
install -m 0755 tmux-exporter ~/.local/bin/
install -m 0644 deploy/systemd/tmux-exporter.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now tmux-exporter
# keep it running after logout
loginctl enable-linger "$USER"
```

### Docker

The image ships its own `tmux` binary as a client for the host server. Mount the host socket, run as the host user and point the exporter at the socket:

```bash
docker run --rm -p 10064:10064 \
  --user "$(id -u):$(id -g)" \
  -v "/tmp/tmux-$(id -u):/tmp/tmux-$(id -u)" \
  ghcr.io/athennamind/tmux-exporter:latest \
  --tmux.socket-path="/tmp/tmux-$(id -u)/default"
```

> **Note:** the tmux client in the image talks to the tmux server on the host. Keep their versions close. The binary or the systemd unit is the simpler choice.

> **Note:** with `--exporter.enable-processes` add `--pid=host`. Without it the container can not see the pane processes.

## Configuration

The exporter follows the usual Prometheus exporter conventions. Configure it with command line flags or environment variables.

### tmux

- `--tmux.binary` - Name or path of the tmux binary. Defaults to `tmux`.
- `--tmux.socket-path` - tmux server socket, passed to tmux as `-S`. Empty uses the default socket of the current user.
- `--tmux.timeout` - Timeout for every tmux command. Defaults to `5s`.

When no tmux server is running the exporter reports `tmux_up 0` and skips every collector. That is not an error.

### Exporters

Gathering metrics for specific subsystems can be disabled with the following flags:

- `--exporter.disable-sessions` - Disable the scraping of tmux sessions. Defaults to `false`.
- `--exporter.disable-windows` - Disable the scraping of tmux windows. Defaults to `false`.
- `--exporter.disable-panes` - Disable the scraping of tmux panes. Defaults to `false`.
- `--exporter.disable-clients` - Disable the scraping of tmux clients. Defaults to `false`.

The process collector is opt in, because it reads every process on the host each scrape:

- `--exporter.enable-processes` - CPU, memory and process count per pane. Linux only. Defaults to `false`.

To disable the exporter metrics itself use the following flag:

- `--web.disable-exporter-metrics` - Exclude metrics about the exporter itself (promhttp_*, process_*, go_*). Defaults to `false`.

### Security

Metrics expose session names, window names and the command running in every pane. Treat `/metrics` as sensitive:

- Listen on localhost, or a private interface, when you can.
- Use `--web.config.file` for TLS and basic auth. See [exporter-toolkit web configuration](https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md).

### All Options

```bash
Flags:
  -h, --[no-]help                Show context-sensitive help (also try
                                 --help-long and --help-man).
      --[no-]exporter.disable-sessions
                                 Disable the scraping of tmux sessions
                                 ($TMUX_EXPORTER_DISABLE_SESSIONS)
      --[no-]exporter.disable-windows
                                 Disable the scraping of tmux windows
                                 ($TMUX_EXPORTER_DISABLE_WINDOWS)
      --[no-]exporter.disable-panes
                                 Disable the scraping of tmux panes
                                 ($TMUX_EXPORTER_DISABLE_PANES)
      --[no-]exporter.disable-clients
                                 Disable the scraping of tmux clients
                                 ($TMUX_EXPORTER_DISABLE_CLIENTS)
      --[no-]exporter.enable-processes
                                 Enable CPU, memory and process count per pane.
                                 Reads every process on the host each scrape.
                                 Linux only. ($TMUX_EXPORTER_ENABLE_PROCESSES)
      --web.telemetry-path="/metrics"
                                 Path under which to expose metrics.
      --[no-]web.disable-exporter-metrics
                                 Exclude metrics about the exporter
                                 itself (promhttp_*, process_*, go_*).
                                 ($TMUX_EXPORTER_DISABLE_EXPORTER_METRICS)
      --runtime.gomaxprocs=1     The target number of CPUs that the Go runtime
                                 will run on (GOMAXPROCS) ($GOMAXPROCS)
      --[no-]web.systemd-socket  Use systemd socket activation listeners instead
                                 of port listeners (Linux only).
      --web.listen-address=:10064 ...
                                 Addresses on which to expose metrics and web
                                 interface. Repeatable for multiple addresses.
                                 Examples: `:9100` or `[::1]:9100` for http,
                                 `vsock://:9100` for vsock
      --web.config.file=""       Path to configuration file that can
                                 enable TLS or authentication. See:
                                 https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md
      --tmux.binary="tmux"       Name or path of the tmux binary.
                                 ($TMUX_EXPORTER_BINARY)
      --tmux.socket-path=""      Path of the tmux server socket, passed to tmux
                                 as -S. Empty uses the tmux default socket of
                                 the current user. ($TMUX_EXPORTER_SOCKET_PATH)
      --tmux.timeout=5s          Timeout for every tmux command.
                                 ($TMUX_EXPORTER_TIMEOUT)
      --log.level=info           Only log messages with the given severity or
                                 above. One of: [debug, info, warn, error]
      --log.format=logfmt        Output format of log messages. One of: [logfmt,
                                 json]
```

## Roadmap

1. **Process collector on macOS and the BSDs.** Linux is done.
2. **Output collector.** Bytes written per pane through tmux control mode. The best "is it alive" signal.
3. **Agent state, opt in, off by default.** Detects "waiting for input" from the last lines of a pane. Reads terminal content, so it stays off unless enabled.
4. **Multi socket.** Scrape every tmux server on the host when running as root.
5. Grafana dashboard and alert rules.

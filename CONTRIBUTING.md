## Contributing

### Requirements

- Go 1.27
- GNU Make
- tmux
- Docker (optional)
- [golangci-lint](https://golangci-lint.run/) for `make lint`

### Environment

This guide is for macOS, Linux and the BSDs.

### Run the exporter locally

Start a tmux server if none is running, then run the exporter:

```bash
make local-run
```

Against a specific socket:

```bash
TMUX_SOCKET_PATH=/tmp/tmux-1000/work make local-run
```

- test it

```bash
curl http://localhost:10064/metrics
```

### Layout

- `tmux/` - tmux client. Runs tmux commands and parses their output. Importable by other projects.
- `internal/collector/` - one file per subsystem. Each collector registers itself from `init()`.
- `internal/options/` - flags and environment variables.

### Adding a collector

1. Add the subsystem constant and a `Without...Collector()` option in `internal/collector/collector.go`.
2. Create `internal/collector/<subsystem>.go`. Send every descriptor from `Describe`. The registry rejects metrics with undescribed descriptors.
3. Add the disable flag in `internal/options/collectors.go` and wire it in `main.go`.
4. Add tests with a fake `tmux.Runner`. No real tmux server is needed in CI.
5. Document every metric in `docs/metrics.md`.

### Before PR

- Make sure to sync the vendor if the dependencies have changed.

```bash
make sync-vendor
```

- Make sure to run the tests and linters.

```bash
make test
make lint
```

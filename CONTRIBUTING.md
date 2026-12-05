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
- `internal/proctree/` - process tree sums for the process collector. Linux only.
- `integration/` - tests against a real tmux server. Behind the `integration` build tag.
- `scripts/build-tmux.sh` - builds any tmux release from source.

### Adding a collector

1. Add the subsystem constant and a `Without...Collector()` option in `internal/collector/collector.go`.
2. Create `internal/collector/<subsystem>.go`. Send every descriptor from `Describe`. The registry rejects metrics with undescribed descriptors.
3. Add the disable flag in `internal/options/collectors.go` and wire it in `main.go`.
4. Add unit tests with a fake `tmux.Runner`. They need no tmux server.
5. Cover the new metrics in `integration/collector_test.go`. They run against real tmux.
6. Document every metric in `docs/metrics.md`.
7. Show the new metrics in `deploy/grafana/dashboard-v1.json` when they are useful on a dashboard.

### Integration tests

The integration tests start private tmux servers on their own sockets and scrape them. Your own tmux sessions are not touched. `go test ./...` skips them.

Against the tmux in `PATH`:

```bash
make test-integration
```

Against a specific tmux release, built from source:

```bash
scripts/build-tmux.sh 3.6b "$HOME/.cache/tmux/3.6b"
TMUX_BINARY="$HOME/.cache/tmux/3.6b/bin/tmux" make test-integration
```

The build needs a C compiler, `make`, `pkg-config`, `bison` and the libevent and ncurses headers. On Debian and Ubuntu: `apt-get install build-essential pkg-config bison libevent-dev libncurses-dev`.

CI runs them in the `Integration` workflow, one job per tmux release: the latest release of the three newest release lines. To move to a new tmux release, update the version and tarball sha256 in `.github/workflows/integration.yml`:

```bash
curl -fsSL https://github.com/tmux/tmux/releases/download/3.8/tmux-3.8.tar.gz | sha256sum
```

### Before PR

- Make sure to sync the vendor if the dependencies have changed. CI builds from `vendor/` only, with `GOFLAGS=-mod=vendor`, `GOPROXY=off` and `GOTOOLCHAIN=local`. A dependency missing from `vendor/` fails CI.

```bash
make sync-vendor
```

- Make sure to run the tests and linters.

```bash
make test
make lint
```

- Never commit secrets. The `Gitleaks` workflow scans the full git history on every push and pull request, with the rules in `.gitleaks.toml`. To scan locally with [gitleaks](https://github.com/gitleaks/gitleaks) installed:

```bash
gitleaks git --redact --verbose .
```

### Workflows

- Every action is pinned to a full commit SHA, with the release in a comment: `uses: actions/checkout@<sha> # v7.0.1`. To bump one, take the commit SHA of the new release tag and update both.
- Tools the workflows download are pinned too: tmux and gitleaks by version and sha256, golangci-lint and goreleaser by version.
- `permissions` stay read only. A job that needs a write scope sets it on the job, with a comment that says why.
- Pull requests to `main` need these checks to pass: `Tests & Linters`, `Build & Publish on Tag`, `Integration`, `Gitleaks` and `Analyze (go)`. CodeQL results must also show no errors and no high or critical security alerts. `Integration` sums up the per tmux jobs, so a tmux bump needs no change to the branch rules. A job renamed in a workflow must be renamed in the branch rules too.
- Lint workflow changes:

```bash
docker run --rm -v "$PWD:/repo:ro" -w /repo rhysd/actionlint:latest
docker run --rm -v "$PWD:/repo:ro" -w /repo ghcr.io/zizmorcore/zizmor:latest --offline .github/workflows
```

package collector

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func fakeRunner(stdout, stderr string, err error) tmux.Runner {
	return func(context.Context, string, ...string) ([]byte, []byte, error) {
		return []byte(stdout), []byte(stderr), err
	}
}

func newTestCollector(t *testing.T, r tmux.Runner, opts ...Option) *Collector {
	t.Helper()
	log := slog.New(slog.DiscardHandler)

	client, err := tmux.NewClient(tmux.Config{}, log, tmux.WithRunner(r))
	if err != nil {
		t.Fatalf("tmux.NewClient: %v", err)
	}

	c, err := New(client, log, opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestCollectServerUp(t *testing.T) {
	c := newTestCollector(t, fakeRunner("3.7c\t42\t/tmp/tmux-1000/default\t1794735912\n", "", nil))

	want := `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 1
# HELP tmux_server_info Information about the tmux server. Value is always 1.
# TYPE tmux_server_info gauge
tmux_server_info{socket_path="/tmp/tmux-1000/default",version="3.7c"} 1
# HELP tmux_server_start_time_seconds Start time of the tmux server since unix epoch in seconds.
# TYPE tmux_server_start_time_seconds gauge
tmux_server_start_time_seconds 1.794735912e+09
# HELP tmux_exporter_scrapes_total Total number of times tmux was scraped for metrics.
# TYPE tmux_exporter_scrapes_total counter
tmux_exporter_scrapes_total 1
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want),
		"tmux_up", "tmux_server_info", "tmux_server_start_time_seconds", "tmux_exporter_scrapes_total",
	); err != nil {
		t.Error(err)
	}
}

func TestCollectNoServer(t *testing.T) {
	c := newTestCollector(t, fakeRunner("", "no server running on /tmp/tmux-1000/default\n", errors.New("exit status 1")))

	want := `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 0
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want),
		"tmux_up", "tmux_server_info", "tmux_exporter_command_errors_total",
	); err != nil {
		t.Error(err)
	}
}

func TestCollectCommandError(t *testing.T) {
	c := newTestCollector(t, fakeRunner("", "permission denied\n", errors.New("exit status 1")))

	want := `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 0
# HELP tmux_exporter_command_errors_total Total number of failed tmux commands by sub command.
# TYPE tmux_exporter_command_errors_total counter
tmux_exporter_command_errors_total{command="display-message"} 1
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want),
		"tmux_up", "tmux_exporter_command_errors_total",
	); err != nil {
		t.Error(err)
	}
}

func TestWithoutCollectorKeepsGlobalList(t *testing.T) {
	before := len(collectorInstances)

	c := newTestCollector(t, fakeRunner("", "", nil), WithoutSessionsCollector())
	for _, coll := range c.collectors {
		if coll.Name() == SessionsSubsystem {
			t.Errorf("collector %s still registered", SessionsSubsystem)
		}
	}
	if len(collectorInstances) != before {
		t.Errorf("global collector list changed: %d -> %d", before, len(collectorInstances))
	}
}

func TestWithoutUnknownCollector(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	client, err := tmux.NewClient(tmux.Config{}, log, tmux.WithRunner(fakeRunner("", "", nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(client, log, withoutCollectorInstance("nope")); err == nil {
		t.Error("expected error for unknown collector")
	}
}

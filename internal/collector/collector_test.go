package collector

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"strings"
	"testing"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type reply struct {
	stdout string
	stderr string
	err    error
}

const serverInfoOut = "3.7c\t42\t1794735912\t/tmp/tmux-1000/default\n"

var errExit = errors.New("exit status 1")

// scriptedRunner answers by tmux sub command. Unknown commands fail like
// tmux does, so a test notices calls it did not expect.
func scriptedRunner(replies map[string]reply) tmux.Runner {
	return func(_ context.Context, _ string, args ...string) ([]byte, []byte, error) {
		cmd := subcommand(args)
		r, ok := replies[cmd]
		if !ok {
			return nil, []byte("unknown command: " + cmd), errExit
		}
		return []byte(r.stdout), []byte(r.stderr), r.err
	}
}

// subcommand skips the global flags the client adds: -u and -S <path>.
func subcommand(args []string) string {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-u":
		case "-S":
			i++
		default:
			return args[i]
		}
	}
	return ""
}

// newTestCollector scripts tmux with replies. Every list command answers
// with empty output unless the test overrides it. The process collector
// is off, like in production. See newProcessTestCollector.
func newTestCollector(t *testing.T, replies map[string]reply, opts ...Option) *Collector {
	t.Helper()
	return buildTestCollector(t, replies, append(opts, WithoutProcessCollector())...)
}

func buildTestCollector(t *testing.T, replies map[string]reply, opts ...Option) *Collector {
	t.Helper()
	log := slog.New(slog.DiscardHandler)

	merged := map[string]reply{
		"list-sessions": {},
		"list-windows":  {},
		"list-panes":    {},
		"list-clients":  {},
	}
	maps.Copy(merged, replies)

	client, err := tmux.NewClient(tmux.Config{}, log, tmux.WithRunner(scriptedRunner(merged)))
	if err != nil {
		t.Fatalf("tmux.NewClient: %v", err)
	}

	c, err := New(client, log, opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func compare(t *testing.T, c *Collector, want string, names ...string) {
	t.Helper()
	if err := testutil.CollectAndCompare(c, strings.NewReader(want), names...); err != nil {
		t.Error(err)
	}
}

func TestCollectServerUp(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions":   {stdout: ""},
	})

	compare(t, c, `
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
`, "tmux_up", "tmux_server_info", "tmux_server_start_time_seconds", "tmux_exporter_scrapes_total")
}

func TestCollectSessions(t *testing.T) {
	// "plain" is attached, "idle box" was never attached.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions": {stdout: "$0\t1\t2\t1796303143\t1796303150\t1796303145\tplain\n" +
			"$1\t0\t1\t1796303100\t1796303120\t\tidle box\n"},
	})

	compare(t, c, `
# HELP tmux_sessions Number of tmux sessions.
# TYPE tmux_sessions gauge
tmux_sessions 2
# HELP tmux_session_attached Number of clients attached to the session.
# TYPE tmux_session_attached gauge
tmux_session_attached{session="idle box"} 0
tmux_session_attached{session="plain"} 1
# HELP tmux_session_windows Number of windows in the session.
# TYPE tmux_session_windows gauge
tmux_session_windows{session="idle box"} 1
tmux_session_windows{session="plain"} 2
# HELP tmux_session_created_timestamp_seconds Creation time of the session since unix epoch in seconds.
# TYPE tmux_session_created_timestamp_seconds gauge
tmux_session_created_timestamp_seconds{session="idle box"} 1.7963031e+09
tmux_session_created_timestamp_seconds{session="plain"} 1.796303143e+09
# HELP tmux_session_last_activity_timestamp_seconds Last activity in the session since unix epoch in seconds.
# TYPE tmux_session_last_activity_timestamp_seconds gauge
tmux_session_last_activity_timestamp_seconds{session="idle box"} 1.79630312e+09
tmux_session_last_activity_timestamp_seconds{session="plain"} 1.79630315e+09
# HELP tmux_session_last_attached_timestamp_seconds Last time a client attached to the session since unix epoch in seconds. Absent when never attached.
# TYPE tmux_session_last_attached_timestamp_seconds gauge
tmux_session_last_attached_timestamp_seconds{session="plain"} 1.796303145e+09
`,
		"tmux_sessions",
		"tmux_session_attached",
		"tmux_session_windows",
		"tmux_session_created_timestamp_seconds",
		"tmux_session_last_activity_timestamp_seconds",
		"tmux_session_last_attached_timestamp_seconds",
	)
}

func TestCollectNoSessions(t *testing.T) {
	// A server with exit-empty off can run with zero sessions.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions":   {stdout: ""},
	})

	compare(t, c, `
# HELP tmux_sessions Number of tmux sessions.
# TYPE tmux_sessions gauge
tmux_sessions 0
`, "tmux_sessions", "tmux_session_attached", "tmux_exporter_command_errors_total")
}

func TestCollectSessionsError(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions":   {stdout: "garbage\n"},
	})

	// Server stays up. Only the session metrics are missing.
	compare(t, c, `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 1
# HELP tmux_exporter_command_errors_total Total number of failed tmux commands by sub command.
# TYPE tmux_exporter_command_errors_total counter
tmux_exporter_command_errors_total{command="list-sessions"} 1
`, "tmux_up", "tmux_sessions", "tmux_exporter_command_errors_total")
}

func TestCollectSessionsDuplicateName(t *testing.T) {
	// tmux forbids this. If it ever happens the scrape must not fail.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions": {stdout: "$0\t1\t1\t1796303143\t1796303143\t\tdup\n" +
			"$1\t0\t1\t1796303143\t1796303143\t\tdup\n"},
	})

	compare(t, c, `
# HELP tmux_session_attached Number of clients attached to the session.
# TYPE tmux_session_attached gauge
tmux_session_attached{session="dup"} 1
`, "tmux_session_attached")
}

func TestCollectSessionsDisabled(t *testing.T) {
	// list-sessions fails: a call would count an error.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions":   {stderr: "must not be called\n", err: errExit},
	}, WithoutSessionsCollector())

	compare(t, c, `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 1
`, "tmux_up", "tmux_sessions", "tmux_exporter_command_errors_total")
}

func TestCollectNoServer(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stderr: "no server running on /tmp/tmux-1000/default\n", err: errExit},
	})

	// No server is a normal state: up 0, collectors skipped, no error counted.
	compare(t, c, `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 0
`, "tmux_up", "tmux_server_info", "tmux_sessions", "tmux_exporter_command_errors_total")
}

func TestCollectCommandError(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stderr: "permission denied\n", err: errExit},
	})

	compare(t, c, `
# HELP tmux_up Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)
# TYPE tmux_up gauge
tmux_up 0
# HELP tmux_exporter_command_errors_total Total number of failed tmux commands by sub command.
# TYPE tmux_exporter_command_errors_total counter
tmux_exporter_command_errors_total{command="display-message"} 1
`, "tmux_up", "tmux_sessions", "tmux_exporter_command_errors_total")
}

func TestWithoutCollectorKeepsGlobalList(t *testing.T) {
	before := len(collectorInstances)

	c := newTestCollector(t, nil, WithoutSessionsCollector())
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
	client, err := tmux.NewClient(tmux.Config{}, log, tmux.WithRunner(scriptedRunner(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(client, log, withoutCollectorInstance("nope")); err == nil {
		t.Error("expected error for unknown collector")
	}
}

//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AthennaMind/tmux-exporter/internal/collector"
	"github.com/AthennaMind/tmux-exporter/internal/proctree"
	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

// waitTimeout bounds every wait for tmux to reach a state.
const waitTimeout = 10 * time.Second

func TestMain(m *testing.M) {
	// The tests may run inside tmux. Drop its environment so no command
	// reaches the outer server.
	_ = os.Unsetenv("TMUX")
	_ = os.Unsetenv("TMUX_PANE")
	if os.Getenv("TERM") == "" {
		_ = os.Setenv("TERM", "xterm-256color")
	}
	os.Exit(m.Run())
}

// tmuxBinary returns the path of the tmux under test. TMUX_BINARY
// overrides the tmux in PATH.
func tmuxBinary(t testing.TB) string {
	t.Helper()
	bin := os.Getenv("TMUX_BINARY")
	if bin == "" {
		bin = "tmux"
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		t.Fatalf("tmux binary %q not found: %v", bin, err)
	}
	return path
}

// server is a private tmux server on its own socket.
type server struct {
	t    *testing.T
	bin  string
	sock string
}

// newServer prepares a socket path. Nothing runs until start.
func newServer(t *testing.T) *server {
	t.Helper()
	// Not t.TempDir: unix socket paths are limited to about 100 bytes and
	// test names make that path long.
	dir, err := os.MkdirTemp("", "tmux-it-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	return &server{t: t, bin: tmuxBinary(t), sock: filepath.Join(dir, "sock")}
}

// start starts the server with its first session and returns the pane id.
// -f /dev/null keeps the user config out.
func (s *server) start(session, window string, cmd ...string) string {
	s.t.Helper()
	args := []string{
		"-f", "/dev/null", "new-session", "-d", "-x", "120", "-y", "40",
		"-P", "-F", "#{pane_id}", "-s", session, "-n", window,
	}
	pane := s.tmux(append(args, cmd...)...)
	s.t.Cleanup(func() { _, _ = s.exec("kill-server") })
	return pane
}

// newSession adds a detached session and returns its pane id.
func (s *server) newSession(session string, cmd ...string) string {
	s.t.Helper()
	args := []string{"new-session", "-d", "-x", "120", "-y", "40", "-P", "-F", "#{pane_id}", "-s", session}
	return s.tmux(append(args, cmd...)...)
}

// newWindow adds a window at target and returns its pane id. A command
// with arguments runs without a shell, so the pane pid is the command.
func (s *server) newWindow(target, name string, cmd ...string) string {
	s.t.Helper()
	args := []string{"new-window", "-d", "-P", "-F", "#{pane_id}", "-t", target, "-n", name}
	return s.tmux(append(args, cmd...)...)
}

// split splits target and returns the new pane id.
func (s *server) split(target string, cmd ...string) string {
	s.t.Helper()
	args := []string{"split-window", "-d", "-P", "-F", "#{pane_id}", "-t", target}
	return s.tmux(append(args, cmd...)...)
}

// tmux runs a command against the server and returns stdout, trimmed.
func (s *server) tmux(args ...string) string {
	s.t.Helper()
	out, err := s.exec(args...)
	if err != nil {
		s.t.Fatalf("tmux %s: %v", strings.Join(args, " "), err)
	}
	return out
}

func (s *server) exec(args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(s.bin, append([]string{"-u", "-S", s.sock}, args...)...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// waitFormat waits until format f expands to want for target.
func (s *server) waitFormat(target, f, want string) {
	s.t.Helper()
	s.waitFor(fmt.Sprintf("%s of %s to be %q", f, target, want), func() bool {
		return s.tmux("display-message", "-p", "-t", target, f) == want
	})
}

// waitOutput waits until the visible content of pane contains text.
func (s *server) waitOutput(pane, text string) {
	s.t.Helper()
	s.waitFor(fmt.Sprintf("pane %s to print %q", pane, text), func() bool {
		return strings.Contains(s.tmux("capture-pane", "-p", "-t", pane), text)
	})
}

func (s *server) waitFor(what string, cond func() bool) {
	s.t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for !cond() {
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// attachControl attaches a control mode client to session and returns its
// tmux client name. Control mode needs no terminal. The client detaches
// when the test ends.
func (s *server) attachControl(session string) string {
	s.t.Helper()
	cmd := exec.Command(s.bin, "-u", "-S", s.sock, "-C", "attach-session", "-t", session)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		s.t.Fatal(err)
	}
	cmd.Stdout = io.Discard
	if err := cmd.Start(); err != nil {
		s.t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	s.t.Cleanup(func() {
		// EOF on stdin detaches a control mode client.
		_ = stdin.Close()
		select {
		case <-done:
		case <-time.After(waitTimeout):
			_ = cmd.Process.Kill()
			<-done
		}
	})

	name := fmt.Sprintf("client-%d", cmd.Process.Pid)
	s.waitFor("control client "+name, func() bool {
		return slices.Contains(strings.Split(s.tmux("list-clients", "-F", "#{client_name}"), "\n"), name)
	})
	return name
}

// testLogger sends exporter logs to the test log. They show only when a
// test fails or with -v.
func testLogger(t *testing.T) *slog.Logger {
	return slog.New(slog.NewTextHandler(testWriter{t}, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

// newRegistry builds the exporter collector for sock, every collector
// enabled, in a pedantic registry. The pedantic registry fails the scrape
// when a metric does not match its description.
func newRegistry(t *testing.T, sock string) *prometheus.Registry {
	t.Helper()
	log := testLogger(t)

	client, err := tmux.NewClient(tmux.Config{Binary: tmuxBinary(t), SocketPath: sock}, log)
	if err != nil {
		t.Fatal(err)
	}

	var opts []collector.Option
	if !proctree.Supported {
		opts = append(opts, collector.WithoutProcessCollector())
	}
	c, err := collector.New(client, log, opts...)
	if err != nil {
		t.Fatal(err)
	}

	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(c)
	return reg
}

// scrape gathers reg once.
func scrape(t *testing.T, reg *prometheus.Registry) metrics {
	t.Helper()
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	m := make(metrics, len(mfs))
	for _, mf := range mfs {
		m[mf.GetName()] = mf
	}
	return m
}

// metrics is one scrape by metric name.
type metrics map[string]*dto.MetricFamily

// labels is a subset of the labels of a sample.
type labels map[string]string

// find returns the samples of name that carry every label in want.
func (m metrics) find(name string, want labels) []*dto.Metric {
	mf, ok := m[name]
	if !ok {
		return nil
	}
	var res []*dto.Metric
	for _, metric := range mf.GetMetric() {
		have := make(map[string]string, len(metric.GetLabel()))
		for _, lp := range metric.GetLabel() {
			have[lp.GetName()] = lp.GetValue()
		}
		match := true
		for k, v := range want {
			if have[k] != v {
				match = false
				break
			}
		}
		if match {
			res = append(res, metric)
		}
	}
	return res
}

// value returns the one sample of name that matches want.
func (m metrics) value(t *testing.T, name string, want labels) float64 {
	t.Helper()
	found := m.find(name, want)
	if len(found) != 1 {
		t.Fatalf("%s%v: got %d samples, want 1\n%s", name, want, len(found), m.dump(name))
	}
	s := found[0]
	switch {
	case s.Gauge != nil:
		return s.GetGauge().GetValue()
	case s.Counter != nil:
		return s.GetCounter().GetValue()
	case s.Untyped != nil:
		return s.GetUntyped().GetValue()
	}
	t.Fatalf("%s%v: unsupported metric type", name, want)
	return 0
}

// expect fails when the sample of name that matches want is not v.
func (m metrics) expect(t *testing.T, name string, want labels, v float64) {
	t.Helper()
	if got := m.value(t, name, want); got != v {
		t.Errorf("%s%v = %v, want %v", name, want, got, v)
	}
}

// positive fails when the sample of name that matches want is not above 0.
func (m metrics) positive(t *testing.T, name string, want labels) {
	t.Helper()
	if got := m.value(t, name, want); got <= 0 {
		t.Errorf("%s%v = %v, want > 0", name, want, got)
	}
}

// absent fails when any sample of name matches want.
func (m metrics) absent(t *testing.T, name string, want labels) {
	t.Helper()
	if n := len(m.find(name, want)); n != 0 {
		t.Errorf("%s%v: got %d samples, want none\n%s", name, want, n, m.dump(name))
	}
}

// dump prints every sample of name for failure messages.
func (m metrics) dump(name string) string {
	mf, ok := m[name]
	if !ok {
		return "  (no samples of " + name + ")"
	}
	var b strings.Builder
	for _, metric := range mf.GetMetric() {
		fmt.Fprintf(&b, "  %s\n", metric.String())
	}
	return b.String()
}

//go:build integration

package integration

import (
	"bytes"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/AthennaMind/tmux-exporter/internal/proctree"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

// TestExporterBinary builds the exporter, runs it against a tmux server
// and scrapes it over HTTP. It covers the flags and the HTTP wiring.
func TestExporterBinary(t *testing.T) {
	bin := buildExporter(t)

	s := newServer(t)
	pane := s.start("work", "main", "sleep", "3600")

	addr := freeAddr(t)
	args := []string{
		"--tmux.binary=" + tmuxBinary(t),
		"--tmux.socket-path=" + s.sock,
		"--web.listen-address=" + addr,
		"--log.level=debug",
	}
	if proctree.Supported {
		args = append(args, "--exporter.enable-processes")
	}
	runExporter(t, bin, args...)

	m := scrapeHTTP(t, "http://"+addr+"/metrics")

	m.expect(t, "tmux_up", nil, 1)
	m.expect(t, "tmux_sessions", nil, 1)
	m.expect(t, "tmux_pane_info", labels{"session": "work", "window": "0", "pane": pane, "command": "sleep"}, 1)
	m.absent(t, "tmux_exporter_command_errors_total", nil)
	if _, ok := m["go_goroutines"]; !ok {
		t.Error("go_goroutines missing; exporter metrics should be on by default")
	}
	if proctree.Supported {
		m.expect(t, "tmux_exporter_collector_success", labels{"collector": "process"}, 1)
		m.expect(t, "tmux_pane_processes", labels{"session": "work", "pane": pane}, 1)
	}
}

// TestExporterBinaryProcessesOff checks the process collector stays off
// without --exporter.enable-processes.
func TestExporterBinaryProcessesOff(t *testing.T) {
	bin := buildExporter(t)

	s := newServer(t)
	s.start("work", "main", "sleep", "3600")

	addr := freeAddr(t)
	runExporter(t, bin,
		"--tmux.binary="+tmuxBinary(t),
		"--tmux.socket-path="+s.sock,
		"--web.listen-address="+addr,
	)

	m := scrapeHTTP(t, "http://"+addr+"/metrics")

	m.expect(t, "tmux_up", nil, 1)
	m.absent(t, "tmux_exporter_collector_success", labels{"collector": "process"})
	m.absent(t, "tmux_pane_processes", nil)
}

var (
	buildOnce sync.Once
	buildDir  string
	buildErr  error
	buildOut  []byte
)

// buildExporter builds the exporter binary once per test run.
func buildExporter(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		buildDir, buildErr = os.MkdirTemp("", "tmux-exporter-it-")
		if buildErr != nil {
			return
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(buildDir, "tmux-exporter"), "github.com/AthennaMind/tmux-exporter")
		buildOut, buildErr = cmd.CombinedOutput()
	})
	if buildErr != nil {
		t.Fatalf("build exporter: %v\n%s", buildErr, buildOut)
	}
	return filepath.Join(buildDir, "tmux-exporter")
}

// freeAddr returns a local address with a port that was free a moment ago.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return "127.0.0.1:" + strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// runExporter starts the exporter and stops it when the test ends. Its
// output goes to the test log.
func runExporter(t *testing.T, bin string, args ...string) {
	t.Helper()
	var out bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		select {
		case <-done:
		case <-time.After(waitTimeout):
			_ = cmd.Process.Kill()
			<-done
		}
		t.Logf("exporter output:\n%s", out.String())
	})
}

// scrapeHTTP waits for the exporter to listen and parses one scrape.
func scrapeHTTP(t *testing.T, url string) metrics {
	t.Helper()
	client := &http.Client{Timeout: waitTimeout}
	deadline := time.Now().Add(waitTimeout)
	for {
		resp, err := client.Get(url)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			parser := expfmt.NewTextParser(model.UTF8Validation)
			mfs, err := parser.TextToMetricFamilies(resp.Body)
			if err != nil {
				t.Fatalf("parse %s: %v", url, err)
			}
			return metrics(mfs)
		}
		if err == nil {
			resp.Body.Close()
		}
		if time.Now().After(deadline) {
			t.Fatalf("exporter did not answer on %s: %v", url, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

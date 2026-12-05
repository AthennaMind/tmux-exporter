//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/AthennaMind/tmux-exporter/internal/proctree"
)

// TestCollectors builds one server that exercises every collector and
// checks the scrape end to end.
//
//	work:0  "main"  pane a: sleep, output to pipe-pane
//	                pane b: sh with two sleep children, progress bar at 42%
//	work:1  "exit"  dead pane, exit status 3
//	work:2  "kill"  dead pane, killed by SIGKILL
//	work:3  "bell"  rang the bell
//	other:0         burned some CPU, then sleeps
//	other:5         work:0 linked
//
// A control mode client is attached to work. history-limit is 500 lines.
// tmux 3.6 and older apply it only to panes created after the change, so
// pane a may keep the default.
func TestCollectors(t *testing.T) {
	s := newServer(t)

	a := s.start("work", "main", "sleep", "3600")
	s.tmux("set-option", "-g", "remain-on-exit", "on")
	s.tmux("set-option", "-g", "history-limit", "500")
	s.tmux("pipe-pane", "-t", a, "cat >/dev/null")
	s.waitFormat(a, "#{pane_pipe}", "1")

	b := s.split("work:0", "sh", "-c",
		`sleep 3600 & sleep 3600 & printf '\033]9;4;1;42\033\\'; echo ready; wait`)
	s.waitOutput(b, "ready")
	// tmux 3.6 and older have no progress bar and leave the state empty.
	progressBar := s.tmux("display-message", "-p", "-t", b, "#{pane_pb_state}") != ""

	exited := s.newWindow("work:1", "exit", "sh", "-c", "exit 3")
	killed := s.newWindow("work:2", "kill", "sh", "-c", "kill -9 $$")
	s.waitFormat(exited, "#{pane_dead}", "1")
	s.waitFormat(killed, "#{pane_dead}", "1")

	s.newWindow("work:3", "bell", "sh", "-c", `printf '\a'; exec sleep 3600`)
	s.waitFormat("work:3", "#{window_bell_flag}", "1")

	busy := s.newSession("other", "sh", "-c",
		`i=0; while [ "$i" -lt 200000 ]; do i=$((i+1)); done; exec sleep 3600`)
	s.waitFormat(busy, "#{pane_current_command}", "sleep")

	s.tmux("link-window", "-d", "-s", "work:0", "-t", "other:5")

	client := s.attachControl("work")

	m := scrape(t, newRegistry(t, s.sock))

	// Server and exporter.
	m.expect(t, "tmux_up", nil, 1)
	info := labels{"socket_path": s.sock}
	if v := os.Getenv("TMUX_EXPECTED_VERSION"); v != "" {
		info["version"] = v
	}
	m.expect(t, "tmux_server_info", info, 1)
	m.positive(t, "tmux_server_start_time_seconds", nil)
	m.expect(t, "tmux_exporter_scrapes_total", nil, 1)
	m.absent(t, "tmux_exporter_command_errors_total", nil)

	collectors := []string{"session", "window", "pane", "client"}
	if proctree.Supported {
		collectors = append(collectors, "process")
	}
	for _, c := range collectors {
		m.expect(t, "tmux_exporter_collector_success", labels{"collector": c}, 1)
		m.value(t, "tmux_exporter_collector_duration_seconds", labels{"collector": c})
	}

	// Sessions.
	m.expect(t, "tmux_sessions", nil, 2)
	m.expect(t, "tmux_session_windows", labels{"session": "work"}, 4)
	m.expect(t, "tmux_session_windows", labels{"session": "other"}, 2)
	m.expect(t, "tmux_session_attached", labels{"session": "work"}, 1)
	m.expect(t, "tmux_session_attached", labels{"session": "other"}, 0)
	m.positive(t, "tmux_session_created_timestamp_seconds", labels{"session": "work"})
	m.positive(t, "tmux_session_last_activity_timestamp_seconds", labels{"session": "work"})
	m.positive(t, "tmux_session_last_attached_timestamp_seconds", labels{"session": "work"})
	m.absent(t, "tmux_session_last_attached_timestamp_seconds", labels{"session": "other"})

	// Windows. other:5 is work:0, so it counts once.
	m.expect(t, "tmux_windows", nil, 5)
	m.expect(t, "tmux_window_info", labels{"session": "work", "window": "0", "name": "main"}, 1)
	m.expect(t, "tmux_window_info", labels{"session": "other", "window": "5", "name": "main"}, 1)
	m.expect(t, "tmux_window_panes", labels{"session": "work", "window": "0"}, 2)
	m.expect(t, "tmux_window_panes", labels{"session": "other", "window": "5"}, 2)
	m.expect(t, "tmux_window_panes", labels{"session": "work", "window": "1"}, 1)
	m.positive(t, "tmux_window_last_activity_timestamp_seconds", labels{"session": "work", "window": "0"})
	m.expect(t, "tmux_window_alert", labels{"session": "work", "window": "3", "type": "bell"}, 1)
	m.expect(t, "tmux_window_alert", labels{"session": "work", "window": "0", "type": "bell"}, 0)

	// Panes. a and b show up in work:0 and other:5 but count once.
	m.expect(t, "tmux_panes", nil, 6)
	m.expect(t, "tmux_pane_info", labels{"session": "work", "window": "0", "pane": a, "command": "sleep"}, 1)
	m.expect(t, "tmux_pane_info", labels{"session": "other", "window": "5", "pane": a, "command": "sleep"}, 1)
	m.value(t, "tmux_pane_history_lines", labels{"session": "work", "pane": a})
	m.expect(t, "tmux_pane_history_limit_lines", labels{"session": "work", "pane": b}, 500)
	m.positive(t, "tmux_pane_history_bytes", labels{"session": "work", "pane": a})
	m.expect(t, "tmux_pane_piped", labels{"session": "work", "pane": a}, 1)
	m.expect(t, "tmux_pane_piped", labels{"session": "work", "pane": b}, 0)
	if progressBar {
		m.expect(t, "tmux_pane_progress_state", labels{"session": "work", "pane": b, "state": "normal"}, 1)
		m.expect(t, "tmux_pane_progress_state", labels{"session": "work", "pane": b, "state": "hidden"}, 0)
		m.expect(t, "tmux_pane_progress_state", labels{"session": "work", "pane": a, "state": "hidden"}, 1)
		m.expect(t, "tmux_pane_progress_ratio", labels{"session": "work", "pane": b}, 0.42)
		m.absent(t, "tmux_pane_progress_ratio", labels{"pane": a})
	} else {
		m.absent(t, "tmux_pane_progress_state", nil)
		m.absent(t, "tmux_pane_progress_ratio", nil)
	}
	m.expect(t, "tmux_pane_dead", labels{"session": "work", "pane": a}, 0)
	m.absent(t, "tmux_pane_dead_timestamp_seconds", labels{"pane": a})

	m.expect(t, "tmux_pane_dead", labels{"pane": exited}, 1)
	m.expect(t, "tmux_pane_exit_status", labels{"pane": exited}, 3)
	m.absent(t, "tmux_pane_exit_signal", labels{"pane": exited})
	m.positive(t, "tmux_pane_dead_timestamp_seconds", labels{"pane": exited})

	m.expect(t, "tmux_pane_dead", labels{"pane": killed}, 1)
	m.expect(t, "tmux_pane_exit_signal", labels{"pane": killed}, 9)
	m.absent(t, "tmux_pane_exit_status", labels{"pane": killed})

	// Clients.
	m.expect(t, "tmux_clients", nil, 1)
	m.expect(t, "tmux_client_info", labels{
		"client": client, "session": "work", "control_mode": "1", "read_only": "0",
	}, 1)
	m.positive(t, "tmux_client_created_timestamp_seconds", labels{"client": client})

	// Processes. Linux only.
	if !proctree.Supported {
		return
	}
	m.expect(t, "tmux_pane_processes", labels{"session": "work", "window": "0", "pane": a}, 1)
	m.expect(t, "tmux_pane_processes", labels{"session": "other", "window": "5", "pane": a}, 1)
	m.expect(t, "tmux_pane_processes", labels{"session": "work", "pane": b}, 3)
	m.positive(t, "tmux_pane_resident_memory_bytes", labels{"session": "work", "pane": a})
	m.value(t, "tmux_pane_cpu_seconds_total", labels{"session": "work", "pane": a})
	m.positive(t, "tmux_pane_cpu_seconds_total", labels{"pane": busy})
	m.absent(t, "tmux_pane_processes", labels{"pane": exited})
	m.absent(t, "tmux_pane_processes", labels{"pane": killed})
}

// TestNoServer checks that tmux reports a missing server in a way the
// exporter recognizes. That is a normal state, not a command error.
func TestNoServer(t *testing.T) {
	s := newServer(t)

	m := scrape(t, newRegistry(t, s.sock))

	m.expect(t, "tmux_up", nil, 0)
	m.absent(t, "tmux_server_info", nil)
	m.absent(t, "tmux_exporter_collector_success", nil)
	m.absent(t, "tmux_exporter_command_errors_total", nil)
}

// TestServerGone scrapes, stops the server and scrapes again.
func TestServerGone(t *testing.T) {
	s := newServer(t)
	s.start("work", "main", "sleep", "3600")
	reg := newRegistry(t, s.sock)

	m := scrape(t, reg)
	m.expect(t, "tmux_up", nil, 1)
	m.expect(t, "tmux_sessions", nil, 1)

	s.tmux("kill-server")
	s.waitFor("server to exit", func() bool {
		_, err := s.exec("list-sessions")
		return err != nil
	})

	m = scrape(t, reg)
	m.expect(t, "tmux_up", nil, 0)
	m.absent(t, "tmux_sessions", nil)
	m.absent(t, "tmux_exporter_command_errors_total", nil)
	m.expect(t, "tmux_exporter_scrapes_total", nil, 2)
}

// TestNamesInCLocale checks free text names in a locale without UTF-8,
// like a systemd unit without LANG. Without -u tmux replaces the tab
// separators and the non ASCII characters with "_".
func TestNamesInCLocale(t *testing.T) {
	const (
		session = "agent ünï: 1"
		window  = "build & test ✓"
	)

	s := newServer(t)
	pane := s.start(session, window, "sleep", "3600")

	// Some tmux versions rewrite characters in session names. Compare
	// with what this tmux stored, read in the UTF-8 locale of the test.
	want := s.tmux("display-message", "-p", "-t", pane, "#{session_name}")
	if !strings.Contains(want, "ünï") {
		t.Fatalf("session name %q lost its non ASCII characters", want)
	}

	t.Setenv("LANG", "C")
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_CTYPE", "C")

	m := scrape(t, newRegistry(t, s.sock))

	m.expect(t, "tmux_session_windows", labels{"session": want}, 1)
	m.expect(t, "tmux_window_info", labels{"session": want, "window": "0", "name": window}, 1)
	m.expect(t, "tmux_pane_info", labels{"session": want, "pane": pane, "command": "sleep"}, 1)
}

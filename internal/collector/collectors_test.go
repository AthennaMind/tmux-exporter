package collector

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestCollectWindows(t *testing.T) {
	// @1 is linked into "work" and "other". It rang the bell in "work".
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-windows": {stdout: "@0\t0\t1\t1796304222\t0\t0\t0\twork\teditor\n" +
			"@1\t1\t2\t1796304230\t1\t0\t1\twork\tclaude\n" +
			"@1\t5\t2\t1796304230\t0\t0\t0\tother\tclaude\n"},
	})

	compare(t, c, `
# HELP tmux_windows Number of tmux windows. A window linked into several sessions counts once.
# TYPE tmux_windows gauge
tmux_windows 2
# HELP tmux_window_info Window name and id. Value is always 1.
# TYPE tmux_window_info gauge
tmux_window_info{name="claude",session="other",window="5",window_id="@1"} 1
tmux_window_info{name="claude",session="work",window="1",window_id="@1"} 1
tmux_window_info{name="editor",session="work",window="0",window_id="@0"} 1
# HELP tmux_window_panes Number of panes in the window.
# TYPE tmux_window_panes gauge
tmux_window_panes{session="other",window="5"} 2
tmux_window_panes{session="work",window="0"} 1
tmux_window_panes{session="work",window="1"} 2
# HELP tmux_window_last_activity_timestamp_seconds Last activity in the window since unix epoch in seconds.
# TYPE tmux_window_last_activity_timestamp_seconds gauge
tmux_window_last_activity_timestamp_seconds{session="other",window="5"} 1.79630423e+09
tmux_window_last_activity_timestamp_seconds{session="work",window="0"} 1.796304222e+09
tmux_window_last_activity_timestamp_seconds{session="work",window="1"} 1.79630423e+09
# HELP tmux_window_alert Window alert flag by type: bell, silence or activity (1 = set, 0 = clear). tmux clears flags when a client views the window.
# TYPE tmux_window_alert gauge
tmux_window_alert{session="other",type="activity",window="5"} 0
tmux_window_alert{session="other",type="bell",window="5"} 0
tmux_window_alert{session="other",type="silence",window="5"} 0
tmux_window_alert{session="work",type="activity",window="0"} 0
tmux_window_alert{session="work",type="activity",window="1"} 1
tmux_window_alert{session="work",type="bell",window="0"} 0
tmux_window_alert{session="work",type="bell",window="1"} 1
tmux_window_alert{session="work",type="silence",window="0"} 0
tmux_window_alert{session="work",type="silence",window="1"} 0
`,
		"tmux_windows",
		"tmux_window_info",
		"tmux_window_panes",
		"tmux_window_last_activity_timestamp_seconds",
		"tmux_window_alert",
	)
}

func TestCollectPanes(t *testing.T) {
	// %1 sits in window @1, linked into "work" and "other". %2 exited 3,
	// %3 was killed by SIGTERM. Both stay because of remain-on-exit. %0
	// sends its output to pipe-pane.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-panes": {stdout: "%0\t@0\t0\t100\t120\t2000\t19640\t0\t\t\t\t1\thidden\t0\twork\tvim\n" +
			"%1\t@1\t1\t101\t5\t2000\t1400\t0\t\t\t\t0\thidden\t0\twork\tclaude\n" +
			"%2\t@1\t1\t102\t0\t2000\t960\t1\t3\t\t1796304231\t0\thidden\t0\twork\tsh\n" +
			"%3\t@2\t2\t103\t0\t2000\t960\t1\t\t15\t1796304232\t0\thidden\t0\twork\tsh\n" +
			"%1\t@1\t5\t101\t5\t2000\t1400\t0\t\t\t\t0\thidden\t0\tother\tclaude\n"},
	})

	compare(t, c, `
# HELP tmux_panes Number of tmux panes. A pane in a window linked into several sessions counts once.
# TYPE tmux_panes gauge
tmux_panes 4
# HELP tmux_pane_info Pane and its current foreground command. Value is always 1.
# TYPE tmux_pane_info gauge
tmux_pane_info{command="claude",pane="%1",session="other",window="5"} 1
tmux_pane_info{command="claude",pane="%1",session="work",window="1"} 1
tmux_pane_info{command="sh",pane="%2",session="work",window="1"} 1
tmux_pane_info{command="sh",pane="%3",session="work",window="2"} 1
tmux_pane_info{command="vim",pane="%0",session="work",window="0"} 1
# HELP tmux_pane_history_lines Number of lines in the pane scrollback.
# TYPE tmux_pane_history_lines gauge
tmux_pane_history_lines{pane="%0",session="work",window="0"} 120
tmux_pane_history_lines{pane="%1",session="other",window="5"} 5
tmux_pane_history_lines{pane="%1",session="work",window="1"} 5
tmux_pane_history_lines{pane="%2",session="work",window="1"} 0
tmux_pane_history_lines{pane="%3",session="work",window="2"} 0
# HELP tmux_pane_history_limit_lines Most lines the pane scrollback keeps, from the history-limit option.
# TYPE tmux_pane_history_limit_lines gauge
tmux_pane_history_limit_lines{pane="%0",session="work",window="0"} 2000
tmux_pane_history_limit_lines{pane="%1",session="other",window="5"} 2000
tmux_pane_history_limit_lines{pane="%1",session="work",window="1"} 2000
tmux_pane_history_limit_lines{pane="%2",session="work",window="1"} 2000
tmux_pane_history_limit_lines{pane="%3",session="work",window="2"} 2000
# HELP tmux_pane_history_bytes Memory tmux uses for the pane scrollback and visible screen in bytes.
# TYPE tmux_pane_history_bytes gauge
tmux_pane_history_bytes{pane="%0",session="work",window="0"} 19640
tmux_pane_history_bytes{pane="%1",session="other",window="5"} 1400
tmux_pane_history_bytes{pane="%1",session="work",window="1"} 1400
tmux_pane_history_bytes{pane="%2",session="work",window="1"} 960
tmux_pane_history_bytes{pane="%3",session="work",window="2"} 960
# HELP tmux_pane_piped Pane output goes to a pipe-pane command (1 = yes, 0 = no).
# TYPE tmux_pane_piped gauge
tmux_pane_piped{pane="%0",session="work",window="0"} 1
tmux_pane_piped{pane="%1",session="other",window="5"} 0
tmux_pane_piped{pane="%1",session="work",window="1"} 0
tmux_pane_piped{pane="%2",session="work",window="1"} 0
tmux_pane_piped{pane="%3",session="work",window="2"} 0
# HELP tmux_pane_dead Pane process exited and remain-on-exit kept the pane (1 = dead, 0 = running).
# TYPE tmux_pane_dead gauge
tmux_pane_dead{pane="%0",session="work",window="0"} 0
tmux_pane_dead{pane="%1",session="other",window="5"} 0
tmux_pane_dead{pane="%1",session="work",window="1"} 0
tmux_pane_dead{pane="%2",session="work",window="1"} 1
tmux_pane_dead{pane="%3",session="work",window="2"} 1
# HELP tmux_pane_exit_status Exit status of a dead pane. Absent when the pane runs or was killed by a signal.
# TYPE tmux_pane_exit_status gauge
tmux_pane_exit_status{pane="%2",session="work",window="1"} 3
# HELP tmux_pane_exit_signal Signal number that killed a dead pane. Absent when the pane runs or exited normally.
# TYPE tmux_pane_exit_signal gauge
tmux_pane_exit_signal{pane="%3",session="work",window="2"} 15
# HELP tmux_pane_dead_timestamp_seconds Time the pane died since unix epoch in seconds. Absent for running panes.
# TYPE tmux_pane_dead_timestamp_seconds gauge
tmux_pane_dead_timestamp_seconds{pane="%2",session="work",window="1"} 1.796304231e+09
tmux_pane_dead_timestamp_seconds{pane="%3",session="work",window="2"} 1.796304232e+09
`,
		"tmux_panes",
		"tmux_pane_info",
		"tmux_pane_history_lines",
		"tmux_pane_history_limit_lines",
		"tmux_pane_history_bytes",
		"tmux_pane_piped",
		"tmux_pane_dead",
		"tmux_pane_exit_status",
		"tmux_pane_exit_signal",
		"tmux_pane_dead_timestamp_seconds",
	)
}

func TestCollectPanesProgress(t *testing.T) {
	// %0 is at 42%. %1 failed at 80%. %2 turned indeterminate and tmux
	// kept its old 30%. %3 runs on tmux without a progress bar. %4 has a
	// state this exporter does not know yet.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-panes": {stdout: "%0\t@0\t0\t100\t0\t2000\t960\t0\t\t\t\t0\tnormal\t42\twork\tclaude\n" +
			"%1\t@1\t1\t101\t0\t2000\t960\t0\t\t\t\t0\terror\t80\twork\tclaude\n" +
			"%2\t@2\t2\t102\t0\t2000\t960\t0\t\t\t\t0\tindeterminate\t30\twork\tclaude\n" +
			"%3\t@3\t3\t103\t0\t2000\t960\t0\t\t\t\t0\t\t\twork\tclaude\n" +
			"%4\t@4\t4\t104\t0\t2000\t960\t0\t\t\t\t0\tblinking\t5\twork\tclaude\n"},
	})

	compare(t, c, `
# HELP tmux_pane_progress_state Progress bar state the application set with OSC 9;4: hidden, normal, error, indeterminate or paused (1 = current, 0 = not). Absent on tmux without progress bar support.
# TYPE tmux_pane_progress_state gauge
tmux_pane_progress_state{pane="%0",session="work",state="error",window="0"} 0
tmux_pane_progress_state{pane="%0",session="work",state="hidden",window="0"} 0
tmux_pane_progress_state{pane="%0",session="work",state="indeterminate",window="0"} 0
tmux_pane_progress_state{pane="%0",session="work",state="normal",window="0"} 1
tmux_pane_progress_state{pane="%0",session="work",state="paused",window="0"} 0
tmux_pane_progress_state{pane="%1",session="work",state="error",window="1"} 1
tmux_pane_progress_state{pane="%1",session="work",state="hidden",window="1"} 0
tmux_pane_progress_state{pane="%1",session="work",state="indeterminate",window="1"} 0
tmux_pane_progress_state{pane="%1",session="work",state="normal",window="1"} 0
tmux_pane_progress_state{pane="%1",session="work",state="paused",window="1"} 0
tmux_pane_progress_state{pane="%2",session="work",state="error",window="2"} 0
tmux_pane_progress_state{pane="%2",session="work",state="hidden",window="2"} 0
tmux_pane_progress_state{pane="%2",session="work",state="indeterminate",window="2"} 1
tmux_pane_progress_state{pane="%2",session="work",state="normal",window="2"} 0
tmux_pane_progress_state{pane="%2",session="work",state="paused",window="2"} 0
tmux_pane_progress_state{pane="%4",session="work",state="blinking",window="4"} 1
tmux_pane_progress_state{pane="%4",session="work",state="error",window="4"} 0
tmux_pane_progress_state{pane="%4",session="work",state="hidden",window="4"} 0
tmux_pane_progress_state{pane="%4",session="work",state="indeterminate",window="4"} 0
tmux_pane_progress_state{pane="%4",session="work",state="normal",window="4"} 0
tmux_pane_progress_state{pane="%4",session="work",state="paused",window="4"} 0
# HELP tmux_pane_progress_ratio Progress bar progress from 0 to 1. Absent when the bar is hidden or indeterminate.
# TYPE tmux_pane_progress_ratio gauge
tmux_pane_progress_ratio{pane="%0",session="work",window="0"} 0.42
tmux_pane_progress_ratio{pane="%1",session="work",window="1"} 0.8
`, "tmux_pane_progress_state", "tmux_pane_progress_ratio")
}

func TestCollectPanesError(t *testing.T) {
	// A broken list-panes only drops pane metrics. Other collectors still report.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions":   {stdout: "$0\t1\t1\t1796303143\t1796303143\t\twork\n"},
		"list-panes":      {stdout: "garbage\n"},
	})

	compare(t, c, `
# HELP tmux_sessions Number of tmux sessions.
# TYPE tmux_sessions gauge
tmux_sessions 1
# HELP tmux_exporter_command_errors_total Total number of failed tmux commands by sub command.
# TYPE tmux_exporter_command_errors_total counter
tmux_exporter_command_errors_total{command="list-panes"} 1
`, "tmux_sessions", "tmux_panes", "tmux_exporter_command_errors_total")
}

func TestCollectWindowsPanesDisabled(t *testing.T) {
	// Both commands fail: any call would count an error.
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-windows":    {stderr: "must not be called\n", err: errExit},
		"list-panes":      {stderr: "must not be called\n", err: errExit},
	}, WithoutWindowsCollector(), WithoutPanesCollector())

	compare(t, c, `
# HELP tmux_sessions Number of tmux sessions.
# TYPE tmux_sessions gauge
tmux_sessions 0
`, "tmux_sessions", "tmux_windows", "tmux_panes", "tmux_exporter_command_errors_total")
}

func TestCollectClients(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-clients": {stdout: "898846\t1796304700\t1796304702\t0\t0\t/dev/pts/0\txterm-256color\tuser\tother\n" +
			"900494\t1796304718\t1796304718\t1\t1\tclient-900494\txterm-256color\tuser\twork\n"},
	})

	compare(t, c, `
# HELP tmux_clients Number of clients attached to the tmux server, control mode clients included.
# TYPE tmux_clients gauge
tmux_clients 2
# HELP tmux_client_info Client session, terminal, user and mode. Value is always 1.
# TYPE tmux_client_info gauge
tmux_client_info{client="/dev/pts/0",control_mode="0",read_only="0",session="other",termname="xterm-256color",user="user"} 1
tmux_client_info{client="client-900494",control_mode="1",read_only="1",session="work",termname="xterm-256color",user="user"} 1
# HELP tmux_client_created_timestamp_seconds Time the client attached since unix epoch in seconds.
# TYPE tmux_client_created_timestamp_seconds gauge
tmux_client_created_timestamp_seconds{client="/dev/pts/0"} 1.7963047e+09
tmux_client_created_timestamp_seconds{client="client-900494"} 1.796304718e+09
# HELP tmux_client_last_activity_timestamp_seconds Last input from the client since unix epoch in seconds.
# TYPE tmux_client_last_activity_timestamp_seconds gauge
tmux_client_last_activity_timestamp_seconds{client="/dev/pts/0"} 1.796304702e+09
tmux_client_last_activity_timestamp_seconds{client="client-900494"} 1.796304718e+09
`,
		"tmux_clients",
		"tmux_client_info",
		"tmux_client_created_timestamp_seconds",
		"tmux_client_last_activity_timestamp_seconds",
	)
}

func TestCollectClientsDisabled(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-clients":    {stderr: "must not be called\n", err: errExit},
	}, WithoutClientsCollector())

	compare(t, c, `
# HELP tmux_sessions Number of tmux sessions.
# TYPE tmux_sessions gauge
tmux_sessions 0
`, "tmux_sessions", "tmux_clients", "tmux_exporter_command_errors_total")
}

func TestCollectorSuccessAndDuration(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-sessions":   {stdout: "garbage\n"},
	})

	compare(t, c, `
# HELP tmux_exporter_collector_success Did the collector succeed on the last scrape. (1 = yes, 0 = no). Absent when tmux was down.
# TYPE tmux_exporter_collector_success gauge
tmux_exporter_collector_success{collector="client"} 1
tmux_exporter_collector_success{collector="pane"} 1
tmux_exporter_collector_success{collector="session"} 0
tmux_exporter_collector_success{collector="window"} 1
`, "tmux_exporter_collector_success")

	if n := testutil.CollectAndCount(c, "tmux_exporter_collector_duration_seconds"); n != 4 {
		t.Errorf("got %d duration series, want 4", n)
	}
}

func TestCollectorSuccessAbsentWhenDown(t *testing.T) {
	c := newTestCollector(t, map[string]reply{
		"display-message": {stderr: "no server running on /tmp/tmux-1000/default\n", err: errExit},
	})

	for _, name := range []string{"tmux_exporter_collector_success", "tmux_exporter_collector_duration_seconds"} {
		if n := testutil.CollectAndCount(c, name); n != 0 {
			t.Errorf("got %d %s series, want 0", n, name)
		}
	}
}

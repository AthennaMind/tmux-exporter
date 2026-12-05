## tmux Exporter Metrics List

This table lists each metric, its labels, the subsystem it belongs to, its description and how to disable it.

The screenshots come from the Grafana dashboard in [deploy/grafana/dashboard-v1.json](../deploy/grafana/dashboard-v1.json).

### General

![general](https://raw.githubusercontent.com/AthennaMind/assets/main/tmux-exporter/general.png)

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_up | Gauge | n/a | n/a | Was the tmux server reachable on the last scrape (1 = yes, 0 = no) | n/a |
tmux_server_info | Gauge | version, socket_path | n/a | Information about the tmux server. Value is always 1 | n/a |
tmux_server_start_time_seconds | Gauge | n/a | n/a | Start time of the tmux server since unix epoch in seconds | n/a |
tmux_exporter_scrapes_total | Counter | n/a | n/a | Total number of times tmux was scraped for metrics | n/a |
tmux_exporter_command_errors_total | Counter | command | n/a | Total number of failed tmux commands by sub command | n/a |
tmux_exporter_collector_success | Gauge | collector | n/a | Did the collector succeed on the last scrape (1 = yes, 0 = no). Absent when tmux was down | n/a |
tmux_exporter_collector_duration_seconds | Gauge | collector | n/a | Duration of the collector on the last scrape in seconds | n/a |

### Sessions

![sessions](https://raw.githubusercontent.com/AthennaMind/assets/main/tmux-exporter/sessions.png)

The `session` label is the session name. tmux keeps names unique per server. Renaming a session starts a new series. `tmux_session_attached` counts control mode clients too, the same way tmux does.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_sessions | Gauge | n/a | Sessions | Number of tmux sessions | --exporter.disable-sessions |
tmux_session_attached | Gauge | session | Sessions | Number of clients attached to the session | --exporter.disable-sessions |
tmux_session_windows | Gauge | session | Sessions | Number of windows in the session | --exporter.disable-sessions |
tmux_session_created_timestamp_seconds | Gauge | session | Sessions | Creation time of the session since unix epoch in seconds | --exporter.disable-sessions |
tmux_session_last_activity_timestamp_seconds | Gauge | session | Sessions | Last activity in the session since unix epoch in seconds | --exporter.disable-sessions |
tmux_session_last_attached_timestamp_seconds | Gauge | session | Sessions | Last time a client attached since unix epoch in seconds. Absent when never attached | --exporter.disable-sessions |

Example alerts:

```yaml
# Nothing happened in a session for 6 hours.
- alert: TmuxSessionIdle
  expr: time() - tmux_session_last_activity_timestamp_seconds > 6 * 3600
# Nobody attached to a session for 7 days.
- alert: TmuxSessionAbandoned
  expr: time() - tmux_session_last_attached_timestamp_seconds > 7 * 86400
```

### Windows

![windows](https://raw.githubusercontent.com/AthennaMind/assets/main/tmux-exporter/windows.png)

Labels are `session` (name) and `window` (index). The window name changes with `automatic-rename`, so it only appears in `tmux_window_info`. A window linked into several sessions has one series per session.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_windows | Gauge | n/a | Windows | Number of tmux windows. A linked window counts once | --exporter.disable-windows |
tmux_window_info | Gauge | session, window, window_id, name | Windows | Window name and stable id. Value is always 1 | --exporter.disable-windows |
tmux_window_panes | Gauge | session, window | Windows | Number of panes in the window | --exporter.disable-windows |
tmux_window_last_activity_timestamp_seconds | Gauge | session, window | Windows | Last activity in the window since unix epoch in seconds | --exporter.disable-windows |
tmux_window_alert | Gauge | session, window, type | Windows | Alert flag by type: bell, silence, activity (1 = set, 0 = clear). tmux clears it when a client views the window | --exporter.disable-windows |

### Panes

![panes](https://raw.githubusercontent.com/AthennaMind/assets/main/tmux-exporter/panes.png)

Labels are `session` (name), `window` (index) and `pane` (stable id like `%3`). The current command changes all the time, so it only appears in `tmux_pane_info`.

Dead pane metrics need `remain-on-exit` on. Without it tmux closes the pane when its process exits and there is nothing left to report.

tmux 3.6 and older apply a `history-limit` change only to panes created after it. Newer tmux also trims the scrollback of existing panes.

Applications set the progress bar with the OSC 9;4 escape sequence, for example `printf '\033]9;4;1;42\033\\'` for 42%. tmux 3.6 and older have no progress bar, so both progress metrics are absent there.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_panes | Gauge | n/a | Panes | Number of tmux panes. A pane in a linked window counts once | --exporter.disable-panes |
tmux_pane_info | Gauge | session, window, pane, command | Panes | Pane and its current foreground command. Value is always 1 | --exporter.disable-panes |
tmux_pane_history_lines | Gauge | session, window, pane | Panes | Number of lines in the pane scrollback | --exporter.disable-panes |
tmux_pane_history_limit_lines | Gauge | session, window, pane | Panes | Most lines the pane scrollback keeps, from the history-limit option | --exporter.disable-panes |
tmux_pane_history_bytes | Gauge | session, window, pane | Panes | Memory tmux uses for the pane scrollback and visible screen in bytes | --exporter.disable-panes |
tmux_pane_piped | Gauge | session, window, pane | Panes | Pane output goes to a pipe-pane command (1 = yes, 0 = no) | --exporter.disable-panes |
tmux_pane_progress_state | Gauge | session, window, pane, state | Panes | Progress bar state by state: hidden, normal, error, indeterminate, paused (1 = current, 0 = not). Absent on tmux 3.6 and older | --exporter.disable-panes |
tmux_pane_progress_ratio | Gauge | session, window, pane | Panes | Progress bar progress from 0 to 1. Absent when the bar is hidden or indeterminate | --exporter.disable-panes |
tmux_pane_dead | Gauge | session, window, pane | Panes | Pane process exited and remain-on-exit kept the pane (1 = dead, 0 = running) | --exporter.disable-panes |
tmux_pane_exit_status | Gauge | session, window, pane | Panes | Exit status of a dead pane. Absent when running or killed by a signal | --exporter.disable-panes |
tmux_pane_exit_signal | Gauge | session, window, pane | Panes | Signal that killed a dead pane. Absent when running or exited normally | --exporter.disable-panes |
tmux_pane_dead_timestamp_seconds | Gauge | session, window, pane | Panes | Time the pane died since unix epoch in seconds. Absent for running panes | --exporter.disable-panes |

Example queries and alerts:

```yaml
# Panes per command, for example how many claude or codex agents run.
#   count by (command) (tmux_pane_info)

# A pane process exited with an error.
- alert: TmuxPaneFailed
  expr: tmux_pane_exit_status > 0
  annotations:
    summary: "{{ $labels.session }}:{{ $labels.window }} pane {{ $labels.pane }} exited {{ $value }}"
# Something rang the bell, for example an agent waiting for input.
- alert: TmuxWindowBell
  expr: tmux_window_alert{type="bell"} == 1

# Scrollback memory of the whole server. max by (pane) counts a pane in a
# linked window once.
#   sum(max by (pane) (tmux_pane_history_bytes))

# How full each scrollback is, from 0 to 1.
#   tmux_pane_history_lines / tmux_pane_history_limit_lines

# An application put its progress bar in the error state.
- alert: TmuxPaneProgressError
  expr: tmux_pane_progress_state{state="error"} == 1
# pipe-pane logging stopped for a pane in session work.
- alert: TmuxPaneNotPiped
  expr: tmux_pane_piped{session="work"} == 0
```

### Clients

![clients](https://raw.githubusercontent.com/AthennaMind/assets/main/tmux-exporter/clients.png)

The `client` label is the client name: the tty path for terminals, `client-<pid>` for control mode clients. tmux `client_flags` is left out on purpose. It flips `focused` every time you switch terminal windows.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_clients | Gauge | n/a | Clients | Number of attached clients, control mode clients included | --exporter.disable-clients |
tmux_client_info | Gauge | client, session, termname, user, control_mode, read_only | Clients | Client session, terminal, user and mode. Value is always 1 | --exporter.disable-clients |
tmux_client_created_timestamp_seconds | Gauge | client | Clients | Time the client attached since unix epoch in seconds | --exporter.disable-clients |
tmux_client_last_activity_timestamp_seconds | Gauge | client | Clients | Last input from the client since unix epoch in seconds | --exporter.disable-clients |

### Processes

![processes](https://raw.githubusercontent.com/AthennaMind/assets/main/tmux-exporter/processes.png)

Opt in with `--exporter.enable-processes`. Linux only for now. It reads every process on the host each scrape. On a desktop with about 800 processes one scan took about 45 ms. `tmux_exporter_collector_duration_seconds{collector="process"}` shows the cost on your host.

Labels match the pane metrics: `session`, `window` and `pane`. Each value sums the pane process and all its descendants. Dead panes are skipped.

- CPU counts each process's own time plus the time of children it already waited for. The counter stays mostly monotonic as subprocesses come and go. It can drop when a child is orphaned and moves to init, and `rate()` then shows a false spike.
- Resident memory counts pages shared between processes once per process. Good for spotting a runaway agent, not for exact accounting.
- In a container, run with `--pid=host`. Without it the exporter can not see the pane processes and logs a warning once.

| Metric Name | Type | Labels | Subsystem | Description | Enable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_pane_processes | Gauge | session, window, pane | Processes | Number of processes in the pane process tree | --exporter.enable-processes |
tmux_pane_cpu_seconds_total | Counter | session, window, pane | Processes | CPU time of the pane process tree in seconds, reaped children included | --exporter.enable-processes |
tmux_pane_resident_memory_bytes | Gauge | session, window, pane | Processes | Resident memory of the pane process tree in bytes | --exporter.enable-processes |

Example queries:

```yaml
# CPU cores used per agent, with its command:
#   rate(tmux_pane_cpu_seconds_total[5m])
#     * on (session, window, pane) group_left (command) tmux_pane_info

# An agent pane that has done nothing for 30 minutes.
- alert: TmuxAgentIdle
  expr: |
    rate(tmux_pane_cpu_seconds_total[30m]) < 0.001
      and on (session, window, pane) tmux_pane_info{command=~"claude|codex"}
```

## tmux Exporter Metrics List

This table lists each metric, its labels, the subsystem it belongs to, its description and how to disable it.

### General

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_up | Gauge | n/a | n/a | Was the tmux server reachable on the last scrape (1 = yes, 0 = no) | n/a |
tmux_server_info | Gauge | version, socket_path | n/a | Information about the tmux server. Value is always 1 | n/a |
tmux_server_start_time_seconds | Gauge | n/a | n/a | Start time of the tmux server since unix epoch in seconds | n/a |
tmux_exporter_scrapes_total | Counter | n/a | n/a | Total number of times tmux was scraped for metrics | n/a |
tmux_exporter_command_errors_total | Counter | command | n/a | Total number of failed tmux commands by sub command | n/a |

### Sessions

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

Labels are `session` (name) and `window` (index). The window name changes with `automatic-rename`, so it only appears in `tmux_window_info`. A window linked into several sessions has one series per session.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_windows | Gauge | n/a | Windows | Number of tmux windows. A linked window counts once | --exporter.disable-windows |
tmux_window_info | Gauge | session, window, window_id, name | Windows | Window name and stable id. Value is always 1 | --exporter.disable-windows |
tmux_window_panes | Gauge | session, window | Windows | Number of panes in the window | --exporter.disable-windows |
tmux_window_last_activity_timestamp_seconds | Gauge | session, window | Windows | Last activity in the window since unix epoch in seconds | --exporter.disable-windows |
tmux_window_alert | Gauge | session, window, type | Windows | Alert flag by type: bell, silence, activity (1 = set, 0 = clear). tmux clears it when a client views the window | --exporter.disable-windows |

### Panes

Labels are `session` (name), `window` (index) and `pane` (stable id like `%3`). The current command changes all the time, so it only appears in `tmux_pane_info`.

Dead pane metrics need `remain-on-exit` on. Without it tmux closes the pane when its process exits and there is nothing left to report.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_panes | Gauge | n/a | Panes | Number of tmux panes. A pane in a linked window counts once | --exporter.disable-panes |
tmux_pane_info | Gauge | session, window, pane, command | Panes | Pane and its current foreground command. Value is always 1 | --exporter.disable-panes |
tmux_pane_history_lines | Gauge | session, window, pane | Panes | Number of lines in the pane scrollback | --exporter.disable-panes |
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
```

### Clients

The `client` label is the client name: the tty path for terminals, `client-<pid>` for control mode clients. tmux `client_flags` is left out on purpose. It flips `focused` every time you switch terminal windows.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_clients | Gauge | n/a | Clients | Number of attached clients, control mode clients included | --exporter.disable-clients |
tmux_client_info | Gauge | client, session, termname, user, control_mode, read_only | Clients | Client session, terminal, user and mode. Value is always 1 | --exporter.disable-clients |
tmux_client_created_timestamp_seconds | Gauge | client | Clients | Time the client attached since unix epoch in seconds | --exporter.disable-clients |
tmux_client_last_activity_timestamp_seconds | Gauge | client | Clients | Last input from the client since unix epoch in seconds | --exporter.disable-clients |

### Planned

Not implemented yet. Names and labels may change before the first release.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_pane_processes | Gauge | session, window, pane | Process | Number of processes in the pane process tree | opt in |
tmux_pane_cpu_seconds_total | Counter | session, window, pane | Process | CPU time used by the pane process tree | opt in |
tmux_pane_resident_memory_bytes | Gauge | session, window, pane | Process | Resident memory of the pane process tree | opt in |

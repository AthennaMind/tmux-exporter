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

The `session` label is the session name. tmux keeps names unique per server. Renaming a session starts a new series.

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

### Planned

Not implemented yet. Names and labels may change before the first release.

| Metric Name | Type | Labels | Subsystem | Description | Disable Flag |
| --- | --- | --- | --- | --- | --- |
tmux_window_last_activity_timestamp_seconds | Gauge | session, window | Windows | Last activity in the window | n/a |
tmux_window_alert | Gauge | session, window, type | Windows | Bell, silence or activity flag set on the window | n/a |
tmux_pane_info | Gauge | session, window, pane, command | Panes | Pane and its current command. Value is always 1 | n/a |
tmux_pane_dead | Gauge | session, window, pane | Panes | Pane process exited (needs remain-on-exit) | n/a |
tmux_pane_exit_status | Gauge | session, window, pane | Panes | Exit status of a dead pane | n/a |
tmux_pane_history_lines | Gauge | session, window, pane | Panes | Lines in the pane scrollback | n/a |
tmux_panes_by_command | Gauge | command | Panes | Number of panes per current command | n/a |
tmux_clients | Gauge | termname | Clients | Number of attached clients | n/a |

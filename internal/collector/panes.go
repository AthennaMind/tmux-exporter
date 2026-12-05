package collector

import (
	"log/slog"
	"strconv"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// paneCollector exports per pane metrics from one list-panes -a call.
//
// Labels are session (name), window (index) and pane (the stable "%N" id).
// The current command changes all the time, so it only appears in
// tmux_pane_info.
type paneCollector struct {
	log       *slog.Logger
	subsystem string

	panes         *prometheus.Desc
	info          *prometheus.Desc
	historyLines  *prometheus.Desc
	historyLimit  *prometheus.Desc
	historyBytes  *prometheus.Desc
	piped         *prometheus.Desc
	progressState *prometheus.Desc
	progress      *prometheus.Desc
	dead          *prometheus.Desc
	exitStatus    *prometheus.Desc
	exitSignal    *prometheus.Desc
	deadSince     *prometheus.Desc
}

// progressStates are the progress bar states tmux knows. Every pane
// reports all of them, so a state change never starts a new series.
var progressStates = []string{
	tmux.ProgressHidden,
	tmux.ProgressNormal,
	tmux.ProgressError,
	tmux.ProgressIndeterminate,
	tmux.ProgressPaused,
}

func init() {
	collectorInstances = append(collectorInstances, &paneCollector{
		subsystem: PanesSubsystem,
	})
}

func (c *paneCollector) Name() string {
	return c.subsystem
}

func (c *paneCollector) Register(namespace string, log *slog.Logger) {
	c.log = log
	c.log.Debug("Registering collector", "collector", c.Name())

	labels := []string{"session", "window", "pane"}

	c.panes = buildPrometheusDesc("", "panes",
		"Number of tmux panes. A pane in a window linked into several sessions counts once.",
		nil,
	)
	c.info = buildPrometheusDesc(c.subsystem, "info",
		"Pane and its current foreground command. Value is always 1.",
		append(labels, "command"),
	)
	c.historyLines = buildPrometheusDesc(c.subsystem, "history_lines",
		"Number of lines in the pane scrollback.",
		labels,
	)
	c.historyLimit = buildPrometheusDesc(c.subsystem, "history_limit_lines",
		"Most lines the pane scrollback keeps, from the history-limit option.",
		labels,
	)
	c.historyBytes = buildPrometheusDesc(c.subsystem, "history_bytes",
		"Memory tmux uses for the pane scrollback and visible screen in bytes.",
		labels,
	)
	c.piped = buildPrometheusDesc(c.subsystem, "piped",
		"Pane output goes to a pipe-pane command (1 = yes, 0 = no).",
		labels,
	)
	c.progressState = buildPrometheusDesc(c.subsystem, "progress_state",
		"Progress bar state the application set with OSC 9;4: hidden, normal, error, indeterminate or paused (1 = current, 0 = not). Absent on tmux without progress bar support.",
		append(labels, "state"),
	)
	c.progress = buildPrometheusDesc(c.subsystem, "progress_ratio",
		"Progress bar progress from 0 to 1. Absent when the bar is hidden or indeterminate.",
		labels,
	)
	c.dead = buildPrometheusDesc(c.subsystem, "dead",
		"Pane process exited and remain-on-exit kept the pane (1 = dead, 0 = running).",
		labels,
	)
	c.exitStatus = buildPrometheusDesc(c.subsystem, "exit_status",
		"Exit status of a dead pane. Absent when the pane runs or was killed by a signal.",
		labels,
	)
	c.exitSignal = buildPrometheusDesc(c.subsystem, "exit_signal",
		"Signal number that killed a dead pane. Absent when the pane runs or exited normally.",
		labels,
	)
	c.deadSince = buildPrometheusDesc(c.subsystem, "dead_timestamp_seconds",
		"Time the pane died since unix epoch in seconds. Absent for running panes.",
		labels,
	)
}

func (c *paneCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.panes
	ch <- c.info
	ch <- c.historyLines
	ch <- c.historyLimit
	ch <- c.historyBytes
	ch <- c.piped
	ch <- c.progressState
	ch <- c.progress
	ch <- c.dead
	ch <- c.exitStatus
	ch <- c.exitSignal
	ch <- c.deadSince
}

func (c *paneCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) error {
	panes, err := client.ListPanes()
	if err != nil {
		return err
	}

	type key struct {
		session string
		id      string
	}
	seen := make(map[key]struct{}, len(panes))
	ids := make(map[string]struct{}, len(panes))

	for _, p := range panes {
		k := key{p.Session, p.ID}
		if _, dup := seen[k]; dup {
			c.log.Warn("duplicate tmux pane; skipping", "session", p.Session, "pane", p.ID)
			continue
		}
		seen[k] = struct{}{}
		ids[p.ID] = struct{}{}

		lv := []string{p.Session, strconv.Itoa(p.WindowIndex), p.ID}

		ch <- prometheus.MustNewConstMetric(c.info, prometheus.GaugeValue, 1, append(lv, p.Command)...)
		ch <- prometheus.MustNewConstMetric(c.historyLines, prometheus.GaugeValue, float64(p.HistoryLines), lv...)
		ch <- prometheus.MustNewConstMetric(c.historyLimit, prometheus.GaugeValue, float64(p.HistoryLimit), lv...)
		ch <- prometheus.MustNewConstMetric(c.historyBytes, prometheus.GaugeValue, float64(p.HistoryBytes), lv...)
		ch <- prometheus.MustNewConstMetric(c.piped, prometheus.GaugeValue, boolToFloat(p.Piped), lv...)
		c.sendProgress(ch, p, lv)
		ch <- prometheus.MustNewConstMetric(c.dead, prometheus.GaugeValue, boolToFloat(p.Dead), lv...)

		if !p.Dead {
			continue
		}
		if p.ExitStatus.Valid {
			ch <- prometheus.MustNewConstMetric(c.exitStatus, prometheus.GaugeValue, float64(p.ExitStatus.Value), lv...)
		}
		if p.ExitSignal.Valid {
			ch <- prometheus.MustNewConstMetric(c.exitSignal, prometheus.GaugeValue, float64(p.ExitSignal.Value), lv...)
		}
		sendTimestamp(ch, c.deadSince, p.DeadSince, lv...)
	}

	ch <- prometheus.MustNewConstMetric(c.panes, prometheus.GaugeValue, float64(len(ids)))
	return nil
}

// sendProgress sends the progress bar state and, when it means something,
// the progress.
func (c *paneCollector) sendProgress(ch chan<- prometheus.Metric, p tmux.Pane, lv []string) {
	// Empty on tmux without progress bar support.
	if p.ProgressState == "" {
		return
	}

	known := false
	for _, state := range progressStates {
		v := 0.0
		if state == p.ProgressState {
			v = 1
			known = true
		}
		ch <- prometheus.MustNewConstMetric(c.progressState, prometheus.GaugeValue, v, append(lv, state)...)
	}
	if !known {
		// A newer tmux may add states. Report them, do not drop them.
		ch <- prometheus.MustNewConstMetric(c.progressState, prometheus.GaugeValue, 1, append(lv, p.ProgressState)...)
	}

	// tmux keeps the last progress when the bar turns indeterminate.
	switch p.ProgressState {
	case tmux.ProgressNormal, tmux.ProgressError, tmux.ProgressPaused:
		if p.Progress.Valid {
			ch <- prometheus.MustNewConstMetric(c.progress, prometheus.GaugeValue, float64(p.Progress.Value)/100, lv...)
		}
	}
}

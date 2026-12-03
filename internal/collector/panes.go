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

	panes        *prometheus.Desc
	info         *prometheus.Desc
	historyLines *prometheus.Desc
	dead         *prometheus.Desc
	exitStatus   *prometheus.Desc
	exitSignal   *prometheus.Desc
	deadSince    *prometheus.Desc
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
	ch <- c.dead
	ch <- c.exitStatus
	ch <- c.exitSignal
	ch <- c.deadSince
}

func (c *paneCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) *tmux.CommandError {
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

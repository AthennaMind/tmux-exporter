package collector

import (
	"log/slog"
	"strconv"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// windowCollector exports per window metrics from one list-windows -a call.
//
// Labels are session (name) and window (index). The window name changes
// with automatic-rename, so it only appears in tmux_window_info.
type windowCollector struct {
	log       *slog.Logger
	subsystem string

	windows      *prometheus.Desc
	info         *prometheus.Desc
	panes        *prometheus.Desc
	lastActivity *prometheus.Desc
	alert        *prometheus.Desc
}

func init() {
	collectorInstances = append(collectorInstances, &windowCollector{
		subsystem: WindowsSubsystem,
	})
}

func (c *windowCollector) Name() string {
	return c.subsystem
}

func (c *windowCollector) Register(namespace string, log *slog.Logger) {
	c.log = log
	c.log.Debug("Registering collector", "collector", c.Name())

	labels := []string{"session", "window"}

	c.windows = buildPrometheusDesc("", "windows",
		"Number of tmux windows. A window linked into several sessions counts once.",
		nil,
	)
	c.info = buildPrometheusDesc(c.subsystem, "info",
		"Window name and id. Value is always 1.",
		append(labels, "window_id", "name"),
	)
	c.panes = buildPrometheusDesc(c.subsystem, "panes",
		"Number of panes in the window.",
		labels,
	)
	c.lastActivity = buildPrometheusDesc(c.subsystem, "last_activity_timestamp_seconds",
		"Last activity in the window since unix epoch in seconds.",
		labels,
	)
	c.alert = buildPrometheusDesc(c.subsystem, "alert",
		"Window alert flag by type: bell, silence or activity (1 = set, 0 = clear). tmux clears flags when a client views the window.",
		append(labels, "type"),
	)
}

func (c *windowCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.windows
	ch <- c.info
	ch <- c.panes
	ch <- c.lastActivity
	ch <- c.alert
}

func (c *windowCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) *tmux.CommandError {
	windows, err := client.ListWindows()
	if err != nil {
		return err
	}

	type key struct {
		session string
		index   int
	}
	seen := make(map[key]struct{}, len(windows))
	ids := make(map[string]struct{}, len(windows))

	for _, w := range windows {
		k := key{w.Session, w.Index}
		if _, dup := seen[k]; dup {
			c.log.Warn("duplicate tmux window; skipping", "session", w.Session, "window", w.Index, "window_id", w.ID)
			continue
		}
		seen[k] = struct{}{}
		ids[w.ID] = struct{}{}

		window := strconv.Itoa(w.Index)
		ch <- prometheus.MustNewConstMetric(c.info, prometheus.GaugeValue, 1, w.Session, window, w.ID, w.Name)
		ch <- prometheus.MustNewConstMetric(c.panes, prometheus.GaugeValue, float64(w.Panes), w.Session, window)
		sendTimestamp(ch, c.lastActivity, w.LastActivity, w.Session, window)
		ch <- prometheus.MustNewConstMetric(c.alert, prometheus.GaugeValue, boolToFloat(w.Bell), w.Session, window, "bell")
		ch <- prometheus.MustNewConstMetric(c.alert, prometheus.GaugeValue, boolToFloat(w.Silence), w.Session, window, "silence")
		ch <- prometheus.MustNewConstMetric(c.alert, prometheus.GaugeValue, boolToFloat(w.Activity), w.Session, window, "activity")
	}

	ch <- prometheus.MustNewConstMetric(c.windows, prometheus.GaugeValue, float64(len(ids)))
	return nil
}

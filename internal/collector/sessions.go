package collector

import (
	"log/slog"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// sessionCollector exports per session metrics from one list-sessions call.
//
// The session label is the session name. tmux keeps names unique per
// server. A rename starts a new series.
type sessionCollector struct {
	log       *slog.Logger
	subsystem string

	sessions     *prometheus.Desc
	attached     *prometheus.Desc
	windows      *prometheus.Desc
	created      *prometheus.Desc
	lastActivity *prometheus.Desc
	lastAttached *prometheus.Desc
}

func init() {
	collectorInstances = append(collectorInstances, &sessionCollector{
		subsystem: SessionsSubsystem,
	})
}

func (c *sessionCollector) Name() string {
	return c.subsystem
}

func (c *sessionCollector) Register(namespace string, log *slog.Logger) {
	c.log = log
	c.log.Debug("Registering collector", "collector", c.Name())

	labels := []string{"session"}

	c.sessions = buildPrometheusDesc("", "sessions",
		"Number of tmux sessions.",
		nil,
	)
	c.attached = buildPrometheusDesc(c.subsystem, "attached",
		"Number of clients attached to the session.",
		labels,
	)
	c.windows = buildPrometheusDesc(c.subsystem, "windows",
		"Number of windows in the session.",
		labels,
	)
	c.created = buildPrometheusDesc(c.subsystem, "created_timestamp_seconds",
		"Creation time of the session since unix epoch in seconds.",
		labels,
	)
	c.lastActivity = buildPrometheusDesc(c.subsystem, "last_activity_timestamp_seconds",
		"Last activity in the session since unix epoch in seconds.",
		labels,
	)
	c.lastAttached = buildPrometheusDesc(c.subsystem, "last_attached_timestamp_seconds",
		"Last time a client attached to the session since unix epoch in seconds. Absent when never attached.",
		labels,
	)
}

func (c *sessionCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.sessions
	ch <- c.attached
	ch <- c.windows
	ch <- c.created
	ch <- c.lastActivity
	ch <- c.lastAttached
}

func (c *sessionCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) *tmux.CommandError {
	sessions, err := client.ListSessions()
	if err != nil {
		return err
	}

	ch <- prometheus.MustNewConstMetric(c.sessions, prometheus.GaugeValue, float64(len(sessions)))

	// tmux keeps names unique. Guard anyway: a duplicate series fails the
	// whole scrape, not just this collector.
	seen := make(map[string]struct{}, len(sessions))
	for _, s := range sessions {
		if _, dup := seen[s.Name]; dup {
			c.log.Warn("duplicate tmux session name; skipping", "session", s.Name, "session_id", s.ID)
			continue
		}
		seen[s.Name] = struct{}{}

		ch <- prometheus.MustNewConstMetric(c.attached, prometheus.GaugeValue, float64(s.Attached), s.Name)
		ch <- prometheus.MustNewConstMetric(c.windows, prometheus.GaugeValue, float64(s.Windows), s.Name)
		sendTimestamp(ch, c.created, s.Created, s.Name)
		sendTimestamp(ch, c.lastActivity, s.LastActivity, s.Name)
		sendTimestamp(ch, c.lastAttached, s.LastAttached, s.Name)
	}
	return nil
}

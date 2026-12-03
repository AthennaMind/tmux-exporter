package collector

import (
	"log/slog"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// sessionCollector will export per session metrics.
//
// TODO: implement. Planned metrics are listed in docs/metrics.md.
// Source is one call to:
//
//	tmux list-sessions -F '#{session_id}\t#{session_name}\t#{session_attached}\t#{session_created}\t#{session_activity}\t#{session_windows}'
//
// Every new descriptor must be sent from Describe, otherwise the
// registry rejects the metric at scrape time.
type sessionCollector struct {
	log       *slog.Logger
	subsystem string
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
}

func (c *sessionCollector) Describe(ch chan<- *prometheus.Desc) {}

func (c *sessionCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) *tmux.CommandError {
	return nil
}

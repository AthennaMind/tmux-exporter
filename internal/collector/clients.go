package collector

import (
	"log/slog"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// clientCollector exports per client metrics from one list-clients call.
//
// The client label is the client name: the tty path for terminals and
// "client-<pid>" for control mode clients. tmux client_flags is left out
// on purpose. It flips "focused" every time you switch terminal windows.
type clientCollector struct {
	log       *slog.Logger
	subsystem string

	clients      *prometheus.Desc
	info         *prometheus.Desc
	created      *prometheus.Desc
	lastActivity *prometheus.Desc
}

func init() {
	collectorInstances = append(collectorInstances, &clientCollector{
		subsystem: ClientsSubsystem,
	})
}

func (c *clientCollector) Name() string {
	return c.subsystem
}

func (c *clientCollector) Register(namespace string, log *slog.Logger) {
	c.log = log
	c.log.Debug("Registering collector", "collector", c.Name())

	labels := []string{"client"}

	c.clients = buildPrometheusDesc("", "clients",
		"Number of clients attached to the tmux server, control mode clients included.",
		nil,
	)
	c.info = buildPrometheusDesc(c.subsystem, "info",
		"Client session, terminal, user and mode. Value is always 1.",
		append(labels, "session", "termname", "user", "control_mode", "read_only"),
	)
	c.created = buildPrometheusDesc(c.subsystem, "created_timestamp_seconds",
		"Time the client attached since unix epoch in seconds.",
		labels,
	)
	c.lastActivity = buildPrometheusDesc(c.subsystem, "last_activity_timestamp_seconds",
		"Last input from the client since unix epoch in seconds.",
		labels,
	)
}

func (c *clientCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.clients
	ch <- c.info
	ch <- c.created
	ch <- c.lastActivity
}

func (c *clientCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) *tmux.CommandError {
	clients, err := client.ListClients()
	if err != nil {
		return err
	}

	ch <- prometheus.MustNewConstMetric(c.clients, prometheus.GaugeValue, float64(len(clients)))

	seen := make(map[string]struct{}, len(clients))
	for _, ci := range clients {
		if _, dup := seen[ci.Name]; dup {
			c.log.Warn("duplicate tmux client name; skipping", "client", ci.Name, "pid", ci.PID)
			continue
		}
		seen[ci.Name] = struct{}{}

		ch <- prometheus.MustNewConstMetric(c.info, prometheus.GaugeValue, 1,
			ci.Name, ci.Session, ci.TermName, ci.User, boolLabel(ci.ControlMode), boolLabel(ci.ReadOnly),
		)
		sendTimestamp(ch, c.created, ci.Created, ci.Name)
		sendTimestamp(ch, c.lastActivity, ci.LastActivity, ci.Name)
	}
	return nil
}

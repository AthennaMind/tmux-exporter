package collector

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// namespace is the prefix for all metrics.
const namespace = "tmux"

const (
	SessionsSubsystem = "session"
	WindowsSubsystem  = "window"
	PanesSubsystem    = "pane"
	ClientsSubsystem  = "client"
	ProcessSubsystem  = "process"
)

// CollectorInstance is the interface a subsystem specific collector must implement.
type CollectorInstance interface {
	Register(namespace string, log *slog.Logger)
	Name() string
	Describe(ch chan<- *prometheus.Desc)
	// Update sends the collector metrics. A *tmux.CommandError counts in
	// tmux_exporter_command_errors_total. Any error marks the collector
	// failed in tmux_exporter_collector_success.
	Update(client *tmux.Client, ch chan<- prometheus.Metric) error
}

// collectorInstances is the list of collectors that register themselves
// from the init() function in each collector file.
var collectorInstances []CollectorInstance

type Collector struct {
	client *tmux.Client
	mutex  sync.Mutex
	log    *slog.Logger

	up              *prometheus.Desc
	serverInfo      *prometheus.Desc
	serverStartTime *prometheus.Desc
	scrapes         prometheus.Counter
	commandErrors   *prometheus.CounterVec
	success         *prometheus.Desc
	duration        *prometheus.Desc
	collectors      []CollectorInstance
}

type Option func(*Collector) error

// withoutCollectorInstance removes a collector by name from the list of
// collectors that registered from their init functions.
func withoutCollectorInstance(name string) Option {
	return func(o *Collector) error {
		for i, collector := range o.collectors {
			if collector.Name() == name {
				o.collectors = slices.Delete(o.collectors, i, i+1)
				return nil
			}
		}
		return fmt.Errorf("collector %s not found", name)
	}
}

// WithoutSessionsCollector Option
// removes the session collector from the list of collectors
func WithoutSessionsCollector() Option {
	return withoutCollectorInstance(SessionsSubsystem)
}

// WithoutWindowsCollector Option
// removes the window collector from the list of collectors
func WithoutWindowsCollector() Option {
	return withoutCollectorInstance(WindowsSubsystem)
}

// WithoutPanesCollector Option
// removes the pane collector from the list of collectors
func WithoutPanesCollector() Option {
	return withoutCollectorInstance(PanesSubsystem)
}

// WithoutClientsCollector Option
// removes the client collector from the list of collectors
func WithoutClientsCollector() Option {
	return withoutCollectorInstance(ClientsSubsystem)
}

// WithoutProcessCollector Option
// removes the process collector from the list of collectors
func WithoutProcessCollector() Option {
	return withoutCollectorInstance(ProcessSubsystem)
}

// New creates a new Collector instance.
func New(client *tmux.Client, log *slog.Logger, options ...Option) (*Collector, error) {
	c := Collector{
		client: client,
		log:    log,
		// Copy, so options never modify the package level slice.
		collectors: slices.Clone(collectorInstances),
	}

	for _, option := range options {
		if err := option(&c); err != nil {
			return nil, errors.Join(err, fmt.Errorf("failed to apply collector option"))
		}
	}

	for _, collector := range c.collectors {
		collector.Register(namespace, c.log)
	}

	c.up = buildPrometheusDesc("", "up",
		"Was the tmux server reachable on the last scrape. (1 = yes, 0 = no)",
		nil,
	)

	c.serverInfo = buildPrometheusDesc("server", "info",
		"Information about the tmux server. Value is always 1.",
		[]string{"version", "socket_path"},
	)

	c.serverStartTime = buildPrometheusDesc("server", "start_time_seconds",
		"Start time of the tmux server since unix epoch in seconds.",
		nil,
	)

	c.scrapes = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "exporter_scrapes_total",
		Help:      "Total number of times tmux was scraped for metrics.",
	})

	c.commandErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "exporter_command_errors_total",
		Help:      "Total number of failed tmux commands by sub command.",
	}, []string{"command"})

	c.success = buildPrometheusDesc("exporter", "collector_success",
		"Did the collector succeed on the last scrape. (1 = yes, 0 = no). Absent when tmux was down.",
		[]string{"collector"},
	)

	c.duration = buildPrometheusDesc("exporter", "collector_duration_seconds",
		"Duration of the collector on the last scrape in seconds.",
		[]string{"collector"},
	)

	return &c, nil
}

// Describe implements the prometheus.Collector interface.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.up
	ch <- c.serverInfo
	ch <- c.serverStartTime
	c.scrapes.Describe(ch)
	c.commandErrors.Describe(ch)
	ch <- c.success
	ch <- c.duration

	for _, collector := range c.collectors {
		collector.Describe(ch)
	}
}

// collectServerMetrics reports whether the tmux server answered.
func (c *Collector) collectServerMetrics(ch chan<- prometheus.Metric) bool {
	info, err := c.client.ServerInfo()
	if err != nil {
		ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 0)

		if errors.Is(err, tmux.ErrNoServer) {
			c.log.Debug("no tmux server running; skipping collectors", "err", err)
			return false
		}

		c.log.Error("failed to query tmux server; skipping collectors", "err", err)
		c.commandErrors.WithLabelValues(err.Command).Inc()
		return false
	}

	ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 1)
	ch <- prometheus.MustNewConstMetric(c.serverInfo, prometheus.GaugeValue, 1, info.Version, info.SocketPath)
	ch <- prometheus.MustNewConstMetric(c.serverStartTime, prometheus.GaugeValue, float64(info.StartTime.Unix()))
	return true
}

// runCollector runs one collector and reports its success and duration.
func (c *Collector) runCollector(collector CollectorInstance, ch chan<- prometheus.Metric) {
	start := time.Now()
	err := collector.Update(c.client, ch)
	elapsed := time.Since(start).Seconds()

	success := 1.0
	if err != nil {
		success = 0
		c.log.Error(
			"failed to update",
			"component", "collector",
			"collector_name", collector.Name(),
			"err", err,
		)

		var cerr *tmux.CommandError
		if errors.As(err, &cerr) {
			c.commandErrors.WithLabelValues(cerr.Command).Inc()
		}
	}

	ch <- prometheus.MustNewConstMetric(c.success, prometheus.GaugeValue, success, collector.Name())
	ch <- prometheus.MustNewConstMetric(c.duration, prometheus.GaugeValue, elapsed, collector.Name())
}

// Collect implements the prometheus.Collector interface.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.collectServerMetrics(ch) {
		var wg sync.WaitGroup
		for _, collector := range c.collectors {
			wg.Go(func() {
				c.runCollector(collector, ch)
			})
		}
		wg.Wait()
	}

	c.scrapes.Inc()
	c.scrapes.Collect(ch)
	c.commandErrors.Collect(ch)
}

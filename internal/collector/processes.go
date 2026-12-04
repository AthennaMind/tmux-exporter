package collector

import (
	"fmt"
	"log/slog"
	"strconv"
	"sync"

	"github.com/AthennaMind/tmux-exporter/internal/proctree"
	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
)

// processCollector sums CPU, memory and process count over the process
// tree of every live pane. It is opt in: it reads every process on the
// host each scrape. Linux only for now.
//
// Labels match the pane collector: session, window and pane.
type processCollector struct {
	log       *slog.Logger
	subsystem string

	// scan is replaced in tests.
	scan func() (*proctree.Snapshot, error)
	// notVisible warns once when no pane process is visible.
	notVisible sync.Once

	processes *prometheus.Desc
	cpu       *prometheus.Desc
	memory    *prometheus.Desc
}

func init() {
	collectorInstances = append(collectorInstances, &processCollector{
		subsystem: ProcessSubsystem,
		scan:      proctree.Scan,
	})
}

func (c *processCollector) Name() string {
	return c.subsystem
}

func (c *processCollector) Register(namespace string, log *slog.Logger) {
	c.log = log
	c.log.Debug("Registering collector", "collector", c.Name())

	labels := []string{"session", "window", "pane"}

	c.processes = buildPrometheusDesc(PanesSubsystem, "processes",
		"Number of processes in the pane process tree.",
		labels,
	)
	c.cpu = buildPrometheusDesc(PanesSubsystem, "cpu_seconds_total",
		"CPU time of the pane process tree in seconds, reaped children included. Can drop when a child is orphaned.",
		labels,
	)
	c.memory = buildPrometheusDesc(PanesSubsystem, "resident_memory_bytes",
		"Resident memory of the pane process tree in bytes. Shared pages count once per process.",
		labels,
	)
}

func (c *processCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.processes
	ch <- c.cpu
	ch <- c.memory
}

func (c *processCollector) Update(client *tmux.Client, ch chan<- prometheus.Metric) error {
	panes, cerr := client.ListPanes()
	if cerr != nil {
		return cerr
	}

	live := 0
	for _, p := range panes {
		if !p.Dead && p.PID > 0 {
			live++
		}
	}
	if live == 0 {
		return nil
	}

	snap, err := c.scan()
	if err != nil {
		return fmt.Errorf("scan processes: %w", err)
	}

	type key struct {
		session string
		id      string
	}
	seen := make(map[key]struct{}, len(panes))
	missing := 0

	for _, p := range panes {
		// A dead pane has no process left. Its pid may already belong to
		// something else. tmux 3.8 and later report no pid at all.
		if p.Dead || p.PID <= 0 {
			continue
		}
		k := key{p.Session, p.ID}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}

		st, ok := snap.Tree(p.PID)
		if !ok {
			missing++
			continue
		}

		lv := []string{p.Session, strconv.Itoa(p.WindowIndex), p.ID}
		ch <- prometheus.MustNewConstMetric(c.processes, prometheus.GaugeValue, float64(st.Processes), lv...)
		ch <- prometheus.MustNewConstMetric(c.cpu, prometheus.CounterValue, st.CPUSeconds, lv...)
		ch <- prometheus.MustNewConstMetric(c.memory, prometheus.GaugeValue, float64(st.ResidentBytes), lv...)
	}

	if missing > 0 && missing == len(seen) {
		c.notVisible.Do(func() {
			c.log.Warn("no pane process is visible; in a container, run with --pid=host",
				"panes", missing, "visible_processes", snap.Len())
		})
	}
	return nil
}

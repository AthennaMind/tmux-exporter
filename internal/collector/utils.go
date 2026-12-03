package collector

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// buildPrometheusDesc builds a metric descriptor under the tmux namespace.
// An empty subsystem yields tmux_<name>.
func buildPrometheusDesc(subsystem, name, help string, labels []string) *prometheus.Desc {
	return prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem, name),
		help,
		labels,
		nil,
	)
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// boolLabel renders a flag as a label value: "1" or "0", like tmux.
func boolLabel(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// sendTimestamp sends t as unix seconds. A zero t means tmux reported no
// value, so nothing is sent. A 0 sample would read as 1970 in alerts.
func sendTimestamp(ch chan<- prometheus.Metric, desc *prometheus.Desc, t time.Time, labelValues ...string) {
	if t.IsZero() {
		return
	}
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, float64(t.Unix()), labelValues...)
}

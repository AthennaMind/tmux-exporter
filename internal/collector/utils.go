package collector

import "github.com/prometheus/client_golang/prometheus"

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

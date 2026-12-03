package options

import (
	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/exporter-toolkit/web/kingpinflag"
)

// DefaultListenAddress is the next free port in the Prometheus default
// port allocations list. Register it there before the first public release.
const DefaultListenAddress = ":10064"

var (
	MetricsPath = kingpin.Flag(
		"web.telemetry-path",
		"Path under which to expose metrics.",
	).Default("/metrics").String()
	DisableExporterMetrics = kingpin.Flag(
		"web.disable-exporter-metrics",
		"Exclude metrics about the exporter itself (promhttp_*, process_*, go_*).",
	).Envar("TMUX_EXPORTER_DISABLE_EXPORTER_METRICS").Bool()
	MaxProcs = kingpin.Flag(
		"runtime.gomaxprocs",
		"The target number of CPUs that the Go runtime will run on (GOMAXPROCS)",
	).Envar("GOMAXPROCS").Default("1").Int()
	WebConfig = kingpinflag.AddFlags(kingpin.CommandLine, DefaultListenAddress)
)

package main

import (
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/AthennaMind/tmux-exporter/internal/collector"
	"github.com/AthennaMind/tmux-exporter/internal/options"
	"github.com/AthennaMind/tmux-exporter/internal/proctree"
	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/prometheus/client_golang/prometheus"
	promcollectors "github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/exporter-toolkit/web"
)

// version is set at build time with -X main.version.
var version = ""

// buildVersion returns version. Without it, for example after go install,
// it falls back to the module version.
func buildVersion() string {
	if version != "" {
		return version
	}
	// goreleaser and the image report "0.1.0", Go reports "v0.1.0".
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "unknown"
}

func main() {
	version = buildVersion()
	options.Init(version)
	logger := promslog.New(options.PromLogConfig)

	runtime.GOMAXPROCS(*options.MaxProcs)

	logger.Info("starting tmux-exporter", "version", version)
	logger.Info("settings Go MAXPROCS", "procs", runtime.GOMAXPROCS(0))

	tmuxClient, err := tmux.NewClient(options.Tmux(), logger)
	if err != nil {
		logger.Error("tmux client build failed", "err", err)
		os.Exit(1)
	}

	tmuxConfig := tmuxClient.Config()
	logger.Info("using tmux", "binary", tmuxConfig.Binary, "socket_path", tmuxConfig.SocketPath, "timeout", tmuxConfig.Timeout)

	registry := prometheus.NewRegistry()

	if !*options.DisableExporterMetrics {
		registry.MustRegister(
			promcollectors.NewProcessCollector(promcollectors.ProcessCollectorOpts{}),
		)
		registry.MustRegister(promcollectors.NewGoCollector())
	}

	collectorsSwitches := options.CollectorsSwitches()
	collectorOptionFuncs := []collector.Option{}

	if !collectorsSwitches.Sessions {
		collectorOptionFuncs = append(collectorOptionFuncs, collector.WithoutSessionsCollector())
		logger.Info("sessions collector disabled")
	}
	if !collectorsSwitches.Windows {
		collectorOptionFuncs = append(collectorOptionFuncs, collector.WithoutWindowsCollector())
		logger.Info("windows collector disabled")
	}
	if !collectorsSwitches.Panes {
		collectorOptionFuncs = append(collectorOptionFuncs, collector.WithoutPanesCollector())
		logger.Info("panes collector disabled")
	}
	if !collectorsSwitches.Clients {
		collectorOptionFuncs = append(collectorOptionFuncs, collector.WithoutClientsCollector())
		logger.Info("clients collector disabled")
	}
	switch {
	case !collectorsSwitches.Processes:
		collectorOptionFuncs = append(collectorOptionFuncs, collector.WithoutProcessCollector())
		logger.Debug("process collector disabled; enable with --exporter.enable-processes")
	case !proctree.Supported:
		collectorOptionFuncs = append(collectorOptionFuncs, collector.WithoutProcessCollector())
		logger.Warn("process collector is linux only; disabled", "os", runtime.GOOS)
	default:
		logger.Info("process collector enabled")
	}

	collectorInstance, err := collector.New(tmuxClient, logger, collectorOptionFuncs...)
	if err != nil {
		logger.Error("failed to construct the collector", "err", err)
		os.Exit(1)
	}

	registry.MustRegister(collectorInstance)
	handler := promhttp.HandlerFor(registry, promhttp.HandlerOpts{
		// Scrapes serialize on the collector mutex. Cap the queue so a
		// hung tmux server can not pile up goroutines. Extra scrapes get 503.
		MaxRequestsInFlight: 3,
	})
	http.Handle(*options.MetricsPath, handler)

	if *options.MetricsPath != "/" && *options.MetricsPath != "" {
		landingConfig := web.LandingConfig{
			Name:        "tmux Exporter",
			Description: "Prometheus exporter for tmux sessions, windows and panes",
			Version:     version,
			Links: []web.LandingLinks{
				{
					Address: *options.MetricsPath,
					Text:    "Metrics",
				},
			},
		}
		landingPage, err := web.NewLandingPage(landingConfig)
		if err != nil {
			logger.Error("failed to construct landing page", "err", err)
			os.Exit(1)
		}
		http.Handle("/", landingPage)
	}

	term := make(chan os.Signal, 1)
	srvClose := make(chan struct{})
	signal.Notify(term, os.Interrupt, syscall.SIGTERM)

	srv := &http.Server{}
	go func() {
		if err := web.ListenAndServe(srv, options.WebConfig, logger); err != nil {
			logger.Error("Error received from the HTTP server", "err", err)
			close(srvClose)
		}
	}()

	for {
		select {
		case <-term:
			logger.Info("Received SIGTERM, exiting gracefully...")
			os.Exit(0)
		case <-srvClose:
			os.Exit(1)
		}
	}
}

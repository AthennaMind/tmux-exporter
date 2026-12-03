package options

import "github.com/alecthomas/kingpin/v2"

var (
	sessionsCollectorDisabled = kingpin.Flag(
		"exporter.disable-sessions",
		"Disable the scraping of tmux sessions",
	).Envar("TMUX_EXPORTER_DISABLE_SESSIONS").Default("false").Bool()
	windowsCollectorDisabled = kingpin.Flag(
		"exporter.disable-windows",
		"Disable the scraping of tmux windows",
	).Envar("TMUX_EXPORTER_DISABLE_WINDOWS").Default("false").Bool()
	panesCollectorDisabled = kingpin.Flag(
		"exporter.disable-panes",
		"Disable the scraping of tmux panes",
	).Envar("TMUX_EXPORTER_DISABLE_PANES").Default("false").Bool()
)

// CollectorsDisableSwitch hold the enabled/disabled state of the collectors
type CollectorsDisableSwitch struct {
	Sessions bool
	Windows  bool
	Panes    bool
}

// CollectorsSwitches returns configured instances of CollectorsDisableSwitch
func CollectorsSwitches() CollectorsDisableSwitch {
	return CollectorsDisableSwitch{
		Sessions: !*sessionsCollectorDisabled,
		Windows:  !*windowsCollectorDisabled,
		Panes:    !*panesCollectorDisabled,
	}
}

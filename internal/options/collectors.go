package options

import "github.com/alecthomas/kingpin/v2"

var (
	sessionsCollectorDisabled = kingpin.Flag(
		"exporter.disable-sessions",
		"Disable the scraping of tmux sessions",
	).Envar("TMUX_EXPORTER_DISABLE_SESSIONS").Default("false").Bool()
)

// CollectorsDisableSwitch hold the enabled/disabled state of the collectors
type CollectorsDisableSwitch struct {
	Sessions bool
}

// CollectorsSwitches returns configured instances of CollectorsDisableSwitch
func CollectorsSwitches() CollectorsDisableSwitch {
	return CollectorsDisableSwitch{
		Sessions: !*sessionsCollectorDisabled,
	}
}

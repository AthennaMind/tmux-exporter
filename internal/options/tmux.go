package options

import (
	"github.com/AthennaMind/tmux-exporter/tmux"
	"github.com/alecthomas/kingpin/v2"
)

var (
	tmuxBinary = kingpin.Flag(
		"tmux.binary",
		"Name or path of the tmux binary.",
	).Envar("TMUX_EXPORTER_BINARY").Default("tmux").String()
	tmuxSocketPath = kingpin.Flag(
		"tmux.socket-path",
		"Path of the tmux server socket, passed to tmux as -S. Empty uses the tmux default socket of the current user.",
	).Envar("TMUX_EXPORTER_SOCKET_PATH").Default("").String()
	tmuxTimeout = kingpin.Flag(
		"tmux.timeout",
		"Timeout for every tmux command.",
	).Envar("TMUX_EXPORTER_TIMEOUT").Default(tmux.DefaultTimeout.String()).Duration()
)

// Tmux returns the tmux client configuration from flags and environment.
func Tmux() tmux.Config {
	return tmux.Config{
		Binary:     *tmuxBinary,
		SocketPath: *tmuxSocketPath,
		Timeout:    *tmuxTimeout,
	}
}

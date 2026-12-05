package tmux

import (
	"fmt"
	"time"
)

// Pane is one pane as seen from one session. A pane in a window linked
// into several sessions appears once per session, with the same ID.
type Pane struct {
	// ID is the stable tmux pane id, for example "%3".
	ID string
	// Session is the name of the session the pane is listed in.
	Session string
	// WindowID is the stable id of the window, for example "@1".
	WindowID string
	// WindowIndex is the window number in Session.
	WindowIndex int
	// PID is the pid of the first process in the pane. Zero when tmux
	// reports none: tmux 3.8 and later clear it when the pane dies.
	PID int
	// Command is the current foreground command, for example "claude".
	Command string
	// HistoryLines is the number of lines in the scrollback.
	HistoryLines int
	// HistoryLimit is the most lines the scrollback keeps, from the
	// history-limit option. tmux 3.6 and older apply a change only to
	// panes created after it.
	HistoryLimit int
	// HistoryBytes is the memory tmux uses for the scrollback and the
	// visible screen of the pane, as tmux counts it.
	HistoryBytes int
	// Piped is true when pipe-pane sends the pane output to a command.
	Piped bool

	// ProgressState is the progress bar state the application set with
	// the OSC 9;4 escape sequence, usually one of the Progress constants.
	// Empty on tmux without progress bar support.
	ProgressState string
	// Progress is the progress bar percentage, 0 to 100. tmux keeps the
	// last value when the state changes, so it only means something in
	// the normal, error and paused states.
	Progress OptionalInt

	// Dead is true when the pane process exited and remain-on-exit kept
	// the pane open.
	Dead bool
	// ExitStatus is set when a dead pane exited normally.
	ExitStatus OptionalInt
	// ExitSignal is set when a dead pane was killed by a signal.
	ExitSignal OptionalInt
	// DeadSince is when the pane died. Zero for live panes.
	DeadSince time.Time
}

// Progress bar states as tmux reports them in pane_pb_state.
const (
	ProgressHidden        = "hidden"
	ProgressNormal        = "normal"
	ProgressError         = "error"
	ProgressIndeterminate = "indeterminate"
	ProgressPaused        = "paused"
)

// session_name and pane_current_command are free text, so they go last.
// pane_pb_state is a fixed word set by tmux, not by the application.
var panesFormat = formatOf(
	"pane_id",
	"window_id",
	"window_index",
	"pane_pid",
	"history_size",
	"history_limit",
	"history_bytes",
	"pane_dead",
	"pane_dead_status",
	"pane_dead_signal",
	"pane_dead_time",
	"pane_pipe",
	"pane_pb_state",
	"pane_pb_progress",
	"session_name",
	"pane_current_command",
)

const paneFields = 16

// ListPanes returns every pane of every session.
func (c *Client) ListPanes() ([]Pane, *CommandError) {
	out, cerr := c.Run("list-panes", "-a", "-F", panesFormat)
	if cerr != nil {
		return nil, cerr
	}

	panes, err := parsePanes(out)
	if err != nil {
		return nil, &CommandError{Command: "list-panes", Err: err}
	}
	return panes, nil
}

func parsePanes(out []byte) ([]Pane, error) {
	ls := lines(out)
	panes := make([]Pane, 0, len(ls))
	for _, line := range ls {
		p, err := parsePane(line)
		if err != nil {
			return nil, err
		}
		panes = append(panes, p)
	}
	return panes, nil
}

func parsePane(line string) (Pane, error) {
	f, err := splitFields(line, paneFields)
	if err != nil {
		return Pane{}, err
	}

	p := Pane{ID: f[0], WindowID: f[1], Session: f[14], Command: f[15], ProgressState: f[12]}
	if p.WindowIndex, err = parseInt("window_index", f[2]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if f[3] != "" {
		if p.PID, err = parseInt("pane_pid", f[3]); err != nil {
			return Pane{}, paneErr(p, err)
		}
	}
	if p.HistoryLines, err = parseInt("history_size", f[4]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.HistoryLimit, err = parseInt("history_limit", f[5]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.HistoryBytes, err = parseInt("history_bytes", f[6]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.Dead, err = parseFlag("pane_dead", f[7]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.ExitStatus, err = parseOptionalInt("pane_dead_status", f[8]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.ExitSignal, err = parseOptionalInt("pane_dead_signal", f[9]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.DeadSince, err = parseUnix("pane_dead_time", f[10]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.Piped, err = parseFlag("pane_pipe", f[11]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.Progress, err = parseOptionalInt("pane_pb_progress", f[13]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	return p, nil
}

func paneErr(p Pane, err error) error {
	return fmt.Errorf("pane %s in session %q: %w", p.ID, p.Session, err)
}

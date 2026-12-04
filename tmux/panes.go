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

// session_name and pane_current_command are free text, so they go last.
var panesFormat = formatOf(
	"pane_id",
	"window_id",
	"window_index",
	"pane_pid",
	"history_size",
	"pane_dead",
	"pane_dead_status",
	"pane_dead_signal",
	"pane_dead_time",
	"session_name",
	"pane_current_command",
)

const paneFields = 11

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

	p := Pane{ID: f[0], WindowID: f[1], Session: f[9], Command: f[10]}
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
	if p.Dead, err = parseFlag("pane_dead", f[5]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.ExitStatus, err = parseOptionalInt("pane_dead_status", f[6]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.ExitSignal, err = parseOptionalInt("pane_dead_signal", f[7]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	if p.DeadSince, err = parseUnix("pane_dead_time", f[8]); err != nil {
		return Pane{}, paneErr(p, err)
	}
	return p, nil
}

func paneErr(p Pane, err error) error {
	return fmt.Errorf("pane %s in session %q: %w", p.ID, p.Session, err)
}

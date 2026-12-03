package tmux

import (
	"fmt"
	"time"
)

// Window is one window as seen from one session. A window linked into
// several sessions appears once per session, with the same ID.
type Window struct {
	// ID is the stable tmux window id, for example "@3".
	ID string
	// Index is the window number in Session.
	Index int
	// Session is the name of the session the window is listed in.
	Session string
	// Name changes when automatic-rename is on.
	Name string
	// Panes is the number of panes in the window.
	Panes int
	// LastActivity is the last time anything happened in the window.
	LastActivity time.Time
	// Bell, Silence and Activity are the window alert flags. tmux clears
	// them when a client views the window.
	Bell     bool
	Silence  bool
	Activity bool
}

// session_name and window_name are free text, so they go last. tmux 3.7c
// rejects tabs in both. On older versions a tab in a session name would
// shift the window name, never the numeric fields.
var windowsFormat = formatOf(
	"window_id",
	"window_index",
	"window_panes",
	"window_activity",
	"window_bell_flag",
	"window_silence_flag",
	"window_activity_flag",
	"session_name",
	"window_name",
)

const windowFields = 9

// ListWindows returns every window of every session.
func (c *Client) ListWindows() ([]Window, *CommandError) {
	out, cerr := c.Run("list-windows", "-a", "-F", windowsFormat)
	if cerr != nil {
		return nil, cerr
	}

	windows, err := parseWindows(out)
	if err != nil {
		return nil, &CommandError{Command: "list-windows", Err: err}
	}
	return windows, nil
}

func parseWindows(out []byte) ([]Window, error) {
	ls := lines(out)
	windows := make([]Window, 0, len(ls))
	for _, line := range ls {
		w, err := parseWindow(line)
		if err != nil {
			return nil, err
		}
		windows = append(windows, w)
	}
	return windows, nil
}

func parseWindow(line string) (Window, error) {
	f, err := splitFields(line, windowFields)
	if err != nil {
		return Window{}, err
	}

	w := Window{ID: f[0], Session: f[7], Name: f[8]}
	if w.Index, err = parseInt("window_index", f[1]); err != nil {
		return Window{}, windowErr(w, err)
	}
	if w.Panes, err = parseInt("window_panes", f[2]); err != nil {
		return Window{}, windowErr(w, err)
	}
	if w.LastActivity, err = parseUnix("window_activity", f[3]); err != nil {
		return Window{}, windowErr(w, err)
	}
	if w.Bell, err = parseFlag("window_bell_flag", f[4]); err != nil {
		return Window{}, windowErr(w, err)
	}
	if w.Silence, err = parseFlag("window_silence_flag", f[5]); err != nil {
		return Window{}, windowErr(w, err)
	}
	if w.Activity, err = parseFlag("window_activity_flag", f[6]); err != nil {
		return Window{}, windowErr(w, err)
	}
	return w, nil
}

func windowErr(w Window, err error) error {
	return fmt.Errorf("window %s in session %q: %w", w.ID, w.Session, err)
}

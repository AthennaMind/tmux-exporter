package tmux

import (
	"fmt"
	"time"
)

// Session is one tmux session.
type Session struct {
	// ID is the stable tmux session id, for example "$3". It survives renames.
	ID string
	// Name is unique per server.
	Name string
	// Attached is the number of clients attached to the session.
	Attached int
	// Windows is the number of windows in the session.
	Windows int
	// Created is when the session was created.
	Created time.Time
	// LastActivity is the last time anything happened in the session.
	LastActivity time.Time
	// LastAttached is the last time a client attached. Zero when never attached.
	LastAttached time.Time
}

// session_name is free text, so it goes last.
var sessionsFormat = formatOf(
	"session_id",
	"session_attached",
	"session_windows",
	"session_created",
	"session_activity",
	"session_last_attached",
	"session_name",
)

const sessionFields = 7

// ListSessions returns every session of the server. A running server
// without sessions returns an empty list and no error.
func (c *Client) ListSessions() ([]Session, *CommandError) {
	out, cerr := c.Run("list-sessions", "-F", sessionsFormat)
	if cerr != nil {
		return nil, cerr
	}

	sessions, err := parseSessions(out)
	if err != nil {
		return nil, &CommandError{Command: "list-sessions", Err: err}
	}
	return sessions, nil
}

func parseSessions(out []byte) ([]Session, error) {
	ls := lines(out)
	sessions := make([]Session, 0, len(ls))
	for _, line := range ls {
		s, err := parseSession(line)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}

func parseSession(line string) (Session, error) {
	f, err := splitFields(line, sessionFields)
	if err != nil {
		return Session{}, err
	}

	s := Session{ID: f[0], Name: f[6]}
	if s.Attached, err = parseInt("session_attached", f[1]); err != nil {
		return Session{}, sessionErr(s, err)
	}
	if s.Windows, err = parseInt("session_windows", f[2]); err != nil {
		return Session{}, sessionErr(s, err)
	}
	if s.Created, err = parseUnix("session_created", f[3]); err != nil {
		return Session{}, sessionErr(s, err)
	}
	if s.LastActivity, err = parseUnix("session_activity", f[4]); err != nil {
		return Session{}, sessionErr(s, err)
	}
	if s.LastAttached, err = parseUnix("session_last_attached", f[5]); err != nil {
		return Session{}, sessionErr(s, err)
	}
	return s, nil
}

func sessionErr(s Session, err error) error {
	return fmt.Errorf("session %s (%q): %w", s.ID, s.Name, err)
}

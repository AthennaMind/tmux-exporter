package tmux

import (
	"fmt"
	"time"
)

// ClientInfo is one client attached to the tmux server: a terminal or a
// control mode client.
type ClientInfo struct {
	// Name is the tty path for terminals, for example "/dev/pts/0", and
	// "client-<pid>" for control mode clients.
	Name string
	// PID is the pid of the tmux client process.
	PID int
	// Session is the name of the session the client shows.
	Session string
	// TermName is the TERM of the client, for example "xterm-256color".
	TermName string
	// User is the user running the client. Empty on tmux without
	// client_user.
	User string
	// Created is when the client attached.
	Created time.Time
	// LastActivity is the last time the client sent input.
	LastActivity time.Time
	// ControlMode is true for control mode clients (tmux -C).
	ControlMode bool
	// ReadOnly is true for clients attached with -r or -f read-only.
	ReadOnly bool
}

// Free text fields go last. client_session last of all.
var clientsFormat = formatOf(
	"client_pid",
	"client_created",
	"client_activity",
	"client_control_mode",
	"client_readonly",
	"client_name",
	"client_termname",
	"client_user",
	"client_session",
)

const clientFields = 9

// ListClients returns every client attached to the server. No clients
// returns an empty list and no error.
func (c *Client) ListClients() ([]ClientInfo, *CommandError) {
	out, cerr := c.Run("list-clients", "-F", clientsFormat)
	if cerr != nil {
		return nil, cerr
	}

	clients, err := parseClients(out)
	if err != nil {
		return nil, &CommandError{Command: "list-clients", Err: err}
	}
	return clients, nil
}

func parseClients(out []byte) ([]ClientInfo, error) {
	ls := lines(out)
	clients := make([]ClientInfo, 0, len(ls))
	for _, line := range ls {
		ci, err := parseClient(line)
		if err != nil {
			return nil, err
		}
		clients = append(clients, ci)
	}
	return clients, nil
}

func parseClient(line string) (ClientInfo, error) {
	f, err := splitFields(line, clientFields)
	if err != nil {
		return ClientInfo{}, err
	}

	ci := ClientInfo{Name: f[5], TermName: f[6], User: f[7], Session: f[8]}
	if ci.PID, err = parseInt("client_pid", f[0]); err != nil {
		return ClientInfo{}, clientErr(ci, err)
	}
	if ci.Created, err = parseUnix("client_created", f[1]); err != nil {
		return ClientInfo{}, clientErr(ci, err)
	}
	if ci.LastActivity, err = parseUnix("client_activity", f[2]); err != nil {
		return ClientInfo{}, clientErr(ci, err)
	}
	if ci.ControlMode, err = parseFlag("client_control_mode", f[3]); err != nil {
		return ClientInfo{}, clientErr(ci, err)
	}
	if ci.ReadOnly, err = parseFlag("client_readonly", f[4]); err != nil {
		return ClientInfo{}, clientErr(ci, err)
	}
	return ci, nil
}

func clientErr(ci ClientInfo, err error) error {
	return fmt.Errorf("client %q: %w", ci.Name, err)
}

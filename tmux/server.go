package tmux

import (
	"errors"
	"time"
)

// ServerInfo is the identity of the running tmux server.
type ServerInfo struct {
	Version    string
	PID        int
	SocketPath string
	StartTime  time.Time
}

var serverInfoFormat = formatOf("version", "pid", "start_time", "socket_path")

// ServerInfo asks the server for its version, pid, socket and start time.
// The returned error wraps ErrNoServer when no server is running.
func (c *Client) ServerInfo() (*ServerInfo, *CommandError) {
	out, cerr := c.Run("display-message", "-p", serverInfoFormat)
	if cerr != nil {
		return nil, cerr
	}

	info, err := parseServerInfo(out)
	if err != nil {
		return nil, &CommandError{Command: "display-message", Err: err}
	}
	return info, nil
}

func parseServerInfo(out []byte) (*ServerInfo, error) {
	ls := lines(out)
	if len(ls) != 1 {
		return nil, errors.New("unexpected server info: want exactly one line")
	}

	fields, err := splitFields(ls[0], 4)
	if err != nil {
		return nil, err
	}

	pid, err := parseInt("server pid", fields[1])
	if err != nil {
		return nil, err
	}

	start, err := parseUnix("server start time", fields[2])
	if err != nil {
		return nil, err
	}
	if start.IsZero() {
		return nil, errors.New("unexpected server info: empty start time")
	}

	return &ServerInfo{
		Version:    fields[0],
		PID:        pid,
		StartTime:  start,
		SocketPath: fields[3],
	}, nil
}

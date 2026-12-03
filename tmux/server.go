package tmux

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ServerInfo is the identity of the running tmux server.
type ServerInfo struct {
	Version    string
	PID        int
	SocketPath string
	StartTime  time.Time
}

// serverInfoFormat uses tabs as separators. tmux prints them as is.
const serverInfoFormat = "#{version}\t#{pid}\t#{socket_path}\t#{start_time}"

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
	line := strings.TrimRight(string(out), "\r\n")

	fields := strings.Split(line, "\t")
	if len(fields) != 4 {
		return nil, fmt.Errorf("unexpected server info %q: want 4 tab separated fields, got %d", line, len(fields))
	}

	pid, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, fmt.Errorf("parse server pid %q: %w", fields[1], err)
	}

	start, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse server start time %q: %w", fields[3], err)
	}

	return &ServerInfo{
		Version:    fields[0],
		PID:        pid,
		SocketPath: fields[2],
		StartTime:  time.Unix(start, 0),
	}, nil
}

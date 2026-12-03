package tmux

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNoServer means no tmux server listens on the configured socket.
// This is a normal state on a machine where nobody started tmux yet.
var ErrNoServer = errors.New("no tmux server running")

// CommandError describes a failed tmux command.
type CommandError struct {
	// Command is the tmux sub command, for example "list-panes".
	Command string
	// Stderr is what tmux printed on stderr, trimmed.
	Stderr string
	// Err is the underlying error.
	Err error
}

func (e *CommandError) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("tmux %s: %v: %s", e.Command, e.Err, e.Stderr)
	}
	return fmt.Sprintf("tmux %s: %v", e.Command, e.Err)
}

func (e *CommandError) Unwrap() error {
	return e.Err
}

// newCommandError wraps err and marks it with ErrNoServer when tmux
// reports that the server is not running.
func newCommandError(command string, err error, stderr []byte) *CommandError {
	msg := strings.TrimSpace(string(stderr))
	if strings.HasPrefix(msg, "no server running") || strings.HasPrefix(msg, "error connecting to") {
		err = fmt.Errorf("%w: %w", ErrNoServer, err)
	}
	return &CommandError{Command: command, Stderr: msg, Err: err}
}

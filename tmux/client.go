// Package tmux is a small client that drives a tmux server through the
// tmux binary. Every call runs one tmux command bounded by a timeout.
//
// The package lives outside internal/ on purpose. Other AthennaMind tools,
// like TmuxDE, can import it.
package tmux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"time"
)

// DefaultTimeout is used when Config.Timeout is zero.
const DefaultTimeout = 5 * time.Second

// Config holds how the client reaches the tmux server.
type Config struct {
	// Binary is the tmux executable name or path.
	Binary string
	// SocketPath is passed to tmux as -S. Empty means the tmux default socket.
	SocketPath string
	// Timeout bounds every tmux command.
	Timeout time.Duration
}

// Runner executes a command and returns its stdout and stderr.
// Tests replace it so they do not need a real tmux server.
type Runner func(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)

// Client runs tmux commands against one tmux server.
type Client struct {
	cfg Config
	run Runner
	log *slog.Logger
}

// ClientOption customizes a Client.
type ClientOption func(*Client)

// WithRunner replaces the command runner. Used by tests.
func WithRunner(r Runner) ClientOption {
	return func(c *Client) {
		c.run = r
	}
}

// NewClient builds a Client. It fails when the tmux binary can not be found.
func NewClient(cfg Config, log *slog.Logger, opts ...ClientOption) (*Client, error) {
	if cfg.Binary == "" {
		cfg.Binary = "tmux"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}

	c := &Client{cfg: cfg, log: log}
	for _, opt := range opts {
		opt(c)
	}

	if c.run == nil {
		path, err := exec.LookPath(cfg.Binary)
		if err != nil {
			return nil, fmt.Errorf("tmux binary %q not found: %w", cfg.Binary, err)
		}
		c.cfg.Binary = path
		c.run = execRunner
	}
	return c, nil
}

// Config returns the effective configuration of the client.
func (c *Client) Config() Config {
	return c.cfg
}

func execRunner(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// Run executes one tmux command, for example Run("list-panes", "-a").
// It always adds -u, and -S when Config.SocketPath is set.
func (c *Client) Run(args ...string) ([]byte, *CommandError) {
	command := ""
	if len(args) > 0 {
		command = args[0]
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Timeout)
	defer cancel()

	// -u marks the client as UTF-8. Without it, in a non UTF-8 locale
	// (containers, systemd units without LANG) tmux prints the tab
	// separators of our formats as "_" and breaks parsing.
	full := make([]string, 0, len(args)+3)
	full = append(full, "-u")
	if c.cfg.SocketPath != "" {
		full = append(full, "-S", c.cfg.SocketPath)
	}
	full = append(full, args...)

	c.log.Debug("running tmux command", "command", command)

	stdout, stderr, err := c.run(ctx, c.cfg.Binary, full...)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("timed out after %s: %w", c.cfg.Timeout, err)
		}
		return nil, newCommandError(command, err, stderr)
	}
	return stdout, nil
}

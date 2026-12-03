package tmux

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"
)

type fakeRun struct {
	stdout string
	stderr string
	err    error

	gotName string
	gotArgs []string
}

func (f *fakeRun) runner() Runner {
	return func(_ context.Context, name string, args ...string) ([]byte, []byte, error) {
		f.gotName = name
		f.gotArgs = args
		return []byte(f.stdout), []byte(f.stderr), f.err
	}
}

func newTestClient(t *testing.T, cfg Config, f *fakeRun) *Client {
	t.Helper()
	c, err := NewClient(cfg, slog.New(slog.DiscardHandler), WithRunner(f.runner()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestNewClientDefaults(t *testing.T) {
	c := newTestClient(t, Config{}, &fakeRun{})
	if got := c.Config().Binary; got != "tmux" {
		t.Errorf("Binary = %q, want tmux", got)
	}
	if got := c.Config().Timeout; got != DefaultTimeout {
		t.Errorf("Timeout = %s, want %s", got, DefaultTimeout)
	}
}

func TestNewClientMissingBinary(t *testing.T) {
	_, err := NewClient(Config{Binary: "tmux-does-not-exist-anywhere"}, slog.New(slog.DiscardHandler))
	if err == nil {
		t.Fatal("expected error for missing binary")
	}
}

func TestRunSocketFlag(t *testing.T) {
	tests := []struct {
		name   string
		socket string
		want   []string
	}{
		// -u is always first. It keeps tab separators intact in non UTF-8 locales.
		{name: "default socket", socket: "", want: []string{"-u", "list-sessions"}},
		{name: "custom socket", socket: "/tmp/tmux-1000/work", want: []string{"-u", "-S", "/tmp/tmux-1000/work", "list-sessions"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRun{}
			c := newTestClient(t, Config{SocketPath: tt.socket}, f)
			if _, err := c.Run("list-sessions"); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if !slices.Equal(f.gotArgs, tt.want) {
				t.Errorf("args = %q, want %q", f.gotArgs, tt.want)
			}
		})
	}
}

func TestRunNoServer(t *testing.T) {
	for _, stderr := range []string{
		"no server running on /tmp/tmux-1000/default\n",
		"error connecting to /tmp/tmux-1000/default (No such file or directory)\n",
	} {
		f := &fakeRun{stderr: stderr, err: errors.New("exit status 1")}
		c := newTestClient(t, Config{}, f)

		_, err := c.Run("display-message", "-p", "x")
		if err == nil {
			t.Fatalf("expected error for stderr %q", stderr)
		}
		if !errors.Is(err, ErrNoServer) {
			t.Errorf("error %v does not wrap ErrNoServer", err)
		}
		if err.Command != "display-message" {
			t.Errorf("Command = %q, want display-message", err.Command)
		}
	}
}

func TestRunOtherError(t *testing.T) {
	f := &fakeRun{stderr: "unknown command: nope\n", err: errors.New("exit status 1")}
	c := newTestClient(t, Config{}, f)

	_, err := c.Run("nope")
	if err == nil {
		t.Fatal("expected error")
	}
	if errors.Is(err, ErrNoServer) {
		t.Errorf("error %v must not wrap ErrNoServer", err)
	}
	if err.Stderr != "unknown command: nope" {
		t.Errorf("Stderr = %q", err.Stderr)
	}
}

func TestServerInfo(t *testing.T) {
	f := &fakeRun{stdout: "3.7c\t1023379\t1794735912\t/tmp/tmux-1000/default\n"}
	c := newTestClient(t, Config{}, f)

	info, err := c.ServerInfo()
	if err != nil {
		t.Fatalf("ServerInfo: %v", err)
	}
	want := ServerInfo{
		Version:    "3.7c",
		PID:        1023379,
		SocketPath: "/tmp/tmux-1000/default",
		StartTime:  time.Unix(1794735912, 0),
	}
	if *info != want {
		t.Errorf("ServerInfo = %+v, want %+v", *info, want)
	}
}

func TestParseServerInfoMalformed(t *testing.T) {
	for _, out := range []string{
		"",
		"3.7c\n",
		"3.7c\tnotapid\t1\t/tmp/s\n",
		"3.7c\t1\tnotatime\t/tmp/s\n",
		"3.7c\t1\t\t/tmp/s\n",
		"3.7c\t1\t1\t/tmp/s\n3.7c\t1\t1\t/tmp/s\n",
	} {
		if _, err := parseServerInfo([]byte(out)); err == nil {
			t.Errorf("parseServerInfo(%q) expected error", out)
		}
	}
}

package tmux

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestListSessions(t *testing.T) {
	// Real list-sessions output from tmux 3.7c, one session never attached.
	out := "$0\t1\t2\t1796303143\t1796303150\t1796303145\tplain\n" +
		"$2\t0\t1\t1796303143\t1796303143\t\tspaces and ünïcode\n" +
		"$1\t0\t1\t1796303143\t1796303143\t\twith:colon.dot\n"

	f := &fakeRun{stdout: out}
	c := newTestClient(t, Config{}, f)

	got, err := c.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}

	want := []Session{
		{
			ID: "$0", Name: "plain", Attached: 1, Windows: 2,
			Created:      time.Unix(1796303143, 0),
			LastActivity: time.Unix(1796303150, 0),
			LastAttached: time.Unix(1796303145, 0),
		},
		{
			ID: "$2", Name: "spaces and ünïcode", Attached: 0, Windows: 1,
			Created:      time.Unix(1796303143, 0),
			LastActivity: time.Unix(1796303143, 0),
		},
		{
			ID: "$1", Name: "with:colon.dot", Attached: 0, Windows: 1,
			Created:      time.Unix(1796303143, 0),
			LastActivity: time.Unix(1796303143, 0),
		},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListSessions =\n%+v\nwant\n%+v", got, want)
	}

	if !slices.Equal(f.gotArgs, []string{"-u", "list-sessions", "-F", sessionsFormat}) {
		t.Errorf("args = %q", f.gotArgs)
	}
}

func TestListSessionsEmptyServer(t *testing.T) {
	// A server with exit-empty off and no sessions prints nothing, exit 0.
	c := newTestClient(t, Config{}, &fakeRun{stdout: ""})

	got, err := c.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d sessions, want 0", len(got))
	}
}

func TestListSessionsNameKeepsSeparator(t *testing.T) {
	// tmux 3.7c rejects tabs in names. Older versions may not. The name is
	// the last field, so a tab in it must not shift the other fields.
	out := "$5\t0\t1\t1796303143\t1796303143\t\tweird\tname\n"
	c := newTestClient(t, Config{}, &fakeRun{stdout: out})

	got, err := c.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(got) != 1 || got[0].Name != "weird\tname" {
		t.Errorf("got %+v, want one session named %q", got, "weird\tname")
	}
}

func TestListSessionsMalformed(t *testing.T) {
	for _, out := range []string{
		"$0\t1\t2\n",
		"$0\tx\t2\t1\t1\t\tname\n",
		"$0\t1\tx\t1\t1\t\tname\n",
		"$0\t1\t2\tx\t1\t\tname\n",
		"$0\t1\t2\t1\tx\t\tname\n",
		"$0\t1\t2\t1\t1\tx\tname\n",
	} {
		c := newTestClient(t, Config{}, &fakeRun{stdout: out})
		_, err := c.ListSessions()
		if err == nil {
			t.Errorf("ListSessions(%q) expected error", out)
			continue
		}
		if err.Command != "list-sessions" {
			t.Errorf("Command = %q, want list-sessions", err.Command)
		}
	}
}

func TestListSessionsCommandError(t *testing.T) {
	f := &fakeRun{stderr: "no server running on /tmp/tmux-1000/default\n", err: errors.New("exit status 1")}
	c := newTestClient(t, Config{}, f)

	_, err := c.ListSessions()
	if err == nil || !errors.Is(err, ErrNoServer) {
		t.Errorf("err = %v, want ErrNoServer", err)
	}
}

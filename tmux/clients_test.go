package tmux

import (
	"slices"
	"testing"
	"time"
)

func TestListClients(t *testing.T) {
	// Real list-clients output from tmux 3.7c: a terminal and a read-only
	// control mode client.
	out := "898846\t1796304700\t1796304702\t0\t0\t/dev/pts/0\txterm-256color\tuser\ttmuxde\n" +
		"900494\t1796304718\t1796304718\t1\t1\tclient-900494\txterm-256color\tuser\twork\n"

	f := &fakeRun{stdout: out}
	c := newTestClient(t, Config{}, f)

	got, err := c.ListClients()
	if err != nil {
		t.Fatalf("ListClients: %v", err)
	}

	want := []ClientInfo{
		{
			Name: "/dev/pts/0", PID: 898846, Session: "tmuxde", TermName: "xterm-256color", User: "user",
			Created: time.Unix(1796304700, 0), LastActivity: time.Unix(1796304702, 0),
		},
		{
			Name: "client-900494", PID: 900494, Session: "work", TermName: "xterm-256color", User: "user",
			Created: time.Unix(1796304718, 0), LastActivity: time.Unix(1796304718, 0),
			ControlMode: true, ReadOnly: true,
		},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListClients =\n%+v\nwant\n%+v", got, want)
	}
	if !slices.Equal(f.gotArgs, []string{"-u", "list-clients", "-F", clientsFormat}) {
		t.Errorf("args = %q", f.gotArgs)
	}
}

func TestListClientsEmpty(t *testing.T) {
	c := newTestClient(t, Config{}, &fakeRun{stdout: ""})

	got, err := c.ListClients()
	if err != nil {
		t.Fatalf("ListClients: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d clients, want 0", len(got))
	}
}

func TestListClientsOldTmuxNoUser(t *testing.T) {
	// tmux without client_user prints an empty field.
	out := "1\t1796304700\t1796304702\t0\t0\t/dev/pts/1\tscreen\t\twork\n"
	c := newTestClient(t, Config{}, &fakeRun{stdout: out})

	got, err := c.ListClients()
	if err != nil {
		t.Fatalf("ListClients: %v", err)
	}
	if len(got) != 1 || got[0].User != "" || got[0].Session != "work" {
		t.Errorf("got %+v", got)
	}
}

func TestListClientsMalformed(t *testing.T) {
	for _, out := range []string{
		"1\t2\t3\n",
		"x\t1\t1\t0\t0\tn\tt\tu\ts\n",
		"1\tx\t1\t0\t0\tn\tt\tu\ts\n",
		"1\t1\tx\t0\t0\tn\tt\tu\ts\n",
		"1\t1\t1\t2\t0\tn\tt\tu\ts\n",
		"1\t1\t1\t0\tx\tn\tt\tu\ts\n",
	} {
		c := newTestClient(t, Config{}, &fakeRun{stdout: out})
		_, err := c.ListClients()
		if err == nil {
			t.Errorf("ListClients(%q) expected error", out)
			continue
		}
		if err.Command != "list-clients" {
			t.Errorf("Command = %q, want list-clients", err.Command)
		}
	}
}

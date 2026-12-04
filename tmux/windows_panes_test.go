package tmux

import (
	"slices"
	"testing"
	"time"
)

func TestListWindows(t *testing.T) {
	// Real list-windows -a output from tmux 3.7c. Window @1 is linked into
	// both sessions. Window @2 rang the bell.
	out := "@3\t0\t1\t1796304222\t0\t0\t0\tother\tbash\n" +
		"@1\t5\t1\t1796304222\t0\t0\t0\tother\tkilled\n" +
		"@2\t2\t2\t1796304230\t1\t0\t1\twork\tbell\n"

	f := &fakeRun{stdout: out}
	c := newTestClient(t, Config{}, f)

	got, err := c.ListWindows()
	if err != nil {
		t.Fatalf("ListWindows: %v", err)
	}

	want := []Window{
		{ID: "@3", Index: 0, Session: "other", Name: "bash", Panes: 1, LastActivity: time.Unix(1796304222, 0)},
		{ID: "@1", Index: 5, Session: "other", Name: "killed", Panes: 1, LastActivity: time.Unix(1796304222, 0)},
		{ID: "@2", Index: 2, Session: "work", Name: "bell", Panes: 2, LastActivity: time.Unix(1796304230, 0), Bell: true, Activity: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListWindows =\n%+v\nwant\n%+v", got, want)
	}
	if !slices.Equal(f.gotArgs, []string{"-u", "list-windows", "-a", "-F", windowsFormat}) {
		t.Errorf("args = %q", f.gotArgs)
	}
}

func TestListWindowsMalformed(t *testing.T) {
	for _, out := range []string{
		"@0\t0\t1\n",
		"@0\tx\t1\t1\t0\t0\t0\ts\tw\n",
		"@0\t0\tx\t1\t0\t0\t0\ts\tw\n",
		"@0\t0\t1\tx\t0\t0\t0\ts\tw\n",
		"@0\t0\t1\t1\t2\t0\t0\ts\tw\n",
		"@0\t0\t1\t1\t0\tx\t0\ts\tw\n",
		"@0\t0\t1\t1\t0\t0\tyes\ts\tw\n",
	} {
		c := newTestClient(t, Config{}, &fakeRun{stdout: out})
		_, err := c.ListWindows()
		if err == nil {
			t.Errorf("ListWindows(%q) expected error", out)
			continue
		}
		if err.Command != "list-windows" {
			t.Errorf("Command = %q, want list-windows", err.Command)
		}
	}
}

func TestListPanes(t *testing.T) {
	// Real list-panes -a output from tmux 3.7c with remain-on-exit on:
	// a live shell, a pane that exited 3, one that exited 0, one killed
	// by SIGTERM, and a command name with spaces.
	out := "%0\t@0\t0\t860241\t120\t0\t\t\t\twork\tbash\n" +
		"%1\t@1\t1\t860254\t1\t1\t3\t\t1796304231\twork\tsh\n" +
		"%2\t@2\t2\t860256\t0\t1\t0\t\t1796304231\twork\tsh\n" +
		"%3\t@3\t3\t860259\t0\t1\t\t15\t1796304232\twork\tsh\n" +
		"%4\t@4\t4\t860260\t0\t0\t\t\t\twork\tmy tool\n"

	f := &fakeRun{stdout: out}
	c := newTestClient(t, Config{}, f)

	got, err := c.ListPanes()
	if err != nil {
		t.Fatalf("ListPanes: %v", err)
	}

	dead := time.Unix(1796304231, 0)
	want := []Pane{
		{ID: "%0", WindowID: "@0", WindowIndex: 0, PID: 860241, HistoryLines: 120, Session: "work", Command: "bash"},
		{ID: "%1", WindowID: "@1", WindowIndex: 1, PID: 860254, HistoryLines: 1, Session: "work", Command: "sh",
			Dead: true, ExitStatus: OptionalInt{Value: 3, Valid: true}, DeadSince: dead},
		{ID: "%2", WindowID: "@2", WindowIndex: 2, PID: 860256, Session: "work", Command: "sh",
			Dead: true, ExitStatus: OptionalInt{Value: 0, Valid: true}, DeadSince: dead},
		{ID: "%3", WindowID: "@3", WindowIndex: 3, PID: 860259, Session: "work", Command: "sh",
			Dead: true, ExitSignal: OptionalInt{Value: 15, Valid: true}, DeadSince: time.Unix(1796304232, 0)},
		{ID: "%4", WindowID: "@4", WindowIndex: 4, PID: 860260, Session: "work", Command: "my tool"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListPanes =\n%+v\nwant\n%+v", got, want)
	}
	if !slices.Equal(f.gotArgs, []string{"-u", "list-panes", "-a", "-F", panesFormat}) {
		t.Errorf("args = %q", f.gotArgs)
	}
}

func TestListPanesDeadWithoutPID(t *testing.T) {
	// Real list-panes -a output from tmux 3.8 with remain-on-exit on. It
	// clears pane_pid when the pane dies.
	out := "%0\t@0\t0\t10937\t0\t0\t\t\t\twork\tsleep\n" +
		"%1\t@1\t1\t\t1\t1\t3\t\t1796418657\twork\tsh\n" +
		"%2\t@2\t2\t\t1\t1\t\t15\t1796418657\twork\tsh\n"

	c := newTestClient(t, Config{}, &fakeRun{stdout: out})

	got, err := c.ListPanes()
	if err != nil {
		t.Fatalf("ListPanes: %v", err)
	}

	dead := time.Unix(1796418657, 0)
	want := []Pane{
		{ID: "%0", WindowID: "@0", WindowIndex: 0, PID: 10937, Session: "work", Command: "sleep"},
		{ID: "%1", WindowID: "@1", WindowIndex: 1, HistoryLines: 1, Session: "work", Command: "sh",
			Dead: true, ExitStatus: OptionalInt{Value: 3, Valid: true}, DeadSince: dead},
		{ID: "%2", WindowID: "@2", WindowIndex: 2, HistoryLines: 1, Session: "work", Command: "sh",
			Dead: true, ExitSignal: OptionalInt{Value: 15, Valid: true}, DeadSince: dead},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListPanes =\n%+v\nwant\n%+v", got, want)
	}
}

func TestListPanesCommandKeepsSeparator(t *testing.T) {
	out := "%0\t@0\t0\t1\t0\t0\t\t\t\twork\todd\tcmd\n"
	c := newTestClient(t, Config{}, &fakeRun{stdout: out})

	got, err := c.ListPanes()
	if err != nil {
		t.Fatalf("ListPanes: %v", err)
	}
	if len(got) != 1 || got[0].Command != "odd\tcmd" || got[0].Session != "work" {
		t.Errorf("got %+v", got)
	}
}

func TestListPanesMalformed(t *testing.T) {
	for _, out := range []string{
		"%0\t@0\t0\n",
		"%0\t@0\tx\t1\t0\t0\t\t\t\ts\tc\n",
		"%0\t@0\t0\tx\t0\t0\t\t\t\ts\tc\n",
		"%0\t@0\t0\t1\tx\t0\t\t\t\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2\t\t\t\ts\tc\n",
		"%0\t@0\t0\t1\t0\t1\tx\t\t1\ts\tc\n",
		"%0\t@0\t0\t1\t0\t1\t\tx\t1\ts\tc\n",
		"%0\t@0\t0\t1\t0\t1\t\t\tx\ts\tc\n",
	} {
		c := newTestClient(t, Config{}, &fakeRun{stdout: out})
		_, err := c.ListPanes()
		if err == nil {
			t.Errorf("ListPanes(%q) expected error", out)
			continue
		}
		if err.Command != "list-panes" {
			t.Errorf("Command = %q, want list-panes", err.Command)
		}
	}
}

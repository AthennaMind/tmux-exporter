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
	// Real list-panes -a output from tmux 3.7c with remain-on-exit on: a
	// live pane with scrollback, a pane that exited 3, one that exited 0,
	// one killed by SIGTERM, and an agent with a progress bar at 42% whose
	// output goes to pipe-pane.
	out := "%0\t@0\t0\t1656188\t117\t2000\t19640\t0\t\t\t\t0\thidden\t0\twork\tsleep\n" +
		"%1\t@1\t1\t1656192\t1\t2000\t1400\t1\t3\t\t1796466321\t0\thidden\t0\twork\tsh\n" +
		"%2\t@2\t2\t1656194\t1\t2000\t1400\t1\t0\t\t1796466321\t0\thidden\t0\twork\tsh\n" +
		"%3\t@3\t3\t1656196\t1\t2000\t1400\t1\t\t15\t1796466321\t0\thidden\t0\twork\tsh\n" +
		"%4\t@4\t4\t1656198\t0\t2000\t960\t0\t\t\t\t1\tnormal\t42\twork\tagent\n"

	f := &fakeRun{stdout: out}
	c := newTestClient(t, Config{}, f)

	got, err := c.ListPanes()
	if err != nil {
		t.Fatalf("ListPanes: %v", err)
	}

	dead := time.Unix(1796466321, 0)
	hidden := OptionalInt{Value: 0, Valid: true}
	want := []Pane{
		{ID: "%0", WindowID: "@0", WindowIndex: 0, PID: 1656188, Session: "work", Command: "sleep",
			HistoryLines: 117, HistoryLimit: 2000, HistoryBytes: 19640, ProgressState: ProgressHidden, Progress: hidden},
		{ID: "%1", WindowID: "@1", WindowIndex: 1, PID: 1656192, Session: "work", Command: "sh",
			HistoryLines: 1, HistoryLimit: 2000, HistoryBytes: 1400, ProgressState: ProgressHidden, Progress: hidden,
			Dead: true, ExitStatus: OptionalInt{Value: 3, Valid: true}, DeadSince: dead},
		{ID: "%2", WindowID: "@2", WindowIndex: 2, PID: 1656194, Session: "work", Command: "sh",
			HistoryLines: 1, HistoryLimit: 2000, HistoryBytes: 1400, ProgressState: ProgressHidden, Progress: hidden,
			Dead: true, ExitStatus: OptionalInt{Value: 0, Valid: true}, DeadSince: dead},
		{ID: "%3", WindowID: "@3", WindowIndex: 3, PID: 1656196, Session: "work", Command: "sh",
			HistoryLines: 1, HistoryLimit: 2000, HistoryBytes: 1400, ProgressState: ProgressHidden, Progress: hidden,
			Dead: true, ExitSignal: OptionalInt{Value: 15, Valid: true}, DeadSince: dead},
		{ID: "%4", WindowID: "@4", WindowIndex: 4, PID: 1656198, Session: "work", Command: "agent",
			HistoryLimit: 2000, HistoryBytes: 960, Piped: true,
			ProgressState: ProgressNormal, Progress: OptionalInt{Value: 42, Valid: true}},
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
	out := "%0\t@0\t0\t1653648\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\twork\tsleep\n" +
		"%1\t@1\t1\t\t1\t2000\t1400\t1\t3\t\t1796466282\t0\thidden\t0\twork\tsh\n" +
		"%2\t@2\t2\t\t1\t2000\t1400\t1\t\t15\t1796466282\t0\thidden\t0\twork\tsh\n"

	c := newTestClient(t, Config{}, &fakeRun{stdout: out})

	got, err := c.ListPanes()
	if err != nil {
		t.Fatalf("ListPanes: %v", err)
	}

	dead := time.Unix(1796466282, 0)
	hidden := OptionalInt{Value: 0, Valid: true}
	want := []Pane{
		{ID: "%0", WindowID: "@0", WindowIndex: 0, PID: 1653648, Session: "work", Command: "sleep",
			HistoryLimit: 2000, HistoryBytes: 960, ProgressState: ProgressHidden, Progress: hidden},
		{ID: "%1", WindowID: "@1", WindowIndex: 1, Session: "work", Command: "sh",
			HistoryLines: 1, HistoryLimit: 2000, HistoryBytes: 1400, ProgressState: ProgressHidden, Progress: hidden,
			Dead: true, ExitStatus: OptionalInt{Value: 3, Valid: true}, DeadSince: dead},
		{ID: "%2", WindowID: "@2", WindowIndex: 2, Session: "work", Command: "sh",
			HistoryLines: 1, HistoryLimit: 2000, HistoryBytes: 1400, ProgressState: ProgressHidden, Progress: hidden,
			Dead: true, ExitSignal: OptionalInt{Value: 15, Valid: true}, DeadSince: dead},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListPanes =\n%+v\nwant\n%+v", got, want)
	}
}

func TestListPanesWithoutProgressBar(t *testing.T) {
	// Real list-panes -a output from tmux 3.6b, the same panes as in
	// TestListPanes. It has no progress bar and leaves both fields empty.
	out := "%0\t@0\t0\t1656338\t117\t2000\t19640\t0\t\t\t\t0\t\t\twork\tsleep\n" +
		"%1\t@1\t1\t1656342\t1\t2000\t1400\t1\t3\t\t1796466322\t0\t\t\twork\tsh\n" +
		"%2\t@2\t2\t1656344\t1\t2000\t1400\t1\t0\t\t1796466322\t0\t\t\twork\tsh\n" +
		"%3\t@3\t3\t1656346\t1\t2000\t1400\t1\t\t15\t1796466322\t0\t\t\twork\tsh\n" +
		"%4\t@4\t4\t1656348\t0\t2000\t960\t0\t\t\t\t1\t\t\twork\tagent\n"

	c := newTestClient(t, Config{}, &fakeRun{stdout: out})

	got, err := c.ListPanes()
	if err != nil {
		t.Fatalf("ListPanes: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("got %d panes, want 5", len(got))
	}
	for _, p := range got {
		if p.ProgressState != "" || p.Progress.Valid {
			t.Errorf("pane %s: progress %q %+v, want unset", p.ID, p.ProgressState, p.Progress)
		}
	}
	if p := got[0]; p.HistoryLines != 117 || p.HistoryLimit != 2000 || p.HistoryBytes != 19640 {
		t.Errorf("pane %%0 history = %d lines, %d limit, %d bytes", p.HistoryLines, p.HistoryLimit, p.HistoryBytes)
	}
	if p := got[4]; !p.Piped || p.Command != "agent" {
		t.Errorf("pane %%4 = %+v, want piped agent", p)
	}
}

func TestListPanesCommandKeepsSeparator(t *testing.T) {
	out := "%0\t@0\t0\t1\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\twork\todd\tcmd\n"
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
		"%0\t@0\tx\t1\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\tx\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\tx\t2000\t960\t0\t\t\t\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\tx\t960\t0\t\t\t\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\tx\t0\t\t\t\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\t960\t2\t\t\t\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\t960\t1\tx\t\t1\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\t960\t1\t\tx\t1\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\t960\t1\t\t\tx\t0\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\t960\t0\t\t\t\tx\thidden\t0\ts\tc\n",
		"%0\t@0\t0\t1\t0\t2000\t960\t0\t\t\t\t0\tnormal\tx\ts\tc\n",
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

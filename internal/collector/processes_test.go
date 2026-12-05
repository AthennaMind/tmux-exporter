package collector

import (
	"errors"
	"testing"

	"github.com/AthennaMind/tmux-exporter/internal/proctree"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// newProcessTestCollector enables the process collector with a fake scan.
func newProcessTestCollector(t *testing.T, replies map[string]reply, scan func() (*proctree.Snapshot, error)) *Collector {
	t.Helper()
	c := buildTestCollector(t, replies)

	for _, coll := range c.collectors {
		pc, ok := coll.(*processCollector)
		if !ok {
			continue
		}
		// The instance is shared by every test. Restore it afterwards.
		orig := pc.scan
		pc.scan = scan
		t.Cleanup(func() { pc.scan = orig })
		return c
	}
	t.Fatal("process collector not registered")
	return nil
}

// Pane %0 runs bash (pid 100) with claude (101) under it. Pane %1 (pid 200)
// sits in a window linked into "work" and "other". Pane %2 is dead and its
// old pid 300 now belongs to an unrelated process.
const processPanes = "%0\t@0\t0\t100\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\twork\tclaude\n" +
	"%1\t@1\t1\t200\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\twork\tvim\n" +
	"%2\t@2\t2\t300\t0\t2000\t960\t1\t0\t\t1796304231\t0\thidden\t0\twork\tsh\n" +
	"%1\t@1\t5\t200\t0\t2000\t960\t0\t\t\t\t0\thidden\t0\tother\tvim\n"

func processSnapshot() (*proctree.Snapshot, error) {
	return proctree.NewSnapshot([]proctree.Proc{
		{PID: 100, PPID: 1, CPUSeconds: 1, ResidentBytes: 4096},
		{PID: 101, PPID: 100, CPUSeconds: 41.5, ResidentBytes: 1 << 20},
		{PID: 200, PPID: 1, CPUSeconds: 2, ResidentBytes: 8192},
		{PID: 300, PPID: 1, CPUSeconds: 99, ResidentBytes: 99},
	}), nil
}

func TestCollectProcesses(t *testing.T) {
	c := newProcessTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-panes":      {stdout: processPanes},
	}, processSnapshot)

	compare(t, c, `
# HELP tmux_pane_processes Number of processes in the pane process tree.
# TYPE tmux_pane_processes gauge
tmux_pane_processes{pane="%0",session="work",window="0"} 2
tmux_pane_processes{pane="%1",session="other",window="5"} 1
tmux_pane_processes{pane="%1",session="work",window="1"} 1
# HELP tmux_pane_cpu_seconds_total CPU time of the pane process tree in seconds, reaped children included. Can drop when a child is orphaned.
# TYPE tmux_pane_cpu_seconds_total counter
tmux_pane_cpu_seconds_total{pane="%0",session="work",window="0"} 42.5
tmux_pane_cpu_seconds_total{pane="%1",session="other",window="5"} 2
tmux_pane_cpu_seconds_total{pane="%1",session="work",window="1"} 2
# HELP tmux_pane_resident_memory_bytes Resident memory of the pane process tree in bytes. Shared pages count once per process.
# TYPE tmux_pane_resident_memory_bytes gauge
tmux_pane_resident_memory_bytes{pane="%0",session="work",window="0"} 1.052672e+06
tmux_pane_resident_memory_bytes{pane="%1",session="other",window="5"} 8192
tmux_pane_resident_memory_bytes{pane="%1",session="work",window="1"} 8192
`, "tmux_pane_processes", "tmux_pane_cpu_seconds_total", "tmux_pane_resident_memory_bytes")
}

func TestCollectProcessesNoLivePanes(t *testing.T) {
	scanned := false
	c := newProcessTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		// %3 is dead the tmux 3.8 way, without a pid.
		"list-panes": {stdout: "%2\t@2\t2\t300\t0\t2000\t960\t1\t0\t\t1796304231\t0\thidden\t0\twork\tsh\n" +
			"%3\t@3\t3\t\t1\t2000\t960\t1\t3\t\t1796418657\t0\thidden\t0\twork\tsh\n"},
	}, func() (*proctree.Snapshot, error) {
		scanned = true
		return processSnapshot()
	})

	if n := testutil.CollectAndCount(c, "tmux_pane_processes"); n != 0 {
		t.Errorf("got %d tmux_pane_processes series, want 0", n)
	}
	if scanned {
		t.Error("scanned /proc although no pane is alive")
	}
}

func TestCollectProcessesNotVisible(t *testing.T) {
	// A container without --pid=host sees none of the pane pids.
	c := newProcessTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-panes":      {stdout: processPanes},
	}, func() (*proctree.Snapshot, error) {
		return proctree.NewSnapshot([]proctree.Proc{{PID: 1}}), nil
	})

	compare(t, c, `
# HELP tmux_exporter_collector_success Did the collector succeed on the last scrape. (1 = yes, 0 = no). Absent when tmux was down.
# TYPE tmux_exporter_collector_success gauge
tmux_exporter_collector_success{collector="client"} 1
tmux_exporter_collector_success{collector="pane"} 1
tmux_exporter_collector_success{collector="process"} 1
tmux_exporter_collector_success{collector="session"} 1
tmux_exporter_collector_success{collector="window"} 1
`, "tmux_pane_processes", "tmux_exporter_collector_success")
}

func TestCollectProcessesScanError(t *testing.T) {
	c := newProcessTestCollector(t, map[string]reply{
		"display-message": {stdout: serverInfoOut},
		"list-panes":      {stdout: processPanes},
	}, func() (*proctree.Snapshot, error) {
		return nil, errors.New("open /proc: permission denied")
	})

	// A scan failure is not a tmux command failure.
	compare(t, c, `
# HELP tmux_exporter_collector_success Did the collector succeed on the last scrape. (1 = yes, 0 = no). Absent when tmux was down.
# TYPE tmux_exporter_collector_success gauge
tmux_exporter_collector_success{collector="client"} 1
tmux_exporter_collector_success{collector="pane"} 1
tmux_exporter_collector_success{collector="process"} 0
tmux_exporter_collector_success{collector="session"} 1
tmux_exporter_collector_success{collector="window"} 1
`, "tmux_pane_processes", "tmux_exporter_collector_success", "tmux_exporter_command_errors_total")
}

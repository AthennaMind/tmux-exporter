package proctree

import "testing"

func TestTree(t *testing.T) {
	// 1 init
	// └── 10 bash        (pane pid)
	//     ├── 11 claude
	//     │   └── 12 node
	//     └── 13 sleep
	// 20 other tree
	s := NewSnapshot([]Proc{
		{PID: 1, PPID: 0, CPUSeconds: 100, ResidentBytes: 1000},
		{PID: 10, PPID: 1, CPUSeconds: 1, ResidentBytes: 10},
		{PID: 11, PPID: 10, CPUSeconds: 2, ResidentBytes: 20},
		{PID: 12, PPID: 11, CPUSeconds: 3, ResidentBytes: 30},
		{PID: 13, PPID: 10, CPUSeconds: 0.5, ResidentBytes: 5},
		{PID: 20, PPID: 1, CPUSeconds: 9, ResidentBytes: 90},
	})

	tests := []struct {
		pid  int
		want Stats
	}{
		{pid: 10, want: Stats{Processes: 4, CPUSeconds: 6.5, ResidentBytes: 65}},
		{pid: 11, want: Stats{Processes: 2, CPUSeconds: 5, ResidentBytes: 50}},
		{pid: 13, want: Stats{Processes: 1, CPUSeconds: 0.5, ResidentBytes: 5}},
		{pid: 20, want: Stats{Processes: 1, CPUSeconds: 9, ResidentBytes: 90}},
	}
	for _, tt := range tests {
		got, ok := s.Tree(tt.pid)
		if !ok {
			t.Errorf("Tree(%d) not found", tt.pid)
			continue
		}
		if got != tt.want {
			t.Errorf("Tree(%d) = %+v, want %+v", tt.pid, got, tt.want)
		}
	}
	if s.Len() != 6 {
		t.Errorf("Len = %d, want 6", s.Len())
	}
}

func TestTreeMissing(t *testing.T) {
	s := NewSnapshot([]Proc{{PID: 1}})
	if _, ok := s.Tree(42); ok {
		t.Error("Tree(42) found a pid that is not in the snapshot")
	}
}

func TestTreeCycle(t *testing.T) {
	// Not possible in the kernel, possible with pid reuse during a scan.
	s := NewSnapshot([]Proc{
		{PID: 5, PPID: 6, CPUSeconds: 1},
		{PID: 6, PPID: 5, CPUSeconds: 1},
	})
	got, ok := s.Tree(5)
	if !ok || got.Processes != 2 {
		t.Errorf("Tree(5) = %+v, %v, want 2 processes", got, ok)
	}
}

func TestTreeSelfParent(t *testing.T) {
	s := NewSnapshot([]Proc{{PID: 7, PPID: 7, CPUSeconds: 1}})
	got, ok := s.Tree(7)
	if !ok || got.Processes != 1 {
		t.Errorf("Tree(7) = %+v, %v, want 1 process", got, ok)
	}
}

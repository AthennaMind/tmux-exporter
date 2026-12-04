// Package proctree sums CPU time, resident memory and process count over
// a process and all its descendants.
package proctree

import "errors"

// ErrUnsupported means process scanning is not implemented on this OS.
var ErrUnsupported = errors.New("process scanning is only supported on linux")

// Proc is one process.
type Proc struct {
	PID  int
	PPID int
	// CPUSeconds is user and system time of the process, plus the time of
	// children it already waited for. Reaped children keep counting this
	// way, so the sum over a tree stays mostly monotonic.
	CPUSeconds float64
	// ResidentBytes is the resident set size. Pages shared between
	// processes count once per process.
	ResidentBytes uint64
}

// Stats is the sum over one process tree.
type Stats struct {
	Processes     int
	CPUSeconds    float64
	ResidentBytes uint64
}

// Snapshot is a point in time view of all visible processes.
type Snapshot struct {
	procs    map[int]Proc
	children map[int][]int
}

// NewSnapshot indexes procs by pid and by parent.
func NewSnapshot(procs []Proc) *Snapshot {
	s := &Snapshot{
		procs:    make(map[int]Proc, len(procs)),
		children: make(map[int][]int, len(procs)),
	}
	for _, p := range procs {
		s.procs[p.PID] = p
		if p.PPID != p.PID {
			s.children[p.PPID] = append(s.children[p.PPID], p.PID)
		}
	}
	return s
}

// Len returns the number of processes in the snapshot.
func (s *Snapshot) Len() int {
	return len(s.procs)
}

// Tree returns the sum over pid and all its descendants. ok is false when
// pid is not in the snapshot, for example when it is not visible from a
// container without the host pid namespace.
func (s *Snapshot) Tree(pid int) (stats Stats, ok bool) {
	if _, ok := s.procs[pid]; !ok {
		return Stats{}, false
	}

	// Guard against cycles. The kernel never reports one, but a pid can be
	// reused between reading two processes.
	visited := make(map[int]struct{})
	stack := []int{pid}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if _, seen := visited[cur]; seen {
			continue
		}
		visited[cur] = struct{}{}

		p, exists := s.procs[cur]
		if !exists {
			continue
		}
		stats.Processes++
		stats.CPUSeconds += p.CPUSeconds
		stats.ResidentBytes += p.ResidentBytes

		stack = append(stack, s.children[cur]...)
	}
	return stats, true
}

//go:build linux

package proctree

import (
	"fmt"

	"github.com/prometheus/procfs"
)

// Supported reports whether Scan works on this OS.
const Supported = true

// userHZ is the unit of CPU times in /proc/<pid>/stat. It matches procfs.
const userHZ = 100

// Scan reads every process from /proc.
func Scan() (*Snapshot, error) {
	fs, err := procfs.NewDefaultFS()
	if err != nil {
		return nil, fmt.Errorf("open /proc: %w", err)
	}

	procs, err := fs.AllProcs()
	if err != nil {
		return nil, fmt.Errorf("list /proc: %w", err)
	}

	list := make([]Proc, 0, len(procs))
	for _, p := range procs {
		st, err := p.Stat()
		if err != nil {
			// The process exited during the scan.
			continue
		}
		list = append(list, fromStat(st))
	}
	return NewSnapshot(list), nil
}

func fromStat(st procfs.ProcStat) Proc {
	ticks := float64(st.UTime) + float64(st.STime) + float64(max(st.CUTime, 0)) + float64(max(st.CSTime, 0))
	return Proc{
		PID:           st.PID,
		PPID:          st.PPID,
		CPUSeconds:    ticks / userHZ,
		ResidentBytes: uint64(max(st.ResidentMemory(), 0)),
	}
}

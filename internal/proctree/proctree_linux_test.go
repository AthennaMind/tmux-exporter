//go:build linux

package proctree

import (
	"os"
	"testing"

	"github.com/prometheus/procfs"
)

func TestFromStat(t *testing.T) {
	st := procfs.ProcStat{
		PID:    42,
		PPID:   7,
		UTime:  150, // 1.5s
		STime:  50,  // 0.5s
		CUTime: 300, // 3s of reaped children
		CSTime: 100, // 1s of reaped children
		RSS:    10,  // pages
	}

	got := fromStat(st)
	want := Proc{
		PID:           42,
		PPID:          7,
		CPUSeconds:    6,
		ResidentBytes: uint64(10 * os.Getpagesize()),
	}
	if got != want {
		t.Errorf("fromStat = %+v, want %+v", got, want)
	}
}

func TestFromStatNegative(t *testing.T) {
	// Never seen in practice. Must not wrap around to huge values.
	got := fromStat(procfs.ProcStat{PID: 1, CUTime: -5, CSTime: -5, RSS: -1})
	if got.CPUSeconds != 0 || got.ResidentBytes != 0 {
		t.Errorf("fromStat = %+v, want zero cpu and memory", got)
	}
}

package ggui

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// allocsPerRun is testing.AllocsPerRun and, where there were any, the stacks
// that allocated most. The count is the whole process's, so what another
// goroutine allocates meanwhile is in it, and the stacks tell the two apart.
func allocsPerRun(runs int, f func()) (allocs float64, where string) {
	before := allocsByStack()
	rate := runtime.MemProfileRate
	runtime.MemProfileRate = 1
	allocs = testing.AllocsPerRun(runs, f)
	runtime.MemProfileRate = rate
	if allocs == 0 {
		return 0, ""
	}
	type site struct {
		stack [32]uintptr
		n     int64
	}
	var sites []site
	for stack, n := range allocsByStack() {
		if n -= before[stack]; n > 0 {
			sites = append(sites, site{stack, n})
		}
	}
	slices.SortFunc(sites, func(a, b site) int { return cmp.Compare(b.n, a.n) })
	var b strings.Builder
	for _, s := range sites[:min(len(sites), 5)] {
		fmt.Fprintf(&b, "%d allocated by\n", s.n)
		pcs := s.stack[:]
		if end := slices.Index(pcs, 0); end >= 0 {
			pcs = pcs[:end]
		}
		for frames := runtime.CallersFrames(pcs); ; {
			fr, more := frames.Next()
			fmt.Fprintf(&b, "\t%s %s:%d\n", fr.Function, fr.File, fr.Line)
			if !more {
				break
			}
		}
	}
	return allocs, b.String()
}

func allocsByStack() map[[32]uintptr]int64 {
	// The profile holds what was allocated up to the last collection but one.
	runtime.GC()
	runtime.GC()
	records := make([]runtime.MemProfileRecord, 1024)
	for {
		n, ok := runtime.MemProfile(records, true)
		if ok {
			records = records[:n]
			break
		}
		records = make([]runtime.MemProfileRecord, n+256)
	}
	by := make(map[[32]uintptr]int64, len(records))
	for _, r := range records {
		by[r.Stack0] += r.AllocObjects
	}
	return by
}

var allocSink *[64]byte

func TestAllocsPerRunNamesWhatAllocated(t *testing.T) {
	n, where := allocsPerRun(100, func() { allocSink = new([64]byte) })
	if n != 1 || !strings.Contains(where, "TestAllocsPerRunNamesWhatAllocated") {
		t.Errorf("%v allocs by:\n%s", n, where)
	}
	if n, where := allocsPerRun(100, func() {}); n != 0 || where != "" {
		t.Errorf("nothing allocated %v by:\n%s", n, where)
	}
}

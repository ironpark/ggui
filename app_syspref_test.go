package ggui

import (
	"image/color"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/syspref"
	"github.com/ironpark/ggui/internal/reactive"
)

func resetSysprefTestState(t *testing.T) {
	t.Helper()
	origRead := readSysprefSnapshot
	origWatch := watchSyspref
	t.Cleanup(func() {
		sysprefMu.Lock()
		stop := sysprefStop
		sysprefStop = nil
		sysprefApp = nil
		sysprefStarted = false
		sysprefRequested = false
		sysprefHasSnap = false
		sysprefLastSnap = syspref.Snapshot{}
		sysprefGen++
		sysprefMu.Unlock()
		if stop != nil {
			stop()
		}
		readSysprefSnapshot = origRead
		watchSyspref = origWatch
		applySysprefSnapshot(syspref.Snapshot{})
	})
	sysprefMu.Lock()
	stop := sysprefStop
	sysprefStop = nil
	sysprefApp = nil
	sysprefStarted = false
	sysprefRequested = false
	sysprefHasSnap = false
	sysprefLastSnap = syspref.Snapshot{}
	sysprefGen++
	sysprefMu.Unlock()
	if stop != nil {
		stop()
	}
	applySysprefSnapshot(syspref.Snapshot{})
}

func TestSysprefLazyUntilRequested(t *testing.T) {
	resetSysprefTestState(t)

	var reads, watches, stops atomic.Int32
	readSysprefSnapshot = func() syspref.Snapshot {
		reads.Add(1)
		return syspref.Snapshot{
			ReducedMotion: true,
			HighContrast:  true,
			AccentColor:   color.NRGBA{R: 10, G: 20, B: 30, A: 255},
		}
	}
	watchSyspref = func(func(syspref.Snapshot)) func() {
		watches.Add(1)
		return func() { stops.Add(1) }
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	// Starting the app without any syspref accessor called must not read or watch.
	onSysprefAppStarted(a)
	if reads.Load() != 0 || watches.Load() != 0 {
		t.Fatalf("lazy watcher started eagerly: reads=%d watches=%d", reads.Load(), watches.Load())
	}

	// First accessor while app is running seeds via postApp and starts watcher.
	rm := SystemReducedMotion()
	if reads.Load() != 1 || watches.Load() != 1 {
		t.Fatalf("expected 1 read & 1 watch after accessor, got reads=%d watches=%d", reads.Load(), watches.Load())
	}
	// Run posted work to apply the lazy seed.
	a.runAppPosted()
	if !Untrack(rm.Get) {
		t.Fatal("SystemReducedMotion = false, want true")
	}
	if !Untrack(SystemHighContrast().Get) {
		t.Fatal("SystemHighContrast = false, want true")
	}
	wantAccent := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	if got := Untrack(SystemAccentColor().Get); got != wantAccent {
		t.Fatalf("SystemAccentColor = %+v, want %+v", got, wantAccent)
	}

	// Second accessor does not start a second watcher.
	_ = SystemHighContrast()
	if watches.Load() != 1 {
		t.Fatalf("watches = %d, want 1", watches.Load())
	}

	// Closing stops the watcher once.
	a.Close()
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1", stops.Load())
	}
}

func TestSysprefPreRunRequestAndLiveUpdatesOnlyWriteChangedSignals(t *testing.T) {
	resetSysprefTestState(t)

	var emit func(syspref.Snapshot)
	var stops atomic.Int32
	initial := syspref.Snapshot{
		ReducedMotion: true,
		HighContrast:  false,
		AccentColor:   color.NRGBA{R: 0, G: 122, B: 255, A: 255},
	}
	readSysprefSnapshot = func() syspref.Snapshot { return initial }
	watchSyspref = func(onChange func(syspref.Snapshot)) func() {
		emit = onChange
		return func() { stops.Add(1) }
	}

	// Before Run: accessors return zero defaults and start nothing.
	rm := SystemReducedMotion()
	hc := SystemHighContrast()
	ac := SystemAccentColor()
	if Untrack(rm.Get) || Untrack(hc.Get) || Untrack(ac.Get) != (color.NRGBA{}) {
		t.Fatal("expected zero defaults before Run")
	}
	if emit != nil {
		t.Fatal("watcher started before Run")
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	// App start seeds synchronously on UI thread and starts watcher.
	onSysprefAppStarted(a)
	if !Untrack(rm.Get) || Untrack(hc.Get) || Untrack(ac.Get) != initial.AccentColor {
		t.Fatalf("after start: rm=%v hc=%v ac=%+v", Untrack(rm.Get), Untrack(hc.Get), Untrack(ac.Get))
	}
	if emit == nil {
		t.Fatal("watcher did not start on app start")
	}

	// Count signal notifications via Watch.
	var rmCount, hcCount, acCount int
	stopWatchers := a.runtime().Root(func() {
		Watch(rm, func(bool) { rmCount++ })
		Watch(hc, func(bool) { hcCount++ })
		Watch(ac, func(color.NRGBA) { acCount++ })
	})
	defer stopWatchers()
	a.runtime().Flush()
	a.runtime().FlushUsers(nil)
	rmCount, hcCount, acCount = 0, 0, 0

	// Duplicate snapshot should not even enqueue work.
	emit(initial)
	if a.hasAppPosted() {
		t.Fatal("duplicate snapshot should not post app work")
	}

	// Only HighContrast changes -> only hc signal should write.
	next := initial
	next.HighContrast = true
	emit(next)
	a.runAppPosted()
	a.runtime().Flush()
	a.runtime().FlushUsers(nil)
	if rmCount != 0 || hcCount != 1 || acCount != 0 {
		t.Fatalf("write counts = (rm=%d, hc=%d, ac=%d), want (0, 1, 0)", rmCount, hcCount, acCount)
	}
	if !Untrack(hc.Get) {
		t.Fatal("SystemHighContrast = false, want true")
	}

	// Unregister/close stops watcher cleanly.
	onSysprefAppClose(a)
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1", stops.Load())
	}
	// Late emission after stop is ignored.
	emit(syspref.Snapshot{ReducedMotion: false, HighContrast: false})
	if a.hasAppPosted() {
		t.Fatal("late emission after stop should be ignored")
	}
}

func TestSysprefUnderProbeAlwaysReturnsZero(t *testing.T) {
	resetSysprefTestState(t)

	var reads, watches atomic.Int32
	readSysprefSnapshot = func() syspref.Snapshot {
		reads.Add(1)
		return syspref.Snapshot{ReducedMotion: true, HighContrast: true, AccentColor: color.NRGBA{R: 255, A: 255}}
	}
	watchSyspref = func(func(syspref.Snapshot)) func() {
		watches.Add(1)
		return func() {}
	}

	var gotRM, gotHC bool
	var gotAC color.NRGBA
	p := ProbeBuilder(func() Widget {
		gotRM = SystemReducedMotion().Get()
		gotHC = SystemHighContrast().Get()
		gotAC = SystemAccentColor().Get()
		return sized(10, 10)
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()

	if gotRM || gotHC || gotAC != (color.NRGBA{}) {
		t.Fatalf("under Probe got (%v, %v, %+v), want zero values", gotRM, gotHC, gotAC)
	}
	if reads.Load() != 0 || watches.Load() != 0 {
		t.Fatalf("Probe triggered platform reads/watches: reads=%d watches=%d", reads.Load(), watches.Load())
	}
}

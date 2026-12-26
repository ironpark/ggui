package ggui

import (
	"image/color"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/syspref"
	"github.com/ironpark/ggui/internal/reactive"
)

func resetSysprefTestState(t *testing.T) {
	t.Helper()
	origHasSync := hasSyncSysprefRead
	origRead := readSysprefSnapshot
	origWatch := watchSyspref
	cleanup := func() {
		sysprefMu.Lock()
		stop := sysprefStop
		sysprefStop = nil
		sysprefApp = nil
		sysprefStarted = false
		sysprefRequested = false
		sysprefHasSnap = false
		sysprefLastSnap = syspref.Snapshot{}
		sysprefGen++
		syncSysprefStateLocked()
		sysprefMu.Unlock()
		if stop != nil {
			stop()
		}
		hasSyncSysprefRead = origHasSync
		readSysprefSnapshot = origRead
		watchSyspref = origWatch
		applySysprefSnapshot(syspref.Snapshot{})
	}
	cleanup()
	t.Cleanup(cleanup)
}

func TestSysprefLazyUntilRequested(t *testing.T) {
	resetSysprefTestState(t)

	var reads, watches, stops atomic.Int32
	hasSyncSysprefRead = func() bool { return true }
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
	onSysprefAppBeforeSetup(a)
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
	if !reactive.Peek(rm) {
		t.Fatal("SystemReducedMotion = false, want true")
	}
	if !reactive.Peek(SystemHighContrast()) {
		t.Fatal("SystemHighContrast = false, want true")
	}
	wantAccent := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	if got := reactive.Peek(SystemAccentColor()); got != wantAccent {
		t.Fatalf("SystemAccentColor = %+v, want %+v", got, wantAccent)
	}

	// Second accessor does not start a second watcher.
	_ = SystemHighContrast()
	if watches.Load() != 1 {
		t.Fatalf("watches = %d, want 1", watches.Load())
	}

	// Normal running App.Close() stops watcher and resets all signals.
	a.running = true
	a.Close()
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1", stops.Load())
	}
	if reactive.Peek(rm) || reactive.Peek(SystemHighContrast()) || reactive.Peek(SystemAccentColor()) != (color.NRGBA{}) {
		t.Fatalf("signals not reset on running App.Close(): rm=%v hc=%v ac=%+v",
			reactive.Peek(rm), reactive.Peek(SystemHighContrast()), reactive.Peek(SystemAccentColor()))
	}
}

func TestSysprefWatchBeforeReadAndSeededInAppSetup(t *testing.T) {
	resetSysprefTestState(t)

	var order []string
	want := syspref.Snapshot{
		ReducedMotion: true,
		HighContrast:  true,
		AccentColor:   color.NRGBA{R: 42, G: 84, B: 126, A: 255},
	}
	hasSyncSysprefRead = func() bool { return true }
	watchSyspref = func(func(syspref.Snapshot)) func() {
		order = append(order, "watch")
		return func() {}
	}
	readSysprefSnapshot = func() syspref.Snapshot {
		order = append(order, "read")
		return want
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	var seenInSetup syspref.Snapshot
	a.Setup(func() {
		// First accessed directly inside App.Setup: must seed synchronously
		// so Setup and frame 1 observe accurate values immediately.
		seenInSetup = syspref.Snapshot{
			ReducedMotion: reactive.Peek(SystemReducedMotion()),
			HighContrast:  reactive.Peek(SystemHighContrast()),
			AccentColor:   reactive.Peek(SystemAccentColor()),
		}
	})

	runAppHooks(&appBeforeSetupHooks, a)
	a.startSetup()

	if seenInSetup != want {
		t.Fatalf("App.Setup saw %+v, want %+v", seenInSetup, want)
	}
	if !slices.Equal(order, []string{"watch", "read"}) {
		t.Fatalf("call order = %v, want [watch read]", order)
	}
}

func TestSysprefAsyncPlatformSkipsRedundantSyncRead(t *testing.T) {
	resetSysprefTestState(t)

	var reads atomic.Int32
	var emit func(syspref.Snapshot)
	hasSyncSysprefRead = func() bool { return false }
	readSysprefSnapshot = func() syspref.Snapshot {
		reads.Add(1)
		return syspref.Snapshot{ReducedMotion: true}
	}
	watchSyspref = func(onChange func(syspref.Snapshot)) func() {
		emit = onChange
		return func() {}
	}

	rm := SystemReducedMotion()
	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	onSysprefAppBeforeSetup(a)
	if reads.Load() != 0 {
		t.Fatalf("async platform called ReadSnapshot %d times, want 0", reads.Load())
	}
	if emit == nil {
		t.Fatal("watchSyspref was not started")
	}

	emit(syspref.Snapshot{ReducedMotion: true})
	a.runAppPosted()
	if !reactive.Peek(rm) {
		t.Fatal("SystemReducedMotion = false, want true after async watch delivery")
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
	hasSyncSysprefRead = func() bool { return true }
	readSysprefSnapshot = func() syspref.Snapshot { return initial }
	watchSyspref = func(onChange func(syspref.Snapshot)) func() {
		emit = onChange
		return func() { stops.Add(1) }
	}

	// Before Run: accessors return zero defaults and start nothing.
	rm := SystemReducedMotion()
	hc := SystemHighContrast()
	ac := SystemAccentColor()
	if reactive.Peek(rm) || reactive.Peek(hc) || reactive.Peek(ac) != (color.NRGBA{}) {
		t.Fatal("expected zero defaults before Run")
	}
	if emit != nil {
		t.Fatal("watcher started before Run")
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	// BeforeSetup hook seeds synchronously on UI thread and starts watcher.
	onSysprefAppBeforeSetup(a)
	if !reactive.Peek(rm) || reactive.Peek(hc) || reactive.Peek(ac) != initial.AccentColor {
		t.Fatalf("after beforeSetup: rm=%v hc=%v ac=%+v", reactive.Peek(rm), reactive.Peek(hc), reactive.Peek(ac))
	}
	if emit == nil {
		t.Fatal("watcher did not start")
	}

	// Count signal notifications via Watch.
	var rmCount, hcCount, acCount int
	stopWatchers := a.runtime().Root(func() {
		reactive.Watch(rm, func(bool) { rmCount++ })
		reactive.Watch(hc, func(bool) { hcCount++ })
		reactive.Watch(ac, func(color.NRGBA) { acCount++ })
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
	if !reactive.Peek(hc) {
		t.Fatal("SystemHighContrast = false, want true")
	}

	// Normal running App.Close() stops watcher and resets signals.
	a.running = true
	a.Close()
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1", stops.Load())
	}
	if reactive.Peek(rm) || reactive.Peek(hc) || reactive.Peek(ac) != (color.NRGBA{}) {
		t.Fatalf("signals not reset after Close: rm=%v hc=%v ac=%+v", reactive.Peek(rm), reactive.Peek(hc), reactive.Peek(ac))
	}
	// Late emission after stop is ignored.
	emit(syspref.Snapshot{ReducedMotion: true, HighContrast: true})
	if a.hasAppPosted() {
		t.Fatal("late emission after stop should be ignored")
	}
}

func TestSysprefUnderProbeAlwaysReturnsZero(t *testing.T) {
	resetSysprefTestState(t)

	var reads, watches atomic.Int32
	hasSyncSysprefRead = func() bool { return true }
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
		gotRM = reactive.Get(SystemReducedMotion())
		gotHC = reactive.Get(SystemHighContrast())
		gotAC = reactive.Get(SystemAccentColor())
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

func TestSysprefConcurrentRequestWithSetupAndCloseRace(t *testing.T) {
	// BUG-13: concurrent SystemReducedMotion() racing with App.startSetup and
	// App.Close must be race-free (atomic setupOwner + sysprefState fast path).
	resetSysprefTestState(t)
	hasSyncSysprefRead = func() bool { return true }
	readSysprefSnapshot = func() syspref.Snapshot { return syspref.Snapshot{} }
	watchSyspref = func(func(syspref.Snapshot)) func() { return func() {} }

	for range 10 {
		a := New(Config{}, func() Widget { return sized(10, 10) })
		a.Setup(func() {})
		onSysprefAppBeforeSetup(a)

		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for range 50 {
					_ = SystemReducedMotion()
				}
			}()
		}
		close(start)
		a.startSetup()
		a.running = true
		a.Close()
		wg.Wait()
	}
}

package ggui

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/power"
	"github.com/ironpark/ggui/internal/reactive"
)

func resetPowerTestState(t *testing.T) {
	t.Helper()
	origHasSync := hasSyncPowerRead
	origRead := readPowerSource
	origWatchSrc := watchPowerSource
	origWatchEv := watchPowerEvents

	cleanup := func() {
		powerSourceMu.Lock()
		stop := powerSourceStop
		powerSourceStop = nil
		powerSourceApp = nil
		powerSourceStarted = false
		powerSourceRequested = false
		powerSourceHasLast = false
		powerSourceLast = PowerUnknown
		powerSourceGen++
		syncPowerSourceStateLocked()
		powerSourceMu.Unlock()
		if stop != nil {
			stop()
		}

		powerEventMu.Lock()
		var stops []func()
		for a, st := range powerEventApps {
			st.closed = true
			st.evWatching = false
			st.evGen++
			for _, h := range st.handlers {
				h.active.Store(false)
			}
			st.handlers = nil
			if st.stopEvents != nil {
				stops = append(stops, st.stopEvents)
				st.stopEvents = nil
			}
			delete(powerEventApps, a)
		}
		powerEventMu.Unlock()
		for _, s := range stops {
			s()
		}

		hasSyncPowerRead = origHasSync
		readPowerSource = origRead
		watchPowerSource = origWatchSrc
		watchPowerEvents = origWatchEv
		applyPowerSource(PowerUnknown)
	}

	cleanup()
	t.Cleanup(cleanup)
}

func TestPowerEventUnsubscribeSkipsQueuedEvents(t *testing.T) {
	resetPowerTestState(t)

	var emit func(power.Event)
	var stops atomic.Int32
	watchPowerEvents = func(onEvent func(power.Event)) func() {
		emit = onEvent
		return func() { stops.Add(1) }
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	var gotA, gotB []PowerEventKind
	unsubA := a.OnPowerEvent(func(ev PowerEvent) { gotA = append(gotA, ev.Kind) })
	unsubB := a.OnPowerEvent(func(ev PowerEvent) { gotB = append(gotB, ev.Kind) })

	onPowerAppBeforeSetup(a)
	if emit == nil {
		t.Fatal("power event watcher did not start")
	}

	// Queue an event onto app's post queue, then unsubscribe A BEFORE draining.
	emit(power.Event{Kind: power.Suspend})
	unsubA()
	unsubA() // idempotent

	a.runAppPosted()
	if len(gotA) != 0 {
		t.Fatalf("unsubscribed handler A received queued event: %v", gotA)
	}
	if !slices.Equal(gotB, []PowerEventKind{PowerSuspend}) {
		t.Fatalf("handler B = %v, want [PowerSuspend]", gotB)
	}

	// Handler B unsubscribing stops the OS event watcher cleanly.
	unsubB()
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1", stops.Load())
	}
}

func TestPowerEventCallbackCanMutateSubscriptionsWithoutDeadlock(t *testing.T) {
	resetPowerTestState(t)

	var emit func(power.Event)
	watchPowerEvents = func(onEvent func(power.Event)) func() {
		emit = onEvent
		return func() {}
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	var gotB []PowerEventKind
	var unsubB func()
	a.OnPowerEvent(func(ev PowerEvent) {
		// Unsubscribe B from inside A's callback: must not deadlock and must
		// skip B for the current delivery.
		unsubB()
	})
	unsubB = a.OnPowerEvent(func(ev PowerEvent) {
		gotB = append(gotB, ev.Kind)
	})

	onPowerAppBeforeSetup(a)
	emit(power.Event{Kind: power.LockScreen})
	a.runAppPosted()

	if len(gotB) != 0 {
		t.Fatalf("handler B ran after being unsubscribed by handler A: %v", gotB)
	}
}

func TestPowerEventReactiveOwnerAutoCleanup(t *testing.T) {
	resetPowerTestState(t)

	var emit func(power.Event)
	var stops atomic.Int32
	watchPowerEvents = func(onEvent func(power.Event)) func() {
		emit = onEvent
		return func() { stops.Add(1) }
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	onPowerAppBeforeSetup(a)

	var got []PowerEventKind
	dispose := a.runtime().Root(func() {
		a.OnPowerEvent(func(ev PowerEvent) {
			got = append(got, ev.Kind)
		})
	})

	if emit == nil {
		t.Fatal("watcher did not start when OnPowerEvent called on running app")
	}

	emit(power.Event{Kind: power.Resume})
	a.runAppPosted()
	if !slices.Equal(got, []PowerEventKind{PowerResume}) {
		t.Fatalf("got = %v, want [PowerResume]", got)
	}

	// Queue an event, then dispose the reactive owner before draining.
	emit(power.Event{Kind: power.UnlockScreen})
	dispose()
	a.runAppPosted()

	if !slices.Equal(got, []PowerEventKind{PowerResume}) {
		t.Fatalf("handler ran after reactive owner disposal: %v", got)
	}
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1 after owner disposal", stops.Load())
	}
}

func TestPowerEventCleanedUpOnAppClose(t *testing.T) {
	resetPowerTestState(t)

	var stops atomic.Int32
	watchPowerEvents = func(func(power.Event)) func() {
		return func() { stops.Add(1) }
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())

	// Registered outside any reactive owner; App.Close must clean it up.
	a.OnPowerEvent(func(PowerEvent) {})
	onPowerAppBeforeSetup(a)

	a.running = true
	a.Close()
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1 on App.Close", stops.Load())
	}
}

func TestSystemPowerSourceWatchBeforeReadAndSeededInAppSetup(t *testing.T) {
	resetPowerTestState(t)

	var order []string
	hasSyncPowerRead = func() bool { return true }
	watchPowerSource = func(func(power.Source)) func() {
		order = append(order, "watch")
		return func() {}
	}
	readPowerSource = func() power.Source {
		order = append(order, "read")
		return power.Battery
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	var seenInSetup PowerSource
	a.Setup(func() {
		seenInSetup = reactive.Peek(SystemPowerSource())
	})

	runAppHooks(&appBeforeSetupHooks, a)
	a.startSetup()

	if seenInSetup != PowerBattery {
		t.Fatalf("App.Setup saw %v, want PowerBattery", seenInSetup)
	}
	if !slices.Equal(order, []string{"watch", "read"}) {
		t.Fatalf("call order = %v, want [watch read]", order)
	}
}

func TestSystemPowerSourceAsyncPlatformSkipsRedundantSyncRead(t *testing.T) {
	resetPowerTestState(t)

	var reads atomic.Int32
	var emit func(power.Source)
	hasSyncPowerRead = func() bool { return false }
	readPowerSource = func() power.Source {
		reads.Add(1)
		return power.AC
	}
	watchPowerSource = func(onSource func(power.Source)) func() {
		emit = onSource
		return func() {}
	}

	src := SystemPowerSource()
	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	onPowerAppBeforeSetup(a)
	if reads.Load() != 0 {
		t.Fatalf("async platform called ReadSource %d times, want 0", reads.Load())
	}
	if emit == nil {
		t.Fatal("watchPowerSource was not started")
	}

	emit(power.Battery)
	a.runAppPosted()
	if reactive.Peek(src) != PowerBattery {
		t.Fatalf("SystemPowerSource = %v, want PowerBattery", reactive.Peek(src))
	}
}

func TestSystemPowerSourceLifecycleAndProbeIsolation(t *testing.T) {
	resetPowerTestState(t)

	var emitSrc func(power.Source)
	var reads, watches, stops atomic.Int32
	hasSyncPowerRead = func() bool { return true }
	readPowerSource = func() power.Source {
		reads.Add(1)
		return power.AC
	}
	watchPowerSource = func(onSource func(power.Source)) func() {
		watches.Add(1)
		emitSrc = onSource
		return func() { stops.Add(1) }
	}

	// Under a Probe: always returns PowerUnknown without reading/watching.
	var probeSrc PowerSource
	p := ProbeBuilder(func() Widget {
		probeSrc = reactive.Get(SystemPowerSource())
		return sized(10, 10)
	}, Sz(10, 10))
	p.Frame()
	p.Close()
	if probeSrc != PowerUnknown {
		t.Fatalf("Probe SystemPowerSource = %v, want PowerUnknown", probeSrc)
	}
	if reads.Load() != 0 || watches.Load() != 0 {
		t.Fatalf("Probe triggered reads=%d watches=%d", reads.Load(), watches.Load())
	}

	// Before Run: returns PowerUnknown.
	src := SystemPowerSource()
	if reactive.Peek(src) != PowerUnknown {
		t.Fatalf("before Run SystemPowerSource = %v, want PowerUnknown", reactive.Peek(src))
	}

	a := New(Config{}, func() Widget { return sized(10, 10) })
	reactive.MarkUIThread(a.runtime())
	defer a.Close()

	// BeforeSetup seeds synchronously and starts watcher.
	onPowerAppBeforeSetup(a)
	if reactive.Peek(src) != PowerAC {
		t.Fatalf("after beforeSetup SystemPowerSource = %v, want PowerAC", reactive.Peek(src))
	}
	if emitSrc == nil {
		t.Fatal("power source watcher did not start")
	}

	// Duplicate source does not enqueue work.
	emitSrc(power.AC)
	if a.hasAppPosted() {
		t.Fatal("duplicate power source should not post app work")
	}

	// Transition to Battery updates signal via postApp.
	emitSrc(power.Battery)
	a.runAppPosted()
	if reactive.Peek(src) != PowerBattery {
		t.Fatalf("after Battery transition = %v, want PowerBattery", reactive.Peek(src))
	}

	// Normal running App.Close() stops watcher and resets to PowerUnknown.
	a.running = true
	a.Close()
	if stops.Load() != 1 {
		t.Fatalf("stops = %d, want 1", stops.Load())
	}
	if reactive.Peek(src) != PowerUnknown {
		t.Fatalf("after running App.Close() = %v, want PowerUnknown", reactive.Peek(src))
	}
}

func TestPowerSourceConcurrentRequestWithSetupAndCloseRace(t *testing.T) {
	// BUG-13: concurrent SystemPowerSource() racing with App.startSetup and
	// App.Close must be race-free (atomic setupOwner + powerSourceState fast path).
	resetPowerTestState(t)
	hasSyncPowerRead = func() bool { return true }
	readPowerSource = func() power.Source { return power.AC }
	watchPowerSource = func(func(power.Source)) func() { return func() {} }
	watchPowerEvents = func(func(power.Event)) func() { return func() {} }

	for range 10 {
		a := New(Config{}, func() Widget { return sized(10, 10) })
		a.Setup(func() {})
		onPowerAppBeforeSetup(a)

		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for range 50 {
					_ = SystemPowerSource()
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

package ggui

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/platform/power"
	"github.com/ironpark/ggui/internal/reactive"
)

// PowerSource identifies whether the system is running on AC or battery power.
type PowerSource uint8

const (
	PowerUnknown PowerSource = iota
	PowerAC
	PowerBattery
)

// String returns a human-readable name for s.
func (s PowerSource) String() string {
	switch s {
	case PowerUnknown:
		return "Unknown"
	case PowerAC:
		return "AC"
	case PowerBattery:
		return "Battery"
	default:
		return fmt.Sprintf("PowerSource(%d)", s)
	}
}

// PowerEventKind identifies a system power or screen-lock transition.
type PowerEventKind uint8

const (
	PowerSuspend PowerEventKind = iota
	PowerResume
	PowerLockScreen
	PowerUnlockScreen
)

// String returns a human-readable name for k.
func (k PowerEventKind) String() string {
	switch k {
	case PowerSuspend:
		return "Suspend"
	case PowerResume:
		return "Resume"
	case PowerLockScreen:
		return "LockScreen"
	case PowerUnlockScreen:
		return "UnlockScreen"
	default:
		return fmt.Sprintf("PowerEventKind(%d)", k)
	}
}

// PowerEvent is delivered to App.OnPowerEvent handlers when the system
// suspends, resumes, locks the screen, or unlocks the screen.
type PowerEvent struct {
	Kind PowerEventKind
}

func fromPlatformPowerSource(s power.Source) PowerSource {
	switch s {
	case power.AC:
		return PowerAC
	case power.Battery:
		return PowerBattery
	default:
		return PowerUnknown
	}
}

func fromPlatformPowerEvent(ev power.Event) PowerEvent {
	switch ev.Kind {
	case power.Suspend:
		return PowerEvent{Kind: PowerSuspend}
	case power.Resume:
		return PowerEvent{Kind: PowerResume}
	case power.LockScreen:
		return PowerEvent{Kind: PowerLockScreen}
	case power.UnlockScreen:
		return PowerEvent{Kind: PowerUnlockScreen}
	default:
		return PowerEvent{}
	}
}

var (
	systemPowerSource = State(PowerUnknown)

	powerEventNext atomic.Uint64

	// Test hooks; default to the platform implementations.
	hasSyncPowerRead = power.HasSyncRead
	readPowerSource  = power.ReadSource
	watchPowerSource = power.WatchSource
	watchPowerEvents = power.WatchEvents

	powerSourceWatcher = lazySystemWatcher[PowerSource]{
		hasSyncRead: func() bool { return hasSyncPowerRead() },
		read:        func() PowerSource { return fromPlatformPowerSource(readPowerSource()) },
		watch: func(onChange func(PowerSource)) func() {
			return watchPowerSource(func(next power.Source) {
				onChange(fromPlatformPowerSource(next))
			})
		},
		apply: applyPowerSource,
	}
)

type powerEventHandler struct {
	id     uint64
	fn     func(PowerEvent)
	active atomic.Bool
}

type appPowerEvents struct {
	mu         sync.Mutex
	started    bool
	closed     bool
	evWatching bool
	evGen      uint64
	stopEvents func()
	handlers   []*powerEventHandler
}

func (a *App) powerEventState(create bool) *appPowerEvents {
	a.featureMu.Lock()
	defer a.featureMu.Unlock()
	st := a.powerEvents
	if st == nil && create {
		st = &appPowerEvents{}
		a.powerEvents = st
	}
	return st
}

// SystemPowerSource follows whether the system is running on AC or battery
// power. Before Run, under a Probe, and when the platform reports no battery
// telemetry, it is PowerUnknown. UPS power is reported as PowerBattery.
func SystemPowerSource() Readable[PowerSource] {
	if isUnderProbe() {
		return Const(PowerUnknown)
	}
	powerSourceWatcher.ensureRequested()
	return systemPowerSource
}

func applyPowerSource(src PowerSource) {
	if reactive.Peek(systemPowerSource) != src {
		reactive.Set(systemPowerSource, src)
	}
}

// OnPowerEvent registers fn to run on the UI thread when the system suspends,
// resumes, locks the screen, or unlocks the screen.
//
// The returned unsubscribe function is idempotent and suppresses any already
// queued deliveries for fn. When called under a reactive owner (such as
// App.Setup or a component), unsubscription is automatically registered with
// OnCleanup; otherwise it is cleaned up when App.Close runs.
func (a *App) OnPowerEvent(fn func(PowerEvent)) func() {
	if a == nil || fn == nil || a.quit.Load() {
		return func() {}
	}

	h := &powerEventHandler{fn: fn}
	h.active.Store(true)

	st := a.powerEventState(true)
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		h.active.Store(false)
		return func() {}
	}
	h.id = powerEventNext.Add(1)
	st.handlers = append(st.handlers, h)

	startWatch := st.started && !st.evWatching
	var gen uint64
	if startWatch {
		st.evWatching = true
		st.evGen++
		gen = st.evGen
	}
	st.mu.Unlock()

	if startWatch {
		startPowerEvents(a, st, gen)
	}

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			// Mark inactive first so any already-queued delivery skips fn.
			h.active.Store(false)
			var stop func()
			st.mu.Lock()
			if !st.closed {
				for i, entry := range st.handlers {
					if entry.id == h.id {
						st.handlers = append(st.handlers[:i], st.handlers[i+1:]...)
						break
					}
				}
				if len(st.handlers) == 0 && st.evWatching {
					st.evWatching = false
					st.evGen++
					stop = st.stopEvents
					st.stopEvents = nil
				}
			}
			st.mu.Unlock()
			if stop != nil {
				stop()
			}
		})
	}

	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(unsub)
	}
	return unsub
}

func startPowerEvents(a *App, st *appPowerEvents, gen uint64) {
	stop := watchPowerEvents(func(ev power.Event) {
		deliverPowerEvent(a, st, gen, fromPlatformPowerEvent(ev))
	})

	st.mu.Lock()
	if st.closed || !st.evWatching || st.evGen != gen {
		st.mu.Unlock()
		if stop != nil {
			stop()
		}
		return
	}
	st.stopEvents = stop
	st.mu.Unlock()
}

func deliverPowerEvent(a *App, st *appPowerEvents, gen uint64, ev PowerEvent) {
	st.mu.Lock()
	if st.closed || !st.evWatching || st.evGen != gen || len(st.handlers) == 0 {
		st.mu.Unlock()
		return
	}
	hs := slices.Clone(st.handlers)
	st.mu.Unlock()

	a.postHandler(func() {
		for _, h := range hs {
			if h.active.Load() {
				h.fn(ev)
			}
		}
	})
}

func onPowerAppBeforeSetup(a *App) {
	// Seed and start power source watcher if requested before Run.
	powerSourceWatcher.onAppBeforeSetup(a)

	// Start power event watcher if handlers were registered before Run.
	st := a.powerEventState(true)
	st.mu.Lock()
	st.started = true
	startEv := !st.closed && !st.evWatching && len(st.handlers) > 0
	var evGen uint64
	if startEv {
		st.evWatching = true
		st.evGen++
		evGen = st.evGen
	}
	st.mu.Unlock()
	if startEv {
		startPowerEvents(a, st, evGen)
	}
}

func onPowerAppClose(a *App) {
	powerSourceWatcher.onAppClose(a)
	stopAppPowerEvents(a)
}

func stopAppPowerEvents(a *App) {
	a.featureMu.Lock()
	st := a.powerEvents
	a.powerEvents = nil
	a.featureMu.Unlock()
	if st == nil {
		return
	}
	st.mu.Lock()
	st.closed = true
	st.evWatching = false
	st.evGen++
	for _, h := range st.handlers {
		h.active.Store(false)
	}
	st.handlers = nil
	stop := st.stopEvents
	st.stopEvents = nil
	st.mu.Unlock()
	if stop != nil {
		stop()
	}
}

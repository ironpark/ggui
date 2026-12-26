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

const (
	powerSourceBitRequested uint32 = 1 << iota
	powerSourceBitApp
	powerSourceBitStarted
)

var (
	systemPowerSource = State(PowerUnknown)

	powerSourceState     atomic.Uint32
	powerSourceMu        sync.Mutex
	powerSourceRequested bool
	powerSourceStarted   bool
	powerSourceApp       *App
	powerSourceStop      func()
	powerSourceGen       uint64
	powerSourceHasLast   bool
	powerSourceLast      PowerSource

	powerEventMu   sync.Mutex
	powerEventNext uint64
	powerEventApps = map[*App]*appPowerEvents{}

	// Test hooks; default to the platform implementations.
	hasSyncPowerRead = power.HasSyncRead
	readPowerSource  = power.ReadSource
	watchPowerSource = power.WatchSource
	watchPowerEvents = power.WatchEvents
)

type powerEventHandler struct {
	id     uint64
	fn     func(PowerEvent)
	active atomic.Bool
}

type appPowerEvents struct {
	started    bool
	closed     bool
	evWatching bool
	evGen      uint64
	stopEvents func()
	handlers   []*powerEventHandler
}

func init() {
	registerAppBeforeSetupHook(onPowerAppBeforeSetup)
	registerAppBeforeCloseHook(onPowerAppClose)
	registerAppClosedHook(onPowerAppClose)
}

// SystemPowerSource follows whether the system is running on AC or battery
// power. Before Run, under a Probe, and when the platform reports no battery
// telemetry, it is PowerUnknown. UPS power is reported as PowerBattery.
func SystemPowerSource() Readable[PowerSource] {
	if isUnderProbe() {
		return Const(PowerUnknown)
	}
	ensurePowerSourceRequested()
	return systemPowerSource
}

func syncPowerSourceStateLocked() {
	var bits uint32
	if powerSourceRequested {
		bits |= powerSourceBitRequested
	}
	if powerSourceApp != nil {
		bits |= powerSourceBitApp
	}
	if powerSourceStarted {
		bits |= powerSourceBitStarted
	}
	powerSourceState.Store(bits)
}

func ensurePowerSourceRequested() {
	if s := powerSourceState.Load(); s&powerSourceBitStarted != 0 || s == powerSourceBitRequested {
		return
	}
	powerSourceMu.Lock()
	powerSourceRequested = true
	a := powerSourceApp
	start := a != nil && !powerSourceStarted
	var gen uint64
	if start {
		powerSourceStarted = true
		gen = powerSourceGen
	}
	syncPowerSourceStateLocked()
	powerSourceMu.Unlock()
	if start {
		// Inside App.Setup on the UI thread, seed synchronously so Setup and
		// frame 1 observe the real OS power source immediately.
		owner := a.setupOwner.Load()
		inAppSetup := owner != nil && reactive.CurrentOwner() == owner
		startPowerSource(a, gen, inAppSetup)
	}
}

func startPowerSource(a *App, gen uint64, syncSeed bool) {
	// Start the OS push watcher BEFORE reading the initial power source to
	// eliminate any read-before-subscribe TOCTOU window.
	stop := watchPowerSource(func(next power.Source) {
		ps := fromPlatformPowerSource(next)
		powerSourceMu.Lock()
		if powerSourceGen != gen || powerSourceApp != a {
			powerSourceMu.Unlock()
			return
		}
		if powerSourceHasLast && powerSourceLast == ps {
			powerSourceMu.Unlock()
			return
		}
		powerSourceHasLast = true
		powerSourceLast = ps
		powerSourceMu.Unlock()

		a.postApp(func() {
			powerSourceMu.Lock()
			active := powerSourceGen == gen && powerSourceApp == a
			powerSourceMu.Unlock()
			if !active {
				return
			}
			applyPowerSource(ps)
		})
	})

	powerSourceMu.Lock()
	if powerSourceGen != gen || powerSourceApp != a {
		powerSourceMu.Unlock()
		if stop != nil {
			stop()
		}
		return
	}
	powerSourceStop = stop
	powerSourceMu.Unlock()

	if !hasSyncPowerRead() {
		// Async platforms (such as Linux/BSD UPower over D-Bus) perform
		// AddMatch followed by initial Get(OnBattery) on the persistent watcher
		// connection and deliver the initial source through the watch callback.
		return
	}

	src := fromPlatformPowerSource(readPowerSource())

	powerSourceMu.Lock()
	if powerSourceGen != gen || powerSourceApp != a || powerSourceHasLast {
		// Either stopped or a live push update already landed; do not overwrite
		// a fresher live update with the initial read.
		powerSourceMu.Unlock()
		return
	}
	powerSourceHasLast = true
	powerSourceLast = src
	powerSourceMu.Unlock()

	if syncSeed {
		applyPowerSource(src)
	} else {
		a.postApp(func() {
			powerSourceMu.Lock()
			active := powerSourceGen == gen && powerSourceApp == a
			powerSourceMu.Unlock()
			if !active {
				return
			}
			applyPowerSource(src)
		})
	}
}

func stopPowerSource(a *App) bool {
	powerSourceMu.Lock()
	if powerSourceApp != a {
		powerSourceMu.Unlock()
		return false
	}
	powerSourceGen++
	stop := powerSourceStop
	powerSourceStop = nil
	powerSourceStarted = false
	powerSourceApp = nil
	powerSourceHasLast = false
	powerSourceLast = PowerUnknown
	syncPowerSourceStateLocked()
	powerSourceMu.Unlock()
	if stop != nil {
		stop()
	}
	return true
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

	powerEventMu.Lock()
	st := powerEventApps[a]
	if st == nil {
		st = &appPowerEvents{}
		powerEventApps[a] = st
	}
	if st.closed {
		powerEventMu.Unlock()
		h.active.Store(false)
		return func() {}
	}
	powerEventNext++
	h.id = powerEventNext
	st.handlers = append(st.handlers, h)

	startWatch := st.started && !st.evWatching
	var gen uint64
	if startWatch {
		st.evWatching = true
		st.evGen++
		gen = st.evGen
	}
	powerEventMu.Unlock()

	if startWatch {
		startPowerEvents(a, st, gen)
	}

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			// Mark inactive first so any already-queued delivery skips fn.
			h.active.Store(false)
			var stop func()
			powerEventMu.Lock()
			if cur, ok := powerEventApps[a]; ok && cur == st {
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
			powerEventMu.Unlock()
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

	powerEventMu.Lock()
	if st.closed || !st.evWatching || st.evGen != gen {
		powerEventMu.Unlock()
		if stop != nil {
			stop()
		}
		return
	}
	st.stopEvents = stop
	powerEventMu.Unlock()
}

func deliverPowerEvent(a *App, st *appPowerEvents, gen uint64, ev PowerEvent) {
	powerEventMu.Lock()
	if st.closed || !st.evWatching || st.evGen != gen || len(st.handlers) == 0 {
		powerEventMu.Unlock()
		return
	}
	hs := slices.Clone(st.handlers)
	powerEventMu.Unlock()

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
	powerSourceMu.Lock()
	powerSourceApp = a
	powerSourceGen++
	srcGen := powerSourceGen
	powerSourceHasLast = false
	powerSourceLast = PowerUnknown
	startSrc := powerSourceRequested && !powerSourceStarted
	if startSrc {
		powerSourceStarted = true
	}
	syncPowerSourceStateLocked()
	powerSourceMu.Unlock()
	if startSrc {
		startPowerSource(a, srcGen, true)
	}

	// Start power event watcher if handlers were registered before Run.
	powerEventMu.Lock()
	st := powerEventApps[a]
	if st == nil {
		st = &appPowerEvents{}
		powerEventApps[a] = st
	}
	st.started = true
	startEv := !st.closed && !st.evWatching && len(st.handlers) > 0
	var evGen uint64
	if startEv {
		st.evWatching = true
		st.evGen++
		evGen = st.evGen
	}
	powerEventMu.Unlock()
	if startEv {
		startPowerEvents(a, st, evGen)
	}
}

func onPowerAppClose(a *App) {
	if stopPowerSource(a) {
		applyPowerSource(PowerUnknown)
	}
	stopAppPowerEvents(a)
}

func stopAppPowerEvents(a *App) {
	var stop func()
	powerEventMu.Lock()
	if st, ok := powerEventApps[a]; ok {
		st.closed = true
		st.evWatching = false
		st.evGen++
		for _, h := range st.handlers {
			h.active.Store(false)
		}
		st.handlers = nil
		stop = st.stopEvents
		st.stopEvents = nil
		delete(powerEventApps, a)
	}
	powerEventMu.Unlock()
	if stop != nil {
		stop()
	}
}

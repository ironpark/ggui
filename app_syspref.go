package ggui

import (
	"image/color"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/platform/syspref"
	"github.com/ironpark/ggui/internal/reactive"
)

const (
	sysprefBitRequested uint32 = 1 << iota
	sysprefBitApp
	sysprefBitStarted
)

var (
	systemReducedMotion = State(false)
	systemHighContrast  = State(false)
	systemAccentColor   = State(color.NRGBA{})

	sysprefState     atomic.Uint32
	sysprefMu        sync.Mutex
	sysprefRequested bool
	sysprefStarted   bool
	sysprefApp       *App
	sysprefStop      func()
	sysprefGen       uint64
	sysprefHasSnap   bool
	sysprefLastSnap  syspref.Snapshot

	// Test hooks; default to the platform implementations.
	hasSyncSysprefRead  = syspref.HasSyncRead
	readSysprefSnapshot = syspref.ReadSnapshot
	watchSyspref        = syspref.Watch
)

func init() {
	registerAppBeforeSetupHook(onSysprefAppBeforeSetup)
	registerAppBeforeCloseHook(onSysprefAppClose)
	registerAppClosedHook(onSysprefAppClose)
}

func lookupProbe() (*Probe, bool) {
	if h, ok := LookupHost(); ok {
		p, isProbe := h.(*Probe)
		return p, isProbe
	}
	return nil, false
}

func isUnderProbe() bool {
	_, ok := lookupProbe()
	return ok
}

// SystemReducedMotion follows whether the operating system requests reduced
// motion animations. Before Run and where the platform cannot tell, it is
// false; under a Probe it follows Probe.SetReducedMotion (false by default).
func SystemReducedMotion() Readable[bool] {
	if p, ok := lookupProbe(); ok {
		return p.reducedMotionSignal()
	}
	ensureSysprefRequested()
	return systemReducedMotion
}

// SystemHighContrast follows whether the operating system has high contrast
// mode enabled. Before Run and where the platform cannot tell, it is false;
// under a Probe it follows Probe.SetHighContrast (false by default).
func SystemHighContrast() Readable[bool] {
	if p, ok := lookupProbe(); ok {
		return p.highContrastSignal()
	}
	ensureSysprefRequested()
	return systemHighContrast
}

// SystemAccentColor follows the operating system's accent color. A == 0 means
// the platform accent color is unknown or unavailable (including before Run,
// and under a Probe until Probe.SetAccentColor sets one).
func SystemAccentColor() Readable[color.NRGBA] {
	if p, ok := lookupProbe(); ok {
		return p.accentColorSignal()
	}
	ensureSysprefRequested()
	return systemAccentColor
}

func syncSysprefStateLocked() {
	var bits uint32
	if sysprefRequested {
		bits |= sysprefBitRequested
	}
	if sysprefApp != nil {
		bits |= sysprefBitApp
	}
	if sysprefStarted {
		bits |= sysprefBitStarted
	}
	sysprefState.Store(bits)
}

func ensureSysprefRequested() {
	if s := sysprefState.Load(); s&sysprefBitStarted != 0 || s == sysprefBitRequested {
		return
	}
	sysprefMu.Lock()
	sysprefRequested = true
	a := sysprefApp
	start := a != nil && !sysprefStarted
	var gen uint64
	if start {
		sysprefStarted = true
		gen = sysprefGen
	}
	syncSysprefStateLocked()
	sysprefMu.Unlock()
	if start {
		// Inside App.Setup on the UI thread, seed synchronously so Setup and
		// frame 1 observe the real OS values immediately.
		owner := a.setupOwner.Load()
		inAppSetup := owner != nil && reactive.CurrentOwner() == owner
		startSyspref(a, gen, inAppSetup)
	}
}

func onSysprefAppBeforeSetup(a *App) {
	sysprefMu.Lock()
	sysprefApp = a
	sysprefGen++
	gen := sysprefGen
	sysprefHasSnap = false
	sysprefLastSnap = syspref.Snapshot{}
	start := sysprefRequested && !sysprefStarted
	if start {
		sysprefStarted = true
	}
	syncSysprefStateLocked()
	sysprefMu.Unlock()
	if start {
		startSyspref(a, gen, true)
	}
}

func onSysprefAppClose(a *App) {
	if stopSyspref(a) {
		applySysprefSnapshot(syspref.Snapshot{})
	}
}

func stopSyspref(a *App) bool {
	sysprefMu.Lock()
	if sysprefApp != a {
		sysprefMu.Unlock()
		return false
	}
	sysprefGen++
	stop := sysprefStop
	sysprefStop = nil
	sysprefStarted = false
	sysprefApp = nil
	sysprefHasSnap = false
	sysprefLastSnap = syspref.Snapshot{}
	syncSysprefStateLocked()
	sysprefMu.Unlock()
	if stop != nil {
		stop()
	}
	return true
}

func startSyspref(a *App, gen uint64, syncSeed bool) {
	// Start the OS push watcher BEFORE reading the initial snapshot to prevent
	// a read-before-subscribe TOCTOU window where an OS change could be missed.
	stop := watchSyspref(func(next syspref.Snapshot) {
		sysprefMu.Lock()
		if sysprefGen != gen || sysprefApp != a {
			sysprefMu.Unlock()
			return
		}
		if sysprefHasSnap && sysprefLastSnap == next {
			sysprefMu.Unlock()
			return
		}
		sysprefHasSnap = true
		sysprefLastSnap = next
		sysprefMu.Unlock()

		a.postApp(func() {
			sysprefMu.Lock()
			active := sysprefGen == gen && sysprefApp == a
			sysprefMu.Unlock()
			if !active {
				return
			}
			applySysprefSnapshot(next)
		})
	})

	sysprefMu.Lock()
	if sysprefGen != gen || sysprefApp != a {
		sysprefMu.Unlock()
		if stop != nil {
			stop()
		}
		return
	}
	sysprefStop = stop
	sysprefMu.Unlock()

	if !hasSyncSysprefRead() {
		// Async platforms (such as Linux/BSD D-Bus portal) perform AddMatch
		// followed by initial read on the persistent watcher connection and
		// deliver the initial snapshot through the watch callback above.
		return
	}

	snap := readSysprefSnapshot()

	sysprefMu.Lock()
	if sysprefGen != gen || sysprefApp != a || sysprefHasSnap {
		// Either stopped or a live push update already landed; do not overwrite
		// a fresher live update with the initial read.
		sysprefMu.Unlock()
		return
	}
	sysprefHasSnap = true
	sysprefLastSnap = snap
	sysprefMu.Unlock()

	if syncSeed {
		applySysprefSnapshot(snap)
	} else {
		a.postApp(func() {
			sysprefMu.Lock()
			active := sysprefGen == gen && sysprefApp == a
			sysprefMu.Unlock()
			if !active {
				return
			}
			applySysprefSnapshot(snap)
		})
	}
}

func applySysprefSnapshot(snap syspref.Snapshot) {
	if reactive.Peek(systemReducedMotion) != snap.ReducedMotion {
		reactive.Set(systemReducedMotion, snap.ReducedMotion)
	}
	if reactive.Peek(systemHighContrast) != snap.HighContrast {
		reactive.Set(systemHighContrast, snap.HighContrast)
	}
	if reactive.Peek(systemAccentColor) != snap.AccentColor {
		reactive.Set(systemAccentColor, snap.AccentColor)
	}
}

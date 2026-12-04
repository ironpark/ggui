package ggui

import (
	"image/color"
	"sync"

	"github.com/ironpark/ggui/internal/platform/syspref"
)

var (
	systemReducedMotion = State(false)
	systemHighContrast  = State(false)
	systemAccentColor   = State(color.NRGBA{})

	sysprefMu        sync.Mutex
	sysprefRequested bool
	sysprefStarted   bool
	sysprefApp       *App
	sysprefStop      func()
	sysprefGen       uint64
	sysprefHasSnap   bool
	sysprefLastSnap  syspref.Snapshot

	// Test hooks; default to the platform implementations.
	readSysprefSnapshot = syspref.ReadSnapshot
	watchSyspref        = syspref.Watch
)

func init() {
	registerAppStartedHook(onSysprefAppStarted)
	registerAppBeforeCloseHook(onSysprefAppClose)
	registerAppClosedHook(onSysprefAppClosed)
}

func isUnderProbe() bool {
	if h, ok := LookupHost(); ok {
		_, isProbe := h.(*Probe)
		return isProbe
	}
	return false
}

// SystemReducedMotion follows whether the operating system requests reduced
// motion animations. Before Run, under a Probe, and where the platform cannot
// tell, it is false.
func SystemReducedMotion() Readable[bool] {
	if isUnderProbe() {
		return Const(false)
	}
	ensureSysprefRequested()
	return systemReducedMotion
}

// SystemHighContrast follows whether the operating system has high contrast
// mode enabled. Before Run, under a Probe, and where the platform cannot tell,
// it is false.
func SystemHighContrast() Readable[bool] {
	if isUnderProbe() {
		return Const(false)
	}
	ensureSysprefRequested()
	return systemHighContrast
}

// SystemAccentColor follows the operating system's accent color. A == 0 means
// the platform accent color is unknown or unavailable (including before Run
// and under a Probe).
func SystemAccentColor() Readable[color.NRGBA] {
	if isUnderProbe() {
		return Const(color.NRGBA{})
	}
	ensureSysprefRequested()
	return systemAccentColor
}

func ensureSysprefRequested() {
	sysprefMu.Lock()
	sysprefRequested = true
	a := sysprefApp
	start := a != nil && !sysprefStarted
	var gen uint64
	if start {
		sysprefStarted = true
		gen = sysprefGen
	}
	sysprefMu.Unlock()
	if start {
		startSyspref(a, gen, false)
	}
}

func onSysprefAppStarted(a *App) {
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
	sysprefMu.Unlock()
	if start {
		startSyspref(a, gen, true)
	}
}

func onSysprefAppClose(a *App) {
	stopSyspref(a)
}

func onSysprefAppClosed(a *App) {
	stopped := stopSyspref(a)
	if stopped {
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
	sysprefMu.Unlock()
	if stop != nil {
		stop()
	}
	return true
}

func startSyspref(a *App, gen uint64, syncSeed bool) {
	snap := readSysprefSnapshot()

	sysprefMu.Lock()
	if sysprefGen != gen || sysprefApp != a {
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
}

func applySysprefSnapshot(snap syspref.Snapshot) {
	if Untrack(systemReducedMotion.Get) != snap.ReducedMotion {
		systemReducedMotion.Set(snap.ReducedMotion)
	}
	if Untrack(systemHighContrast.Get) != snap.HighContrast {
		systemHighContrast.Set(snap.HighContrast)
	}
	if Untrack(systemAccentColor.Get) != snap.AccentColor {
		systemAccentColor.Set(snap.AccentColor)
	}
}

package ggui

import (
	"image/color"

	"github.com/ironpark/ggui/internal/platform/syspref"
	"github.com/ironpark/ggui/internal/reactive"
)

var (
	systemReducedMotion = State(false)
	systemHighContrast  = State(false)
	systemAccentColor   = State(color.NRGBA{})

	// Test hooks; default to the platform implementations.
	hasSyncSysprefRead  = syspref.HasSyncRead
	readSysprefSnapshot = syspref.ReadSnapshot
	watchSyspref        = syspref.Watch

	sysprefWatcher = lazySystemWatcher[syspref.Snapshot]{
		hasSyncRead: func() bool { return hasSyncSysprefRead() },
		read:        func() syspref.Snapshot { return readSysprefSnapshot() },
		watch:       func(onChange func(syspref.Snapshot)) func() { return watchSyspref(onChange) },
		apply:       applySysprefSnapshot,
	}
)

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
	sysprefWatcher.ensureRequested()
	return systemReducedMotion
}

// SystemHighContrast follows whether the operating system has high contrast
// mode enabled. Before Run and where the platform cannot tell, it is false;
// under a Probe it follows Probe.SetHighContrast (false by default).
func SystemHighContrast() Readable[bool] {
	if p, ok := lookupProbe(); ok {
		return p.highContrastSignal()
	}
	sysprefWatcher.ensureRequested()
	return systemHighContrast
}

// SystemAccentColor follows the operating system's accent color. A == 0 means
// the platform accent color is unknown or unavailable (including before Run,
// and under a Probe until Probe.SetAccentColor sets one).
func SystemAccentColor() Readable[color.NRGBA] {
	if p, ok := lookupProbe(); ok {
		return p.accentColorSignal()
	}
	sysprefWatcher.ensureRequested()
	return systemAccentColor
}

func onSysprefAppBeforeSetup(a *App) { sysprefWatcher.onAppBeforeSetup(a) }

func onSysprefAppClose(a *App) { sysprefWatcher.onAppClose(a) }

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

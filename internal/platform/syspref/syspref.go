// Package syspref reads and watches OS-level accessibility and theme
// preferences: reduced motion, high contrast, and system accent color.
package syspref

import (
	"image/color"
	"math"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

// Snapshot holds the OS accessibility and theme preference values.
// AccentColor.A == 0 means the platform accent color is unknown or unavailable.
type Snapshot struct {
	ReducedMotion bool
	HighContrast  bool
	AccentColor   color.NRGBA
}

// ReadSnapshot reads the current OS accessibility and theme preferences.
// Unsupported platforms return the zero Snapshot.
func ReadSnapshot() Snapshot {
	return readSnapshot()
}

// HasSyncRead reports whether ReadSnapshot performs a fast in-process
// synchronous read. Platforms whose Watch delivers the initial snapshot
// asynchronously over an already-subscribed persistent connection (such as
// Linux/BSD XDG Desktop Portal over D-Bus) return false so callers can avoid a
// redundant throwaway connection on startup.
func HasSyncRead() bool {
	return hasSyncRead()
}

// Watch subscribes to OS preference change notifications and invokes onChange
// with the updated Snapshot whenever a watched preference may have changed.
// The returned stop function is idempotent and releases all OS resources.
func Watch(onChange func(Snapshot)) func() {
	if onChange == nil {
		return func() {}
	}
	return watch(onChange)
}

// parseWindowsDWMColor decodes a Windows HKCU\Software\Microsoft\Windows\DWM
// AccentColor DWORD in 0xAABBGGRR byte order into an opaque color.NRGBA.
func parseWindowsDWMColor(dword uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8(dword & 0xFF),
		G: uint8((dword >> 8) & 0xFF),
		B: uint8((dword >> 16) & 0xFF),
		A: 255,
	}
}

// unwrapPortalVariant peels one or more dbus.Variant wrappers, normalizing both
// ReadOne's single-wrapped variant and legacy Read's double-wrapped variant.
func unwrapPortalVariant(v any) any {
	for range 4 {
		vv, ok := v.(dbus.Variant)
		if !ok {
			return v
		}
		v = vv.Val
	}
	return v
}

// parsePortalAccentColor parses an XDG Desktop Portal org.freedesktop.appearance
// accent-color value of signature (ddd) (sRGB components in [0, 1]).
// Out-of-range or non-finite components represent "no accent / unset" per the
// portal specification and return transparent zero color.NRGBA{} with ok == true.
func parsePortalAccentColor(v any) (color.NRGBA, bool) {
	fields, ok := unwrapPortalVariant(v).([]any)
	if !ok || len(fields) != 3 {
		return color.NRGBA{}, false
	}
	var rgb [3]float64
	for i := range 3 {
		f, ok := fields[i].(float64)
		if !ok {
			return color.NRGBA{}, false
		}
		rgb[i] = f
	}
	for _, f := range rgb {
		if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
			return color.NRGBA{}, true
		}
	}
	return color.NRGBA{
		R: uint8(math.Round(rgb[0] * 255)),
		G: uint8(math.Round(rgb[1] * 255)),
		B: uint8(math.Round(rgb[2] * 255)),
		A: 255,
	}, true
}

const (
	portalNSAppearance = "org.freedesktop.appearance"
	portalNSGnome      = "org.gnome.desktop.interface"

	portalKeyReducedMotion   = "reduced-motion"
	portalKeyContrast        = "contrast"
	portalKeyAccentColor     = "accent-color"
	portalKeyGnomeAnimations = "enable-animations"
)

// portalState tracks the merged state of XDG Desktop Portal settings so that
// org.freedesktop.appearance/reduced-motion takes precedence over the GNOME
// enable-animations fallback regardless of arrival order.
type portalState struct {
	hasReducedMotion   bool
	reducedMotion      bool
	hasGnomeAnimations bool
	gnomeAnimations    bool
	highContrast       bool
	accentColor        color.NRGBA
}

func (s *portalState) apply(namespace, key string, val any) bool {
	switch namespace {
	case portalNSAppearance:
		switch key {
		case portalKeyReducedMotion:
			if u, ok := unwrapPortalVariant(val).(uint32); ok {
				s.hasReducedMotion = true
				s.reducedMotion = u == 1
				return true
			}
		case portalKeyContrast:
			if u, ok := unwrapPortalVariant(val).(uint32); ok {
				s.highContrast = u == 1
				return true
			}
		case portalKeyAccentColor:
			if c, ok := parsePortalAccentColor(val); ok {
				s.accentColor = c
				return true
			}
		}
	case portalNSGnome:
		if key == portalKeyGnomeAnimations {
			if b, ok := unwrapPortalVariant(val).(bool); ok {
				s.hasGnomeAnimations = true
				s.gnomeAnimations = b
				return true
			}
		}
	}
	return false
}

func (s *portalState) snapshot() Snapshot {
	reduced := false
	if s.hasReducedMotion {
		reduced = s.reducedMotion
	} else if s.hasGnomeAnimations {
		reduced = !s.gnomeAnimations
	}
	return Snapshot{
		ReducedMotion: reduced,
		HighContrast:  s.highContrast,
		AccentColor:   s.accentColor,
	}
}

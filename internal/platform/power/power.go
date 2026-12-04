// Package power reads and watches OS power source status (AC vs battery) and
// system power / screen-lock transitions (suspend, resume, lock, unlock).
package power

import (
	"sync"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

// Source identifies whether the system is running on AC or battery power.
type Source uint8

const (
	Unknown Source = iota
	AC
	Battery
)

// EventKind identifies a system power or session-lock transition.
type EventKind uint8

const (
	Suspend EventKind = iota
	Resume
	LockScreen
	UnlockScreen
)

// Event is a system power or session-lock transition.
type Event struct {
	Kind EventKind
}

// ReadSource returns the system's current power source, or Unknown when
// unavailable or unsupported.
func ReadSource() Source {
	return readSource()
}

// HasSyncRead reports whether ReadSource performs a fast in-process synchronous
// read. Platforms whose WatchSource delivers the initial source asynchronously
// over an already-subscribed persistent connection (such as Linux/BSD UPower
// over D-Bus) return false so callers can avoid a redundant throwaway dial.
func HasSyncRead() bool {
	return hasSyncRead()
}

// WatchSource subscribes to OS power source transitions and calls onSource
// whenever the power source changes. The returned stop function is idempotent.
func WatchSource(onSource func(Source)) func() {
	if onSource == nil {
		return func() {}
	}
	return watchSource(onSource)
}

// WatchEvents subscribes to OS suspend/resume and screen lock/unlock events.
// The returned stop function is idempotent and releases all OS resources.
func WatchEvents(onEvent func(Event)) func() {
	if onEvent == nil {
		return func() {}
	}
	return watchEvents(onEvent)
}

// Windows WM_POWERBROADCAST wParam values.
const (
	pbtAPMSuspend           uintptr = 0x0004
	pbtAPMResumeSuspend     uintptr = 0x0007
	pbtAPMPowerStatusChange uintptr = 0x000A
	pbtAPMResumeAutomatic   uintptr = 0x0012
)

// sourceFromACLineStatus maps Windows SYSTEM_POWER_STATUS.ACLineStatus bytes:
// 0 = offline (Battery), 1 = online (AC), 255/other = Unknown.
func sourceFromACLineStatus(status byte) Source {
	switch status {
	case 0:
		return Battery
	case 1:
		return AC
	default:
		return Unknown
	}
}

// sourceFromIOKitType maps macOS IOPSGetProvidingPowerSourceType strings:
// "AC Power" -> AC, "Battery Power" and "UPS Power" -> Battery, else Unknown.
func sourceFromIOKitType(s string) Source {
	switch s {
	case "AC Power":
		return AC
	case "Battery Power", "UPS Power":
		return Battery
	default:
		return Unknown
	}
}

// winResumeDeduper translates Windows WM_POWERBROADCAST wParam notifications
// into power Events while deduplicating paired PBT_APMRESUMEAUTOMATIC and
// PBT_APMRESUMESUSPEND messages delivered for a single wake cycle.
type winResumeDeduper struct {
	mu          sync.Mutex
	resumedAuto bool
}

func (d *winResumeDeduper) handlePowerBroadcast(wparam uintptr) (Event, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch wparam {
	case pbtAPMSuspend:
		d.resumedAuto = false
		return Event{Kind: Suspend}, true
	case pbtAPMResumeAutomatic:
		d.resumedAuto = true
		return Event{Kind: Resume}, true
	case pbtAPMResumeSuspend:
		if d.resumedAuto {
			d.resumedAuto = false
			return Event{}, false
		}
		return Event{Kind: Resume}, true
	default:
		return Event{}, false
	}
}

// parseLogin1PrepareForSleep decodes an org.freedesktop.login1.Manager
// PrepareForSleep(bool) D-Bus signal.
func parseLogin1PrepareForSleep(m *dbus.Message) (Event, bool) {
	if m == nil || m.Type != dbus.MsgSignal {
		return Event{}, false
	}
	if m.Interface != "org.freedesktop.login1.Manager" || m.Member != "PrepareForSleep" || len(m.Body) < 1 {
		return Event{}, false
	}
	sleeping, ok := m.Body[0].(bool)
	if !ok {
		return Event{}, false
	}
	if sleeping {
		return Event{Kind: Suspend}, true
	}
	return Event{Kind: Resume}, true
}

// parseScreenSaverActiveChanged decodes an org.freedesktop.ScreenSaver
// ActiveChanged(bool) D-Bus signal.
func parseScreenSaverActiveChanged(m *dbus.Message) (Event, bool) {
	if m == nil || m.Type != dbus.MsgSignal {
		return Event{}, false
	}
	if m.Interface != "org.freedesktop.ScreenSaver" || m.Member != "ActiveChanged" || len(m.Body) < 1 {
		return Event{}, false
	}
	active, ok := m.Body[0].(bool)
	if !ok {
		return Event{}, false
	}
	if active {
		return Event{Kind: LockScreen}, true
	}
	return Event{Kind: UnlockScreen}, true
}

// parseLogin1SessionLockedHint decodes an org.freedesktop.DBus.Properties
// PropertiesChanged signal for org.freedesktop.login1.Session's LockedHint.
func parseLogin1SessionLockedHint(m *dbus.Message) (Event, bool) {
	if m == nil || m.Type != dbus.MsgSignal {
		return Event{}, false
	}
	if m.Interface != "org.freedesktop.DBus.Properties" || m.Member != "PropertiesChanged" || len(m.Body) < 2 {
		return Event{}, false
	}
	iface, ok := m.Body[0].(string)
	if !ok || iface != "org.freedesktop.login1.Session" {
		return Event{}, false
	}
	entries, ok := m.Body[1].([]any)
	if !ok {
		return Event{}, false
	}
	for _, item := range entries {
		de, ok := item.(dbus.DictEntry)
		if !ok {
			continue
		}
		if key, ok := de.Key.(string); ok && key == "LockedHint" {
			v := de.Val
			for range 4 {
				vv, ok := v.(dbus.Variant)
				if !ok {
					break
				}
				v = vv.Val
			}
			locked, ok := v.(bool)
			if !ok {
				return Event{}, false
			}
			if locked {
				return Event{Kind: LockScreen}, true
			}
			return Event{Kind: UnlockScreen}, true
		}
	}
	return Event{}, false
}

// lockStateDeduper deduplicates LockScreen / UnlockScreen events arriving from
// multiple OS sources (such as ScreenSaver.ActiveChanged and login1.Session
// LockedHint) so a single lock/unlock transition is emitted once.
type lockStateDeduper struct {
	mu      sync.Mutex
	hasLast bool
	locked  bool
}

func (d *lockStateDeduper) shouldEmit(kind EventKind) bool {
	if kind != LockScreen && kind != UnlockScreen {
		return true
	}
	wantLocked := kind == LockScreen
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.hasLast && d.locked == wantLocked {
		return false
	}
	d.hasLast = true
	d.locked = wantLocked
	return true
}

// parseUPowerOnBattery decodes a UPower OnBattery boolean (plain or Variant).
func parseUPowerOnBattery(v any) (Source, bool) {
	for range 4 {
		vv, ok := v.(dbus.Variant)
		if !ok {
			break
		}
		v = vv.Val
	}
	onBattery, ok := v.(bool)
	if !ok {
		return Unknown, false
	}
	if onBattery {
		return Battery, true
	}
	return AC, true
}

// parseUPowerPropertiesChanged extracts the OnBattery transition from an
// org.freedesktop.DBus.Properties.PropertiesChanged signal for UPower.
func parseUPowerPropertiesChanged(m *dbus.Message) (Source, bool) {
	if m == nil || m.Type != dbus.MsgSignal {
		return Unknown, false
	}
	if m.Interface != "org.freedesktop.DBus.Properties" || m.Member != "PropertiesChanged" || len(m.Body) < 2 {
		return Unknown, false
	}
	iface, ok := m.Body[0].(string)
	if !ok || iface != "org.freedesktop.UPower" {
		return Unknown, false
	}
	entries, ok := m.Body[1].([]any)
	if !ok {
		return Unknown, false
	}
	for _, item := range entries {
		de, ok := item.(dbus.DictEntry)
		if !ok {
			continue
		}
		if key, ok := de.Key.(string); ok && key == "OnBattery" {
			return parseUPowerOnBattery(de.Val)
		}
	}
	return Unknown, false
}

package power

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui/internal/platform/dbus"
)

func TestSourceFromACLineStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status byte
		want   Source
	}{
		{0, Battery},
		{1, AC},
		{255, Unknown},
		{2, Unknown},
	}
	for _, tc := range cases {
		if got := sourceFromACLineStatus(tc.status); got != tc.want {
			t.Errorf("sourceFromACLineStatus(%d) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestSourceFromIOKitType(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want Source
	}{
		{"AC Power", AC},
		{"Battery Power", Battery},
		{"UPS Power", Battery},
		{"", Unknown},
		{"Solar Power", Unknown},
	}
	for _, tc := range cases {
		if got := sourceFromIOKitType(tc.in); got != tc.want {
			t.Errorf("sourceFromIOKitType(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestWindowsResumeDeduplication(t *testing.T) {
	t.Parallel()

	var d winResumeDeduper
	var got []EventKind
	feed := func(wparam uintptr) {
		if ev, ok := d.handlePowerBroadcast(wparam); ok {
			got = append(got, ev.Kind)
		}
	}

	// Normal Windows cycle: Suspend -> ResumeAutomatic -> ResumeSuspend (deduped).
	feed(pbtAPMSuspend)
	feed(pbtAPMResumeAutomatic)
	feed(pbtAPMResumeSuspend)

	// Second cycle repeats cleanly.
	feed(pbtAPMSuspend)
	feed(pbtAPMResumeAutomatic)
	feed(pbtAPMResumeSuspend)

	// Unpaired PBT_APMRESUMESUSPEND (without preceding PBT_APMRESUMEAUTOMATIC) still emits Resume.
	feed(pbtAPMSuspend)
	feed(pbtAPMResumeSuspend)

	// Unrelated power status broadcast does not emit a power Event.
	feed(pbtAPMPowerStatusChange)

	want := []EventKind{Suspend, Resume, Suspend, Resume, Suspend, Resume}
	if !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestDBusPowerMessageParsers(t *testing.T) {
	t.Parallel()

	if ev, ok := parseLogin1PrepareForSleep(&dbus.Message{
		Type:      dbus.MsgSignal,
		Interface: "org.freedesktop.login1.Manager",
		Member:    "PrepareForSleep",
		Body:      []any{true},
	}); !ok || ev.Kind != Suspend {
		t.Fatalf("PrepareForSleep(true) = (%+v, %v), want Suspend", ev, ok)
	}

	if ev, ok := parseLogin1PrepareForSleep(&dbus.Message{
		Type:      dbus.MsgSignal,
		Interface: "org.freedesktop.login1.Manager",
		Member:    "PrepareForSleep",
		Body:      []any{false},
	}); !ok || ev.Kind != Resume {
		t.Fatalf("PrepareForSleep(false) = (%+v, %v), want Resume", ev, ok)
	}

	if ev, ok := parseScreenSaverActiveChanged(&dbus.Message{
		Type:      dbus.MsgSignal,
		Interface: "org.freedesktop.ScreenSaver",
		Member:    "ActiveChanged",
		Body:      []any{true},
	}); !ok || ev.Kind != LockScreen {
		t.Fatalf("ActiveChanged(true) = (%+v, %v), want LockScreen", ev, ok)
	}

	if ev, ok := parseScreenSaverActiveChanged(&dbus.Message{
		Type:      dbus.MsgSignal,
		Interface: "org.freedesktop.ScreenSaver",
		Member:    "ActiveChanged",
		Body:      []any{false},
	}); !ok || ev.Kind != UnlockScreen {
		t.Fatalf("ActiveChanged(false) = (%+v, %v), want UnlockScreen", ev, ok)
	}

	if src, ok := parseUPowerOnBattery(dbus.Variant{Sig: "b", Val: true}); !ok || src != Battery {
		t.Fatalf("OnBattery(true) = (%v, %v), want Battery", src, ok)
	}
	if src, ok := parseUPowerOnBattery(dbus.Variant{Sig: "b", Val: false}); !ok || src != AC {
		t.Fatalf("OnBattery(false) = (%v, %v), want AC", src, ok)
	}

	propsMsg := &dbus.Message{
		Type:      dbus.MsgSignal,
		Interface: "org.freedesktop.DBus.Properties",
		Member:    "PropertiesChanged",
		Body: []any{
			"org.freedesktop.UPower",
			[]any{
				dbus.DictEntry{Key: "DaemonVersion", Val: dbus.Variant{Sig: "s", Val: "1.90"}},
				dbus.DictEntry{Key: "OnBattery", Val: dbus.Variant{Sig: "b", Val: true}},
			},
			[]any{},
		},
	}
	if src, ok := parseUPowerPropertiesChanged(propsMsg); !ok || src != Battery {
		t.Fatalf("PropertiesChanged(OnBattery=true) = (%v, %v), want Battery", src, ok)
	}

	lockMsg := &dbus.Message{
		Type:      dbus.MsgSignal,
		Path:      "/org/freedesktop/login1/session/_32",
		Interface: "org.freedesktop.DBus.Properties",
		Member:    "PropertiesChanged",
		Body: []any{
			"org.freedesktop.login1.Session",
			[]any{
				dbus.DictEntry{Key: "LockedHint", Val: dbus.Variant{Sig: "b", Val: true}},
			},
			[]any{},
		},
	}
	if ev, ok := parseLogin1SessionLockedHint(lockMsg); !ok || ev.Kind != LockScreen {
		t.Fatalf("LockedHint(true) = (%+v, %v), want LockScreen", ev, ok)
	}

	unlockMsg := &dbus.Message{
		Type:      dbus.MsgSignal,
		Path:      "/org/freedesktop/login1/session/_32",
		Interface: "org.freedesktop.DBus.Properties",
		Member:    "PropertiesChanged",
		Body: []any{
			"org.freedesktop.login1.Session",
			[]any{
				dbus.DictEntry{Key: "LockedHint", Val: dbus.Variant{Sig: "b", Val: false}},
			},
			[]any{},
		},
	}
	if ev, ok := parseLogin1SessionLockedHint(unlockMsg); !ok || ev.Kind != UnlockScreen {
		t.Fatalf("LockedHint(false) = (%+v, %v), want UnlockScreen", ev, ok)
	}
}

func TestLockStateDeduplication(t *testing.T) {
	t.Parallel()

	var d lockStateDeduper
	var got []EventKind
	feed := func(k EventKind) {
		if d.shouldEmit(k) {
			got = append(got, k)
		}
	}

	// Paired ScreenSaver.ActiveChanged(true) + login1.Session LockedHint(true).
	feed(LockScreen)
	feed(LockScreen)
	// Non-lock events pass through unaffected.
	feed(Suspend)
	feed(Resume)
	// Paired UnlockScreen from both sources.
	feed(UnlockScreen)
	feed(UnlockScreen)
	// Subsequent lock/unlock cycle emits again.
	feed(LockScreen)
	feed(UnlockScreen)

	want := []EventKind{LockScreen, Suspend, Resume, UnlockScreen, LockScreen, UnlockScreen}
	if !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestReadSourceAndWatchSmoke(t *testing.T) {
	// Real OS smoke test: on macOS this exercises IOKit power source reading,
	// IOPSNotificationCreateRunLoopSource start/stop, and Workspace/Distributed
	// notification observer registration & teardown.
	src := ReadSource()
	if src != Unknown && src != AC && src != Battery {
		t.Fatalf("ReadSource() returned invalid value: %d", src)
	}

	stopSrc := WatchSource(func(Source) {})
	stopSrc()
	stopSrc() // idempotent

	stopEv := WatchEvents(func(Event) {})
	stopEv()
	stopEv() // idempotent
}

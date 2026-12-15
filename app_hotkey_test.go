package ggui

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ironpark/ggui/internal/platform/hotkey"
	"github.com/ironpark/ggui/platform"
)

type fakeHotkeyHandle struct {
	removed atomic.Int32
	onRem   func()
}

func (f *fakeHotkeyHandle) Remove() {
	if f.removed.Add(1) == 1 && f.onRem != nil {
		f.onRem()
	}
}

type fakeHotkeyBackend struct {
	mu      sync.Mutex
	active  map[hotkey.Spec]func()
	handles map[hotkey.Spec]*fakeHotkeyHandle
}

func installFakeHotkeyBackend(t *testing.T) *fakeHotkeyBackend {
	t.Helper()
	fb := &fakeHotkeyBackend{
		active:  map[hotkey.Spec]func(){},
		handles: map[hotkey.Spec]*fakeHotkeyHandle{},
	}
	prevReg := registerGlobalHotkey
	prevSup := globalHotkeySupported
	globalHotkeySupported = func() bool { return true }
	registerGlobalHotkey = func(spec hotkey.Spec, fn func()) (hotkey.Handle, error) {
		fb.mu.Lock()
		defer fb.mu.Unlock()
		if _, exists := fb.active[spec]; exists {
			return nil, hotkey.ErrConflict
		}
		fb.active[spec] = fn
		h := &fakeHotkeyHandle{
			onRem: func() {
				fb.mu.Lock()
				delete(fb.active, spec)
				delete(fb.handles, spec)
				fb.mu.Unlock()
			},
		}
		fb.handles[spec] = h
		return h, nil
	}
	t.Cleanup(func() {
		registerGlobalHotkey = prevReg
		globalHotkeySupported = prevSup
	})
	return fb
}

func (fb *fakeHotkeyBackend) trigger(spec hotkey.Spec) {
	fb.mu.Lock()
	fn := fb.active[spec]
	fb.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (fb *fakeHotkeyBackend) count() int {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	return len(fb.active)
}

func TestGlobalShortcutPreRunAndPostClose(t *testing.T) {
	_ = installFakeHotkeyBackend(t)

	a := New(Config{Title: "hotkey-test"}, func() Widget { return Empty() })

	// Before Run / beforeSetupHook: must return platform.ErrNotRunning.
	if h, err := a.GlobalShortcut("cmd+shift+k", func() {}); !errors.Is(err, platform.ErrNotRunning) || h != nil {
		t.Fatalf("pre-Run GlobalShortcut = (%v, %v), want (nil, ErrNotRunning)", h, err)
	}

	// Simulate StartEvent beforeSetupHook -> ready.
	runAppHooks(&appBeforeSetupHooks, a)
	h, err := a.GlobalShortcut("cmd+shift+k", func() {})
	if err != nil || h == nil {
		t.Fatalf("ready GlobalShortcut = (%v, %v), want handle", h, err)
	}
	if h.Chord().Key != KeyK {
		t.Fatalf("Chord().Key = %v, want KeyK", h.Chord().Key)
	}

	// Simulate beforeCloseHook + closedHook -> removes all handles and rejects new registrations.
	runAppHooks(&appBeforeCloseHooks, a)
	runAppHooks(&appClosedHooks, a)

	if h2, err := a.GlobalShortcut("f12", func() {}); !errors.Is(err, platform.ErrNotRunning) || h2 != nil {
		t.Fatalf("post-Close GlobalShortcut = (%v, %v), want (nil, ErrNotRunning)", h2, err)
	}
}

func TestGlobalShortcutValidationAndConflict(t *testing.T) {
	fb := installFakeHotkeyBackend(t)

	a := New(Config{Title: "hotkey-validate"}, func() Widget { return Empty() })
	runAppHooks(&appBeforeSetupHooks, a)
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	// Reject nil callback.
	if _, err := a.GlobalShortcut("cmd+shift+k", nil); err == nil {
		t.Fatal("expected error for nil callback")
	}

	// Reject invalid chord syntax.
	if _, err := a.GlobalShortcut("not+a+real+key", func() {}); err == nil {
		t.Fatal("expected error for invalid chord")
	}

	// Reject unmodified printable keys (and Shift-only printable keys).
	for _, bad := range []string{"k", "shift+k", "space", "1", "enter", "escape"} {
		if _, err := a.GlobalShortcut(bad, func() {}); err == nil {
			t.Errorf("GlobalShortcut(%q) succeeded, want rejection", bad)
		}
	}

	// Allow modified chords and bare function/special keys.
	h1, err := a.GlobalShortcut("cmd+shift+k", func() {})
	if err != nil {
		t.Fatalf("GlobalShortcut(cmd+shift+k): %v", err)
	}
	h2, err := a.GlobalShortcut("f12", func() {})
	if err != nil {
		t.Fatalf("GlobalShortcut(f12): %v", err)
	}

	// Duplicate registration maps hotkey.ErrConflict -> ErrGlobalShortcutConflict.
	if _, err := a.GlobalShortcut("cmd+shift+k", func() {}); !errors.Is(err, ErrGlobalShortcutConflict) {
		t.Fatalf("duplicate GlobalShortcut err = %v, want ErrGlobalShortcutConflict", err)
	}

	// Remove() is idempotent and thread-safe.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h1.Remove()
		}()
	}
	wg.Wait()
	h2.Remove()
	h2.Remove()

	if fb.count() != 0 {
		t.Fatalf("active native hotkeys = %d, want 0", fb.count())
	}
}

func TestGlobalShortcutDeliveryAndSkipAfterRemove(t *testing.T) {
	fb := installFakeHotkeyBackend(t)

	a := New(Config{Title: "hotkey-deliver"}, func() Widget { return Empty() })
	runAppHooks(&appBeforeSetupHooks, a)
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	var calls int
	h, err := a.GlobalShortcut("cmd+shift+k", func() {
		calls++
	})
	if err != nil {
		t.Fatalf("GlobalShortcut: %v", err)
	}

	c := MustChord("cmd+shift+k")
	spec := hotkey.Spec{Key: c.Key, Mods: c.held()}

	// Trigger and drain UI queue -> callback runs once.
	fb.trigger(spec)
	a.runAppPosted()
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}

	// Trigger, then Remove() BEFORE UI thread drains -> callback must be skipped.
	fb.trigger(spec)
	h.Remove()
	a.runAppPosted()
	if calls != 1 {
		t.Fatalf("calls after Remove before drain = %d, want 1", calls)
	}
}

func TestGlobalShortcutReactiveCleanup(t *testing.T) {
	fb := installFakeHotkeyBackend(t)

	a := New(Config{Title: "hotkey-owner"}, func() Widget { return Empty() })
	runAppHooks(&appBeforeSetupHooks, a)
	t.Cleanup(func() {
		runAppHooks(&appBeforeCloseHooks, a)
		runAppHooks(&appClosedHooks, a)
	})

	dispose := a.runtime().Root(func() {
		if _, err := a.GlobalShortcut("f10", func() {}); err != nil {
			t.Fatalf("GlobalShortcut inside Root: %v", err)
		}
	})
	if fb.count() != 1 {
		t.Fatalf("active native hotkeys = %d, want 1", fb.count())
	}
	dispose()
	if fb.count() != 0 {
		t.Fatalf("active native hotkeys after owner dispose = %d, want 0", fb.count())
	}
}

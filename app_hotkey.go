package ggui

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/platform/hotkey"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

// ErrGlobalShortcutConflict is returned by App.GlobalShortcut when the
// requested shortcut is already registered by this app or another application.
var ErrGlobalShortcutConflict = errors.New("ggui: global shortcut is already registered")

// Test seams for injecting a fake platform backend in unit tests.
var (
	globalHotkeySupported = hotkey.Supported
	registerGlobalHotkey  = hotkey.Register
)

// GlobalShortcutHandle represents an active OS-level global shortcut
// registration returned by App.GlobalShortcut.
type GlobalShortcutHandle struct {
	chord   Chord
	removed atomic.Bool
	once    sync.Once
	native  hotkey.Handle
	state   *appHotkeyState
}

// Remove unregisters the global shortcut. It is idempotent and safe to call
// from any goroutine.
func (h *GlobalShortcutHandle) Remove() {
	if h == nil {
		return
	}
	h.removed.Store(true)
	h.once.Do(func() {
		if h.state != nil {
			h.state.detach(h)
		}
		if h.native != nil {
			h.native.Remove()
		}
	})
}

// Chord returns the chord this global shortcut listens for.
func (h *GlobalShortcutHandle) Chord() Chord {
	if h == nil {
		return Chord{}
	}
	return h.chord
}

type appHotkeyState struct {
	mu      sync.Mutex
	ready   bool
	closed  bool
	handles map[*GlobalShortcutHandle]struct{}
}

func (s *appHotkeyState) add(h *GlobalShortcutHandle) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ready || s.closed {
		return false
	}
	if s.handles == nil {
		s.handles = map[*GlobalShortcutHandle]struct{}{}
	}
	s.handles[h] = struct{}{}
	return true
}

func (s *appHotkeyState) detach(h *GlobalShortcutHandle) {
	s.mu.Lock()
	delete(s.handles, h)
	s.mu.Unlock()
}

func (s *appHotkeyState) closeAndDrain() []*GlobalShortcutHandle {
	s.mu.Lock()
	s.ready = false
	s.closed = true
	if len(s.handles) == 0 {
		s.mu.Unlock()
		return nil
	}
	out := make([]*GlobalShortcutHandle, 0, len(s.handles))
	for h := range s.handles {
		out = append(out, h)
	}
	clear(s.handles)
	s.mu.Unlock()
	return out
}

var (
	appHotkeysMu sync.Mutex
	appHotkeys   = map[*App]*appHotkeyState{}
)

func getAppHotkeyState(a *App, create bool) *appHotkeyState {
	appHotkeysMu.Lock()
	defer appHotkeysMu.Unlock()
	st := appHotkeys[a]
	if st == nil && create {
		st = &appHotkeyState{}
		appHotkeys[a] = st
	}
	return st
}

func cleanupAppHotkeys(a *App, deleteEntry bool) {
	appHotkeysMu.Lock()
	st := appHotkeys[a]
	if deleteEntry {
		delete(appHotkeys, a)
	}
	appHotkeysMu.Unlock()
	if st == nil {
		return
	}
	for _, h := range st.closeAndDrain() {
		h.Remove()
	}
}

func init() {
	registerAppBeforeSetupHook(func(a *App) {
		st := getAppHotkeyState(a, true)
		st.mu.Lock()
		if !st.closed {
			st.ready = true
		}
		st.mu.Unlock()
	})
	registerAppBeforeCloseHook(func(a *App) {
		cleanupAppHotkeys(a, false)
	})
	registerAppClosedHook(func(a *App) {
		cleanupAppHotkeys(a, true)
	})
}

// GlobalShortcutSupported reports whether the current OS and desktop session
// support system-wide global keyboard shortcuts.
func GlobalShortcutSupported() bool {
	return globalHotkeySupported()
}

// GlobalShortcut registers a system-wide keyboard shortcut that fires even when
// the app is not focused. fn is invoked on the UI thread.
//
// GlobalShortcut may be called from App.Setup and any time afterward while the
// app is running; before App.Run starts or after App.Close it returns
// platform.ErrNotRunning. When called inside a reactive owner, the shortcut is
// automatically removed when that owner is disposed.
func (a *App) GlobalShortcut(chord string, fn func()) (*GlobalShortcutHandle, error) {
	if a == nil || a.quit.Load() {
		return nil, platform.ErrNotRunning
	}
	st := getAppHotkeyState(a, false)
	if st == nil {
		return nil, platform.ErrNotRunning
	}
	st.mu.Lock()
	ready := st.ready && !st.closed
	st.mu.Unlock()
	if !ready {
		return nil, platform.ErrNotRunning
	}
	if fn == nil {
		return nil, errors.New("ggui: GlobalShortcut requires a non-nil callback")
	}
	c, err := ParseChord(chord)
	if err != nil {
		return nil, err
	}
	if err := validateGlobalShortcutChord(c); err != nil {
		return nil, err
	}

	spec := hotkey.Spec{
		Key:  c.Key,
		Mods: c.held(),
	}
	h := &GlobalShortcutHandle{
		chord: c,
		state: st,
	}
	nativeHandle, err := registerGlobalHotkey(spec, func() {
		if h.removed.Load() {
			return
		}
		a.postHandler(func() {
			if h.removed.Load() {
				return
			}
			fn()
		})
	})
	if err != nil {
		if errors.Is(err, hotkey.ErrConflict) {
			return nil, ErrGlobalShortcutConflict
		}
		return nil, err
	}
	h.native = nativeHandle
	if !st.add(h) {
		h.Remove()
		return nil, platform.ErrNotRunning
	}
	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(h.Remove)
	}
	return h, nil
}

func validateGlobalShortcutChord(c Chord) error {
	if isModifierOnlyKey(c.Key) {
		return fmt.Errorf("ggui: global shortcut %q cannot bind a modifier key alone", c.String())
	}
	if !c.Modified() && !isGlobalShortcutBareKey(c.Key) {
		return fmt.Errorf("ggui: global shortcut %q requires a modifier or function/special key", c.String())
	}
	return nil
}

func isModifierOnlyKey(k KeyboardKey) bool {
	switch k {
	case KeyShift, KeyShiftLeft, KeyShiftRight,
		KeyControl, KeyControlLeft, KeyControlRight,
		KeyAlt, KeyAltLeft, KeyAltRight,
		KeyMeta, KeyMetaLeft, KeyMetaRight,
		KeyCapsLock, KeyNumLock, KeyScrollLock:
		return true
	}
	return false
}

func isGlobalShortcutBareKey(k KeyboardKey) bool {
	switch k {
	case KeyF1, KeyF2, KeyF3, KeyF4, KeyF5, KeyF6,
		KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12,
		KeyF13, KeyF14, KeyF15, KeyF16, KeyF17, KeyF18,
		KeyF19, KeyF20, KeyF21, KeyF22, KeyF23, KeyF24,
		KeyPrintScreen, KeyPause, KeyInsert, KeyContextMenu:
		return true
	}
	return false
}

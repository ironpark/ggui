package ggui

import (
	"fmt"
	"sync"

	"github.com/ironpark/ggui/internal/platform/taskbar"
	"github.com/ironpark/ggwd/native"
)

// ProgressState describes the visual state of a window's dock or taskbar
// progress indicator.
type ProgressState uint8

const (
	// ProgressNone hides the progress indicator.
	ProgressNone ProgressState = iota
	// ProgressNormal shows a standard determinate progress bar in [0, 1].
	ProgressNormal
	// ProgressIndeterminate shows an indeterminate busy progress indicator.
	ProgressIndeterminate
	// ProgressPaused shows a paused progress bar (amber/yellow where supported).
	ProgressPaused
	// ProgressError shows an errored progress bar (red where supported).
	ProgressError
)

// String returns a human-readable name for s.
func (s ProgressState) String() string {
	switch s {
	case ProgressNone:
		return "None"
	case ProgressNormal:
		return "Normal"
	case ProgressIndeterminate:
		return "Indeterminate"
	case ProgressPaused:
		return "Paused"
	case ProgressError:
		return "Error"
	default:
		return fmt.Sprintf("ProgressState(%d)", s)
	}
}

// Test seams for injecting fake taskbar calls in unit tests.
var (
	taskbarSetAppID          = taskbar.SetAppID
	taskbarSetBadge          = taskbar.SetBadge
	taskbarSetSharedProgress = taskbar.SetSharedProgress
	taskbarSetWindowProgress = taskbar.SetWindowProgress
	taskbarWindowOpened      = taskbar.WindowOpened
	taskbarWindowClosed      = taskbar.WindowClosed
)

type windowProgressEntry struct {
	state ProgressState
	value float64
	seq   uint64
}

type appBadgeState struct {
	mu       sync.Mutex
	applyMu  sync.Mutex // serializes platform deliveries so the newest state always wins
	started  bool
	closed   bool
	badge    string
	badgeSet bool

	seq      uint64
	windows  map[*Window]windowProgressEntry
	lastAgg  windowProgressEntry
	aggValid bool
}

func (s *appBadgeState) aggregateLocked() (ProgressState, float64) {
	var best windowProgressEntry
	for _, entry := range s.windows {
		if entry.state == ProgressNone {
			continue
		}
		if entry.seq > best.seq {
			best = entry
		}
	}
	if best.seq == 0 {
		return ProgressNone, 0
	}
	return best.state, best.value
}

func (s *appBadgeState) flushSharedProgressLocked(force bool) {
	s.mu.Lock()
	if !s.started || s.closed {
		s.mu.Unlock()
		return
	}
	st, val := s.aggregateLocked()
	changed := force || !s.aggValid || s.lastAgg.state != st || s.lastAgg.value != val
	if changed {
		s.lastAgg = windowProgressEntry{state: st, value: val}
		s.aggValid = true
	}
	s.mu.Unlock()

	if changed {
		taskbarSetSharedProgress(toTaskbarProgress(st), val)
	}
}

func (s *appBadgeState) flushSharedProgress(force bool) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	s.flushSharedProgressLocked(force)
}

func (s *appBadgeState) flushWindowProgress(w *Window) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	s.mu.Lock()
	if !s.started || s.closed || w.releasing.Load() || w.Closed() {
		s.mu.Unlock()
		return
	}
	entry, ok := s.windows[w]
	s.mu.Unlock()
	nw := w.window.Load()
	if nw == nil {
		return
	}
	hwnd := native.Handle(nw)
	if hwnd == 0 {
		return
	}
	if !ok {
		entry = windowProgressEntry{state: ProgressNone, value: 0}
	}
	taskbarSetWindowProgress(hwnd, toTaskbarProgress(entry.state), entry.value)
}

func (s *appBadgeState) flushBadge() {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	s.mu.Lock()
	if !s.started || s.closed || !s.badgeSet {
		s.mu.Unlock()
		return
	}
	label := s.badge
	s.mu.Unlock()

	taskbarSetBadge(label)
}

var (
	appBadgesMu sync.Mutex
	appBadges   = map[*App]*appBadgeState{}
)

func getAppBadgeState(a *App, create bool) *appBadgeState {
	appBadgesMu.Lock()
	defer appBadgesMu.Unlock()
	st := appBadges[a]
	if st == nil && create {
		st = &appBadgeState{
			windows: map[*Window]windowProgressEntry{},
		}
		appBadges[a] = st
	}
	return st
}

func toTaskbarProgress(s ProgressState) taskbar.ProgressState {
	switch s {
	case ProgressNormal:
		return taskbar.ProgressNormal
	case ProgressIndeterminate:
		return taskbar.ProgressIndeterminate
	case ProgressPaused:
		return taskbar.ProgressPaused
	case ProgressError:
		return taskbar.ProgressError
	default:
		return taskbar.ProgressNone
	}
}

func normalizeProgressState(s ProgressState) ProgressState {
	if s > ProgressError {
		return ProgressNone
	}
	return s
}

func init() {
	registerAppBeforeSetupHook(func(a *App) {
		taskbarSetAppID(AppID())
		st := getAppBadgeState(a, true)
		st.mu.Lock()
		if !st.closed {
			st.started = true
		}
		hasBadge := st.badgeSet
		aggState, _ := st.aggregateLocked()
		st.mu.Unlock()

		if hasBadge {
			st.flushBadge()
		}
		if aggState != ProgressNone {
			st.flushSharedProgress(true)
		}
	})

	registerAppStartedHook(func(a *App) {
		taskbarSetAppID(AppID())
		st := getAppBadgeState(a, false)
		if st == nil {
			return
		}
		st.mu.Lock()
		hasBadge := st.badgeSet
		aggState, _ := st.aggregateLocked()
		st.mu.Unlock()
		if hasBadge {
			st.flushBadge()
		}
		if aggState != ProgressNone {
			st.flushSharedProgress(false)
		}
	})

	registerWindowOpenedHook(func(w *Window) {
		if w == nil || w.app == nil {
			return
		}
		nw := w.window.Load()
		if nw == nil {
			return
		}
		hwnd := native.Handle(nw)
		if hwnd == 0 {
			return
		}
		var entry windowProgressEntry
		if st := getAppBadgeState(w.app, false); st != nil {
			st.mu.Lock()
			entry = st.windows[w]
			st.mu.Unlock()
		}
		taskbarWindowOpened(hwnd, toTaskbarProgress(entry.state), entry.value)
	})

	registerWindowReleasingHook(func(w *Window) {
		if w == nil || w.app == nil {
			return
		}
		var hwnd uintptr
		if nw := w.window.Load(); nw != nil {
			hwnd = native.Handle(nw)
		}
		st := getAppBadgeState(w.app, false)
		if st == nil {
			if hwnd != 0 {
				taskbarWindowClosed(hwnd)
			}
			return
		}
		st.applyMu.Lock()
		defer st.applyMu.Unlock()

		st.mu.Lock()
		_, existed := st.windows[w]
		delete(st.windows, w)
		started := st.started && !st.closed
		st.mu.Unlock()

		if hwnd != 0 {
			taskbarWindowClosed(hwnd)
		}
		if existed && started {
			st.flushSharedProgressLocked(false)
		}
	})

	registerAppBeforeCloseHook(func(a *App) {
		clearAppBadgeState(a, false)
	})

	registerAppClosedHook(func(a *App) {
		clearAppBadgeState(a, true)
	})
}

func clearAppBadgeState(a *App, deleteEntry bool) {
	appBadgesMu.Lock()
	st := appBadges[a]
	if deleteEntry {
		delete(appBadges, a)
	}
	appBadgesMu.Unlock()
	if st == nil {
		return
	}

	st.applyMu.Lock()
	defer st.applyMu.Unlock()

	st.mu.Lock()
	hadProgress := st.started && !st.closed && st.aggValid && st.lastAgg.state != ProgressNone
	hadBadge := st.started && !st.closed && st.badgeSet && st.badge != ""
	st.started = false
	st.closed = true
	clear(st.windows)
	st.lastAgg = windowProgressEntry{}
	st.aggValid = false
	st.mu.Unlock()

	if hadProgress {
		taskbarSetSharedProgress(taskbar.ProgressNone, 0)
	}
	if hadBadge {
		taskbarSetBadge("")
	}
}

// SetBadge sets the app's dock or taskbar badge label (for example "3" or
// "99+"). Passing "" clears the badge. Safe to call from any goroutine and
// before Run.
func (a *App) SetBadge(label string) {
	if a == nil || a.quit.Load() {
		return
	}
	st := getAppBadgeState(a, true)
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return
	}
	st.badge = label
	st.badgeSet = true
	started := st.started
	st.mu.Unlock()

	if started {
		st.flushBadge()
	}
}

// SetProgress sets this window's taskbar or dock progress indicator.
// value is normalized (NaN -> 0) and clamped to [0, 1]. Safe to call from any
// goroutine and before Run.
//
// On platforms with a single shared app tile (macOS Dock, Linux LauncherEntry),
// the most recently updated window with a non-ProgressNone state is shown; when
// that window clears its progress or closes, the tile falls back to the next
// most recently updated active window.
func (w *Window) SetProgress(state ProgressState, value float64) {
	if w == nil || w.app == nil || w.app.quit.Load() {
		return
	}
	state = normalizeProgressState(state)
	value = taskbar.NormalizeProgress(value)
	if state == ProgressNone {
		value = 0
	}

	// Ignore non-clearing updates once the window starts releasing or has closed
	// so a concurrent goroutine cannot revive a closing window in st.windows.
	if (w.releasing.Load() || w.Closed()) && state != ProgressNone {
		return
	}

	st := getAppBadgeState(w.app, true)
	st.mu.Lock()
	if st.closed || ((w.releasing.Load() || w.Closed()) && state != ProgressNone) {
		st.mu.Unlock()
		return
	}
	if state == ProgressNone {
		delete(st.windows, w)
	} else {
		st.seq++
		st.windows[w] = windowProgressEntry{
			state: state,
			value: value,
			seq:   st.seq,
		}
	}
	started := st.started
	st.mu.Unlock()

	if started {
		st.flushSharedProgress(false)
		st.flushWindowProgress(w)
	}
}

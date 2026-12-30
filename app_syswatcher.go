package ggui

import (
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/reactive"
)

const (
	watcherBitRequested uint32 = 1 << iota
	watcherBitApp
	watcherBitStarted
)

// lazySystemWatcher manages a lazily started OS push watcher and optional
// synchronous initial read for process-global system reactive signals (system
// preferences, power source). It stays inert until both an accessor has been
// requested and an App is attached, starts the watcher before reading the
// initial snapshot to eliminate read-before-subscribe TOCTOU windows,
// deduplicates unchanged values, and guards posted updates by generation and
// App identity.
type lazySystemWatcher[T comparable] struct {
	state     atomic.Uint32
	mu        sync.Mutex
	requested bool
	started   bool
	app       *App
	stop      func()
	gen       uint64
	hasLast   bool
	last      T

	hasSyncRead func() bool
	read        func() T
	watch       func(func(T)) func()
	apply       func(T)
}

func (w *lazySystemWatcher[T]) syncStateLocked() {
	var bits uint32
	if w.requested {
		bits |= watcherBitRequested
	}
	if w.app != nil {
		bits |= watcherBitApp
	}
	if w.started {
		bits |= watcherBitStarted
	}
	w.state.Store(bits)
}

func (w *lazySystemWatcher[T]) ensureRequested() {
	if s := w.state.Load(); s&watcherBitStarted != 0 || s == watcherBitRequested {
		return
	}
	w.mu.Lock()
	w.requested = true
	a := w.app
	start := a != nil && !w.started
	var gen uint64
	if start {
		w.started = true
		gen = w.gen
	}
	w.syncStateLocked()
	w.mu.Unlock()
	if start {
		// Inside App.Setup on the UI thread, seed synchronously so Setup and
		// frame 1 observe the real OS values immediately.
		owner := a.setupOwner.Load()
		inAppSetup := owner != nil && reactive.CurrentOwner() == owner
		w.start(a, gen, inAppSetup)
	}
}

func (w *lazySystemWatcher[T]) onAppBeforeSetup(a *App) {
	var zero T
	w.mu.Lock()
	w.app = a
	w.gen++
	gen := w.gen
	w.hasLast = false
	w.last = zero
	start := w.requested && !w.started
	if start {
		w.started = true
	}
	w.syncStateLocked()
	w.mu.Unlock()
	if start {
		w.start(a, gen, true)
	}
}

func (w *lazySystemWatcher[T]) onAppClose(a *App) {
	if w.stopFor(a) {
		var zero T
		w.apply(zero)
	}
}

func (w *lazySystemWatcher[T]) stopFor(a *App) bool {
	var zero T
	w.mu.Lock()
	if w.app != a {
		w.mu.Unlock()
		return false
	}
	w.gen++
	stop := w.stop
	w.stop = nil
	w.started = false
	w.app = nil
	w.hasLast = false
	w.last = zero
	w.syncStateLocked()
	w.mu.Unlock()
	if stop != nil {
		stop()
	}
	return true
}

func (w *lazySystemWatcher[T]) reset() {
	var zero T
	w.mu.Lock()
	stop := w.stop
	w.stop = nil
	w.app = nil
	w.started = false
	w.requested = false
	w.hasLast = false
	w.last = zero
	w.gen++
	w.syncStateLocked()
	w.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (w *lazySystemWatcher[T]) start(a *App, gen uint64, syncSeed bool) {
	// Start the OS push watcher BEFORE reading the initial value to prevent
	// a read-before-subscribe TOCTOU window where an OS change could be missed.
	stop := w.watch(func(next T) {
		w.mu.Lock()
		if w.gen != gen || w.app != a {
			w.mu.Unlock()
			return
		}
		if w.hasLast && w.last == next {
			w.mu.Unlock()
			return
		}
		w.hasLast = true
		w.last = next
		w.mu.Unlock()

		a.postApp(func() {
			w.mu.Lock()
			active := w.gen == gen && w.app == a
			w.mu.Unlock()
			if !active {
				return
			}
			w.apply(next)
		})
	})

	w.mu.Lock()
	if w.gen != gen || w.app != a {
		w.mu.Unlock()
		if stop != nil {
			stop()
		}
		return
	}
	w.stop = stop
	w.mu.Unlock()

	if !w.hasSyncRead() {
		// Async platforms (such as Linux/BSD D-Bus portals/UPower) perform
		// AddMatch followed by initial read on the persistent watcher
		// connection and deliver the initial value through the watch callback.
		return
	}

	val := w.read()

	w.mu.Lock()
	if w.gen != gen || w.app != a || w.hasLast {
		// Either stopped or a live push update already landed; do not overwrite
		// a fresher live update with the initial read.
		w.mu.Unlock()
		return
	}
	w.hasLast = true
	w.last = val
	w.mu.Unlock()

	if syncSeed {
		w.apply(val)
	} else {
		a.postApp(func() {
			w.mu.Lock()
			active := w.gen == gen && w.app == a
			w.mu.Unlock()
			if !active {
				return
			}
			w.apply(val)
		})
	}
}

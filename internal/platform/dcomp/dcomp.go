// Package dcomp holds the DirectComposition underlay surface contract and
// HWND registry shared between wdfx, ggui's native-view composition layer,
// and platform underlay backends without coupling non-webview packages to
// internal/platform/webview.
package dcomp

import (
	"image"
	"sync"
)

// Host is the DirectComposition surface contract implemented by ggfx
// v0.15.0+ *host.Surface when DirectComposition underlay hosting is active.
// Defining it here as a structural interface decouples consumers from
// ggfx/host and makes host lifecycle behavior directly unit-testable.
type Host interface {
	DCompDevice() uintptr
	CreateUnderlayVisual() (uintptr, error)
	SetUnderlayVisualBounds(visual uintptr, bounds, clip image.Rectangle, visible bool) error
	RemoveUnderlayVisual(visual uintptr)
	CommitDComp() error
}

type removedListener struct {
	id uint64
	fn func(hwnd uintptr, host Host)
}

var (
	mu           sync.RWMutex
	hosts        = map[uintptr]Host{}
	nextListener uint64
	removedHooks []removedListener
)

// OnRemoved registers a listener invoked synchronously whenever a Host is
// unregistered or replaced on hwnd, BEFORE the underlying DX12 host surface is
// disposed. It returns an unsubscribe function.
func OnRemoved(fn func(hwnd uintptr, host Host)) func() {
	if fn == nil {
		return func() {}
	}
	mu.Lock()
	nextListener++
	id := nextListener
	removedHooks = append(removedHooks, removedListener{id: id, fn: fn})
	mu.Unlock()
	return func() {
		mu.Lock()
		for i := range removedHooks {
			if removedHooks[i].id == id {
				removedHooks = append(removedHooks[:i], removedHooks[i+1:]...)
				break
			}
		}
		mu.Unlock()
	}
}

func notifyRemoved(hwnd uintptr, removed Host) {
	if hwnd == 0 || removed == nil {
		return
	}
	mu.RLock()
	if len(removedHooks) == 0 {
		mu.RUnlock()
		return
	}
	hooks := make([]func(uintptr, Host), len(removedHooks))
	for i, h := range removedHooks {
		hooks[i] = h.fn
	}
	mu.RUnlock()
	for _, fn := range hooks {
		fn(hwnd, removed)
	}
}

// Register associates a live DirectComposition host surface with hwnd.
// Passing hwnd == 0 or host == nil is a no-op (use Unregister to remove).
// If another Host was previously registered for hwnd, OnRemoved listeners are
// notified synchronously for the replaced host.
func Register(hwnd uintptr, host Host) {
	if hwnd == 0 || host == nil {
		return
	}
	mu.Lock()
	prev := hosts[hwnd]
	hosts[hwnd] = host
	mu.Unlock()
	if prev != nil && prev != host {
		notifyRemoved(hwnd, prev)
	}
}

// Unregister removes any DirectComposition host registered for hwnd and
// synchronously notifies OnRemoved listeners before returning.
func Unregister(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	mu.Lock()
	prev := hosts[hwnd]
	delete(hosts, hwnd)
	mu.Unlock()
	if prev != nil {
		notifyRemoved(hwnd, prev)
	}
}

// UnregisterIf removes hwnd's registration only if it still points to host,
// preventing a delayed dispose of an older surface from clobbering a
// replacement surface bound to the same HWND. OnRemoved listeners are notified
// synchronously if host was removed.
func UnregisterIf(hwnd uintptr, host Host) {
	if hwnd == 0 || host == nil {
		return
	}
	var removed Host
	mu.Lock()
	if hosts[hwnd] == host {
		removed = host
		delete(hosts, hwnd)
	}
	mu.Unlock()
	if removed != nil {
		notifyRemoved(hwnd, removed)
	}
}

// Lookup returns the DirectComposition host registered for hwnd, or nil when
// DirectComposition underlay hosting is unavailable for that window.
func Lookup(hwnd uintptr) Host {
	if hwnd == 0 {
		return nil
	}
	mu.RLock()
	h := hosts[hwnd]
	mu.RUnlock()
	return h
}

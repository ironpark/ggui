package webview

import (
	"image"
	"sync"
)

// DCompHost is the DirectComposition surface contract implemented by ggfx
// v0.15.0+ *host.Surface when DirectComposition underlay hosting is active.
// Defining it here as a structural interface decouples internal/platform/webview
// from ggfx/host and makes host lifecycle behavior directly unit-testable.
type DCompHost interface {
	DCompDevice() uintptr
	CreateUnderlayVisual() (uintptr, error)
	SetUnderlayVisualBounds(visual uintptr, bounds, clip image.Rectangle, visible bool) error
	RemoveUnderlayVisual(visual uintptr)
	CommitDComp() error
}

type dcompRemovedListener struct {
	id uint64
	fn func(hwnd uintptr, host DCompHost)
}

var (
	dcompMu           sync.RWMutex
	dcompHosts        = map[uintptr]DCompHost{}
	dcompNextListener uint64
	dcompRemovedHooks []dcompRemovedListener
)

// OnDCompHostRemoved registers a listener invoked synchronously whenever a
// DCompHost is unregistered or replaced on hwnd, BEFORE the underlying DX12
// host surface is disposed. It returns an unsubscribe function.
func OnDCompHostRemoved(fn func(hwnd uintptr, host DCompHost)) func() {
	if fn == nil {
		return func() {}
	}
	dcompMu.Lock()
	dcompNextListener++
	id := dcompNextListener
	dcompRemovedHooks = append(dcompRemovedHooks, dcompRemovedListener{id: id, fn: fn})
	dcompMu.Unlock()
	return func() {
		dcompMu.Lock()
		for i := range dcompRemovedHooks {
			if dcompRemovedHooks[i].id == id {
				dcompRemovedHooks = append(dcompRemovedHooks[:i], dcompRemovedHooks[i+1:]...)
				break
			}
		}
		dcompMu.Unlock()
	}
}

func notifyDCompHostRemoved(hwnd uintptr, removed DCompHost) {
	if hwnd == 0 || removed == nil {
		return
	}
	dcompMu.RLock()
	if len(dcompRemovedHooks) == 0 {
		dcompMu.RUnlock()
		return
	}
	hooks := make([]func(uintptr, DCompHost), len(dcompRemovedHooks))
	for i, h := range dcompRemovedHooks {
		hooks[i] = h.fn
	}
	dcompMu.RUnlock()
	for _, fn := range hooks {
		fn(hwnd, removed)
	}
}

// RegisterDCompHost associates a live DirectComposition host surface with hwnd.
// Passing hwnd == 0 or host == nil is a no-op (use UnregisterDCompHost to remove).
// If another DCompHost was previously registered for hwnd, OnDCompHostRemoved
// listeners are notified synchronously for the replaced host.
func RegisterDCompHost(hwnd uintptr, host DCompHost) {
	if hwnd == 0 || host == nil {
		return
	}
	dcompMu.Lock()
	prev := dcompHosts[hwnd]
	dcompHosts[hwnd] = host
	dcompMu.Unlock()
	if prev != nil && prev != host {
		notifyDCompHostRemoved(hwnd, prev)
	}
}

// UnregisterDCompHost removes any DirectComposition host registered for hwnd
// and synchronously notifies OnDCompHostRemoved listeners before returning.
func UnregisterDCompHost(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	dcompMu.Lock()
	prev := dcompHosts[hwnd]
	delete(dcompHosts, hwnd)
	dcompMu.Unlock()
	if prev != nil {
		notifyDCompHostRemoved(hwnd, prev)
	}
}

// UnregisterDCompHostIf removes hwnd's registration only if it still points to
// host, preventing a delayed dispose of an older surface from clobbering a
// replacement surface bound to the same HWND. OnDCompHostRemoved listeners are
// notified synchronously if host was removed.
func UnregisterDCompHostIf(hwnd uintptr, host DCompHost) {
	if hwnd == 0 || host == nil {
		return
	}
	var removed DCompHost
	dcompMu.Lock()
	if dcompHosts[hwnd] == host {
		removed = host
		delete(dcompHosts, hwnd)
	}
	dcompMu.Unlock()
	if removed != nil {
		notifyDCompHostRemoved(hwnd, removed)
	}
}

// LookupDCompHost returns the DirectComposition host registered for hwnd, or
// nil when DirectComposition underlay hosting is unavailable for that window.
func LookupDCompHost(hwnd uintptr) DCompHost {
	if hwnd == 0 {
		return nil
	}
	dcompMu.RLock()
	h := dcompHosts[hwnd]
	dcompMu.RUnlock()
	return h
}

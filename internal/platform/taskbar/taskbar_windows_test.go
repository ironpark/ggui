//go:build windows

package taskbar

import (
	"sync/atomic"
	"testing"
)

func TestWindowOpenedAndClosedMarshalSubclassToMainThread(t *testing.T) {
	origMain := winRunOnMainThreadFn
	origSet := winSetWindowSubclassFn
	origRemove := winRemoveWindowSubclassFn
	origBroadcast := winEnsureBroadcastSubFn
	origInit := winInitSubclassFn
	origPump := winRunOnServicePumpFn
	origCB := taskbarSubclassCB

	winTaskbarMu.Lock()
	winWindows = map[uintptr]winProgress{}
	winSubclassed = map[uintptr]bool{}
	winTaskbarMu.Unlock()

	t.Cleanup(func() {
		winRunOnMainThreadFn = origMain
		winSetWindowSubclassFn = origSet
		winRemoveWindowSubclassFn = origRemove
		winEnsureBroadcastSubFn = origBroadcast
		winInitSubclassFn = origInit
		winRunOnServicePumpFn = origPump
		taskbarSubclassCB = origCB
		winTaskbarMu.Lock()
		winWindows = map[uintptr]winProgress{}
		winSubclassed = map[uintptr]bool{}
		winTaskbarMu.Unlock()
	})

	var onMain atomic.Bool
	var setCalls, setOnMain, removeCalls, removeOnMain atomic.Int32

	winEnsureBroadcastSubFn = func() {}
	winInitSubclassFn = func() { taskbarSubclassCB = 0xCAFE }
	winRunOnServicePumpFn = func(func(uintptr)) bool { return true }
	winRunOnMainThreadFn = func(fn func()) {
		onMain.Store(true)
		defer onMain.Store(false)
		fn()
	}
	winSetWindowSubclassFn = func(hwnd, cb, id, ref uintptr) bool {
		setCalls.Add(1)
		if onMain.Load() {
			setOnMain.Add(1)
		}
		return true
	}
	winRemoveWindowSubclassFn = func(hwnd, cb, id uintptr) bool {
		removeCalls.Add(1)
		if onMain.Load() {
			removeOnMain.Add(1)
		}
		return true
	}

	const hwnd uintptr = 0x2001
	windowOpened(hwnd, ProgressNormal, 0.5)
	if setCalls.Load() != 1 || setOnMain.Load() != 1 {
		t.Fatalf("SetWindowSubclass calls=%d onMain=%d, want 1/1", setCalls.Load(), setOnMain.Load())
	}

	windowClosed(hwnd)
	if removeCalls.Load() != 1 || removeOnMain.Load() != 1 {
		t.Fatalf("RemoveWindowSubclass calls=%d onMain=%d, want 1/1", removeCalls.Load(), removeOnMain.Load())
	}

	// If the window closes before the main-thread subclass install runs,
	// SetWindowSubclass must be skipped rather than subclassing a dead HWND.
	const hwnd2 uintptr = 0x2002
	winRunOnMainThreadFn = func(fn func()) {
		// Simulate windowClosed running before the main-thread closure executes.
		winTaskbarMu.Lock()
		delete(winWindows, hwnd2)
		winTaskbarMu.Unlock()
		onMain.Store(true)
		defer onMain.Store(false)
		fn()
	}
	windowOpened(hwnd2, ProgressNone, 0)
	if setCalls.Load() != 1 {
		t.Fatalf("SetWindowSubclass unexpectedly ran for closed hwnd2: calls=%d", setCalls.Load())
	}
}

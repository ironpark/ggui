package wdfx

import (
	"image"
	"testing"

	"github.com/ironpark/ggui/internal/platform/webview"
)

type fakeDCompSurface struct {
	device uintptr
}

func (f *fakeDCompSurface) DCompDevice() uintptr                   { return f.device }
func (f *fakeDCompSurface) CreateUnderlayVisual() (uintptr, error) { return 1, nil }
func (f *fakeDCompSurface) SetUnderlayVisualBounds(uintptr, image.Rectangle, image.Rectangle, bool) error {
	return nil
}
func (f *fakeDCompSurface) RemoveUnderlayVisual(uintptr) {}
func (f *fakeDCompSurface) CommitDComp() error           { return nil }

func TestWDFXDCompRegistrationLifecycle(t *testing.T) {
	const hwnd uintptr = 0x55aa1234
	t.Cleanup(func() { webview.UnregisterDCompHost(hwnd) })

	// Non-DComp surfaces (nil or zero DCompDevice) are ignored cleanly.
	nonDComp := &surface{}
	if registerDCompHost(hwnd, nil, nonDComp) {
		t.Fatal("nil DCompHost unexpectedly registered")
	}
	if registerDCompHost(hwnd, &fakeDCompSurface{device: 0}, nonDComp) {
		t.Fatal("zero-device DCompHost unexpectedly registered")
	}
	if webview.LookupDCompHost(hwnd) != nil {
		t.Fatal("expected nil DCompHost for non-DComp surface")
	}

	// Compatible DCompHost surface registers and unregisters idempotently.
	h1 := &fakeDCompSurface{device: 0x100}
	s1 := &surface{}
	if !registerDCompHost(hwnd, h1, s1) {
		t.Fatal("expected DCompHost surface to register")
	}
	if got := webview.LookupDCompHost(hwnd); got != h1 {
		t.Fatalf("LookupDCompHost = %v, want h1", got)
	}

	// Replacement surface on the same HWND survives stale unregister from s1.
	h2 := &fakeDCompSurface{device: 0x200}
	s2 := &surface{}
	if !registerDCompHost(hwnd, h2, s2) {
		t.Fatal("expected replacement DCompHost surface to register")
	}
	s1.unregisterDComp()
	if got := webview.LookupDCompHost(hwnd); got != h2 {
		t.Fatalf("stale s1.unregisterDComp clobbered h2: got %v", got)
	}

	s2.unregisterDComp()
	s2.unregisterDComp() // idempotent
	if got := webview.LookupDCompHost(hwnd); got != nil {
		t.Fatalf("expected nil after s2.unregisterDComp, got %v", got)
	}

	// Verify OnDCompHostRemoved fires synchronously on unregister before Dispose.
	var order []string
	unsub := webview.OnDCompHostRemoved(func(gotHWND uintptr, removed webview.DCompHost) {
		if gotHWND == hwnd && removed == h1 {
			order = append(order, "detached")
		}
	})
	t.Cleanup(unsub)
	s3 := &surface{}
	registerDCompHost(hwnd, h1, s3)
	s3.unregisterDComp()
	order = append(order, "disposed")
	if len(order) != 2 || order[0] != "detached" || order[1] != "disposed" {
		t.Fatalf("unexpected teardown order: %v", order)
	}
}

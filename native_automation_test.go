package ggui

import (
	"image"
	"image/color"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeAutoView struct {
	provider atomic.Uintptr
	moved    atomic.Int32
	lease    NativeLease
	onPlace  func(NativePlacement)
	mu       sync.Mutex
}

func (v *fakeAutoView) Attach(at NativeAttachment) error {
	v.mu.Lock()
	v.lease = at.Lease
	v.mu.Unlock()
	return nil
}

func (v *fakeAutoView) Place(p NativePlacement) {
	v.mu.Lock()
	fn := v.onPlace
	v.mu.Unlock()
	if fn != nil {
		fn(p)
	}
}
func (v *fakeAutoView) Detach()                     {}
func (v *fakeAutoView) SetFocused(bool)             {}
func (v *fakeAutoView) WindowMoved()                { v.moved.Add(1) }
func (v *fakeAutoView) AutomationProvider() uintptr { return v.provider.Load() }

func (v *fakeAutoView) currentLease() NativeLease {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.lease
}

func TestNativeAutomationLifecycleAndWindowMoved(t *testing.T) {
	type uiaRec struct {
		hwnd     uintptr
		provider uintptr
		clip     image.Rectangle
		region   []image.Rectangle
		visible  bool
		focused  bool
	}
	var (
		mu         sync.Mutex
		entries    = map[uint64]*uiaRec{}
		regCalls   int
		unregCalls int
		updCalls   int
	)
	prev := nativeUIABridge.Swap(&nativeUIABridgeOps{
		register: func(hwnd uintptr, id uint64, provider uintptr) bool {
			mu.Lock()
			regCalls++
			entries[id] = &uiaRec{hwnd: hwnd, provider: provider}
			mu.Unlock()
			return true
		},
		update: func(hwnd uintptr, id uint64, physClip image.Rectangle, physRegion []image.Rectangle, visible, focused bool) {
			mu.Lock()
			updCalls++
			if e := entries[id]; e != nil && e.hwnd == hwnd {
				e.clip = physClip
				e.region = slices.Clone(physRegion)
				e.visible = visible
				e.focused = focused
			}
			mu.Unlock()
		},
		updateFocus: func(hwnd uintptr, id uint64, focused bool) {
			mu.Lock()
			if e := entries[id]; e != nil && e.hwnd == hwnd {
				e.focused = focused
			}
			mu.Unlock()
		},
		unregister: func(hwnd uintptr, id uint64) func() {
			mu.Lock()
			unregCalls++
			if e := entries[id]; e != nil && e.hwnd == hwnd {
				delete(entries, id)
			}
			mu.Unlock()
			return nil
		},
	})
	defer nativeUIABridge.Store(prev)

	v := &fakeAutoView{}
	h := NewNativeHost(v)
	defer h.Close()

	makeProbe := func(hwnd uintptr, slot *Rect, occluder *Rect) *WindowProbe {
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				c.Clip(r).Paint(Native(h), *slot)
				if occluder != nil && !occluder.Empty() {
					c.FillRect(*occluder, color.White)
				}
			})
		}, Sz(200, 150))
		p.w.natives.testWindowHandle = hwnd
		p.SetSupportsUnderlay(true)
		t.Cleanup(p.Close)
		return p
	}

	stepAll := func(p *WindowProbe) {
		for range 4 {
			p.Step(16 * time.Millisecond)
		}
	}

	const (
		hwndA uintptr = 0x1001
		hwndB uintptr = 0x2002
		prov1 uintptr = 0xAAA1
		prov2 uintptr = 0xBBB2
	)
	slotA := Rct(Pt(10, 10), Sz(100, 80))
	occA := Rct(Pt(10, 10), Sz(100, 20))
	pA := makeProbe(hwndA, &slotA, &occA)

	// 1. Provider starts at 0: nothing registered yet.
	stepAll(pA)
	mu.Lock()
	if len(entries) != 0 || regCalls != 0 {
		t.Fatalf("with zero provider: entries=%d regCalls=%d, want 0", len(entries), regCalls)
	}
	mu.Unlock()

	// 2. Async provider becomes ready + Invalidate: registers and pushes clip & unoccluded region.
	v.provider.Store(prov1)
	h.Invalidate()
	stepAll(pA)
	mu.Lock()
	if len(entries) != 1 || regCalls != 1 {
		t.Fatalf("after provider ready: entries=%d regCalls=%d, want 1", len(entries), regCalls)
	}
	var id uint64
	var got *uiaRec
	for k, e := range entries {
		id, got = k, e
	}
	wantClip := image.Rect(10, 10, 110, 90)
	wantRegion := []image.Rectangle{image.Rect(10, 30, 110, 90)}
	if got.hwnd != hwndA || got.provider != prov1 || got.clip != wantClip || !slices.Equal(got.region, wantRegion) || !got.visible || got.focused {
		t.Fatalf("registered UIA state = %+v", got)
	}
	mu.Unlock()

	// 3. Focus change propagates immediately via updateFocus.
	v.currentLease().FocusChanged(true)
	stepAll(pA)
	mu.Lock()
	if !entries[id].focused {
		t.Fatal("FocusChanged(true) did not update UIA focus")
	}
	mu.Unlock()

	// 4. Window move notifies NativeWindowMover and refreshes UIA screen coordinates.
	beforeUpd := updCalls
	pA.w.natives.windowMoved()
	if v.moved.Load() != 1 {
		t.Fatalf("WindowMoved calls = %d, want 1", v.moved.Load())
	}
	mu.Lock()
	if updCalls <= beforeUpd {
		t.Fatalf("windowMoved did not refresh UIA state (updCalls=%d, before=%d)", updCalls, beforeUpd)
	}
	mu.Unlock()

	// 5. Provider replacement swaps registration cleanly.
	v.provider.Store(prov2)
	h.Invalidate()
	stepAll(pA)
	mu.Lock()
	if len(entries) != 1 || entries[id].provider != prov2 || unregCalls != 1 || regCalls != 2 {
		t.Fatalf("after provider swap: entries=%+v reg=%d unreg=%d", entries, regCalls, unregCalls)
	}
	mu.Unlock()

	// 6. Reparenting to window B unregisters from hwndA and registers on hwndB.
	slotB := Rct(Pt(20, 20), Sz(90, 70))
	pB := makeProbe(hwndB, &slotB, nil)
	slotA = Rct(Pt(500, 500), Sz(100, 80))
	pB.Window().Repaint()
	stepAll(pB)
	pA.Window().Repaint()
	stepAll(pA)
	mu.Lock()
	if len(entries) != 1 || entries[id].hwnd != hwndB || entries[id].provider != prov2 {
		t.Fatalf("after reparent to hwndB: entries=%+v", entries)
	}
	mu.Unlock()

	// 7. Detach unregisters UIA, and next frame re-attaches & re-registers.
	h.Detach()
	mu.Lock()
	if len(entries) != 0 {
		t.Fatalf("after Detach: entries=%+v, want empty", entries)
	}
	mu.Unlock()
	stepAll(pB)
	mu.Lock()
	if len(entries) != 1 || entries[id].hwnd != hwndB {
		t.Fatalf("after re-attach: entries=%+v, want registered on hwndB", entries)
	}
	mu.Unlock()

	// 8. Close unregisters permanently.
	h.Close()
	mu.Lock()
	if len(entries) != 0 {
		t.Fatalf("after Close: entries=%+v, want empty", entries)
	}
	mu.Unlock()
}

func TestNativeAutomationRetryAfterFailedRegisterAndNoReregisterOnCloseInPlace(t *testing.T) {
	var (
		mu         sync.Mutex
		entries    = map[uint64]uintptr{}
		allowReg   bool
		regCalls   int
		unregCalls int
	)
	prev := nativeUIABridge.Swap(&nativeUIABridgeOps{
		register: func(hwnd uintptr, id uint64, provider uintptr) bool {
			mu.Lock()
			defer mu.Unlock()
			regCalls++
			if !allowReg {
				return false
			}
			entries[id] = provider
			return true
		},
		update:      func(uintptr, uint64, image.Rectangle, []image.Rectangle, bool, bool) {},
		updateFocus: func(uintptr, uint64, bool) {},
		unregister: func(hwnd uintptr, id uint64) func() {
			mu.Lock()
			unregCalls++
			delete(entries, id)
			mu.Unlock()
			return nil
		},
	})
	defer nativeUIABridge.Store(prev)

	v := &fakeAutoView{}
	v.provider.Store(0xCAFE)
	h := NewNativeHost(v)
	defer h.Close()

	slot := Rct(Pt(10, 10), Sz(80, 60))
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Clip(r).Paint(Native(h), slot)
		})
	}, Sz(120, 100))
	defer p.Close()
	p.w.natives.testWindowHandle = 0x3003
	p.SetSupportsUnderlay(true)

	// 1. First registration fails (e.g. transient GIT error): must NOT be cached.
	for range 3 {
		p.Step(16 * time.Millisecond)
	}
	mu.Lock()
	if len(entries) != 0 || regCalls == 0 {
		t.Fatalf("failed register: entries=%d regCalls=%d", len(entries), regCalls)
	}
	mu.Unlock()

	// 2. Once bridge succeeds, Invalidate retries with the same provider and registers.
	mu.Lock()
	allowReg = true
	mu.Unlock()
	h.Invalidate()
	for range 3 {
		p.Step(16 * time.Millisecond)
	}
	mu.Lock()
	if len(entries) != 1 {
		t.Fatalf("after retry: entries=%d, want 1", len(entries))
	}
	mu.Unlock()

	// 3. Calling h.Close() from inside a visible Place must NOT re-register UIA.
	v.mu.Lock()
	v.onPlace = func(pl NativePlacement) {
		if pl.Visible {
			h.Close()
		}
	}
	v.mu.Unlock()
	h.Invalidate()
	for range 3 {
		p.Step(16 * time.Millisecond)
	}
	mu.Lock()
	if len(entries) != 0 {
		t.Fatalf("after Close inside visible Place: entries=%+v, want empty", entries)
	}
	mu.Unlock()
}

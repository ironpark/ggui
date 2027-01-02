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
		register: func(provider uintptr) uint32 {
			mu.Lock()
			regCalls++
			mu.Unlock()
			return uint32(provider)
		},
		revoke: func(uint32) {},
		publish: func(hwnd uintptr, id uint64, cookie uint32) uint32 {
			mu.Lock()
			entries[id] = &uiaRec{hwnd: hwnd, provider: uintptr(cookie)}
			mu.Unlock()
			return 0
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
		unregister: func(hwnd uintptr, id uint64) uint32 {
			mu.Lock()
			unregCalls++
			if e := entries[id]; e != nil && e.hwnd == hwnd {
				delete(entries, id)
			}
			mu.Unlock()
			return 0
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
		register: func(provider uintptr) uint32 {
			mu.Lock()
			defer mu.Unlock()
			regCalls++
			if !allowReg {
				return 0
			}
			return uint32(provider)
		},
		revoke: func(uint32) {},
		publish: func(hwnd uintptr, id uint64, cookie uint32) uint32 {
			mu.Lock()
			entries[id] = uintptr(cookie)
			mu.Unlock()
			return 0
		},
		update:      func(uintptr, uint64, image.Rectangle, []image.Rectangle, bool, bool) {},
		updateFocus: func(uintptr, uint64, bool) {},
		unregister: func(hwnd uintptr, id uint64) uint32 {
			mu.Lock()
			unregCalls++
			delete(entries, id)
			mu.Unlock()
			return 0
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

// The channel handshakes below serialize observations of the fake GIT and
// registry, including the interval when a cookie has no registry entry yet.
type automationRace struct {
	t          *testing.T
	h          *NativeHost
	v          *fakeAutoView
	cookies    map[uint32]uintptr
	entries    map[uintptr]uint32
	issued     uint32
	clip       image.Rectangle
	onRegister func()
}

func newAutomationRace(t *testing.T) *automationRace {
	r := &automationRace{t: t, v: &fakeAutoView{}, cookies: make(map[uint32]uintptr), entries: make(map[uintptr]uint32)}
	r.v.provider.Store(1)
	r.h = NewNativeHost(r.v)
	prev := nativeUIABridge.Swap(&nativeUIABridgeOps{
		register: func(provider uintptr) uint32 {
			r.issued++
			cookie := r.issued
			r.cookies[cookie] = provider
			if r.onRegister != nil {
				r.onRegister()
			}
			return cookie
		},
		revoke: func(cookie uint32) {
			if _, ok := r.cookies[cookie]; !ok {
				t.Errorf("revoked unknown cookie %d", cookie)
			}
			delete(r.cookies, cookie)
		},
		publish: func(hwnd uintptr, id uint64, cookie uint32) uint32 {
			old := r.entries[hwnd]
			r.entries[hwnd] = cookie
			return old
		},
		unregister: func(hwnd uintptr, id uint64) uint32 {
			old := r.entries[hwnd]
			delete(r.entries, hwnd)
			return old
		},
		update: func(_ uintptr, _ uint64, clip image.Rectangle, _ []image.Rectangle, _, _ bool) {
			r.clip = clip
		},
	})
	t.Cleanup(func() {
		defer nativeUIABridge.Store(prev)
		r.h.Close()
		r.check(0, 0)
	})
	return r
}

func (r *automationRace) attach(w *Window, hwnd uintptr) uint64 {
	r.t.Helper()
	_, gen, _, ok := r.h.h.attach(w, nativeTarget{windowHandle: hwnd, scale: 1}, true)
	if !ok {
		r.t.Fatal("attach failed")
	}
	return gen
}

func (r *automationRace) check(hwnd uintptr, cookie uint32) {
	r.t.Helper()
	if cookie == 0 {
		if len(r.entries) != 0 || len(r.cookies) != 0 {
			r.t.Fatalf("leaked entries %v, cookies %v", r.entries, r.cookies)
		}
	} else if len(r.entries) != 1 || len(r.cookies) != 1 || r.entries[hwnd] != cookie || r.cookies[cookie] != r.v.provider.Load() {
		r.t.Fatalf("entries %v, cookies %v, want only cookie %d on HWND %d", r.entries, r.cookies, cookie, hwnd)
	}
}

// pauseAutomation stops run at its call to pause. The returned function
// releases it and waits for the entire placement to finish.
func pauseAutomation(t *testing.T, run func(pause func())) func() {
	t.Helper()
	entered, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		run(func() { close(entered); <-resume })
	}()
	finish := sync.OnceFunc(func() { close(resume); <-done })
	t.Cleanup(finish)
	select {
	case <-entered:
	case <-done:
		t.Fatal("placement returned without reaching the pause")
	}
	return finish
}

func TestNativeAutomationDelayedPlaceAcrossWindows(t *testing.T) {
	a, b := composedWindow(t), composedWindow(t)
	r := newAutomationRace(t)
	first := r.attach(a, 11)
	p := nativePlacement{bounds: image.Rect(0, 0, 10, 10), clip: image.Rect(0, 0, 10, 10), visible: true, scale: 1}
	r.h.h.applyPlace(first, p)
	finish := pauseAutomation(t, func(pause func()) {
		r.v.onPlace = func(NativePlacement) { pause() }
		r.h.h.applyPlace(first, p)
	})
	r.v.onPlace = nil
	second := r.attach(b, 22)
	r.check(0, 0)
	r.h.h.applyPlace(second, p)
	r.check(22, 2)
	third := r.attach(a, 11)
	r.v.provider.Store(3)
	next := p
	next.clip = image.Rect(2, 2, 8, 8)
	r.h.h.applyPlace(third, next)
	// Delayed window-switch cleanup must not remove either a newer
	// registration or the one belonging to the Attach doing the cleanup.
	r.h.u.unregisterUIAGen(second - 1)
	r.h.u.unregisterUIAGen(third - 1)
	finish()
	r.check(11, 3)
	if r.clip != next.clip || r.h.u.uiaGen != third {
		t.Fatalf("late Place changed clip or generation: %v, %d", r.clip, r.h.u.uiaGen)
	}
}

func TestNativeAutomationDetachedPlaceSameHWND(t *testing.T) {
	w := composedWindow(t)
	r := newAutomationRace(t)
	first := r.attach(w, 11)
	p := nativePlacement{gen: first, visible: true}
	r.h.h.applyPlace(first, p)
	r.v.onPlace = func(NativePlacement) { t.Error("ended Place reached the view") }
	finish := pauseAutomation(t, func(pause func()) {
		// Already past applyPlace's liveGen check, awaiting dispatch.
		pause()
		r.h.h.view.nativePlace(p)
	})
	r.h.Detach()
	finish()
	r.check(0, 0)
	if r.h.u.uiaEndedGen != first {
		t.Fatalf("ended generation %d, want %d", r.h.u.uiaEndedGen, first)
	}
	r.v.onPlace = nil
	second := r.attach(w, 11)
	r.h.h.applyPlace(second, p)
	r.h.u.unregisterUIAGen(first)
	r.check(11, 2)
	if r.h.u.uiaGen != second {
		t.Fatalf("registered generation %d, want %d", r.h.u.uiaGen, second)
	}
}

func TestNativeAutomationCloseDuringPlaceReleasesCookie(t *testing.T) {
	w := composedWindow(t)
	r := newAutomationRace(t)
	gen := r.attach(w, 11)
	p := nativePlacement{visible: true}
	r.h.h.applyPlace(gen, p)
	r.check(11, 1)
	finish := pauseAutomation(t, func(pause func()) {
		r.v.onPlace = func(NativePlacement) {
			r.h.Close()
			pause()
		}
		r.h.h.applyPlace(gen, p)
	})
	r.check(0, 0)
	finish()
	r.h.h.applyPlace(gen, p)
	r.check(0, 0)
	if r.issued != 1 || r.v.currentLease().Live() {
		t.Fatal("Close inside Place allowed another registration or a live lease")
	}
}

func TestNativeAutomationStaleRegistrationRevokesOnlyItsCookie(t *testing.T) {
	for _, reattach := range []bool{true, false} {
		name := "same lease"
		if reattach {
			name = "new lease on same HWND"
		}
		t.Run(name, func(t *testing.T) {
			w := composedWindow(t)
			r := newAutomationRace(t)
			gen := r.attach(w, 11)
			p := nativePlacement{visible: true}
			finish := pauseAutomation(t, func(pause func()) {
				r.onRegister = pause
				r.h.h.applyPlace(gen, p)
			})
			r.onRegister = nil
			if reattach {
				r.h.Detach()
				gen = r.attach(w, 11)
			}
			r.v.provider.Store(2)
			r.h.h.applyPlace(gen, p)
			finish()
			r.check(11, 2)
		})
	}
}

func TestNativeAutomationSameHWNDReattachedBeforeDetachCleanup(t *testing.T) {
	w := composedWindow(t)
	r := newAutomationRace(t)
	first := r.attach(w, 11)
	p := nativePlacement{visible: true}
	r.h.h.applyPlace(first, p)

	// Split NativeHost.Detach where it releases the host lock. HWND and
	// provider are unchanged, but the cookie belongs to the ended lease.
	_, _, ended := r.h.h.endLeaseGen()
	second := r.attach(w, 11)
	r.h.h.applyPlace(second, p)
	r.h.u.detachGen(ended)
	r.check(11, 2)
}

func TestNativeAutomationCloseDuringRegistration(t *testing.T) {
	w := composedWindow(t)
	r := newAutomationRace(t)
	gen := r.attach(w, 11)
	r.onRegister = r.h.Close
	r.h.h.applyPlace(gen, nativePlacement{visible: true})
	r.check(0, 0)
	if r.issued != 1 || r.h.u.uiaGen != 0 {
		t.Fatalf("issued %d cookies, registered generation %d", r.issued, r.h.u.uiaGen)
	}
}

// During a window transfer the new owner can claim the host while the old
// window is between releasing its lease and calling nativeDetach.
type failedTransferView struct {
	NativeView
	detachPrevious func()
}

func (v failedTransferView) Attach(NativeAttachment) error {
	v.detachPrevious()
	return errNoUnderlay
}

func TestNativeViewHideAfterFailedWindowTransfer(t *testing.T) {
	c := newComposed(t)
	a, b := composedWindow(t), composedWindow(t)
	s := c.surface(1)
	if !c.attach(a, 1) {
		t.Fatal("initial Attach failed")
	}
	h := c.host.h
	lease := c.view.at.Lease.l
	h.applyPlace(lease.gen, nativePlacement{visible: true, bounds: image.Rect(0, 0, 10, 10), scale: 1})
	if !c.view.p.Visible {
		t.Fatal("view was not visible before the transfer")
	}

	// Split detachLease after it clears the owner. B fails before installing
	// a replacement visual, with A's nativeDetach running during B's Attach.
	if !h.endLeaseIf(lease) {
		t.Fatal("first lease already ended")
	}
	c.host.u.v = failedTransferView{c.view, h.view.nativeDetach}
	if _, _, _, ok := h.attach(b, nativeTarget{windowHandle: 2}, true); ok {
		t.Fatal("second Attach unexpectedly succeeded")
	}
	h.applyHide()
	if c.view.p.Visible || !c.view.p.Bounds.Empty() {
		t.Errorf("A's hiding Place was lost: %+v", c.view.p)
	}
	if len(s.visuals) != 0 {
		t.Errorf("A's visual survived the hiding Place: %v", s.visuals)
	}
}

func TestNativeViewLateDetachPreservesReplacementVisual(t *testing.T) {
	c := newComposed(t)
	a, b := composedWindow(t), composedWindow(t)
	c.surface(1)
	s := c.surface(2)
	h := c.host.h
	if !c.attach(a, 1) || !h.endLeaseIf(c.view.at.Lease.l) || !c.attach(b, 2) {
		t.Fatal("window transfer failed")
	}

	// This time B finished attaching before A's nativeDetach arrived.
	// B may be temporarily hidden without giving up its visual.
	h.view.nativeDetach()
	h.applyPlace(c.view.at.Lease.l.gen, nativePlacement{bounds: image.Rect(0, 0, 10, 10), scale: 1})
	if c.view.p.Bounds.Empty() || len(s.visuals) != 1 {
		t.Fatalf("A's late Detach disturbed B: placement %+v, visuals %v", c.view.p, s.visuals)
	}
}

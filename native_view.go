package ggui

import (
	"image"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ironpark/ggui/internal/reactive"
)

// A native view fills a slot in a window with something ggui does not draw:
// an OS view under a transparent hole in the window's surface (an underlay),
// or an image the view renders that the slot draws (a texture). The core owns
// everything about when: which window holds the view, the hole and what
// covers it, the present the view moves in, the pointer and keys routed to
// it. The view answers three calls. See docs/design/native-view.md. The
// contract is unexported: WebViewController and TextureViewController are views
// of it, and NativeView is the part of it that applications may write.
type nativeView interface {
	// nativeAttach puts the view in at.lease's window, the first time it is
	// shown there and whenever it moves to another. It runs on that window's
	// UI goroutine and must not block on what the view is made of: a view
	// not ready yet says so with nativePresenter. An error, or nativeNone,
	// leaves the slot on its placeholder; the core asks again with the next
	// frame that paints the slot whole.
	nativeAttach(at nativeAttachment) (nativeMode, error)
	// nativePlace places the view, on the platform main thread in the
	// present that shows the frame it was placed by; where no present is to
	// come, as in a window that hides or closes, on whatever thread that is
	// found out. The same placement may
	// come more than once. A placement with empty bounds that is not visible
	// hides the view where it is: the window let it go.
	nativePlace(p nativePlacement)
	// nativeDetach tells the view that its window let it go, on that
	// window's UI goroutine. It does not ask the view to end.
	nativeDetach()
}

// nativeMode is how a native view shows in its slot.
type nativeMode uint8

const (
	nativeNone     nativeMode = iota // not shown: the slot keeps its placeholder
	nativeUnderlay                   // an OS view behind a transparent hole
	nativeTexture                    // an image the slot draws (nativeTexturer)
)

// nativeAttachment is what a view is given when it is put in a window.
type nativeAttachment struct {
	lease  nativeLease
	target nativeTarget
	// underlay reports whether the window can show a nativeUnderlay view.
	underlay bool
}

// nativeTarget is the window a view is put in, as the OS knows it.
type nativeTarget struct {
	platform     native.Platform
	windowHandle uintptr // NSWindow, HWND, X11 Window
	contentView  uintptr // macOS only
	renderView   uintptr // macOS only: an underlay goes below it
	scale        float64
}

// nativePlacement is where a view is, in the window's logical coordinates.
type nativePlacement struct {
	gen    uint64          // lease checked by applyPlace, carried across main-thread dispatch
	bounds image.Rectangle // the whole view; content is laid out at this size
	// pixels is the slot's own size in device pixels: an image of that size
	// is drawn pixel for pixel, wherever the slot lies. It is not bounds
	// times scale, bounds being rounded out to whole logical pixels, and
	// being what holds the slot in the window where a Transform turns or
	// scales it: there the image is drawn at this size, then transformed.
	pixels image.Point
	clip   image.Rectangle // the part the slot shows
	// region is clip less everything ggui painted over the slot, as
	// rectangles that do not overlap. It is given only to a view shown.
	region  []image.Rectangle
	scale   float64
	visible bool
}

// What a native view may also do. Each is asked for with a type assertion,
// and where a view may or may not do it depending on what it is made of at
// the time (a WebView's engine view), the method returns nil for "not now".
type (
	// nativePresenter is a view that is not always ready to show. While
	// nativePresentable is false the slot keeps the opaque placeholder: no
	// hole, no pass-through, no texture, and the view is placed hidden. The
	// view invalidates its lease when that changes. A view that is not a
	// nativePresenter is always presentable. UI goroutine; must not block.
	nativePresenter interface{ nativePresentable() bool }

	// nativeTexturer is a nativeTexture view: the image its slot draws.
	nativeTexturer interface{ nativeTexture() *ggfx.Image }

	// nativeFitter is a nativeTexturer whose image may have another shape
	// than its slot: how it is placed there. Without it the image is
	// stretched over the slot.
	nativeFitter interface{ nativeFit() ImageFit }

	// nativeSlotter is a view told what its slot has become, when that
	// changed: on the UI goroutine, once the frame that changed it has
	// painted, and as its window is hidden, minimized or closed. Unlike
	// nativePlace it does not depend on whether the view is presentable.
	nativeSlotter interface{ nativeSlotChanged(s nativeSlot) }

	// nativeFocuser is a view that takes the keyboard focus: an underlay
	// that holds the OS focus, or a texture view that has ggui's.
	nativeFocuser interface{ nativeSetFocused(focused bool) }

	// nativePointerTaker is a view that takes its pointer input from ggui,
	// the OS having no surface of it to aim at: what ggui's hit-testing
	// routes to its slot is forwarded to the sink. An underlay that does
	// publishes no OS pass-through.
	nativePointerTaker interface{ nativePointerSink() nativePointerSink }

	// nativeKeyTaker is a texture view that takes its keys from ggui while
	// its slot has the focus.
	nativeKeyTaker interface{ nativeKeySink() nativeKeySink }

	// nativeCursorer is a view that takes its pointer from ggui and asks
	// for a cursor over its slot.
	nativeCursorer interface {
		nativeCursor() (CursorShape, bool)
	}

	// nativeWindowMover is a view that must hear of its window moving on
	// screen with no change of its own bounds.
	nativeWindowMover interface{ nativeWindowMoved() }

	// nativeFramer is a view whose frames are staged off the UI goroutine
	// and taken up there: its drainer is called before a frame's slots paint
	// and after, so that what they draw is what was staged, and what it
	// replaced is let go. Views sharing a drainer share the calls.
	//
	// A window calls the drainers of the views whose slots it paints, a
	// released one too, which may have left something to free, and around
	// the paint of two frames more once the last of a drainer's slots went:
	// enough for a drainer that frees an image two calls after it was
	// replaced. So a drainer is called after nativeDetach. A frame that
	// paints no texture slot may call none, one painted anew may call three
	// times, and a window that closes calls none: a view that ends frees
	// what waits.
	nativeFramer interface {
		nativeFrameDrainer(w *Window) nativeDrainer
	}

	// nativeAttachChecker is a view that can tell, before any window lets
	// it go, that it would not attach in w now: the window that holds it
	// keeps it. underlay is whether w can show an underlay. UI goroutine of
	// w; must not block.
	nativeAttachChecker interface {
		nativeCanAttach(w *Window, underlay bool) bool
	}

	// nativeFocusObserver is notified whenever the host's focused state
	// changes, so adapters (such as Windows NativeAutomation) can keep OS
	// accessibility focus synchronized without waiting for a layout change.
	nativeFocusObserver interface {
		nativeFocusStateChanged(focused bool)
	}
)

// nativeSlot is what a view's slot is, for a nativeSlotter.
type nativeSlot struct {
	pixels image.Point // see nativePlacement.pixels; kept while not visible
	scale  float64
	// visible is whether the slot is painted, in a window on the screen.
	visible bool
}

// nativePointerSink is where a view's forwarded pointer input goes. Two
// sinks for the same thing compare equal: the core starts the pointer state
// over when the sink changes.
type nativePointerSink interface {
	sendPointer(nativePointer)
	sendWheel(nativeWheel)
}

// nativeKeySink is where a view's forwarded keys go, compared as
// nativePointerSink is.
type nativeKeySink interface {
	sendKey(nativeKey) bool
	sendText(text string)
}

// nativeDrainer takes up what was staged for a window's frames.
type nativeDrainer interface{ drainFrame() }

// nativePointerKind says what a nativePointer reports.
type nativePointerKind uint8

const (
	nativePointerMove  nativePointerKind = iota // moved, or dragged with a button held
	nativePointerDown                           // button went down
	nativePointerUp                             // button came up
	nativePointerEnter                          // came over the view's unoccluded area
	nativePointerLeave                          // left it, from the last position known
)

// nativeButton names one mouse button, and with mask its bit in buttons.
type nativeButton uint8

const (
	nativeButtonNone nativeButton = iota
	nativeButtonLeft
	nativeButtonMiddle
	nativeButtonRight
)

func (b nativeButton) mask() uint8 {
	if b == nativeButtonNone || b > nativeButtonRight {
		return 0
	}
	return 1 << (b - 1)
}

// nativePointer is one pointer event forwarded to a view, at x and y in the
// view's logical pixels from the corner of its bounds.
type nativePointer struct {
	kind       nativePointerKind
	x, y       float64
	button     nativeButton // the one that went down or up
	buttons    uint8        // held once this has happened, as mask bits
	clickCount int          // of a down or up; 0 for the other kinds
	mods       Mods
	timeMS     uint32
}

// nativeWheel is one scroll forwarded to a view, at x and y as for
// nativePointer, by dx and dy logical pixels with ggwd's signs.
type nativeWheel struct {
	x, y, dx, dy float64
	precise      bool
	mods         Mods
	buttons      uint8
	timeMS       uint32
}

// nativeKey is one key going down or up forwarded to a view.
type nativeKey struct {
	key     KeyboardKey
	mods    Mods
	pressed bool
	repeat  bool
	timeMS  uint32
}

// nativeHost is the core's side of one native view: which window holds it,
// under which lease, how it shows there, and its focus and input. It lives
// as long as the view, across windows; the view's owner releases it before
// it ends the view.
type nativeHost struct {
	view        nativeView
	focused     *StateValue[bool]
	focusedAtom atomic.Bool
	input       *nativeInput
	now         func() time.Time // time.Now, but for a test's clock; see clock

	// framed is the lease generation a new frame was announced under
	// (nativeLease.frameReady) until its window takes it up; 0 for none.
	framed atomic.Uint64
	// syncRequested forces the next reconcile to run Place even when geometry
	// did not change (e.g. an async NativeAutomation provider became ready).
	syncRequested atomic.Bool

	// slot is what a nativeSlotter was last told. UI goroutine.
	slot nativeSlot

	mu        sync.Mutex
	owner     *Window
	lastOwner *Window   // the window to tell when it has none
	refused   []*Window // windows currently mounting this host whose CanAttach returned false
	gen       uint64    // the lease's; every change of owner moves it on
	mode      nativeMode
	released  bool
	// inputStale is set when the lease ended off the window's UI goroutine,
	// until that window, or the next to attach the view, forgets the input
	// state the view had there. See resetStaleInput.
	inputStale bool
}

func newNativeHost(v nativeView) *nativeHost {
	h := &nativeHost{view: v, focused: State(false)}
	h.input = &nativeInput{host: h}
	if l := runningLoop(); l != nil && !l.closed {
		if w, ok := l.host.(*Window); ok && w != nil {
			h.lastOwner = w
		}
	}
	return h
}

// nativeLease is a view's hold on one window, from nativeAttach until the
// window lets it go, the view moves or the host is released. Everything a
// lease does after then is dropped. Any goroutine.
type nativeLease struct {
	h   *nativeHost
	w   *Window
	gen uint64
}

// live reports whether l is still the view's hold on its window.
func (l nativeLease) live() bool {
	if l.h == nil || l.w == nil {
		return false
	}
	l.h.mu.Lock()
	ok := !l.h.released && l.h.gen == l.gen && l.h.owner == l.w
	l.h.mu.Unlock()
	return ok
}

// post runs fn on the window's UI goroutine if l is live then and still is
// when fn would run. It reports false, running nothing, for a lease that
// ended or a window that closed.
func (l nativeLease) post(fn func()) bool {
	w := l.w
	if w == nil || w.Closed() || !l.live() {
		return false
	}
	w.Post(func() {
		if l.live() {
			fn()
		}
	})
	return true
}

// invalidate asks for a frame that paints the slot again: the view has a
// frame, a cursor, or itself ready to show. It is cheap enough to call for
// every frame the view makes, from any goroutine.
func (l nativeLease) invalidate() {
	w := l.w
	if w == nil || w.natives.invalidated.Load() {
		return
	}
	if l.live() {
		w.natives.invalidate(w)
	}
}

// frameReady asks for the slot of a texture view to be painted again because
// the image has a new frame, and nothing else changed: its size on the
// screen, its cursor and whether it is presentable are what they were. The
// window paints the slot alone where it can, so that a camera in a corner
// does not cost the window sixty whole frames a second. Until the slot shows
// the view it is invalidate. What it paints is settled when the window takes
// it up, wherever the slot is by then. It is as cheap as invalidate. Any
// goroutine.
func (l nativeLease) frameReady() {
	w := l.w
	if w == nil || l.h.framed.Load() == l.gen || w.Closed() || !l.live() {
		return
	}
	// The host's mark before the window's: a frame that takes the window's
	// finds the host's.
	l.h.framed.Store(l.gen)
	w.natives.framed.Store(true)
	w.wakeFrame()
}

func (h *nativeHost) setFocusedState(focused bool) {
	h.focusedAtom.Store(focused)
	reactive.Set(h.focused, focused)
	if obs, ok := h.view.(nativeFocusObserver); ok {
		obs.nativeFocusStateChanged(focused)
	}
}

// focusChanged reports the OS focus coming to the view, or leaving it. A
// texture view has no focus but ggui's, which the host knows of itself.
func (l nativeLease) focusChanged(focused bool) {
	h, w := l.h, l.w
	l.post(func() {
		h.setFocusedState(focused)
		if focused {
			w.onNativeFocused(h)
		}
	})
}

// takesKey reports whether ggui runs key with mods ahead of the view, so
// that the view gives it to ggui (sendKey) instead of using it. It takes no
// lock: a view asks from inside the platform's key handling.
func (l nativeLease) takesKey(key KeyboardKey, mods Mods) bool {
	if l.w == nil {
		return false
	}
	return l.w.ShortcutSnapshot().ShouldIntercept(key, mods)
}

// sendKey gives ggui a key press the view took from the OS and ggui runs
// ahead of it (takesKey).
func (l nativeLease) sendKey(key KeyboardKey, mods Mods, repeat bool) {
	w := l.w
	l.post(func() { w.onNativeKey(key, mods, repeat) })
}

// attach leases h to w on w's UI goroutine, putting the view there when it
// is not already, and reports how it shows, under which lease, whether it
// was put there now, and whether it is there at all.
func (h *nativeHost) attach(w *Window, target nativeTarget, underlay bool) (nativeMode, uint64, bool, bool) {
	h.mu.Lock()
	if h.released {
		h.mu.Unlock()
		return nativeNone, 0, false, false
	}
	if h.owner == w && w != nil {
		mode, gen := h.mode, h.gen
		h.mu.Unlock()
		return mode, gen, false, true
	}
	h.mu.Unlock()

	// A view that would not attach here is not taken from the window that
	// shows it.
	if c, ok := h.view.(nativeAttachChecker); ok && !c.nativeCanAttach(w, underlay) {
		h.noteRefused(w)
		return nativeNone, 0, false, false
	}

	h.mu.Lock()
	if h.released {
		h.mu.Unlock()
		return nativeNone, 0, false, false
	}
	if h.owner == w && w != nil {
		mode, gen := h.mode, h.gen
		h.mu.Unlock()
		return mode, gen, false, true
	}
	old := h.owner
	h.gen++
	gen := h.gen
	h.owner = w
	if w != nil {
		h.lastOwner = w
		h.removeRefusedLocked(w)
	}
	// mode stays what it was until the view answers: letting go of the keys
	// held in old goes by it.
	h.mu.Unlock()

	h.resetStaleInput()
	// The window that had the view forgets it on its own UI goroutine. The
	// keys and buttons held there are let go first, and the focus does not
	// follow the view: w gives it when it focuses the slot.
	if old != nil && old != w {
		h.input.releaseKeys()
		h.input.leavePointer()
		h.setViewFocused(false)
		h.setFocusedState(false)
		runOnOwnerUI(old, true, func() {
			old.natives.forget(h)
			old.markDirty(dirtyOther)
		})
	}

	lease := nativeLease{h: h, w: w, gen: gen}
	mode, err := h.view.nativeAttach(nativeAttachment{lease: lease, target: target, underlay: underlay})
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.gen != gen {
		return nativeNone, 0, false, false
	}
	if err != nil || mode == nativeNone {
		h.owner = nil
		return nativeNone, 0, false, false
	}
	h.mode = mode
	return mode, gen, true, true
}

// detachLease ends w's lease on h on w's UI goroutine, letting go of what
// the view holds of w's input first, and reports whether w had it. The view
// is not hidden: that waits for the present (applyHide).
func (h *nativeHost) detachLease(w *Window) bool {
	h.mu.Lock()
	if h.owner != w {
		h.mu.Unlock()
		return false
	}
	h.mu.Unlock()

	// So that the view carries no stuck key, hover or button to another window.
	h.input.releaseKeys()
	h.input.leavePointer()

	h.mu.Lock()
	if h.owner != w {
		h.mu.Unlock()
		return false
	}
	h.owner = nil
	h.gen++ // what the view reports to w from now on is stale
	h.mu.Unlock()

	// A view hidden with the focus would have it still when it is mounted
	// again, with ggui's focus elsewhere. It gives it back while it knows
	// the window yet.
	h.setViewFocused(false)
	h.view.nativeDetach()
	h.setFocusedState(false)
	w.natives.noteSlot(h, nativeSlot{pixels: h.slot.pixels, scale: h.slot.scale})
	return true
}

// detachFrom ends w's lease on h and hides the view at once, for a window
// closing or hiding, which presents nothing more.
func (h *nativeHost) detachFrom(w *Window) {
	if h.detachLease(w) {
		h.applyHide()
	}
}

// endLease ends h's lease, from any goroutine, for a view that ended what it
// showed: its owner forgets it on its UI goroutine (see dispatchUI). The
// input state the view had there is forgotten once, by that window or by the
// next to attach it, whichever comes first. It returns the window that had
// the lease and the last to have one.
func (h *nativeHost) endLease() (owner, lastOwner *Window) {
	owner, lastOwner, _ = h.endLeaseGen()
	return owner, lastOwner
}

// endLeaseGen ends h's lease like endLease and also returns the generation
// that just ended so callers can tear down only state belonging to that lease.
func (h *nativeHost) endLeaseGen() (owner, lastOwner *Window, endedGen uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	owner, lastOwner, endedGen = h.owner, h.lastOwner, h.gen
	h.gen++
	h.owner = nil
	h.inputStale = true
	return owner, lastOwner, endedGen
}

// endLeaseIf ends l, if it is h's lease still, on its window's UI goroutine.
func (h *nativeHost) endLeaseIf(l nativeLease) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.released || h.gen != l.gen || h.owner != l.w {
		return false
	}
	h.gen++
	h.owner = nil
	return true
}

// release ends h for good, from any goroutine, and reports the window that
// had the lease, the last to have one, and whether h was released before.
func (h *nativeHost) release() (owner, lastOwner *Window, already bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.released {
		return nil, nil, true
	}
	h.released = true
	owner, lastOwner = h.owner, h.lastOwner
	h.gen++
	h.owner = nil
	return owner, lastOwner, false
}

// end releases h, from any goroutine, and has its window forget it and paint
// what is there without it.
func (h *nativeHost) end() {
	owner, lastOwner, already := h.release()
	if already {
		return
	}
	h.dispatchUI(owner, lastOwner, func() {
		h.input.resetInput()
		if owner != nil {
			owner.natives.forget(h)
			owner.markDirty(dirtyOther)
		}
		h.setFocusedState(false)
	})
}

// resetStaleInput forgets, once, the input state of a lease endLease ended.
// The window that had it may run this only after another window has attached
// the view: attach runs it first then, and the late one leaves the new
// lease's pointer, keys and focus alone. UI goroutine only.
func (h *nativeHost) resetStaleInput() {
	h.mu.Lock()
	stale := h.inputStale
	h.inputStale = false
	h.mu.Unlock()
	if !stale {
		return
	}
	h.input.resetInput()
	h.setFocusedState(false)
}

// owners returns the window that holds h and the last that did.
func (h *nativeHost) owners() (owner, lastOwner *Window) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.owner, h.lastOwner
}

func (h *nativeHost) noteRefused(w *Window) {
	if w == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.released || slices.Contains(h.refused, w) {
		return
	}
	h.refused = append(h.refused, w)
}

func (h *nativeHost) clearRefused(w *Window) {
	if w == nil {
		return
	}
	h.mu.Lock()
	h.removeRefusedLocked(w)
	h.mu.Unlock()
}

func (h *nativeHost) removeRefusedLocked(w *Window) {
	for i := 0; i < len(h.refused); i++ {
		if h.refused[i] == w {
			h.refused[i] = h.refused[len(h.refused)-1]
			h.refused[len(h.refused)-1] = nil
			h.refused = h.refused[:len(h.refused)-1]
			return
		}
	}
}

func (h *nativeHost) wakeTargets() (owner, lastOwner *Window, waiting []*Window) {
	h.mu.Lock()
	defer h.mu.Unlock()
	owner, lastOwner = h.owner, h.lastOwner
	if len(h.refused) > 0 {
		waiting = slices.Clone(h.refused)
	}
	return owner, lastOwner, waiting
}

// isReleased reports whether h was released.
func (h *nativeHost) isReleased() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.released
}

// takesFocus reports whether the view has a use for the keyboard focus. One
// that has not is no stop for Tab, and leaves a click on it to what is around.
func (h *nativeHost) takesFocus() bool {
	if _, ok := h.view.(nativeFocuser); ok {
		return true
	}
	_, ok := h.view.(nativeKeyTaker)
	return ok
}

// takesPointer reports whether the view takes its pointer from ggui now.
func (h *nativeHost) takesPointer() bool {
	t, ok := h.view.(nativePointerTaker)
	return ok && t.nativePointerSink() != nil
}

// leasedTo reports whether w holds h now.
func (h *nativeHost) leasedTo(w *Window) bool {
	if w == nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return !h.released && h.owner == w
}

// genIs reports whether gen is h's lease generation still, whoever holds it.
func (h *nativeHost) genIs(gen uint64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return !h.released && h.gen == gen
}

// liveGen reports whether h is held, by any window, under lease gen.
func (h *nativeHost) liveGen(gen uint64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return !h.released && h.gen == gen && h.owner != nil
}

// lastMode is how h showed under its last lease, whoever holds it now.
func (h *nativeHost) lastMode() nativeMode {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.mode
}

// isLiveOn reports whether w holds h and the view has something to show.
func (h *nativeHost) isLiveOn(w *Window) bool {
	return h.leasedTo(w) && h.presentable()
}

// presentable reports whether the view may show (nativePresenter).
func (h *nativeHost) presentable() bool {
	if p, ok := h.view.(nativePresenter); ok {
		return p.nativePresentable()
	}
	return true
}

// pointerSink is where the pointer routed to h's slot in w goes, if the view
// takes it from ggui and shows there; w nil is any window that holds it.
func (h *nativeHost) pointerSink(w *Window) nativePointerSink {
	h.mu.Lock()
	ok := !h.released && h.owner != nil && (w == nil || h.owner == w)
	h.mu.Unlock()
	if !ok {
		return nil
	}
	t, _ := h.view.(nativePointerTaker)
	if t == nil || !h.presentable() {
		return nil
	}
	return t.nativePointerSink()
}

// keySink is where the keys of h's focused slot in w go: a texture view's,
// held by w (or any window when w is nil).
func (h *nativeHost) keySink(w *Window) nativeKeySink {
	h.mu.Lock()
	ok := !h.released && h.owner != nil && (w == nil || h.owner == w) && h.mode == nativeTexture
	h.mu.Unlock()
	if !ok {
		return nil
	}
	if t, _ := h.view.(nativeKeyTaker); t != nil {
		return t.nativeKeySink()
	}
	return nil
}

// cursor is the cursor the view asks for over its slot.
func (h *nativeHost) cursor() (CursorShape, bool) {
	if c, ok := h.view.(nativeCursorer); ok {
		return c.nativeCursor()
	}
	return CursorShapeDefault, false
}

// texture is the image a texture view's slot draws, nil for none yet.
func (h *nativeHost) texture() *ggfx.Image {
	if t, ok := h.view.(nativeTexturer); ok && !h.isReleased() && h.presentable() {
		return t.nativeTexture()
	}
	return nil
}

// fit is how the image a texture view's slot draws is placed in it.
func (h *nativeHost) fit() ImageFit {
	if f, ok := h.view.(nativeFitter); ok {
		return f.nativeFit()
	}
	return FitFill
}

func (h *nativeHost) setViewFocused(focused bool) {
	if f, ok := h.view.(nativeFocuser); ok {
		f.nativeSetFocused(focused)
	}
}

// applyPlace places the view on the main thread, if h is held under lease
// gen still: a present that comes late moves no view another frame placed.
func (h *nativeHost) applyPlace(gen uint64, p nativePlacement) {
	if !h.liveGen(gen) {
		return
	}
	p.gen = gen
	h.view.nativePlace(p)
}

// applyHide hides the view on the main thread, if no window holds it: a
// late present of the window that let it go never hides it in the one that
// took it since.
func (h *nativeHost) applyHide() {
	h.mu.Lock()
	hide := h.owner == nil || h.released
	h.mu.Unlock()
	if hide {
		h.view.nativePlace(nativePlacement{})
	}
}

// dispatchUI runs fn on the UI goroutine of owner, or of lastOwner when there
// is none, so that reactive writes and the input state never run on a worker
// after the lease ended. Called off the UI goroutine with that window (and
// its App) closed or closing, fn is dropped: detachFrom ran there already.
func (h *nativeHost) dispatchUI(owner, lastOwner *Window, fn func()) {
	target := owner
	if target == nil {
		target = lastOwner
	}
	if onUIGoroutine() {
		if target == nil || target.Closed() || runningLoop() == &target.frameLoop {
			fn()
			return
		}
		if target.tryPost(fn) {
			return
		}
		fn()
		return
	}
	if target != nil {
		if !target.Closed() && target.tryPost(fn) {
			return
		}
		if target.app != nil && target.app.tryPostApp(fn) {
			return
		}
		return
	}
	fn()
}

// onUIGoroutine reports whether the caller runs on a live UI loop's
// goroutine, where waiting for the web engine would wait forever.
func onUIGoroutine() bool {
	l := runningLoop()
	return l != nil && !l.closed
}

// runOnOwnerUI executes fn on w's UI thread (inline if already running inside
// w's frame/UI loop, or posted to w if called from another goroutine). If w is
// nil, fn runs directly; if w is already closed, fn is dropped when dropIfClosed
// is true.
func runOnOwnerUI(w *Window, dropIfClosed bool, fn func()) {
	if w == nil {
		if !dropIfClosed {
			fn()
		}
		return
	}
	if w.Closed() {
		return
	}
	if runningLoop() == &w.frameLoop {
		fn()
		return
	}
	w.Post(fn)
}

// wakeWindow asks w, if any and still open, for a whole frame. It is safe
// from any goroutine.
func wakeWindow(w *Window) {
	if w != nil && !w.Closed() {
		w.markDirty(dirtyOther)
	}
}

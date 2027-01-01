package ggui

import (
	"image"
	"math"
	"slices"
	"sync/atomic"

	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/region"
)

// paintedNativeSlot is recorded during a paint pass for each native view's
// slot painted.
type paintedNativeSlot struct {
	host          *nativeHost
	bounds        Rect // full unclipped viewport in logical window coords
	clip          Rect // visible clipped rect in logical window coords
	hitStart      int
	hitEnd        int
	holePunched   bool
	drewTexture   bool        // it drew the view's image, not the placeholder
	pixels        image.Point // see nativePlacement.pixels
	shown         Rect        // see Canvas.slotReach
	fullyOccluded bool
	occluders     []image.Rectangle
}

// underlaySink bridges a window's native slots to either a live ggwd/wdfx
// surface or a WindowProbe's test hooks.
type underlaySink struct {
	supportsUnderlay bool
	setOpaque        func(bool)
	syncNextPresent  func(func()) bool
	setPassThrough   func([]image.Rectangle)
	focusRenderView  func()
}

type mountedNativeSlot struct {
	host   *nativeHost
	gen    uint64
	mode   nativeMode
	bounds image.Rectangle
	pixels image.Point
	// shown is where a texture slot drew the view's image, as the last whole
	// frame painted it (Canvas.slotReach), and at the slot's bounds then.
	// It is empty while the slot shows the placeholder.
	shown   Rect
	at      Rect
	clip    image.Rectangle
	scale   float64
	visible bool // the view is shown; false for one mounted but not presentable
	// region is the part of clip nothing covers, as last placed. It is
	// replaced, never changed in place: the present hook reads the slice it
	// was handed on the main thread.
	region []image.Rectangle
}

type pendingNativeHide struct {
	host *nativeHost
	gen  uint64 // the sync that hides it; 0 until one is asked for
}

// nativeWindowHost manages the native views leased by a single Window.
// All fields except shortcuts, appliedSyncGen and invalidated are confined to
// the Window's UI thread.
type nativeWindowHost struct {
	sink            underlaySink
	mounted         map[*nativeHost]*mountedNativeSlot
	pendingHides    []pendingNativeHide
	drainers        []nativeDrainer // of the views in this window's slots; see nativeFramer
	drainersNext    []nativeDrainer // scratch of drainPainted
	leaving         []leavingDrainer
	refused         []*nativeHost // painted in the last whole frame, and would not attach
	hadSlots        bool
	lastOpaque      bool
	opaqueInit      bool
	lastPassThrough []image.Rectangle
	passThroughReg  region.IntRegion
	scratchReg      region.IntRegion
	scratchBuf      region.IntScratch
	needsSync       bool
	forcePTSync     bool
	wantSyncGen     uint64
	appliedSyncGen  atomic.Uint64
	shortcuts       atomic.Pointer[ShortcutSnapshot]
	// Cached underlaySink closures for the attached ggwd.Window so runFrameEvent
	// allocates zero closures per frame.
	cachedWin       *ggwd.Window
	setPassThrough  func([]image.Rectangle)
	focusRenderView func()
	// Version gate for shortcut snapshot publishing: avoids rebuilding and
	// publishing *ShortcutSnapshot when shortcuts, scope, escapes, and
	// inspector state have not changed since the last frame.
	snapValid        bool
	snapHasTrap      bool
	snapHasEscape    bool
	snapHasInspector bool
	snapInspectChord Chord
	snapMutGen       uint64
	snapAppVer       uint64
	snapPainted      []Chord
	// invalidated is set from the time a native view asks for its slot to be
	// painted again until the frame that will paint it takes the window's
	// dirt (Window.takeDirty), so that a view announcing sixty frames a
	// second marks the window dirty once for each one painted.
	invalidated atomic.Bool
	// slotNews is what the views' slots became in the frame being
	// reconciled, for tellSlots.
	slotNews []nativeSlotNews
	// framed is set when a view of the window announced a new frame
	// (nativeLease.frameReady), until takeFrames.
	framed atomic.Bool
	// testWindowHandle overrides nativeTarget.windowHandle when running under
	// a headless WindowProbe without an OS window.
	testWindowHandle uintptr
}

// nativeSlotNews is a slot to tell a nativeSlotter of.
type nativeSlotNews struct {
	host *nativeHost
	slot nativeSlot
}

// noteSlot notes that nh's slot is s now, for tellSlots.
func (h *nativeWindowHost) noteSlot(nh *nativeHost, s nativeSlot) {
	if _, ok := nh.view.(nativeSlotter); ok && nh.slot != s {
		nh.slot = s
		h.slotNews = append(h.slotNews, nativeSlotNews{host: nh, slot: s})
	}
}

// tellSlots tells the views what their slots became, once the window is done
// with them: what a view does then, ending itself or another, is its own.
func (h *nativeWindowHost) tellSlots() {
	news := h.slotNews
	h.slotNews = nil
	for _, n := range news {
		if !n.host.isReleased() {
			n.host.view.(nativeSlotter).nativeSlotChanged(n.slot)
		}
	}
}

// toShow reports whether w, in state, is to be on the screen. Visible is not
// asked: the platform shows a window once its first frame is there, and that
// frame would tell its views they are out of sight.
func (w *Window) toShow(state WindowState) bool {
	return !w.cfg.Hidden && state != WindowMinimized
}

// noteShown tells the views in the window's slots whether it is on the
// screen: it was minimized, or is back. UI goroutine.
func (h *nativeWindowHost) noteShown(shown bool) {
	for nh := range h.mounted {
		s := nh.slot
		s.visible = shown
		h.noteSlot(nh, s)
	}
	h.tellSlots()
}

// leavingDrainer is a drainer none of whose views the window shows any more,
// and how many more frames it is called around.
type leavingDrainer struct {
	d      nativeDrainer
	frames int
}

// leavingFrames is for how many whole frames a drainer is called once its
// last view went, the frame without the view being the first: it may free an
// image two calls after it was replaced.
const leavingFrames = 2

// takeFrames appends to asked the slots whose views announced a new frame,
// where they are now, and reports whether one of them can only be painted
// whole, as it did not draw its view the last time.
func (h *nativeWindowHost) takeFrames(asked []Rect) ([]Rect, bool) {
	if !h.framed.Swap(false) {
		return asked, false
	}
	whole := false
	for _, m := range h.mounted {
		if m.host.framed.Swap(0) != m.gen {
			continue
		}
		if m.shown.Empty() {
			whole = true
		} else {
			asked = append(asked, m.shown)
		}
	}
	return asked, whole
}

// invalidate asks w, whose host h is, for a whole frame because a native
// view has something new to show: a frame, a cursor, or itself, now
// presentable. It may be called from any goroutine and does no more than mark
// the window dirty and wake its loop, once for all the calls that come before
// the frame is painted.
func (h *nativeWindowHost) invalidate(w *Window) {
	if h.invalidated.CompareAndSwap(false, true) {
		wakeWindow(w)
	}
}

// drainOnPaint lets the views that stage frames for the UI goroutine
// (nativeFramer) take them up. See there for when it is called.
func (h *nativeWindowHost) drainOnPaint() {
	for _, d := range h.drainers {
		d.drainFrame()
	}
	for _, l := range h.leaving {
		l.d.drainFrame()
	}
}

// drainsNative reports whether w calls the drainer of h around its frames
// now. It does not know that of a view it paints for the first time.
func (w *Window) drainsNative(h *nativeHost) bool {
	if w == nil {
		return false
	}
	f, ok := h.view.(nativeFramer)
	return ok && slices.Contains(w.natives.drainers, f.nativeFrameDrainer(w))
}

// refusesNative reports whether another window has h, which would not attach
// in w when w last painted its slot: what it shows is not w's to draw. A view
// no window has, as a WebView that crashed, is not refused: what it left with
// its drainer is still to be let go of.
func (w *Window) refusesNative(h *nativeHost) bool {
	if w == nil || !slices.Contains(w.natives.refused, h) {
		return false
	}
	owner, _ := h.owners()
	return owner != nil && owner != w
}

// drainPainted calls the drainers of the views painted in slots, and those
// whose last view went, which the window lets go of after leavingFrames: a
// window that shows one view after another keeps none of those gone.
func (h *nativeWindowHost) drainPainted(w *Window, slots []paintedNativeSlot) {
	next := h.drainersNext[:0]
	for i := range slots {
		f, ok := slots[i].host.view.(nativeFramer)
		if !ok || w.refusesNative(slots[i].host) {
			continue
		}
		if d := f.nativeFrameDrainer(w); d != nil && !slices.Contains(next, d) {
			next = append(next, d)
		}
	}
	h.leaving = slices.DeleteFunc(h.leaving, func(l leavingDrainer) bool { return slices.Contains(next, l.d) })
	h.leaveDrainersBut(next)
	clear(h.drainers)
	h.drainers, h.drainersNext = next, h.drainers[:0]
	h.drainOnPaint()
	for i := range h.leaving {
		h.leaving[i].frames--
	}
	h.leaving = slices.DeleteFunc(h.leaving, func(l leavingDrainer) bool { return l.frames <= 0 })
	if len(h.leaving) > 0 {
		wakeWindow(w)
	}
}

// meetDrainer calls the drainer of nh, whose slot w painted, if drainPainted
// did not: another window had nh until this frame.
func (h *nativeWindowHost) meetDrainer(w *Window, nh *nativeHost) {
	f, ok := nh.view.(nativeFramer)
	if !ok {
		return
	}
	d := f.nativeFrameDrainer(w)
	if d == nil || slices.Contains(h.drainers, d) {
		return
	}
	h.leaving = slices.DeleteFunc(h.leaving, func(l leavingDrainer) bool { return l.d == d })
	h.drainers = append(h.drainers, d)
	d.drainFrame()
}

// leaveDrainersBut has the window's drainers that are not in stay leave.
func (h *nativeWindowHost) leaveDrainersBut(stay []nativeDrainer) {
	for _, d := range h.drainers {
		if !slices.Contains(stay, d) {
			h.leaving = append(h.leaving, leavingDrainer{d: d, frames: leavingFrames})
		}
	}
}

// windowMoved tells the mounted native views that need to know
// (nativeWindowMover) that the window moved on screen. UI thread only.
func (h *nativeWindowHost) windowMoved() {
	for _, sl := range h.mounted {
		if !sl.host.liveGen(sl.gen) {
			continue
		}
		if mv, ok := sl.host.view.(nativeWindowMover); ok {
			mv.nativeWindowMoved()
		}
	}
}

func (h *nativeWindowHost) activeOrPrevious() bool {
	return len(h.mounted) > 0 || h.hadSlots || h.drains() || h.needsSync || len(h.pendingHides) > 0 || h.forcePTSync || h.appliedSyncGen.Load() < h.wantSyncGen
}

// drains reports whether the window has drainers to call or to let go of.
func (h *nativeWindowHost) drains() bool { return len(h.drainers) > 0 || len(h.leaving) > 0 }

func (h *nativeWindowHost) pendingResync() bool {
	return h.needsSync || len(h.pendingHides) > 0 || h.forcePTSync || h.appliedSyncGen.Load() < h.wantSyncGen
}

// forget removes nh from this window's mounted views (UI thread only) and
// marks the window as needing a full sync on the next frame, so that a view
// that ended or moved never leaves a stale transparent hole behind.
func (h *nativeWindowHost) forget(nh *nativeHost) {
	if h.mounted != nil {
		if _, ok := h.mounted[nh]; ok {
			delete(h.mounted, nh)
			h.needsSync = true
		}
	}
}

func (h *nativeWindowHost) forgetGen(nh *nativeHost, gen uint64) {
	if h.mounted != nil {
		if m, ok := h.mounted[nh]; ok && m.gen == gen {
			delete(h.mounted, nh)
			h.needsSync = true
		}
	}
}

func (h *nativeWindowHost) pointInPassThrough(pt Point) bool {
	if h.passThroughReg.Empty() {
		return false
	}
	return h.passThroughReg.ContainsPoint(image.Pt(int(math.Floor(pt.X)), int(math.Floor(pt.Y))))
}

func (h *nativeWindowHost) shortcutSnapshot() *ShortcutSnapshot {
	if s := h.shortcuts.Load(); s != nil {
		return s
	}
	return emptyShortcutSnapshot
}

func (h *nativeWindowHost) publishShortcutSnapshot(in *inputState, hasInspector bool, inspectChord Chord) {
	scope, hasTrap, hasEscape := shortcutTrapAndEscape(in)
	mutGen := shortcutMutGen.Load()
	var appVer uint64
	if in != nil && in.appChords != nil {
		appVer = in.appChords.version()
	}
	var painted []paintedShortcut
	if in != nil {
		painted = in.painted
	}
	if h.snapValid &&
		h.snapHasTrap == hasTrap &&
		h.snapHasEscape == hasEscape &&
		h.snapHasInspector == hasInspector &&
		(!hasInspector || h.snapInspectChord == inspectChord) &&
		h.snapMutGen == mutGen &&
		h.snapAppVer == appVer &&
		samePaintedChords(h.snapPainted, painted, scope) {
		return
	}
	h.shortcuts.Store(buildShortcutSnapshot(in, hasInspector, inspectChord))
	h.snapValid = true
	h.snapHasTrap = hasTrap
	h.snapHasEscape = hasEscape
	h.snapHasInspector = hasInspector
	h.snapInspectChord = inspectChord
	h.snapMutGen = mutGen
	h.snapAppVer = appVer
	h.snapPainted = h.snapPainted[:0]
	for _, p := range painted {
		if scope != nil && p.scope != scope {
			continue
		}
		h.snapPainted = append(h.snapPainted, p.chord)
	}
}

// detachAll hides all leased native views and releases their leases, without
// ending them. Called on window close and hide (UI thread only).
func (h *nativeWindowHost) detachAll(w *Window, sink underlaySink) {
	if len(h.mounted) > 0 {
		hosts := make([]*nativeHost, 0, len(h.mounted))
		for nh := range h.mounted {
			hosts = append(hosts, nh)
		}
		clear(h.mounted)
		for _, nh := range hosts {
			nh.detachFrom(w)
		}
	}
	if len(h.refused) > 0 {
		for _, nh := range h.refused {
			nh.clearRefused(w)
		}
		clear(h.refused)
		h.refused = h.refused[:0]
	}
	// A hide queued for a present that has not run will not run now: the
	// window is closing or hidden and presents nothing more, and the next
	// frame after a Show starts from an empty queue. Hide those views here,
	// or one unmounted in the last frame stays showing over the window, or
	// over the one it is mounted in next. applyHide leaves alone a view
	// another window has since taken.
	if len(h.pendingHides) > 0 {
		for _, ph := range h.pendingHides {
			ph.host.applyHide()
		}
		clear(h.pendingHides)
		h.pendingHides = h.pendingHides[:0]
	}
	defer h.tellSlots()
	// A window shown again calls the drainers of the views it had as any
	// whose view went; one that closes paints no more, and keeps none.
	h.leaveDrainersBut(nil)
	clear(h.drainers)
	h.drainers = h.drainers[:0]
	if w.releasing.Load() {
		h.leaving = nil
	}
	h.hadSlots = false
	h.needsSync = true
	h.forcePTSync = true
	h.wantSyncGen++
	h.appliedSyncGen.Store(h.wantSyncGen)
	if len(h.lastPassThrough) > 0 {
		h.lastPassThrough = nil
		h.passThroughReg.Reset()
		if sink.setPassThrough != nil {
			sink.setPassThrough(nil)
		}
	}
	if sink.setOpaque != nil {
		if !h.opaqueInit || !h.lastOpaque {
			h.opaqueInit = true
			h.lastOpaque = true
			sink.setOpaque(true)
		}
	} else {
		// Could not apply opacity while hidden/closing; invalidate cache so the
		// next frame after Show() restores opaque=true if no slots are mounted.
		h.opaqueInit = false
	}
}

// windowUnderlaySink constructs an underlaySink for a live ggwd.Window + wdfx.View.
func (w *Window) windowUnderlaySink(nw *ggwd.Window, supportsUnderlay bool, setOpaque func(bool), syncNextPresent func(func()) bool) underlaySink {
	sink := underlaySink{
		supportsUnderlay: supportsUnderlay,
		setOpaque:        setOpaque,
		syncNextPresent:  syncNextPresent,
	}
	if nw != nil {
		if w.natives.cachedWin != nw {
			w.natives.cachedWin = nw
			w.natives.setPassThrough = func(rects []image.Rectangle) {
				native.SetPassThroughRects(nw, rects)
			}
			w.natives.focusRenderView = func() {
				native.FocusRenderView(nw)
			}
		}
		sink.setPassThrough = w.natives.setPassThrough
		sink.focusRenderView = w.natives.focusRenderView
	}
	return sink
}

func (w *Window) nativeTarget(scale float64) nativeTarget {
	t := nativeTarget{
		platform: native.CurrentPlatform(),
		scale:    scale,
	}
	if nw := w.window.Load(); nw != nil {
		t.windowHandle = native.Handle(nw)
		t.contentView = native.ContentView(nw)
		t.renderView = native.RenderView(nw)
	} else if w.natives.testWindowHandle != 0 {
		t.platform = native.PlatformUnknown
		t.windowHandle = w.natives.testWindowHandle
	}
	return t
}

// onNativeFocused synchronizes ggui focus and IME state when a native view
// gains OS focus (for example from a user click inside the hole). UI thread only.
func (w *Window) onNativeFocused(h *nativeHost) {
	// Cancel any active ggui text-input / IME session and clear held modifiers
	// so keys never stick across the ggui -> native view focus boundary.
	w.input.ime.disable()
	w.keyboard.Reset()
	if h != nil && h.input != nil && !h.input.inFlight.Load() {
		w.input.pendingFocus = h.input
		w.input.applyPendingFocus()
	}
}

// onNativeKey dispatches a shortcut chord intercepted from a focused native
// view through ggui's standard key path once and resets held keyboard state
// so neither the key nor its modifiers can stick after the view eats keyUp.
func (w *Window) onNativeKey(key KeyboardKey, mods Mods, repeat bool) {
	w.onKeyEvent(ggwd.KeyEvent{
		Key:       key,
		Pressed:   true,
		Repeat:    repeat,
		Modifiers: mods,
	})
	w.keyboard.Reset()
}

// ShortcutSnapshot returns the immutable keyboard shortcut snapshot from the
// last frame, for native views deciding whether to intercept a chord.
func (w *Window) ShortcutSnapshot() *ShortcutSnapshot {
	return w.natives.shortcutSnapshot()
}

// attachPendingUnderlaySlots attaches the views newly painted in this frame
// before the frame is published, so that drawWhole can paint again ONCE and
// punch the holes of underlays in exact Z-order, with no blank or placeholder
// frame (and still fall back to the opaque placeholder if attaching fails).
func (w *Window) attachPendingUnderlaySlots(fs *frameState, scale float64) bool {
	if len(fs.nativeSlots) == 0 || !w.natives.sink.supportsUnderlay {
		return false
	}
	target := w.nativeTarget(scale)
	again := false
	for i := range fs.nativeSlots {
		sl := &fs.nativeSlots[i]
		if sl.holePunched || sl.host == nil {
			continue
		}
		mode, _, attached, ok := sl.host.attach(w, target, true)
		if !ok {
			continue
		}
		switch {
		case mode == nativeUnderlay && sl.host.presentable():
			// A view not presentable yet gets no hole, so painting again
			// would only paint the placeholder again: its invalidation
			// brings the frame that punches one.
			again = true
		case mode == nativeTexture && attached:
			// It drew its placeholder before it had a texture.
			wakeWindow(w)
		}
	}
	return again
}

// reconcileNativeViews synchronizes mounted native views, pass-through hit
// rects, surface opacity, and synchronized main-thread presents after a whole
// paint pass. All map and reactive state updates stay on the UI thread; the
// hook handed to SyncNextPresent performs ONLY idempotent, lease-guarded
// native calls.
func (w *Window) reconcileNativeViews(fs *frameState, scale float64, sink underlaySink) {
	// Publish the latest immutable shortcut snapshot (including inspector chord)
	// only when shortcuts, focus trap, overlay escapes, or inspector state changed.
	w.natives.publishShortcutSnapshot(&w.input, w.cfg.Inspector != "", w.inspectChord)

	if len(w.natives.pendingHides) > 0 {
		applied := w.natives.appliedSyncGen.Load()
		w.natives.pendingHides = slices.DeleteFunc(w.natives.pendingHides, func(ph pendingNativeHide) bool {
			return ph.gen != 0 && ph.gen <= applied
		})
	}

	slots := fs.nativeSlots
	if len(slots) == 0 && len(w.natives.mounted) == 0 && !w.natives.hadSlots && !w.natives.pendingResync() && !w.natives.drains() {
		return
	}

	defer w.natives.tellSlots()

	// The slots have painted: what a view staged for this frame's paint is
	// drawn, and what the paint replaced can go.
	w.natives.drainPainted(w, slots)

	prevRefused := w.natives.refused
	refused := make([]*nativeHost, 0, len(prevRefused))
	target := w.nativeTarget(scale)
	// What is composed as a visual is no window that the OS could aim the
	// pointer at: ggui keeps it.
	composed := target.compositionHost() != nil
	seen := make(map[*nativeHost]bool, len(slots))

	type showCmd struct {
		host *nativeHost
		gen  uint64
		p    nativePlacement
	}

	var (
		passThrough    []image.Rectangle
		underlayActive bool
		shows          []showCmd
		hides          []*nativeHost
		stateChanged   = w.natives.pendingResync()
	)

	if w.natives.mounted == nil && len(slots) > 0 {
		w.natives.mounted = make(map[*nativeHost]*mountedNativeSlot, len(slots))
	}

	for i := range slots {
		sl := &slots[i]
		nh := sl.host
		if nh == nil {
			continue
		}

		// Subtract any hit regions registered AFTER this slot (popovers, modals,
		// dropdowns, menus — including transparent click-away backdrops).
		fullBounds := rectToImageRect(sl.bounds)
		clipRect := rectToImageRect(sl.clip)
		occs := sl.occluders
		for hi := sl.hitEnd; hi < len(fs.hits); hi++ {
			hr := rectToImageRect(fs.hits[hi].rect)
			if !hr.Empty() && hr.Overlaps(clipRect) {
				occs = append(occs, hr)
			}
		}

		if nh.isReleased() {
			continue
		}
		mode, gen, attached, ok := nh.attach(w, target, sink.supportsUnderlay)
		if ok && mode == nativeUnderlay && !sink.supportsUnderlay {
			// The surface lost its underlay: let the view go, and the slot
			// keeps its placeholder.
			continue
		}
		// A view painted is kept, even one that would not attach now: its
		// hide, if one is pending, would hide what it shows next.
		seen[nh] = true
		if !ok {
			refused = append(refused, nh)
			if sl.drewTexture {
				wakeWindow(w)
			}
			continue
		}
		w.natives.meetDrainer(w, nh)
		if attached && mode == nativeTexture {
			// The slot painted before it had this view: paint it again, to
			// draw what the view has and to register the regions that
			// forward it the pointer. (An underlay attaches before its
			// frame is published; see attachPendingUnderlaySlots.)
			wakeWindow(w)
		}

		// reveal says whether this frame shows the view. An underlay shows
		// through the hole the paint punched, which it punched only for a
		// view presentable then; a texture is drawn whenever the view has
		// one. A view not revealed stays mounted, so that its lease is
		// released like any other's, but hidden under the opaque placeholder
		// with no pass-through, until its invalidation brings a frame that
		// reveals it.
		presentable := nh.presentable()
		reveal := presentable
		if mode == nativeUnderlay {
			reveal = sl.holePunched
			if !reveal && presentable {
				// It became presentable, or was attached, after the paint
				// that would have punched its hole: paint again.
				wakeWindow(w)
			}
		}

		prev := w.natives.mounted[nh]
		if prev == nil {
			prev = &mountedNativeSlot{host: nh, gen: gen, mode: mode}
			w.natives.mounted[nh] = prev
			stateChanged = true
		}

		// A view that takes its pointer input from ggui is handed what ggui's
		// hit-testing routes to its slot (nativeInput.HandlePointer), so the
		// OS must not route the pointer past ggui there.
		forwardsPointer := nh.takesPointer()
		var regionRects []image.Rectangle
		if reveal {
			regionRects = subtractRectsWith(&w.natives.scratchReg, &w.natives.scratchBuf, clipRect, occs)
		}
		if reveal && mode == nativeUnderlay {
			underlayActive = true
			if !forwardsPointer && !composed {
				passThrough = append(passThrough, regionRects...)
			}
		}

		pixels := sl.pixels
		prev.shown, prev.at = Rect{}, sl.bounds
		if mode == nativeTexture {
			if sl.drewTexture {
				prev.shown = sl.shown
			}
			if sl.drewTexture != (nh.texture() != nil) {
				// The view got its first image, or lost the one it had, once
				// the slot had painted: paint what it has now, and register
				// what forwards it the pointer.
				wakeWindow(w)
			}
		}

		sameRegion := slices.Equal(prev.region, regionRects)
		if nh.syncRequested.Swap(false) || prev.gen != gen || prev.bounds != fullBounds || prev.pixels != pixels || prev.clip != clipRect || prev.scale != scale ||
			prev.visible != reveal || !sameRegion {
			stateChanged = true
			prev.gen = gen
			prev.mode = mode
			prev.bounds = fullBounds
			prev.pixels = pixels
			prev.clip = clipRect
			prev.scale = scale
			prev.visible = reveal
			if !sameRegion {
				if len(regionRects) == 0 {
					prev.region = nil
				} else {
					prev.region = slices.Clone(regionRects)
				}
			}
		}

		w.natives.noteSlot(nh, nativeSlot{pixels: pixels, scale: scale, visible: w.toShow(reactive.Peek(w.state))})

		// Always capture the full desired state for idempotent main-thread application.
		shows = append(shows, showCmd{
			host: nh,
			gen:  gen,
			p: nativePlacement{
				bounds:  fullBounds,
				pixels:  pixels,
				clip:    clipRect,
				region:  prev.region,
				scale:   scale,
				visible: reveal,
			},
		})
	}

	for _, nh := range prevRefused {
		if !slices.Contains(refused, nh) {
			nh.clearRefused(w)
		}
	}
	w.natives.refused = refused

	// Drop any pending hides for views that were remounted in this window.
	if len(w.natives.pendingHides) > 0 {
		w.natives.pendingHides = slices.DeleteFunc(w.natives.pendingHides, func(ph pendingNativeHide) bool {
			return seen[ph.host]
		})
	}

	// Release leases synchronously on the UI thread for any previously mounted
	// view NOT painted this frame (scroll-out, tab switch, or unavailable).
	for nh := range w.natives.mounted {
		if seen[nh] {
			continue
		}
		delete(w.natives.mounted, nh)
		stateChanged = true
		// Release the lease and focus on the UI thread now; pass ONLY the
		// guarded native hide to the main-thread present hook.
		nh.detachLease(w)
		already := slices.ContainsFunc(w.natives.pendingHides, func(ph pendingNativeHide) bool {
			return ph.host == nh
		})
		if !already {
			w.natives.pendingHides = append(w.natives.pendingHides, pendingNativeHide{host: nh})
		}
	}

	w.natives.hadSlots = len(w.natives.mounted) > 0

	// Toggle surface opacity dynamically: non-opaque ONLY while at least one
	// underlay slot is mounted on this window.
	wantOpaque := !underlayActive
	if !w.natives.opaqueInit || w.natives.lastOpaque != wantOpaque {
		w.natives.opaqueInit = true
		w.natives.lastOpaque = wantOpaque
		stateChanged = true
		if sink.setOpaque != nil {
			sink.setOpaque(wantOpaque)
		}
	}

	passThroughChanged := !slices.Equal(w.natives.lastPassThrough, passThrough)
	if passThroughChanged {
		stateChanged = true
		if len(passThrough) == 0 {
			w.natives.lastPassThrough = nil
			w.natives.passThroughReg.Reset()
		} else {
			w.natives.lastPassThrough = append(w.natives.lastPassThrough[:0], passThrough...)
			w.natives.passThroughReg.SetRects(w.natives.lastPassThrough, &w.natives.scratchBuf)
		}
	}

	if stateChanged {
		w.natives.needsSync = false
		w.natives.wantSyncGen++
		syncGen := w.natives.wantSyncGen
		for i := range w.natives.pendingHides {
			if w.natives.pendingHides[i].gen == 0 {
				w.natives.pendingHides[i].gen = syncGen
			}
			hides = append(hides, w.natives.pendingHides[i].host)
		}

		// Immutable snapshot of pass-through rects so the main-thread present
		// hook commits hit-testing in lockstep with the newly presented pixels.
		var ptSnapshot []image.Rectangle
		if len(w.natives.lastPassThrough) > 0 {
			ptSnapshot = make([]image.Rectangle, len(w.natives.lastPassThrough))
			copy(ptSnapshot, w.natives.lastPassThrough)
		}
		setPT := sink.setPassThrough
		syncPT := passThroughChanged || w.natives.forcePTSync || w.natives.appliedSyncGen.Load() < syncGen-1
		w.natives.forcePTSync = false

		// Pure native, idempotent, lease-guarded hook: NO reactive.Set, NO
		// mounted-map writes, NO detachFrom.
		apply := func() {
			for _, nh := range hides {
				nh.applyHide()
			}
			for _, s := range shows {
				s.host.applyPlace(s.gen, s.p)
			}
			for {
				cur := w.natives.appliedSyncGen.Load()
				if syncGen <= cur {
					return
				}
				if w.natives.appliedSyncGen.CompareAndSwap(cur, syncGen) {
					break
				}
			}
			if syncPT && setPT != nil {
				setPT(ptSnapshot)
			}
		}

		if sink.syncNextPresent == nil || !sink.syncNextPresent(apply) {
			apply()
		}
	}
}

// nativeViewReached is why a frame is painted whole for a native view's slot.
const nativeViewReached = "native view"

// reachedBy reports whether a frame that paints damage alone may touch a
// mounted slot it cannot paint: damage lies over an underlay's hole or right
// beside it, where rounding to pixels may take it in, or over a texture slot
// that showed its placeholder.
func (h *nativeWindowHost) reachedBy(damage []Rect) bool {
	for _, m := range h.mounted {
		if m.mode == nativeTexture && !m.shown.Empty() {
			continue
		}
		if slices.ContainsFunc(damage, func(d Rect) bool { return rectToImageRect(d.Grow(2)).Overlaps(m.clip) }) {
			return true
		}
	}
	return false
}

// texturesUnder returns asked with every texture slot damage reaches and does
// not cover added, and whether that added any: a slot is painted all of it
// or not at all, for the image it draws may be another than the one the rest
// of it shows.
func (h *nativeWindowHost) texturesUnder(damage, asked []Rect) ([]Rect, bool) {
	added := false
	for _, m := range h.mounted {
		if m.shown.Empty() || !slices.ContainsFunc(damage, m.shown.Overlaps) || heldBy(damage, m.shown) {
			continue
		}
		if !added {
			asked, added = slices.Clone(asked), true
		}
		asked = append(asked, m.shown)
	}
	return asked, added
}

// showsTextureIn reports whether damage reaches a texture slot.
func (h *nativeWindowHost) showsTextureIn(damage []Rect) bool {
	for _, m := range h.mounted {
		if !m.shown.Empty() && slices.ContainsFunc(damage, m.shown.Overlaps) {
			return true
		}
	}
	return false
}

// repainted reports whether slots, painted by a frame that paints damage
// alone, are the texture slots the last whole frame left there, each where
// it was and clipped as it was: nothing is to be attached, placed, let go or
// registered anew.
func (h *nativeWindowHost) repainted(slots []paintedNativeSlot, damage []Rect) bool {
	for nh, m := range h.mounted {
		if !m.shown.Empty() && slices.ContainsFunc(damage, m.shown.Overlaps) &&
			!slices.ContainsFunc(slots, func(sl paintedNativeSlot) bool { return sl.host == nh }) {
			return false
		}
	}
	for i := range slots {
		sl := &slots[i]
		m := h.mounted[sl.host]
		if m == nil || !sl.drewTexture || !sl.host.liveGen(m.gen) ||
			sl.shown != m.shown || sl.bounds != m.at || sl.pixels != m.pixels {
			return false
		}
	}
	return true
}

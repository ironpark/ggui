package ggui

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// OverlayLayer orders overlays rendered by the window/probe built-in OverlayHost.
// Higher layers always render and receive input above lower layers regardless of
// insertion order.
type OverlayLayer int

const (
	// LayerPopover hosts anchored popovers, menus, and flyouts.
	LayerPopover OverlayLayer = 10
	// LayerSheet hosts edge-docked sheets and drawers.
	LayerSheet OverlayLayer = 20
	// LayerModal hosts modal dialogs and confirmation alerts.
	LayerModal OverlayLayer = 30
	// LayerNotice hosts non-modal toast notifications above modals.
	LayerNotice OverlayLayer = 40
	// LayerInspector hosts developer tools (such as the widget inspector) above
	// all user overlays.
	LayerInspector OverlayLayer = 50
)

// OverlaySpec is a pure-data specification describing an overlay hosted by a
// Window or Probe's built-in 5-layer OverlayHost.
type OverlaySpec struct {
	Layer          OverlayLayer
	Modal          bool          // opaque to pointer events below
	TrapFocus      bool          // traps keyboard focus inside overlay
	Scrim          color.Color   // optional backdrop scrim; an EnvColor has the presenter's value
	DismissOnEsc   bool          // Esc closes overlay
	DismissOnScrim bool          // clicking scrim closes overlay
	Duration       time.Duration // >0: FrameClock-driven auto-expiration (e.g. Toast)
	OnDismiss      func()
	Leave          OverlayLeave // how it goes once it is dismissed
	Build          func(close func()) Widget
}

// OverlayLeave is how an overlay goes once it is dismissed: what it showed
// fades out, and shrinks where Scale says so, beneath the overlays that are
// still up. It has gone for everything else by then: OnDismiss has run, the
// handle is not Active, it takes no input, no focus and no keys, and the
// overlays that Build.Present put up from within it are taken off.
//
// What it showed is held as it was laid out last: no effect in it runs again,
// nothing in it is built or laid out again, and the signals that OnDismiss
// clears do not reach it that way. It is still painted in each frame of the
// fade, so a widget whose Paint reads state sees that state as it is then. Its
// cleanups run when it is not seen any more, and its widgets are mounted until
// then: Build.Present takes it off as it opens again, and a Build given to
// UI.Present should make new widgets rather than return the same ones.
//
// The zero value takes it off at once, as does reduced motion, and the window
// or the component that presented it going away.
type OverlayLeave struct {
	// Duration is how long what it showed is still seen.
	Duration time.Duration
	// Easing is the curve of the fade and the scale, EaseOut when nil.
	Easing Easing
	// Scale is the size it shrinks to about the middle of the window. 0
	// leaves it at its size.
	Scale float64
	// Scrim is how long the scrim takes to fade, Duration when it is 0. It
	// counts for nothing in an overlay that has no scrim.
	Scrim time.Duration
}

// OverlaySeal is embedded by external packages (such as package ui) to seal
// value-fluent Overlay implementations without implementing Widget.
type OverlaySeal struct{}

func (OverlaySeal) sealedOverlay() {}

// Overlay is a non-Widget value presented on a Window or Probe's built-in
// 5-layer OverlayHost via Build.Present or UI.Present.
type Overlay interface {
	OverlaySpec() OverlaySpec
	sealedOverlay()
}

type overlayValue struct {
	OverlaySeal
	spec OverlaySpec
}

func (o overlayValue) OverlaySpec() OverlaySpec { return o.spec }

// NewOverlay constructs an immutable Overlay from spec. It panics if spec.Build
// is nil.
func NewOverlay(spec OverlaySpec) Overlay {
	if spec.Build == nil {
		panic("ggui: NewOverlay requires a non-nil Build function")
	}
	if spec.Layer == 0 {
		spec.Layer = LayerModal
	}
	return overlayValue{spec: spec}
}

// overlayLayerIndexKey carries an overlay's zero-based stacking index within
// its OverlayLayer (for example, stacking multiple LayerNotice toasts).
var overlayLayerIndexKey = NewEnvKey[int]("overlay layer index")

// overlayNoticeOffsetKey carries the cumulative Y offset (in logical pixels)
// accumulated from newer LayerNotice entries so variable-height notices stack
// without overlapping.
var overlayNoticeOffsetKey = NewEnvKey[float64]("overlay notice offset")

// overlayExpiresAtKey and overlayDurationKey carry FrameClock expiration
// metadata for timed overlays (such as Toast.Countdown).
var (
	overlayExpiresAtKey = NewEnvKey[time.Time]("overlay expires at")
	overlayDurationKey  = NewEnvKey[time.Duration]("overlay duration")
)

type overlayMountInfo struct {
	entry      *overlayEntry
	owner      *reactive.Computation
	outerCache *CachedWidget
}

var overlayMountKey = NewEnvKey[overlayMountInfo]("overlayMount")

// OverlayLayerIndex returns the zero-based stacking index of the currently
// laying-out or painting overlay within its OverlayLayer.
func OverlayLayerIndex(env Env) int {
	idx, _ := env.Get(overlayLayerIndexKey)
	return idx
}

// OverlayNoticeOffset returns the cumulative vertical stacking offset in
// logical pixels for the current LayerNotice overlay.
func OverlayNoticeOffset(env Env) float64 {
	off, _ := env.Get(overlayNoticeOffsetKey)
	return off
}

// OverlayExpiry returns the FrameClock expiration instant and total duration
// for a timed overlay, or zero values for persistent overlays.
func OverlayExpiry(env Env) (expiresAt time.Time, duration time.Duration) {
	expiresAt, _ = env.Get(overlayExpiresAtKey)
	duration, _ = env.Get(overlayDurationKey)
	return expiresAt, duration
}

// OverlayNoticeSizer is optionally implemented by a LayerNotice overlay's root
// widget to report its actual card height and preferred inter-notice gap for
// cumulative non-overlapping stacking.
type OverlayNoticeSizer interface {
	OverlayNoticeSize() (height, gap float64)
}

// CanvasOverlay is a low-level imperative overlay drawn over the finished frame
// (such as the widget inspector or a debug readout) that may intercept raw
// frame input before widgets.
type CanvasOverlay interface {
	// Paint draws over the finished frame. dst covers the whole window.
	Paint(dst *Canvas)
	// Input is offered the frame's input before the widgets, and reports
	// whether it took it, in which case no widget sees it. It is not
	// offered while a widget holds a press, so an app drag finishes where
	// it started.
	Input(in OverlayInput) bool
	// Cursor is the mouse cursor the overlay wants at p, if any.
	Cursor(p Point) (CursorShape, bool)
}

// OverlayInput is one frame's input as a CanvasOverlay sees it.
type OverlayInput struct {
	Pos      Point
	Down, Up []MouseButton
	Wheel    Point
	Keys     []KeyboardKey // just pressed, plus repeats of held keys
	Text     string
	Mods     Mods
}

// overlayInput is the frame's input in the form a CanvasOverlay takes.
func overlayInput(f frameInput) OverlayInput {
	return OverlayInput{Pos: f.pos, Down: f.down, Up: f.up, Wheel: f.wheel, Keys: f.keys, Text: f.text, Mods: f.mods}
}

// SetOverlay installs a low-level CanvasOverlay over the window, or removes it
// when o is nil. The widget inspector runs on LayerInspector independently and
// does not overwrite the user CanvasOverlay installed here.
func (w *Window) SetOverlay(o CanvasOverlay) { w.overlay = o }

// overlayHost is the built-in 5-layer overlay manager embedded in every
// frameLoop (both Window and Probe).
type overlayHost struct {
	loop      *frameLoop
	entries   []*overlayEntry
	leaving   []*overlayEntry // dismissed, and still seen for their Leave
	layoutBuf []*overlayEntry
	paintBuf  []*overlayEntry
	nextID    uint64
	rev       uint64
}

type overlayEntry struct {
	SlotScope

	host             *overlayHost
	presenter        *reactive.Computation // the owner of the Build.Present that put it up
	id               uint64
	order            uint64
	spec             OverlaySpec
	envFn            func() (Env, bool)
	fallbackEnv      Env
	hasFallback      bool
	entryOwner       *reactive.Computation
	dispose          func()
	buildOwner       *reactive.Computation
	buildDispose     func()
	closeFn          func()
	paintBodyFn      func(*Canvas)
	paintViewport    Rect
	paintContent     Rect
	widget           Widget
	size             Size
	noticeOffset     float64
	building         bool
	dismissed        bool
	laid             bool      // widget was laid out
	leaving          bool      // dismissed, and in host.leaving
	left             time.Time // the frame that first painted it leaving
	pendingOnClose   bool
	pendingOnDismiss bool
	expiresAt        time.Time
	onClose          func()

	// Memoized resolveEnv output for steady-state layout/paint frames.
	resolvedValid        bool
	resolvedInRev        uint64
	resolvedInWorld      *world
	resolvedLayer        OverlayLayer
	resolvedLayerIdx     int
	resolvedNoticeOffset float64
	resolvedExpiresAt    time.Time
	resolvedDuration     time.Duration
	resolvedOwner        *reactive.Computation
	resolvedEnv          Env

	scrimID      any // the open binding for declarative overlays, else the entry itself
	scrimHandler overlayScrimHandler
	panelSink    overlayPanelSink
}

type overlayScrimHandler struct {
	entry *overlayEntry
}

func (h *overlayScrimHandler) HitID() any { return h }

func (h *overlayScrimHandler) HandlePointer(ev PointerEvent) bool {
	if h.entry == nil || h.entry.dismissed {
		return false
	}
	if ev.Kind == PointerDown && ev.Button == MouseButtonLeft && h.entry.spec.DismissOnScrim {
		h.entry.dismiss()
		return true
	}
	if h.entry.spec.Modal {
		NoRepaint()
		return true
	}
	return false
}

type overlayPanelSink struct{}

func (s *overlayPanelSink) HitID() any { return s }

func (*overlayPanelSink) HandlePointer(ev PointerEvent) bool {
	NoRepaint()
	return ev.Kind != PointerScroll
}

type overlayTrapAnchor struct{}

func (overlayTrapAnchor) HandlePointer(PointerEvent) bool { return false }

func (h *overlayHost) init(l *frameLoop) {
	h.loop = l
}

func (h *overlayHost) active() bool {
	return len(h.entries) > 0 || len(h.leaving) > 0
}

func (h *overlayHost) push(spec OverlaySpec, envFn func() (Env, bool), fallbackEnv Env, hasFallback bool, onClose func()) *overlayEntry {
	if spec.Build == nil {
		panic("ggui: Overlay requires a non-nil Build function")
	}
	if spec.Layer == 0 {
		spec.Layer = LayerModal
	}
	l := h.loop
	h.nextID++
	e := &overlayEntry{
		host:        h,
		id:          h.nextID,
		order:       h.nextID,
		spec:        spec,
		envFn:       envFn,
		fallbackEnv: fallbackEnv,
		hasFallback: hasFallback,
		onClose:     onClose,
	}
	e.scrimID = e
	e.scrimHandler.entry = e
	e.closeFn = func() { e.dismiss() }
	e.paintBodyFn = e.paintBody

	var baseEnv Env
	if l != nil {
		baseEnv = l.surfaceEnv()
	}

	e.building = true
	var built Widget
	if l != nil && !l.closed {
		rt := l.runtime()
		e.dispose = rt.Root(func() {
			reactive.CurrentOwner().SetLoop(l)
			e.entryOwner = reactive.CurrentOwner()
			built = e.build(l, baseEnv)
		})
	} else {
		built = e.build(l, baseEnv)
	}
	e.building = false
	if e.dismissed {
		e.disposeAll()
		h.markChanged()
		e.firePending()
		return e
	}
	if built == nil {
		built = Empty()
	}
	e.widget = built

	if spec.Duration > 0 && l != nil {
		clk := &l.world().frame
		e.expiresAt = clk.raw().Add(spec.Duration)
		clk.requestWake(e.expiresAt)
	}

	h.entries = append(h.entries, e)
	h.sortEntries()
	if spec.Duration > 0 && l != nil {
		if w, ok := l.host.(*Window); ok && w != nil && w.isHiddenOrMinimized() {
			w.scheduleHiddenOverlayExpiry()
		}
	}
	h.markChanged()
	return e
}

// sortEntries orders the stack by layer, then by when each entry was first
// pushed.
func (h *overlayHost) sortEntries() {
	slices.SortStableFunc(h.entries, func(a, b *overlayEntry) int {
		if c := cmp.Compare(a.spec.Layer, b.spec.Layer); c != 0 {
			return c
		}
		return cmp.Compare(a.order, b.order)
	})
}

// build runs e.spec.Build under a build root of its own beneath
// e.entryOwner, so a later replace can dispose what one build made without
// ending the entry. Without a live entry owner it builds unowned.
func (e *overlayEntry) build(l *frameLoop, baseEnv Env) Widget {
	var built Widget
	run := func() {
		initEnv := e.resolveEnv(baseEnv, 0)
		reactive.UntrackDo(func() {
			defer enterEnv(initEnv).leave()
			built = e.spec.Build(e.closeFn)
		})
	}
	if e.entryOwner == nil || e.entryOwner.Disposed() {
		run()
		return built
	}
	reactive.WithOwner(e.entryOwner, func() {
		e.buildDispose = reactive.RootWith(l, "overlay-"+strconv.FormatUint(e.id, 10), func() {
			e.buildOwner = reactive.CurrentOwner()
			run()
		})
	})
	return built
}

// mountOwner is the owner the entry's current widget mounts components and
// custom nodes under: its build root while live, else the entry's owner.
func (e *overlayEntry) mountOwner() *reactive.Computation {
	if e.buildOwner != nil && !e.buildOwner.Disposed() {
		return e.buildOwner
	}
	return e.entryOwner
}

// disposeBuild disposes what the entry's last build made, leaving the entry.
func (e *overlayEntry) disposeBuild() {
	e.buildOwner = nil
	if e.buildDispose != nil {
		dispose := e.buildDispose
		e.buildDispose = nil
		dispose()
	}
}

// disposeAll disposes the entry's owner and with it every build.
func (e *overlayEntry) disposeAll() {
	e.buildOwner, e.buildDispose = nil, nil
	e.resolvedValid = false
	e.resolvedEnv = Env{}
	e.resolvedOwner = nil
	if e.dispose != nil {
		dispose := e.dispose
		e.dispose = nil
		dispose()
	}
}

// firePending runs the callbacks a dismissal during a build put off.
func (e *overlayEntry) firePending() {
	if e.pendingOnClose && e.onClose != nil {
		e.onClose()
	}
	if e.pendingOnDismiss && e.spec.OnDismiss != nil {
		e.spec.OnDismiss()
	}
}

// replace puts spec in the place of e's overlay: the entry keeps its id,
// stack position and slot, what its last build made is disposed without a
// dismissal, the new content is built and adopts the old one's interactive
// state, and its lifetime starts again. It reports false when the new build
// dismissed the entry.
func (e *overlayEntry) replace(spec OverlaySpec, candEnv Env, hasCand bool) bool {
	h := e.host
	l := h.loop
	if spec.Layer == 0 {
		spec.Layer = LayerModal
	}
	oldLayer := e.spec.Layer
	prev := e.widget
	e.disposeBuild()
	e.spec = spec
	if hasCand {
		e.envFn, e.fallbackEnv, e.hasFallback = l.overlayEnvSource(candEnv, true)
	}
	e.expiresAt = time.Time{}
	e.resolvedValid = false
	e.resolvedEnv = Env{}
	e.pendingOnClose, e.pendingOnDismiss = false, false

	var baseEnv Env
	if l != nil {
		baseEnv = l.surfaceEnv()
	}
	e.building = true
	built := e.build(l, baseEnv)
	e.building = false
	if e.dismissed {
		h.entries = slices.DeleteFunc(h.entries, func(x *overlayEntry) bool { return x == e })
		e.disposeAll()
		h.markChanged()
		e.firePending()
		return false
	}
	if built == nil {
		built = Empty()
	}
	if a, ok := built.(Adopter); ok && prev != nil && built != prev {
		a.Adopt(prev)
	}
	e.widget, e.laid = built, false

	if spec.Duration > 0 && l != nil {
		clk := &l.world().frame
		e.expiresAt = clk.raw().Add(spec.Duration)
		clk.requestWake(e.expiresAt)
	}
	if spec.Layer != oldLayer {
		h.sortEntries()
	}
	if spec.Duration > 0 && l != nil {
		if w, ok := l.host.(*Window); ok && w != nil && w.isHiddenOrMinimized() {
			w.scheduleHiddenOverlayExpiry()
		}
	}
	h.markChanged()
	return true
}

func (h *overlayHost) markChanged() {
	h.rev++
	reactive.RequestLayout()
	RepaintAll()
	if h.loop != nil && h.loop.wake != nil {
		h.loop.wake()
	}
}

func (e *overlayEntry) dismiss() {
	if e == nil || e.host == nil {
		return
	}
	e.host.remove(e, true, true, true)
}

// remove takes e off the stack. allowLeave has it seen for its Leave after
// that, where it has one.
func (h *overlayHost) remove(e *overlayEntry, fireOnClose, fireOnDismiss, allowLeave bool) {
	if e == nil || e.dismissed {
		return
	}
	e.dismissed = true
	if e.building {
		e.pendingOnClose = fireOnClose
		e.pendingOnDismiss = fireOnDismiss
		return
	}
	h.entries = slices.DeleteFunc(h.entries, func(x *overlayEntry) bool { return x == e })
	h.markChanged()
	if !allowLeave || !h.startLeaving(e) {
		e.disposeAll()
	}
	if fireOnClose && e.onClose != nil {
		e.onClose()
	}
	if fireOnDismiss && e.spec.OnDismiss != nil {
		e.spec.OnDismiss()
	}
}

// startLeaving keeps e, which was just dismissed, to be seen for its Leave,
// and reports whether it does. What e shows is held as it is: see
// OverlayLeave.
func (h *overlayHost) startLeaving(e *overlayEntry) bool {
	l := h.loop
	if e.spec.Leave.Duration <= 0 || l == nil || l.closed || !e.laid || e.paintViewport.Empty() {
		return false
	}
	if e.resolvedValid && e.resolvedEnv.ReducedMotion() || l.world().reducedMotionActive() {
		return false
	}
	if w, ok := l.host.(*Window); ok && w.isHiddenOrMinimized() {
		return false
	}
	if e.entryOwner != nil {
		// What is presented from within e is up until e is disposed, which
		// is only once e has faded.
		for _, x := range slices.Clone(h.entries) {
			if x.presenter != nil && x.presenter.HasAncestor(e.entryOwner) {
				h.remove(x, false, false, false)
			}
		}
		e.entryOwner.Halt()
	}
	e.leaving = true
	h.leaving = append(h.leaving, e)
	return true
}

// finishLeaving takes e off at once if it is leaving.
func (h *overlayHost) finishLeaving(e *overlayEntry) {
	h.stopLeaving(func(x *overlayEntry) bool { return x == e })
}

// expireLeaving takes off what has faded by now, the frame's instant. The
// fade is measured by the clock that paintLeaving reads, which a frame after a
// pause moves by less than has passed.
func (h *overlayHost) expireLeaving(now time.Time) {
	h.stopLeaving(func(e *overlayEntry) bool {
		return !e.left.IsZero() && !now.Before(e.left.Add(e.leaveTime()))
	})
}

// dropUnseen takes off all that is leaving, for a window that is hidden: it
// runs no frame, and nobody sees them fade.
func (h *overlayHost) dropUnseen() {
	h.stopLeaving(func(*overlayEntry) bool { return true })
}

// stopLeaving disposes those leaving that gone reports. They are off the list
// before the first is disposed, whose cleanups may dismiss others.
func (h *overlayHost) stopLeaving(gone func(*overlayEntry) bool) {
	if !slices.ContainsFunc(h.leaving, gone) {
		return
	}
	var out, stay []*overlayEntry
	for _, e := range h.leaving {
		if gone(e) {
			out = append(out, e)
		} else {
			stay = append(stay, e)
		}
	}
	h.leaving = stay
	h.markChanged()
	for _, e := range out {
		e.leaving = false
	}
	for _, e := range out {
		e.disposeAll()
	}
}

// leaveTime is how long an overlay that leaves is seen.
func (e *overlayEntry) leaveTime() time.Duration {
	if e.spec.Scrim == nil {
		return e.spec.Leave.Duration
	}
	return max(e.spec.Leave.Duration, e.spec.Leave.Scrim)
}

func (h *overlayHost) close() {
	h.dropUnseen()
	if len(h.entries) == 0 {
		return
	}
	list := slices.Clone(h.entries)
	clear(h.entries)
	h.entries = h.entries[:0]
	for _, e := range list {
		if e.dismissed {
			continue
		}
		e.dismissed = true
		e.disposeAll()
	}
	h.rev++
}

func (h *overlayHost) expire(now time.Time) bool {
	if len(h.entries) == 0 {
		return false
	}
	var due []*overlayEntry
	for _, e := range h.entries {
		if !e.dismissed && !e.expiresAt.IsZero() && !now.Before(e.expiresAt) {
			due = append(due, e)
		}
	}
	for _, e := range due {
		e.dismiss()
	}
	return len(due) > 0
}

func (h *overlayHost) nextExpiry() time.Time {
	var earliest time.Time
	for _, e := range h.entries {
		if e.dismissed || e.expiresAt.IsZero() {
			continue
		}
		if earliest.IsZero() || e.expiresAt.Before(earliest) {
			earliest = e.expiresAt
		}
	}
	return earliest
}

func (e *overlayEntry) resolveEnv(baseEnv Env, layerIdx int) Env {
	env := baseEnv
	if e.envFn != nil {
		if live, ok := e.envFn(); ok {
			env = live
		} else if e.hasFallback {
			env = e.fallbackEnv
		}
	} else if e.hasFallback {
		env = e.fallbackEnv
	}
	owner := e.mountOwner()
	var offset float64
	if e.spec.Layer == LayerNotice {
		offset = e.noticeOffset
	}
	if e.resolvedValid && env.rev != 0 &&
		e.resolvedInRev == env.rev &&
		e.resolvedInWorld == env.w &&
		e.resolvedLayer == e.spec.Layer &&
		e.resolvedLayerIdx == layerIdx &&
		e.resolvedNoticeOffset == offset &&
		e.resolvedExpiresAt.Equal(e.expiresAt) &&
		e.resolvedDuration == e.spec.Duration &&
		e.resolvedOwner == owner {
		out := e.resolvedEnv
		out.w, out.src = env.w, env.src
		return out
	}
	inRev, inWorld := env.rev, env.w
	if layerIdx > 0 {
		env = env.With(overlayLayerIndexKey, layerIdx)
	}
	if e.spec.Layer == LayerNotice && offset > 0 {
		env = env.With(overlayNoticeOffsetKey, offset)
	}
	if !e.expiresAt.IsZero() && e.spec.Duration > 0 {
		env = env.With(overlayExpiresAtKey, e.expiresAt)
		env = env.With(overlayDurationKey, e.spec.Duration)
	}
	outerCache, _ := env.Get(cacheOwner)
	env = env.With(scopeBoundaryKey, &scopeBoundary{owner: owner, outerCache: outerCache})
	env = env.With(overlayMountKey, overlayMountInfo{entry: e, owner: owner, outerCache: outerCache})
	if inRev != 0 {
		e.resolvedValid = true
		e.resolvedInRev = inRev
		e.resolvedInWorld = inWorld
		e.resolvedLayer = e.spec.Layer
		e.resolvedLayerIdx = layerIdx
		e.resolvedNoticeOffset = offset
		e.resolvedExpiresAt = e.expiresAt
		e.resolvedDuration = e.spec.Duration
		e.resolvedOwner = owner
		e.resolvedEnv = env
	}
	return env
}

func (h *overlayHost) layoutEntry(e *overlayEntry, size Size, env Env) {
	if owner := e.mountOwner(); owner != nil && !owner.Disposed() {
		og := reactive.BeginOwner(owner)
		defer og.End()
	}
	defer enterEnv(env).leave()
	leave := EnterLayoutSlot(e, 0)
	defer func() {
		leave()
		EndParentLayout(e)
	}()
	e.size = MeasureWidget(e.widget, Loose(size), env)
	e.laid = true
}

func (h *overlayHost) layout(size Size, baseEnv Env) {
	if len(h.entries) == 0 {
		return
	}
	snapshot := append(h.layoutBuf[:0], h.entries...)
	h.layoutBuf = nil
	defer func() {
		clear(snapshot)
		h.layoutBuf = snapshot[:0]
	}()
	var lastLayer OverlayLayer
	hasLayer := false
	layerIdx := 0
	for _, e := range snapshot {
		if e.dismissed || e.widget == nil {
			continue
		}
		if !hasLayer || e.spec.Layer != lastLayer {
			lastLayer = e.spec.Layer
			hasLayer = true
			layerIdx = 0
		}
		idx := layerIdx
		layerIdx++
		env := e.resolveEnv(baseEnv, idx)
		h.layoutEntry(e, size, env)
	}
	var noticeOffset float64
	for i := len(snapshot) - 1; i >= 0; i-- {
		e := snapshot[i]
		if e.dismissed || e.widget == nil || e.spec.Layer != LayerNotice {
			continue
		}
		e.noticeOffset = noticeOffset
		h := e.size.H
		gap := 12.0
		if sizer, ok := e.widget.(OverlayNoticeSizer); ok {
			h, gap = sizer.OverlayNoticeSize()
		}
		if h > 0 {
			noticeOffset += h + gap
		}
	}
}

func (h *overlayHost) paint(c *Canvas, baseEnv Env) {
	if !h.active() {
		return
	}
	f := c.fs()
	f.overlaid = true
	f.presenting = true
	defer func() { f.presenting = false }()
	viewport := Rect{Size: f.logical}
	if viewport.Size == (Size{}) && h.loop != nil {
		viewport.Size = h.loop.laidSize
	}
	clock := f.clock
	if clock == nil {
		clock = &activeWorld().frame
	}
	savedCur := f.cur
	snapshot := append(append(h.paintBuf[:0], h.leaving...), h.entries...)
	h.paintBuf = nil
	defer func() {
		clear(snapshot)
		h.paintBuf = snapshot[:0]
	}()
	leaving := len(h.leaving)
	for _, e := range snapshot[:leaving] {
		if !e.leaving {
			continue
		}
		env := e.resolveEnv(baseEnv, e.resolvedLayerIdx)
		f.cur = regionCursor{}
		f.openOverlay(clock)
		h.paintLeaving(c.Inert(), e, viewport, env)
		f.closeOverlay(clock)
	}
	var lastLayer OverlayLayer
	hasLayer := false
	layerIdx := 0
	for _, e := range snapshot[leaving:] {
		if e.dismissed || e.widget == nil {
			continue
		}
		if !hasLayer || e.spec.Layer != lastLayer {
			lastLayer = e.spec.Layer
			hasLayer = true
			layerIdx = 0
		}
		idx := layerIdx
		layerIdx++
		env := e.resolveEnv(baseEnv, idx)
		f.cur = regionCursor{}
		f.openOverlay(clock)
		h.paintEntry(c, e, viewport, env)
		f.closeOverlay(clock)
	}
	f.cur = savedCur
}

func (e *overlayEntry) paintBody(dst *Canvas) {
	viewport := e.paintViewport
	contentRect := e.paintContent
	if e.spec.Modal || e.spec.DismissOnScrim {
		if e.spec.Modal {
			dst.InternalModalScrim(widgetseal.Token{}, e.scrimID)
		}
		dst.HitPointer(viewport, &e.scrimHandler)
		if e.spec.Modal {
			dst.HitCursor(viewport, CursorShapeDefault)
		}
		if contentRect != viewport {
			dst.HitPointer(contentRect, &e.panelSink)
		}
	} else if e.spec.TrapFocus {
		dst.HitPointer(contentRect, overlayTrapAnchor{})
	}
	dst.PaintSlot(e, 0, e.widget, contentRect)
	dst.paintOverlays()
}

func (h *overlayHost) paintEntry(c *Canvas, e *overlayEntry, viewport Rect, env Env) {
	defer enterEnv(env).leave()
	e.paintViewport = viewport
	e.paintContent = overlayContentRect(e.spec, e.size, viewport)

	if e.spec.Scrim != nil {
		c.FillRect(viewport, ResolveColor(e.spec.Scrim, env))
	}
	if e.spec.TrapFocus {
		var onEsc func()
		if e.spec.DismissOnEsc {
			onEsc = e.closeFn
		}
		c.FocusTrap(e, onEsc, e.paintBodyFn)
		return
	}
	if e.spec.DismissOnEsc {
		c.onOverlayEscape(e.closeFn)
	}
	e.paintBody(c)
}

// paintLeaving paints what an overlay that was dismissed showed, as far as
// it has faded. c takes no input.
func (h *overlayHost) paintLeaving(c *Canvas, e *overlayEntry, viewport Rect, env Env) {
	defer enterEnv(env).leave()
	leave := e.spec.Leave
	now := Now() // and a frame for the next step
	if e.left.IsZero() {
		e.left = now
	}
	past := now.Sub(e.left)
	part := func(of time.Duration) float64 { return min(1, max(0, float64(past)/float64(of))) }
	if e.spec.Scrim != nil {
		over := leave.Scrim
		if over <= 0 {
			over = leave.Duration
		}
		if scrim, at := ResolveColor(e.spec.Scrim, env), part(over); scrim != nil && at < 1 {
			n := color.NRGBA64Model.Convert(scrim).(color.NRGBA64)
			n.A = uint16(math.Round(float64(n.A) * (1 - at)))
			c.FillRect(viewport, n)
		}
	}
	at := part(leave.Duration)
	if at >= 1 {
		return
	}
	ease := leave.Easing
	if ease == nil {
		ease = EaseOut
	}
	o := LayerOptions{Fade: ease(at)}
	if leave.Scale > 0 && !math.IsInf(leave.Scale, 1) {
		o.Scale = 1 + (leave.Scale-1)*o.Fade
		o.About = viewport.Origin.Add(Pt(viewport.Size.W/2, viewport.Size.H/2))
	}
	c.Layer(o, func(layer *Canvas) {
		layer.PaintSlot(e, 0, e.widget, overlayContentRect(e.spec, e.size, viewport))
		layer.paintOverlays()
	})
}

func overlayContentRect(spec OverlaySpec, size Size, viewport Rect) Rect {
	if size == viewport.Size {
		return viewport
	}
	if spec.Layer == LayerModal || spec.Modal {
		x := max(0.0, (viewport.Size.W-size.W)/2)
		y := max(0.0, (viewport.Size.H-size.H)/2)
		return Rct(Pt(x, y), size)
	}
	return Rect{Size: size}
}

// OverlayHandle refers to an overlay pushed by UI.Present: it dismisses the
// overlay, replaces its content in place, and reports whether it is still
// up. The zero value refers to no overlay; its methods do nothing and Active
// reports false. A handle is a value and may be copied; every copy refers to
// the same overlay. Call its methods on the UI thread.
type OverlayHandle struct {
	entry *overlayEntry
}

// Dismiss takes the overlay down and runs its OnDismiss, as its close
// function does. It is idempotent, and does nothing on the zero value or
// once the overlay has gone. h.Dismiss is a ggui.Cleanup.
func (h OverlayHandle) Dismiss() {
	if h.entry != nil {
		h.entry.dismiss()
	}
}

// Active reports whether the overlay is still up: not dismissed, not
// expired, and its window or probe not closed.
func (h OverlayHandle) Active() bool {
	e := h.entry
	if e == nil || e.dismissed || e.host == nil {
		return false
	}
	return e.host.loop == nil || !e.host.loop.closed
}

// Update replaces the overlay with o where it stands: it keeps its place in
// the stack, builds o's content in the place of the old one, which hands
// hover, press and focus to the new one when it is an Adopter, and starts
// o's lifetime again: a positive Duration runs from now, a zero one keeps it
// up until dismissed. What the old content's build made is disposed, and its
// OnDismiss does not run; o's OnDismiss runs when the overlay is dismissed.
// A new Layer moves the overlay among the layers.
//
// It reports false, and changes nothing, when the overlay has gone, when u
// belongs to another window or probe or to an unmounted owner, or when it
// is called from the overlay's own Build. It panics if o is nil or has no
// Build function.
func (h OverlayHandle) Update(u UI, o Overlay) bool {
	u.tok.mustValid("UI")
	if o == nil {
		panic("ggui: OverlayHandle.Update requires a non-nil Overlay")
	}
	spec := o.OverlaySpec()
	if spec.Build == nil {
		panic("ggui: OverlayHandle.Update requires an Overlay with a non-nil Build function")
	}
	if !h.Active() {
		return false
	}
	e := h.entry
	if (u.owner != nil && u.owner.Disposed()) || e.building {
		return false
	}
	l := u.resolveLoop()
	if l == nil || l != e.host.loop {
		return false
	}
	var candEnv Env
	hasCand := false
	if u.hasEnv {
		candEnv, hasCand = u.env, true
	} else if w := l.world(); w.envSet {
		candEnv, hasCand = w.envAt, true
	}
	return e.replace(spec, candEnv, hasCand)
}

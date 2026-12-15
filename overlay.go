package ggui

import (
	"cmp"
	"image/color"
	"slices"
	"strconv"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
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
	Scrim          color.Color   // optional backdrop scrim
	DismissOnEsc   bool          // Esc closes overlay
	DismissOnScrim bool          // clicking scrim closes overlay
	Duration       time.Duration // >0: FrameClock-driven auto-expiration (e.g. Toast)
	OnDismiss      func()
	Build          func(close func()) Widget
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
	loop    *frameLoop
	entries []*overlayEntry
	nextID  uint64
	rev     uint64
}

type overlayEntry struct {
	SlotScope

	host             *overlayHost
	id               uint64
	order            uint64
	spec             OverlaySpec
	envFn            func() (Env, bool)
	fallbackEnv      Env
	hasFallback      bool
	entryOwner       *reactive.Computation
	dispose          func()
	widget           Widget
	size             Size
	noticeOffset     float64
	building         bool
	dismissed        bool
	pendingOnClose   bool
	pendingOnDismiss bool
	expiresAt        time.Time
	onClose          func()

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
	return len(h.entries) > 0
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
	e.scrimHandler.entry = e

	closeFn := func() { e.dismiss() }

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
			initEnv := e.resolveEnv(baseEnv, 0)
			reactive.RootWith(l, "overlay-"+strconv.FormatUint(e.id, 10), func() {
				reactive.UntrackDo(func() {
					defer enterEnv(initEnv).leave()
					built = spec.Build(closeFn)
				})
			})
		})
	} else {
		initEnv := e.resolveEnv(baseEnv, 0)
		reactive.UntrackDo(func() {
			defer enterEnv(initEnv).leave()
			built = spec.Build(closeFn)
		})
	}
	e.building = false
	if e.dismissed {
		if e.dispose != nil {
			dispose := e.dispose
			e.dispose = nil
			dispose()
		}
		h.markChanged()
		if e.pendingOnClose && e.onClose != nil {
			e.onClose()
		}
		if e.pendingOnDismiss && e.spec.OnDismiss != nil {
			e.spec.OnDismiss()
		}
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
	slices.SortStableFunc(h.entries, func(a, b *overlayEntry) int {
		if c := cmp.Compare(a.spec.Layer, b.spec.Layer); c != 0 {
			return c
		}
		return cmp.Compare(a.order, b.order)
	})
	h.markChanged()
	return e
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
	e.host.remove(e, true, true)
}

func (h *overlayHost) remove(e *overlayEntry, fireOnClose, fireOnDismiss bool) {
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
	if e.dispose != nil {
		dispose := e.dispose
		e.dispose = nil
		dispose()
	}
	if fireOnClose && e.onClose != nil {
		e.onClose()
	}
	if fireOnDismiss && e.spec.OnDismiss != nil {
		e.spec.OnDismiss()
	}
}

func (h *overlayHost) close() {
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
		if e.dispose != nil {
			dispose := e.dispose
			e.dispose = nil
			dispose()
		}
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
	if layerIdx > 0 {
		env = env.With(overlayLayerIndexKey, layerIdx)
	}
	if e.spec.Layer == LayerNotice && e.noticeOffset > 0 {
		env = env.With(overlayNoticeOffsetKey, e.noticeOffset)
	}
	if !e.expiresAt.IsZero() && e.spec.Duration > 0 {
		env = env.With(overlayExpiresAtKey, e.expiresAt)
		env = env.With(overlayDurationKey, e.spec.Duration)
	}
	outerCache, _ := env.Get(cacheOwner)
	env = env.With(stableEnvKey, stableEnvVal{})
	env = env.With(overlayMountKey, overlayMountInfo{entry: e, owner: e.entryOwner, outerCache: outerCache})
	return env
}

func (h *overlayHost) layout(size Size, baseEnv Env) {
	if len(h.entries) == 0 {
		return
	}
	counts := make(map[OverlayLayer]int, 5)
	snapshot := slices.Clone(h.entries)
	for _, e := range snapshot {
		if e.dismissed || e.widget == nil {
			continue
		}
		idx := counts[e.spec.Layer]
		counts[e.spec.Layer] = idx + 1
		env := e.resolveEnv(baseEnv, idx)
		run := func() {
			defer enterEnv(env).leave()
			leave := EnterLayoutSlot(e, 0)
			defer func() {
				leave()
				EndParentLayout(e)
			}()
			e.size = MeasureWidget(e.widget, Loose(size), env)
		}
		if e.entryOwner != nil && !e.entryOwner.Disposed() {
			reactive.WithOwner(e.entryOwner, run)
		} else {
			run()
		}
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
	if len(h.entries) == 0 {
		return
	}
	f := c.fs()
	f.overlaid = true
	viewport := Rect{Size: f.logical}
	if viewport.Size == (Size{}) && h.loop != nil {
		viewport.Size = h.loop.laidSize
	}
	clock := f.clock
	if clock == nil {
		clock = &activeWorld().frame
	}
	savedCur := f.cur
	counts := make(map[OverlayLayer]int, 5)
	snapshot := slices.Clone(h.entries)
	for _, e := range snapshot {
		if e.dismissed || e.widget == nil {
			continue
		}
		idx := counts[e.spec.Layer]
		counts[e.spec.Layer] = idx + 1
		env := e.resolveEnv(baseEnv, idx)
		f.cur = regionCursor{}
		before := clock.marks.Load()
		h.paintEntry(c, e, viewport, env)
		if clock.marks.Load() != before {
			f.motionLost = true
		}
	}
	f.cur = savedCur
}

func (h *overlayHost) paintEntry(c *Canvas, e *overlayEntry, viewport Rect, env Env) {
	defer enterEnv(env).leave()
	contentRect := overlayContentRect(e.spec, e.size, viewport)
	paintBody := func(dst *Canvas) {
		if e.spec.Modal || e.spec.DismissOnScrim {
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

	if e.spec.Scrim != nil {
		c.FillRect(viewport, e.spec.Scrim)
	}
	if e.spec.TrapFocus {
		var onEsc func()
		if e.spec.DismissOnEsc {
			onEsc = e.dismiss
		}
		c.FocusTrap(e, onEsc, paintBody)
		return
	}
	if e.spec.DismissOnEsc {
		c.onOverlayEscape(e.dismiss)
	}
	paintBody(c)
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

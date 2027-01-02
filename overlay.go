package ggui

import (
	"cmp"
	"image/color"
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
	ScrimOut       Transition    // optional exit Transition for Scrim; when zero and content has an Out transition, Scrim fades out over that duration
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
	loop       *frameLoop
	entries    []*overlayEntry
	leaving    []*overlayEntry
	layoutBuf  []*overlayEntry
	paintBuf   []*overlayEntry
	leavingBuf []*overlayEntry
	nextID     uint64
	rev        uint64

	lastLayoutSize    Size
	lastLayoutScale   float64
	lastLayoutFontGen uint64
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
	presenter        *reactive.Computation // owner of Build.Present, for nested cleanup on parent leave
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
	laidOnce         bool
	building         bool
	dismissed        bool
	leaving          bool
	leaveStart       time.Time
	leaveDur         time.Duration
	leaveGroup       *outroGroup
	leaveScrim       Transition
	leaveEnv         Env
	leaveIdx         int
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

func (h *overlayHost) hasLeaving() bool {
	return len(h.leaving) > 0
}

func compareOverlayOrder(a, b *overlayEntry) int {
	if c := cmp.Compare(a.spec.Layer, b.spec.Layer); c != 0 {
		return c
	}
	return cmp.Compare(a.order, b.order)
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
	slices.SortStableFunc(h.entries, compareOverlayOrder)
}

func (h *overlayHost) sortLeaving() {
	slices.SortStableFunc(h.leaving, compareOverlayOrder)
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
			e.buildOwner.MarkOutroHost()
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
	e.widget = built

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

func (h *overlayHost) remove(e *overlayEntry, allowLeave, fireOnClose, fireOnDismiss bool) {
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
	leaving := allowLeave && h.startLeaving(e)
	h.markChanged()
	if !leaving {
		e.disposeAll()
	}
	if fireOnClose && e.onClose != nil {
		e.onClose()
	}
	if fireOnDismiss && e.spec.OnDismiss != nil {
		e.spec.OnDismiss()
	}
}

func (h *overlayHost) startLeaving(e *overlayEntry) bool {
	if !e.laidOnce || h.loop == nil || h.loop.closed {
		return false
	}
	if w, ok := h.loop.host.(*Window); ok && w != nil && w.isHiddenOrMinimized() {
		return false
	}
	env := e.leaveEnv
	if env.rev == 0 {
		env = e.resolveEnv(h.loop.surfaceEnv(), e.leaveIdx)
	}
	if env.ReducedMotion() {
		return false
	}
	w := h.loop.world()
	g := w.outroGroupFor(e.buildOwner)
	contentDur, hasContent := g.begin()
	var scrimOut Transition
	if e.spec.Scrim != nil {
		if !e.spec.ScrimOut.IsZero() {
			scrimOut = e.spec.ScrimOut
		} else if hasContent {
			scrimOut = Transition{Duration: contentDur, Easing: EaseOut}
		}
	}
	totalDur := max(contentDur, scrimOut.TotalDuration())
	if totalDur <= 0 {
		return false
	}
	e.leaving = true
	e.leaveStart = time.Time{}
	e.leaveDur = totalDur
	e.leaveGroup = g
	e.leaveScrim = scrimOut
	e.leaveEnv = env
	h.leaving = append(h.leaving, e)
	h.sortLeaving()
	if e.entryOwner != nil {
		e.entryOwner.Halt()
		h.removePresentedBy(e.entryOwner)
	}
	return true
}

// removePresentedBy immediately drops any child overlays opened via
// Build.Present from inside owner once owner starts leaving.
func (h *overlayHost) removePresentedBy(owner *reactive.Computation) {
	if owner == nil {
		return
	}
	for _, e := range slices.Clone(h.entries) {
		if e != nil && !e.dismissed && e.presenter != nil && e.presenter.HasAncestor(owner) {
			h.remove(e, false, false, false)
		}
	}
	for _, e := range slices.Clone(h.leaving) {
		if e != nil && e.presenter != nil && e.presenter.HasAncestor(owner) {
			h.finishLeaving(e)
		}
	}
}

// stepLeaving advances leaving overlays on the unified FrameClock at now.
// Entries whose exit transitions started since the last tick stamp their
// start time here, and completed entries are removed and disposed.
func (h *overlayHost) stepLeaving(now time.Time) bool {
	if len(h.leaving) == 0 {
		return false
	}
	var done []*overlayEntry
	for _, e := range h.leaving {
		if e.leaveStart.IsZero() {
			e.leaveStart = now
		}
		groupDone := e.leaveGroup == nil || e.leaveGroup.step(now)
		scrimDone := e.leaveScrim.IsZero() || !now.Before(e.leaveStart.Add(e.leaveScrim.TotalDuration()))
		durDone := !now.Before(e.leaveStart.Add(e.leaveDur))
		if groupDone && scrimDone && durDone {
			done = append(done, e)
		}
	}
	if len(done) > 0 {
		h.leaving = slices.DeleteFunc(h.leaving, func(x *overlayEntry) bool {
			return slices.Contains(done, x)
		})
		for _, e := range done {
			e.leaving = false
			e.leaveGroup = nil
			e.disposeAll()
		}
		h.markChanged()
	}
	return len(h.leaving) > 0
}

// finishLeaving immediately removes and disposes a specific leaving entry
// (for example, when Build.Present reopens or unmounts while the previous
// overlay is still fading out).
func (h *overlayHost) finishLeaving(e *overlayEntry) {
	if e == nil || !e.leaving {
		return
	}
	idx := slices.Index(h.leaving, e)
	if idx < 0 {
		return
	}
	h.leaving = slices.Delete(h.leaving, idx, idx+1)
	e.leaving = false
	e.leaveGroup = nil
	e.disposeAll()
	h.markChanged()
}

// dropLeaving immediately finishes and disposes all leaving overlays (for
// example, when the window is hidden/minimized or resized during an exit).
func (h *overlayHost) dropLeaving() {
	if len(h.leaving) == 0 {
		return
	}
	list := slices.Clone(h.leaving)
	clear(h.leaving)
	h.leaving = h.leaving[:0]
	for _, e := range list {
		e.leaving = false
		e.leaveGroup = nil
		e.disposeAll()
	}
	h.markChanged()
}

func (h *overlayHost) close() {
	if len(h.entries) == 0 && len(h.leaving) == 0 {
		return
	}
	list := slices.Clone(h.entries)
	clear(h.entries)
	h.entries = h.entries[:0]
	leaving := slices.Clone(h.leaving)
	clear(h.leaving)
	h.leaving = h.leaving[:0]
	for _, e := range list {
		if e.dismissed {
			continue
		}
		e.dismissed = true
		e.disposeAll()
	}
	for _, e := range leaving {
		e.leaving = false
		e.leaveGroup = nil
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
}

func (h *overlayHost) layout(size Size, baseEnv Env) {
	scale, fGen := CurrentScale(), fontGen()
	if len(h.leaving) > 0 && (size != h.lastLayoutSize || scale != h.lastLayoutScale || fGen != h.lastLayoutFontGen) {
		h.dropLeaving()
	}
	h.lastLayoutSize, h.lastLayoutScale, h.lastLayoutFontGen = size, scale, fGen
	if len(h.entries) == 0 && len(h.leaving) == 0 {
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
		e.leaveEnv = env
		e.leaveIdx = idx
		h.layoutEntry(e, size, env)
		e.laidOnce = true
	}
	// Reserve stacking slots across leaving LayerNotice entries so neither
	// older live notices nor newly pushed notices overlap a fading-out notice.
	var noticeOffset float64
	for i := len(snapshot) - 1; i >= 0; i-- {
		e := snapshot[i]
		if e == nil || e.dismissed || e.widget == nil || e.spec.Layer != LayerNotice {
			continue
		}
		slotH := overlayNoticeSlotHeight(e)
		if slotH > 0 {
			for {
				bumped := false
				for _, lv := range h.leaving {
					if lv == nil || lv.widget == nil || lv.spec.Layer != LayerNotice {
						continue
					}
					lh := overlayNoticeSlotHeight(lv)
					if lh <= 0 {
						continue
					}
					lo, hi := lv.noticeOffset, lv.noticeOffset+lh
					if noticeOffset < hi && noticeOffset+slotH > lo {
						noticeOffset = hi
						bumped = true
					}
				}
				if !bumped {
					break
				}
			}
		}
		if e.noticeOffset != noticeOffset {
			e.noticeOffset = noticeOffset
			e.leaveEnv = e.resolveEnv(baseEnv, e.leaveIdx)
		}
		noticeOffset += slotH
	}
}

func overlayNoticeSlotHeight(e *overlayEntry) float64 {
	if e == nil || e.widget == nil {
		return 0
	}
	nh := e.size.H
	gap := 12.0
	for w := e.widget; w != nil; {
		if sizer, ok := w.(OverlayNoticeSizer); ok {
			nh, gap = sizer.OverlayNoticeSize()
			break
		}
		p, ok := w.(ProxyWidget)
		if !ok {
			break
		}
		next := p.ProxyChild()
		if next == w {
			break
		}
		w = next
	}
	if nh <= 0 {
		return 0
	}
	return nh + gap
}

func (h *overlayHost) paint(c *Canvas, baseEnv Env) {
	if len(h.entries) == 0 && len(h.leaving) == 0 {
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
	snapshot := append(h.paintBuf[:0], h.entries...)
	h.paintBuf = nil
	defer func() {
		clear(snapshot)
		h.paintBuf = snapshot[:0]
	}()
	leavingSnap := append(h.leavingBuf[:0], h.leaving...)
	h.leavingBuf = nil
	defer func() {
		clear(leavingSnap)
		h.leavingBuf = leavingSnap[:0]
	}()
	var lastLayer OverlayLayer
	hasLayer := false
	layerIdx := 0
	i, j := 0, 0
	for i < len(snapshot) || j < len(leavingSnap) {
		pickLive := j >= len(leavingSnap) || (i < len(snapshot) && compareOverlayOrder(snapshot[i], leavingSnap[j]) <= 0)
		if pickLive {
			e := snapshot[i]
			i++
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
			e.leaveEnv = env
			e.leaveIdx = idx
			f.cur = regionCursor{}
			f.openOverlay(clock)
			h.paintEntry(c, e, viewport, env)
			f.closeOverlay(clock)
		} else {
			e := leavingSnap[j]
			j++
			if e == nil || e.widget == nil {
				continue
			}
			f.cur = regionCursor{}
			f.openOverlay(clock)
			h.paintLeavingEntry(c, e, viewport)
			f.closeOverlay(clock)
		}
	}
	f.cur = savedCur
}

func (e *overlayEntry) scrimLeaveFade(now time.Time) float64 {
	if e.leaveScrim.IsZero() {
		return 0
	}
	if e.leaveStart.IsZero() {
		return 0
	}
	elapsed := now.Sub(e.leaveStart)
	delay := max(e.leaveScrim.Delay, 0)
	if elapsed <= delay {
		return 0
	}
	rawT := 1 - float64(elapsed-delay)/float64(e.leaveScrim.Duration)
	return e.leaveScrim.Sample(rawT, Size{}).Fade
}

func (h *overlayHost) paintLeavingEntry(c *Canvas, e *overlayEntry, viewport Rect) {
	defer enterEnv(e.leaveEnv).leave()
	contentRect := overlayContentRect(e.spec, e.size, viewport)
	if e.spec.Scrim != nil {
		fade := e.scrimLeaveFade(FrameTime())
		if fade < 1 {
			if col := ResolveColor(e.spec.Scrim, e.leaveEnv); col != nil {
				if fade > 0 {
					col = scaleColorAlpha(col, 1-fade)
				}
				if _, _, _, a := col.RGBA(); a > 0 {
					c.FillRect(viewport, col)
				}
			}
		}
	}
	inert := c.Inert()
	inert.PaintSlot(e, 0, e.widget, contentRect)
	inert.paintOverlays()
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
		if col := ResolveColor(e.spec.Scrim, env); col != nil {
			if _, _, _, a := col.RGBA(); a > 0 {
				c.FillRect(viewport, col)
			}
		}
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

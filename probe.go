package ggui

import (
	"fmt"
	"image/color"
	"io/fs"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ggstaxx/ggfx"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/keychain"
)

// Probe drives a widget tree without a window, for tests: it runs the same
// per-frame steps as App (posted work, input, animations, effects, layout
// when something moved, paint) against a Canvas that draws nothing, so hit
// regions, focus, keys and the signals a widget writes can all be checked
// headlessly.
//
//	p := ggui.NewProbe(ui.Checkbox(on, "x"), ggui.Sz(200, 30))
//	defer p.Close()
//	p.Click(ggui.Pt(5, 5))
//	// p.Read(on) is now true
//
// Every input method paints a frame first, as the runtime would have before
// the event, and flushes effects afterwards. Effects that never settle
// panic with ErrCycle.
type Probe struct {
	frameLoop
	size  Size
	loose bool

	pointer    Point
	hasPointer bool

	sinks []func(*inspect.Frame)

	notes probeNotifications // what Notify recorded

	authMu     sync.Mutex
	auth       *probeAuthState
	fileDragMu sync.Mutex
	fileDrag   *probeFileDragState

	systemDark    *StateValue[bool]
	reducedMotion *StateValue[bool]
	highContrast  *StateValue[bool]
	accentColor   *StateValue[color.NRGBA]
	scale         *StateValue[float64] // what WindowScale follows, once asked for

	strict            bool
	expectedDiags     map[string]bool
	hasWholeFrame     bool
	hasStrictBaseline bool
	lastWholeWidgets  []strictWidgetRect
	lastWholeDraws    []strictDrawOp
}

// SetOverlay installs o over the probe's window, as Window.SetOverlay does:
// it paints after every frame and is offered input first.
func (p *Probe) SetOverlay(o CanvasOverlay) { p.overlay = o }

// SetDialogs replaces the probe's file and message dialogs. A nil p
// restores a fresh *platform.StubFilePicker.
func (p *Probe) SetDialogs(d platform.Dialogs) *Probe {
	if d == nil {
		d = &platform.StubFilePicker{}
	}
	p.dialogs = d
	return p
}

// SetClipboard replaces the probe's clipboard. A nil c restores a fresh
// *platform.MemoryClipboard.
func (p *Probe) SetClipboard(c platform.Clipboard) *Probe {
	if c == nil {
		c = &platform.MemoryClipboard{}
	}
	p.clipboard = c
	return p
}

// SetKeychain replaces the probe's credential store, for a test that
// pre-populates secrets or simulates keychain failures. A nil k installs a
// fresh empty *keychain.Memory.
func (p *Probe) SetKeychain(k keychain.Store) *Probe {
	if k == nil {
		k = keychain.NewMemory()
	}
	p.keychain.store(k)
	return p
}

// RenderTo draws every frame from now on into img, at one pixel per
// logical pixel, for a test that looks at what was painted. Without it a
// probe lays out and routes input but draws nothing.
func (p *Probe) RenderTo(img *ggfx.Image) { p.canvas.Image = img }

// SetScale makes the probe's canvas scale device pixels per logical pixel,
// as a HiDPI monitor makes a window's, for a test of what a widget sizes or
// rasterizes for the screen: Canvas.Scale, CurrentScale and WindowScale
// report it, and RenderTo draws at it. The default is 1. Set before the
// first frame, the first layout has it; set later, as a window moved to a
// screen of another density, what follows WindowScale follows it on the
// next frame. Zero, a negative or NaN scale is ignored, as a window
// ignores one.
func (p *Probe) SetScale(scale float64) {
	if !(scale > 0) {
		return
	}
	p.canvas.scale = scale
	if p.scale != nil {
		reactive.Set(p.scale, p.canvas.Scale())
	}
}

func (p *Probe) scaleSignal() *StateValue[float64] {
	if p.scale == nil {
		p.scale = probeState(p, p.canvas.Scale())
	}
	return p.scale
}

// Layers returns how many offscreen images the last frame drawn painted
// its layers into. Canvas.Layer, and the blurs, shape clips and transforms
// that paint through one, take an image each, though a layer opened after
// another has closed, at the same depth, paints into that one's image
// where it covers the area. It is for a test of when a widget pays for a
// layer, as a fade in progress does and an opacity of 1 or 0 must not. A
// probe that draws nothing, with no RenderTo or Draw, paints every layer
// into the Canvas it was opened on and takes none.
func (p *Probe) Layers() int {
	if f := p.canvas.frameState; f != nil {
		return f.layers.Len()
	}
	return 0
}

// WholeRepaints counts the times the input the probe handled asked for the
// whole window to be painted again, rather than only the regions its
// events reached: with RepaintAll, which a handler calls when what it did
// changes how widgets look beyond the region its event reached, as a click
// clearing a selection in the paragraphs it did not land in does, and as
// input does itself for each focus and blur it hands out. A probe paints
// every frame whole whatever was asked, so a test reads the count to tell
// that a window would have painted the frame after the input whole.
func (p *Probe) WholeRepaints() uint64 { return p.world().delivered }

// Draw runs one frame into img, as RenderTo followed by Frame would, and
// goes back to drawing nothing. The caller clears img and sizes the probe in
// logical pixels with Resize. Call it where GPU drawing is allowed: inside a
// ggfx FrameEvent, as the examples' offscreen renders do.
func (p *Probe) Draw(img *ggfx.Image) Size {
	p.RenderTo(img)
	defer p.RenderTo(nil)
	return p.Frame()
}

// OnInspect registers fn to receive every frame's inspect.Frame, as
// App.OnInspect does.
func (p *Probe) OnInspect(fn func(*inspect.Frame)) {
	p.sinks = append(p.sinks, fn)
	inspectorEnabled.Store(true)
}

// NewProbe creates a Probe that lays w out at size under the current root environment.
// The widget is held by a root owner, so effects it creates are disposed by
// Close.
func NewProbe(w Widget, size Size) *Probe {
	return ProbeBuilder(func() Widget { return w }, size)
}

// ProbeApp creates a Probe from a Builder with Window-identical Tight root
// constraints, matching how a real Window lays out its root tree.
func ProbeApp(build Builder, size Size) *Probe {
	return ProbeBuilder(build, size)
}

// ProbeWidget creates a Probe for a single widget with Loose root constraints
// so Frame measures the widget at its natural or clamped size up to size.
func ProbeWidget(w Widget, size Size) *Probe {
	return NewProbe(w, size).Loose()
}

// ProbeBuilder creates a Probe from a Builder, as New does for an App: build
// runs once under a root owner, and
// setup functions run first.
//
//	p := ggui.ProbeBuilder(func() ggui.Widget { return widget.Textf("%d", n) }, ggui.Sz(100, 20))
func ProbeBuilder(build Builder, size Size) *Probe {
	p := &Probe{size: size}
	p.init(p, nil, func() Widget {
		w := build()
		if p.loose && w != nil {
			return probeLooseRoot{child: w}
		}
		return w
	})
	p.headless()
	return p
}

// Loose makes the probe lay its root widget out under loose constraints
// (Loose(size)) rather than tight ones, so Frame returns the root's natural or
// clamped size up to size. Call it before the first frame.
func (p *Probe) Loose() *Probe {
	if !p.loose {
		p.loose = true
		if p.root != nil {
			p.root = probeLooseRoot{child: p.root}
			p.rootCache.valid = false
			p.rootCache.dirty = true
			reactive.RequestLayout()
		}
	}
	return p
}

type probeLooseRoot struct {
	widgetseal.Impl
	child Widget
}

func (r probeLooseRoot) Layout(c Constraints, env Env) Size {
	return MeasureWidget(r.child, Loose(c.Max()), env)
}

func (r probeLooseRoot) Paint(dst *Canvas, rect Rect) {
	dst.Paint(r.child, rect)
}

func (r probeLooseRoot) Baseline() (float64, bool) { return BaselineOf(r.child) }
func (r probeLooseRoot) Vacant() bool              { return IsVacant(r.child) }
func (r probeLooseRoot) ProxyChild() Widget        { return r.child }

func probeState[T any](p *Probe, zero T) *StateValue[T] {
	return reactive.Untrack(func() *StateValue[T] {
		var s *StateValue[T]
		if p.owner != nil {
			reactive.WithOwner(p.owner, func() { s = State(zero) })
		} else {
			dispose := p.runtime().Root(func() { s = State(zero) })
			dispose()
		}
		return s
	})
}

func (p *Probe) systemDarkSignal() *StateValue[bool] {
	if p.systemDark == nil {
		p.systemDark = probeState(p, false)
	}
	return p.systemDark
}

func (p *Probe) reducedMotionSignal() *StateValue[bool] {
	if p.reducedMotion == nil {
		p.reducedMotion = probeState(p, false)
	}
	return p.reducedMotion
}

func (p *Probe) highContrastSignal() *StateValue[bool] {
	if p.highContrast == nil {
		p.highContrast = probeState(p, false)
	}
	return p.highContrast
}

func (p *Probe) accentColorSignal() *StateValue[color.NRGBA] {
	if p.accentColor == nil {
		p.accentColor = probeState(p, color.NRGBA{})
	}
	return p.accentColor
}

// SetSystemDark sets what SystemDark reports under p, notifying reactive
// readers on the next Flush or Frame.
func (p *Probe) SetSystemDark(v bool) *Probe {
	reactive.Set(p.systemDarkSignal(), v)
	return p
}

// SetReducedMotion sets what SystemReducedMotion reports under p, notifying
// reactive readers on the next Flush or Frame.
func (p *Probe) SetReducedMotion(v bool) *Probe {
	reactive.Set(p.reducedMotionSignal(), v)
	return p
}

// SetHighContrast sets what SystemHighContrast reports under p, notifying
// reactive readers on the next Flush or Frame.
func (p *Probe) SetHighContrast(v bool) *Probe {
	reactive.Set(p.highContrastSignal(), v)
	return p
}

// SetAccentColor sets what SystemAccentColor reports under p, notifying
// reactive readers on the next Flush or Frame. Zero A means unavailable.
func (p *Probe) SetAccentColor(c color.NRGBA) *Probe {
	reactive.Set(p.accentColorSignal(), c)
	return p
}

// Env returns the probe's root environment without subscribing.
func (p *Probe) Env() Env {
	return reactive.Peek(p.world().environment())
}

// SurfaceEnv returns the environment at the window surface, including
// root providers as of the last layout. Env returns the base environment.
func (p *Probe) SurfaceEnv() Env { return p.surfaceEnv() }

// SetEnv replaces the probe's root environment and invalidates layout.
func (p *Probe) SetEnv(env Env) *Probe {
	reactive.Set(p.world().environment(), env)
	return p
}

// Setup registers fn to run under the probe's root owner before the first
// build, as App.Setup does. Call it before the first frame.
func (p *Probe) Setup(fn func()) *Probe {
	p.setup = append(p.setup, fn)
	return p
}

// Close disposes the root owner and everything built under it.
func (p *Probe) Close() {
	p.close()
	reactive.UnmarkUIThread(p.runtime())
}

// Port returns a goroutine-safe Port bound to this probe's lifetime.
// Posts are rejected once the probe closes.
func (p *Probe) Port() Port {
	return Port{owner: p.owner, post: p.tryPost}
}

// RequestClose asks to close as a window's close button does: the
// OnCloseRequest handlers run now, and the probe closes if they all agree.
// It reports whether it closed.
func (p *Probe) RequestClose() bool {
	if !p.closeAllowed() {
		return false
	}
	p.Close()
	return true
}

// Resize changes the viewport; the next frame lays the tree out again.
func (p *Probe) Resize(size Size) { p.size = size }

// Flush runs effects until they settle, without a frame, for a test that
// reads a DerivedValue or a widget built by an effect before the first frame. It
// panics with ErrCycle when they never settle.
func (p *Probe) Flush() {
	p.start()
	if err := p.settle(p.size); err != nil {
		panic(err)
	}
}

// LayoutCount returns how many full root layout passes have executed on p.
// Paint-only reactive updates (via Paint.Get or RecordPaintRead) do not
// increment LayoutCount.
func (p *Probe) LayoutCount() uint64 { return p.layoutCount }

// LastPaintDamage returns the damaged regions painted by the most recent
// Paint-only partial frame, or nil if the last frame ran a whole paint.
func (p *Probe) LastPaintDamage() []Rect {
	if len(p.lastDamage) == 0 {
		return nil
	}
	return slices.Clone(p.lastDamage)
}

// Diagnostics returns a copy of all structured Diagnostics reported on p's
// world since creation or the last ClearDiagnostics call.
func (p *Probe) Diagnostics() []Diagnostic {
	return p.world().diagnostics()
}

// ClearDiagnostics discards all diagnostics recorded on p's world so far.
func (p *Probe) ClearDiagnostics() {
	p.world().clearDiagnostics()
}

// ExpectDiagnostics marks kinds as expected so Strict and StrictDiagnostics
// do not fail when a diagnostic with one of those kinds is reported.
func (p *Probe) ExpectDiagnostics(kinds ...string) *Probe {
	if p.expectedDiags == nil {
		p.expectedDiags = make(map[string]bool, len(kinds))
	}
	for _, k := range kinds {
		p.expectedDiags[k] = true
	}
	return p
}

// StrictDiagnostics fails t if any unexpected Diagnostic (not listed via
// ExpectDiagnostics) has been reported on p.
func (p *Probe) StrictDiagnostics(t testing.TB) {
	t.Helper()
	for _, d := range p.Diagnostics() {
		if !p.expectedDiags[d.Kind] {
			t.Fatalf("ggui: unexpected diagnostic: %s", d.String())
		}
	}
}

// LiveComputations returns the count of currently live (non-disposed) reactive
// computations owned by p's runtime, or 0 if p has no runtime.
func (p *Probe) LiveComputations() int {
	if p == nil || p.rt == nil {
		return 0
	}
	return p.rt.Live()
}

// AssertCleanClose closes p and fails t if any reactive computation remains
// live in p's runtime or if any unexpected Diagnostic (not listed via
// ExpectDiagnostics) was recorded.
func (p *Probe) AssertCleanClose(t testing.TB) {
	t.Helper()
	p.Close()
	if live := p.LiveComputations(); live != 0 {
		t.Fatalf("ggui: Probe.AssertCleanClose leaked %d live computations after Close", live)
	}
	p.StrictDiagnostics(t)
}

// Strict enables differential rendering oracle mode and strict diagnostic
// checking on p. After every Frame that takes an incremental, skipped-layout,
// or partial-paint path, p runs a fresh full layout and paint reference pass
// and panics if layout rects, hit-test regions, semantics tree, or draw
// operations diverge, or if any unexpected Diagnostic was reported.
func (p *Probe) Strict() *Probe {
	p.strict = true
	return p
}

// Frame runs one frame: posted work, animations, effects, then layout when
// something moved and paint, collecting the hit regions the next event is
// routed to. It returns the root's size.
func (p *Probe) Frame() Size {
	p.start()
	p.beginFrame()
	if err := p.tick(true); err != nil {
		panic(err)
	}
	return p.paintFrame()
}

func (p *Probe) paintFrame() Size {
	if p.root == nil {
		return Size{}
	}
	c := &p.canvas
	f := c.fs()
	f.pointer, f.hasPointer = p.pointer, p.hasPointer
	p.laidThisFrame = false
	p.lastDamage = p.lastDamage[:0]

	var preKeeps map[retainKey]any
	var preInput inputView
	if p.strict {
		preKeeps = f.retained.snapshot()
		preInput.take(&p.input)
		preInput.pointer, preInput.hasPointer = p.pointer, p.hasPointer
	}

	// 2-channel Paint-only fast path: skip Layout and paint only damaged regions
	// when the last whole paint already reflects the latest layout. Where the
	// last paint left something moving, no signal's damage says so, and the
	// frame is painted whole, or what moves would stay as it was.
	moving := len(f.motion) > 0 || f.motionLost
	if p.hasWholeFrame && !moving && p.paintedLayoutCount == p.layoutCount && len(p.sinks) == 0 && !p.overlays.active() && !f.overlaid && p.paintOnlyChange(p.size) {
		if err := p.settle(p.size); err != nil {
			panic(err)
		}
		if p.closed || p.root == nil {
			return Size{}
		}
		if !p.laidThisFrame && p.paintDirty && !p.effectsRan() {
			p.commitPaintDepVersions()
			damage := slices.Clone(p.paintDamages)
			p.paintDirty = false
			p.paintDamages = p.paintDamages[:0]
			if len(damage) == 0 {
				f.layers.EndPartialFrame()
				if p.strict {
					p.verifyStrict(true, nil, preKeeps, preInput)
				}
				return p.rootSize
			}
			p.lastDamage = append(p.lastDamage[:0], damage...)
			if p.runPartialPaint(damage) {
				if p.strict {
					p.verifyStrict(true, damage, preKeeps, preInput)
				}
				return p.rootSize
			}
			p.lastDamage = p.lastDamage[:0]
		}
	}

	defer c.trimLayers()

	if p.strict {
		f.strict.reset(true)
	} else {
		f.strict.capture = false
	}
	var refCanvas *Canvas
	var retryPaint func(*frameState) bool
	if p.strict {
		// Verify layout, hit regions, and draw ops immediately after paintTree
		// and before post-paint focus/trap delivery mutates widget Focused flags.
		retryPaint = func(fs *frameState) bool {
			refCanvas = p.verifyStrictPass(false, nil, preKeeps, preInput, fs.strict.widgets, fs.hits, fs.strict.draws)
			return false
		}
	}
	ok, err := p.paint(paintPass{size: p.size, tracing: len(p.sinks) > 0, hooks: probeHooks{p}, retryPaint: retryPaint})
	if err != nil {
		panic(err)
	}
	if !ok {
		return Size{}
	}
	p.hasWholeFrame = true
	p.paintDirty = false
	p.paintDamages = p.paintDamages[:0]
	if p.strict {
		p.lastWholeWidgets = append(p.lastWholeWidgets[:0], f.strict.widgets...)
		p.lastWholeDraws = append(p.lastWholeDraws[:0], f.strict.draws...)
		p.hasStrictBaseline = true
		f.strict.capture = false
		p.checkStrictDiagnostics()
		if refCanvas != nil {
			var sb a11y.Builder
			refSem := buildSemTree(refCanvas, p.input.focused, nil, &sb)
			if err := diffStrictSemantics(p.semantics(), refSem); err != "" {
				panic("ggui: Probe.Strict semantics mismatch: " + err)
			}
		}
	}
	return p.rootSize
}

func (p *Probe) runPartialPaint(damage []Rect) bool {
	c := &p.canvas
	f := p.beginPaint(c)
	defer endPaint(f)
	f.logical = p.size
	if p.strict {
		f.strict.reset(true)
	} else {
		f.strict.capture = false
	}
	committed := false
	f.partial, f.regions = true, damage
	defer func() {
		f.partial, f.regions = false, nil
		f.strict.capture = false
		if !committed {
			p.cancelForgetPaintDeps()
			f.retained.abortPartial()
		}
	}()
	p.markForgottenPaintDeps(damage, Rect{Size: p.size})
	var mergedDraws []strictDrawOp
	if p.strict && p.hasStrictBaseline {
		mergedDraws = p.lastWholeDraws
	}
	func() {
		mg := p.beginRecordPaint(f)
		defer p.endRecordPaint(mg)
		defer reactive.EnterLayout()()
		prev := p.world().beginPaintPass(&p.rootCache)
		defer p.world().endPaintPass(prev)
		for _, d := range damage {
			f.setDamage(d)
			if p.strict && p.hasStrictBaseline {
				f.strict.draws = f.strict.draws[:0]
			}
			at := c.clipDamage(d)
			at.Paint(p.root, Rect{Size: p.rootSize})
			if p.strict && p.hasStrictBaseline {
				mergedDraws = mergeSinglePartialDraws(mergedDraws, f.strict.draws, at.clip) // all d reaches of its pixels
			}
		}
	}()
	if len(f.overlays) > 0 || f.spilled {
		clear(f.overlays)
		f.overlays = f.overlays[:0]
		return false
	}
	p.sweepForgottenPaintDeps()
	f.retained.endPartial()
	committed = true
	if p.strict && p.hasStrictBaseline {
		p.lastWholeDraws = mergedDraws
	}
	f.layers.EndPartialFrame()
	return true
}

func (p *Probe) checkStrictDiagnostics() {
	for _, d := range p.Diagnostics() {
		if !p.expectedDiags[d.Kind] {
			panic(fmt.Sprintf("ggui: Probe.Strict unexpected diagnostic: %s", d.String()))
		}
	}
}

func (p *Probe) verifyStrict(wasPartial bool, damage []Rect, preKeeps map[retainKey]any, preInput inputView) {
	p.checkStrictDiagnostics()
	if p.closed || p.root == nil || !p.hasStrictBaseline {
		return
	}
	refCanvas := p.verifyStrictPass(wasPartial, damage, preKeeps, preInput, p.lastWholeWidgets, p.input.regions, p.lastWholeDraws)
	if refCanvas == nil {
		return
	}
	var sb a11y.Builder
	refSem := buildSemTree(refCanvas, p.input.focused, nil, &sb)
	if err := diffStrictSemantics(p.semantics(), refSem); err != "" {
		panic("ggui: Probe.Strict semantics mismatch: " + err)
	}
}

func (p *Probe) verifyStrictPass(wasPartial bool, damage []Rect, preKeeps map[retainKey]any, preInput inputView, incWidgets []strictWidgetRect, incHits []hitRegion, incDraws []strictDrawOp) *Canvas {
	if p.closed || p.root == nil {
		return nil
	}
	p.strictRunning = true
	defer func() { p.strictRunning = false }()

	w := p.world()
	clk := &w.frame
	savedRootSize := p.rootSize
	p.rootCache.invalidateDeep()

	var refSize Size
	reactive.WithOwner(p.owner, func() {
		clk.inLayout.Add(1)
		defer clk.inLayout.Add(-1)
		defer reactive.EnterLayout()()
		w.beginLayoutPass()
		defer w.endLayoutPass()
		p.rootCache.child = p.root
		p.rootCache.scopeOwner = p.owner
		env := p.layoutEnv()
		refSize = p.rootCache.Layout(Tight(p.size), env)
		if p.overlays.active() {
			p.overlays.layout(p.size, p.surfaceEnv())
		}
	})
	if refSize != savedRootSize {
		panic(fmt.Sprintf("ggui: Probe.Strict mismatch: root size incremental=%v reference=%v", savedRootSize, refSize))
	}

	refCanvas := &Canvas{scale: p.canvas.scale}
	rf := refCanvas.fs()
	rf.beginPass(clk)
	rf.world = w
	defer rf.endPass()
	rf.logical = p.size
	rf.inputView = preInput
	rf.retained.loadPrevSnapshot(preKeeps)
	rf.strict.reset(true)
	refCanvas.resetSemantics()
	p.paintTree(refCanvas)

	// 1. Compare layout widget rects.
	if err := diffStrictWidgets(incWidgets, rf.strict.widgets); err != "" {
		panic("ggui: Probe.Strict layout rect mismatch: " + err)
	}

	// 2. Compare hit-test regions.
	if err := diffStrictHits(incHits, rf.hits); err != "" {
		panic("ggui: Probe.Strict hit-region mismatch: " + err)
	}

	// 3. Compare recorded draw operations (catches stale paint in skipped regions
	// and z-order inversions across overlapping draws).
	if err := diffStrictDraws(incDraws, rf.strict.draws); err != "" {
		mode := "skipped-layout"
		if wasPartial {
			mode = fmt.Sprintf("partial(damage=%d)", len(damage))
		} else if p.laidThisFrame {
			mode = "incremental-layout"
		}
		panic(fmt.Sprintf("ggui: Probe.Strict paint mismatch (%s): %s", mode, err))
	}
	return refCanvas
}

func overlapsRect(r, d Rect) bool {
	if r.Empty() {
		return d.Contains(r.Origin)
	}
	return r.Overlaps(d)
}

func mergeSinglePartialDraws(prev, partial []strictDrawOp, d Rect) []strictDrawOp {
	n := len(prev)
	replaced := make([]bool, n)
	for i, op := range prev {
		if overlapsRect(op.vis, d) {
			replaced[i] = true
		}
	}
	buckets := make([][]strictDrawOp, n+1)
	usedSlot := make([]bool, n)
	cursor := 0
	for _, pOp := range partial {
		pos := -1
		for j := cursor; j < n; j++ {
			if replaced[j] && !usedSlot[j] && prev[j].kind == pOp.kind && prev[j].rect == pOp.rect {
				pos = j
				break
			}
		}
		if pos < 0 {
			for j := cursor; j < n; j++ {
				if replaced[j] && !usedSlot[j] && prev[j].rect == pOp.rect {
					pos = j
					break
				}
			}
		}
		if pos >= 0 {
			usedSlot[pos] = true
			cursor = pos
			if pOp.vis.Empty() {
				pOp.vis = prev[pos].vis
			} else if !prev[pos].vis.Empty() {
				pOp.vis = prev[pos].vis.Union(pOp.vis)
			}
			buckets[pos] = append(buckets[pos], pOp)
		} else {
			target := cursor
			if target == 0 {
				target = n
				for j := 0; j < n; j++ {
					if replaced[j] {
						target = j
						break
					}
				}
			}
			buckets[target] = append(buckets[target], pOp)
		}
	}
	out := make([]strictDrawOp, 0, n+len(partial))
	for i := 0; i < n; i++ {
		if len(buckets[i]) > 0 {
			out = append(out, buckets[i]...)
		}
		if !replaced[i] {
			out = append(out, prev[i])
		}
	}
	out = append(out, buckets[n]...)
	return out
}

func diffStrictWidgets(inc, ref []strictWidgetRect) string {
	if len(inc) != len(ref) {
		return fmt.Sprintf("widget count incremental=%d reference=%d", len(inc), len(ref))
	}
	for i := range inc {
		if inc[i].typ != ref[i].typ || inc[i].rect != ref[i].rect {
			return fmt.Sprintf("widget[%d] incremental=(%v %s) reference=(%v %s)",
				i, inc[i].typ, formatRect(inc[i].rect), ref[i].typ, formatRect(ref[i].rect))
		}
	}
	return ""
}

func diffStrictHits(inc, ref []hitRegion) string {
	if len(inc) != len(ref) {
		return fmt.Sprintf("hit count incremental=%d reference=%d", len(inc), len(ref))
	}
	for i := range inc {
		a, b := &inc[i], &ref[i]
		if a.rect != b.rect || a.full != b.full || a.role != b.role || a.label != b.label || a.parent != b.parent || !xutil.Same(a.id, b.id) {
			return fmt.Sprintf("hit[%d] incremental=(rect=%s role=%q label=%q id=%v) reference=(rect=%s role=%q label=%q id=%v)",
				i, formatRect(a.rect), a.role, a.label, a.id, formatRect(b.rect), b.role, b.label, b.id)
		}
	}
	return ""
}

func diffStrictSemantics(inc, ref *SemTree) string {
	if inc.Len() != ref.Len() {
		return fmt.Sprintf("node count incremental=%d reference=%d", inc.Len(), ref.Len())
	}
	if !slices.Equal(inc.Roots(), ref.Roots()) {
		return fmt.Sprintf("roots incremental=%v reference=%v", inc.Roots(), ref.Roots())
	}
	if inc.FocusIndex() != ref.FocusIndex() {
		return fmt.Sprintf("focused index incremental=%d reference=%d", inc.FocusIndex(), ref.FocusIndex())
	}
	for i := range inc.Len() {
		a, b := inc.Ref(i), ref.Ref(i)
		if a.Rect != b.Rect || a.Full != b.Full || a.Parent != b.Parent ||
			!slices.Equal(a.Children, b.Children) ||
			!xutil.Same(a.ID.ID, b.ID.ID) ||
			!sameNode(&a.Node, &b.Node) {
			return fmt.Sprintf("node[%d] incremental=(role=%q name=%q val=%q rect=%s) reference=(role=%q name=%q val=%q rect=%s)",
				i, a.Node.Role, a.Node.Name, a.Node.Value, formatRect(a.Rect),
				b.Node.Role, b.Node.Name, b.Node.Value, formatRect(b.Rect))
		}
	}
	return ""
}

func drawOpsOverlap(a, b strictDrawOp) bool {
	if a.rect.Empty() && b.rect.Empty() {
		return a.rect.Origin == b.rect.Origin
	}
	if a.rect.Empty() {
		return b.rect.Contains(a.rect.Origin)
	}
	if b.rect.Empty() {
		return a.rect.Contains(b.rect.Origin)
	}
	return a.rect.Overlaps(b.rect)
}

// diffStrictDraws compares two draw lists while preserving exact relative paint
// order for any two operations whose rects overlap (catching z-order inversions
// such as red-over-blue vs blue-over-red), while allowing disjoint rects from
// partial-damage merges to appear in any order.
func diffStrictDraws(inc, ref []strictDrawOp) string {
	if len(inc) != len(ref) {
		used := make([]bool, len(ref))
		for i, op := range inc {
			matched := false
			for j, rop := range ref {
				if !used[j] && rop.same(op) {
					used[j] = true
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Sprintf("draw count incremental=%d reference=%d (extra incremental draw[%d]: kind=%d rect=%s rgba=%#x text=%q)",
					len(inc), len(ref), i, op.kind, formatRect(op.rect), op.rgba, op.extra)
			}
		}
		for j, rop := range ref {
			if !used[j] {
				return fmt.Sprintf("draw count incremental=%d reference=%d (missing reference draw[%d]: kind=%d rect=%s rgba=%#x text=%q)",
					len(inc), len(ref), j, rop.kind, formatRect(rop.rect), rop.rgba, rop.extra)
			}
		}
		return fmt.Sprintf("draw count incremental=%d reference=%d", len(inc), len(ref))
	}
	used := make([]bool, len(ref))
	for i, op := range inc {
		matched := -1
		for j, rop := range ref {
			if used[j] || !rop.same(op) {
				continue
			}
			for k := 0; k < j; k++ {
				if !used[k] && drawOpsOverlap(ref[k], rop) {
					return fmt.Sprintf("z-order mismatch at draw[%d]: incremental painted (kind=%d rect=%s rgba=%#x text=%q) before overlapping reference draw[%d] (kind=%d rect=%s rgba=%#x text=%q)",
						i, op.kind, formatRect(op.rect), op.rgba, op.extra,
						k, ref[k].kind, formatRect(ref[k].rect), ref[k].rgba, ref[k].extra)
				}
			}
			matched = j
			break
		}
		if matched < 0 {
			return fmt.Sprintf("draw[%d] incremental=(kind=%d rect=%s rgba=%#x text=%q) has no match in reference",
				i, op.kind, formatRect(op.rect), op.rgba, op.extra)
		}
		used[matched] = true
	}
	return ""
}

// Advance moves the probe's clock forward by d and runs a frame, so
// animations step by exactly d. The first call fixes the probe's clock at
// the current time; from then on its frames, and Now and every other
// reading of the time in them, see the time Advance set. Other probes and
// the App keep their own clocks.
//
//	p.Advance(150 * time.Millisecond) // a 300ms tween is now halfway
func (p *Probe) Advance(d time.Duration) {
	p.advanceClock(d)
	p.Frame()
}

// probeStep is the time Settle moves the clock a frame: a display's
// refresh at 60 Hz.
const probeStep = time.Second / 60

// Settle advances the probe's clock a frame at a time until nothing asks
// for another: every Ease, Motion, Tween and Spring has arrived, no layout
// is waiting and no posted work is queued. It reports whether that
// happened within limit of the probe's time, which a look that loops on,
// a Timeline that repeats or a widget reading Now each frame, never lets
// it. A caret's blink, a tooltip's delay and a spinner's pace wake a
// window at a time of their own and are not waited for, and neither is an
// OnFrame handler, which runs with every frame there is.
//
//	p.Move(save.Center())
//	p.Settle(time.Second) // the hover has eased in
//
// It is Advance in a loop, so it fixes the probe's clock as Advance does.
func (p *Probe) Settle(limit time.Duration) bool {
	p.Advance(0)
	for spent := time.Duration(0); p.moving(); {
		if spent >= limit {
			return false
		}
		// No further than limit: what would arrive only past it has not.
		step := min(probeStep, limit-spent)
		p.Advance(step)
		spent += step
	}
	return true
}

// moving reports whether the last frame left something that wants another
// without waiting for input, as a window's wantsFrame does of its own.
func (p *Probe) moving() bool {
	if p.closed {
		return false
	}
	if (p.root != nil && layoutGen() != p.laidGen) || p.world().frame.timeRead() || p.hasPosted() {
		return true
	}
	w := p.world()
	if w.anims.active() {
		return true
	}
	if parent := w.unattachedParent(); parent != nil && parent.anims.active() {
		return true
	}
	return false
}

// waitPoll is how long WaitFor sleeps between the frames it runs.
const waitPoll = 2 * time.Millisecond

// WaitFor runs frames until cond holds, for work done on another
// goroutine that hands its result back with Post, as Async and Resource
// do: each frame runs what was posted before it. It reports whether cond
// came to hold, and gives up once timeout has passed, by the wall clock
// and not the probe's. cond is looked at after every frame, the last one
// too, so a frame that ran long does not fail a condition that holds by
// the end of it:
//
//	p.Tap("Save")
//	if !p.WaitFor(func() bool { return !p.Read(m.Saving) }, 2*time.Second) {
//		t.Fatal("the save never finished")
//	}
//
// cond runs on the test's goroutine, between frames, where a probe's state
// may be read.
func (p *Probe) WaitFor(cond func() bool, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if p.closed {
			// Nothing more runs in a probe that is closed.
			return cond()
		}
		p.Frame()
		if cond() {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(waitPoll)
	}
}

func (p *Probe) dispatch(f frameInput) {
	p.pointer, p.hasPointer = f.pos, true
	p.Frame()
	p.deliver(f)
	if p.input.openingPress && !p.closed {
		// Finish the down's paint before a caller can change a binding or
		// present an unrelated modal. Leave posted work for the next Frame.
		p.paintFrame()
		p.input.openingPress = false
		return
	}
	if err := p.settle(p.size); err != nil {
		panic(err)
	}
}

// dispatchKey delivers keyboard/text input without overwriting the probe's
// pointer position, matching a real window where key presses keep the cursor
// where it last moved (or off-window if no pointer has entered yet).
func (p *Probe) dispatchKey(f frameInput) {
	if p.hasPointer {
		f.pos = p.pointer
	} else {
		f.pos = Pt(-1e6, -1e6)
	}
	p.Frame()
	p.deliver(f)
	if err := p.settle(p.size); err != nil {
		panic(err)
	}
}

// Semantics runs a frame and returns the accessibility tree it published:
// every element on screen, nested as the widgets described it, including
// the ones Probe.Find cannot see because they take no input. A test asserts
// its shape with String.
func (p *Probe) Semantics() *SemTree {
	p.Frame()
	return p.semantics()
}

// Found is a region a Find located: where it is and what it is.
type Found struct {
	Rect  Rect
	Role  Role
	Label string
}

// Center returns the middle of the region, where a click lands.
func (f Found) Center() Point {
	return Pt(f.Rect.Origin.X+f.Rect.Size.W/2, f.Rect.Origin.Y+f.Rect.Size.H/2)
}

// Find returns the first region painted with label, after running a
// frame so the regions are current: a button by its text, a checkbox by
// its label, a field by its Name setting or placeholder.
func (p *Probe) Find(label string) (Found, bool) {
	return p.FindRole("", label)
}

// FindRole returns the first region painted with role and label; either
// may be empty to match any.
func (p *Probe) FindRole(role Role, label string) (Found, bool) {
	all := p.FindAll(role)
	for _, f := range all {
		if label == "" || f.Label == label {
			return f, true
		}
	}
	return Found{}, false
}

// FindSemantics returns the first node in the semantic tree with role and name;
// either may be empty to match any. Unlike Find and FindRole, this includes
// disabled controls and non-interactive text nodes.
func (p *Probe) FindSemantics(role Role, name string) (SemNode, bool) {
	return p.Semantics().Find(role, name)
}

// FindText returns the first semantic node whose Name or Value equals text,
// covering plain text widgets, headings, alerts, and controls.
func (p *Probe) FindText(text string) (SemNode, bool) {
	sem := p.Semantics()
	for _, n := range sem.All() {
		if n.Name == text || n.Value == text {
			return n, true
		}
	}
	return SemNode{}, false
}

// FindAll returns every region painted with role, in paint order, or every
// region with a role when role is empty.
func (p *Probe) FindAll(role Role) []Found {
	p.Frame()
	return foundIn(&p.input, role)
}

// foundIn returns every region in routes to with role, in paint order, or
// every region with a role when role is empty.
func foundIn(in *inputState, role Role) []Found {
	var out []Found
	for i := range in.regions {
		r := &in.regions[i]
		if r.role == "" || (role != "" && r.role != role) {
			continue
		}
		out = append(out, Found{Rect: r.rect, Role: r.role, Label: r.label})
	}
	return out
}

// Tap clicks the middle of the first region labelled label, and panics
// when there is none.
func (p *Probe) Tap(label string) {
	f, ok := p.Find(label)
	if !ok {
		panic("ggui: Probe.Tap: nothing labelled " + label)
	}
	p.Click(f.Center())
}

// Move puts the pointer at pos with no buttons held, which drives hover,
// cursor shape and, after Press, dragging.
func (p *Probe) Move(pos Point) { p.dispatch(frameInput{pos: pos}) }

// MoveWith is Move with mods held, as ⌘ over a link.
func (p *Probe) MoveWith(pos Point, mods Mods) { p.dispatch(frameInput{pos: pos, mods: mods}) }

// Press pushes the left button down at pos.
func (p *Probe) Press(pos Point) {
	p.dispatch(frameInput{pos: pos, down: []MouseButton{MouseButtonLeft}})
}

// Release lets the left button go at pos.
func (p *Probe) Release(pos Point) {
	p.dispatch(frameInput{pos: pos, up: []MouseButton{MouseButtonLeft}})
}

// Click presses and releases the left button at pos.
func (p *Probe) Click(pos Point) {
	p.ClickButton(pos, MouseButtonLeft)
}

// ClickWith clicks at pos with mods held, as a Shift-click or ⌘-click.
func (p *Probe) ClickWith(pos Point, mods Mods) {
	p.dispatch(frameInput{pos: pos, down: []MouseButton{MouseButtonLeft}, mods: mods})
	p.dispatch(frameInput{pos: pos, up: []MouseButton{MouseButtonLeft}, mods: mods})
}

// ClickButton presses and releases the specified mouse button at pos.
func (p *Probe) ClickButton(pos Point, button MouseButton) {
	p.dispatch(frameInput{pos: pos, down: []MouseButton{button}})
	p.dispatch(frameInput{pos: pos, up: []MouseButton{button}})
}

// TouchDown puts a finger down at pos, as a touch screen reports its first
// one: it presses there as the left button does. TouchMove and TouchUp
// follow it, and a finger that moves far enough pans the scroll under it,
// which takes the gesture from the press.
func (p *Probe) TouchDown(pos Point) {
	p.dispatch(frameInput{touch: true, pos: pos, down: []MouseButton{MouseButtonLeft}})
}

// TouchMove moves the finger TouchDown put down to pos.
func (p *Probe) TouchMove(pos Point) { p.dispatch(frameInput{touch: true, pos: pos}) }

// TouchUp lifts the finger at pos.
func (p *Probe) TouchUp(pos Point) {
	p.dispatch(frameInput{touch: true, pos: pos, up: []MouseButton{MouseButtonLeft}})
}

// Scroll turns the wheel by delta over pos.
func (p *Probe) Scroll(pos, delta Point) { p.ScrollWith(pos, delta, Mods{}) }

// ScrollWith is Scroll with mods held, as Ctrl+wheel or ⌘+wheel to zoom or
// Shift+wheel to scroll sideways: a vertical delta with Shift alone held
// arrives in X, as it does from a window.
func (p *Probe) ScrollWith(pos, delta Point, mods Mods) {
	p.dispatch(frameInput{pos: pos, wheel: turnSideways(delta, mods, ScrollPhaseNone), mods: mods})
}

// ScrollPixels scrolls by delta logical pixels over pos with mods held, as a
// trackpad's precise scroll does. It has no ScrollPhase, so with Shift alone
// held a vertical delta arrives in X, as a wheel's does.
func (p *Probe) ScrollPixels(pos, delta Point, mods Mods) {
	p.dispatch(frameInput{pos: pos, wheelPx: turnSideways(delta, mods, ScrollPhaseNone), mods: mods})
}

// Type presses keys, one frame each, with mods held.
func (p *Probe) Type(mods Mods, keys ...KeyboardKey) {
	for _, k := range keys {
		p.dispatchKey(frameInput{keys: []KeyboardKey{k}, mods: mods})
	}
}

// Key presses each chord, written as ParseChord reads it, one frame each.
// "cmd+v" is ⌘V on macOS and Ctrl+V elsewhere, so a test that presses a
// shortcut with it passes on every platform. It panics on a malformed
// chord.
//
//	p.Key("cmd+a", "cmd+c")
func (p *Probe) Key(chords ...string) {
	for _, s := range chords {
		c := MustChord(s)
		p.Type(c.held(), c.Key)
	}
}

// Text delivers typed characters to the focused widget, as a platform
// without an IME would.
func (p *Probe) Text(s string) { p.dispatchKey(frameInput{text: s}) }

// TypeText presses key with mods held and delivers the text it typed, in
// one frame, as a platform without an IME does a key that types.
func (p *Probe) TypeText(mods Mods, key KeyboardKey, text string) {
	p.dispatchKey(frameInput{keys: []KeyboardKey{key}, text: text, mods: mods})
}

// KeyRelease lets go of each key, one frame each, with mods held.
func (p *Probe) KeyRelease(mods Mods, keys ...KeyboardKey) {
	for _, k := range keys {
		p.dispatchKey(frameInput{released: []KeyboardKey{k}, mods: mods})
	}
}

// DragOver drags files over the window at pos without dropping them, as
// the desktop reports while a drag is in progress; the zone under pos hears
// of it through OnDropHover. DragEnd, Drop or DropPaths ends it.
func (p *Probe) DragOver(pos Point) { p.dispatch(frameInput{pos: pos, drag: true, dragAt: pos}) }

// DragEnd abandons a drag started with DragOver, as letting go outside the
// window does.
func (p *Probe) DragEnd() { p.dispatch(frameInput{pos: p.pointer}) }

// Drop drops the root entries of fsys onto the window at pos, as the desktop
// would. A testing/fstest.MapFS is the easiest fsys to drop; the files it
// carries have no Path and are read through DroppedFile.Open.
func (p *Probe) Drop(pos Point, fsys fs.FS) {
	p.dispatch(frameInput{pos: pos, drop: droppedFiles(fsys)})
}

// DropPaths drops real files or directories onto the window at pos. Each
// file carries its absolute path and reads from its own directory.
func (p *Probe) DropPaths(pos Point, paths ...string) {
	p.dispatch(frameInput{pos: pos, drop: droppedPaths(paths)})
}

// Cursor returns the cursor shape the last event left the pointer with.
func (p *Probe) Cursor() CursorShape { return p.cursorAt(p.pointer) }

// Focused reports whether some region holds keyboard focus.
func (p *Probe) Focused() bool { return p.input.focused != nil }

// probeHooks are a Probe's paintHooks: the sinks see each frame.
type probeHooks struct{ p *Probe }

func (probeHooks) settled() {}

func (h probeHooks) painted() {
	p := h.p
	if len(p.sinks) == 0 {
		return
	}
	fr := inspectFrame(&p.canvas, p.semantics())
	for _, fn := range p.sinks {
		fn(fr)
	}
}

// Do runs an action under the probe's root owner, as Port.Post does. The
// action's UI carries no Env of its own: a read through it resolves against
// the probe's environment, and an overlay it presents is laid out under the
// surface Env (Env with the root's providers applied), as one presented from
// a tap or Port.Post is.
func (p *Probe) Do(fn Action) {
	if fn == nil || p.closed {
		return
	}
	prev := runningLoop()
	defer func() {
		if prev != nil {
			setRunning(prev)
		} else {
			reactive.SetRunningLoop(nil)
		}
	}()
	p.start()
	setRunning(&p.frameLoop)
	reactive.WithOwner(p.owner, func() { withUI(p.owner, p.tryPost, fn) })
}

// Read returns a snapshot without subscribing the caller.
func (p *Probe) Read[T any](src Source[T]) T {
	var v T
	p.Do(func(u UI) { v = u.Peek(src) })
	return v
}

// Set writes a binding in the probe's UI turn.
func (p *Probe) Set[T any](dst Binding[T], v T) { p.Do(SetTo(dst, v)) }

// Update transforms a state in the probe's UI turn.
func (p *Probe) Update[T any](dst *StateValue[T], fn func(T) T) {
	p.Do(func(u UI) { u.Update(dst, fn) })
}

// Edit mutates the store and publishes its changes.
func (p *Probe) Edit[M any](st *Store[M], fn func(*M)) { p.Do(StoreAction(st, fn)) }

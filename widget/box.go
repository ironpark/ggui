package widget

import (
	"fmt"
	"image/color"
	"math"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/render"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
)

// paintSourceRecorder reuses the Measure dependency callback on the general
// (non-leaf StateValue) readPaintSource path.
type paintSourceRecorder struct {
	dst    *ggui.Canvas
	bounds ggui.Rect
	recFn  func(reactive.LayoutSource, uint64)
}

func (r *paintSourceRecorder) record(dep reactive.LayoutSource, _ uint64) {
	recordPaintDep(r.dst, r.bounds, dep)
}

var paintSourceRecPool = xutil.Pool[*paintSourceRecorder]{
	New: func() *paintSourceRecorder {
		r := &paintSourceRecorder{}
		r.recFn = r.record
		return r
	},
}

// readPaintSource evaluates src on the Paint channel and records any reactive
// sources it reads as Paint-channel dependencies for bounds (converted to window
// coordinates via dst), so changes to src alone trigger a partial repaint of
// bounds without running Layout.
func readPaintSource[T any](dst *ggui.Canvas, bounds ggui.Rect, src ggui.Source[T]) T {
	if sv, ok := src.(*reactive.StateValue[T]); ok {
		out := reactive.GetIn(nil, sv)
		recordPaintDep(dst, bounds, sv)
		return out
	}
	rec := paintSourceRecPool.Get()
	rec.dst, rec.bounds = dst, bounds
	defer func() {
		rec.dst = nil
		paintSourceRecPool.Put(rec)
	}()
	mg := reactive.BeginMeasure(rec.recFn, false)
	defer mg.End()
	return reactive.Get(src)
}

// BoxWidget paints a rectangle and lays an optional child inside its padding
// and border. Build one with Box or EmptyBox.
type BoxWidget struct {
	widgetseal.Impl

	// Pointer-bearing fields grouped at offset 0 so GC ptrdata is minimal.
	child       ggui.Widget
	deco        *boxDeco  // shadows, gradient, dashed border, clip
	extra       *boxExtra // min/max limits, outline, reactive bindings
	fill        shownColor
	borderColor shownColor

	// Pure-scalar fields below: zero pointers.
	props       property.Owner
	corners     ggui.Corners
	padding     ggui.EdgeInsets
	childRect   ggui.Rect // inside the padding and border, from the last Layout
	renderSize  ggui.Size
	width       float64
	height      float64
	borderWidth float64
	slotHash    uint32
	slotMulti   bool
	widthSet    bool
	heightSet   bool
	laidOut     bool
}

// boxExtra holds less common BoxWidget properties (min/max limits, outline,
// and reactive bindings) so plain boxes stay small.
type boxExtra struct {
	slots           ggui.SlotScope
	widthSrc        ggui.Readable[float64]
	heightSrc       ggui.Readable[float64]
	fillSrc         ggui.Source[color.Color]
	borderWidthSrc  ggui.Source[float64]
	borderColorSrc  ggui.Source[color.Color]
	outlineColorSrc ggui.Source[color.Color]
	radiusSrc       ggui.Source[float64]
	paddingSrc      ggui.Source[ggui.EdgeInsets]
	outlineColor    shownColor
	env             ggui.Env
	minW, maxW      layout.Length
	minH, maxH      layout.Length
	outlineWidth    float64
}

// boxDeco is what few boxes paint: shadows, a gradient, a dashed border and
// a clip. A BoxWidget makes one only when one is set.
type boxDeco struct {
	shadows       []ggui.ShadowStyle
	gradient      ggui.Gradient      // as given; see BoxWidget.Gradient
	shownShadows  []ggui.ShadowStyle // shadows with their colors resolved
	shownGradient ggui.Gradient      // gradient with its colors resolved

	dash, dashGap float64
	dashes        dashedBorder

	// paintClipped paints the child at childAt; it is made once, when
	// Clip is first called, so a clipped Paint makes no closure.
	paintClipped func(dst *ggui.Canvas)
	childAt      ggui.Rect
}

// shownColor is a color property as it was given and as it is painted: the
// given color itself, or an EnvColor's value in the Env of the last layout.
type shownColor struct{ given, shown color.Color }

// set gives the property c. A widget lays out again for an EnvColor, given
// or replaced, since only layout knows its Env.
func (s *shownColor) set(c color.Color, changed func()) {
	cEnv, gEnv := ggui.IsEnvColor(c), ggui.IsEnvColor(s.given)
	if cEnv || gEnv {
		if cEnv && gEnv && c == s.given {
			return
		}
		changed()
		s.given, s.shown = c, c
		return
	}
	if sameColor(c, s.given) {
		return
	}
	s.given, s.shown = c, c
}

// sameColor compares two non-EnvColor color.Color values with zero allocations
// for standard color types and without panicking on non-comparable custom types.
func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	switch ca := a.(type) {
	case color.NRGBA:
		cb, ok := b.(color.NRGBA)
		return ok && ca == cb
	case color.RGBA:
		cb, ok := b.(color.RGBA)
		return ok && ca == cb
	case color.NRGBA64:
		cb, ok := b.(color.NRGBA64)
		return ok && ca == cb
	case color.RGBA64:
		cb, ok := b.(color.RGBA64)
		return ok && ca == cb
	case color.Gray:
		cb, ok := b.(color.Gray)
		return ok && ca == cb
	case color.Gray16:
		cb, ok := b.(color.Gray16)
		return ok && ca == cb
	case color.Alpha:
		cb, ok := b.(color.Alpha)
		return ok && ca == cb
	case color.Alpha16:
		cb, ok := b.(color.Alpha16)
		return ok && ca == cb
	}
	return property.Same(a, b)
}

func (s *shownColor) layout(env ggui.Env) {
	if s.given == nil {
		return
	}
	s.shown = ggui.ResolveColor(s.given, env)
}

// decorate returns the box's boxDeco, making it on first use.
func (b *BoxWidget) decorate() *boxDeco {
	if b.deco == nil {
		b.deco = new(boxDeco)
	}
	return b.deco
}

// extras returns the box's boxExtra, making it on first use.
func (b *BoxWidget) extras() *boxExtra {
	if b.extra == nil {
		b.extra = new(boxExtra)
	}
	return b.extra
}

// GGUISlotScope keeps standalone child geometry off the common Box path.
func (b *BoxWidget) GGUISlotScope(widgetseal.Token) *ggui.SlotScope {
	return &b.extras().slots
}

// GGUIFills tells a Row or Column a box fills what its child fills, so
// that Padding(Divider(), ...) is as long as a bare divider is, but for an
// axis it sets its own Width, Height or a minimum on.
func (b *BoxWidget) GGUIFills(token widgetseal.Token, env ggui.Env) ggui.Axes {
	own := b.ownAxes()
	if b.child == nil || own == ggui.AxisBoth {
		return ggui.AxisNone
	}
	return fillsOf(b.child, env) &^ own
}

// ownAxes are the axes the box sets a size on: a Width or Height, or a
// minimum above zero.
func (b *BoxWidget) ownAxes() ggui.Axes {
	var own ggui.Axes
	ex := b.extra
	if b.widthSet || ex != nil && ex.minW.Value() > 0 {
		own |= ggui.AxisX
	}
	if b.heightSet || ex != nil && ex.minH.Value() > 0 {
		own |= ggui.AxisY
	}
	return own
}

func (b *BoxWidget) hasExplicitCap() bool {
	if b.widthSet || b.heightSet {
		return true
	}
	if b.extra != nil && (b.extra.maxW.IsSet() || b.extra.maxH.IsSet()) {
		return true
	}
	return false
}

func (b *BoxWidget) borderInset() float64 {
	bw := b.borderWidth
	if !(bw > 0) || math.IsNaN(bw) || math.IsInf(bw, 0) {
		return 0
	}
	return bw
}

// Gradient fills the box with g, over its Fill and under its border, with
// the same rounded corners. A zero Gradient removes it. EnvColor stops are
// resolved at layout, as Fill's color is.
func (b *BoxWidget) Gradient(g ggui.Gradient) *BoxWidget {
	var was ggui.Gradient
	if b.deco != nil {
		was = b.deco.gradient
	}
	if property.Equal(g, was) {
		return b
	}
	if g.Themed() || was.Themed() {
		b.props.Changed()
	}
	d := b.decorate()
	d.gradient, d.shownGradient = g, g
	return b
}

// Box wraps a single non-nil child widget. Panics immediately if child is nil
// or a typed nil; use EmptyBox for a box with no child.
func Box(child ggui.Widget) *BoxWidget {
	mustChild("Box", child)
	return &BoxWidget{child: child}
}

// EmptyBox creates a box with no child, sized with Size, Width, Height, or
// parent constraints.
func EmptyBox() *BoxWidget {
	return &BoxWidget{}
}

// Child returns the single child wrapped by the box, or nil when empty.
func (b *BoxWidget) Child() ggui.Widget {
	if b == nil {
		return nil
	}
	return b.child
}

// Fill sets the background color and detaches any BindFill source. Nil paints nothing.
func (b *BoxWidget) Fill(c color.Color) *BoxWidget {
	if b.extra != nil && b.extra.fillSrc != nil {
		b.extra.fillSrc = nil
		b.props.Changed()
	}
	b.fill.set(c, b.props.Changed)
	return b
}

// BindFill follows a non-nil color source on the Paint channel, triggering a
// partial repaint without re-running Layout when the source changes.
func (b *BoxWidget) BindFill(src ggui.Source[color.Color]) *BoxWidget {
	property.Require(src, "BindFill")
	ex := b.extras()
	// Refresh the paint dependencies when replacing the source, even if
	// another widget has already requested a partial repaint.
	if !property.Same(ex.fillSrc, src) {
		ex.fillSrc = src
		b.props.Changed()
	}
	return b
}

// Shadow replaces the outer shadow layers. Calling it without arguments clears
// them. Shadows paint in argument order and do not reserve layout space.
func (b *BoxWidget) Shadow(styles ...ggui.ShadowStyle) *BoxWidget {
	if b.deco == nil && len(styles) == 0 {
		return b
	}
	d := b.decorate()
	themed := func(s ggui.ShadowStyle) bool { return ggui.IsEnvColor(s.Color) }
	if !slices.Equal(d.shadows, styles) && (slices.ContainsFunc(d.shadows, themed) || slices.ContainsFunc(styles, themed)) {
		b.props.Changed()
	}
	d.shadows = append(d.shadows[:0], styles...)
	d.shownShadows = append(d.shownShadows[:0], styles...)
	return b
}

// Radius rounds the corners of the fill and border, and of the shadows,
// gradient and Clip with them, in the shape the Env's ggui.CornerShapeKey
// names. Detaches any BindRadius source.
func (b *BoxWidget) Radius(r float64) *BoxWidget { return b.Corners(ggui.AllCorners(r)) }

// Corners is Radius with a radius for each corner: a bubble with one tight
// corner, a sheet rounded at the top alone. Detaches any BindRadius source.
func (b *BoxWidget) Corners(k ggui.Corners) *BoxWidget {
	if b.extra != nil && b.extra.radiusSrc != nil {
		b.extra.radiusSrc = nil
		b.props.Changed()
	}
	b.corners = k
	return b
}

// BindRadius follows a non-nil corner radius source on the Paint channel,
// triggering a partial repaint without re-running Layout when it changes.
func (b *BoxWidget) BindRadius(src ggui.Source[float64]) *BoxWidget {
	property.Require(src, "BindRadius")
	ex := b.extras()
	if !property.Same(ex.radiusSrc, src) {
		ex.radiusSrc = src
		b.props.Changed()
	}
	return b
}

// Clip paints the child clipped to the inside of the box: within the
// border's inner edge, whose corners are the box's own that far in, or
// square when there is no Radius. Content that runs to the box's edge, the
// last row of a table or an image, then keeps to its rounded corners. Input
// is clipped to that inside as a rectangle.
func (b *BoxWidget) Clip() *BoxWidget {
	d := b.decorate()
	if d.paintClipped == nil {
		d.paintClipped = func(dst *ggui.Canvas) { dst.PaintSlot(b, 0, b.child, d.childAt) }
	}
	return b
}

// Border draws a line of width w in color c inside the box's edge and reserves
// w on all four sides as border-box inset so the border never overlaps the
// child. Detaches any BindBorderWidth or BindBorderColor source. For a
// non-layout-occupying stroke such as a focus ring, use Outline.
func (b *BoxWidget) Border(w float64, c color.Color) *BoxWidget {
	defer property.Watch(&b.props, &b.borderWidth)()
	if b.extra != nil {
		if b.extra.borderWidthSrc != nil {
			b.extra.borderWidthSrc = nil
			b.props.Changed()
		}
		if b.extra.borderColorSrc != nil {
			b.extra.borderColorSrc = nil
			b.props.Changed()
		}
	}
	b.borderWidth = w
	b.borderColor.set(c, b.props.Changed)
	return b
}

// BindBorderWidth follows a non-nil border width source during layout (for
// border-box inset) and paint (for the border stroke) without rebuilding the box.
func (b *BoxWidget) BindBorderWidth(src ggui.Source[float64]) *BoxWidget {
	property.Require(src, "BindBorderWidth")
	ex := b.extras()
	if !property.Same(ex.borderWidthSrc, src) {
		ex.borderWidthSrc = src
		b.props.Changed()
	}
	return b
}

// BindBorderColor follows a non-nil border color source on the Paint channel,
// triggering a partial repaint without re-running Layout when it changes.
func (b *BoxWidget) BindBorderColor(src ggui.Source[color.Color]) *BoxWidget {
	property.Require(src, "BindBorderColor")
	ex := b.extras()
	if !property.Same(ex.borderColorSrc, src) {
		ex.borderColorSrc = src
		b.props.Changed()
	}
	return b
}

// Outline draws a stroke of width w in color c along the box's edge without
// reserving layout space or shifting the child. Detaches any BindOutlineColor
// source.
func (b *BoxWidget) Outline(w float64, c color.Color) *BoxWidget {
	if b.extra == nil && w <= 0 && c == nil {
		return b
	}
	ex := b.extras()
	if ex.outlineColorSrc != nil {
		ex.outlineColorSrc = nil
		b.props.Changed()
	}
	ex.outlineWidth = w
	ex.outlineColor.set(c, b.props.Changed)
	return b
}

// BindOutlineColor follows a non-nil outline color source on the Paint channel,
// triggering a partial repaint without re-running Layout when it changes.
func (b *BoxWidget) BindOutlineColor(src ggui.Source[color.Color]) *BoxWidget {
	property.Require(src, "BindOutlineColor")
	ex := b.extras()
	if !property.Same(ex.outlineColorSrc, src) {
		ex.outlineColorSrc = src
		b.props.Changed()
	}
	return b
}

// Dashed strokes the border with dashes of length dash separated by gap
// logical pixels, along its straight edges and round its corners in the
// shape they are rounded in. Both are stretched or squeezed a little so
// that a whole number of them goes round. A non-positive dash draws a solid
// border.
func (b *BoxWidget) Dashed(dash, gap float64) *BoxWidget {
	if math.IsNaN(dash) || dash < 0 {
		dash = 0
	}
	if math.IsNaN(gap) || gap < 0 {
		gap = 0
	}
	if b.deco == nil && dash == 0 && gap == 0 {
		return b
	}
	d := b.decorate()
	defer property.Watch(&b.props, &d.dash)()
	defer property.Watch(&b.props, &d.dashGap)()
	d.dash, d.dashGap = dash, gap
	return b
}

// Pad sets padding with the CSS shorthand Insets accepts and detaches any
// BindPadding source.
func (b *BoxWidget) Pad(sides ...float64) *BoxWidget {
	defer property.Watch(&b.props, &b.padding)()
	if b.extra != nil && b.extra.paddingSrc != nil {
		b.extra.paddingSrc = nil
		b.props.Changed()
	}
	b.padding = ggui.Insets(sides...)
	return b
}

// Padding sets per-side padding and detaches any BindPadding source.
func (b *BoxWidget) Padding(e ggui.EdgeInsets) *BoxWidget {
	defer property.Watch(&b.props, &b.padding)()
	if b.extra != nil && b.extra.paddingSrc != nil {
		b.extra.paddingSrc = nil
		b.props.Changed()
	}
	b.padding = e
	return b
}

// BindPadding follows a non-nil padding source during layout without rebuilding
// the box.
func (b *BoxWidget) BindPadding(src ggui.Source[ggui.EdgeInsets]) *BoxWidget {
	property.Require(src, "BindPadding")
	ex := b.extras()
	if !property.Same(ex.paddingSrc, src) {
		ex.paddingSrc = src
		b.props.Changed()
	}
	return b
}

func sameFloat(a, b float64) bool { return a == b || (math.IsNaN(a) && math.IsNaN(b)) }

// Size fixes both dimensions to explicit pixel lengths (including 0px).
func (b *BoxWidget) Size(w, h float64) *BoxWidget { return b.Width(w).Height(h) }

// Width fixes the width to an explicit pixel length (including 0px).
func (b *BoxWidget) Width(w float64) *BoxWidget {
	wasSet := b.widthSet
	b.widthSet = true
	var hadSrc bool
	if b.extra != nil && b.extra.widthSrc != nil {
		b.extra.widthSrc = nil
		hadSrc = true
	}
	changed := hadSrc || !sameFloat(b.width, w) || !wasSet
	b.width = w
	if changed {
		b.props.Changed()
	}
	return b
}

// BindWidth follows a non-nil width reader without rebuilding the box.
func (b *BoxWidget) BindWidth(r ggui.Readable[float64]) *BoxWidget {
	property.Require(r, "BindWidth")
	ex := b.extras()
	wasSet := b.widthSet
	changed := !property.Same(ex.widthSrc, r)
	ex.widthSrc = r
	b.widthSet = true
	if changed || !wasSet {
		b.props.Changed()
	}
	return b
}

// AutoWidth clears an explicit Width/BindWidth so the width sizes automatically.
func (b *BoxWidget) AutoWidth() *BoxWidget {
	bound := b.extra != nil && b.extra.widthSrc != nil
	if !b.widthSet && !bound {
		return b
	}
	b.widthSet = false
	b.width = 0
	if bound {
		b.extra.widthSrc = nil
	}
	b.props.Changed()
	return b
}

// Height fixes the height to an explicit pixel length (including 0px).
func (b *BoxWidget) Height(h float64) *BoxWidget {
	wasSet := b.heightSet
	b.heightSet = true
	var hadSrc bool
	if b.extra != nil && b.extra.heightSrc != nil {
		b.extra.heightSrc = nil
		hadSrc = true
	}
	changed := hadSrc || !sameFloat(b.height, h) || !wasSet
	b.height = h
	if changed {
		b.props.Changed()
	}
	return b
}

// BindHeight follows a non-nil height reader without rebuilding the box.
func (b *BoxWidget) BindHeight(r ggui.Readable[float64]) *BoxWidget {
	property.Require(r, "BindHeight")
	ex := b.extras()
	wasSet := b.heightSet
	changed := !property.Same(ex.heightSrc, r)
	ex.heightSrc = r
	b.heightSet = true
	if changed || !wasSet {
		b.props.Changed()
	}
	return b
}

// AutoHeight clears an explicit Height/BindHeight so the height sizes automatically.
func (b *BoxWidget) AutoHeight() *BoxWidget {
	bound := b.extra != nil && b.extra.heightSrc != nil
	if !b.heightSet && !bound {
		return b
	}
	b.heightSet = false
	b.height = 0
	if bound {
		b.extra.heightSrc = nil
	}
	b.props.Changed()
	return b
}

// AutoSize clears explicit Width and Height so both dimensions size automatically.
func (b *BoxWidget) AutoSize() *BoxWidget { return b.AutoWidth().AutoHeight() }

// MinWidth sets a minimum width in logical pixels.
func (b *BoxWidget) MinWidth(w float64) *BoxWidget {
	ex := b.extras()
	defer property.Watch(&b.props, &ex.minW)()
	ex.minW = layout.Px(w)
	return b
}

// MinHeight sets a minimum height in logical pixels.
func (b *BoxWidget) MinHeight(h float64) *BoxWidget {
	ex := b.extras()
	defer property.Watch(&b.props, &ex.minH)()
	ex.minH = layout.Px(h)
	return b
}

// MaxWidth caps the box's rendered and child width, padding and border included,
// even when stretched by a parent container (two-layer invariant).
func (b *BoxWidget) MaxWidth(w float64) *BoxWidget {
	ex := b.extras()
	defer property.Watch(&b.props, &ex.maxW)()
	ex.maxW = layout.Px(w)
	return b
}

// AutoMaxWidth removes an explicit MaxWidth cap.
func (b *BoxWidget) AutoMaxWidth() *BoxWidget {
	if b.extra == nil || b.extra.maxW.IsAuto() {
		return b
	}
	defer property.Watch(&b.props, &b.extra.maxW)()
	b.extra.maxW = layout.Auto
	return b
}

// MaxHeight caps the box's rendered and child height the way MaxWidth caps width.
func (b *BoxWidget) MaxHeight(h float64) *BoxWidget {
	ex := b.extras()
	defer property.Watch(&b.props, &ex.maxH)()
	ex.maxH = layout.Px(h)
	return b
}

// AutoMaxHeight removes an explicit MaxHeight cap.
func (b *BoxWidget) AutoMaxHeight() *BoxWidget {
	if b.extra == nil || b.extra.maxH.IsAuto() {
		return b
	}
	defer property.Watch(&b.props, &b.extra.maxH)()
	b.extra.maxH = layout.Auto
	return b
}

// Layout implements Widget.
func (b *BoxWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer b.props.Layout().EndLayout()
	b.fill.layout(env)
	b.borderColor.layout(env)
	if d := b.deco; d != nil {
		d.shownGradient = d.gradient.Resolve(env)
		for i, s := range d.shadows {
			d.shownShadows[i].Color = ggui.ResolveColor(s.Color, env)
		}
	}
	var limits layout.Limits
	if ex := b.extra; ex != nil {
		ex.env = env
		ex.outlineColor.layout(env)
		if ex.widthSrc != nil {
			b.width = reactive.Get(ex.widthSrc)
		}
		if ex.heightSrc != nil {
			b.height = reactive.Get(ex.heightSrc)
		}
		if ex.borderWidthSrc != nil {
			b.borderWidth = reactive.Get(ex.borderWidthSrc)
		}
		if ex.paddingSrc != nil {
			b.padding = reactive.Get(ex.paddingSrc)
		}
		limits.MinW = ex.minW
		limits.MaxW = ex.maxW
		limits.MinH = ex.minH
		limits.MaxH = ex.maxH
	}
	if b.widthSet {
		limits.Width = layout.Px(b.width)
	}
	if b.heightSet {
		limits.Height = layout.Px(b.height)
	}
	bw := b.borderInset()
	inset := ggui.EdgeInsets{
		Top:    b.padding.Top + bw,
		Right:  b.padding.Right + bw,
		Bottom: b.padding.Bottom + bw,
		Left:   b.padding.Left + bw,
	}
	var measure layout.MeasureFunc
	if b.child != nil {
		defer ggui.EndParentLayoutIn(env, b)
		measure = func(_ int, c ggui.Constraints) layout.Measurement {
			defer ggui.EnterLayoutSlotIn(env, b, 0).Leave()
			return measureWidget(b.child, c, env)
		}
	}
	result := layout.BoxWithLimits(c, inset, limits, measure)
	if (b.child != nil || b.hasExplicitCap()) && useSlot(env, &b.slotHash, &b.slotMulti) {
		ggui.StoreSlotStateIn(env, b, boxGeometry{result.Child, result.RenderSize})
	} else {
		b.childRect, b.renderSize = result.Child, result.RenderSize
	}
	b.laidOut = true
	return result.Size
}

// Baseline implements Baseliner: the child's, below the top padding and border.
func (b *BoxWidget) Baseline() (float64, bool) {
	if b.child == nil {
		return 0, false
	}
	defer ggui.EnterLayoutSlot(b, 0)()
	return baselineAt(b.child, b.padding.Top+b.borderInset())
}

// renderedRecter is implemented by widgets whose painted bounds can be smaller
// than the layout slot they returned (such as BoxWidget under the two-layer
// cap invariant). Input wrappers like Pointer/Tap/Focus use it so hit regions
// match rendered bounds rather than extending into empty slot space.
type renderedRecter interface {
	renderedRect(slot ggui.Rect) ggui.Rect
}

func hitRectOf(w ggui.Widget, slot ggui.Rect) ggui.Rect {
	for range 64 {
		if w == nil {
			return slot
		}
		if rr, ok := w.(renderedRecter); ok {
			return rr.renderedRect(slot)
		}
		p, ok := w.(ggui.ProxyWidget)
		if !ok {
			return slot
		}
		w = p.ProxyChild()
	}
	return slot
}

type boxGeometry struct {
	childRect  ggui.Rect
	renderSize ggui.Size
}

func (b *BoxWidget) geometry(dst *ggui.Canvas) boxGeometry {
	if b.slotMulti {
		if g, ok := ggui.LoadSlotStateFrom[boxGeometry](dst, b); ok {
			return g
		}
	}
	return boxGeometry{b.childRect, b.renderSize}
}

func (b *BoxWidget) renderedRect(r ggui.Rect) ggui.Rect {
	if b == nil {
		return r
	}
	return b.geometry(nil).renderedRect(b, r)
}

func (g boxGeometry) renderedRect(b *BoxWidget, r ggui.Rect) ggui.Rect {
	if b.laidOut && b.hasExplicitCap() {
		return ggui.Rct(r.Origin, ggui.Sz(min(r.Size.W, g.renderSize.W), min(r.Size.H, g.renderSize.H)))
	}
	return r
}

func (b *BoxWidget) shadowMargin(r ggui.Rect) ggui.Rect {
	if b.deco == nil || len(b.deco.shownShadows) == 0 {
		return r
	}
	out := r
	for _, s := range b.deco.shownShadows {
		if s.Color == nil {
			continue
		}
		if _, _, _, a := s.Color.RGBA(); a == 0 {
			continue
		}
		pad := max(s.Spread, 0) + max(s.Blur, 0) + 1
		sr := ggui.Rct(r.Origin.Add(s.Offset), r.Size).Grow(pad)
		out = out.Union(sr)
	}
	return out
}

// Paint implements Widget.
func (b *BoxWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	g := b.geometry(dst)
	boxRect := g.renderedRect(b, r)
	damageRect := b.shadowMargin(boxRect)
	fillCol := b.fill.shown
	borderW := b.borderWidth
	borderCol := b.borderColor.shown
	corners := b.corners
	var outlineW float64
	var outlineCol color.Color
	if ex := b.extra; ex != nil {
		if ex.fillSrc != nil {
			fillCol = ggui.ResolveColor(readPaintSource(dst, damageRect, ex.fillSrc), ex.env)
		}
		if ex.borderWidthSrc != nil {
			borderW = reactive.Get(ex.borderWidthSrc)
		}
		if ex.borderColorSrc != nil {
			borderCol = ggui.ResolveColor(readPaintSource(dst, damageRect, ex.borderColorSrc), ex.env)
		}
		if ex.radiusSrc != nil {
			corners = ggui.AllCorners(readPaintSource(dst, damageRect, ex.radiusSrc))
		}
		outlineW = ex.outlineWidth
		outlineCol = ex.outlineColor.shown
		if ex.outlineColorSrc != nil {
			outlineCol = ggui.ResolveColor(readPaintSource(dst, damageRect, ex.outlineColorSrc), ex.env)
		}
	}
	if b.deco != nil {
		for _, s := range b.deco.shownShadows {
			dst.ShadowRounded(boxRect, corners, s)
		}
	}
	dst.FillRounded(boxRect, corners, fillCol)
	if b.deco != nil {
		dst.FillGradientRounded(boxRect, corners, b.deco.shownGradient)
	}
	if borderW > 0 {
		if b.deco != nil && b.deco.dash > 0 {
			b.paintDashedBorder(dst, boxRect, corners, borderW, borderCol)
		} else {
			dst.StrokeRounded(boxRect, corners, borderW, borderCol)
		}
	}
	if b.child != nil {
		at := ggui.Rct(boxRect.Origin.Add(g.childRect.Origin), g.childRect.Size)
		if b.deco == nil || b.deco.paintClipped == nil {
			dst.PaintSlot(b, 0, b.child, at)
		} else {
			b.deco.childAt = at
			// To the border's own inner edge, which in a squircle is no smaller
			// squircle: content clipped to one would stop short of the border.
			dst.ClipRoundedInset(boxRect, corners, borderW, b.deco.paintClipped)
		}
	}
	if outlineW > 0 && outlineCol != nil {
		dst.StrokeRounded(boxRect, corners, outlineW, outlineCol)
	}
}

// InspectFields implements inspect.Fielder.
func (b *BoxWidget) InspectFields() []inspect.Field {
	out := []inspect.Field{{Key: "Box style"}, {Key: "background", Value: inspect.Color(b.fill.shown)}, {Key: "border", Value: inspect.Num(b.borderWidth) + " px " + inspect.Color(b.borderColor.shown)}, {Key: "radius", Value: b.inspectRadius(), Number: true}, {Key: "padding", Value: fmt.Sprintf("%s %s %s %s", inspect.Num(b.padding.Top), inspect.Num(b.padding.Right), inspect.Num(b.padding.Bottom), inspect.Num(b.padding.Left)), Number: true}}
	if b.widthSet {
		out = append(out, inspect.Field{Key: "fixed width", Value: inspect.Num(b.width) + " px", Number: true})
	}
	if b.heightSet {
		out = append(out, inspect.Field{Key: "fixed height", Value: inspect.Num(b.height) + " px", Number: true})
	}
	if ex := b.extra; ex != nil {
		if ex.minW.IsSet() {
			out = append(out, inspect.Field{Key: "min width", Value: inspect.Num(ex.minW.Value()) + " px", Number: true})
		}
		if ex.minH.IsSet() {
			out = append(out, inspect.Field{Key: "min height", Value: inspect.Num(ex.minH.Value()) + " px", Number: true})
		}
		if ex.maxW.IsSet() {
			out = append(out, inspect.Field{Key: "max width", Value: inspect.Num(ex.maxW.Value()) + " px", Number: true})
		}
		if ex.maxH.IsSet() {
			out = append(out, inspect.Field{Key: "max height", Value: inspect.Num(ex.maxH.Value()) + " px", Number: true})
		}
	}
	return out
}

// InspectBox implements inspect.Boxer: the box model as painted at size,
// its padding and border around the child, or around the space left when
// it has none.
func (b *BoxWidget) InspectBox(size ggui.Size) inspect.Box {
	content := b.childRect.Size
	bw := b.borderInset()
	if b.child == nil {
		content = ggui.Sz(max(size.W-b.padding.Horizontal()-2*bw, 0), max(size.H-b.padding.Vertical()-2*bw, 0))
	}
	p := b.padding
	return inspect.Box{Padding: inspect.Insets{Top: p.Top, Right: p.Right, Bottom: p.Bottom, Left: p.Left}, Border: b.borderWidth, Content: content, Valid: true}
}

// Padding surrounds child with empty space, using the CSS shorthand Insets
// accepts: Padding(w, 8), Padding(w, 4, 12) or Padding(w, 1, 2, 3, 4). It is
// a Box with no fill, so the rest of Box's setters stay available.
func Padding(child ggui.Widget, sides ...float64) *BoxWidget {
	mustChild("Padding", child)
	return Box(child).Pad(sides...)
}

func (b *BoxWidget) paintDashedBorder(dst *ggui.Canvas, r ggui.Rect, corners ggui.Corners, bw float64, col color.Color) {
	if dst == nil || col == nil {
		return
	}
	d := b.deco
	if math.IsNaN(bw) || math.IsInf(bw, 0) || !(r.Size.W > 0) || !(r.Size.H > 0) ||
		math.IsNaN(r.Origin.X) || math.IsNaN(r.Origin.Y) || math.IsInf(r.Origin.X, 0) || math.IsInf(r.Origin.Y, 0) ||
		math.IsInf(r.Size.W, 0) || math.IsInf(r.Size.H, 0) {
		return
	}
	if bw >= r.Size.W || bw >= r.Size.H || d.dashGap <= 0 {
		dst.StrokeRounded(r, corners, bw, col)
		return
	}
	half := ggui.Sz(r.Size.W/2, r.Size.H/2)
	k := render.Corners{Radii: [4]float64{corners.TopLeft, corners.TopRight, corners.BottomRight, corners.BottomLeft}, Exponent: render.RoundExponent}
	if !k.Square() {
		k.Exponent = dst.CornerShape().Exponent()
	}
	key := dashKey{size: r.Size, corners: k.Fit(half), width: bw, dash: d.dash, gap: d.dashGap}
	if d.dashes.key != key {
		// The dashes run down the middle of the band the solid border
		// fills, which is the same line whatever shape rounds the corners.
		// Built once in local (0, 0) coordinates so scrolling strokes the
		// cached GPU mask at r.Origin without mutating or rebuilding path.
		d.dashes.line = key.corners.Contour(d.dashes.line[:0], ggui.Pt(half.W, half.H), half, bw/2)
		d.dashes.key, d.dashes.whole = key, !dashAlong(&d.dashes.path, d.dashes.line, d.dash, d.dashGap)
	}
	if d.dashes.whole {
		dst.StrokeRounded(r, corners, bw, col)
		return
	}
	dst.StrokePathAt(&d.dashes.path, r.Origin, bw, col)
}

// inspectRadius is the radius the inspector shows: one when every corner
// shares it, else each from the top left clockwise.
func (b *BoxWidget) inspectRadius() string {
	if r, ok := b.corners.Uniform(); ok {
		return inspect.Num(r) + " px"
	}
	return fmt.Sprintf("%s %s %s %s px", inspect.Num(b.corners.TopLeft), inspect.Num(b.corners.TopRight), inspect.Num(b.corners.BottomRight), inspect.Num(b.corners.BottomLeft))
}

// dashedBorder is the dashes of a border as last painted: the local dash path
// is built again only when size, corners, width, or dash pattern change; moving
// the box translates the cached GPU stroke mask in StrokePathAt.
type dashedBorder struct {
	key   dashKey
	line  []ggui.Point // the middle of the border all the way round, in local coordinates
	path  ggui.Path    // the dashes along line, in local (0, 0) coordinates
	whole bool         // the border is not one to dash and is drawn solid
}

// dashKey is what a border's local dashes are built from: the box's size,
// its corners as they are drawn, the border's width and the dashes asked for.
type dashKey struct {
	size      ggui.Size
	corners   render.Corners
	width     float64
	dash, gap float64
}

// maxDashes is the most dashes a border is cut into; one that would take
// more, whose dashes are too fine to see apart, is drawn solid.
const maxDashes = 4096

// dashAlong writes into dst the local dash subpaths of the closed line through
// pts, from its first point: each rawDash long and rawGap from the next, both
// stretched or squeezed alike so that a whole number goes round. An infinite
// gap leaves the one dash. It reports false, leaving dst empty, for a line
// that is not dashed: one no longer than a dash, or one of more than maxDashes.
func dashAlong(dst *ggui.Path, pts []ggui.Point, rawDash, rawGap float64) bool {
	dst.Reset()
	length := 0.0
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		length += math.Hypot(b.X-a.X, b.Y-a.Y)
	}
	if !(length > rawDash) || math.IsInf(length, 0) {
		return false
	}
	dash, gap := rawDash, length
	if !math.IsInf(rawGap, 1) {
		period := rawDash + rawGap
		if length/period > maxDashes {
			return false
		}
		scale := length / (math.Max(1, math.Round(length/period)) * period)
		dash, gap = rawDash*scale, rawGap*scale
	}

	// left is how much of the dash or gap being walked is still to go.
	drawing, started, left := true, false, dash
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		dx, dy := b.X-a.X, b.Y-a.Y
		run := math.Hypot(dx, dy)
		if run <= 1e-9 {
			continue
		}
		invRun := 1 / run
		for pos := 0.0; pos < run-1e-9; {
			if left <= 1e-9 {
				drawing = !drawing
				left = xutil.Pick(drawing, dash, gap)
				started = false
			}
			step := min(left, run-pos)
			if drawing {
				if !started {
					t := pos * invRun
					dst.MoveTo(a.X+dx*t, a.Y+dy*t)
					started = true
				}
				t := (pos + step) * invRun
				dst.LineTo(a.X+dx*t, a.Y+dy*t)
			}
			pos += step
			left -= step
		}
	}
	return true
}

package widget

import (
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// Widgets that paint a subtree as a whole, through the Canvas's effects:
// blurred, over a blurred backdrop, faded, transformed or cut to a shape.
// None changes layout.

// layerDamageReach matches ggui's LayerOptions.Bounds margin (damageReach = 48):
// a Layer with Bounds: r is strictly clipped to r.Grow(layerDamageReach).
const layerDamageReach = 48

// paintEffectCollector reuses dependency slices and bound method closures across
// general (non-leaf StateValue) readPaintEffectFloat calls so derived/animated
// sources allocate nothing in steady state.
type paintEffectCollector struct {
	deps   [4]reactive.LayoutSource
	n      int
	extra  []reactive.LayoutSource
	src    ggui.Source[float64]
	out    float64
	recFn  func(reactive.LayoutSource, uint64)
	readFn func()
}

func (c *paintEffectCollector) record(dep reactive.LayoutSource, _ uint64) {
	if c.n < len(c.deps) {
		c.deps[c.n] = dep
		c.n++
	} else {
		c.extra = append(c.extra, dep)
	}
}

func (c *paintEffectCollector) read() {
	c.out = reactive.Get(c.src)
}

var paintEffectFloatPool = xutil.Pool[*paintEffectCollector]{
	New: func() *paintEffectCollector {
		c := &paintEffectCollector{}
		c.recFn = c.record
		c.readFn = c.read
		return c
	},
}

func recordPaintDep(dst *ggui.Canvas, bounds ggui.Rect, dep reactive.LayoutSource) {
	if dst != nil {
		dst.RecordPaintRead(bounds, dep)
	} else {
		ggui.RecordPaintRead(bounds, dep)
	}
}

// readPaintEffect evaluates src while collecting its reactive dependencies.
// When pure is true, dependencies are recorded on the Paint channel against
// bounds so changes trigger a zero-layout partial repaint; when pure is false,
// dependencies are left implicit so changes trigger a clean whole repaint.
// Callers pass a non-capturing classify function receiving (value, prev, r) so
// no closure allocates on the hot Paint path.
func readPaintEffect(dst *ggui.Canvas, src ggui.Source[float64], prev float64, r ggui.Rect, classify func(cur, prev float64, r ggui.Rect) (bounds ggui.Rect, pure bool, spill bool)) float64 {
	if sv, ok := src.(*reactive.StateValue[float64]); ok {
		out := reactive.GetIn(nil, sv)
		bounds, pure, spill := classify(out, prev, r)
		if spill && dst != nil {
			dst.InternalSpill(widgetseal.Token{})
		}
		if !pure {
			// Re-read on the active scope so the paint pass's implicit
			// dependency recorder marks sv as requiring a whole paint.
			_ = reactive.Get(sv)
			return out
		}
		recordPaintDep(dst, bounds, sv)
		return out
	}
	c := paintEffectFloatPool.Get()
	c.src = src
	c.n = 0
	c.extra = c.extra[:0]
	defer func() {
		clear(c.deps[:c.n])
		clear(c.extra)
		c.extra = c.extra[:0]
		c.n = 0
		c.src = nil
		c.out = 0
		paintEffectFloatPool.Put(c)
	}()
	reactive.Measure(c.recFn, c.readFn)
	out := c.out
	bounds, pure, spill := classify(out, prev, r)
	if spill && dst != nil {
		dst.InternalSpill(widgetseal.Token{})
	}
	if !pure {
		// Re-read outside custom Measure so the paint pass's implicit
		// dependency recorder marks these sources as requiring a whole paint
		// on their next change.
		_ = reactive.Get(src)
		return out
	}
	for _, dep := range c.deps[:c.n] {
		recordPaintDep(dst, bounds, dep)
	}
	for _, dep := range c.extra {
		recordPaintDep(dst, bounds, dep)
	}
	return out
}

func classifyBlur(cur, prev float64, r ggui.Rect) (ggui.Rect, bool, bool) {
	prevActive := prev > 0 && !math.IsInf(prev, 0)
	curActive := cur > 0 && !math.IsInf(cur, 0)
	if !curActive {
		// Leaving blurred mode (layer -> unclipped child) spills any
		// partial pass; while unblurred, stay impure so 0 -> >0 runs whole.
		return ggui.Rect{}, false, prevActive
	}
	// Turning blur on or widening the halo beyond the previous frame's
	// damage rect must fall back to a whole paint.
	spill := !prevActive || cur > prev
	return r.Grow(blurHalo(cur)), true, spill
}

func classifyBackdropBlur(cur, prev float64, r ggui.Rect) (ggui.Rect, bool, bool) {
	prevActive := prev > 0 && !math.IsInf(prev, 0)
	curActive := cur > 0 && !math.IsInf(cur, 0)
	if !curActive {
		// Turning backdrop blur off needs only r (already inside the
		// previous frame's r.Grow(3*prev) damage), while turning it on
		// from 0 requires a whole frame so backdrop sampling covers 3*sigma.
		return ggui.Rect{}, false, false
	}
	spill := !prevActive || cur > prev
	return r.Grow(blurHalo(cur)), true, spill
}

func classifyOpacity(raw, prev float64, r ggui.Rect) (ggui.Rect, bool, bool) {
	prevLayered := prev > 0 && prev < 1
	cur := xutil.Clamp(raw, 0, 1)
	curLayered := cur > 0 && cur < 1
	if !curLayered {
		// Crossing into 0 (invisible) or 1 (unlayered, where child
		// transforms/shadows may draw outside r.Grow(damageReach))
		// spills a partial pass; at endpoints stay impure so leaving
		// 0 or 1 runs a whole paint.
		return ggui.Rect{}, false, prevLayered
	}
	// Within (0, 1), Canvas.Layer(Bounds: r) clips strictly to
	// r.Grow(layerDamageReach), so partial repaints are exact.
	return r.Grow(layerDamageReach), true, !prevLayered
}

func blurHalo(sigma float64) float64 {
	if !(sigma > 0) || math.IsInf(sigma, 0) {
		return 0
	}
	return math.Ceil(3 * sigma)
}

// BlurWidget paints its child blurred. Build one with Blur.
type BlurWidget struct {
	widgetseal.Impl
	props    property.Owner
	child    ggui.Widget
	sigma    float64
	sigmaSrc ggui.Source[float64]
	shown    float64
}

// Blur paints child blurred by a Gaussian of sigma logical pixels; zero
// paints it sharp.
//
//	widget.Blur(content, 0).BindSigma(blur) // a Tween that eases a blur in
func Blur(child ggui.Widget, sigma float64) *BlurWidget {
	mustChild("Blur", child)
	return &BlurWidget{child: child, sigma: sigma, shown: sigma}
}

// Sigma sets the blur's standard deviation in logical pixels and detaches any
// BindSigma source.
func (b *BlurWidget) Sigma(v float64) *BlurWidget {
	changed := b.sigmaSrc != nil || !property.Equal(b.sigma, v)
	b.sigmaSrc = nil
	b.sigma = v
	if changed {
		b.props.Changed()
	}
	return b
}

// BindSigma follows a non-nil sigma reader on the Paint channel, triggering a
// partial repaint without re-running Layout when it changes.
func (b *BlurWidget) BindSigma(r ggui.Readable[float64]) *BlurWidget {
	property.Require(r, "BindSigma")
	if !property.Same(b.sigmaSrc, r) {
		b.sigmaSrc = r
		b.props.Changed()
	}
	return b
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Blur.
func (b *BlurWidget) ProxyChild() ggui.Widget {
	if b == nil {
		return nil
	}
	return b.child
}

// Baseline implements Baseliner: the child's.
func (b *BlurWidget) Baseline() (float64, bool) { return ggui.BaselineOf(b.child) }

// Layout implements Widget.
func (b *BlurWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer b.props.Layout().EndLayout()
	if b.sigmaSrc == nil {
		b.shown = b.sigma
	}
	return ggui.MeasureWidget(b.child, c, env)
}

// Paint implements Widget.
func (b *BlurWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	sigma := b.sigma
	if b.sigmaSrc != nil {
		sigma = readPaintEffect(dst, b.sigmaSrc, b.shown, r, classifyBlur)
	}
	b.shown = sigma
	dst.Blur(r, sigma, func(dst *ggui.Canvas) { dst.Paint(b.child, r) })
}

// BackdropBlurWidget blurs what lies behind it and paints its child on top:
// a frosted panel. Build one with BackdropBlur.
type BackdropBlurWidget struct {
	widgetseal.Impl
	props    property.Owner
	child    ggui.Widget
	sigma    float64
	sigmaSrc ggui.Source[float64]
	shown    float64
	radius   float64
}

// BackdropBlur blurs what has been painted under child by a Gaussian of
// sigma logical pixels before painting child, as Flutter's BackdropFilter
// does. Give child a translucent fill to tint the glass. A nil child blurs
// all the space it is given.
//
//	widget.BackdropBlur(widget.Box(menu).Fill(glass).Radius(12), 16).Radius(12)
func BackdropBlur(child ggui.Widget, sigma float64) *BackdropBlurWidget {
	return &BackdropBlurWidget{child: child, sigma: sigma, shown: sigma}
}

// Sigma sets the blur's standard deviation in logical pixels and detaches any
// BindSigma source.
func (b *BackdropBlurWidget) Sigma(v float64) *BackdropBlurWidget {
	changed := b.sigmaSrc != nil || !property.Equal(b.sigma, v)
	b.sigmaSrc = nil
	b.sigma = v
	if changed {
		b.props.Changed()
	}
	return b
}

// BindSigma follows a non-nil sigma reader on the Paint channel, triggering a
// partial repaint without re-running Layout when it changes.
func (b *BackdropBlurWidget) BindSigma(r ggui.Readable[float64]) *BackdropBlurWidget {
	property.Require(r, "BindSigma")
	if !property.Same(b.sigmaSrc, r) {
		b.sigmaSrc = r
		b.props.Changed()
	}
	return b
}

// Radius rounds the corners of the blurred area, to match the child's.
func (b *BackdropBlurWidget) Radius(r float64) *BackdropBlurWidget {
	b.radius = r
	return b
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through BackdropBlur.
func (b *BackdropBlurWidget) ProxyChild() ggui.Widget {
	if b == nil {
		return nil
	}
	return b.child
}

// Baseline implements Baseliner: the child's.
func (b *BackdropBlurWidget) Baseline() (float64, bool) {
	if b.child == nil {
		return 0, false
	}
	return ggui.BaselineOf(b.child)
}

// Layout implements Widget.
func (b *BackdropBlurWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer b.props.Layout().EndLayout()
	if b.sigmaSrc == nil {
		b.shown = b.sigma
	}
	if b.child == nil {
		return c.Constrain(ggui.Sz(xutil.Bounded(c.MaxW, 0), xutil.Bounded(c.MaxH, 0)))
	}
	return ggui.MeasureWidget(b.child, c, env)
}

// Paint implements Widget.
func (b *BackdropBlurWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	sigma := b.sigma
	if b.sigmaSrc != nil {
		sigma = readPaintEffect(dst, b.sigmaSrc, b.shown, r, classifyBackdropBlur)
	}
	b.shown = sigma
	dst.BackdropBlur(r, b.radius, sigma)
	if b.child != nil {
		dst.Paint(b.child, r)
	}
}

// MaskWidget shows a fill through the shape of what another widget paints.
// Build one with Mask.
type MaskWidget struct {
	widgetseal.Impl
	shape, fill ggui.Widget
}

// Mask shows fill only where shape paints, and by as much as shape is
// opaque there, whatever its colours: fill takes the alpha of shape. It is
// how text is filled with a gradient, or anything else that can be painted:
//
//	widget.Mask(widget.Text("Thinking").Weight(ggui.WeightSemibold), widget.EmptyBox().Gradient(sheen))
//
// The widget is laid out as shape is, and fill is given the same space.
// What either registers for input or a screen reader is where it painted
// it: text that is the shape is still read as text. Both are painted into
// Layers the size of the widget, so mask what is small, a line of text or
// an icon, not a page.
func Mask(shape, fill ggui.Widget) *MaskWidget {
	mustChild("Mask", shape)
	mustChild("Mask", fill)
	return &MaskWidget{shape: shape, fill: fill}
}

// Baseline implements Baseliner: the shape's.
func (m *MaskWidget) Baseline() (float64, bool) { return ggui.BaselineOf(m.shape) }

// Layout implements Widget.
func (m *MaskWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	size := ggui.MeasureWidget(m.shape, c, env)
	ggui.MeasureWidget(m.fill, ggui.Tight(size), env)
	return size
}

// Paint implements Widget.
func (m *MaskWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Mask(r, func(dst *ggui.Canvas) { dst.Paint(m.shape, r) }, func(dst *ggui.Canvas) { dst.Paint(m.fill, r) })
}

// OpacityWidget paints its child as a whole at an opacity: overlapping parts
// of the child do not show through each other, as they would if each were
// faded on its own. Build one with Opacity.
type OpacityWidget struct {
	widgetseal.Impl
	props      property.Owner
	child      ggui.Widget
	opacity    float64
	opacitySrc ggui.Source[float64]
	shown      float64
}

// Opacity paints child at opacity, from 0, invisible, to 1, as it is. An
// invisible child is still laid out and still takes input, as Flutter's
// Opacity does; wrap it in Inert as well to stop that.
func Opacity(child ggui.Widget, opacity float64) *OpacityWidget {
	mustChild("Opacity", child)
	return &OpacityWidget{child: child, opacity: opacity, shown: xutil.Clamp(opacity, 0, 1)}
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Opacity.
func (o *OpacityWidget) ProxyChild() ggui.Widget {
	if o == nil {
		return nil
	}
	return o.child
}

// Opacity sets the opacity, clamped to [0, 1], and detaches any BindOpacity
// source.
func (o *OpacityWidget) Opacity(v float64) *OpacityWidget {
	changed := o.opacitySrc != nil || !property.Equal(o.opacity, v)
	o.opacitySrc = nil
	o.opacity = v
	if changed {
		o.props.Changed()
	}
	return o
}

// BindOpacity follows a non-nil opacity reader, a Tween say, on the Paint
// channel, triggering a partial repaint without re-running Layout when it
// changes.
func (o *OpacityWidget) BindOpacity(r ggui.Readable[float64]) *OpacityWidget {
	property.Require(r, "BindOpacity")
	if !property.Same(o.opacitySrc, r) {
		o.opacitySrc = r
		o.props.Changed()
	}
	return o
}

// Baseline implements Baseliner: the child's.
func (o *OpacityWidget) Baseline() (float64, bool) { return ggui.BaselineOf(o.child) }

// Layout implements Widget.
func (o *OpacityWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer o.props.Layout().EndLayout()
	if o.opacitySrc == nil {
		o.shown = xutil.Clamp(o.opacity, 0, 1)
	}
	return ggui.MeasureWidget(o.child, c, env)
}

// Paint implements Widget. A fully opaque child paints directly, with no
// layer, and an invisible one with no image, so that it still registers its
// input and semantics.
func (o *OpacityWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	shown := o.opacity
	if o.opacitySrc != nil {
		shown = readPaintEffect(dst, o.opacitySrc, o.shown, r, classifyOpacity)
	}
	shown = xutil.Clamp(shown, 0, 1)
	o.shown = shown
	switch {
	case shown >= 1 || dst == nil:
		dst.Paint(o.child, r)
		return
	case shown <= 0:
		dst.Invisible().Paint(o.child, r)
		return
	}
	dst.Layer(ggui.LayerOptions{Fade: 1 - shown, Bounds: r}, func(layer *ggui.Canvas) { layer.Paint(o.child, r) })
}

// TransformWidget paints its child scaled, turned and moved, about an origin
// within it, and routes input through the same transform. Layout is not
// affected: the child takes the space it would without it, as Flutter's
// Transform does. Build one with Transform.
type TransformWidget struct {
	widgetseal.Impl
	props   property.Owner
	child   ggui.Widget
	rotate  property.Value[float64]
	scale   property.Value[float64]
	offset  property.Value[ggui.Point]
	originX float64
	originY float64
	matrix  ggui.Affine
	shown   ggui.Affine // rotate, scale and offset as of the last layout
}

// Transform wraps child in a transform, the identity until Rotate, Scale,
// Translate or Matrix say otherwise. The child is scaled, then turned, then
// moved, about its center unless Origin says otherwise:
//
//	widget.Transform(card).Rotate(math.Pi / 12).Scale(1.1)
func Transform(child ggui.Widget) *TransformWidget {
	mustChild("Transform", child)
	t := &TransformWidget{child: child, originX: 0.5, originY: 0.5}
	t.scale.Set(1)
	return t
}

// Rotate turns the child by rad radians, clockwise.
func (t *TransformWidget) Rotate(rad float64) *TransformWidget {
	property.Set(&t.props, &t.rotate, rad)
	return t
}

// BindRotate follows a non-nil angle reader, an animation say.
func (t *TransformWidget) BindRotate(r ggui.Readable[float64]) *TransformWidget {
	property.Bind(&t.props, &t.rotate, r, "BindRotate")
	return t
}

// Scale sizes the child by s; 1 leaves it as it is.
func (t *TransformWidget) Scale(s float64) *TransformWidget {
	property.Set(&t.props, &t.scale, s)
	return t
}

// BindScale follows a non-nil scale reader.
func (t *TransformWidget) BindScale(r ggui.Readable[float64]) *TransformWidget {
	property.Bind(&t.props, &t.scale, r, "BindScale")
	return t
}

// Translate moves the child by dx, dy logical pixels. It is Offset(Pt(dx, dy)).
func (t *TransformWidget) Translate(dx, dy float64) *TransformWidget {
	return t.Offset(ggui.Pt(dx, dy))
}

// Offset moves the child by p.
func (t *TransformWidget) Offset(p ggui.Point) *TransformWidget {
	property.Set(&t.props, &t.offset, p)
	return t
}

// BindOffset follows a non-nil offset reader.
func (t *TransformWidget) BindOffset(r ggui.Readable[ggui.Point]) *TransformWidget {
	property.Bind(&t.props, &t.offset, r, "BindOffset")
	return t
}

// Origin sets the point scaling and turning happen about, as fractions of
// the child's size: (0, 0) is its top-left corner, (0.5, 0.5) its center,
// the default.
func (t *TransformWidget) Origin(x, y float64) *TransformWidget {
	defer property.Watch(&t.props, &t.originX)()
	defer property.Watch(&t.props, &t.originY)()
	t.originX, t.originY = x, y
	return t
}

// Matrix applies m after scaling and turning and before the move, about the
// origin: a skew, or a transform built elsewhere.
func (t *TransformWidget) Matrix(m ggui.Affine) *TransformWidget {
	defer property.Watch(&t.props, &t.matrix)()
	t.matrix = m
	return t
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Transform.
func (t *TransformWidget) ProxyChild() ggui.Widget {
	if t == nil {
		return nil
	}
	return t.child
}

// Baseline implements Baseliner: the child's, where layout put it. A
// transform moves what is painted, not where its neighbours align.
func (t *TransformWidget) Baseline() (float64, bool) { return ggui.BaselineOf(t.child) }

// Layout implements Widget.
func (t *TransformWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	s := t.scale.Get()
	off := t.offset.Get()
	t.shown = ggui.Affine{}.Scale(s, s).Rotate(t.rotate.Get()).Then(t.matrix).Translate(off.X, off.Y)
	return ggui.MeasureWidget(t.child, c, env)
}

// Paint implements Widget.
func (t *TransformWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Transform(t.at(r), func(dst *ggui.Canvas) { dst.Paint(t.child, r) })
}

// at returns the transform for the child painted in r.
func (t *TransformWidget) at(r ggui.Rect) ggui.Affine {
	return t.shown.About(ggui.Pt(r.Origin.X+r.Size.W*t.originX, r.Origin.Y+r.Size.H*t.originY))
}

// ClipPathWidget clips its child to a path built for the Rect it paints in,
// input included. Build one with ClipPath, ClipOval or ClipRoundRect.
type ClipPathWidget struct {
	widgetseal.Impl
	child  ggui.Widget
	shape  func(r ggui.Rect) *ggui.Path
	oval   bool
	round  bool
	radius float64
}

// ClipPath clips child to the path shape returns for the Rect the child
// paints in, in the same coordinates:
//
//	widget.ClipPath(photo, func(r ggui.Rect) *ggui.Path { return star(r) })
func ClipPath(child ggui.Widget, shape func(r ggui.Rect) *ggui.Path) *ClipPathWidget {
	mustChild("ClipPath", child)
	return &ClipPathWidget{child: child, shape: shape}
}

// ClipOval clips child to the ellipse inscribed in its Rect, a circle when
// the child is square.
func ClipOval(child ggui.Widget) *ClipPathWidget {
	mustChild("ClipOval", child)
	return &ClipPathWidget{child: child, oval: true}
}

// ClipRoundRect clips child to its Rect with the corners rounded by radius,
// clamped to half the shorter side: content that runs to the edge of a
// rounded surface, a photo or a table, kept inside its corners. Input is
// clipped to the Rect, square corners and all; drawing it costs one mask
// rather than a path's.
func ClipRoundRect(child ggui.Widget, radius float64) *ClipPathWidget {
	mustChild("ClipRoundRect", child)
	return &ClipPathWidget{child: child, round: true, radius: radius}
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through ClipPath/ClipOval/ClipRoundRect.
func (w *ClipPathWidget) ProxyChild() ggui.Widget {
	if w == nil {
		return nil
	}
	return w.child
}

// Baseline implements Baseliner: the child's.
func (w *ClipPathWidget) Baseline() (float64, bool) { return ggui.BaselineOf(w.child) }

// Layout implements Widget.
func (w *ClipPathWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(w.child, c, env)
}

// Paint implements Widget.
func (w *ClipPathWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	paint := func(dst *ggui.Canvas) { dst.Paint(w.child, r) }
	if w.oval {
		dst.ClipOval(r, paint)
		return
	}
	if w.round {
		dst.ClipRoundRect(r, min(w.radius, r.Size.W/2, r.Size.H/2), paint)
		return
	}
	dst.ClipPath(w.shape(r), paint)
}

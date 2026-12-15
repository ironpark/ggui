# Custom widgets and rendering

[Documentation](README.md) · [Project README](../README.md)

Implement custom widgets, draw at the correct display scale, and understand frame and cache behavior.

Examples use `ggui`, `widget` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [HiDPI](#hidpi)
- [Custom widgets](#custom-widgets)
- [GPU textures](#gpu-textures)
- [Frame lifecycle](#frame-lifecycle)
- [Layout caching](#layout-caching)
- [Retained paint state](#retained-paint-state)
- [Layers](#layers)
- [Effects](#effects)
- [Overlays](#overlays)

## HiDPI

Widgets work in logical pixels; the screen is allocated at the monitor's
device scale factor so a Retina display gets a sharp image. `dst.Scale()`
returns the factor, and drawing goes through it: `dst.FillRect`,
`dst.FillRoundRect`, `dst.StrokeRoundRect`, `dst.FillCircle` and
`dst.StrokeLine` and `dst.DrawImage` take logical geometry, `dst.Px(v)`
converts a length, `dst.Geo(at)` is the transform for drawing on `dst.Image`
with ggfx directly, and text rasterizes its face at the scaled size rather
than scaling the pixels. A custom widget that draws with ggfx directly should
do the same. Layout has no Canvas to ask; `ggui.CurrentScale()` is the factor of
the window or probe being laid out, for a widget that sizes what it
rasterizes or decodes before its first paint, as `widget.AsyncImage` does. In a
test, `Probe.SetScale(2)` lays out and paints as a Retina screen would.

`dst.DrawImage(img, r, ggui.ImageOptions{})` draws an image in a logical
Rect. The options place it (`Fit`, contain by default, clipped to the Rect),
round the Rect's corners (`Radius`), fade it, tint it (an icon's colour),
turn it about its centre, or sample it pixelated instead of smoothed. An
avatar is a round photo:

```go
dst.DrawImage(photo, r, ggui.ImageOptions{Fit: ggui.FitCover, Radius: r.Size.W / 2})
```

A rounded image is one shader draw with no intermediate image. A shader gets
no mipmaps, so it filters a shrunk image itself, averaging taps over each
pixel's footprint.

## Custom widgets

Use `ggui.Leaf` for a widget with no children or input handlers.

```go
swatch := ggui.Leaf(
    func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
        return c.Constrain(ggui.Sz(24, 24))
    },
    func(pc *ggui.Paint) {
        pc.Canvas().FillRect(pc.Rect(), theme.Of(pc.Env()).Primary)
    },
)
```

For a stateful node use `ggui.Custom(func(m *ggui.Mount) *MyNode { ... })`.
Implement `Layout(*ggui.Layout, ggui.Constraints) ggui.Size` and
`Paint(*ggui.Paint)` on `*MyNode`. The generic method `m.Keep` accepts
`func() S` and returns `*S` for mount-local state. Register input with
`m.Handle(ggui.Handlers{Activate: func(u ggui.UI) { ... }})`. Use `m.Slot`
for children, `lc.Measure` and `lc.Place` during layout, then `pc.Child`
during paint. Keep these context handles within their callbacks.

### Implementing the Widget interface directly

Implement `Layout` and `Paint`. `Layout` receives constraints and an inherited
`Env`; return a size within those constraints. Store any resolved theme, font,
geometry, or child positions that `Paint` needs, because `Paint` receives only
the canvas and assigned rectangle. Pass the `Env` to children, deriving a new
value only when you intend to override inherited settings.

A widget that shows text, or wraps one that does, may also implement
`Baseliner`: `Baseline()` returns how far below the widget's top its first
text baseline sits, valid after `Layout`. `Row.Align(AlignBaseline)` reads it.
`Text` and `widget.TextInput` report their font's ascent; `Box`, `Column`, `Align`
and the wrappers report their first child's, moved by where the child is
painted. A widget that does not implement it is aligned by its bottom edge.
A container of your own reports its child's with `ggui.BaselineOf(child)`,
which is false for a child that cannot say, plus where it placed the child.

A widget that sometimes shows nothing, as an `If` whose condition is false
does, implements `Vacant`: `Vacant()` reports, after `Layout`, that it shows
nothing now, and a `Row`, `Column` or `Wrap` leaves out the gap it would put
beside it. `ggui.IsVacant(w)` asks any widget, for a container of your own
that spaces its children.

A short label, such as a tick or a value drawn on a custom canvas, does not
need a child `Text`: keep `env.ResolveText(style)` from `Layout`, the style a
`Text` would draw in with the theme's font, size, color and weight and the
user's text scale, and draw it in `Paint` with `dst.DrawTextStyle(s, st,
at)`; `dst.TextStyleWidth` measures it. `dst.DrawText(s, font, size, at,
col)` is the same without a weight. Text that wraps, can be selected
or must be read by a screen reader is a `Text` painted as a child.

Each of these draws and measures one line. A line break in the string is a
space to all of them, so the width measured is the width drawn; text of
several lines is drawn a line to a call, split with `ggui.HardLines(s)`,
which ends a line where a `Text` does.

A widget that draws on `dst.Image` itself, through ggfx or a text engine,
asks `dst.Draws(r, reach)` before each piece it draws, a line of glyphs
say: it notes `r`, and `reach` around it, as where the widget draws, which a
frame painted in part needs, and reports whether any of that lands where
this frame paints, so a long text in a Scroll shapes only the lines that
show. `dst.Shows(r)` asks the second half alone, for work that is not
drawing at all.

Monospaced text on a grid, a terminal's cells or a hex dump's columns, is
drawn with `dst.DrawTextCells(s, st, at, cellW)`: each grapheme starts a cell
of its own, on a whole device pixel, so a cell rounded to whole pixels while
the font's advance is not keeps every column in place along the row. The run
is still shaped and drawn in one call.

Text can also be drawn with no GPU, window or App, for an icon, a
thumbnail, a file or a test: `ggui.RenderText(s, st, maxWidth)` returns an
`*image.RGBA` just large enough for it, wrapped to `maxWidth` as `Text` wraps
when that is positive, in `st`'s font and its fallbacks with emoji in color.
It shapes with go-text and draws with go-text/render, and is safe to call
from any goroutine.

```go
img := ggui.RenderText("Hello, 세계 👋", ggui.TextStyle{Size: 32}, 0)
png.Encode(w, img)
```

A widget with setters of its own writes them with the
[`property`](../property/property.go) package, as `widget` and `ui` write
theirs, so that they behave as the [conventions](api-conventions.md) say:
a setter may be called after the widget is mounted, one that changes
nothing costs nothing, and one that changes the size has the widget laid
out again without an effect to own or dispose. The widget keeps a
`property.Owner`, reads it as its `Layout` begins, and its setters tell it:

```go
type Gauge struct {
	props property.Owner
	width float64                 // a literal alone
	level property.Value[float64] // a literal or a reader
}

func (g *Gauge) Width(w float64) *Gauge {
	defer property.Watch(&g.props, &g.width)()
	g.width = w
	return g
}

func (g *Gauge) Level(v float64) *Gauge { property.Set(&g.props, &g.level, v); return g }

func (g *Gauge) BindLevel(r ggui.Readable[float64]) *Gauge {
	property.Bind(&g.props, &g.level, r, "Gauge.BindLevel")
	return g
}

func (g *Gauge) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer g.props.Layout().EndLayout()
	level := g.level.Get() // read in Layout, so a change measures again
	// ...
}
```

Paint children through `dst.Paint(child, r)` so the inspector can see them.
The [custom example](../examples/custom) builds a dial on `Interactive`, a
disclosure that calls `Invalidate`, and a virtualized list. For small
widgets, `FromFuncs` wraps the two methods as closures:

```go
dot := ggui.FromFuncs(
	func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(8, 8)) },
	func(dst *ggui.Canvas, r ggui.Rect) {
		dst.FillCircle(ggui.Pt(r.Origin.X+4, r.Origin.Y+4), 4, fg)
	},
)
```

## GPU textures

Custom widgets that upload and retain their own `*ggfx.Image` textures can use
ggui's texture helpers so uploads respect atlas sizing and show up in
[`inspect.ReadTextureBytes()`](inspector.md#frames-for-another-viewer):

- `ggui.UploadTexture(img image.Image, format ggfx.PixelFormat) *ggfx.Image`
  uploads `img` to a GPU image in `format`, allocating an unmanaged texture when
  either dimension exceeds ggui's atlas threshold. Pass `ggfx.PixelFormatAlpha`
  to keep only the alpha channel for tinted masks (1 byte per pixel instead of
  4 for `ggfx.PixelFormatRGBA`).
- `ggui.ImageBytes(w, h int, format ggfx.PixelFormat) int64` returns the byte
  footprint attributed to a `w×h` image in `format` (1 byte per pixel for
  `ggfx.PixelFormatAlpha`, 4 for RGBA).
- `ggui.AccountTexture(kind ggui.TextureKind, delta int64)` adds `delta` bytes
  (positive when retained, negative when released) to ggui's texture accounting
  under `ggui.TextureIcons` (rasterized icon masks) or `ggui.TextureImages`
  (decoded images), feeding `inspect.ReadTextureBytes()`. Unknown kinds are
  ignored.

## Frame lifecycle

Every frame the runtime routes input and steps animations, settles internal
bindings and mounts, stabilizes layout, runs user effects, and then paints.
Effect writes trigger another stabilization before paint. Layout runs when
the tree is dirty, the window size changes, state invalidates layout, or
`Invalidate` is called. Hover and press normally affect paint without requiring
layout. Input, animation, and other frame bookkeeping still run. See
[Layout caching](#layout-caching) for how unchanged subtrees skip measurement.

A custom widget that keeps size-affecting state outside signals calls
`Invalidate(env)` when that state changes; `Scroll` does for its offset. A
`Scroll` also tells its subtree the window it shows through the `Env`
(`widget.ScrollViewportOf(env)`), which is how `VirtualList` virtualizes.

Effects are flushed until they are quiet. If writes keep retriggering effects without settling, the frame gives
up, `App.Run` returns `ErrCycle` and `Probe` panics with it. Match it with
`errors.Is(err, ggui.ErrCycle)` and print the error for the detail, which says
how many effects the cycle turns and how many there were in all. Build with
`-tags ggui_debug` and each is named by the line that created it:

```
ggui: effects did not settle after 16 passes; an Effect is writing a StateValue it reads
  2 of 15 effects never settled
    - /src/app/total.go:31 (a derived value)
    - /src/app/cart.go:64
```

Use `Derived` for computed values. If a read should not subscribe, wrap that
read in `Untrack`; also check that writes converge instead of continually
changing another dependency.

## Layout caching

A rebuild boundary is a layout boundary. `Component`, `Reactive`, and `Remount` each cache their subtree's size: they return it unchanged while
the constraints and everything inherited through the `Env` are the same as
last time, layout input versions match, and nothing inside asked for a layout.
Measurement dependencies include untracked reads without adding reactive
subscriptions. A signal write in one panel
therefore measures that panel, not the whole window, even though the runtime
lays out from the root whenever anything was written.

`ggui.Cached(child)` is the same cache without a rebuild boundary, for a static
subtree that sits under something that does rebuild.

`EachKeyed`, `Scroll` and `widget.TextInput` ask for a layout when they change. A custom
widget whose size depends on state outside a signal **must** call
`Invalidate(env)` with the Env it was laid out under; without it the widget
keeps the size it was last measured at, since the cache above it has no
reason to measure again. A size still easing somewhere calls it from its own
`Layout` for the next step, which `Motion.LayoutTo` does for it: the layout
asked for runs in the next frame, not again in this one.

A change `Invalidate` reports is held by the nearest layout boundary around
the widget: a `Scroll` whose viewport keeps its size, a `widget.Contain(child)`, or
a pane of `ui.Resizable`. A boundary clips what is inside it to its own
Rect, so while its size stays as it was nothing outside it moves or draws
differently, and a frame nothing else changed for is painted within it
alone: a disclosure easing open in a fixed panel repaints the panel, not the
window. Wrap a panel whose size its parent decides, a `Box` of fixed `Size`
or an `Expanded` share, in `widget.Contain` to make it one. A boundary checks every
layout it held: one whose size or baseline turned out to follow its content
paints that frame whole and from then on leaves the next change to the
boundary around it. Under a `Transform` or a shape clip a boundary cannot
tell where it is in the window, and holds nothing.

A widget of your own becomes a boundary by keeping a `LayoutBoundary`, as
`widget.Contain` and `Scroll` do. Its `Layout` calls `Begin(env)`, lays its child
out under the `Env` that returns, which carries the boundary to the subtree,
and ends with `End(check, c, size, baseline, based)`, which checks what
`Begin` said to; its `Paint` calls `Paint(dst, r)` and clips the child to
`r`:

```go
func (p *pane) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	inner, check := p.hold.Begin(env)
	size := c.Constrain(p.child.Layout(c, inner))
	p.hold.End(check, c, size, 0, false)
	return size
}

func (p *pane) Paint(dst *ggui.Canvas, r ggui.Rect) {
	p.hold.Paint(dst, r)
	dst.Clip(r).Paint(p.child, r)
}
```

A boundary that changes what it shows of its content with no change of
size, as a `Scroll` moving its window does, makes the change in
`hold.Contained(func() { ... })`: where `Placed` says the last frame could
tell where the boundary is, what it writes and the layouts it asks for show
within the boundary alone, and it reports `false`, having made the change
as any other, where not. Its own layout, which `Invalidate` would ask the
boundary to hold and check by, it asks for with `Relayout(env)`, under the
`Env` of its last `Layout`: that marks the caches above it stale and asks
for a layout no boundary holds, or, made in `Contained`, one held within
this boundary.

A frame that only time asks for, a caret blinking or a spinner turning, is
painted in part: over what the screen kept, within the bounds the widgets
that read the time drew in last frame. A mouse move is painted the same way
over the widgets that read `dst.Pointer()` in their `Paint`, beside
whatever hit regions the move entered or left, so a window with such a
widget in it does not repaint all of itself as the pointer crosses it. A
widget that only asks whether the pointer is over something, a tooltip's
anchor or a scrollbar's track, asks `dst.PointerIn(r)` instead, and a move
paints it again only as it crosses an edge of `r`: one across the rest of
the window paints nothing. Such a widget should draw what follows the
pointer within what it drew before, its own Rect: one that draws past it,
or opens an `Overlay`, has that frame painted whole. One under a
`Transform` or a shape clip is placed where the Transform takes what it
draws, and `PointerIn` reads `r` there too. An `Overlay` that stays open,
a hover card or a menu, is kept by such frames as the last whole one
painted it where what they paint misses the widget that opened it; where
they paint that widget again, as a button under its tooltip easing its
hover, they paint all of the overlay again too, over the region it lay
in. One that opens, closes, or draws past where it lay has the frame
painted whole, as does one painting over an overlay whose widget it
leaves be. A
signal written, a
layout asked for outside a boundary, a key, a click or a resize still paint
the whole window. A pointer or key handler that changes how widgets look
with no signal written, beyond the region its event reached, a click that
clears a selection running through other paragraphs, calls
`ggui.RepaintAll()`, and the frame that follows paints the whole window.
One that claims an event but changes nothing it shows, a canvas claiming
every move over it that hovers what it hovered already, calls
`ggui.NoRepaint()`, and its region is left as it was.

## Retained paint state

State that has no signal and must outlive a rebuild can be kept on the
Canvas under a typed `Slot`: `dst.Retain(anchor, slot, v)` stores a value
for the next frame and `dst.Retained(anchor, slot)` reads what was stored
last frame, where the `Anchor` is the widget's ID or its Rect. `dst.Ease`
is a `Motion` kept that way. `ui.Tooltip` keeps its hover timer and Transition
its start time in slots.

## Layers

An opacity or a transform that applies to a subtree as a whole, rather than to
each thing it draws, needs the subtree painted apart and composited.
`dst.Layer(o, paint)` does that: `paint` gets a Canvas that draws into an
offscreen image the size of the window, and the image is then drawn onto `dst`
faded and scaled as the `LayerOptions` say. The layer Canvas is `dst` in every
other respect, so hit regions, clipping, focus traps and inertness are
unchanged. Transition's fade and scale and a toast's fade use it:

```go
dst.Layer(ggui.LayerOptions{Fade: 1 - opacity}, func(layer *ggui.Canvas) {
	layer.Paint(child, r)
})
```

`dst.ClipRoundRect(r, radius, paint)` is a clip with rounded, antialiased
corners for a whole subtree, built the same way over a layer that covers `r`
alone. For a single image, `ImageOptions.Radius` is cheaper.

### Rounded corners

Every rounded shape is drawn from one signed distance field, so the layers
of a surface keep one silhouette: `FillRoundRect`, `StrokeRoundRect`,
`FillGradientRoundRect`, `Shadow`, `ClipRoundRect`, `BackdropBlur` and
`ImageOptions.Radius` round the same corner the same way, and a border's
outer edge is the outline its fill is filled to. Each takes one radius; its
`...Rounded` twin takes a `ggui.Corners`, a radius for each corner:

```go
bubble := ggui.Corners{TopLeft: 18, TopRight: 18, BottomRight: 4, BottomLeft: 18}
dst.ShadowRounded(r, bubble, shadow)
dst.FillRounded(r, bubble, fill)
dst.StrokeRounded(r, bubble, 1, line)
dst.ClipRoundedInset(r, bubble, 1, paintContent) // inside the border
```

A radius is at most half the rectangle's shorter side, where two corners meet
in a semicircle. That is CSS's rule for a single radius; corners that CSS
would let overlap past it, a leaf drawn as `100% 0`, are drawn at that limit.

The curve a corner follows is the Canvas's `CornerShape`, CSS's
`corner-shape`: `ggui.CornerRound`, a circle's arc, or `ggui.CornerSquircle`,
the superellipse CSS calls `squircle`, with `ggui.Superellipse(k)` for the
ones between and beyond. It comes from the Env, `ggui.CornerShapeKey`, which a
theme sets for everything under it (`Theme.CornerShape`), so a control, its
border, its focus ring, its shadow and its clip change shape together and no
widget asks. `dst.WithCornerShape(s)` returns a Canvas that rounds in `s`
whatever the Env says, for what one widget draws. `FillCircle` is a circle in
any shape, and a `Path` is the path it was built as; `CornerShape.Exponent`
is the superellipse's n, for a path of your own that is to curve as corners
do. A `Box`'s dashed border follows the shape as its solid one does.

A superellipse has no distance in closed form, so a squircle's edge is its
implicit curve over the length of its gradient: exact on the outline and
within a fraction of a pixel across an antialiased edge or a border. All of
it rides on the vertices of four quads, one to a corner, so rounded shapes of
any radius and shape, their borders and their shadows still share one draw
call.

The images belong to the window, not to the widget. Layers painted one after
another reuse one image and nested layers take one each, and a layer for a
rounded clip clears and composites only the part it covers; at the end of a frame
the window frees any it did not need, and closing the app frees the rest. A
widget therefore keeps no texture of its own, and ten rows fading in together
cost one window-sized image rather than ten.

## Effects

Widgets that paint a subtree differently, all built on layers. None changes
layout.

```go
widget.Transform(card).Rotate(math.Pi / 12).Scale(1.1).Translate(0, -4)
widget.Transform(card).BindScale(ggui.Tween(1.0, 150*time.Millisecond)).Origin(0, 0)
widget.Opacity(panel, 0.6).BindOpacity(fade)
widget.ClipOval(avatar)
widget.ClipPath(photo, func(r ggui.Rect) *ggui.Path { return star(r) })
widget.Blur(content, 0).BindSigma(blur)
widget.BackdropBlur(widget.Box(menu).Fill(glass).Radius(12), 16).Radius(12)
```

`Transform` scales, then turns, then moves its child about `Origin`, a
fraction of its size and its centre by default; `Matrix` adds any `Affine`.
Input goes through the same transform: a pointer is matched through the
inverse, a handler gets `PointerEvent.Pos` (and a scroll's delta, turned and
scaled) in the coordinates it painted in, drag-and-drop offsets are measured
the same way, and semantics report the window Rect holding the turned shape.
An `Overlay` scheduled inside paints through the same transform, so a popup
or tooltip opens beside its moved anchor. For custom
painting, `dst.Transform(m, paint)` does the same for an `Affine` m, and
`LayerOptions.Transform` moves a layer's pixels without its hit regions. The
layer is the window's size, so what lies outside the window before the
transform moves it is not drawn.

`Opacity` composites its child as a whole, so overlapping parts do not show
through each other. At zero it paints the child through `dst.Invisible()`, a
Canvas that draws nothing but registers hit regions and semantics as `dst`
does: the other half of `dst.Inert()`, which draws and takes no input. A
widget that hides a subtree without taking it out of input or the semantics
tree paints it the same way. `ClipOval` and `ClipPath`, and `dst.ClipOval(r, paint)`
and `dst.ClipPath(path, paint)`, cut a subtree to a shape with antialiased
edges; input outside the shape does not reach the child. `Path.Contains` and
`Path.Bounds` answer the same questions for a path of your own.
`dst.StrokePath` cuts a line's ends square; `dst.StrokePathStyle(path,
ggui.StrokeStyle{Width: 3, Cap: ggui.CapRound}, col)` rounds them, as the end
of a progress arc is.

`widget.Mask(shape, fill)` and `dst.Mask(r, mask, content)` show one thing
through the shape of another: `fill` appears only where `shape` paints, by
as much as it is opaque there, whatever its colours. That fills what can be
drawn but not described as a path or a rounded rectangle, text above all:

```go
// Text filled with a gradient, still read and selected as text.
widget.Mask(widget.Text("Thinking").Weight(ggui.WeightSemibold),
	widget.Box().Gradient(ggui.LinearGradient(0, ggui.Stops(mint, sky)...)))

// A stroke drawn in a gradient: the ring of a progress dial.
dst.Mask(r, func(m *ggui.Canvas) { m.StrokePathStyle(arc, ring, color.White) },
	func(d *ggui.Canvas) { d.FillGradientRect(r, ggui.SweepGradient(stops...)) })
```

Both are painted into layers the size of the masked area, so mask a line of
text or an icon, not a page; a shape that has a clip of its own is cheaper
clipped by that. Hit regions and semantics are where either part registered
them.

`Blur` and `dst.Blur(r, sigma, paint)` blur a subtree by a Gaussian of sigma
logical pixels. `BackdropBlur` and `dst.BackdropBlur(r, radius, sigma)` blur
what is already painted under r before the child paints, reading the image
the Canvas draws into: inside a layer, only what that layer holds. Both blur
in two separable passes, on a copy made smaller first when sigma is large.

## Overlays

An `Overlay` is drawn over the whole window after the widget tree, and is
offered each frame's input before any widget: a development panel, a frame
counter, a recording banner. `App.SetOverlay(o)` installs one and
`SetOverlay(nil)` removes it; the widget inspector installs itself there
while it is on.

```go
type Overlay interface {
	Paint(dst *Canvas)
	Input(in OverlayInput) bool
	Cursor(p Point) (CursorShape, bool)
}
```

`Paint` draws imperatively with the Canvas shape and path methods, and with
`DrawText` and `TextWidth`, which draw and measure one line in a `Font` at
a logical size; a nil font is `DefaultFont()`. `DrawText` takes the line's
top-left corner, and `TextAscent` says how far under it the baseline is, for
text that is set by its baseline. `Physical` gives a Rect in
image pixels for an overlay that keeps an image of its own. `Input` returns
true to keep the frame's input from the widgets; it is not offered while a
widget holds a press, so a drag that began in the app finishes there.
`Cursor` chooses the mouse cursor over the overlay. An overlay cannot be a
widget: it paints after the frame's trace is complete and read back, so it
must not paint through `Canvas.Paint`.


# Custom widgets and rendering

[Documentation](README.md) · [Project README](../README.md)

Implement custom widgets, draw at the correct display scale, and understand frame and cache behavior.

Examples use `ggui`, `widget` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [HiDPI](#hidpi)
- [Custom widgets](#custom-widgets)
- [GPU textures](#gpu-textures)
- [Pictures from elsewhere](#pictures-from-elsewhere)
- [Views of the OS](#views-of-the-os)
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
rasterizes or decodes before its first paint, as `widget.AsyncImage` does.
`ggui.WindowScale()` is the same factor as a source, for what is derived from
it rather than read in a Layout: the name of an image drawn for the screen is
derived again when the window moves to a screen of another density.

```go
page := ggui.Component(func(b ggui.Build) ggui.Widget {
    // Asked for here, where the widget is built, it follows the window
    // the page is shown in.
    src := ggui.Combine(zoom, ggui.WindowScale(), func(zoom, scale float64) string {
        return fmt.Sprintf("page-%d@%.3f", n, zoom*scale) // device pixels per point
    })
    return widget.AsyncImage("").BindSrc(src).Loader(draw).FullResolution()
})
```

Asked for outside any window or probe, before `ggui.NewApp` runs the
builder or before `NewProbe`, it is a constant 1.

In a test, `Probe.SetScale(2)` lays out and paints as a Retina screen would.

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

`ggui.Widget` is sealed. Use `ggui.Leaf` for a widget with no children or input handlers.

```go
swatch := ggui.Leaf(
    func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
        lc.Present()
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

`PointerEvent.Pos` and `ScrollEvent.Pos` are in the same coordinates as
`pc.Rect()`: window coordinates, unless the node paints under a `Transform`
(a `Scroll`'s `OverscrollStretch` among them). They are not relative to the
node. An enclosing `Scroll` moves the node's rect, not the position, so for
a point in the node keep `pc.Rect().Origin` in `Paint` and subtract it from
`Pos`, with no scroll offset to adjust for. A touch pan and its fling report
where the pan started.

### Layout and painting

Return a size within the supplied constraints. Use `lc.Env()` during layout
and `pc.Env()` during paint for inherited settings. Each placement of a
custom widget gets its own mounted node. Store placement-specific data on
that node.

A node belongs to the `Component`, `If` or `Remount` branch, or `Each` row
around it, and ends with it; a container still laid out also ends the nodes
it stops laying out. A `View` or `Reactive` is no such owner. The nodes of a
widget made outside its build, a hidden tab's page say, last through every
rebuild, but so do those in a container the build makes anew each time:
they stay mounted, their effects running, until the component around the
`View` goes. Return a `Component` from a build that makes stateful nodes, so
that they end with it:

```go
ggui.View(doc, func(d Doc) ggui.Widget {
    return ggui.Component(func(b ggui.Build) ggui.Widget {
        return widget.Row(chart(d), widget.Text(d.Title))
    })
})
```

A widget kept from one build to the next starts afresh in each such
`Component`: leave it outside. A `ggui_debug` build reports a `View` whose
builds have left more than a hundred nodes mounted.

Call `lc.Present()` when the node draws content of its own. Otherwise the
runtime infers presence from the measured children. An absent node takes
no gap in a `Row`, `Column` or `Wrap`. For baseline alignment the runtime
uses the first measured, present child with a baseline and includes its
vertical offset. Call `lc.Baseline(y)` to specify a different baseline.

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

Choose the callback that needs the value. A size read with `lc.Get(width)`
participates in layout. A color read only with `pc.Get(fill)` can change
without measuring again.

```go
func Bar(width ggui.Source[float64], fill ggui.Source[color.Color]) ggui.Widget {
    return ggui.Leaf(
        func(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
            lc.Present()
            return c.Constrain(ggui.Sz(lc.Get(width), 4.0))
        },
        func(pc *ggui.Paint) {
            pc.Canvas().FillRect(pc.Rect(), pc.Get(fill))
        },
    )
}
```

Framework containers call `ggui.MeasureWidget(child, c, env)` and
`dst.Paint(child, rect)` through `Canvas.Paint`. Defining methods named
`Layout` and `Paint` on an external type alone cannot implement the sealed
interface. See [Architecture](design/architecture.md) for placement and
invalidation.

The [custom example](../examples/custom) builds a dial with `m.Handle` and
a spring, a disclosure that calls `Invalidate`, and a virtualized list.
The [gallery](../examples/gallery/parts.go) uses `ggui.Leaf` for color
chips and `ggui.Custom` for a frame around a child.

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

## Pictures from elsewhere

A camera, a video decoder, a map or a game renderer makes pictures on a
goroutine of its own, many a second. `ggui.TextureView` shows them. Each new
picture repaints the view's slot alone, not the window around it.

```go
page := ggui.Component(func(b ggui.Build) ggui.Widget {
    cam := ggui.NewTextureViewController(ggui.TextureViewConfig{
        Alt: "Front door",
        // On the UI goroutine: do not block here.
        OnSlot: func(s ggui.TextureSlot) { camera.Run(s.Visible) },
    })
    b.OnCleanup(cam.Close)
    camera.OnFrame(func(frame *image.RGBA) { cam.ShowPixels(frame) }) // any goroutine
    return widget.Box(ggui.TextureView(cam)).Size(320, 180)
})
```

`ShowPixels` copies the picture and uploads it on the calling goroutine.
`Show(img, done)` takes a `*ggfx.Image` instead, for what is on the GPU
already: a picture drawn with ggfx, or a decoder's surface imported without a
copy by `ggfx.NewExternalIOSurfaceImage`, `NewExternalD3DTextureImage` or
`NewExternalDMABufImage`. The view has `img` until nothing draws it any more,
and then calls `done`, for the image to be used again. With a nil `done` it
deallocates the image, which gives an imported surface back. Pictures may come
faster than frames: the latest is shown and the others are let go of.

| `TextureSlot` | |
| --- | --- |
| `Pixels` | The slot's size in device pixels. A picture of this size is drawn pixel for pixel, at any display scale. |
| `Scale` | Device pixels to a logical one. |
| `Visible` | Whether the view is on the screen: false while it is scrolled or switched out, and while its window is hidden or minimized. |

`OnSlot` is told as these change, first as the view is shown, before it has a
picture. `Slot()` returns the same from any goroutine. `Fit` and `SetFit` place
a picture of another shape: `ggui.FitContain`, the default, leaves what is
behind the view showing beside it. The view draws nothing until its first
picture, so put a poster or a spinner behind it in a `widget.Stack`.

The view takes no input. Mount it in a slot of a `ggui.Custom` and handle the
pointer and scrolling there, as [examples/textureview](../examples/textureview)
does to pan and zoom. For typing, register a key handler over the slot in the
node's `Paint` with `pc.Canvas().HitKey(pc.Rect(), n)`; a `ggui.NewIME` session
updated from its `HandleTick` delivers composed text, Korean and Japanese
included.

Test one with a `ggui.WindowProbe`, whose frames take new pictures up as a
window's do. In a plain `Probe` the view draws the latest picture whenever it
is painted, but a new one asks for no frame.

## Views of the OS

Some things only the OS draws: its video player, its maps. `ggui.NativeView`
puts such a view in a window, behind what ggui paints, and leaves a hole to see
it through. Menus, dialogs and whatever else is painted after it lie over it.
This works on macOS and Windows; elsewhere the slot stays dark. If you have the
pictures yourself, a [`TextureView`](#pictures-from-elsewhere) works everywhere
and is far less work.

A view answers three calls:

| Call | What the view does | Where |
| --- | --- | --- |
| `Attach(at) error` | Puts itself in the window, hidden | UI goroutine |
| `Place(p)` | Takes the place `p.Bounds`, cut to `p.Clip`, and shows or hides itself | main thread, with the frame that shows it there |
| `Detach()` | Learns that no window shows it. It may be attached again | UI goroutine |

```go
type player struct {
    host *ggui.NativeHost
    // ...
}

func newPlayer() *player {
    p := &player{}
    p.host = ggui.NewNativeHost(p) // lives as long as the view
    return p
}

func (p *player) Close() {
    p.host.Close() // the window lets go first
    ggwd.RunOnMainThread(p.destroy)
}

// In a build function:
widget.Expanded(ggui.Native(p.host))
```

- A view that takes a while to have something to show implements
  `Presentable() bool`, and calls `host.Invalidate()` when the answer changes.
- When another window shows the view, `Attach` comes with no `Detach` before it.
  Take the view out of the first window as you show it in the second: two that
  show it at once take it from each other with every frame.
- A view that uses the keyboard implements `SetFocused(bool)` and reports what
  the OS does with `Lease.FocusChanged`. While it has the keyboard ggui hears no
  keys: ask `Lease.TakesKey` before using one, and pass it to `Lease.SendKey` if
  it belongs to a shortcut of the application.
- Rounded corners, opacity and rotation do not apply to the view.

On macOS the view is an `NSView`:

- Add it to `at.ContentView`, right below `at.RenderView`. Call AppKit on the
  main thread, with `ggwd.RunOnMainThread`.
- AppKit measures from the bottom left, ggui from the top left. Put the view in
  a plain `NSView` that has the frame `Clip` and cuts off what is outside it.
- The pointer reaches the view wherever ggui paints nothing over it.

On Windows it is whatever a DirectComposition visual shows, such as a swap
chain. A child window does not do: it would lie behind the hole.

- ggui makes the visual. Give `at.Visual` a content in `Attach`; ggui moves it,
  cuts it, hides it and takes it away.
- In `Place`, give the content the size `p.Pixels.Size()`.
- What you change in the visual at another time shows after a `Commit` of
  `at.Device`.
- A visual is no window, so the pointer stays with ggui. Put a widget that takes
  it around `ggui.Native(host)`.
- Until the content has a new size, what is behind the window shows where the
  slot grew. A swap chain you draw yourself is best resized and drawn in `Place`;
  a video engine may be some frames late.

[examples/nativeview](../examples/nativeview) is all of this for the video
players of both, one file each. In a `ggui.WindowProbe`, call
`SetSupportsUnderlay(true)` to have a view attached and placed without a window.

## Frame lifecycle

Every frame the runtime routes input and steps animations, settles internal
bindings and mounts, stabilizes layout, runs user effects, and then paints.
Writes from watch callbacks trigger another stabilization before paint. Layout runs when
the tree is dirty, the window size changes, state invalidates layout, or
`Invalidate` is called. Hover and press normally affect paint without requiring
layout. Input, animation, and other frame bookkeeping still run. See
[Layout caching](#layout-caching) for how unchanged subtrees skip measurement.

A custom widget that keeps size-affecting state outside signals calls
`Invalidate(env)` when that state changes; `Scroll` does for its offset. A
`Scroll` also tells its subtree the window it shows through the `Env`
(`widget.ScrollViewportOf(env)`), which is how `VirtualList` virtualizes. A
cached subtree that does not read it keeps its measurements as the window
moves, the rows of a `VirtualList` included.

Effects are flushed until they are quiet. If writes keep retriggering effects without settling, the frame gives
up, `App.Run` returns `ErrCycle` and `Probe` panics with it. Match it with
`errors.Is(err, ggui.ErrCycle)` and print the error for the detail, which says
how many effects the cycle turns and how many there were in all. Build with
`-tags ggui_debug` and each is named by the line that created it:

```
ggui: effects did not settle after 16 passes
```

Use `Derived` for computed values. In an action, take a snapshot with
`u.Peek(source)`. Check that writes from `b.Watch` converge.

## Layout caching

A rebuild boundary is a layout boundary. `Component`, `Reactive`, and `Remount` each cache their subtree's size: they return it unchanged while
the constraints and everything inherited through the `Env` are the same as
last time, layout input versions match, and nothing inside asked for a layout.
A write affecting only a paint dependency can skip layout. If a size
changes, unaffected panels can still reuse their measurements.
A snapshot taken while laying out or painting, untracked as it is, counts as
an input all the same: it subscribes nothing, but what was measured or drawn
from it is redone when its source changes.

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

For a custom widget, wrap the child in `widget.Contain` before calling
`m.Slot`. The boundary handles the contained layout and clipping.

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
draws, and `PointerIn` reads `r` there too. A frame an animation steps in, a tween, a
spring or a timeline, is painted as one for any other write to a signal: where
only paints read the value, a bound fill, an opacity or `pc.Get`, in part over
them, and whole where a layout reads it, as a bound width or a `Transform`
does. An `Overlay` that stays open,
a hover card or a menu, is kept by such frames as the last whole one
painted it where what they paint misses both it and the widget that opened it.
Where they reach either, as a menu's row or a button under its tooltip easing
its hover, they paint that widget and all of the overlay again too, over the
region it lay in, and any overlay that shares it. One that opens, closes, draws
past where it lay, or opens another from within has the frame painted whole. So
does a frame that reaches the slot of a mounted web view, or any while a web
view is drawn as a texture, as on Linux. Under or in an overlay that was
presented, a dialog or a toast, a frame is painted in part too, the overlay
again over each region. An overlay of either kind that blurs what is under it
has a frame that reaches it painted whole, and one that reads the clock in its
own function, rather than in the `Paint` of a widget it holds, keeps every frame
whole while it moves. In the window itself, a `Blur` or a `BackdropBlur` shows
a change as far away as it spreads it, three times its sigma: a frame that
reaches what one reads paints all of that, and the whole window where that is
most of it, or where the blur moved or widened past what it read last. A small
motion on or near a large blurred panel therefore costs the panel: keep the two
apart by more than the blur's reach. A
layout asked for outside a boundary, a key, a click or a resize still paint
the whole window. A pointer or key handler that changes how widgets look
with no signal written, beyond the region its event reached, a click that
clears a selection running through other paragraphs, calls
`ggui.RepaintAll()`, and the frame that follows paints the whole window.
One that claims an event but changes nothing it shows, a canvas claiming
every move over it that hovers what it hovered already, calls
`ggui.NoRepaint()`, and its region is left as it was.

Only a frame that paints the whole tree describes it to accessibility. While
something reads that, a screen reader or a caller of `Window.Semantics`, one
whole frame follows those painted in part, once what moves has come to rest or
after a second of it. A caret's blink asks for none.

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

Present dialogs and notices with `b.Present` or `u.Present`. These
`ggui.Overlay` values are described in [Feedback](feedback-and-composition.md).

A `ggui.CanvasOverlay` draws over the finished window and receives input
first. The inspector uses this interface. Install one with
`app.MainWindow().SetOverlay(o)` and remove it with `SetOverlay(nil)`.

```go
type CanvasOverlay interface {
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
`Cursor` chooses the mouse cursor over the overlay. A CanvasOverlay paints after the frame's trace is complete and read back, so it
must not paint through `Canvas.Paint`.


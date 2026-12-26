# Animation

[Documentation](README.md) · [Project README](../README.md)

Animate values and transitions while keeping motion tied to component lifetimes.

Examples use `ggui`, `widget` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [Sizes that move](#sizes-that-move)
- [Colors, points and other values](#colors-points-and-other-values)
- [Curves](#curves)
- [Timelines and stagger](#timelines-and-stagger)
- [Enter and leave transitions](#enter-and-leave-transitions)
- [Implicit animations](#implicit-animations)

`Tween(v, d)` and `Spring(v)` move a value toward a target over time. Both
implement `Binding`, so controls can read and set them. Bind a property to animate it without rebuilding the widget:

```go
width := ggui.Tween(0.0, 200*time.Millisecond).Easing(ggui.EaseOut)
bar := widget.Box().BindWidth(width).Height(4).Fill(accent)
u.Set(width, 120.0) // slides there over 200ms; Jump(v) skips the motion
```

`TweenOf(source, d)` and `SpringOf(source)` follow a `Readable` instead of
being set by hand: a progress bar bound to `TweenOf(fraction, d)` eases to
each new fraction. They watch the source, so like `b.Watch` they need an owner.

Animations created inside an owner stop when it is disposed and keep their
last value; `Set` and `Jump` on those disposed values do nothing. Create them
in component setup or `App.Setup` to keep them across builder reruns. An
animation created without an owner runs until it settles or `Jump` stops it.

A tween restarts from wherever it is when retargeted; a spring keeps its
momentum, overshoots a little and settles (`.Stiffness`, `.Damping`). Easings:
`EaseLinear`, `EaseIn`, `EaseOut`, `EaseInOut`. The runtime steps running
animations once per frame, before effects are flushed; the frame repaints what
reads the value, so a field changed beside it with no signal needs
`Window.Repaint`. For a look that moves
inside one widget, `Motion` is the same tween driven from `Paint` with the
current time and no signal; `ui.Switch` slides its knob with one.
`Target()` is where a `Motion` is heading, and `At(now)` its position and
whether it is still moving, without asking for a frame as `Value` does: for
a widget that eases several things along one `Motion` and asks for its
frames itself. `Shift(d)` moves a motion under way by `d`, where it started
and where it is heading, keeping its timing: a scroll easing to an offset
shifts it by as much as the content above the window grew. A widget that moves with time by its own reckoning keeps the
frames coming by reading `Now()`, which marks the frame as one time drives;
`FrameTime()` reads the same instant without that.

## Sizes that move

A `Motion` moved in `Paint` asks for the next frame, and that frame only
paints: right for a knob or a chevron, wrong for a size, which needs the
widget laid out again. A custom widget whose size eases moves its `Motion`
in `Layout` with `LayoutTo(env, target, d)`, or `LayoutToggle(env, on, d)`
for a progress from zero to one. Each returns the value at the frame's
instant and, while it is still moving, asks for the next layout under `env`
as `Invalidate(env)` does, so the widget keeps no `Env` and checks nothing
in `Paint`. Inside a `Scroll` whose viewport keeps its size, a `widget.Contain` or
another layout boundary, those frames are painted within it alone; see
[Layout caching](rendering.md#layout-caching). Under reduced motion it lands
at once.

```go
func (p *panel) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	size := lc.Measure(p.body, c)
	lc.Place(p.body, ggui.Point{})
	size.H *= p.open.LayoutToggle(lc.Env(), p.shown, 200*time.Millisecond)
	return c.Constrain(size)
}
```

`widget.Reveal(open, child)` is that panel ready made: it eases its height between
nothing and the child's while `open` changes (`.Horizontal()` eases the
width), over `.Duration(d)` with `.Easing(e)`. It clips the child, keeps it
inert while it folds away, and once closed neither lays it out nor paints it,
so it registers no regions, focus or semantics. `Progress()` is how far open
it is, for a chevron that turns with it; `ui.Collapsible` and `ui.Accordion`
fold their sections the same way.

```go
widget.Column(widget.Tap(widget.Text("Details"), ggui.ToggleOn(more)), widget.Reveal(more, details))
```

## Colors, points and other values

`TweenWith(v, d, lerp)` tweens any type with a lerp that returns `a` at zero
and `b` at one. `LerpColor` blends in premultiplied sRGB, as CSS does, so a fade
to transparent has no gray fringe; `LerpFloat`, `LerpPoint`, `LerpSize`,
`LerpRect` and `LerpInsets` cover geometry. `TweenColor(c, d)` is the common
case. A spring needs numbers it can move one by one, so `SpringWith(v, vec)`
takes a `Vector` that splits the value into at most four: `ColorVector`,
`PointVector`, `SizeVector`, `RectVector`, `InsetsVector` or your own.
`TweenOfWith` and `SpringOfWith` follow a source. Every tween lands on its
target value itself, so a theme token tweened to stays a token.

```go
fill := ggui.TweenColor(idle, 150*time.Millisecond)
at := ggui.SpringWith(ggui.Pt(0, 0), ggui.PointVector).Stiffness(260)
u.Set(fill, hover)
u.Set(at, ggui.Pt(120, 40))
```

`TweenValue.Delay(d)` holds each move at its start for `d`, the simplest way to
stagger a few independent values.

## Curves

Beside the cubic easings: `EaseInOutCubic`, `EaseInBack`, `EaseOutBack`,
`EaseInOutBack`, `EaseInElastic`, `EaseOutElastic`, `EaseInBounce`,
`EaseOutBounce`, and the Material 3 curves `EaseStandard`, `EaseEmphasized`
and their `Accelerate` (exit) and `Decelerate` (entrance) variants.
`CubicBezier(x1, y1, x2, y2)` is CSS's `cubic-bezier`. `Interval(begin, end, e)`
runs `e` within a stretch of `[0, 1]`, zero before and one after, and
`Reverse(e)` mirrors a curve end for end, turning an ease-in into an ease-out.

## Timelines and stagger

`Timeline(d)` is one progress from zero to one that several values move by:
`Play`, `Reverse`, `Stop` and `Seek`, with `.Repeat(n)` (negative repeats until
`Stop`), `.Alternate()` to ping-pong and `.OnDone(fn)`; the frame `fn` ran in
is painted whole, so what it changes shows. It is a `Readable`, and
so are the values derived from it: `tl.Interval(begin, end, e)`,
`tl.Stagger(i, n, span, e)` for item `i` of `n` each playing for `span` of the
timeline, and `Interpolate(p, from, to, lerp)` to turn a progress into a value
to bind:

```go
tl := ggui.Timeline(500 * time.Millisecond) // in setup
for i, row := range rows {
	p := tl.Stagger(i, len(rows), 0.4, ggui.EaseOutBack)
	widget.Box(row).BindWidth(ggui.Interpolate(p, 0.0, 240.0, ggui.LerpFloat))
}
tl.Play()
```

Like a tween, a timeline made under an owner stops with it. When the
application's environment asks for reduced motion through
`ReducedMotionKey`, `Play` and `Reverse` land on their end at once.

## Enter and leave transitions

`widget.Transition(child).Fade().Slide(dx, dy).Scale(from)` plays
an enter animation when the child first appears, over `.Duration(d)` with
`.Easing(e)`. Whether it is new is judged against the previous frame by the
identity a keyed component gives it, else by Rect, so rebuilding a subtree
with the same identity does not restart it.
`widget.Presence(show, child)` keeps the child on screen when `show` turns false,
inert to input, and runs the same animation backwards before removing it:

```go
widget.Presence(open, widget.Transition(panel).Slide(0, -8).Fade())
```

## Implicit animations

`widget.Switcher(key, build)` is `Remount` that cross-fades: when the key changes the new
subtree enters while the old one plays the same animation backwards, inert,
and is disposed once gone. The first subtree appears at once. Configure it with
`.Fade()`, `.Slide(dx, dy)`, `.Scale(from)`, `.Duration(d)` and `.Easing(e)`;
a change after mount applies from the next switch. Subtrees are stacked at the
top-left corner.

```go
widget.Switcher(tab, page).Slide(0, 8).Duration(180 * time.Millisecond)
```

`widget.AnimatedBox(child)` is a Box whose `Fill`, `Border`, `Radius`, `Width`,
`Height` and `Padding` ease to each new value, set or bound (`BindFill`,
`BindBorderColor`, `BindRadius`, `BindWidth`, `BindHeight`, `BindPadding`),
over `.Duration(d)` with `.Easing(e)`. A zero width or height sizes to the
child, as in Box: a change to zero lands at once, and one from zero eases from
the size the child gave. Theme colors resolve before they blend,
so a theme switch fades too. Keep one box and change its values: a box built
anew starts where it is told.

```go
card := widget.AnimatedBox(content).BindFill(tint).BindPadding(inset).Radius(8)
```

`Switcher`, `AnimatedBox`, `widget.Reveal`, `Transition` and `Each` rows land at once
under `ReducedMotionKey`.

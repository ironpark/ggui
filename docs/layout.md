# Widgets and layout

[Documentation](README.md) · [Project README](../README.md)

Choose a layout, size its children, and display text, images, and overlays. Dimensions are logical pixels unless stated otherwise.

For use in another toolkit without ggui widgets or rendering, see the public
[`layout` package](../layout/README.md).

Examples use `ggui`, `widget` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

A `Widget` is asked for a size under `Constraints` and an `Env`
of inherited values, then asked to paint into the `Rect` its parent assigned
on a `Canvas`. Constraints flow down, sizes flow up.
Every built-in follows one shape: a constructor takes what the widget cannot
do without, chainable setters take the rest, so the code reads as the tree it
builds:

```go
widget.Center(
	widget.Box(
		widget.Column(
			widget.Text(title).Color(fg),
			widget.Text(body).Color(dim),
		).Gap(8),
	).Pad(24).Fill(panel),
)
```

## On this page

- [Configuration and runtime updates](#configuration-and-runtime-updates)
- [Choosing a layout](#choosing-a-layout)
- [Rows, columns, and flex](#rows-columns-and-flex)
- [Wrap and grid](#wrap-and-grid)
- [Popups](#popups)
- [Images](#images)
- [Text](#text)

## Configuration and runtime updates

Value setters such as `Box.Width`, `Row.Gap`, `Text.Size`, `Text.LineHeight`,
`Color` and `Placeholder` work after mount. Measurement-affecting changes refresh
ancestor caches; paint-only values are used by the next paint. Repeating the
same value does not schedule another layout.

Use `X(value)` for a fixed value and `BindX(reader)` to follow a source. A literal
setter removes the corresponding reader, even when its current value is equal.
For example, `box.BindWidth(width).Size(100, 40)` detaches both dimensions;
`box.Size(100, 40).BindWidth(width)` retains a height of 40. `Pad` and `Padding`
write the same property; `Style` merges only its nonzero/non-nil fields.

Tree structure, identity, orientation, input construction modes and formatter,
renderer or event callback installation are configured before mount. Rebuild
those with `View` or `Reactive`. `Text.Content`/`BindContent` replace a text
source, while `Scroll.Offset(value)`/`BindOffset(binding)` select local or
externally bound scroll position. Bind methods require non-nil readers.

Custom parents may set child literals before measuring them. Install bindings
in setup or UI handlers, not Layout or Paint. Built-in property revisions are
tracked by layout caches without subscriptions. For custom non-reactive data,
retain the layout `Env` and call `Invalidate(env)` when measurement changes;
a widget that is itself a layout boundary, as a `Scroll` is, asks for its own
layout with `Relayout(env)` instead (see
[Layout caching](rendering.md#layout-caching)).
Widget mutation belongs on the UI goroutine; workers use `App.Post`.

## Choosing a layout

| Need | Widgets |
| --- | --- |
| A line of children | `Row`, `Column` |
| Share remaining space | `Flex`, `Expanded`, `Flexible`, `Spacer` |
| Hug content, or fill under a hugging parent | `Hug`, `HugX`, `HugY`; `Fill`, `FillX`, `FillY` |
| Give way when space runs out | `Shrinkable` |
| Flow onto multiple lines | `Wrap` |
| Equal-width columns | `Grid` |
| Overlap children | `Stack`, `Over`, `Under` |
| Position one child | `Align`, `Center` |
| Keep a fixed width-to-height ratio | `AspectRatio` |
| Decorate, inset, cap or fade content | `Box`, `Padding`, `Box.MaxWidth`, `FadeEdges` |
| Show overflowing content | `Scroll`, `Sticky` section headers |

Build children from a plain slice with `List` or `Children`:

```go
widget.List(rows, func(r Row) ggui.Widget {
	return widget.Text(r.Title)
}).Gap(4)

widget.Row(ggui.Children(rows, func(r Row) ggui.Widget {
	return widget.Text(r.Title)
})...)
```

Padding uses CSS order: `Padding(w, 8)` sets every side, `Padding(w, 4, 12)`
sets vertical/horizontal padding, and `Box(w).Pad(1, 2, 3, 4)` sets
top/right/bottom/left.

`Box(w).MaxWidth(640)` stops a form or a paragraph from growing past 640
pixels, padding included, in a wide window; `MaxHeight` caps the height. A
parent that stretches its children still wins, so center the box to keep it
narrow there: `widget.Center(widget.Box(form).MaxWidth(640))`.

`Stack` layers base children at the top-left and takes the largest base
child's size unless `.Expand()` is set. Attach a badge with
`widget.Stack(page).Over(badge)` or a background with `.Under(background)`.
These layers take the resolved stack size without inflating it. `Over` takes
optional `ggui.EdgeInsets`; a negative inset lets the layer reach past that
edge, as a status dot does on the corner of an avatar:
`Over(widget.Align(dot).Right().Bottom(), ggui.EdgeInsets{Right: -3, Bottom: -3})`.
`Align` fills available space and positions its child by fraction
(`.At(0.25, 1)`) or edge (`.Bottom().Right()`); wrapped in `widget.Hug`,
`widget.HugX` or `widget.HugY` it hugs the child on both axes or one instead
of expanding (see [Hugging and filling](#hugging-and-filling)).
`Center` places it at `(0.5, 0.5)`. `Box(w).Border(w, c).Dashed(dash, gap)`
strokes a dashed rounded border, and `widget.FadeEdges(w, sides...)` fades
content edges to transparency using CSS inset shorthand without changing layout.

`widget.Measured(child, size)` lays `child` out unchanged and writes the size
it takes to the `size` binding, for state only a layout knows: how many rows
fit a list's window, whether a toolbar has room for its labels. The size is
written once the layout ends, so what reads it is current in the same frame,
and a container measuring the child twice, a `Row` shrinking it to fit,
reports the size it gives it. What reads the size must not decide the
child's size in turn.

```go
room := ggui.State(ggui.Size{})
list := widget.Measured(widget.Scroll(rows), room)
fits := ggui.Map(room, func(s ggui.Size) int { return int(s.H / rowHeight) })
```

`ggui.Sz(w, h)` and `ggui.Pt(x, y)` accept ints or floats without casts.

## Rows, columns, and flex

`Row` and `Column` hug their children by default. `Expanded(child)` and
`Flex(child, weight)` share whatever main-axis space the rigid children leave,
`Spacer()` is an empty `Expanded`, and `.Justify(...)` distributes slack
(`JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround`, `SpaceEvenly`).
Any of those makes the widget fill its main axis, unless its parent asks it
to hug that axis (see [Hugging and filling](#hugging-and-filling)).
`Flexible(child)` is an `Expanded` that takes no more of its
share than its child needs.
`Shrinkable(child)` is the other way round, CSS's `flex: 0 1 auto`: the
child has the size it asks for, the rigid children on either side keep
theirs, and it is the one made smaller when the row runs out, several of
them in proportion to what each asked for. A header whose title is cut
short before its buttons are, with a badge right after the title:

```go
widget.Row(
    widget.Shrinkable(widget.Text(title).NoWrap().Ellipsis()),
    badge,
    widget.Spacer(),
    remove,
)
```
`.Align(...)` places
children across the axis (`AlignStart`, `AlignCenter`, `AlignEnd`,
`AlignStretch`, `AlignBaseline`); a Row centers by default, a Column starts
at the left. `.Stretch()` is short for `.Align(widget.AlignStretch)`, the usual
arrangement of a form or a page. `AlignBaseline` lines a Row's children up on their first text
baseline, so a caption beside a title shares its baseline rather than its
centre; a child with no text rests on that baseline by its bottom edge. A
Column, `Wrap` or `Each` treats it as `AlignStart`.

```go
widget.Row(ui.Title("Inbox"), ui.Caption("12 unread")).Gap(8).Align(widget.AlignBaseline)
```

A child with no size of its own across the flow, such as
`ui.Divider().Vertical()` in a Row, is stretched whatever the alignment: it is
as tall as the other children make the row, and does not make the row any
taller. `widget.Padding` and `widget.Box` pass that on from their child, unless
they set their own size or a minimum on that axis, so a padded divider
stretches as a bare one does. A toolbar's separator needs no fixed height:

```go
widget.Column(
    widget.Row(open, ui.Divider().Vertical(), save, widget.Spacer(), help),
    ui.Divider(),
    widget.Expanded(widget.Scroll(content)),
).Stretch()
```

The same holds for a horizontal `ui.Divider()` in a Column: a Column aligned
`Start`, `Center` or `End` is as wide as its widest child that does not fill
its width, and the divider takes that width, so
`widget.Center(ui.Card(widget.Column(title, ui.Divider(), body)))` is as wide
as the title or the body rather than the whole window. Give such a Column
`.Stretch()`, or a width, to make it fill what it is offered. A list built with
`widget.Each` does the same; a `widget.VirtualList` with an `ItemExtent` or an
`EstimatedExtent`, which measures each row on its own against what the list is
offered, does not.

A flow whose children all fill across has nothing to size it but its
constraints: a Row of nothing but vertical dividers is as short as it may be.
And a stretched child keeps the length along the flow it first came out at, so
stretching suits a child whose length does not depend on how big it is across.

A horizontal divider directly in a Row takes the width it is offered; give it
its share with `widget.Expanded(ui.Divider())`.

```go
widget.Row(widget.Text("Title"), widget.Spacer(), widget.Text("3 items")) // centered on its height
widget.Column(widget.Text("a"), widget.Text("b")).Stretch() // Align(widget.AlignStretch)
```

### Hugging and filling

A parent can ask a child to hug an axis, to be as small as its content there,
as CSS's `fit-content` is. A Row or Column asked to hug its main axis measures
`Expanded`, `Flex` and `Spacer` children at their own size and ignores
`.Justify(...)`: it fills nothing. These parents ask for hugging:

- `Flexible`, along the flow's main axis;
- `Row` and `Column`, along their axis, for every child not in `Expanded`,
  `Flex` or `Flexible`: a Row placed directly in another Row hugs its width;
- `Hug` (both axes), `HugX` and `HugY`;
- `Popup` on both axes, and `ui.Popover`, `ui.Menu` and the rest built on it.

So a row that ends in a button closes up around its text inside a `Flexible`
cell, and the button sits right after the text, not at the cell's end:

```go
value := widget.Row(widget.Expanded(text), copyButton)
widget.Row(name, widget.Flexible(value))               // button right after the text
widget.Row(name, widget.Expanded(value))               // button at the end of the row
widget.Row(name, widget.Flexible(widget.FillX(value))) // the same, as a Flexible
```

Where the outer Row or Column is your own, use `Expanded` rather than
`Flexible` to make the cell fill. Where the hugging parent is not yours, as a
popup's is, or the cell must stay `Flexible`, wrap the child in `widget.Fill`,
`FillX` or `FillY`: it clears hugging on both axes, or on one, for its child,
which then takes the room it is offered there. `Fill` and `Hug` pass a child's
flex role through, so `FillX(widget.Flexible(value))` works as well.

### Changing arrangement by width

`Responsive(breakpoint, wide, narrow)` lays out `wide` while it has at least
`breakpoint` of width and `narrow` below it. Both may hold the same widgets,
so a field keeps its text and focus as the window crosses the breakpoint:

```go
search, filters := ui.TextField(query), ui.ToggleGroup(filter).Options(kinds)
widget.Responsive(760,
    widget.Row(widget.Expanded(search), filters).Gap(16),
    widget.Column(search, filters).Gap(12).Stretch(),
)
```

## Wrap and grid

`Wrap` and `Grid` cover the two other common arrangements. `Wrap` flows
children left to right and starts a new line where the next one would not
fit, for tags and toolbars; `.Gap(v)` spaces both axes, `.RunGap(v)` the
lines alone, `.Align(...)` places children within their line. `Grid(cols,
...)` deals children into equal-width columns, each given its cell width
tight so columns line up, with rows as tall as their tallest cell.
`GridFill(minWidth, ...)`, or `.MinColumnWidth(w)` on a grid, takes as many
columns as fit with none narrower than that, as CSS's
`repeat(auto-fill, minmax(w, 1fr))` does: a gallery of cards gains columns
as the window widens, and the cards stretch to fill each row.

## Popups

`Popup(anchor, content)` floats content below its anchor (above it when
there is no room), painted through `Canvas.Overlay` over a scrim: a press
anywhere outside closes it and reaches nothing underneath. `Show`, `Hide`,
`Toggle` and `IsOpen` drive it, or `.BindOpen(sig)` keeps the state in a
`ggui.Binding[bool]`; `.Keys(h)` keeps keyboard focus on the widget that opened it
while the pointer is in the content, and a widget inside can find its popup
with `PopupOf(env)` to close it after acting. `.Side(...)` among the
`PopupSide` values (`PopupBottom` by default, `PopupTop`, `PopupLeft`,
`PopupRight`, `PopupInlineStart`, `PopupInlineEnd`), `.Align(...)` and
`.AlignOffset(px)` place it, and it flips to the opposite side when only that
one has room; `PlacedSide()` reports where it went. It keeps 5 pixels from the
window's edges (`PopupCollisionPadding`, a Base UI positioner's default
`collisionPadding`): the room on each side ends there, and it is moved along the
anchor's side to stay inside. `.CollisionPadding(px)` changes that, and zero
lets it sit flush. Content below or above the
anchor is at least as wide as the anchor until `.MatchAnchorWidth(false)`, as a
date picker's calendar under a wide field keeps its own width. A nonmodal popup
moves focus into its content as it opens; `.FocusOnOpen(false)` leaves it in
the editor that opened it, as a combobox's list does. `ui.Select` and `ui.Menu`
are built on it. The popup hugs its content on both axes, so a `Spacer` or an
`Expanded` in it fills nothing until the content is wrapped in `widget.FillX`
or `Fill` (see [Hugging and filling](#hugging-and-filling)), best inside a
width cap such as `widget.Box(widget.FillX(row)).MaxWidth(320)`, since the
room it is offered is the window's. `ui.Tooltip` and `ui.HoverCard` paint
through the same `Canvas.Overlay` without a scrim, so their anchors keep every
event.

## Images

`widget.Image(img)` draws a `*ggfx.Image` at its natural size, shrinking to
the room it gets with its aspect ratio kept; `.Size`, `.Width` or `.Height`
fix it, and `.Fit(FitContain | FitCover | FitFill | FitNone)` says how it
sits in a box of another shape. `widget.DecodeImage(bytes)` and
`widget.LoadImageFile(path)` read PNG, JPEG and GIF, an animated GIF as its
first frame. A widget of your own draws one with `Canvas.DrawImage` and the
same `ImageFit`.

Those decode on the calling goroutine, which for a large photo or a list of
thumbnails is a visible stall. `widget.AsyncImage(src)` reads and decodes `src` on a
goroutine instead, shows `.Placeholder(widget)` until it is ready (and
`.Fallback(widget)` if it fails), then lays out and paints as `widget.Image` does,
with the same `.Fit`, `.Size`, `.Width`, `.Height`, `.Pixelated` and `.Alt`.
`.BindSrc(r)` follows a signal; a new src cancels the old load through its
`context`, and with `.KeepPrevious()` the image it replaces stays on screen
until the new one is ready. `.Loader(fn)` replaces the file read, `.MaxSize(px)`
downscales before upload, and `.Status()` / `.Err()` report the state.

```go
widget.AsyncImage(photo.Path).MaxSize(256).Size(96, 96).Fit(ggui.FitCover).
	Placeholder(ui.Skeleton(96, 96))
```

An animated GIF, PNG (APNG) or WebP plays in an `AsyncImage` (or `AnimatedImage` for an already-decoded `*widget.Animation`): each frame for the time the file
gives it, as many times through as the file says. It asks for a frame only
when the picture changes, and that frame paints the image's box alone; out
of view it asks for none. Each frame is decoded on a goroutine while the one
before it shows, so one of any length costs its file, one picture of its
own size and one texture of less than twice the size it is shown at, and
its first frame shows as soon as that is decoded. Under reduced motion, or with
`.Animated(false)`, it stays on its first frame. Out of view it holds the
frame it is at, and one that plays for ever rests under `Config.IdleMotion`. A `.Loader(fn)` that gets
its bytes elsewhere than a file returns `widget.DecodeFrames(bytes)` to have
one played.

Decoded images live in one process-wide cache keyed by src and max size, so
the same src shown twice decodes once. Images no widget shows are kept in
least-recently-used order within a byte budget, `widget.SetImageCacheLimit(bytes)`
(256 MiB by default), and deallocated when evicted; an image on screen is
never evicted.

## Text

`Text` wraps to the width it is given where the Unicode line-breaking rules
(UAX #14) allow: after spaces, hyphens and slashes, and between Chinese and
Japanese characters, never before closing punctuation such as `。`. Korean
breaks at spaces only, as CSS's `word-break: keep-all` does. A word wider than
the line breaks between grapheme clusters. Spaces are kept as written. A line
always ends at a line break: `\n`, and the others Unicode has (`\r`, U+2028 and
the like), a `\r\n` counting as one. `.Size(px)`,
`.Color(c)`, `.Font(f)`, `.LineHeight(mult)`, `.Tracking(em)`, `.Style(ts)`, `.Align(0.5)` and
`.NoWrap()` adjust it; what is not set is inherited (see [Styling and themes](styling.md)). The
default font is the platform's (see [Fonts](fonts.md#choose-text-fonts));
`LoadFont(ttf)` or `LoadFontFile(path)` load your own; `SetDefaultFont` and
`SetDefaultMonoFont` make them the defaults for body and monospaced text.

### Rich text

`RichText` lays out spans as one paragraph: they wrap together across span
boundaries and share each line's baseline. A `Span` inherits the paragraph's
style, and its setters (`Color`, `Weight`, `Size`, `Font`, `Style`,
`Underline`) override it. `OnTap` makes a span a link: it takes clicks and
Enter once Tab reaches it, shows the pointer cursor, and a screen reader reads
it as a link under the paragraph. `MaxLines`, `Ellipsis`, `NoWrap` and `Align`
work as on `Text`; `Spans` and `BindSpans` replace the spans after mount.

```go
widget.RichText(
	widget.Span("Read the "),
	widget.Span("guide").Color(accent).Underline().OnTap(openGuide),
	widget.Span(" before you start.").Weight(ggui.WeightBold),
).MaxLines(2)
```

A span has a box, as an inline element has in CSS. `Background` fills it,
`Border(w, c)` draws a line just inside its edge, `Radius` rounds it, and
`Pad(x, y)` puts space around the text inside it: `x` before and after the
span, which the line makes room for and breaks around, and `y` above and
below, which leaves the line's height alone. A bare `Background` reaches a
little past its text and is rounded a little, which suits a highlight; with
`Pad` and `Radius` it is a chip:

```go
widget.Span("go test ./...").Font(mono).Pad(6, 1).Radius(5).Background(theme.Muted).Border(1, theme.Border)
```

A padded span that wraps keeps its padding where it starts and where it
ends, and its box is open at the line break, square and without a border
across the cut, as CSS slices an inline box.

`WidgetSpan(w)` sets a widget in the line as a word of it: the caret that
blinks where streamed text ends, an icon, a chip with a button in it. The
line makes room for the widget's own size and wraps around it as around a
letter; a widget with a baseline sits on the line's, one without is centred on
the text's height, and the line grows for one taller than its text. Keep the
widget and pass the same one each time the spans are rebuilt.

A widget is no text: what is copied of the paragraph leaves it out, unless
`.Alt(text)` gives the span words to stand for it there, as an image's alt
text does. A formula drawn in the line is copied as its source, and
`SelectionArea.Find` finds it by that and selects the widget whole.

```go
caret := widget.Box().Size(2, 16).Fill(theme.Primary)
widget.RichText().BindSpans(ggui.Derived(func(r ggui.Read) []widget.TextSpan {
	return []widget.TextSpan{widget.Span(r.Get(reply)), widget.WidgetSpan(caret)}
}))
```

### Selectable text

`.Selectable()` on a `Text` or a `RichText` lets the reader select and copy:
drag to select, double-click for a word, triple-click for the line,
Shift-click to extend. Once a click has focused it, ⌘A/Ctrl+A selects all and
⌘C/Ctrl+C copies through the app's clipboard. The selection is drawn in the
`EditorStyle` Selection color while the text has focus; it is not a Tab stop.
`RichTextWidget.Selection` and `SelectedText` read it back.

```go
widget.Text(orderID).Selectable()
```

Wrap a group of selectable texts in `widget.SelectionArea(child)` to drag one
selection across all of them: ⌘A/Ctrl+A selects every selectable text in the
area, ⌘C/Ctrl+C copies what is selected a line apart, and a click between them
clears the selection. `SelectedText()` returns the combined selection in paint
order, and `Find(needle, top, n)` selects the `n`th case-insensitive match
painted below window y `top`, returning its window `Rect` and whether a match
was found.

### Lines of text: logs and output

A `SelectionArea` selects through the texts that are painted, so a selection
cannot run into rows a virtualized list has not built. `widget.Lines(items,
line)` is the list for text that is read a line at a time and can be very
long, a log or a command's output: it shows each item as one line, builds and
lays out only the lines a `Scroll` has in view, and keeps one selection by
line and offset, which holds, and copies whole, through lines scrolled out of
view.

```go
type Entry struct {
    Seq  int
    At   time.Time
    Text string
    Err  bool
}

logs := widget.LinesKeyed(m.Output, func(e Entry) int { return e.Seq },
    func(e Entry) []widget.TextSpan {
        text := widget.Span(e.Text)
        if e.Err {
            text = text.Color(theme.Destructive)
        }
        return []widget.TextSpan{
            widget.Span(e.At.Format("15:04:05  ")).Color(theme.MutedFg),
            text,
        }
    }).StyleKey(theme.MonoKey, theme.Default().Mono)

widget.Scroll(widget.Scroll(logs).Horizontal()).FollowEnd().Gutter()
```

`line` returns an item's line as the spans of a `RichText`, so part of a line
can be dimmed, colored or made a link; it runs for the lines in view, and for
the selected ones when they are copied. A drag selects across lines, and
scrolls the list by a line as it moves past the window's edge; a double click
selects a word, a triple click the line, and a Shift-click extends the
selection to where it lands, which is how one end of a long list is reached
from the other. ⌘A/Ctrl+A selects every line, ⌘C/Ctrl+C copies the selection
with its lines a line apart, and Escape clears it. `SelectedText`,
`HasSelection`, `SelectAll` and `ClearSelection` do the same from code.

| Builder | Behavior |
| --- | --- |
| `widget.Lines(items, line)` | Lines known by position: a selection stays on the positions it covers when the items change. |
| `widget.LinesKeyed(items, key, line)` | Lines with a unique key each: a selection stays on its lines as others are added or dropped around them, as a log that keeps its last lines does. It is cleared when the line at either end of it is gone. |
| `.Style(ts)` / `.StyleKey(key, fallback...)` | The lines' text style, as on a `Text`: `StyleKey(theme.MonoKey, ...)` sets them in the theme's monospace. |
| `.Wrap(on)` / `.BindWrap(reader)` | Wrap long lines onto more rows. Rows then differ in height and those out of view are placed as `EstimatedExtent` places them. Wrapping needs a width: leave the horizontal `Scroll` out while it is on. |

Unwrapped, every row is one line of the lines' style high, with a span set
larger cut to it, and the widget is as wide as the widest line it has laid out
so far, so a horizontal `Scroll` around it reaches the longest line met and
does not shrink as that line leaves the window.

Scrolling costs what the window holds, however long the list. A change to the
items costs a pass over them as well, as it does `EachKeyed`, which reads
every key again: a log that takes lines many times a second is better given
them a batch at a time, a frame's worth say, than one `Set` a line.

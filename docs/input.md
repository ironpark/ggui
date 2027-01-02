# Input and focus

[Documentation](README.md) · [Project README](../README.md)

Handle pointer and keyboard input, manage focus, and preserve interaction state across rebuilds.

Examples use `ggui`, `widget` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [Input](#input)
- [Scrolling](#scrolling)
- [Touch input](#touch-input)
- [Pointer and keyboard events](#pointer-and-keyboard-events)
- [Shortcuts](#shortcuts)
- [Drag and drop](#drag-and-drop)
- [Native file dialogs](#native-file-dialogs)
- [Focus scopes](#focus-scopes)
- [Roles and labels](#roles-and-labels)
- [Custom input handlers](#custom-input-handlers)
- [Keeping interaction state across rebuilds](#keeping-interaction-state-across-rebuilds)

## Input

Interactive widgets register the `Rect` they painted as a hit region on the
`Canvas`. Each frame the runtime routes the pointer to the topmost region
under it, and a region that does not handle an event lets it fall through to
the one beneath, so a tap target does not block scrolling.

```go
hovered := ggui.State(false)
button := widget.Pointer(widget.Box(widget.Text("+")).Pad(6, 16)).
	OnTap(ggui.AddBy(count, 1)).
	OnHover(func(on bool) { ggui.RunAction(ggui.SetTo(hovered, on)) })
```

The regions form a tree. A region is inside the region of the nearest
widget around it that registered one, the widget whose `Paint` painted it
through `dst.Paint`, directly or through widgets that register nothing,
such as `Column` and `Box`; a popup or anything else an `Overlay` paints
is inside nothing. Events are offered in the same order as ever, the
topmost region first, and a region that takes one still keeps it from
everything beneath; the tree adds what a flat list could not say:

- **Hover follows the tree**, as CSS's `:hover` does: a region stays
  hovered while the pointer is over a control painted inside it. A row
  that shows its close button while hovered keeps it while the pointer is
  on the button.
- **A region can hear what goes on inside it**: `widget.Within(child)` is
  told of the pointer over its child, a press anywhere in it before what it
  lands on, focus coming in and leaving, and the keys of the widget that
  has focus inside it, and takes none of it unless asked.
- **A drag source is picked up only through what is part of it**, and a
  control that drags by itself keeps its drags.
- **A trackpad's gesture stays with the view that took it.**

## Scrolling

`Scroll(child)` gives its child `Unbounded` height (or width, with
`.Horizontal()`), shows a window onto it, moves that window with the wheel and
clips both drawing and hit regions to the window. The offset carries across
a rebuild; `.BindOffset(sig)` binds it to a `ggui.Binding[float64]` for programmatic
scrolling; `.Bar(color)` tunes it. The bar is drawn over the content's
edge; `.Gutter()` lays the content out beside a lane of the bar's own
instead, kept whether or not the content scrolls, as CSS's
`scrollbar-gutter: stable` keeps it, for rows that end in something to
read. Horizontal scrolls hug their content height by default unless parent
minimums demand more, and `.ShrinkCross()` hugs the cross axis on either
orientation. Widgets that fill their space
fall back to their content size on an unbounded axis, so `Center`, `Expanded`
and `.Justify` inside a `Scroll` do not blow up.

A scroll moves as far as the platform scrolls for the same input, which is
not one distance: a wheel's notch is 100 pixels on Windows as it ships, and as
far as the user set it; 53 under X; what the page would have scrolled in a
browser; and on macOS the system speeds the wheel up itself. A notch is a
step, and the view eases over it, each new one adding to where the last was
heading. A trackpad's scroll, a precision touchpad's and a pan are the view's
movement itself, the system's momentum included, and are followed as they
come. `PointerEvent.ScrollBy()` is that distance in logical pixels, for a
widget of your own that scrolls; `Scroll` still counts a wheel's notches, for
one that steps by them, and `ScrollStep` says the scroll is a wheel's.
`.Speed(px)` sets a distance of the view's own for a wheel's unit in place of
the platform's.

`.FollowEnd()` keeps the window at the end as the content grows, as a build
log or a terminal does: scrolling back stops following and scrolling to the
end again resumes it, with no sentinel offset to manage. `chat.MessageScroller`
(`github.com/ironpark/ggui/ui/chat`) is the chat-transcript version, with anchors and a jump-to-latest button.

`.Overscroll(widget.OverscrollBounce)` lets a pull past either end follow
the input with growing resistance and spring back when it stops, as iOS
does; `OverscrollStretch` stretches the content from that end instead.
`.Snap(v)` settles the offset on a multiple of `v` (or the end) once
scrolling stops, and `.Paging()` on whole viewports, turning the page when
a gesture moved more than a sixth of one. When the platform reports trackpad
gesture phases (`ggui.ScrollPhaseEnded`, `ggui.ScrollPhaseMomentumEnded`),
both settle as the fingers lift or momentum stops; for wheel notches or
platforms without phase reporting, they fall back to a short pause in the
input. The default clamps and never snaps.

A trackpad's gesture stays with the view that took it as it began, an
axis each, its momentum included, as a browser latches one: an inner list
run to its end mid-gesture does not hand the rest to the page around it,
and a gesture begun over a list already at its end moves the page. The
fingers starting to move again, a press, the view going and the momentum
stopping end the latch. A wheel's notches, a touch's pan and a scroll on a
platform that reports no phases are not latched: a view at its end passes
them to the view around it, as before.

A mouse wheel turned with Shift held scrolls sideways. Input turns a
vertical scroll made with Shift, and no other modifier, into a horizontal
one, down scrolling right. It turns each scroll the platform sends on its
own. A `.Horizontal()` scroll moves under it. A vertical list passes it to
the horizontal scroll around it. With nothing horizontal around, nothing
scrolls, as on macOS.

A `PointerEvent` and a custom node's `ScrollEvent` carry the turned
delta, in X, with `Mods.Shift` still set. `widget.Pointer(...).OnScroll`
gets the turned delta too, with no modifiers. A handler that gives
Shift+wheel a meaning of its own reads it from X when Shift is set, as
macOS also sends it.

Some scrolls are left as they are. A scroll with a horizontal part is not
turned back: macOS, and some browsers, turn Shift+wheel themselves. A
scroll the platform reports as part of a trackpad's gesture, with a
`ScrollPhase` (macOS, and Wayland), is not turned. Elsewhere a trackpad's
scroll has no phase and turns like a wheel's: on Windows, under X11, and
in a browser, a Mac's trackpad included. A scroll with Ctrl, Alt or Meta
held beside Shift is not turned, for a zoom of the app's own.

A content larger than its window both ways, a page zoomed in or a canvas,
is panned by a horizontal `Scroll` inside a vertical one:

```go
x, y := ggui.State(0.0), ggui.State(0.0)
view := widget.Scroll(widget.Scroll(page).Horizontal().BindOffset(x)).BindOffset(y)
```

Each scroll takes its own axis of a wheel or a trackpad's diagonal scroll,
and the two offsets are set together in one turn, as a zoom about the
pointer does. The inner scroll is given no bound across its axis, so it is
as tall as the page; its bar is kept along the edge of what the outer one
shows of it, at the bottom of the window, not at the bottom of the page.
That holds while the inner scroll is longer across than the outer window;
one that fits it, a strip of cards in a page, keeps its bar on its own
edge. So does an inner scroll with a `Gutter`, whose lane is at the
content's far edge, and one under a `Transform` between the two.

A `ScrollController` scrolls from code. The zero value is ready; attach it
and call it from a handler. `ScrollTo` and `ScrollBy` ease (and jump under
reduced motion), `JumpTo` does not, and `ScrollToKey` (or `JumpToKey`) brings
the `EachKeyed`, `VirtualList` or `Reorderable` row with that key to the top, converging onto
its measured position in `EstimatedExtent` lists as well as fixed-extent ones. Requests made before the first layout
wait for it, and the wheel, a touch pan or a focus reveal takes over from
an eased scroll. To keep
a known `Rect` in view instead, use `Canvas.RequestReveal`.

```go
var sc widget.ScrollController
list := widget.Scroll(widget.VirtualList(todos, Todo.Key, row).ItemExtent(40)).Controller(&sc)
top := ui.Button("Top", func(ggui.UI) { sc.ScrollTo(0) })
sc.ScrollToKey(added.ID)
```

`Sticky(header, body)` is a section whose header stays pinned to the top
of the enclosing Scroll while its body is in view and is pushed out by the
next section's; `Pinned()` says whether it is floating. A list does the
same for some of its own rows with `EachKeyed(...).StickyHeaders(isHeader)`.

```go
widget.Scroll(widget.Column(
	widget.Sticky(ui.Title("Today"), widget.List(today, row)),
	widget.Sticky(ui.Title("Earlier"), widget.List(earlier, row)),
).Stretch())
```

## Touch input

Touch uses the same pointer handlers as mouse input. The first finger becomes
the primary pointer; additional fingers do not create independent presses.
After the primary finger lifts, a new press waits until all fingers lift.

Dragging beyond the scroll threshold lets a scroll region take over the gesture
and prevents a tap on the original child. Scrolling can continue with momentum
after release. A custom control that must retain a touch drag can implement
`TouchDragCapturer`; return true from `CaptureTouchDrag()` while it owns that
gesture. Carousel uses this to keep slide dragging within the control.
`DragCapturer` asks the same of a mouse drag, against a drag source around
the control; see [Dragging inside the app](#dragging-inside-the-app).

## Pointer and keyboard events

`Pointer` has `OnTap`, `OnDown`, `OnUp`, `OnMove`, `OnDrag`, `OnEnter`,
`OnExit`, `OnHover` and `OnScroll`, and `.Cursor(shape)` sets the mouse
cursor over it, the topmost region under the pointer that asks deciding
(`CursorShapeDefault` asks for the arrow, over an I-beam beneath); `Tap(child, fn)` is the one-callback shortcut. A tap is a
press and a release inside the same region. Capture follows the original
handler first, then a matching hit ID. Without an ID, a new handler of the
same concrete type can keep the gesture across a rebuild, even without
`Adopt`, when its full window rectangle before clipping and its enclosing
row keys stay the same. Fixed collections use the row index. A handler
already present underneath cannot take it over. Non-comparable values,
including functions, have only type and placement to distinguish them.
Use unique keys when controls may move or replace one another.

Pressable controls use the arrow by default. Set
`th = th.Set(ui.ControlCursorKey, ggui.CursorShapePointer)` to show the hand
on buttons, tappable cards, disclosure headers, selectable rows, calendar days,
shortcut recorders, chat actions and chart selections. Links always show
the hand, including actionable badges and items, breadcrumb links and
`chat.Bubble(...).Link(...)`. Text fields keep the I-beam and resize handles
keep their directional cursors. Sliders, empty charts, passive heatmaps,
hover scroll strips and the backgrounds of hover cards, toasts and code
blocks keep the arrow. Their child controls can set their own cursor.

The region that took a press captures the pointer and gets `OnDrag` every frame until the release, wherever the
cursor went, which is what a slider or a text selection needs. Clipping a
region out of a scroll viewport preserves capture until it comes back.
A retained virtual row also keeps a press in its descendants while the row
is offscreen. Another row scrolled into its place cannot take that press.

A captured handler, including a custom node's `Handlers.Pointer`, can receive
`PointerCancel` instead of `PointerUp`. Clear pressed and drag state without
committing. The late release of that button is discarded. `Pointer` runs
neither `OnUp` nor `OnTap` on cancellation. Sliders skip `OnCommit` and
keep their last value by default. A binding implementing `ggui.EditCanceler`
can discard its preview in `CancelEdit`, as an audio playhead does.

| End of capture | Event delivered |
| --- | --- |
| Region removed, hidden or made inert | `PointerCancel` |
| Modal scrim blocks the press | `PointerCancel`, except for the press that opened it |
| Window loses focus | `PointerCancel` |
| Touch pan takes over | `PointerCancel` |
| App drag starts | `PointerUp` without a tap |
| Native menu opens | `PointerUp` without a tap |
| Outbound file drag starts | `PointerUp` without a tap |

A focus trap alone only affects keyboard focus. A press above a modal
scrim, such as a submenu slider, still captures normally.

`OnHover`, `OnEnter` and `OnExit` follow the pointer over the child and
over anything painted inside it that takes the hover: the pointer moving
from a row onto its button neither leaves the row nor enters it again, and
the button still shows its own hover. Every control built on
`Interactive` is hovered the same way, a card or a table row while the
pointer is over a button in it. `PointerEvent.Inner` is set on the move
and the enter a region hears because the pointer is over a region inside
it; a control that should look hovered only where a click would land on it
ignores those. `OnMove` passes the event on, `Inner` and all.

`Within(child)` hears what goes on inside its child without taking it:
`OnHover` the pointer over it or anything inside, `OnFocus` focus coming
into it and leaving it altogether, `OnDown` a button going down anywhere in
it before the widget it lands on, and `OnKey` the keys of the widget that
has focus inside it (see [Shortcuts](#shortcuts)). A press on a popup the
child opened is not inside it. Hover means nothing to a screen reader, so
what it shows should be there for the keyboard too: build it always, and
show it while the pointer or the focus is inside:

```go
hover, focus := ggui.State(false), ggui.State(false)
shown := ggui.Combine(hover, focus, func(h, f bool) float64 {
	if h || f {
		return 1
	}
	return 0
})
tab := widget.Within(widget.Row(
	label,
	widget.Opacity(closeButton, 0).BindOpacity(shown),
)).OnHover(func(on bool) { ggui.RunAction(ggui.SetTo(hover, on)) }).
	OnFocus(func(on bool) { ggui.RunAction(ggui.SetTo(focus, on)) })
pane := widget.Within(content).OnDown(func(ggui.PointerEvent) { ggui.RunAction(ggui.SetTo(current, id)) })
```

`Focus(child)`
takes keyboard focus when clicked and delivers `OnKey`, `OnText` and
`OnFocus`; a held key repeats, and `KeyEvent.Mods` carries Shift, Ctrl, Alt
and Meta (`Mods.Cmd()` is ⌘ on macOS and Ctrl elsewhere). Tab and Shift+Tab
move focus through the key regions in paint order; focus that arrived that
way is reported with `Key` set to `KeyTab`, which is when the controls draw
a focus ring, and a `Scroll` around the new target scrolls it into view.
Buttons press on Space or Enter, toggles flip, sliders step with the
arrows.

To focus a widget from code, attach a `FocusRef` to it and call `Focus`
from a handler, an effect or posted work:

```go
var nameRef ggui.FocusRef
form := widget.Column(nameRef.Attach(ui.TextField(name)), save)
// after a failed validation:
nameRef.Focus()
```

The first focusable widget inside the attached one takes focus when it is
next painted, with the focus ring and a scroll into view as Tab gives it.
`Focused()` reports whether focus was inside at the last paint. Wrap a child in
`widget.AutoFocus(child)` when it only needs focus once as it mounts. From an
input callback, `ggui.RequestFocus(handler)` queues focus on a specific
`KeyHandler`, `ggui.MoveFocus(1)` / `ggui.MoveFocus(-1)` steps focus forward or
backward within the active focus scope, and `ggui.CurrentMods()` reports the
modifier keys held during the current event (so a `Button` or `MenuItem` action
can distinguish ⌘-click or Shift-click). A custom widget that decides in `Paint`
calls `dst.RequestFocus(handler)` instead.

## Shortcuts

Shortcuts are chords: `app.Shortcut("cmd+s", save)` runs before the
focused widget and takes the key from it, as every chord with a modifier
does. A bare key such as `"space"` reaches the focused widget first and runs
the shortcut only when the widget did not consume it, so Space on a focused
button presses the button and a text field keeps every key but Escape
and F1 to F24, so an `"f3"` shortcut can find the next match while a
search field has the focus (unless the field's `OnKey` takes the key, or
an input method is composing);
`.Exclusive()` on the handle makes a bare key run first too. A widget says
what it consumes through `KeyConsumer`; `Interactive` claims Space and
Enter and the controls with more keys claim those. A focused widget that
must have a chord before any of that, Tab included, implements
`ChordClaimer`: a chord it claims skips Tab's focus traversal, `Window.OnKey`,
shortcuts and menu actions and arrives as a key press. A text field claims
its editing chords so ⌘Z undoes the typing; a terminal claims Tab and the
Ctrl chords for the program it runs. `ParseChord` reads the
names, `KeyEvent.Is(chord)` matches one in a handler, and `Window.OnKey` stays
for what a chord cannot say. A digit or punctuation key may be written as the
character it types on a US layout: `"cmd+1"` is `"cmd+digit1"`, `"cmd+,"` is
`"cmd+comma"`.

A part of the window can have keys of its own while focus is inside it.
`widget.Within(pane).OnKey(fn)` is offered the presses of the focused
widget inside the pane where a shortcut would run: a chord with a modifier
before that widget and before the window's shortcuts, a bare key after the
widget, when it did not consume it, and before a dialog's Escape and the
bare-key shortcuts. The handler nearest the focus hears a press first and
returning true takes it, so a pane's ⌘W closes the pane's tab and the
window's ⌘W runs only where no pane took it. A chord the widget claims, Tab
and typed text are never offered, and with nothing focused there is
nothing to offer them from.

`Chord.Label()` writes a chord the way the platform shows it: `"⇧⌘Z"` on
macOS, in Apple's ⌃⌥⇧⌘ order, and `"Ctrl+Shift+Z"` elsewhere. The handle
`Shortcut` returns keeps its chord, so a label never drifts from what is
registered: `handle.Chord().Label()`.

A shortcut that belongs to a control lives with it:
`ui.Button("Undo", undo).Shortcut("cmd+z")` presses the button on ⌘Z
(Ctrl+Z elsewhere) while the button is on screen and enabled, and
`ui.Tooltip(button, "Undo")` around it shows "Undo ⌘Z" with nothing else to
keep in step. A custom widget does the same with `dst.Shortcut(chord, fn)`
from `Paint`: the shortcut lasts as long as the widget is painted, and a
dialog's focus trap silences the ones behind it; `widget.Shortcut(child, chord, fn)`
(with `.Add(chord, fn)`) wraps any child the same way without a custom widget.
Non-modal overlays register dismissal with `dst.OnEscape(fn)`, which runs LIFO
within the active focus scope before the scope's own `FocusTrap` escape and
before bare-key window shortcuts. `Tooltip(...).Shortcut(s)`
and `MenuItem(...).Shortcut(s)` show a hint without registering anything; a
chord such as `"cmd+shift+z"` is written the platform's way, other text as
it is.

`Shortcut`, `OnKey`, `OnDrop`, `OnFrame`, `Post`, `Dialogs`, `Clipboard`,
`OnCloseRequest`, `PerformAction`, `Announce`, `Semantics`, `Notify`,
`RemoveNotification`, `OnNotification` and `Close` are shared by `Window` and `Probe`, and the `Host` interface names that set, so a function
that registers shortcuts takes a `ggui.Host` and serves both `main` and its
tests.

Keys, cursor shapes and mouse buttons carry ggui's own names: `ggui.KeyTab`,
`ggui.CursorShapePointer`, `ggui.MouseButtonRight`. They are aliases for
ggwd's, so they are the same values of the same types and a
`ggwd.Key` still works wherever one is wanted; what they buy is that a
widget, or an app, imports `ggui` alone.

## Drag and drop

Files dragged from the desktop and dropped onto the window arrive as a
`DropEvent`: the cursor position and a `DroppedFile` per item, each with
its `Name`, its absolute `Path` where the platform has one, whether it is a
`Dir`, and `Open()` to read it. In a browser there is no path, so `Open` is
the one way in; `ev.Paths()` collects the paths that exist.

A drop is routed like a pointer event. `Pointer(child).OnDrop(fn)` makes
the child a drop zone: the topmost zone under the cursor takes the drop,
and a `Pointer` without `OnDrop` lets it fall through to what is beneath.
A drop no zone took reaches the handlers registered with `Window.OnDrop`,
which is where an app that accepts a drop anywhere listens.

```go
zone := widget.Pointer(ui.Card(widget.Text("Drop images here"))).
	OnDrop(func(ev ggui.DropEvent) {
		for _, f := range ev.Files {
			if !f.Dir {
				importImage(f)
			}
		}
	})
app.MainWindow().OnDrop(func(ev ggui.DropEvent) { openAll(ev.Paths()) })
```

A custom handler implements `DropHandler` beside `PointerHandler`; the
region registered with `HitPointer` then receives `HandleDrop`, and returns
false to let the drop pass.

A zone can highlight while files are dragged over it: `OnDropHover(fn)`
fires with true when a drag enters the child and false when it leaves, is
dropped or is abandoned, so the callback can run
`ggui.RunAction(ggui.SetTo(hover, on))` to update the highlight. A custom handler implements `DragHandler`: `HandleDrag`
receives `DragOver` each frame the cursor is over the region, returning
false to be passed over, and `DragExit` once when the drag moves off it or
ends. A `Pointer` with `OnDrop` claims the drag even without `OnDropHover`,
so the zone that highlights is always the one the drop reaches. File drag
hover (`ggwd.DragEvent`) is reported on macOS and Windows; on Linux and in
browsers a zone learns of a drag when it lands, and `OnDrop` still runs.

In a test, `Probe.Drop(pos, fsys)` drops the root entries of any `fs.FS`, a
`testing/fstest.MapFS` being the easiest, and `Probe.DropPaths(pos,
paths...)` drops real files with their paths; see
[examples/files](../examples/files) for both. `Probe.DragOver(pos)` drags
files over the window without dropping them, and `Probe.DragEnd()` abandons
the drag; either drop ends it too.

### Dragging inside the app

`widget.DragSource(child, value)` lets the user pick child up and carry a
value of any type; `widget.DropZone(child, fn)` takes values of its type
parameter and calls `fn` with a `Dropped[T]`: the value, where it landed in
the zone and the zone's size. The child of a source keeps its clicks. A
press becomes a drag once it moves a few pixels, a faded copy of the child,
or of `Preview(w)`, follows the pointer, and Escape cancels it. `Accept`
narrows what a zone takes and `OnHover` highlights it while a drag is over
it. `OnOver` follows the drag across the zone with a `Dropped[T]` for where
it would land, to show where in the zone the value would go: a gap opening
between tabs moved from one bar to another, say.

A press picks up only a source that is part of what it landed on: the
source around the button pressed, or one inside the wrapper that took the
press. A press on a popup or a layer painted over a source drags nothing.
A control that drags by itself inside a source keeps its drag: a slider,
a text field's selection, a scrollbar's thumb, a `Resizable`'s divider, a
carousel and a `Pointer` with `OnDrag` implement `DragCapturer`, and while
`CaptureDrag` reports true the source never starts.

A handler can separately implement `HoverIsolator` and return true from
`IsolatesHover()` while it holds a drag. The hovered control and its
ancestors stay hovered, the cursor follows the captured control, and other
targets receive no moves or enters. Release or cancellation restores hover
and the cursor at the current position, even if the pointer stays still.
Sliders, menu sliders, range sliders, resize handles and scroll thumbs use
this behavior. A `Pointer` with `OnDrag` or a custom node with `CaptureDrag`
continues to hover potential drop targets.

A source or a zone of your own is built on the same session. A widget that
can be picked up registers `dst.HitDrag(r, d)` before painting what it
wraps, whose regions stay on top and keep their clicks; `d` is a
`Draggable`, asked for the `DragValue` the drag carries as it starts, told
`DragMoved(at, grab)` every frame it follows the pointer, with where on the
region it took hold, and `DragEnded(dropped)` once. Somewhere a drag can
land registers a `PointerHandler` with `HitPointer` that also implements
`DropTarget`: the topmost one under the pointer whose `AcceptsDrop` takes
the value hears `DropHover(true)` as the drag comes over it, `DropOver(v,
at)` as it moves there, `Drop(v, at)` on release, in its own coordinates,
and `DropHover(false)` as it leaves. These carry values inside the app;
files from the desktop go to a `DropHandler` and a `DragHandler` instead,
and neither kind reaches the other's handlers.

### Reordering a list

`Reorderable(items, key, build)` is `EachKeyed` over a `Binding[[]T]` whose
rows the user rearranges: a dragged row lifts under the pointer, the others
ease aside to open the gap it will drop into, an enclosing Scroll scrolls
while the row is held near its edge, and Escape puts it back. Alt+Up and
Alt+Down move the row holding focus, and each row offers increment and
decrement actions to assistive technology. A move writes `items` through
`widget.MoveItem` and then calls `OnReorder(from, to)` with the same indexes.
`Handles()` limits dragging to a `ReorderHandle` inside the row, which is
also a focusable button for the keyboard:

```go
widget.Reorderable(tasks, func(t Task) int { return t.ID }, func(it widget.EachItem[Task]) ggui.Widget {
	return widget.Row(widget.ReorderHandle(ui.Icon(icons.Grip)).Name("Move "+it.Initial().Title),
		widget.Text(it.Initial().Title)).Gap(8)
}).Handles().Gap(4).OnReorder(func(from, to int) { app.MainWindow().Announce("Moved", ggui.Polite) })
```

Rows lay out vertically and are all laid out; `ItemExtent` virtualization
is not available for a reorderable list.

A list reorders with a source and a zone per row and `widget.MoveItem`. The rows
carry their keys, which stay right while the list moves under them:

```go
widget.EachKeyed(items, func(it Item) int { return it.ID }, func(b ggui.Build, id int, item ggui.Source[Item]) ggui.Widget {
	return widget.DropZone(widget.DragSource(itemRow(item), id), func(d widget.Dropped[int]) {
		ggui.RunAction(func(u ggui.UI) {
			list := u.Peek(items)
			from := slices.IndexFunc(list, func(it Item) bool { return it.ID == d.Value })
			to := slices.IndexFunc(list, func(it Item) bool { return it.ID == id })
			if !d.Before() {
				to++
			}
			u.Set(items, widget.MoveItem(list, from, to))
		})
	})
})
```

In a test, `Probe.Press`, `Move` and `Release` drive a drag.

## Native file dialogs

`Host.Dialogs` opens the platform's own file chooser, the one with the
user's favourites and recent places, rather than a browser drawn by ggui.
It returns a `platform.Dialogs`, which also shows
[message dialogs](windows-and-platform.md#message-dialogs), and whose `OpenFile`, `OpenFiles`,
`PickFolder` and `SaveFile` each take a `platform.FileDialog` of title,
starting directory, proposed file name and type `Filters`, and return the
chosen path or `platform.ErrCanceled`.

```go
path, err := app.Dialogs().OpenFile(platform.FileDialog{
	Title:   "Open a file",
	Filters: []platform.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg"}}},
})
if errors.Is(err, platform.ErrCanceled) {
	return
}
```

Every call is modal and blocks until the user picks or cancels. On macOS
the panel is a sheet attached to the app's window, on Windows a modal
dialog; both run on the window's thread, so the window stops repainting
while one is up, which is how a modal dialog behaves there;
elsewhere the panel is the `zenity` or `kdialog` program found on `PATH`,
and where neither is, or in a browser, every call is `ErrUnsupported`. A
dialog needs an open window: ask for one from a handler, a shortcut or
posted work. Asked before `Run`, or from `Setup`, which runs before the
window exists, it returns `platform.ErrNotRunning`. Call it through
[`u.Async`](windows-and-platform.md#slow-calls-from-a-handler) to keep the
handler from waiting on it.

A `Probe` answers every dialog with a `platform.StubFilePicker`, which
returns fixed `Paths` and `Button` and records what was asked, so a test sets
the answers and taps the button. `App.SetDialogs` installs any other
`platform.Dialogs`, for an app that draws its own.

## Focus scopes

An open `Popup` and a `ui.Dialog` paint their content
through `dst.FocusTrap`: while it shows, Tab cycles inside it, focus is
moved in when it opens and returned to the opener when it closes, and an
Escape the focused widget did not consume closes it. `b.Present(open, ui.Dialog(title, content).Width(400))`
shows a centered modal on a scrim. Use `.OnDismiss(fn)` for dismissal cleanup.

A container that holds focus without a trap, as a nonmodal `Popup` does,
is written on the Canvas's focus queries. It takes `mark := dst.HitMark()`
before painting its content and `dst.KeysSince(mark, keys[:0])` after, the
key handlers the content registered, into the slice it kept from last frame
so painting allocates nothing; focus is inside when `dst.HasFocus` holds for
one of them, and the first is what it focuses as it opens. `dst.Focused()`
is who held focus as the paint began, kept as the opener, and
`dst.FocusStale()` whether that handler has gone from the frame, so that
focus left nowhere is taken back rather than read as moved elsewhere. As it
closes, `dst.RestoreFocus(opener)`, asked after painting where the opener
is, focuses the opener again, or the handler painted since with its
`HitID`, where the opener was rebuilt.

## Roles and labels

Every control carries a `Role` and a name: a button's text, a
checkbox's label, a field's `Name` or placeholder; `ButtonWith`, `Slider`
and `Select` take one through `.Name`. `.BindName(sig)` on a button or
field, or `BindName` on any control built on `Interactive`, binds the name
to a signal, so a row named after an editable title stays current without
a rebuild. `widget.Semantics(child, role, name)` (with `.BindName(sig)`) wraps
a composite widget in a semantic node without altering layout or hit regions.
The inspector shows them, and tests find controls by them.

## Custom input handlers

To make your own widget interactive, implement `PointerHandler` or
`KeyHandler` and call `dst.HitPointer(r, w)`, `dst.HitKey(r, w)` or
`dst.HitCursor(r, shape)` from `Paint`; calls for the same `Rect` merge into
one region. Register before painting the children, so that their regions
are inside yours: a region registered after them is beside them, on top.
Of several regions one `Paint` registers, a later one is inside the
nearest earlier one whose unclipped `Rect` covers it, as a knob in its
track. `dst.HitWithin(r, h)` registers a region that takes nothing itself
and hears what goes on inside it: `h` implements any of
`PointerWithinHandler`, offered each press and wheel headed inside before
the regions inside hear of it, outermost first, true taking it from them;
`FocusWithinHandler`, told when focus comes inside and when it has left;
and `KeyWithinHandler`, offered key presses as `Within`'s `OnKey` is. A `KeyHandler` that also implements `TickHandler` runs once per
frame while focused, which is how `widget.TextInput` drives the IME: a
text widget of your own gets its session from `ggui.NewIME(handler)`, the
platform's input method while an App runs and none under a Probe, calls
its `Update` from `HandleTick` and hands it `KeyText` through `Typed`, and
the `IMEHandler` it passed shows compositions and applies commits.
`dst.Clip(r)`
returns a Canvas that draws and registers regions only inside `r`,
`dst.Pointer()` is where the cursor is, `dst.PointerIn(r)` whether it is in
`r`, and `dst.Overlay(fn)` paints above
the tree once it is done. `dst.FocusBounds()` is where the focused region
shows, in the same coordinates, and `dst.ClipBounds()` the Rect the Canvas
draws within, to ask whether a point is in the part that shows.

A list that keeps rows built off screen, as `VirtualList` with `Retain` does,
paints each row through `dst.Group(row, fn)`, which marks the regions it
registers as the row's, and before letting a row go asks
`ggui.GroupBusy(row)`: whether one of its regions holds the focus, a press
or a touch being dragged, as of the last input dispatched. A row the user
is typing in, or dragging, is then not disposed under them as it scrolls
away. The group is compared as a map key: a pointer to the row's state.
To keep a press across rebuilds, use a stable pointer or other stable comparable key for the group, or give the handler a `HitID`.

## Keeping interaction state across rebuilds

A rebuild replaces widgets, and with them the state they hold. A handler that
implements `Adopter` is handed the handler that held the same region in the
previous frame as it registers its own, so it can copy hover, press, a caret
or an animation in flight: the built-in controls, `widget.TextInput`, `Scroll` and
`Popup` all do, which is why flipping a `ui.Switch` that rebuilds its own
subtree still slides the knob. The region is matched by the handler's
identity when it implements `Identified`, else by `Rect`; `.Key(k)` on a
control, `widget.TextInput`, `Scroll` or `Popup` sets one, so a widget rebuilt and
moved in the same frame keeps its state. Inside a `Component`, keyed row, or `Remount` branch every one of those gets an identity for free, the component's
mount instance plus its place in construction order, so a keyed form keeps focus and
carets through its own rebuilds with no keys on the fields.

`ggui.Interactive` is the shared body of a
control: embed it, call `Hit` from `Paint` and `Pointer` and `Keyboard` from
the handlers, and hover, press, focus, the focus ring and adoption come with
it; `ui` is built on it. A custom control calls `Interactive.SetKey(id)` to
assign an explicit identity and may expose its own fluent `Key(id)` method
that returns the concrete control.

# Feedback and composition

[Documentation](README.md) · [Project README](../README.md)

Compose notifications, modal panels, grouped actions, and reusable content surfaces.

Examples use `ggui`, `widget`, `ui`, `ui/icons` and `chat` (`github.com/ironpark/ggui/ui/chat`) imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [Notices and loading states](#notices-and-loading-states)
- [Resizable panes](#resizable-panes)
- [Toast notifications](#toast-notifications)
- [Sheets and drawers](#sheets-and-drawers)
- [Grouped actions and choices](#grouped-actions-and-choices)
- [Confirmations](#confirmations)
- [Composition helpers](#composition-helpers)
- [Code and execution traces](#code-and-execution-traces)

## Notices and loading states

`ui.Alert(title, description)` provides an inline notice, with `.Destructive()`,
`.Icon(role)` leading it in the title's color, and `.Action(widget)` at its top
right. `ui.EmptyState(title, description)` presents an empty state, with optional
`.Media(widget)` or `.MediaIcon(role)` above the title and `.Action(widget)`
below it. It has no border of its own; `.Outline()` draws shadcn's dashed one.

```go
ui.Alert("Connection interrupted", "You can retry without losing your work.").
	Destructive().Icon(icons.Alert).Action(ui.Button("Retry", retry).Size(ui.ButtonExtraSmall).Outline())
ui.EmptyState("No attachments", "Add a file to get started.").
	MediaIcon(icons.File).Action(ui.Button("Add file", add)).Outline()
```

`ui.Kbd("Ctrl")` displays a key cap, and `ui.KbdGroup(ui.Kbd("⌘"), ui.Kbd("K"))`
lines up the caps of a chord, with any text between them. `ui.Skeleton(180, 16)`
reserves loading space (`.Circle()` rounds it), and `ui.Spinner()` indicates
ongoing work at the theme's icon size, 16 logical pixels, in the color of the
text around it; `.Size(px)` and `.Color(c)` change either. Both loading
indicators respect reduced motion.

## Resizable panes

`ui.Resizable(fraction, first, second)` splits space into two panes with a draggable,
keyboard-operable divider; `.Vertical()`, `.Responsive(breakpoint)` (stacking
vertically below `breakpoint` width while keeping pane state and split ratio)
and `.MinSizes(a, b)` configure it.
The divider is a hairline that takes no room of its own, as shadcn's is;
`.WithHandle()` adds the grip over its middle.
Each pane is clipped to its share and is a layout boundary, as `widget.Contain`
makes one: a disclosure easing open in a pane repaints that pane alone.

## Toast notifications

`ui.Toast(title, description)` returns a `ui.ToastEntry`. Show it from a
`ggui.Action` with `.Show(u)`. The window or probe hosts the notice and
returns a `ui.ToastHandle` that refers to it. Use `.Overlay()` to pass the
entry to `u.Present` or `b.Present`.

```go
ui.Button("Archive", func(u ggui.UI) {
    u.Set(archived, true)
    ui.Toast("Archived", "Moved to the archive.").
        Success().Action("Undo", ggui.SetTo(archived, false)).
        Position(ui.ToastTopRight).Show(u)
})
```

`.Duration(d)` sets a timeout and `.Countdown()` displays its progress.
`.Loading()` stays open until dismissed.

The handle changes the notice after it is up:

- `Update(u, entry)` replaces the notice with `entry` where it stands, in
  its place in the stack, and starts its lifetime again: `entry`'s
  `Duration` runs from the update, and a `Loading()` or `Duration(0)` entry
  stays until dismissed. Hover and keyboard focus on its buttons carry over.
  It reports `false`, and shows nothing, once the notice has gone:
  dismissed, expired or its window closed.
- `Dismiss()` takes the notice down early. It is idempotent, and
  `h.Dismiss` is a `ggui.Cleanup`.
- `Active()` reports whether the notice is still up.

The zero `ui.ToastHandle` refers to no notice. Keep the handle of a
loading notice and update it as the work goes on, then with its result:

```go
var notice ui.ToastHandle
port.Post(func(u ggui.UI) {
    notice = ui.Toast("Uploading", "0%").Loading().Show(u)
})
// As the work reports progress:
port.Post(func(u ggui.UI) {
    notice.Update(u, ui.Toast("Uploading", "42%").Loading())
})
// When it ends, the loading notice becomes the result:
port.Post(func(u ggui.UI) {
    notice.Update(u, ui.Toast("Uploaded", "The file is stored.").Success())
})
```

## Sheets and drawers

`ui.Sheet` and `ui.Drawer` return immutable `ggui.Overlay` descriptions.
Pass the docking edge first. `.Extent(px)` controls the width at the left
or right and the height at the top or bottom.

```go
b.Present(filters, ui.Sheet(ui.SheetLeft, filterForm).
    Title("Filters").Description("Narrow the list.").Extent(320).
    Footer(ui.Button("Done", ggui.SetTo(filters, false))))
b.Present(details, ui.Drawer(ui.DrawerBottom, summary).
    Title("Details").HandleBar(true).CloseButton(true))
```

`b.Present(open, overlay)` takes a `ggui.Binding[bool]`. Dismissal writes
`false` back to the binding. Closing the binding or unmounting the owner
removes the overlay. For a one-time presentation inside an action,
`u.Present(overlay)` returns a `ggui.OverlayHandle`: `Dismiss()` takes the
overlay down (idempotent; `h.Dismiss` is a `ggui.Cleanup`), `Active()`
reports whether it is still up, and `Update(u, overlay)` replaces it in
place and starts its `Duration` again, as `ui.ToastHandle.Update` does.
Update disposes what the old content built without running its
`OnDismiss`; the new overlay's `OnDismiss` runs when it is dismissed.

## Declarative transitions

Wrap any widget inside an outro host (`Overlay`, `ggui.If`, `ggui.Remount`,
`widget.EachKeyed`, or `widget.Each`) with `widget.Transition(child)` and
attach `.In(...)`, `.Out(...)`, or `.InOut(...)` using presets from package
`github.com/ironpark/ggui/transition` (`Fade`, `Fly`, `FlyPercent`, `Slide`,
`SlidePercent`, `Scale`, `ScaleAt`, `Blur`) or a custom `ggui.Transition`
value. `widget.Presence`, `widget.Switcher`, `widget.Popup`, and `ui.Popover`
also accept `ggui.Transition` via `.In(...)`, `.Out(...)`, and `.InOut(...)`.

For built-in overlays (`ui.Dialog`, `ui.AlertDialog`, `ui.Sheet`,
`ui.Drawer`, and `ui.Toast`), call `.Animated()` for tuned defaults
(scale/fade for dialogs, edge-matched `SlidePercent` for sheets and drawers,
and fly/fade for toasts) or configure `.In(...)`, `.Out(...)`, `.InOut(...)`,
and `.ScrimOut(...)` directly. Transitions are opt-in so existing overlays
keep synchronous dismissal unless animated.

```go
b.Present(open, ui.Sheet(ui.SheetRight, filterForm).Title("Filters").Extent(320).Animated())
b.Present(confirm, ui.Dialog("Delete item", body).
    In(transition.Scale(0.94, 180*time.Millisecond)).
    Out(transition.Fade(140*time.Millisecond)).
    ScrimOut(transition.Fade(140*time.Millisecond)))
```

Transitions are **local by default**: an `.Out(...)` participates in its
nearest enclosing host (`If`/`Remount`, `EachKeyed`/`Each`, or `Overlay`).
When a host begins leaving with one or more `.Out(...)` participants (or an
overlay `ScrimOut`), the leaving subtree is halted immediately: its reactive
effects, watches, timers, posted callbacks, and input/focus handling stop
right away, `OnDismiss` runs immediately, and the subtree stays frozen and
inert in its original z-order/layout slot until the longest exit transition
finishes on the unified `FrameClock`, at which point `OnCleanup` and full
disposal run. Setting `.Out(...)` alone does not add an implicit fade
entrance. If `OverlaySpec.Scrim` is set without `ScrimOut`, the scrim fades
out over the panel's exit duration by scaling its alpha directly (no
full-screen layer). Under `ReducedMotion`, when the presenting owner
unmounts, when a virtualized list (`VirtualList`) removes rows, or when the
window resizes or hides, leaving transitions dispose immediately. For glass
panels using `Canvas.BackdropBlur`, prefer offset-only `transition.Slide` /
`SlidePercent`, since `Fade` and `Scale` isolate the subtree into an
offscreen `Canvas.Layer`.

## Grouped actions and choices

`ui.ButtonGroup(children...)` joins controls into one strip, as shadcn's
ButtonGroup does: the corners between neighbours are squared, neighbouring
borders are shared, and the focused child's ring is drawn over the others;
`.Vertical()` stacks them. It is a container and nothing more, so every child
keeps its own tab stop and its own action. Outline buttons suit it best.
`ui.ButtonGroupText(label)` (or `ButtonGroupTextWith(widget)`) puts a caption on
the muted surface among the controls, and `ui.ButtonGroupSeparator()` draws a
line between two children that have no border between them, such as the halves
of a split button. A `TextField`, `NumberInput` or `InputGroup` joins too and
takes the width the buttons leave, which makes a search field with its button.
A group of groups keeps them a Space apart instead of joining them.

`ui.ToggleGroup(value).Options(options)` is a segmented single choice: one option of
several, bound the way `ui.Select` and `ui.Radios` are. Its segments are toggles
with no track behind them: `.Outline()` borders them, `.Size(...)` takes a button
size, and `.Spacing(units)` sets the gap in shadcn's spacing units, two by
default, where 0 joins them into one strip that shares its borders. `.Format(fn)`
sets how an option is shown, `.Vertical()` stacks the segments, and `.OnChange(fn)`
reports user changes. The group is one roving tab stop: Left and Right (Up and
Down when vertical), Home and End move keyboard focus between segments without
changing the selection, and Space or Enter activates the focused option
(`.Optional()` allows deselecting an active single choice). Each segment is
announced as a radio that says whether it is the chosen one.

```go
ui.ButtonGroup(ui.Button("Copy", copyIt).Outline(), ui.Button("Paste", pasteIt).Outline())
ui.ButtonGroup(ui.TextField(query).Placeholder("Search…"),
	ui.ButtonWith(ui.Icon(icons.Search), search).Name("Search").Size(ui.ButtonIcon).Outline())
ui.ToggleGroup(align).Options([]string{"left", "center", "right"})
ui.ToggleGroupMultiple(styles).Options([]string{"Bold", "Italic"}).Outline().Spacing(0)
```

A single `ui.Toggle(pressed, label)` is a two-state button; `ui.ToggleWith(pressed,
widget)` holds an icon or other content instead of text and needs a `.Name`.

## Confirmations

`ui.Dialog(title, body)` and `ui.AlertDialog(title, description)` implement
`ggui.Overlay`. Present them outside the widget tree. A dialog accepts
arbitrary footer widgets. An alert dialog takes `ggui.Action` callbacks
for `Confirm`, `Secondary` and `OnCancel`.

```go
return ggui.Component(func(b ggui.Build) ggui.Widget {
    open := ggui.State(false)
    b.Present(open, ui.Dialog("Edit profile", form).
        Description("Make changes to your profile.").
        Footer(ui.Button("Done", ggui.SetTo(open, false))))
    return widget.Row(
        ui.Button("Edit", ggui.SetTo(open, true)),
        ui.Button("Delete", func(u ggui.UI) {
            u.Present(ui.AlertDialog("Delete the file?", "This cannot be undone.").
                Cancel("Cancel").Confirm("Delete", deleteFile).Destructive())
        }),
    )
})
```

Here `deleteFile` has signature `func(ggui.UI)`. The optional
`.OnDismiss(func())` hook runs on dismissal.

## Composition helpers

These are small widgets with no state of their own, for the shapes that
otherwise get rebuilt by hand in every application.

| Widget | Behavior |
| --- | --- |
| `ui.Avatar(name)` | A round portrait, 32 logical pixels across: the initials of the name on the muted surface until `.Image(img)` gives it one, cropped to cover the circle. `.Small()` (24), `.Large()` (40) or `.Size(px)` set the diameter, `.Square()` rounds it to the theme's radius instead, and `.Badge(color)` or `.BadgeIcon(role)` add a status dot at its lower right. |
| `ui.AvatarGroup(avatars...)` | Avatars overlapping in a row, each ringed in the page's background. `.Max(n)` shows the first n and counts the rest in a bubble at the end; `.Count(n)` adds people with no avatar to that count. |
| `widget.AspectRatio(ratio, child)` | Sizes the child to a width-over-height ratio inside the space it is offered: the width leads, unless the height it implies would not fit. |
| `ui.Item(title, description)` | One row of a list: `.Media(widget)` or `.MediaIcon(role)` before the text, `.Action(widget)` after it, `.Header(widget)` and `.Footer(widget)` above and below, `.Outline()` for a bordered card or `.Muted()` for a tinted one, and `.Small()` or `.ExtraSmall()` for denser rows. `.OnTap(fn)` makes the whole row an interactive link; without `.OnTap`, it takes no input so an action keeps its own. `ui.ItemGroup(items...)` stacks items as a list, with `ui.ItemSeparator()` drawing a line between two of them. |
| `ui.Card(children...)` | A bordered surface. Given `ui.CardMedia(child)` (flush at the top and sides when placed first), `ui.CardHeader(title, description)` (with `.Action(widget)` at its top right), `ui.CardContent(widget)` and `ui.CardFooter(widgets...)` (with `.Justify(j)`), it stacks them a CardPad apart and runs the footer to the card's bottom edge on a muted band; `.Small()` tightens it, and `.OnTap(fn)` makes the whole card an interactive button while inner controls keep their own input. |
| `ui.Breadcrumb(crumbs...)` | The path to the page the user is on, built from `ui.Crumb(label, onTap)`. Every step but the last is a link with its own tab stop; a chevron separates them, `.Separator(s)` or `.SeparatorOf(widget)` replace it, and `.Max(n)` elides the middle behind an ellipsis. |
| `ui.InputGroup(input)` | One field chrome around a bare `widget.TextInput` and the widgets that flank it: `.Leading(widget)`, `.Trailing(widget)`, and `.Top(widget)` and `.Bottom(widget)` on rows of their own above and below the editor. `.Multiline()` makes it a text area that grows by the line. The group owns the border, fill, padding and focus ring, so it takes the editor rather than `ui.TextField`, which draws a box of its own. A Button handed over in its default look becomes a ghost, extra-small addon button. |
| `ui.Tooltip(child, text)` | A line of help shown above the child immediately on hover (customize with `.Delay(d)`), or while focus moved there with the keyboard is within it. `.Side(widget.PopupRight)` and the other sides, `.Align(a)` and `.AlignOffset(px)` place it; it flips when its side has no room. `.Shortcut(chord)` adds a key cap. A press closes it until the cursor leaves, and the focus a click gives does not open it. It registers no hit region, so the child gets every event, and paints through `Canvas.Overlay` above everything else. |
| `ui.OverflowTooltip(text)` | The whole of a `widget.Text` in a tip, shown only while the text is cut short: a line of it ends in an ellipsis under `.Ellipsis()`, or `.MaxLines(n)` left lines out (`text.Truncated()`). Names that fit their column show none. |
| `ui.HoverCard(anchor, content)` | A panel of content shown near the anchor once the cursor has rested on it, and kept up while the cursor is on either one. `.Delay(d)`, `.Width(px)`, `.Side(s)`, `.Align(a)` and `.AlignOffset(px)` tune it. Nothing about it takes focus: a hover card is an aside, and the keyboard never has to visit it. |

```go
widget.Row(
	ui.Avatar("Ada Lovelace").Image(portrait),
	ui.Item("Backups", "Last run 2 hours ago").Action(ui.Button("Run", run).Outline()),
).Space(1)

ui.Card(
	ui.CardHeader("Create project", "Deploy your new project in one click."),
	ui.CardContent(form),
	ui.CardFooter(ui.Button("Cancel", cancel).Outline(), ui.Button("Deploy", deploy)).Justify(widget.SpaceBetween),
)

ui.InputGroup(widget.TextInput(prompt).Placeholder("Ask anything…")).Multiline().
	Bottom(widget.Row(ui.Caption("52% used"), widget.Spacer(), ui.Button("Send", send).Size(ui.ButtonExtraSmall)).Gap(8))
```

`InputGroup.Disabled` and `BindDisabled` disable the editor as well as its
chrome. Leading and trailing addon controls remain independent. The editor's own
settings are preserved: it is disabled if either it or its group is disabled.
Custom containers can pass `ggui.InputDisabledKey` through `Env` or `Provide`;
TextInput combines that inherited value with its own settings. A descendant
`false` cannot clear an ancestor's `true`. Disabled editors remain in the
accessibility tree and reject pointer, keyboard, and accessibility edits.

## Code and execution traces

```go
ui.CodeBlock(source).Header("main.go").Language("go").LineNumbers(true).
    StartLine(1).Wrap(false).Height(320)

// Trace lives in github.com/ironpark/ggui/ui/chat.
chat.Trace(
    chat.TraceStep{ID: "fetch", Title: "Fetch source", Status: chat.TraceCompleted},
    chat.TraceStep{ID: "build", Title: "Build", Status: chat.TraceRunning,
        Details: ui.CodeBlock(buildLog)},
)
```

Code remains selectable and its copy action preserves the source, excluding
line numbers and decoration. It stays LTR inside an RTL interface. `CodeBlockOf`
or `BindCode` follows streaming source. Language labels do not install a syntax
highlighter. Trace IDs must be globally unique within the hierarchy; they retain
disclosure identity during updates. `Children` nests steps, `Description` and
`Duration` add context, and `OnActivate` makes a leaf an action. `BindSteps` follows
execution state; `BindExpanded` controls the map of open step IDs. Plain rows do
not add tab stops.

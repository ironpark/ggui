# Widget inspector

[Documentation](README.md) · [Project README](../README.md)

Inspect widget geometry, resolved properties, and accessibility while your application runs.

Examples use `ggui` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [Inspector](#inspector)
- [Custom widgets](#custom-widgets)
- [Frames for another viewer](#frames-for-another-viewer)

## Inspector

`Config{Inspector: "f1"}` binds a key that toggles a development
overlay in the shape of a browser's element panel; `Window.Inspector(on)` does
the same from code. It is the quickest way to see why something sits where
it does.

The panel lives in its own package and registers itself when imported, so
an app that wants it imports it for that effect:

```go
import _ "github.com/ironpark/ggui/inspect/panel"
```

The inspector is a development tool, so it ships only in builds tagged
`ggui_inspector`:

```sh
go run -tags ggui_inspector ./yourapp
```

Without the tag a no-op stands in: the configuration above still compiles,
the import is empty and `Window.Inspector` still exists, but the call does
nothing and none of the panel — including its own monospaced font — reaches
the binary. What stays in every build is small: the `inspect` package that
models a frame, the `InspectFields` hooks on the built-in widgets, and
`Window.OnInspect`, which works without the tag or the import.
[`ggui dev`](cli.md#ggui-dev) and the `task run-*` and `task serve`
development loops set the tag for you; `ggui build` and `task bundle` do
not, because they are the release path.

The panel uses a compact, syntax-colored widget tree with type, accessible
name, role or layout badges, and dimensions. Moving the pointer follows the
frontmost visible widget. Click a tree row or breadcrumb to pin a selection;
use the picker tool to select directly in the app without activating its
controls. Escape unpins the selection or leaves picker mode.

The details panes show read-only runtime values:

- **Layout:** position, size, hierarchy, and a box model showing actual Box
  padding, painted border, and content dimensions in logical pixels. Borders
  paint inside the bounds; no CSS margin is inferred.
- **Computed:** resolved properties such as colors, typography, layout gaps,
  alignment, scrolling, and interaction state, where the widget exposes them.
- **Accessibility:** the selected widget's role, name, value, state, actions,
  and semantic ancestry. The copy button copies the selection's properties.

A `Reactive`, `View` or `ViewOf` that has rebuilt shows a "rebuilt N" badge,
and its Computed pane gives the count and, in a `ggui_debug` build, where it
was made. Filter by "rebuilt" to list them: one whose count runs far ahead of
what it shows changing reads more state than it needs, which `ViewOf` or `Map`
narrows.

Click the search field to filter by type, accessible name, badge, or role. With the
panel focused, Up/Down and Home/End navigate visible rows; Left/Right fold,
expand, or navigate ancestors and children. Each pane scrolls independently.
While the panel has keyboard focus it consumes every key press, including
ones it does not use. Click outside the panel to return keyboard focus to
the app; application drags that started outside the panel continue across
it. Closing the inspector clears the selection, folds and filter; docking,
outlines, sizes and the chosen tab persist.

| Shortcut (while open) | Action |
| --- | --- |
| Ctrl/Cmd+F | Focus search |
| Ctrl/Cmd+Shift+C | Toggle element picker |
| Ctrl/Cmd+Shift+D | Switch docking edge |
| Ctrl/Cmd+Shift+O | Toggle all widget outlines |

The inspector docks to the bottom by default and highlights only the selected
widget. Use `ShowOutlines: true` to initially outline every widget. The toolbar switches between
bottom and right docking, toggles outlines, and closes the inspector.
Drag the panel edge to resize it or the tree divider to adjust the split.
Wide bottom panels show tree, properties, and layout in three columns;
narrow panels stack the tree above tabbed details. Light and dark palettes
follow the app theme. The selected widget stays highlighted when all-widget
outlines are off. Custom widgets participate when painted through
`Canvas.Paint`. `SetInspector` sets the initial docking (`ggui.InspectorBottom`
or `ggui.InspectorRight`) and outline options on `App` or on any individual
`*ggui.Window` (each window opened with `app.OpenWindow` has its own
`Inspector`, `SetInspector`, and `OnInspect`):

```go
app.MainWindow().SetInspector(ggui.InspectorOptions{Dock: ggui.InspectorRight})
```

In tests, `Probe.OnInspect` registers the same frame callback on a `Probe`.

## Custom widgets

The tree shows every widget painted through `Canvas.Paint` by its type
name, bounds and accessible role. A widget adds its own lines to the
Computed pane by implementing `inspect.Fielder` from the `inspect` package:

```go
func (w *GaugeWidget) InspectFields() []inspect.Field {
	return []inspect.Field{
		{Key: "Gauge"},
		{Key: "value", Value: inspect.Num(w.value), Number: true},
		{Key: "track", Value: inspect.Color(w.track)},
	}
}
```

A `Field` with no value is a section heading; `Number` colors a measurement.
`inspect.Num` and `inspect.Color` format the way the built-in widgets do.

Three more hooks are optional. `inspect.Kinder`'s `InspectKind()` names the
way a container lays its children out, for the badge after its name in the
tree: `Row` and `Column` say flex, `Grid` grid. `inspect.Boxer`'s
`InspectBox(size)` is a box model, padding inside a border, which the Layout
pane draws as `Box`'s. `inspect.Labeler`'s `InspectLabel()` labels a widget
in the tree by something other than its accessible name, as `Text` is by
its contents.

## Frames for another viewer

The panel reads an `inspect.Frame`: the widgets as painted, in paint order
with parents before children, and the accessibility tree published beside
them, and draws itself as an [Overlay](rendering.md#overlays) through the
public Canvas methods; `ggui.RegisterInspector` is how it, or a panel of
your own, becomes what `Window.Inspector` turns on. `Window.OnInspect` hands the
same frame to a function of your own after
every painted frame, for a viewer that lives elsewhere, such as a tool in
another process fed over a connection:

```go
app.MainWindow().OnInspect(func(fr *inspect.Frame) {
	fr.DescribeAll() // labels and roles, before the widgets are out of reach
	send(encode(fr))
})
```

A frame is valid until the function returns, since the next frame reuses its
buffers. What is cheap is on every node already: name, bounds, depth and
structural path. What costs a call into the widget is fetched through the
frame's `Source` when asked: `Describe` for the label and role, `Details`
for a pane's fields, `BoxOf` for the box model and `SemanticAt` for the
accessibility node under a point. A viewer in another process implements
`inspect.Source` over its connection to answer the same questions. Frames
are built only once a handler or a panel asks for them, so an app with
neither pays nothing for the trace.

Package `inspect` also exposes concurrency-safe runtime telemetry readers
that work in any build:

- `inspect.ReadFrameStats()` returns an `inspect.FrameStats` snapshot of total
  `Frames` and CPU `Busy` time across the app's windows since startup, broken
  down by what requested each frame (`ForAnimation`, `ForTime`, `ForCallback`,
  `ForPosted`, `ForInput`, `ForLayout`) and how frames were painted (`Whole`,
  `Partial`, `Skipped`, `Contained`, `Pointer`), with the time each way of
  painting took (`WholeBusy`, `PartialBusy`, `ContainedBusy`, `SkippedBusy`)
  and the partial frames by the share of the window they painted
  (`PartialArea`).
- `inspect.ReadMotionReport()` returns an `inspect.MotionReport` naming the
  widget types that moved in the last painted frame (`Movers`) and in how
  many frames each has moved (`Moved`), those whose motion a frame could not
  place (`Lost`, by why), why frames that could have been painted in part
  were painted whole (`Refusals`), and the code that made them so
  (`Dirtiers`, by function, file and line: for posted work, the first write
  in it; for regions asked for, the caller of `RepaintRect`).
- `inspect.StartFrameLog(path, opts)` writes all of the above as a line of
  JSON (`inspect.FrameRecord`) every 10 seconds, for as long as it runs;
  setting `GGUI_FRAMELOG` to a path starts one for any app. [`ggui
  frames`](cli.md#ggui-frames) reads the log.
- `inspect.ReadTextureBytes()` returns an `inspect.TextureBytes` live gauge of
  retained GPU texture memory by category (`Layers`, `Backbuffer`, `PathMasks`,
  `Icons`, `Images`, `Stencils`) plus `Total()`. Custom widgets can report
  their own icons and images into those totals with `ggui.AccountTexture` (see
  [GPU textures](rendering.md#gpu-textures)).

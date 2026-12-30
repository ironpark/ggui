# Public API conventions

[Documentation](README.md) · [Forms](forms.md) · [Layout](layout.md)

Set a literal with `X(value)`, follow a source with `BindX(reader)`, and pass a
`Binding[T]` when a control edits a value. Both forms return the concrete widget
so expressions chain. Framework controls use the
[`property`](../property/property.go) package for their setters.

`ggui.Widget` is sealed. Build application widgets with `ggui.Custom` or
`ggui.Leaf`. A custom node measures a slot with `lc.Measure` and paints it
with `pc.Child`. Framework containers dispatch through `ggui.MeasureWidget`
and `Canvas.Paint`. See [Custom widgets](rendering.md#custom-widgets).

```go
ui.TextField(name).Name("Display name").BindDisabled(saving)
ui.Select(selected).BindOptions(available)
widget.Box(widget.TextOf(status)).Pad(24).BindWidth(width)
```

| Area | Contract |
| --- | --- |
| Literal vs reader | Last assignment wins. X removes a reader even when the current values are equal. BindX requires a non-nil reader. |
| Value setters | Work after mount, independently of whether BindX is available. Equal assignments are no-ops. |
| Structural setup | Configure children, identity, orientation, input modes and formatter/renderer/event callbacks before mount; rebuild for changes. |
| Compound setters | Size writes Width and Height; Pad writes Padding; Style writes only specified fields. |
| Selection lists | Select, Combobox, Radios and ToggleGroup take the selected binding; Options or BindOptions provides an owned shallow snapshot. |
| Text | Content and BindContent replace any source. TextOf and Textf pull during layout and own no computation. Sprintf returns a stateless `Source[string]`. |
| Names and disabled state | Use Name/BindName and Disabled/BindDisabled. Custom nodes supply semantics with `Handlers.Describe`. |
| Identity | Fluent Key returns the control. Custom widgets use `CustomWidget.Key`. Configure keys before mount. |

Properties borrow their sources. Derive computed values with `ggui.Derived`
and read dependencies with `r.Get`. See [Reactivity](reactivity.md).

Bindings to writable view state include `widget.Scroll.BindOffset`,
`widget.Popup.BindOpen`, `ui.Table.BindSelected`, and
`chat.Questionnaire.BindActive`. Their literal counterparts switch to local
view state; user input can still change it.

Description values such as `TabEntry`, `AccordionEntry`, `SidebarEntry`,
`CommandEntry`, and `ToastEntry` are configuration values, not mounted widgets.
Their setters keep their value semantics; `BindDisabled` (and `BindBadge` on
`TabEntry`/`SidebarEntry`) follow reactive sources without rebuilding the parent
control.

A `ggui.Action` has signature `func(ggui.UI)`. Pass `ggui.Do(fn)`,
`ggui.AddBy(count, 1)`, `ggui.SetTo(open, true)` or `ggui.ToggleOn(open)`
directly to a button. For a native `ggui.MenuAction`, wrap the action in
`func() { ggui.RunAction(action) }`. For a store, use
`ggui.StoreAction(store, func(m *Model) { m.Saved = true })`.
Use the callback's `u` synchronously for `u.Set`, `u.Edit` and `u.Present`.

`theme.Of(env)` returns an immutable `theme.Theme` value. To customize it,
use `base.Derive(func(t *theme.Tokens) { ... })` or `theme.Override`.
Compare theme pointers structurally with `a.Equal(b)`. See [Styling and themes](styling.md) and the
[ui/theme README](../ui/theme/README.md).

## Naming conventions

Public constructors, accessors, and types follow a small set of naming rules so
call sites signal ownership, reactivity, and allocation behavior:

| Convention | Meaning | Examples |
| --- | --- | --- |
| `Of` suffix | Follows a reactive source, or performs a read-only `Env` lookup. | `widget.TextOf(r)`, `ggui.SpringOf(src)`, `theme.Of(env)`, `ui.StringsOf(env)`, `i18n.Of(env)` |
| `With` suffix | Variant accepting an arbitrary child widget in place of a string label, or custom interpolation/vector logic. | `ui.ButtonWith`, `ui.MenuWith`, `ui.PopoverWith`, `ui.ToggleWith`, `ui.NavigationMenuLinkWith`, `ui.ButtonGroupTextWith`, `ui.CollapsibleWith`, `ggui.SpringWith`, `ggui.TweenWith` |
| `From` suffix | Returns a fresh copy derived from an `Env`. | `theme.From(env)`, `ui.StringsFrom(env)` |
| `Current` / `Lookup` | Resolve the active host or check for its presence. | `ggui.CurrentHost()`, `ggui.LookupHost()` |
| `Provide` | Supply a subtree setting. Read it through `r.Env()` in a calculation. | `ggui.Provide`, `theme.Provide`, `i18n.Provide`, `ui.ProvideStrings` |
| `*Value` types | Concrete reactive and animated value types end in `Value`. | `StateValue`, `DerivedValue`, `DraftValue`, `ResourceValue`, `DebouncedValue`, `TimelineValue`, `TweenValue`, `SpringValue` |
| `*Supported` queries | Platform capability checks end in `Supported`. | `ggui.NativeMenuSupported`, `ggui.NativeContextMenuSupported`, `ggui.TraySupported` |
| `*EnvVar` constants | OS environment variable name constants end in `EnvVar` (distinct from `ggui.Env`). | `record.EnvVar`, `installer.DescribeEnvVar` |
| `Remount` vs `.Key` | Subtree lifecycle keying uses `ggui.Remount(source, build)`; fluent `.Key(id)` assigns control input identity across rebuilds. | `ggui.Remount(id, build)` vs `ui.Button("Save", save).Key("save")` |

## Constructor argument order

When adding new wrapper or container constructors, follow the role of the wrapper:

- **Decorators / modifiers around a child** take the child first, followed by configuration (`widget.Padding(child, sides...)`, `widget.Tap(child, onTap)`, `ui.Tooltip(child, text)`).
- **Scoped providers / labelled frames / conditional wrappers** take the scope or condition first and the child last (`ggui.Provide(key, value, child)`, `theme.Provide(src, child)`, `widget.Presence(show, child)`, `ui.Field(label, control)`).
- **`*With` interactive controls** (`ui.ButtonWith`, `ui.ToggleWith`, `ui.MenuWith`, `ui.NavigationMenuLinkWith`) do not infer an accessible name from arbitrary child widgets; always supply `.Name(...)` or `.BindName(...)` (or wrap in `ui.Field`), which `ggui vet` enforces via `missingname`.

# State and components

[Documentation](README.md) · [Project README](../README.md)

Learn how state updates reach widgets, where component state lives, and how to run asynchronous work safely.

Examples use `ggui`, `widget` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [Concepts](#concepts)
- [Signals](#signals)
- [Derived values](#derived-values)
- [Plain models](#plain-models)
- [Ownership and cleanup](#ownership-and-cleanup)
- [Threads](#threads)
- [Runtimes](#runtimes)
- [Readers, bindings, and lenses](#readers-bindings-and-lenses)
- [Builders and components](#builders-and-components)
- [State that outlives a rebuild](#state-that-outlives-a-rebuild)
- [Keeping state while developing](#keeping-state-while-developing)
- [Conditional and key blocks](#conditional-and-key-blocks)
- [Keyed lists](#keyed-lists)
- [Resources and await blocks](#resources-and-await-blocks)

## Concepts

Choose the smallest reactive boundary that expresses the change:

| Need | Use |
| --- | --- |
| Store an editable value | `State` |
| Compute a value from other signals | `Derived`, `Map`, `Combine`, `Combine3`, `Combine4` |
| Show a plain Go model the UI was not written for | `Store` and `Select` |
| Run setup once and own local work | `Component` |
| Replace a subtree when data changes | `View` or `Reactive` |
| Keep state through those replacements | `Remember` |
| Hold unvalidated input edits until they commit | `Draft` (see [Text input and validation](forms.md#text-input-and-validation)) |
| Keep state through `ggui dev`'s restart after a save | `State(v).DevKeep(key)` |
| Switch branches or reset an identity | `If` or `Remount` |
| Animate a branch out before removing it | `widget.Presence` |
| Build rows once from a plain slice | `widget.List`, or `ggui.Children` for another container |
| Follow a list whose rows have no identity | `widget.Each` (rows reused by position) |
| Preserve rows through collection edits | `widget.EachKeyed` |
| Load asynchronously and render its status | `Resource` and `Await` |
| Wait for typing to pause before acting on it | `Debounced` |
| Synchronize with an external system | `b.Effect` or `b.Watch` with cleanup |

## Signals

`ggui.State(v)` creates a `*ggui.StateValue[T]`. Read it with `r.Get` in a
calculation. An action receives a `ggui.UI` for snapshots and writes.

```go
count := ggui.State(0)
label := widget.Textf("Count: %d", count)
increment := ui.Button("Increment", func(u ggui.UI) {
    u.Update(count, func(n int) int { return n + 1 })
})
```

Use `u.Peek(count)` for a snapshot and `u.Set(count, 0)` to reset the count.
For common changes use `u.Add`, `u.Toggle`, `u.Append` and `u.Remove`.
State is shallow. Copy a slice or map before editing its contents so previous
snapshots remain intact. For a set stored as a map, follow a single entry
with `ggui.HasKey(picked, id)`.

Equality uses a type's `Equal(T) bool` method, otherwise `==` for comparable
non-interface types. Other types notify on every write. `WithEqual(fn)`
customizes comparison; `WithEqual(nil)` always notifies. Equality functions
must be pure. Values with mutable references need immutable snapshots for
meaningful comparisons.

## Derived values

`Derived(func(r ggui.Read) T)` covers both Svelte `$derived` and `$derived.by`:

```go
doubled := ggui.Derived(func(r ggui.Read) int { return r.Get(count) * 2 })
total := ggui.Combine(price, qty, func(p float64, n int) float64 {
    return p * float64(n)
})
```

A `*DerivedValue[T]` computes on its first read and the next read after an
input changes. Unread values do not run during a frame flush. Dependencies
are recollected on each computation; `r.Get(total)` settles upstream values before
returning. `u.Peek(total)` also returns the latest value.

Derived calculations must be pure: state writes and recursive derived cycles
panic. `WithEqual` controls downstream notification, including slice results.
`Map`, `StateValue.Map`, and `DerivedValue.Map` are convenience derivations,
`Combine3` and `Combine4` are `Combine` for more sources,
`Distinct(source, equal)` passes a source's changes on only when the value
differs by `equal`, and `Not`, `Or`, `And`, `Equal`, `NotEqual`, `Len`,
`IsEmpty`, and `NonEmpty` derive common flags and counts without a closure:

```go
ui.Button("Delete", del).BindDisabled(ggui.Or(m.Busy, ggui.Not(m.HasSelection)))
ui.Captionf("%d results", ggui.Len(m.Visible))
ggui.If(ggui.NonEmpty(m.Visible), renderList)
```

`Textf` and `Sprintf` resolve source arguments when the text is read.
A derived value has no owner. It detaches from its dependencies when the
last subscriber goes away and can be read again later. If it reads
`r.Env()`, its cache distinguishes subtree environments.

## Plain models

An app whose model is ordinary Go, a document with an undo history say,
need not turn every field into a signal. `NewStore(model)` wraps it, and
`Select` picks what the UI shows: a `Derived` computed again whenever the
store publishes a change, and passed on only when its part differs.

```go
store := ggui.NewStore(Editor{})
title := ggui.Select(store, func(e *Editor) string { return e.Title })
tags := ggui.Select(store, func(e *Editor) []string { return slices.Clone(e.Tags) }).
    WithEqual(slices.Equal)
name := ggui.SelectBind(store,
    func(e *Editor) string { return e.Name },
    func(e *Editor, v string) { e.Name = v })

widget.TextOf(title)
ui.TextField(name)
ui.Button("Save", ggui.StoreAction(store, (*Editor).Save))
```

`u.Edit(store, fn)` changes the model and publishes once for nested edits.
`ggui.StoreAction(store, fn)` wraps an edit as a `ggui.Action`. A change made
around the store, such as a worker's result posted back, is published with
`Changed()`. Forgetting to publish is the one way a Select goes stale, and a
`ggui_debug` build checks for it after every frame's input: a Select whose
model changed with nothing published is reported with where it was made.
Select copies of slices and maps rather than the model's own, so the next
change is something to compare against.

## Ownership and cleanup

Use the `b ggui.Build` passed to app or component setup. An effect tracks
the sources it reads and runs after layout, before paint.

```go
b.Effect(func(r ggui.Read) ggui.Cleanup {
    return subscribe(r.Get(roomID))
})
```

The callback returns a cleanup or nil. Cleanup runs before the next
execution and when the owner is disposed. Multiple writes before the
next update are coalesced. To follow one source and perform an action,
use `b.Watch(source, func(u ggui.UI, value T) ggui.Cleanup { ... })`.
Only the source is tracked. Use `b.OnCleanup(fn)` for work that runs once
when the owner goes away.

## Threads

State reads/writes, derived calculations, effects, construction and layout
belong to the UI goroutine. Capture `port := b.Port()` during setup.
A worker receives an immutable input snapshot and posts its result with
`port.Post(func(u ggui.UI) { u.Set(result, value) })`. The port rejects
work after disposal. Debug builds (`-tags ggui_debug`) panic on a
reactive operation from the wrong goroutine: a signal read or written on a
goroutine other than the one running the frames of the app or probe it was
made for, from that app's or probe's first frame until it closes. Run tests
with the tag to catch a worker that writes state instead of posting it; see
[Testing](testing.md#writes-from-the-wrong-goroutine). The
[settings example](../examples/settings) saves on a worker this way.

`TextOf` and `Textf` borrow their inputs and read during layout; constructing them
creates no effect or derived value and requires no owner. `Textf` copies its
argument list. `Content(text)` and `BindContent(reader)` replace any previous
literal, reader or formatted source. `Sprintf` returns a stateless `Source[string]`
that resolves its arguments on each read.

## Runtimes

Every computation belongs to a runtime: its owner's, or, when it has none,
the base runtime of the goroutine that created it. The App's windows share
one runtime, so a signal written in one window updates every window that
reads it. Each `Probe` builds its tree in a runtime of its own, beside its
own animations, clock and environment: its frames run its own effects and
never another probe's, a probe a test forgets to close leaves nothing
running in the next test, and `Probe.Advance` moves that probe's time alone.

Keep state access on the UI goroutine. Several probes on that goroutine
can share a source. Tests running in parallel should create their own
sources in each subtest.

Use `AppConfig.Env` for the root environment, `p.SetEnv(env)` in a test,
and `ggui.Provide` for a subtree.

What is running -- the computation reads subscribe, the owner new effects
join, the loop whose frame runs -- is kept per goroutine. Probes on
goroutines of their own, as `t.Parallel` runs them, therefore run at the
same time without seeing each other, as long as each keeps to its own
signals: a signal written on one goroutine and read by another's
computations is a data race, as it would be for any Go value.

## Readers, bindings, and lenses

| Handle | Use |
| --- | --- |
| `Source[T]` (also spelled `Readable[T]`) | Sealed read handle for `r.Get`, `TextOf` and other bindings. |
| `Binding[T]` | A source that accepts `u.Set`, including two-way controls and animated values. |
| `*StateValue[T]` | Immediate state that also supports `u.Update`. |

`BindX` never owns or disposes its reader. A reader must outlive the widget that
uses it. Nil, including a typed nil reader, is rejected; `X(value)` detaches it.
`Const(value)` adapts a literal only where a reader is required, for example
`ui.Progress(ggui.Const(0.5))`. `Bind(get, set)` adapts a getter and setter
pair, `func(ggui.Read) T` and `func(ggui.UI, T)`, where a control needs a `Binding[T]`.
`Controlled(value, set)` binds a control to a value taken when its view was
built and hands a change to `set`, which may refuse it; the view around it
rebuilds when the model changes, so a `ggui_debug` build does not warn that it
reads no signal, as it does for `Bind`.

Layout bindings such as `BindDisabled`, `BindName` and `BindOptions` track
source reads made with `r.Get`, including under layout caches.
A getter over plain, non-reactive storage cannot notify the UI: publish through
a signal, or have the custom widget call `Invalidate` with its last layout Env.

`Field` and `Lens` bind controls to parts of a state value:

```go
form := ggui.State(Form{Name: "Ada"})
name := form.Field(func(f *Form) *string { return &f.Name })
field := ui.TextField(name)
```

`Field` copies the struct, not the nested objects it points to. Use `Lens`
with explicit copy logic for nested mutable containers. For structs with many
fields, mark the type with `//gguigen:fields` and run [`ggui gen`](cli.md#ggui-gen)
to generate reusable field getters, lenses, read-only sources, and optional
`Store` bindings in `ggui_gen.go` (reference fields such as slices, maps, and
pointers are omitted from two-way lenses unless tagged `` `gguigen:"shallow"` ``).
The [settings example](../examples/settings) and
[workspace example](../examples/workspace) bind forms and table columns this way.
Tweens and springs implement `Binding`, not `Writable`; use `Target()` when
updating a motion's destination rather than its current animated value.

## Builders and components

`Component(func(b ggui.Build) ggui.Widget)` runs its setup once per mount, without tracking
setup reads. The app's root constructor also runs once. Bind values to
widgets or use explicit reactive blocks for subsequent changes:

```go
func Counter() ggui.Widget {
    return ggui.Component(func(b ggui.Build) ggui.Widget {
        count := ggui.State(0)
        return widget.Column(
            widget.Textf("Count: %d", count),
            ui.Button("Increment", ggui.AddBy(count, 1)),
        )
    })
}
```

App and `Component` setup run untracked, as do the builders of `View`,
`If`, `Remount` and `Each`. Pass sources directly to `TextOf`, `Textf` and
control bindings. A keyed row receives its stable key directly.

`View(source, build)` and `Reactive(build)` are explicit subtree replacement
boundaries: their callbacks rerun and replace locally created state/work. Keep
state outside these callbacks if it must survive their updates. `View` follows
only `source`; `Reactive` follows whatever its callback reads, which makes it
the one builder that is not untracked.

`View(state, build)` rebuilds on every change to `state`, whichever field
changed. `ViewOf(state, pick, build)` rebuilds only when the part `pick`
returns changes, so selecting an item need not rebuild a form that shows
only the settings:

```go
ggui.ViewOf(app, func(s AppState) Settings { return s.Settings }, settingsForm)
```

A state's value is compared with its `Equal` method or `==`. A struct that
holds a slice or a map has neither, so every `Set` notifies, even one that
changed nothing: give the type an `Equal` method, use `WithEqual`, or pick
comparable parts with `ViewOf` or `Map`. Svelte's snippet `{@render}` has no special
runtime counterpart; use ordinary Go functions to compose reusable widgets.

## State that outlives a rebuild

What a `View` builds goes when it rebuilds. State that should stay, a field's
draft while the page around it is rebuilt say, is asked for with
`Remember(key, init)`: the first build that asks makes it with `init`, and
every later build asking for the same key gets the same value back.

```go
ggui.View(fields, func(fs []FieldSpec) ggui.Widget {
    rows := []ggui.Widget{}
    for _, f := range fs {
        draft := ggui.Remember(f.ID, func() *ggui.DraftValue[string] {
            return ggui.Draft(f.Value, f.Commit)
        })
        rows = append(rows, ui.Field(f.Label, ui.TextField(draft)).BindError(draft.Error()))
    }
    return widget.Column(rows...)
})
```

A value lasts as long as builds keep asking for it. One that a View's build
stops asking for is let go when that build ends, and so is one asked for by a
View its parent rebuilt without; asking again later makes a fresh one. Keys
belong to the nearest `Component`, `If` or `Remount` branch, or `Each` row,
together with the value's type, and everything remembered there goes when
it does. `init` runs untracked under an owner of its own, so owned work ends with the value. Outside every builder,
`Remember` returns `init()`.

Focus, the caret and a `Scroll`'s offset need none of this: a rebuilt
control with the same `Key` takes them over from the one it replaced.

## Keeping state while developing

[`ggui dev`](cli.md#keeping-state-across-a-restart) restarts the app after
each save. `DevKeep(key)` marks a state that should come through the restart,
so that the form half filled in, the tab that was open and the page shown
are there on the new build. It returns the state, so it chains onto
`State`; the router (`github.com/ironpark/ggui/router`; see [Routing](routing.md))
keeps its location with one line of its own:

```go
func SettingsPage(c *router.Context) ggui.Widget {
    return ggui.Component(func(b ggui.Build) ggui.Widget {
        tab := ggui.State("general").DevKeep("settings.tab")
        profile := ggui.State(Profile{}).DevKeep("settings.profile")
        return widget.Column(
            ui.ToggleGroup(tab).Options(settingsTabs),
            profileForm(profile),
        )
    })
}

r := router.New(
    router.Page("/", home),
    router.Page("/settings", SettingsPage),
).DevKeep("router")
```

Before the old instance stops, its kept values are encoded as JSON, read
on the UI thread between frames; the new instance restores each one when
`DevKeep` is called for its key, before `DevKeep` returns. A state kept in app
setup therefore shows its value in the first frame, and one kept in a
component that mounts later, as the settings page does once the router
has restored `/settings`, takes it when it mounts. The router's kept URL
replaces its history's first entry; the entries behind it are not kept.

- **Claimed once.** A value is restored into the first state that keeps its
  key; a component mounted again afterwards starts from its initial value,
  as it would without `ggui dev`. A value no state has claimed yet, for a
  page not shown since the restart, is handed on to the next build.
- **Owned.** A state is kept while its owner lives, and let go with it:
  one kept in a page that was closed is not handed over.
- **One state a key.** A key kept by two states at once belongs to the one
  kept last, and a `ggui_debug` build says so once. A component shown more
  than once needs an ID in its key.
- **Type changes.** A value is decoded over a JSON copy of the state's
  initial value: a field added since keeps its initial value, one removed
  is ignored. A value that no longer decodes is dropped, said once on
  stderr, and the state keeps its initial value; one that does not encode,
  a func say, is not kept. What JSON leaves out, unexported fields, is not
  kept either, so keep plain data rather than a model with private parts.
- **Everywhere `ggui dev` runs.** In the viewer or a window of the app's
  own, on macOS, Linux and every Windows, where it travels over a named
  pipe rather than a unix socket, and in a browser with `--web`.
- **Free elsewhere.** Without `ggui dev`, as in a release build or a test,
  `DevKeep` does nothing: it returns the state after one check, and nothing
  runs, listens or is stored.

## Conditional and key blocks

```go
ggui.If(signedIn, func() ggui.Widget {
    return ProfileScreen()
}).Else(func() ggui.Widget {
    return LoginScreen()
})

ggui.Remount(documentID, func(b ggui.Build, id string) ggui.Widget {
    return Editor(id)
})
```

`If` creates only the active branch; `.ElseIf` and `.Else` add branches.
Leaving a branch disposes its state, effects and resources. Returning creates
a fresh instance. Branch factories are builders, untracked like the rest; use
bindings or `View` inside them. `Remount` recreates its subtree when its comparable key changes.
Configure fluent blocks before mount; later configuration panics.

A widget of your own mounts subtrees the way `Remount`, `Switcher` and the rows
of `EachKeyed` do with a `Scope`, the place a builder runs: `CurrentScope()` in
a component's setup takes it, and `scope.Mount(build)` builds a subtree there
as a branch is built, untracked, with a `Remember` memory and an identity of
its own, returning it with the `Cleanup` that disposes it. What is mounted
stays until that `Cleanup` runs or the scope is disposed, so a switcher can
keep the old subtree while the new one mounts. `scope.MountAs(id, name,
build)` gives the subtree's controls the identity `id`, which a subtree
mounted again under the same `id` keeps, as a list's row does. Prefer `ggui.Remount` when the old subtree
can be disposed as soon as the key changes.

The keyboard key type is `KeyboardKey`; constants such as `KeyEnter` and the
`KeyEvent.Key` field retain their names. Widget `.Key(id)` setters assign
input identity and are distinct from the `Remount` control-flow block.

## Keyed lists

`Each(items, row)` reuses rows by position and permits duplicate values.
`EachKeyed(items, key, row)` preserves row identity across reordering:

```go
widget.EachKeyed(todos, func(t Todo) int { return t.ID },
    func(b ggui.Build, key int, item ggui.Source[Todo]) ggui.Widget {
        return widget.TextOf(ggui.Map(item, func(t Todo) string { return t.Title }))
    },
).Else(func() ggui.Widget { return widget.Text("No items") })
```

`EachKeyed` takes a `ggui.Source[[]T]`, a key function and a row builder.
The builder runs once per mounted key. Its `item` source follows replacements
with the same key. Duplicate keys panic. `Each` passes an index and an
`EachItem[T]` with reactive `Value` and `Index` instead.

For a large collection use `widget.VirtualList(src, keyFn, row)` with the same
builder signature inside `widget.Scroll`. Set a positive `ItemExtent(40)` for
fixed rows or `EstimatedExtent(40)` for measured rows before mounting.
`Retain(n)` bounds offscreen instances. Eviction discards local row state.
Use `EachKeyed` for `Transition` or `StickyHeaders`.

## Resources and await blocks

`Resource(input, load, options...)` tracks input on the UI goroutine and runs
`load(context.Context, input)` on a worker. Create it in app setup or a mounted
component. Copy mutable input references before returning them from `input`.

```go
users := ggui.Resource(
    func(r ggui.Read) string { return r.Get(query) },
    func(ctx context.Context, q string) ([]User, error) {
        return api.SearchUsers(ctx, q)
    },
)

view := ggui.Await(users).
    Pending(func() ggui.Widget { return widget.Text("Searching…") }).
    Then(func(value ggui.Readable[[]User]) ggui.Widget {
        return widget.EachKeyed(value, userID, userRow)
    }).
    Catch(func(err ggui.Readable[error]) ggui.Widget {
        return widget.Textf("Search failed: %v", err)
    })
```

Input changes cancel the prior context. Request IDs and disposal checks
prevent old completions from committing, even when a worker ignores
cancellation. `Reload()` retries with the current input. `ResourceEqual(fn)`
customizes input equality; `nil` restarts on every input notification.
Resources execute independently of consumers; multiple `Await` blocks share
one task. Unmounting a consumer does not cancel a resource owned elsewhere.

A search that runs as the user types should wait for the typing to pause.
`Debounced(r, d)` follows `r` late: it takes the first value at once, and
afterwards a value only once `r` has held it unchanged for `d`. Feed it to
the resource, and the search runs once per pause and is cancelled when the
query changes again:

```go
q := ggui.Debounced(query, 250*time.Millisecond)
res := ggui.Resource(func(r ggui.Read) string { return r.Get(q) }, search)
searching := ggui.Derived(func(r ggui.Read) bool {
    return q.Pending() || r.Get(res).Status == ggui.Pending
})
```

`q` keeps the equality of a `State`: typing that settles on the text it
started from, as `a`, `ab`, `a` does, leaves `q` unchanged, and no second
search runs for text already searched. So a "searching…" indicator shown
from the first keystroke must not wait for a new result alone, which in that
case never comes. `q.Pending()` is true from the change in `query` until the
wait ends, whether or not `q` then changes; `searching` above reads both, and
when the wait does start a search, the resource is pending in the same frame,
so the indicator never flickers off in between.

Like `Resource`, `Debounced` needs an owner with a frame loop (app setup or
a mounted component) and stops with it. It writes only on the UI goroutine,
and measures `d` by the clock `ClockTime` reads, so a test steps it with
`Probe.Advance`:

```go
p.Set(query, "abc")
p.Frame()
p.Advance(250 * time.Millisecond) // q is now "abc"
```

`Await` accepts any `Readable[AsyncState[T]]`. A snapshot has `RequestID`,
`Status` (`Pending`, `Ready`, `Failed`), `Value`, and `Err`. Zero values are
valid successful results. Internally canceled requests do not display errors.
Omitted branches are empty. Within one request and status, the branch and its
reactive value are preserved; a new request creates a new branch even when
its intermediate pending state is not painted. Retaining stale results while
refreshing is not part of this API.

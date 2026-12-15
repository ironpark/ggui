# Architecture

[Root package](root-package.md) · [State and components](../reactivity.md) · [Custom widgets](../rendering.md#custom-widgets) · [Frame execution](window-frame.md)

The app owns the reactive runtime shared by its windows. Each window
measures and paints its own tree, routes input through the regions that
tree registered, and schedules the next frame. A Probe drives the same
operations with its own clock and runtime.

## Who may read and write

A signal carries a value. The callback that receives it determines what
the caller may do with it. [Source](../../internal/reactive/source.go)
is sealed. Both `*StateValue[T]` and `*DerivedValue[T]` are sources.
A `Binding[T]` also accepts writes, so a text field can edit state or a
lens into a model through the same interface.

| Capability | Where it is used | What it supplies |
| --- | --- | --- |
| `Build` | App and component setup | Register an effect, watch one source, attach cleanup or present a bound overlay. |
| `Read` | A calculation or effect | Track dependencies with `r.Get(source)` and resolve inherited settings with `r.Env()`. |
| `UI` | An action | Take a snapshot with `u.Peek`, change state with `u.Set` or `u.Update`, edit a store or start asynchronous work. |
| `Port` | A worker that outlives the callback | Post a function that receives a fresh `UI`. A disposed owner rejects new work and drops pending callbacks. |

[Context dispatch](../../context.go) passes the reactive
[Scope](../../internal/reactive/scope.go) explicitly. It carries the owner,
the computation collecting dependencies and the layout recorder. The
scoped read and write paths need zero goroutine ID (`goid`) lookups to
find these.
A separate check enforces the callback lifetime. A `turnToken` records
its creator's goroutine and expires on return. A copy of the capability
shares the same token. Capture `b.Port()` before starting a worker.

Ambient lookups and callback ownership checks use
[`internal/reactive/goid`](../../internal/reactive/goid). On amd64, arm64,
386, arm and wasm, assembly reads the runtime goroutine pointer. At startup the
package verifies the ID offset against `runtime.Stack` on three goroutines.
On WebAssembly the pointer comes from the `g` global. Once verified,
both `ID()` and `GoroutineID()` read the field directly, so interleaved
goroutines retain distinct IDs without further stack traces.
Unsupported architectures and unrecognized layouts use stack parsing.

The `activeByGID` table binds a scope only while it is active or has an
attachment such as a loop, world or watcher. Once nesting ends and the
last attachment clears, `maybeEvictScope` removes the binding. A bounded
cache of generation numbers holds no pointers to goroutines or scopes.

A [Derived](../../reactivity.go) has no owner. It computes on demand,
tracks the sources read on that run and detaches when its last subscriber
leaves. A later read can establish the dependencies again. A calculation
that reads the environment keeps separate results for separate subtree
environments. Two labels can therefore share a calculation and inherit
different languages.

Lift gives a value a shared evaluator. For example,
[Message](../../i18n/message.go) binds message data to an evaluator made
with `ggui.NewLift`. The evaluator reads the localizer from `r.Env()` at
the point of use. The message can travel between subtrees without carrying
the environment of the code that made it.

## A widget and its placements

[Widget](../../widget.go) is sealed by a token in
[internal/widgetseal](../../internal/widgetseal/). Framework containers
measure through `ggui.MeasureWidget` and paint through `Canvas.Paint`.
These calls let the runtime associate each visit with the right placement.

Applications use [Custom](../../custom.go) for a mounted node and `Leaf`
for a pair of layout and paint callbacks. Placing the same custom widget
twice gives it two mounts. The parent and child slot identify a placement.
An explicit key can identify it across a reorder within that parent.

1. The mount function receives a `Mount`. Allocate local state, register
   handlers and call `m.Slot(child)` for each child. Retain the resulting
   `ChildSlot` on the node.
2. In `Layout`, measure each visible slot under its constraints and place
   it relative to the node. Return the constrained size.
3. In `Paint`, draw on the canvas and call `pc.Child(slot)` to paint the
   child at its measured size and position.

Containers also need per-placement geometry. If a row is reused in a
narrow pane and a wide one, its first child has the same index in both.
A container keeps its first geometry inline and uses a 32-bit hash of the
enclosing path to detect another placement. When the stamp changes, the
container detaches borrowed geometry before reusing its scratch space.
Subsequent measurements use [slot state](../../slot_state.go), keyed by
the full path and owned by the measuring cache. A sibling that skipped
layout can still paint the first placement from the inline fields.

## Two channels of invalidation

A read in layout can affect size, baseline or child placement. The layout
channel records the source and its version. A cache can reuse its result
while constraints, environment and recorded inputs still agree and no
descendant requested layout.

A color read only in paint need not cause another measurement.
`pc.Get(color)` records the dependency with the painted bounds. The
canvas form of `RecordPaintRead` converts local bounds to window space.
The [frame loop](../../loop.go) compares versions and accumulates damage
for the affected placements. A read in both channels still participates
in layout. An unbounded change that could affect semantics or overlays
can require a full repaint.

After a partial pass the loop commits the paint dependency versions.
Otherwise the same write would damage the same region again on the next
frame. See [compositor motion](compositor-motion.md) for work that can
continue between frames.

## Presentation and focus

Each window and probe has an [OverlayHost](../../overlay.go). Its five
layers, from back to front, are popover, sheet, modal, notice and inspector.
Layer order takes precedence over presentation order.

`Dialog`, `AlertDialog`, `Sheet`, `Drawer` and `CommandDialog` describe
overlays. They do not occupy a child slot in the page. Use
`b.Present(open, overlay)` to follow a binding or `u.Present(overlay)`
for a single presentation. The latter returns a dismissal function.
`ui.Toast(title, detail).Show(u)` presents the entry's `Overlay()` in
the notice layer.

Focus traps form a stack. The innermost active trap confines keyboard
navigation. Closing it returns control to the trap below. A timed notice
requests a wake at its FrameClock deadline. Advancing a probe's clock
can expire it without a wall-clock sleep.

## Checking the contracts

[ggui vet](../cli.md#ggui-vet) uses Go syntax and `go/types` to check
callback lifetimes, formatting, placement and fluent calls.
[ggui gen](../cli.md#ggui-gen) emits fluent setters and compile-time
assertions. Its `--check` mode detects drift.

[Probe.Strict()](../../probe.go) checks incremental rendering against a
fresh full layout and paint pass. The comparison covers widget rectangles,
hit regions, accessibility semantics and draw operations. A useful test
places a shared child twice, changes a paint-only input, then changes a
layout input. The reference pass checks both placements after each change.

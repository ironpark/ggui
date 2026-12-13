# Refactoring the ggui root package

**Proposal** · Baseline `9108290` · [Repository layout](../development.md#repository-layout) · [Compositor motion](compositor-motion.md)

The root has 62 implementation files and 47 test files. Start with the two
implementations of compositor updates. A change to which layers survive a
repaint should have one implementation and a direct test for each frame mode.
Then isolate window restoration from platform dependencies and share the
delivery rules for URL and file events.

Keep the public import path, types, method sets and behavior stable. Each
step should be independently reviewable and reversible. Keep behavior fixes
separate. Leave methods on App, Window and Canvas in ggui. A smaller file
count alone does not justify new packages or conversion layers.

## 1. Test and unify compositor updates

The first PR should start with a test-only commit. [Native loop tests](../../ui/native_loop_test.go)
exercise visible behavior, but the root tests do not directly check the
state left by [finishOffloads](../../window_draw.go) and
[finishPartialOffloads](../../damage.go). Run the new tests against both
implementations before extracting a private helper in ggui.

| Effective frame | Previously covered loop IDs | Previously active groups | Offload disabled |
| --- | --- | --- | --- |
| Whole, including a contained pass promoted during settling | Clear, then apply this pass's watches | Replace all | Clear groups and coverage |
| Contained | Update watched IDs only | Drop groups touching the physical rectangle or replaced by ID | Clear groups and coverage |
| Partial | Update watched IDs only | Drop groups touching any repainted rectangle or replaced by ID | Leave state alone |

For each watch, add covered IDs and remove uncovered IDs. A replacement
requires a matching nonzero ID. Keep survivors in order and append new groups.
Convert partial rectangles with `w.canvas.physical(d)`. The presentation buffer
`w.damagePx` is clipped and can be absent when the damage sink is nil.

Test disjoint regions at fractional scale, zero and repeated IDs, promotion
to whole, a nil damage sink and the final empty layer notification. With a
sink, removing the last layer sends one empty update. Subsequent empty frames
send none. Verify a later draw covering an accepted loop forces fallback
without publishing input, semantics or hooks twice.

Share watch updates and in-place filtering while leaving mode selection and
retry timing with the caller. Reuse slice capacity. Keep motion aliases and
Canvas methods in ggui. Consider [internal/render](../../internal/render/)
only for independently testable calculations. No new compositor package is
needed for this change.

## 2. Isolate placement from platform dependencies

[TestPlaced cases](../../window_placement_test.go) already exercise restoration
without a frame. The benefit of extracting `internal/placement` is a checkable
dependency boundary. Move the saved record, display matching, bounds
calculations and JSON storage from [window_placement.go](../../window_placement.go).
Use layout geometry, display IDs and usable areas, limits and a position
support flag. Avoid mirroring all of Config or Screen. Reconsider extraction
if conversion code would duplicate the restoration policy.

Keep App identity, path selection, display discovery, developer overrides,
remote session policy, Window lifecycle and both process-wide warning guards
in ggui. Pass a path to storage and report errors to the caller. Test these
contracts before moving the code.

- With no displays or an invalid saved size, leave Config untouched. With a
  disconnected display or unsupported positioning, restore constrained size
  and maximization only. Otherwise match by display ID and recover unreachable
  positions. Preserve unrelated Config fields.
- Capture `Asked` from the original Config before restoration. On backends
  without positioning, reread and copy saved Position and Screen at tracking
  and save time so a Wayland session preserves earlier X11 coordinates.
  Keep browser persistence disabled and let the remote viewer own its windows.
- Load a fixture from the current format, including optional fields and
  uppercase `X` and `Y` in points. Preserve sibling window keys, tab indentation,
  atomic replacement with mode `0o600` and recovery from corrupt data.
  Warn once per process for storage problems and separately for edited defaults.

Move pure tests with the implementation. Keep app lifecycle and platform
tests at the root. In [imports_test.go](../../imports_test.go), add placement
to the explicit targets of `TestEnginePackagesStayBelowTheUI` and check its
transitive dependencies separately. Forbid ggui, property, internal/reactive,
internal/devstate, internal/platform, platform, ggwd and ggfx, including
platform and driver subpackages. Keep placement outside `enginePackages` and
the Taskfile benchmark list while it has no benchmarks. Verify with
`go test ./internal/placement .` after extraction.

## 3. Share URL and file delivery rules

In [app_openurl.go](../../app_openurl.go), cover both streams with the same
tests before sharing the bounded FIFO and scheduling rules in a private
generic helper. Keep startup, posting work and owner cleanup in ggui.
Defer a separate event package until another consumer needs these semantics.

- Share the lock, subscriber ID sequence and active set. Classify cold-start
  arguments once when startup and the first subscription permit it, in either
  order. Keep independent draining flags and queues capped at 32 entries.
- Drop the oldest entry on overflow and zero removed slots. Copy file batches
  on arrival and for each subscriber.
- Snapshot listeners under the lock, recheck closure, quit and subscription
  before each call, then call outside the lock. Test reentrant unsubscribe,
  closing during delivery and resetting the draining flag after panic.

Run `go test -race -run TestAppOpen .` including the new file delivery cases.

## Reassess after the first PR

Keep partial repaint traversal in ggui and region merging in
[internal/shape](../../internal/shape/region.go). Only split decision and
commit logic if tests can demonstrate the following behavior for a rejected
partial frame. Clear temporary partial state and abort retained changes,
preserve diagnostic counters and keep newly covered IDs for the whole-frame
fallback. Losing those IDs can cause another paint retry. Check overlay
changes, spills and changes during settling in [damage tests](../../damage_test.go).

Before moving diagnostics, assert the actual reported widget or app call site.
Review `freeWriter`, `(*callStack).outside`, `widgetCaller`, `framestats.Own` and
fixed runtime.Callers skips in noteCaller, RepaintRect and canvas clipping.

[TextInput](../../widget/textinput.go) belongs in a separate widget review.
Compare Adopt with the binding effect, pending input and EditingState before
deciding whether caret behavior should converge. Include Korean composition,
same-frame submit and clear, replacement, undo and cancellation.
See [IME architecture](../ime-architecture.md).

## Verification for implementation PRs

- Run `task test` for ordinary and tagged tests and `task test:workspace`
  for all seven modules using this checkout, including inspector, debug and
  remote configurations. Run `task check` for formatting, vet and platform
  lint, reviewing any formatting changes. Build `GOOS=js GOARCH=wasm go build .`.
- Compare `go doc -all .` output for the parent and candidate, checking exported
  signatures and aliases. Run the public-surface tests in `internal/apitest`.
- For rendering PRs, add benchmarks for retained partial and contained frames
  and active offload merging in the test-only commit. Assert the expected
  frame mode in setup. Compare that commit and the refactor on the same
  machine and toolchain. Capture separate outputs and compare with benchstat.

```sh
go test -run '^$' -bench '^BenchmarkWindowDraw' -benchmem -count=10 .
go test -count=1 -run 'NativeLoop|Offload|Partial|Contained|Allocate' . ./ui
```

Use the BenchmarkWindowDraw prefix for the new cases. The existing whole-frame
benchmark uses an unretained screen and no active offloads. At `9108290`
on Apple M5 Ultra, darwin/arm64, Go 1.27.4, it measured 3 allocs/op in all
ten runs. Require no added steady-state allocations in each measured path.
Keep existing zero-allocation assertions such as TestDerivedCanvasesAllocateNothing.
Investigate timing regressions and verify rendered output and diagnostic
attribution before merging.

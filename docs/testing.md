# Testing

[Documentation](README.md) · [Project README](../README.md)

Exercise layout, state, and interaction without opening an application window.

Examples use `ggui` and `ui` imports and application-defined placeholders.
See [example conventions](README.md#start-here) before copying snippets.

## On this page

- [State, layout, and semantic actions](#state-layout-and-semantic-actions)
- [Writes from the wrong goroutine](#writes-from-the-wrong-goroutine)
- [Property tests and replay](#property-tests-and-replay)
- [Local test loop](#local-test-loop)
- [Pixels](#pixels)

`Probe` drives layout and input without opening a window. It uses the app's frame
steps and hit regions, so tests exercise the same interaction routing.

This complete test checks a checkbox by its accessible label:

```go
package example_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
)

func TestCheckbox(t *testing.T) {
	on := ggui.State(false)
	p := ggui.NewProbe(ui.Checkbox(on, "Enable alerts"), ggui.Sz(240, 40))
	defer p.Close()

	p.Tap("Enable alerts")
	if !p.Read(on) {
		t.Fatal("expected alerts to be enabled after tapping the checkbox")
	}
}
```

| API | Use it for |
| --- | --- |
| `NewProbe(widget, size)` | Testing a widget constructed in advance (tightly constrained to `size`; chain `.Loose()` to lay out under `Loose(size)` so intrinsic sizing can be asserted directly). |
| `ProbeBuilder(build, size)` | Testing app-style setup: the root builder runs once; use explicit reactive blocks for updates. |
| `Host` | The surface `Window` and `Probe` share (`Post`, `OnFrame`, `OnKey`, `Shortcut`, `OnDrop`, `Dialogs`, `OnCloseRequest`, `Clipboard`, `Keychain`, `PerformAction`, `Announce`, `Semantics`, `Notify`, `RemoveNotification`, `OnNotification`, `Close`), so the same setup function drives both app and tests. Replace a probe's stand-ins with `SetDialogs`, `SetClipboard`, and `SetKeychain`. |
| `Tap(label)`, `Find(label)`, `FindRole(role, label)` | Locating controls by semantics. |
| `Click`, `Press`, `Move`, `Release`, `Scroll`, `ScrollWith`, `ScrollPixels` | Pointer interaction, wheel scrolling with modifiers (`ScrollWith`), and pixel-delta trackpad scrolling (`ScrollPixels`). `Move` hovers the region under the pointer and the regions it is painted inside, as a window does. |
| `SetSystemDark`, `SetReducedMotion`, `SetHighContrast`, `SetAccentColor` | Overriding reactive system preferences (`SystemDark`, `SystemReducedMotion`, `SystemHighContrast`, `SystemAccentColor`) on this probe alone, isolated across parallel tests. |
| `Key("cmd+v")`, `Type`, `Text` | Shortcuts, written as `ParseChord` reads them so `cmd` is ⌘ on macOS and Ctrl elsewhere; other key events; text entry. |
| `p.Read(src)`, `p.Set(dst, value)`, `p.Do(action)` | Inspect and change state on the probe’s UI turn. |
| `p.Strict()` | Compare incremental frames with a full layout and paint pass and fail on unexpected diagnostics. |
| `Advance(duration)` | Advancing this probe's clock for animation. |
| `Settle(limit)` | Advancing the clock a frame at a time until every `Ease`, `Motion`, `Tween` and `Spring` has arrived and no layout or posted work is waiting: `p.Move(at); p.Settle(time.Second)` shows a hover eased in. It reports `false` when something still moves after `limit` of the probe's time, as a look that loops does. |
| `WaitFor(cond, timeout)` | Running frames until `cond` holds, for work a goroutine hands back with `Post` (`u.Async`, `ggui.Resource`); `false` once `timeout` has passed by the wall clock. |
| `SetIME(fn)` | Giving the text inputs the test builds a fake input method, which composes and commits through the `IMEHandler` it is handed. |

> [!IMPORTANT]
> Each probe has its own reactive runtime, animations, clock and
> environment, so probe tests may call `t.Parallel`: one probe's frames never
> run another's effects, and `Advance` moves only its own time. Use `p.SetEnv(env)` for a probe’s
> environment and `theme.Provide` for a theme inside its tree. A subtest runs on a goroutine of its own, so a setting
> its probes need is made in the subtest. Keep each parallel test to its
> own signals, and call `Close`, usually with `defer`.
>
> Three settings remain process-wide, and tests that change them must not be
> parallel: `RegisterInspector`, `SetAccessibilityDetail` (which says whether an
> assistive technology is reading), and `widget.SetImageCacheLimit`.

## State, layout, and semantic actions

Call `Setup` before the first frame to register owned effects or theme bindings.
Use `Frame()` after changing state directly, or `Resize(size)` followed by
`Frame()` to test another viewport. Input helpers already drive frames.
`Flush()` settles reactive work and layout without painting; use `Frame()`
when you need fresh hit regions or semantics.

`Find` and `Tap` match a label whole, and take the first region painted
with it: two controls named alike, a sidebar row and a header button both
called "Settings", are told apart with `FindRole`, or by position among
`FindAll(role)`.

A result that arrives from another goroutine is waited for with `WaitFor`
rather than a loop of the test's own, and an animation with `Settle`:

```go
p.Tap("Save")
if !p.WaitFor(func() bool { return !p.Read(m.Saving) }, 2*time.Second) {
    t.Fatal("the save never finished")
}
p.Move(row.Center())
p.Settle(time.Second) // the row's hover has eased in
```

`Probe.Semantics()` runs a frame and returns its semantic snapshot. `FindAll(role)` finds all
controls with a role. To exercise the same action path as an accessibility client:

```go
node, ok := p.Semantics().Find(ggui.RoleCheckbox, "Enable alerts")
if !ok {
    t.Fatal("checkbox is missing from the semantic tree")
}
p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionPress})
```

A `WindowProbe` drives a real window's frames, damage and all, and reads
the platform's events as a window does: `Wheel` turns a wheel by notches,
`Trackpad` scrolls by pixels, and `TrackpadGesture` scrolls in a phase of a
trackpad's gesture, which stays with the view that took it.

`PerformAction` queues the action and runs a frame. Test the resulting binding or
semantic state.

## Writes from the wrong goroutine

Run an app's tests with `-tags ggui_debug` as well:

```sh
go test -tags ggui_debug ./...
```

A `Build`, `Read` or `UI` expires when its callback returns. Using one on
another goroutine panics even while the callback is running. Give a worker
`port := p.Port()` and post `port.Post(ggui.SetTo(m.Results, rows))`.
In the app use `b.Port()`, `u.Async` or `ggui.Resource`.

Debug builds also check the goroutine for reactive operations. Each
probe's frames mark its own reactive runtime, and the base runtime of the
goroutine that made the probe, with the goroutine running them. A signal
belongs to the runtime it was made in: its owner's, or with none its
goroutine's base, as state a test makes before building its probe does. An
access is reported only when that runtime's frames run on another goroutine.
So:

- Parallel tests, each with its own probe, never trip each other.
- A test may make and set state before its probe's first frame, and between
  frames, on its own goroutine.
- Work posted from a worker runs on the frame's goroutine and passes; state
  a worker makes for itself and hands over through `Post` is the worker's,
  and is not checked.
- Closing a probe ends the check of its runtime, and the next probe's first
  frame starts it again on the goroutine that runs that probe.

The release build carries none of this.

## Property tests and replay

Use `homun.Check` to run generated cases under `go test` and `homun.Fuzz`
to exercise the same property with Go fuzzing. For lifecycle tests,
`stateful.Run` compares each action against a reference model. Pass
`stateful.Property(cfg)` to `homun.Fuzz` to reuse the model.

Write each action as a `stateful.Rule`. Use `StaticRule` when the arguments
are independent of the model and `NoArgRule` when there are none.
`call` performs the action on the probe and returns what it saw.
`step` applies the action to the model and checks the result.
Put preconditions in `RuleOpts.Pre` or `WithNoArgPre`,
so a step that shrinking has left pointing at a deleted row is skipped
instead of rewritten into another action. Each rule is reported by name,
`Space(0) -> ok`, in a failure and, under `HOMUN_STATS=1`, in the count
of checks that ran it.

`stateful.RunParallel` checks whether concurrent calls admit a sequential
ordering consistent with their results and the final snapshot. Keep probe
frames on the UI goroutine while workers call `Port.Post`. The same rules
serve both runners; a result whose effect a worker cannot tell, such as a
post whose owner unmounted before it drained, implements
`IsIndeterminate() bool` and the final snapshot decides it.

For timer and cancellation tests, call `homun.SyncTest(t, ...)` inside the
property. Each case runs in a `testing/synctest` bubble of its own, so
timers advance on virtual time while Homun's shrinker stays on the real
clock, and a goroutine left blocked fails as a deadlock that shrinks like
any other failure. Use `synctest.Wait()` to let workers settle before
checking results.

When a slow, obvious implementation exists, such as a linear search beside
an index, `homun.CheckDiff` draws inputs and compares the two, failing on
the smallest input where their values or errors differ.

Enable `Probe.Strict()` to compare incremental frames with a full layout
and paint pass and catch unexpected diagnostics. Use `p.AssertCleanClose(t)`
to check for live computations and diagnostics at teardown.

To reproduce a failure, copy the token from Homun's output and run the
matching test in its package. For example, from the repository root run

```sh
HOMUN_REPLAY='<token>' go test -count=1 -run '^TestReactiveLifecycleStateful$' ./internal/reactive
```

Use `t.Target(score)` or `t.TargetNamed("live_roots", score)` to guide
Homun toward larger scores. Only pass finite values. In stateful tests,
`stateful.Config.AfterStep` observes the initial state and each executed
step. Homun keeps the highest score per target in each case.

Set `HOMUN_STATS=1` with `go test -v` to see coverage and target statistics.
Use `HOMUN_NO_TARGET=1` to disable guided search while still recording scores.
To keep a failure as a regression case, run the failing `Check` or `Fuzz`
test once with `HOMUN_SAVE_CORPUS=1`: Homun replays the shrunk case to
confirm it, then writes it to the package's `testdata/homun/`. CI sets
`HOMUN_CORPUS_STRICT=1` to validate committed `testdata/homun/*.replay`
files.

### Preserve the choice schema of saved cases

A replay token records the choices a property made. Splitting a stateful
rule, reordering rules, or changing the order or range of draws can make an
existing token replay a different sequence or fail strict validation.
Keep the original rules and generators intact. To exercise a rare action
more often, raise `homun.WithChecks`. If the new behavior needs different
choices, give it a separate test function with its own property.

For example, commit `85fbb8bb` kept row-gap drags in `CrossDrag` and raised
`TestSelectionAreaStatefulHomun` from 80 to 160 checks. This kept both
saved regressions replayable while covering `sa_row_gap_drag`. Verify the
committed cases before submitting a change with

```sh
HOMUN_CORPUS_STRICT=1 go test -count=1 ./widget ./ui
```

### Explore and reproduce failures

With the Homun v0.18.0 CLI, adaptive exploration uses UCB1 to allocate
rounds across default, swarm and coverage-guided runs. Keep the report
and reusable coverage seeds outside the checkout. The `-frontier-dir`
flag sets `HOMUN_FRONTIER_DIR` for the tests and leaves the regression
corpus in `testdata/homun` alone.

```sh
go install github.com/ironpark/homun/cmd/homun@v0.18.0
out="$(mktemp -d)"
homun explore -mode=adaptive -rounds=4 -p=2 -out="$out" \
  -frontier-dir="$HOME/.cache/ggui/frontier" ./internal/reactive ./bvh ./region
homun ui -explore="$out/report.json"
```

Use the matching package, test and token from a finding to export a Go
test skeleton. For stateful tests, implement the listed steps and assert
the invariant before committing the test.

```sh
homun replay -emit-go=TestRepro -pkg=./internal/reactive -run='^TestReactiveLifecycleStateful$' '<token>'
```

For scheduling tests, `-inject=sched` instruments synchronization points.
Add `-inject-cover` for edge coverage and comparison feedback (CmpLog).
Run the native race detector too. For disk crash regressions, instrument
the package that performs the writes.

```sh
HOMUN_COVERAGE_GUIDED=1 homun test -inject=sched -inject-cover -- -count=1 -run 'SchedHomun$' ./internal/reactive
go test -race -count=1 ./internal/reactive
homun test -inject=os -- -count=1 ./internal/robustio ./internal/placement
```

## Local test loop

Run `testimpact run` once on a clean checkout to build a local index,
then repeat it after edits to run affected tests. Without a usable index
on a dirty checkout, it runs the full suite. Use ggstaxx/tools v0.7.0
from the module root, changing to `cmd/ggui` for CLI changes.

```sh
go install github.com/ggstaxx/tools/cmd/testimpact@v0.7.0 github.com/ggstaxx/tools/cmd/testfast@v0.7.0
testimpact run
testfast -failed -subtests
testfast -failed
testimpact check-config -audit -strict
```

The subtest run helps diagnose recorded failures. Rerun whole tests
with `testfast -failed` to clear resolved failures. The strict audit
flags high-confidence gaps in declared dependencies and process effects.

## Pixels

A probe on its own paints with no renderer, so a test cannot read what it
drew. The `dev/uitest` package (`github.com/ironpark/ggui/dev/uitest`) gives
a package's tests a frame of the renderer with no window: a headless OpenGL
context on macOS, a surfaceless EGL one on Linux. `Render` then paints a
probe's frame and reads it back.

```go
func TestMain(m *testing.M) { uitest.Main(m) }

func TestTheBadgeIsRed(t *testing.T) {
	p := ggui.NewProbe(badge(), ggui.Sz(80, 24))
	defer p.Close()
	img := uitest.Render(p, ggui.Sz(80, 24), 2) // 160×48 device pixels
	_ = img.RGBAAt(80, 24)
}
```

Every test under `uitest.Main` runs in that one frame on the main thread, so
none of them calls `t.Parallel`. `RenderWindow` reads a `WindowProbe`'s
screen the same way. Pixels can differ slightly between GPUs: compare with a
tolerance. For whole catalogs of charts and controls, see the
[chart](charts.md#complete-reference-catalog-and-visual-validation) and
[control](carousel-and-otp.md#examples-and-validation) render catalogs.

### Random scenes

`TestRandomScenesShowWhatPaintingThemWholeDoes` in `internal/pixeltest` makes
windows at random and changes them at random: signals written, the pointer
moved, scrolls turned, or nothing done for a frame. Each window runs twice, once
painting only what changed and once painting every frame whole, and the two must
show the same at every frame. Run it over more seeds after a change to how
frames are skipped or painted in part:

```bash
GGUI_SCENES=1000-1999 go test -count=1 -run TestRandomScenes ./internal/pixeltest
```

`GGUI_SCENES` takes a seed, a range, or several of either with commas between; a
thousand take a minute or two. Without it the test runs about thirty fixed seeds
in a few seconds, the same every time. A failure prints its seed and the command
that replays it. Up to 60 pixels may differ, and any by two levels of 255: an
edge drawn into part of the screen may round otherwise than drawn into all of it.

A seed that shows a bug joins `sceneSeeds` with the fix. One that differs for a
reason not yet mended is listed in `knownScenes` with that reason.

See the [counter tests](../examples/counter/main_test.go) for a full app
example, the [todo tests](../examples/todo/main_test.go) for keyed rows and a
dialog, and the [settings tests](../examples/settings/main_test.go) for
waiting on work posted from a worker.

# Development

[Documentation](README.md) · [Project README](../README.md)

Run these commands from the repository root with Go 1.27+.
[Task](https://taskfile.dev) v3 provides shortcuts for the repository workflows.
On macOS, install it with `brew install go-task`.

With [Nix](https://nixos.org), `nix develop` gives a shell with Go, Task,
`staticcheck`, `benchstat`, node and `wasm-opt`, and on Linux with the
libraries a ggui app opens at run time. `nix build` builds the ggui command
into `result/bin`, without cgo.

With Go and Nix installed, run `git config --local core.hooksPath .githooks`
once per clone to enable the pre-commit hook. When you stage changes to
Go files, `go.mod` or `go.sum` under `cmd/ggui`, or to `flake.nix`, the hook
runs `go mod vendor` on a temporary copy of the staged command. If the hash
differs, copy the printed `vendorHash` into `flake.nix`, stage that change
and retry the commit.

## On this page

- [Build and check](#build-and-check)
- [Run native examples](#run-native-examples)
  - [The dev viewer](#the-dev-viewer)
- [Run in a browser](#run-in-a-browser)
- [Visual checks](#visual-checks)
- [Repository layout](#repository-layout)
- [Release the ggui command](#release-the-ggui-command)

## Build and check

| Command | Purpose |
| --- | --- |
| `task` or `task all` | Format, vet, and test all packages. Formatting may modify Go sources. |
| `task build` | Build all packages. |
| `task test` | Run `go test ./...` and each nested module's tests. |
| `task test:workspace` | Run all tests across all 7 modules against this checkout using a temporary `go.work`, mirroring CI without touching any local `go.work`. |
| `task vet` | Run `go vet ./...`. |
| `task lint` | Run `staticcheck` once per platform, since code one platform does not compile looks unused on it. |
| `task check` | Format, vet for this system, Windows and Linux, and lint: what CI most often fails a push for, without running the tests. |
| `task hooks` | Install a git `pre-push` hook that runs `task check`; `git push --no-verify` skips it once. |
| `task fuzz FUZZTIME=1m` | Run every fuzz target for `FUZZTIME` each, 10s by default. |
| `task fmt` | Format Go sources. |
| `task tidy` | Update module dependency metadata. |
| `task bench COUNT=6` | Run package benchmarks repeatedly for comparison. |
| `task bench:save NAME=base` | Save the engine packages' benchmarks (reactivity, grapheme segmentation, fonts, text layout, motion, virtual lists, repaint regions, geometry, the image cache, layer images, Markdown parsing) to `.bench/NAME.txt`. `PKGS`, `BENCH` and `COUNT` narrow or widen the run. |
| `task bench:compare REF=main` | Run the same benchmarks now and compare them by `benchstat` with a baseline: `.bench/BASE.txt`, or `REF` measured in a temporary worktree of that commit. |
| `task clean` | Clean Go artifacts and remove `bin/`, including app bundles. |

Override the Go executable with `task build GO=/path/to/go` when needed.
To enable reactive-thread diagnostics (see
[Testing](testing.md#writes-from-the-wrong-goroutine)) and source locations for
runtime errors:

```sh
go test -tags ggui_debug ./...
go run -tags ggui_debug ./examples/counter
```

The [widget inspector](inspector.md) is behind its own tag, so that a
release binary carries none of it:

```sh
go run -tags ggui_inspector ./examples/gallery
```

`task test`, `task build` and `task vet` each run both configurations, and
the `task run-*` and `task serve` loops set the tag. `task bundle` does not.

`go.work` is not committed, so in a fresh clone `go env GOWORK` is empty. In
that mode `task test` runs `go test -C <module> ./...` for each nested module
(`examples/sqlite`, `fonts/notoemoji`, `icons/*`, `cmd/ggui`) against the
published `ggui` version pinned in that submodule's `go.mod`. CI initializes a
workspace over all 7 modules so they build and test against the current
checkout instead. Run `task test:workspace` locally to mirror CI's multi-module
checkout test with a temporary `GOWORK` file, without creating or overwriting
your own `go.work`.

See [Testing](testing.md) for `Probe`, and [Rendering](rendering.md#frame-lifecycle)
for diagnosing effects that fail to settle.

### Continuous integration

`.github/workflows/ci.yml` runs on pushes to `main`, pull requests,
nightly `schedule`, manual `workflow_dispatch`, and `workflow_call` (from
release workflows when a tagged commit has no passing CI run yet). `paths-ignore`
skips Markdown-only edits and `assets/demos/**` recordings, and a `changes` job
filters library versus command and packaging jobs. On nightly `schedule`, if
`HEAD` already has a passing CI run, only **fuzz** executes. When only library
code changes, **command** runs only `./cmd/ggui` integration tests against the
checkout and **race** skips `cmd/ggui` race tests; CI/tooling changes, manual
runs, and `workflow_call` runs enable the full non-fuzz test matrix.

- **test**, on Linux, macOS, and Windows: builds a `go.work` workspace over
  `.`, `examples/sqlite`, `fonts/notoemoji`, `icons/*`, and `cmd/ggui`,
  runs `go test` across `./...`, `examples/sqlite`,
  `fonts/notoemoji`, and `icons/*`, and re-runs tests with `-tags ggui_inspector`,
  `-tags ggui_debug`, and `-tags ggwd_remote` (including building
  `examples/counter` with `ggwd_remote,ggui_inspector,ggui_debug`).
- **command**, on Linux, macOS, and Windows: tests `cmd/ggui`
  against the checkout in a workspace (including building the app `ggui init`
  writes); when `cmd/ggui/**` changes (or on full runs), also runs all
  `./cmd/ggui/...` packages, re-tests the watcher with `GGUI_WATCH=poll` and
  `CGO_ENABLED=0`, and checks standalone `GOWORK=off` builds/vet/test compilation.
- **race**, on Ubuntu (`ubuntu-latest`): runs `go test -race` for the library
  (`./...`), and for `cmd/ggui` when `cmd/ggui/**` changed (or on full runs).
- **remote**, on Linux, macOS, and Windows: runs `cmd/ggviewer`'s
  `TestEndToEnd` (`GGUI_E2E=1`) against `examples/counter` with the remote
  backend end to end on the runner's window system and GPU — attaching and
  showing the first frame, taking input, overlaying build errors, resizing,
  restarting into the same window, and rendering while hidden or minimized.
  The [wdfx](wdfx.md) background test also checks pixel readback while a
  window is hidden or minimized, including a second run with OpenGL on macOS.
  Linux runs under Xvfb with openbox and Mesa's software OpenGL, Windows runs
  on DirectX WARP, and the captured window images are kept as job artifacts.
- **linux-package**, on Ubuntu: builds `.tar.gz`, `.deb`, and `.rpm` packages
  for a freshly initialized app, installs and runs the `.deb` under Xvfb
  (verifying `StartupWMClass`), and installs the `.rpm` in a Fedora container
  to check shared library resolution.
- **sign-linux**, **sign-windows**, and **verify-signed-on-linux**: build
  `cmd/ggui` with cgo on Linux (both GCC and `zig cc`) and cross-build the
  Windows binary with `zig cc` and `-tags ggui_rcodesign`, sign a macOS `.app`
  with a throwaway self-signed certificate on Linux and Windows via
  `rcodesign`, and verify the Linux-signed bundles on macOS with Apple's
  `codesign`.
- **wasm**, on Ubuntu: builds everything for `js/wasm` and runs the packages
  that do not start ggfx under Node (`internal/reactive/goid`,
  `internal/reactive`, `internal/grapheme`, `internal/textedit`, `internal/a11y`, `inspect`, and `platform`).
- **lint**, on Ubuntu across `linux/amd64`, `darwin/arm64`, `windows/amd64`,
  and `windows/arm64`: checks `gofmt`, `go vet` (with `-unsafeptr=false` for
  the Windows accessibility bridge), `staticcheck` across all modules, and a
  `linux/riscv64` cross-build. The native Linux leg also runs `ggui vet`
  on the root and SQLite example and `ggui gen --check` on the root with
  `GOWORK=off`.
- **fuzz** runs five core targets for 10 seconds each on pull requests.
  Scheduled and manual runs fuzz every target for 30 seconds each. A
  failing input lands in the package's `testdata/fuzz` so committing it with
  the fix keeps it as a regression test.

A test that presses a shortcut should use `Probe.Key("cmd+k")` rather
than a `Mods` literal: `cmd` is ⌘ on macOS and Ctrl elsewhere, and the
Linux and Windows jobs press Ctrl.

## Run native examples

```sh
go run ./examples/counter
go run ./examples/todo
go run ./examples/gallery
go run ./examples/charts
go run ./examples/controls
go run ./examples/settings
go run ./examples/router
go run ./examples/custom
```

The [ggui command](cli.md) in [cmd/ggui](../cmd/ggui) runs any of them
with live rebuilds, restarting the app on every change:

```sh
go build -C cmd/ggui -o ../../bin/ggui .
bin/ggui dev ./examples/gallery
bin/ggui dev --web ./examples/gallery
```

It is a module of its own, so it is built from its directory and run from
here; the Task entries below do the same.

### The dev viewer

On macOS, Linux and Windows `ggui dev` shows the app in
[`cmd/ggviewer`](../cmd/ggviewer/),
a long-lived process that owns the OS window, rather than in a window of
the app's own. The app is an ordinary native build with the `ggwd_remote`
tag, started with `GGWD_REMOTE_SOCKET` naming the viewer's unix socket.
Under that tag and variable ggwd opens no window and ggfx no GPU device:
ggfx's remote driver records the frame's driver calls, images, shaders,
draws and presents, as a command stream, which goes to the viewer in
batches through shared memory, and `ggfx/remote`'s Replayer runs them
against the viewer's own device into its window. Input, the window's
size and scale and the system's appearance come back over the socket,
in the protocol of `ggwd/remote`. The viewer acknowledges each batch
once replayed, which paces the app to what is shown.

The transport is a unix socket everywhere, Windows' included (Windows 10
1803 and later). On macOS and Linux the shared memory's descriptor goes
over the socket with `SCM_RIGHTS`: a memfd on Linux, an unlinked
temporary file on macOS. Windows passes no handles over a unix socket,
so there it is a file mapping with a random name in the session's
`Local` namespace, which the viewer opens by name; either way it goes
with the last process that holds it. The replay is checked against a
native draw, pixel for pixel, on Metal, Direct3D 11 and 12, and OpenGL
(ggfx's `internal/rendertest`).

What differs by system is what the window system gives a process without
a window: X11's clipboard belongs to a window, so on Linux the app's
clipboard goes through the viewer's (`ClipboardRequest` and
`SetClipboard` in `ggwd/remote`); Windows lets only the process the user
works in bring a window to the front, so its viewer allows the app's
process to with each click and key press, for the app's dialogs; and
macOS turns the app into an accessory application while a dialog is up
(`platform/remote_darwin.go`).

The point is a restart that keeps the window: a code change rebuilds and
restarts only the app, while the window stays where it was, keeps the
last frame until the new app's first, and shows the build's state and
errors itself. Replaying driver calls rather than pixels keeps the
traffic small and the app's rendering the same code a release build
runs, down to the shaders; the price is that the viewer must speak the
app's ggfx and ggwd exactly, which is why `ggui dev` builds it from the
project's own module graph. What the app gives up in the viewer — one
window, native context menus, and the accessibility tree — is listed in
[the ggui command](cli.md#the-window-remote-display).

On macOS, the following commands build and launch application bundles:

```sh
task run
task run-todo
task run-gallery
task bundle EXAMPLE=gallery
```

`task bundle` accepts `counter`, `todo`, `workspace`, `gallery`, `create` or
`router` and builds `bin/ggui-<example>.app` with `ggui build --target macos`,
which reads the bundle's name and identifier from the example's
`ggui.toml`. The run tasks launch it with `open -n`, so each invocation
starts a new instance. These local builds are signed ad hoc, not with a
Developer ID, and are not notarized. Other platforms use the `go run`
commands above; chart and control examples also run directly on macOS.

## Run in a browser

```sh
task serve-gallery
task serve EXAMPLE=todo PORT=3001
```

`task serve` runs `ggui dev --web`, which builds the example for `js/wasm`
and serves a loading page. Open `http://localhost:3000` for
`serve-gallery`, or the port you selected. The Task entry accepts the same
examples as `task bundle`.

The server rebuilds when the example's code changes, and an open page
reloads itself onto each build; a build that fails is shown over the page,
which keeps running the build before it. Each rebuild skips Binaryen's
`wasm-opt`, which takes seconds for 2% of the binary; pass `WASM_OPT=-O2`
to run it. `ggui build --target web` runs it by default.

ggui runs `go` from `PATH`, even when the Task launcher uses
`GO=/path/to/go`, so put the intended toolchain on `PATH`. This is a
development server, bound to localhost; stop it when finished.

## Visual checks

The [chart catalog](charts.md#complete-reference-catalog-and-visual-validation)
and [carousel/OTP catalog](carousel-and-otp.md#examples-and-validation) document
GPU render commands and their expected output. These complement headless tests,
which validate behavior but do not draw GPU pixels. Treat benchmark figures in
those guides as historical measurements; rerun them on your target hardware.

## Repository layout

See [root package boundaries](design/root-package.md) for the design and regression checks.

| Area | Source |
| --- | --- |
| Application, windows, and desktop | [app.go](../app.go), [loop.go](../loop.go), [window.go](../window.go), [window_config.go](../window_config.go) (`Config` and `WindowState`), [window_draw.go](../window_draw.go) (a window's frame), [screen.go](../screen.go), [window_placement.go](../window_placement.go), [menu.go](../menu.go), [notify.go](../notify.go), [appid.go](../appid.go) |
| Reactivity and component ownership | [reactivity.go](../reactivity.go), [internal/reactive/](../internal/reactive/) (`signal.go`, `derived.go`, `owner.go`, `scheduler.go`, `lens.go`, `store.go`, `keep.go`, `scope.go`), [widget.go](../widget.go), [interactive.go](../interactive.go) (`Interactive`, `Control` and `FocusRef`), [widget/each.go](../widget/each.go) (`Each` and `EachKeyed`), [widget/internal/virtual/](../widget/internal/virtual/) (which rows a virtual list lays out, and where) |
| Layout, geometry, and drawing | [boundary.go](../boundary.go) (`LayoutBoundary`), [widget/layout.go](../widget/layout.go) (boxes, rows, stacks, grids and `Responsive`), [widget/scroll.go](../widget/scroll.go), [widget/scroll_physics.go](../widget/scroll_physics.go) (`Overscroll` and the scroll physics), [widget/scroll_controller.go](../widget/scroll_controller.go), [widget/sticky.go](../widget/sticky.go), [widget/each_sticky.go](../widget/each_sticky.go), [canvas.go](../canvas.go) (the frame state, clips and hit-region registration), [canvas_retain.go](../canvas_retain.go) (retained values), [canvas_input.go](../canvas_input.go) (the input handlers a frame painted), [paint.go](../paint.go) (shapes and layers), [paint_path.go](../paint_path.go) (paths), [paint_gradient.go](../paint_gradient.go) (gradients), [texture.go](../texture.go), [damage.go](../damage.go) (partial-frame repaint tracking), [layout/](../layout/) (box layout, rectangles, and affine transforms), [internal/shape/](../internal/shape/) (path outlines and repaint-region merging), [internal/xutil/](../internal/xutil/) (the small generic helpers the packages share), [internal/render/](../internal/render/) (the shaders behind the Canvas, and the layer images it lends) |
| Unstyled widgets | [widget/](../widget/): layout, text, scrolling, lists, popups, transitions, compositing, pointer and drag and drop, the text input, images and Reveal, written on ggui's public API and the internal packages and importing nothing of `ui`, its theme, icons or fonts |
| UI controls, themes, icons, and fonts | [ui/](../ui/) (themed components, built on `ggui` and `widget`), [ui/theme/](../ui/theme/) (palettes, style presets, and color modes), [ui/icons/](../ui/icons/) (bundled icons and semantic roles), [icons/](../icons/) (standalone full icon modules), [fonts/](../fonts/) (optional font packages), [ui/chart/](../ui/chart/) (native charts), [ui/chat/](../ui/chat/) (attachments, bubbles, messages, transcript scroller, questionnaires, and execution traces), [ui/internal/controlkit/](../ui/internal/controlkit/) (the look and input helpers `ui`, `ui/chart` and `ui/chat` share), [ui/internal/markdown/](../ui/internal/markdown/) (the Markdown parser `ui.Markdown` renders), [ui/internal/hangul/](../ui/internal/hangul/) (Hangul syllable and chosung search helpers) |
| Text editing and fonts | [widget/textinput.go](../widget/textinput.go) (with [textinput_paint.go](../widget/textinput_paint.go), [textinput_input.go](../widget/textinput_input.go), [textinput_ime.go](../widget/textinput_ime.go), [textinput_a11y.go](../widget/textinput_a11y.go)), [font.go](../font.go), [widget/text.go](../widget/text.go) and [widget/richtext.go](../widget/richtext.go), [internal/grapheme/](../internal/grapheme/) (UAX #29 grapheme cluster boundaries and runs), [internal/fontsys/](../internal/fontsys/) (fonts, fallback chains and emoji), [internal/textlayout/](../internal/textlayout/) (measuring and wrapping), [internal/paragraph/](../internal/paragraph/) (bidi lines, styled paragraphs and CPU rendering), [internal/textedit/](../internal/textedit/) (the buffer, selection, undo, click selection and case-blind find), [widget/internal/editlayout/](../widget/internal/editlayout/) (TextInput's wrap and bidi lines, cached by hard line), [ime.go](../ime.go) (`IME`, `NewIME`, `SetIME`: the IME session a text widget is given), [internal/platform/ime/](../internal/platform/ime/) (the platform IME) |
| Input and shortcuts | [input.go](../input.go), [hitregion.go](../hitregion.go), [focus.go](../focus.go), [touch.go](../touch.go), [ime.go](../ime.go), [input_routing.go](../input_routing.go), [widget/interact.go](../widget/interact.go) (`Pointer`, `Tap` and `Focus`), [drag.go](../drag.go) (the drag session: a drag inside the app, and files dropped from the desktop), [widget/dragdrop.go](../widget/dragdrop.go) (`DragSource`, `DropZone` and `Reorderable`), [keys.go](../keys.go) (keys, chords and the shortcuts taken before and after the focused widget), [internal/kinetics/](../internal/kinetics/) (a touch's pan, velocity and fling) |
| Optional app packages | [router/](../router/) (page and layout routing), [i18n/](../i18n/) (application localization) |
| Shipping and distribution | [ship/installer/](../ship/installer/) (Go-authored Windows and macOS installers), [ship/updater/](../ship/updater/) (Sparkle 2-compatible auto-updater and UI) |
| Developer and recording tools | [dev/record/](../dev/record/) (scripted offscreen GIF and PNG recording), [dev/uitest/](../dev/uitest/) (offscreen GPU pixel rendering for tests) |
| Platform services | [platform/](../platform/) (file and message dialogs, clipboard, `OpenURL`, `Reveal`, `ClaimInstance`, `SystemLanguages`, `SetOpenAtLogin`/`OpenAtLogin`, and `BundleID`) |
| Accessibility and semantics | [internal/a11y/](../internal/a11y/) (the vocabulary), [internal/platform/a11ybridge/](../internal/platform/a11ybridge/) (the platform bridges), [semantics.go](../semantics.go) |
| Styling and animation | [environment.go](../environment.go) (styles), [anim.go](../anim.go) (easing curves and the animator), [timeline.go](../timeline.go) (`Timeline`), [widget/transition.go](../widget/transition.go), [paint_effects.go](../paint_effects.go) (the Canvas's blurs, shadows, edge fades and transforms), [widget/composite.go](../widget/composite.go) (`Opacity`, `Blur`, `BackdropBlur`, `Transform` and `ClipPath` on them), [internal/kinetics/](../internal/kinetics/) (easing curves, springs, and scroll and touch physics) — see [Styling and themes](styling.md) |
| Overlays and images | [widget/popup.go](../widget/popup.go) (`Popup`), [overlay.go](../overlay.go) (the window's `Overlay`), [paint_image.go](../paint_image.go) (`Canvas.DrawImage`), [widget/image.go](../widget/image.go), [widget/internal/imgcache/](../widget/internal/imgcache/) (the cache `widget.AsyncImage` loads into) |
| Testing and diagnostics | [probe.go](../probe.go), [inspect/panel/](../inspect/panel) (the panel, build tag `ggui_inspector`), [inspector.go](../inspector.go) (its registration, and the frame built from the trace), [inspect/](../inspect) (the frame model the panel and `Window.OnInspect` share, and `ReadFrameStats` and `ReadMotionReport`), [internal/framestats/](../internal/framestats/) (the process's frame counters those read), [overlay.go](../overlay.go) (the Overlay the panel draws as), [widget.go](../widget.go) (Cached) |
| Runnable applications | [examples/](../examples/README.md) |
| The ggui command | [cmd/ggui/](../cmd/ggui/): `init`, `dev`, `build`, `release`, `record`, `i18n`, and `doctor`, a module of its own that drives the go command and imports nothing of ggui, and signs, notarizes and packages macOS builds with the packages of [zapp](https://github.com/ironpark/zapp); its [internal/](../cmd/ggui/internal/) packages keep what the watcher knows of Go, the process runner, the builders, the viewer's launcher and the bundle writers apart |
| Watching files | [github.com/ironpark/fswatch](https://github.com/ironpark/fswatch): the file watcher `ggui dev` is built on, a repository of its own that any Go program can use: a scan of every path is the truth, FSEvents, inotify and ReadDirectoryChangesW only wake it, and a content hook lets the caller say which edits matter |
| The dev viewer | [cmd/ggviewer/](../cmd/ggviewer/) (`viewer.go`, `conn.go`, `replay.go`, `menu.go`, `overlay.go`, `control.go`): the window `ggui dev` shows an app in while it restarts, replaying the app's command stream; [internal/platform/remotedisplay/](../internal/platform/remotedisplay/) is what the app gives up in it |

The module is built in three layers, each importing only those below it:

- **`ggui`**, the root package, is the kernel: the app and its windows, the
  frame loop, the canvas and painting, input and shortcuts, the environment,
  reactivity and component ownership, the widget protocol (`Widget`,
  `Scope`, `LayoutBoundary`, `Invalidate`, `Cached`) and the `Probe` and
  `WindowProbe` that drive a tree in tests. It holds no widget of its own.
- **[`widget`](../widget/)** holds the unstyled building blocks: `Text` and
  `RichText`, `Box`, `Row`, `Column`, `Stack` and the other layouts, `Scroll`,
  `Each`, `Popup`, `Transition`, `Opacity` and the other composites, the
  pointer and drag and drop widgets, the text input, images and `Reveal`. They
  take their looks from the `Env` and what they are given. As part of the
  framework, `widget` builds on `ggui`'s public API together with the
  `internal/` engines (text, fonts, layout, image caching, reactivity, kinetics
  and rendering) and narrow [`internal/bridge`](../internal/bridge/) hooks for
  text, image and layout internals.
- **[`ui`](../ui/)** is the themed component library, built on `ggui` and
  `widget`. Unlike `widget`, `ui` is written strictly on the public API alone,
  with no `internal/` imports — just as an application's own widgets or another
  design system must be — enforced by
  [`ui/imports_test.go`](../ui/imports_test.go).

The import graph keeps the layers one-way: `ggui` (tests included) cannot
import `widget` or `ui` back without a cycle, and `widget` cannot access
unexported identifiers of the root package directly (shared internals live in
`internal/` engines or explicit `internal/bridge` hooks). Anything `ui` or an
external widget needs from the kernel is exported;
[internal/apitest](../internal/apitest/) shows an external-style package
mounting keyed subtrees with `Scope`, holding changes of size with
`LayoutBoundary` and asking for layouts with `Invalidate` and `Relayout`
through the public API alone. The kernel's tests stand on the small widgets of
[fixtures_test.go](../fixtures_test.go), built on the widget protocol, and
`widget`'s tests drive the widgets with a `Probe` or a `WindowProbe`.
`widget` imports none of `ui`, its theme, icons or fonts, which
[widget/imports_test.go](../widget/imports_test.go) checks. Above the three
layers sit `ship/` (installers and auto-updates) and `dev/` (offscreen
recording and pixel test helpers), which the framework and optional app
packages never import. Optional app packages (`router`, `i18n`), optional
fonts (`fonts/*`), and shipping packages (`ship/installer`, `ship/updater`)
likewise stay strictly on `ggui`'s public API with no `internal/` imports, and
low-level engines stay below the UI and reactive runtime
([imports_test.go](../imports_test.go)).

## Release the ggui command

The command is a module of its own, released by a tag on its directory:

```sh
git tag cmd/ggui/v0.2.0
git push origin cmd/ggui/v0.2.0
```

It requires [fswatch](https://github.com/ironpark/fswatch), the file
watcher, a repository of its own, by a tagged version, so a release that
needs a change to the watcher tags the watcher there first, raises the
requirement in `cmd/ggui/go.mod` to it, and tags the command after. To
work on both at once, a replace in the workspace, not in `go.mod`, points
the command at a checkout beside this one:

```sh
go work edit -replace github.com/ironpark/fswatch=../fswatch
```

The tag runs `.github/workflows/release-cli.yml`: GoReleaser builds the
command for macOS, Linux and Windows (`cmd/ggui/.goreleaser.yaml`), the
archives become the tag's GitHub release, and a formula goes to the
Homebrew tap [ironpark/homebrew-tap](https://github.com/ironpark/homebrew-tap),
from which `brew install ironpark/tap/ggui` installs it. The formula
(`cmd/ggui/release/formula.sh` writes it) builds the command from its module
zip on the Go module proxy, as formulae are meant to build from source; the
tap's own workflow installs and tests every formula pushed to it on macOS
and Linux. Writing to the tap
takes the repository secret `TAP_GITHUB_TOKEN`, a fine-grained token with
Contents read and write on that repository only.

The command signs and packages macOS builds with zapp's `pkg/` packages,
and two things follow from that dependency. zapp requires ggui and ggfx itself, for its own window, so an
older ggui and ggfx stand in the command's module graph without being
built; in a workspace with `.` they resolve to the checkout, and with
`GOWORK=off` nothing of them is downloaded. And for signing, macOS builds
always link zapp's signing and verification packages, while Linux cgo builds
(`amd64` and `arm64`) and Windows cgo builds with `-tags ggui_rcodesign`
(compiled with LLVM MinGW / `zig cc`, since MinGW's GCC cannot link the static
libraries) link zapp's `rcodesign` binding; non-cgo builds and untagged Windows
builds omit it (`cmd/ggui/internal/macos/sign_zapp.go`). To try a release
without publishing it:

```sh
GORELEASER_CURRENT_TAG=v0.2.0 goreleaser release --clean --skip=publish,validate -f cmd/ggui/.goreleaser.yaml
```

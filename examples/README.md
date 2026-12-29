# Examples

[Documentation](../docs/README.md) · [Project README](../README.md)

Runnable GGUI applications covering reactive state, forms, layouts, charts,
chat interfaces, routing, multi-window desktop integration, and SQLite.

Run any example from the repository root with `go run`:

```sh
go run ./examples/counter
```

On macOS, `task run`, `task run-todo`, `task run-workspace`, `task run-gallery`,
and `task run-create` build and launch local `.app` bundles. To run an example
in a browser with live reloads, use `task serve EXAMPLE=<name>` (for example
`task serve-gallery` or `task serve EXAMPLE=router`).

## Catalog

| Example | What it demonstrates | Run |
| --- | --- | --- |
| [Counter](counter) | Reactive state, buttons, keyboard shortcuts, and theme switching | `go run ./examples/counter` (`task run`) |
| [Todo](todo) | IME text input, validation, keyed lists with inline editing, transitions, empty state, and `AlertDialog` | `go run ./examples/todo` (`task run-todo`) |
| [Settings](settings) | Struct state with `Field` lenses, derived dirty flag, styled text, and background worker updates | `go run ./examples/settings` |
| [Router](router) | Nested persistent layouts, path parameters, redirects, scoped not-found screens, and history navigation | `go run ./examples/router` |
| [Custom widgets](custom) | A `ggui.Custom` dial with `m.Spring` and `m.Handle`, a disclosure with `m.Slot` children, and a 5,000-row `VirtualList` | `go run ./examples/custom` |
| [Charts](charts) | All 70 shadcn chart variants (`ui/chart`), interactive tooltips, theme tokens, and animation replay | `go run ./examples/charts` |
| [Carousel & Input OTP](controls) | Swipeable carousels and segmented OTP inputs across variants and states | `go run ./examples/controls` |
| [Windows](windows) | Multiple windows sharing state, window signals, native menus, and system tray icons | `go run ./examples/windows` |
| [Multi-window drawing](windowing/multiwindow) | Draw directly with [wdfx](../docs/wdfx.md) and ggfx in two ggwd windows | `go run ./examples/windowing/multiwindow` |
| [Native hooks](windowing/nativehooks) | Handle text composition and file drags in ggwd windows. On macOS, add `-smoke` to test native callbacks. | `go run ./examples/windowing/nativehooks` |
| [Files](files) | Desktop drag-and-drop and native Open, Save, and folder dialogs via `Host.Dialogs` | `go run ./examples/files` |
| [Workspace](workspace) | Project dashboard with searchable tables, form lenses, live options, dialogs, charts, progress, and toasts | `go run ./examples/workspace` (`task run-workspace`) |
| [SQLite](sqlite) | Standalone-module SQLite browser with filtering, sorting, paging, typed edits, SQL runner, and CSV export | `go run ./examples/sqlite` |
| [Gallery](gallery) | Searchable preview catalog across all `ui`, `ui/chart`, and `ui/chat` controls with live theme customizer | `go run ./examples/gallery` (`task run-gallery`) |
| [Create](create) | Live theme editor with interactive card collage, palettes, typography, radius, JSON presets, and Go code export | `go run ./examples/create` (`task run-create`) |
| [Installer](installer) | Go-authored setup wizard preview with welcome, license, location, custom options, env/PATH, and Windows Registry hooks | `go run ./examples/installer` |
| [Updater](updater) | Sparkle 2-compatible auto-updater demo with local appcast server, Ed25519 signing/verification, `stable`/`beta` channel switching, manual & silent checks, skipping/clearing versions, simulated live `Applier`, and `updater.Dialog(ctrl)` | `go run ./examples/updater` |
| [Texture view](textureview) | Pictures made on another goroutine in a `ggui.TextureView`: the Mandelbrot set at the slot's own resolution, with drag to pan, scroll to zoom, and a source that rests while out of sight | `go run ./examples/textureview` |
| [Native view](nativeview) | A video that the OS plays, in macOS's `AVPlayerView` or Windows' `IMFMediaEngine`, in a window through `ggui.NativeView`, with ggui painting over it | `go run ./examples/nativeview movie.mp4` |
| [Audio](audio) | Playback controller, waveform scrubbing, stereo level meters, microphone recording, and device list monitoring via `ggui/audio` and `ggau` | `go run ./examples/audio` |

## Headless tests

Most examples include headless `Probe` tests you can run without opening a window:

```sh
go test ./examples/...
go test -C examples/sqlite ./...
```

See [Testing](../docs/testing.md) for how `Probe` drives the same UI code in tests.

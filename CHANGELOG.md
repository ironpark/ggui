# Changelog

## Unreleased

## v0.50.0 (2027-01-02)

- Added Svelte-inspired declarative transitions (`ggui.Transition`,
  `ggui.TransitionFrame`, presets in `github.com/ironpark/ggui/transition`,
  and `.In(...)` / `.Out(...)` / `.InOut(...)` on `widget.Transition`,
  `widget.Switcher`, `widget.Popup`, and `ui.Popover`, plus declarative
  transition support in `widget.Presence`) with an owner-chain local outro
  protocol across `OverlayHost`, `ggui.If` / `ggui.Remount`, and
  `widget.EachKeyed` / `widget.Each`. Leaving subtrees halt their
  computations/posts/timers/listeners immediately, stay inert in their
  original z-order/layout slots on the unified `FrameClock` (with
  `LayerNotice` stack-slot reservation and `Canvas.Overlay` inert
  propagation), and dispose on completion.
- `ui.Dialog`, `ui.AlertDialog`, `ui.Sheet`, and `ui.Drawer` now paint their
  backdrop scrim through `OverlaySpec.Scrim` (scaling alpha directly on exit
  without a full-window offscreen layer) and expose opt-in `.Animated()`,
  `.In(...)`, `.Out(...)`, `.InOut(...)`, and `.ScrimOut(...)` setters
  (with `.Animated()`, `.In(...)`, `.Out(...)`, `.InOut(...)` on `ui.Toast`).
- `Scope.Mount`, `Scope.MountAs`, and `Scope.MountBuildAs` now propagate their
  mounted reactive scope through layout, paint, and proxy inspection, so
  `Custom` nodes, `Mount.Keep` entries, `ScopeIn(env)` lookups, and ownerless
  components inside `EachKeyed`/`VirtualList` rows, `EachKeyed.Else`,
  `ui.Tree` rows, `widget.Switcher` pages, `ui.EditorTab`, and custom
  `Scope.Mount` containers dispose immediately when their `Cleanup` runs.
- `ggui.LinearGradientTo(dx, dy, stops...)` aims a linear gradient at a
  corner or side of the filled `Rect`, choosing the angle from the box's
  aspect ratio as CSS's `to bottom right` does. `Gradient.Repeat(length)`
  tiles linear and radial gradients at a logical pixel length and
  `Gradient.Offset(px)` shifts them along their axis for shimmers and moving
  bands across boxes, paths, `Text.Gradient` and `TextSpan.Gradient`.
- A press interrupted by window focus loss, touch panning, removal, inert
  state or a blocking modal now ends with `PointerCancel`. Custom pointer
  handlers should clear drag state on cancellation. `PointerWidget.OnUp`,
  `OnTap` and slider `OnCommit` no longer run on blur or pan takeover.
  App drag, native menu and file drag handoffs retain their release callbacks.
- Capture follows a surviving handler before a matching key. Rebuilt
  unkeyed handlers such as `widget.Pointer` and `widget.Tap` keep a
  gesture when the type, full window rectangle and row keys stay the same.
  Retained virtual rows preserve capture while offscreen.
- Slider bindings can implement `EditCanceler` to discard previews.
  Canceled audio scrubs resume following the playhead without seeking.
- `HoverIsolator` lets a captured control keep its cursor and ancestor
  hover during a drag. Sliders, resize handles and scrollbar thumbs opt in.
- Tappable cards, disclosure headers, tree and selectable table rows,
  sidebars, calendar days, shortcut recorders, chat actions and chart
  selections now follow `ui.ControlCursorKey`. They use the arrow by default.
  Links still show the hand.
- Controls in `ui/`, `ui/chat/`, `ui/chart/`, `ui/icons/`, and `ui/theme/`
  now use only public core, widget, and theme APIs: promoted
  `Canvas.MeasureChild`, `Canvas.MeasureSlot`, `GroupKeyer`,
  `Canvas.PressedGroup`, `Canvas.PreservePressedGroup`, `FontGeneration`,
  `ScopeIn`, `Canvas.OffloadSubmitted`, `ViewportFork`, `Filler`, `FillsIn`,
  `widget.TransitionWidget.Follow`, `widget.ScrollLane`,
  `widget.ScrollWidget.BarLane`, and added `theme.MenuOf` (zero-allocation
  value read), removing `theme.InternalOf`, `theme.InternalDefault`,
  `theme.Theme.InternalMenu`, and `widgetseal.Borrow`.
- Upgraded `github.com/ggstaxx/ggau` to `v0.5.0`, `github.com/ironpark/homun`
  to `v0.18.0`, `ggstaxx/tools` CI workflows to `v0.7.0`, nested modules
  (`examples/sqlite`, `fonts/notoemoji`, `icons/*`) to `ggui v0.49.0`, and
  `flake.lock` `nixpkgs`.

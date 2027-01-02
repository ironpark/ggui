# Changelog

## Unreleased

- Added Svelte-inspired declarative transitions (`ggui.Transition`,
  `ggui.TransitionFrame`, presets in `github.com/ironpark/ggui/transition`,
  and `widget.Transition(child).In(...).Out(...).InOut(...)`) with an
  owner-chain local outro protocol. `OverlayHost` now coordinates exit
  transitions on the unified `FrameClock` (preserving original `(layer, order)`
  z-order, scaling `OverlaySpec.Scrim` alpha directly without a full-window
  offscreen layer, halting leaving subtrees' computations/posts/timers/listeners,
  and keeping queued `Canvas.Overlay` portals inert during exit).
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

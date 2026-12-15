// Package ggui is a cross-platform GUI framework for Go: Flutter's widget tree
// and layout model, driven by Svelte-style reactivity, rendered by ggfx.
//
// This package is the kernel, what every widget stands on: the [App] and
// its windows, the frame loop, the [Canvas] a widget paints on, pointer,
// key, focus and drag input, the [Env] that flows down the tree,
// reactivity ([Build], [Read], [UI], [Port], [State], [Derived], [Component]),
// and the sealed [Widget] protocol. Applications use [Custom], [Mount]
// and [Leaf] to extend it. The kernel supplies [Scope], [Invalidate], [Cached]
// and the [Probe] and [WindowProbe] that drive a tree in tests. It holds no
// widget of its own beyond those the protocol needs.
//
// The widgets are in two packages above it:
//
//   - [github.com/ironpark/ggui/widget] holds the unstyled building blocks:
//     text, boxes, rows, columns, stacks and grids, scrolling, keyed lists,
//     popups, transitions, compositing, pointer and drag and drop, the text
//     input and images. They take their looks from the Env and what they
//     are given. It is part of the framework: text, images and the control
//     flow reach the engines under internal, which nothing outside can.
//   - [github.com/ironpark/ggui/ui] is the themed component library. It builds
//     on the kernel and widget packages, adding controls and themes.
//
// [github.com/ironpark/ggui/property] is what both write their setters with,
// and what a widget elsewhere uses for setters that behave as theirs do.
//
// An app runs on the kernel and builds its tree from the widgets:
//
//	count := ggui.State(0)
//	app := ggui.NewApp(ggui.AppConfig{ID: "com.example.hello", Title: "Hello"}, func(b ggui.Build) ggui.Widget {
//		return widget.Column(widget.Textf("Count: %d", count),
//			ui.Button("Increment", func(u ggui.UI) { u.Add(count, 1) }))
//	})
package ggui

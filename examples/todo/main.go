// Command todo is a small but complete ggui app: a text field with IME
// input under a labelled Field, a keyed list that keeps each row's widgets
// across edits and animates rows in and out, inline editing of a row's
// title, controls bound to signals, a tweened progress bar, an AlertDialog
// and a theme switch.
//
// model.go holds the state and what changes it; this file is the view:
// plain functions that take the model and return widgets, so the model
// never depends on the ui package. main_test.go drives build headlessly
// with a Probe.
package main

import (
	"log"

	"github.com/ironpark/ggui"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// build is the root Builder. It reads nothing reactive: the theme comes
// from the Env at layout, and every part that changes is bound to a signal
// or a derived value on the model.
func build(m *model) ggui.Widget {
	return ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(m.Confirm, ui.AlertDialog("Clear done?", "Every finished item is removed.").
			Confirm("Remove", func(ggui.UI) { m.clearDone() }).Destructive())
		content := widget.Column(
			widget.Row(ui.Title("todo"), widget.Spacer(), ui.Switch(m.Dark, "Dark")),
			composer(m),
			ui.Progress(m.Progress).Height(4),
			widget.Expanded(widget.Scroll(list(m))),
			ui.Divider(),
			footer(m),
		).Space(1.5)
		return widget.Center(widget.Box(ui.Card(content).Pad(24)).Size(480, 540))
	})
}

// composer is the field that adds an item; Enter and the button do the same.
func composer(m *model) ggui.Widget {
	input := ui.TextField(m.Draft).Placeholder("What needs doing?").OnSubmit(func(string) { m.add() })
	return ui.Field("New item", widget.Row(
		widget.Expanded(input),
		ui.Button("Add", func(ggui.UI) { m.add() }),
	).Space(1)).Help("Enter adds it").BindError(m.DraftError)
}

// list keys rows by ID so edits keep each row's widgets, slides rows in
// and out, and shows an empty state when nothing matches the filter.
func list(m *model) ggui.Widget {
	return widget.EachKeyed(m.Visible,
		func(td *Todo) int { return td.ID },
		func(_ ggui.Build, _ int, item ggui.Source[*Todo]) ggui.Widget {
			return ggui.View(item, func(td *Todo) ggui.Widget { return row(m, td) })
		},
	).Space(0.5).
		Transition(func(w ggui.Widget) *widget.TransitionWidget { return widget.Transition(w).Fade().Slide(-16, 0) }).
		Else(func() ggui.Widget { return ui.EmptyState("Nothing here", "Add an item above, or pick another filter.") })
}

// row builds one keyed row once; the checkbox and text follow the row's
// own signals afterwards without a rebuild, and so do the accessible names
// of its controls, bound to the title through BindName.
func row(m *model, td *Todo) ggui.Widget {
	editing := ggui.State(false)
	check := ui.Checkbox(td.Done, "")
	check.BindName(ggui.Sprintf("Done: %s", td.Title)) // Checkbox names itself after its label; this one has none
	remove := ui.Button("×", func(ggui.UI) { m.remove(td.ID) }).BindName(ggui.Sprintf("Remove %s", td.Title)).Outline().Pad(2, 8)
	return widget.Row(check, widget.Expanded(title(td, editing)), remove).Space(1)
}

// title shows the row's text as a caption once done, and swaps in
// a field bound to the same signal while editing. A tap starts editing;
// Enter ends it.
func title(td *Todo, editing *ggui.StateValue[bool]) ggui.Widget {
	return ggui.If(editing, func() ggui.Widget {
		return ui.TextField(td.Title).
			BindName(ggui.Sprintf("Edit: %s", td.Title)).
			OnSubmit(func(string) { ggui.RunAction(ggui.SetTo(editing, false)) })
	}).Else(func() ggui.Widget {
		text := ggui.If(td.Done, func() ggui.Widget {
			return ui.CaptionOf(td.Title)
		}).
			Else(func() ggui.Widget { return widget.TextOf(td.Title) })
		return widget.Tap(text, ggui.SetTo(editing, true))
	})
}

// footer shows what is left, the filter, and the clear action.
func footer(m *model) ggui.Widget {
	clear := ui.Button("Clear done", func(ggui.UI) { m.askClearDone() }).Outline().BindDisabled(m.NoneDone)
	return widget.Row(
		ui.Captionf("%d left", m.Left).NoWrap(),
		widget.Spacer(),
		ui.Radios(m.Show).Options([]filter{all, active, done}), // labelled through filter.String
		ui.Tooltip(clear, "Removes every finished item (⌘/Ctrl+K)"),
	).Space(1)
}

// shortcuts binds the keys to the model's actions. Both App and Probe
// offer Shortcut, so the test installs the same bindings.
func shortcuts(h ggui.Host, m *model) {
	h.Shortcut("cmd+k", m.askClearDone)
}

// run starts the app; WithHost builds the model, shortcuts, and theme binding
// once under the window's root owner so everything is disposed on close.
func run() error {
	return ggui.Run(ggui.Config{
		Title:     "ggui · todo",
		Width:     520,
		Height:    600,
		Resizable: true,
		Inspector: "f1",
	}, ggui.WithHost(func(h ggui.Host) ggui.Widget {
		m := newModel()
		shortcuts(h, m)
		activeTheme := ggui.Map(m.Dark, func(dark bool) *theme.Theme {
			if dark {
				return theme.Dark()
			}
			return theme.Default()
		})
		return theme.Provide(activeTheme, build(m))
	}))
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

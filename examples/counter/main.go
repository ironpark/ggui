// Command counter is a minimal ggui app: a struct of signals for state,
// reactive text through Textf and View, a theme for the look, and the
// built-in Button. Click the buttons or press space to count; up/down
// changes the step; T flips the theme, through App.Shortcut.
//
// The UI lives in build so main_test.go can drive it headlessly with a
// Probe.
package main

import (
	"fmt"
	"log"

	"github.com/ironpark/ggui"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// model holds one signal per piece of state. Each field is its own reactive
// cell, so a change to Count re-runs only what read Count.
type model struct {
	Count *ggui.StateValue[int]
	Step  *ggui.StateValue[int]
	Dark  *ggui.StateValue[bool]
}

func newModel() model {
	return model{
		Count: ggui.State(0),
		Step:  ggui.State(1),
		Dark:  ggui.State(true),
	}
}

func (m model) add(u ggui.UI)  { u.Add(m.Count, u.Peek(m.Step)) }
func (m model) sub(u ggui.UI)  { u.Add(m.Count, -u.Peek(m.Step)) }
func (m model) down(u ggui.UI) { u.Update(m.Step, func(s int) int { return max(s-1, 1) }) }

// build is the root Builder. It reads nothing reactive, so it runs once;
// Textf and View are the islands that follow the signals.
func (m model) build() ggui.Widget {
	hints := ggui.Combine(m.Count, m.Step, func(n, s int) []string {
		return []string{
			fmt.Sprintf("click a button or press space to add %d", s),
			fmt.Sprintf("up/down changes the step (now %d), T flips the theme", s),
			fmt.Sprintf("%d more to reach 100", max(100-n, 0)),
		}
	})
	buttons := widget.Row(
		ui.Button("-", m.sub).Pad(6, 16),
		ui.Button("+", m.add).Pad(6, 16),
	).Space(1).Justify(widget.JustifyCenter)
	help := ggui.View(hints, func(lines []string) *widget.ColumnWidget {
		return widget.List(lines, func(line string) ggui.Widget {
			return ui.Caption(line)
		}).Space(0.5)
	})
	content := widget.Column(
		ui.Titlef("count: %d", m.Count),
		buttons,
		help,
	).Space(1.5).Align(widget.AlignCenter)
	return widget.Center(widget.Box(ui.Card(content).Pad(24)).Width(360))
}

// shortcuts binds the keys. Bare-key shortcuts reach the focused widget
// first: Space on a focused button presses the button, not this. Both Window
// and Probe offer Shortcut, so the test installs the same bindings.
func (m model) shortcuts(s ggui.Host) {
	s.Shortcut("space", func() { ggui.RunAction(m.add) })
	s.Shortcut("up", func() { ggui.RunAction(ggui.AddBy(m.Step, 1)) })
	s.Shortcut("down", func() { ggui.RunAction(m.down) })
	s.Shortcut("t", func() { ggui.RunAction(ggui.ToggleOn(m.Dark)) })
}

func main() {
	m := newModel()
	activeTheme := ggui.Map(m.Dark, func(dark bool) *theme.Theme {
		if dark {
			return theme.Dark()
		}
		return theme.Default()
	})
	app := ggui.New(ggui.Config{
		Title:     "ggui · counter",
		Width:     480,
		Height:    320,
		Resizable: true,
		Inspector: "f1",
	}, func() ggui.Widget {
		return theme.Provide(activeTheme, m.build())
	})
	m.shortcuts(app.MainWindow())
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

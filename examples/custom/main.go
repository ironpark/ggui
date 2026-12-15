// Command custom shows what the built-in widgets are made of: a Dial
// written from Layout and Paint on top of ggui.Interactive, dragged through
// its pointer handler with a Spring easing the needle; a Disclosure that
// keeps its open flag outside any signal and calls Invalidate when its size
// changes; and a list of 5,000 rows that ItemExtent and Retain keep as
// cheap as the rows in view. The inspector opens on F1.
//
// dial.go and disclosure.go implement the custom widgets. This file composes
// them into a screen; main_test.go drives build headlessly with a Probe.
package main

import (
	"fmt"
	"log"

	"github.com/ironpark/ggui"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type item struct {
	ID   int
	Name string
}

const rowCount = 5000
const rowHeight = 32.0

type model struct {
	Level  *ggui.StateValue[float64]
	Items  *ggui.StateValue[[]item]
	Scroll *ggui.StateValue[float64]
	Detail *disclosure
}

func newModel() *model {
	items := make([]item, rowCount)
	for i := range items {
		items[i] = item{ID: i + 1, Name: fmt.Sprintf("Row %d", i+1)}
	}
	return &model{
		Level:  ggui.State(0.35),
		Items:  ggui.State(items),
		Scroll: ggui.State(0.0),
	}
}

func (m *model) jump(index int) {
	ggui.RunAction(func(u ggui.UI) { u.Set(m.Scroll, float64(index)*rowHeight) })
}

// build is the root Builder. The dial and the list are bound to signals,
// the disclosure holds its own flag, and nothing here reads reactively.
func (m *model) build() ggui.Widget {
	m.Detail = newDisclosure("How this works", widget.Styled(widget.Column(
		widget.Text("The dial embeds ggui.Interactive and draws itself; a Spring eases its needle."),
		widget.Text("This panel calls Invalidate instead of writing a signal when it opens."),
		widget.Text("The list below builds only the rows in view and keeps 24 spares mounted."),
	).Space(0.5)).Size(12))
	return widget.Box(widget.Column(
		widget.Row(
			newDial(m.Level, "Level"),
			widget.Column(
				ui.Title("Custom widgets"),
				widget.Textf("Level: %.0f%%", m.Level.Map(func(v float64) float64 { return v * 100 })),
				ui.Caption("Drag the dial, or focus it and use the arrows."),
				ui.Progress(m.Level),
			).Space(1).Stretch(),
		).Space(2).Align(widget.AlignCenter),
		ui.Card(m.Detail),
		widget.Row(
			ui.Captionf("%d rows", m.Items.Map(func(it []item) int { return len(it) })),
			widget.Spacer(),
			ui.Button("Top", func(ggui.UI) { m.jump(0) }).Outline(),
			ui.Button("Middle", func(ggui.UI) { m.jump(rowCount / 2) }).Outline(),
			ui.Button("End", func(ggui.UI) { m.jump(rowCount) }).Outline(),
		).Space(1),
		widget.Expanded(widget.Scroll(
			// Each row keeps a checkbox of its own; Retain bounds how many
			// offscreen rows keep that state before being rebuilt.
			widget.VirtualList(m.Items, func(it item) int { return it.ID }, func(_ ggui.Build, _ int, row ggui.Source[item]) ggui.Widget {
				picked := ggui.State(false)
				return ggui.View(row, func(it item) ggui.Widget { return ui.Checkbox(picked, it.Name) })
			}).ItemExtent(rowHeight).Retain(24),
		).BindOffset(m.Scroll)),
	).Space(1.5).Stretch()).Pad(24)
}

func main() {
	m := newModel()
	app := ggui.New(ggui.Config{
		Title:     "ggui · custom widgets",
		Width:     560,
		Height:    640,
		Resizable: true,
		Inspector: "f1",
	}, m.build)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// Command charts is a native catalog of the shadcn chart examples: a Select
// bound to the example name, a keyed subtree that rebuilds only the card,
// a Replay button that restarts the entry animation and a theme switch
// through BindTheme. The inspector opens on F1.
//
// The UI lives in build so main_test.go can drive it headlessly with a
// Probe.
package main

import (
	"flag"
	"log"

	"github.com/ironpark/ggui"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// model holds one signal per piece of state. Bumping Generation changes the
// card's key, which remounts the chart and restarts its animation.
type model struct {
	Selected   *ggui.StateValue[string]
	Dark       *ggui.StateValue[bool]
	Generation *ggui.StateValue[int]
}

func newModel(name string, dark bool) model {
	return model{
		Selected:   ggui.State(name),
		Dark:       ggui.State(dark),
		Generation: ggui.State(0),
	}
}

func (m model) replay() { ggui.RunAction(ggui.AddBy(m.Generation, 1)) }

// cardKey is comparable, as Key requires.
type cardKey struct {
	name       string
	generation int
}

// build is the root Builder. It reads nothing reactive, so it runs once;
// the theme comes from the Env and the card is the island that follows the
// selection.
func (m model) build() ggui.Widget {
	selection := ggui.Combine(m.Selected, m.Generation, func(name string, generation int) cardKey {
		return cardKey{name: name, generation: generation}
	})
	return widget.Box(widget.Column(
		widget.Row(
			ui.Title("Charts"),
			widget.Spacer(),
			ui.Button("Replay", func(ggui.UI) { m.replay() }),
			ui.Switch(m.Dark, "Dark theme"),
		).Gap(12),
		ui.Select(m.Selected).Options(chartNames()).Name("Chart example"),
		// Keyed recreates the card whenever the selection or the replay
		// generation changes; the rest of the tree stays as it is.
		ggui.Remount(selection, func(_ ggui.Build, key cardKey) ggui.Widget {
			return chartCard(findChart(key.name))
		}),
		ui.Caption("Arrow keys explore values · Enter selects · Replay restarts motion"),
	).Gap(20).Stretch()).Pad(24)
}

func main() {
	name := flag.String("chart", "chart-area-default", "example name")
	dark := flag.Bool("dark", false, "dark theme")
	renderDir := flag.String("render-dir", "", "render all variants and animation samples to this directory, then exit")
	flag.Parse()
	if *renderDir != "" {
		if err := renderCharts(*renderDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	m := newModel(*name, *dark)
	preset := theme.Preset{Base: theme.BaseNeutral, Accent: theme.AccentBlue}
	activeTheme := ggui.Map(m.Dark, preset.For)
	app := ggui.New(ggui.Config{
		Title:         "ggui · charts",
		Width:         740,
		Height:        600,
		Resizable:     true,
		Inspector:     "f1",
		Accessibility: ggui.AccessibilityAlways,
	}, func() ggui.Widget {
		return theme.Provide(activeTheme, m.build())
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

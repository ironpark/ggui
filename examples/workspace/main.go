// Command workspace combines GGUI features in a small project dashboard.
// model.go holds state and actions; view.go composes the screens.
// Everything stays in memory, so the example needs no backend or credentials.
package main

import (
	"flag"
	"log"

	"github.com/ironpark/ggui"
	_ "github.com/ironpark/ggui/inspect/panel"
	"github.com/ironpark/ggui/ui/theme"
)

func shortcuts(host ggui.Host, m *model) {
	host.Shortcut("cmd+n", m.create)
}

func run() error {
	return ggui.Run(ggui.Config{
		Title:     "ggui · workspace",
		Width:     1040,
		Height:    800,
		Resizable: true,
		Inspector: "f1",
	}, ggui.WithHost(func(h ggui.Host) ggui.Widget {
		m := newModel()
		shortcuts(h, m)
		return theme.Provide(workspaceTheme(m), build(m))
	}))
}

func main() {
	renderDir := flag.String("render-dir", "", "render layout previews to PNG, then exit")
	flag.Parse()
	if *renderDir != "" {
		if err := renderWorkspace(*renderDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func workspaceTheme(m *model) ggui.Source[*theme.Theme] {
	preset := theme.Preset{Base: theme.BaseNeutral, Accent: theme.AccentBlue}
	return ggui.Map(m.Dark, preset.For)
}

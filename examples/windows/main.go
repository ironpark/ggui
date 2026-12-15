// Command windows opens several windows over one piece of state. The main
// window counts; every inspector window it opens shows the same count and
// can change it, so a click in one repaints them all. Each window moves,
// resizes and closes on its own, and the title bar follows the count.
//
// Pass -smoke to open two inspectors, click through them, print what each
// window saw and quit, which is what a check without a person does.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

type model struct {
	Count  *ggui.StateValue[int]
	Opened *ggui.StateValue[int]
	Theme  ggui.Source[*theme.Theme]
	tray   *ggui.Tray
}

// main is the main window's tree: the count, a button that opens another
// window and the main window's own state.
func (m *model) main(b ggui.Build) ggui.Widget {
	w := ggui.CurrentWindow()
	b.Watch(m.Count, func(_ ggui.UI, n int) ggui.Cleanup {
		w.SetTitle(fmt.Sprintf("ggui · windows (%d)", n))
		m.tray.SetTitle(fmt.Sprint(n))
		return nil
	})
	return theme.Provide(m.Theme, widget.Column(ui.AppMenubar(w.App().Menu()), widget.Expanded(widget.Center(ui.Card(widget.Column(
		ui.NativeContextMenu(ui.Titlef("count: %d", m.Count),
			ggui.MenuAction("Add One", "", func() { ggui.RunAction(ggui.AddBy(m.Count, 1)) }),
			ggui.MenuAction("Reset", "", func() { ggui.RunAction(ggui.SetTo(m.Count, 0)) }).BindEnabled(
				ggui.Map(m.Count, func(n int) bool { return n != 0 })),
			ggui.MenuSeparator(),
			ggui.Menu("Windows", ggui.MenuAction("New Inspector", "", func() { m.open(w.App()) })),
		),
		ui.Caption("Right-click the count for native actions"),
		widget.Row(
			ui.Button("+1", ggui.AddBy(m.Count, 1)),
			ui.Button("Open inspector", func(ggui.UI) { m.open(w.App()) }),
		).Space(1),
		widget.Textf("windows opened: %d", m.Opened),
		describe(w),
	).Space(1)).Pad(24)))))
}

// open adds an inspector window beside the main one.
func (m *model) open(app *ggui.App) *ggui.Window {
	var n int
	ggui.RunAction(func(u ggui.UI) { u.Add(m.Opened, 1); n = u.Peek(m.Opened) })
	at := app.MainWindow().Position().Add(ggui.Pt(float64(40*n), float64(40*n)))
	w, err := app.OpenWindow(ggui.Config{
		Title:       fmt.Sprintf("Inspector %d", n),
		Width:       320,
		Height:      240,
		Resizable:   true,
		AlwaysOnTop: true,
		Position:    &at,
	}, m.inspector)
	if err != nil {
		log.Print(err)
		return nil
	}
	return w
}

// inspector is an extra window's tree: the shared count and a way to close
// just this window.
func (m *model) inspector() ggui.Widget {
	w := ggui.CurrentWindow()
	return theme.Provide(m.Theme, widget.Center(widget.Column(
		widget.Textf("shared count: %d", m.Count),
		widget.Row(
			ui.Button("-1", ggui.AddBy(m.Count, -1)),
			ui.Button("Close", func(ggui.UI) { w.Close() }),
		).Space(1),
		describe(w),
	).Space(1)))
}

// describe follows a window's focus and size.
func describe(w *ggui.Window) ggui.Widget {
	status := ggui.Combine(w.Focused(), w.Viewport(), func(focused bool, size ggui.Size) string {
		return fmt.Sprintf("focused: %t · %.0f×%.0f", focused, size.W, size.H)
	})
	return ui.CaptionOf(status)
}

func main() {
	smoke := flag.Bool("smoke", false, "open two inspectors, report and quit")
	hold := flag.Bool("hold", false, "with -smoke, keep running after the report")
	flag.Parse()
	systemTheme := ggui.Map(ggui.SystemDark(), func(dark bool) *theme.Theme {
		if dark {
			return theme.Dark()
		}
		return theme.Default()
	})
	m := &model{Count: ggui.State(0), Opened: ggui.State(0), Theme: systemTheme}
	app := ggui.New(ggui.Config{Title: "ggui · windows", Width: 480, Height: 320, Resizable: true}, func() ggui.Widget { return ggui.Component(m.main) })
	// On macOS the menus go in the menu bar; elsewhere ui.AppMenubar in
	// the main window draws them. Their chords work in every window.
	mainWin := app.MainWindow()
	onTop := ggui.State(false)
	app.SetMenu(
		ggui.Menu("Counter",
			ggui.MenuAction("Add One", "cmd+up", func() { ggui.RunAction(ggui.AddBy(m.Count, 1)) }),
			ggui.MenuAction("Reset", "cmd+shift+r", func() { ggui.RunAction(ggui.SetTo(m.Count, 0)) }).
				BindEnabled(ggui.Map(m.Count, func(n int) bool { return n != 0 })),
			ggui.MenuSeparator(),
			ggui.MenuAction("New Inspector", "cmd+shift+n", func() { m.open(app) }),
		),
		ggui.Menu("View",
			ggui.MenuAction("Hide Main Window", "", mainWin.Hide),
			ggui.MenuAction("Show Main Window", "", func() { mainWin.Show(); mainWin.Focus() }),
			ggui.MenuAction("Keep Main Window on Top", "", func() {
				ggui.RunAction(func(u ggui.UI) {
					u.Toggle(onTop)
					mainWin.SetAlwaysOnTop(u.Peek(onTop))
				})
			}).BindChecked(onTop),
		),
	)
	// A tray icon with the count beside it and a menu of its own.
	m.tray = app.AddTray(ggui.TrayConfig{Icon: dot(), Template: true, Tooltip: "ggui · windows", Menu: []ggui.MenuItem{
		ggui.MenuAction("Add One", "", func() { ggui.RunAction(ggui.AddBy(m.Count, 1)) }),
		ggui.MenuAction("Show Main Window", "", func() { mainWin.Show(); mainWin.Focus() }),
		ggui.MenuSeparator(),
		ggui.MenuAction("Quit", "", app.Quit),
	}})

	if *smoke {
		app.Setup(func() { smokeTest(app, m, *hold) })
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// smokeTest drives the windows from a goroutine, the way a worker would:
// every step is posted to the UI thread.
func smokeTest(app *ggui.App, m *model, hold bool) {
	go func() {
		step := func(fn func()) {
			done := make(chan struct{})
			app.Post(func() { fn(); close(done) })
			<-done
			time.Sleep(300 * time.Millisecond)
		}
		var a, b *ggui.Window
		step(func() { a = m.open(app) })
		step(func() { b = m.open(app) })
		step(func() { ggui.RunAction(ggui.AddBy(m.Count, 5)) })
		step(func() {
			ggui.RunAction(func(u ggui.UI) {
				fmt.Printf("windows: %d, count %d\n", len(app.Windows()), u.Peek(m.Count))
				for _, w := range app.Windows() {
					fmt.Printf("  %q at %v size %v state %d\n", w.Title(), w.Position(), w.Size(), u.Peek(w.State()))
				}
				a.SetSize(ggui.Sz(400, 300))
			})
		})
		step(func() {})
		step(func() {
			ggui.RunAction(func(u ggui.UI) {
				fmt.Printf("resized: %v, viewport %v\n", a.Size(), u.Peek(a.Viewport()))
				a.Close()
			})
		})
		step(func() { fmt.Printf("after close: %d windows, b closed %t\n", len(app.Windows()), b.Closed()) })
		step(b.Maximize)
		time.Sleep(time.Second)
		step(func() {
			ggui.RunAction(func(u ggui.UI) { fmt.Printf("maximized: state %d\n", u.Peek(b.State())); b.Restore() })
		})
		time.Sleep(time.Second)
		step(func() {
			ggui.RunAction(func(u ggui.UI) {
				fmt.Printf("restored: state %d, size %v\n", u.Peek(b.State()), u.Peek(b.Viewport()))
			})
		})
		time.Sleep(1500 * time.Millisecond)
		step(func() {
			ggui.RunAction(func(u ggui.UI) {
				fmt.Printf("system dark: %t, screens: %v\n", u.Peek(ggui.SystemDark()), ggui.Screens())
			})
		})
		if hold {
			return
		}
		app.Quit()
	}()
}

// dot is the tray icon: a filled circle, drawn by its alpha alone.
func dot() image.Image {
	const size = 36
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			dx, dy := float64(x)-size/2+0.5, float64(y)-size/2+0.5
			if dx*dx+dy*dy <= 14*14 {
				img.Set(x, y, color.Black)
			}
		}
	}
	return img
}

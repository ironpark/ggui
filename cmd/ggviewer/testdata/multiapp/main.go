// Command multiapp is a small multi-window test fixture for cmd/ggviewer's
// end-to-end tests.
package main

import (
	"fmt"
	"image/color"
	"log"
	"os"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

var (
	colorBlue   = color.NRGBA{R: 0x20, G: 0x50, B: 0xd0, A: 0xff}
	colorGreen  = color.NRGBA{R: 0x20, G: 0xc0, B: 0x40, A: 0xff}
	colorRed    = color.NRGBA{R: 0xd8, G: 0x38, B: 0x20, A: 0xff}
	colorYellow = color.NRGBA{R: 0xe8, G: 0xc8, B: 0x20, A: 0xff}
	colorPurple = color.NRGBA{R: 0x90, G: 0x28, B: 0xc8, A: 0xff}
	colorTeal   = color.NRGBA{R: 0x18, G: 0xa8, B: 0xb8, A: 0xff}
)

func pane(label string, bg *ggui.StateValue[color.NRGBA]) ggui.Builder {
	return func() ggui.Widget {
		return ggui.View(bg, func(c color.NRGBA) *widget.BoxWidget {
			return widget.Box(
				widget.Center(ui.Card(ui.Title(label)).Pad(16)),
			).Fill(c)
		})
	}
}

func main() {
	mode := os.Getenv("MULTIAPP_MODE")
	if mode == "" {
		mode = "two"
	}

	mainBG := ggui.State(colorBlue)
	if mode == "one" {
		mainBG = ggui.State(colorTeal)
	}
	inspBG := ggui.State(colorRed)
	dynBG := ggui.State(colorPurple)

	mainTitle := "Main"
	if mode == "one" {
		mainTitle = "Main Rebuilt"
	}

	app := ggui.New(ggui.Config{
		Title:        mainTitle,
		PlacementKey: "main-win",
		Width:        360,
		Height:       260,
		Resizable:    true,
	}, pane(mainTitle, mainBG))

	var w2 *ggui.Window
	var w3 *ggui.Window
	if mode == "two" {
		var err error
		w2, err = app.OpenWindow(ggui.Config{
			Title:        "Inspector",
			PlacementKey: "insp-win",
			Width:        300,
			Height:       220,
			Resizable:    true,
		}, pane("Inspector", inspBG))
		if err != nil {
			log.Fatalf("OpenWindow pre-Run: %v", err)
		}
		w2.Shortcut("c", func() {
			inspBG.Set(colorYellow)
		})
	}

	app.Window.Shortcut("c", func() {
		mainBG.Set(colorGreen)
	})
	app.Window.Shortcut("d", func() {
		if w3 != nil && !w3.Closed() {
			return
		}
		var err error
		w3, err = app.OpenWindow(ggui.Config{
			Title:        "Dynamic",
			PlacementKey: "dyn-win",
			Width:        280,
			Height:       200,
			Resizable:    true,
		}, pane("Dynamic", dynBG))
		if err != nil {
			log.Printf("OpenWindow during Run failed: %v", err)
		}
	})
	app.Window.Shortcut("x", func() {
		if w2 != nil && !w2.Closed() {
			w2.Close()
		}
	})
	app.Window.Shortcut("q", func() {
		app.Quit()
	})
	app.Window.Shortcut("s", func() {
		screens := ggui.Screens()
		mainMon := app.Window.Screen().ID
		var inspMon string
		if w2 != nil && !w2.Closed() {
			inspMon = w2.Screen().ID
		}
		fmt.Fprintf(os.Stderr, "MULTIAPP_SCREENS count=%d main=%q insp=%q\n", len(screens), mainMon, inspMon)
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

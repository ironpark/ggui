// Command nativeview shows a view that the OS draws, macOS's AVPlayerView, in
// a ggui window with ggui.NativeView: a video with the system's own controls
// and a badge of ggui's painted over it. Elsewhere it says that there is
// nothing to show.
//
//	go run ./examples/nativeview movie.mp4
//
// player_darwin.go is the view. It calls AppKit through purego and nothing
// internal to ggui. This file puts it in a window.
package main

import (
	"context"
	"image/color"
	"log"
	"os"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func build(b ggui.Build, open func() (string, error), path string) ggui.Widget {
	p := newPlayer()
	if p == nil {
		return widget.Center(widget.Text("This example shows a view of macOS."))
	}
	b.OnCleanup(p.Close)
	if path != "" {
		p.Open(path)
	}
	muted := ggui.State(false)
	b.Watch(muted, func(_ ggui.UI, on bool) ggui.Cleanup {
		p.SetMuted(on)
		return nil
	})
	choose := func(u ggui.UI) {
		u.Async(struct{}{}, func(_ context.Context, _ struct{}) (string, error) { return open() },
			func(_ ggui.UI, path string, err error) {
				if err == nil {
					p.Open(path)
				}
			})
	}
	badge := widget.Box(widget.Styled(widget.Text("ggui is over the video")).Color(color.White)).
		Fill(color.NRGBA{A: 160}).Radius(6).Pad(6, 10)
	return widget.Box(widget.Column(
		widget.Row(ui.Button("Open…", choose), ui.Switch(muted, "Mute")).Space(4),
		widget.Expanded(widget.Stack(ggui.Native(p.host), widget.Box(badge).Pad(12))),
	).Space(3)).Pad(20)
}

func main() {
	path := ""
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	var app *ggui.App
	open := func() (string, error) {
		return app.Dialogs().OpenFile(platform.FileDialog{
			Title:   "Open a video",
			Filters: []platform.FileFilter{{Name: "Videos", Extensions: []string{"mp4", "mov", "m4v"}}},
		})
	}
	app = ggui.NewApp(ggui.AppConfig{
		ID:        "io.github.ironpark.ggui.nativeview",
		Title:     "ggui · native view",
		Width:     760,
		Height:    540,
		Resizable: true,
	}, func(b ggui.Build) ggui.Widget { return build(b, open, path) })
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

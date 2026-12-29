// Command textureview shows pictures made on another goroutine, as a
// camera's or a video decoder's are, in a ggui.TextureView: the Mandelbrot
// set, drawn at the size its slot has on the screen, with its colors moving.
// Drag to pan and scroll to zoom. The source stops while the view is out of
// sight: with the switch off, or the window minimized.
//
// source.go makes the pictures and knows nothing of the window. This file
// shows them and turns the pointer into where to look.
package main

import (
	"log"
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// explorer is a widget around the view that pans and zooms it: the view is a
// picture and takes no input itself.
type explorer struct {
	view ggui.ChildSlot
	src  *source
	rect ggui.Rect
	from ggui.Point // where the pointer was
}

func newExplorer(src *source) ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) *explorer {
		n := &explorer{view: m.Slot(ggui.TextureView(src.view)), src: src}
		m.Handle(ggui.Handlers{CaptureDrag: true, Pointer: n.pointer, Scroll: n.scroll})
		return n
	})
}

func (n *explorer) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	size := lc.Measure(n.view, c)
	lc.Place(n.view, ggui.Pt(0, 0))
	return size
}

func (n *explorer) Paint(pc *ggui.Paint) {
	n.rect = pc.Rect()
	pc.Child(n.view)
}

func (n *explorer) pointer(_ ggui.UI, ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		n.from = ev.Pos
	case ggui.PointerDrag:
		n.src.pan((n.from.X-ev.Pos.X)/n.rect.Size.W, (n.from.Y-ev.Pos.Y)/n.rect.Size.W)
		n.from = ev.Pos
	}
	return true
}

func (n *explorer) scroll(ev ggui.ScrollEvent) bool {
	at := ggui.Pt(ev.Pos.X-n.rect.Center().X, ev.Pos.Y-n.rect.Center().Y)
	n.src.zoom(math.Exp(-ev.Delta.Y/200), at.X/n.rect.Size.W, at.Y/n.rect.Size.W)
	return true
}

func build(src *source) ggui.Widget {
	shown := ggui.State(true)
	return widget.Box(widget.Column(
		ui.Switch(shown, "Show the picture"),
		widget.Expanded(ggui.If(shown, func() ggui.Widget {
			return widget.Box(newExplorer(src)).Radius(12).Clip()
		})),
		widget.Text("Drag to pan, scroll to zoom."),
	).Space(3)).Pad(20)
}

func main() {
	src := newSource()
	defer src.close()
	app := ggui.NewApp(ggui.AppConfig{
		ID:        "io.github.ironpark.ggui.textureview",
		Title:     "ggui · texture view",
		Width:     760,
		Height:    560,
		Resizable: true,
	}, func(ggui.Build) ggui.Widget { return build(src) })
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

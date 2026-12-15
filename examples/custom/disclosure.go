package main

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// Each placement keeps its own open flag. Invalidate tells the enclosing
// layout cache to measure again when the body appears or disappears.
type disclosure struct {
	open         bool
	env          ggui.Env
	header, body ggui.ChildSlot
	headerRect   ggui.Rect
}

func newDisclosure(title string, body ggui.Widget) ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) *disclosure {
		d := &disclosure{
			header: m.Slot(widget.Row(widget.Text(title), widget.Spacer(), ui.Caption("tap to toggle")).Space(1)),
			body:   m.Slot(body),
		}
		m.Handle(ggui.Handlers{Pointer: d.pointer})
		return d
	})
}

func (d *disclosure) pointer(_ ggui.UI, ev ggui.PointerEvent) bool {
	if !d.headerRect.Contains(ev.Pos) || ev.Kind == ggui.PointerScroll {
		return false
	}
	if ev.Kind == ggui.PointerTap && ev.Button == ggui.MouseButtonLeft {
		d.open = !d.open
		ggui.Invalidate(d.env)
	}
	return true
}

func (d *disclosure) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	d.env = lc.Env()
	cHeader := c
	cHeader.MinH = 0
	size := lc.Measure(d.header, cHeader)
	d.headerRect.Size = size
	lc.Place(d.header, ggui.Point{})
	if d.open {
		y := size.H + theme.Of(d.env).Space
		inner := cHeader
		inner.MaxH = max(0, c.MaxH-y)
		body := lc.Measure(d.body, inner)
		lc.Place(d.body, ggui.Pt(0, y))
		size = ggui.Sz(max(size.W, body.W), y+body.H)
	}
	return c.Constrain(size)
}

func (d *disclosure) Paint(pc *ggui.Paint) {
	d.headerRect.Origin = pc.Rect().Origin
	pc.Child(d.header)
	if d.open {
		pc.Child(d.body)
	}
}

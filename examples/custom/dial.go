package main

import (
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

// dial keeps pointer state and a spring for each mounted control.
type dial struct {
	ggui.Interactive
	value  *ggui.StateValue[float64]
	needle *ggui.SpringValue[float64] // eases toward value; Paint reads it
	theme  theme.Theme
	rect   ggui.Rect
}

func newDial(value *ggui.StateValue[float64], name string) ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) *dial {
		d := &dial{value: value}
		ggui.RunAction(func(u ggui.UI) { d.needle = m.Spring(u.Peek(value)) })
		d.SetName(name)
		m.Handle(ggui.Handlers{
			Pointer:     d.pointer,
			Key:         d.key,
			CaptureDrag: true,
			Describe:    d.Describe,
			Focus:       func(focused bool) { d.Focused, d.FocusVisible = focused, focused },
		})
		return d
	})
}

func (d *dial) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	d.Sync()
	d.theme = theme.Of(lc.Env())
	s := min(c.MaxW, c.MaxH, 160)
	return c.Constrain(ggui.Sz(s, s))
}

func (d *dial) Paint(pc *ggui.Paint) {
	dst, r := pc.Canvas(), pc.Rect()
	d.rect = r
	t := &d.theme
	c := r.Center()
	radius := min(r.Size.W, r.Size.H)/2 - 4
	ring := t.Border
	if d.Hovered || d.Pressed {
		ring = t.Ring
	}
	dst.FillCircle(c, radius, t.Card)
	dst.StrokeRoundRect(ggui.Rct(ggui.Pt(c.X-radius, c.Y-radius), ggui.Sz(2*radius, 2*radius)), radius, 2, ring)
	// The spring moves a little every frame until it settles; the runtime
	// repaints each frame, so reading it here is enough to animate.
	angle := angleOf(pc.Get(d.needle))
	tip := ggui.Pt(c.X+math.Cos(angle)*(radius-10), c.Y+math.Sin(angle)*(radius-10))
	dst.StrokeLine(c, tip, 3, t.Primary)
	dst.FillCircle(c, 5, t.Primary)
	d.FocusRing(dst, r, radius+4, t.Ring)
}

// angleOf maps [0, 1] onto the 270° sweep from 7 o'clock to 5 o'clock.
func angleOf(v float64) float64 { return (0.75 + 1.5*v) * math.Pi }

// set moves the value to where p points from the centre and retargets the
// needle; the spring, not the pointer, decides where it is drawn.
func (d *dial) set(u ggui.UI, p ggui.Point) {
	c := d.rect.Center()
	a := math.Atan2(p.Y-c.Y, p.X-c.X)/math.Pi - 0.75 // turns past 7 o'clock
	for a < 0 {
		a += 2
	}
	d.write(u, min(a/1.5, 1))
}

func (d *dial) write(u ggui.UI, v float64) {
	v = max(0, min(v, 1))
	u.Set(d.value, v)
	u.Set(d.needle, v)
}

func (d *dial) pointer(u ggui.UI, ev ggui.PointerEvent) bool {
	handled := d.Pointer(ev, nil)
	if d.Pressed && (ev.Kind == ggui.PointerDown || ev.Kind == ggui.PointerDrag) {
		d.set(u, ev.Pos)
	}
	return handled
}

func (d *dial) key(u ggui.UI, ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	switch ev.Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowDown:
		d.write(u, u.Peek(d.value)-0.05)
	case ggui.KeyArrowRight, ggui.KeyArrowUp:
		d.write(u, u.Peek(d.value)+0.05)
	default:
		return false
	}
	return true
}

// Describe implements ggui.Describer: assistive technology sees a slider.
func (d *dial) Describe() ggui.SemanticsNode {
	var now float64
	ggui.RunAction(func(u ggui.UI) { now = u.Peek(d.value) })
	return ggui.SemanticsNode{
		Role:     ggui.RoleSlider,
		Name:     d.SemanticName(),
		Min:      0,
		Max:      1,
		Now:      now,
		Disabled: d.IsInert(),
		Actions:  ggui.ActionFocus,
	}
}

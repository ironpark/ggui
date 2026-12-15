package widget

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// MeasuredWidget reports the size its child is laid out at; see Measured.
type MeasuredWidget struct {
	widgetseal.Impl
	child ggui.Widget
	size  ggui.Binding[ggui.Size]
}

// Measured lays child out as if it were not there and writes the size
// the child takes to size, in logical pixels, for the state that only a
// layout can know: how much of a document fits the window showing it,
// whether a toolbar has room for its labels, where to place something
// beside a widget that sizes itself.
//
//	room := ggui.State(ggui.Size{})
//	list := widget.Measured(widget.Scroll(rows), room)
//	visible := ggui.Map(room, func(s ggui.Size) int { return int(s.H / rowHeight) })
//
// The size is written in the layout that found it, and only when it
// changed, so what reads it is up to date in the frame that paints the
// child at that size. What reads it must not decide the child's size in
// turn: a size that depends on itself may never settle.
func Measured(child ggui.Widget, size ggui.Binding[ggui.Size]) *MeasuredWidget {
	mustChild("Measured", child)
	if size == nil {
		panic("widget.Measured: nil size binding")
	}
	return &MeasuredWidget{child: child, size: size}
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Measured.
func (m *MeasuredWidget) ProxyChild() ggui.Widget {
	if m == nil {
		return nil
	}
	return m.child
}

func (m *MeasuredWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	size := ggui.MeasureWidget(m.child, c, env)
	if reactive.Peek(m.size) != size {
		reactive.Set(m.size, size)
	}
	return size
}

func (m *MeasuredWidget) Baseline() (float64, bool) { return ggui.BaselineOf(m.child) }

func (m *MeasuredWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(m.child, r) }

package widget

import (
	"reflect"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// MeasuredWidget reports the size its child is laid out at; see Measured.
type MeasuredWidget struct {
	widgetseal.Impl
	child ggui.Widget
	size  ggui.Binding[ggui.Size]
	// key is what the write is held under until the layout ends: the
	// binding, so that two Measured writing one binding settle on the
	// size of the one laid out last, or the widget where the binding
	// cannot be a key.
	key    any
	latest ggui.Size // the size of the child's last layout
	commit func()    // writes latest to size; made once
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
// The size is written once the layout ends, and only when it changed, so
// what reads it is up to date in the frame that paints the child at that
// size. A container that measures the child more than once, a Row
// shrinking it to fit, reports the size it laid the child out at last,
// which is the size it is given. What reads the size must not decide the
// child's size in turn: a size that depends on itself may never settle.
func Measured(child ggui.Widget, size ggui.Binding[ggui.Size]) *MeasuredWidget {
	mustChild("Measured", child)
	property.Require(size, "Measured")
	m := &MeasuredWidget{child: child, size: size}
	m.key = any(m)
	if reflect.ValueOf(size).Kind() == reflect.Pointer {
		m.key = size
	}
	m.commit = func() {
		if reactive.Peek(m.size) != m.latest {
			reactive.Set(m.size, m.latest)
		}
	}
	return m
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Measured.
func (m *MeasuredWidget) ProxyChild() ggui.Widget {
	if m == nil {
		return nil
	}
	return m.child
}

// Vacant implements ggui.Vacant: a Measured around a child that shows
// nothing shows nothing, and a Row or Column leaves out its gap.
func (m *MeasuredWidget) Vacant() bool { return ggui.IsVacant(m.child) }

func (m *MeasuredWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	m.latest = ggui.MeasureWidget(m.child, c, env)
	reactive.AfterLayout(m.key, m.commit)
	return m.latest
}

func (m *MeasuredWidget) Baseline() (float64, bool) { return ggui.BaselineOf(m.child) }

func (m *MeasuredWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(m.child, r) }

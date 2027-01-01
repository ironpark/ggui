package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// rowGroups holds one stable group per entry in a fixed collection.
// A pointer into the slice identifies both the collection and the index.
type rowIndex int
type rowGroups []rowIndex

func (i *rowIndex) InternalGroupKey(widgetseal.Token) any { return *i }

type rowGroupPaint struct {
	rows rowGroups
	held *rowIndex
}

func (rows rowGroups) begin(dst *ggui.Canvas) rowGroupPaint {
	p := rowGroupPaint{rows: rows}
	if g, ok := dst.InternalPressedGroup(widgetseal.Token{}).(*rowIndex); ok && int(*g) < len(rows) && &rows[*g] == g {
		p.held = g
	}
	return p
}

func (p *rowGroupPaint) paint(dst *ggui.Canvas, i int, w ggui.Widget, at ggui.Rect) {
	g := &p.rows[i]
	*g = rowIndex(i)
	if p.held == g {
		p.held = nil
	}
	dst.Group(g, func() { dst.Paint(w, at) })
}

// A painted row must renew its own capture. Only a culled row needs to
// be preserved by the container.
func (p *rowGroupPaint) finish(dst *ggui.Canvas) {
	if p.held != nil {
		dst.InternalPreservePressedGroup(widgetseal.Token{}, p.held)
	}
}

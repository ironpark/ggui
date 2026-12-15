package pixeltest_test

import (
	"image/color"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// cells is a grid of cells whose colors change with no signal written, as
// a terminal's do: whoever changes one asks for it with RepaintRect.
type cells struct {
	widgetseal.Impl
	cols, rows int
	size, gap  float64
	color      []color.RGBA
	at         ggui.Point
}

func (c *cells) Layout(cs ggui.Constraints, _ ggui.Env) ggui.Size {
	return cs.Constrain(ggui.Sz(float64(c.cols)*(c.size+c.gap), float64(c.rows)*(c.size+c.gap)))
}

func (c *cells) Paint(dst *ggui.Canvas, r ggui.Rect) {
	c.at = r.Origin
	for i, col := range c.color {
		dst.FillRect(c.cell(i), col)
	}
}

func (c *cells) cell(i int) ggui.Rect {
	x, y := i%c.cols, i/c.cols
	return ggui.Rct(c.at.Add(ggui.Pt(float64(x)*(c.size+c.gap), float64(y)*(c.size+c.gap))), ggui.Sz(c.size, c.size))
}

func newCells(cols, rows int) *cells {
	c := &cells{cols: cols, rows: rows, size: 12, gap: 8, color: make([]color.RGBA, cols*rows)}
	for i := range c.color {
		c.color[i] = gray
	}
	return c
}

// Cells changed far apart, more of them than a frame paints regions, are
// painted in part, the nearest together, and show what a whole frame does.
func TestScatteredRepaintsArePaintedInPart(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed []int
		inPart  bool
	}{
		// Ten cells apart across a 30×20 grid: more regions than a frame
		// paints, far less than the window together.
		{"ten", []int{0, 15, 29, 150, 165, 179, 570, 585, 599, 300}, true},
		// More than a frame keeps apart: still shown as whole shows them.
		{"forty", func() []int {
			var out []int
			for i := range 40 {
				out = append(out, (i*137)%600)
			}
			return out
		}(), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames := sameAsWhole(t, ggui.Sz(600, 400), func() (ggui.Builder, func(*ggui.WindowProbe)) {
				c := newCells(30, 20)
				return func() ggui.Widget { return topLeft(c) }, func(p *ggui.WindowProbe) {
					for _, i := range tc.changed {
						c.color[i] = red
						p.Window().RepaintRect(c.cell(i))
					}
				}
			})
			if fr := frames[0]; tc.inPart && fr.Painted != ggui.FramePartial {
				t.Fatalf("the change was painted %v within %v, want in part", fr.Painted, fr.Damage)
			}
		})
	}
}

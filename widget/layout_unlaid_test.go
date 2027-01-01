package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestUnlaidPaint(t *testing.T) {
	t.Parallel()
	painted := 0
	child := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) { painted++ })
	stack := Stack(child).Under(child)
	stack.Layout(ggui.Tight(ggui.Sz(100, 100)), ggui.Env{})
	stack.Over(child)
	for _, tc := range []struct {
		name string
		w    interface{ Paint(*ggui.Canvas, ggui.Rect) }
	}{
		{"ColumnWidget", Column(child)},
		{"RowWidget", Row(child)},
		{"WrapWidget", Wrap(child)},
		{"GridWidget", Grid(1, child)},
		{"StackWidget", Stack(child)},
		{"StackWidget.Under", Stack().Under(child)},
		{"StackWidget.Over", Stack().Over(child)},
		{"StackWidget.Over", stack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if reactive.Debug {
				defer func() {
					msg := fmt.Sprint(recover())
					if !strings.Contains(msg, tc.name) || !strings.Contains(msg, "children=1, laid=0") {
						t.Errorf("unexpected unlaid paint diagnostic: %s", msg)
					}
				}()
			}
			tc.w.Paint(&ggui.Canvas{}, ggui.Rect{Size: ggui.Sz(100, 100)})
		})
	}
	if painted != 0 {
		t.Errorf("painted %d children before rejecting incomplete geometry", painted)
	}
}

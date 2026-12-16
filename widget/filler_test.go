package widget

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// filler is a leaf with no size of its own along axes, 2 wide and 2 tall
// on the others, with a baseline 3 from its top.
type filler struct {
	widgetseal.Impl
	axes ggui.Axes
}

func (f *filler) GGUIFills(widgetseal.Token, ggui.Env) ggui.Axes { return f.axes }

func (f *filler) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	s := ggui.Sz(2, 2)
	if f.axes&ggui.AxisX != 0 && !math.IsInf(c.MaxW, 1) {
		s.W = c.MaxW
	}
	if f.axes&ggui.AxisY != 0 && !math.IsInf(c.MaxH, 1) {
		s.H = c.MaxH
	}
	return c.Constrain(s)
}

func (f *filler) Paint(*ggui.Canvas, ggui.Rect) {}

func (f *filler) Baseline() (float64, bool) { return 3, true }

var fillerKey = ggui.NewEnvKey[bool]("widget.fillerKey")

// envFiller fills its axes only under an Env with fillerKey set.
type envFiller struct{ filler }

func (f *envFiller) GGUIFills(_ widgetseal.Token, env ggui.Env) ggui.Axes {
	if on, _ := env.Get(fillerKey); on {
		return f.axes
	}
	return ggui.AxisNone
}

// A Box fills what its child fills, but for an axis it sets its own size
// on, and asks its child under the Env it was reached under.
func TestBoxFillsWhatItsChildFills(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		w    ggui.Widget
		want ggui.Axes
	}{
		{"padding", Padding(&filler{axes: ggui.AxisY}, 0, 6), ggui.AxisY},
		{"nested boxes", Box(Padding(&filler{axes: ggui.AxisBoth}, 4)), ggui.AxisBoth},
		{"own height", Box(&filler{axes: ggui.AxisY}).Height(20), ggui.AxisNone},
		{"own width", Box(&filler{axes: ggui.AxisBoth}).Width(20), ggui.AxisY},
		{"own size", Box(&filler{axes: ggui.AxisBoth}).Size(20, 20), ggui.AxisNone},
		{"bound height", Box(&filler{axes: ggui.AxisY}).BindHeight(ggui.State(20.)), ggui.AxisNone},
		{"auto height again", Box(&filler{axes: ggui.AxisY}).Height(20).AutoHeight(), ggui.AxisY},
		{"min height", Box(&filler{axes: ggui.AxisY}).MinHeight(60), ggui.AxisNone},
		{"min width", Box(&filler{axes: ggui.AxisBoth}).MinWidth(100).MaxWidth(100), ggui.AxisY},
		{"zero min height", Box(&filler{axes: ggui.AxisY}).MinHeight(0), ggui.AxisY},
		{"max height only", Box(&filler{axes: ggui.AxisY}).MaxHeight(30), ggui.AxisY},
		{"plain child", Padding(Text("a"), 4), ggui.AxisNone},
		{"env inside", Box(ggui.Provide(fillerKey, true, &envFiller{filler{axes: ggui.AxisX}})), ggui.AxisX},
		{"env outside", ggui.Provide(fillerKey, true, Box(&envFiller{filler{axes: ggui.AxisX}})), ggui.AxisX},
		{"no env", Box(&envFiller{filler{axes: ggui.AxisX}}), ggui.AxisNone},
	} {
		if got := ggui.InternalFillsIn(tc.w, ggui.Env{}, widgetseal.Token{}); got != tc.want {
			t.Errorf("%s: fills %v, want %v", tc.name, got, tc.want)
		}
	}
}

package ui_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// nodeRects draws w at the top left of a window and returns where the first
// widget of each name was painted.
func nodeRects(t *testing.T, w ggui.Widget) map[string]ggui.Rect {
	t.Helper()
	p := ggui.NewProbe(widget.Align(w).At(0, 0), ggui.Sz(300, 200))
	defer p.Close()
	rects := map[string]ggui.Rect{}
	p.OnInspect(func(f *inspect.Frame) {
		for i := range f.Nodes {
			n := f.Describe(i)
			if _, seen := rects[n.Name]; !seen {
				rects[n.Name] = n.Rect
			}
		}
	})
	p.Frame()
	return rects
}

func midY(r ggui.Rect) float64 { return r.Origin.Y + r.Size.H/2 }
func midX(r ggui.Rect) float64 { return r.Origin.X + r.Size.W/2 }

// A one-line field draws its text in the middle of its height, natural or
// stretched, and its baseline is the text's. The text was drawn at the top
// padding, two pixels high in a field of its own height.
func TestTextFieldCentersItsLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		field *ui.TextFieldWidget
		h     float64 // the height given, or 0 for the field's own
		want  float64
	}{
		{"natural", ui.TextField(ggui.State("hi")), 0, 32},
		{"stretched", ui.TextField(ggui.State("hi")), 40, 40},
		{"placeholder", ui.TextField(ggui.State("")).Placeholder("Name"), 0, 32},
		{"ghost", ui.TextField(ggui.State("hi")).Ghost(), 40, 40},
		{"shorter than its line", ui.TextField(ggui.State("hi")), 24, 24},
	} {
		var w ggui.Widget = tc.field
		if tc.h > 0 {
			w = widget.Box(w).Size(160, tc.h)
		}
		rects := nodeRects(t, w)
		field, input := rects["TextField"], rects["TextInput"]
		if field.Size.H != tc.want {
			t.Errorf("%s: the field is %v tall, want %v", tc.name, field.Size.H, tc.want)
		}
		if math.Abs(midY(input)-midY(field)) > .01 {
			t.Errorf("%s: the text's middle is at %v, the field's at %v", tc.name, midY(input), midY(field))
		}
		got, ok := tc.field.Baseline()
		own, _ := tc.field.Input().Baseline()
		if want := input.Origin.Y - field.Origin.Y + own; !ok || math.Abs(got-want) > .01 {
			t.Errorf("%s: baseline %v (%v), the text's is at %v", tc.name, got, ok, want)
		}
	}
}

// A TextArea's text starts at the top, however tall the field.
func TestTextAreaKeepsItsTextAtTheTop(t *testing.T) {
	t.Parallel()
	natural := nodeRects(t, ui.TextArea(ggui.State("hi")))["TextInput"]
	stretched := nodeRects(t, widget.Box(ui.TextArea(ggui.State("hi"))).Size(160, 150))["TextInput"]
	if natural.Origin.Y != stretched.Origin.Y || natural.Origin.Y > 12 {
		t.Errorf("the text starts at %v, and at %v in a stretched field, want both at the padding", natural.Origin.Y, stretched.Origin.Y)
	}
}

// A key cap draws its label in its middle, both ways, whether the cap is as
// wide as its least or as its label.
func TestKbdCentersItsLabel(t *testing.T) {
	t.Parallel()
	for _, label := range []string{"K", "Ctrl+T"} {
		rects := nodeRects(t, ui.Kbd(label))
		capRect, text := rects["Kbd"], rects["Text"]
		if capRect.Size.H != 20 {
			t.Errorf("%q: the cap is %v tall, want 20", label, capRect.Size.H)
		}
		if math.Abs(midY(text)-midY(capRect)) > .01 || math.Abs(midX(text)-midX(capRect)) > .01 {
			t.Errorf("%q: the label's middle is at (%v, %v), the cap's at (%v, %v)", label, midX(text), midY(text), midX(capRect), midY(capRect))
		}
	}
}

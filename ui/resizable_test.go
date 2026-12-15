package ui_test

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestResizableCaptureLimitsAndKeyboard(t *testing.T) {
	t.Parallel()
	fraction := ggui.State(.5)
	r := ui.Resizable(fraction, widget.EmptyBox(), widget.EmptyBox()).WithHandle().MinSizes(40, 60)
	p := ggui.NewProbe(r, ggui.Sz(201, 100)) // 200 for the panes and the divider's line
	defer p.Close()
	at := find(t, p, ggui.RoleSeparator, "Resize panels").Center()
	p.Press(at)
	p.Move(ggui.Pt(300.0, at.Y))
	p.Move(ggui.Pt(400.0, at.Y))
	p.Release(ggui.Pt(400.0, at.Y))
	if math.Abs(reactive.Peek(fraction)-.7) > 1e-9 {
		t.Fatal("drag did not clamp to second minimum", reactive.Peek(fraction))
	}
	p.Type(ggui.Mods{}, ggui.KeyHome)
	if math.Abs(reactive.Peek(fraction)-.2) > 1e-9 {
		t.Fatal("keyboard focus lost while handle moved", reactive.Peek(fraction))
	}
	p.Type(ggui.Mods{Shift: true}, ggui.KeyArrowRight)
	if math.Abs(reactive.Peek(fraction)-.3) > 1e-9 {
		t.Fatal("keyboard step failed", reactive.Peek(fraction))
	}
	reactive.Set(fraction, .9)
	p.Frame()
	rect := find(t, p, ggui.RoleSeparator, "Resize panels").Rect
	// The divider's line is at 140, and it is grabbed 4 either side of its middle.
	if math.Abs(rect.Origin.X-136.5) > 1e-9 || reactive.Peek(fraction) != .9 {
		t.Fatal("external value not clamped for display", rect, reactive.Peek(fraction))
	}
	p.Resize(ggui.Sz(51, 40))
	p.Frame()
	rect = find(t, p, ggui.RoleSeparator, "Resize panels").Rect
	if math.Abs(rect.Origin.X-16.5) > 1e-9 {
		t.Fatal("overconstrained minima are not proportional", rect)
	}
	r.Disabled(true)
	p.Frame()
	if _, ok := p.Find("Resize panels"); ok {
		t.Fatal("disabled splitter takes input")
	}
}

func TestResizableVertical(t *testing.T) {
	t.Parallel()
	fraction := ggui.State(.5)
	p := ggui.NewProbe(ui.Resizable(fraction, widget.EmptyBox(), widget.EmptyBox()).Vertical().WithHandle(), ggui.Sz(100, 208))
	defer p.Close()
	p.Tap("Resize panels")
	// An arrow moves the divider 5%, react-resizable-panels' keyboard step.
	p.Type(ggui.Mods{}, ggui.KeyArrowDown)
	if math.Abs(reactive.Peek(fraction)-.55) > 1e-9 {
		t.Fatal(reactive.Peek(fraction))
	}
	p.Type(ggui.Mods{Shift: true}, ggui.KeyArrowUp)
	if math.Abs(reactive.Peek(fraction)-.45) > 1e-9 {
		t.Fatal("Shift+Up", reactive.Peek(fraction))
	}
	p.Type(ggui.Mods{}, ggui.KeyEnd)
	if reactive.Peek(fraction) != 1 {
		t.Fatal("vertical End failed")
	}
}

func TestResizableCapturesTouchDrag(t *testing.T) {
	t.Parallel()
	r := ui.Resizable(ggui.State(.5), widget.EmptyBox(), widget.EmptyBox()).Vertical()
	var capturer ggui.TouchDragCapturer = r
	if !capturer.CaptureTouchDrag() {
		t.Fatal("resize handle allows parent touch scrolling")
	}
	r.Disabled(true)
	if capturer.CaptureTouchDrag() {
		t.Fatal("disabled resize handle captures touch dragging")
	}
}

func TestResizableHairlineLetsThePanesMeet(t *testing.T) {
	t.Parallel()
	fraction := ggui.State(.5)
	var second ggui.Size
	p := ggui.NewProbe(ui.Resizable(fraction, widget.EmptyBox(), sizeOf(&second)).Hairline(), ggui.Sz(201, 100))
	defer p.Close()
	p.Frame()
	if second.W != 100 {
		t.Fatal("hairline divider takes more than its line", second)
	}
	// Grabbed a few pixels into the second pane.
	p.Press(ggui.Pt(104, 50))
	p.Move(ggui.Pt(124, 50))
	p.Release(ggui.Pt(124, 50))
	if math.Abs(reactive.Peek(fraction)-.6) > 1e-9 {
		t.Fatal("hairline divider not grabbed beside its line", reactive.Peek(fraction))
	}
}

// sizeOf lays out at the size it is given, noting it.
type sizeOfWidget struct {
	widgetseal.Impl
	to *ggui.Size
}

func sizeOf(to *ggui.Size) ggui.Widget { return &sizeOfWidget{to: to} }

func (s *sizeOfWidget) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	*s.to = c.Constrain(ggui.Size{})
	return *s.to
}

func (s *sizeOfWidget) Paint(*ggui.Canvas, ggui.Rect) {}

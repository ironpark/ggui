package ui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

func TestDisclosureHeightMotionAndLeavingInput(t *testing.T) {
	t.Parallel()
	for _, accordion := range []bool{false, true} {
		t.Run(pick(accordion, "accordion", "collapsible"), func(t *testing.T) {
			on := ggui.State(false)
			keys := ggui.State([]string{})
			clicked := 0
			body := widget.Box(Button("Inside", func(ggui.UI) { clicked++ })).Height(100)
			var w ggui.Widget
			if accordion {
				w = Accordion(keys, AccordionItem("a", "Reveal", body))
			} else {
				w = Collapsible(on, "Reveal", body)
			}
			var measured ggui.Size
			watch := ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size {
				measured = ggui.MeasureWidget(w, c, e)
				return measured
			}, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(w, r) })
			p := ggui.NewProbe(widget.Column(watch), ggui.Sz(320, 400))
			height := func() float64 { p.Frame(); return measured.H }
			defer p.Close()
			p.Advance(0)
			h0 := height()
			p.Tap("Reveal")
			p.Frame()
			p.Advance(50 * time.Millisecond)
			h1 := height()
			p.Advance(time.Second)
			h2 := height()
			if !(h0 < h1 && h1 < h2) {
				t.Fatalf("height must interpolate: %v %v %v", h0, h1, h2)
			}
			p.Tap("Reveal")
			p.Frame()
			if _, ok := p.Find("Inside"); ok {
				t.Fatal("leaving content accepts input")
			}
			p.Advance(50 * time.Millisecond)
			if h := height(); !(h > h0 && h < h2) {
				t.Fatalf("close height %v", h)
			}
			p.Advance(time.Second)
			if h := height(); h != h0 {
				t.Fatalf("closed height %v want %v", h, h0)
			}
			if clicked != 0 {
				t.Fatal("child activated")
			}
		})
	}
}

func TestDisclosureReducedMotionImmediate(t *testing.T) {
	t.Parallel()
	keys := ggui.State([]string{})
	a := Accordion(keys, AccordionItem("a", "Reveal", widget.EmptyBox().Height(100)))
	var measured ggui.Size
	watch := ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size { measured = a.Layout(c, e); return measured }, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(a, r) })
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(watch)), ggui.Sz(320, 400))
	height := func() float64 { p.Frame(); return measured.H }
	defer p.Close()
	h0 := height()
	p.Tap("Reveal")
	h1 := height()
	if h1 < h0+100 {
		t.Fatal("reduced motion should open immediately")
	}
	p.Tap("Reveal")
	if height() != h0 {
		t.Fatal("reduced motion should close immediately")
	}
}

func TestDialogOpenCloseReopenLifecycle(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, Dialog("Motion", Button("Inside", nil)))
		return ggui.Empty()
	}), ggui.Sz(500, 400))
	defer p.Close()
	p.Frame()
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.Find("Inside"); !ok {
		t.Fatal("open dialog button not found")
	}
	reactive.Set(open, false)
	p.Frame()
	if _, ok := p.Find("Inside"); ok {
		t.Fatal("closed dialog still accepts input")
	}
	reactive.Set(open, true)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Motion"); !ok {
		t.Fatal("reopened dialog not visible")
	}
	reactive.Set(open, false)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Motion"); ok {
		t.Fatal("closed dialog remained in semantics")
	}
}

func TestDisabledSliderAndTabsIgnoreDirectInput(t *testing.T) {
	t.Parallel()
	value := ggui.State(.5)
	slider := Slider(value, 0, 1).Disabled(true)
	selected := ggui.State(0)
	tabs := Tabs(selected, Tab("One", widget.Text("1")), Tab("Two", widget.Text("2"))).Disabled(true)
	p := ggui.NewProbe(widget.Column(slider, tabs), ggui.Sz(320, 200))
	defer p.Close()
	p.Frame()
	slider.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyArrowRight})
	slider.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerDown, Button: ggui.MouseButtonLeft, Pos: ggui.Pt(300, 10)})
	tabs.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyArrowRight})
	if reactive.Get(value) != .5 || reactive.Get(selected) != 0 {
		t.Fatal("disabled control changed")
	}
}

func TestHoverCardBridgeAndNarrowViewport(t *testing.T) {
	t.Parallel()
	h := HoverCard(Button("Preview", nil), Button("Preview action", nil)).Width(400)
	p := ggui.NewProbe(widget.Column(h), ggui.Sz(180, 300))
	defer p.Close()
	p.Advance(0)
	anchor, _ := p.Find("Preview")
	p.Move(anchor.Center())
	p.Advance(time.Second)
	p.Advance(time.Second)
	item, ok := p.Find("Preview action")
	if !ok {
		t.Fatal("hover card did not open")
	}
	if h.size.W > 180 {
		t.Fatal("hover card exceeds viewport")
	}
	// Move through the vertical gap; both anchor and panel remain connected.
	p.Move(ggui.Pt(anchor.Center().X, anchor.Rect.Origin.Y+anchor.Rect.Size.H+1))
	p.Advance(time.Second)
	if _, ok := p.Find("Preview action"); !ok {
		t.Fatal("hover card closed while crossing the gap")
	}
	p.Move(item.Center())
	p.Advance(time.Second)
	if _, ok := p.Find("Preview action"); !ok {
		t.Fatal("hover card closed over content")
	}
	p.Move(ggui.Pt(-1, -1))
	p.Frame()
	p.Advance(300 * time.Millisecond)
	if _, ok := p.Find("Preview action"); ok {
		t.Fatal("leaving hover card accepts input")
	}
}

func TestFieldErrorPropagatesToInputChrome(t *testing.T) {
	t.Parallel()
	err := ggui.State("")
	input := TextField(ggui.State(""))
	group := InputGroup(BareTextInput(ggui.State("")))
	p := ggui.NewProbe(widget.Column(Field("Email", input).BindError(err), Field("Website", group).BindError(err)), ggui.Sz(320, 240))
	defer p.Close()
	p.Frame()
	if input.invalid || group.invalid {
		t.Fatal("valid fields marked invalid")
	}
	reactive.Set(err, "Required")
	p.Frame()
	if !input.invalid || !group.invalid {
		t.Fatal("error not propagated")
	}
	reactive.Set(err, "")
	p.Frame()
	if input.invalid || group.invalid {
		t.Fatal("error chrome retained after correction")
	}
}

func TestDisclosureStopsLayoutAfterSettling(t *testing.T) {
	t.Parallel()
	open := ggui.State([]string{})
	layouts := 0
	body := ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { layouts++; return c.Constrain(ggui.Sz(100, 100)) }, func(*ggui.Canvas, ggui.Rect) {})
	a := Accordion(open, AccordionItem("a", "Reveal", body))
	p := ggui.NewProbe(widget.Column(a), ggui.Sz(320, 300))
	defer p.Close()
	p.Advance(0)
	for range 20 {
		p.Frame()
	}
	if layouts != 0 {
		t.Fatal("closed content was measured")
	}
	p.Tap("Reveal")
	p.Frame()
	p.Advance(time.Second)
	p.Frame()
	settled := layouts
	for range 20 {
		p.Frame()
	}
	if layouts != settled {
		t.Fatalf("idle animation keeps invalidating layout: %d -> %d", settled, layouts)
	}
}

func TestTableRowSelectionMotion(t *testing.T) {
	t.Parallel()
	for _, reduced := range []bool{false, true} {
		selected := ggui.State(0)
		tbl := Table(ggui.State([]int{1}), func(v int) int { return v }, TextCol("ID", func(int) string { return "one" })).BindSelected(selected)
		row := tbl.row(1, ggui.State(1)).(*tableRow[int, int])
		var amount float64
		watch := ggui.FromFuncs(row.Layout, func(dst *ggui.Canvas, rc ggui.Rect) {
			dst.Paint(row, rc)
			if m, ok := dst.Retained(row.Anchor(rc), tableRowFillSlot); ok {
				amount = m.Value(ggui.Now())
			}
		})
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, reduced, watch), ggui.Sz(200, 40))
		p.Advance(0)
		p.Frame()
		reactive.Set(selected, 1)
		p.Frame()
		p.Advance(30 * time.Millisecond)
		p.Frame()
		if reduced && amount != 1 {
			t.Errorf("reduced motion: fill = %v", amount)
		}
		if !reduced && !(amount > 0 && amount < 1) {
			t.Errorf("selection should interpolate: %v", amount)
		}
		p.Advance(time.Second)
		p.Frame()
		if amount != 1 {
			t.Errorf("settled fill = %v", amount)
		}
		row.SetInert(true)
		reactive.Set(selected, 0)
		row.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyEnter})
		row.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerTap, Button: ggui.MouseButtonLeft})
		if reactive.Peek(selected) != 0 {
			t.Error("disabled row accepted input")
		}
		p.Close()
	}
}

func TestTooltipKeyboardFocusAndNarrowViewport(t *testing.T) {
	t.Parallel()
	input := widget.TextInput(ggui.State("")).Name("Editor")
	tip := Tooltip(input, "A longer explanation that must fit within a narrow window.")
	p := ggui.NewProbe(tip, ggui.Sz(100, 200))
	defer p.Close()
	p.Advance(0)
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Frame()
	p.Advance(time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleText, "A longer explanation that must fit within a narrow window."); !ok {
		t.Fatal("keyboard focus does not reveal tooltip")
	}
	size := tip.effect.Layout(ggui.Loose(ggui.Sz(100, ggui.Unbounded)), tip.env)
	if size.W > 100 {
		t.Fatalf("tooltip overflows: %v", size)
	}
}

// A tooltip floating over a focused editor, as an overlay does, is not
// focused by it: it opens on hover alone.
func TestTooltipOverAFocusedWidgetStaysClosed(t *testing.T) {
	t.Parallel()
	input := widget.TextInput(ggui.State("")).Name("Editor")
	badge := Tooltip(widget.Box(widget.Text("badge")).Size(40, 20), "Over the editor")
	p := ggui.NewProbe(widget.Stack(widget.Box(input).Size(200, 100), widget.Padding(badge, 13.7, 10.3)), ggui.Sz(200, 100))
	defer p.Close()
	p.Advance(0)
	p.Type(ggui.Mods{}, ggui.KeyTab)
	p.Frame()
	p.Advance(time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleText, "Over the editor"); ok {
		t.Fatal("the editor's focus opened a tooltip floating over it")
	}
	p.Move(ggui.Pt(30, 22))
	p.Frame()
	p.Advance(time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleText, "Over the editor"); !ok {
		t.Fatal("hover no longer opens it")
	}
}

func TestDialogTopHoldsItsPanelAsItGrows(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	tall := ggui.State(false)
	body := ggui.Reactive(func() ggui.Widget {
		return widget.Box(Button("Inside", nil)).Height(pick(reactive.Get(tall), 200.0, 60.0))
	})
	p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(open, Dialog("", body).Name("TopDlg").Compact().Top(80))
		return ggui.Empty()
	}), ggui.Sz(500, 400))
	defer p.Close()
	p.Frame()
	panelRect := func(p *ggui.Probe) ggui.Rect {
		n, ok := p.Semantics().Find(ggui.RoleDialog, "TopDlg")
		if !ok {
			t.Fatal("TopDlg not found")
		}
		return n.Rect
	}
	if y := panelRect(p).Origin.Y; y != 80 {
		t.Fatalf("short panel at %v", y)
	}
	reactive.Set(tall, true)
	p.Frame()
	if y := panelRect(p).Origin.Y; y != 80 {
		t.Fatalf("tall panel at %v", y)
	}
	// A panel taller than the room below its top rises to fit.
	p2 := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(ggui.State(true), Dialog("", widget.Box(Button("Inside", nil)).Height(200)).Name("TopDlg").Compact().Top(300))
		return ggui.Empty()
	}), ggui.Sz(500, 400))
	defer p2.Close()
	p2.Frame()
	if r := panelRect(p2); r.Origin.Y+r.Size.H > 400 {
		t.Fatalf("panel %v leaves the window", r)
	}
	// Top(0) centers vertically again.
	p3 := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(ggui.State(true), Dialog("", widget.Box(Button("Inside", nil)).Height(200)).Name("TopDlg").Compact().Top(0))
		return ggui.Empty()
	}), ggui.Sz(500, 400))
	defer p3.Close()
	p3.Frame()
	if r := panelRect(p3); r.Origin.Y != (400-r.Size.H)/2 {
		t.Fatalf("Top(0) left the panel at %v", r)
	}
}

func TestProgressSemanticsUseTargetDuringMotion(t *testing.T) {
	t.Parallel()
	for _, ring := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			value := ggui.State(.2)
			var w ggui.Widget = Progress(value)
			if ring {
				w = ProgressRing(value)
			}
			p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, reduced, w), ggui.Sz(200, 40))
			p.Advance(0)
			p.Frame()
			for _, target := range []float64{.8, -.5, 1.5} {
				reactive.Set(value, target)
				p.Frame()
				p.Advance(30 * time.Millisecond)
				n, ok := p.Semantics().Find(ggui.RoleProgress, "")
				if !ok || n.Now != clamp(target, 0, 1) {
					t.Errorf("ring=%v reduced=%v: accessible progress=%v, target=%v", ring, reduced, n.Now, target)
				}
			}
			p.Close()
		}
	}
}

func TestDisclosureHoverMotion(t *testing.T) {
	t.Parallel()
	for _, accordion := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			var w ggui.Widget
			var anchor func(ggui.Rect) ggui.Anchor
			if accordion {
				a := Accordion(ggui.State([]string{}), AccordionItem("a", "Reveal", widget.Text("Body")))
				w = a
				anchor = func(r ggui.Rect) ggui.Anchor {
					r.Size.H = a.heights[0]
					return a.headers[0].Anchor(r)
				}
			} else {
				c := Collapsible(ggui.State(false), "Reveal", widget.Text("Body"))
				w = c
				anchor = func(r ggui.Rect) ggui.Anchor {
					r.Size.H = c.headerH
					return c.inter.Anchor(r)
				}
			}
			var amount float64
			watch := ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size { return ggui.MeasureWidget(w, c, e) }, func(dst *ggui.Canvas, r ggui.Rect) {
				dst.Paint(w, r)
				if m, ok := dst.Retained(anchor(r), disclosureHoverSlot); ok {
					amount = m.Value(ggui.Now())
				}
			})
			p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, reduced, watch), ggui.Sz(300, 100))
			p.Advance(0)
			p.Frame()
			n, _ := p.Find("Reveal")
			p.Move(n.Center())
			p.Frame()
			p.Advance(30 * time.Millisecond)
			p.Frame()
			if reduced && amount != 1 || !reduced && !(amount > 0 && amount < 1) {
				t.Errorf("accordion=%v reduced=%v: hover=%v", accordion, reduced, amount)
			}
			p.Move(ggui.Pt(-1, -1))
			p.Frame()
			p.Advance(time.Second)
			p.Frame()
			if amount != 0 {
				t.Errorf("hover did not settle after leaving: %v", amount)
			}
			p.Close()
		}
	}
}

// A row of a table that does not select still shows the pointer over it,
// over a button in one of its cells too, and stops once it leaves.
func TestTableRowHoverEndsAsThePointerLeaves(t *testing.T) {
	t.Parallel()
	tbl := Table(ggui.State([]int{1}), func(v int) int { return v },
		TextCol("ID", func(int) string { return "one" }),
		Col("Act", func(ggui.Readable[int]) ggui.Widget { return Button("Go", func(ggui.UI) {}) }))
	row := tbl.row(1, ggui.State(1)).(*tableRow[int, int])
	p := ggui.NewProbe(widget.Column(row, widget.EmptyBox().Size(200, 40)), ggui.Sz(300, 120))
	defer p.Close()
	go_, ok := p.FindRole(ggui.RoleButton, "Go")
	if !ok {
		t.Fatal("no button in the row")
	}
	p.Move(ggui.Pt(5, go_.Center().Y))
	if !row.Hovered {
		t.Fatal("the row is not hovered under the pointer")
	}
	p.Move(go_.Center())
	if !row.Hovered {
		t.Fatal("the row is not hovered over its cell's button")
	}
	p.Move(ggui.Pt(5, 110))
	if row.Hovered {
		t.Fatal("the row is still hovered after the pointer left it")
	}
}

func TestKeyboardTooltipStaysOpenDuringPartialPaint(t *testing.T) {
	tip := Tooltip(Button("Agent", func(ggui.UI) {}), "Switch agent")
	p := ggui.NewWindowProbe(func() ggui.Widget { return widget.Center(tip) }, ggui.Sz(640, 320))
	defer p.Close()
	p.Step(0)
	p.Key("tab")
	partial := false
	for i := range 60 {
		frame := p.Step(16 * time.Millisecond)
		partial = partial || frame.Painted == ggui.FramePartial
		if !tip.open {
			t.Fatalf("focused tooltip closed on frame %d (%v)", i, frame.Painted)
		}
		if !frame.Next {
			break
		}
		if i == 59 {
			t.Fatal("tooltip never settled")
		}
	}
	if !partial {
		t.Fatal("expected a partial paint during tooltip reveal")
	}
	p.Key("escape")
	p.Step(16 * time.Millisecond)
	if tip.open {
		t.Fatal("Escape did not dismiss the focused tooltip")
	}
}

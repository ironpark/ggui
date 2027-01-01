package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// CollapsibleWith folds its content under a trigger of the caller's own.
func TestCollapsibleWithTogglesFromItsTrigger(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	c := ui.CollapsibleWith(open, widget.Text("Filters"), ui.Button("Apply", nil)).Name("Filters")
	p := ggui.NewProbe(widget.Column(c), ggui.Sz(300, 300))
	defer p.Close()
	if _, ok := p.FindRole(ggui.RoleButton, "Apply"); ok {
		t.Fatal("closed content takes input")
	}
	p.Tap("Filters")
	p.Advance(time.Second)
	if !reactive.Peek(open) || c.Progress() != 1 {
		t.Fatalf("open %v, progress %v", reactive.Peek(open), c.Progress())
	}
	if _, ok := p.FindRole(ggui.RoleButton, "Apply"); !ok {
		t.Fatal("open content is not there")
	}
	if n, _ := p.Semantics().Find(ggui.RoleDisclosure, "Filters"); n.Expanded != ggui.Expandable(true) {
		t.Fatalf("the disclosure says %+v", n.Expanded)
	}
}

// A disclosure's header is hovered over itself, not over a control in the
// body it reveals, though the body is painted inside the header's region.
func TestACollapsiblesHeaderIsNotHoveredOverItsBody(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	applyHovered := false
	applyTapped := 0
	apply := widget.Within(ui.Button("Apply", func(ggui.UI) { applyTapped++ })).
		OnHover(func(on bool) { applyHovered = on })
	// Give the header and body different cursors to expose any overlap.
	th := theme.Default().Set(ui.ControlCursorKey, ggui.CursorShapePointer)
	c := ui.Collapsible(open, "Filters", theme.ProvideStatic(theme.Default(), apply))
	p := ggui.NewProbe(theme.ProvideStatic(th, widget.Column(c)), ggui.Sz(300, 300))
	defer p.Close()
	p.Advance(time.Second)
	h, ok := p.FindRole(ggui.RoleDisclosure, "Filters")
	if !ok {
		t.Fatal("no header")
	}
	b, ok := p.FindRole(ggui.RoleButton, "Apply")
	if !ok {
		t.Fatal("no button in the body")
	}
	p.Move(ggui.Pt(h.Rect.Origin.X+10, h.Rect.Origin.Y+10))
	if p.Cursor() != ggui.CursorShapePointer || applyHovered {
		t.Fatalf("over header: cursor=%v applyHovered=%v; want pointer and false", p.Cursor(), applyHovered)
	}
	p.Move(b.Center())
	if p.Cursor() != ggui.CursorShapeDefault || !applyHovered {
		t.Fatalf("over the body's button: cursor=%v button hovered=%v; want default and true", p.Cursor(), applyHovered)
	}
	p.Click(b.Center())
	if applyTapped != 1 || !reactive.Peek(open) {
		t.Fatalf("clicking body button: applyTapped=%d open=%v; want 1 and true", applyTapped, reactive.Peek(open))
	}
}

// A section, or an accordion's, rebuilt while it opens, as a builder
// rebuilds what it made a moment after the click that opened it, folds on
// from where it had got instead of jumping open.
func TestASectionRebuiltWhileItOpensFoldsOn(t *testing.T) {
	type section struct {
		name  string
		build func(open ggui.Binding[bool]) ggui.Widget
	}
	body := func() ggui.Widget { return widget.EmptyBox().Size(80, 120) }
	for _, s := range []section{
		{"Collapsible", func(open ggui.Binding[bool]) ggui.Widget { return ui.Collapsible(open, "Details", body()) }},
		{"Collapsible with a Key", func(open ggui.Binding[bool]) ggui.Widget {
			return ui.Collapsible(open, "Details", body()).Key("details")
		}},
		{"Accordion", func(open ggui.Binding[bool]) ggui.Widget {
			keys := reactive.Bind(func() []string {
				if reactive.Get(open) {
					return []string{"details"}
				}
				return nil
			}, func(ks []string) { reactive.Set(open, len(ks) > 0) })
			return ui.Accordion(keys, ui.AccordionItem("details", "Details", body()))
		}},
	} {
		open := ggui.State(false)
		gen := ggui.State(0)
		var h float64
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ggui.Reactive(func() ggui.Widget {
				reactive.Get(gen)
				w := s.build(open)
				return widget.Align(ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size {
					size := ggui.MeasureWidget(w, c, e)
					h = size.H
					return size
				}, func(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(w, r) })).At(0, 0)
			})
		}, ggui.Sz(300, 400))
		p.Run(16*time.Millisecond, 10)
		closed := h
		reactive.Set(open, true)
		p.Step(16 * time.Millisecond)
		p.Step(16 * time.Millisecond)
		was := h
		reactive.Set(gen, 1)
		p.Step(16 * time.Millisecond)
		now := h
		p.Run(16*time.Millisecond, 60)
		full := h
		p.Close()
		if !(closed < was && was < full) {
			t.Fatalf("%s: %v closed, %v two frames on, %v open: not on its way", s.name, closed, was, full)
		}
		if now < was || now >= full {
			t.Fatalf("%s: %v after the rebuild, from %v, open at %v: it started over or jumped open", s.name, now, was, full)
		}
	}
}

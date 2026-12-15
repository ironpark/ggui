package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// openSheet mounts overlay o, open, on a 400x300 window.
func openSheet(t *testing.T, open ggui.Binding[bool], o ggui.Overlay) *ggui.Probe {
	t.Helper()
	p := ggui.NewProbe(presentOverlay(open, o), ggui.Sz(400, 300))
	t.Cleanup(p.Close)
	p.Frame()
	return p
}

func TestSheetSidesAnchorThePanelToTheirEdge(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		side  ui.SheetSide
		check func(r ggui.Rect) bool
	}{
		{"left", ui.SheetLeft, func(r ggui.Rect) bool { return r.Origin.X == 0 && r.Size.W == 150 && r.Size.H == 300 }},
		{"right", ui.SheetRight, func(r ggui.Rect) bool { return r.Origin.X+r.Size.W == 400 && r.Size.W == 150 }},
		{"top", ui.SheetTop, func(r ggui.Rect) bool { return r.Origin.Y == 0 && r.Size.H == 150 && r.Size.W == 400 }},
		{"bottom", ui.SheetBottom, func(r ggui.Rect) bool { return r.Origin.Y+r.Size.H == 300 && r.Size.H == 150 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := ui.Sheet(tc.side, widget.Text("body")).Name("Panel").Extent(150)
			p := openSheet(t, ggui.State(true), s)
			node, ok := p.Semantics().Find(ggui.RoleDialog, "Panel")
			if !ok || !tc.check(node.Rect) {
				t.Fatalf("panel at %v (found %v) is not anchored %s", node.Rect, ok, tc.name)
			}
		})
	}
}

func TestSheetThatIsNotDismissibleStillClosesOnEscape(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	closed := 0
	s := ui.Sheet(ui.SheetRight, ui.Button("Save", func(ggui.UI) {})).Title("Filters").Extent(200).Dismissible(false).OnDismiss(func() { closed++ })
	p := openSheet(t, open, s)
	p.Click(ggui.Pt(20, 150))
	if !reactive.Peek(open) || closed != 0 {
		t.Fatal("a click on the scrim closed a sheet that is not dismissible")
	}
	p.Click(ggui.Pt(390, 290)) // inside the panel, away from the button
	if !reactive.Peek(open) {
		t.Fatal("a click inside the panel closed it")
	}
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	if reactive.Peek(open) || closed != 1 {
		t.Fatalf("Escape left open=%v with %d OnDismiss calls, want closed once", reactive.Peek(open), closed)
	}
	p.Frame()
	if closed != 1 {
		t.Fatalf("OnDismiss ran %d times after close, want 1", closed)
	}
}

func TestSheetCompactDropsThePanelPadding(t *testing.T) {
	t.Parallel()
	x := func(compact bool) float64 {
		s := ui.Sheet(ui.SheetLeft, ui.Button("Save", func(ggui.UI) {})).Name("Panel").Extent(200)
		if compact {
			s = s.Compact()
		}
		p := openSheet(t, ggui.State(true), s)
		return find(t, p, ggui.RoleButton, "Save").Rect.Origin.X
	}
	if padded, flush := x(false), x(true); flush != 0 || padded <= 0 {
		t.Fatalf("content starts at x=%v padded and x=%v compact; want padding only without Compact", padded, flush)
	}
}

// A sheet that fills the window keeps its footer on screen when its content
// flexes, as a form in a Scroll under Expanded does: the content takes the
// room the footer leaves, rather than all of it.
func TestSheetFooterStaysBelowFlexingContent(t *testing.T) {
	t.Parallel()
	rows := make([]ggui.Widget, 40)
	for i := range rows {
		rows[i] = widget.EmptyBox().Height(30)
	}
	content := widget.Column(
		widget.Text("Form"),
		widget.Expanded(widget.Scroll(widget.Column(rows...))),
	).Stretch()
	s := ui.Sheet(ui.SheetRight, content).Name("Panel").Extent(200).
		Footer(ui.Button("Save", func(ggui.UI) {}))
	p := openSheet(t, ggui.State(true), s)
	panel, ok := p.Semantics().Find(ggui.RoleDialog, "Panel")
	if !ok {
		t.Fatal("no panel")
	}
	save, ok := p.Semantics().Find(ggui.RoleButton, "Save")
	if !ok {
		t.Fatal("no Save button")
	}
	r := save.Rect
	if r.Size.H < 20 || r.Origin.Y+r.Size.H > panel.Rect.Origin.Y+panel.Rect.Size.H+0.5 || r.Origin.Y < 150 {
		t.Fatalf("Save at %v in a panel at %v: the footer is not at the panel's foot", r, panel.Rect)
	}

	// Content shorter than the room leaves the footer at the foot too.
	short := ui.Sheet(ui.SheetRight, widget.Text("Short")).Name("Short").Extent(200).
		Footer(ui.Button("Done", func(ggui.UI) {}))
	p = openSheet(t, ggui.State(true), short)
	done, _ := p.Semantics().Find(ggui.RoleButton, "Done")
	panel, _ = p.Semantics().Find(ggui.RoleDialog, "Short")
	if bottom, foot := done.Rect.Origin.Y+done.Rect.Size.H, panel.Rect.Origin.Y+panel.Rect.Size.H; foot-bottom > 40 {
		t.Fatalf("Done ends at %v, far above the panel's foot at %v", bottom, foot)
	}
}

func TestRadioHandlesActionSelect(t *testing.T) {
	t.Parallel()
	choice := ggui.State("a")
	p := ggui.NewProbe(widget.Row(
		ui.Radio(choice, "a", "Alpha"),
		ui.Radio(choice, "b", "Beta"),
	), ggui.Sz(200, 40))
	defer p.Close()
	p.Frame()
	beta, ok := p.Semantics().Find(ggui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("Beta radio not found")
	}
	p.PerformAction(beta.ID, ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if got := reactive.Peek(choice); got != "b" {
		t.Fatalf("choice = %q after ActionSelect, want %q", got, "b")
	}
}

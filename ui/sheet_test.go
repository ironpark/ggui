package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// openSheet mounts s, open, on a 400x300 window and lets it slide in.
func openSheet(t *testing.T, s *ui.SheetWidget) *ggui.Probe {
	t.Helper()
	p := ggui.NewProbe(s, ggui.Sz(400, 300))
	t.Cleanup(p.Close)
	p.Frame()
	p.Advance(time.Second)
	return p
}

func TestSheetSidesAnchorThePanelToTheirEdge(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		side  func(*ui.SheetWidget) *ui.SheetWidget
		check func(r ggui.Rect) bool
	}{
		{"left", (*ui.SheetWidget).Left, func(r ggui.Rect) bool { return r.Origin.X == 0 && r.Size.W == 150 && r.Size.H == 300 }},
		{"right", (*ui.SheetWidget).Right, func(r ggui.Rect) bool { return r.Origin.X+r.Size.W == 400 && r.Size.W == 150 }},
		{"top", (*ui.SheetWidget).Top, func(r ggui.Rect) bool { return r.Origin.Y == 0 && r.Size.H == 150 && r.Size.W == 400 }},
		{"bottom", (*ui.SheetWidget).Bottom, func(r ggui.Rect) bool { return r.Origin.Y+r.Size.H == 300 && r.Size.H == 150 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := tc.side(ui.Sheet(ggui.State(true), widget.Text("body")).Name("Panel").Size(150))
			p := openSheet(t, s)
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
	s := ui.Sheet(open, ui.Button("Save", func() {})).Title("Filters").Size(200).Dismissible(false).OnClose(func() { closed++ })
	p := openSheet(t, s)
	p.Click(ggui.Pt(20, 150))
	if !ggui.Untrack(open.Get) || closed != 0 {
		t.Fatal("a click on the scrim closed a sheet that is not dismissible")
	}
	p.Click(ggui.Pt(390, 290)) // inside the panel, away from the button
	if !ggui.Untrack(open.Get) {
		t.Fatal("a click inside the panel closed it")
	}
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	if ggui.Untrack(open.Get) || closed != 1 {
		t.Fatalf("Escape left open=%v with %d OnClose calls, want closed once", ggui.Untrack(open.Get), closed)
	}
	p.Advance(time.Second)
	if closed != 1 {
		t.Fatalf("OnClose ran %d times after the sheet slid out, want 1", closed)
	}
}

func TestSheetCompactDropsThePanelPadding(t *testing.T) {
	t.Parallel()
	x := func(compact bool) float64 {
		s := ui.Sheet(ggui.State(true), ui.Button("Save", func() {})).Name("Panel").Left().Size(200)
		if compact {
			s.Compact()
		}
		p := openSheet(t, s)
		return find(t, p, ggui.RoleButton, "Save").Rect.Origin.X
	}
	if padded, flush := x(false), x(true); flush != 0 || padded <= 0 {
		t.Fatalf("content starts at x=%v padded and x=%v compact; want padding only without Compact", padded, flush)
	}
}

func TestSheetBindNameFollowsItsReaderUntilNameReplacesIt(t *testing.T) {
	t.Parallel()
	name := ggui.State("Filters")
	s := ui.Sheet(ggui.State(true), widget.Text("body")).BindName(name)
	p := openSheet(t, s)
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Filters"); !ok {
		t.Fatalf("no dialog named Filters:\n%s", p.Semantics())
	}
	name.Set("Sorting")
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Sorting"); !ok {
		t.Fatalf("the name did not follow its reader:\n%s", p.Semantics())
	}
	s.Name("Fixed")
	name.Set("Ignored")
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Fixed"); !ok {
		t.Fatalf("Name did not detach the reader:\n%s", p.Semantics())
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
	s := ui.Sheet(ggui.State(true), content).Name("Panel").Size(200).
		Footer(ui.Button("Save", func() {}))
	p := openSheet(t, s)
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
	short := ui.Sheet(ggui.State(true), widget.Text("Short")).Name("Short").Size(200).
		Footer(ui.Button("Done", func() {}))
	p = openSheet(t, short)
	done, _ := p.Semantics().Find(ggui.RoleButton, "Done")
	panel, _ = p.Semantics().Find(ggui.RoleDialog, "Short")
	if bottom, foot := done.Rect.Origin.Y+done.Rect.Size.H, panel.Rect.Origin.Y+panel.Rect.Size.H; foot-bottom > 40 {
		t.Fatalf("Done ends at %v, far above the panel's foot at %v", bottom, foot)
	}
}

func TestOverlayHostsAreVacantAndAddNoFlowGap(t *testing.T) {
	t.Parallel()
	openDialog := ggui.State(false)
	dialog := ui.Dialog(openDialog, widget.Text("body")).Name("Dlg")
	alert := ui.AlertDialog(ggui.State(false), "Confirm", "Sure?")
	sheet := ui.Sheet(ggui.State(false), widget.Text("sheet")).Name("Sh")
	toaster := ui.NewToaster()

	for _, w := range []ggui.Widget{dialog, alert, sheet, toaster} {
		if !ggui.IsVacant(w) {
			t.Fatalf("%T is not Vacant", w)
		}
	}

	var topRect, bottomRect ggui.Rect
	track := func(dst *ggui.Rect) ggui.Widget {
		return ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(40, 20)) },
			func(_ *ggui.Canvas, r ggui.Rect) { *dst = r },
		)
	}
	col := widget.Column(track(&topRect), dialog, alert, sheet, toaster, track(&bottomRect)).Gap(16)
	p := ggui.NewProbe(col, ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	// Exactly one 16px gap between top (y=0..20) and bottom (y=36..56),
	// none for the four overlay hosts in between.
	if bottomRect.Origin.Y != 36 {
		t.Fatalf("bottom Y = %v (top = %v), want 36 (single gap without phantom overlay gaps)", bottomRect.Origin.Y, topRect)
	}

	// Opening the dialog while vacant still paints its overlay normally.
	openDialog.Set(true)
	p.Frame()
	p.Advance(time.Second)
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "Dlg"); !ok {
		t.Fatal("vacant Dialog did not paint its overlay when opened")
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
	p.PerformAction(beta.ID, ggui.Action{Kind: ggui.ActionSelect})
	if got := ggui.Untrack(choice.Get); got != "b" {
		t.Fatalf("choice = %q after ActionSelect, want %q", got, "b")
	}
}

func TestInlineSheetPreservesMotionAcrossRebuilds(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	rev := ggui.State(0)
	paints := 0

	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			_ = rev.Get()
			return widget.Column(
				widget.Text("page"),
				ui.Sheet(open, countPaints(widget.Text("drawer body"), &paints)).Name("InlineSheet").Size(200),
			)
		})
	}, ggui.Sz(480, 320))
	defer p.Close()
	p.Frame()
	p.Advance(time.Second)

	open.Set(false)
	rev.Set(1)
	p.Frame()
	paints = 0
	p.Advance(30 * time.Millisecond)
	if paints == 0 {
		t.Fatal("inline Sheet lost its exit animation across rebuild")
	}
	p.Advance(time.Second)
	paints = 0
	p.Frame()
	if paints != 0 {
		t.Fatalf("inline Sheet still painted (%d times) after exit animation completed", paints)
	}
	if _, ok := p.Semantics().Find(ggui.RoleDialog, "InlineSheet"); ok {
		t.Fatal("inline Sheet stayed visible after exit animation completed")
	}
}

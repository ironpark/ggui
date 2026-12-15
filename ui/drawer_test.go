package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestDrawerDismissesOnScrimAndReturnsFocus(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	closed := 0
	d := ui.Drawer(ui.DrawerBottom, widget.Text("Content")).Name("Details").Extent(200).OnDismiss(func() { closed++ })
	p := ggui.NewProbe(presentOverlay(open, d, ui.Button("Show", func(ggui.UI) { reactive.Set(open, true) })), ggui.Sz(400, 300))
	defer p.Close()
	p.Key("tab", "enter")
	p.Frame()
	panel, ok := p.Semantics().Find(ggui.RoleDialog, "Details")
	if !ok || panel.Rect.Origin.Y != 100 || panel.Rect.Size.H != 200 {
		t.Fatalf("drawer rect = %v (ok=%v), want y=100 h=200", panel.Rect, ok)
	}
	p.Click(ggui.Pt(10, 10)) // scrim above bottom drawer
	p.Frame()
	if reactive.Peek(open) || closed != 1 {
		t.Fatalf("dismiss open=%v closed=%d", reactive.Peek(open), closed)
	}
	p.Move(ggui.Pt(0, 0))
	if n, ok := p.Semantics().Focused(); !ok || n.Name != "Show" {
		t.Fatalf("focus not restored: %+v", n)
	}
	p.Frame()
	if closed != 1 {
		t.Fatal("duplicate close")
	}
}

func TestDrawerNonDismissibleStillClosesOnEscape(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	d := ui.Drawer(ui.DrawerBottom, widget.Text("Content")).Extent(160).Dismissible(false)
	p := openSheet(t, open, d)
	p.Click(ggui.Pt(10, 10))
	p.Frame()
	if !reactive.Peek(open) {
		t.Fatal("non-dismissible drawer closed on scrim click")
	}
	p.Key("escape")
	if reactive.Peek(open) {
		t.Fatal("Escape did not close drawer")
	}
}

func TestDrawerContentActionReceivesClicks(t *testing.T) {
	t.Parallel()
	open := ggui.State(true)
	clicks := 0
	d := ui.Drawer(ui.DrawerBottom, ui.Button("Save", func(ggui.UI) { clicks++ })).Extent(200)
	p := openSheet(t, open, d)
	p.Tap("Save")
	if clicks != 1 {
		t.Fatal("content button blocked")
	}
}

func TestDrawerSidesAnchorToConfiguredEdge(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		side  ui.DrawerSide
		check func(r ggui.Rect) bool
	}{
		{"bottom", ui.DrawerBottom, func(r ggui.Rect) bool { return r.Origin.Y+r.Size.H == 300 && r.Size.H == 120 }},
		{"top", ui.DrawerTop, func(r ggui.Rect) bool { return r.Origin.Y == 0 && r.Size.H == 120 }},
		{"left", ui.DrawerLeft, func(r ggui.Rect) bool { return r.Origin.X == 0 && r.Size.W == 120 }},
		{"right", ui.DrawerRight, func(r ggui.Rect) bool { return r.Origin.X+r.Size.W == 400 && r.Size.W == 120 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := ui.Drawer(tc.side, widget.Text("Body")).Name("Drw").Extent(120)
			p := openSheet(t, ggui.State(true), d)
			node, ok := p.Semantics().Find(ggui.RoleDialog, "Drw")
			if !ok || !tc.check(node.Rect) {
				t.Fatalf("drawer %s at %v (ok=%v)", tc.name, node.Rect, ok)
			}
		})
	}
}

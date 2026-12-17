package ui_test

import (
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// tabStrip is the strip of issue #50: tabs an app lays out itself from
// ghost buttons, with the current one reported as selected.
func tabStrip(current *ggui.StateValue[string], picks *int) ggui.Widget {
	tab := func(name string) ggui.Widget {
		on := ggui.Derived(func(r ggui.Read) bool { return r.Get(current) == name })
		return ui.Button(name, func(ggui.UI) { *picks++; reactive.Set(current, name) }).
			Ghost().Role(ggui.RoleTab).BindSelected(on)
	}
	return widget.Semantics(widget.Row(tab("Logs"), tab("Metrics")), ggui.RoleTabs, "Views")
}

func TestButtonRoleMakesATabNotATabHoldingAButton(t *testing.T) {
	t.Parallel()
	current, picks := ggui.State("Metrics"), 0
	p := ggui.NewProbe(tabStrip(current, &picks), ggui.Sz(300, 60))
	defer p.Close()

	tree := p.Semantics()
	logs, ok := tree.Find(ggui.RoleTab, "Logs")
	if !ok {
		t.Fatalf("no tab named Logs:\n%s", tree)
	}
	if _, ok := tree.Find(ggui.RoleButton, "Logs"); ok {
		t.Fatalf("a button named Logs is still in the tree:\n%s", tree)
	}
	parent := tree.At(logs.Parent)
	if parent.Role != ggui.RoleTabs || parent.Name != "Views" {
		t.Fatalf("the tab hangs under %s %q, want tabs \"Views\":\n%s", parent.Role, parent.Name, tree)
	}
	if len(logs.Children) != 0 {
		t.Fatalf("the tab holds %d nodes, want none:\n%s", len(logs.Children), tree)
	}
	if logs.Selected || logs.Checked != ggui.TriNone {
		t.Fatalf("Logs selected=%v checked=%v, want unselected and not checkable", logs.Selected, logs.Checked)
	}
	if logs.Actions&ggui.ActionSelect == 0 || logs.Actions&ggui.ActionPress == 0 {
		t.Fatalf("Logs actions = %v, want Select and Press", logs.Actions)
	}
	if !strings.Contains(tree.String(), `tabs "Views"`) {
		t.Fatalf("no tabs node in:\n%s", tree)
	}

	if _, ok := p.FindRole(ggui.RoleTab, "Logs"); !ok {
		t.Fatal(`FindRole(RoleTab, "Logs") found nothing`)
	}
	if _, ok := p.FindRole(ggui.RoleButton, "Logs"); ok {
		t.Fatal(`FindRole(RoleButton, "Logs") found the tab`)
	}
}

func TestButtonRoleTabActsOnEveryPath(t *testing.T) {
	t.Parallel()
	current, picks := ggui.State("Metrics"), 0
	p := ggui.NewProbe(tabStrip(current, &picks), ggui.Sz(300, 60))
	defer p.Close()

	p.Tap("Logs")
	if picks != 1 || reactive.Peek(current) != "Logs" {
		t.Fatalf("tap: picks = %d, current = %q", picks, reactive.Peek(current))
	}
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); !n.Selected {
		t.Fatalf("Logs is not selected after picking it:\n%s", p.Semantics())
	}
	if n, _ := p.FindSemantics(ggui.RoleTab, "Metrics"); n.Selected {
		t.Fatal("Metrics is still selected")
	}

	act(t, p, ggui.RoleTab, "Metrics", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if picks != 2 || reactive.Peek(current) != "Metrics" {
		t.Fatalf("select: picks = %d, current = %q", picks, reactive.Peek(current))
	}
	act(t, p, ggui.RoleTab, "Logs", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if picks != 3 || reactive.Peek(current) != "Logs" {
		t.Fatalf("press: picks = %d, current = %q", picks, reactive.Peek(current))
	}

	// The tap focused Logs; Tab moves on to Metrics, which the keyboard
	// then picks.
	p.Key("tab")
	if n, ok := p.Semantics().Focused(); !ok || n.Role != ggui.RoleTab || n.Name != "Metrics" {
		t.Fatalf("focus is on %s %q, want tab Metrics", n.Role, n.Name)
	}
	p.Key("space")
	if picks != 4 || reactive.Peek(current) != "Metrics" {
		t.Fatalf("space: picks = %d, current = %q", picks, reactive.Peek(current))
	}
	p.Key("shift+tab")
	p.Key("enter")
	if picks != 5 || reactive.Peek(current) != "Logs" {
		t.Fatalf("enter: picks = %d, current = %q", picks, reactive.Peek(current))
	}
}

func TestButtonSelectedLiteralDetachesTheBinding(t *testing.T) {
	t.Parallel()
	on := ggui.State(true)
	b := ui.Button("Logs", func(ggui.UI) {}).Role(ggui.RoleTab).BindSelected(on)
	p := ggui.NewProbe(b, ggui.Sz(200, 60))
	defer p.Close()
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); !n.Selected {
		t.Fatal("bound true, not selected")
	}
	reactive.Set(on, false)
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); n.Selected {
		t.Fatal("the binding went false and the tab stayed selected")
	}
	reactive.Set(on, true)
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); !n.Selected {
		t.Fatal("the binding went true again and the tab did not follow")
	}
	b.Selected(false)
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); n.Selected {
		t.Fatal("Selected(false) did not win over the binding")
	}
	reactive.Set(on, false)
	reactive.Set(on, true)
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); n.Selected {
		t.Fatal("the detached binding still drives Selected")
	}
}

func TestButtonSelectedTakesTheSelectAction(t *testing.T) {
	t.Parallel()
	taps := 0
	plain := ui.Button("Plain", func(ggui.UI) { taps++ })
	chosen := ui.Button("Chosen", func(ggui.UI) { taps++ }).Selected(true)
	p := ggui.NewProbe(widget.Row(plain, chosen), ggui.Sz(300, 60))
	defer p.Close()
	n, _ := p.FindSemantics(ggui.RoleButton, "Plain")
	if n.Actions&ggui.ActionSelect != 0 || n.Selected {
		t.Fatalf("a plain button offers Select or reports selected: %+v", n.Node)
	}
	act(t, p, ggui.RoleButton, "Plain", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if taps != 0 {
		t.Fatal("Select pressed a plain button")
	}
	n, _ = p.FindSemantics(ggui.RoleButton, "Chosen")
	if n.Actions&ggui.ActionSelect == 0 || !n.Selected {
		t.Fatalf("a selected button: %+v", n.Node)
	}
	act(t, p, ggui.RoleButton, "Chosen", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if taps != 1 {
		t.Fatalf("taps = %d, want 1", taps)
	}
}

func TestButtonEmptyRoleIsAButton(t *testing.T) {
	t.Parallel()
	b := ui.Button("Logs", func(ggui.UI) {}).Role(ggui.RoleTab)
	p := ggui.NewProbe(b, ggui.Sz(200, 60))
	defer p.Close()
	if _, ok := p.FindRole(ggui.RoleTab, "Logs"); !ok {
		t.Fatal("no tab")
	}
	b.Role("")
	if _, ok := p.FindRole(ggui.RoleButton, "Logs"); !ok {
		t.Fatal(`Role("") did not restore RoleButton`)
	}
	if _, ok := p.FindSemantics(ggui.RoleButton, "Logs"); !ok {
		t.Fatalf(`Role("") left no button node:\n%s`, p.Semantics())
	}
}

func TestToggleWithTabRoleIsSelectedNotChecked(t *testing.T) {
	t.Parallel()
	pressed := ggui.State(true)
	p := ggui.NewProbe(ui.Toggle(pressed, "Logs").Role(ggui.RoleTab), ggui.Sz(200, 60))
	defer p.Close()
	n, ok := p.FindSemantics(ggui.RoleTab, "Logs")
	if !ok {
		t.Fatalf("no tab:\n%s", p.Semantics())
	}
	if !n.Selected || n.Checked != ggui.TriNone {
		t.Fatalf("selected=%v checked=%v, want selected and not checkable", n.Selected, n.Checked)
	}
	if n.Actions&ggui.ActionSelect == 0 || n.Actions&ggui.ActionPress == 0 {
		t.Fatalf("actions = %v, want Select and Press", n.Actions)
	}
	act(t, p, ggui.RoleTab, "Logs", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if reactive.Peek(pressed) {
		t.Fatal("Select did not flip the toggle")
	}
	if n, _ := p.FindSemantics(ggui.RoleTab, "Logs"); n.Selected || n.Checked != ggui.TriNone {
		t.Fatalf("after Select: selected=%v checked=%v", n.Selected, n.Checked)
	}
	act(t, p, ggui.RoleTab, "Logs", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if !reactive.Peek(pressed) {
		t.Fatal("Press did not flip the toggle")
	}
}

func TestToggleKeepsCheckedAsAButton(t *testing.T) {
	t.Parallel()
	pressed := ggui.State(true)
	p := ggui.NewProbe(ui.Toggle(pressed, "Bold"), ggui.Sz(200, 60))
	defer p.Close()
	for _, want := range []bool{true, false} {
		reactive.Set(pressed, want)
		n, ok := p.FindSemantics(ggui.RoleButton, "Bold")
		if !ok {
			t.Fatal("no button")
		}
		if n.Selected != want || n.Checked != ggui.Tri(want) {
			t.Fatalf("pressed=%v: selected=%v checked=%v", want, n.Selected, n.Checked)
		}
		if n.Actions&ggui.ActionSelect != 0 {
			t.Fatalf("pressed=%v: a plain toggle offers Select", want)
		}
	}
}

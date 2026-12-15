package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// act performs kind on the first node with role and name.
func act(t *testing.T, p *ggui.Probe, role ggui.Role, name string, a ggui.SemanticsAction) {
	t.Helper()
	n, ok := p.Semantics().Find(role, name)
	if !ok {
		t.Fatalf("no %s named %q", role, name)
	}
	p.PerformAction(n.ID, a)
}

func TestActPressesThroughTheKeyPath(t *testing.T) {
	t.Parallel()
	taps := 0
	p := ggui.NewProbe(ui.Button("Save", func(ggui.UI) { taps++ }), ggui.Sz(200, 60))
	defer p.Close()
	act(t, p, ggui.RoleButton, "Save", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if taps != 1 {
		t.Fatalf("taps = %d, want 1", taps)
	}
}

func TestActLeavesDisabledControlsAlone(t *testing.T) {
	t.Parallel()
	taps := 0
	p := ggui.NewProbe(ui.Button("Save", func(ggui.UI) { taps++ }).Disabled(true), ggui.Sz(200, 60))
	defer p.Close()
	act(t, p, ggui.RoleButton, "Save", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if taps != 0 {
		t.Fatalf("a disabled button was pressed %d times", taps)
	}
}

func TestActStepsASlider(t *testing.T) {
	t.Parallel()
	value := ggui.State(5.0)
	committed := 0.0
	p := ggui.NewProbe(ui.Slider(value, 0, 10).Step(1).Name("Vol").OnCommit(func(v float64) { committed = v }), ggui.Sz(200, 40))
	defer p.Close()
	act(t, p, ggui.RoleSlider, "Vol", ggui.SemanticsAction{Kind: ggui.ActionIncrement})
	if reactive.Peek(value) != 6 || committed != 6 {
		t.Fatalf("value = %g, committed = %g, want 6", reactive.Peek(value), committed)
	}
	act(t, p, ggui.RoleSlider, "Vol", ggui.SemanticsAction{Kind: ggui.ActionDecrement})
	act(t, p, ggui.RoleSlider, "Vol", ggui.SemanticsAction{Kind: ggui.ActionDecrement})
	if reactive.Peek(value) != 4 {
		t.Fatalf("value = %g, want 4", reactive.Peek(value))
	}
	act(t, p, ggui.RoleSlider, "Vol", ggui.SemanticsAction{Kind: ggui.ActionSetValue, Num: 99})
	if reactive.Peek(value) != 10 {
		t.Fatalf("value = %g, want the range's top", reactive.Peek(value))
	}
}

func TestActExpandsAndCollapses(t *testing.T) {
	t.Parallel()
	open := ggui.State(false)
	p := ggui.NewProbe(ui.Collapsible(open, "More", widget.Text("body")), ggui.Sz(200, 200))
	defer p.Close()
	act(t, p, ggui.RoleDisclosure, "More", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if !reactive.Peek(open) {
		t.Fatal("expand did not open it")
	}
	// Expanding what is already open leaves it open, where a press would
	// have shut it again.
	act(t, p, ggui.RoleDisclosure, "More", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if !reactive.Peek(open) {
		t.Fatal("expanding an open disclosure closed it")
	}
	act(t, p, ggui.RoleDisclosure, "More", ggui.SemanticsAction{Kind: ggui.ActionCollapse})
	if reactive.Peek(open) {
		t.Fatal("collapse did not close it")
	}
}

func TestActOpensAndChoosesInASelect(t *testing.T) {
	t.Parallel()
	value := ggui.State(1)
	p := ggui.NewProbe(widget.Column(ui.Select(value).Options([]int{1, 2, 3}).Name("Count")), ggui.Sz(200, 300))
	defer p.Close()
	act(t, p, ggui.RoleSelect, "Count", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if n, _ := p.Semantics().Find(ggui.RoleSelect, "Count"); !n.Expanded.Open() {
		t.Fatal("the list did not open")
	}
	act(t, p, ggui.RoleOption, "3", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if reactive.Peek(value) != 3 {
		t.Fatalf("value = %d, want 3", reactive.Peek(value))
	}
}

func TestActSelectsATabAndARow(t *testing.T) {
	t.Parallel()
	sel := ggui.State(0)
	tabs := ui.Tabs(sel, ui.Tab("One", widget.Text("first")), ui.Tab("Two", widget.Text("second")))
	p := ggui.NewProbe(tabs, ggui.Sz(300, 200))
	defer p.Close()
	act(t, p, ggui.RoleTab, "Two", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if reactive.Peek(sel) != 1 {
		t.Fatalf("tab = %d, want 1", reactive.Peek(sel))
	}

	chosen := ggui.State("")
	table := ui.Table(ggui.State([]string{"Ada", "Alan"}), func(s string) string { return s },
		ui.TextCol("Name", func(s string) string { return s })).BindSelected(chosen)
	q := ggui.NewProbe(table, ggui.Sz(300, 200))
	defer q.Close()
	act(t, q, ggui.RoleRow, "Alan", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if reactive.Peek(chosen) != "Alan" {
		t.Fatalf("row = %q, want Alan", reactive.Peek(chosen))
	}
}

func TestActSetsATextFieldOutright(t *testing.T) {
	t.Parallel()
	value := ggui.State("Ada")
	p := ggui.NewProbe(ui.TextField(value).Name("Name"), ggui.Sz(200, 60))
	defer p.Close()
	act(t, p, ggui.RoleTextField, "Name", ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "Alan"})
	if reactive.Peek(value) != "Alan" {
		t.Fatalf("value = %q, want Alan", reactive.Peek(value))
	}
}

func TestActRunsAMenuItem(t *testing.T) {
	t.Parallel()
	ran := 0
	m := ui.Menu("File", ui.MenuItem("Open", func(ggui.UI) { ran++ }))
	p := ggui.NewProbe(widget.Column(m), ggui.Sz(200, 300))
	defer p.Close()
	act(t, p, ggui.RoleMenu, "File", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	act(t, p, ggui.RoleMenuItem, "Open", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if ran != 1 {
		t.Fatalf("the item ran %d times, want 1", ran)
	}
}

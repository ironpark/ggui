package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestBindDisabledFollowsSignalWithoutRebuild(t *testing.T) {
	t.Parallel()
	busy := ggui.State(false)
	taps := 0
	b := ui.Button("x", func(ggui.UI) { taps++ }).BindDisabled(busy)
	p := ggui.NewProbe(b, ggui.Sz(100, 40))
	p.Click(ggui.Pt(10, 10))
	reactive.Set(busy, true)
	p.Click(ggui.Pt(10, 10))
	if taps != 1 || !b.Describe().Disabled {
		t.Fatalf("taps = %d, disabled = %v; want 1 and true", taps, b.Describe().Disabled)
	}
}

// A bound name follows its signal on the next frame, and a Field's label
// does not replace it.
func TestBindNameFollowsSignalWithoutRebuild(t *testing.T) {
	t.Parallel()
	name := ggui.State("Remove Buy milk")
	b := ui.Button("×", nil).BindName(name)
	f := ui.Field("Label", ui.TextField(ggui.State("")).BindName(name))
	p := ggui.NewProbe(widget.Column(b, f), ggui.Sz(200, 120))
	defer p.Close()
	if _, ok := p.FindRole(ggui.RoleButton, "Remove Buy milk"); !ok {
		t.Fatal("button not found by its bound name")
	}
	if _, ok := p.FindRole(ggui.RoleTextField, "Remove Buy milk"); !ok {
		t.Fatal("the Field label replaced the bound name")
	}
	reactive.Set(name, "Remove Buy oat milk")
	if _, ok := p.Find("Remove Buy oat milk"); !ok {
		t.Fatal("name did not follow the signal")
	}
	if _, ok := p.Find("Remove Buy milk"); ok {
		t.Fatal("old name still registered")
	}
}

func TestSliderCommitsOnRelease(t *testing.T) {
	t.Parallel()
	v := ggui.State(0.0)
	changes, commits := 0, 0
	s := ui.Slider(v, 0, 100).OnChange(func(float64) { changes++ }).OnCommit(func(float64) { commits++ })
	p := ggui.NewProbe(s, ggui.Sz(200, 20))
	p.Press(ggui.Pt(50, 10))
	p.Move(ggui.Pt(80, 10))
	p.Move(ggui.Pt(120, 10))
	p.Release(ggui.Pt(120, 10))
	if changes < 2 || commits != 1 {
		t.Fatalf("changes = %d, commits = %d; want several and 1", changes, commits)
	}
}

func TestControlBindsToLens(t *testing.T) {
	t.Parallel()
	type prefs struct{ Dark bool }
	pv := ggui.State(prefs{})
	dark := pv.Lens(func(p prefs) bool { return p.Dark }, func(p prefs, v bool) prefs { p.Dark = v; return p })
	p := ggui.NewProbe(ui.Switch(dark, ""), ggui.Sz(100, 30))
	p.Click(ggui.Pt(5, 5))
	if !reactive.Peek(pv).Dark {
		t.Fatal("switch did not write through the lens")
	}
}

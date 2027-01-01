package ui_test

import (
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

// volumeMenu opens a menu with a slider between two actions.
func volumeMenu(t *testing.T, value ggui.Binding[float64], change func(ui.MenuSliderEntry) ui.MenuSliderEntry) *ggui.Probe {
	t.Helper()
	menu := ui.Menu("Sound",
		ui.MenuItem("Mute", nil),
		change(ui.MenuSlider("Volume", value, 0, 200)),
		ui.MenuItem("Settings", nil))
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(menu)), ggui.Sz(400, 300))
	t.Cleanup(p.Close)
	openMenu(p, "Sound")
	return p
}

func asIs(e ui.MenuSliderEntry) ui.MenuSliderEntry { return e }

func menuOpen(p *ggui.Probe) bool {
	_, ok := p.FindRole(ggui.RoleMenuItem, "Settings")
	return ok
}

func TestMenuSliderFollowsThePointer(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	commits := 0
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry {
		return e.OnCommit(func(float64) { commits++ })
	})
	row := find(t, p, ggui.RoleSlider, "Volume").Rect
	y := row.Origin.Y + row.Size.H - 14
	p.Press(ggui.Pt(row.Center().X, y))
	p.Move(ggui.Pt(row.Origin.X+row.Size.W, y))
	p.Release(ggui.Pt(row.Origin.X+row.Size.W, y))
	if got := reactive.Peek(value); got != 200 {
		t.Errorf("dragged to the end the value is %v, want 200", got)
	}
	if commits != 1 {
		t.Errorf("a drag committed %d times, want once", commits)
	}
	// The label is not part of the slider.
	p.Click(ggui.Pt(row.Origin.X+10, row.Origin.Y+6))
	if got := reactive.Peek(value); got != 200 {
		t.Errorf("a click on the label set the value to %v", got)
	}
	if !menuOpen(p) {
		t.Error("the slider closed the menu")
	}
}

func TestMenuSliderTakesTheArrowKeys(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	p := volumeMenu(t, value, asIs)
	p.Key("down", "down", "right")
	if got := reactive.Peek(value); got != 101 {
		t.Errorf("Right set the value to %v, want 101", got)
	}
	p.Key("shift+left")
	if got := reactive.Peek(value); got != 91 {
		t.Errorf("Shift+Left set the value to %v, want 91", got)
	}
	p.Key("enter")
	if !menuOpen(p) {
		t.Error("Enter on a slider closed the menu")
	}
	p.Key("down", "left")
	if got := reactive.Peek(value); got != 91 {
		t.Errorf("Left on the next row set the value to %v", got)
	}
}

func TestMenuSliderInASubmenuKeepsItOpen(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	menu := ui.Menu("Sound", ui.Submenu("Output", ui.MenuSlider("Volume", value, 0, 200), ui.MenuItem("Settings", nil)))
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(menu)), ggui.Sz(600, 300))
	t.Cleanup(p.Close)
	openMenu(p, "Sound")
	p.Key("down", "right", "left")
	if got := reactive.Peek(value); got != 99 || !menuOpen(p) {
		t.Errorf("Left set the value to %v with the submenu open: %v, want 99 and open", got, menuOpen(p))
	}
}

func TestMenuSliderDisabled(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry { return e.Disabled(true) })
	n, ok := p.Semantics().Find(ggui.RoleSlider, "Volume")
	if !ok || !n.Disabled {
		t.Fatalf("there is no disabled slider:\n%s", p.Semantics())
	}
	p.Click(ggui.Pt(n.Rect.Origin.X+n.Rect.Size.W-10, n.Rect.Origin.Y+n.Rect.Size.H-14))
	p.Key("down", "down", "right")
	if got := reactive.Peek(value); got != 100 {
		t.Errorf("a disabled slider set the value to %v", got)
	}
}

func TestMenuSliderDescribesItself(t *testing.T) {
	t.Parallel()
	value := ggui.State(40.0)
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry { return e.Name("Output volume") })
	n, ok := p.Semantics().Find(ggui.RoleSlider, "Output volume")
	if !ok {
		t.Fatalf("there is no slider of that name:\n%s", p.Semantics())
	}
	if n.Min != 0 || n.Max != 200 || n.Now != 40 {
		t.Errorf("it says %v in [%v, %v], want 40 in [0, 200]", n.Now, n.Min, n.Max)
	}
}

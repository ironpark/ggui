package ui_test

import (
	"math"
	"testing"
	"time"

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

func TestMenuSliderBindDisabledSyncsMidInteraction(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	disabled := ggui.State(false)
	commits := 0
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry {
		return e.BindDisabled(disabled).
			OnChange(func(float64) { reactive.Set(disabled, true) }).
			OnCommit(func(float64) { commits++ })
	})
	row := find(t, p, ggui.RoleSlider, "Volume").Rect
	y := row.Origin.Y + row.Size.H - 14
	p.Press(ggui.Pt(row.Origin.X+row.Size.W*0.25, y))
	afterPress := reactive.Peek(value)
	if afterPress == 100 {
		t.Fatal("press away from center did not change slider value")
	}
	// OnChange flipped BindDisabled to true before drag/release; drag and commit must stop.
	p.Move(ggui.Pt(row.Origin.X+row.Size.W, y))
	p.Release(ggui.Pt(row.Origin.X+row.Size.W, y))
	if got := reactive.Peek(value); got != afterPress || commits != 0 {
		t.Fatalf("mid-drag BindDisabled(true) did not stop interaction: value=%v (want %v), commits=%d", got, afterPress, commits)
	}

	// Re-enabling BindDisabled makes Act work immediately even before a new Layout.
	reactive.Set(disabled, false)
	p.Frame()
	act(t, p, ggui.RoleSlider, "Volume", ggui.SemanticsAction{Kind: ggui.ActionIncrement})
	if got := reactive.Peek(value); got != afterPress+1 {
		t.Fatalf("ActionIncrement after re-enabling BindDisabled gave %v, want %v", got, afterPress+1)
	}
}

func TestMenuSliderCloseMidDragResetsPressed(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	commits := 0
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry {
		return e.OnCommit(func(float64) { commits++ })
	})
	row := find(t, p, ggui.RoleSlider, "Volume").Rect
	y := row.Origin.Y + row.Size.H - 14
	// Start dragging the slider, then close the menu via Escape before releasing.
	p.Press(ggui.Pt(row.Center().X, y))
	beforeClose := reactive.Peek(value)
	p.Key("Escape")
	p.Release(ggui.Pt(row.Center().X, y))
	if commits != 0 {
		t.Fatalf("Escape mid-drag committed %d times, want 0", commits)
	}

	// Reopen and click only the label; stale Pressed state must not jump value or commit.
	openMenu(p, "Sound")
	row = find(t, p, ggui.RoleSlider, "Volume").Rect
	p.Click(ggui.Pt(row.Origin.X+10, row.Origin.Y+6))
	if got := reactive.Peek(value); got != beforeClose || commits != 0 {
		t.Fatalf("label click after reopen jumped value to %v (want %v) or committed %d times", got, beforeClose, commits)
	}
}

func TestMenuSliderSubmenuDragDoesNotCloseSubmenu(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	commits := 0
	menu := ui.Menu("Sound",
		ui.MenuItem("Mute", nil),
		ui.Submenu("Output",
			ui.MenuSlider("Volume", value, 0, 200).OnCommit(func(float64) { commits++ }),
			ui.MenuItem("Settings", nil),
		),
	)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(menu)), ggui.Sz(600, 300))
	t.Cleanup(p.Close)
	openMenu(p, "Sound")
	p.Key("down", "down", "right")
	p.Frame()

	row := find(t, p, ggui.RoleSlider, "Volume").Rect
	mute := find(t, p, ggui.RoleMenuItem, "Mute").Rect
	y := row.Origin.Y + row.Size.H - 14

	// Drag left past the submenu edge over the parent menu row and dwell past menuSubDelay.
	p.Press(ggui.Pt(row.Center().X, y))
	p.Move(mute.Center())
	p.Advance(200 * time.Millisecond)
	p.Release(mute.Center())

	if got := reactive.Peek(value); got != 0 {
		t.Fatalf("dragging submenu slider past left edge left value=%v, want 0", got)
	}
	if commits != 1 {
		t.Fatalf("submenu slider drag committed %d times, want 1", commits)
	}
	if !menuOpen(p) {
		t.Fatal("dragging submenu slider over parent row closed the submenu mid-drag")
	}

	// Escape still closes the submenu alone.
	p.Key("Escape")
	if menuOpen(p) {
		t.Fatal("Escape did not close submenu")
	}
	if _, ok := p.FindRole(ggui.RoleMenuItem, "Mute"); !ok {
		t.Fatal("Escape closed the parent menu instead of only the submenu")
	}
}

func TestMenuSliderInMenubarAndContextMenu(t *testing.T) {
	t.Parallel()
	t.Run("menubar", func(t *testing.T) {
		t.Parallel()
		value := ggui.State(50.0)
		commits := 0
		bar := ui.Menubar(
			ui.Menu("Audio", ui.MenuSlider("Volume", value, 0, 100).OnCommit(func(float64) { commits++ })),
			ui.Menu("View", ui.MenuItem("Zoom", nil)),
		)
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(bar)), ggui.Sz(400, 300))
		t.Cleanup(p.Close)
		p.Click(find(t, p, ggui.RoleMenu, "Audio").Center())
		p.Key("down", "right")
		if got := reactive.Peek(value); got != 51 {
			t.Fatalf("Right in Menubar MenuSlider gave %v, want 51", got)
		}
		if _, ok := p.FindRole(ggui.RoleMenuItem, "Zoom"); ok {
			t.Fatal("Right on Menubar MenuSlider switched to View menu")
		}
		// Dragging the slider over another menubar trigger must not switch menus mid-drag.
		row := find(t, p, ggui.RoleSlider, "Volume").Rect
		viewTrigger := find(t, p, ggui.RoleMenu, "View").Rect
		p.Press(ggui.Pt(row.Center().X, row.Origin.Y+row.Size.H-14))
		p.Move(viewTrigger.Center())
		p.Release(viewTrigger.Center())
		if _, ok := p.FindRole(ggui.RoleMenuItem, "Zoom"); ok {
			t.Fatal("dragging Menubar MenuSlider over View trigger switched menus mid-drag")
		}
		if commits < 2 {
			t.Fatalf("expected commits from key and drag, got %d", commits)
		}
	})

	t.Run("context menu", func(t *testing.T) {
		t.Parallel()
		value := ggui.State(20.0)
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true,
			ui.ContextMenu(ui.Button("Target", nil), ui.MenuSlider("Gain", value, 0, 100)),
		), ggui.Sz(400, 300))
		t.Cleanup(p.Close)
		p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
		p.Key("down", "right")
		if got := reactive.Peek(value); got != 21 {
			t.Fatalf("Right in ContextMenu MenuSlider gave %v, want 21", got)
		}
	})
}

func TestMenuSliderSemanticsActionsAndNoOpCommit(t *testing.T) {
	t.Parallel()
	value := ggui.State(100.0)
	commits := 0
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry {
		return e.Step(10).OnCommit(func(float64) { commits++ })
	})
	// ActionFocus moves menu highlight to the slider row so arrows drive it.
	act(t, p, ggui.RoleSlider, "Volume", ggui.SemanticsAction{Kind: ggui.ActionFocus})
	p.Key("right")
	if got := reactive.Peek(value); got != 110 || commits != 1 {
		t.Fatalf("ActionFocus + Right: value=%v commits=%d, want 110 and 1", got, commits)
	}
	act(t, p, ggui.RoleSlider, "Volume", ggui.SemanticsAction{Kind: ggui.ActionIncrement})
	if got := reactive.Peek(value); got != 120 || commits != 2 {
		t.Fatalf("ActionIncrement: value=%v commits=%d, want 120 and 2", got, commits)
	}
	act(t, p, ggui.RoleSlider, "Volume", ggui.SemanticsAction{Kind: ggui.ActionDecrement})
	if got := reactive.Peek(value); got != 110 || commits != 3 {
		t.Fatalf("ActionDecrement: value=%v commits=%d, want 110 and 3", got, commits)
	}
	act(t, p, ggui.RoleSlider, "Volume", ggui.SemanticsAction{Kind: ggui.ActionSetValue, Num: 200})
	if got := reactive.Peek(value); got != 200 || commits != 4 {
		t.Fatalf("ActionSetValue(200): value=%v commits=%d, want 200 and 4", got, commits)
	}
	// Pressing Right again at max does not move value and must not fire OnCommit.
	p.Key("right")
	if got := reactive.Peek(value); got != 200 || commits != 4 {
		t.Fatalf("no-op Right at max: value=%v commits=%d, want 200 and 4", got, commits)
	}
}

func TestMenuSliderInfiniteStepDoesNotWriteNaN(t *testing.T) {
	t.Parallel()
	value := ggui.State(50.0)
	p := volumeMenu(t, value, func(e ui.MenuSliderEntry) ui.MenuSliderEntry {
		return e.Step(math.Inf(1))
	})
	row := find(t, p, ggui.RoleSlider, "Volume").Rect
	y := row.Origin.Y + row.Size.H - 14
	p.Press(ggui.Pt(row.Center().X, y))
	p.Release(ggui.Pt(row.Center().X, y))
	p.Key("right")
	if got := reactive.Peek(value); math.IsNaN(got) || math.IsInf(got, 0) {
		t.Fatalf("Step(+Inf) corrupted value to %v", got)
	}
}

func TestMenuSliderKeyedReorderPreservesCurrent(t *testing.T) {
	t.Parallel()
	value := ggui.State(50.0)
	swapped := ggui.State(false)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ggui.Reactive(func() ggui.Widget {
		s := ui.MenuSlider("Volume", value, 0, 100).Key("vol").OnChange(func(float64) {
			reactive.Set(swapped, true)
		})
		a := ui.MenuItem("Mute", nil).Key("mute")
		if reactive.Get(swapped) {
			return widget.Column(ui.Menu("Sound", s, a))
		}
		return widget.Column(ui.Menu("Sound", a, s))
	})), ggui.Sz(400, 300))
	t.Cleanup(p.Close)
	openMenu(p, "Sound")
	// Highlight Volume (index 1), adjust Right -> OnChange reorders Volume to index 0.
	p.Key("down", "down", "right")
	if got := reactive.Peek(value); got != 51 {
		t.Fatalf("first Right gave %v, want 51", got)
	}
	// A second Right must still drive Volume at its new index 0.
	p.Key("right")
	if got := reactive.Peek(value); got != 52 {
		t.Fatalf("second Right after keyed reorder gave %v, want 52", got)
	}
}

func TestMenuSliderInScrollingMenu(t *testing.T) {
	t.Parallel()
	value := ggui.State(50.0)
	var rows []ui.MenuEntry
	for i := range 30 {
		rows = append(rows, ui.MenuItem("Row "+string(rune('A'+i%26)), nil))
	}
	rows = append(rows, ui.MenuSlider("Volume", value, 0, 100))
	size := ggui.Sz(400, 260)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ui.ContextMenu(ui.Button("Target", nil), rows...)), size)
	t.Cleanup(p.Close)
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)

	p.Key("End")
	p.Frame()
	n, ok := p.FindSemantics(ggui.RoleSlider, "Volume")
	if !ok || n.Rect.Origin.Y < 0 || n.Rect.Origin.Y+n.Rect.Size.H > size.H {
		t.Fatalf("End did not scroll MenuSlider into view: ok=%v rect=%+v", ok, n.Rect)
	}
	p.Key("right")
	if got := reactive.Peek(value); got != 51 {
		t.Fatalf("Right on scrolled MenuSlider gave %v, want 51", got)
	}
}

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

// openMenu taps the trigger named label and lets the popup open.
func openMenu(p *ggui.Probe, label string) {
	p.Tap(label)
	p.Advance(time.Second)
}

func TestMenuItemCheckMarksFollowTheirBinding(t *testing.T) {
	t.Parallel()
	// A checkable item keeps room for the mark at its right edge whether or
	// not it is checked, so its label never moves.
	th := theme.Default()
	const label = "Show grid overlay lines on canvas"
	width := func(entry ui.MenuEntry) float64 {
		cm := ui.ContextMenu(ui.Button("Target", nil), entry)
		p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, cm), ggui.Sz(600, 300))
		defer p.Close()
		p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
		return find(t, p, ggui.RoleMenuItem, label).Rect.Size.W
	}
	plain := width(ui.MenuItem(label, nil))
	room := th.IconSize + 2*th.Space - th.ItemPad.Right
	if checked := width(ui.MenuItem(label, nil).Checked(true)); checked != plain+room {
		t.Fatalf("a checked item is %v wide, want the plain %v and %v for the mark", checked, plain, room)
	}
	if cleared := width(ui.MenuItem(label, nil).Checked(true).Checked(false)); cleared != plain+room {
		t.Fatalf("an unchecked item is %v wide, want the same %v as a checked one", cleared, plain+room)
	}
	grid := ggui.State(false)
	cm := ui.ContextMenu(ui.Button("Target", nil), ui.MenuItem(label, nil).BindChecked(grid))
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, cm), ggui.Sz(600, 300))
	defer p.Close()
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
	off := find(t, p, ggui.RoleMenuItem, label).Rect.Size.W
	reactive.Set(grid, true)
	p.Frame()
	if on := find(t, p, ggui.RoleMenuItem, label).Rect.Size.W; on != off || on != plain+room {
		t.Fatalf("a bound item is %v wide unchecked and %v checked, want %v both ways", off, on, plain+room)
	}
	menu := ui.Menu("View", ui.MenuItem("Grid", nil).Checked(true))
	mp := ggui.NewProbe(menu, ggui.Sz(300, 300))
	defer mp.Close()
	openMenu(mp, "View")
	if _, ok := mp.Semantics().Find(ggui.RoleMenuItem, "Grid"); !ok {
		t.Fatalf("the check mark leaked into the item's accessible name:\n%s", mp.Semantics())
	}
}

func TestMenuWidthSizesThePanel(t *testing.T) {
	t.Parallel()
	width := func(m *ui.MenuWidget) float64 {
		p := ggui.NewProbe(widget.Row(m), ggui.Sz(500, 300))
		defer p.Close()
		openMenu(p, "File")
		item, ok := p.FindRole(ggui.RoleMenuItem, "Open")
		if !ok {
			t.Fatalf("the menu did not open:\n%s", p.Semantics())
		}
		return item.Rect.Size.W
	}
	narrow := width(ui.Menu("File", ui.MenuItem("Open", nil)).Width(120))
	wide := width(ui.Menu("File", ui.MenuItem("Open", nil)).Width(360))
	if wide-narrow != 240 {
		t.Fatalf("items are %v wide in a 120 panel and %v in a 360 one, want 240 apart", narrow, wide)
	}
	if capped := width(ui.Menu("File", ui.MenuItem("Open", nil)).Width(5000)); capped > 500 {
		t.Fatalf("a 5000px menu is %v wide in a 500px window", capped)
	}
}

func TestMenuStaysOpenAcrossARebuild(t *testing.T) {
	t.Parallel()
	tick := ggui.State(0)
	ran := ""
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.Reactive(func() ggui.Widget {
			reactive.Get(tick)
			return ui.Menu("File", ui.MenuItem("Open", func(ggui.UI) { ran = "open" }), ui.MenuItem("Save", func(ggui.UI) { ran = "save" }))
		})
	}, ggui.Sz(300, 300))
	defer p.Close()
	openMenu(p, "File")
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyArrowDown)
	reactive.Set(tick, 1)
	p.Frame()
	if _, ok := p.FindRole(ggui.RoleMenuItem, "Save"); !ok {
		t.Fatal("the rebuilt menu closed")
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if ran != "save" {
		t.Fatalf("Enter after the rebuild ran %q, want the highlighted save", ran)
	}
}

func TestMenuBindNameRenamesTheTrigger(t *testing.T) {
	t.Parallel()
	name := ggui.State("Actions")
	m := ui.MenuWith(ui.Icon("more"), ui.MenuItem("Open", nil)).BindName(name)
	p := ggui.NewProbe(m, ggui.Sz(300, 300))
	defer p.Close()
	if !m.HasName() {
		t.Fatal("a bound name does not count as a name")
	}
	if _, ok := p.Semantics().Find(ggui.RoleMenu, "Actions"); !ok {
		t.Fatalf("no menu named Actions:\n%s", p.Semantics())
	}
	reactive.Set(name, "More actions")
	if _, ok := p.Semantics().Find(ggui.RoleMenu, "More actions"); !ok {
		t.Fatalf("the trigger's name did not follow its reader:\n%s", p.Semantics())
	}
}

func TestMenuRowsAndMenubarTriggersKeepTheArrowCursor(t *testing.T) {
	t.Parallel()
	// shadcn's menu items are cursor-default, and its menubar triggers set
	// none: only a link shows the hand.
	bar := ui.Menubar(ui.Menu("File", ui.MenuItem("Open", nil)))
	p := ggui.NewProbe(widget.Padding(bar, 20), ggui.Sz(300, 300))
	defer p.Close()
	trigger, _ := p.Find("File")
	p.Move(trigger.Center())
	if p.Cursor() != ggui.CursorShapeDefault {
		t.Fatalf("cursor = %v over a menubar trigger, want default", p.Cursor())
	}
	p.Click(trigger.Center())
	p.Advance(time.Second)
	row, ok := p.FindRole(ggui.RoleMenuItem, "Open")
	if !ok {
		t.Fatalf("the menu did not open:\n%s", p.Semantics())
	}
	p.Move(row.Center())
	if p.Cursor() != ggui.CursorShapeDefault {
		t.Fatalf("cursor = %v over a menu row, want default", p.Cursor())
	}
}

func TestMenuInvertedThemeLayoutAndPaintKeepsThemeImmutable(t *testing.T) {
	t.Parallel()
	cfg := theme.Config{Preset: theme.Preset{Accent: theme.AccentBlue}, MenuColor: theme.MenuColorInverted}
	inv := cfg.Light()
	beforeLight := inv.Clone()
	beforeDark := cfg.Dark()

	ran := ""
	menu := ui.Menu("File",
		ui.MenuLabel("Actions"),
		ui.MenuItem("Open", func(ggui.UI) { ran = "open" }),
		ui.MenuSeparator(),
		ui.Submenu("Share",
			ui.MenuItem("Email", func(ggui.UI) { ran = "email" }),
		),
	)
	p := ggui.NewProbe(
		theme.ProvideStatic(inv, ggui.Provide(ggui.ReducedMotionKey, true, widget.Row(menu))),
		ggui.Sz(600, 400),
	)
	defer p.Close()

	openMenu(p, "File")
	p.Key("down", "down", "right")
	if _, ok := p.FindRole(ggui.RoleMenuItem, "Email"); !ok {
		t.Fatalf("submenu did not open under inverted menu theme:\n%s", p.Semantics())
	}
	// Extra frames exercise repeated Layout/Paint of both the menu and submenu.
	p.Frame()
	p.Frame()
	p.Key("enter")
	if ran != "email" || menu.Popup().IsOpen() {
		t.Fatalf("submenu activation under inverted theme: ran=%q open=%v", ran, menu.Popup().IsOpen())
	}
	if !inv.Equal(beforeLight) {
		t.Fatal("menu layout/paint mutated the provided inverted light theme")
	}
	if !inv.Menu().Equal(beforeDark) {
		t.Fatal("menu layout/paint mutated the inverted dark menu theme")
	}
}

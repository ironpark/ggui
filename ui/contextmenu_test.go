package ui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func TestContextMenuPointerKeyboardAndAccessibility(t *testing.T) {
	t.Parallel()
	clicks, picked := 0, ""
	menu := ui.ContextMenu(ui.Button("Content", func(ggui.UI) { clicks++ }),
		ui.MenuItem("Unavailable", func(ggui.UI) { t.Fatal("disabled action") }).Disabled(true),
		ui.MenuItem("Copy", func(ggui.UI) { picked = "copy" }), ui.MenuSeparator(),
		ui.MenuItem("Delete", func(ggui.UI) { picked = "delete" })).Name("File actions")
	p := ggui.NewProbe(widget.Column(menu, ui.Button("Outside", func(ggui.UI) { clicks++ })), ggui.Sz(320, 300))
	defer p.Close()
	p.Tap("Content")
	if clicks != 1 || menu.Popup().IsOpen() {
		t.Fatal("left click intercepted")
	}
	target, _ := p.Find("Content")
	p.ClickButton(target.Center(), ggui.MouseButtonRight)
	if !menu.Popup().IsOpen() || clicks != 1 {
		t.Fatal("secondary click did not open exclusively")
	}
	// The pointer opened it, so no row is highlighted and Enter runs none;
	// Down goes to the first enabled one.
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if picked != "" || !menu.Popup().IsOpen() {
		t.Fatal("a menu the pointer opened started on a row", picked)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
	if picked != "copy" || menu.Popup().IsOpen() {
		t.Fatal("initial enabled action", picked)
	}
	act(t, p, ggui.RoleMenu, "File actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	p.Type(ggui.Mods{}, ggui.KeyEnd, ggui.KeyEnter)
	if picked != "delete" {
		t.Fatal("End navigation", picked)
	}
	p.Type(ggui.Mods{Shift: true}, ggui.KeyF10)
	if !menu.Popup().IsOpen() {
		t.Fatal("focus restoration / Shift+F10")
	}
	p.Type(ggui.Mods{}, ggui.KeyHome, ggui.KeyArrowUp, ggui.KeyEnter)
	if picked != "delete" {
		t.Fatal("wrap navigation")
	}
	act(t, p, ggui.RoleMenu, "File actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	if menu.Popup().IsOpen() {
		t.Fatal("Escape")
	}
	act(t, p, ggui.RoleMenu, "File actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	p.Click(ggui.Pt(310, 290))
	if menu.Popup().IsOpen() || clicks != 1 {
		t.Fatal("outside click")
	}
	act(t, p, ggui.RoleMenu, "File actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	act(t, p, ggui.RoleMenuItem, "Copy", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if picked != "copy" || menu.Popup().IsOpen() {
		t.Fatal("accessible item activation")
	}
	menu.Disabled(true)
	p.Frame()
	p.ClickButton(target.Center(), ggui.MouseButtonRight)
	if menu.Popup().IsOpen() {
		t.Fatal("disabled menu opened")
	}
	p.Tap("Content")
	if clicks != 2 {
		t.Fatal("disabled wrapper disabled content")
	}
}

func TestContextMenuNoEnabledActions(t *testing.T) {
	t.Parallel()
	for _, entries := range [][]ui.MenuEntry{nil, {ui.MenuItem("Disabled", func(ggui.UI) { t.Fatal("disabled action ran") }).Disabled(true)}} {
		menu := ui.ContextMenu(widget.Text("Target"), entries...).Name("Actions")
		p := ggui.NewProbe(menu, ggui.Sz(300, 200))
		act(t, p, ggui.RoleMenu, "Actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
		p.Type(ggui.Mods{}, ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyHome, ggui.KeyEnd, ggui.KeyEnter)
		p.Type(ggui.Mods{}, ggui.KeyEscape)
		if menu.Popup().IsOpen() {
			t.Fatal("empty/disabled menu did not close")
		}
		p.Close()
	}
}

func TestContextMenuEdgePlacementAndRebuild(t *testing.T) {
	t.Parallel()
	var menu *ui.ContextMenuWidget
	version := ggui.State(0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		_ = reactive.Get(version)
		menu = ui.ContextMenu(widget.EmptyBox().Size(300, 200), ui.MenuItem("A reasonably long action", nil))
		menu.Key("context")
		return menu
	}, ggui.Sz(300, 200))
	defer p.Close()
	p.ClickButton(ggui.Pt(298, 198), ggui.MouseButtonRight)
	reactive.Set(version, 1)
	p.Frame()
	r := menu.Popup().Rect()
	if !menu.Popup().IsOpen() || r.Size.W < 100 || r.Origin.X < 0 || r.Origin.X+r.Size.W > 300 || r.Origin.Y+r.Size.H > 200 {
		t.Fatalf("menu clipped at edge: %+v, open %v", r, menu.Popup().IsOpen())
	}
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	if menu.Popup().IsOpen() {
		t.Fatal("rebuilt menu did not close")
	}
}

// A ContextMenuFunc makes its entries as it opens, not as it is rebuilt,
// and works as a ContextMenu does once open.
func TestContextMenuFuncMakesEntriesAsItOpens(t *testing.T) {
	t.Parallel()
	made, picked := 0, ""
	version := ggui.State(0)
	var menu *ui.ContextMenuWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		_ = reactive.Get(version)
		menu = ui.ContextMenuFunc(widget.EmptyBox().Size(300, 200), func() []ui.MenuEntry {
			made++
			return []ui.MenuEntry{
				ui.MenuItem("Copy", func(ggui.UI) { picked = "copy" }), ui.MenuSeparator(),
				ui.MenuItem("Delete", func(ggui.UI) { picked = "delete" }),
			}
		}).Name("Actions")
		menu.Key("context")
		return menu
	}, ggui.Sz(300, 200))
	defer p.Close()
	for v := 1; v <= 3; v++ {
		reactive.Set(version, v)
		p.Frame()
	}
	if made != 0 {
		t.Fatalf("entries made %d times before the menu opened", made)
	}
	p.ClickButton(ggui.Pt(20, 20), ggui.MouseButtonRight)
	if !menu.Popup().IsOpen() || made != 1 {
		t.Fatalf("open %v, entries made %d times", menu.Popup().IsOpen(), made)
	}
	p.Type(ggui.Mods{}, ggui.KeyEnd, ggui.KeyEnter)
	if picked != "delete" || menu.Popup().IsOpen() {
		t.Fatal("keyboard in a made menu", picked)
	}
	act(t, p, ggui.RoleMenu, "Actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	// Rebuilt while open, the menu makes its entries again and shows them.
	reactive.Set(version, 4)
	p.Frame()
	if !menu.Popup().IsOpen() {
		t.Fatal("rebuilt menu closed")
	}
	act(t, p, ggui.RoleMenuItem, "Copy", ggui.SemanticsAction{Kind: ggui.ActionPress})
	if picked != "copy" {
		t.Fatal("item of a menu rebuilt open", picked)
	}
}

func TestNativeContextMenuFallback(t *testing.T) {
	t.Parallel()
	builds, runs := 0, 0
	enabled := ggui.State(false)
	menu := ui.NativeContextMenuFunc(widget.Text("Target"), func() []ggui.MenuItem {
		builds++
		version := builds
		return []ggui.MenuItem{
			ggui.MenuAction("Unavailable", "", func() { t.Fatal("disabled action ran") }).BindEnabled(enabled),
			ggui.MenuSeparator(),
			ggui.MenuAction("Run", "", func() { runs += version }),
		}
	}).Name("Native actions")
	p := ggui.NewProbe(menu, ggui.Sz(320, 300))
	defer p.Close()
	if builds != 0 {
		t.Fatal("entries built before invocation")
	}
	act(t, p, ggui.RoleMenu, "Native actions", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if !menu.Popup().IsOpen() || builds != 1 {
		t.Fatalf("fallback open=%v builds=%d", menu.Popup().IsOpen(), builds)
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if runs != 1 || menu.Popup().IsOpen() {
		t.Fatal("fallback selection failed")
	}
	p.Type(ggui.Mods{Shift: true}, ggui.KeyF10)
	if builds != 2 || !menu.Popup().IsOpen() {
		t.Fatal("entries were not rebuilt on invocation")
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if runs != 3 {
		t.Fatalf("stale menu action: runs=%d", runs)
	}
	menu.Disabled(true)
	actResult := menu.Act(ggui.SemanticsAction{Kind: ggui.ActionExpand})
	if actResult || builds != 2 {
		t.Fatal("disabled native menu invoked")
	}
}

// A context menu inside another, as a row's in a list with its own, opens
// for a secondary click on it; the outer opens on the rest.
func TestContextMenuNested(t *testing.T) {
	t.Parallel()
	picked := ""
	row := ui.ContextMenu(widget.Box(widget.Text("Row")).Size(200, 40), ui.MenuItem("Open row", func(ggui.UI) { picked = "row" })).Name("Row actions")
	list := ui.ContextMenu(widget.Column(row, widget.EmptyBox().Size(200, 200)), ui.MenuItem("New file", func(ggui.UI) { picked = "list" })).Name("List actions")
	p := ggui.NewProbe(list, ggui.Sz(320, 300))
	defer p.Close()
	target, _ := p.Find("Row")
	p.ClickButton(target.Center(), ggui.MouseButtonRight)
	if !row.Popup().IsOpen() || list.Popup().IsOpen() {
		t.Fatal("a row's secondary click went to the list")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyEnter)
	if picked != "row" {
		t.Fatal("row action", picked)
	}
	p.ClickButton(ggui.Pt(100, 150), ggui.MouseButtonRight)
	if !list.Popup().IsOpen() || row.Popup().IsOpen() {
		t.Fatal("the list's empty part did not open its menu")
	}
}

// A context menu is placed as shadcn's side="right" sideOffset=0
// align="start" alignOffset=4 about the point pressed: its left edge at
// the pointer and its top four pixels under it, and to the pointer's left
// where the right has no room for it.
func TestContextMenuOpensBesideThePointerFourPixelsDown(t *testing.T) {
	t.Parallel()
	menu := ui.ContextMenu(widget.EmptyBox().Size(600, 400), ui.MenuItem("Copy", nil), ui.MenuItem("Paste", nil))
	p := ggui.NewProbe(menu, ggui.Sz(600, 400))
	defer p.Close()
	p.ClickButton(ggui.Pt(100, 50), ggui.MouseButtonRight)
	p.Frame()
	if r := menu.Popup().Rect(); r.Origin != ggui.Pt(100, 54) {
		t.Fatalf("the menu opened at %v, want 100, 54", r.Origin)
	}
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	p.Advance(time.Second)
	p.ClickButton(ggui.Pt(590, 50), ggui.MouseButtonRight)
	p.Frame()
	if r := menu.Popup().Rect(); r.Origin.X+r.Size.W != 590 || r.Origin.Y != 54 || menu.Popup().PlacedSide() != widget.PopupLeft {
		t.Fatalf("by the right edge the menu is at %v on side %v, want it ending at the pointer on the left", r, menu.Popup().PlacedSide())
	}
}

// Tab stops at what a context menu is for rather than at the menu too, which
// opens from there and gives the focus back.
func TestContextMenuOpensFromWhatIsInside(t *testing.T) {
	t.Parallel()
	for _, key := range []struct {
		name string
		mods ggui.Mods
		key  ggui.KeyboardKey
	}{{"Shift+F10", ggui.Mods{Shift: true}, ggui.KeyF10}, {"the menu key", ggui.Mods{}, ggui.KeyContextMenu}} {
		picked := ""
		outer := ui.ContextMenu(widget.Column(
			ui.ContextMenu(ui.Button("One", nil), ui.MenuItem("Open one", func(ggui.UI) { picked = "one" })),
			ui.ContextMenu(widget.Text("Picture"), ui.MenuItem("Save", nil)).Name("Picture actions"),
			ui.Button("Two", nil),
		), ui.MenuItem("New", func(ggui.UI) { picked = "new" }))
		p := ggui.NewProbe(outer, ggui.Sz(320, 300))
		defer p.Close()
		at := func(want string) {
			t.Helper()
			n, _ := p.Semantics().Focused()
			if n.Name != want {
				t.Fatalf("%s: the focus is on %q, not %q", key.name, n.Name, want)
			}
		}
		for _, want := range []string{"One", "Picture actions", "Two", "One"} {
			p.Type(ggui.Mods{}, ggui.KeyTab)
			at(want)
		}
		p.Type(key.mods, key.key)
		p.Type(ggui.Mods{}, ggui.KeyEscape)
		p.Settle(time.Second)
		at("One")
		p.Type(key.mods, key.key)
		p.Type(ggui.Mods{}, ggui.KeyEnter)
		if picked != "one" {
			t.Fatalf("%s in the first button ran %q", key.name, picked)
		}
		p.Settle(time.Second)
		p.Type(ggui.Mods{Shift: true}, ggui.KeyTab)
		at("Two")
		p.Type(key.mods, key.key)
		p.Type(ggui.Mods{}, ggui.KeyEnter)
		if picked != "new" {
			t.Fatalf("%s beside an inner menu ran %q", key.name, picked)
		}
	}
}

// Deeply nested TabStopAround wrappers (e.g. nested ContextMenus) resolve in
// linear time and stop only at the innermost stop.
func TestNestedContextMenuTabStopAroundLinear(t *testing.T) {
	t.Parallel()
	const depth = 40
	var tree ggui.Widget = widget.Text("Leaf")
	for i := range depth {
		name := "Outer"
		if i == 0 {
			name = "Innermost"
		}
		tree = ui.ContextMenu(tree, ui.MenuItem("Act", nil)).Name(name)
	}
	p := ggui.NewProbe(tree, ggui.Sz(200, 100))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab)
	if n, _ := p.Semantics().Focused(); n.Name != "Innermost" {
		t.Fatalf("focused %q, want Innermost", n.Name)
	}
	p.Type(ggui.Mods{}, ggui.KeyTab)
	if n, _ := p.Semantics().Focused(); n.Name != "Innermost" {
		t.Fatalf("second Tab focused %q, want Innermost (only stop)", n.Name)
	}
}

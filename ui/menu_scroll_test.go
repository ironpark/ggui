package ui_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// tallMenu opens a context menu of forty rows in a window 300 high, and is
// what finds a row in view.
func tallMenu(t *testing.T, ran *string, more ...ui.MenuEntry) (*ggui.Probe, func(string) (ggui.SemNode, bool)) {
	t.Helper()
	var rows []ui.MenuEntry
	for i := range 40 {
		name := fmt.Sprintf("Row %d", i)
		rows = append(rows, ui.MenuItem(name, func(ggui.UI) { *ran = name }))
	}
	size := ggui.Sz(400, 300)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ui.ContextMenu(ui.Button("Target", nil), append(rows, more...)...)), size)
	t.Cleanup(p.Close)
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
	return p, func(name string) (ggui.SemNode, bool) {
		n, ok := p.FindSemantics(ggui.RoleMenuItem, name)
		in := ok && n.Rect.Origin.Y >= 0 && n.Rect.Origin.Y+n.Rect.Size.H <= size.H
		return n, in
	}
}

func TestMenuTallerThanTheWindowScrolls(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran)
	first, ok := row("Row 0")
	if !ok {
		t.Fatal("the menu does not open at its first row")
	}
	if _, ok := row("Row 39"); ok {
		t.Fatal("forty rows fit a window 300 high")
	}
	p.Scroll(first.Rect.Center(), ggui.Pt(0, -400))
	last, ok := row("Row 39")
	if !ok {
		t.Fatal("the wheel does not get to the last row")
	}
	p.Click(last.Rect.Center())
	if ran != "Row 39" {
		t.Fatalf("a press on the last row ran %q", ran)
	}
	// Opened again it starts at its beginning.
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
	if _, ok := row("Row 0"); !ok {
		t.Fatal("the menu opens where it was scrolled to before")
	}
}

func TestMenuKeysScrollToTheirRow(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran)
	p.Key("End")
	p.Frame()
	if _, ok := row("Row 39"); !ok {
		t.Fatal("End does not show the last row")
	}
	for range 30 {
		p.Key("Up")
	}
	p.Frame()
	if _, ok := row("Row 9"); !ok {
		t.Fatal("Up does not show the row it moved to")
	}
	p.Key("Enter")
	if ran != "Row 9" {
		t.Fatalf("Enter ran %q", ran)
	}
}

func TestSubmenuOfAScrolledRow(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran, ui.Submenu("More", ui.MenuItem("Inner", func(ggui.UI) { ran = "Inner" })))
	p.Key("End")
	p.Key("Right")
	p.Frame()
	inner, ok := row("Inner")
	if !ok {
		t.Fatal("the submenu of the last row does not open")
	}
	more, _ := row("More")
	if d := inner.Rect.Center().Y - more.Rect.Center().Y; d < -60 || d > 60 {
		t.Fatalf("the submenu opens %v from its row", d)
	}
	p.Click(inner.Rect.Center())
	if ran != "Inner" {
		t.Fatalf("ran %q", ran)
	}
}

func TestLazyContextMenuKeysScrollToTheirRow(t *testing.T) {
	var ran string
	size := ggui.Sz(400, 300)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ui.ContextMenuFunc(ui.Button("Target", nil), func() []ui.MenuEntry {
		var rows []ui.MenuEntry
		for i := range 40 {
			name := fmt.Sprintf("Row %d", i)
			rows = append(rows, ui.MenuItem(name, func(ggui.UI) { ran = name }))
		}
		return rows
	})), size)
	t.Cleanup(p.Close)
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)

	p.Key("End")
	p.Frame()
	if n, ok := p.FindSemantics(ggui.RoleMenuItem, "Row 39"); !ok || n.Rect.Origin.Y < 0 || n.Rect.Origin.Y+n.Rect.Size.H > size.H {
		t.Fatalf("End did not reveal last row in lazy ContextMenuFunc: ok=%v rect=%+v", ok, n.Rect)
	}
	p.Key("Enter")
	if ran != "Row 39" {
		t.Fatalf("Enter ran %q, want Row 39", ran)
	}
}

func TestMenuScrollAnimationCancelledByRevealAndRewind(t *testing.T) {
	var rows []ui.MenuEntry
	for i := range 40 {
		name := fmt.Sprintf("Row %d", i)
		rows = append(rows, ui.MenuItem(name, nil))
	}
	size := ggui.Sz(400, 300)
	// Default motion enabled (no ReducedMotionKey): wheel starts a 150ms eased animation.
	p := ggui.NewProbe(ui.ContextMenu(ui.Button("Target", nil), rows...), size)
	t.Cleanup(p.Close)
	row := func(name string) (ggui.SemNode, bool) {
		n, ok := p.FindSemantics(ggui.RoleMenuItem, name)
		return n, ok && n.Rect.Origin.Y >= 0 && n.Rect.Origin.Y+n.Rect.Size.H <= size.H
	}

	target := find(t, p, ggui.RoleButton, "Target").Center()
	p.ClickButton(target, ggui.MouseButtonRight)
	first, ok := row("Row 0")
	if !ok {
		t.Fatal("menu did not open at Row 0")
	}

	// Start a wheel easing animation downward, then immediately jump to End.
	p.Scroll(first.Rect.Center(), ggui.Pt(0, -10))
	p.Advance(20 * time.Millisecond)
	p.Key("End")
	p.Advance(50 * time.Millisecond)
	p.Advance(150 * time.Millisecond)
	if _, ok := row("Row 39"); !ok {
		t.Fatal("in-flight wheel animation reverted keyboard End reveal")
	}

	// Start a wheel easing animation upward, close, and reopen mid-ease.
	last, _ := row("Row 39")
	p.Scroll(last.Rect.Center(), ggui.Pt(0, 10))
	p.Advance(20 * time.Millisecond)
	p.Key("Escape")
	p.Advance(20 * time.Millisecond)
	p.ClickButton(target, ggui.MouseButtonRight)
	p.Advance(50 * time.Millisecond)
	p.Advance(150 * time.Millisecond)
	if _, ok := row("Row 0"); !ok {
		t.Fatal("in-flight wheel animation reverted rewind on reopen")
	}
}

func TestScrollableMenuPreservesPanelRowWidth(t *testing.T) {
	var rows []ui.MenuEntry
	for i := range 40 {
		rows = append(rows, ui.MenuItem(fmt.Sprintf("%d", i), nil))
	}
	const panelW = 240.0
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(ui.Menu("Open", rows...).Width(panelW))), ggui.Sz(400, 300))
	t.Cleanup(p.Close)
	p.Click(find(t, p, ggui.RoleMenu, "Open").Center())
	n, ok := p.FindSemantics(ggui.RoleMenuItem, "0")
	if !ok {
		t.Fatal("first menu item not found")
	}
	if _, ok := p.FindSemantics(ggui.RoleMenuItem, "39"); ok {
		t.Fatal("expected menu to overflow and scroll")
	}
	// Panel padding is small (~8-16px total); shrunk natural width of "0" would be < 80px.
	if n.Rect.Size.W < panelW-32 {
		t.Fatalf("scrollable menu item width = %v, want full panel inner width near %v", n.Rect.Size.W, panelW)
	}
}

func TestScrollingParentClosesCulledSubmenu(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran, ui.Submenu("More", ui.MenuItem("Inner", func(ggui.UI) { ran = "Inner" })))
	p.Key("End")
	p.Key("Right")
	p.Frame()
	if _, ok := row("Inner"); !ok {
		t.Fatal("submenu did not open")
	}
	more, ok := row("More")
	if !ok {
		t.Fatal("More row not visible")
	}
	// Wheel back to the top so "More" leaves the viewport.
	p.Scroll(more.Rect.Center(), ggui.Pt(0, 500))
	p.Frame()
	if _, ok := p.FindSemantics(ggui.RoleMenuItem, "Inner"); ok {
		t.Fatal("submenu remained open after its anchor row scrolled out of view")
	}
	// Keyboard input now targets the parent menu, not the hidden submenu.
	p.Key("Home")
	p.Key("Enter")
	if ran != "Row 0" {
		t.Fatalf("Enter after closing culled submenu ran %q, want Row 0", ran)
	}
}

func TestMenuReRevealsSameRowAndOnViewportShrink(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran)
	p.Key("End")
	p.Frame()
	last, ok := row("Row 39")
	if !ok {
		t.Fatal("initial End did not show Row 39")
	}
	// Wheel back to the top while m.current stays on Row 39.
	p.Scroll(last.Rect.Center(), ggui.Pt(0, 500))
	p.Frame()
	if _, ok := row("Row 39"); ok {
		t.Fatal("wheel up did not scroll Row 39 out of view")
	}
	// Pressing End again re-reveals Row 39 even though m.current did not change.
	p.Key("End")
	p.Frame()
	if _, ok := row("Row 39"); !ok {
		t.Fatal("pressing End again did not re-reveal Row 39")
	}
	// Shrinking the window height keeps the selected last row inside the smaller viewport.
	small := ggui.Sz(400, 180)
	p.Resize(small)
	p.Frame()
	if n, ok := p.FindSemantics(ggui.RoleMenuItem, "Row 39"); !ok || n.Rect.Origin.Y < 0 || n.Rect.Origin.Y+n.Rect.Size.H > small.H {
		t.Fatalf("Row 39 fell outside shrunk viewport: ok=%v rect=%+v", ok, n.Rect)
	}
}

func TestMenuRevealRespectsTallLeadingLabels(t *testing.T) {
	var entries []ui.MenuEntry
	for i := range 12 {
		entries = append(entries, ui.MenuLabel(fmt.Sprintf("Header %d", i)))
	}
	for i := range 20 {
		entries = append(entries, ui.MenuItem(fmt.Sprintf("Item %d", i), nil))
	}
	size := ggui.Sz(400, 200)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, ui.ContextMenu(ui.Button("Target", nil), entries...)), size)
	t.Cleanup(p.Close)
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)

	p.Key("End")
	p.Frame()
	p.Key("Home")
	p.Frame()
	if n, ok := p.FindSemantics(ggui.RoleMenuItem, "Item 0"); !ok || n.Rect.Origin.Y < 0 || n.Rect.Origin.Y+n.Rect.Size.H > size.H {
		t.Fatalf("Home pushed Item 0 outside viewport when leading labels exceed viewport height: ok=%v rect=%+v", ok, n.Rect)
	}
}

func TestMenuDirectPopupShowRewindsScroll(t *testing.T) {
	var rows []ui.MenuEntry
	for i := range 40 {
		rows = append(rows, ui.MenuItem(fmt.Sprintf("Row %d", i), nil))
	}
	size := ggui.Sz(400, 300)
	menu := ui.Menu("Open", rows...)
	p := ggui.NewProbe(ggui.Provide(ggui.ReducedMotionKey, true, widget.Column(menu)), size)
	t.Cleanup(p.Close)
	row := func(name string) (ggui.SemNode, bool) {
		n, ok := p.FindSemantics(ggui.RoleMenuItem, name)
		return n, ok && n.Rect.Origin.Y >= 0 && n.Rect.Origin.Y+n.Rect.Size.H <= size.H
	}

	menu.Popup().Show()
	p.Frame()
	first, ok := row("Row 0")
	if !ok {
		t.Fatal("menu did not open at Row 0")
	}
	p.Scroll(first.Rect.Center(), ggui.Pt(0, -400))
	p.Frame()
	if _, ok := row("Row 39"); !ok {
		t.Fatal("menu did not scroll to Row 39")
	}
	menu.Popup().Hide()
	p.Frame()
	menu.Popup().Show()
	p.Frame()
	if _, ok := row("Row 0"); !ok {
		t.Fatal("direct Popup().Show() did not rewind scroll offset to Row 0")
	}
}

// The bar of a menu that scrolls is in the panel's padding, where it covers
// no row.
func TestMenuScrollBarIsBesideTheRows(t *testing.T) {
	var ran string
	p, row := tallMenu(t, &ran)
	first, _ := row("Row 0")
	from := ggui.Pt(first.Rect.Origin.X+first.Rect.Size.W+2, first.Rect.Origin.Y+4)
	p.Move(from)
	p.Press(from)
	p.Move(from.Add(ggui.Pt(0, 400)))
	p.Release(from.Add(ggui.Pt(0, 400)))
	if _, ok := row("Row 39"); !ok {
		t.Fatal("a drag in the padding beside the rows does not scroll the menu")
	}
	if ran != "" {
		t.Fatalf("the drag ran %q", ran)
	}
}

// A theme says how near the window's edges menus come, and how much of its
// height they leave.
func TestMenuStyleHoldsMenusToTheirRoom(t *testing.T) {
	var rows []ui.MenuEntry
	for i := range 40 {
		rows = append(rows, ui.MenuItem(fmt.Sprintf("Row %d", i), nil))
	}
	th := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{Edge: 8, SpareHeight: 96})
	menu := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows...)
	p := ggui.NewProbe(theme.ProvideStatic(th, ggui.Provide(ggui.ReducedMotionKey, true, menu)), ggui.Sz(400, 300))
	defer p.Close()
	p.ClickButton(ggui.Pt(200, 290), ggui.MouseButtonRight)
	got := menu.Popup().Rect()
	if got.Size.H != 204 || got.Origin.Y+got.Size.H != 292 {
		t.Fatalf("the menu is at %v, not 204 high with 8 under it", got)
	}
}

// Switching from a theme with MenuStyle Edge/SpareHeight back to a default
// theme resets the popup's room, while an explicit Popup setting on a default
// theme is preserved. Non-finite SpareHeight/CollisionPadding are ignored.
func TestMenuStyleRoomResetsOnThemeSwitchAndGuardsNonFinite(t *testing.T) {
	t.Parallel()
	var rows []ui.MenuEntry
	for i := range 40 {
		rows = append(rows, ui.MenuItem(fmt.Sprintf("Row %d", i), nil))
	}
	styled := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{Edge: 8, SpareHeight: 96})
	th := ggui.State(styled)
	menu := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows...)
	p := ggui.NewProbe(theme.Provide(th, ggui.Provide(ggui.ReducedMotionKey, true, menu)), ggui.Sz(400, 300))
	defer p.Close()
	p.ClickButton(ggui.Pt(200, 290), ggui.MouseButtonRight)
	if got := menu.Popup().Rect(); got.Size.H != 204 || got.Origin.Y+got.Size.H != 292 {
		t.Fatalf("styled menu rect = %v, want H=204 bottom=292", got)
	}
	p.Do(ggui.SetTo(th, theme.Default()))
	p.Frame()
	if got := menu.Popup().Rect(); got.Size.H <= 204 || got.Origin.Y+got.Size.H != 300-widget.PopupCollisionPadding {
		t.Fatalf("after switching back to default theme rect = %v, want H>204 bottom=%v", got, 300-widget.PopupCollisionPadding)
	}

	// Explicit Popup overrides stay intact when the theme leaves MenuStyle unset.
	explicit := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows...)
	explicit.Popup().CollisionPadding(14).SpareHeight(80)
	p2 := ggui.NewProbe(theme.ProvideStatic(theme.Default(), ggui.Provide(ggui.ReducedMotionKey, true, explicit)), ggui.Sz(400, 300))
	defer p2.Close()
	p2.ClickButton(ggui.Pt(200, 290), ggui.MouseButtonRight)
	if got := explicit.Popup().Rect(); got.Size.H != 220 || got.Origin.Y+got.Size.H != 286 {
		t.Fatalf("explicit popup overrides rect = %v, want H=220 bottom=286", got)
	}

	// Non-finite SpareHeight and CollisionPadding clamp to 0 rather than NaN/Inf.
	explicit.Popup().SpareHeight(math.NaN()).CollisionPadding(math.Inf(1))
	p2.Frame()
	if got := explicit.Popup().Rect(); math.IsNaN(got.Size.H) || math.IsInf(got.Size.H, 0) || got.Size.H <= 0 {
		t.Fatalf("non-finite SpareHeight/CollisionPadding produced invalid rect %v", got)
	}
}

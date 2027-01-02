package ui_test

import (
	"fmt"
	"image/color"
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

// The bar of a menu that scrolls is beside its rows: no point of a row is the
// thumb's, whatever room the panel's padding has for it, and a thumb that
// fits in the padding leaves the rows as wide as those of a menu that fits.
func TestMenuScrollBarIsBesideTheRows(t *testing.T) {
	for _, c := range []struct {
		name  string
		theme *theme.Theme
		lane  float64
	}{
		{"the default theme", theme.Default(), 10},
		{"no padding", func() *theme.Theme {
			th := *theme.Default()
			th.PanelPad = ggui.EdgeInsets{}
			return &th
		}(), 10},
		{"a bar that fits the padding", func() *theme.Theme {
			th := *theme.Default()
			th.PanelPad = ggui.Insets(8)
			return th.Set(ui.MenuStyleKey, ui.MenuStyle{Bar: ggui.ScrollStyle{Thickness: 4, HoverThickness: 4, Margin: 2}})
		}(), 8},
	} {
		t.Run(c.name, func(t *testing.T) {
			ran := ""
			open := func(n int) (*ggui.Probe, *ui.ContextMenuWidget, ggui.Rect) {
				var rows []ui.MenuEntry
				for i := range n {
					name := fmt.Sprintf("Row %d", i)
					rows = append(rows, ui.MenuItem(name, func(ggui.UI) { ran = name }))
				}
				menu := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows...)
				p := ggui.NewProbe(theme.ProvideStatic(c.theme, ggui.Provide(ggui.ReducedMotionKey, true, menu)), ggui.Sz(400, 300))
				t.Cleanup(p.Close)
				p.ClickButton(ggui.Pt(20, 20), ggui.MouseButtonRight)
				row, ok := p.FindSemantics(ggui.RoleMenuItem, "Row 0")
				if !ok {
					t.Fatal("the menu does not open at its first row")
				}
				return p, menu, row.Rect
			}
			right := func(r ggui.Rect) float64 { return r.Origin.X + r.Size.W }
			_, _, short := open(3)
			p, menu, row := open(40)
			if got := right(menu.Popup().Rect()) - right(row); got != c.lane {
				t.Fatalf("there are %v beside the rows, want %v", got, c.lane)
			}
			if row.Size.W != short.Size.W {
				t.Fatalf("the rows are %v wide, those of a menu that fits %v", row.Size.W, short.Size.W)
			}
			beside := ggui.Pt(right(row)+2, row.Origin.Y+4)
			p.Move(beside)
			p.Press(beside)
			p.Move(beside.Add(ggui.Pt(0, 400)))
			p.Release(beside.Add(ggui.Pt(0, 400)))
			if last, ok := p.FindSemantics(ggui.RoleMenuItem, "Row 39"); !ok || last.Rect.Origin.Y > 300 || ran != "" {
				t.Fatalf("a drag beside the rows leaves the last at %v, and ran %q", last.Rect, ran)
			}
			p.Move(beside)
			p.Press(beside.Add(ggui.Pt(0, 270)))
			p.Move(beside.Add(ggui.Pt(0, -400)))
			p.Release(beside.Add(ggui.Pt(0, -400)))
			p.Click(ggui.Pt(right(row)-.5, row.Origin.Y+4))
			if ran != "Row 0" {
				t.Fatalf("a press on the end of the first row, beside the thumb, ran %q", ran)
			}
		})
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

// Every menu follows the room its theme gives it, and loses it with the theme.
func TestMenuStyleRoomFollowsTheTheme(t *testing.T) {
	rows := func(of string) (rows []ui.MenuEntry) {
		for i := range 40 {
			rows = append(rows, ui.MenuItem(fmt.Sprintf("%s %d", of, i), nil))
		}
		return rows
	}
	roomy := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{Edge: 8, SpareHeight: 96})
	for _, c := range []struct {
		name string
		make func() (ggui.Widget, *widget.PopupWidget)
		open func(*ggui.Probe)
	}{
		{"ContextMenu", func() (ggui.Widget, *widget.PopupWidget) {
			m := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows("Row")...)
			return m, m.Popup()
		}, func(p *ggui.Probe) { p.ClickButton(ggui.Pt(200, 290), ggui.MouseButtonRight) }},
		{"Menu", func() (ggui.Widget, *widget.PopupWidget) {
			m := ui.Menu("Open", rows("Row")...)
			return widget.Column(m), m.Popup()
		}, func(p *ggui.Probe) { p.Tap("Open") }},
		{"Menubar", func() (ggui.Widget, *widget.PopupWidget) {
			b := ui.Menubar(ui.Menu("Open", rows("Row")...))
			return widget.Column(b), b.Popup()
		}, func(p *ggui.Probe) { p.Tap("Open") }},
	} {
		w, popup := c.make()
		th := ggui.State(roomy)
		p := ggui.NewProbe(theme.Provide(th, ggui.Provide(ggui.ReducedMotionKey, true, w)), ggui.Sz(400, 300))
		c.open(p)
		p.Frame()
		with := popup.Rect().Size.H
		p.Do(ggui.SetTo(th, theme.Default()))
		p.Frame()
		without := popup.Rect().Size.H
		p.Close()
		if with != 204 || without < 240 {
			t.Errorf("%s is %v high, want 204, and %v without the style, want all there is", c.name, with, without)
		}
	}

	// A submenu, which stands on the window's edge with the height it has.
	th := ggui.State(roomy)
	menu := ui.ContextMenu(widget.EmptyBox().Size(400, 300), ui.Submenu("More", rows("Sub")...))
	p := ggui.NewProbe(theme.Provide(th, ggui.Provide(ggui.ReducedMotionKey, true, menu)), ggui.Sz(400, 300))
	defer p.Close()
	p.ClickButton(ggui.Pt(20, 290), ggui.MouseButtonRight)
	p.Key("Down", "Right")
	p.Frame()
	top := func() float64 {
		n, ok := p.FindSemantics(ggui.RoleMenuItem, "Sub 0")
		if !ok {
			t.Fatal("the submenu does not show its first row")
		}
		return n.Rect.Origin.Y - theme.Default().PanelPad.Top
	}
	if got := top(); got != 300-8-204 {
		t.Errorf("the submenu begins at %v, want 88", got)
	}
	p.Do(func(u ggui.UI) { u.Set(th, theme.Default()) })
	p.Frame()
	p.Frame()
	if got := top(); got != widget.PopupCollisionPadding {
		t.Errorf("without the style the submenu begins at %v, want 5", got)
	}
}

// A MenuStyle's bar is the one around the menu in all it leaves unset, and in
// what is no measure.
func TestMenuStyleBarKeepsTheRestOfTheThemes(t *testing.T) {
	lane := func(around, bar ggui.ScrollStyle) float64 {
		th := *theme.Default()
		th.PanelPad = ggui.Insets(1)
		var rows []ui.MenuEntry
		for i := range 40 {
			rows = append(rows, ui.MenuItem(fmt.Sprintf("Row %d", i), nil))
		}
		menu := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows...)
		p := ggui.NewProbe(theme.ProvideStatic(th.Set(ui.MenuStyleKey, ui.MenuStyle{Bar: bar}),
			ggui.Provide(ggui.ScrollStyleKey, around, ggui.Provide(ggui.ReducedMotionKey, true, menu))), ggui.Sz(400, 300))
		defer p.Close()
		p.ClickButton(ggui.Pt(20, 20), ggui.MouseButtonRight)
		row, _ := p.FindSemantics(ggui.RoleMenuItem, "Row 0")
		panel := menu.Popup().Rect()
		return panel.Origin.X + panel.Size.W - row.Rect.Origin.X - row.Rect.Size.W
	}
	around := ggui.ScrollStyle{Color: color.White, HoverColor: color.White, Thickness: 12, HoverThickness: 14, Margin: 3}
	for _, c := range []struct {
		name string
		bar  ggui.ScrollStyle
		want float64
	}{
		{"nothing", ggui.ScrollStyle{}, 20},
		{"a color", ggui.ScrollStyle{Color: color.Black}, 20},
		{"a thickness", ggui.ScrollStyle{Thickness: 6}, 13},
		{"a margin", ggui.ScrollStyle{Margin: 1}, 16},
		{"no numbers", ggui.ScrollStyle{Thickness: math.NaN(), HoverThickness: math.Inf(1), Margin: math.NaN()}, 20},
	} {
		if got := lane(around, c.bar); got != c.want {
			t.Errorf("with %s set the bar takes %v, want %v", c.name, got, c.want)
		}
	}
}

// A style that would leave a menu no height in a low window leaves it some.
func TestMenuStyleSparesNoMoreThanThereIs(t *testing.T) {
	th := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{SpareHeight: 400})
	ran := ""
	var rows []ui.MenuEntry
	for i := range 40 {
		name := fmt.Sprintf("Row %d", i)
		rows = append(rows, ui.MenuItem(name, func(ggui.UI) { ran = name }))
	}
	menu := ui.ContextMenu(widget.EmptyBox().Size(400, 300), rows...)
	p := ggui.NewProbe(theme.ProvideStatic(th, ggui.Provide(ggui.ReducedMotionKey, true, menu)), ggui.Sz(400, 300))
	defer p.Close()
	p.ClickButton(ggui.Pt(20, 20), ggui.MouseButtonRight)
	panel := menu.Popup().Rect()
	if panel.Size.H != 75 {
		t.Fatalf("the menu is %v high, want a quarter of the window", panel.Size.H)
	}
	p.Click(ggui.Pt(panel.Center().X, panel.Origin.Y+panel.Size.H+40))
	if ran != "" || menu.Popup().IsOpen() {
		t.Fatalf("a press under the menu ran %q", ran)
	}
}

package ui_test

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// openContextMenu opens a context menu of entries under th and returns its
// probe.
func openContextMenu(t *testing.T, th *theme.Theme, entries ...ui.MenuEntry) *ggui.Probe {
	t.Helper()
	cm := ui.ContextMenu(ui.Button("Target", nil), entries...)
	p := ggui.NewProbe(theme.ProvideStatic(th, ggui.Provide(ggui.ReducedMotionKey, true, cm)), ggui.Sz(600, 400))
	t.Cleanup(p.Close)
	p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
	p.Advance(time.Second)
	return p
}

func TestMenuStyleSizesRows(t *testing.T) {
	t.Parallel()
	th := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{
		RowPad:       ggui.Insets(8),
		Text:         ggui.TextStyle{Size: 14, LineHeight: 18.0 / 14, Weight: ggui.WeightMedium},
		IconSize:     layout.Px(20),
		IconGap:      layout.Px(8),
		SeparatorGap: layout.Px(8),
		Marks:        ui.MenuMarksControl,
	})
	p := openContextMenu(t, th,
		ui.MenuItem("Plain", nil),
		ui.MenuSeparator(),
		ui.MenuItem("Marked", nil).Checked(false),
		ui.Submenu("More", ui.MenuItem("Inner", nil)))
	plain, marked, more := find(t, p, ggui.RoleMenuItem, "Plain").Rect, find(t, p, ggui.RoleMenuItem, "Marked").Rect, find(t, p, ggui.RoleMenuItem, "More").Rect
	if plain.Size.H != 34 {
		t.Errorf("a row of one line of 18 in a padding of 8 is %v tall, want 34", plain.Size.H)
	}
	if marked.Size.H != 36 || more.Size.H != 36 {
		t.Errorf("rows with a mark and a chevron of 20 are %v and %v tall, want 36", marked.Size.H, more.Size.H)
	}
	if gap := marked.Origin.Y - plain.Origin.Y - plain.Size.H; gap != 16+th.BorderWidth {
		t.Errorf("a separator with a gap of 8 takes %v, want %v", gap, 16+th.BorderWidth)
	}
}

func TestMenuDescriptionAddsALine(t *testing.T) {
	t.Parallel()
	height := func(e ui.MenuEntry) float64 {
		return find(t, openContextMenu(t, theme.Default(), e), ggui.RoleMenuItem, "Row").Rect.Size.H
	}
	picked := ggui.State(0)
	on := ggui.State(true)
	one := height(ui.MenuItem("Row", nil))
	for name, e := range map[string]ui.MenuEntry{
		"item":    ui.MenuItem("Row", nil).Description("below"),
		"submenu": ui.Submenu("Row", ui.MenuItem("Inner", nil)).Description("below"),
		"check":   ui.MenuCheck("Row", on).Description("below"),
		"radio":   ui.MenuRadio("Row", picked, 1).Description("below"),
	} {
		if two := height(e); two <= one {
			t.Errorf("the %s is %v tall with a description, want more than %v", name, two, one)
		}
	}
	if same := height(ui.MenuItem("Row", nil).Description("")); same != one {
		t.Errorf("an empty description leaves a row %v tall, want %v", same, one)
	}
}

func TestMenuStyleHasNothingToSayOfASelect(t *testing.T) {
	t.Parallel()
	height := func(th *theme.Theme) float64 {
		value := ggui.State("a")
		p := ggui.NewProbe(theme.ProvideStatic(th, widget.Row(ui.Select(value).Options([]string{"a", "b"}))), ggui.Sz(300, 300))
		defer p.Close()
		return p.FindAll(ggui.RoleSelect)[0].Rect.Size.H
	}
	if a, b := height(theme.Default()), height(theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{RowPad: ggui.Insets(20)})); a != b {
		t.Fatalf("a Select is %v tall and %v with a MenuStyle", a, b)
	}
}

func TestTooltipStylePlacesAndPadsTheTip(t *testing.T) {
	t.Parallel()
	th := theme.Default().Set(ui.TooltipStyleKey, ui.TooltipStyle{
		Fill: color.White, Border: color.Black,
		Text:   ggui.TextStyle{Size: 14, LineHeight: 18.0 / 14, Color: color.Black},
		Shadow: ggui.ShadowStyle{Offset: ggui.Pt(0, 12), Blur: 24, Color: color.NRGBA{A: 0x3d}},
		Pad:    ggui.Insets(8, 12), Radius: layout.Px(8), Gap: layout.Px(11), Arrow: layout.Px(8),
	})
	for _, side := range []widget.PopupSide{widget.PopupTop, widget.PopupBottom, widget.PopupLeft, widget.PopupRight} {
		tip := ui.Tooltip(widget.Box(widget.EmptyBox()).Size(40, 40), "Hint").Delay(0).Side(side)
		p := ggui.NewProbe(theme.ProvideStatic(th, ggui.Provide(ggui.ReducedMotionKey, true, widget.Center(tip))), ggui.Sz(400, 300))
		p.Move(ggui.Pt(200, 150))
		p.Advance(time.Second)
		text, ok := p.FindText("Hint")
		if !ok {
			t.Fatalf("side %v: no tip:\n%s", side, p.Semantics())
		}
		// The box measured is the text's: the padding is around it.
		r := text.Rect
		var gap, pad float64
		switch side {
		case widget.PopupTop:
			gap, pad = 130-(r.Origin.Y+r.Size.H), 8
		case widget.PopupBottom:
			gap, pad = r.Origin.Y-170, 8
		case widget.PopupLeft:
			gap, pad = 180-(r.Origin.X+r.Size.W), 12
		case widget.PopupRight:
			gap, pad = r.Origin.X-220, 12
		}
		if want := 11 + pad; gap != want {
			t.Errorf("side %v: the text is %v from the child, want %v", side, gap, want)
		}
		if r.Size.H != 18 {
			t.Errorf("side %v: the line is %v tall, want 18", side, r.Size.H)
		}
		p.Close()
	}
}

// A TooltipMotion has a tip take its own time, along its own curve.
func TestTooltipStyleMotion(t *testing.T) {
	t.Parallel()
	const long = 400 * time.Millisecond
	// The curve is asked for as long as the tip is on its way.
	asked := false
	th := theme.Default().Set(ui.TooltipStyleKey, ui.TooltipStyle{Motion: &ui.TooltipMotion{
		Duration: long, InPlace: true,
		Easing: func(v float64) float64 { asked = true; return v },
	}})
	tip := ui.Tooltip(widget.Box(widget.EmptyBox()).Size(40, 40), "Hint").Delay(0)
	p := ggui.NewProbe(theme.ProvideStatic(th, widget.Center(tip)), ggui.Sz(400, 300))
	defer p.Close()
	moves := func(after time.Duration) bool {
		p.Advance(after)
		asked = false
		p.Frame()
		return asked
	}
	for _, to := range []struct {
		name string
		at   ggui.Point
	}{{"coming", ggui.Pt(200, 150)}, {"going", ggui.Pt(5, 5)}} {
		p.Move(to.at)
		p.Frame()
		if !moves(th.MotionFast + 20*time.Millisecond) {
			t.Errorf("%s: the tip took the theme's time", to.name)
		}
		if moves(long) {
			t.Errorf("%s: the tip took more than its own", to.name)
		}
	}
}

// A theme that takes the place of one with styles of its own leaves nothing
// of them on what is showing.
func TestStylesGoWithTheirTheme(t *testing.T) {
	t.Parallel()
	loud := ggui.TextStyle{Size: 30, LineHeight: 2, Weight: ggui.WeightBold, Tracking: .3, Italic: ggui.ItalicOn}
	styled := theme.Default().
		Set(ui.MenuStyleKey, ui.MenuStyle{Text: loud, Description: loud}).
		Set(ui.TooltipStyleKey, ui.TooltipStyle{Text: loud})

	menu := func(src ggui.Readable[*theme.Theme]) *ggui.Probe {
		cm := ui.ContextMenu(ui.Button("Target", nil), ui.MenuItem("Row", nil).Description("below"))
		p := ggui.NewProbe(theme.Provide(src, ggui.Provide(ggui.ReducedMotionKey, true, cm)), ggui.Sz(600, 400))
		t.Cleanup(p.Close)
		p.ClickButton(find(t, p, ggui.RoleButton, "Target").Center(), ggui.MouseButtonRight)
		p.Advance(time.Second)
		return p
	}
	tip := func(src ggui.Readable[*theme.Theme]) *ggui.Probe {
		tt := ui.Tooltip(widget.Box(widget.EmptyBox()).Size(40, 40), "Hint").Delay(0)
		p := ggui.NewProbe(theme.Provide(src, ggui.Provide(ggui.ReducedMotionKey, true, widget.Center(tt))), ggui.Sz(400, 300))
		t.Cleanup(p.Close)
		p.Move(ggui.Pt(200, 150))
		p.Advance(time.Second)
		return p
	}
	for text, open := range map[string]func(ggui.Readable[*theme.Theme]) *ggui.Probe{"Row": menu, "Hint": tip} {
		size := func(p *ggui.Probe) ggui.Size {
			n, ok := p.FindText(text)
			if !ok {
				t.Fatalf("no %q:\n%s", text, p.Semantics())
			}
			return n.Rect.Size
		}
		src := ggui.State(styled)
		p, plain := open(src), size(open(ggui.State(theme.Default())))
		if size(p) == plain {
			t.Errorf("the style does not size %q", text)
		}
		p.Set(src, theme.Default())
		p.Advance(time.Second)
		if got := size(p); got != plain {
			t.Errorf("%q is %v once the style is gone, want %v", text, got, plain)
		}
	}
}

func TestMenuDescriptionIsRead(t *testing.T) {
	t.Parallel()
	p := openContextMenu(t, theme.Default(), ui.MenuItem("Row", nil).Description("below"))
	n, ok := p.Semantics().Find(ggui.RoleMenuItem, "Row")
	if !ok || n.Description != "below" {
		t.Fatalf("the row is described as %q, want %q", n.Description, "below")
	}
}

// A light theme whose menus are inverted draws them in another theme, which
// has the MenuStyle too.
func TestMenuStyleInAnInvertedMenu(t *testing.T) {
	t.Parallel()
	th := theme.Config{MenuColor: theme.MenuColorInverted}.Light()
	height := func(th *theme.Theme) float64 {
		return find(t, openContextMenu(t, th, ui.MenuItem("Row", nil)), ggui.RoleMenuItem, "Row").Rect.Size.H
	}
	plain := height(th)
	if got, want := height(th.Set(ui.MenuStyleKey, ui.MenuStyle{RowPad: ggui.Insets(20)})), plain-th.ItemPad.Vertical()+40; got != want {
		t.Fatalf("a row padded by 20 is %v tall, want %v", got, want)
	}
}

// The open lists of a grouped Select and of a Combobox are not menus: their
// rows, headings and separators stay where they are under a MenuStyle.
func TestMenuStyleLeavesOpenListsAlone(t *testing.T) {
	t.Parallel()
	styled := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{
		RowPad: ggui.Insets(20), Text: ggui.TextStyle{Size: 30}, IconSize: layout.Px(40),
		SeparatorGap: layout.Px(15), Marks: ui.MenuMarksControl,
	})
	options := []string{"Apple", "Pear", "Leek"}
	for name, build := range map[string]func() ggui.Widget{
		"select": func() ggui.Widget {
			return ui.Select(ggui.State("Apple")).Options(options).Name("Food").
				GroupBy(func(s string) string { return pickGroup(s) })
		},
		"combobox": func() ggui.Widget { return ui.Combobox(ggui.State("Apple")).Options(options).Name("Food") },
	} {
		rows := func(th *theme.Theme) []ggui.Rect {
			p := ggui.NewProbe(theme.ProvideStatic(th, ggui.Provide(ggui.ReducedMotionKey, true, widget.Padding(build(), 20))), ggui.Sz(400, 500))
			defer p.Close()
			p.Tap("Food")
			p.Advance(time.Second)
			var out []ggui.Rect
			for _, n := range p.Semantics().All() {
				if n.Role == ggui.RoleOption || n.Role == ggui.RoleSeparator {
					out = append(out, n.Rect)
				}
			}
			return out
		}
		plain, got := rows(theme.Default()), rows(styled)
		if len(plain) < len(options) || !slices.Equal(plain, got) {
			t.Errorf("%s: rows at %v under a MenuStyle, want %v", name, got, plain)
		}
	}
}

func pickGroup(s string) string {
	if s == "Leek" {
		return "Vegetables"
	}
	return "Fruit"
}

// IconSize sizes the icons and the check marks of rows, and the room kept
// for them; an icon with a size of its own keeps it.
func TestMenuStyleIconSize(t *testing.T) {
	t.Parallel()
	const label = "A label of some width"
	size := func(th *theme.Theme, e ui.MenuEntry) ggui.Size {
		return find(t, openContextMenu(t, th, e), ggui.RoleMenuItem, label).Rect.Size
	}
	plain := theme.Default()
	big := plain.Set(ui.MenuStyleKey, ui.MenuStyle{IconSize: layout.Px(40)})
	icon := icons.RoleSpec(icons.Check)
	for name, e := range map[string]ui.MenuEntry{
		"icon": ui.MenuItem(label, nil).Icon(icon),
		"mark": ui.MenuItem(label, nil).Checked(true),
	} {
		a, b := size(plain, e), size(big, e)
		if grew := b.W - a.W; grew != 40-plain.IconSize {
			t.Errorf("%s: the row is %v wide, was %v, want %v more", name, b.W, a.W, 40-plain.IconSize)
		}
		if want := 40 + plain.ItemPad.Vertical(); b.H != want {
			t.Errorf("%s: the row is %v tall, want %v", name, b.H, want)
		}
	}
	own := ui.MenuItem(label, nil).Icon(icon.Size(12))
	if a, b := size(plain, own), size(big, own); a != b {
		t.Errorf("a row with an icon of 12 is %v, and %v under an IconSize", a, b)
	}
}

// Room that is negative or no number is none.
func TestMenuStyleSanitizesRoom(t *testing.T) {
	t.Parallel()
	bad := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{
		RowPad: ggui.EdgeInsets{Top: -5, Right: math.NaN(), Bottom: math.Inf(1), Left: 8}, SubmenuGap: math.NaN()})
	good := theme.Default().Set(ui.MenuStyleKey, ui.MenuStyle{RowPad: ggui.EdgeInsets{Left: 8}})
	size := func(th *theme.Theme) ggui.Size {
		return find(t, openContextMenu(t, th, ui.Submenu("Row", ui.MenuItem("Inner", nil))), ggui.RoleMenuItem, "Row").Rect.Size
	}
	if a, b := size(good), size(bad); a != b {
		t.Fatalf("a row is %v, want %v", b, a)
	}
}

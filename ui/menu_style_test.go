package ui_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui"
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

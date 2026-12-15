package ui

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func press(key ggui.KeyboardKey) ggui.KeyEvent { return ggui.KeyEvent{Kind: ggui.KeyPress, Key: key} }

func TestNavIndexMovesAsWAIARIACompositesDo(t *testing.T) {
	t.Parallel()
	odd := func(i int) bool { return i%2 == 1 } // 1, 3 of 5 enabled
	none := func(int) bool { return false }
	cases := []struct {
		name     string
		ev       ggui.KeyEvent
		axis     navAxis
		cur, n   int
		enabled  func(int) bool
		want     int
		consumed bool
	}{
		{"down steps", press(ggui.KeyArrowDown), navVertical, 1, 5, nil, 2, true},
		{"down wraps", press(ggui.KeyArrowDown), navVertical, 4, 5, nil, 0, true},
		{"up wraps", press(ggui.KeyArrowUp), navVertical, 0, 5, nil, 4, true},
		{"down from nothing starts at the top", press(ggui.KeyArrowDown), navVertical, -1, 5, nil, 0, true},
		{"up from nothing starts at the bottom", press(ggui.KeyArrowUp), navVertical, -1, 5, nil, 4, true},
		{"down skips disabled", press(ggui.KeyArrowDown), navVertical, 1, 5, odd, 3, true},
		{"down wraps past disabled", press(ggui.KeyArrowDown), navVertical, 3, 5, odd, 1, true},
		{"home is the first enabled", press(ggui.KeyHome), navVertical, 3, 5, odd, 1, true},
		{"end is the last enabled", press(ggui.KeyEnd), navVertical, 1, 5, odd, 3, true},
		{"a step with nothing enabled stays", press(ggui.KeyArrowDown), navVertical, 2, 5, none, 2, true},
		{"home with nothing enabled is nothing", press(ggui.KeyHome), navVertical, 2, 5, none, -1, true},
		{"right is not vertical", press(ggui.KeyArrowRight), navVertical, 1, 5, nil, 1, false},
		{"right is horizontal", press(ggui.KeyArrowRight), navHorizontal, 1, 5, nil, 2, true},
		{"left is horizontal", press(ggui.KeyArrowLeft), navBoth, 0, 5, nil, 4, true},
		{"down is not horizontal", press(ggui.KeyArrowDown), navHorizontal, 1, 5, nil, 1, false},
		{"a release does nothing", ggui.KeyEvent{Kind: ggui.KeyRelease, Key: ggui.KeyArrowDown}, navVertical, 1, 5, nil, 1, false},
		{"another key does nothing", press(ggui.KeyA), navBoth, 1, 5, nil, 1, false},
	}
	for _, c := range cases {
		got, ok := navIndex(c.ev, c.axis, c.cur, c.n, c.enabled)
		if got != c.want || ok != c.consumed {
			t.Errorf("%s: got %d, %v; want %d, %v", c.name, got, ok, c.want, c.consumed)
		}
		if navConsumes(c.ev, c.axis) != c.consumed {
			t.Errorf("%s: navConsumes disagrees with navIndex", c.name)
		}
	}
}

func TestNavTargetLeavesClampingToTheList(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		key  ggui.KeyboardKey
		want int
		ok   bool
	}{{ggui.KeyArrowUp, -1, true}, {ggui.KeyArrowDown, 1, true}, {ggui.KeyHome, 0, true}, {ggui.KeyEnd, 9, true}, {ggui.KeyArrowLeft, 0, false}} {
		if got, ok := navTarget(c.key, navVertical, 0, 10); got != c.want || ok != c.ok {
			t.Errorf("%v: got %d, %v; want %d, %v", c.key, got, ok, c.want, c.ok)
		}
	}
}

// The single-select composites wrap and take Home and End alike. Tabs
// move on both arrow axes; a ToggleGroup moves its keyboard, not its
// choice, and only along its own axis.
func TestTabsAndToggleGroupNavigateAlike(t *testing.T) {
	t.Parallel()
	tab := ggui.State(0)
	tabs := Tabs(tab, Tab("A", nil), Tab("B", nil), Tab("C", nil)).ActivateOnFocus(true)
	choice := ggui.State("a")
	group := ToggleGroup(choice).Options([]string{"a", "b", "c"})
	read := []func() int{func() int { return reactive.Peek(tab) }, group.index}
	for w, h := range []ggui.KeyHandler{tabs, group} {
		for _, step := range []struct {
			key  ggui.KeyboardKey
			want [2]int
		}{{ggui.KeyArrowLeft, [2]int{2, 2}}, {ggui.KeyArrowRight, [2]int{0, 0}}, {ggui.KeyArrowUp, [2]int{2, 0}}, {ggui.KeyArrowDown, [2]int{0, 0}}, {ggui.KeyEnd, [2]int{2, 2}}, {ggui.KeyHome, [2]int{0, 0}}} {
			h.HandleKey(press(step.key))
			if got := read[w](); got != step.want[w] {
				t.Fatalf("widget %d, %v: at %d, want %d", w, step.key, got, step.want[w])
			}
		}
	}
	if reactive.Peek(choice) != "a" {
		t.Fatalf("the arrows changed the group's choice to %q", reactive.Peek(choice))
	}
}

// Accordion, Sidebar and a context menu skip disabled items the same way.
func TestListsSkipDisabledItemsAlike(t *testing.T) {
	t.Parallel()
	a := Accordion(ggui.State([]string(nil)), AccordionItem("a", "A", nil).Disabled(true), AccordionItem("b", "B", nil), AccordionItem("c", "C", nil).Disabled(true), AccordionItem("d", "D", nil))
	s := Sidebar(ggui.State(""), SidebarItem("a", "A").Disabled(true), SidebarItem("b", "B"), SidebarItem("c", "C").Disabled(true), SidebarItem("d", "D"))
	m := Menu("Menu", MenuItem("A", nil).Disabled(true), MenuItem("B", nil), MenuItem("C", nil).Disabled(true), MenuItem("D", nil))
	active := []func() int{func() int { return a.active }, func() int { return s.active }, func() int { return m.current }}
	keys := []func(ggui.KeyEvent){a.HandleKey, s.HandleKey, func(ev ggui.KeyEvent) { m.navigate(ev) }}
	for w := range keys {
		for _, step := range []struct {
			key  ggui.KeyboardKey
			want int
		}{{ggui.KeyHome, 1}, {ggui.KeyArrowDown, 3}, {ggui.KeyArrowDown, 1}, {ggui.KeyArrowUp, 3}, {ggui.KeyEnd, 3}} {
			keys[w](press(step.key))
			if got := active[w](); got != step.want {
				t.Fatalf("widget %d, %v: at %d, want %d", w, step.key, got, step.want)
			}
		}
	}
}

// A dropdown Menu, like a context menu, takes Home and End while open.
func TestMenuHomeAndEndWhileOpen(t *testing.T) {
	t.Parallel()
	m := Menu("Menu", MenuItem("A", nil), MenuItem("B", nil), MenuItem("C", nil).Disabled(true))
	if m.ConsumesKey(press(ggui.KeyEnd)) {
		t.Fatal("a closed menu took End")
	}
	m.HandleKey(press(ggui.KeyArrowDown))
	if !m.popup.IsOpen() || !m.ConsumesKey(press(ggui.KeyEnd)) {
		t.Fatal("an open menu does not take End")
	}
	m.HandleKey(press(ggui.KeyEnd))
	if m.current != 1 {
		t.Fatalf("End at %d, want 1, the last enabled item", m.current)
	}
	m.HandleKey(press(ggui.KeyHome))
	if m.current != 0 {
		t.Fatalf("Home at %d, want 0", m.current)
	}
}

// Hovering an interactive control inside a Tabs page must not bleed hover
// onto the last tab trigger in the strip.
func TestTabsContentHoverDoesNotBleedIntoLastTab(t *testing.T) {
	t.Parallel()
	tabs := Tabs(ggui.State(0),
		Tab("First", Button("Inside", nil)),
		Tab("Second", nil),
	)
	p := ggui.NewProbe(tabs, ggui.Sz(300, 200))
	defer p.Close()

	inside, ok := p.FindRole(ggui.RoleButton, "Inside")
	if !ok {
		t.Fatal("Inside button not found")
	}
	p.Move(inside.Center())
	for range 3 {
		p.Frame()
	}
	if tabs.hover != -1 {
		t.Fatalf("tabs.hover = %d while hovering content button, want -1", tabs.hover)
	}
}

// Hovering a SidebarCustom row under a collapsible SidebarSection must not
// bleed hover onto the section heading.
func TestSidebarCollapsibleSectionCustomDoesNotBleedHover(t *testing.T) {
	t.Parallel()
	bar := Sidebar(ggui.State("a"),
		SidebarItem("a", "Alpha"),
		SidebarSection("Foldable").Collapsible().Open(true),
		SidebarCustom(Button("SectionCustom", nil)),
	)
	p := ggui.NewProbe(bar, ggui.Sz(300, 300))
	defer p.Close()

	btn, ok := p.FindRole(ggui.RoleButton, "SectionCustom")
	if !ok {
		t.Fatal("SectionCustom button not found")
	}
	p.Move(btn.Center())
	for range 3 {
		p.Frame()
	}
	if bar.hover != -1 {
		t.Fatalf("bar.hover = %d while hovering SidebarCustom, want -1", bar.hover)
	}
}

// envColorProbe records the text color of the Env it is laid out in.
type envColorProbe struct {
	widgetseal.Impl
	got color.Color
}

func (w *envColorProbe) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	w.got = ggui.ResolveColor(env.Text().Color, env)
	return c.Constrain(ggui.Sz(40, 16))
}
func (*envColorProbe) Paint(*ggui.Canvas, ggui.Rect) {}

// A Header takes the color of a tab under the pointer as a label of the
// strip's own does: the text color once the hover has eased in, and the
// resting one again after the pointer has left.
func TestTabsHeaderFollowsHover(t *testing.T) {
	t.Parallel()
	head := &envColorProbe{}
	tabs := Tabs(ggui.State(0), Tab("First", nil), Tab("Second", nil).Header(head))
	p := ggui.NewProbe(tabs, ggui.Sz(300, 60))
	defer p.Close()
	second, ok := p.FindRole(ggui.RoleTab, "Second")
	if !ok {
		t.Fatal("the tab with a Header is not found by its label")
	}
	rest, fg := head.got, theme.Default().Fg
	if sameColor(rest, fg) {
		t.Fatalf("a tab at rest has the text color %v", rest)
	}
	p.Move(second.Center())
	if !p.Settle(time.Second) {
		t.Fatal("the hover never settled")
	}
	if !sameColor(head.got, fg) {
		t.Fatalf("under the pointer the Header has %v, want the text color %v", head.got, fg)
	}
	p.Move(ggui.Pt(290, 55))
	p.Settle(time.Second)
	if !sameColor(head.got, rest) {
		t.Fatalf("after the pointer left the Header has %v, want %v", head.got, rest)
	}
}

// A Badge follows its source after the label, and an empty one takes no
// room, the gap before it included.
func TestTabsBadge(t *testing.T) {
	t.Parallel()
	count := ggui.State("")
	bare := Tabs(ggui.State(0), Tab("Active", nil)).Layout(ggui.Loose(ggui.Sz(400, 100)), ggui.Env{})
	if got := Tabs(ggui.State(0), Tab("Active", nil).Badge("")).Layout(ggui.Loose(ggui.Sz(400, 100)), ggui.Env{}); got != bare {
		t.Fatalf("an empty badge makes the strip %v, want %v as without one", got, bare)
	}
	p := ggui.NewProbe(Tabs(ggui.State(0), Tab("Active", nil).BindBadge(count)), ggui.Sz(400, 100))
	defer p.Close()
	width := func() float64 {
		f, ok := p.FindRole(ggui.RoleTab, "Active")
		if !ok {
			t.Fatal("the badged tab is not found by its label")
		}
		return f.Rect.Size.W
	}
	empty := width()
	reactive.Set(count, "12")
	if with := width(); with <= empty+tabBadge {
		t.Fatalf("with a badge the tab is %v wide, want more than %v", with, empty+tabBadge)
	}
	if got := Tab("Active", nil).Badge("3"); got.badge == nil || reactive.Get(got.badge) != "3" {
		t.Fatal("Badge does not show its text")
	}
}

// A badge fades with the label of a tab that cannot be picked, and a line
// strip without pages keeps the room its bar hangs into.
func TestTabsBadgeOfADisabledTabAndLineStripRoom(t *testing.T) {
	t.Parallel()
	env := ggui.Env{}
	th := theme.Of(env)
	tabs := Tabs(ggui.State(0), Tab("All", nil).Badge("9"), Tab("Off", nil).Badge("3").Disabled(true))
	tabs.Layout(ggui.Loose(ggui.Sz(400, 100)), env)
	badge := func(i int) color.Color {
		b := &tabBadgeWidget{tabs: tabs, index: i, text: widget.Text("").NoWrap(), source: ggui.Const("3")}
		b.Layout(ggui.Loose(ggui.Sz(100, 40)), env)
		return b.color
	}
	on, off := badge(0), badge(1)
	if !sameColor(on, th.MutedFg) || !sameColor(off, th.Disabled(th.MutedFg)) {
		t.Fatalf("badges are %v and %v, want muted %v and, for the disabled tab, faded %v", on, off, th.MutedFg, th.Disabled(th.MutedFg))
	}

	pill := Tabs(ggui.State(0), Tab("All", nil), Tab("Running", nil)).Layout(ggui.Loose(ggui.Sz(400, 100)), env)
	line := Tabs(ggui.State(0), Tab("All", nil), Tab("Running", nil)).Line()
	size := line.Layout(ggui.Loose(ggui.Sz(400, 100)), env)
	bar := line.barRect(ggui.Rct(ggui.Pt(0, 0), ggui.Sz(line.stripW, line.stripH)), ggui.Rct(ggui.Pt(0, 0), ggui.Sz(40, line.stripH)))
	if foot := bar.Origin.Y + bar.Size.H; math.Round(foot) > size.H {
		t.Fatalf("a line strip without pages is %v tall and its bar reaches %v", size.H, foot)
	}
	_ = pill
}

// A strip whose tabs have no page is as tall as the strip alone, and Pad
// replaces the theme's padding of a tab.
func TestTabsWithoutPagesAndPad(t *testing.T) {
	t.Parallel()
	th := theme.Default()
	strip := Tabs(ggui.State(0), Tab("All", nil), Tab("Running", nil)).Layout(ggui.Loose(ggui.Sz(400, 300)), ggui.Env{})
	paged := Tabs(ggui.State(0), Tab("All", nil), Tab("Running", widget.Text("page"))).Layout(ggui.Loose(ggui.Sz(400, 300)), ggui.Env{})
	if paged.H != strip.H+th.Space {
		t.Fatalf("a strip is %v tall and one with an empty page shown %v, want the theme's space %v between", strip.H, paged.H, th.Space)
	}
	tight := Tabs(ggui.State(0), Tab("All", nil), Tab("Running", nil)).Pad(0).Layout(ggui.Loose(ggui.Sz(400, 300)), ggui.Env{})
	pad := th.TabPad
	if want := strip.W - 2*(pad.Left+pad.Right); tight.W != want || tight.H != strip.H-pad.Top-pad.Bottom {
		t.Fatalf("Pad(0) gives %v, want %v wide and %v tall", tight, want, strip.H-pad.Top-pad.Bottom)
	}
}

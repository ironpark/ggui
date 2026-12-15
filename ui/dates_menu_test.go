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

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
func TestCalendarNavigationAndConstraints(t *testing.T) {
	t.Parallel()
	value := ggui.State(date(2024, 1, 31))
	changes := 0
	c := ui.Calendar(value).Location(time.UTC).WeekStartsOn(time.Monday).OnChange(func(time.Time) { changes++ })
	p := ggui.NewProbe(c, ggui.Sz(300, 350))
	defer p.Close()
	p.Tap("2024-01-31")
	p.Type(ggui.Mods{}, ggui.KeyPageDown, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2024, 2, 29)) || changes != 1 {
		t.Fatal("leap month navigation", reactive.Peek(value), changes)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2024, 3, 1)) {
		t.Fatal("month rollover", reactive.Peek(value))
	}
	c.Bounds(date(2024, 3, 1), date(2024, 3, 10)).DisabledDate(func(d time.Time) bool { return d.Weekday() == time.Saturday })
	// The arrow passes over the disabled Saturday to the Sunday after it.
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2024, 3, 3)) {
		t.Fatal("the arrow did not pass over the disabled date", reactive.Peek(value))
	}
	// Past the bounds there is no day to reach, and the keys stay put:
	// PageDown is held to the end of March, which is outside them.
	p.Type(ggui.Mods{}, ggui.KeyPageDown, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2024, 3, 3)) {
		t.Fatal("the keys left the bounds", reactive.Peek(value))
	}
	// A move out of the first month of the bounds stops on its first day,
	// as react-day-picker holds one to its startMonth.
	p.Type(ggui.Mods{}, ggui.KeyArrowUp, ggui.KeyArrowUp, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2024, 3, 1)) {
		t.Fatal("Up out of the first month did not stop on its first day", reactive.Peek(value))
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2024, 3, 3)) {
		t.Fatal("the arrow did not come back over the disabled date", reactive.Peek(value))
	}
	for name, want := range map[string]bool{"Previous month": true, "Next month": true} {
		if n, ok := p.Semantics().Find(ggui.RoleButton, name); !ok || n.Disabled != want {
			t.Fatalf("%s disabled=%v inside one month of bounds, want %v", name, n.Disabled, want)
		}
	}
	act(t, p, ggui.RoleOption, "2024-03-03", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if !reactive.Peek(value).Equal(date(2024, 3, 3)) {
		t.Fatal("accessible selection")
	}
	act(t, p, ggui.RoleOption, "2024-03-11", ggui.SemanticsAction{Kind: ggui.ActionSelect})
	if !reactive.Peek(value).Equal(date(2024, 3, 3)) {
		t.Fatal("out of bounds selection")
	}
	c.Bounds(time.Time{}, time.Time{}).DisabledDate(nil)
	reactive.Set(value, date(2025, 12, 15))
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleOption, "2025-12-15"); !ok {
		t.Fatal("external binding did not change month")
	}
	// Shift with PageUp and PageDown browses by the year.
	p.Type(ggui.Mods{Shift: true}, ggui.KeyPageDown)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2026, 12, 15)) {
		t.Fatal("Shift+PageDown did not browse a year on", reactive.Peek(value))
	}
	// Shift with the arrows browses as react-day-picker's keyMap has it:
	// Left and Right by the month, Up and Down by the year.
	for _, step := range []struct {
		key  ggui.KeyboardKey
		want time.Time
	}{
		{ggui.KeyArrowLeft, date(2026, 11, 15)},
		{ggui.KeyArrowUp, date(2025, 11, 15)},
		{ggui.KeyArrowRight, date(2025, 12, 15)},
		{ggui.KeyArrowDown, date(2026, 12, 15)},
	} {
		p.Type(ggui.Mods{Shift: true}, step.key)
		p.Type(ggui.Mods{}, ggui.KeyEnter)
		if got := reactive.Peek(value); !got.Equal(step.want) {
			t.Fatalf("Shift+%v browsed to %v, want %v", step.key, got.Format(time.DateOnly), step.want.Format(time.DateOnly))
		}
	}
	c.Disabled(true)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyEnter)
	if !reactive.Peek(value).Equal(date(2026, 12, 15)) {
		t.Fatal("disabled calendar")
	}
}
func TestDatePickerSelectionAndCancel(t *testing.T) {
	t.Parallel()
	v := ggui.State(date(2024, 2, 1))
	n := 0
	d := ui.DatePicker(v).Name("Due date").OnChange(func(time.Time) { n++ })
	d.Calendar().Location(time.UTC)
	p := ggui.NewProbe(widget.Column(d), ggui.Sz(380, 450))
	defer p.Close()
	p.Tap("Due date")
	p.Tap("2024-02-29")
	if d.Popup().IsOpen() || !reactive.Peek(v).Equal(date(2024, 2, 29)) || n != 1 {
		t.Fatal("selection", reactive.Peek(v), n)
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if !d.Popup().IsOpen() {
		t.Fatal("focus return")
	}
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	if d.Popup().IsOpen() || n != 1 {
		t.Fatal("cancel")
	}
	p.Tap("Due date")
	p.Tap("2024-02-29")
	if d.Popup().IsOpen() || n != 1 {
		t.Fatal("same day must close without callback")
	}
	p.Tap("Due date")
	d.Disabled(true)
	p.Frame()
	if d.Popup().IsOpen() {
		t.Fatal("disabled picker remains open")
	}
}
func TestMenubarSwitchAndKeyboard(t *testing.T) {
	t.Parallel()
	picked := ""
	after := 0
	b := ui.Menubar(ui.Menu("File", ui.MenuItem("Unavailable", nil).Disabled(true), ui.MenuItem("New", func(ggui.UI) { picked = "new" })), ui.Menu("Edit", ui.MenuItem("Copy", func(ggui.UI) { picked = "copy" })))
	p := ggui.NewProbe(widget.Column(b, ui.Button("After", func(ggui.UI) { after++ })), ggui.Sz(400, 300))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyArrowDown, ggui.KeyEnter)
	if picked != "new" || b.Popup().IsOpen() {
		t.Fatal("keyboard initial action", picked)
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowDown, ggui.KeyArrowRight, ggui.KeyEnter)
	if picked != "copy" || b.Popup().IsOpen() {
		t.Fatal("keyboard switch", picked)
	}
	p.Tap("File")
	edit, _ := p.Find("Edit")
	p.Move(edit.Center())
	p.Tap("Copy")
	if b.Popup().IsOpen() {
		t.Fatal("pointer item failed to close")
	}
	act(t, p, ggui.RoleMenu, "File", ggui.SemanticsAction{Kind: ggui.ActionExpand})
	p.Type(ggui.Mods{}, ggui.KeyEscape)
	if b.Popup().IsOpen() {
		t.Fatal("Escape")
	}
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnter)
	if after != 1 {
		t.Fatal("menubar must have one tab stop", after)
	}
}

func TestCalendarCivilDatesAndWeekStart(t *testing.T) {
	t.Parallel()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	v := ggui.State(time.Date(2024, 3, 9, 18, 30, 0, 0, loc))
	n := 0
	c := ui.Calendar(v).Location(loc).WeekStartsOn(time.Monday).OnChange(func(time.Time) { n++ })
	p := ggui.NewProbe(c, ggui.Sz(300, 350))
	defer p.Close()
	p.Tap("2024-03-09")
	if n != 0 {
		t.Fatal("same civil date triggered callback")
	}
	p.Type(ggui.Mods{}, ggui.KeyArrowRight, ggui.KeyArrowRight, ggui.KeyEnter)
	if reactive.Peek(v).Day() != 11 || reactive.Peek(v).Hour() != 0 || reactive.Peek(v).Location() != loc {
		t.Fatal("DST date arithmetic", reactive.Peek(v))
	}
	p.Type(ggui.Mods{}, ggui.KeyEnd, ggui.KeyEnter)
	if reactive.Peek(v).Day() != 17 {
		t.Fatal("Monday week end", reactive.Peek(v))
	}
	p.Type(ggui.Mods{}, ggui.KeyHome, ggui.KeyEnter)
	if reactive.Peek(v).Day() != 11 {
		t.Fatal("Monday week start", reactive.Peek(v))
	}
	reactive.Set(v, time.Time{})
	p.Frame()
	if !reactive.Peek(v).IsZero() {
		t.Fatal("layout changed empty selection")
	}
}

func TestMenubarDisabledAndRebuild(t *testing.T) {
	t.Parallel()
	version := ggui.State(0)
	calls := 0
	var b *ui.MenubarWidget
	p := ggui.ProbeBuilder(func() ggui.Widget {
		_ = reactive.Get(version)
		b = ui.Menubar(ui.Menu("Disabled", ui.MenuItem("Never", nil)).Disabled(true), ui.Menu("Enabled", ui.MenuItem("Run", func(ggui.UI) { calls++ })))
		b.Key("bar")
		return widget.Column(b)
	}, ggui.Sz(400, 300))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyArrowDown)
	reactive.Set(version, 1)
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if calls != 1 || b.Popup().IsOpen() {
		t.Fatal("rebuild or disabled skip", calls)
	}
}

func TestMenubarKeyboardIgnoresStationaryPointer(t *testing.T) {
	t.Parallel()
	chosen := ""
	b := ui.Menubar(ui.Menu("File", ui.MenuItem("New", func(ggui.UI) { chosen = "new" })), ui.Menu("Edit", ui.MenuItem("Copy", func(ggui.UI) { chosen = "copy" })))
	p := ggui.NewProbe(b, ggui.Sz(300, 200))
	defer p.Close()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyArrowRight, ggui.KeyArrowDown, ggui.KeyEnter)
	if chosen != "copy" {
		t.Fatal("stationary pointer overrode keyboard navigation", chosen)
	}
}

func TestButtonStylesPreserveActivationAndDisabledState(t *testing.T) {
	t.Parallel()
	for _, style := range []struct {
		name  string
		apply func(*ui.ButtonWidget) *ui.ButtonWidget
	}{
		{"outline", func(b *ui.ButtonWidget) *ui.ButtonWidget { return b.Outline() }},
		{"secondary", func(b *ui.ButtonWidget) *ui.ButtonWidget { return b.Secondary() }},
		{"ghost", func(b *ui.ButtonWidget) *ui.ButtonWidget { return b.Ghost() }},
		{"destructive", func(b *ui.ButtonWidget) *ui.ButtonWidget { return b.Destructive() }},
	} {
		t.Run(style.name, func(t *testing.T) {
			calls := 0
			b := style.apply(ui.Button("Action", func(ggui.UI) { calls++ }))
			p := ggui.NewProbe(b, ggui.Sz(200, 60))
			defer p.Close()
			p.Tap("Action")
			p.Type(ggui.Mods{}, ggui.KeyEnter)
			act(t, p, ggui.RoleButton, "Action", ggui.SemanticsAction{Kind: ggui.ActionPress})
			if calls != 3 {
				t.Fatal("style changed activation", calls)
			}
			b.Disabled(true)
			p.Frame()
			act(t, p, ggui.RoleButton, "Action", ggui.SemanticsAction{Kind: ggui.ActionPress})
			if calls != 3 {
				t.Fatal("disabled style activated")
			}
		})
	}
}

func TestMenubarPopupHasBoundedWidth(t *testing.T) {
	t.Parallel()
	b := ui.Menubar(ui.Menu("File", ui.MenuItem("New", nil).Shortcut("⌘N")))
	p := ggui.NewProbe(widget.Padding(b, 40), ggui.Sz(900, 400))
	defer p.Close()
	p.Tap("File")
	p.Frame()
	r := b.Popup().Rect()
	if r.Size.W > 224 || r.Size.W < 144 || r.Origin.X < 40 {
		t.Fatalf("unbounded or misplaced menu: %+v", r)
	}
}
func TestCommandHoverAndStableHeight(t *testing.T) {
	t.Parallel()
	q := ggui.State("")
	picked := ""
	c := ui.Command(q, ui.CommandItem("One", func(ggui.UI) { picked = "one" }), ui.CommandItem("Two", func(ggui.UI) { picked = "two" })).Height(160).StableHeight().Borderless()
	p := ggui.NewProbe(widget.Column(c), ggui.Sz(360, 320))
	defer p.Close()
	p.Tap("Search commands")
	two, _ := p.Find("Two")
	p.Move(two.Center())
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if picked != "two" {
		t.Fatal("hover did not update keyboard selection", picked)
	}
	env := theme.Default().Apply(ggui.Env{})
	before := c.Layout(ggui.Loose(ggui.Sz(360, 500)), env)
	reactive.Set(q, "no results")
	after := c.Layout(ggui.Loose(ggui.Sz(360, 500)), env)
	if before.H != after.H {
		t.Fatal("palette jumps while filtering", before, after)
	}
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if picked != "two" {
		t.Fatal("empty command activated")
	}
}

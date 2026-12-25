package ui_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestTableNaturalRowHeightCacheInvalidates(t *testing.T) {
	t.Parallel()
	row0Builds := 0
	rows := ggui.State(indexedRows(200))
	col := ui.Col("Name", func(r ggui.Readable[indexedRow]) ggui.Widget {
		if reactive.Peek(r).ID == 0 {
			row0Builds++
		}
		return widget.TextOf(ggui.Map(r, func(x indexedRow) string { return x.Name })).NoWrap()
	})
	tbl := ui.Table(rows, func(r indexedRow) int { return r.ID }, col).Height(300)
	p := ggui.NewWindowProbe(func() ggui.Widget { return tbl }, ggui.Sz(400, 300))
	defer p.Close()
	p.Step(0)
	afterInit := row0Builds
	// Scrolling should not rebuild row 0 to re-measure natural row height.
	for range 5 {
		p.Trackpad(ggui.Pt(200, 150), ggui.Pt(0, -40))
		p.Step(16 * time.Millisecond)
	}
	if row0Builds != afterInit {
		t.Fatalf("scrolling rebuilt row 0 %d extra times, want 0", row0Builds-afterInit)
	}
	// Updating columns must invalidate the natural row height cache.
	tallBuilds := 0
	tallCol := ui.Col("Tall", func(r ggui.Readable[indexedRow]) ggui.Widget {
		if reactive.Peek(r).ID == 0 {
			tallBuilds++
		}
		return widget.EmptyBox().Height(64)
	})
	tbl.Columns([]ui.TableColumn[indexedRow]{tallCol})
	p.Step(0)
	if tallBuilds == 0 {
		t.Fatalf("expected column update to invalidate and re-measure natural row height")
	}
}

func TestTreeGoesThroughItsRowsOnlyWhenTheyChange(t *testing.T) {
	t.Parallel()
	const groups, perGroup = 50, 100
	roots := makeBenchTree(groups, perGroup) // 5,050 visible nodes
	expanded := make(map[int]bool, groups)
	for _, r := range roots {
		expanded[r.ID] = true
	}
	keys := 0
	src := ggui.State(roots)
	sel := ggui.State(roots[0].ID)
	tree := ui.Tree(src,
		func(n benchTreeNode) int { keys++; return n.ID },
		func(n benchTreeNode) []benchTreeNode { return n.Children },
		func(r ggui.Readable[benchTreeNode]) ggui.Widget {
			return widget.TextOf(ggui.Map(r, func(n benchTreeNode) string { return n.Name }))
		},
	).Expanded(expanded).BindSelected(sel).Height(400)
	p := ggui.NewWindowProbe(func() ggui.Widget { return tree }, ggui.Sz(400, 400))
	defer p.Close()
	p.Step(0)

	keys = 0
	p.Key("Tab")
	p.Step(0)
	for range 5 {
		p.Key("Down")
		p.Step(0)
	}
	if keys > 100 {
		t.Fatalf("Tab + 5 Down arrows read %d keys of 5050 nodes, want <= 100", keys)
	}
	if got := reactive.Peek(sel); got == roots[0].ID {
		t.Fatalf("selection did not move on Down arrows")
	}
}

func TestListBoxIndexedKeyNavAndTabStop(t *testing.T) {
	t.Parallel()
	const n = 500
	keys := 0
	items := indexedRows(n)
	src := ggui.State(items)
	sel := ggui.State(n - 1)
	lb := ui.ListBox(src, func(r indexedRow) int { keys++; return r.ID }, func(r ggui.Readable[indexedRow]) ggui.Widget {
		return widget.TextOf(ggui.Map(r, func(r indexedRow) string { return r.Name }))
	}).BindSelected(sel)
	p := ggui.NewWindowProbe(func() ggui.Widget { return widget.Scroll(lb) }, ggui.Sz(400, 300))
	defer p.Close()
	p.Step(0)

	// Measure key reads strictly during Tab and Up key dispatch (before EachKeyed's
	// own layout pass). With indexed TabStop and HandleKey, each key reads <= 1 key.
	keys = 0
	p.Key("Tab")
	if keys > 2 {
		t.Fatalf("Tab read %d keys of %d rows, want <= 2", keys, n)
	}
	p.Step(0)
	for range 5 {
		keys = 0
		p.Key("Up")
		if keys > 2 {
			t.Fatalf("Up arrow read %d keys of %d rows, want <= 2", keys, n)
		}
		p.Step(0)
	}
	if got := reactive.Peek(sel); got != n-6 {
		t.Fatalf("selected = %d, want %d", got, n-6)
	}
}

func TestDataTableSelectedCountAndSearchSlab(t *testing.T) {
	t.Parallel()
	rows := ggui.State([]indexedRow{
		{ID: 1, Name: "Alpha"},
		{ID: 2, Name: "Beta"},
		{ID: 3, Name: "Gamma"},
	})
	m := ui.NewTableModel(rows, func(r indexedRow) int { return r.ID },
		ui.TextCol("Name", func(r indexedRow) string { return r.Name }),
		ui.TextCol("Tag", func(r indexedRow) string { return fmt.Sprintf("tag-%d", r.ID) }),
	)
	p := ggui.NewProbe(ui.DataTable(m), ggui.Sz(700, 500))
	defer p.Close()
	p.Frame()

	// Select one row, verify footer count updates, then deselect back to 0.
	ggui.RunAction(func(ggui.UI) { m.Select(2, true) })
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "1 of 3 row(s) selected."); !ok {
		t.Fatalf("expected 1 of 3 row(s) selected in footer:\n%s", p.Semantics())
	}
	ggui.RunAction(func(ggui.UI) { m.SetQuery("tag-2") })
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "1 of 1 row(s) selected."); !ok {
		t.Fatalf("expected 1 of 1 row(s) selected after search filter:\n%s", p.Semantics())
	}
	ggui.RunAction(func(ggui.UI) { m.Select(2, false); m.SetQuery("nonexistent") })
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "0 of 0 row(s) selected."); !ok {
		t.Fatalf("expected 0 of 0 row(s) selected for empty search:\n%s", p.Semantics())
	}
}

func TestSidebarThemeCacheAndLookup(t *testing.T) {
	t.Parallel()
	th := ggui.State(theme.Default())
	sel := ggui.State("b")
	sb := ui.Sidebar(sel,
		ui.SidebarSection("Main").Collapsible().Open(true),
		ui.SidebarItem("a", "Alpha").Icon(icons.File),
		ui.SidebarItem("b", "Beta").Icon(icons.File),
	)
	p := ggui.NewWindowProbe(func() ggui.Widget { return theme.Provide(th, sb) }, ggui.Sz(280, 400))
	defer p.Close()
	p.Step(0)
	if _, ok := p.Find("Beta"); !ok {
		t.Fatal("Beta item not found")
	}
	ggui.RunAction(ggui.SetTo(th, theme.Dark()))
	p.Step(0)
	ggui.RunAction(ggui.SetTo(sel, "a"))
	p.Step(0)
	if _, ok := p.Find("Alpha"); !ok {
		t.Fatal("Alpha item not found after theme switch")
	}
}

func TestCalendarDropdownThemeSwitch(t *testing.T) {
	t.Parallel()
	th := ggui.State(theme.Default())
	val := ggui.State(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))
	cal := ui.Calendar(val).Months(2).CaptionDropdown(true)
	p := ggui.NewProbe(theme.Provide(th, cal), ggui.Sz(700, 400))
	defer p.Close()
	p.Frame()
	ggui.RunAction(ggui.SetTo(th, theme.Dark()))
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleSelect, "Month"); !ok {
		t.Fatalf("Month dropdown not found after theme switch:\n%s", p.Semantics())
	}
}

func TestComboboxFormatUpdatesSearchIndex(t *testing.T) {
	t.Parallel()
	val := ggui.State(1)
	cb := ui.Combobox(val).Options([]int{1, 2, 3}).Format(func(v int) string {
		return fmt.Sprintf("Choice-%d", v*10)
	})
	p := ggui.NewProbe(cb, ggui.Sz(300, 300))
	defer p.Close()
	p.Frame()
	input, ok := p.Semantics().Find(ggui.RoleCombobox, "Choose option")
	if !ok {
		t.Fatalf("combobox input not found:\n%s", p.Semantics())
	}
	p.Click(input.Rect.Center())
	p.Type(ggui.Mods{Meta: true}, ggui.KeyA)
	p.Type(ggui.Mods{Ctrl: true}, ggui.KeyA)
	p.Type(ggui.Mods{}, ggui.KeyBackspace)
	p.Text("30")
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleOption, "Choice-30"); !ok {
		t.Fatalf("Choice-30 not found when filtering formatted combobox:\n%s", p.Semantics())
	}
}

func TestComboboxMultipleSelectedSetAndLocalization(t *testing.T) {
	t.Parallel()
	selected := ggui.State([]string{"a", "c"})
	words := ggui.State(ui.DefaultStrings())
	cb := ui.ComboboxMultiple(selected).Options([]string{"a", "b", "c"})
	p := ggui.NewWindowProbe(func() ggui.Widget { return ui.BindStrings(words, cb) }, ggui.Sz(400, 300))
	defer p.Close()
	p.Step(0)
	if _, ok := p.Find("Remove a"); !ok {
		t.Fatal("expected Remove a button")
	}
	custom := ui.DefaultStrings()
	custom.RemoveFormat = "Delete %s"
	ggui.RunAction(ggui.SetTo(words, custom))
	p.Step(0)
	if _, ok := p.Find("Delete a"); !ok {
		t.Fatal("expected localized Delete a button after strings change")
	}
}

func TestCodeBlockLazyGutterAndStyles(t *testing.T) {
	t.Parallel()
	code := makeCodeLines(500)
	styles := map[int]ui.CodeLineStyle{
		1: ui.CodeLineHighlighted,
		2: ui.CodeLineAdded,
		3: ui.CodeLineRemoved,
	}
	cb := ui.CodeBlock(code).LineNumbers(true).StartLine(10).LineStyles(styles).Height(200)
	p := ggui.NewProbe(cb, ggui.Sz(500, 220))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Highlighted line 10"); !ok {
		t.Fatalf("expected highlighted line 10 annotation:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "Added line 11"); !ok {
		t.Fatalf("expected added line 11 annotation:\n%s", p.Semantics())
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "Removed line 12"); !ok {
		t.Fatalf("expected removed line 12 annotation:\n%s", p.Semantics())
	}
	// Wrapped mode should also work cleanly with binary search.
	cb.Wrap(true)
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleText, "Added line 11"); !ok {
		t.Fatalf("expected added line 11 annotation in wrapped mode:\n%s", p.Semantics())
	}
}

func TestMarkdownTableStreamingPreservesAndUpdatesCells(t *testing.T) {
	t.Parallel()
	var sb strings.Builder
	sb.WriteString("| A | B |\n| --- | --- |\n| 1 | 2 |\n")
	src := ggui.State(sb.String())
	md := ui.Markdown("").BindContent(src).Streaming(true)
	p := ggui.NewProbe(md, ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleCell, "2"); !ok {
		t.Fatalf("expected initial cell 2:\n%s", p.Semantics())
	}
	ggui.RunAction(ggui.SetTo(src, sb.String()+"| 3 | 4"))
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleCell, "4"); !ok {
		t.Fatalf("expected streamed cell 4:\n%s", p.Semantics())
	}
	ggui.RunAction(ggui.SetTo(src, sb.String()+"| 3 | 45 |\n"))
	p.Frame()
	if _, ok := p.Semantics().Find(ggui.RoleCell, "45"); !ok {
		t.Fatalf("expected updated streamed cell 45:\n%s", p.Semantics())
	}
}

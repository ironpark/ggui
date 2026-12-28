package ui_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func BenchmarkSidebarLayoutPaint(b *testing.B) {
	entries := make([]ui.SidebarEntry, 0, 120)
	for g := range 10 {
		subs := make([]ui.SidebarEntry, 0, 10)
		for j := range 10 {
			subs = append(subs, ui.SidebarItem(fmt.Sprintf("item-%d-%d", g, j), fmt.Sprintf("Item %d-%d", g, j)).Icon(icons.File))
		}
		entries = append(entries, ui.SidebarSection(fmt.Sprintf("Group %d", g)).Collapsible().Open(true))
		entries = append(entries, subs...)
	}
	sel := ggui.State("item-9-9")
	sb := ui.Sidebar(sel, entries...).Collapsible(ui.SidebarCollapseIcon)
	p := ggui.NewWindowProbe(func() ggui.Widget { return sb }, ggui.Sz(300, 600))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ggui.RunAction(ggui.SetTo(sel, fmt.Sprintf("item-%d-%d", (i/10)%10, i%10)))
		p.Step(16 * time.Millisecond)
		i++
	}
}

func BenchmarkCalendarDropdownLayout(b *testing.B) {
	val := ggui.State(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))
	cal := ui.Calendar(val).Months(2).CaptionDropdown(true)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(800, 600))
	cal.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		cal.Layout(cs, env)
	}
}

func BenchmarkTableRangeSelect(b *testing.B) {
	rows := ggui.State(indexedRows(20_000))
	sel := ggui.State(map[int]bool{0: true})
	table := ui.Table(rows, func(r indexedRow) int { return r.ID },
		ui.TextCol("Name", func(r indexedRow) string { return r.Name })).
		BindSelection(sel).Height(400)
	p := ggui.NewWindowProbe(func() ggui.Widget { return table }, ggui.Sz(600, 400))
	defer p.Close()
	p.Step(0)
	p.Key("Tab")
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Key("Shift+Down")
		p.Step(0)
		p.Key("Shift+Up")
		p.Step(0)
	}
}

type benchTreeNode struct {
	ID       int
	Name     string
	Children []benchTreeNode
}

func makeBenchTree(groups, perGroup int) []benchTreeNode {
	roots := make([]benchTreeNode, groups)
	id := 1
	for g := range groups {
		rootID := id
		id++
		kids := make([]benchTreeNode, perGroup)
		for j := range perGroup {
			kids[j] = benchTreeNode{ID: id, Name: fmt.Sprintf("Node %d", id)}
			id++
		}
		roots[g] = benchTreeNode{ID: rootID, Name: fmt.Sprintf("Group %d", g), Children: kids}
	}
	return roots
}

func BenchmarkTreeKeyNav(b *testing.B) {
	roots := makeBenchTree(100, 100) // 10,100 visible nodes
	expanded := make(map[int]bool, 100)
	for _, r := range roots {
		expanded[r.ID] = true
	}
	src := ggui.State(roots)
	sel := ggui.State(roots[0].ID)
	tree := ui.Tree(src,
		func(n benchTreeNode) int { return n.ID },
		func(n benchTreeNode) []benchTreeNode { return n.Children },
		func(r ggui.Readable[benchTreeNode]) ggui.Widget {
			return widget.TextOf(ggui.Map(r, func(n benchTreeNode) string { return n.Name }))
		},
	).Expanded(expanded).BindSelected(sel).Height(400)
	p := ggui.NewWindowProbe(func() ggui.Widget { return tree }, ggui.Sz(400, 400))
	defer p.Close()
	p.Step(0)
	p.Key("Tab")
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Key("Down")
		p.Step(0)
		p.Key("Up")
		p.Step(0)
	}
}

func BenchmarkListBoxKeyNav(b *testing.B) {
	items := indexedRows(2000)
	src := ggui.State(items)
	sel := ggui.State(0)
	lb := ui.ListBox(src, func(r indexedRow) int { return r.ID }, func(r ggui.Readable[indexedRow]) ggui.Widget {
		return widget.TextOf(ggui.Map(r, func(r indexedRow) string { return r.Name }))
	}).BindSelected(sel)
	p := ggui.NewWindowProbe(func() ggui.Widget { return widget.Scroll(lb) }, ggui.Sz(400, 400))
	defer p.Close()
	p.Step(0)
	p.Key("Tab")
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Key("Down")
		p.Step(0)
		p.Key("Up")
		p.Step(0)
	}
}

func BenchmarkDataTableRelayout(b *testing.B) {
	data := indexedRows(10_000)
	src := ggui.State(data)
	model := ui.NewTableModel(src, func(r indexedRow) int { return r.ID },
		ui.TextCol("Name", func(r indexedRow) string { return r.Name }),
		ui.TextCol("Copy", func(r indexedRow) string { return r.Name }),
		ui.TextCol("Upper", func(r indexedRow) string { return r.Name }),
	)
	dt := ui.DataTable(model)
	env := theme.Default().Apply(ggui.Env{})
	ggui.MeasureWidget(dt, ggui.Loose(ggui.Sz(800, 700)), env)
	b.ReportAllocs()
	w := 800.0
	for b.Loop() {
		if w == 800 {
			w = 804
		} else {
			w = 800
		}
		ggui.MeasureWidget(dt, ggui.Loose(ggui.Sz(w, 700)), env)
	}
}

func BenchmarkDataTableSearchIndexBuild(b *testing.B) {
	data := indexedRows(10_000)
	b.ReportAllocs()
	for b.Loop() {
		src := ggui.State(data)
		model := ui.NewTableModel(src, func(r indexedRow) int { return r.ID },
			ui.TextCol("Name", func(r indexedRow) string { return r.Name }),
			ui.TextCol("Copy", func(r indexedRow) string { return r.Name }),
			ui.TextCol("Upper", func(r indexedRow) string { return r.Name }),
		)
		model.SetQuery("row 999")
		_ = model.PageCount()
	}
}

func BenchmarkCommandFilterRank(b *testing.B) {
	entries := make([]ui.CommandEntry, 500)
	for i := range entries {
		entries[i] = ui.CommandItem(
			fmt.Sprintf("Toggle Feature Setting %d", i),
			func(ggui.UI) {},
		).Group(fmt.Sprintf("Group %d", i%10)).Keywords("preferences", "config", fmt.Sprintf("key%d", i))
	}
	q := ggui.State("")
	cmd := ui.Command(q, entries...).StableHeight()
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(400, 340))
	cmd.Layout(cs, env)
	queries := []string{"tfs", "tog", "set", ""}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ggui.RunAction(ggui.SetTo(q, queries[i%len(queries)]))
		cmd.Layout(cs, env)
		i++
	}
}

func BenchmarkCommandStableHeightLayout(b *testing.B) {
	entries := make([]ui.CommandEntry, 200)
	for i := range entries {
		entries[i] = ui.CommandItem(fmt.Sprintf("Command Action %d", i), func(ggui.UI) {}).Group(fmt.Sprintf("Group %d", i%5))
	}
	q := ggui.State("")
	cmd := ui.Command(q, entries...).StableHeight()
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(400, 340))
	cmd.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		cmd.Layout(cs, env)
	}
}

func BenchmarkComboboxMultipleLayout(b *testing.B) {
	opts := make([]string, 200)
	for i := range opts {
		opts[i] = fmt.Sprintf("Option-%03d", i)
	}
	selected := ggui.State(opts[:30])
	cb := ui.ComboboxMultiple(selected).Options(opts)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(500, 300))
	cb.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		cb.Layout(cs, env)
	}
}

func BenchmarkComboboxMultipleOpenPopupLayout(b *testing.B) {
	opts := make([]string, 200)
	for i := range opts {
		opts[i] = fmt.Sprintf("Option-%03d", i)
	}
	selected := ggui.State(opts[:40])
	cb := ui.ComboboxMultiple(selected).Options(opts)
	cb.Popup().Show()
	p := ggui.NewWindowProbe(func() ggui.Widget { return cb }, ggui.Sz(500, 400))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		ggui.RunAction(ggui.SetTo(selected, append([]string(nil), opts[:40]...)))
		p.Step(0)
	}
}

func makeCodeLines(n int) string {
	var sb strings.Builder
	sb.Grow(n * 42)
	for i := range n {
		fmt.Fprintf(&sb, "func line%04d(x int) int { return x + %d }\n", i, i)
	}
	return sb.String()
}

func BenchmarkCodeBlock5000InitialLayout(b *testing.B) {
	code := makeCodeLines(5000)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(640, 320))
	b.ReportAllocs()
	for b.Loop() {
		cb := ui.CodeBlock(code).LineNumbers(true).Height(320)
		cb.Layout(cs, env)
	}
}

func BenchmarkCodeBlock5000Paint(b *testing.B) {
	code := makeCodeLines(5000)
	cb := ui.CodeBlock(code).LineNumbers(true).Height(320)
	p := ggui.NewWindowProbe(func() ggui.Widget { return cb }, ggui.Sz(640, 320))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Trackpad(ggui.Pt(300, 160), ggui.Pt(0, -10))
		p.Step(16 * time.Millisecond)
	}
}

func BenchmarkSelect5000Layout(b *testing.B) {
	opts := make([]int, 5000)
	for i := range opts {
		opts[i] = i
	}
	val := ggui.State(4999)
	sel := ui.Select(val).Options(opts)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(300, 40))
	sel.Layout(cs, env)
	b.ReportAllocs()
	for b.Loop() {
		sel.Layout(cs, env)
	}
}

func BenchmarkMarkdownTableStream(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("| Col A | Col B | Col C | Col D | Col E |\n")
	sb.WriteString("| --- | --- | --- | --- | --- |\n")
	for r := range 40 {
		fmt.Fprintf(&sb, "| Row %d A | Row %d B | Row %d C | Row %d D | Row %d E |\n", r, r, r, r, r)
	}
	base := sb.String()
	src := ggui.State(base)
	md := ui.Markdown("").BindContent(src).Streaming(true)
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Loose(ggui.Sz(640, 1200))
	md.Layout(cs, env)
	chunks := []string{
		base + "| Row 40 A |",
		base + "| Row 40 A | Row 40 B |",
		base + "| Row 40 A | Row 40 B | Row 40 C |",
		base + "| Row 40 A | Row 40 B | Row 40 C | Row 40 D | Row 40 E |\n",
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ggui.RunAction(ggui.SetTo(src, chunks[i%len(chunks)]))
		md.Layout(cs, env)
		i++
	}
}

func BenchmarkTreeToggleExpandCollapse10K(b *testing.B) {
	roots := makeBenchTree(100, 100) // 10,100 nodes
	expanded := make(map[int]bool, 100)
	for _, r := range roots {
		expanded[r.ID] = true
	}
	src := ggui.State(roots)
	tree := ui.Tree(src,
		func(n benchTreeNode) int { return n.ID },
		func(n benchTreeNode) []benchTreeNode { return n.Children },
		func(r ggui.Readable[benchTreeNode]) ggui.Widget {
			return widget.TextOf(ggui.Map(r, func(n benchTreeNode) string { return n.Name }))
		},
	).Expanded(expanded).Height(400)
	p := ggui.NewWindowProbe(func() ggui.Widget { return tree }, ggui.Sz(400, 400))
	defer p.Close()
	p.Step(0)
	p.Key("Tab")
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Key("Left") // collapse Group 0 (100 children)
		p.Step(0)
		p.Key("Right") // expand Group 0
		p.Step(0)
	}
}

func BenchmarkDataTableKeystrokeFilterSorted10K(b *testing.B) {
	data := indexedRows(10_000)
	src := ggui.State(data)
	model := ui.NewTableModel(src, func(r indexedRow) int { return r.ID },
		ui.TextCol("Name", func(r indexedRow) string { return r.Name }).Sortable(func(a, b indexedRow) int {
			return strings.Compare(a.Name, b.Name)
		}),
		ui.TextCol("Copy", func(r indexedRow) string { return r.Name }),
		ui.TextCol("Upper", func(r indexedRow) string { return r.Name }),
	)
	model.ToggleSort("Name")
	_ = model.Rows()
	queries := []string{"row 9", "row 99", "row 999", "row 4", "row 42", "row 420"}
	// Warm up trigram index.
	model.SetQuery("row 123")
	_ = model.PageCount()
	model.SetQuery("row 456")
	_ = model.PageCount()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		model.SetQuery(queries[i%len(queries)])
		_ = model.PageCount()
		i++
	}
}

func BenchmarkCodeBlock2000WrappedLayout(b *testing.B) {
	var sb strings.Builder
	sb.Grow(2000 * 60)
	for i := range 2000 {
		if i%50 == 0 {
			fmt.Fprintf(&sb, "func longWrappedLine%04d(alpha, beta, gamma, delta, epsilon int) int { return alpha + beta + gamma + delta + epsilon + %d }\n", i, i)
		} else {
			fmt.Fprintf(&sb, "func short%04d(x int) int { return x + %d }\n", i, i)
		}
	}
	code := sb.String()
	env := theme.Default().Apply(ggui.Env{})
	cs := ggui.Tight(ggui.Sz(480, 320))
	b.ReportAllocs()
	for b.Loop() {
		cb := ui.CodeBlock(code).LineNumbers(true).Wrap(true).Height(320)
		cb.Layout(cs, env)
	}
}

func BenchmarkMarkdown500BlocksScrolledPaint(b *testing.B) {
	var sb strings.Builder
	for i := range 500 {
		fmt.Fprintf(&sb, "Paragraph number %d with **bold** and `code` text.\n\n", i)
	}
	md := ui.Markdown(sb.String())
	sc := widget.Scroll(md)
	p := ggui.NewWindowProbe(func() ggui.Widget { return sc }, ggui.Sz(640, 400))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Trackpad(ggui.Pt(320, 200), ggui.Pt(0, -10))
		p.Step(16 * time.Millisecond)
	}
}

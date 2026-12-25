package ui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
)

type indexedRow struct {
	ID   int
	Name string
}

func indexedRows(n int) []indexedRow {
	rows := make([]indexedRow, n)
	for i := range rows {
		rows[i] = indexedRow{ID: i, Name: fmt.Sprintf("Row %d", i)}
	}
	return rows
}

// Scrolling a table and moving through it with the keyboard cost what is
// in view: the rows are gone through, their keys read, when they change
// and not again for each frame or each row that asks where it is.
func TestATableGoesThroughItsRowsOnlyWhenTheyChange(t *testing.T) {
	const n = 20000
	keys := 0
	edited := indexedRows(n)
	rows := ggui.State(edited)
	table := ui.Table(rows, func(r indexedRow) int { keys++; return r.ID },
		ui.TextCol("Name", func(r indexedRow) string { return r.Name })).
		RowName(func(r indexedRow) string { return r.Name }).
		BindSelected(ggui.State(3)).Height(400)
	p := ggui.NewWindowProbe(func() ggui.Widget { return table }, ggui.Sz(400, 400))
	defer p.Close()
	p.Step(0)
	step := func(what string, most int, do func()) {
		t.Helper()
		keys = 0
		do()
		p.Step(16 * time.Millisecond)
		if keys > most {
			t.Errorf("%s read %d keys of %d rows, want at most %d", what, keys, n, most)
		}
	}
	for range 5 {
		step("a scroll", 100, func() { p.Trackpad(ggui.Pt(100, 200), ggui.Pt(0, -50)) })
	}
	p.Key("Tab") // which finds the selected row, going through them once
	p.Step(0)
	for range 5 {
		step("an arrow", 100, func() { p.Key("Down") })
	}

	// Rows edited in place and set again are looked at again.
	p.Trackpad(ggui.Pt(100, 200), ggui.Pt(0, 1e6))
	p.Step(time.Second)
	edited[0], edited[1] = indexedRow{ID: n, Name: "First"}, edited[0]
	ggui.RunAction(ggui.SetTo(rows, edited))
	keys = 0
	p.Step(16 * time.Millisecond)
	if keys < n {
		t.Fatalf("%d keys read after the rows changed, want all %d", keys, n)
	}
	first, ok1 := p.Find("First")
	second, ok2 := p.Find("Row 0")
	if !ok1 || !ok2 || first.Rect.Origin.Y >= second.Rect.Origin.Y {
		t.Fatalf("after the edit First is at %v (%v) and Row 0 at %v (%v)", first.Rect, ok1, second.Rect, ok2)
	}
}

// A scroll of a long table, the rows as they were.
func BenchmarkTableScroll(b *testing.B) {
	rows := ggui.State(indexedRows(100_000))
	table := ui.Table(rows, func(r indexedRow) int { return r.ID },
		ui.TextCol("Name", func(r indexedRow) string { return r.Name })).Height(600)
	p := ggui.NewWindowProbe(func() ggui.Widget { return table }, ggui.Sz(800, 600))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Trackpad(ggui.Pt(200, 300), ggui.Pt(0, -30))
		p.Step(16 * time.Millisecond)
	}
}

func BenchmarkTableMultiColumnScroll(b *testing.B) {
	rows := ggui.State(indexedRows(100_000))
	table := ui.Table(rows, func(r indexedRow) int { return r.ID },
		ui.TextCol("ID", func(r indexedRow) string { return fmt.Sprintf("#%d", r.ID) }).W(80).Right(),
		ui.TextCol("Name", func(r indexedRow) string { return r.Name }).Grow(2),
		ui.TextCol("Group", func(r indexedRow) string { return "Core" }).Center().Resizable(),
		ui.TextCol("Role", func(r indexedRow) string { return "Member" }).W(120),
		ui.TextCol("Status", func(r indexedRow) string { return "Active" }).Right(),
	).Dividers(true).Height(600)
	p := ggui.NewWindowProbe(func() ggui.Widget { return table }, ggui.Sz(800, 600))
	defer p.Close()
	p.Step(0)
	b.ReportAllocs()
	for b.Loop() {
		p.Trackpad(ggui.Pt(200, 300), ggui.Pt(0, -30))
		p.Step(16 * time.Millisecond)
	}
}

package main

import (
	"math"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
)

func TestResultValueOrder(t *testing.T) {
	values := []any{nil, math.Inf(-1), int64(-2), float64(-1.5), int64(2), float64(10), float64(9007199254740992), int64(9007199254740993), math.Inf(1), "10", "2", []byte{0}, []byte{255}}
	for i, a := range values {
		for j, b := range values {
			got := compareValue(a, b)
			if (i < j && got >= 0) || (i == j && got != 0) || (i > j && got <= 0) {
				t.Fatalf("compare(%v, %v)=%d", a, b, got)
			}
		}
	}
	if compareValue(int64(2), float64(2)) != 0 {
		t.Fatal("equivalent numbers differ")
	}
}
func TestSQLResultSearchUsesFullValuesAndDuplicateNames(t *testing.T) {
	long := ""
	for range 140 {
		long += "x"
	}
	long += "needle"
	rows := ggui.Const([]record{{ID: 1, Values: []any{int64(10), long}}, {ID: 2, Values: []any{int64(2), nil}}})
	m := ui.NewTableModel(rows, func(r record) int { return r.ID }, resultColumn(0, "value"), resultColumn(1, "value"))
	p := ggui.NewProbe(nil, ggui.Size{})
	defer p.Close()
	m.ToggleSort("column-0")
	if p.Read(m.Rows())[0].ID != 2 {
		t.Fatal("numeric order")
	}
	m.SetQuery("needle")
	if len(p.Read(m.Rows())) != 1 || p.Read(m.Rows())[0].ID != 1 {
		t.Fatal("search used truncated text")
	}
}
func TestHeadingSortQueriesWholeDatabase(t *testing.T) {
	db, path := fixture(t)
	if _, err := db.Exec(`CREATE TABLE numbers(id INTEGER PRIMARY KEY); WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<510) INSERT INTO numbers SELECT x FROM n`); err != nil {
		t.Fatal(err)
	}
	m := newModel()
	defer m.close()
	m.open(path)
	m.selectTable("numbers")
	p := newProbe(t, m)
	p.Tap("Select row 2")
	if p.Read(m.Selected) != 2 {
		t.Fatal("checkbox did not select record")
	}
	p.Tap("Select row 2")
	if p.Read(m.Selected) != 0 {
		t.Fatal("checkbox did not deselect record")
	}
	p.Tap("Sort by id")
	p.Tap("Sort by id")
	if p.Read(m.Data).Rows[0].Values[0] != int64(510) || !p.Read(m.Desc) {
		t.Fatal("sort only affected loaded page")
	}
	if p.Read(m.Offset) != 0 || p.Read(m.Selected) != 0 {
		t.Fatal("sort retained stale page/selection")
	}
	p.Tap("Sort by id")
	if p.Read(m.Sort) != "" || p.Read(m.Data).Rows[0].Values[0] != int64(1) {
		t.Fatal("sort reset")
	}
	p.Set(m.Filter, "absent")
	p.Tap("Apply")
	if _, ok := p.Semantics().Find("", "No matching rows"); !ok {
		t.Fatal("empty state missing")
	}
	p.Tap("More")
	p.Tap("Clear filters")
	if len(p.Read(m.Data).Rows) != 500 {
		t.Fatal("clear did not restore rows")
	}
}
func TestQueryResultsUseDataTable(t *testing.T) {
	_, path := fixture(t)
	m := newModel()
	defer m.close()
	m.open(path)
	p := newProbe(t, m)
	p.Set(m.SQL, `WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<12) SELECT x AS number FROM n`)
	m.execute()

	if _, ok := p.Find("Sort number"); !ok {
		t.Fatal("query sorting missing")
	}
	p.Scroll(ggui.Pt(600, 650), ggui.Pt(0, -100))
	p.Tap("Next")
	p.Scroll(ggui.Pt(600, 500), ggui.Pt(0, 100))
	if _, ok := p.Find("Select row 6"); !ok {
		t.Fatal("query pagination failed")
	}
	n, ok := p.Semantics().Find(ggui.RoleTextField, "Filter rows")
	if !ok {
		t.Fatal("query filter missing")
	}
	p.PerformAction(n.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: "12"})
	if len(p.FindAll(ggui.RoleRow)) != 1 {
		t.Fatal("query filter failed")
	}
	if len(p.Read(m.QueryData).Rows) != 12 {
		t.Fatal("presentation altered export source")
	}
}

func TestBrowseMultipleSelection(t *testing.T) {
	db, path := fixture(t)
	if _, err := db.Exec(`INSERT INTO composite VALUES('second',3,'two'),('third',4,'three')`); err != nil {
		t.Fatal(err)
	}
	m := newModel()
	defer m.close()
	m.open(path)
	m.selectTable("composite")
	p := newProbe(t, m)
	p.Tap("Select row 1")
	p.Tap("Select row 2")
	if len(p.Read(m.Selections)) != 2 || p.Read(m.Selected) != 0 {
		t.Fatal("multi-selection replaced first row")
	}
	for _, label := range []string{"Select row 1", "Select row 2"} {
		n, ok := p.Semantics().Find(ggui.RoleCheckbox, label)
		if !ok || n.Checked != ggui.TriOn {
			t.Fatal("checkbox lost selection", label)
		}
	}
	n, _ := p.Semantics().Find(ggui.RoleCheckbox, "Select page")
	if n.Checked != ggui.TriMixed {
		t.Fatal("header not mixed")
	}
	n, _ = p.Semantics().Find(ggui.RoleButton, "View / edit cell")
	if !n.Disabled {
		t.Fatal("ambiguous edit enabled")
	}
	p.Tap("Select row 1")
	if p.Read(m.Selected) != 2 || len(p.Read(m.Selections)) != 1 {
		t.Fatal("deselection changed other row")
	}
	p.Tap("Select page")
	if len(p.Read(m.Selections)) != 3 {
		t.Fatal("select all")
	}
	p.Tap("Deselect")
	if len(p.Read(m.Selections)) != 0 || p.Read(m.Selected) != 0 {
		t.Fatal("clear all")
	}
	p.Tap("Select page")
	p.Tap("Refresh")
	if len(p.Read(m.Selections)) != 0 {
		t.Fatal("refresh retained stale row IDs")
	}
}

func TestDatabasePaginationControls(t *testing.T) {
	db, path := fixture(t)
	if _, err := db.Exec(`CREATE TABLE pages(id INTEGER PRIMARY KEY); WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<63) INSERT INTO pages SELECT x FROM n`); err != nil {
		t.Fatal(err)
	}
	m := newModel()
	defer m.close()
	m.open(path)
	m.selectTable("pages")
	p := newProbe(t, m)
	p.Do(func(u ggui.UI) { m.setPageSize(u, 25) })
	if p.Read(m.Total) != 63 || p.Read(ggui.Derived(m.pageCount)) != 3 || len(p.Read(m.Data).Rows) != 25 {
		t.Fatal("page size/count")
	}

	p.Tap("Page 3")
	if p.Read(m.Offset) != 50 || len(p.Read(m.Data).Rows) != 13 || p.Read(m.Data).Limited {
		t.Fatal("last page")
	}
	m.selectRow(1, true)
	p.Tap("Previous")
	if p.Read(m.Offset) != 25 || p.Read(ggui.Derived(m.selectionCount)) != 0 {
		t.Fatal("previous page/selection")
	}
	p.Set(m.Filter, "63")
	m.apply()
	if p.Read(m.Total) != 1 || p.Read(ggui.Derived(m.pageCount)) != 1 || p.Read(m.Offset) != 0 {
		t.Fatal("filtered count")
	}
	p.Set(m.Filter, "")
	m.apply()
	p.Do(func(u ggui.UI) { m.setPage(u, 3) })
	if _, err := db.Exec(`DELETE FROM pages WHERE id>2`); err != nil {
		t.Fatal(err)
	}
	m.browse()
	if p.Read(m.Offset) != 0 || p.Read(m.Total) != 2 || len(p.Read(m.Data).Rows) != 2 {
		t.Fatal("shrinking result did not clamp page")
	}
}

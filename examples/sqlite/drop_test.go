package main

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/ironpark/ggui"
)

// newProbe drives the app around m, sized like the desktop window.
func newProbe(t *testing.T, m *model) *ggui.Probe {
	t.Helper()
	p := ggui.ProbeBuilder(func() ggui.Widget { return build(m) }, ggui.Sz(1000, 740))
	t.Cleanup(p.Close)
	m.dialogs = p.Dialogs() // so a tapped Open or Export is a recorded cancel
	return p
}

func TestDropOpensOriginalDatabase(t *testing.T) {
	_, path := fixture(t)
	m := newModel()
	defer m.close()
	p := newProbe(t, m)
	p.Set(m.ReadOnly, true)
	p.DropPaths(ggui.Pt(500, 360), path)
	if !p.Read(m.Connected) || p.Read(m.Path) != path || !p.Read(m.Locked) || len(p.Read(m.Objects)) != 3 {
		t.Fatalf("drop did not open original database: %s %s", p.Read(m.Path), p.Read(m.Error))
	}
	p.Set(m.SQL, "DELETE FROM composite")
	m.execute()
	if p.Read(m.Error) == "" {
		t.Fatal("drop ignored read-only setting")
	}
	// A second drop over the header works, even with a connection open.
	_, other := fixture(t)
	p.Set(m.ReadOnly, false)
	p.DropPaths(ggui.Pt(12, 12), other)
	if p.Read(m.Path) != other || p.Read(m.Locked) || p.Read(m.Error) != "" {
		t.Fatalf("replacement failed: %s", p.Read(m.Error))
	}
	if len(p.Read(m.QueryData).Columns) != 0 || p.Read(m.QueryStatus) != "Run SQL to see results here." {
		t.Fatal("stale results after switching databases")
	}
}

func TestInvalidDropsPreserveConnection(t *testing.T) {
	_, path := fixture(t)
	invalid := filepath.Join(t.TempDir(), "not-a-database.sqlite")
	if err := os.WriteFile(invalid, []byte("this is not SQLite"), 0600); err != nil {
		t.Fatal(err)
	}
	m := newModel()
	defer m.close()
	m.open(path)
	before := m.db
	p := newProbe(t, m)
	cases := []struct {
		name string
		drop func()
	}{
		{"invalid file", func() { p.DropPaths(ggui.Pt(600, 350), invalid) }},
		{"missing file", func() { p.DropPaths(ggui.Pt(600, 350), invalid+"-missing") }},
		{"folder", func() { p.DropPaths(ggui.Pt(600, 350), filepath.Dir(invalid)) }},
		{"multiple", func() { p.DropPaths(ggui.Pt(600, 350), path, invalid) }},
		{"no local path", func() { p.Drop(ggui.Pt(600, 350), fstest.MapFS{"data.db": {Data: []byte("SQLite format 3\x00")}}) }},
		{"busy", func() { p.Set(m.Busy, true); defer p.Set(m.Busy, false); p.DropPaths(ggui.Pt(600, 350), path) }},
		{"editing", func() {
			p.Set(m.Editing, true)
			defer p.Set(m.Editing, false)
			m.acceptDrop(ggui.DropEvent{Files: []ggui.DroppedFile{{Path: path}}})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p.Set(m.Error, "")
			tc.drop()
			if p.Read(m.Error) == "" {
				t.Fatal("missing actionable error")
			}
			if m.db != before || p.Read(m.Path) != path || !p.Read(m.Connected) {
				t.Fatal("invalid drop replaced existing connection")
			}
		})
	}
	p.Set(m.SQL, "SELECT value FROM composite")
	m.execute()
	if p.Read(m.Error) != "" || len(p.Read(m.QueryData).Rows) != 1 {
		t.Fatal("existing connection unusable", p.Read(m.Error))
	}
}

func TestQueryTableQuotesIdentifier(t *testing.T) {
	_, path := fixture(t)
	m := newModel()
	defer m.close()
	m.open(path)
	m.selectTable(`odd" name`)
	p := newProbe(t, m)
	m.queryTable()
	if p.Read(m.Tab) != 2 {
		t.Fatal("SQL editor not selected")
	}
	m.execute()
	if p.Read(m.Error) != "" || len(p.Read(m.QueryData).Rows) != 1 {
		t.Fatal("query table failed", p.Read(m.Error))
	}
}

func TestDragOverHighlightsTheWindow(t *testing.T) {
	m := newModel()
	p := newProbe(t, m)
	p.DragOver(ggui.Pt(500, 360))
	if !p.Read(m.DropHover) {
		t.Fatal("dragging over the window did not light the drop zone")
	}
	p.DragEnd()
	if p.Read(m.DropHover) {
		t.Fatal("abandoning the drag left the drop zone lit")
	}
	p.DragOver(ggui.Pt(500, 360))
	p.DropPaths(ggui.Pt(500, 360), filepath.Join(t.TempDir(), "missing.db"))
	if p.Read(m.DropHover) {
		t.Fatal("a drop left the drop zone lit")
	}
}

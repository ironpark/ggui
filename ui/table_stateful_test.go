package ui_test

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type tableRecord struct {
	key        int
	name, role string
}

func initialRecords() []tableRecord {
	return []tableRecord{{3, "Ada", "Engineer"}, {1, "Grace", "Admiral"}, {1, "Duplicate", "Writer"}, {4, "Alan", "Analyst"}, {2, "Linus", "Maintainer"}}
}

// Keep both the title and closure code pointer stable across swaps.
func recordColumns(role bool, format string) []ui.TableColumn[tableRecord] {
	return []ui.TableColumn[tableRecord]{ui.TextCol("Value", func(r tableRecord) string {
		v := r.name
		if role {
			v = r.role
		}
		return fmt.Sprintf(format, v)
	})}
}

type tableSUT struct {
	p        *ggui.Probe
	rows     *ggui.StateValue[[]tableRecord]
	cols     *ggui.StateValue[[]ui.TableColumn[tableRecord]]
	single   *ggui.StateValue[int]
	multi    *ggui.StateValue[map[int]bool]
	table    *ui.TableWidget[tableRecord, int]
	sorted   *ui.TableModel[tableRecord, int]
	baseline int
}

func newTableSUT() *tableSUT {
	s := &tableSUT{rows: ggui.State(initialRecords()), cols: ggui.State(recordColumns(false, "%s")), single: ggui.State(0), multi: ggui.State(map[int]bool{})}
	key := func(r tableRecord) int { return r.key }
	order := ui.TextCol("ID", func(r tableRecord) string { return fmt.Sprint(r.key) }).Sortable(func(a, b tableRecord) int { return cmp.Compare(a.key, b.key) })
	s.sorted = ui.NewTableModel(s.rows, key, order)
	s.sorted.SetPageSize(32)
	s.table = ui.Table(s.sorted.Rows(), key).RowName(func(r tableRecord) string { return r.name }).BindColumns(s.cols).BindSelection(s.multi)
	s.p = ggui.NewProbe(s.table, ggui.Sz(320, 320)).ExpectDiagnostics("duplicate-key")
	s.p.Frame()
	s.baseline = s.p.LiveComputations()
	return s
}

type tableReference struct {
	rows             []tableRecord
	order            int
	role, singleMode bool
	single           int
	multi            map[int]bool
}

func (m tableReference) visible() []tableRecord {
	var rows []tableRecord
	seen := map[int]bool{}
	for _, r := range m.rows {
		if !seen[r.key] {
			rows = append(rows, r)
			seen[r.key] = true
		}
	}
	if m.order != 0 {
		slices.SortFunc(rows, func(a, b tableRecord) int {
			if m.order == 1 {
				return a.key - b.key
			}
			return b.key - a.key
		})
	}
	return rows
}

type tableCommand struct {
	stateful.AlwaysPre[tableReference]
	op    string
	index int
	row   tableRecord
	role  bool
}

func (a tableCommand) String() string {
	return fmt.Sprintf("%s(%d,%+v,role=%t)", a.op, a.index, a.row, a.role)
}

func (a tableCommand) Invoke(s *tableSUT) stateful.Observation[tableReference] {
	rows := slices.Clone(reactive.Peek(s.rows))
	switch a.op {
	case "Insert":
		reactive.Set(s.rows, slices.Insert(rows, a.index, a.row))
	case "Delete":
		reactive.Set(s.rows, slices.Delete(rows, a.index, a.index+1))
	case "Update":
		rows[a.index] = a.row
		reactive.Set(s.rows, rows)
	case "Swap":
		format := "%s"
		if a.role {
			format = "[%s]"
		}
		reactive.Set(s.cols, recordColumns(a.role, format))
	case "Single":
		s.table.BindSelected(s.single)
		reactive.Set(s.single, a.row.key)
	case "Multi":
		s.table.BindSelection(s.multi)
		reactive.Set(s.multi, map[int]bool{a.row.key: true, 2: true})
	case "Sort":
		s.sorted.ToggleSort("ID")
	case "Click", "Down", "Space":
		s.p.Click(s.p.FindAll(ggui.RoleRow)[a.index].Center())
		if a.op == "Down" {
			s.p.Type(ggui.Mods{}, ggui.KeyArrowDown)
		}
		if a.op == "Space" {
			s.p.Type(ggui.Mods{}, ggui.KeySpace)
		}
	}
	return stateful.Observe(a.String(), func(m *tableReference) error {
		switch a.op {
		case "Insert":
			m.rows = slices.Insert(m.rows, a.index, a.row)
		case "Delete":
			m.rows = slices.Delete(m.rows, a.index, a.index+1)
		case "Update":
			m.rows[a.index] = a.row
		case "Swap":
			m.role = a.role
		case "Sort":
			m.order = (m.order + 1) % 3
		case "Single":
			m.singleMode = true
			m.single = a.row.key
		case "Multi":
			m.singleMode = false
			m.multi = map[int]bool{a.row.key: true, 2: true}
		case "Click", "Down", "Space":
			visible := m.visible()
			i := a.index
			if a.op == "Down" {
				i = min(i+1, len(visible)-1)
			}
			key := visible[i].key
			if m.singleMode {
				m.single = key
			} else if a.op == "Space" {
				m.multi = map[int]bool{}
			} else {
				m.multi = map[int]bool{key: true}
			}
		}
		return nil
	})
}

func checkTableState(s *tableSUT, m tableReference) error {
	if got := reactive.Peek(s.single); got != m.single {
		return fmt.Errorf("single %d want %d", got, m.single)
	}
	if got := reactive.Peek(s.multi); !maps.Equal(got, m.multi) {
		return fmt.Errorf("multi %v want %v", got, m.multi)
	}
	tree := s.p.Semantics()
	var rows, cells []ggui.SemNode
	for _, n := range tree.Nodes(ggui.RoleRow) {
		rows = append(rows, n)
	}
	for _, n := range tree.Nodes(ggui.RoleText) {
		cells = append(cells, n)
	}
	want := m.visible()
	if len(rows) != len(want) || len(cells) != len(want)+1 {
		return fmt.Errorf("want %d rows and cells in %s", len(want), tree)
	}
	for i, r := range want {
		selected := m.multi[r.key]
		if m.singleMode {
			selected = m.single == r.key
		}
		text := r.name
		if m.role {
			text = "[" + r.role + "]"
		}
		if rows[i].Name != r.name || rows[i].Selected != selected || cells[i+1].Name != text {
			return fmt.Errorf("row %d want %q selected=%v cell %q in %s", i, r.name, selected, text, tree)
		}
	}
	// Four possible keys and one column, so the initial mount is a high-water mark.
	if n := s.p.LiveComputations(); n > s.baseline {
		return fmt.Errorf("live computations %d exceed initial %d", n, s.baseline)
	}
	return nil
}

func generateTableCommand(m tableReference) homun.Gen[tableCommand] {
	return homun.Custom(func(src *homun.Source) tableCommand {
		ops := []string{"Insert", "Delete", "Update", "Swap", "Swap", "Single", "Multi", "Sort", "Click", "Down", "Space"}
		op := src.Draw(gen.OneOf(ops...))
		a := tableCommand{op: op}
		switch op {
		case "Insert", "Update", "Delete":
			if len(m.rows) == 0 {
				a.op = "Insert"
			}
			last := len(m.rows) - 1
			if a.op == "Insert" {
				last++
			}
			a.index = src.Draw(gen.IntRange(0, last))
			if a.op != "Delete" {
				key := src.Draw(gen.IntRange(1, 4))
				if a.op == "Update" {
					key = m.rows[a.index].key
				}
				v := src.Draw(gen.IntRange(0, 999))
				a.row = tableRecord{key, fmt.Sprintf("N%d-%d", key, v), fmt.Sprintf("R%d-%d", key, v)}
			}
		case "Swap":
			a.role = !m.role
		case "Single", "Multi":
			a.row.key = src.Draw(gen.IntRange(1, 4))
		case "Click", "Down", "Space":
			if n := len(m.visible()); n > 0 {
				a.index = src.Draw(gen.IntRange(0, n-1))
			} else {
				a.op = "Sort"
			}
		}
		return a
	})
}

func TestTableColumnsAndSelectionStateful(t *testing.T) {
	cfg := stateful.Config[*tableSUT, tableReference]{
		MaxSteps:       20,
		NewSUT:         newTableSUT,
		NewModel:       func() tableReference { return tableReference{rows: initialRecords(), multi: map[int]bool{}} },
		CloseSUT:       func(s *tableSUT) { s.p.AssertCleanClose(t) },
		CheckInvariant: checkTableState,
		AfterStep: func(t *homun.T, _ *tableSUT, m tableReference) {
			t.TargetNamed("duplicates", float64(len(m.rows)-len(m.visible())))
			t.TargetNamed("selected", float64(len(m.multi)))
		},
		Actions: []stateful.ActionSpec[*tableSUT, tableReference]{
			stateful.Spec[*tableSUT, tableReference]("Edit", 1, generateTableCommand),
		},
	}
	stateful.Run(t, cfg, homun.WithChecks(20))
}

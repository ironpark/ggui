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

// tableEdit places row at index of the reference rows.
type tableEdit struct {
	index int
	row   tableRecord
}

func drawRecord(src *homun.Source, key int) tableRecord {
	v := src.Draw(gen.IntRange(0, 999))
	return tableRecord{key, fmt.Sprintf("N%d-%d", key, v), fmt.Sprintf("R%d-%d", key, v)}
}

func setRows(s *tableSUT, edit func([]tableRecord) []tableRecord) {
	reactive.Set(s.rows, edit(slices.Clone(reactive.Peek(s.rows))))
}

// rowIndex draws an index below n. It stays well-formed when n is 0, and the
// rule's precondition rejects the step then, or when shrinking has removed
// the rows an index pointed at.
func rowIndex(n int) homun.Gen[int] { return gen.IntRange(0, max(0, n-1)) }

// pointer clicks a row, and moves down or toggles from it with the keyboard.
func pointer(op string) func(*tableSUT, int) struct{} {
	return func(s *tableSUT, i int) struct{} {
		s.p.Click(s.p.FindAll(ggui.RoleRow)[i].Center())
		switch op {
		case "Down":
			s.p.Type(ggui.Mods{}, ggui.KeyArrowDown)
		case "Space":
			s.p.Type(ggui.Mods{}, ggui.KeySpace)
		}
		return struct{}{}
	}
}

func stepPointer(op string) func(*tableReference, int, struct{}) error {
	return func(m *tableReference, i int, _ struct{}) error {
		visible := m.visible()
		if op == "Down" {
			i = min(i+1, len(visible)-1)
		}
		key := visible[i].key
		switch {
		case m.singleMode:
			m.single = key
		case op == "Space":
			m.multi = map[int]bool{}
		default:
			m.multi = map[int]bool{key: true}
		}
		return nil
	}
}

func tableActions() []stateful.ActionSpec[*tableSUT, tableReference] {
	none := gen.Const(struct{}{})
	key := gen.IntRange(1, 4)
	inRows := stateful.RuleOpts[tableReference, tableEdit]{Pre: func(m tableReference, a tableEdit) bool { return a.index < len(m.rows) }}
	onRow := stateful.RuleOpts[tableReference, int]{Pre: func(m tableReference, i int) bool { return i < len(m.visible()) }}
	actions := []stateful.ActionSpec[*tableSUT, tableReference]{
		stateful.Rule("Insert", 1,
			func(m tableReference) homun.Gen[tableEdit] {
				return homun.Custom(func(src *homun.Source) tableEdit {
					i := src.Draw(gen.IntRange(0, len(m.rows)))
					return tableEdit{i, drawRecord(src, src.Draw(key))}
				})
			},
			func(s *tableSUT, a tableEdit) struct{} {
				setRows(s, func(rows []tableRecord) []tableRecord { return slices.Insert(rows, a.index, a.row) })
				return struct{}{}
			},
			func(m *tableReference, a tableEdit, _ struct{}) error {
				m.rows = slices.Insert(m.rows, a.index, a.row)
				return nil
			},
			stateful.RuleOpts[tableReference, tableEdit]{Pre: func(m tableReference, a tableEdit) bool { return a.index <= len(m.rows) }}),
		stateful.Rule("Delete", 1,
			func(m tableReference) homun.Gen[tableEdit] {
				return rowIndex(len(m.rows)).Map(func(i int) tableEdit { return tableEdit{index: i} })
			},
			func(s *tableSUT, a tableEdit) struct{} {
				setRows(s, func(rows []tableRecord) []tableRecord { return slices.Delete(rows, a.index, a.index+1) })
				return struct{}{}
			},
			func(m *tableReference, a tableEdit, _ struct{}) error {
				m.rows = slices.Delete(m.rows, a.index, a.index+1)
				return nil
			},
			inRows),
		// An update keeps the row's key and changes what it shows.
		stateful.Rule("Update", 1,
			func(m tableReference) homun.Gen[tableEdit] {
				return homun.Custom(func(src *homun.Source) tableEdit {
					i := src.Draw(rowIndex(len(m.rows)))
					if i >= len(m.rows) {
						return tableEdit{index: i}
					}
					return tableEdit{i, drawRecord(src, m.rows[i].key)}
				})
			},
			func(s *tableSUT, a tableEdit) struct{} {
				setRows(s, func(rows []tableRecord) []tableRecord { rows[a.index] = a.row; return rows })
				return struct{}{}
			},
			func(m *tableReference, a tableEdit, _ struct{}) error {
				if m.rows[a.index].key != a.row.key {
					return fmt.Errorf("update changed key %d to %d", m.rows[a.index].key, a.row.key)
				}
				m.rows[a.index] = a.row
				return nil
			},
			stateful.RuleOpts[tableReference, tableEdit]{Pre: func(m tableReference, a tableEdit) bool {
				return a.index < len(m.rows) && m.rows[a.index].key == a.row.key
			}}),
		// Swapping columns flips between names and bracketed roles.
		stateful.Rule("Swap", 2,
			func(m tableReference) homun.Gen[bool] { return gen.Const(!m.role) },
			func(s *tableSUT, role bool) struct{} {
				format := "%s"
				if role {
					format = "[%s]"
				}
				reactive.Set(s.cols, recordColumns(role, format))
				return struct{}{}
			},
			func(m *tableReference, role bool, _ struct{}) error { m.role = role; return nil }),
		stateful.StaticRule("Single", 1, key,
			func(s *tableSUT, k int) struct{} {
				s.table.BindSelected(s.single)
				reactive.Set(s.single, k)
				return struct{}{}
			},
			func(m *tableReference, k int, _ struct{}) error {
				m.singleMode, m.single = true, k
				return nil
			}),
		stateful.StaticRule("Multi", 1, key,
			func(s *tableSUT, k int) struct{} {
				s.table.BindSelection(s.multi)
				reactive.Set(s.multi, map[int]bool{k: true, 2: true})
				return struct{}{}
			},
			func(m *tableReference, k int, _ struct{}) error {
				m.singleMode, m.multi = false, map[int]bool{k: true, 2: true}
				return nil
			}),
		stateful.StaticRule("Sort", 1, none,
			func(s *tableSUT, _ struct{}) struct{} { s.sorted.ToggleSort("ID"); return struct{}{} },
			func(m *tableReference, _ struct{}, _ struct{}) error { m.order = (m.order + 1) % 3; return nil }),
	}
	for _, op := range []string{"Click", "Down", "Space"} {
		actions = append(actions, stateful.Rule(op, 1,
			func(m tableReference) homun.Gen[int] { return rowIndex(len(m.visible())) },
			pointer(op), stepPointer(op), onRow))
	}
	return actions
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
		Actions: tableActions(),
	}
	stateful.Run(t, cfg, homun.WithChecks(60))
}

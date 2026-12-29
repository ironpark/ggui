package ui_test

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

const (
	dtPropID         = "ui_datatable_stateful"
	tblVirtualPropID = "ui_table_virtual_selection_stateful"
	treePropID       = "ui_tree_stateful"
	resizablePropID  = "ui_resizable_stateful"
)

func cmdMods() ggui.Mods {
	if runtime.GOOS == "darwin" {
		return ggui.Mods{Meta: true}
	}
	return ggui.Mods{Ctrl: true}
}

func failID(kind string, format string, args ...any) error {
	return homun.WithFailureID("ui_dtr:"+kind, fmt.Errorf(format, args...))
}

func semNodes(sem *ggui.SemTree, role ggui.Role) []ggui.SemNode {
	var out []ggui.SemNode
	for _, n := range sem.Nodes(role) {
		out = append(out, n)
	}
	return out
}

// ============================================================================
// Suite 1a: ui.DataTable + ui.TableModel
// ============================================================================

type dtRecord struct {
	ID    int
	Name  string
	Age   int
	Score int
}

var (
	dtNames    = [...]string{"Ada", "Grace", "Linus", "Alan", "Barbara", "Ken", "Margaret", "Donald", "Leslie", "Radia"}
	dtQueries  = [...]string{"", " ", "ada", "  GRACE ", "a", "no-such-row", "2", "ba"}
	dtPageSzs  = [...]int{-1, 0, 1, 2, 5, 10, 20}
	dtColIDs   = [...]string{"name", "age", "score"}
	dtSortIDs  = [...]string{"name", "age", "score", "note", "missing"}
	dtViewSize = [...]ggui.Size{ggui.Sz(760, 560), ggui.Sz(280, 560), ggui.Sz(520, 420)}
)

type dtSUT struct {
	p      *ggui.Probe
	rows   *ggui.StateValue[[]dtRecord]
	model  *ui.TableModel[dtRecord, int]
	viewIx int
}

func dtColumns() []ui.TableColumn[dtRecord] {
	return []ui.TableColumn[dtRecord]{
		ui.TextCol("Name", func(r dtRecord) string { return r.Name }).
			Identified("name").
			Sortable(func(a, b dtRecord) int { return cmp.Compare(a.Name, b.Name) }),
		ui.TextCol("Age", func(r dtRecord) string { return strconv.Itoa(r.Age) }).
			Identified("age").
			W(90).
			Sortable(func(a, b dtRecord) int { return cmp.Compare(a.Age, b.Age) }),
		ui.Col("Score", func(r ggui.Readable[dtRecord]) ggui.Widget {
			return widget.TextOf(ggui.Map(r, func(r dtRecord) string { return strconv.Itoa(r.Score) })).NoWrap()
		}).
			Identified("score").
			W(90).
			Sortable(func(a, b dtRecord) int { return cmp.Compare(a.Score, b.Score) }),
		ui.Col("Note", func(r ggui.Readable[dtRecord]) ggui.Widget {
			return widget.TextOf(ggui.Map(r, func(r dtRecord) string { return fmt.Sprintf("#%d", r.ID) })).NoWrap()
		}).
			Identified("note").
			W(80),
	}
}

func initialDTRecords() []dtRecord {
	return []dtRecord{
		{ID: 1, Name: "Ada", Age: 36, Score: 90},
		{ID: 2, Name: "Grace", Age: 45, Score: 95},
		{ID: 3, Name: "Linus", Age: 30, Score: 90},
		{ID: 4, Name: "Alan", Age: 41, Score: 85},
		{ID: 5, Name: "Barbara", Age: 39, Score: 95},
	}
}

func newDTSUT(rows []dtRecord, pageSize int) *dtSUT {
	src := ggui.State(slices.Clone(rows))
	m := ui.NewTableModel(src, func(r dtRecord) int { return r.ID }, dtColumns()...)
	m.SetPageSize(pageSize)
	root := widget.Column(ui.DataTable(m)).Align(widget.AlignStretch)
	p := ggui.NewProbe(root, dtViewSize[0]).Strict()
	p.Frame()
	return &dtSUT{p: p, rows: src, model: m, viewIx: 0}
}

type dtModel struct {
	rows        []dtRecord
	nextID      int
	live        stateful.Bundle[int]
	query       string
	sort        ui.TableSort
	page        int // raw page stored in TableModel
	pageSize    int
	hidden      map[string]bool
	selected    map[int]bool
	viewIx      int
	sawNarrow   bool
	sawMultiSel bool
	sawMixed    bool
	sawSorted   bool
	sawHidden   bool
	sawStaleKey bool
}

func newDTModel(rows []dtRecord, pageSize int) dtModel {
	m := dtModel{
		rows:     slices.Clone(rows),
		nextID:   len(rows) + 1,
		page:     1,
		pageSize: max(1, pageSize),
		hidden:   map[string]bool{},
		selected: map[int]bool{},
	}
	for _, r := range rows {
		m.live.Add(r.ID)
	}
	return m
}

func (m dtModel) filtered() []dtRecord {
	q := strings.ToLower(strings.TrimSpace(m.query))
	if q == "" {
		return m.rows
	}
	var out []dtRecord
	for _, r := range m.rows {
		// Searchable columns are Name and Age (TextCol).
		if strings.Contains(strings.ToLower(r.Name), q) || strings.Contains(strconv.Itoa(r.Age), q) {
			out = append(out, r)
		}
	}
	return out
}

func (m dtModel) ordered() []dtRecord {
	f := m.filtered()
	if m.sort.Column != "name" && m.sort.Column != "age" && m.sort.Column != "score" {
		return f
	}
	out := slices.Clone(f)
	cmpFn := func(a, b dtRecord) int {
		switch m.sort.Column {
		case "name":
			return cmp.Compare(a.Name, b.Name)
		case "age":
			return cmp.Compare(a.Age, b.Age)
		default:
			return cmp.Compare(a.Score, b.Score)
		}
	}
	slices.SortStableFunc(out, func(a, b dtRecord) int {
		if m.sort.Descending {
			return cmpFn(b, a)
		}
		return cmpFn(a, b)
	})
	return out
}

func (m dtModel) pageCount() int {
	n := len(m.filtered())
	return max(1, (n+m.pageSize-1)/m.pageSize)
}

func (m dtModel) clampedPage() int {
	return min(max(1, m.page), m.pageCount())
}

func (m dtModel) visible() []dtRecord {
	ord := m.ordered()
	start := min((m.clampedPage()-1)*m.pageSize, len(ord))
	return ord[start:min(start+m.pageSize, len(ord))]
}

func (m dtModel) visibleCols() int {
	n := 0
	for _, id := range []string{"name", "age", "score", "note"} {
		if !m.hidden[id] {
			n++
		}
	}
	return n
}

func (m dtModel) selectedIn(rows []dtRecord) int {
	n := 0
	for _, r := range rows {
		if m.selected[r.ID] {
			n++
		}
	}
	return n
}

func dtIDs(rows []dtRecord) []int {
	out := make([]int, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

func checkDTInvariant(s *dtSUT, m dtModel) error {
	s.p.Frame()
	if got := s.model.Query(); got != m.query {
		return failID("dt_query", "query %q want %q", got, m.query)
	}
	if got := s.model.Sort(); got != m.sort {
		return failID("dt_sort", "sort %+v want %+v", got, m.sort)
	}
	if got := s.model.PageSize(); got != m.pageSize {
		return failID("dt_pagesize", "pageSize %d want %d", got, m.pageSize)
	}
	if got := s.model.PageCount(); got != m.pageCount() {
		return failID("dt_pagecount", "pageCount %d want %d (filtered=%d size=%d)", got, m.pageCount(), len(m.filtered()), m.pageSize)
	}
	if got := s.model.Page(); got != m.clampedPage() {
		return failID("dt_page", "page %d want %d (raw=%d count=%d)", got, m.clampedPage(), m.page, m.pageCount())
	}
	wantFilt := m.filtered()
	if got := dtIDs(reactive.Get(s.model.FilteredRows())); !slices.Equal(got, dtIDs(wantFilt)) {
		return failID("dt_filtered", "filtered %v want %v", got, dtIDs(wantFilt))
	}
	wantVis := m.visible()
	if got := dtIDs(reactive.Get(s.model.Rows())); !slices.Equal(got, dtIDs(wantVis)) {
		return failID("dt_visible", "visible %v want %v", got, dtIDs(wantVis))
	}
	var wantSel []int
	for _, r := range m.rows {
		if m.selected[r.ID] {
			wantSel = append(wantSel, r.ID)
		}
	}
	if got := dtIDs(s.model.SelectedRows()); !slices.Equal(got, wantSel) {
		return failID("dt_selected_rows", "selectedRows %v want %v", got, wantSel)
	}
	for _, id := range []string{"name", "age", "score", "note"} {
		if got, want := s.model.ColumnVisible(id), !m.hidden[id]; got != want {
			return failID("dt_col_vis", "col %s visible=%v want %v", id, got, want)
		}
	}
	sem := s.p.Semantics()
	rowNodes := semNodes(sem, ggui.RoleRow)
	if len(rowNodes) != len(wantVis) {
		return failID("dt_sem_row_count", "RoleRow count %d want %d\n%s", len(rowNodes), len(wantVis), sem)
	}
	for i, wr := range wantVis {
		rn := rowNodes[i]
		wantName := strconv.Itoa(wr.ID)
		if rn.Name != wantName {
			return failID("dt_sem_row_name", "row %d name %q want %q", i, rn.Name, wantName)
		}
		wantSelRow := m.selected[wr.ID]
		if rn.Selected != wantSelRow {
			return failID("dt_sem_row_sel", "row %d (key=%d) selected=%v want %v", i, wr.ID, rn.Selected, wantSelRow)
		}
	}
	// Check Select page checkbox tri-state and disabled flag.
	selAllNode, ok := sem.Find(ggui.RoleCheckbox, "Select page")
	if !ok {
		return failID("dt_sem_selall_missing", "missing Select page checkbox\n%s", sem)
	}
	pageSelCount := m.selectedIn(wantVis)
	wantTri := ggui.TriOff
	if len(wantVis) > 0 && pageSelCount == len(wantVis) {
		wantTri = ggui.TriOn
	} else if pageSelCount > 0 {
		wantTri = ggui.TriMixed
	}
	if selAllNode.Checked != wantTri {
		return failID("dt_sem_selall_tri", "Select page checked=%v want %v (pageSel=%d vis=%d)", selAllNode.Checked, wantTri, pageSelCount, len(wantVis))
	}
	if selAllNode.Disabled != (len(wantVis) == 0) {
		return failID("dt_sem_selall_disabled", "Select page disabled=%v want %v", selAllNode.Disabled, len(wantVis) == 0)
	}
	// Empty state message parity and viewport bounds.
	emptyNode, hasEmpty := sem.Find(ggui.RoleText, "No results.")
	if hasEmpty != (len(wantVis) == 0) {
		return failID("dt_sem_empty", "empty message present=%v want %v", hasEmpty, len(wantVis) == 0)
	}
	if hasEmpty {
		vw := dtViewSize[m.viewIx].W
		if emptyNode.Rect.Origin.X < -0.5 || emptyNode.Rect.Origin.X+emptyNode.Rect.Size.W > vw+0.5 {
			return failID("dt_sem_empty_bounds", "empty message rect %v outside viewport width %v", emptyNode.Rect, vw)
		}
	}
	return nil
}

type dtSelectArgs struct {
	sel   bool
	viaUI bool
}

type dtInsertArgs struct {
	pos   int
	name  int
	age   int
	score int
}

type dtUpdateArgs struct {
	idx   int
	name  int
	age   int
	score int
}

func dtActions() []stateful.ActionSpec[*dtSUT, dtModel] {
	return []stateful.ActionSpec[*dtSUT, dtModel]{
		stateful.StaticRule("ToggleSort", 2, gen.Pair(gen.Index(len(dtSortIDs)), gen.Bool()),
			func(s *dtSUT, a gen.Tuple2[int, bool]) bool {
				col := dtSortIDs[a.First]
				if a.Second && col != "note" && col != "missing" {
					title := strings.ToUpper(col[:1]) + col[1:]
					if s.model.ColumnVisible(col) {
						if f, ok := s.p.Find("Sort " + title); ok && f.Center().X >= 0 && f.Center().X < dtViewSize[s.viewIx].W {
							s.p.Click(f.Center())
							return true
						}
					}
				}
				s.model.ToggleSort(col)
				return true
			},
			func(m *dtModel, a gen.Tuple2[int, bool], _ bool) error {
				col := dtSortIDs[a.First]
				if col == "name" || col == "age" || col == "score" {
					m.sort = m.sort.Toggle(col)
					m.page = 1
					if m.sort.Column != "" {
						m.sawSorted = true
					}
				}
				return nil
			}),

		stateful.StaticRule("SetQuery", 2, gen.Pair(gen.Index(len(dtQueries)), gen.Bool()),
			func(s *dtSUT, a gen.Tuple2[int, bool]) struct{} {
				q := dtQueries[a.First]
				if a.Second {
					if n, ok := s.p.Semantics().Find(ggui.RoleTextField, "Filter rows"); ok {
						s.p.PerformAction(n.ID, ggui.SemanticsAction{Kind: ggui.ActionSetValue, Text: q})
						return struct{}{}
					}
				}
				s.model.SetQuery(q)
				return struct{}{}
			},
			func(m *dtModel, a gen.Tuple2[int, bool], _ struct{}) error {
				q := dtQueries[a.First]
				if q != m.query {
					m.query = q
					m.page = 1
				}
				return nil
			}),

		stateful.Rule("InsertRow", 3,
			func(m dtModel) homun.Gen[dtInsertArgs] {
				return homun.Custom(func(src *homun.Source) dtInsertArgs {
					return dtInsertArgs{
						pos:   src.Draw(gen.IntRange(0, len(m.rows))),
						name:  src.Draw(gen.Index(len(dtNames))),
						age:   src.Draw(gen.IntRange(18, 80)),
						score: src.Draw(gen.IntRange(0, 100)),
					}
				})
			},
			func(s *dtSUT, a dtInsertArgs) int {
				cur := slices.Clone(reactive.Peek(s.rows))
				nextID := 1
				for _, r := range cur {
					if r.ID >= nextID {
						nextID = r.ID + 1
					}
				}
				rec := dtRecord{ID: nextID, Name: dtNames[a.name], Age: a.age, Score: a.score}
				s.p.Set(s.rows, slices.Insert(cur, min(a.pos, len(cur)), rec))
				return nextID
			},
			func(m *dtModel, a dtInsertArgs, gotID int) error {
				id := m.nextID
				if gotID > id {
					// If source shrank from the end earlier, nextID in SUT may be lower; sync only when equal.
					id = gotID
				} else {
					id = gotID
				}
				m.nextID = max(m.nextID, id+1)
				rec := dtRecord{ID: id, Name: dtNames[a.name], Age: a.age, Score: a.score}
				pos := min(a.pos, len(m.rows))
				m.rows = slices.Insert(m.rows, pos, rec)
				m.live.Add(id)
				return nil
			},
			stateful.RuleOpts[dtModel, dtInsertArgs]{Pre: func(m dtModel, a dtInsertArgs) bool {
				return len(m.rows) < 25 && a.pos <= len(m.rows)
			}}),

		stateful.Rule("DeleteRow", 1,
			func(m dtModel) homun.Gen[int] { return gen.IntRange(0, max(0, len(m.rows)-1)) },
			func(s *dtSUT, idx int) int {
				cur := slices.Clone(reactive.Peek(s.rows))
				if idx < 0 || idx >= len(cur) {
					return -1
				}
				id := cur[idx].ID
				s.p.Set(s.rows, slices.Delete(cur, idx, idx+1))
				return id
			},
			func(m *dtModel, idx int, id int) error {
				if id != m.rows[idx].ID {
					return failID("dt_delete_id", "deleted id %d want %d", id, m.rows[idx].ID)
				}
				m.rows = slices.Delete(m.rows, idx, idx+1)
				m.live.Remove(id)
				return nil
			},
			stateful.RuleOpts[dtModel, int]{Pre: func(m dtModel, idx int) bool {
				return idx >= 0 && idx < len(m.rows)
			}}),

		stateful.Rule("UpdateRow", 2,
			func(m dtModel) homun.Gen[dtUpdateArgs] {
				return homun.Custom(func(src *homun.Source) dtUpdateArgs {
					return dtUpdateArgs{
						idx:   src.Draw(gen.IntRange(0, max(0, len(m.rows)-1))),
						name:  src.Draw(gen.Index(len(dtNames))),
						age:   src.Draw(gen.IntRange(18, 80)),
						score: src.Draw(gen.IntRange(0, 100)),
					}
				})
			},
			func(s *dtSUT, a dtUpdateArgs) struct{} {
				cur := slices.Clone(reactive.Peek(s.rows))
				if a.idx >= 0 && a.idx < len(cur) {
					cur[a.idx] = dtRecord{ID: cur[a.idx].ID, Name: dtNames[a.name], Age: a.age, Score: a.score}
					s.p.Set(s.rows, cur)
				}
				return struct{}{}
			},
			func(m *dtModel, a dtUpdateArgs, _ struct{}) error {
				m.rows[a.idx] = dtRecord{ID: m.rows[a.idx].ID, Name: dtNames[a.name], Age: a.age, Score: a.score}
				return nil
			},
			stateful.RuleOpts[dtModel, dtUpdateArgs]{Pre: func(m dtModel, a dtUpdateArgs) bool {
				return a.idx >= 0 && a.idx < len(m.rows)
			}}),

		stateful.MixedBundleRule("SelectRow", 6,
			func(m dtModel) stateful.Bundle[int] { return m.live },
			0.75,
			gen.IntRange(100, 110),
			func(_ int, _ dtModel) homun.Gen[dtSelectArgs] {
				return homun.Custom(func(src *homun.Source) dtSelectArgs {
					return dtSelectArgs{sel: src.Draw(gen.Bool()), viaUI: src.Draw(gen.Bool())}
				})
			},
			func(s *dtSUT, key int, a dtSelectArgs) struct{} {
				if a.viaUI {
					label := fmt.Sprintf("Select row %d", key)
					if n, ok := s.p.Semantics().Find(ggui.RoleCheckbox, label); ok {
						want := ggui.ActionPress
						s.p.PerformAction(n.ID, ggui.SemanticsAction{Kind: want})
						return struct{}{}
					}
				}
				s.model.Select(key, a.sel)
				return struct{}{}
			},
			func(m *dtModel, key int, a dtSelectArgs, _ struct{}) error {
				if !m.live.Contains(key) {
					m.sawStaleKey = true
				}
				vis := m.visible()
				onPage := slices.ContainsFunc(vis, func(r dtRecord) bool { return r.ID == key })
				if a.viaUI && onPage {
					if m.selected[key] {
						delete(m.selected, key)
					} else {
						m.selected[key] = true
					}
				} else {
					if a.sel {
						m.selected[key] = true
					} else {
						delete(m.selected, key)
					}
				}
				ps := m.selectedIn(vis)
				if ps > 0 && ps < len(vis) {
					m.sawMixed = true
				}
				if m.selectedIn(m.rows) >= 2 {
					m.sawMultiSel = true
				}
				return nil
			}),

		stateful.StaticRule("SelectPage", 2, gen.Bool(),
			func(s *dtSUT, sel bool) struct{} {
				s.model.SelectPage(sel)
				return struct{}{}
			},
			func(m *dtModel, sel bool, _ struct{}) error {
				for _, r := range m.visible() {
					if sel {
						m.selected[r.ID] = true
					} else {
						delete(m.selected, r.ID)
					}
				}
				if m.selectedIn(m.rows) >= 2 {
					m.sawMultiSel = true
				}
				return nil
			}),

		stateful.StaticRule("ReplaceRows", 1, gen.IntRange(0, 8),
			func(s *dtSUT, count int) struct{} {
				next := make([]dtRecord, count)
				for i := range count {
					id := 200 + i
					next[i] = dtRecord{ID: id, Name: dtNames[i%len(dtNames)], Age: 20 + i*3, Score: 50 + i*5}
				}
				s.p.Set(s.rows, next)
				return struct{}{}
			},
			func(m *dtModel, count int, _ struct{}) error {
				for _, r := range m.rows {
					m.live.Remove(r.ID)
				}
				next := make([]dtRecord, count)
				for i := range count {
					id := 200 + i
					next[i] = dtRecord{ID: id, Name: dtNames[i%len(dtNames)], Age: 20 + i*3, Score: 50 + i*5}
					m.live.Add(id)
				}
				m.rows = next
				m.nextID = max(m.nextID, 200+count)
				return nil
			}),

		stateful.StaticRule("SetPage", 2, gen.IntRange(-1, 6),
			func(s *dtSUT, page int) struct{} {
				s.model.SetPage(page)
				return struct{}{}
			},
			func(m *dtModel, page int, _ struct{}) error {
				m.page = min(max(1, page), m.pageCount())
				return nil
			}),

		stateful.StaticRule("SetPageSize", 1, gen.Index(len(dtPageSzs)),
			func(s *dtSUT, ix int) struct{} {
				s.model.SetPageSize(dtPageSzs[ix])
				return struct{}{}
			},
			func(m *dtModel, ix int, _ struct{}) error {
				sz := max(1, dtPageSzs[ix])
				if sz != m.pageSize {
					m.pageSize = sz
					m.page = 1
				}
				return nil
			}),

		stateful.StaticRule("ToggleColumn", 2, gen.Index(len(dtColIDs)),
			func(s *dtSUT, ix int) struct{} {
				id := dtColIDs[ix]
				s.model.SetColumnVisible(id, !s.model.ColumnVisible(id))
				return struct{}{}
			},
			func(m *dtModel, ix int, _ struct{}) error {
				id := dtColIDs[ix]
				if m.hidden[id] {
					delete(m.hidden, id)
				} else if m.visibleCols() > 1 {
					m.hidden[id] = true
					m.sawHidden = true
				}
				return nil
			}),

		stateful.StaticRule("ResizeViewport", 4, gen.Index(len(dtViewSize)),
			func(s *dtSUT, ix int) struct{} {
				s.viewIx = ix
				s.p.Resize(dtViewSize[ix])
				return struct{}{}
			},
			func(m *dtModel, ix int, _ struct{}) error {
				m.viewIx = ix
				if ix == 1 {
					m.sawNarrow = true
				}
				return nil
			}),
	}
}

func dataTableProperty(t *homun.T) {
	initPageSz := t.Draw("init_page_size", gen.OneOf(2, 5, 1, 10))
	initRows := initialDTRecords()
	// The actions alone empty the table in about one case in twelve, too
	// seldom for a run to be sure of meeting it.
	if t.Draw("starts_empty", gen.BoolP(0.2)) {
		initRows = nil
	}
	var last dtModel
	sawEmpty := false
	cfg := stateful.Config[*dtSUT, dtModel]{
		MaxSteps:       9,
		NewSUT:         func() *dtSUT { return newDTSUT(initRows, initPageSz) },
		NewModel:       func() dtModel { return newDTModel(initRows, initPageSz) },
		CloseSUT:       func(s *dtSUT) { s.p.AssertCleanClose(t.TB()) },
		CheckInvariant: checkDTInvariant,
		AfterStep: func(_ *homun.T, _ *dtSUT, m dtModel) {
			last = m
			sawEmpty = sawEmpty || len(m.visible()) == 0
		},
		Actions: dtActions(),
	}
	stateful.Property(cfg)(t)
	t.Sometimes("dt_empty_state", sawEmpty)
	t.Sometimes("dt_narrow_viewport", last.sawNarrow)
	t.Sometimes("dt_mixed_page_sel", last.sawMixed)
	t.Sometimes("dt_sorted", last.sawSorted)
	t.Sometimes("dt_hidden_col", last.sawHidden)
	t.Sometimes("dt_stale_key", last.sawStaleKey)
	t.CoverBool("dt_had_multi_sel", 10, 5, last.sawMultiSel)
}

func TestDataTableStatefulHomun(t *testing.T) {
	homun.Check(t, dataTableProperty,
		homun.WithPropID(dtPropID),
		homun.WithChecks(80),
	)
}

func FuzzDataTableStatefulHomun(f *testing.F) {
	homun.Fuzz(f, dataTableProperty, homun.WithPropID(dtPropID))
}

// ============================================================================
// Suite 1b: ui.Table virtual scrolling, Shift-range selection, column resize
// ============================================================================

type tblRec struct {
	Key   int
	Label string
}

type tblSelMode int

const (
	tblModeMulti tblSelMode = iota
	tblModeSingle
	tblModeReadOnly
)

type tblSUT struct {
	p          *ggui.Probe
	rows       *ggui.StateValue[[]tblRec]
	cols       *ggui.StateValue[[]ui.TableColumn[tblRec]]
	single     *ggui.StateValue[int]
	multi      *ggui.StateValue[map[int]bool]
	readonly   *ggui.StateValue[map[int]bool]
	rtl        *ggui.StateValue[bool]
	table      *ui.TableWidget[tblRec, int]
	size       ggui.Size
	withFooter bool
	withResize bool
}

func makeTblCols(withResize bool) []ui.TableColumn[tblRec] {
	c0 := ui.TextCol("Key", func(r tblRec) string { return strconv.Itoa(r.Key) }).W(70)
	if withResize {
		c0 = c0.Resizable()
	}
	c1 := ui.TextCol("Label", func(r tblRec) string { return r.Label }).Grow(1)
	return []ui.TableColumn[tblRec]{c0, c1}
}

func newTblSUT(rows []tblRec, mode tblSelMode, h float64, withFooter, withResize bool) *tblSUT {
	src := ggui.State(slices.Clone(rows))
	cols := ggui.State(makeTblCols(withResize))
	single := ggui.State(0)
	multi := ggui.State(map[int]bool{})
	ro := ggui.State(map[int]bool{})
	rtl := ggui.State(false)
	tbl := ui.Table(src, func(r tblRec) int { return r.Key }).
		BindColumns(cols).
		RowHeight(32).
		Height(h).
		Dividers(true).
		Caption("Virtual Table").
		Toolbar(widget.Text("Toolbar")).
		RowName(func(r tblRec) string { return r.Label })
	if withFooter {
		tbl = tbl.Footer(widget.Text("Count"), widget.Text("Total"))
	}
	switch mode {
	case tblModeMulti:
		tbl = tbl.BindSelection(multi)
	case tblModeSingle:
		tbl = tbl.BindSelected(single)
	case tblModeReadOnly:
		tbl = tbl.BindSelectedRows(ro)
	}
	root := ggui.Reactive(func() ggui.Widget {
		dir := ggui.DirLTR
		if reactive.Get(rtl) {
			dir = ggui.DirRTL
		}
		return ggui.Directionality(dir, tbl)
	})
	sz := ggui.Sz(320, max(120, h+96))
	p := ggui.NewProbe(root, sz).Strict()
	p.Frame()
	return &tblSUT{
		p:          p,
		rows:       src,
		cols:       cols,
		single:     single,
		multi:      multi,
		readonly:   ro,
		rtl:        rtl,
		table:      tbl,
		size:       sz,
		withFooter: withFooter,
		withResize: withResize,
	}
}

type tblModel struct {
	rows       []tblRec
	live       stateful.Bundle[int]
	hasSingle  bool
	hasMulti   bool
	hasRO      bool
	single     int
	multi      map[int]bool
	readonly   map[int]bool
	anchorKey  int
	hasAnchor  bool
	activeKey  int
	hasActive  bool
	nextKey    int
	height     float64
	rtl        bool
	colWidth   float64
	sawShift   bool
	sawCmd     bool
	sawResize  bool
	sawJump    bool
	sawDeleted bool
	sawRTL     bool
}

func newTblModel(rows []tblRec, mode tblSelMode, h float64) tblModel {
	m := tblModel{
		rows:      slices.Clone(rows),
		hasSingle: mode == tblModeSingle,
		hasMulti:  mode == tblModeMulti,
		hasRO:     mode == tblModeMulti || mode == tblModeReadOnly,
		multi:     map[int]bool{},
		readonly:  map[int]bool{},
		nextKey:   len(rows) + 1,
		height:    h,
		colWidth:  70,
	}
	for _, r := range rows {
		m.live.Add(r.Key)
	}
	return m
}

func (m tblModel) rowIdx(key int) int {
	return slices.IndexFunc(m.rows, func(r tblRec) bool { return r.Key == key })
}

func (m tblModel) isSelected(key int) bool {
	if m.hasMulti && m.multi[key] {
		return true
	}
	if m.hasRO && !m.hasMulti && m.readonly[key] {
		return true
	}
	return m.hasSingle && m.single == key
}

func (m *tblModel) selectAt(idx int, extend, toggle bool) {
	if idx < 0 || idx >= len(m.rows) {
		return
	}
	k := m.rows[idx].Key
	next := map[int]bool{}
	switch {
	case extend && m.hasAnchor:
		from := m.rowIdx(m.anchorKey)
		if from < 0 {
			from = idx
		}
		for j := min(from, idx); j <= max(from, idx); j++ {
			next[m.rows[j].Key] = true
		}
		m.sawShift = true
	case toggle:
		maps.Copy(next, m.multi)
		if next[k] {
			delete(next, k)
		} else {
			next[k] = true
		}
		m.anchorKey, m.hasAnchor = k, true
		m.sawCmd = true
	default:
		next[k] = true
		m.anchorKey, m.hasAnchor = k, true
	}
	m.multi = next
}

func checkTblInvariant(s *tblSUT, m tblModel) error {
	s.p.Frame()
	if got := reactive.Peek(s.single); got != m.single {
		return failID("tbl_single", "single=%d want %d", got, m.single)
	}
	if got := reactive.Peek(s.multi); !maps.Equal(got, m.multi) {
		return failID("tbl_multi", "multi=%v want %v", got, m.multi)
	}
	if got := reactive.Peek(s.readonly); !maps.Equal(got, m.readonly) {
		return failID("tbl_readonly", "readonly=%v want %v", got, m.readonly)
	}
	sem := s.p.Semantics()
	rowNodes := semNodes(sem, ggui.RoleRow)
	// VirtualList renders only visible rows (plus overscan), so every rendered row must
	// match the corresponding row in m.rows by Now/Max, Name, and Selected.
	for _, rn := range rowNodes {
		if len(m.rows) == 0 {
			return failID("tbl_unexpected_row", "unexpected row %q when empty", rn.Name)
		}
		if int(rn.Max) != len(m.rows) {
			return failID("tbl_sem_max", "row %q Max=%v want %d", rn.Name, rn.Max, len(m.rows))
		}
		idx := int(rn.Now) - 1
		if idx < 0 || idx >= len(m.rows) {
			return failID("tbl_sem_now", "row %q Now=%v out of [1,%d]", rn.Name, rn.Now, len(m.rows))
		}
		want := m.rows[idx]
		if rn.Name != want.Label {
			return failID("tbl_sem_name", "row idx=%d name=%q want %q", idx, rn.Name, want.Label)
		}
		if rn.Selected != m.isSelected(want.Key) {
			return failID("tbl_sem_sel", "row idx=%d (key=%d) selected=%v want %v (single=%v multi=%v ro=%v)", idx, want.Key, rn.Selected, m.isSelected(want.Key), m.hasSingle, m.hasMulti, m.hasRO)
		}
	}
	if s.withResize {
		if txt, ok := sem.Find(ggui.RoleText, "Key"); ok {
			hdr := sem.At(txt.Parent)
			wantW := min(m.colWidth, s.size.W)
			if hdr.Role == ggui.RoleHeader && math.Abs(hdr.Rect.Size.W-wantW) > 1.0 {
				return failID("tbl_col_width", "Key header width=%v want %v (raw=%v rtl=%v)", hdr.Rect.Size.W, wantW, m.colWidth, m.rtl)
			}
		}
	}
	return nil
}

func tblRowFound(s *tblSUT, label string) (ggui.Found, bool) {
	return s.p.FindRole(ggui.RoleRow, label)
}

func tblActions() []stateful.ActionSpec[*tblSUT, tblModel] {
	return []stateful.ActionSpec[*tblSUT, tblModel]{
		stateful.Rule("InsertRow", 3,
			func(m tblModel) homun.Gen[int] { return gen.IntRange(0, len(m.rows)) },
			func(s *tblSUT, pos int) int {
				cur := slices.Clone(reactive.Peek(s.rows))
				nextKey := 1
				for _, r := range cur {
					if r.Key >= nextKey {
						nextKey = r.Key + 1
					}
				}
				rec := tblRec{Key: nextKey, Label: fmt.Sprintf("Row %d", nextKey)}
				s.p.Set(s.rows, slices.Insert(cur, min(pos, len(cur)), rec))
				return nextKey
			},
			func(m *tblModel, pos int, gotKey int) error {
				rec := tblRec{Key: gotKey, Label: fmt.Sprintf("Row %d", gotKey)}
				m.nextKey = max(m.nextKey, gotKey+1)
				m.rows = slices.Insert(m.rows, min(pos, len(m.rows)), rec)
				m.live.Add(gotKey)
				return nil
			},
			stateful.RuleOpts[tblModel, int]{Pre: func(m tblModel, pos int) bool {
				return len(m.rows) < 60 && pos <= len(m.rows)
			}}),

		stateful.Rule("DeleteRow", 5,
			func(m tblModel) homun.Gen[int] { return gen.IntRange(0, max(0, len(m.rows)-1)) },
			func(s *tblSUT, idx int) int {
				cur := slices.Clone(reactive.Peek(s.rows))
				if idx < 0 || idx >= len(cur) {
					return -1
				}
				k := cur[idx].Key
				s.p.Set(s.rows, slices.Delete(cur, idx, idx+1))
				return k
			},
			func(m *tblModel, idx int, k int) error {
				if k != m.rows[idx].Key {
					return failID("tbl_delete_key", "deleted key %d want %d", k, m.rows[idx].Key)
				}
				m.rows = slices.Delete(m.rows, idx, idx+1)
				m.live.Remove(k)
				if m.hasAnchor && m.anchorKey == k {
					m.sawDeleted = true
				}
				if m.hasActive && m.activeKey == k {
					m.sawDeleted = true
				}
				return nil
			},
			stateful.RuleOpts[tblModel, int]{Pre: func(m tblModel, idx int) bool {
				return idx >= 0 && idx < len(m.rows)
			}}),

		stateful.MixedBundleRule("ClickVisibleRow", 4,
			func(m tblModel) stateful.Bundle[int] { return m.live },
			0.9,
			gen.IntRange(900, 910),
			func(_ int, _ tblModel) homun.Gen[int] { return gen.IntRange(0, 2) }, // 0=plain, 1=shift, 2=cmd
			func(s *tblSUT, key int, modKind int) bool {
				rows := reactive.Peek(s.rows)
				idx := slices.IndexFunc(rows, func(r tblRec) bool { return r.Key == key })
				if idx < 0 {
					return false
				}
				found, ok := tblRowFound(s, rows[idx].Label)
				if !ok || found.Rect.Size.W <= 0 || found.Rect.Size.H <= 0 {
					return false
				}
				mods := ggui.Mods{}
				if modKind == 1 {
					mods.Shift = true
				} else if modKind == 2 {
					mods = cmdMods()
				}
				s.p.ClickWith(found.Center(), mods)
				return true
			},
			func(m *tblModel, key int, modKind int, clicked bool) error {
				if !clicked || (!m.hasMulti && !m.hasSingle) {
					return nil
				}
				idx := m.rowIdx(key)
				if idx < 0 {
					return nil
				}
				m.activeKey, m.hasActive = key, true
				if m.hasMulti {
					m.selectAt(idx, modKind == 1, modKind == 2)
				}
				if m.hasSingle {
					m.single = key
				}
				return nil
			}),

		stateful.StaticRule("KeyNav", 7, gen.Pair(gen.OneOf(
			ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyHome, ggui.KeyEnd,
			ggui.KeyPageDown, ggui.KeyPageUp, ggui.KeySpace, ggui.KeyA,
		), gen.Bool()),
			func(s *tblSUT, a gen.Tuple2[ggui.KeyboardKey, bool]) int {
				key, shift := a.First, a.Second
				if fn, ok := s.p.Semantics().Focused(); !ok || fn.Role != ggui.RoleRow {
					s.p.Type(ggui.Mods{}, ggui.KeyTab)
				}
				if fn, ok := s.p.Semantics().Focused(); !ok || fn.Role != ggui.RoleRow {
					return -2 // no visible row currently focusable (collapsed viewport or active row scrolled off)
				}
				if key == ggui.KeyA {
					s.p.Type(cmdMods(), ggui.KeyA)
					return -1
				}
				mods := ggui.Mods{}
				if shift && key != ggui.KeySpace {
					mods.Shift = true
				}
				s.p.Type(mods, key)
				if fn, ok := s.p.Semantics().Focused(); ok && fn.Role == ggui.RoleRow {
					return int(fn.Now) - 1
				}
				return -1
			},
			func(m *tblModel, a gen.Tuple2[ggui.KeyboardKey, bool], gotIdx int) error {
				if gotIdx == -2 || len(m.rows) == 0 || (!m.hasMulti && !m.hasSingle) {
					return nil
				}
				key, shift := a.First, a.Second
				if key == ggui.KeyHome || key == ggui.KeyEnd || key == ggui.KeyPageDown || key == ggui.KeyPageUp {
					m.sawJump = true
				}
				if key == ggui.KeyA {
					if m.hasMulti {
						all := make(map[int]bool, len(m.rows))
						for _, r := range m.rows {
							all[r.Key] = true
						}
						m.multi = all
					}
					return nil
				}
				if gotIdx < 0 || gotIdx >= len(m.rows) {
					return nil
				}
				// Space toggles the currently focused row in multi mode.
				if key == ggui.KeySpace {
					if m.hasMulti {
						m.selectAt(gotIdx, false, true)
					} else if m.hasSingle {
						m.single = m.rows[gotIdx].Key
					}
					m.activeKey, m.hasActive = m.rows[gotIdx].Key, true
					return nil
				}
				m.activeKey, m.hasActive = m.rows[gotIdx].Key, true
				if m.hasMulti {
					m.selectAt(gotIdx, shift, false)
				} else if m.hasSingle {
					m.single = m.rows[gotIdx].Key
				}
				return nil
			}),

		stateful.StaticRule("SwitchMode", 2, gen.OneOf(tblModeMulti, tblModeSingle, tblModeReadOnly),
			func(s *tblSUT, mode tblSelMode) struct{} {
				switch mode {
				case tblModeMulti:
					s.table.BindSelection(s.multi)
				case tblModeSingle:
					s.table.BindSelected(s.single)
				case tblModeReadOnly:
					s.table.BindSelectedRows(s.readonly)
				}
				return struct{}{}
			},
			func(m *tblModel, mode tblSelMode, _ struct{}) error {
				switch mode {
				case tblModeMulti:
					m.hasMulti, m.hasRO, m.hasSingle = true, true, false
				case tblModeSingle:
					m.hasSingle, m.hasMulti, m.hasRO = true, false, false
				case tblModeReadOnly:
					// Documented contract: BindSelectedRows detaches BindSelection but preserves BindSelected.
					m.hasRO, m.hasMulti = true, false
				}
				return nil
			}),

		stateful.StaticRule("ResizeColumn", 3, gen.IntRange(-60, 120),
			func(s *tblSUT, delta int) bool {
				if !s.withResize {
					return false
				}
				sem := s.p.Semantics()
				txt, ok := sem.Find(ggui.RoleText, "Key")
				if !ok {
					return false
				}
				hdr := sem.At(txt.Parent)
				if hdr.Role != ggui.RoleHeader || hdr.Rect.Size.H < 4 || hdr.Rect.Origin.Y+hdr.Rect.Size.H/2 > s.size.H {
					return false
				}
				if f, ok := s.p.Find("Toolbar"); ok && f.Rect.Origin.Y+f.Rect.Size.H > hdr.Rect.Origin.Y+hdr.Rect.Size.H/2 {
					return false
				}
				edgeX := hdr.Rect.Origin.X + hdr.Rect.Size.W - 2
				edgeY := hdr.Rect.Origin.Y + hdr.Rect.Size.H/2
				s.p.Press(ggui.Pt(edgeX, edgeY))
				s.p.Move(ggui.Pt(edgeX+float64(delta), edgeY))
				s.p.Release(ggui.Pt(edgeX+float64(delta), edgeY))
				return true
			},
			func(m *tblModel, delta int, did bool) error {
				if did {
					m.colWidth = max(24, m.colWidth+float64(delta))
					m.sawResize = true
				}
				return nil
			}),

		stateful.StaticRule("ScrollViewport", 2, gen.IntRange(-300, 300),
			func(s *tblSUT, dy int) struct{} {
				s.p.Scroll(ggui.Pt(160, 100), ggui.Pt(0, float64(dy)))
				return struct{}{}
			},
			func(m *tblModel, _ int, _ struct{}) error {
				m.sawJump = true
				return nil
			}),

		stateful.StaticRule("ToggleRTL", 3, gen.Bool(),
			func(s *tblSUT, rtl bool) struct{} {
				s.p.Set(s.rtl, rtl)
				return struct{}{}
			},
			func(m *tblModel, rtl bool, _ struct{}) error {
				m.rtl = rtl
				if rtl {
					m.sawRTL = true
				}
				return nil
			}),

		stateful.StaticRule("SetTableHeight", 1, gen.OneOf(0.0, 24.0, 140.0, 240.0),
			func(s *tblSUT, h float64) struct{} {
				s.table.Height(h)
				return struct{}{}
			},
			func(m *tblModel, h float64, _ struct{}) error {
				m.height = h
				if h == 24.0 {
					m.sawJump = true
				}
				return nil
			}),
	}
}

func initialTblRecords(n int) []tblRec {
	out := make([]tblRec, n)
	for i := range n {
		k := i + 1
		out[i] = tblRec{Key: k, Label: fmt.Sprintf("Row %d", k)}
	}
	return out
}

func tableVirtualSelectionProperty(t *homun.T) {
	n := t.Draw("init_rows", gen.IntRange(4, 24))
	mode := t.Draw("init_mode", gen.OneOf(tblModeMulti, tblModeSingle, tblModeReadOnly))
	h := t.Draw("init_height", gen.OneOf(140.0, 220.0))
	withFooter := t.Draw("with_footer", gen.Bool())
	withResize := t.Draw("with_resize", gen.BoolP(0.65))
	rows := initialTblRecords(n)
	var last tblModel
	cfg := stateful.Config[*tblSUT, tblModel]{
		MaxSteps:       14,
		NewSUT:         func() *tblSUT { return newTblSUT(rows, mode, h, withFooter, withResize) },
		NewModel:       func() tblModel { return newTblModel(rows, mode, h) },
		CloseSUT:       func(s *tblSUT) { s.p.AssertCleanClose(t.TB()) },
		CheckInvariant: checkTblInvariant,
		AfterStep: func(_ *homun.T, _ *tblSUT, m tblModel) {
			last = m
		},
		Actions: tblActions(),
	}
	stateful.Property(cfg)(t)
	t.Sometimes("tbl_shift_range", last.sawShift)
	t.Sometimes("tbl_cmd_toggle", last.sawCmd)
	t.Sometimes("tbl_col_resize", last.sawResize)
	t.Sometimes("tbl_viewport_jump", last.sawJump)
	t.Sometimes("tbl_deleted_anchor_or_active", last.sawDeleted)
	t.Sometimes("tbl_rtl", last.sawRTL)
}

func TestTableVirtualSelectionHomun(t *testing.T) {
	homun.Check(t, tableVirtualSelectionProperty,
		homun.WithPropID(tblVirtualPropID),
		homun.WithChecks(160),
	)
}

func FuzzTableVirtualSelectionHomun(f *testing.F) {
	homun.Fuzz(f, tableVirtualSelectionProperty, homun.WithPropID(tblVirtualPropID))
}

// ============================================================================
// Suite 2: ui.Tree
// ============================================================================

type tNode struct {
	ID   int
	Name string
	Kids []tNode
}

type tFlat struct {
	ID          int
	Name        string
	Depth       int
	ParentIdx   int
	HasChildren bool
	Open        bool
}

type treeModel struct {
	roots         []tNode
	live          stateful.Bundle[int]
	expanded      map[int]bool
	collapsed     map[int]bool
	collapsedMode bool
	selected      int
	nextID        int
	height        float64
	chevrons      bool
	sawExpand     bool
	sawCollapse   bool
	sawMutate     bool
	sawVirtual    bool
	sawA11y       bool
	sawTabStop    bool
	sawStale      bool
}

func cloneTNodes(xs []tNode) []tNode {
	out := make([]tNode, len(xs))
	for i, n := range xs {
		out[i] = tNode{ID: n.ID, Name: n.Name, Kids: cloneTNodes(n.Kids)}
	}
	return out
}

func addAllIDs(b *stateful.Bundle[int], xs []tNode) {
	for _, n := range xs {
		b.Add(n.ID)
		addAllIDs(b, n.Kids)
	}
}

func newTreeModel(roots []tNode, collapsedMode bool, height float64, chevrons bool) treeModel {
	m := treeModel{
		roots:         cloneTNodes(roots),
		expanded:      map[int]bool{},
		collapsed:     map[int]bool{},
		collapsedMode: collapsedMode,
		nextID:        8,
		height:        height,
		chevrons:      chevrons,
		sawVirtual:    height > 0,
	}
	addAllIDs(&m.live, m.roots)
	return m
}

func (m treeModel) activeMap() map[int]bool {
	if m.collapsedMode {
		return m.collapsed
	}
	return m.expanded
}

func (m treeModel) flatten() []tFlat {
	var out []tFlat
	openMap := m.activeMap()
	var walk func([]tNode, int, int)
	walk = func(items []tNode, depth, parent int) {
		for _, n := range items {
			has := len(n.Kids) > 0
			open := has && (openMap[n.ID] != m.collapsedMode)
			idx := len(out)
			out = append(out, tFlat{ID: n.ID, Name: n.Name, Depth: depth, ParentIdx: parent, HasChildren: has, Open: open})
			if open {
				walk(n.Kids, depth+1, idx)
			}
		}
	}
	walk(m.roots, 0, -1)
	return out
}

func insertChildRec(xs []tNode, parentID int, child tNode, depth int) ([]tNode, bool) {
	if depth >= 4 {
		return xs, false
	}
	out := cloneTNodes(xs)
	for i := range out {
		if out[i].ID == parentID {
			out[i].Kids = append(out[i].Kids, child)
			return out, true
		}
		if next, ok := insertChildRec(out[i].Kids, parentID, child, depth+1); ok {
			out[i].Kids = next
			return out, true
		}
	}
	return out, false
}

func deleteNodeRec(xs []tNode, id int) ([]tNode, []int) {
	var out []tNode
	var removed []int
	var collect func(tNode)
	collect = func(n tNode) {
		removed = append(removed, n.ID)
		for _, k := range n.Kids {
			collect(k)
		}
	}
	for _, n := range xs {
		if n.ID == id {
			collect(n)
			continue
		}
		kids, r := deleteNodeRec(n.Kids, id)
		removed = append(removed, r...)
		out = append(out, tNode{ID: n.ID, Name: n.Name, Kids: kids})
	}
	return out, removed
}

func initialTreeRoots() []tNode {
	return []tNode{
		{ID: 1, Name: "n1", Kids: []tNode{
			{ID: 2, Name: "n2"},
			{ID: 3, Name: "n3", Kids: []tNode{{ID: 4, Name: "n4"}}},
		}},
		{ID: 5, Name: "n5", Kids: []tNode{{ID: 6, Name: "n6"}}},
		{ID: 7, Name: "n7"},
	}
}

type treeSUT2 struct {
	p             *ggui.Probe
	roots         *ggui.StateValue[[]tNode]
	expanded      *ggui.StateValue[map[int]bool]
	collapsed     *ggui.StateValue[map[int]bool]
	selected      *ggui.StateValue[int]
	tree          *ui.TreeWidget[tNode, int]
	collapsedMode bool
	chevrons      bool
	height        float64
	indent        float64
	nextID        int
	toggled       []int
}

func newTreeSUT2(roots []tNode, collapsedMode bool, height float64, chevrons bool) *treeSUT2 {
	src := ggui.State(cloneTNodes(roots))
	exp := ggui.State(map[int]bool{})
	col := ggui.State(map[int]bool{})
	sel := ggui.State(0)
	s := &treeSUT2{
		roots: src, expanded: exp, collapsed: col, selected: sel,
		collapsedMode: collapsedMode, chevrons: chevrons, height: height, indent: 16, nextID: 100,
	}
	tree := ui.Tree(src,
		func(n tNode) int { return n.ID },
		func(n tNode) []tNode { return n.Kids },
		func(n ggui.Readable[tNode]) ggui.Widget {
			return widget.TextOf(ggui.Map(n, func(n tNode) string { return n.Name })).NoWrap()
		},
	).Name("TestTree").
		RowName(func(n tNode) string { return n.Name }).
		BindSelected(sel).
		Chevrons(chevrons).
		Height(height).
		OnToggle(func(n tNode, open bool) {
			s.toggled = append(s.toggled, n.ID)
		})
	if collapsedMode {
		tree = tree.BindCollapsed(col)
	} else {
		tree = tree.BindExpanded(exp)
	}
	s.tree = tree
	after := ui.Button("AfterTree", func(ggui.UI) {})
	root := widget.Column(tree, after).Align(widget.AlignStretch)
	s.p = ggui.NewProbe(root, ggui.Sz(320, 420)).Strict()
	s.p.Frame()
	return s
}

func checkTreeInvariant2(s *treeSUT2, m treeModel) error {
	s.p.Frame()
	if got := reactive.Peek(s.selected); got != m.selected {
		return failID("tree_selected", "selected=%d want %d", got, m.selected)
	}
	wantFlat := m.flatten()
	sem := s.p.Semantics()
	root, ok := sem.Find(ggui.RoleTree, "TestTree")
	if !ok {
		return failID("tree_root_missing", "missing RoleTree\n%s", sem)
	}
	items := semNodes(sem, ggui.RoleTreeItem)
	visibleSet := make(map[string]int, len(wantFlat))
	for i, f := range wantFlat {
		visibleSet[f.Name] = i
	}
	if m.height <= 0 && len(items) != len(wantFlat) {
		return failID("tree_item_count", "items=%d want %d\n%s", len(items), len(wantFlat), sem)
	}
	prevIdx := -1
	for i, n := range items {
		parent := sem.At(n.Parent)
		if parent.ID != root.ID {
			if !(m.height > 0 && parent.Role == ggui.RoleGroup && sem.At(parent.Parent).ID == root.ID) {
				return failID("tree_item_parent", "item %q parent %v (grandparent %v) is not RoleTree", n.Name, parent.Role, sem.At(parent.Parent).Role)
			}
		}
		flatIdx, ok := visibleSet[n.Name]
		if !ok {
			return failID("tree_collapsed_leaked", "item %q visible in semantics but absent from flattened tree", n.Name)
		}
		if m.height <= 0 && flatIdx != i {
			return failID("tree_item_order", "item %q at %d want %d", n.Name, i, flatIdx)
		}
		if flatIdx <= prevIdx {
			return failID("tree_item_monotone", "item %q order regressed %d <= %d", n.Name, flatIdx, prevIdx)
		}
		prevIdx = flatIdx
		f := wantFlat[flatIdx]
		if n.Level != f.Depth+1 {
			return failID("tree_item_level", "item %q level=%d want %d", n.Name, n.Level, f.Depth+1)
		}
		if n.Expanded.Expandable() != f.HasChildren {
			return failID("tree_item_expandable", "item %q expandable=%v want %v", n.Name, n.Expanded.Expandable(), f.HasChildren)
		}
		if f.HasChildren && n.Expanded.Open() != f.Open {
			return failID("tree_item_open", "item %q open=%v want %v", n.Name, n.Expanded.Open(), f.Open)
		}
		if n.Selected != (m.selected == f.ID) {
			return failID("tree_item_selected", "item %q selected=%v want %v", n.Name, n.Selected, m.selected == f.ID)
		}
	}
	return nil
}

func treeActions2() []stateful.ActionSpec[*treeSUT2, treeModel] {
	return []stateful.ActionSpec[*treeSUT2, treeModel]{
		stateful.MixedBundleRule("ToggleNode", 5,
			func(m treeModel) stateful.Bundle[int] { return m.live },
			0.85,
			gen.IntRange(500, 510),
			func(_ int, _ treeModel) homun.Gen[int] { return gen.IntRange(0, 1) }, // 0=chevron, 1=a11y
			func(s *treeSUT2, id int, via int) bool {
				name := fmt.Sprintf("n%d", id)
				n, ok := s.p.Semantics().Find(ggui.RoleTreeItem, name)
				if !ok || !n.Expanded.Expandable() {
					return false
				}
				if via == 1 {
					act := ggui.ActionExpand
					if n.Expanded.Open() {
						act = ggui.ActionCollapse
					}
					s.p.PerformAction(n.ID, ggui.SemanticsAction{Kind: act})
					return true
				}
				if !s.chevrons {
					return false
				}
				depth := float64(n.Level - 1)
				s.p.Click(ggui.Pt(n.Rect.Origin.X+8+depth*s.indent+8, n.Rect.Origin.Y+n.Rect.Size.H/2))
				return true
			},
			func(m *treeModel, id int, via int, did bool) error {
				if !m.live.Contains(id) {
					m.sawStale = true
				}
				if !did {
					return nil
				}
				flat := m.flatten()
				idx := slices.IndexFunc(flat, func(e tFlat) bool { return e.ID == id })
				if idx < 0 || !flat[idx].HasChildren {
					return nil
				}
				wantOpen := !flat[idx].Open
				stored := wantOpen != m.collapsedMode
				mp := maps.Clone(m.activeMap())
				if stored {
					mp[id] = true
				} else {
					delete(mp, id)
				}
				if m.collapsedMode {
					m.collapsed = mp
				} else {
					m.expanded = mp
				}
				if via == 1 {
					m.sawA11y = true
				}
				if wantOpen {
					m.sawExpand = true
				} else {
					m.sawCollapse = true
				}
				return nil
			}),

		stateful.MixedBundleRule("SetExpandBinding", 3,
			func(m treeModel) stateful.Bundle[int] { return m.live },
			0.8,
			gen.IntRange(500, 510),
			func(_ int, _ treeModel) homun.Gen[bool] { return gen.Bool() },
			func(s *treeSUT2, id int, val bool) struct{} {
				b := s.expanded
				if s.collapsedMode {
					b = s.collapsed
				}
				next := maps.Clone(reactive.Peek(b))
				if val {
					next[id] = true
				} else {
					delete(next, id)
				}
				s.p.Set(b, next)
				return struct{}{}
			},
			func(m *treeModel, id int, val bool, _ struct{}) error {
				if !m.live.Contains(id) {
					m.sawStale = true
				}
				mp := maps.Clone(m.activeMap())
				if val {
					mp[id] = true
				} else {
					delete(mp, id)
				}
				if m.collapsedMode {
					m.collapsed = mp
				} else {
					m.expanded = mp
				}
				if val != m.collapsedMode {
					m.sawExpand = true
				} else {
					m.sawCollapse = true
				}
				return nil
			}),

		stateful.StaticRule("TreeKey", 5, gen.OneOf(
			ggui.KeyArrowDown, ggui.KeyArrowUp, ggui.KeyArrowRight, ggui.KeyArrowLeft,
			ggui.KeyHome, ggui.KeyEnd, ggui.KeyEnter, ggui.KeySpace,
		),
			func(s *treeSUT2, key ggui.KeyboardKey) string {
				if fn, ok := s.p.Semantics().Focused(); !ok || fn.Role != ggui.RoleTreeItem {
					s.p.Type(ggui.Mods{}, ggui.KeyTab)
				}
				before := ""
				if fn, ok := s.p.Semantics().Focused(); ok && fn.Role == ggui.RoleTreeItem {
					before = fn.Name
				}
				s.p.Type(ggui.Mods{}, key)
				return before
			},
			func(m *treeModel, key ggui.KeyboardKey, beforeName string) error {
				flat := m.flatten()
				if len(flat) == 0 || beforeName == "" {
					return nil
				}
				i := slices.IndexFunc(flat, func(e tFlat) bool { return e.Name == beforeName })
				if i < 0 {
					return failID("tree_focus_hidden", "focused %q before key %v is not visible in flattened tree", beforeName, key)
				}
				e := flat[i]
				switch key {
				case ggui.KeyEnter, ggui.KeySpace:
					m.selected = e.ID
				case ggui.KeyArrowDown:
					if i+1 < len(flat) {
						m.selected = flat[i+1].ID
					}
				case ggui.KeyArrowUp:
					if i-1 >= 0 {
						m.selected = flat[i-1].ID
					}
				case ggui.KeyHome:
					m.selected = flat[0].ID
				case ggui.KeyEnd:
					m.selected = flat[len(flat)-1].ID
				case ggui.KeyArrowRight:
					if e.HasChildren && !e.Open {
						mp := maps.Clone(m.activeMap())
						if !m.collapsedMode {
							mp[e.ID] = true
						} else {
							delete(mp, e.ID)
						}
						if m.collapsedMode {
							m.collapsed = mp
						} else {
							m.expanded = mp
						}
						m.sawExpand = true
					} else if e.Open && i+1 < len(flat) {
						m.selected = flat[i+1].ID
					}
				case ggui.KeyArrowLeft:
					if e.Open {
						mp := maps.Clone(m.activeMap())
						if m.collapsedMode {
							mp[e.ID] = true
						} else {
							delete(mp, e.ID)
						}
						if m.collapsedMode {
							m.collapsed = mp
						} else {
							m.expanded = mp
						}
						m.sawCollapse = true
					} else if e.ParentIdx >= 0 {
						m.selected = flat[e.ParentIdx].ID
					}
				}
				return nil
			}),

		stateful.StaticRule("TabStopCheck", 2, gen.Const(struct{}{}),
			func(s *treeSUT2, _ struct{}) bool {
				s.p.Frame()
				// Move focus out first if needed by focusing AfterTree via Tab until AfterTree.
				for range 3 {
					fn, ok := s.p.Semantics().Focused()
					if ok && fn.Name == "AfterTree" {
						break
					}
					s.p.Type(ggui.Mods{}, ggui.KeyTab)
				}
				s.p.Type(ggui.Mods{Shift: true}, ggui.KeyTab)
				fn1, ok1 := s.p.Semantics().Focused()
				if ok1 && fn1.Role == ggui.RoleTreeItem {
					s.p.Type(ggui.Mods{}, ggui.KeyTab)
					fn2, ok2 := s.p.Semantics().Focused()
					return ok2 && fn2.Name == "AfterTree"
				}
				return true
			},
			func(m *treeModel, _ struct{}, ok bool) error {
				if !ok {
					return failID("tree_tab_stop", "second Tab did not exit tree to AfterTree")
				}
				m.sawTabStop = true
				return nil
			}),

		stateful.MixedBundleRule("InsertChild", 3,
			func(m treeModel) stateful.Bundle[int] { return m.live },
			0.8,
			gen.Const(0),
			nil,
			func(s *treeSUT2, parentID int, _ struct{}) int {
				cur := cloneTNodes(reactive.Peek(s.roots))
				maxID := 0
				var scan func([]tNode)
				scan = func(xs []tNode) {
					for _, n := range xs {
						if n.ID > maxID {
							maxID = n.ID
						}
						scan(n.Kids)
					}
				}
				scan(cur)
				nextID := maxID + 1
				child := tNode{ID: nextID, Name: fmt.Sprintf("n%d", nextID)}
				if parentID == 0 {
					cur = append(cur, child)
					s.p.Set(s.roots, cur)
					return nextID
				}
				if next, ok := insertChildRec(cur, parentID, child, 0); ok {
					s.p.Set(s.roots, next)
					return nextID
				}
				return 0
			},
			func(m *treeModel, parentID int, _ struct{}, gotID int) error {
				if gotID == 0 {
					return nil
				}
				child := tNode{ID: gotID, Name: fmt.Sprintf("n%d", gotID)}
				m.nextID = max(m.nextID, gotID+1)
				if parentID == 0 {
					m.roots = append(m.roots, child)
					m.live.Add(gotID)
					m.sawMutate = true
					return nil
				}
				if next, ok := insertChildRec(m.roots, parentID, child, 0); ok {
					m.roots = next
					m.live.Add(gotID)
					m.sawMutate = true
				}
				return nil
			}),

		stateful.BundleRule("DeleteSubtree", 2,
			func(m treeModel) stateful.Bundle[int] { return m.live },
			nil,
			func(s *treeSUT2, id int, _ struct{}) bool {
				cur := cloneTNodes(reactive.Peek(s.roots))
				next, removed := deleteNodeRec(cur, id)
				if len(removed) == 0 {
					return false
				}
				s.p.Set(s.roots, next)
				return true
			},
			func(m *treeModel, id int, _ struct{}, did bool) error {
				if !did {
					return nil
				}
				next, removed := deleteNodeRec(m.roots, id)
				m.roots = next
				for _, rid := range removed {
					m.live.Remove(rid)
				}
				m.sawMutate = true
				return nil
			}),

		stateful.StaticRule("SwitchExpandMode", 1, gen.Bool(),
			func(s *treeSUT2, collapsed bool) struct{} {
				s.collapsedMode = collapsed
				if collapsed {
					s.tree.BindCollapsed(s.collapsed)
				} else {
					s.tree.BindExpanded(s.expanded)
				}
				return struct{}{}
			},
			func(m *treeModel, collapsed bool, _ struct{}) error {
				m.collapsedMode = collapsed
				return nil
			}),

		stateful.StaticRule("SetTreeHeight", 2, gen.OneOf(0.0, 96.0, 128.0),
			func(s *treeSUT2, h float64) struct{} {
				s.height = h
				s.tree.Height(h)
				return struct{}{}
			},
			func(m *treeModel, h float64, _ struct{}) error {
				m.height = h
				if h > 0 {
					m.sawVirtual = true
				}
				return nil
			}),

		stateful.StaticRule("SetTreeStyle", 2, gen.Pair(gen.OneOf(0.0, 20.0, 32.0, 44.0), gen.OneOf(-4.0, 0.0, 16.0, 24.0)),
			func(s *treeSUT2, a gen.Tuple2[float64, float64]) struct{} {
				s.tree.RowHeight(a.First)
				s.indent = max(0, a.Second)
				s.tree.Indent(a.Second)
				return struct{}{}
			},
			func(m *treeModel, _ gen.Tuple2[float64, float64], _ struct{}) error {
				return nil
			}),
	}
}

func treeProperty(t *homun.T) {
	collapsedMode := t.Draw("collapsed_mode", gen.Bool())
	height := t.Draw("height", gen.OneOf(0.0, 128.0))
	chevrons := t.Draw("chevrons", gen.Bool())
	roots := initialTreeRoots()
	var last treeModel
	cfg := stateful.Config[*treeSUT2, treeModel]{
		MaxSteps:       14,
		NewSUT:         func() *treeSUT2 { return newTreeSUT2(roots, collapsedMode, height, chevrons) },
		NewModel:       func() treeModel { return newTreeModel(roots, collapsedMode, height, chevrons) },
		CloseSUT:       func(s *treeSUT2) { s.p.AssertCleanClose(t.TB()) },
		CheckInvariant: checkTreeInvariant2,
		AfterStep: func(_ *homun.T, _ *treeSUT2, m treeModel) {
			last = m
		},
		Actions: treeActions2(),
	}
	stateful.Property(cfg)(t)
	t.Sometimes("tree_expanded", last.sawExpand)
	t.Sometimes("tree_collapsed", last.sawCollapse)
	t.Sometimes("tree_mutated", last.sawMutate)
	t.Sometimes("tree_virtual", last.sawVirtual)
	t.Sometimes("tree_a11y", last.sawA11y)
	t.Sometimes("tree_tab_stop", last.sawTabStop)
	t.Sometimes("tree_stale_key", last.sawStale)
}

func TestTreeStatefulHomun(t *testing.T) {
	homun.Check(t, treeProperty,
		homun.WithPropID(treePropID),
		homun.WithChecks(90),
	)
}

func FuzzTreeStatefulHomun(f *testing.F) {
	homun.Fuzz(f, treeProperty, homun.WithPropID(treePropID))
}

// ============================================================================
// Suite 3: ui.Resizable (multi-pane nested, responsive, min/max, collapse/restore)
// ============================================================================

type sizeRecorder struct {
	widgetseal.Impl
	sz ggui.Size
}

func (s *sizeRecorder) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	s.sz = c.Constrain(ggui.Size{})
	return s.sz
}

func (s *sizeRecorder) Paint(*ggui.Canvas, ggui.Rect) {}

type rsSUT struct {
	p          *ggui.Probe
	outerFrac  *ggui.StateValue[float64]
	innerFrac  *ggui.StateValue[float64]
	rtl        *ggui.StateValue[bool]
	disabled   *ggui.StateValue[bool]
	outer      *ui.ResizableWidget
	inner      *ui.ResizableWidget
	paneA      *sizeRecorder
	paneB      *sizeRecorder
	paneC      *sizeRecorder
	size       ggui.Size
	changes    int
	vertical   bool
	breakpoint float64
}

func newRSSUT(initOuter, initInner float64, vertical bool, breakpoint float64, minA, minB float64, sz ggui.Size) *rsSUT {
	outerFrac := ggui.State(initOuter)
	innerFrac := ggui.State(initInner)
	rtl := ggui.State(false)
	dis := ggui.State(false)
	s := &rsSUT{
		outerFrac:  outerFrac,
		innerFrac:  innerFrac,
		rtl:        rtl,
		disabled:   dis,
		paneA:      &sizeRecorder{},
		paneB:      &sizeRecorder{},
		paneC:      &sizeRecorder{},
		size:       sz,
		vertical:   vertical,
		breakpoint: breakpoint,
	}
	inner := ui.Resizable(innerFrac, s.paneB, s.paneC).Vertical().Name("InnerSplit").WithHandle().MinSizes(10, 10)
	outer := ui.Resizable(outerFrac, s.paneA, inner).
		Name("OuterSplit").
		WithHandle().
		MinSizes(minA, minB).
		Responsive(breakpoint).
		BindDisabled(dis).
		OnChange(func(float64) { s.changes++ })
	if vertical {
		outer = outer.Vertical()
	}
	s.outer = outer
	s.inner = inner
	root := ggui.Reactive(func() ggui.Widget {
		dir := ggui.DirLTR
		if reactive.Get(rtl) {
			dir = ggui.DirRTL
		}
		return ggui.Directionality(dir, outer)
	})
	s.p = ggui.NewProbe(root, sz).Strict()
	s.p.Frame()
	return s
}

type rsModel struct {
	outerFrac  float64
	innerFrac  float64
	vertical   bool
	breakpoint float64
	minA, minB float64
	size       ggui.Size
	rtl        bool
	disabled   bool
	sawDrag    bool
	sawKey     bool
	sawMinMax  bool
	sawColRest bool
	sawResp    bool
	sawRTL     bool
	sawSpecial bool
}

func (m rsModel) isVert() bool {
	return m.vertical || (m.breakpoint > 0 && m.size.W < m.breakpoint)
}

func (m rsModel) bounds() (avail, lo, hi float64) {
	main := m.size.W
	if m.isVert() {
		main = m.size.H
	}
	handle := min(1.0, main)
	avail = max(0, main-handle)
	lo, hi = 0, 1
	if avail > 0 {
		if total := m.minA + m.minB; total > avail {
			lo = m.minA / total
			hi = lo
		} else {
			lo = m.minA / avail
			hi = 1 - m.minB/avail
		}
	}
	return avail, lo, hi
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func checkRSInvariant(s *rsSUT, m rsModel) error {
	s.p.Frame()
	for _, pair := range []struct {
		name string
		sz   ggui.Size
	}{
		{"paneA", s.paneA.sz},
		{"paneB", s.paneB.sz},
		{"paneC", s.paneC.sz},
	} {
		if !isFinite(pair.sz.W) || !isFinite(pair.sz.H) {
			return failID("rs_nonfinite_pane", "%s size %v is non-finite (minA=%v minB=%v frac=%v sz=%v)", pair.name, pair.sz, m.minA, m.minB, reactive.Peek(s.outerFrac), m.size)
		}
		if pair.sz.W < -1e-6 || pair.sz.H < -1e-6 {
			return failID("rs_neg_pane", "%s size %v is negative", pair.name, pair.sz)
		}
	}
	avail, lo, hi := m.bounds()
	v := reactive.Peek(s.outerFrac)
	if math.IsNaN(v) {
		v = 0.5
	}
	wantFrac := min(max(v, lo), hi)
	wantA := avail * wantFrac
	gotA := s.paneA.sz.W
	if m.isVert() {
		gotA = s.paneA.sz.H
	}
	if math.Abs(gotA-wantA) > 1e-4 {
		return failID("rs_pane_mismatch", "paneA main=%v want %v (avail=%v frac=%v clamped=%v lo=%v hi=%v vert=%v sz=%v)",
			gotA, wantA, avail, reactive.Peek(s.outerFrac), wantFrac, lo, hi, m.isVert(), m.size)
	}
	main := m.size.W
	if m.isVert() {
		main = m.size.H
	}
	if main >= 0 {
		handle := min(1.0, main)
		// inner is always Vertical(), so its width is max(B.W, C.W) and its height is B.H + innerHandle + C.H.
		gotSecond := max(s.paneB.sz.W, s.paneC.sz.W)
		if m.isVert() {
			gotSecond = s.paneB.sz.H + s.paneC.sz.H + min(1.0, max(0, main-gotA-handle))
		}
		if gotA+handle+gotSecond > main+1e-3 {
			return failID("rs_overflow", "panes overflow container: %v + %v + %v > %v", gotA, handle, gotSecond, main)
		}
	}
	// Disabled outer divider must not appear as an enabled interactive hit target.
	if m.disabled {
		if n, ok := s.p.Semantics().Find(ggui.RoleSeparator, "OuterSplit"); ok && !n.Disabled {
			return failID("rs_disabled_sem", "disabled OuterSplit reports Disabled=false")
		}
	}
	return nil
}

func rsActions() []stateful.ActionSpec[*rsSUT, rsModel] {
	return []stateful.ActionSpec[*rsSUT, rsModel]{
		stateful.StaticRule("DragOuter", 4, gen.IntRange(-250, 250),
			func(s *rsSUT, delta int) bool {
				f, ok := s.p.FindRole(ggui.RoleSeparator, "OuterSplit")
				if !ok {
					return false
				}
				c := f.Center()
				s.p.Press(c)
				if s.vertical || (s.breakpoint > 0 && s.size.W < s.breakpoint) {
					s.p.Move(ggui.Pt(c.X, c.Y+float64(delta)))
					s.p.Release(ggui.Pt(c.X, c.Y+float64(delta)))
				} else {
					s.p.Move(ggui.Pt(c.X+float64(delta), c.Y))
					s.p.Release(ggui.Pt(c.X+float64(delta), c.Y))
				}
				return true
			},
			func(m *rsModel, delta int, did bool) error {
				if m.disabled || !did {
					return nil
				}
				avail, lo, hi := m.bounds()
				if avail <= 0 {
					return nil
				}
				v := m.outerFrac
				if math.IsNaN(v) {
					v = 0.5
				}
				cur := min(max(v, lo), hi)
				d := float64(delta)
				if !m.isVert() && m.rtl {
					d = -d
				}
				next := min(max(cur+d/avail, lo), hi)
				// Approximate since grab handle center may be clamped at container edge (0..avail).
				_ = next
				m.outerFrac = reactiveClampHint(cur, d, avail, lo, hi)
				m.sawDrag = true
				return nil
			}),

		stateful.StaticRule("KeyOuter", 4, gen.Pair(gen.OneOf(
			ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyArrowDown,
			ggui.KeyHome, ggui.KeyEnd,
		), gen.Bool()),
			func(s *rsSUT, a gen.Tuple2[ggui.KeyboardKey, bool]) bool {
				f, ok := s.p.FindRole(ggui.RoleSeparator, "OuterSplit")
				if !ok {
					return false
				}
				s.p.Tap("OuterSplit")
				_ = f
				mods := ggui.Mods{}
				if a.Second {
					mods.Shift = true
				}
				s.p.Type(mods, a.First)
				return true
			},
			func(m *rsModel, a gen.Tuple2[ggui.KeyboardKey, bool], did bool) error {
				if m.disabled || !did {
					return nil
				}
				key, shift := a.First, a.Second
				vert := m.isVert()
				relevant := key == ggui.KeyHome || key == ggui.KeyEnd ||
					(vert && (key == ggui.KeyArrowUp || key == ggui.KeyArrowDown)) ||
					(!vert && (key == ggui.KeyArrowLeft || key == ggui.KeyArrowRight))
				if !relevant {
					return nil
				}
				_, lo, hi := m.bounds()
				v := m.outerFrac
				if math.IsNaN(v) {
					v = 0.5
				}
				cur := min(max(v, lo), hi)
				step := 0.05
				if shift {
					step = 0.1
				}
				if !vert && m.rtl {
					if key == ggui.KeyArrowLeft {
						key = ggui.KeyArrowRight
					} else if key == ggui.KeyArrowRight {
						key = ggui.KeyArrowLeft
					}
				}
				switch key {
				case ggui.KeyHome:
					m.outerFrac = lo
				case ggui.KeyEnd:
					m.outerFrac = hi
				case ggui.KeyArrowLeft, ggui.KeyArrowUp:
					m.outerFrac = min(max(cur-step, lo), hi)
				default:
					m.outerFrac = min(max(cur+step, lo), hi)
				}
				m.sawKey = true
				return nil
			}),

		stateful.StaticRule("SetExternalFraction", 3, gen.OneOf(
			-0.5, 0.0, 0.25, 0.5, 0.75, 1.0, 1.5, math.NaN(), math.Inf(1), math.Inf(-1),
		),
			func(s *rsSUT, v float64) struct{} {
				s.p.Set(s.outerFrac, v)
				return struct{}{}
			},
			func(m *rsModel, v float64, _ struct{}) error {
				m.outerFrac = v
				if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
					m.sawSpecial = true
				}
				return nil
			}),

		stateful.StaticRule("ResizeContainer", 3, gen.OneOf(
			ggui.Sz(0, 0), ggui.Sz(1, 1), ggui.Sz(8, 8), ggui.Sz(80, 120),
			ggui.Sz(240, 200), ggui.Sz(400, 300), ggui.Sz(640, 360),
			// Zero again, for a run to be sure of collapsing the container and
			// opening it again; last, to leave recorded choices as they were.
			ggui.Sz(0, 0), ggui.Sz(0, 0),
		),
			func(s *rsSUT, sz ggui.Size) struct{} {
				s.size = sz
				s.p.Resize(sz)
				return struct{}{}
			},
			func(m *rsModel, sz ggui.Size, _ struct{}) error {
				if m.size.W == 0 && sz.W > 0 {
					m.sawColRest = true
				}
				if m.breakpoint > 0 && (m.size.W < m.breakpoint) != (sz.W < m.breakpoint) {
					m.sawResp = true
				}
				m.size = sz
				return nil
			}),

		stateful.StaticRule("SetMinSizes", 3, gen.Pair(
			gen.OneOf(0.0, 20.0, 80.0, 200.0, -10.0, math.NaN(), math.Inf(1)),
			gen.OneOf(0.0, 20.0, 80.0, 200.0, -10.0, math.NaN(), math.Inf(1)),
		),
			func(s *rsSUT, a gen.Tuple2[float64, float64]) struct{} {
				s.outer.MinSizes(a.First, a.Second)
				return struct{}{}
			},
			func(m *rsModel, a gen.Tuple2[float64, float64], _ struct{}) error {
				norm := func(v float64) float64 {
					if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
						return 0
					}
					return v
				}
				m.minA, m.minB = norm(a.First), norm(a.Second)
				avail, _, _ := m.bounds()
				if m.minA+m.minB > avail {
					m.sawMinMax = true
				}
				return nil
			}),

		stateful.StaticRule("ToggleDisabled", 2, gen.Bool(),
			func(s *rsSUT, dis bool) struct{} {
				s.p.Set(s.disabled, dis)
				return struct{}{}
			},
			func(m *rsModel, dis bool, _ struct{}) error {
				m.disabled = dis
				return nil
			}),

		stateful.StaticRule("ToggleRTL", 3, gen.Bool(),
			func(s *rsSUT, rtl bool) struct{} {
				s.p.Set(s.rtl, rtl)
				return struct{}{}
			},
			func(m *rsModel, rtl bool, _ struct{}) error {
				m.rtl = rtl
				if rtl {
					m.sawRTL = true
				}
				return nil
			}),
	}
}

func reactiveClampHint(cur, delta, avail, lo, hi float64) float64 {
	return min(max(cur+delta/avail, lo), hi)
}

func resizableProperty(t *homun.T) {
	initOuter := t.Draw("init_outer", gen.OneOf(0.0, 0.3, 0.5, 0.8, 1.0))
	initInner := t.Draw("init_inner", gen.OneOf(0.25, 0.5, 0.75))
	vert := t.Draw("vertical", gen.Bool())
	bp := t.Draw("breakpoint", gen.OneOf(0.0, 300.0))
	minA := t.Draw("minA", gen.OneOf(0.0, 40.0, 120.0))
	minB := t.Draw("minB", gen.OneOf(0.0, 40.0, 120.0))
	sz := ggui.Sz(400, 300)
	var last rsModel
	cfg := stateful.Config[*rsSUT, rsModel]{
		MaxSteps: 18,
		NewSUT:   func() *rsSUT { return newRSSUT(initOuter, initInner, vert, bp, minA, minB, sz) },
		NewModel: func() rsModel {
			return rsModel{outerFrac: initOuter, innerFrac: initInner, vertical: vert, breakpoint: bp, minA: minA, minB: minB, size: sz}
		},
		CloseSUT:       func(s *rsSUT) { s.p.AssertCleanClose(t.TB()) },
		CheckInvariant: checkRSInvariant,
		AfterStep: func(_ *homun.T, _ *rsSUT, m rsModel) {
			last = m
		},
		Actions: rsActions(),
	}
	stateful.Property(cfg)(t)
	t.Sometimes("rs_drag", last.sawDrag)
	t.Sometimes("rs_key", last.sawKey)
	t.Sometimes("rs_overconstrained", last.sawMinMax)
	t.Sometimes("rs_collapse_restore", last.sawColRest)
	t.Sometimes("rs_responsive_flip", last.sawResp)
	t.Sometimes("rs_rtl", last.sawRTL)
	t.Sometimes("rs_special_frac", last.sawSpecial)
}

func TestResizableStatefulHomun(t *testing.T) {
	homun.Check(t, resizableProperty,
		homun.WithPropID(resizablePropID),
		homun.WithChecks(140),
	)
}

func FuzzResizableStatefulHomun(f *testing.F) {
	homun.Fuzz(f, resizableProperty, homun.WithPropID(resizablePropID))
}

// ============================================================================
// Suite 4: WindowProbe partial-damage / virtual-scroll sanity
// ============================================================================

func TestTableWindowProbeVirtualScrollHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		nRows := t.Draw("n_rows", gen.IntRange(20, 80))
		steps := t.Draw("steps", gen.IntRange(3, 6))
		rows := ggui.State(initialTblRecords(nRows))
		sel := ggui.State(map[int]bool{})
		cols := ggui.State(makeTblCols(true))
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ui.Table(rows, func(r tblRec) int { return r.Key }).
				BindColumns(cols).
				BindSelection(sel).
				RowHeight(32).
				Height(180).
				Dividers(true).
				RowName(func(r tblRec) string { return r.Label })
		}, ggui.Sz(360, 260))
		defer p.Close()
		p.Step(0)
		for range steps {
			op := t.Draw("op", gen.IntRange(0, 3))
			switch op {
			case 0: // scroll virtual viewport
				dy := t.Draw("dy", gen.IntRange(-240, 240))
				p.Scroll(ggui.Pt(160, 120), ggui.Pt(0, float64(dy)))
				p.Step(0)
			case 1: // select a row key
				k := t.Draw("key", gen.IntRange(1, nRows))
				reactive.Set(sel, map[int]bool{k: true})
				p.Step(0)
			case 2: // insert or delete a row
				if cur := slices.Clone(reactive.Peek(rows)); len(cur) > 5 {
					del := t.Draw("del", gen.Bool())
					if del {
						idx := t.Draw("del_idx", gen.IntRange(0, len(cur)-1))
						reactive.Set(rows, slices.Delete(cur, idx, idx+1))
					} else {
						k := len(cur) + 100
						reactive.Set(rows, slices.Insert(cur, 0, tblRec{Key: k, Label: fmt.Sprintf("Row %d", k)}))
					}
					p.Step(0)
				}
			case 3: // resize first column
				dx := t.Draw("dx", gen.IntRange(-30, 50))
				p.Press(ggui.Pt(68, 16))
				p.Move(ggui.Pt(68+float64(dx), 16))
				p.Release(ggui.Pt(68+float64(dx), 16))
				p.Step(0)
			}
			t.CoverOneOf("win_op", 10, op, 0, 1, 2, 3)
		}
		if p.Screen() == nil {
			t.Fatalf("nil screen image")
		}
	}, homun.WithPropID("ui_table_window_probe_virtual"), homun.WithChecks(10))
}

// ============================================================================
// Suite 5: Pinned Replay & Deterministic Regressions
// ============================================================================

func TestDataTableTreeResizableHomunRegressions(t *testing.T) {
	// Original shrunk token before ScrollViewport action was added:
	// v1:bbe65b3a:9:36332a813533c711:000000000001030300
	t.Run("TableMoveScrollStrict", func(t *testing.T) {
		t.Parallel()
		s := newTblSUT(initialTblRecords(4), tblModeMulti, 140, false, false)
		defer s.p.AssertCleanClose(t)
		s.p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnd)
		s.p.Frame()
		if got := reactive.Peek(s.multi); !got[4] {
			t.Fatalf("End did not select last row: %v", got)
		}
	})
	// Original shrunk token before ScrollViewport action was added:
	// v1:bbe65b3a:12:fc334c98a3ab6434:000000000001030300010100
	t.Run("TableDeleteClampScrollStrict", func(t *testing.T) {
		t.Parallel()
		s := newTblSUT(initialTblRecords(4), tblModeMulti, 140, false, false)
		defer s.p.AssertCleanClose(t)
		s.p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnd)
		s.p.Frame()
		s.p.Set(s.rows, slices.Clone(initialTblRecords(4)[1:]))
		s.p.Frame()
	})
	t.Run("TableTinyHeightClip", func(t *testing.T) {
		homun.Replay(t, "v1:bbe65b3a:17:e384cb652b7e6287:0000000100010307000108010102010000", tableVirtualSelectionProperty, homun.WithPropID(tblVirtualPropID))
	})
	t.Run("ResizableExternalFractionStrict", func(t *testing.T) {
		homun.Replay(t, "v1:99f95eca:9:295d1677906fc16c:010000000000010200", resizableProperty, homun.WithPropID(resizablePropID))
	})
	t.Run("ResizableMinSizesInf", func(t *testing.T) {
		homun.Replay(t, "v1:99f95eca:10:b48086c22b516b41:00000000000001040106", resizableProperty, homun.WithPropID(resizablePropID))
	})
}

func TestResizableMinSizesNaNAndInf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		minA, minB   float64
		wantA, wantB float64
	}{
		{"NaN_NaN", math.NaN(), math.NaN(), 199.5, 199.5},
		{"Inf_Inf", math.Inf(1), math.Inf(1), 199.5, 199.5},
		{"Finite_Inf", 20, math.Inf(1), 199.5, 199.5},
		{"Neg_Neg", -50, -10, 199.5, 199.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			frac := ggui.State(0.5)
			a, b := &sizeRecorder{}, &sizeRecorder{}
			r := ui.Resizable(frac, a, b).MinSizes(tc.minA, tc.minB)
			p := ggui.NewProbe(r, ggui.Sz(400, 200)).Strict()
			defer p.Close()
			p.Frame()
			if math.Abs(a.sz.W-tc.wantA) > 1e-4 || math.Abs(b.sz.W-tc.wantB) > 1e-4 {
				t.Fatalf("sizes A=%v B=%v want W=(%v, %v)", a.sz, b.sz, tc.wantA, tc.wantB)
			}
		})
	}
}

func TestTreeDeleteWhileScrolledStrict(t *testing.T) {
	t.Parallel()
	items := make([]tNode, 20)
	for i := range items {
		items[i] = tNode{ID: i + 1, Name: fmt.Sprintf("item-%d", i+1)}
	}
	roots := ggui.State(items)
	sel := ggui.State(0)
	tree := ui.Tree(roots,
		func(n tNode) int { return n.ID },
		func(n tNode) []tNode { return n.Kids },
		func(n ggui.Readable[tNode]) ggui.Widget {
			return widget.TextOf(ggui.Map(n, func(n tNode) string { return n.Name })).NoWrap()
		},
	).Name("ScrollTree").RowName(func(n tNode) string { return n.Name }).BindSelected(sel).RowHeight(32).Height(128)
	p := ggui.NewProbe(tree, ggui.Sz(320, 200)).Strict()
	defer p.Close()
	p.Frame()
	p.Type(ggui.Mods{}, ggui.KeyTab, ggui.KeyEnd)
	p.Frame()
	// Shrink from 20 rows (maxOff=512) down to 6 rows (maxOff=64) while scrolled to bottom.
	p.Set(roots, slices.Clone(items[:6]))
	p.Frame()
}

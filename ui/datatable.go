package ui

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// TableSort describes a single column sort. An empty Column preserves source order.
type TableSort struct {
	Column     string
	Descending bool
}

// Toggle cycles id through ascending, descending and source order.
func (s TableSort) Toggle(id string) TableSort {
	switch {
	case s.Column != id:
		return TableSort{Column: id}
	case !s.Descending:
		return TableSort{Column: id, Descending: true}
	default:
		return TableSort{}
	}
}

// Mark is a text suffix that shows whether id orders the rows, for a heading
// built by hand. DataTable's own headings draw an icon instead.
func (s TableSort) Mark(id string) string {
	if s.Column != id {
		return " ↕"
	}
	return pick(s.Descending, " ↓", " ↑")
}

// sortHeading is a ghost heading button that toggles sorting by id and shows
// the current direction from sort as an icon after the title. It is named,
// and reads its direction, in the Strings it is laid out under.
func sortHeading(title string, sort ggui.Readable[TableSort], id string, toggle func()) ggui.Widget {
	face := widget.Row(widget.Text(title).NoWrap(), &sortMark{sort: sort, id: id}).Gap(4).Align(widget.AlignCenter)
	b := ButtonWith(face, func(ggui.UI) { toggle() }).Ghost().Pad(0, 0)
	var words *Strings
	b.value = func() string {
		if s := reactive.Peek(sort); s.Column == id {
			return pick(s.Descending, words.orDefault().SortDescending, words.orDefault().SortAscending)
		}
		return ""
	}
	return localize(b, func(s *Strings) {
		words = s
		b.Name(fmt.Sprintf(s.SortFormat, title))
	})
}

// sortMark is the icon of a sortable heading: a chevron pointing the way the
// column orders the rows, or a muted pair of them while it does not.
type sortMark struct {
	widgetseal.Impl
	sort  ggui.Readable[TableSort]
	id    string
	state TableSort
	theme *theme.Theme
	env   ggui.Env
}

func (m *sortMark) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	m.theme, m.env, m.state = themeOf(env), env, reactive.Get(m.sort)
	return c.Constrain(ggui.Sz(m.theme.IconSize, m.theme.IconSize))
}

func (m *sortMark) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t, center := themeOrDefault(m.theme), r.Center()
	if m.state.Column == m.id {
		controlkit.PaintIconAt(dst, m.env, controlkit.IconMark{Role: pick(m.state.Descending, icons.ChevronDown, icons.ChevronUp), Center: center, Size: t.IconSize, Color: t.Fg})
		return
	}
	// The two chevrons of an up-down icon, drawn from the roles there are.
	size, shift := t.IconSize*5/6, t.IconSize*.23
	controlkit.PaintIconAt(dst, m.env, controlkit.IconMark{Role: icons.ChevronUp, Center: center.Add(ggui.Pt(0, -shift)), Size: size, Color: t.MutedFg})
	controlkit.PaintIconAt(dst, m.env, controlkit.IconMark{Role: icons.ChevronDown, Center: center.Add(ggui.Pt(0, shift)), Size: size, Color: t.MutedFg})
}

// withMutedText draws the text widgets under child in the theme's muted
// foreground, as shadcn's text-muted-foreground does.
func withMutedText(child ggui.Widget) ggui.Widget {
	return ggui.WithEnv(func(e ggui.Env) ggui.Env { return e.WithText(ggui.TextStyle{Color: themeOf(e).MutedFg}) }, child)
}

// TableModel owns client-side DataTable operations independently of presentation.
// Source rows and column IDs must have unique, stable keys. Treat returned slices
// and maps as immutable. Construct the model once in component setup.
type TableModel[T any, K comparable] struct {
	rows                       ggui.Readable[[]T]
	key                        func(T) K
	cols                       []TableColumn[T]
	query                      *ggui.StateValue[string]
	sort                       *ggui.StateValue[TableSort]
	page, pageSize             *ggui.StateValue[int]
	hidden                     *ggui.StateValue[map[string]bool]
	selected                   *ggui.StateValue[map[K]bool]
	searchCols                 []func(T) string
	search                     *ggui.DerivedValue[[]string]
	filtered, ordered, visible *ggui.DerivedValue[[]T]
	filteredSelectedCount      *ggui.DerivedValue[int]
}

// NewTableModel creates a memoized filter → stable sort → page pipeline.
// TextCol participates in case-insensitive search; Sortable opts into sorting.
// The default page size is ten. Selection persists across filtering and pages.
func NewTableModel[T any, K comparable](rows ggui.Readable[[]T], key func(T) K, cols ...TableColumn[T]) *TableModel[T, K] {
	m := &TableModel[T, K]{rows: rows, key: key, cols: slices.Clone(cols), query: ggui.State(""), sort: ggui.State(TableSort{}), page: ggui.State(1), pageSize: ggui.State(10), hidden: ggui.State(map[string]bool{}), selected: ggui.State(map[K]bool{})}
	ids := map[string]bool{}
	for i := range m.cols {
		c := &m.cols[i]
		if c.ID == "" {
			c.ID = c.Title
		}
		if c.ID == "" || ids[c.ID] {
			panic("ui.NewTableModel: columns require unique nonempty IDs (use Identified)")
		}
		ids[c.ID] = true
		if c.Search != nil {
			m.searchCols = append(m.searchCols, c.Search)
		}
	}
	// Search text is lowered once per source change into a flat slab, not per keystroke.
	m.search = ggui.Derived(func(ggui.Read) []string {
		rows := reactive.Get(m.rows)
		nCols := len(m.searchCols)
		if nCols == 0 || len(rows) == 0 {
			return nil
		}
		slab := make([]string, len(rows)*nCols)
		for i, r := range rows {
			base := i * nCols
			for j, fn := range m.searchCols {
				slab[base+j] = strings.ToLower(fn(r))
			}
		}
		return slab
	})
	m.filtered = ggui.Derived(func(ggui.Read) []T {
		rows, q := reactive.Get(m.rows), strings.ToLower(strings.TrimSpace(reactive.Get(m.query)))
		if q == "" {
			return rows
		}
		nCols := len(m.searchCols)
		if nCols == 0 {
			return []T{}
		}
		slab := reactive.Get(m.search)
		result := make([]T, 0, len(rows))
		for i, r := range rows {
			base := i * nCols
			for j := range nCols {
				if strings.Contains(slab[base+j], q) {
					result = append(result, r)
					break
				}
			}
		}
		return result
	})
	m.filteredSelectedCount = ggui.Derived(func(ggui.Read) int {
		selected := reactive.Get(m.selected)
		if len(selected) == 0 {
			return 0
		}
		rows := reactive.Get(m.filtered)
		n := 0
		for _, r := range rows {
			if selected[m.key(r)] {
				n++
			}
		}
		return n
	})
	m.ordered = ggui.Derived(func(ggui.Read) []T {
		rows, sort := reactive.Get(m.filtered), reactive.Get(m.sort)
		c := m.sortable(sort.Column)
		if c == nil {
			return rows
		}
		result := slices.Clone(rows)
		slices.SortStableFunc(result, func(a, b T) int {
			if sort.Descending {
				return c.Compare(b, a)
			}
			return c.Compare(a, b)
		})
		return result
	})
	m.visible = ggui.Derived(func(ggui.Read) []T {
		rows := reactive.Get(m.ordered)
		size := reactive.Get(m.pageSize)
		start := min((m.Page()-1)*size, len(rows))
		return rows[start:min(start+size, len(rows))]
	})
	return m
}

// sortable returns the column with id when it has a comparator.
func (m *TableModel[T, K]) sortable(id string) *TableColumn[T] {
	for i := range m.cols {
		if m.cols[i].ID == id && m.cols[i].Compare != nil {
			return &m.cols[i]
		}
	}
	return nil
}

// countSelected returns how many of rows are selected.
func (m *TableModel[T, K]) countSelected(rows []T) int {
	selected := reactive.Get(m.selected)
	if len(selected) == 0 {
		return 0
	}
	n := 0
	for _, r := range rows {
		if selected[m.key(r)] {
			n++
		}
	}
	return n
}

// Rows returns the current page as a cached reactive reader.
func (m *TableModel[T, K]) Rows() ggui.Readable[[]T] { return m.visible }

// FilteredRows returns matching rows in source order, before paging.
func (m *TableModel[T, K]) FilteredRows() ggui.Readable[[]T] { return m.filtered }

// Query returns the search text.
func (m *TableModel[T, K]) Query() string { return reactive.Get(m.query) }

// SetQuery searches all searchable columns and resets to page one.
func (m *TableModel[T, K]) SetQuery(q string) {
	if q != reactive.Get(m.query) {
		reactive.Set(m.query, q)
		reactive.Set(m.page, 1)
	}
}

// Sort returns the current ordering.
func (m *TableModel[T, K]) Sort() TableSort { return reactive.Get(m.sort) }

// ToggleSort cycles ascending, descending, source order for a sortable column.
func (m *TableModel[T, K]) ToggleSort(id string) {
	if m.sortable(id) == nil {
		return
	}
	reactive.Set(m.sort, reactive.Get(m.sort).Toggle(id))
	reactive.Set(m.page, 1)
}

// PageCount is at least one, including when there are no matches.
func (m *TableModel[T, K]) PageCount() int {
	n := len(reactive.Get(m.filtered))
	size := reactive.Get(m.pageSize)
	return max(1, (n+size-1)/size)
}

// Page returns the one-based page, clamped after source changes.
func (m *TableModel[T, K]) Page() int { return clamp(reactive.Get(m.page), 1, m.PageCount()) }

// SetPage navigates to a one-based page.
func (m *TableModel[T, K]) SetPage(page int) { reactive.Set(m.page, clamp(page, 1, m.PageCount())) }

// PageSize returns the maximum rows on a page.
func (m *TableModel[T, K]) PageSize() int { return reactive.Get(m.pageSize) }

// SetPageSize clamps size to at least one and resets to page one.
func (m *TableModel[T, K]) SetPageSize(size int) {
	size = max(1, size)
	if size != reactive.Peek(m.pageSize) {
		reactive.Set(m.pageSize, size)
		reactive.Set(m.page, 1)
	}
}

// ColumnVisible reports visibility by stable column ID.
func (m *TableModel[T, K]) ColumnVisible(id string) bool { return !reactive.Get(m.hidden)[id] }

// SetColumnVisible changes visibility, keeping at least one data column visible.
func (m *TableModel[T, K]) SetColumnVisible(id string, visible bool) {
	found, count := false, 0
	for _, c := range m.cols {
		if c.ID == id {
			found = true
		}
		if m.ColumnVisible(c.ID) {
			count++
		}
	}
	if !found || (!visible && m.ColumnVisible(id) && count <= 1) {
		return
	}
	reactive.Set(m.hidden, controlkit.WithKey(reactive.Get(m.hidden), id, !visible))
}

// IsSelected reports selection by row key.
func (m *TableModel[T, K]) IsSelected(key K) bool { return reactive.Get(m.selected)[key] }

// Select updates one key without disturbing other pages.
func (m *TableModel[T, K]) Select(key K, selected bool) {
	reactive.Set(m.selected, controlkit.WithKey(reactive.Get(m.selected), key, selected))
}

// SelectPage selects or clears only rows on the current filtered page.
func (m *TableModel[T, K]) SelectPage(selected bool) {
	next := maps.Clone(reactive.Get(m.selected))
	for _, r := range reactive.Get(m.visible) {
		if selected {
			next[m.key(r)] = true
		} else {
			delete(next, m.key(r))
		}
	}
	reactive.Set(m.selected, next)
}

// SelectedRows returns selected items still present in the source, in source order.
func (m *TableModel[T, K]) SelectedRows() []T {
	selected := reactive.Get(m.selected)
	var rows []T
	for _, r := range reactive.Get(m.rows) {
		if selected[m.key(r)] {
			rows = append(rows, r)
		}
	}
	return rows
}

// pageSelection reports whether every or only some rows on the page are selected.
type pageSelection struct{ all, mixed bool }

func (m *TableModel[T, K]) pageSelection() pageSelection {
	rows := reactive.Get(m.visible)
	n := m.countSelected(rows)
	return pageSelection{all: len(rows) > 0 && n == len(rows), mixed: n > 0 && n < len(rows)}
}

// DataTable composes search, column visibility, row checkboxes, sortable
// headings, empty results and pagination around a TableModel using existing
// native controls. Columns may use arbitrary Col cells for row menus, badges or
// actions. Keep the model outside reactive presentation rebuilds.
func DataTable[T any, K comparable](m *TableModel[T, K]) ggui.Widget {
	return ggui.Component(func(ggui.Build) ggui.Widget {
		// What the table says of itself is worded at layout, in the
		// Strings it is laid out under: see localize.
		toolbar := dataTableToolbar(m)
		table := dataTableBody(m)
		footer := dataTableFooter(m)
		return widget.Column(toolbar, table, footer).Gap(16).Align(widget.AlignStretch)
	})
}

// dataTableToolbar is the filter field and the column visibility menu of a
// DataTable. shadcn puts the filter above the table's border, so this is
// not the Table's own Toolbar, which sits inside it.
func dataTableToolbar[T any, K comparable](m *TableModel[T, K]) ggui.Widget {
	search := TextField(reactive.Bind(m.Query, m.SetQuery))
	entries := make([]MenuEntry, 0, len(m.cols))
	titles := make([]string, 0, len(m.cols))
	for _, c := range m.cols {
		colID := c.ID
		title := c.Title
		if title == "" {
			title = colID
		}
		item := MenuItem(title, func(ggui.UI) { m.SetColumnVisible(colID, !m.ColumnVisible(colID)) }).
			BindChecked(ggui.Derived(func(ggui.Read) bool { return m.ColumnVisible(colID) }))
		entries = append(entries, item)
		titles = append(titles, title)
	}
	// shadcn opens the column menu with align="end", under the button's
	// trailing edge, so it does not run past the table's.
	columns := Menu("", entries...)
	columns.button.TrailingIcon(icons.RoleSpec(icons.ChevronDown))
	columns.Popup().Align(widget.PopupEnd)
	return localize(widget.Row(widget.Expanded(search), columns).Gap(12), func(s *Strings) {
		search.Placeholder(s.FilterRowsHint).Name(s.FilterRows)
		columns.button.relabel(s.Columns)
		for i, item := range columns.items {
			item.Name(fmt.Sprintf(s.ShowColumnFormat, titles[i]))
		}
	})
}

// dataTableBody is the table of a DataTable: a column of row checkboxes
// under one for the page, then the visible columns, with sortable
// headings for those that compare.
func dataTableBody[T any, K comparable](m *TableModel[T, K]) ggui.Widget {
	isEmpty := ggui.Map(m.visible, func(rows []T) bool { return len(rows) == 0 })
	page := ggui.Derived(func(ggui.Read) pageSelection { return m.pageSelection() })
	return ggui.Reactive(func() ggui.Widget {
		cols := []TableColumn[T]{Col("", func(row ggui.Readable[T]) ggui.Widget {
			key := m.key(reactive.Peek(row))
			box := Checkbox(reactive.Bind(func() bool { return m.IsSelected(key) }, func(v bool) { m.Select(key, v) }), "")
			return localize(box, func(s *Strings) { box.Name(fmt.Sprintf(s.SelectRowFormat, key)) })
		}).W(40)}
		all := Checkbox(reactive.Bind(func() bool { return reactive.Get(page).all }, m.SelectPage), "").
			BindIndeterminate(ggui.Map(page, func(p pageSelection) bool { return p.mixed })).BindDisabled(isEmpty)
		cols[0].Header = localize(all, func(s *Strings) { all.Name(s.SelectPage) })
		// Only visibility rebuilds the table. Sorting and data changes update its
		// keyed rows; heading labels read the sort state independently.
		for _, c := range m.cols {
			if m.ColumnVisible(c.ID) {
				if c.Compare != nil {
					c.Header = sortHeading(c.Title, m.sort, c.ID, func() { m.ToggleSort(c.ID) })
				}
				cols = append(cols, c)
			}
		}
		t := Table(m.visible, m.key, cols...).RowHeight(48).BindSelectedRows(m.selected)
		empty := ggui.View(isEmpty, func(empty bool) ggui.Widget {
			if empty {
				return widget.EmptyBox().Height(96)
			}
			return widget.EmptyBox()
		})
		box := widget.Box(widget.Column(t, empty).Align(widget.AlignStretch))
		minWidth := 0.0
		for _, c := range cols {
			minWidth += cmp.Or(c.Width, 160)
		}
		message := widget.Text("")
		return &dataTableFrame{minWidth: max(560, minWidth), box: box, scroll: widget.Scroll(box).Horizontal(), isEmpty: isEmpty, text: message, message: widget.Center(message)}
	})
}

// dataTableFooter is the count of selected rows, the page size and the
// pager under a DataTable. The summary and the page read the model as the
// footer is worded, at layout, as widget.TextOf would.
func dataTableFooter[T any, K comparable](m *TableModel[T, K]) ggui.Widget {
	summary := widget.Text("")
	pageLabel := widget.Text("").NoWrap()
	previous := Button("", func(ggui.UI) { m.SetPage(m.Page() - 1) }).Outline().Size(ButtonSmall).BindDisabled(ggui.Derived(func(ggui.Read) bool { return m.Page() <= 1 }))
	next := Button("", func(ggui.UI) { m.SetPage(m.Page() + 1) }).Outline().Size(ButtonSmall).BindDisabled(ggui.Derived(func(ggui.Read) bool { return m.Page() >= m.PageCount() }))
	sizes := Select(reactive.Bind(m.PageSize, m.SetPageSize)).Options([]int{5, 10, 20, 50})
	size := widget.Box(sizes).Width(72)
	sizeLabel := widget.Text("").NoWrap()
	return localize(widget.Wrap(withMutedText(summary), widget.Row(ggui.WithEnv(tableLabelText, sizeLabel), size).Gap(8).Align(widget.AlignCenter), pageLabel, widget.Row(previous, next).Gap(8)).Gap(12).Align(widget.AlignCenter), func(s *Strings) {
		rows := reactive.Get(m.filtered)
		summary.Content(fmt.Sprintf(s.RowsSelectedFormat, reactive.Get(m.filteredSelectedCount), len(rows)))
		pageLabel.Content(fmt.Sprintf(s.PageOfFormat, m.Page(), m.PageCount()))
		previous.relabel(s.Previous)
		next.relabel(s.Next)
		sizes.Name(s.RowsPerPage)
		sizeLabel.Content(s.RowsPerPage)
	})
}

// A narrow container scrolls whole columns rather than crushing their text.
type dataTableFrame struct {
	widgetseal.Impl
	minWidth float64
	box      *widget.BoxWidget
	scroll   *widget.ScrollWidget
	isEmpty  ggui.Readable[bool]
	text     *widget.TextWidget // what message says
	message  ggui.Widget
	head     float64
}

func (f *dataTableFrame) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOf(env)
	width := c.MaxW
	if width == ggui.Unbounded {
		width = f.minWidth
	}
	f.head = 5 * t.Space // the table's heading row
	f.box.Width(max(f.minWidth, width)).Border(t.BorderWidth, t.Border).Radius(t.RadiusSm)
	c.MinH = 0
	size := f.scroll.Layout(c, env)
	if reactive.Get(f.isEmpty) {
		f.text.Content(stringsOf(env).NoTableResults)
		ggui.MeasureWidget(f.message, ggui.Constraints{MinW: size.W, MaxW: size.W, MinH: 96, MaxH: 96}, env)
	}
	return size
}
func (f *dataTableFrame) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(f.scroll, r)
	if reactive.Get(f.isEmpty) {
		dst.Clip(r).Paint(f.message, ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+f.head), ggui.Sz(r.Size.W, 96)))
	}
}

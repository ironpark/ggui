package ui

import (
	"image/color"
	"math"
	"slices"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

var tableColSeq atomic.Uint64

// ColumnEntry is an immutable value description of one column of a Table. It
// does not implement ggui.Widget. Build one with Column, Col, or TextCol.
type ColumnEntry[T any] = TableColumn[T]

// TableColumn describes one column of a Table: its heading, how wide it is and
// how a row's cell is built. Build one with Column, Col or TextCol and tune it
// with the setters.
type TableColumn[T any] struct {
	Title   string
	Header  ggui.Widget      // optional custom heading
	ID      string           // stable DataTable column identifier; defaults to Title
	Compare func(a, b T) int // optional ascending comparator
	Search  func(T) string   // optional searchable text
	Width   float64          // fixed width in logical pixels; 0 shares the rest by Flex
	Flex    float64          // share of the remaining width; 0 with Width 0 counts as 1
	Align   float64          // 0 left, 0.5 center, 1 right, for headings and cells
	Resize  bool             // the user may drag the heading's right edge; see Resizable
	Cell    func(ggui.Readable[T]) ggui.Widget
	id      uint64 // monotonic identity stamped by column constructors and fluent setters
}

// Column creates a ColumnEntry whose cells come from cell, which gets the
// row's item as a Readable that follows the list.
func Column[T any](title string, cell func(ggui.Readable[T]) ggui.Widget) ColumnEntry[T] {
	return Col(title, cell)
}

// Col creates a column whose cells come from cell, which gets the row's
// item as a Readable that follows the list.
func Col[T any](title string, cell func(ggui.Readable[T]) ggui.Widget) TableColumn[T] {
	return TableColumn[T]{Title: title, Cell: cell, id: tableColSeq.Add(1)}
}

// TextCol creates a column of text taken from each item through text,
// which follows the item without a rebuild.
func TextCol[T any](title string, text func(T) string) TableColumn[T] {
	c := Col(title, func(r ggui.Readable[T]) ggui.Widget {
		return widget.TextOf(ggui.Map(r, text)).NoWrap()
	})
	c.Search = text
	return c
}

// Sortable enables DataTable sorting with an ascending comparator.
func (c TableColumn[T]) Sortable(compare func(T, T) int) TableColumn[T] {
	c.Compare = compare
	c.id = tableColSeq.Add(1)
	return c
}

// Identified gives a DataTable column a stable identifier independent of its title.
func (c TableColumn[T]) Identified(id string) TableColumn[T] {
	c.ID = id
	c.id = tableColSeq.Add(1)
	return c
}

// W fixes the column's width.
func (c TableColumn[T]) W(w float64) TableColumn[T] {
	c.Width = w
	c.id = tableColSeq.Add(1)
	return c
}

// Grow sets the column's share of the width left after the fixed ones.
func (c TableColumn[T]) Grow(flex float64) TableColumn[T] {
	c.Flex = flex
	c.id = tableColSeq.Add(1)
	return c
}

// Resizable lets the user drag the right edge of the column's heading to
// change its width, which starts at Width, or 120 without one.
func (c TableColumn[T]) Resizable() TableColumn[T] {
	c.Resize = true
	if c.Width <= 0 {
		c.Width = 120
	}
	c.id = tableColSeq.Add(1)
	return c
}

// Right aligns the heading and cells to the right, for numbers.
func (c TableColumn[T]) Right() TableColumn[T] {
	c.Align = 1
	c.id = tableColSeq.Add(1)
	return c
}

// Center centers the heading and cells.
func (c TableColumn[T]) Center() TableColumn[T] {
	c.Align = 0.5
	c.id = tableColSeq.Add(1)
	return c
}

// TableWidget is a keyed list of rows under a heading row, with a line
// between rows, hover and selection. Build one with Table.
//
// Rows are at least a line of text inside the cell padding tall, 37 under
// the stock themes. A table whose body does not scroll (no Height,
// MaxHeight or MaxRows) and has no RowHeight lets a row grow to its
// tallest cell, so a Button or a field in a cell keeps its own height.
// Under a scrolling body every row has one height, which the body needs to
// lay out only the rows in view: the text row's unless RowHeight sets
// another, so give such a table a RowHeight to make room for controls.
type TableWidget[T any, K comparable] struct {
	widgetseal.Impl
	props          property.Owner
	cols           []TableColumn[T]
	colsProp       property.Value[[]TableColumn[T]]
	colsRaw        []TableColumn[T]
	colsBound      bool
	colsSynced     bool
	colsRev        uint64
	hasResizable   bool
	natHCacheValid bool
	natHCacheKey   tableRowHeightKey[T, K]
	natHCacheVal   float64
	natHColWidths  []float64
	scope          ggui.Scope
	colDispose     func()
	dividers       bool
	footerCells    []ggui.Widget
	rows           ggui.Readable[[]T]
	key            func(T) K
	selected       ggui.Binding[K]
	localSelected  *ggui.StateValue[K]
	selectedRows   ggui.Readable[map[K]bool]
	selection      ggui.Binding[map[K]bool] // BindSelection's, which the table edits
	localSelection *ggui.StateValue[map[K]bool]
	onSelect       func(T)
	rowH           float64
	rowSet         bool // RowHeight chose rowH; otherwise it follows the theme or natural row height
	height         float64
	maxH           float64 // MaxHeight's limit, 0 without one
	maxRows        int     // MaxRows' limit, 0 without one
	label          func(T) string

	// The keyboard: the rows' Tab stop and focus, and the row Shift
	// extends a selection from.
	nav    rovingRows[T, K]
	anchor rowCursor[K]
	offset *ggui.StateValue[float64]
	bodyH  float64
	widths []*ggui.StateValue[float64] // a Resizable column's width

	vbody   *widget.VirtualListWidget[T, K]
	ebody   *widget.EachWidget[T, K]
	index   *reactive.DerivedValue[*tableIndex[T, K]] // the rows as shown
	head    *widget.RowWidget
	headBox *widget.BoxWidget
	foot    *widget.RowWidget  // the footer's cells, nil without Footer
	footBox *widget.BoxWidget  // foot at the height of a row
	caption *widget.TextWidget // nil without Caption
	capSize ggui.Size
	toolBox *widget.BoxWidget // Toolbar's widget in the cell padding, nil without one
	toolSz  ggui.Size
	scroll  *widget.ScrollWidget
	column  *widget.ColumnWidget
	theme   *theme.Theme
	headH   float64
	footH   float64
	footBg  color.Color // the footer surface, resolved each layout
	capH    float64
	toolH   float64
}

// tableLabelText gives a table's headings and footer the theme's medium
// label weight, whatever text widgets they hold.
func tableLabelText(e ggui.Env) ggui.Env { return e.WithText(themeOf(e).Label) }

// tableRowHeight is the height of a row of text under t: a line inside the
// cell padding, and the line below the row.
func tableRowHeight(t *theme.Theme) float64 {
	return t.Text.Size*t.Text.LineHeight + 2*t.Space + t.BorderWidth
}

// Table creates a table over rows, one row per item keyed by key so a
// row's widgets survive edits and reorders, with one column per cols.
//
//	ui.Table(people, func(p Person) int { return p.ID },
//		ui.TextCol("Name", func(p Person) string { return p.Name }),
//		ui.TextCol("Age", func(p Person) string { return strconv.Itoa(p.Age) }).W(60).Right(),
//	).BindSelected(chosen).Height(240)
func Table[T any, K comparable](rows ggui.Readable[[]T], key func(T) K, cols ...TableColumn[T]) *TableWidget[T, K] {
	property.Require(rows, "Table")
	property.Require(key, "Table")
	t := &TableWidget[T, K]{rows: rows, key: key, rowH: 37} // until the first layout reads the theme
	t.index = reactive.Derived(func() *tableIndex[T, K] { return newTableIndex(reactive.Get(t.rows), t.key) })
	t.offset = ggui.State(0.0)
	t.captureScope(ggui.CurrentScope())
	t.rebuildColumns(cols)
	return t
}

func (t *TableWidget[T, K]) captureScope(s ggui.Scope) {
	if s.IsZero() || !t.scope.IsZero() {
		return
	}
	t.scope = s
	s.Run(func() {
		reactive.OnCleanup(func() {
			t.disposeColumns()
			t.scope = ggui.Scope{}
		})
	})
}

func (t *TableWidget[T, K]) disposeColumns() {
	if t.colDispose != nil {
		dispose := t.colDispose
		t.colDispose = nil
		dispose()
	}
}

func (t *TableWidget[T, K]) rebuildBody() {
	t.disposeColumns()
	src := t.rows
	makeBody := func() {
		if t.scrolls() {
			t.vbody = widget.VirtualList(src, t.key, func(_ ggui.Build, k K, item ggui.Source[T]) ggui.Widget {
				return t.row(k, item)
			}).Gap(0).Align(widget.AlignStretch).ItemExtent(t.rowH).Unlisted()
			t.ebody = nil
		} else {
			t.ebody = widget.EachKeyed(src, t.key, func(_ ggui.Build, k K, item ggui.Source[T]) ggui.Widget {
				return t.row(k, item)
			}).Gap(0).Align(widget.AlignStretch).Unlisted()
			t.vbody = nil
		}
	}
	ownerScope := t.scope
	if ownerScope.IsZero() {
		ownerScope = ggui.CurrentScope()
	}
	if !ownerScope.IsZero() {
		ownerScope.Run(func() {
			t.colDispose = ggui.Root(func() {
				reactive.OnCleanup(func() { t.colDispose = nil })
				makeBody()
			})
		})
	} else {
		makeBody()
	}
	if t.vbody != nil {
		t.scroll = widget.Scroll(t.vbody).BindOffset(t.offset)
	} else {
		t.scroll = nil
	}
}

func (t *TableWidget[T, K]) rebuildColumns(cols []TableColumn[T]) {
	t.colsRev++
	t.natHCacheValid = false
	t.hasResizable = false
	t.cols = slices.Clone(cols)
	t.widths = make([]*ggui.StateValue[float64], len(t.cols))
	heads := make([]ggui.Widget, len(t.cols))
	for i, c := range t.cols {
		if c.Resize {
			t.hasResizable = true
			t.widths[i] = ggui.State(c.Width)
		}
		heading := c.Header
		if heading == nil {
			heading = widget.Text(c.Title).NoWrap().Ellipsis().Align(c.Align)
		}
		heads[i] = t.cell(i, heading, ggui.RoleHeader)
		if c.Resize {
			heads[i] = &columnGrip{cell: heads[i], width: t.widths[i]}
		}
	}
	t.head = widget.Row(heads...).Align(widget.AlignStretch)
	t.headBox = widget.Box(ggui.WithEnv(tableLabelText, t.head))
	t.rebuildBody()
	t.rebuildFooter()
	t.compose()
}

func (t *TableWidget[T, K]) rebuildFooter() {
	t.foot, t.footBox = nil, nil
	if len(t.footerCells) > 0 {
		row := make([]ggui.Widget, len(t.cols))
		for i := range row {
			var w ggui.Widget = widget.EmptyBox()
			if i < len(t.footerCells) && t.footerCells[i] != nil {
				w = t.footerCells[i]
			}
			row[i] = t.cell(i, w, ggui.RoleCell)
		}
		t.foot = widget.Row(row...).Align(widget.AlignStretch)
		t.footBox = widget.Box(ggui.WithEnv(tableLabelText, t.foot))
	}
}

// Columns replaces the table's columns statically and detaches any BindColumns source.
func (t *TableWidget[T, K]) Columns(cols []TableColumn[T]) *TableWidget[T, K] {
	t.colsBound = false
	t.colsRaw = nil
	t.colsSynced = false
	t.colsProp.Set(slices.Clone(cols))
	if !tableColsEqual(t.cols, cols) {
		t.rebuildColumns(cols)
		t.props.Changed()
	}
	return t
}

// BindColumns follows src for the table's column definitions without rebuilding
// the table widget. Panics immediately if src is nil or a typed nil.
func (t *TableWidget[T, K]) BindColumns(src ggui.Readable[[]TableColumn[T]]) *TableWidget[T, K] {
	property.Require(src, "BindColumns")
	t.colsBound = true
	t.colsRaw = nil
	t.colsSynced = false
	if t.colsProp.Bind(src, "BindColumns") {
		t.props.Changed()
	}
	return t
}

// Dividers toggles vertical divider lines between adjacent columns.
func (t *TableWidget[T, K]) Dividers(on bool) *TableWidget[T, K] {
	defer property.Watch(&t.props, &t.dividers)()
	t.dividers = on
	return t
}

func sameSliceHeader[T any](a, b []TableColumn[T]) bool {
	if len(a) != len(b) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0]
}

func tableColsEqual[T any](a, b []TableColumn[T]) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		ca, cb := a[i], b[i]
		if ca.id == 0 || cb.id == 0 || ca.id != cb.id {
			return false
		}
		if ca.Title != cb.Title || ca.ID != cb.ID || ca.Width != cb.Width || ca.Flex != cb.Flex || ca.Align != cb.Align || ca.Resize != cb.Resize {
			return false
		}
		if !property.Same(ca.Header, cb.Header) {
			return false
		}
	}
	return true
}

func (t *TableWidget[T, K]) measureNaturalRowHeight(item T, c ggui.Constraints, env ggui.Env) float64 {
	var sz ggui.Size
	measure := func() {
		sample := ggui.State(item)
		cells := make([]ggui.Widget, len(t.cols))
		for i, col := range t.cols {
			var w ggui.Widget = widget.EmptyBox()
			if col.Cell != nil {
				w = col.Cell(sample)
			}
			cells[i] = t.cell(i, w, ggui.RoleCell)
		}
		row := widget.Row(cells...).Gap(0).Align(widget.AlignStretch)
		sz = row.Layout(ggui.Constraints{MinW: c.MinW, MaxW: c.MaxW, MaxH: ggui.Unbounded}, env)
	}
	if !ggui.CurrentScope().IsZero() {
		dispose := ggui.Root(measure)
		dispose()
	} else {
		measure()
	}
	return sz.H
}

// compose stacks the table's parts: the headings, the rows (scrolling under
// a Height or a maximum), then the footer where there is one. The toolbar
// and the caption are laid out apart, above and under the column.
func (t *TableWidget[T, K]) compose() {
	var body ggui.Widget = t.ebody
	if t.scrolls() {
		body = widget.Expanded(t.scroll)
	}
	parts := []ggui.Widget{t.headBox, body}
	if t.footBox != nil {
		parts = append(parts, t.footBox)
	}
	t.column = widget.Column(parts...).Align(widget.AlignStretch)
}

// Footer adds a summary row under the rows, as shadcn's TableFooter: on a
// muted surface, above a line, in the medium weight. Each cell sits in the
// column of the same position and takes its width and alignment; pass nil
// to leave a column empty. The footer stays in place under a scrolling
// body. Calling it with no cells removes it.
//
//	ui.Table(...).Footer(widget.Text("Total"), nil, widget.Text("$2,500.00"))
func (t *TableWidget[T, K]) Footer(cells ...ggui.Widget) *TableWidget[T, K] {
	defer property.Watch(&t.props, &t.column)()
	t.footerCells = slices.Clone(cells)
	t.rebuildFooter()
	t.compose()
	return t
}

// Caption sets a line of muted text centered under the table, as shadcn's
// TableCaption. An empty string removes it. A Height includes the caption.
func (t *TableWidget[T, K]) Caption(text string) *TableWidget[T, K] {
	switch {
	case text == "":
		if t.caption != nil {
			t.caption = nil
			t.props.Changed()
		}
	case t.caption != nil:
		t.caption.Content(text)
	default:
		t.caption = widget.Text(text).Align(.5)
		t.props.Changed()
	}
	return t
}

// BindSelected binds the key of the highlighted row: a click on a row sets
// it, and rows take focus so Space or Enter select too. Detaches any prior
// multi-selection binding.
func (t *TableWidget[T, K]) BindSelected(b ggui.Binding[K]) *TableWidget[T, K] {
	property.Require(b, "BindSelected")
	changed := !property.Same(t.selected, b) || t.selection != nil || t.selectedRows != nil
	t.selected = b
	t.selection = nil
	t.selectedRows = nil
	if changed {
		t.props.Changed()
	}
	return t
}

// BindSelectedRows follows a set of highlighted keys. Use OnSelect to define
// how row activation changes the set; child controls may update it independently.
// Detaches any prior editable BindSelection binding.
func (t *TableWidget[T, K]) BindSelectedRows(r ggui.Readable[map[K]bool]) *TableWidget[T, K] {
	property.Require(r, "BindSelectedRows")
	changed := !property.Same(t.selectedRows, r) || t.selection != nil
	t.selectedRows = r
	t.selection = nil
	if changed {
		t.props.Changed()
	}
	return t
}

// BindSelection binds a set of selected keys that the table edits the way a
// file list does: a click selects one row, ⌘-click (Ctrl-click elsewhere)
// adds or removes one, Shift-click and Shift with the arrows select the
// run from the row picked last, Space toggles the focused row and ⌘A
// selects them all. Enter still activates the row for OnSelect. Detaches any
// prior single-row BindSelected binding.
func (t *TableWidget[T, K]) BindSelection(b ggui.Binding[map[K]bool]) *TableWidget[T, K] {
	property.Require(b, "BindSelection")
	changed := !property.Same(t.selection, b) || !property.Same(t.selectedRows, b) || t.selected != nil
	t.selection, t.selectedRows = b, b
	t.selected = nil
	if changed {
		t.props.Changed()
	}
	return t
}

// Selection is BindSelection with a selection of the table's own, starting
// as keys.
func (t *TableWidget[T, K]) Selection(keys map[K]bool) *TableWidget[T, K] {
	if t.localSelection == nil {
		t.localSelection = ggui.State(keys)
	} else {
		reactive.Set(t.localSelection, keys)
	}
	return t.BindSelection(t.localSelection)
}

// SelectedRows replaces the highlighted-key reader with a literal set.
func (t *TableWidget[T, K]) SelectedRows(rows map[K]bool) *TableWidget[T, K] {
	return t.BindSelectedRows(ggui.Const(rows))
}

// Selected detaches a row-selection binding and selects a local row key.
func (t *TableWidget[T, K]) Selected(v K) *TableWidget[T, K] {
	if t.localSelected == nil {
		t.localSelected = ggui.State(v)
	} else {
		reactive.Set(t.localSelected, v)
	}
	return t.BindSelected(t.localSelected)
}

// OnSelect fires with the item whose row was clicked or activated.
func (t *TableWidget[T, K]) OnSelect(fn func(T)) *TableWidget[T, K] { t.onSelect = fn; return t }

// RowHeight fixes every row's height, cells holding controls included,
// and the body then lays out only the rows in view where it scrolls, or
// inside a Scroll around the table. Without it a row is a line of text
// inside the cell padding, 37 under the stock themes: at least that and as
// tall as its tallest cell while the body does not scroll, and exactly
// that under Height, MaxHeight or MaxRows, where a cell's control is
// squeezed into it: there a default-size Button, 32 tall under the default
// theme, needs RowHeight(49) to keep its height in the 8 of cell padding
// and over the line.
func (t *TableWidget[T, K]) RowHeight(h float64) *TableWidget[T, K] {
	defer property.Watch(&t.props, &t.rowH)()
	h = max(1, h)
	t.rowH, t.rowSet = h, true
	if t.vbody != nil {
		t.vbody.ItemExtent(h)
	}
	return t
}

// Height fixes the table's height, toolbar, footer and caption included,
// and scrolls the body under the fixed heading. Without it, or a
// MaxHeight or MaxRows, the table is as tall as its rows. It wins over
// MaxHeight and MaxRows; zero removes it.
func (t *TableWidget[T, K]) Height(h float64) *TableWidget[T, K] {
	return t.bound(func() { t.height = max(0, h) })
}

// MaxHeight lets the table be as tall as its rows up to h, toolbar, footer
// and caption included, and past that scrolls the body under the fixed
// heading. Height wins over it; zero removes it.
func (t *TableWidget[T, K]) MaxHeight(h float64) *TableWidget[T, K] {
	return t.bound(func() { t.maxH = max(0, h) })
}

// MaxRows is MaxHeight in rows: the table is as tall as its rows up to n of
// them under the heading, with the toolbar, footer and caption, and past
// that the body scrolls. The limit follows the row height at layout. With
// MaxHeight too the lower limit applies; Height wins over both. Zero
// removes it.
func (t *TableWidget[T, K]) MaxRows(n int) *TableWidget[T, K] {
	return t.bound(func() { t.maxRows = max(0, n) })
}

// bound runs set, which changes the height or a limit, and recomposes the
// table if that starts or stops the body scrolling.
func (t *TableWidget[T, K]) bound(set func()) *TableWidget[T, K] {
	defer property.Watch(&t.props, &t.column)()
	defer property.Watch(&t.props, &t.height)()
	defer property.Watch(&t.props, &t.maxH)()
	defer property.Watch(&t.props, &t.maxRows)()
	was := t.scrolls()
	set()
	if was != t.scrolls() {
		t.rebuildBody()
		t.compose()
	}
	return t
}

// scrolls reports whether the body scrolls: under a Height or a maximum.
func (t *TableWidget[T, K]) scrolls() bool { return t.height > 0 || t.maxH > 0 || t.maxRows > 0 }

// fixedRows reports whether every row is rowH tall: under RowHeight or a
// scrolling body. Otherwise rows grow to their cells.
func (t *TableWidget[T, K]) fixedRows() bool { return t.rowSet || t.scrolls() }

// Toolbar puts w above the heading row, as wide as the table, in the
// cells' padding and over the line that parts the rows: a place for a
// filter field or actions. It stays in place while the body scrolls, and
// counts toward Height and MaxHeight. Nil removes it.
//
//	ui.Table(...).Toolbar(widget.Row(widget.Expanded(search), add).Gap(8))
func (t *TableWidget[T, K]) Toolbar(w ggui.Widget) *TableWidget[T, K] {
	switch {
	case w == nil && t.toolBox == nil:
		return t
	case w == nil:
		t.toolBox = nil
	default:
		t.toolBox = widget.Box(w)
	}
	t.props.Changed()
	return t
}

// RowName names each row for Probe.Find and the inspector; the default is
// the key.
func (t *TableWidget[T, K]) RowName(fn func(T) string) *TableWidget[T, K] { t.label = fn; return t }

func (t *TableWidget[T, K]) selectable() bool {
	return t.selected != nil || t.onSelect != nil || t.selection != nil
}

// target is the row a navigation key takes the keyboard to from row i of
// n, unclamped, and whether key is one.
func (t *TableWidget[T, K]) target(key ggui.KeyboardKey, i, n int) (int, bool) {
	if to, ok := navTarget(key, navVertical, i, n); ok {
		return to, true
	}
	switch key {
	case ggui.KeyPageUp:
		return i - t.page(), true
	case ggui.KeyPageDown:
		return i + t.page(), true
	}
	return 0, false
}

// tableRowHeightKey identifies the inputs to measureNaturalRowHeight so scroll
// frames reuse the measured row height without rebuilding a throwaway row tree.
type tableRowHeightKey[T any, K comparable] struct {
	colsRev   uint64
	theme     *theme.Theme
	themeID   uint64
	fontGen   uint64
	scale     float64
	textScale float64
	rtl       bool
	minW      float64
	maxW      float64
	index     *tableIndex[T, K]
}

func (t *TableWidget[T, K]) resizableWidthsMatch() bool {
	if !t.hasResizable {
		return true
	}
	if len(t.natHColWidths) != len(t.widths) {
		return false
	}
	for i, w := range t.widths {
		if w != nil && reactive.Peek(w) != t.natHColWidths[i] {
			return false
		}
	}
	return true
}

func (t *TableWidget[T, K]) snapshotResizableWidths() {
	if !t.hasResizable {
		t.natHColWidths = nil
		return
	}
	if cap(t.natHColWidths) < len(t.widths) {
		t.natHColWidths = make([]float64, len(t.widths))
	} else {
		t.natHColWidths = t.natHColWidths[:len(t.widths)]
	}
	for i, w := range t.widths {
		if w != nil {
			t.natHColWidths[i] = reactive.Peek(w)
		}
	}
}

// tableIndex is a table's rows as it shows them, deduplicated by key as
// EachKeyed does it (the first occurrence wins), and where each key is.
type tableIndex[T any, K comparable] struct {
	rows     []T
	at       map[K]int
	firstKey K
}

func newTableIndex[T any, K comparable](rows []T, key func(T) K) *tableIndex[T, K] {
	x := &tableIndex[T, K]{rows: rows, at: make(map[K]int, len(rows))}
	unique := true // rows holds no key twice so far, and is kept as it is
	for i, item := range rows {
		k := key(item)
		if _, dup := x.at[k]; dup {
			if unique {
				x.rows, unique = slices.Clone(rows[:i]), false
			}
			continue
		}
		if len(x.at) == 0 {
			x.firstKey = k
		}
		x.at[k] = len(x.at)
		if !unique {
			x.rows = append(x.rows, item)
		}
	}
	return x
}

func (t *TableWidget[T, K]) rowCount() int {
	if t.vbody != nil {
		if n := t.vbody.Len(); n > 0 {
			return n
		}
	} else if t.ebody != nil {
		if n := t.ebody.Len(); n > 0 {
			return n
		}
	}
	return len(reactive.Get(t.index).rows)
}

// rowIndex is where the row keyed key is, 0 for one that is gone.
func (t *TableWidget[T, K]) rowIndex(key K) int { return reactive.Peek(t.index).at[key] }

// move takes the keyboard to row i, clamped to the rows: it becomes the
// active row and takes the focus when it paints, scrolled into view, and
// with a selection bound it is selected, or with extend the run from the
// anchor to it is.
func (t *TableWidget[T, K]) move(i int, extend bool) {
	x := reactive.Peek(t.index)
	rows := x.rows
	if len(rows) == 0 {
		return
	}
	i = clamp(i, 0, len(rows)-1)
	k := t.key(rows[i])
	t.nav.ask(k)
	switch {
	case t.selection != nil:
		t.selectAt(x, i, extend, false)
	case t.selected != nil:
		reactive.Set(t.selected, k)
	}
	if t.scrolls() {
		prev := reactive.Peek(t.offset)
		revealRow(t.offset, i, t.rowH, t.bodyH)
		if reactive.Peek(t.offset) != prev {
			t.props.Changed()
		}
	}
}

// selectAt changes the bound selection for row i: to that row alone, to
// the run from the anchor with extend, or with toggle by adding or
// removing the row.
func (t *TableWidget[T, K]) selectAt(x *tableIndex[T, K], i int, extend, toggle bool) {
	rows := x.rows
	k := t.key(rows[i])
	next := map[K]bool{}
	switch {
	case extend && t.anchor.ok:
		from, ok := x.at[t.anchor.key]
		if !ok {
			from = i
		}
		for j := min(from, i); j <= max(from, i); j++ {
			next[t.key(rows[j])] = true
		}
	case toggle:
		cur := reactive.Peek(t.selection)
		next = controlkit.WithKey(cur, k, !cur[k])
		t.anchor = at(k)
	default:
		next[k] = true
		t.anchor = at(k)
	}
	reactive.Set(t.selection, next)
}

// page is how many rows a Page key moves.
func (t *TableWidget[T, K]) page() int {
	if !t.scrolls() {
		return 10
	}
	return max(1, int(t.bodyH/t.rowH)-1)
}

// cell sizes w for column c: a fixed-width cell or a Flex share. role is the
// node it describes itself as, a heading or a cell.
func (t *TableWidget[T, K]) cell(i int, w ggui.Widget, role ggui.Role) ggui.Widget {
	if w == nil {
		panic("ui.Table: nil cell widget")
	}
	c := t.cols[i]
	// Align the whole cell, including custom widgets, and clip long content so
	// it cannot paint or receive input in the adjacent column.
	cell := &tableCell{
		child:    w,
		align:    c.Align,
		width:    c.Width,
		widthSrc: t.widths[i],
		role:     role,
		dividers: &t.dividers,
		last:     i == len(t.cols)-1,
	}
	if cell.widthSrc != nil || cell.width > 0 {
		return cell
	}
	return widget.Flex(cell, pick(c.Flex > 0, c.Flex, 1))
}

func (t *TableWidget[T, K]) row(key K, item ggui.Source[T]) ggui.Widget {
	cells := make([]ggui.Widget, len(t.cols))
	for i, c := range t.cols {
		var w ggui.Widget
		if c.Cell != nil {
			w = c.Cell(item)
		}
		if w == nil {
			w = widget.EmptyBox()
		}
		cells[i] = t.cell(i, w, ggui.RoleCell)
	}
	first := reactive.Peek(item)
	r := &tableRow[T, K]{
		table: t,
		item:  item,
		key:   key,
		cells: widget.Row(cells...).Gap(0).Align(widget.AlignStretch),
	}
	r.Role = ggui.RoleRow
	if t.label != nil {
		r.SetName(t.label(first))
		r.namedCustom = true
	} else {
		r.SetName(sprint(key))
	}
	r.AutoKey()
	return r
}

// Layout implements Widget.
func (t *TableWidget[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	t.captureScope(ggui.CurrentScope())
	if t.colsBound {
		next := t.colsProp.Get()
		sameRef := t.colsSynced && sameSliceHeader(t.colsRaw, next)
		if !sameRef && !tableColsEqual(t.cols, next) {
			t.rebuildColumns(next)
		}
		t.colsRaw = next
		t.colsSynced = true
	}
	if t.colDispose == nil && !t.scope.IsZero() {
		t.rebuildBody()
		t.compose()
	}
	t.theme = themeOf(env)
	th := t.theme
	t.head.Gap(0)
	idx := reactive.Get(t.index)
	curRows := idx.rows
	if !t.rowSet {
		baseH := tableRowHeight(th)
		if t.scrolls() {
			if len(curRows) > 0 && len(t.cols) > 0 {
				key := tableRowHeightKey[T, K]{
					colsRev:   t.colsRev,
					theme:     th,
					themeID:   th.ID(),
					fontGen:   ggui.InternalFontGeneration(widgetseal.Token{}),
					scale:     ggui.CurrentScale(),
					textScale: env.TextScale(),
					rtl:       env.Direction() == ggui.DirRTL,
					minW:      c.MinW,
					maxW:      c.MaxW,
					index:     idx,
				}
				if !t.natHCacheValid || t.natHCacheKey != key || !t.resizableWidthsMatch() {
					t.natHCacheVal = t.measureNaturalRowHeight(curRows[0], c, env)
					t.natHCacheKey = key
					t.natHCacheValid = true
					t.snapshotResizableWidths()
				}
				baseH = max(baseH, t.natHCacheVal)
			}
		}
		t.rowH = baseH
	}
	if t.vbody != nil {
		t.vbody.ItemExtent(t.rowH)
	}
	// shadcn's h-10 heading row, and a footer row as tall as the others.
	t.headH, t.footH, t.capH = 5*th.Space, 0, 0
	t.headBox.Height(t.headH)
	if t.footBox != nil {
		t.foot.Gap(0)
		t.footH = t.rowH
		t.footBox.Height(t.footH)
		t.footBg = fade(th.Muted, .5)
	}
	if t.caption != nil {
		// shadcn's mt-4 above a line of muted text.
		t.capSize = t.caption.Color(th.MutedFg).Layout(ggui.Loose(ggui.Sz(c.MaxW, c.MaxH)), env)
		t.capH = t.capSize.H + 2*th.Space
	}
	t.toolH = 0
	if t.toolBox != nil {
		// The cells' p-2 around it, over the line under it.
		t.toolBox.Padding(ggui.Insets(th.Space, th.Space, th.Space+th.BorderWidth, th.Space))
		tc := ggui.Constraints{MaxW: c.MaxW, MaxH: ggui.Unbounded}
		if c.MaxW != ggui.Unbounded {
			tc.MinW = c.MaxW // a table with flexible columns is as wide as it may be
		}
		t.toolSz = t.toolBox.Layout(tc, env)
		t.toolH = t.toolSz.H
		c.MinW = max(c.MinW, min(t.toolSz.W, c.MaxW))
	}
	around := t.toolH + t.headH + t.footH + t.capH // what is not the body
	switch {
	case t.height > 0:
		h := min(t.height, c.MaxH)
		c.MinH, c.MaxH = h, h
	case t.scrolls():
		// As tall as the rows, every one rowH, up to the limits.
		h := around + float64(len(curRows))*t.rowH
		if t.maxH > 0 {
			h = min(h, t.maxH)
		}
		if t.maxRows > 0 {
			h = min(h, around+float64(t.maxRows)*t.rowH)
		}
		h = min(h, c.MaxH)
		c.MinH, c.MaxH = h, h
	}
	apart := t.toolH + t.capH
	c.MinH, c.MaxH = max(0, c.MinH-apart), max(0, c.MaxH-apart)
	if t.scrolls() {
		bodyMax := max(0, c.MaxH-t.headH-t.footH)
		total := float64(len(curRows)) * t.rowH
		maxOff := total - bodyMax
		if maxOff < 0.5 {
			maxOff = 0
		}
		if off := reactive.Peek(t.offset); math.IsNaN(off) || off < 0 || off > maxOff {
			if math.IsNaN(off) {
				off = 0
			}
			reactive.Set(t.offset, clamp(off, 0, maxOff))
		}
	}
	sz := t.column.Layout(c, env)
	t.bodyH = sz.H - t.headH - t.footH
	if t.toolBox != nil && t.toolSz.W != sz.W {
		t.toolSz = t.toolBox.Layout(ggui.Tight(ggui.Sz(sz.W, t.toolH)), env)
	}
	return ggui.Sz(sz.W, sz.H+apart)
}

// Paint implements Widget.
func (t *TableWidget[T, K]) Paint(dst *ggui.Canvas, r ggui.Rect) {
	th := themeOrDefault(t.theme)
	top := r.Origin.Y + t.toolH // where the column starts
	colRect := ggui.Rct(ggui.Pt(r.Origin.X, top), ggui.Sz(r.Size.W, max(0, r.Size.H-t.toolH-t.capH)))
	footer := ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+r.Size.H-t.capH-t.footH), ggui.Sz(r.Size.W, t.footH))
	showFoot := t.footH > 0 && (!t.scrolls() || colRect.Size.H >= t.headH+t.footH)
	if showFoot {
		dst.FillRect(footer, t.footBg)
	}
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleTable}, func(dst *ggui.Canvas) {
		if t.toolBox != nil {
			dst.Paint(t.toolBox, ggui.Rct(r.Origin, ggui.Sz(r.Size.W, t.toolH)))
		}
		if t.scrolls() {
			if colRect.Size.H > 0 {
				dst.Clip(colRect).Paint(t.column, colRect)
			}
		} else {
			dst.Paint(t.column, colRect)
		}
		if t.caption != nil {
			at := ggui.Pt(r.Origin.X+(r.Size.W-t.capSize.W)/2, r.Origin.Y+r.Size.H-t.capSize.H)
			dst.Paint(t.caption, ggui.Rct(at, t.capSize))
		}
	})
	line := ggui.Sz(r.Size.W, th.BorderWidth)
	if t.toolBox != nil {
		dst.FillRect(ggui.Rct(ggui.Pt(r.Origin.X, top-th.BorderWidth), line), th.Border)
	}
	if !t.scrolls() || colRect.Size.H >= t.headH {
		dst.FillRect(ggui.Rct(ggui.Pt(r.Origin.X, top+t.headH-th.BorderWidth), line), th.Border)
	}
	if showFoot {
		dst.FillRect(ggui.Rct(footer.Origin, line), th.Border)
	}
}

// tableRow is one row: its cells in a Row, hover and selection.
type tableRow[T any, K comparable] struct {
	widgetseal.Impl
	ggui.Interactive
	table       *TableWidget[T, K]
	item        ggui.Readable[T]
	key         K
	motion      time.Duration
	cells       *widget.RowWidget
	cellsSize   ggui.Size
	theme       *theme.Theme
	namedCustom bool
}

func (r *tableRow[T, K]) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	th := themeOf(env)
	r.theme = th
	r.Sync()
	if r.table.label != nil {
		r.SetName(r.table.label(reactive.Get(r.item)))
		r.namedCustom = true
	} else if r.namedCustom {
		r.SetName(sprint(r.key))
		r.namedCustom = false
	}
	r.motion = env.Motion(th.MotionFast)
	if r.table.fixedRows() {
		c.MinH, c.MaxH = r.table.rowH, r.table.rowH
		inner := ggui.Constraints{MinW: 0, MaxW: c.MaxW, MinH: r.table.rowH, MaxH: r.table.rowH, Hug: c.Hug}
		r.cellsSize = r.cells.Layout(inner, env)
		return c.Constrain(ggui.Sz(r.cellsSize.W, r.table.rowH))
	}
	// At least a row of text, and as tall as the tallest cell: the
	// cells' alignment would take all the height it is offered.
	c.MinH, c.MaxH = r.table.rowH, ggui.Unbounded
	inner := ggui.Constraints{MinW: 0, MaxW: c.MaxW, MinH: 0, MaxH: ggui.Unbounded, Hug: c.Hug}
	r.cellsSize = r.cells.Layout(inner, env)
	return c.Constrain(r.cellsSize)
}

func (r *tableRow[T, K]) chosen() bool {
	return (r.table.selectedRows != nil && reactive.Get(r.table.selectedRows)[r.key]) || (r.table.selected != nil && reactive.Get(r.table.selected) == r.key)
}

// Describe implements ggui.Describer: a row reports whether it is the
// selected one. Its cells describe themselves inside it.
func (r *tableRow[T, K]) Describe() ggui.SemanticsNode {
	n := ggui.SemanticsNode{Role: ggui.RoleRow, Name: r.SemanticName(), Selected: r.chosen(), Disabled: r.IsInert(),
		Min: 1, Now: float64(r.table.rowIndex(r.key) + 1), Max: float64(r.table.rowCount())}
	if r.table.selectable() {
		n.Actions = ggui.ActionSelect | ggui.ActionPress | ggui.ActionFocus
	}
	return n
}

func (r *tableRow[T, K]) Paint(dst *ggui.Canvas, rc ggui.Rect) {
	dst.DescribeNode(rc, r, func(dst *ggui.Canvas) { r.paint(dst, rc) })
}

func (r *tableRow[T, K]) paint(dst *ggui.Canvas, rc ggui.Rect) {
	th := themeOrDefault(r.theme)
	if r.table.selectable() {
		hitPressable(&r.Interactive, dst, rc, r, th)
		if r.table.nav.claim(r.key) {
			dst.RequestFocus(r)
		}
	} else if !r.IsInert() {
		dst.HitPointer(rc, r)
	}
	target := 0.0
	if r.chosen() {
		target = 1
	} else if r.Hovered && !r.IsInert() {
		target = .5
	}
	amount := controlkit.Ease(dst, th, r.Anchor(rc), tableRowFillSlot, target, r.motion)
	if amount > 0 {
		dst.FillRect(rc, fade(th.Muted, amount))
	}
	dst.Clip(rc).Paint(r.cells, ggui.Rct(rc.Origin, r.cellsSize))
	if r.table.rowIndex(r.key) < r.table.rowCount()-1 {
		dst.FillRect(ggui.Rct(ggui.Pt(rc.Origin.X, rc.Origin.Y+rc.Size.H-th.BorderWidth), ggui.Sz(rc.Size.W, th.BorderWidth)), th.Border)
	}
	FocusRing(dst, &r.Interactive, Ring{Theme: th, Rect: rc, Radius: th.Radius, Color: th.Ring, Motion: r.motion})
}

// pick activates the row: it becomes the selected row of BindSelected and
// goes to OnSelect.
func (r *tableRow[T, K]) pick() {
	if r.IsInert() || !r.table.selectable() {
		return
	}
	r.table.nav.active = at(r.key)
	if r.table.selected != nil {
		reactive.Set(r.table.selected, r.key)
	}
	if r.table.onSelect != nil {
		r.table.onSelect(reactive.Get(r.item))
	}
}

// click is pick for a click, which with BindSelection first changes the
// selection by the modifiers held.
func (r *tableRow[T, K]) click(mods ggui.Mods) {
	if t := r.table; t.selection != nil && !r.IsInert() {
		x := reactive.Peek(t.index)
		if idx, ok := x.at[r.key]; ok {
			t.selectAt(x, idx, mods.Shift, mods.Cmd())
		}
	}
	r.pick()
}

// Act implements ggui.Actor: selecting the row.
func (r *tableRow[T, K]) Act(a ggui.SemanticsAction) bool {
	if r.IsInert() || !r.table.selectable() || (a.Kind != ggui.ActionSelect && a.Kind != ggui.ActionPress) {
		return false
	}
	r.click(ggui.Mods{})
	return true
}

// HandleKey implements KeyHandler: Space or Enter selects the row, and the
// arrows, Home, End and the Page keys move between rows.
func (r *tableRow[T, K]) HandleKey(ev ggui.KeyEvent) {
	t := r.table
	if r.IsInert() || !t.selectable() {
		return
	}
	if ev.Kind == ggui.KeyFocus {
		t.nav.active = at(r.key)
	}
	if ev.Kind == ggui.KeyPress && r.keySelect(ev) {
		return
	}
	r.Keyboard(ev, r.pick)
}

// keySelect moves between rows on the arrows, Home, End and the Page keys,
// selects every row on ⌘A and toggles the row on Space, and reports
// whether the key did any of it. ⌘A and Space need a selection bound.
func (r *tableRow[T, K]) keySelect(ev ggui.KeyEvent) bool {
	t := r.table
	x := reactive.Peek(t.index)
	rows, n := x.rows, len(x.rows)
	i, ok := x.at[r.key]
	if !ok {
		return false
	}
	if to, ok := t.target(ev.Key, i, n); ok {
		t.move(to, ev.Mods.Shift)
		return true
	}
	if t.selection == nil {
		return false
	}
	switch {
	case ev.Key == ggui.KeyA && ev.Mods.Cmd():
		all := make(map[K]bool, n)
		for _, item := range rows {
			all[t.key(item)] = true
		}
		reactive.Set(t.selection, all)
		return true
	case ev.Key == ggui.KeySpace:
		t.selectAt(x, i, false, true)
		return true
	}
	return false
}

// ConsumesKey implements ggui.KeyConsumer: the keys that move between rows
// stay with the table.
func (r *tableRow[T, K]) ConsumesKey(ev ggui.KeyEvent) bool {
	if navMoveOf(ev.Key, navVertical) != navNone || ev.Key == ggui.KeyPageUp || ev.Key == ggui.KeyPageDown {
		return ev.Kind == ggui.KeyPress
	}
	return r.Interactive.ConsumesKey(ev)
}

// ClaimsChord implements ggui.ChordClaimer: ⌘A selects the rows of a table
// with a selection bound.
func (r *tableRow[T, K]) ClaimsChord(ev ggui.KeyEvent) bool {
	return r.table.selection != nil && ev.Kind == ggui.KeyPress && ev.Key == ggui.KeyA && ev.Mods.Cmd()
}

// TabStop implements ggui.TabStopper: Tab lands on one row, and the arrows
// reach the others.
func (r *tableRow[T, K]) TabStop() bool {
	t := r.table
	var sel rowCursor[K]
	if t.selected != nil {
		sel = at(reactive.Peek(t.selected))
	}
	x := reactive.Peek(t.index)
	return t.nav.isStopIndexed(r.key, x.firstKey, len(x.rows), x.at, sel)
}

// HandlePointer implements PointerHandler.
func (r *tableRow[T, K]) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		return r.Pointer(ev, nil)
	}
	if r.IsInert() {
		return false
	}
	if !r.table.selectable() {
		// It takes no press, but claims the hover, as its fill shows it: on
		// the hover path it hears the pointer leave, over a button in a cell
		// too, where a row that passed the move kept its fill for good.
		r.Pointer(ev, nil)
		switch ev.Kind {
		case ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
			return true
		}
		return false
	}
	return r.Pointer(ev, func() { r.click(ev.Mods) })
}

// columnGrip is a Resizable column's heading: dragging its right edge
// changes the width every cell of the column follows.
type columnGrip struct {
	widgetseal.Impl
	cell         ggui.Widget
	width        *ggui.StateValue[float64]
	from, startX float64 // the width and pointer x a drag started at
}

// gripWidth is how far in from a heading's right edge a drag takes hold.
const gripWidth = 6

func (g *columnGrip) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(g.cell, c, env)
}

func (g *columnGrip) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(g.cell, r)
	edge := ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-gripWidth, r.Origin.Y), ggui.Sz(gripWidth, r.Size.H))
	dst.HitPointer(edge, g)
	dst.HitCursor(edge, ggui.CursorShapeEWResize)
}

// Adopt preserves the origin of a resize across a header rebuild.
func (g *columnGrip) Adopt(prev any) {
	if p, ok := prev.(*columnGrip); ok {
		g.from, g.startX = p.from, p.startX
	}
}

// HandlePointer implements ggui.PointerHandler.
func (g *columnGrip) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		g.from, g.startX = reactive.Peek(g.width), ev.Pos.X
	case ggui.PointerDrag:
		reactive.Set(g.width, max(24, g.from+ev.Pos.X-g.startX))
	case ggui.PointerScroll:
		return false
	}
	return true
}

var tableRowFillSlot = ggui.NewSlot[*ggui.Motion]("table row fill")

type tableCell struct {
	widgetseal.Impl
	child     ggui.Widget
	align     float64
	width     float64
	widthSrc  *ggui.StateValue[float64]
	role      ggui.Role
	dividers  *bool
	last      bool
	theme     *theme.Theme
	rtl       bool
	childRect ggui.Rect
	boxSize   ggui.Size
	hasWidth  bool
}

func (c *tableCell) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c.theme = themeOf(env)
	c.rtl = env.Direction() == ggui.DirRTL
	var limits layout.Limits
	c.hasWidth = false
	if c.widthSrc != nil {
		limits.Width = layout.Px(reactive.Get(c.widthSrc))
		c.hasWidth = true
	} else if c.width > 0 {
		limits.Width = layout.Px(c.width)
		c.hasWidth = true
	}
	boxC := limits.Resolve(cs)
	// shadcn's p-2; the row's height decides the vertical room.
	pad := c.theme.Space
	inset := ggui.Insets(pad, pad, pad, pad)
	alignC := inset.Shrink(boxC)
	alignC.MinW, alignC.MinH = 0, 0
	childSz := ggui.MeasureWidget(c.child, alignC.Loosen(), env)
	alignSz := alignC.Expand(childSz)
	c.childRect = ggui.Rct(
		ggui.Pt(pad+(alignSz.W-childSz.W)*c.align, pad+(alignSz.H-childSz.H)*0.5),
		childSz,
	)
	want := ggui.Sz(alignSz.W+2*pad, alignSz.H+2*pad)
	if c.hasWidth {
		want.W = boxC.MaxW
	}
	c.boxSize = boxC.Constrain(want)
	return cs.Constrain(c.boxSize)
}

func (c *tableCell) Paint(dst *ggui.Canvas, r ggui.Rect) {
	boxRect := r
	if c.hasWidth {
		boxRect.Size.W = min(r.Size.W, c.boxSize.W)
	}
	th := themeOrDefault(c.theme)
	dst.Node(boxRect, ggui.SemanticsNode{Role: c.role}, func(dst *ggui.Canvas) {
		dst.Clip(boxRect).Paint(c.child, ggui.Rct(boxRect.Origin.Add(c.childRect.Origin), c.childRect.Size))
		if c.dividers != nil && *c.dividers && !c.last && th.ID() != 0 {
			bw := th.BorderWidth
			x := boxRect.Origin.X + boxRect.Size.W - bw
			if c.rtl {
				x = boxRect.Origin.X
			}
			dst.FillRect(ggui.Rct(ggui.Pt(x, boxRect.Origin.Y), ggui.Sz(bw, boxRect.Size.H)), th.Border)
		}
	})
}

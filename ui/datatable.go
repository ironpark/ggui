package ui

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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

const tableTrigramMinRows = 256

var emptyInt32 = []int32{}

// trigramSlot is a pointer-free entry in the open-addressed trigram table.
// key == 0 marks an empty slot (valid trigrams never contain 0x00 separators).
type trigramSlot struct {
	key     uint32
	off     uint32
	count   uint32
	lastRow uint32
}

// tableTrigramIndex is a compact flat-CSR inverted index mapping 3-byte
// trigrams to sorted ascending row indices with zero per-trigram heap slices.
type tableTrigramIndex struct {
	slots    []trigramSlot
	mask     uint32
	postings []uint32
	built    bool
}

func trigramHash(key, mask uint32) uint32 {
	return ((key * 0x9e3779b1) >> 8) & mask
}

func (ti *tableTrigramIndex) build(arena []byte, rowOff []uint32) {
	ti.built = true
	nRows := len(rowOff) - 1
	if nRows <= 0 || len(arena) < 3 {
		return
	}
	capSlots := uint32(1024)
	if nRows < 512 {
		capSlots = 256
	}
	slots := make([]trigramSlot, capSlots)
	mask := capSlots - 1
	used := uint32(0)

	rehash := func() {
		newCap := uint32(len(slots)) << 1
		newMask := newCap - 1
		next := make([]trigramSlot, newCap)
		for i := range slots {
			sl := slots[i]
			if sl.key == 0 {
				continue
			}
			h := trigramHash(sl.key, newMask)
			for next[h].key != 0 {
				h = (h + 1) & newMask
			}
			next[h] = sl
		}
		slots = next
		mask = newMask
	}

	// Pass 1: count distinct (trigram, row) postings.
	var totalPostings uint64
	for r := range nRows {
		start, end := rowOff[r], rowOff[r+1]
		rowTag := uint32(r) + 1
		run := 0
		for p := start; p < end; p++ {
			if arena[p] == 0 {
				run = 0
				continue
			}
			run++
			if run < 3 {
				continue
			}
			tri := uint32(arena[p-2])<<16 | uint32(arena[p-1])<<8 | uint32(arena[p])
			h := trigramHash(tri, mask)
			for {
				sl := &slots[h]
				if sl.key == tri {
					if sl.lastRow != rowTag {
						sl.lastRow = rowTag
						sl.count++
						totalPostings++
					}
					break
				}
				if sl.key == 0 {
					if (used+1)*10 >= uint32(len(slots))*7 {
						rehash()
						h = trigramHash(tri, mask)
						continue
					}
					sl.key = tri
					sl.lastRow = rowTag
					sl.count = 1
					used++
					totalPostings++
					break
				}
				h = (h + 1) & mask
			}
		}
	}
	if totalPostings == 0 {
		return
	}

	// Prefix sum offsets into a single flat postings slice.
	var cursor uint32
	for i := range slots {
		if slots[i].key != 0 {
			slots[i].off = cursor
			slots[i].lastRow = 0
			cursor += slots[i].count
		}
	}
	postings := make([]uint32, totalPostings)

	// Pass 2: scatter ascending row indices into postings.
	for r := range nRows {
		start, end := rowOff[r], rowOff[r+1]
		rowTag := uint32(r) + 1
		run := 0
		for p := start; p < end; p++ {
			if arena[p] == 0 {
				run = 0
				continue
			}
			run++
			if run < 3 {
				continue
			}
			tri := uint32(arena[p-2])<<16 | uint32(arena[p-1])<<8 | uint32(arena[p])
			h := trigramHash(tri, mask)
			for slots[h].key != tri {
				h = (h + 1) & mask
			}
			sl := &slots[h]
			if sl.lastRow != rowTag {
				sl.lastRow = rowTag
				postings[sl.off] = uint32(r)
				sl.off++
			}
		}
	}
	for i := range slots {
		if slots[i].key != 0 {
			slots[i].off -= slots[i].count
		}
	}
	ti.slots = slots
	ti.mask = mask
	ti.postings = postings
}

func (ti *tableTrigramIndex) lookup(tri uint32) []uint32 {
	if len(ti.slots) == 0 {
		return nil
	}
	h := trigramHash(tri, ti.mask)
	for {
		sl := ti.slots[h]
		if sl.key == tri {
			return ti.postings[sl.off : sl.off+sl.count]
		}
		if sl.key == 0 {
			return nil
		}
		h = (h + 1) & ti.mask
	}
}

// shortestTwo returns the two shortest posting lists across all trigrams of q.
// If any trigram of q is absent from the index, ok is false (zero matches possible).
func (ti *tableTrigramIndex) shortestTwo(q string) (first, second []uint32, ok bool) {
	for i := 0; i+2 < len(q); i++ {
		tri := uint32(q[i])<<16 | uint32(q[i+1])<<8 | uint32(q[i+2])
		list := ti.lookup(tri)
		if len(list) == 0 {
			return nil, nil, false
		}
		if first == nil || len(list) < len(first) {
			second = first
			first = list
		} else if second == nil || len(list) < len(second) {
			second = list
		}
	}
	return first, second, first != nil
}

type tableSortPerm struct {
	perm []int32 // sorted row indices into source rows
	rank []int32 // inverse permutation: rank[rowIdx] = position in perm
}

// tableSearchIndex stores all searchable cell text for a source snapshot inside
// a single pointer-free lowercased byte arena with row offsets, per-row ASCII
// presence masks, a lazy trigram index, and prefix-narrowing cache.
type tableSearchIndex struct {
	arena       []byte
	rowOff      []uint32
	rowMasks    []uint64
	nRows       int
	nCols       int
	trigrams    tableTrigramIndex
	scanCount   int
	lastQuery   string
	lastMatches []int32
}

func appendLoweredCell(dst []byte, s string, mask uint64) ([]byte, uint64) {
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			mask |= asciiMaskBit[c]
			dst = append(dst, c)
			i++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		lr := unicode.ToLower(r)
		dst = utf8.AppendRune(dst, lr)
		if uint32(lr) < 128 {
			mask |= asciiMaskBit[lr]
		}
		i += sz
	}
	return dst, mask
}

func buildTableSearchIndex[T any](rows []T, searchCols []func(T) string) *tableSearchIndex {
	nRows := len(rows)
	nCols := len(searchCols)
	idx := &tableSearchIndex{
		nRows: nRows,
		nCols: nCols,
	}
	if nRows == 0 || nCols == 0 {
		return idx
	}
	idx.rowOff = make([]uint32, nRows+1)
	idx.rowMasks = make([]uint64, nRows)
	// Pre-size arena conservatively to minimize reallocations.
	idx.arena = make([]byte, 0, nRows*nCols*12)
	for i, r := range rows {
		idx.rowOff[i] = uint32(len(idx.arena))
		var mask uint64
		for j, fn := range searchCols {
			if j > 0 {
				idx.arena = append(idx.arena, 0)
			}
			idx.arena, mask = appendLoweredCell(idx.arena, fn(r), mask)
		}
		idx.rowMasks[i] = mask
	}
	idx.rowOff[nRows] = uint32(len(idx.arena))
	return idx
}

func (idx *tableSearchIndex) filter(q string) []int32 {
	if idx.nRows == 0 || idx.nCols == 0 {
		return emptyInt32
	}
	if q == idx.lastQuery && idx.lastMatches != nil {
		return idx.lastMatches
	}

	qMask := asciiMaskOfString(q)
	var qStack [64]byte
	var qBytes []byte
	if len(q) <= len(qStack) {
		n := copy(qStack[:], q)
		qBytes = qStack[:n]
	} else {
		qBytes = []byte(q)
	}
	arena := idx.arena
	rowOff := idx.rowOff
	rowMasks := idx.rowMasks

	// Incremental prefix narrowing: when extending the previous query, filter
	// only its matching row set (unless an even smaller trigram list exists).
	hasPrefix := idx.lastQuery != "" && idx.lastMatches != nil && strings.HasPrefix(q, idx.lastQuery)
	if hasPrefix && len(idx.lastMatches) == 0 {
		idx.lastQuery = q
		return emptyInt32
	}

	var triFirst, triSecond []uint32
	useTrigrams := false
	if len(q) >= 3 && idx.nRows >= tableTrigramMinRows {
		// Build the compact trigram index lazily once a table sees repeated
		// non-prefix search queries so single-query cold builds pay only the
		// byte-arena + mask scan cost while interactive search runs in O(postings).
		if !idx.trigrams.built && idx.scanCount >= 1 && (!hasPrefix || len(idx.lastMatches) > tableTrigramMinRows) {
			idx.trigrams.build(arena, rowOff)
		}
		if idx.trigrams.built {
			var ok bool
			triFirst, triSecond, ok = idx.trigrams.shortestTwo(q)
			if !ok {
				idx.lastQuery = q
				idx.lastMatches = emptyInt32
				return emptyInt32
			}
			useTrigrams = !hasPrefix || len(triFirst) < len(idx.lastMatches)
		}
	}

	var result []int32
	switch {
	case hasPrefix && !useTrigrams:
		prev := idx.lastMatches
		result = make([]int32, 0, min(len(prev), 64))
		for _, r := range prev {
			if (rowMasks[r] & qMask) != qMask {
				continue
			}
			if bytes.Contains(arena[rowOff[r]:rowOff[r+1]], qBytes) {
				result = append(result, r)
			}
		}
	case useTrigrams && len(triSecond) > 0 && len(triFirst) > 64 && len(triSecond) < idx.nRows/2:
		// Intersect the two shortest sorted posting lists before verifying bytes.
		result = make([]int32, 0, min(len(triFirst), 64))
		a, b := triFirst, triSecond
		if len(b) > len(a)*8 {
			// Galloping binary search when list lengths are heavily skewed.
			j := 0
			for _, r := range a {
				if (rowMasks[r] & qMask) != qMask {
					continue
				}
				// Advance j via binary search in b[j:].
				lo, hi := j, len(b)
				for lo < hi {
					mid := int(uint(lo+hi) >> 1)
					if b[mid] < r {
						lo = mid + 1
					} else {
						hi = mid
					}
				}
				j = lo
				if j >= len(b) {
					break
				}
				if b[j] == r && bytes.Contains(arena[rowOff[r]:rowOff[r+1]], qBytes) {
					result = append(result, int32(r))
				}
			}
		} else {
			i, j := 0, 0
			for i < len(a) && j < len(b) {
				ra, rb := a[i], b[j]
				switch {
				case ra < rb:
					i++
				case ra > rb:
					j++
				default:
					if (rowMasks[ra]&qMask) == qMask && bytes.Contains(arena[rowOff[ra]:rowOff[ra+1]], qBytes) {
						result = append(result, int32(ra))
					}
					i++
					j++
				}
			}
		}
	case useTrigrams:
		result = make([]int32, 0, min(len(triFirst), 64))
		for _, r := range triFirst {
			if (rowMasks[r] & qMask) != qMask {
				continue
			}
			if bytes.Contains(arena[rowOff[r]:rowOff[r+1]], qBytes) {
				result = append(result, int32(r))
			}
		}
	default:
		idx.scanCount++
		result = make([]int32, 0, min(idx.nRows, 64))
		for r := range idx.nRows {
			if (rowMasks[r] & qMask) != qMask {
				continue
			}
			if bytes.Contains(arena[rowOff[r]:rowOff[r+1]], qBytes) {
				result = append(result, int32(r))
			}
		}
	}

	if len(result) == 0 {
		result = emptyInt32
	}
	idx.lastQuery = q
	idx.lastMatches = result
	return result
}

// TableModel owns client-side DataTable operations independently of presentation.
// Source rows and column IDs must have unique, stable keys. Treat returned slices
// and maps as immutable. Construct the model once in component setup.
type TableModel[T any, K comparable] struct {
	rows                  ggui.Readable[[]T]
	key                   func(T) K
	cols                  []TableColumn[T]
	query                 *ggui.StateValue[string]
	sort                  *ggui.StateValue[TableSort]
	page, pageSize        *ggui.StateValue[int]
	hidden                *ggui.StateValue[map[string]bool]
	selected              *ggui.StateValue[map[K]bool]
	searchCols            []func(T) string
	searchIdx             *reactive.DerivedValue[*tableSearchIndex]
	sortCache             *reactive.DerivedValue[map[TableSort]tableSortPerm]
	keyIndex              *reactive.DerivedValue[map[K]int32]
	filteredIdx           *reactive.DerivedValue[[]int32] // nil means unfiltered (all rows 0..N-1)
	sortedPerm            *reactive.DerivedValue[tableSortPerm]
	orderedIdx            *reactive.DerivedValue[[]int32] // nil means identity order 0..N-1
	filtered, visible     *ggui.DerivedValue[[]T]
	filteredSelectedCount *ggui.DerivedValue[int]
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
	// Search text is lowered once per source change into a single contiguous
	// pointer-free byte arena, avoiding N×C string allocations.
	m.searchIdx = reactive.Derived(func() *tableSearchIndex {
		return buildTableSearchIndex(reactive.Get(m.rows), m.searchCols)
	})
	m.sortCache = reactive.Derived(func() map[TableSort]tableSortPerm {
		_ = reactive.Get(m.rows)
		return make(map[TableSort]tableSortPerm, 4)
	})
	m.keyIndex = reactive.Derived(func() map[K]int32 {
		rows := reactive.Get(m.rows)
		idx := make(map[K]int32, len(rows))
		for i, r := range rows {
			idx[m.key(r)] = int32(i)
		}
		return idx
	})
	m.filteredIdx = reactive.Derived(func() []int32 {
		q := strings.ToLower(strings.TrimSpace(reactive.Get(m.query)))
		if q == "" {
			return nil
		}
		if len(m.searchCols) == 0 {
			return emptyInt32
		}
		// Fallback for queries containing literal NUL bytes (which match cell separators).
		if strings.IndexByte(q, 0) >= 0 {
			rows := reactive.Get(m.rows)
			out := make([]int32, 0, min(len(rows), 64))
			for i, r := range rows {
				for _, fn := range m.searchCols {
					if strings.Contains(strings.ToLower(fn(r)), q) {
						out = append(out, int32(i))
						break
					}
				}
			}
			if len(out) == 0 {
				return emptyInt32
			}
			return out
		}
		idx := reactive.Get(m.searchIdx)
		return idx.filter(q)
	})
	// Cache the sorted []int32 permutation and inverse rank per (column, direction)
	// on the current source snapshot so filtering never re-runs Compare or swaps T,
	// and sorting without a search query never builds tableSearchIndex.
	m.sortedPerm = reactive.Derived(func() tableSortPerm {
		rows, sort := reactive.Get(m.rows), reactive.Get(m.sort)
		c := m.sortable(sort.Column)
		if c == nil || len(rows) == 0 {
			return tableSortPerm{}
		}
		cache := reactive.Get(m.sortCache)
		if cached, ok := cache[sort]; ok {
			return cached
		}
		n := len(rows)
		perm := make([]int32, n)
		for i := range n {
			perm[i] = int32(i)
		}
		slices.SortStableFunc(perm, func(a, b int32) int {
			if sort.Descending {
				return c.Compare(rows[b], rows[a])
			}
			return c.Compare(rows[a], rows[b])
		})
		rank := make([]int32, n)
		for pos, rowIdx := range perm {
			rank[rowIdx] = int32(pos)
		}
		sp := tableSortPerm{perm: perm, rank: rank}
		cache[sort] = sp
		return sp
	})
	m.orderedIdx = reactive.Derived(func() []int32 {
		fIdx := reactive.Get(m.filteredIdx)
		sp := reactive.Get(m.sortedPerm)
		if fIdx == nil {
			return sp.perm
		}
		if len(sp.perm) == 0 || len(fIdx) <= 1 {
			return fIdx
		}
		n, k := len(sp.perm), len(fIdx)
		if k <= n/16 {
			out := slices.Clone(fIdx)
			rank := sp.rank
			slices.SortFunc(out, func(a, b int32) int {
				return cmp.Compare(rank[a], rank[b])
			})
			return out
		}
		bits := make([]uint64, (n+63)/64)
		for _, r := range fIdx {
			bits[r>>6] |= 1 << (uint(r) & 63)
		}
		out := make([]int32, 0, k)
		for _, r := range sp.perm {
			if bits[r>>6]&(1<<(uint(r)&63)) != 0 {
				out = append(out, r)
			}
		}
		return out
	})
	m.filtered = ggui.Derived(func(ggui.Read) []T {
		rows := reactive.Get(m.rows)
		fIdx := reactive.Get(m.filteredIdx)
		if fIdx == nil {
			return rows
		}
		out := make([]T, len(fIdx))
		for i, r := range fIdx {
			out[i] = rows[r]
		}
		return out
	})
	m.filteredSelectedCount = ggui.Derived(func(ggui.Read) int {
		selected := reactive.Get(m.selected)
		if len(selected) == 0 {
			return 0
		}
		rows := reactive.Get(m.rows)
		fIdx := reactive.Get(m.filteredIdx)
		n := 0
		if fIdx == nil {
			if len(selected)*4 < len(rows) {
				byKey := reactive.Get(m.keyIndex)
				for k, on := range selected {
					if !on {
						continue
					}
					if _, ok := byKey[k]; ok {
						n++
					}
				}
				return n
			}
			for _, r := range rows {
				if selected[m.key(r)] {
					n++
				}
			}
			return n
		}
		for _, i := range fIdx {
			if selected[m.key(rows[i])] {
				n++
			}
		}
		return n
	})
	m.visible = ggui.Derived(func(ggui.Read) []T {
		rows := reactive.Get(m.rows)
		ordIdx := reactive.Get(m.orderedIdx)
		size := reactive.Get(m.pageSize)
		if ordIdx == nil {
			start := min((m.Page()-1)*size, len(rows))
			return rows[start:min(start+size, len(rows))]
		}
		start := min((m.Page()-1)*size, len(ordIdx))
		end := min(start+size, len(ordIdx))
		out := make([]T, end-start)
		for i, r := range ordIdx[start:end] {
			out[i] = rows[r]
		}
		return out
	})
	return m
}

func (m *TableModel[T, K]) filteredCount() int {
	if fIdx := reactive.Get(m.filteredIdx); fIdx != nil {
		return len(fIdx)
	}
	return len(reactive.Get(m.rows))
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
	n := m.filteredCount()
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
	checkCol := Col("", func(row ggui.Readable[T]) ggui.Widget {
		key := m.key(reactive.Peek(row))
		box := Checkbox(reactive.Bind(func() bool { return m.IsSelected(key) }, func(v bool) { m.Select(key, v) }), "")
		return localize(box, func(s *Strings) { box.Name(fmt.Sprintf(s.SelectRowFormat, key)) })
	}).W(40)
	all := Checkbox(reactive.Bind(func() bool { return reactive.Get(page).all }, m.SelectPage), "").
		BindIndeterminate(ggui.Map(page, func(p pageSelection) bool { return p.mixed })).BindDisabled(isEmpty)
	checkCol.Header = localize(all, func(s *Strings) { all.Name(s.SelectPage) })

	// Pre-build stable TableColumn values with sortable headers once so
	// toggling column visibility updates TableWidget.BindColumns in place
	// without tearing down the table, scroll container, or headers.
	dataCols := make([]TableColumn[T], len(m.cols))
	for i, c := range m.cols {
		if c.Compare != nil {
			id := c.ID
			c.Header = sortHeading(c.Title, m.sort, id, func() { m.ToggleSort(id) })
		}
		dataCols[i] = c
	}
	visibleCols := ggui.Derived(func(ggui.Read) []TableColumn[T] {
		cols := make([]TableColumn[T], 1, len(dataCols)+1)
		cols[0] = checkCol
		for _, c := range dataCols {
			if m.ColumnVisible(c.ID) {
				cols = append(cols, c)
			}
		}
		return cols
	})
	minWidth := ggui.Derived(func(r ggui.Read) float64 {
		w := 0.0
		for _, c := range r.Get(visibleCols) {
			w += cmp.Or(c.Width, 160)
		}
		return max(560, w)
	})
	t := Table(m.visible, m.key).BindColumns(visibleCols).RowHeight(48).BindSelectedRows(m.selected)
	empty := ggui.View(isEmpty, func(empty bool) ggui.Widget {
		if empty {
			return widget.EmptyBox().Height(96)
		}
		return widget.EmptyBox()
	})
	box := widget.Box(widget.Column(t, empty).Align(widget.AlignStretch))
	message := widget.Text("")
	return &dataTableFrame{minWidth: minWidth, box: box, scroll: widget.Scroll(box).Horizontal(), isEmpty: isEmpty, text: message, message: widget.Center(message)}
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
		summary.Content(fmt.Sprintf(s.RowsSelectedFormat, reactive.Get(m.filteredSelectedCount), m.filteredCount()))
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
	minWidth ggui.Readable[float64]
	box      *widget.BoxWidget
	scroll   *widget.ScrollWidget
	isEmpty  ggui.Readable[bool]
	text     *widget.TextWidget // what message says
	message  ggui.Widget
	head     float64
}

func (f *dataTableFrame) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOf(env)
	minW := reactive.Get(f.minWidth)
	width := c.MaxW
	if width == ggui.Unbounded {
		width = minW
	}
	f.head = 5 * t.Space // the table's heading row
	f.box.Width(max(minW, width)).Border(t.BorderWidth, t.Border).Radius(t.RadiusSm)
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

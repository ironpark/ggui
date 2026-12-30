//go:build ggui_inspector

package panel

import (
	"cmp"
	"image/color"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
)

// inspectKey prefers the widget's explicit identity, then its instance and
// structural path. Geometry is only a fallback for traces without a widget.
type inspectKey struct {
	name   string
	depth  int
	rect   ggui.Rect
	id     any
	path   string
	stable bool
}

func keyOf(e *inspect.Node) inspectKey {
	id := comparableID(e.ID)
	stable := id != nil
	if id == nil {
		id = comparableID(e.Instance)
	}
	return inspectKey{name: e.Name, depth: e.Depth, rect: e.Rect, id: id, path: e.Path, stable: stable}
}

func comparableID(v any) any {
	if v != nil && reflect.ValueOf(v).Comparable() {
		return v
	}
	return nil
}

// Folding follows identity even when the widget moves or siblings reorder.
func foldKey(k inspectKey) inspectKey {
	if k.id != nil {
		k.depth, k.rect, k.path = 0, ggui.Rect{}, ""
	} else if k.path != "" {
		k.depth, k.rect = 0, ggui.Rect{}
	}
	return k
}

type inspectRow struct {
	key   inspectKey
	index int
	y, h  float64
}

type inspectAction uint8

const (
	inspectDockRight inspectAction = iota
	inspectDockBottom
	inspectToggleOutlines
	inspectUnpin
	inspectPin
	inspectCollapse
	inspectClearFilter
	inspectSelectTab
	inspectClose
	inspectCopy
)

// inspectTab is a details pane. The zero value is the Layout tab, so a fresh
// inspector needs no special case to show it.
type inspectTab = inspect.Tab

const (
	inspectTabLayout    = inspect.Layout
	inspectTabComputed  = inspect.Computed
	inspectTabSemantics = inspect.Semantics
)

// inspectMoveEnd is a Home/End step: further than any tree can be long,
// clamped to the last visible row.
const inspectMoveEnd = 1 << 30

type inspectChip struct {
	rect ggui.Rect
	act  inspectAction
	key  inspectKey
	tab  inspectTab // for inspectSelectTab
}

type inspectDrag uint8

const (
	inspectNoDrag inspectDrag = iota
	inspectResizePanel
	inspectResizeSplit
	inspectScrollTree
	inspectScrollDetail
	inspectScrollLayout
)

// View is the panel: an Overlay showing the frames it is handed as a tree
// of the painted widgets, with details of the selected one. App gets one
// through RegisterInspector; New makes one to install by hand.
type View struct {
	cache                              inspectorPanelCache
	visibility                         []inspectVisibility
	visibilityNext                     []inspectVisibility
	matches                            int
	visibilityFiltered                 bool
	sel                                inspectKey
	pinned                             bool
	picking                            bool
	capture                            bool // a picker/panel press owns its release, even outside the panel
	scroll, detailScroll, layoutScroll float64
	dock                               ggui.InspectorDock
	outlines                           bool
	move                               int
	branch                             int // left/right tree navigation, resolved against the next trace
	reveal                             bool
	collapsed                          map[inspectKey]bool
	filter                             string
	filterFocus, focus                 bool
	selectFilter                       bool
	tab                                inspectTab
	closed                             bool
	copied                             bool
	frames                             frameRate

	width, height, split                                   float64
	drag                                                   inspectDrag
	dragStart                                              ggui.Point
	dragValue                                              float64
	layoutThumb, layoutBody                                ggui.Rect
	layoutContent                                          float64
	viewport                                               ggui.Size
	panel, tree, detail, layout, filterRect, edge, divider ggui.Rect
	treeThumb, detailThumb, detailBody                     ggui.Rect
	treeContent, detailContent                             float64
	treeTop                                                float64
	rows                                                   []inspectRow
	chips                                                  []inspectChip
	frame                                                  *inspect.Frame // borrowed until the next paint; input runs before paint
	visibleRows, filterParents, filterStack                []int
	filterKeep                                             []bool
}

const (
	inspectPad       = 10
	inspectWheel     = 28
	inspectBar       = 5
	inspectIndent    = 14
	inspectRowHeight = 23
)

var inspectDepth = []color.Color{
	color.NRGBA{0x49, 0x86, 0xe8, 0xff}, color.NRGBA{0xa0, 0x6c, 0xd5, 0xff},
	color.NRGBA{0x24, 0x9c, 0x89, 0xff}, color.NRGBA{0xd8, 0x8b, 0x42, 0xff},
}

type inspectPalette struct {
	bg, edge, fg, dim, sel, selFg, hover, chip, hi, key, num, field color.Color
	padding, border, content                                        color.Color
}

func inspectColors(env ggui.Env) inspectPalette {
	// Devtools use a quiet neutral surface, independent of an app's accent.
	// This keeps the tree and color-coded measurements readable in every theme.
	if luminance(env.Background()) < .5 {
		return inspectPalette{
			bg: color.NRGBA{27, 29, 34, 255}, edge: color.NRGBA{57, 61, 70, 255}, fg: color.NRGBA{222, 226, 233, 255},
			dim: color.NRGBA{151, 160, 175, 255}, sel: color.NRGBA{43, 70, 104, 255}, selFg: color.NRGBA{221, 236, 255, 255},
			hover: color.NRGBA{37, 41, 49, 255}, chip: color.NRGBA{43, 47, 56, 255}, hi: color.NRGBA{77, 151, 242, 45},
			key: color.NRGBA{195, 158, 238, 255}, num: color.NRGBA{131, 190, 253, 255}, field: color.NRGBA{22, 24, 29, 255},
			padding: color.NRGBA{59, 94, 70, 255}, border: color.NRGBA{119, 91, 52, 255}, content: color.NRGBA{48, 78, 110, 255},
		}
	}
	return inspectPalette{
		bg: color.NRGBA{255, 255, 255, 255}, edge: color.NRGBA{220, 224, 231, 255}, fg: color.NRGBA{40, 46, 57, 255},
		dim: color.NRGBA{112, 120, 134, 255}, sel: color.NRGBA{226, 239, 255, 255}, selFg: color.NRGBA{30, 80, 147, 255},
		hover: color.NRGBA{244, 247, 251, 255}, chip: color.NRGBA{237, 240, 245, 255}, hi: color.NRGBA{66, 139, 233, 40},
		key: color.NRGBA{134, 68, 160, 255}, num: color.NRGBA{30, 101, 187, 255}, field: color.NRGBA{247, 248, 251, 255},
		padding: color.NRGBA{218, 239, 214, 255}, border: color.NRGBA{247, 222, 182, 255}, content: color.NRGBA{211, 232, 254, 255},
	}
}

func luminance(c color.Color) float64 {
	if c == nil {
		return 1
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	return (.2126*float64(n.R) + .7152*float64(n.G) + .0722*float64(n.B)) / 255
}
func withAlpha(c color.Color, a uint8) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = a
	return n
}
func init() { ggui.RegisterInspector(func() ggui.InspectorPanel { return &View{} }) }

// New returns a panel of its own, for a test or a host that installs it
// with SetOverlay rather than through App.Inspector.
func New() *View { return &View{} }

// Apply implements ggui.InspectorPanel.
func (in *View) Apply(o ggui.InspectorOptions) {
	in.dock, in.outlines = o.Dock, o.ShowOutlines
}

// Closed implements ggui.InspectorPanel.
func (in *View) Closed() bool { return in.closed }

// Frame implements ggui.InspectorPanel: what the next Paint shows.
func (in *View) Frame(fr *inspect.Frame) { in.frame = fr }

// reset forgets the session when the inspector closes: borrowed frame data,
// selection, folds, scratch buffers and the panel image. Docking, outlines,
// sizes and the chosen tab persist to the next open.

func (in *View) Reset() {
	in.cache.release()
	*in = View{dock: in.dock, outlines: in.outlines, width: in.width, height: in.height, split: in.split, tab: in.tab}
}

// Paint implements Overlay: the panel over the frame finish just recorded.
func (in *View) Paint(dst *ggui.Canvas) {
	if in.frame != nil {
		in.paint(dst, in.frame)
	}
}

func (in *View) find(fr *inspect.Frame) int {
	tr := fr.Nodes
	if in.sel.id != nil {
		for i := range tr {
			k := keyOf(&tr[i])
			if k.name == in.sel.name && k.id == in.sel.id {
				return i
			}
		}
		if in.sel.stable {
			return -1
		} // a removed keyed row must not select its neighbour
	}
	if in.sel.path != "" {
		for i := range tr {
			if tr[i].Path == in.sel.path && tr[i].Name == in.sel.name {
				return i
			}
		}
		return -1
	}
	loose := -1
	for i := range tr {
		e := &tr[i]
		if e.Name != in.sel.name || e.Depth != in.sel.depth {
			continue
		}
		if e.Rect == in.sel.rect {
			return i
		}
		if loose < 0 {
			loose = i
		}
	}
	return loose
}

func (in *View) folded(e *inspect.Node) bool { return in.collapsed[foldKey(keyOf(e))] }

// resize returns s with n zeroed elements, reusing its storage.
func resize[T any](s []T, n int) []T {
	s = slices.Grow(s[:0], n)[:n]
	clear(s)
	return s
}

// clamp keeps v within [lo, hi]; lo wins when lo > hi.
func clamp[T cmp.Ordered](v, lo, hi T) T {
	if v > hi {
		v = hi
	}
	if v < lo {
		v = lo
	}
	return v
}

// pick returns a when cond holds, else b.
func pick[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}

// num formats a measurement, as inspect.Num does.
func num(v float64) string { return inspect.Num(v) }

// nodes is the last painted frame's widgets, or none before the first paint.
func (in *View) nodes() []inspect.Node {
	if in.frame == nil {
		return nil
	}
	return in.frame.Nodes
}

// inspectFoldLimit bounds the collapsed map: folds of widgets that were not
// painted this frame are dropped once the map outgrows it.
const inspectFoldLimit = 128

// visible returns scratch storage valid until the next call.
func (in *View) visible(fr *inspect.Frame) []int {
	tr := fr.Nodes
	in.visibilityNext = in.visibilityNext[:0]
	in.matches = 0
	filter, folds := strings.ToLower(in.filter), 0
	hasFolds := len(in.collapsed) > 0
	for i := range tr {
		match := filter != "" && fr.Matches(i, filter)
		if match {
			in.matches++
		}
		folded := hasFolds && in.folded(&tr[i])
		if folded {
			folds++
		}
		in.visibilityNext = append(in.visibilityNext, inspectVisibility{tr[i].Depth, folded, match})
	}
	if slices.Equal(in.visibility, in.visibilityNext) && in.visibility != nil && in.visibilityFiltered == (in.filter != "") {
		return in.visibleRows
	}
	in.visibility, in.visibilityNext = in.visibilityNext, in.visibility
	in.visibilityFiltered = in.filter != ""
	if len(in.collapsed) > inspectFoldLimit && folds < len(in.collapsed) {
		in.pruneFolds(tr)
	}
	out := in.visibleRows[:0]
	defer func() { in.visibleRows = out }()
	if in.filter != "" {
		// A reverse pass propagates matches to parents in linear time, even
		// for deeply nested trees whose every name matches the filter.
		in.filterKeep = resize(in.filterKeep, len(tr))
		in.filterParents = resize(in.filterParents, len(tr))
		keep, parents := in.filterKeep, in.filterParents
		stack := in.filterStack[:0]
		defer func() { in.filterStack = stack }()
		for i, e := range tr {
			for len(stack) > 0 && tr[stack[len(stack)-1]].Depth >= e.Depth {
				stack = stack[:len(stack)-1]
			}
			parents[i] = -1
			if len(stack) > 0 {
				parents[i] = stack[len(stack)-1]
			}
			stack = append(stack, i)
			keep[i] = in.visibility[i].match
		}
		for i := len(tr) - 1; i >= 0; i-- {
			if keep[i] && parents[i] >= 0 {
				keep[parents[i]] = true
			}
		}
		for i, k := range keep {
			if k {
				out = append(out, i)
			}
		}
		return out
	}
	hideBelow := -1
	for i := range tr {
		e := &tr[i]
		if hideBelow >= 0 && e.Depth > hideBelow {
			continue
		}
		hideBelow = -1
		out = append(out, i)
		if in.folded(e) && inspect.HasChildren(tr, i) {
			hideBelow = e.Depth
		}
	}
	return out
}

// pruneFolds keeps only folds of widgets in tr. Fold keys hold widget
// instances, so a long session would otherwise pin every rebuilt widget.
func (in *View) pruneFolds(tr []inspect.Node) {
	kept := make(map[inspectKey]bool, len(in.collapsed))
	for i := range tr {
		if k := foldKey(keyOf(&tr[i])); in.collapsed[k] {
			kept[k] = true
		}
	}
	in.collapsed = kept
}

func (in *View) selectEntry(fr *inspect.Frame, i int) {
	if fr == nil || i < 0 || i >= len(fr.Nodes) {
		return
	}
	tr := fr.Nodes
	in.sel, in.pinned, in.reveal = keyOf(&tr[i]), true, true
	in.detailScroll, in.copied = 0, false
	for _, a := range inspect.Ancestors(tr, i) {
		delete(in.collapsed, foldKey(keyOf(&tr[a])))
	}
}
func (in *View) selection(dst *ggui.Canvas, fr *inspect.Frame) (int, []int) {
	tr := fr.Nodes
	sel := in.find(fr)
	pointer, hasPointer := dst.Pointer()
	if !in.pinned && hasPointer && !in.panel.Contains(pointer) {
		if hit := fr.Deepest(pointer); hit >= 0 {
			sel = hit
		}
	}
	if sel >= 0 && !in.pinned && in.filter == "" {
		for _, a := range inspect.Ancestors(tr, sel) {
			delete(in.collapsed, foldKey(keyOf(&tr[a])))
		}
	}
	if in.branch != 0 && sel >= 0 {
		if in.branch < 0 {
			if inspect.HasChildren(tr, sel) && !in.folded(&tr[sel]) {
				in.act(inspectChip{act: inspectCollapse, key: keyOf(&tr[sel])})
			} else if a := inspect.Ancestors(tr, sel); len(a) > 0 {
				sel = a[0]
			}
		} else if inspect.HasChildren(tr, sel) {
			if in.folded(&tr[sel]) {
				delete(in.collapsed, foldKey(keyOf(&tr[sel])))
			} else {
				sel++
			}
		}
		in.selectEntry(fr, sel)
	}
	in.branch = 0
	shown := in.visible(fr)
	if in.move != 0 && len(shown) > 0 {
		at := slices.Index(shown, sel)
		if at < 0 {
			at = pick(in.move < 0, len(shown), -1)
		}
		sel = shown[clamp(at+in.move, 0, len(shown)-1)]
		in.selectEntry(fr, sel)
	}
	in.move = 0
	if sel >= 0 {
		next := keyOf(&tr[sel])
		if foldKey(next) != foldKey(in.sel) {
			in.reveal = true
			in.detailScroll, in.layoutScroll = 0, 0
			in.copied = false
		}
		in.sel = next
	}
	return sel, shown
}

// frameRate counts the frames painted in the last second and tracks the
// longest gap between frames in a sliding 10-second window so "never idle"
// regressions remain visible even after an earlier idle stretch.
type frameRate struct {
	stamps     []time.Time
	stampHead  int
	stampCount int
	last       time.Time
	gaps       []frameGap
	gapHead    int
	gapCount   int
}

type frameGap struct {
	at  time.Time
	gap time.Duration
}

func (f *frameRate) pushStamp(t time.Time) {
	if f.stampCount == len(f.stamps) {
		nextCap := max(len(f.stamps)*2, 64)
		buf := make([]time.Time, nextCap)
		n1 := copy(buf, f.stamps[f.stampHead:])
		copy(buf[n1:], f.stamps[:f.stampHead])
		f.stamps = buf
		f.stampHead = 0
	}
	idx := (f.stampHead + f.stampCount) % len(f.stamps)
	f.stamps[idx] = t
	f.stampCount++
}

func (f *frameRate) pushGap(g frameGap) {
	if f.gapCount == len(f.gaps) {
		nextCap := max(len(f.gaps)*2, 64)
		buf := make([]frameGap, nextCap)
		n1 := copy(buf, f.gaps[f.gapHead:])
		copy(buf[n1:], f.gaps[:f.gapHead])
		f.gaps = buf
		f.gapHead = 0
	}
	idx := (f.gapHead + f.gapCount) % len(f.gaps)
	f.gaps[idx] = g
	f.gapCount++
}

// count records a frame at now and returns how many fell in the second
// before it.
func (f *frameRate) count(now time.Time) int {
	if !f.last.IsZero() && now.After(f.last) {
		f.pushGap(frameGap{at: now, gap: now.Sub(f.last)})
	}
	f.last = now
	f.pushStamp(now)
	for f.stampCount > 0 && now.Sub(f.stamps[f.stampHead]) >= time.Second {
		f.stampHead++
		if f.stampHead == len(f.stamps) {
			f.stampHead = 0
		}
		f.stampCount--
	}
	for f.gapCount > 0 && now.Sub(f.gaps[f.gapHead].at) > 10*time.Second {
		f.gapHead++
		if f.gapHead == len(f.gaps) {
			f.gapHead = 0
		}
		f.gapCount--
	}
	return f.stampCount
}

// maxGap returns the longest inter-frame gap observed over the last 10 seconds.
func (f *frameRate) maxGap(now time.Time) time.Duration {
	var best time.Duration
	for i := range f.gapCount {
		idx := f.gapHead + i
		if idx >= len(f.gaps) {
			idx -= len(f.gaps)
		}
		g := f.gaps[idx]
		if now.Sub(g.at) <= 10*time.Second && g.gap > best {
			best = g.gap
		}
	}
	return best
}

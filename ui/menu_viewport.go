package ui

import (
	"math"
	"sort"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// menuRowsProvider exposes the row geometry needed for keyboard reveal
// and submenu culling. A lazy context menu has no column until it opens.
type menuRowsProvider interface {
	ggui.Widget
	menuColumn() *menuColumn
}

type menuColumnCacheKey struct {
	minW, maxW       float64
	fill             bool
	inert            bool
	theme            *theme.Theme
	envText          ggui.TextStyle
	scale, textScale float64
	fontGen          uint64
	dir              ggui.TextDirection
	lang             string
}

func (k menuColumnCacheKey) same(o menuColumnCacheKey) bool {
	return k.minW == o.minW && k.maxW == o.maxW && k.fill == o.fill && k.inert == o.inert &&
		k.theme == o.theme && k.envText.Equal(o.envText) && k.scale == o.scale &&
		k.textScale == o.textScale && k.fontGen == o.fontGen && k.dir == o.dir && k.lang == o.lang
}

// menuColumn stacks a menu's entries at one width: the widest entry's,
// within what its constraints allow. A Column would stretch them to all
// the room there is, and a panel as wide as its entries has none to give.
type menuColumn struct {
	widgetseal.Impl
	entries   []ggui.Widget
	groups    rowGroups
	sizes     []ggui.Size
	tops      []float64
	fill      bool // take all the width there is, as a Select's list does
	cacheable bool // true when entries are static (e.g. Select rows) and safe to cache across passes
	laidValid bool
	laidKey   menuColumnCacheKey
	laidSize  ggui.Size
}

func (col *menuColumn) menuColumn() *menuColumn { return col }

func newMenuColumn(entries []ggui.Widget) *menuColumn {
	return &menuColumn{entries: entries, groups: make(rowGroups, len(entries)), sizes: make([]ggui.Size, len(entries)), tops: make([]float64, len(entries))}
}

// menuEntryWidthIndependent reports whether e's internal layout and height are
// unchanged when widened from its loose natural width to the column width w.
func menuEntryWidthIndependent(e ggui.Widget) bool {
	switch e := e.(type) {
	case *menuItemWidget:
		return e.sub == nil && e.slider == nil
	case *menuDivider, *menuLabelWidget:
		return true
	default:
		return false
	}
}

func (col *menuColumn) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if col.cacheable {
		envText := env.Text()
		envText.Color = nil
		key := menuColumnCacheKey{
			minW: c.MinW, maxW: c.MaxW, fill: col.fill, inert: env.Inert(),
			theme: themeOf(env), envText: envText,
			scale: ggui.CurrentScale(), textScale: env.TextScale(),
			fontGen: ggui.InternalFontGeneration(widgetseal.Token{}),
			dir:     env.Direction(),
			lang:    env.Language(),
		}
		if col.laidValid && key.same(col.laidKey) {
			return c.Constrain(col.laidSize)
		}
		col.laidKey = key
		col.laidValid = false
	}
	w := c.MaxW
	measured := false
	if c.MinW < c.MaxW && !(col.fill && c.MaxW < ggui.Unbounded) {
		measured = true
		w = 0
		for i, e := range col.entries {
			sz := ggui.MeasureWidget(e, ggui.Constraints{MaxW: c.MaxW, MaxH: ggui.Unbounded}, env)
			col.sizes[i] = sz
			w = max(w, sz.W)
		}
		w = clamp(w, c.MinW, c.MaxW)
	}
	h := 0.0
	for i, e := range col.entries {
		col.tops[i] = h
		if !measured || !menuEntryWidthIndependent(e) {
			col.sizes[i] = ggui.MeasureWidget(e, ggui.Constraints{MinW: w, MaxW: w, MaxH: ggui.Unbounded}, env)
		} else {
			col.sizes[i].W = w
		}
		h += col.sizes[i].H
	}
	if col.cacheable {
		col.laidSize = ggui.Sz(w, h)
		col.laidValid = true
	}
	return c.Constrain(ggui.Sz(w, h))
}

func (col *menuColumn) Paint(dst *ggui.Canvas, r ggui.Rect) {
	n := len(col.entries)
	if n == 0 {
		return
	}
	visible := dst.Visible(r)
	first, visBot := 0, math.Inf(1)
	if visible.Empty() {
		// Headless probes keep emitting semantics past the window edge.
		if dst != nil && dst.Image != nil {
			first = n
		}
	} else {
		visTop := visible.Origin.Y - r.Origin.Y
		visBot = visTop + visible.Size.H
		if visTop > 0 {
			first = sort.Search(n, func(i int) bool {
				return col.tops[i]+col.sizes[i].H > visTop
			})
		}
	}
	rows := col.groups.begin(dst)
	for i := first; i < n; i++ {
		top := col.tops[i]
		if top >= visBot {
			break
		}
		at := ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+top), ggui.Sz(r.Size.W, col.sizes[i].H))
		rows.paint(dst, i, col.entries[i], at)
	}
	rows.finish(dst)
}

// menuBody is a menu panel's content: the column of entries, at least as
// wide as a fitted panel's minimum. A column taller than the room the popup
// has scrolls in it.
type menuBody struct {
	widgetseal.Impl
	m       *MenuWidget
	content menuRowsProvider

	scroll     *widget.ScrollWidget // around scrolled
	scrolled   menuRowsProvider
	ctrl       widget.ScrollController
	offset     *ggui.StateValue[float64]
	env        ggui.Env
	pad        ggui.EdgeInsets // the padding a scrolled column moves through: the panel's, and at the right the bar's lane
	beyond     float64         // how much of the lane is more than the panel's padding
	natural    float64         // the height of the whole column
	lastH      float64         // viewport height of the last scrolling paint
	revealed   int             // the row the keyboard last scrolled to, or -1
	needReveal bool            // explicit keyboard movement asked to reveal m.current
}

// menuScrollContent keeps a scrolled menu column at the scroll viewport's
// full width instead of letting widget.Scroll's loose child measurement shrink
// row highlights, hit targets, dividers, and trailing marks to the longest
// entry's natural width.
type menuScrollContent struct {
	widgetseal.Impl
	child menuRowsProvider
	pad   *ggui.EdgeInsets // the panel's, around child
}

func (w menuScrollContent) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if c.MaxW < ggui.Unbounded {
		c.MinW = c.MaxW
	}
	h, v := w.pad.Horizontal(), w.pad.Vertical()
	c.MinW, c.MaxW = max(0, c.MinW-h), max(0, c.MaxW-h)
	c.MinH, c.MaxH = max(0, c.MinH-v), max(0, c.MaxH-v)
	size := ggui.MeasureWidget(w.child, c, env)
	return ggui.Sz(size.W+h, size.H+v)
}

func (w menuScrollContent) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(w.child, ggui.Rct(ggui.Pt(r.Origin.X+w.pad.Left, r.Origin.Y+w.pad.Top), ggui.Sz(r.Size.W-w.pad.Horizontal(), r.Size.H-w.pad.Vertical())))
}

// rewind goes back to the first entry, for a menu that opens again.
func (b *menuBody) rewind() {
	b.m.needRewind = false
	b.revealed = -1
	b.needReveal = false
	b.lastH = 0
	b.scroll = nil
	b.scrolled = nil
	b.ctrl = widget.ScrollController{}
	if reactive.Peek(b.offset) != 0 {
		reactive.Set(b.offset, 0)
	}
}

func (b *menuBody) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	m := b.m
	if m.fit && !m.widthSet {
		// A context menu or a menubar's menu is at least 144 wide, and a
		// submenu 96.
		t := themeOf(env)
		least := t.Space * pick(m.parent != nil, 12.0, 18.0)
		c.MinW = max(c.MinW, min(least-t.PanelPad.Horizontal(), c.MaxW))
	} else if c.MaxW < ggui.Unbounded {
		c.MinW = c.MaxW
	}
	if b.content == nil {
		return c.Constrain(ggui.Size{})
	}
	room := c
	room.MaxH = ggui.Unbounded
	size := ggui.MeasureWidget(b.content, room, env)
	t := themeOf(env)
	b.env, b.pad = menuLookOf(t, env).bar(env), t.PanelPad
	b.pad.Right = widget.InternalScrollLane(b.env, t.PanelPad.Right, widgetseal.Token{})
	b.beyond = b.pad.Right - t.PanelPad.Right
	if b.beyond > 0 && size.H > c.MaxH+selectScrollTolerance && c.MaxH >= t.Space {
		// It scrolls: the panel is wider by what the bar takes, or where it
		// cannot be, the rows are narrower.
		room.MaxW = max(0, room.MaxW-b.beyond)
		room.MinW = min(room.MinW, room.MaxW)
		size = ggui.MeasureWidget(b.content, room, env)
		size.W += b.beyond
	}
	b.natural = size.H
	return c.Constrain(size)
}

func (b *menuBody) Paint(dst *ggui.Canvas, r ggui.Rect) {
	m := b.m
	if m.refocus && m.parent == nil {
		m.refocus = false
		if m.popupKeys != nil {
			dst.RequestFocus(m.popupKeys)
		} else if m.keys != nil {
			dst.RequestFocus(m.keys)
		}
	}
	if dst.TakesInput() {
		m.settle()
	}
	m.updateActiveRows()
	switch {
	case b.content == nil:
	case b.natural <= r.Size.H+selectScrollTolerance, r.Size.H < themeOf(b.env).Space:
		// It fits, or has no room to show anything by scrolling: a button
		// that fills its window leaves its menu none.
		b.lastH = 0
		dst.Paint(b.content, r)
	default:
		if b.scroll == nil || b.scrolled != b.content {
			b.ctrl = widget.ScrollController{}
			b.scroll = widget.Scroll(menuScrollContent{child: b.content, pad: &b.pad}).BindOffset(b.offset).Controller(&b.ctrl)
			b.scrolled = b.content
		}
		b.scroll.InternalLane(b.pad.Right, widgetseal.Token{})
		if dst.TakesInput() {
			b.reveal(r.Size.H)
		}
		// The panel's padding scrolls too, so that rows go to its edges and
		// the bar is beside them rather than over them.
		outer := ggui.Rct(ggui.Pt(r.Origin.X-b.pad.Left, r.Origin.Y-b.pad.Top), ggui.Sz(r.Size.W+b.pad.Horizontal()-b.beyond, r.Size.H+b.pad.Vertical()))
		dst.InternalMeasureChild(widgetseal.Token{}, b.scroll, ggui.Tight(outer.Size), b.env)
		if dst.TakesInput() && b.closeCulledSub(r.Size.H) {
			m.updateActiveRows()
		}
		dst.Paint(b.scroll, outer)
	}
}

// closeCulledSub closes an open submenu whose anchor row scrolled out of the
// visible viewport, preventing keyboard input from staying routed to a hidden
// submenu panel.
func (b *menuBody) closeCulledSub(height float64) bool {
	m := b.m
	shown := m.showing()
	if shown == nil {
		return false
	}
	col := b.content.menuColumn()
	if col == nil {
		return false
	}
	off := reactive.Peek(b.offset)
	if math.IsNaN(off) {
		off = 0
	}
	for i, e := range col.entries {
		if e != ggui.Widget(shown) {
			continue
		}
		top, bottom := col.tops[i], col.tops[i]+col.sizes[i].H
		if bottom <= off-b.pad.Top || top >= off+height+b.pad.Bottom {
			m.closeSub()
			return true
		}
		return false
	}
	return false
}

// reveal scrolls to the row the keyboard moved to. The pointer has its row
// under it already.
func (b *menuBody) reveal(height float64) {
	m := b.m
	limit := max(0, b.natural-height)
	cur := reactive.Peek(b.offset)
	if math.IsNaN(cur) {
		cur = 0
	}
	offset := clamp(cur, 0, limit)
	resized := b.lastH > 0 && height != b.lastH
	b.lastH = height
	if m.pointed || m.current < 0 || m.current >= len(m.items) {
		b.revealed, b.needReveal = -1, false
	} else if col := b.content.menuColumn(); col != nil && (m.current != b.revealed || b.needReveal || resized) {
		b.revealed, b.needReveal = m.current, false
		row := m.items[m.current]
		for i, e := range col.entries {
			if e != ggui.Widget(row) {
				continue
			}
			top, bottom := col.tops[i], col.tops[i]+col.sizes[i].H
			switch {
			case top < offset:
				offset = top
			case bottom > offset+height:
				offset = bottom - height
			}
			// What stands before the first row or after the last comes with it,
			// provided the row itself stays inside the viewport.
			if m.current == 0 && bottom <= height {
				offset = 0
			} else if m.current == len(m.items)-1 && top >= limit {
				offset = limit
			}
			break
		}
		// Cancel any in-flight wheel easing animation so ScrollWidget.Layout's
		// phys.step does not overwrite the keyboard jump on this frame.
		b.ctrl.JumpTo(offset)
	}
	if cur := reactive.Peek(b.offset); math.IsNaN(cur) || offset != cur {
		reactive.Set(b.offset, offset)
	}
}

// lazyEntries is a ContextMenuFunc's panel content, nothing until built.
type lazyEntries struct {
	widgetseal.Impl
	col menuRowsProvider
}

func (e *lazyEntries) menuColumn() *menuColumn {
	if e.col == nil {
		return nil
	}
	return e.col.menuColumn()
}

func (e *lazyEntries) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	if e.col == nil {
		return cs.Constrain(ggui.Size{})
	}
	return ggui.MeasureWidget(e.col, cs, env)
}

func (e *lazyEntries) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if e.col != nil {
		dst.Paint(e.col, r)
	}
}

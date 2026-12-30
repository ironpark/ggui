package ui

import (
	"math"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/internal/markdown"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// MarkdownFinder indexes and navigates case-insensitive text matches across a
// MarkdownPage (including offscreen blocks in tall documents). Its zero value
// is ready to pass to MarkdownPage.
type MarkdownFinder struct {
	scroll widget.ScrollController
	area   *widget.SelectionAreaWidget
	md     *MarkdownWidget
	blocks []mdFindBlock

	syncedMD    *MarkdownWidget
	syncedGen   uint64
	detailsSigs []*ggui.StateValue[bool]
	detailsOpen []bool
	matchNeedle string
	matchGen    uint64
	matchValid  bool

	needle  string
	matches []mdFindMatch
	cur     int

	pending    *mdFindMatch
	tries      int
	scrollRect ggui.Rect
	docOrigin  ggui.Point
	serial     int

	rev *ggui.StateValue[int]
}

type mdFindBlock struct {
	idx    int
	chunks []mdFindChunk
}

type mdFindChunk struct {
	text       string
	lower      string
	selectable bool
	visible    func() bool
}

type mdFindMatch struct {
	block      int
	areaN      int
	totalAreaN int
	offset     int
}

// NewMarkdownFinder creates a MarkdownFinder ready for MarkdownPage.
func NewMarkdownFinder() *MarkdownFinder {
	return &MarkdownFinder{cur: -1}
}

// MarkdownPage renders md inside a scrolling, max-width-880 centered page with
// a single SelectionArea and optional in-page search wired to f.
func MarkdownPage(md *MarkdownWidget, f *MarkdownFinder) ggui.Widget {
	if md == nil {
		return ggui.Empty()
	}
	md.OwnSelectionArea(false)
	page := widget.Box(md).MaxWidth(880)
	if f == nil {
		scroll := widget.Scroll(widget.Align(widget.Padding(page, 28, 36, 48, 36)).Top()).AutoHide()
		return widget.Box(widget.SelectionArea(scroll)).Fill(theme.Bg)
	}
	f.md = md
	tracked := &mdFindTrack{child: md, finder: f}
	scroll := widget.Scroll(widget.Align(widget.Padding(widget.Box(tracked).MaxWidth(880), 28, 36, 48, 36)).Top()).
		AutoHide().
		Controller(&f.scroll)
	scrollWrap := &mdRectObserver{
		child: scroll,
		onRect: func(r ggui.Rect) {
			f.scrollRect = r
		},
	}
	area := widget.SelectionArea(scrollWrap)
	f.area = area
	after := &mdAfterPaint{fn: f.painted}
	return widget.Box(widget.Stack(area, after).Expand()).Fill(theme.Bg)
}

// Version returns a reactive counter that increments whenever the indexed
// document updates.
func (f *MarkdownFinder) Version() ggui.Readable[int] {
	if f.rev == nil {
		f.rev = ggui.State(0)
	}
	return f.rev
}

// ScrollOffset returns the current vertical scroll offset of the Markdown page.
func (f *MarkdownFinder) ScrollOffset() float64 { return f.scroll.Offset() }

// Query starts or updates an incremental search for needle top-to-bottom across
// the rendered Markdown document. Returns 1-based match index and total count.
func (f *MarkdownFinder) Query(needle string) (at, count int) {
	if needle == "" {
		f.EndFind()
		return 0, 0
	}
	prevNeedle := f.needle
	prevValid := f.cur >= 0 && f.cur < len(f.matches)
	var prevMatch mdFindMatch
	if prevValid {
		prevMatch = f.matches[f.cur]
	}
	f.needle = needle
	f.ensureMatches()
	if len(f.matches) == 0 {
		f.cur = -1
		f.pending = nil
		f.clearSelection()
		ggui.RepaintAll()
		return 0, 0
	}
	if prevNeedle == "" || !prevValid {
		f.cur = 0
	} else {
		f.cur = 0
		for i, m := range f.matches {
			if m.block > prevMatch.block || (m.block == prevMatch.block && m.offset >= prevMatch.offset) {
				f.cur = i
				break
			}
		}
	}
	f.queueCurrent()
	return f.cur + 1, len(f.matches)
}

// Step advances to the next (forward == true) or previous match with wrap-around.
func (f *MarkdownFinder) Step(forward bool) (at, count int) {
	if f.needle == "" {
		return 0, 0
	}
	f.ensureMatches()
	if len(f.matches) == 0 {
		f.cur = -1
		return 0, 0
	}
	if f.cur < 0 || f.cur >= len(f.matches) {
		if forward {
			f.cur = 0
		} else {
			f.cur = len(f.matches) - 1
		}
	} else if forward {
		f.cur = (f.cur + 1) % len(f.matches)
	} else {
		f.cur = (f.cur - 1 + len(f.matches)) % len(f.matches)
	}
	f.queueCurrent()
	return f.cur + 1, len(f.matches)
}

// Find starts a new search when needle changes, or steps when repeated.
func (f *MarkdownFinder) Find(needle string, forward bool) (at, count int) {
	if needle == "" {
		f.EndFind()
		return 0, 0
	}
	if needle != f.needle {
		return f.Query(needle)
	}
	return f.Step(forward)
}

// Refresh recomputes matches for the active needle against current blocks.
func (f *MarkdownFinder) Refresh() (at, count int) {
	if f.needle == "" {
		return 0, 0
	}
	f.matchValid = false
	f.ensureMatches()
	if len(f.matches) == 0 {
		f.cur = -1
		f.clearSelection()
		return 0, 0
	}
	if f.cur < 0 || f.cur >= len(f.matches) {
		f.cur = 0
	}
	return f.cur + 1, len(f.matches)
}

// EndFind clears active find state, pending jumps, and selection highlight.
func (f *MarkdownFinder) EndFind() {
	f.needle = ""
	f.matches = nil
	f.matchValid = false
	f.cur = -1
	f.pending = nil
	f.tries = 0
	f.clearSelection()
	ggui.RepaintAll()
}

func (f *MarkdownFinder) detailsChanged() bool {
	if len(f.detailsOpen) != len(f.detailsSigs) {
		return true
	}
	for i, sig := range f.detailsSigs {
		open := sig != nil && reactive.Peek(sig)
		if open != f.detailsOpen[i] {
			return true
		}
	}
	return false
}

func (f *MarkdownFinder) snapshotDetails() {
	if cap(f.detailsOpen) < len(f.detailsSigs) {
		f.detailsOpen = make([]bool, len(f.detailsSigs))
	} else {
		f.detailsOpen = f.detailsOpen[:len(f.detailsSigs)]
	}
	for i, sig := range f.detailsSigs {
		f.detailsOpen[i] = sig != nil && reactive.Peek(sig)
	}
}

func (f *MarkdownFinder) ensureMatches() {
	f.syncIndex()
	if f.matchValid && f.matchNeedle == f.needle && f.matchGen == f.syncedGen && !f.detailsChanged() {
		return
	}
	f.matches = computeMDFindMatches(f.blocks, f.needle)
	f.matchNeedle = f.needle
	f.matchGen = f.syncedGen
	f.snapshotDetails()
	f.matchValid = true
}

func (f *MarkdownFinder) syncIndex() {
	if f.md == nil || f.md.doc == nil {
		return
	}
	gen := f.md.docGen
	if f.md == f.syncedMD && gen == f.syncedGen && gen != 0 {
		return
	}
	views := f.md.doc.views
	blocks := make([]mdFindBlock, len(views))
	clear(f.detailsSigs)
	f.detailsSigs = f.detailsSigs[:0]
	for i, v := range views {
		var chunks []mdFindChunk
		collectFindChunks(v.block, v.w, nil, &chunks, &f.detailsSigs)
		blocks[i] = mdFindBlock{idx: i, chunks: chunks}
	}
	f.blocks = blocks
	f.syncedMD = f.md
	f.syncedGen = gen
	f.matchValid = false
}

func appendFindChunk(out *[]mdFindChunk, txt string, selectable bool, vis func() bool) {
	*out = append(*out, mdFindChunk{
		text:       txt,
		lower:      strings.ToLower(txt),
		selectable: selectable,
		visible:    vis,
	})
}

func collectFindChunks(b markdown.Block, w mdBlock, vis func() bool, out *[]mdFindChunk, detailsSigs *[]*ggui.StateValue[bool]) {
	switch b.Kind {
	case markdown.Paragraph, markdown.Heading:
		txt := markdown.PlainText(b.Inlines)
		if txt != "" {
			appendFindChunk(out, txt, true, vis)
		}
	case markdown.ThematicBreak:
		if b.Info != "" {
			appendFindChunk(out, b.Info, true, vis)
		}
	case markdown.CodeBlock:
		if b.Code != "" {
			appendFindChunk(out, b.Code, false, vis)
		}
	case markdown.MathBlock:
		if b.Code != "" {
			appendFindChunk(out, b.Code, true, vis)
		}
	case markdown.Table:
		for _, cell := range b.Header {
			if txt := markdown.PlainText(cell); txt != "" {
				appendFindChunk(out, txt, true, vis)
			}
		}
		for _, row := range b.Rows {
			for _, cell := range row {
				if txt := markdown.PlainText(cell); txt != "" {
					appendFindChunk(out, txt, true, vis)
				}
			}
		}
	case markdown.Quote:
		var childViews []mdView
		if q, ok := w.(*mdQuote); ok && q.body != nil {
			childViews = q.body.views
		}
		for i, ch := range b.Children {
			var cw mdBlock
			if i < len(childViews) {
				cw = childViews[i].w
			}
			collectFindChunks(ch, cw, vis, out, detailsSigs)
		}
	case markdown.List:
		var items []*mdItem
		if l, ok := w.(*mdList); ok {
			items = l.items
		}
		for i, it := range b.Children {
			var childViews []mdView
			if i < len(items) && items[i].body != nil {
				childViews = items[i].body.views
			}
			for j, ch := range it.Children {
				var cw mdBlock
				if j < len(childViews) {
					cw = childViews[j].w
				}
				collectFindChunks(ch, cw, vis, out, detailsSigs)
			}
		}
	case markdown.Details:
		if b.Info != "" {
			appendFindChunk(out, b.Info, false, vis)
		}
		var subVis func() bool = vis
		var childViews []mdView
		if d, ok := w.(*mdDetails); ok {
			openSig := d.open
			if openSig != nil {
				*detailsSigs = append(*detailsSigs, openSig)
			}
			parentVis := vis
			subVis = func() bool {
				if parentVis != nil && !parentVis() {
					return false
				}
				return openSig != nil && reactive.Peek(openSig)
			}
			if d.body != nil {
				childViews = d.body.views
			}
		}
		for i, ch := range b.Children {
			var cw mdBlock
			if i < len(childViews) {
				cw = childViews[i].w
			}
			collectFindChunks(ch, cw, subVis, out, detailsSigs)
		}
	case markdown.FootnoteList:
		for _, it := range b.Children {
			for _, ch := range it.Children {
				collectFindChunks(ch, nil, vis, out, detailsSigs)
			}
		}
	}
}

func computeMDFindMatches(blocks []mdFindBlock, needle string) []mdFindMatch {
	lowNeedle := strings.ToLower(needle)
	if lowNeedle == "" {
		return nil
	}
	var out []mdFindMatch
	totalAreaN := 0
	for bi, blk := range blocks {
		areaN := 0
		offset := 0
		for _, ch := range blk.chunks {
			if ch.visible != nil && !ch.visible() {
				continue
			}
			low := ch.lower
			if low == "" && ch.text != "" {
				low = strings.ToLower(ch.text)
			}
			pos := 0
			for pos <= len(low)-len(lowNeedle) {
				idx := strings.Index(low[pos:], lowNeedle)
				if idx < 0 {
					break
				}
				abs := pos + idx
				matchArea := -1
				matchTotal := -1
				if ch.selectable {
					matchArea = areaN
					areaN++
					matchTotal = totalAreaN
					totalAreaN++
				}
				out = append(out, mdFindMatch{
					block:      bi,
					areaN:      matchArea,
					totalAreaN: matchTotal,
					offset:     offset + abs,
				})
				pos = abs + len(lowNeedle)
			}
			offset += len(ch.text) + 1
		}
	}
	return out
}

func (f *MarkdownFinder) queueCurrent() {
	m := f.matches[f.cur]
	f.pending = &m
	f.tries = 0
	ggui.RepaintAll()
}

func (f *MarkdownFinder) clearSelection() {
	if f.area == nil {
		return
	}
	f.area.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerDown, Button: ggui.MouseButtonLeft})
}

func (f *MarkdownFinder) painted(dst *ggui.Canvas) {
	if dst != nil && !dst.TakesInput() {
		return
	}
	defer func() { f.serial++ }()
	p := f.pending
	if p == nil || f.area == nil || f.md == nil || f.md.doc == nil {
		return
	}
	if p.block < 0 || p.block >= len(f.md.doc.rects) {
		f.pending = nil
		return
	}
	rc := f.md.doc.rects[p.block]
	blockRect := ggui.Rct(f.docOrigin.Add(rc.Origin), rc.Size)
	if p.areaN >= 0 {
		if box, ok := f.area.Find(f.needle, math.Inf(-1), p.totalAreaN); ok {
			f.scrollToRect(box)
			f.pending = nil
			return
		}
	}
	f.scrollToRect(blockRect)
	if f.tries++; f.tries < 4 {
		ggui.RepaintAll()
	} else {
		f.pending = nil
	}
}

func (f *MarkdownFinder) scrollToRect(target ggui.Rect) {
	if f.scrollRect.Size.H <= 0 {
		return
	}
	top := f.scrollRect.Origin.Y
	bot := top + f.scrollRect.Size.H
	if target.Origin.Y >= top && target.Origin.Y+target.Size.H <= bot {
		return
	}
	cur := f.scroll.Offset()
	delta := target.Origin.Y - top - f.scrollRect.Size.H/3
	f.scroll.JumpTo(max(0, cur+delta))
}

type mdFindTrack struct {
	widgetseal.Impl
	child  *MarkdownWidget
	finder *MarkdownFinder
}

func (t *mdFindTrack) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return t.child.Layout(c, env)
}

func (t *mdFindTrack) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t.finder.docOrigin = r.Origin
	dst.Paint(t.child, r)
}

type mdRectObserver struct {
	widgetseal.Impl
	child  ggui.Widget
	onRect func(ggui.Rect)
}

func (o *mdRectObserver) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(o.child, c, env)
}

func (o *mdRectObserver) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if o.onRect != nil {
		o.onRect(r)
	}
	dst.Paint(o.child, r)
}

type mdAfterPaint struct {
	widgetseal.Impl
	fn func(*ggui.Canvas)
}

func (a *mdAfterPaint) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(ggui.Size{})
}

func (a *mdAfterPaint) Paint(dst *ggui.Canvas, _ ggui.Rect) {
	if a.fn != nil {
		a.fn(dst)
	}
}

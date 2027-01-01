package chat

import (
	"image/color"
	"math"
	"slices"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/sumtree"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// MessageEntry is a stable transcript row. Content can be a Message, Marker,
// loading control or any widget. Anchor starts a new conversational turn.
type MessageEntry struct {
	ID      string
	Content ggui.Widget
	Anchor  bool
}
type ScrollPosition string

const (
	ScrollStart      ScrollPosition = "start"
	ScrollEnd        ScrollPosition = "end"
	ScrollLastAnchor ScrollPosition = "last-anchor"
)

type ScrollAlignment string

const (
	ScrollAlignStart   ScrollAlignment = "start"
	ScrollAlignCenter  ScrollAlignment = "center"
	ScrollAlignEnd     ScrollAlignment = "end"
	ScrollAlignNearest ScrollAlignment = "nearest"
)

// TranscriptPosition survives history prepends and height changes by naming
// the top visible row and the offset within it rather than only a pixel value.
type TranscriptPosition struct {
	MessageID string
	Offset    float64
	Following bool
}
type TranscriptVisibility struct {
	CurrentAnchorID              string
	VisibleMessageIDs            []string
	CanScrollStart, CanScrollEnd bool
}

type scrollerMeasureKey struct {
	width            float64
	scale, textScale float64
	fontGen          uint64
	theme            *theme.Theme
	envText          ggui.TextStyle
}

const defaultMessageEstimate = 64.0

// The slot and its group survive prepends, but leave with the message.
type messageSlot struct {
	ggui.SlotScope
	id string
}

func (s *messageSlot) InternalGroupKey(widgetseal.Token) any { return s.id }

// MessageScrollerWidget owns viewport behavior, never message storage or I/O.
// Keep it alive across transcript updates. AutoScroll defaults to false; the
// first nonempty transcript opens at the end without painting at the wrong edge.
type MessageScrollerWidget struct {
	widgetseal.Impl
	props                                                         property.Owner
	inter                                                         ggui.Interactive
	words                                                         *ui.Strings // the Strings of the last layout
	source                                                        ggui.Readable[[]MessageEntry]
	lastSrcVer                                                    uint64
	hasSrcVer                                                     bool
	rows                                                          []MessageEntry
	idToIdx                                                       map[string]int
	rowSlots                                                      map[string]*messageSlot // allocated on first measurement, retained across history prepends
	extents                                                       sumtree.ExtentTree
	rowMeasGen                                                    []uint32
	rowH                                                          []float64 // -1 when unmeasured; mirrors extents measured sizes for O(1) reads
	measureGen                                                    uint32
	measureKey                                                    scrollerMeasureKey
	laid                                                          []bool // which rows were laid out since the last Layout; one that was not may have been built again and is not to be painted
	estHeight                                                     float64
	laidGap                                                       float64
	laidWidth                                                     float64
	offset, total, viewport, height, gap, margin, peek, threshold float64
	opening                                                       ScrollPosition
	opened, auto, following                                       bool
	anchor                                                        string
	rect                                                          ggui.Rect
	theme                                                         *theme.Theme
	env                                                           ggui.Env
	duration                                                      time.Duration
	animFrom, animTo                                              float64
	animStart                                                     time.Time
	// animFor is how long the move under way takes, and stepping that it
	// is a wheel's notch easing, which the next notch adds to.
	animFor                time.Duration
	stepping               bool
	toEnd                  bool // the move under way is ScrollToEnd's, to wherever the end is
	reduced                bool
	pendingID              string
	pendingAlign           ScrollAlignment
	restore                *TranscriptPosition
	visibility             TranscriptVisibility
	visScratch             []string
	onVisibility           func(TranscriptVisibility)
	startButton, endButton *ui.ButtonWidget
	pause                  func()
	// The scroll-to-edge buttons: their sizes, how far each has eased in,
	// and how long easing in and out takes.
	startSize, endSize   ggui.Size
	startShown, endShown ggui.Motion
	noStart, noEnd       bool // StartButton(false) and EndButton(false): the button is never offered
	noFade               bool // EndFade(false): the rows are cut at the end, not faded
	buttonIn, buttonOut  time.Duration
	fadeLen, buttonInset float64 // the faded end's length, and a button's distance from its edge
	// What paintRows paints into and reports to, and paintRows as a value,
	// so painting the rows behind a fade makes no closure a frame.
	rowsRect    ggui.Rect
	painting    *TranscriptVisibility
	paintRowsFn func(*ggui.Canvas)
}

// MessageScroller creates a transcript viewport over items, 320px tall, with
// three spaces between rows until Gap says otherwise. A round icon button
// eases in at an edge the reader has scrolled away from and scrolls back to it.
func MessageScroller(items ggui.Readable[[]MessageEntry]) *MessageScrollerWidget {
	property.Require(items, "chat.MessageScroller")
	s := &MessageScrollerWidget{
		source:    items,
		idToIdx:   map[string]int{},
		rowSlots:  map[string]*messageSlot{},
		estHeight: defaultMessageEstimate,
		height:    320,
		gap:       -1,
		peek:      64,
		threshold: 8,
		opening:   ScrollEnd,
		duration:  200 * time.Millisecond,
	}
	s.inter.Role = ggui.RoleGroup
	s.inter.AutoKey()
	s.pause = s.Pause
	s.paintRowsFn = s.paintRows
	s.startButton = ui.ButtonWith(&scrollEdgeGlyph{up: true}, func(ggui.UI) { s.ScrollToStart() }).Variant(scrollEdgeButton).Size(ui.ButtonIconSmall)
	s.endButton = ui.ButtonWith(&scrollEdgeGlyph{}, func(ggui.UI) { s.ScrollToEnd() }).Variant(scrollEdgeButton).Size(ui.ButtonIconSmall)
	return s
}

// scrollEdgeButton is the look of a transcript's scroll-to-edge button: the
// page's background inside a border, and the muted surface under the pointer.
var scrollEdgeButton = ui.NewVariant("message-scroller", func(t *theme.Theme) ui.ButtonStyle {
	return ui.ButtonStyle{Fill: t.Bg, Hover: t.Muted, Label: t.Fg, HoverLabel: t.Fg, Border: t.Border}
})

// The curves a scroll-to-edge button eases in and out along.
var (
	scrollButtonIn  = ggui.CubicBezier(.23, 1, .32, 1)
	scrollButtonOut = ggui.CubicBezier(.7, 0, .84, 0)
)

// scrollEdgeGlyph is the arrow on a scroll-to-edge button, pointing down to
// the end or up to the start.
type scrollEdgeGlyph struct {
	widgetseal.Impl
	up  bool
	env ggui.Env
	ink color.Color
}

func (g *scrollEdgeGlyph) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	t := themeOf(env)
	g.env, g.ink = env, controlkit.ColorOr(env.Text().Color, t.Fg)
	return cs.Constrain(ggui.Sz(t.IconSize, t.IconSize))
}

func (g *scrollEdgeGlyph) Paint(dst *ggui.Canvas, r ggui.Rect) {
	ui.PaintIcon(dst, g.env, icons.ArrowDown, r, g.ink, pick(g.up, math.Pi, 0))
}

// Key assigns this control an input identity. Configure it before mount.
func (s *MessageScrollerWidget) Key(k any) *MessageScrollerWidget { s.inter.SetKey(k); return s }

// HitID implements ggui.Identified.
func (s *MessageScrollerWidget) HitID() any { return s.inter.HitID() }

// Adopt implements ggui.Adopter.
func (s *MessageScrollerWidget) Adopt(prev any) {
	if p, ok := prev.(*MessageScrollerWidget); ok {
		s.inter.Adopt(&p.inter)
		return
	}
	s.inter.Adopt(prev)
}

// Name names the transcript for assistive technology.
func (s *MessageScrollerWidget) Name(v string) *MessageScrollerWidget { s.inter.SetName(v); return s }

// BindName follows a non-nil accessible-name reader.
func (s *MessageScrollerWidget) BindName(r ggui.Readable[string]) *MessageScrollerWidget {
	s.inter.BindName(r)
	return s
}

func (s *MessageScrollerWidget) Height(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.height)()
	s.height = max(0, v)
	return s
}
func (s *MessageScrollerWidget) Gap(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.gap)()
	s.gap = max(0, v)
	return s
}
func (s *MessageScrollerWidget) AutoScroll(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.auto)()
	defer property.Watch(&s.props, &s.following)()
	s.auto = v
	if !v {
		s.following = false
	}
	return s
}
func (s *MessageScrollerWidget) Opening(v ScrollPosition) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.opening)()
	s.opening = v
	return s
}
func (s *MessageScrollerWidget) ScrollMargin(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.margin)()
	s.margin = max(0, v)
	return s
}
func (s *MessageScrollerWidget) PreviousPeek(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.peek)()
	s.peek = max(0, v)
	return s
}
func (s *MessageScrollerWidget) EdgeThreshold(v float64) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.threshold)()
	s.threshold = max(0, v)
	return s
}

// StartButton says whether the button that scrolls to the start is offered
// once the reader has scrolled away from it, as it is until this says
// otherwise. A transcript that loads older messages as the reader nears its
// start has no use for it. ScrollToStart and Visibility are as before.
func (s *MessageScrollerWidget) StartButton(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.noStart)()
	s.noStart = !v
	return s
}

// EndButton says whether the button that scrolls to the end is offered once
// the reader has scrolled away from it, as it is until this says otherwise.
func (s *MessageScrollerWidget) EndButton(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.noEnd)()
	s.noEnd = !v
	return s
}

// EndFade says whether the rows fade out toward the end while there is more
// beyond it, as they do until this says otherwise. Without the fade they are
// cut at the edge, as where a line or a message field already marks it.
func (s *MessageScrollerWidget) EndFade(v bool) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.noFade)()
	s.noFade = !v
	return s
}
func (s *MessageScrollerWidget) Animation(d time.Duration) *MessageScrollerWidget {
	defer property.Watch(&s.props, &s.duration)()
	s.duration = max(0, d)
	return s
}
func (s *MessageScrollerWidget) OnVisibility(fn func(TranscriptVisibility)) *MessageScrollerWidget {
	s.onVisibility = fn
	return s
}
func (s *MessageScrollerWidget) Position() float64 { return s.offset }
func (s *MessageScrollerWidget) Visibility() TranscriptVisibility {
	v := s.visibility
	v.VisibleMessageIDs = slices.Clone(v.VisibleMessageIDs)
	return v
}
func (s *MessageScrollerWidget) limit() float64 { return max(0, s.total-s.viewport) }
func (s *MessageScrollerWidget) index(id string) int {
	if i, ok := s.idToIdx[id]; ok {
		return i
	}
	return -1
}

func (s *MessageScrollerWidget) rowStart(i int) float64 {
	st, _ := s.extents.Start(i)
	return st
}

func (s *MessageScrollerWidget) rowSize(i int) float64 {
	if i >= 0 && i < len(s.rowH) && s.rowH[i] >= 0 {
		return s.rowH[i]
	}
	return s.estHeight
}

// rowAtOffset returns the first row whose bottom (excluding its trailing gap)
// exceeds off, or len(s.rows) if none.
func (s *MessageScrollerWidget) rowAtOffset(off float64) int {
	n := len(s.rows)
	if n == 0 {
		return 0
	}
	i := s.extents.RowAt(off)
	if i < n {
		st, _ := s.extents.Start(i)
		if st+s.rowSize(i) <= off {
			i++
		}
	}
	return i
}

// clearTargets drops every queued scroll destination; the caller sets its own.
func (s *MessageScrollerWidget) clearTargets() { s.pendingID, s.restore, s.anchor = "", nil, "" }

// Pause releases output following and smooth scrolling, without moving the reader.
// Pause stops following the end, and a move a command began. A wheel's
// notch easing goes on: it is the reader's own scroll, and the input that
// pauses, a move of the pointer among it, comes while it eases.
func (s *MessageScrollerWidget) Pause() {
	s.following = false
	if !s.stepping {
		s.animStart = time.Time{}
	}
}
func (s *MessageScrollerWidget) jump(v float64, animate bool) {
	s.toEnd = false
	v = clamp(v, 0, s.limit())
	if animate && !s.reduced && s.duration > 0 {
		s.animFrom, s.animTo, s.animStart = s.offset, v, ggui.Now()
		s.animFor, s.stepping = s.duration, false
	} else {
		s.offset = v
		s.animStart, s.stepping = time.Time{}, false
	}
}
func (s *MessageScrollerWidget) ScrollToStart() {
	s.clearTargets()
	s.Pause()
	s.jump(0, true)
	ggui.Invalidate(s.env)
}
func (s *MessageScrollerWidget) ScrollToEnd() {
	s.clearTargets()
	s.following = s.auto
	s.jump(s.limit(), true)
	s.toEnd = true
	ggui.Invalidate(s.env)
}

// ScrollToMessage queues a target even before the first layout. A missing ID
// stays pending until it arrives; later commands replace the pending target.
func (s *MessageScrollerWidget) ScrollToMessage(id string, align ScrollAlignment) {
	s.Pause()
	s.clearTargets()
	s.pendingID, s.pendingAlign = id, align
	ggui.Invalidate(s.env)
}
func (s *MessageScrollerWidget) Save() TranscriptPosition {
	n := len(s.rows)
	if n == 0 {
		return TranscriptPosition{Following: s.following}
	}
	i := s.rowAtOffset(s.offset)
	if i < n {
		return TranscriptPosition{s.rows[i].ID, s.offset - s.rowStart(i), s.following}
	}
	return TranscriptPosition{Following: s.following}
}
func (s *MessageScrollerWidget) Restore(p TranscriptPosition) {
	s.clearTargets()
	s.restore = &p
	s.Pause()
	ggui.Invalidate(s.env)
}
func (s *MessageScrollerWidget) target(i int, align ScrollAlignment) float64 {
	start := s.rowStart(i)
	end := start + s.rowSize(i)
	switch align {
	case ScrollAlignCenter:
		return (start + end - s.viewport) / 2
	case ScrollAlignEnd:
		return end - s.viewport + s.margin
	case ScrollAlignNearest:
		if start >= s.offset+s.margin && end <= s.offset+s.viewport-s.margin {
			return s.offset
		}
		if start < s.offset+s.margin {
			return start - s.margin
		}
		return end - s.viewport + s.margin
	}
	return start - s.margin
}

func validateMessageEntry(row MessageEntry) {
	if row.ID == "" {
		panic("chat.MessageScroller: message IDs must be nonempty and unique")
	}
	if row.Content == nil {
		panic("chat.MessageScroller: nil content")
	}
}

// syncRows incrementally reconciles s.rows, s.idToIdx, s.extents, and
// s.rowMeasGen with the reactive source. Common streaming tail-replace and
// tail-append updates preserve existing measurements and update idToIdx and
// anchor markers in O(1) without rebuilding the full index map.
func (s *MessageScrollerWidget) syncRows(gap float64) {
	items := reactive.Get(s.source)
	var srcVer uint64
	var hasVer bool
	if ls, ok := s.source.(reactive.LayoutSource); ok {
		srcVer = ls.LayoutVersion()
		hasVer = true
		if s.hasSrcVer && srcVer == s.lastSrcVer && len(items) == len(s.rows) {
			return
		}
	}
	s.lastSrcVer, s.hasSrcVer = srcVer, hasVer

	old := s.rows
	m, n := len(old), len(items)
	if n == 0 {
		clear(s.rows)
		s.rows = s.rows[:0]
		clear(s.idToIdx)
		s.removeGoneSlots()
		s.rowMeasGen = s.rowMeasGen[:0]
		s.rowH = s.rowH[:0]
		s.extents.Reset(0, s.estHeight, gap)
		return
	}

	// Fast path 1: same prefix IDs (covers streaming tail-replace and tail-append).
	if m > 0 && n >= m {
		prefixSame := true
		for i := range m {
			if old[i].ID != items[i].ID {
				prefixSame = false
				break
			}
		}
		if prefixSame {
			// Validate new suffix and check for duplicate IDs before mutating.
			var seenNew map[string]struct{}
			if n-m > 1 {
				seenNew = make(map[string]struct{}, n-m)
			}
			for i := m; i < n; i++ {
				row := items[i]
				validateMessageEntry(row)
				if _, dup := s.idToIdx[row.ID]; dup {
					panic("chat.MessageScroller: message IDs must be nonempty and unique")
				}
				if seenNew != nil {
					if _, dup := seenNew[row.ID]; dup {
						panic("chat.MessageScroller: message IDs must be nonempty and unique")
					}
					seenNew[row.ID] = struct{}{}
				}
			}
			for i := range m {
				row := items[i]
				if row.Content == nil {
					panic("chat.MessageScroller: nil content")
				}
				if !property.Same(old[i].Content, row.Content) {
					s.rows[i].Content = row.Content
					s.rowMeasGen[i] = 0
				}
				if old[i].Anchor != row.Anchor {
					s.rows[i].Anchor = row.Anchor
					s.extents.SetMarker(i, row.Anchor)
				}
			}
			if n > m {
				s.rows = append(s.rows, items[m:n]...)
				s.rowMeasGen = slices.Grow(s.rowMeasGen, n-m)
				s.rowH = slices.Grow(s.rowH, n-m)
				for range n - m {
					s.rowMeasGen = append(s.rowMeasGen, 0)
					s.rowH = append(s.rowH, -1)
				}
				s.extents.Append(n - m)
				for i := m; i < n; i++ {
					s.idToIdx[s.rows[i].ID] = i
					if s.rows[i].Anchor {
						s.extents.SetMarker(i, true)
					}
				}
			}
			return
		}
	}

	// Fast path 2: pure history prepend (old[0..m-1] matches items[k..n-1]).
	if m > 0 && n > m {
		k := n - m
		suffixSame := true
		for i := range m {
			if old[i].ID != items[k+i].ID {
				suffixSame = false
				break
			}
		}
		if suffixSame {
			var seenPre map[string]struct{}
			if k > 1 {
				seenPre = make(map[string]struct{}, k)
			}
			for i := range k {
				row := items[i]
				validateMessageEntry(row)
				if _, dup := s.idToIdx[row.ID]; dup {
					panic("chat.MessageScroller: message IDs must be nonempty and unique")
				}
				if seenPre != nil {
					if _, dup := seenPre[row.ID]; dup {
						panic("chat.MessageScroller: message IDs must be nonempty and unique")
					}
					seenPre[row.ID] = struct{}{}
				}
			}
			for i := k; i < n; i++ {
				if items[i].Content == nil {
					panic("chat.MessageScroller: nil content")
				}
			}
			s.extents.Prepend(k)
			s.rows = slices.Grow(s.rows, k)[:n]
			copy(s.rows[k:], s.rows[:m])
			copy(s.rows[:k], items[:k])
			s.rowMeasGen = slices.Grow(s.rowMeasGen, k)[:n]
			copy(s.rowMeasGen[k:], s.rowMeasGen[:m])
			clear(s.rowMeasGen[:k])
			s.rowH = slices.Grow(s.rowH, k)[:n]
			copy(s.rowH[k:], s.rowH[:m])
			for i := range k {
				s.rowH[i] = -1
			}
			for id, idx := range s.idToIdx {
				s.idToIdx[id] = idx + k
			}
			for i := range k {
				s.idToIdx[s.rows[i].ID] = i
				if s.rows[i].Anchor {
					s.extents.SetMarker(i, true)
				}
			}
			for i := k; i < n; i++ {
				if !property.Same(s.rows[i].Content, items[i].Content) {
					s.rows[i].Content = items[i].Content
					s.rowMeasGen[i] = 0
				}
				if s.rows[i].Anchor != items[i].Anchor {
					s.rows[i].Anchor = items[i].Anchor
					s.extents.SetMarker(i, items[i].Anchor)
				}
			}
			return
		}
	}

	// General path: first load or arbitrary splice/reorder/deletion.
	if s.idToIdx == nil {
		s.idToIdx = make(map[string]int, n)
	} else {
		clear(s.idToIdx)
	}
	for i, row := range items {
		validateMessageEntry(row)
		if _, dup := s.idToIdx[row.ID]; dup {
			panic("chat.MessageScroller: message IDs must be nonempty and unique")
		}
		s.idToIdx[row.ID] = i
	}
	s.removeGoneSlots()
	if cap(s.rows) < n {
		s.rows = make([]MessageEntry, n)
	} else {
		if n < len(s.rows) {
			clear(s.rows[n:])
		}
		s.rows = s.rows[:n]
	}
	copy(s.rows, items)
	// The two grow by their own steps, so one may have room when the other
	// has not.
	s.rowMeasGen = slices.Grow(s.rowMeasGen[:0], n)[:n]
	clear(s.rowMeasGen)
	s.rowH = slices.Grow(s.rowH[:0], n)[:n]
	for i := range n {
		s.rowH[i] = -1
	}
	s.extents.Reset(n, s.estHeight, gap)
	for i, row := range s.rows {
		if row.Anchor {
			s.extents.SetMarker(i, true)
		}
	}
}

// Only a removed ID loses its mounts. A row outside the layout window
// may scroll back into view without another layout.
func (s *MessageScrollerWidget) removeGoneSlots() {
	for id, slot := range s.rowSlots {
		if _, ok := s.idToIdx[id]; !ok {
			ggui.EndParentLayoutIn(s.env, slot)
			delete(s.rowSlots, id)
		}
	}
}

func (s *MessageScrollerWidget) overscan() float64 {
	return max(s.viewport*0.5, 200.0)
}

func (s *MessageScrollerWidget) measureRow(dst *ggui.Canvas, i int, force bool) float64 {
	if !force && s.rowMeasGen[i] == s.measureGen {
		return s.rowSize(i)
	}
	row := s.rows[i]
	slot := s.rowSlots[row.ID]
	if slot == nil {
		slot = &messageSlot{id: row.ID}
		s.rowSlots[row.ID] = slot
	}
	defer ggui.EndParentLayoutIn(s.env, slot)
	sz := dst.InternalMeasureSlot(widgetseal.Token{}, slot, 0, row.Content, ggui.Loose(ggui.Sz(s.laidWidth, ggui.Unbounded)), s.env)
	if s.extents.MeasuredCount() == 0 && sz.H > 0 {
		s.estHeight = clamp(sz.H, 16, 400)
		s.extents.SetEstimateGap(s.estHeight, s.laidGap)
	}
	s.extents.MeasureAt(i, sz.H)
	s.rowH[i] = sz.H
	s.rowMeasGen[i] = s.measureGen
	s.laid[i] = true
	return sz.H
}

func (s *MessageScrollerWidget) measureWindowAroundOffset(offset float64) {
	n := len(s.rows)
	if n == 0 {
		s.total = 0
		return
	}
	over := s.overscan()
	startIdx := s.extents.RowAt(max(0, offset-over))
	if startIdx >= n {
		startIdx = n - 1
	}
	pos := s.rowStart(startIdx)
	visBot := offset + s.viewport
	scanBot := visBot + over
	gap := s.laidGap
	for i := startIdx; i < n && pos < scanBot; i++ {
		estH := s.rowSize(i)
		inView := pos+estH > offset && pos < visBot
		h := s.measureRow(nil, i, inView)
		pos += h + gap
	}
	s.total = s.extents.Total()
}

func (s *MessageScrollerWidget) measureBottom() {
	n := len(s.rows)
	if n == 0 {
		s.total = 0
		return
	}
	limitH := s.viewport + s.overscan()
	gap := s.laidGap
	acc := 0.0
	for i := n - 1; i >= 0 && acc < limitH; i-- {
		inView := acc < s.viewport
		h := s.measureRow(nil, i, inView)
		acc += h
		if i > 0 {
			acc += gap
		}
	}
	s.total = s.extents.Total()
}

// measureAroundRow measures anchorIdx and enough neighbors above and below to
// cover the viewport plus overscan when offset = start(anchorIdx) + anchorRel,
// returning the updated start(anchorIdx).
func (s *MessageScrollerWidget) measureAroundRow(dst *ggui.Canvas, anchorIdx int, anchorRel float64) float64 {
	n := len(s.rows)
	if anchorIdx < 0 || anchorIdx >= n {
		s.total = s.extents.Total()
		return 0
	}
	over := s.overscan()
	gap := s.laidGap
	ah := s.measureRow(dst, anchorIdx, true)

	// Measure rows below anchorIdx covering viewport + overscan.
	needBelow := max(0.0, anchorRel+s.viewport+over-ah)
	visBelow := max(0.0, anchorRel+s.viewport-ah)
	acc := 0.0
	for i := anchorIdx + 1; i < n && acc < needBelow; i++ {
		if i > anchorIdx+1 || ah > 0 {
			acc += gap
		}
		h := s.measureRow(dst, i, acc < visBelow)
		acc += h
	}

	// Measure rows above anchorIdx covering any visible lead + overscan.
	needAbove := max(0.0, -anchorRel+over)
	visAbove := max(0.0, -anchorRel)
	acc = 0.0
	for i := anchorIdx - 1; i >= 0 && acc < needAbove; i-- {
		h := s.measureRow(dst, i, acc < visAbove)
		acc += h + gap
	}

	s.total = s.extents.Total()
	return s.rowStart(anchorIdx)
}

func (s *MessageScrollerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	saved := s.Save()
	lastOldID := ""
	if len(s.rows) > 0 {
		lastOldID = s.rows[len(s.rows)-1].ID
	}
	s.theme, s.env, s.reduced = themeOf(env), env, env.ReducedMotion()
	s.words = ui.StringsOf(env)
	s.startButton.Name(s.words.ScrollToStart)
	s.endButton.Name(s.words.ScrollToEnd)
	t := s.theme
	s.fadeLen, s.buttonInset = 3*t.Space, 2*t.Space
	s.buttonIn, s.buttonOut = env.Motion(t.MotionSlow), env.Motion(2*t.MotionSlow)
	size := c.Constrain(ggui.Sz(bounded(c.MaxW, 400), min(c.MaxH, s.height)))
	s.viewport = size.H
	s.laidWidth = size.W

	gap := s.gap
	if gap < 0 {
		gap = 3 * s.theme.Space
	}
	if gap != s.laidGap {
		s.laidGap = gap
		s.extents.SetEstimateGap(s.estHeight, gap)
	}

	envText := env.Text()
	envText.Color = nil
	mk := scrollerMeasureKey{
		width:     size.W,
		scale:     ggui.CurrentScale(),
		textScale: env.TextScale(),
		fontGen:   ggui.InternalFontGeneration(widgetseal.Token{}),
		theme:     s.theme,
		envText:   envText,
	}
	if s.measureGen == 0 || mk != s.measureKey {
		s.measureGen++
		s.measureKey = mk
	}

	s.syncRows(gap)
	n := len(s.rows)
	s.laid = slices.Grow(s.laid[:0], n)[:n]
	clear(s.laid)
	if n == 0 {
		s.total = 0
		s.offset = 0
	} else if !s.opened {
		s.open()
	} else {
		s.keepPosition(saved, lastOldID)
	}
	if i := s.index(s.anchor); s.anchor != "" && i >= 0 {
		s.measureRow(nil, i, false)
		s.keepAnchorRoom()
		if s.following {
			s.offset = s.limit()
		}
	}
	s.offset = clamp(s.offset, 0, s.limit())
	s.startSize = s.startButton.Layout(c.Loosen(), env)
	s.endSize = s.endButton.Layout(c.Loosen(), env)
	return size
}

// keepAnchorRoom makes the transcript long enough to scroll the anchor up to
// its place below the margin and the peek, however little comes after it.
func (s *MessageScrollerWidget) keepAnchorRoom() {
	if i := s.index(s.anchor); s.anchor != "" && i >= 0 {
		s.total = max(s.total, max(0, s.rowStart(i)-s.margin-s.peek)+s.viewport)
	}
}

// open places the first nonempty transcript at the edge or the last anchor
// Opening names, and follows the end if it opened there.
func (s *MessageScrollerWidget) open() {
	s.opened = true
	n := len(s.rows)
	switch s.opening {
	case ScrollStart:
		s.measureAroundRow(nil, 0, 0)
		s.offset = 0
	case ScrollLastAnchor:
		if last := s.extents.MarkerBefore(n - 1); last >= 0 {
			st := s.measureAroundRow(nil, last, -s.margin)
			s.offset = min(st-s.margin, s.limit())
		} else {
			s.measureBottom()
			s.offset = s.limit()
		}
	default:
		s.measureBottom()
		s.offset = s.limit()
	}
	s.following = s.auto && s.limit()-s.offset <= s.threshold
}

// keepPosition holds the reader's place as the rows change: at the end
// while following it, else on the row saved names. An anchor among the rows
// added after lastOldID takes the place, a peek below the margin.
func (s *MessageScrollerWidget) keepPosition(saved TranscriptPosition, lastOldID string) {
	newAnchor := -1
	if lastOldID != "" {
		if lastOld := s.index(lastOldID); lastOld >= 0 {
			if a := s.extents.MarkerBefore(len(s.rows) - 1); a > lastOld {
				newAnchor = a
			}
		}
	}
	if newAnchor >= 0 {
		s.anchor = s.rows[newAnchor].ID
		st := s.measureAroundRow(nil, newAnchor, -(s.margin + s.peek))
		s.offset = max(0, st-s.margin-s.peek)
		s.following = s.auto
		return
	}
	if s.following && s.auto {
		s.measureBottom()
		s.offset = s.limit()
		return
	}
	if s.restore != nil {
		if ri := s.index(s.restore.MessageID); ri >= 0 {
			s.measureAroundRow(nil, ri, s.restore.Offset)
			return
		}
	}
	if s.pendingID != "" {
		if pi := s.index(s.pendingID); pi >= 0 {
			s.measureRow(nil, pi, true)
			off := s.target(pi, s.pendingAlign)
			s.measureAroundRow(nil, pi, off-s.rowStart(pi))
			return
		}
	}
	if i := s.index(saved.MessageID); i >= 0 {
		st := s.measureAroundRow(nil, i, saved.Offset)
		s.offset = st + saved.Offset
		return
	}
	s.measureWindowAroundOffset(s.offset)
}

func (s *MessageScrollerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	s.rect = r
	dst.HitPointer(r, s)
	dst.HitKey(r, s)
	dst.ObserveInput(r, s.pause)
	if dst == nil || dst.Image == nil {
		// Before a move is aimed, which takes the rows' sizes.
		s.measureAll(dst)
	}
	if s.restore != nil {
		if i := s.index(s.restore.MessageID); i >= 0 {
			st := s.measureAroundRow(dst, i, s.restore.Offset)
			s.jump(st+s.restore.Offset, false)
			s.following = s.restore.Following && s.auto
			s.restore = nil
		}
	}
	if s.pendingID != "" {
		if i := s.index(s.pendingID); i >= 0 {
			s.measureRow(dst, i, true)
			off := s.target(i, s.pendingAlign)
			s.measureAroundRow(dst, i, off-s.rowStart(i))
			s.jump(s.target(i, s.pendingAlign), true)
			// The layout may have followed the end since the message was
			// asked for, as the first one does.
			s.following = false
			s.pendingID = ""
		}
	}
	if !s.animStart.IsZero() {
		if s.toEnd {
			// The end moves on as rows arrive and are measured.
			s.animTo = s.limit()
		}
		f := min(1, float64(ggui.Now().Sub(s.animStart))/float64(s.animFor))
		s.offset = s.animFrom + (s.animTo-s.animFrom)*(1-math.Pow(1-f, 3))
		if f >= 1 {
			s.animStart, s.stepping = time.Time{}, false
		}
	}
	s.offset = clamp(s.offset, 0, s.limit())
	s.visScratch = s.visScratch[:0]
	v := TranscriptVisibility{
		VisibleMessageIDs: s.visScratch,
		CanScrollStart:    s.offset > s.threshold,
		CanScrollEnd:      s.limit()-s.offset > s.threshold,
	}
	dst.DescribeNode(r, s, func(dst *ggui.Canvas) {
		clip := dst.Clip(r)
		// The rows fade out toward an end there is more beyond, by as much
		// as there is, up to fadeLen: a mask, so whatever surface is behind
		// the transcript shows through it.
		s.rowsRect, s.painting = r, &v
		if s.noFade {
			s.paintRowsFn(clip)
		} else {
			clip.FadeEdges(r, false, 0, min(s.limit()-s.offset, s.fadeLen), s.paintRowsFn)
		}
		s.painting = nil
		s.paintEdgeButton(clip, r, edgeButton{button: s.startButton, shown: &s.startShown, size: s.startSize, side: -1}, v.CanScrollStart && !s.noStart)
		s.paintEdgeButton(clip, r, edgeButton{button: s.endButton, shown: &s.endShown, size: s.endSize, side: 1}, v.CanScrollEnd && !s.noEnd)
	})
	s.visScratch = v.VisibleMessageIDs
	changed := v.CurrentAnchorID != s.visibility.CurrentAnchorID || v.CanScrollStart != s.visibility.CanScrollStart || v.CanScrollEnd != s.visibility.CanScrollEnd || !slices.Equal(v.VisibleMessageIDs, s.visibility.VisibleMessageIDs)
	if changed {
		s.visibility.CurrentAnchorID = v.CurrentAnchorID
		s.visibility.CanScrollStart = v.CanScrollStart
		s.visibility.CanScrollEnd = v.CanScrollEnd
		s.visibility.VisibleMessageIDs = append(s.visibility.VisibleMessageIDs[:0], v.VisibleMessageIDs...)
		if s.onVisibility != nil {
			s.onVisibility(s.Visibility())
		}
	}
	s.inter.FocusRing(dst, r, 0, themeOrDefault(s.theme).Ring)
}

// paintRows paints the transcript's rows over rowsRect and notes in painting
// which are in view and which anchor leads them.
func (s *MessageScrollerWidget) paintRows(dst *ggui.Canvas) {
	r, v := s.rowsRect, s.painting
	n := len(s.rows)
	if n == 0 {
		return
	}
	if s.extents.MarkerCount() > 0 {
		threshold := s.offset + s.margin + s.peek
		if threshold >= 0 {
			lastEligible := min(s.extents.RowAt(threshold), n-1)
			for lastEligible >= 0 && s.rowStart(lastEligible) > threshold {
				lastEligible--
			}
			if lastEligible >= 0 {
				if a := s.extents.MarkerBefore(lastEligible); a >= 0 {
					v.CurrentAnchorID = s.rows[a].ID
				}
			}
		}
	}
	first := s.rowAtOffset(s.offset)
	gap := s.laidGap
	if dst != nil && dst.Image != nil {
		pos := s.rowStart(first)
		i := first
		for ; i < n; i++ {
			if !s.laid[i] {
				s.measureRow(dst, i, true)
				s.total = s.extents.Total()
			}
			h := s.rowSize(i)
			y := pos - s.offset
			if y >= r.Size.H {
				break
			}
			row := s.rows[i]
			v.VisibleMessageIDs = append(v.VisibleMessageIDs, row.ID)
			s.paintRow(dst, row, ggui.Rct(r.Origin.Add(ggui.Pt(0.0, y)), ggui.Sz(r.Size.W, h)))
			pos += h + gap
		}
		tok := widgetseal.Token{}
		if slot, ok := dst.InternalPressedGroup(tok).(*messageSlot); ok && s.rowSlots[slot.id] == slot {
			if j := s.index(slot.id); j < first || j >= i {
				dst.InternalPreservePressedGroup(tok, slot)
			}
		}
		return
	}
	// Headless paints (dst == nil || dst.Image == nil) keep emitting offscreen
	// semantics for ActionScrollIntoView.
	pos := 0.0
	for i, row := range s.rows {
		h := s.rowSize(i)
		y := pos - s.offset
		if i >= first && y < r.Size.H {
			v.VisibleMessageIDs = append(v.VisibleMessageIDs, row.ID)
		}
		s.paintRow(dst, row, ggui.Rct(r.Origin.Add(ggui.Pt(0.0, y)), ggui.Sz(r.Size.W, h)))
		pos += h + gap
	}
}

func (s *MessageScrollerWidget) paintRow(dst *ggui.Canvas, row MessageEntry, r ggui.Rect) {
	slot := s.rowSlots[row.ID]
	dst.Group(slot, func() { dst.PaintSlot(slot, 0, row.Content, r) })
}

// measureAll measures the rows the layout left out, for a paint that emits
// them all. The reader's place and the ends of a move under way stay on the
// rows they are on as those change size.
func (s *MessageScrollerWidget) measureAll(dst *ggui.Canvas) {
	if !slices.Contains(s.laid, false) {
		return
	}
	places := [...]*float64{&s.offset, &s.animFrom, &s.animTo}
	var on [len(places)]int
	var into [len(places)]float64
	for p, v := range places {
		on[p] = s.rowAtOffset(*v)
		into[p] = *v - s.rowStart(on[p])
	}
	for i := range s.rows {
		s.measureRow(dst, i, !s.laid[i])
	}
	s.total = s.extents.Total()
	s.keepAnchorRoom()
	for p, v := range places {
		if on[p] < len(s.rows) {
			*v = s.rowStart(on[p]) + into[p]
		}
	}
	if s.following && s.animStart.IsZero() {
		s.offset = s.limit()
	}
}

// edgeButton is a scroll-to-edge button as it paints: the button, how far it
// has eased in, its laid-out size, and the edge its side names, -1 the start
// and 1 the end.
type edgeButton struct {
	button *ui.ButtonWidget
	shown  *ggui.Motion
	size   ggui.Size
	side   float64
}

// paintEdgeButton paints e in the middle of its edge. It eases in while
// active, and out, twice as slowly, when the reader is back at the edge:
// fading, shrinking a little and sliding its own height toward the edge,
// taking no input on its way out.
func (s *MessageScrollerWidget) paintEdgeButton(dst *ggui.Canvas, r ggui.Rect, e edgeButton, active bool) {
	b, size, side := e.button, e.size, e.side
	e.shown.Easing(pick(active, scrollButtonIn, scrollButtonOut))
	v := e.shown.Toggle(active, ggui.FrameTime(), pick(active, s.buttonIn, s.buttonOut))
	if v <= 0 {
		return
	}
	y := s.buttonInset
	if side > 0 {
		y = max(0, r.Size.H-s.buttonInset-size.H)
	}
	at := ggui.Rct(r.Origin.Add(ggui.Pt((r.Size.W-size.W)/2, y+side*(1-v)*size.H)), size)
	if v >= 1 && active {
		dst.Paint(b, at)
		return
	}
	dst.Layer(ggui.LayerOptions{Fade: 1 - v, Scale: .95 + .05*v, About: at.Center()}, func(dst *ggui.Canvas) {
		if !active {
			dst = dst.Inert()
		}
		dst.Paint(b, at)
	})
}

func (s *MessageScrollerWidget) name() string {
	return pick(s.inter.SemanticName() != "", s.inter.SemanticName(), s.words.OrDefault().ConversationName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (s *MessageScrollerWidget) Semantics() (ggui.Role, string) { return s.inter.Role, s.name() }

// Describe implements ggui.Describer.
func (s *MessageScrollerWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleGroup, Name: s.name(), Actions: ggui.ActionFocus | ggui.ActionScrollIntoView}
}

// wheelEase is how long a wheel's notch takes to scroll a transcript, as
// long as a Scroll takes.
const wheelEase = 150 * time.Millisecond

func (s *MessageScrollerWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerScroll || ev.Scroll.Y == 0 {
		return false
	}
	before, by := s.offset, ev.ScrollBy().Y
	if ev.ScrollStep && !ev.ScrollMomentum && !s.reduced && s.duration > 0 {
		// A wheel's notch is eased over, as Scroll eases it, and one that
		// comes while the last is easing adds to where that was heading.
		heading := before
		if s.stepping && !s.animStart.IsZero() {
			heading = s.animTo
		}
		s.Pause()
		s.anchor = ""
		if to := clamp(heading-by, 0, s.limit()); to != before {
			s.animFrom, s.animTo, s.animStart = before, to, ggui.Now()
			s.animFor, s.stepping, s.toEnd = wheelEase, true, false
		}
		return s.limit() > 0
	}
	s.Pause()
	s.anchor = ""
	s.jump(before-by, false)
	return s.limit() > 0 && (!ev.ScrollMomentum || s.offset != before)
}
func (s *MessageScrollerWidget) HandleKey(ev ggui.KeyEvent) {
	s.inter.Keyboard(ev, nil)
	if ev.Kind != ggui.KeyPress {
		return
	}
	switch ev.Key {
	case ggui.KeyArrowUp:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset-40, false)
	case ggui.KeyArrowDown:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset+40, false)
	case ggui.KeyPageUp:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset-s.viewport*.9, false)
	case ggui.KeyPageDown:
		s.Pause()
		s.anchor = ""
		s.jump(s.offset+s.viewport*.9, false)
	case ggui.KeyHome:
		s.Pause()
		s.anchor = ""
		s.jump(0, false)
	case ggui.KeyEnd:
		s.ScrollToEnd()
	}
}
func (s *MessageScrollerWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	switch ev.Key {
	case ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyPageUp, ggui.KeyPageDown, ggui.KeyHome, ggui.KeyEnd:
		return ev.Kind == ggui.KeyPress
	}
	return false
}
func (s *MessageScrollerWidget) Reveal(target ggui.Rect) {
	if target.Origin.X+target.Size.W <= s.rect.Origin.X || target.Origin.X >= s.rect.Origin.X+s.rect.Size.W {
		return
	}
	// Only a target among the rows, which may be out of view above or
	// below: what stands over or under the transcript is no row of it.
	if at := target.Origin.Y - s.rect.Origin.Y + s.offset; at < 0 || at >= s.total {
		return
	}
	s.Pause()
	top, bottom := target.Origin.Y-s.rect.Origin.Y, target.Origin.Y+target.Size.H-s.rect.Origin.Y
	if top < 0 {
		s.jump(s.offset+top, false)
		ggui.Invalidate(s.env)
	} else if bottom > s.viewport {
		s.jump(s.offset+bottom-s.viewport, false)
		ggui.Invalidate(s.env)
	}
}

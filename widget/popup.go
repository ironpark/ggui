package widget

import (
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// PopupWidget shows content floating over the tree, anchored below (or,
// when there is no room, above) its anchor widget: the base of dropdowns
// and menus. Side opens it on another side of the anchor, and Align and
// AlignOffset place it along that side. It enters with a fade, a slight
// scale from the edge that faces the anchor and a short slide away from it,
// and leaves the same way backwards. Build one with Popup. The anchor is laid out and painted in
// place; while the popup is open the content is painted through
// Canvas.Overlay, above everything, and a click anywhere outside it closes
// it without reaching what was clicked. The content is a focus scope: Tab
// cycles inside it, Escape closes it, and focus returns to the opener.
//
// Whether the popup is open lives in the widget, so keep it alive (in a
// Component, or adopted across rebuilds by the widget that owns it) or
// bind it to a StateValue with BindOpen. Widgets inside the content can find the
// popup with PopupOf and close it after acting.
type PopupWidget struct {
	widgetseal.Impl
	slotScope

	props           property.Owner
	anchor          ggui.Widget
	content         ggui.Widget
	open            bool
	bound           ggui.Binding[bool]
	gap             float64
	keys            ggui.KeyHandler
	owner           any
	onClose         func()
	nonmodal        bool
	align           PopupAlignment
	side            PopupSide
	placed          PopupSide // side, once direction and collisions are settled
	alignOffset     float64
	spare           float64 // SpareHeight: how much of the window's height the content leaves
	edge            float64 // CollisionPadding: how far the content keeps from the window's edges
	still           bool    // Animated(false): no entrance or exit
	customMotion    bool    // In/Out/InOut: explicit ggui.Transition overrides PopIn
	ownWidth        bool    // MatchAnchorWidth(false): below or above, the content keeps its width
	keepFocus       bool    // FocusOnOpen(false): opening leaves focus where it is
	anchorRect      ggui.Rect
	paintedOpen     bool
	hadContentFocus bool
	anchorKeys      []ggui.KeyHandler
	contentKeys     []ggui.KeyHandler
	children        []*PopupWidget
	parent          *PopupWidget
	opener          ggui.KeyHandler
	restore         bool
	focusContent    bool
	id              any
	scrimID         any // identity of an open modal across adoption
	point           *ggui.Point

	env         ggui.Env
	contentSize ggui.Size
	rect        ggui.Rect // where the content was last painted
	reveal      ggui.Motion
	effect      *TransitionWidget
}

var popupKey = ggui.NewEnvKey[*PopupWidget]("popup")

// PopupAlignment positions content horizontally relative to its anchor.
// Start and End follow the environment's writing direction.
type PopupAlignment uint8

const (
	PopupStart PopupAlignment = iota
	PopupCenter
	PopupEnd
)

// Align sets where the content sits along the anchor's side: for a popup
// below or above, its horizontal alignment (logical start by default); for
// one to the left or right, PopupStart lines the tops up and PopupEnd the
// bottoms.
func (p *PopupWidget) Align(v PopupAlignment) *PopupWidget {
	defer property.Watch(&p.props, &p.align)()
	p.align = v
	return p
}

// PopupSide is the side of its anchor a popup opens on.
type PopupSide uint8

const (
	// PopupBottom opens below the anchor. It is the default.
	PopupBottom PopupSide = iota
	// PopupTop opens above the anchor.
	PopupTop
	// PopupLeft opens to the left of the anchor.
	PopupLeft
	// PopupRight opens to the right of the anchor.
	PopupRight
	// PopupInlineStart opens where a line of text starts: to the left, or
	// to the right under a right-to-left direction.
	PopupInlineStart
	// PopupInlineEnd opens where a line of text ends: to the right, or to
	// the left under a right-to-left direction. A submenu opens here.
	PopupInlineEnd
)

// Side sets the side of the anchor the content opens on, PopupBottom by
// default. When the content does not fit there and the opposite side has
// more room, it opens on the opposite side instead; PlacedSide reports
// which. Below and above, the content is at least as wide as the anchor;
// to the left and right it takes its own width.
func (p *PopupWidget) Side(v PopupSide) *PopupWidget {
	defer property.Watch(&p.props, &p.side)()
	p.side = v
	return p
}

// AlignOffset moves the content along the anchor's side, away from the edge
// Align lines it up with: a positive offset moves a PopupStart popup toward
// the end and a PopupEnd one toward the start, and a negative one the other
// way, so that -4 lets either overhang its anchor by four pixels. A
// PopupCenter popup moves toward the end.
func (p *PopupWidget) AlignOffset(v float64) *PopupWidget {
	defer property.Watch(&p.props, &p.alignOffset)()
	p.alignOffset = v
	return p
}

// MatchAnchorWidth says whether content below or above the anchor is at
// least as wide as the anchor, as a dropdown's list is; it is by default.
// A panel with a width of its own, such as a date picker's calendar under
// a wide field, turns it off, as shadcn's w-auto does.
func (p *PopupWidget) MatchAnchorWidth(v bool) *PopupWidget {
	defer property.Watch(&p.props, &p.ownWidth)()
	p.ownWidth = !v
	return p
}

// Animated says whether the content plays its entrance and exit; it does by
// default. A popup that opens over its own anchor, as a list aligned with
// the item it shows does, has nowhere to come from and turns it off.
func (p *PopupWidget) Animated(v bool) *PopupWidget {
	defer property.Watch(&p.props, &p.still)()
	p.still = !v
	return p
}

// In overrides the popup's enter transition with a declarative ggui.Transition.
func (p *PopupWidget) In(tr ggui.Transition) *PopupWidget {
	p.customMotion = true
	p.effect.In(tr)
	p.props.Changed()
	return p
}

// Out overrides the popup's exit transition with a declarative ggui.Transition.
func (p *PopupWidget) Out(tr ggui.Transition) *PopupWidget {
	p.customMotion = true
	p.effect.Out(tr)
	p.props.Changed()
	return p
}

// InOut overrides both the popup's enter and exit transitions symmetrically
// with a declarative ggui.Transition.
func (p *PopupWidget) InOut(tr ggui.Transition) *PopupWidget {
	p.customMotion = true
	p.effect.InOut(tr)
	p.props.Changed()
	return p
}

// PlacedSide returns the side the content was last painted on: Side with
// the writing direction applied, or its opposite when it had to flip. It is
// one of PopupBottom, PopupTop, PopupLeft and PopupRight.
func (p *PopupWidget) PlacedSide() PopupSide { return p.placed }

// SpareHeight sets how much of the window's height the content leaves free
// at least, however much there is beside the anchor: with 96 it is never
// higher than the window less 96, and scrolls or is cut off past that. None
// by default, where CollisionPadding alone limits it. In a window so low
// that this would leave the content less than a quarter of it, it has that
// quarter. Negative values are clamped to zero.
func (p *PopupWidget) SpareHeight(px float64) *PopupWidget {
	defer property.Watch(&p.props, &p.spare)()
	p.spare = xutil.NonNegFinite(px)
	return p
}

// most is how high the content may be in a window of height.
func (p *PopupWidget) most(height float64) float64 {
	return max(height-p.spare, height/4)
}

// Modal controls focus trapping and outside-click interception. The default
// is true. A nonmodal popup focuses its content on opening, permits Tab to
// leave, closes when focus leaves both anchor and content, and lets outside
// presses reach their targets. Escape returns focus to the opener.
func (p *PopupWidget) Modal(v bool) *PopupWidget {
	defer property.Watch(&p.props, &p.nonmodal)()
	p.nonmodal = !v
	return p
}

// Popup creates a closed popup that opens content next to anchor.
func Popup(anchor, content ggui.Widget) *PopupWidget {
	mustChild("Popup", anchor)
	mustChild("Popup", content)
	return &PopupWidget{anchor: anchor, content: content, gap: 4, edge: PopupCollisionPadding, id: reactive.AutoID(), effect: PopIn(content)}
}

// PopupCollisionPadding is how far a popup keeps from the edges of the
// window unless CollisionPadding says otherwise: the 5 pixels a Base UI
// positioner's collisionPadding defaults to.
const PopupCollisionPadding = 5.0

// CollisionPadding sets how far the content keeps from the edges of the
// window, PopupCollisionPadding by default: the room it is given beside
// the anchor ends that far from the edge, so it flips to the other side
// or is held to a size that much sooner, and it is moved along the
// anchor's side to stay that far inside. Zero lets it sit flush against
// the edge.
func (p *PopupWidget) CollisionPadding(px float64) *PopupWidget {
	defer property.Watch(&p.props, &p.edge)()
	p.edge = xutil.NonNegFinite(px)
	return p
}

// BindOpen stores the open state in sig: writing it opens or closes the popup,
// and the popup writes it when it closes itself.
func (p *PopupWidget) BindOpen(sig ggui.Binding[bool]) *PopupWidget {
	property.Require(sig, "BindOpen")
	if !property.Same(p.bound, sig) {
		p.bound = sig
		p.props.Changed()
	}
	return p
}

// Open detaches an open-state binding and sets local popup visibility.
func (p *PopupWidget) Open(v bool) *PopupWidget {
	was := p.IsOpen()
	detached := p.bound != nil
	p.bound = nil
	p.open = v
	if detached || was != v {
		p.props.Changed()
	}
	if was && !v && p.onClose != nil {
		p.onClose()
	}
	return p
}

// Gap sets the space between the anchor and the content.
func (p *PopupWidget) Gap(v float64) *PopupWidget {
	defer property.Watch(&p.props, &p.gap)()
	p.gap = v
	return p
}

// Key gives the popup an identity, so a rebuilt one that also moved keeps
// its open state. Without one the anchor's Rect identifies it.
func (p *PopupWidget) Key(k any) *PopupWidget { p.id = k; return p }

// Keep the adopted identity even when a rebuild creates a new binding.
// A stable binding also identifies a popup when its anchor fills the
// entire rectangle and is the handler found by Adopt.
func (p *PopupWidget) modalScrimID() any {
	if p.scrimID == nil {
		if p.bound != nil {
			p.scrimID = reactive.BindingKey(p.bound)
		} else {
			p.scrimID = new(byte)
		}
	}
	return p.scrimID
}

// HitID implements Identified.
func (p *PopupWidget) HitID() any { return p.id }

// Adopt implements Adopter: a rebuilt popup stays open.
func (p *PopupWidget) Adopt(prev any) {
	if q, ok := prev.(*PopupWidget); ok {
		p.reveal = q.reveal
		p.scrimID = q.scrimID
		p.paintedOpen, p.opener = q.paintedOpen, q.opener
		p.hadContentFocus, p.anchorKeys, p.contentKeys = q.hadContentFocus, q.anchorKeys, q.contentKeys
		p.children = q.children
		if p.point == nil {
			p.point = q.point
		}
		if p.bound == nil {
			p.open = q.IsOpen()
		}
	}
}

// HandlePointer implements PointerHandler for the anchor region, which
// exists only so a rebuilt popup can adopt: it consumes nothing.
func (p *PopupWidget) HandlePointer(ggui.PointerEvent) bool { return false }

// HandleKey handles Escape when a text-only nonmodal panel owns focus.
func (p *PopupWidget) HandleKey(e ggui.KeyEvent) {
	if e.Kind == ggui.KeyPress && e.Key == ggui.KeyEscape {
		p.Hide()
	}
}

// ConsumesKey reserves Escape for a text-only popup's focus target.
func (p *PopupWidget) ConsumesKey(e ggui.KeyEvent) bool {
	return e.Kind == ggui.KeyPress && e.Key == ggui.KeyEscape
}

// popupKeyFallback registers the content's fallback KeyHandler under its own
// identity so it never overwrites the anchor region's prevByID slot used for
// PopupWidget.Adopt across rebuilds and rect shifts.
type popupKeyFallback struct{ p *PopupWidget }

type popupFallbackKey struct{ id any }

func (k popupKeyFallback) HandleKey(e ggui.KeyEvent)        { k.p.HandleKey(e) }
func (k popupKeyFallback) ConsumesKey(e ggui.KeyEvent) bool { return k.p.ConsumesKey(e) }
func (k popupKeyFallback) HitID() any {
	if k.p.id != nil {
		return popupFallbackKey{id: k.p.id}
	}
	return nil
}

// Keys registers h as the key handler over the content, so a click inside
// the popup keeps keyboard focus on h (the widget that opened it) instead
// of blurring it.
func (p *PopupWidget) Keys(h ggui.KeyHandler) *PopupWidget { p.keys = h; return p }

// Owner names the widget the content belongs to in the accessibility
// tree: the combobox or menu button that opened it. Without one the
// content, which paints through Overlay long after the tree did, would
// stand beside the whole tree instead of inside its opener.
func (p *PopupWidget) Owner(h any) *PopupWidget { p.owner = h; return p }

// OnClose fires when the popup closes, however it closed.
func (p *PopupWidget) OnClose(fn func()) *PopupWidget { p.onClose = fn; return p }

// IsOpen reports whether the content is showing.
func (p *PopupWidget) IsOpen() bool {
	if p.bound != nil {
		return reactive.Peek(p.bound)
	}
	return p.open
}

// SetOpen opens or closes the popup.
func (p *PopupWidget) SetOpen(v bool) {
	was := p.IsOpen()
	if p.bound != nil {
		reactive.Set(p.bound, v)
	} else {
		p.open = v
	}
	actual := p.IsOpen()
	if was != actual {
		ggui.Invalidate(p.env)
	}
	if was && !actual {
		ggui.Invalidate(p.env)
		if p.onClose != nil {
			p.onClose()
		}
	}
}

// FocusOnOpen says whether a nonmodal popup moves focus into its content
// as it opens; it does by default. A popup that opens under an editor the
// user goes on typing into, as a combobox's list does under its input,
// turns it off and leaves focus in the editor. FocusContent still moves it.
func (p *PopupWidget) FocusOnOpen(v bool) *PopupWidget {
	p.keepFocus = !v
	return p
}

// FocusContent requests the first focusable content control on the next paint.
// This is useful when a nonmodal popup switches between different panels.
func (p *PopupWidget) FocusContent() *PopupWidget {
	p.focusContent = true
	return p
}

// Show opens the popup.
func (p *PopupWidget) Show() { p.SetOpen(true) }

// ShowAt opens at a window-coordinate point instead of the anchor's edge.
// The point remains in effect until AnchorPosition is called.
func (p *PopupWidget) ShowAt(at ggui.Point) { p.point = &at; p.Show() }

// AnchorPosition restores placement relative to the anchor widget.
func (p *PopupWidget) AnchorPosition() { p.point = nil }

// Hide closes the popup.
func (p *PopupWidget) Hide() {
	was := p.IsOpen()
	p.SetOpen(false)
	if p.nonmodal && was && !p.IsOpen() {
		p.restore = p.opener != nil
	}
}

// Toggle opens a closed popup and closes an open one.
func (p *PopupWidget) Toggle() { p.SetOpen(!p.IsOpen()) }

// Rect returns where the content was last painted, for a widget that
// positions itself relative to the popup.
func (p *PopupWidget) Rect() ggui.Rect { return p.rect }

// PopupOf returns the popup whose content the widget laid out under env is
// part of, if any. A menu item closes its menu this way.
func PopupOf(env ggui.Env) (*PopupWidget, bool) { return env.Get(popupKey) }

// attach lists p among its parent popup's children, once. The parent
// empties the list as it paints, so both passes ask.
func (p *PopupWidget) attach() {
	if p.parent != nil && !slices.Contains(p.parent.children, p) {
		p.parent.children = append(p.parent.children, p)
	}
}

// Layout implements Widget.
func (p *PopupWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer p.props.Layout().EndLayout()
	if parent, ok := PopupOf(env); ok && parent != p {
		p.parent = parent
		p.attach()
	}
	p.env = env.With(popupKey, p)
	defer ggui.EndParentLayoutIn(env, p)
	defer ggui.EnterLayoutSlotIn(env, p, 0).Leave()
	return ggui.MeasureWidget(p.anchor, c, env)
}

// Paint implements Widget.
func (p *PopupWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	p.attach()
	dst.HitPointer(r, p)
	p.anchorRect = r
	if dst.TakesInput() && p.nonmodal {
		// Reconcile focus dismissal before painting the anchor so the
		// trigger's same-frame Expanded semantics and visual state match
		// the closed popup instead of lagging by a frame.
		p.trackFocus(dst, p.anchorHasFocus(dst))
	}
	anchorMark := dst.HitMark()
	dst.PaintSlot(p, 0, p.anchor, r)
	if dst.TakesInput() {
		p.anchorKeys = dst.KeysSince(anchorMark, p.anchorKeys[:0])
		if p.restore {
			dst.RestoreFocus(p.opener)
			p.restore = false
		}
	}
	open := p.IsOpen()
	if dst.TakesInput() {
		p.paintedOpen = open
	}
	if open && p.nonmodal {
		dst.OnEscape(p.dismissEscape)
	}
	now := ggui.FrameTime()
	duration := p.env.Motion(p.env.PopupDuration())
	if p.customMotion {
		if open {
			duration = p.env.Motion(p.effect.enterDuration())
		} else {
			duration = p.env.Motion(p.effect.exitDuration())
		}
	}
	if p.still {
		duration = 0
	}
	progress := p.reveal.Toggle(open, now, duration)
	if !open && progress <= 0 {
		ggui.EndParentLayoutIn(p.env, &p.content)
		return
	}
	p.effect.Follow(p.reveal, !open)
	dst.Overlay(func(dst *ggui.Canvas) {
		if !open {
			dst = dst.Inert()
		}
		p.paintContent(dst, r)
	}, dst.SemanticRef(p.owner))
}

// trackFocus keeps a nonmodal popup's focus: it notes what had the focus
// when the popup opened, and closes the popup once the focus moves from
// its content to somewhere neither in it nor on the anchor, unless that
// focus is stale, when the content takes the focus back.
func (p *PopupWidget) trackFocus(dst *ggui.Canvas, anchorFocused bool) {
	open := p.IsOpen()
	if open && !p.paintedOpen {
		p.opener = dst.Focused()
		p.focusContent = p.focusContent || !p.keepFocus
		p.hadContentFocus = false
	}
	inside := p.ownsFocus(dst)
	p.hadContentFocus = p.hadContentFocus || inside
	if !open || p.focusContent || !p.hadContentFocus || inside || anchorFocused || dst.Focused() == nil {
		return
	}
	if dst.FocusStale() {
		p.focusContent = true
		return
	}
	p.SetOpen(false)
}

func (p *PopupWidget) anchorHasFocus(dst *ggui.Canvas) bool {
	return slices.ContainsFunc(p.anchorKeys, dst.HasFocus)
}

// paintContent lays the content out for the room around the anchor and
// paints it, on a scrim that closes the popup when clicked.
func (p *PopupWidget) ownsFocus(dst *ggui.Canvas) bool {
	if slices.ContainsFunc(p.contentKeys, dst.HasFocus) {
		return true
	}
	for _, child := range p.children {
		if (child.IsOpen() || child.restore || child.paintedOpen) && child.ownsFocus(dst) {
			return true
		}
	}
	return false
}

func (p *PopupWidget) paintContent(dst *ggui.Canvas, anchor ggui.Rect) {
	if dst.TakesInput() {
		p.children = p.children[:0]
	}
	// Both placement paths measure under (&p.content, 0) in this overlay.
	// PaintSlot below re-enters that same slot for the panel.
	screen := dst.Size()
	if screen == (ggui.Size{}) {
		screen = ggui.Sz(ggui.Unbounded, ggui.Unbounded)
	}
	if p.point != nil {
		// Point placement is clamped to the screen, so the whole width is
		// available regardless of where the anchor happened to be.
		anchor = ggui.Rct(ggui.Pt(xutil.Clamp(p.point.X, 0, screen.W), xutil.Clamp(p.point.Y, 0, screen.H)), ggui.Size{})
	}
	rtl := p.env.Direction() == ggui.DirRTL
	side := resolvePopupSide(p.side, rtl)
	var size ggui.Size
	var at ggui.Point
	var along float64
	if side == PopupLeft || side == PopupRight {
		size, at, along, side = p.placeBeside(screen, anchor, side)
	} else {
		size, at, along, side = p.placeBelow(screen, anchor, side, rtl)
	}
	p.placed = side
	p.contentSize = size
	p.rect = ggui.Rct(at, size)
	if !p.customMotion {
		p.effect.PopFrom(side, along)
	}

	if !p.nonmodal {
		dst.InternalModalScrim(widgetseal.Token{}, p.modalScrimID())
	}
	dst.HitPointer(ggui.Rect{Size: screen}, popupScrim{p})
	if !p.nonmodal {
		// A modal popup leaves nothing under its scrim to point at.
		dst.HitCursor(ggui.Rect{Size: screen}, ggui.CursorShapeDefault)
	}
	paint := func(dst *ggui.Canvas) {
		dst.HitPointer(p.rect, popupSink{})
		// The content is a surface of its own: what it floats over does
		// not choose the cursor on it.
		dst.HitCursor(p.rect, ggui.CursorShapeDefault)
		if p.keys != nil {
			dst.HitKey(p.rect, p.keys)
		}
		mark := dst.HitMark()
		dst.PaintSlot(&p.content, 0, p.effect, p.rect)
		if dst.TakesInput() {
			p.contentKeys = dst.KeysSince(mark, p.contentKeys[:0])
			if p.nonmodal && !p.keepFocus && len(p.contentKeys) == 0 {
				fb := popupKeyFallback{p: p}
				dst.HitKey(p.rect, fb)
				p.contentKeys = append(p.contentKeys, fb)
			}
			if p.nonmodal && p.focusContent {
				p.focusContent = false
				// The popup's own key region, merged into its surface's, is not
				// among them; it is focused only where it stands apart.
				if keys := dst.KeysSince(mark, nil); len(keys) > 0 {
					dst.RequestFocus(keys[0])
				}
			}
		}
	}
	if p.nonmodal {
		paint(dst)
	} else {
		dst.FocusTrap(p, p.Hide, paint)
	}
}

// dismissEscape closes the innermost open nonmodal child popup, or p itself.
func (p *PopupWidget) dismissEscape() {
	for i := len(p.children) - 1; i >= 0; i-- {
		if c := p.children[i]; c.IsOpen() {
			if c.nonmodal {
				c.dismissEscape()
			}
			return
		}
	}
	p.Hide()
}

// placeBelow lays the content out below or above the anchor, whichever side
// asks for unless only the other has the room, and aligns it across. It
// returns the content's size and place, how far along the anchor's side its
// entrance grows from, and the side it ended on.
func (p *PopupWidget) placeBelow(screen ggui.Size, anchor ggui.Rect, side PopupSide, rtl bool) (ggui.Size, ggui.Point, float64, PopupSide) {
	// The content stays edge inside the window: its room on each side of
	// the anchor, and across, ends there. Across the anchor the popup shifts
	// along the window's width to fit, so it gets the full width inside edge.
	edge := p.edge
	minW := anchor.Size.W
	if p.ownWidth {
		minW = 0
	}
	maxW := max(screen.W-2*edge, minW)
	room, other := popupRoom(screen, anchor, side, p.gap, edge)
	probeH := ggui.Unbounded
	if screen.H != ggui.Unbounded {
		// Measure within the largest available vertical side so virtualized
		// lists inside a scrolling popup never see an unbounded viewport.
		most := p.most(screen.H)
		room, other = min(room, most), min(other, most)
		probeH = max(room, other, 0)
	}
	defer ggui.EndParentLayoutIn(p.env, &p.content)
	layoutContent := func(cs ggui.Constraints) ggui.Size {
		defer ggui.EnterLayoutSlotIn(p.env, &p.content, 0).Leave()
		return p.effect.Layout(cs, p.env)
	}
	natural := layoutContent(ggui.Constraints{MinW: minW, MaxW: maxW, MaxH: probeH}.Hugging(ggui.AxisBoth))
	if natural.H > room && other > room {
		room, side = other, popupOppositeSide(side)
	}
	size := natural
	if size.H > room {
		size = layoutContent(ggui.Constraints{MinW: minW, MaxW: maxW, MaxH: max(room, 0)}.Hugging(ggui.AxisBoth))
	}
	y := anchor.Origin.Y + anchor.Size.H + p.gap
	if side == PopupTop {
		above := anchor.Origin.Y - p.gap - edge
		y = max(anchor.Origin.Y-p.gap-min(size.H, max(above, 0)), edge)
	}
	x, along := alignPopupTopBottom(anchor, size, p.align, p.alignOffset, rtl)
	if screen.W != ggui.Unbounded {
		x = xutil.Clamp(x, edge, max(screen.W-edge-size.W, edge))
	}
	return size, ggui.Pt(x, y), along, side
}

// placeBeside is placeBelow for a popup to the left or right of its anchor.
func (p *PopupWidget) placeBeside(screen ggui.Size, anchor ggui.Rect, side PopupSide) (ggui.Size, ggui.Point, float64, PopupSide) {
	edge := p.edge
	maxH := ggui.Unbounded
	if screen.H != ggui.Unbounded {
		maxH = max(min(screen.H-2*edge, p.most(screen.H)), 0)
	}
	room, other := popupRoom(screen, anchor, side, p.gap, edge)
	probeW := ggui.Unbounded
	if screen.W != ggui.Unbounded {
		// Measure within the largest available horizontal side first so
		// wide content does not thrash the single-entry layout cache on
		// every paint frame while the popup is open.
		probeW = max(room, other, 0)
	}
	defer ggui.EndParentLayoutIn(p.env, &p.content)
	layoutContent := func(cs ggui.Constraints) ggui.Size {
		defer ggui.EnterLayoutSlotIn(p.env, &p.content, 0).Leave()
		return p.effect.Layout(cs, p.env)
	}
	natural := layoutContent(ggui.Loose(ggui.Sz(probeW, maxH)).Hugging(ggui.AxisBoth))
	if natural.W > room && other > room {
		room, side = other, popupOppositeSide(side)
	}
	size := natural
	if size.W > max(room, 0) {
		size = layoutContent(ggui.Loose(ggui.Sz(max(room, 0), maxH)).Hugging(ggui.AxisBoth))
	}
	x := anchor.Origin.X + anchor.Size.W + p.gap
	if side == PopupLeft {
		x = max(anchor.Origin.X-p.gap-size.W, edge)
	}
	y, along := alignPopupLeftRight(anchor, size, p.align, p.alignOffset)
	if screen.H != ggui.Unbounded {
		y = xutil.Clamp(y, edge, max(screen.H-edge-size.H, edge))
	}
	return size, ggui.Pt(x, y), along, side
}

// popupScrim covers the window under an open popup: a press closes the
// popup and goes no further, while hovering and scrolling pass through.
type popupScrim struct{ p *PopupWidget }

func (s popupScrim) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		if s.p.nonmodal {
			if s.p.keepFocus && s.p.anchorRect.Contains(ev.Pos) {
				// Nonmodal popups that keep focus in their anchor (such as a
				// combobox under its input field) let presses inside the anchor
				// reach interactive controls (caret, Clear, chip Remove, chevron
				// toggle) without dismissing or swallowing them.
				return false
			}
			s.p.SetOpen(false)
			return s.p.anchorRect.Contains(ev.Pos)
		}
		s.p.Hide()
		return true
	case ggui.PointerUp, ggui.PointerTap:
		return !s.p.nonmodal
	}
	return false
}

// popupSink keeps presses inside the content from reaching the scrim.
type popupSink struct{}

func (popupSink) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerScroll:
		return false
	case ggui.PointerUp, ggui.PointerTap, ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
		ggui.NoRepaint()
		return true
	}
	return true
}

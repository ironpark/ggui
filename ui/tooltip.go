package ui

import (
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// TooltipWidget shows a short text near its child after the cursor has
// rested on it. Build one with Tooltip.
type TooltipWidget struct {
	widgetseal.Impl
	props        property.Owner
	child        ggui.Widget
	tip          *widget.TextWidget
	keys         *KbdWidget    // the shortcut hint, if any, as a key cap
	hint         string        // what Shortcut set, before the child's chord
	text         func() string // the text, asked as the tip opens; nil keeps tip's
	delay        time.Duration
	delaySet     bool // Delay was called; otherwise the theme's TooltipDelay
	pad          ggui.EdgeInsets
	arrow        bool
	side         widget.PopupSide
	align        widget.PopupAlignment
	alignOffset  float64
	placed       widget.PopupSide // the side the tip was last painted on
	arrowAt      float64          // how far along the surface's edge the arrow points
	disabled     bool
	disabledProp property.Value[bool]
	escaped      bool // Escape dismissed the tip, as of the last paint
	open         bool // the tip is open, as of the last paint
	// when, if set, is asked as the tip would open: the tip shows only
	// while it holds. OverflowTooltip asks whether its text is cut short.
	when func() bool
	// focusOpens reports whether keyboard focus opens the tip; nil means
	// focus on a widget the child painted. Tabs, whose strip takes focus
	// as a whole, opens the shown tab's.
	focusOpens func(dst *ggui.Canvas, r ggui.Rect) bool

	box     *widget.BoxWidget
	effect  *widget.TransitionWidget
	env     ggui.Env
	theme   *theme.Theme
	look    tooltipLook
	userKey any
	autoID  any
}

type tooltipAnchorKey struct{ id any }

func (t *TooltipWidget) anchor() ggui.Anchor {
	if t.userKey != nil && comparableKey(t.userKey) {
		return ggui.Anchor{ID: tooltipAnchorKey{id: t.userKey}}
	}
	if t.autoID != nil && comparableKey(t.autoID) {
		return ggui.Anchor{ID: tooltipAnchorKey{id: t.autoID}}
	}
	return ggui.Anchor{ID: t}
}

// tooltipHover is the hover timer, retained on the Canvas by Rect so a
// tooltip rebuilt every frame still opens.
type tooltipHover struct {
	since     time.Time
	dismissed bool // pressed since the pointer came over it
	reveal    ggui.Motion
	escape    *bool
}

// tooltipCue is what may open a tip in a frame: the pointer over its child,
// keyboard focus on it, the frame's time, and how long the pointer must
// rest before the tip opens.
type tooltipCue struct {
	hovered, focused bool
	now              time.Time
	delay            time.Duration
}

// timeRest times the pointer's rest on the child: from when it came over,
// or the delay earlier when another tip of the window was open within
// tooltipSkipDelay before, as of warm. A press while it is over the child
// dismisses the tip until it leaves.
func (h *tooltipHover) timeRest(dst *ggui.Canvas, c tooltipCue, warm time.Time) {
	if c.hovered && h.since.IsZero() {
		h.since = c.now
		if !warm.IsZero() && c.now.Sub(warm) < tooltipSkipDelay {
			h.since = c.now.Add(-c.delay) // another tip was just open
		}
	}
	if !c.hovered {
		h.since, h.dismissed = time.Time{}, false
	}
	if c.hovered && dst.PointerPressed() {
		h.dismissed = true
	}
}

// resting reports whether the pointer rests on the child and no press has
// dismissed the tip.
func (h *tooltipHover) resting(c tooltipCue) bool { return c.hovered && !h.dismissed }

// escaped reports whether Escape dismissed the tip, forgetting it once
// neither the pointer nor focus is on the child. escape is shared with the
// shortcut decideOpen adds, which outlives the paint; only a tip that
// opened has one.
func (h *tooltipHover) escaped(c tooltipCue) bool {
	escaped := h.escape != nil && *h.escape
	if escaped && !c.hovered && !c.focused {
		*h.escape, escaped = false, false
	}
	return escaped
}

const (
	// tooltipMaxWidth is the most a tip's text runs to before it wraps:
	// shadcn's max-w-xs.
	tooltipMaxWidth = 320
	// tooltipGap is the room between a tip's body and its anchor, which
	// the arrow, when there is one, stands in.
	tooltipGap = 4
	// tooltipSkipDelay is how soon after a tip was last open another
	// opens without its delay: running the cursor along a toolbar shows
	// each button's tip at once. shadcn/ui's skipDelayDuration.
	tooltipSkipDelay = 300 * time.Millisecond
)

// tooltipWarm is when a tip of the window was last open, retained under
// a key of its own and kept by every tooltip painted; see tooltipSkipDelay.
var (
	tooltipWarmKey  byte
	tooltipWarm     = ggui.Anchor{ID: &tooltipWarmKey}
	tooltipWarmSlot = ggui.NewSlot[time.Time]("tooltip last open")
)

// tooltipEscape closes an open tip.
var tooltipEscape = ggui.MustChord("escape")

var tooltipSlot = ggui.NewSlot[tooltipHover]("tooltip hover")

// Tooltip shows text above child once the cursor rests on it, or while keyboard focus is within child. A press closes it, and
// it stays closed until the cursor leaves and comes back; focus a click
// gives the child does not open it, as focus moved with the keyboard does. It registers no hit
// region, so the child gets every event, and paints through Canvas.Overlay.
func Tooltip(child ggui.Widget, text string) *TooltipWidget {
	t := &TooltipWidget{child: child, tip: widget.Text(text), delay: 0, arrow: true, side: widget.PopupTop, placed: widget.PopupTop, align: widget.PopupCenter, autoID: autoKey()}
	t.box = widget.Box(t.tip)
	t.effect = widget.PopIn(tooltipSurface{t: t})
	return t
}

// Key gives the tooltip an explicit mount identity so its hover and open state
// survive both rebuilds and trigger rect changes (such as scrolling).
func (t *TooltipWidget) Key(k any) *TooltipWidget {
	t.userKey = k
	return t
}

// TooltipText is Tooltip with text asked for while the tip is shown, for
// text that goes stale, such as how long until something happens.
func TooltipText(child ggui.Widget, text func() string) *TooltipWidget {
	t := Tooltip(child, "")
	t.text = text
	return t
}

// OverflowTooltip shows the whole of text once the cursor rests on it, and
// only while it is cut short: while a line of it ends in an ellipsis under
// Ellipsis, or MaxLines left lines out. Text that fits shows no tip, so a
// column of names has one on the names too long for it and none on the
// rest.
//
//	ui.OverflowTooltip(widget.Text(name).NoWrap().Ellipsis())
//
// The tip reads the text as it opens, so it follows a TextOf or a
// BindContent.
func OverflowTooltip(text *widget.TextWidget) *TooltipWidget {
	t := TooltipText(text, text.String)
	t.when = text.Truncated
	return t
}

// Shortcut shows a key hint after the text, written the way
// MenuItemEntry.Shortcut writes it: "Undo ⌘Z". Around a Button with a
// Shortcut, the tip shows the button's chord without this.
func (t *TooltipWidget) Shortcut(s string) *TooltipWidget {
	defer property.Watch(&t.props, &t.hint)()
	t.hint = s
	return t
}

// Disabled suppresses the tooltip while leaving its child interactive.
func (t *TooltipWidget) Disabled(v bool) *TooltipWidget {
	property.Set(&t.props, &t.disabledProp, v)
	t.disabled = v
	return t
}

// BindDisabled follows whether the tooltip is suppressed.
func (t *TooltipWidget) BindDisabled(r ggui.Readable[bool]) *TooltipWidget {
	property.Bind(&t.props, &t.disabledProp, r, "BindDisabled")
	return t
}

// Arrow shows or hides the directional arrow (shown by default).
func (t *TooltipWidget) Arrow(v bool) *TooltipWidget {
	defer property.Watch(&t.props, &t.arrow)()
	t.arrow = v
	return t
}

// Side sets the side of the child the tip opens on, widget.PopupTop by
// default. It opens on the opposite side when only that one has the room,
// and the arrow points at the child from wherever the tip ends up.
func (t *TooltipWidget) Side(v widget.PopupSide) *TooltipWidget {
	defer property.Watch(&t.props, &t.side)()
	t.side = v
	return t
}

// Align sets where the tip sits along the child's side: centered by
// default, or lined up with its logical start or end.
func (t *TooltipWidget) Align(v widget.PopupAlignment) *TooltipWidget {
	defer property.Watch(&t.props, &t.align)()
	t.align = v
	return t
}

// AlignOffset moves the tip along the child's side, away from the edge
// Align lines it up with; see widget.PopupWidget.AlignOffset.
func (t *TooltipWidget) AlignOffset(v float64) *TooltipWidget {
	defer property.Watch(&t.props, &t.alignOffset)()
	t.alignOffset = v
	return t
}

// Delay sets how long the cursor must rest before the tip appears. Unset,
// it is the theme's TooltipDelay. Once a tip has opened, the next opens at
// once if the cursor comes to it soon after.
func (t *TooltipWidget) Delay(d time.Duration) *TooltipWidget {
	defer property.Watch(&t.props, &t.delay)()
	t.delay, t.delaySet = d, true
	return t
}

// Layout implements ggui.Widget.
func (t *TooltipWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer t.props.Layout().EndLayout()
	t.disabled = t.disabledProp.Get()
	t.theme = themeOf(env)
	t.look = tooltipLookOf(t.theme, env)
	// The text's style comes down with env, not set on it, which would keep
	// what a theme no longer says once another takes its place.
	t.env = env.WithText(t.theme.Caption.Merge(t.look.Text))
	t.pad = t.look.Pad
	t.showKeys()
	if t.keys != nil {
		// A key hint is a block of its own, and sits closer to the edge
		// than text does.
		if env.Direction() == ggui.DirRTL {
			t.pad.Left = t.theme.Space * .75
		} else {
			t.pad.Right = t.theme.Space * .75
		}
	}
	t.box.Padding(t.pad).Fill(t.look.Fill).Radius(t.look.radius)
	if t.look.Shadow != (ggui.ShadowStyle{}) {
		t.box.Shadow(t.look.Shadow)
	} else {
		t.box.Shadow() // the theme before may have had one
	}
	return ggui.MeasureWidget(t.child, c, env)
}

// showKeys puts the shortcut hint, Shortcut's or else the child's chord,
// after the text, building the row the first time there is one.
func (t *TooltipWidget) showKeys() {
	label := shortcutLabel(t.hint)
	if c, ok := t.child.(chorded); ok && label == "" {
		if chord, ok := c.ShortcutChord(); ok {
			label = chord.Label()
		}
	}
	if label == "" {
		if t.keys != nil {
			t.keys = nil
			t.box = widget.Box(t.tip)
			t.effect = widget.PopIn(tooltipSurface{t: t})
		}
		return
	}
	if t.keys == nil {
		t.keys = Kbd(label)
		t.box = widget.Box(widget.Row(t.tip, t.keys).Gap(themeOrDefault(t.theme).Space * .75).Align(widget.AlignCenter))
		t.effect = widget.PopIn(tooltipSurface{t: t})
	}
	t.keys.Content(label)
}

// Baseline implements ggui.Baseliner: the child's.
func (t *TooltipWidget) Baseline() (float64, bool) {
	if b, ok := t.child.(ggui.Baseliner); ok {
		return b.Baseline()
	}
	return 0, false
}

// Paint implements ggui.Widget.
func (t *TooltipWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	th := themeOrDefault(t.theme)
	focused := dst.PaintFocus(t.child, r) && dst.FocusVisible()
	if t.focusOpens != nil {
		focused = t.focusOpens(dst, r)
	}
	// A part a Scroll keeps out of view is not under the pointer.
	cue := tooltipCue{hovered: dst.PointerIn(dst.Visible(r)), focused: focused, now: ggui.FrameTime(), delay: t.delay}
	if !t.delaySet {
		cue.delay = th.TooltipDelay
	}
	at := t.anchor()
	state, kept := dst.Retained(at, tooltipSlot)
	if !kept {
		// An idle tooltip keeps nothing: it comes back closed, so that
		// opening still eases in.
		state.reveal.MoveTo(0, cue.now, 0)
	}
	open := t.decideOpen(dst, &state, cue)
	t.open = open
	var how TooltipMotion
	if t.look.Motion != nil {
		how = *t.look.Motion
	}
	if how.Duration <= 0 {
		how.Duration = th.MotionFast
	}
	progress := state.reveal.Easing(how.Easing).Toggle(open, cue.now, t.env.Motion(how.Duration))
	// Kept only while it has something to keep: every tooltip on screen
	// would otherwise store its idle state each frame.
	if cue.hovered || open || progress > 0 || state.dismissed || t.escaped {
		dst.Retain(at, tooltipSlot, state)
	}
	if !open && progress <= 0 {
		return
	}
	if t.text != nil {
		t.tip.Content(t.text())
	}
	t.effect.InternalFollow(state.reveal, !open, widgetseal.Token{}) // text-only content never accepts input
	dst.Overlay(func(dst *ggui.Canvas) { t.paintTip(dst, r) })
}

// decideOpen reports whether the tip is open this frame: on keyboard
// focus, or once the pointer has rested on the child for the delay, unless
// the tip is disabled or Escape dismissed it. It keeps the window's tips
// warm, lets Escape close the open tip, and wakes the window when a rest
// under way will have lasted the delay.
func (t *TooltipWidget) decideOpen(dst *ggui.Canvas, state *tooltipHover, cue tooltipCue) bool {
	warm, _ := dst.Retained(tooltipWarm, tooltipWarmSlot)
	state.timeRest(dst, cue, warm)
	escaped := state.escaped(cue)
	t.escaped = escaped
	disabled := t.disabled || (t.when != nil && !t.when())
	open := !disabled && !escaped && (cue.focused || (state.resting(cue) && cue.now.Sub(state.since) >= cue.delay))
	if open {
		warm = cue.now
	}
	if !warm.IsZero() {
		dst.Retain(tooltipWarm, tooltipWarmSlot, warm)
	}
	if open {
		if state.escape == nil {
			state.escape = new(bool)
		}
		escape := state.escape
		dst.Shortcut(tooltipEscape, func() { *escape = true; ggui.Invalidate(t.env) })
	}
	if !open && !disabled && !escaped && state.resting(cue) {
		ggui.WakeAt(state.since.Add(cue.delay))
	}
	return open
}

func (t *TooltipWidget) paintTip(dst *ggui.Canvas, anchor ggui.Rect) {
	screen := dst.Size()
	maxW := float64(tooltipMaxWidth)
	if screen.W > 0 {
		maxW = min(maxW, screen.W)
	}
	maxH := ggui.Unbounded
	if screen.H > 0 {
		maxH = screen.H
	}
	// The surface is the body and, on the side facing the anchor, the
	// arrow. Which side that is takes the body's size to settle, and the
	// opposite side is along the same axis, so the size holds either way.
	rtl := t.env.Direction() == ggui.DirRTL
	_, t.placed, _ = widget.PlacePopup(ggui.Size{}, widget.PopupPlacement{Anchor: anchor, Side: t.side, Align: t.align, RTL: rtl})
	// Already in the overlay. Only the built-in text and arrow are measured here.
	size := t.effect.Layout(ggui.Loose(ggui.Sz(maxW, maxH)), t.env)
	body := size
	if t.arrow {
		if t.horizontal() {
			body.W -= t.look.reach
		} else {
			body.H -= t.look.reach
		}
	}
	at, placed, _ := widget.PlacePopup(screen, widget.PopupPlacement{
		Anchor:      anchor,
		Size:        body,
		Side:        t.side,
		Align:       t.align,
		AlignOffset: t.alignOffset,
		Gap:         t.look.gap,
		RTL:         rtl,
	})
	t.placed = placed
	// Keep the arrow pointed at the anchor when collision shifts the body,
	// without letting it emerge from one of the rounded corners.
	extent, center := body.W, anchor.Center().X-at.Origin.X
	if t.horizontal() {
		extent, center = body.H, anchor.Center().Y-at.Origin.Y
	}
	margin := min(t.look.radius+max(t.look.half, t.look.reach), extent/2)
	t.arrowAt = clamp(center, margin, extent-margin)
	if t.arrow {
		switch placed {
		case widget.PopupBottom:
			at.Origin.Y -= t.look.reach
		case widget.PopupRight:
			at.Origin.X -= t.look.reach
		}
		at.Size = size
	}
	along := t.arrowAt / max(extent, 1)
	if t.look.Motion != nil && t.look.Motion.InPlace {
		t.effect.GrowFrom(placed, along)
	} else {
		t.effect.PopFrom(placed, along)
	}
	dst.Node(at, ggui.SemanticsNode{Role: ggui.RoleGroup}, func(dst *ggui.Canvas) { dst.Paint(t.effect, at) })
}

// horizontal reports whether the tip was last placed to the left or right
// of its child.
func (t *TooltipWidget) horizontal() bool {
	return t.placed == widget.PopupLeft || t.placed == widget.PopupRight
}

// tooltipSurface includes the arrow in the same transition layer as the body.
// A square with 2px rounded corners, 10px without a TooltipStyle, rotated 45
// degrees, forms its tip. Its protrusion is in the body-to-anchor gap, on
// whichever side of the body faces the anchor.
type tooltipSurface struct {
	widgetseal.Impl
	t *TooltipWidget
}

func (s tooltipSurface) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	arrow := pick(s.t.arrow, s.t.look.reach, 0.0)
	inner := c
	if s.t.horizontal() {
		inner.MinW = max(0, inner.MinW-arrow)
		inner.MaxW = max(0, inner.MaxW-arrow)
	} else {
		inner.MinH = max(0, inner.MinH-arrow)
		inner.MaxH = max(0, inner.MaxH-arrow)
	}
	// The tip is the inverse of the page, and so is a key cap on it, unless
	// a TooltipStyle has it otherwise.
	size := s.t.box.Layout(inner, env.With(KbdInverseKey, s.t.look.inverse))
	if s.t.horizontal() {
		size.W += arrow
	} else {
		size.H += arrow
	}
	return c.Constrain(size)
}

func (s tooltipSurface) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := s.t
	line := pick(t.look.Border != nil, themeOrDefault(t.theme).BorderWidth, 0)
	outline := func(r ggui.Rect) {
		if line > 0 {
			dst.StrokeRoundRect(r, t.look.radius, line, t.look.Border)
		}
	}
	if !t.arrow || t.look.reach <= 0 {
		dst.Paint(t.box, r)
		outline(r)
		return
	}
	reach, inset := t.look.reach, t.look.inset
	body := r
	var center ggui.Point
	// beside is what the arrow may paint over: the gap, and the line around
	// the body where the arrow leaves it.
	beside := r
	switch t.placed {
	case widget.PopupBottom:
		body.Origin.Y += reach
		body.Size.H = max(0, body.Size.H-reach)
		center = ggui.Pt(body.Origin.X+t.arrowAt, body.Origin.Y+inset)
		beside.Size.H = reach + line
	case widget.PopupLeft:
		body.Size.W = max(0, body.Size.W-reach)
		center = ggui.Pt(body.Origin.X+body.Size.W-inset, body.Origin.Y+t.arrowAt)
		beside.Origin.X += body.Size.W - line
		beside.Size.W = reach + line
	case widget.PopupRight:
		body.Origin.X += reach
		body.Size.W = max(0, body.Size.W-reach)
		center = ggui.Pt(body.Origin.X+inset, body.Origin.Y+t.arrowAt)
		beside.Size.W = reach + line
	default:
		body.Size.H = max(0, body.Size.H-reach)
		center = ggui.Pt(body.Origin.X+t.arrowAt, body.Origin.Y+body.Size.H-inset)
		beside.Origin.Y += body.Size.H - line
		beside.Size.H = reach + line
	}
	half := t.look.half
	sq := ggui.Rct(center.Sub(ggui.Pt(half, half)), ggui.Sz(2*half, 2*half))
	arrow := func(dst *ggui.Canvas) {
		dst.TransformBounds(sq.Grow(2), ggui.Affine{}.Rotate(math.Pi/4).About(center), func(dst *ggui.Canvas) {
			dst.FillRoundRect(sq, 2, t.look.Fill)
			if line > 0 {
				dst.StrokeRoundRect(sq, 2, line, t.look.Border)
			}
		})
	}
	if t.look.Border == nil {
		arrow(dst)
		dst.Paint(t.box, body)
		return
	}
	// With a line around the two of them the arrow goes over the body's, and
	// only outside of it.
	dst.Paint(t.box, body)
	outline(body)
	arrow(dst.Clip(beside))
}

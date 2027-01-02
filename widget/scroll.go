package widget

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/bridge"
	"github.com/ironpark/ggui/internal/kinetics"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// ScrollViewport is what a Scroll tells the subtree it lays out: how far along
// the scroll axis the window starts and how long it is, in logical pixels.
// A list that knows its items' sizes can then lay out only the ones in
// view; EachKeyed does with ItemExtent.
type ScrollViewport struct {
	Offset, Extent float64
	Horizontal     bool
}

var (
	viewportKey = ggui.NewEnvKey[ScrollViewport]("viewport")
	// The window of the nearest Scroll along each axis: a list inside a
	// Scroll that scrolls the other way, as a diff's long lines do, is
	// still windowed by the one along its own.
	viewportXKey = ggui.NewEnvKey[ScrollViewport]("viewport x")
	viewportYKey = ggui.NewEnvKey[ScrollViewport]("viewport y")
)

// ScrollViewportOf returns the window of the nearest enclosing Scroll, if any.
func ScrollViewportOf(env ggui.Env) (ScrollViewport, bool) { return env.Get(viewportKey) }

// viewportAlong returns the window of the nearest enclosing Scroll that
// scrolls along the x axis, for horizontal, or the y axis.
func viewportAlong(env ggui.Env, horizontal bool) (ScrollViewport, bool) {
	return env.Get(xutil.Pick(horizontal, viewportXKey, viewportYKey))
}

// ScrollWidget shows a window onto a child that may be taller (or, with
// Horizontal, wider) than the space it has, and moves that window with the
// wheel or by dragging the scrollbar thumb. Build one with Scroll.
type ScrollWidget struct {
	widgetseal.Impl
	// hold is the scroll as a layout boundary: where the last paint put
	// the viewport in the window, and whether it could tell, and the
	// layouts it holds within it; see LayoutBoundary. containedMove is that
	// the content made a contained move since the last paint or as the
	// last layout ran, and movedSinceLayout that it made one since the last
	// layout began, which asks for another; see contain.
	hold             ggui.LayoutBoundary
	containedMove    bool
	movedSinceLayout bool
	props            property.Owner
	child            ggui.Widget
	horizontal       bool
	gutter           bool // the bar has a lane of its own beside the content
	lane             float64
	grab             float64 // how far from its edge the thumb is grabbed at most, where set
	speed            float64
	bar              color.Color
	barSet           bool
	autoHide         bool
	autoHideUntil    time.Time
	autoHideHovered  bool
	autoHideLastOff  float64
	autoHideInit     bool
	bound            ggui.Binding[float64]
	offset           float64
	follow           bool
	id               any

	// FollowEnd's state. A scroll laid out for the first time cannot know
	// yet whether it replaces one that was at its end, as Adopt says only
	// at paint, so it leaves the decision to Paint.
	laidOut, decideAtPaint bool
	adoptedAtEnd           *bool // whether the scroll it adopted was at its end
	pauseFollow            bool  // an external move away from the end wins until paint

	childSize   ggui.Size
	viewport    ggui.Size
	laidAt      float64   // the offset the child was last laid out for
	anchorShift float64   // how far the child asked, as it laid out, to move to keep what is in view
	rect        ggui.Rect // where the window was last painted
	// space is the coordinate space rect is in, nil for the window's; see
	// bridge.CanvasSpace.
	space any
	// across is the Scroll of the other axis this one pans its content
	// inside, and barIn the part of rect the bar is kept in: what that
	// Scroll shows of it. See barWindow.
	across   *ScrollWidget
	barIn    ggui.Rect
	thumbHit ggui.Rect
	// thumbID is the thumb's HitID as last boxed: of the key, or for a
	// scroll with none of where its bar is.
	thumbID               any
	barEnv                ggui.Env // the last layout's: the bar is styled by it, and relayout asks under it
	thumbHovered          bool
	dragging              bool
	dragStart, dragOffset float64

	phys scrollPhysics // overscroll, snapping and animated scrolls; see scrollPhysics

	fade float64 // how far in the content fades out at an end with more past it
	// fadeStart and fadeEnd are fade at the start and the end, apart; see
	// FadeEnds. fadeApart says they are set.
	fadeStart, fadeEnd float64
	fadeApart          bool

	origin        string // where Scroll was created, in a ggui_debug build
	unboundedAxis string // non-empty when the last layout received Unbounded on the scroll axis

	// Cached derived Env values so unchanged parent Env / viewport avoid
	// repeating Env.With calls and envMemo lookups.
	cachedEnvValid bool
	cachedHoriz    bool
	cachedWithin   ggui.Env
	cachedPortEnv  ggui.Env
	cachedVP       ScrollViewport
	cachedChildEnv ggui.Env
}

// Key gives the scroll an identity, so a rebuilt one that also moved keeps
// its offset. Without one its Rect identifies it.
func (s *ScrollWidget) Key(k any) *ScrollWidget {
	s.id, s.thumbID = k, nil
	return s
}

// HitID implements Identified.
func (s *ScrollWidget) HitID() any { return s.id }

// Adopt implements Adopter: a rebuilt scroll keeps its offset.
func (s *ScrollWidget) Adopt(prev any) {
	if p, ok := prev.(*ScrollWidget); ok {
		s.dragging, s.dragStart, s.dragOffset = p.dragging, p.dragStart, p.dragOffset
		s.thumbHovered = p.thumbHovered
		s.autoHideUntil = p.autoHideUntil
		s.autoHideHovered = p.autoHideHovered
		s.autoHideLastOff = p.autoHideLastOff
		s.autoHideInit = p.autoHideInit
		s.phys.adopt(s, p)
		if s.laidOut {
			s.clampOver()
		} else if s.phys.mode == OverscrollClamp {
			s.phys.over = 0
			s.phys.relaxing = false
		}
		defer s.phys.reapply(s) // once the offset is adopted too
		atEnd := p.laidOut && !s.phys.animating && p.atEnd()
		s.adoptedAtEnd = &atEnd
		if s.bound != nil {
			return
		}
		off := p.position()
		if s.laidOut {
			off = xutil.Clamp(off, 0, s.maxOffset())
		}
		s.offset = off
		if s.offset != s.laidAt {
			s.relayout()
			reactive.RequestLayout()
		}
	}
}

// Scroll lets child take any height and scrolls it within the space Scroll
// is given. The offset lives in the widget and carries across a rebuild;
// bind it to a StateValue with Offset to read or set it.
func Scroll(child ggui.Widget) *ScrollWidget {
	mustChild("Scroll", child)
	return &ScrollWidget{child: child, id: reactive.AutoID(), origin: reactive.Origin()}
}

// Horizontal scrolls along the x axis instead of the y axis. A mouse wheel
// scrolls it with Shift held, as input turns a vertical scroll made with
// Shift into a horizontal one; see ggui.PointerEvent.Mods.
func (s *ScrollWidget) Horizontal() *ScrollWidget { s.horizontal = true; return s }

// FadeEdges fades the content out over width logical pixels at an end
// with more of it past that end, and as the end comes near, the fade
// narrows to nothing: a hint that the content goes on, without a line or
// a surface. It paints the content through a layer.
func (s *ScrollWidget) FadeEdges(width float64) *ScrollWidget {
	if math.IsNaN(width) {
		width = 0
	}
	s.fade, s.fadeApart = max(width, 0), false
	return s
}

// FadeEnds is FadeEdges with a width for each end: start, the top or the
// left, and end. A zero leaves that end unfaded, as where something
// sticking at the start, a ui.TabGroup's label, stands in for the fade.
func (s *ScrollWidget) FadeEnds(start, end float64) *ScrollWidget {
	if math.IsNaN(start) {
		start = 0
	}
	if math.IsNaN(end) {
		end = 0
	}
	s.fadeStart, s.fadeEnd, s.fadeApart = max(start, 0), max(end, 0), true
	s.fade = max(s.fadeStart, s.fadeEnd)
	return s
}

// Gutter keeps a lane for the scrollbar beside the content, at the right
// of a vertical scroll and the foot of a horizontal one, so that the bar
// never lies over what the content ends with: a column of numbers at the
// end of each row, the last line of a log. The lane is as wide as the
// thumb is grabbed across, 10 pixels or what it grows to under the pointer
// with the style's margin on both sides, and the content is cut at it. It
// is kept whether or not the content is long enough to scroll, as
// CSS's scrollbar-gutter: stable keeps it, so nothing moves sideways when
// a list grows past its viewport. A scroll whose bar is hidden, Bar(nil),
// keeps none. A scroll that pans a content both ways inside a Scroll of
// the other axis keeps its bar in that lane, at the content's far edge,
// rather than along the edge of the outer window; see Scroll.
func (s *ScrollWidget) Gutter() *ScrollWidget {
	defer property.Watch(&s.props, &s.gutter)()
	s.gutter = true
	return s
}

// ScrollLane reports how wide the scrollbar lane is for a vertical scroll
// under env beside content that keeps pad free on the scrollbar edge: pad
// where the bar fits inside it, otherwise the thumb's grab width.
func ScrollLane(env ggui.Env, pad float64) float64 {
	s := env.ScrollStyle()
	if pad >= max(s.Thickness, s.HoverThickness)+2*s.Margin {
		return pad
	}
	return thumbGrabWidth(s)
}

// BarLane caps how far from the scrollbar edge the vertical thumb can be
// grabbed, matching ScrollLane so the bar does not overlap adjacent content.
// Zero or negative values restore the default grab width.
func (s *ScrollWidget) BarLane(px float64) *ScrollWidget {
	s.grab = xutil.NonNegFinite(px)
	return s
}

// Speed sets how many pixels one unit of a wheel moves, in place of what
// the platform scrolls for it, which is the default and what its other
// applications do: see PointerEvent.ScrollBy. Zero is that default again.
// A trackpad's scroll and a pan are in pixels already, and move by them.
func (s *ScrollWidget) Speed(px float64) *ScrollWidget {
	defer property.Watch(&s.props, &s.speed)()
	if math.IsNaN(px) || math.IsInf(px, 0) {
		px = 0
	}
	s.speed = px
	return s
}

// Bar overrides the inherited scrollbar color; nil hides the bar.
func (s *ScrollWidget) Bar(c color.Color) *ScrollWidget {
	defer property.Watch(&s.props, &s.bar)()
	defer property.Watch(&s.props, &s.barSet)()
	s.bar, s.barSet = c, true
	return s
}

// AutoHide fades the scrollbar thumb out after scrolling stops and shows it
// again when scrolling resumes, the pointer hovers the scrollbar lane, or
// AlwaysShowScrollbars is true in the environment.
func (s *ScrollWidget) AutoHide() *ScrollWidget {
	defer property.Watch(&s.props, &s.autoHide)()
	s.autoHide = true
	return s
}

// BindOffset binds the scroll position to sig: wheel input writes it, and
// writing it scrolls. Use it to keep the position across rebuilds or to
// scroll programmatically.
func (s *ScrollWidget) BindOffset(sig ggui.Binding[float64]) *ScrollWidget {
	property.Require(sig, "BindOffset")
	if s.bound == nil || reactive.BindingKey(s.bound) != reactive.BindingKey(sig) {
		s.bound = sig
		s.props.Changed()
	}
	return s
}

// FollowEnd keeps the window at the end as the content grows, the way a
// log or a terminal follows new lines, for as long as it is there: scrolling
// back stops following and scrolling to the end again resumes it. A new
// scroll starts at the end.
func (s *ScrollWidget) FollowEnd() *ScrollWidget {
	defer property.Watch(&s.props, &s.follow)()
	s.follow = true
	return s
}

// Offset detaches a binding and sets local scroll position, clamped at layout.
func (s *ScrollWidget) Offset(v float64) *ScrollWidget {
	if math.IsNaN(v) {
		v = 0
	}
	if c := s.keyCtrl(); c != nil {
		c.clearKey()
	}
	if s.bound != nil || !property.Equal(s.offset, v) {
		s.bound = nil
		s.offset = v
		s.props.Changed()
	}
	return s
}

func (s *ScrollWidget) extent(sz ggui.Size) float64 { return xutil.Pick(s.horizontal, sz.W, sz.H) }

func (s *ScrollWidget) maxOffset() float64 {
	over := s.extent(s.childSize) - s.extent(s.viewport)
	if over < scrollSlack {
		return 0
	}
	return over
}

// scrollSlack is how far content may reach past its viewport and still
// fit it. Sizes are sums of fractions, and a viewport given back the
// height its content asked for, less a header added and taken away again,
// can come out a rounding error short: that is nothing to scroll, and a
// bar for it would be a thumb as long as its track. Half a pixel is what
// atEnd already takes for the end.
const scrollSlack = 0.5

func (s *ScrollWidget) rawPosition() float64 {
	if s.bound != nil {
		return reactive.Peek(s.bound)
	}
	return s.offset
}

func (s *ScrollWidget) position() float64 {
	v := s.rawPosition()
	if math.IsNaN(v) || math.IsInf(v, -1) {
		return 0
	}
	if math.IsInf(v, 1) {
		if s.laidOut {
			return s.maxOffset()
		}
		return 0
	}
	return v
}

// scrollTo moves the window to v, clamped to the content; see contain.
func (s *ScrollWidget) scrollTo(v float64) {
	if math.IsNaN(v) {
		v = 0
	}
	v = xutil.Clamp(v, 0, s.maxOffset())
	raw := s.offset
	if s.bound != nil {
		raw = reactive.Peek(s.bound)
	}
	dirty := math.IsNaN(raw) || v != raw || math.IsNaN(s.laidAt) || v != s.laidAt
	s.contain(dirty, func() {
		if s.bound != nil {
			if math.IsNaN(raw) || v != raw {
				reactive.Set(s.bound, v)
				s.phys.recordSelfWrite(s)
			}
		} else if math.IsNaN(s.offset) || v != s.offset {
			s.offset = v
			reactive.RequestLayout() // what a virtualized child shows depends on it
		}
		if math.IsNaN(s.laidAt) || v != s.laidAt {
			s.relayout()
		}
	})
}

// relayout asks for the scroll's own layout, which lays its content out
// for the window where it is now: the scroll is the boundary, and the
// caches above it hold its last layout, so it asks with Relayout under the
// Env of its last layout, not with Invalidate. In contain, the layout it
// asks for is held within the viewport.
func (s *ScrollWidget) relayout() { ggui.Relayout(s.barEnv) }

// contain runs move, which changes what the viewport shows and nothing
// else when moves is set: the window moving, by the wheel, an animation or
// a dragged thumb, or the layout that move asks for. A scroll placed in
// the window, as its last paint found it, makes that change in its
// boundary's Contained, for the frame to paint the viewport alone; one it
// cannot place makes it as any other change. A bound offset is written
// contained too, but what reads it outside the scroll reacts outside the
// region, as any change there, and the frame that shows it is painted
// whole.
//
// The move asks for a layout, and the frame that runs it is contained too:
// a move between frames or in Paint, the next frame's, and one in Layout,
// as an animation steps there, the frame after, which Paint leaves
// containedMove set for.
func (s *ScrollWidget) contain(moves bool, move func()) {
	if !moves {
		move()
		return
	}
	if s.hold.Contained(move) {
		s.containedMove, s.movedSinceLayout = true, true
	}
}

// moved notes a move made already, in reactive.Contained, as one contain
// made, for a scroll that is placed; see wheel.
func (s *ScrollWidget) moved() {
	s.hold.Contained(func() {})
	s.containedMove, s.movedSinceLayout = true, true
}

// Layout implements Widget. After a contained move, all it changes laying
// the content out again for the new window, mounting what scrolls into it
// and keeping what is in view in place as it is measured, is contained in
// the viewport too, in every pass of the frame until Paint.
//
// The viewport is a layout boundary, and a layout it held is checked as
// any boundary's is, and so is one after a contained move: a viewport that
// grew or shrank with its content, as a Shrink scroll's does, moved what
// lies beside it, and the frame is painted whole; the next layout held is
// the business of the boundary around this one.
func (s *ScrollWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s.phys.syncExternalBound(s)
	inner, check := s.hold.Begin(env)
	s.movedSinceLayout = false
	var size ggui.Size
	contained := s.containedMove
	if contained {
		reactive.Contained(func() { size = s.layout(c, env, inner) })
	} else {
		size = s.layout(c, env, inner)
	}
	s.hold.End(check || contained, c, size, 0, false)
	return size
}

// layout lays the scroll out under env, and its content under within, the
// Env its boundary's Begin returned.
func (s *ScrollWidget) layout(c ggui.Constraints, env, within ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	s.barEnv = env
	if !s.barSet {
		s.bar = env.ScrollStyle().Color
	}
	inner := c.Max()
	s.lane = 0
	if s.gutter && ggui.ResolveColor(s.bar, env) != nil {
		style := env.ScrollStyle()
		// As wide as the thumb is grabbed across, so that no press on
		// the content lands on the bar; see thumbRects.
		s.lane = thumbGrabWidth(style)
	}
	s.unboundedAxis = ""
	if s.horizontal {
		if reactive.Debug && math.IsInf(c.MaxW, 1) {
			s.unboundedAxis = "width"
		}
		inner.W, inner.H = ggui.Unbounded, max(inner.H-s.lane, 0)
	} else {
		if reactive.Debug && math.IsInf(c.MaxH, 1) {
			s.unboundedAxis = "height"
		}
		inner.W, inner.H = max(inner.W-s.lane, 0), ggui.Unbounded
	}
	// Panning a content both ways inside the nearest Scroll, of the other
	// axis, with nothing bounding it across in between; see barWindow.
	s.across = nil
	if !s.gutter && math.IsInf(xutil.Pick(s.horizontal, c.MaxH, c.MaxW), 1) {
		if port := scrollPortOf(env); port != nil && port.horizontal != s.horizontal {
			s.across = port
		}
	}
	s.phys.step(s)
	// Judged against the last layout, before the content can grow. An
	// active scroll animation (such as a discrete wheel notch or ScrollTo
	// leaving the end) must not be snapped back to the end.
	prevMax := s.maxOffset()
	follow := s.follow && s.laidOut && !s.pauseFollow && !s.phys.animating && s.atEnd()
	if s.follow && !s.laidOut {
		s.decideAtPaint = true
	}
	s.laidAt = max(s.position(), 0)
	if s.autoHide {
		if s.autoHideInit && s.laidAt != s.autoHideLastOff {
			s.autoHideUntil = ggui.FrameTime().Add(autoHideScrollHold)
		}
		s.autoHideLastOff = s.laidAt
		s.autoHideInit = true
	}
	vp := ScrollViewport{Offset: s.laidAt, Extent: s.extent(c.Max()), Horizontal: s.horizontal}
	// Bind stable scroll-port keys before per-frame viewport keys so the
	// constant bindings hit envMemo and onlyUnreadViewportChanged stops at
	// the shared scroll-port tail. Cache both the scroll-port tail and the
	// full viewport Env when parent Env (and viewport) are unchanged.
	if s.cachedEnvValid && s.cachedHoriz == s.horizontal && sameScrollEnv(within, s.cachedWithin) {
		if s.cachedVP == vp {
			env = s.cachedChildEnv
		} else {
			env = s.cachedPortEnv.
				With(viewportKey, vp).
				With(xutil.Pick(s.horizontal, viewportXKey, viewportYKey), vp)
			s.cachedVP = vp
			s.cachedChildEnv = env
		}
	} else {
		portEnv := within.With(scrollPortKey, s).
			With(xutil.Pick(s.horizontal, scrollPortXKey, scrollPortYKey), s)
		env = portEnv.
			With(viewportKey, vp).
			With(xutil.Pick(s.horizontal, viewportXKey, viewportYKey), vp)
		s.cachedEnvValid = true
		s.cachedHoriz = s.horizontal
		s.cachedWithin = within
		s.cachedPortEnv = portEnv
		s.cachedVP = vp
		s.cachedChildEnv = env
	}
	// What the content builds as it is laid out, rows mounting as they
	// scroll in, reacts within the viewport too; see Layout.
	reactive.InRegion(&s.containedMove, func() { s.childSize = ggui.MeasureWidget(s.child, ggui.Loose(inner), env) })
	// Across its axis an unbounded scroll is as big as its content and the
	// bar's lane beside it; a horizontal scroll also hugs its content height
	// by default unless parent minimums demand more. Axes with c.Hug set
	// shrink to content (via widget.Hug/HugX/HugY or a parent flow's main axis).
	across := ggui.Sz(s.lane, 0)
	if s.horizontal {
		across = ggui.Sz(0, s.lane)
	}
	wantW := xutil.Bounded(c.MaxW, s.childSize.W+across.W)
	wantH := xutil.Bounded(c.MaxH, s.childSize.H+across.H)
	if s.horizontal {
		wantH = s.childSize.H + across.H
		if c.Hug&ggui.AxisX != 0 {
			wantW = s.childSize.W
		}
	} else {
		if c.Hug&ggui.AxisX != 0 {
			wantW = s.childSize.W + across.W
		}
		if c.Hug&ggui.AxisY != 0 {
			wantH = s.childSize.H
		}
	}
	s.viewport = c.Constrain(ggui.Sz(wantW, wantH))
	s.laidOut = true
	shift := s.anchorShift
	s.anchorShift = 0
	if shift != 0 && s.phys.animating {
		s.phys.anim.Shift(shift)
	}
	s.scrollTo(xutil.Pick(follow && s.maxOffset() > prevMax, s.maxOffset(), s.position()+shift))
	s.clampOver()
	s.phys.attach(s)
	return s.viewport
}

func isComparableColor(c color.Color) bool {
	if c == nil {
		return true
	}
	switch c.(type) {
	case color.RGBA, color.NRGBA, color.RGBA64, color.NRGBA64,
		color.Gray, color.Gray16, color.Alpha, color.Alpha16:
		return true
	}
	return false
}

func sameScrollEnv(a, b ggui.Env) bool {
	if isComparableColor(a.Text().Color) && isComparableColor(b.Text().Color) {
		return a == b
	}
	return xutil.Same(a, b)
}

// clampOver keeps any active overscroll within the current viewport's reach,
// clearing it altogether if the content fits or the mode clamps.
func (s *ScrollWidget) clampOver() {
	if s.phys.over == 0 {
		return
	}
	if s.maxOffset() == 0 || s.phys.mode == OverscrollClamp {
		s.phys.over = 0
		s.phys.relaxing = false
		return
	}
	reach := max(s.extent(s.viewport), 1) * kinetics.RubberReach
	if clamped := xutil.Clamp(s.phys.over, -reach, reach); clamped != s.phys.over {
		s.phys.over = clamped
		if s.phys.relaxing {
			now := ggui.FrameTime()
			s.phys.overMotion = ggui.Motion{}
			s.phys.overMotion.MoveTo(clamped, now, 0)
			s.phys.overMotion.MoveTo(0, now, s.barEnv.Motion(scrollSpringBack))
		}
	}
}

// keepInView moves the window by d once the child is laid out: a list
// whose rows above the window changed size asks for it, so what is in view
// stays where it is.
func (s *ScrollWidget) keepInView(d float64) { s.anchorShift += d }

// followFirst settles FollowEnd for a scroll's first layout, once Adopt
// has had its chance: a new scroll starts at the end, and one that
// replaces another follows if that one was at its end.
func (s *ScrollWidget) followFirst() {
	if s.pauseFollow {
		s.pauseFollow, s.decideAtPaint = false, false
		return
	}
	if !s.decideAtPaint {
		return
	}
	s.decideAtPaint = false
	if (s.adoptedAtEnd == nil || *s.adoptedAtEnd) && !s.phys.animating {
		s.scrollTo(s.maxOffset())
	}
}

// atEnd reports whether the window shows the end of the content, within
// half a pixel.
func (s *ScrollWidget) atEnd() bool { return s.position() >= s.maxOffset()-0.5 }

// Paint implements Widget.
func (s *ScrollWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	s.phys.syncExternalBound(s)
	if reactive.Debug && s.unboundedAxis != "" {
		dir, parent := "vertical", "Column"
		if s.horizontal {
			dir, parent = "horizontal", "Row"
		}
		reactive.ReportOnce("scroll-unbounded "+s.origin,
			"ggui: %s %s Scroll received an unbounded %s constraint, so it will expand to its content instead of scrolling; wrap it in widget.Expanded inside a %s or bound it with widget.Box",
			s.origin, dir, s.unboundedAxis, parent)
	}
	if s.laidOut {
		if raw := s.rawPosition(); math.IsNaN(raw) || raw < 0 || raw > s.maxOffset() {
			// A bound signal was written out of range (or NaN) while an
			// enclosing layout cache skipped Layout; clamp before painting.
			s.scrollTo(raw)
		}
	}
	if s.position() != s.laidAt && !s.movedSinceLayout {
		// Written through the bound signal since the layout: a virtualized
		// child must be laid out again for the new window. A contained move
		// the layout made, following the end, asked for that already.
		s.relayout()
	}
	s.rect = r
	s.space = canvasSpace(dst)
	paintBoundary(&s.hold, dst, r)
	// A move made as the content was laid out asks for the next layout,
	// which is contained as the move was; see contain.
	s.containedMove = s.movedSinceLayout
	dst.HitPointer(r, s) // adopts the scroll this one replaces
	if s.phys.animating && !ggui.FrameTime().Equal(s.phys.steppedAt) {
		// Layout was skipped or ran before Adopt brought over an in-flight
		// animation; step now so this frame does not paint a stale offset.
		s.phys.step(s)
	}
	s.followFirst()
	s.phys.paint(s)
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleGroup, Actions: ggui.ActionScrollIntoView}, func(dst *ggui.Canvas) {
		// With a Gutter the content is cut at the bar's lane: what is
		// wider than it was laid out to be does not show under the bar.
		port := r
		if s.horizontal {
			port.Size.H = max(port.Size.H-s.lane, 0)
		} else {
			port.Size.W = max(port.Size.W-s.lane, 0)
		}
		clip := dst.InternalPort(port, widgetseal.Token{})
		if s.fade <= 0 {
			s.paintContent(clip, r)
			return
		}
		pos := s.position()
		start, end := s.fade, s.fade
		if s.fadeApart {
			start, end = s.fadeStart, s.fadeEnd
		}
		lead, trail := min(start, max(pos, 0)), min(end, max(s.maxOffset()-pos, 0))
		clip.FadeEdges(port, s.horizontal, lead, trail, func(dst *ggui.Canvas) { s.paintContent(dst, r) })
	})
	// The bar is a widget of its own, so that its thumb easing as the
	// pointer reaches it repaints the bar, not the viewport.
	s.barIn = s.barWindow(dst, r)
	dst.Paint((*scrollBar)(s), barLane(s.barEnv.ScrollStyle(), s.barIn, s.horizontal))
}

// barWindow is the part of r, where the scroll is painted, its bar is
// drawn along the edge of. That is r, but for a scroll that pans a content
// both ways with the Scroll of the other axis right around it: the inner
// one is given no bound across its axis, so a page wider and taller than
// the window makes it longer across than the outer one's window, with its
// far edge out of sight until the outer one reaches its end. Its bar is
// then kept in what the outer one shows of it, at the edge of the window
// as the outer one's own bar is.
//
// A scroll that fits across the outer window, a strip of cards in a page,
// keeps its bar on its own edge, and so does one with a Gutter, whose lane
// is at that edge. With a Transform or a shape clip between the two, the
// rects are in different coordinates and the bar stays at r's edge; one
// around both leaves them comparable.
func (s *ScrollWidget) barWindow(dst *ggui.Canvas, r ggui.Rect) ggui.Rect {
	if s.across == nil || s.across.space != canvasSpace(dst) {
		return r
	}
	w := s.across.rect
	if xutil.Pick(s.horizontal, r.Size.H <= w.Size.H, r.Size.W <= w.Size.W) {
		return r // fits across the outer window
	}
	if s.horizontal {
		lo, hi := max(r.Origin.Y, w.Origin.Y), min(r.Origin.Y+r.Size.H, w.Origin.Y+w.Size.H)
		r.Origin.Y, r.Size.H = lo, max(hi-lo, 0)
	} else {
		lo, hi := max(r.Origin.X, w.Origin.X), min(r.Origin.X+r.Size.W, w.Origin.X+w.Size.W)
		r.Origin.X, r.Size.W = lo, max(hi-lo, 0)
	}
	return r
}

// barLane is the strip along the edge of r, a scroll's viewport, its bar
// is drawn and grabbed in, with s a resolved style.
func barLane(s ggui.ScrollStyle, r ggui.Rect, horizontal bool) ggui.Rect {
	_, hit := thumbRects(s, r, horizontal, 0, 0, 1)
	if horizontal {
		return ggui.Rct(ggui.Pt(r.Origin.X, hit.Origin.Y), ggui.Sz(r.Size.W, hit.Size.H))
	}
	return ggui.Rct(ggui.Pt(hit.Origin.X, r.Origin.Y), ggui.Sz(hit.Size.W, r.Size.H))
}

// scrollBar is a scroll as the widget that paints its bar, over the
// viewport its Paint was last given.
type scrollBar ScrollWidget

func (b *scrollBar) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Size{}) }
func (b *scrollBar) Paint(dst *ggui.Canvas, _ ggui.Rect) {
	s := (*ScrollWidget)(b)
	s.paintBar(dst, s.barIn)
}

// InspectFields implements inspect.Fielder.
func (s *ScrollWidget) InspectFields() []inspect.Field {
	return []inspect.Field{{Key: "Scroll"}, {Key: "axis", Value: xutil.Pick(s.horizontal, "horizontal", "vertical")}, {Key: "offset", Value: inspect.Num(s.position()) + " px", Number: true}, {Key: "content", Value: inspect.Num(s.childSize.W) + " × " + inspect.Num(s.childSize.H), Number: true}}
}

// InspectKind implements inspect.Kinder.
func (s *ScrollWidget) InspectKind() string { return "scroll" }

func (s *ScrollWidget) thumbLength() float64 {
	track := s.extent(s.rect.Size)
	if s.extent(s.childSize) <= 0 {
		return 0
	}
	return min(track, max(track*track/s.extent(s.childSize), 16))
}

func (s *ScrollWidget) paintBar(dst *ggui.Canvas, r ggui.Rect) {
	s.thumbHit = ggui.Rect{}
	track, content := s.extent(r.Size), s.extent(s.childSize)
	maxOff := s.maxOffset()
	bar := ggui.ResolveColor(s.bar, s.barEnv)
	if bar == nil || content-track < scrollSlack || track <= 0 || maxOff <= 0 || r.Size.W <= 0 || r.Size.H <= 0 {
		s.dragging, s.thumbHovered = false, false
		return
	}
	style := s.barEnv.ScrollStyle()
	if s.autoHide {
		always, _ := s.barEnv.Get(AlwaysShowScrollbars)
		if !always {
			lane := barLane(style, r, s.horizontal)
			over := dst.PointerIn(lane) || s.dragging || (s.autoHideHovered && dst.PointerPressed())
			if s.autoHideHovered && !over {
				s.autoHideUntil = ggui.FrameTime().Add(autoHideScrollHold)
			}
			s.autoHideHovered = over
			if !over {
				now := ggui.FrameTime()
				if now.Before(s.autoHideUntil) {
					ggui.WakeAt(s.autoHideUntil)
				} else {
					rem := s.autoHideUntil.Add(autoHideScrollFade).Sub(now)
					if rem <= 0 || s.barEnv.ReducedMotion() {
						s.dragging, s.thumbHovered = false, false
						return
					}
					ggui.Now()
					bar = scaleColorAlpha(bar, float64(rem)/float64(autoHideScrollFade))
				}
			}
		}
	}
	active := s.thumbHovered || s.dragging
	amount := dst.Ease(ggui.Anchor{Rect: r, ID: scrollThumb{s}.HitID()}, scrollThumbHoverSlot, xutil.Pick(active, 1.0, 0.0), s.barEnv.Motion(style.Duration))
	fill := bar
	if amount > 0 {
		// Keep the thumb close to its resting gray, including while dragging.
		fill = ggui.LerpColor(bar, style.HoverColor, amount*xutil.Pick(s.dragging, .28, .18))
	}
	thumb := s.thumbLength()
	at := (track - thumb) * s.position() / maxOff
	var visual ggui.Rect
	visual, s.thumbHit = thumbRects(style, r, s.horizontal, at, thumb, amount)
	if over := s.thumbHit.Size.W - s.grab; s.grab > 0 && !s.horizontal && over > 0 {
		s.thumbHit.Origin.X += over
		s.thumbHit.Size.W -= over
	}
	// Register after the content so grabbing the thumb never activates a row.
	dst.HitPointer(s.thumbHit, scrollThumb{s})
	dst.HitCursor(s.thumbHit, ggui.CursorShapePointer)
	dst.Clip(r).FillRoundRect(visual, min(visual.Size.W, visual.Size.H)/2, fill)
}

// thumbRects places a thumb of length thumb, at along the bar of a scroll
// painted in r: where it is drawn, amount of the way from its resting
// thickness to its hovered one, and where it is grabbed, which is across at
// least 10 logical pixels however thin it is drawn, with s, a resolved
// style as Env.ScrollStyle returns it.
func thumbRects(s ggui.ScrollStyle, r ggui.Rect, horizontal bool, at, thumb, amount float64) (visual, hit ggui.Rect) {
	thickness := s.Thickness + (s.HoverThickness-s.Thickness)*amount
	hitWidth := thumbGrabWidth(s)
	if horizontal {
		visual = ggui.Rct(ggui.Pt(r.Origin.X+at, r.Origin.Y+r.Size.H-thickness-s.Margin), ggui.Sz(thumb, thickness))
		hit = ggui.Rct(ggui.Pt(r.Origin.X+at, r.Origin.Y+max(0, r.Size.H-hitWidth)), ggui.Sz(thumb, min(hitWidth, r.Size.H)))
		return visual, hit
	}
	visual = ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-thickness-s.Margin, r.Origin.Y+at), ggui.Sz(thickness, thumb))
	hit = ggui.Rct(ggui.Pt(r.Origin.X+max(0, r.Size.W-hitWidth), r.Origin.Y+at), ggui.Sz(min(hitWidth, r.Size.W), thumb))
	return visual, hit
}

// thumbGrabWidth is how far across a thumb is grabbed with s, a resolved style.
func thumbGrabWidth(s ggui.ScrollStyle) float64 {
	return max(10, max(s.Thickness, s.HoverThickness)+2*s.Margin)
}

// A separate handler keeps the thumb from being treated as a second scroll
// viewport when keyboard focus asks enclosing Revealer widgets to move.
type scrollThumb struct{ scroll *ScrollWidget }

var scrollThumbHoverSlot = ggui.NewSlot[*ggui.Motion]("scroll thumb hover")

// HandlePointer hands the scroll what the thumb is pressed, dragged and
// released with. The thumb, not the scroll, claims a move or a tap over it: claimed by
// the scroll, a move along the thumb would have its whole viewport painted
// again.
func (h scrollThumb) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerMove, ggui.PointerEnter:
		hovered := h.scroll.thumbHit.Contains(ev.Pos)
		if hovered == h.scroll.thumbHovered {
			ggui.NoRepaint()
		}
		h.scroll.thumbHovered = hovered
		return hovered
	case ggui.PointerExit:
		if !h.scroll.thumbHovered {
			ggui.NoRepaint()
		}
		h.scroll.thumbHovered = false
	case ggui.PointerTap:
		if h.scroll.thumbHit.Contains(ev.Pos) {
			ggui.NoRepaint()
			return true
		}
		return false
	}
	return h.scroll.HandlePointer(ev)
}
func (h scrollThumb) CaptureTouchDrag() bool { return h.scroll.dragging }
func (h scrollThumb) CaptureDrag() bool      { return h.scroll.dragging }

// IsolatesHover implements ggui.HoverIsolator.
func (h scrollThumb) IsolatesHover() bool { return h.scroll.dragging }

func (h scrollThumb) HitID() any {
	s := h.scroll
	// The ID is boxed once, not on each of the frame's calls, until the
	// key or, for a scroll with none, the place of its bar changes.
	if s.id != nil {
		if _, ok := s.thumbID.(struct{ Thumb any }); !ok {
			s.thumbID = struct{ Thumb any }{s.id}
		}
		return s.thumbID
	}
	if id, ok := s.thumbID.(unkeyedThumb); !ok || id.Bar != s.barIn || id.Horizontal != s.horizontal {
		s.thumbID = unkeyedThumb{s.barIn, s.horizontal}
	}
	return s.thumbID
}

// unkeyedThumb is the HitID of the thumb of a scroll with no key: where
// its bar is, which stays put as an outer scroll moves a bar it keeps in
// its window, and the axis, which tells apart the bars of two scrolls
// painted in one rect.
type unkeyedThumb struct {
	Bar        ggui.Rect
	Horizontal bool
}

// CaptureTouchDrag keeps a thumb drag from becoming content panning.
func (s *ScrollWidget) CaptureTouchDrag() bool { return s.dragging }

// CaptureDrag implements ggui.DragCapturer: a thumb dragged in a scroll
// inside a drag source scrolls.
func (s *ScrollWidget) CaptureDrag() bool { return s.dragging }

// IsolatesHover implements ggui.HoverIsolator.
func (s *ScrollWidget) IsolatesHover() bool { return s.dragging }

// Reveal implements Revealer: the window moves the least it must for
// target, in window coordinates, to be inside it. Focus moved by the
// keyboard calls it.
func (s *ScrollWidget) Reveal(target ggui.Rect) {
	s.phys.syncExternalBound(s)
	// Only a target inside the content, which may lie beyond the window
	// along the axis but not across it.
	content := ggui.Rct(s.rect.Origin, s.childSize)
	if s.horizontal {
		content.Origin.X -= s.position()
		content.Size.H = s.rect.Size.H
	} else {
		content.Origin.Y -= s.position()
		content.Size.W = s.rect.Size.W
	}
	if !content.Contains(target.Origin) {
		return
	}
	lo, hi := target.Origin.Y-s.rect.Origin.Y, target.Origin.Y+target.Size.H-s.rect.Origin.Y
	extent := s.rect.Size.H
	if s.horizontal {
		lo, hi = target.Origin.X-s.rect.Origin.X, target.Origin.X+target.Size.W-s.rect.Origin.X
		extent = s.rect.Size.W
	}
	switch {
	case lo < 0:
		s.pauseFollow, s.phys.animating = false, false // the reveal wins over an eased scroll
		s.scrollTo(s.position() + lo)
	case hi > extent:
		s.pauseFollow, s.phys.animating = false, false
		s.scrollTo(s.position() + hi - extent)
	}
}

// HandlePointer implements PointerHandler: wheel movement along the scroll
// axis moves the window, and a drag of the thumb does.
func (s *ScrollWidget) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerScroll:
		return s.scrollWheel(ev)
	case ggui.PointerDown:
		s.phys.syncExternalBound(s)
		return s.thumbGrab(ev)
	case ggui.PointerDrag:
		s.phys.syncExternalBound(s)
		return s.thumbDrag(ev)
	case ggui.PointerCancel:
		s.dragging, s.thumbHovered = false, false
		return true
	case ggui.PointerUp:
		s.phys.syncExternalBound(s)
		return s.thumbRelease(ev)
	}
	return false
}

// thumbGrab takes a left press on the thumb as the start of a drag, when
// the content is long enough to scroll. It reports whether the press was
// taken.
func (s *ScrollWidget) thumbGrab(ev ggui.PointerEvent) bool {
	if ev.Button != ggui.MouseButtonLeft || !s.thumbHit.Contains(ev.Pos) || s.extent(s.rect.Size) <= s.thumbLength() {
		return false
	}
	s.phys.input(s)
	s.phys.over = 0
	axis := xutil.Pick(s.horizontal, ev.Pos.X, ev.Pos.Y)
	s.dragging, s.dragStart, s.dragOffset = true, axis, s.position()
	return true
}

// thumbDrag follows a pressed pointer with the thumb, mapping its travel
// along the axis onto the offset. It reports the event used while a drag
// is on, whether or not the thumb moved.
func (s *ScrollWidget) thumbDrag(ev ggui.PointerEvent) bool {
	if !s.dragging {
		return false
	}
	axis := xutil.Pick(s.horizontal, ev.Pos.X, ev.Pos.Y)
	travel := s.extent(s.rect.Size) - s.thumbLength()
	s.phys.input(s)
	if travel > 0 {
		before := s.position()
		s.scrollTo(s.dragOffset + (axis-s.dragStart)*s.maxOffset()/travel)
		if moved := s.position() - before; moved != 0 {
			s.phys.dir = math.Copysign(1, moved)
		}
	}
	return true
}

// thumbRelease ends a thumb drag when its left button goes up. It reports
// whether a drag was on.
func (s *ScrollWidget) thumbRelease(ev ggui.PointerEvent) bool {
	if !s.dragging || ev.Button != ggui.MouseButtonLeft {
		return false
	}
	s.dragging = false
	return true
}

// scrollWheel moves the window by a wheel or trackpad scroll along the
// axis, and reports whether the event was used: one at the end of the
// content, or that moves nothing, is left to the scroll around. A lift,
// the fingers lifting or their momentum stopping, settles the gesture;
// it comes with no movement, or with the frame's last.
func (s *ScrollWidget) scrollWheel(ev ggui.PointerEvent) bool {
	by := ev.ScrollBy()
	if s.speed > 0 && !ev.ScrollPixels {
		by = ggui.Pt(ev.Scroll.X*s.speed, ev.Scroll.Y*s.speed)
	}
	delta := xutil.Pick(s.horizontal, by.X, by.Y)
	lift := ev.ScrollPixels && (ev.ScrollPhase == ggui.ScrollPhaseEnded || ev.ScrollPhase == ggui.ScrollPhaseMomentumEnded)
	if delta == 0 && lift {
		return s.lift(ev.ScrollPhase == ggui.ScrollPhaseMomentumEnded)
	}
	if delta == 0 || s.maxOffset() == 0 {
		return false
	}
	if ev.ScrollStep && !ev.ScrollMomentum {
		return s.wheelStep(delta)
	}
	used := s.wheel(delta, ev.ScrollMomentum, ev.ScrollPixels && ev.ScrollPhase != ggui.ScrollPhaseNone)
	if lift {
		s.lift(ev.ScrollPhase == ggui.ScrollPhaseMomentumEnded)
	}
	return used
}

// lift settles a trackpad's gesture as its fingers lift, or as its
// momentum stops, without waiting for the pause that settles a scroll from
// a wheel: content pulled past an end springs back as the fingers leave
// it, as a browser's does, and the momentum the lift goes on with is let
// go, not pushed further past the end. It reports whether there was a
// scroll to settle.
func (s *ScrollWidget) lift(momentumEnded bool) bool {
	p := &s.phys
	p.syncExternalBound(s)
	if !p.settle {
		return false
	}
	p.lifted = true
	p.released = !momentumEnded && p.over != 0
	ggui.Now() // a frame to settle in
	return true
}

// wheelStep moves the content by d as a wheel's notch does: eased, over
// scrollWheelEase, to where the notch leads, and from wherever it has got
// to when the next notch comes, which adds to where the last was heading.
// A notch as the platform counts it is a long way, a hundred pixels on
// Windows and in a browser, and a view that jumps it loses the reader's
// place; every platform's own views ease it. It reports whether the event
// was used: one at the end of the content is left to the scroll around.
//
// Under reduced motion, and where the content is pulled past an end or the
// notch would pull it there, the move is the wheel's plain one.
func (s *ScrollWidget) wheelStep(d float64) bool {
	s.phys.syncExternalBound(s)
	if math.IsNaN(d) || math.IsInf(d, 0) {
		return false
	}
	p := &s.phys
	ease := s.barEnv.Motion(scrollWheelEase)
	from := s.position()
	heading := from
	if p.animating && p.stepping {
		heading = xutil.Clamp(p.anim.Target(), 0, s.maxOffset())
	}
	to := heading - d
	if ease <= 0 || p.over != 0 || p.mode != OverscrollClamp && (to < 0 || to > s.maxOffset()) {
		return s.wheel(d, false, false)
	}
	to = xutil.Clamp(to, 0, s.maxOffset())
	if to == heading {
		return false
	}
	p.input(s)
	p.dir = math.Copysign(1, to-from)
	now := ggui.FrameTime()
	p.anim = ggui.Motion{}
	p.anim.MoveTo(from, now, 0)
	p.anim.MoveTo(to, now, ease)
	p.animating, p.stepping = true, true
	s.contain(true, s.relayout)
	return true
}

const (
	// scrollSettleDelay is how long input must pause before an overscroll
	// springs back and a snapping scroll settles. A wheel reports no end
	// to its gesture, so a pause is the signal; a trackpad's fingers
	// lifting settle it at once, where the platform reports them.
	scrollSettleDelay = 120 * time.Millisecond
	scrollSpringBack  = 350 * time.Millisecond
	// scrollWheelEase is how long a wheel's notch takes; see wheelStep. It
	// is no shorter than scrollSettleDelay, so a snapping scroll settles
	// from where the notch led and not from part of the way.
	scrollWheelEase = 150 * time.Millisecond
	scrollAnimation = 300 * time.Millisecond
)

// Overscroll sets what happens at either end: OverscrollClamp, the
// default, stops there; OverscrollBounce and OverscrollStretch follow the
// input past it and spring back when it stops.
func (s *ScrollWidget) Overscroll(o Overscroll) *ScrollWidget {
	defer property.Watch(&s.props, &s.phys.mode)()
	s.phys.mode = o
	return s
}

// Snap settles the offset on a multiple of v, or on the end, once scrolling
// stops: rows of height v always line up with the top of the window. Zero
// turns snapping off.
func (s *ScrollWidget) Snap(v float64) *ScrollWidget {
	defer property.Watch(&s.props, &s.phys.snap)()
	if math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	s.phys.snap = max(v, 0)
	return s
}

// Paging snaps to whole viewports, as a pager does: a gesture that moves
// more than a sixth of a page settles on the next page in its direction,
// a shorter one returns to the page it started from.
func (s *ScrollWidget) Paging() *ScrollWidget {
	defer property.Watch(&s.props, &s.phys.paging)()
	s.phys.paging = true
	return s
}

// wheel moves the content by d along the axis, as the wheel, a trackpad or
// a touch pan asks, and reports whether the event was used. A trackpad's
// gesture, which input keeps with the view that took it as it began,
// reports whether it moved anything, so that one begun over a view at its
// end goes to the view around it; any other scroll that is not momentum
// is used, so that a pan or a run of a wheel's notches stays with the view
// it began in.
//
// The move is contained, as contain says; so is pulling the content past
// an end, which moves it with the offset where it is. A wheel that moves
// nothing, at an end, notes no viewport, which would have the next frame
// painted for it: what it writes is contained, and the viewport is noted
// once something moved, by contain or here.
func (s *ScrollWidget) wheel(d float64, momentum, gesture bool) bool {
	s.phys.syncExternalBound(s)
	if !s.hold.Placed() {
		return s.wheelBy(d, momentum, gesture)
	}
	var used bool
	over := s.phys.over
	reactive.Contained(func() { used = s.wheelBy(d, momentum, gesture) })
	if s.phys.over != over {
		s.moved()
	}
	return used
}

func (s *ScrollWidget) wheelBy(d float64, momentum, gesture bool) bool {
	if math.IsNaN(d) || math.IsInf(d, 0) {
		return false
	}
	p := &s.phys
	if momentum && p.released {
		return true // the fingers let go past the end: it springs back instead
	}
	p.input(s)
	before, over := s.position(), p.over
	if p.mode == OverscrollClamp {
		s.scrollTo(before - d)
	} else {
		raw := s.rubber(before-p.over, -d, momentum)
		s.scrollTo(raw)
		p.over = s.position() - raw
	}
	if moved := s.position() - before; moved != 0 {
		p.dir = math.Copysign(1, moved)
	} else if d != 0 {
		p.dir = math.Copysign(1, -d)
	}
	if p.over != over {
		ggui.Now() // a frame for the content pulled past its end
	}
	if momentum && math.Abs(p.over) >= s.extent(s.viewport)/8 {
		// A fling that reached the end stops there and bounces back, now,
		// letting go of the rest of its momentum.
		p.lifted, p.released = true, true
		ggui.Now()
		return false
	}
	return !momentum && !gesture || s.position() != before || p.over != over
}

// rubber moves raw, the offset the content shows at, by d, with movement
// past either end resisted the further it goes; see kinetics.Rubber.
func (s *ScrollWidget) rubber(raw, d float64, momentum bool) float64 {
	return kinetics.Rubber(raw, d, 0, s.maxOffset(), s.extent(s.viewport), momentum)
}

// snapTarget returns where a snapping scroll settles from where it is.
func (s *ScrollWidget) snapTarget() (float64, bool) {
	p := &s.phys
	step := p.snap
	if p.paging {
		step = s.extent(s.viewport)
	}
	if step <= 0 || !s.laidOut {
		return 0, false
	}
	return kinetics.SnapTarget(s.position(), s.maxOffset(), step, p.from, p.dir, p.paging), true
}

// animateTo moves the window to v, eased over the scroll animation unless
// animate is false or motion is reduced.
func (s *ScrollWidget) animateTo(v float64, animate bool) {
	s.animateToAt(v, animate, ggui.FrameTime())
}

// animateToAt is animateTo anchored at startedAt, used when a deferred
// ScrollToKey starts an animation from the frame that placed its target.
func (s *ScrollWidget) animateToAt(v float64, animate bool, startedAt time.Time) {
	s.phys.syncExternalBound(s)
	s.pauseFollow = false
	if math.IsNaN(v) {
		v = 0
	}
	p := &s.phys
	if s.laidOut {
		v = xutil.Clamp(v, 0, s.maxOffset())
	}
	d := s.barEnv.Motion(scrollAnimation)
	if !animate || d <= 0 || !s.laidOut || v == s.position() {
		p.animating = false
		s.jumpTo(v)
		return
	}
	p.anim = ggui.Motion{}
	p.anim.MoveTo(s.position(), startedAt, 0)
	p.anim.MoveTo(v, startedAt, d)
	p.animating, p.stepping = true, false
	s.contain(true, s.relayout)
}

// jumpTo moves the window to v at once. Before the first layout the extent
// is unknown, so v is kept for Layout to clamp.
func (s *ScrollWidget) jumpTo(v float64) {
	if math.IsNaN(v) {
		v = 0
	}
	if s.laidOut {
		s.scrollTo(v)
		return
	}
	if s.bound != nil {
		reactive.Set(s.bound, v)
		s.phys.recordSelfWrite(s)
	} else {
		s.offset = v
	}
	reactive.RequestLayout()
}

// paintContent paints the child at the window's offset, moved or stretched
// by any overscroll.
func (s *ScrollWidget) paintContent(dst *ggui.Canvas, r ggui.Rect) {
	p := &s.phys
	off := s.visualOffset()
	origin := r.Origin
	if s.horizontal {
		origin.X -= off
	} else {
		origin.Y -= off
	}
	content := ggui.Rct(origin, s.childSize)
	extent := s.extent(r.Size)
	if p.mode != OverscrollStretch || p.over == 0 || extent <= 0 || dst == nil || dst.Image == nil {
		dst.Paint(s.child, content)
		return
	}
	// Stretched from the end being pulled: the start when the content is
	// pulled down (or right), the far end when it is pulled up.
	k := kinetics.Stretch(p.over, extent)
	about := r.Origin
	if p.over < 0 {
		about = about.Add(xutil.Pick(s.horizontal, ggui.Pt(r.Size.W, 0), ggui.Pt(0, r.Size.H)))
	}
	sx, sy := xutil.Pick(s.horizontal, k, 1.0), xutil.Pick(s.horizontal, 1.0, k)
	dst.Transform(ggui.Affine{}.Scale(sx, sy).About(about), func(dst *ggui.Canvas) { dst.Paint(s.child, content) })
}

// visualOffset is the offset the content is drawn at, past either end
// while it is pulled there.
func (s *ScrollWidget) visualOffset() float64 {
	if s.phys.mode == OverscrollStretch {
		return s.position()
	}
	return s.position() - s.phys.over
}

// scrollPortKey carries the nearest Scroll to its subtree, so a sticky
// header can find the window's edge and a list can answer ScrollToKey.
var (
	scrollPortKey  = ggui.NewEnvKey[*ScrollWidget]("scroll port")
	scrollPortXKey = ggui.NewEnvKey[*ScrollWidget]("scroll port x")
	scrollPortYKey = ggui.NewEnvKey[*ScrollWidget]("scroll port y")
)

// scrollPortAlong returns the nearest enclosing Scroll along the x axis,
// for horizontal, or the y axis.
func scrollPortAlong(env ggui.Env, horizontal bool) *ScrollWidget {
	s, _ := env.Get(xutil.Pick(horizontal, scrollPortXKey, scrollPortYKey))
	return s
}

// ScrollWindowOf returns the window of the nearest Scroll around a widget
// laid out under env, where the Scroll shows its content, in the
// coordinates the content paints in, as the Scroll last painted it: what
// of the content shows, for a widget keeping a part of itself in sight as
// its content scrolls, as a ui.TabGroup's label does. It is read at Paint;
// ok is false outside a Scroll. A Canvas's ClipBounds is no stand-in: a
// frame painted in part clips to the part.
func ScrollWindowOf(env ggui.Env) (r ggui.Rect, ok bool) {
	s := scrollPortOf(env)
	if s == nil {
		return ggui.Rect{}, false
	}
	return s.rect, true
}

// scrollPortOf returns the nearest enclosing Scroll in env, if any.
func scrollPortOf(env ggui.Env) *ScrollWidget {
	s, _ := env.Get(scrollPortKey)
	return s
}

// canvasSpace is the coordinate space dst paints in, nil for the window's.
func canvasSpace(dst *ggui.Canvas) any {
	return bridge.CanvasSpace.(func(*ggui.Canvas) any)(dst)
}

package ui

import (
	"fmt"
	"math"
	"slices"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

const (
	// sheetWidth is how wide a sheet on the left or right is, and
	// sheetWidthShare the most of the window it takes: shadcn's sm:max-w-sm
	// and w-3/4.
	sheetWidth      = 384
	sheetWidthShare = .75
	// sheetSlide is how far a sheet travels from its edge as it fades in.
	sheetSlide = 40
	// drawerHeadroom is what a drawer as tall as its content leaves of the
	// window above it: shadcn's max-height of 100dvh - 6rem.
	drawerHeadroom = 96
	// drawerHandleStrip is the height of the strip the swipe handle sits at
	// the bottom of, and the two after it the handle's own size.
	drawerHandleStrip  = 12
	drawerHandleWidth  = 96
	drawerHandleHeight = 4
)

// drawerEase is the curve a drawer moves along: shadcn's
// cubic-bezier(0.22, 1, 0.36, 1), quick to start and long to settle.
var drawerEase = ggui.CubicBezier(.22, 1, .36, 1)

// The scrim under a sheet and under a drawer fades on a clock of its own:
// shadcn's transition-opacity duration-150 on the default curve beside a
// sheet's 200ms, and the drawer's duration but
// cubic-bezier(0.32, 0.72, 0, 1) beside its panel.
var (
	sheetScrimEase  = ggui.CubicBezier(.4, 0, .2, 1)
	drawerScrimEase = ggui.CubicBezier(.32, .72, 0, 1)
)

// sheetSide says which edge a sheet slides in from.
type sheetSide int

const (
	sheetRight sheetSide = iota // the default
	sheetLeft
	sheetTop
	sheetBottom // what Drawer uses
)

// SheetWidget is a modal panel anchored to an edge of the window: a scrim
// dims everything else and takes the clicks, Tab stays inside, Escape or a
// click on the scrim closes it, and focus returns to where it was. Build one
// with Sheet, or with Drawer for the bottom edge. It takes no space where it
// sits in the tree; put it anywhere.
//
// The sheet fades in while it slides a short way from its edge, over the
// theme's MotionSlow; a Drawer rises the whole of its height instead, without
// fading, over 450ms. The motion lives
// in the widget, so a sheet kept across rebuilds -- in a Component, or
// simply constructed once beside the signal it binds -- animates, and one
// rebuilt from scratch every frame appears and goes at once, as Dialog does.
type SheetWidget struct {
	props property.Owner
	name  property.Value[string]
	named bool // Name or BindName was called; otherwise Title names the panel
	modal
	side   sheetSide
	extent float64
	drawer bool // made by Drawer: rises whole, rounded, and can be dragged
	handle bool // the drawer shows its swipe handle
	slide  ggui.Motion
	scrim  ggui.Motion // the dimming behind the panel, on its own duration and curve
	dim    float64     // how far in the scrim was last painted, before a drawer's height scales it
	effect *widget.TransitionWidget

	draggable      bool
	snapPoints     []float64
	snapIndex      int // caller-configured initial/explicit snap index
	snapBinding    ggui.Binding[int]
	onSnapChange   func(int)
	grip           *drawerHandle
	state          *sheetState
	viewportHeight float64
}

type sheetState struct {
	slide         ggui.Motion
	scrim         ggui.Motion
	snapMotion    ggui.Motion
	visibleExtent float64
	dragging      bool
	dragStart     float64
	dragExtent    float64
	snapPicked    bool
	snapIndex     int
	configured    int
}

type drawerGripKey struct{ id any }

var sheetStateSlot = ggui.NewSlot[*sheetState]("sheet motion")

func (s *SheetWidget) st() *sheetState {
	if s.state == nil {
		s.state = &sheetState{
			slide:      s.slide,
			scrim:      s.scrim,
			configured: s.snapIndex,
		}
	}
	return s.state
}

// Sheet creates a panel that shows content along the window's right edge
// while open is true.
//
//	filters := ggui.State(false)
//	ui.Sheet(filters, filterForm).Title("Filters").Left()
func Sheet(open ggui.Binding[bool], content ggui.Widget) *SheetWidget {
	property.Require(open, "Sheet")
	s := &SheetWidget{}
	s.open, s.content, s.dismissible = open, content, true
	s.autoID, s.kind = autoKey(), "sheet"
	return s
}

// Key gives the sheet an explicit identity so its slide animation and focus
// trap survive rebuilds even when sibling order changes conditionally.
func (s *SheetWidget) Key(k any) *SheetWidget {
	s.userKey = k
	if s.grip != nil && k != nil {
		s.grip.SetKey(drawerGripKey{id: k})
	}
	return s
}

// DrawerWidget is a bottom modal drawer that rises from the bottom edge with
// rounded top corners and optional drag-to-dismiss / snap points. It is a
// distinct type from SheetWidget so edge-only Sheet setters (Left, Right, Top,
// Bottom) are not available on DrawerWidget, and drawer-only setters
// (HandleBar, Draggable, SnapPoints, SnapPoint, BindSnapPoint, OnSnapChange)
// are not available on SheetWidget. Build one with Drawer.
type DrawerWidget struct {
	sheet *SheetWidget
}

// Drawer creates a bottom drawer bound to open. It is as tall as its content,
// up to 96px short of the window, until Size or SnapPoints say otherwise. Drag
// it down by the middle of its top edge to dismiss it, or configure SnapPoints;
// HandleBar draws the bar that says it can be dragged. Panics if open is nil.
func Drawer(open ggui.Binding[bool], content ggui.Widget) *DrawerWidget {
	property.Require(open, "Drawer")
	s := Sheet(open, content).Bottom()
	s.drawer, s.draggable, s.hideClose = true, true, true
	s.kind = "drawer"
	return &DrawerWidget{sheet: s}
}

// Key gives the drawer an explicit identity so its animation and focus trap
// survive rebuilds.
func (d *DrawerWidget) Key(k any) *DrawerWidget { d.sheet.Key(k); return d }

// Title puts a heading above the content, which also names the drawer.
func (d *DrawerWidget) Title(v string) *DrawerWidget { d.sheet.Title(v); return d }

// Description puts muted text under the title.
func (d *DrawerWidget) Description(v string) *DrawerWidget { d.sheet.Description(v); return d }

// Footer puts actions at the foot of the drawer.
func (d *DrawerWidget) Footer(actions ...ggui.Widget) *DrawerWidget {
	d.sheet.Footer(actions...)
	return d
}

// Name sets an accessible name without adding a visible heading.
func (d *DrawerWidget) Name(name string) *DrawerWidget { d.sheet.Name(name); return d }

// BindName follows a non-nil accessible-name reader.
func (d *DrawerWidget) BindName(r ggui.Readable[string]) *DrawerWidget {
	d.sheet.BindName(r)
	return d
}

// Compact removes the outer padding for content with its own spacing.
func (d *DrawerWidget) Compact() *DrawerWidget { d.sheet.Compact(); return d }

// Dismissible says whether a click on the scrim or dragging down closes the drawer.
func (d *DrawerWidget) Dismissible(v bool) *DrawerWidget { d.sheet.Dismissible(v); return d }

// CloseButton controls the close action (hidden by default on a Drawer).
func (d *DrawerWidget) CloseButton(show bool) *DrawerWidget { d.sheet.CloseButton(show); return d }

// Size fixes the drawer's height in logical pixels.
func (d *DrawerWidget) Size(v float64) *DrawerWidget { d.sheet.Size(v); return d }

// OnClose fires when the drawer closes.
func (d *DrawerWidget) OnClose(fn func()) *DrawerWidget { d.sheet.OnClose(fn); return d }

// Close closes the drawer.
func (d *DrawerWidget) Close() { d.sheet.Close() }

// Rect returns the drawer panel's last painted rectangle.
func (d *DrawerWidget) Rect() ggui.Rect { return d.sheet.Rect() }

// Vacant reports true: a drawer renders in an overlay and takes no layout space.
func (*DrawerWidget) Vacant() bool { return true }

// Layout implements ggui.Widget.
func (d *DrawerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return d.sheet.Layout(c, env)
}

// Paint implements ggui.Widget.
func (d *DrawerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if d.sheet != nil {
		dst.Paint(d.sheet, r)
	}
}

// HandleBar shows or hides the drawer's swipe handle, the short bar centered
// above its content. It is hidden by default; the drawer drags by the same
// place either way.
func (d *DrawerWidget) HandleBar(show bool) *DrawerWidget {
	defer property.Watch(&d.sheet.props, &d.sheet.handle)()
	d.sheet.handle = show
	return d
}

// Draggable enables dragging the grab handle on the drawer. It is true by default.
func (d *DrawerWidget) Draggable(v bool) *DrawerWidget {
	defer property.Watch(&d.sheet.props, &d.sheet.draggable)()
	d.sheet.draggable = v
	if !v && d.sheet.state != nil {
		d.sheet.state.dragging = false
	}
	return d
}

// SnapPoints sets increasing visible heights in logical pixels for the drawer.
// Points must be positive, finite and strictly increasing; heights are clamped
// to the viewport. Empty points restore Size.
func (d *DrawerWidget) SnapPoints(points ...float64) *DrawerWidget {
	for i, p := range points {
		if math.IsNaN(p) || math.IsInf(p, 0) || p <= 0 || (i > 0 && p <= points[i-1]) {
			panic("ui: Drawer snap points must be finite, positive and increasing")
		}
	}
	if !slices.Equal(d.sheet.snapPoints, points) {
		d.sheet.snapPoints = slices.Clone(points)
		d.sheet.props.Changed()
	}
	return d
}

// SnapPoint selects a zero-based snap index and detaches any controlled binding.
func (d *DrawerWidget) SnapPoint(index int) *DrawerWidget {
	s := d.sheet
	before := -1
	if len(s.snapPoints) > 0 {
		before = s.selectedSnap()
	}
	changed := false
	if s.snapBinding != nil {
		s.snapBinding = nil
		changed = true
	}
	if s.state != nil {
		s.state.snapPicked = false
		s.state.configured = index
	}
	if s.snapIndex != index {
		s.snapIndex = index
		changed = true
	}
	if len(s.snapPoints) > 0 && s.selectedSnap() != before {
		changed = true
	}
	if changed {
		s.props.Changed()
	}
	return d
}

// BindSnapPoint makes the selected snap index controlled.
func (d *DrawerWidget) BindSnapPoint(index ggui.Binding[int]) *DrawerWidget {
	property.Require(index, "BindSnapPoint")
	if !property.Same(d.sheet.snapBinding, index) {
		d.sheet.snapBinding = index
		d.sheet.props.Changed()
	}
	return d
}

// OnSnapChange reports a requested snap index after a drag or keyboard action.
func (d *DrawerWidget) OnSnapChange(fn func(int)) *DrawerWidget {
	d.sheet.onSnapChange = fn
	return d
}

// Description puts a line of muted text under the title, saying what the
// sheet is for. An empty string removes it.
func (s *SheetWidget) Description(v string) *SheetWidget {
	s.setDescription(v)
	s.props.Changed()
	return s
}

// Footer puts actions at the foot of the sheet, stacked at its full width:
// at the bottom edge of a sheet that fills the window's height, and under
// the content of one as tall as its content. Calling it with no actions
// removes them.
//
//	ui.Sheet(open, form).Title("Edit profile").
//		Footer(ui.Button("Save changes", save), ui.Button("Close", shut).Outline())
func (s *SheetWidget) Footer(actions ...ggui.Widget) *SheetWidget {
	s.setFooter(actions)
	s.props.Changed()
	return s
}

// Title puts a heading above the content, which also names the sheet for
// Probe.Find.
func (s *SheetWidget) Title(v string) *SheetWidget {
	s.setTitle(v)
	if s.named {
		s.modal.name = s.name.Current()
	}
	return s
}

// Name sets an accessible name without adding a visible heading.
func (s *SheetWidget) Name(name string) *SheetWidget {
	changed := s.name.Set(name)
	if !s.named {
		s.named = true
		if s.modal.name != name {
			changed = true
		}
	}
	s.modal.name = name
	if changed {
		s.props.Changed()
	}
	return s
}

// Compact removes the outer padding for content with its own spacing.
func (s *SheetWidget) Compact() *SheetWidget {
	defer property.Watch(&s.props, &s.compact)()
	s.compact = true
	return s
}

// Dismissible says whether a click on the scrim closes the sheet; it does
// by default. Escape closes either way.
func (s *SheetWidget) Dismissible(v bool) *SheetWidget {
	defer property.Watch(&s.props, &s.dismissible)()
	s.dismissible = v
	return s
}

// Left anchors the sheet to the left edge.
func (s *SheetWidget) Left() *SheetWidget {
	defer property.Watch(&s.props, &s.side)()
	s.side = sheetLeft
	return s
}

// Right anchors the sheet to the right edge, which is where it starts.
func (s *SheetWidget) Right() *SheetWidget {
	defer property.Watch(&s.props, &s.side)()
	s.side = sheetRight
	return s
}

// Top anchors the sheet to the top edge.
func (s *SheetWidget) Top() *SheetWidget {
	defer property.Watch(&s.props, &s.side)()
	s.side = sheetTop
	return s
}

// Bottom anchors the sheet to the bottom edge.
func (s *SheetWidget) Bottom() *SheetWidget {
	defer property.Watch(&s.props, &s.side)()
	s.side = sheetBottom
	return s
}

// Size sets how far the sheet reaches from its edge: its width on the left
// or right, its height on the top or bottom. It shrinks to fit a smaller
// window.
func (s *SheetWidget) Size(v float64) *SheetWidget {
	defer property.Watch(&s.props, &s.extent)()
	s.extent = max(0, v)
	return s
}

// OnClose fires when the sheet closes, however it closed.
func (s *SheetWidget) OnClose(fn func()) *SheetWidget { s.onClose = fn; return s }

// horizontal reports whether the sheet slides along the x axis.
func (s *SheetWidget) horizontal() bool { return s.side == sheetLeft || s.side == sheetRight }

// fitsContent reports whether the panel is as tall as its content rather
// than a height it was given.
func (s *SheetWidget) fitsContent() bool {
	return !s.horizontal() && s.extent <= 0 && !(s.isDrawer() && len(s.snapPoints) > 0)
}

// shape is the look the sheet asks of the panel it shares with Dialog. A
// sheet is flush with the edge it came from, so the box has no border or
// radius: the line along its inner edge, and a drawer's rounded top, are
// painted over it.
func (s *SheetWidget) shape(t *theme.Theme) modalShape {
	shape := modalShape{
		headerGap: t.Space / 4, titleLeading: 1.5, closeInset: t.Space * 1.5,
		fill: !s.fitsContent(), shadow: [2]ggui.ShadowStyle{t.OverlayShadow, t.OverlayContact}, fillColor: t.Popover,
	}
	if s.isDrawer() {
		// A drawer's surface is painted with its corners; see paintDrawerSurface.
		shape.shadow, shape.fillColor = [2]ggui.ShadowStyle{}, nil
		if s.handle {
			shape.topInset = drawerHandleStrip
		}
	}
	return shape
}

// Layout implements ggui.Widget: the sheet takes no room in the tree.
func (s *SheetWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	if s.named {
		s.modal.name = s.name.Get()
	}
	t := theme.Of(env)
	s.build(env, s.shape(&t))
	if s.snapBinding != nil {
		s.snapBinding.Get()
	}
	if s.state != nil && (!ggui.Untrack(s.open.Get) || !s.draggable) {
		s.state.dragging = false
	}
	if s.grip == nil {
		s.grip = &drawerHandle{owner: s}
		s.grip.Role = ggui.RoleSlider
		if k := s.stateKey(); k != nil {
			s.grip.SetKey(drawerGripKey{id: k})
		} else {
			s.grip.SetKey(s.grip)
		}
	} else if k := s.stateKey(); k != nil {
		s.grip.SetKey(drawerGripKey{id: k})
	}
	words := stringsOf(env)
	s.grip.SetName(pick(s.modal.name == "", words.DrawerSize, fmt.Sprintf(words.DrawerSizeFormat, s.modal.name)))
	if s.effect == nil {
		s.effect = widget.Transition(ggui.FromFuncs(func(c ggui.Constraints, e ggui.Env) ggui.Size { return s.panel.Layout(c, e) }, s.paintDrawerSurface)).Fade().Easing(ggui.EaseLinear)
	}
	return c.Constrain(ggui.Size{})
}

// Vacant reports true: a sheet or drawer renders in an overlay and takes no
// layout space or flow gap in its parent container.
func (*SheetWidget) Vacant() bool { return true }

// Paint implements ggui.Widget: the panel paints through Canvas.Overlay
// while it is open, and while it is still on its way out.
func (s *SheetWidget) Paint(dst *ggui.Canvas, _ ggui.Rect) {
	open := ggui.Untrack(s.open.Get)
	now := ggui.FrameTime()
	st := s.st()
	if k := s.stateKey(); k != nil && dst != nil {
		at := ggui.Anchor{ID: k}
		if kept, ok := dst.Retained(at, sheetStateSlot); ok {
			st = kept
			s.state = kept
		}
		dst.Retain(at, sheetStateSlot, st)
	}
	if !open || !s.draggable {
		st.dragging = false
	}
	if s.snapBinding != nil || s.snapIndex != st.configured {
		st.snapPicked = false
		st.configured = s.snapIndex
	}
	// A sheet's ease-in-out is Tailwind's, the curve of its transitions.
	ease, duration := s.theme.Ease.Easing(), s.theme.MotionSlow
	if s.isDrawer() {
		ease, duration = drawerEase, s.theme.MotionDrawer
	}
	v := clamp(st.slide.Easing(ease).Toggle(open, now, s.env.Motion(duration)), 0, 1)
	scrimEase, scrimFor := sheetScrimEase, s.theme.MotionFast
	if s.isDrawer() {
		scrimEase, scrimFor = drawerScrimEase, s.theme.MotionDrawer
	}
	s.dim = clamp(st.scrim.Easing(scrimEase).Toggle(open, now, s.env.Motion(scrimFor)), 0, 1)
	s.slide, s.scrim = st.slide, st.scrim
	if !open && v <= 0.001 {
		s.rect = ggui.Rect{}
		st.snapMotion = ggui.Motion{}
		st.visibleExtent = 0
		return
	}
	dst.Overlay(func(dst *ggui.Canvas) { s.paintPanel(dst, v, open) })
}

func (s *SheetWidget) paintPanel(dst *ggui.Canvas, v float64, open bool) {
	t := &s.theme
	st := s.st()
	screen := dst.Size()
	if screen == (ggui.Size{}) {
		screen = ggui.Sz(s.extent, s.extent)
	}
	size := s.effect.Layout(s.panelConstraints(screen), s.env)
	s.viewportHeight = screen.H
	visible := size.H
	if s.isDrawer() {
		target := size.H
		if len(s.snapPoints) > 0 {
			target = min(s.snapPoints[s.selectedSnap()], size.H)
		}
		if st.dragging {
			target = clamp(st.dragExtent, 0, size.H)
		}
		if !open {
			target = st.visibleExtent
		}
		duration := s.env.Motion(s.theme.MotionDrawer)
		if st.dragging {
			duration = 0
		}
		st.snapMotion.Easing(drawerEase).MoveTo(target, ggui.FrameTime(), duration)
		visible = st.snapMotion.Value(ggui.FrameTime())
		st.visibleExtent = visible
	}
	distance := float64(sheetSlide)
	var at ggui.Point
	switch s.side {
	case sheetLeft:
		at = ggui.Pt(-(1-v)*distance, 0)
	case sheetTop:
		at = ggui.Pt(0, -(1-v)*distance)
	case sheetBottom:
		at = ggui.Pt(0, screen.H-size.H+(1-v)*distance)
		if s.isDrawer() {
			at.Y = screen.H - visible*v
		}
	default:
		at = ggui.Pt(screen.W-size.W+(1-v)*distance, 0)
	}

	// A sheet on its way out is a picture: it must not take the click that
	// lands where it used to be, nor hold focus it is about to give back.
	if !open {
		dst = dst.Inert()
	}
	rect := ggui.Rct(at, size)
	// A drawer is opaque all the way: it comes into view by rising.
	s.effect.Progress(pick(s.isDrawer(), 1, v), !open)
	scrimProgress := s.dim
	if s.isDrawer() && size.H > 0 {
		scrimProgress *= clamp(visible/size.H, 0, 1)
	}
	s.paintContent(dst, screen, rect, fade(t.Scrim, scrimProgress), s, s.effect)
}

// panelConstraints is how the panel is laid out on screen: a sheet on the
// left or right is full height at its width; one on the top or bottom is
// full width at its height, a drawer's at its last snap point, and one
// that fits its content as tall as that, leaving a drawer its headroom.
func (s *SheetWidget) panelConstraints(screen ggui.Size) ggui.Constraints {
	if s.horizontal() {
		w := min(sheetWidth, screen.W*sheetWidthShare)
		if s.extent > 0 {
			w = min(s.extent, screen.W)
		}
		return ggui.Constraints{MinW: w, MaxW: w, MinH: screen.H, MaxH: screen.H}
	}
	h := min(s.extent, screen.H)
	if s.isDrawer() && len(s.snapPoints) > 0 {
		h = min(s.snapPoints[len(s.snapPoints)-1], screen.H)
	}
	if s.fitsContent() {
		room := screen.H
		if s.isDrawer() {
			room = max(screen.H-drawerHeadroom, 0)
		}
		h = s.panel.Layout(ggui.Constraints{MinW: screen.W, MaxW: screen.W, MaxH: room}, s.env).H
	}
	return ggui.Constraints{MinW: screen.W, MaxW: screen.W, MinH: h, MaxH: h}
}

// BindName follows a non-nil accessible-name reader.
func (s *SheetWidget) BindName(r ggui.Readable[string]) *SheetWidget {
	property.Bind(&s.props, &s.name, r, "BindName")
	s.named = true
	return s
}

// CloseButton controls the close action: shown by default on a Sheet.
func (s *SheetWidget) CloseButton(show bool) *SheetWidget {
	defer property.Watch(&s.props, &s.hideClose)()
	s.hideClose = !show
	return s
}

func (s *SheetWidget) isDrawer() bool { return s.drawer && s.side == sheetBottom }
func (s *SheetWidget) selectedSnap() int {
	if s.snapBinding != nil {
		return max(0, min(ggui.Untrack(s.snapBinding.Get), len(s.snapPoints)-1))
	}
	i := s.snapIndex
	if s.state != nil && s.state.snapPicked && s.snapIndex == s.state.configured {
		i = s.state.snapIndex
	}
	return max(0, min(i, len(s.snapPoints)-1))
}
func (s *SheetWidget) selectSnap(index int) {
	index = max(0, min(index, len(s.snapPoints)-1))
	if index == s.selectedSnap() {
		return
	}
	if s.snapBinding != nil {
		s.snapBinding.Set(index)
	} else {
		st := s.st()
		st.snapPicked = true
		st.snapIndex = index
		st.configured = s.snapIndex
	}
	ggui.Invalidate(s.env)
	if s.onSnapChange != nil {
		s.onSnapChange(index)
	}
}

// paintDrawerSurface paints the panel and what a sheet adds to it: the line
// along its inner edge, or a drawer's rounded top and handle.
func (s *SheetWidget) paintDrawerSurface(dst *ggui.Canvas, r ggui.Rect) {
	t := &s.theme
	bw := t.BorderWidth
	if !s.isDrawer() {
		s.paintSurface(dst, r)
		edge := ggui.Rct(r.Origin, ggui.Sz(bw, r.Size.H))
		switch s.side {
		case sheetLeft:
			edge.Origin.X = r.Origin.X + r.Size.W - bw
		case sheetTop:
			edge = ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+r.Size.H-bw), ggui.Sz(r.Size.W, bw))
		case sheetBottom:
			edge = ggui.Rct(r.Origin, ggui.Sz(r.Size.W, bw))
		}
		dst.FillRect(edge, t.Border)
		return
	}
	// Only the top corners are round, which no box is: a rounded one taller
	// than the panel by its radius is painted with the bottom cut off, and
	// its border let through no lower than the corners reach.
	radius := min(t.RadiusLg, r.Size.H)
	tall := ggui.Rct(r.Origin, ggui.Sz(r.Size.W, r.Size.H+radius))
	dst.Clip(r).FillRoundRect(tall, radius, t.Popover)
	dst.Clip(ggui.Rct(r.Origin, ggui.Sz(r.Size.W, radius))).StrokeRoundRect(tall, radius, bw, t.Border)
	s.paintSurface(dst, r)
	if s.handle {
		at := ggui.Pt(r.Origin.X+(r.Size.W-drawerHandleWidth)/2, r.Origin.Y+drawerHandleStrip-drawerHandleHeight)
		dst.FillRoundRect(ggui.Rct(at, ggui.Sz(drawerHandleWidth, drawerHandleHeight)), drawerHandleHeight/2, t.Muted)
	}
	if s.draggable && s.grip != nil {
		w := min(drawerHandleWidth, r.Size.W)
		hit := ggui.Rct(ggui.Pt(r.Origin.X+(r.Size.W-w)/2, r.Origin.Y), ggui.Sz(w, min(2*drawerHandleStrip, r.Size.H)))
		s.grip.Hit(dst, hit, s.grip, ggui.CursorShapePointer)
		s.grip.FocusRing(dst, hit, t.Radius, t.Ring)
	}
}

type drawerHandle struct {
	ggui.Interactive
	owner *SheetWidget
}

func (h *drawerHandle) CaptureTouchDrag() bool { return h.owner.draggable }

// CaptureDrag implements ggui.DragCapturer, as CaptureTouchDrag.
func (h *drawerHandle) CaptureDrag() bool { return h.owner.draggable }
func (h *drawerHandle) Describe() ggui.SemanticsNode {
	s := h.owner
	maxIndex := max(0, len(s.snapPoints)-1)
	return ggui.SemanticsNode{Role: ggui.RoleSlider, Name: h.SemanticName(), Min: 0, Max: float64(maxIndex), Now: float64(s.selectedSnap()), Actions: ggui.ActionFocus | ggui.ActionIncrement | ggui.ActionDecrement | ggui.ActionSetValue}
}
func (h *drawerHandle) ConsumesKey(ev ggui.KeyEvent) bool { return sliderConsumesKey(ev) }
func (h *drawerHandle) HandleKey(ev ggui.KeyEvent) {
	h.Keyboard(ev, nil)
	s := h.owner
	if !s.draggable || !ggui.Untrack(s.open.Get) || ev.Kind != ggui.KeyPress {
		return
	}
	i := s.selectedSnap()
	switch ev.Key {
	case ggui.KeyHome:
		i = 0
	case ggui.KeyEnd:
		i = len(s.snapPoints) - 1
	case ggui.KeyArrowUp, ggui.KeyArrowRight, ggui.KeyPageUp:
		i++
	case ggui.KeyArrowDown, ggui.KeyArrowLeft, ggui.KeyPageDown:
		i--
	default:
		return
	}
	s.selectSnap(i)
}
func (h *drawerHandle) Act(a ggui.Action) bool {
	s := h.owner
	if !s.draggable || !ggui.Untrack(s.open.Get) {
		return false
	}
	i := s.selectedSnap()
	switch a.Kind {
	case ggui.ActionIncrement:
		i++
	case ggui.ActionDecrement:
		i--
	case ggui.ActionSetValue:
		if math.IsNaN(a.Num) || math.IsInf(a.Num, 0) {
			return false
		}
		i = int(clamp(a.Num, 0, float64(max(0, len(s.snapPoints)-1))))
	default:
		return false
	}
	s.selectSnap(i)
	return true
}
func (h *drawerHandle) HandlePointer(ev ggui.PointerEvent) bool {
	s := h.owner
	st := s.st()
	if !s.draggable || !ggui.Untrack(s.open.Get) {
		st.dragging = false
		h.Pressed = false
		return false
	}
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		st.dragging = true
		st.dragStart = ev.Pos.Y
		st.dragExtent = st.visibleExtent
	case ggui.PointerDrag:
		if st.dragging {
			st.dragExtent = clamp(st.dragExtent+st.dragStart-ev.Pos.Y, 0, s.rect.Size.H)
			st.dragStart = ev.Pos.Y
		}
	case ggui.PointerUp:
		if st.dragging {
			s.endDrag(ev.Pos.Y)
		}
	}
	return h.Pointer(ev, nil)
}

// endDrag lets the drawer go at y: a dismissible drawer let go under half
// its lowest height closes, and one with snap points otherwise settles on
// the snap point nearest where it was let go.
func (s *SheetWidget) endDrag(y float64) {
	st := s.st()
	st.dragExtent = clamp(st.dragExtent+st.dragStart-y, 0, s.rect.Size.H)
	st.dragging = false
	// Seed the settling animation at the release position, including a
	// release that came without an intervening drag frame.
	st.snapMotion.MoveTo(st.dragExtent, ggui.FrameTime(), 0)
	st.visibleExtent = st.dragExtent
	lowest := min(s.rect.Size.H, s.viewportHeight)
	if len(s.snapPoints) > 0 {
		lowest = min(s.snapPoints[0], s.viewportHeight)
	}
	if s.dismissible && st.dragExtent < lowest*.5 {
		s.Close()
		return
	}
	if len(s.snapPoints) == 0 {
		return
	}
	best := s.selectedSnap()
	for i, p := range s.snapPoints {
		if math.Abs(min(p, s.viewportHeight)-st.dragExtent) < math.Abs(min(s.snapPoints[best], s.viewportHeight)-st.dragExtent) {
			best = i
		}
	}
	s.selectSnap(best)
}

package ui

import (
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ResizableWidget splits its space into two clipped panes with a draggable divider.
// Nest splitters for more panes. The binding is the first pane's fraction of
// available space, excluding the divider.
//
// The divider is a line of the theme's border width where the panes meet,
// grabbed across 8 logical pixels over their edges, so the line of a split
// nested in one pane runs up to it.
//
// Each pane is a widget.Contain: its size is the split's to decide, so a
// change of size inside one, a disclosure easing open, is painted within
// that pane alone.
type ResizableWidget struct {
	widgetseal.Impl
	props                               property.Owner
	inter                               ggui.Interactive
	laidFraction                        float64
	fraction                            ggui.Binding[float64]
	first, second                       ggui.Widget
	withHandle                          bool
	vertical                            bool
	stacked                             bool
	breakpoint                          float64
	minFirst, minSecond                 float64
	onChange                            func(float64)
	theme                               *theme.Theme
	env                                 ggui.Env
	rect, firstRect, secondRect, handle ggui.Rect
	available, lo, hi, dragOffset       float64
}

// Resizable creates a horizontal split. Arrow keys move 5%, as
// react-resizable-panels' do (10% with Shift);
// Home/End move to the allowed limits. It fills finite constraints and uses
// 320x200 logical pixels as its fallback under an unbounded parent.
func Resizable(fraction ggui.Binding[float64], first, second ggui.Widget) *ResizableWidget {
	property.Require(fraction, "Resizable")
	r := &ResizableWidget{fraction: fraction, first: widget.Contain(first), second: widget.Contain(second)}
	r.inter.Role = ggui.RoleSeparator
	r.inter.AutoKey()
	if r.inter.HitID() == nil {
		r.Key(r)
	}
	return r
}

// Vertical stacks the panes above and below each other.
func (r *ResizableWidget) Vertical() *ResizableWidget { r.vertical = true; return r }

// Responsive automatically stacks a horizontal split vertically whenever the
// available width constraint c.MaxW is below breakpoint, and lays it out
// horizontally when c.MaxW >= breakpoint, preserving the single widget
// instance and ratio binding. Zero or negative disables responsive stacking.
func (r *ResizableWidget) Responsive(breakpoint float64) *ResizableWidget {
	defer property.Watch(&r.props, &r.breakpoint)()
	if math.IsNaN(breakpoint) || breakpoint <= 0 {
		breakpoint = 0
	}
	r.breakpoint = breakpoint
	return r
}

func (r *ResizableWidget) isVertical() bool { return r.vertical || r.stacked }

// WithHandle displays a small grip at the center of the divider: a rounded
// bar in the border color. The divider is grabbed along its whole length
// with or without one.
func (r *ResizableWidget) WithHandle() *ResizableWidget {
	defer property.Watch(&r.props, &r.withHandle)()
	r.withHandle = true
	return r
}

// Hairline lays the divider out as its line alone, which every split now
// does: it is kept for the code that asked for it when the divider took 8
// logical pixels between the panes.
func (r *ResizableWidget) Hairline() *ResizableWidget { return r }

func sanitizeMin(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

// MinSizes sets the minimum extent of each pane in logical pixels. If both
// cannot fit, available space is distributed in proportion to these minima.
func (r *ResizableWidget) MinSizes(first, second float64) *ResizableWidget {
	defer property.Watch(&r.props, &r.minFirst)()
	defer property.Watch(&r.props, &r.minSecond)()
	r.minFirst = sanitizeMin(first)
	r.minSecond = sanitizeMin(second)
	return r
}

// Name names the divider for tests and the inspector.
func (r *ResizableWidget) Name(s string) *ResizableWidget { r.inter.SetName(s); return r }

// SetName implements Named.
func (r *ResizableWidget) SetName(s string) { r.inter.SetName(s) }

// HasName implements Named.
func (r *ResizableWidget) HasName() bool { return r.inter.HasName() }

// HitID implements ggui.Identified.
func (r *ResizableWidget) HitID() any { return r.inter.HitID() }

// Disabled prevents dragging and keyboard resizing.
func (r *ResizableWidget) Disabled(v bool) *ResizableWidget { r.inter.SetInert(v); return r }

// OnChange reports the new fraction after a drag or keyboard resize.
func (r *ResizableWidget) OnChange(fn func(float64)) *ResizableWidget { r.onChange = fn; return r }
func (r *ResizableWidget) clampValue(v float64) float64 {
	if math.IsNaN(v) {
		v = .5
	}
	return clamp(v, r.lo, r.hi)
}
func (r *ResizableWidget) value() float64 {
	return r.clampValue(reactive.Peek(r.fraction))
}
func (r *ResizableWidget) set(v float64) {
	setChanged(r.fraction, clamp(v, r.lo, r.hi), r.onChange)
	ggui.Invalidate(r.env)
}
func (r *ResizableWidget) axis(p ggui.Point) float64 {
	if r.isVertical() {
		return p.Y
	}
	return p.X
}

// Layout implements ggui.Widget.
func (r *ResizableWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer r.props.Layout().EndLayout()
	r.inter.Sync()
	r.env, r.theme = env, themeOf(env)
	r.stacked = !r.vertical && r.breakpoint > 0 && c.MaxW < r.breakpoint
	vert := r.isVertical()
	size := c.Constrain(ggui.Sz(bounded(c.MaxW, 320), bounded(c.MaxH, 200)))
	main := size.W
	if vert {
		main = size.H
	}
	handle := min(r.theme.BorderWidth, main)
	r.available = max(0, main-handle)
	r.lo, r.hi = 0, 1
	if r.available > 0 {
		if total := r.minFirst + r.minSecond; total > r.available {
			r.lo = r.minFirst / total
			r.hi = r.lo
		} else {
			r.lo = r.minFirst / r.available
			r.hi = 1 - r.minSecond/r.available
		}
	}
	r.laidFraction = r.clampValue(reactive.Get(r.fraction))
	first := r.available * r.laidFraction
	second := r.available - first
	if vert {
		r.firstRect = ggui.Rct(ggui.Pt(0, 0), ggui.Sz(size.W, first))
		r.handle = ggui.Rct(ggui.Pt(0.0, first), ggui.Sz(size.W, handle))
		r.secondRect = ggui.Rct(ggui.Pt(0.0, first+handle), ggui.Sz(size.W, second))
	} else {
		r.firstRect = ggui.Rct(ggui.Pt(0, 0), ggui.Sz(first, size.H))
		r.handle = ggui.Rct(ggui.Pt(first, 0.0), ggui.Sz(handle, size.H))
		r.secondRect = ggui.Rct(ggui.Pt(first+handle, 0.0), ggui.Sz(second, size.H))
	}
	// Grabbed across more than the line, centred on it, within the split.
	r.handle = grabArea(r.handle, vert, size)
	if r.mirrored() {
		parent := ggui.Rct(ggui.Pt(0, 0), size)
		r.firstRect = mirrorHorizontal(r.firstRect, parent, true)
		r.secondRect = mirrorHorizontal(r.secondRect, parent, true)
		r.handle = mirrorHorizontal(r.handle, parent, true)
	}
	ggui.MeasureWidget(r.first, ggui.Tight(r.firstRect.Size), env)
	ggui.MeasureWidget(r.second, ggui.Tight(r.secondRect.Size), env)
	return size
}

// Paint implements ggui.Widget.
func (r *ResizableWidget) Paint(dst *ggui.Canvas, rect ggui.Rect) {
	r.rect = rect
	if r.value() != r.laidFraction {
		ggui.Invalidate(r.env)
	}
	for i, w := range []ggui.Widget{r.first, r.second} {
		at := r.firstRect
		if i == 1 {
			at = r.secondRect
		}
		at.Origin = at.Origin.Add(rect.Origin)
		dst.Paint(w, at) // a Contain, clipped to at
	}
	vert := r.isVertical()
	handle := r.handle
	handle.Origin = handle.Origin.Add(rect.Origin)
	r.inter.Hit(dst, handle, r, pick(vert, ggui.CursorShapeNSResize, ggui.CursorShapeEWResize))
	// The line is the gap between the panes, wherever the grab area was
	// clamped to.
	t := themeOrDefault(r.theme)
	width := min(t.BorderWidth, pick(vert, rect.Size.H, rect.Size.W))
	line := ggui.Rct(ggui.Pt(rect.Origin.X+r.firstRect.Size.W, rect.Origin.Y), ggui.Sz(width, rect.Size.H))
	if vert {
		line = ggui.Rct(ggui.Pt(rect.Origin.X, rect.Origin.Y+r.firstRect.Size.H), ggui.Sz(rect.Size.W, width))
	}
	line = mirrorHorizontal(line, rect, r.mirrored())
	if r.inter.Focused && r.inter.FocusVisible && !r.inter.IsInert() {
		// shadcn's ring-1: the ring color for the border's width on
		// either side of the line.
		ring := ggui.Rct(line.Origin.Add(ggui.Pt(-t.BorderWidth, 0)), ggui.Sz(line.Size.W+2*t.BorderWidth, line.Size.H))
		if vert {
			ring = ggui.Rct(line.Origin.Add(ggui.Pt(0, -t.BorderWidth)), ggui.Sz(line.Size.W, line.Size.H+2*t.BorderWidth))
		}
		dst.FillRect(ring, t.Ring)
	}
	dst.FillRect(line, t.Border)
	if r.withHandle {
		center := line.Origin.Add(ggui.Pt(line.Size.W/2, line.Size.H/2))
		w, h := resizableGripW, min(resizableGripH, handle.Size.H)
		if vert {
			w, h = min(resizableGripH, handle.Size.W), resizableGripW
		}
		dst.FillRoundRect(ggui.Rct(ggui.Pt(center.X-w/2, center.Y-h/2), ggui.Sz(w, h)), resizableGripW/2, t.Border)
	}
}

// The grip WithHandle draws: shadcn's h-6 w-1, turned for a vertical split.
const (
	resizableGripW = 4.0
	resizableGripH = 24.0
)

// ConsumesKey implements ggui.KeyConsumer.
func (r *ResizableWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	return navConsumes(ev, pick(r.isVertical(), navVertical, navHorizontal))
}

// HandleKey implements ggui.KeyHandler.
func (r *ResizableWidget) HandleKey(ev ggui.KeyEvent) {
	r.inter.Keyboard(ev, nil)
	if r.inter.IsInert() || !r.ConsumesKey(ev) {
		return
	}
	// react-resizable-panels moves a separator 5 of the group's 100 for an
	// arrow key; Shift, which it does not read, is twice that here.
	step := .05
	if ev.Mods.Shift {
		step = .1
	}
	ev = controlkit.DirectionalKey(ev, r.mirrored())
	switch ev.Key {
	case ggui.KeyHome:
		r.set(r.lo)
	case ggui.KeyEnd:
		r.set(r.hi)
	case ggui.KeyArrowLeft, ggui.KeyArrowUp:
		r.set(r.value() - step)
	default:
		r.set(r.value() + step)
	}
}

// CaptureTouchDrag keeps divider drags from panning an enclosing scroller.
func (r *ResizableWidget) CaptureTouchDrag() bool { return !r.inter.IsInert() }

// CaptureDrag implements ggui.DragCapturer: a divider dragged in a panel
// that drags keeps its own drag.
func (r *ResizableWidget) CaptureDrag() bool { return !r.inter.IsInert() }

// IsolatesHover implements ggui.HoverIsolator.
func (r *ResizableWidget) IsolatesHover() bool { return r.inter.Pressed }

// HandlePointer implements ggui.PointerHandler; captures drag past the divider.
func (r *ResizableWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		r.dragOffset = 0
		return r.inter.Pointer(ev, nil)
	}
	if r.inter.IsInert() {
		return false
	}
	switch ev.Kind {
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		r.dragOffset = r.pointerAxis(ev.Pos) - r.available*r.value()
	case ggui.PointerDrag:
		if r.inter.Pressed && r.available > 0 {
			r.set((r.pointerAxis(ev.Pos) - r.dragOffset) / r.available)
		}
	}
	return r.inter.Pointer(ev, nil)
}

// Adopt keeps an in-progress drag across a rebuild.
func (r *ResizableWidget) Adopt(prev any) {
	p, ok := prev.(*ResizableWidget)
	if !ok {
		r.inter.Adopt(prev)
		return
	}
	r.inter.Adopt(&p.inter)
	r.dragOffset = p.dragOffset
}

// BindDisabled follows r for Disabled without rebuilding the control.
func (r *ResizableWidget) BindDisabled(when ggui.Readable[bool]) *ResizableWidget {
	r.inter.BindInert(when)
	return r
}

func (r *ResizableWidget) name() string {
	return pick(r.inter.SemanticName() != "", r.inter.SemanticName(), stringsOf(r.env).ResizablePanels)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (r *ResizableWidget) Semantics() (ggui.Role, string) { return r.inter.Role, r.name() }

// Describe implements ggui.Describer.
func (r *ResizableWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     r.inter.Role,
		Name:     r.name(),
		Disabled: r.inter.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
}

// grabArea widens the divider's line to the 8 logical pixels it is grabbed
// across, centred on it and kept within size.
func grabArea(line ggui.Rect, vertical bool, size ggui.Size) ggui.Rect {
	const grab = 8.0
	if vertical {
		y := clamp(line.Origin.Y+line.Size.H/2-grab/2, 0, max(0, size.H-grab))
		return ggui.Rct(ggui.Pt(0, y), ggui.Sz(size.W, min(grab, size.H)))
	}
	x := clamp(line.Origin.X+line.Size.W/2-grab/2, 0, max(0, size.W-grab))
	return ggui.Rct(ggui.Pt(x, 0), ggui.Sz(min(grab, size.W), size.H))
}

// mirrored reports whether the panes run right to left: a horizontal split
// under a right-to-left direction.
func (r *ResizableWidget) mirrored() bool {
	return !r.isVertical() && r.env.Direction() == ggui.DirRTL
}

func (r *ResizableWidget) pointerAxis(p ggui.Point) float64 {
	v := r.axis(p) - r.axis(r.rect.Origin)
	if r.mirrored() {
		return r.rect.Size.W - v
	}
	return v
}

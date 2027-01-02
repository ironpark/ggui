package ui

import (
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// SliderWidget picks a number in a range by dragging a knob. Build one with
// Slider.
type SliderWidget struct {
	widgetseal.Impl
	props           property.Owner
	inter           ggui.Interactive
	value           ggui.Binding[float64]
	min, max        float64
	step, largeStep float64
	vertical, rtl   bool
	onChange        func(float64)
	onCommit        func(float64)

	env          ggui.Env
	rect         ggui.Rect
	motion       time.Duration // MotionFast, or zero under reduced motion
	pointer      ggui.Point    // where the pointer last was while over the slider
	invalidProp  property.Value[bool]
	fieldInvalid bool
}

// Slider binds a horizontal slider to value, clamped to [lo, hi]. It fills
// the width it is given. Step defaults to 1, and LargeStep to 10.
func Slider(value ggui.Binding[float64], lo, hi float64) *SliderWidget {
	property.Require(value, "Slider")
	if lo > hi {
		lo, hi = hi, lo
	}
	s := &SliderWidget{value: value, min: lo, max: hi, step: 1, largeStep: 10}
	s.inter.Role = ggui.RoleSlider
	s.inter.AutoKey()
	return s
}

// Name names the slider for Probe.Find and the inspector.
func (s *SliderWidget) Name(name string) *SliderWidget { s.inter.SetName(name); return s }

// SetName implements Named.
func (s *SliderWidget) SetName(name string) { s.inter.SetName(name) }

// HasName implements Named.
func (s *SliderWidget) HasName() bool { return s.inter.HasName() }

// Semantics implements ggui.Semantic.
func (s *SliderWidget) Semantics() (ggui.Role, string) { return s.inter.Semantics() }

// HitID implements ggui.Identified.
func (s *SliderWidget) HitID() any { return s.inter.HitID() }

// Adopt implements ggui.Adopter.
func (s *SliderWidget) Adopt(prev any) {
	if p, ok := prev.(*SliderWidget); ok {
		s.inter.Adopt(&p.inter)
		s.pointer = p.pointer
		if !p.rect.Empty() {
			s.rect = p.rect
		}
		return
	}
	s.inter.Adopt(prev)
}

// ConsumesKey implements ggui.KeyConsumer: the arrow keys move the value.
func (s *SliderWidget) ConsumesKey(ev ggui.KeyEvent) bool { return sliderConsumesKey(ev) }

func sliderConsumesKey(ev ggui.KeyEvent) bool {
	switch ev.Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyHome, ggui.KeyEnd, ggui.KeyPageUp, ggui.KeyPageDown:
		return ev.Kind == ggui.KeyPress
	}
	return false
}

// Step snaps the value to multiples of step from the range's start.
// Zero permits continuous dragging and uses range/100 for arrow keys.
// Negative and non-finite steps act like zero.
func (s *SliderWidget) Step(step float64) *SliderWidget {
	defer property.Watch(&s.props, &s.step)()
	s.step = controlkit.NonNegFinite(step)
	return s
}

// LargeStep sets the value increment for PageUp/PageDown and Shift+arrows.
// It defaults to 10 independently of Step. It panics unless step is finite
// and positive.
func (s *SliderWidget) LargeStep(step float64) *SliderWidget {
	requireLargeStep(step)
	defer property.Watch(&s.props, &s.largeStep)()
	s.largeStep = step
	return s
}

// requireLargeStep panics unless step can be a LargeStep.
func requireLargeStep(step float64) {
	if !controlkit.Finite(step) || step <= 0 {
		panic("ui: Slider large step must be finite and positive")
	}
}

// Vertical makes the slider grow upward, filling the available height.
func (s *SliderWidget) Vertical() *SliderWidget {
	defer property.Watch(&s.props, &s.vertical)()
	s.vertical = true
	return s
}

// OnChange fires with the new value after a drag or key press moved it.
func (s *SliderWidget) OnChange(fn func(float64)) *SliderWidget { s.onChange = fn; return s }

// set stores v, clamped to the range, and reports whether the value changed.
func (s *SliderWidget) set(v float64) bool {
	if math.IsNaN(v) {
		return false
	}
	lo, hi := min(s.min, s.max), max(s.min, s.max)
	v = clamp(v, lo, hi)
	if s.step > 0 && v != s.min && v != s.max {
		v = s.min + math.Round((v-s.min)/s.step)*s.step
	}
	if math.IsNaN(v) {
		return false
	}
	v = clamp(v, lo, hi)
	before := reactive.Peek(s.value)
	setChanged(s.value, v, s.onChange)
	return v != before
}

// OnCommit fires with the value when a drag ends or a key press moved it,
// for work too costly to do on every frame of a drag.
func (s *SliderWidget) OnCommit(fn func(float64)) *SliderWidget { s.onCommit = fn; return s }

func (s *SliderWidget) commit() {
	if s.onCommit != nil {
		s.onCommit(reactive.Peek(s.value))
	}
}

// Disabled greys the slider out and ignores the pointer while v is true.
func (s *SliderWidget) Disabled(v bool) *SliderWidget { s.inter.SetInert(v); return s }

// BindDisabled follows r for Disabled without a rebuild.
func (s *SliderWidget) BindDisabled(r ggui.Readable[bool]) *SliderWidget {
	s.inter.BindInert(r)
	return s
}

// Invalid marks the slider as failing validation: a Destructive fill and thumb
// border. A Slider inside a Field holding an error is invalid without it.
func (s *SliderWidget) Invalid(v bool) *SliderWidget {
	property.Set(&s.props, &s.invalidProp, v)
	return s
}

// BindInvalid follows r for Invalid without a rebuild.
func (s *SliderWidget) BindInvalid(r ggui.Readable[bool]) *SliderWidget {
	property.Bind(&s.props, &s.invalidProp, r, "BindInvalid")
	return s
}

// Describe implements ggui.Describer: a slider reports its range and where
// in it the value sits, which is what a screen reader reads out and what an
// increment or decrement action steps through.
func (s *SliderWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     ggui.RoleSlider,
		Name:     s.inter.SemanticName(),
		Min:      min(s.min, s.max),
		Max:      max(s.min, s.max),
		Now:      reactive.Peek(s.value),
		Disabled: s.inter.IsInert(),
		Actions:  ggui.ActionIncrement | ggui.ActionDecrement | ggui.ActionSetValue | ggui.ActionFocus,
	}
}

// Act implements ggui.Actor: an assistive technology steps the value or
// sets it outright, and each ends with the commit a key press would.
func (s *SliderWidget) Act(a ggui.SemanticsAction) bool {
	if s.inter.IsInert() {
		return false
	}
	step := sliderKeyStep(s.step, s.min, s.max)
	var moved bool
	switch a.Kind {
	case ggui.ActionIncrement:
		moved = s.set(reactive.Peek(s.value) + step)
	case ggui.ActionDecrement:
		moved = s.set(reactive.Peek(s.value) - step)
	case ggui.ActionSetValue:
		moved = s.set(a.Num)
	default:
		return false
	}
	if moved {
		s.commit()
	}
	return true
}

// Layout implements Widget.
func (s *SliderWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer s.props.Layout().EndLayout()
	s.inter.Sync()
	if s.inter.IsInert() {
		s.inter.Pressed = false
	}
	s.env = env
	t := theme.Of(env)
	s.motion = env.Motion(t.MotionFast)
	s.rtl = env.Direction() == ggui.DirRTL
	s.fieldInvalid, _ = env.Get(fieldInvalid)
	if s.vertical {
		return c.Constrain(ggui.Sz(t.ControlSize+4, bounded(c.MaxH, defaultStripe)))
	}
	return c.Constrain(ggui.Sz(bounded(c.MaxW, defaultStripe), t.ControlSize+4))
}

// fraction returns where value sits in the range, 0 to 1.
func (s *SliderWidget) fraction() float64 {
	if s.max == s.min {
		return 0
	}
	return clamp((reactive.Peek(s.value)-s.min)/(s.max-s.min), 0, 1)
}

func (s *SliderWidget) geometry() sliderGeometry {
	return newSliderGeometry(s.rect, theme.Of(s.env).ControlSize*.375, s.vertical, s.rtl)
}

// setFromPosition moves the value to the pointer along the active axis.
func (s *SliderWidget) setFromPosition(pos ggui.Point) {
	f, ok := s.geometry().fraction(pos)
	if !ok {
		return
	}
	v := s.min + f*(s.max-s.min)
	if f == 0 {
		v = s.min
	} else if f == 1 {
		v = s.max
	}
	s.set(v)
}

// Paint implements Widget.
func (s *SliderWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := theme.Of(s.env)
	s.rect = r
	// The thumb is taken from a little outside the slider too, as shadcn's
	// after:-inset-2 has it.
	g := newSliderGeometry(s.rect, t.ControlSize*.375, s.vertical, s.rtl)
	s.inter.HitReach(dst, r, g.knobReach(s.fraction(), t.Space), s, ggui.CursorShapeDefault)
	s.paintFace(dst, r, s.inter.Focused && s.inter.FocusVisible)
}

// paintFace paints the slider, which has the keyboard if focused is set, and
// registers no input.
func (s *SliderWidget) paintFace(dst *ggui.Canvas, r ggui.Rect, focused bool) {
	t := theme.Of(s.env)
	s.rect = r
	g := newSliderGeometry(s.rect, t.ControlSize*.375, s.vertical, s.rtl)
	inert := s.inter.IsInert()
	// Record the value read on the Paint pass so sharing s.value with a pure
	// Paint-channel widget cannot leave the slider or its semantics stale.
	_ = reactive.Get(s.value)
	f := s.fraction()
	invalid := s.invalidProp.Get() || s.fieldInvalid
	fillCol := pick(invalid, invalidBorder(&t), t.Primary)
	dst.FillRoundRect(g.track(0, 1), g.thick/2, sliderTone(&t, t.Muted, inert))
	dst.FillRoundRect(g.track(0, f), g.thick/2, sliderTone(&t, fillCol, inert))
	// The halo belongs to the thumb, as shadcn's hover:ring-3 does: the
	// pointer elsewhere on the track leaves it alone.
	over := s.inter.Hovered && (g.thumbReach(f, t.Space).Contains(s.pointer) || g.knobReach(f, t.Space).Contains(s.pointer))
	active := !inert && (over || s.inter.Pressed || focused)
	g.paintThumbInvalid(dst, &t, f, inert, controlkit.Ease(dst, &t, s.inter.Anchor(r), sliderHaloSlot, pick(active, 1.0, 0.0), s.motion), invalid)
}

// sliderHaloSlot eases the halo of a slider's thumb.
var sliderHaloSlot = ggui.NewSlot[*ggui.Motion]("slider halo")

// HandleKey implements KeyHandler: the arrow keys nudge the value by one
// step (1 by default), or a hundredth of the range with Step(0).
func (s *SliderWidget) HandleKey(ev ggui.KeyEvent) {
	s.inter.Keyboard(ev, nil)
	if s.inter.IsInert() || ev.Kind != ggui.KeyPress {
		return
	}
	step := sliderKeyStep(s.step, s.min, s.max)
	if ev.Mods.Shift || ev.Key == ggui.KeyPageUp || ev.Key == ggui.KeyPageDown {
		step = s.largeStep
	}
	ev = controlkit.DirectionalKey(ev, s.rtl && !s.vertical)
	switch ev.Key {
	case ggui.KeyHome:
		if s.set(s.min) {
			s.commit()
		}
		return
	case ggui.KeyEnd:
		if s.set(s.max) {
			s.commit()
		}
		return
	case ggui.KeyArrowLeft, ggui.KeyArrowDown, ggui.KeyPageDown:
		step = -step
	case ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyPageUp:
	default:
		return
	}
	if s.set(reactive.Peek(s.value) + step) {
		s.commit()
	}
}

// hitContains reports whether pos falls on the slider's track or extended thumb grab area.
func (s *SliderWidget) hitContains(pos ggui.Point) bool {
	if s.rect.Contains(pos) {
		return true
	}
	if s.rect.Empty() {
		return false
	}
	t := theme.Of(s.env)
	return newSliderGeometry(s.rect, t.ControlSize*.375, s.vertical, s.rtl).knobReach(s.fraction(), t.Space).Contains(pos)
}

// CaptureTouchDrag keeps slider gestures from being taken by a parent scroll.
func (s *SliderWidget) CaptureTouchDrag() bool { return !s.inter.IsInert() }

// CaptureDrag implements ggui.DragCapturer: a slider in a row that drags
// keeps its own drag.
func (s *SliderWidget) CaptureDrag() bool { return !s.inter.IsInert() }

// IsolatesHover implements ggui.HoverIsolator.
func (s *SliderWidget) IsolatesHover() bool { return s.inter.Pressed }

// MenuSlider delegates its pointer cancellation to the same control.
func cancelSliderEdit(value any) {
	if binding, ok := value.(ggui.EditCanceler); ok {
		ggui.RunAction(binding.CancelEdit)
	}
}

// HandlePointer implements PointerHandler: a left press jumps to the
// pointer and a drag from there follows it, past the ends included.
func (s *SliderWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		s.inter.Pointer(ev, nil)
		cancelSliderEdit(s.value)
		return true
	}
	if s.inter.IsInert() {
		s.inter.Pressed = false
		return false
	}
	switch ev.Kind {
	case ggui.PointerEnter, ggui.PointerMove:
		s.pointer = ev.Pos
	case ggui.PointerDown:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		s.pointer = ev.Pos
		s.setFromPosition(ev.Pos)
	case ggui.PointerDrag:
		s.pointer = ev.Pos
		if s.inter.Pressed {
			s.setFromPosition(ev.Pos)
		}
	case ggui.PointerUp:
		s.pointer = ev.Pos
		if s.inter.Pressed {
			s.setFromPosition(ev.Pos)
			s.commit()
		}
	}
	return s.inter.Pointer(ev, nil)
}

// sliderGeometry keeps pointer mapping, track fill and thumb placement in the
// same coordinate system, including small constraints and RTL/vertical axes.
// The track spans the whole rect and the thumb stays inside it, its edge
// meeting the track's end at either extreme, as shadcn's edge-aligned thumb
// does.
type sliderGeometry struct {
	rect              ggui.Rect
	knob              float64 // the thumb's radius
	thick             float64 // the track's thickness
	vertical, reverse bool
}

// newSliderGeometry lays a slider out in r around a thumb of radius knob;
// the track is two thirds of that thick, a quarter of the control glyph.
func newSliderGeometry(r ggui.Rect, knob float64, vertical, rtl bool) sliderGeometry {
	knob = max(0, min(knob, r.Size.W/2, r.Size.H/2))
	return sliderGeometry{r, knob, knob * 2 / 3, vertical, vertical || rtl}
}

// point is the thumb's center at fraction f.
func (g sliderGeometry) point(f float64) ggui.Point {
	if g.reverse {
		f = 1 - f
	}
	if g.vertical {
		return ggui.Pt(g.rect.Origin.X+g.rect.Size.W/2, g.rect.Origin.Y+g.knob+(g.rect.Size.H-2*g.knob)*f)
	}
	return ggui.Pt(g.rect.Origin.X+g.knob+(g.rect.Size.W-2*g.knob)*f, g.rect.Origin.Y+g.rect.Size.H/2)
}
func (g sliderGeometry) fraction(pos ggui.Point) (float64, bool) {
	at, start, length := pos.X, g.rect.Origin.X, g.rect.Size.W
	if g.vertical {
		at, start, length = pos.Y, g.rect.Origin.Y, g.rect.Size.H
	}
	if length <= 2*g.knob {
		return 0, false
	}
	f := clamp((at-start-g.knob)/(length-2*g.knob), 0, 1)
	if g.reverse {
		f = 1 - f
	}
	return f, true
}

// along is where fraction f lies on the track's axis: the thumb's center
// there, or the track's very end at 0 and 1, so that the track and a range
// reaching an extreme run the full length of the rect.
func (g sliderGeometry) along(f float64) float64 {
	p := g.point(f)
	at, start, length := p.X, g.rect.Origin.X, g.rect.Size.W
	if g.vertical {
		at, start, length = p.Y, g.rect.Origin.Y, g.rect.Size.H
	}
	if f <= 0 || f >= 1 {
		if (f >= 1) != g.reverse {
			return start + length
		}
		return start
	}
	return at
}

// track is the stretch of the track between two fractions.
func (g sliderGeometry) track(from, to float64) ggui.Rect {
	a, b := g.along(from), g.along(to)
	lo, length := min(a, b), math.Abs(b-a)
	if g.vertical {
		return ggui.Rct(ggui.Pt(g.rect.Origin.X+(g.rect.Size.W-g.thick)/2, lo), ggui.Sz(g.thick, length))
	}
	return ggui.Rct(ggui.Pt(lo, g.rect.Origin.Y+(g.rect.Size.H-g.thick)/2), ggui.Sz(length, g.thick))
}

func (g sliderGeometry) paintThumbInvalid(dst *ggui.Canvas, t *theme.Theme, f float64, inert bool, halo float64, invalid bool) {
	center, radius := g.point(f), g.knob
	ringCol := pick(invalid, invalidBorder(t), t.Ring)
	if !inert && (halo > 0 || invalid) {
		if invalid {
			controlkit.HaloStroke(dst, ggui.Rct(center.Add(ggui.Pt(-radius, -radius)), ggui.Sz(2*radius, 2*radius)), radius, t.Halo(destructiveRing(t)))
		} else {
			controlkit.HaloStroke(dst, ggui.Rct(center.Add(ggui.Pt(-radius, -radius)), ggui.Sz(2*radius, 2*radius)), radius, fade(t.Halo(t.Ring), halo))
		}
	}
	ring, face := ringCol, color.Color(color.White)
	if inert {
		ring, face = t.Disabled(ring), t.Disabled(face)
	}
	dst.FillCircle(center, radius, ring)
	dst.FillCircle(center, max(radius-t.BorderWidth, 0), face)
}

// sliderTone is c, dimmed for an inert slider.
func sliderTone(t *theme.Theme, c color.Color, inert bool) color.Color {
	if inert {
		return t.Disabled(c)
	}
	return c
}

// sliderKeyStep is the distance one arrow key moves: step, or a hundredth
// of the range when there is none.
func sliderKeyStep(step, lo, hi float64) float64 {
	if step > 0 {
		return step
	}
	return math.Abs(hi-lo) / 100
}

// thumbReach is thumb grown by reach along the track: where the pointer
// counts as over the thumb, as the margin around shadcn's does.
func (g sliderGeometry) thumbReach(f, reach float64) ggui.Rect {
	r := g.thumb(f)
	if g.vertical {
		r.Origin.Y -= reach
		r.Size.H += 2 * reach
	} else {
		r.Origin.X -= reach
		r.Size.W += 2 * reach
	}
	return r
}

// knobReach is the knob at fraction f grown by reach on every side: the
// margin around shadcn's thumb, which takes the pointer past the slider's
// own edges.
func (g sliderGeometry) knobReach(f, reach float64) ggui.Rect {
	p, d := g.point(f), g.knob+reach
	return ggui.Rct(ggui.Pt(p.X-d, p.Y-d), ggui.Sz(2*d, 2*d))
}

// thumb is the hit rect of the thumb at fraction f: the knob along the
// track and the whole slider across it.
func (g sliderGeometry) thumb(f float64) ggui.Rect {
	p := g.point(f)
	if g.vertical {
		return ggui.Rct(ggui.Pt(g.rect.Origin.X, p.Y-g.knob), ggui.Sz(g.rect.Size.W, 2*g.knob))
	}
	return ggui.Rct(ggui.Pt(p.X-g.knob, g.rect.Origin.Y), ggui.Sz(2*g.knob, g.rect.Size.H))
}

package widget

import (
	"reflect"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
)

// Overscroll says what a Scroll does when a touch pan, a fling or the wheel
// pushes past either end of its content.
type Overscroll uint8

const (
	// OverscrollClamp stops at the end. It is the default.
	OverscrollClamp Overscroll = iota
	// OverscrollBounce lets the content follow past the end with growing
	// resistance and springs it back once the input stops, as iOS does.
	OverscrollBounce
	// OverscrollStretch stretches the content along the axis from the end
	// it is pulled at, instead of moving it, and relaxes it the same way.
	OverscrollStretch
)

// scrollPhysics is the part of a ScrollWidget that moves on its own:
// overscroll, snapping and the animated scrolls a ScrollController asks for.
type scrollPhysics struct {
	mode   Overscroll
	snap   float64 // snap interval; 0 snaps nowhere
	paging bool    // snap to the viewport's extent
	ctrl   *ScrollController

	scrollMotionState // carried across a rebuild by adopt

	applied *scrollRequest // what attach applied in this layout, until paint
	painted bool           // painted, so adopted what it replaces: requests apply at once

	// A rebuild can clamp an external write back to the old offset before
	// Adopt sees it. Keep the first raw value and any intervening changes.
	firstBoundVal      float64
	changedBeforeAdopt bool
}

// scrollMotionState is what a scroll is doing on its own, which a rebuilt
// one carries on with.
type scrollMotionState struct {
	boundKey     any // reactive.BindingKey, also through embedded bindings
	lastBoundVal float64
	hasLastBound bool

	over       float64 // how far the content is pulled past an end: offset minus where it shows
	overMotion ggui.Motion
	relaxing   bool // over is springing back
	lastInput  time.Time
	from       float64 // the offset when the gesture began
	dir        float64 // the sign of the last movement
	settle     bool    // waiting for input to pause
	lifted     bool    // the fingers lifted, or their momentum stopped: settle now
	released   bool    // they lifted past an end; the momentum after is let go
	anim       ggui.Motion
	animating  bool
	steppedAt  time.Time         // the frame anim last moved the window in
	stepping   bool              // anim is a wheel's notch easing; see wheelStep
	autoCtrl   *ScrollController // internal controller for VirtualList.ScrollToKey without user Controller
}

func (p *scrollPhysics) adopt(s, old *ScrollWidget) {
	// Check the new widget first: a write after attach cancels its replay,
	// while a request newer than the external offset must still run.
	p.syncExternalBound(s)
	replay := p.applied
	changed := !p.painted && p.hasLastBound && old.phys.hasLastBound &&
		(p.changedBeforeAdopt || !property.Equal(p.firstBoundVal, old.phys.lastBoundVal))
	p.scrollMotionState = old.phys.scrollMotionState
	if p.ctrl != nil {
		p.autoCtrl = nil
	} else if p.autoCtrl != nil {
		p.autoCtrl.scroll = s
	}
	detected := p.syncExternalBound(s)
	if changed && !detected {
		p.stopBoundMotion(s)
	}
	if changed || detected {
		// FollowEnd judges the move against the old extent, before growth.
		s.pauseFollow = s.follow && (!old.laidOut || s.position() < old.maxOffset())
	}
	p.applied = replay
}

func (p *scrollPhysics) recordSelfWrite(s *ScrollWidget) {
	// A lens can round or clamp the requested value.
	v := s.rawPosition()
	if !p.hasLastBound {
		p.firstBoundVal = v
	}
	p.boundKey, p.lastBoundVal, p.hasLastBound = reactive.BindingKey(s.bound), v, true
}

// Inline Bind adapters have fresh keys on every rebuild. Keep motion when
// both are adapters and the offset did not change. State bindings, even at
// equal offsets, may belong to different tabs.
var inlineScrollBindingType = reflect.TypeOf(reactive.Bind[float64](nil, nil))

// syncExternalBound lets a changed offset take over before a step, a clamp
// or the next gesture can overwrite it. It reports whether motion was reset.
func (p *scrollPhysics) syncExternalBound(s *ScrollWidget) bool {
	if s.bound == nil {
		p.boundKey, p.hasLastBound = nil, false
		return false
	}
	key, v := reactive.BindingKey(s.bound), s.rawPosition()
	if !p.hasLastBound {
		p.firstBoundVal = v
		p.boundKey, p.lastBoundVal, p.hasLastBound = key, v, true
		return false
	}
	same := p.boundKey == key ||
		reflect.TypeOf(key) == inlineScrollBindingType && reflect.TypeOf(p.boundKey) == inlineScrollBindingType
	p.boundKey = key
	if same && property.Equal(v, p.lastBoundVal) {
		return false
	}
	p.lastBoundVal = v
	p.changedBeforeAdopt = !p.painted
	p.stopBoundMotion(s)
	s.pauseFollow = s.follow && (!s.laidOut || s.position() < s.maxOffset())
	return true
}

func (p *scrollPhysics) stopBoundMotion(s *ScrollWidget) {
	p.applied = nil
	if c := s.keyCtrl(); c != nil && c.scroll == s {
		c.clearKey() // also invalidate a placement already posted by placeKey
		if !p.painted {
			c.pending = nil
		}
	}
	p.animating, p.stepping, p.relaxing = false, false, false
	p.over, p.dir, p.settle = 0, 0, false
	p.lastInput, p.lifted, p.released = time.Time{}, false, false
}

// input notes a scroll gesture: what settling waits on and where it began.
// It stops a programmatic scroll and a spring-back under way.
func (p *scrollPhysics) input(s *ScrollWidget) {
	s.pauseFollow = false
	if c := s.keyCtrl(); c != nil {
		c.clearKey()
	}
	now := ggui.FrameTime()
	if p.lastInput.IsZero() || now.Sub(p.lastInput) >= scrollSettleDelay {
		p.from = s.position()
	}
	p.lastInput, p.lifted, p.released = now, false, false
	p.animating, p.stepping, p.relaxing = false, false, false
	p.settle = p.mode != OverscrollClamp || p.snap > 0 || p.paging
	if p.settle {
		ggui.WakeAt(now.Add(scrollSettleDelay))
	}
}

// step advances a programmatic scroll; Layout calls it before laying out
// the child for the new window. It moves the window once a frame: a frame
// lays the scroll out again until nothing changes, and content laid out
// at the new window, rows measured as they come into it, can move where
// the layout then holds the window, which another step to where the
// animation is would undo, writing a bound offset on every pass and never
// letting the frame settle.
func (p *scrollPhysics) step(s *ScrollWidget) {
	now := ggui.FrameTime()
	if !p.animating || now.Equal(p.steppedAt) {
		return
	}
	p.steppedAt = now
	v := p.anim.Value(now)
	if v == p.anim.Target() {
		p.animating = false
	}
	s.scrollTo(v)
}

// paint keeps a programmatic scroll and a spring-back moving, and settles
// a scroll once its input pauses.
func (p *scrollPhysics) paint(s *ScrollWidget) {
	now := ggui.FrameTime()
	p.applied, p.painted = nil, true // Adopt, if any, has run
	if p.animating {
		s.contain(true, s.relayout) // the next frame lays out the child for the next step
	}
	if p.relaxing {
		p.over = p.overMotion.Value(now)
		p.relaxing = p.over != 0
	}
	if !p.settle || s.dragging || p.animating && p.stepping {
		return
	}
	if wait := p.lastInput.Add(scrollSettleDelay); now.Before(wait) && !p.lifted {
		ggui.WakeAt(wait)
		return
	}
	p.settle, p.lifted = false, false
	if p.over != 0 {
		p.overMotion = ggui.Motion{}
		p.overMotion.MoveTo(p.over, now, 0)
		p.overMotion.MoveTo(0, now, s.barEnv.Motion(scrollSpringBack))
		p.over = p.overMotion.Value(now)
		p.relaxing = p.over != 0
	}
	if t, ok := s.snapTarget(); ok && t != s.position() {
		s.animateTo(t, true)
	}
}

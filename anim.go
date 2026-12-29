package ggui

import (
	"image/color"
	"sync"
	"time"

	"github.com/ironpark/ggui/internal/kinetics"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/property"
)

// Animation is a reactive value that moves toward its target over time
// instead of jumping, after Svelte's tweened and spring stores. Tween moves
// along an easing curve for a fixed duration; Spring moves with physics and
// keeps its momentum when retargeted mid-flight. Both are Readers, so a
// Reactive island that reads one rebuilds every frame the value moves:
//
//	width := ggui.Tween(0.0, 200*time.Millisecond)
//	...
//	ggui.View(width, func(v float64) ggui.Widget { return widget.EmptyBox().Size(v, 4) })
//	...
//	u.Set(width, 120) // slides there over 200ms
//
// The runtime steps every running animation once per frame, before effects
// are flushed. Tween and Spring created under an owner stop and release their
// registration when that owner is disposed; their value then stays frozen.
// Create component-local animations in setup so they survive builder reruns.
// Animations created without an owner live until they settle or Jump stops them.

// Easing maps normalized time in [0, 1] to normalized progress.
type Easing func(t float64) float64

// EaseLinear moves at constant speed.
func EaseLinear(t float64) float64 { return t }

// EaseOut starts fast and decelerates (cubic). It is the default: most UI
// motion should arrive gently.
func EaseOut(t float64) float64 { return kinetics.EaseOut(t) }

// EaseIn starts slowly and accelerates (cubic).
func EaseIn(t float64) float64 { return kinetics.EaseIn(t) }

// EaseInOut accelerates, then decelerates (cubic).
func EaseInOut(t float64) float64 { return kinetics.EaseInOut(t) }

// The curves below are kinetics', where their tests and
// benchmarks are.

// CubicBezier returns the easing CSS writes cubic-bezier(x1, y1, x2, y2): the
// curve from (0, 0) to (1, 1) with control points (x1, y1) and (x2, y2),
// read as progress y at time x. x1 and x2 are held to [0, 1] so time runs
// forward; y1 and y2 may leave it to overshoot.
//
//	ease := ggui.CubicBezier(0.4, 0, 0.2, 1)
func CubicBezier(x1, y1, x2, y2 float64) Easing { return kinetics.CubicBezier(x1, y1, x2, y2) }

// Interval runs e over the stretch of time from begin to end, both in
// [0, 1]: zero before it, one after. Give the parts of one animation
// overlapping or consecutive intervals to sequence them. A nil e is linear.
//
//	fade := ggui.Interval(0, 0.5, ggui.EaseOut)   // first half
//	grow := ggui.Interval(0.25, 1, ggui.EaseInOut) // overlapping the rest
func Interval(begin, end float64, e Easing) Easing { return kinetics.Interval(begin, end, e) }

// Reverse returns e flipped end for end: t maps to 1 - e(1-t), so an easing
// in becomes the matching easing out. Use it for the way back, so a panel
// that slid in with EaseOutBack leaves with the same curve mirrored. A nil
// e is linear, as in Interval.
func Reverse(e Easing) Easing { return kinetics.Reverse(e) }

// EaseInOutCubic is EaseInOut, by its full name.
func EaseInOutCubic(t float64) float64 { return kinetics.EaseInOutCubic(t) }

// EaseInBack pulls back a little before it moves forward.
func EaseInBack(t float64) float64 { return kinetics.EaseInBack(t) }

// EaseOutBack overshoots its target a little and settles back.
func EaseOutBack(t float64) float64 { return kinetics.EaseOutBack(t) }

// EaseInOutBack pulls back at the start and overshoots at the end.
func EaseInOutBack(t float64) float64 { return kinetics.EaseInOutBack(t) }

// EaseOutElastic overshoots and rings around its target like a plucked
// band before settling.
func EaseOutElastic(t float64) float64 { return kinetics.EaseOutElastic(t) }

// EaseInElastic is EaseOutElastic reversed: it winds up before it leaves.
func EaseInElastic(t float64) float64 { return kinetics.EaseInElastic(t) }

// EaseOutBounce drops onto its target and bounces to rest.
func EaseOutBounce(t float64) float64 { return kinetics.EaseOutBounce(t) }

// EaseInBounce is EaseOutBounce reversed: it bounces off its start.
func EaseInBounce(t float64) float64 { return kinetics.EaseInBounce(t) }

// EaseStandard is Material's standard curve, cubic-bezier(0.2, 0, 0, 1).
func EaseStandard(t float64) float64 { return kinetics.EaseStandard(t) }

// EaseStandardAccelerate is Material's standard curve for an exit.
func EaseStandardAccelerate(t float64) float64 { return kinetics.EaseStandardAccelerate(t) }

// EaseStandardDecelerate is Material's standard curve for an entrance.
func EaseStandardDecelerate(t float64) float64 { return kinetics.EaseStandardDecelerate(t) }

// EaseEmphasized is Material's emphasized curve: a slow start, a quick
// middle and a long, gentle arrival. It is the two halves below joined at
// (1/6, 0.4), as Material specifies it.
func EaseEmphasized(t float64) float64 { return kinetics.EaseEmphasized(t) }

// EaseEmphasizedAccelerate is Material's emphasized curve for an exit.
func EaseEmphasizedAccelerate(t float64) float64 { return kinetics.EaseEmphasizedAccelerate(t) }

// EaseEmphasizedDecelerate is Material's emphasized curve for an entrance.
func EaseEmphasizedDecelerate(t float64) float64 { return kinetics.EaseEmphasizedDecelerate(t) }

// stepper is an animation the runtime advances each frame.
type stepper interface {
	step(now time.Time) (running bool)
	active() bool
	// slot is where the animator keeps the animation's place in its list.
	slot() *animSlot
}

// animSlot is an animation's place in its animator's list, so that a Set
// on one already running, as a tween retargeted every frame is, finds it
// registered without searching the list or recording where it was set.
// The place is confirmed against the list rather than trusted, so a list
// emptied from outside, as tests do, leaves no animation thinking itself
// registered.
// animSlot is where an animation is kept in its animator's list, and, for
// one that follows a source, where it was made to: it is started by the
// source changing, and a report names that line rather than the Watch
// that runs it.
type animSlot struct {
	index   int
	follows *callStack
}

type animator struct {
	mu   sync.Mutex
	list []stepper
	// origins are where list's animations were started, for MotionReport,
	// resolved only when a frame is counted against them.
	origins  []callStack
	stepping []stepper // step's copy of list
	// done counts the steps that ran an OnDone callback, which may change
	// what no signal tells of: each window's next frame is painted whole.
	done uint64
}

// registered reports whether s is in the list, at the place it keeps.
func (a *animator) registered(s stepper) bool {
	i := s.slot().index
	return i >= 0 && i < len(a.list) && a.list[i] == s
}

func (a *animator) add(s stepper) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.registered(s) {
		return
	}
	s.slot().index = len(a.list)
	a.list = append(a.list, s)
	if f := s.slot().follows; f != nil {
		a.origins = append(a.origins, *f)
	} else {
		a.origins = append(a.origins, callerStack())
	}
}

// noteDirtiers counts where the running animations were started as having
// made a frame whole: one whose signals more than a paint reads.
func (a *animator) noteDirtiers() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.origins {
		noteDirtier(dirtyAnim, a.origins[i].outside())
	}
}

// remove drops a stopped animation immediately, even if no more frames run.
func (a *animator) remove(s stepper) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.registered(s) {
		return
	}
	i := s.slot().index
	last := len(a.list) - 1
	if i != last {
		a.list[i] = a.list[last]
		a.list[i].slot().index = i
	}
	a.list[last] = nil
	a.list = a.list[:last]
	if i < len(a.origins) {
		origLast := len(a.origins) - 1
		if i != origLast {
			a.origins[i] = a.origins[origLast]
		}
		a.origins[origLast] = callStack{}
		a.origins = a.origins[:origLast]
	}
	s.slot().index = -1
}

// active reports whether any non-paused animation is running.
func (a *animator) active() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, s := range a.list {
		if dp, ok := s.(decorativeStepper); ok && dp.decorativePaused() {
			continue
		}
		return true
	}
	return false
}

// decorativeStepper is an optional interface implemented by animations (such
// as endless TimelineValues) that suspend under IdleMotion without stopping.
type decorativeStepper interface {
	decorativePaused() bool
}

// step advances every running animation and drops the ones that finished.
func (a *animator) step(now time.Time) {
	a.mu.Lock()
	// The copy steps outside the lock, in a buffer kept from step to step
	// (taken, so that a step within a step makes its own).
	list := append(a.stepping[:0], a.list...)
	a.stepping = nil
	a.mu.Unlock()

	for _, s := range list {
		s.step(now)
	}
	// Filter the live list once: callbacks may have added or stopped other
	// animations during step. Preserve new registrations, and avoid a
	// quadratic series of removals when many animations finish together.
	a.mu.Lock()
	n := 0
	for i, s := range a.list {
		if s.active() {
			if n != i {
				a.list[n], a.origins[n] = s, a.origins[i]
				s.slot().index = n
			}
			n++
		}
	}
	clear(a.list[n:])
	a.list, a.origins = a.list[:n], a.origins[:n]
	clear(list)
	a.stepping = list[:0]
	a.mu.Unlock()
}

// TweenValue is a value that eases from where it is to its target over a fixed
// duration. Build one with Tween, or TweenWith for a value that is not a
// number.
type TweenValue[T any] struct {
	binding[T]
	w        *world // whose frames step it, from creation
	sig      *StateValue[T]
	duration time.Duration
	delay    time.Duration
	ease     Easing
	lerp     func(a, b T, t float64) T

	from, to   T
	start      time.Time
	running    bool
	disposed   bool
	place      animSlot
	targetSig  *StateValue[T]
	runningSig *StateValue[bool]
}

// reducedMotionActive reports whether animations on w should snap immediately
// because reduced motion is requested either in the active/root environment
// (ReducedMotionKey) or by the host's system preference (SystemReducedMotion).
func (w *world) reducedMotionActive() bool {
	if w != nil && w.envSet {
		if v, explicit := w.envAt.Get(ReducedMotionKey); explicit {
			return v
		}
	}
	if w != nil {
		if v, explicit := reactive.Peek(w.environment()).Get(ReducedMotionKey); explicit {
			return v
		}
	}
	if p, ok := lookupProbe(); ok {
		if w == nil || w == p.world() {
			return reactive.Peek(p.reducedMotionSignal())
		}
		return false
	}
	return reactive.Peek(systemReducedMotion)
}

// Tween creates a TweenValue at v that takes d to reach each new target, with
// EaseOut. Custom types use TweenWith.
func Tween(v float64, d time.Duration) *TweenValue[float64] {
	return TweenWith(v, d, lerpNumber[float64])
}

// TweenWith creates a TweenValue at v for any type, moved between targets by
// lerp: LerpColor, LerpPoint, LerpSize, LerpRect, LerpInsets, or a func of
// your own that returns a at zero and b at one.
//
//	at := ggui.TweenWith(ggui.Pt(0, 0), 200*time.Millisecond, ggui.LerpPoint)
func TweenWith[T any](v T, d time.Duration, lerp func(a, b T, t float64) T) *TweenValue[T] {
	if lerp == nil {
		panic("ggui: TweenWith requires a non-nil lerp")
	}
	t := &TweenValue[T]{w: boundWorld(), sig: State(v), duration: d, ease: EaseOut, lerp: lerp, from: v, to: v}
	t.binding = reactive.Bind(t.get, t.set)
	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(func() {
			t.disposed = true
			t.setRunning(false)
			if t.w != nil {
				t.w.anims.remove(t)
			}
		})
	}
	return t
}

func resolveAnimWorld(cur *world, s stepper, running bool) *world {
	unattached, _ := reactive.PeekDefaultWorld().(*world)
	if bw := boundWorld(); bw != nil && (cur == nil || (unattached != nil && cur == unattached)) {
		if cur != nil && cur != bw {
			cur.anims.remove(s)
		}
		if running {
			bw.anims.add(s)
		}
		return bw
	}
	if cur == nil {
		return unattachedWorld()
	}
	return cur
}

func (t *TweenValue[T]) resolveWorld() *world {
	t.w = resolveAnimWorld(t.w, t, t.running)
	return t.w
}

// TweenOf creates a TweenValue that follows src: it starts at src's value and
// eases to each new one over d. It watches src, so like Watch it needs an
// owner: create it in App.Setup or component setup.
//
//	bar := ui.Progress(ggui.TweenOf(fraction, 300*time.Millisecond))
func TweenOf(src Readable[float64], d time.Duration) *TweenValue[float64] {
	t := Tween(reactive.Peek(src), d)
	t.place.follows = followSite()
	reactive.Watch(src, t.set)
	return t
}

// followSite is where the function calling it, one that makes an
// animation follow a source, was called.
func followSite() *callStack {
	s := callerStack()
	return &s
}

// Easing sets the curve; see EaseLinear, EaseIn, EaseOut, EaseInOut.
func (t *TweenValue[T]) Easing(e Easing) *TweenValue[T] { t.ease = e; return t }

// Duration sets how long each move takes.
func (t *TweenValue[T]) Duration(d time.Duration) *TweenValue[T] { t.duration = d; return t }

// Delay holds each move at its start for d before it begins: give the items
// of a list growing delays to stagger them.
func (t *TweenValue[T]) Delay(d time.Duration) *TweenValue[T] { t.delay = d; return t }

// Get returns the current value and subscribes the running Effect, so a
// Builder that reads it rebuilds as the value moves.
func (t *TweenValue[T]) get() T {
	if t.running {
		t.resolveWorld()
	}
	return reactive.Get(t.sig)
}

func (t *TweenValue[T]) setRunning(v bool) {
	t.running = v
	if t.runningSig != nil {
		reactive.Set(t.runningSig, v)
	}
}

func (t *TweenValue[T]) setTarget(v T) {
	t.to = v
	if t.targetSig != nil {
		reactive.Set(t.targetSig, v)
	}
}

// Target returns where the value is heading, without subscribing.
func (t *TweenValue[T]) Target() T { return t.to }

// Running reports whether the tween is currently animating, without subscribing.
func (t *TweenValue[T]) Running() bool { return t.running }

// TargetSource returns a reactive Source tracking where the tween is heading.
func (t *TweenValue[T]) TargetSource() Source[T] {
	if t.targetSig == nil {
		t.targetSig = State(t.to)
	}
	return t.targetSig
}

// RunningSource returns a reactive Source tracking whether the tween is
// currently animating.
func (t *TweenValue[T]) RunningSource() Source[bool] {
	if t.runningSig == nil {
		t.runningSig = State(t.running)
	}
	return t.runningSig
}

// Set starts moving from the current value to target. Under reduced motion,
// it snaps immediately to target without animating.
func (t *TweenValue[T]) set(target T) {
	if t.disposed {
		return
	}
	w := t.resolveWorld()
	reduced := w.reducedMotionActive()
	if t.running && property.Equal(t.to, target) && !reduced {
		return
	}
	t.from = reactive.Peek(t.sig)
	t.setTarget(target)
	if (t.duration <= 0 && t.delay <= 0) || reduced || property.Equal(t.from, t.to) {
		reactive.Set(t.sig, target)
		t.setRunning(false)
		w.anims.remove(t)
		return
	}
	t.start = time.Time{} // taken from the first step
	t.setRunning(true)
	w.anims.add(t)
}

// Jump moves to v at once, with no animation.
func (t *TweenValue[T]) Jump(v T) {
	if t.disposed {
		return
	}
	t.from = v
	t.setTarget(v)
	t.setRunning(false)
	t.resolveWorld().anims.remove(t)
	reactive.Set(t.sig, v)
}

func (t *TweenValue[T]) active() bool    { return t.running }
func (t *TweenValue[T]) slot() *animSlot { return &t.place }

func (t *TweenValue[T]) step(now time.Time) bool {
	if !t.running {
		return false
	}
	if t.start.IsZero() {
		t.start = now.Add(t.delay)
	}
	if now.Before(t.start) {
		return true // still waiting out the delay
	}
	p := 1.0
	if t.duration > 0 {
		p = float64(now.Sub(t.start)) / float64(t.duration)
	}
	if p >= 1 {
		reactive.Set(t.sig, t.to)
		t.setRunning(false)
		return false
	}
	ease := t.ease
	if ease == nil {
		ease = EaseOut
	}
	start, from, to := t.start, t.from, t.to
	f := ease(xutil.Clamp(p, 0, 1))
	if !t.running || t.start != start {
		return t.running
	}
	reactive.Set(t.sig, t.lerp(from, to, f))
	return true
}

// lerpNumber is the straight line from a to b that Tween moves numbers on.
func lerpNumber[T Number](a, b T, t float64) T { return T(float64(a) + (float64(b)-float64(a))*t) }

// SpringValue is a value that moves toward its target like a mass on a spring:
// it overshoots a little, keeps its momentum when the target changes, and
// settles. Build one with Spring, or SpringWith for a value that is not a
// number.
type SpringValue[T any] struct {
	binding[T]
	w          *world // whose frames step it, from creation
	sig        *StateValue[T]
	vec        Vector[T]
	k          [4]kinetics.Spring // one for each number vec splits T into
	goal       T                  // the target as given, which the spring lands on exactly
	last       time.Time
	running    bool
	disposed   bool
	place      animSlot
	targetSig  *StateValue[T]
	runningSig *StateValue[bool]
}

// Spring creates a SpringValue at v. Stiffness and Damping tune the motion; the
// defaults settle in a few hundred milliseconds with a slight overshoot.
// Custom types use SpringWith.
func Spring(v float64) *SpringValue[float64] {
	return SpringWith(v, Vector[float64]{
		Split: func(v float64) [4]float64 { return [4]float64{v} },
		Join:  func(c [4]float64) float64 { return c[0] },
	})
}

// SpringWith creates a SpringValue at v for any type vec splits into numbers:
// ColorVector, PointVector, SizeVector, RectVector, InsetsVector, or one of
// your own. Each number springs on its own, with the same stiffness.
//
//	at := ggui.SpringWith(ggui.Pt(0, 0), ggui.PointVector)
func SpringWith[T any](v T, vec Vector[T]) *SpringValue[T] {
	if vec.Split == nil || vec.Join == nil {
		panic("ggui: SpringWith requires a Vector with Split and Join")
	}
	c := vec.Split(v)
	s := &SpringValue[T]{w: boundWorld(), sig: State(v), vec: vec, goal: v}
	s.binding = reactive.Bind(s.get, s.set)
	for i := range s.k {
		s.k[i] = kinetics.NewSpring(c[i])
	}
	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(func() {
			s.disposed = true
			s.setRunning(false)
			if s.w != nil {
				s.w.anims.remove(s)
			}
		})
	}
	return s
}

func (s *SpringValue[T]) resolveWorld() *world {
	s.w = resolveAnimWorld(s.w, s, s.running)
	return s.w
}

// SpringOf creates a SpringValue that follows src, as TweenOf does for a tween.
// It needs an owner, like Watch.
func SpringOf(src Readable[float64]) *SpringValue[float64] {
	s := Spring(reactive.Peek(src))
	s.place.follows = followSite()
	reactive.Watch(src, s.set)
	return s
}

// Stiffness sets the spring constant: higher snaps faster.
func (s *SpringValue[T]) Stiffness(k float64) *SpringValue[T] {
	for i := range s.k {
		s.k[i].Stiffness = k
	}
	return s
}

// Damping sets the friction: lower overshoots more, higher creeps.
func (s *SpringValue[T]) Damping(d float64) *SpringValue[T] {
	for i := range s.k {
		s.k[i].Damping = d
	}
	return s
}

// Get returns the current value and subscribes the running Effect.
func (s *SpringValue[T]) get() T {
	if s.running {
		s.resolveWorld()
	}
	return reactive.Get(s.sig)
}

func (s *SpringValue[T]) setRunning(v bool) {
	s.running = v
	if s.runningSig != nil {
		reactive.Set(s.runningSig, v)
	}
}

func (s *SpringValue[T]) setTarget(v T) {
	s.goal = v
	if s.targetSig != nil {
		reactive.Set(s.targetSig, v)
	}
}

// Target returns where the value is heading, without subscribing.
func (s *SpringValue[T]) Target() T { return s.goal }

// Running reports whether the spring is currently animating, without subscribing.
func (s *SpringValue[T]) Running() bool { return s.running }

// TargetSource returns a reactive Source tracking where the spring is heading.
func (s *SpringValue[T]) TargetSource() Source[T] {
	if s.targetSig == nil {
		s.targetSig = State(s.goal)
	}
	return s.targetSig
}

// RunningSource returns a reactive Source tracking whether the spring is
// currently animating.
func (s *SpringValue[T]) RunningSource() Source[bool] {
	if s.runningSig == nil {
		s.runningSig = State(s.running)
	}
	return s.runningSig
}

// Set retargets the spring; motion already under way carries over. Under
// reduced motion, it snaps immediately to target without animating.
func (s *SpringValue[T]) set(target T) {
	if s.disposed {
		return
	}
	w := s.resolveWorld()
	if w.reducedMotionActive() {
		s.Jump(target)
		return
	}
	to := s.vec.Split(target)
	if !s.running && property.Equal(s.goal, target) {
		atRest := true
		for i := range s.k {
			if s.k[i].Pos != to[i] || s.k[i].Vel != 0 {
				atRest = false
				break
			}
		}
		if atRest {
			return
		}
	}
	s.setTarget(target)
	for i, v := range to {
		s.k[i].To = v
	}
	if !s.running {
		s.last = time.Time{}
		s.setRunning(true)
		w.anims.add(s)
	}
}

// Jump moves to v at once and stops.
func (s *SpringValue[T]) Jump(v T) {
	if s.disposed {
		return
	}
	c := s.vec.Split(v)
	s.setTarget(v)
	s.setRunning(false)
	for i := range s.k {
		s.k[i].Pos, s.k[i].Vel, s.k[i].To = c[i], 0, c[i]
	}
	s.resolveWorld().anims.remove(s)
	reactive.Set(s.sig, v)
}

func (s *SpringValue[T]) active() bool    { return s.running }
func (s *SpringValue[T]) slot() *animSlot { return &s.place }

func (s *SpringValue[T]) step(now time.Time) bool {
	if !s.running {
		return false
	}
	if s.last.IsZero() {
		s.last = now
		return true
	}
	dt := now.Sub(s.last).Seconds()
	s.last = now
	rest := true
	var pos [4]float64
	for i := range s.k {
		rest = s.k[i].Step(dt) && rest
		pos[i] = s.k[i].Pos
	}
	if rest {
		s.setRunning(false)
		reactive.Set(s.sig, s.goal)
		return false
	}
	reactive.Set(s.sig, s.vec.Join(pos))
	return true
}

// Motion is a number a widget eases by itself, without a signal or a
// rebuild. The zero value is ready: the first move sets the position
// without animating, later ones ease to the target with EaseOut, starting
// from wherever the previous move had got to.
//
// It moves one of two kinds of thing, and each has its own calls. A look
// that changes nothing's size, a switch knob sliding over or a chevron
// turning, moves in Paint, with MoveTo, Toggle and Value: Value asks for
// the next frame while it moves, and that frame paints again.
//
//	func (s *knob) Paint(dst *ggui.Canvas, r ggui.Rect) {
//		now := ggui.Now()
//		s.pos.MoveTo(target, now, 150*time.Millisecond)
//		x := r.Origin.X + s.pos.Value(now)*r.Size.W
//		...
//	}
//
// A size, a panel folding open or a gap closing, moves in Layout, with
// LayoutTo and LayoutToggle. A frame that only paints again would paint
// the size the last layout left, so these ask for the next layout instead,
// under the Env the widget is laid out with, as Invalidate does: the
// widget keeps nothing to call later and checks nothing in Paint.
//
//	func (p *panel) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
//		size := lc.Measure(p.body, c)
//		lc.Place(p.body, ggui.Point{})
//		size.H *= p.open.LayoutToggle(lc.Env(), p.shown, 200*time.Millisecond)
//		return c.Constrain(size)
//	}
//
// widget.Reveal is such a panel, ready made.
type Motion struct {
	from, to float64
	start    time.Time
	duration time.Duration
	ease     Easing
	init     bool
}

// Easing sets the curve the motion moves along, EaseOut until it is set or
// when it is nil. Set it before the move it is for: the position is read
// along it, so one set mid-move jumps to the same time on the new curve.
func (m *Motion) Easing(e Easing) *Motion { m.ease = e; return m }

// MoveTo retargets the motion, starting from its position at now and
// arriving after d.
func (m *Motion) MoveTo(target float64, now time.Time, d time.Duration) {
	if m.moveTo(target, now, d) {
		activeWorld().frame.animate()
	}
}

// moveTo is MoveTo, reporting whether the motion was already under way at now
// rather than asking for a frame for it. Callers that drive their own frames
// via At (such as ScrollWidget's contained scroll animation) rely on MoveTo
// from rest not calling frame.animate(); Paint callers follow MoveTo with Value.
func (m *Motion) moveTo(target float64, now time.Time, d time.Duration) (moving bool) {
	if !m.init || d <= 0 {
		m.duration = 0
		m.from, m.to, m.init = target, target, true
		return false
	}
	if target == m.to {
		return false
	}
	var from float64
	from, moving = m.At(now)
	m.from, m.to, m.start, m.duration = from, target, now, d
	return moving
}

// Target is where the motion is heading, or where it rests once there:
// the target the last move gave it.
func (m *Motion) Target() float64 { return m.to }

// Shift moves the motion by d: where it started and where it is heading,
// so that every position on its way is d further along and its timing is
// as it was. It is for a motion over something that moved under it, as a
// Scroll easing to an offset shifts its motion by as much as a list above
// the window grew, keeping what is in view where it was.
func (m *Motion) Shift(d float64) {
	m.from += d
	m.to += d
}

// Toggle moves toward one while on and zero while off, over d, and
// returns the position at now: the progress of something revealing
// itself. A widget that shows or hides a panel calls it once per frame.
func (m *Motion) Toggle(on bool, now time.Time, d time.Duration) float64 {
	m.MoveTo(xutil.Pick(on, 1.0, 0.0), now, d)
	return m.Value(now)
}

// Value returns the position at now. While the motion is still moving it
// asks for another frame, so the caller may read now with FrameTime.
func (m *Motion) Value(now time.Time) float64 {
	v, moving := m.At(now)
	if moving {
		activeWorld().frame.animate()
	}
	return v
}

// At returns the position at now and whether the motion is still moving
// there, as Value does, but asks for no frame: for a widget that asks for
// the frames it needs itself, as one that eases several values along one
// Motion does, or that only wants to know where the motion is.
func (m *Motion) At(now time.Time) (pos float64, moving bool) {
	if m.duration <= 0 || m.from == m.to {
		return m.to, false
	}
	p := float64(now.Sub(m.start)) / float64(m.duration)
	if p >= 1 {
		m.from = m.to
		return m.to, false
	}
	ease := m.ease
	if ease == nil {
		ease = EaseOut
	}
	return m.from + (m.to-m.from)*ease(xutil.Clamp(p, 0, 1)), true
}

// LayoutTo is MoveTo and Value for a size, called from the Layout of a
// widget laid out under env: it heads for target, arriving d after the
// frame's instant, and returns the position at that instant. While the
// motion is still moving it asks for the next frame and, in it, for the
// widget to be laid out again, as Invalidate(env) does, so the frame that
// follows lays out the next step; one held within a Scroll's viewport is
// painted there alone. When env asks for reduced motion, d is zero and the
// position lands on target at once, as Env.Motion says.
//
// However often the widget is laid out in a frame, the frame asks for one
// more, and the frame in which it arrives asks for none: the request is
// taken up by the next frame's layout, not by another pass of this one.
func (m *Motion) LayoutTo(env Env, target float64, d time.Duration) float64 {
	now := FrameTime()
	m.moveTo(target, now, env.Motion(d))
	v, moving := m.At(now)
	if moving {
		Invalidate(env)
	}
	return v
}

// LayoutToggle is Toggle for a size: it moves toward one while on and
// zero while off, over d, as LayoutTo does, and returns how far it has
// got, which is the share of its size a panel folding open shows.
func (m *Motion) LayoutToggle(env Env, on bool, d time.Duration) float64 {
	return m.LayoutTo(env, xutil.Pick(on, 1.0, 0.0), d)
}

// A lerp moves between two values: it returns a at t = 0, b at t = 1, and
// what lies between for the rest. TweenWith takes one, so a tween can move
// any type; the ones here cover the values widgets are configured with.
// t may leave [0, 1] under an easing that overshoots, such as EaseOutBack;
// these extrapolate along the same line, and LerpColor clamps.

// LerpColor blends a into b in premultiplied sRGB, as CSS transitions do,
// so a fade to or from transparent does not darken through a gray fringe.
// A nil color is transparent. It returns a and b themselves at the ends,
// so a theme token tweened to stays that token.
func LerpColor(a, b color.Color, t float64) color.Color {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return ColorVector.Join(lerp4(ColorVector.Split(a), ColorVector.Split(b), t))
}

// LerpFloat is the straight line from a to b.
func LerpFloat(a, b, t float64) float64 { return a + (b-a)*t }

// LerpPoint moves along the straight line from a to b.
func LerpPoint(a, b Point, t float64) Point { return PointVector.Lerp(a, b, t) }

// LerpSize grows or shrinks a toward b.
func LerpSize(a, b Size, t float64) Size { return SizeVector.Lerp(a, b, t) }

// LerpRect moves and resizes a toward b.
func LerpRect(a, b Rect, t float64) Rect { return RectVector.Lerp(a, b, t) }

// LerpInsets moves each side of a toward b's.
func LerpInsets(a, b EdgeInsets, t float64) EdgeInsets { return InsetsVector.Lerp(a, b, t) }

func lerp4(a, b [4]float64, t float64) (c [4]float64) {
	for i := range c {
		c[i] = LerpFloat(a[i], b[i], t)
	}
	return c
}

// Vector splits a value into at most four numbers and joins them back, so a
// Spring can move each number on its own. Unused numbers stay zero.
type Vector[T any] struct {
	Split func(T) [4]float64
	Join  func([4]float64) T
}

// Lerp blends a into b number by number: the lerp a Vector implies.
func (v Vector[T]) Lerp(a, b T, t float64) T { return v.Join(lerp4(v.Split(a), v.Split(b), t)) }

var (
	// ColorVector splits a color into premultiplied red, green, blue and
	// alpha from 0 to 255. Join clamps, so a spring overshooting a color
	// stays a valid one.
	ColorVector = Vector[color.Color]{Split: splitColor, Join: joinColor}

	// PointVector splits a Point into X and Y.
	PointVector = Vector[Point]{
		Split: func(p Point) [4]float64 { return [4]float64{p.X, p.Y} },
		Join:  func(c [4]float64) Point { return Pt(c[0], c[1]) },
	}

	// SizeVector splits a Size into W and H.
	SizeVector = Vector[Size]{
		Split: func(s Size) [4]float64 { return [4]float64{s.W, s.H} },
		Join:  func(c [4]float64) Size { return Sz(c[0], c[1]) },
	}

	// RectVector splits a Rect into its origin and size.
	RectVector = Vector[Rect]{
		Split: func(r Rect) [4]float64 { return [4]float64{r.Origin.X, r.Origin.Y, r.Size.W, r.Size.H} },
		Join:  func(c [4]float64) Rect { return Rct(Pt(c[0], c[1]), Sz(c[2], c[3])) },
	}

	// InsetsVector splits EdgeInsets into top, right, bottom and left.
	InsetsVector = Vector[EdgeInsets]{
		Split: func(e EdgeInsets) [4]float64 { return [4]float64{e.Top, e.Right, e.Bottom, e.Left} },
		Join:  func(c [4]float64) EdgeInsets { return EdgeInsets{Top: c[0], Right: c[1], Bottom: c[2], Left: c[3]} },
	}
)

func splitColor(c color.Color) [4]float64 {
	if c == nil {
		return [4]float64{}
	}
	r, g, b, a := c.RGBA()
	const k = 255.0 / 0xffff
	return [4]float64{float64(r) * k, float64(g) * k, float64(b) * k, float64(a) * k}
}

func joinColor(c [4]float64) color.Color {
	a := xutil.Clamp(c[3], 0, 255)
	ch := func(v float64) uint16 { return uint16(xutil.Clamp(v, 0, a)*0xffff/255 + 0.5) }
	return color.RGBA64{R: ch(c[0]), G: ch(c[1]), B: ch(c[2]), A: uint16(a*0xffff/255 + 0.5)}
}

// TweenColor creates a TweenValue color that blends with LerpColor.
//
//	fill := ggui.TweenColor(idle, 150*time.Millisecond)
//	u.Set(fill, hover)
func TweenColor(c color.Color, d time.Duration) *TweenValue[color.Color] {
	return TweenWith(c, d, LerpColor)
}

// TweenOfWith creates a TweenValue that follows src, as TweenOf does, for any
// type lerp can move. It needs an owner, like Watch.
func TweenOfWith[T any](src Readable[T], d time.Duration, lerp func(a, b T, t float64) T) *TweenValue[T] {
	t := TweenWith(reactive.Peek(src), d, lerp)
	t.place.follows = followSite()
	reactive.Watch(src, t.set)
	return t
}

// SpringOfWith creates a SpringValue that follows src, as SpringOf does, for any
// type vec splits. It needs an owner, like Watch.
func SpringOfWith[T any](src Readable[T], vec Vector[T]) *SpringValue[T] {
	s := SpringWith(reactive.Peek(src), vec)
	s.place.follows = followSite()
	reactive.Watch(src, s.set)
	return s
}

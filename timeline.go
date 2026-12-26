package ggui

import (
	"math"
	"reflect"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/xutil"
)

// TimelineValue is the progress of one animation from zero to one, played
// forward and back on command: what several values move by together, so
// they start, reverse and stop as one. It is a Readable; derive the values
// it drives with Interval, Stagger and Interpolate. Build one with
// Timeline.
//
//	tl := ggui.Timeline(400 * time.Millisecond)
//	fade := tl.Interval(0, 0.5, ggui.EaseOut)
//	rise := ggui.Interpolate(tl.Interval(0.2, 1, ggui.EaseOutBack), 24.0, 0.0, ggui.LerpFloat)
//	...
//	tl.Play()
//
// Its progress itself is linear in time; the curves belong to what reads it.
// When the application's environment asks for reduced motion (SetEnv with
// ReducedMotionKey), Play and Reverse land on their end at once.
type TimelineValue struct {
	source[float64]
	w         *world     // whose frames step it, from creation
	owner     *frameLoop // owning window's loop for per-window IdleMotion isolation
	sig       *StateValue[float64]
	duration  time.Duration
	repeats   int // extra cycles each play runs, negative for ever
	alternate bool
	done      []func()

	from, dir float64 // progress the current cycle started at, and its direction
	left      int     // cycles still to run after this one
	start     time.Time
	pausedAt  time.Time // when IdleMotion paused this timeline, zero while running
	running   bool
	disposed  bool
	place     animSlot

	decorative    bool
	decorativeSet bool
	runningSig    *StateValue[bool]
}

// Timeline creates a TimelineValue at zero that takes d to play through.
// Like Tween, one created under an owner stops when the owner is disposed;
// create it in setup.
func Timeline(d time.Duration) *TimelineValue {
	tl := &TimelineValue{w: boundWorld(), owner: runningLoop(), sig: State(0.0), duration: d, dir: 1}
	tl.source = reactive.Reader(tl.get)
	if reactive.CurrentOwner() != nil {
		reactive.OnCleanup(func() {
			tl.disposed = true
			tl.setRunning(false)
			if tl.w != nil {
				tl.w.anims.remove(tl)
			}
		})
	}
	return tl
}

func (tl *TimelineValue) setRunning(v bool) {
	tl.running = v
	if tl.runningSig != nil {
		reactive.Set(tl.runningSig, v)
	}
}

func (tl *TimelineValue) resolveWorld() *world {
	tl.w = resolveAnimWorld(tl.w, tl, tl.running)
	return tl.w
}

// Duration sets how long playing from zero to one takes.
func (tl *TimelineValue) Duration(d time.Duration) *TimelineValue { tl.duration = d; return tl }

// Repeat makes each Play or Reverse run n more cycles after the first,
// starting each again from its beginning; a negative n repeats until Stop.
func (tl *TimelineValue) Repeat(n int) *TimelineValue { tl.repeats = n; return tl }

// Alternate makes repeated cycles turn around at each end instead of
// starting over, for a pulse or a ping-pong.
func (tl *TimelineValue) Alternate() *TimelineValue { tl.alternate = true; return tl }

// Decorative marks whether the timeline is decorative motion eligible to pause
// under Config.IdleMotion. By default, endless timelines (Repeat < 0) are
// decorative and finite timelines are not.
func (tl *TimelineValue) Decorative(v bool) *TimelineValue {
	tl.decorative, tl.decorativeSet = v, true
	return tl
}

func (tl *TimelineValue) isDecorative() bool {
	if tl.decorativeSet {
		return tl.decorative
	}
	return tl.repeats < 0
}

func (tl *TimelineValue) isIdlePaused() bool {
	if !tl.isDecorative() {
		return false
	}
	if tl.owner != nil {
		return tl.owner.decorativePaused
	}
	return DecorativePaused()
}

func (tl *TimelineValue) decorativePaused() bool {
	return tl.running && tl.isIdlePaused()
}

// OnDone calls fn each time a play or reverse runs to its end, every
// repeat included. Stop and Seek do not call it.
func (tl *TimelineValue) OnDone(fn func()) *TimelineValue { tl.done = append(tl.done, fn); return tl }

// Get returns the progress, from zero to one, and subscribes the running
// Effect.
func (tl *TimelineValue) get() float64 {
	if tl.running {
		tl.resolveWorld()
	}
	return reactive.Get(tl.sig)
}

// Running reports whether the timeline is playing, without subscribing.
func (tl *TimelineValue) Running() bool { return tl.running }

// RunningSource returns a reactive Source tracking whether the timeline is
// currently playing.
func (tl *TimelineValue) RunningSource() Source[bool] {
	if tl.runningSig == nil {
		tl.runningSig = State(tl.running)
	}
	return tl.runningSig
}

// Play runs the progress forward to one from where it is, or from zero
// when it is already there.
func (tl *TimelineValue) Play() { tl.run(1) }

// Reverse runs the progress back to zero from where it is, or from one
// when it is already there.
func (tl *TimelineValue) Reverse() { tl.run(-1) }

// Stop freezes the progress where it is.
func (tl *TimelineValue) Stop() {
	tl.setRunning(false)
	tl.pausedAt = time.Time{}
	tl.resolveWorld().anims.remove(tl)
}

// Seek stops the timeline and puts its progress at p, held to [0, 1].
func (tl *TimelineValue) Seek(p float64) {
	if tl.disposed {
		return
	}
	tl.Stop()
	if math.IsNaN(p) {
		p = 0
	}
	reactive.Set(tl.sig, xutil.Clamp(p, 0, 1))
}

func (tl *TimelineValue) run(dir float64) {
	if tl.disposed {
		return
	}
	end := xutil.Pick(dir > 0, 1.0, 0.0)
	w := tl.resolveWorld()
	if tl.duration <= 0 || w.reducedMotionActive() {
		tl.Seek(end)
		tl.finish()
		return
	}
	p := reactive.Peek(tl.sig)
	if p == end {
		p = 1 - end
	}
	if tl.owner == nil {
		tl.owner = runningLoop()
	}
	tl.from, tl.dir, tl.left = p, dir, tl.repeats
	tl.start = time.Time{} // taken from the first step
	tl.pausedAt = time.Time{}
	tl.setRunning(true)
	w.anims.add(tl)
}

func (tl *TimelineValue) finish() {
	for _, fn := range tl.done {
		fn()
	}
}

// finishStep is finish for a run that ends as a frame steps it. A callback
// there answers to no event whose region is painted again.
func (tl *TimelineValue) finishStep() {
	if len(tl.done) == 0 {
		return
	}
	tl.w.anims.done++
	for _, fn := range tl.done {
		noteDirtier(dirtyAnim, reflect.ValueOf(fn).Pointer())
	}
	tl.finish()
}

// end is the progress the current run is heading for.
func (tl *TimelineValue) end() float64 { return xutil.Pick(tl.dir > 0, 1.0, 0.0) }

func (tl *TimelineValue) active() bool    { return tl.running }
func (tl *TimelineValue) slot() *animSlot { return &tl.place }

func (tl *TimelineValue) step(now time.Time) bool {
	if !tl.running {
		return false
	}
	if tl.isIdlePaused() {
		if tl.pausedAt.IsZero() {
			tl.pausedAt = now
		}
		return true
	}
	if !tl.pausedAt.IsZero() {
		if !tl.start.IsZero() && now.After(tl.pausedAt) {
			tl.start = tl.start.Add(now.Sub(tl.pausedAt))
		}
		tl.pausedAt = time.Time{}
	}
	if tl.duration <= 0 || (tl.repeats >= 0 && tl.w.reducedMotionActive()) {
		// Duration was cut to zero (or reduced motion became active for a
		// finite timeline) mid-run: land on the end as run does, rather than
		// loop for ever.
		tl.setRunning(false)
		reactive.Set(tl.sig, tl.end())
		tl.finishStep()
		return tl.running
	}
	if tl.start.IsZero() {
		tl.start = now
	}
	d := float64(tl.duration)
	for {
		end := tl.end()
		left := (end - tl.from) * tl.dir // the part of the run still ahead
		elapsed := max(float64(now.Sub(tl.start))/d, 0)
		if elapsed < left {
			reactive.Set(tl.sig, tl.from+tl.dir*elapsed)
			return true
		}
		if tl.left == 0 {
			tl.setRunning(false)
			reactive.Set(tl.sig, end)
			tl.finishStep()
			return tl.running
		}
		// The cycle ended inside this frame: start the next where it did.
		if left == 1 {
			tl.start = tl.start.Add(tl.duration)
		} else if step := left * d; step >= d {
			tl.start = tl.start.Add(tl.duration)
		} else {
			tl.start = tl.start.Add(time.Duration(step))
		}
		if tl.left > 0 {
			tl.left--
		}
		reactive.Set(tl.sig, end) // what a done callback reads
		tl.finishStep()
		if !tl.running || tl.start.IsZero() {
			// A done callback stopped it, or played it again from where it
			// stands: that new run takes its start from the next step.
			return tl.running
		}
		if tl.duration <= 0 {
			// A done callback cut the duration to zero or negative: stop at
			// end rather than divide by zero or step backwards.
			tl.setRunning(false)
			return false
		}
		d = float64(tl.duration)
		tl.nextCycle(end, now)
	}
}

// nextCycle sets the run up for the cycle after the one that ended at end:
// back from end when it alternates, else from the start again. It fast-forwards
// over skipped full cycles when no OnDone callback is registered, when the
// timeline repeats forever (so a clock jump after a long pause never spins the
// UI thread), or when a finite jump exceeds maxDoneCallbacksPerStep.
const maxDoneCallbacksPerStep = 64

func (tl *TimelineValue) nextCycle(end float64, now time.Time) {
	if tl.alternate {
		tl.from, tl.dir = end, -tl.dir
	} else {
		tl.from = 1 - end
	}
	if tl.left == 0 || tl.duration <= 0 {
		return
	}
	rem := now.Sub(tl.start)
	if rem < tl.duration {
		return
	}
	cycles := int64(rem / tl.duration)
	if len(tl.done) != 0 && tl.left > 0 && cycles <= maxDoneCallbacksPerStep {
		return
	}
	if tl.left > 0 && cycles > int64(tl.left) {
		cycles = int64(tl.left)
	}
	tl.start = tl.start.Add(time.Duration(cycles) * tl.duration)
	if tl.left > 0 {
		tl.left -= int(cycles)
	}
	if tl.alternate && cycles%2 == 1 {
		end2 := tl.end()
		tl.from, tl.dir = end2, -tl.dir
	}
}

// Interval returns the timeline's progress through the stretch from begin
// to end, eased by e: zero before it, one after. See the package Interval.
func (tl *TimelineValue) Interval(begin, end float64, e Easing) Readable[float64] {
	fn := Interval(begin, end, e)
	return reactive.Reader(func() float64 { return fn(reactive.Get(tl)) })
}

// Stagger returns the progress of item i of n, eased by e, when each item
// plays for span of the timeline and their starts spread evenly across the
// rest: span 1 moves them all together, 1/n one after another. Use it for
// the rows of a list arriving in turn.
//
//	for i, row := range rows {
//		p := tl.Stagger(i, len(rows), 0.4, ggui.EaseOut)
//		... ggui.Interpolate(p, 12.0, 0.0, ggui.LerpFloat) ...
//	}
func (tl *TimelineValue) Stagger(i, n int, span float64, e Easing) Readable[float64] {
	if math.IsNaN(span) {
		span = 0
	}
	span = xutil.Clamp(span, 0, 1)
	if n <= 1 || span >= 1 {
		return tl.Interval(0, 1, e)
	}
	begin := float64(i) * (1 - span) / float64(n-1)
	return tl.Interval(begin, begin+span, e)
}

// Interpolate returns the value lerp gives between from and to at progress
// p: a Readable to bind a widget's property to, so it moves as p does.
//
//	box.BindWidth(ggui.Interpolate(tl, 40.0, 240.0, ggui.LerpFloat))
func Interpolate[T any](p Readable[float64], from, to T, lerp func(a, b T, t float64) T) Readable[T] {
	return reactive.Reader(func() T { return lerp(from, to, reactive.Get(p)) })
}

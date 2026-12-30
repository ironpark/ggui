package ggui

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

// maxFrameStep caps how far one frame may move the frame clock. A frame
// comes only when something asks for one, and none while the window is
// minimized, so the frame after a pause sees the whole pause as its delta, and
// without a cap every animation running at the time would teleport to its
// end. The cap turns a pause into a pause instead of a jump, and keeps a
// stiff spring stable after a frame that took too long.
const maxFrameStep = 100 * time.Millisecond

// frameClock is the time a frame's widgets see. It is frozen for the frame
// so that every animation painted in it agrees on the instant, whether it
// is stepped by the runtime or eased inside Paint, and it advances by at
// most maxFrameStep per frame so it never jumps.
type frameClock struct {
	mu   sync.Mutex
	now  time.Time // the frozen instant Now returns
	real time.Time // the raw reading now was last advanced from

	// read reports whether something painted this frame depends on time,
	// so the next frame must run without waiting for input: Now was called,
	// or a Motion reported that it is still moving.
	read bool

	// hidden counts the paints in progress of widgets wholly outside their
	// clip. Time read there does not mark the frame: nothing it moves can
	// show, and the frame that scrolls it into view resumes it.
	hidden int

	// marks counts the times something painted where it can be seen read
	// the time or asked to be painted again at one. Canvas.Paint compares
	// it across a widget's paint to learn that the widget moves with time,
	// and where: the place a frame that only time drives redraws.
	marks atomic.Uint64

	// wake is the earliest instant a widget asked to be painted again at,
	// or zero. It is for looks that change at a known time, like a caret
	// blink or a tooltip delay, which need no frame until then.
	wake time.Time

	// reactiveWake is the earliest pending wake-up requested outside Paint
	// (e.g. from Layout or a Derived/Effect such as i18n.Since). Unlike wake,
	// it survives intermediate frames until reached, when fireWake clears it
	// and increments wakeSig to invalidate subscribers and trigger re-layout.
	reactiveWake time.Time

	// wakeSig is lazily initialized on first WakeAt and incremented when
	// reactiveWake is reached, so Layout measurements and Derived/Effects
	// automatically recompute at clock boundaries.
	wakeSig *StateValue[uint64]

	// inLayout and inRead count active Layout passes and Read evaluations on
	// this clock so reactive WakeAt calls (e.g. i18n.Since in Layout/Derived)
	// set reactiveWake and subscribe wakeSig, while Paint/input WakeAt calls
	// (carets, scroll snap settle, tooltips, carousels) do not force layout.
	inLayout atomic.Int32
	inRead   atomic.Int32

	// pacedStep is the shortest period requested via Paced in this frame,
	// or zero when no paced widget painted. Coalesced once at takeWake so
	// mixed paced rates in a window wake strictly at the fastest rate
	// instead of creating beat frequencies.
	pacedStep time.Duration

	// dues are the wakes still ahead, each window's own: the windows of an
	// App share the clock, and one's frame may come while another waits.
	// The frame that comes for a wake reaches it however far off it lies,
	// unless the last frame asked for the next at once: something moves
	// then, which moving says. See begin.
	dues   []wakeDue
	moving bool

	// pinned is the raw time this clock advances from, or zero; see raw.
	// Probe.Advance sets it.
	pinned time.Time

	// source is the raw time source SetClock installed, or nil to take the
	// parent's: the clock of the world this clock's world inherits from.
	source func() time.Time
	parent *frameClock
}

// wakeDue is the wake the loop by asked for in its last frame.
type wakeDue struct {
	by *frameLoop
	at time.Time
}

// raw is the time the frame clock advances from: the time a Probe's
// Advance pinned, else the source SetClock installed here or on a parent,
// else time.Now. Animations do not read it directly: they read Now, the
// instant the current frame froze. A parent is read without its lock, as
// it belongs to the same goroutine.
func (f *frameClock) raw() time.Time {
	if !f.pinned.IsZero() {
		return f.pinned
	}
	for c := f; c != nil; c = c.parent {
		if c.source != nil {
			return c.source()
		}
	}
	return time.Now()
}

// timeRead reports whether the frame depends on time.
func (f *frameClock) timeRead() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read
}

// animate marks the frame as depending on time.
func (f *frameClock) animate() {
	f.mu.Lock()
	if f.hidden == 0 {
		f.read = true
		f.marks.Add(1)
	}
	f.mu.Unlock()
}

// hide and unhide bracket the paint of a widget no one can see.
func (f *frameClock) hide() {
	f.mu.Lock()
	f.hidden++
	f.mu.Unlock()
}

func (f *frameClock) unhide() {
	f.mu.Lock()
	f.hidden--
	f.mu.Unlock()
}

// takeWake returns the earliest wake-up asked for this frame, or zero.
func (f *frameClock) takeWake() time.Time {
	w, _ := f.takeWakeAligned(nil, nil)
	return w
}

// takePacedStep returns and clears the shortest Paced period requested in
// this frame of by's, which wants its next frame at once and so waits for
// no wake.
func (f *frameClock) takePacedStep(by *frameLoop) time.Duration {
	f.mu.Lock()
	step := f.pacedStep
	f.pacedStep = 0
	f.setDue(by, time.Time{})
	f.moving = true
	f.mu.Unlock()
	return step
}

// setDue keeps at as the wake by waits for, in place of its last, or none
// when at is zero. The caller holds mu.
func (f *frameClock) setDue(by *frameLoop, at time.Time) {
	i := slices.IndexFunc(f.dues, func(d wakeDue) bool { return d.by == by })
	switch {
	case i >= 0 && at.IsZero():
		f.dues = slices.Delete(f.dues, i, i+1)
	case i >= 0:
		f.dues[i].at = at
	case !at.IsZero():
		f.dues = append(f.dues, wakeDue{by, at})
	}
}

// forget drops the wake by waits for, as by closes.
func (f *frameClock) forget(by *frameLoop) {
	f.mu.Lock()
	f.setDue(by, time.Time{})
	f.mu.Unlock()
}

// takeWakeAligned returns the earliest wake-up asked for in this frame of
// by's (merging any explicit WakeAt with the coalesced Paced step), which it
// keeps as by's due, and the raw Paced step requested. When align is non-nil
// and a paced step was requested, align maps that step onto the shared pacing
// grid (e.g. across open windows of an App) before truncating to the next
// wake boundary.
func (f *frameClock) takeWakeAligned(by *frameLoop, align func(step time.Duration) time.Duration) (wake time.Time, step time.Duration) {
	f.mu.Lock()
	w := f.wake
	if !f.reactiveWake.IsZero() && (w.IsZero() || f.reactiveWake.Before(w)) {
		w = f.reactiveWake
	}
	step = f.pacedStep
	now := f.now
	f.wake, f.pacedStep = time.Time{}, 0
	if now.IsZero() && step > 0 {
		now = f.raw()
	}
	f.mu.Unlock()

	if step > 0 {
		aligned := step
		if align != nil {
			if a := align(step); a > 0 {
				aligned = a
			}
		}
		pw := now.Truncate(aligned).Add(aligned)
		if w.IsZero() || pw.Before(w) {
			w = pw
		}
	}

	f.mu.Lock()
	f.setDue(by, w)
	f.moving = false
	f.mu.Unlock()
	return w, step
}

// alignPacedStep snaps step up to an integer multiple of base when another
// active window in the same App paces faster, so slower windows coincide with
// the faster window's wake grid instead of creating beat wakes.
func alignPacedStep(step, base time.Duration) time.Duration {
	if base <= 0 || base >= step {
		return step
	}
	mult := step / base
	if mult < 1 {
		mult = 1
	}
	// Allow tiny integer-division rounding (e.g. time.Second/30 = 33_333_333ns
	// vs 2*(time.Second/60) = 33_333_332ns) without bumping mult up by one.
	if step-mult*base > time.Microsecond {
		mult++
	}
	return mult * base
}

// peek returns the frame's instant without marking the frame as depending
// on time, for callers that report their own motion.
func (f *frameClock) peek() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.now.IsZero() {
		return f.raw()
	}
	return f.now
}

// begin moves the clock forward by the time that has passed since the last
// frame, at most maxFrameStep, and returns the instant this frame reads.
// App calls it once per frame, before input.
//
// A frame a window asked to be woken for may move further, as far as the
// instant it was woken for: nothing moved in between to jump, and held to
// the cap, a caret that blinks every 530ms would see a tenth of a second
// pass at each wake and ask again for what is left, painting six frames for
// each blink and blinking three times too slowly. A frame another window
// runs meanwhile moves as far, and leaves the wake to the window that waits;
// where several wait, the furthest wake is the limit, for a covered window
// that runs no frame for its own holds none of the others back.
func (f *frameClock) begin(raw time.Time) time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.read = false
	f.wake = time.Time{}
	f.pacedStep = 0
	due := f.now
	if !f.moving {
		for _, d := range f.dues {
			if d.at.After(due) {
				due = d.at
			}
		}
	}
	switch {
	case f.now.IsZero():
		f.now = raw
	case raw.After(f.real):
		passed := raw.Sub(f.real)
		step := max(min(passed, maxFrameStep), min(passed, due.Sub(f.now)))
		f.now = f.now.Add(step)
	}
	f.real = raw
	return f.now
}

// set puts the clock at raw exactly, with no cap, for Probe: a headless
// frame has no pause to guard against, and a test wants the step it asked
// for however large.
func (f *frameClock) set(raw time.Time) time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.read = false
	f.wake = time.Time{}
	f.pacedStep = 0
	f.now, f.real = raw, raw
	return raw
}

// setSource installs the raw time source, nil to take the parent's, and
// returns the one before. The clock starts afresh from it.
func (f *frameClock) setSource(fn func() time.Time) (prev func() time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	prev, f.source = f.source, fn
	f.now, f.real, f.reactiveWake = time.Time{}, time.Time{}, time.Time{}
	clear(f.dues)
	f.dues = f.dues[:0]
	return prev
}

// instant returns the current frame's time, or the raw clock while no
// frame has begun.
func (f *frameClock) instant() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.hidden == 0 {
		f.read = true
		f.marks.Add(1)
	}
	if f.now.IsZero() {
		return f.raw()
	}
	return f.now
}

// Now returns the instant the current frame reads: sampled once per frame
// and frozen, so two widgets animating together stay in step, and never
// advancing more than maxFrameStep at a time, so nothing jumps when the
// window comes back from being hidden. Widgets that ease a value should
// read Now rather than time.Now, which also lets tests step them with
// Probe.Advance or SetClock. A read while painting a widget wholly outside
// its clip, such as a card scrolled out of view, does not ask for another
// frame.
func Now() time.Time { return activeWorld().frame.instant() }

// FrameTime is Now without the promise to paint again: reading it does not
// keep the app animating. Use it for the instant handed to a Motion, which
// asks for frames itself while it moves, or together with WakeAt.
func FrameTime() time.Time { return activeWorld().frame.peek() }

// ClockTime is the time now by the clock Now is sampled from: the one
// SetClock installed, or where Probe.Advance pinned a probe's, else
// time.Now. Unlike Now it is not frozen for the frame, and like FrameTime
// reading it keeps nothing animating. Use it to time input, such as how
// soon a second click follows the first or which keystrokes undo together,
// so that a test steps it with Advance as it does an animation.
func ClockTime() time.Time { return activeWorld().frame.raw() }

// PacedDecorative is Paced for endless decorative loops: when the active
// window's IdleMotion policy has paused decorative motion, it returns
// (FrameTime(), true) without scheduling a wake; otherwise it returns
// (Paced(every), false).
func PacedDecorative(every time.Duration) (now time.Time, paused bool) {
	if DecorativePaused() {
		return FrameTime(), true
	}
	return Paced(every), false
}

// Paced is Now for a look that loops on with no end, a spinner or a pulse:
// it asks for the next frame on a shared pacing grid rather than at every
// refresh of the display. Within a frame, multiple Paced calls coalesce onto
// the shortest requested period so mixed rates (for example 20 fps beside
// 30 fps) wake strictly at the fastest rate instead of beating together.
// Across multiple visible windows of an App, slower windows align to an
// integer multiple of the fastest active window's period.
func Paced(every time.Duration) time.Time {
	if every <= 0 {
		return Now()
	}
	f := &activeWorld().frame
	f.mu.Lock()
	if f.hidden == 0 {
		if f.pacedStep == 0 || every < f.pacedStep {
			f.pacedStep = every
		}
		f.marks.Add(1)
	}
	now := f.now
	if now.IsZero() {
		now = f.raw()
	}
	f.mu.Unlock()
	return now
}

func (f *frameClock) ensureWakeSig() *StateValue[uint64] {
	f.mu.Lock()
	sig := f.wakeSig
	f.mu.Unlock()
	if sig != nil {
		return sig
	}
	created := reactive.Untrack(func() *StateValue[uint64] { return State[uint64](0) })
	f.mu.Lock()
	if f.wakeSig == nil {
		f.wakeSig = created
	}
	sig = f.wakeSig
	f.mu.Unlock()
	return sig
}

func (f *frameClock) fireWake(now time.Time) {
	f.mu.Lock()
	due := !f.reactiveWake.IsZero() && !now.Before(f.reactiveWake)
	var sig *StateValue[uint64]
	if due {
		f.reactiveWake = time.Time{}
		sig = f.wakeSig
	}
	f.mu.Unlock()
	if due && sig != nil {
		reactive.Update(sig, func(v uint64) uint64 { return v + 1 })
	}
}

func (f *frameClock) requestWake(t time.Time) {
	if t.IsZero() {
		return
	}
	f.mu.Lock()
	if f.wake.IsZero() || t.Before(f.wake) {
		f.wake = t
	}
	f.mu.Unlock()
}

// WakeAt asks for a frame at t, for a look that changes at a known time
// such as a caret blink or a tooltip delay. Nothing is painted before then
// unless something else asks. The earliest request in a frame wins. A
// request made while painting a widget wholly outside its clip, as Now's
// read there is, wakes nothing: a spinner scrolled out of view would
// otherwise wake the window at its pace with nothing to show, and the
// frame that scrolls it back paints it and asks again.
func WakeAt(t time.Time) {
	if t.IsZero() {
		return
	}
	f := &activeWorld().frame
	f.mu.Lock()
	active := f.hidden == 0
	reactiveWake := active && (f.inLayout.Load() > 0 || f.inRead.Load() > 0)
	if active {
		if f.wake.IsZero() || t.Before(f.wake) {
			f.wake = t
		}
		if reactiveWake && (f.reactiveWake.IsZero() || t.Before(f.reactiveWake)) {
			f.reactiveWake = t
		}
		f.marks.Add(1)
	}
	f.mu.Unlock()
	if reactiveWake {
		reactive.Get(f.ensureWakeSig())
	}
}

// SetClock replaces the raw time source behind Now and every animation,
// and returns a function that restores the previous one. The frame clock
// starts again from the new source, so the next frame reads whatever it
// returns. A Probe that Advance has moved keeps the clock Advance gave it.
//
// Like SetEnv, it sets the clock of the App or Probe whose frames run on
// this goroutine, or, before any has, the clock every App and Probe made
// on the goroutine reads until it is given its own, so tests that set
// their own clocks may run in parallel. It is for tests:
//
//	restore := ggui.SetClock(func() time.Time { return now })
//	defer restore()
func SetClock(fn func() time.Time) (restore func()) {
	f := &activeWorld().frame
	prev := f.setSource(fn)
	return func() { f.setSource(prev) }
}

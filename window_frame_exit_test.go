package ggui

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggwd"
)

type closeOnMove struct{ w *Window }

func (h closeOnMove) HandlePointer(ev PointerEvent) bool {
	if ev.Kind == PointerMove {
		h.w.Close()
	}
	return true
}

// Close can run before input, during dispatch, during the structural
// flush or in a user effect after layout. None should submit a new frame
// or put the released window back into idle tracking.
func TestWindowFrameCloseStages(t *testing.T) {
	for _, stage := range []string{"callback", "post", "input", "hover", "tick", "settle", "backbuffer"} {
		t.Run(stage, func(t *testing.T) {
			trigger := State(false)
			var w *Window
			p := NewWindowProbe(func() Widget {
				closeOnChange := func() {
					if reactive.Get(trigger) {
						w.Close()
					}
				}
				switch stage {
				case "tick":
					reactive.Observe(closeOnChange)
				case "settle", "backbuffer":
					reactive.Effect(func() Cleanup { closeOnChange(); return nil })
				}
				if stage == "hover" {
					return FromFuncs(sized(10, 10).Layout, func(c *Canvas, r Rect) {
						c.HitPointer(r, closeOnMove{w})
						Paced(40 * time.Millisecond)
					})
				}
				return frameDeadlines{sized(10, 10)}
			}, Sz(32, 32))
			defer p.Close()
			w = p.w
			p.Step(0)
			if w.pacedStep.Load() == 0 {
				t.Fatal("missing initial pacing request")
			}
			before := framestats.Read()
			w.OnKey(func(KeyEvent) bool {
				if w.closed {
					t.Fatal("delivered input after close")
				}
				if stage == "input" {
					w.Close()
				}
				return true
			})
			switch stage {
			case "callback":
				w.OnFrame(w.Close)
				w.OnFrame(func() { t.Fatal("ran another callback after close") })
			case "post":
				w.Post(w.Close)
			case "hover":
				p.Move(Pt(2, 3))
			case "backbuffer":
				w.backdropTTL = backdropFrames
				reactive.Set(trigger, true)
			case "tick", "settle":
				reactive.Set(trigger, true)
			}
			p.Key("enter", "a")
			fr := p.Step(time.Millisecond)
			if runningLoop() == &w.frameLoop {
				t.Fatal("closed loop still active")
			}
			if !w.closed || fr.Next || !fr.Wake.IsZero() || w.pacedStep.Load() != 0 || fr.Painted != FrameSkipped || len(fr.Damage) != 0 {
				t.Fatalf("closed=%t frame=%+v paced=%d", w.closed, fr, w.pacedStep.Load())
			}
			if got := framestats.Read().Submitted - before.Submitted; got != 0 {
				t.Fatalf("submitted %d frames after close", got)
			}
			if again := p.Step(time.Millisecond); !again.At.IsZero() {
				t.Fatalf("closed probe ran again: %+v", again)
			}
		})
	}
}

func TestWindowFrameCycleStopsSubmission(t *testing.T) {
	for _, stage := range []string{"tick", "layout"} {
		t.Run(stage, func(t *testing.T) {
			p := NewWindowProbe(func() Widget {
				n := State(0)
				if stage == "tick" {
					reactive.Observe(func() { reactive.Set(n, reactive.Get(n)+1) })
					return sized(10, 10)
				}
				return Reactive(func() Widget { reactive.Get(n); return stateWritingLayout{n: n} })
			}, Sz(32, 32))
			defer p.Close()
			before := framestats.Read()
			step := func() (err error) {
				defer func() { err, _ = recover().(error) }()
				p.Step(time.Millisecond)
				return nil
			}
			err := step()
			if !errors.Is(err, ErrCycle) {
				t.Fatalf("first step: %v", err)
			}
			if p.w.frameErr != err {
				t.Fatal("window lost the cycle error")
			}
			if step() != err || p.frames != 1 {
				t.Fatal("probe ran another frame after a cycle")
			}
			if got := p.w.runFrameEvent(ggwd.FrameEvent{}); got != err {
				t.Fatalf("native retry: %v", got)
			}
			after := framestats.Read()
			if after.Submitted != before.Submitted || after.Frames != before.Frames {
				t.Fatalf("submissions %+d, native frames %+d", after.Submitted-before.Submitted, after.Frames-before.Frames)
			}
		})
	}
}

func TestWindowWakeTimerDueNow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := &Window{state: State(WindowNormal)}
		defer w.stopWakeTimer()
		now := FrameTime()
		for _, delay := range []time.Duration{0, -time.Second} {
			w.scheduleFrame(nil, false, now.Add(delay))
			timer := w.wakeTimer
			if timer == nil {
				t.Fatal("missing immediate timer")
			}
			synctest.Wait()
			if timer.Stop() {
				t.Fatal("due timer did not fire immediately")
			}
		}
		// Allow a callback to overlap replacement. Only the UI goroutine
		// owns the timer field, including when the old callback has begun.
		for range 100 {
			w.scheduleFrame(nil, false, now)
			w.scheduleFrame(nil, false, now.Add(time.Hour))
			replacement := w.wakeTimer
			synctest.Wait()
			if replacement == nil || w.wakeTimer != replacement || !replacement.Stop() {
				t.Fatal("lost replacement timer")
			}
		}
	})
}

// A failed native event counts once as time spent in the frame loop.
// A queued retry must return the same error before starting its timer.
func TestWindowFrameNativeCycleStats(t *testing.T) {
	p := NewWindowProbe(func() Widget {
		n := State(0)
		reactive.Observe(func() { reactive.Set(n, reactive.Get(n)+1) })
		return sized(10, 10)
	}, Sz(32, 32))
	defer p.Close()
	p.w.start()
	before := framestats.Read()
	// The structural flush fails before a surface is needed.
	err := p.w.runFrameEvent(ggwd.FrameEvent{})
	if !errors.Is(err, ErrCycle) || p.w.runFrameEvent(ggwd.FrameEvent{}) != err {
		t.Fatalf("expected the first cycle error on retry, got %v", err)
	}
	after := framestats.Read()
	if after.Frames != before.Frames+1 || after.Submitted != before.Submitted || after.Whole != before.Whole || p.w.drewNow {
		t.Fatalf("frames %+d, submissions %+d, whole %+d", after.Frames-before.Frames, after.Submitted-before.Submitted, after.Whole-before.Whole)
	}
}

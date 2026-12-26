package ggui

import (
	"testing"
	"time"
)

// easer moves for a tenth of a second from each time go is set, in its own
// Paint, as a hover fading does.
type easer struct {
	*block
	on *bool
	m  *Motion
}

func (e easer) Paint(*Canvas, Rect) {
	e.m.Toggle(*e.on, FrameTime(), 100*time.Millisecond)
}

// A window woken for a look that changes at a known time runs one frame for
// each, at its instant, whatever frames another window of the App runs in
// between: the two share a clock, not the wake.
func TestAWakeSurvivesAnotherWindowsFrames(t *testing.T) {
	const period = 530 * time.Millisecond
	for _, tc := range []struct {
		name  string
		other func(on *bool) Widget
		// meanwhile runs the other window's frames, at most 200ms of them,
		// and returns how long they took.
		meanwhile func(t *testing.T, a *App, p *WindowProbe, on *bool) time.Duration
	}{
		{"a still frame", func(*bool) Widget { return sized(10, 10) },
			func(t *testing.T, a *App, p *WindowProbe, _ *bool) time.Duration {
				p.w.Repaint()
				stepIn(t, a, p, 100*time.Millisecond)
				return 100 * time.Millisecond
			}},
		{"a hover easing", func(on *bool) Widget { return easer{sized(10, 10), on, &Motion{}} },
			func(t *testing.T, a *App, p *WindowProbe, on *bool) (passed time.Duration) {
				*on = !*on
				p.w.Repaint()
				for i := range 20 {
					passed += 10 * time.Millisecond
					if fr := stepIn(t, a, p, 10*time.Millisecond); !fr.Next {
						if i < 5 {
							t.Fatalf("the other window came to rest after %d frames, want it to ease", i+1)
						}
						return passed
					}
				}
				t.Fatal("the other window never came to rest")
				return 0
			}},
		{"a wake of its own", func(*bool) Widget { return waiter{period: 90 * time.Millisecond} },
			func(t *testing.T, a *App, p *WindowProbe, _ *bool) time.Duration {
				stepIn(t, a, p, 150*time.Millisecond)
				return 150 * time.Millisecond
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on := false
			a, ps := probesOf(t, Sz(40, 40),
				func() Widget { return waiter{period: period} },
				func() Widget { return tc.other(&on) })
			waits, other := ps[0], ps[1]
			last := waits.last
			for range 4 {
				// Reach a wake, so that each round starts with all of a period ahead.
				last = stepIn(t, a, waits, last.Wake.Sub(FrameTime()))
				if !last.At.Equal(last.At.Truncate(period)) {
					t.Fatalf("a woken frame ran at %v, short of the wake", last.At)
				}
				if ahead := last.Wake.Sub(last.At); ahead != period {
					t.Fatalf("the next wake is %v ahead, want %v", ahead, period)
				}
				passed := tc.meanwhile(t, a, other, &on)
				if now := FrameTime(); now.Sub(last.At) != passed {
					t.Fatalf("%v passed, and the clock moved %v", passed, now.Sub(last.At))
				}
			}
		})
	}
}

// The clock keeps the wake of a window until that window's next frame, the
// wake, or the window's end, and only a clock nothing moves by reaches it.
func TestAFrameClockKeepsAWakeForEachWindow(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return t0.Add(d) }
	var a, b frameLoop
	ask := func(f *frameClock, by *frameLoop, wake time.Time) {
		f.requestWake(wake)
		f.takeWakeAligned(by, nil)
	}
	start := func() *frameClock {
		f := &frameClock{}
		f.begin(t0)
		ask(f, &a, at(time.Second))
		return f
	}
	step := func(t *testing.T, f *frameClock, raw, want time.Duration) {
		t.Helper()
		if got := f.begin(at(raw)); !got.Equal(at(want)) {
			t.Fatalf("a frame %v on is at %v, want %v", raw, got.Sub(t0), want)
		}
	}
	t.Run("replaced", func(t *testing.T) {
		f := start()
		step(t, f, 50*time.Millisecond, 50*time.Millisecond)
		ask(f, &a, time.Time{})
		step(t, f, 2*time.Second, 150*time.Millisecond)
	})
	t.Run("passed", func(t *testing.T) {
		// The window is covered and runs no frame for its wake.
		f := start()
		step(t, f, time.Second, time.Second)
		ask(f, &b, time.Time{})
		step(t, f, 2*time.Second, 1100*time.Millisecond)
	})
	t.Run("two", func(t *testing.T) {
		// Neither the nearer nor the further one, whose window is covered,
		// keeps the other's frame short of its wake.
		for _, other := range []time.Duration{200 * time.Millisecond, time.Hour} {
			f := start()
			ask(f, &b, at(other))
			step(t, f, time.Second, time.Second)
		}
	})
	t.Run("closed", func(t *testing.T) {
		f := start()
		f.forget(&a)
		if len(f.dues) != 0 {
			t.Fatalf("the clock still waits for a closed window: %v", f.dues)
		}
		step(t, f, 2*time.Second, maxFrameStep)
	})
	t.Run("moving", func(t *testing.T) {
		// A pause mid-animation stays a pause though another window waits.
		f := start()
		step(t, f, 10*time.Millisecond, 10*time.Millisecond)
		f.takePacedStep(&b)
		step(t, f, 800*time.Millisecond, 110*time.Millisecond)
		// At rest again, the wake is reached as before.
		ask(f, &b, time.Time{})
		step(t, f, 5*time.Second, time.Second)
	})
}

// A window that closes takes the wake it waits for with it: a later frame of
// another does not move the clock as far as that.
func TestAClosedWindowsWakeMovesNoClock(t *testing.T) {
	a, ps := probesOf(t, Sz(100, 100), func() Widget { return sized(10, 10) }, func() Widget {
		return FromFuncs(sized(10, 10).Layout, func(*Canvas, Rect) { WakeAt(FrameTime().Add(5 * time.Second)) })
	})
	ps[1].w.Close()
	before := stepIn(t, a, ps[0], 0).At
	if d := stepIn(t, a, ps[0], 5*time.Second).At.Sub(before); d > maxFrameStep {
		t.Errorf("the frame moved the clock %v, want at most %v", d, maxFrameStep)
	}
}

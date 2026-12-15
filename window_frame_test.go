package ggui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

type frameDeadlines struct{ *block }

func (frameDeadlines) Paint(*Canvas, Rect) {
	Paced(40 * time.Millisecond)
	WakeAt(FrameTime().Add(time.Millisecond))
}

func TestWindowFrameDeadlines(t *testing.T) {
	p := NewWindowProbe(func() Widget { return frameDeadlines{sized(10, 10)} }, Sz(32, 32))
	defer p.Close()
	w := p.w
	w.world().frame.pinned = time.Unix(1000, 0)
	// Work posted from posted work waits for the next frame.
	w.Post(func() { w.Post(func() { w.Repaint() }) })
	first := p.Step(0)
	if !first.Next || !first.Wake.IsZero() || time.Duration(w.pacedStep.Load()) != 40*time.Millisecond {
		t.Fatalf("immediate frame %+v, step %d", first, w.pacedStep.Load())
	}
	second := p.Step(10 * time.Millisecond)
	if second.Next || !second.Wake.Equal(second.At.Add(time.Millisecond)) || time.Duration(w.pacedStep.Load()) != 40*time.Millisecond {
		t.Fatalf("timed frame %+v, step %d", second, w.pacedStep.Load())
	}
}

func TestWindowFramePointerIdle(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(32, 32))
	defer p.Close()
	w := p.w
	w.idlePolicy.After = time.Millisecond
	w.lastInput = time.Unix(1, 0)
	p.Step(0)
	if !w.decorativePaused {
		t.Fatal("first pointer sample counted as movement")
	}
	p.Move(Pt(2, 3))
	p.Step(time.Millisecond)
	if w.decorativePaused {
		t.Fatal("movement did not resume motion")
	}
	p.Step(2 * time.Millisecond)
	if !w.decorativePaused {
		t.Fatal("stationary pointer kept motion awake")
	}
}

func TestWindowFrameClosedByPost(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(32, 32))
	defer p.Close()
	p.Step(0)
	p.w.Post(p.w.Close)
	p.w.drewNow = false
	fr := p.Step(time.Millisecond)
	if !p.w.closed || p.w.drewNow || fr.Next || !fr.Wake.IsZero() {
		t.Fatalf("closed frame %+v drew %t", fr, p.w.drewNow)
	}
}

func BenchmarkWindowFrame(b *testing.B) {
	for _, mode := range []FramePaint{FrameSkipped, FrameWhole, FramePartial} {
		b.Run(mode.String(), func(b *testing.B) {
			p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(128, 128))
			defer p.Close()
			p.Step(0)
			step := func() WindowFrame {
				switch mode {
				case FrameWhole:
					p.w.Repaint()
				case FramePartial:
					p.w.RepaintRect(Rct(Pt(1, 1), Sz(5, 5)))
				}
				return p.Step(16 * time.Millisecond)
			}
			if got := step().Painted; got != mode {
				b.Fatalf("got %v, want %v", got, mode)
			}
			b.ReportAllocs()
			for b.Loop() {
				step()
			}
			if p.w.drew != mode {
				b.Fatalf("got %v, want %v", p.w.drew, mode)
			}
		})
	}
}

func TestWindowScheduleStopsPreviousTimer(t *testing.T) {
	for _, mode := range []string{"hidden", "minimized", "idle"} {
		t.Run(mode, func(t *testing.T) {
			p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(32, 32))
			defer p.Close()
			p.Step(0)
			w := p.w
			wake := FrameTime().Add(time.Hour)
			w.scheduleFrame(nil, false, wake)
			timer := w.wakeTimer
			if timer == nil {
				t.Fatal("visible window did not arm timer")
			}
			switch mode {
			case "hidden":
				w.cfg.Hidden = true
			case "minimized":
				reactive.Set(w.state, WindowMinimized)
			case "idle":
				wake = time.Time{}
			}
			w.scheduleFrame(nil, false, wake)
			if timer.Stop() || w.wakeTimer != nil {
				t.Fatal("window kept a wake timer")
			}
		})
	}
}

func TestWindowFrameImmediateDoesNotExtendClock(t *testing.T) {
	p := NewWindowProbe(func() Widget { return waiter{period: time.Second} }, Sz(32, 32))
	defer p.Close()
	p.w.world().frame.pinned = time.Unix(1000, 0)
	p.w.Post(func() { p.w.Post(func() { p.w.Repaint() }) })
	first := p.Step(0)
	second := p.Step(2 * time.Second)
	if !first.Next || second.At.Sub(first.At) != maxFrameStep {
		t.Fatalf("immediate frame advanced from %+v to %+v", first, second)
	}
	third := p.Step(2 * time.Second)
	if second.Next || !third.At.Equal(second.Wake) {
		t.Fatalf("timed frame advanced from %+v to %+v", second, third)
	}
}

type framePointer struct{ whole bool }

func (h framePointer) HandlePointer(PointerEvent) bool {
	if h.whole {
		RepaintAll()
	}
	return true
}

func TestWindowFramePointerDamage(t *testing.T) {
	for _, mode := range []string{"local", "all", "transformed"} {
		t.Run(mode, func(t *testing.T) {
			r := Rct(Pt(10, 10), Sz(12, 12))
			p := NewWindowProbe(func() Widget {
				return FromFuncs(sized(100, 100).Layout, func(dst *Canvas, _ Rect) {
					hit := func(c *Canvas) { c.HitPointer(r, framePointer{whole: mode == "all"}) }
					if mode == "transformed" {
						dst.Transform(Affine{}.Translate(1, 1), hit)
					} else {
						hit(dst)
					}
				})
			}, Sz(100, 100))
			defer p.Close()
			p.Step(0)
			p.Move(Pt(15, 15))
			fr := p.Step(time.Millisecond)
			if mode == "local" {
				if fr.Painted != FramePartial || len(fr.Damage) != 1 || !covers(fr.Damage[0], r) || fr.Damage[0].Size == Sz(100, 100) {
					t.Fatalf("local repaint %+v", fr)
				}
			} else if fr.Painted != FrameWhole {
				t.Fatalf("expected whole repaint, got %+v", fr)
			}
		})
	}
}

func TestWindowFrameMarksAllReasons(t *testing.T) {
	p := NewWindowProbe(func() Widget { return sized(10, 10) }, Sz(32, 32))
	defer p.Close()
	p.Step(0)
	w := p.w
	w.OnFrame(func() {})
	w.dirty.Store(0)
	w.dragOver = true
	fr := p.Step(time.Millisecond)
	want := dirtyCallback | dirtyInput
	if got := dirtyReason(w.dirty.Load()); !fr.Next || got&want != want {
		t.Fatalf("next %t, dirty %b, want callback and input", fr.Next, got)
	}
}

func TestWindowFrameAlignedWakeKeepsRawPeriod(t *testing.T) {
	probe := func(period time.Duration) *WindowProbe {
		p := NewWindowProbe(func() Widget {
			return FromFuncs(sized(10, 10).Layout, func(*Canvas, Rect) { Paced(period) })
		}, Sz(32, 32))
		p.w.world().frame.pinned = time.Unix(1000, 0)
		return p
	}
	fast, slow := probe(20*time.Millisecond), probe(30*time.Millisecond)
	defer fast.Close()
	defer slow.Close()
	// Share the sibling list while keeping each probe's clock deterministic.
	app := &App{windows: []*Window{fast.w, slow.w}}
	fast.w.app, slow.w.app = app, app
	defer func() { fast.w.app, slow.w.app = nil, nil }()
	fast.Step(0)
	fr := slow.Step(0)
	if fr.Next || !fr.Wake.Equal(fr.At.Truncate(40*time.Millisecond).Add(40*time.Millisecond)) || time.Duration(slow.w.pacedStep.Load()) != 30*time.Millisecond {
		t.Fatalf("aligned frame %+v step %d", fr, slow.w.pacedStep.Load())
	}
	fast.w.Hide()
	slow.w.Repaint()
	fr = slow.Step(time.Millisecond)
	if fr.Next || !fr.Wake.Equal(fr.At.Truncate(30*time.Millisecond).Add(30*time.Millisecond)) {
		t.Fatalf("hidden sibling still set the pace: %+v", fr)
	}
}

func BenchmarkWindowFramePaced(b *testing.B) {
	const period = 40 * time.Millisecond
	p := NewWindowProbe(func() Widget {
		return FromFuncs(sized(10, 10).Layout, func(*Canvas, Rect) { Paced(period) })
	}, Sz(128, 128))
	defer p.Close()
	p.w.world().frame.pinned = time.Unix(1000, 0)
	p.Step(0)
	check := func(fr WindowFrame) {
		if fr.Next || fr.Painted == FrameSkipped || fr.Wake.Sub(fr.At) != period || time.Duration(p.w.pacedStep.Load()) != period {
			b.Fatalf("unexpected paced frame %+v", fr)
		}
	}
	check(p.Step(period))
	b.ReportAllocs()
	for b.Loop() {
		p.Step(period)
	}
	check(p.last)
}

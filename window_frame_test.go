package ggui

import (
	"testing"
	"time"
)

type frameDeadlines struct{ *block }

func (frameDeadlines) Paint(*Canvas, Rect) {
	Paced(40 * time.Millisecond)
	WakeAt(FrameTime().Add(time.Millisecond))
}

func TestWindowFrameDeadlines(t *testing.T) {
	now := time.Unix(1000, 0)
	defer SetClock(func() time.Time { return now })()
	p := NewWindowProbe(func() Widget { return frameDeadlines{sized(10, 10)} }, Sz(32, 32))
	defer p.Close()
	w := p.w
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

package ggui

import (
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestIdleMotionPausesAndResumesDecorativeTimelineAndPaced(t *testing.T) {
	t.Run("timeout_and_input_resume_timeline", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer SetClock(func() time.Time { return now })()

		var tl *TimelineValue
		p := NewWindowProbe(func() Widget {
			tl = Timeline(time.Second).Repeat(-1)
			tl.Play()
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 40)) },
				func(dst *Canvas, r Rect) {
					_ = reactive.Get(tl)
				},
			)
		}, Sz(40, 40))
		defer p.Close()
		p.Window().SetIdleMotion(IdleMotion{After: 500 * time.Millisecond})

		// First frame anchors timeline start and lastInput.
		p.Step(0)

		// Advance in 50ms steps until 600ms: timeline should pause once >= 500ms pass.
		var pausedAt float64
		stopped := false
		for range 20 {
			fr := p.Step(50 * time.Millisecond)
			if !fr.Next && fr.Wake.IsZero() {
				stopped = true
				pausedAt = reactive.Peek(tl)
				break
			}
		}
		if !stopped {
			t.Fatal("endless decorative timeline never paused after IdleMotion.After")
		}
		if !tl.Running() {
			t.Fatal("paused timeline should still report Running() == true so it can resume")
		}

		// Time passes while idle: progress stays frozen and window asks for no frames.
		fr := p.Step(10 * time.Second)
		if fr.Next || !fr.Wake.IsZero() {
			t.Fatalf("still idle frame asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
		}
		if got := reactive.Peek(tl); got != pausedAt {
			t.Fatalf("progress moved while paused: got %v, want %v", got, pausedAt)
		}

		// User input resumes cleanly without jumping across the pause.
		p.Move(Pt(10, 10))
		fr = p.Step(50 * time.Millisecond)
		if !fr.Next {
			t.Fatal("decorative timeline did not resume on user input")
		}
		p.Step(50 * time.Millisecond)
		if got := reactive.Peek(tl); got == pausedAt {
			t.Fatalf("resumed timeline did not advance from %v", pausedAt)
		}
	})

	t.Run("unfocused_pauses_decorative_but_not_finite_timeline", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer SetClock(func() time.Time { return now })()

		var finite *TimelineValue
		p := NewWindowProbe(func() Widget {
			finite = Timeline(500 * time.Millisecond)
			finite.Play()
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 40)) },
				func(dst *Canvas, r Rect) {
					_, _ = PacedDecorative(33 * time.Millisecond)
					_ = reactive.Get(finite)
				},
			)
		}, Sz(40, 40))
		defer p.Close()
		p.Window().SetIdleMotion(IdleMotion{Unfocused: true})

		p.Step(0)
		// Lose focus: finite timeline still runs to completion, then PacedDecorative stays idle.
		p.SetFocused(false)
		for range 15 {
			fr := p.Step(50 * time.Millisecond)
			if !fr.Next && fr.Wake.IsZero() {
				break
			}
		}
		if reactive.Peek(finite) != 1 {
			t.Fatalf("finite timeline progress = %v, want 1 (unpaused by IdleMotion)", reactive.Peek(finite))
		}
		// Now that finite finished and window is unfocused, PacedDecorative wakes nothing.
		fr := p.Step(50 * time.Millisecond)
		if fr.Next || !fr.Wake.IsZero() {
			t.Fatalf("unfocused PacedDecorative asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
		}

		// Regaining focus resumes PacedDecorative.
		p.SetFocused(true)
		fr = p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("regaining focus did not resume PacedDecorative")
		}
	})

	t.Run("app_set_idle_motion_propagates_to_windows", func(t *testing.T) {
		a := New(Config{Title: "main"}, func() Widget { return Empty() })
		defer a.Close()
		policy := IdleMotion{Unfocused: true, After: 15 * time.Second}
		a.SetIdleMotion(policy)
		if a.MainWindow().frameLoop.idlePolicy != policy {
			t.Fatalf("main window idlePolicy = %+v, want %+v", a.MainWindow().frameLoop.idlePolicy, policy)
		}
		w2, err := a.OpenWindow(Config{Title: "child"}, func() Widget { return Empty() })
		if err != nil {
			t.Fatalf("OpenWindow: %v", err)
		}
		defer w2.Close()
		if w2.frameLoop.idlePolicy != policy {
			t.Fatalf("child window idlePolicy = %+v, want %+v", w2.frameLoop.idlePolicy, policy)
		}
	})

	t.Run("multi_window_paused_timeline_does_not_spin_sibling", func(t *testing.T) {
		a := New(Config{Title: "w1"}, func() Widget { return Empty() })
		defer a.Close()
		w2, err := a.OpenWindow(Config{Title: "w2", IdleMotion: IdleMotion{Unfocused: true}}, func() Widget { return Empty() })
		if err != nil {
			t.Fatalf("OpenWindow: %v", err)
		}
		defer w2.Close()

		// Create an endless decorative timeline owned by w2.
		prev := runningLoop()
		setRunning(&w2.frameLoop)
		tl2 := Timeline(time.Second).Repeat(-1)
		tl2.Play()
		restoreRunning(prev, &w2.frameLoop)

		// Blur w2 while w1 remains focused.
		w2.frameLoop.setWindowFocus(false, time.Now())
		if !w2.frameLoop.decorativePaused {
			t.Fatal("w2 should be decorativePaused when unfocused")
		}
		// Under w1 (focused), w2's paused timeline must NOT be reported active.
		setRunning(&a.MainWindow().frameLoop)
		defer restoreRunning(prev, &a.MainWindow().frameLoop)
		if a.MainWindow().world().anims.active() {
			t.Fatal("w2's paused decorative timeline reported active under focused w1")
		}
	})

	t.Run("after_long_idle_and_focus_regain_uses_consistent_clock", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer SetClock(func() time.Time { return now })()

		p := NewWindowProbe(func() Widget {
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 40)) },
				func(dst *Canvas, r Rect) {
					_, _ = PacedDecorative(50 * time.Millisecond)
				},
			)
		}, Sz(40, 40))
		defer p.Close()
		p.Window().SetIdleMotion(IdleMotion{Unfocused: true, After: 500 * time.Millisecond})

		p.Step(0)
		p.SetFocused(false)
		p.Step(30 * time.Second) // 30s idle while unfocused; raw() advances 30s, FrameTime() capped by 100ms
		p.SetFocused(true)
		fr := p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("expected decorative animation to resume on focus regain")
		}
		// Advance 600ms with no further input: must pause after 500ms, not wait 30s.
		frames := p.Idle(16*time.Millisecond, time.Second)
		if len(frames) == 0 {
			t.Fatal("expected frames before 500ms timeout")
		}
		last := frames[len(frames)-1]
		if last.Next || !last.Wake.IsZero() {
			t.Fatalf("did not pause after 500ms post-focus-regain: last=%+v", last)
		}
	})
}

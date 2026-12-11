package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/svgx"
)

func TestCaretBlinkStopsAfterTimeoutAndUnfocus(t *testing.T) {
	t.Run("TextInput_stops_after_10s_and_resumes_on_input", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		val := ggui.State("hello")
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return widget.Box(widget.TextInput(val)).Width(160).Height(32)
		}, ggui.Sz(200, 60))
		defer p.Close()

		p.Step(0)
		// Click inside to focus the text input.
		p.Click(ggui.Pt(20, 16))
		fr := p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("focused TextInput did not schedule initial caret blink wake")
		}

		// Follow wakes for 12s without input: blinking should stop around 10s.
		frames := p.Idle(16*time.Millisecond, 12*time.Second)
		if len(frames) == 0 {
			t.Fatal("expected caret blink frames before 10s timeout")
		}
		last := frames[len(frames)-1]
		if last.Next || !last.Wake.IsZero() {
			t.Fatalf("TextInput caret never stopped blinking after 10s: last=%+v", last)
		}

		// Typing resumes blinking.
		p.Text("!")
		fr = p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("TextInput caret did not resume blinking after text input")
		}

		// Losing OS focus stops caret blink immediately.
		p.SetFocused(false)
		fr = p.Step(16 * time.Millisecond)
		if !fr.Wake.IsZero() || fr.Next {
			t.Fatalf("unfocused window TextInput still asked Next=%v Wake=%v", fr.Next, fr.Wake)
		}

		// Regaining OS focus resumes blinking.
		p.SetFocused(true)
		fr = p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("regaining OS focus did not resume TextInput caret blink")
		}
	})

	t.Run("InputOTP_stops_after_10s", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		code := ggui.State("")
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ui.InputOTP(code, 4)
		}, ggui.Sz(240, 80))
		defer p.Close()

		p.Step(0)
		p.Click(ggui.Pt(20, 20))
		// Let focus ring settle, then follow idle wakes past 10s.
		p.Run(16*time.Millisecond, 30)
		frames := p.Idle(16*time.Millisecond, 12*time.Second)
		if len(frames) == 0 {
			t.Fatal("focused InputOTP did not blink before 10s timeout")
		}
		last := frames[len(frames)-1]
		if last.Next || !last.Wake.IsZero() {
			t.Fatalf("InputOTP after 12s idle still asked Next=%v Wake=%v, want idle", last.Next, last.Wake)
		}
	})
}

func TestIdleMotionPausesEndlessSVGAndCarouselNotSpinner(t *testing.T) {
	const animSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
		<rect x="2" y="2" width="20" height="20">
			<animate attributeName="opacity" from="0.2" to="1" dur="1s" repeatCount="indefinite"/>
		</rect>
	</svg>`

	t.Run("endless_SVG_pauses_and_resumes_unless_Decorative_false", func(t *testing.T) {
		doc, err := svgx.Parse(strings.NewReader(animSVG))
		if err != nil {
			t.Fatalf("svgx.Parse: %v", err)
		}
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		var ctrl widget.SVGController
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return widget.SVG(doc).Controller(&ctrl).Loop(-1).Size(40, 40)
		}, ggui.Sz(60, 60))
		defer p.Close()
		p.Window().SetIdleMotion(ggui.IdleMotion{Unfocused: true, After: time.Second})

		fr := p.Step(0)
		if fr.Wake.IsZero() {
			t.Fatal("endless SVG did not schedule initial paced wake")
		}
		// Advance within timeout: still playing.
		fr = p.Step(100 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("endless SVG paused before IdleMotion.After")
		}
		// Blur window -> pauses immediately and schedules no wake.
		p.SetFocused(false)
		fr = p.Step(16 * time.Millisecond)
		if fr.Next || !fr.Wake.IsZero() {
			t.Fatalf("blurred endless SVG asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
		}
		pausedPos := ctrl.Time()

		// Focus window -> resumes cleanly without jumping.
		p.SetFocused(true)
		fr = p.Step(100 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("focused endless SVG did not resume waking")
		}
		if ctrl.Time() != pausedPos {
			t.Fatalf("SVG jumped on resume: got %v, want %v", ctrl.Time(), pausedPos)
		}

		// SVG marked Decorative(false) keeps running when unfocused.
		p2 := ggui.NewWindowProbe(func() ggui.Widget {
			return widget.SVG(doc).Loop(-1).Decorative(false).Size(40, 40)
		}, ggui.Sz(60, 60))
		defer p2.Close()
		p2.Window().SetIdleMotion(ggui.IdleMotion{Unfocused: true})
		p2.Step(0)
		p2.SetFocused(false)
		fr2 := p2.Step(16 * time.Millisecond)
		if fr2.Wake.IsZero() {
			t.Fatal("Decorative(false) SVG should keep animating under IdleMotion")
		}
	})

	t.Run("Spinner_keeps_running_under_IdleMotion", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ui.Spinner()
		}, ggui.Sz(60, 60))
		defer p.Close()
		p.Window().SetIdleMotion(ggui.IdleMotion{Unfocused: true, After: time.Second})

		p.Step(0)
		p.SetFocused(false)
		fr := p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("Spinner (progress indicator) must not be paused by IdleMotion")
		}
	})

	t.Run("Spinner_PauseWhenUnfocused_stops_when_unfocused_and_resumes_on_focus", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ui.Spinner().PauseWhenUnfocused(true)
		}, ggui.Sz(60, 60))
		defer p.Close()
		p.Window().SetIdleMotion(ggui.IdleMotion{Unfocused: true, After: time.Second})

		// While focused, keeps spinning even past IdleMotion.After.
		p.Step(0)
		now = now.Add(2 * time.Second)
		fr := p.Step(2 * time.Second)
		if fr.Wake.IsZero() {
			t.Fatal("PauseWhenUnfocused Spinner should keep spinning while focused past IdleMotion.After")
		}

		// Losing focus stops wakes immediately.
		p.SetFocused(false)
		fr = p.Step(16 * time.Millisecond)
		if fr.Next || !fr.Wake.IsZero() {
			t.Fatalf("PauseWhenUnfocused Spinner woke while unfocused: Next=%v Wake=%v", fr.Next, fr.Wake)
		}

		// Regaining focus resumes spinning.
		p.SetFocused(true)
		fr = p.Step(16 * time.Millisecond)
		if fr.Wake.IsZero() {
			t.Fatal("PauseWhenUnfocused Spinner did not resume on focus")
		}
	})

	t.Run("Carousel_autoplay_pauses_under_IdleMotion", func(t *testing.T) {
		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		defer ggui.SetClock(func() time.Time { return now })()

		sel := ggui.State(0)
		p := ggui.NewWindowProbe(func() ggui.Widget {
			return ui.Carousel(sel, widget.Text("A"), widget.Text("B")).Loop(true).Autoplay(time.Second)
		}, ggui.Sz(200, 120))
		defer p.Close()
		p.Window().SetIdleMotion(ggui.IdleMotion{Unfocused: true})

		// Move pointer outside carousel bounds so hover does not pause autoplay.
		p.Move(ggui.Pt(250, 250))
		fr := p.Step(0)
		if fr.Wake.IsZero() {
			t.Fatal("Carousel autoplay did not schedule wake")
		}
		p.SetFocused(false)
		fr = p.Step(16 * time.Millisecond)
		if fr.Next || !fr.Wake.IsZero() {
			t.Fatalf("unfocused Carousel autoplay asked Next=%v Wake=%v, want idle", fr.Next, fr.Wake)
		}
	})
}

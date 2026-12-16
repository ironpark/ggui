package ggui

import (
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggwd"
)

// wheelCatcher is a window 100 square whose one region keeps the scrolls
// that reach it, with the pointer over it.
func wheelCatcher() (*WindowProbe, *[]PointerEvent) {
	got := new([]PointerEvent)
	p := NewWindowProbe(func() Widget {
		return onPointer(sized(100, 100), func(ev PointerEvent) bool {
			if ev.Kind == PointerScroll {
				*got = append(*got, ev)
			}
			return true
		})
	}, Sz(100, 100))
	p.Run(16*time.Millisecond, 3)
	p.Move(Pt(50, 50))
	p.Step(16 * time.Millisecond)
	*got = nil
	return p, got
}

// scrollsIn sends evs to p in one frame and returns the scrolls that
// reached the window's region.
func scrollsIn(p *WindowProbe, got *[]PointerEvent, evs ...ggwd.ScrollEvent) []PointerEvent {
	*got = nil
	for _, ev := range evs {
		p.handle(ev)
	}
	p.Step(16 * time.Millisecond)
	return *got
}

// A vertical scroll the window gets with Shift held, and no other
// modifier, arrives horizontal: a wheel's notches with the distance the
// platform gave for them, and a precise scroll with no phase. A scroll
// with a horizontal part, one with Ctrl, Alt or Meta held beside Shift,
// and one the platform reports in a trackpad's gesture arrive as they
// came. Each arrives with its modifiers.
func TestShiftWheelScrollsSideways(t *testing.T) {
	t.Parallel()
	shift := Mods{Shift: true}
	precise := func(px Point, mods Mods, phase ScrollPhase) ggwd.ScrollEvent {
		return ggwd.ScrollEvent{X: px.X / ggwd.PreciseLine, Y: px.Y / ggwd.PreciseLine, Line: ggwd.PreciseLine, Precise: true, Modifiers: mods, Phase: phase}
	}
	for _, c := range []struct {
		name   string
		ev     ggwd.ScrollEvent
		scroll Point // what the one event arrives with
		by     Point
		step   bool
	}{
		{"a notch", ggwd.ScrollEvent{Y: -1, Modifiers: shift}, Pt(-1, 0), Pt(-WheelLine, 0), false},
		{"a notch the platform measured", ggwd.ScrollEvent{Y: -1, Line: 100, Modifiers: shift}, Pt(-1, 0), Pt(-100, 0), true},
		{"notches up", ggwd.ScrollEvent{Y: 2, Line: 100, Modifiers: shift}, Pt(2, 0), Pt(200, 0), true},
		{"a precise scroll with no phase", precise(Pt(0, -12), shift, ScrollPhaseNone), Pt(-12, 0), Pt(-12, 0), false},
		{"a notch already sideways", ggwd.ScrollEvent{X: -1, Line: 100, Modifiers: shift}, Pt(-1, 0), Pt(-100, 0), true},
		{"no Shift", ggwd.ScrollEvent{Y: -1}, Pt(0, -1), Pt(0, -WheelLine), false},
		{"Ctrl", ggwd.ScrollEvent{Y: -1, Modifiers: Mods{Ctrl: true}}, Pt(0, -1), Pt(0, -WheelLine), false},
		{"Ctrl and Shift", ggwd.ScrollEvent{Y: -1, Modifiers: Mods{Shift: true, Ctrl: true}}, Pt(0, -1), Pt(0, -WheelLine), false},
		{"Alt and Shift", ggwd.ScrollEvent{Y: -1, Modifiers: Mods{Shift: true, Alt: true}}, Pt(0, -1), Pt(0, -WheelLine), false},
		{"Meta and Shift", ggwd.ScrollEvent{Y: -1, Modifiers: Mods{Shift: true, Meta: true}}, Pt(0, -1), Pt(0, -WheelLine), false},
		{"a gesture beginning", precise(Pt(0, -12), shift, ScrollPhaseBegan), Pt(0, -12), Pt(0, -12), false},
		{"a gesture going on", precise(Pt(0, -12), shift, ScrollPhaseChanged), Pt(0, -12), Pt(0, -12), false},
		{"a gesture's last move", precise(Pt(0, -12), shift, ScrollPhaseEnded), Pt(0, -12), Pt(0, -12), false},
		{"a gesture's momentum", precise(Pt(0, -12), shift, ScrollPhaseMomentum), Pt(0, -12), Pt(0, -12), false},
		{"a gesture's momentum stopping", precise(Pt(0, -12), shift, ScrollPhaseMomentumEnded), Pt(0, -12), Pt(0, -12), false},
	} {
		p, got := wheelCatcher()
		evs := scrollsIn(p, got, c.ev)
		p.Close()
		if len(evs) != 1 || evs[0].Scroll != c.scroll || evs[0].ScrollBy() != c.by || evs[0].ScrollStep != c.step || evs[0].ScrollPixels != c.ev.Precise || evs[0].Mods != c.ev.Modifiers {
			t.Errorf("%s: arrived as %+v, want one scroll of %v by %v, step %v, with %+v held", c.name, evs, c.scroll, c.by, c.step, c.ev.Modifiers)
		}
	}
}

// Each scroll the platform sends is turned on its own, with its own
// modifiers and phase, not the sum of a frame's: a Shift notch turns
// beside a plain one, a tilt and a Shift notch go the same way, and of a
// precise stream only the scrolls with no horizontal part turn.
func TestShiftWheelTurnsEachScrollOnItsOwn(t *testing.T) {
	t.Parallel()
	shift := Mods{Shift: true}
	p, got := wheelCatcher()
	defer p.Close()
	scrolls := func(evs []PointerEvent) []Point {
		var s []Point
		for _, ev := range evs {
			s = append(s, ev.ScrollBy())
		}
		return s
	}
	for _, c := range []struct {
		name string
		evs  []ggwd.ScrollEvent
		want []Point // ScrollBy of each event that arrives
	}{
		{"Shift let go between two notches", []ggwd.ScrollEvent{{Y: -1, Line: 100, Modifiers: shift}, {Y: -1, Line: 100}}, []Point{Pt(-100, 0), Pt(0, -100)}},
		{"a tilt and a Shift notch", []ggwd.ScrollEvent{{X: -1, Line: 100, Modifiers: shift}, {Y: -1, Line: 100, Modifiers: shift}}, []Point{Pt(-200, 0)}},
		{"a precise stream with a little sideways", []ggwd.ScrollEvent{{Y: -1.2, Line: ggwd.PreciseLine, Precise: true, Modifiers: shift}, {X: -0.05, Y: -1.2, Line: ggwd.PreciseLine, Precise: true, Modifiers: shift}}, []Point{Pt(-12.5, 0), Pt(0, -12)}},
	} {
		if evs := scrollsIn(p, got, c.evs...); !slices.Equal(scrolls(evs), c.want) {
			t.Errorf("%s in one frame: arrived as %v, want %v", c.name, scrolls(evs), c.want)
		}
	}
	// Across frames.
	a := scrollsIn(p, got, ggwd.ScrollEvent{Y: -1, Line: 100, Modifiers: shift})
	b := scrollsIn(p, got, ggwd.ScrollEvent{Y: -1, Line: 100})
	if !slices.Equal(append(scrolls(a), scrolls(b)...), []Point{Pt(-100, 0), Pt(0, -100)}) {
		t.Errorf("a Shift notch, then a plain one in the next frame, arrived as %v then %v", scrolls(a), scrolls(b))
	}
}

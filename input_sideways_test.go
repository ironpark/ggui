package ggui

import (
	"math"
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

	// Split 2-axis scroll preserves ScrollStep per axis when only one axis has a platform Line.
	mixed := scrollsIn(p, got,
		ggwd.ScrollEvent{Y: -1, Line: 100, Modifiers: shift},
		ggwd.ScrollEvent{Y: -1, Line: 0},
	)
	if len(mixed) != 2 || mixed[0].ScrollBy() != Pt(-100, 0) || !mixed[0].ScrollStep || mixed[1].ScrollBy() != Pt(0, -WheelLine) || mixed[1].ScrollStep {
		t.Errorf("mixed measured/unmeasured split arrived as %+v, want X=(-100,0) step=true and Y=(0,%v) step=false", mixed, float64(-WheelLine))
	}
}

// shiftNode is a custom node that keeps the scrolls that reach it.
type shiftNode struct{ got []ScrollEvent }

func (n *shiftNode) Layout(_ *Layout, c Constraints) Size { return c.Constrain(Sz(100, 100)) }
func (n *shiftNode) Paint(*Paint)                         {}

// A custom node's Handlers.Scroll sees a Shift+wheel turned, as every
// PointerHandler does, with Shift held.
func TestACustomNodeSeesShiftWheelTurned(t *testing.T) {
	t.Parallel()
	var node *shiftNode
	w := Custom(func(m *Mount) *shiftNode {
		n := &shiftNode{}
		node = n
		m.Handle(Handlers{Scroll: func(ev ScrollEvent) bool {
			n.got = append(n.got, ev)
			return true
		}})
		return n
	})
	p := NewProbe(w, Sz(100, 100))
	defer p.Close()
	p.Frame()
	shift := Mods{Shift: true}
	p.ScrollWith(Pt(50, 50), Pt(0, -1), shift)
	p.ScrollPixels(Pt(50, 50), Pt(0, -12), shift)
	got := node.got
	if len(got) != 2 {
		t.Fatalf("%d scrolls reached the node, want 2: %+v", len(got), got)
	}
	if ev := got[0]; ev.Delta != Pt(-WheelLine, 0) || ev.Scroll != Pt(-1, 0) || ev.Pixels || !ev.Mods.Shift {
		t.Errorf("Shift and a notch reached the node as %+v", ev)
	}
	if ev := got[1]; ev.Delta != Pt(-12, 0) || ev.Scroll != Pt(-12, 0) || !ev.Pixels || !ev.Mods.Shift {
		t.Errorf("Shift and 12 precise pixels reached the node as %+v", ev)
	}
}

// Whatever scroll the window gets, what reaches a handler holds its
// modifiers, moves along one axis an event, and adds up to the scroll,
// turned when Shift alone is held, it has no phase and no horizontal part.
func FuzzShiftWheel(f *testing.F) {
	f.Add(0.0, -1.0, false, false, uint8(1), uint8(0))
	f.Add(0.0, -1.0, true, false, uint8(1), uint8(0))
	f.Add(0.0, -1.2, false, true, uint8(1), uint8(0))
	f.Add(-0.5, -1.0, true, false, uint8(1), uint8(0))
	f.Add(0.0, 3.0, true, false, uint8(3), uint8(0))
	f.Add(0.0, -1.2, false, true, uint8(1), uint8(2))
	f.Add(0.0, 0.0, false, true, uint8(1), uint8(3))
	f.Add(0.0, -2.0, false, true, uint8(9), uint8(4))
	f.Fuzz(func(t *testing.T, x, y float64, measured, precise bool, modBits, phase uint8) {
		for _, v := range []float64{x, y} {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e300 {
				t.Skip()
			}
		}
		mods := Mods{Shift: modBits&1 != 0, Ctrl: modBits&2 != 0, Alt: modBits&4 != 0, Meta: modBits&8 != 0}
		ph := ScrollPhase(phase % 6)
		ev := ggwd.ScrollEvent{X: x, Y: y, Modifiers: mods, Phase: ph, Precise: precise}
		switch {
		case precise:
			ev.Line = ggwd.PreciseLine
		case measured:
			ev.Line = 100
		}
		want := Pt(x, y)
		if mods.Shift && !mods.Ctrl && !mods.Alt && !mods.Meta && ph == ScrollPhaseNone && x == 0 {
			want = Pt(y, 0)
		}
		p, got := wheelCatcher()
		defer p.Close()
		var notches, by, px Point
		for _, e := range scrollsIn(p, got, ev) {
			if e.Mods != mods {
				t.Fatalf("a scroll with %+v held arrived with %+v", mods, e.Mods)
			}
			if e.Scroll.X != 0 && e.Scroll.Y != 0 {
				t.Fatalf("a scroll arrived along both axes: %+v", e)
			}
			if e.ScrollPixels {
				px = px.Add(e.Scroll)
			} else {
				notches, by = notches.Add(e.Scroll), by.Add(e.ScrollBy())
			}
		}
		if precise {
			if wantPx := Pt(want.X*ggwd.PreciseLine, want.Y*ggwd.PreciseLine); px != wantPx || notches != (Point{}) {
				t.Fatalf("%+v arrived as %v pixels and %v notches, want %v pixels", ev, px, notches, wantPx)
			}
			return
		}
		line := float64(WheelLine)
		if measured {
			line = 100
		}
		if wantBy := Pt(want.X*line, want.Y*line); notches != want || by != wantBy || px != (Point{}) {
			t.Fatalf("%+v arrived as %v notches by %v and %v pixels, want %v by %v", ev, notches, by, px, want, wantBy)
		}
	})
}

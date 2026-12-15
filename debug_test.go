//go:build ggui_debug

package ggui

import (
	"bytes"
	"log"
	"math"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// A debug build reports a Bind getter that reads no signal, once per call
// site, and stays quiet about one that reads state.
func TestBindReportsAGetterThatReadsNoSignal(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	type item struct{ Link bool }
	it := item{}
	on := State(false)
	stale := func() Binding[bool] {
		return Bind(func(Read) bool { return it.Link }, func(_ UI, v bool) { it.Link = v })
	}
	live := Bind(func(r Read) bool { return r.Get(on) }, func(u UI, v bool) { u.Set(on, v) })
	for range 2 {
		b := stale()
		reactive.Get(b)
		reactive.Get(b)
	}
	reactive.Get(live)
	reactive.Get(Controlled(3, func(int) {})) // reads no signal on purpose
	if n := strings.Count(out.String(), "read no signal"); n != 1 {
		t.Fatalf("logged %d reports, want 1 for the one call site:\n%s", n, out.String())
	}
	if !strings.Contains(out.String(), "debug_test.go") {
		t.Errorf("the report does not name the call site:\n%s", out.String())
	}
}

// A debug build reports a signal read while widgets are built, once per
// place, and stays quiet about a read in Untrack, in Reactive, in a
// computation the builder makes, and outside every builder.
func TestBuildersReportASnapshotRead(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	count := State(1)
	label := Map(count, func(n int) string { return "n" })
	reactive.Get(count)
	p := ProbeBuilder(func() Widget {
		reactive.Peek(count)
		return column(
			Reactive(func() Widget { reactive.Get(count); return sized(0, 0) }),
			View(count, func(int) Widget { return labelled("x") }),
			Component(func(Build) Widget {
				for range 2 {
					reactive.Get(count) // reported once
				}
				return readsAtLayout(label)
			}),
		)
	}, Size{W: 100, H: 100})
	defer p.Close()
	p.Frame()
	if n := strings.Count(out.String(), "reads a signal while building"); n != 1 {
		t.Fatalf("logged %d reports, want 1:\n%s", n, out.String())
	}
	if !strings.Contains(out.String(), "debug_test.go") {
		t.Errorf("the report does not name the read:\n%s", out.String())
	}
}

func TestDebugReportsLayoutDepthLeakAndRecovers(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	var props property.Owner
	leaky := FromFuncs(
		func(c Constraints, _ Env) Size {
			_ = props.Layout() // missing defer EndLayout()
			return c.Constrain(Sz(10, 10))
		},
		func(*Canvas, Rect) {},
	)
	p := NewProbe(leaky, Sz(40, 40))
	defer p.Close()
	p.Frame()

	if !strings.Contains(out.String(), "layout depth changed") {
		t.Fatalf("expected layout depth leak diagnostic, got:\n%s", out.String())
	}
	// Layout depth must have been restored so a subsequent frame still runs cleanly.
	p.Frame()
}

func TestDebugReportsNaNLayoutAndPaint(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	nanWidget := FromFuncs(
		func(Constraints, Env) Size { return Sz(math.NaN(), 10) },
		func(dst *Canvas, _ Rect) {
			dst.Paint(sized(5, 5), Rct(Pt(math.NaN(), 0), Sz(5, 5)))
		},
	)
	p := NewProbe(nanWidget, Sz(40, 40))
	defer p.Close()
	p.Frame()

	if !strings.Contains(out.String(), "returned NaN size") {
		t.Fatalf("expected NaN size diagnostic, got:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "received NaN rect") {
		t.Fatalf("expected NaN paint rect diagnostic, got:\n%s", out.String())
	}
}

type noActorStepper struct{}

func (*noActorStepper) Describe() SemanticsNode {
	return SemanticsNode{Role: RoleSlider, Name: "NoActor", Actions: ActionIncrement | ActionFocus}
}

type silentActorStepper struct{}

func (*silentActorStepper) Describe() SemanticsNode {
	return SemanticsNode{Role: RoleSlider, Name: "SilentActor", Actions: ActionDecrement | ActionFocus}
}
func (*silentActorStepper) Act(SemanticsAction) bool { return false }

func TestDebugReportsUnhandledAdvertisedA11yActions(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	h1 := &noActorStepper{}
	h2 := &silentActorStepper{}
	w := FromFuncs(
		func(c Constraints, _ Env) Size { return c.Constrain(Sz(60, 40)) },
		func(dst *Canvas, r Rect) {
			dst.Describe(Rct(r.Origin, Sz(30, 20)), h1)
			dst.Describe(Rct(Pt(r.Origin.X, r.Origin.Y+20), Sz(30, 20)), h2)
		},
	)
	p := NewProbe(w, Sz(60, 40))
	defer p.Close()
	p.Frame()

	if !strings.Contains(out.String(), "does not implement ggui.Actor") || !strings.Contains(out.String(), "increment") {
		t.Fatalf("expected missing Actor diagnostic for increment, got:\n%s", out.String())
	}

	node, ok := p.Semantics().Find(RoleSlider, "SilentActor")
	if !ok {
		t.Fatal("SilentActor node not found")
	}
	p.PerformAction(node.ID, SemanticsAction{Kind: ActionDecrement})
	if !strings.Contains(out.String(), "did not handle it in Actor.Act") || !strings.Contains(out.String(), "decrement") {
		t.Fatalf("expected unhandled Actor.Act diagnostic for decrement, got:\n%s", out.String())
	}
}

type debugTypedNilBox struct {
	widgetseal.Impl
}

func (*debugTypedNilBox) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(10, 10)) }
func (*debugTypedNilBox) Paint(*Canvas, Rect)              {}

func TestDebugReportsTypedNilWidgetAndTreatsItAsVacant(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	show := State(false)
	v := View(show, func(on bool) *debugTypedNilBox {
		if !on {
			return nil
		}
		return &debugTypedNilBox{}
	})
	p := NewProbe(v, Sz(40, 40))
	defer p.Close()
	p.Frame()

	if !IsVacant(v) {
		t.Fatal("typed-nil View child was not treated as Vacant")
	}
	if !strings.Contains(out.String(), "returned a typed nil") {
		t.Fatalf("expected typed nil diagnostic, got:\n%s", out.String())
	}
}

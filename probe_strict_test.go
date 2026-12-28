package ggui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

type probeMeasureWidget struct {
	widgetseal.Impl
	natural  Size
	lastCons Constraints
}

func (w *probeMeasureWidget) Layout(c Constraints, _ Env) Size {
	w.lastCons = c
	return c.Constrain(w.natural)
}

func (w *probeMeasureWidget) Paint(*Canvas, Rect) {}

func TestProbeAppTightVsProbeWidgetLoose(t *testing.T) {
	t.Parallel()

	viewport := Sz(400, 300)
	natural := Sz(80, 30)

	// ProbeApp enforces Window-identical Tight root constraints.
	appWidget := &probeMeasureWidget{natural: natural}
	appProbe := ProbeApp(func() Widget { return appWidget }, viewport)
	gotApp := appProbe.Frame()
	if gotApp != viewport {
		t.Fatalf("ProbeApp Frame() size = %v, want %v (Tight)", gotApp, viewport)
	}
	wantTight := Tight(viewport)
	if appWidget.lastCons != wantTight {
		t.Fatalf("ProbeApp root constraints = %+v, want %+v", appWidget.lastCons, wantTight)
	}
	appProbe.AssertCleanClose(t)

	// ProbeWidget uses Loose root constraints, measuring natural size up to viewport.
	looseWidget := &probeMeasureWidget{natural: natural}
	widgetProbe := ProbeWidget(looseWidget, viewport)
	gotLoose := widgetProbe.Frame()
	if gotLoose != natural {
		t.Fatalf("ProbeWidget Frame() size = %v, want natural %v", gotLoose, natural)
	}
	wantLoose := Loose(viewport)
	if looseWidget.lastCons != wantLoose {
		t.Fatalf("ProbeWidget root constraints = %+v, want %+v", looseWidget.lastCons, wantLoose)
	}
	widgetProbe.AssertCleanClose(t)

	// ProbeWidget clamps natural sizes larger than the probe bounds.
	oversized := &probeMeasureWidget{natural: Sz(600, 500)}
	clampBounds := Sz(200, 120)
	clampProbe := ProbeWidget(oversized, clampBounds)
	gotClamped := clampProbe.Frame()
	if gotClamped != clampBounds {
		t.Fatalf("ProbeWidget clamped Frame() size = %v, want %v", gotClamped, clampBounds)
	}
	clampProbe.AssertCleanClose(t)
}

func TestProbeLiveComputationsAndAssertCleanClose(t *testing.T) {
	t.Parallel()

	n := State(1)
	effectRuns := 0
	watchVal := 0

	p := ProbeApp(func() Widget {
		reactive.Effect(func() Cleanup {
			_ = reactive.Get(n)
			effectRuns++
			return nil
		})
		reactive.Watch(n, func(v int) {
			watchVal = v
		})
		return Component(func(Build) Widget {
			reactive.Effect(func() Cleanup {
				_ = reactive.Get(n)
				return nil
			})
			return &probeMeasureWidget{natural: Sz(50, 20)}
		})
	}, Sz(200, 100))

	p.Frame()
	if effectRuns == 0 || watchVal != 1 {
		t.Fatalf("expected Effect and Watch to run on mount: effectRuns=%d watchVal=%d", effectRuns, watchVal)
	}
	if live := p.LiveComputations(); live <= 0 {
		t.Fatalf("LiveComputations() while mounted = %d, want > 0", live)
	}

	p.AssertCleanClose(t)
	if live := p.LiveComputations(); live != 0 {
		t.Fatalf("LiveComputations() after AssertCleanClose = %d, want 0", live)
	}

	// Double close stays at 0 without underflow.
	p.Close()
	if live := p.LiveComputations(); live != 0 {
		t.Fatalf("LiveComputations() after second Close = %d, want 0", live)
	}
}

type mockFatalPanic struct{ msg string }

type captureTB struct {
	testing.TB
}

func (c *captureTB) Helper() {}

func (c *captureTB) Fatalf(format string, args ...any) {
	panic(mockFatalPanic{msg: fmt.Sprintf(format, args...)})
}

func captureAssertCleanCloseFailure(t *testing.T, p *Probe) (failed bool, msg string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			if fp, ok := r.(mockFatalPanic); ok {
				failed = true
				msg = fp.msg
				return
			}
			panic(r)
		}
	}()
	p.AssertCleanClose(&captureTB{TB: t})
	return false, ""
}

func TestProbeAssertCleanCloseDetectsLeaksAndDiagnostics(t *testing.T) {
	t.Parallel()

	// 1. Leaked computation on the probe's runtime triggers AssertCleanClose failure.
	pLeak := ProbeApp(func() Widget {
		return &probeMeasureWidget{natural: Sz(40, 20)}
	}, Sz(100, 50))
	pLeak.Frame()
	disposeLeaked := pLeak.rt.Root(func() {})
	defer disposeLeaked()

	failed, msg := captureAssertCleanCloseFailure(t, pLeak)
	if !failed || !strings.Contains(msg, "leaked") {
		t.Fatalf("expected AssertCleanClose to fail on leaked computation, failed=%v msg=%q", failed, msg)
	}
	disposeLeaked()
	if live := pLeak.LiveComputations(); live != 0 {
		t.Fatalf("after disposing leaked root, LiveComputations() = %d, want 0", live)
	}

	// 2. Unexpected Diagnostic triggers AssertCleanClose failure.
	pDiag := ProbeApp(func() Widget {
		ReportDiagnostic(Diagnostic{Kind: "test-unexpected", Message: "boom"})
		return &probeMeasureWidget{natural: Sz(40, 20)}
	}, Sz(100, 50))
	pDiag.Frame()

	failed, msg = captureAssertCleanCloseFailure(t, pDiag)
	if !failed || !strings.Contains(msg, "test-unexpected") {
		t.Fatalf("expected AssertCleanClose to fail on unexpected diagnostic, failed=%v msg=%q", failed, msg)
	}

	// 3. Expected Diagnostic listed via ExpectDiagnostics passes AssertCleanClose.
	pExpected := ProbeApp(func() Widget {
		ReportDiagnostic(Diagnostic{Kind: "test-expected", Message: "expected warning"})
		return &probeMeasureWidget{natural: Sz(40, 20)}
	}, Sz(100, 50)).ExpectDiagnostics("test-expected")
	pExpected.Frame()
	pExpected.AssertCleanClose(t)
}

func TestAngleRoundTripPrecision(t *testing.T) {
	t.Parallel()

	const eps = 1e-12

	degCases := []float64{
		0, 15, 30, 45, 60, 90, 120, 180, 270, 360,
		-30, -45, -90, -180, -360, 720, 12.345678901234,
	}
	for _, d := range degCases {
		a := Deg(d)
		wantRad := d * math.Pi / 180
		if math.Abs(a.Radians()-wantRad) > eps {
			t.Errorf("Deg(%v).Radians() = %.17g, want %.17g", d, a.Radians(), wantRad)
		}
		if math.Abs(a.Degrees()-d) > eps {
			t.Errorf("Deg(%v).Degrees() = %.17g, want %.17g", d, a.Degrees(), d)
		}
		roundTrip := Rad(a.Radians()).Degrees()
		if math.Abs(roundTrip-d) > eps {
			t.Errorf("Rad(Deg(%v).Radians()).Degrees() = %.17g, want %.17g", d, roundTrip, d)
		}
	}

	radCases := []struct {
		rad     float64
		wantDeg float64
	}{
		{0, 0},
		{math.Pi / 6, 30},
		{math.Pi / 4, 45},
		{math.Pi / 3, 60},
		{math.Pi / 2, 90},
		{math.Pi, 180},
		{3 * math.Pi / 2, 270},
		{2 * math.Pi, 360},
		{-math.Pi / 2, -90},
		{-math.Pi, -180},
	}
	for _, tc := range radCases {
		a := Rad(tc.rad)
		if a.Radians() != tc.rad {
			t.Errorf("Rad(%v).Radians() = %.17g, want exact %.17g", tc.rad, a.Radians(), tc.rad)
		}
		if math.Abs(a.Degrees()-tc.wantDeg) > eps {
			t.Errorf("Rad(%v).Degrees() = %.17g, want %.17g", tc.rad, a.Degrees(), tc.wantDeg)
		}
		roundTrip := Deg(a.Degrees()).Radians()
		if math.Abs(roundTrip-tc.rad) > eps {
			t.Errorf("Deg(Rad(%v).Degrees()).Radians() = %.17g, want %.17g", tc.rad, roundTrip, tc.rad)
		}
	}
}

var movingBoxSlot = NewSlot[*Motion]("moving box")

// What an animation moves is painted again in a frame that a signal another
// widget paints from drives, as a window does it.
func TestProbePaintsWhatMovesBesideAPaintOnlyChange(t *testing.T) {
	t.Parallel()
	on, level := false, State(0)
	box := FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }, func(dst *Canvas, r Rect) {
		v := dst.Ease(Anchor{Rect: r}, movingBoxSlot, xutil.Pick(on, 1.0, 0.0), 200*time.Millisecond)
		dst.FillRect(r, color.NRGBA{R: uint8(255 * v), A: 255})
	})
	meter := Leaf(func(_ *Layout, c Constraints) Size { return c.Constrain(Sz(20, 20)) }, func(pc *Paint) {
		pc.Canvas().FillRect(pc.Rect(), color.NRGBA{G: uint8(pc.Get(level)), A: 255})
	})
	p := NewProbe(row(box, meter), Sz(100, 40)).Strict()
	defer p.Close()
	p.Advance(0)
	p.Frame()
	on = true
	p.Frame()
	for n := range 8 {
		reactive.Set(level, n+1)
		p.Advance(40 * time.Millisecond) // Strict panics where the box is stale
	}
	reactive.Set(level, 100)
	p.Frame()
	if len(p.lastDamage) == 0 {
		t.Error("with the box at rest, the meter's change still painted the whole frame")
	}
}

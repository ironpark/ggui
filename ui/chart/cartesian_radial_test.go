package chart

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui/theme"
)

func TestCartesianAndRadialAreDistinctTypes(t *testing.T) {
	t.Parallel()

	data := chartTestData()
	// Verify concrete return types at compile time.
	var (
		_ *CartesianChartWidget = Cartesian(KindLine, data, chartTestConfig)
		_ *CartesianChartWidget = Area(data, chartTestConfig)
		_ *CartesianChartWidget = Bar(data, chartTestConfig)
		_ *CartesianChartWidget = Line(data, chartTestConfig)

		_ *RadialChartWidget = Pie(data, chartTestConfig)
		_ *RadialChartWidget = Donut(data, chartTestConfig)
		_ *RadialChartWidget = Radar(data, chartTestConfig)
		_ *RadialChartWidget = Radial(data, chartTestConfig)
	)

	// Container returns the concrete mode-specific widget under the Chart interface.
	if _, ok := Container(KindBar, data, chartTestConfig).(*CartesianChartWidget); !ok {
		t.Fatal("Container(KindBar) did not return *CartesianChartWidget")
	}
	if _, ok := Container(KindPie, data, chartTestConfig).(*RadialChartWidget); !ok {
		t.Fatal("Container(KindPie) did not return *RadialChartWidget")
	}

	// Cartesian panics if given a polar kind.
	for _, polarKind := range []Kind{KindPie, KindRadar, KindRadial} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Cartesian(%v) did not panic on polar kind", polarKind)
				}
			}()
			Cartesian(polarKind, data, chartTestConfig)
		}()
	}

	// Radial-only setters must NOT exist on *CartesianChartWidget.
	cartesianType := reflect.TypeFor[*CartesianChartWidget]()
	for _, radialOnly := range []string{
		"StartAngle", "EndAngle", "SweepAngle", "Angles",
		"InnerRadius", "OuterRadius", "Donut",
		"Separators", "CenterText", "PolarGrid", "RadialGrid",
		"RadiusAxis", "RadialStacked", "ActiveRing", "RadialTrack",
		"InsideLabels", "TickPainter",
	} {
		if _, ok := cartesianType.MethodByName(radialOnly); ok {
			t.Errorf("*CartesianChartWidget unexpectedly exposes radial-only method %q", radialOnly)
		}
	}

	// Cartesian-only setters must NOT exist on *RadialChartWidget.
	radialType := reflect.TypeFor[*RadialChartWidget]()
	for _, cartesianOnly := range []string{
		"Curve", "Stack", "Stacked", "Horizontal",
		"Grid", "Axes", "XAxis", "YAxis",
		"Gradient", "TooltipCursor",
	} {
		if _, ok := radialType.MethodByName(cartesianOnly); ok {
			t.Errorf("*RadialChartWidget unexpectedly exposes cartesian-only method %q", cartesianOnly)
		}
	}

	// Verify cartesian convenience setters (XAxis, YAxis, Stacked) and Donut constructor.
	bar := Bar(data, chartTestConfig).XAxis(false).YAxis(true).Stacked(true)
	if bar.core.xAxis || !bar.core.yAxis || bar.core.stack != StackStacked {
		t.Fatalf("cartesian setters: xAxis=%v yAxis=%v stack=%v", bar.core.xAxis, bar.core.yAxis, bar.core.stack)
	}
	bar.Stacked(false)
	if bar.core.stack != StackUnstacked {
		t.Fatalf("Stacked(false) left stack=%v", bar.core.stack)
	}

	donut := Donut(data, chartTestConfig[:1])
	if donut.core.kind != KindPie || math.Abs(donut.core.inner-0.6) > 1e-9 || !donut.core.categoryColors {
		t.Fatalf("Donut defaults: kind=%v inner=%v categoryColors=%v", donut.core.kind, donut.core.inner, donut.core.categoryColors)
	}
	donut.Donut(0.45)
	if math.Abs(donut.core.inner-0.45) > 1e-9 {
		t.Fatalf("Donut(0.45) set inner=%v, want 0.45", donut.core.inner)
	}
}

func TestZeroBasedColorIndex(t *testing.T) {
	t.Parallel()

	th := theme.Default()
	env := th.Apply(ggui.Env{})

	// Explicit 0-based Series.ColorIndex (0 = Theme.Chart[0], 1 = Theme.Chart[1]).
	cfg := Config{
		{Key: "a", Label: "A", ColorIndex: 1},
		Series{Key: "b", Label: "B"}.WithColorIndex(0),
		{Key: "c", Label: "C", ColorIndex: 4},
		{Key: "d", Label: "D", ColorIndex: 5},  // wraps to 0
		{Key: "e", Label: "E", ColorIndex: -1}, // wraps cleanly to 4
	}
	c := Bar(chartTestData(), cfg)
	c.Layout(ggui.Loose(ggui.Sz(400, 240)), env)

	wantSeries := []int{1, 0, 4, 0, 4}
	for j, wantIdx := range wantSeries {
		got := c.core.seriesColor(j)
		want := th.Chart[wantIdx]
		if got != want {
			t.Errorf("series %d (ColorIndex=%d, UseColorIndex=%v): got %v, want Theme.Chart[%d]=%v", j, cfg[j].ColorIndex, cfg[j].UseColorIndex, got, wantIdx, want)
		}
	}

	// Unspecified ColorIndex (all 0, UseColorIndex=false) falls back to series order.
	auto := Bar(chartTestData(), Config{{Key: "a"}, {Key: "b"}, {Key: "c"}})
	auto.Layout(ggui.Loose(ggui.Sz(400, 240)), env)
	for j := range 3 {
		if got := auto.core.seriesColor(j); got != th.Chart[j] {
			t.Errorf("auto series %d: got %v, want Theme.Chart[%d]=%v", j, got, j, th.Chart[j])
		}
	}

	// Edge case (a): mixing unset and explicit Series.ColorIndex never forces
	// other unset series onto Chart[0]; unset series continue auto-cycling.
	mixed := Bar(chartTestData(), Config{
		{Key: "a"},
		{Key: "b", ColorIndex: 2},
		{Key: "c"},
		{Key: "d"},
	})
	mixed.Layout(ggui.Loose(ggui.Sz(400, 240)), env)
	wantMixed := []int{0, 2, 2, 3}
	for j, wantIdx := range wantMixed {
		if got := mixed.core.seriesColor(j); got != th.Chart[wantIdx] {
			t.Errorf("mixed series %d: got %v, want Theme.Chart[%d]=%v", j, got, wantIdx, th.Chart[wantIdx])
		}
	}

	// Edge case (b): pinning ALL series explicitly to Chart[0] via WithColorIndex(0)
	// or UseColorIndex: true resolves every series to Theme.Chart[0].
	allZero := Bar(chartTestData(), Config{
		Series{Key: "a"}.WithColorIndex(0),
		Series{Key: "b"}.WithColorIndex(0),
		{Key: "c", ColorIndex: 0, UseColorIndex: true},
	})
	allZero.Layout(ggui.Loose(ggui.Sz(400, 240)), env)
	for j := range 3 {
		if got := allZero.core.seriesColor(j); got != th.Chart[0] {
			t.Errorf("all-zero series %d: got %v, want Theme.Chart[0]=%v", j, got, th.Chart[0])
		}
	}

	// Datum.ColorIndex is also 0-based and wraps negative indices cleanly.
	datumData := []Datum{
		Datum{Label: "Zero", Values: map[string]float64{"a": 10}}.WithColorIndex(0),
		{Label: "One", ColorIndex: 1, Values: map[string]float64{"a": 20}},
		{Label: "Neg", ColorIndex: -1, Values: map[string]float64{"a": 30}},
	}
	dc := Bar(datumData, Config{{Key: "a", ColorIndex: 3}})
	dc.Layout(ggui.Loose(ggui.Sz(400, 240)), env)
	wantDatum := []int{0, 1, 4}
	for i, wantIdx := range wantDatum {
		if got := dc.core.pointColor(i, 0); got != th.Chart[wantIdx] {
			t.Errorf("datum %d (ColorIndex=%d, UseColorIndex=%v): got %v, want Theme.Chart[%d]=%v", i, datumData[i].ColorIndex, datumData[i].UseColorIndex, got, wantIdx, th.Chart[wantIdx])
		}
	}

	// Datum edge case (a): setting ColorIndex on one datum leaves unset datums
	// falling back to seriesColor (cartesian) or category index (pie/radial).
	mixedDatum := []Datum{
		{Label: "Unset0", Values: map[string]float64{"a": 10}},
		{Label: "Explicit2", ColorIndex: 2, Values: map[string]float64{"a": 20}},
		{Label: "Unset2", Values: map[string]float64{"a": 30}},
	}
	mixedBar := Bar(mixedDatum, Config{{Key: "a", ColorIndex: 3}})
	mixedBar.Layout(ggui.Loose(ggui.Sz(400, 240)), env)
	for i, wantIdx := range []int{3, 2, 3} {
		if got := mixedBar.core.pointColor(i, 0); got != th.Chart[wantIdx] {
			t.Errorf("mixed bar datum %d: got %v, want Theme.Chart[%d]=%v", i, got, wantIdx, th.Chart[wantIdx])
		}
	}
	mixedPie := Pie(mixedDatum, Config{{Key: "a"}})
	mixedPie.Layout(ggui.Loose(ggui.Sz(300, 300)), env)
	for i, wantIdx := range []int{0, 2, 2} {
		if got := mixedPie.core.pointColor(i, 0); got != th.Chart[wantIdx] {
			t.Errorf("mixed pie datum %d: got %v, want Theme.Chart[%d]=%v", i, got, wantIdx, th.Chart[wantIdx])
		}
	}

	// Datum edge case (b): pinning all datums explicitly to Chart[0] overrides
	// both seriesColor and categoryColors.
	allZeroDatum := []Datum{
		Datum{Label: "A", Values: map[string]float64{"a": 10}}.WithColorIndex(0),
		Datum{Label: "B", Values: map[string]float64{"a": 20}}.WithColorIndex(0),
	}
	zeroBar := Bar(allZeroDatum, Config{{Key: "a", ColorIndex: 3}})
	zeroBar.Layout(ggui.Loose(ggui.Sz(400, 240)), env)
	zeroPie := Pie(allZeroDatum, Config{{Key: "a"}})
	zeroPie.Layout(ggui.Loose(ggui.Sz(300, 300)), env)
	for i := range 2 {
		if got := zeroBar.core.pointColor(i, 0); got != th.Chart[0] {
			t.Errorf("all-zero bar datum %d: got %v, want Theme.Chart[0]=%v", i, got, th.Chart[0])
		}
		if got := zeroPie.core.pointColor(i, 0); got != th.Chart[0] {
			t.Errorf("all-zero pie datum %d: got %v, want Theme.Chart[0]=%v", i, got, th.Chart[0])
		}
	}

	// matrixEqual distinguishes unset ColorIndex: 0 from explicit WithColorIndex(0).
	unsetSlice := []Datum{{Label: "A", Values: map[string]float64{"a": 10}}}
	explicitZeroSlice := []Datum{Datum{Label: "A", Values: map[string]float64{"a": 10}}.WithColorIndex(0)}
	if matrixEqual(packMatrix(unsetSlice, Config{{Key: "a"}}), explicitZeroSlice, Config{{Key: "a"}}) {
		t.Error("matrixEqual treated unset Datum and WithColorIndex(0) Datum as equal")
	}
}

func TestAngleDegAndRadStartAngle(t *testing.T) {
	t.Parallel()

	data := []Datum{
		{Label: "First", Values: map[string]float64{"a": 1}},
		{Label: "Second", Values: map[string]float64{"a": 1}},
	}

	// StartAngle with Deg(90) and Rad(Pi/2) must produce identical full-circle hit testing.
	pieDeg := Pie(data, chartTestConfig[:1]).StartAngle(ggui.Deg(90)).Animation(0)
	pieRad := Pie(data, chartTestConfig[:1]).StartAngle(ggui.Rad(math.Pi / 2)).Animation(0)

	pieDeg.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(300, 300))
	pieRad.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(300, 300))

	if math.Abs(pieDeg.core.startAngle.Degrees()-90) > 1e-9 || math.Abs(pieDeg.core.endAngle.Degrees()-450) > 1e-9 {
		t.Fatalf("Deg(90) range = %v..%v, want 90..450", pieDeg.core.startAngle.Degrees(), pieDeg.core.endAngle.Degrees())
	}
	if math.Abs(pieRad.core.startAngle.Degrees()-90) > 1e-9 || math.Abs(pieRad.core.endAngle.Degrees()-450) > 1e-9 {
		t.Fatalf("Rad(Pi/2) range = %v..%v, want 90..450", pieRad.core.startAngle.Degrees(), pieRad.core.endAngle.Degrees())
	}

	// First half spans 90..270 (left half, e.g. 180°); second half spans 270..450 (right half, e.g. 0°).
	center, radius := pieDeg.core.polarBounds()
	leftPt := polarPoint(center, radius*.5, 180)
	rightPt := polarPoint(center, radius*.5, 0)
	if pieDeg.core.hitIndex(leftPt) != 0 || pieDeg.core.hitIndex(rightPt) != 1 {
		t.Fatalf("Deg(90) hit test: left=%d right=%d, want 0 and 1", pieDeg.core.hitIndex(leftPt), pieDeg.core.hitIndex(rightPt))
	}
	if pieRad.core.hitIndex(leftPt) != 0 || pieRad.core.hitIndex(rightPt) != 1 {
		t.Fatalf("Rad(Pi/2) hit test: left=%d right=%d, want 0 and 1", pieRad.core.hitIndex(leftPt), pieRad.core.hitIndex(rightPt))
	}

	// SweepAngle and EndAngle with ggui.Angle: range 90..270 splits into
	// slice 0 (90..180, midpoint 135°) and slice 1 (180..270, midpoint 225°);
	// right half (0°) lies outside the semicircle.
	upperLeft := polarPoint(center, radius*.5, 135)
	lowerLeft := polarPoint(center, radius*.5, 225)
	pieDeg.SweepAngle(ggui.Deg(180))
	if pieDeg.core.hitIndex(upperLeft) != 0 || pieDeg.core.hitIndex(lowerLeft) != 1 || pieDeg.core.hitIndex(rightPt) != -1 {
		t.Fatalf("SweepAngle(180) hit test: ul=%d ll=%d right=%d, want 0, 1, -1", pieDeg.core.hitIndex(upperLeft), pieDeg.core.hitIndex(lowerLeft), pieDeg.core.hitIndex(rightPt))
	}
	pieRad.EndAngle(ggui.Rad(3 * math.Pi / 2))
	if pieRad.core.hitIndex(upperLeft) != 0 || pieRad.core.hitIndex(lowerLeft) != 1 || pieRad.core.hitIndex(rightPt) != -1 {
		t.Fatalf("EndAngle(3Pi/2) hit test: ul=%d ll=%d right=%d, want 0, 1, -1", pieRad.core.hitIndex(upperLeft), pieRad.core.hitIndex(lowerLeft), pieRad.core.hitIndex(rightPt))
	}

	// Non-finite angles are ignored without corrupting the current range.
	pieDeg.StartAngle(ggui.Deg(math.NaN())).EndAngle(ggui.Rad(math.Inf(1))).SweepAngle(ggui.Deg(math.Inf(-1)))
	if math.Abs(pieDeg.core.startAngle.Degrees()-90) > 1e-9 || math.Abs(pieDeg.core.endAngle.Degrees()-270) > 1e-9 {
		t.Fatalf("non-finite angle mutated range to %v..%v", pieDeg.core.startAngle.Degrees(), pieDeg.core.endAngle.Degrees())
	}
}

func TestBindDataReactiveWithoutRebuildOrReplay(t *testing.T) {
	t.Parallel()

	initial := []Datum{
		{Label: "Jan", Values: map[string]float64{"a": 10}},
		{Label: "Feb", Values: map[string]float64{"a": 20}},
	}
	updated := []Datum{
		{Label: "Mar", Values: map[string]float64{"a": 50}},
	}

	t.Run("cartesian", func(t *testing.T) {
		t.Parallel()
		src := ggui.State(initial)
		builds := 0
		var c *CartesianChartWidget
		p := ggui.ProbeBuilder(func() ggui.Widget {
			builds++
			c = Line(nil, chartTestConfig[:1]).BindData(src).DefaultTooltipIndex(1)
			return c
		}, ggui.Sz(400, 240))
		defer p.Close()

		p.Frame()
		p.Advance(2 * time.Second)
		p.Frame()
		if builds != 1 {
			t.Fatalf("initial builds = %d, want 1", builds)
		}
		if c.core.progress() != 1 || c.core.started.IsZero() {
			t.Fatal("entrance animation did not settle")
		}
		if got := c.Describe().Value; got != "Feb, Desktop: 20" {
			t.Fatalf("initial Describe().Value = %q, want %q", got, "Feb, Desktop: 20")
		}
		startedBefore := c.core.started

		// Update bound data: chart updates reactively with zero rebuilds and no animation replay.
		reactive.Set(src, updated)
		p.Frame()
		if builds != 1 {
			t.Fatalf("BindData update triggered rebuild: builds = %d, want 1", builds)
		}
		if c.core.started != startedBefore || c.core.progress() != 1 {
			t.Fatal("BindData update replayed entrance animation")
		}
		if c.core.geometry.hi < 50 {
			t.Fatalf("geometry did not update for bound data: hi=%v", c.core.geometry.hi)
		}
		// Out-of-bounds active index (1) was clamped to -1 when data shrank to 1 datum.
		if c.core.active != -1 {
			t.Fatalf("active index %d not cleared when bound data shrank", c.core.active)
		}
		c.Act(ggui.SemanticsAction{Kind: ggui.ActionIncrement})
		if got := c.Describe().Value; got != "Mar, Desktop: 50" {
			t.Fatalf("updated Describe().Value = %q, want %q", got, "Mar, Desktop: 50")
		}

		// Calling literal Data(...) detaches the bound source (last-assignment-wins).
		c.Data([]Datum{{Label: "Static", Values: map[string]float64{"a": 7}}})
		reactive.Set(src, initial)
		p.Frame()
		if c.core.dataLen() != 1 || c.core.labelAt(0) != "Static" {
			t.Fatalf("literal Data did not detach BindData source: len=%d label=%q", c.core.dataLen(), c.core.labelAt(0))
		}
	})

	t.Run("radial", func(t *testing.T) {
		t.Parallel()
		src := ggui.State(initial)
		builds := 0
		var pie *RadialChartWidget
		p := ggui.ProbeBuilder(func() ggui.Widget {
			builds++
			pie = Pie(nil, chartTestConfig[:1]).BindData(src).Animation(0).DefaultTooltipIndex(0)
			return pie
		}, ggui.Sz(300, 300))
		defer p.Close()

		p.Frame()
		if got := pie.Describe().Value; got != "Jan, Desktop: 10" {
			t.Fatalf("initial pie Describe().Value = %q, want %q", got, "Jan, Desktop: 10")
		}
		reactive.Set(src, updated)
		p.Frame()
		if builds != 1 {
			t.Fatalf("radial BindData update triggered rebuild: builds = %d", builds)
		}
		if got := pie.Describe().Value; got != "Mar, Desktop: 50" {
			t.Fatalf("updated pie Describe().Value = %q, want %q", got, "Mar, Desktop: 50")
		}
	})
}

func TestBindDataPanicsOnNilAndTypedNil(t *testing.T) {
	t.Parallel()

	var typedNil *ggui.StateValue[[]Datum]

	checkPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}

	checkPanic("Cartesian.BindData(nil)", func() {
		Line(nil, chartTestConfig).BindData(nil)
	})
	checkPanic("Cartesian.BindData(typed-nil)", func() {
		Line(nil, chartTestConfig).BindData(typedNil)
	})
	checkPanic("Radial.BindData(nil)", func() {
		Pie(nil, chartTestConfig).BindData(nil)
	})
	checkPanic("Radial.BindData(typed-nil)", func() {
		Pie(nil, chartTestConfig).BindData(typedNil)
	})
}

func TestRadialStackedHitTestsByBandAndGuardsZeroRadius(t *testing.T) {
	t.Parallel()

	data := []Datum{
		{Label: "Inner", Values: map[string]float64{"a": 90, "b": 10}},
		{Label: "Middle", Values: map[string]float64{"a": 5, "b": 5}},
		{Label: "Outer", Values: map[string]float64{"a": 5, "b": 95}},
	}
	cfg := Config{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}}

	for _, stacked := range []bool{false, true} {
		rad := Radial(data, cfg).RadialStacked(stacked).InnerRadius(0.25).Animation(0)
		rad.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(400, 400))
		frame := rad.core.polarFrame()
		band := (frame.radius - frame.inner) / float64(len(data))

		// Inside the hole must return -1.
		if got := rad.core.hitIndex(frame.center); got != -1 {
			t.Errorf("stacked=%v center hitIndex = %d, want -1", stacked, got)
		}

		// Every angle within band i must hit category i (NOT pie-slice angle).
		for i := range len(data) {
			r := frame.inner + (float64(i)+0.5)*band
			for _, deg := range []float64{0, 45, 135, 225, 315} {
				pt := polarPoint(frame.center, r, deg)
				if got := rad.core.hitIndex(pt); got != i {
					t.Errorf("stacked=%v band=%d angle=%.0f hitIndex = %d, want %d", stacked, i, deg, got, i)
				}
			}
		}

		// Zero outer radius (frame.radius == 0, e.g. collapsed plot or zero outer)
		// must return -1 without 0/0 NaN.
		zeroOuter := Radial(data, cfg).RadialStacked(stacked).Animation(0)
		zeroOuter.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(200, 200))
		zeroOuter.core.outer = 0
		if got := zeroOuter.core.hitIndex(ggui.Pt(100, 100)); got != -1 {
			t.Errorf("stacked=%v frame.radius==0 hitIndex = %d, want -1", stacked, got)
		}
		collapsed := Radial(data, cfg).RadialStacked(stacked).Animation(0)
		collapsed.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(200, 0))
		if got := collapsed.core.polarHitIndex(ggui.Pt(100, 0)); got != -1 {
			t.Errorf("stacked=%v collapsed plot polarHitIndex = %d, want -1", stacked, got)
		}

		// Zero radial span (frame.radius - frame.inner == 0) must return -1.
		zeroSpan := Radial(data, cfg).RadialStacked(stacked).Animation(0)
		zeroSpan.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(200, 200))
		zeroSpan.core.inner = 1
		f := zeroSpan.core.polarFrame()
		if got := zeroSpan.core.hitIndex(polarPoint(f.center, f.radius, 90)); got != -1 {
			t.Errorf("stacked=%v zero span hitIndex = %d, want -1", stacked, got)
		}
	}

	// Pie and Radar with frame.radius == 0 must also return -1.
	for _, w := range []*RadialChartWidget{
		Pie(data, cfg[:1]).Animation(0),
		Radar(data, cfg[:1]).Animation(0),
	} {
		w.core.plot = ggui.Rct(ggui.Point{}, ggui.Sz(200, 200))
		w.core.outer = 0
		if got := w.core.hitIndex(ggui.Pt(100, 100)); got != -1 {
			t.Errorf("kind=%v frame.radius==0 hitIndex = %d, want -1", w.core.kind, got)
		}
	}
}

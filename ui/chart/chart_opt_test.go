package chart

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// TestM4TreeEquivalenceHomun proves bit-exact equivalence between the 4-wide
// flat Min-Max M4 segment tree and brute-force columnExtrema / chartSamplesInto
// across arbitrary lengths, bucket widths, gap patterns, duplicate extrema,
// non-monotonic X (gap resets), and special floats.
func TestM4TreeEquivalenceHomun(t *testing.T) {
	t.Parallel()

	nGen := gen.IntRangeEdges(0, 600, 0, 1, 7, 8, 9, 15, 16, 31, 32, 33, 127, 128, 129, 512)
	widthGen := gen.IntRangeEdges(1, 32, 1, 2, 4, 8, 16, 32)
	modeGen := gen.OneOf("monotonic", "gap_zero_x", "constant_y", "non_monotonic", "special_floats")

	homun.Check(t, func(t *homun.T) {
		n := t.Draw("n", nGen)
		width := t.Draw("width", widthGen)
		mode := t.Draw("mode", modeGen)
		gapProb := t.Draw("gapProb", gen.OneOf(0.0, 0.05, 0.35, 0.95))

		points := make([]ggui.Point, n)
		valid := make([]bool, n)
		for i := range n {
			isGap := gapProb > 0 && t.Draw("gap", gen.BoolP(gapProb))
			valid[i] = !isGap

			var x float64
			if n > 1 {
				x = float64(i) / float64(n-1)
			} else {
				x = 0.5
			}
			var y float64
			switch mode {
			case "monotonic":
				y = float64(t.Draw("y", gen.IntRange(-20, 20))) / 10.0
			case "gap_zero_x":
				if isGap {
					x = 0
					y = 0
				} else {
					y = float64(t.Draw("y", gen.IntRange(-20, 20))) / 10.0
				}
			case "constant_y":
				y = 0.5
			case "non_monotonic":
				x = float64(t.Draw("bx", gen.IntRange(0, width))) / float64(width)
				y = float64(t.Draw("y", gen.IntRange(-10, 10)))
			case "special_floats":
				y = t.Draw("y", gen.OneOf(0.0, 1.0, -1.0, math.NaN(), math.Inf(1), math.Inf(-1)))
				if t.Draw("weirdX", gen.Chance(1, 10)) {
					x = t.Draw("wx", gen.OneOf(0.0, 0.5, 1.0, 1e15, -0.25))
				}
			}
			points[i] = ggui.Pt(x, y)
		}

		t.CoverOneOf("mode", 10, mode, "monotonic", "gap_zero_x", "constant_y", "non_monotonic", "special_floats")
		t.CoverBool("downsampled", 30, 5, n > width*4)

		var tree m4Tree
		tree.build(points, valid)
		got := tree.samplesInto(nil, points, valid, width)
		want := chartSamplesInto(nil, points, valid, width)
		if !slices.Equal(got, want) {
			t.Fatalf("m4Tree mismatch (n=%d width=%d mode=%s):\ngot  = %v\nwant = %v", n, width, mode, got, want)
		}

		// Querying a second width on the same tree must also match exactly.
		width2 := max(1, width/2)
		got2 := tree.samplesInto(got[:0], points, valid, width2)
		want2 := chartSamplesInto(nil, points, valid, width2)
		if !slices.Equal(got2, want2) {
			t.Fatalf("m4Tree resize mismatch (n=%d width2=%d mode=%s):\ngot  = %v\nwant = %v", n, width2, mode, got2, want2)
		}
	}, homun.WithChecks(300), homun.WithStrictCoverage())
}

func TestM4TreeWarmResizeZeroAllocs(t *testing.T) {
	n := 10_000
	points := make([]ggui.Point, n)
	valid := make([]bool, n)
	for i := range n {
		points[i] = ggui.Pt(float64(i)/float64(n-1), math.Sin(float64(i)*0.1))
		valid[i] = i%97 != 0
	}
	var tree m4Tree
	tree.build(points, valid)
	dst := make([]int, 0, 800*4+2)
	dst = tree.samplesInto(dst, points, valid, 600)
	dst = tree.samplesInto(dst, points, valid, 604)

	w := 600
	if allocs := testing.AllocsPerRun(50, func() {
		if w == 600 {
			w = 604
		} else {
			w = 600
		}
		dst = tree.samplesInto(dst[:0], points, valid, w)
	}); allocs != 0 {
		t.Fatalf("warm m4Tree.samplesInto allocated %v times, want 0", allocs)
	}
}

// TestPieSliceAtCDFEquivalenceHomun proves exact equivalence between the
// O(log N) precomputed prefix-sum CDF binary search and brute-force scan
// across all edge cases including exact slice boundaries, zero/negative/NaN
// entries, and out-of-range fractions.
func TestPieSliceAtCDFEquivalenceHomun(t *testing.T) {
	t.Parallel()

	bruteSliceAt := func(data []Datum, key string, f float64) int {
		total := 0.
		for _, d := range data {
			if v, ok := d.Values[key]; ok && finite(v) && v > 0 {
				total += v
			}
		}
		target := f * total
		sum := 0.
		for i, d := range data {
			v, ok := d.Values[key]
			if !ok || !finite(v) || v <= 0 {
				continue
			}
			sum += v
			if target < sum {
				return i
			}
		}
		return -1
	}

	homun.Check(t, func(t *homun.T) {
		n := t.Draw("n", gen.IntRangeEdges(0, 64, 0, 1, 2, 16, 64))
		data := make([]Datum, n)
		var prefixes []float64
		total := 0.
		for i := range n {
			kind := t.Draw("valKind", gen.OneOf("pos", "zero", "neg", "missing", "nan", "tiny"))
			vals := map[string]float64{}
			switch kind {
			case "pos":
				v := float64(t.Draw("v", gen.IntRange(1, 100)))
				vals["a"] = v
				total += v
				prefixes = append(prefixes, total)
			case "zero":
				vals["a"] = 0
			case "neg":
				vals["a"] = -float64(t.Draw("nv", gen.IntRange(1, 50)))
			case "missing":
			case "nan":
				vals["a"] = math.NaN()
			case "tiny":
				v := 1e-18
				vals["a"] = v
				total += v
				prefixes = append(prefixes, total)
			}
			data[i] = Datum{Label: fmt.Sprintf("D%d", i), Values: vals}
		}

		c := Pie(data, Config{{Key: "a", Label: "A"}})
		if gotTotal := c.core.positiveTotal(0); gotTotal != total {
			t.Fatalf("positiveTotal = %v, want %v", gotTotal, total)
		}

		// Test standard fractions, exact boundaries, midpoints, out-of-range, and NaN.
		probes := []float64{-0.1, 0, 0.25, 0.5, 0.75, 1.0, 1.1, math.NaN()}
		if total > 0 {
			for _, p := range prefixes {
				f := p / total
				probes = append(probes, f, math.Nextafter(f, 0), math.Nextafter(f, 2))
			}
		}
		for _, f := range probes {
			got := c.core.sliceAt(f)
			want := bruteSliceAt(data, "a", f)
			if got != want {
				t.Fatalf("sliceAt(%g) = %d, want %d (n=%d total=%g)", f, got, want, n, total)
			}
		}

		t.CoverBool("has_positive", 40, 2, total > 0)
	}, homun.WithChecks(200), homun.WithStrictCoverage())
}

func TestPieSliceAtWarmZeroAllocs(t *testing.T) {
	data := make([]Datum, 2000)
	for i := range data {
		data[i] = Datum{Values: map[string]float64{"a": float64(i%10 + 1)}}
	}
	c := Pie(data, Config{{Key: "a"}})
	// Warm CDF build once.
	if got := c.core.sliceAt(0.5); got < 0 {
		t.Fatalf("unexpected miss: %d", got)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		if c.core.sliceAt(0.37) < 0 {
			t.Fatal("miss")
		}
	}); allocs != 0 {
		t.Fatalf("warm sliceAt allocated %v times, want 0", allocs)
	}
}

// TestChartNumberEquivalenceHomun verifies our zero-parse chartNumber matches
// the original FormatFloat -> ParseFloat -> fmt.Sprintf("%g") implementation
// bit-for-bit across normal, subnormal, boundary-exponent, and special floats.
func TestChartNumberEquivalenceHomun(t *testing.T) {
	t.Parallel()

	refChartNumber := func(v float64) string {
		if v == 0 {
			return "0"
		}
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			if r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 12, 64), 64); err == nil {
				v = r
			}
		}
		return fmt.Sprintf("%g", v)
	}

	// Deterministic edge table first.
	edges := []float64{
		0, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1),
		math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64,
		1e-320, 1e-308, 1e-307, 1e-10, 1e-5, 9.99999999999e-5, 1e-4, 0.0001,
		0.1 + 0.2, 3 * 0.1, 0.07500000000000001, 1, -1, 10, 99999.9999999,
		100000, 999999, 999999.5, 999999.9999999, 1000000, 1234567, -1234567,
		1e12, 1e308, math.MaxFloat64, -math.MaxFloat64,
	}
	for _, v := range edges {
		if got, want := chartNumber(v), refChartNumber(v); got != want {
			t.Fatalf("edge chartNumber(%v) = %q, want %q", v, got, want)
		}
	}

	homun.Check(t, func(t *homun.T) {
		var v float64
		kind := t.Draw("kind", gen.OneOf("float", "decimal", "boundary"))
		switch kind {
		case "float":
			v = t.Draw("f", gen.Float64(gen.WithSpecialFloats()))
		case "decimal":
			mant := t.Draw("mant", gen.IntRange(-999999999, 999999999))
			exp := t.Draw("exp", gen.IntRange(-12, 12))
			v = float64(mant) * math.Pow10(exp)
		case "boundary":
			exp := t.Draw("bexp", gen.OneOf(-6, -5, -4, -3, 4, 5, 6, 7))
			mant := t.Draw("bmant", gen.FloatRange(-10.0, 10.0))
			v = mant * math.Pow10(exp)
		}
		got := chartNumber(v)
		want := refChartNumber(v)
		if got != want {
			t.Fatalf("chartNumber(%v / %g) = %q, want %q", v, v, got, want)
		}
		t.CoverOneOf("kind", 15, kind, "float", "decimal", "boundary")
	}, homun.WithChecks(500), homun.WithStrictCoverage())
}

// TestChartMatrixFidelityAndIngestAllocs verifies SoA packing preserves every
// Datum attribute (values, NaN/Inf, extra non-config keys, Color/Icon/ColorIndex,
// caller mutation isolation) while eliminating per-datum map allocations.
func TestChartMatrixFidelityAndIngestAllocs(t *testing.T) {
	t.Parallel()

	red := color.RGBA{R: 255, A: 255}
	cfg := Config{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}}
	src := []Datum{
		{
			Label:  "Jan",
			Color:  red,
			Icon:   icons.Check,
			Values: map[string]float64{"a": 10, "b": math.NaN(), "meta": 42},
		},
		Datum{
			Label:  "Feb",
			Values: map[string]float64{"a": math.Inf(1), "b": -5},
		}.WithColorIndex(0),
		{
			Label:  "Mar",
			Values: map[string]float64{"b": 7},
		},
	}

	var gotSelected Datum
	c := Line(src, cfg).Animation(0).OnSelect(func(_ int, d Datum) { gotSelected = d })

	// Mutating caller's input after Data() must not affect the packed matrix.
	src[0].Values["a"] = 999
	src[0].Values["meta"] = -1
	src[0].Label = "MUTATED"

	if v, ok := c.core.value(0, 0); !ok || v != 10 {
		t.Fatalf("value(0,0) = (%v,%v), want (10,true)", v, ok)
	}
	if _, ok := c.core.value(0, 1); ok {
		t.Fatal("NaN value reported valid")
	}
	if _, ok := c.core.value(1, 0); ok {
		t.Fatal("+Inf value reported valid")
	}
	if v, ok := c.core.value(1, 1); !ok || v != -5 {
		t.Fatalf("value(1,1) = (%v,%v), want (-5,true)", v, ok)
	}
	if _, ok := c.core.value(2, 0); ok {
		t.Fatal("missing value reported valid")
	}

	// OnSelect receives reconstructed Datum including extra keys, NaN, Color, Icon.
	c.core.active = 0
	c.core.selectActive()
	if gotSelected.Label != "Jan" || gotSelected.Color != red || gotSelected.Icon != icons.Check {
		t.Fatalf("reconstructed datum metadata mismatch: %+v", gotSelected)
	}
	if gotSelected.Values["a"] != 10 || !math.IsNaN(gotSelected.Values["b"]) || gotSelected.Values["meta"] != 42 {
		t.Fatalf("reconstructed datum values mismatch: %+v", gotSelected.Values)
	}

	// matrixEqual detects extra-key changes and NaN-vs-missing distinctions.
	clean := []Datum{
		{Label: "Jan", Color: red, Icon: icons.Check, Values: map[string]float64{"a": 10, "b": math.NaN(), "meta": 42}},
		Datum{Label: "Feb", Values: map[string]float64{"a": math.Inf(1), "b": -5}}.WithColorIndex(0),
		{Label: "Mar", Values: map[string]float64{"b": 7}},
	}
	if !matrixEqual(c.core.mat, clean, cfg) {
		t.Fatal("matrixEqual returned false for identical data")
	}
	clean[0].Values["meta"] = 99
	if matrixEqual(c.core.mat, clean, cfg) {
		t.Fatal("matrixEqual missed extra-key change")
	}
	clean[0].Values["meta"] = 42
	delete(clean[0].Values, "b")
	if matrixEqual(c.core.mat, clean, cfg) {
		t.Fatal("matrixEqual failed to distinguish NaN from missing key")
	}
}

func TestChartSetDataAllocsBounded(t *testing.T) {
	const n = 5000
	cfg := Config{{Key: "a"}, {Key: "b"}}
	data := make([]Datum, n)
	for i := range n {
		data[i] = Datum{
			Label:  fmt.Sprintf("L%d", i),
			Values: map[string]float64{"a": float64(i), "b": float64(n - i)},
		}
	}
	c := Line(nil, cfg)
	allocs := testing.AllocsPerRun(10, func() {
		c.Data(data)
	})
	// Previously cloneData allocated N+1 (>5000) objects; SoA packs into <= 6 flat buffers.
	if allocs > 10 {
		t.Fatalf("Data(%d) allocated %v objects, want <= 10 (SoA flat packing)", n, allocs)
	}
}

// TestTextCacheTwoGenerationSurvivesTooltipScrub verifies that scrubbing through
// >1000 unique tooltip strings never evicts warm static axis/legend labels and
// keeps total resident textCache entries strictly bounded at <= 512.
func TestTextCacheTwoGenerationSurvivesTooltipScrub(t *testing.T) {
	t.Parallel()
	c := Line(chartTestData(), chartTestConfig)
	env := theme.Default().Apply(ggui.Env{})
	c.Layout(ggui.Tight(ggui.Sz(400, 240)), env)

	fg := theme.Of(c.core.env).Fg
	muted := theme.Of(c.core.env).MutedFg
	axisJan := c.core.measuredText("Jan", 12, muted)
	axisFeb := c.core.measuredText("Feb", 12, muted)
	legendA := c.core.measuredText("Desktop", 12, fg)

	for i := range 1200 {
		// Ephemeral tooltip value every frame.
		_ = c.core.measuredFace(fmt.Sprintf("val-%d", i), 12, fg, chartMono)
		// Static labels repainted periodically (every frame during scrub).
		if i%32 == 0 {
			if c.core.measuredText("Jan", 12, muted) != axisJan ||
				c.core.measuredText("Feb", 12, muted) != axisFeb ||
				c.core.measuredText("Desktop", 12, fg) != legendA {
				t.Fatalf("static label evicted at scrub iteration %d", i)
			}
		}
		if total := len(c.core.textCache) + len(c.core.textCachePrev); total > chartTextGenCap*2 {
			t.Fatalf("textCache exceeded bound: %d > %d", total, chartTextGenCap*2)
		}
	}
	if c.core.measuredText("Jan", 12, muted) != axisJan ||
		c.core.measuredText("Feb", 12, muted) != axisFeb ||
		c.core.measuredText("Desktop", 12, fg) != legendA {
		t.Fatal("static labels did not survive tooltip scrub")
	}
}

func BenchmarkM4TreeQuery100K(b *testing.B) {
	const n = 100_000
	points := make([]ggui.Point, n)
	valid := make([]bool, n)
	for i := range n {
		points[i] = ggui.Pt(float64(i)/float64(n-1), math.Sin(float64(i)*0.01))
		valid[i] = true
	}
	var tree m4Tree
	tree.build(points, valid)
	dst := make([]int, 0, 800*4+2)
	w := 600
	b.ReportAllocs()
	for b.Loop() {
		if w == 600 {
			w = 604
		} else {
			w = 600
		}
		dst = tree.samplesInto(dst[:0], points, valid, w)
	}
}

func BenchmarkBruteSamples100K(b *testing.B) {
	const n = 100_000
	points := make([]ggui.Point, n)
	valid := make([]bool, n)
	for i := range n {
		points[i] = ggui.Pt(float64(i)/float64(n-1), math.Sin(float64(i)*0.01))
		valid[i] = true
	}
	dst := make([]int, 0, 800*4+2)
	w := 600
	b.ReportAllocs()
	for b.Loop() {
		if w == 600 {
			w = 604
		} else {
			w = 600
		}
		dst = chartSamplesInto(dst[:0], points, valid, w)
	}
}

func BenchmarkChartSetData10K(b *testing.B) {
	const n = 10_000
	cfg := Config{{Key: "a"}, {Key: "b"}}
	data := make([]Datum, n)
	for i := range n {
		data[i] = Datum{
			Label:  fmt.Sprintf("C%d", i),
			Values: map[string]float64{"a": float64(i), "b": float64(n - i)},
		}
	}
	c := Line(nil, cfg)
	b.ReportAllocs()
	for b.Loop() {
		c.Data(data)
	}
}

func BenchmarkPieSliceAt10K(b *testing.B) {
	const n = 10_000
	data := make([]Datum, n)
	for i := range n {
		data[i] = Datum{Values: map[string]float64{"a": float64(i%50 + 1)}}
	}
	c := Pie(data, Config{{Key: "a"}})
	_ = c.core.sliceAt(0.5)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f := float64(i%1000) / 1000.0
		i++
		if c.core.sliceAt(f) < 0 {
			b.Fatal("miss")
		}
	}
}

func BenchmarkChartNumber(b *testing.B) {
	vals := []float64{0, 0.07500000000000001, 0.30000000000000004, 12.5, 1234567, -0.225, 7.5e-10}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		_ = chartNumber(vals[i%len(vals)])
		i++
	}
}

package layout

import (
	"math"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func assertSatisfiesEffectiveBounds(t *homun.T, label string, s Size, c Constraints) {
	t.Helper()
	if !isFinite(s.W) || !isFinite(s.H) || s.W < 0 || s.H < 0 {
		t.Fatalf("%s returned non-finite/negative size: %+v (c=%+v)", label, s, c)
	}
	minW := sanitizeNonNegFinite(c.MinW)
	maxW := sanitizeMax(c.MaxW)
	minH := sanitizeNonNegFinite(c.MinH)
	maxH := sanitizeMax(c.MaxH)
	if s.W+1e-6 < minW || s.H+1e-6 < minH {
		t.Fatalf("%s size %+v below effective min (%v, %v) (c=%+v)", label, s, minW, minH, c)
	}
	if !math.IsInf(maxW, 1) {
		if minW <= maxW && s.W-1e-6 > maxW {
			t.Fatalf("%s W %v exceeds effective MaxW %v (c=%+v)", label, s.W, maxW, c)
		}
		if minW > maxW && math.Abs(s.W-minW) > 1e-6 {
			t.Fatalf("%s W %v did not honor conflicting MinW %v > MaxW %v (c=%+v)", label, s.W, minW, maxW, c)
		}
	}
	if !math.IsInf(maxH, 1) {
		if minH <= maxH && s.H-1e-6 > maxH {
			t.Fatalf("%s H %v exceeds effective MaxH %v (c=%+v)", label, s.H, maxH, c)
		}
		if minH > maxH && math.Abs(s.H-minH) > 1e-6 {
			t.Fatalf("%s H %v did not honor conflicting MinH %v > MaxH %v (c=%+v)", label, s.H, minH, maxH, c)
		}
	}
}

func assertBoxInvariants(t *homun.T, label string, br BoxResult, c Constraints, inset EdgeInsets, limits Limits) {
	t.Helper()
	assertSatisfiesEffectiveBounds(t, label+" slot", br.Size, c)
	if !isFinite(br.RenderSize.W) || !isFinite(br.RenderSize.H) || br.RenderSize.W < 0 || br.RenderSize.H < 0 {
		t.Fatalf("%s non-finite/negative RenderSize: %+v (c=%+v, inset=%+v, limits=%+v)", label, br.RenderSize, c, inset, limits)
	}
	if !isFinite(br.Child.Origin.X) || !isFinite(br.Child.Origin.Y) || br.Child.Origin.X < 0 || br.Child.Origin.Y < 0 {
		t.Fatalf("%s invalid Child.Origin: %+v (inset=%+v)", label, br.Child.Origin, inset)
	}
	if !isFinite(br.Child.Size.W) || !isFinite(br.Child.Size.H) || br.Child.Size.W < 0 || br.Child.Size.H < 0 {
		t.Fatalf("%s invalid Child.Size: %+v", label, br.Child.Size)
	}
	if limits.Width.IsSet() && limits.Width.Value() == 0 && limits.MinW.IsAuto() && br.RenderSize.W != 0 {
		t.Fatalf("%s Px(0) Width not preserved: RenderSize=%+v", label, br.RenderSize)
	}
	if limits.Height.IsSet() && limits.Height.Value() == 0 && limits.MinH.IsAuto() && br.RenderSize.H != 0 {
		t.Fatalf("%s Px(0) Height not preserved: RenderSize=%+v", label, br.RenderSize)
	}
	if limits.MaxW.IsSet() && br.RenderSize.W-1e-6 > limits.MaxW.Value() && (limits.MinW.IsAuto() || limits.MinW.Value() <= limits.MaxW.Value()) {
		t.Fatalf("%s MaxW %v exceeded by RenderSize.W %v", label, limits.MaxW.Value(), br.RenderSize.W)
	}
	if limits.MaxH.IsSet() && br.RenderSize.H-1e-6 > limits.MaxH.Value() && (limits.MinH.IsAuto() || limits.MinH.Value() <= limits.MaxH.Value()) {
		t.Fatalf("%s MaxH %v exceeded by RenderSize.H %v", label, limits.MaxH.Value(), br.RenderSize.H)
	}
	wantOriginX := sanitizeNonNegFinite(inset.Left)
	wantOriginY := sanitizeNonNegFinite(inset.Top)
	if br.Child.Origin.X != wantOriginX || br.Child.Origin.Y != wantOriginY {
		t.Fatalf("%s child origin %+v != sanitized inset (%v, %v)", label, br.Child.Origin, wantOriginX, wantOriginY)
	}
}

func TestFlowAndBoxConstraintsPBT(t *testing.T) {
	homun.Check(t, propFlowAndBoxConstraints)
}

func FuzzFlowAndBoxConstraints(f *testing.F) {
	homun.Fuzz(f, propFlowAndBoxConstraints)
}

func propFlowAndBoxConstraints(t *homun.T) {
	axis := t.Draw("axis", gen.OneOf(Vertical, Horizontal))
	dir := t.Draw("direction", gen.OneOf(LTR, RTL))
	justify := Justify(t.Draw("justify", gen.IntRange(0, 5)))
	align := t.Draw("align", gen.OneOfGen(gen.Const(AlignStretch), gen.IntRange(0, 4).Map(func(i int) CrossAlign { return CrossAlign(i) })))
	bound := gen.OneOfGen(gen.FloatRange(-50., 500.), gen.OneOf(0., math.Inf(1), math.Inf(-1), math.NaN()), gen.FloatRange(1., 500.))
	metric := gen.OneOfGen(bound, gen.Float64(gen.WithSpecialFloats()), gen.FloatRange(1., 10.))
	length := gen.OneOfGen(gen.OneOf(Auto, Px(0)), bound.Map(Px))
	c := Constraints{
		MinW: t.Draw("min width", bound), MaxW: t.Draw("max width", bound),
		MinH: t.Draw("min height", bound), MaxH: t.Draw("max height", bound),
		Hug: t.Draw("hug", gen.OneOf(AxisNone, AxisX, AxisY, AxisBoth)),
	}
	gap := t.Draw("gap", metric)
	effMainMax := sanitizeMax(axis.Main(c.Max()))
	type childSpec struct {
		item         Item
		absent       bool
		wantW, wantH float64
		limits       Limits
		inset        EdgeInsets
	}
	child := homun.Custom(func(s *homun.Source) childSpec {
		var item Item
		if s.Draw(gen.Bool()) {
			item.Weight = s.Draw(metric)
			item.Loose = s.Draw(gen.Bool())
		}
		if s.Draw(gen.Bool()) {
			item.Shrink = s.Draw(metric)
		}
		item.Stretch = s.Draw(gen.Bool())
		pad := s.Draw(gen.FloatRange(0., 4.))
		inset := pad + s.Draw(metric)
		return childSpec{
			item:   item,
			absent: (item.weight() == 0 || !isFinite(effMainMax)) && s.Draw(gen.IntRange(0, 4)) == 1,
			wantW:  s.Draw(gen.FloatRange(0., 120.)), wantH: s.Draw(gen.FloatRange(0., 120.)),
			inset:  EdgeInsets{Top: inset, Left: inset, Bottom: inset, Right: pad + s.Draw(metric)},
			limits: Limits{Width: s.Draw(length), Height: s.Draw(length), MinW: s.Draw(length), MaxW: s.Draw(length), MinH: s.Draw(length), MaxH: s.Draw(length)},
		}
	})
	specs := t.Draw("children", gen.SliceOf(child, 1, 8))
	n := len(specs)
	items := make([]Item, n)
	nonFinite := !isFinite(c.MinW) || !isFinite(c.MaxW) || !isFinite(c.MinH) || !isFinite(c.MaxH) || !isFinite(gap)
	grow, shrink, stretching := false, false, false
	for i, sp := range specs {
		items[i] = sp.item
		nonFinite = nonFinite || !isFinite(sp.item.Weight) || !isFinite(sp.item.Shrink) || !isFinite(sp.inset.Left) || !isFinite(sp.inset.Right)
		if !sp.absent {
			grow = grow || sp.item.weight() > 0
			stretching = stretching || sp.item.Stretch
			shrink = shrink || sp.item.shrinks()
		}
	}
	t.Cover("non-finite constraints or item metrics", 5.0, nonFinite)
	t.Cover("hug cross-axis stretch", 10.0, align == AlignStretch && c.Hug&^axis.HugAxis() != AxisNone)
	t.Cover("flex grow and shrink contention", 10.0, grow && shrink && isFinite(effMainMax))
	t.Cover("stretched items", 10.0, stretching)

	// 1) Directly fuzz BoxWithLimits with raw unclamped Constraints, EdgeInsets, and Limits.
	directSpec := specs[0]
	directBR := BoxWithLimits(c, directSpec.inset, directSpec.limits, func(_ int, inner Constraints) Measurement {
		return Measurement{Size: inner.Constrain(Size{W: directSpec.wantW, H: directSpec.wantH})}
	})
	assertBoxInvariants(t, "direct BoxWithLimits", directBR, c, directSpec.inset, directSpec.limits)

	// 2) Fuzz sc.Flow with raw unclamped Constraints, FlowStyle, Items, and nested BoxWithLimits.
	var sc Scratch
	// Count repeat measurements of shrinkable children under a tighter main-axis budget.
	lastMax := make([]float64, n)
	redistributions := 0
	// The main-axis sizes each child came out at, in order.
	mains := make([][]float64, n)
	res := sc.Flow(c, FlowStyle{Axis: axis, Gap: gap, Justify: justify, Align: align, Direction: dir}, items, func(i int, childC Constraints) Measurement {
		sp := specs[i]
		if sp.absent {
			return Measurement{Absent: true}
		}
		if sp.item.shrinks() {
			mainMax := axis.Main(childC.Max())
			if mainMax < lastMax[i] {
				redistributions++
			}
			lastMax[i] = mainMax
		}
		br := BoxWithLimits(childC, sp.inset, sp.limits, func(_ int, inner Constraints) Measurement {
			return Measurement{Size: inner.Constrain(Size{W: sp.wantW, H: sp.wantH})}
		})
		assertBoxInvariants(t, "Flow child BoxWithLimits", br, childC, sp.inset, sp.limits)
		mains[i] = append(mains[i], axis.Main(br.Size))
		return Measurement{Size: br.Size}
	})

	// Invariant: Flow container size satisfies effective c and is finite/non-negative.
	assertSatisfiesEffectiveBounds(t, "Flow", res.Size, c)

	// Invariant: All child rects have finite coordinates and non-negative finite sizes,
	// and when all children are absent with effective Min==0, no phantom gap inflates main size.
	allAbsent := true
	presentCount := 0
	maxChildCross := 0.0
	sumChildMain := 0.0
	hasWeighted := false
	for i, r := range res.Children {
		if !isFinite(r.Origin.X) || !isFinite(r.Origin.Y) || !isFinite(r.Size.W) || !isFinite(r.Size.H) || r.Size.W < 0 || r.Size.H < 0 {
			t.Fatalf("child %d invalid rect %+v (c=%+v)", i, r, c)
		}
		if !specs[i].absent {
			allAbsent = false
			presentCount++
		}
		sumChildMain += axis.Main(r.Size)
		// A stretched child is as big across as the flow, so it is no
		// measure of whether the flow was inflated.
		if chCross := axis.Cross(r.Size); !items[i].Stretch && chCross > maxChildCross {
			maxChildCross = chCross
		}
		if items[i].weight() > 0 {
			hasWeighted = true
		}
	}
	effMinMain := sanitizeNonNegFinite(axis.Main(Size{W: c.MinW, H: c.MinH}))
	effMinCross := sanitizeNonNegFinite(axis.Cross(Size{W: c.MinW, H: c.MinH}))
	effCrossMax := sanitizeMax(axis.Cross(c.Max()))
	// Under AlignStretch with a bounded cross axis it does not hug, a flow
	// has no stretching pass: a stretched child is measured as the others.
	stretchPass := align != AlignStretch || !isFinite(effCrossMax) || c.Hug&^axis.HugAxis() != AxisNone
	for i, sp := range specs {
		if !sp.item.Stretch || sp.absent {
			continue
		}
		// Stretching across keeps the main-axis size it came out at.
		if m := mains[i]; stretchPass && len(m) >= 2 && m[len(m)-1] != m[len(m)-2] {
			t.Fatalf("stretched child %d changed its main size from %v to %v (c=%+v)", i, m[len(m)-2], m[len(m)-1], c)
		}
		// It is as big across as the flow, when the constraints agree.
		if r := res.Children[i]; !nonFinite && effMinCross <= effCrossMax && math.Abs(axis.Cross(r.Size)-axis.Cross(res.Size)) > 1e-6 {
			t.Fatalf("stretched child %d is %v across, the flow %v (c=%+v)", i, axis.Cross(r.Size), axis.Cross(res.Size), c)
		}
	}
	if allAbsent && justify == JustifyStart && effMinMain == 0 {
		if got := axis.Main(res.Size); got != 0 {
			t.Fatalf("phantom gap when all children absent: main size = %v, want 0", got)
		}
	}
	if align == AlignStretch && (c.Hug&^axis.HugAxis()) != AxisNone && isFinite(effCrossMax) && effCrossMax > 0 && effMinCross < effCrossMax-1e-6 && maxChildCross < effCrossMax-1e-6 {
		if got := axis.Cross(res.Size); got >= effCrossMax-1e-6 {
			t.Fatalf("Flow AlignStretch+crossHug inflated cross size to %v (crossMax=%v, maxChildCross=%v, c=%+v)", got, effCrossMax, maxChildCross, c)
		}
	}
	effGap := sanitizeNonNegFinite(gap)
	if n > 1 && math.IsInf(effGap*float64(n-1), 1) {
		effGap = 0
	}
	totalContentMain := sumChildMain + effGap*float64(max(presentCount-1, 0))
	// Favor cases just past the overflow boundary and repeated flex redistribution.
	if overflow := totalContentMain - effMainMax; overflow > 0 && isFinite(overflow) {
		t.TargetNamed("tight_overflow", -overflow)
	}
	t.TargetNamed("flex_redistributions", float64(redistributions))
	if (c.Hug&axis.HugAxis()) != AxisNone && effMinMain == 0 && isFinite(effMainMax) && effMainMax > 0 && hasWeighted && totalContentMain < effMainMax-1e-6 {
		if got := axis.Main(res.Size); got >= effMainMax-1e-6 {
			t.Fatalf("Flow mainHug+weighted flex inflated main size to %v (mainMax=%v, content=%v, c=%+v)", got, effMainMax, totalContentMain, c)
		}
	}

	// 3) Explicit Hug (AxisNone, AxisX, AxisY, AxisBoth) fuzzing with AlignStretch
	// and weighted flex items.
	hugMainMax := t.Draw("hug main", gen.FloatRange(120., 320.))
	hugCrossMax := t.Draw("hug cross", gen.FloatRange(80., 280.))
	hugGap := t.Draw("hug gap", gen.FloatRange(0., 8.))
	k := t.Draw("hug count", gen.IntRange(1, 4))
	hugItems := make([]Item, k)
	childMain := make([]float64, k)
	childCross := make([]float64, k)
	perChildBudget := math.Floor((hugMainMax - hugGap*float64(k-1) - 10) / float64(k))
	if perChildBudget < 1 {
		perChildBudget = 1
	}
	naturalMain := hugGap * float64(k-1)
	maxCross := 0.0
	for i := range k {
		bMain := t.Draw("child main", gen.FloatRange(1., perChildBudget))
		bCross := t.Draw("child cross", gen.FloatRange(1., hugCrossMax-10))
		childMain[i] = bMain
		childCross[i] = bCross
		naturalMain += bMain
		if bCross > maxCross {
			maxCross = bCross
		}
		// Always include at least one weighted flex item (index 0); others vary.
		if i == 0 || t.Draw("weighted", gen.Bool()) {
			hugItems[i].Weight = t.Draw("weight", gen.FloatRange(1., 4.))
			hugItems[i].Loose = t.Draw("loose", gen.Bool())
		}
	}

	baseC := axis.Constraints(0, hugMainMax, 0, hugCrossMax)
	hugStyle := FlowStyle{
		Axis:      axis,
		Gap:       hugGap,
		Justify:   justify,
		Align:     AlignStretch,
		Direction: dir,
	}
	for _, hug := range []Axes{AxisNone, AxisX, AxisY, AxisBoth} {
		hc := baseC
		hc.Hug = hug
		hres := sc.Flow(hc, hugStyle, hugItems, func(i int, childC Constraints) Measurement {
			want := axis.Size(childMain[i], childCross[i])
			return Measurement{Size: childC.Constrain(want)}
		})
		assertSatisfiesEffectiveBounds(t, "Flow Hug", hres.Size, hc)
		for i, r := range hres.Children {
			if !isFinite(r.Origin.X) || !isFinite(r.Origin.Y) || !isFinite(r.Size.W) || !isFinite(r.Size.H) || r.Size.W < 0 || r.Size.H < 0 {
				t.Fatalf("Hug=%v child %d invalid rect %+v", hug, i, r)
			}
		}

		hasMainHug := (hug & axis.HugAxis()) != AxisNone
		hasCrossHug := (hug &^ axis.HugAxis()) != AxisNone
		gotMain := axis.Main(hres.Size)
		gotCross := axis.Cross(hres.Size)

		if hasCrossHug {
			if gotCross >= hugCrossMax-1e-6 {
				t.Fatalf("AlignStretch+crossHug inflated cross size to %v (crossMax=%v, natural=%v, hug=%v, axis=%v)", gotCross, hugCrossMax, maxCross, hug, axis)
			}
			if math.Abs(gotCross-maxCross) > 1e-6 {
				t.Fatalf("AlignStretch+crossHug cross size = %v, want natural max %v (hug=%v, axis=%v)", gotCross, maxCross, hug, axis)
			}
			for i, r := range hres.Children {
				if math.Abs(axis.Cross(r.Size)-maxCross) > 1e-6 {
					t.Fatalf("AlignStretch+crossHug child %d cross size = %v, want %v (hug=%v, axis=%v)", i, axis.Cross(r.Size), maxCross, hug, axis)
				}
			}
		} else {
			if math.Abs(gotCross-hugCrossMax) > 1e-6 {
				t.Fatalf("AlignStretch without crossHug cross size = %v, want crossMax %v (hug=%v, axis=%v)", gotCross, hugCrossMax, hug, axis)
			}
			for i, r := range hres.Children {
				if math.Abs(axis.Cross(r.Size)-hugCrossMax) > 1e-6 {
					t.Fatalf("AlignStretch without crossHug child %d cross size = %v, want %v (hug=%v, axis=%v)", i, axis.Cross(r.Size), hugCrossMax, hug, axis)
				}
			}
		}

		if hasMainHug {
			if gotMain >= hugMainMax-1e-6 {
				t.Fatalf("mainHug+weighted flex inflated main size to %v (mainMax=%v, natural=%v, hug=%v, axis=%v)", gotMain, hugMainMax, naturalMain, hug, axis)
			}
			if math.Abs(gotMain-naturalMain) > 1e-6 {
				t.Fatalf("mainHug+weighted flex main size = %v, want natural %v (hug=%v, axis=%v)", gotMain, naturalMain, hug, axis)
			}
		} else {
			if math.Abs(gotMain-hugMainMax) > 1e-6 {
				t.Fatalf("weighted flex without mainHug main size = %v, want mainMax %v (hug=%v, axis=%v)", gotMain, hugMainMax, hug, axis)
			}
		}
	}
}

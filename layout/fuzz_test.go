package layout

import (
	"math"
	"testing"
)

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func decodeConstraintBound(b byte) float64 {
	switch b & 0x07 {
	case 0:
		return 0
	case 1:
		return math.Inf(1)
	case 2:
		return math.Inf(-1)
	case 3:
		return math.NaN()
	case 4:
		return -float64((b>>3)+1) * 2
	default:
		return float64(b) * 2
	}
}

func decodeFuzzScalar(b byte) float64 {
	switch b & 0x07 {
	case 0:
		return 0
	case 1:
		return math.Inf(1)
	case 2:
		return math.Inf(-1)
	case 3:
		return math.NaN()
	case 4:
		return -float64((b>>3)+1) * 2
	case 5:
		return math.MaxFloat64
	default:
		return float64(b>>3) + 1
	}
}

func decodeLength(tag byte, v byte) Length {
	switch tag % 8 {
	case 0:
		return Auto
	case 1:
		return Px(0)
	case 2:
		return Px(math.NaN())
	case 3:
		return Px(math.Inf(1))
	case 4:
		return Px(math.Inf(-1))
	case 5:
		return Px(-float64(v + 1))
	default:
		return Px(float64(v) * 2)
	}
}

func assertSatisfiesEffectiveBounds(t *testing.T, label string, s Size, c Constraints) {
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

func assertBoxInvariants(t *testing.T, label string, br BoxResult, c Constraints, inset EdgeInsets, limits Limits) {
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

// FuzzFlowAndBoxConstraints verifies Flow and BoxWithLimits invariants over
// arbitrary unclamped constraints (including NaN, -Inf, +Inf, negative, and
// conflicting Min > Max bounds), arbitrary Gap/Weight/Shrink/Length/Border
// values, absent children, and all Constraints.Hug combinations:
//   - Zero panics across all non-finite/negative inputs
//   - Output Result.Size and Result.Children[i] always have finite, non-NaN
//     coordinates and non-negative sizes
//   - Slot sizes satisfy effective sanitized constraints (Min wins on conflict)
//   - Absent children produce zero phantom gaps
//   - Px(0) explicit dimension is never confused with Auto
//   - Sanitized border+padding insets are always respected
//   - Under AlignStretch with finite crossMax and crossHug set, Result.Size
//     does not inflate to crossMax
//   - Under mainHug with minMain == 0 and finite mainMax, weighted flex items
//     do not inflate Result.Size to mainMax
func FuzzFlowAndBoxConstraints(f *testing.F) {
	f.Add([]byte{0, 100, 200, 50, 10, 4, 1, 2, 0, 50, 3, 20, 1, 0, 0, 80, 2, 0, 10, 40})
	f.Add([]byte{1, 0, 0, 0, 0, 3, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0})
	f.Add([]byte{2, 255, 1, 255, 1, 2, 2, 3, 0, 100, 1, 0, 0, 200})
	// Explicit seeds with NaN, -Inf, +Inf, negative bounds, and Hug+Stretch+Flex.
	f.Add([]byte{0x31, 0x03, 0x03, 0x02, 0x04, 0x03, 0x03, 0x02, 0x01, 0x01, 0x00, 0x20, 0x15, 0x03, 0x00, 0x03, 0x10})
	f.Add([]byte{0x30, 0x01, 0x01, 0x01, 0x02, 0x01, 0x05, 0x03, 0x02, 0x05, 0x00, 0x30, 0x30, 0x04, 0x00, 0x04, 0x20})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 8 {
			return
		}
		axis := Vertical
		if data[0]&1 != 0 {
			axis = Horizontal
		}
		justify := Justify((data[0] >> 1) % 6)
		align := CrossAlign((data[0] >> 4) % 5)
		dir := LTR
		if data[0]&0x80 != 0 {
			dir = RTL
		}

		// Pass unclamped NaN, -Inf, +Inf, negative, and conflicting bounds directly!
		c := Constraints{
			MinW: decodeConstraintBound(data[1]),
			MaxW: decodeConstraintBound(data[2]),
			MinH: decodeConstraintBound(data[3]),
			MaxH: decodeConstraintBound(data[4]),
			Hug:  Axes(data[5] & 0x03),
		}
		gap := decodeFuzzScalar(data[6])
		n := int(data[7]%8) + 1

		items := make([]Item, n)
		type childSpec struct {
			absent bool
			wantW  float64
			wantH  float64
			limits Limits
			inset  EdgeInsets
		}
		specs := make([]childSpec, n)
		pos := 8
		next := func() byte {
			if pos >= len(data) {
				return 0
			}
			b := data[pos]
			pos++
			return b
		}
		effMainMax := sanitizeMax(axis.Main(c.Max()))
		for i := range n {
			kind := next()
			switch kind % 4 {
			case 1:
				items[i].Weight = decodeFuzzScalar(next())
				items[i].Loose = kind&4 != 0
			case 2:
				items[i].Shrink = decodeFuzzScalar(next())
			case 3:
				items[i].Weight = decodeFuzzScalar(next())
				items[i].Shrink = decodeFuzzScalar(next())
				items[i].Loose = kind&4 != 0
			}
			flags := next()
			// Weighted children on bounded axes must not be absent per Flow contract.
			isBoundedWeighted := sanitizeNonNegFinite(items[i].Weight) > 0 && !math.IsInf(effMainMax, 1)
			absent := flags&1 != 0 && !isBoundedWeighted
			wantW := float64(next() % 120)
			wantH := float64(next() % 120)
			border := decodeFuzzScalar(next())
			pad := float64(next() % 4)
			var inset EdgeInsets
			if pad == 0 {
				inset = EdgeInsets{Top: border, Right: border, Bottom: border, Left: border}
			} else {
				inset = EdgeInsets{
					Top:    pad + border,
					Right:  pad + decodeFuzzScalar(next()),
					Bottom: pad + border,
					Left:   pad + border,
				}
			}
			specs[i] = childSpec{
				absent: absent,
				wantW:  wantW,
				wantH:  wantH,
				inset:  inset,
				limits: Limits{
					Width:  decodeLength(next(), next()),
					Height: decodeLength(next(), next()),
					MinW:   decodeLength(next(), next()),
					MaxW:   decodeLength(next(), next()),
					MinH:   decodeLength(next(), next()),
					MaxH:   decodeLength(next(), next()),
				},
			}
		}

		// 1) Directly fuzz BoxWithLimits with raw unclamped Constraints, EdgeInsets, and Limits.
		directSpec := specs[0]
		directBR := BoxWithLimits(c, directSpec.inset, directSpec.limits, func(_ int, inner Constraints) Measurement {
			return Measurement{Size: inner.Constrain(Size{W: directSpec.wantW, H: directSpec.wantH})}
		})
		assertBoxInvariants(t, "direct BoxWithLimits", directBR, c, directSpec.inset, directSpec.limits)

		// 2) Fuzz sc.Flow with raw unclamped Constraints, FlowStyle, Items, and nested BoxWithLimits.
		var sc Scratch
		res := sc.Flow(c, FlowStyle{Axis: axis, Gap: gap, Justify: justify, Align: align, Direction: dir}, items, func(i int, childC Constraints) Measurement {
			sp := specs[i]
			if sp.absent {
				return Measurement{Absent: true}
			}
			br := BoxWithLimits(childC, sp.inset, sp.limits, func(_ int, inner Constraints) Measurement {
				return Measurement{Size: inner.Constrain(Size{W: sp.wantW, H: sp.wantH})}
			})
			assertBoxInvariants(t, "Flow child BoxWithLimits", br, childC, sp.inset, sp.limits)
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
			if chCross := axis.Cross(r.Size); chCross > maxChildCross {
				maxChildCross = chCross
			}
			if items[i].weight() > 0 {
				hasWeighted = true
			}
		}
		effMinMain := sanitizeNonNegFinite(axis.Main(Size{W: c.MinW, H: c.MinH}))
		effMinCross := sanitizeNonNegFinite(axis.Cross(Size{W: c.MinW, H: c.MinH}))
		effCrossMax := sanitizeMax(axis.Cross(c.Max()))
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
		if (c.Hug&axis.HugAxis()) != AxisNone && effMinMain == 0 && isFinite(effMainMax) && effMainMax > 0 && hasWeighted && totalContentMain < effMainMax-1e-6 {
			if got := axis.Main(res.Size); got >= effMainMax-1e-6 {
				t.Fatalf("Flow mainHug+weighted flex inflated main size to %v (mainMax=%v, content=%v, c=%+v)", got, effMainMax, totalContentMain, c)
			}
		}

		// 3) Explicit Hug (AxisNone, AxisX, AxisY, AxisBoth) fuzzing with AlignStretch
		// and weighted flex items.
		hugMainMax := float64(120 + int(data[1]%200))
		hugCrossMax := float64(80 + int(data[3]%200))
		hugGap := float64(data[6] % 8)
		k := int(data[7]%4) + 1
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
			bMain := float64(1 + int(data[(i+1)%len(data)])%int(perChildBudget))
			bCross := float64(1 + int(data[(i+3)%len(data)])%int(hugCrossMax-10))
			childMain[i] = bMain
			childCross[i] = bCross
			naturalMain += bMain
			if bCross > maxCross {
				maxCross = bCross
			}
			// Always include at least one weighted flex item (index 0); others vary.
			if i == 0 || (data[(i+5)%len(data)]&1 != 0) {
				hugItems[i].Weight = float64(1 + int(data[(i+2)%len(data)]%4))
				hugItems[i].Loose = data[(i+4)%len(data)]&2 != 0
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
	})
}

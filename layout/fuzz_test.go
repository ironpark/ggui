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
		return math.NaN()
	case 3:
		return -10
	default:
		return float64(b) * 2
	}
}

func decodeLength(tag byte, v byte) Length {
	switch tag % 4 {
	case 0:
		return Auto
	case 1:
		return Px(0)
	case 2:
		return Px(math.NaN())
	default:
		return Px(float64(v) * 2)
	}
}

// FuzzFlowAndBoxConstraints verifies Flow and BoxWithLimits invariants over
// arbitrary weights, shrink factors, absent children, Length(Auto/Px(0)/val),
// border/padding insets, 0/+Inf/NaN bounds:
//   - Min <= slotSize <= Max (on valid finite/unbounded constraints)
//   - All output coordinates and sizes are finite and non-negative
//   - Absent children produce zero phantom gaps
//   - Px(0) explicit dimension is never confused with Auto
//   - Border+padding insets are always respected
func FuzzFlowAndBoxConstraints(f *testing.F) {
	f.Add([]byte{0, 100, 200, 50, 10, 4, 1, 2, 0, 50, 3, 20, 1, 0, 0, 80, 2, 0, 10, 40})
	f.Add([]byte{1, 0, 0, 0, 0, 3, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0})
	f.Add([]byte{2, 255, 1, 255, 1, 2, 2, 3, 0, 100, 1, 0, 0, 200})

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

		minW := float64(data[1]) * 2
		maxW := decodeConstraintBound(data[2])
		if math.IsNaN(maxW) || maxW < 0 {
			maxW = minW
		}
		if maxW < minW {
			maxW = minW
		}
		minH := float64(data[3]) * 2
		maxH := decodeConstraintBound(data[4])
		if math.IsNaN(maxH) || maxH < 0 {
			maxH = minH
		}
		if maxH < minH {
			maxH = minH
		}
		c := Constraints{
			MinW: minW, MaxW: maxW,
			MinH: minH, MaxH: maxH,
			Hug: Axes(data[5] & 0x03),
		}
		gap := float64(data[6] % 32)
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
		for i := range n {
			kind := next()
			switch kind % 4 {
			case 1:
				items[i].Weight = float64(next()%5 + 1)
				items[i].Loose = kind&4 != 0
			case 2:
				items[i].Shrink = float64(next()%4 + 1)
			}
			flags := next()
			// Weighted children on bounded axes must not be absent per Flow contract.
			absent := flags&1 != 0 && !(items[i].Weight > 0 && !math.IsInf(axis.Main(c.Max()), 1))
			wantW := float64(next() % 120)
			wantH := float64(next() % 120)
			border := float64(next() % 8)
			pad := float64(next() % 12)
			specs[i] = childSpec{
				absent: absent,
				wantW:  wantW,
				wantH:  wantH,
				inset:  EdgeInsets{Top: pad + border, Right: pad + border, Bottom: pad + border, Left: pad + border},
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

		var sc Scratch
		res := sc.Flow(c, FlowStyle{Axis: axis, Gap: gap, Justify: justify, Align: align}, items, func(i int, childC Constraints) Measurement {
			sp := specs[i]
			if sp.absent {
				return Measurement{Absent: true}
			}
			br := BoxWithLimits(childC, sp.inset, sp.limits, func(_ int, inner Constraints) Measurement {
				return Measurement{Size: inner.Constrain(Size{W: sp.wantW, H: sp.wantH})}
			})
			// Invariant 1: slot size returned by BoxWithLimits satisfies childC.
			if !isFinite(br.Size.W) || !isFinite(br.Size.H) || br.Size.W < 0 || br.Size.H < 0 {
				t.Fatalf("non-finite/negative Box slot size: %+v (childC=%+v)", br.Size, childC)
			}
			if br.Size.W+1e-6 < childC.MinW || br.Size.H+1e-6 < childC.MinH {
				t.Fatalf("Box slot %+v below childC min %+v", br.Size, childC)
			}
			if !math.IsInf(childC.MaxW, 1) && br.Size.W-1e-6 > childC.MaxW {
				t.Fatalf("Box slot W %v exceeds childC MaxW %v", br.Size.W, childC.MaxW)
			}
			if !math.IsInf(childC.MaxH, 1) && br.Size.H-1e-6 > childC.MaxH {
				t.Fatalf("Box slot H %v exceeds childC MaxH %v", br.Size.H, childC.MaxH)
			}
			// Invariant 2: RenderSize respects explicit Px(0) and MaxW/MaxH.
			if sp.limits.Width.IsSet() && sp.limits.Width.Value() == 0 && sp.limits.MinW.IsAuto() && br.RenderSize.W != 0 {
				t.Fatalf("Px(0) Width not preserved: RenderSize=%+v", br.RenderSize)
			}
			if sp.limits.MaxW.IsSet() && br.RenderSize.W-1e-6 > sp.limits.MaxW.Value() && (sp.limits.MinW.IsAuto() || sp.limits.MinW.Value() <= sp.limits.MaxW.Value()) {
				t.Fatalf("MaxW %v exceeded by RenderSize.W %v", sp.limits.MaxW.Value(), br.RenderSize.W)
			}
			// Invariant 3: Child origin honors inset (border + padding).
			if br.Child.Origin.X != sp.inset.Left || br.Child.Origin.Y != sp.inset.Top {
				t.Fatalf("child origin %+v != inset (%v, %v)", br.Child.Origin, sp.inset.Left, sp.inset.Top)
			}
			return Measurement{Size: br.Size}
		})

		// Invariant 4: Flow container size satisfies c and is finite.
		if !isFinite(res.Size.W) || !isFinite(res.Size.H) || res.Size.W < 0 || res.Size.H < 0 {
			t.Fatalf("Flow returned non-finite/negative size: %+v", res.Size)
		}
		if res.Size.W+1e-6 < c.MinW || res.Size.H+1e-6 < c.MinH {
			t.Fatalf("Flow size %+v below c min %+v", res.Size, c)
		}
		if !math.IsInf(c.MaxW, 1) && res.Size.W-1e-6 > c.MaxW {
			t.Fatalf("Flow W %v exceeds c.MaxW %v", res.Size.W, c.MaxW)
		}
		if !math.IsInf(c.MaxH, 1) && res.Size.H-1e-6 > c.MaxH {
			t.Fatalf("Flow H %v exceeds c.MaxH %v", res.Size.H, c.MaxH)
		}

		// Invariant 5: All child rects have finite coordinates and non-negative sizes,
		// and when all children are absent with Min==0, no phantom gap inflates main size.
		allAbsent := true
		for i, r := range res.Children {
			if !isFinite(r.Origin.X) || !isFinite(r.Origin.Y) || !isFinite(r.Size.W) || !isFinite(r.Size.H) || r.Size.W < 0 || r.Size.H < 0 {
				t.Fatalf("child %d invalid rect %+v", i, r)
			}
			if !specs[i].absent {
				allAbsent = false
			}
		}
		if allAbsent && justify == JustifyStart && axis.Main(Size{W: c.MinW, H: c.MinH}) == 0 {
			if got := axis.Main(res.Size); got != 0 {
				t.Fatalf("phantom gap when all children absent: main size = %v, want 0", got)
			}
		}
	})
}

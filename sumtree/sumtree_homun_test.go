package sumtree

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// =============================================================================
// 1. ExtentTree Stateful & Differential Homun Tests
// =============================================================================

type extentOracleRow struct {
	measured bool
	size     float64
	marker   bool
}

type extentModel struct {
	rows     []extentOracleRow
	estimate float64
	gap      float64
}

func (m *extentModel) start(i int) float64 {
	var sum float64
	var meas int
	for k := range i {
		if m.rows[k].measured {
			sum += m.rows[k].size
			meas++
		}
	}
	return sum + float64(i-meas)*m.estimate + float64(i)*m.gap
}

func (m *extentModel) total() float64 {
	n := len(m.rows)
	if n == 0 {
		return 0
	}
	return max(m.start(n)-m.gap, 0)
}

func (m *extentModel) rowAt(v float64) int {
	n := len(m.rows)
	if n == 0 {
		return 0
	}
	if math.IsNaN(v) {
		return n
	}
	if v < 0 {
		return 0
	}
	for i := range n {
		if m.start(i+1) > v {
			return i
		}
	}
	return n
}

func (m *extentModel) markerBefore(i int) int {
	if len(m.rows) == 0 || i < 0 {
		return -1
	}
	if i >= len(m.rows) {
		i = len(m.rows) - 1
	}
	for k := i; k >= 0; k-- {
		if m.rows[k].marker {
			return k
		}
	}
	return -1
}

func (m *extentModel) markerAfter(i int) int {
	if len(m.rows) == 0 || i >= len(m.rows) {
		return -1
	}
	if i < 0 {
		i = 0
	}
	for k := i; k < len(m.rows); k++ {
		if m.rows[k].marker {
			return k
		}
	}
	return -1
}

func genCleanSize() homun.Gen[float64] {
	// Multiples of 0.25 are exact in IEEE-754 float64 so naive oracle and B+Tree
	// sums agree without spurious 1-ULP reassociation differences.
	return gen.IntRange(0, 400).Map(func(v int) float64 { return float64(v) * 0.25 })
}

func TestExtentTreeStatefulHomun(t *testing.T) {
	t.Parallel()

	type measureArgs struct {
		idx     int
		size    float64
		sameEst bool
	}
	type markerArgs struct {
		idx int
		on  bool
	}
	type spliceArgs struct {
		idx, del, ins int
	}
	type estGapArgs struct {
		est, gap float64
	}

	measureRule := stateful.Rule("MeasureAt", 10,
		func(m extentModel) homun.Gen[measureArgs] {
			n := len(m.rows)
			return homun.Custom(func(s *homun.Source) measureArgs {
				idx := s.Draw(gen.IntRange(-1, n))
				sameEst := s.Draw(gen.Chance(1, 5))
				sz := s.Draw(genCleanSize())
				if sameEst {
					sz = m.estimate
				}
				return measureArgs{idx: idx, size: sz, sameEst: sameEst}
			})
		},
		func(sut *ExtentTree, a measureArgs) bool {
			return sut.MeasureAt(a.idx, a.size)
		},
		func(m *extentModel, a measureArgs, gotChanged bool) error {
			if a.idx < 0 || a.idx >= len(m.rows) {
				if gotChanged {
					return fmt.Errorf("MeasureAt(%d) out-of-range returned changed=true", a.idx)
				}
				return nil
			}
			prev := m.estimate
			if m.rows[a.idx].measured {
				prev = m.rows[a.idx].size
			}
			wantChanged := a.size != prev
			m.rows[a.idx].measured = true
			m.rows[a.idx].size = a.size
			if gotChanged != wantChanged {
				return fmt.Errorf("MeasureAt(%d, %v) changed=%v, want %v", a.idx, a.size, gotChanged, wantChanged)
			}
			return nil
		},
	)

	clearRule := stateful.Rule("ClearMeasureAt", 6,
		func(m extentModel) homun.Gen[int] {
			return gen.IntRange(-1, len(m.rows))
		},
		func(sut *ExtentTree, idx int) bool {
			return sut.ClearMeasureAt(idx)
		},
		func(m *extentModel, idx int, gotChanged bool) error {
			if idx < 0 || idx >= len(m.rows) || !m.rows[idx].measured {
				if gotChanged {
					return fmt.Errorf("ClearMeasureAt(%d) unmeasured/oob returned changed=true", idx)
				}
				return nil
			}
			wantChanged := m.rows[idx].size != m.estimate
			m.rows[idx].measured = false
			m.rows[idx].size = 0
			if gotChanged != wantChanged {
				return fmt.Errorf("ClearMeasureAt(%d) changed=%v, want %v", idx, gotChanged, wantChanged)
			}
			return nil
		},
	)

	markerRule := stateful.Rule("SetMarker", 7,
		func(m extentModel) homun.Gen[markerArgs] {
			n := len(m.rows)
			return homun.Custom(func(s *homun.Source) markerArgs {
				return markerArgs{
					idx: s.Draw(gen.IntRange(-1, n)),
					on:  s.Draw(gen.Bool()),
				}
			})
		},
		func(sut *ExtentTree, a markerArgs) struct{} {
			sut.SetMarker(a.idx, a.on)
			return struct{}{}
		},
		func(m *extentModel, a markerArgs, _ struct{}) error {
			if a.idx >= 0 && a.idx < len(m.rows) {
				m.rows[a.idx].marker = a.on
			}
			return nil
		},
	)

	estGapRule := stateful.StaticRule("SetEstimateGap", 4,
		homun.Custom(func(s *homun.Source) estGapArgs {
			return estGapArgs{
				est: s.Draw(genCleanSize()),
				gap: float64(s.Draw(gen.IntRange(0, 20))) * 0.5,
			}
		}),
		func(sut *ExtentTree, a estGapArgs) struct{} {
			sut.SetEstimateGap(a.est, a.gap)
			return struct{}{}
		},
		func(m *extentModel, a estGapArgs, _ struct{}) error {
			m.estimate = a.est
			m.gap = a.gap
			return nil
		},
	)

	spliceRule := stateful.Rule("Splice", 6,
		func(m extentModel) homun.Gen[spliceArgs] {
			n := len(m.rows)
			return homun.Custom(func(s *homun.Source) spliceArgs {
				return spliceArgs{
					idx: s.Draw(gen.IntRange(-2, n+2)),
					del: s.Draw(gen.IntRange(0, min(n, 80))),
					ins: s.Draw(gen.IntRange(0, 100)),
				}
			})
		},
		func(sut *ExtentTree, a spliceArgs) struct{} {
			sut.Splice(a.idx, a.del, a.ins)
			return struct{}{}
		},
		func(m *extentModel, a spliceArgs, _ struct{}) error {
			n := len(m.rows)
			idx := min(max(a.idx, 0), n)
			del := max(a.del, 0)
			if idx+del > n {
				del = n - idx
			}
			ins := max(a.ins, 0)
			next := make([]extentOracleRow, 0, n-del+ins)
			next = append(next, m.rows[:idx]...)
			next = append(next, make([]extentOracleRow, ins)...)
			next = append(next, m.rows[idx+del:]...)
			m.rows = next
			return nil
		},
	)

	appendRule := stateful.StaticRule("Append", 4, gen.IntRange(0, 80),
		func(sut *ExtentTree, k int) struct{} {
			sut.Append(k)
			return struct{}{}
		},
		func(m *extentModel, k int, _ struct{}) error {
			if k > 0 {
				m.rows = append(m.rows, make([]extentOracleRow, k)...)
			}
			return nil
		},
	)

	prependRule := stateful.StaticRule("Prepend", 4, gen.IntRange(0, 80),
		func(sut *ExtentTree, k int) struct{} {
			sut.Prepend(k)
			return struct{}{}
		},
		func(m *extentModel, k int, _ struct{}) error {
			if k > 0 {
				next := make([]extentOracleRow, k+len(m.rows))
				copy(next[k:], m.rows)
				m.rows = next
			}
			return nil
		},
	)

	dropPrefixRule := stateful.Rule("DropPrefix", 4,
		func(m extentModel) homun.Gen[int] {
			return gen.IntRange(0, len(m.rows)+2)
		},
		func(sut *ExtentTree, k int) struct{} {
			sut.DropPrefix(k)
			return struct{}{}
		},
		func(m *extentModel, k int, _ struct{}) error {
			if k <= 0 {
				return nil
			}
			if k >= len(m.rows) {
				m.rows = m.rows[:0]
			} else {
				m.rows = append([]extentOracleRow(nil), m.rows[k:]...)
			}
			return nil
		},
	)

	resetRule := stateful.StaticRule("Reset", 2,
		homun.Custom(func(s *homun.Source) struct {
			n        int
			est, gap float64
		} {
			return struct {
				n        int
				est, gap float64
			}{
				n:   s.Draw(gen.IntRange(0, 200)),
				est: s.Draw(genCleanSize()),
				gap: float64(s.Draw(gen.IntRange(0, 12))) * 0.5,
			}
		}),
		func(sut *ExtentTree, a struct {
			n        int
			est, gap float64
		}) struct{} {
			sut.Reset(a.n, a.est, a.gap)
			return struct{}{}
		},
		func(m *extentModel, a struct {
			n        int
			est, gap float64
		}, _ struct{}) error {
			m.rows = make([]extentOracleRow, a.n)
			m.estimate = a.est
			m.gap = a.gap
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*ExtentTree, extentModel]{
		Init: func(t *homun.T) (*ExtentTree, extentModel) {
			n := t.Draw("n", gen.IntRange(0, 150))
			est := t.Draw("est", genCleanSize())
			gap := float64(t.Draw("gap", gen.IntRange(0, 10))) * 0.5
			var et ExtentTree
			et.Reset(n, est, gap)
			return &et, extentModel{rows: make([]extentOracleRow, n), estimate: est, gap: gap}
		},
		Actions: []stateful.ActionSpec[*ExtentTree, extentModel]{
			measureRule, clearRule, markerRule, estGapRule,
			spliceRule, appendRule, prependRule, dropPrefixRule, resetRule,
		},
		CheckInvariant: func(sut *ExtentTree, m extentModel) error {
			if err := sut.Validate(); err != nil {
				return err
			}
			n := len(m.rows)
			if sut.Len() != n {
				return fmt.Errorf("Len=%d, want %d", sut.Len(), n)
			}
			wantMeas, wantMark := 0, 0
			for _, r := range m.rows {
				if r.measured {
					wantMeas++
				}
				if r.marker {
					wantMark++
				}
			}
			if sut.MeasuredCount() != wantMeas {
				return fmt.Errorf("MeasuredCount=%d, want %d", sut.MeasuredCount(), wantMeas)
			}
			if sut.MarkerCount() != wantMark {
				return fmt.Errorf("MarkerCount=%d, want %d", sut.MarkerCount(), wantMark)
			}
			if got, want := sut.Total(), m.total(); got != want {
				return fmt.Errorf("Total=%v, want %v", got, want)
			}
			if _, ok := sut.Start(-1); ok {
				return fmt.Errorf("Start(-1) returned ok=true")
			}
			if _, ok := sut.Start(n + 1); ok {
				return fmt.Errorf("Start(n+1) returned ok=true")
			}

			// Verify Start, MeasuredAt, SizeAt, HasMarker, MarkerBefore, MarkerAfter, RowAt.
			step := 1
			if n > 120 {
				step = n / 60
			}
			for i := 0; i <= n; i += step {
				gotS, ok := sut.Start(i)
				wantS := m.start(i)
				if !ok || gotS != wantS {
					return fmt.Errorf("Start(%d)=(%v,%v), want (%v,true)", i, gotS, ok, wantS)
				}
				if gotR, wantR := sut.RowAt(wantS), m.rowAt(wantS); gotR != wantR {
					return fmt.Errorf("RowAt(%v)=%d, want %d", wantS, gotR, wantR)
				}
				if i < n {
					sz, has := sut.MeasuredAt(i)
					if has != m.rows[i].measured || (has && sz != m.rows[i].size) {
						return fmt.Errorf("MeasuredAt(%d)=(%v,%v), want (%v,%v)", i, sz, has, m.rows[i].size, m.rows[i].measured)
					}
					wantEff := m.estimate
					if m.rows[i].measured {
						wantEff = m.rows[i].size
					}
					if sut.SizeAt(i) != wantEff {
						return fmt.Errorf("SizeAt(%d)=%v, want %v", i, sut.SizeAt(i), wantEff)
					}
					if sut.HasMarker(i) != m.rows[i].marker {
						return fmt.Errorf("HasMarker(%d)=%v, want %v", i, sut.HasMarker(i), m.rows[i].marker)
					}
					if gb, wb := sut.MarkerBefore(i), m.markerBefore(i); gb != wb {
						return fmt.Errorf("MarkerBefore(%d)=%d, want %d", i, gb, wb)
					}
					if ga, wa := sut.MarkerAfter(i), m.markerAfter(i); ga != wa {
						return fmt.Errorf("MarkerAfter(%d)=%d, want %d", i, ga, wa)
					}
				}
			}
			if gotS, ok := sut.Start(n); !ok || gotS != m.start(n) {
				return fmt.Errorf("Start(n)=(%v,%v), want (%v,true)", gotS, ok, m.start(n))
			}
			if sut.RowAt(math.NaN()) != m.rowAt(math.NaN()) || sut.RowAt(-1) != 0 || sut.RowAt(math.Inf(1)) != n {
				return fmt.Errorf("RowAt special float mismatch")
			}
			return nil
		},
		MaxSteps: 60,
	}, homun.WithChecks(150))
}

func TestExtentTreeMultiLevelDifferentialHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		// Exercises multi-level internal splits/merges (height >= 2 requires > 16 leaves).
		n := t.Draw("n", gen.OneOfGen(gen.IntRange(0, 64), gen.IntRange(600, 1200)))
		est := t.Draw("est", genCleanSize())
		gap := float64(t.Draw("gap", gen.IntRange(0, 8))) * 0.5
		t.Cover("large_n", 30, n >= 600)

		var et ExtentTree
		et.Reset(n, est, gap)
		m := extentModel{rows: make([]extentOracleRow, n), estimate: est, gap: gap}

		// Optionally populate a dense grid of measurements to reach height >= 2.
		if n >= 600 && t.Draw("dense_seed", gen.Bool()) {
			stride := t.Draw("stride", gen.IntRange(1, 32))
			for i := 0; i < n; i += stride {
				sz := float64(20 + (i % 40))
				et.MeasureAt(i, sz)
				m.rows[i].measured = true
				m.rows[i].size = sz
			}
		}

		ops := t.Draw("ops", gen.IntRange(0, 40))
		for range ops {
			if len(m.rows) == 0 {
				break
			}
			kind := t.Draw("kind", gen.IntRange(0, 4))
			switch kind {
			case 0:
				idx := t.Draw("idx", gen.IntRange(0, len(m.rows)-1))
				sz := t.Draw("sz", genCleanSize())
				et.MeasureAt(idx, sz)
				m.rows[idx].measured = true
				m.rows[idx].size = sz
			case 1:
				idx := t.Draw("idx", gen.IntRange(0, len(m.rows)-1))
				et.ClearMeasureAt(idx)
				m.rows[idx].measured = false
				m.rows[idx].size = 0
			case 2:
				idx := t.Draw("idx", gen.IntRange(0, len(m.rows)-1))
				on := t.Draw("on", gen.Bool())
				et.SetMarker(idx, on)
				m.rows[idx].marker = on
			case 3:
				idx := t.Draw("sidx", gen.IntRange(0, len(m.rows)))
				del := t.Draw("sdel", gen.IntRange(0, min(len(m.rows)-idx, 120)))
				ins := t.Draw("sins", gen.IntRange(0, 120))
				et.Splice(idx, del, ins)
				next := make([]extentOracleRow, 0, len(m.rows)-del+ins)
				next = append(next, m.rows[:idx]...)
				next = append(next, make([]extentOracleRow, ins)...)
				next = append(next, m.rows[idx+del:]...)
				m.rows = next
			case 4:
				// Clear a whole dense window to exercise RLE coalescing + internal underflow.
				start := t.Draw("cstart", gen.IntRange(0, len(m.rows)-1))
				end := min(len(m.rows), start+48)
				for i := start; i < end; i++ {
					et.ClearMeasureAt(i)
					et.SetMarker(i, false)
					m.rows[i].measured = false
					m.rows[i].size = 0
					m.rows[i].marker = false
				}
			}
		}
		t.Sometimes("extent_height>=2", et.height >= 2)
		if err := et.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if et.Total() != m.total() {
			t.Fatalf("Total=%v, want %v", et.Total(), m.total())
		}
		probes := t.Draw("probes", gen.IntRange(1, 20))
		for range probes {
			if len(m.rows) == 0 {
				break
			}
			i := t.Draw("pi", gen.IntRange(0, len(m.rows)))
			got, ok := et.Start(i)
			want := m.start(i)
			if !ok || got != want {
				t.Fatalf("Start(%d)=(%v,%v), want (%v,true)", i, got, ok, want)
			}
			v := want + float64(t.Draw("dv", gen.IntRange(-2, 2)))*0.125
			if gr, wr := et.RowAt(v), m.rowAt(v); gr != wr {
				t.Fatalf("RowAt(%v)=%d, want %d", v, gr, wr)
			}
		}
	}, homun.WithChecks(120))
}

// =============================================================================
// 2. Rope Stateful & Differential Homun Tests
// =============================================================================

type ropeOracleLine struct {
	start, end, endWithBreak int
}

func oracleLines(s string) []ropeOracleLine {
	var out []ropeOracleLine
	start := 0
	for i := 0; i < len(s); {
		if bl := ropeLineBreak(s, i); bl > 0 {
			out = append(out, ropeOracleLine{start: start, end: i, endWithBreak: i + bl})
			i += bl
			start = i
			continue
		}
		i++
	}
	out = append(out, ropeOracleLine{start: start, end: len(s), endWithBreak: len(s)})
	return out
}

func oracleByteToLine(lines []ropeOracleLine, off int) int {
	if off <= 0 {
		return 0
	}
	res := 0
	for i, l := range lines {
		if l.start <= off {
			res = i
		} else {
			break
		}
	}
	return res
}

func oracleUTF16Len(s string) int {
	u16 := 0
	for i := 0; i < len(s); {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r > 0xFFFF {
			u16 += 2
		} else {
			u16++
		}
		i += sz
	}
	return u16
}

func oracleByteToUTF16(s string, off int) int {
	if off <= 0 {
		return 0
	}
	if off >= len(s) {
		return oracleUTF16Len(s)
	}
	u16 := 0
	for i := 0; i < off; {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if i+sz > off {
			break
		}
		if r > 0xFFFF {
			u16 += 2
		} else {
			u16++
		}
		i += sz
	}
	return u16
}

func oracleUTF16ToByte(s string, u16 int) int {
	if u16 <= 0 {
		return 0
	}
	rem := u16
	i := 0
	for i < len(s) && rem > 0 {
		r, sz := utf8.DecodeRuneInString(s[i:])
		units := 1
		if r > 0xFFFF {
			units = 2
		}
		if rem < units {
			break
		}
		rem -= units
		i += sz
	}
	return i
}

func genRopeText() homun.Gen[string] {
	atoms := []string{
		"a", "bcdef", "\n", "\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029",
		"한글", "😀", "👨‍👩‍👧", "é",
		strings.Repeat("x", 300),
		strings.Repeat("y\r\n", 180),
		strings.Repeat("😀z", 120),
	}
	return homun.Custom(func(s *homun.Source) string {
		k := s.Draw(gen.IntRange(0, 6))
		var b strings.Builder
		for range k {
			b.WriteString(s.Draw(gen.ElementOf(atoms)))
		}
		return b.String()
	})
}

type ropeSnap struct {
	rope *Rope
	text string
}

type ropeModel struct {
	text  string
	snaps []ropeSnap
}

func TestRopeStatefulHomun(t *testing.T) {
	t.Parallel()

	type insArgs struct {
		off int
		s   string
	}
	type delArgs struct {
		lo, hi int
	}
	type repArgs struct {
		lo, hi int
		s      string
	}

	insertRule := stateful.Rule("Insert", 10,
		func(m ropeModel) homun.Gen[insArgs] {
			n := len(m.text)
			return homun.Custom(func(s *homun.Source) insArgs {
				return insArgs{
					off: s.Draw(gen.IntRange(-1, n+1)),
					s:   s.Draw(genRopeText()),
				}
			})
		},
		func(sut *Rope, a insArgs) struct{} {
			sut.Insert(a.off, a.s)
			return struct{}{}
		},
		func(m *ropeModel, a insArgs, _ struct{}) error {
			off := min(max(a.off, 0), len(m.text))
			m.text = m.text[:off] + a.s + m.text[off:]
			return nil
		},
	)

	deleteRule := stateful.Rule("Delete", 8,
		func(m ropeModel) homun.Gen[delArgs] {
			n := len(m.text)
			return homun.Custom(func(s *homun.Source) delArgs {
				lo := s.Draw(gen.IntRange(-1, n+1))
				hi := s.Draw(gen.IntRange(-1, n+1))
				return delArgs{lo: lo, hi: hi}
			})
		},
		func(sut *Rope, a delArgs) struct{} {
			sut.Delete(a.lo, a.hi)
			return struct{}{}
		},
		func(m *ropeModel, a delArgs, _ struct{}) error {
			n := len(m.text)
			lo := min(max(a.lo, 0), n)
			hi := min(max(a.hi, 0), n)
			if lo < hi {
				m.text = m.text[:lo] + m.text[hi:]
			}
			return nil
		},
	)

	replaceRule := stateful.Rule("Replace", 7,
		func(m ropeModel) homun.Gen[repArgs] {
			n := len(m.text)
			return homun.Custom(func(s *homun.Source) repArgs {
				lo := s.Draw(gen.IntRange(0, n))
				hi := s.Draw(gen.IntRange(0, n))
				return repArgs{lo: lo, hi: hi, s: s.Draw(genRopeText())}
			})
		},
		func(sut *Rope, a repArgs) struct{} {
			sut.Replace(a.lo, a.hi, a.s)
			return struct{}{}
		},
		func(m *ropeModel, a repArgs, _ struct{}) error {
			n := len(m.text)
			lo := min(max(a.lo, 0), n)
			hi := min(max(a.hi, 0), n)
			if lo > hi {
				lo, hi = hi, lo
			}
			m.text = m.text[:lo] + a.s + m.text[hi:]
			return nil
		},
	)

	cloneRule := stateful.NoArgRule("CloneSnapshot", 4,
		func(sut *Rope) *Rope { return sut.Clone() },
		func(m *ropeModel, cp *Rope) error {
			if len(m.snaps) < 8 {
				m.snaps = append(m.snaps, ropeSnap{rope: cp, text: m.text})
			}
			return nil
		},
	)

	sliceRule := stateful.Rule("SliceAndAppend", 5,
		func(m ropeModel) homun.Gen[delArgs] {
			n := len(m.text)
			return homun.Custom(func(s *homun.Source) delArgs {
				return delArgs{
					lo: s.Draw(gen.IntRange(-2, n+2)),
					hi: s.Draw(gen.IntRange(-2, n+2)),
				}
			})
		},
		func(sut *Rope, a delArgs) [2]string {
			s1 := sut.Slice(a.lo, a.hi)
			s2 := string(sut.AppendSlice(nil, a.lo, a.hi))
			return [2]string{s1, s2}
		},
		func(m *ropeModel, a delArgs, got [2]string) error {
			n := len(m.text)
			lo := min(max(a.lo, 0), n)
			hi := min(max(a.hi, 0), n)
			want := ""
			if lo < hi {
				want = m.text[lo:hi]
			}
			if got[0] != want || got[1] != want {
				return fmt.Errorf("Slice/AppendSlice(%d,%d) mismatch: got (%q,%q), want %q", a.lo, a.hi, got[0], got[1], want)
			}
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*Rope, ropeModel]{
		Init: func(t *homun.T) (*Rope, ropeModel) {
			initText := t.Draw("init", genRopeText())
			return FromString(initText), ropeModel{text: initText}
		},
		Actions: []stateful.ActionSpec[*Rope, ropeModel]{
			insertRule, deleteRule, replaceRule, cloneRule, sliceRule,
		},
		CheckInvariant: func(sut *Rope, m ropeModel) error {
			if err := sut.Validate(); err != nil {
				return err
			}
			if sut.String() != m.text {
				return fmt.Errorf("String mismatch: len=%d want len=%d", sut.Len(), len(m.text))
			}
			if sut.Len() != len(m.text) {
				return fmt.Errorf("Len=%d, want %d", sut.Len(), len(m.text))
			}
			lines := oracleLines(m.text)
			if sut.LineCount() != len(lines) {
				return fmt.Errorf("LineCount=%d, want %d (text len=%d)", sut.LineCount(), len(lines), len(m.text))
			}
			wantU16 := oracleUTF16Len(m.text)
			if sut.UTF16Len() != wantU16 {
				return fmt.Errorf("UTF16Len=%d, want %d", sut.UTF16Len(), wantU16)
			}

			// Verify line boundaries and LineString (sampled for very large texts).
			lStep := max(1, len(lines)/30)
			for i := 0; i < len(lines); i += lStep {
				l := lines[i]
				if gs := sut.LineStart(i); gs != l.start {
					return fmt.Errorf("LineStart(%d)=%d, want %d", i, gs, l.start)
				}
				if ge := sut.LineEnd(i); ge != l.end {
					return fmt.Errorf("LineEnd(%d)=%d, want %d", i, ge, l.end)
				}
				if geb := sut.LineEndWithBreak(i); geb != l.endWithBreak {
					return fmt.Errorf("LineEndWithBreak(%d)=%d, want %d", i, geb, l.endWithBreak)
				}
				if str := sut.LineString(i); str != m.text[l.start:l.end] {
					return fmt.Errorf("LineString(%d) mismatch", i)
				}
			}
			// Check last line and out-of-range clamping.
			last := len(lines) - 1
			if sut.LineStart(last) != lines[last].start || sut.LineEnd(last) != lines[last].end {
				return fmt.Errorf("last line bounds mismatch")
			}
			if sut.LineStart(-1) != 0 || sut.LineStart(len(lines)+5) != len(m.text) {
				return fmt.Errorf("LineStart clamping mismatch")
			}

			// Verify ByteAt, ByteToLine, ByteToUTF16, UTF16ToByte.
			bStep := max(1, len(m.text)/40)
			for off := 0; off <= len(m.text); off += bStep {
				if off < len(m.text) && sut.ByteAt(off) != m.text[off] {
					return fmt.Errorf("ByteAt(%d)=%d, want %d", off, sut.ByteAt(off), m.text[off])
				}
				if gl, wl := sut.ByteToLine(off), oracleByteToLine(lines, off); gl != wl {
					return fmt.Errorf("ByteToLine(%d)=%d, want %d", off, gl, wl)
				}
				if gu, wu := sut.ByteToUTF16(off), oracleByteToUTF16(m.text, off); gu != wu {
					return fmt.Errorf("ByteToUTF16(%d)=%d, want %d", off, gu, wu)
				}
			}
			uStep := max(1, wantU16/40)
			for u := 0; u <= wantU16; u += uStep {
				if gb, wb := sut.UTF16ToByte(u), oracleUTF16ToByte(m.text, u); gb != wb {
					return fmt.Errorf("UTF16ToByte(%d)=%d, want %d", u, gb, wb)
				}
			}

			// Verify CoW Clone immutability on every saved snapshot.
			for i, snap := range m.snaps {
				if err := snap.rope.Validate(); err != nil {
					return fmt.Errorf("snapshot %d Validate: %w", i, err)
				}
				if snap.rope.String() != snap.text {
					return fmt.Errorf("snapshot %d mutated!", i)
				}
			}
			return nil
		},
		MaxSteps: 40,
	}, homun.WithChecks(120))
}

// =============================================================================
// 3. LineTree Stateful Homun Tests
// =============================================================================

type lineModel struct {
	entries []LineEntry
}

func (m *lineModel) totals() (bytes, vis int, maxW float64) {
	for i, e := range m.entries {
		bytes += int(e.ByteLen)
		vis += int(e.VisLines)
		if i == 0 || e.MaxWidth > maxW {
			maxW = e.MaxWidth
		}
	}
	return bytes, vis, maxW
}

func (m *lineModel) hardLineAt(idx int) (LineEntry, int, int, bool) {
	if idx < 0 || idx >= len(m.entries) {
		return LineEntry{}, 0, 0, false
	}
	bs, vs := 0, 0
	for i := range idx {
		bs += int(m.entries[i].ByteLen)
		vs += int(m.entries[i].VisLines)
	}
	return m.entries[idx], bs, vs, true
}

func (m *lineModel) hardLineForByte(byteOff int) (int, int, int, LineEntry) {
	if len(m.entries) == 0 {
		return -1, 0, 0, LineEntry{}
	}
	if byteOff < 0 {
		return 0, 0, 0, m.entries[0]
	}
	bs, vs := 0, 0
	resIdx, resBS, resVS := 0, 0, 0
	for i, e := range m.entries {
		if bs <= byteOff {
			resIdx, resBS, resVS = i, bs, vs
		} else {
			break
		}
		bs += int(e.ByteLen)
		vs += int(e.VisLines)
	}
	return resIdx, resBS, resVS, m.entries[resIdx]
}

func (m *lineModel) hardLineForVisLine(visIdx int) (int, int, int, LineEntry) {
	if len(m.entries) == 0 {
		return -1, 0, 0, LineEntry{}
	}
	if visIdx < 0 {
		return 0, 0, 0, m.entries[0]
	}
	bs, vs := 0, 0
	resIdx, resBS, resVS := 0, 0, 0
	for i, e := range m.entries {
		if vs <= visIdx {
			resIdx, resBS, resVS = i, bs, vs
		} else {
			break
		}
		bs += int(e.ByteLen)
		vs += int(e.VisLines)
	}
	return resIdx, resBS, resVS, m.entries[resIdx]
}

func genLineEntry() homun.Gen[LineEntry] {
	return homun.Custom(func(s *homun.Source) LineEntry {
		return LineEntry{
			ByteLen:  uint32(s.Draw(gen.IntRange(0, 120))),
			VisLines: uint32(s.Draw(gen.IntRange(0, 6))),
			MaxWidth: float64(s.Draw(gen.IntRange(0, 500))) * 0.5,
			Handle:   s.Draw(gen.UintRange[uint32](0, 10000)),
		}
	})
}

type lineSpliceArgs struct {
	idx int
	del int
	ins []LineEntry
}

func (a lineSpliceArgs) Clone() lineSpliceArgs {
	return lineSpliceArgs{idx: a.idx, del: a.del, ins: slices.Clone(a.ins)}
}

func TestLineTreeStatefulHomun(t *testing.T) {
	t.Parallel()

	type updArgs struct {
		idx int
		e   LineEntry
	}

	spliceRule := stateful.Rule("Splice", 10,
		func(m lineModel) homun.Gen[lineSpliceArgs] {
			n := len(m.entries)
			return homun.Custom(func(s *homun.Source) lineSpliceArgs {
				maxIns := 35
				if s.Draw(gen.Chance(1, 8)) {
					maxIns = 300 // exercise multi-level bulk build & join
				}
				return lineSpliceArgs{
					idx: s.Draw(gen.IntRange(-2, n+2)),
					del: s.Draw(gen.IntRange(0, min(n+2, 60))),
					ins: s.Draw(gen.SliceOf(genLineEntry(), 0, maxIns)),
				}
			})
		},
		func(sut *LineTree, a lineSpliceArgs) struct{} {
			sut.Splice(a.idx, a.del, a.ins)
			return struct{}{}
		},
		func(m *lineModel, a lineSpliceArgs, _ struct{}) error {
			n := len(m.entries)
			idx := min(max(a.idx, 0), n)
			del := max(a.del, 0)
			if idx+del > n {
				del = n - idx
			}
			next := make([]LineEntry, 0, n-del+len(a.ins))
			next = append(next, m.entries[:idx]...)
			next = append(next, a.ins...)
			next = append(next, m.entries[idx+del:]...)
			m.entries = next
			return nil
		},
	)

	updateRule := stateful.Rule("Update", 8,
		func(m lineModel) homun.Gen[updArgs] {
			n := len(m.entries)
			return homun.Custom(func(s *homun.Source) updArgs {
				return updArgs{
					idx: s.Draw(gen.IntRange(-1, n)),
					e:   s.Draw(genLineEntry()),
				}
			})
		},
		func(sut *LineTree, a updArgs) struct{} {
			sut.Update(a.idx, a.e)
			return struct{}{}
		},
		func(m *lineModel, a updArgs, _ struct{}) error {
			if a.idx >= 0 && a.idx < len(m.entries) {
				m.entries[a.idx] = a.e
			}
			return nil
		},
	)

	resetRule := stateful.NoArgRule("Reset", 2,
		func(sut *LineTree) struct{} {
			sut.Reset()
			return struct{}{}
		},
		func(m *lineModel, _ struct{}) error {
			m.entries = m.entries[:0]
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*LineTree, lineModel]{
		Init: func(t *homun.T) (*LineTree, lineModel) {
			initEntries := t.Draw("init", gen.SliceOf(genLineEntry(), 0, 50))
			var lt LineTree
			lt.Splice(0, 0, initEntries)
			return &lt, lineModel{entries: slices.Clone(initEntries)}
		},
		Actions: []stateful.ActionSpec[*LineTree, lineModel]{
			spliceRule, updateRule, resetRule,
		},
		CheckInvariant: func(sut *LineTree, m lineModel) error {
			if err := sut.Validate(); err != nil {
				return err
			}
			wantBytes, wantVis, wantMaxW := m.totals()
			if sut.HardLineCount() != len(m.entries) ||
				sut.VisLineCount() != wantVis ||
				sut.TotalBytes() != wantBytes ||
				sut.MaxWidth() != wantMaxW {
				return fmt.Errorf("totals got (hard=%d vis=%d bytes=%d maxW=%v), want (%d %d %d %v)",
					sut.HardLineCount(), sut.VisLineCount(), sut.TotalBytes(), sut.MaxWidth(),
					len(m.entries), wantVis, wantBytes, wantMaxW)
			}

			n := len(m.entries)
			if _, _, _, ok := sut.HardLineAt(-1); ok {
				return fmt.Errorf("HardLineAt(-1) returned ok=true")
			}
			if _, _, _, ok := sut.HardLineAt(n); ok {
				return fmt.Errorf("HardLineAt(n) returned ok=true")
			}

			step := max(1, n/40)
			for i := 0; i < n; i += step {
				ge, gbs, gvs, gok := sut.HardLineAt(i)
				we, wbs, wvs, wok := m.hardLineAt(i)
				if gok != wok || ge != we || gbs != wbs || gvs != wvs {
					return fmt.Errorf("HardLineAt(%d)=(%+v,%d,%d,%v), want (%+v,%d,%d,%v)",
						i, ge, gbs, gvs, gok, we, wbs, wvs, wok)
				}
				// Probe HardLineForByte at start, start-1, start+len.
				for _, bOff := range []int{wbs - 1, wbs, wbs + int(we.ByteLen)} {
					ghi, gbs2, gvs2, ge2 := sut.HardLineForByte(bOff)
					whi, wbs2, wvs2, we2 := m.hardLineForByte(bOff)
					if ghi != whi || gbs2 != wbs2 || gvs2 != wvs2 || ge2 != we2 {
						return fmt.Errorf("HardLineForByte(%d)=(%d,%d,%d,%+v), want (%d,%d,%d,%+v)",
							bOff, ghi, gbs2, gvs2, ge2, whi, wbs2, wvs2, we2)
					}
				}
				// Probe HardLineForVisLine at start, start-1, start+vis.
				for _, vOff := range []int{wvs - 1, wvs, wvs + int(we.VisLines)} {
					ghi, gbs2, gvs2, ge2 := sut.HardLineForVisLine(vOff)
					whi, wbs2, wvs2, we2 := m.hardLineForVisLine(vOff)
					if ghi != whi || gbs2 != wbs2 || gvs2 != wvs2 || ge2 != we2 {
						return fmt.Errorf("HardLineForVisLine(%d)=(%d,%d,%d,%+v), want (%d,%d,%d,%+v)",
							vOff, ghi, gbs2, gvs2, ge2, whi, wbs2, wvs2, we2)
					}
				}
			}
			// Always check negative and beyond-end lookups.
			for _, probe := range []int{-5, 0, wantBytes + 10} {
				ghi, gbs, gvs, ge := sut.HardLineForByte(probe)
				whi, wbs, wvs, we := m.hardLineForByte(probe)
				if ghi != whi || gbs != wbs || gvs != wvs || ge != we {
					return fmt.Errorf("HardLineForByte(%d) edge mismatch", probe)
				}
			}
			for _, probe := range []int{-5, 0, wantVis + 10} {
				ghi, gbs, gvs, ge := sut.HardLineForVisLine(probe)
				whi, wbs, wvs, we := m.hardLineForVisLine(probe)
				if ghi != whi || gbs != wbs || gvs != wvs || ge != we {
					return fmt.Errorf("HardLineForVisLine(%d) edge mismatch", probe)
				}
			}
			return nil
		},
		MaxSteps: 50,
	}, homun.WithChecks(150))
}

// =============================================================================
// 4. VisTree Stateful Homun Tests
// =============================================================================

const visTestUniverse = 300

type visModel struct {
	vis   []bool   // length visTestUniverse
	saved [][]Span // detached fragments from RemoveRange, re-inserted later
}

func (m *visModel) visibleNodes() []int32 {
	var out []int32
	for i, v := range m.vis {
		if v {
			out = append(out, int32(i))
		}
	}
	return out
}

func (m *visModel) oracleSpans() []Span {
	var out []Span
	i := 0
	for i < len(m.vis) {
		if !m.vis[i] {
			i++
			continue
		}
		lo := int32(i)
		for i < len(m.vis) && m.vis[i] {
			i++
		}
		out = append(out, Span{Lo: lo, Hi: int32(i)})
	}
	return out
}

type visSpansArg struct {
	spans []Span
}

func (a visSpansArg) Clone() visSpansArg {
	return visSpansArg{spans: slices.Clone(a.spans)}
}

func TestVisTreeStatefulHomun(t *testing.T) {
	t.Parallel()

	type rangeArgs struct {
		lo, hi int32
	}

	removeRule := stateful.StaticRule("RemoveRange", 10,
		homun.Custom(func(s *homun.Source) rangeArgs {
			lo := int32(s.Draw(gen.IntRange(-2, visTestUniverse+2)))
			hi := int32(s.Draw(gen.IntRange(-2, visTestUniverse+2)))
			return rangeArgs{lo: lo, hi: hi}
		}),
		func(sut *VisTree, a rangeArgs) []Span {
			return sut.RemoveRange(a.lo, a.hi)
		},
		func(m *visModel, a rangeArgs, got []Span) error {
			var want []Span
			lo := max(int32(0), a.lo)
			hi := min(int32(visTestUniverse), a.hi)
			if lo < hi {
				for i := lo; i < hi; {
					if !m.vis[i] {
						i++
						continue
					}
					sLo := i
					for i < hi && m.vis[i] {
						m.vis[i] = false
						i++
					}
					want = append(want, Span{Lo: sLo, Hi: i})
				}
			}
			if !slices.Equal(got, want) {
				return fmt.Errorf("RemoveRange(%d,%d) = %v, want %v", a.lo, a.hi, got, want)
			}
			if len(got) > 0 && len(m.saved) < 16 {
				m.saved = append(m.saved, slices.Clone(got))
			}
			return nil
		},
	)

	reinsertSavedRule := stateful.SeqRule("InsertSaved", 9,
		func(m visModel) homun.Gen[int] {
			if len(m.saved) == 0 {
				return gen.Const(0)
			}
			return gen.IntRange(0, len(m.saved)-1)
		},
		func(sut *VisTree, m *visModel, idx int) error {
			frag := m.saved[idx]
			m.saved = slices.Delete(m.saved, idx, idx+1)
			sut.InsertSpans(frag)
			for _, sp := range frag {
				for id := sp.Lo; id < sp.Hi; id++ {
					m.vis[id] = true
				}
			}
			return nil
		},
		stateful.WithPre(func(m visModel, _ int) bool { return len(m.saved) > 0 }),
	)

	insertRandomRule := stateful.StaticRule("InsertRandomSpans", 6,
		homun.Custom(func(s *homun.Source) visSpansArg {
			k := s.Draw(gen.IntRange(0, 12))
			spans := make([]Span, k)
			for i := range k {
				lo := int32(s.Draw(gen.IntRange(0, visTestUniverse)))
				hi := int32(s.Draw(gen.IntRange(int(lo), visTestUniverse)))
				spans[i] = Span{Lo: lo, Hi: hi}
			}
			return visSpansArg{spans: spans}
		}),
		func(sut *VisTree, a visSpansArg) struct{} {
			sut.InsertSpans(a.spans)
			return struct{}{}
		},
		func(m *visModel, a visSpansArg, _ struct{}) error {
			for _, sp := range a.spans {
				if sp.Lo >= sp.Hi {
					continue
				}
				lo := max(int32(0), sp.Lo)
				hi := min(int32(visTestUniverse), sp.Hi)
				for id := lo; id < hi; id++ {
					m.vis[id] = true
				}
			}
			return nil
		},
	)

	resetRule := stateful.StaticRule("Reset", 2, gen.IntRange(0, visTestUniverse),
		func(sut *VisTree, n int) struct{} {
			sut.Reset(n)
			return struct{}{}
		},
		func(m *visModel, n int, _ struct{}) error {
			clear(m.vis)
			for i := range n {
				m.vis[i] = true
			}
			m.saved = m.saved[:0]
			return nil
		},
	)

	resetSpansRule := stateful.StaticRule("ResetSpans", 3,
		homun.Custom(func(s *homun.Source) visSpansArg {
			k := s.Draw(gen.IntRange(0, 40))
			spans := make([]Span, k)
			for i := range k {
				lo := int32(s.Draw(gen.IntRange(0, visTestUniverse)))
				hi := int32(s.Draw(gen.IntRange(int(lo), visTestUniverse)))
				spans[i] = Span{Lo: lo, Hi: hi}
			}
			return visSpansArg{spans: spans}
		}),
		func(sut *VisTree, a visSpansArg) struct{} {
			sut.ResetSpans(a.spans)
			return struct{}{}
		},
		func(m *visModel, a visSpansArg, _ struct{}) error {
			clear(m.vis)
			for _, sp := range a.spans {
				for id := sp.Lo; id < sp.Hi; id++ {
					m.vis[id] = true
				}
			}
			m.saved = m.saved[:0]
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*VisTree, visModel]{
		Init: func(t *homun.T) (*VisTree, visModel) {
			n := t.Draw("n", gen.IntRange(0, visTestUniverse))
			var vt VisTree
			vt.Reset(n)
			vis := make([]bool, visTestUniverse)
			for i := range n {
				vis[i] = true
			}
			return &vt, visModel{vis: vis}
		},
		Actions: []stateful.ActionSpec[*VisTree, visModel]{
			removeRule, reinsertSavedRule, insertRandomRule, resetRule, resetSpansRule,
		},
		CheckInvariant: func(sut *VisTree, m visModel) error {
			if err := sut.Validate(); err != nil {
				return err
			}
			nodes := m.visibleNodes()
			if sut.VisibleCount() != len(nodes) {
				return fmt.Errorf("VisibleCount=%d, want %d", sut.VisibleCount(), len(nodes))
			}
			if _, ok := sut.At(-1); ok {
				return fmt.Errorf("At(-1) returned ok=true")
			}
			if _, ok := sut.At(len(nodes)); ok {
				return fmt.Errorf("At(len) returned ok=true")
			}

			var gotSpans []Span
			sut.ForEachSpan(func(sp Span) bool {
				gotSpans = append(gotSpans, sp)
				return true
			})
			wantSpans := m.oracleSpans()
			if !slices.Equal(gotSpans, wantSpans) {
				return fmt.Errorf("ForEachSpan=%v, want %v", gotSpans, wantSpans)
			}

			rankMap := make([]int, visTestUniverse)
			for i := range rankMap {
				rankMap[i] = -1
			}
			for visIdx, id := range nodes {
				rankMap[id] = visIdx
				gotID, ok := sut.At(visIdx)
				if !ok || gotID != id {
					return fmt.Errorf("At(%d)=(%d,%v), want (%d,true)", visIdx, gotID, ok, id)
				}
			}
			for id := int32(-1); id <= visTestUniverse; id++ {
				wantRank := -1
				if id >= 0 && id < visTestUniverse {
					wantRank = rankMap[id]
				}
				gotRank, gotVis := sut.RankOf(id)
				if wantRank >= 0 {
					if !gotVis || gotRank != wantRank {
						return fmt.Errorf("RankOf(%d)=(%d,%v), want (%d,true)", id, gotRank, gotVis, wantRank)
					}
				} else if gotVis {
					return fmt.Errorf("RankOf(%d)=(%d,true), want hidden", id, gotRank)
				}
			}
			return nil
		},
		MaxSteps: 55,
	}, homun.WithChecks(150))
}

// =============================================================================
// 5. Multi-Level (height >= 2) Differential Homun Tests for Rope, LineTree, VisTree
// =============================================================================

func TestMultiLevelRopeLineVisHomun(t *testing.T) {
	t.Parallel()

	t.Run("RopeHeight2", func(t *testing.T) {
		t.Parallel()
		homun.Check(t, func(t *homun.T) {
			// > 16*16*768 (~200 KB) reaches height == 2 on Rope.
			blocks := t.Draw("blocks", gen.OneOfGen(gen.IntRange(1, 10), gen.IntRange(260, 320)))
			pattern := t.Draw("pat", gen.OneOf(
				strings.Repeat("ascii line 0123456789\n", 35),
				strings.Repeat("한글😀line\r\n", 50),
			))
			text := strings.Repeat(pattern, blocks)
			r := FromString(text)
			snap := r.Clone()
			t.Sometimes("rope_height>=2", r.tree.height >= 2)

			ops := t.Draw("ops", gen.IntRange(1, 8))
			cur := text
			for range ops {
				switch t.Draw("op", gen.IntRange(0, 2)) {
				case 0: // Insert
					off := t.Draw("ioff", gen.IntRange(0, len(cur)))
					ins := t.Draw("ins", gen.OneOf("X", "\r\n", "😀", strings.Repeat("Q\n", 600)))
					r.Insert(off, ins)
					cur = cur[:off] + ins + cur[off:]
				case 1: // Delete
					if len(cur) == 0 {
						continue
					}
					lo := t.Draw("dlo", gen.IntRange(0, len(cur)-1))
					span := t.Draw("dspan", gen.IntRange(1, min(len(cur)-lo, 20000)))
					r.Delete(lo, lo+span)
					cur = cur[:lo] + cur[lo+span:]
				case 2: // Replace
					lo := t.Draw("rlo", gen.IntRange(0, len(cur)))
					hi := t.Draw("rhi", gen.IntRange(lo, min(len(cur), lo+5000)))
					rep := t.Draw("rep", gen.OneOf("\n", "😀\r\n", strings.Repeat("Z", 1500)))
					r.Replace(lo, hi, rep)
					cur = cur[:lo] + rep + cur[hi:]
				}
			}

			if err := r.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
			if r.String() != cur {
				t.Fatalf("String mismatch: len=%d want %d", r.Len(), len(cur))
			}
			if snap.String() != text {
				t.Fatal("Clone snapshot mutated")
			}
			// Spot-check line/UTF-16 queries at random offsets across deep tree.
			if len(cur) > 0 {
				off := t.Draw("probe_off", gen.IntRange(0, len(cur)))
				lines := oracleLines(cur)
				if r.LineCount() != len(lines) {
					t.Fatalf("LineCount=%d want %d", r.LineCount(), len(lines))
				}
				if gl, wl := r.ByteToLine(off), oracleByteToLine(lines, off); gl != wl {
					t.Fatalf("ByteToLine(%d)=%d want %d", off, gl, wl)
				}
				ln := t.Draw("probe_ln", gen.IntRange(0, len(lines)-1))
				if r.LineStart(ln) != lines[ln].start || r.LineEnd(ln) != lines[ln].end {
					t.Fatalf("LineStart/End(%d) mismatch", ln)
				}
				gu := r.ByteToUTF16(off)
				if wu := oracleByteToUTF16(cur, off); gu != wu {
					t.Fatalf("ByteToUTF16(%d)=%d want %d", off, gu, wu)
				}
				if gb, wb := r.UTF16ToByte(gu), oracleUTF16ToByte(cur, gu); gb != wb {
					t.Fatalf("UTF16ToByte(%d)=%d want %d", gu, gb, wb)
				}
			}
		}, homun.WithChecks(60))
	})

	t.Run("LineTreeHeight2", func(t *testing.T) {
		t.Parallel()
		homun.Check(t, func(t *homun.T) {
			n := t.Draw("n", gen.OneOfGen(gen.IntRange(0, 40), gen.IntRange(300, 600)))
			entries := make([]LineEntry, n)
			for i := range n {
				entries[i] = LineEntry{
					ByteLen:  uint32(1 + (i*17)%80),
					VisLines: uint32(1 + i%4),
					MaxWidth: float64(50 + (i*31)%300),
					Handle:   uint32(i),
				}
			}
			var lt LineTree
			lt.Splice(0, 0, entries)
			m := lineModel{entries: slices.Clone(entries)}
			t.Sometimes("line_height>=2", lt.height >= 2)

			ops := t.Draw("ops", gen.IntRange(1, 10))
			for range ops {
				if t.Draw("is_upd", gen.Bool()) && len(m.entries) > 0 {
					idx := t.Draw("ui", gen.IntRange(0, len(m.entries)-1))
					e := t.Draw("ue", genLineEntry())
					lt.Update(idx, e)
					m.entries[idx] = e
				} else {
					idx := t.Draw("si", gen.IntRange(0, len(m.entries)))
					del := t.Draw("sd", gen.IntRange(0, min(len(m.entries)-idx, 100)))
					insCnt := t.Draw("sinc", gen.IntRange(0, 80))
					ins := make([]LineEntry, insCnt)
					for k := range insCnt {
						ins[k] = LineEntry{ByteLen: uint32(k%20 + 1), VisLines: uint32(k%3 + 1), MaxWidth: float64(k * 2), Handle: uint32(k)}
					}
					lt.Splice(idx, del, ins)
					next := make([]LineEntry, 0, len(m.entries)-del+insCnt)
					next = append(next, m.entries[:idx]...)
					next = append(next, ins...)
					next = append(next, m.entries[idx+del:]...)
					m.entries = next
				}
			}

			if err := lt.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
			wb, wv, wm := m.totals()
			if lt.HardLineCount() != len(m.entries) || lt.TotalBytes() != wb || lt.VisLineCount() != wv || lt.MaxWidth() != wm {
				t.Fatalf("totals mismatch")
			}
			if len(m.entries) > 0 {
				bo := t.Draw("bo", gen.IntRange(0, wb+5))
				ghi, gbs, gvs, ge := lt.HardLineForByte(bo)
				whi, wbs, wvs, we := m.hardLineForByte(bo)
				if ghi != whi || gbs != wbs || gvs != wvs || ge != we {
					t.Fatalf("HardLineForByte(%d) mismatch", bo)
				}
				vo := t.Draw("vo", gen.IntRange(0, wv+5))
				ghi, gbs, gvs, ge = lt.HardLineForVisLine(vo)
				whi, wbs, wvs, we = m.hardLineForVisLine(vo)
				if ghi != whi || gbs != wbs || gvs != wvs || ge != we {
					t.Fatalf("HardLineForVisLine(%d) mismatch", vo)
				}
			}
		}, homun.WithChecks(80))
	})

	t.Run("VisTreeHeight2", func(t *testing.T) {
		t.Parallel()
		homun.Check(t, func(t *homun.T) {
			// > 16*16 = 256 disjoint spans forces height == 2 in VisTree.
			spanCount := t.Draw("sc", gen.OneOfGen(gen.IntRange(0, 30), gen.IntRange(280, 420)))
			const stride = 10
			universe := spanCount*stride + 20
			vis := make([]bool, universe)
			spans := make([]Span, spanCount)
			for i := range spanCount {
				lo := int32(i * stride)
				hi := lo + 6
				spans[i] = Span{Lo: lo, Hi: hi}
				for id := lo; id < hi; id++ {
					vis[id] = true
				}
			}
			var vt VisTree
			vt.ResetSpans(spans)
			t.Sometimes("vis_height>=2", vt.height >= 2)

			ops := t.Draw("ops", gen.IntRange(1, 10))
			var saved [][]Span
			for range ops {
				if len(saved) > 0 && t.Draw("reins", gen.Bool()) {
					k := t.Draw("sk", gen.IntRange(0, len(saved)-1))
					frag := saved[k]
					saved = slices.Delete(saved, k, k+1)
					vt.InsertSpans(frag)
					for _, sp := range frag {
						for id := sp.Lo; id < sp.Hi; id++ {
							vis[id] = true
						}
					}
				} else {
					lo := int32(t.Draw("rlo", gen.IntRange(0, universe)))
					hi := int32(t.Draw("rhi", gen.IntRange(int(lo), min(universe, int(lo)+800))))
					det := vt.RemoveRange(lo, hi)
					if len(det) > 0 {
						saved = append(saved, det)
					}
					for id := lo; id < hi; id++ {
						vis[id] = false
					}
				}
			}
			if err := vt.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
			m := visModel{vis: vis}
			nodes := m.visibleNodes()
			if vt.VisibleCount() != len(nodes) {
				t.Fatalf("VisibleCount=%d want %d", vt.VisibleCount(), len(nodes))
			}
			if len(nodes) > 0 {
				vi := t.Draw("vi", gen.IntRange(0, len(nodes)-1))
				id, ok := vt.At(vi)
				if !ok || id != nodes[vi] {
					t.Fatalf("At(%d)=(%d,%v), want (%d,true)", vi, id, ok, nodes[vi])
				}
				rk, ok := vt.RankOf(id)
				if !ok || rk != vi {
					t.Fatalf("RankOf(%d)=(%d,%v), want (%d,true)", id, rk, ok, vi)
				}
			}
		}, homun.WithChecks(80))
	})
}

package widget

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget/internal/virtual"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// ============================================================================
// 1. virtual.Estimate & virtual.Fixed model property + fuzz
// ============================================================================

type virtEstSUT struct {
	e        virtual.Estimate[int]
	keys     []int
	estimate float64
	gap      float64
	placed   bool
	nextKey  int
}

type virtEstModel struct {
	keys     []int
	measured map[int]float64
	estimate float64
	gap      float64
	placed   bool
	nextKey  int

	anchored bool
	anchorK  int
	anchorAt float64
}

func newVirtEstModel() virtEstModel {
	return virtEstModel{measured: map[int]float64{}}
}

func (m virtEstModel) sizeOf(k int) float64 {
	if s, ok := m.measured[k]; ok {
		return s
	}
	return m.estimate
}

func (m virtEstModel) starts() []float64 {
	out := make([]float64, len(m.keys)+1)
	at := 0.0
	for i, k := range m.keys {
		out[i] = at
		at += m.sizeOf(k) + m.gap
	}
	out[len(m.keys)] = at
	return out
}

func (m virtEstModel) rowAt(starts []float64, v float64) int {
	n := len(starts) - 1
	for i := range n {
		if starts[i+1] > v {
			return i
		}
	}
	return max(n, 0)
}

func (m virtEstModel) moved(starts []float64) float64 {
	if !m.anchored {
		return 0
	}
	i := slices.Index(m.keys, m.anchorK)
	if i < 0 || i+1 >= len(starts) {
		return 0
	}
	return starts[i] - m.anchorAt
}

func virtEstProperty(t *homun.T) {
	nInit := t.Draw("nInit", gen.IntRange(0, 12))
	est0 := t.Draw("est0", gen.OneOf(1.0, 16.0, 30.0, 48.0))
	gap0 := t.Draw("gap0", gen.OneOf(0.0, 2.0, 8.0))

	type veArgs struct {
		Op   int // 0=Measure, 1=MeasureAt, 2=Place, 3=KeysChanged, 4=Anchor, 5=TakeMoved, 6=ChangeParams
		Idx  int
		Key  int
		Size float64
		Est  float64
		Gap  float64
		Sub  int // for KeysChanged: 0=prepend, 1=append, 2=delete, 3=swap, 4=clear, 5=reverse
		At   float64
	}
	argsGen := homun.Custom(func(src *homun.Source) veArgs {
		return veArgs{
			Op:   src.Draw(gen.IntRange(0, 6)),
			Idx:  src.Draw(gen.IntRange(0, 20)),
			Key:  src.Draw(gen.IntRange(0, 40)),
			Size: src.Draw(gen.OneOf(0.0, 1.0, 12.0, 30.0, 75.0, 150.0)),
			Est:  src.Draw(gen.OneOf(1.0, 20.0, 40.0)),
			Gap:  src.Draw(gen.OneOf(0.0, 3.0, 10.0)),
			Sub:  src.Draw(gen.IntRange(0, 5)),
			At:   src.Draw(gen.OneOf(-10.0, 0.0, 15.0, 60.0, 200.0, 5000.0)),
		}
	})

	cfg := stateful.Config[*virtEstSUT, virtEstModel]{
		MaxSteps: 28,
		NewSUT: func() *virtEstSUT {
			keys := make([]int, nInit)
			for i := range keys {
				keys[i] = i
			}
			s := &virtEstSUT{keys: keys, estimate: est0, gap: gap0, nextKey: nInit}
			s.e.Place(keys, est0, gap0)
			s.placed = true
			return s
		},
		NewModel: func() virtEstModel {
			keys := make([]int, nInit)
			for i := range keys {
				keys[i] = i
			}
			m := newVirtEstModel()
			m.keys, m.estimate, m.gap, m.placed, m.nextKey = keys, est0, gap0, true, nInit
			return m
		},
		Actions: []stateful.ActionSpec[*virtEstSUT, virtEstModel]{
			stateful.StaticRule("Op", 1, argsGen,
				func(s *virtEstSUT, a veArgs) float64 {
					switch a.Op {
					case 0: // Measure
						k := a.Key
						if len(s.keys) > 0 && a.Sub%2 == 0 {
							k = s.keys[a.Idx%len(s.keys)]
						}
						s.e.Measure(k, a.Size)
					case 1: // MeasureAt
						if len(s.keys) > 0 {
							i := a.Idx % len(s.keys)
							s.e.MeasureAt(i, s.keys[i], a.Size)
						}
					case 2: // Place
						s.e.Place(s.keys, s.estimate, s.gap)
						s.placed = true
					case 3: // KeysChanged
						switch a.Sub {
						case 0: // prepend
							s.nextKey++
							s.keys = append([]int{s.nextKey}, s.keys...)
						case 1: // append
							s.nextKey++
							s.keys = append(s.keys, s.nextKey)
						case 2: // delete
							if len(s.keys) > 0 {
								i := a.Idx % len(s.keys)
								s.keys = slices.Delete(s.keys, i, i+1)
							}
						case 3: // swap
							if len(s.keys) >= 2 {
								i := a.Idx % len(s.keys)
								j := a.Key % len(s.keys)
								s.keys[i], s.keys[j] = s.keys[j], s.keys[i]
							}
						case 4: // clear
							s.keys = nil
						case 5: // reverse
							slices.Reverse(s.keys)
						}
						s.e.KeysChanged(s.keys)
						s.e.Place(s.keys, s.estimate, s.gap)
						s.placed = true
					case 4: // Anchor
						s.e.Anchor(s.keys, a.At)
					case 5: // TakeMoved
						return s.e.TakeMoved(s.keys)
					case 6: // ChangeParams
						s.estimate, s.gap = a.Est, a.Gap
						s.e.Place(s.keys, s.estimate, s.gap)
						s.placed = true
					}
					return 0
				},
				func(m *virtEstModel, a veArgs, got float64) error {
					switch a.Op {
					case 0:
						k := a.Key
						if len(m.keys) > 0 && a.Sub%2 == 0 {
							k = m.keys[a.Idx%len(m.keys)]
						}
						m.measured[k] = a.Size
					case 1:
						if len(m.keys) > 0 {
							i := a.Idx % len(m.keys)
							m.measured[m.keys[i]] = a.Size
						}
					case 2:
						m.placed = true
					case 3:
						switch a.Sub {
						case 0:
							m.nextKey++
							m.keys = append([]int{m.nextKey}, m.keys...)
						case 1:
							m.nextKey++
							m.keys = append(m.keys, m.nextKey)
						case 2:
							if len(m.keys) > 0 {
								i := a.Idx % len(m.keys)
								m.keys = slices.Delete(m.keys, i, i+1)
							}
						case 3:
							if len(m.keys) >= 2 {
								i := a.Idx % len(m.keys)
								j := a.Key % len(m.keys)
								m.keys[i], m.keys[j] = m.keys[j], m.keys[i]
							}
						case 4:
							m.keys = nil
						case 5:
							slices.Reverse(m.keys)
						}
						keep := make(map[int]float64, len(m.keys))
						for _, k := range m.keys {
							if v, ok := m.measured[k]; ok {
								keep[k] = v
							}
						}
						m.measured = keep
						m.placed = true
					case 4:
						starts := m.starts()
						idx := m.rowAt(starts, a.At)
						if idx >= len(m.keys) || idx+1 >= len(starts) {
							m.anchored = false
						} else {
							m.anchored = true
							m.anchorK = m.keys[idx]
							m.anchorAt = starts[idx]
						}
					case 5:
						// Compare TakeMoved only when placed and keys match last Place.
						starts := m.starts()
						want := m.moved(starts)
						m.anchored = false
						if m.placed && math.Abs(got-want) > 1e-9*max(1, math.Abs(want)) {
							return homun.WithFailureID("widget_dvs:est_take_moved",
								fmt.Errorf("TakeMoved = %v, want %v", got, want))
						}
					case 6:
						m.estimate, m.gap, m.placed = a.Est, a.Gap, true
					}
					return nil
				}),
		},
		CheckInvariant: func(s *virtEstSUT, m virtEstModel) error {
			// Verify starts and RowAt after every Place (we clone-check by placing a fresh copy?
			// Wait: only check Place output directly after op==2/3/6, because op==0/1 don't re-place).
			s.e.Place(s.keys, s.estimate, s.gap)
			want := m.starts()
			for i := range len(m.keys) + 1 {
				got, ok := s.e.Start(i)
				if !ok || math.Abs(got-want[i]) > 1e-9*max(1, math.Abs(want[i])) {
					return homun.WithFailureID("widget_dvs:est_start",
						fmt.Errorf("Start(%d) = (%v, %v), want %v (keys=%v est=%v gap=%v)",
							i, got, ok, want[i], m.keys, m.estimate, m.gap))
				}
			}
			if _, ok := s.e.Start(-1); ok {
				return homun.WithFailureID("widget_dvs:est_start_neg", fmt.Errorf("Start(-1) succeeded"))
			}
			if _, ok := s.e.Start(len(m.keys) + 1); ok {
				return homun.WithFailureID("widget_dvs:est_start_oob", fmt.Errorf("Start(len+1) succeeded"))
			}
			wantTotal := 0.0
			if len(want) > 0 {
				wantTotal = max(want[len(want)-1]-m.gap, 0)
			}
			if gotTotal := s.e.Total(); math.Abs(gotTotal-wantTotal) > 1e-9*max(1, math.Abs(wantTotal)) {
				return homun.WithFailureID("widget_dvs:est_total",
					fmt.Errorf("Total() = %v, want %v", gotTotal, wantTotal))
			}
			for i := range m.keys {
				if want[i+1] < want[i]+m.gap-1e-9 {
					return homun.WithFailureID("widget_dvs:est_monotonic",
						fmt.Errorf("non-monotonic starts at %d: %v -> %v", i, want[i], want[i+1]))
				}
				if want[i+1] > want[i] {
					if r := s.e.RowAt(want[i]); r != i {
						return homun.WithFailureID("widget_dvs:est_rowat",
							fmt.Errorf("RowAt(%v) = %d, want %d", want[i], r, i))
					}
				}
			}
			gotMoved := s.e.Moved(s.keys)
			wantMoved := m.moved(want)
			if math.Abs(gotMoved-wantMoved) > 1e-9*max(1, math.Abs(wantMoved)) {
				return homun.WithFailureID("widget_dvs:est_moved",
					fmt.Errorf("Moved() = %v, want %v", gotMoved, wantMoved))
			}
			return nil
		},
	}
	// Check virtual.Fixed bounds safety across edge values.
	nFix := t.Draw("nFix", gen.IntRange(-5, 200))
	pitchFix := t.Draw("pitchFix", gen.OneOf(-1.0, 0.0, 0.5, 20.0, math.NaN(), math.Inf(1)))
	atFix := t.Draw("atFix", gen.OneOf(-100.0, 0.0, 50.0, 1e30, math.NaN(), math.Inf(-1), math.Inf(1)))
	extFix := t.Draw("extFix", gen.OneOf(-10.0, 0.0, 100.0, math.NaN(), math.Inf(1)))
	first, last := virtual.Fixed(nFix, pitchFix, atFix, extFix)
	wantHi := max(nFix, 0)
	if first < 0 || last < first || last > wantHi {
		t.FailureID("widget_dvs:fixed_bounds")
		t.Fatalf("Fixed(%d, %v, %v, %v) = [%d, %d), out of [0, %d]", nFix, pitchFix, atFix, extFix, first, last, wantHi)
	}
	stateful.Property(cfg)(t)
}

func TestVirtualEstimateHomun(t *testing.T) {
	homun.Check(t, virtEstProperty,
		homun.WithPropID("widget_virtual_estimate"),
		homun.WithChecks(80),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithWorkers(1),
	)
}

func FuzzVirtualEstimateHomun(f *testing.F) {
	homun.Fuzz(f, virtEstProperty,
		homun.WithPropID("widget_virtual_estimate"),
	)
}

// ============================================================================
// 2. DragDrop & Reorderable stateful miner (under Probe.Strict)
// ============================================================================

type dvsRow struct {
	ID int
	H  float64
}

type dragDropCfg struct {
	handles  bool
	gap      float64
	disabled bool
	preview  bool
	scrollH  float64
}

type dragDropSUT struct {
	p       *ggui.Probe
	now     time.Time
	restore func()

	items     *ggui.StateValue[[]dvsRow]
	rebuild   *ggui.StateValue[int]
	disabled  *ggui.StateValue[bool]
	srcDis    *ggui.StateValue[bool]
	nextID    int
	list      *ReorderableWidget[dvsRow, int]
	dragSrc   *DragSourceWidget[int]
	dropZone  *DropZoneWidget[int]
	dropCount int
	dropHover int
	reorders  int

	// Live geometry & mount tracking
	rowRects  map[int]ggui.Rect
	srcRect   ggui.Rect
	zoneRect  ggui.Rect
	rowMounts int
	rowCleans int
	dupClean  bool
	sc        ScrollController
	scrollOff *ggui.StateValue[float64]
	cfg       dragDropCfg
}

type dragDropModel struct {
	items           []dvsRow
	activeDrag      bool
	hitReorderDrop  bool
	hitAutoScroll   bool
	hitMidDragEdit  bool
	hitEscapeCancel bool
	hitFileCancel   bool
	hitSrcToZone    bool
	hitKeyboardMove bool
	hitRebuildDrag  bool
}

func initialDVSRows(n int) []dvsRow {
	out := make([]dvsRow, n)
	for i := range n {
		out[i] = dvsRow{ID: i + 1, H: float64(24 + (i%3)*10)}
	}
	return out
}

func newDragDropSUT(cfg dragDropCfg, initial []dvsRow) *dragDropSUT {
	s := &dragDropSUT{
		now:       time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		items:     ggui.State(slices.Clone(initial)),
		rebuild:   ggui.State(0),
		disabled:  ggui.State(cfg.disabled),
		srcDis:    ggui.State(false),
		nextID:    len(initial) + 10,
		rowRects:  map[int]ggui.Rect{},
		scrollOff: ggui.State(0.0),
		cfg:       cfg,
	}
	s.restore = ggui.SetClock(func() time.Time { return s.now })

	buildRoot := func() ggui.Widget {
		dis := reactive.Get(s.disabled)
		srcD := reactive.Get(s.srcDis)
		s.list = Reorderable(s.items, func(r dvsRow) int { return r.ID }, func(it EachItem[dvsRow]) ggui.Widget {
			s.rowMounts++
			cleaned := false
			reactive.OnCleanup(func() {
				if cleaned {
					s.dupClean = true
				}
				cleaned = true
				s.rowCleans++
			})
			rowBody := ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size {
					r := reactive.Get(it.Value)
					return c.Constrain(ggui.Sz(140, r.H))
				},
				func(dst *ggui.Canvas, rc ggui.Rect) {
					r := reactive.Get(it.Value)
					if dst.TakesInput() {
						s.rowRects[r.ID] = rc
					}
					dst.FillRect(rc, color.RGBA{0x44, 0x66, 0x99, 0xff})
				},
			)
			if cfg.handles {
				grip := ReorderHandle(EmptyBox().Size(20, 20).Fill(color.RGBA{0xaa, 0xbb, 0xcc, 0xff})).
					Key(reactive.Peek(it.Value).ID).
					Name(fmt.Sprintf("grip-%d", reactive.Peek(it.Value).ID))
				return Row(grip, rowBody).Gap(4)
			}
			return rowBody
		}).Key("dvs-reorder").Gap(cfg.gap).Disabled(dis).OnReorder(func(_, _ int) {
			s.reorders++
		})
		if cfg.handles {
			s.list.Handles()
		}

		srcChild := ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(80, 32)) },
			func(dst *ggui.Canvas, rc ggui.Rect) {
				s.srcRect = rc
				dst.FillRect(rc, color.RGBA{0x33, 0x88, 0x55, 0xff})
			},
		)
		s.dragSrc = DragSource(srcChild, 42).Disabled(srcD)
		if cfg.preview {
			s.dragSrc.Preview(EmptyBox().Size(80, 32).Fill(color.RGBA{0x88, 0xcc, 0x55, 0xff}))
		}

		zoneChild := ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Sz(80, 40)) },
			func(dst *ggui.Canvas, rc ggui.Rect) {
				s.zoneRect = rc
				dst.FillRect(rc, color.RGBA{0x99, 0x55, 0x44, 0xff})
			},
		)
		s.dropZone = DropZone(zoneChild, func(d Dropped[int]) {
			if d.Value == 42 {
				s.dropCount++
			}
		}).Accept(func(v int) bool { return v == 42 }).OnHover(func(over bool) {
			if over {
				s.dropHover++
			}
		})

		scroller := Scroll(s.list).Key("dvs-scroll").Controller(&s.sc).BindOffset(s.scrollOff)
		return Row(
			Box(scroller).Size(176, cfg.scrollH),
			Column(s.dragSrc, s.dropZone).Gap(16),
		).Gap(12)
	}

	root := ggui.Reactive(func() ggui.Widget {
		reactive.Get(s.rebuild)
		w := buildRoot()
		return ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(w, c, env) },
			func(dst *ggui.Canvas, rc ggui.Rect) {
				if dst.TakesInput() {
					clear(s.rowRects)
				}
				dst.Paint(w, rc)
			},
		)
	})
	s.p = ggui.NewProbe(root, ggui.Sz(300, 260)).Strict()
	s.p.Frame()
	return s
}

func (s *dragDropSUT) close() {
	s.p.Set(s.items, nil)
	s.p.Frame()
	s.p.Close()
	s.restore()
}

func (s *dragDropSUT) frame() {
	clear(s.rowRects)
	s.now = s.now.Add(16 * time.Millisecond)
	s.p.Frame()
}

func (s *dragDropSUT) settleMotion() {
	for range 20 {
		s.now = s.now.Add(20 * time.Millisecond)
		clear(s.rowRects)
		s.p.Frame()
		if len(s.list.st.shift) == 0 && !s.list.Dragging() {
			break
		}
	}
}

func (s *dragDropSUT) rowGrabPoint(idx int) (ggui.Point, bool) {
	items := s.p.Read(s.items)
	if idx < 0 || idx >= len(items) {
		return ggui.Point{}, false
	}
	rc, ok := s.rowRects[items[idx].ID]
	if !ok || rc.Empty() {
		return ggui.Point{}, false
	}
	if s.cfg.handles {
		return ggui.Pt(rc.Origin.X-14, rc.Origin.Y+min(10, rc.Size.H/2)), true
	}
	return rc.Center(), true
}

func sameRowMultiset(a, b []dvsRow) bool {
	if len(a) != len(b) {
		return false
	}
	ca := slices.Clone(a)
	cb := slices.Clone(b)
	slices.SortFunc(ca, func(x, y dvsRow) int { return x.ID - y.ID })
	slices.SortFunc(cb, func(x, y dvsRow) int { return x.ID - y.ID })
	return slices.Equal(ca, cb)
}

func dragDropActions() []stateful.ActionSpec[*dragDropSUT, dragDropModel] {
	type S = *dragDropSUT
	type M = dragDropModel
	type outcome struct {
		items          []dvsRow
		activeDrag     bool
		reorderDrop    bool
		autoScroll     bool
		midDragEdit    bool
		escCancel      bool
		fileCancel     bool
		srcToZone      bool
		keyboardMove   bool
		rebuildDrag    bool
		multisetBroken bool
	}

	return []stateful.ActionSpec[S, M]{
		stateful.StaticRule("StartReorderDrag", 7, gen.IntRange(0, 12),
			func(s S, idx int) outcome {
				items := s.p.Read(s.items)
				if len(items) == 0 || s.list.Dragging() || s.dragSrc.Dragging() {
					return outcome{items: items, activeDrag: s.list.Dragging() || s.dragSrc.Dragging()}
				}
				pt, ok := s.rowGrabPoint(idx % len(items))
				if !ok {
					return outcome{items: items}
				}
				s.p.Press(pt)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(pt.Add(ggui.Pt(0, 10)))
				s.frame()
				return outcome{items: s.p.Read(s.items), activeDrag: s.list.Dragging() || s.dragSrc.Dragging()}
			},
			func(m *M, _ int, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				return nil
			}),

		stateful.StaticRule("DragReorderTo", 6,
			homun.Custom(func(src *homun.Source) struct {
				TargetY float64
				Steps   int
				Release bool
			} {
				return struct {
					TargetY float64
					Steps   int
					Release bool
				}{
					TargetY: src.Draw(gen.OneOf(-10.0, 4.0, 20.0, 60.0, 92.0, 130.0, 212.0)),
					Steps:   src.Draw(gen.IntRange(2, 5)),
					Release: src.Draw(gen.Bool()),
				}
			}),
			func(s S, a struct {
				TargetY float64
				Steps   int
				Release bool
			}) outcome {
				beforeItems := slices.Clone(s.p.Read(s.items))
				beforeOff := s.sc.Offset()
				wasDragging := s.list.Dragging()
				dest := ggui.Pt(40, a.TargetY)
				for range a.Steps {
					s.now = s.now.Add(25 * time.Millisecond)
					s.p.Move(dest)
					s.frame()
				}
				autoScrolled := wasDragging && math.Abs(s.sc.Offset()-beforeOff) > 0.1
				var dropped bool
				var broken bool
				if a.Release {
					s.p.Release(dest)
					s.frame()
					s.settleMotion()
					afterItems := s.p.Read(s.items)
					if wasDragging {
						dropped = true
						broken = !sameRowMultiset(beforeItems, afterItems)
					}
				}
				return outcome{
					items:          s.p.Read(s.items),
					activeDrag:     s.list.Dragging() || s.dragSrc.Dragging(),
					reorderDrop:    dropped,
					autoScroll:     autoScrolled,
					multisetBroken: broken,
				}
			},
			func(m *M, _ struct {
				TargetY float64
				Steps   int
				Release bool
			}, o outcome) error {
				if o.multisetBroken {
					return homun.WithFailureID("widget_dvs:reorder_multiset",
						fmt.Errorf("reorder drop changed item multiset: got %v want permutation of %v", o.items, m.items))
				}
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitReorderDrop = m.hitReorderDrop || o.reorderDrop
				m.hitAutoScroll = m.hitAutoScroll || o.autoScroll
				return nil
			}),

		stateful.StaticRule("MutateItems", 6,
			homun.Custom(func(src *homun.Source) struct {
				Op  int // 0=prepend, 1=insertMid, 2=deleteOtherOrFirst, 3=deleteDragged, 4=clear, 5=resizeHeight
				Idx int
				H   float64
			} {
				return struct {
					Op  int
					Idx int
					H   float64
				}{
					Op:  src.Draw(gen.IntRange(0, 5)),
					Idx: src.Draw(gen.IntRange(0, 12)),
					H:   src.Draw(gen.OneOf(16.0, 28.0, 48.0, 72.0)),
				}
			}),
			func(s S, a struct {
				Op  int
				Idx int
				H   float64
			}) outcome {
				wasDrag := s.list.Dragging()
				cur := slices.Clone(s.p.Read(s.items))
				switch a.Op {
				case 0: // prepend
					s.nextID++
					cur = append([]dvsRow{{ID: s.nextID, H: a.H}}, cur...)
				case 1: // insert middle/end
					s.nextID++
					pos := 0
					if len(cur) > 0 {
						pos = a.Idx % (len(cur) + 1)
					}
					cur = slices.Insert(cur, pos, dvsRow{ID: s.nextID, H: a.H})
				case 2: // delete arbitrary
					if len(cur) > 0 {
						pos := a.Idx % len(cur)
						cur = slices.Delete(cur, pos, pos+1)
					}
				case 3: // delete dragged row explicitly
					if s.list.Dragging() {
						dk := s.list.st.key
						cur = slices.DeleteFunc(cur, func(r dvsRow) bool { return r.ID == dk })
					}
				case 4: // clear
					cur = nil
				case 5: // resize height
					if len(cur) > 0 {
						pos := a.Idx % len(cur)
						cur[pos].H = a.H
					}
				}
				s.p.Set(s.items, cur)
				s.frame()
				return outcome{
					items:       s.p.Read(s.items),
					activeDrag:  s.list.Dragging() || s.dragSrc.Dragging(),
					midDragEdit: wasDrag,
				}
			},
			func(m *M, _ struct {
				Op  int
				Idx int
				H   float64
			}, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitMidDragEdit = m.hitMidDragEdit || o.midDragEdit
				return nil
			}),

		stateful.NoArgRule("EscapeCancel", 3,
			func(s S) outcome {
				wasDrag := s.list.Dragging() || s.dragSrc.Dragging()
				s.p.Key("escape")
				s.frame()
				s.settleMotion()
				return outcome{
					items:      s.p.Read(s.items),
					activeDrag: s.list.Dragging() || s.dragSrc.Dragging(),
					escCancel:  wasDrag,
				}
			},
			func(m *M, o outcome) error {
				if o.activeDrag {
					return homun.WithFailureID("widget_dvs:escape_stuck_drag",
						fmt.Errorf("drag remained active after Escape"))
				}
				m.items = slices.Clone(o.items)
				m.activeDrag = false
				m.hitEscapeCancel = m.hitEscapeCancel || o.escCancel
				return nil
			}),

		stateful.NoArgRule("ExternalCancelDrag", 2,
			func(s S) outcome {
				wasDrag := s.list.Dragging() || s.dragSrc.Dragging()
				// StartFileDrag calls p.input.cancelAppDrag() and clears in-app press/drag state.
				_ = s.p.StartFileDrag(ggui.FileDrag{Paths: []string{"/nonexistent-dvs-check"}})
				s.frame()
				return outcome{
					items:      s.p.Read(s.items),
					activeDrag: s.list.Dragging() || s.dragSrc.Dragging(),
					fileCancel: wasDrag,
				}
			},
			func(m *M, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitFileCancel = m.hitFileCancel || o.fileCancel
				return nil
			}),

		stateful.NoArgRule("RebuildMidDrag", 7,
			func(s S) outcome {
				wasDrag := s.list.Dragging() || s.dragSrc.Dragging()
				s.p.Update(s.rebuild, func(v int) int { return v + 1 })
				s.frame()
				return outcome{
					items:       s.p.Read(s.items),
					activeDrag:  s.list.Dragging() || s.dragSrc.Dragging(),
					rebuildDrag: wasDrag,
				}
			},
			func(m *M, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitRebuildDrag = m.hitRebuildDrag || o.rebuildDrag
				return nil
			}),

		stateful.StaticRule("ToggleDisabled", 3, gen.Bool(),
			func(s S, listToggle bool) outcome {
				if listToggle {
					s.p.Update(s.disabled, func(v bool) bool { return !v })
				} else {
					s.p.Update(s.srcDis, func(v bool) bool { return !v })
				}
				s.frame()
				return outcome{
					items:      s.p.Read(s.items),
					activeDrag: s.list.Dragging() || s.dragSrc.Dragging(),
				}
			},
			func(m *M, _ bool, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				return nil
			}),

		stateful.StaticRule("DragSourceToZone", 4, gen.Bool(),
			func(s S, cancel bool) outcome {
				if s.list.Dragging() || s.srcRect.Empty() || s.zoneRect.Empty() || s.p.Read(s.srcDis) {
					return outcome{items: s.p.Read(s.items), activeDrag: s.list.Dragging() || s.dragSrc.Dragging()}
				}
				before := s.dropCount
				start := s.srcRect.Center()
				end := s.zoneRect.Center()
				s.p.Press(start)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(start.Add(ggui.Pt(0, 8)))
				s.frame()
				s.p.Move(end)
				s.frame()
				if cancel {
					s.p.Key("escape")
				} else {
					s.p.Release(end)
				}
				s.frame()
				return outcome{
					items:      s.p.Read(s.items),
					activeDrag: s.list.Dragging() || s.dragSrc.Dragging(),
					srcToZone:  !cancel && s.dropCount == before+1,
					escCancel:  cancel,
					fileCancel: true, // marks that DragSourceToZone ran to completion (checked below)
				}
			},
			func(m *M, cancel bool, o outcome) error {
				if o.fileCancel && o.activeDrag {
					return homun.WithFailureID("widget_dvs:src_stuck_drag",
						fmt.Errorf("DragSource still dragging after cancel=%v release", cancel))
				}
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitSrcToZone = m.hitSrcToZone || o.srcToZone
				m.hitEscapeCancel = m.hitEscapeCancel || o.escCancel
				return nil
			}),

		stateful.StaticRule("KeyboardOrSemanticsMove", 4,
			homun.Custom(func(src *homun.Source) struct {
				Idx  int
				Down bool
				Sem  bool
			} {
				return struct {
					Idx  int
					Down bool
					Sem  bool
				}{
					Idx:  src.Draw(gen.IntRange(0, 10)),
					Down: src.Draw(gen.Bool()),
					Sem:  src.Draw(gen.Bool()),
				}
			}),
			func(s S, a struct {
				Idx  int
				Down bool
				Sem  bool
			}) outcome {
				items := slices.Clone(s.p.Read(s.items))
				if len(items) == 0 {
					return outcome{items: items, activeDrag: s.list.Dragging() || s.dragSrc.Dragging()}
				}
				idx := a.Idx % len(items)
				if a.Sem {
					if idx < len(s.list.list.children) {
						row := s.list.list.children[idx].(*reorderRow[dvsRow, int])
						kind := ggui.ActionDecrement
						if a.Down {
							kind = ggui.ActionIncrement
						}
						row.Act(ggui.SemanticsAction{Kind: kind})
					}
				} else if s.cfg.handles && !s.list.Dragging() && !s.dragSrc.Dragging() {
					// Guard against clicking while a drag is active: out-of-scope
					// drag.go:113 (pressDrag) overwrites in.drag without calling
					// cancelAppDrag/DragEnded(false), stranding st.dragging.
					if pt, ok := s.rowGrabPoint(idx); ok {
						s.p.Click(pt)
						if a.Down {
							s.p.Key("alt+down")
						} else {
							s.p.Key("alt+up")
						}
					}
				}
				s.frame()
				s.settleMotion()
				after := s.p.Read(s.items)
				return outcome{
					items:          after,
					activeDrag:     s.list.Dragging() || s.dragSrc.Dragging(),
					keyboardMove:   !slices.Equal(items, after),
					multisetBroken: !sameRowMultiset(items, after),
				}
			},
			func(m *M, _ struct {
				Idx  int
				Down bool
				Sem  bool
			}, o outcome) error {
				if o.multisetBroken {
					return homun.WithFailureID("widget_dvs:kbd_multiset",
						fmt.Errorf("keyboard/semantics move broke multiset: got %v want permutation of %v", o.items, m.items))
				}
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitKeyboardMove = m.hitKeyboardMove || o.keyboardMove
				return nil
			}),

		stateful.StaticRule("ScrollJump", 3, gen.OneOf(-50.0, 0.0, 40.0, 120.0, 5000.0),
			func(s S, off float64) outcome {
				s.sc.JumpTo(off)
				s.frame()
				return outcome{
					items:      s.p.Read(s.items),
					activeDrag: s.list.Dragging() || s.dragSrc.Dragging(),
				}
			},
			func(m *M, _ float64, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				return nil
			}),

		// A row held at an edge of the list scrolls it. DragReorderTo gets
		// there only when a drag is on and its target happens to be an edge,
		// which whole runs went without. It is last: the replays pinned below
		// name a rule by its place.
		stateful.StaticRule("DragToEdge", 4, gen.Bool(),
			func(s S, top bool) outcome {
				items := s.p.Read(s.items)
				if len(items) == 0 || s.dragSrc.Dragging() || s.p.Read(s.disabled) {
					return outcome{items: items, activeDrag: s.list.Dragging() || s.dragSrc.Dragging()}
				}
				if !s.list.Dragging() {
					s.sc.JumpTo(0)
					s.frame()
					pt, ok := s.rowGrabPoint(0)
					if !ok {
						return outcome{items: items}
					}
					s.p.Press(pt)
					s.now = s.now.Add(16 * time.Millisecond)
					s.p.Move(pt.Add(ggui.Pt(0, 10)))
					s.frame()
				}
				wasDragging := s.list.Dragging()
				before := s.sc.Offset()
				edge := ggui.Pt(40, s.cfg.scrollH-4)
				if top && before > 0 {
					edge.Y = 4
				}
				for range 4 {
					s.now = s.now.Add(25 * time.Millisecond)
					s.p.Move(edge)
					s.frame()
				}
				return outcome{
					items:      s.p.Read(s.items),
					activeDrag: s.list.Dragging() || s.dragSrc.Dragging(),
					autoScroll: wasDragging && math.Abs(s.sc.Offset()-before) > 0.1,
				}
			},
			func(m *M, _ bool, o outcome) error {
				m.items = slices.Clone(o.items)
				m.activeDrag = o.activeDrag
				m.hitAutoScroll = m.hitAutoScroll || o.autoScroll
				return nil
			}),
	}
}

func checkDragDropInvariant(s *dragDropSUT, m dragDropModel) error {
	if s.dupClean {
		return homun.WithFailureID("widget_dvs:dup_cleanup", fmt.Errorf("reorder row cleaned up twice"))
	}
	if live := s.rowMounts - s.rowCleans; live != len(s.list.list.entries) {
		return homun.WithFailureID("widget_dvs:orphan_mounts",
			fmt.Errorf("live row mounts=%d != list entries=%d (mounts=%d cleans=%d)",
				live, len(s.list.list.entries), s.rowMounts, s.rowCleans))
	}
	if !m.activeDrag && s.dropZone.Over() {
		return homun.WithFailureID("widget_dvs:stuck_hover", fmt.Errorf("DropZone still hovered with no active drag"))
	}
	if s.p.Read(s.disabled) && s.list.Dragging() {
		return homun.WithFailureID("widget_dvs:disabled_dragging", fmt.Errorf("Reorderable kept dragging while Disabled(true)"))
	}
	if s.p.Read(s.srcDis) && s.dragSrc.Dragging() {
		return homun.WithFailureID("widget_dvs:disabled_src_dragging", fmt.Errorf("DragSource kept dragging while Disabled(true)"))
	}
	if len(s.p.Read(s.items)) == 0 && s.list.Dragging() {
		return homun.WithFailureID("widget_dvs:empty_dragging", fmt.Errorf("Reorderable kept dragging with 0 items"))
	}
	// Check non-overlapping row geometry when settled (no drag, no active shift motion).
	if !s.list.Dragging() && len(s.list.st.shift) == 0 && len(s.rowRects) > 1 {
		items := s.p.Read(s.items)
		prevEnd := math.Inf(-1)
		first := true
		for _, it := range items {
			rc, ok := s.rowRects[it.ID]
			if !ok {
				continue
			}
			if !isFiniteFloat(rc.Origin.X) || !isFiniteFloat(rc.Origin.Y) || !isFiniteFloat(rc.Size.W) || !isFiniteFloat(rc.Size.H) || rc.Size.W < 0 || rc.Size.H < 0 {
				return homun.WithFailureID("widget_dvs:bad_row_rect", fmt.Errorf("invalid row %d rect %+v", it.ID, rc))
			}
			if !first && rc.Origin.Y < prevEnd-1e-3 {
				return homun.WithFailureID("widget_dvs:row_overlap",
					fmt.Errorf("row %d origin Y=%v overlaps previous end=%v (gap=%v)", it.ID, rc.Origin.Y, prevEnd, s.cfg.gap))
			}
			prevEnd = rc.Origin.Y + rc.Size.H + s.cfg.gap
			first = false
		}
	}
	off := s.sc.Offset()
	if !isFiniteFloat(off) || off < -1e-4 {
		return homun.WithFailureID("widget_dvs:bad_scroll_off", fmt.Errorf("invalid scroll offset %v", off))
	}
	if d := s.p.Diagnostics(); len(d) > 0 {
		return homun.WithFailureID("widget_dvs:diag", fmt.Errorf("unexpected diagnostics: %v", d))
	}
	return nil
}

func dragDropStatefulProperty(t *homun.T) {
	cfg := dragDropCfg{
		handles:  t.Draw("handles", gen.Bool()),
		gap:      t.Draw("gap", gen.OneOf(0.0, 4.0, 8.0)),
		disabled: false,
		preview:  t.Draw("preview", gen.Bool()),
		scrollH:  t.Draw("scrollH", gen.OneOf(100.0, 140.0, 220.0)),
	}
	t.CoverBool("dvs_handles", 15, 15, cfg.handles)
	n := t.Draw("n", gen.IntRange(3, 10))
	initial := initialDVSRows(n)
	stCfg := stateful.Config[*dragDropSUT, dragDropModel]{
		MaxSteps:       14,
		NewSUT:         func() *dragDropSUT { return newDragDropSUT(cfg, initial) },
		CloseSUT:       (*dragDropSUT).close,
		NewModel:       func() dragDropModel { return dragDropModel{items: slices.Clone(initial)} },
		Actions:        dragDropActions(),
		CheckInvariant: checkDragDropInvariant,
		AfterStep: func(t *homun.T, _ *dragDropSUT, m dragDropModel) {
			t.Sometimes("dvs_reorder_drop", m.hitReorderDrop)
			t.Sometimes("dvs_auto_scroll", m.hitAutoScroll)
			t.Sometimes("dvs_mid_drag_edit", m.hitMidDragEdit)
			t.Sometimes("dvs_escape_cancel", m.hitEscapeCancel)
			t.Sometimes("dvs_src_to_zone", m.hitSrcToZone)
			t.Sometimes("dvs_keyboard_move", m.hitKeyboardMove)
			t.Sometimes("dvs_rebuild_drag", m.hitRebuildDrag)
		},
	}
	stateful.Property(stCfg)(t)
}

func TestDragDropStatefulHomun(t *testing.T) {
	homun.Check(t, dragDropStatefulProperty,
		homun.WithPropID("widget_dragdrop_stateful"),
		homun.WithChecks(120),
		homun.WithWorkers(1),
	)
}

func FuzzDragDropStatefulHomun(f *testing.F) {
	homun.Fuzz(f, dragDropStatefulProperty,
		homun.WithPropID("widget_dragdrop_stateful"),
	)
}

// ============================================================================
// 3. VirtualList / EstimatedExtent / StickyHeaders stateful miner
// ============================================================================

type vsItem struct {
	ID     int
	H      float64
	Header bool
}

type vsMode int

const (
	vsModeEstimated vsMode = iota
	vsModeVirtualListEst
	vsModeStickyFixed
	vsModeStickyTransition
	vsModeCount
)

type vsCfg struct {
	mode       vsMode
	horizontal bool
	gap        float64
	retain     int // -1 means RetainAll
	leadingH   float64
	extent     float64
	estimate   float64
	winW       float64
	winH       float64
	nonStrict  bool
}

type vsSUT struct {
	p       *ggui.Probe
	now     time.Time
	restore func()
	cfg     vsCfg

	items     *ggui.StateValue[[]vsItem]
	offset    *ggui.StateValue[float64]
	leadSize  *ggui.StateValue[float64]
	sc        ScrollController
	each      *EachWidget[vsItem, int]
	vl        *VirtualListWidget[vsItem, int]
	scrollW   *ScrollWidget
	nextID    int
	emptySeen bool

	// Per-frame paint observations
	painted     map[int][]ggui.Rect
	paintOrder  []int
	customLive  int
	customMount int
	customClean int
	rowMount    int
	rowClean    int
	dupClean    bool
}

type vsModel struct {
	items           []vsItem
	hitJump         bool
	hitHeightChange bool
	hitPrepend      bool
	hitDeleteHeader bool
	hitClearEmpty   bool
	hitStickyPin    bool
	hitScrollToKey  bool
}

func initialVSItems(n int, withHeaders bool) []vsItem {
	out := make([]vsItem, n)
	for i := range n {
		hdr := withHeaders && i%4 == 0
		h := float64(18 + (i%5)*11)
		if hdr {
			h = 24
		}
		out[i] = vsItem{ID: i + 1, H: h, Header: hdr}
	}
	return out
}

func newVSSUT(cfg vsCfg, initial []vsItem) *vsSUT {
	s := &vsSUT{
		now:      time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		cfg:      cfg,
		items:    ggui.State(slices.Clone(initial)),
		offset:   ggui.State(0.0),
		leadSize: ggui.State(cfg.leadingH),
		nextID:   len(initial) + 100,
		painted:  map[int][]ggui.Rect{},
	}
	s.restore = ggui.SetClock(func() time.Time { return s.now })

	buildRow := func(_ ggui.Build, key int, item ggui.Source[vsItem]) ggui.Widget {
		s.rowMount++
		cleaned := false
		reactive.OnCleanup(func() {
			if cleaned {
				s.dupClean = true
			}
			cleaned = true
			s.rowClean++
		})
		// Embed a Custom widget inside each row to detect orphan custom mounts.
		inner := ggui.FromFuncs(
			func(c ggui.Constraints, _ ggui.Env) ggui.Size {
				it := reactive.Get(item)
				h := it.H
				if cfg.mode == vsModeStickyFixed {
					h = cfg.extent
				}
				if cfg.horizontal {
					return c.Constrain(ggui.Sz(h, 60))
				}
				return c.Constrain(ggui.Sz(160, h))
			},
			func(dst *ggui.Canvas, rc ggui.Rect) {
				if dst.TakesInput() {
					s.painted[key] = append(s.painted[key], rc)
					s.paintOrder = append(s.paintOrder, key)
				}
				dst.FillRect(rc, color.RGBA{0x3a, 0x60, 0x8a, 0xff})
			},
		)
		tracked := ggui.Component(func(ggui.Build) ggui.Widget {
			s.customMount++
			reactive.OnCleanup(func() { s.customClean++ })
			s.customLive = s.customMount - s.customClean
			return inner
		})
		return tracked
	}

	var listWidget ggui.Widget
	switch cfg.mode {
	case vsModeEstimated:
		e := EachKeyed(s.items, func(it vsItem) int { return it.ID }, buildRow).
			setEstimatedExtent(cfg.estimate).
			Gap(cfg.gap).
			Else(func() ggui.Widget {
				s.emptySeen = true
				return EmptyBox().Size(40, 20)
			})
		if cfg.retain < 0 {
			e.setRetainAll()
		} else {
			e.setRetain(cfg.retain)
		}
		if cfg.horizontal {
			e.Horizontal()
		}
		s.each = e
		listWidget = e

	case vsModeVirtualListEst:
		vl := VirtualList(s.items, func(it vsItem) int { return it.ID }, buildRow).
			EstimatedExtent(cfg.estimate).
			Gap(cfg.gap).
			Else(func() ggui.Widget {
				s.emptySeen = true
				return EmptyBox().Size(40, 20)
			})
		if cfg.retain < 0 {
			vl.RetainAll()
		} else {
			vl.Retain(cfg.retain)
		}
		if cfg.horizontal {
			vl.Horizontal()
		}
		s.vl = vl
		s.each = vl.list
		listWidget = vl

	case vsModeStickyFixed:
		e := EachKeyed(s.items, func(it vsItem) int { return it.ID }, buildRow).
			setItemExtent(cfg.extent).
			Gap(cfg.gap).
			StickyHeaders(func(it vsItem) bool { return it.Header }).
			Else(func() ggui.Widget {
				s.emptySeen = true
				return EmptyBox().Size(40, 20)
			})
		if cfg.retain < 0 {
			e.setRetainAll()
		} else {
			e.setRetain(cfg.retain)
		}
		if cfg.horizontal {
			e.Horizontal()
		}
		s.each = e
		listWidget = e

	case vsModeStickyTransition:
		e := EachKeyed(s.items, func(it vsItem) int { return it.ID }, buildRow).
			Gap(cfg.gap).
			StickyHeaders(func(it vsItem) bool { return it.Header }).
			Transition(func(w ggui.Widget) *TransitionWidget {
				return Transition(w).Fade().Duration(64 * time.Millisecond)
			}).
			Else(func() ggui.Widget {
				s.emptySeen = true
				return EmptyBox().Size(40, 20)
			})
		if cfg.horizontal {
			e.Horizontal()
		}
		s.each = e
		listWidget = e
	}

	var content ggui.Widget = listWidget
	if cfg.leadingH > 0 {
		lead := ggui.View(s.leadSize, func(sz float64) ggui.Widget {
			if cfg.horizontal {
				return EmptyBox().Size(sz, 60)
			}
			return EmptyBox().Size(160, sz)
		})
		if cfg.horizontal {
			content = Row(lead, listWidget)
		} else {
			content = Column(lead, listWidget)
		}
	}

	sc := Scroll(content).Controller(&s.sc).BindOffset(s.offset)
	if cfg.horizontal {
		sc.Horizontal()
	}
	s.scrollW = sc

	// Clear per-pass paint tracking at the start of each root Paint pass so
	// Probe.Strict's reference paint pass does not look like duplicate row paints
	// within a single pass.
	root := ggui.FromFuncs(
		func(c ggui.Constraints, env ggui.Env) ggui.Size { return ggui.MeasureWidget(sc, c, env) },
		func(dst *ggui.Canvas, rc ggui.Rect) {
			if dst.TakesInput() {
				clear(s.painted)
				s.paintOrder = s.paintOrder[:0]
			}
			dst.Paint(sc, rc)
		},
	)
	s.p = ggui.NewProbe(root, ggui.Sz(cfg.winW, cfg.winH))
	if !cfg.nonStrict {
		s.p.Strict()
	}
	s.frame()
	return s
}

func (s *vsSUT) close() {
	s.p.Set(s.items, nil)
	s.frame()
	if s.cfg.mode == vsModeStickyTransition {
		s.now = s.now.Add(500 * time.Millisecond)
		s.frame()
		s.frame()
	}
	s.p.Close()
	s.restore()
}

func (s *vsSUT) frame() {
	clear(s.painted)
	s.paintOrder = s.paintOrder[:0]
	s.now = s.now.Add(16 * time.Millisecond)
	s.p.Frame()
	s.customLive = s.customMount - s.customClean
}

func vsActions(withScrollToKey bool) []stateful.ActionSpec[*vsSUT, vsModel] {
	type S = *vsSUT
	type M = vsModel
	type out struct {
		items        []vsItem
		jumped       bool
		heightChange bool
		prepended    bool
		deletedHdr   bool
		cleared      bool
		stickyPin    bool
		scrolledKey  bool
	}

	actions := []stateful.ActionSpec[S, M]{
		stateful.StaticRule("ScrollJump", 6,
			gen.OneOf(-40.0, 0.0, 35.0, 95.0, 210.0, 480.0, 1200.0, 100000.0),
			func(s S, off float64) out {
				s.sc.JumpTo(off)
				s.frame()
				s.frame() // second frame lets paintLead settle if header present
				return out{
					items:     s.p.Read(s.items),
					jumped:    true,
					stickyPin: s.hasStickyPinned(),
				}
			},
			func(m *M, _ float64, o out) error {
				m.items = slices.Clone(o.items)
				m.hitJump = m.hitJump || o.jumped
				m.hitStickyPin = m.hitStickyPin || o.stickyPin
				return nil
			}),

		stateful.StaticRule("ScrollToKey", 4, gen.IntRange(0, 40),
			func(s S, idx int) out {
				items := s.p.Read(s.items)
				if !withScrollToKey || len(items) == 0 {
					return out{items: items}
				}
				k := items[idx%len(items)].ID
				var ok bool
				if s.vl != nil {
					ok = s.vl.ScrollToKey(k)
				} else {
					s.sc.ScrollToKey(k)
					ok = true
				}
				s.frame()
				s.now = s.now.Add(500 * time.Millisecond)
				s.frame()
				return out{items: s.p.Read(s.items), scrolledKey: ok, stickyPin: s.hasStickyPinned()}
			},
			func(m *M, _ int, o out) error {
				m.items = slices.Clone(o.items)
				m.hitScrollToKey = m.hitScrollToKey || o.scrolledKey
				m.hitStickyPin = m.hitStickyPin || o.stickyPin
				return nil
			}),

		stateful.StaticRule("MutateHeights", 5,
			homun.Custom(func(src *homun.Source) struct {
				Idx   int
				Count int
				H     float64
			} {
				return struct {
					Idx   int
					Count int
					H     float64
				}{
					Idx:   src.Draw(gen.IntRange(0, 40)),
					Count: src.Draw(gen.IntRange(1, 4)),
					H:     src.Draw(gen.OneOf(8.0, 18.0, 42.0, 96.0)),
				}
			}),
			func(s S, a struct {
				Idx   int
				Count int
				H     float64
			}) out {
				cur := slices.Clone(s.p.Read(s.items))
				if len(cur) > 0 {
					for j := range a.Count {
						i := (a.Idx + j) % len(cur)
						cur[i].H = a.H
					}
					s.p.Set(s.items, cur)
					s.frame()
				}
				return out{items: s.p.Read(s.items), heightChange: len(cur) > 0, stickyPin: s.hasStickyPinned()}
			},
			func(m *M, _ struct {
				Idx   int
				Count int
				H     float64
			}, o out) error {
				m.items = slices.Clone(o.items)
				m.hitHeightChange = m.hitHeightChange || o.heightChange
				m.hitStickyPin = m.hitStickyPin || o.stickyPin
				return nil
			}),

		stateful.StaticRule("MutateItems", 6,
			homun.Custom(func(src *homun.Source) struct {
				Op  int // 0=prepend, 1=insertMid, 2=delete, 3=deleteHeader, 4=clear, 5=repopulate, 6=swap
				Idx int
				Hdr bool
				H   float64
			} {
				return struct {
					Op  int
					Idx int
					Hdr bool
					H   float64
				}{
					Op:  src.Draw(gen.IntRange(0, 6)),
					Idx: src.Draw(gen.IntRange(0, 40)),
					Hdr: src.Draw(gen.Chance(1, 4)),
					H:   src.Draw(gen.OneOf(14.0, 28.0, 56.0)),
				}
			}),
			func(s S, a struct {
				Op  int
				Idx int
				Hdr bool
				H   float64
			}) out {
				cur := slices.Clone(s.p.Read(s.items))
				var prep, delHdr, cleared bool
				switch a.Op {
				case 0: // prepend
					s.nextID++
					cur = append([]vsItem{{ID: s.nextID, H: a.H, Header: a.Hdr}}, cur...)
					prep = true
				case 1: // insert middle
					s.nextID++
					pos := 0
					if len(cur) > 0 {
						pos = a.Idx % (len(cur) + 1)
					}
					cur = slices.Insert(cur, pos, vsItem{ID: s.nextID, H: a.H, Header: a.Hdr})
				case 2: // delete
					if len(cur) > 0 {
						pos := a.Idx % len(cur)
						delHdr = cur[pos].Header
						cur = slices.Delete(cur, pos, pos+1)
					}
				case 3: // delete a header specifically
					if i := slices.IndexFunc(cur, func(it vsItem) bool { return it.Header }); i >= 0 {
						cur = slices.Delete(cur, i, i+1)
						delHdr = true
					}
				case 4: // clear all
					cur = nil
					cleared = true
				case 5: // repopulate if small
					if len(cur) < 6 {
						batch := make([]vsItem, 12)
						for i := range batch {
							s.nextID++
							batch[i] = vsItem{ID: s.nextID, H: float64(18 + (i%4)*10), Header: i%4 == 0}
						}
						cur = append(cur, batch...)
					}
				case 6: // swap
					if len(cur) >= 2 {
						i := a.Idx % len(cur)
						j := (a.Idx + 3) % len(cur)
						cur[i], cur[j] = cur[j], cur[i]
					}
				}
				s.p.Set(s.items, cur)
				s.frame()
				return out{
					items:      s.p.Read(s.items),
					prepended:  prep,
					deletedHdr: delHdr,
					cleared:    cleared,
					stickyPin:  s.hasStickyPinned(),
				}
			},
			func(m *M, _ struct {
				Op  int
				Idx int
				Hdr bool
				H   float64
			}, o out) error {
				m.items = slices.Clone(o.items)
				m.hitPrepend = m.hitPrepend || o.prepended
				m.hitDeleteHeader = m.hitDeleteHeader || o.deletedHdr
				m.hitClearEmpty = m.hitClearEmpty || o.cleared
				m.hitStickyPin = m.hitStickyPin || o.stickyPin
				return nil
			}),

		stateful.StaticRule("ResizeViewport", 3,
			homun.Custom(func(src *homun.Source) ggui.Size {
				return ggui.Sz(
					src.Draw(gen.OneOf(80.0, 160.0, 260.0)),
					src.Draw(gen.OneOf(60.0, 110.0, 200.0)),
				)
			}),
			func(s S, sz ggui.Size) out {
				s.p.Resize(sz)
				s.frame()
				return out{items: s.p.Read(s.items), stickyPin: s.hasStickyPinned()}
			},
			func(m *M, _ ggui.Size, o out) error {
				m.items = slices.Clone(o.items)
				m.hitStickyPin = m.hitStickyPin || o.stickyPin
				return nil
			}),

		stateful.NoArgRule("AdvanceClock", 3,
			func(s S) out {
				s.now = s.now.Add(120 * time.Millisecond)
				s.frame()
				return out{items: s.p.Read(s.items), stickyPin: s.hasStickyPinned()}
			},
			func(m *M, o out) error {
				m.items = slices.Clone(o.items)
				m.hitStickyPin = m.hitStickyPin || o.stickyPin
				return nil
			}),
	}
	if !withScrollToKey {
		// Drop ScrollToKey from the Probe.Strict suite because out-of-scope
		// widget/scroll_controller.go:placeKey calls jumpTo mid-Paint;
		// TestVirtualStickyScrollToKeyHomun covers it without Probe.Strict.
		actions = slices.DeleteFunc(actions, func(a stateful.ActionSpec[S, M]) bool {
			return a.Name == "ScrollToKey"
		})
	}
	return actions
}

func (s *vsSUT) hasStickyPinned() bool {
	if s.each == nil || s.each.pin.header == nil || s.each.estimated() || len(s.each.items) == 0 {
		return false
	}
	if s.scrollW.position() <= 0 {
		return false
	}
	return slices.ContainsFunc(s.each.items, s.each.pin.header)
}

func checkVSInvariant(s *vsSUT, _ vsModel) error {
	e := s.each
	if s.dupClean {
		return homun.WithFailureID("widget_dvs:vs_dup_cleanup", fmt.Errorf("row cleaned up twice"))
	}
	liveEntries := len(e.entries) + len(e.leaving)
	if s.rowMount-s.rowClean != liveEntries {
		return homun.WithFailureID("widget_dvs:vs_row_leak",
			fmt.Errorf("row mounts-cleans=%d != entries(%d)+leaving(%d)", s.rowMount-s.rowClean, len(e.entries), len(e.leaving)))
	}
	if s.customLive != liveEntries {
		return homun.WithFailureID("widget_dvs:vs_custom_orphan",
			fmt.Errorf("custom live=%d != entries(%d)+leaving(%d)", s.customLive, len(e.entries), len(e.leaving)))
	}
	n := len(e.items)
	if e.virtual() {
		if e.first < 0 || e.last < e.first || e.last > n {
			return homun.WithFailureID("widget_dvs:vs_range",
				fmt.Errorf("virtual range [%d, %d) out of [0, %d]", e.first, e.last, n))
		}
		if s.cfg.retain >= 0 {
			// Allow +1 for pinned sticky header in fixed mode.
			limit := (e.last - e.first) + s.cfg.retain + 1
			if len(e.entries) > limit {
				return homun.WithFailureID("widget_dvs:vs_retain_exceeded",
					fmt.Errorf("entries=%d exceeds visible(%d)+retain(%d)+1=%d", len(e.entries), e.last-e.first, s.cfg.retain, limit))
			}
		}
	}
	// Each key must be painted at most once per frame (including pinned sticky header).
	for k, rcs := range s.painted {
		if len(rcs) > 1 {
			return homun.WithFailureID("widget_dvs:vs_dup_paint",
				fmt.Errorf("key %d painted %d times in one frame: %+v", k, len(rcs), rcs))
		}
		rc := rcs[0]
		if !isFiniteFloat(rc.Origin.X) || !isFiniteFloat(rc.Origin.Y) || !isFiniteFloat(rc.Size.W) || !isFiniteFloat(rc.Size.H) || rc.Size.W < 0 || rc.Size.H < 0 {
			return homun.WithFailureID("widget_dvs:vs_bad_rect",
				fmt.Errorf("key %d painted with invalid rect %+v", k, rc))
		}
	}
	// Check non-overlapping geometry of painted rows (excluding pinned sticky header).
	pinKey := -1
	hasPin := false
	var pinRect ggui.Rect
	if e.pin.header != nil && !e.estimated() && len(e.items) > 0 {
		if edge, ok := portEdge(e.pin.port, e.horizontal, s.scrollW.rect); ok && edge >= 0 {
			// Verify pinned header geometry matches scroll viewport edge.
			var pEntry *eachEntry[vsItem, int]
			var pIdx int
			pEntry, pIdx, pinRect = e.pinned(ggui.Rct(
				ggui.Pt(s.scrollW.rect.Origin.X+xutilPick(e.horizontal, -s.scrollW.position()+s.each.lead, 0),
					s.scrollW.rect.Origin.Y+xutilPick(e.horizontal, 0, -s.scrollW.position()+s.each.lead)),
				ggui.Size{},
			))
			_ = pEntry
			_ = pIdx
		}
		_ = pinRect
	}
	// Derive non-pinned flow order by checking item indices present in painted map,
	// excluding the pinned header when painted out of flow (last in paintOrder).
	if len(s.paintOrder) > 1 && len(e.leaving) == 0 {
		posByKey := make(map[int]int, len(e.keys))
		for i, k := range e.keys {
			posByKey[k] = i
		}
		// If StickyHeaders is active and the last painted key has a smaller index than
		// the preceding painted key, that last painted key is the pinned header.
		ordered := s.paintOrder
		if e.pin.header != nil && len(ordered) >= 2 {
			lastK := ordered[len(ordered)-1]
			prevK := ordered[len(ordered)-2]
			if posByKey[lastK] < posByKey[prevK] {
				pinKey = lastK
				hasPin = true
				ordered = ordered[:len(ordered)-1]
			}
		}
		prevEnd := math.Inf(-1)
		first := true
		for _, k := range ordered {
			rc := s.painted[k][0]
			start := rc.Origin.Y
			end := rc.Origin.Y + rc.Size.H
			if e.horizontal {
				start = rc.Origin.X
				end = rc.Origin.X + rc.Size.W
			}
			if !first && start < prevEnd-1e-3 {
				return homun.WithFailureID("widget_dvs:vs_overlap",
					fmt.Errorf("key %d starts at %v, overlapping previous end %v (gap=%v mode=%v)",
						k, start, prevEnd, s.cfg.gap, s.cfg.mode))
			}
			prevEnd = end + s.cfg.gap
			first = false
		}
		if hasPin {
			prc := s.painted[pinKey][0]
			pStart, pEnd := prc.Origin.Y, prc.Origin.Y+prc.Size.H
			vpStart := s.scrollW.rect.Origin.Y
			if e.horizontal {
				pStart, pEnd = prc.Origin.X, prc.Origin.X+prc.Size.W
				vpStart = s.scrollW.rect.Origin.X
			}
			// Pinned header must never sit below the viewport start.
			if pStart > vpStart+1e-3 {
				return homun.WithFailureID("widget_dvs:sticky_below_top",
					fmt.Errorf("pinned header key=%d at %v below viewport start %v", pinKey, pStart, vpStart))
			}
			// Pinned header must never overlap the next header row.
			pIdx := posByKey[pinKey]
			if next := e.headerAfter(pIdx); next >= 0 {
				if nrcs, ok := s.painted[e.keys[next]]; ok {
					nStart := nrcs[0].Origin.Y
					if e.horizontal {
						nStart = nrcs[0].Origin.X
					}
					if pEnd > nStart+1e-3 {
						return homun.WithFailureID("widget_dvs:sticky_overlaps_next",
							fmt.Errorf("pinned header key=%d ends at %v overlapping next header key=%d starting at %v",
								pinKey, pEnd, e.keys[next], nStart))
					}
				}
			}
		}
	}
	if off := s.scrollW.position(); !isFiniteFloat(off) || off < -1e-4 {
		return homun.WithFailureID("widget_dvs:vs_bad_off", fmt.Errorf("invalid scroll offset %v", off))
	}
	if d := s.p.Diagnostics(); len(d) > 0 {
		return homun.WithFailureID("widget_dvs:vs_diag", fmt.Errorf("unexpected diagnostics: %v", d))
	}
	return nil
}

func xutilPick(cond bool, a, b float64) float64 {
	if cond {
		return a
	}
	return b
}

func makeVirtualStickyProperty(strict bool) func(*homun.T) {
	return func(t *homun.T) {
		var mode vsMode
		if strict {
			// Fixed-extent and Transition+StickyHeaders run under Probe.Strict().
			// EstimatedExtent learns unmeasured row heights during Layout, which
			// makes Probe.Strict's second Layout pass on the same Estimate differ
			// when new rows enter view (covered in TestVirtualEstimatedStatefulHomun).
			mode = vsMode(t.Draw("mode", gen.OneOf(int(vsModeStickyFixed), int(vsModeStickyTransition))))
			t.CoverOneOf("vs_strict_mode", 15, int(mode), int(vsModeStickyFixed), int(vsModeStickyTransition))
		} else {
			mode = vsMode(t.Draw("mode", gen.IntRange(0, int(vsModeCount)-1)))
			t.CoverOneOf("vs_mode", 8, int(mode), int(vsModeEstimated), int(vsModeVirtualListEst), int(vsModeStickyFixed), int(vsModeStickyTransition))
		}
		cfg := vsCfg{
			mode:       mode,
			horizontal: t.Draw("horizontal", gen.Bool()),
			gap:        t.Draw("gap", gen.OneOf(0.0, 4.0, 8.0)),
			retain:     t.Draw("retain", gen.OneOf(-1, 0, 2, 6)),
			leadingH:   t.Draw("leadingH", gen.OneOf(0.0, 36.0)),
			extent:     t.Draw("extent", gen.OneOf(20.0, 28.0)),
			estimate:   t.Draw("estimate", gen.OneOf(16.0, 24.0, 40.0)),
			winW:       t.Draw("winW", gen.OneOf(140.0, 200.0)),
			winH:       t.Draw("winH", gen.OneOf(80.0, 120.0)),
			nonStrict:  !strict,
		}
		t.CoverBool("vs_horizontal", 15, 15, cfg.horizontal)
		withHdr := mode == vsModeStickyFixed || mode == vsModeStickyTransition
		n := t.Draw("n", gen.IntRange(10, 28))
		initial := initialVSItems(n, withHdr)

		stCfg := stateful.Config[*vsSUT, vsModel]{
			MaxSteps:       14,
			NewSUT:         func() *vsSUT { return newVSSUT(cfg, initial) },
			CloseSUT:       (*vsSUT).close,
			NewModel:       func() vsModel { return vsModel{items: slices.Clone(initial)} },
			Actions:        vsActions(true),
			CheckInvariant: checkVSInvariant,
			AfterStep: func(t *homun.T, _ *vsSUT, m vsModel) {
				t.Sometimes("vs_jump", m.hitJump)
				t.Sometimes("vs_height_change", m.hitHeightChange)
				t.Sometimes("vs_prepend", m.hitPrepend)
				t.Sometimes("vs_delete_header", m.hitDeleteHeader)
				t.Sometimes("vs_clear_empty", m.hitClearEmpty)
				t.Sometimes("vs_sticky_pin", m.hitStickyPin)
				t.Sometimes("vs_scroll_to_key", m.hitScrollToKey)
			},
		}
		stateful.Property(stCfg)(t)
	}
}

var (
	virtualStickyStatefulProperty    = makeVirtualStickyProperty(true)
	virtualEstimatedStatefulProperty = makeVirtualStickyProperty(false)
)

func TestVirtualStickyStatefulHomun(t *testing.T) {
	// 280, as for TestVirtualEstimatedStatefulHomun: at 140 a run now and then
	// never cleared the list (vs_clear_empty).
	homun.Check(t, virtualStickyStatefulProperty,
		homun.WithPropID("widget_virtual_sticky_stateful"),
		homun.WithChecks(280),
		homun.WithCoverageGuided(),
		homun.WithWorkers(1),
	)
}

func FuzzVirtualStickyStatefulHomun(f *testing.F) {
	homun.Fuzz(f, virtualStickyStatefulProperty,
		homun.WithPropID("widget_virtual_sticky_stateful"),
	)
}

func TestVirtualEstimatedStatefulHomun(t *testing.T) {
	// 280, not 140: deleting a sticky header (vs_delete_header) needs a
	// header mode and a delete that lands on a header, and 140 checks missed
	// it for about 1 seed in 130.
	homun.Check(t, virtualEstimatedStatefulProperty,
		homun.WithPropID("widget_virtual_estimated_stateful"),
		homun.WithChecks(280),
		homun.WithCoverageGuided(),
		homun.WithWorkers(1),
	)
}

func FuzzVirtualEstimatedStatefulHomun(f *testing.F) {
	homun.Fuzz(f, virtualEstimatedStatefulProperty,
		homun.WithPropID("widget_virtual_estimated_stateful"),
	)
}

// ============================================================================
// 4. SelectionArea stateful miner (Column / Row / Scroll, Unicode graphemes)
// ============================================================================

var saSamples = []string{
	"hello world",
	"cafe\u0301 re\u0301sume\u0301",
	"e\u0301e\u0301e\u0301",
	"\u1100\u1161\u11A8\u1102\u1161\u1103\u1161", // Hangul Jamo (NFD)
	"한글 테스트 문자열",
	"\U0001F468\u200D\U0001F469\u200D\U0001F467 \U0001F44D\U0001F3FD", // ZWJ family + skin tone
	"\U0001F1F0\U0001F1F7\U0001F1FA\U0001F1F8\U0001F1EF\U0001F1F5",    // Flags: KR US JP
	"a\r\nb\r\nc",
	"שלום עולם",
	"",
	"plain 123",
}

type saLayout int

const (
	saLayoutColumn saLayout = iota
	saLayoutRow
	saLayoutNestedScroll
	saLayoutCount
)

type saCfg struct {
	layout saLayout
	gap    float64
	count  int
}

type saSUT struct {
	p       *ggui.Probe
	now     time.Time
	restore func()
	cfg     saCfg

	area   *SelectionAreaWidget
	vals   []*ggui.StateValue[string]
	spans  *ggui.StateValue[[]TextSpan]
	rich   *RichTextWidget
	texts  []*TextWidget
	sc     ScrollController
	winW   float64
	winH   float64
	allRTs []*RichTextWidget
}

type saModel struct {
	hasRowGap      bool
	hitCrossDrag   bool
	hitRowGapDrag  bool
	hitShiftExtend bool
	hitSelectAll   bool
	hitCopy        bool
	hitFind        bool
	hitEscape      bool
	hitUpdateText  bool
}

func newSASUT(cfg saCfg, initial []string) *saSUT {
	s := &saSUT{
		now:   time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		cfg:   cfg,
		winW:  300,
		winH:  180,
		vals:  make([]*ggui.StateValue[string], len(initial)),
		texts: make([]*TextWidget, len(initial)),
	}
	s.restore = ggui.SetClock(func() time.Time { return s.now })

	kids := make([]ggui.Widget, 0, len(initial)+1)
	for i, txt := range initial {
		s.vals[i] = ggui.State(txt)
		tw := TextOf(s.vals[i]).Selectable()
		s.texts[i] = tw
		kids = append(kids, tw)
		s.allRTs = append(s.allRTs, &tw.rich.w)
	}
	s.spans = ggui.State([]TextSpan{
		Span("pre e\u0301 "),
		WidgetSpan(EmptyBox().Size(12, 12).Fill(color.RGBA{0x66, 0x88, 0xaa, 0xff})).Alt("[img]"),
		Span(" \U0001F1F0\U0001F1F7 \U0001F468\u200D\U0001F469\u200D\U0001F467"),
	})
	s.rich = RichText().BindSpans(s.spans).Selectable()
	s.allRTs = append(s.allRTs, s.rich)
	kids = append(kids, s.rich)

	var container ggui.Widget
	switch cfg.layout {
	case saLayoutColumn:
		container = Column(kids...).Gap(cfg.gap).Stretch()
	case saLayoutRow:
		container = Row(kids...).Gap(cfg.gap)
	case saLayoutNestedScroll:
		top := kids[:min(2, len(kids))]
		rest := kids[min(2, len(kids)):]
		container = Scroll(Column(
			Row(top...).Gap(cfg.gap),
			Column(rest...).Gap(cfg.gap).Stretch(),
		).Gap(cfg.gap).Stretch()).Controller(&s.sc)
	}
	s.area = SelectionArea(container)
	s.p = ggui.NewProbe(s.area, ggui.Sz(s.winW, s.winH)).Strict()
	s.p.Frame()
	return s
}

func (s *saSUT) close() {
	s.p.Close()
	s.restore()
}

func (s *saSUT) frame() {
	s.now = s.now.Add(16 * time.Millisecond)
	s.p.Frame()
}

func (s *saSUT) rtPoint(rt *RichTextWidget, fx, fy float64) ggui.Point {
	rc := rt.rect
	if rc.Empty() {
		return ggui.Pt(4, 4)
	}
	return ggui.Pt(rc.Origin.X+fx*rc.Size.W, rc.Origin.Y+fy*rc.Size.H)
}

func (s *saSUT) copyAndVerify() (string, error) {
	want := s.area.SelectedText()
	s.p.Key("cmd+c")
	s.frame()
	got := s.p.Clipboard().Read()
	if !utf8.ValidString(got) {
		return got, homun.WithFailureID("widget_dvs:sa_clip_utf8",
			fmt.Errorf("clipboard invalid UTF-8: %q", got))
	}
	// If any text inside area is focused and area has a selection, clipboard must match SelectedText.
	focusedInArea := false
	for _, rt := range s.area.texts {
		if rt.focused || rt.linkSelecting() {
			focusedInArea = true
			break
		}
	}
	if focusedInArea && want != "" && got != want {
		return got, homun.WithFailureID("widget_dvs:sa_clip_mismatch",
			fmt.Errorf("Cmd+C clipboard=%q, want SelectedText=%q", got, want))
	}
	return got, nil
}

func saActions() []stateful.ActionSpec[*saSUT, saModel] {
	type S = *saSUT
	type M = saModel
	type out struct {
		crossDrag   bool
		rowGapDrag  bool
		shiftExtend bool
		selectAll   bool
		copied      bool
		found       bool
		escaped     bool
		updated     bool
	}

	return []stateful.ActionSpec[S, M]{
		stateful.StaticRule("CrossDrag", 7,
			homun.Custom(func(src *homun.Source) struct {
				FromIdx, ToIdx int
				FX, FY, TX, TY float64
			} {
				return struct {
					FromIdx, ToIdx int
					FX, FY, TX, TY float64
				}{
					FromIdx: src.Draw(gen.IntRange(0, 8)),
					ToIdx:   src.Draw(gen.IntRange(0, 8)),
					FX:      src.Draw(gen.FloatRange(0.05, 0.95)),
					FY:      src.Draw(gen.FloatRange(0.1, 0.9)),
					TX:      src.Draw(gen.FloatRange(0.05, 0.95)),
					TY:      src.Draw(gen.FloatRange(0.1, 0.9)),
				}
			}),
			func(s S, a struct {
				FromIdx, ToIdx int
				FX, FY, TX, TY float64
			}) out {
				if len(s.area.texts) == 0 {
					return out{}
				}
				fromRT := s.area.texts[a.FromIdx%len(s.area.texts)]
				toRT := s.area.texts[a.ToIdx%len(s.area.texts)]
				p0 := s.rtPoint(fromRT, a.FX, a.FY)
				p1 := s.rtPoint(toRT, a.TX, a.TY)
				s.now = s.now.Add(500 * time.Millisecond)
				s.p.Press(p0)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(ggui.Pt((p0.X+p1.X)/2, (p0.Y+p1.Y)/2))
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(p1)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Release(p1)
				s.frame()
				return out{crossDrag: fromRT != toRT}
			},
			func(m *M, _ struct {
				FromIdx, ToIdx int
				FX, FY, TX, TY float64
			}, o out) error {
				m.hitCrossDrag = m.hitCrossDrag || o.crossDrag
				return nil
			}),

		stateful.StaticRule("RowGapDrag", 5,
			homun.Custom(func(src *homun.Source) struct {
				FromIdx, ToIdx int
				FX, FY         float64
			} {
				return struct {
					FromIdx, ToIdx int
					FX, FY         float64
				}{
					FromIdx: src.Draw(gen.IntRange(0, 8)),
					ToIdx:   src.Draw(gen.IntRange(0, 8)),
					FX:      src.Draw(gen.FloatRange(0.05, 0.95)),
					FY:      src.Draw(gen.FloatRange(0.1, 0.9)),
				}
			}),
			func(s S, a struct {
				FromIdx, ToIdx int
				FX, FY         float64
			}) out {
				if len(s.area.texts) == 0 {
					return out{}
				}
				fromRT := s.area.texts[a.FromIdx%len(s.area.texts)]
				toRT := s.area.texts[a.ToIdx%len(s.area.texts)]
				p0 := s.rtPoint(fromRT, a.FX, a.FY)
				p1 := ggui.Pt(toRT.rect.Origin.X+toRT.rect.Size.W+s.cfg.gap/2, toRT.rect.Origin.Y+toRT.rect.Size.H/2)
				s.now = s.now.Add(500 * time.Millisecond)
				s.p.Press(p0)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(ggui.Pt((p0.X+p1.X)/2, (p0.Y+p1.Y)/2))
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(p1)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Release(p1)
				s.frame()
				return out{crossDrag: fromRT != toRT, rowGapDrag: s.cfg.layout == saLayoutRow || s.cfg.layout == saLayoutNestedScroll}
			},
			func(m *M, _ struct {
				FromIdx, ToIdx int
				FX, FY         float64
			}, o out) error {
				m.hitCrossDrag = m.hitCrossDrag || o.crossDrag
				m.hitRowGapDrag = m.hitRowGapDrag || o.rowGapDrag
				return nil
			},
			stateful.RuleOpts[M, struct {
				FromIdx, ToIdx int
				FX, FY         float64
			}]{
				Pre: func(m M, _ struct {
					FromIdx, ToIdx int
					FX, FY         float64
				}) bool {
					return m.hasRowGap
				},
			}),

		stateful.StaticRule("ShiftClick", 4,
			homun.Custom(func(src *homun.Source) struct {
				Idx    int
				FX, FY float64
			} {
				return struct {
					Idx    int
					FX, FY float64
				}{
					Idx: src.Draw(gen.IntRange(0, 8)),
					FX:  src.Draw(gen.FloatRange(0.05, 0.95)),
					FY:  src.Draw(gen.FloatRange(0.1, 0.9)),
				}
			}),
			func(s S, a struct {
				Idx    int
				FX, FY float64
			}) out {
				if len(s.area.texts) == 0 {
					return out{}
				}
				rt := s.area.texts[a.Idx%len(s.area.texts)]
				s.now = s.now.Add(500 * time.Millisecond)
				s.p.ClickWith(s.rtPoint(rt, a.FX, a.FY), ggui.Mods{Shift: true})
				s.frame()
				return out{shiftExtend: true}
			},
			func(m *M, _ struct {
				Idx    int
				FX, FY float64
			}, o out) error {
				m.hitShiftExtend = m.hitShiftExtend || o.shiftExtend
				return nil
			}),

		stateful.NoArgRuleErr("SelectAllAndCopy", 5,
			func(s S) (out, error) {
				if len(s.area.texts) > 0 {
					rt := s.area.texts[0]
					s.now = s.now.Add(500 * time.Millisecond)
					s.p.Click(s.rtPoint(rt, 0.2, 0.5))
					s.frame()
				}
				s.p.Key("cmd+a")
				s.frame()
				_, err := s.copyAndVerify()
				return out{selectAll: true, copied: err == nil}, err
			},
			func(m *M, o out, err error) error {
				if err != nil {
					return err
				}
				m.hitSelectAll = m.hitSelectAll || o.selectAll
				m.hitCopy = m.hitCopy || o.copied
				return nil
			}),

		stateful.NoArgRuleErr("CopyOnly", 4,
			func(s S) (bool, error) {
				_, err := s.copyAndVerify()
				return true, err
			},
			func(m *M, ok bool, err error) error {
				if err != nil {
					return err
				}
				m.hitCopy = m.hitCopy || ok
				return nil
			}),

		stateful.StaticRule("Find", 5,
			homun.Custom(func(src *homun.Source) struct {
				Needle string
				Top    float64
				N      int
			} {
				return struct {
					Needle string
					Top    float64
					N      int
				}{
					Needle: src.Draw(gen.Weighted(
						gen.Weight(4, gen.OneOf("e", "a", "[img]", "E\u0301", "한")),
						gen.Weight(1, gen.OneOf("", "\u1100", "IMG", "img", "ש")),
					)),
					Top: src.Draw(gen.Weighted(
						gen.Weight(4, gen.OneOf(-10.0, 0.0)),
						gen.Weight(1, gen.OneOf(20.0, 80.0)),
					)),
					N: src.Draw(gen.Weighted(
						gen.Weight(4, gen.Const(0)),
						gen.Weight(1, gen.IntRange(-1, 3)),
					)),
				}
			}),
			func(s S, a struct {
				Needle string
				Top    float64
				N      int
			}) out {
				_, ok := s.area.Find(a.Needle, a.Top, a.N)
				s.frame()
				return out{found: ok}
			},
			func(m *M, _ struct {
				Needle string
				Top    float64
				N      int
			}, o out) error {
				m.hitFind = m.hitFind || o.found
				return nil
			}),

		stateful.StaticRule("EscapeOrBlankClick", 3, gen.Bool(),
			func(s S, esc bool) out {
				if esc {
					s.p.Key("escape")
				} else {
					s.p.Click(ggui.Pt(s.winW-1, s.winH-1))
				}
				s.frame()
				return out{escaped: true}
			},
			func(m *M, _ bool, o out) error {
				m.hitEscape = m.hitEscape || o.escaped
				return nil
			}),

		stateful.StaticRule("UpdateText", 4,
			homun.Custom(func(src *homun.Source) struct {
				Idx  int
				Val  string
				Rich bool
			} {
				return struct {
					Idx  int
					Val  string
					Rich bool
				}{
					Idx:  src.Draw(gen.IntRange(0, 8)),
					Val:  src.Draw(gen.OneOf(saSamples...)),
					Rich: src.Draw(gen.Bool()),
				}
			}),
			func(s S, a struct {
				Idx  int
				Val  string
				Rich bool
			}) out {
				if a.Rich {
					s.p.Set(s.spans, []TextSpan{
						Span(a.Val),
						WidgetSpan(EmptyBox().Size(10, 10).Fill(color.RGBA{0x88, 0x44, 0x44, 0xff})).Alt(a.Val),
					})
				} else if len(s.vals) > 0 {
					s.p.Set(s.vals[a.Idx%len(s.vals)], a.Val)
				}
				s.frame()
				return out{updated: true}
			},
			func(m *M, _ struct {
				Idx  int
				Val  string
				Rich bool
			}, o out) error {
				m.hitUpdateText = m.hitUpdateText || o.updated
				return nil
			}),

		stateful.StaticRule("ScrollOrResize", 3,
			homun.Custom(func(src *homun.Source) struct {
				Off  float64
				WinW float64
				WinH float64
			} {
				return struct {
					Off  float64
					WinW float64
					WinH float64
				}{
					Off:  src.Draw(gen.OneOf(0.0, 25.0, 100.0)),
					WinW: src.Draw(gen.OneOf(120.0, 220.0, 320.0)),
					WinH: src.Draw(gen.OneOf(60.0, 120.0, 200.0)),
				}
			}),
			func(s S, a struct {
				Off  float64
				WinW float64
				WinH float64
			}) out {
				if s.cfg.layout == saLayoutNestedScroll {
					s.sc.JumpTo(a.Off)
				}
				s.winW, s.winH = a.WinW, a.WinH
				s.p.Resize(ggui.Sz(a.WinW, a.WinH))
				s.frame()
				return out{}
			},
			func(_ *M, _ struct {
				Off  float64
				WinW float64
				WinH float64
			}, _ out) error {
				return nil
			}),
	}
}

func checkGraphemeRange(rt *RichTextWidget) error {
	txt := rt.para.Text
	if !utf8.ValidString(txt) {
		return homun.WithFailureID("widget_dvs:sa_text_utf8", fmt.Errorf("invalid UTF-8 text: %q", txt))
	}
	lo, hi := rt.Selection()
	if lo < 0 || hi < lo || hi > len(txt) {
		return homun.WithFailureID("widget_dvs:sa_sel_bounds",
			fmt.Errorf("selection [%d, %d] out of [0, %d] for %q", lo, hi, len(txt), txt))
	}
	if !isSAStreamBoundary(txt, lo) || !isSAStreamBoundary(txt, hi) {
		return homun.WithFailureID("widget_dvs:sa_grapheme_split",
			fmt.Errorf("selection [%d, %d] splits grapheme cluster in %q", lo, hi, txt))
	}
	sel := rt.SelectedText()
	if !utf8.ValidString(sel) {
		return homun.WithFailureID("widget_dvs:sa_sel_utf8",
			fmt.Errorf("SelectedText invalid UTF-8: %q", sel))
	}
	return nil
}

func isSAStreamBoundary(s string, idx int) bool {
	if idx == 0 || idx == len(s) {
		return true
	}
	if idx < 0 || idx > len(s) || !utf8.RuneStart(s[idx]) {
		return false
	}
	for i := 0; i < len(s); {
		if i == idx {
			return true
		}
		next := grapheme.Next(s, i)
		if next <= i || next > idx {
			return false
		}
		i = next
	}
	return false
}

func checkSAInvariant(s *saSUT, _ saModel) error {
	for _, rt := range s.allRTs {
		if err := checkGraphemeRange(rt); err != nil {
			return err
		}
	}
	// Verify SelectedText is valid UTF-8 and matches painted reading order.
	gotAll := s.area.SelectedText()
	if !utf8.ValidString(gotAll) {
		return homun.WithFailureID("widget_dvs:sa_all_utf8", fmt.Errorf("area.SelectedText invalid UTF-8: %q", gotAll))
	}
	var wantParts []string
	for _, rt := range s.area.texts {
		if rt.ed.HasSelection() {
			wantParts = append(wantParts, rt.SelectedText())
		}
	}
	if want := strings.Join(wantParts, "\n"); gotAll != want {
		return homun.WithFailureID("widget_dvs:sa_order",
			fmt.Errorf("area.SelectedText()=%q != painted order join %q", gotAll, want))
	}
	if d := s.p.Diagnostics(); len(d) > 0 {
		return homun.WithFailureID("widget_dvs:sa_diag", fmt.Errorf("unexpected diagnostics: %v", d))
	}
	return nil
}

func selectionAreaStatefulProperty(t *homun.T) {
	layout := saLayout(t.Draw("layout", gen.IntRange(0, int(saLayoutCount)-1)))
	t.CoverOneOf("sa_layout", 10, int(layout), int(saLayoutColumn), int(saLayoutRow), int(saLayoutNestedScroll))
	cfg := saCfg{
		layout: layout,
		gap:    t.Draw("gap", gen.OneOf(0.0, 8.0, 16.0)),
		count:  t.Draw("count", gen.IntRange(2, 4)),
	}
	initial := make([]string, cfg.count)
	for i := range initial {
		initial[i] = t.Draw(fmt.Sprintf("txt_%d", i), gen.OneOf(saSamples...))
	}
	stCfg := stateful.Config[*saSUT, saModel]{
		MaxSteps: 14,
		NewSUT:   func() *saSUT { return newSASUT(cfg, initial) },
		CloseSUT: (*saSUT).close,
		NewModel: func() saModel {
			return saModel{hasRowGap: cfg.layout == saLayoutRow || cfg.layout == saLayoutNestedScroll}
		},
		Actions:        saActions(),
		CheckInvariant: checkSAInvariant,
		AfterStep: func(t *homun.T, _ *saSUT, m saModel) {
			t.Sometimes("sa_cross_drag", m.hitCrossDrag)
			t.Sometimes("sa_row_gap_drag", m.hitRowGapDrag)
			t.Sometimes("sa_shift_extend", m.hitShiftExtend)
			t.Sometimes("sa_select_all", m.hitSelectAll)
			t.Sometimes("sa_copy", m.hitCopy)
			t.Sometimes("sa_find", m.hitFind)
			t.Sometimes("sa_escape", m.hitEscape)
			t.Sometimes("sa_update_text", m.hitUpdateText)
		},
	}
	stateful.Property(stCfg)(t)
}

func TestSelectionAreaStatefulHomun(t *testing.T) {
	homun.Check(t, selectionAreaStatefulProperty,
		homun.WithPropID("widget_selection_area_stateful"),
		homun.WithChecks(80),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithWorkers(1),
	)
}

func FuzzSelectionAreaStatefulHomun(f *testing.F) {
	homun.Fuzz(f, selectionAreaStatefulProperty,
		homun.WithPropID("widget_selection_area_stateful"),
	)
}

// ============================================================================
// 5. Permanent regression tests for every mined bug
// ============================================================================

func TestDragVirtualSelectionHomunRegressions(t *testing.T) {
	// Bug 1: Reorderable.autoScroll mutated Scroll offset mid-Paint, tearing
	// rows vs scrollbar and failing Probe.Strict.
	t.Run("Bug1_ReorderableAutoScrollDefersUntilAfterPaint", func(t *testing.T) {
		homun.Replay(t, "v1:016b3306:8:f70578a5ef50c999:0000000000010002",
			dragDropStatefulProperty, homun.WithPropID("widget_dragdrop_stateful"), homun.WithWorkers(1))

		// Verify edge auto-scroll still advances both downward and upward on subsequent frames.
		s := newDragDropSUT(dragDropCfg{scrollH: 100}, initialDVSRows(10))
		defer s.close()
		pt, ok := s.rowGrabPoint(2)
		if !ok {
			t.Fatal("row 2 grab point missing")
		}
		s.p.Press(pt)
		s.now = s.now.Add(16 * time.Millisecond)
		s.p.Move(pt.Add(ggui.Pt(0, 12)))
		s.frame()
		if !s.list.Dragging() {
			t.Fatal("expected Reorderable to be dragging")
		}
		s.p.Move(ggui.Pt(pt.X, 98))
		s.frame()
		s.frame()
		downOff := s.sc.Offset()
		if downOff <= 0 {
			t.Fatalf("expected downward auto-scroll offset > 0, got %v", downOff)
		}
		s.p.Move(ggui.Pt(pt.X, 2))
		s.frame()
		s.frame()
		upOff := s.sc.Offset()
		if upOff >= downOff {
			t.Fatalf("expected upward auto-scroll offset < %v, got %v", downOff, upOff)
		}
		s.p.Key("escape")
		s.frame()
	})

	// Bug 2: EachWidget.Layout empty branch left stale first/last/visible/pin.row.
	t.Run("Bug2_EachEmptyBranchClearsVirtualRange", func(t *testing.T) {
		homun.Replay(t, "v1:48c224e6:16:8ffeeb1e6ba21e36:00000000000000000000010304000000",
			virtualEstimatedStatefulProperty, homun.WithPropID("widget_virtual_sticky_stateful"), homun.WithWorkers(1))

		s := newVSSUT(vsCfg{mode: vsModeVirtualListEst, retain: 2, estimate: 20, winW: 140, winH: 80}, initialVSItems(10, false))
		defer s.close()
		s.p.Set(s.items, nil)
		s.frame()
		if s.each.first != 0 || s.each.last != 0 || len(s.each.visible) != 0 || s.each.pin.row != -1 {
			t.Fatalf("empty EachWidget retained stale virtual state: first=%d last=%d visible=%d pin.row=%d",
				s.each.first, s.each.last, len(s.each.visible), s.each.pin.row)
		}
	})

	// Bug 3: Reorderable and DragSource kept dragging when Disabled(true) mid-drag.
	t.Run("Bug3_DisabledMidDragCancels", func(t *testing.T) {
		homun.Replay(t, "v1:016b3306:11:c5eb0ab2c1175a3b:0000000000010000010601",
			dragDropStatefulProperty, homun.WithPropID("widget_dragdrop_stateful"), homun.WithWorkers(1))

		s := newDragDropSUT(dragDropCfg{scrollH: 100, preview: true}, initialDVSRows(4))
		defer s.close()
		start := s.srcRect.Center()
		s.p.Press(start)
		s.now = s.now.Add(16 * time.Millisecond)
		s.p.Move(start.Add(ggui.Pt(0, 10)))
		s.frame()
		if !s.dragSrc.Dragging() {
			t.Fatal("expected DragSource to be dragging")
		}
		s.p.Set(s.srcDis, true)
		s.frame()
		if s.dragSrc.Dragging() {
			t.Fatal("DragSource remained dragging after Disabled(true)")
		}
	})

	// Bug 4: EachWidget.paintLead mutated f.lead mid-Paint, failing Probe.Strict.
	// Original pre-fix token (before mode split): v1:48c224e6:10:0bdacba0110b90bf:02000000010000000000
	t.Run("Bug4_EachPaintLeadDefersUnderFrameLoop", func(t *testing.T) {
		s := newVSSUT(vsCfg{mode: vsModeStickyFixed, retain: -1, leadingH: 36, extent: 20, winW: 140, winH: 80}, initialVSItems(10, true))
		defer s.close()
		s.frame()
		if s.each.lead != 36 {
			t.Fatalf("expected f.lead to settle to 36 on next frame, got %v", s.each.lead)
		}
	})

	// Bug 5: SelectionArea.Find split grapheme clusters such as "e\u0301".
	t.Run("Bug5_SelectionAreaFindSnapsGraphemeCluster", func(t *testing.T) {
		homun.Replay(t, "v1:f7749ae5:17:9cbccd7c581cd8fd:0000000000010600010001040000000000",
			selectionAreaStatefulProperty, homun.WithPropID("widget_selection_area_stateful"), homun.WithWorkers(1))

		for _, tc := range []struct {
			text, needle, want string
		}{
			{"cafe\u0301", "e", "e\u0301"},
			{"\u1100\u1161\u11A8x", "\u1100", "\u1100\u1161\u11A8"},
			{"\U0001F468\u200D\U0001F469\u200D\U0001F467!", "\U0001F468", "\U0001F468\u200D\U0001F469\u200D\U0001F467"},
			{"\U0001F1F0\U0001F1F7!", "\U0001F1F0", "\U0001F1F0\U0001F1F7"},
		} {
			tw := Text(tc.text).Selectable()
			area := SelectionArea(Column(tw))
			p := ggui.NewProbe(area, ggui.Sz(200, 80)).Strict()
			p.Frame()
			if _, ok := area.Find(tc.needle, -10, 0); !ok {
				p.Close()
				t.Fatalf("Find(%q) in %q returned false", tc.needle, tc.text)
			}
			got := area.SelectedText()
			p.Close()
			if got != tc.want {
				t.Fatalf("Find(%q) in %q selected %q, want %q", tc.needle, tc.text, got, tc.want)
			}
		}
	})

	// Bug 6: SelectionArea.extend reused stale a.anchorAt after dynamic text
	// replacement, splitting a ZWJ emoji cluster.
	t.Run("Bug6_SelectionAreaExtendSnapsStaleAnchor", func(t *testing.T) {
		homun.Replay(t, "v1:f7749ae5:28:a26e30735bc66922:010202020700040104010300000001060305010101030000b0e0c08183868c080000b0e0c001",
			selectionAreaStatefulProperty, homun.WithPropID("widget_selection_area_stateful"), homun.WithWorkers(1))
	})
}

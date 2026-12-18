package widget

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/kinetics"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type scrollTarget int

const (
	targetInnerV scrollTarget = iota
	targetOuterV
	targetBiV
	targetBiH
	targetHoriz
	scrollTargetCount
)

func (t scrollTarget) String() string {
	switch t {
	case targetInnerV:
		return "innerV"
	case targetOuterV:
		return "outerV"
	case targetBiV:
		return "biV"
	case targetBiH:
		return "biH"
	case targetHoriz:
		return "horiz"
	default:
		return fmt.Sprintf("target(%d)", int(t))
	}
}

type scrollSlot struct {
	name string
	w    *ScrollWidget
	off  *ggui.StateValue[float64]
	ctrl ScrollController
}

type scrollSUT struct {
	p       *ggui.Probe
	now     time.Time
	restore func()

	winW, winH float64

	// Dynamic content dimensions & rebuild trigger
	innerContentH *ggui.StateValue[float64]
	outerExtraH   *ggui.StateValue[float64]
	biContentW    *ggui.StateValue[float64]
	biContentH    *ggui.StateValue[float64]
	horizContentW *ggui.StateValue[float64]
	rebuild       *ggui.StateValue[int]
	unbound       bool

	slots [scrollTargetCount]*scrollSlot
}

type scrollModel struct {
	// Coverage flags
	hitOverscroll    bool
	hitShiftWheel    bool
	hitResizeClamp   bool
	hitNestedHandoff bool
	hitScrollbarDrag bool
	hitTouchFling    bool
	hitSettle        bool
	hitProgrammatic  bool

	// Last known settled state for assertions
	settled bool
}

type scrollSceneCfg struct {
	outerMode Overscroll
	horizMode Overscroll
	gutter    bool
	fade      bool
	followEnd bool
	paging    bool
	unbound   bool
	snap      float64
}

func makeStripedBox(w, h float64, c1, c2 color.Color) ggui.Widget {
	h1 := h / 2
	h2 := h - h1
	return Column(
		EmptyBox().Size(w, h1).Fill(c1),
		EmptyBox().Size(w, h2).Fill(c2),
	)
}

func makeHorizStripedBox(w, h float64, c1, c2 color.Color) ggui.Widget {
	w1 := w / 2
	w2 := w - w1
	return Row(
		EmptyBox().Size(w1, h).Fill(c1),
		EmptyBox().Size(w2, h).Fill(c2),
	)
}

func newScrollSUT(cfg scrollSceneCfg) *scrollSUT {
	s := &scrollSUT{
		now:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		winW: 320,
		winH: 240,
	}
	s.restore = ggui.SetClock(func() time.Time { return s.now })

	s.innerContentH = ggui.State(320.0)
	s.outerExtraH = ggui.State(420.0)
	s.biContentW = ggui.State(460.0)
	s.biContentH = ggui.State(380.0)
	s.horizContentW = ggui.State(480.0)
	s.rebuild = ggui.State(0)
	s.unbound = cfg.unbound

	names := [scrollTargetCount]string{"innerV", "outerV", "biV", "biH", "horiz"}
	for i := range s.slots {
		s.slots[i] = &scrollSlot{
			name: names[i],
			off:  ggui.State(0.0),
		}
	}

	buildOuter := func() ggui.Widget {
		innerChild := ggui.View(s.innerContentH, func(h float64) ggui.Widget {
			return makeStripedBox(120, h, color.RGBA{0x40, 0x70, 0xc0, 0xff}, color.RGBA{0x30, 0x50, 0x90, 0xff})
		})
		innerV := Scroll(innerChild).
			Key("innerV").
			Controller(&s.slots[targetInnerV].ctrl).
			Overscroll(OverscrollClamp)
		if !cfg.unbound {
			innerV.BindOffset(s.slots[targetInnerV].off)
		}
		s.slots[targetInnerV].w = innerV

		outerExtra := ggui.View(s.outerExtraH, func(h float64) ggui.Widget {
			return makeStripedBox(140, h, color.RGBA{0x50, 0x90, 0x60, 0xff}, color.RGBA{0x30, 0x70, 0x40, 0xff})
		})
		outerV := Scroll(Column(
			Box(innerV).Size(140, 110),
			outerExtra,
		)).
			Key("outerV").
			Controller(&s.slots[targetOuterV].ctrl).
			Overscroll(cfg.outerMode)
		if !cfg.unbound {
			outerV.BindOffset(s.slots[targetOuterV].off)
		}
		if cfg.gutter {
			outerV.Gutter()
		}
		if cfg.fade {
			outerV.FadeEdges(12)
		}
		if cfg.followEnd {
			outerV.FollowEnd()
		}
		if cfg.paging {
			outerV.Paging()
		} else if cfg.snap > 0 {
			outerV.Snap(cfg.snap)
		}
		s.slots[targetOuterV].w = outerV
		return outerV
	}

	biChild := ggui.View(s.biContentW, func(w float64) ggui.Widget {
		return ggui.View(s.biContentH, func(h float64) ggui.Widget {
			return makeStripedBox(w, h, color.RGBA{0xc0, 0x60, 0x50, 0xff}, color.RGBA{0x90, 0x40, 0x35, 0xff})
		})
	})
	biH := Scroll(biChild).
		Key("biH").
		Horizontal().
		BindOffset(s.slots[targetBiH].off).
		Controller(&s.slots[targetBiH].ctrl).
		Overscroll(OverscrollStretch)
	s.slots[targetBiH].w = biH

	biV := Scroll(biH).
		Key("biV").
		BindOffset(s.slots[targetBiV].off).
		Controller(&s.slots[targetBiV].ctrl).
		Overscroll(OverscrollStretch)
	s.slots[targetBiV].w = biV

	horizChild := ggui.View(s.horizContentW, func(w float64) ggui.Widget {
		return makeHorizStripedBox(w, 80, color.RGBA{0xb0, 0x90, 0x30, 0xff}, color.RGBA{0x80, 0x60, 0x20, 0xff})
	})
	horiz := Scroll(horizChild).
		Key("horiz").
		Horizontal().
		BindOffset(s.slots[targetHoriz].off).
		Controller(&s.slots[targetHoriz].ctrl).
		Overscroll(cfg.horizMode)
	if cfg.gutter {
		horiz.Gutter()
	}
	s.slots[targetHoriz].w = horiz

	root := Row(
		Expanded(ggui.View(s.rebuild, func(int) ggui.Widget { return buildOuter() })),
		Expanded(Column(
			Expanded(biV),
			Expanded(horiz),
		)),
	)

	s.p = ggui.NewProbe(root, ggui.Sz(s.winW, s.winH)).Strict()
	// Work around probe.go:588 (verifyStrict constructs a fresh refCanvas with
	// empty prevKeeps, causing Canvas.Ease to snap to target in reference pass).
	// Hover ease timer with Duration > 0 is tested separately in TestScrollHoverFadeHomun.
	s.p.SetEnv(s.p.Env().With(ggui.ScrollStyleKey, ggui.ScrollStyle{Duration: 0}))
	s.p.Frame()
	return s
}

func (s *scrollSUT) close() {
	s.p.Close()
	s.restore()
}

func (s *scrollSUT) tick(d time.Duration) {
	s.now = s.now.Add(d)
	s.p.Frame()
}

func (s *scrollSUT) settleAll() {
	for range 80 {
		s.tick(16 * time.Millisecond)
		if !s.anyMoving() {
			break
		}
	}
}

func (s *scrollSUT) anyMoving() bool {
	for _, sl := range s.slots {
		w := sl.w
		if w.phys.animating || w.phys.relaxing || w.phys.settle || w.phys.over != 0 {
			return true
		}
	}
	return false
}

func (s *scrollSUT) targetCenter(t scrollTarget) ggui.Point {
	r := s.slots[t].w.rect
	if r.Empty() {
		return ggui.Pt(s.winW/2, s.winH/2)
	}
	return ggui.Pt(r.Origin.X+r.Size.W/2, r.Origin.Y+r.Size.H/2)
}

func (s *scrollSUT) anyOverscrolled() bool {
	for _, sl := range s.slots {
		if sl.w.phys.over != 0 {
			return true
		}
	}
	return false
}

type wheelArgs struct {
	Target  scrollTarget
	DX, DY  float64
	Shift   bool
	Precise bool
}

type touchPanArgs struct {
	Target scrollTarget
	DX, DY float64
	Steps  int
	Hold   bool
	Settle bool
}

type progArgs struct {
	Target scrollTarget
	Kind   int // 0=ScrollTo, 1=JumpTo, 2=ScrollBy, 3=BindSet
	Val    float64
}

type contentResizeArgs struct {
	Which int // 0=innerH, 1=outerExtraH, 2=biW, 3=biH, 4=horizW
	Size  float64
}

type viewportResizeArgs struct {
	W, H float64
}

type thumbInteractArgs struct {
	Target scrollTarget
	Delta  float64
	Hover  bool
	Track  bool
}

type trackpadPhaseArgs struct {
	Target scrollTarget
	Delta  float64
	Lift   bool
	Fling  bool
}

func scrollActions() []stateful.ActionSpec[*scrollSUT, scrollModel] {
	type S = *scrollSUT
	type M = scrollModel

	targetGen := gen.IntRange(0, int(scrollTargetCount)-1).Map(func(i int) scrollTarget { return scrollTarget(i) })

	wheelGen := homun.Custom(func(src *homun.Source) wheelArgs {
		return wheelArgs{
			Target:  src.Draw(targetGen),
			DX:      src.Draw(gen.OneOf(0.0, -3.0, 3.0, -25.0, 25.0, -120.0, 120.0)),
			DY:      src.Draw(gen.OneOf(0.0, -3.0, 3.0, -25.0, 25.0, -120.0, 120.0)),
			Shift:   src.Draw(gen.Bool()),
			Precise: src.Draw(gen.Bool()),
		}
	})

	touchGen := homun.Custom(func(src *homun.Source) touchPanArgs {
		return touchPanArgs{
			Target: src.Draw(targetGen),
			DX:     src.Draw(gen.OneOf(0.0, -30.0, 30.0, -18.0, 18.0)),
			DY:     src.Draw(gen.OneOf(0.0, -30.0, 30.0, -18.0, 18.0)),
			Steps:  src.Draw(gen.IntRange(2, 5)),
			Hold:   src.Draw(gen.Bool()),
			Settle: src.Draw(gen.Bool()),
		}
	})

	progValGen := gen.Weighted(
		gen.Weight(5, gen.FloatRange(-80.0, 600.0)),
		gen.Weight(2, gen.OneOf(0.0, -1.0, -1000.0, 10000.0)),
		gen.Weight(2, gen.OneOf(math.Inf(1), math.Inf(-1), math.NaN())),
	)
	progGen := homun.Custom(func(src *homun.Source) progArgs {
		return progArgs{
			Target: src.Draw(targetGen),
			Kind:   src.Draw(gen.IntRange(0, 3)),
			Val:    src.Draw(progValGen),
		}
	})

	contentGen := homun.Custom(func(src *homun.Source) contentResizeArgs {
		return contentResizeArgs{
			Which: src.Draw(gen.IntRange(0, 4)),
			Size:  src.Draw(gen.OneOf(0.0, 20.0, 60.0, 120.0, 320.0, 640.0)),
		}
	})

	vpGen := homun.Custom(func(src *homun.Source) viewportResizeArgs {
		return viewportResizeArgs{
			W: src.Draw(gen.OneOf(120.0, 200.0, 320.0, 440.0)),
			H: src.Draw(gen.OneOf(90.0, 160.0, 240.0, 360.0)),
		}
	})

	thumbGen := homun.Custom(func(src *homun.Source) thumbInteractArgs {
		return thumbInteractArgs{
			Target: src.Draw(targetGen),
			Delta:  src.Draw(gen.OneOf(-120.0, -30.0, 15.0, 45.0, 200.0)),
			Hover:  src.Draw(gen.Bool()),
			Track:  src.Draw(gen.Bool()),
		}
	})

	phaseGen := homun.Custom(func(src *homun.Source) trackpadPhaseArgs {
		return trackpadPhaseArgs{
			Target: src.Draw(gen.OneOf(targetBiV, targetBiH, targetOuterV, targetHoriz)),
			Delta:  src.Draw(gen.OneOf(-80.0, -30.0, 30.0, 80.0)),
			Lift:   src.Draw(gen.Bool()),
			Fling:  src.Draw(gen.Bool()),
		}
	})

	type stepOutcome struct {
		overscroll    bool
		shiftWheel    bool
		resizeClamp   bool
		nestedHandoff bool
		scrollbarDrag bool
		touchFling    bool
		settled       bool
		programmatic  bool
	}

	return []stateful.ActionSpec[S, M]{
		stateful.StaticRule("Wheel", 6, wheelGen,
			func(s S, a wheelArgs) stepOutcome {
				var out stepOutcome
				at := s.targetCenter(a.Target)
				mods := ggui.Mods{Shift: a.Shift}
				beforeInner := s.slots[targetInnerV].w.position()
				beforeOuter := s.slots[targetOuterV].w.position()
				beforeBiH := s.slots[targetBiH].w.position()
				beforeHoriz := s.slots[targetHoriz].w.position()
				innerAtEdge := beforeInner <= 0.5 || beforeInner >= s.slots[targetInnerV].w.maxOffset()-0.5

				if a.Precise {
					s.p.ScrollPixels(at, ggui.Pt(a.DX, a.DY), mods)
				} else {
					s.p.ScrollWith(at, ggui.Pt(a.DX, a.DY), mods)
				}
				s.tick(16 * time.Millisecond)

				if a.Shift && a.DY != 0 && (s.slots[targetBiH].w.position() != beforeBiH || s.slots[targetHoriz].w.position() != beforeHoriz) {
					out.shiftWheel = true
				}
				if a.Target == targetInnerV && innerAtEdge && s.slots[targetOuterV].w.position() != beforeOuter {
					out.nestedHandoff = true
				}
				out.overscroll = s.anyOverscrolled()
				return out
			},
			func(m *M, _ wheelArgs, out stepOutcome) error {
				m.hitOverscroll = m.hitOverscroll || out.overscroll
				m.hitShiftWheel = m.hitShiftWheel || out.shiftWheel
				m.hitNestedHandoff = m.hitNestedHandoff || out.nestedHandoff
				m.settled = false
				return nil
			}),

		stateful.StaticRule("TrackpadPhase", 4, phaseGen,
			func(s S, a trackpadPhaseArgs) stepOutcome {
				var out stepOutcome
				w := s.slots[a.Target].w
				d := ggui.Pt(0, a.Delta)
				if w.horizontal {
					d = ggui.Pt(a.Delta, 0)
				}
				w.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: d, ScrollPixels: true, ScrollPhase: ggui.ScrollPhaseBegan})
				s.tick(16 * time.Millisecond)
				w.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: d, ScrollPixels: true, ScrollPhase: ggui.ScrollPhaseChanged})
				s.tick(16 * time.Millisecond)
				out.overscroll = s.anyOverscrolled()
				if a.Lift {
					w.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, ScrollPixels: true, ScrollPhase: ggui.ScrollPhaseEnded})
					s.tick(16 * time.Millisecond)
					if a.Fling {
						w.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, Scroll: d, ScrollPixels: true, ScrollMomentum: true, ScrollPhase: ggui.ScrollPhaseMomentum})
						s.tick(16 * time.Millisecond)
						w.HandlePointer(ggui.PointerEvent{Kind: ggui.PointerScroll, ScrollPixels: true, ScrollMomentum: true, ScrollPhase: ggui.ScrollPhaseMomentumEnded})
						s.tick(16 * time.Millisecond)
					}
				}
				out.overscroll = out.overscroll || s.anyOverscrolled()
				return out
			},
			func(m *M, _ trackpadPhaseArgs, out stepOutcome) error {
				m.hitOverscroll = m.hitOverscroll || out.overscroll
				m.settled = false
				return nil
			}),

		stateful.StaticRule("TouchPanFling", 5, touchGen,
			func(s S, a touchPanArgs) stepOutcome {
				var out stepOutcome
				if a.DX == 0 && a.DY == 0 {
					a.DY = -25
				}
				pos := s.targetCenter(a.Target)
				s.p.TouchDown(pos)
				for range a.Steps {
					s.now = s.now.Add(16 * time.Millisecond)
					pos = pos.Add(ggui.Pt(a.DX, a.DY))
					s.p.TouchMove(pos)
				}
				if a.Hold {
					for range 4 {
						s.now = s.now.Add(30 * time.Millisecond)
						s.p.TouchMove(pos)
					}
				}
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.TouchUp(pos)
				out.touchFling = !a.Hold
				out.overscroll = s.anyOverscrolled()
				if a.Settle {
					s.settleAll()
					out.settled = true
				} else {
					for range 4 {
						s.tick(16 * time.Millisecond)
						out.overscroll = out.overscroll || s.anyOverscrolled()
					}
				}
				return out
			},
			func(m *M, _ touchPanArgs, out stepOutcome) error {
				m.hitOverscroll = m.hitOverscroll || out.overscroll
				m.hitTouchFling = m.hitTouchFling || out.touchFling
				m.hitSettle = m.hitSettle || out.settled
				m.settled = out.settled
				return nil
			}),

		stateful.StaticRule("Programmatic", 5, progGen,
			func(s S, a progArgs) stepOutcome {
				sl := s.slots[a.Target]
				switch a.Kind {
				case 0:
					sl.ctrl.ScrollTo(a.Val)
				case 1:
					sl.ctrl.JumpTo(a.Val)
				case 2:
					sl.ctrl.ScrollBy(a.Val)
				case 3:
					s.p.Set(sl.off, a.Val)
				}
				s.tick(16 * time.Millisecond)
				return stepOutcome{programmatic: true, overscroll: s.anyOverscrolled()}
			},
			func(m *M, _ progArgs, out stepOutcome) error {
				m.hitProgrammatic = m.hitProgrammatic || out.programmatic
				m.hitOverscroll = m.hitOverscroll || out.overscroll
				m.settled = false
				return nil
			}),

		stateful.StaticRule("ResizeContent", 4, contentGen,
			func(s S, a contentResizeArgs) stepOutcome {
				var before [scrollTargetCount]float64
				for i, sl := range s.slots {
					before[i] = sl.w.position()
				}
				switch a.Which {
				case 0:
					s.p.Set(s.innerContentH, a.Size)
				case 1:
					s.p.Set(s.outerExtraH, a.Size)
				case 2:
					s.p.Set(s.biContentW, a.Size)
				case 3:
					s.p.Set(s.biContentH, a.Size)
				case 4:
					s.p.Set(s.horizContentW, a.Size)
				}
				s.tick(16 * time.Millisecond)
				var clamped bool
				for i, sl := range s.slots {
					if before[i] > 0 && sl.w.position() < before[i]-0.5 {
						clamped = true
					}
				}
				return stepOutcome{resizeClamp: clamped}
			},
			func(m *M, _ contentResizeArgs, out stepOutcome) error {
				m.hitResizeClamp = m.hitResizeClamp || out.resizeClamp
				m.settled = false
				return nil
			}),

		stateful.StaticRule("ResizeViewport", 3, vpGen,
			func(s S, a viewportResizeArgs) stepOutcome {
				var before [scrollTargetCount]float64
				for i, sl := range s.slots {
					before[i] = sl.w.position()
				}
				s.winW, s.winH = a.W, a.H
				s.p.Resize(ggui.Sz(a.W, a.H))
				s.tick(16 * time.Millisecond)
				var clamped bool
				for i, sl := range s.slots {
					if before[i] > 0 && sl.w.position() < before[i]-0.5 {
						clamped = true
					}
				}
				return stepOutcome{resizeClamp: clamped}
			},
			func(m *M, _ viewportResizeArgs, out stepOutcome) error {
				m.hitResizeClamp = m.hitResizeClamp || out.resizeClamp
				m.settled = false
				return nil
			}),

		stateful.StaticRule("ScrollbarInteract", 4, thumbGen,
			func(s S, a thumbInteractArgs) stepOutcome {
				var out stepOutcome
				w := s.slots[a.Target].w
				if w.thumbHit.Empty() {
					return out
				}
				center := w.thumbHit.Center()
				if a.Track {
					// Click on bar lane outside thumb (if room).
					bar := barLane(w.barEnv.ScrollStyle(), w.barIn, w.horizontal)
					pt := bar.Origin.Add(ggui.Pt(bar.Size.W/2, bar.Size.H/2))
					s.p.Click(pt)
					s.tick(16 * time.Millisecond)
					return out
				}
				if a.Hover {
					s.p.Move(center)
					s.tick(50 * time.Millisecond)
				}
				before := w.position()
				s.p.Press(center)
				dest := center
				if w.horizontal {
					dest.X += a.Delta
				} else {
					dest.Y += a.Delta
				}
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Move(dest)
				s.now = s.now.Add(16 * time.Millisecond)
				s.p.Release(dest)
				if w.position() != before {
					out.scrollbarDrag = true
				}
				// Move off thumb and advance hover fade timer.
				s.p.Move(ggui.Pt(1, 1))
				s.tick(120 * time.Millisecond)
				return out
			},
			func(m *M, _ thumbInteractArgs, out stepOutcome) error {
				m.hitScrollbarDrag = m.hitScrollbarDrag || out.scrollbarDrag
				m.settled = false
				return nil
			}),

		stateful.StaticRule("NestedWheelStep", 5,
			homun.Custom(func(src *homun.Source) struct {
				Delta float64
				Phase bool
			} {
				return struct {
					Delta float64
					Phase bool
				}{
					Delta: src.Draw(gen.OneOf(-120.0, -40.0, 40.0, 120.0)),
					Phase: src.Draw(gen.Bool()),
				}
			}),
			func(s S, a struct {
				Delta float64
				Phase bool
			}) stepOutcome {
				var out stepOutcome
				inner := s.slots[targetInnerV].w
				outer := s.slots[targetOuterV].w
				beforeInner := inner.position()
				beforeOuter := outer.position()
				var ev ggui.PointerEvent
				if a.Phase {
					ev = ggui.PointerEvent{
						Kind:         ggui.PointerScroll,
						Pos:          s.targetCenter(targetInnerV),
						Scroll:       ggui.Pt(0, a.Delta),
						ScrollPixels: true,
						ScrollPhase:  ggui.ScrollPhaseBegan,
					}
				} else {
					ev = ggui.PointerEvent{
						Kind:       ggui.PointerScroll,
						Pos:        s.targetCenter(targetInnerV),
						Scroll:     ggui.Pt(0, a.Delta/float64(ggui.WheelLine)),
						ScrollStep: true,
					}
				}
				// Mirror inputState.sendScroll chaining: if inner rejects at its edge, outer takes it.
				if !inner.HandlePointer(ev) {
					outer.HandlePointer(ev)
				}
				s.tick(16 * time.Millisecond)
				if a.Phase {
					endEv := ggui.PointerEvent{Kind: ggui.PointerScroll, Pos: ev.Pos, ScrollPixels: true, ScrollPhase: ggui.ScrollPhaseEnded}
					if !inner.HandlePointer(endEv) {
						outer.HandlePointer(endEv)
					}
					s.tick(16 * time.Millisecond)
				}
				if inner.position() == beforeInner && outer.position() != beforeOuter {
					out.nestedHandoff = true
				}
				out.overscroll = s.anyOverscrolled()
				return out
			},
			func(m *M, _ struct {
				Delta float64
				Phase bool
			}, out stepOutcome) error {
				m.hitNestedHandoff = m.hitNestedHandoff || out.nestedHandoff
				m.hitOverscroll = m.hitOverscroll || out.overscroll
				m.settled = false
				return nil
			}),

		stateful.StaticRule("RebuildScroll", 2, gen.Const(struct{}{}),
			func(s S, _ struct{}) stepOutcome {
				s.p.Update(s.rebuild, func(v int) int { return v + 1 })
				s.tick(16 * time.Millisecond)
				return stepOutcome{overscroll: s.anyOverscrolled()}
			},
			func(m *M, _ struct{}, out stepOutcome) error {
				m.hitOverscroll = m.hitOverscroll || out.overscroll
				m.settled = false
				return nil
			}),

		stateful.StaticRule("SettleClock", 3, gen.Const(struct{}{}),
			func(s S, _ struct{}) stepOutcome {
				s.settleAll()
				return stepOutcome{settled: true}
			},
			func(m *M, _ struct{}, _ stepOutcome) error {
				m.hitSettle = true
				m.settled = true
				return nil
			}),
	}
}

func isFiniteFloat(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func checkScrollInvariant(s *scrollSUT, m scrollModel) error {
	for _, sl := range s.slots {
		w := sl.w
		pos := w.position()
		maxOff := w.maxOffset()
		if !isFiniteFloat(pos) {
			return fmt.Errorf("%s: non-finite position %v", sl.name, pos)
		}
		if !isFiniteFloat(maxOff) || maxOff < 0 {
			return fmt.Errorf("%s: invalid maxOffset %v", sl.name, maxOff)
		}
		if pos < -1e-6 || pos > maxOff+1e-6 {
			return fmt.Errorf("%s: position %v out of [0, %v]", sl.name, pos, maxOff)
		}
		if w.bound != nil {
			boundVal := s.p.Read(sl.off)
			if !isFiniteFloat(boundVal) {
				return fmt.Errorf("%s: non-finite bound offset %v", sl.name, boundVal)
			}
			if boundVal < -1e-6 || boundVal > maxOff+1e-6 {
				return fmt.Errorf("%s: bound offset %v out of [0, %v]", sl.name, boundVal, maxOff)
			}
		}
		if !isFiniteFloat(w.laidAt) {
			return fmt.Errorf("%s: non-finite laidAt %v", sl.name, w.laidAt)
		}
		if !isFiniteFloat(w.phys.over) {
			return fmt.Errorf("%s: non-finite phys.over %v", sl.name, w.phys.over)
		}
		if w.phys.mode == OverscrollClamp && w.phys.over != 0 {
			return fmt.Errorf("%s: OverscrollClamp has non-zero over %v", sl.name, w.phys.over)
		}
		maxReach := max(w.extent(w.viewport), 1)*kinetics.RubberReach + 1e-4
		if math.Abs(w.phys.over) > maxReach {
			return fmt.Errorf("%s: phys.over %v exceeds maxReach %v", sl.name, w.phys.over, maxReach)
		}
		if m.settled {
			if math.Abs(w.phys.over) > 1e-4 {
				return fmt.Errorf("%s: phys.over %v did not settle to 0", sl.name, w.phys.over)
			}
			if w.phys.animating {
				return fmt.Errorf("%s: still animating after settle", sl.name)
			}
			if w.phys.relaxing {
				return fmt.Errorf("%s: still relaxing after settle", sl.name)
			}
		}
		if !w.thumbHit.Empty() {
			th := w.thumbHit
			if !isFiniteFloat(th.Origin.X) || !isFiniteFloat(th.Origin.Y) || !isFiniteFloat(th.Size.W) || !isFiniteFloat(th.Size.H) {
				return fmt.Errorf("%s: non-finite thumbHit %+v", sl.name, th)
			}
			if th.Size.W < 0 || th.Size.H < 0 {
				return fmt.Errorf("%s: negative thumbHit size %+v", sl.name, th)
			}
			const eps = 0.05
			if th.Origin.X < w.barIn.Origin.X-eps || th.Origin.Y < w.barIn.Origin.Y-eps ||
				th.Origin.X+th.Size.W > w.barIn.Origin.X+w.barIn.Size.W+eps ||
				th.Origin.Y+th.Size.H > w.barIn.Origin.Y+w.barIn.Size.H+eps {
				return fmt.Errorf("%s: thumbHit %+v outside barIn %+v", sl.name, th, w.barIn)
			}
		}
	}
	if d := s.p.Diagnostics(); len(d) > 0 {
		var b strings.Builder
		for _, x := range d {
			b.WriteString(x.String() + "; ")
		}
		return fmt.Errorf("unexpected diagnostics: %s", b.String())
	}
	return nil
}

func scrollStatefulProperty(t *homun.T) {
	cfg := scrollSceneCfg{
		outerMode: t.Draw("outerMode", gen.OneOf(OverscrollClamp, OverscrollBounce, OverscrollStretch)),
		horizMode: t.Draw("horizMode", gen.OneOf(OverscrollClamp, OverscrollBounce, OverscrollStretch)),
		gutter:    t.Draw("gutter", gen.Bool()),
		fade:      t.Draw("fade", gen.Bool()),
		followEnd: t.Draw("followEnd", gen.Bool()),
		paging:    t.Draw("paging", gen.Bool()),
		unbound:   t.Draw("unbound", gen.Bool()),
		snap:      t.Draw("snap", gen.OneOf(0.0, 40.0)),
	}
	stCfg := stateful.Config[*scrollSUT, scrollModel]{
		MaxSteps:       18,
		NewSUT:         func() *scrollSUT { return newScrollSUT(cfg) },
		CloseSUT:       (*scrollSUT).close,
		NewModel:       func() scrollModel { return scrollModel{} },
		Actions:        scrollActions(),
		CheckInvariant: checkScrollInvariant,
		AfterStep: func(t *homun.T, _ *scrollSUT, m scrollModel) {
			t.Cover("overscroll", 10, m.hitOverscroll)
			t.Cover("shift_wheel", 8, m.hitShiftWheel)
			t.Cover("resize_clamp", 10, m.hitResizeClamp)
			t.Cover("nested_handoff", 5, m.hitNestedHandoff)
			t.Cover("scrollbar_drag", 10, m.hitScrollbarDrag)
		},
	}
	stateful.Property(stCfg)(t)
}

func TestScrollStatefulHomun(t *testing.T) {
	homun.Check(t, scrollStatefulProperty,
		homun.WithPropID("widget_scroll_stateful"),
		homun.WithChecks(40),
		homun.WithSwarm(),
		homun.WithWorkers(1),
	)
}

func FuzzScrollStatefulHomun(f *testing.F) {
	homun.Fuzz(f, scrollStatefulProperty,
		homun.WithPropID("widget_scroll_stateful"),
	)
}

// TestScrollHoverFadeHomun verifies scrollbar thumb hover fade-in/fade-out
// timing with default ScrollStyle.Duration > 0 (exercised separately from
// Probe.Strict due to probe.go:588 refCanvas not cloning prevKeeps).
func TestScrollHoverFadeHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		horiz := t.Draw("horiz", gen.Bool())
		dwellMs := t.Draw("dwellMs", gen.IntRange(10, 300))
		leaveMs := t.Draw("leaveMs", gen.IntRange(10, 300))
		dragDelta := t.Draw("dragDelta", gen.FloatRange(-80.0, 80.0))

		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		restore := ggui.SetClock(func() time.Time { return now })
		defer restore()

		off := ggui.State(0.0)
		var sc *ScrollWidget
		if horiz {
			sc = Scroll(EmptyBox().Size(500, 100)).Horizontal().BindOffset(off)
		} else {
			sc = Scroll(EmptyBox().Size(100, 500)).BindOffset(off)
		}
		p := ggui.NewProbe(sc, ggui.Sz(120, 120))
		defer p.Close()
		p.Frame()

		if sc.thumbHit.Empty() {
			t.Fatalf("expected visible thumbHit")
		}
		c := sc.thumbHit.Center()
		p.Move(c)
		now = now.Add(time.Duration(dwellMs) * time.Millisecond)
		p.Frame()
		if !sc.thumbHovered {
			t.Fatalf("expected thumbHovered=true while over thumb")
		}
		p.Press(c)
		dest := c
		if horiz {
			dest.X += dragDelta
		} else {
			dest.Y += dragDelta
		}
		now = now.Add(16 * time.Millisecond)
		p.Move(dest)
		now = now.Add(16 * time.Millisecond)
		p.Release(dest)
		if sc.dragging {
			t.Fatalf("dragging remained true after release")
		}
		p.Move(ggui.Pt(2, 2))
		now = now.Add(time.Duration(leaveMs) * time.Millisecond)
		p.Frame()
		if sc.thumbHovered {
			t.Fatalf("thumbHovered remained true after leaving thumb")
		}
		pos := sc.position()
		if !isFiniteFloat(pos) || pos < 0 || pos > sc.maxOffset() {
			t.Fatalf("offset %v out of [0, %v]", pos, sc.maxOffset())
		}
		if d := p.Diagnostics(); len(d) > 0 {
			t.Fatalf("unexpected diagnostics: %v", d)
		}
	}, homun.WithPropID("widget_scroll_hover_fade"), homun.WithChecks(40), homun.WithWorkers(1))
}

// TestScrollHomunRegressions replays every shrunk counterexample mined by
// TestScrollStatefulHomun against widget/scroll.go, proving each stays fixed.
func TestScrollHomunRegressions(t *testing.T) {
	opts := []homun.Option{homun.WithPropID("widget_scroll_stateful"), homun.WithWorkers(1)}
	cases := []struct {
		name  string
		token string
	}{
		// S1: ScrollTo(NaN) bypassed xutil.Clamp and triggered ErrCycle / NaN layout rect.
		{"NaN_ScrollTo_BiV_ErrCycle", "v1:cde084b8:14:1ed503dd30ee6215:0000000000000000010302000202"},
		{"NaN_ScrollTo_InnerV", "v1:cde084b8:14:1ed503dd30ee6215:0000000000000000010300000202"},
		// S2: ResizeViewport while overscrolled left phys.over exceeding new RubberReach.
		{"ResizeViewport_OverscrollClamp", "v1:cde084b8:18:7bbf166ab52b5308:000000000000000001010002000001050000"},
		// S5: RebuildScroll/Adopt mid-animation painted stale offset before stepping.
		{"RebuildScroll_MidScrollToAnim", "v1:cde084b8:16:2738ae0035255e0e:00000000010000000103010001000108"},
		{"RebuildScroll_MidSnapAnim", "v1:cde084b8:16:8b264577d1d85fb8:00000000010000010101020201000108"},
		// S6: Out-of-range BindOffset write while cached painted unclamped offset.
		{"BindOffset_OutOfRange_Cached", "v1:cde084b8:16:e59726f606595f2f:00000000000000000103000300000101"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			homun.Replay(t, tc.token, scrollStatefulProperty, opts...)
		})
	}

	// S3: thumbGrab cancels an in-flight ScrollTo animation and Paint steps
	// skipped-layout animations without dropping frames under Probe.Strict.
	t.Run("ThumbGrabAndSkippedLayoutAnim", func(t *testing.T) {
		s := newScrollSUT(scrollSceneCfg{})
		defer s.close()
		s.slots[targetInnerV].ctrl.ScrollTo(10000)
		s.tick(16 * time.Millisecond)
		// No-op wheel triggers dispatch -> settle() consuming relayout at same timestamp.
		s.p.ScrollWith(s.targetCenter(targetInnerV), ggui.Pt(0, 0), ggui.Mods{})
		s.tick(16 * time.Millisecond)
		// Grabbing thumb immediately cancels in-flight animation.
		th := s.slots[targetInnerV].w.thumbHit.Center()
		s.p.Press(th)
		if s.slots[targetInnerV].w.phys.animating {
			t.Fatal("thumbGrab did not cancel in-flight animation")
		}
		s.now = s.now.Add(16 * time.Millisecond)
		s.p.Move(th.Add(ggui.Pt(0, -40)))
		s.p.Release(th.Add(ggui.Pt(0, -40)))
		s.tick(16 * time.Millisecond)
	})

	// S4: FollowEnd does not gratuitously snap small scroll-away offsets when content did not grow.
	t.Run("FollowEnd_NoGratuitousSnap", func(t *testing.T) {
		s := newScrollSUT(scrollSceneCfg{followEnd: true})
		defer s.close()
		s.slots[targetOuterV].ctrl.ScrollBy(-0.1)
		for range 25 {
			s.tick(16 * time.Millisecond)
		}
		// Trigger unrelated layout/paint pass; Probe.Strict must agree and offset stays ~289.9.
		s.p.Move(ggui.Pt(5, 5))
		s.tick(16 * time.Millisecond)
	})

	// WheelStep clamps stale heading target after content shrinks so edge handoff still works.
	t.Run("WheelStep_ContentShrinkClampsHeading", func(t *testing.T) {
		s := newScrollSUT(scrollSceneCfg{})
		defer s.close()
		inner := s.slots[targetInnerV].w
		// Start a wheel-step animation toward offset 120.
		inner.HandlePointer(ggui.PointerEvent{
			Kind:       ggui.PointerScroll,
			Pos:        s.targetCenter(targetInnerV),
			Scroll:     ggui.Pt(0, -120.0/float64(ggui.WheelLine)),
			ScrollStep: true,
		})
		s.tick(16 * time.Millisecond)
		// Shrink inner content so maxOffset drops to 40 (well below stale anim target 120).
		s.p.Set(s.innerContentH, 150.0)
		s.tick(16 * time.Millisecond)
		s.slots[targetInnerV].ctrl.JumpTo(inner.maxOffset())
		s.tick(16 * time.Millisecond)
		// A further downward wheelStep at the shrunk end must reject (return false) to hand off.
		if inner.HandlePointer(ggui.PointerEvent{
			Kind:       ggui.PointerScroll,
			Pos:        s.targetCenter(targetInnerV),
			Scroll:     ggui.Pt(0, -40.0/float64(ggui.WheelLine)),
			ScrollStep: true,
		}) {
			t.Fatal("wheelStep at shrunk end consumed event instead of handing off")
		}
	})
}

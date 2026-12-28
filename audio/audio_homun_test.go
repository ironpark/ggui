package audio_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ggstaxx/ggau"
	"github.com/ggstaxx/ggau/ggautest"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/audio"
	"github.com/ironpark/ggui/audio/audiotest"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// TestHomunOpenAsyncNeverLeaksOrDoubleCloses verifies inside testing/synctest
// that for every combination of open delay, error, cancel timing, and unmount
// timing, every opened resource is delivered to done OR closed by closeOut
// exactly once (never leaked, never double-closed).
func TestHomunOpenAsyncNeverLeaksOrDoubleCloses(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		openDelay := time.Duration(t.Draw("openDelayMs", gen.IntRange(0, 40))) * time.Millisecond
		openErr := t.Draw("openErr", gen.BoolP(0.2))
		ignoreCtx := t.Draw("ignoreCtx", gen.BoolP(0.3))
		cancelMode := t.Draw("cancelMode", gen.OneOf("none", "cleanup", "unmount"))
		cancelDelay := time.Duration(t.Draw("cancelDelayMs", gen.IntRange(0, 50))) * time.Millisecond

		homun.SyncTest(t, func(t *homun.T) {
			show := ggui.State(true)
			var openedCount atomic.Int32
			var closedCount atomic.Int32
			var doneCount atomic.Int32
			var errCount atomic.Int32
			var cancelFn ggui.Cleanup

			p := ggui.NewProbe(ggui.If(show, func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					return ui.Button("Open", func(u ggui.UI) {
						cancelFn = audio.OpenAsync(
							u,
							1,
							func(ctx context.Context, v int) (int, error) {
								if openDelay > 0 {
									if ignoreCtx {
										time.Sleep(openDelay)
									} else {
										select {
										case <-time.After(openDelay):
										case <-ctx.Done():
											return 0, ctx.Err()
										}
									}
								}
								if openErr {
									return 0, errors.New("boom")
								}
								openedCount.Add(1)
								return v, nil
							},
							func(int) {
								closedCount.Add(1)
							},
							func(_ ggui.UI, _ int, err error) {
								if err != nil {
									errCount.Add(1)
									return
								}
								doneCount.Add(1)
							},
						)
					})
				})
			}), ggui.Sz(160, 60))
			defer p.Close()
			p.Frame()

			p.Tap("Open")

			switch cancelMode {
			case "cleanup":
				if cancelDelay > 0 {
					homun.Advance(cancelDelay)
				}
				if cancelFn != nil {
					cancelFn()
				}
			case "unmount":
				if cancelDelay > 0 {
					homun.Advance(cancelDelay)
				}
				p.Set(show, false)
				p.Frame()
			}

			// Advance virtual clock past all work and drain frames.
			homun.Advance(100 * time.Millisecond)
			p.Frame()
			homun.Settle()
			p.Frame()
			homun.Settle()

			opened := openedCount.Load()
			closed := closedCount.Load()
			delivered := doneCount.Load()

			// Fundamental ownership conservation law:
			// Every opened resource must be accounted for exactly once.
			if delivered+closed != opened {
				t.Fatalf("ownership violation: opened=%d delivered=%d closed=%d (mode=%s openDelay=%v cancelDelay=%v ignoreCtx=%v)",
					opened, delivered, closed, cancelMode, openDelay, cancelDelay, ignoreCtx)
			}
			if openErr && opened != 0 {
				t.Fatalf("opened=%d on openErr=true", opened)
			}
			t.Cover("opened", 50, opened == 1)
			t.Cover("delivered", 15, delivered == 1)
			t.Cover("closed_leak_guard", 5, closed == 1)
		})
	}, homun.WithChecks(120))
}

type ctrlSUT struct {
	w        *ggautest.World
	eng      *ggau.Engine
	p        *ggui.Probe
	ctrl     *audio.Controller
	sliderPt ggui.Rect
}

type ctrlModel struct {
	playing   bool
	ended     bool
	scrubbing bool
	vol       float64
	muted     bool
	loop      bool
	closed    bool
}

// toggled is what a tap on Toggle did. The player runs on its own goroutine,
// so the clip may run out around the tap: ran tells that it did, and then a
// tap meant to pause may have started it again instead.
type toggled struct {
	before, after ggau.PlayerState
	ran           bool
}

func TestHomunControllerStateful(t *testing.T) {
	t.Parallel()
	stateful.Run(t, stateful.Config[*ctrlSUT, ctrlModel]{
		Init: func(t *homun.T) (*ctrlSUT, ctrlModel) {
			w := ggautest.NewWorld()
			eng := w.Engine(ggau.Config{})
			clip := makeToneClip(t.TB(), 0.6, 2, 0.5)
			var ctrl *audio.Controller
			p := ggui.NewProbe(ggui.Component(func(b ggui.Build) ggui.Widget {
				ctrl = audio.NewController(b, eng, clip.Source())
				return widget.Column(
					ui.Button("Toggle", ctrl.Toggle),
					ui.Slider(ctrl.Progress(), 0, 1).Step(0).OnCommit(ctrl.SeekProgress).Name("Seek"),
					audio.LevelMeter(eng).BindActive(ctrl.Playing()).Name("Meter"),
				).Gap(4)
			}), ggui.Sz(260, 120))
			p.Strict()
			p.Frame()
			slider, ok := p.FindRole(ggui.RoleSlider, "Seek")
			if !ok {
				t.Fatal("Seek slider missing")
			}
			return &ctrlSUT{w: w, eng: eng, p: p, ctrl: ctrl, sliderPt: slider.Rect}, ctrlModel{vol: 1}
		},
		CloseSUTErr: func(s *ctrlSUT) error {
			s.p.Close()
			return s.eng.Close()
		},
		CheckInvariant: func(s *ctrlSUT, m ctrlModel) error {
			if m.closed {
				if st := s.p.Read(s.ctrl.State()); st != ggau.Closed {
					return homun.WithFailureID("ctrl:closed_state", fmt.Errorf("state=%v want Closed", st))
				}
				return nil
			}
			if got := s.p.Read(s.ctrl.Playing()); got != (s.p.Read(s.ctrl.State()) == ggau.Playing) {
				return homun.WithFailureID("ctrl:playing_desync", fmt.Errorf("Playing=%v State=%v", got, s.p.Read(s.ctrl.State())))
			}
			if prog := s.p.Read(s.ctrl.Progress()); math.IsNaN(prog) || prog < 0 || prog > 1 {
				return homun.WithFailureID("ctrl:progress_range", fmt.Errorf("progress=%v out of [0,1]", prog))
			}
			if math.Abs(s.ctrl.Player().Volume()-m.vol) > 1e-6 {
				return homun.WithFailureID("ctrl:vol_mismatch", fmt.Errorf("player vol=%v want %v", s.ctrl.Player().Volume(), m.vol))
			}
			if s.ctrl.Player().Muted() != m.muted {
				return homun.WithFailureID("ctrl:muted_mismatch", fmt.Errorf("player muted=%v want %v", s.ctrl.Player().Muted(), m.muted))
			}
			if s.ctrl.Player().Loop() != m.loop {
				return homun.WithFailureID("ctrl:loop_mismatch", fmt.Errorf("player loop=%v want %v", s.ctrl.Player().Loop(), m.loop))
			}
			return nil
		},
		Actions: []stateful.ActionSpec[*ctrlSUT, ctrlModel]{
			stateful.NoArgRule("Toggle", 5,
				func(s *ctrlSUT) toggled {
					s.p.WaitFor(func() bool { return s.p.Read(s.ctrl.State()) == s.ctrl.Player().State() }, time.Second)
					before, done := s.ctrl.Player().State(), s.ctrl.Player().Done()
					s.p.Tap("Toggle")
					s.p.WaitFor(func() bool { return s.p.Read(s.ctrl.State()) == s.ctrl.Player().State() }, time.Second)
					got := toggled{before: before, after: s.p.Read(s.ctrl.State())}
					if before != ggau.Ended {
						select {
						case <-done:
							got.ran = true
						default:
						}
					}
					return got
				},
				func(m *ctrlModel, got toggled) error {
					m.playing, m.ended = got.after == ggau.Playing, got.after == ggau.Ended
					switch {
					case got.after == ggau.Ended && got.ran:
						return nil
					case got.before == ggau.Playing && !got.ran && got.after != ggau.Paused:
						return fmt.Errorf("after pause toggle (before=%v) got %v", got.before, got.after)
					case got.before == ggau.Playing && got.ran && got.after != ggau.Playing && got.after != ggau.Paused:
						return fmt.Errorf("after a toggle as the clip ended (before=%v) got %v", got.before, got.after)
					case got.before != ggau.Playing && got.after != ggau.Playing:
						return fmt.Errorf("after play toggle (before=%v) got %v", got.before, got.after)
					}
					return nil
				},
				stateful.WithNoArgPre(func(m ctrlModel) bool { return !m.closed && !m.scrubbing }),
			),
			stateful.StaticRule("Advance", 6, gen.IntRange(1, 15),
				func(s *ctrlSUT, steps int) ggau.PlayerState {
					audiotest.Advance(s.p, s.w, time.Duration(steps)*20*time.Millisecond)
					s.p.WaitFor(func() bool { return s.p.Read(s.ctrl.State()) == s.ctrl.Player().State() }, time.Second)
					return s.p.Read(s.ctrl.State())
				},
				func(m *ctrlModel, _ int, got ggau.PlayerState) error {
					if got == ggau.Ended {
						m.playing = false
						m.ended = true
					}
					return nil
				},
				stateful.RuleOpts[ctrlModel, int]{
					Pre: func(m ctrlModel, _ int) bool { return !m.closed },
				},
			),
			stateful.StaticRule("Scrub", 4, gen.IntRange(0, 100),
				func(s *ctrlSUT, pct int) struct {
					prog  float64
					state ggau.PlayerState
				} {
					f := float64(pct) / 100.0
					pt := ggui.Pt(s.sliderPt.Origin.X+s.sliderPt.Size.W*f, s.sliderPt.Center().Y)
					s.p.Press(pt)
					s.p.Move(pt)
					s.p.Release(pt)
					audiotest.Advance(s.p, s.w, 20*time.Millisecond)
					s.p.WaitFor(func() bool { return s.p.Read(s.ctrl.State()) == s.ctrl.Player().State() }, time.Second)
					return struct {
						prog  float64
						state ggau.PlayerState
					}{
						prog:  s.p.Read(s.ctrl.Progress()),
						state: s.p.Read(s.ctrl.State()),
					}
				},
				func(m *ctrlModel, _ int, got struct {
					prog  float64
					state ggau.PlayerState
				}) error {
					if got.prog < 0 || got.prog > 1 {
						return fmt.Errorf("scrub progress out of range: %v", got.prog)
					}
					if got.state == ggau.Ended {
						m.playing = false
						m.ended = true
					}
					return nil
				},
				stateful.RuleOpts[ctrlModel, int]{
					Pre: func(m ctrlModel, _ int) bool { return !m.closed && !m.scrubbing },
				},
			),
			stateful.StaticRule("SetVolume", 3, gen.IntRange(0, 150),
				func(s *ctrlSUT, pct int) float64 {
					v := float64(pct) / 100.0
					s.p.Set(s.ctrl.Volume(), v)
					s.p.Frame()
					return s.p.Read(s.ctrl.Volume())
				},
				func(m *ctrlModel, pct int, got float64) error {
					m.vol = float64(pct) / 100.0
					if math.Abs(got-m.vol) > 1e-6 {
						return fmt.Errorf("vol=%v want %v", got, m.vol)
					}
					return nil
				},
				stateful.RuleOpts[ctrlModel, int]{
					Pre: func(m ctrlModel, _ int) bool { return !m.closed },
				},
			),
			stateful.NoArgRule("ToggleMute", 2,
				func(s *ctrlSUT) bool {
					s.p.Set(s.ctrl.Muted(), !s.p.Read(s.ctrl.Muted()))
					s.p.Frame()
					return s.p.Read(s.ctrl.Muted())
				},
				func(m *ctrlModel, got bool) error {
					m.muted = !m.muted
					if got != m.muted {
						return fmt.Errorf("muted=%v want %v", got, m.muted)
					}
					return nil
				},
				stateful.WithNoArgPre(func(m ctrlModel) bool { return !m.closed }),
			),
			stateful.NoArgRule("ToggleLoop", 2,
				func(s *ctrlSUT) bool {
					s.p.Set(s.ctrl.Loop(), !s.p.Read(s.ctrl.Loop()))
					s.p.Frame()
					return s.p.Read(s.ctrl.Loop())
				},
				func(m *ctrlModel, got bool) error {
					m.loop = !m.loop
					if got != m.loop {
						return fmt.Errorf("loop=%v want %v", got, m.loop)
					}
					return nil
				},
				stateful.WithNoArgPre(func(m ctrlModel) bool { return !m.closed }),
			),
		},
		MaxSteps: 20,
	}, homun.WithChecks(40))
}

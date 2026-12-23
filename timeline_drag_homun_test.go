package ggui

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

const (
	timelinePropID    = "timeline_stateful_homun"
	tweenSpringPropID = "tween_spring_stateful_homun"
	dragPropID        = "drag_lifecycle_homun"
)

var (
	tlBaseTime = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tlDurations = []time.Duration{
		0,
		-10 * time.Millisecond,
		1 * time.Nanosecond,
		1 * time.Millisecond,
		16 * time.Millisecond,
		100 * time.Millisecond,
		24 * time.Hour,
		math.MaxInt64,
	}

	tlRepeats = []int{-1, 0, 1, 2, 63, 64, 65, 1000}

	tlStepDeltas = []time.Duration{
		-50 * time.Millisecond,
		0,
		1 * time.Nanosecond,
		5 * time.Millisecond,
		16 * time.Millisecond,
		50 * time.Millisecond,
		200 * time.Millisecond,
		1 * time.Hour,
		24 * time.Hour,
	}

	tlSeekValues = []float64{
		-2.0, math.Copysign(0, -1), 0.0, 0.25, 0.5, 0.999999, 1.0, 2.0,
		math.Inf(-1), math.Inf(1), math.NaN(),
	}

	tlStaggerSpans = []float64{-0.5, 0.0, 0.25, 0.5, 1.0, 1.5, math.NaN()}
)

type tlDoneMode uint8

const (
	tlDoneNone tlDoneMode = iota
	tlDoneCountOnly
	tlDonePlayOnce
	tlDoneReverseOnce
	tlDoneStop
	tlDoneSeekMid
	tlDoneSetDurZero
	tlDoneSetDurNeg
	tlDoneSetDur1ns
	tlDoneSetDur24h
	tlDoneDisposeOwner
	tlDoneAppendCallback
)

type tlSUT struct {
	p           *Probe
	w           *world
	tl          *TimelineValue
	now         time.Time
	doneMode    tlDoneMode
	doneFired   bool
	doneInStep  int
	doneTotal   int
	doneRecurse int
	disposed    bool
	reduced     bool
	idlePaused  bool
	decorative  int8 // -1 default, 0 false, 1 true
	dur         time.Duration
	repeats     int
	useAnimator bool
	stepErr     error
	lastStepRet bool
	stepChecked bool
}

type tlModel struct {
	disposed             bool
	sawPlay              bool
	sawRepeat            bool
	sawAlternate         bool
	sawReduced           bool
	sawIdlePause         bool
	sawIdleResume        bool
	sawDisposed          bool
	sawReentrant         bool
	sawReentrantDurZero  bool
	sawDurZeroInRepeat   bool
	sawSeekNaN           bool
	sawStaggerNaN        bool
	sawPostDisposeAction bool
}

func newTLSUT() *tlSUT {
	s := &tlSUT{
		now:        tlBaseTime,
		decorative: -1,
		dur:        100 * time.Millisecond,
	}
	s.p = NewProbe(Empty(), Sz(100, 100)).Setup(func() {
		s.tl = Timeline(s.dur)
		// Eagerly attach RunningSource so we verify sync on every transition.
		_ = s.tl.RunningSource()
		s.tl.OnDone(s.onDone)
	})
	s.w = s.p.world()
	s.p.Frame()
	return s
}

func (s *tlSUT) close() {
	if s.p != nil && !s.disposed {
		s.p.Close()
		s.disposed = true
	}
}

func (s *tlSUT) disposeOwner() {
	if !s.disposed {
		s.p.Close()
		s.disposed = true
	}
}

func (s *tlSUT) setReducedMotion(v bool) {
	s.reduced = v
	env := reactive.Peek(s.w.environment()).With(ReducedMotionKey, v)
	reactive.Set(s.w.environment(), env)
}

func (s *tlSUT) setIdlePaused(v bool) {
	if s.disposed {
		return
	}
	s.idlePaused = v
	s.p.frameLoop.decorativePaused = v
}

func (s *tlSUT) onDone() {
	s.doneInStep++
	s.doneTotal++
	if s.doneMode == tlDoneCountOnly || s.doneMode == tlDoneNone || s.doneFired {
		return
	}
	s.doneFired = true
	mode := s.doneMode
	s.doneRecurse++
	defer func() { s.doneRecurse-- }()
	if s.doneRecurse > 4 {
		return
	}
	switch mode {
	case tlDonePlayOnce:
		s.tl.Play()
	case tlDoneReverseOnce:
		s.tl.Reverse()
	case tlDoneStop:
		s.tl.Stop()
	case tlDoneSeekMid:
		s.tl.Seek(0.37)
	case tlDoneSetDurZero:
		s.dur = 0
		s.tl.Duration(0)
	case tlDoneSetDurNeg:
		s.dur = -5 * time.Millisecond
		s.tl.Duration(-5 * time.Millisecond)
	case tlDoneSetDur1ns:
		s.dur = time.Nanosecond
		s.tl.Duration(time.Nanosecond)
	case tlDoneSetDur24h:
		s.dur = 24 * time.Hour
		s.tl.Duration(24 * time.Hour)
	case tlDoneDisposeOwner:
		s.disposeOwner()
	case tlDoneAppendCallback:
		if len(s.tl.done) < 8 {
			s.tl.OnDone(func() { s.doneInStep++; s.doneTotal++ })
		}
	}
}

func (s *tlSUT) checkAnimatorIntegrity() error {
	a := &s.w.anims
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.list) != len(a.origins) {
		return homun.WithFailureID("timeline_drag:anim_origins_len",
			fmt.Errorf("len(list)=%d != len(origins)=%d", len(a.list), len(a.origins)))
	}
	seen := make(map[stepper]int, len(a.list))
	for i, st := range a.list {
		if st.slot().index != i {
			return homun.WithFailureID("timeline_drag:anim_slot_index",
				fmt.Errorf("entry %d has slot.index=%d", i, st.slot().index))
		}
		if prev, dup := seen[st]; dup {
			return homun.WithFailureID("timeline_drag:anim_dup",
				fmt.Errorf("duplicate stepper at %d and %d", prev, i))
		}
		seen[st] = i
	}
	return nil
}

func (s *tlSUT) checkInvariants(m tlModel) error {
	if s.stepErr != nil {
		return s.stepErr
	}
	if err := s.checkAnimatorIntegrity(); err != nil {
		return err
	}
	p := reactive.Peek(s.tl)
	if math.IsNaN(p) || math.IsInf(p, 0) || p < 0 || p > 1 {
		return homun.WithFailureID("timeline_drag:tl_progress_range",
			fmt.Errorf("timeline progress=%v out of finite [0, 1]", p))
	}
	if got := reactive.Peek(s.tl.RunningSource()); got != s.tl.Running() {
		return homun.WithFailureID("timeline_drag:tl_running_sig_mismatch",
			fmt.Errorf("RunningSource=%v != Running=%v", got, s.tl.Running()))
	}
	if s.doneInStep > maxDoneCallbacksPerStep+4 {
		// Allow extra callbacks appended via tlDoneAppendCallback (up to 8 total callbacks).
		maxAllowed := (maxDoneCallbacksPerStep + 2) * max(len(s.tl.done), 1)
		if s.doneInStep > maxAllowed {
			return homun.WithFailureID("timeline_drag:tl_done_unbounded",
				fmt.Errorf("doneInStep=%d exceeds bound %d (callbacks=%d)", s.doneInStep, maxAllowed, len(s.tl.done)))
		}
	}
	if s.stepChecked && s.lastStepRet != s.tl.Running() {
		return homun.WithFailureID("timeline_drag:tl_step_return_mismatch",
			fmt.Errorf("step returned %v but Running()=%v", s.lastStepRet, s.tl.Running()))
	}
	if s.disposed {
		if s.tl.Running() {
			return homun.WithFailureID("timeline_drag:tl_disposed_running",
				fmt.Errorf("disposed timeline still running"))
		}
		if s.w.anims.registered(s.tl) || slices.Contains(s.w.anims.list, stepper(s.tl)) {
			return homun.WithFailureID("timeline_drag:tl_disposed_leaked",
				fmt.Errorf("disposed timeline still registered in w.anims.list"))
		}
	}
	if !s.tl.Running() && s.useAnimator {
		if s.w.anims.registered(s.tl) || slices.Contains(s.w.anims.list, stepper(s.tl)) {
			return homun.WithFailureID("timeline_drag:tl_stopped_registered",
				fmt.Errorf("stopped timeline still registered in w.anims.list"))
		}
	}
	_ = m
	return nil
}

func (s *tlSUT) callWithPanicGuard(op string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			s.stepErr = homun.WithFailureID("timeline_drag:tl_panic",
				fmt.Errorf("%s panicked: %v", op, r))
		}
	}()
	fn()
}

func timelineStatefulConfig() stateful.Config[*tlSUT, tlModel] {
	return stateful.Config[*tlSUT, tlModel]{
		MaxSteps:       40,
		NewSUT:         newTLSUT,
		CloseSUT:       func(s *tlSUT) { s.close() },
		NewModel:       func() tlModel { return tlModel{} },
		CheckInvariant: func(s *tlSUT, m tlModel) error { return s.checkInvariants(m) },
		Actions: []stateful.ActionSpec[*tlSUT, tlModel]{
			stateful.NoArgRule("Play", 8,
				func(s *tlSUT) int {
					s.doneInStep = 0
					s.doneFired = false
					s.stepChecked = false
					s.useAnimator = true
					s.callWithPanicGuard("Play", func() { s.tl.Play() })
					return s.doneInStep
				},
				func(m *tlModel, _ int) error {
					m.sawPlay = true
					if m.disposed {
						m.sawPostDisposeAction = true
					}
					return nil
				},
			),
			stateful.NoArgRule("Reverse", 6,
				func(s *tlSUT) int {
					s.doneInStep = 0
					s.doneFired = false
					s.stepChecked = false
					s.useAnimator = true
					s.callWithPanicGuard("Reverse", func() { s.tl.Reverse() })
					return s.doneInStep
				},
				func(m *tlModel, _ int) error {
					m.sawPlay = true
					return nil
				},
			),
			stateful.NoArgRule("Stop", 5,
				func(s *tlSUT) bool {
					s.stepChecked = false
					s.useAnimator = true
					s.callWithPanicGuard("Stop", func() { s.tl.Stop() })
					return s.tl.Running()
				},
				func(m *tlModel, _ bool) error {
					return nil
				},
			),
			stateful.StaticRule("Seek", 6, gen.ElementOf(tlSeekValues),
				func(s *tlSUT, p float64) float64 {
					s.stepChecked = false
					s.useAnimator = true
					s.callWithPanicGuard("Seek", func() { s.tl.Seek(p) })
					return reactive.Peek(s.tl)
				},
				func(m *tlModel, p, _ float64) error {
					if math.IsNaN(p) {
						m.sawSeekNaN = true
					}
					return nil
				},
			),
			stateful.StaticRule("SetDuration", 6, gen.ElementOf(tlDurations),
				func(s *tlSUT, d time.Duration) time.Duration {
					s.stepChecked = false
					s.dur = d
					s.tl.Duration(d)
					return d
				},
				func(*tlModel, time.Duration, time.Duration) error { return nil },
			),
			stateful.StaticRule("SetRepeat", 6, gen.ElementOf(tlRepeats),
				func(s *tlSUT, n int) int {
					s.stepChecked = false
					s.repeats = n
					s.tl.Repeat(n)
					return n
				},
				func(m *tlModel, n, _ int) error {
					if n != 0 {
						m.sawRepeat = true
					}
					return nil
				},
			),
			stateful.NoArgRule("ToggleAlternate", 4,
				func(s *tlSUT) bool {
					s.stepChecked = false
					s.tl.Alternate()
					return s.tl.alternate
				},
				func(m *tlModel, _ bool) error {
					m.sawAlternate = true
					return nil
				},
			),
			stateful.StaticRule("SetDecorative", 3, gen.IntRange(-1, 1),
				func(s *tlSUT, mode int) int {
					s.stepChecked = false
					s.decorative = int8(mode)
					if mode == 0 {
						s.tl.Decorative(false)
					} else if mode == 1 {
						s.tl.Decorative(true)
					}
					return mode
				},
				func(*tlModel, int, int) error { return nil },
			),
			stateful.StaticRule("SetReducedMotion", 5, gen.Bool(),
				func(s *tlSUT, v bool) bool {
					s.stepChecked = false
					s.setReducedMotion(v)
					return v
				},
				func(m *tlModel, v, _ bool) error {
					if v {
						m.sawReduced = true
					}
					return nil
				},
			),
			stateful.StaticRule("SetIdlePaused", 5, gen.Bool(),
				func(s *tlSUT, v bool) bool {
					s.stepChecked = false
					s.setIdlePaused(v)
					return v
				},
				func(m *tlModel, v, _ bool) error {
					if v {
						m.sawIdlePause = true
					} else if m.sawIdlePause {
						m.sawIdleResume = true
					}
					return nil
				},
			),
			stateful.StaticRule("ConfigureOnDone", 7, gen.IntRange(int(tlDoneNone), int(tlDoneAppendCallback)),
				func(s *tlSUT, mode int) tlDoneMode {
					s.stepChecked = false
					s.doneMode = tlDoneMode(mode)
					s.doneFired = false
					return s.doneMode
				},
				func(m *tlModel, mode int, _ tlDoneMode) error {
					if tlDoneMode(mode) >= tlDonePlayOnce {
						m.sawReentrant = true
					}
					if tlDoneMode(mode) == tlDoneSetDurZero {
						m.sawReentrantDurZero = true
						if m.sawRepeat {
							m.sawDurZeroInRepeat = true
						}
					}
					return nil
				},
			),
			stateful.StaticRule("StepDirect", 10, gen.ElementOf(tlStepDeltas),
				func(s *tlSUT, dt time.Duration) float64 {
					v, _ := s.stepDirect(dt)
					return v
				},
				func(*tlModel, time.Duration, float64) error { return nil },
			),
			stateful.StaticRule("StepAnimator", 10, gen.ElementOf(tlStepDeltas),
				func(s *tlSUT, dt time.Duration) float64 {
					s.doneInStep = 0
					s.doneFired = false
					s.stepChecked = false
					s.useAnimator = true
					s.now = s.now.Add(dt)
					s.callWithPanicGuard("anims.step", func() {
						s.w.anims.step(s.now)
					})
					return reactive.Peek(s.tl)
				},
				func(*tlModel, time.Duration, float64) error { return nil },
			),
			stateful.StaticRule("CheckDerived", 4, gen.Pair(gen.IntRange(-1, 3), gen.ElementOf(tlStaggerSpans)),
				func(s *tlSUT, p gen.Tuple2[int, float64]) float64 {
					s.stepChecked = false
					iv := reactive.Peek(s.tl.Interval(0.2, 0.8, EaseOut))
					_ = reactive.Peek(s.tl.Stagger(p.First, 3, p.Second, EaseLinear))
					_ = reactive.Peek(Interpolate(s.tl, 10.0, 20.0, LerpFloat))
					return iv
				},
				func(m *tlModel, p gen.Tuple2[int, float64], iv float64) error {
					if math.IsNaN(p.Second) {
						m.sawStaggerNaN = true
					}
					if math.IsNaN(iv) || math.IsInf(iv, 0) {
						return homun.WithFailureID("timeline_drag:tl_interval_nonfinite",
							fmt.Errorf("Interval returned %v", iv))
					}
					return nil
				},
			),
			stateful.NoArgRule("DisposeOwner", 3,
				func(s *tlSUT) bool {
					s.stepChecked = false
					s.useAnimator = true
					s.disposeOwner()
					return s.disposed
				},
				func(m *tlModel, _ bool) error {
					m.disposed = true
					m.sawDisposed = true
					return nil
				},
			),
		},
		Final: func(t *homun.T, s *tlSUT, m tlModel) {
			t.CoverBool("tl_saw_play", 40, 1, m.sawPlay)
			t.CoverBool("tl_saw_repeat", 30, 5, m.sawRepeat)
			t.CoverBool("tl_saw_reduced", 25, 5, m.sawReduced)
			t.CoverBool("tl_saw_disposed", 15, 10, m.sawDisposed)
			t.Sometimes("tl_reentrant_dur0", m.sawReentrantDurZero)
			t.Sometimes("tl_seek_nan", m.sawSeekNaN)
			t.Sometimes("tl_stagger_nan", m.sawStaggerNaN)
			t.Sometimes("tl_idle_pause_resume", m.sawIdlePause && m.sawIdleResume)
			t.Sometimes("tl_post_dispose_action", m.sawPostDisposeAction)
			if s.tl.Running() && s.tl.isDecorative() && s.idlePaused && s.w.anims.active() {
				// Only fail if no other stepper exists; here s.tl is the sole stepper.
				if len(s.w.anims.list) == 1 && s.w.anims.list[0] == s.tl {
					t.FailureID("timeline_drag:tl_idle_active")
					t.Fatalf("anims.active()=true while sole timeline is idle-paused")
				}
			}
		},
	}
}

func (s *tlSUT) stepDirect(dt time.Duration) (float64, bool) {
	s.doneInStep = 0
	s.doneFired = false
	s.useAnimator = false
	before := reactive.Peek(s.tl)
	wasRunning := s.tl.Running()
	wasIdlePaused := s.tl.isIdlePaused()
	s.now = s.now.Add(dt)
	var ret bool
	s.callWithPanicGuard("tl.step", func() {
		ret = s.tl.step(s.now)
	})
	s.lastStepRet = ret
	s.stepChecked = true
	after := reactive.Peek(s.tl)
	if wasRunning && wasIdlePaused && s.tl.isIdlePaused() && !s.disposed && after != before && s.stepErr == nil {
		s.stepErr = homun.WithFailureID("timeline_drag:tl_idle_pause_progress",
			fmt.Errorf("idle-paused timeline advanced from %v to %v", before, after))
	}
	return after, ret
}

func TestTimelineStatefulHomun(t *testing.T) {
	t.Parallel()
	cfg := timelineStatefulConfig()
	homun.Check(t, stateful.Property(cfg),
		homun.WithPropID(timelinePropID),
		homun.WithChecks(200),
	)
}

func FuzzTimelineStatefulHomun(f *testing.F) {
	cfg := timelineStatefulConfig()
	homun.Fuzz(f, stateful.Property(cfg),
		homun.WithPropID(timelinePropID),
	)
}

// --- Tween, Spring & Motion stateful miner ---

var (
	twTargets = []float64{-1000, -1, math.Copysign(0, -1), 0, 0.5, 1, 100, 1e6, math.Inf(-1), math.Inf(1), math.NaN()}
	twStiffs  = []float64{-10, 0, 170, 10000, math.NaN()}
	twDamps   = []float64{-5, 0, 18, 500, math.NaN()}
)

type twEaseMode uint8

const (
	twEaseLinear twEaseMode = iota
	twEaseNil
	twEaseOutBack
	twEaseReentrantSet
	twEaseReentrantJump
	twEaseReentrantDispose
)

type animSUT struct {
	p           *Probe
	w           *world
	tw          *TweenValue[float64]
	twColor     *TweenValue[color.Color]
	sp          *SpringValue[float64]
	mot         Motion
	now         time.Time
	disposed    bool
	easeMode    twEaseMode
	easeFired   bool
	retargetVal float64
	retargetSet bool
	stepErr     error
	motInit     bool
	motTarget   float64
	motDur      time.Duration
}

type animModel struct {
	disposed     bool
	sawTweenSet  bool
	sawSpringSet bool
	sawReentrant bool
	sawReduced   bool
	sawDisposed  bool
	sawMotion    bool
	sawColor     bool
}

func newAnimSUT() *animSUT {
	s := &animSUT{
		now: tlBaseTime,
	}
	s.p = NewProbe(Empty(), Sz(100, 100)).Setup(func() {
		s.tw = Tween(0.0, 100*time.Millisecond).Easing(s.easeFn)
		s.twColor = TweenColor(color.Black, 100*time.Millisecond)
		s.sp = Spring(0.0)
		_ = s.tw.RunningSource()
		_ = s.sp.RunningSource()
		_ = s.tw.TargetSource()
		_ = s.sp.TargetSource()
	})
	s.w = s.p.world()
	s.p.Frame()
	return s
}

func (s *animSUT) close() {
	if s.p != nil && !s.disposed {
		s.p.Close()
		s.disposed = true
	}
}

func (s *animSUT) easeFn(p float64) float64 {
	switch s.easeMode {
	case twEaseOutBack:
		return EaseOutBack(p)
	case twEaseReentrantSet:
		if !s.easeFired {
			s.easeFired = true
			s.retargetVal = 42.0
			s.retargetSet = true
			reactive.Set(s.tw, 42.0)
		}
		return p
	case twEaseReentrantJump:
		if !s.easeFired {
			s.easeFired = true
			reactive.Set(s.tw, s.tw.Target())
			s.tw.Jump(77.0)
		}
		return p
	case twEaseReentrantDispose:
		if !s.easeFired {
			s.easeFired = true
			s.close()
		}
		return p
	default:
		return EaseLinear(p)
	}
}

func (s *animSUT) checkInvariants() error {
	if s.stepErr != nil {
		return s.stepErr
	}
	a := &s.w.anims
	a.mu.Lock()
	if len(a.list) != len(a.origins) {
		a.mu.Unlock()
		return homun.WithFailureID("timeline_drag:anim_origins_len",
			fmt.Errorf("len(list)=%d != len(origins)=%d", len(a.list), len(a.origins)))
	}
	seen := make(map[stepper]int, len(a.list))
	for i, st := range a.list {
		if st.slot().index != i {
			a.mu.Unlock()
			return homun.WithFailureID("timeline_drag:anim_slot_index",
				fmt.Errorf("entry %d has slot.index=%d", i, st.slot().index))
		}
		if prev, dup := seen[st]; dup {
			a.mu.Unlock()
			return homun.WithFailureID("timeline_drag:anim_dup",
				fmt.Errorf("duplicate stepper at %d and %d", prev, i))
		}
		seen[st] = i
	}
	twReg := a.registered(s.tw) || slices.Contains(a.list, stepper(s.tw))
	spReg := a.registered(s.sp) || slices.Contains(a.list, stepper(s.sp))
	cReg := a.registered(s.twColor) || slices.Contains(a.list, stepper(s.twColor))
	a.mu.Unlock()

	if reactive.Peek(s.tw.RunningSource()) != s.tw.Running() {
		return homun.WithFailureID("timeline_drag:tw_running_sig_mismatch",
			fmt.Errorf("tween RunningSource=%v != Running=%v", reactive.Peek(s.tw.RunningSource()), s.tw.Running()))
	}
	if reactive.Peek(s.sp.RunningSource()) != s.sp.Running() {
		return homun.WithFailureID("timeline_drag:sp_running_sig_mismatch",
			fmt.Errorf("spring RunningSource=%v != Running=%v", reactive.Peek(s.sp.RunningSource()), s.sp.Running()))
	}
	if s.disposed {
		if s.tw.Running() || s.sp.Running() || s.twColor.Running() || twReg || spReg || cReg {
			return homun.WithFailureID("timeline_drag:anim_disposed_leaked",
				fmt.Errorf("disposed anim active/reg: tw=(%v,%v) sp=(%v,%v) c=(%v,%v)",
					s.tw.Running(), twReg, s.sp.Running(), spReg, s.twColor.Running(), cReg))
		}
	}
	if !s.tw.Running() && twReg {
		return homun.WithFailureID("timeline_drag:tw_inactive_registered",
			fmt.Errorf("stopped tween still registered"))
	}
	if !s.sp.Running() && spReg {
		return homun.WithFailureID("timeline_drag:sp_inactive_registered",
			fmt.Errorf("stopped spring still registered"))
	}
	if !s.twColor.Running() && cReg {
		return homun.WithFailureID("timeline_drag:twc_inactive_registered",
			fmt.Errorf("stopped color tween still registered"))
	}
	if s.retargetSet {
		s.retargetSet = false
		got := reactive.Peek(s.tw)
		wantFrom := s.tw.from
		same := got == wantFrom || (math.IsNaN(got) && math.IsNaN(wantFrom))
		if !same && s.tw.running && s.tw.start.IsZero() {
			return homun.WithFailureID("timeline_drag:tw_reentrant_set_overwrite",
				fmt.Errorf("reentrant Set(%v) inside Easing was overwritten: got=%v wantFrom=%v", s.retargetVal, got, wantFrom))
		}
	}
	return nil
}

func tweenSpringStatefulConfig() stateful.Config[*animSUT, animModel] {
	return stateful.Config[*animSUT, animModel]{
		MaxSteps:       40,
		NewSUT:         newAnimSUT,
		CloseSUT:       func(s *animSUT) { s.close() },
		NewModel:       func() animModel { return animModel{} },
		CheckInvariant: func(s *animSUT, _ animModel) error { return s.checkInvariants() },
		Actions: []stateful.ActionSpec[*animSUT, animModel]{
			stateful.StaticRule("TweenSet", 8, gen.ElementOf(twTargets),
				func(s *animSUT, target float64) float64 {
					s.retargetSet = false
					reactive.Set(s.tw, target)
					return reactive.Peek(s.tw)
				},
				func(m *animModel, _, _ float64) error {
					m.sawTweenSet = true
					return nil
				},
			),
			stateful.StaticRule("TweenJump", 4, gen.ElementOf(twTargets),
				func(s *animSUT, v float64) float64 {
					s.retargetSet = false
					s.tw.Jump(v)
					return reactive.Peek(s.tw)
				},
				func(*animModel, float64, float64) error { return nil },
			),
			stateful.StaticRule("TweenDuration", 4, gen.ElementOf(tlDurations),
				func(s *animSUT, d time.Duration) time.Duration {
					s.tw.Duration(d)
					return d
				},
				func(*animModel, time.Duration, time.Duration) error { return nil },
			),
			stateful.StaticRule("TweenDelay", 4, gen.ElementOf(tlDurations[:6]),
				func(s *animSUT, d time.Duration) time.Duration {
					s.tw.Delay(d)
					return d
				},
				func(*animModel, time.Duration, time.Duration) error { return nil },
			),
			stateful.StaticRule("TweenEasing", 5, gen.IntRange(int(twEaseLinear), int(twEaseReentrantDispose)),
				func(s *animSUT, mode int) twEaseMode {
					s.easeMode = twEaseMode(mode)
					s.easeFired = false
					if s.easeMode == twEaseNil {
						s.tw.Easing(nil)
					} else {
						s.tw.Easing(s.easeFn)
					}
					return s.easeMode
				},
				func(m *animModel, mode int, _ twEaseMode) error {
					if twEaseMode(mode) >= twEaseReentrantSet {
						m.sawReentrant = true
					}
					return nil
				},
			),
			stateful.StaticRule("TweenColorSet", 3, gen.Bool(),
				func(s *animSUT, white bool) color.Color {
					var c color.Color = color.Black
					if white {
						c = color.White
					}
					reactive.Set[color.Color](s.twColor, c)
					return c
				},
				func(m *animModel, _ bool, _ color.Color) error {
					m.sawColor = true
					return nil
				},
			),
			stateful.StaticRule("SpringSet", 7, gen.ElementOf(twTargets),
				func(s *animSUT, target float64) float64 {
					reactive.Set(s.sp, target)
					return reactive.Peek(s.sp)
				},
				func(m *animModel, _, _ float64) error {
					m.sawSpringSet = true
					return nil
				},
			),
			stateful.StaticRule("SpringJump", 3, gen.ElementOf(twTargets),
				func(s *animSUT, v float64) float64 {
					s.sp.Jump(v)
					return reactive.Peek(s.sp)
				},
				func(*animModel, float64, float64) error { return nil },
			),
			stateful.StaticRule("SpringStiffness", 3, gen.ElementOf(twStiffs),
				func(s *animSUT, k float64) float64 {
					s.sp.Stiffness(k)
					return k
				},
				func(*animModel, float64, float64) error { return nil },
			),
			stateful.StaticRule("SpringDamping", 3, gen.ElementOf(twDamps),
				func(s *animSUT, d float64) float64 {
					s.sp.Damping(d)
					return d
				},
				func(*animModel, float64, float64) error { return nil },
			),
			stateful.StaticRule("MotionMove", 4, gen.Pair(gen.ElementOf([]float64{-10, 0, 1, 100}), gen.ElementOf(tlDurations[:6])),
				func(s *animSUT, p gen.Tuple2[float64, time.Duration]) float64 {
					s.mot.moveTo(p.First, s.now, p.Second)
					s.motInit = true
					s.motTarget = p.First
					s.motDur = p.Second
					v, _ := s.mot.At(s.now)
					return v
				},
				func(m *animModel, p gen.Tuple2[float64, time.Duration], v float64) error {
					m.sawMotion = true
					if math.IsNaN(v) || math.IsInf(v, 0) {
						return homun.WithFailureID("timeline_drag:motion_nonfinite",
							fmt.Errorf("Motion.At returned %v after moveTo(%v, %v)", v, p.First, p.Second))
					}
					return nil
				},
			),
			stateful.StaticRule("SetReducedMotion", 4, gen.Bool(),
				func(s *animSUT, v bool) bool {
					env := reactive.Peek(s.w.environment()).With(ReducedMotionKey, v)
					reactive.Set(s.w.environment(), env)
					return v
				},
				func(m *animModel, v, _ bool) error {
					if v {
						m.sawReduced = true
					}
					return nil
				},
			),
			stateful.StaticRule("StepAnimator", 10, gen.ElementOf(tlStepDeltas),
				func(s *animSUT, dt time.Duration) float64 {
					s.retargetSet = false
					s.now = s.now.Add(dt)
					s.w.anims.step(s.now)
					mv, moving := s.mot.At(s.now)
					if s.motInit && !moving && mv != s.motTarget {
						s.stepErr = homun.WithFailureID("timeline_drag:motion_rest_mismatch",
							fmt.Errorf("Motion stopped at %v != target %v", mv, s.motTarget))
					}
					return mv
				},
				func(*animModel, time.Duration, float64) error { return nil },
			),
			stateful.NoArgRule("DisposeOwner", 3,
				func(s *animSUT) bool {
					s.close()
					return s.disposed
				},
				func(m *animModel, _ bool) error {
					m.disposed = true
					m.sawDisposed = true
					return nil
				},
			),
		},
		Final: func(t *homun.T, _ *animSUT, m animModel) {
			t.CoverBool("anim_saw_tween", 40, 1, m.sawTweenSet)
			t.CoverBool("anim_saw_spring", 40, 1, m.sawSpringSet)
			t.CoverBool("anim_saw_reentrant", 15, 5, m.sawReentrant)
			t.CoverBool("anim_saw_disposed", 15, 10, m.sawDisposed)
			t.Sometimes("anim_saw_motion", m.sawMotion)
			t.Sometimes("anim_saw_color", m.sawColor)
			t.Sometimes("anim_saw_reduced", m.sawReduced)
		},
	}
}

func TestTweenSpringStatefulHomun(t *testing.T) {
	t.Parallel()
	cfg := tweenSpringStatefulConfig()
	homun.Check(t, stateful.Property(cfg),
		homun.WithPropID(tweenSpringPropID),
		homun.WithChecks(200),
	)
}

func FuzzTweenSpringStatefulHomun(f *testing.F) {
	cfg := tweenSpringStatefulConfig()
	homun.Fuzz(f, stateful.Property(cfg),
		homun.WithPropID(tweenSpringPropID),
	)
}

// --- Drag & Drop lifecycle stateful miner ---

type dragHookKind uint8

const (
	dragHookNone dragHookKind = iota
	dragHookCancelAppDrag
	dragHookStartFileDrag
)

type dragSrcWidget struct {
	widgetseal.Impl
	s            *dragSUT
	rect         Rect
	takePress    bool
	captureDrag  bool
	useFileDrag  bool
	validFile    bool
	valHook      dragHookKind
	upHook       dragHookKind
	moveHook     dragHookKind
	hookFired    bool
	started      bool
	promotedFile bool
	movedCalls   int
	endedCalls   int
	endedDropped bool
	endedValues  []bool
	// Per-session tracking across multiple drag gestures in a single run.
	sessionActive    bool
	sessionEnded     int
	sessionPromoted  bool
	sessionDropsBase int
	totalStarted     int
	totalEnded       int
	totalDropped     int
	totalPromoted    int
}

func (w *dragSrcWidget) Layout(c Constraints, _ Env) Size { return c.Constrain(w.rect.Size) }
func (w *dragSrcWidget) Paint(dst *Canvas, _ Rect) {
	if !w.s.showSrc {
		return
	}
	dst.HitDrag(w.rect, w)
	if w.takePress {
		dst.HitPointer(w.rect, w)
	}
}

func (w *dragSrcWidget) CaptureDrag() bool { return w.captureDrag }

func (w *dragSrcWidget) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerDown:
		return true
	case PointerUp:
		w.fireHook(w.upHook)
		return true
	}
	return false
}

func (w *dragSrcWidget) fireHook(h dragHookKind) {
	if h == dragHookNone || w.hookFired {
		return
	}
	w.hookFired = true
	switch h {
	case dragHookCancelAppDrag:
		w.s.p.input.cancelAppDrag()
	case dragHookStartFileDrag:
		_ = w.s.p.StartFileDrag(FileDrag{Paths: []string{w.s.filePath}})
	}
}

func (w *dragSrcWidget) DragValue() any {
	// If the previous session started and was not a promoted FileDrag, it must have ended before a new drag starts.
	if w.sessionActive && !w.sessionPromoted && w.sessionEnded != 1 {
		w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_ended_missing",
			fmt.Errorf("new DragValue started while previous session ended %d times", w.sessionEnded))
	}
	w.started = true
	w.promotedFile = false
	w.sessionActive = true
	w.sessionEnded = 0
	w.sessionPromoted = false
	w.sessionDropsBase = w.s.totalDrops()
	w.totalStarted++
	w.fireHook(w.valHook)
	if w.useFileDrag {
		w.promotedFile = true
		w.sessionPromoted = true
		w.totalPromoted++
		p := filepath.Join(w.s.dir, "missing.txt")
		if w.validFile {
			p = w.s.filePath
		}
		return FileDrag{Paths: []string{p}}
	}
	return "payload"
}

func (w *dragSrcWidget) DragMoved(at, grab Point) {
	if w.sessionEnded > 0 {
		w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_moved_after_end",
			fmt.Errorf("DragMoved called after DragEnded (sessionEnded=%d)", w.sessionEnded))
	}
	if w.sessionPromoted {
		w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_moved_on_filedrag",
			fmt.Errorf("DragMoved called for promoted FileDrag"))
	}
	w.movedCalls++
	w.fireHook(w.moveHook)
}

func (w *dragSrcWidget) DragEnded(dropped bool) {
	w.endedCalls++
	w.endedDropped = dropped
	w.endedValues = append(w.endedValues, dropped)
	w.sessionEnded++
	w.totalEnded++
	if dropped {
		w.totalDropped++
	}
	if !w.sessionActive {
		w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_end_without_start",
			fmt.Errorf("DragEnded(%v) without active session", dropped))
	}
	if !w.sessionPromoted && w.sessionEnded > 1 {
		w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_double_end",
			fmt.Errorf("DragEnded called %d times in one session: %v", w.sessionEnded, w.endedValues))
	}
	sessionDrops := w.s.totalDrops() - w.sessionDropsBase
	if !w.sessionPromoted {
		if dropped && sessionDrops != 1 {
			w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_ended_dropped_mismatch",
				fmt.Errorf("DragEnded(true) but sessionDrops=%d", sessionDrops))
		}
		if !dropped && sessionDrops != 0 {
			w.s.invariantErr = homun.WithFailureID("timeline_drag:drag_ended_dropped_mismatch",
				fmt.Errorf("DragEnded(false) but sessionDrops=%d", sessionDrops))
		}
	}
}

type dragDropWidget struct {
	widgetseal.Impl
	s                 *dragSUT
	id                int
	rect              Rect
	accepts           bool
	visible           bool
	hoverDepth        int
	rebuiltSinceHover bool
	next              *dragDropWidget // the instance that replaced this one, if any
	acceptHook        dragHookKind
	enterHook         dragHookKind
	leaveHook         dragHookKind
	overHook          dragHookKind
	dropHook          dragHookKind
	hookFired         bool
	dropCount         int
	overCount         int
	hoverHistory      []bool
}

func (d *dragDropWidget) Layout(c Constraints, _ Env) Size { return c.Constrain(d.rect.Size) }
func (d *dragDropWidget) Paint(dst *Canvas, _ Rect) {
	if !d.visible {
		return
	}
	dst.HitPointer(d.rect, d)
}
func (d *dragDropWidget) HandlePointer(PointerEvent) bool { return false }

func (d *dragDropWidget) fireHook(h dragHookKind) {
	if h == dragHookNone || d.hookFired {
		return
	}
	d.hookFired = true
	switch h {
	case dragHookCancelAppDrag:
		d.s.p.input.cancelAppDrag()
	case dragHookStartFileDrag:
		_ = d.s.p.StartFileDrag(FileDrag{Paths: []string{d.s.filePath}})
	}
}

func (d *dragDropWidget) AcceptsDrop(any) bool {
	d.fireHook(d.acceptHook)
	return d.accepts
}

// latest is the instance that now stands for d's zone.
func (d *dragDropWidget) latest() *dragDropWidget {
	for d.next != nil {
		d = d.next
	}
	return d
}

func (d *dragDropWidget) DropHover(over bool) {
	d.hoverHistory = append(d.hoverHistory, over)
	if over {
		if d.rebuiltSinceHover && d.hoverDepth == 1 {
			// Documented rebuild-in-place re-hover on the new handler instance.
			d.rebuiltSinceHover = false
		} else {
			d.hoverDepth++
		}
		if d.hoverDepth > 1 {
			d.s.invariantErr = homun.WithFailureID("timeline_drag:drop_hover_unbalanced",
				fmt.Errorf("target %d double DropHover(true): depth=%d history=%v", d.id, d.hoverDepth, d.hoverHistory))
		}
		d.fireHook(d.enterHook)
	} else {
		d.rebuiltSinceHover = false
		d.hoverDepth--
		// A zone rebuilt while hidden is not in the tree for the drag to
		// find, so the instance it was over hears that it left. One that
		// shows must hear it itself.
		if last := d.latest(); last != d && !last.visible && last.rebuiltSinceHover {
			last.rebuiltSinceHover = false
			last.hoverDepth = 0
		}
		if d.hoverDepth < 0 {
			d.s.invariantErr = homun.WithFailureID("timeline_drag:drop_hover_unbalanced",
				fmt.Errorf("target %d unbalanced DropHover(false): depth=%d history=%v", d.id, d.hoverDepth, d.hoverHistory))
		}
		d.fireHook(d.leaveHook)
	}
}

func (d *dragDropWidget) DropOver(any, Point) {
	d.overCount++
	if d.hoverDepth != 1 {
		d.s.invariantErr = homun.WithFailureID("timeline_drag:drag_over_not_hovered",
			fmt.Errorf("target %d DropOver with hoverDepth=%d", d.id, d.hoverDepth))
	}
	if d.s.src.sessionEnded > 0 {
		d.s.invariantErr = homun.WithFailureID("timeline_drag:drag_over_after_end",
			fmt.Errorf("target %d DropOver after DragEnded", d.id))
	}
	d.fireHook(d.overHook)
}

func (d *dragDropWidget) Drop(any, Point) {
	d.dropCount++
	if d.s.src.sessionEnded > 0 {
		d.s.invariantErr = homun.WithFailureID("timeline_drag:drop_after_end",
			fmt.Errorf("target %d Drop after DragEnded", d.id))
	}
	d.fireHook(d.dropHook)
}

type dragSceneWidget struct {
	widgetseal.Impl
	s *dragSUT
}

func (sc *dragSceneWidget) Layout(c Constraints, env Env) Size {
	MeasureWidget(sc.s.src, c, env)
	for _, z := range sc.s.zones {
		MeasureWidget(z, c, env)
	}
	return c.Max()
}

func (sc *dragSceneWidget) Paint(dst *Canvas, r Rect) {
	dst.Paint(sc.s.src, r)
	for _, z := range sc.s.zones {
		dst.Paint(z, r)
	}
}

type dragSUT struct {
	dir          string
	filePath     string
	p            *Probe
	src          *dragSrcWidget
	zones        [2]*dragDropWidget
	showSrc      bool
	invariantErr error
	disposed     bool
}

type dragModel struct {
	sawStart             bool
	sawDrop              bool
	sawEscapeCancel      bool
	sawReentrant         bool
	sawTargetHide        bool
	sawTargetRebuild     bool
	sawStrayDown         bool
	sawFileDrag          bool
	sawReentrantDropFlow bool
}

func newDragSUT() *dragSUT {
	dir, err := os.MkdirTemp("", "ggui-drag-homun-*")
	if err != nil {
		panic(err)
	}
	fp := filepath.Join(dir, "item.txt")
	if err := os.WriteFile(fp, []byte("ok"), 0o600); err != nil {
		panic(err)
	}
	s := &dragSUT{
		dir:      dir,
		filePath: fp,
		showSrc:  true,
	}
	s.src = &dragSrcWidget{
		s:    s,
		rect: Rct(Pt(10, 10), Sz(60, 60)),
	}
	s.zones[0] = &dragDropWidget{
		s:       s,
		id:      0,
		rect:    Rct(Pt(80, 10), Sz(60, 60)),
		accepts: true,
		visible: true,
	}
	s.zones[1] = &dragDropWidget{
		s:       s,
		id:      1,
		rect:    Rct(Pt(100, 10), Sz(60, 60)), // overlaps zone 0
		accepts: true,
		visible: true,
	}
	s.p = NewProbe(&dragSceneWidget{s: s}, Sz(200, 120))
	s.p.Frame()
	return s
}

func (s *dragSUT) close() {
	if !s.disposed {
		s.disposed = true
		s.p.Close()
		_ = os.RemoveAll(s.dir)
	}
}

func (s *dragSUT) totalDrops() int {
	return s.zones[0].dropCount + s.zones[1].dropCount
}

func (s *dragSUT) checkInvariants() error {
	if s.invariantErr != nil {
		return s.invariantErr
	}
	activeDrag := s.p.input.drag != nil && s.p.input.drag.source != nil
	for _, z := range s.zones {
		if z.hoverDepth < 0 || z.hoverDepth > 1 {
			return homun.WithFailureID("timeline_drag:drop_hover_unbalanced",
				fmt.Errorf("target %d hoverDepth=%d history=%v", z.id, z.hoverDepth, z.hoverHistory))
		}
		if !activeDrag && z.hoverDepth != 0 {
			return homun.WithFailureID("timeline_drag:drop_hover_leaked",
				fmt.Errorf("target %d still hovered (depth=%d) with no active drag", z.id, z.hoverDepth))
		}
	}
	if !s.src.sessionPromoted && s.src.sessionEnded > 1 {
		return homun.WithFailureID("timeline_drag:drag_double_end",
			fmt.Errorf("DragEnded called %d times in one session: %v", s.src.sessionEnded, s.src.endedValues))
	}
	if s.src.sessionActive && !activeDrag && !s.src.sessionPromoted && s.src.sessionEnded != 1 {
		return homun.WithFailureID("timeline_drag:drag_ended_missing",
			fmt.Errorf("inactive drag session ended %d times, want 1", s.src.sessionEnded))
	}
	if s.src.sessionActive && !s.src.sessionPromoted {
		sessionDrops := s.totalDrops() - s.src.sessionDropsBase
		if sessionDrops > 1 {
			return homun.WithFailureID("timeline_drag:drop_multiple",
				fmt.Errorf("sessionDrops=%d > 1", sessionDrops))
		}
		if s.src.sessionEnded == 1 && s.src.endedDropped != (sessionDrops == 1) {
			return homun.WithFailureID("timeline_drag:drag_ended_dropped_mismatch",
				fmt.Errorf("DragEnded(%v) but sessionDrops=%d", s.src.endedDropped, sessionDrops))
		}
	}
	return nil
}

var dragPoints = []Point{
	Pt(20, 20),  // on src
	Pt(22, 20),  // sub-threshold from (20,20)
	Pt(24, 20),  // exact threshold (4px) from (20,20)
	Pt(90, 20),  // zone 0 only
	Pt(110, 20), // overlap zone 0 & 1 (zone 1 topmost)
	Pt(150, 20), // zone 1 only
	Pt(180, 90), // empty space
}

func dragLifecycleConfig() stateful.Config[*dragSUT, dragModel] {
	pressPtGen := gen.Weighted(
		gen.Weight(6, gen.Const(Pt(20, 20))),
		gen.Weight(2, gen.ElementOf(dragPoints)),
	)
	movePtGen := gen.Weighted(
		gen.Weight(5, gen.ElementOf([]Point{Pt(90, 20), Pt(110, 20), Pt(150, 20)})),
		gen.Weight(3, gen.ElementOf(dragPoints)),
	)
	return stateful.Config[*dragSUT, dragModel]{
		MaxSteps:       30,
		NewSUT:         newDragSUT,
		CloseSUT:       func(s *dragSUT) { s.close() },
		NewModel:       func() dragModel { return dragModel{} },
		CheckInvariant: func(s *dragSUT, _ dragModel) error { return s.checkInvariants() },
		Actions: []stateful.ActionSpec[*dragSUT, dragModel]{
			stateful.StaticRule("PressLeft", 8, pressPtGen,
				func(s *dragSUT, pt Point) bool {
					s.p.Press(pt)
					return s.p.input.drag != nil
				},
				func(m *dragModel, _ Point, _ bool) error {
					return nil
				},
			),
			stateful.StaticRule("Move", 12, movePtGen,
				func(s *dragSUT, pt Point) bool {
					s.p.Move(pt)
					return s.p.input.drag != nil && s.p.input.drag.source != nil
				},
				func(m *dragModel, _ Point, active bool) error {
					if active {
						m.sawStart = true
					}
					return nil
				},
			),
			stateful.StaticRule("ReleaseLeft", 8, movePtGen,
				func(s *dragSUT, pt Point) int {
					s.p.Release(pt)
					return s.totalDrops()
				},
				func(m *dragModel, _ Point, drops int) error {
					if drops > 0 {
						m.sawDrop = true
					}
					return nil
				},
			),
			stateful.NoArgRule("Escape", 6,
				func(s *dragSUT) bool {
					wasActive := s.p.input.drag != nil && s.p.input.drag.source != nil
					s.p.Key("escape")
					return wasActive
				},
				func(m *dragModel, wasActive bool) error {
					if wasActive {
						m.sawEscapeCancel = true
					}
					return nil
				},
			),
			stateful.NoArgRule("CancelDirect", 2,
				func(s *dragSUT) bool {
					return s.p.input.cancelAppDrag()
				},
				func(*dragModel, bool) error { return nil },
			),
			stateful.NoArgRule("StartFileDragMid", 2,
				func(s *dragSUT) bool {
					err := s.p.StartFileDrag(FileDrag{Paths: []string{s.filePath}})
					s.p.Frame()
					return err == nil
				},
				func(m *dragModel, ok bool) error {
					if ok {
						m.sawFileDrag = true
					}
					return nil
				},
			),
			stateful.NoArgRule("StrayLeftDown", 3,
				func(s *dragSUT) bool {
					wasActive := s.p.input.drag != nil && s.p.input.drag.source != nil
					// Simulate OS sending an unbalanced PointerDown(Left) after blur lost PointerUp.
					s.p.input.pressed = nil
					s.p.input.pointerDown(&frameEvent{
						kind:   frameEventPointerDown,
						pos:    Pt(180, 90),
						button: MouseButtonLeft,
					})
					return wasActive
				},
				func(m *dragModel, wasActive bool) error {
					if wasActive {
						m.sawStrayDown = true
					}
					return nil
				},
			),
			stateful.NoArgRule("WindowBlur", 2,
				func(s *dragSUT) bool {
					s.p.frameLoop.setWindowFocus(false, tlBaseTime)
					return true
				},
				func(*dragModel, bool) error { return nil },
			),
			stateful.StaticRule("MutateScene", 5, gen.IntRange(0, 9),
				func(s *dragSUT, mode int) int {
					switch mode {
					case 0:
						s.showSrc = !s.showSrc
					case 1:
						s.zones[0].visible = !s.zones[0].visible
					case 2:
						s.zones[1].visible = !s.zones[1].visible
					case 3:
						s.zones[0].accepts = !s.zones[0].accepts
					case 4:
						s.zones[1].accepts = !s.zones[1].accepts
					case 5:
						s.src.takePress = !s.src.takePress
					case 6:
						s.src.captureDrag = !s.src.captureDrag
					case 7:
						s.src.useFileDrag = !s.src.useFileDrag
					case 8:
						s.src.validFile = !s.src.validFile
					case 9:
						// Rebuild zone 0 in place (fresh handler pointer at same Rect).
						// Carry over logical hover state since drag.go intentionally routes
						// DropHover(true)/(false) to the rebuilt handler instance.
						old := s.zones[0]
						s.zones[0] = &dragDropWidget{
							s:                 s,
							id:                old.id,
							rect:              old.rect,
							accepts:           old.accepts,
							visible:           old.visible,
							hoverDepth:        old.hoverDepth,
							rebuiltSinceHover: old.hoverDepth == 1,
							acceptHook:        old.acceptHook,
							enterHook:         old.enterHook,
							leaveHook:         old.leaveHook,
							overHook:          old.overHook,
							dropHook:          old.dropHook,
							dropCount:         old.dropCount,
							overCount:         old.overCount,
						}
						old.next = s.zones[0]
					}
					s.p.Frame()
					return mode
				},
				func(m *dragModel, mode, _ int) error {
					if mode == 1 || mode == 2 {
						m.sawTargetHide = true
					}
					if mode == 9 {
						m.sawTargetRebuild = true
					}
					return nil
				},
			),
			stateful.StaticRule("ArmReentrantHook", 5,
				gen.Pair(gen.IntRange(0, 7), gen.IntRange(int(dragHookNone), int(dragHookStartFileDrag))),
				func(s *dragSUT, p gen.Tuple2[int, int]) int {
					h := dragHookKind(p.Second)
					s.src.hookFired = false
					s.zones[0].hookFired = false
					s.zones[1].hookFired = false
					switch p.First {
					case 0:
						s.src.valHook = h
					case 1:
						s.src.upHook = h
					case 2:
						s.src.moveHook = h
					case 3:
						s.zones[0].acceptHook = h
					case 4:
						s.zones[0].enterHook = h
					case 5:
						s.zones[0].leaveHook = h
					case 6:
						s.zones[0].overHook = h
					case 7:
						s.zones[0].dropHook = h
					}
					return p.First
				},
				func(m *dragModel, p gen.Tuple2[int, int], _ int) error {
					if dragHookKind(p.Second) != dragHookNone {
						m.sawReentrant = true
						if p.First >= 4 && p.First <= 7 {
							m.sawReentrantDropFlow = true
						}
					}
					return nil
				},
			),
		},
		Final: func(t *homun.T, s *dragSUT, m dragModel) {
			// Ensure every started non-FileDrag session finishes cleanly on Escape if still active.
			if s.p.input.drag != nil && s.p.input.drag.source != nil {
				s.p.Key("escape")
				if err := s.checkInvariants(); err != nil {
					if id, ok := homun.FailureIDOf(err); ok {
						t.FailureID(id)
					}
					t.Fatal(err)
				}
			}
			if s.src.sessionActive && !s.src.sessionPromoted && s.src.sessionEnded != 1 {
				t.FailureID("timeline_drag:drag_ended_missing")
				t.Fatalf("started drag session ended %d times, want 1", s.src.sessionEnded)
			}
			t.CoverBool("drag_saw_reentrant", 25, 1, m.sawReentrant)
			t.CoverBool("drag_saw_target_hide", 15, 5, m.sawTargetHide)
			t.Sometimes("drag_saw_start", m.sawStart)
			t.Sometimes("drag_saw_file_drag", m.sawFileDrag)
			t.Sometimes("drag_saw_target_rebuild", m.sawTargetRebuild)
			t.Sometimes("drag_saw_reentrant_drop_flow", m.sawReentrantDropFlow)
		},
	}
}

func TestDragLifecycleStatefulHomun(t *testing.T) {
	t.Parallel()
	cfg := dragLifecycleConfig()
	homun.Check(t, stateful.Property(cfg),
		homun.WithPropID(dragPropID),
		homun.WithChecks(200),
	)
}

func FuzzDragLifecycleStatefulHomun(f *testing.F) {
	cfg := dragLifecycleConfig()
	homun.Fuzz(f, stateful.Property(cfg),
		homun.WithPropID(dragPropID),
	)
}

// --- Permanent homun.Replay & deterministic regression tests ---

func TestTimelineDragReplaysAndRegressionsHomun(t *testing.T) {
	t.Parallel()

	t.Run("ReplayTimelineSeekNaN", func(t *testing.T) {
		homun.Replay(t, "v1:6f7bc8a3:3:8767d49ad5d624f2:01030a",
			stateful.Property(timelineStatefulConfig()),
			homun.WithPropID(timelinePropID),
		)
	})
	t.Run("ReplayTimelineStepReturnOnReentrantPlay", func(t *testing.T) {
		homun.Replay(t, "v1:6f7bc8a3:11:48a6f2ede603e290:0100010a02010b00010b06",
			stateful.Property(timelineStatefulConfig()),
			homun.WithPropID(timelinePropID),
		)
	})
	t.Run("ReplayTimelineOnDoneDurationZeroPanic", func(t *testing.T) {
		homun.Replay(t, "v1:6f7bc8a3:14:bdd180eb52d68a3c:0105000100010a06010b00010b06",
			stateful.Property(timelineStatefulConfig()),
			homun.WithPropID(timelinePropID),
		)
	})
	t.Run("ReplayTimelineOnDoneDurationNegLoop", func(t *testing.T) {
		homun.Replay(t, "v1:6f7bc8a3:14:bdd180eb52d68a3c:0105070100010a07010b00010b06",
			stateful.Property(timelineStatefulConfig()),
			homun.WithPropID(timelinePropID),
		)
	})
	t.Run("ReplayTweenReentrantSetInsideEasing", func(t *testing.T) {
		homun.Replay(t, "v1:0e722641:12:bcad2c1471d3b06b:010000010301010403010c00",
			stateful.Property(tweenSpringStatefulConfig()),
			homun.WithPropID(tweenSpringPropID),
		)
	})

	t.Run("TimelineSeekAndStaggerNaN", func(t *testing.T) {
		tl := Timeline(100 * time.Millisecond)
		tl.Seek(math.NaN())
		if got := reactive.Peek(tl); math.IsNaN(got) || got != 0 {
			t.Fatalf("Seek(NaN) = %v, want 0", got)
		}
		if got := reactive.Peek(tl.Stagger(1, 3, math.NaN(), EaseLinear)); math.IsNaN(got) {
			t.Fatalf("Stagger with NaN span returned NaN")
		}
	})

	t.Run("TimelineMaxInt64PartialStepNoOverflow", func(t *testing.T) {
		tl := Timeline(math.MaxInt64).Repeat(1)
		tl.Seek(1e-16)
		tl.Play()
		t0 := tlBaseTime
		tl.step(t0)
		// Advancing past MaxInt64 isn't needed; verify start stays finite and never jumps backwards.
		if !tl.step(t0.Add(time.Hour)) {
			t.Fatal("MaxInt64 timeline stopped early")
		}
		if p := reactive.Peek(tl); math.IsNaN(p) || p < 0 || p > 1 {
			t.Fatalf("progress out of [0,1]: %v", p)
		}
		tl.Stop()
	})

	t.Run("TimelineIdleMotionPauseAndResume", func(t *testing.T) {
		var tl *TimelineValue
		p := NewProbe(Empty(), Sz(50, 50)).Setup(func() {
			tl = Timeline(100 * time.Millisecond).Repeat(-1)
		})
		defer p.Close()
		p.Frame()
		p.frameLoop.idlePolicy = IdleMotion{Unfocused: true}
		tl.Play()
		t0 := tlBaseTime
		if !tl.step(t0) {
			t.Fatal("expected running on initial step")
		}
		if !tl.step(t0.Add(40 * time.Millisecond)) {
			t.Fatal("expected running at 40ms")
		}
		mid := reactive.Peek(tl)
		p.frameLoop.setWindowFocus(false, t0.Add(40*time.Millisecond))
		if !p.frameLoop.decorativePaused {
			t.Fatal("expected decorativePaused after focus loss")
		}
		if !tl.step(t0.Add(40 * time.Millisecond)) {
			t.Fatal("expected paused timeline to remain running")
		}
		if p.world().anims.active() {
			t.Fatal("expected anims.active() == false while sole decorative timeline is paused")
		}
		if !tl.step(t0.Add(10 * time.Second)) {
			t.Fatal("expected paused timeline to remain running during long pause")
		}
		if got := reactive.Peek(tl); got != mid {
			t.Fatalf("paused timeline moved from %v to %v", mid, got)
		}
		p.frameLoop.setWindowFocus(true, t0.Add(10*time.Second))
		// First frame on focus regain unpauses at t0+10s; 10ms later reaches 0.5.
		if !tl.step(t0.Add(10 * time.Second)) {
			t.Fatal("expected running on focus regain frame")
		}
		if !tl.step(t0.Add(10*time.Second + 10*time.Millisecond)) {
			t.Fatal("expected running after resume")
		}
		if got := reactive.Peek(tl); math.Abs(got-0.5) > 1e-6 {
			t.Fatalf("after 40ms + pause + 10ms resume got %v, want 0.5", got)
		}
	})

	t.Run("DragPressDragCancelsActiveDrag", func(t *testing.T) {
		s := newDragSUT()
		defer s.close()
		s.p.Press(Pt(20, 20))
		s.p.Move(Pt(90, 20))
		if s.zones[0].hoverDepth != 1 || s.src.sessionEnded != 0 {
			t.Fatalf("setup: hoverDepth=%d sessionEnded=%d", s.zones[0].hoverDepth, s.src.sessionEnded)
		}
		// Stray left press while drag active must unhover zone 0 and end previous drag once.
		s.p.Press(Pt(20, 20))
		if err := s.checkInvariants(); err != nil {
			t.Fatal(err)
		}
		if s.zones[0].hoverDepth != 0 || s.src.sessionEnded != 1 || s.src.endedDropped {
			t.Fatalf("after stray press: hoverDepth=%d sessionEnded=%d dropped=%v",
				s.zones[0].hoverDepth, s.src.sessionEnded, s.src.endedDropped)
		}
	})

	t.Run("DragReentrantCancelInDragValueAndReleasePress", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			arm  func(s *dragSUT)
		}{
			{"DragValue", func(s *dragSUT) { s.src.valHook = dragHookCancelAppDrag }},
			{"ReleasePress", func(s *dragSUT) { s.src.takePress = true; s.src.upHook = dragHookCancelAppDrag; s.p.Frame() }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := newDragSUT()
				defer s.close()
				tc.arm(s)
				s.p.Press(Pt(20, 20))
				s.p.Move(Pt(90, 20))
				if err := s.checkInvariants(); err != nil {
					t.Fatal(err)
				}
				if s.src.sessionEnded != 1 || s.src.endedDropped {
					t.Fatalf("sessionEnded=%d dropped=%v, want 1/false", s.src.sessionEnded, s.src.endedDropped)
				}
			})
		}
	})

	t.Run("DragReentrantCancelInDropCallbacks", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			arm     func(z *dragDropWidget)
			release bool
		}{
			{"AcceptsDrop_Move", func(z *dragDropWidget) { z.acceptHook = dragHookCancelAppDrag }, false},
			{"AcceptsDrop_Release", func(z *dragDropWidget) { z.acceptHook = dragHookCancelAppDrag }, true},
			{"DropHoverTrue", func(z *dragDropWidget) { z.enterHook = dragHookCancelAppDrag }, false},
			{"DropHoverFalse_Leave", func(z *dragDropWidget) { z.leaveHook = dragHookCancelAppDrag }, false},
			{"DropHoverFalse_Release", func(z *dragDropWidget) { z.leaveHook = dragHookCancelAppDrag }, true},
			{"Drop_Release", func(z *dragDropWidget) { z.dropHook = dragHookCancelAppDrag }, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := newDragSUT()
				defer s.close()
				if tc.name == "DropHoverFalse_Leave" {
					s.p.Press(Pt(20, 20))
					s.p.Move(Pt(90, 20))
					tc.arm(s.zones[0])
					s.p.Move(Pt(180, 90))
				} else if tc.name == "DropHoverFalse_Release" || tc.name == "Drop_Release" {
					s.p.Press(Pt(20, 20))
					s.p.Move(Pt(90, 20))
					tc.arm(s.zones[0])
					s.p.Release(Pt(90, 20))
				} else {
					s.p.Press(Pt(20, 20))
					if tc.release {
						s.p.Move(Pt(24, 20))
						tc.arm(s.zones[0])
						s.p.Release(Pt(90, 20))
					} else {
						tc.arm(s.zones[0])
						s.p.Move(Pt(90, 20))
					}
				}
				if err := s.checkInvariants(); err != nil {
					t.Fatal(err)
				}
				if s.src.sessionEnded != 1 {
					t.Fatalf("sessionEnded=%d, want 1", s.src.sessionEnded)
				}
			})
		}
	})

	t.Run("DragTargetRebuiltInPlaceWithReentrantEnterCancel", func(t *testing.T) {
		s := newDragSUT()
		defer s.close()
		s.p.Press(Pt(20, 20))
		s.p.Move(Pt(90, 20))
		// Replace zone 0 with a new instance whose DropHover(true) cancels the drag.
		fresh := &dragDropWidget{
			s:                 s,
			id:                0,
			rect:              s.zones[0].rect,
			accepts:           true,
			visible:           true,
			hoverDepth:        s.zones[0].hoverDepth,
			rebuiltSinceHover: s.zones[0].hoverDepth == 1,
			enterHook:         dragHookCancelAppDrag,
		}
		s.zones[0] = fresh
		s.p.Frame()
		s.p.Move(Pt(90, 20))
		if err := s.checkInvariants(); err != nil {
			t.Fatal(err)
		}
		if fresh.hoverDepth != 0 || s.src.sessionEnded != 1 || s.src.endedDropped {
			t.Fatalf("fresh.hoverDepth=%d sessionEnded=%d dropped=%v",
				fresh.hoverDepth, s.src.sessionEnded, s.src.endedDropped)
		}
	})
}

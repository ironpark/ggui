package ggui

import (
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/syspref"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestPhase3NewEnvKeyComparableAndFunc(t *testing.T) {
	t.Parallel()

	// Comparable keys use NewEnvKey[T comparable] and preserve revisions on equal writes.
	kInt := NewEnvKey[int]("phase3-int")
	base := Env{}.With(kInt, 42)
	if same := base.With(kInt, 42); same.rev != base.rev {
		t.Fatalf("comparable EnvKey changed revision on equal value: %d -> %d", base.rev, same.rev)
	}
	if v, ok := base.Get(kInt); !ok || v != 42 {
		t.Fatalf("Get(kInt) = (%d, %v), want (42, true)", v, ok)
	}

	// Non-comparable types use NewEnvKeyFunc with custom equality and preserve revisions.
	type sliceBox struct{ items []string }
	kBox := NewEnvKeyFunc("phase3-slice-box", func(a, b sliceBox) bool {
		return slices.Equal(a.items, b.items)
	})
	e1 := base.With(kBox, sliceBox{items: []string{"a", "b"}})
	e2 := base.With(kBox, sliceBox{items: []string{"a", "b"}})
	if e2.rev != e1.rev {
		t.Fatalf("NewEnvKeyFunc equal values yielded different revisions: %d vs %d", e1.rev, e2.rev)
	}
	e3 := base.With(kBox, sliceBox{items: []string{"a", "c"}})
	if e3.rev == e1.rev {
		t.Fatal("NewEnvKeyFunc unequal values reused revision")
	}
	if got, ok := e3.Get(kBox); !ok || !slices.Equal(got.items, []string{"a", "c"}) {
		t.Fatalf("Get(kBox) = (%+v, %v), want ([a c], true)", got, ok)
	}
}

func TestPhase3InertCumulativeVsDisabledOverridable(t *testing.T) {
	t.Parallel()

	// InertKey is cumulative OR: once true in an ancestor, a descendant cannot clear it.
	base := Env{}
	if base.Inert() || base.Disabled() {
		t.Fatalf("zero Env: Inert=%v Disabled=%v, want false/false", base.Inert(), base.Disabled())
	}
	inertParent := base.With(InertKey, true)
	if !inertParent.Inert() {
		t.Fatal("InertKey=true did not set Env.Inert()")
	}
	if inertParent.Disabled() {
		t.Fatal("InertKey=true leaked into Env.Disabled()")
	}
	inertChild := inertParent.With(InertKey, false)
	if !inertChild.Inert() {
		t.Fatal("descendant cleared InertKey=true; InertKey must be cumulative OR")
	}
	if inertChild.rev != inertParent.rev {
		t.Fatalf("attempting to clear InertKey=true minted a new revision: %d -> %d", inertParent.rev, inertChild.rev)
	}

	// InputDisabledKey is also honored by Env.Inert() and remains cumulative OR.
	inputDisabledParent := base.With(InputDisabledKey, true)
	if !inputDisabledParent.Inert() {
		t.Fatal("InputDisabledKey=true did not report true from Env.Inert()")
	}
	if !inputDisabledParent.With(InputDisabledKey, false).Inert() {
		t.Fatal("descendant cleared InputDisabledKey=true")
	}

	// DisabledKey is overridable by descendants and independent of InertKey.
	disabledParent := base.With(DisabledKey, true)
	if !disabledParent.Disabled() {
		t.Fatal("DisabledKey=true did not set Env.Disabled()")
	}
	if disabledParent.Inert() {
		t.Fatal("DisabledKey=true leaked into Env.Inert()")
	}
	reEnabledChild := disabledParent.With(DisabledKey, false)
	if reEnabledChild.Disabled() {
		t.Fatal("descendant could not override DisabledKey back to false")
	}

	// Inert(w) helper provides InertKey=true to the subtree and cannot be cleared below.
	var sawInert, sawDisabled bool
	leaf := FromFuncs(
		func(c Constraints, env Env) Size {
			sawInert = env.Inert()
			sawDisabled = env.Disabled()
			return c.Constrain(Sz(10, 10))
		},
		func(*Canvas, Rect) {},
	)
	tree := Inert(Provide(InertKey, false, Provide(DisabledKey, true, Provide(DisabledKey, false, leaf))))
	MeasureWidget(tree, Loose(Sz(20, 20)), Env{})
	if !sawInert || sawDisabled {
		t.Fatalf("subtree saw Inert=%v Disabled=%v, want true/false", sawInert, sawDisabled)
	}
}

func TestPhase3ThreeStateTextStyleItalic(t *testing.T) {
	t.Parallel()

	upright, italic := wrapFont(builtinFont().f), wrapFont(builtinFont().f)
	upright.WithItalic(italic)

	// Zero value is ItalicInherit.
	var zero TextStyle
	if zero.Italic != ItalicInherit {
		t.Fatalf("zero TextStyle.Italic = %v, want ItalicInherit", zero.Italic)
	}

	// Parent ItalicOn -> child ItalicInherit keeps ItalicOn.
	parentEnv := Env{}.WithText(TextStyle{Font: upright, Italic: ItalicOn})
	inherited := parentEnv.ResolveText(TextStyle{})
	if inherited.Italic != ItalicOn || inherited.Font != italic {
		t.Fatalf("inherited = %+v (font=%p), want ItalicOn with italic face %p", inherited, inherited.Font, italic)
	}

	// Parent ItalicOn -> child ItalicNormal overrides back to upright.
	overridden := parentEnv.ResolveText(TextStyle{Italic: ItalicNormal})
	if overridden.Italic != ItalicNormal || overridden.Font != upright {
		t.Fatalf("overridden = %+v (font=%p), want ItalicNormal with upright face %p", overridden, overridden.Font, upright)
	}

	// Grandchild under ItalicNormal -> ItalicOn re-enables italic.
	grandchild := parentEnv.WithText(TextStyle{Italic: ItalicNormal}).ResolveText(TextStyle{Italic: ItalicOn})
	if grandchild.Italic != ItalicOn || grandchild.Font != italic {
		t.Fatalf("grandchild = %+v (font=%p), want ItalicOn with italic face %p", grandchild, grandchild.Font, italic)
	}
}

func TestPhase3LookupWindow(t *testing.T) {
	t.Parallel()

	// Bare Env has no window.
	if w, ok := LookupWindow(Env{}); ok || w != nil {
		t.Fatalf("LookupWindow(Env{}) = (%v, %v), want (nil, false)", w, ok)
	}

	// Explicit nil WindowKey still reports (nil, false).
	if w, ok := LookupWindow(Env{}.With(WindowKey, nil)); ok || w != nil {
		t.Fatalf("LookupWindow(nil WindowKey) = (%v, %v), want (nil, false)", w, ok)
	}

	// Headless Probe has no *Window.
	var probeWin *Window
	var probeOK bool
	p := NewProbe(FromFuncs(
		func(c Constraints, env Env) Size {
			probeWin, probeOK = LookupWindow(env)
			return c.Constrain(Sz(10, 10))
		},
		func(*Canvas, Rect) {},
	), Sz(20, 20))
	defer p.Close()
	p.Frame()
	if probeOK || probeWin != nil {
		t.Fatalf("LookupWindow under Probe = (%v, %v), want (nil, false)", probeWin, probeOK)
	}

	// WindowProbe wires its *Window into Env via layoutEnv().
	var wpWin *Window
	var wpOK bool
	wp := NewWindowProbe(func() Widget {
		return FromFuncs(
			func(c Constraints, env Env) Size {
				wpWin, wpOK = LookupWindow(env)
				return c.Constrain(Sz(10, 10))
			},
			func(*Canvas, Rect) {},
		)
	}, Sz(20, 20))
	defer wp.Close()
	wp.Step(0)
	if !wpOK || wpWin != wp.Window() {
		t.Fatalf("LookupWindow under WindowProbe = (%p, %v), want (%p, true)", wpWin, wpOK, wp.Window())
	}
}

func TestPhase3ReducedMotionAutoWiringProbeAndApp(t *testing.T) {
	t.Run("probe_auto_wires_and_explicit_wins", func(t *testing.T) {
		t.Parallel()
		var gotRoot, gotOverride bool
		p := NewProbe(
			column(
				FromFuncs(
					func(c Constraints, env Env) Size {
						gotRoot = env.ReducedMotion()
						return c.Constrain(Sz(10, 10))
					},
					func(*Canvas, Rect) {},
				),
				Provide(ReducedMotionKey, false, FromFuncs(
					func(c Constraints, env Env) Size {
						gotOverride = env.ReducedMotion()
						return c.Constrain(Sz(10, 10))
					},
					func(*Canvas, Rect) {},
				)),
			),
			Sz(40, 40),
		)
		defer p.Close()

		p.Frame()
		if gotRoot || gotOverride {
			t.Fatalf("default probe frame: root=%v override=%v, want false/false", gotRoot, gotOverride)
		}

		// No manual SetEnv needed: SetReducedMotion(true) auto-wires into layoutEnv().
		p.SetReducedMotion(true)
		p.Frame()
		if !gotRoot {
			t.Fatal("SetReducedMotion(true) was not auto-wired into default Env.ReducedMotion()")
		}
		if gotOverride {
			t.Fatal("explicit Provide(ReducedMotionKey, false) did not override auto-wired SystemReducedMotion")
		}

		// Explicit SetEnv(ReducedMotionKey, false) wins over SystemReducedMotion(true).
		p.Post(func() {
			setEnv(reactive.Untrack(useEnv).With(ReducedMotionKey, false))
		})
		p.Frame()
		if gotRoot {
			t.Fatal("explicit SetEnv(ReducedMotionKey, false) did not win over SystemReducedMotion(true)")
		}
	})

	t.Run("app_auto_wires_system_reduced_motion", func(t *testing.T) {
		resetSysprefTestState(t)
		hasSyncSysprefRead = func() bool { return true }
		readSysprefSnapshot = func() syspref.Snapshot {
			return syspref.Snapshot{ReducedMotion: true}
		}
		watchSyspref = func(func(syspref.Snapshot)) func() { return func() {} }

		a := New(Config{}, func() Widget { return sized(10, 10) })
		reactive.MarkUIThread(a.runtime())
		defer a.Close()

		onSysprefAppBeforeSetup(a)
		// Run under the app's main window loop so layoutEnv() sees the App host.
		prev := runningLoop()
		setRunning(&a.MainWindow().frameLoop)
		defer restoreRunning(prev, &a.MainWindow().frameLoop)

		env := a.MainWindow().frameLoop.layoutEnv()
		a.runAppPosted()
		env = a.MainWindow().frameLoop.layoutEnv()
		if !env.ReducedMotion() {
			t.Fatal("App layoutEnv() did not auto-wire SystemReducedMotion=true into ReducedMotionKey")
		}
	})
}

func TestPhase3AnimationsSnapUnderReducedMotionAndExposeReactiveSources(t *testing.T) {
	t.Parallel()

	var (
		tw *TweenValue[float64]
		sp *SpringValue[float64]
		tl *TimelineValue
	)
	var (
		twTargets  []float64
		twRunnings []bool
		spTargets  []float64
		spRunnings []bool
		tlRunnings []bool
	)

	p := NewProbe(sized(10, 10), Sz(20, 20)).Setup(func() {
		tw = Tween(0.0, 200*time.Millisecond).Easing(EaseLinear)
		sp = Spring(0.0)
		tl = Timeline(200 * time.Millisecond)

		reactive.Watch(tw.TargetSource(), func(v float64) { twTargets = append(twTargets, v) })
		reactive.Watch(tw.RunningSource(), func(v bool) { twRunnings = append(twRunnings, v) })
		reactive.Watch(sp.TargetSource(), func(v float64) { spTargets = append(spTargets, v) })
		reactive.Watch(sp.RunningSource(), func(v bool) { spRunnings = append(spRunnings, v) })
		reactive.Watch(tl.RunningSource(), func(v bool) { tlRunnings = append(tlRunnings, v) })
	})
	defer p.Close()
	p.Frame()

	// Clear initial Watch fires.
	twTargets, twRunnings = nil, nil
	spTargets, spRunnings = nil, nil
	tlRunnings = nil

	// Normal motion: start all three and verify reactive TargetSource and RunningSource updates.
	p.Post(func() {
		reactive.Set(tw, 100)
		reactive.Set(sp, 50)
		tl.Play()
	})
	p.Advance(0)
	if !tw.Running() || !reactive.Peek(tw.RunningSource()) || tw.Target() != 100 || reactive.Peek(tw.TargetSource()) != 100 {
		t.Fatalf("tween started: running=%v/%v target=%v/%v", tw.Running(), reactive.Peek(tw.RunningSource()), tw.Target(), reactive.Peek(tw.TargetSource()))
	}
	if !sp.Running() || !reactive.Peek(sp.RunningSource()) || sp.Target() != 50 || reactive.Peek(sp.TargetSource()) != 50 {
		t.Fatalf("spring started: running=%v/%v target=%v/%v", sp.Running(), reactive.Peek(sp.RunningSource()), sp.Target(), reactive.Peek(sp.TargetSource()))
	}
	if !tl.Running() || !reactive.Peek(tl.RunningSource()) {
		t.Fatalf("timeline started: running=%v/%v", tl.Running(), reactive.Peek(tl.RunningSource()))
	}

	// Advance until all three finish.
	for range 120 {
		p.Advance(25 * time.Millisecond)
	}
	if tw.Running() || reactive.Peek(tw.RunningSource()) || reactive.Peek(tw) != 100 {
		t.Fatalf("tween settled: val=%v running=%v/%v", reactive.Peek(tw), tw.Running(), reactive.Peek(tw.RunningSource()))
	}
	if sp.Running() || reactive.Peek(sp.RunningSource()) || reactive.Peek(sp) != 50 {
		t.Fatalf("spring settled: val=%v running=%v/%v", reactive.Peek(sp), sp.Running(), reactive.Peek(sp.RunningSource()))
	}
	if tl.Running() || reactive.Peek(tl.RunningSource()) || reactive.Peek(tl) != 1 {
		t.Fatalf("timeline settled: val=%v running=%v/%v", reactive.Peek(tl), tl.Running(), reactive.Peek(tl.RunningSource()))
	}
	if !slices.Equal(twTargets, []float64{100}) || !slices.Equal(twRunnings, []bool{true, false}) {
		t.Fatalf("tween reactive history: targets=%v runnings=%v", twTargets, twRunnings)
	}
	if !slices.Equal(spTargets, []float64{50}) || !slices.Equal(spRunnings, []bool{true, false}) {
		t.Fatalf("spring reactive history: targets=%v runnings=%v", spTargets, spRunnings)
	}
	if !slices.Equal(tlRunnings, []bool{true, false}) {
		t.Fatalf("timeline reactive history: runnings=%v", tlRunnings)
	}

	// Enable reduced motion via Probe.SetReducedMotion(true) (no SetEnv):
	// Tween, Spring, and Timeline must all snap immediately without animating!
	p.SetReducedMotion(true)
	p.Frame()

	doneCount := 0
	tl.OnDone(func() { doneCount++ })
	p.Post(func() {
		reactive.Set(tw, 250)
		reactive.Set(sp, 125)
		tl.Reverse()
	})
	p.Frame()

	if reactive.Peek(tw) != 250 || tw.Running() || reactive.Peek(tw.RunningSource()) || reactive.Peek(tw.TargetSource()) != 250 {
		t.Fatalf("tween under reduced motion: val=%v running=%v/%v target=%v",
			reactive.Peek(tw), tw.Running(), reactive.Peek(tw.RunningSource()), reactive.Peek(tw.TargetSource()))
	}
	if reactive.Peek(sp) != 125 || sp.Running() || reactive.Peek(sp.RunningSource()) || reactive.Peek(sp.TargetSource()) != 125 {
		t.Fatalf("spring under reduced motion: val=%v running=%v/%v target=%v",
			reactive.Peek(sp), sp.Running(), reactive.Peek(sp.RunningSource()), reactive.Peek(sp.TargetSource()))
	}
	if reactive.Peek(tl) != 0 || tl.Running() || reactive.Peek(tl.RunningSource()) || doneCount != 1 {
		t.Fatalf("timeline under reduced motion: val=%v running=%v/%v done=%d",
			reactive.Peek(tl), tl.Running(), reactive.Peek(tl.RunningSource()), doneCount)
	}
}

func TestPhase3InvokeMenuItemCrossPlatformEditRouting(t *testing.T) {
	t.Parallel()

	value := State("hello")
	field := &editField{value: value}
	appUndos := 0
	editMenu := EditMenu(EditActions{Undo: func() { appUndos++ }})
	undoItem := editMenu.Items[0]

	p := NewProbe(field, Sz(200, 30))
	defer p.Close()
	p.Frame()

	// Unfocused: InvokeMenuItem falls back to EditActions.Undo.
	p.Post(func() { InvokeMenuItem(undoItem) })
	p.Frame()
	if appUndos != 1 {
		t.Fatalf("unfocused InvokeMenuItem ran app Undo %d times, want 1", appUndos)
	}

	// Disabled fallback item does not run when unfocused.
	disabledRuns := 0
	disabledItem := MenuAction("Noop", "", func() { disabledRuns++ }).BindEnabled(State(false))
	p.Post(func() { InvokeMenuItem(disabledItem) })
	p.Frame()
	if disabledRuns != 0 {
		t.Fatalf("disabled InvokeMenuItem ran %d times, want 0", disabledRuns)
	}

	// Focus the text control, delete a character, then invoke Edit -> Undo:
	// the chord must route to the focused text control instead of EditActions.Undo.
	p.Click(Pt(50, 15))
	p.Key("backspace")
	if got := reactive.Peek(value); got != "hell" {
		t.Fatalf("after Backspace value = %q, want %q", got, "hell")
	}
	p.Post(func() { InvokeMenuItem(undoItem) })
	p.Frame()
	if appUndos != 1 || reactive.Peek(value) != "hello" {
		t.Fatalf("focused InvokeMenuItem: appUndos=%d value=%q, want 1 and %q", appUndos, reactive.Peek(value), "hello")
	}
}

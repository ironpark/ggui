package ggui

import (
	"errors"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

func TestCloseDisposesEverythingBuilt(t *testing.T) {
	t.Parallel()
	n := State(0)
	runs := 0
	p := ProbeBuilder(func() Widget {
		reactive.Observe(func() { reactive.Get(n); runs++ })
		return sized(0, 0)
	}, Sz(10, 10)).Setup(func() {
		reactive.Watch(n, func(int) { runs++ })
	})
	p.Frame()
	if runs != 2 {
		t.Fatalf("runs = %d, want 2 after the first frame", runs)
	}
	p.Close()
	reactive.Set(n, 1)
	if !p.runtime().Flush() {
		t.Fatal("flush did not settle")
	}
	if runs != 2 {
		t.Fatalf("runs = %d after Close, want 2: no effect may outlive Close", runs)
	}
}

func TestAdvanceStepsAnimations(t *testing.T) {
	t.Parallel()
	tw := Tween(0.0, time.Second).Easing(EaseLinear)
	p := NewProbe(sized(0, 0), Sz(10, 10))
	defer p.Close()
	p.Frame()
	reactive.Set(tw, 100)
	p.Advance(0) // the first step takes the start time
	p.Advance(250 * time.Millisecond)
	if got := reactive.Peek(tw); got != 25 {
		t.Fatalf("value after 250ms = %v, want 25", got)
	}
	if Now() != p.world().frame.pinned {
		t.Fatal("Now does not read the probe's clock")
	}
}

func TestPostRunsBeforeTheFrame(t *testing.T) {
	t.Parallel()
	n := State(0)
	var seen []int
	p := ProbeBuilder(func() Widget {
		return Reactive(func() Widget { seen = append(seen, reactive.Get(n)); return sized(0, 0) })
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	p.Post(func() { reactive.Set(n, 1) })
	p.Frame()
	if len(seen) != 2 || seen[1] != 1 {
		t.Fatalf("builder saw %v, want [0 1]", seen)
	}
}

// Work posted before the first frame, as from main before App.Run, waits
// for Setup and the first build rather than being dropped.
func TestPostBeforeStartRunsAfterSetupAndBuild(t *testing.T) {
	t.Parallel()
	var order []string
	n := State(0)
	p := ProbeBuilder(func() Widget {
		order = append(order, "build")
		return Reactive(func() Widget { reactive.Get(n); return sized(0, 0) })
	}, Sz(10, 10)).Setup(func() { order = append(order, "setup") })
	defer p.Close()
	p.Post(func() { order = append(order, "post"); reactive.Set(n, 1) })
	p.Frame()
	p.Frame()
	if want := []string{"setup", "build", "post"}; !slices.Equal(order, want) {
		t.Fatalf("ran %v, want %v, each once", order, want)
	}
}

func TestCycleIsReported(t *testing.T) {
	t.Parallel()
	n := State(0)
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		reactive.Observe(func() { reactive.Set(n, reactive.Get(n)+1) })
	})
	defer p.Close()
	defer func() {
		r := recover()
		err, ok := r.(error)
		if !ok || !errors.Is(err, ErrCycle) {
			t.Fatalf("recovered %v, want an error matching ErrCycle", r)
		}
		// The message says how much of the app is caught in the cycle, so
		// that one stuck effect among many is not read as all of them.
		if !strings.Contains(err.Error(), "never settled") {
			t.Fatalf("the error does not say what did not settle: %v", err)
		}
	}()
	p.Frame()
	t.Fatal("frame returned")
}

// Without the debug build there are no creation sites to print, and the
// error says where to get them.
func TestCycleSaysHowToNameTheEffects(t *testing.T) {
	t.Parallel()
	n := State(0)
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10)).Setup(func() {
		reactive.Observe(func() { reactive.Set(n, reactive.Get(n)+1) })
	})
	defer p.Close()
	defer func() {
		err, _ := recover().(error)
		if err == nil {
			t.Fatal("no cycle reported")
		}
		msg := err.Error()
		if !reactive.Debug {
			if !strings.Contains(msg, "ggui_debug") {
				t.Fatalf("the error does not say how to name the effects: %v", msg)
			}
			return
		}
		if !strings.Contains(msg, "loop_test.go:") {
			t.Fatalf("the debug build did not name the effect's creation site: %v", msg)
		}
	}()
	p.Frame()
	t.Fatal("frame returned")
}

func TestProbeLayoutFollowsSetupAndEnvironmentChanges(t *testing.T) {
	t.Parallel()
	old := reactive.Untrack(useEnv)
	defer setEnv(old)
	dark := State(true)
	var seen float64
	w := FromFuncs(func(c Constraints, env Env) Size {
		seen = env.Spacing()
		return c.Constrain(Sz(10, 10))
	}, func(*Canvas, Rect) {})
	p := NewProbe(Cached(w), Sz(20, 20)).Setup(func() {
		reactive.Watch(dark, func(v bool) { setEnv(Env{}.With(SpacingKey, xutil.Pick(v, 12.0, 8.0))) })
	})
	defer p.Close()
	p.Frame()
	if seen != 12 {
		t.Fatal("first layout did not see the environment set by Setup")
	}
	reactive.Set(dark, false)
	p.Frame()
	if seen != 8 {
		t.Fatal("cached layout did not follow the environment change")
	}
}

func TestPostDefersRepostedWorkToNextFrame(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(0, 0), Sz(10, 10))
	defer p.Close()
	var seen []int
	var again func()
	again = func() {
		seen = append(seen, 1)
		// Bound the callback so a regression fails instead of hanging tests.
		if len(seen) < 10 {
			p.Post(again)
		}
	}
	p.Post(again)
	p.Post(func() { seen = append(seen, 2) })
	p.Frame()
	if len(seen) != 2 || seen[0] != 1 || seen[1] != 2 {
		t.Fatalf("first frame ran %v, want [1 2]", seen)
	}
	p.Frame()
	if len(seen) != 3 || seen[2] != 1 {
		t.Fatalf("second frame ran %v, want [1 2 1]", seen)
	}
}

func TestPostedCloseSkipsRemainingWork(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(0, 0), Sz(10, 10))
	defer p.Close()
	p.Post(p.Close)
	p.Post(func() { t.Error("posted work ran after Close") })
	p.Frame()
}

func TestCloseRejectsLatePostedWork(t *testing.T) {
	t.Parallel()
	p := NewProbe(sized(0, 0), Sz(10, 10))
	defer p.Close()
	p.Frame()
	start, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		<-start
		for range 100 {
			p.Post(func() { t.Error("work ran after Close") })
			p.Announce("late", Polite)
		}
	}()
	close(start)
	p.Close()
	<-done
	if len(p.posted) != 0 || len(p.notices) != 0 {
		t.Fatal("closed probe retained work or announcements")
	}
}

// The pattern UIThread exists for: a component starts work on a goroutine
// and the result reaches its state on the UI goroutine, with no App handed
// down from main.
func TestUIThreadCarriesAResultBackIntoAComponent(t *testing.T) {
	t.Parallel()
	done := make(chan struct{})
	var text *StateValue[string]
	p := ProbeBuilder(func() Widget {
		return Component(func(Build) Widget {
			loaded := State("loading")
			text = loaded
			post := UIThread()
			go func() {
				post(func() { reactive.Set(loaded, "done") })
				close(done)
			}()
			return Reactive(func() Widget { return labelled(reactive.Get(loaded)) })
		})
	}, Sz(100, 20))
	defer p.Close()

	p.Frame() // first layout runs setup, which starts the goroutine
	<-done
	if got := reactive.Peek(text); got != "loading" {
		t.Fatalf("the posted write landed before a frame ran it: %q", got)
	}
	p.Frame()
	if got := reactive.Peek(text); got != "done" {
		t.Fatalf("after a frame the value is %q, want done", got)
	}
}

func TestUIThreadOutsideAFrameIsRefused(t *testing.T) {
	t.Parallel()
	p := ProbeBuilder(func() Widget { return sized(0, 0) }, Sz(10, 10))
	p.Frame()
	p.Close()
	defer func() {
		if recover() == nil {
			t.Fatal("UIThread outside a frame did not say so")
		}
	}()
	UIThread()
}

func TestWorkPostedAfterCloseIsDropped(t *testing.T) {
	t.Parallel()
	var post func(func())
	p := ProbeBuilder(func() Widget { post = UIThread(); return sized(0, 0) }, Sz(10, 10))
	p.Frame()
	p.Close()
	ran := false
	post(func() { ran = true })
	if ran {
		t.Fatal("work posted to a closed app ran immediately")
	}
}

func TestCloseRequestCanKeepTheWindowOpen(t *testing.T) {
	t.Parallel()
	asking := State(false)
	p := NewProbe(labelled("doc"), Sz(100, 20))
	defer p.Close()
	var order []string
	p.OnCloseRequest(func() bool { order = append(order, "save"); reactive.Set(asking, true); return false })
	p.OnCloseRequest(func() bool { order = append(order, "second"); return true })
	p.Frame()
	if p.RequestClose() {
		t.Fatal("closed although a handler kept the window open")
	}
	if !reactive.Peek(asking) || len(order) != 1 {
		t.Fatalf("handlers ran %v; the first false must stop the rest", order)
	}
	p.Frame() // still usable: the question is up
	p.Close()
	if p.RequestClose() {
		t.Fatal("a closed probe closed again")
	}
}

func TestCloseRequestWithAgreeingHandlersCloses(t *testing.T) {
	t.Parallel()
	p := NewProbe(labelled("doc"), Sz(100, 20))
	defer p.Close()
	p.OnCloseRequest(func() bool { return true })
	p.Frame()
	if !p.RequestClose() {
		t.Fatal("handlers agreed but the probe stayed open")
	}
}

func TestNowIsFrozenForTheFrame(t *testing.T) {
	t.Parallel()
	f := &activeWorld().frame
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	raw := t0
	defer SetClock(func() time.Time { return raw })()

	f.begin(raw)
	first := Now()
	raw = raw.Add(3 * time.Millisecond) // time passes while the frame paints
	if got := Now(); got != first {
		t.Fatalf("Now moved mid-frame from %v to %v: widgets in one frame must agree", first, got)
	}
	if got := f.begin(raw); got != first.Add(3*time.Millisecond) {
		t.Fatalf("next frame at %v, want %v", got, first.Add(3*time.Millisecond))
	}
}

func TestFrameClockCapsALongPause(t *testing.T) {
	t.Parallel()
	var f frameClock
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f.begin(t0)
	// The window was hidden for five seconds with no frame, and the frame
	// that comes back must not jump.
	if got := f.begin(t0.Add(5 * time.Second)); got != t0.Add(maxFrameStep) {
		t.Fatalf("after a pause the clock is at %v, want %v", got, t0.Add(maxFrameStep))
	}
	if got := f.begin(t0.Add(5*time.Second + 16*time.Millisecond)); got != t0.Add(maxFrameStep+16*time.Millisecond) {
		t.Fatalf("the frame after the pause is at %v, want a normal step on", got)
	}
}

func TestFrameClockNeverGoesBackwards(t *testing.T) {
	t.Parallel()
	var f frameClock
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f.begin(t0.Add(time.Second))
	if got := f.begin(t0); got != t0.Add(time.Second) {
		t.Fatalf("a clock that went back moved Now to %v", got)
	}
}

func TestProbeAdvanceStepsPastTheCap(t *testing.T) {
	t.Parallel()
	tw := Tween(0.0, time.Second).Easing(EaseLinear)
	p := NewProbe(Reactive(func() Widget { return sized(reactive.Get(tw), 1) }), Sz(200, 20))
	defer p.Close()
	p.Frame()
	reactive.Set(tw, 100)
	p.Advance(0)                      // the first step takes the tween's start
	p.Advance(250 * time.Millisecond) // far more than maxFrameStep
	if got := reactive.Peek(tw); got != 25 {
		t.Fatalf("tween at %v after advancing 250ms, want 25: a probe steps by exactly what it asked for", got)
	}
}

// clockReader reads Now while it paints, as a spinner does.
type clockReader struct {
	widgetseal.Impl
}

func (clockReader) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }
func (clockReader) Paint(*Canvas, Rect)              { Now() }

func TestTimeReadOutsideTheClipDoesNotAnimate(t *testing.T) {
	t.Parallel()
	s := &scroller{child: column(sized(100, 500), clockReader{})}
	p := NewProbe(s, Sz(100, 100))
	defer p.Close()
	animating := func() bool {
		f := &p.world().frame
		f.mu.Lock()
		f.read = false
		f.mu.Unlock()
		p.Frame()
		return f.timeRead()
	}
	if animating() {
		t.Fatal("a clock read below the viewport asked for another frame")
	}
	s.offset = s.overflow // scrolled to the end, the reader in view
	if !animating() {
		t.Fatal("the clock read scrolled into view did not ask for another frame")
	}
}

// A paced look asks for its next frame at the next step, and does not keep
// the frame reading the time, which would ask for every refresh.
func TestPacedAsksForTheNextStepAlone(t *testing.T) {
	f := &activeWorld().frame
	start := time.Date(2026, 1, 1, 0, 0, 0, 10_000_000, time.UTC) // 10 ms past a second
	f.begin(start)
	now := Paced(50 * time.Millisecond)
	if !now.Equal(f.peek()) {
		t.Fatalf("Paced read %v, the frame is at %v", now, f.peek())
	}
	if f.timeRead() {
		t.Fatal("a paced look marked the frame as reading the time")
	}
	if got, want := f.takeWake(), start.Truncate(50*time.Millisecond).Add(50*time.Millisecond); !got.Equal(want) {
		t.Fatalf("woke at %v, want %v", got, want)
	}
}

func TestInnerEffectDisposedWhenOuterReruns(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	outerDep, innerDep := State(0), State(0)
	innerRuns := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			reactive.Get(outerDep)
			reactive.Observe(func() { reactive.Get(innerDep); innerRuns++ })
		})
	})
	defer dispose()
	if innerRuns != 1 {
		t.Fatalf("innerRuns = %d after setup, want 1", innerRuns)
	}
	reactive.Set(innerDep, 1)
	rt.Flush()
	if innerRuns != 2 {
		t.Fatalf("innerRuns = %d after inner change, want 2", innerRuns)
	}
	reactive.Set(outerDep, 1) // outer re-runs: old inner disposed, one new inner created
	rt.Flush()
	reactive.Set(innerDep, 2)
	rt.Flush()
	if innerRuns != 4 {
		t.Fatalf("innerRuns = %d, want 4 (not 5: the stale inner must not fire)", innerRuns)
	}
}

func TestDerivedInsideBuilderDoesNotAccumulate(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	rebuild, n := State(0), State(1)
	computes := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			reactive.Get(rebuild)
			m := Derived(func(Read) int { computes++; return reactive.Get(n) * 2 })
			reactive.Observe(func() { reactive.Get(m) })
		})
	})
	defer dispose()
	reactive.Set(rebuild, 1)
	reactive.Set(rebuild, 2)
	rt.Flush()
	computes = 0
	reactive.Set(n, 5)
	rt.Flush()
	if computes != 1 {
		t.Fatalf("computes = %d after one change, want 1 live Derived", computes)
	}
}

func TestOnCleanupRunsBeforeRerunAndOnDispose(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	dep := State(0)
	var log []string
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			v := reactive.Get(dep)
			log = append(log, "run")
			reactive.OnCleanup(func() { log = append(log, "cleanup") })
			_ = v
		})
	})
	reactive.Set(dep, 1)
	rt.Flush()
	dispose()
	dispose() // idempotent
	want := []string{"run", "cleanup", "run", "cleanup"}
	if len(log) != len(want) {
		t.Fatalf("log = %v, want %v", log, want)
	}
	for i := range want {
		if log[i] != want[i] {
			t.Fatalf("log = %v, want %v", log, want)
		}
	}
}

func TestOnCleanupOutsideEffectPanics(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Fatal("OnCleanup outside an Effect did not panic")
		}
	}()
	reactive.OnCleanup(func() {})
}

func TestUntrackAndPeekDoNotSubscribe(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	a, b := State(0), State(0)
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			runs++
			reactive.Untrack(func() struct {
			} {
				reactive.Get(a)
				return struct {
				}{}
			})
			reactive.Peek(b)
		})
	})
	defer dispose()
	reactive.Set(a, 1)
	reactive.Set(b, 1)
	rt.Flush()
	if runs != 1 {
		t.Fatalf("runs = %d, want 1: untracked reads must not subscribe", runs)
	}
}

func TestFlushSkipsEffectsDisposedEarlierInThePass(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	dep := State(0)
	staleRuns := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			reactive.Get(dep)
			gen := reactive.Peek(dep)
			reactive.Observe(func() {
				reactive.Get(dep)
				if gen != reactive.Peek(dep) {
					staleRuns++ // a child from an older parent run fired
				}
			})
		})
	})
	defer dispose()
	reactive.Set(dep, 1)
	rt.Flush()
	if staleRuns != 0 {
		t.Fatalf("a disposed child effect ran %d times", staleRuns)
	}
}

func TestReactiveRebuildsWithoutParent(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	leaf := State("a")
	parentBuilds, leafBuilds := 0, 0
	var root Widget
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			parentBuilds++
			root = column(Reactive(func() Widget { leafBuilds++; return labelled(reactive.Get(leaf)) }))
		})
	})
	defer dispose()
	MeasureWidget(root, Loose(Sz(100, 100)), Env{})
	reactive.Set(leaf, "b")
	rt.Flush()
	if parentBuilds != 1 || leafBuilds != 2 {
		t.Fatalf("parentBuilds = %d, leafBuilds = %d; want 1 and 2", parentBuilds, leafBuilds)
	}
	if got := root.(*pile).kids[0].(*ComponentWidget).child.(*label).text; got != "b" {
		t.Fatalf("leaf shows %q, want b", got)
	}
}

func TestComponentRunsSetupOnceAndKeepsState(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	setups, builds := 0, 0
	var local *StateValue[int]
	var c *ComponentWidget
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			c = Component(func(Build) Widget {
				setups++
				local = State(0)
				return Reactive(func() Widget { builds++; return sized(float64(reactive.Get(local)), 1) })
			})
		})
	})
	defer dispose()
	c.Layout(Loose(Sz(100, 100)), Env{}) // mounts
	reactive.Set(local, 7)
	rt.Flush()
	if setups != 1 || builds != 2 {
		t.Fatalf("setups = %d, builds = %d; want 1 and 2", setups, builds)
	}
	if got := c.Layout(Loose(Sz(100, 100)), Env{}); got.W != 7 {
		t.Fatalf("component laid out at %v wide, want 7 from its own state", got.W)
	}
}

func TestComponentSetupDoesNotSubscribeParent(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	dep := State(0)
	parentBuilds := 0
	var c *ComponentWidget
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			parentBuilds++
			c = Component(func(Build) Widget {
				reactive.Get(dep) // read during setup
				return Reactive(func() Widget { return sized(0, 0) })
			})
		})
	})
	defer dispose()
	c.Layout(Loose(Sz(100, 100)), Env{})
	reactive.Set(dep, 1)
	rt.Flush()
	if parentBuilds != 1 {
		t.Fatalf("parent rebuilt %d times on a setup read, want 1", parentBuilds)
	}
}

func TestComponentDisposedWithParent(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	parentDep, leaf := State(0), State(0)
	setups, builds := 0, 0
	var c *ComponentWidget
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			reactive.Get(parentDep)
			c = Component(func(Build) Widget {
				setups++
				return Reactive(func() Widget { builds++; reactive.Get(leaf); return sized(0, 0) })
			})
		})
	})
	defer dispose()
	c.Layout(Loose(Sz(100, 100)), Env{})
	reactive.Set(parentDep, 1)
	rt.Flush()
	c.Layout(Loose(Sz(100, 100)), Env{})
	builds = 0
	reactive.Set(leaf, 1)
	rt.Flush()
	if setups != 2 || builds != 1 {
		t.Fatalf("setups = %d, builds = %d; want 2 setups and 1 live builder", setups, builds)
	}
}

func TestChildCleanupCanDisposeSibling(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	var stopSibling func()
	var cleaned []int
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.OnCleanup(func() { cleaned = append(cleaned, 0); stopSibling() }) })
		stopSibling = reactive.Observe(func() { reactive.OnCleanup(func() { cleaned = append(cleaned, 1) }) })
		reactive.Observe(func() { reactive.OnCleanup(func() { cleaned = append(cleaned, 2) }) })
	})
	defer dispose()
	dispose()
	if len(cleaned) != 3 || cleaned[0] != 0 || cleaned[1] != 1 || cleaned[2] != 2 {
		t.Fatalf("cleanup skipped or repeated a sibling: %v", cleaned)
	}
}

func TestEffectRemovalPreservesExecutionOrder(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := State(0)
	var seen []int
	var stops []func()
	dispose := rt.Root(func() {
		for i := range 5 {
			stops = append(stops, reactive.Observe(func() { reactive.Get(n); seen = append(seen, i) }))
		}
	})
	defer dispose()
	stops[1]()
	stops[3]()
	seen = nil
	reactive.Set(n, 1)
	if !rt.Flush() {
		t.Fatal("effects did not settle")
	}
	if len(seen) != 3 || seen[0] != 0 || seen[1] != 2 || seen[2] != 4 {
		t.Fatalf("effect order = %v, want [0 2 4]", seen)
	}
}

// mountProps holds a slice, so == cannot compare it, and declares its own
// equality instead.
type mountProps struct {
	Title string
	Tags  []string
}

func (p mountProps) Equal(o mountProps) bool {
	return p.Title == o.Title && slices.Equal(p.Tags, o.Tags)
}

func TestEqualDerivedPropsDoNotRebuild(t *testing.T) {
	t.Parallel()
	tick := State(0)
	builds := 0
	p := ProbeBuilder(func() Widget {
		props := Derived(func(Read) mountProps { reactive.Get(tick); return mountProps{Title: "a", Tags: []string{"x"}} })
		return View(props, func(value mountProps) Widget { builds++; return labelled(value.Title) })
	}, Sz(200, 200))
	defer p.Close()
	p.Frame()
	for range 3 {
		reactive.Update(tick, func(n int) int { return n + 1 })
		p.Frame()
	}
	if builds != 1 {
		t.Fatalf("equal props rebuilt %d times", builds)
	}
}

// A type without an Equal method and without comparable fields notifies on
// every write, as it always has: there is nothing to compare it with.
func TestSignalWithoutEqualityNotifiesEveryWrite(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := State([]int{1})
	runs := 0
	defer rt.Root(func() { reactive.Observe(func() { reactive.Get(s); runs++ }) })()
	reactive.Set(s, []int{1})
	rt.Flush()
	if runs != 2 {
		t.Fatalf("effect ran %d times, want a notification for an uncomparable write", runs)
	}
}

// The frame a window is woken for reaches the instant it was woken for,
// however far past the cap on a frame's step it lies, so that a look
// waiting half a second changes at the first frame after. A frame after a
// pause no one asked to be woken from keeps the cap.
func TestAWokenFrameReachesItsWake(t *testing.T) {
	t.Parallel()
	var f frameClock
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f.begin(t0)
	f.wake = t0.Add(530 * time.Millisecond)
	f.takeWake()
	if got := f.begin(t0.Add(530 * time.Millisecond)); got != t0.Add(530*time.Millisecond) {
		t.Fatalf("the woken frame is at %v, want the wake at %v", got, t0.Add(530*time.Millisecond))
	}
	// Woken late, it goes no further than the wake.
	f.wake = t0.Add(time.Second)
	f.takeWake()
	if got := f.begin(t0.Add(5 * time.Second)); got != t0.Add(time.Second) {
		t.Fatalf("a late woken frame is at %v, want the wake at %v", got, t0.Add(time.Second))
	}
	if got := f.begin(t0.Add(10 * time.Second)); got != t0.Add(time.Second+maxFrameStep) {
		t.Fatalf("a frame after a pause is at %v, want %v", got, t0.Add(time.Second+maxFrameStep))
	}
}

// waiter asks to be painted again every period, as a caret blinks.
type waiter struct {
	widgetseal.Impl
	period time.Duration
}

func (waiter) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }
func (w waiter) Paint(*Canvas, Rect) {
	now := FrameTime()
	WakeAt(now.Truncate(w.period).Add(w.period))
}

// A look that changes every half second costs a window one frame each
// time, at the instant it asked for.
func TestAWindowWakesOnceForEachWake(t *testing.T) {
	// The clock starts a fraction of a millisecond before a wake, where a
	// run on the wall clock once started: the first wake is then nearer
	// than a millisecond, and still the instant to wake at.
	now := time.Date(2026, 1, 1, 0, 0, 0, int(500*time.Millisecond-300*time.Microsecond), time.UTC)
	defer SetClock(func() time.Time { return now })()
	p := NewWindowProbe(func() Widget { return waiter{period: 500 * time.Millisecond} }, Sz(40, 40))
	defer p.Close()
	p.Step(0)
	frames := p.Idle(16*time.Millisecond, 2*time.Second)
	if len(frames) < 3 || len(frames) > 4 {
		t.Fatalf("%d frames over two seconds, want one each half second: %v", len(frames), frames)
	}
	for i, fr := range frames {
		if fr.Next || fr.At.Sub(fr.At.Truncate(500*time.Millisecond)) != 0 {
			t.Fatalf("frame %d at %v asked for the next %v; want one at each half second and no more", i, fr.At, fr.Next)
		}
	}
}

// pacer loops on with no end, as a spinner does.
type pacer struct {
	widgetseal.Impl
}

func (pacer) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) }
func (pacer) Paint(*Canvas, Rect)              { Paced(50 * time.Millisecond) }

// A paced look painted wholly outside its clip, as one in a card scrolled
// half out of view is, wakes no window: nothing it paints can show. Within
// the clip, it paces.
func TestAWakeOutsideTheClipWakesNothing(t *testing.T) {
	for _, y := range []float64{80, 0} {
		p := NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Constrain(Sz(100, 100)) }, func(dst *Canvas, r Rect) {
				dst.Clip(Rct(r.Origin, Sz(100, 50))).Paint(pacer{}, Rct(r.Origin.Add(Pt(0, y)), Sz(20, 20)))
			})
		}, Sz(100, 100))
		fr := p.Step(0)
		p.Close()
		if hidden := y > 50; fr.Next || fr.Wake.IsZero() != hidden {
			t.Fatalf("a paced look at %v, the clip 50 tall, asked for the next frame %v and woke at %v", y, fr.Next, fr.Wake)
		}
	}
}

func TestAppLaysOutOnlyWhenSomethingChanged(t *testing.T) {
	t.Parallel()
	a := New(Config{}, func() Widget { return sized(0, 0) })
	w := a.MainWindow()
	w.root = w.build()
	size := Sz(100, 100)
	if !w.needsLayout(size) {
		t.Fatal("first frame must lay out")
	}
	if w.needsLayout(size) {
		t.Fatal("a still frame must not lay out")
	}
	if !w.needsLayout(Sz(200, 100)) || w.needsLayout(Sz(200, 100)) {
		t.Fatal("a resize must lay out once")
	}
	reactive.Set(State(0), 1)
	if !w.needsLayout(Sz(200, 100)) {
		t.Fatal("a signal write must lay out")
	}
	if w.needsLayout(Sz(200, 100)) {
		t.Fatal("a still frame after layout must not lay out")
	}
	w.canvas.scale = 2
	if !w.needsLayout(Sz(200, 100)) || w.needsLayout(Sz(200, 100)) {
		t.Fatal("a scale change at the same logical size must lay out once")
	}
}

func TestLayoutRerunsWhenScaleChangesAtSameLogicalSize(t *testing.T) {
	var scales []float64
	widget := FromFuncs(func(c Constraints, _ Env) Size {
		scales = append(scales, CurrentScale())
		return c.Constrain(Sz(50, 50))
	}, func(*Canvas, Rect) {})

	w := newWindow(nil, nil, Config{Width: 100, Height: 100}, func() Widget { return widget })
	w.headless()
	defer w.close()
	w.start()

	s1 := ggfx.NewImage(100, 100)
	defer s1.Deallocate()
	s2 := ggfx.NewImage(200, 200)
	defer s2.Deallocate()
	s15 := ggfx.NewImage(150, 150)
	defer s15.Deallocate()

	w.draw(s1, 1, false, nil, offloadSink{})
	w.draw(s1, 1, false, nil, offloadSink{}) // same logical size and scale: must not re-layout
	w.draw(s2, 2, true, nil, offloadSink{})  // 100x100 logical at 2x scale: must re-layout
	w.draw(s2, 2, false, nil, offloadSink{}) // same logical size and scale: must not re-layout
	w.draw(s15, 1.5, true, nil, offloadSink{})
	if want := []float64{1, 2, 1.5}; !slices.Equal(scales, want) {
		t.Fatalf("Window.draw layout scales = %v, want %v", scales, want)
	}

	// Probe.SetScale changes scale at the same logical size too.
	scales = nil
	p := NewProbe(widget, Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Frame()
	p.SetScale(2)
	p.Frame()
	p.Frame()
	if want := []float64{1, 2}; !slices.Equal(scales, want) {
		t.Fatalf("Probe layout scales = %v, want %v", scales, want)
	}
}

func TestCachedAndComponentRelayoutWhenScaleChangesAtSameLogicalSize(t *testing.T) {
	var scales []float64
	leaf := FromFuncs(func(c Constraints, _ Env) Size {
		scales = append(scales, CurrentScale())
		return c.Constrain(Sz(50, 50))
	}, func(*Canvas, Rect) {})

	build := func() Widget {
		return Cached(Component(func(Build) Widget { return Cached(leaf) }))
	}

	w := newWindow(nil, nil, Config{Width: 100, Height: 100}, build)
	w.headless()
	defer w.close()
	w.start()

	s1 := ggfx.NewImage(100, 100)
	defer s1.Deallocate()
	s2 := ggfx.NewImage(200, 200)
	defer s2.Deallocate()

	w.draw(s1, 1, false, nil, offloadSink{})
	w.draw(s1, 1, false, nil, offloadSink{}) // unchanged scale & logical size: cached
	w.draw(s2, 2, true, nil, offloadSink{})  // 100x100 logical at 2x: Cached/Component must re-layout
	w.draw(s2, 2, false, nil, offloadSink{}) // unchanged scale & logical size: cached
	if want := []float64{1, 2}; !slices.Equal(scales, want) {
		t.Fatalf("Window.draw Cached+Component layout scales = %v, want %v", scales, want)
	}

	scales = nil
	p := ProbeBuilder(build, Sz(100, 100))
	defer p.Close()
	p.Frame()
	p.Frame()
	p.SetScale(1.5)
	p.Frame()
	p.Frame()
	if want := []float64{1, 1.5}; !slices.Equal(scales, want) {
		t.Fatalf("Probe Cached+Component layout scales = %v, want %v", scales, want)
	}
}

// stateWritingLayout writes a StateValue each time it is laid out, which
// asks for another layout, so a frame never settles.
type stateWritingLayout struct {
	widgetseal.Impl
	n *StateValue[int]
}

func (w stateWritingLayout) Layout(c Constraints, env Env) Size {
	reactive.Set(w.n, reactive.Peek(w.n)+1)
	return Size{}
}
func (stateWritingLayout) Paint(*Canvas, Rect) {}

// A layout that writes state on every pass settles no frame: the error
// says which code wrote it, as no effect is stuck to name.
func TestCycleNamesALayoutThatWritesState(t *testing.T) {
	t.Parallel()
	n := State(0)
	p := ProbeBuilder(func() Widget { return Reactive(func() Widget { reactive.Get(n); return stateWritingLayout{n: n} }) }, Sz(10, 10))
	defer p.Close()
	defer func() {
		r := recover()
		err, ok := r.(error)
		if !ok || !errors.Is(err, ErrCycle) {
			t.Fatalf("recovered %v, want an error matching ErrCycle", r)
		}
		if !strings.Contains(err.Error(), "stateWritingLayout.Layout") {
			t.Fatalf("the error does not name the layout that wrote state: %v", err)
		}
	}()
	p.Frame()
	t.Fatal("frame returned")
}

// Settle steps the clock until an animation has arrived, and gives up on a
// look that reads the time every frame.
// A tween made before any probe, in no tree, is stepped by the probe's
// frames, and Settle waits for it as for the tree's own.
func TestProbeSettleWaitsForATweenMadeBeforeIt(t *testing.T) {
	t.Parallel()
	early := Tween(0.0, time.Second)
	p := NewProbe(FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(*Canvas, Rect) {}), Sz(10, 10))
	defer p.Close()
	reactive.Set(early, 100)
	if !p.Settle(2*time.Second) || reactive.Peek(early) != 100 {
		t.Fatalf("settled with a tween made before the probe at %v, want 100", reactive.Peek(early))
	}
}

func TestProbeSettle(t *testing.T) {
	t.Parallel()
	var tw *TweenValue[float64]
	var eased float64
	over := false
	p := ProbeBuilder(func() Widget {
		tw = Tween(0.0, 300*time.Millisecond)
		return FromFuncs(
			func(c Constraints, _ Env) Size { return c.Max() },
			func(dst *Canvas, r Rect) {
				eased = dst.Ease(Anchor{Rect: r}, settleSlot, xutil.Pick(over, 1.0, 0.0), 200*time.Millisecond)
			},
		)
	}, Sz(100, 100))
	defer p.Close()
	if !p.Settle(time.Second) {
		t.Fatal("a still tree did not settle")
	}
	reactive.Set(tw, 10)
	over = true
	if !p.Settle(time.Second) {
		t.Fatal("a tween and an ease of a fraction of a second did not settle in one")
	}
	if got := reactive.Peek(tw); got != 10 || eased != 1 {
		t.Fatalf("settled with the tween at %v and the ease at %v, want 10 and 1", got, eased)
	}
	// No further than the limit, however short of a frame it is.
	reactive.Set(tw, 20)
	if p.Settle(time.Nanosecond) || reactive.Peek(tw) == 20 {
		t.Fatalf("a tween of 300ms settled within a nanosecond, at %v", reactive.Peek(tw))
	}
	p.Settle(time.Second)
	over = false
	if p.Settle(50 * time.Millisecond) {
		t.Fatalf("an ease of 200ms settled within 50ms, at %v", eased)
	}

	forever := NewProbe(FromFuncs(
		func(c Constraints, _ Env) Size { return c.Max() },
		func(*Canvas, Rect) { Now() },
	), Sz(10, 10))
	defer forever.Close()
	if forever.Settle(200 * time.Millisecond) {
		t.Fatal("a widget that reads the time every frame settled")
	}
}

var settleSlot = NewSlot[*Motion]("settle test")

// WaitFor runs the frames that take posted work in until its condition
// holds, and reports a condition that never does.
func TestProbeWaitFor(t *testing.T) {
	t.Parallel()
	done := State(false)
	p := NewProbe(FromFuncs(
		func(c Constraints, _ Env) Size { return c.Max() },
		func(*Canvas, Rect) {},
	), Sz(10, 10))
	defer p.Close()
	p.Frame()
	go func() {
		time.Sleep(20 * time.Millisecond)
		p.Post(func() { reactive.Set(done, true) })
	}()
	if !p.WaitFor(func() bool { return reactive.Peek(done) }, 5*time.Second) {
		t.Fatal("the posted work never showed")
	}
	if p.WaitFor(func() bool { return false }, 10*time.Millisecond) {
		t.Fatal("a condition that never holds was reported as held")
	}
}

// A probe that is closed runs nothing more, so there is nothing to wait
// for.
func TestProbeWaitForOnAClosedProbe(t *testing.T) {
	t.Parallel()
	p := NewProbe(FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(*Canvas, Rect) {}), Sz(10, 10))
	p.Close()
	start := time.Now()
	if p.WaitFor(func() bool { return false }, 5*time.Second) || time.Since(start) > time.Second {
		t.Fatalf("WaitFor on a closed probe took %v", time.Since(start))
	}
}

func TestProbeWaitForKeepsToItsTimeout(t *testing.T) {
	t.Parallel()
	done := State(false)
	p := NewProbe(FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(*Canvas, Rect) {}), Sz(10, 10))
	defer p.Close()
	p.Frame()
	// Far enough on that a busy machine's delays are not taken for waiting.
	const later = 10 * time.Second
	post := time.AfterFunc(later, func() { p.Post(func() { reactive.Set(done, true) }) })
	defer post.Stop()
	start := time.Now()
	held := p.WaitFor(func() bool { return reactive.Peek(done) }, time.Millisecond)
	if spent := time.Since(start); held || spent > later/2 {
		t.Fatalf("WaitFor of 1ms reported %v after %v, for work posted %v on", held, spent, later)
	}
}

// Mixed Paced rates in one window coalesce onto the fastest requested period,
// so 20 fps beside 30 fps wakes strictly at 30 fps (zero beat wakes), and two
// slow periods (2.5s + 3.3s) keep a full 2.5s idle gap.
func TestPacedCoalescesMixedRatesInOneWindow(t *testing.T) {
	t.Run("30fps_and_20fps", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		defer SetClock(func() time.Time { return now })()
		p := NewWindowProbe(func() Widget {
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Constrain(Sz(60, 40)) },
				func(dst *Canvas, r Rect) {
					Paced(time.Second / 30)
					Paced(50 * time.Millisecond) // 20 fps
				},
			)
		}, Sz(60, 40))
		defer p.Close()
		p.Step(0)
		frames := p.Idle(16*time.Millisecond, time.Second)
		// 30 fps over 1s is 30 wakes (old uncoalesced code produced ~40 wakes).
		if len(frames) < 29 || len(frames) > 31 {
			t.Fatalf("30fps+20fps produced %d wakes in 1s, want ~30 (no beat wakes)", len(frames))
		}
	})

	t.Run("slow_rates_preserve_idle_gap", func(t *testing.T) {
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		defer SetClock(func() time.Time { return now })()
		p := NewWindowProbe(func() Widget {
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Constrain(Sz(60, 40)) },
				func(dst *Canvas, r Rect) {
					Paced(2500 * time.Millisecond)
					Paced(3300 * time.Millisecond)
				},
			)
		}, Sz(60, 40))
		defer p.Close()
		p.Step(0)
		frames := p.Idle(16*time.Millisecond, 10*time.Second)
		if len(frames) != 4 {
			t.Fatalf("2.5s+3.3s produced %d wakes in 10s, want 4", len(frames))
		}
		prev := now
		for i, fr := range frames {
			if gap := fr.At.Sub(prev); gap != 2500*time.Millisecond {
				t.Fatalf("wake %d gap = %v, want 2.5s", i, gap)
			}
			prev = fr.At
		}
	})

	t.Run("explicit_WakeAt_not_delayed_by_slow_Paced", func(t *testing.T) {
		f := &activeWorld().frame
		start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		f.begin(start)
		Paced(2 * time.Second)
		WakeAt(start.Add(400 * time.Millisecond))
		if got, want := f.takeWake(), start.Add(400*time.Millisecond); !got.Equal(want) {
			t.Fatalf("wake = %v, want %v", got, want)
		}
	})
}

func TestAlignPacedStepMultiWindow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		step time.Duration
		base time.Duration
		want time.Duration
	}{
		{"alone", 50 * time.Millisecond, 0, 50 * time.Millisecond},
		{"30fps_base_20fps_window", 50 * time.Millisecond, time.Second / 30, 2 * (time.Second / 30)},
		{"60fps_base_20fps_window_exact", 50 * time.Millisecond, time.Second / 60, 3 * (time.Second / 60)},
		{"60fps_base_30fps_window_exact", time.Second / 30, time.Second / 60, 2 * (time.Second / 60)},
		{"slow_2.5s_base_3.3s_window", 3300 * time.Millisecond, 2500 * time.Millisecond, 5000 * time.Millisecond},
	}
	for _, tc := range cases {
		if got := alignPacedStep(tc.step, tc.base); got != tc.want {
			t.Errorf("%s: alignPacedStep(%v, %v) = %v, want %v", tc.name, tc.step, tc.base, got, tc.want)
		}
	}

	// Verify Window.alignPacedStep reads sibling active windows and ignores hidden/closed ones.
	a := New(Config{Title: "w1"}, func() Widget { return Empty() })
	defer a.Close()
	w2, err := a.OpenWindow(Config{Title: "w2"}, func() Widget { return Empty() })
	if err != nil {
		t.Fatalf("OpenWindow: %v", err)
	}
	defer w2.Close()

	a.MainWindow().pacedStep.Store(int64(time.Second / 30))
	if got, want := w2.alignPacedStep(50*time.Millisecond), 2*(time.Second/30); got != want {
		t.Fatalf("w2.alignPacedStep(50ms) with w1 at 30fps = %v, want %v", got, want)
	}
	// Hidden w1 stops pulling w2 off its exact 20fps pace.
	a.MainWindow().Hide()
	if got, want := w2.alignPacedStep(50*time.Millisecond), 50*time.Millisecond; got != want {
		t.Fatalf("w2.alignPacedStep(50ms) after w1.Hide() = %v, want %v", got, want)
	}
}

func TestForgetPaintDepsRetainsOffWindowPureDepsAndMaintainsIndex(t *testing.T) {
	t.Parallel()

	// BUG-1 + PERF-15: off-window pure paint deps must be collapsed to empty
	// bounds (not evicted) on partial paint, and paintDepIdx must stay in exact
	// sync after incremental swap-remove.
	const n = 48 // > mostScannedReads so paintDepIdx is active
	var l frameLoop
	window := Rct(Pt(0, 0), Sz(200, 200))
	visSigs := make([]*StateValue[int], n)
	for i := range n {
		visSigs[i] = State(i)
		l.recordPaintDep(Rct(Pt(float64(i*4), 10), Sz(4, 10)), visSigs[i], visSigs[i].LayoutVersion(), true)
	}
	offSig := State(100)
	l.recordPaintDep(Rct(Pt(10, 400), Sz(50, 20)), offSig, offSig.LayoutVersion(), true)
	// A second off-window read of the same source at another off-window rect
	// must deduplicate into the single empty-bounds entry.
	l.recordPaintDep(Rct(Pt(80, 500), Sz(50, 20)), offSig, offSig.LayoutVersion(), true)

	// Partial paint covers the first 20 visible deps [0..80, 0..30].
	l.forgetPaintDeps([]Rect{Rct(Pt(0, 0), Sz(80, 30))}, window)

	if len(l.paintDepIdx) != len(l.paintDeps) {
		t.Fatalf("paintDepIdx len=%d != paintDeps len=%d after forgetPaintDeps", len(l.paintDepIdx), len(l.paintDeps))
	}
	for i, dep := range l.paintDeps {
		gotIdx, ok := l.paintDepIdx[paintDepKey{src: dep.src, bounds: rectBitsKey(dep.bounds)}]
		if !ok || gotIdx != i {
			t.Fatalf("paintDepIdx out of sync at %d: ok=%v gotIdx=%d", i, ok, gotIdx)
		}
	}

	// Mutating offSig must still classify as a pure paint-only change with 0 damage.
	reactive.Set(offSig, 101)
	if !l.checkPaintDeps() {
		t.Fatal("checkPaintDeps returned false after off-window pure dep mutation")
	}
	if len(l.paintDamages) != 0 {
		t.Fatalf("off-window pure dep produced non-empty damages: %v", l.paintDamages)
	}
	l.commitPaintDepVersions()
	l.paintDirty = false
	if l.checkPaintDeps() {
		t.Fatal("checkPaintDeps remained dirty after commitPaintDepVersions")
	}
}

type clippedPaintCustomNode struct {
	sig *StateValue[color.Color]
}

func (n *clippedPaintCustomNode) Layout(lc *Layout, c Constraints) Size {
	return c.Constrain(Sz(60, 30))
}

func (n *clippedPaintCustomNode) Paint(pc *Paint) {
	col := pc.Get(n.sig)
	pc.Canvas().FillRect(pc.Rect(), col)
}

func TestClippedPaintDepRemainsPaintOnlyAcrossRepeatedMutations(t *testing.T) {
	t.Parallel()

	t.Run("InternalPortHiddenChildInTallWindow", func(t *testing.T) {
		t.Parallel()

		boxCol := State[color.Color](color.NRGBA{R: 220, G: 60, B: 60, A: 255})
		customCol := State[color.Color](color.NRGBA{R: 40, G: 160, B: 90, A: 255})

		hiddenBox := FromFuncs(
			func(c Constraints, _ Env) Size { return c.Constrain(Sz(60, 30)) },
			func(dst *Canvas, r Rect) {
				var col color.Color
				reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
					dst.RecordPaintRead(r, dep)
				}, func() {
					col = reactive.Get(boxCol)
				})
				dst.FillRect(r, col)
			},
		)
		hiddenCustom := Custom(func(*Mount) *clippedPaintCustomNode {
			return &clippedPaintCustomNode{sig: customCol}
		})

		// Port clips to Y=[20..120], while the scrolled-out children sit at
		// Y=[260..325]: completely outside the port clip, yet inside the
		// 240x360 window and further than damageReach (48px) below the port.
		portWidget := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(hiddenBox, Tight(Sz(60, 30)), env)
				MeasureWidget(hiddenCustom, Tight(Sz(60, 30)), env)
				return c.Constrain(Sz(200, 100))
			},
			func(dst *Canvas, r Rect) {
				clip := dst.InternalPort(r, widgetseal.Token{})
				clip.Paint(hiddenBox, Rct(Pt(r.Origin.X+10, r.Origin.Y+240), Sz(60, 30)))
				clip.Paint(hiddenCustom, Rct(Pt(r.Origin.X+10, r.Origin.Y+275), Sz(60, 30)))
			},
		)
		root := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(portWidget, Tight(Sz(200, 100)), env)
				return c.Max()
			},
			func(dst *Canvas, _ Rect) {
				dst.Paint(portWidget, Rct(Pt(10, 20), Sz(200, 100)))
			},
		)

		p := NewProbe(root, Sz(240, 360)).Strict()
		defer p.Close()

		p.Frame()
		if got := p.LayoutCount(); got != 1 {
			t.Fatalf("initial LayoutCount = %d, want 1", got)
		}

		// Repeated mutations of both clipped-out Paint-channel deps (including
		// identical color.Color writes that still bump StateGen) must neither
		// evict the dep nor fall back to Layout.
		for i := range 3 {
			p.Set(boxCol, color.Color(color.NRGBA{R: uint8(10 + i*20), G: 80, B: 200, A: 255}))
			p.Frame()
			if got := p.LayoutCount(); got != 1 {
				t.Fatalf("boxCol step %d triggered unexpected layout: LayoutCount = %d, want 1", i+1, got)
			}
			if dmg := p.LastPaintDamage(); len(dmg) != 0 {
				t.Fatalf("boxCol step %d produced unexpected damage %v for clipped-out widget", i+1, dmg)
			}
		}
		for i := range 3 {
			p.Set(customCol, color.Color(color.NRGBA{R: 50, G: uint8(120 + i*20), B: 210, A: 255}))
			p.Frame()
			if got := p.LayoutCount(); got != 1 {
				t.Fatalf("customCol step %d triggered unexpected layout: LayoutCount = %d, want 1", i+1, got)
			}
			if dmg := p.LastPaintDamage(); len(dmg) != 0 {
				t.Fatalf("customCol step %d produced unexpected damage %v for clipped-out CustomNode", i+1, dmg)
			}
		}
	})

	t.Run("WindowProbeClippedHiddenChildSkipsFrame", func(t *testing.T) {
		t.Parallel()

		col := State[color.Color](color.NRGBA{R: 220, G: 60, B: 60, A: 255})
		hidden := FromFuncs(
			func(c Constraints, _ Env) Size { return c.Constrain(Sz(60, 30)) },
			func(dst *Canvas, r Rect) {
				var c color.Color
				reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
					dst.RecordPaintRead(r, dep)
				}, func() {
					c = reactive.Get(col)
				})
				dst.FillRect(r, c)
			},
		)
		port := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(hidden, Tight(Sz(60, 30)), env)
				return c.Constrain(Sz(200, 100))
			},
			func(dst *Canvas, r Rect) {
				clip := dst.InternalPort(r, widgetseal.Token{})
				clip.Paint(hidden, Rct(Pt(r.Origin.X+10, r.Origin.Y+240), Sz(60, 30)))
			},
		)
		wp := NewWindowProbe(func() Widget {
			return FromFuncs(
				func(c Constraints, env Env) Size {
					MeasureWidget(port, Tight(Sz(200, 100)), env)
					return c.Max()
				},
				func(dst *Canvas, _ Rect) {
					dst.Paint(port, Rct(Pt(10, 20), Sz(200, 100)))
				},
			)
		}, Sz(240, 360))
		defer wp.Close()

		wp.Step(0)
		baseLayouts := wp.w.layoutCount
		for i := range 3 {
			wp.Window().Post(func() {
				reactive.Set[color.Color](col, color.NRGBA{R: 20, G: uint8(40 + i*30), B: 200, A: 255})
			})
			fr := wp.Step(16 * time.Millisecond)
			if wp.w.layoutCount != baseLayouts {
				t.Fatalf("WindowProbe step %d triggered unexpected layout (%d -> %d)", i+1, baseLayouts, wp.w.layoutCount)
			}
			if fr.Painted != FrameSkipped {
				t.Fatalf("WindowProbe step %d painted %v, want FrameSkipped", i+1, fr.Painted)
			}
		}
	})

	t.Run("PartiallyClippedDamageClampedToViewport", func(t *testing.T) {
		t.Parallel()

		col := State[color.Color](color.NRGBA{R: 200, G: 50, B: 50, A: 255})
		child := FromFuncs(
			func(c Constraints, _ Env) Size { return c.Constrain(Sz(80, 60)) },
			func(dst *Canvas, r Rect) {
				var c color.Color
				reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
					dst.RecordPaintRead(r, dep)
				}, func() {
					c = reactive.Get(col)
				})
				dst.FillRect(r, c)
			},
		)
		port := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(child, Tight(Sz(80, 60)), env)
				return c.Constrain(Sz(200, 100))
			},
			func(dst *Canvas, r Rect) {
				clip := dst.InternalPort(r, widgetseal.Token{})
				// Child spans Y=[100..160], clipped by port Y=[20..120] -> visible Y=[100..120].
				clip.Paint(child, Rct(Pt(r.Origin.X+10, r.Origin.Y+80), Sz(80, 60)))
			},
		)
		root := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(port, Tight(Sz(200, 100)), env)
				return c.Max()
			},
			func(dst *Canvas, _ Rect) {
				dst.Paint(port, Rct(Pt(10, 20), Sz(200, 100)))
			},
		)

		p := NewProbe(root, Sz(240, 360)).Strict()
		defer p.Close()
		p.Frame()

		wantDamage := Rct(Pt(20, 100), Sz(80, 20))
		for i := range 3 {
			p.Set(col, color.Color(color.NRGBA{R: 30, G: uint8(80 + i*40), B: 220, A: 255}))
			p.Frame()
			if got := p.LayoutCount(); got != 1 {
				t.Fatalf("step %d ran unexpected layout: LayoutCount = %d, want 1", i+1, got)
			}
			dmg := p.LastPaintDamage()
			if len(dmg) != 1 || dmg[0] != wantDamage {
				t.Fatalf("step %d damage = %v, want [%v]", i+1, dmg, wantDamage)
			}
		}
	})

	t.Run("FarShadowBoundsReachableInHeadlessPartialPaint", func(t *testing.T) {
		t.Parallel()

		col := State[color.Color](color.NRGBA{R: 180, G: 40, B: 90, A: 255})
		farPainter := FromFuncs(
			func(c Constraints, _ Env) Size { return c.Constrain(Sz(40, 20)) },
			func(dst *Canvas, r Rect) {
				// Simulate a wide shadow/halo reaching 100px below r (> damageReach=48px)
				// into an enclosing clip while r itself sits outside that clip.
				shadow := Rct(Pt(r.Origin.X, r.Origin.Y+100), Sz(40, 20))
				reactive.Measure(func(dep reactive.LayoutSource, _ uint64) {
					dst.RecordPaintRead(r.Union(shadow), dep)
				}, func() {
					_ = reactive.Get(col)
				})
			},
		)
		port := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(farPainter, Tight(Sz(40, 20)), env)
				return c.Constrain(Sz(200, 100))
			},
			func(dst *Canvas, r Rect) {
				clip := dst.InternalPort(r, widgetseal.Token{})
				clip.Paint(farPainter, Rct(Pt(r.Origin.X+10, r.Origin.Y-90), Sz(40, 20)))
			},
		)
		root := FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(port, Tight(Sz(200, 100)), env)
				return c.Max()
			},
			func(dst *Canvas, _ Rect) {
				dst.Paint(port, Rct(Pt(10, 100), Sz(200, 100)))
			},
		)

		p := NewProbe(root, Sz(240, 360)).Strict()
		defer p.Close()
		p.Frame()

		for i := range 3 {
			p.Set(col, color.Color(color.NRGBA{R: uint8(40 + i*50), G: 90, B: 180, A: 255}))
			p.Frame()
			if got := p.LayoutCount(); got != 1 {
				t.Fatalf("step %d ran unexpected layout: LayoutCount = %d, want 1", i+1, got)
			}
		}
	})
}

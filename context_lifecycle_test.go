package ggui

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

func assertContextPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s: expected panic, got none", name)
		}
	}()
	fn()
}

func TestTurnTokenPanicsOnZeroAndExpiredContexts(t *testing.T) {
	t.Parallel()

	s := State(1)
	st := NewStore(struct{ N int }{N: 1})

	// Zero-value capability contexts must panic immediately.
	assertContextPanic(t, "zero Read.Get", func() { (Read{}).Get(s) })
	assertContextPanic(t, "zero Read.Env", func() { _ = (Read{}).Env() })
	assertContextPanic(t, "zero UI.Peek", func() { (UI{}).Peek(s) })
	assertContextPanic(t, "zero UI.Set", func() { (UI{}).Set(s, 2) })
	assertContextPanic(t, "zero UI.Update", func() { (UI{}).Update(s, func(n int) int { return n + 1 }) })
	assertContextPanic(t, "zero UI.Edit", func() { (UI{}).Edit(st, func(m *struct{ N int }) { m.N++ }) })
	assertContextPanic(t, "zero UI.Post", func() { (UI{}).Post(func(UI) {}) })
	assertContextPanic(t, "zero Build.Effect", func() { (Build{}).Effect(func(Read) Cleanup { return nil }) })
	assertContextPanic(t, "zero Build.Watch", func() { (Build{}).Watch(s, func(UI, int) Cleanup { return nil }) })
	assertContextPanic(t, "zero Build.OnCleanup", func() { (Build{}).OnCleanup(func() {}) })
	assertContextPanic(t, "zero Build.Port", func() { _ = (Build{}).Port() })
	assertContextPanic(t, "zero Build.Store", func() { _ = (Build{}).Store(0) })

	// Captured/expired Build, Read, and UI tokens must panic after their turn ends.
	var escapedBuild Build
	var escapedRead Read
	var escapedUI UI

	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			escapedBuild = b
			b.Effect(func(r Read) Cleanup {
				escapedRead = r
				_ = r.Get(s)
				return nil
			})
			b.Watch(s, func(u UI, _ int) Cleanup {
				escapedUI = u
				return nil
			})
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	assertContextPanic(t, "expired Build.OnCleanup", func() { escapedBuild.OnCleanup(func() {}) })
	assertContextPanic(t, "expired Read.Get", func() { _ = escapedRead.Get(s) })
	assertContextPanic(t, "expired Read.Env", func() { _ = escapedRead.Env() })
	assertContextPanic(t, "expired UI.Peek", func() { _ = escapedUI.Peek(s) })
	assertContextPanic(t, "expired UI.Set", func() { escapedUI.Set(s, 99) })
	assertContextPanic(t, "expired UI.Edit", func() { escapedUI.Edit(st, func(m *struct{ N int }) { m.N = 9 }) })
}

func TestBuildWatchUntrackedCleanupAndPortLifetime(t *testing.T) {
	t.Parallel()

	show := State(true)
	tracked := State(1)
	untracked := State(10)
	var watchCalls, cleanups int
	var gotPort Port
	var portRan int

	p := ProbeBuilder(func() Widget {
		return If(show, func() Widget {
			return Component(func(b Build) Widget {
				gotPort = b.Port()
				b.Watch(tracked, func(u UI, v int) Cleanup {
					watchCalls++
					// Reading untracked via u.Peek must NOT subscribe this Watch.
					_ = u.Peek(untracked)
					return func() { cleanups++ }
				})
				return sized(10, 10)
			})
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	if watchCalls != 1 || cleanups != 0 {
		t.Fatalf("initial watchCalls=%d cleanups=%d, want 1 and 0", watchCalls, cleanups)
	}

	// Changing untracked must not re-run Watch.
	reactive.Set(untracked, 20)
	p.Frame()
	if watchCalls != 1 || cleanups != 0 {
		t.Fatalf("after untracked change: watchCalls=%d cleanups=%d, want 1 and 0", watchCalls, cleanups)
	}

	// Changing tracked cleans up previous run and invokes Watch again.
	reactive.Set(tracked, 2)
	p.Frame()
	if watchCalls != 2 || cleanups != 1 {
		t.Fatalf("after tracked change: watchCalls=%d cleanups=%d, want 2 and 1", watchCalls, cleanups)
	}

	// Port.Post succeeds while mounted and runs UIAction helpers.
	if ok := gotPort.Post(func(u UI) {
		portRan++
		SetTo(tracked, 3)(u)
	}); !ok {
		t.Fatal("Port.Post returned false while mounted")
	}
	p.Frame()
	if portRan != 1 || reactive.Peek(tracked) != 3 || watchCalls != 3 || cleanups != 2 {
		t.Fatalf("after Port.Post: portRan=%d tracked=%d watchCalls=%d cleanups=%d", portRan, reactive.Peek(tracked), watchCalls, cleanups)
	}

	// Unmounting runs final Watch cleanup and makes mount Port reject posts.
	reactive.Set(show, false)
	p.Frame()
	if cleanups != 3 {
		t.Fatalf("after unmount cleanups=%d, want 3", cleanups)
	}
	if ok := gotPort.Post(func(UI) { portRan++ }); ok {
		t.Fatal("Port.Post returned true after mount unmounted")
	}
	p.Frame()
	if portRan != 1 {
		t.Fatalf("unmounted Port callback ran: portRan=%d, want 1", portRan)
	}
}

func TestUIActionHelpersAndStoreValueEdit(t *testing.T) {
	t.Parallel()

	type counterModel struct {
		Count int
	}
	n := State(1)
	flag := State(false)
	st := NewStore(counterModel{Count: 5})
	sel := Select(st, func(m *counterModel) int { return m.Count })

	p := NewProbe(sized(10, 10), Sz(20, 20))
	defer p.Close()
	p.Frame()

	ok := p.Port().Post(func(u UI) {
		SetTo(n, 10)(u)
		AddBy(n, 5)(u)
		ToggleOn(flag)(u)
		StoreAction(st, func(m *counterModel) { m.Count += 7 })(u)
	})
	if !ok {
		t.Fatal("Probe.Port().Post returned false")
	}
	p.Frame()

	if reactive.Peek(n) != 15 || !reactive.Peek(flag) || reactive.Peek(sel) != 12 || st.Model().Count != 12 {
		t.Fatalf("got n=%d flag=%v sel=%d model=%d; want 15, true, 12, 12", reactive.Peek(n), reactive.Peek(flag), reactive.Peek(sel), st.Model().Count)
	}
}

func TestAsyncCancelsOnUnmountAndSuppressesDone(t *testing.T) {
	t.Parallel()

	show := State(true)
	started := make(chan struct{})
	cancelled := make(chan struct{})
	var doneCalls atomic.Int32

	p := ProbeBuilder(func() Widget {
		return If(show, func() Widget {
			return Component(func(b Build) Widget {
				b.Watch(State(0), func(u UI, _ int) Cleanup {
					return u.Async("job", func(ctx context.Context, _ string) (string, error) {
						close(started)
						<-ctx.Done()
						close(cancelled)
						return "late", ctx.Err()
					}, func(UI, string, error) {
						doneCalls.Add(1)
					})
				})
				return sized(10, 10)
			})
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	<-started
	reactive.Set(show, false)
	p.Frame()

	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("UI.Async context was not cancelled on unmount")
	}
	p.Frame()
	if doneCalls.Load() != 0 {
		t.Fatalf("doneCalls=%d after unmount cancellation, want 0", doneCalls.Load())
	}
}

func TestComponentAsyncCancelsOnCleanupAndOwnerDispose(t *testing.T) {
	t.Parallel()

	show := State(true)
	started := make(chan struct{})
	cancelled := make(chan struct{})
	var doneCalls atomic.Int32

	p := ProbeBuilder(func() Widget {
		return If(show, func() Widget {
			return Component(func(Build) Widget {
				RunAction(func(u UI) {
					u.Async(0, func(ctx context.Context, _ int) (int, error) {
						close(started)
						<-ctx.Done()
						close(cancelled)
						return 1, ctx.Err()
					}, func(UI, int, error) { doneCalls.Add(1) })
				})
				return sized(10, 10)
			})
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	<-started
	reactive.Set(show, false)
	p.Frame()

	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("UI.Async context was not cancelled on owner unmount")
	}
	p.Frame()
	if doneCalls.Load() != 0 {
		t.Fatalf("doneCalls=%d after owner unmount, want 0", doneCalls.Load())
	}
}

func TestNewLiftComparabilityAndEnvSubtreeIsolation(t *testing.T) {
	t.Parallel()

	prefixKey := NewEnvKey[string]("lift-prefix")
	eval := NewLift(func(r Read, suffix string) string {
		prefix, _ := r.Env().Get(prefixKey)
		return prefix + ":" + suffix
	})

	a := eval.Bind("item")
	b := eval.Bind("item")
	c := eval.Bind("other")
	if a != b || a == c {
		t.Fatalf("Lifted equality failed: a==b is %v, a==c is %v", a == b, a == c)
	}

	// Zero-value Lifted must panic on read and fail ValidateFormatArgs.
	var zeroLifted Lifted[string, string]
	assertContextPanic(t, "zero Lifted.Get", func() { _ = reactive.Get(zeroLifted) })
	assertContextPanic(t, "Sprintf zero Lifted", func() { _ = Sprintf("%s", zeroLifted) })

	// Reading the exact same Lifted source under two sibling Provide subtrees
	// via FormatEnv resolves each subtree's Env without cross-contamination.
	var gotLeft, gotRight string
	probeWidget := func(dst *string) Widget {
		return FromFuncs(func(c Constraints, env Env) Size {
			*dst = FormatEnv(env, "[%s]", []any{a})
			return Sz(10, 10)
		}, func(*Canvas, Rect) {})
	}
	p := NewProbe(column(
		Provide(prefixKey, "EN", probeWidget(&gotLeft)),
		Provide(prefixKey, "KO", probeWidget(&gotRight)),
	), Sz(40, 40))
	defer p.Close()
	p.Frame()

	if gotLeft != "[EN:item]" || gotRight != "[KO:item]" {
		t.Fatalf("subtree FormatEnv got (%q, %q), want ([EN:item], [KO:item])", gotLeft, gotRight)
	}
}

func TestRemountAndTweenFloat64AndSprintfValidation(t *testing.T) {
	t.Parallel()

	// Remount panics on nil key.
	assertContextPanic(t, "Remount nil key", func() {
		_ = Remount[int](nil, func(Build, int) Widget { return Empty() })
	})

	// Tween(0, d) infers float64 cleanly without truncating intermediate values.
	var tw *TweenValue[float64] = Tween(0, time.Second).Easing(EaseLinear)
	reactive.Set(tw, 1.0)
	t0 := time.Unix(0, 0)
	tw.resolveWorld().anims.step(t0)
	tw.resolveWorld().anims.step(t0.Add(500 * time.Millisecond))
	if got := reactive.Peek(tw); got != 0.5 {
		t.Fatalf("Tween(0, 1s) at 500ms = %v, want 0.5", got)
	}
	tw.Jump(0)

	// Sprintf rejects invalid args at construction time.
	var nilState *StateValue[int]
	st := NewStore(struct{}{})
	assertContextPanic(t, "Sprintf typed-nil State", func() { _ = Sprintf("%d", nilState) })
	assertContextPanic(t, "Sprintf Widget", func() { _ = Sprintf("%v", Empty()) })
	assertContextPanic(t, "Sprintf Store", func() { _ = Sprintf("%v", st) })
	assertContextPanic(t, "Sprintf Build", func() { _ = Sprintf("%v", Build{}) })
	assertContextPanic(t, "Sprintf Read", func() { _ = Sprintf("%v", Read{}) })
	assertContextPanic(t, "Sprintf UI", func() { _ = Sprintf("%v", UI{}) })
	assertContextPanic(t, "Sprintf Port", func() { _ = Sprintf("%v", Port{}) })
}

func TestRemountRebuildsOnKeyChange(t *testing.T) {
	t.Parallel()

	key := State("a")
	var mounted []string
	var cleaned []string

	p := ProbeBuilder(func() Widget {
		return Remount(key, func(b Build, k string) Widget {
			mounted = append(mounted, k)
			b.OnCleanup(func() { cleaned = append(cleaned, k) })
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	reactive.Set(key, "b")
	p.Frame()
	p.Close()

	if len(mounted) != 2 || mounted[0] != "a" || mounted[1] != "b" {
		t.Fatalf("mounted = %v, want [a b]", mounted)
	}
	if len(cleaned) != 2 || cleaned[0] != "a" || cleaned[1] != "b" {
		t.Fatalf("cleaned = %v, want [a b]", cleaned)
	}
}

func TestBuildWatchUIPostUIAsyncPreserveSubtreeEnv(t *testing.T) {
	t.Parallel()
	// BUG-11: Build.Watch, UI.Post, and UI.Async must preserve the subtree Env.
	tagKey := NewEnvKey[string]("subtree-tag")
	envTag := Derived(func(r Read) string {
		v, _ := r.Env().Get(tagKey)
		return v
	})
	trigger := State(0)
	var watchSaw, postSaw, asyncSaw string
	asyncDone := make(chan struct{}, 1)

	p := ProbeBuilder(func() Widget {
		return Provide(tagKey, "sub-dark", Component(func(b Build) Widget {
			b.Watch(trigger, func(u UI, v int) Cleanup {
				watchSaw = u.Peek(envTag)
				if v == 1 {
					u.Post(func(u2 UI) {
						postSaw = u2.Peek(envTag)
					})
					u.Async(v, func(_ context.Context, n int) (int, error) {
						return n, nil
					}, func(u3 UI, _ int, _ error) {
						asyncSaw = u3.Peek(envTag)
						asyncDone <- struct{}{}
					})
				}
				return nil
			})
			return sized(10, 10)
		}))
	}, Sz(40, 40))
	defer p.Close()

	p.Frame()
	if watchSaw != "sub-dark" {
		t.Fatalf("Build.Watch UI.Peek(envTag) = %q, want sub-dark", watchSaw)
	}
	reactive.Set(trigger, 1)
	p.Frame() // runs Watch, schedules Post & Async
	p.Frame() // drains UI.Post
	if postSaw != "sub-dark" {
		t.Fatalf("UI.Post UI.Peek(envTag) = %q, want sub-dark", postSaw)
	}
	deadline := time.Now().Add(2 * time.Second)
	for asyncSaw == "" && time.Now().Before(deadline) {
		p.Frame()
		select {
		case <-asyncDone:
		case <-time.After(time.Millisecond):
		}
	}
	if asyncSaw != "sub-dark" {
		t.Fatalf("UI.Async UI.Peek(envTag) = %q, want sub-dark", asyncSaw)
	}
}

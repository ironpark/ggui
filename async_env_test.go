package ggui

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestPortPostConcurrentUnmountRace(t *testing.T) {
	t.Parallel()

	for round := 0; round < 10; round++ {
		show := State(true)
		var port Port
		var mounted atomic.Bool
		var postUnmountCalls atomic.Int32

		p := ProbeBuilder(func() Widget {
			return If(show, func() Widget {
				return Component(func(b Build) Widget {
					port = b.Port()
					mounted.Store(true)
					b.OnCleanup(func() { mounted.Store(false) })
					return sized(10, 10)
				})
			})
		}, Sz(20, 20))
		p.Frame()

		// Each worker posts one burst a frame, into the frame as it runs. Posting
		// without a limit, workers that outpace the frames grow each frame's
		// batch over the last one's until the test takes minutes and gigabytes.
		const burst = 256
		var frame atomic.Int64
		var stop atomic.Bool
		var wg sync.WaitGroup
		for g := 0; g < 6; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for seen := int64(0); !stop.Load(); {
					now := frame.Load()
					if now == seen {
						runtime.Gosched()
						continue
					}
					seen = now
					for range burst {
						port.Post(func(UI) {
							if !mounted.Load() {
								postUnmountCalls.Add(1)
							}
						})
					}
				}
			}()
		}
		step := func() {
			frame.Add(1)
			p.Frame()
		}

		// Pump a few frames, then unmount concurrently while workers hammer port.Post.
		for i := 0; i < 5; i++ {
			step()
		}
		reactive.Set(show, false)
		step()
		step()

		// Also close the probe while workers are still posting.
		frame.Add(1)
		p.Close()
		stop.Store(true)
		wg.Wait()

		if n := postUnmountCalls.Load(); n != 0 {
			t.Fatalf("round %d: %d Port.Post callbacks executed after unmount", round, n)
		}
	}
}

func TestUIAsyncBoundedCleanupsAndContextCancel(t *testing.T) {
	t.Parallel()

	var owner *reactive.Computation
	var port Port

	p := ProbeBuilder(func() Widget {
		return Component(func(b Build) Widget {
			owner = reactive.CurrentOwner()
			port = b.Port()
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	if owner == nil {
		t.Fatal("expected mounted Component owner")
	}

	const total = 200
	for i := 0; i < total; i++ {
		doneCh := make(chan struct{}, 1)
		var workCtx context.Context
		ok := port.Post(func(u UI) {
			u.Async(i, func(ctx context.Context, n int) (int, error) {
				workCtx = ctx
				return n + 1, nil
			}, func(_ UI, out int, err error) {
				if err != nil || out != i+1 {
					t.Errorf("iter %d: got (%d, %v), want (%d, nil)", i, out, err, i+1)
				}
				doneCh <- struct{}{}
			})
		})
		if !ok {
			t.Fatalf("iter %d: port.Post returned false", i)
		}
		deadline := time.Now().Add(2 * time.Second)
		completed := false
		for !completed {
			p.Frame()
			select {
			case <-doneCh:
				completed = true
			default:
				if time.Now().After(deadline) {
					t.Fatalf("iter %d: UI.Async did not complete in time", i)
				}
				time.Sleep(time.Millisecond)
			}
		}
		if workCtx == nil || workCtx.Err() != context.Canceled {
			t.Fatalf("iter %d: workCtx.Err() = %v, want context.Canceled after completion", i, workCtx.Err())
		}
		if cnt := owner.CleanupCount(); cnt > 2 {
			t.Fatalf("iter %d: owner.CleanupCount() = %d, want <= 2", i, cnt)
		}
	}

	if cnt := owner.CleanupCount(); cnt > 2 {
		t.Fatalf("after %d sequential UI.Async calls, owner.CleanupCount() = %d, want <= 2", total, cnt)
	}

	// Verify manual cancellation immediately unregisters cleanup ticket and cancels context.
	started := make(chan struct{})
	var manualCtx context.Context
	var cancelAsync Cleanup
	port.Post(func(u UI) {
		cancelAsync = u.Async(0, func(ctx context.Context, _ int) (int, error) {
			manualCtx = ctx
			close(started)
			<-ctx.Done()
			return 0, ctx.Err()
		}, func(UI, int, error) {
			t.Error("cancelled UI.Async delivered done callback")
		})
	})
	p.Frame()
	<-started
	cancelAsync()
	if manualCtx.Err() != context.Canceled {
		t.Fatalf("after manual cancel, ctx.Err() = %v, want context.Canceled", manualCtx.Err())
	}
	if cnt := owner.CleanupCount(); cnt > 1 {
		t.Fatalf("after manual cancel, owner.CleanupCount() = %d, want <= 1", cnt)
	}
}

func TestRepeatedAsyncBoundedCleanups(t *testing.T) {
	t.Parallel()

	var owner *reactive.Computation
	var runNext func(int, chan<- struct{})

	p := ProbeBuilder(func() Widget {
		return Component(func(Build) Widget {
			owner = reactive.CurrentOwner()
			runNext = func(i int, doneCh chan<- struct{}) {
				reactive.WithOwner(owner, func() {
					RunAction(func(u UI) {
						u.Async(i, func(ctx context.Context, i int) (int, error) {
							return i * 2, nil
						}, func(_ UI, v int, err error) {
							if err != nil || v != i*2 {
								t.Errorf("iter %d: got (%d, %v)", i, v, err)
							}
							doneCh <- struct{}{}
						})
					})
				})
			}
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	for i := 0; i < 100; i++ {
		doneCh := make(chan struct{}, 1)
		p.Post(func() { runNext(i, doneCh) })
		deadline := time.Now().Add(2 * time.Second)
		for {
			p.Frame()
			select {
			case <-doneCh:
				goto next
			default:
				if time.Now().After(deadline) {
					t.Fatalf("iter %d: Async did not complete", i)
				}
				time.Sleep(time.Millisecond)
			}
		}
	next:
		if cnt := owner.CleanupCount(); cnt > 2 {
			t.Fatalf("iter %d: owner.CleanupCount() = %d, want <= 2", i, cnt)
		}
	}
}

func TestBuildEffectAndWatchSubtreeEnv(t *testing.T) {
	t.Parallel()

	valKey := NewEnvKey[int]("effect-value")
	liftedVal := NewLift(func(r Read, _ struct{}) int {
		v, _ := r.Env().Get(valKey)
		return v
	}).Bind(struct{}{})

	t.Run("static Provide(key, 42)", func(t *testing.T) {
		var effectGot, watchGot int
		p := ProbeBuilder(func() Widget {
			return Provide(valKey, 42, Component(func(b Build) Widget {
				b.Effect(func(r Read) Cleanup {
					effectGot, _ = r.Env().Get(valKey)
					return nil
				})
				b.Watch(liftedVal, func(_ UI, v int) Cleanup {
					watchGot = v
					return nil
				})
				return sized(10, 10)
			}))
		}, Sz(20, 20))
		defer p.Close()
		p.Frame()

		if effectGot != 42 || watchGot != 42 {
			t.Fatalf("got effect=%d watch=%d, want 42 and 42", effectGot, watchGot)
		}
	})

	t.Run("dynamic WithEnv updates Effect and Watch without spurious runs", func(t *testing.T) {
		envSig := State(42)
		unrelatedSig := State(1)
		var effectVals, watchVals []int
		unrelatedEffectRuns := 0
		unrelatedWatchRuns := 0

		p := ProbeBuilder(func() Widget {
			return WithEnv(func(e Env) Env {
				return e.With(valKey, reactive.Get(envSig))
			}, Component(func(b Build) Widget {
				b.Effect(func(r Read) Cleanup {
					v, _ := r.Env().Get(valKey)
					effectVals = append(effectVals, v)
					return nil
				})
				b.Watch(liftedVal, func(_ UI, v int) Cleanup {
					watchVals = append(watchVals, v)
					return nil
				})
				// These never call r.Env(), so Env changes must NOT re-run them.
				b.Effect(func(r Read) Cleanup {
					_ = r.Get(unrelatedSig)
					unrelatedEffectRuns++
					return nil
				})
				b.Watch(unrelatedSig, func(_ UI, _ int) Cleanup {
					unrelatedWatchRuns++
					return nil
				})
				return sized(10, 10)
			}))
		}, Sz(20, 20))
		defer p.Close()

		p.Frame()
		if len(effectVals) != 1 || effectVals[0] != 42 {
			t.Fatalf("initial effectVals = %v, want [42]", effectVals)
		}
		if len(watchVals) != 1 || watchVals[0] != 42 {
			t.Fatalf("initial watchVals = %v, want [42]", watchVals)
		}

		reactive.Set(envSig, 99)
		p.Frame()
		if len(effectVals) != 2 || effectVals[1] != 99 {
			t.Fatalf("after envSig=99 effectVals = %v, want [42 99]", effectVals)
		}
		if len(watchVals) != 2 || watchVals[1] != 99 {
			t.Fatalf("after envSig=99 watchVals = %v, want [42 99]", watchVals)
		}
		if unrelatedEffectRuns != 1 || unrelatedWatchRuns != 1 {
			t.Fatalf("unrelated callbacks spuriously re-ran on Env change: effect=%d watch=%d", unrelatedEffectRuns, unrelatedWatchRuns)
		}

		reactive.Set(envSig, 123)
		p.Frame()
		if len(effectVals) != 3 || effectVals[2] != 123 {
			t.Fatalf("after envSig=123 effectVals = %v, want [42 99 123]", effectVals)
		}
		if len(watchVals) != 3 || watchVals[2] != 123 {
			t.Fatalf("after envSig=123 watchVals = %v, want [42 99 123]", watchVals)
		}
	})
}

func TestDerivedEnvSubtreeIsolation(t *testing.T) {
	t.Parallel()

	k := NewEnvKey[int]("derived-value")
	bonus := State(0)
	rightSig := State(2)

	// ONE Derived reading r.Env() and a signal, shared across sibling subtrees.
	d := Derived(func(r Read) int {
		v, _ := r.Env().Get(k)
		return v + r.Get(bonus)
	})
	// Nested Derived reading d via r.Get(d).
	nested := Derived(func(r Read) int {
		return r.Get(d) * 10
	})

	// Non-env Derived must stay on single-memo fast path across sibling subtrees.
	nonEnvRuns := 0
	n := State(5)
	nonEnv := Derived(func(r Read) int {
		nonEnvRuns++
		return r.Get(n) * 3
	})

	var (
		layoutLeft, layoutRight int
		formatLeft, formatRight string
		watchLeft, watchRight   int
		effectLeft, effectRight int
		nestedLeft, nestedRight int
		nonEnvLeft, nonEnvRight int
	)

	layoutReader := func(dst, nonEnvDst *int, fmtDst *string) Widget {
		return FromFuncs(func(c Constraints, env Env) Size {
			*dst = reactive.Get(d)
			*nonEnvDst = reactive.Get(nonEnv)
			*fmtDst = FormatEnv(env, "v=%d", []any{d})
			return Sz(10, 10)
		}, func(*Canvas, Rect) {})
	}

	p := ProbeBuilder(func() Widget {
		return column(
			Provide(k, 1, column(
				layoutReader(&layoutLeft, &nonEnvLeft, &formatLeft),
				Component(func(b Build) Widget {
					b.Watch(d, func(_ UI, v int) Cleanup { watchLeft = v; return nil })
					b.Effect(func(r Read) Cleanup {
						effectLeft = r.Get(d)
						nestedLeft = r.Get(nested)
						return nil
					})
					return sized(10, 10)
				}),
			)),
			WithEnv(func(e Env) Env {
				return e.With(k, reactive.Get(rightSig))
			}, column(
				layoutReader(&layoutRight, &nonEnvRight, &formatRight),
				Component(func(b Build) Widget {
					b.Watch(d, func(_ UI, v int) Cleanup { watchRight = v; return nil })
					b.Effect(func(r Read) Cleanup {
						effectRight = r.Get(d)
						nestedRight = r.Get(nested)
						return nil
					})
					return sized(10, 10)
				}),
			)),
		)
	}, Sz(40, 80))
	defer p.Close()

	p.Frame()
	if layoutLeft != 1 || layoutRight != 2 {
		t.Fatalf("layout got (%d, %d), want (1, 2)", layoutLeft, layoutRight)
	}
	if formatLeft != "v=1" || formatRight != "v=2" {
		t.Fatalf("FormatEnv got (%q, %q), want (v=1, v=2)", formatLeft, formatRight)
	}
	if watchLeft != 1 || watchRight != 2 {
		t.Fatalf("Watch got (%d, %d), want (1, 2)", watchLeft, watchRight)
	}
	if effectLeft != 1 || effectRight != 2 {
		t.Fatalf("Effect got (%d, %d), want (1, 2)", effectLeft, effectRight)
	}
	if nestedLeft != 10 || nestedRight != 20 {
		t.Fatalf("nested Derived got (%d, %d), want (10, 20)", nestedLeft, nestedRight)
	}
	if nonEnvLeft != 15 || nonEnvRight != 15 || nonEnvRuns != 1 {
		t.Fatalf("non-env Derived got (%d, %d) runs=%d, want (15, 15) runs=1", nonEnvLeft, nonEnvRight, nonEnvRuns)
	}

	// Dynamic Provide update: 2 -> 3 on right subtree only!
	reactive.Set(rightSig, 3)
	p.Frame()
	if layoutLeft != 1 || layoutRight != 3 {
		t.Fatalf("after rightSig=3 layout got (%d, %d), want (1, 3)", layoutLeft, layoutRight)
	}
	if formatLeft != "v=1" || formatRight != "v=3" {
		t.Fatalf("after rightSig=3 FormatEnv got (%q, %q), want (v=1, v=3)", formatLeft, formatRight)
	}
	if watchLeft != 1 || watchRight != 3 {
		t.Fatalf("after rightSig=3 Watch got (%d, %d), want (1, 3)", watchLeft, watchRight)
	}
	if effectLeft != 1 || effectRight != 3 {
		t.Fatalf("after rightSig=3 Effect got (%d, %d), want (1, 3)", effectLeft, effectRight)
	}
	if nestedLeft != 10 || nestedRight != 30 {
		t.Fatalf("after rightSig=3 nested got (%d, %d), want (10, 30)", nestedLeft, nestedRight)
	}

	// Upstream signal update affects both subtrees independently with their own Env!
	reactive.Set(bonus, 100)
	p.Frame()
	if layoutLeft != 101 || layoutRight != 103 {
		t.Fatalf("after bonus=100 layout got (%d, %d), want (101, 103)", layoutLeft, layoutRight)
	}
	if watchLeft != 101 || watchRight != 103 {
		t.Fatalf("after bonus=100 Watch got (%d, %d), want (101, 103)", watchLeft, watchRight)
	}
	if effectLeft != 101 || effectRight != 103 {
		t.Fatalf("after bonus=100 Effect got (%d, %d), want (101, 103)", effectLeft, effectRight)
	}
	if nestedLeft != 1010 || nestedRight != 1030 {
		t.Fatalf("after bonus=100 nested got (%d, %d), want (1010, 1030)", nestedLeft, nestedRight)
	}
}

func TestUIPresentAppPortWithZeroOpenWindows(t *testing.T) {
	t.Parallel()

	ov := NewOverlay(OverlaySpec{
		Layer: LayerModal,
		Build: func(func()) Widget { return sized(20, 20) },
	})

	// App.Port().Post when 0 windows are open must return the zero handle, not panic.
	a := New(Config{Title: "tray-app"}, func() Widget { return sized(10, 10) })
	defer a.Close()
	a.MainWindow().start()
	a.MainWindow().Close()

	ran := false
	h := OverlayHandle{entry: &overlayEntry{}}
	if !a.Port().Post(func(u UI) {
		ran = true
		h = u.Present(ov)
		if h.Update(u, ov) {
			t.Error("Update on the zero handle reported true")
		}
	}) {
		t.Fatal("App.Port().Post returned false while app alive with 0 open windows")
	}
	a.runAppPosted()
	if !ran {
		t.Fatal("App.Port().Post callback did not run")
	}
	if h != (OverlayHandle{}) || h.Active() {
		t.Fatal("UI.Present with 0 open windows returned a live handle")
	}
	// Idempotent no-op dismiss must not panic.
	h.Dismiss()
	h.Dismiss()

	// UI with neither a loop nor an app/probe post function MUST still panic.
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		withUI(nil, nil, func(u UI) {
			_ = u.Present(ov)
		})
	}()
	if !panicked {
		t.Fatal("UI.Present with nil post and no active loop did not panic")
	}
}

func TestAwaitPaintUsesCanvasPaint(t *testing.T) {
	t.Parallel()

	res := State(AsyncState[string]{RequestID: 1, Status: Ready, Value: "loaded"})
	painted := false
	p := ProbeBuilder(func() Widget {
		return Await(res).Then(func(v Readable[string]) Widget {
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Constrain(Sz(20, 20)) },
				func(dst *Canvas, r Rect) {
					painted = true
					dst.Node(r, SemanticsNode{Role: RoleDialog, Name: reactive.Get(v)}, func(*Canvas) {})
				},
			)
		})
	}, Sz(40, 40))
	defer p.Close()
	p.Frame()

	if !painted {
		t.Fatal("AwaitWidget did not paint its ready branch")
	}
	if _, ok := p.FindSemantics(RoleDialog, "loaded"); !ok {
		t.Fatal("AwaitWidget ready branch semantics not found")
	}
}

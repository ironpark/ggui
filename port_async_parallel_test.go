package ggui_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type portModel struct {
	generation, count int
	visible           bool
}

type portMount struct {
	port       ggui.Port
	generation int
	cleaned    bool // UI only
}

type portHarness struct {
	ui      sync.Mutex
	turns   chan func()
	stopped chan struct{}
	current atomic.Pointer[portMount]

	// Only the UI goroutine touches the probe and its state.
	p                *ggui.Probe
	visible          *ggui.StateValue[bool]
	key, count       *ggui.StateValue[int]
	mounts, cleanups int
}

func newPortHarness() *portHarness {
	h := &portHarness{turns: make(chan func()), stopped: make(chan struct{})}
	go func() {
		defer close(h.stopped)
		for turn := range h.turns {
			turn()
		}
	}()
	h.turn(func() {
		h.visible, h.key, h.count = ggui.State(true), ggui.State(1), ggui.State(0)
		root := ggui.If(h.visible, func() ggui.Widget {
			return ggui.Remount(h.key, func(b ggui.Build, key int) ggui.Widget {
				h.mounts++
				mount := &portMount{port: b.Port(), generation: key}
				h.current.Store(mount)
				b.OnCleanup(func() {
					if mount.cleaned {
						panic("duplicate mount cleanup")
					}
					mount.cleaned = true
					h.cleanups++
				})
				return widget.EmptyBox().Size(5, 5)
			})
		})
		h.p = ggui.NewProbe(root, ggui.Sz(10, 10))
		h.p.Frame()
	})
	return h
}

// Keep the running loop's goroutine-local scope on one goroutine through Close.
// Propagate UI panics back to the invoking Homun worker.
func (h *portHarness) turn(fn func()) {
	h.ui.Lock()
	defer h.ui.Unlock()
	result := make(chan any)
	h.turns <- func() {
		defer func() { result <- recover() }()
		fn()
	}
	if err := <-result; err != nil {
		panic(err)
	}
}

func (h *portHarness) close() {
	defer func() { close(h.turns); <-h.stopped }()
	h.turn(h.p.Close)
}

// portPost is what one post saw from the caller's side. Its step decides
// whether that is a legal outcome of the model; a post whose owner retired
// between enqueue and drain is indeterminate, and the final counter decides
// whether it took effect.
type portPost struct {
	generation int
	accepted   bool
	runs       int
	retired    bool
}

func (r portPost) IsIndeterminate() bool { return r.accepted && r.runs == 0 && r.retired }

func (h *portHarness) post(struct{}) portPost {
	// Never take the UI lock while acquiring the port or enqueueing work.
	mount := h.current.Load()
	r := portPost{generation: mount.generation}
	r.accepted = mount.port.Post(func(u ggui.UI) {
		if mount.cleaned {
			panic("post ran after cleanup")
		}
		r.runs++
		u.Update(h.count, func(n int) int { return n + 1 })
	})
	h.turn(func() { h.p.Frame(); r.retired = mount.cleaned })
	return r
}

func stepPost(m *portModel, _ struct{}, r portPost) error {
	switch {
	case r.IsIndeterminate():
	case !r.accepted && r.runs == 0 && r.retired && (m.generation > r.generation || m.generation == r.generation && !m.visible):
		// Rejected by an owner the model has already retired.
		return nil
	case !r.accepted || r.runs != 1:
		return fmt.Errorf("invalid post on generation %d", r.generation)
	}
	if !m.visible || m.generation != r.generation {
		return fmt.Errorf("increment on inactive generation %d", r.generation)
	}
	m.count++
	return nil
}

// setMounted shows a fresh generation, or hides the current one, and
// returns the key the UI holds afterwards.
func (h *portHarness) setMounted(visible bool) int {
	var key int
	h.turn(func() {
		if visible {
			h.p.Update(h.key, func(k int) int { return k + 1 })
		}
		h.p.Set(h.visible, visible)
		h.p.Frame()
		key = h.p.Read(h.key)
	})
	return key
}

func stepMounted(visible bool) func(*portModel, struct{}, int) error {
	return func(m *portModel, _ struct{}, key int) error {
		m.visible = visible
		if visible {
			m.generation++
		}
		if key != m.generation {
			return fmt.Errorf("key=%d want %d", key, m.generation)
		}
		return nil
	}
}

func (h *portHarness) snapshot() func(portModel) error {
	var got portModel
	var mounts, before, after, scopes, live int
	h.turn(func() {
		h.p.Frame()
		got = portModel{generation: h.p.Read(h.key), visible: h.p.Read(h.visible), count: h.p.Read(h.count)}
		mounts, before = h.mounts, h.cleanups
		h.p.Close()
		after, scopes, live = h.cleanups, reactive.ActiveScopeCount(), h.p.LiveComputations()
	})
	return func(m portModel) error {
		wantBefore := m.generation
		if m.visible {
			wantBefore--
		}
		if got != m || mounts != m.generation || before != wantBefore || after != mounts || scopes != 0 || live != 0 {
			return fmt.Errorf("got %+v want %+v, mounts=%d cleanups=%d -> %d scopes=%d live=%d", got, m, mounts, before, after, scopes, live)
		}
		return nil
	}
}

func TestPortPostAndUnmountLinearizability(t *testing.T) {
	// ActiveScopeCount is process-wide. Other tests can retain a world on
	// their goroutine, so isolate this test when the suite starts us above zero.
	if n := reactive.ActiveScopeCount(); n != 0 {
		const isolated = "GGUI_PORT_TEST_ISOLATED"
		if os.Getenv(isolated) == "1" {
			t.Fatalf("fresh process started with %d active scopes", n)
		}
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestPortPostAndUnmountLinearizability$")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated port test: %v\n%s", err, out)
		}
		return
	}
	none := gen.Const(struct{}{})
	cfg := stateful.ParallelConfig[*portHarness, portModel]{
		Config: stateful.Config[*portHarness, portModel]{
			NewModel: func() portModel { return portModel{generation: 1, visible: true} },
			NewSUT:   newPortHarness,
			CloseSUT: (*portHarness).close,
			Actions: []stateful.ActionSpec[*portHarness, portModel]{
				stateful.StaticRule("post", 4, none, (*portHarness).post, stepPost),
				stateful.StaticRule("remount", 2, none, func(h *portHarness, _ struct{}) int { return h.setMounted(true) }, stepMounted(true)),
				stateful.StaticRule("unmount", 1, none, func(h *portHarness, _ struct{}) int { return h.setMounted(false) }, stepMounted(false)),
			},
		},
		Workers:          3,
		MaxPrefixSteps:   2,
		MaxParallelSteps: 4,
		ParallelRetries:  4,
		CloneModel:       func(m portModel) portModel { return m },
		EqualModel:       func(a, b portModel) bool { return a == b },
		HashModel: func(m portModel) uint64 {
			hash := uint64(m.generation)<<32 | uint64(m.count)<<1
			if m.visible {
				hash++
			}
			return hash
		},
		FinalSnapshot: (*portHarness).snapshot,
	}
	stateful.RunParallel(t, cfg, homun.WithChecks(20))
}

// Each case runs in a bubble of its own, so the shrinker and Homun's own
// clock stay outside virtual time, a case that leaves a goroutine blocked is
// reported and shrunk as a deadlock, and one case's timers never reach into
// the next.
func TestDebounceAndAsyncVirtualTimePBT(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		homun.SyncTest(t, func(t *homun.T) {
			const window = 100 * time.Millisecond
			gap := time.Duration(t.Draw("gap ms", gen.IntRange(1, 99))) * time.Millisecond
			burst := t.Draw("burst", gen.IntRange(2, 6))
			show, query := ggui.State(true), ggui.State(0)
			var delayed *ggui.DebouncedValue[int]
			var cancelled atomic.Int32
			var results []int
			root := ggui.If(show, func() ggui.Widget {
				return ggui.Component(func(b ggui.Build) ggui.Widget {
					delayed = ggui.Debounced(query, window)
					b.Watch(query, func(u ggui.UI, n int) ggui.Cleanup {
						if n == 0 {
							return nil
						}
						return u.Async(n, func(ctx context.Context, v int) (int, error) {
							select {
							case <-ctx.Done():
								cancelled.Add(1)
								return 0, ctx.Err()
							case <-time.After(window):
								return v, nil
							}
						}, func(_ ggui.UI, v int, err error) {
							if err != nil {
								panic(err)
							}
							results = append(results, v)
						})
					})
					return widget.EmptyBox().Size(5, 5)
				})
			})
			p := ggui.NewProbe(root, ggui.Sz(10, 10))
			defer p.AssertCleanClose(t.TB())
			p.Frame()
			advance := func(d time.Duration) {
				<-time.After(d)
				synctest.Wait()
				p.Frame()
			}
			for i := 1; i <= burst; i++ {
				p.Set(query, i)
				p.Frame()
				synctest.Wait()
				if i < burst {
					advance(gap)
				}
			}
			advance(window - time.Nanosecond)
			if p.Read(delayed) != 0 || !delayed.Pending() || len(results) != 0 || int(cancelled.Load()) != burst-1 {
				t.Fatalf("before deadline: value=%d pending=%v results=%v cancelled=%d", p.Read(delayed), delayed.Pending(), results, cancelled.Load())
			}
			advance(time.Nanosecond)
			if p.Read(delayed) != burst || delayed.Pending() || len(results) != 1 || results[0] != burst {
				t.Fatalf("at deadline: value=%d pending=%v results=%v", p.Read(delayed), delayed.Pending(), results)
			}
			p.Set(query, burst+1)
			p.Frame()
			synctest.Wait()
			advance(gap)
			p.Set(show, false)
			p.Frame()
			synctest.Wait()
			advance(window)
			if delayed.Pending() || p.Read(delayed) != burst || len(results) != 1 || int(cancelled.Load()) != burst {
				t.Fatalf("after unmount: pending=%v value=%d results=%v cancelled=%d", delayed.Pending(), p.Read(delayed), results, cancelled.Load())
			}
		})
	}, homun.WithChecks(20))
}

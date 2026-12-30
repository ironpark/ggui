package ggui

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
	"github.com/ironpark/homun/stateful"
)

type loopAuthBlocker struct {
	started chan struct{}
	release chan error
	exited  atomic.Int32
	ignore  bool // when true, waits strictly for release even after ctx cancels
}

func newLoopAuthBlocker(cap int, ignore bool) *loopAuthBlocker {
	return &loopAuthBlocker{
		started: make(chan struct{}, cap),
		release: make(chan error, cap),
		ignore:  ignore,
	}
}

func (b *loopAuthBlocker) CanAuthenticate() bool { return true }

func (b *loopAuthBlocker) Authenticate(ctx context.Context, _ string) error {
	defer b.exited.Add(1)
	b.started <- struct{}{}
	if b.ignore {
		return <-b.release
	}
	select {
	case err := <-b.release:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

type recordedPost struct {
	sender int
	seq    int
}

// TestLoopAuthPostCloseSchedHomun exercises concurrent Port.Post, frameLoop.tryPost,
// App.tryPostApp, RunAction, UI.Post, announce/takeAnnouncements, and owner disposal
// racing with frameLoop.close()/Probe.Close() under sched.Run with PCTDepth=2 and
// Goodlock lock-order detection enabled.
func TestLoopAuthPostCloseSchedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		nSenders := t.Draw("senders", gen.IntRange(2, 4))
		mMsgs := t.Draw("msgs_per_sender", gen.IntRange(2, 4))
		closeAfterFrames := t.Draw("close_after_frames", gen.IntRange(0, 3))
		unmountAt := t.Draw("unmount_at", gen.IntRange(-1, 2))
		useAppPost := t.Draw("use_app_post", gen.Bool())
		useWake := t.Draw("use_wake", gen.Bool())
		useUIAction := t.Draw("use_ui_action", gen.Bool())

		t.CoverBool("use_app_post", 10, 10, useAppPost)
		t.CoverBool("use_wake", 10, 10, useWake)
		t.CoverBool("unmount_before_close", 10, 10, unmountAt >= 0)
		t.CoverOneOf("close_after_frames", 5, fmt.Sprintf("f%d", closeAfterFrames), "f0", "f1", "f2", "f3")

		var failure error
		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        5000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(_ context.Context) {
			app := New(Config{}, func() Widget { return sized(10, 10) })
			defer app.Close()

			visible := State(true)
			var port Port
			p := ProbeBuilder(func() Widget {
				return If(visible, func() Widget {
					return Component(func(b Build) Widget {
						port = b.Port()
						return sized(10, 10)
					})
				})
			}, Sz(20, 20))
			defer p.Close()

			var wakes atomic.Int64
			if useWake {
				p.wake = func() { wakes.Add(1) }
			}
			p.Frame() // materialize component and port before workers start

			var recMu sched.Mutex
			var seen []recordedPost
			var appSeen []recordedPost
			var acceptedPerSender = make([]int, nSenders)
			var acceptedAppPerSender = make([]int, nSenders)
			var rejectedAfterOpen = make([]bool, nSenders)
			var closedDone atomic.Bool
			var errList []error
			recordErr := func(id string, err error) {
				recMu.Lock()
				errList = append(errList, homun.WithFailureID(id, err))
				recMu.Unlock()
			}

			var wg sched.WaitGroup
			for s := range nSenders {
				wg.Add(1)
				sched.Go(func() {
					defer wg.Done()
					sawPortReject := false
					sawLoopReject := false
					sawAppReject := false
					for seq := range mMsgs {
						sched.Point()
						if seq%2 == 0 {
							ok := port.Post(func(u UI) {
								if closedDone.Load() {
									recordErr("loop_auth:post_ran_after_close", fmt.Errorf("port post (%d,%d) ran after close", s, seq))
									return
								}
								recMu.Lock()
								seen = append(seen, recordedPost{sender: s, seq: seq})
								recMu.Unlock()
								if useUIAction {
									u.Post(func(_ UI) {
										// Follow-up post must not break FIFO of outer callbacks or panic after close.
									})
								}
							})
							if sawPortReject && ok {
								recordErr("loop_auth:accept_after_reject", fmt.Errorf("sender %d port accepted (%d) after rejecting", s, seq))
							}
							if ok {
								recMu.Lock()
								acceptedPerSender[s]++
								recMu.Unlock()
							} else {
								sawPortReject = true
								recMu.Lock()
								rejectedAfterOpen[s] = true
								recMu.Unlock()
							}
						} else if useAppPost {
							ok := app.tryPostApp(func() {
								recMu.Lock()
								appSeen = append(appSeen, recordedPost{sender: s, seq: seq})
								recMu.Unlock()
							})
							if sawAppReject && ok {
								recordErr("loop_auth:app_accept_after_reject", fmt.Errorf("sender %d app accepted (%d) after rejecting", s, seq))
							}
							if ok {
								recMu.Lock()
								acceptedAppPerSender[s]++
								recMu.Unlock()
							} else {
								sawAppReject = true
							}
						} else {
							ok := p.tryPost(func() {
								if closedDone.Load() {
									recordErr("loop_auth:post_ran_after_close", fmt.Errorf("loop post (%d,%d) ran after close", s, seq))
									return
								}
								recMu.Lock()
								seen = append(seen, recordedPost{sender: s, seq: seq})
								recMu.Unlock()
							})
							if sawLoopReject && ok {
								recordErr("loop_auth:accept_after_reject", fmt.Errorf("sender %d loop accepted (%d) after rejecting", s, seq))
							}
							if ok {
								recMu.Lock()
								acceptedPerSender[s]++
								recMu.Unlock()
							} else {
								sawLoopReject = true
							}
						}
						p.announce(Announcement{Text: fmt.Sprintf("msg-%d-%d", s, seq)})
					}
				})
			}

			// Keep all Probe frames, State writes, RunAction, and Close on this single UI goroutine
			// so -tags ggui_debug thread assertions hold just as in production.
			for f := range closeAfterFrames + 1 {
				sched.Point()
				if unmountAt == f {
					p.Set(visible, false)
				}
				p.Frame()
				app.runAppPosted()
				_ = p.takeAnnouncements()
				if useUIAction && !p.closed {
					RunAction(func(u UI) {
						u.Post(func(_ UI) {})
					})
				}
			}
			sched.Point()
			p.Close()
			closedDone.Store(true)
			if p.hasPosted() {
				recordErr("loop_auth:posted_after_close", errors.New("frameLoop.hasPosted() true after Close"))
			}
			if got := p.takeAnnouncements(); len(got) != 0 {
				recordErr("loop_auth:notices_after_close", fmt.Errorf("takeAnnouncements()=%d after Close", len(got)))
			}
			if p.tryPost(func() {
				recordErr("loop_auth:post_ran_after_close", errors.New("post accepted after Close ran"))
			}) {
				recordErr("loop_auth:accept_after_close", errors.New("tryPost returned true after Close"))
			}
			if port.Post(func(_ UI) {
				recordErr("loop_auth:post_ran_after_close", errors.New("port post accepted after Close ran"))
			}) {
				recordErr("loop_auth:accept_after_close", errors.New("Port.Post returned true after Close"))
			}
			app.runAppPosted()
			app.Close()
			if app.tryPostApp(func() {
				recordErr("loop_auth:app_accept_after_close", errors.New("app post accepted after Close ran"))
			}) {
				recordErr("loop_auth:app_accept_after_close", errors.New("app.tryPostApp returned true after Close"))
			}

			wg.Wait()

			if len(errList) > 0 {
				failure = errList[0]
				return
			}

			// Verify strict FIFO order and uniqueness per sender for both frameLoop and App posts.
			checkFIFO := func(label string, list []recordedPost) error {
				last := make(map[int]int)
				for _, rp := range list {
					if prev, ok := last[rp.sender]; ok && rp.seq <= prev {
						return homun.WithFailureID("loop_auth:fifo_violation", fmt.Errorf("%s sender %d saw seq %d after %d", label, rp.sender, rp.seq, prev))
					}
					last[rp.sender] = rp.seq
				}
				return nil
			}
			if err := checkFIFO("loop", seen); err != nil {
				failure = err
				return
			}
			if err := checkFIFO("app", appSeen); err != nil {
				failure = err
				return
			}
			totalAccepted := 0
			for _, n := range acceptedPerSender {
				totalAccepted += n
			}
			if len(seen) > totalAccepted {
				failure = homun.WithFailureID("loop_auth:duplicate_post", fmt.Errorf("executed %d > accepted %d", len(seen), totalAccepted))
				return
			}
			if useWake && totalAccepted > 0 && wakes.Load() == 0 {
				failure = homun.WithFailureID("loop_auth:lost_wakeup", errors.New("accepted posts > 0 but wake never called"))
				return
			}
		})
		if failure != nil {
			t.Fatal(failure)
		}
	}, homun.WithWorkers(1), homun.WithChecks(25))
}

// TestLoopAuthStartCloseReentryHomun checks frameLoop.start() when setup/build
// closes the loop re-entrantly, and checks frameLoop.tryPost(nil) safety.
func TestLoopAuthStartCloseReentryHomun(t *testing.T) {
	homun.Check(t, checkLoopAuthStartCloseReentry, homun.WithWorkers(1), homun.WithChecks(15))
}

func checkLoopAuthStartCloseReentry(t *homun.T) {
	mode := t.Draw("mode", gen.IntRange(0, 2))
	t.CoverOneOf("mode", 5, fmt.Sprintf("m%d", mode), "m0", "m1", "m2")

	switch mode {
	case 0, 1:
		var p *Probe
		cleanups := 0
		p = ProbeBuilder(func() Widget {
			w := Component(func(b Build) Widget {
				b.OnCleanup(func() { cleanups++ })
				if mode == 1 {
					p.Close()
				}
				return sized(10, 10)
			})
			return w
		}, Sz(10, 10))
		if mode == 0 {
			p.Setup(func() {
				p.Close()
			})
		}
		p.Frame()
		if !p.closed || p.root != nil || p.dispose != nil {
			t.Fatal(homun.WithFailureID("loop_auth:start_close_leak",
				fmt.Errorf("mode=%d closed=%v rootNil=%v disposeNil=%v", mode, p.closed, p.root == nil, p.dispose == nil)))
		}
		if mode == 1 && cleanups != 1 {
			t.Fatal(homun.WithFailureID("loop_auth:start_close_cleanup",
				fmt.Errorf("mode=%d cleanups=%d, want 1", mode, cleanups)))
		}
	case 2:
		p := NewProbe(sized(10, 10), Sz(10, 10))
		defer p.Close()
		p.Frame()
		accepted := p.tryPost(nil)
		var panicVal any
		func() {
			defer func() { panicVal = recover() }()
			p.Frame()
		}()
		if accepted || panicVal != nil {
			t.Fatal(homun.WithFailureID("loop_auth:nil_post_panic",
				fmt.Errorf("tryPost(nil) accepted=%v framePanic=%v", accepted, panicVal)))
		}
	}
}

type loopAsyncModel struct {
	closed     bool
	appClosed  bool
	unmounted  bool
	nextID     int
	inFlight   int
	pendingApp int
	sentLoop   int
	ranLoop    int
}

type loopAsyncSUT struct {
	uiMu      sync.Mutex
	turns     chan func()
	stopped   chan struct{}
	app       *App
	p         *Probe
	visible   *StateValue[bool]
	port      atomic.Pointer[Port]
	closed    atomic.Bool
	appClosed atomic.Bool

	mu         sync.Mutex
	seq        atomic.Int64
	loopRuns   []int64
	loopAccept map[int64]bool
	appAccept  map[int64]bool
	appRuns    []int64
	asyncStops []Cleanup
	asyncWG    sync.WaitGroup
	asyncDone  atomic.Int64
	asyncStart atomic.Int64
}

func newLoopAsyncSUT() *loopAsyncSUT {
	s := &loopAsyncSUT{
		turns:      make(chan func()),
		stopped:    make(chan struct{}),
		loopAccept: make(map[int64]bool),
		appAccept:  make(map[int64]bool),
	}
	go func() {
		defer close(s.stopped)
		for fn := range s.turns {
			fn()
		}
	}()
	s.turn(func() {
		s.app = New(Config{}, func() Widget { return sized(10, 10) })
		s.visible = State(true)
		var captured Port
		s.p = ProbeBuilder(func() Widget {
			return If(s.visible, func() Widget {
				return Component(func(b Build) Widget {
					captured = b.Port()
					return sized(10, 10)
				})
			})
		}, Sz(20, 20))
		s.p.Frame()
		s.port.Store(&captured)
	})
	return s
}

func (s *loopAsyncSUT) turn(fn func()) {
	s.uiMu.Lock()
	defer s.uiMu.Unlock()
	done := make(chan any)
	s.turns <- func() {
		defer func() { done <- recover() }()
		fn()
	}
	if r := <-done; r != nil {
		panic(r)
	}
}

func (s *loopAsyncSUT) close() {
	s.mu.Lock()
	stops := slices.Clone(s.asyncStops)
	s.asyncStops = nil
	s.mu.Unlock()
	for _, stop := range stops {
		stop()
	}
	s.turn(func() {
		s.closed.Store(true)
		s.appClosed.Store(true)
		s.p.Close()
		s.app.Close()
	})
	s.asyncWG.Wait()
	close(s.turns)
	<-s.stopped
}

// TestLoopAuthPortAppAsyncParallelHomun runs stateful.RunParallel across
// concurrent Port.Post, App.tryPostApp, RunAction, UI.Async, cancel, Frame,
// unmount, and Close on real goroutines under -race.
func TestLoopAuthPortAppAsyncParallelHomun(t *testing.T) {
	hashModel := func(m loopAsyncModel) uint64 {
		h := stateful.NewModelHasher()
		h.WriteBool(m.closed)
		h.WriteBool(m.appClosed)
		h.WriteBool(m.unmounted)
		h.WriteInt(m.nextID)
		h.WriteInt(m.inFlight)
		h.WriteInt(m.pendingApp)
		h.WriteInt(m.sentLoop)
		h.WriteInt(m.ranLoop)
		return h.Sum64()
	}

	type postRes struct {
		id       int64
		accepted bool
	}

	stateful.RunParallel(t, stateful.ParallelConfig[*loopAsyncSUT, loopAsyncModel]{
		Config: stateful.Config[*loopAsyncSUT, loopAsyncModel]{
			NewModel: func() loopAsyncModel { return loopAsyncModel{} },
			NewSUT:   newLoopAsyncSUT,
			CloseSUT: (*loopAsyncSUT).close,
			Actions: []stateful.ActionSpec[*loopAsyncSUT, loopAsyncModel]{
				stateful.NoArgRule("port_post", 4,
					func(s *loopAsyncSUT) postRes {
						id := s.seq.Add(1)
						pt := s.port.Load()
						ok := pt.Post(func(_ UI) {
							s.mu.Lock()
							s.loopRuns = append(s.loopRuns, id)
							s.mu.Unlock()
						})
						if ok {
							s.mu.Lock()
							s.loopAccept[id] = true
							s.mu.Unlock()
						}
						return postRes{id: id, accepted: ok}
					},
					func(m *loopAsyncModel, r postRes) error {
						if (m.closed || m.unmounted) && r.accepted {
							return homun.WithFailureID("loop_auth:parallel_port_accept_closed", errors.New("port accepted after close/unmount"))
						}
						if r.accepted {
							m.sentLoop++
						}
						return nil
					},
				),
				stateful.NoArgRule("app_post", 3,
					func(s *loopAsyncSUT) postRes {
						id := s.seq.Add(1)
						ok := s.app.tryPostApp(func() {
							s.mu.Lock()
							s.appRuns = append(s.appRuns, id)
							s.mu.Unlock()
						})
						if ok {
							s.mu.Lock()
							s.appAccept[id] = true
							s.mu.Unlock()
						}
						return postRes{id: id, accepted: ok}
					},
					func(m *loopAsyncModel, r postRes) error {
						if m.appClosed && r.accepted {
							return homun.WithFailureID("loop_auth:parallel_app_accept_closed", errors.New("app accepted after close"))
						}
						if r.accepted {
							m.pendingApp++
						}
						return nil
					},
				),
				stateful.NoArgRule("async_start", 2,
					func(s *loopAsyncSUT) bool {
						started := false
						var stop Cleanup
						s.turn(func() {
							if s.closed.Load() || s.p.closed {
								return
							}
							RunAction(func(u UI) {
								started = true
								s.asyncStart.Add(1)
								s.asyncWG.Add(1)
								var doneOnce atomic.Int32
								stop = u.Async(struct{}{}, func(ctx context.Context, _ struct{}) (int, error) {
									defer s.asyncWG.Done()
									select {
									case <-ctx.Done():
										return 0, ctx.Err()
									case <-time.After(time.Millisecond):
										return 1, nil
									}
								}, func(_ UI, _ int, _ error) {
									if doneOnce.Add(1) > 1 {
										panic("UI.Async done ran more than once")
									}
									s.asyncDone.Add(1)
								})
							})
						})
						if started && stop != nil {
							s.mu.Lock()
							s.asyncStops = append(s.asyncStops, stop)
							s.mu.Unlock()
						}
						return started
					},
					func(m *loopAsyncModel, started bool) error {
						if started {
							m.inFlight++
						}
						return nil
					},
				),
				stateful.NoArgRule("async_cancel_one", 2,
					func(s *loopAsyncSUT) bool {
						s.mu.Lock()
						if len(s.asyncStops) == 0 {
							s.mu.Unlock()
							return false
						}
						stop := s.asyncStops[0]
						s.asyncStops = s.asyncStops[1:]
						s.mu.Unlock()
						stop()
						return true
					},
					func(_ *loopAsyncModel, _ bool) error { return nil },
				),
				stateful.NoArgRule("frame", 3,
					func(s *loopAsyncSUT) bool {
						s.turn(func() {
							if !s.p.closed {
								s.p.Frame()
							}
							if !s.app.Closed() {
								s.app.runAppPosted()
							}
						})
						return true
					},
					func(m *loopAsyncModel, _ bool) error {
						if !m.closed {
							m.pendingApp = 0
						}
						return nil
					},
				),
				stateful.NoArgRule("unmount", 2,
					func(s *loopAsyncSUT) bool {
						s.turn(func() {
							if !s.p.closed {
								s.p.Set(s.visible, false)
								s.p.Frame()
							}
						})
						return true
					},
					func(m *loopAsyncModel, _ bool) error {
						m.unmounted = true
						return nil
					},
				),
			},
		},
		Workers:          3,
		MaxPrefixSteps:   2,
		MaxParallelSteps: 4,
		ParallelRetries:  3,
		AttemptTimeout:   2 * time.Second,
		CloneModel:       func(m loopAsyncModel) loopAsyncModel { return m },
		EqualModel:       func(a, b loopAsyncModel) bool { return a == b },
		HashModel:        hashModel,
		FinalSnapshot: func(s *loopAsyncSUT) func(loopAsyncModel) error {
			// Verify no duplicate executions and all async workers terminate cleanly on close.
			s.turn(func() {
				if !s.p.closed {
					s.p.Frame()
				}
				if !s.app.Closed() {
					s.app.runAppPosted()
				}
			})
			s.mu.Lock()
			loopRuns := slices.Clone(s.loopRuns)
			appRuns := slices.Clone(s.appRuns)
			loopAccept := make(map[int64]bool, len(s.loopAccept))
			for k, v := range s.loopAccept {
				loopAccept[k] = v
			}
			appAccept := make(map[int64]bool, len(s.appAccept))
			for k, v := range s.appAccept {
				appAccept[k] = v
			}
			s.mu.Unlock()
			doneCnt := s.asyncDone.Load()
			startCnt := s.asyncStart.Load()
			return func(_ loopAsyncModel) error {
				seenLoop := make(map[int64]bool, len(loopRuns))
				for _, id := range loopRuns {
					if seenLoop[id] {
						return homun.WithFailureID("loop_auth:parallel_dup_loop", fmt.Errorf("duplicate loop run id=%d", id))
					}
					if !loopAccept[id] {
						return homun.WithFailureID("loop_auth:parallel_phantom_loop", fmt.Errorf("unaccepted loop run id=%d", id))
					}
					seenLoop[id] = true
				}
				seenApp := make(map[int64]bool, len(appRuns))
				for _, id := range appRuns {
					if seenApp[id] {
						return homun.WithFailureID("loop_auth:parallel_dup_app", fmt.Errorf("duplicate app run id=%d", id))
					}
					if !appAccept[id] {
						return homun.WithFailureID("loop_auth:parallel_phantom_app", fmt.Errorf("unaccepted app run id=%d", id))
					}
					seenApp[id] = true
				}
				if doneCnt > startCnt {
					return homun.WithFailureID("loop_auth:parallel_async_overdeliver", fmt.Errorf("done=%d > started=%d", doneCnt, startCnt))
				}
				return nil
			}
		},
	}, homun.WithWorkers(1), homun.WithChecks(15))
}

// TestLoopAuthAsyncLifecycleSyncHomun verifies UI.Async cancellation, disposal,
// close suppression, cleanup ticket reclamation, and zero leaked goroutines inside
// homun.SyncTest.
func TestLoopAuthAsyncLifecycleSyncHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		homun.SyncTest(t, func(t *homun.T) {
			action := t.Draw("action", gen.IntRange(0, 5))
			workDelayMs := t.Draw("work_delay_ms", gen.IntRange(1, 20))
			nilDone := t.Draw("nil_done", gen.Bool())
			ignoreCancel := t.Draw("ignore_cancel", gen.Bool())

			t.CoverOneOf("action", 2, fmt.Sprintf("a%d", action), "a0", "a1", "a2", "a3", "a4", "a5")
			t.CoverBool("ignore_cancel", 10, 10, ignoreCancel)

			visible := State(true)
			var stop Cleanup
			var doneCalls atomic.Int32
			var workExited atomic.Int32
			var release = make(chan struct{})

			var savedPort Port
			var capturedCleanups func() int
			p := ProbeBuilder(func() Widget {
				return If(visible, func() Widget {
					return Component(func(b Build) Widget {
						savedPort = b.Port()
						capturedCleanups = func() int { return b.owner.CleanupCount() }
						return sized(10, 10)
					})
				})
			}, Sz(20, 20))
			defer p.Close()
			p.Frame()

			baseCleanups := capturedCleanups()
			startAsync := func() {
				savedPort.Post(func(u UI) {
					var doneFn func(UI, int, error)
					if !nilDone {
						doneFn = func(_ UI, _ int, _ error) {
							doneCalls.Add(1)
						}
					}
					stop = u.Async(42, func(ctx context.Context, v int) (int, error) {
						defer workExited.Add(1)
						if ignoreCancel {
							<-release
							return v, nil
						}
						select {
						case <-ctx.Done():
							return 0, ctx.Err()
						case <-time.After(time.Duration(workDelayMs) * time.Millisecond):
							return v, nil
						}
					}, doneFn)
				})
				p.Frame()
			}

			switch action {
			case 0: // normal completion
				startAsync()
				homun.Advance(time.Duration(workDelayMs) * time.Millisecond)
				if ignoreCancel {
					close(release)
					homun.Settle()
				}
				p.Frame()
				want := int32(1)
				if nilDone {
					want = 0
				}
				if doneCalls.Load() != want {
					t.Fatal(homun.WithFailureID("loop_auth:async_missing_done", fmt.Errorf("doneCalls=%d want %d", doneCalls.Load(), want)))
				}
				if capturedCleanups() != baseCleanups {
					t.Fatal(homun.WithFailureID("loop_auth:async_cleanup_leak", fmt.Errorf("cleanups=%d base=%d", capturedCleanups(), baseCleanups)))
				}
			case 1: // stop before work finishes
				startAsync()
				stop()
				if ignoreCancel {
					close(release)
				}
				homun.Advance(time.Duration(workDelayMs) * time.Millisecond)
				p.Frame()
				if doneCalls.Load() != 0 {
					t.Fatal(homun.WithFailureID("loop_auth:async_done_after_cancel", fmt.Errorf("doneCalls=%d want 0", doneCalls.Load())))
				}
				if capturedCleanups() != baseCleanups {
					t.Fatal(homun.WithFailureID("loop_auth:async_cleanup_leak", fmt.Errorf("cleanups=%d base=%d", capturedCleanups(), baseCleanups)))
				}
			case 2: // stop after work finishes but before frame drains post
				startAsync()
				if ignoreCancel {
					close(release)
					homun.Settle()
				} else {
					homun.Advance(time.Duration(workDelayMs) * time.Millisecond)
				}
				stop()
				p.Frame()
				if doneCalls.Load() != 0 {
					t.Fatal(homun.WithFailureID("loop_auth:async_done_after_late_cancel", fmt.Errorf("doneCalls=%d want 0", doneCalls.Load())))
				}
			case 3: // owner unmount before/after completion (without running queued post first)
				startAsync()
				if ignoreCancel {
					close(release)
					homun.Settle()
				}
				p.Set(visible, false)
				p.Flush() // unmount owner without draining runPosted yet
				homun.Advance(time.Duration(workDelayMs) * time.Millisecond)
				p.Frame()
				if doneCalls.Load() != 0 {
					t.Fatal(homun.WithFailureID("loop_auth:async_done_after_unmount", fmt.Errorf("doneCalls=%d want 0", doneCalls.Load())))
				}
			case 4: // Probe.Close while async in flight
				startAsync()
				if ignoreCancel {
					close(release)
					homun.Settle()
				}
				p.Close()
				homun.Advance(time.Duration(workDelayMs) * time.Millisecond)
				if doneCalls.Load() != 0 {
					t.Fatal(homun.WithFailureID("loop_auth:async_done_after_close", fmt.Errorf("doneCalls=%d want 0", doneCalls.Load())))
				}
			case 5: // Async invoked after owner unmount triggered during same callback
				var ran atomic.Bool
				savedPort.Post(func(u UI) {
					p.Set(visible, false)
					stop = u.Async(1, func(ctx context.Context, v int) (int, error) {
						ran.Store(true)
						if ignoreCancel {
							<-release
						}
						return v, nil
					}, func(_ UI, _ int, _ error) {
						doneCalls.Add(1)
					})
				})
				p.Frame()
				if ignoreCancel {
					close(release)
				}
				homun.Advance(time.Duration(workDelayMs) * time.Millisecond)
				p.Frame()
				if doneCalls.Load() != 0 {
					t.Fatal(homun.WithFailureID("loop_auth:async_done_after_self_unmount", fmt.Errorf("doneCalls=%d want 0", doneCalls.Load())))
				}
			}
			homun.Settle()
			if workExited.Load() > 1 {
				t.Fatal(homun.WithFailureID("loop_auth:async_double_work", fmt.Errorf("workExited=%d", workExited.Load())))
			}
		})
	}, homun.WithWorkers(1), homun.WithChecks(30))
}

// TestLoopAuthWindowSchedHomun stresses auth.go under sched.Run with PCTDepth=2
// and Goodlock lock-order detection: concurrent Window.Authenticate, caller ctx
// cancellation, Window/App.SetAuthenticator, releaseWindowAuth / sec.Close()
// while App keeps surviving main window, and app.Close() cleanup.
func TestLoopAuthWindowSchedHomun(t *testing.T) {
	homun.Check(t, checkLoopAuthWindowSched, homun.WithWorkers(1), homun.WithChecks(30))
}

func checkLoopAuthWindowSched(t *homun.T) {
	nCalls := t.Draw("auth_calls", gen.IntRange(1, 3))
	cancelIdx := t.Draw("cancel_idx", gen.IntRange(-1, nCalls-1))
	closeSec := t.Draw("close_sec", gen.Bool())
	swapAuth := t.Draw("swap_auth", gen.Bool())
	nilDone := t.Draw("nil_done", gen.Bool())
	earlyRelease := t.Draw("early_release", gen.Bool())

	t.CoverBool("close_sec", 10, 10, closeSec)
	t.CoverBool("swap_auth", 10, 10, swapAuth)
	t.CoverBool("cancel_midflight", 10, 10, cancelIdx >= 0)
	t.CoverBool("early_release", 10, 10, earlyRelease)

	var failure error
	sched.Run(t, sched.Config{
		PCTDepth:        2,
		MaxSteps:        5000,
		DetectLockOrder: true,
		FailOnLockOrder: true,
	}, func(_ context.Context) {
		app := New(Config{}, func() Widget { return sized(10, 10) })
		defer app.Close()
		sec, err := app.OpenWindow(Config{}, func() Widget { return sized(10, 10) })
		if err != nil {
			failure = err
			return
		}

		blocker := newLoopAuthBlocker(nCalls+2, false)
		stub := &platform.StubAuthenticator{Available: true}
		app.SetAuthenticator(stub)
		sec.SetAuthenticator(blocker)

		var recMu sched.Mutex
		doneCounts := make([]int, nCalls)
		doneErrs := make([]error, nCalls)
		var errList []error
		recordErr := func(id string, err error) {
			recMu.Lock()
			errList = append(errList, homun.WithFailureID(id, err))
			recMu.Unlock()
		}

		ctxs := make([]context.Context, nCalls)
		cancels := make([]context.CancelFunc, nCalls)
		for i := range nCalls {
			ctxs[i], cancels[i] = context.WithCancel(context.Background())
			defer cancels[i]()
		}

		var wg sched.WaitGroup
		for i := range nCalls {
			wg.Add(1)
			sched.Go(func() {
				defer wg.Done()
				sched.Point()
				var done func(error)
				if !nilDone || i != 0 {
					done = func(err error) {
						recMu.Lock()
						doneCounts[i]++
						doneErrs[i] = err
						recMu.Unlock()
					}
				}
				sec.Authenticate(ctxs[i], fmt.Sprintf("req-%d", i), done)
				if i == cancelIdx {
					sched.Point()
					cancels[i]()
				}
			})
		}

		if swapAuth {
			wg.Add(1)
			sched.Go(func() {
				defer wg.Done()
				sched.Point()
				_ = sec.Authenticator()
				sec.SetAuthenticator(nil)
				sched.Point()
				app.SetAuthenticator(nil)
				app.SetAuthenticator(stub)
				sec.SetAuthenticator(blocker)
			})
		}

		wg.Add(1)
		sched.Go(func() {
			defer wg.Done()
			sched.Point()
			if earlyRelease {
				releaseWindowAuth(sec)
				sched.Point()
			}
			if closeSec {
				sec.Close()
			}
			// Unblock any calls that are still waiting on blocker.release.
			for range nCalls + 2 {
				select {
				case blocker.release <- nil:
				default:
				}
			}
		})

		wg.Wait()

		// Wait for all in-flight auth worker goroutines to exit and drain deliveries.
		// Use sched.Yield() (never synctest.Wait(), which sched.Run owns).
		allExpectedDone := func() bool {
			recMu.Lock()
			defer recMu.Unlock()
			for i := range nCalls {
				if nilDone && i == 0 {
					continue
				}
				if doneCounts[i] < 1 {
					return false
				}
			}
			return true
		}
		waitAuthIdle := func(expectAll bool) {
			for range 64 {
				if !sec.Closed() {
					sec.runPosted()
				}
				app.runAppPosted()
				sec.authMu.Lock()
				st := sec.auth
				busy := st != nil && len(st.cancels) > 0
				sec.authMu.Unlock()
				if !busy && (!expectAll || allExpectedDone()) {
					return
				}
				sched.Yield()
			}
		}
		waitAuthIdle(closeSec)

		if closeSec && !sec.Closed() {
			sec.Close()
			waitAuthIdle(true)
		}

		if len(errList) > 0 {
			failure = errList[0]
			return
		}

		// Verify invariants: at-most-once always, and when sec closed while app stayed open,
		// every non-nil done callback MUST have been delivered exactly once.
		recMu.Lock()
		for i := range nCalls {
			if nilDone && i == 0 {
				if doneCounts[i] != 0 {
					failure = homun.WithFailureID("loop_auth:nil_done_ran", fmt.Errorf("call %d ran with nil done", i))
					break
				}
				continue
			}
			if doneCounts[i] > 1 {
				failure = homun.WithFailureID("loop_auth:window_done_twice", fmt.Errorf("call %d doneCount=%d", i, doneCounts[i]))
				break
			}
			if closeSec && doneCounts[i] != 1 {
				failure = homun.WithFailureID("loop_auth:window_done_lost", fmt.Errorf("call %d lost on sec.Close (doneCount=%d err=%v)", i, doneCounts[i], doneErrs[i]))
				break
			}
		}
		recMu.Unlock()
		if failure != nil {
			return
		}

		// After closing sec, sec.auth must be clean and immune to late SetAuthenticator/Authenticate.
		if !sec.Closed() {
			sec.Close()
		}
		waitAuthIdle(false)
		sec.SetAuthenticator(stub)
		sec.authMu.Lock()
		leakedSec := sec.auth != nil
		sec.authMu.Unlock()
		if leakedSec {
			failure = homun.WithFailureID("loop_auth:window_auth_leak", errors.New("sec.auth retained closed window"))
			return
		}

		app.Close()
		app.SetAuthenticator(stub)
		app.authMu.Lock()
		leakedApp := app.auth != nil
		app.authMu.Unlock()
		if leakedApp {
			failure = homun.WithFailureID("loop_auth:app_auth_leak", errors.New("app.auth retained closed app"))
			return
		}
		_ = recordErr
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// TestLoopAuthWindowReleaseGapSyncHomun deterministically triggers the window
// close / releaseWindowAuth gaps and App.SetAuthenticator vs App.Close cleanup.
func TestLoopAuthWindowReleaseGapSyncHomun(t *testing.T) {
	homun.Check(t, checkLoopAuthWindowReleaseGap, homun.WithWorkers(1), homun.WithChecks(20))
}

func checkLoopAuthWindowReleaseGap(t *homun.T) {
	mode := t.Draw("mode", gen.IntRange(0, 3))
	t.CoverOneOf("mode", 5, fmt.Sprintf("m%d", mode), "m0", "m1", "m2", "m3")

	homun.SyncTest(t, func(t *homun.T) {
		app := New(Config{}, func() Widget { return sized(10, 10) })
		defer app.Close()
		sec, err := app.OpenWindow(Config{}, func() Widget { return sized(10, 10) })
		if err != nil {
			t.Fatal(err)
		}

		switch mode {
		case 0: // releaseWindowAuth runs while Authenticate is blocked -> childCtx cancels -> app receives Canceled
			blocker := newLoopAuthBlocker(1, false)
			sec.SetAuthenticator(blocker)
			var calls atomic.Int32
			var gotErr error
			sec.Authenticate(context.Background(), "gap-0", func(err error) {
				calls.Add(1)
				gotErr = err
			})
			<-blocker.started
			releaseWindowAuth(sec)
			homun.Settle()
			sec.Close()
			app.runAppPosted()
			if calls.Load() != 1 || !errors.Is(gotErr, context.Canceled) {
				t.Fatal(homun.WithFailureID("loop_auth:release_gap_cancel",
					fmt.Errorf("calls=%d err=%v, want 1 & context.Canceled", calls.Load(), gotErr)))
			}
		case 1: // releaseWindowAuth runs first, then late Authenticate must not leak windowAuths or drop done
			releaseWindowAuth(sec)
			var calls atomic.Int32
			var gotErr error
			sec.Authenticate(context.Background(), "gap-1", func(err error) {
				calls.Add(1)
				gotErr = err
			})
			sec.authMu.Lock()
			leaked := sec.auth != nil
			sec.authMu.Unlock()
			if leaked {
				t.Fatal(homun.WithFailureID("loop_auth:post_release_leak", errors.New("sec.auth leaked after releaseWindowAuth")))
			}
			app.runAppPosted()
			if calls.Load() != 1 || !errors.Is(gotErr, context.Canceled) {
				t.Fatal(homun.WithFailureID("loop_auth:post_release_done",
					fmt.Errorf("calls=%d err=%v, want 1 & context.Canceled", calls.Load(), gotErr)))
			}
		case 2: // Authenticate completes and queues on sec.posted, then sec.Close runs before sec drains -> must still deliver to surviving app!
			blocker := newLoopAuthBlocker(1, false)
			sec.SetAuthenticator(blocker)
			var calls atomic.Int32
			var gotErr error
			sec.Authenticate(context.Background(), "gap-2", func(err error) {
				calls.Add(1)
				gotErr = err
			})
			<-blocker.started
			blocker.release <- nil
			homun.Settle()
			// sec.Close runs before sec drains sec.posted; app stays open!
			sec.Close()
			app.runAppPosted()
			if calls.Load() != 1 || gotErr != nil {
				t.Fatal(homun.WithFailureID("loop_auth:queued_done_dropped_on_close",
					fmt.Errorf("calls=%d err=%v, want 1 & nil", calls.Load(), gotErr)))
			}
		case 3: // App.SetAuthenticator racing with App.Close must never leave appAuths[app] behind
			stub := &platform.StubAuthenticator{Available: true}
			done := make(chan struct{})
			go func() {
				defer close(done)
				app.SetAuthenticator(stub)
			}()
			app.Close()
			<-done
			app.authMu.Lock()
			leaked := app.auth != nil
			app.authMu.Unlock()
			if leaked {
				t.Fatal(homun.WithFailureID("loop_auth:app_auth_leak_on_close", errors.New("app.auth retained closed app")))
			}
		}
		homun.Settle()
	})
}

// TestLoopAuthProbeAuthCancelSyncHomun verifies Probe.Authenticate cancels its
// derived context on Probe.Close (no leaked goroutines!), rejects late calls
// cleanly, delivers at-most-once on UI thread, and keeps probeAuths consistent.
func TestLoopAuthProbeAuthCancelSyncHomun(t *testing.T) {
	homun.Check(t, checkLoopAuthProbeAuthCancel, homun.WithWorkers(1), homun.WithChecks(20))
}

func checkLoopAuthProbeAuthCancel(t *homun.T) {
	nCalls := t.Draw("n_calls", gen.IntRange(1, 3))
	cancelCaller := t.Draw("cancel_caller", gen.Bool())
	closeBeforeRelease := t.Draw("close_before_release", gen.Bool())
	callAfterClose := t.Draw("call_after_close", gen.Bool())
	swapAuth := t.Draw("swap_auth", gen.Bool())

	t.CoverBool("cancel_caller", 10, 10, cancelCaller)
	t.CoverBool("close_before_release", 10, 10, closeBeforeRelease)
	t.CoverBool("call_after_close", 10, 10, callAfterClose)

	homun.SyncTest(t, func(t *homun.T) {
		p := NewProbe(sized(10, 10), Sz(10, 10))
		blocker := newLoopAuthBlocker(nCalls+1, false)
		p.SetAuthenticator(blocker)
		p.Frame()

		ctxs := make([]context.Context, nCalls)
		cancels := make([]context.CancelFunc, nCalls)
		doneCounts := make([]atomic.Int32, nCalls)
		var onUI atomic.Bool
		onUI.Store(true)

		for i := range nCalls {
			ctxs[i], cancels[i] = context.WithCancel(context.Background())
			defer cancels[i]()
			idx := i
			p.Authenticate(ctxs[idx], fmt.Sprintf("probe-%d", idx), func(_ error) {
				if runningLoop() != &p.frameLoop {
					onUI.Store(false)
				}
				doneCounts[idx].Add(1)
			})
			<-blocker.started
		}

		if swapAuth {
			p.SetAuthenticator(nil)
			p.SetAuthenticator(blocker)
		}
		if cancelCaller {
			cancels[0]()
			homun.Settle()
		}
		if closeBeforeRelease {
			p.Close()
			// Probe.Close MUST cancel in-flight Authenticate goroutines so Settle completes
			// without leaking goroutines or deadlocking on blocker.release!
			homun.Settle()
			if got := int(blocker.exited.Load()); got != nCalls {
				t.Fatal(homun.WithFailureID("loop_auth:probe_auth_leak",
					fmt.Errorf("exited=%d want %d after Probe.Close()", got, nCalls)))
			}
		} else {
			for range nCalls {
				blocker.release <- nil
			}
			homun.Settle()
			p.Frame()
			p.Close()
			homun.Settle()
		}

		for i := range nCalls {
			if doneCounts[i].Load() > 1 {
				t.Fatal(homun.WithFailureID("loop_auth:probe_done_twice",
					fmt.Errorf("probe call %d doneCount=%d", i, doneCounts[i].Load())))
			}
			if !closeBeforeRelease && doneCounts[i].Load() != 1 {
				t.Fatal(homun.WithFailureID("loop_auth:probe_done_missing",
					fmt.Errorf("probe call %d doneCount=%d", i, doneCounts[i].Load())))
			}
		}
		if !onUI.Load() {
			t.Fatal(homun.WithFailureID("loop_auth:probe_done_off_ui", errors.New("Probe.Authenticate done ran off UI thread")))
		}

		if callAfterClose {
			var lateCount atomic.Int32
			var lateErr error
			p.Authenticate(context.Background(), "after-close", func(err error) {
				lateCount.Add(1)
				lateErr = err
			})
			if lateCount.Load() != 1 || !errors.Is(lateErr, context.Canceled) {
				t.Fatal(homun.WithFailureID("loop_auth:probe_late_done",
					fmt.Errorf("lateCount=%d err=%v, want 1 & context.Canceled", lateCount.Load(), lateErr)))
			}
		}
	})
}

// TestLoopAuthAsyncGoexitRegressionHomun verifies UI.Async releases its owner
// cleanup ticket when the background work goroutine terminates via Goexit.
func TestLoopAuthAsyncGoexitRegressionHomun(t *testing.T) {
	homun.Exhaust(t, func(t *homun.T) {
		homun.SyncTest(t, func(t *homun.T) {
			var savedPort Port
			var cleanups func() int
			p := ProbeBuilder(func() Widget {
				return Component(func(b Build) Widget {
					savedPort = b.Port()
					cleanups = func() int { return b.owner.CleanupCount() }
					return sized(10, 10)
				})
			}, Sz(10, 10))
			defer p.Close()
			p.Frame()
			base := cleanups()
			var doneCalls atomic.Int32
			savedPort.Post(func(u UI) {
				u.Async(1, func(_ context.Context, _ int) (int, error) {
					runtime.Goexit()
					return 0, nil
				}, func(_ UI, _ int, _ error) {
					doneCalls.Add(1)
				})
			})
			p.Frame()
			homun.Settle()
			if cleanups() != base || doneCalls.Load() != 0 {
				t.Fatal(homun.WithFailureID("loop_auth:async_goexit_ticket_leak",
					fmt.Errorf("cleanups=%d base=%d doneCalls=%d", cleanups(), base, doneCalls.Load())))
			}
		})
	}, homun.WithWorkers(1))
}

// TestLoopAuthMinedRegressionsHomun pins every shrunk pre-fix replay token.
func TestLoopAuthMinedRegressionsHomun(t *testing.T) {
	t.Run("start_close_setup", func(t *testing.T) {
		homun.Replay(t, "v1:88889b37:1:0b8ea32ee8d2a44b:00", checkLoopAuthStartCloseReentry,
			homun.WithPropID("TestLoopAuthStartCloseReentryHomun"))
	})
	t.Run("start_close_build", func(t *testing.T) {
		homun.Replay(t, "v1:88889b37:1:0b8ea32ee8d2a44b:01", checkLoopAuthStartCloseReentry,
			homun.WithPropID("TestLoopAuthStartCloseReentryHomun"))
	})
	t.Run("try_post_nil", func(t *testing.T) {
		homun.Replay(t, "v1:88889b37:1:0b8ea32ee8d2a44b:02", checkLoopAuthStartCloseReentry,
			homun.WithPropID("TestLoopAuthStartCloseReentryHomun"))
	})
	t.Run("window_queued_done_rescued_on_close", func(t *testing.T) {
		homun.Replay(t, "v1:cdac82cc:1:c4e015bfa5915c88:02", checkLoopAuthWindowReleaseGap,
			homun.WithPropID("TestLoopAuthWindowReleaseGapSyncHomun"))
	})
	t.Run("window_sched_done_not_lost_on_close", func(t *testing.T) {
		homun.Replay(t, "v1:93a48aab:23:d830d3cc26646bba:0000010000000000000000000000000000000000000000", checkLoopAuthWindowSched,
			homun.WithPropID("TestLoopAuthWindowSchedHomun"))
	})
	t.Run("probe_close_cancels_auth", func(t *testing.T) {
		homun.Replay(t, "v1:c1028019:5:ff853855748a417f:0000010000", checkLoopAuthProbeAuthCancel,
			homun.WithPropID("TestLoopAuthProbeAuthCancelSyncHomun"))
	})
}

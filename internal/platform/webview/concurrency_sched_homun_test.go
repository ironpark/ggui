package webview

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
)

// schedWV2Env tracks ReleaseNonExitRefs / FinishCleanup ordering strictly.
type schedWV2Env struct {
	mu                sync.Mutex
	id                int
	ephemeral         bool
	onBrowserExited   func()
	releaseNonExitCnt int
	finishCleanupCnt  int
	violations        []string
}

func (e *schedWV2Env) ReleaseNonExitRefs() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.releaseNonExitCnt++
	if e.releaseNonExitCnt > 1 {
		e.violations = append(e.violations, fmt.Sprintf("env#%d: ReleaseNonExitRefs called %d times", e.id, e.releaseNonExitCnt))
	}
	if e.finishCleanupCnt > 0 {
		e.violations = append(e.violations, fmt.Sprintf("env#%d: ReleaseNonExitRefs called after FinishCleanup", e.id))
	}
}

func (e *schedWV2Env) FinishCleanup() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.finishCleanupCnt++
	if e.finishCleanupCnt > 1 {
		e.violations = append(e.violations, fmt.Sprintf("env#%d: FinishCleanup called %d times", e.id, e.finishCleanupCnt))
	}
}

type schedWV2Ctrl struct {
	mu            sync.Mutex
	id            int
	deferSetup    bool
	setupErr      error
	setupReadyFn  func(error)
	rootVisual    uintptr
	uiaActive     map[uintptr]int
	teardownCnt   int
	pendingEvals  []func(string, error)
	pendingSnaps  []func(*image.RGBA, error)
	asyncEval     bool
	violations    []string
	onSetupQueued func(func(error))
}

func newSchedWV2Ctrl(id int, deferSetup, asyncEval bool) *schedWV2Ctrl {
	return &schedWV2Ctrl{
		id:         id,
		deferSetup: deferSetup,
		asyncEval:  asyncEval,
		uiaActive:  make(map[uintptr]int),
	}
}

func (c *schedWV2Ctrl) SetupInit(_ *wv2ViewState, onReady func(error)) {
	c.mu.Lock()
	if c.deferSetup {
		c.setupReadyFn = onReady
		cb := c.onSetupQueued
		c.mu.Unlock()
		if cb != nil {
			cb(onReady)
		}
		return
	}
	err := c.setupErr
	c.mu.Unlock()
	onReady(err)
}

func (c *schedWV2Ctrl) SetRootVisual(visual uintptr) error {
	c.mu.Lock()
	if c.teardownCnt > 0 && visual != 0 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: SetRootVisual(%#x) after Teardown", c.id, visual))
	}
	c.rootVisual = visual
	c.mu.Unlock()
	return nil
}

func (c *schedWV2Ctrl) PutBounds(image.Rectangle) error          { return nil }
func (c *schedWV2Ctrl) PutIsVisible(bool) error                  { return nil }
func (c *schedWV2Ctrl) PutParentWindow(uintptr) error            { return nil }
func (c *schedWV2Ctrl) NotifyParentWindowPositionChanged() error { return nil }
func (c *schedWV2Ctrl) Navigate(string) error                    { return nil }
func (c *schedWV2Ctrl) NavigateToString(string) error            { return nil }
func (c *schedWV2Ctrl) Reload() error                            { return nil }
func (c *schedWV2Ctrl) Stop() error                              { return nil }
func (c *schedWV2Ctrl) GoBack() error                            { return nil }
func (c *schedWV2Ctrl) GoForward() error                         { return nil }
func (c *schedWV2Ctrl) PutZoomFactor(float64) error              { return nil }
func (c *schedWV2Ctrl) OpenDevTools() error                      { return nil }
func (c *schedWV2Ctrl) MoveFocus() error                         { return nil }
func (c *schedWV2Ctrl) BlurFocus(uintptr)                        {}
func (c *schedWV2Ctrl) SendMouse(wv2MouseEvent) error            { return nil }

func (c *schedWV2Ctrl) EvalJS(_ string, done func(string, error)) {
	c.mu.Lock()
	if c.asyncEval {
		c.pendingEvals = append(c.pendingEvals, done)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	done(`"ok"`, nil)
}

func (c *schedWV2Ctrl) CapturePreview(done func(*image.RGBA, error)) {
	c.mu.Lock()
	if c.asyncEval {
		c.pendingSnaps = append(c.pendingSnaps, done)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	done(image.NewRGBA(image.Rect(0, 0, 2, 2)), nil)
}

func (c *schedWV2Ctrl) RegisterUIA(hwnd uintptr, _ uint64) {
	c.mu.Lock()
	c.uiaActive[hwnd]++
	c.mu.Unlock()
}

func (c *schedWV2Ctrl) UpdateUIA(uintptr, uint64, image.Rectangle, []image.Rectangle, bool, bool) {}

func (c *schedWV2Ctrl) UnregisterUIA(hwnd uintptr, _ uint64) {
	c.mu.Lock()
	if c.uiaActive[hwnd] <= 0 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: UnregisterUIA without matching RegisterUIA on hwnd=%#x", c.id, hwnd))
	} else {
		c.uiaActive[hwnd]--
		if c.uiaActive[hwnd] == 0 {
			delete(c.uiaActive, hwnd)
		}
	}
	c.mu.Unlock()
}

func (c *schedWV2Ctrl) Teardown() {
	c.mu.Lock()
	c.teardownCnt++
	if c.teardownCnt > 1 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: double Teardown (%d)", c.id, c.teardownCnt))
	}
	evals := c.pendingEvals
	snaps := c.pendingSnaps
	c.pendingEvals = nil
	c.pendingSnaps = nil
	c.mu.Unlock()
	for _, fn := range evals {
		fn("", errors.New("controller torn down"))
	}
	for _, fn := range snaps {
		fn(nil, errors.New("controller torn down"))
	}
}

type schedWV2Req struct {
	fn   func()
	done chan struct{}
}

// schedWV2Backend models Windows' single STA main thread as a FIFO queue
// drained by a tracked sched.Go worker so PostMain/RunMain serialize accurately
// while racing concurrently against UI/worker/timer goroutines.
type schedWV2Backend struct {
	mu      sync.Mutex
	queue   []schedWV2Req
	stopped bool
	wakeCh  chan struct{}
	doneCh  chan struct{}

	deferSetup   bool
	asyncEval    bool
	nextEnvID    int
	nextCtrlID   int
	envs         []*schedWV2Env
	ctrls        []*schedWV2Ctrl
	pendingEnvs  []func(wv2EnvHandle, error)
	pendingCtrls []func(wv2ControllerHandle, error)
	removedDirs  []string
}

func newSchedWV2Backend(deferSetup, asyncEval bool) *schedWV2Backend {
	b := &schedWV2Backend{
		wakeCh:     make(chan struct{}, 1),
		doneCh:     make(chan struct{}),
		deferSetup: deferSetup,
		asyncEval:  asyncEval,
	}
	sched.Go(b.loop)
	return b
}

func (b *schedWV2Backend) loop() {
	defer close(b.doneCh)
	for {
		b.mu.Lock()
		if len(b.queue) == 0 {
			if b.stopped {
				b.mu.Unlock()
				return
			}
			b.mu.Unlock()
			<-b.wakeCh
			continue
		}
		req := b.queue[0]
		b.queue[0] = schedWV2Req{}
		b.queue = b.queue[1:]
		b.mu.Unlock()

		req.fn()
		if req.done != nil {
			close(req.done)
		}
	}
}

func (b *schedWV2Backend) signal() {
	select {
	case b.wakeCh <- struct{}{}:
	default:
	}
}

func (b *schedWV2Backend) PostMain(fn func()) {
	b.mu.Lock()
	if b.stopped {
		b.mu.Unlock()
		return
	}
	b.queue = append(b.queue, schedWV2Req{fn: fn})
	b.mu.Unlock()
	b.signal()
}

func (b *schedWV2Backend) RunMain(fn func()) {
	done := make(chan struct{})
	b.mu.Lock()
	if b.stopped {
		b.mu.Unlock()
		fn()
		return
	}
	b.queue = append(b.queue, schedWV2Req{fn: fn, done: done})
	b.mu.Unlock()
	b.signal()
	<-done
}

func (b *schedWV2Backend) IsMainThread() bool { return false }
func (b *schedWV2Backend) EnsureSTA() error   { return nil }

func (b *schedWV2Backend) StartCreateEnvironment(_ string, _ string, _ []string, ephemeral bool, onBrowserExited func(), done func(wv2EnvHandle, error)) {
	b.mu.Lock()
	b.nextEnvID++
	env := &schedWV2Env{id: b.nextEnvID, ephemeral: ephemeral, onBrowserExited: onBrowserExited}
	b.envs = append(b.envs, env)
	b.pendingEnvs = append(b.pendingEnvs, done)
	b.mu.Unlock()
}

func (b *schedWV2Backend) StartCreateController(_ wv2EnvHandle, _ uintptr, _ bool, done func(wv2ControllerHandle, error)) {
	b.mu.Lock()
	b.pendingCtrls = append(b.pendingCtrls, done)
	b.mu.Unlock()
}

func (b *schedWV2Backend) RemoveDir(path string) {
	b.mu.Lock()
	b.removedDirs = append(b.removedDirs, path)
	b.mu.Unlock()
}

func (b *schedWV2Backend) drainAndStop() {
	b.RunMain(func() {})
	b.mu.Lock()
	b.stopped = true
	b.mu.Unlock()
	b.signal()
	<-b.doneCh
}

func (b *schedWV2Backend) completePendingEnvs(fail bool) {
	b.mu.Lock()
	cbs := slices.Clone(b.pendingEnvs)
	b.pendingEnvs = nil
	envs := slices.Clone(b.envs)
	b.mu.Unlock()
	for i, cb := range cbs {
		var env wv2EnvHandle
		if i < len(envs) {
			env = envs[i]
		}
		if fail {
			cb(nil, errors.New("env create failed"))
		} else {
			cb(env, nil)
		}
	}
}

func (b *schedWV2Backend) completePendingCtrls(fail bool) {
	b.mu.Lock()
	cbs := slices.Clone(b.pendingCtrls)
	b.pendingCtrls = nil
	deferSetup := b.deferSetup
	asyncEval := b.asyncEval
	b.mu.Unlock()
	for _, cb := range cbs {
		if fail {
			cb(nil, errors.New("ctrl create failed"))
			continue
		}
		b.mu.Lock()
		b.nextCtrlID++
		ctrl := newSchedWV2Ctrl(b.nextCtrlID, deferSetup, asyncEval)
		b.ctrls = append(b.ctrls, ctrl)
		b.mu.Unlock()
		cb(ctrl, nil)
	}
}

func TestWV2ManagerSchedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		ephemeral := t.Draw("ephemeral", gen.Bool())
		secondView := t.Draw("second_view", gen.Bool())
		deferSetup := t.Draw("defer_setup", gen.Bool())
		failEnv := t.Draw("fail_env", gen.Bool())
		failCtrl := t.Draw("fail_ctrl", gen.Bool())
		cancelEval := t.Draw("cancel_eval", gen.Bool())
		doReparent := t.Draw("do_reparent", gen.Bool())
		doRemoveDComp := t.Draw("do_remove_dcomp", gen.Bool())
		procFailKind := t.Draw("proc_fail", gen.OneOf[uint32](
			0, // browser exited
			1, // renderer exited
			2, // unresponsive
			9, // none
		))
		fireBrowserExit := t.Draw("fire_browser_exit", gen.Bool())

		t.CoverBool("ephemeral", 10, 10, ephemeral)
		t.CoverBool("second_view", 10, 10, secondView)
		t.CoverBool("defer_setup", 10, 10, deferSetup)
		t.CoverBool("fail_env", 10, 10, failEnv)
		t.CoverBool("fail_ctrl", 10, 10, failCtrl)
		t.CoverBool("cancel_eval", 10, 10, cancelEval)
		t.CoverBool("do_reparent", 10, 10, doReparent)
		t.CoverBool("do_remove_dcomp", 10, 10, doRemoveDComp)
		t.CoverOneOf("proc_fail", 5, procFailKind, 0, 1, 2, 9)
		t.CoverBool("fire_browser_exit", 10, 10, fireBrowserExit)

		var failure atomic.Pointer[error]
		recordFail := func(id string, err error) {
			wrapped := homun.WithFailureID(id, err)
			failure.CompareAndSwap(nil, &wrapped)
		}

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        25_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			const hwnd1 uintptr = 0x5101
			const hwnd2 uintptr = 0x5102
			dcomp1 := newWV2HomunDComp(1, hwnd1, 0xD1)
			dcomp2 := newWV2HomunDComp(2, hwnd2, 0xD2)
			RegisterDCompHost(hwnd1, dcomp1)
			RegisterDCompHost(hwnd2, dcomp2)
			defer UnregisterDCompHost(hwnd1)
			defer UnregisterDCompHost(hwnd2)

			be := newSchedWV2Backend(deferSetup, cancelEval)
			mgr := newWV2Manager(be)
			mgr.createTimeout = 40 * time.Millisecond
			mgr.evalTimeout = 30 * time.Millisecond
			mgr.captureTimeout = 30 * time.Millisecond
			mgr.envExitTimeout = 25 * time.Millisecond
			mgr.readyWaitCap = 30 * time.Millisecond
			defer mgr.closeManager()

			udfCounter := 0
			resolveUDF := func(cfg Config) (string, error) {
				if cfg.Ephemeral {
					udfCounter++
					return fmt.Sprintf("eph-%d", udfCounter), nil
				}
				return "shared-udf", nil
			}

			cb := Callbacks{
				OnURL:        func(uint64, string) {},
				OnTitle:      func(uint64, string) {},
				OnInvalidate: func(uint64) {},
				OnClosed:     func(uint64) {},
				OnCrashed:    func(uint64, bool, string) {},
			}

			v1, err := mgr.Create(Config{Ephemeral: ephemeral}, HostTarget{WindowHandle: hwnd1, Generation: 1, Scale: 1}, cb, resolveUDF)
			if err != nil {
				recordFail("webview_sched:wv2_create_v1", err)
				be.drainAndStop()
				return
			}
			var v2 *wv2ViewState
			if secondView {
				v2, err = mgr.Create(Config{Ephemeral: ephemeral}, HostTarget{WindowHandle: hwnd1, Generation: 1, Scale: 1}, cb, resolveUDF)
				if err != nil {
					recordFail("webview_sched:wv2_create_v2", err)
					v1.Close()
					<-v1.cbQueue.done
					be.drainAndStop()
					return
				}
			}

			var wg sched.WaitGroup

			// Worker 1: Async env + ctrl + SetupInit completions on STA.
			wg.Go(func() {
				be.RunMain(func() {})
				be.RunMain(func() { be.completePendingEnvs(failEnv) })
				sched.Point()
				be.RunMain(func() { be.completePendingCtrls(failCtrl) })
				if deferSetup {
					sched.Point()
					be.RunMain(func() {
						be.mu.Lock()
						ctrls := append([]*schedWV2Ctrl(nil), be.ctrls...)
						be.mu.Unlock()
						for _, ctrl := range ctrls {
							ctrl.mu.Lock()
							fn := ctrl.setupReadyFn
							ctrl.setupReadyFn = nil
							ctrl.mu.Unlock()
							if fn != nil {
								fn(nil)
							}
						}
					})
				}
			})

			// Worker 2: EvalJS & Snapshot with optional cancellation.
			wg.Go(func() {
				evalCtx, cancel := context.WithCancel(ctx)
				defer cancel()
				if cancelEval {
					sched.Go(func() {
						sched.Point()
						cancel()
					})
				}
				_, _ = v1.EvalJS(evalCtx, "1+1")
				_, _ = v1.Snapshot(evalCtx)
			})

			// Worker 3: Bounds / Visible / LoadURL / Zoom.
			wg.Go(func() {
				v1.SetBounds(image.Rect(0, 0, 100, 80), image.Rect(0, 0, 100, 80), 1.5)
				v1.SetVisible(true)
				v1.LoadURL("https://example.com/")
				v1.SetZoom(1.25)
			})

			// Worker 4: Reparent + DComp host removal.
			if doReparent {
				wg.Go(func() {
					sched.Point()
					_ = v1.Reparent(HostTarget{WindowHandle: hwnd2, Generation: 2, Scale: 2}, cb)
				})
			}
			if doRemoveDComp {
				wg.Go(func() {
					sched.Point()
					UnregisterDCompHost(hwnd1)
				})
			}

			// Worker 5: ProcessFailed + BrowserProcessExited.
			if procFailKind != 9 {
				wg.Go(func() {
					sched.Point()
					be.PostMain(func() {
						v1.handleProcessFailedMain(procFailKind)
					})
				})
			}
			if fireBrowserExit {
				wg.Go(func() {
					sched.Point()
					be.PostMain(func() {
						be.mu.Lock()
						envs := append([]*schedWV2Env(nil), be.envs...)
						be.mu.Unlock()
						for _, env := range envs {
							if env.onBrowserExited != nil {
								env.onBrowserExited()
							}
						}
					})
				})
			}

			// Worker 6: Close v1 (and v2 if present).
			wg.Go(func() {
				sched.Point()
				v1.Close()
				if v2 != nil {
					sched.Point()
					v2.Close()
				}
			})

			wg.Wait()

			// Complete any remaining env/ctrl callbacks created after racing close,
			// then drain STA and wait for callback queues to exit cleanly.
			be.RunMain(func() { be.completePendingEnvs(false) })
			be.RunMain(func() { be.completePendingCtrls(false) })
			if deferSetup {
				be.RunMain(func() {
					be.mu.Lock()
					ctrls := append([]*schedWV2Ctrl(nil), be.ctrls...)
					be.mu.Unlock()
					for _, ctrl := range ctrls {
						ctrl.mu.Lock()
						fn := ctrl.setupReadyFn
						ctrl.setupReadyFn = nil
						ctrl.mu.Unlock()
						if fn != nil {
							fn(nil)
						}
					}
				})
			}
			v1.Close()
			if v2 != nil {
				v2.Close()
			}
			// Drain STA twice so Close's PostMain(teardownMain) and any env cleanup run.
			be.RunMain(func() {})
			be.RunMain(func() {})
			// Fire browser exit on any draining ephemeral env so exitTimer stops cleanly.
			be.RunMain(func() {
				be.mu.Lock()
				envs := append([]*schedWV2Env(nil), be.envs...)
				be.mu.Unlock()
				for _, env := range envs {
					if env.onBrowserExited != nil {
						env.onBrowserExited()
					}
				}
			})
			be.RunMain(func() {})
			be.drainAndStop()
			<-v1.cbQueue.done
			if v2 != nil {
				<-v2.cbQueue.done
			}

			// Check strict lifecycle invariants.
			be.mu.Lock()
			envs := append([]*schedWV2Env(nil), be.envs...)
			ctrls := append([]*schedWV2Ctrl(nil), be.ctrls...)
			be.mu.Unlock()

			for _, env := range envs {
				env.mu.Lock()
				viols := append([]string(nil), env.violations...)
				env.mu.Unlock()
				for _, msg := range viols {
					recordFail("webview_sched:wv2_env_violation", errors.New(msg))
				}
			}
			for _, ctrl := range ctrls {
				ctrl.mu.Lock()
				viols := append([]string(nil), ctrl.violations...)
				uiaLeft := len(ctrl.uiaActive)
				teardowns := ctrl.teardownCnt
				ctrl.mu.Unlock()
				for _, msg := range viols {
					recordFail("webview_sched:wv2_ctrl_violation", errors.New(msg))
				}
				if uiaLeft != 0 {
					recordFail("webview_sched:wv2_uia_leak", fmt.Errorf("ctrl#%d leaked %d UIA registrations", ctrl.id, uiaLeft))
				}
				if teardowns != 1 {
					recordFail("webview_sched:wv2_teardown_count", fmt.Errorf("ctrl#%d Teardown called %d times, want 1", ctrl.id, teardowns))
				}
			}
			for _, dc := range []*wv2HomunDComp{dcomp1, dcomp2} {
				dc.mu.Lock()
				viols := append([]string(nil), dc.violations...)
				visLeft := len(dc.activeVisuals)
				dc.mu.Unlock()
				for _, msg := range viols {
					recordFail("webview_sched:wv2_dcomp_violation", errors.New(msg))
				}
				if visLeft != 0 {
					recordFail("webview_sched:wv2_visual_leak", fmt.Errorf("dcomp#%d leaked %d visual(s)", dc.id, visLeft))
				}
			}
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

func TestWV2EphemeralReleaseRaceSchedHomun(t *testing.T) {
	// Focused Goodlock / interleaving miner for wv2EnvEntry.releaseViewRef vs
	// onBrowserProcessExited / finishEphemeralCleanup ordering.
	homun.Check(t, func(t *homun.T) {
		var failure atomic.Pointer[error]
		recordFail := func(id string, err error) {
			wrapped := homun.WithFailureID(id, err)
			failure.CompareAndSwap(nil, &wrapped)
		}

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			MaxSteps:        10_000,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			be := newSchedWV2Backend(false, false)
			mgr := newWV2Manager(be)
			mgr.envExitTimeout = 50 * time.Millisecond
			defer mgr.closeManager()

			env := &schedWV2Env{id: 1, ephemeral: true}
			entry := &wv2EnvEntry{
				mgr:        mgr,
				key:        "eph-race",
				ephemeral:  true,
				state:      wv2EnvReady,
				handle:     env,
				activeRefs: 1,
			}

			var wg sched.WaitGroup
			wg.Go(func() {
				entry.releaseViewRef()
			})
			wg.Go(func() {
				sched.Point()
				entry.onBrowserProcessExited()
			})
			wg.Wait()

			entry.onBrowserProcessExited()
			be.drainAndStop()

			env.mu.Lock()
			viols := append([]string(nil), env.violations...)
			env.mu.Unlock()
			for _, msg := range viols {
				recordFail("webview_sched:wv2_ephemeral_release_after_cleanup", errors.New(msg))
			}
		})

		if f := failure.Load(); f != nil {
			t.Fatal(*f)
		}
	}, homun.WithWorkers(1))
}

// Regression test for BUG #2 (v1:b6c47569:20:4d509410682810ee:0000000000000000000000000100010001034300):
// If finishEphemeralCleanup() runs before releaseViewRef()'s PostMain closure is
// queued on the STA thread, ReleaseNonExitRefs must not run after FinishCleanup.
type interceptPostMainBackend struct {
	fakeWV2Backend
	onFirstPost func()
	fired       bool
}

func (b *interceptPostMainBackend) PostMain(fn func()) {
	if !b.fired && b.onFirstPost != nil {
		b.fired = true
		b.onFirstPost()
	}
	b.fakeWV2Backend.PostMain(fn)
}

func TestWV2EphemeralReleaseAfterFinishCleanupRegression(t *testing.T) {
	be := &interceptPostMainBackend{
		fakeWV2Backend: *newFakeWV2Backend(),
	}
	mgr := newWV2Manager(be)
	mgr.envExitTimeout = 50 * time.Millisecond
	defer mgr.closeManager()

	env := &schedWV2Env{id: 1, ephemeral: true}
	entry := &wv2EnvEntry{
		mgr:        mgr,
		key:        "eph-reg",
		ephemeral:  true,
		state:      wv2EnvReady,
		handle:     env,
		activeRefs: 1,
	}
	be.onFirstPost = func() {
		entry.onBrowserProcessExited()
	}
	entry.releaseViewRef()
	be.drainMain()

	env.mu.Lock()
	viols := slices.Clone(env.violations)
	env.mu.Unlock()
	if len(viols) != 0 {
		t.Fatalf("unexpected env violations: %v", viols)
	}
}

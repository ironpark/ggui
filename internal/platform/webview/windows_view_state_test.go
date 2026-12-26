package webview

import (
	"context"
	"errors"
	"image"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggwd"
)

// --- Fake wv2Backend for deterministic portable testing on darwin/linux/windows ---

type fakeWV2Env struct {
	mu                sync.Mutex
	key               string
	ephemeral         bool
	onBrowserExited   func()
	releaseNonExitCnt int
	finishCleanupCnt  int
}

func (e *fakeWV2Env) ReleaseNonExitRefs() {
	e.mu.Lock()
	e.releaseNonExitCnt++
	e.mu.Unlock()
}

func (e *fakeWV2Env) FinishCleanup() {
	e.mu.Lock()
	e.finishCleanupCnt++
	e.mu.Unlock()
}

type fakeWV2Ctrl struct {
	mu              sync.Mutex
	setupErr        error
	deferSetup      bool
	setupReadyFn    func(error)
	rootVisuals     []uintptr
	boundsCalls     []image.Rectangle
	visibleCalls    []bool
	parentWindows   []uintptr
	notifyMovedCnt  int
	navURLs         []string
	navHTMLs        []string
	reloadCnt       int
	stopCnt         int
	zoomCalls       []float64
	focusCnt        int
	blurHWNDs       []uintptr
	mouseEvents     []wv2MouseEvent
	uiaRegistered   int
	uiaUnregistered int
	lastUIARegions  []image.Rectangle
	lastUIAVisible  bool
	teardownCnt     int
	evalResult      string
	evalErr         error
}

func (c *fakeWV2Ctrl) SetupInit(_ *wv2ViewState, onReady func(error)) {
	c.mu.Lock()
	if c.deferSetup {
		c.setupReadyFn = onReady
		c.mu.Unlock()
		return
	}
	err := c.setupErr
	c.mu.Unlock()
	onReady(err)
}

func (c *fakeWV2Ctrl) SetRootVisual(visual uintptr) error {
	c.mu.Lock()
	c.rootVisuals = append(c.rootVisuals, visual)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) PutBounds(r image.Rectangle) error {
	c.mu.Lock()
	c.boundsCalls = append(c.boundsCalls, r)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) PutIsVisible(vis bool) error {
	c.mu.Lock()
	c.visibleCalls = append(c.visibleCalls, vis)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) PutParentWindow(hwnd uintptr) error {
	c.mu.Lock()
	c.parentWindows = append(c.parentWindows, hwnd)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) NotifyParentWindowPositionChanged() error {
	c.mu.Lock()
	c.notifyMovedCnt++
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) Navigate(rawURL string) error {
	c.mu.Lock()
	c.navURLs = append(c.navURLs, rawURL)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) NavigateToString(html string) error {
	c.mu.Lock()
	c.navHTMLs = append(c.navHTMLs, html)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) Reload() error {
	c.mu.Lock()
	c.reloadCnt++
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) Stop() error {
	c.mu.Lock()
	c.stopCnt++
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) GoBack() error    { return nil }
func (c *fakeWV2Ctrl) GoForward() error { return nil }

func (c *fakeWV2Ctrl) PutZoomFactor(f float64) error {
	c.mu.Lock()
	c.zoomCalls = append(c.zoomCalls, f)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) OpenDevTools() error { return nil }

func (c *fakeWV2Ctrl) MoveFocus() error {
	c.mu.Lock()
	c.focusCnt++
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) BlurFocus(hwnd uintptr) {
	c.mu.Lock()
	c.blurHWNDs = append(c.blurHWNDs, hwnd)
	c.mu.Unlock()
}

func (c *fakeWV2Ctrl) SendMouse(ev wv2MouseEvent) error {
	c.mu.Lock()
	c.mouseEvents = append(c.mouseEvents, ev)
	c.mu.Unlock()
	return nil
}

func (c *fakeWV2Ctrl) EvalJS(_ string, done func(string, error)) {
	c.mu.Lock()
	val, err := c.evalResult, c.evalErr
	c.mu.Unlock()
	done(val, err)
}

func (c *fakeWV2Ctrl) CapturePreview(done func(*image.RGBA, error)) {
	done(image.NewRGBA(image.Rect(0, 0, 2, 2)), nil)
}

func (c *fakeWV2Ctrl) RegisterUIA(uintptr, uint64) {
	c.mu.Lock()
	c.uiaRegistered++
	c.mu.Unlock()
}

func (c *fakeWV2Ctrl) UpdateUIA(_ uintptr, _ uint64, _ image.Rectangle, physRegions []image.Rectangle, visible, _ bool) {
	c.mu.Lock()
	c.lastUIARegions = physRegions
	c.lastUIAVisible = visible
	c.mu.Unlock()
}

func (c *fakeWV2Ctrl) UnregisterUIA(uintptr, uint64) {
	c.mu.Lock()
	c.uiaUnregistered++
	c.mu.Unlock()
}

func (c *fakeWV2Ctrl) Teardown() {
	c.mu.Lock()
	c.teardownCnt++
	c.mu.Unlock()
}

type fakeWV2Backend struct {
	mu        sync.Mutex
	mainQueue []func()
	inMain    atomic.Bool

	ensureSTAErr error

	envCreateCalls int
	pendingEnvs    []func(wv2EnvHandle, error)
	createdEnvs    []*fakeWV2Env
	autoEnv        bool

	ctrlCreateCalls int
	pendingCtrls    []func(wv2ControllerHandle, error)
	createdCtrls    []*fakeWV2Ctrl
	nextCtrlSetup   func(*fakeWV2Ctrl)
	autoCtrl        bool

	removedDirs []string
	removedCh   chan string
}

func newFakeWV2Backend() *fakeWV2Backend {
	return &fakeWV2Backend{
		removedCh: make(chan string, 16),
	}
}

func (b *fakeWV2Backend) PostMain(fn func()) {
	b.mu.Lock()
	b.mainQueue = append(b.mainQueue, fn)
	b.mu.Unlock()
}

func (b *fakeWV2Backend) RunMain(fn func()) {
	prev := b.inMain.Swap(true)
	defer b.inMain.Store(prev)
	fn()
}

func (b *fakeWV2Backend) IsMainThread() bool { return b.inMain.Load() }

func (b *fakeWV2Backend) EnsureSTA() error { return b.ensureSTAErr }

func (b *fakeWV2Backend) drainMain() {
	for {
		b.mu.Lock()
		if len(b.mainQueue) == 0 {
			b.mu.Unlock()
			return
		}
		fn := b.mainQueue[0]
		b.mainQueue = b.mainQueue[1:]
		b.mu.Unlock()

		b.RunMain(fn)
	}
}

func (b *fakeWV2Backend) StartCreateEnvironment(udfDir, _ string, _ []string, ephemeral bool, onBrowserExited func(), done func(wv2EnvHandle, error)) {
	b.mu.Lock()
	b.envCreateCalls++
	env := &fakeWV2Env{key: udfDir, ephemeral: ephemeral, onBrowserExited: onBrowserExited}
	b.createdEnvs = append(b.createdEnvs, env)
	auto := b.autoEnv
	if !auto {
		b.pendingEnvs = append(b.pendingEnvs, func(h wv2EnvHandle, err error) {
			if h == nil && err == nil {
				h = env
			}
			done(h, err)
		})
	}
	b.mu.Unlock()
	if auto {
		done(env, nil)
	}
}

func (b *fakeWV2Backend) StartCreateController(_ wv2EnvHandle, _ uintptr, _ bool, done func(wv2ControllerHandle, error)) {
	b.mu.Lock()
	b.ctrlCreateCalls++
	ctrl := &fakeWV2Ctrl{evalResult: `"ok"`}
	if b.nextCtrlSetup != nil {
		b.nextCtrlSetup(ctrl)
	}
	b.createdCtrls = append(b.createdCtrls, ctrl)
	auto := b.autoCtrl
	if !auto {
		b.pendingCtrls = append(b.pendingCtrls, func(c wv2ControllerHandle, err error) {
			if c == nil && err == nil {
				c = ctrl
			}
			done(c, err)
		})
	}
	b.mu.Unlock()
	if auto {
		done(ctrl, nil)
	}
}

func (b *fakeWV2Backend) RemoveDir(path string) {
	b.mu.Lock()
	b.removedDirs = append(b.removedDirs, path)
	b.mu.Unlock()
	select {
	case b.removedCh <- path:
	default:
	}
}

type failingDCompHost struct {
	*mockDCompHost
	failCreate bool
	failCommit bool
}

func (f *failingDCompHost) CreateUnderlayVisual() (uintptr, error) {
	if f.failCreate {
		return 0, errors.New("dcomp device lost")
	}
	return f.mockDCompHost.CreateUnderlayVisual()
}

func (f *failingDCompHost) CommitDComp() error {
	if f.failCommit {
		return errors.New("dcomp commit lost")
	}
	return f.mockDCompHost.CommitDComp()
}

// --- Tests ---

func TestWV2AsyncPendingViewAndDesiredStateReplay(t *testing.T) {
	const hwnd uintptr = 0x1001
	dcomp := newMockDCompHost(0x9001)
	RegisterDCompHost(hwnd, dcomp)
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	var invalidates atomic.Int32
	v, err := mgr.Create(Config{
		StoreID:    "tab-1",
		InitialURL: "https://initial.example/",
	}, HostTarget{WindowHandle: hwnd, Scale: 2.0, Generation: 7}, Callbacks{
		OnInvalidate: func(gen uint64) {
			if gen == 7 {
				invalidates.Add(1)
			}
		},
	}, func(Config) (string, error) { return "/udf/tab-1", nil })
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	defer v.Close()

	// Create MUST return immediately with Presentable == false.
	if v.Presentable() {
		t.Fatal("pending view reported Presentable() == true before async init finished")
	}

	// Buffer desired state while still pending.
	v.SetBounds(image.Rect(10, 20, 210, 120), image.Rect(10, 20, 200, 110), 2.0)
	v.SetVisibleRegion([]image.Rectangle{image.Rect(10, 20, 100, 110)})
	v.SetVisible(true)
	v.SetZoom(1.5)
	v.Focus()
	v.LoadURL("https://override.example/")

	// Drive env + controller creation asynchronously.
	be.drainMain()
	if len(be.pendingEnvs) != 1 {
		t.Fatalf("pendingEnvs = %d, want 1", len(be.pendingEnvs))
	}
	be.RunMain(func() { be.pendingEnvs[0](nil, nil) })
	be.drainMain()
	if len(be.pendingCtrls) != 1 {
		t.Fatalf("pendingCtrls = %d, want 1", len(be.pendingCtrls))
	}
	be.RunMain(func() { be.pendingCtrls[0](nil, nil) })
	be.drainMain()

	if !v.Presentable() {
		t.Fatal("view should be Presentable() == true after async init completes")
	}
	if invalidates.Load() == 0 {
		t.Fatal("expected OnInvalidate when view became presentable")
	}

	ctrl := be.createdCtrls[0]
	ctrl.mu.Lock()
	defer ctrl.mu.Unlock()
	// Full parent-client physBounds (scaled by 2.0) must be passed to put_Bounds.
	wantBounds := image.Rect(20, 40, 420, 240)
	if len(ctrl.boundsCalls) == 0 || ctrl.boundsCalls[0] != wantBounds {
		t.Fatalf("PutBounds = %v, want %v", ctrl.boundsCalls, wantBounds)
	}
	if len(ctrl.zoomCalls) != 1 || ctrl.zoomCalls[0] != 1.5 {
		t.Fatalf("PutZoomFactor = %v, want [1.5]", ctrl.zoomCalls)
	}
	if ctrl.focusCnt != 1 {
		t.Fatalf("MoveFocus count = %d, want 1", ctrl.focusCnt)
	}
	if len(ctrl.navURLs) != 1 || ctrl.navURLs[0] != "https://override.example/" {
		t.Fatalf("Navigate = %v, want [https://override.example/]", ctrl.navURLs)
	}
	if ctrl.uiaRegistered != 1 {
		t.Fatalf("RegisterUIA count = %d, want 1", ctrl.uiaRegistered)
	}
	if len(ctrl.lastUIARegions) != 1 || ctrl.lastUIARegions[0] != image.Rect(20, 40, 200, 220) {
		t.Fatalf("lastUIARegions = %v, want [(20,40)-(200,220)]", ctrl.lastUIARegions)
	}
}

func TestWV2StopCancelsDeferredNavWhilePending(t *testing.T) {
	const hwnd uintptr = 0x1002
	RegisterDCompHost(hwnd, newMockDCompHost(0x9002))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	v, err := mgr.Create(Config{InitialURL: "https://initial.example/"}, HostTarget{WindowHandle: hwnd, Scale: 1}, Callbacks{}, func(Config) (string, error) { return "/udf/stop", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()

	v.LoadURL("https://pending.example/")
	v.Stop()

	be.drainMain()
	be.RunMain(func() { be.pendingCtrls[0](nil, nil) })
	be.drainMain()

	ctrl := be.createdCtrls[0]
	if len(ctrl.navURLs) != 0 || len(ctrl.navHTMLs) != 0 {
		t.Fatalf("Stop() did not cancel deferred navigation: urls=%v htmls=%v", ctrl.navURLs, ctrl.navHTMLs)
	}
}

func TestWV2CloseWhilePendingAndLateCompletionGuard(t *testing.T) {
	const hwnd uintptr = 0x1003
	RegisterDCompHost(hwnd, newMockDCompHost(0x9003))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	v, err := mgr.Create(Config{Ephemeral: true}, HostTarget{WindowHandle: hwnd, Scale: 1}, Callbacks{}, func(Config) (string, error) { return "/udf/ephemeral-close", nil })
	if err != nil {
		t.Fatal(err)
	}

	be.drainMain()
	if len(be.pendingCtrls) != 1 {
		t.Fatalf("expected 1 pending controller, got %d", len(be.pendingCtrls))
	}

	// Close while controller creation is still in-flight.
	v.Close()
	be.drainMain()

	// Late controller completion arrives twice (testing double-completion guard + late teardown).
	be.RunMain(func() {
		be.pendingCtrls[0](nil, nil)
		be.pendingCtrls[0](nil, nil) // must be ignored by sync.Once
	})
	be.drainMain()

	ctrl := be.createdCtrls[0]
	if ctrl.teardownCnt != 1 {
		t.Fatalf("late controller Teardown count = %d, want 1", ctrl.teardownCnt)
	}
	if v.Presentable() {
		t.Fatal("closed view became presentable")
	}
}

func TestWV2CreateTimeoutEmitsFatalCrashAndSingleTeardown(t *testing.T) {
	const hwnd uintptr = 0x1004
	RegisterDCompHost(hwnd, newMockDCompHost(0x9004))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	mgr := newWV2Manager(be)
	mgr.createTimeout = 25 * time.Millisecond
	t.Cleanup(mgr.closeManager)

	crashedCh := make(chan bool, 2)
	v, err := mgr.Create(Config{}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 3}, Callbacks{
		OnCrashed: func(gen uint64, fatal bool, msg string) {
			if gen == 3 && msg != "" {
				crashedCh <- fatal
			}
		},
	}, func(Config) (string, error) { return "/udf/timeout", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()

	be.drainMain()
	// Wait for timeout timer to post abort onto main queue.
	time.Sleep(60 * time.Millisecond)
	be.drainMain()

	select {
	case fatal := <-crashedCh:
		if !fatal {
			t.Fatal("expected fatal=true crash on creation timeout")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for OnCrashed callback")
	}

	// Late env completion after timeout must clean up cleanly without panic/deadlock.
	be.RunMain(func() {
		be.pendingEnvs[0](nil, nil)
		be.pendingEnvs[0](nil, nil)
	})
	be.drainMain()
}

func TestWV2SingleOwnerInitFailureUnwind(t *testing.T) {
	const hwnd uintptr = 0x1005
	// CreateUnderlayVisual fails -> controller MUST be torn down ONCE and env ref released.
	dcomp := &failingDCompHost{mockDCompHost: newMockDCompHost(0x9005), failCreate: true}
	RegisterDCompHost(hwnd, dcomp)
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	mgr.envExitTimeout = 50 * time.Millisecond
	t.Cleanup(mgr.closeManager)

	crashedCh := make(chan string, 1)
	v, err := mgr.Create(Config{Ephemeral: true}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 11}, Callbacks{
		OnCrashed: func(_ uint64, fatal bool, msg string) {
			if fatal {
				crashedCh <- msg
			}
		},
	}, func(Config) (string, error) { return "/udf/init-fail", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()

	be.drainMain()

	select {
	case msg := <-crashedCh:
		if !strings.Contains(msg, "CreateUnderlayVisual") {
			t.Fatalf("unexpected crash msg: %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("expected fatal OnCrashed on CreateUnderlayVisual failure")
	}

	ctrl := be.createdCtrls[0]
	if ctrl.teardownCnt != 1 {
		t.Fatalf("ctrl.teardownCnt = %d, want exactly 1 (no double release)", ctrl.teardownCnt)
	}
	if ctrl.uiaRegistered != 0 {
		t.Fatalf("UIA should not be registered after CreateUnderlayVisual failure, got %d", ctrl.uiaRegistered)
	}
	// Ephemeral env must have started draining (ReleaseNonExitRefs called).
	be.drainMain()
	env := be.createdEnvs[0]
	if env.releaseNonExitCnt != 1 {
		t.Fatalf("ephemeral env ReleaseNonExitRefs = %d, want 1", env.releaseNonExitCnt)
	}
}

func TestWV2MandatorySecurityHandlerFailClosed(t *testing.T) {
	const hwnd uintptr = 0x1006
	RegisterDCompHost(hwnd, newMockDCompHost(0x9006))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	be.nextCtrlSetup = func(c *fakeWV2Ctrl) {
		c.setupErr = errors.New("mandatory WebResourceRequested filter failed")
	}
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	crashedCh := make(chan string, 1)
	v, err := mgr.Create(Config{Restricted: true}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 1}, Callbacks{
		OnCrashed: func(_ uint64, fatal bool, msg string) {
			if fatal {
				crashedCh <- msg
			}
		},
	}, func(Config) (string, error) { return "/udf/sec-fail", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()

	be.drainMain()

	select {
	case msg := <-crashedCh:
		if !strings.Contains(msg, "WebResourceRequested") {
			t.Fatalf("unexpected msg: %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("expected fail-closed OnCrashed")
	}
	if v.Presentable() {
		t.Fatal("view must not become presentable when mandatory handler fails")
	}
	if be.createdCtrls[0].teardownCnt != 1 {
		t.Fatalf("teardownCnt = %d, want 1", be.createdCtrls[0].teardownCnt)
	}
}

func TestWV2EnvWaiterCoalescingAndDeadEnvEviction(t *testing.T) {
	const hwnd uintptr = 0x1007
	RegisterDCompHost(hwnd, newMockDCompHost(0x9007))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	resolve := func(Config) (string, error) { return "/udf/shared", nil }
	v1, err := mgr.Create(Config{StoreID: "s"}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 1}, Callbacks{}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	defer v1.Close()

	v2, err := mgr.Create(Config{StoreID: "s"}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 2}, Callbacks{}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	defer v2.Close()

	be.drainMain()
	// Concurrent waiters on the same UDF key MUST coalesce into ONE StartCreateEnvironment call!
	if be.envCreateCalls != 1 {
		t.Fatalf("envCreateCalls = %d, want 1 (coalesced)", be.envCreateCalls)
	}

	// Complete the single environment -> BOTH views become ready.
	be.RunMain(func() { be.pendingEnvs[0](nil, nil) })
	be.drainMain()
	if !v1.Presentable() || !v2.Presentable() {
		t.Fatalf("expected both coalesced views presentable: v1=%v v2=%v", v1.Presentable(), v2.Presentable())
	}

	// Browser process exits -> evicts dead env from mgr.envs; next Create starts a fresh env!
	be.RunMain(func() { v1.handleProcessFailedMain(wv2ProcessFailedBrowserExited) })
	be.drainMain()

	v3, err := mgr.Create(Config{StoreID: "s"}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 3}, Callbacks{}, resolve)
	if err != nil {
		t.Fatal(err)
	}
	defer v3.Close()
	be.drainMain()

	if be.envCreateCalls != 2 {
		t.Fatalf("envCreateCalls after dead env eviction = %d, want 2", be.envCreateCalls)
	}
}

func TestWV2ProcessFailedKinds(t *testing.T) {
	const hwnd uintptr = 0x1008
	RegisterDCompHost(hwnd, newMockDCompHost(0x9008))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	type crashEv struct {
		fatal bool
		msg   string
	}
	crashes := make(chan crashEv, 4)
	errs := make(chan string, 4)

	v, err := mgr.Create(Config{}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 1}, Callbacks{
		OnCrashed: func(_ uint64, fatal bool, msg string) { crashes <- crashEv{fatal, msg} },
		OnError:   func(_ uint64, msg string) { errs <- msg },
	}, func(Config) (string, error) { return "/udf/proc-fail", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	v.SetVisible(true)
	be.drainMain()

	if !v.Presentable() {
		t.Fatal("expected ready view presentable")
	}

	// 1. GPU / subframe / utility exits MUST be ignored (keep presentable & visible).
	be.RunMain(func() {
		v.handleProcessFailedMain(wv2ProcessFailedGPUExited)
		v.handleProcessFailedMain(wv2ProcessFailedFrameRenderExited)
		v.handleProcessFailedMain(wv2ProcessFailedUtilityExited)
	})
	if !v.Presentable() {
		t.Fatal("recoverable GPU/subframe/utility exit blanked view")
	}

	// 2. RENDER_PROCESS_UNRESPONSIVE emits OnError only, keeps view presentable.
	be.RunMain(func() { v.handleProcessFailedMain(wv2ProcessFailedRenderUnresponsive) })
	select {
	case msg := <-errs:
		if !strings.Contains(msg, "unresponsive") {
			t.Fatalf("unexpected unresponsive error: %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("expected OnError for RENDER_PROCESS_UNRESPONSIVE")
	}
	if !v.Presentable() {
		t.Fatal("unresponsive renderer blanked view")
	}

	// 3. RENDER_PROCESS_EXITED hides view, emits fatal=false, reloads once, and restores on NavigationCompleted.
	be.RunMain(func() { v.handleProcessFailedMain(wv2ProcessFailedRenderExited) })
	if v.Presentable() {
		t.Fatal("expected Presentable() == false while renderer recovers")
	}
	select {
	case c := <-crashes:
		if c.fatal {
			t.Fatalf("RENDER_PROCESS_EXITED reported fatal=true, want false")
		}
	case <-time.After(time.Second):
		t.Fatal("expected non-fatal OnCrashed for RENDER_PROCESS_EXITED")
	}
	if be.createdCtrls[0].reloadCnt != 1 {
		t.Fatalf("expected 1 Reload() after renderer exit, got %d", be.createdCtrls[0].reloadCnt)
	}
	// Successful NavigationCompleted restores Presentable() == true!
	be.RunMain(func() { v.handleNavigationCompleted(true, 0) })
	if !v.Presentable() {
		t.Fatal("expected Presentable() == true after renderer recovery NavigationCompleted")
	}

	// 4. BROWSER_PROCESS_EXITED marks not presentable and emits fatal=true.
	be.RunMain(func() { v.handleProcessFailedMain(wv2ProcessFailedBrowserExited) })
	if v.Presentable() {
		t.Fatal("expected Presentable() == false after BROWSER_PROCESS_EXITED")
	}
	select {
	case c := <-crashes:
		if !c.fatal {
			t.Fatal("BROWSER_PROCESS_EXITED reported fatal=false, want true")
		}
	case <-time.After(time.Second):
		t.Fatal("expected fatal OnCrashed for BROWSER_PROCESS_EXITED")
	}
}

func TestWV2BrowserProcessExitedRetainsEnv5UntilExit(t *testing.T) {
	const hwnd uintptr = 0x1009
	RegisterDCompHost(hwnd, newMockDCompHost(0x9009))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	mgr.envExitTimeout = 5 * time.Second
	t.Cleanup(mgr.closeManager)

	v, err := mgr.Create(Config{Ephemeral: true}, HostTarget{WindowHandle: hwnd, Scale: 1}, Callbacks{}, func(Config) (string, error) {
		return "/tmp/ggui-wv2-ephemeral-test", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	be.drainMain()

	env := be.createdEnvs[0]
	v.Close()
	be.drainMain()

	// After Close, env/env3/env10 are released so browser can exit, while env5
	// stays alive waiting for BrowserProcessExited (FinishCleanup NOT called yet!).
	if env.releaseNonExitCnt != 1 {
		t.Fatalf("ReleaseNonExitRefs = %d, want 1", env.releaseNonExitCnt)
	}
	if env.finishCleanupCnt != 0 {
		t.Fatalf("FinishCleanup called prematurely before BrowserProcessExited")
	}

	// BrowserProcessExited fires -> FinishCleanup + RemoveDir run!
	be.RunMain(func() { env.onBrowserExited() })
	be.drainMain()
	if env.finishCleanupCnt != 1 {
		t.Fatalf("FinishCleanup = %d, want 1 after BrowserProcessExited", env.finishCleanupCnt)
	}
	select {
	case dir := <-be.removedCh:
		if dir != "/tmp/ggui-wv2-ephemeral-test" {
			t.Fatalf("removed dir = %q", dir)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ephemeral UDF directory removal")
	}
}

func TestWV2DCompHostRemovedDetachesBeforeDisposeAndRebinds(t *testing.T) {
	const hwnd uintptr = 0x100A
	h1 := newMockDCompHost(0x900A)
	RegisterDCompHost(hwnd, h1)
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	var invalidates atomic.Int32
	v, err := mgr.Create(Config{}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 1}, Callbacks{
		OnInvalidate: func(uint64) { invalidates.Add(1) },
	}, func(Config) (string, error) { return "/udf/dcomp-detach", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	v.SetBounds(image.Rect(0, 0, 100, 100), image.Rect(0, 0, 100, 100), 1)
	v.SetVisible(true)
	be.drainMain()

	if len(h1.visuals) != 1 {
		t.Fatalf("expected 1 visual on h1, got %d", len(h1.visuals))
	}

	// Simulate wdfx.(*surface).Release() calling UnregisterDCompHostIf BEFORE Dispose().
	UnregisterDCompHostIf(hwnd, h1)
	if len(h1.visuals) != 0 {
		t.Fatalf("visual not detached from h1 synchronously before Dispose: visuals=%d", len(h1.visuals))
	}
	if v.Presentable() {
		t.Fatal("view stayed presentable after DCompHost removal")
	}

	// Register replacement DCompHost h2 -> next SetVisible/SetBounds rebinds automatically!
	h2 := newMockDCompHost(0x900B)
	RegisterDCompHost(hwnd, h2)
	v.SetVisible(true)
	be.drainMain()

	if len(h2.visuals) != 1 {
		t.Fatalf("expected view to rebind visual onto h2, got %d visuals", len(h2.visuals))
	}
	if !v.Presentable() {
		t.Fatal("expected view to become presentable again after rebinding to h2")
	}
}

func TestWV2PointerWheelCursorAndAcceleratorKeyMapping(t *testing.T) {
	// 1. Pointer mapping: double-click, MK flags, physical scaling, focus on click, WM_MOUSELEAVE.
	down, ok := mapPointerInputToWV2(PointerInput{
		Kind:       PointerDown,
		X:          10.5,
		Y:          20.5,
		Button:     PointerButtonLeft,
		Buttons:    PointerButtonLeft.Mask(),
		ClickCount: 2,
		Mods:       ggwd.Mods{Ctrl: true, Shift: true},
	}, 2.0)
	if !ok {
		t.Fatal("mapPointerInputToWV2 failed for left double-click")
	}
	if down.Kind != WV2MouseEventLeftDoubleClick || !down.Focus {
		t.Fatalf("got kind=%d focus=%v, want LeftDoubleClick + focus=true", down.Kind, down.Focus)
	}
	if down.Point != image.Pt(21, 41) {
		t.Fatalf("scaled point = %v, want (21,41)", down.Point)
	}
	wantVK := wv2MKLeftButton | wv2MKControl | wv2MKShift
	if down.VirtualKeys != wantVK {
		t.Fatalf("vkeys = 0x%x, want 0x%x", down.VirtualKeys, wantVK)
	}

	leave, ok := mapPointerInputToWV2(PointerInput{Kind: PointerLeave, X: 5, Y: 5}, 1.0)
	if !ok || leave.Kind != WV2MouseEventLeave || leave.Focus {
		t.Fatalf("unexpected leave mapping: %+v ok=%v", leave, ok)
	}

	// 2. Wheel mapping: unshifted signed delta directly in MouseData (100px = 120 WHEEL_DELTA).
	wheels := mapWheelInputToWV2(WheelInput{X: 10, Y: 20, DeltaX: 100, DeltaY: 100}, 1.0)
	if len(wheels) != 2 {
		t.Fatalf("expected 2 wheel events, got %d", len(wheels))
	}
	// DeltaY=+100 (scroll down) -> WM_MOUSEWHEEL delta = -120 (unshifted!)
	if wheels[0].Kind != WV2MouseEventWheel || int32(wheels[0].MouseData) != -120 {
		t.Fatalf("vertical wheel = %+v (signed %d), want kind=%d delta=-120", wheels[0], int32(wheels[0].MouseData), WV2MouseEventWheel)
	}
	// DeltaX=+100 (scroll right) -> WM_MOUSEHWHEEL delta = +120 (unshifted!)
	if wheels[1].Kind != WV2MouseEventHorizontalWheel || int32(wheels[1].MouseData) != 120 {
		t.Fatalf("horizontal wheel = %+v (signed %d), want kind=%d delta=+120", wheels[1], int32(wheels[1].MouseData), WV2MouseEventHorizontalWheel)
	}

	// 3. Cursor ID mapping.
	if got := mapWin32CursorIDToShape(idcHand); got != ggwd.CursorShapePointer {
		t.Errorf("IDC_HAND -> %v, want CursorShapePointer", got)
	}
	if got := mapWin32CursorIDToShape(idcIBeam); got != ggwd.CursorShapeText {
		t.Errorf("IDC_IBEAM -> %v, want CursorShapeText", got)
	}
	if got := mapWin32CursorIDToShape(idcNo); got != ggwd.CursorShapeNotAllowed {
		t.Errorf("IDC_NO -> %v, want CursorShapeNotAllowed", got)
	}

	// 4. Virtual-Key mapping: KeyA == 0 MUST work and unmapped VK MUST return ok=false!
	if k, ok := translateWin32VirtualKey('A'); !ok || k != ggwd.KeyA {
		t.Fatalf("VK 'A' -> (%v, %v), want (KeyA, true)", k, ok)
	}
	if _, ok := translateWin32VirtualKey(0xFF); ok {
		t.Fatal("unmapped VK 0xFF returned ok=true (would masquerade as KeyA)")
	}
}

func TestWV2OffSTACustomSchemeDeferralAndPanicRecovery(t *testing.T) {
	type result struct {
		status  int
		reason  string
		headers string
		body    string
	}
	gotCh := make(chan result, 2)

	// 1. Normal handler runs off-STA and returns sanitized headers + body.
	req, _ := http.NewRequest(http.MethodPost, "app://test/item", strings.NewReader("hello"))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json\r\nX-Evil: 1")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	dispatchCustomSchemeOffSTA(func(fn func()) { fn() }, handler, req, func(status int, reason, headers string, body []byte) {
		gotCh <- result{status, reason, headers, string(body)}
	})
	r1 := <-gotCh
	if r1.status != http.StatusCreated || r1.body != `{"ok":true}` || strings.Contains(r1.headers, "\r\nX-Evil:") {
		t.Fatalf("unexpected normal custom scheme result: %+v", r1)
	}

	// 2. Panicking handler recovers cleanly to 500 Internal Server Error.
	panicHandler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	dispatchCustomSchemeOffSTA(func(fn func()) { fn() }, panicHandler, req, func(status int, reason, headers string, body []byte) {
		gotCh <- result{status, reason, headers, string(body)}
	})
	r2 := <-gotCh
	if r2.status != http.StatusInternalServerError {
		t.Fatalf("panic handler status = %d, want 500", r2.status)
	}
}

func TestWV2EvalJSMainThreadFailFastAndOrderedCallbacksAndPopupCloseBinder(t *testing.T) {
	const hwnd uintptr = 0x100B
	RegisterDCompHost(hwnd, newMockDCompHost(0x900C))
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	var mu sync.Mutex
	var events []string
	allDone := make(chan struct{})
	v, err := mgr.Create(Config{}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 1}, Callbacks{
		OnLoading: func(_ uint64, loading bool) {
			mu.Lock()
			if loading {
				events = append(events, "load-start")
			} else {
				events = append(events, "load-end")
			}
			mu.Unlock()
		},
		OnURL: func(_ uint64, u string) {
			mu.Lock()
			events = append(events, "url:"+u)
			mu.Unlock()
		},
		OnTitle: func(_ uint64, title string) {
			mu.Lock()
			events = append(events, "title:"+title)
			if title == "done" {
				close(allDone)
			}
			mu.Unlock()
		},
	}, func(Config) (string, error) { return "/udf/ordered", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	be.drainMain()

	// EvalJS / Snapshot MUST fail fast if called on STA main thread!
	be.RunMain(func() {
		if _, err := v.EvalJS(context.Background(), "1+1"); err == nil {
			t.Error("EvalJS on STA main thread did not fail fast")
		}
		if _, err := v.Snapshot(context.Background()); err == nil {
			t.Error("Snapshot on STA main thread did not fail fast")
		}
	})

	// Ordered callback FIFO verification.
	be.RunMain(func() {
		v.handleNavigationStarting("https://a.example/", true)
		v.handleSourceChanged("https://a.example/")
		v.handleNavigationCompleted(true, 0)
		v.handleTitleChanged("done")
	})
	select {
	case <-allDone:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ordered callbacks")
	}
	mu.Lock()
	got := strings.Join(events, ",")
	mu.Unlock()
	if got != "load-start,url:https://a.example/,load-end,title:done" {
		t.Fatalf("callback order = %q, want strict FIFO", got)
	}

	// PopupCloseBinder: page closed BEFORE BindPopupClose fires fn immediately!
	be.RunMain(func() { v.handleWindowCloseRequested() })
	var boundCalled atomic.Bool
	v.BindPopupClose(func() { boundCalled.Store(true) })
	if !boundCalled.Load() {
		t.Fatal("BindPopupClose did not invoke fn immediately for already-closed popup")
	}
}

func TestWV2PopupDoesNotInstallDisposedDCompHost(t *testing.T) {
	const hwnd uintptr = 0x1099
	oldHost := newMockDCompHost(0x9091)
	newHost := newMockDCompHost(0x9092)
	RegisterDCompHost(hwnd, oldHost)
	t.Cleanup(func() { UnregisterDCompHost(hwnd) })

	be := newFakeWV2Backend()
	be.autoEnv = true
	be.autoCtrl = true
	mgr := newWV2Manager(be)
	t.Cleanup(mgr.closeManager)

	parent, err := mgr.Create(Config{StoreID: "popup-dcomp"}, HostTarget{WindowHandle: hwnd, Scale: 1, Generation: 1}, Callbacks{}, func(Config) (string, error) {
		return "/udf/popup-dcomp", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	be.drainMain()

	// Dispose oldHost and replace it with newHost while a popup controller is in flight.
	UnregisterDCompHost(hwnd)
	RegisterDCompHost(hwnd, newHost)
	oldHost.mu.Lock()
	oldVisualsBefore := len(oldHost.visuals)
	oldCommitsBefore := oldHost.commits
	oldHost.mu.Unlock()

	parent.mu.Lock()
	envEntry := parent.envEntry
	target := parent.target
	parent.mu.Unlock()
	envEntry.addViewRef()

	childCtrl := &fakeWV2Ctrl{}
	var child *wv2ViewState
	be.RunMain(func() {
		// Even if a stale oldHost snapshot were passed in, finishPopupMain must
		// replace it with the live registered host (newHost) and never touch oldHost.
		mgr.finishPopupMain(envEntry, childCtrl, Config{}, target, oldHost, func(c *wv2ViewState, initErr error) {
			if initErr != nil {
				t.Errorf("finishPopupMain failed: %v", initErr)
			}
			child = c
		})
	})
	if child == nil {
		t.Fatal("expected popup child view")
	}
	defer func() {
		child.Close()
		be.drainMain()
	}()

	oldHost.mu.Lock()
	oldVisualsAfter := len(oldHost.visuals)
	oldCommitsAfter := oldHost.commits
	oldHost.mu.Unlock()
	if oldVisualsAfter != oldVisualsBefore || oldCommitsAfter != oldCommitsBefore {
		t.Fatalf("popup touched disposed oldHost: visuals %d->%d commits %d->%d",
			oldVisualsBefore, oldVisualsAfter, oldCommitsBefore, oldCommitsAfter)
	}

	child.mu.Lock()
	gotHost := child.dcomp
	gotVisual := child.visual
	child.mu.Unlock()
	if gotHost != newHost || gotVisual == 0 {
		t.Fatalf("popup installed dcomp=%v visual=%#x, want newHost with non-zero visual", gotHost, gotVisual)
	}

	// Also verify when no live host is registered at all, popup installs dcomp=nil without touching oldHost.
	UnregisterDCompHost(hwnd)
	envEntry.addViewRef()
	childCtrl2 := &fakeWV2Ctrl{}
	var child2 *wv2ViewState
	be.RunMain(func() {
		mgr.finishPopupMain(envEntry, childCtrl2, Config{}, target, oldHost, func(c *wv2ViewState, initErr error) {
			if initErr != nil {
				t.Errorf("finishPopupMain (no host) failed: %v", initErr)
			}
			child2 = c
		})
	})
	if child2 == nil {
		t.Fatal("expected second popup child view")
	}
	defer func() {
		child2.Close()
		be.drainMain()
	}()
	child2.mu.Lock()
	gotHost2 := child2.dcomp
	child2.mu.Unlock()
	if gotHost2 != nil {
		t.Fatalf("popup with unregistered host installed dcomp=%v, want nil", gotHost2)
	}
}

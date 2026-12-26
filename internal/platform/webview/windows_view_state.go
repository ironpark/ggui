package webview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd"
)

// WebView2 COREWEBVIEW2_PROCESS_FAILED_KIND values (WebView2.h).
const (
	wv2ProcessFailedBrowserExited      uint32 = 0
	wv2ProcessFailedRenderExited       uint32 = 1
	wv2ProcessFailedRenderUnresponsive uint32 = 2
	wv2ProcessFailedFrameRenderExited  uint32 = 3
	wv2ProcessFailedUtilityExited      uint32 = 4
	wv2ProcessFailedSandboxHelper      uint32 = 5
	wv2ProcessFailedGPUExited          uint32 = 6
)

// wv2ViewLifecycleState tracks the async creation & lifetime of a WebView2 view.
type wv2ViewLifecycleState uint8

const (
	wv2StateCreating wv2ViewLifecycleState = iota
	wv2StateCtrlPending
	wv2StateReady
	wv2StateFailed
	wv2StateClosed
)

func (s wv2ViewLifecycleState) String() string {
	switch s {
	case wv2StateCreating:
		return "creating"
	case wv2StateCtrlPending:
		return "ctrlPending"
	case wv2StateReady:
		return "ready"
	case wv2StateFailed:
		return "failed"
	case wv2StateClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// wv2EnvState tracks the lifecycle of a cached or ephemeral WebView2 environment.
type wv2EnvState uint8

const (
	wv2EnvPending wv2EnvState = iota
	wv2EnvReady
	wv2EnvDead
)

// wv2EnvHandle is an opaque handle to a live WebView2 environment returned by
// wv2Backend.StartCreateEnvironment.
type wv2EnvHandle interface {
	// ReleaseNonExitRefs releases env/env3/env10 while keeping env5 + the
	// BrowserProcessExited handler alive until the browser process exits (or
	// the fallback timer fires). Called on STA main thread.
	ReleaseNonExitRefs()
	// FinishCleanup removes BrowserProcessExited (if registered) and releases
	// any remaining COM refs (including env5). Called on STA main thread.
	FinishCleanup()
}

// wv2ControllerHandle is an opaque handle to a live WebView2 composition
// controller + CoreWebView2 returned by wv2Backend.StartCreateController.
type wv2ControllerHandle interface {
	// SetupInit performs QI + settings + mandatory handler registration (and
	// optional AddScriptToExecuteOnDocumentCreated). When document-created
	// script registration is needed, it invokes onReady(err) asynchronously on
	// the STA main thread once registration completes; otherwise it invokes
	// onReady(err) synchronously before returning.
	//
	// SetupInit owns the controller: on failure, the caller MUST invoke Close
	// once via single-owner teardownMain().
	SetupInit(v *wv2ViewState, onReady func(err error))
	SetRootVisual(visual uintptr) error
	PutBounds(physBounds image.Rectangle) error
	PutIsVisible(visible bool) error
	PutParentWindow(hwnd uintptr) error
	NotifyParentWindowPositionChanged() error
	Navigate(rawURL string) error
	NavigateToString(html string) error
	Reload() error
	Stop() error
	GoBack() error
	GoForward() error
	PutZoomFactor(factor float64) error
	OpenDevTools() error
	MoveFocus() error
	BlurFocus(hostHWND uintptr)
	SendMouse(ev wv2MouseEvent) error
	EvalJS(script string, done func(jsonVal string, err error))
	CapturePreview(done func(img *image.RGBA, err error))
	RegisterUIA(hwnd uintptr, viewID uint64)
	UpdateUIA(hwnd uintptr, viewID uint64, physClip image.Rectangle, physVisibleRects []image.Rectangle, visible, focused bool)
	UnregisterUIA(hwnd uintptr, viewID uint64)
	// Teardown unregisters all event tokens in reverse order, closes the
	// controller, and releases all COM references. Idempotent.
	Teardown()
}

// wv2Backend abstracts the Windows COM/STA/Win32 operations so the entire
// async lifecycle, env coalescing, timeout, crash recovery, DComp teardown,
// and custom-scheme deferral state machine runs identically in portable tests
// on darwin/linux and on live Windows.
type wv2Backend interface {
	// PostMain schedules fn to run on the STA main thread without blocking the
	// caller, preserving FIFO order.
	PostMain(fn func())
	// RunMain executes fn synchronously on the STA main thread (inline if
	// already on STA main thread).
	RunMain(fn func())
	// IsMainThread reports whether the caller is currently on the STA main thread.
	IsMainThread() bool
	// EnsureSTA initializes COM STA (OleInitialize) on the main thread.
	EnsureSTA() error
	// StartCreateEnvironment starts async environment creation on the STA main
	// thread and calls done(env, err) once (guarded by sync.Once in the manager).
	// onBrowserExited is invoked on the STA main thread when the browser
	// process exits.
	StartCreateEnvironment(udfDir, browserArgs string, customSchemes []string, ephemeral bool, onBrowserExited func(), done func(env wv2EnvHandle, err error))
	// StartCreateController starts async composition controller creation on the
	// STA main thread and calls done(ctrl, err) once.
	StartCreateController(env wv2EnvHandle, hwnd uintptr, ephemeral bool, done func(ctrl wv2ControllerHandle, err error))
	// RemoveDir removes an ephemeral UDF directory off the STA thread.
	RemoveDir(path string)
}

// wv2EnvEntry tracks a shared (persistent) or isolated (ephemeral) WebView2
// environment, coalescing concurrent waiters and retaining env5 until
// BrowserProcessExited fires.
type wv2EnvEntry struct {
	mgr       *wv2Manager
	key       string // udfDir
	ephemeral bool

	mu              sync.Mutex
	state           wv2EnvState
	handle          wv2EnvHandle
	err             error
	waiters         []func(*wv2EnvEntry, error)
	activeRefs      int
	draining        bool
	cleanedUp       bool
	nonExitReleased bool
	exitTimer       *time.Timer
	createOnce      sync.Once
	exitOnce        sync.Once
}

func (e *wv2EnvEntry) addViewRef() {
	e.mu.Lock()
	e.activeRefs++
	e.mu.Unlock()
}

func (e *wv2EnvEntry) releaseViewRef() {
	e.mu.Lock()
	e.activeRefs--
	startDrain := e.ephemeral && e.activeRefs <= 0 && !e.draining && !e.cleanedUp
	if startDrain {
		e.draining = true
	}
	e.mu.Unlock()
	if !startDrain {
		return
	}
	// Release env/env3/env10 so the WebView2 browser process can exit, while
	// keeping env5 + BrowserProcessExited handler alive until the browser
	// process actually exits (with a fallback timer so cleanup never hangs).
	// Re-check cleanedUp/handle on the STA thread so a concurrent
	// finishEphemeralCleanup() that won the PostMain race never triggers
	// ReleaseNonExitRefs() after FinishCleanup().
	e.mgr.backend.PostMain(func() {
		e.mu.Lock()
		if e.cleanedUp || e.nonExitReleased || e.handle == nil {
			e.mu.Unlock()
			return
		}
		e.nonExitReleased = true
		h := e.handle
		e.mu.Unlock()
		h.ReleaseNonExitRefs()
	})
	timeout := e.mgr.envExitTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	e.mu.Lock()
	if !e.cleanedUp {
		e.exitTimer = time.AfterFunc(timeout, func() {
			e.finishEphemeralCleanup()
		})
	}
	e.mu.Unlock()
}

// onBrowserProcessExited is invoked on the STA main thread when WebView2's
// BrowserProcessExited event fires.
func (e *wv2EnvEntry) onBrowserProcessExited() {
	e.exitOnce.Do(func() {
		if !e.ephemeral {
			e.mgr.evictEnv(e)
			return
		}
		e.finishEphemeralCleanup()
	})
}

func (e *wv2EnvEntry) finishEphemeralCleanup() {
	e.mu.Lock()
	if e.cleanedUp {
		e.mu.Unlock()
		return
	}
	e.cleanedUp = true
	e.state = wv2EnvDead
	if e.exitTimer != nil {
		e.exitTimer.Stop()
		e.exitTimer = nil
	}
	handle := e.handle
	e.handle = nil
	dir := e.key
	e.mu.Unlock()

	if handle != nil {
		e.mgr.backend.PostMain(func() {
			handle.FinishCleanup()
			if dir != "" {
				go e.mgr.backend.RemoveDir(dir)
			}
		})
		return
	}
	if dir != "" {
		go e.mgr.backend.RemoveDir(dir)
	}
}

// orderedCallbackQueue executes view callbacks in strict FIFO order on a single
// dedicated goroutine without ever blocking the STA main thread.
type orderedCallbackQueue struct {
	mu       sync.Mutex
	cond     *sync.Cond
	queue    []func()
	closed   bool
	draining bool
	done     chan struct{}
}

func newOrderedCallbackQueue() *orderedCallbackQueue {
	q := &orderedCallbackQueue{
		done: make(chan struct{}),
	}
	q.cond = sync.NewCond(&q.mu)
	go q.run()
	return q
}

func (q *orderedCallbackQueue) enqueue(fn func()) {
	if fn == nil {
		return
	}
	q.mu.Lock()
	if q.closed || q.draining {
		q.mu.Unlock()
		return
	}
	q.queue = append(q.queue, fn)
	q.cond.Signal()
	q.mu.Unlock()
}

func (q *orderedCallbackQueue) stop() {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.closed = true
	q.queue = nil
	q.cond.Broadcast()
	q.mu.Unlock()
}

func (q *orderedCallbackQueue) stopAfterDrain() {
	q.mu.Lock()
	if q.closed || q.draining {
		q.mu.Unlock()
		return
	}
	q.draining = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

func (q *orderedCallbackQueue) run() {
	defer close(q.done)
	for {
		q.mu.Lock()
		for len(q.queue) == 0 && !q.closed && !q.draining {
			q.cond.Wait()
		}
		if q.closed || (q.draining && len(q.queue) == 0) {
			q.mu.Unlock()
			return
		}
		fn := q.queue[0]
		q.queue[0] = nil
		q.queue = q.queue[1:]
		if len(q.queue) == 0 {
			q.queue = nil
		}
		q.mu.Unlock()
		fn()
	}
}

// wv2Manager coordinates environments, active views, DComp host-gone listeners,
// and async view creation for the Windows WebView2 driver.
type wv2Manager struct {
	backend        wv2Backend
	createTimeout  time.Duration
	evalTimeout    time.Duration
	captureTimeout time.Duration
	envExitTimeout time.Duration
	readyWaitCap   time.Duration

	nextViewID atomic.Uint64

	mu    sync.Mutex
	envs  map[string]*wv2EnvEntry
	views map[uint64]*wv2ViewState

	unsubDComp func()
}

func newWV2Manager(backend wv2Backend) *wv2Manager {
	m := &wv2Manager{
		backend:        backend,
		createTimeout:  15 * time.Second,
		evalTimeout:    10 * time.Second,
		captureTimeout: 10 * time.Second,
		envExitTimeout: 10 * time.Second,
		readyWaitCap:   30 * time.Second,
		envs:           make(map[string]*wv2EnvEntry),
		views:          make(map[uint64]*wv2ViewState),
	}
	m.unsubDComp = OnDCompHostRemoved(m.onDCompHostRemoved)
	return m
}

func (m *wv2Manager) closeManager() {
	if m.unsubDComp != nil {
		m.unsubDComp()
	}
}

func (m *wv2Manager) registerView(v *wv2ViewState) {
	m.mu.Lock()
	m.views[v.id] = v
	m.mu.Unlock()
}

func (m *wv2Manager) unregisterView(id uint64) {
	m.mu.Lock()
	delete(m.views, id)
	m.mu.Unlock()
}

func (m *wv2Manager) onDCompHostRemoved(hwnd uintptr, removed DCompHost) {
	m.mu.Lock()
	var affected []*wv2ViewState
	for _, v := range m.views {
		v.mu.Lock()
		match := v.dcomp == removed && (hwnd == 0 || v.target.WindowHandle == hwnd) && v.state != wv2StateClosed
		v.mu.Unlock()
		if match {
			affected = append(affected, v)
		}
	}
	m.mu.Unlock()
	if len(affected) == 0 {
		return
	}
	// Detach synchronously on the STA main thread BEFORE wdfx calls s.hs.Dispose().
	m.backend.RunMain(func() {
		for _, v := range affected {
			v.detachDCompMain(removed)
		}
	})
}

// evictEnv compare-and-deletes entry from m.envs and marks it dead so future
// Create calls start a fresh browser environment.
func (m *wv2Manager) evictEnv(entry *wv2EnvEntry) {
	if entry == nil {
		return
	}
	var shouldClean bool
	entry.mu.Lock()
	if entry.state != wv2EnvDead {
		entry.state = wv2EnvDead
	}
	handle := entry.handle
	if !entry.cleanedUp && !entry.ephemeral {
		entry.cleanedUp = true
		entry.handle = nil
		shouldClean = true
	}
	entry.mu.Unlock()

	m.mu.Lock()
	if m.envs[entry.key] == entry {
		delete(m.envs, entry.key)
	}
	m.mu.Unlock()

	if shouldClean && handle != nil {
		m.backend.PostMain(func() {
			handle.FinishCleanup()
		})
	}
}

// acquireEnvAsync obtains or creates an environment for (udfDir, browserArgs,
// customSchemes, ephemeral) on the STA main thread, coalescing concurrent
// waiters for the same persistent UDF key. Must be called on the STA main thread.
func (m *wv2Manager) acquireEnvMain(udfDir, browserArgs string, customSchemes []string, ephemeral bool, cb func(*wv2EnvEntry, error)) {
	if !ephemeral {
		m.mu.Lock()
		if existing, ok := m.envs[udfDir]; ok {
			existing.mu.Lock()
			st := existing.state
			switch st {
			case wv2EnvReady:
				existing.mu.Unlock()
				m.mu.Unlock()
				cb(existing, nil)
				return
			case wv2EnvPending:
				existing.waiters = append(existing.waiters, cb)
				existing.mu.Unlock()
				m.mu.Unlock()
				return
			case wv2EnvDead:
				// Evict stale dead entry and create a fresh one below.
				delete(m.envs, udfDir)
				existing.mu.Unlock()
			}
		}
		entry := &wv2EnvEntry{
			mgr:       m,
			key:       udfDir,
			ephemeral: false,
			state:     wv2EnvPending,
			waiters:   []func(*wv2EnvEntry, error){cb},
		}
		m.envs[udfDir] = entry
		m.mu.Unlock()
		m.startEnvCreationMain(entry, browserArgs, customSchemes)
		return
	}

	entry := &wv2EnvEntry{
		mgr:       m,
		key:       udfDir,
		ephemeral: true,
		state:     wv2EnvPending,
		waiters:   []func(*wv2EnvEntry, error){cb},
	}
	m.startEnvCreationMain(entry, browserArgs, customSchemes)
}

func (m *wv2Manager) startEnvCreationMain(entry *wv2EnvEntry, browserArgs string, customSchemes []string) {
	m.backend.StartCreateEnvironment(
		entry.key,
		browserArgs,
		customSchemes,
		entry.ephemeral,
		entry.onBrowserProcessExited,
		func(handle wv2EnvHandle, err error) {
			entry.createOnce.Do(func() {
				entry.mu.Lock()
				waiters := entry.waiters
				entry.waiters = nil
				if err != nil || handle == nil {
					if err == nil {
						err = errors.New("webview: nil WebView2 environment")
					}
					entry.state = wv2EnvDead
					entry.err = err
					entry.mu.Unlock()
					if !entry.ephemeral {
						m.mu.Lock()
						if m.envs[entry.key] == entry {
							delete(m.envs, entry.key)
						}
						m.mu.Unlock()
					} else if entry.key != "" {
						go m.backend.RemoveDir(entry.key)
					}
					for _, w := range waiters {
						w(nil, err)
					}
					return
				}
				if entry.state == wv2EnvDead || entry.cleanedUp {
					entry.mu.Unlock()
					handle.FinishCleanup()
					if entry.ephemeral && entry.key != "" {
						go m.backend.RemoveDir(entry.key)
					}
					for _, w := range waiters {
						w(nil, errors.New("webview: environment closed"))
					}
					return
				}
				entry.handle = handle
				entry.state = wv2EnvReady
				entry.mu.Unlock()
				for _, w := range waiters {
					w(entry, nil)
				}
			})
		},
	)
}

// Create validates cfg synchronously and returns a pending *wv2ViewState
// immediately without blocking or pumping Win32 messages.
func (m *wv2Manager) Create(cfg Config, target HostTarget, cb Callbacks, resolveUDF func(Config) (string, error)) (*wv2ViewState, error) {
	if target.WindowHandle == 0 {
		return nil, ErrUnavailable
	}
	dcomp := LookupDCompHost(target.WindowHandle)
	if dcomp == nil || dcomp.DCompDevice() == 0 {
		return nil, ErrUnavailable
	}
	normSchemes, err := NormalizeCustomSchemes(cfg.CustomSchemes)
	if err != nil {
		return nil, err
	}
	cfg.CustomSchemes = normSchemes

	browserArgs, err := buildWebView2BrowserArgs(cfg)
	if err != nil {
		return nil, err
	}
	udfDir, err := resolveUDF(cfg)
	if err != nil {
		return nil, err
	}

	var schemeNames []string
	if len(cfg.CustomSchemes) > 0 {
		schemeNames = make([]string, 0, len(cfg.CustomSchemes))
		for k := range cfg.CustomSchemes {
			schemeNames = append(schemeNames, k)
		}
		sort.Strings(schemeNames)
	}

	v := newWV2ViewState(m, cfg, target, dcomp, cb)
	m.registerView(v)

	v.startCreateTimer()

	// Post async initialization to STA main thread WITHOUT blocking Create().
	m.backend.PostMain(func() {
		v.startCreateMain(udfDir, browserArgs, schemeNames)
	})
	return v, nil
}

// CreatePopup creates a child *wv2ViewState for a WebView2 NewWindowRequested
// popup, adopting an already-created controller on the STA main thread.
// Acquires an env ref before creation; caller must have acquired the ref via
// envEntry.addViewRef() BEFORE starting async controller creation and passes
// envRefHeld = true.
//
//lint:ignore U1000 called from windows.go on Windows builds
func (m *wv2Manager) finishPopupMain(
	envEntry *wv2EnvEntry,
	compCtrl wv2ControllerHandle,
	cfg Config,
	target HostTarget,
	dcomp DCompHost,
	onReady func(child *wv2ViewState, err error),
) {
	v := newWV2ViewState(m, cfg, target, dcomp, Callbacks{})
	v.envEntry = envEntry
	v.envRefHeld = true
	v.ctrlParentHWND = target.WindowHandle
	v.state = wv2StateCtrlPending
	m.registerView(v)

	// Re-verify the passed DCompHost against the live registry after registering
	// v for removal hooks so a disposed host removed concurrently before
	// registerView is never installed on the popup view.
	if dcomp != nil && target.WindowHandle != 0 {
		if cur := LookupDCompHost(target.WindowHandle); cur != dcomp {
			v.mu.Lock()
			if v.dcomp == dcomp {
				if cur != nil && cur.DCompDevice() != 0 {
					v.dcomp = cur
				} else {
					v.dcomp = nil
				}
			}
			v.mu.Unlock()
		}
	}

	v.finishInitMain(compCtrl, func(err error) {
		if err != nil {
			onReady(nil, err)
			return
		}
		onReady(v, nil)
	})
}

// wv2ViewState is the portable WebView2 view state machine implementing
// View, Presenter, PointerInputView, CursorView, WindowMoveView,
// VisibleRegionView, and PopupCloseBinder.
type wv2ViewState struct {
	id        uint64
	mgr       *wv2Manager
	cfg       Config
	authGuard *proxyAuthGuard
	cbQueue   *orderedCallbackQueue
	readyCh   chan struct{}

	mu    sync.Mutex
	state wv2ViewLifecycleState

	envEntry       *wv2EnvEntry
	envRefHeld     bool
	ctrl           wv2ControllerHandle
	ctrlParentHWND uintptr
	dcomp          DCompHost
	visual         uintptr

	target HostTarget
	cb     Callbacks

	// Desired state buffered while pending and kept up-to-date when ready.
	bounds           image.Rectangle
	clip             image.Rectangle
	scale            float64
	hasBounds        bool
	visible          bool
	hasVisible       bool
	visibleRegion    []image.Rectangle
	hasVisibleRegion bool
	zoom             float64
	hasZoom          bool
	wantFocus        bool
	focused          bool
	pendingURL       string
	hasPendingURL    bool
	pendingHTML      string
	pendingBase      string
	hasPendingH      bool
	stopped          bool

	// Replayable state for Reparent / PopupCloseBinder.
	lastURL      string
	lastTitle    string
	lastLoading  bool
	lastProgress float64
	lastCanBack  bool
	lastCanFwd   bool
	pageClosed   bool
	popupCloseFn func()
	popupFired   bool

	// Readiness & crash recovery state.
	presentable      atomic.Bool
	processFailed    bool
	renderRecovering bool
	fatalNotified    bool
	uiaRegistered    bool
	uiaHWND          uintptr
	failErr          error
	readyClosed      bool
	teardownDone     bool
	createTimer      *time.Timer
	visualSyncQueued bool
	cursorID         atomic.Uint32
}

var (
	_ View              = (*wv2ViewState)(nil)
	_ Presenter         = (*wv2ViewState)(nil)
	_ PointerInputView  = (*wv2ViewState)(nil)
	_ CursorView        = (*wv2ViewState)(nil)
	_ WindowMoveView    = (*wv2ViewState)(nil)
	_ VisibleRegionView = (*wv2ViewState)(nil)
	_ PopupCloseBinder  = (*wv2ViewState)(nil)
)

func newWV2ViewState(mgr *wv2Manager, cfg Config, target HostTarget, dcomp DCompHost, cb Callbacks) *wv2ViewState {
	scale := target.Scale
	if scale <= 0 {
		scale = 1
	}
	return &wv2ViewState{
		id:        mgr.nextViewID.Add(1),
		mgr:       mgr,
		cfg:       cfg,
		authGuard: newProxyAuthGuard(cfg),
		cbQueue:   newOrderedCallbackQueue(),
		readyCh:   make(chan struct{}),
		state:     wv2StateCreating,
		target:    target,
		dcomp:     dcomp,
		cb:        cb,
		scale:     scale,
	}
}

func (v *wv2ViewState) startCreateTimer() {
	timeout := v.mgr.createTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	v.mu.Lock()
	if v.state == wv2StateCreating || v.state == wv2StateCtrlPending {
		v.createTimer = time.AfterFunc(timeout, func() {
			v.mgr.backend.PostMain(func() {
				v.abortCreateMain(errors.New("webview: timed out creating WebView2 view"))
			})
		})
	}
	v.mu.Unlock()
}

func (v *wv2ViewState) stopCreateTimerLocked() {
	if v.createTimer != nil {
		v.createTimer.Stop()
		v.createTimer = nil
	}
}

func (v *wv2ViewState) closeReadyChLocked() {
	if !v.readyClosed {
		v.readyClosed = true
		close(v.readyCh)
	}
}

func (v *wv2ViewState) startCreateMain(udfDir, browserArgs string, customSchemes []string) {
	v.mu.Lock()
	if v.state != wv2StateCreating {
		v.mu.Unlock()
		return
	}
	v.mu.Unlock()

	if err := v.mgr.backend.EnsureSTA(); err != nil {
		v.abortCreateMain(err)
		return
	}

	v.mgr.acquireEnvMain(udfDir, browserArgs, customSchemes, v.cfg.Ephemeral, func(entry *wv2EnvEntry, err error) {
		if err != nil || entry == nil {
			if err == nil {
				err = errors.New("webview: failed to acquire WebView2 environment")
			}
			v.abortCreateMain(err)
			return
		}
		v.mu.Lock()
		if v.state != wv2StateCreating {
			v.mu.Unlock()
			// If ephemeral env was just created for a view that already closed/timed out,
			// release it cleanly.
			if entry.ephemeral {
				entry.addViewRef()
				entry.releaseViewRef()
			}
			return
		}
		v.state = wv2StateCtrlPending
		v.envEntry = entry
		v.envRefHeld = true
		entry.addViewRef()
		hwnd := v.target.WindowHandle
		v.ctrlParentHWND = hwnd
		entry.mu.Lock()
		handle := entry.handle
		envDead := entry.state == wv2EnvDead || entry.cleanedUp
		entry.mu.Unlock()
		v.mu.Unlock()
		if envDead || handle == nil {
			v.abortCreateMain(errors.New("webview: WebView2 environment exited before controller creation"))
			return
		}

		var ctrlOnce sync.Once
		v.mgr.backend.StartCreateController(handle, hwnd, v.cfg.Ephemeral, func(ctrl wv2ControllerHandle, cErr error) {
			ctrlOnce.Do(func() {
				if cErr != nil || ctrl == nil {
					if cErr == nil {
						cErr = errors.New("webview: nil WebView2 composition controller")
					}
					v.abortCreateMain(cErr)
					return
				}
				v.finishInitMain(ctrl, nil)
			})
		})
	})
}

// finishInitMain takes SOLE OWNERSHIP of ctrl on entry. Any error runs one
// idempotent teardownMain() and reports OnCrashed(gen, true, err) (unless the
// view was already closed).
func (v *wv2ViewState) finishInitMain(ctrl wv2ControllerHandle, onDone func(error)) {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		if ctrl != nil {
			ctrl.Teardown()
		}
		if onDone != nil {
			onDone(errors.New("webview: view closed"))
		}
		return
	}
	v.ctrl = ctrl
	v.mu.Unlock()

	var readyOnce sync.Once
	ctrl.SetupInit(v, func(setupErr error) {
		readyOnce.Do(func() {
			if setupErr != nil {
				v.abortCreateMain(setupErr)
				if onDone != nil {
					onDone(setupErr)
				}
				return
			}
			v.completeReadyMain(onDone)
		})
	})
}

func (v *wv2ViewState) completeReadyMain(onDone func(error)) {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed || v.ctrl == nil {
		v.mu.Unlock()
		v.teardownMain()
		if onDone != nil {
			onDone(errors.New("webview: view closed"))
		}
		return
	}
	ctrl := v.ctrl
	ctrlParentHWND := v.ctrlParentHWND
	target := v.target
	dcomp := v.dcomp
	if dcomp == nil && target.WindowHandle != 0 {
		dcomp = LookupDCompHost(target.WindowHandle)
		v.dcomp = dcomp
	}
	b := v.bounds
	c := v.clip
	s := v.scale
	visNow := v.visible
	v.mu.Unlock()

	if target.WindowHandle != 0 && target.WindowHandle != ctrlParentHWND {
		_ = ctrl.PutParentWindow(target.WindowHandle)
		_ = ctrl.NotifyParentWindowPositionChanged()
		v.mu.Lock()
		v.ctrlParentHWND = target.WindowHandle
		v.mu.Unlock()
	}

	// Create underlay visual HIDDEN, bind RootVisualTarget, apply full client
	// physBounds, and commit once.
	var visual uintptr
	if dcomp != nil {
		vis, err := dcomp.CreateUnderlayVisual()
		if err != nil {
			err = fmt.Errorf("webview: CreateUnderlayVisual: %w", err)
			v.abortCreateMain(err)
			if onDone != nil {
				onDone(err)
			}
			return
		}
		visual = vis
		v.mu.Lock()
		v.visual = visual
		v.mu.Unlock()

		if err := ctrl.SetRootVisual(visual); err != nil {
			v.abortCreateMain(err)
			if onDone != nil {
				onDone(err)
			}
			return
		}
		physBounds := scaleRectToPhys(b, s)
		physClip := scaleRectToPhys(c, s)
		if !physBounds.Empty() {
			_ = ctrl.PutBounds(physBounds)
		}
		if err := dcomp.SetUnderlayVisualBounds(visual, physBounds, physClip, visNow); err != nil {
			v.abortCreateMain(err)
			if onDone != nil {
				onDone(err)
			}
			return
		}
		_ = ctrl.PutIsVisible(visNow)
		if err := dcomp.CommitDComp(); err != nil {
			v.abortCreateMain(err)
			if onDone != nil {
				onDone(err)
			}
			return
		}
	}

	if target.WindowHandle != 0 {
		ctrl.RegisterUIA(target.WindowHandle, v.id)
		v.mu.Lock()
		v.uiaRegistered = true
		v.uiaHWND = target.WindowHandle
		v.mu.Unlock()
	}

	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		v.teardownMain()
		if onDone != nil {
			onDone(errors.New("webview: view closed"))
		}
		return
	}
	v.stopCreateTimerLocked()
	v.state = wv2StateReady
	v.presentable.Store(v.dcomp != nil && v.visual != 0 && !v.processFailed && !v.renderRecovering)
	v.closeReadyChLocked()

	// Snapshot buffered desired state for replay.
	hasZoom := v.hasZoom
	zoom := v.zoom
	wantFocus := v.wantFocus
	hasPendingURL := v.hasPendingURL
	pendingURL := v.pendingURL
	hasPendingH := v.hasPendingH
	pendingHTML := v.pendingHTML
	stopped := v.stopped
	initialURL := v.cfg.InitialURL
	v.hasPendingURL = false
	v.pendingURL = ""
	v.hasPendingH = false
	v.pendingHTML = ""
	v.pendingBase = ""
	cb := v.cb
	gen := v.target.Generation
	v.mu.Unlock()

	v.syncUIAMain()

	if hasZoom && zoom > 0 {
		_ = ctrl.PutZoomFactor(zoom)
	}
	if wantFocus {
		_ = ctrl.MoveFocus()
	}

	// Replay buffered navigation (or InitialURL if not superseded or stopped).
	if !stopped {
		switch {
		case hasPendingH:
			_ = ctrl.NavigateToString(pendingHTML)
		case hasPendingURL:
			_ = ctrl.Navigate(pendingURL)
		case initialURL != "" && evaluateWebViewNavigation(v.cfg, initialURL, true, false):
			_ = ctrl.Navigate(initialURL)
		}
	}

	if onDone != nil {
		onDone(nil)
	}
	if cb.OnInvalidate != nil {
		cb.OnInvalidate(gen)
	}
}

// abortCreateMain transitions a pending view to failed, tears down all owned
// resources once, and notifies OnCrashed(gen, true, msg).
func (v *wv2ViewState) abortCreateMain(err error) {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed || v.state == wv2StateReady {
		v.mu.Unlock()
		return
	}
	v.state = wv2StateFailed
	v.failErr = err
	v.presentable.Store(false)
	v.stopCreateTimerLocked()
	v.closeReadyChLocked()
	notifyFatal := !v.fatalNotified
	if notifyFatal {
		v.fatalNotified = true
	}
	cb := v.cb
	gen := v.target.Generation
	v.mu.Unlock()

	v.teardownMain()

	msg := "webview: WebView2 initialization failed"
	if err != nil {
		msg = err.Error()
	}
	if notifyFatal && cb.OnCrashed != nil {
		v.cbQueue.enqueue(func() {
			cb.OnCrashed(gen, true, msg)
		})
	}
	v.cbQueue.stopAfterDrain()
}

// teardownMain is the single idempotent owner cleanup routine called on the STA
// main thread for Close(), init failure, and timeout.
func (v *wv2ViewState) teardownMain() {
	v.mu.Lock()
	if v.teardownDone {
		v.mu.Unlock()
		return
	}
	v.teardownDone = true
	v.presentable.Store(false)
	v.stopCreateTimerLocked()
	v.closeReadyChLocked()
	uiaReg := v.uiaRegistered
	uiaHWND := v.uiaHWND
	dcomp := v.dcomp
	visual := v.visual
	ctrl := v.ctrl
	envEntry := v.envEntry
	releaseEnv := v.envRefHeld
	v.uiaRegistered = false
	v.uiaHWND = 0
	v.dcomp = nil
	v.visual = 0
	v.ctrl = nil
	v.envRefHeld = false
	v.mu.Unlock()

	v.mgr.unregisterView(v.id)

	if ctrl != nil && uiaReg && uiaHWND != 0 {
		ctrl.UnregisterUIA(uiaHWND, v.id)
	}
	if ctrl != nil && visual != 0 {
		_ = ctrl.SetRootVisual(0)
	}
	if dcomp != nil && visual != 0 {
		dcomp.RemoveUnderlayVisual(visual)
		_ = dcomp.CommitDComp()
	}
	if ctrl != nil {
		ctrl.Teardown()
	}
	if releaseEnv && envEntry != nil {
		envEntry.releaseViewRef()
	}
}

// detachDCompMain detaches this view's underlay visual from removed on the STA
// main thread BEFORE wdfx disposes the DX12 surface.
func (v *wv2ViewState) detachDCompMain(removed DCompHost) {
	v.mu.Lock()
	if v.dcomp != removed || v.state == wv2StateClosed {
		v.mu.Unlock()
		return
	}
	visual := v.visual
	ctrl := v.ctrl
	v.visual = 0
	v.dcomp = nil
	wasPresentable := v.presentable.Swap(false)
	cb := v.cb
	gen := v.target.Generation
	v.mu.Unlock()

	if ctrl != nil {
		_ = ctrl.SetRootVisual(0)
	}
	if removed != nil && visual != 0 {
		removed.RemoveUnderlayVisual(visual)
		_ = removed.CommitDComp()
	}
	v.syncUIAMain()
	if wasPresentable && cb.OnInvalidate != nil {
		cb.OnInvalidate(gen)
	}
}

// --- Event hooks invoked by wv2ControllerHandle on the STA main thread ---

func (v *wv2ViewState) isClosedOrFailed() bool {
	v.mu.Lock()
	st := v.state
	v.mu.Unlock()
	return st == wv2StateClosed || st == wv2StateFailed
}

//lint:ignore U1000 called from windows.go on Windows builds
func (v *wv2ViewState) snapshotCallbacks() (Callbacks, uint64) {
	v.mu.Lock()
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()
	return cb, gen
}

func (v *wv2ViewState) handleNavigationStarting(rawURL string, isMainFrame bool) (cancel bool) {
	if v.isClosedOrFailed() {
		return true
	}
	if !evaluateWebViewNavigation(v.cfg, rawURL, isMainFrame, false) {
		return true
	}
	if isMainFrame {
		v.mu.Lock()
		v.lastLoading = true
		v.lastProgress = 0.1
		cb, gen := v.cb, v.target.Generation
		v.mu.Unlock()
		v.cbQueue.enqueue(func() {
			if cb.OnLoading != nil {
				cb.OnLoading(gen, true)
			}
			if cb.OnProgress != nil {
				cb.OnProgress(gen, 0.1)
			}
		})
	}
	return false
}

func (v *wv2ViewState) handleNavigationCompleted(success bool, errStatus uint32) {
	if v.isClosedOrFailed() {
		return
	}
	var restoredPresentable bool
	v.mu.Lock()
	v.lastLoading = false
	if success {
		v.lastProgress = 1.0
		if v.renderRecovering && !v.processFailed && v.state == wv2StateReady && v.dcomp != nil && v.visual != 0 {
			v.renderRecovering = false
			v.presentable.Store(true)
			restoredPresentable = true
		}
	}
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()

	if success {
		v.authGuard.reset()
		if restoredPresentable {
			v.syncVisualMain()
			if cb.OnInvalidate != nil {
				cb.OnInvalidate(gen)
			}
		}
	}
	v.cbQueue.enqueue(func() {
		if success {
			if cb.OnProgress != nil {
				cb.OnProgress(gen, 1.0)
			}
		} else if cb.OnError != nil {
			cb.OnError(gen, fmt.Sprintf("navigation failed (status %d)", errStatus))
		}
		if cb.OnLoading != nil {
			cb.OnLoading(gen, false)
		}
	})
}

func (v *wv2ViewState) handleTitleChanged(title string) {
	if v.isClosedOrFailed() {
		return
	}
	v.mu.Lock()
	v.lastTitle = title
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()
	if cb.OnTitle != nil {
		v.cbQueue.enqueue(func() { cb.OnTitle(gen, title) })
	}
}

func (v *wv2ViewState) handleSourceChanged(src string) {
	if v.isClosedOrFailed() {
		return
	}
	v.mu.Lock()
	v.lastURL = src
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()
	if cb.OnURL != nil {
		v.cbQueue.enqueue(func() { cb.OnURL(gen, src) })
	}
}

//lint:ignore U1000 called from windows.go on Windows builds
func (v *wv2ViewState) handleNavStateChanged(canBack, canFwd bool) {
	if v.isClosedOrFailed() {
		return
	}
	v.mu.Lock()
	v.lastCanBack = canBack
	v.lastCanFwd = canFwd
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()
	if cb.OnNavState != nil {
		v.cbQueue.enqueue(func() { cb.OnNavState(gen, canBack, canFwd) })
	}
}

func (v *wv2ViewState) handleWindowCloseRequested() {
	if v.isClosedOrFailed() {
		return
	}
	v.mu.Lock()
	v.pageClosed = true
	var popupFn func()
	if v.popupCloseFn != nil && !v.popupFired {
		v.popupFired = true
		popupFn = v.popupCloseFn
	}
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()

	if popupFn != nil {
		popupFn()
	}
	if cb.OnClosed != nil {
		v.cbQueue.enqueue(func() { cb.OnClosed(gen) })
	}
}

//lint:ignore U1000 called from windows.go on Windows builds
func (v *wv2ViewState) handleCursorChanged(cursorID uint32) {
	if v.isClosedOrFailed() {
		return
	}
	prev := v.cursorID.Swap(cursorID)
	if prev != cursorID {
		cb, gen := v.snapshotCallbacks()
		if cb.OnInvalidate != nil {
			cb.OnInvalidate(gen)
		}
	}
}

//lint:ignore U1000 called from windows.go on Windows builds
func (v *wv2ViewState) handleFocusChanged(focused bool) {
	if v.isClosedOrFailed() {
		return
	}
	v.mu.Lock()
	v.focused = focused
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()
	v.syncUIAMain()
	if focused {
		if cb.OnFocus != nil {
			v.cbQueue.enqueue(func() { cb.OnFocus(gen) })
		}
	} else {
		if cb.OnBlur != nil {
			v.cbQueue.enqueue(func() { cb.OnBlur(gen) })
		}
	}
}

// handleAcceleratorKeyPressed runs synchronously on the STA main thread.
// Returns true if ggui intercepted the chord (so the caller sets put_Handled(1)).
//
//lint:ignore U1000 called from windows.go on Windows builds
func (v *wv2ViewState) handleAcceleratorKeyPressed(kind, vk uint32, mods ggwd.Mods, repeat bool) bool {
	if v.isClosedOrFailed() || !isWV2KeyDownEvent(kind) {
		return false
	}
	key, ok := translateWin32VirtualKey(vk)
	if !ok {
		return false
	}
	cb, gen := v.snapshotCallbacks()
	if cb.ShouldInterceptKey == nil {
		return false
	}
	ev := KeyEvent{Key: key, Mods: mods, Repeat: repeat}
	if !cb.ShouldInterceptKey(ev) {
		return false
	}
	if cb.OnKey != nil {
		v.cbQueue.enqueue(func() { cb.OnKey(gen, ev) })
	}
	return true
}

// handleProcessFailedMain processes WebView2 ProcessFailed events according to
// COREWEBVIEW2_PROCESS_FAILED_KIND:
//   - BROWSER_PROCESS_EXITED (0): evict exact entry from d.envs, mark not
//     presentable, hide visual, emit fatal OnCrashed(gen, true, msg).
//   - RENDER_PROCESS_EXITED (1): mark not presentable, hide visual, emit
//     non-fatal OnCrashed(gen, false, msg), and trigger one Reload().
//   - RENDER_PROCESS_UNRESPONSIVE (2): emit OnError only (keep visible).
//   - FRAME_RENDER_PROCESS_EXITED (3), UTILITY (4), GPU (6), etc.: ignore.
func (v *wv2ViewState) handleProcessFailedMain(kind uint32) {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed || v.processFailed {
		v.mu.Unlock()
		return
	}
	ctrl := v.ctrl
	dcomp := v.dcomp
	visual := v.visual
	envEntry := v.envEntry
	cb := v.cb
	gen := v.target.Generation

	switch kind {
	case wv2ProcessFailedBrowserExited:
		v.processFailed = true
		v.renderRecovering = false
		v.presentable.Store(false)
		v.stopCreateTimerLocked()
		notifyFatal := !v.fatalNotified
		if notifyFatal {
			v.fatalNotified = true
		}
		v.mu.Unlock()

		v.mgr.evictEnv(envEntry)
		if ctrl != nil {
			_ = ctrl.PutIsVisible(false)
		}
		if dcomp != nil && visual != 0 {
			_ = dcomp.SetUnderlayVisualBounds(visual, image.Rectangle{}, image.Rectangle{}, false)
			_ = dcomp.CommitDComp()
		}
		v.syncUIAMain()
		if cb.OnInvalidate != nil {
			cb.OnInvalidate(gen)
		}
		msg := "webview2 browser process exited"
		if notifyFatal && cb.OnCrashed != nil {
			v.cbQueue.enqueue(func() { cb.OnCrashed(gen, true, msg) })
		}

	case wv2ProcessFailedRenderExited:
		v.renderRecovering = true
		v.presentable.Store(false)
		v.mu.Unlock()

		if ctrl != nil {
			_ = ctrl.PutIsVisible(false)
		}
		if dcomp != nil && visual != 0 {
			_ = dcomp.SetUnderlayVisualBounds(visual, image.Rectangle{}, image.Rectangle{}, false)
			_ = dcomp.CommitDComp()
		}
		v.syncUIAMain()
		if cb.OnInvalidate != nil {
			cb.OnInvalidate(gen)
		}
		msg := "webview2 renderer process exited; reloading"
		if cb.OnCrashed != nil {
			v.cbQueue.enqueue(func() { cb.OnCrashed(gen, false, msg) })
		}
		if ctrl != nil {
			_ = ctrl.Reload()
		}

	case wv2ProcessFailedRenderUnresponsive:
		v.mu.Unlock()
		if cb.OnError != nil {
			v.cbQueue.enqueue(func() { cb.OnError(gen, "webview2 renderer process unresponsive") })
		}

	default:
		// Subframe, utility, sandbox helper, GPU, etc.: recoverable by Chromium;
		// keep visual visible and do not tear down or punch holes.
		v.mu.Unlock()
	}
}

// --- Visual & UIA synchronization ---

func (v *wv2ViewState) scheduleVisualSync() {
	v.mu.Lock()
	if v.state != wv2StateReady {
		v.mu.Unlock()
		return
	}
	if v.mgr.backend.IsMainThread() {
		v.visualSyncQueued = false
		v.mu.Unlock()
		v.syncVisualMain()
		return
	}
	if v.visualSyncQueued {
		v.mu.Unlock()
		return
	}
	v.visualSyncQueued = true
	v.mu.Unlock()
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		v.visualSyncQueued = false
		v.mu.Unlock()
		v.syncVisualMain()
	})
}

func (v *wv2ViewState) syncVisualMain() {
	v.mu.Lock()
	if v.state != wv2StateReady {
		v.mu.Unlock()
		return
	}
	b := v.bounds
	c := v.clip
	s := v.scale
	visDesired := v.visible
	failed := v.processFailed || v.renderRecovering
	ctrl := v.ctrl
	dcomp := v.dcomp
	visual := v.visual
	hwnd := v.target.WindowHandle
	cb := v.cb
	gen := v.target.Generation
	v.mu.Unlock()

	if ctrl == nil {
		return
	}

	// Rebind DComp host if a previous host was disposed and a replacement is now live.
	if dcomp == nil && hwnd != 0 {
		if fresh := LookupDCompHost(hwnd); fresh != nil && fresh.DCompDevice() != 0 {
			if newVis, err := fresh.CreateUnderlayVisual(); err == nil && newVis != 0 {
				if err := ctrl.SetRootVisual(newVis); err == nil {
					v.mu.Lock()
					if v.state == wv2StateReady {
						v.dcomp = fresh
						v.visual = newVis
						dcomp = fresh
						visual = newVis
						if !v.processFailed && !v.renderRecovering {
							v.presentable.Store(true)
						}
					} else {
						fresh.RemoveUnderlayVisual(newVis)
						_ = fresh.CommitDComp()
					}
					v.mu.Unlock()
					if cb.OnInvalidate != nil {
						cb.OnInvalidate(gen)
					}
				} else {
					fresh.RemoveUnderlayVisual(newVis)
					_ = fresh.CommitDComp()
				}
			}
		}
	}

	visNow := visDesired && !failed && dcomp != nil && visual != 0
	physBounds := scaleRectToPhys(b, s)
	physClip := scaleRectToPhys(c, s)

	// Full parent-client physBounds so <select>, tooltips, context menus, IME,
	// and UIA rects align with the WebView's actual position in the HWND.
	if !physBounds.Empty() {
		_ = ctrl.PutBounds(physBounds)
	}
	_ = ctrl.PutIsVisible(visNow)

	if dcomp != nil && visual != 0 {
		err1 := dcomp.SetUnderlayVisualBounds(visual, physBounds, physClip, visNow)
		err2 := dcomp.CommitDComp()
		if err1 != nil || err2 != nil {
			// Do not discard DComp errors: mark not presentable and detach
			// broken visual so ggui paints the opaque placeholder instead of
			// an alpha=0 hole, and rebinds on next frame if a fresh host exists.
			_ = ctrl.SetRootVisual(0)
			dcomp.RemoveUnderlayVisual(visual)
			v.mu.Lock()
			if v.dcomp == dcomp && v.visual == visual {
				v.dcomp = nil
				v.visual = 0
			}
			wasPres := v.presentable.Swap(false)
			v.mu.Unlock()
			if wasPres && cb.OnInvalidate != nil {
				cb.OnInvalidate(gen)
			}
		}
	}

	v.syncUIAMain()
}

func (v *wv2ViewState) syncUIAMain() {
	v.mu.Lock()
	hwnd := v.target.WindowHandle
	ctrl := v.ctrl
	clip := v.clip
	scale := v.scale
	region := v.visibleRegion
	hasRegion := v.hasVisibleRegion
	visible := v.state == wv2StateReady && v.visible && !v.processFailed && !v.renderRecovering && v.presentable.Load()
	focused := v.focused && visible
	v.mu.Unlock()

	if hwnd == 0 || ctrl == nil {
		return
	}
	physClip := scaleRectToPhys(clip, scale)
	var physRegions []image.Rectangle
	if hasRegion {
		physRegions = make([]image.Rectangle, len(region))
		for i, r := range region {
			physRegions[i] = scaleRectToPhys(r, scale)
		}
	}
	ctrl.UpdateUIA(hwnd, v.id, physClip, physRegions, visible, focused)
}

// --- View, Presenter, PointerInputView, CursorView, WindowMoveView, VisibleRegionView, PopupCloseBinder ---

func (v *wv2ViewState) Presentable() bool {
	return v.presentable.Load()
}

func (v *wv2ViewState) SetBounds(bounds, clip image.Rectangle, scale float64) {
	if scale <= 0 {
		scale = 1
	}
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		return
	}
	v.bounds = bounds
	v.clip = clip
	v.scale = scale
	v.hasBounds = true
	v.mu.Unlock()
	v.scheduleVisualSync()
}

func (v *wv2ViewState) SetVisible(visible bool) {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		return
	}
	v.visible = visible
	v.hasVisible = true
	v.mu.Unlock()
	v.scheduleVisualSync()
}

func (v *wv2ViewState) SetVisibleRegion(rects []image.Rectangle) {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		return
	}
	v.visibleRegion = rects
	v.hasVisibleRegion = true
	v.mu.Unlock()
	v.scheduleVisualSync()
}

func (v *wv2ViewState) BindPopupClose(fn func()) {
	if fn == nil {
		return
	}
	v.mu.Lock()
	already := v.pageClosed && !v.popupFired
	if already {
		v.popupFired = true
	} else if !v.popupFired {
		v.popupCloseFn = fn
	}
	v.mu.Unlock()
	if already {
		fn()
	}
}

func (v *wv2ViewState) Reparent(target HostTarget, cb Callbacks) error {
	if target.WindowHandle == 0 {
		return ErrUnavailable
	}
	newDComp := LookupDCompHost(target.WindowHandle)
	if newDComp == nil || newDComp.DCompDevice() == 0 {
		return ErrUnavailable
	}

	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	oldTarget := v.target
	oldDComp := v.dcomp
	v.target = target
	v.cb = cb
	if target.Scale > 0 {
		v.scale = target.Scale
	}
	state := v.state
	// Snapshot replay state for the new Callbacks.
	lastURL := v.lastURL
	lastTitle := v.lastTitle
	lastLoading := v.lastLoading
	lastProgress := v.lastProgress
	lastCanBack := v.lastCanBack
	lastCanFwd := v.lastCanFwd
	pageClosed := v.pageClosed
	if state == wv2StateCreating || state == wv2StateCtrlPending {
		v.dcomp = newDComp
		v.mu.Unlock()
		return nil
	}
	v.mu.Unlock()

	replay := func() {
		gen := target.Generation
		v.cbQueue.enqueue(func() {
			if cb.OnURL != nil && lastURL != "" {
				cb.OnURL(gen, lastURL)
			}
			if cb.OnTitle != nil && lastTitle != "" {
				cb.OnTitle(gen, lastTitle)
			}
			if cb.OnLoading != nil {
				cb.OnLoading(gen, lastLoading)
			}
			if cb.OnProgress != nil && lastProgress > 0 {
				cb.OnProgress(gen, lastProgress)
			}
			if cb.OnNavState != nil {
				cb.OnNavState(gen, lastCanBack, lastCanFwd)
			}
			if cb.OnClosed != nil && pageClosed {
				cb.OnClosed(gen)
			}
		})
	}

	if oldTarget.WindowHandle == target.WindowHandle && oldDComp == newDComp {
		// Same HWND & DComp host, but DPI scale may have changed -> refresh bounds.
		v.scheduleVisualSync()
		replay()
		return nil
	}

	var reparentErr error
	v.mgr.backend.RunMain(func() {
		v.mu.Lock()
		if v.state != wv2StateReady {
			v.mu.Unlock()
			reparentErr = errors.New("webview: view closed")
			return
		}
		curDComp := v.dcomp
		curVisual := v.visual
		uiaReg := v.uiaRegistered
		uiaHWND := v.uiaHWND
		v.dcomp = nil
		v.visual = 0
		v.uiaRegistered = false
		v.uiaHWND = 0
		ctrl := v.ctrl
		v.mu.Unlock()

		if ctrl != nil && uiaReg && uiaHWND != 0 {
			ctrl.UnregisterUIA(uiaHWND, v.id)
		}
		if ctrl != nil {
			_ = ctrl.SetRootVisual(0)
		}
		if curDComp != nil && curVisual != 0 {
			curDComp.RemoveUnderlayVisual(curVisual)
			_ = curDComp.CommitDComp()
		}

		newVisual, err := newDComp.CreateUnderlayVisual()
		if err != nil {
			reparentErr = err
			v.mu.Lock()
			v.target = oldTarget
			v.presentable.Store(false)
			v.mu.Unlock()
			return
		}

		v.mu.Lock()
		if v.state != wv2StateReady {
			v.mu.Unlock()
			newDComp.RemoveUnderlayVisual(newVisual)
			_ = newDComp.CommitDComp()
			reparentErr = errors.New("webview: view closed")
			return
		}
		v.dcomp = newDComp
		v.visual = newVisual
		b := v.bounds
		c := v.clip
		s := v.scale
		canPresent := !v.processFailed && !v.renderRecovering
		visNow := v.visible && canPresent
		v.mu.Unlock()

		physBounds := scaleRectToPhys(b, s)
		physClip := scaleRectToPhys(c, s)
		if ctrl != nil {
			_ = ctrl.PutParentWindow(target.WindowHandle)
			v.mu.Lock()
			v.ctrlParentHWND = target.WindowHandle
			v.mu.Unlock()
			_ = ctrl.NotifyParentWindowPositionChanged()
			if !physBounds.Empty() {
				_ = ctrl.PutBounds(physBounds)
			}
			_ = ctrl.SetRootVisual(newVisual)
			_ = ctrl.PutIsVisible(visNow)
		}
		err1 := newDComp.SetUnderlayVisualBounds(newVisual, physBounds, physClip, visNow)
		err2 := newDComp.CommitDComp()
		if err1 != nil || err2 != nil {
			if ctrl != nil {
				_ = ctrl.SetRootVisual(0)
			}
			newDComp.RemoveUnderlayVisual(newVisual)
			v.mu.Lock()
			if v.dcomp == newDComp && v.visual == newVisual {
				v.dcomp = nil
				v.visual = 0
			}
			v.presentable.Store(false)
			v.mu.Unlock()
			if err1 != nil {
				reparentErr = err1
			} else {
				reparentErr = err2
			}
			return
		}
		v.mu.Lock()
		if v.state == wv2StateReady && v.dcomp == newDComp && v.visual == newVisual && !v.processFailed && !v.renderRecovering {
			v.presentable.Store(true)
		}
		v.mu.Unlock()
		if ctrl != nil {
			ctrl.RegisterUIA(target.WindowHandle, v.id)
			v.mu.Lock()
			v.uiaRegistered = true
			v.uiaHWND = target.WindowHandle
			v.mu.Unlock()
		}
		v.syncUIAMain()
	})
	if reparentErr == nil {
		replay()
	}
	return reparentErr
}

func (v *wv2ViewState) LoadURL(rawURL string) {
	if !evaluateWebViewNavigation(v.cfg, rawURL, true, false) {
		return
	}
	v.mu.Lock()
	switch v.state {
	case wv2StateClosed, wv2StateFailed:
		v.mu.Unlock()
		return
	case wv2StateCreating, wv2StateCtrlPending:
		v.pendingURL = rawURL
		v.hasPendingURL = true
		v.hasPendingH = false
		v.pendingHTML = ""
		v.pendingBase = ""
		v.stopped = false
		v.mu.Unlock()
		return
	}
	v.mu.Unlock()

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.Navigate(rawURL)
		}
	})
}

func (v *wv2ViewState) LoadHTML(html, baseURL string) {
	v.mu.Lock()
	switch v.state {
	case wv2StateClosed, wv2StateFailed:
		v.mu.Unlock()
		return
	case wv2StateCreating, wv2StateCtrlPending:
		v.pendingHTML = html
		v.pendingBase = baseURL
		v.hasPendingH = true
		v.hasPendingURL = false
		v.pendingURL = ""
		v.stopped = false
		v.mu.Unlock()
		return
	}
	v.mu.Unlock()

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.NavigateToString(html)
		}
	})
}

func (v *wv2ViewState) Reload() {
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.Reload()
		}
	})
}

func (v *wv2ViewState) Stop() {
	v.mu.Lock()
	if v.state == wv2StateCreating || v.state == wv2StateCtrlPending {
		v.stopped = true
		v.hasPendingURL = false
		v.pendingURL = ""
		v.hasPendingH = false
		v.pendingHTML = ""
		v.pendingBase = ""
		v.mu.Unlock()
		return
	}
	v.mu.Unlock()

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.Stop()
		}
	})
}

func (v *wv2ViewState) Back() {
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.GoBack()
		}
	})
}

func (v *wv2ViewState) Forward() {
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.GoForward()
		}
	})
}

func (v *wv2ViewState) SetZoom(factor float64) {
	if factor <= 0 {
		factor = 1
	}
	v.mu.Lock()
	switch v.state {
	case wv2StateClosed, wv2StateFailed:
		v.mu.Unlock()
		return
	case wv2StateCreating, wv2StateCtrlPending:
		v.zoom = factor
		v.hasZoom = true
		v.mu.Unlock()
		return
	}
	v.zoom = factor
	v.hasZoom = true
	v.mu.Unlock()

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.PutZoomFactor(factor)
		}
	})
}

func (v *wv2ViewState) waitReady(ctx context.Context) error {
	if v.mgr.backend.IsMainThread() {
		return errors.New("webview: cannot block STA main thread waiting for WebView2")
	}
	// Fast check without timer.
	select {
	case <-v.readyCh:
		return v.readyStateErr()
	default:
	}

	var waitCtx context.Context
	var cancel context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		capDur := v.mgr.readyWaitCap
		if capDur <= 0 {
			capDur = 30 * time.Second
		}
		waitCtx, cancel = context.WithTimeout(ctx, capDur)
		defer cancel()
	} else {
		waitCtx = ctx
	}

	select {
	case <-v.readyCh:
		return v.readyStateErr()
	case <-waitCtx.Done():
		return waitCtx.Err()
	}
}

func (v *wv2ViewState) readyStateErr() error {
	v.mu.Lock()
	st := v.state
	fErr := v.failErr
	v.mu.Unlock()
	switch st {
	case wv2StateReady:
		return nil
	case wv2StateFailed:
		if fErr != nil {
			return fErr
		}
		return errors.New("webview: WebView2 initialization failed")
	default:
		return errors.New("webview: view closed")
	}
}

func (v *wv2ViewState) EvalJS(ctx context.Context, script string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if v.mgr.backend.IsMainThread() {
		return "", errors.New("webview: EvalJS cannot be called on the STA main thread")
	}
	if err := v.waitReady(ctx); err != nil {
		return "", err
	}

	type evalRes struct {
		val string
		err error
	}
	resCh := make(chan evalRes, 1)
	var once sync.Once
	deliver := func(val string, err error) {
		once.Do(func() {
			resCh <- evalRes{val: val, err: err}
		})
	}

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if !ready || ctrl == nil {
			deliver("", errors.New("webview: view closed"))
			return
		}
		ctrl.EvalJS(script, deliver)
	})

	timeout := v.mgr.evalTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case r := <-resCh:
		return r.val, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		return "", errors.New("webview: ExecuteScript timed out")
	}
}

func (v *wv2ViewState) Snapshot(ctx context.Context) (*image.RGBA, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if v.mgr.backend.IsMainThread() {
		return nil, errors.New("webview: Snapshot cannot be called on the STA main thread")
	}
	if err := v.waitReady(ctx); err != nil {
		return nil, err
	}

	type snapRes struct {
		img *image.RGBA
		err error
	}
	resCh := make(chan snapRes, 1)
	var once sync.Once
	deliver := func(img *image.RGBA, err error) {
		once.Do(func() {
			resCh <- snapRes{img: img, err: err}
		})
	}

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if !ready || ctrl == nil {
			deliver(nil, errors.New("webview: view closed"))
			return
		}
		ctrl.CapturePreview(deliver)
	})

	timeout := v.mgr.captureTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case r := <-resCh:
		return r.img, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, errors.New("webview: CapturePreview timed out")
	}
}

func (v *wv2ViewState) OpenDevTools() {
	if !v.cfg.DevTools || v.cfg.Restricted {
		return
	}
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.OpenDevTools()
		}
	})
}

func (v *wv2ViewState) Focus() {
	v.mu.Lock()
	switch v.state {
	case wv2StateClosed, wv2StateFailed:
		v.mu.Unlock()
		return
	case wv2StateCreating, wv2StateCtrlPending:
		v.wantFocus = true
		v.mu.Unlock()
		return
	}
	v.wantFocus = true
	v.mu.Unlock()

	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if ready && ctrl != nil {
			_ = ctrl.MoveFocus()
		}
	})
}

func (v *wv2ViewState) Blur() {
	v.mu.Lock()
	if v.state == wv2StateClosed || v.state == wv2StateFailed {
		v.mu.Unlock()
		return
	}
	v.wantFocus = false
	v.focused = false
	hwnd := v.target.WindowHandle
	ready := v.state == wv2StateReady
	v.mu.Unlock()

	if !ready {
		return
	}
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		isReady := v.state == wv2StateReady
		v.mu.Unlock()
		if isReady && ctrl != nil {
			ctrl.BlurFocus(hwnd)
			v.syncUIAMain()
		}
	})
}

func (v *wv2ViewState) SendPointer(ev PointerInput) {
	v.mu.Lock()
	if v.state != wv2StateReady || !v.presentable.Load() {
		v.mu.Unlock()
		return
	}
	scale := v.scale
	v.mu.Unlock()

	me, ok := mapPointerInputToWV2(ev, scale)
	if !ok {
		return
	}
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady && v.presentable.Load()
		v.mu.Unlock()
		if !ready || ctrl == nil {
			return
		}
		if me.Focus {
			_ = ctrl.MoveFocus()
		}
		_ = ctrl.SendMouse(me)
	})
}

func (v *wv2ViewState) SendWheel(ev WheelInput) {
	v.mu.Lock()
	if v.state != wv2StateReady || !v.presentable.Load() {
		v.mu.Unlock()
		return
	}
	scale := v.scale
	v.mu.Unlock()

	events := mapWheelInputToWV2(ev, scale)
	if len(events) == 0 {
		return
	}
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady && v.presentable.Load()
		v.mu.Unlock()
		if !ready || ctrl == nil {
			return
		}
		for _, me := range events {
			_ = ctrl.SendMouse(me)
		}
	})
}

func (v *wv2ViewState) Cursor() ggwd.CursorShape {
	return mapWin32CursorIDToShape(v.cursorID.Load())
}

func (v *wv2ViewState) WindowMoved() {
	v.mu.Lock()
	if v.state != wv2StateReady {
		v.mu.Unlock()
		return
	}
	v.mu.Unlock()
	v.mgr.backend.PostMain(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if !ready || ctrl == nil {
			return
		}
		_ = ctrl.NotifyParentWindowPositionChanged()
		v.syncUIAMain()
	})
}

func (v *wv2ViewState) Texture() *ggfx.Image { return nil }

func (v *wv2ViewState) Close() {
	v.mu.Lock()
	if v.state == wv2StateClosed {
		v.mu.Unlock()
		return
	}
	v.state = wv2StateClosed
	v.visible = false
	v.focused = false
	v.wantFocus = false
	v.presentable.Store(false)
	v.stopCreateTimerLocked()
	v.closeReadyChLocked()
	v.mu.Unlock()

	v.cbQueue.stop()
	v.mgr.backend.PostMain(func() {
		v.teardownMain()
	})
}

// --- Off-STA custom scheme execution helper (portable) ---

type memResponseWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func newMemResponseWriter() *memResponseWriter {
	return &memResponseWriter{header: make(http.Header)}
}

func (w *memResponseWriter) Header() http.Header { return w.header }
func (w *memResponseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}
func (w *memResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(p)
}

// dispatchCustomSchemeOffSTA runs handler.ServeHTTP off the STA main thread
// (recovering panics -> 500 Internal Server Error) and posts completion back
// to the STA main thread via postMain exactly once.
func dispatchCustomSchemeOffSTA(
	postMain func(func()),
	handler http.Handler,
	req *http.Request,
	completeMain func(status int, reason, headers string, body []byte),
) {
	var once sync.Once
	finish := func(status int, reason, headers string, body []byte) {
		once.Do(func() {
			postMain(func() {
				completeMain(status, reason, headers, body)
			})
		})
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				finish(
					http.StatusInternalServerError,
					http.StatusText(http.StatusInternalServerError),
					"Content-Type: text/plain; charset=utf-8\r\n",
					[]byte("internal custom scheme handler error"),
				)
			}
		}()
		rec := newMemResponseWriter()
		handler.ServeHTTP(rec, req)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		reason := http.StatusText(status)
		if reason == "" {
			reason = "OK"
		}
		headers := formatWebResourceHeaders(rec.header)
		finish(status, reason, headers, rec.body.Bytes())
	}()
}

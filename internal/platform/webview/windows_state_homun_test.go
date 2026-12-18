package webview

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggwd"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// --- Tracked DCompHost, Env, Controller, Backend for strict invariant checking ---

type wv2HomunDComp struct {
	mu            sync.Mutex
	id            int
	hwnd          uintptr
	device        uintptr
	nextVis       uintptr
	activeVisuals map[uintptr]bool
	allVisuals    map[uintptr]bool
	removedCnt    map[uintptr]int
	commits       int
	failCreate    bool
	failSetBounds bool
	failCommit    bool
	violations    []string
}

func newWV2HomunDComp(id int, hwnd, device uintptr) *wv2HomunDComp {
	return &wv2HomunDComp{
		id:            id,
		hwnd:          hwnd,
		device:        device,
		nextVis:       uintptr(id) << 16,
		activeVisuals: make(map[uintptr]bool),
		allVisuals:    make(map[uintptr]bool),
		removedCnt:    make(map[uintptr]int),
	}
}

func (d *wv2HomunDComp) DCompDevice() uintptr { return d.device }

func (d *wv2HomunDComp) CreateUnderlayVisual() (uintptr, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.failCreate {
		return 0, errors.New("dcomp create visual failed")
	}
	d.nextVis++
	v := d.nextVis
	d.activeVisuals[v] = true
	d.allVisuals[v] = true
	return v, nil
}

func (d *wv2HomunDComp) SetUnderlayVisualBounds(visual uintptr, _, _ image.Rectangle, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.activeVisuals[visual] {
		d.violations = append(d.violations, fmt.Sprintf("dcomp#%d: SetUnderlayVisualBounds on unknown/removed visual %#x", d.id, visual))
	}
	if d.failSetBounds {
		return errors.New("dcomp set bounds failed")
	}
	return nil
}

func (d *wv2HomunDComp) RemoveUnderlayVisual(visual uintptr) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.allVisuals[visual] {
		d.violations = append(d.violations, fmt.Sprintf("dcomp#%d: RemoveUnderlayVisual on visual %#x not created by this host", d.id, visual))
		return
	}
	if !d.activeVisuals[visual] {
		d.violations = append(d.violations, fmt.Sprintf("dcomp#%d: double RemoveUnderlayVisual on visual %#x", d.id, visual))
		return
	}
	delete(d.activeVisuals, visual)
	d.removedCnt[visual]++
}

func (d *wv2HomunDComp) CommitDComp() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.commits++
	if d.failCommit {
		return errors.New("dcomp commit failed")
	}
	return nil
}

type wv2HomunEnv struct {
	mu                sync.Mutex
	id                int
	key               string
	ephemeral         bool
	onBrowserExited   func()
	completed         bool
	failed            bool
	browserExited     bool
	releaseNonExitCnt int
	finishCleanupCnt  int
	violations        []string
}

func (e *wv2HomunEnv) ReleaseNonExitRefs() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.releaseNonExitCnt++
	if e.releaseNonExitCnt > 1 {
		e.violations = append(e.violations, fmt.Sprintf("env#%d: ReleaseNonExitRefs called %d times", e.id, e.releaseNonExitCnt))
	}
}

func (e *wv2HomunEnv) FinishCleanup() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.finishCleanupCnt++
	if e.finishCleanupCnt > 1 {
		e.violations = append(e.violations, fmt.Sprintf("env#%d: FinishCleanup called %d times", e.id, e.finishCleanupCnt))
	}
}

type wv2HomunCtrl struct {
	mu              sync.Mutex
	id              int
	deferSetup      bool
	setupErr        error
	setupReadyFn    func(error)
	setupFinished   bool
	rootVisual      uintptr
	parentHWND      uintptr
	uiaActive       map[uintptr]int
	uiaTotalReg     int
	uiaTotalUnreg   int
	teardownCnt     int
	failRootVisual  bool
	evalDelay       bool
	pendingEvals    []func(string, error)
	pendingCaptures []func(*image.RGBA, error)
	violations      []string
}

func newWV2HomunCtrl(id int, hwnd uintptr, deferSetup bool) *wv2HomunCtrl {
	return &wv2HomunCtrl{
		id:         id,
		deferSetup: deferSetup,
		parentHWND: hwnd,
		uiaActive:  make(map[uintptr]int),
	}
}

func (c *wv2HomunCtrl) SetupInit(_ *wv2ViewState, onReady func(error)) {
	c.mu.Lock()
	if c.deferSetup {
		c.setupReadyFn = onReady
		c.mu.Unlock()
		return
	}
	err := c.setupErr
	c.setupFinished = true
	c.mu.Unlock()
	onReady(err)
}

func (c *wv2HomunCtrl) SetRootVisual(visual uintptr) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if visual != 0 && c.failRootVisual {
		return errors.New("SetRootVisual failed")
	}
	c.rootVisual = visual
	return nil
}

func (c *wv2HomunCtrl) PutBounds(image.Rectangle) error { return nil }
func (c *wv2HomunCtrl) PutIsVisible(bool) error         { return nil }
func (c *wv2HomunCtrl) PutParentWindow(hwnd uintptr) error {
	c.mu.Lock()
	c.parentHWND = hwnd
	c.mu.Unlock()
	return nil
}
func (c *wv2HomunCtrl) NotifyParentWindowPositionChanged() error { return nil }
func (c *wv2HomunCtrl) Navigate(string) error                    { return nil }
func (c *wv2HomunCtrl) NavigateToString(string) error            { return nil }
func (c *wv2HomunCtrl) Reload() error                            { return nil }
func (c *wv2HomunCtrl) Stop() error                              { return nil }
func (c *wv2HomunCtrl) GoBack() error                            { return nil }
func (c *wv2HomunCtrl) GoForward() error                         { return nil }
func (c *wv2HomunCtrl) PutZoomFactor(float64) error              { return nil }
func (c *wv2HomunCtrl) OpenDevTools() error                      { return nil }
func (c *wv2HomunCtrl) MoveFocus() error                         { return nil }
func (c *wv2HomunCtrl) BlurFocus(uintptr)                        {}
func (c *wv2HomunCtrl) SendMouse(wv2MouseEvent) error            { return nil }

func (c *wv2HomunCtrl) EvalJS(_ string, done func(string, error)) {
	c.mu.Lock()
	if c.evalDelay {
		c.pendingEvals = append(c.pendingEvals, done)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	done(`"ok"`, nil)
}

func (c *wv2HomunCtrl) CapturePreview(done func(*image.RGBA, error)) {
	c.mu.Lock()
	if c.evalDelay {
		c.pendingCaptures = append(c.pendingCaptures, done)
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	done(image.NewRGBA(image.Rect(0, 0, 2, 2)), nil)
}

func (c *wv2HomunCtrl) RegisterUIA(hwnd uintptr, _ uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.uiaActive[hwnd] > 0 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: duplicate RegisterUIA on hwnd %#x", c.id, hwnd))
	}
	c.uiaActive[hwnd]++
	c.uiaTotalReg++
}

func (c *wv2HomunCtrl) UpdateUIA(uintptr, uint64, image.Rectangle, []image.Rectangle, bool, bool) {}

func (c *wv2HomunCtrl) UnregisterUIA(hwnd uintptr, _ uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.uiaActive[hwnd] <= 0 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: UnregisterUIA on hwnd %#x without matching RegisterUIA", c.id, hwnd))
		return
	}
	c.uiaActive[hwnd]--
	if c.uiaActive[hwnd] == 0 {
		delete(c.uiaActive, hwnd)
	}
	c.uiaTotalUnreg++
}

func (c *wv2HomunCtrl) Teardown() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.teardownCnt++
	if c.teardownCnt > 1 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: Teardown called %d times", c.id, c.teardownCnt))
	}
	if len(c.uiaActive) > 0 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: Teardown while UIA still registered on %v", c.id, c.uiaActive))
	}
	if c.rootVisual != 0 {
		c.violations = append(c.violations, fmt.Sprintf("ctrl#%d: Teardown while rootVisual=%#x still attached", c.id, c.rootVisual))
	}
	for _, fn := range c.pendingEvals {
		fn("", errors.New("controller torn down"))
	}
	c.pendingEvals = nil
	for _, fn := range c.pendingCaptures {
		fn(nil, errors.New("controller torn down"))
	}
	c.pendingCaptures = nil
}

type pendingEnvReq struct {
	env  *wv2HomunEnv
	done func(wv2EnvHandle, error)
}

type pendingCtrlReq struct {
	ctrl *wv2HomunCtrl
	done func(wv2ControllerHandle, error)
}

type wv2HomunBackend struct {
	mu           sync.Mutex
	mainQueue    []func()
	inMain       atomic.Bool
	nextEnvID    int
	nextCtrlID   int
	syncEnvFail  bool
	deferScripts bool

	allEnvs      []*wv2HomunEnv
	pendingEnvs  []*pendingEnvReq
	allCtrls     []*wv2HomunCtrl
	pendingCtrls []*pendingCtrlReq

	removedDirs []string
}

func (b *wv2HomunBackend) PostMain(fn func()) {
	b.mu.Lock()
	b.mainQueue = append(b.mainQueue, fn)
	b.mu.Unlock()
}

func (b *wv2HomunBackend) RunMain(fn func()) {
	prev := b.inMain.Swap(true)
	defer b.inMain.Store(prev)
	fn()
}

func (b *wv2HomunBackend) IsMainThread() bool { return b.inMain.Load() }
func (b *wv2HomunBackend) EnsureSTA() error   { return nil }

func (b *wv2HomunBackend) drainMain() {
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

func (b *wv2HomunBackend) drainOne() bool {
	b.mu.Lock()
	if len(b.mainQueue) == 0 {
		b.mu.Unlock()
		return false
	}
	fn := b.mainQueue[0]
	b.mainQueue = b.mainQueue[1:]
	b.mu.Unlock()
	b.RunMain(fn)
	return true
}

func (b *wv2HomunBackend) StartCreateEnvironment(udfDir, _ string, _ []string, ephemeral bool, onBrowserExited func(), done func(wv2EnvHandle, error)) {
	b.mu.Lock()
	b.nextEnvID++
	env := &wv2HomunEnv{
		id:              b.nextEnvID,
		key:             udfDir,
		ephemeral:       ephemeral,
		onBrowserExited: onBrowserExited,
	}
	syncFail := b.syncEnvFail
	b.syncEnvFail = false
	if syncFail {
		env.failed = true
		env.completed = true
		b.mu.Unlock()
		done(nil, errors.New("sync E_FAIL hr=0x80004005"))
		return
	}
	b.allEnvs = append(b.allEnvs, env)
	b.pendingEnvs = append(b.pendingEnvs, &pendingEnvReq{env: env, done: done})
	b.mu.Unlock()
}

func (b *wv2HomunBackend) StartCreateController(_ wv2EnvHandle, hwnd uintptr, _ bool, done func(wv2ControllerHandle, error)) {
	b.mu.Lock()
	b.nextCtrlID++
	ctrl := newWV2HomunCtrl(b.nextCtrlID, hwnd, b.deferScripts)
	b.allCtrls = append(b.allCtrls, ctrl)
	b.pendingCtrls = append(b.pendingCtrls, &pendingCtrlReq{ctrl: ctrl, done: done})
	b.mu.Unlock()
}

func (b *wv2HomunBackend) RemoveDir(path string) {
	b.mu.Lock()
	b.removedDirs = append(b.removedDirs, path)
	b.mu.Unlock()
}

// --- SUT & Reference Model ---

var wv2HomunHWNDs = [3]uintptr{0x71001, 0x71002, 0x71003}

type wv2HomunViewRec struct {
	v             *wv2ViewState
	ephemeral     bool
	mu            sync.Mutex
	titleSeqSent  int
	lastGenSeen   uint64
	titleSeqSeen  int
	fifoViolation string
	fatalCrashes  int
	popupCloses   int
	keyEvents     []KeyEvent
	cbGen         uint64
}

type wv2HomunSUT struct {
	be         *wv2HomunBackend
	mgr        *wv2Manager
	nextHostID int
	hosts      map[uintptr]*wv2HomunDComp
	allHosts   []*wv2HomunDComp
	views      []*wv2HomunViewRec
	ephemSeq   int
	schemeWG   sync.WaitGroup
	closedAll  bool
}

func newWV2HomunSUT() *wv2HomunSUT {
	be := &wv2HomunBackend{}
	mgr := newWV2Manager(be)
	mgr.createTimeout = 30 * time.Second
	mgr.envExitTimeout = 30 * time.Second
	mgr.evalTimeout = 200 * time.Millisecond
	mgr.captureTimeout = 200 * time.Millisecond
	mgr.readyWaitCap = 200 * time.Millisecond

	s := &wv2HomunSUT{
		be:    be,
		mgr:   mgr,
		hosts: make(map[uintptr]*wv2HomunDComp),
	}
	for _, hwnd := range wv2HomunHWNDs {
		s.registerFreshHost(hwnd)
	}
	return s
}

func (s *wv2HomunSUT) registerFreshHost(hwnd uintptr) *wv2HomunDComp {
	s.nextHostID++
	h := newWV2HomunDComp(s.nextHostID, hwnd, uintptr(0xD000+s.nextHostID))
	s.hosts[hwnd] = h
	s.allHosts = append(s.allHosts, h)
	RegisterDCompHost(hwnd, h)
	return h
}

func (s *wv2HomunSUT) makeCallbacks(rec *wv2HomunViewRec) Callbacks {
	return Callbacks{
		OnTitle: func(gen uint64, title string) {
			var n int
			if _, err := fmt.Sscanf(title, "seq:%d", &n); err == nil {
				rec.mu.Lock()
				if gen < rec.lastGenSeen {
					rec.fifoViolation = fmt.Sprintf("FIFO gen regression: saw gen=%d after gen=%d", gen, rec.lastGenSeen)
				} else if gen > rec.lastGenSeen {
					// Reparent replays lastTitle on the new generation: allow n >= rec.titleSeqSeen.
					if n < rec.titleSeqSeen {
						rec.fifoViolation = fmt.Sprintf("FIFO cross-gen regression: saw seq:%d (gen=%d) after seq:%d (gen=%d)", n, gen, rec.titleSeqSeen, rec.lastGenSeen)
					}
					rec.lastGenSeen = gen
					rec.titleSeqSeen = n
				} else {
					if n <= rec.titleSeqSeen {
						rec.fifoViolation = fmt.Sprintf("FIFO violation on gen=%d: saw seq:%d after seq:%d", gen, n, rec.titleSeqSeen)
					}
					rec.titleSeqSeen = n
				}
				rec.mu.Unlock()
			}
		},
		OnCrashed: func(_ uint64, fatal bool, _ string) {
			if fatal {
				rec.mu.Lock()
				rec.fatalCrashes++
				rec.mu.Unlock()
			}
		},
		ShouldInterceptKey: func(ev KeyEvent) bool {
			return ev.Key == ggwd.KeyA && ev.Mods.Ctrl
		},
		OnKey: func(_ uint64, ev KeyEvent) {
			rec.mu.Lock()
			rec.keyEvents = append(rec.keyEvents, ev)
			rec.mu.Unlock()
		},
		OnInvalidate: func(uint64) {},
		OnURL:        func(uint64, string) {},
		OnLoading:    func(uint64, bool) {},
		OnProgress:   func(uint64, float64) {},
		OnNavState:   func(uint64, bool, bool) {},
		OnError:      func(uint64, string) {},
		OnFocus:      func(uint64) {},
		OnBlur:       func(uint64) {},
		OnClosed:     func(uint64) {},
	}
}

func (s *wv2HomunSUT) closeAll() {
	if s.closedAll {
		return
	}
	s.closedAll = true
	// Wait for any in-flight custom scheme goroutines.
	s.schemeWG.Wait()
	// Close every view.
	for _, rec := range s.views {
		rec.v.Close()
	}
	s.be.drainMain()
	// Complete any still-pending env/ctrl/script callbacks so nothing leaks.
	for {
		s.be.mu.Lock()
		var pe *pendingEnvReq
		if len(s.be.pendingEnvs) > 0 {
			pe = s.be.pendingEnvs[0]
			s.be.pendingEnvs = s.be.pendingEnvs[1:]
		}
		var pc *pendingCtrlReq
		if len(s.be.pendingCtrls) > 0 {
			pc = s.be.pendingCtrls[0]
			s.be.pendingCtrls = s.be.pendingCtrls[1:]
		}
		s.be.mu.Unlock()
		if pe == nil && pc == nil {
			break
		}
		if pe != nil {
			s.be.RunMain(func() { pe.done(pe.env, nil) })
			s.be.drainMain()
		}
		if pc != nil {
			s.be.RunMain(func() { pc.done(pc.ctrl, nil) })
			s.be.drainMain()
		}
	}
	// Fire any deferred SetupInit callbacks.
	s.be.mu.Lock()
	ctrls := append([]*wv2HomunCtrl(nil), s.be.allCtrls...)
	envs := append([]*wv2HomunEnv(nil), s.be.allEnvs...)
	s.be.mu.Unlock()
	for _, c := range ctrls {
		c.mu.Lock()
		fn := c.setupReadyFn
		c.setupReadyFn = nil
		c.mu.Unlock()
		if fn != nil {
			s.be.RunMain(func() { fn(nil) })
			s.be.drainMain()
		}
	}
	// Fire BrowserProcessExited on every created env so ephemeral + persistent envs finish cleanup.
	for _, env := range envs {
		env.mu.Lock()
		exited := env.browserExited
		env.browserExited = true
		fn := env.onBrowserExited
		env.mu.Unlock()
		if !exited && fn != nil {
			s.be.RunMain(fn)
			s.be.drainMain()
		}
	}
	// Wait for callback queues to drain/stop.
	for _, rec := range s.views {
		<-rec.v.cbQueue.done
	}
	s.mgr.closeManager()
	for _, hwnd := range wv2HomunHWNDs {
		UnregisterDCompHost(hwnd)
	}
}

func (s *wv2HomunSUT) checkInvariants(final bool) error {
	// 1. Check every view's Presentable() invariant, parentHWND, FIFO ordering, and fatal crash count.
	for i, rec := range s.views {
		v := rec.v
		v.mu.Lock()
		st := v.state
		pFailed := v.processFailed
		rRec := v.renderRecovering
		hasVisual := v.dcomp != nil && v.visual != 0
		envEntry := v.envEntry
		ctrl := v.ctrl
		targetHWND := v.target.WindowHandle
		v.mu.Unlock()

		gotPres := v.Presentable()
		wantPres := st == wv2StateReady && !pFailed && !rRec && hasVisual
		if gotPres != wantPres {
			return fmt.Errorf("view#%d Presentable()=%v want %v (state=%s processFailed=%v renderRecovering=%v hasVisual=%v)",
				i, gotPres, wantPres, st, pFailed, rRec, hasVisual)
		}
		if st == wv2StateReady && ctrl != nil && targetHWND != 0 {
			if hc, ok := ctrl.(*wv2HomunCtrl); ok {
				hc.mu.Lock()
				gotParent := hc.parentHWND
				hc.mu.Unlock()
				if gotParent != targetHWND {
					return fmt.Errorf("view#%d ready on target HWND %#x, but controller parentHWND=%#x (missed PutParentWindow)",
						i, targetHWND, gotParent)
				}
			}
		}
		// If persistent env died via BROWSER_PROCESS_EXITED, it must not remain in mgr.envs.
		if pFailed && envEntry != nil && !envEntry.ephemeral {
			s.mgr.mu.Lock()
			cached := s.mgr.envs[envEntry.key]
			s.mgr.mu.Unlock()
			if cached == envEntry {
				return fmt.Errorf("view#%d dead persistent env %q still cached in mgr.envs after BROWSER_PROCESS_EXITED", i, envEntry.key)
			}
		}

		rec.mu.Lock()
		fifoErr := rec.fifoViolation
		fatalCnt := rec.fatalCrashes
		rec.mu.Unlock()
		if fifoErr != "" {
			return fmt.Errorf("view#%d %s", i, fifoErr)
		}
		if fatalCnt > 1 {
			return fmt.Errorf("view#%d received %d fatal OnCrashed callbacks (want <= 1)", i, fatalCnt)
		}
	}

	// 2. Check all DCompHosts for double-removes, wrong-host removes, or leaks (at final).
	for _, h := range s.allHosts {
		h.mu.Lock()
		if len(h.violations) > 0 {
			msg := h.violations[0]
			h.mu.Unlock()
			return errors.New(msg)
		}
		if final && len(h.activeVisuals) > 0 {
			n := len(h.activeVisuals)
			h.mu.Unlock()
			return fmt.Errorf("dcomp#%d leaked %d active underlay visuals at teardown", h.id, n)
		}
		h.mu.Unlock()
	}

	// 3. Check all controllers for double-teardown, UIA leaks/mismatches, or controller leaks (at final).
	s.be.mu.Lock()
	ctrls := append([]*wv2HomunCtrl(nil), s.be.allCtrls...)
	envs := append([]*wv2HomunEnv(nil), s.be.allEnvs...)
	s.be.mu.Unlock()

	for _, c := range ctrls {
		c.mu.Lock()
		if len(c.violations) > 0 {
			msg := c.violations[0]
			c.mu.Unlock()
			return errors.New(msg)
		}
		if final {
			if c.teardownCnt != 1 {
				cnt := c.teardownCnt
				c.mu.Unlock()
				return fmt.Errorf("ctrl#%d teardownCnt=%d at final teardown, want 1", c.id, cnt)
			}
			if len(c.uiaActive) > 0 {
				m := fmt.Sprint(c.uiaActive)
				c.mu.Unlock()
				return fmt.Errorf("ctrl#%d leaked active UIA registrations: %s", c.id, m)
			}
		}
		c.mu.Unlock()
	}

	// 4. Check all environments for double-cleanup / ephemeral retention contract.
	for _, e := range envs {
		e.mu.Lock()
		if len(e.violations) > 0 {
			msg := e.violations[0]
			e.mu.Unlock()
			return errors.New(msg)
		}
		// While ephemeral env has not received BrowserProcessExited, FinishCleanup must NOT have been called
		// (unless creation failed or env was dead before completion).
		if e.ephemeral && e.completed && !e.failed && !e.browserExited && e.finishCleanupCnt > 0 {
			cnt := e.finishCleanupCnt
			e.mu.Unlock()
			return fmt.Errorf("ephemeral env#%d called FinishCleanup (%d) BEFORE BrowserProcessExited", e.id, cnt)
		}
		if final && e.completed && !e.failed && e.finishCleanupCnt != 1 {
			cnt := e.finishCleanupCnt
			e.mu.Unlock()
			return fmt.Errorf("env#%d (ephemeral=%v) finishCleanupCnt=%d at final teardown, want 1", e.id, e.ephemeral, cnt)
		}
		e.mu.Unlock()
	}
	return nil
}

// --- Stateful Model ---

type wv2Model struct {
	Views              stateful.Bundle[int]
	HasMainQueue       bool
	HasPendingEnvs     bool
	HasPendingCtrls    bool
	HasPendingScripts  bool
	HasLiveEnvs        bool
	HasViewWithCtrl    bool
	HasViewWithEnv     bool
	HasRenderRecover   bool
	HasProcessFailed   bool
	HasSameViewBoth    bool
	ReachedReady       bool
	ReachedProcessFail bool
	ReachedNavComplete bool
	ReachedDCompRemove bool
	ReachedReparent    bool
	ReachedPopup       bool
	ReadyCount         int
}

func newWV2Model() wv2Model {
	return wv2Model{}
}

func (s *wv2HomunSUT) snapshotModelFlags() wv2SyncSnap {
	var sn wv2SyncSnap
	s.be.mu.Lock()
	sn.hasMain = len(s.be.mainQueue) > 0
	sn.hasEnv = len(s.be.pendingEnvs) > 0
	sn.hasCtrl = len(s.be.pendingCtrls) > 0
	for _, c := range s.be.allCtrls {
		c.mu.Lock()
		if c.setupReadyFn != nil {
			sn.hasScript = true
		}
		c.mu.Unlock()
		if sn.hasScript {
			break
		}
	}
	for _, e := range s.be.allEnvs {
		e.mu.Lock()
		if e.completed && !e.failed && !e.browserExited {
			sn.hasLiveEnv = true
		}
		e.mu.Unlock()
		if sn.hasLiveEnv {
			break
		}
	}
	s.be.mu.Unlock()
	for _, rec := range s.views {
		rec.v.mu.Lock()
		if rec.v.state == wv2StateReady {
			sn.readyCnt++
		}
		if rec.v.ctrl != nil && rec.v.state != wv2StateClosed && rec.v.state != wv2StateFailed {
			sn.hasViewWithCtrl = true
		}
		if rec.v.envEntry != nil && rec.v.state != wv2StateClosed && rec.v.state != wv2StateFailed {
			sn.hasViewWithEnv = true
		}
		if rec.v.renderRecovering && rec.v.state == wv2StateReady {
			sn.hasRenderRecover = true
		}
		if rec.v.processFailed && rec.v.state == wv2StateReady {
			sn.hasProcessFailed = true
		}
		if rec.v.renderRecovering && rec.v.processFailed && rec.v.state == wv2StateReady {
			sn.hasSameViewBoth = true
		}
		rec.v.mu.Unlock()
	}
	return sn
}

type wv2SyncSnap struct {
	hasMain, hasEnv, hasCtrl, hasScript, hasLiveEnv     bool
	hasViewWithCtrl, hasViewWithEnv                     bool
	hasRenderRecover, hasProcessFailed, hasSameViewBoth bool
	readyCnt                                            int
}

func (s *wv2HomunSUT) snap() wv2SyncSnap {
	return s.snapshotModelFlags()
}

func applyWV2Snap(m *wv2Model, sn wv2SyncSnap) {
	m.HasMainQueue = sn.hasMain
	m.HasPendingEnvs = sn.hasEnv
	m.HasPendingCtrls = sn.hasCtrl
	m.HasPendingScripts = sn.hasScript
	m.HasLiveEnvs = sn.hasLiveEnv
	m.HasViewWithCtrl = sn.hasViewWithCtrl
	m.HasViewWithEnv = sn.hasViewWithEnv
	m.HasRenderRecover = sn.hasRenderRecover
	m.HasProcessFailed = sn.hasProcessFailed
	m.HasSameViewBoth = sn.hasSameViewBoth
	m.ReadyCount = sn.readyCnt
	if sn.readyCnt > 0 {
		m.ReachedReady = true
	}
}

type wv2CreateRes struct {
	idx int
	sn  wv2SyncSnap
}

type wv2CreateArgs struct {
	storeIdx     int
	ephemeral    bool
	hwndIdx      int
	proxyIdx     int
	invalidCfg   bool
	deferScripts bool
	syncEnvFail  bool
}

type wv2CompleteEnvArgs struct {
	pick int
	fail bool
	nilH bool
}

type wv2CompleteCtrlArgs struct {
	pick       int
	fail       bool
	failRoot   bool
	failSetup  bool
	deferSetup bool
}

type wv2CompleteScriptArgs struct {
	pick int
	fail bool
}

type wv2ReparentArgs struct {
	hwndIdx       int
	failCreate    bool
	failSetBounds bool
	failCommit    bool
}

type wv2DCompRemoveArgs struct {
	hwndIdx    int
	reRegister bool
}

type wv2PopupArgs struct {
	deferSetup  bool
	closeParent bool
	bindClose   bool
}

type wv2EvalSnapArgs struct {
	isSnap bool
	cancel bool
}

type wv2SchemeArgs struct {
	panicHandler bool
	closeRace    bool
}

func wv2StatefulConfig() stateful.Config[*wv2HomunSUT, wv2Model] {
	createRule := stateful.Rule("Create", 14,
		func(_ wv2Model) homun.Gen[wv2CreateArgs] {
			return homun.Custom(func(s *homun.Source) wv2CreateArgs {
				return wv2CreateArgs{
					storeIdx:     s.Draw(gen.IntRange(0, 1)),
					ephemeral:    s.Draw(gen.Bool()),
					hwndIdx:      s.Draw(gen.IntRange(0, 2)),
					proxyIdx:     s.Draw(gen.IntRange(0, 2)),
					invalidCfg:   s.Draw(gen.IntRange(0, 15)) == 0,
					deferScripts: s.Draw(gen.IntRange(0, 3)) == 0,
					syncEnvFail:  s.Draw(gen.IntRange(0, 15)) == 0,
				}
			})
		},
		func(sut *wv2HomunSUT, a wv2CreateArgs) wv2CreateRes {
			sut.be.mu.Lock()
			sut.be.deferScripts = a.deferScripts
			sut.be.syncEnvFail = a.syncEnvFail
			sut.be.mu.Unlock()

			cfg := Config{
				StoreID:    fmt.Sprintf("store-%d", a.storeIdx),
				Ephemeral:  a.ephemeral,
				InitialURL: "https://example.com/",
			}
			switch a.proxyIdx {
			case 1:
				cfg.ProxyURL = "http://127.0.0.1:8080"
			case 2:
				cfg.ProxyURL = "http://127.0.0.1:9090"
			}
			if a.invalidCfg {
				cfg.ProxyURL = "bad://proxy"
			}
			hwnd := wv2HomunHWNDs[a.hwndIdx]
			rec := &wv2HomunViewRec{ephemeral: a.ephemeral, cbGen: 1}
			cb := sut.makeCallbacks(rec)
			resolveUDF := func(c Config) (string, error) {
				if c.Ephemeral {
					sut.ephemSeq++
					return fmt.Sprintf("/ephem/%d", sut.ephemSeq), nil
				}
				return fmt.Sprintf("/udf/%s/%s", c.StoreID, c.ProxyURL), nil
			}
			v, err := sut.mgr.Create(cfg, HostTarget{WindowHandle: hwnd, Scale: 1.5, Generation: 1}, cb, resolveUDF)
			if err != nil {
				return wv2CreateRes{idx: -1, sn: sut.snap()}
			}
			rec.v = v
			sut.views = append(sut.views, rec)
			return wv2CreateRes{idx: len(sut.views) - 1, sn: sut.snap()}
		},
		func(m *wv2Model, _ wv2CreateArgs, res wv2CreateRes) error {
			if res.idx >= 0 {
				m.Views.Add(res.idx)
			}
			applyWV2Snap(m, res.sn)
			return nil
		},
		stateful.RuleOpts[wv2Model, wv2CreateArgs]{
			Pre: func(m wv2Model, _ wv2CreateArgs) bool { return m.Views.Len() < 5 },
		},
	)

	drainMainRule := stateful.Rule("DrainMain", 18,
		func(_ wv2Model) homun.Gen[bool] { return gen.IntRange(0, 3).Map(func(n int) bool { return n == 0 }) },
		func(sut *wv2HomunSUT, single bool) wv2SyncSnap {
			if single {
				sut.be.drainOne()
			} else {
				sut.be.drainMain()
			}
			return sut.snap()
		},
		func(m *wv2Model, _ bool, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
		stateful.RuleOpts[wv2Model, bool]{
			Pre: func(m wv2Model, _ bool) bool { return m.HasMainQueue },
		},
	)

	completeEnvRule := stateful.Rule("CompleteEnv", 18,
		func(_ wv2Model) homun.Gen[wv2CompleteEnvArgs] {
			return homun.Custom(func(s *homun.Source) wv2CompleteEnvArgs {
				return wv2CompleteEnvArgs{
					pick: s.Draw(gen.IntRange(0, 3)),
					fail: s.Draw(gen.IntRange(0, 9)) == 0,
					nilH: s.Draw(gen.IntRange(0, 11)) == 0,
				}
			})
		},
		func(sut *wv2HomunSUT, a wv2CompleteEnvArgs) wv2SyncSnap {
			sut.be.mu.Lock()
			if len(sut.be.pendingEnvs) == 0 {
				sut.be.mu.Unlock()
				return sut.snap()
			}
			idx := a.pick % len(sut.be.pendingEnvs)
			pe := sut.be.pendingEnvs[idx]
			sut.be.pendingEnvs = append(sut.be.pendingEnvs[:idx], sut.be.pendingEnvs[idx+1:]...)
			sut.be.mu.Unlock()

			sut.be.RunMain(func() {
				pe.env.mu.Lock()
				pe.env.completed = true
				if a.fail || a.nilH {
					pe.env.failed = true
				}
				pe.env.mu.Unlock()
				switch {
				case a.fail:
					pe.done(nil, errors.New("env create failed"))
				case a.nilH:
					pe.done(nil, nil)
				default:
					pe.done(pe.env, nil)
				}
			})
			return sut.snap()
		},
		func(m *wv2Model, _ wv2CompleteEnvArgs, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
		stateful.RuleOpts[wv2Model, wv2CompleteEnvArgs]{
			Pre: func(m wv2Model, _ wv2CompleteEnvArgs) bool { return m.HasPendingEnvs },
		},
	)

	completeCtrlRule := stateful.Rule("CompleteCtrl", 18,
		func(_ wv2Model) homun.Gen[wv2CompleteCtrlArgs] {
			return homun.Custom(func(s *homun.Source) wv2CompleteCtrlArgs {
				return wv2CompleteCtrlArgs{
					pick:       s.Draw(gen.IntRange(0, 3)),
					fail:       s.Draw(gen.IntRange(0, 9)) == 0,
					failRoot:   s.Draw(gen.IntRange(0, 11)) == 0,
					failSetup:  s.Draw(gen.IntRange(0, 11)) == 0,
					deferSetup: s.Draw(gen.IntRange(0, 2)) == 0,
				}
			})
		},
		func(sut *wv2HomunSUT, a wv2CompleteCtrlArgs) wv2SyncSnap {
			sut.be.mu.Lock()
			if len(sut.be.pendingCtrls) == 0 {
				sut.be.mu.Unlock()
				return sut.snap()
			}
			idx := a.pick % len(sut.be.pendingCtrls)
			pc := sut.be.pendingCtrls[idx]
			sut.be.pendingCtrls = append(sut.be.pendingCtrls[:idx], sut.be.pendingCtrls[idx+1:]...)
			sut.be.mu.Unlock()

			if a.fail {
				pc.ctrl.mu.Lock()
				pc.ctrl.teardownCnt = 1
				pc.ctrl.mu.Unlock()
				sut.be.RunMain(func() { pc.done(nil, errors.New("ctrl create failed")) })
				return sut.snap()
			}
			pc.ctrl.mu.Lock()
			pc.ctrl.failRootVisual = a.failRoot
			pc.ctrl.deferSetup = a.deferSetup
			if a.failSetup && !a.deferSetup {
				pc.ctrl.setupErr = errors.New("sync setup init failed")
			}
			pc.ctrl.mu.Unlock()
			sut.be.RunMain(func() { pc.done(pc.ctrl, nil) })
			return sut.snap()
		},
		func(m *wv2Model, _ wv2CompleteCtrlArgs, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
		stateful.RuleOpts[wv2Model, wv2CompleteCtrlArgs]{
			Pre: func(m wv2Model, _ wv2CompleteCtrlArgs) bool { return m.HasPendingCtrls },
		},
	)

	completeScriptRule := stateful.Rule("CompleteScript", 16,
		func(_ wv2Model) homun.Gen[wv2CompleteScriptArgs] {
			return homun.Custom(func(s *homun.Source) wv2CompleteScriptArgs {
				return wv2CompleteScriptArgs{pick: s.Draw(gen.IntRange(0, 3)), fail: s.Draw(gen.IntRange(0, 6)) == 0}
			})
		},
		func(sut *wv2HomunSUT, a wv2CompleteScriptArgs) wv2SyncSnap {
			sut.be.mu.Lock()
			var readyCtrls []*wv2HomunCtrl
			for _, c := range sut.be.allCtrls {
				c.mu.Lock()
				if c.setupReadyFn != nil {
					readyCtrls = append(readyCtrls, c)
				}
				c.mu.Unlock()
			}
			sut.be.mu.Unlock()
			if len(readyCtrls) == 0 {
				return sut.snap()
			}
			c := readyCtrls[a.pick%len(readyCtrls)]
			c.mu.Lock()
			fn := c.setupReadyFn
			c.setupReadyFn = nil
			c.setupFinished = true
			c.mu.Unlock()
			if fn != nil {
				sut.be.RunMain(func() {
					if a.fail {
						fn(errors.New("AddScript failed"))
					} else {
						fn(nil)
					}
				})
			}
			return sut.snap()
		},
		func(m *wv2Model, _ wv2CompleteScriptArgs, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
		stateful.RuleOpts[wv2Model, wv2CompleteScriptArgs]{
			Pre: func(m wv2Model, _ wv2CompleteScriptArgs) bool { return m.HasPendingScripts },
		},
	)

	timeoutRule := stateful.BundleRule("Timeout", 1,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		nil,
		func(sut *wv2HomunSUT, idx int, _ struct{}) wv2SyncSnap {
			v := sut.views[idx].v
			sut.be.RunMain(func() {
				v.abortCreateMain(errors.New("webview: timed out creating WebView2 view"))
			})
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ struct{}, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	layoutRule := stateful.BundleRule("LayoutAndState", 4,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[int] { return gen.IntRange(0, 7) },
		func(sut *wv2HomunSUT, idx int, op int) wv2SyncSnap {
			v := sut.views[idx].v
			switch op {
			case 0:
				v.SetBounds(image.Rect(0, 0, 400, 300), image.Rect(0, 0, 380, 280), 1.5)
			case 1:
				v.SetVisible(true)
			case 2:
				v.SetVisible(false)
			case 3:
				v.SetVisibleRegion([]image.Rectangle{image.Rect(0, 0, 100, 100), image.Rect(120, 0, 200, 100)})
			case 4:
				v.SetZoom(1.25)
			case 5:
				v.Focus()
			case 6:
				v.Blur()
			case 7:
				v.WindowMoved()
			}
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ int, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	navRule := stateful.BundleRule("Navigation", 3,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[int] { return gen.IntRange(0, 5) },
		func(sut *wv2HomunSUT, idx int, op int) wv2SyncSnap {
			v := sut.views[idx].v
			switch op {
			case 0:
				v.LoadURL("https://example.com/page")
			case 1:
				v.LoadHTML("<h1>hi</h1>", "https://example.com/")
			case 2:
				v.Reload()
			case 3:
				v.Stop()
			case 4:
				v.Back()
			case 5:
				v.Forward()
			}
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ int, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	navCompletedRule := stateful.BundleRule("NavigationCompleted", 6,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[bool] { return gen.Bool() },
		func(sut *wv2HomunSUT, idx int, success bool) wv2SyncSnap {
			v := sut.views[idx].v
			sut.be.RunMain(func() {
				if success {
					v.handleNavigationCompleted(true, 0)
				} else {
					v.handleNavigationCompleted(false, 404)
				}
			})
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ bool, sn wv2SyncSnap) error {
			m.ReachedNavComplete = true
			applyWV2Snap(m, sn)
			return nil
		},
		stateful.BundleRuleOpts[wv2Model, int, bool]{
			Pre: func(m wv2Model, _ int, _ bool) bool { return m.HasViewWithCtrl },
		},
	)

	inputRule := stateful.BundleRule("InputAndEvents", 4,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[int] { return gen.IntRange(0, 7) },
		func(sut *wv2HomunSUT, idx int, op int) wv2SyncSnap {
			rec := sut.views[idx]
			v := rec.v
			switch op {
			case 0:
				v.SendPointer(PointerInput{Kind: PointerEnter, X: 10, Y: 10})
				v.SendPointer(PointerInput{Kind: PointerDown, X: 10, Y: 10, Button: PointerButtonLeft, Buttons: PointerButtonLeft.Mask(), ClickCount: 2})
				v.SendPointer(PointerInput{Kind: PointerUp, X: 10, Y: 10, Button: PointerButtonLeft, ClickCount: 2})
				v.SendPointer(PointerInput{Kind: PointerLeave, X: 10, Y: 10})
			case 1:
				v.SendWheel(WheelInput{X: 10, Y: 10, DeltaX: 15, DeltaY: -25})
			case 2:
				sut.be.RunMain(func() {
					_ = v.handleAcceleratorKeyPressed(wv2KeyEventKeyDown, 'A', ggwd.Mods{Ctrl: true}, false)
					_ = v.handleAcceleratorKeyPressed(wv2KeyEventKeyUp, 'A', ggwd.Mods{Ctrl: true}, false)
				})
			case 3:
				sut.be.RunMain(func() {
					v.handleCursorChanged(idcHand)
					_ = v.Cursor()
					v.handleCursorChanged(idcIBeam)
				})
			case 4:
				rec.mu.Lock()
				rec.titleSeqSent++
				n := rec.titleSeqSent
				rec.mu.Unlock()
				sut.be.RunMain(func() { v.handleTitleChanged(fmt.Sprintf("seq:%d", n)) })
			case 5:
				sut.be.RunMain(func() { v.handleSourceChanged("https://example.com/nav") })
			case 6:
				sut.be.RunMain(func() { v.handleWindowCloseRequested() })
			case 7:
				sut.be.RunMain(func() {
					v.handleNavigationStarting("https://example.com/start", true)
					v.handleNavStateChanged(true, false)
					v.handleFocusChanged(true)
				})
			}
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ int, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	reparentRule := stateful.BundleRule("Reparent", 6,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[wv2ReparentArgs] {
			return homun.Custom(func(s *homun.Source) wv2ReparentArgs {
				return wv2ReparentArgs{
					hwndIdx:       s.Draw(gen.IntRange(0, 2)),
					failCreate:    s.Draw(gen.IntRange(0, 6)) == 0,
					failSetBounds: s.Draw(gen.IntRange(0, 6)) == 0,
					failCommit:    s.Draw(gen.IntRange(0, 6)) == 0,
				}
			})
		},
		func(sut *wv2HomunSUT, idx int, a wv2ReparentArgs) wv2SyncSnap {
			rec := sut.views[idx]
			hwnd := wv2HomunHWNDs[a.hwndIdx]
			if h := sut.hosts[hwnd]; h != nil {
				h.mu.Lock()
				h.failCreate = a.failCreate
				h.failSetBounds = a.failSetBounds
				h.failCommit = a.failCommit
				h.mu.Unlock()
			}
			rec.mu.Lock()
			rec.cbGen++
			nextGen := rec.cbGen
			rec.mu.Unlock()
			_ = rec.v.Reparent(HostTarget{WindowHandle: hwnd, Scale: 2.0, Generation: nextGen}, sut.makeCallbacks(rec))
			if h := sut.hosts[hwnd]; h != nil {
				h.mu.Lock()
				h.failCreate = false
				h.failSetBounds = false
				h.failCommit = false
				h.mu.Unlock()
			}
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ wv2ReparentArgs, sn wv2SyncSnap) error {
			m.ReachedReparent = true
			applyWV2Snap(m, sn)
			return nil
		},
	)

	processFailedRule := stateful.BundleRule("ProcessFailed", 8,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[uint32] { return gen.UintRange[uint32](0, 6) },
		func(sut *wv2HomunSUT, idx int, kind uint32) struct {
			fired bool
			sn    wv2SyncSnap
		} {
			v := sut.views[idx].v
			v.mu.Lock()
			hasCtrl := v.ctrl != nil && v.state != wv2StateClosed && v.state != wv2StateFailed
			v.mu.Unlock()
			if !hasCtrl {
				return struct {
					fired bool
					sn    wv2SyncSnap
				}{false, sut.snap()}
			}
			sut.be.RunMain(func() { v.handleProcessFailedMain(kind) })
			return struct {
				fired bool
				sn    wv2SyncSnap
			}{true, sut.snap()}
		},
		func(m *wv2Model, _ int, _ uint32, res struct {
			fired bool
			sn    wv2SyncSnap
		}) error {
			if res.fired {
				m.ReachedProcessFail = true
			}
			applyWV2Snap(m, res.sn)
			return nil
		},
		stateful.BundleRuleOpts[wv2Model, int, uint32]{
			Pre: func(m wv2Model, _ int, _ uint32) bool { return m.HasViewWithCtrl },
		},
	)

	browserExitedRule := stateful.Rule("BrowserProcessExited", 5,
		func(_ wv2Model) homun.Gen[int] { return gen.IntRange(0, 4) },
		func(sut *wv2HomunSUT, pick int) wv2SyncSnap {
			sut.be.mu.Lock()
			var live []*wv2HomunEnv
			for _, e := range sut.be.allEnvs {
				e.mu.Lock()
				if e.completed && !e.failed && !e.browserExited {
					live = append(live, e)
				}
				e.mu.Unlock()
			}
			sut.be.mu.Unlock()
			if len(live) == 0 {
				return sut.snap()
			}
			e := live[pick%len(live)]
			e.mu.Lock()
			e.browserExited = true
			fn := e.onBrowserExited
			e.mu.Unlock()
			if fn != nil {
				sut.be.RunMain(fn)
			}
			return sut.snap()
		},
		func(m *wv2Model, _ int, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
		stateful.RuleOpts[wv2Model, int]{
			Pre: func(m wv2Model, _ int) bool { return m.HasLiveEnvs },
		},
	)

	dcompHostRemovedRule := stateful.StaticRule("DCompHostRemoved", 3,
		homun.Custom(func(s *homun.Source) wv2DCompRemoveArgs {
			return wv2DCompRemoveArgs{
				hwndIdx:    s.Draw(gen.IntRange(0, 2)),
				reRegister: s.Draw(gen.Bool()),
			}
		}),
		func(sut *wv2HomunSUT, a wv2DCompRemoveArgs) wv2SyncSnap {
			hwnd := wv2HomunHWNDs[a.hwndIdx]
			if a.reRegister {
				sut.registerFreshHost(hwnd)
			} else {
				delete(sut.hosts, hwnd)
				UnregisterDCompHost(hwnd)
			}
			return sut.snap()
		},
		func(m *wv2Model, _ wv2DCompRemoveArgs, sn wv2SyncSnap) error {
			m.ReachedDCompRemove = true
			applyWV2Snap(m, sn)
			return nil
		},
	)

	popupRule := stateful.BundleRule("Popup", 7,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[wv2PopupArgs] {
			return homun.Custom(func(s *homun.Source) wv2PopupArgs {
				return wv2PopupArgs{
					deferSetup:  s.Draw(gen.Bool()),
					closeParent: s.Draw(gen.Bool()),
					bindClose:   s.Draw(gen.Bool()),
				}
			})
		},
		func(sut *wv2HomunSUT, parentIdx int, a wv2PopupArgs) wv2CreateRes {
			parent := sut.views[parentIdx].v
			parent.mu.Lock()
			envEntry := parent.envEntry
			target := parent.target
			dcomp := parent.dcomp
			cfg := parent.cfg
			parent.mu.Unlock()
			if envEntry == nil {
				return wv2CreateRes{idx: -1, sn: sut.snap()}
			}
			envEntry.addViewRef()
			sut.be.mu.Lock()
			sut.be.nextCtrlID++
			ctrl := newWV2HomunCtrl(sut.be.nextCtrlID, target.WindowHandle, a.deferSetup)
			sut.be.allCtrls = append(sut.be.allCtrls, ctrl)
			sut.be.mu.Unlock()

			var child *wv2ViewState
			sut.be.RunMain(func() {
				sut.mgr.finishPopupMain(envEntry, ctrl, cfg, target, dcomp, func(c *wv2ViewState, _ error) {
					child = c
				})
			})
			if a.closeParent {
				parent.Close()
			}
			if child == nil {
				sut.mgr.mu.Lock()
				for _, v := range sut.mgr.views {
					v.mu.Lock()
					if v.ctrl == ctrl {
						child = v
					}
					v.mu.Unlock()
				}
				sut.mgr.mu.Unlock()
			}
			if child == nil {
				return wv2CreateRes{idx: -1, sn: sut.snap()}
			}
			rec := &wv2HomunViewRec{v: child, ephemeral: envEntry.ephemeral}
			if a.bindClose {
				child.BindPopupClose(func() {
					rec.mu.Lock()
					rec.popupCloses++
					rec.mu.Unlock()
				})
			}
			sut.views = append(sut.views, rec)
			return wv2CreateRes{idx: len(sut.views) - 1, sn: sut.snap()}
		},
		func(m *wv2Model, _ int, _ wv2PopupArgs, res wv2CreateRes) error {
			if res.idx >= 0 {
				m.Views.Add(res.idx)
				m.ReachedPopup = true
			}
			applyWV2Snap(m, res.sn)
			return nil
		},
		stateful.BundleRuleOpts[wv2Model, int, wv2PopupArgs]{
			Pre: func(m wv2Model, _ int, _ wv2PopupArgs) bool { return m.HasViewWithEnv && m.Views.Len() < 5 },
		},
	)

	evalSnapRule := stateful.BundleRule("EvalAndSnapshot", 2,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[wv2EvalSnapArgs] {
			return homun.Custom(func(s *homun.Source) wv2EvalSnapArgs {
				return wv2EvalSnapArgs{isSnap: s.Draw(gen.Bool()), cancel: s.Draw(gen.Bool())}
			})
		},
		func(sut *wv2HomunSUT, idx int, a wv2EvalSnapArgs) wv2SyncSnap {
			v := sut.views[idx].v
			v.mu.Lock()
			isReady := v.state == wv2StateReady
			v.mu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
			if a.cancel || !isReady {
				// Avoid sleeping when view is pending; still exercises cancelled/pending waitReady path.
				if a.cancel {
					cancel()
				}
			}
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				if a.isSnap {
					_, _ = v.Snapshot(ctx)
				} else {
					_, _ = v.EvalJS(ctx, "1+1")
				}
			}()
			if isReady && !a.cancel {
				for range 50 {
					sut.be.drainMain()
					select {
					case <-done:
						return sut.snap()
					default:
						time.Sleep(50 * time.Microsecond)
					}
				}
			}
			cancel()
			<-done
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ wv2EvalSnapArgs, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	customSchemeRule := stateful.BundleRule("CustomScheme", 2,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		func(_ int, _ wv2Model) homun.Gen[wv2SchemeArgs] {
			return homun.Custom(func(s *homun.Source) wv2SchemeArgs {
				return wv2SchemeArgs{panicHandler: s.Draw(gen.Bool()), closeRace: s.Draw(gen.Bool())}
			})
		},
		func(sut *wv2HomunSUT, idx int, a wv2SchemeArgs) wv2SyncSnap {
			v := sut.views[idx].v
			req, _ := http.NewRequest("GET", "app://test/item", nil)
			var completed atomic.Int32
			sut.schemeWG.Add(1)
			doneCh := make(chan struct{})
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if a.panicHandler {
					panic("boom in scheme handler")
				}
				w.Header().Set("X-Test", "ok")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte("payload"))
			})
			dispatchCustomSchemeOffSTA(sut.be.PostMain, handler, req, func(_ int, _ string, _ string, _ []byte) {
				completed.Add(1)
				close(doneCh)
			})
			if a.closeRace {
				v.Close()
			}
			go func() {
				defer sut.schemeWG.Done()
				<-doneCh
			}()
			for range 100 {
				sut.be.drainMain()
				if completed.Load() > 0 {
					break
				}
				time.Sleep(time.Millisecond)
			}
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ wv2SchemeArgs, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	closeRule := stateful.BundleRule("Close", 4,
		func(m wv2Model) stateful.Bundle[int] { return m.Views },
		nil,
		func(sut *wv2HomunSUT, idx int, _ struct{}) wv2SyncSnap {
			sut.views[idx].v.Close()
			return sut.snap()
		},
		func(m *wv2Model, _ int, _ struct{}, sn wv2SyncSnap) error { applyWV2Snap(m, sn); return nil },
	)

	return stateful.Config[*wv2HomunSUT, wv2Model]{
		NewSUT:   newWV2HomunSUT,
		CloseSUT: func(sut *wv2HomunSUT) { sut.closeAll() },
		NewModel: newWV2Model,
		MaxSteps: 36,
		Actions: []stateful.ActionSpec[*wv2HomunSUT, wv2Model]{
			createRule,
			drainMainRule,
			completeEnvRule,
			completeCtrlRule,
			completeScriptRule,
			timeoutRule,
			layoutRule,
			navRule,
			navCompletedRule,
			inputRule,
			reparentRule,
			processFailedRule,
			browserExitedRule,
			dcompHostRemovedRule,
			popupRule,
			evalSnapRule,
			customSchemeRule,
			closeRule,
		},
		CheckInvariant: func(sut *wv2HomunSUT, _ wv2Model) error {
			return sut.checkInvariants(false)
		},
		AfterStep: func(t *homun.T, _ *wv2HomunSUT, m wv2Model) {
			score := float64(min(m.ReadyCount, 2)*10 + min(m.Views.Len(), 2)*2)
			if m.HasRenderRecover {
				score += 20
			}
			if m.HasProcessFailed {
				score += 20
			}
			if m.HasSameViewBoth {
				score += 50
			}
			if m.ReachedNavComplete {
				score += 10
			}
			if m.ReachedReparent {
				score += 5
			}
			if m.ReachedDCompRemove {
				score += 5
			}
			t.Classify("wv2_render_recover", m.HasRenderRecover)
			t.Classify("wv2_browser_failed", m.HasProcessFailed)
			t.Classify("wv2_render_and_browser_failed", m.HasSameViewBoth)
			t.Target(score)
		},
		Final: func(t *homun.T, sut *wv2HomunSUT, m wv2Model) {
			t.Cover("reached_ready", 5, m.ReachedReady)
			t.Cover("reached_reparent", 15, m.ReachedReparent)
			t.Cover("reached_dcomp_remove", 15, m.ReachedDCompRemove)
			t.Cover("reached_process_fail", 2, m.ReachedProcessFail)
			t.Cover("reached_popup", 2, m.ReachedPopup)
			sut.closeAll()
			if err := sut.checkInvariants(true); err != nil {
				t.Fatalf("final invariant failed: %v", err)
			}
		},
	}
}

func TestWV2ViewStateStatefulHomun(t *testing.T) {
	stateful.Run(t, wv2StatefulConfig(),
		homun.WithPropID("wv2_view_state_stateful"),
		homun.WithSwarm(),
		homun.WithWorkers(1),
	)
}

func FuzzWV2ViewStateStatefulHomun(f *testing.F) {
	homun.Fuzz(f, stateful.Property(wv2StatefulConfig()),
		homun.WithPropID("wv2_view_state_stateful"),
	)
}

func TestWV2MinedRegressions(t *testing.T) {
	// W6 strict replay: ProcessFailed(BrowserExited) + ProcessFailed(RenderExited) + NavigationCompleted(true)
	// previously resurrected Presentable()=true on a fatally crashed browser view.
	homun.Replay(t,
		"v1:b75fa5e5:36:ed988676d3055c83:010000000000010001010100010200010101030001010101010b0000010b000101080001",
		stateful.Property(wv2StatefulConfig()),
		homun.WithPropID("wv2_view_state_stateful"),
	)

	// W1: Mined token v1:b75fa5e5:16:af7ce2aced741f7b:010000000000010000010a0000010500
	// ProcessFailed(BrowserExited) followed by Timeout must emit at most one fatal OnCrashed.
	t.Run("W1_SingleFatalCrashOnBrowserExitThenTimeout", func(t *testing.T) {
		sut := newWV2HomunSUT()
		defer sut.closeAll()
		var fatals atomic.Int32
		cb := Callbacks{OnCrashed: func(_ uint64, fatal bool, _ string) {
			if fatal {
				fatals.Add(1)
			}
		}}
		v, err := sut.mgr.Create(Config{}, HostTarget{WindowHandle: wv2HomunHWNDs[0], Scale: 1, Generation: 1}, cb, func(Config) (string, error) {
			return "/udf/w1", nil
		})
		if err != nil {
			t.Fatal(err)
		}
		sut.views = append(sut.views, &wv2HomunViewRec{v: v})
		sut.be.RunMain(func() {
			v.handleProcessFailedMain(wv2ProcessFailedBrowserExited)
			v.handleProcessFailedMain(wv2ProcessFailedBrowserExited)
			v.abortCreateMain(errors.New("timeout"))
		})
		<-v.cbQueue.done
		if got := fatals.Load(); got != 1 {
			t.Fatalf("fatal OnCrashed count = %d, want 1", got)
		}
	})

	// W2: Mined token v1:b75fa5e5:26:06ccb6c7abfc6385:010000000000010001010e0000000102000101010d0001000000
	// Tearing down a controller while SetupInit is still deferred must NOT call UnregisterUIA.
	t.Run("W2_NoUnmatchedUnregisterUIAOnDeferredSetupClose", func(t *testing.T) {
		sut := newWV2HomunSUT()
		defer sut.closeAll()
		v, err := sut.mgr.Create(Config{}, HostTarget{WindowHandle: wv2HomunHWNDs[0], Scale: 1, Generation: 1}, Callbacks{}, func(Config) (string, error) {
			return "/udf/w2", nil
		})
		if err != nil {
			t.Fatal(err)
		}
		sut.views = append(sut.views, &wv2HomunViewRec{v: v})
		sut.be.drainMain()
		pe := sut.be.pendingEnvs[0]
		sut.be.pendingEnvs = nil
		sut.be.RunMain(func() { pe.env.completed = true; pe.done(pe.env, nil) })
		pc := sut.be.pendingCtrls[0]
		sut.be.pendingCtrls = nil
		pc.ctrl.deferSetup = true
		sut.be.RunMain(func() { pc.done(pc.ctrl, nil) })
		v.Close()
		sut.be.drainMain()
		if len(pc.ctrl.violations) > 0 {
			t.Fatalf("unexpected UIA/controller violations: %v", pc.ctrl.violations)
		}
		if pc.ctrl.uiaTotalReg != 0 || pc.ctrl.uiaTotalUnreg != 0 {
			t.Fatalf("UIA reg=%d unreg=%d, want 0/0", pc.ctrl.uiaTotalReg, pc.ctrl.uiaTotalUnreg)
		}
	})

	// W3: Mined token v1:b75fa5e5:31:ba22e26bdb5796ac:01000000000001000101010001020001010103000101010001090001000000
	// Failed Reparent must roll back target/visual cleanly and mark Presentable()=false.
	t.Run("W3_FailedReparentRollback", func(t *testing.T) {
		sut := newWV2HomunSUT()
		defer sut.closeAll()
		v, err := sut.mgr.Create(Config{}, HostTarget{WindowHandle: wv2HomunHWNDs[0], Scale: 1, Generation: 1}, Callbacks{}, func(Config) (string, error) {
			return "/udf/w3", nil
		})
		if err != nil {
			t.Fatal(err)
		}
		sut.views = append(sut.views, &wv2HomunViewRec{v: v})
		sut.be.drainMain()
		pe := sut.be.pendingEnvs[0]
		sut.be.pendingEnvs = nil
		sut.be.RunMain(func() { pe.env.completed = true; pe.done(pe.env, nil) })
		pc := sut.be.pendingCtrls[0]
		sut.be.pendingCtrls = nil
		sut.be.RunMain(func() { pc.done(pc.ctrl, nil) })
		if !v.Presentable() {
			t.Fatal("expected view to be presentable")
		}
		sut.hosts[wv2HomunHWNDs[1]].failCommit = true
		if err := v.Reparent(HostTarget{WindowHandle: wv2HomunHWNDs[1], Scale: 1, Generation: 2}, Callbacks{}); err == nil {
			t.Fatal("expected Reparent commit error")
		}
		if v.Presentable() {
			t.Fatal("Presentable() must be false after failed Reparent")
		}
		if err := sut.checkInvariants(false); err != nil {
			t.Fatalf("invariant violation after failed Reparent: %v", err)
		}
	})

	// W4: Mined token v1:b75fa5e5:27:0553d673800a6688:0100000000000100010101000102000101010c0000010d00000000
	// DCompHostRemoved mid-create must NOT allow completeReadyMain to set Presentable()=true without a visual.
	t.Run("W4_DCompRemovedMidCreateNotPresentable", func(t *testing.T) {
		sut := newWV2HomunSUT()
		defer sut.closeAll()
		v, err := sut.mgr.Create(Config{}, HostTarget{WindowHandle: wv2HomunHWNDs[0], Scale: 1, Generation: 1}, Callbacks{}, func(Config) (string, error) {
			return "/udf/w4", nil
		})
		if err != nil {
			t.Fatal(err)
		}
		sut.views = append(sut.views, &wv2HomunViewRec{v: v})
		sut.be.drainMain()
		pe := sut.be.pendingEnvs[0]
		sut.be.pendingEnvs = nil
		sut.be.RunMain(func() { pe.env.completed = true; pe.done(pe.env, nil) })
		UnregisterDCompHost(wv2HomunHWNDs[0])
		delete(sut.hosts, wv2HomunHWNDs[0])
		pc := sut.be.pendingCtrls[0]
		sut.be.pendingCtrls = nil
		sut.be.RunMain(func() { pc.done(pc.ctrl, nil) })
		if v.Presentable() {
			t.Fatal("Presentable() must be false when DCompHost was removed mid-create")
		}
	})

	// W5: Mined token v1:b75fa5e5:31:d5d74efd818bb1ac:01000000000001000101010001020001010109000100000001030001010100
	// Reparenting a CtrlPending view to a new HWND must call PutParentWindow(newHWND) in completeReadyMain.
	t.Run("W5_ReparentWhileCtrlPendingUpdatesParentWindow", func(t *testing.T) {
		sut := newWV2HomunSUT()
		defer sut.closeAll()
		v, err := sut.mgr.Create(Config{}, HostTarget{WindowHandle: wv2HomunHWNDs[0], Scale: 1, Generation: 1}, Callbacks{}, func(Config) (string, error) {
			return "/udf/w5", nil
		})
		if err != nil {
			t.Fatal(err)
		}
		sut.views = append(sut.views, &wv2HomunViewRec{v: v})
		sut.be.drainMain()
		pe := sut.be.pendingEnvs[0]
		sut.be.pendingEnvs = nil
		sut.be.RunMain(func() { pe.env.completed = true; pe.done(pe.env, nil) })
		if err := v.Reparent(HostTarget{WindowHandle: wv2HomunHWNDs[1], Scale: 1, Generation: 2}, Callbacks{}); err != nil {
			t.Fatal(err)
		}
		pc := sut.be.pendingCtrls[0]
		sut.be.pendingCtrls = nil
		sut.be.RunMain(func() { pc.done(pc.ctrl, nil) })
		if pc.ctrl.parentHWND != wv2HomunHWNDs[1] {
			t.Fatalf("ctrl.parentHWND = %#x, want %#x", pc.ctrl.parentHWND, wv2HomunHWNDs[1])
		}
	})
}

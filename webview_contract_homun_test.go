package ggui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// WebView Contract v2 aggressive stateful + Bundle + Swarm + CoverageGuided +
// Fuzz test harness driving two WindowProbes sharing one MockDriver across:
//  1. Presentable() transitions & OnInvalidate (placeholder <-> hole/texture)
//  2. OnCrashed recoverable & fatal backoff (250ms/500ms/1s, 3/60s, crashHold,
//     60s expiry, LoadURL/LoadHTML/Reload clearing hold across windows)
//  3. PointerInputView & CursorView routing, drag capture outside bounds,
//     multi-click (500ms/4px), diagonal WheelInput split, occlusion, and zero
//     OS pass-through when PointerInputView is implemented
//  4. KeyInputView in RenderTexture mode + KeyA==0 shortcuts (bare/Cmd+A/
//     Cmd+Shift+A/exclusive A) + Blur releasing all held keys
//  5. Early popup BindPopupClose & Reparent replay races via stateful.Bundle
//  6. PaintDrainer.DrainOnPaint, VisibleRegionView.SetVisibleRegion,
//     WindowMoveView.WindowMoved, detachAll pending-hides flush, and
//     EvalJS/Snapshot ErrWebViewUIThread rejection.

const (
	wvcWins      = 2
	wvcBaseCtrls = 2

	wvcPtOther     = 0
	wvcPtSlotA     = 1
	wvcPtSlotANear = 2 // within 4px slop of SlotA
	wvcPtSlotFar   = 3 // >4px from SlotA, still unoccluded
	wvcPtPopover   = 4 // inside slot AND inside popover
	wvcPtModal     = 5 // inside slot AND inside modal
	wvcPtOutside   = 6
	wvcNumPts      = 7
)

var wvcWinSize = Sz(480, 300)

type wvcClock struct {
	mu sync.Mutex
	t  time.Time
}

func newWVCClock() *wvcClock {
	return &wvcClock{t: time.Unix(1_900_000_000, 0)}
}

func (c *wvcClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *wvcClock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type wvcGeom struct {
	other   Rect
	slot    Rect
	popover Rect
	modal   Rect
}

func wvcGeometry(win int) wvcGeom {
	g := wvcGeom{
		other:   Rct(Pt(10, 10), Sz(50, 50)),
		slot:    Rct(Pt(80, 30), Sz(300, 200)),
		popover: Rct(Pt(280, 70), Sz(160, 80)),
		modal:   Rct(Pt(160, 170), Sz(150, 110)),
	}
	if win == 1 {
		g.slot = Rct(Pt(100, 40), Sz(260, 180))
	}
	return g
}

func (g wvcGeom) point(target int) Point {
	switch target {
	case wvcPtOther:
		return Pt(35, 35)
	case wvcPtSlotA:
		return Pt(g.slot.Origin.X+40, g.slot.Origin.Y+40)
	case wvcPtSlotANear:
		return Pt(g.slot.Origin.X+42, g.slot.Origin.Y+42)
	case wvcPtSlotFar:
		return Pt(g.slot.Origin.X+90, g.slot.Origin.Y+40)
	case wvcPtPopover:
		return Pt(320, 110)
	case wvcPtModal:
		return Pt(220, 200)
	default:
		return Pt(450, 270)
	}
}

func wvcPtName(target int) string {
	return [...]string{"other", "slotA", "slotANear", "slotFar", "popover", "modal", "outside"}[target]
}

type wvcConfig struct {
	Mode             webview.RenderMode
	PointerInput     bool
	CreatePending    bool
	ReplayOnReparent bool
	DeferPresents    bool
	ExclusiveA       bool
}

var wvcConfigGen = homun.Custom(func(s *homun.Source) wvcConfig {
	mode := webview.RenderUnderlay
	if s.DrawBool(0.45) {
		mode = webview.RenderTexture
	}
	ptrInput := true
	if mode == webview.RenderUnderlay && s.DrawBool(0.35) {
		ptrInput = false
	}
	return wvcConfig{
		Mode:             mode,
		PointerInput:     ptrInput,
		CreatePending:    s.DrawBool(0.30),
		ReplayOnReparent: s.DrawBool(0.65),
		DeferPresents:    mode == webview.RenderUnderlay && s.DrawBool(0.45),
		ExclusiveA:       s.DrawBool(0.35),
	}
})

// wvcFrameObs is the pure observation captured after stepping a window.
type wvcFrameObs struct {
	Ran         bool
	Fr          WindowFrame
	DrainsDelta int
	SlotViewID  int
	SlotViewURL string
	SlotPres    bool
	SlotCursor  CursorShape
	SlotKeys    []webview.KeyInput
	PopupAdopts map[int]int
}

// --- SUT -------------------------------------------------------------------

type wvcPopupRecord struct {
	id         int
	parentID   int
	url        string
	childView  *webview.MockView
	adopted    *WebViewController
	adoptCount int
}

type wvcWindow struct {
	idx     int
	p       *WindowProbe
	geom    wvcGeom
	slot    *StateValue[int] // controller ID or -1
	popover *StateValue[bool]
	modal   *StateValue[bool]
	other   *hoverTracker
	popHit  *hoverTracker
	modHit  *hoverTracker

	scCmdA      int
	scCmdShiftA int
	scCmdK      int
	scF12       int
	scBareB     int
	scExclA     int
}

type wvcSUT struct {
	cfg wvcConfig
	clk *wvcClock
	drv *webview.MockDriver
	tex *ggfx.Image

	mu      sync.Mutex
	ctrls   map[int]*WebViewController
	popups  map[int]*wvcPopupRecord
	nextID  int
	pending map[*webview.MockView]*wvcPopupRecord

	wins [wvcWins]*wvcWindow
}

func newWVCSUT(cfg wvcConfig) *wvcSUT {
	clk := newWVCClock()
	drv := webview.NewMockDriver(cfg.Mode)
	drv.PointerInput = cfg.PointerInput
	drv.CreatePending = cfg.CreatePending
	drv.ReplayOnReparent = cfg.ReplayOnReparent
	drv.EvalHook = func(_ context.Context, _ *webview.MockView, _ string) (string, error) {
		return `"ok"`, nil
	}

	s := &wvcSUT{
		cfg:     cfg,
		clk:     clk,
		drv:     drv,
		tex:     ggfx.NewImage(4, 4),
		ctrls:   make(map[int]*WebViewController),
		popups:  make(map[int]*wvcPopupRecord),
		pending: make(map[*webview.MockView]*wvcPopupRecord),
		nextID:  wvcBaseCtrls,
	}

	for i := range wvcBaseCtrls {
		parentID := i
		c := NewWebViewController(WebViewConfig{
			StoreID:    fmt.Sprintf("wvc-%d", i),
			InitialURL: fmt.Sprintf("http://wvc-%d.localhost:3000/", i),
			OnPopup: func(child *WebViewController, rawURL string) {
				s.onPopupAdopted(parentID, child, rawURL)
			},
		})
		c.host.now = clk.now
		s.ctrls[i] = c
	}

	for wi := range s.wins {
		initSlot := -1
		if wi == 0 {
			initSlot = 0
		}
		ww := &wvcWindow{
			idx:     wi,
			geom:    wvcGeometry(wi),
			slot:    State(initSlot),
			popover: State(false),
			modal:   State(false),
			other:   &hoverTracker{},
			popHit:  &hoverTracker{},
			modHit:  &hoverTracker{},
		}
		s.wins[wi] = ww
		s.initWindowProbe(ww)
	}

	for wi := range s.wins {
		s.stepWindow(wi, wvsFlush)
		if cfg.Mode == webview.RenderTexture {
			s.stepWindow(wi, wvsFlush)
		}
	}
	s.attachTexToViews()
	return s
}

func (s *wvcSUT) initWindowProbe(ww *wvcWindow) {
	ww.p = NewWindowProbe(func() Widget {
		return FromFuncs(
			func(c Constraints, _ Env) Size { return c.Max() },
			func(c *Canvas, r Rect) { s.paintWindow(ww, c, r) },
		)
	}, wvcWinSize)
	ww.p.SetWebViewDriver(s.drv)
	ww.p.SetDeferredWebPresents(s.cfg.DeferPresents)
	w := ww.p.Window()
	w.Shortcut("cmd+a", func() { ww.scCmdA++ })
	w.Shortcut("cmd+shift+a", func() { ww.scCmdShiftA++ })
	w.Shortcut("cmd+k", func() { ww.scCmdK++ })
	w.Shortcut("f12", func() { ww.scF12++ })
	w.Shortcut("b", func() { ww.scBareB++ })
	if s.cfg.ExclusiveA {
		w.Shortcut("a", func() { ww.scExclA++ }).Exclusive()
	}
}

func (s *wvcSUT) paintWindow(ww *wvcWindow, c *Canvas, r Rect) {
	g := ww.geom
	c.FillRect(g.other, color.NRGBA{R: 60, G: 70, B: 80, A: 255})
	c.HitKey(g.other, noopKeyHandler{})
	c.HitPointer(g.other, ww.other)
	c.HitCursor(g.other, CursorShapeDefault)

	if id := reactive.Get(ww.slot); id >= 0 {
		s.mu.Lock()
		ctrl := s.ctrls[id]
		s.mu.Unlock()
		if ctrl != nil {
			c.Paint(&fixedBoxWidget{rect: g.slot, child: WebView(ctrl)}, r)
		}
	}
	if reactive.Get(ww.popover) {
		c.FillRect(g.popover, color.NRGBA{R: 30, G: 30, B: 30, A: 240})
		c.HitPointer(g.popover, ww.popHit)
		c.HitCursor(g.popover, CursorShapeDefault)
		c.onOverlayEscape(func() { reactive.Set(ww.popover, false) })
	}
	if reactive.Get(ww.modal) {
		c.FocusTrap(ww, func() { reactive.Set(ww.modal, false) }, func(dst *Canvas) {
			dst.FillRect(g.modal, color.NRGBA{R: 40, G: 40, B: 40, A: 255})
			dst.HitKey(g.modal, noopKeyHandler{})
			dst.HitPointer(g.modal, ww.modHit)
			dst.HitCursor(g.modal, CursorShapeDefault)
		})
	}
}

func (s *wvcSUT) onPopupAdopted(parentID int, child *WebViewController, rawURL string) {
	child.host.now = s.clk.now
	child.mu.Lock()
	v := child.view
	child.mu.Unlock()
	mv := unwrapMockView(v)

	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.pending[mv]
	if rec == nil {
		for _, r := range s.popups {
			if r.parentID == parentID && r.adopted == nil {
				rec = r
				break
			}
		}
	}
	if rec != nil {
		rec.adopted = child
		rec.adoptCount++
		s.ctrls[rec.id] = child
		delete(s.pending, mv)
	}
}

func unwrapMockView(v webview.View) *webview.MockView {
	switch tv := v.(type) {
	case *webview.MockView:
		return tv
	case webview.MockPointerView:
		return tv.MockView
	default:
		return nil
	}
}

func (s *wvcSUT) attachTexToViews() {
	if s.cfg.Mode != webview.RenderTexture {
		return
	}
	for _, v := range s.drv.Views {
		if v.Tex == nil {
			v.Tex = s.tex
		}
	}
}

func (s *wvcSUT) liveMockView(ctrlID int) *webview.MockView {
	s.mu.Lock()
	c := s.ctrls[ctrlID]
	s.mu.Unlock()
	if c == nil {
		return nil
	}
	return unwrapMockView(c.liveView())
}

func (s *wvcSUT) stepWindow(win int, pm wvsPresent) WindowFrame {
	p := s.wins[win].p
	fr := p.Step(16 * time.Millisecond)
	s.attachTexToViews()
	switch pm {
	case wvsFlush:
		p.FlushWebPresents()
	case wvsDrop:
		p.DropWebPresents()
	}
	return fr
}

func (s *wvcSUT) observeFrame(win int, fr WindowFrame, drainsDelta int) wvcFrameObs {
	obs := wvcFrameObs{
		Ran:         true,
		Fr:          fr,
		DrainsDelta: drainsDelta,
	}
	slotID := reactive.Peek(s.wins[win].slot)
	if slotID >= 0 {
		if mv := s.liveMockView(slotID); mv != nil {
			obs.SlotViewID = mv.ID
			obs.SlotViewURL = mv.URL
			obs.SlotPres = mv.Presentable()
			obs.SlotCursor = mv.Cursor()
			obs.SlotKeys = mv.KeyInputs()
		}
	}
	s.mu.Lock()
	if len(s.popups) > 0 {
		obs.PopupAdopts = make(map[int]int, len(s.popups))
		for id, rec := range s.popups {
			obs.PopupAdopts[id] = rec.adoptCount
		}
	}
	s.mu.Unlock()
	return obs
}

func (s *wvcSUT) stepAndObserve(win int, pm wvsPresent) wvcFrameObs {
	preDrains := s.drv.Drains()
	fr := s.stepWindow(win, pm)
	return s.observeFrame(win, fr, s.drv.Drains()-preDrains)
}

// drainAllPointerInputs returns all PointerInputs accumulated across all views
// since the last reset (and resets them).
func (s *wvcSUT) drainAllPointerInputs() map[int][]webview.PointerInput {
	var out map[int][]webview.PointerInput
	for _, v := range s.drv.Views {
		ptrs := v.PointerInputs()
		if len(ptrs) > 0 {
			if out == nil {
				out = make(map[int][]webview.PointerInput)
			}
			out[v.ID] = ptrs
		}
		v.ResetInputs()
	}
	return out
}

func (s *wvcSUT) close() {
	s.mu.Lock()
	ctrls := make([]*WebViewController, 0, len(s.ctrls))
	for _, c := range s.ctrls {
		ctrls = append(ctrls, c)
	}
	s.mu.Unlock()
	for _, c := range ctrls {
		c.Close()
	}
	for _, ww := range s.wins {
		if ww.p != nil {
			ww.p.Close()
		}
	}
	if s.tex != nil {
		s.tex.Deallocate()
	}
}

// --- Model -----------------------------------------------------------------

type wvcViewProto struct {
	inside  bool
	buttons uint8
	lastPos Point
	hasPos  bool
	held    []KeyboardKey
}

type wvcCtrlModel struct {
	id          int
	isPopup     bool
	parentID    int
	pendingAdpt bool
	adopted     bool
	pageClosed  bool
	closed      bool
	suspended   bool

	owner       int // -1, 0, 1
	viewID      int // 0 if no live native view
	presentable bool
	cursor      CursorShape
	url         string
	hasHTML     bool
	lastError   string
	focused     bool

	hasOpener    bool
	openChildren int

	// Crash backoff model
	crashes     []time.Time
	retryAt     time.Time
	crashHold   bool
	crashWindow int
	replaced    bool // a crash took the first view, and the state it had
}

type wvcWinModel struct {
	slot           int
	popover, modal bool
	shown          bool

	pubValid    bool
	fresh       bool
	pubSlot     int
	pubRevealed bool
	pubUnderlay bool
	pubPopover  bool
	pubModal    bool
	pubPtrRoute bool
	pubFocused  bool

	queued  bool
	dropped bool

	hoverTarget int
	pressedBtn  webview.PointerButton
	pressedOnWV bool
}

type wvcModel struct {
	cfg   wvcConfig
	now   time.Time
	win   [wvcWins]wvcWinModel
	ctrls map[int]*wvcCtrlModel
	views map[int]*wvcViewProto

	Popups stateful.Bundle[int]

	// Coverage counters
	covPresentableOff bool
	covPresentableOn  bool
	covRecoverable    bool
	covFatalBackoff   bool
	covCrashHold      bool
	covCrashHoldClear bool
	covCrashExpire    bool
	covPtrDragOut     bool
	covMultiClick     bool
	covDiagScroll     bool
	covOccludedPtr    bool
	covCursorChange   bool
	covTexKeyForward  bool
	covKeyAShortcut   bool
	covBlurRelease    bool
	covPopupEarly     bool
	covPopupAdopted   bool
	covPopupMounted   bool
	covWindowMove     bool
	covDetachPending  bool
	covEvalUIReject   bool
}

func newWVCModel(cfg wvcConfig) wvcModel {
	baseTime := time.Unix(1_900_000_000, 0)
	m := wvcModel{
		cfg:   cfg,
		now:   baseTime,
		ctrls: make(map[int]*wvcCtrlModel),
		views: make(map[int]*wvcViewProto),
	}
	for i := range wvcBaseCtrls {
		m.ctrls[i] = &wvcCtrlModel{
			id:          i,
			parentID:    -1,
			owner:       -1,
			presentable: !cfg.CreatePending,
			url:         fmt.Sprintf("http://wvc-%d.localhost:3000/", i),
			crashWindow: -1,
		}
	}
	c0 := m.ctrls[0]
	c0.owner = 0
	c0.viewID = 1
	c0.presentable = !cfg.CreatePending

	revealed0 := c0.presentable
	m.win[0] = wvcWinModel{
		slot:        0,
		shown:       true,
		pubValid:    true,
		fresh:       true,
		pubSlot:     0,
		pubRevealed: revealed0,
		pubUnderlay: revealed0 && cfg.Mode == webview.RenderUnderlay,
		pubPtrRoute: revealed0 && cfg.PointerInput,
		hoverTarget: -1,
	}
	m.win[1] = wvcWinModel{
		slot:        -1,
		shown:       true,
		pubValid:    true,
		fresh:       true,
		pubSlot:     -1,
		hoverTarget: -1,
	}
	return m
}

func (m *wvcModel) viewProto(viewID int) *wvcViewProto {
	vp := m.views[viewID]
	if vp == nil {
		vp = &wvcViewProto{}
		m.views[viewID] = vp
	}
	return vp
}

func (m *wvcModel) expectedRegion(win int) (slot image.Rectangle, occs []image.Rectangle) {
	wm := &m.win[win]
	if !wm.pubRevealed {
		return image.Rectangle{}, nil
	}
	g := wvcGeometry(win)
	slot = rectToImageRect(g.slot).Intersect(image.Rect(0, 0, int(wvcWinSize.W), int(wvcWinSize.H)))
	if wm.pubPopover {
		occs = append(occs, rectToImageRect(g.popover))
	}
	if wm.pubModal {
		occs = append(occs, rectToImageRect(g.modal))
	}
	return slot, occs
}

// ptrRouted reports whether what the pointer does over win's slot reaches the
// view: win painted the slot with the view routed, and has not lost the view
// to the other window since.
func (m *wvcModel) ptrRouted(win int) bool {
	wm := &m.win[win]
	cm := m.ctrls[wm.pubSlot]
	return wm.pubPtrRoute && cm != nil && cm.owner == win
}

func (m *wvcModel) isOccludedAt(win, target int) bool {
	wm := &m.win[win]
	if target == wvcPtPopover && wm.pubPopover {
		return true
	}
	if target == wvcPtModal && wm.pubModal {
		return true
	}
	return false
}

func (m *wvcModel) isInSlotTarget(target int) bool {
	return target == wvcPtSlotA || target == wvcPtSlotANear || target == wvcPtSlotFar || target == wvcPtPopover || target == wvcPtModal
}

func (m *wvcModel) applyAllPointerInputs(all map[int][]webview.PointerInput) error {
	for vid, evs := range all {
		if err := m.validatePointerBatch(vid, evs, nil, true); err != nil {
			return err
		}
	}
	return nil
}

func (m *wvcModel) drainPendingPopupsOf(parentID int) {
	parent := m.ctrls[parentID]
	for _, cm := range m.ctrls {
		if cm.isPopup && cm.parentID == parentID && cm.pendingAdpt {
			cm.pendingAdpt = false
			cm.closed = true
			cm.viewID = 0
			if cm.hasOpener {
				cm.hasOpener = false
				if parent != nil && parent.openChildren > 0 {
					parent.openChildren--
				}
			}
		}
	}
}

func (m *wvcModel) applyFrame(win int, pm wvsPresent, obs wvcFrameObs) error {
	if !obs.Ran {
		return nil
	}
	wm := &m.win[win]

	// 1. Pending popup adoptions on this window run in beginFrame before paint.
	for _, cm := range m.ctrls {
		if cm.isPopup && cm.pendingAdpt {
			parent := m.ctrls[cm.parentID]
			if parent != nil && parent.owner == win {
				cm.pendingAdpt = false
				if cm.pageClosed || parent.closed {
					cm.closed = true
					cm.viewID = 0
					m.covPopupEarly = true
				} else {
					cm.adopted = true
					m.covPopupAdopted = true
				}
			}
		}
	}

	for id, adoptCount := range obs.PopupAdopts {
		cm := m.ctrls[id]
		if cm == nil {
			continue
		}
		if cm.pageClosed && !cm.adopted && adoptCount > 0 {
			return fmt.Errorf("popup %d closed by page BEFORE adoption, yet cfg.OnPopup was called %d times", id, adoptCount)
		}
		if cm.adopted && adoptCount != 1 {
			return fmt.Errorf("popup %d should have been adopted once, got adoptCount=%d", id, adoptCount)
		}
	}

	// 2. PaintDrainer invariant (whole frames with a slot drain; skipped frames never drain).
	if obs.Fr.Painted == FrameSkipped && obs.DrainsDelta != 0 {
		return fmt.Errorf("win%d: skipped frame drained driver %d times, want 0", win, obs.DrainsDelta)
	}
	if obs.Fr.Painted == FrameWhole && wm.slot >= 0 && obs.DrainsDelta == 0 {
		return fmt.Errorf("win%d: whole frame with slot %d did not call DrainOnPaint", win, wm.slot)
	}

	// 3. Reconcile controller attach / detach.
	revealed := false
	ptrRouted := false
	underlayRev := false

	if obs.Fr.Painted != FrameSkipped {
		for _, cm := range m.ctrls {
			if cm.owner == win && wm.slot != cm.id {
				m.drainPendingPopupsOf(cm.id)
				cm.owner = -1
				cm.focused = false
				if cm.viewID != 0 {
					m.viewProto(cm.viewID).held = nil
				}
			}
		}
	}

	if wm.slot >= 0 {
		cm := m.ctrls[wm.slot]
		if cm != nil && !cm.closed {
			gateBlocked := cm.viewID == 0 && (cm.crashHold || (!cm.retryAt.IsZero() && m.now.Before(cm.retryAt)))
			if gateBlocked {
				if obs.SlotViewID != 0 {
					return fmt.Errorf("ctrl%d: native view #%d created while crash gate active (crashHold=%v now=%v retryAt=%v)",
						cm.id, obs.SlotViewID, cm.crashHold, m.now, cm.retryAt)
				}
			} else if obs.Fr.Painted == FramePartial && cm.viewID == 0 && obs.SlotViewID == 0 {
				// A frame painted in part attaches nothing. The timer that wakes
				// the window for a whole one as the backoff ends goes by the
				// wall clock, not the test's.
				revealed = false
			} else if obs.Fr.Painted != FrameSkipped {
				if obs.SlotViewID == 0 {
					return fmt.Errorf("ctrl%d: expected live native view after painted frame on win%d (crashHold=%v now=%v retryAt=%v)",
						cm.id, win, cm.crashHold, m.now, cm.retryAt)
				}
				// A key is let go whenever focus leaves the slot, to a modal say.
				if vp := m.viewProto(obs.SlotViewID); len(vp.held) > 0 {
					vp.held = slices.DeleteFunc(vp.held, func(k KeyboardKey) bool {
						up := false
						for _, ev := range obs.SlotKeys {
							if ev.Key == k {
								up = !ev.Pressed
							}
						}
						return up
					})
				}
				wasOwnedHere := cm.owner == win && cm.viewID == obs.SlotViewID
				if cm.viewID != obs.SlotViewID {
					cm.viewID = obs.SlotViewID
					cm.presentable = obs.SlotPres
					cm.cursor = obs.SlotCursor
					cm.retryAt = time.Time{}
					if !cm.hasHTML && obs.SlotViewURL != cm.url {
						return fmt.Errorf("ctrl%d: recovered/created view loaded %q, want %q", cm.id, obs.SlotViewURL, cm.url)
					}
				}
				if cm.owner != win {
					if cm.owner >= 0 && cm.viewID != 0 {
						// Direct cross-window reparent (without old window detaching first)
						// must release held keys on the old window rather than carrying them over.
						vp := m.viewProto(cm.viewID)
						for _, hk := range vp.held {
							released := false
							for _, ev := range obs.SlotKeys {
								if ev.Key == hk && !ev.Pressed {
									released = true
									break
								}
							}
							if !released {
								return fmt.Errorf("ctrl%d direct reparent win%d->win%d did not release held key %v on view#%d (keys=%+v)",
									cm.id, cm.owner, win, hk, cm.viewID, obs.SlotKeys)
							}
						}
						vp.held = nil
					}
					m.drainPendingPopupsOf(cm.id)
				}
				cm.owner = win
				cm.suspended = false
				if cm.presentable {
					revealed = true
					if m.cfg.Mode == webview.RenderUnderlay {
						underlayRev = true
						ptrRouted = m.cfg.PointerInput
					} else {
						ptrRouted = m.cfg.PointerInput && wasOwnedHere
					}
				}
			} else {
				revealed = wm.pubRevealed
				underlayRev = wm.pubUnderlay
				ptrRouted = wm.pubPtrRoute
			}
		}
	}

	if obs.Fr.Painted != FrameSkipped {
		wm.pubValid = true
		wm.fresh = true
		wm.pubSlot = wm.slot
		wm.pubRevealed = revealed
		wm.pubUnderlay = underlayRev
		wm.pubPopover = wm.popover
		wm.pubModal = wm.modal
		wm.pubPtrRoute = ptrRouted
		if m.cfg.Mode != webview.RenderUnderlay || !m.cfg.DeferPresents {
			pm = wvsFlush
		}
		switch pm {
		case wvsFlush:
			wm.queued = false
			wm.dropped = false
		case wvsDefer:
			wm.queued = true
		case wvsDrop:
			wm.queued = false
			wm.dropped = true
		}
	}
	return nil
}

func (m *wvcModel) validatePointerBatch(viewID int, evs []webview.PointerInput, wheels []webview.WheelInput, allowInput bool) error {
	if !allowInput {
		for _, ev := range evs {
			if ev.Kind == webview.PointerEnter || ev.Kind == webview.PointerMove || ev.Kind == webview.PointerDown {
				return fmt.Errorf("view#%d received %v while occluded or not presentable: %+v", viewID, ev.Kind, evs)
			}
		}
		if len(wheels) > 0 {
			return fmt.Errorf("view#%d received %d wheel events while occluded or not presentable: %+v", viewID, len(wheels), wheels)
		}
	}
	vp := m.viewProto(viewID)
	for i, ev := range evs {
		switch ev.Kind {
		case webview.PointerEnter:
			if vp.inside {
				return fmt.Errorf("view#%d: duplicate PointerEnter at idx %d (%+v)", viewID, i, evs)
			}
			vp.inside = true
			vp.lastPos = Pt(ev.X, ev.Y)
			vp.hasPos = true
		case webview.PointerMove:
			if !vp.inside {
				return fmt.Errorf("view#%d: PointerMove before PointerEnter at idx %d (%+v)", viewID, i, evs)
			}
			if vp.hasPos && vp.lastPos.X == ev.X && vp.lastPos.Y == ev.Y {
				return fmt.Errorf("view#%d: redundant PointerMove to same pos (%v,%v) at idx %d (%+v)", viewID, ev.X, ev.Y, i, evs)
			}
			if ev.Buttons != vp.buttons {
				return fmt.Errorf("view#%d: PointerMove Buttons=%d, want %d at idx %d (%+v)", viewID, ev.Buttons, vp.buttons, i, evs)
			}
			vp.lastPos = Pt(ev.X, ev.Y)
			vp.hasPos = true
		case webview.PointerDown:
			if !vp.inside {
				return fmt.Errorf("view#%d: PointerDown before PointerEnter at idx %d (%+v)", viewID, i, evs)
			}
			if ev.Button == webview.PointerButtonNone {
				return fmt.Errorf("view#%d: PointerDown with PointerButtonNone at idx %d", viewID, i)
			}
			if ev.Buttons&ev.Button.Mask() == 0 {
				return fmt.Errorf("view#%d: PointerDown Buttons=%d missing Button %v mask", viewID, ev.Buttons, ev.Button)
			}
			if ev.ClickCount < 1 {
				return fmt.Errorf("view#%d: PointerDown ClickCount=%d, want >=1", viewID, ev.ClickCount)
			}
			vp.buttons = ev.Buttons
			vp.lastPos = Pt(ev.X, ev.Y)
			vp.hasPos = true
		case webview.PointerUp:
			if ev.Button != webview.PointerButtonNone && ev.Buttons&ev.Button.Mask() != 0 {
				return fmt.Errorf("view#%d: PointerUp Buttons=%d still includes Button %v", viewID, ev.Buttons, ev.Button)
			}
			if ev.ClickCount < 1 {
				return fmt.Errorf("view#%d: PointerUp ClickCount=%d, want >=1", viewID, ev.ClickCount)
			}
			vp.buttons = ev.Buttons
			vp.lastPos = Pt(ev.X, ev.Y)
			vp.hasPos = true
		case webview.PointerLeave:
			if vp.buttons != 0 {
				return fmt.Errorf("view#%d: PointerLeave emitted while Buttons=%d still held (%+v)", viewID, vp.buttons, evs)
			}
			if !vp.inside {
				return fmt.Errorf("view#%d: PointerLeave without PointerEnter (%+v)", viewID, evs)
			}
			vp.inside = false
			vp.hasPos = false
		}
	}
	return nil
}

// --- Global Invariant ------------------------------------------------------

func wvcCheckRectSet(label string, got []image.Rectangle, slot image.Rectangle, occs []image.Rectangle) error {
	bounds := image.Rect(0, 0, int(wvcWinSize.W), int(wvcWinSize.H))
	for i, r := range got {
		if r.Empty() {
			return fmt.Errorf("%s: empty rect %d in %v", label, i, got)
		}
		if !r.In(bounds) {
			return fmt.Errorf("%s: rect %v escapes window %v", label, r, bounds)
		}
		for j := i + 1; j < len(got); j++ {
			if r.Overlaps(got[j]) {
				return fmt.Errorf("%s: overlapping rects %v and %v", label, r, got[j])
			}
		}
	}
	xs := []int{bounds.Min.X, bounds.Max.X}
	ys := []int{bounds.Min.Y, bounds.Max.Y}
	add := func(r image.Rectangle) {
		if r.Empty() {
			return
		}
		xs = append(xs, r.Min.X, r.Max.X)
		ys = append(ys, r.Min.Y, r.Max.Y)
	}
	add(slot)
	for _, r := range occs {
		add(r)
	}
	for _, r := range got {
		add(r)
	}
	slices.Sort(xs)
	xs = slices.Compact(xs)
	slices.Sort(ys)
	ys = slices.Compact(ys)
	for yi := 0; yi+1 < len(ys); yi++ {
		for xi := 0; xi+1 < len(xs); xi++ {
			pt := image.Pt(xs[xi], ys[yi])
			want := 0
			if pt.In(slot) {
				want = 1
				for _, o := range occs {
					if pt.In(o) {
						want = 0
						break
					}
				}
			}
			have := 0
			for _, r := range got {
				if pt.In(r) {
					have++
				}
			}
			if have != want {
				return fmt.Errorf("%s: cell %v covered %d times, want %d (slot=%v occs=%v got=%v)",
					label, pt, have, want, slot, occs, got)
			}
		}
	}
	return nil
}

func wvcInvariant(s *wvcSUT, m wvcModel) error {
	var errs []error

	// What a step left undrained: the next would reset it unseen, and with it
	// a leave the view heard.
	if err := m.applyAllPointerInputs(s.drainAllPointerInputs()); err != nil {
		errs = append(errs, err)
	}

	for wi, ww := range s.wins {
		wm := &m.win[wi]
		if wm.pubValid {
			snap := ww.p.ShortcutSnapshot()
			if snap == nil {
				errs = append(errs, fmt.Errorf("win%d: nil ShortcutSnapshot", wi))
			} else {
				cmd := wvsCmdMod()
				if !snap.ShouldIntercept(KeyA, cmd) {
					errs = append(errs, fmt.Errorf("win%d: Cmd+A (KeyA==0) not intercepted", wi))
				}
				cmdShift := cmd
				cmdShift.Shift = true
				if !snap.ShouldIntercept(KeyA, cmdShift) {
					errs = append(errs, fmt.Errorf("win%d: Cmd+Shift+A (KeyA==0) not intercepted", wi))
				}
				if got := snap.ShouldIntercept(KeyA, Mods{}); got != m.cfg.ExclusiveA {
					errs = append(errs, fmt.Errorf("win%d: ShouldIntercept(bare KeyA)=%v, want %v (ExclusiveA)", wi, got, m.cfg.ExclusiveA))
				}
				if snap.ShouldIntercept(KeyB, Mods{}) {
					errs = append(errs, fmt.Errorf("win%d: non-exclusive bare KeyB intercepted", wi))
				}
				if !snap.ShouldIntercept(KeyF12, Mods{}) {
					errs = append(errs, fmt.Errorf("win%d: F12 not intercepted", wi))
				}
				if snap.ShouldIntercept(KeyboardKey(-1), cmd) {
					errs = append(errs, fmt.Errorf("win%d: negative key -1 intercepted", wi))
				}
				wantEsc := wm.pubPopover || wm.pubModal
				if got := snap.ShouldIntercept(KeyEscape, Mods{}); got != wantEsc {
					errs = append(errs, fmt.Errorf("win%d: ShouldIntercept(Escape)=%v, want %v", wi, got, wantEsc))
				}
			}
		}

		if !wm.shown || !wm.fresh {
			continue
		}

		wantOpaque := !wm.pubUnderlay
		if got := ww.p.WebViewOpaque(); got != wantOpaque {
			errs = append(errs, fmt.Errorf("win%d: WebViewOpaque()=%v, want %v (pubUnderlay=%v)", wi, got, wantOpaque, wm.pubUnderlay))
		}

		if !wm.queued && !wm.dropped {
			pt := ww.p.WebViewPassThrough()
			if m.cfg.PointerInput || !wm.pubUnderlay {
				if len(pt) != 0 {
					errs = append(errs, fmt.Errorf("win%d: published pass-through %v with pointerInput=%v pubUnderlay=%v, want empty",
						wi, pt, m.cfg.PointerInput, wm.pubUnderlay))
				}
			} else {
				slot, occs := m.expectedRegion(wi)
				if err := wvcCheckRectSet(fmt.Sprintf("win%d pass-through", wi), pt, slot, occs); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}

	for id, cm := range m.ctrls {
		s.mu.Lock()
		ctrl := s.ctrls[id]
		s.mu.Unlock()
		if ctrl == nil {
			continue
		}
		if ctrl.Closed() != cm.closed {
			errs = append(errs, fmt.Errorf("ctrl%d: Closed()=%v, want %v", id, ctrl.Closed(), cm.closed))
		}
		if !cm.closed {
			wantHasOpener := cm.hasOpener || cm.openChildren > 0
			if got := ctrl.HasOpener(); got != wantHasOpener {
				errs = append(errs, fmt.Errorf("ctrl%d: HasOpener()=%v, want %v (hasOpener=%v openChildren=%d)",
					id, got, wantHasOpener, cm.hasOpener, cm.openChildren))
			}
		}
		if cm.owner >= 0 && !cm.closed {
			ow := &m.win[cm.owner]
			if ow.shown && !ow.queued && !ow.dropped {
				mv := s.liveMockView(id)
				if mv == nil {
					errs = append(errs, fmt.Errorf("ctrl%d: owned by win%d but liveMockView is nil", id, cm.owner))
					continue
				}
				bounds, vis, _, closed, _ := mv.State()
				if closed {
					errs = append(errs, fmt.Errorf("ctrl%d: owned by win%d but native view is closed", id, cm.owner))
				}
				wantBounds := rectToImageRect(wvcGeometry(cm.owner).slot)
				if bounds != wantBounds {
					errs = append(errs, fmt.Errorf("ctrl%d: bounds=%v, want %v", id, bounds, wantBounds))
				}
				if vis != ow.pubRevealed {
					errs = append(errs, fmt.Errorf("ctrl%d: visible=%v, want %v (presentable=%v)", id, vis, ow.pubRevealed, cm.presentable))
				}
				if ow.pubRevealed {
					slot, occs := m.expectedRegion(cm.owner)
					reg, _ := mv.VisibleRegion()
					if err := wvcCheckRectSet(fmt.Sprintf("ctrl%d visibleRegion", id), reg, slot, occs); err != nil {
						errs = append(errs, err)
					}
				}
			}
		}
	}

	return errors.Join(errs...)
}

// --- Rules -----------------------------------------------------------------

var wvcWinGen = gen.IntRange(0, wvcWins-1)
var wvcBaseCtrlGen = gen.IntRange(0, wvcBaseCtrls-1)

func wvcRules() []stateful.ActionSpec[*wvcSUT, wvcModel] {
	shown := func(m wvcModel, win int) bool { return m.win[win].shown }

	// 1. Mount / Unmount base controllers
	type mountArgs struct{ Win, Ctrl int }
	mountBase := stateful.StaticRule("MountBase", 4,
		homun.Custom(func(s *homun.Source) mountArgs {
			return mountArgs{Win: s.Draw(wvcWinGen), Ctrl: s.Draw(wvcBaseCtrlGen)}
		}),
		func(s *wvcSUT, a mountArgs) struct{} {
			for wi, ww := range s.wins {
				if wi != a.Win && reactive.Peek(ww.slot) == a.Ctrl {
					RunAction(SetTo(ww.slot, -1))
				}
			}
			RunAction(SetTo(s.wins[a.Win].slot, a.Ctrl))
			return struct{}{}
		},
		func(m *wvcModel, a mountArgs, _ struct{}) error {
			for wi := range m.win {
				if wi != a.Win && m.win[wi].slot == a.Ctrl {
					m.win[wi].slot = -1
				}
			}
			m.win[a.Win].slot = a.Ctrl
			return nil
		},
		stateful.RuleOpts[wvcModel, mountArgs]{
			Pre: func(m wvcModel, a mountArgs) bool {
				return m.win[a.Win].slot != a.Ctrl && !m.ctrls[a.Ctrl].closed
			},
		},
	)

	unmount := stateful.StaticRule("UnmountSlot", 2, wvcWinGen,
		func(s *wvcSUT, win int) struct{} {
			RunAction(SetTo(s.wins[win].slot, -1))
			return struct{}{}
		},
		func(m *wvcModel, win int, _ struct{}) error {
			m.win[win].slot = -1
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool { return m.win[win].slot >= 0 },
		},
	)

	// 2. StepWindow / StepDeferred / DropPresent / FlushPresents
	type stepRes struct {
		Obs         wvcFrameObs
		TexReadsPre int
		TexReadsNow int
		PreViewID   int
		AllPtrs     map[int][]webview.PointerInput
	}
	stepRule := func(name string, weight int, pm wvsPresent) stateful.ActionSpec[*wvcSUT, wvcModel] {
		return stateful.StaticRule(name, weight, wvcWinGen,
			func(s *wvcSUT, win int) stepRes {
				slotID := reactive.Peek(s.wins[win].slot)
				var mv *webview.MockView
				var preTex, preVID int
				if slotID >= 0 {
					mv = s.liveMockView(slotID)
					if mv != nil {
						preTex = mv.TextureReads()
						preVID = mv.ID
					}
				}
				obs := s.stepAndObserve(win, pm)
				nowTex := preTex
				if mv != nil {
					nowTex = mv.TextureReads()
				}
				return stepRes{
					Obs:         obs,
					TexReadsPre: preTex,
					TexReadsNow: nowTex,
					PreViewID:   preVID,
					AllPtrs:     s.drainAllPointerInputs(),
				}
			},
			func(m *wvcModel, win int, r stepRes) error {
				if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
					return fmt.Errorf("win%d %s: %w", win, name, err)
				}
				if m.cfg.Mode == webview.RenderTexture && r.PreViewID != 0 {
					if slotID := m.win[win].slot; slotID >= 0 {
						if cm := m.ctrls[slotID]; cm != nil && cm.viewID == r.PreViewID && !cm.presentable && r.TexReadsNow > r.TexReadsPre {
							return fmt.Errorf("win%d: Texture() was read %d times while ctrl%d view#%d was NOT presentable",
								win, r.TexReadsNow-r.TexReadsPre, slotID, r.PreViewID)
						}
					}
				}
				return m.applyFrame(win, pm, r.Obs)
			},
			stateful.RuleOpts[wvcModel, int]{
				Pre: func(m wvcModel, win int) bool {
					if !shown(m, win) {
						return false
					}
					return pm == wvsFlush || (m.cfg.Mode == webview.RenderUnderlay && m.cfg.DeferPresents)
				},
			},
		)
	}

	flush := stateful.StaticRule("FlushPresents", 3, wvcWinGen,
		func(s *wvcSUT, win int) struct{} {
			s.wins[win].p.FlushWebPresents()
			return struct{}{}
		},
		func(m *wvcModel, win int, _ struct{}) error {
			m.win[win].queued = false
			m.win[win].dropped = false
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool { return m.win[win].queued },
		},
	)

	// 3. Presentable() toggle + SimulateInvalidate
	type presRes struct {
		NewPres  bool
		Obs      wvcFrameObs
		TexDelta int
		AllPtrs  map[int][]webview.PointerInput
	}
	togglePresentable := stateful.StaticRule("TogglePresentable", 6, wvcWinGen,
		func(s *wvcSUT, win int) presRes {
			slotID := reactive.Peek(s.wins[win].slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return presRes{}
			}
			newPres := !mv.Presentable()
			preTex := mv.TextureReads()
			mv.SetPresentable(newPres)
			obs := s.stepAndObserve(win, wvsFlush)
			return presRes{
				NewPres:  newPres,
				Obs:      obs,
				TexDelta: mv.TextureReads() - preTex,
				AllPtrs:  s.drainAllPointerInputs(),
			}
		},
		func(m *wvcModel, win int, r presRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d TogglePresentable: %w", win, err)
			}
			slotID := m.win[win].slot
			cm := m.ctrls[slotID]
			if cm == nil || !r.Obs.Ran {
				return nil
			}
			cm.presentable = r.NewPres
			if r.NewPres {
				m.covPresentableOn = true
			} else {
				m.covPresentableOff = true
			}
			if r.Obs.Fr.Painted == FrameSkipped {
				return fmt.Errorf("win%d: SetPresentable(%v) caused FrameSkipped (OnInvalidate did not wake window)", win, r.NewPres)
			}
			if m.cfg.Mode == webview.RenderTexture {
				if !r.NewPres && r.TexDelta > 0 {
					return fmt.Errorf("win%d: Texture read %d times after SetPresentable(false)", win, r.TexDelta)
				}
				if r.NewPres && r.TexDelta == 0 {
					return fmt.Errorf("win%d: Texture NOT read after SetPresentable(true)", win)
				}
			}
			return m.applyFrame(win, wvsFlush, r.Obs)
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool {
				slotID := m.win[win].slot
				return shown(m, win) && slotID >= 0 && m.ctrls[slotID] != nil && m.ctrls[slotID].owner == win && m.ctrls[slotID].viewID != 0
			},
		},
	)

	type invRes struct {
		Obs     wvcFrameObs
		AllPtrs map[int][]webview.PointerInput
	}
	simInvalidate := stateful.StaticRule("SimulateInvalidate", 3, wvcWinGen,
		func(s *wvcSUT, win int) invRes {
			slotID := reactive.Peek(s.wins[win].slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return invRes{}
			}
			_, _, _, _, gen := mv.State()
			mv.SimulateInvalidate(gen)
			obs := s.stepAndObserve(win, wvsFlush)
			return invRes{Obs: obs, AllPtrs: s.drainAllPointerInputs()}
		},
		func(m *wvcModel, win int, r invRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d SimulateInvalidate: %w", win, err)
			}
			if !r.Obs.Ran {
				return nil
			}
			if r.Obs.Fr.Painted == FrameSkipped {
				return fmt.Errorf("win%d: SimulateInvalidate did not trigger a painted frame", win)
			}
			return m.applyFrame(win, wvsFlush, r.Obs)
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool {
				slotID := m.win[win].slot
				return shown(m, win) && slotID >= 0 && m.ctrls[slotID] != nil && m.ctrls[slotID].owner == win && m.ctrls[slotID].viewID != 0
			},
		},
	)

	// 4. OnCrashed (recoverable & fatal) + AdvanceClock + LoadURL/LoadHTML/Reload
	type crashArgs struct {
		Win   int
		Fatal bool
	}
	type crashRes struct {
		ViewID     int
		ViewClosed bool
		LastErr    string
		Available  bool
		CtrlClosed bool
		Suspended  bool
		Obs        wvcFrameObs
		AllPtrs    map[int][]webview.PointerInput
	}
	crashRule := stateful.StaticRule("CrashView", 7,
		homun.Custom(func(s *homun.Source) crashArgs {
			return crashArgs{Win: s.Draw(wvcWinGen), Fatal: s.DrawBool(0.60)}
		}),
		func(s *wvcSUT, a crashArgs) crashRes {
			slotID := reactive.Peek(s.wins[a.Win].slot)
			s.mu.Lock()
			ctrl := s.ctrls[slotID]
			s.mu.Unlock()
			mv := s.liveMockView(slotID)
			if mv == nil {
				return crashRes{}
			}
			_, _, _, _, gen := mv.State()
			msg := "renderer-recoverable"
			if a.Fatal {
				msg = "renderer-fatal"
			}
			mv.SimulateCrash(gen, a.Fatal, msg)
			obs := s.stepAndObserve(a.Win, wvsFlush)
			_, _, _, closed, _ := mv.State()
			return crashRes{
				ViewID:     mv.ID,
				ViewClosed: closed,
				LastErr:    reactive.Peek(ctrl.LastError()),
				Available:  reactive.Peek(ctrl.Available()),
				CtrlClosed: ctrl.Closed(),
				Suspended:  ctrl.Suspended(),
				Obs:        obs,
				AllPtrs:    s.drainAllPointerInputs(),
			}
		},
		func(m *wvcModel, a crashArgs, r crashRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d CrashView: %w", a.Win, err)
			}
			slotID := m.win[a.Win].slot
			cm := m.ctrls[slotID]
			if cm == nil || r.ViewID == 0 {
				return nil
			}
			if r.CtrlClosed || r.Suspended {
				return fmt.Errorf("ctrl%d: crash closed=%v suspended=%v, want false/false", slotID, r.CtrlClosed, r.Suspended)
			}
			if !a.Fatal {
				m.covRecoverable = true
				if r.ViewClosed {
					return fmt.Errorf("ctrl%d: recoverable crash closed native view#%d", slotID, r.ViewID)
				}
				if r.LastErr != "renderer-recoverable" {
					return fmt.Errorf("ctrl%d: recoverable crash LastError=%q, want %q", slotID, r.LastErr, "renderer-recoverable")
				}
				cm.lastError = r.LastErr
				return m.applyFrame(a.Win, wvsFlush, r.Obs)
			}
			if !r.ViewClosed {
				return fmt.Errorf("ctrl%d: fatal crash did not close dead view#%d", slotID, r.ViewID)
			}
			if r.Available {
				return fmt.Errorf("ctrl%d: fatal crash left Available()=true", slotID)
			}
			if r.LastErr != "renderer-fatal" {
				return fmt.Errorf("ctrl%d: fatal crash LastError=%q, want %q", slotID, r.LastErr, "renderer-fatal")
			}
			since := m.now.Add(-webViewCrashWindow)
			beforeLen := len(cm.crashes)
			cm.crashes = slices.DeleteFunc(cm.crashes, func(t time.Time) bool { return !t.After(since) })
			if len(cm.crashes) < beforeLen {
				m.covCrashExpire = true
			}
			cm.crashes = append(cm.crashes, m.now)
			cm.crashWindow = a.Win
			if n := len(cm.crashes); n > webViewCrashMax {
				cm.crashHold = true
				m.covCrashHold = true
			} else {
				delay := webViewCrashBackoff << (n - 1)
				cm.retryAt = m.now.Add(delay)
				m.covFatalBackoff = true
			}
			// Note: in w.posted FIFO order, any popup queued BEFORE SimulateCrash runs
			// before c.crashed(). Apply those adoptions first, then drain any remaining
			// unadopted popups.
			for _, pcm := range m.ctrls {
				if pcm.isPopup && pcm.pendingAdpt && pcm.parentID == cm.id {
					pcm.pendingAdpt = false
					if pcm.pageClosed || cm.closed {
						pcm.closed = true
						pcm.viewID = 0
						m.covPopupEarly = true
					} else {
						pcm.adopted = true
						m.covPopupAdopted = true
					}
				}
			}
			m.drainPendingPopupsOf(cm.id)
			cm.viewID = 0
			cm.replaced = true
			cm.owner = -1
			cm.focused = false
			cm.lastError = r.LastErr
			m.win[a.Win].pubFocused = false
			m.win[a.Win].pressedOnWV = false
			m.win[a.Win].pressedBtn = webview.PointerButtonNone
			return m.applyFrame(a.Win, wvsFlush, r.Obs)
		},
		stateful.RuleOpts[wvcModel, crashArgs]{
			Pre: func(m wvcModel, a crashArgs) bool {
				slotID := m.win[a.Win].slot
				return shown(m, a.Win) && slotID >= 0 && m.ctrls[slotID] != nil && m.ctrls[slotID].owner == a.Win && m.ctrls[slotID].viewID != 0
			},
		},
	)

	advClock := stateful.StaticRule("AdvanceClock", 5,
		gen.OneOf(
			100*time.Millisecond,
			249*time.Millisecond,
			250*time.Millisecond,
			500*time.Millisecond,
			1*time.Second,
			61*time.Second,
		),
		func(s *wvcSUT, d time.Duration) struct{} {
			s.clk.advance(d)
			for _, ww := range s.wins {
				if ww.p.Window().Visible() {
					ww.p.Window().Repaint()
				}
			}
			return struct{}{}
		},
		func(m *wvcModel, d time.Duration, _ struct{}) error {
			m.now = m.now.Add(d)
			return nil
		},
	)

	type loadArgs struct {
		Ctrl int
		Kind int // 0=LoadURL, 1=LoadHTML, 2=Reload
		Seq  int
	}
	type loadRes struct {
		Win     int
		Obs     wvcFrameObs
		AllPtrs map[int][]webview.PointerInput
	}
	loadRule := stateful.StaticRule("LoadOrReload", 4,
		homun.Custom(func(s *homun.Source) loadArgs {
			return loadArgs{
				Ctrl: s.Draw(wvcBaseCtrlGen),
				Kind: s.Draw(gen.IntRange(0, 2)),
				Seq:  s.Draw(gen.IntRange(1, 9)),
			}
		}),
		func(s *wvcSUT, a loadArgs) loadRes {
			c := s.ctrls[a.Ctrl]
			u := fmt.Sprintf("http://wvc-%d.localhost:3000/p%d", a.Ctrl, a.Seq)
			switch a.Kind {
			case 0:
				c.LoadURL(u)
			case 1:
				c.LoadHTML("<h1>ok</h1>", u)
			case 2:
				c.Reload()
			}
			for wi, ww := range s.wins {
				if reactive.Peek(ww.slot) == a.Ctrl && ww.p.Window().Visible() {
					obs := s.stepAndObserve(wi, wvsFlush)
					return loadRes{Win: wi, Obs: obs, AllPtrs: s.drainAllPointerInputs()}
				}
			}
			return loadRes{Win: -1}
		},
		func(m *wvcModel, a loadArgs, r loadRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("ctrl%d LoadOrReload: %w", a.Ctrl, err)
			}
			cm := m.ctrls[a.Ctrl]
			u := fmt.Sprintf("http://wvc-%d.localhost:3000/p%d", a.Ctrl, a.Seq)
			wasHeld := cm.crashHold || !cm.retryAt.IsZero()
			switch a.Kind {
			case 0:
				cm.url = u
				cm.hasHTML = false
				cm.suspended = false
				cm.lastError = ""
				cm.crashes = nil
				cm.retryAt = time.Time{}
				cm.crashHold = false
				cm.crashWindow = -1
			case 1:
				cm.url = u
				cm.hasHTML = true
				cm.suspended = false
				cm.lastError = ""
				cm.crashes = nil
				cm.retryAt = time.Time{}
				cm.crashHold = false
				cm.crashWindow = -1
			case 2:
				if cm.viewID == 0 {
					cm.crashes = nil
					cm.retryAt = time.Time{}
					cm.crashHold = false
					cm.crashWindow = -1
				}
			}
			if wasHeld && !cm.crashHold && cm.retryAt.IsZero() {
				m.covCrashHoldClear = true
			}
			if r.Win >= 0 {
				if wasHeld && r.Obs.Fr.Painted == FrameSkipped {
					return fmt.Errorf("ctrl%d: Load/Reload (kind=%d) while in crash hold/backoff did NOT wake win%d (FrameSkipped!)",
						a.Ctrl, a.Kind, r.Win)
				}
				return m.applyFrame(r.Win, wvsFlush, r.Obs)
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, loadArgs]{
			Pre: func(m wvcModel, a loadArgs) bool {
				return !m.ctrls[a.Ctrl].closed
			},
		},
	)

	// 5. Toggle Popover / FocusTrap Modal
	togglePopover := stateful.StaticRule("TogglePopover", 4, wvcWinGen,
		func(s *wvcSUT, win int) struct{} {
			ww := s.wins[win]
			RunAction(SetTo(ww.popover, !reactive.Peek(ww.popover)))
			return struct{}{}
		},
		func(m *wvcModel, win int, _ struct{}) error {
			m.win[win].popover = !m.win[win].popover
			return nil
		},
	)

	toggleModal := stateful.StaticRule("ToggleModal", 4, wvcWinGen,
		func(s *wvcSUT, win int) struct{} {
			ww := s.wins[win]
			RunAction(SetTo(ww.modal, !reactive.Peek(ww.modal)))
			return struct{}{}
		},
		func(m *wvcModel, win int, _ struct{}) error {
			m.win[win].modal = !m.win[win].modal
			return nil
		},
	)

	// 6. PointerInputView & CursorView actions
	type ptrMoveArgs struct {
		Win    int
		Target int
	}
	type ptrMoveRes struct {
		ViewID  int
		Ptrs    []webview.PointerInput
		AllPtrs map[int][]webview.PointerInput
		Cursor  CursorShape
		Obs     wvcFrameObs
	}
	ptrMove := stateful.StaticRule("PointerMove", 6,
		homun.Custom(func(s *homun.Source) ptrMoveArgs {
			return ptrMoveArgs{Win: s.Draw(wvcWinGen), Target: s.Draw(gen.IntRange(0, wvcNumPts-1))}
		}),
		func(s *wvcSUT, a ptrMoveArgs) ptrMoveRes {
			ww := s.wins[a.Win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			var vid int
			if mv != nil {
				vid = mv.ID
			}
			ww.p.Move(ww.geom.point(a.Target))
			obs := s.stepAndObserve(a.Win, wvsFlush)
			all := s.drainAllPointerInputs()
			var ptrs []webview.PointerInput
			if vid != 0 {
				ptrs = all[vid]
				delete(all, vid)
			}
			return ptrMoveRes{
				ViewID:  vid,
				Ptrs:    ptrs,
				AllPtrs: all,
				Cursor:  ww.p.Window().cursor,
				Obs:     obs,
			}
		},
		func(m *wvcModel, a ptrMoveArgs, r ptrMoveRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d PointerMove(%s) other: %w", a.Win, wvcPtName(a.Target), err)
			}
			wm := &m.win[a.Win]
			routedBefore := m.ptrRouted(a.Win)
			occludedBefore := m.isOccludedAt(a.Win, a.Target)
			inSlot := m.isInSlotTarget(a.Target)
			allow := routedBefore && (wm.pressedOnWV || (inSlot && !occludedBefore))
			if r.ViewID != 0 {
				if err := m.validatePointerBatch(r.ViewID, r.Ptrs, nil, allow); err != nil {
					return fmt.Errorf("win%d PointerMove(%s): %w", a.Win, wvcPtName(a.Target), err)
				}
			}
			if routedBefore && inSlot && occludedBefore && !wm.pressedOnWV {
				m.covOccludedPtr = true
			}
			if err := m.applyFrame(a.Win, wvsFlush, r.Obs); err != nil {
				return err
			}
			wm.hoverTarget = a.Target
			if wm.pubPtrRoute && !wm.pressedOnWV && wm.slot >= 0 {
				cm := m.ctrls[wm.slot]
				if inSlot && !m.isOccludedAt(a.Win, a.Target) && cm != nil {
					if r.Cursor != cm.cursor {
						return fmt.Errorf("win%d: cursor over unoccluded slot=%v, want page cursor %v", a.Win, r.Cursor, cm.cursor)
					}
				} else if r.Cursor != CursorShapeDefault {
					return fmt.Errorf("win%d: cursor over %s=%v, want CursorShapeDefault", a.Win, wvcPtName(a.Target), r.Cursor)
				}
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, ptrMoveArgs]{
			Pre: func(m wvcModel, a ptrMoveArgs) bool {
				return shown(m, a.Win) && m.win[a.Win].pubValid
			},
		},
	)

	type dragOutRes struct {
		ViewID      int
		PressPtrs   []webview.PointerInput
		DragPtrs    []webview.PointerInput
		ReleasePtrs []webview.PointerInput
		SettlePtrs  []webview.PointerInput
		Obs         []wvcFrameObs
	}
	dragOutside := stateful.StaticRule("PointerDragOutside", 6, wvcWinGen,
		func(s *wvcSUT, win int) dragOutRes {
			ww := s.wins[win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return dragOutRes{}
			}
			obs := make([]wvcFrameObs, 0, 4)

			mv.ResetInputs()
			s.clk.advance(16 * time.Millisecond)
			ww.p.Press(ww.geom.point(wvcPtSlotA))
			obs = append(obs, s.stepAndObserve(win, wvsFlush))
			pressPtrs := mv.PointerInputs()

			mv.ResetInputs()
			s.clk.advance(16 * time.Millisecond)
			ww.p.Move(ww.geom.point(wvcPtOutside))
			obs = append(obs, s.stepAndObserve(win, wvsFlush))
			dragPtrs := mv.PointerInputs()

			mv.ResetInputs()
			s.clk.advance(16 * time.Millisecond)
			ww.p.Release(ww.geom.point(wvcPtOutside))
			obs = append(obs, s.stepAndObserve(win, wvsFlush))
			relPtrs := mv.PointerInputs()

			mv.ResetInputs()
			s.clk.advance(16 * time.Millisecond)
			obs = append(obs, s.stepAndObserve(win, wvsFlush))
			settlePtrs := mv.PointerInputs()
			s.drainAllPointerInputs()

			return dragOutRes{
				ViewID:      mv.ID,
				PressPtrs:   pressPtrs,
				DragPtrs:    dragPtrs,
				ReleasePtrs: relPtrs,
				SettlePtrs:  settlePtrs,
				Obs:         obs,
			}
		},
		func(m *wvcModel, win int, r dragOutRes) error {
			if r.ViewID == 0 {
				return nil // the SUT returned before it moved the clock
			}
			m.now = m.now.Add(64 * time.Millisecond)
			if err := m.validatePointerBatch(r.ViewID, r.PressPtrs, nil, true); err != nil {
				return fmt.Errorf("win%d dragOut press: %w", win, err)
			}
			if err := m.validatePointerBatch(r.ViewID, r.DragPtrs, nil, true); err != nil {
				return fmt.Errorf("win%d dragOut drag: %w", win, err)
			}
			hasDragMove := false
			for _, ev := range r.DragPtrs {
				if ev.Kind == webview.PointerLeave {
					return fmt.Errorf("win%d: PointerLeave emitted during drag outside bounds: %+v", win, r.DragPtrs)
				}
				if ev.Kind == webview.PointerMove && ev.Buttons&webview.PointerButtonLeft.Mask() != 0 {
					hasDragMove = true
				}
			}
			if !hasDragMove {
				return fmt.Errorf("win%d: dragging outside slot did not send PointerMove with Left held: %+v", win, r.DragPtrs)
			}
			allRel := append(slices.Clone(r.ReleasePtrs), r.SettlePtrs...)
			if err := m.validatePointerBatch(r.ViewID, allRel, nil, true); err != nil {
				return fmt.Errorf("win%d dragOut release: %w", win, err)
			}
			upIdx, leaveIdx := -1, -1
			for i, ev := range allRel {
				if ev.Kind == webview.PointerUp && upIdx < 0 {
					upIdx = i
				}
				if ev.Kind == webview.PointerLeave {
					leaveIdx = i
				}
			}
			if upIdx < 0 || leaveIdx < 0 || leaveIdx < upIdx {
				return fmt.Errorf("win%d: release outside bounds expected PointerUp then PointerLeave, got %+v", win, allRel)
			}
			m.covPtrDragOut = true
			m.win[win].hoverTarget = wvcPtOutside
			m.win[win].pressedOnWV = false
			m.win[win].pressedBtn = webview.PointerButtonNone
			m.win[win].pubFocused = true
			if cm := m.ctrls[m.win[win].slot]; cm != nil {
				cm.focused = true
			}
			for _, o := range r.Obs {
				if err := m.applyFrame(win, wvsFlush, o); err != nil {
					return err
				}
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool {
				wm := m.win[win]
				return shown(m, win) && m.ptrRouted(win) && !wm.pressedOnWV && wm.slot >= 0 && wm.slot == wm.pubSlot && !wm.modal && !wm.popover && !wm.pubModal && !wm.pubPopover
			},
		},
	)

	type multiClickArgs struct {
		Win        int
		WithinTime bool
		WithinSlop bool
	}
	type multiClickRes struct {
		ViewID int
		First  []webview.PointerInput
		Second []webview.PointerInput
		Obs    []wvcFrameObs
	}
	multiClick := stateful.StaticRule("MultiClick", 6,
		homun.Custom(func(s *homun.Source) multiClickArgs {
			return multiClickArgs{
				Win:        s.Draw(wvcWinGen),
				WithinTime: s.DrawBool(0.6),
				WithinSlop: s.DrawBool(0.6),
			}
		}),
		func(s *wvcSUT, a multiClickArgs) multiClickRes {
			ww := s.wins[a.Win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return multiClickRes{}
			}
			obs := make([]wvcFrameObs, 0, 4)
			s.clk.advance(nativeClickInterval + 10*time.Millisecond)
			p1 := ww.geom.point(wvcPtSlotA)
			p2 := ww.geom.point(wvcPtSlotANear)
			if !a.WithinSlop {
				p2 = ww.geom.point(wvcPtSlotFar)
			}

			mv.ResetInputs()
			ww.p.Press(p1)
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			ww.p.Release(p1)
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			first := mv.PointerInputs()

			if a.WithinTime {
				s.clk.advance(200 * time.Millisecond)
			} else {
				s.clk.advance(nativeClickInterval + 50*time.Millisecond)
			}
			mv.ResetInputs()
			ww.p.Press(p2)
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			ww.p.Release(p2)
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			second := mv.PointerInputs()
			s.drainAllPointerInputs()
			return multiClickRes{ViewID: mv.ID, First: first, Second: second, Obs: obs}
		},
		func(m *wvcModel, a multiClickArgs, r multiClickRes) error {
			if r.ViewID == 0 {
				return nil // the SUT returned before it moved the clock
			}
			m.now = m.now.Add(nativeClickInterval + 10*time.Millisecond)
			if a.WithinTime {
				m.now = m.now.Add(200 * time.Millisecond)
			} else {
				m.now = m.now.Add(nativeClickInterval + 50*time.Millisecond)
			}
			if err := m.validatePointerBatch(r.ViewID, r.First, nil, true); err != nil {
				return fmt.Errorf("win%d multiClick first: %w", a.Win, err)
			}
			if err := m.validatePointerBatch(r.ViewID, r.Second, nil, true); err != nil {
				return fmt.Errorf("win%d multiClick second: %w", a.Win, err)
			}
			findCounts := func(evs []webview.PointerInput) (down, up int) {
				for _, ev := range evs {
					if ev.Kind == webview.PointerDown {
						down = ev.ClickCount
					}
					if ev.Kind == webview.PointerUp {
						up = ev.ClickCount
					}
				}
				return down, up
			}
			d1, u1 := findCounts(r.First)
			d2, u2 := findCounts(r.Second)
			if d1 != 1 || u1 != 1 {
				return fmt.Errorf("win%d multiClick first: down=%d up=%d, want 1/1 (%+v)", a.Win, d1, u1, r.First)
			}
			want2 := 1
			if a.WithinTime && a.WithinSlop {
				want2 = 2
				m.covMultiClick = true
			}
			if d2 != want2 || u2 != want2 {
				return fmt.Errorf("win%d multiClick second (withinTime=%v withinSlop=%v): down=%d up=%d, want %d/%d (%+v)",
					a.Win, a.WithinTime, a.WithinSlop, d2, u2, want2, want2, r.Second)
			}
			m.win[a.Win].pubFocused = true
			if cm := m.ctrls[m.win[a.Win].slot]; cm != nil {
				cm.focused = true
			}
			for _, o := range r.Obs {
				if err := m.applyFrame(a.Win, wvsFlush, o); err != nil {
					return err
				}
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, multiClickArgs]{
			Pre: func(m wvcModel, a multiClickArgs) bool {
				wm := m.win[a.Win]
				return shown(m, a.Win) && m.ptrRouted(a.Win) && !wm.pressedOnWV && wm.slot >= 0 && wm.slot == wm.pubSlot && !wm.modal && !wm.popover && !wm.pubModal && !wm.pubPopover
			},
		},
	)

	type scrollArgs struct {
		Win     int
		Target  int
		DX, DY  int
		Precise bool
	}
	type scrollRes struct {
		ViewID  int
		Ptrs    []webview.PointerInput
		Wheels  []webview.WheelInput
		AllPtrs map[int][]webview.PointerInput
		Obs     wvcFrameObs
	}
	diagScroll := stateful.StaticRule("DiagonalScroll", 7,
		homun.Custom(func(s *homun.Source) scrollArgs {
			target := wvcPtSlotA
			if s.DrawBool(0.35) {
				target = s.Draw(gen.OneOf(wvcPtPopover, wvcPtModal))
			}
			return scrollArgs{
				Win:     s.Draw(wvcWinGen),
				Target:  target,
				DX:      s.Draw(gen.OneOf(3, -5, 2)),
				DY:      s.Draw(gen.OneOf(7, -4, 0)),
				Precise: s.DrawBool(0.6),
			}
		}),
		func(s *wvcSUT, a scrollArgs) scrollRes {
			ww := s.wins[a.Win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			var vid int
			if mv != nil {
				vid = mv.ID
			}
			pt := ww.geom.point(a.Target)
			if a.Precise {
				ww.p.Trackpad(pt, Pt(float64(a.DX), float64(a.DY)))
			} else {
				ww.p.Scroll(pt, Pt(float64(a.DX), float64(a.DY)))
			}
			obs := s.stepAndObserve(a.Win, wvsFlush)
			var wheels []webview.WheelInput
			if mv != nil {
				wheels = mv.WheelInputs()
			}
			all := s.drainAllPointerInputs()
			var ptrs []webview.PointerInput
			if vid != 0 {
				ptrs = all[vid]
				delete(all, vid)
			}
			return scrollRes{ViewID: vid, Ptrs: ptrs, Wheels: wheels, AllPtrs: all, Obs: obs}
		},
		func(m *wvcModel, a scrollArgs, r scrollRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d scroll(%s) other: %w", a.Win, wvcPtName(a.Target), err)
			}
			wm := &m.win[a.Win]
			occluded := m.isOccludedAt(a.Win, a.Target)
			allow := m.ptrRouted(a.Win) && !occluded
			if r.ViewID != 0 {
				if err := m.validatePointerBatch(r.ViewID, r.Ptrs, r.Wheels, allow || wm.pressedOnWV); err != nil {
					return fmt.Errorf("win%d scroll(%s): %w", a.Win, wvcPtName(a.Target), err)
				}
				if allow && (a.DX != 0 || a.DY != 0) {
					wantCount := 0
					if a.DX != 0 {
						wantCount++
					}
					if a.DY != 0 {
						wantCount++
					}
					if len(r.Wheels) != wantCount {
						return fmt.Errorf("win%d diagonal scroll (%d,%d) produced %d WheelInputs, want %d: %+v",
							a.Win, a.DX, a.DY, len(r.Wheels), wantCount, r.Wheels)
					}
					var sumX, sumY float64
					for _, wh := range r.Wheels {
						if wh.DeltaX != 0 && wh.DeltaY != 0 {
							return fmt.Errorf("win%d WheelInput not split per axis: %+v", a.Win, wh)
						}
						if wh.Precise != a.Precise {
							return fmt.Errorf("win%d WheelInput Precise=%v, want %v", a.Win, wh.Precise, a.Precise)
						}
						sumX += wh.DeltaX
						sumY += wh.DeltaY
					}
					scale := 1.0
					if !a.Precise {
						scale = WheelLine
					}
					if math.Abs(sumX-float64(a.DX)*scale) > 1e-6 || math.Abs(sumY-float64(a.DY)*scale) > 1e-6 {
						return fmt.Errorf("win%d wheel sum=(%v,%v), want (%v,%v)", a.Win, sumX, sumY, float64(a.DX)*scale, float64(a.DY)*scale)
					}
					if a.DX != 0 && a.DY != 0 {
						m.covDiagScroll = true
					}
				}
			}
			return m.applyFrame(a.Win, wvsFlush, r.Obs)
		},
		stateful.RuleOpts[wvcModel, scrollArgs]{
			Pre: func(m wvcModel, a scrollArgs) bool {
				wm := m.win[a.Win]
				return shown(m, a.Win) && wm.pubValid && wm.slot == wm.pubSlot && (a.DX != 0 || a.DY != 0)
			},
		},
	)

	type cursorArgs struct {
		Win   int
		Shape CursorShape
	}
	type cursorRes struct {
		Obs1    wvcFrameObs
		Obs2    wvcFrameObs
		Cursor  CursorShape
		AllPtrs map[int][]webview.PointerInput
	}
	setCursor := stateful.StaticRule("SetCursor", 7,
		homun.Custom(func(s *homun.Source) cursorArgs {
			return cursorArgs{
				Win:   s.Draw(wvcWinGen),
				Shape: s.Draw(gen.OneOf(CursorShapePointer, CursorShapeText, CursorShapeCrosshair, CursorShapeDefault)),
			}
		}),
		func(s *wvcSUT, a cursorArgs) cursorRes {
			ww := s.wins[a.Win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return cursorRes{}
			}
			ww.p.Move(ww.geom.point(wvcPtSlotA))
			obs1 := s.stepAndObserve(a.Win, wvsFlush)
			mv.SetCursor(a.Shape)
			obs2 := s.stepAndObserve(a.Win, wvsFlush)
			return cursorRes{Obs1: obs1, Obs2: obs2, Cursor: ww.p.Window().cursor, AllPtrs: s.drainAllPointerInputs()}
		},
		func(m *wvcModel, a cursorArgs, r cursorRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d SetCursor: %w", a.Win, err)
			}
			wm := &m.win[a.Win]
			cm := m.ctrls[wm.slot]
			if cm == nil || !r.Obs2.Ran {
				return nil
			}
			if err := m.applyFrame(a.Win, wvsFlush, r.Obs1); err != nil {
				return err
			}
			changed := cm.cursor != a.Shape
			cm.cursor = a.Shape
			if changed && r.Obs2.Fr.Painted == FrameSkipped {
				return fmt.Errorf("win%d: SetCursor(%v) resulted in FrameSkipped", a.Win, a.Shape)
			}
			if wm.pubPtrRoute && !wm.pubModal && !wm.pubPopover && !wm.pressedOnWV {
				if r.Cursor != a.Shape {
					return fmt.Errorf("win%d: window cursor=%v after SetCursor(%v), want %v", a.Win, r.Cursor, a.Shape, a.Shape)
				}
				if a.Shape != CursorShapeDefault {
					m.covCursorChange = true
				}
			}
			wm.hoverTarget = wvcPtSlotA
			return m.applyFrame(a.Win, wvsFlush, r.Obs2)
		},
		stateful.RuleOpts[wvcModel, cursorArgs]{
			Pre: func(m wvcModel, a cursorArgs) bool {
				wm := m.win[a.Win]
				return shown(m, a.Win) && wm.pubPtrRoute && wm.slot >= 0 && wm.slot == wm.pubSlot && !wm.modal && !wm.popover && m.ctrls[wm.slot] != nil && m.ctrls[wm.slot].owner == a.Win && m.ctrls[wm.slot].viewID != 0
			},
		},
	)

	// 7. Focus / Keys (RenderTexture KeyInputView + KeyA==0 shortcuts) / Blur releasing held keys
	type keyArgs struct {
		Win  int
		Kind int // 0=bare KeyA, 1=Cmd+A, 2=Cmd+Shift+A, 3=Cmd+K, 4=F12, 5=bare KeyB, 6=hold KeyX (no release)
	}
	type keyRes struct {
		ViewID      int
		FocusPtrs   map[int][]webview.PointerInput
		Keys        []webview.KeyInput
		Texts       []string
		SCDelta     int
		BareBDelta  int
		ExclADelta  int
		SimIntercpt bool
		Obs         []wvcFrameObs
	}
	focusAndKey := stateful.StaticRule("FocusAndSendKey", 10,
		homun.Custom(func(s *homun.Source) keyArgs {
			return keyArgs{Win: s.Draw(wvcWinGen), Kind: s.Draw(gen.IntRange(0, 6))}
		}),
		func(s *wvcSUT, a keyArgs) keyRes {
			ww := s.wins[a.Win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return keyRes{}
			}
			obs := make([]wvcFrameObs, 0, 4)
			ww.p.Click(ww.geom.point(wvcPtSlotA))
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			focusPtrs := s.drainAllPointerInputs()

			scBefore := ww.scCmdA + ww.scCmdShiftA + ww.scCmdK + ww.scF12
			bBefore := ww.scBareB
			eaBefore := ww.scExclA

			cmd := wvsCmdMod()
			cmdShift := cmd
			cmdShift.Shift = true

			var simInt bool
			switch a.Kind {
			case 0:
				if s.cfg.Mode == webview.RenderUnderlay {
					simInt = mv.SimulateKey(webview.KeyEvent{Key: KeyA})
				} else {
					ww.p.Key("a")
					ww.p.Text("a")
				}
			case 1:
				if s.cfg.Mode == webview.RenderUnderlay {
					simInt = mv.SimulateKey(webview.KeyEvent{Key: KeyA, Mods: cmd})
				} else {
					ww.p.Key("cmd+a")
				}
			case 2:
				if s.cfg.Mode == webview.RenderUnderlay {
					simInt = mv.SimulateKey(webview.KeyEvent{Key: KeyA, Mods: cmdShift})
				} else {
					ww.p.Key("cmd+shift+a")
				}
			case 3:
				if s.cfg.Mode == webview.RenderUnderlay {
					simInt = mv.SimulateKey(webview.KeyEvent{Key: KeyK, Mods: cmd})
				} else {
					ww.p.Key("cmd+k")
				}
			case 4:
				if s.cfg.Mode == webview.RenderUnderlay {
					simInt = mv.SimulateKey(webview.KeyEvent{Key: KeyF12})
				} else {
					ww.p.Key("f12")
				}
			case 5:
				if s.cfg.Mode == webview.RenderUnderlay {
					simInt = mv.SimulateKey(webview.KeyEvent{Key: KeyB})
				} else {
					ww.p.Key("b")
					ww.p.Text("b")
				}
			case 6:
				ww.p.handle(ggwd.KeyEvent{Key: KeyX, Pressed: true})
			}
			obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			if s.cfg.Mode == webview.RenderUnderlay && simInt {
				obs = append(obs, s.stepAndObserve(a.Win, wvsFlush))
			}
			keys := mv.KeyInputs()
			texts := mv.TextInputs()
			s.drainAllPointerInputs()
			return keyRes{
				ViewID:      mv.ID,
				FocusPtrs:   focusPtrs,
				Keys:        keys,
				Texts:       texts,
				SCDelta:     (ww.scCmdA + ww.scCmdShiftA + ww.scCmdK + ww.scF12) - scBefore,
				BareBDelta:  ww.scBareB - bBefore,
				ExclADelta:  ww.scExclA - eaBefore,
				SimIntercpt: simInt,
				Obs:         obs,
			}
		},
		func(m *wvcModel, a keyArgs, r keyRes) error {
			if err := m.applyAllPointerInputs(r.FocusPtrs); err != nil {
				return fmt.Errorf("win%d FocusAndSendKey click: %w", a.Win, err)
			}
			wm := &m.win[a.Win]
			if r.ViewID == 0 {
				return nil
			}
			vp := m.viewProto(r.ViewID)
			wm.pubFocused = true
			if cm := m.ctrls[wm.slot]; cm != nil {
				cm.focused = true
			}
			if m.cfg.Mode == webview.RenderUnderlay {
				if len(r.Keys) != 0 || len(r.Texts) != 0 {
					return fmt.Errorf("win%d RenderUnderlay forwarded keys=%+v texts=%q", a.Win, r.Keys, r.Texts)
				}
				switch a.Kind {
				case 0:
					if r.SimIntercpt != m.cfg.ExclusiveA {
						return fmt.Errorf("win%d underlay SimulateKey(bare KeyA)=%v, want %v (ExclusiveA)", a.Win, r.SimIntercpt, m.cfg.ExclusiveA)
					}
					if m.cfg.ExclusiveA && r.ExclADelta != 1 {
						return fmt.Errorf("win%d underlay exclusive KeyA handler ran %d times, want 1", a.Win, r.ExclADelta)
					}
					m.covKeyAShortcut = true
				case 1, 2, 3, 4:
					if !r.SimIntercpt || r.SCDelta != 1 {
						return fmt.Errorf("win%d underlay shortcut kind=%d intercepted=%v scDelta=%d, want true/1", a.Win, a.Kind, r.SimIntercpt, r.SCDelta)
					}
					if a.Kind == 1 || a.Kind == 2 {
						m.covKeyAShortcut = true
					}
				case 5:
					if r.SimIntercpt || r.BareBDelta != 0 {
						return fmt.Errorf("win%d underlay bare KeyB intercepted=%v delta=%d", a.Win, r.SimIntercpt, r.BareBDelta)
					}
				}
			} else {
				switch a.Kind {
				case 0:
					if m.cfg.ExclusiveA {
						if r.ExclADelta != 1 {
							return fmt.Errorf("win%d texture exclusive KeyA ran %d times, want 1", a.Win, r.ExclADelta)
						}
						for _, k := range r.Keys {
							if k.Key == KeyA {
								return fmt.Errorf("win%d texture exclusive KeyA was forwarded to SendKey: %+v", a.Win, r.Keys)
							}
						}
					} else {
						if len(r.Keys) != 2 || r.Keys[0].Key != KeyA || !r.Keys[0].Pressed || r.Keys[1].Key != KeyA || r.Keys[1].Pressed {
							return fmt.Errorf("win%d texture bare KeyA forwarded %+v, want press+release", a.Win, r.Keys)
						}
						if len(r.Texts) != 1 || r.Texts[0] != "a" {
							return fmt.Errorf("win%d texture bare KeyA text=%q, want [\"a\"]", a.Win, r.Texts)
						}
						m.covTexKeyForward = true
					}
					m.covKeyAShortcut = true
				case 1, 2, 3, 4:
					if r.SCDelta != 1 {
						return fmt.Errorf("win%d texture shortcut kind=%d ran %d times, want 1", a.Win, a.Kind, r.SCDelta)
					}
					if len(r.Keys) != 0 {
						return fmt.Errorf("win%d texture intercepted shortcut kind=%d leaked to SendKey: %+v", a.Win, a.Kind, r.Keys)
					}
					if a.Kind == 1 || a.Kind == 2 {
						m.covKeyAShortcut = true
					}
				case 5:
					if r.BareBDelta != 0 {
						return fmt.Errorf("win%d texture non-exclusive bare KeyB shortcut stole key from focused WebView", a.Win)
					}
					if len(r.Keys) != 2 || r.Keys[0].Key != KeyB || !r.Keys[0].Pressed || r.Keys[1].Key != KeyB || r.Keys[1].Pressed {
						return fmt.Errorf("win%d texture bare KeyB forwarded %+v, want press+release", a.Win, r.Keys)
					}
					if len(r.Texts) != 1 || r.Texts[0] != "b" {
						return fmt.Errorf("win%d texture bare KeyB text=%q, want [\"b\"]", a.Win, r.Texts)
					}
					m.covTexKeyForward = true
				case 6:
					wantRepeat := slices.Contains(vp.held, KeyX)
					if len(r.Keys) != 1 || r.Keys[0].Key != KeyX || !r.Keys[0].Pressed || r.Keys[0].Repeat != wantRepeat {
						return fmt.Errorf("win%d texture hold KeyX forwarded %+v, want pressed=true repeat=%v", a.Win, r.Keys, wantRepeat)
					}
					if !wantRepeat {
						vp.held = append(vp.held, KeyX)
					}
					m.covTexKeyForward = true
				}
			}
			for _, o := range r.Obs {
				if err := m.applyFrame(a.Win, wvsFlush, o); err != nil {
					return err
				}
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, keyArgs]{
			Pre: func(m wvcModel, a keyArgs) bool {
				wm := m.win[a.Win]
				return shown(m, a.Win) && wm.pubRevealed && !wm.modal && !wm.popover && !wm.pubModal && !wm.pubPopover && !wm.pressedOnWV && wm.slot >= 0 && wm.slot == wm.pubSlot && m.ctrls[wm.slot] != nil && m.ctrls[wm.slot].owner == a.Win && m.ctrls[wm.slot].viewID != 0
			},
		},
	)

	type blurRes struct {
		ViewID  int
		Keys    []webview.KeyInput
		AllPtrs map[int][]webview.PointerInput
		Focused bool
		Obs     wvcFrameObs
	}
	blurWV := stateful.StaticRule("BlurWebView", 4, wvcWinGen,
		func(s *wvcSUT, win int) blurRes {
			ww := s.wins[win]
			slotID := reactive.Peek(ww.slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return blurRes{}
			}
			mv.ResetInputs()
			ww.p.Click(ww.geom.point(wvcPtOther))
			obs := s.stepAndObserve(win, wvsFlush)
			keys := mv.KeyInputs()
			allPtrs := s.drainAllPointerInputs()
			_, _, focused, _, _ := mv.State()
			return blurRes{
				ViewID:  mv.ID,
				Keys:    keys,
				AllPtrs: allPtrs,
				Focused: focused,
				Obs:     obs,
			}
		},
		func(m *wvcModel, win int, r blurRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d BlurWebView: %w", win, err)
			}
			wm := &m.win[win]
			if r.ViewID == 0 {
				return nil
			}
			vp := m.viewProto(r.ViewID)
			if r.Focused {
				return fmt.Errorf("win%d: BlurWebView left view#%d focused=true", win, r.ViewID)
			}
			for _, hk := range vp.held {
				released := false
				for _, ev := range r.Keys {
					if ev.Key == hk && !ev.Pressed {
						released = true
						break
					}
				}
				if !released {
					return fmt.Errorf("win%d: BlurWebView did NOT release held key %v on view#%d (got %+v)", win, hk, r.ViewID, r.Keys)
				}
				m.covBlurRelease = true
			}
			vp.held = vp.held[:0]
			wm.pubFocused = false
			if cm := m.ctrls[wm.slot]; cm != nil {
				cm.focused = false
			}
			return m.applyFrame(win, wvsFlush, r.Obs)
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool {
				wm := m.win[win]
				return shown(m, win) && wm.pubFocused && !wm.modal && !wm.pubModal && !wm.pressedOnWV && wm.slot >= 0 && m.ctrls[wm.slot] != nil && m.ctrls[wm.slot].viewID != 0
			},
		},
	)

	// 8. Popup lifecycle via stateful.Bundle[int]
	type openPopupRes struct {
		PopupID     int
		ParentID    int
		URL         string
		ParentHasOp bool
	}
	openPopup := stateful.StaticRule("OpenPopup", 7, wvcWinGen,
		func(s *wvcSUT, win int) openPopupRes {
			slotID := reactive.Peek(s.wins[win].slot)
			mv := s.liveMockView(slotID)
			if mv == nil {
				return openPopupRes{}
			}
			_, _, _, _, gen := mv.State()
			s.mu.Lock()
			pid := s.nextID
			s.nextID++
			url := fmt.Sprintf("https://oauth.example/pop-%d", pid)
			rec := &wvcPopupRecord{id: pid, parentID: slotID, url: url}
			s.popups[pid] = rec
			s.mu.Unlock()

			childView := mv.SimulatePopup(gen, url)
			childView.Title = fmt.Sprintf("Popup-%d", pid)
			childView.Loading = true
			childView.Progress = 0.75
			childView.CanBack = true

			s.mu.Lock()
			rec.childView = childView
			s.pending[childView] = rec
			parentCtrl := s.ctrls[slotID]
			s.mu.Unlock()

			return openPopupRes{
				PopupID:     pid,
				ParentID:    slotID,
				URL:         url,
				ParentHasOp: parentCtrl.HasOpener(),
			}
		},
		func(m *wvcModel, win int, r openPopupRes) error {
			if r.PopupID == 0 {
				return nil
			}
			parent := m.ctrls[r.ParentID]
			if !r.ParentHasOp {
				return fmt.Errorf("parent ctrl%d HasOpener()=false right after SimulatePopup(%d)", r.ParentID, r.PopupID)
			}
			parent.openChildren++
			m.ctrls[r.PopupID] = &wvcCtrlModel{
				id:          r.PopupID,
				isPopup:     true,
				parentID:    r.ParentID,
				pendingAdpt: true,
				owner:       -1,
				presentable: true,
				url:         r.URL,
				hasOpener:   true,
				crashWindow: -1,
			}
			m.Popups.Add(r.PopupID)
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool {
				wm := m.win[win]
				return shown(m, win) && m.Popups.Len() < 4 && wm.slot >= 0 && wm.slot < wvcBaseCtrls && m.ctrls[wm.slot].owner == win && m.ctrls[wm.slot].viewID != 0
			},
		},
	)

	type closePopPageRes struct {
		ParentHasOp bool
		ChildHasOp  bool
		ChildClosed bool
		Adopted     bool
	}
	closePopupByPage := stateful.BundleRule("ClosePopupByPage", 7,
		func(m wvcModel) stateful.Bundle[int] { return m.Popups },
		nil,
		func(s *wvcSUT, pid int, _ struct{}) closePopPageRes {
			s.mu.Lock()
			rec := s.popups[pid]
			parent := s.ctrls[rec.parentID]
			adopted := rec.adopted
			cv := rec.childView
			s.mu.Unlock()

			_, _, _, _, cgen := cv.State()
			cv.SimulateClosed(cgen)

			res := closePopPageRes{
				ParentHasOp: parent.HasOpener(),
				Adopted:     adopted != nil,
			}
			if adopted != nil {
				res.ChildHasOp = adopted.HasOpener()
				res.ChildClosed = adopted.Closed()
			}
			return res
		},
		func(m *wvcModel, pid int, _ struct{}, r closePopPageRes) error {
			cm := m.ctrls[pid]
			if cm == nil || cm.pageClosed || cm.closed {
				return nil
			}
			cm.pageClosed = true
			if cm.hasOpener {
				cm.hasOpener = false
				if parent := m.ctrls[cm.parentID]; parent != nil && parent.openChildren > 0 {
					parent.openChildren--
				}
			}
			parent := m.ctrls[cm.parentID]
			wantParentOp := parent.hasOpener || parent.openChildren > 0
			if r.ParentHasOp != wantParentOp {
				return fmt.Errorf("popup %d SimulateClosed (adopted=%v): parent HasOpener()=%v, want %v (openChildren=%d)",
					pid, r.Adopted, r.ParentHasOp, wantParentOp, parent.openChildren)
			}
			if r.Adopted {
				if r.ChildHasOp {
					return fmt.Errorf("popup %d SimulateClosed after adoption left child.HasOpener()=true", pid)
				}
				if r.ChildClosed {
					return fmt.Errorf("popup %d SimulateClosed closed logical child controller", pid)
				}
			}
			return nil
		},
		stateful.BundleRuleOpts[wvcModel, int, struct{}]{
			Pre: func(m wvcModel, pid int, _ struct{}) bool {
				cm := m.ctrls[pid]
				return cm != nil && !cm.pageClosed && !cm.closed
			},
		},
	)

	type mountPopRes struct {
		Title    string
		URL      string
		Loading  bool
		Progress float64
		CanBack  bool
		Obs1     wvcFrameObs
		Obs2     wvcFrameObs
		AllPtrs  map[int][]webview.PointerInput
	}
	mountPopup := stateful.BundleRule("MountPopup", 4,
		func(m wvcModel) stateful.Bundle[int] { return m.Popups },
		func(_ int, _ wvcModel) homun.Gen[int] { return wvcWinGen },
		func(s *wvcSUT, pid int, win int) mountPopRes {
			for wi, ww := range s.wins {
				if wi != win && reactive.Peek(ww.slot) == pid {
					RunAction(SetTo(ww.slot, -1))
				}
			}
			RunAction(SetTo(s.wins[win].slot, pid))
			obs1 := s.stepAndObserve(win, wvsFlush)
			obs2 := s.stepAndObserve(win, wvsFlush)
			allPtrs := s.drainAllPointerInputs()
			s.mu.Lock()
			c := s.ctrls[pid]
			s.mu.Unlock()
			return mountPopRes{
				Title:    reactive.Peek(c.Title()),
				URL:      reactive.Peek(c.URL()),
				Loading:  reactive.Peek(c.Loading()),
				Progress: reactive.Peek(c.Progress()),
				CanBack:  reactive.Peek(c.CanGoBack()),
				Obs1:     obs1,
				Obs2:     obs2,
				AllPtrs:  allPtrs,
			}
		},
		func(m *wvcModel, pid int, win int, r mountPopRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("popup %d MountPopup: %w", pid, err)
			}
			cm := m.ctrls[pid]
			for wi := range m.win {
				if wi != win && m.win[wi].slot == pid {
					m.win[wi].slot = -1
				}
			}
			m.win[win].slot = pid
			m.covPopupMounted = true
			if err := m.applyFrame(win, wvsFlush, r.Obs1); err != nil {
				return err
			}
			if err := m.applyFrame(win, wvsFlush, r.Obs2); err != nil {
				return err
			}
			if m.cfg.ReplayOnReparent && !cm.pageClosed && cm.viewID != 0 && !cm.replaced {
				wantTitle := fmt.Sprintf("Popup-%d", pid)
				if r.Title != wantTitle || r.URL != cm.url || !r.Loading || r.Progress != 0.75 || !r.CanBack {
					return fmt.Errorf("popup %d Reparent state replay mismatch: got (title=%q url=%q loading=%v prog=%v back=%v), want (%q %q true 0.75 true)",
						pid, r.Title, r.URL, r.Loading, r.Progress, r.CanBack, wantTitle, cm.url)
				}
			}
			return nil
		},
		stateful.BundleRuleOpts[wvcModel, int, int]{
			Pre: func(m wvcModel, pid int, win int) bool {
				cm := m.ctrls[pid]
				return shown(m, win) && cm != nil && cm.adopted && !cm.closed && m.win[win].slot != pid
			},
		},
	)

	closePopupCtrl := stateful.BundleRule("ClosePopupCtrl", 3,
		func(m wvcModel) stateful.Bundle[int] { return m.Popups },
		nil,
		func(s *wvcSUT, pid int, _ struct{}) struct{} {
			s.mu.Lock()
			c := s.ctrls[pid]
			s.mu.Unlock()
			if c != nil {
				c.Close()
			}
			return struct{}{}
		},
		func(m *wvcModel, pid int, _ struct{}, _ struct{}) error {
			cm := m.ctrls[pid]
			if cm == nil || cm.closed {
				return nil
			}
			cm.closed = true
			cm.owner = -1
			cm.viewID = 0
			if cm.hasOpener {
				cm.hasOpener = false
				if parent := m.ctrls[cm.parentID]; parent != nil && parent.openChildren > 0 {
					parent.openChildren--
				}
			}
			return nil
		},
		stateful.BundleRuleOpts[wvcModel, int, struct{}]{
			Pre: func(m wvcModel, pid int, _ struct{}) bool {
				cm := m.ctrls[pid]
				return cm != nil && cm.adopted && !cm.closed
			},
		},
	)

	// 9. WindowMoveView.WindowMoved
	type moveWinRes struct {
		Deltas map[int]int
	}
	windowMove := stateful.StaticRule("WindowMove", 3, wvcWinGen,
		func(s *wvcSUT, win int) moveWinRes {
			before := make(map[int]int)
			for _, v := range s.drv.Views {
				before[v.ID] = v.WindowMoves()
			}
			s.wins[win].p.handle(ggwd.MoveEvent{X: float64(120 + win*10), Y: 80})
			deltas := make(map[int]int)
			for _, v := range s.drv.Views {
				if d := v.WindowMoves() - before[v.ID]; d != 0 {
					deltas[v.ID] = d
				}
			}
			return moveWinRes{Deltas: deltas}
		},
		func(m *wvcModel, win int, r moveWinRes) error {
			wantViews := make(map[int]bool)
			for _, cm := range m.ctrls {
				if cm.owner == win && cm.viewID != 0 {
					wantViews[cm.viewID] = true
				}
			}
			for vid := range wantViews {
				if r.Deltas[vid] != 1 {
					return fmt.Errorf("win%d WindowMove: mounted view#%d heard %d moves, want 1", win, vid, r.Deltas[vid])
				}
				m.covWindowMove = true
			}
			for vid, d := range r.Deltas {
				if !wantViews[vid] {
					return fmt.Errorf("win%d WindowMove: non-mounted view#%d heard %d moves, want 0", win, vid, d)
				}
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool { return shown(m, win) },
		},
	)

	// 10. HideWindow (tests detachAll pending-hides flush!) & ShowWindow & CloseAndReopenWindow
	type hideRes struct {
		PendingLeft int
		UnownedVis  []int
		AllPtrs     map[int][]webview.PointerInput
	}
	hideWin := stateful.StaticRule("HideWindow", 3, wvcWinGen,
		func(s *wvcSUT, win int) hideRes {
			p := s.wins[win].p
			w := p.Window()
			w.Hide()
			if len(w.natives.lastPassThrough) == 0 {
				p.webPassThrough = p.webPassThrough[:0]
			}
			allPtrs := s.drainAllPointerInputs()
			var unownedVis []int
			for _, v := range s.drv.Views {
				_, vis, _, closed, _ := v.State()
				if vis && !closed {
					unownedVis = append(unownedVis, v.ID)
				}
			}
			return hideRes{
				PendingLeft: len(w.natives.pendingHides),
				UnownedVis:  unownedVis,
				AllPtrs:     allPtrs,
			}
		},
		func(m *wvcModel, win int, r hideRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d HideWindow: %w", win, err)
			}
			if r.PendingLeft != 0 {
				return fmt.Errorf("win%d HideWindow left %d pendingHides unflushed", win, r.PendingLeft)
			}
			wm := &m.win[win]
			if wm.queued || wm.dropped {
				m.covDetachPending = true
			}
			wm.shown = false
			wm.fresh = false
			wm.pubRevealed = false
			wm.pubUnderlay = false
			wm.pubPtrRoute = false
			wm.pubFocused = false
			wm.pressedOnWV = false
			wm.pressedBtn = webview.PointerButtonNone
			// Any popup pending adoption on this window's parent is drained when
			// detachLease drops the parent's lease on HideWindow.
			for _, cm := range m.ctrls {
				if cm.isPopup && cm.pendingAdpt {
					parent := m.ctrls[cm.parentID]
					if parent != nil && parent.owner == win {
						cm.pendingAdpt = false
						cm.closed = true
						cm.viewID = 0
						if cm.hasOpener {
							cm.hasOpener = false
							if parent.openChildren > 0 {
								parent.openChildren--
							}
						}
					}
				}
			}
			for _, cm := range m.ctrls {
				if cm.owner == win {
					cm.owner = -1
					cm.focused = false
					if cm.viewID != 0 {
						m.viewProto(cm.viewID).held = nil
					}
				}
			}
			other := 1 - win
			for _, vid := range r.UnownedVis {
				ownedByOther := false
				for _, cm := range m.ctrls {
					if cm.viewID == vid && cm.owner == other {
						ownedByOther = true
						break
					}
				}
				if !ownedByOther && !m.win[other].queued && !m.win[other].dropped {
					return fmt.Errorf("win%d HideWindow left unowned view#%d still visible", win, vid)
				}
			}
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool { return shown(m, win) },
		},
	)

	showWin := stateful.StaticRule("ShowWindow", 4, wvcWinGen,
		func(s *wvcSUT, win int) struct{} {
			s.wins[win].p.Window().Show()
			return struct{}{}
		},
		func(m *wvcModel, win int, _ struct{}) error {
			m.win[win].shown = true
			return nil
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool { return !shown(m, win) },
		},
	)

	// CloseAndReopenWindow closes the probe window (exercising detachAll + dropped w.posted
	// for any pending unadopted popups!), then recreates a fresh probe at the same slot.
	type reopenRes struct {
		PendingLeft  int
		ClosedPopups map[int]bool // popupID -> childView.Closed
		AllPtrs      map[int][]webview.PointerInput
		Obs          wvcFrameObs
	}
	closeReopenWin := stateful.StaticRule("CloseAndReopenWindow", 2, wvcWinGen,
		func(s *wvcSUT, win int) reopenRes {
			ww := s.wins[win]
			oldW := ww.p.Window()
			ww.p.Close()
			pendingLeft := len(oldW.natives.pendingHides)

			closedPopups := make(map[int]bool)
			s.mu.Lock()
			for pid, rec := range s.popups {
				if rec.childView != nil {
					_, _, _, closed, _ := rec.childView.State()
					closedPopups[pid] = closed
				}
			}
			s.mu.Unlock()

			allPtrs := s.drainAllPointerInputs()

			// Recreate window probe and run one frame so UI thread stays marked.
			s.initWindowProbe(ww)
			obs := s.stepAndObserve(win, wvsFlush)
			return reopenRes{
				PendingLeft:  pendingLeft,
				ClosedPopups: closedPopups,
				AllPtrs:      allPtrs,
				Obs:          obs,
			}
		},
		func(m *wvcModel, win int, r reopenRes) error {
			if err := m.applyAllPointerInputs(r.AllPtrs); err != nil {
				return fmt.Errorf("win%d CloseAndReopenWindow: %w", win, err)
			}
			if r.PendingLeft != 0 {
				return fmt.Errorf("win%d Close left %d pendingHides unflushed", win, r.PendingLeft)
			}
			wm := &m.win[win]
			if wm.queued || wm.dropped {
				m.covDetachPending = true
			}
			// Any popup pending adoption on this window's parent MUST have been
			// closed & released when this window closed (never leaked!).
			for _, cm := range m.ctrls {
				if cm.isPopup && cm.pendingAdpt {
					parent := m.ctrls[cm.parentID]
					if parent != nil && parent.owner == win {
						if !r.ClosedPopups[cm.id] {
							return fmt.Errorf("win%d Close leaked unadopted popup %d (childView still open!)", win, cm.id)
						}
						cm.pendingAdpt = false
						cm.closed = true
						cm.viewID = 0
						if cm.hasOpener {
							cm.hasOpener = false
							if parent.openChildren > 0 {
								parent.openChildren--
							}
						}
					}
				}
			}
			// Any popup pending adoption on this window's parent is drained when
			// detachLease drops the parent's lease on HideWindow.
			for _, cm := range m.ctrls {
				if cm.isPopup && cm.pendingAdpt {
					parent := m.ctrls[cm.parentID]
					if parent != nil && parent.owner == win {
						cm.pendingAdpt = false
						cm.closed = true
						cm.viewID = 0
						if cm.hasOpener {
							cm.hasOpener = false
							if parent.openChildren > 0 {
								parent.openChildren--
							}
						}
					}
				}
			}
			for _, cm := range m.ctrls {
				if cm.owner == win {
					cm.owner = -1
					cm.focused = false
					if cm.viewID != 0 {
						m.viewProto(cm.viewID).held = nil
					}
				}
			}
			wm.shown = true
			wm.fresh = false
			wm.pubValid = false
			wm.pubFocused = false
			wm.pressedOnWV = false
			wm.pressedBtn = webview.PointerButtonNone
			wm.queued = false
			wm.dropped = false
			return m.applyFrame(win, wvsFlush, r.Obs)
		},
		stateful.RuleOpts[wvcModel, int]{
			Pre: func(m wvcModel, win int) bool { return shown(m, win) },
		},
	)

	// 11. EvalJS / Snapshot UI-goroutine rejection & off-UI execution
	type evalRes struct {
		UIEvalErr  error
		UISnapErr  error
		UIOpLeaked bool
		BGEval     string
		BGEvalErr  error
		BGSnapOK   bool
		BGSnapErr  error
	}
	evalSnap := stateful.StaticRule("EvalAndSnapshot", 3, wvcBaseCtrlGen,
		func(s *wvcSUT, cid int) evalRes {
			ctrl := s.ctrls[cid]
			s.drv.ResetOps()
			_, uiEvalErr := ctrl.EvalJS(context.Background(), "1+1")
			_, uiSnapErr := ctrl.Snapshot(context.Background())
			leaked := false
			for _, op := range s.drv.SnapshotOps() {
				if op.Kind == "eval_js" || op.Kind == "snapshot" {
					leaked = true
				}
			}
			type bgOut struct {
				js   string
				jerr error
				img  *image.RGBA
				serr error
			}
			ch := make(chan bgOut, 1)
			go func() {
				js, jerr := ctrl.EvalJS(context.Background(), "1+1")
				img, serr := ctrl.Snapshot(context.Background())
				ch <- bgOut{js: js, jerr: jerr, img: img, serr: serr}
			}()
			out := <-ch
			return evalRes{
				UIEvalErr:  uiEvalErr,
				UISnapErr:  uiSnapErr,
				UIOpLeaked: leaked,
				BGEval:     out.js,
				BGEvalErr:  out.jerr,
				BGSnapOK:   out.img != nil,
				BGSnapErr:  out.serr,
			}
		},
		func(m *wvcModel, cid int, r evalRes) error {
			if !errors.Is(r.UIEvalErr, ErrWebViewUIThread) || !errors.Is(r.UISnapErr, ErrWebViewUIThread) || r.UIOpLeaked {
				return fmt.Errorf("ctrl%d UI-thread EvalJS/Snapshot: evalErr=%v snapErr=%v leaked=%v, want ErrWebViewUIThread & no native ops",
					cid, r.UIEvalErr, r.UISnapErr, r.UIOpLeaked)
			}
			m.covEvalUIReject = true
			cm := m.ctrls[cid]
			switch {
			case cm.closed:
				if !errors.Is(r.BGEvalErr, ErrWebViewClosed) || !errors.Is(r.BGSnapErr, ErrWebViewClosed) {
					return fmt.Errorf("ctrl%d closed BG EvalJS/Snapshot: %v / %v, want ErrWebViewClosed", cid, r.BGEvalErr, r.BGSnapErr)
				}
			case cm.viewID == 0:
				if !errors.Is(r.BGEvalErr, ErrWebViewUnavailable) || !errors.Is(r.BGSnapErr, ErrWebViewUnavailable) {
					return fmt.Errorf("ctrl%d no-view BG EvalJS/Snapshot: %v / %v, want ErrWebViewUnavailable", cid, r.BGEvalErr, r.BGSnapErr)
				}
			default:
				if r.BGEvalErr != nil || r.BGEval != `"ok"` || r.BGSnapErr != nil || !r.BGSnapOK {
					return fmt.Errorf("ctrl%d live BG EvalJS/Snapshot: eval=(%q,%v) snap=(%v,%v)",
						cid, r.BGEval, r.BGEvalErr, r.BGSnapOK, r.BGSnapErr)
				}
			}
			return nil
		},
	)

	// 12. Suspend base controller
	suspendCtrl := stateful.StaticRule("SuspendCtrl", 2, wvcBaseCtrlGen,
		func(s *wvcSUT, cid int) bool {
			return s.ctrls[cid].Suspend()
		},
		func(m *wvcModel, cid int, ok bool) error {
			cm := m.ctrls[cid]
			want := !cm.closed && !cm.hasOpener && cm.openChildren == 0
			if ok != want {
				return fmt.Errorf("ctrl%d Suspend()=%v, want %v (closed=%v hasOpener=%v openChildren=%d)",
					cid, ok, want, cm.closed, cm.hasOpener, cm.openChildren)
			}
			if ok {
				cm.suspended = true
				cm.owner = -1
				cm.viewID = 0
				cm.focused = false
			}
			return nil
		},
	)

	return []stateful.ActionSpec[*wvcSUT, wvcModel]{
		mountBase, unmount,
		stepRule("StepWindow", 6, wvsFlush),
		stepRule("StepDeferred", 2, wvsDefer),
		stepRule("DropPresent", 2, wvsDrop),
		flush,
		togglePresentable, simInvalidate,
		crashRule, advClock, loadRule,
		togglePopover, toggleModal,
		ptrMove, dragOutside, multiClick, diagScroll, setCursor,
		focusAndKey, blurWV,
		openPopup, closePopupByPage, mountPopup, closePopupCtrl,
		windowMove, hideWin, showWin, closeReopenWin,
		evalSnap, suspendCtrl,
	}
}

func wvcAfterStep(t *homun.T, _ *wvcSUT, m wvcModel) {
	t.Classify("mode_texture", m.cfg.Mode == webview.RenderTexture)
	t.Classify("mode_underlay_ptr", m.cfg.Mode == webview.RenderUnderlay && m.cfg.PointerInput)
	t.Classify("mode_underlay_os", m.cfg.Mode == webview.RenderUnderlay && !m.cfg.PointerInput)
	t.Classify("create_pending", m.cfg.CreatePending)
	t.Classify("exclusive_keyA", m.cfg.ExclusiveA)

	t.Cover("presentable_toggled", 8, m.covPresentableOff || m.covPresentableOn)
	t.Cover("crash_fatal_backoff", 8, m.covFatalBackoff)
	t.Cover("crash_recoverable", 4, m.covRecoverable)
	t.Cover("pointer_drag_outside", 5, m.covPtrDragOut)
	t.Cover("pointer_multi_click", 3, m.covMultiClick)
	t.Cover("diagonal_scroll", 5, m.covDiagScroll)
	t.Cover("cursor_updated", 5, m.covCursorChange)
	t.Cover("keyA_shortcut_tested", 5, m.covKeyAShortcut)
	t.Cover("texture_key_forwarded", 2, m.covTexKeyForward)
	t.Cover("popup_adopted_or_early", 8, m.covPopupAdopted || m.covPopupEarly)
	t.Cover("window_moved", 6, m.covWindowMove)
	t.Cover("eval_ui_rejected", 8, m.covEvalUIReject)

	score := 0.0
	if m.covPresentableOff && m.covPresentableOn {
		score += 4
	}
	if m.covCrashHold {
		score += 10
	}
	if m.covCrashHoldClear {
		score += 12
	}
	if m.covCrashExpire {
		score += 8
	}
	if m.covPtrDragOut {
		score += 4
	}
	if m.covMultiClick {
		score += 4
	}
	if m.covDiagScroll {
		score += 4
	}
	if m.covOccludedPtr {
		score += 4
	}
	if m.covBlurRelease {
		score += 6
	}
	if m.covPopupEarly {
		score += 8
	}
	if m.covPopupMounted {
		score += 6
	}
	if m.covDetachPending {
		score += 6
	}
	for _, vp := range m.views {
		if len(vp.held) > 0 {
			score += 5
		}
	}
	t.Target(score)
}

func wvcProperty(t *homun.T) {
	cfg := t.Draw("cfg", wvcConfigGen)
	stateful.Property(stateful.Config[*wvcSUT, wvcModel]{
		MaxSteps:       35,
		NewSUT:         func() *wvcSUT { return newWVCSUT(cfg) },
		CloseSUT:       func(s *wvcSUT) { s.close() },
		NewModel:       func() wvcModel { return newWVCModel(cfg) },
		Actions:        wvcRules(),
		CheckInvariant: wvcInvariant,
		AfterStep:      wvcAfterStep,
		Final: func(t *homun.T, s *wvcSUT, m wvcModel) {
			for wi := range s.wins {
				s.wins[wi].p.FlushWebPresents()
				m.win[wi].queued = false
				m.win[wi].dropped = false
			}
			for wi := range s.wins {
				if m.win[wi].shown {
					obs := s.stepAndObserve(wi, wvsFlush)
					if err := m.applyAllPointerInputs(s.drainAllPointerInputs()); err != nil {
						t.Fatalf("final settle win%d ptrs: %v", wi, err)
					}
					if err := m.applyFrame(wi, wvsFlush, obs); err != nil {
						t.Fatalf("final settle win%d: %v", wi, err)
					}
				}
			}
			if err := wvcInvariant(s, m); err != nil {
				t.Fatalf("final quiescence invariant: %v", err)
			}
		},
	})(t)
}

func TestWebViewContractV2StatefulHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		wvcProperty(t)
	},
		homun.WithPropID("webview_contract_v2_stateful"),
		homun.WithChecks(200),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithWorkers(1),
	)
}

func FuzzWebViewContractV2StatefulHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		wvcProperty(t)
	}, homun.WithPropID("webview_contract_v2_stateful"))
}

// --- Focused Regression Tests for Every Mined Production Bug ---------------

// Bug #1 (HOMUN_REPLAY=v1:f994d429:6:b7f4ff7fcbf00f37:000000000001):
// buildShortcutSnapshot dropped exclusive bare KeyA (KeyA == 0 -> Chord{}).
func TestWebViewContractV2Regression_ExclusiveBareKeyAShortcut(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reg-excl-keya"})
	defer ctrl.Close()

	hits := 0
	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Window().Shortcut("a", func() { hits++ }).Exclusive()
	p.Step(0)

	snap := p.ShortcutSnapshot()
	if !snap.ShouldIntercept(KeyA, Mods{}) {
		t.Fatalf("exclusive bare KeyA (KeyA==0) was not intercepted: %+v", snap)
	}
	v := drv.Views[0]
	if !v.SimulateKey(webview.KeyEvent{Key: KeyA}) {
		t.Fatal("SimulateKey(bare KeyA) did not intercept registered exclusive shortcut")
	}
	p.Step(16 * time.Millisecond)
	if hits != 1 {
		t.Fatalf("exclusive bare KeyA shortcut ran %d times, want 1", hits)
	}
}

// Bug #2 (HOMUN_REPLAY=v1:f994d429:23:334d26c27ef14ba8:00000000000001100000000000011c00010d0000010e00):
// webViewKeyHandler retained stale inside/buttons state across Suspend()/Crash
// view replacement, sending PointerDown/PointerMove without PointerEnter to the
// newly created view.
func TestWebViewContractV2Regression_PointerStateResetAcrossViewReplacement(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	drv.PointerInput = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reg-ptr-reset"})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(40, 40), Sz(200, 150)), child: WebView(ctrl)}
	}, Sz(300, 240))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)

	// Enter view#1 so host.input.inside == true.
	p.Move(Pt(80, 80))
	p.Step(16 * time.Millisecond)
	if len(drv.Views) != 1 {
		t.Fatalf("want 1 view, got %d", len(drv.Views))
	}

	// Suspend closes view#1; next frame moves pointer outside while view is nil
	// and paints a fresh view#2.
	if !ctrl.Suspend() {
		t.Fatal("Suspend() returned false")
	}
	p.Move(Pt(10, 10))
	p.Step(16 * time.Millisecond)
	if len(drv.Views) != 2 {
		t.Fatalf("want fresh view#2 after resume, got %d views", len(drv.Views))
	}
	v2 := drv.Views[1]
	v2.ResetInputs()

	// Press inside slot on view#2: MUST send PointerEnter before PointerDown!
	p.Press(Pt(80, 80))
	p.Step(16 * time.Millisecond)
	ptrs := v2.PointerInputs()
	if len(ptrs) < 2 || ptrs[0].Kind != webview.PointerEnter || ptrs[1].Kind != webview.PointerDown {
		t.Fatalf("fresh view#2 received %+v, want PointerEnter then PointerDown", ptrs)
	}
}

// Bug #3 (HOMUN_REPLAY=v1:f994d429:10:2a87ec5360c1a1fd:01000000011400011b00):
// Closing (or hiding) a window while an OnPopup adoption closure is queued in
// w.posted leaked the native childView and permanently stuck parent.openChildren.
func TestWebViewContractV2Regression_UnadoptedPopupCleanedUpOnWindowClose(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	adoptions := 0
	parent := NewWebViewController(WebViewConfig{
		StoreID: "reg-popup-close-win",
		OnPopup: func(*WebViewController, string) { adoptions++ },
	})
	defer parent.Close()

	p := NewWindowProbe(func() Widget {
		return &fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(parent)}
	}, Sz(200, 150))
	p.SetWebViewDriver(drv)
	p.Step(0)

	v := drv.Views[0]
	_, _, _, _, gen := v.State()
	childView := v.SimulatePopup(gen, "https://oauth.example/pending")
	if !parent.HasOpener() {
		t.Fatal("parent should report HasOpener()=true while popup adoption is pending")
	}

	// Close window BEFORE stepping so w.posted is dropped.
	p.Close()
	if _, _, _, closed, _ := childView.State(); !closed {
		t.Fatal("Window.Close() leaked unadopted popup childView (still open)")
	}
	if parent.HasOpener() {
		t.Fatal("Window.Close() left parent.HasOpener()=true (openChildren leaked)")
	}
	if adoptions != 0 {
		t.Fatalf("expected 0 adoptions after window closed, got %d", adoptions)
	}
	if !parent.Suspend() {
		t.Fatal("parent.Suspend() failed after unadopted popup was cleaned up")
	}
}

// Bug #4 (HOMUN_REPLAY=v1:f994d429:17:0571ff4404a13f47:00000000000001000100010d0100011800):
// nativeWindowHost.windowMoved() notified a view that had already reparented to another
// window before the old window processed its posted forgetAndInvalidate cleanup.
func TestWebViewContractV2Regression_WindowMovedSkipsReparentedView(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reg-win-move-reparent"})
	defer ctrl.Close()

	showA, showB := State(true), State(false)
	build := func(show *StateValue[bool]) Builder {
		return func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(show) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}
	}
	pA := NewWindowProbe(build(showA), Sz(240, 200))
	defer pA.Close()
	pA.SetWebViewDriver(drv)
	pB := NewWindowProbe(build(showB), Sz(240, 200))
	defer pB.Close()
	pB.SetWebViewDriver(drv)

	pA.Step(0)
	v := drv.Views[0]

	// Move ctrl to winB and step winB (without stepping winA yet!).
	RunAction(SetTo(showA, false))
	RunAction(SetTo(showB, true))
	pB.Step(0)

	// Moving winA must NOT notify view#1 which is now leased to winB.
	pA.handle(ggwd.MoveEvent{X: 120, Y: 80})
	if got := v.WindowMoves(); got != 0 {
		t.Fatalf("moving old window notified reparented view %d times, want 0", got)
	}
	pB.handle(ggwd.MoveEvent{X: 200, Y: 90})
	if got := v.WindowMoves(); got != 1 {
		t.Fatalf("moving new owner window notified view %d times, want 1", got)
	}
}

// Bug #5 (HOMUN_REPLAY=v1:f994d429:22:f65ee85bbacc5be3:000000000000011400010e0001160000011500011300):
// webViewKeyHandler.HandleKey(KeyBlur) skipped v.Blur() when reactive c.focused
// was false (e.g. before OnFocus settled or after OnClosed), leaving native view focused.
func TestWebViewContractV2Regression_KeyBlurAlwaysBlursNativeView(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	drv.PointerInput = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reg-blur-native"})
	defer ctrl.Close()

	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.HitKey(Rct(Pt(10, 10), Sz(40, 40)), noopKeyHandler{})
			c.HitPointer(Rct(Pt(10, 10), Sz(40, 40)), &hoverTracker{})
			c.Paint(&fixedBoxWidget{rect: Rct(Pt(80, 20), Sz(200, 150)), child: WebView(ctrl)}, r)
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.Step(0)
	v := drv.Views[0]

	// Click slot (calls v.Focus(), posting OnFocus for next frame) and immediately
	// click sibling in the same frame before reactive c.focused becomes true.
	p.Click(Pt(120, 60))
	p.Click(Pt(25, 25))
	p.Step(16 * time.Millisecond)
	if _, _, focused, _, _ := v.State(); focused {
		t.Fatal("native view remained focused=true after KeyBlur before OnFocus settled")
	}
}

// Bug #6 (HOMUN_REPLAY=v1:f994d429:18:284efe84d64a8a7b:00000000000001080001011b00010a000200):
// Controller crashed on Window A, then mounted on Window B / reopened window
// during backoff/crashHold: LoadURL/LoadHTML/Reload woke stale crashWindow
// instead of the window currently hosting the placeholder.
func TestWebViewContractV2Regression_CrashWindowUpdatedOnWindowSwitch(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	clk := newWVCClock()
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reg-crash-win-switch", InitialURL: "http://app.localhost/"})
	ctrl.host.now = clk.now
	defer ctrl.Close()

	showA, showB := State(true), State(false)
	build := func(show *StateValue[bool]) Builder {
		return func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(show) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}
	}
	pA := NewWindowProbe(build(showA), Sz(240, 200))
	defer pA.Close()
	pA.SetWebViewDriver(drv)
	pB := NewWindowProbe(build(showB), Sz(240, 200))
	defer pB.Close()
	pB.SetWebViewDriver(drv)

	pA.Step(0)
	v := drv.Views[0]
	_, _, _, _, gen := v.State()

	// Fatal crash on winA.
	v.SimulateCrash(gen, true, "dead")
	pA.Step(16 * time.Millisecond)

	// Move crashed controller to winB during backoff and paint winB (placeholder).
	RunAction(SetTo(showA, false))
	RunAction(SetTo(showB, true))
	pB.Step(0)
	pB.Step(16 * time.Millisecond)
	if !pB.WebViewOpaque() {
		t.Fatal("winB should stay opaque while controller is in crash backoff")
	}

	// Reload must wake winB (NOT stale winA!) without needing a manual Repaint.
	ctrl.Reload()
	fr := pB.Step(16 * time.Millisecond)
	if fr.Painted == FrameSkipped {
		t.Fatal("Reload() did not wake winB after controller moved from winA during crash backoff")
	}
	if pB.WebViewOpaque() || len(drv.Views) != 2 {
		t.Fatalf("winB did not recover view on Reload(): opaque=%v views=%d", pB.WebViewOpaque(), len(drv.Views))
	}
}

// Bug #7 (HOMUN_REPLAY=v1:f994d429:16:4938867c182d29a3:010000000112000601000100010d0100):
// Direct cross-window reparent (winB attaches before winA detaches) left held
// keys and pointer hover stuck on the reparented RenderTexture view.
func TestWebViewContractV2Regression_DirectCrossWindowReparentReleasesInput(t *testing.T) {
	drv := webview.NewMockDriver(webview.RenderTexture)
	drv.PointerInput = true
	ctrl := NewWebViewController(WebViewConfig{StoreID: "reg-reparent-keys"})
	defer ctrl.Close()

	showA, showB := State(true), State(false)
	build := func(show *StateValue[bool]) Builder {
		return func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(show) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}
	}
	pA := NewWindowProbe(build(showA), Sz(240, 200))
	defer pA.Close()
	pA.SetWebViewDriver(drv)
	pB := NewWindowProbe(build(showB), Sz(240, 200))
	defer pB.Close()
	pB.SetWebViewDriver(drv)

	pA.Step(0)
	pA.Step(16 * time.Millisecond)
	v := drv.Views[0]

	// Focus view on winA and hold KeyX down.
	pA.Click(Pt(50, 50))
	pA.Step(16 * time.Millisecond)
	pA.Step(16 * time.Millisecond)
	v.ResetInputs()
	pA.handle(ggwd.KeyEvent{Key: KeyX, Pressed: true})
	pA.Step(16 * time.Millisecond)
	v.ResetInputs()

	// Reparent directly to winB without stepping winA first.
	RunAction(SetTo(showA, false))
	RunAction(SetTo(showB, true))
	pB.Step(0)

	keys := v.KeyInputs()
	releasedX := false
	for _, k := range keys {
		if k.Key == KeyX && !k.Pressed {
			releasedX = true
		}
	}
	if !releasedX {
		t.Fatalf("direct cross-window reparent did not release held KeyX: %+v", keys)
	}
	ptrs := v.PointerInputs()
	left := false
	for _, ev := range ptrs {
		if ev.Kind == webview.PointerLeave {
			left = true
		}
	}
	if !left {
		t.Fatalf("direct cross-window reparent did not emit PointerLeave: %+v", ptrs)
	}
}

// The driver of a view that crashed is drained while the backoff keeps the
// view from being made again, and in the frame that makes it.
func TestWebViewContractV2ReplayDrainAfterCrash(t *testing.T) {
	homun.Replay(t, "v1:f994d429:22:9be128b6ea631098:00000000000001080001010d0000010d000001090000", wvcProperty,
		homun.WithPropID("webview_contract_v2_stateful"),
	)
}

// So is that of a closed one whose slot is still painted, in a window opened
// again since.
func TestWebViewContractV2ReplayDrainAfterClose(t *testing.T) {
	homun.Replay(t, "v1:f994d429:20:0f635324de765313:0100000001140001060001160000011700011b00", wvcProperty,
		homun.WithPropID("webview_contract_v2_stateful"),
	)
}

// Replay regression pinning the exact shrunk homun token for Bug #7.
func TestWebViewContractV2ReplayBug7(t *testing.T) {
	homun.Replay(t, "v1:f994d429:16:4938867c182d29a3:010000000112000601000100010d0100", wvcProperty,
		homun.WithPropID("webview_contract_v2_stateful"),
	)
}

// wvcTwoWindows shows one WebView in either of two windows, taking its pointer
// input from ggui, in a slot at the origin.
func wvcTwoWindows(t *testing.T, mode webview.RenderMode) (ctrl *WebViewController, drv *webview.MockDriver, p [2]*WindowProbe, show [2]*StateValue[bool]) {
	drv = webview.NewMockDriver(mode)
	drv.PointerInput = true
	ctrl = NewWebViewController(WebViewConfig{StoreID: t.Name()})
	t.Cleanup(ctrl.Close)
	for i := range p {
		vis := State(i == 0)
		show[i] = vis
		p[i] = NewWindowProbe(func() Widget {
			return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
				if reactive.Get(vis) {
					c.Paint(&fixedBoxWidget{rect: Rct(Pt(0, 0), Sz(200, 150)), child: WebView(ctrl)}, r)
				}
			})
		}, Sz(240, 200))
		t.Cleanup(p[i].Close)
		p[i].SetWebViewDriver(drv)
	}
	p[0].Step(0)
	p[0].Step(16 * time.Millisecond)
	return ctrl, drv, p, show
}

// Bug #8 (HOMUN_REPLAY=v1:f994d429:21:ba1b66ba877eaa8a:00000000000001000100011d00010201010d010100):
// The cleanup Suspend posted to the old window ran after another window had
// resumed the controller, and reset the new view's pointer state.
func TestWebViewContractV2Regression_LateSuspendCleanupSparesResumedView(t *testing.T) {
	ctrl, drv, p, show := wvcTwoWindows(t, webview.RenderUnderlay)
	p[1].Step(0) // the other window's goroutine, so the cleanup is posted
	RunAction(SetTo(show[0], false))
	RunAction(SetTo(show[1], true))
	if !ctrl.Suspend() {
		t.Fatal("Suspend() returned false")
	}
	p[1].Step(16 * time.Millisecond)
	p[1].Move(Pt(50, 50))
	p[1].Step(16 * time.Millisecond)

	p[0].Step(16 * time.Millisecond) // runs the cleanup
	p[1].Step(16 * time.Millisecond)

	enters := 0
	for _, ev := range drv.Views[len(drv.Views)-1].PointerInputs() {
		if ev.Kind == webview.PointerEnter {
			enters++
		}
	}
	if enters != 1 {
		t.Fatalf("resumed view heard %d PointerEnters, want 1", enters)
	}
}

// Bug #9 (HOMUN_REPLAY=v1:f994d429:22:29153a03e20f9695:01000000011400011200000116000001000000011300):
// A focused view that left its slot, or moved to another window, kept the
// native focus.
func TestWebViewContractV2Regression_ViewLosesFocusWithItsSlot(t *testing.T) {
	for _, moved := range []bool{false, true} {
		ctrl, drv, p, show := wvcTwoWindows(t, webview.RenderTexture)
		p[0].Click(Pt(50, 50))
		p[0].Step(16 * time.Millisecond)
		p[0].Step(16 * time.Millisecond)
		v := drv.Views[0]
		if _, _, focused, _, _ := v.State(); !focused {
			t.Fatal("the click did not focus the view")
		}
		RunAction(SetTo(show[0], false))
		if moved {
			RunAction(SetTo(show[1], true))
			p[1].Step(0)
		} else {
			p[0].Step(16 * time.Millisecond)
		}
		if _, _, focused, _, _ := v.State(); focused || reactive.Peek(ctrl.host.focused) {
			t.Fatalf("moved=%v: view focused=%v, controller focused=%v, want neither", moved, focused, reactive.Peek(ctrl.host.focused))
		}
	}
}

// Bug #10 (HOMUN_REPLAY=v1:f994d429:18:7e893b16b0834937:010000000100010001020101000000010e00):
// A window that had lost the view, and not painted since, still sent it the
// pointer.
func TestWebViewContractV2Regression_OldWindowForwardsNoPointer(t *testing.T) {
	_, drv, p, show := wvcTwoWindows(t, webview.RenderUnderlay)
	RunAction(SetTo(show[1], true))
	p[1].Step(0)
	v := drv.Views[0]
	v.ResetInputs()
	p[0].w.deliver(frameInput{pos: Pt(50, 50), down: []MouseButton{MouseButtonLeft}})
	if got := v.PointerInputs(); len(got) != 0 {
		t.Fatalf("the window without the view sent it %+v", got)
	}
}

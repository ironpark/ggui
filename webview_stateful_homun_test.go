package ggui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// This file drives two WindowProbes that share one MockDriver and two
// WebViewControllers through random sequences of mounts, cross-window
// reparenting (with delayed, reordered and dropped present hooks), occluding
// popovers and FocusTrap modals, Hide/Show, pointer hover/capture and Escape,
// and checks every published WebView surface fact against a pure model:
//
//   - WebViewOpaque() == !(underlay slot attached at the window's last frame),
//   - WebViewPassThrough() is pixel-equivalent to slot \ (every hit region and
//     visible fill painted above it: popover, its click-away tail, modal, shadow),
//   - a controller that moved to another window is never hidden by its old one,
//   - an unmounted, unowned native view is hidden once its window presented,
//   - pointer entering an unoccluded hole clears ggui hover unless captured,
//   - ShortcutSnapshot intercepts exactly what ShouldIntercept documents.

const (
	wvsWins  = 2
	wvsCtrls = 2

	wvsTargetButton  = 0
	wvsTargetHole    = 1
	wvsTargetPopover = 2
	wvsTargetOutside = 3
	wvsTargets       = 4
)

var wvsWinSize = Sz(480, 300)

// wvsDroppedHideResyncFixed enforces that a native hide whose present hook was
// dropped is re-applied by the window's next presented frame.
const wvsDroppedHideResyncFixed = true

// wvsLatePresentAfterHideFixed enforces that a present hook queued BEFORE
// Window.Hide, landing after it, cannot resurrect stale pass-through rects.
const wvsLatePresentAfterHideFixed = true

// wvsGeom is one window's fixed layout. The two windows place their slot
// differently so a reparented view's bounds tell which window showed it.
type wvsGeom struct {
	btn, slot, popover, modal Rect
	// popoverHit is the popover's hit region: its fill plus a transparent
	// click-away tail below it, so only hit-region occlusion covers the tail.
	popoverHit Rect
	// modalShadow is painted (no hit region) under the modal, offset, so only
	// paint occlusion covers the part outside the modal.
	modalShadow Rect
}

func wvsGeometry(win int) wvsGeom {
	g := wvsGeom{
		btn:     Rct(Pt(10, 20), Sz(70, 60)),
		slot:    Rct(Pt(100, 20), Sz(300, 220)),
		popover: Rct(Pt(300, 60), Sz(160, 80)),   // straddles the slot's right edge
		modal:   Rct(Pt(180, 170), Sz(150, 110)), // straddles the slot's bottom edge
	}
	if win == 1 {
		g.slot = Rct(Pt(110, 30), Sz(280, 200))
	}
	g.popoverHit = Rct(g.popover.Origin, Sz(g.popover.Size.W, g.popover.Size.H+24))
	g.modalShadow = Rct(Pt(g.modal.Origin.X+8, g.modal.Origin.Y+8), g.modal.Size)
	return g
}

func (g wvsGeom) point(target int) Point {
	switch target {
	case wvsTargetButton:
		return Pt(45, 50)
	case wvsTargetHole:
		// Inside the slot, never under the popover or modal.
		return Pt(g.slot.Origin.X+30, g.slot.Origin.Y+30)
	case wvsTargetPopover:
		// Inside the popover; inside the slot (a hole) while the popover is closed.
		return Pt(380, 100)
	default:
		// Empty window area: no slot, popover, modal or button.
		return Pt(440, 280)
	}
}

// wvsInitialSlot is the controller each window hosts at setup: winA shows
// ctrl0, winB starts empty, so one MountSlot + one frame already reparents.
func wvsInitialSlot(win int) int {
	if win == 0 {
		return 0
	}
	return -1
}

func wvsTargetName(target int) string {
	return [...]string{"button", "hole", "popover", "outside"}[target]
}

// --- SUT -------------------------------------------------------------------

type wvsButton struct {
	hovered       bool
	enters, exits int
	downs, ups    int
	drags         int
	lastDrag      Point
}

func (b *wvsButton) HandlePointer(ev PointerEvent) bool {
	switch ev.Kind {
	case PointerEnter:
		b.hovered = true
		b.enters++
	case PointerExit:
		b.hovered = false
		b.exits++
	case PointerDown:
		b.downs++
	case PointerUp:
		b.ups++
	case PointerDrag:
		b.drags++
		b.lastDrag = ev.Pos
	}
	return true
}

type wvsWindow struct {
	p       *WindowProbe
	geom    wvsGeom
	slot    *StateValue[int]
	popover *StateValue[bool]
	modal   *StateValue[bool]
	btn     *wvsButton
	// pane is a hover region beneath the WebView slot (its content pane): the
	// only ggui region a pointer in an unoccluded hole is geometrically over.
	pane *hoverTracker

	bgEscapes   int
	shortcutHit int
}

type wvsSUT struct {
	drv   *webview.MockDriver
	mode  webview.RenderMode
	ctrls [wvsCtrls]*WebViewController
	wins  [wvsWins]*wvsWindow
}

func newWVSSUT(mode webview.RenderMode) *wvsSUT {
	s := &wvsSUT{drv: webview.NewMockDriver(mode), mode: mode}
	for i := range s.ctrls {
		s.ctrls[i] = NewWebViewController(WebViewConfig{
			StoreID:    fmt.Sprintf("ctrl%d", i),
			InitialURL: fmt.Sprintf("http://n-ctrl%d.localhost:3000/", i),
		})
	}
	for wi := range s.wins {
		ww := &wvsWindow{
			geom:    wvsGeometry(wi),
			slot:    State(wvsInitialSlot(wi)),
			popover: State(false),
			modal:   State(false),
			btn:     &wvsButton{},
			pane:    &hoverTracker{},
		}
		s.wins[wi] = ww
		ww.p = NewWindowProbe(func() Widget {
			return FromFuncs(
				func(c Constraints, _ Env) Size { return c.Max() },
				func(c *Canvas, r Rect) { s.paintWindow(ww, c, r) },
			)
		}, wvsWinSize)
		ww.p.SetWebViewDriver(s.drv)
		ww.p.SetDeferredWebPresents(true)
		w := ww.p.Window()
		w.Shortcut("cmd+k", func() { ww.shortcutHit++ })
		w.Shortcut("ctrl+tab", func() { ww.shortcutHit++ })
		w.Shortcut("f12", func() { ww.shortcutHit++ })
		w.Shortcut("escape", func() { ww.shortcutHit++ })
	}
	// Both windows paint once (winA already hosting ctrl0) and present.
	for wi := range s.wins {
		s.step(wi, wvsFlush)
	}
	return s
}

func (s *wvsSUT) paintWindow(ww *wvsWindow, c *Canvas, r Rect) {
	g := ww.geom
	// Background panel: a NON-overlay Escape handler and a painted F11 shortcut
	// that a FocusTrap modal it is not inside must disable.
	c.OnEscape(func() { ww.bgEscapes++ })
	c.Shortcut(MustChord("f11"), func() { ww.shortcutHit++ })

	// Hoverable / pressable ggui button beside the WebView slot.
	c.FillRect(g.btn, color.NRGBA{R: 50, G: 60, B: 70, A: 255})
	c.HitPointer(g.btn, ww.btn)
	c.HitPointer(g.slot, ww.pane)

	if i := reactive.Get(ww.slot); i >= 0 {
		c.Paint(&fixedBoxWidget{rect: g.slot, child: WebView(s.ctrls[i])}, r)
	}
	if reactive.Get(ww.popover) {
		c.FillRect(g.popover, color.NRGBA{R: 30, G: 30, B: 30, A: 240})
		c.HitPointer(g.popoverHit, &hoverTracker{})
		c.onOverlayEscape(func() { reactive.Set(ww.popover, false) })
	}
	if reactive.Get(ww.modal) {
		c.FocusTrap(ww, func() { reactive.Set(ww.modal, false) }, func(dst *Canvas) {
			dst.FillRect(g.modalShadow, color.NRGBA{A: 90})
			dst.FillRect(g.modal, color.NRGBA{R: 40, G: 40, B: 40, A: 255})
			dst.HitKey(g.modal, noopKeyHandler{})
			dst.HitPointer(g.modal, &hoverTracker{})
		})
	}
}

func (s *wvsSUT) close() {
	for _, ww := range s.wins {
		ww.p.Close()
	}
	for _, c := range s.ctrls {
		c.Close()
	}
}

// presentMode says what happens to the present hooks a frame queues.
type wvsPresent uint8

const (
	wvsFlush wvsPresent = iota // presented now
	wvsDefer                   // left queued for a later FlushPresents
	wvsDrop                    // dropped (failed / skipped present)
)

func (s *wvsSUT) step(win int, pm wvsPresent) {
	p := s.wins[win].p
	p.Step(16 * time.Millisecond)
	switch pm {
	case wvsFlush:
		p.FlushWebPresents()
	case wvsDrop:
		p.DropWebPresents()
	}
}

// mountSlot moves ctrl into win's slot like dragging a tab: a window that
// showed it stops painting it in the same action, but neither window has
// run a frame yet.
func (s *wvsSUT) mountSlot(win, ctrl int) {
	for wi, ww := range s.wins {
		if wi != win && reactive.Peek(ww.slot) == ctrl {
			RunAction(SetTo(ww.slot, -1))
		}
	}
	RunAction(SetTo(s.wins[win].slot, ctrl))
}

func (s *wvsSUT) viewOf(ctrl int) (*webview.MockView, int) {
	var found *webview.MockView
	n := 0
	id := fmt.Sprintf("ctrl%d", ctrl)
	for _, v := range s.drv.Views {
		if v.Cfg.StoreID == id {
			found = v
			n++
		}
	}
	return found, n
}

// --- Model -----------------------------------------------------------------

type wvsWinModel struct {
	slot           int
	popover, modal bool
	shown          bool

	// Published at the window's last frame.
	pubValid    bool // the window ran a frame at all (shortcut snapshot)
	fresh       bool // the window ran a frame since it was last shown (opacity)
	pubSlot     int
	pubUnderlay bool
	pubPopover  bool
	pubModal    bool
	// routeHole: the host still routes pointer input around the published
	// holes (set by a frame with an underlay slot, cleared by Hide).
	routeHole bool

	queued  bool // a frame's present hooks wait for FlushPresents
	dropped bool // a frame's present hooks were dropped and not yet resynced

	// ptStaleRisk: hooks queued before Hide may land and leave stale
	// pass-through (waived while wvsLatePresentAfterHideFixed is false) until
	// a post-Hide frame with an underlay slot re-syncs it.
	ptStaleRisk            bool
	underlayFrameSinceHide bool

	pressed bool
	hovered bool // the button was last seen hovered

	opaqueFalseBeforeHide bool
}

type wvsModel struct {
	underlay bool
	win      [wvsWins]wvsWinModel
	// owner is the window holding each controller's lease, or -1.
	owner [wvsCtrls]int
	// pendingHide[w][c]: window w detached c in a frame whose hide hook has not
	// been presented yet (queued or dropped).
	pendingHide [wvsWins][wvsCtrls]bool
	everShown   [wvsCtrls]bool
	// lostHide[c]: a hide hook for c was dropped while wvsDroppedHideResyncFixed
	// is false; the hidden check is waived until a window leases c again.
	lostHide [wvsCtrls]bool

	reparents    int
	partialHole  bool
	hoverCleared bool
	opaqueBack   bool
	trapEscaped  bool
}

func newWVSModel(underlay bool) wvsModel {
	m := wvsModel{underlay: underlay}
	for i := range m.win {
		m.win[i] = wvsWinModel{slot: wvsInitialSlot(i), pubSlot: -1, shown: true}
	}
	for i := range m.owner {
		m.owner[i] = -1
	}
	for i := range m.win {
		m.applyFrame(i, wvsFlush)
	}
	return m
}

func (m *wvsModel) mountSlot(win, ctrl int) {
	for wi := range m.win {
		if wi != win && m.win[wi].slot == ctrl {
			m.win[wi].slot = -1
		}
	}
	m.win[win].slot = ctrl
}

func wvsImageRect(r Rect) image.Rectangle { return rectToImageRect(r) }

// expectedPassThrough is the window's slot minus every occluder painted above
// it, as of the window's last frame.
func (m *wvsModel) expectedPassThrough(win int) (slot image.Rectangle, occs []image.Rectangle) {
	wm := &m.win[win]
	if !wm.pubUnderlay {
		return image.Rectangle{}, nil
	}
	g := wvsGeometry(win)
	slot = wvsImageRect(g.slot).Intersect(image.Rect(0, 0, int(wvsWinSize.W), int(wvsWinSize.H)))
	if wm.pubPopover {
		occs = append(occs, wvsImageRect(g.popoverHit))
	}
	if wm.pubModal {
		occs = append(occs, wvsImageRect(g.modal), wvsImageRect(g.modalShadow))
	}
	return slot, occs
}

func (m *wvsModel) inHole(win int, pt Point) bool {
	if !m.win[win].routeHole {
		return false
	}
	slot, occs := m.expectedPassThrough(win)
	if slot.Empty() {
		return false
	}
	ip := image.Pt(int(pt.X), int(pt.Y))
	if !ip.In(slot) {
		return false
	}
	for _, o := range occs {
		if ip.In(o) {
			return false
		}
	}
	return true
}

// applyFrame updates the model for one frame of win under present mode pm.
func (m *wvsModel) applyFrame(win int, pm wvsPresent) {
	wm := &m.win[win]
	for c := range wvsCtrls {
		switch {
		case wm.slot == c:
			if prev := m.owner[c]; prev >= 0 && prev != win {
				m.reparents++
			}
			m.owner[c] = win
			m.everShown[c] = true
			m.lostHide[c] = false
			for w := range m.pendingHide {
				m.pendingHide[w][c] = false
			}
		case m.owner[c] == win:
			// Slot no longer painted here: the frame releases the lease and
			// queues a guarded native hide.
			m.owner[c] = -1
			m.pendingHide[win][c] = true
		}
	}
	wm.pubValid = true
	wm.fresh = true
	wm.pubSlot = wm.slot
	wm.pubUnderlay = m.underlay && wm.slot >= 0
	wm.routeHole = wm.pubUnderlay
	if wm.pubUnderlay {
		wm.underlayFrameSinceHide = true
	}
	wm.pubPopover = wm.popover
	wm.pubModal = wm.modal
	if wm.opaqueFalseBeforeHide && !wm.pubUnderlay {
		m.opaqueBack = true
	}
	wm.opaqueFalseBeforeHide = false
	if wm.pubUnderlay && (wm.pubPopover || wm.pubModal) {
		if slot, occs := m.expectedPassThrough(win); len(subtractRects(slot, occs)) > 0 {
			m.partialHole = true
		}
	}

	if !m.underlay {
		// Texture mode presents inline: hooks never wait.
		pm = wvsFlush
	}
	switch pm {
	case wvsFlush:
		wm.queued = true
		m.flushed(win)
	case wvsDefer:
		wm.queued = true
	case wvsDrop:
		wm.queued = false
		wm.dropped = true
		if !wvsDroppedHideResyncFixed {
			// Known gap (reported): the host never re-issues a hide whose present
			// was dropped, so the next applied present leaves the view shown.
			for c := range wvsCtrls {
				if m.pendingHide[win][c] {
					m.lostHide[c] = true
				}
			}
		}
	}
}

// flushed presents win's queued hooks; with none queued it changes nothing
// (a dropped present stays dropped until a later frame's hook is presented).
func (m *wvsModel) flushed(win int) {
	wm := &m.win[win]
	if !wm.queued {
		return
	}
	// A hook that publishes changed pass-through (any underlay frame after
	// Hide) or the forced re-sync after a dropped present clears the risk.
	if wm.underlayFrameSinceHide || wm.dropped {
		wm.ptStaleRisk = false
	}
	wm.queued = false
	wm.dropped = false
	for c := range wvsCtrls {
		m.pendingHide[win][c] = false
	}
}

func (m *wvsModel) activeOccluders() int {
	n := 0
	for _, wm := range m.win {
		if wm.pubUnderlay && wm.pubPopover {
			n++
		}
		if wm.pubUnderlay && wm.pubModal {
			n++
		}
	}
	return n
}

// --- Invariants --------------------------------------------------------------

func wvsCmdMod() Mods {
	if runtime.GOOS == "darwin" {
		return Mods{Meta: true}
	}
	return Mods{Ctrl: true}
}

func wvsCheckPassThrough(win int, got []image.Rectangle, slot image.Rectangle, occs []image.Rectangle) error {
	bounds := image.Rect(0, 0, int(wvsWinSize.W), int(wvsWinSize.H))
	for i, r := range got {
		if r.Empty() {
			return fmt.Errorf("win%d pass-through rect %d is empty: %v", win, i, got)
		}
		if !r.In(bounds) {
			return fmt.Errorf("win%d pass-through rect %v escapes window %v", win, r, bounds)
		}
		for j := i + 1; j < len(got); j++ {
			if r.Overlaps(got[j]) {
				return fmt.Errorf("win%d pass-through rects %v and %v overlap", win, r, got[j])
			}
		}
	}
	// Exact equivalence over a compressed coordinate grid: every elementary
	// cell is covered by exactly as many published rects as the model says
	// (1 inside slot \ ∪occs, else 0).
	xs := []int{bounds.Min.X, bounds.Max.X}
	ys := []int{bounds.Min.Y, bounds.Max.Y}
	add := func(r image.Rectangle) {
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
			pt := image.Pt(xs[xi], ys[yi]) // cell's top-left pixel represents the cell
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
				return fmt.Errorf("win%d pass-through cell at %v covered %d times, want %d (slot=%v occs=%v got=%v)",
					win, pt, have, want, slot, occs, got)
			}
		}
	}
	return nil
}

func wvsCheckShortcuts(win int, snap *ShortcutSnapshot, wm *wvsWinModel) error {
	if snap == nil {
		return fmt.Errorf("win%d: nil ShortcutSnapshot", win)
	}
	if snap.HasFocusTrap != wm.pubModal {
		return fmt.Errorf("win%d: HasFocusTrap=%v, want %v (modal open)", win, snap.HasFocusTrap, wm.pubModal)
	}
	if want := wm.pubModal || wm.pubPopover; snap.HasEscapeHandler != want {
		return fmt.Errorf("win%d: HasEscapeHandler=%v, want %v (popover=%v modal=%v; background OnEscape must not count)",
			win, snap.HasEscapeHandler, want, wm.pubPopover, wm.pubModal)
	}
	if got, want := snap.ShouldIntercept(KeyEscape, Mods{}), snap.HasFocusTrap || snap.HasEscapeHandler; got != want {
		return fmt.Errorf("win%d: ShouldIntercept(Escape)=%v, want %v", win, got, want)
	}
	for _, k := range []struct {
		name string
		key  KeyboardKey
		mods Mods
	}{
		{"cmd+k", KeyK, wvsCmdMod()},
		{"ctrl+tab", KeyTab, Mods{Ctrl: true}},
		{"f12", KeyF12, Mods{}},
	} {
		if !snap.ShouldIntercept(k.key, k.mods) {
			return fmt.Errorf("win%d: registered %s not intercepted (snap=%+v)", win, k.name, *snap)
		}
	}
	// A painted F11 shortcut outside an open FocusTrap is disabled.
	if got, want := snap.ShouldIntercept(KeyF11, Mods{}), !wm.pubModal; got != want {
		return fmt.Errorf("win%d: ShouldIntercept(F11 painted outside trap)=%v, want %v", win, got, want)
	}
	if snap.ShouldIntercept(KeyA, Mods{}) || snap.ShouldIntercept(KeyA, Mods{Shift: true}) {
		return fmt.Errorf("win%d: bare typing key A intercepted", win)
	}
	if snap.ShouldIntercept(KeyF5, Mods{}) {
		return fmt.Errorf("win%d: unregistered F5 intercepted", win)
	}
	return nil
}

func wvsInvariant(s *wvsSUT, m wvsModel) error {
	var errs []error
	for wi, ww := range s.wins {
		wm := &m.win[wi]
		if wm.pubValid {
			if err := wvsCheckShortcuts(wi, ww.p.ShortcutSnapshot(), wm); err != nil {
				errs = append(errs, err)
			}
		}
		if !wm.shown || !wm.fresh {
			continue
		}
		if got, want := ww.p.WebViewOpaque(), !wm.pubUnderlay; got != want {
			errs = append(errs, fmt.Errorf("win%d: WebViewOpaque()=%v, want %v (underlay slot attached=%v)", wi, got, want, wm.pubUnderlay))
		}
		if wm.queued || wm.dropped || wm.ptStaleRisk {
			continue // pass-through commits with the present hook
		}
		slot, occs := m.expectedPassThrough(wi)
		if err := wvsCheckPassThrough(wi, ww.p.WebViewPassThrough(), slot, occs); err != nil {
			errs = append(errs, err)
		}
	}

	for c := range wvsCtrls {
		v, n := s.viewOf(c)
		if n > 1 {
			errs = append(errs, fmt.Errorf("ctrl%d: %d native views created; reparenting must reuse one", c, n))
		}
		if !m.everShown[c] {
			if n != 0 {
				errs = append(errs, fmt.Errorf("ctrl%d: native view created before any window painted it", c))
			}
			continue
		}
		if v == nil {
			if m.underlay || m.owner[c] >= 0 {
				errs = append(errs, fmt.Errorf("ctrl%d: painted but no native view exists", c))
			}
			continue
		}
		bounds, visible, _, closed, _ := v.State()
		if closed || s.ctrls[c].Closed() {
			errs = append(errs, fmt.Errorf("ctrl%d: native view or controller closed by window lifecycle", c))
		}
		if o := m.owner[c]; o >= 0 {
			ow := &m.win[o]
			if ow.shown && !ow.queued && !ow.dropped {
				want := wvsImageRect(wvsGeometry(o).slot)
				if !visible || bounds != want {
					errs = append(errs, fmt.Errorf("ctrl%d: leased to win%d but native view visible=%v bounds=%v, want visible at %v",
						c, o, visible, bounds, want))
				}
			}
			continue
		}
		pending := false
		for w := range wvsWins {
			pending = pending || m.pendingHide[w][c]
		}
		if !pending && visible && !m.lostHide[c] {
			errs = append(errs, fmt.Errorf("ctrl%d: no window leases it and every hide was presented, but native view still visible at %v", c, bounds))
		}
	}
	return errors.Join(errs...)
}

// --- Rules -----------------------------------------------------------------

type wvsMountArgs struct{ Win, Ctrl int }

type wvsMoveArgs struct {
	Win  int
	Path []int // pointer targets visited in order, one frame each
}

func cloneWVSMoveArgs(a wvsMoveArgs) wvsMoveArgs {
	a.Path = slices.Clone(a.Path)
	return a
}

func formatWVSMoveArgs(a wvsMoveArgs) string {
	names := make([]string, len(a.Path))
	for i, t := range a.Path {
		names[i] = wvsTargetName(t)
	}
	return fmt.Sprintf("MovePointer(win%d, %s)", a.Win, strings.Join(names, "→"))
}

// wvsHop is what one pointer frame observed.
type wvsHop struct {
	Hovered       bool
	ExitsDelta    int
	EntersDelta   int
	DragsDelta    int
	LastDrag      Point
	CaptureActive bool
	PaneHovered   bool
}

func wvsObserveHop(s *wvsSUT, win int, pt Point, before wvsButton) wvsHop {
	ww := s.wins[win]
	b := ww.btn
	return wvsHop{
		Hovered:       b.hovered,
		ExitsDelta:    b.exits - before.exits,
		EntersDelta:   b.enters - before.enters,
		DragsDelta:    b.drags - before.drags,
		LastDrag:      b.lastDrag,
		CaptureActive: ww.p.Window().input.pressed != nil,
		PaneHovered:   ww.pane.hovered,
	}
}

var wvsWinGen = gen.IntRange(0, wvsWins-1)

// wvsPathGen favours the button and the hole, the pair whose crossing tests
// hover leave and drag capture.
var wvsPathGen = homun.Custom(func(s *homun.Source) []int {
	n := 1 + s.DrawWeighted([]int{2, 3, 2})
	path := make([]int, n)
	for i := range path {
		path[i] = s.DrawWeighted([]int{4, 4, 2, 1})
	}
	return path
})

func wvsRules() []stateful.ActionSpec[*wvsSUT, wvsModel] {
	shown := func(m wvsModel, win int) bool { return m.win[win].shown }
	// Input routes against the hit regions of the window's last frame.
	routed := func(m wvsModel, win int) bool { return m.win[win].shown && m.win[win].pubValid }

	mount := stateful.Rule("MountSlot", 5,
		func(m wvsModel) homun.Gen[wvsMountArgs] {
			return homun.Custom(func(s *homun.Source) wvsMountArgs {
				win := s.Draw(wvsWinGen)
				// Mostly drag the tab the other window shows (a live
				// reparent), else mount either controller.
				if other := m.win[1-win].slot; other >= 0 && s.DrawBool(0.6) {
					return wvsMountArgs{Win: win, Ctrl: other}
				}
				return wvsMountArgs{Win: win, Ctrl: s.Draw(gen.IntRange(0, wvsCtrls-1))}
			})
		},
		func(s *wvsSUT, a wvsMountArgs) struct{} {
			s.mountSlot(a.Win, a.Ctrl)
			return struct{}{}
		},
		func(m *wvsModel, a wvsMountArgs, _ struct{}) error {
			m.mountSlot(a.Win, a.Ctrl)
			return nil
		},
		stateful.RuleOpts[wvsModel, wvsMountArgs]{
			Pre:    func(m wvsModel, a wvsMountArgs) bool { return m.win[a.Win].slot != a.Ctrl },
			Format: func(a wvsMountArgs) string { return fmt.Sprintf("MountSlot(win%d, ctrl%d)", a.Win, a.Ctrl) },
		},
	)

	unmount := stateful.StaticRule("UnmountSlot", 2, wvsWinGen,
		func(s *wvsSUT, win int) struct{} {
			RunAction(SetTo(s.wins[win].slot, -1))
			return struct{}{}
		},
		func(m *wvsModel, win int, _ struct{}) error {
			m.win[win].slot = -1
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return m.win[win].slot >= 0 },
			Format: func(win int) string { return fmt.Sprintf("UnmountSlot(win%d)", win) },
		},
	)

	togglePopover := stateful.StaticRule("TogglePopover", 3, wvsWinGen,
		func(s *wvsSUT, win int) struct{} {
			ww := s.wins[win]
			RunAction(SetTo(ww.popover, !reactive.Peek(ww.popover)))
			return struct{}{}
		},
		func(m *wvsModel, win int, _ struct{}) error {
			m.win[win].popover = !m.win[win].popover
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{Format: func(win int) string { return fmt.Sprintf("TogglePopover(win%d)", win) }},
	)

	toggleModal := stateful.StaticRule("ToggleFocusTrapModal", 3, wvsWinGen,
		func(s *wvsSUT, win int) struct{} {
			ww := s.wins[win]
			RunAction(SetTo(ww.modal, !reactive.Peek(ww.modal)))
			return struct{}{}
		},
		func(m *wvsModel, win int, _ struct{}) error {
			m.win[win].modal = !m.win[win].modal
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{Format: func(win int) string { return fmt.Sprintf("ToggleFocusTrapModal(win%d)", win) }},
	)

	type hideRes struct{ HostPassThrough, HostMounted int }
	hide := stateful.StaticRule("HideWindow", 2, wvsWinGen,
		func(s *wvsSUT, win int) hideRes {
			p := s.wins[win].p
			w := p.Window()
			w.Hide()
			r := hideRes{HostPassThrough: len(w.natives.lastPassThrough), HostMounted: len(w.natives.mounted)}
			if r.HostPassThrough == 0 {
				// Window.Hide clears pass-through through a sink built on the
				// native window (native.SetPassThroughRects(nw, nil)); a probe
				// has none, so stand in for that native side effect here.
				p.webPassThrough = p.webPassThrough[:0]
			}
			return r
		},
		func(m *wvsModel, win int, r hideRes) error {
			if r.HostPassThrough != 0 || r.HostMounted != 0 {
				return fmt.Errorf("Hide left %d pass-through rects and %d mounted slots on the host", r.HostPassThrough, r.HostMounted)
			}
			wm := &m.win[win]
			wm.opaqueFalseBeforeHide = wm.fresh && wm.pubUnderlay
			wm.routeHole = false // detachAll drops the holes with the leases
			wm.underlayFrameSinceHide = false
			if wm.queued && !wvsLatePresentAfterHideFixed {
				wm.ptStaleRisk = true
			}
			wm.shown = false
			wm.fresh = false
			for c := range wvsCtrls {
				if m.owner[c] == win {
					m.owner[c] = -1 // detached and hidden synchronously
				}
			}
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return shown(m, win) && !m.win[win].pressed },
			Format: func(win int) string { return fmt.Sprintf("HideWindow(win%d)", win) },
		},
	)

	show := stateful.StaticRule("ShowWindow", 3, wvsWinGen,
		func(s *wvsSUT, win int) struct{} {
			s.wins[win].p.Window().Show()
			return struct{}{}
		},
		func(m *wvsModel, win int, _ struct{}) error {
			m.win[win].shown = true
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return !shown(m, win) },
			Format: func(win int) string { return fmt.Sprintf("ShowWindow(win%d)", win) },
		},
	)

	stepRule := func(name string, weight int, pm wvsPresent) stateful.ActionSpec[*wvsSUT, wvsModel] {
		return stateful.StaticRule(name, weight, wvsWinGen,
			func(s *wvsSUT, win int) struct{} {
				s.step(win, pm)
				return struct{}{}
			},
			func(m *wvsModel, win int, _ struct{}) error {
				m.applyFrame(win, pm)
				return nil
			},
			stateful.RuleOpts[wvsModel, int]{
				Pre: func(m wvsModel, win int) bool {
					return shown(m, win) && (pm == wvsFlush || m.underlay)
				},
				Format: func(win int) string { return fmt.Sprintf("%s(win%d)", name, win) },
			},
		)
	}

	flush := stateful.StaticRule("FlushPresents", 4, wvsWinGen,
		func(s *wvsSUT, win int) struct{} {
			s.wins[win].p.FlushWebPresents()
			return struct{}{}
		},
		func(m *wvsModel, win int, _ struct{}) error {
			m.flushed(win)
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return m.win[win].queued },
			Format: func(win int) string { return fmt.Sprintf("FlushPresents(win%d)", win) },
		},
	)

	move := stateful.Rule("MovePointer", 5,
		func(wvsModel) homun.Gen[wvsMoveArgs] {
			return homun.Custom(func(s *homun.Source) wvsMoveArgs {
				return wvsMoveArgs{
					Win:  s.Draw(wvsWinGen),
					Path: s.Draw(wvsPathGen),
				}
			})
		},
		func(s *wvsSUT, a wvsMoveArgs) []wvsHop {
			ww := s.wins[a.Win]
			hops := make([]wvsHop, 0, len(a.Path))
			for _, target := range a.Path {
				pt := ww.geom.point(target)
				before := *ww.btn
				ww.p.Move(pt)
				s.step(a.Win, wvsFlush)
				hops = append(hops, wvsObserveHop(s, a.Win, pt, before))
			}
			return hops
		},
		func(m *wvsModel, a wvsMoveArgs, hops []wvsHop) error {
			if len(hops) != len(a.Path) {
				return fmt.Errorf("observed %d hops for a %d-hop path", len(hops), len(a.Path))
			}
			g := wvsGeometry(a.Win)
			for i, target := range a.Path {
				wm := &m.win[a.Win]
				pt := g.point(target)
				hop := hops[i]
				// Routing reads the pass-through published by the previous frame.
				inHole := m.inHole(a.Win, pt)
				wasHovered := wm.hovered
				popoverRouted := wm.pubPopover // regions of the previous frame
				m.applyFrame(a.Win, wvsFlush)

				if wm.pressed {
					// Captured drag: the button keeps the press wherever the
					// pointer goes, including across an unoccluded hole.
					if !hop.CaptureActive {
						return fmt.Errorf("hop %d (%s): pointer capture lost while the button is held", i, wvsTargetName(target))
					}
					if hop.DragsDelta == 0 || hop.LastDrag != pt {
						return fmt.Errorf("hop %d (%s, hole=%v): held button got %d drags, last at %v, want a drag at %v",
							i, wvsTargetName(target), inHole, hop.DragsDelta, hop.LastDrag, pt)
					}
					wm.hovered = hop.Hovered
					continue
				}
				if hop.CaptureActive {
					return fmt.Errorf("hop %d (%s): capture active with no button held", i, wvsTargetName(target))
				}
				wantHovered := target == wvsTargetButton
				if hop.Hovered != wantHovered {
					return fmt.Errorf("hop %d (%s, hole=%v): button hovered=%v, want %v", i, wvsTargetName(target), inHole, hop.Hovered, wantHovered)
				}
				if wasHovered && !wantHovered && hop.ExitsDelta == 0 {
					return fmt.Errorf("hop %d (%s, hole=%v): hovered button got no PointerExit", i, wvsTargetName(target), inHole)
				}
				// The pane under the slot is hovered exactly when the pointer is
				// over it outside a hole: entering an unoccluded hole must
				// deliver PointerExit even though the pane lies beneath it.
				overPane := target == wvsTargetHole || (target == wvsTargetPopover && !popoverRouted)
				if want := overPane && !inHole; hop.PaneHovered != want {
					return fmt.Errorf("hop %d (%s, hole=%v): slot pane hovered=%v, want %v", i, wvsTargetName(target), inHole, hop.PaneHovered, want)
				}
				if wasHovered && inHole {
					m.hoverCleared = true
				}
				wm.hovered = hop.Hovered
			}
			return nil
		},
		stateful.RuleOpts[wvsModel, wvsMoveArgs]{
			Pre:       func(m wvsModel, a wvsMoveArgs) bool { return routed(m, a.Win) },
			Format:    formatWVSMoveArgs,
			CloneArgs: cloneWVSMoveArgs,
		},
	)

	type pressRes struct {
		Downs, Ups    int
		CaptureActive bool
		Hovered       bool
	}
	press := stateful.StaticRule("PressButton", 2, wvsWinGen,
		func(s *wvsSUT, win int) pressRes {
			ww := s.wins[win]
			before := *ww.btn
			ww.p.Press(ww.geom.point(wvsTargetButton))
			s.step(win, wvsFlush)
			return pressRes{Downs: ww.btn.downs - before.downs, CaptureActive: ww.p.Window().input.pressed != nil, Hovered: ww.btn.hovered}
		},
		func(m *wvsModel, win int, r pressRes) error {
			m.applyFrame(win, wvsFlush)
			wm := &m.win[win]
			if r.Downs != 1 || !r.CaptureActive {
				return fmt.Errorf("press on button: downs=%d capture=%v, want 1/true", r.Downs, r.CaptureActive)
			}
			wm.pressed = true
			wm.hovered = r.Hovered
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return routed(m, win) && !m.win[win].pressed },
			Format: func(win int) string { return fmt.Sprintf("PressButton(win%d)", win) },
		},
	)

	release := stateful.StaticRule("ReleaseButton", 2, wvsWinGen,
		func(s *wvsSUT, win int) pressRes {
			ww := s.wins[win]
			before := *ww.btn
			pos := Pt(45, 50)
			if cf := ww.p.Window().canvas.fs(); cf.hasPointer {
				pos = cf.pointer
			}
			ww.p.Release(pos)
			s.step(win, wvsFlush)
			return pressRes{Ups: ww.btn.ups - before.ups, CaptureActive: ww.p.Window().input.pressed != nil, Hovered: ww.btn.hovered}
		},
		func(m *wvsModel, win int, r pressRes) error {
			m.applyFrame(win, wvsFlush)
			wm := &m.win[win]
			if r.CaptureActive {
				return errors.New("pointer capture survived the release")
			}
			wm.pressed = false
			wm.hovered = r.Hovered
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return shown(m, win) && m.win[win].pressed },
			Format: func(win int) string { return fmt.Sprintf("ReleaseButton(win%d)", win) },
		},
	)

	type escRes struct {
		BgDelta, ShortcutDelta int
		Popover, Modal         bool
	}
	escape := stateful.StaticRule("PressEscape", 3, wvsWinGen,
		func(s *wvsSUT, win int) escRes {
			ww := s.wins[win]
			bg, sc := ww.bgEscapes, ww.shortcutHit
			ww.p.Key("escape")
			s.step(win, wvsFlush)
			return escRes{
				BgDelta:       ww.bgEscapes - bg,
				ShortcutDelta: ww.shortcutHit - sc,
				Popover:       reactive.Peek(ww.popover),
				Modal:         reactive.Peek(ww.modal),
			}
		},
		func(m *wvsModel, win int, r escRes) error {
			wm := &m.win[win]
			// Escape routes through the handlers the LAST frame painted, topmost
			// first: the FocusTrap modal, else the overlay popover, else the
			// background panel's non-overlay OnEscape.
			wantBg := 0
			switch {
			case wm.pubModal:
				wm.modal = false
				m.trapEscaped = true
			case wm.pubPopover:
				wm.popover = false
			default:
				wantBg = 1
			}
			if r.Modal != wm.modal || r.Popover != wm.popover || r.BgDelta != wantBg || r.ShortcutDelta != 0 {
				return fmt.Errorf("Escape: modal=%v popover=%v bg=%d shortcuts=%d, want modal=%v popover=%v bg=%d shortcuts=0",
					r.Modal, r.Popover, r.BgDelta, r.ShortcutDelta, wm.modal, wm.popover, wantBg)
			}
			// Input dispatches before the frame paints, so this frame already
			// publishes the closed overlay.
			m.applyFrame(win, wvsFlush)
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre:    func(m wvsModel, win int) bool { return routed(m, win) && !m.win[win].pressed },
			Format: func(win int) string { return fmt.Sprintf("PressEscape(win%d)", win) },
		},
	)

	// ReparentRace drags the tab the other window shows into win, then lets
	// the windows present out of order: the old window's frame (releasing the
	// lease, queuing a guarded hide) is presented only AFTER win has
	// reparented and shown the view. The late hide must not hide it.
	race := stateful.StaticRule("ReparentRace", 2, wvsWinGen,
		func(s *wvsSUT, win int) struct{} {
			from := 1 - win
			s.mountSlot(win, reactive.Peek(s.wins[from].slot))
			s.step(from, wvsDefer)
			s.step(win, wvsFlush)
			s.wins[from].p.FlushWebPresents()
			return struct{}{}
		},
		func(m *wvsModel, win int, _ struct{}) error {
			from := 1 - win
			m.mountSlot(win, m.win[from].slot)
			m.applyFrame(from, wvsDefer)
			m.applyFrame(win, wvsFlush)
			m.flushed(from)
			return nil
		},
		stateful.RuleOpts[wvsModel, int]{
			Pre: func(m wvsModel, win int) bool {
				from := 1 - win
				c := m.win[from].slot
				return m.underlay && shown(m, win) && shown(m, from) && c >= 0 && m.owner[c] == from
			},
			Format: func(win int) string { return fmt.Sprintf("ReparentRace(win%d → win%d)", 1-win, win) },
		},
	)

	return []stateful.ActionSpec[*wvsSUT, wvsModel]{
		mount, unmount, togglePopover, toggleModal, hide, show, race,
		stepRule("StepWindow", 6, wvsFlush),
		stepRule("StepDeferred", 2, wvsDefer),
		stepRule("SimulateDroppedPresent", 2, wvsDrop),
		flush, move, press, release, escape,
	}
}

func wvsAfterStep(t *homun.T, _ *wvsSUT, m wvsModel) {
	// Thresholds sit near half the rates HOMUN_CHECKS=3000 measures.
	t.Cover("reparented_between_windows", 5, m.reparents > 0)
	t.Cover("occluded_partial_hole", 10, m.partialHole)
	t.Cover("hover_cleared_on_hole_entry", 3, m.hoverCleared)
	t.Cover("hide_show_restores_opaque", 1, m.opaqueBack)
	t.Cover("focus_trap_escape_toggled", 2, m.trapEscaped)
	t.Classify("texture_mode", !m.underlay)
	t.Target(float64(m.activeOccluders()*3 + m.reparents*2))
}

// wvsProperty draws a render mode, runs the stateful sequence and, once it
// passes, settles both windows (flush, frame, flush) and re-checks every
// invariant at quiescence.
func wvsProperty(t *homun.T) {
	mode := webview.RenderUnderlay
	if t.Draw("texture_mode", gen.IntRange(0, 3)) == 3 {
		mode = webview.RenderTexture
	}
	var (
		sut  *wvsSUT
		last wvsModel
	)
	cfg := stateful.Config[*wvsSUT, wvsModel]{
		MaxSteps: 30,
		NewSUT: func() *wvsSUT {
			sut = newWVSSUT(mode)
			return sut
		},
		CloseSUT:       func(s *wvsSUT) { s.close() },
		NewModel:       func() wvsModel { return newWVSModel(mode == webview.RenderUnderlay) },
		Actions:        wvsRules(),
		CheckInvariant: wvsInvariant,
		AfterStep: func(t *homun.T, s *wvsSUT, m wvsModel) {
			last = m
			wvsAfterStep(t, s, m)
		},
	}
	stateful.Property(cfg)(t)

	// Final snapshot at quiescence: every queued hook presented and every
	// shown window re-run, so no hide or pass-through may still be pending.
	m := last
	for wi := range sut.wins {
		sut.wins[wi].p.FlushWebPresents()
		m.flushed(wi)
	}
	for wi := range sut.wins {
		if m.win[wi].shown {
			sut.step(wi, wvsFlush)
			m.applyFrame(wi, wvsFlush)
		}
	}
	if err := wvsInvariant(sut, m); err != nil {
		t.Fatalf("final snapshot after settling: %v", err)
	}
}

func TestWebViewLifecycleOcclusionStatefulHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		wvsProperty(t)
	}, homun.WithPropID("webview_occlusion_reparent_stateful"), homun.WithChecks(150))
}

func FuzzWebViewLifecycleOcclusionStatefulHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		wvsProperty(t)
	}, homun.WithPropID("webview_occlusion_reparent_stateful"))
}

// TestWebViewDroppedHidePresentIsReappliedNextFrame pins the gap
// wvsDroppedHideResyncFixed describes: a window unmounts its WebView, the
// frame's present (carrying the native hide) is dropped, and the next
// presented frame must still hide the now unleased native view.
func TestWebViewDroppedHidePresentIsReappliedNextFrame(t *testing.T) {
	if !wvsDroppedHideResyncFixed {
		t.Skip("known gap in reconcileWebViews (webview_host.go): a dropped hide is never re-issued; see wvsDroppedHideResyncFixed")
	}
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "dropped-hide"})
	defer ctrl.Close()

	show := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(20, 20), Sz(200, 150)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.SetDeferredWebPresents(true)

	p.Step(0)
	p.FlushWebPresents()
	if _, vis, _, _, _ := drv.Views[0].State(); !vis {
		t.Fatal("expected view visible after first presented frame")
	}

	RunAction(SetTo(show, false))
	p.Step(16 * time.Millisecond)
	p.DropWebPresents() // the hide rode this present and is lost

	p.Step(16 * time.Millisecond)
	p.FlushWebPresents()
	if _, vis, _, _, _ := drv.Views[0].State(); vis {
		t.Fatal("unmounted, unleased native view still visible after the next presented frame")
	}
	if ctrl.Closed() {
		t.Fatal("unmount must not close the controller")
	}
}

// TestWebViewPresentQueuedBeforeHideCannotResurrectPassThrough pins the gap
// wvsLatePresentAfterHideFixed describes.
func TestWebViewPresentQueuedBeforeHideCannotResurrectPassThrough(t *testing.T) {
	if !wvsLatePresentAfterHideFixed {
		t.Skip("known gap in webHost.detachAll / reconcileWebViews (webview_host.go): a pre-Hide present hook re-applies stale pass-through; see wvsLatePresentAfterHideFixed")
	}
	drv := webview.NewMockDriver(webview.RenderUnderlay)
	ctrl := NewWebViewController(WebViewConfig{StoreID: "late-present-hide"})
	defer ctrl.Close()

	show := State(true)
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			if reactive.Get(show) {
				c.Paint(&fixedBoxWidget{rect: Rct(Pt(20, 20), Sz(200, 150)), child: WebView(ctrl)}, r)
			}
		})
	}, Sz(300, 200))
	defer p.Close()
	p.SetWebViewDriver(drv)
	p.SetDeferredWebPresents(true)

	p.Step(0) // its present hook (pass-through = slot) stays queued

	w := p.Window()
	w.Hide()
	if len(w.natives.lastPassThrough) != 0 {
		t.Fatalf("Hide left host pass-through %v", w.natives.lastPassThrough)
	}
	// A live window's Hide clears the native rects synchronously
	// (native.SetPassThroughRects(nw, nil)); the probe has no native window.
	p.webPassThrough = nil

	// The pre-Hide present lands late (while hidden, or with the first
	// present after Show); generation guarding must keep it from resurrecting
	// stale pass-through rects.
	p.FlushWebPresents()
	if got := p.WebViewPassThrough(); len(got) != 0 {
		t.Fatalf("late pre-Hide present resurrected pass-through %v while hidden", got)
	}

	RunAction(SetTo(show, false))
	w.Show()
	p.Step(16 * time.Millisecond)
	p.FlushWebPresents()

	if got := p.WebViewPassThrough(); len(got) != 0 {
		t.Fatalf("pass-through %v survives with no WebView mounted after Hide/Show", got)
	}
}

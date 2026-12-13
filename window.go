package ggui

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggui/inspect"
	"github.com/ironpark/ggui/internal/framestats"
	"github.com/ironpark/ggui/internal/placement"
	"github.com/ironpark/ggui/internal/platform/a11ybridge"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/internal/xutil"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggui/wdfx"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
	"github.com/ironpark/keychain"
)

// Window is one native window and the widget tree it shows. Each frame it
// routes input to the regions painted last frame, settles reactive
// bindings and layout, runs user effects, then paints and collects the
// next frame's regions. Its root setup runs once, when it opens.
//
// Every window of an App shares the one UI thread and the process's
// reactive runtime, so a signal written in one window updates every window
// that reads it. New opens the first window; App.OpenWindow opens more.
type Window struct {
	frameErr error
	frameLoop
	app *App
	cfg Config

	touch  touchInput
	cursor CursorShape

	window        atomic.Pointer[ggwd.Window] // the native window, once open; read by Post from any goroutine
	pending       frameInput                  // input gathered from events since the last frame
	legacyIME     legacyIMEOrder              // see legacyIMEOrder
	pos           Point                       // the last known pointer position, in logical pixels
	wakeTimer     *time.Timer
	pacedStep     atomic.Int64           // last frame's shortest Paced period (ns), 0 when none/hidden
	statsID       uint64                 // unique ID for framestats per-window idle tracking
	keyboard      ggwd.Keyboard          // keys held, for Mods
	touches       map[ggwd.TouchID]Point // touches in progress, in logical pixels
	ax            a11ybridge.Bridge
	semWanted     atomic.Bool  // a caller of Semantics reads the tree
	performs      atomic.Int32 // PerformAction calls not yet carried out, which need a tree
	dragOver      bool
	closeAsked    bool // a close the OnCloseRequest handlers have yet to answer
	dragAt        Point
	seenGen       uint64            // layoutGen as endFrame or catchUp last left it
	menuShortcuts []*ShortcutHandle // the app menus' chords, where the menu bar does not run them

	inspect      bool
	inspectChord Chord          // parsed from cfg.Inspector; Key is zero for none
	panel        InspectorPanel // the registered inspector, once wanted
	sinks        []func(*inspect.Frame)

	// backbuf is what the window paints into while a BackdropBlur needs to
	// read the frame, copied to the screen at the end; backdropTTL counts
	// down the frames it is kept after the last blur.
	backbuf     *ggfx.Image
	backdropTTL int

	// A frame only time asks for is painted in part, over the last frame
	// where it is kept (see damage.go): motion is the regions it paints,
	// motionWhy whether the last frame allows it, and motionGen and
	// motionSize the state and the size it was painted at. dirty is set by
	// all else that asks for a frame, which then paints whole.
	motion []Rect
	// moved is motion as the widgets that moved drew, before merging, and
	// movedBy the Paint of each, for a report.
	moved     []Rect
	movedBy   []uintptr
	motionGen uint64
	// freeSeen and fontSeen are reactive.FreeGen and fontGen as the last
	// frame left them: a frame a scroll contains has neither move.
	freeSeen, fontSeen uint64
	motionSize         image.Point
	motionWhy          string // why the next frame may not be painted in part, or "ok"
	// motionLost says the last frame moved with time where no region
	// says, as a dialog that takes no room does: the next is painted
	// whole, never skipped.
	motionLost bool
	drawing    windowDraw        // the whole frame being drawn
	damagePx   []image.Rectangle // what a frame hands setDamage
	drew       FramePaint        // how the last frame was painted, for a WindowProbe
	drewNow    bool              // the frame running painted, as drew says

	// Motion the OS compositor runs over this window's surface, the layers
	// last given it, and the offloads currently occluded by overlays
	// (falling back to GPU).
	frameSetOffload offloadSink // the surface's SetMotionLayers for the frame currently running
	activeOffloads  []offloadGroup
	offloadLayers   []host.MotionLayer // activeOffloads' layers, as last given the surface
	hadOffloads     bool
	coveredLoops    map[uint64]bool
	dirty           atomic.Uint32
	repaintMu       sync.Mutex
	repaints        []Rect         // asked for by RepaintRect since the last frame
	repaintsBy      []uintptr      // who asked for them, each once, for a frame they made whole
	shown           []shownOverlay // the overlays the last whole frame painted, which one painted in part keeps
	askedBy         []uintptr      // who asked for the regions the frame running paints

	// pointerAsked is that the pointer moved over widgets that read it,
	// whose regions are among those asked for.
	pointerAsked bool

	// remember is where the window keeps its placement when it closes, for
	// Config.Remember; nil when it keeps none. remembered is the placement
	// its events have left (see window_placement.go).
	remember   *placementStore
	remembered placement.Record
	asked      placement.Request // what the Config asked for, before a placement was applied

	focused  *StateValue[bool]
	viewport *StateValue[Size]
	state    *StateValue[WindowState]
}

// newWindow makes a window for app that is not open yet.
func newWindow(app *App, rt *reactive.Runtime, cfg Config, build Builder) *Window {
	w := &Window{app: app, cfg: cfg.withDefaults(), statsID: framestats.NextWindowID()}
	w.legacyIME.key = -1
	w.init(w, rt, build)
	w.wake = func() {
		// Posted work is painted by what it changes: a signal or the
		// layout keeps the next frame from being painted in part, and a
		// change outside them asks Repaint. Waking alone marks nothing.
		w.wakeFrame()
		// The window may draw no frame, hidden or covered as it may be;
		// the app runs the work anyway.
		if app != nil {
			app.wakeUp()
		}
	}
	w.dialogs = w.nativeDialogs()
	w.clipboard = platform.NativeClipboard()
	w.focused = State(!cfg.Unfocused && !cfg.Hidden)
	w.frameLoop.idlePolicy = cfg.IdleMotion
	w.frameLoop.winFocused = !cfg.Unfocused && !cfg.Hidden
	w.frameLoop.winFocusedInit = true
	w.viewport = State(Sz(float64(w.cfg.Width), float64(w.cfg.Height)))
	w.state = State(WindowNormal)
	if cfg.Maximized {
		w.state.Set(WindowMaximized)
	}
	if cfg.Inspector != "" {
		// A chord rather than a KeyboardKey, whose zero value is KeyA and
		// would have made "Inspector: ggui.KeyA" mean none.
		w.inspectChord = MustChord(cfg.Inspector)
	}
	return w
}

// open builds the tree and creates the native window. It runs on the UI
// thread while the engine runs, from inside an event.
func (w *Window) open() error {
	if w.app != nil {
		w.app.startSetup()
	}
	w.start()
	w.ax.Start(w.PerformAction, w.cfg.Accessibility)
	placements := w.restorePlacement(Screens())
	o := w.cfg.options()
	if !windowPositionSupported() {
		o.Position = nil
	}
	// Placed on its display before it is first shown, so it never shows on
	// another first.
	o.Monitor = monitorByID(w.cfg.Screen)
	nw, err := ggwd.NewWindow(o)
	if err != nil {
		w.release()
		return err
	}
	w.window.Store(nw)
	// Kept from here, so a window that never opened leaves what was saved.
	w.trackPlacement(placements, w.Screen())
	// The platform's input method reports what it does ahead of the key
	// that made it, and marks the keys it consumes: the frame's events then
	// run in the order they happened (see inputState.dispatch).
	nw.SetTextInputOrdered(true)
	nw.SetTextInputEnabled(false)
	w.input.ime.attach(nw)
	if len(w.cfg.Icon) > 0 {
		nw.SetIcon(w.cfg.Icon)
	}
	w.ax.SetWindow(nw)
	// Hide, Maximize and Restore before the window opened changed the
	// Config it opened with, not the signals newWindow set; the platform
	// reports no change from the state it opened in, so set them here.
	// Posted, they run before what the window's events post.
	focused := !w.cfg.Unfocused && !w.cfg.Hidden
	state := WindowNormal
	if w.cfg.Maximized {
		state = WindowMaximized
	}
	w.post(func() {
		w.focused.Set(focused)
		w.state.Set(state)
	})
	runWindowHooks(&windowOpenedHooks, w)
	return nil
}

// Setup registers fn to run under the window's root owner before the first
// build, so derived values and watchers have an owner and are disposed by
// Close. Call it before the window opens.
func (w *Window) Setup(fn func()) *Window {
	w.setup = append(w.setup, fn)
	return w
}

// Close closes the window and disposes its root owner, and with it every
// effect, memo and component the window created. It does not ask the
// OnCloseRequest handlers. Closing an App's last window ends App.Run.
// Call it from the UI thread; from a goroutine, Post it. Closing twice is
// harmless.
func (w *Window) Close() {
	if w.closed {
		return
	}
	w.release()
	if nw := w.window.Load(); nw != nil && w.app != nil && w.app.running {
		nw.Close()
	}
}

// release frees what the window holds without closing the native one. It
// is where every way a window closes passes while the native window is
// still there to ask where it stands, so the placement is kept here.
func (w *Window) release() {
	runWindowHooks(&windowReleasingHooks, w)
	w.savePlacement()
	if w.panel != nil {
		w.panel.Release()
	}
	w.input.ime.close()
	if w.wakeTimer != nil {
		w.wakeTimer.Stop()
	}
	w.pacedStep.Store(0)
	framestats.DropWindow(w.statsID)
	w.ax.Close()
	w.close()
	w.freeBackbuf()
}

// Closed reports whether the window has closed. It may be called from any
// goroutine.
func (w *Window) Closed() bool {
	w.postMu.Lock()
	defer w.postMu.Unlock()
	return w.closed
}

// App returns the app the window belongs to.
func (w *Window) App() *App { return w.app }

// handle routes one of the window's events. Input is gathered until the
// next frame, which it requests; a FrameEvent runs the frame.
func (w *Window) handle(ev ggwd.Event) error {
	switch ev := ev.(type) {
	case ggwd.FrameEvent:
		return w.runFrameEvent(ev)
	case ggwd.KeyEvent:
		w.onKeyEvent(ev)
	case ggwd.CompositionEvent:
		w.addIMEEvent(frameEvent{kind: frameEventComposition, text: ev.Text, start: ev.Start, end: ev.End,
			done: ev.Done, replacement: ev.Replacement, replacedText: ev.ReplacedText, seq: ev.Seq, mods: w.keyboard.Mods()}, false)
		w.markDirty(dirtyEvent)
	case ggwd.TextEvent:
		w.pending.text += ev.Text
		w.addIMEEvent(frameEvent{kind: frameEventText, text: ev.Text, replacement: ev.Replacement,
			replacedText: ev.ReplacedText, seq: ev.Seq, mods: w.keyboard.Mods()}, ev.Passthrough)
		w.markDirty(dirtyEvent)
	case ggwd.MouseMoveEvent:
		w.onMouseMoveEvent(ev)
	case ggwd.MouseButtonEvent:
		w.onMouseButtonEvent(ev)
	case ggwd.ScrollEvent:
		w.onScrollEvent(ev)
	case ggwd.TouchEvent:
		w.onTouchEvent(ev)
	case ggwd.DragEvent:
		w.onDragEvent(ev)
	case ggwd.DropEvent:
		w.pending.drop = append(w.pending.drop, droppedFiles(ev.Files)...)
		w.markDirty(dirtyEvent)
	case ggwd.CloseEvent, ggwd.FocusEvent, ggwd.WindowStateEvent, ggwd.MoveEvent, ggwd.ResizeEvent:
		w.onWindowEvent(ev)
	}
	return nil
}

// onKeyEvent notes a key going down or up for the next frame, and turns
// the inspector on or off at its chord.
func (w *Window) onKeyEvent(ev ggwd.KeyEvent) {
	w.keyboard.SyncMods(ev.Modifiers)
	w.keyboard.Set(ev.Key, ev.Pressed)
	if !ev.Pressed {
		w.legacyIME.key = -1
		w.pending.addKeyRelease(ev.Key, w.keyboard.Mods(), ev.IMEInputSource)
		w.markDirty(dirtyEvent)
		return
	}
	// The modifiers of this press, from the held keys and from the event
	// itself, which sees a modifier the OS never reported as a key. The
	// frame's summary takes the union, so a chord is not lost when its
	// modifier was released before the frame ran; the press keeps its own.
	m := w.keyboard.Mods().Or(ev.Modifiers)
	w.pending.mods = w.pending.mods.Or(m)
	if w.cfg.Inspector != "" && (KeyEvent{Kind: KeyPress, Key: ev.Key, Mods: m}).Is(w.inspectChord) {
		// The inspector's chord is the inspector's: the focused
		// widget sees neither the press nor its repeats.
		w.legacyIME.key = -1
		if !ev.Repeat {
			w.Inspector(!w.inspect)
		}
	} else {
		w.pending.addKeyPress(ev.Key, m, ev.ConsumedByIME || w.legacyIME.consumes(m), ev.IMEInputSource)
		w.legacyIME.key = len(w.pending.events) - 1
	}
	w.markDirty(dirtyEvent)
}

// legacyIMEOrder puts the events of a platform that does not order its
// input method's events back in order: a remote viewer older than the
// protocol that carries the order, which reports them unstamped (Seq 0),
// after the key press that made them rather than before it, and marks no
// key consumed. ggwd delivers such an event right after the press that
// made it, so it is moved ahead of that press, and the press is marked
// consumed unless the text was committed with the key passed on
// (TextEvent.Passthrough), as the Korean input method commits on Enter.
type legacyIMEOrder struct {
	key       int  // the index in the frame's events of the press IME events may belong to, or -1
	unordered bool // the last IME event came unstamped
	composing bool // the last IME event left a composition showing
}

// consumes reports whether a key pressed with m on an unordered platform
// goes to the input method composing: every key but a Ctrl or Meta chord.
func (o *legacyIMEOrder) consumes(m Mods) bool {
	return o.unordered && o.composing && !m.Ctrl && !m.Meta
}

// addIMEEvent records a composition or committed text for the next frame,
// putting it back in order on an unordered platform; see legacyIMEOrder.
func (w *Window) addIMEEvent(e frameEvent, passthrough bool) {
	o := &w.legacyIME
	// Only reorder unstamped (Seq == 0) events when native text input is active
	// (or for composition / passthrough events), so plain SetCharCallback text
	// when textEnabled == false (non-editor typeahead) and js keep KeyPress ->
	// Text order with consumedByIME == false.
	nativeActive := w.input.ime.enabled() || e.kind == frameEventComposition || passthrough
	o.unordered = e.seq == 0 && nativeActive
	wasComposing := o.composing
	o.composing = e.kind == frameEventComposition && !e.done && e.text != ""
	events := w.pending.events
	if !o.unordered || o.key < 0 || o.key >= len(events) || events[o.key].kind != frameEventKeyPress {
		o.key = -1
		w.pending.events = append(events, e)
		return
	}
	key := &events[o.key]
	if !passthrough {
		if key.mods.Ctrl || key.mods.Meta || (!wasComposing && nonTextLegacyKey(key.key)) {
			o.key = -1
			w.pending.events = append(events, e)
			return
		}
	}
	switch {
	case e.kind == frameEventText && passthrough:
		key.consumedByIME = false
	case e.kind == frameEventText, !e.done, wasComposing:
		key.consumedByIME = true
	}
	w.pending.events = slices.Insert(events, o.key, e)
	o.key++
}

// nonTextLegacyKey reports whether k, pressed without an active composition on
// an unordered (pre-v8 remote) viewer, does not produce a non-passthrough IME
// event on its own.
func nonTextLegacyKey(k KeyboardKey) bool {
	switch k {
	case KeyBackspace, KeyDelete, KeyEnter, KeyNumpadEnter, KeyTab, KeyEscape,
		KeyArrowUp, KeyArrowDown, KeyArrowLeft, KeyArrowRight,
		KeyHome, KeyEnd, KeyPageUp, KeyPageDown,
		KeyShiftLeft, KeyShiftRight, KeyControlLeft, KeyControlRight,
		KeyAltLeft, KeyAltRight, KeyMetaLeft, KeyMetaRight:
		return true
	}
	return false
}

// onMouseMoveEvent notes where the pointer is and asks for the frame that
// shows what it reaches.
func (w *Window) onMouseMoveEvent(ev ggwd.MouseMoveEvent) {
	w.pos = Pt(ev.X, ev.Y)
	if f := w.canvas.fs(); f.pointerRead && f.pointerLost {
		w.markDirty(dirtyEvent)
	} else {
		// What the move reaches is painted again, as hovering it
		// enters or leaves a region (see deliver), and so are the
		// widgets that read where the pointer is (see frameOn).
		w.wakeFrame()
	}
}

// onMouseButtonEvent notes a button going down or up for the next frame.
func (w *Window) onMouseButtonEvent(ev ggwd.MouseButtonEvent) {
	w.legacyIME.key = -1
	w.pos = Pt(ev.X, ev.Y)
	// A modifier pressed while another window had the focus reached
	// no KeyEvent here; the click still sees it.
	w.keyboard.SyncMods(ev.Modifiers)
	w.pending.mods = w.pending.mods.Or(ev.Modifiers)
	w.pending.addButton(ev.Button, ev.Pressed, w.pos, ev.Modifiers)
	w.markDirty(dirtyEvent)
}

// onScrollEvent adds a wheel's or a trackpad's scroll to what the next
// frame scrolls by.
func (w *Window) onScrollEvent(ev ggwd.ScrollEvent) {
	w.keyboard.SyncMods(ev.Modifiers)
	w.pending.mods = w.pending.mods.Or(ev.Modifiers)
	if ev.Precise {
		// A trackpad's points, as the logical pixels they move.
		w.pending.wheelPx = w.pending.wheelPx.Add(Pt(ev.X*ggwd.PreciseLine, ev.Y*ggwd.PreciseLine))
	} else {
		// A wheel's notches, and how far the platform scrolls for them.
		w.pending.wheel = w.pending.wheel.Add(Pt(ev.X, ev.Y))
		w.pending.wheelBy = w.pending.wheelBy.Add(Pt(ev.X*ev.Line, ev.Y*ev.Line))
	}
	w.pending.phase = laterPhase(w.pending.phase, ev.Phase)
	// The wheel is a pointer event: what it reaches is painted again
	// (see deliver), and what it scrolls through a signal or a layout
	// marks the frame whole by itself.
	w.wakeFrame()
}

// onTouchEvent keeps where each finger down is, and forgets one lifted.
func (w *Window) onTouchEvent(ev ggwd.TouchEvent) {
	if w.touches == nil {
		w.touches = map[ggwd.TouchID]Point{}
	}
	if ev.Phase == ggwd.TouchPhaseEnded {
		delete(w.touches, ev.ID)
	} else {
		w.touches[ev.ID] = Pt(ev.X, ev.Y)
	}
	w.markDirty(dirtyEvent)
}

// onDragEvent follows files dragged from the desktop over the window.
func (w *Window) onDragEvent(ev ggwd.DragEvent) {
	switch ev.Phase {
	case ggwd.DragEntered, ggwd.DragMoved:
		w.dragOver, w.dragAt = true, Pt(ev.X, ev.Y)
	case ggwd.DragExited, ggwd.DragEnded:
		w.dragOver = false
	}
	w.markDirty(dirtyEvent)
}

// onWindowEvent follows what happens to the native window itself: a
// request to close it, its focus, its state and its placement.
func (w *Window) onWindowEvent(ev ggwd.Event) {
	switch ev := ev.(type) {
	case ggwd.CloseEvent:
		if len(w.closeRequests) > 0 {
			// The handlers decide in a frame, where they may put up a
			// question; the window stays until they agree or Close is called.
			ev.KeepOpen()
			if w.closeAsked {
				// A second click before they ran asks them nothing more.
				break
			}
			w.closeAsked = true
			w.post(func() {
				w.closeAsked = false
				if w.closeAllowed() {
					w.Close()
				}
			})
			break
		}
		// The window closes after this event. Dispose the tree and detach
		// the native hooks first, while the window still exists.
		w.release()
	case ggwd.FocusEvent:
		w.legacyIME.key = -1
		if !ev.Focused {
			// Releases are not reported while another window has the focus.
			w.keyboard.Reset()
		}
		if w.frameLoop.setWindowFocus(ev.Focused, w.world().frame.raw()) {
			w.markDirty(dirtyEvent)
		}
		w.post(func() { w.focused.Set(ev.Focused) })
	case ggwd.WindowStateEvent:
		w.notePlacement()
		prev := Untrack(w.state.Get)
		next := windowState(ev.State)
		if next == WindowMinimized {
			w.pacedStep.Store(0)
			w.stopWakeTimer()
		} else if prev == WindowMinimized {
			w.markDirty(dirtyEvent)
		}
		w.post(func() { w.state.Set(next) })
	case ggwd.MoveEvent, ggwd.ResizeEvent:
		// Taken as the window stands when the event is handled, not as the
		// event says: a frame is kept only while the window is normal, which
		// only the window can say for the same moment.
		w.notePlacement()
	}
}

// markDirty notes that something asked for the window to be painted whole,
// by why (see damage.go).
func (w *Window) markDirty(reason dirtyReason) {
	w.dirty.Or(uint32(reason))
	w.wakeFrame()
}

// requestFrame asks the window for a frame. It is safe from any goroutine
// and before the window exists, when the first frame comes on its own.
func (w *Window) requestFrame() {
	w.markDirty(dirtyOther)
}

// Repaint asks for the whole window to be painted in the next frame, for
// a change that no signal and no layout records, such as fields that work
// posted with Post wrote: posted work alone repaints only what its signals
// and layout changes reach. Safe to call from any goroutine.
func (w *Window) Repaint() {
	noteCaller(dirtyRepaint)
	w.markDirty(dirtyRepaint)
}

// wakeFrame asks for a frame for the time a widget asked to be painted
// again at, which nothing else changes: it may be painted in part.
func (w *Window) wakeFrame() {
	if nw := w.window.Load(); nw != nil {
		nw.RequestFrame()
	}
}

// Semantics returns the accessibility tree as the last frame left it. The
// tree is finished and frozen, so it may be read from any goroutine and
// held for as long as it is useful; a changed frame publishes another rather
// than changing this one. Unchanged descriptions reuse the snapshot. A platform
// accessibility bridge answers queries from it, since the live frame belongs
// to the UI goroutine.
//
// A window builds the tree only while something reads it: an assistive
// technology, the inspector, a caller of Semantics, or a PerformAction waiting to
// be carried out. The first call to Semantics turns it on for good and asks
// for a frame; until that frame, the tree returned is the last one built,
// which is empty before any was.
func (w *Window) Semantics() *SemTree {
	w.wantSemantics()
	return w.semantics()
}

// wantSemantics makes every frame from the next on build the tree.
func (w *Window) wantSemantics() {
	if !w.semWanted.Swap(true) {
		w.markDirty(dirtyOther)
		if w.wake != nil {
			w.wake()
		}
	}
}

// SetDialogs replaces the file and message dialogs, for a host that draws
// its own. A nil p restores the platform's.
func (w *Window) SetDialogs(p platform.Dialogs) *Window {
	if p == nil {
		p = w.nativeDialogs()
	}
	w.dialogs = p
	return w
}

// SetClipboard replaces the clipboard text fields cut, copy and paste
// with. A nil c restores the platform's.
func (w *Window) SetClipboard(c platform.Clipboard) *Window {
	if c == nil {
		c = platform.NativeClipboard()
	}
	w.clipboard = c
	return w
}

// Keychain returns the window's credential store: any per-window override
// set by Window.SetKeychain (or the probe's *keychain.Memory on a
// WindowProbe), otherwise the owning App's store (from App.SetKeychain or
// the operating system's keychain).
func (w *Window) Keychain() keychain.Store {
	if k := w.keychain.load(); k != nil {
		return k
	}
	if w.app != nil {
		return w.app.appKeychain()
	}
	return systemKeychain
}

// SetKeychain replaces this window's credential store. Passing nil clears
// the override (inheriting the owning App's store, or restoring a fresh
// *keychain.Memory on a headless WindowProbe).
func (w *Window) SetKeychain(k keychain.Store) *Window {
	if k == nil && w.isHeadless {
		k = keychain.NewMemory()
	}
	w.keychain.store(k)
	return w
}

// Inspector turns the widget inspector on or off: an overlay that outlines
// the selected widget painted through Canvas.Paint and names the one under the
// cursor with its size and position. Config.Inspector binds it to a key.
// On, it takes the window's one overlay slot, replacing whatever SetOverlay
// installed; off, it leaves the slot empty.
//
// The panel is the one registered with RegisterInspector, which importing
// ggui/inspect/panel does, and that package ships only in builds tagged
// ggui_inspector. Without the import or the tag this call is a no-op, so a
// release binary carries none of it.
func (w *Window) Inspector(on bool) {
	panel := w.inspectorPanel()
	w.inspect = on && panel != nil
	if w.inspect {
		w.overlay = panel
		return
	}
	if panel != nil {
		panel.Reset()
		if w.overlay == panel {
			w.overlay = nil
		}
	}
}

// SetInspector docks the inspector's panel and chooses whether it outlines
// every widget; the panel's own toolbar changes the same settings.
func (w *Window) SetInspector(o InspectorOptions) {
	if panel := w.inspectorPanel(); panel != nil {
		panel.Apply(o)
	}
}

// runFrameEvent runs one frame: the OnFrame handlers and posted work, then
// the input gathered since the last frame, then the reactive settle, layout
// and paint. It asks for the next frame while something is still moving.
func (w *Window) runFrameEvent(ev ggwd.FrameEvent) error {
	if w.frameErr != nil {
		return w.frameErr
	}
	if w.closed {
		return nil
	}
	start := time.Now()
	w.drewNow = false
	defer func() {
		if w.drewNow {
			framestats.FramePainted(paintKinds[w.drew], time.Since(start))
		} else {
			framestats.Frame(time.Since(start))
		}
	}()
	cursor := w.cursor
	view, _ := wdfx.Frame(ev)
	next, wake, err := w.frameOn(view.Screen, ev.Scale, view.Kept, view.SetDamage, offloadSink{set: view.SetMotion, caps: view.Motion})
	if err != nil {
		return err
	}
	if w.closed {
		return nil
	}
	w.syncTextInput()
	// The regions just painted decide the cursor, so one a widget changed
	// over this frame's input shows now rather than at the next event.
	if w.cursor != cursor {
		ev.Window.SetCursorShape(w.cursor)
	}
	w.stopWakeTimer()
	if !w.Visible() || Untrack(w.state.Get) == WindowMinimized {
		// Hidden or minimized windows are not shown on screen: do not keep
		// firing animation timers or requesting frames until Show / restore.
		return nil
	}
	if next {
		ev.Window.RequestFrame()
	} else if !wake.IsZero() {
		// A caret or a delayed tooltip changes at a known time; sleep
		// until then rather than painting every frame.
		w.wakeTimer = time.AfterFunc(max(wake.Sub(FrameTime()), 0), w.wakeFrame)
	}
	return nil
}

func (w *Window) stopWakeTimer() {
	if w.wakeTimer != nil {
		w.wakeTimer.Stop()
		w.wakeTimer = nil
	}
}

// syncTextInput keeps native text input aligned with what this frame left
// on screen: turning it off when nothing valid holds focus in the active
// focus scope (for example when a focused input unmounts, becomes disabled,
// or is trapped behind a modal) or the focused widget's tick took no input
// method, as a button's has none, and otherwise updating the caret bounds,
// or hiding what the platform anchors at the caret while it is clipped or
// covered. A context the editor pushed that newer input may have overtaken
// is pushed again (see ime.Window.EndFrame).
func (w *Window) syncTextInput() {
	r := &w.input.ime
	defer r.platformEndFrame()
	if !r.takeDispatched() {
		return
	}
	if w.input.focused == nil {
		r.disable()
		return
	}
	cur := w.input.findKeyRegion(w.input.focused)
	if cur == nil {
		r.disable()
		return
	}
	if scope := w.input.activeScope(); scope != nil && !cur.inScope(scope) {
		r.disable()
		return
	}
	if !xutil.Same(cur.key, w.input.ticked) {
		prev := runningLoop()
		setRunning(&w.frameLoop)
		w.input.tick(cur)
		restoreRunning(prev, &w.frameLoop)
	}
	if !r.ownedBy(cur.key) {
		r.disable()
		return
	}
	if w.drew != FrameWhole && w.drew != FrameContained {
		return
	}
	f := w.canvas.fs()
	if f.caretReported {
		if f.caretOccluded || f.caretRect.Empty() {
			r.setCaret(image.Rectangle{}, true)
			return
		}
		rc := f.caretRect
		x0, y0 := int(rc.Origin.X), int(rc.Origin.Y)
		x1, y1 := max(x0+1, int(rc.Origin.X+rc.Size.W)), max(y0+1, int(rc.Origin.Y+rc.Size.H))
		r.setCaret(image.Rect(x0, y0, x1, y1), false)
		return
	}
	r.setCaret(image.Rectangle{}, cur.rect.Empty())
}

// paintTarget returns the image this frame paints into, and whether it
// holds the last frame: screen, as its driver keeps it, or the backbuffer
// while a BackdropBlur has wanted one recently, unless it was made for
// this frame.
func (w *Window) paintTarget(screen *ggfx.Image, kept bool) (*ggfx.Image, bool) {
	if w.backdropTTL == 0 {
		w.freeBackbuf()
		return screen, kept
	}
	bounds := screen.Bounds()
	if w.backbuf == nil || w.backbuf.Bounds().Size() != bounds.Size() {
		w.freeBackbuf()
		// Unmanaged for the reason a layer is: see newLayerImage.
		w.backbuf = ggfx.NewImageWithOptions(image.Rectangle{Max: bounds.Size()}, &ggfx.NewImageOptions{Unmanaged: true})
		framestats.Kept(framestats.Backbuffer, w.backbuf.Bounds())
		return w.backbuf, false
	}
	return w.backbuf, true
}

// backdropFrames is how many frames the backbuffer outlives the last
// BackdropBlur, so one that blinks in and out does not reallocate it.
const backdropFrames = 120

// presentBackdrop copies a backbuffer frame to the screen and decides
// whether the next frame needs one, which a screen its driver can sample
// never does: a BackdropBlur reads it in place.
func (w *Window) presentBackdrop(screen, target *ggfx.Image) {
	w.finishBackdrop(screen, target, false)
}

func (w *Window) finishBackdrop(screen, target *ggfx.Image, partial bool) {
	if target != screen {
		screen.DrawImage(target, &ggfx.DrawImageOptions{Blend: ggfx.BlendCopy})
	}
	if w.canvas.fs().backdrop && !screen.CanBeSource() {
		w.backdropTTL = backdropFrames
		if target == screen {
			// This frame skipped its blurs; draw the next one with them.
			w.requestFrame()
		}
	} else if !partial && w.backdropTTL > 0 {
		w.backdropTTL--
	}
	// Kept for no blur, it goes, after this copy.
	if w.backdropTTL == 0 {
		w.freeBackbuf()
	}
}

// freeBackbuf frees the backbuffer, if there is one.
func (w *Window) freeBackbuf() {
	if w.backbuf != nil {
		framestats.Freed(framestats.Backbuffer, w.backbuf.Bounds())
		w.backbuf.Deallocate()
		w.backbuf = nil
	}
}

// catchUp settles the window's effects and layout at its current size
// without painting, for a change another window made.
func (w *Window) catchUp() error {
	if w.closed || w.root == nil {
		return nil
	}
	// A layout shapes text as a frame does, and the shaping caches expire
	// by ticks: a window covered for hours, its rows laid out again as
	// their text changes, would otherwise keep every string it shaped.
	text.AdvanceTick()
	if err := w.settle(Untrack(w.viewport.Get)); err != nil {
		return err
	}
	w.seenGen = layoutGen()
	return nil
}

// endFrame closes a frame drawn with input f: it takes the layout the frame
// left as seen, so the next is not painted again for it, and reports, as
// wantsFrame does, whether the next frame must run without waiting for
// input. It is all of a frame's end that needs no native window; asking for
// that frame, or setting the timer that wakes the window instead, is left
// to the caller, which tests are without.
func (w *Window) endFrame(f frameInput) bool {
	w.seenGen = layoutGen()
	return w.wantsFrame(f)
}

// wantsFrame reports whether the next frame must run without waiting for
// input: an animation or a momentum scroll is moving, a widget read the
// clock while painting (a Motion, a caret blink), work is posted or runs
// every frame, a touch is down or files are being dragged over.
func (w *Window) wantsFrame(f frameInput) bool {
	wd := w.world()
	// A layout asked for since the tree was last laid out, by a widget as
	// it painted or by the layout itself (a disclosure easing open asks
	// there, through Motion.LayoutTo), is run in a frame of its own. Nothing else
	// records it: seenGen takes the request as seen, and the frame would be
	// skipped as one nothing changed for, leaving the widget where it stood
	// until the next input. The frame is painted whole unless every such
	// request was held within a scroll's viewport, which is then noted as
	// contained; see Invalidate.
	wants := frameWants{
		relayout: w.root != nil && layoutGen() != w.laidGen,
		anim:     wd.anims.active(),
		callback: len(w.frame) > 0,
		input:    f.drag || w.touch.active || w.touch.waiting || w.input.touchMotion.target != nil || len(w.input.deferred) > 0,
	}
	w.markWanted(wants, &wd.anims)
	switch {
	case wants.relayout:
		framestats.For(framestats.Layout)
	case wants.anim:
		framestats.For(framestats.Animation)
	case wd.frame.timeRead():
		// Only what read the time changes: the frame may be painted in
		// part. What else changes by then marks it dirty itself.
		framestats.For(framestats.Time)
	case wants.callback:
		framestats.For(framestats.Callback)
	case w.hasPosted() || (w.app != nil && w.app.hasAppPosted()):
		framestats.For(framestats.Posted)
	case wants.input:
		framestats.For(framestats.Input)
	default:
		return false
	}
	return true
}

// frameWants is what, besides time read and posted work, wants the next
// frame to run without waiting for input: a layout, an animation, work
// run every frame, a touch or a drag in progress.
type frameWants struct {
	relayout, anim, callback, input bool
}

// markWanted marks the window dirty for each of wants, a layout only when
// a request for it was not held within a scroll's viewport.
func (w *Window) markWanted(wants frameWants, anims *animator) {
	if wants.relayout && (freeGen() != w.laidFree || len(w.frameLoop.contained) == 0) {
		w.dirty.Or(uint32(dirtyLayout))
	}
	if wants.anim {
		w.dirty.Or(uint32(dirtyAnim))
		anims.noteDirtiers()
	}
	if wants.callback {
		w.dirty.Or(uint32(dirtyCallback))
	}
	if wants.input {
		w.dirty.Or(uint32(dirtyInput))
	}
}

// dispatchInput lets an existing app drag finish before the overlay can
// take the pointer. Otherwise a release over the inspector's panel would
// leave a slider or text selection captured indefinitely.
func (w *Window) dispatchInput(f frameInput) {
	w.deliver(f)
	if w.inspect && w.panel.Closed() {
		w.Inspector(false)
	}
}

// takeInput turns the events gathered since the last frame into this frame's
// input. Positions arrive in logical pixels already.
func (w *Window) takeInput() frameInput {
	f := w.pending
	w.pending = frameInput{}
	w.legacyIME.key = -1
	f.pos = w.pos
	// The union gathered from the frame's key presses, or the held keys
	// alone when there were none.
	f.mods = f.mods.Or(w.keyboard.Mods())
	ids := make([]ggwd.TouchID, 0, len(w.touches))
	for id := range w.touches {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	if w.touch.apply(&f, ids, func(id ggwd.TouchID) Point { return w.touches[id] }) {
		f.touchEdges()
	}
	f.drag, f.dragAt = w.dragOver, w.dragAt
	return f
}

// background is what the window clears to before painting.
func (w *Window) background() color.Color {
	if w.cfg.Background != nil {
		return w.cfg.Background
	}
	if w.cfg.Transparent {
		return color.Transparent
	}
	return rootEnv().Background()
}

// aim points the window's Canvas at dst, which is the screen or the
// backbuffer, or a part of it.
func (w *Window) aim(dst *ggfx.Image) {
	w.canvas.Image, w.canvas.window = dst, true
}

// The methods here change the native window. Called before the window
// opens, they change the Config it opens with instead, where there is a
// field for it; the rest wait for nothing and do nothing. Call them from
// the UI thread.

// Title returns the window's title.
func (w *Window) Title() string { return w.cfg.Title }

// SetTitle changes the window's title.
func (w *Window) SetTitle(title string) {
	w.cfg.Title = title
	w.native(func(nw *ggwd.Window) { nw.SetTitle(title) })
}

// Size returns the size of the window's content, in logical pixels.
func (w *Window) Size() Size {
	if nw := w.window.Load(); nw != nil {
		return Sz(nw.Size())
	}
	return Sz(float64(w.cfg.Width), float64(w.cfg.Height))
}

// roundWindowSize converts a logical window dimension to an integer DIP value,
// rounding positive fractional sizes instead of truncating them (so round-tripping
// fractional Viewport sizes at 125%/150% scale does not shrink by 1px) while
// keeping zero and negative sentinel values intact.
func roundWindowSize(v float64) int {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v <= 0 {
		return int(v)
	}
	return int(math.Round(v))
}

// SetSize resizes the window's content to size, in logical pixels.
func (w *Window) SetSize(size Size) {
	w.cfg.Width, w.cfg.Height = roundWindowSize(size.W), roundWindowSize(size.H)
	w.native(func(nw *ggwd.Window) { nw.SetSize(float64(w.cfg.Width), float64(w.cfg.Height)) })
}

// Position returns where the window is on its screen, in logical pixels
// from the screen's top-left corner: Screen().Position plus it is where
// the window is in the desktop.
func (w *Window) Position() Point {
	if nw := w.window.Load(); nw != nil {
		return Pt(nw.Position())
	}
	if w.cfg.Position != nil {
		return *w.cfg.Position
	}
	return Point{}
}

// SetPosition moves the window to p on its screen, in logical pixels.
func (w *Window) SetPosition(p Point) {
	w.cfg.Position = &p
	w.native(func(nw *ggwd.Window) { nw.SetPosition(p.X, p.Y) })
}

// SetSizeLimits bounds the size the user can resize the window's content
// to, in logical pixels. A zero width or height means no limit.
func (w *Window) SetSizeLimits(minSize, maxSize Size) {
	w.cfg.MinWidth, w.cfg.MinHeight = roundWindowSize(minSize.W), roundWindowSize(minSize.H)
	w.cfg.MaxWidth, w.cfg.MaxHeight = roundWindowSize(maxSize.W), roundWindowSize(maxSize.H)
	w.native(func(nw *ggwd.Window) {
		nw.SetSizeLimits(float64(w.cfg.MinWidth), float64(w.cfg.MinHeight), float64(w.cfg.MaxWidth), float64(w.cfg.MaxHeight))
	})
}

// SetResizable sets whether the user can resize the window.
func (w *Window) SetResizable(resizable bool) {
	w.cfg.Resizable = resizable
	w.native(func(nw *ggwd.Window) { nw.SetResizable(resizable) })
}

// SetFrameless shows or hides the window's title bar and border.
func (w *Window) SetFrameless(frameless bool) {
	w.cfg.Frameless = frameless
	w.native(func(nw *ggwd.Window) { nw.SetDecorated(!frameless) })
}

// SetAlwaysOnTop sets whether the window stays above ordinary windows.
func (w *Window) SetAlwaysOnTop(on bool) {
	w.cfg.AlwaysOnTop = on
	w.native(func(nw *ggwd.Window) { nw.SetFloating(on) })
}

// SetIcon sets the window's icon, in several sizes; see Config.Icon.
func (w *Window) SetIcon(icon []image.Image) {
	w.cfg.Icon = icon
	w.native(func(nw *ggwd.Window) { nw.SetIcon(icon) })
}

// StartDrag moves the window with the pointer while the press that is
// down lasts, as a press on the title bar would: what a header drawn in
// place of a hidden title bar does with a press on it (Config.TitlebarHidden).
// It returns at once. It does nothing but on macOS.
func (w *Window) StartDrag() { w.native((*ggwd.Window).StartDrag) }

// TitlebarDoubleClick does what a double-click on the title bar does as
// the system is set: on macOS, zoom the window, minimize it, or nothing.
func (w *Window) TitlebarDoubleClick() { w.native((*ggwd.Window).TitlebarDoubleClick) }

// Minimize minimizes the window.
func (w *Window) Minimize() { w.native((*ggwd.Window).Minimize) }

// Maximize maximizes the window.
func (w *Window) Maximize() {
	w.cfg.Maximized = true
	w.native((*ggwd.Window).Maximize)
}

// Restore brings the window back from being minimized or maximized.
func (w *Window) Restore() {
	w.cfg.Maximized = false
	w.native((*ggwd.Window).Restore)
}

// SetFullscreen puts the window into fullscreen or takes it out.
func (w *Window) SetFullscreen(on bool) {
	w.native(func(nw *ggwd.Window) { nw.SetFullscreen(on) })
}

// Show shows a hidden window.
func (w *Window) Show() {
	w.cfg.Hidden = false
	w.native((*ggwd.Window).Show)
	w.markDirty(dirtyEvent)
}

// Hide hides the window without closing it.
func (w *Window) Hide() {
	w.cfg.Hidden = true
	w.pacedStep.Store(0)
	w.stopWakeTimer()
	w.native((*ggwd.Window).Hide)
}

// alignPacedStep aligns this window's paced period onto the fastest active
// paced period among open, visible windows of the same App so multi-window
// apps do not generate beat wakes across windows.
func (w *Window) alignPacedStep(step time.Duration) time.Duration {
	if step <= 0 || w.app == nil {
		return step
	}
	base := step
	w.app.mu.Lock()
	for _, other := range w.app.windows {
		if other == w || other.closed {
			continue
		}
		if s := time.Duration(other.pacedStep.Load()); s > 0 && s < base {
			if other.Visible() && Untrack(other.state.Get) != WindowMinimized {
				base = s
			}
		}
	}
	w.app.mu.Unlock()
	return alignPacedStep(step, base)
}

// Visible reports whether the window is shown.
func (w *Window) Visible() bool {
	if nw := w.window.Load(); nw != nil {
		return nw.IsVisible()
	}
	return !w.cfg.Hidden
}

// Focus brings the window to the front and gives it the keyboard focus.
func (w *Window) Focus() { w.native((*ggwd.Window).Focus) }

// RequestAttention asks for the user's attention, such as by bouncing the
// dock icon or flashing the taskbar button, without taking the focus.
func (w *Window) RequestAttention() { w.native((*ggwd.Window).RequestAttention) }

// SetIdleMotion configures when the window pauses endless decorative
// animations (infinite SVGs, repeating Timelines, carousel autoplay) while
// leaving progress indicators and finite transitions running.
func (w *Window) SetIdleMotion(p IdleMotion) {
	w.cfg.IdleMotion = p
	w.frameLoop.idlePolicy = p
	if w.frameLoop.updateIdleMotion(w.world().frame.raw()) {
		w.markDirty(dirtyOther)
	}
}

// Focused follows whether the window has the keyboard focus.
func (w *Window) Focused() Readable[bool] { return w.focused }

// Viewport follows the size of the window's content, in logical pixels.
func (w *Window) Viewport() Readable[Size] { return w.viewport }

// State follows whether the window is minimized, maximized or fullscreen.
func (w *Window) State() Readable[WindowState] { return w.state }

// native calls fn with the native window, when there is one. What fn
// changes comes back as events: a ResizeEvent for the size and a
// WindowStateEvent for the state, once the platform has animated it.
func (w *Window) native(fn func(*ggwd.Window)) {
	if nw := w.window.Load(); nw != nil {
		fn(nw)
	}
}

// windowState converts the engine's window state.
func windowState(s ggwd.WindowState) WindowState {
	switch s {
	case ggwd.WindowStateMinimized:
		return WindowMinimized
	case ggwd.WindowStateMaximized:
		return WindowMaximized
	case ggwd.WindowStateFullscreen:
		return WindowFullscreen
	}
	return WindowNormal
}

func (w *Window) nativeDialogs() platform.Dialogs {
	return platform.NativeDialogsForPortalParent(
		func() uintptr {
			if nw := w.window.Load(); nw != nil {
				return native.Handle(nw)
			}
			return 0
		},
		func() (string, func()) {
			return exportWaylandPortalParent(w.window.Load(), native.CurrentPlatform, native.ExportWaylandHandle)
		},
	)
}

func exportWaylandPortalParent(
	nw *ggwd.Window,
	currentPlat func() native.Platform,
	exportFn func(*ggwd.Window) (string, func()),
) (string, func()) {
	if nw == nil || currentPlat() != native.PlatformWayland {
		return "", func() {}
	}
	h, rel := exportFn(nw)
	if h != "" {
		return "wayland:" + h, rel
	}
	if rel != nil {
		rel()
	}
	return "", func() {}
}

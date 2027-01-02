package ggui

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/third_party/text"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/keychain"
)

// Threading: signals, effects, layout and paint all run on the UI thread,
// the one ggfx delivers the window's events on. A goroutine that has a
// result hands it back with App.Post (Probe.Post in tests), and the posted
// function runs on the UI thread before the next frame's input. The mutexes
// inside StateValue and the effect set are cheap protection against a stray
// read from another goroutine, not a license to write from one: Set and
// Update from a goroutine race with the frame, so post them instead.

// ErrCycle is what App.Run returns, and Probe panics with, when the effects
// of a frame never settle: an Effect writes a StateValue that, through other
// effects and memos, marks the same Effect dirty again. Break the loop with
// Untrack on the read that should not subscribe.
//
// The value carries which effects the cycle runs through, so match it with
// errors.Is(err, ggui.ErrCycle) rather than ==, and print the error itself
// for the detail. Build with -tags ggui_debug and each one is named by the
// file and line that created it.
var ErrCycle = errors.New("ggui: effects did not settle after " + strconv.Itoa(reactive.MaxFlushPasses) + " passes; an Effect is writing a StateValue it reads")

// cycleError is ErrCycle with the effects that would not settle.
type cycleError struct{ msg string }

func (e *cycleError) Error() string { return e.msg }
func (e *cycleError) Unwrap() error { return ErrCycle }

// cycle describes the effects a flush just gave up on. It is built only on
// that path, so a settled frame pays nothing for it.
func cycle(rt *reactive.Runtime, writes ...string) error {
	stuck, total := rt.Unsettled()
	var b strings.Builder
	b.WriteString(ErrCycle.Error())
	fmt.Fprintf(&b, "\n  %d of %d effects never settled", len(stuck), total)
	named := 0
	for _, e := range stuck {
		where := e.Origin()
		if where == "" {
			continue
		}
		named++
		b.WriteString("\n    - ")
		b.WriteString(where)
		if e.Derived() {
			b.WriteString(" (a derived value)")
		}
	}
	if named == 0 && len(stuck) > 0 {
		b.WriteString("\n  Build with -tags ggui_debug to see where each was created.")
	}
	if len(writes) > 0 {
		// The effects settled, but the layout after them kept writing
		// state, each pass starting another.
		fmt.Fprintf(&b, "\n  state written in the last pass, by:")
		for _, w := range writes {
			b.WriteString("\n    -")
			b.WriteString(w)
		}
	}
	return &cycleError{msg: b.String()}
}

// listenerEntry is one registered event listener in a listenerList.
type listenerEntry[F any] struct {
	fn      F
	owner   *reactive.Computation
	removed atomic.Bool
}

func (e *listenerEntry[F]) inactive() bool {
	return e.removed.Load() || (e.owner != nil && e.owner.Stopped())
}

// listenerList stores event listeners with unique per-registration cleanup handles,
// safe removal during dispatch, and automatic disposal on reactive.CurrentOwner().
type listenerList[F any] struct {
	mu      sync.Mutex
	entries []*listenerEntry[F]
	snap    atomic.Pointer[[]*listenerEntry[F]]
	count   atomic.Int32
	ver     atomic.Uint64
}

func (l *listenerList[F]) publishLocked() {
	if len(l.entries) == 0 {
		l.snap.Store(nil)
	} else {
		copied := slices.Clone(l.entries)
		l.snap.Store(&copied)
	}
	l.count.Store(int32(len(l.entries)))
	l.ver.Add(1)
}

func (l *listenerList[F]) add(fn F) Cleanup {
	owner := reactive.CurrentOwner()
	e := &listenerEntry[F]{fn: fn, owner: owner}
	l.mu.Lock()
	l.entries = append(l.entries, e)
	l.publishLocked()
	l.mu.Unlock()
	var once sync.Once
	cleanup := func() {
		once.Do(func() {
			e.removed.Store(true)
			l.mu.Lock()
			l.entries = slices.DeleteFunc(l.entries, func(x *listenerEntry[F]) bool { return x == e })
			l.publishLocked()
			l.mu.Unlock()
		})
	}
	if owner != nil {
		reactive.OnCleanup(cleanup)
	}
	return cleanup
}

func (l *listenerList[F]) snapshot() []*listenerEntry[F] {
	p := l.snap.Load()
	if p == nil {
		return nil
	}
	return *p
}

func (l *listenerList[F]) empty() bool {
	return l.count.Load() == 0
}

func (l *listenerList[F]) version() uint64 {
	return l.ver.Load()
}

// frameLoop is the part of a frame loop App and Probe share: the root owner
// the tree is built under, the posted work, the record of the last layout,
// which lets a still frame skip layout, and what a frame paints into and
// routes input with.
type frameLoop struct {
	canvas    Canvas // also holds the frame's screen-pixels-per-logical-pixel scale
	input     inputState
	overlays  overlayHost   // built-in 5-layer OverlayHost (LayerPopover..LayerInspector)
	overlay   CanvasOverlay // user SetOverlay slot
	inspector CanvasOverlay // LayerInspector (50) slot for Window.Inspector; isolated from user overlays

	// contained are the window regions changes made in reactive.Contained
	// since the last frame show in; see damage.go.
	contained []Rect
	// freeWriters are who wrote outside Contained while watchingFree,
	// since the last frame; see watchFree.
	freeWriters  []uintptr
	watchingFree bool
	host         Host // the Window or Probe this loop is, for CurrentHost
	// rt is the reactive runtime the tree is built in and flushed by: a
	// Probe's own, so that its effects run in its frames alone, or the
	// App's, which every window of it shares. Nil stands for the running
	// goroutine's Base.
	rt         *reactive.Runtime
	build      Builder
	setup      []func()
	root       Widget
	rootEnvSrc EnvWidget // sentinel Env.src for widgets laid out without an enclosing EnvWidget
	owner      *reactive.Computation
	dispose    func()
	started    bool
	closed     bool

	postMu    sync.Mutex
	posted    []func()
	postedGID int64                // UI goroutine ID while runPosted drains posted callbacks
	wake      func()               // asks the host for a frame; nil under a Probe
	frame     listenerList[func()] // OnFrame handlers, run at the start of every frame

	closeRequests listenerList[func() bool] // OnCloseRequest handlers, in order

	laidSize          Size
	laidScale         float64
	laidGen           uint64
	laidStateGen      uint64
	laidPropGen       uint64
	laidStateGenValid bool
	laidFree          uint64 // freeGen at that layout
	laidOverlayRev    uint64
	rootSize          Size
	settles           uint64 // counts the settles, for a layout boundary's checks
	// unheld is that a layout boundary found, as it was laid out, that a
	// layout it held moved what lies around it: the frame is painted whole.
	unheld bool

	// 2-channel invalidation: rootCache tracks Layout-channel reads; paintDeps
	// tracks Paint-channel reads (via pc.Get / RecordPaintRead) so Paint-only
	// changes skip Layout and repaint only damaged rects.
	rootCache             CachedWidget
	layoutCount           uint64
	paintedLayoutCount    uint64
	ownEffectRuns         uint64 // the runs of the loop's effects, in any loop's flush
	paintedEffectRuns     uint64 // effectRuns as of the last whole paint
	paintDeps             []paintDep
	paintedDeps           int // len(paintDeps) as of the last whole paint
	paintDepIdx           map[paintDepKey]int
	paintDepBVH           bvh.OrderedIndex
	paintDepBVHValid      bool
	paintDepBVHWindow     Rect
	paintDepBVHBuilds     uint64
	paintDepPending       []int
	paintSrcVerCache      map[reactive.LayoutSource]uint64
	paintDamageSeen       map[rectKey]struct{}
	paintDepUpdates       []paintDepUpdate
	paintDepUpdatesValid  bool
	paintRecordFn         func(reactive.LayoutSource, uint64)
	paintRecordFS         *frameState
	hasCustomPaintDep     bool
	paintDirty            bool
	paintDamages          []Rect
	lastDamage            []Rect
	paintOnlyVerdictValid bool
	paintOnlyVerdict      bool
	paintOnlyStateGen     uint64
	paintOnlyLayoutGen    uint64
	paintOnlyPropGen      uint64
	paintOnlyFontGen      uint64
	paintOnlyOverlayRev   uint64
	paintOnlyEnvRev       uint64
	paintOnlySize         Size
	paintOnlyScale        float64
	paintOnlyPaintDirty   bool
	reuseInputsPass       uint64
	reusePassStateGen     uint64
	reusePassPropGen      uint64
	reusePassEnvRev       uint64
	laidThisFrame         bool
	animated              bool   // an animation wrote a signal as the frame stepped it
	animsDone             uint64 // the animator's done as of the last frame drawn
	refocused             bool   // the last whole paint, done, moved the focus: what it painted may show that
	refocusFrame          bool   // the frame running was asked for because of that
	strictRunning         bool
	envCache              layoutEnvCache
	postedWatcher         postedWriteWatcher

	notices    []Announcement // queued by Announce, drained by the bridge
	hasNotices atomic.Bool

	dialogs    platform.Dialogs   // the host's dialogs; see Host.Dialogs
	clipboard  platform.Clipboard // the host's clipboard; see Host.Clipboard
	keychain   keychainSlot       // the host's keychain; see Host.Keychain
	isHeadless bool               // true for Probe and WindowProbe loops

	// Idle motion policy and focus/input tracking for this window's loop.
	idlePolicy       IdleMotion
	lastInput        time.Time
	winFocused       bool
	winFocusedInit   bool // distinguishes zero-value frameLoop (defaults to focused) from explicitly blurred
	decorativePaused bool

	// The last frame's finished accessibility tree. It is published at the
	// end of a frame and read from anywhere, including a thread that is not
	// this one, which is why it is a pointer swap and not a buffer.
	sem atomic.Pointer[SemTree]
	// semBuild is the scratch publishSemantics builds each tree with, so a
	// frame that changed a row copies one page of nodes and nothing else.
	semBuild a11y.Builder
}

// Dialogs is the host's file and message dialogs: the platform's under an App, a
// platform.StubFilePicker under a Probe, or what App.SetDialogs installed.
func (l *frameLoop) Dialogs() platform.Dialogs { return l.dialogs }

// OnCloseRequest registers fn to decide whether the window closes when the
// user asks to close it: its close button, or the platform's quit command.
// fn runs on the UI thread at the start of the next frame. Return true to
// let the window close, or false to keep it open, for instance to ask
// "Discard unsaved changes?" and call Close once the user confirms; Close
// does not ask again. The handlers run in order and the first false stops
// the rest, so two of them never both put up a question. A browser tab
// does not report the request, so there the window closes unasked.
//
// The returned Cleanup unregisters this listener and is automatically invoked
// when called inside a reactive owner that later disposes.
func (l *frameLoop) OnCloseRequest(fn func() bool) Cleanup {
	if fn == nil {
		return func() {}
	}
	return l.closeRequests.add(fn)
}

// closeAllowed runs the close handlers and reports whether they all agree.
// A loop that closed already allows nothing and asks none of them.
func (l *frameLoop) closeAllowed() bool {
	if l.closed {
		return false
	}
	for _, e := range l.closeRequests.snapshot() {
		if l.closed {
			return false
		}
		if e.removed.Load() {
			continue
		}
		if !e.fn() {
			return false
		}
	}
	return true
}

// Clipboard is the host's clipboard: the system's under an App, a
// platform.MemoryClipboard of its own under a Probe, or what
// App.SetClipboard installed.
func (l *frameLoop) Clipboard() platform.Clipboard { return l.clipboard }

// Keychain is the host's credential store: the lazily opened operating
// system keychain under an App, a *keychain.Memory of its own under a Probe,
// or what SetKeychain installed.
func (l *frameLoop) Keychain() keychain.Store {
	if k := l.keychain.load(); k != nil {
		return k
	}
	return systemKeychain
}

// Post queues fn to run on the UI thread before the next frame's input. It
// is the one way a goroutine may touch signals: do the work off the thread,
// then Post the Set. Work posted by a callback runs next frame. Work posted
// before the first frame, such as before App.Run, waits and runs once,
// after Setup and the first build.
func (l *frameLoop) Post(fn func()) { l.post(fn) }

// OnFrame registers fn to run once per frame, before input is dispatched
// and effects are flushed, for per-frame work that no widget owns. OnKey
// covers global shortcuts; Pointer and Focus cover input aimed at a widget.
//
// The returned Cleanup unregisters this listener and is automatically invoked
// when called inside a reactive owner that later disposes.
func (l *frameLoop) OnFrame(fn func()) Cleanup {
	if fn == nil {
		return func() {}
	}
	return l.frame.add(fn)
}

// OnKey registers a window-wide key handler: fn sees every key press, with
// its modifiers, before the focused widget does, and a press it returns
// true for goes no further. A held key repeats into it as it would into a
// widget. Shortcut is the simpler form for one chord; OnKey is for what a
// chord cannot say. Keep the keys it takes away from a text field in
// mind: returning true for Space while one is focused would eat the space
// bar.
//
// The returned Cleanup unregisters this listener and is automatically invoked
// when called inside a reactive owner that later disposes.
func (l *frameLoop) OnKey(fn func(KeyEvent) bool) Cleanup {
	if fn == nil {
		return func() {}
	}
	return l.input.shortcuts.add(fn)
}

// Shortcut runs fn on the chord, such as "cmd+s" or "escape"; see
// ParseChord for the names. A chord with a modifier runs before the
// focused widget and takes the key from it. A bare key reaches the focused
// widget first, and the shortcut runs only when the widget did not consume
// it (a text field consumes every key but Escape and F1 to F24), unless
// the handle is made Exclusive. It panics on a chord ParseChord rejects.
//
//	win.Shortcut("cmd+s", save)
//	win.Shortcut("space", func() { ggui.RunAction(ggui.AddBy(count, 1)) })
func (l *frameLoop) Shortcut(chord string, fn func()) *ShortcutHandle {
	h := l.input.addShortcut(chord, fn)
	if !h.removed && reactive.CurrentOwner() != nil {
		reactive.OnCleanup(h.Remove)
	}
	return h
}

// OnDrop registers fn to receive files dropped onto the window that no
// drop zone under the cursor took; see PointerWidget.OnDrop for zones.
//
// The returned Cleanup unregisters this listener and is automatically invoked
// when called inside a reactive owner that later disposes.
func (l *frameLoop) OnDrop(fn func(DropEvent)) Cleanup {
	if fn == nil {
		return func() {}
	}
	return l.input.drops.add(fn)
}

// deliver routes a frame's input to the regions the last paint left, with
// LayerInspector and any user CanvasOverlay offered input first.
func (l *frameLoop) deliver(f frameInput) {
	prev := runningLoop()
	setRunning(l)
	defer restoreRunning(prev, l)
	l.input.dispatchOver(l.inspector, l.overlay, f)
}

// cursorAt returns the cursor shape the pointer at pos takes, over
// LayerInspector, user CanvasOverlay, or the regions the last paint left.
func (l *frameLoop) cursorAt(pos Point) CursorShape {
	return l.input.cursorOver(l.inspector, l.overlay, pos)
}

// publishSemantics freezes what the frame just painted into a tree and
// makes it the one readers see. focused is the region holding keyboard
// focus, which only the UI goroutine may look at, mirrored into the tree
// so that everyone else can.
func (l *frameLoop) publishSemantics(c *Canvas, focused *hitRegion) {
	l.sem.Store(buildSemTree(c, focused, l.sem.Load(), &l.semBuild))
}

// announce queues something to say out loud. It shares the post lock, as
// it is called from the same places and just as rarely.
func (l *frameLoop) announce(a Announcement) {
	if a.Text == "" {
		return
	}
	l.postMu.Lock()
	queued := !l.closed
	if queued {
		l.notices = append(l.notices, a)
		l.hasNotices.Store(true)
	}
	l.postMu.Unlock()
	if queued && l.wake != nil {
		l.wake()
	}
}

// takeAnnouncements empties the queue. App.Draw hands what it returns to
// the accessibility bridge once a frame, after the tree is published.
func (l *frameLoop) takeAnnouncements() []Announcement {
	if !l.hasNotices.Load() {
		return nil
	}
	l.postMu.Lock()
	out := l.notices
	l.notices = nil
	l.hasNotices.Store(false)
	l.postMu.Unlock()
	return out
}

// semantics returns the last published tree, or an empty one before the
// first frame.
func (l *frameLoop) semantics() *SemTree {
	if t := l.sem.Load(); t != nil {
		return t
	}
	return a11y.Build(nil, -1)
}

// runningLoop is the loop whose frame the running goroutine executes, or
// executed last: what CurrentHost falls back to and whose clock Now reads. It
// is kept per goroutine, so that probes on goroutines of their own, as
// t.Parallel runs them, each see their own. One app runs per process; a
// Probe is a test's, and the last one to start a frame on a goroutine is
// the one a component built there in that frame belongs to.
func runningLoop() *frameLoop {
	l, _ := reactive.RunningLoop().(*frameLoop)
	return l
}

// setRunning makes l the running goroutine's loop.
func setRunning(l *frameLoop) { reactive.SetRunningLoop(l) }

// restoreRunning puts prev back as the running goroutine's loop, or clears cur
// when no loop was active before.
func restoreRunning(prev, cur *frameLoop) {
	if prev != nil && !prev.closed {
		setRunning(prev)
		return
	}
	reactive.ClearRunningLoop(cur)
}

// UIThread returns the current owner's dispatcher. Capture it during app or
// component setup, then call it from a worker to deliver immutable results.
// App closure drops queued work; use Resource for component-scoped cancellation.
func UIThread() func(func()) {
	reactive.CheckUIThread("UIThread")
	owner := reactive.CurrentOwner()
	post := loopPost(owner)
	if post == nil {
		panic("ggui: UIThread requires an app or mounted component owner")
	}
	return post
}

// loopPost is the owner's frame loop dispatcher, or nil when it has none.
// An effect holds its loop as an opaque token, so this is the one place
// that turns it back into the concrete loop.
func loopPost(owner *reactive.Computation) func(func()) {
	if l := loopOf(owner); l != nil {
		return l.post
	}
	if owner != nil && owner.Runtime() != nil {
		if w := worldOf(owner.Runtime()); w.appPost != nil {
			return w.appPost
		}
	}
	return nil
}

func loopTryPost(owner *reactive.Computation) func(func()) bool {
	if l := loopOf(owner); l != nil {
		return l.tryPost
	}
	if owner != nil && owner.Runtime() != nil {
		if w := worldOf(owner.Runtime()); w.appTryPost != nil {
			return w.appTryPost
		} else if w.appPost != nil {
			post := w.appPost
			return func(fn func()) bool {
				post(fn)
				return true
			}
		}
	}
	return nil
}

// loopOf is the frame loop owner belongs to, or nil when it has none.
func loopOf(owner *reactive.Computation) *frameLoop {
	if owner == nil {
		return nil
	}
	l, _ := owner.Loop().(*frameLoop)
	return l
}

// runtime is the reactive runtime this loop flushes.
func (l *frameLoop) runtime() *reactive.Runtime {
	if l == nil {
		return nil
	}
	if l.rt == nil {
		l.rt = reactive.NewRuntime()
	}
	return l.rt
}

// world is the world of the loop's runtime, or this goroutine's unattached world when l is nil.
func (l *frameLoop) world() *world {
	if l == nil {
		return unattachedWorld()
	}
	return worldOf(l.runtime())
}

// init makes l the loop of host, which builds its tree with build in rt.
func (l *frameLoop) init(host Host, rt *reactive.Runtime, build Builder) {
	l.host, l.rt, l.build = host, rt, build
	l.overlays.init(l)
}

// headless gives a loop no platform runs, a Probe's or a WindowProbe's, a
// reactive runtime of its own in place of the one init was given, so that
// its effects run in its frames alone, and stand-ins for the platform's
// dialogs and clipboard.
func (l *frameLoop) headless() {
	l.rt = reactive.NewRuntime()
	worldOf(l.rt).installDiagnosticSink() // made here, on the goroutine that made the probe
	l.isHeadless = true
	l.dialogs = &platform.StubFilePicker{}
	l.clipboard = &platform.MemoryClipboard{}
	l.keychain.store(keychain.NewMemory())
}

// start runs the setup functions and the builder under a fresh root owner,
// once: a loop that started or closed already starts no more. Everything
// they create lives until close. Starting a loop from another loop's frame,
// as opening a window from another window's frame does, leaves that frame's
// loop current.
func (l *frameLoop) start() {
	if l.dispose != nil || l.closed {
		return
	}
	l.overlays.init(l)
	l.started = true
	prev := runningLoop()
	setRunning(l)
	defer func() {
		if prev != nil {
			setRunning(prev)
		}
	}()
	// Keep l.owner unkeyed so widgets constructed lazily during root Layout
	// (under WithOwner(l.owner, ...)) receive nil AutoID instead of drifting
	// positional keys on every rebuild, while setup and build run inside a
	// keyed child root so top-level View/Reactive blocks get stable AutoIDs.
	l.dispose = l.runtime().Root(func() {
		reactive.CurrentOwner().SetLoop(l)
		l.owner = reactive.CurrentOwner()
		reactive.RootWith(l, "", func() {
			for _, fn := range l.setup {
				if l.closed {
					return
				}
				fn()
			}
			if l.closed {
				return
			}
			// Root setup runs once. Reactive blocks own subsequent updates.
			l.root = remembering(l.build)
			if l.closed {
				l.root = nil
				return
			}
			l.rootCache.valid = false
			l.rootCache.dirty = true
			l.rootCache.clearChecked()
		})
	})
	l.setup = nil
	if l.closed && l.dispose != nil {
		dispose := l.dispose
		l.dispose = nil
		l.root = nil
		l.rootCache = CachedWidget{}
		dispose()
	}
}

// close disposes the root owner, and with it every effect, memo and
// component the app created, then drops the tree and the layers its paints
// kept.
func (l *frameLoop) close() {
	l.postMu.Lock()
	if l.closed {
		l.postMu.Unlock()
		return
	}
	l.closed = true
	l.posted, l.notices = nil, nil
	l.hasNotices.Store(false)
	l.postMu.Unlock()
	if p, ok := l.host.(*Probe); ok && p != nil {
		releaseProbeAuth(p)
	}
	reactive.ClearRunningLoop(l)
	l.world().frame.forget(l)
	l.overlays.close()
	if l.dispose != nil {
		dispose := l.dispose
		l.dispose = nil
		dispose()
	}
	l.root = nil
	l.rootCache = CachedWidget{}
	l.paintedLayoutCount = 0
	l.paintDeps = nil
	l.paintDepIdx = nil
	l.paintDepPending = nil
	l.paintDepBVHValid = false
	l.paintDamageSeen = nil
	l.paintDepUpdates = nil
	l.paintDepUpdatesValid = false
	l.paintDamages = nil
	l.lastDamage = nil
	l.hasCustomPaintDep = false
	l.laidStateGenValid = false
	l.paintDirty = false
	l.envCache = layoutEnvCache{}
	l.canvas.freeLayers()
}

// post queues fn to run on the UI thread before the next frame's input.
func (l *frameLoop) post(fn func()) { l.tryPost(fn) }

// tryPost queues fn like post and reports whether l was still open to accept it.
func (l *frameLoop) tryPost(fn func()) bool {
	if fn == nil {
		return false
	}
	l.postMu.Lock()
	queued := !l.closed
	if queued {
		l.posted = append(l.posted, fn)
	}
	l.postMu.Unlock()
	// An idle window draws no frames, so work posted from a worker or a
	// browser callback would otherwise wait for the next input.
	if queued && l.wake != nil {
		l.wake()
	}
	return queued
}

// hasPosted reports whether work is waiting for the next frame.
func (l *frameLoop) hasPosted() bool {
	l.postMu.Lock()
	defer l.postMu.Unlock()
	return len(l.posted) > 0
}

// beginFrame opens a frame, before its input. The glyph, shaping and face
// caches age by the frames they go unused, so a window or a headless run
// showing thousands of strings over its frames lets go of those it stopped
// showing. The loop becomes the running goroutine's, so that the handlers
// the frame runs reach its host through CurrentHost, and in a ggui_debug build
// the goroutine is marked as the one its world's state belongs to; see
// reactive.MarkUIThread. Then the OnFrame handlers run, in registration
// order, and the work posted before the frame.
func (l *frameLoop) beginFrame() {
	text.AdvanceTick()
	setRunning(l)
	reactive.MarkUIThread(l.runtime())
	for _, e := range l.frame.snapshot() {
		if e.inactive() {
			continue
		}
		e.fn()
		if l.closed {
			return
		}
	}
	l.runPosted()
}

// runPosted runs the work queued at the start of this frame, in order.
// Work posted by a callback waits for the next frame so input and rendering
// cannot be starved by a callback that posts itself again.
func (l *frameLoop) runPosted() {
	if w, ok := l.host.(*Window); ok && w.app != nil {
		w.app.runAppPosted()
		if l.closed {
			return
		}
	}
	l.runOwnPosted()
}

// runOwnPosted runs only this loop's own queued work (excluding app-level posts).
func (l *frameLoop) runOwnPosted() {
	l.postMu.Lock()
	list := l.posted
	l.posted = nil
	l.postMu.Unlock()
	if len(list) == 0 {
		return
	}
	sc := reactive.CurrentScope()
	prevGID := l.postedGID
	if sc != nil {
		l.postedGID = sc.GID()
	} else {
		l.postedGID = reactive.GoroutineID()
	}
	defer func() { l.postedGID = prevGID }()
	for _, fn := range list {
		if l.closed {
			return
		}
		runPostedWorkWith(sc, &l.postedWatcher, fn)
	}
}

// tick is the shared per-frame step after input: the frame clock moves on
// to its raw time, animations advance, then effects run until quiet. It
// returns ErrCycle when they never are. A window's clock moves at most
// maxFrameStep a frame (see begin); exact puts it at the raw time however
// far off, as a Probe's is (see set).
func (l *frameLoop) tick(exact bool) error {
	clk := &l.world().frame
	var now time.Time
	if exact {
		now = clk.set(clk.raw())
	} else {
		now = clk.begin(clk.raw())
	}
	setRunning(l)
	clk.fireWake(now)
	reactive.CheckStores()
	l.world().fireTimers(clk.raw())
	l.overlays.expire(clk.raw())
	if exp := l.overlays.nextExpiry(); !exp.IsZero() {
		clk.requestWake(exp)
	}
	w, before := l.world(), reactive.StateGen()
	w.anims.step(now)
	if p := w.unattachedParent(); p != nil {
		p.anims.step(now)
	}
	l.animated = reactive.StateGen() != before
	if rt := l.runtime(); !rt.Flush() {
		return cycle(rt)
	}
	if l.overlays.stepLeaving(now) {
		l.animated = true
	}
	if w.stepLeavingOutros(now) {
		l.animated = true
	}
	return nil
}

// advanceClock moves the raw time the loop's frames advance from forward by
// d, for a probe that steps time: the first call fixes it at the current
// time, and from then on frames see only the time added.
func (l *frameLoop) advanceClock(d time.Duration) {
	f := &l.world().frame
	f.pinned = f.raw().Add(d)
}

// layoutGen changes whenever something that can move a tree laid out on
// this goroutine changes: a StateValue write or Invalidate here, or a font
// the active world measures with; see fontGen. Both parts only grow, so
// their sum changes whenever either does.
func layoutGen() uint64 { return reactive.LayoutGen() + fontGen() }

// freeGen is layoutGen without what was changed in reactive.Contained:
// it changes with what can move the tree anywhere in the window.
func freeGen() uint64 { return reactive.FreeGen() + fontGen() }

// EffectRan implements reactive.EffectLoop.
func (l *frameLoop) EffectRan() { l.ownEffectRuns++ }

// effectRuns counts the runs of the effects whose work l may show.
func (l *frameLoop) effectRuns() uint64 { return l.ownEffectRuns + l.runtime().LooseEffectRuns() }

// effectsRan reports whether an effect ran since the last whole paint. It may
// have kept what it read in a field, which any widget may draw and no paint
// read tells of.
func (l *frameLoop) effectsRan() bool { return l.effectRuns() != l.paintedEffectRuns }

// needsLayout reports whether the tree must be laid out again for a
// viewport of the given logical size and the canvas's current scale, and
// records that it will be: when the viewport changed size or scale, or a
// StateValue was written or Invalidate called since the last layout. A
// rebuilt root is covered, since only a StateValue write rebuilds it. Hover
// and press live outside signals and only change how a widget paints, so a
// still frame costs no layout. Paint-only signal changes (read via Paint.Get
// or RecordPaintRead) also bypass Layout and accumulate partial paint damage.
func (l *frameLoop) needsLayout(logical Size) bool {
	gen := layoutGen()
	scale := l.canvas.Scale()
	if logical == l.laidSize && scale == l.laidScale && gen == l.laidGen && l.overlays.rev == l.laidOverlayRev {
		return false
	}
	if l.paintOnlyChange(logical) {
		l.laidGen, l.laidFree = gen, freeGen()
		return false
	}
	l.laidSize, l.laidScale, l.laidGen, l.laidFree = logical, scale, gen, freeGen()
	l.laidOverlayRev = l.overlays.rev
	return true
}

// paintTree paints the laid-out tree and the overlays it queued. A widget
// that configures a child it paints inline, such as a Text stamped in
// several colors, changes only what it draws now: as during layout, the
// write dirties the child's cached measurement but schedules no layout.
// Scheduling one would lay the whole tree out again on every frame.
func (l *frameLoop) paintTree(c *Canvas) {
	defer reactive.EnterLayout()()
	prev := l.world().beginPaintPass(&l.rootCache)
	defer l.world().endPaintPass(prev)
	c.fs().reads = c.fs().reads[:0]
	if !l.strictRunning && !c.fs().partial {
		clear(l.paintDeps)
		l.paintDeps = l.paintDeps[:0]
		clear(l.paintDepIdx)
		l.paintDepPending = l.paintDepPending[:0]
		l.paintDepUpdates = l.paintDepUpdates[:0]
		l.paintDepUpdatesValid = false
		l.paintDepBVHValid = false
		l.hasCustomPaintDep = false
		c.fs().transforms = c.fs().transforms[:0]
		c.fs().activeTransformsValid = false
		l.paintedLayoutCount = l.layoutCount
		l.paintedEffectRuns = l.effectRuns()
		l.laidStateGen = reactive.StateGen()
		l.laidPropGen = property.ChangeGen()
		l.laidStateGenValid = true
	}
	var baseEnv Env
	if l.overlays.active() {
		baseEnv = l.surfaceEnv()
	}
	l.paintTreeMeasured(c, baseEnv)
	if !l.strictRunning && !c.fs().partial {
		l.paintedDeps = len(l.paintDeps)
	}
}

func (l *frameLoop) paintTreeMeasured(c *Canvas, baseEnv Env) {
	mg := l.beginRecordPaint(c.fs())
	defer l.endRecordPaint(mg)
	c.Paint(l.root, Rect{Size: l.rootSize})
	if l.owner != nil {
		og := reactive.BeginOwner(l.owner)
		defer og.End()
	}
	c.paintOverlays()
	l.overlays.paint(c, baseEnv)
}

// paintPass is what one paint of a frame takes from the host running it,
// which a Window and a Probe each hold.
type paintPass struct {
	size       Size       // the logical viewport
	tracing    bool       // the inspector or a sink reads the paint's trace
	semOff     bool       // nothing reads the accessibility tree
	hooks      paintHooks // may be nil
	retryPaint func(*frameState) bool
}

// paintHooks is what a paint calls back into its host with, kept by the
// host from frame to frame so that a frame makes no closures for them.
type paintHooks interface {
	// settled runs after the settle, before the paint.
	settled()
	// painted runs once the tree is painted and the accessibility tree
	// published, before the overlay paints over it, for what the host
	// does with the frame.
	painted()
}

// paint is the paint half of a frame, the same for a Window and a Probe:
// settle effects and layout at the viewport size, paint the tree and its
// overlays into the loop's Canvas, hand the regions to input, publish the
// accessibility tree, then paint the overlay. It reports false, painting
// nothing, when the loop closed or had no root by the time it settled.
func (l *frameLoop) paint(p paintPass) (bool, error) {
	c, in, overlay, inspector := &l.canvas, &l.input, l.overlay, l.inspector
	f := l.beginPaint(c)
	defer endPaint(f)
	// Last frame's regions stay readable while this frame paints, for
	// Adopter handoff, and input keeps routing to them until the paint is
	// done. The buffer of the frame before takes the new regions: input
	// keeps copies of the regions it follows, never a pointer into it.
	swap := f.paintedInput.swapBuffers()
	f.logical = p.size
	f.traceState.reset(p.tracing)
	f.inputView.take(in)
	c.nextFrame()
	c.resetSemantics()
	f.semOff = p.semOff
	if err := l.settle(p.size); err != nil {
		f.paintedInput.unswapBuffers(swap)
		return false, err
	}
	if l.closed || l.root == nil {
		f.paintedInput.unswapBuffers(swap)
		return false, nil
	}
	if p.hooks != nil {
		p.hooks.settled()
	}
	l.paintTree(c)
	if p.retryPaint != nil && p.retryPaint(f) {
		f.resetTreePass(c, p.tracing)
		f.inputView.take(in)
		l.paintTree(c)
	}
	delivered := l.world().delivered
	in.setRegions(f.hits, f.withins, f.found)
	in.refreshPress(&f.inputView)
	in.observers = f.inputObservers
	in.painted = f.shortcuts
	in.escapes = f.escapes
	in.refreshFocused()
	in.updateTrap()
	// A widget that changed its cursor over what the pointer just did, as
	// a link underlined when a key is held, shows it this frame.
	if f.hasPointer {
		in.updateCursor(f.pointer)
	}
	in.applyFocusRequest(f)
	in.applyRevealRequests(f)
	l.refocused = l.world().delivered != delivered
	if !p.semOff {
		l.publishSemantics(c, in.focused)
	}
	if p.hooks != nil {
		p.hooks.painted()
	}
	if overlay != nil {
		overlay.Paint(c)
	}
	if inspector != nil {
		inspector.Paint(c)
	}
	return true, nil
}

// beginPaint starts a paint of the tree through c, the root Canvas, whole
// or in part: the Canvases Clip handed out are taken back, the world's
// clock is the one Paint finds, the motion is noted afresh, and no
// BackdropBlur has read the image yet. Defer endPaint with what it returns.
func (l *frameLoop) beginPaint(c *Canvas) *frameState {
	f := c.fs()
	w := l.world()
	f.beginPass(&w.frame)
	f.world = w
	return f
}

// endPaint ends the paint beginPaint began: no Canvas Clip handed out
// outlives it, and outside a paint, Paint asks for the clock.
func endPaint(f *frameState) {
	f.endPass()
}

// settle completes structural work, including mounts discovered by layout,
// before running user effects. Both App and Probe use this exact ordering.
func (l *frameLoop) settle(size Size) error {
	setRunning(l)
	reactive.MarkUIThread(l.runtime())
	l.settles++
	rt := l.runtime()
	for passIdx := range reactive.MaxFlushPasses - 1 {
		if l.closed {
			return nil
		}
		settled, failed := l.settlePass(rt, size, passIdx)
		if failed {
			return cycle(rt)
		}
		if settled {
			return nil
		}
	}
	if l.closed {
		return nil
	}
	return l.settleLastPass(rt, size)
}

func (l *frameLoop) settleLastPass(rt *reactive.Runtime, size Size) error {
	// About to give up: the last pass notes what writes state, for
	// the error to say.
	stop := reactive.TraceWrites()
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	settled, _ := l.settlePass(rt, size, reactive.MaxFlushPasses-1)
	writes := stop()
	stop = nil
	if settled {
		return nil
	}
	return cycle(rt, writes...)
}

func (l *frameLoop) settlePass(rt *reactive.Runtime, size Size, passIdx int) (settled, failed bool) {
	if !rt.Flush() {
		return false, true
	}
	before := reactive.StateGen()
	if l.root != nil {
		w := l.world()
		var prevPass uint64
		reuse := passIdx == 0 && w.inputsPass == 0 && l.reuseInputsPass != 0 &&
			before == l.reusePassStateGen &&
			property.ChangeGen() == l.reusePassPropGen &&
			l.layoutEnv().rev == l.reusePassEnvRev
		if reuse {
			prevPass = w.inputsPass
			w.inputsPass = l.reuseInputsPass
		} else {
			prevPass = w.beginInputsPass()
		}
		l.reuseInputsPass = 0
		needs := l.needsLayout(size)
		if needs {
			l.layoutCount++
			l.laidThisFrame = true
			l.paintDirty = false
			l.paintDamages = l.paintDamages[:0]
			depthBefore := reactive.LayoutDepth()
			l.rootCache.child = l.root
			l.rootCache.scopeOwner = l.owner
			l.rootCache.dirty = true
			l.runLayoutPass(w, size)
			if reactive.Debug {
				if depthAfter := reactive.LayoutDepth(); depthAfter != depthBefore {
					reactive.ReportOnce("layout-depth-leak",
						"ggui: layout depth changed from %d to %d during Layout; a widget called property.Owner.Layout() or reactive.EnterLayout() without deferring EndLayout()",
						depthBefore, depthAfter)
					reactive.SetLayoutDepth(depthBefore)
				}
				if math.IsNaN(l.rootSize.W) || math.IsNaN(l.rootSize.H) {
					reactive.ReportOnce(fmt.Sprintf("nan-size:%T", l.root),
						"ggui: %T.Layout returned NaN size %+v", l.root, l.rootSize)
				}
			}
		}
		w.endInputsPass(prevPass)
	}
	if !rt.Settled() || reactive.StateGen() != before {
		return false, false
	}
	if !rt.FlushUsers(l) {
		return true, false
	}
	return false, false
}

func (l *frameLoop) runLayoutPass(w *world, size Size) {
	og := reactive.BeginOwner(l.owner)
	defer og.End()
	f := &w.frame
	f.inLayout.Add(1)
	defer f.inLayout.Add(-1)
	defer reactive.EnterLayout()()
	w.beginLayoutPass()
	defer w.endLayoutPass()
	env := l.layoutEnv()
	l.rootSize = l.rootCache.Layout(Tight(size), env)
	if l.overlays.active() {
		l.overlays.layout(size, l.surfaceEnv())
	}
	l.laidOverlayRev = l.overlays.rev
}

type layoutEnvCache struct {
	valid            bool
	world            *world
	baseVer          uint64
	baseRev          uint64
	reducedMotion    bool
	decorativePaused bool
	env              Env
}

// layoutEnv returns the root Env for this loop's layout pass, wiring WindowKey
// (when hosted by a *Window), SystemReducedMotion (when ReducedMotionKey was
// not explicitly set), and the window's decorative-motion pause flag.
func (l *frameLoop) layoutEnv() Env {
	world := l.world()
	envSig := world.environment()
	baseVer := envSig.LayoutVersion()
	base := reactive.Peek(envSig)
	var reduced bool
	_, explicitRM := base.Get(ReducedMotionKey)
	if !explicitRM {
		if p, ok := l.host.(*Probe); ok {
			reduced = reactive.Get(p.reducedMotionSignal())
		} else {
			reduced = reactive.Get(SystemReducedMotion())
		}
	}
	if l.envCache.valid &&
		l.envCache.world == world &&
		l.envCache.baseVer == baseVer &&
		l.envCache.baseRev == base.rev &&
		l.envCache.reducedMotion == reduced &&
		l.envCache.decorativePaused == l.decorativePaused {
		return l.envCache.env
	}
	env := base
	env.w, env.src = world, &l.rootEnvSrc
	if w, ok := l.host.(*Window); ok && w != nil {
		if _, explicit := env.Get(WindowKey); !explicit {
			env = env.With(WindowKey, w)
		}
	}
	if !explicitRM {
		env = env.With(ReducedMotionKey, reduced)
	}
	if l.decorativePaused {
		if _, explicit := env.Get(DecorativePausedKey); !explicit {
			env = env.With(DecorativePausedKey, true)
		}
	}
	l.envCache = layoutEnvCache{
		valid:            true,
		world:            world,
		baseVer:          baseVer,
		baseRev:          base.rev,
		reducedMotion:    reduced,
		decorativePaused: l.decorativePaused,
		env:              env,
	}
	return env
}

// rootProvider follows transparent wrappers to the innermost laid-out root
// EnvWidget, without mounting components or running providers.
func (l *frameLoop) rootProvider() *EnvWidget {
	var last *EnvWidget
	for cur := l.root; ; {
		switch w := cur.(type) {
		case *EnvWidget:
			if !w.laid {
				return last
			}
			last, cur = w, w.child
		case *ComponentWidget:
			cur = w.child
		case *CachedWidget:
			cur = w.child
		case *envSyncWidget:
			cur = w.child
		case *IfWidget:
			if w.comp == nil {
				return last
			}
			cur = w.comp.child
		case *remountBody:
			if w.active == nil {
				return last
			}
			cur = w.active.child
		case StableWidget:
			cur = w.child
		default:
			return last
		}
	}
}

// rootProvidedEnv follows transparent wrappers to the innermost laid-out root
// provider environment, without mounting components or running providers.
func (l *frameLoop) rootProvidedEnv() (Env, bool) {
	if p := l.rootProvider(); p != nil {
		return p.env, true
	}
	return Env{}, false
}

// overlayEnvSource resolves how an imperatively presented or updated overlay
// inherits its environment: widgets in the root surface (not inside a nested
// subtree provider) follow surfaceEnv() live across reactive root provider
// changes; widgets inside a nested subtree EnvWidget follow that provider
// live while laid out (falling back to the snapshot); hand-crafted Envs
// without a layout origin keep their snapshot.
func (l *frameLoop) overlayEnvSource(env Env, hasEnv bool) (func() (Env, bool), Env, bool) {
	if !hasEnv || l == nil {
		return nil, Env{}, false
	}
	src := env.src
	if src == &l.rootEnvSrc || (src != nil && src == l.rootProvider()) {
		return nil, Env{}, false
	}
	if src != nil {
		return func() (Env, bool) {
			if src.laid {
				return src.env, true
			}
			return Env{}, false
		}, env, true
	}
	return nil, env, true
}

// surfaceEnv returns the environment of the root surface, including any
// laid-out root providers.
func (l *frameLoop) surfaceEnv() Env {
	if env, ok := l.rootProvidedEnv(); ok {
		return env
	}
	return l.layoutEnv()
}

// surfaceBackground returns the root surface background without deriving
// unrelated layout environment keys on every frame draw.
func (l *frameLoop) surfaceBackground() color.Color {
	if env, ok := l.rootProvidedEnv(); ok {
		return env.Background()
	}
	return reactive.Peek(l.world().environment()).Background()
}

// isWindowFocused reports whether l's window holds OS focus (defaulting to
// true for Probe and test loops where focus was never explicitly cleared).
func (l *frameLoop) isWindowFocused() bool {
	if l == nil || !l.winFocusedInit {
		return true
	}
	return l.winFocused
}

// setWindowFocus updates OS focus tracking on l and returns whether
// decorativePaused changed.
func (l *frameLoop) setWindowFocus(focused bool, now time.Time) bool {
	l.winFocusedInit = true
	l.winFocused = focused
	if focused && !now.IsZero() {
		l.lastInput = now
	}
	return l.updateIdleMotion(now)
}

// noteUserInput records user input at now and returns whether decorativePaused
// transitioned from true to false.
func (l *frameLoop) noteUserInput(now time.Time) bool {
	if !now.IsZero() {
		l.lastInput = now
	}
	return l.updateIdleMotion(now)
}

// updateIdleMotion recomputes l.decorativePaused from l.idlePolicy, OS focus,
// and time since lastInput. It returns true when the paused state changed.
func (l *frameLoop) updateIdleMotion(now time.Time) bool {
	p := l.idlePolicy
	paused := false
	if p.Unfocused && !l.isWindowFocused() {
		paused = true
	}
	if !paused && p.After > 0 {
		if l.lastInput.IsZero() {
			l.lastInput = now
		} else if !now.IsZero() && now.Sub(l.lastInput) >= p.After {
			paused = true
		}
	}
	if paused == l.decorativePaused {
		return false
	}
	l.decorativePaused = paused
	// Force the next settle to re-run Layout with the updated DecorativePausedKey.
	l.laidScale = 0
	return true
}

// DecorativePaused reports whether the active window's IdleMotion policy is
// currently pausing endless decorative animations. Callers inside Paint (which
// may run during partial frames without Layout) can check this alongside
// Env.DecorativePaused.
func DecorativePaused() bool {
	if l := runningLoop(); l != nil {
		return l.decorativePaused
	}
	return false
}

// WindowFocused reports whether the active window currently holds OS keyboard
// focus. Returns true under Probes and loops without an OS window.
func WindowFocused() bool {
	return runningLoop().isWindowFocused()
}

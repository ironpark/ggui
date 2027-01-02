package ggui

import (
	"slices"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/bvh"
	"github.com/ironpark/ggui/internal/kinetics"
	"github.com/ironpark/ggui/internal/xutil"
)

// PointerKind says what a PointerEvent reports.
type PointerKind int

const (
	PointerDown   PointerKind = iota // a button went down inside the region
	PointerUp                        // a button came up inside the region
	PointerTap                       // down and up happened inside the same region
	PointerMove                      // the cursor is over the region this frame, or over a region painted inside it
	PointerEnter                     // the cursor came over the region, or over a region painted inside it
	PointerExit                      // the cursor left the region and everything painted inside it
	PointerScroll                    // the wheel moved over the region
	PointerDrag                      // a button that went down inside the region is still held, wherever the cursor is now
	PointerCancel                    // capture was lost without a release or tap
)

// PointerEvent is a mouse or touch event delivered to a hit region.
type PointerEvent struct {
	Kind           PointerKind
	Pos            Point // where the handler painted: window coordinates, unless under a Transform
	Button         MouseButton
	Scroll         Point // wheel delta, for PointerScroll; Shift+wheel arrives in X, see Mods
	ScrollPixels   bool  // Scroll is in logical pixels (a trackpad's, or touch panning), not wheel units
	ScrollMomentum bool  // inertial scrolling; return false when no further movement is possible
	// ScrollStep is set for the notches of a wheel the platform said how
	// far to scroll for: a step, which a scrolling view eases over rather
	// than jumps, where a trackpad's scroll or a pan is followed as it
	// comes. ScrollBy says how far.
	ScrollStep bool
	// scrollBy is how far the platform scrolls for Scroll's wheel units,
	// in logical pixels, or zero where it did not say; see ScrollBy.
	scrollBy Point
	// ScrollPhase is where a trackpad's scroll is in its gesture, on a
	// platform that says: ScrollPhaseEnded is the fingers lifting, and may
	// come with no Scroll at all. A wheel's is ScrollPhaseNone.
	ScrollPhase ScrollPhase
	// Mods are the modifiers held, for a press, release, tap or wheel: a
	// Shift-click that extends a selection, a ⌘-click that toggles one.
	//
	// A vertical scroll made with Shift held, and no other modifier,
	// arrives horizontal: its Scroll is in X, and Shift is still set here.
	// A scroll with a horizontal part arrives as it came. So does one the
	// platform reports as part of a trackpad's gesture, with a ScrollPhase
	// (macOS, and Wayland); elsewhere a trackpad's scroll has no phase and
	// turns like a wheel's. A handler that gives Shift+wheel a meaning of
	// its own reads the delta from Scroll.X when Shift is set, as macOS
	// also sends it.
	Mods Mods
	// Inner is set on a PointerMove or PointerEnter that reaches a region
	// because the pointer is over a region painted inside it, which claimed
	// the move, rather than over the region itself. A control that should
	// look hovered only where a click would land on it ignores an enter
	// with Inner set and clears its look on a move with it.
	Inner bool
}

// PointerHandler receives pointer events whose position fell inside the
// region it was registered with. Returning true consumes the event; false
// lets the region beneath see it, so a tap target does not block scrolling.
//
// A PointerMove is claimed rather than consumed. The topmost region that
// returns true for it is the one the pointer is over; regions beneath it
// that it is not painted inside hear nothing, and each region it is painted
// inside is offered the move in turn, with Inner set, and is hovered with it
// if it returns true as well. A hovered region hears PointerEnter once as
// that begins and PointerExit once as it ends, however the pointer moves
// among the regions inside it: a row stays hovered over its own buttons, as
// an element does under CSS's :hover. A region is inside another when the
// widget that registered it was painted, through any number of widgets, by
// the one that registered the other.
//
// A region that consumed PointerDown captures the pointer: until the button
// comes up it receives PointerDrag every frame and then PointerUp, even when
// the cursor has left it. That is what a slider knob or a text selection
// needs. If capture is canceled (for example on window blur, unmount or
// touch pan takeover), PointerCancel ends it instead, without a tap.
// Clear any drag state without committing the gesture.
type PointerHandler interface {
	HandlePointer(ev PointerEvent) bool
}

// TouchDragCapturer lets a pressed control retain touch drags instead of
// allowing an enclosing scroll region to take over the gesture.
type TouchDragCapturer interface {
	CaptureTouchDrag() bool
}

// DragCapturer is a PointerHandler that keeps the drags of a press it took,
// instead of letting a drag source around it pick its child up: a slider's
// knob in a row that drags, a selection in a text field in a tab. Input
// asks the handler holding the press as the pointer moves far enough to
// start a drag; while CaptureDrag reports true the press stays the
// handler's and no drag starts. TouchDragCapturer is the same question for
// a touch's pan.
type DragCapturer interface {
	CaptureDrag() bool
}

// HoverIsolator optionally freezes the hovered region and its ancestors
// while this handler holds a press. The cursor stays with the capture.
// Once capture ends, hover resumes at the pointer's current position.
// This is independent of DragCapturer: a custom drag can keep receiving
// drags while the pointer enters potential drop targets.
type HoverIsolator interface {
	IsolatesHover() bool
}

func (in *inputState) isIsolatingHover() bool {
	if in.pressed == nil {
		return false
	}
	h, ok := in.pressed.pointer.(HoverIsolator)
	return ok && h.IsolatesHover()
}

// PointerWithinHandler is the handler of a HitWithin region that is offered
// each press and each scroll of the wheel headed for the region or for one
// painted inside it, before any of those hears of it, and after the within
// handlers of the regions it is inside itself. Returning false lets the
// event go on. Returning true takes it: nothing inside hears it, and a
// press taken belongs to the region, whose PointerHandler, if it has one,
// receives subsequent drags, release and tap or PointerCancel.
type PointerWithinHandler interface {
	HandlePointerWithin(ev PointerEvent) bool
}

// KeyWithinHandler is the handler of a HitWithin region that is offered key
// presses while focus is in the region or inside it, where a shortcut would
// run: a press with a modifier other than Shift before the focused widget
// and the window's shortcuts, unless the widget claims the chord; a bare key
// after the focused widget, when it did not consume it, before a focus
// trap's Escape and the bare-key shortcuts. The handler nearest the focus is
// offered a press first, and returning true takes it from the rest. Tab,
// which moves focus, is not offered.
type KeyWithinHandler interface {
	HandleKeyWithin(ev KeyEvent) bool
}

// FocusWithinHandler is the handler of a HitWithin region that is told when
// keyboard focus comes to a region painted inside its own, or to its own,
// and when it has left them all. It is not told as focus moves from one
// region inside to another.
type FocusWithinHandler interface {
	HandleFocusWithin(within bool)
}

// Mods are the modifier keys held during a KeyEvent. Cmd reports the
// platform's command modifier: Meta (⌘) on macOS, Ctrl elsewhere.
type Mods = ggwd.Mods

// KeyKind says what a KeyEvent reports.
type KeyKind int

const (
	KeyPress   KeyKind = iota // Key was just pressed
	KeyText                   // Text was typed
	KeyFocus                  // the region gained keyboard focus
	KeyBlur                   // the region lost keyboard focus
	KeyRelease                // Key was let go of, for a KeyReleaseHandler alone
)

// KeyEvent is a keyboard event delivered to the focused region.
type KeyEvent struct {
	Kind           KeyKind
	Key            KeyboardKey // for KeyPress
	Text           string      // for KeyText
	Mods           Mods        // for KeyPress
	IMEInputSource bool        // a non-ASCII-capable IME input mode was active when pressed (macOS)
}

// KeyHandler receives keyboard events while its region has focus. A region
// gains focus when a button goes down inside it and loses it when the button
// goes down elsewhere or the region disappears. A held key repeats: after a
// short delay it delivers KeyPress again every few frames.
type KeyHandler interface {
	HandleKey(ev KeyEvent)
}

// KeyReleaseHandler is a KeyHandler that is also told, while it has focus,
// of each key let go of, as a KeyRelease: a terminal reports releases to a
// program that asks for them. Only the focused handler is told, and only of
// keys released while it has focus; a held key repeats as KeyPress.
type KeyReleaseHandler interface {
	KeyHandler
	HandleKeyRelease(ev KeyEvent)
}

// TickHandler is a KeyHandler that also needs to run once per frame while it
// has focus, before that frame's keys are delivered: a text editor drives the
// platform IME this way. Returning true reports that the IME consumed this
// frame's input, and the KeyPress and KeyText events are then withheld.
type TickHandler interface {
	KeyHandler
	HandleTick() (consumed bool)
}

// KeyConsumer is a KeyHandler that can say which key presses it acts on,
// before they are delivered. A bare-key shortcut runs only when the
// focused handler does not consume the key, and an Escape the focused
// handler does not consume closes the dialog or popup it is in. A handler
// that does not implement it consumes nothing that way.
type KeyConsumer interface {
	ConsumesKey(ev KeyEvent) bool
}

// TabStopper is a KeyHandler that may stay out of the Tab order while
// remaining focusable by a click, an arrow key or Canvas.RequestFocus: the
// rows of a table, list or tree, of which one is the stop Tab lands on and
// the arrows reach the rest.
type TabStopper interface {
	TabStop() bool
}

// TabStopAround is a KeyHandler around others that Tab stops at only where
// nothing inside its region is a stop: a context menu is reached from the
// button it is for, and by itself around a picture. The stops inside another
// TabStopAround within it are that one's, so a list with a menu of its own is
// a stop beside the rows that have theirs.
type TabStopAround interface {
	TabStopAround() bool
}

// ChordClaimer is a KeyHandler that keeps chords from the runtime's own
// bindings while it has the focus. A chord it claims skips everything that
// would otherwise take it before the handler sees it -- Tab's focus
// traversal, App.OnKey hooks, shortcuts and menu actions -- and arrives as a
// KeyPress. A text editor keeps ⌘Z, ⌘C and the rest, so the app's Undo
// shortcut or Edit menu undoes the app only when no field is being edited;
// a terminal keeps Tab for the shell's completion and Ctrl+C for the
// program, so focus leaves it by the pointer or from code.
type ChordClaimer interface {
	ClaimsChord(ev KeyEvent) bool
}

// Revealer is a container that can scroll to show a Rect: Scroll is one.
// Focus moved by the keyboard into a region asks the Revealers the region is
// inside to reveal it, in window coordinates. Canvas.RequestReveal asks every
// one painted; one that does not contain r ignores the call.
type Revealer interface {
	Reveal(r Rect)
}

// turnSideways returns the delta of one scroll from the platform as
// handlers get it. A vertical scroll made with Shift held, and no other
// modifier, turns horizontal: its Y moves to X, down scrolling right. A
// wheel turns one way only, and this is how it scrolls a view sideways, as
// in the applications of Windows and Linux.
//
// A scroll with any horizontal part is left as it is. macOS, and some
// browsers, turn Shift+wheel themselves: such a scroll arrives in X
// already and is not turned back. A scroll the platform reports as part
// of a trackpad's gesture, with a ScrollPhase (macOS, and Wayland), is
// left as it is: the fingers move sideways for that. Elsewhere a
// trackpad's scroll has no phase and turns like a wheel's. Ctrl, Alt or
// Meta held beside Shift leaves the scroll as it is, for a zoom or a
// shortcut of the application's own.
//
// It is applied to each event the platform sends, with that event's own
// modifiers and phase, before the frame adds them up, as Chrome turns
// each native event: a frame's sum may mix scrolls that turn with ones
// that do not.
func turnSideways(d Point, mods Mods, phase ScrollPhase) Point {
	if !mods.Shift || mods.Ctrl || mods.Alt || mods.Meta || phase != ScrollPhaseNone || d.X != 0 {
		return d
	}
	return Pt(d.Y, 0)
}

// WheelLine is how far a unit of a wheel's Scroll moves a scrolling view,
// in logical pixels, where the platform did not say: for an event made by
// hand or by a Probe. A window's own say how far in ScrollBy.
const WheelLine = 20

// ScrollBy returns how far a PointerScroll moves a scrolling view, in
// logical pixels with Scroll's signs: Scroll itself when it is in pixels,
// and for a wheel what the platform and its settings scroll for its
// notches, which is not the same from one to the next: a notch is 100
// pixels on Windows as it ships, 53 under X, and what the page would have
// scrolled in a browser. A view that scrolls moves by this; what steps by
// the notch, a zoom or a pager, counts Scroll.
func (ev PointerEvent) ScrollBy() Point {
	switch {
	case ev.ScrollPixels:
		return ev.Scroll
	case ev.scrollBy != (Point{}):
		return ev.scrollBy
	}
	return Pt(ev.Scroll.X*WheelLine, ev.Scroll.Y*WheelLine)
}

// scrolled reports whether the frame scrolled anything.
func (f *frameInput) scrolled() bool { return f.wheel != (Point{}) || f.wheelPx != (Point{}) }

// frameInput is everything the runtime read from the platform this frame.
type frameInput struct {
	touch    bool
	pos      Point
	down     []MouseButton
	up       []MouseButton
	wheel    Point         // a wheel's notches
	wheelBy  Point         // how far the platform scrolls for them, in logical pixels; zero where it did not say
	wheelPx  Point         // a precise scroll's logical pixels, a trackpad's
	phase    ScrollPhase   // of the frame's scrolls, the lift outranking the rest
	keys     []KeyboardKey // just pressed, plus repeats of held keys
	released []KeyboardKey // the keys let go of, for a KeyReleaseHandler
	text     string
	mods     Mods
	drop     []DroppedFile // files dropped onto the window this frame
	drag     bool          // files are being dragged over the window
	dragAt   Point         // where, when drag is set

	// events is the frame's discrete input -- presses and releases of the
	// buttons and the keys, compositions and committed text -- in the order
	// it arrived, each with where the pointer was and which modifiers were
	// held as it happened. It is what dispatch runs; down, up, keys,
	// released, text and mods above sum it up, for what looks at the frame
	// as a whole: an Overlay, the input observers, the idle clock, touch.
	// A frame made with the summary alone, as a Probe makes one, has its
	// events made from it by normalizeFrameInput.
	events []frameEvent
}

// TextRange is a range of text around the caret, in UTF-8 byte offsets
// relative to the caret, negative before it, as an input method that
// replaces surrounding text reports it.
type TextRange = ggwd.TextRange

// frameEventKind says what a frameEvent is.
type frameEventKind uint8

const (
	frameEventPointerDown frameEventKind = iota
	frameEventPointerUp
	frameEventBlur
	frameEventKeyPress
	frameEventKeyRelease
	frameEventComposition
	frameEventText
)

// frameEvent is one of a frame's discrete input events; see
// frameInput.events.
type frameEvent struct {
	kind           frameEventKind
	pos            Point       // where the pointer was, for a press or release of a button
	button         MouseButton // which button
	fromTouch      bool        // a press or release a touch made
	key            KeyboardKey // which key, for a key's press or release
	mods           Mods        // the modifiers held as it happened, the event's own included
	consumedByIME  bool        // the platform's input method consumed the key press
	imeInputSource bool        // KeyEvent.IMEInputSource
	text           string      // the composition's text, or the text committed
	start, end     int         // the selection within a composition's text, in bytes
	done           bool        // the composition ended
	replacement    *TextRange  // surrounding text the composition or the text replaces, nil for none
	replacedText   string      // main-thread substring covered by replacement for stale-context guard
	seq            uint64      // the platform's IME sequence number, 0 where it stamps none
}

// keyboardEvent reports whether e is a key's or the input method's: one
// that goes to the focused widget.
func (e *frameEvent) keyboardEvent() bool { return e.kind >= frameEventKeyPress }

// addKeyPress records a key press, with the modifiers m held.
func (f *frameInput) addKeyPress(k KeyboardKey, m Mods, consumedByIME, imeInputSource bool) {
	f.keys = append(f.keys, k)
	f.events = append(f.events, frameEvent{kind: frameEventKeyPress, key: k, mods: m, consumedByIME: consumedByIME, imeInputSource: imeInputSource})
}

// addKeyRelease records a key let go of, with the modifiers m still held.
func (f *frameInput) addKeyRelease(k KeyboardKey, m Mods, imeInputSource bool) {
	f.released = append(f.released, k)
	f.events = append(f.events, frameEvent{kind: frameEventKeyRelease, key: k, mods: m, imeInputSource: imeInputSource})
}

// addButton records a button going down or up at pos.
func (f *frameInput) addButton(b MouseButton, pressed bool, pos Point, m Mods) {
	kind := frameEventPointerUp
	if pressed {
		kind = frameEventPointerDown
		f.down = append(f.down, b)
	} else {
		f.up = append(f.up, b)
	}
	f.events = append(f.events, frameEvent{kind: kind, pos: pos, button: b, mods: m})
}

// composed reports whether the frame holds a composition event.
func (f *frameInput) composed() bool {
	for i := range f.events {
		if f.events[i].kind == frameEventComposition {
			return true
		}
	}
	return false
}

// normalizeFrameInput makes the events of a frame given by its summary
// alone, as a Probe gives one: the presses, the key presses, the text, the
// key releases and the releases, in that order, at the frame's position
// and with its modifiers. dst is reused when large enough to avoid per-frame
// allocations on typical 1-4 event frames.
func normalizeFrameInput(f *frameInput, dst []frameEvent) []frameEvent {
	if f.events != nil {
		return dst
	}
	n := len(f.down) + len(f.keys) + len(f.released) + len(f.up)
	if f.text != "" {
		n++
	}
	if n == 0 {
		return dst
	}
	events := dst[:0]
	if cap(events) < n {
		events = make([]frameEvent, 0, n)
	}
	for _, b := range f.down {
		events = append(events, frameEvent{kind: frameEventPointerDown, pos: f.pos, button: b, mods: f.mods, fromTouch: f.touch})
	}
	for _, k := range f.keys {
		events = append(events, frameEvent{kind: frameEventKeyPress, key: k, mods: f.mods})
	}
	if f.text != "" {
		events = append(events, frameEvent{kind: frameEventText, text: f.text, mods: f.mods})
	}
	for _, k := range f.released {
		events = append(events, frameEvent{kind: frameEventKeyRelease, key: k, mods: f.mods})
	}
	for _, b := range f.up {
		events = append(events, frameEvent{kind: frameEventPointerUp, pos: f.pos, button: b, mods: f.mods, fromTouch: f.touch})
	}
	f.events = events
	return events
}

// dropPointerEdges forgets the frame's presses and releases of buttons, as
// a touch that pans makes no tap.
func (f *frameInput) dropPointerEdges() {
	f.down, f.up = nil, nil
	f.events = withoutPointerEdges(f.events, false)
}

// touchEdges puts the presses and releases a touch made, which touchInput
// left in down and up, in place of the mouse's: the touch's press goes
// first, its release last.
func (f *frameInput) touchEdges() {
	events := make([]frameEvent, 0, len(f.events)+len(f.down)+len(f.up))
	for _, b := range f.down {
		events = append(events, frameEvent{kind: frameEventPointerDown, pos: f.pos, button: b, mods: f.mods, fromTouch: true})
	}
	events = append(events, withoutPointerEdges(f.events, true)...)
	for _, b := range f.up {
		events = append(events, frameEvent{kind: frameEventPointerUp, pos: f.pos, button: b, mods: f.mods, fromTouch: true})
	}
	f.events = events
}

// withoutPointerEdges returns events less the presses and releases of
// buttons, or only less the mouse's when keepTouch is set, copying only once
// one is dropped.
func withoutPointerEdges(events []frameEvent, keepTouch bool) []frameEvent {
	out, copied := events, false
	for i := range events {
		e := &events[i]
		drop := (e.kind == frameEventPointerDown || e.kind == frameEventPointerUp) && !(keepTouch && e.fromTouch)
		switch {
		case drop && !copied:
			out, copied = slices.Clone(events[:i]), true
		case !drop && copied:
			out = append(out, *e)
		}
	}
	return out
}

// inputState routes frameInput to the regions painted last frame. Capture
// follows the handler through movement and clipping, or a replacement
// through hit identity and adoption. See refreshPress.
type inputState struct {
	// touched are the regions, in the window's coordinates, pointer events
	// were handed to since takeTouched; touchedUnplaced, that one was under
	// a Transform or a shape clip, where it cannot be placed.
	touched         []Rect
	touchedBy       []uintptr // the HandlePointer of the handler behind each of touched
	touchedUnplaced bool
	// lastMove is where the last frame's move was, and moved whether this
	// frame's is elsewhere; movedOnce, that there was one.
	lastMove         Point
	moved, movedOnce bool
	// regionsGen bumps on each painted region refresh; together with the slice
	// header (base, len) and pointer/mods snapshot, it lets updateHover and
	// updateCursor skip full O(N) region scans on still and keystroke frames.
	regionsGen       uint64
	hoverGen         uint64
	hoverBase        *hitRegion
	hoverLen         int
	hoverPos         Point
	hoverMods        Mods
	hoverCacheValid  bool
	hoverIsolated    bool
	cursorGen        uint64
	cursorBase       *hitRegion
	cursorLen        int
	cursorPos        Point
	cursorCacheValid bool
	// eventBuf is reused by normalizeFrameInput so frames built from summary
	// fields avoid per-frame slice allocations.
	eventBuf    []frameEvent
	eventInline [4]frameEvent

	regions   []hitRegion
	observers []inputObserver
	// ix is what is known of regions without scanning them again.
	ix regionIndex
	// Lazy handler->topmost region maps reused across frames when len(regions) > 32.
	regionKeyMap map[any]int
	regionPtrMap map[any]int
	// Lazy order-preserving 2D BVH over regions when len(regions) >= regionBVHThreshold.
	regionBVH bvh.OrderedIndex
	// Lazy secondary indexes over regions, rebuilt at most once per paint.
	revealerIdx  []int32
	keyRegionIdx []int32
	// offeredGen has, by region, the epoch of the last event its within
	// handlers were offered, and offerEpoch that of the event being sent;
	// see beginOfferEpoch and offerWithin.
	offeredGen []uint32
	offerEpoch uint32

	// These are copies: regions is rebuilt every frame in a reused buffer,
	// so a pointer into it would soon describe a different region.
	pressed             *hitRegion
	pressedBtn          MouseButton
	groupLinks          []groupLink // enclosing groups of the last whole paint
	pressParents        []any       // enclosing groups of the capture, innermost first
	pressPainted        bool        // registered in the last whole paint, even outside a clip
	pressClipped        bool        // still mounted, but has no hit region
	pressBlocked        bool        // a modal scrim was painted over the capture
	scrims              []any       // owners in the last whole paint
	pressAllowedScrims  []any       // opened by the captured down
	openingPress        bool        // through settle and first paint
	canceledBtns        uint8       // consume one late physical release per canceled button
	dispatchingLeftDown bool        // true while PointerDown for MouseButtonLeft is in flight
	pressStolen         bool        // true if a PointerDown handler handed the press to an OS drag
	focused             *hitRegion
	// The slot focused is kept in: it is kept again every frame, which a
	// slot does without allocating.
	focusSlot regionSlot
	// hover is the hover path, the hot region first and the regions around
	// it that claimed the move after it; hoverAt is the buffer this frame's
	// is found in, as indices into regions. See updateHover.
	hover   regionPath
	hoverAt []int32
	// withins are the handlers of the HitWithin regions of regions, by
	// index; see withinOf.
	withins []withinEntry
	// focusWithin is the focus path: the regions with a FocusWithinHandler
	// on the focused region's chain, the innermost first; focusAt is the
	// buffer this frame's is found in. See updateFocusWithin.
	focusWithin withinPath
	focusAt     []int32

	focusVisible bool        // focused moved there with the keyboard
	pointerLast  bool        // the last press was a pointer's, not a key's
	focusGen     uint64      // incremented on every focus transition to guard re-entrancy
	cursor       CursorShape // what the hovered region asked for
	dragTarget   *hitRegion  // the region files are being dragged over
	drag         *appDrag    // a drag inside the app; see drag.go
	// latched is, per axis, x then y, the region that took the trackpad
	// gesture under way, kept in latch; lifted, that the fingers of the
	// last gesture lifted. See sendGesture.
	latch       [2]regionSlot
	latched     [2]*hitRegion
	lifted      bool
	touchPan    kinetics.Pan
	touchScroll *hitRegion // what took the pan
	touchMotion touchMotion

	shortcuts         listenerList[func(KeyEvent) bool] // Host.OnKey handlers, tried before the focused widget
	chords            []*ShortcutHandle                 // Host.Shortcut handlers
	dispatchingChords bool                              // true while runChords iterates chords
	appChords         *listenerList[*ShortcutHandle]    // App.Shortcut handlers shared across windows
	painted           []paintedShortcut                 // Canvas.Shortcut handlers, from the last paint
	escapes           []paintedEscape                   // Canvas.OnEscape handlers, from the last paint
	drops             listenerList[func(DropEvent)]     // Host.OnDrop handlers, for drops no region took
	pendingFocus      KeyHandler                        // queued by RequestFocus during input dispatch

	// ime ties the platform's input method to the focused widget.
	ime imeRoute
	// ticked is the focused handler whose tick ran last in this frame's
	// dispatch, and tickConsumed what that tick returned: a TickHandler is
	// ticked as the frame begins and again whenever focus moves to it in
	// the middle of the frame's events.
	ticked       KeyHandler
	tickConsumed bool
	// deferred are the events of the last frame that followed a
	// RequestFocus whose target was still to be painted: the keys and text
	// meant for it wait for the next frame rather than reach the widget
	// focused before it.
	deferred []frameEvent

	// A focus trap: while regions of a scope exist, Tab cycles within them
	// and an unconsumed Escape goes to the scope. trapStack remembers each
	// active scope and where focus was when it appeared, so nested modals
	// restore focus to the outer modal's opener on Escape.
	trap      any
	trapStack []trapEntry
}

type trapEntry struct {
	owner any
	ret   *hitRegion
}

// dispatch turns one frame's raw input into handler calls. What is under
// the pointer is settled first, then the frame's discrete events run one by
// one in the order they arrived -- presses and releases of the buttons and
// the keys, compositions and committed text -- each with the modifiers held
// as it happened, so that a click or a Tab that moves focus hands what
// follows it, and only that, to the widget it moved focus to.
func (in *inputState) dispatch(f frameInput) {
	if f.events == nil {
		dst := in.eventBuf
		if cap(dst) < len(in.eventInline) {
			dst = in.eventInline[:0]
		}
		used := normalizeFrameInput(&f, dst)
		if cap(used) > len(in.eventInline) && cap(used) > cap(in.eventBuf) {
			in.eventBuf = used[:0]
		}
		if len(used) > 0 {
			defer clear(used)
		}
	}
	if len(in.deferred) > 0 {
		f.events = append(in.deferred, f.events...)
		in.deferred = nil
	}
	loop := runningLoop()
	w := loop.world()
	prevMods := w.mods
	w.mods = f.mods
	defer func() { w.mods = prevMods }()
	defer in.markBusyGroups(w)
	in.ime.beginDispatch()
	in.updateTrap()
	if in.needsPressCancel() {
		in.cancelPress(f.pos, f.mods)
		if loop != nil && loop.closed {
			return
		}
	}
	in.notifyObservers(f)
	hoverPos := in.hoverStart(&f)
	in.updateHover(frameInput{pos: hoverPos, mods: f.mods})
	if loop != nil && loop.closed {
		return
	}
	in.updateCursor(hoverPos)
	in.updateDrag(f)
	in.panTouch(&f)
	hasDown, hasUp := false, false
	last := -1
	for i := range f.events {
		switch f.events[i].kind {
		case frameEventPointerDown:
			hasDown, last = true, i
		case frameEventPointerUp, frameEventBlur:
			hasUp, last = true, i
		}
	}
	if hasDown {
		in.unlatch() // a press ends a gesture
	}
	if in.pressed != nil && !in.pressClipped && !hasDown && !hasUp {
		if cur := in.findPointer(in.pressed); cur != nil {
			in.deliver(cur, PointerEvent{Kind: PointerDrag, Pos: f.pos, Button: in.pressedBtn, Mods: f.mods})
		}
	}
	// The focused widget's tick runs before the frame's events: it is where
	// an editor takes the platform's input method, which the events then
	// reach.
	in.ticked, in.tickConsumed = nil, false
	if cur := in.settleFocus(); cur != nil {
		in.tick(cur)
	}
	if last < 0 {
		in.updateAppDrag(f)
	}
	if loop != nil && loop.closed {
		return
	}
	awaiting := false
	for i := 0; i < len(f.events); i++ {
		ev := &f.events[i]
		if awaiting && ev.keyboardEvent() {
			in.deferred = append(in.deferred, *ev)
			continue
		}
		w.mods = ev.mods
		switch ev.kind {
		case frameEventPointerDown:
			in.pointerDown(ev)
		case frameEventPointerUp:
			in.pointerUp(ev)
		case frameEventBlur:
			in.cancelPress(ev.pos, ev.mods)
		case frameEventKeyPress:
			in.keyPress(ev)
		case frameEventKeyRelease:
			in.keyRelease(ev)
		case frameEventComposition, frameEventText:
			if !mergedIntoText(f.events, i) {
				in.imeEvent(ev, deletedByKey(f.events, i))
			}
		}
		w.mods = f.mods
		// A handler can close its window. The rest of the batch still
		// targets the regions of the tree that was just disposed.
		if loop != nil && loop.closed {
			return
		}
		if (ev.kind == frameEventPointerDown && hoverPos != f.pos) || (in.hoverIsolated && in.pressed == nil) {
			// Finish a batched move after Down, or restore hover after Up
			// even if no further frame or pointer move is coming.
			hoverPos = f.pos
			in.updateHover(f)
			if loop != nil && loop.closed {
				return
			}
			in.updateCursor(f.pos)
		}
		if i == last {
			in.updateAppDrag(f)
		}
		if in.settleEvent() {
			awaiting = true
		}
	}
	in.dispatchWheel(f)
	if len(f.drop) > 0 {
		in.dispatchDrop(f)
	}
	in.applyPendingFocus()
}

// settleFocus finds the focused region in this frame's regions as the frame
// begins, letting focus go when it is gone, and tells a widget rebuilt in
// its place that it has the focus now.
func (in *inputState) settleFocus() *hitRegion {
	if in.focused == nil {
		return nil
	}
	cur := in.findKeyRegion(in.focused)
	if cur == nil {
		in.setFocus(nil)
		return nil
	}
	if prev := in.focused.key; !xutil.Same(prev, cur.key) {
		// The tree was rebuilt: the region is the same, the widget new.
		// An Adopter already took the old one's state over during paint;
		// anything else is told it has focus now.
		if _, ok := cur.key.(Adopter); !ok {
			RepaintAll()
			cur.key.HandleKey(KeyEvent{Kind: KeyFocus})
		}
	}
	in.focused = in.focusSlot.keep(cur)
	// A rebuild may have painted the focused widget under other regions.
	in.updateFocusWithin(cur)
	return cur
}

// focusedRegion returns the focused region of this frame's, or nil.
func (in *inputState) focusedRegion() *hitRegion {
	if in.focused == nil {
		return nil
	}
	return in.findKeyRegion(in.focused)
}

// tick runs the focused region's tick, if its handler has one.
func (in *inputState) tick(cur *hitRegion) {
	in.ticked, in.tickConsumed = cur.key, false
	if th, ok := cur.key.(TickHandler); ok {
		in.tickConsumed = in.ime.tick(cur.key, th)
	}
}

// withheld reports whether h, the focused handler, ticked this frame and
// its tick reported the frame's input taken: an IME of its own, as SetIME
// installs, took the keys and the text.
func (in *inputState) withheld(h KeyHandler) bool {
	return in.tickConsumed && xutil.Same(h, in.ticked)
}

// settleEvent runs after each of a frame's events: a RequestFocus the event
// made moves focus at once when its target is painted, and a widget focus
// moved to is ticked, so that it takes the input method before the next
// event. It reports whether a RequestFocus waits for its target to be
// painted.
func (in *inputState) settleEvent() (awaiting bool) {
	awaiting = in.applyPendingFocusNow()
	switch cur := in.focusedRegion(); {
	case cur == nil:
		in.ticked, in.tickConsumed = nil, false
	case !xutil.Same(cur.key, in.ticked):
		in.tick(cur)
	}
	return awaiting
}

// mergedIntoText reports whether events[i] is the empty ending of a
// composition the text that follows it commits: the text clears the
// composition as it commits it, in one edit, which the ending would
// otherwise have begun by dropping what the composition replaced.
func mergedIntoText(events []frameEvent, i int) bool {
	e := &events[i]
	return e.kind == frameEventComposition && e.text == "" && e.done && e.replacement == nil &&
		i+1 < len(events) && events[i+1].kind == frameEventText
}

// deletedByKey reports whether events[i] is the empty ending of a
// composition that a deleting key the input method consumed made: the key
// follows what it made in an ordered stream. Such an ending removes what
// the composition replaced, where one with no such key, a cancel or a
// reset, leaves it.
func deletedByKey(events []frameEvent, i int) bool {
	e := &events[i]
	if e.kind != frameEventComposition || e.text != "" || !e.done || i+1 >= len(events) {
		return false
	}
	next := &events[i+1]
	return next.kind == frameEventKeyPress && next.consumedByIME && (next.key == KeyBackspace || next.key == KeyDelete)
}

// needsPressCancel also schedules a dispatch when the pointer is still.
func (in *inputState) needsPressCancel() bool {
	return in.pressed != nil && (!in.pressPainted || in.pressBlocked)
}

// pointerDown sends a press: the first region to take one holds the press,
// a press with the left button may pick up a drag, and focus moves to the
// region under it.
func (in *inputState) pointerDown(ev *frameEvent) {
	in.pointerLast = true
	in.canceledBtns &^= 1 << uint(ev.button)
	pe := PointerEvent{Kind: PointerDown, Pos: ev.pos, Button: ev.button, Mods: ev.mods}
	prevLeft := in.dispatchingLeftDown
	prevStolen := in.pressStolen
	in.dispatchingLeftDown = ev.button == MouseButtonLeft
	in.pressStolen = false
	if in.pressed == nil {
		in.openingPress = true
	}
	pressedIdx := in.sendAt(pe)
	var pressed *hitRegion
	if pressedIdx >= 0 {
		pressed = &in.regions[pressedIdx]
	}
	stolen := in.pressStolen
	in.dispatchingLeftDown = prevLeft
	in.pressStolen = prevStolen
	if !stolen && in.pressed == nil {
		if ev.button == MouseButtonLeft {
			in.pressDrag(ev.pos, pressed)
		}
		in.rememberPressParents(pressed)
		in.pressed, in.pressedBtn = keep(pressed), ev.button
		in.pressPainted, in.pressClipped, in.pressBlocked = pressed != nil, false, false
	}
	if in.pressed == nil {
		in.openingPress = false
	}
	in.setFocus(in.focusTargetAt(ev.pos, pressedIdx))
}

// pointerUp sends a release: of the button pressed, to the region holding
// the press, with a tap when it landed back inside it, and any other to the
// region under the pointer.
func (in *inputState) pointerUp(ev *frameEvent) {
	if mask := uint8(1 << uint(ev.button)); in.canceledBtns&mask != 0 {
		in.canceledBtns &^= mask
		return
	}
	pe := PointerEvent{Kind: PointerUp, Pos: ev.pos, Button: ev.button, Mods: ev.mods}
	p := in.pressed
	if p == nil || ev.button != in.pressedBtn {
		in.send(pe)
		return
	}
	in.endPress()
	if in.pressClipped {
		// Still held, but no visible area can take a tap.
		in.deliver(p, pe)
	} else if cur := in.findPointer(p); cur != nil {
		in.deliver(cur, pe)
		if cur.contains(ev.pos) {
			in.deliver(cur, PointerEvent{Kind: PointerTap, Pos: ev.pos, Button: ev.button, Mods: ev.mods})
		}
	}
}

// keyRelease tells the focused handler of a key let go of, when it asks to
// be told; it is told even when its tick took the presses, so a key it saw
// pressed is not left held.
func (in *inputState) keyRelease(ev *frameEvent) {
	if cur := in.focusedRegion(); cur != nil {
		if rh, ok := cur.key.(KeyReleaseHandler); ok {
			rh.HandleKeyRelease(KeyEvent{Kind: KeyRelease, Key: ev.key, Mods: ev.mods, IMEInputSource: ev.imeInputSource})
		}
	}
}

// imeEvent hands a composition or committed text to the focused widget:
// to the IME it holds the platform's input method with, or, for text and a
// widget holding none, as KeyText.
func (in *inputState) imeEvent(ev *frameEvent, deleted bool) {
	in.ime.noteSeq(ev.seq)
	cur := in.focusedRegion()
	if cur == nil {
		return
	}
	if in.ime.ownedBy(cur.key) && in.ime.deliver(ev, deleted) {
		return
	}
	if ev.kind != frameEventText || ev.text == "" || in.withheld(cur.key) {
		return
	}
	cur.key.HandleKey(KeyEvent{Kind: KeyText, Text: ev.text})
}

// CurrentMods returns the modifier keys held during the input event currently
// being dispatched on the UI thread (such as inside a Button, Tap, MenuItem or
// Shortcut callback), or zero Mods outside input dispatch.
func CurrentMods() Mods { return activeWorld().mods }

// MoveFocus steps keyboard focus forward (dir >= 0) or backward (dir < 0)
// through the tab stops painted in the active focus scope, revealing the newly
// focused control and marking focus visible. Outside a running loop it has no
// effect.
func MoveFocus(dir int) {
	l := runningLoop()
	if l == nil {
		return
	}
	step := 1
	if dir < 0 {
		step = -1
	}
	l.input.moveFocus(step)
}

// RequestFocus asks the active window or probe to move keyboard focus to h.
// Called inside an input handler, it runs after the event being handled
// finishes routing, so a press's own hit-test does not overwrite it, and
// before the frame's next event; if h has not been painted yet (for example,
// a control mounting in response to the event), the request waits for the
// next paint pass, and the keys and text that follow in the frame wait with
// it rather than reach the widget focused before. Focus moved after a press of
// the pointer shows no focus ring, as in browsers.
func RequestFocus(h KeyHandler) {
	if h == nil {
		return
	}
	l := runningLoop()
	if l == nil {
		return
	}
	l.input.pendingFocus = h
	l.canvas.fs().focusRequest = h
	RepaintAll()
	if l.wake != nil {
		l.wake()
	}
}

// dispatchOver offers f to the inspector (LayerInspector) and then any user
// CanvasOverlay before the widgets, unless a widget holds a press or an in-app
// drag is active, so that a drag that began in the app finishes there.
func (in *inputState) dispatchOver(inspector, user CanvasOverlay, f frameInput) {
	if in.pressed == nil && in.drag == nil {
		oi := overlayInput(f)
		if inspector != nil && inspector.Input(oi) {
			return
		}
		if user != nil && user.Input(oi) {
			return
		}
	}
	in.dispatch(f)
}

// cursorOver is the cursor at p: LayerInspector first, then user CanvasOverlay,
// else what the widgets asked for.
func (in *inputState) cursorOver(inspector, user CanvasOverlay, p Point) CursorShape {
	if in.pressed == nil {
		if inspector != nil {
			if shape, ok := inspector.Cursor(p); ok {
				return shape
			}
		}
		if user != nil {
			if shape, ok := user.Cursor(p); ok {
				return shape
			}
		}
	}
	return in.cursor
}

// markBusyGroups records the groups holding focus or a pointer capture after
// this dispatch, so EachKeyed.Retain leaves them be.
func (in *inputState) markBusyGroups(w *world) {
	busy := w.busy
	clear(busy)
	for _, parent := range in.pressParents {
		if isHashable(parent) {
			busy[parent] = true
		}
	}
	for _, r := range []*hitRegion{in.focused, in.pressed, in.touchMotion.target} {
		if r != nil && r.group != nil && isHashable(r.group) {
			busy[r.group] = true
		}
	}
}

// notifyObservers tells the regions watching for input that some arrived
// inside them, or reached the widget that has focus. A trap in front of an
// observer hides the input from it.
func (in *inputState) notifyObservers(f frameInput) {
	if len(in.observers) == 0 {
		return
	}
	scope := in.activeScope()
	for _, observer := range in.observers {
		if scope != nil && !sameScope(observer.scope, scope) {
			continue
		}
		pointer := f.scrolled() && observer.rect.Contains(f.pos)
		if !pointer {
			for i := range f.events {
				if f.events[i].kind == frameEventPointerDown && observer.rect.Contains(f.events[i].pos) {
					pointer = true
					break
				}
			}
		}
		keyboard := (len(f.keys) > 0 || f.text != "" || f.composed()) && in.focused != nil && !observer.rect.Intersect(in.focused.rect).Empty()
		if pointer || keyboard {
			observer.notify()
		}
	}
}

// updateDrag moves the drag target to the topmost region taking DragOver,
// sending the exit to the old one first. With no drag it only sends the
// exit, which is how a drop or an abandoned drag ends the target's hover.
func (in *inputState) updateDrag(f frameInput) {
	var now *hitRegion
	if f.drag {
		over := DragEvent{Kind: DragOver, Pos: f.dragAt}
		now = in.topmostAt(over.Pos, regionMaskPointer, func(r *hitRegion) bool {
			h, ok := r.pointer.(DragHandler)
			return ok && h.HandleDrag(DragEvent{Kind: over.Kind, Pos: r.at(over.Pos)})
		})
	}
	if in.dragTarget != nil && !in.continues(now, in.dragTarget) {
		in.dragTarget.pointer.(DragHandler).HandleDrag(DragEvent{Kind: DragExit, Pos: in.dragTarget.at(f.dragAt)})
	}
	in.dragTarget = keep(now)
}

// updateCursor picks the shape of the topmost region at pos asking for
// one. A region that asks for the default arrow is asking too: under the
// pointer it keeps the shape of a region beneath it, a text field's I-beam
// under a menu say, from showing through.
func (in *inputState) updateCursor(pos Point) {
	if in.isIsolatingHover() {
		in.cursor, in.cursorCacheValid = in.pressed.cursor, false
		return
	}
	if !in.index().cursors {
		in.cursor = CursorShapeDefault
		in.cursorCacheValid = false
		return
	}
	base := in.regionsBase()
	if in.cursorCacheValid && pos == in.cursorPos &&
		in.cursorGen == in.regionsGen && in.cursorBase == base && in.cursorLen == len(in.regions) {
		return
	}
	in.cursor = CursorShapeDefault
	if r := in.topmostAt(pos, regionMaskShaped, func(r *hitRegion) bool { return r.shaped }); r != nil {
		in.cursor = r.cursor
	}
	in.cursorCacheValid = true
	in.cursorPos = pos
	in.cursorGen = in.regionsGen
	in.cursorBase = base
	in.cursorLen = len(in.regions)
}

// dispatchWheel sends this frame's wheel and trackpad scrolls. A wheel's
// notches and a trackpad's pixels go as scrolls of their own; a gesture's
// lift, which moves nothing, goes as the trackpad's.
func (in *inputState) dispatchWheel(f frameInput) {
	lifted := f.phase == ScrollPhaseEnded || f.phase == ScrollPhaseMomentumEnded
	momentum := f.phase == ScrollPhaseMomentum || f.phase == ScrollPhaseMomentumEnded
	in.gesture(f.phase)
	if f.wheel != (Point{}) {
		wheelBy := f.wheelBy
		if f.wheel.X == 0 {
			wheelBy.X = 0
		}
		if f.wheel.Y == 0 {
			wheelBy.Y = 0
		}
		in.sendScroll(PointerEvent{Kind: PointerScroll, Pos: f.pos, Scroll: f.wheel, scrollBy: wheelBy, ScrollStep: wheelBy != (Point{}), Mods: f.mods, ScrollMomentum: momentum, ScrollPhase: f.phase})
	}
	if f.wheelPx != (Point{}) || lifted && f.wheel == (Point{}) {
		in.sendScroll(PointerEvent{Kind: PointerScroll, Pos: f.pos, Scroll: f.wheelPx, ScrollPixels: true, Mods: f.mods, ScrollMomentum: momentum, ScrollPhase: f.phase})
	}
	if f.phase == ScrollPhaseMomentumEnded {
		in.unlatch()
	}
}

// sendScroll sends a wheel's or a trackpad's scroll. One that moves along
// both axes goes as two, an axis each, so that each finds the view that
// scrolls its way: a diagonal swipe over a vertical list inside a
// horizontal one moves both, where a single event would stop at the first
// to use either part of it.
//
// A trackpad's gesture stays, an axis each, with the view that took it as
// it began: see sendGesture.
func (in *inputState) sendScroll(ev PointerEvent) {
	if ev.Scroll.X == 0 || ev.Scroll.Y == 0 {
		in.sendGesture(ev)
		return
	}
	x, y := ev, ev
	x.Scroll.Y, x.scrollBy.Y = 0, 0
	y.Scroll.X, y.scrollBy.X = 0, 0
	if !ev.ScrollPixels {
		x.ScrollStep = x.scrollBy != (Point{})
		y.ScrollStep = y.scrollBy != (Point{})
	}
	in.sendGesture(x)
	in.sendGesture(y)
}

// deliver hands ev to r as handle does, noting where: a widget a pointer
// event reached may look otherwise with no signal written, as a button
// pressed or hovered does, and the frame paints its region again.
//
// A move is handed to the regions under the pointer every frame, moved or
// not, and passes through those that do not claim it: only one claimed
// after the pointer moved can have changed.
//
// A handler that calls NoRepaint as it handles the event says it changed
// nothing it shows, and its region is left as it was.
func (in *inputState) deliver(r *hitRegion, ev PointerEvent) bool {
	w := activeWorld()
	w.noRepaint = false
	took := r.handle(ev)
	quiet := w.noRepaint
	w.noRepaint = false
	if quiet || (ev.Kind == PointerMove || ev.Kind == PointerDrag) && (!took || !in.moved) {
		return took
	}
	in.touch(r)
	return took
}

// touch notes that an event reached r, for the frame to paint it again.
func (in *inputState) touch(r *hitRegion) {
	if r.space != nil {
		in.touchedUnplaced = true
	} else {
		in.touched = append(in.touched, r.rect)
		in.touchedBy = append(in.touchedBy, handlerSite(r.pointer))
	}
}

// RepaintAll has the frame that follows the input being handled paint the
// whole window, rather than only the regions the input reached. A handler
// calls it when what it did changes how widgets look with no signal
// written, and beyond the region the event was handed to: a click that
// clears a selection running through paragraphs it did not land in. Input
// calls it itself for every focus and blur it hands out. It counts the
// events handed to widgets in the active world, and a frame in which its
// world's count moved is painted whole: a window's frame is not painted
// whole for what a probe or an App on another goroutine handled meanwhile.
// Outside an input handler it has no effect.
func RepaintAll() { activeWorld().delivered++ }

// NoRepaint has the frame that follows a pointer event leave as it was the
// region of the handler handling it, which a claimed event otherwise has
// painted again: the handler calls it when what it did changed nothing it
// shows, as a canvas that claims every move over it does for one that hovers
// what it hovered already. Outside a pointer handler it has no effect.
func NoRepaint() { activeWorld().noRepaint = true }

// send offers ev to regions under it from the top down until one consumes it
// and returns that region, or nil. A press or a wheel is offered first to
// the within handlers around each region it reaches; see sendAt.
func (in *inputState) send(ev PointerEvent) *hitRegion {
	if i := in.sendAt(ev); i >= 0 {
		return &in.regions[i]
	}
	return nil
}

// takeTouched returns the regions pointer events reached since the last
// call, with the HandlePointer of the handler behind each, and false when
// one cannot be placed in the window.
func (in *inputState) takeTouched() ([]Rect, []uintptr, bool) {
	t, by, ok := in.touched, in.touchedBy, !in.touchedUnplaced
	in.touched, in.touchedBy, in.touchedUnplaced = in.touched[:0], in.touchedBy[:0], false
	return t, by, ok
}

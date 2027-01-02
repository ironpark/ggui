package ggui

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
)

// nativeInput bridges ggui's focus, keyboard and pointer routing to a native
// view. It is the handler of the slot's hit region: always its key handler,
// so that Tab and a click focus the view, and its pointer handler when the
// view takes its pointer from ggui (nativePointerTaker). Everything but
// inFlight belongs to the UI goroutine.
type nativeInput struct {
	host     *nativeHost
	inFlight atomic.Bool

	origin     Point             // the slot's corner, in the coordinates pointer events arrive in
	ptrSink    nativePointerSink // the sink current pointer state belongs to
	keyTgt     nativeKeySink     // the sink current held keys belong to
	buttons    uint8             // the buttons held, as nativeButton masks
	captureBtn nativeButton      // button captured by ggui for outside-slot release tracking
	at         Point             // the last position forwarded, in the view
	hasAt      bool
	hover      bool // ggui has the pointer over the slot
	inside     bool // the view was told the pointer is over it
	click      nativeClick
	held       []KeyboardKey // the keys forwarded down and not yet up
}

// clock is the time click counting and input timestamps go by: time.Now,
// or a test's.
func (h *nativeHost) clock() time.Time {
	if h.now != nil {
		return h.now()
	}
	return time.Now()
}

// currentInputWindow returns the *Window whose frameLoop is currently running,
// or nil outside a window loop.
func currentInputWindow() *Window {
	l := runningLoop()
	if l == nil {
		return nil
	}
	w, _ := l.host.(*Window)
	return w
}

// outlived reports whether the window whose input is being delivered has lost
// the view to another one, and still has the region of its last frame.
func (h *nativeInput) outlived() bool {
	w := currentInputWindow()
	if w == nil {
		return false
	}
	owner, _ := h.host.owners()
	return owner != nil && owner != w
}

func (h *nativeInput) resetPointer() {
	h.ptrSink = nil
	h.buttons = 0
	h.captureBtn = nativeButtonNone
	h.at = Point{}
	h.hasAt = false
	h.hover = false
	h.inside = false
	h.click = nativeClick{}
}

func (h *nativeInput) resetInput() {
	h.resetPointer()
	h.keyTgt = nil
	h.held = h.held[:0]
}

// leavePointer releases any buttons still held and reports the pointer
// leaving to the sink it was over, before the view leaves a window, so that
// it starts clean in the next.
func (h *nativeInput) leavePointer() {
	ps := h.ptrSink
	if ps != nil && h.inside {
		ts := h.timeMS()
		for _, btn := range [...]nativeButton{nativeButtonLeft, nativeButtonMiddle, nativeButtonRight} {
			if h.buttons&btn.mask() != 0 {
				h.buttons &^= btn.mask()
				ps.sendPointer(nativePointer{
					kind:       nativePointerUp,
					x:          h.at.X,
					y:          h.at.Y,
					button:     btn,
					buttons:    h.buttons,
					clickCount: 1,
					timeMS:     ts,
				})
			}
		}
		ps.sendPointer(nativePointer{kind: nativePointerLeave, x: h.at.X, y: h.at.Y, timeMS: ts})
	}
	h.resetPointer()
}

// nativeClick counts the presses of a multiple click: the same button, soon
// after the last and close to it.
type nativeClick struct {
	button nativeButton
	at     time.Time
	pos    Point
	count  int
}

// What makes a press the next of a multiple click, as the platforms' own
// defaults have it.
const (
	nativeClickInterval = 500 * time.Millisecond
	nativeClickSlop     = 4.0
)

// nativeInputEpoch is what the timestamps of forwarded input count from.
var nativeInputEpoch = time.Now()

func (h *nativeInput) timeMS() uint32 {
	return uint32(h.host.clock().Sub(nativeInputEpoch).Milliseconds())
}

func (h *nativeInput) HandleKey(ev KeyEvent) {
	if !h.inFlight.CompareAndSwap(false, true) {
		return
	}
	defer h.inFlight.Store(false)
	switch ev.Kind {
	case KeyFocus:
		if h.outlived() {
			return
		}
		if w := currentInputWindow(); w != nil && !h.host.leasedTo(w) {
			return
		}
		if !reactive.Peek(h.host.focused) {
			h.host.setViewFocused(true)
		}
		h.noteFocus(true)
	case KeyBlur:
		if h.outlived() {
			return // the view, and its focus, are another window's
		}
		h.releaseKeys()
		h.host.setViewFocused(false)
		h.noteFocus(false)
	case KeyPress:
		if h.outlived() {
			return
		}
		ks := h.host.keySink(currentInputWindow())
		if ks == nil || h.hostTakes(ev) {
			return
		}
		if h.keyTgt != ks {
			h.held = h.held[:0]
			h.keyTgt = ks
		}
		repeat := slices.Contains(h.held, ev.Key)
		if !repeat {
			h.held = append(h.held, ev.Key)
		}
		ks.sendKey(nativeKey{key: ev.Key, mods: ev.Mods, pressed: true, repeat: repeat, timeMS: h.timeMS()})
	case KeyText:
		if h.outlived() {
			return
		}
		if ks := h.host.keySink(currentInputWindow()); ks != nil && ev.Text != "" {
			ks.sendText(ev.Text)
		}
	}
}

// noteFocus reports ggui's focus as the view's own when it shows as a
// texture: the OS has no focus of it to report (nativeLease.focusChanged).
func (h *nativeInput) noteFocus(focused bool) {
	if h.host.lastMode() == nativeTexture {
		h.host.setFocusedState(focused)
	}
}

// HandleKeyRelease forwards the release of a key whose press was forwarded.
func (h *nativeInput) HandleKeyRelease(ev KeyEvent) {
	if h.outlived() {
		return
	}
	w := currentInputWindow()
	ks := h.host.keySink(w)
	if w != nil && ks == nil {
		return
	}
	i := slices.Index(h.held, ev.Key)
	if i < 0 {
		return
	}
	h.held = slices.Delete(h.held, i, i+1)
	if ks != nil && ks == h.keyTgt {
		ks.sendKey(nativeKey{key: ev.Key, mods: ev.Mods, timeMS: h.timeMS()})
	}
}

// ConsumesKey reports that a key forwarded to the view is the view's: a
// bare-key shortcut does not also run, and Escape closes what the view has
// open rather than the dialog around it. The keys ggui takes ahead of the
// view are not forwarded and not consumed.
func (h *nativeInput) ConsumesKey(ev KeyEvent) bool {
	if ev.Kind != KeyPress || h.outlived() {
		return false
	}
	return h.host.keySink(currentInputWindow()) != nil && !h.hostTakes(ev)
}

// releaseKeys lets go, in the view, of every key it still holds down, as
// focus leaves it: the releases will go elsewhere.
func (h *nativeInput) releaseKeys() {
	if len(h.held) == 0 {
		return
	}
	ks := h.host.keySink(nil)
	for _, k := range h.held {
		if ks != nil && ks == h.keyTgt {
			ks.sendKey(nativeKey{key: k, timeMS: h.timeMS()})
		}
	}
	h.held = h.held[:0]
}

// hostTakes reports whether ev is a key ggui runs ahead of the view: the
// same rule a view asks its lease with takesKey.
func (h *nativeInput) hostTakes(ev KeyEvent) bool {
	w, _ := h.host.owners()
	return w != nil && w.ShortcutSnapshot().ShouldIntercept(ev.Key, ev.Mods)
}

func nativeButtonOf(b MouseButton) nativeButton {
	switch b {
	case MouseButtonLeft:
		return nativeButtonLeft
	case MouseButtonMiddle:
		return nativeButtonMiddle
	case MouseButtonRight:
		return nativeButtonRight
	}
	return nativeButtonNone
}

func (h *nativeInput) releaseButtonsExcept(keep nativeButton, pos Point, mods Mods, ts uint32, ps nativePointerSink) {
	for _, btn := range [...]nativeButton{nativeButtonLeft, nativeButtonMiddle, nativeButtonRight} {
		if btn == keep || h.buttons&btn.mask() == 0 {
			continue
		}
		h.buttons &^= btn.mask()
		ps.sendPointer(nativePointer{
			kind:       nativePointerUp,
			x:          pos.X,
			y:          pos.Y,
			button:     btn,
			buttons:    h.buttons,
			clickCount: 1,
			mods:       mods,
			timeMS:     ts,
		})
	}
}

// HandlePointer forwards what ggui's hit-testing routes to the slot, in the
// view's own coordinates. Only what reaches the region is forwarded, so
// whatever is painted over the slot occludes the view with nothing more to
// do, and a press the slot took is followed to its release wherever the
// pointer goes.
func (h *nativeInput) HandlePointer(ev PointerEvent) bool {
	if h.outlived() {
		return false
	}
	if ev.Kind == PointerCancel {
		// The native protocol has no cancel. Balance held buttons and
		// leave the original sink, even if it is no longer routed.
		h.leavePointer()
		return true
	}
	ps := h.host.pointerSink(currentInputWindow())
	if ps == nil {
		return false
	}
	if h.ptrSink != ps {
		h.resetPointer()
		h.ptrSink = ps
	}
	pos := Pt(ev.Pos.X-h.origin.X, ev.Pos.Y-h.origin.Y)
	in := nativePointer{x: pos.X, y: pos.Y, mods: ev.Mods, timeMS: h.timeMS()}
	// enter tells the view the pointer came over it, once, before anything
	// else it hears there: ggui reports a region's first move ahead of its
	// enter, and a press may come with neither.
	enter := func() bool {
		if h.inside {
			return false
		}
		h.inside = true
		h.at, h.hasAt = pos, true
		e := in
		e.kind, e.buttons = nativePointerEnter, h.buttons
		ps.sendPointer(e)
		return true
	}
	// leave tells the view the pointer left, from the last place it heard of.
	leave := func() {
		if !h.inside {
			return
		}
		h.inside = false
		l := nativePointer{kind: nativePointerLeave, x: h.at.X, y: h.at.Y, mods: ev.Mods, timeMS: in.timeMS}
		h.hasAt = false
		ps.sendPointer(l)
	}
	switch ev.Kind {
	case PointerEnter:
		h.hover = true
		enter()
		return true
	case PointerMove:
		h.hover = true
		// It comes every frame the pointer is over the slot, moved or not.
		if enter() || (h.hasAt && h.at == pos) {
			return true
		}
		in.kind = nativePointerMove
		h.at, h.hasAt = pos, true
	case PointerDrag:
		// And this every frame a button pressed in the slot stays down,
		// wherever the pointer is by then.
		if h.hasAt && h.at == pos {
			return true
		}
		in.kind = nativePointerMove
		h.at, h.hasAt = pos, true
	case PointerDown:
		enter()
		in.kind, in.button = nativePointerDown, nativeButtonOf(ev.Button)
		if h.captureBtn == nativeButtonNone && in.button != nativeButtonNone {
			if l := runningLoop(); l == nil || l.input.pressed == nil {
				h.captureBtn = in.button
			}
		}
		h.buttons |= in.button.mask()
		in.clickCount = h.click.press(in.button, pos, h.host.clock())
		h.at, h.hasAt = pos, true
	case PointerUp:
		in.kind, in.button = nativePointerUp, nativeButtonOf(ev.Button)
		mask := in.button.mask()
		if mask == 0 || h.buttons&mask == 0 {
			return true
		}
		if in.button == h.captureBtn {
			h.captureBtn = nativeButtonNone
		}
		h.buttons &^= mask
		h.at, h.hasAt = pos, true
		if in.button == h.click.button {
			in.clickCount = h.click.count
		} else {
			in.clickCount = 1
		}
		in.buttons = h.buttons
		ps.sendPointer(in)
		if !h.hover && (h.captureBtn == nativeButtonNone || h.buttons&h.captureBtn.mask() == 0) {
			h.releaseButtonsExcept(nativeButtonNone, pos, ev.Mods, in.timeMS, ps)
		}
		if h.buttons == 0 && !h.hover {
			// Released outside the slot: the leave that was held back.
			leave()
		}
		return true
	case PointerExit:
		h.hover = false
		// ggui captures at most one button outside the slot; release any
		// non-captured buttons on exit so releasing them outside cannot strand
		// h.buttons or suppress leave().
		keep := h.captureBtn
		if l := runningLoop(); l != nil {
			if l.input.pressed == nil || l.input.pressed.pointer != PointerHandler(h) {
				keep = nativeButtonNone
				h.captureBtn = nativeButtonNone
			} else if b := nativeButtonOf(l.input.pressedBtn); b != nativeButtonNone {
				keep = b
				h.captureBtn = b
			}
		}
		if h.buttons != 0 {
			h.releaseButtonsExcept(keep, h.at, ev.Mods, in.timeMS, ps)
		}
		// While a button pressed in the slot is down the view keeps the
		// pointer, as it would under the OS's capture: it hears the moves
		// outside, and of the pointer leaving once the button is up.
		if h.buttons == 0 {
			leave()
		}
		return true
	case PointerScroll:
		by := ev.ScrollBy()
		ps.sendWheel(nativeWheel{
			x: pos.X, y: pos.Y, dx: by.X, dy: by.Y,
			precise: ev.ScrollPixels, mods: ev.Mods, buttons: h.buttons, timeMS: in.timeMS,
		})
		return true
	default:
		// A tap is the press and the release the view has already heard.
		return true
	}
	in.buttons = h.buttons
	ps.sendPointer(in)
	return true
}

// press counts a press of button at pos and at now, and returns which of a
// multiple click it is.
func (k *nativeClick) press(button nativeButton, pos Point, now time.Time) int {
	dx, dy := pos.X-k.pos.X, pos.Y-k.pos.Y
	if k.count > 0 && button == k.button && now.Sub(k.at) <= nativeClickInterval &&
		dx*dx+dy*dy <= nativeClickSlop*nativeClickSlop {
		k.count++
	} else {
		k.count = 1
	}
	k.button, k.at, k.pos = button, now, pos
	return k.count
}

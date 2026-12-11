package ggui

import "github.com/ironpark/ggui/internal/xutil"

// imeRoute ties the platform's input method to the input routing of one
// window: which focused handler's tick holds it, so that the composition
// and text events of the frame's ordered stream go to it, and a key the
// input method consumed is kept from the bindings only while that handler
// still has the focus. The platform's half, imePlatform, differs by build:
// the desktop drives ggwd's ordered IME events directly, the browser keeps
// exp/textinput's hidden text area.
type imeRoute struct {
	// ticking is the focused handler whose HandleTick is running: an IME
	// that claims the platform's input method from inside it claims it for
	// that handler (see claim), which may be a widget wrapping the editor
	// whose IME it is, as InputOTP wraps a TextInput.
	ticking     KeyHandler
	tickClaimed bool
	// owner is the handler whose tick last claimed the input method.
	owner KeyHandler
	// dispatched is set while a frame's input has been dispatched and its
	// end not yet reached. A frame whose input was not dispatched (as one
	// an overlay took) leaves the input method as it was.
	dispatched bool

	imePlatform
}

// beginDispatch notes that a frame's input is being dispatched.
func (r *imeRoute) beginDispatch() { r.dispatched = true }

// tick runs th, the focused handler h's tick, noting h as the handler an
// IME claiming the input method meanwhile serves. If h's tick does not
// claim the input method (for example a disabled editor), any prior
// ownership by h is cleared.
func (r *imeRoute) tick(h KeyHandler, th TickHandler) bool {
	prev := r.ticking
	prevClaimed := r.tickClaimed
	r.ticking, r.tickClaimed = h, false
	defer func() {
		if !r.tickClaimed && xutil.Same(r.owner, h) {
			r.owner = nil
		}
		r.ticking = prev
		r.tickClaimed = prevClaimed
	}()
	return th.HandleTick()
}

// claim records that an IME took the platform's input method, for the
// handler whose tick is running.
func (r *imeRoute) claim() {
	r.tickClaimed = true
	if r.ticking != nil {
		r.owner = r.ticking
	}
}

// ownedBy reports whether h, the focused handler, holds the platform's
// input method: the composition and text events of the stream are its, and
// a key the input method consumed belongs to neither it nor a binding.
func (r *imeRoute) ownedBy(h KeyHandler) bool {
	return h != nil && r.owner != nil && r.holds() && xutil.Same(r.owner, h)
}

// takeDispatched reports whether dispatch ran this frame and resets the flag.
func (r *imeRoute) takeDispatched() bool {
	d := r.dispatched
	r.dispatched = false
	return d
}

// disable lets the input method go and turns native text input off.
func (r *imeRoute) disable() {
	r.owner = nil
	r.platformDisable()
}

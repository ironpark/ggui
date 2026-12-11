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
	ticking KeyHandler
	// owner is the handler whose tick last claimed the input method.
	owner KeyHandler
	// dispatched is set while a frame's input has been dispatched and its
	// end not yet reached; claimed, that an IME claimed the input method
	// during that dispatch. A frame that dispatched without a claim leaves
	// no editor holding it, and turns native text input off.
	dispatched, claimed bool

	imePlatform
}

// beginDispatch notes that a frame's input is being dispatched.
func (r *imeRoute) beginDispatch() { r.dispatched, r.claimed = true, false }

// tick runs th, the focused handler h's tick, noting h as the handler an
// IME claiming the input method meanwhile serves.
func (r *imeRoute) tick(h KeyHandler, th TickHandler) bool {
	prev := r.ticking
	r.ticking = h
	defer func() { r.ticking = prev }()
	return th.HandleTick()
}

// claim records that an IME took the platform's input method, for the
// handler whose tick is running.
func (r *imeRoute) claim() {
	r.claimed = true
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

// endFrame closes a frame that reached its end, reporting whether its
// dispatch ended with an IME holding the input method; a frame whose input
// was not dispatched, as one an overlay took, reports true.
func (r *imeRoute) endFrame() (held bool) {
	held = !r.dispatched || r.claimed
	r.dispatched = false
	return held
}

// disable lets the input method go and turns native text input off.
func (r *imeRoute) disable() {
	r.owner = nil
	r.platformDisable()
}

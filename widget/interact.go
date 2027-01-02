package widget

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
)

// Wrappers that make a child take input: the pointer, through Pointer and
// Tap, and the keyboard, through Focus.

// PointerWidget makes its child react to the pointer. Build one with Pointer
// or Tap. It takes no space of its own: the child's Rect is the hit region.
type PointerWidget struct {
	widgetseal.Impl
	props       property.Owner
	child       ggui.Widget
	env         ggui.Env
	cursor      ggui.CursorShape
	shaped      bool // Cursor was called: the region asks for cursor
	onDown      func(ggui.PointerEvent)
	onUp        func(ggui.PointerEvent)
	onTap       ggui.Action
	onMove      func(ggui.PointerEvent)
	onDrag      func(ggui.PointerEvent)
	onEnter     func()
	onExit      func()
	onScroll    func(ggui.Point)
	onDrop      func(ggui.DropEvent)
	onDropHover func(bool)
	dropHovered bool
}

// Pointer wraps child in a hit region. Attach callbacks with the On methods;
// the widget consumes only the events it has a callback for.
func Pointer(child ggui.Widget) *PointerWidget {
	mustChild("Pointer", child)
	return &PointerWidget{child: child}
}

// Tap is Pointer with an OnTap callback.
func Tap(child ggui.Widget, onTap ggui.Action) *PointerWidget {
	mustChild("Tap", child)
	return (&PointerWidget{child: child}).OnTap(onTap)
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Pointer/Tap.
func (p *PointerWidget) ProxyChild() ggui.Widget {
	if p == nil {
		return nil
	}
	return p.child
}

// OnTap fires when a button goes down and comes up inside the child.
func (p *PointerWidget) OnTap(fn ggui.Action) *PointerWidget { p.onTap = fn; return p }

// OnDown fires when a button goes down inside the child.
func (p *PointerWidget) OnDown(fn func(ggui.PointerEvent)) *PointerWidget { p.onDown = fn; return p }

// OnUp fires when a button comes up inside the child.
func (p *PointerWidget) OnUp(fn func(ggui.PointerEvent)) *PointerWidget { p.onUp = fn; return p }

// OnMove fires every frame the cursor is over the child, or over a region
// painted inside it that claims the move, the event's Inner set then.
func (p *PointerWidget) OnMove(fn func(ggui.PointerEvent)) *PointerWidget { p.onMove = fn; return p }

// OnDrag fires every frame a button pressed inside the child is still held,
// with the cursor's current position, inside or out. OnUp ends it unless capture is canceled.
func (p *PointerWidget) OnDrag(fn func(ggui.PointerEvent)) *PointerWidget { p.onDrag = fn; return p }

// Cursor sets the mouse cursor shown while the pointer is over the child,
// such as CursorShapePointer for something clickable. CursorShapeDefault
// asks for the arrow, over whatever a widget painted beneath asks for.
func (p *PointerWidget) Cursor(shape ggui.CursorShape) *PointerWidget {
	defer property.Watch(&p.props, &p.cursor)()
	defer property.Watch(&p.props, &p.shaped)()
	p.cursor, p.shaped = shape, true
	return p
}

// OnEnter fires when the cursor comes over the child, or over anything
// painted inside it that takes the hover, such as a button.
func (p *PointerWidget) OnEnter(fn func()) *PointerWidget { p.onEnter = fn; return p }

// OnExit fires when the cursor has left the child and everything painted
// inside it.
func (p *PointerWidget) OnExit(fn func()) *PointerWidget { p.onExit = fn; return p }

// OnHover fires with true on enter and false on exit.
// The pointer over a control inside the child, such as a row's button,
// keeps it hovered: a button built from the signal it sets stays while the
// pointer is over it.
func (p *PointerWidget) OnHover(fn func(bool)) *PointerWidget {
	if fn == nil {
		return p.OnEnter(nil).OnExit(nil)
	}
	return p.OnEnter(func() { fn(true) }).OnExit(func() { fn(false) })
}

// OnScroll fires with the wheel delta when the wheel moves over the child.
// A vertical scroll with Shift alone held arrives turned, in X; see
// ggui.PointerEvent.Mods.
func (p *PointerWidget) OnScroll(fn func(delta ggui.Point)) *PointerWidget { p.onScroll = fn; return p }

// OnDrop fires when files are dropped onto the child from the desktop,
// which makes the child a drop zone: a drop over it goes here rather than
// to the handlers registered with Host.OnDrop.
func (p *PointerWidget) OnDrop(fn func(ggui.DropEvent)) *PointerWidget { p.onDrop = fn; return p }

// OnDropHover fires with true when files are dragged over the child and
// false when they leave it or are dropped, so the zone can highlight while
// a drop would land on it. Only a platform that reports
// the drag delivers it, which is macOS today; see DragHandler.
func (p *PointerWidget) OnDropHover(fn func(bool)) *PointerWidget { p.onDropHover = fn; return p }

// HandleDrag implements DragHandler. A drop zone claims the drag whether or
// not it listens to it, so that the zone which lights up is the one the
// drop will reach.
func (p *PointerWidget) HandleDrag(ev ggui.DragEvent) bool {
	if p.onDrop == nil {
		return false
	}
	if p.onDropHover == nil {
		return true
	}
	switch ev.Kind {
	case ggui.DragOver:
		if !p.dropHovered {
			p.dropHovered = true
			p.onDropHover(true)
		}
	case ggui.DragExit:
		if p.dropHovered {
			p.dropHovered = false
			p.onDropHover(false)
		}
	}
	return true
}

// HandleDrop implements DropHandler.
func (p *PointerWidget) HandleDrop(ev ggui.DropEvent) bool {
	if p.onDrop == nil {
		return false
	}
	p.onDrop(ev)
	return true
}

// CaptureDrag implements ggui.DragCapturer: a Pointer with OnDrag keeps the
// drags of a press it took from a drag source around it.
func (p *PointerWidget) CaptureDrag() bool { return p.onDrag != nil }

// HandlePointer implements PointerHandler.
func (p *PointerWidget) HandlePointer(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerCancel:
		// The router owns the drag. A cancellation has no Up or Tap callback.
		return true
	case ggui.PointerDown, ggui.PointerUp, ggui.PointerDrag, ggui.PointerTap:
		return p.pointerPress(ev)
	case ggui.PointerMove, ggui.PointerEnter, ggui.PointerExit:
		return p.pointerHover(ev)
	case ggui.PointerScroll:
		if p.onScroll != nil {
			p.onScroll(ev.Scroll)
		}
		return p.onScroll != nil
	}
	return false
}

// pointerPress runs the callbacks of a press, a button going down, coming
// up, dragging while held or tapping, and reports whether it took ev.
func (p *PointerWidget) pointerPress(ev ggui.PointerEvent) bool {
	switch ev.Kind {
	case ggui.PointerDown:
		if p.onDown != nil {
			p.onDown(ev)
		}
		return p.onDown != nil || p.onTap != nil || p.onDrag != nil
	case ggui.PointerUp:
		if p.onUp != nil {
			p.onUp(ev)
		}
		return p.onUp != nil || p.onTap != nil || p.onDrag != nil
	case ggui.PointerDrag:
		if p.onDrag != nil {
			p.onDrag(ev)
		}
		return p.onDrag != nil
	case ggui.PointerTap:
		if p.onTap != nil {
			ggui.InvokeAction(p.env, p.onTap)
		}
		return p.onTap != nil
	}
	return false
}

// pointerHover runs the callbacks of the cursor moving over the child,
// entering it or leaving it, and reports whether it took ev. One it takes
// with no callback to run, a move kept for the hover, changes nothing.
func (p *PointerWidget) pointerHover(ev ggui.PointerEvent) bool {
	var fn func()
	switch ev.Kind {
	case ggui.PointerMove:
		if p.onMove != nil {
			fn = func() { p.onMove(ev) }
		}
	case ggui.PointerEnter:
		fn = p.onEnter
	case ggui.PointerExit:
		fn = p.onExit
	default:
		return false
	}
	if fn == nil {
		ggui.NoRepaint()
	} else {
		fn()
	}
	return ev.Kind != ggui.PointerMove || p.onMove != nil || p.onEnter != nil || p.onExit != nil
}

// Layout implements Widget.
func (p *PointerWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer p.props.Layout().EndLayout()
	p.env = env
	return ggui.MeasureWidget(p.child, c, env)
}

// Baseline implements Baseliner: the child's.
func (p *PointerWidget) Baseline() (float64, bool) { return ggui.BaselineOf(p.child) }

// Paint implements Widget.
func (p *PointerWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	hit := hitRectOf(p.child, r)
	dst.HitPointer(hit, p)
	if p.shaped {
		dst.HitCursor(hit, p.cursor)
	}
	dst.Paint(p.child, r)
}

// FocusWidget gives its child keyboard focus when clicked. Build one with
// Focus.
type FocusWidget struct {
	widgetseal.Impl
	child   ggui.Widget
	onKey   func(ggui.KeyboardKey)
	onText  func(string)
	onFocus func(bool)
}

// Focus wraps child in a focusable region. Clicking inside focuses it; keys
// typed while focused reach the On callbacks.
func Focus(child ggui.Widget) *FocusWidget {
	mustChild("Focus", child)
	return &FocusWidget{child: child}
}

// OnKey fires once per key press while focused.
func (f *FocusWidget) OnKey(fn func(ggui.KeyboardKey)) *FocusWidget { f.onKey = fn; return f }

// OnText fires with the characters typed this frame while focused.
func (f *FocusWidget) OnText(fn func(string)) *FocusWidget { f.onText = fn; return f }

// OnFocus fires with true on focus and false on blur.
func (f *FocusWidget) OnFocus(fn func(bool)) *FocusWidget { f.onFocus = fn; return f }

// HandleKey implements KeyHandler.
func (f *FocusWidget) HandleKey(ev ggui.KeyEvent) {
	switch ev.Kind {
	case ggui.KeyPress:
		if f.onKey != nil {
			f.onKey(ev.Key)
		}
	case ggui.KeyText:
		if f.onText != nil {
			f.onText(ev.Text)
		}
	case ggui.KeyFocus:
		if f.onFocus != nil {
			f.onFocus(true)
		}
	case ggui.KeyBlur:
		if f.onFocus != nil {
			f.onFocus(false)
		}
	}
}

// ProxyChild implements ggui.ProxyWidget so ggui.RoleOf sees through Focus.
func (f *FocusWidget) ProxyChild() ggui.Widget {
	if f == nil {
		return nil
	}
	return f.child
}

// Layout implements Widget.
func (f *FocusWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(f.child, c, env)
}

// Baseline implements Baseliner: the child's.
func (f *FocusWidget) Baseline() (float64, bool) { return ggui.BaselineOf(f.child) }

// Paint implements Widget.
func (f *FocusWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.HitKey(hitRectOf(f.child, r), f)
	dst.Paint(f.child, r)
}

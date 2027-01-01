package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
)

// MenuSliderEntry is an immutable value description of a menu row with a
// slider under its label.
type MenuSliderEntry struct {
	label           string
	value           ggui.Binding[float64]
	lo, hi          float64
	step, largeStep float64
	onChange        func(float64)
	onCommit        func(float64)
	inset           bool
	disabled        bool
	disabledBind    ggui.Readable[bool]
	name            string
	nameSet         bool
	nameBind        ggui.Readable[string]
	key             any
}

func (MenuSliderEntry) menuEntry() {}

// MenuSlider creates an immutable entry that sets value in [lo, hi] with a
// slider under its label, such as a volume. While the row is highlighted the
// Left and Right arrows move the value; Up and Down go on to the next row.
// Setting the value leaves the menu open. Step defaults to 1, and LargeStep
// to 10. Panics if value is nil.
func MenuSlider(label string, value ggui.Binding[float64], lo, hi float64) MenuSliderEntry {
	property.Require(value, "MenuSlider")
	return MenuSliderEntry{label: label, value: value, lo: lo, hi: hi, step: 1, largeStep: 10}
}

// Step returns a copy whose value snaps to multiples of step from the range's
// start, as SliderWidget.Step has it.
func (e MenuSliderEntry) Step(step float64) MenuSliderEntry {
	e.step = step
	return e
}

// LargeStep returns a copy that moves by step for Shift+arrows. Panics unless
// step is finite and positive.
func (e MenuSliderEntry) LargeStep(step float64) MenuSliderEntry {
	requireLargeStep(step)
	e.largeStep = step
	return e
}

// OnChange returns a copy that calls fn with the new value after a drag or a
// key press moved it.
func (e MenuSliderEntry) OnChange(fn func(float64)) MenuSliderEntry {
	e.onChange = fn
	return e
}

// OnCommit returns a copy that calls fn with the value when a drag ends or a
// key press moved it.
func (e MenuSliderEntry) OnCommit(fn func(float64)) MenuSliderEntry {
	e.onCommit = fn
	return e
}

// Inset returns a copy indented to align with entries that have leading icons.
func (e MenuSliderEntry) Inset() MenuSliderEntry {
	e.inset = true
	return e
}

// Disabled returns a copy with static disabled state v, detaching any BindDisabled.
func (e MenuSliderEntry) Disabled(v bool) MenuSliderEntry {
	e.disabled = v
	e.disabledBind = nil
	return e
}

// BindDisabled returns a copy whose disabled state follows r. Panics if r is nil.
func (e MenuSliderEntry) BindDisabled(r ggui.Readable[bool]) MenuSliderEntry {
	property.Require(r, "MenuSliderEntry.BindDisabled")
	e.disabledBind = r
	return e
}

// Name returns a copy with an explicit accessible name.
func (e MenuSliderEntry) Name(s string) MenuSliderEntry {
	e.name = s
	e.nameSet = true
	e.nameBind = nil
	return e
}

// BindName returns a copy whose accessible name follows r. Panics if r is nil.
func (e MenuSliderEntry) BindName(r ggui.Readable[string]) MenuSliderEntry {
	property.Require(r, "MenuSliderEntry.BindName")
	e.nameBind = r
	e.nameSet = false
	return e
}

// Key returns a copy with an explicit input identity.
func (e MenuSliderEntry) Key(k any) MenuSliderEntry {
	e.key = k
	return e
}

func (e MenuSliderEntry) toMenuWidgets() []ggui.Widget {
	it := newMenuItem(e.label, nil)
	it.stay = true
	it.slider = Slider(e.value, e.lo, e.hi).Step(e.step).LargeStep(e.largeStep).OnChange(e.onChange).OnCommit(e.onCommit)
	if e.disabledBind != nil {
		it.slider.BindDisabled(e.disabledBind)
	} else if e.disabled {
		it.slider.Disabled(true)
	}
	it.inter.Role = ggui.RoleSlider
	applyMenuRowOpts(it, "", icons.Spec{}, nil, e.inset, false, e.disabled, e.disabledBind, e.name, e.nameSet, e.nameBind, e.key)
	return []ggui.Widget{it}
}

// menuSliderHit takes the pointer for a row with a slider, whose drags are
// the slider's. Only such a row has it, for a menu's other rows leave theirs.
type menuSliderHit struct{ *menuItemWidget }

// CaptureDrag implements ggui.DragCapturer.
func (h menuSliderHit) CaptureDrag() bool { return !h.inter.IsInert() && h.slider.inter.Pressed }

// IsolatesHover implements ggui.HoverIsolator.
func (h menuSliderHit) IsolatesHover() bool { return h.slider.inter.Pressed }

// CaptureTouchDrag implements ggui.TouchDragCapturer.
func (h menuSliderHit) CaptureTouchDrag() bool { return !h.inter.IsInert() && h.slider.inter.Pressed }

// HandlePointer implements ggui.PointerHandler: the row takes the highlight
// as any other, and what is on the slider moves its value.
func (h menuSliderHit) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerCancel {
		h.menuItemWidget.HandlePointer(ev)
		return h.slider.HandlePointer(ev)
	}
	if h.inter.IsInert() {
		h.slider.inter.Pressed = false
		h.inter.Pressed = false
		return false
	}
	took := h.menuItemWidget.HandlePointer(ev)
	s := h.slider
	switch ev.Kind {
	case ggui.PointerDown:
		if !s.hitContains(ev.Pos) {
			s.inter.Pressed = false
			return took
		}
		handled := s.HandlePointer(ev)
		if s.inter.Pressed && h.menu != nil {
			h.menu.root().cancelSettle()
		}
		return handled || took
	case ggui.PointerDrag, ggui.PointerUp:
		if !s.inter.Pressed {
			return took
		}
		if ev.Kind == ggui.PointerUp && h.menu != nil {
			// Restored hover lights the trigger under the release. Only
			// a subsequent movement should switch the active menu.
			if bar, ok := h.menu.root().keys.(*MenubarWidget); ok {
				bar.motion.Moved(ev.Pos)
			}
		}
		return s.HandlePointer(ev) || took
	default:
		return s.HandlePointer(ev) || took
	}
}

// Adopt implements ggui.Adopter.
func (h menuSliderHit) Adopt(prev any) {
	if p, ok := prev.(menuSliderHit); ok {
		prev = p.menuItemWidget
	}
	h.menuItemWidget.Adopt(prev)
}

// layoutSlider measures the slider under a label w wide, in a row that has
// inner for both.
func (it *menuItemWidget) layoutSlider(w float64, inner ggui.Constraints, env ggui.Env) ggui.Size {
	w = min(max(w, defaultStripe), inner.MaxW)
	return it.slider.Layout(ggui.Constraints{MinW: w, MaxW: w, MaxH: ggui.Unbounded}, env)
}

// slides reports whether the highlighted row of m has a slider.
func (m *MenuWidget) slides() bool {
	return m.current >= 0 && m.current < len(m.items) && m.items[m.current].slider != nil && !m.items[m.current].inter.IsInert()
}

// sliding includes the whole open branch. Hover isolation suppresses new
// moves, but cannot stop a pending settle timer from firing during Paint.
func (m *MenuWidget) sliding() bool {
	for _, it := range m.items {
		if it.slider != nil && it.slider.inter.Pressed {
			return true
		}
	}
	if shown := m.showing(); shown != nil {
		return shown.sub.sliding()
	}
	return false
}

// closeBranch releases the rows here and follows only the open branch
// through closeSub. Escape and PointerUp can arrive in one input batch,
// even with a reopen between them. Clear both presses immediately because
// the next paint may never see an unmount to trigger PointerCancel.
func (m *MenuWidget) closeBranch() {
	for _, it := range m.items {
		if it.inter.Pressed {
			it.inter.Pressed = false
			it.pressCanceled = true
		}
		if it.slider != nil {
			it.slider.inter.Pressed = false
		}
	}
	m.closeSub()
}

// menuSliderGap is the space between a label and the slider under it.
func menuSliderGap(t *theme.Theme) float64 { return t.Space * .5 }

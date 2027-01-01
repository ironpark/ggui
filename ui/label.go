package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// FormLabelWidget provides a themed form label and an optional association with
// a control. Associated labels name unnamed controls and activate or focus them
// on click. Build one with FormLabel.
type FormLabelWidget struct {
	widgetseal.Impl
	inter   ggui.Interactive
	props   property.Owner
	text    *widget.TextWidget
	content string
	target  ggui.Widget
	pending bool
	theme   *theme.Theme
}

// FormLabel creates a medium-weight form label. For associates it with a control.
func FormLabel(text string) *FormLabelWidget {
	l := &FormLabelWidget{text: widget.Text(text), content: text}
	l.inter.Role = ggui.RoleText
	l.inter.SetName(text)
	l.inter.AutoKey()
	return l
}

// unwrapControl walks single-child layout wrappers (such as widget.Box,
// widget.Align, or widget.Flex) to reach the underlying control, so wrapping
// an input for sizing inside ui.Field or ui.Label.For preserves auto-naming,
// click-to-focus, and disabled label dimming.
func unwrapControl(w ggui.Widget) ggui.Widget {
	for w != nil {
		if _, ok := w.(Named); ok {
			return w
		}
		if _, ok := w.(ggui.KeyHandler); ok {
			return w
		}
		switch w.(type) {
		case *TextFieldWidget, *NumberInputWidget, *InputGroupWidget:
			return w
		}
		wrapper, ok := w.(interface{ Child() ggui.Widget })
		if !ok {
			return w
		}
		next := wrapper.Child()
		if next == nil {
			return w
		}
		w = next
	}
	return nil
}

// For associates the label with a control without adding another Tab stop.
// The target should be painted in the same frame as this label.
func (l *FormLabelWidget) For(target ggui.Widget) *FormLabelWidget {
	resolved := unwrapControl(target)
	l.target = resolved
	if n, ok := resolved.(Named); ok && !n.HasName() {
		n.SetName(l.content)
	}
	l.props.Changed()
	return l
}

// Disabled dims the label and prevents activation.
func (l *FormLabelWidget) Disabled(v bool) *FormLabelWidget { l.inter.SetInert(v); return l }

// BindDisabled follows the disabled state of a form.
func (l *FormLabelWidget) BindDisabled(r ggui.Readable[bool]) *FormLabelWidget {
	l.inter.BindInert(r)
	return l
}

// widgetDisabled reports whether w is disabled, handling both controls with
// Describer and composite fields whose disabled state lives on their editor.
func widgetDisabled(w ggui.Widget) bool {
	if w == nil {
		return false
	}
	switch t := w.(type) {
	case *TextFieldWidget:
		return t.inter.IsInert() || t.input.IsDisabled()
	case *NumberInputWidget:
		return t.inter.IsInert() || t.input.IsDisabled()
	case *InputGroupWidget:
		return t.inter.IsInert() || t.effectiveDisabled
	}
	if d, ok := w.(interface{ IsDisabled() bool }); ok {
		return d.IsDisabled()
	}
	if d, ok := w.(ggui.Describer); ok {
		return d.Describe().Disabled
	}
	if n, ok := w.(interface{ IsInert() bool }); ok {
		return n.IsInert()
	}
	return false
}

func (l *FormLabelWidget) disabled() bool {
	if l.inter.IsInert() {
		return true
	}
	return widgetDisabled(l.target)
}

// Layout implements ggui.Widget.
func (l *FormLabelWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer l.props.Layout().EndLayout()
	l.inter.Sync()
	l.theme = themeOf(env)
	// A disabled label is the foreground at half strength, as shadcn's
	// opacity-50, and the label of an invalid Field turns destructive.
	col := l.theme.Fg
	if invalid, _ := env.Get(fieldInvalid); invalid {
		col = l.theme.Destructive
	}
	if l.disabled() {
		col = l.theme.Disabled(col)
	}
	l.text.Style(l.theme.Text.Merge(l.theme.Label)).Color(col)
	return l.text.Layout(c, env)
}

// Baseline implements ggui.Baseliner.
func (l *FormLabelWidget) Baseline() (float64, bool) { return l.text.Baseline() }

func (l *FormLabelWidget) focusTarget() ggui.KeyHandler { return labelFocusTarget(l.target) }

// labelFocusTarget is what a click on the label of w focuses: w, or the
// editor inside a field.
func labelFocusTarget(w ggui.Widget) ggui.KeyHandler {
	switch target := w.(type) {
	case *TextFieldWidget:
		return target.input
	case *NumberInputWidget:
		return target.input
	case *InputGroupWidget:
		if g, ok := target.input.(*GroupTextInputWidget); ok {
			return g.input
		}
		if h, ok := target.input.(ggui.KeyHandler); ok {
			return h
		}
	}
	h, _ := w.(ggui.KeyHandler)
	return h
}

// pressLabelTarget is a click on the label of w: a control that toggles or
// opens is pressed, and an editor is left to take the focus.
func pressLabelTarget(w ggui.Widget) {
	d, ok := w.(ggui.Describer)
	if !ok {
		return
	}
	switch d.Describe().Role {
	case ggui.RoleCheckbox, ggui.RoleRadio, ggui.RoleSwitch, ggui.RoleSelect, ggui.RoleButton:
		if a, ok := w.(ggui.Actor); ok && a.Act(ggui.SemanticsAction{Kind: ggui.ActionPress}) {
			return
		}
		if h := labelFocusTarget(w); h != nil {
			h.HandleKey(ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeySpace})
		}
	}
}

// Paint implements ggui.Widget.
func (l *FormLabelWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	// Keep a single text node and no separate label Tab stop.
	dst.Paint(l.text, r)
	if l.target != nil && !l.disabled() {
		dst.HitPointer(r, l)
	}
	if l.pending {
		if !l.disabled() {
			if h := l.focusTarget(); h != nil {
				dst.RequestFocus(h)
			}
		}
		l.pending = false
	}
}

// HandlePointer activates a toggle control or focuses an editor.
func (l *FormLabelWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerCancel && (l.disabled() || l.target == nil) {
		return false
	}
	return l.inter.Pointer(ev, func() {
		l.pending = true
		pressLabelTarget(l.target)
	})
}

// Key assigns input identity to an associated label across rebuilds.
func (l *FormLabelWidget) Key(key any) *FormLabelWidget { l.inter.SetKey(key); return l }

// HitID implements ggui.Identified.
func (l *FormLabelWidget) HitID() any { return l.inter.HitID() }

// Adopt implements ggui.Adopter.
func (l *FormLabelWidget) Adopt(prev any) {
	if p, ok := prev.(*FormLabelWidget); ok {
		l.inter.Adopt(&p.inter)
		return
	}
	l.inter.Adopt(prev)
}

// Semantics implements ggui.Semantic.
func (l *FormLabelWidget) Semantics() (ggui.Role, string) { return l.inter.Semantics() }

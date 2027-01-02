package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ShortcutInputWidget captures keyboard shortcut chords while in recording
// mode, claiming every key press (including Tab and global shortcuts) via
// ggui.ChordClaimer and swallowing bubbling keys via ggui.KeyConsumer.
// Build one with ShortcutInput.
type ShortcutInputWidget struct {
	widgetseal.Impl
	inter          ggui.Interactive
	env            ggui.Env
	props          property.Owner
	box            *widget.BoxWidget
	recording      func() bool
	name           string
	value          string
	placeholder    string
	onToggle       func()
	onCancel       func()
	onReset        func()
	onKey          func(ggui.KeyEvent)
	hoverFillColor color.Color
	ringColor      color.Color
	hoverFill      color.Color
	ring           color.Color
	consumed       bool
}

// ShortcutInput creates a keyboard shortcut recorder wrapping box.
func ShortcutInput(box *widget.BoxWidget) *ShortcutInputWidget {
	r := &ShortcutInputWidget{
		box:         box,
		placeholder: "Press keys…",
	}
	r.inter.Role = ggui.RoleButton
	return r
}

// Key sets a stable widget identity key so recording/focus state persists across rebuilds.
func (r *ShortcutInputWidget) Key(k any) *ShortcutInputWidget { r.inter.SetKey(k); return r }

// HitID implements ggui.Identified.
func (r *ShortcutInputWidget) HitID() any { return r.inter.HitID() }

// Semantics implements ggui.Semantic.
func (r *ShortcutInputWidget) Semantics() (ggui.Role, string) { return r.inter.Semantics() }

// Name sets the accessible button name.
func (r *ShortcutInputWidget) Name(s string) *ShortcutInputWidget {
	defer property.Watch(&r.props, &r.name)()
	r.name = s
	r.inter.SetName(s)
	return r
}

// Value sets the accessible value reported when not recording.
func (r *ShortcutInputWidget) Value(s string) *ShortcutInputWidget {
	defer property.Watch(&r.props, &r.value)()
	r.value = s
	return r
}

// Placeholder sets the accessible value reported while recording.
func (r *ShortcutInputWidget) Placeholder(s string) *ShortcutInputWidget {
	defer property.Watch(&r.props, &r.placeholder)()
	r.placeholder = s
	return r
}

// RecordingFunc sets the predicate reporting whether the input is actively
// capturing a shortcut.
func (r *ShortcutInputWidget) RecordingFunc(fn func() bool) *ShortcutInputWidget {
	r.recording = fn
	r.props.Changed()
	return r
}

// Recording sets a static recording flag (convenient inside reactive builders).
func (r *ShortcutInputWidget) Recording(on bool) *ShortcutInputWidget {
	r.recording = func() bool { return on }
	r.props.Changed()
	return r
}

// OnToggle is called when the user clicks or activates the input to start/stop recording.
func (r *ShortcutInputWidget) OnToggle(fn func()) *ShortcutInputWidget { r.onToggle = fn; return r }

// OnCancel is called when recording is cancelled (Escape or blur).
func (r *ShortcutInputWidget) OnCancel(fn func()) *ShortcutInputWidget { r.onCancel = fn; return r }

// OnReset is called when plain Backspace or Delete is pressed while recording.
func (r *ShortcutInputWidget) OnReset(fn func()) *ShortcutInputWidget { r.onReset = fn; return r }

// OnKey is called for any non-modifier key press while recording (other than
// plain Escape/Backspace/Delete).
func (r *ShortcutInputWidget) OnKey(fn func(ggui.KeyEvent)) *ShortcutInputWidget {
	r.onKey = fn
	return r
}

// HoverFill overrides the non-recording hover fill (defaults to Theme.Muted).
func (r *ShortcutInputWidget) HoverFill(c color.Color) *ShortcutInputWidget {
	defer property.Watch(&r.props, &r.hoverFillColor)()
	r.hoverFillColor = c
	return r
}

// RingColor overrides the focus ring color (defaults to Theme.Ring).
func (r *ShortcutInputWidget) RingColor(c color.Color) *ShortcutInputWidget {
	defer property.Watch(&r.props, &r.ringColor)()
	r.ringColor = c
	return r
}

func (r *ShortcutInputWidget) isRecording() bool {
	return r.recording != nil && r.recording()
}

// Adopt implements ggui.Adopter.
func (r *ShortcutInputWidget) Adopt(prev any) {
	if q, ok := prev.(*ShortcutInputWidget); ok {
		r.inter.Adopt(&q.inter)
		r.consumed = q.consumed
	}
}

// Describe implements ggui.SemanticDescriber.
func (r *ShortcutInputWidget) Describe() ggui.SemanticsNode {
	val := r.value
	if r.isRecording() {
		val = r.placeholder
	}
	return ggui.SemanticsNode{
		Role:     ggui.RoleButton,
		Name:     r.name,
		Value:    val,
		Selected: r.isRecording(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
}

// Act implements ggui.SemanticActor.
func (r *ShortcutInputWidget) Act(a ggui.SemanticsAction) bool {
	if a.Kind == ggui.ActionPress {
		if r.onToggle != nil {
			r.onToggle()
		}
		return true
	}
	return false
}

// Layout implements ggui.Widget.
func (r *ShortcutInputWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer r.props.Layout().EndLayout()
	r.env = env
	t := theme.Of(env)
	if col := ggui.ResolveColor(r.hoverFillColor, env); col != nil {
		r.hoverFill = col
	} else {
		r.hoverFill = t.Muted
	}
	if col := ggui.ResolveColor(r.ringColor, env); col != nil {
		r.ring = col
	} else {
		r.ring = t.Ring
	}
	return r.box.Layout(c, env)
}

// Paint implements ggui.Widget.
func (r *ShortcutInputWidget) Paint(dst *ggui.Canvas, rect ggui.Rect) {
	if !r.isRecording() {
		if r.inter.Hovered {
			r.box.Fill(r.hoverFill)
		} else {
			r.box.Fill(color.Transparent)
		}
	}
	t := theme.Of(r.env)
	hitPressable(&r.inter, dst, rect, r, &t)
	if r.isRecording() && !r.inter.Focused {
		dst.RequestFocus(r)
	}
	dst.Paint(r.box, rect)
	if r.inter.FocusVisible && !r.isRecording() {
		r.inter.FocusRing(dst, rect, 6, r.ring)
	}
}

// HandlePointer implements ggui.PointerHandler.
func (r *ShortcutInputWidget) HandlePointer(ev ggui.PointerEvent) bool {
	return r.inter.Pointer(ev, func() {
		if r.onToggle != nil {
			r.onToggle()
		}
	})
}

// ClaimsChord implements ggui.ChordClaimer.
func (r *ShortcutInputWidget) ClaimsChord(ev ggui.KeyEvent) bool {
	return ev.Kind == ggui.KeyPress && r.isRecording()
}

// ConsumesKey implements ggui.KeyConsumer.
func (r *ShortcutInputWidget) ConsumesKey(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	return r.consumed || r.isRecording() || ggui.Activates(ev)
}

// HandleKey implements ggui.KeyHandler.
func (r *ShortcutInputWidget) HandleKey(ev ggui.KeyEvent) {
	switch ev.Kind {
	case ggui.KeyFocus:
		r.inter.Keyboard(ev, nil)
		return
	case ggui.KeyBlur:
		r.inter.Keyboard(ev, nil)
		r.consumed = false
		if r.onCancel != nil {
			r.onCancel()
		}
		return
	case ggui.KeyPress:
		r.consumed = false
		if !r.isRecording() {
			if ggui.Activates(ev) {
				r.consumed = true
				if r.onToggle != nil {
					r.onToggle()
				}
			}
			return
		}
		r.consumed = true
		if isShortcutModifierKey(ev.Key) {
			return
		}
		if ev.Key == ggui.KeyEscape && ev.Mods == (ggui.Mods{}) {
			if r.onCancel != nil {
				r.onCancel()
			}
			return
		}
		if (ev.Key == ggui.KeyBackspace || ev.Key == ggui.KeyDelete) && ev.Mods == (ggui.Mods{}) {
			if r.onReset != nil {
				r.onReset()
			}
			if r.onCancel != nil {
				r.onCancel()
			}
			return
		}
		if r.onKey != nil {
			r.onKey(ev)
		}
	}
}

func isShortcutModifierKey(k ggui.KeyboardKey) bool {
	switch k {
	case ggui.KeyShift, ggui.KeyShiftLeft, ggui.KeyShiftRight,
		ggui.KeyControl, ggui.KeyControlLeft, ggui.KeyControlRight,
		ggui.KeyAlt, ggui.KeyAltLeft, ggui.KeyAltRight,
		ggui.KeyMeta, ggui.KeyMetaLeft, ggui.KeyMetaRight,
		ggui.KeyCapsLock, ggui.KeyNumLock, ggui.KeyScrollLock:
		return true
	}
	return false
}

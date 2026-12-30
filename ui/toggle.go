package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
)

// The toggle variants of shadcn/ui, which Toggle and ToggleGroup draw
// with. They differ from the ghost and outline buttons on a dark page: a
// toggle hovers on the whole Muted surface, and its outline is the
// InputBorder around nothing. Restyle one to change every toggle under a
// theme.
var (
	// ToggleDefault has no surface until the pointer is over it or it is on.
	ToggleDefault = builtinVariant("toggle", func(t *theme.Theme) ButtonStyle {
		return ButtonStyle{Hover: t.Muted, Label: t.Fg, HoverLabel: t.Fg}
	})
	// ToggleOutline adds the InputBorder around ToggleDefault.
	ToggleOutline = builtinVariant("toggle-outline", func(t *theme.Theme) ButtonStyle {
		return ButtonStyle{Hover: t.Muted, Label: t.Fg, HoverLabel: t.Fg, Border: t.InputBorder}
	})
)

// ToggleWidget is a button whose pressed state is controlled by a binding.
// Use ToggleGroupMultiple when several independent choices belong together.
//
// It is at least as wide as it is tall, so one holding a single icon is
// square, and unlike a Button it does not move while it is held down.
type ToggleWidget struct {
	widgetseal.Impl
	btn      *ButtonWidget
	pressed  ggui.Binding[bool]
	onChange func(bool)
}

// Toggle creates a two-state button. Space, Enter and accessibility activation
// change pressed; disabled controls preserve the binding. Panics if pressed is nil.
func Toggle(pressed ggui.Binding[bool], label string) *ToggleWidget {
	property.Require(pressed, "Toggle")
	t := &ToggleWidget{pressed: pressed}
	t.btn = Button(label, func(ggui.UI) { t.flip() })
	return t.init()
}

// ToggleWith creates a Toggle around any content instead of a text label,
// most often one icon. Give it a name with Name, since nothing on it says
// what it is. Panics if pressed is nil.
//
//	ui.ToggleWith(bold, ui.Icon(icons.Bold)).Name("Bold")
func ToggleWith(pressed ggui.Binding[bool], child ggui.Widget) *ToggleWidget {
	property.Require(pressed, "ToggleWith")
	t := &ToggleWidget{pressed: pressed}
	t.btn = ButtonWith(child, func(ggui.UI) { t.flip() })
	return t.init()
}

func (t *ToggleWidget) init() *ToggleWidget {
	t.btn.Variant(ToggleDefault)
	t.btn.toggleValue = func() bool { return reactive.Peek(t.pressed) }
	return t
}

func (t *ToggleWidget) flip() {
	setChanged(t.pressed, !reactive.Peek(t.pressed), t.onChange)
}

// OnChange runs after the pressed state changes.
func (t *ToggleWidget) OnChange(fn func(bool)) *ToggleWidget { t.onChange = fn; return t }

// Role sets what the toggle is to assistive technology, as Button.Role
// does: a Toggle given RoleTab reports its pressed state as Selected, not
// Checked. An empty role is RoleButton.
func (t *ToggleWidget) Role(r ggui.Role) *ToggleWidget { t.btn.Role(r); return t }

// Name names the button for accessibility and testing.
func (t *ToggleWidget) Name(name string) *ToggleWidget { t.btn.Name(name); return t }

// BindName follows an accessible-name reader.
func (t *ToggleWidget) BindName(name ggui.Readable[string]) *ToggleWidget {
	t.btn.BindName(name)
	return t
}

// Key assigns an identity that survives rebuilding.
func (t *ToggleWidget) Key(key any) *ToggleWidget { t.btn.Key(key); return t }

// Disabled prevents activation while disabled is true.
func (t *ToggleWidget) Disabled(disabled bool) *ToggleWidget {
	t.btn.Disabled(disabled)
	return t
}

// BindDisabled follows a disabled-state reader.
func (t *ToggleWidget) BindDisabled(r ggui.Readable[bool]) *ToggleWidget {
	t.btn.BindDisabled(r)
	return t
}

// Invalid marks the toggle as failing validation: a Destructive border in
// the outline variant, and a Destructive ring while it is focused.
func (t *ToggleWidget) Invalid(v bool) *ToggleWidget { t.btn.Invalid(v); return t }

// BindInvalid follows r for Invalid without a rebuild.
func (t *ToggleWidget) BindInvalid(r ggui.Readable[bool]) *ToggleWidget {
	t.btn.BindInvalid(r)
	return t
}

// Outline draws the toggle in ToggleOutline: a border around it, on or off.
func (t *ToggleWidget) Outline() *ToggleWidget { t.btn.Variant(ToggleOutline); return t }

// Variant draws the toggle in v: ToggleDefault, ToggleOutline or a variant
// of your own.
func (t *ToggleWidget) Variant(v *ButtonVariant) *ToggleWidget { t.btn.Variant(v); return t }

// BindVariant follows a non-nil variant source without rebuilding the toggle.
func (t *ToggleWidget) BindVariant(src ggui.Source[*ButtonVariant]) *ToggleWidget {
	t.btn.BindVariant(src)
	return t
}

// Size selects the same size variants as Button; shadcn/ui's toggle has
// ButtonSmall, ButtonDefault and ButtonLarge.
func (t *ToggleWidget) Size(size *ButtonSizeVariant) *ToggleWidget {
	t.btn.Size(size)
	return t
}

// Icon puts an icon described by spec before the label; see ButtonWidget.Icon.
func (t *ToggleWidget) Icon(spec icons.Spec) *ToggleWidget { t.btn.Icon(spec); return t }

// TrailingIcon puts an icon described by spec after the label; see ButtonWidget.TrailingIcon.
func (t *ToggleWidget) TrailingIcon(spec icons.Spec) *ToggleWidget {
	t.btn.TrailingIcon(spec)
	return t
}

// Leading places an arbitrary decoration widget before the label.
func (t *ToggleWidget) Leading(w ggui.Widget) *ToggleWidget { t.btn.Leading(w); return t }

// Trailing places an arbitrary decoration widget after the label.
func (t *ToggleWidget) Trailing(w ggui.Widget) *ToggleWidget { t.btn.Trailing(w); return t }

// Pad overrides the toggle's padding.
func (t *ToggleWidget) Pad(sides ...float64) *ToggleWidget { t.btn.Pad(sides...); return t }

// Radius overrides the corner radius.
func (t *ToggleWidget) Radius(r float64) *ToggleWidget { t.btn.Radius(r); return t }

// Start aligns content to the inline start edge.
func (t *ToggleWidget) Start() *ToggleWidget { t.btn.Start(); return t }

// Shortcut presses the toggle on chord.
func (t *ToggleWidget) Shortcut(chord string) *ToggleWidget { t.btn.Shortcut(chord); return t }

// ShortcutChord returns the chord Shortcut set, if any.
func (t *ToggleWidget) ShortcutChord() (ggui.Chord, bool) { return t.btn.ShortcutChord() }

// Layout implements ggui.Widget.
func (t *ToggleWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return t.btn.Layout(c, env)
}

// Paint implements ggui.Widget.
func (t *ToggleWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	_ = reactive.Get(t.pressed)
	if t.btn != nil {
		dst.Paint(t.btn, r)
	}
}

// Baseline implements ggui.Baseliner.
func (t *ToggleWidget) Baseline() (float64, bool) { return t.btn.Baseline() }

// Describe implements ggui.Describer.
func (t *ToggleWidget) Describe() ggui.SemanticsNode { return t.btn.Describe() }

// Act implements ggui.Actor.
func (t *ToggleWidget) Act(a ggui.SemanticsAction) bool { return t.btn.Act(a) }

// HandleKey implements ggui.KeyHandler.
func (t *ToggleWidget) HandleKey(ev ggui.KeyEvent) { t.btn.HandleKey(ev) }

// HandlePointer implements ggui.PointerHandler.
func (t *ToggleWidget) HandlePointer(ev ggui.PointerEvent) bool { return t.btn.HandlePointer(ev) }

// ConsumesKey implements ggui.KeyConsumer.
func (t *ToggleWidget) ConsumesKey(ev ggui.KeyEvent) bool { return t.btn.ConsumesKey(ev) }

// Adopt implements ggui.Adopter.
func (t *ToggleWidget) Adopt(prev any) {
	if p, ok := prev.(*ToggleWidget); ok {
		t.btn.Adopt(p.btn)
		return
	}
	t.btn.Adopt(prev)
}

// Semantics implements ggui.Semantic.
func (t *ToggleWidget) Semantics() (ggui.Role, string) { return t.btn.Semantics() }

// SetName implements Named.
func (t *ToggleWidget) SetName(s string) { t.btn.SetName(s) }

// HasName implements Named.
func (t *ToggleWidget) HasName() bool { return t.btn.HasName() }

// HitID implements ggui.Identified.
func (t *ToggleWidget) HitID() any { return t.btn.HitID() }

package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// CheckboxWidget is a box that is ticked while its signal is true. Build one
// with Checkbox.
type CheckboxWidget struct {
	widgetseal.Impl
	toggle
	props    property.Owner
	checked  ggui.Binding[bool]
	onChange func(bool)
	mixed    ggui.Readable[bool]
}

// Checkbox binds a tick box to checked; a click toggles it. label may be "".
func Checkbox(checked ggui.Binding[bool], label string) *CheckboxWidget {
	property.Require(checked, "Checkbox")
	c := &CheckboxWidget{checked: checked}
	c.inter.Role = ggui.RoleCheckbox
	c.inter.SetName(label)
	c.inter.AutoKey()
	if label != "" {
		c.label = widget.Text(label)
	}
	c.onTap = func() { setChanged(checked, !reactive.Peek(checked), c.onChange) }
	return c
}

// Disabled greys the box out and ignores the pointer while v is true.
func (c *CheckboxWidget) Disabled(v bool) *CheckboxWidget { c.inter.SetInert(v); return c }

// BindDisabled follows r for Disabled without a rebuild.
func (c *CheckboxWidget) BindDisabled(r ggui.Readable[bool]) *CheckboxWidget {
	c.inter.BindInert(r)
	return c
}

// Indeterminate sets the mixed state and detaches its binding.
func (c *CheckboxWidget) Indeterminate(v bool) *CheckboxWidget {
	return c.BindIndeterminate(ggui.Const(v))
}

// BindIndeterminate shows a mixed mark while r is true. Clicking still writes checked.
func (c *CheckboxWidget) BindIndeterminate(r ggui.Readable[bool]) *CheckboxWidget {
	property.Require(r, "BindIndeterminate")
	if !property.Same(c.mixed, r) {
		c.mixed = r
		c.props.Changed()
	}
	return c
}

// Invalid marks the box as having failed validation: a destructive border
// while it is not ticked and a destructive halo around it. A box inside a
// Field holding an error is invalid without it.
func (c *CheckboxWidget) Invalid(v bool) *CheckboxWidget { c.invalidProp.Set(v); return c }

// BindInvalid follows r for Invalid without a rebuild.
func (c *CheckboxWidget) BindInvalid(r ggui.Readable[bool]) *CheckboxWidget {
	c.invalidProp.Bind(r, "BindInvalid")
	return c
}

// OnChange fires with the new value after a click toggled it.
func (c *CheckboxWidget) OnChange(fn func(bool)) *CheckboxWidget { c.onChange = fn; return c }

// Describe implements ggui.Describer: a checkbox reports its tick.
func (c *CheckboxWidget) Describe() ggui.SemanticsNode {
	n := ggui.SemanticsNode{
		Role:     ggui.RoleCheckbox,
		Name:     c.inter.SemanticName(),
		Checked:  ggui.Tri(reactive.Peek(c.checked)),
		Disabled: c.inter.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
	if c.mixed != nil && reactive.Peek(c.mixed) {
		n.Checked = ggui.TriMixed
	}
	return n
}

// Layout implements Widget.
func (c *CheckboxWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	defer c.props.Layout().EndLayout()
	t := theme.Of(env)
	return c.layout(cs, env, controlkit.SquareGlyph(&t))
}

// checkSlot eases a checkbox's fill between unticked and ticked.
var checkSlot = ggui.NewSlot[*ggui.Motion]("checkbox fill")

// Paint implements Widget.
func (c *CheckboxWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := &c.theme
	box := c.paint(dst, r, c)
	on := reactive.Peek(c.checked)
	mixed := c.mixed != nil && reactive.Peek(c.mixed)
	radius := t.ControlSize / 4
	invalid := c.invalidAmount(dst, box)
	// The surface and the border ease to Primary as shadcn's
	// transition-colors does; the mark itself appears at once.
	k := controlkit.Ease(dst, &c.theme, c.inter.Anchor(box), checkSlot, pick(on || mixed, 1.0, 0.0), c.motion)
	fill := mix(t.Input, t.Primary, k)
	border := mix(mix(t.InputBorder, invalidBorder(t), invalid), t.Primary, k)
	mark := t.PrimaryFg
	if c.inter.IsInert() {
		fill, border, mark = t.Disabled(fill), t.Disabled(border), t.Disabled(mark)
	}
	dst.FillRoundRect(box, radius, fill)
	dst.StrokeRoundRect(box, radius, t.BorderWidth, border)
	if on || mixed {
		controlkit.PaintIconAt(dst, c.env, controlkit.IconMark{Role: pick(mixed, icons.Minus, icons.Check), Center: box.Center(), Size: t.ControlSize * .875, Color: mark})
	}
	c.stateRing(dst, box, radius, invalid)
}

package ui

import (
	"math"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// CollapsibleWidget is a section that folds its content away under a
// header: a title with a chevron, or a trigger of the caller's own. Build
// one with Collapsible or CollapsibleWith.
type CollapsibleWidget struct {
	widgetseal.Impl
	open     ggui.Binding[bool]
	title    *widget.TextWidget
	trigger  ggui.Widget // CollapsibleWith's header, in place of the title
	content  ggui.Widget
	reveal   *ggui.Motion // remembered by the section's identity, if it has one
	progress float64
	laidOpen bool // open, as the last layout read it
	inter    ggui.Interactive

	theme     *theme.Theme
	env       ggui.Env
	pad       ggui.EdgeInsets
	titleSize ggui.Size
	headerH   float64
	headerAt  ggui.Rect // where the header was last painted
	bodySize  ggui.Size
}

// Collapsible creates a section whose content shows while open is true.
// The header toggles it on click, Space or Enter; the content
// reveals and clips vertically in and out.
func Collapsible(open ggui.Binding[bool], title string, content ggui.Widget) *CollapsibleWidget {
	property.Require(open, "Collapsible")
	c := &CollapsibleWidget{open: open, title: widget.Text(title).NoWrap(), content: content}
	c.inter.Role = ggui.RoleDisclosure
	c.inter.SetName(title)
	c.inter.AutoKey()
	c.remember(c.inter.HitID())
	return c
}

// CollapsibleWith is Collapsible with a header of the caller's own: trigger
// is painted as it is, with no chevron, padding or hover surface, and all
// of it toggles the content on click, Space or Enter. The content folds in
// and out as Collapsible's does. It is the unstyled pair a custom
// disclosure is made of; Progress turns a chevron drawn in the trigger.
//
//	ui.CollapsibleWith(open, widget.Row(widget.Text("Filters"), widget.Spacer(), chevron), filters).Name("Filters")
func CollapsibleWith(open ggui.Binding[bool], trigger, content ggui.Widget) *CollapsibleWidget {
	c := &CollapsibleWidget{open: open, trigger: trigger, content: content}
	c.inter.Role = ggui.RoleDisclosure
	c.inter.AutoKey()
	c.remember(c.inter.HitID())
	return c
}

// collapsibleMemo keys a section's motion in ggui.Remember.
type collapsibleMemo struct{ id any }

// remember takes the motion kept for the identity k across builds, so
// that a section rebuilt while it folds, in a keyed builder or with the
// same Key, folds on from where it had got instead of starting over.
func (c *CollapsibleWidget) remember(k any) {
	if k == nil || !comparableKey(k) {
		if c.reveal == nil {
			c.reveal = new(ggui.Motion)
		}
		return
	}
	c.reveal = ggui.Remember(collapsibleMemo{k}, func() *ggui.Motion { return new(ggui.Motion) })
}

// Progress returns how far open the last layout left the content, from
// zero for folded away to one for all there, for a trigger that moves with
// it, such as a chevron turning.
func (c *CollapsibleWidget) Progress() float64 { return c.progress }

// Disabled greys the header out and ignores input while v is true.
func (c *CollapsibleWidget) Disabled(v bool) *CollapsibleWidget { c.inter.SetInert(v); return c }

// BindDisabled follows r for Disabled without a rebuild.
func (c *CollapsibleWidget) BindDisabled(r ggui.Readable[bool]) *CollapsibleWidget {
	c.inter.BindInert(r)
	return c
}

// SetName implements Named.
func (c *CollapsibleWidget) SetName(s string) { c.inter.SetName(s) }

// HasName implements Named.
func (c *CollapsibleWidget) HasName() bool { return c.inter.HasName() }

// Semantics implements ggui.Semantic.
func (c *CollapsibleWidget) Semantics() (ggui.Role, string) { return c.inter.Semantics() }

// HitID implements ggui.Identified.
func (c *CollapsibleWidget) HitID() any { return c.inter.HitID() }

// Adopt implements ggui.Adopter.
func (c *CollapsibleWidget) Adopt(prev any) {
	if p, ok := prev.(*CollapsibleWidget); ok {
		c.inter.Adopt(&p.inter)
		return
	}
	c.inter.Adopt(prev)
}

// ConsumesKey implements ggui.KeyConsumer.
func (c *CollapsibleWidget) ConsumesKey(ev ggui.KeyEvent) bool { return c.inter.ConsumesKey(ev) }

func (c *CollapsibleWidget) toggle() { reactive.Set(c.open, !reactive.Peek(c.open)) }

// Describe implements ggui.Describer: a disclosure reports whether its
// content is showing, so the expand and collapse actions mean something.
func (c *CollapsibleWidget) Describe() ggui.SemanticsNode {
	open := reactive.Peek(c.open)
	return ggui.SemanticsNode{
		Role:     ggui.RoleDisclosure,
		Name:     c.inter.SemanticName(),
		Expanded: ggui.Expandable(open),
		Disabled: c.inter.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus | pick(open, ggui.ActionCollapse, ggui.ActionExpand),
	}
}

// Act implements ggui.Actor: expanding and collapsing say which way to go,
// where pressing only says to change.
func (c *CollapsibleWidget) Act(a ggui.SemanticsAction) bool {
	if c.inter.IsInert() {
		return false
	}
	switch a.Kind {
	case ggui.ActionExpand:
		reactive.Set(c.open, true)
	case ggui.ActionCollapse:
		reactive.Set(c.open, false)
	default:
		return false
	}
	return true
}

// Layout implements Widget.
func (c *CollapsibleWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c.inter.Sync()
	t := themeOf(env)
	c.theme = t
	c.env = env
	open := reactive.Get(c.open)
	c.laidOpen = open
	c.progress = c.reveal.LayoutToggle(env, open, t.MotionSlow)
	if c.trigger != nil {
		return c.layoutTrigger(cs, env, open)
	}
	c.pad = t.FieldPad
	c.title.Color(pick(c.inter.IsInert(), t.MutedFg, t.Fg))
	c.titleSize = c.title.Layout(ggui.Loose(ggui.Sz(max(cs.MaxW-c.pad.Left-c.pad.Right-t.ControlSize-t.ControlGap, 0), cs.MaxH)), env)
	c.headerH = c.titleSize.H + c.pad.Top + c.pad.Bottom
	body := ggui.Constraints{MinW: cs.MinW, MaxW: cs.MaxW, MaxH: max(cs.MaxH-c.headerH, 0)}
	c.bodySize = ggui.Size{}
	if c.progress > 0 || open {
		c.bodySize = ggui.MeasureWidget(c.content, body, env)
	}
	return cs.Constrain(ggui.Sz(max(c.titleSize.W+c.pad.Left+c.pad.Right+t.ControlSize+t.ControlGap, c.bodySize.W), c.headerH+c.bodySize.H*c.progress))
}

// layoutTrigger is Layout for CollapsibleWith: the trigger at its own height
// across the width, and the content under it.
func (c *CollapsibleWidget) layoutTrigger(cs ggui.Constraints, env ggui.Env, open bool) ggui.Size {
	c.titleSize = ggui.MeasureWidget(c.trigger, ggui.Constraints{MinW: cs.MinW, MaxW: cs.MaxW, MaxH: cs.MaxH}, env)
	c.headerH = c.titleSize.H
	c.bodySize = ggui.Size{}
	if c.progress > 0 || open {
		c.bodySize = ggui.MeasureWidget(c.content, ggui.Constraints{MinW: cs.MinW, MaxW: cs.MaxW, MaxH: max(cs.MaxH-c.headerH, 0)}, env)
	}
	return cs.Constrain(ggui.Sz(max(c.titleSize.W, c.bodySize.W), c.headerH+c.bodySize.H*c.progress))
}

// Paint implements Widget.
func (c *CollapsibleWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(c.theme)
	open := reactive.Peek(c.open)
	// The body eases by itself; this is for a binding that is no signal,
	// whose change asks for no layout of its own.
	if open != c.laidOpen {
		ggui.Invalidate(c.env)
	}
	header := ggui.Rct(r.Origin, ggui.Sz(r.Size.W, c.headerH))
	c.headerAt = header
	if c.trigger != nil {
		// The header's region first, so a control inside the trigger sits
		// above it and keeps its input.
		c.inter.Hit(dst, header, c, ggui.CursorShapePointer)
		dst.Paint(c.trigger, header)
		FocusRing(dst, &c.inter, Ring{Theme: t, Rect: header, Radius: t.RadiusSm, Color: t.Ring, Motion: c.env.Motion(t.MotionFast)})
		controlkit.PaintDisclosure(dst, c.content, controlkit.Disclosure{At: ggui.Pt(r.Origin.X, r.Origin.Y+c.headerH), Width: r.Size.W, Size: c.bodySize, Progress: c.progress, Open: open})
		return
	}
	c.inter.Hit(dst, header, c, ggui.CursorShapePointer)
	hover := controlkit.Ease(dst, t, c.inter.Anchor(header), disclosureHoverSlot, pick(c.inter.Hovered && !c.inter.IsInert(), 1.0, 0.0), c.env.Motion(t.MotionFast))
	if hover > 0 {
		dst.FillRoundRect(header, t.Radius, fade(t.Muted, hover))
	}
	// The chevron turns from pointing right (0) to pointing down (1) with
	// the body it reveals.
	v := c.progress
	cx, cy := r.Origin.X+c.pad.Left+t.ControlSize*0.4, r.Origin.Y+c.headerH/2
	controlkit.PaintIconAt(dst, c.env, controlkit.IconMark{Role: icons.ChevronRight, Center: ggui.Pt(cx, cy), Size: t.IconSize, Color: t.MutedFg, Rotation: v * math.Pi / 2})
	dst.Paint(c.title, ggui.Rct(ggui.Pt(r.Origin.X+c.pad.Left+t.ControlSize+t.ControlGap, r.Origin.Y+c.pad.Top), c.titleSize))
	FocusRing(dst, &c.inter, Ring{Theme: t, Rect: header, Radius: t.Radius, Color: t.Ring, Motion: c.env.Motion(t.MotionFast)})
	controlkit.PaintDisclosure(dst, c.content, controlkit.Disclosure{At: ggui.Pt(r.Origin.X, r.Origin.Y+c.headerH), Width: r.Size.W, Size: c.bodySize, Progress: c.progress, Open: open})
}

// HandleKey implements KeyHandler: Space or Enter toggles.
func (c *CollapsibleWidget) HandleKey(ev ggui.KeyEvent) { c.inter.Keyboard(ev, c.toggle) }

// HandlePointer implements PointerHandler. The body is not the header: a
// move over a control in it passes.
func (c *CollapsibleWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if controlkit.Beyond(ev, c.headerAt) {
		return false
	}
	return c.inter.Pointer(ev, c.toggle)
}

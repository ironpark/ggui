package ui

import (
	"image/color"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// toggle is the shared body of Checkbox, Radio and Switch: a glyph, an
// optional label, hover and tap.
type toggle struct {
	inter ggui.Interactive
	label *widget.TextWidget
	onTap func()

	labelSize ggui.Size
	glyph     ggui.Size
	theme     *theme.Theme
	env       ggui.Env
	motion    time.Duration // MotionFast, or zero under reduced motion

	invalidProp  property.Value[bool] // set by Invalid or BindInvalid
	fieldInvalid bool                 // the Field around the control holds an error
	inCard       bool                 // a FieldCard around the control shows its focus
}

// toggleInvalidSlot eases the destructive halo of an invalid control.
var toggleInvalidSlot = ggui.NewSlot[*ggui.Motion]("toggle invalid")

// invalid reports whether the control failed validation: by its own
// Invalid, or by the error of the Field it sits in.
func (g *toggle) invalid() bool { return g.invalidProp.Get() || g.fieldInvalid }

// invalidAmount is how far the control is into the invalid state, from 0
// to 1, eased over the control's motion: what its border and halo follow.
func (g *toggle) invalidAmount(dst *ggui.Canvas, box ggui.Rect) float64 {
	return controlkit.Ease(dst, themeOrDefault(g.theme), g.inter.Anchor(box), toggleInvalidSlot, pick(g.invalid(), 1.0, 0.0), g.motion)
}

// stateRing draws what surrounds the glyph in box, over it: the destructive
// halo of an invalid control, at the invalidAmount given, and the keyboard
// focus ring, which is destructive too while invalid.
func (g *toggle) stateRing(dst *ggui.Canvas, box ggui.Rect, radius, invalid float64) {
	t := themeOrDefault(g.theme)
	if invalid > 0 && !g.inter.IsInert() {
		controlkit.HaloStroke(dst, box, radius, fade(t.Halo(destructiveRing(t)), invalid))
	}
	// In a FieldCard the ring is the card's, and the glyph keeps its
	// border: shadcn's group-has-[:focus-visible]/field-label:ring-0.
	if !g.inCard {
		FocusRing(dst, &g.inter, Ring{Theme: t, Rect: box, Radius: radius, Color: fieldRing(t, g.invalid()), Motion: g.motion})
	}
}

// layout takes the glyph size because each embedder sizes its own: a
// checkbox and a radio are square control glyphs, a switch is a track.
func (g *toggle) layout(c ggui.Constraints, env ggui.Env, glyph ggui.Size) ggui.Size {
	th := themeOrDefault(g.theme)
	g.inter.Sync()
	g.theme = themeOf(env)
	g.env = env
	g.motion = env.Motion(th.MotionFast)
	g.glyph = glyph
	g.fieldInvalid, _ = env.Get(fieldInvalid)
	g.inCard, _ = env.Get(inFieldCard)
	size := g.glyph
	if g.label != nil {
		// A label inherits the destructive text of an invalid Field, as
		// everything in shadcn's does.
		var col color.Color
		switch {
		case g.inter.IsInert():
			col = th.Disabled(th.Fg)
		case g.fieldInvalid:
			col = th.Destructive
		}
		g.label.Color(col)
		g.labelSize = g.label.Layout(ggui.Loose(ggui.Sz(max(c.MaxW-size.W-th.ControlGap, 0), c.MaxH)), env)
		size.W += th.ControlGap + g.labelSize.W
		size.H = max(size.H, g.labelSize.H)
	}
	return c.Constrain(size)
}

// paint registers the region and paints the label, and returns the Rect the
// glyph should be drawn in. The pointer lands on the control a little way
// outside the glyph as well, as shadcn's after:-inset-x-3 after:-inset-y-2
// has it: 12px to either side and 8px above and below.
func (g *toggle) paint(dst *ggui.Canvas, r ggui.Rect, handler ggui.Control) ggui.Rect {
	th := themeOrDefault(g.theme)
	glyph := mirrorHorizontal(ggui.Rct(ggui.Pt(r.Origin.X, r.Origin.Y+(r.Size.H-g.glyph.H)/2), g.glyph), r, g.env.Direction() == ggui.DirRTL)
	g.inter.HitReach(dst, r, outset(glyph, 1.5*th.Space, th.Space), handler, ggui.CursorShapeDefault)
	if g.label != nil {
		at := ggui.Pt(r.Origin.X+g.glyph.W+th.ControlGap, r.Origin.Y+(r.Size.H-g.labelSize.H)/2)
		dst.Paint(g.label, mirrorHorizontal(ggui.Rct(at, g.labelSize), r, g.env.Direction() == ggui.DirRTL))
	}
	return glyph
}

// outset is r grown by x to either side and by y above and below.
func outset(r ggui.Rect, x, y float64) ggui.Rect {
	return ggui.Rct(ggui.Pt(r.Origin.X-x, r.Origin.Y-y), ggui.Sz(r.Size.W+2*x, r.Size.H+2*y))
}

func (g *toggle) toggleInter() *ggui.Interactive { return &g.inter }

// HitID implements ggui.Identified.
func (g *toggle) HitID() any { return g.inter.HitID() }

// Adopt implements ggui.Adopter.
func (g *toggle) Adopt(prev any) {
	if p, ok := prev.(interface{ toggleInter() *ggui.Interactive }); ok {
		g.inter.Adopt(p.toggleInter())
		return
	}
	g.inter.Adopt(prev)
}

// Semantics implements ggui.Semantic.
func (g *toggle) Semantics() (ggui.Role, string) { return g.inter.Semantics() }

// SetName implements Named.
func (g *toggle) SetName(name string) { g.inter.SetName(name) }

// HasName implements Named.
func (g *toggle) HasName() bool { return g.inter.HasName() }

// ConsumesKey implements ggui.KeyConsumer.
func (g *toggle) ConsumesKey(ev ggui.KeyEvent) bool { return g.inter.ConsumesKey(ev) }

// HandleKey implements KeyHandler: Space or Enter toggles.
func (g *toggle) HandleKey(ev ggui.KeyEvent) { g.inter.Keyboard(ev, g.onTap) }

// HandlePointer implements PointerHandler.
func (g *toggle) HandlePointer(ev ggui.PointerEvent) bool { return g.inter.Pointer(ev, g.onTap) }

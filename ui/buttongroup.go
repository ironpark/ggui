package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/property"
	uitheme "github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ButtonGroupWidget joins several controls into one strip: the corners
// between two neighbours are squared and they share one border, so the row
// reads as a single control. Build one with ButtonGroup.
//
// It is a container and nothing more: it draws no frame of its own, and
// every child keeps its own tab stop, its own keyboard behavior and its own
// action. Outline buttons suit it best. A child learns where it sits from
// JoinedSidesKey; Button, Toggle, ButtonGroupText, the text fields and
// Select follow it, and a control that does not simply keeps its own
// corners.
//
// A ButtonGroupSeparator between two children draws a line where they have
// no border to tell them apart. A group whose children are groups keeps
// them a Space apart instead of joining them.
type ButtonGroupWidget struct {
	props        property.Owner
	children     []ggui.Widget
	vertical     bool
	rtl          bool
	name         property.Value[string]
	named        bool   // Name was called; otherwise the Strings name the strip
	resolvedName string // accessible name resolved at the last Layout

	theme *uitheme.Theme
	sizes []ggui.Size
	gap   float64       // between children, for a group of groups
	rings []joinedFocus // the children's rings of this paint, drawn over them all

	// What Paint hands to enclosed, made once: a closure a frame would be
	// garbage.
	paintDst  *ggui.Canvas
	paintRect ggui.Rect
	enclosed  func()
}

// ButtonGroup lines children up in one strip.
//
//	ui.ButtonGroup(
//		ui.Button("Copy", copyIt).Outline(),
//		ui.Button("Paste", pasteIt).Outline(),
//	)
func ButtonGroup(children ...ggui.Widget) *ButtonGroupWidget {
	g := &ButtonGroupWidget{children: children}
	g.enclosed = func() { g.paint(g.paintDst, g.paintRect) }
	return g
}

// Vertical stacks the children instead of lining them up.
func (g *ButtonGroupWidget) Vertical() *ButtonGroupWidget { g.vertical = true; return g }

// Name sets the accessible name of the strip.
func (g *ButtonGroupWidget) Name(s string) *ButtonGroupWidget {
	changed := g.name.Set(s)
	if !g.named {
		g.named = true
		changed = true
	}
	if changed {
		g.props.Changed()
	}
	return g
}

// BindName follows a non-nil accessible-name reader.
func (g *ButtonGroupWidget) BindName(r ggui.Readable[string]) *ButtonGroupWidget {
	property.Bind(&g.props, &g.name, r, "BindName")
	return g
}

// nested reports whether a child is itself a ButtonGroup, which makes this
// one a row of strips rather than a strip.
func (g *ButtonGroupWidget) nested() bool {
	for _, child := range g.children {
		if _, ok := child.(*ButtonGroupWidget); ok {
			return true
		}
	}
	return false
}

// sidesAt are the sides on which child i meets a neighbour.
func (g *ButtonGroupWidget) sidesAt(i int, nested bool) JoinedSides {
	if nested {
		return JoinedSides{}
	}
	before, after := i > 0, i < len(g.children)-1
	switch {
	case g.vertical:
		return JoinedSides{Top: before, Bottom: after}
	case g.rtl:
		return JoinedSides{Right: before, Left: after}
	}
	return JoinedSides{Left: before, Right: after}
}

// Layout implements ggui.Widget.
func (g *ButtonGroupWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer g.props.Layout().EndLayout()
	if g.named || g.name.Bound() {
		g.resolvedName = g.name.Get()
	} else {
		g.resolvedName = stringsOf(env).ButtonGroupName
	}
	g.theme = uitheme.Of(env)
	g.rtl = env.Direction() == ggui.DirRTL
	nested := g.nested()
	g.gap = pick(nested, g.theme.Space, 0)
	g.sizes = g.sizes[:0]
	var main, cross float64
	fields := 0
	for i, child := range g.children {
		if g.grows(child) {
			fields++
			g.sizes = append(g.sizes, ggui.Size{})
			continue
		}
		s := child.Layout(c.Loosen(), env.With(JoinedSidesKey, g.sidesAt(i, nested)))
		g.sizes = append(g.sizes, s)
		if g.vertical {
			main, cross = main+s.H, max(cross, s.W)
		} else {
			main, cross = main+s.W, max(cross, s.H)
		}
	}
	main += float64(max(len(g.children)-1, 0)) * g.gap
	// Text fields share the width the other children leave, as shadcn's
	// [&>input]:flex-1 has them do.
	if fields > 0 {
		share := c.Loosen()
		share.MaxW = max(c.MaxW-main, 0) / float64(fields)
		for i, child := range g.children {
			if g.grows(child) {
				s := child.Layout(share, env.With(JoinedSidesKey, g.sidesAt(i, nested)))
				g.sizes[i] = s
				main, cross = main+s.W, max(cross, s.H)
			}
		}
	}
	out := c.Constrain(pick(g.vertical, ggui.Sz(cross, main), ggui.Sz(main, cross)))
	g.stretch(c, env, pick(g.vertical, out.W, out.H), nested)
	return out
}

// stretch stretches the children across the strip, as align-items:
// stretch does, so one that came out shorter than cross is laid out again
// at it.
func (g *ButtonGroupWidget) stretch(c ggui.Constraints, env ggui.Env, cross float64, nested bool) {
	for i, child := range g.children {
		s := g.sizes[i]
		if pick(g.vertical, s.W, s.H) == cross {
			continue
		}
		tight := ggui.Constraints{MinW: cross, MaxW: cross, MaxH: c.MaxH}
		if !g.vertical {
			tight = ggui.Constraints{MinH: cross, MaxH: cross, MaxW: c.MaxW}
			if g.grows(child) {
				tight.MinW, tight.MaxW = s.W, s.W
			}
		}
		g.sizes[i] = child.Layout(tight, env.With(JoinedSidesKey, g.sidesAt(i, nested)))
	}
}

// grows reports whether child takes the width the others leave: a text
// field, a number input or an input group in a horizontal group.
func (g *ButtonGroupWidget) grows(child ggui.Widget) bool {
	switch child.(type) {
	case *TextFieldWidget, *NumberInputWidget, *InputGroupWidget:
		return !g.vertical
	}
	return false
}

// Paint implements ggui.Widget. The strip is one group, so a screen reader
// reads the actions as belonging together.
func (g *ButtonGroupWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Node(r, ggui.Node{Role: ggui.RoleToolbar, Name: g.resolvedName}, func(dst *ggui.Canvas) {
		// The children find the group by what encloses them: one painted
		// here is joined, one in a popup a child opened is not.
		g.paintDst, g.paintRect = dst, r
		dst.Enclose(g, g.enclosed)
		g.paintDst = nil
	})
}

// ring takes the ring of a child being painted, to draw once every child
// is. There may be two while focus moves: the one easing out around the
// child that had it and the one easing in around the child that has it.
func (g *ButtonGroupWidget) ring(f joinedFocus) { g.rings = append(g.rings, f) }

// ringAt is the ring handed over for the child painted in r, if any.
func (g *ButtonGroupWidget) ringAt(r ggui.Rect) (joinedFocus, bool) {
	for _, f := range g.rings {
		if f.rect == r {
			return f, true
		}
	}
	return joinedFocus{}, false
}

func (g *ButtonGroupWidget) paint(dst *ggui.Canvas, r ggui.Rect) {
	g.rings = g.rings[:0]
	cross := pick(g.vertical, r.Size.W, r.Size.H)
	at := r.Origin
	for i, child := range g.children {
		s := g.sizes[i]
		box := ggui.Rct(at, pick(g.vertical, ggui.Sz(cross, s.H), ggui.Sz(s.W, cross)))
		dst.Paint(child, mirrorHorizontal(box, r, g.rtl && !g.vertical))
		at = at.Add(pick(g.vertical, ggui.Pt(0, s.H+g.gap), ggui.Pt(s.W+g.gap, 0)))
	}
	// Nothing clips the children, and their rings are drawn last: a halo
	// lies over the neighbours, as shadcn's focus-visible:z-10 has it.
	for i := range g.rings {
		g.rings[i].paint(dst)
	}
}

// ButtonGroupSeparatorWidget is a line between two children of a
// ButtonGroup. Build one with ButtonGroupSeparator.
type ButtonGroupSeparatorWidget struct {
	theme *uitheme.Theme
	flat  bool // a horizontal line, in a vertical group
}

// ButtonGroupSeparator creates a line in the InputBorder color to put
// between two children of a ButtonGroup that have no border between them,
// as the two halves of a split button have none. It runs across the strip,
// whichever way the group is laid out.
//
//	ui.ButtonGroup(
//		ui.Button("Merge", merge).Secondary(),
//		ui.ButtonGroupSeparator(),
//		ui.ButtonWith(ui.Icon(icons.ChevronDown), more).Secondary().Size(ui.ButtonIcon).Name("More"),
//	)
func ButtonGroupSeparator() *ButtonGroupSeparatorWidget { return &ButtonGroupSeparatorWidget{} }

// Layout implements ggui.Widget.
func (s *ButtonGroupSeparatorWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s.theme = uitheme.Of(env)
	sides := joinedSidesOf(env)
	s.flat = sides.Top || sides.Bottom
	w := s.theme.BorderWidth
	return c.Constrain(pick(s.flat, ggui.Sz(c.MinW, w), ggui.Sz(w, c.MinH)))
}

// Paint implements ggui.Widget. The line stops a border's width short of
// each end, as shadcn's my-px has it.
func (s *ButtonGroupSeparatorWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	w := s.theme.BorderWidth
	if s.flat {
		r = ggui.Rct(r.Origin.Add(ggui.Pt(w, 0)), ggui.Sz(max(r.Size.W-2*w, 0), r.Size.H))
	} else {
		r = ggui.Rct(r.Origin.Add(ggui.Pt(0, w)), ggui.Sz(r.Size.W, max(r.Size.H-2*w, 0)))
	}
	dst.FillRect(r, s.theme.InputBorder)
}

// ButtonGroupTextWidget is a caption inside a ButtonGroup: a unit, a
// prefix or a label on the Muted surface, bordered and joined as the
// controls beside it are. Build one with ButtonGroupText.
type ButtonGroupTextWidget struct {
	child ggui.Widget
	theme *uitheme.Theme
	sides JoinedSides
	size  ggui.Size // the child's
	pad   float64
}

// ButtonGroupText creates a text caption for a ButtonGroup.
//
//	ui.ButtonGroup(ui.ButtonGroupText("https://"), ui.TextField(host))
func ButtonGroupText(label string) *ButtonGroupTextWidget {
	return ButtonGroupTextWith(widget.Text(label).NoWrap())
}

// ButtonGroupTextWith is ButtonGroupText around any content, such as an icon
// beside a label.
func ButtonGroupTextWith(child ggui.Widget) *ButtonGroupTextWidget {
	return &ButtonGroupTextWidget{child: child}
}

// ButtonGroupTextOf is ButtonGroupText around any content, such as an icon
// beside a label.
//
// Deprecated: use ButtonGroupTextWith.
func ButtonGroupTextOf(child ggui.Widget) *ButtonGroupTextWidget {
	return ButtonGroupTextWith(child)
}

// Layout implements ggui.Widget.
func (x *ButtonGroupTextWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	t := uitheme.Of(env)
	x.theme, x.pad = t, t.ButtonPad.Left
	x.sides, env = takeJoinedSides(env)
	inner := ggui.Loose(ggui.Sz(max(c.MaxW-2*x.pad, 0), max(c.MaxH-2*t.BorderWidth, 0)))
	x.size = x.child.Layout(inner, env.WithText(t.Text.Merge(t.Label).Merge(ggui.TextStyle{Color: t.Fg})))
	return c.Constrain(ggui.Sz(x.size.W+2*x.pad, x.size.H+2*t.BorderWidth))
}

// Baseline implements ggui.Baseliner: the content's, at the top border. It
// is the one measured, before a ButtonGroup stretched the caption.
func (x *ButtonGroupTextWidget) Baseline() (float64, bool) {
	if child, ok := x.child.(ggui.Baseliner); ok {
		base, ok := child.Baseline()
		return base + x.theme.BorderWidth, ok
	}
	return 0, false
}

// Paint implements ggui.Widget.
func (x *ButtonGroupTextWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := x.theme
	paintJoinedBox(dst, joinedBox{rect: r, radius: t.Radius, sides: x.sides.within(dst)}, t.Muted, t.BorderWidth, t.Border)
	dst.Paint(x.child, ggui.Rct(ggui.Pt(r.Origin.X+x.pad, r.Origin.Y+(r.Size.H-x.size.H)/2), x.size))
}

package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// AlertWidget is an inline notice with a title, description and optional
// icon and action.
type AlertWidget struct {
	widgetseal.Impl
	props              property.Owner
	title, description *widget.TextWidget
	action             ggui.Widget
	role               icons.Role // the leading icon; empty is none
	destructive        bool
	box                *widget.BoxWidget
	stale              bool // Icon or Action changed what box should hold
	row                *widget.RowWidget
	column             *widget.ColumnWidget
	icon               *icons.Widget
	iconBox            *widget.BoxWidget
	actionSize         ggui.Size
	inset              float64 // of the action from the top and trailing edges
	rtl                bool
}

// Alert creates an inline notice. It does not interrupt focus or open a
// modal. An empty description is left out.
func Alert(title, description string) *AlertWidget {
	a := &AlertWidget{title: widget.Text(title)}
	if description != "" {
		a.description = widget.Text(description)
	}
	return a
}

// Destructive uses the theme's Destructive color for the heading, the
// description and the icon.
func (a *AlertWidget) Destructive() *AlertWidget {
	defer property.Watch(&a.props, &a.destructive)()
	a.destructive = true
	return a
}

// Icon leads the notice with the icon of role, in the color of its title.
// An empty role removes it.
func (a *AlertWidget) Icon(role icons.Role) *AlertWidget {
	if role != a.role {
		a.role, a.stale = role, true // the next layout builds the box around it
	}
	return a
}

// Action places a widget at the notice's top right, such as a retry
// button; the text keeps clear of it.
func (a *AlertWidget) Action(w ggui.Widget) *AlertWidget {
	a.action, a.stale = w, true // the next layout builds the box around it
	return a
}

// Layout implements ggui.Widget.
func (a *AlertWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer a.props.Layout().EndLayout()
	t := theme.Of(env)
	fg := t.CardFg
	if a.destructive {
		fg = t.Destructive
	}
	setTextStyle(a.title, t.Text.Merge(t.Label)).Color(fg)
	if a.description != nil {
		setTextStyle(a.description, t.Text).Color(pick(a.destructive, fade(t.Destructive, .9), t.MutedFg))
	}
	// The box, row and column are built once, and again only after Icon
	// or Action changes what they hold, so their layout caches survive a
	// relayout.
	if a.box == nil || a.stale {
		text := []ggui.Widget{a.title}
		if a.description != nil {
			text = append(text, a.description)
		}
		a.column = widget.Column(text...).Align(widget.AlignStretch)
		parts := []ggui.Widget{}
		a.icon, a.iconBox = nil, nil
		if a.role != "" {
			a.icon = Icon(a.role)
			a.iconBox = widget.Box(a.icon)
			parts = append(parts, a.iconBox)
		}
		a.row = widget.Row(append(parts, widget.Expanded(a.column))...).Align(widget.AlignStart)
		a.box = widget.Box(a.row)
		a.stale = false
	}
	if a.icon != nil {
		// Level with the title's line rather than its top.
		a.icon.Size(t.IconSize).Color(fg)
		a.iconBox.Pad(t.Space/4, 0, 0, 0)
	}
	a.column.Gap(t.Space / 4)
	a.row.Gap(t.Space)
	a.rtl = env.Direction() == ggui.DirRTL
	pad := ggui.Insets(t.Space, t.Space*1.25)
	a.inset, a.actionSize = t.Space, ggui.Size{}
	if a.action != nil {
		// The action hangs at the top trailing edge, and the text stops short
		// of it by the action's own width. shadcn reserves a fixed pr-18,
		// 72px, for an action it places absolutely: an action wider than
		// 56px runs over the text there, and a narrower one leaves the
		// text short of room it could have had.
		a.actionSize = ggui.MeasureWidget(a.action, ggui.Loose(ggui.Sz(max(0, c.MaxW-2*a.inset), max(0, c.MaxH-2*a.inset))), env)
		reserve := a.inset + a.actionSize.W + t.Space
		if a.rtl {
			pad.Left = reserve
		} else {
			pad.Right = reserve
		}
	}
	a.box.Padding(pad).Fill(t.Card).Border(t.BorderWidth, t.Border).Radius(t.Radius)
	size := a.box.Layout(c, env)
	if a.action != nil {
		size.H = max(size.H, a.actionSize.H+2*a.inset)
	}
	return c.Constrain(size)
}

// Paint implements ggui.Widget. The notice is a status to a screen reader,
// the nearest there is to shadcn's role="alert", holding its text and its
// action.
func (a *AlertWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleStatus}, func(dst *ggui.Canvas) {
		dst.Paint(a.box, r)
		if a.action != nil {
			at := ggui.Rct(ggui.Pt(r.Origin.X+r.Size.W-a.inset-a.actionSize.W, r.Origin.Y+a.inset), a.actionSize)
			dst.Paint(a.action, mirrorHorizontal(at, r, a.rtl))
		}
	})
}

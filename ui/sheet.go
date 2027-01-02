package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// SheetSide selects which window edge a SheetOverlay docks against.
type SheetSide uint8

const (
	SheetRight SheetSide = iota
	SheetLeft
	SheetTop
	SheetBottom
)

// DrawerSide selects which window edge a DrawerOverlay docks against.
type DrawerSide uint8

const (
	DrawerBottom DrawerSide = iota
	DrawerTop
	DrawerLeft
	DrawerRight
)

// SheetOverlay is an immutable, non-Widget ggui.Overlay describing an
// edge-docked sheet hosted on LayerSheet (20). Present it declaratively with
// b.Present(open, ui.Sheet(...)) or imperatively with u.Present(ui.Sheet(...)).
type SheetOverlay struct {
	ggui.OverlaySeal
	side        SheetSide
	content     ggui.Widget
	title       string
	name        string
	description string
	footer      []ggui.Widget
	extent      float64
	compact     bool
	dismissible bool
	hideClose   bool
	onDismiss   func()
	motion      overlayMotion
}

// Sheet creates a non-Widget ggui.Overlay hosted on LayerSheet (20) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=true.
func Sheet(side SheetSide, content ggui.Widget) SheetOverlay {
	return SheetOverlay{
		side:        side,
		content:     content,
		dismissible: true,
	}
}

// Title sets an optional heading and accessible name for the sheet.
func (s SheetOverlay) Title(v string) SheetOverlay {
	s.title = v
	return s
}

// Description adds optional muted text under the sheet heading.
func (s SheetOverlay) Description(v string) SheetOverlay {
	s.description = v
	return s
}

// Footer adds stacked action widgets along the foot of the sheet.
func (s SheetOverlay) Footer(actions ...ggui.Widget) SheetOverlay {
	s.footer = append([]ggui.Widget(nil), actions...)
	return s
}

// Name sets an accessible name without adding a visible heading.
func (s SheetOverlay) Name(v string) SheetOverlay {
	s.name = v
	return s
}

// Compact removes the outer panel padding for content that owns its spacing.
func (s SheetOverlay) Compact() SheetOverlay {
	s.compact = true
	return s
}

// Extent sets the width (left/right) or height (top/bottom) of the sheet.
func (s SheetOverlay) Extent(v float64) SheetOverlay {
	s.extent = max(v, 0)
	return s
}

// Dismissible controls whether clicking the scrim closes the sheet.
func (s SheetOverlay) Dismissible(v bool) SheetOverlay {
	s.dismissible = v
	return s
}

// CloseButton controls whether the sheet shows a close button.
func (s SheetOverlay) CloseButton(show bool) SheetOverlay {
	s.hideClose = !show
	return s
}

// OnDismiss registers a callback invoked when the sheet closes.
func (s SheetOverlay) OnDismiss(fn func()) SheetOverlay {
	s.onDismiss = fn
	return s
}

// Animated enables edge-matched SlidePercent enter/exit transitions for the
// sheet panel and a direct alpha fade for the backdrop scrim.
func (s SheetOverlay) Animated() SheetOverlay {
	s.motion = dockDefaultMotion(sheetSideToInternal(s.side))
	return s
}

// In sets the declarative enter transition for the sheet panel.
func (s SheetOverlay) In(tr ggui.Transition) SheetOverlay {
	s.motion = s.motion.withIn(tr)
	return s
}

// Out sets the declarative exit transition for the sheet panel.
func (s SheetOverlay) Out(tr ggui.Transition) SheetOverlay {
	s.motion = s.motion.withOut(tr)
	return s
}

// InOut sets the same declarative transition for both enter and exit of the
// sheet panel.
func (s SheetOverlay) InOut(tr ggui.Transition) SheetOverlay {
	s.motion = s.motion.withInOut(tr)
	return s
}

// ScrimOut overrides the exit transition used to fade the sheet backdrop scrim.
func (s SheetOverlay) ScrimOut(tr ggui.Transition) SheetOverlay {
	s.motion = s.motion.withScrimOut(tr)
	return s
}

// OverlaySpec implements ggui.Overlay.
func (s SheetOverlay) OverlaySpec() ggui.OverlaySpec {
	spec := s
	return ggui.OverlaySpec{
		Layer:          ggui.LayerSheet,
		Modal:          true,
		TrapFocus:      true,
		DismissOnEsc:   true,
		DismissOnScrim: spec.dismissible,
		Scrim:          themeScrimColor{},
		ScrimOut:       spec.motion.scrimOut,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			return newDockedOverlayWidget(dockSpec{
				side:        sheetSideToInternal(spec.side),
				content:     spec.content,
				title:       spec.title,
				name:        spec.name,
				description: spec.description,
				footer:      spec.footer,
				extent:      spec.extent,
				compact:     spec.compact,
				hideClose:   spec.hideClose,
				drawer:      false,
				motion:      spec.motion,
			}, close)
		},
	}
}

// DrawerOverlay is an immutable, non-Widget ggui.Overlay describing an
// edge-docked drawer hosted on LayerSheet (20). Present it declaratively with
// b.Present(open, ui.Drawer(...)) or imperatively with u.Present(ui.Drawer(...)).
type DrawerOverlay struct {
	ggui.OverlaySeal
	side        DrawerSide
	content     ggui.Widget
	title       string
	name        string
	description string
	footer      []ggui.Widget
	extent      float64
	compact     bool
	dismissible bool
	hideClose   bool
	handleBar   bool
	onDismiss   func()
	motion      overlayMotion
}

// Drawer creates a non-Widget ggui.Overlay hosted on LayerSheet (20) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, DismissOnScrim=true, and
// CloseButton(false) by default.
func Drawer(side DrawerSide, content ggui.Widget) DrawerOverlay {
	return DrawerOverlay{
		side:        side,
		content:     content,
		dismissible: true,
		hideClose:   true,
	}
}

// Title sets an optional heading and accessible name for the drawer.
func (d DrawerOverlay) Title(v string) DrawerOverlay {
	d.title = v
	return d
}

// Description adds optional muted text under the drawer heading.
func (d DrawerOverlay) Description(v string) DrawerOverlay {
	d.description = v
	return d
}

// Footer adds stacked action widgets along the foot of the drawer.
func (d DrawerOverlay) Footer(actions ...ggui.Widget) DrawerOverlay {
	d.footer = append([]ggui.Widget(nil), actions...)
	return d
}

// Name sets an accessible name without adding a visible heading.
func (d DrawerOverlay) Name(v string) DrawerOverlay {
	d.name = v
	return d
}

// Compact removes the outer panel padding for content that owns its spacing.
func (d DrawerOverlay) Compact() DrawerOverlay {
	d.compact = true
	return d
}

// Extent sets the height (bottom/top) or width (left/right) of the drawer.
func (d DrawerOverlay) Extent(v float64) DrawerOverlay {
	d.extent = max(v, 0)
	return d
}

// Dismissible controls whether clicking the scrim closes the drawer.
func (d DrawerOverlay) Dismissible(v bool) DrawerOverlay {
	d.dismissible = v
	return d
}

// CloseButton controls whether the drawer shows a close button.
func (d DrawerOverlay) CloseButton(show bool) DrawerOverlay {
	d.hideClose = !show
	return d
}

// HandleBar controls whether a bottom drawer shows the grab handle strip.
func (d DrawerOverlay) HandleBar(show bool) DrawerOverlay {
	d.handleBar = show
	return d
}

// OnDismiss registers a callback invoked when the drawer closes.
func (d DrawerOverlay) OnDismiss(fn func()) DrawerOverlay {
	d.onDismiss = fn
	return d
}

// Animated enables edge-matched SlidePercent enter/exit transitions for the
// drawer panel and a direct alpha fade for the backdrop scrim.
func (d DrawerOverlay) Animated() DrawerOverlay {
	d.motion = dockDefaultMotion(drawerSideToInternal(d.side))
	return d
}

// In sets the declarative enter transition for the drawer panel.
func (d DrawerOverlay) In(tr ggui.Transition) DrawerOverlay {
	d.motion = d.motion.withIn(tr)
	return d
}

// Out sets the declarative exit transition for the drawer panel.
func (d DrawerOverlay) Out(tr ggui.Transition) DrawerOverlay {
	d.motion = d.motion.withOut(tr)
	return d
}

// InOut sets the same declarative transition for both enter and exit of the
// drawer panel.
func (d DrawerOverlay) InOut(tr ggui.Transition) DrawerOverlay {
	d.motion = d.motion.withInOut(tr)
	return d
}

// ScrimOut overrides the exit transition used to fade the drawer backdrop scrim.
func (d DrawerOverlay) ScrimOut(tr ggui.Transition) DrawerOverlay {
	d.motion = d.motion.withScrimOut(tr)
	return d
}

// OverlaySpec implements ggui.Overlay.
func (d DrawerOverlay) OverlaySpec() ggui.OverlaySpec {
	spec := d
	return ggui.OverlaySpec{
		Layer:          ggui.LayerSheet,
		Modal:          true,
		TrapFocus:      true,
		DismissOnEsc:   true,
		DismissOnScrim: spec.dismissible,
		Scrim:          themeScrimColor{},
		ScrimOut:       spec.motion.scrimOut,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			return newDockedOverlayWidget(dockSpec{
				side:        drawerSideToInternal(spec.side),
				content:     spec.content,
				title:       spec.title,
				name:        spec.name,
				description: spec.description,
				footer:      spec.footer,
				extent:      spec.extent,
				compact:     spec.compact,
				hideClose:   spec.hideClose,
				handleBar:   spec.handleBar,
				drawer:      true,
				motion:      spec.motion,
			}, close)
		},
	}
}

func sheetSideToInternal(s SheetSide) sheetSide {
	switch s {
	case SheetLeft:
		return sheetLeft
	case SheetTop:
		return sheetTop
	case SheetBottom:
		return sheetBottom
	default:
		return sheetRight
	}
}

func drawerSideToInternal(s DrawerSide) sheetSide {
	switch s {
	case DrawerTop:
		return sheetTop
	case DrawerLeft:
		return sheetLeft
	case DrawerRight:
		return sheetRight
	default:
		return sheetBottom
	}
}

type dockSpec struct {
	side        sheetSide
	content     ggui.Widget
	title       string
	name        string
	description string
	footer      []ggui.Widget
	extent      float64
	compact     bool
	hideClose   bool
	handleBar   bool
	drawer      bool
	motion      overlayMotion
}

type dockedOverlayWidget struct {
	widgetseal.Impl
	spec      dockSpec
	title     *widget.TextWidget
	desc      *widget.TextWidget
	closeBtn  *ButtonWidget
	header    *widget.ColumnWidget
	bodyCol   *widget.ColumnWidget
	footerCol *widget.ColumnWidget
	col       *widget.ColumnWidget
	panel     *widget.BoxWidget
	surface   ggui.Widget
	panelSize ggui.Size
	closeSize ggui.Size
	env       ggui.Env
}

type dockedPanelWidget struct {
	widgetseal.Impl
	w *dockedOverlayWidget
}

func (p *dockedPanelWidget) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(p.w.panelSize)
}

func (p *dockedPanelWidget) Paint(dst *ggui.Canvas, panelRect ggui.Rect) {
	p.w.paintPanel(dst, panelRect)
}

func newDockedOverlayWidget(spec dockSpec, close func()) *dockedOverlayWidget {
	w := &dockedOverlayWidget{spec: spec}
	var sections []ggui.Widget
	var headerLines []ggui.Widget
	if spec.title != "" {
		w.title = Heading(spec.title).LineHeight(1.5)
		headerLines = append(headerLines, w.title)
	}
	if spec.description != "" {
		w.desc = widget.Text(spec.description)
		headerLines = append(headerLines, w.desc)
	}
	if len(headerLines) > 0 {
		w.header = widget.Column(headerLines...).Align(widget.AlignStretch)
		sections = append(sections, w.header)
	}
	fillHeight := spec.side == sheetLeft || spec.side == sheetRight || spec.extent > 0
	if len(spec.footer) > 0 {
		w.footerCol = widget.Column(spec.footer...).Align(widget.AlignStretch)
	}
	if fillHeight && w.footerCol != nil {
		if spec.content != nil {
			sections = append(sections, widget.Flexible(spec.content))
		}
		w.bodyCol = widget.Column(sections...).Align(widget.AlignStretch)
		w.col = widget.Column(widget.Expanded(w.bodyCol), w.footerCol).Align(widget.AlignStretch)
	} else {
		if spec.content != nil {
			sections = append(sections, spec.content)
		}
		if w.footerCol != nil {
			sections = append(sections, w.footerCol)
		}
		w.col = widget.Column(sections...).Align(widget.AlignStretch)
	}
	if !spec.hideClose {
		w.closeBtn = ButtonWith(Icon(icons.Close), func(ggui.UI) { close() }).Ghost().Size(ButtonIconSmall)
		w.closeBtn.defaultWords = func(s *Strings) string { return s.Close }
	}
	w.panel = widget.Box(w.col)
	w.surface = spec.motion.wrap(&dockedPanelWidget{w: w})
	return w
}

func (w *dockedOverlayWidget) Semantics() (ggui.Role, string) {
	name := w.spec.name
	if name == "" {
		name = w.spec.title
	}
	if name == "" {
		if w.spec.drawer {
			name = "Drawer"
		} else {
			name = "Sheet"
		}
	}
	return ggui.RoleDialog, name
}

func (w *dockedOverlayWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	w.env = env
	t := theme.Of(env)
	if w.title != nil {
		w.title.LineHeight(1.5).Color(t.PopoverFg)
	}
	if w.desc != nil {
		setTextStyle(w.desc, mutedText(&t))
	}
	if w.header != nil {
		w.header.Gap(t.Space / 4)
	}
	if w.bodyCol != nil {
		w.bodyCol.Gap(t.Space * 2)
	}
	if w.footerCol != nil {
		w.footerCol.Gap(t.Space)
	}
	w.col.Gap(t.Space * 2)
	pad := pick(w.spec.compact, ggui.EdgeInsets{}, t.CardPad)
	if w.spec.drawer && w.spec.side == sheetBottom && w.spec.handleBar {
		pad.Top += drawerHandleStrip
	}
	w.panel.Padding(pad).Fill(t.Popover).Outline(t.BorderWidth, t.Border)
	if w.spec.drawer {
		r := t.RadiusXl
		switch w.spec.side {
		case sheetBottom:
			w.panel.Corners(ggui.Corners{TopLeft: r, TopRight: r})
		case sheetTop:
			w.panel.Corners(ggui.Corners{BottomLeft: r, BottomRight: r})
		case sheetLeft:
			w.panel.Corners(ggui.Corners{TopRight: r, BottomRight: r})
		case sheetRight:
			w.panel.Corners(ggui.Corners{TopLeft: r, BottomLeft: r})
		}
	}

	hasViewport := c.MaxW < ggui.Unbounded && c.MaxH < ggui.Unbounded
	screen := c.Max()
	var cs ggui.Constraints
	switch w.spec.side {
	case sheetLeft, sheetRight:
		ext := w.spec.extent
		if ext <= 0 {
			ext = sheetWidth
		}
		if hasViewport {
			ext = min(ext, screen.W*sheetWidthShare)
			cs = ggui.Constraints{MinW: ext, MaxW: ext, MinH: screen.H, MaxH: screen.H}
		} else {
			cs = ggui.Constraints{MinW: ext, MaxW: ext, MaxH: ggui.Unbounded}
		}
	default: // sheetTop, sheetBottom
		if hasViewport {
			maxH := max(0, screen.H-drawerHeadroom)
			if w.spec.extent > 0 {
				ext := min(w.spec.extent, screen.H)
				cs = ggui.Constraints{MinW: screen.W, MaxW: screen.W, MinH: ext, MaxH: ext}
			} else {
				cs = ggui.Constraints{MinW: screen.W, MaxW: screen.W, MaxH: maxH}
			}
		} else {
			cs = ggui.Loose(ggui.Sz(sheetWidth, ggui.Unbounded))
		}
	}
	w.panelSize = w.panel.Layout(cs, env.WithText(ggui.TextStyle{Color: t.PopoverFg}))
	if w.closeBtn != nil {
		w.closeSize = w.closeBtn.Layout(ggui.Loose(w.panelSize), env)
	}
	ggui.MeasureWidget(w.surface, ggui.Tight(w.panelSize), env)
	if hasViewport {
		return c.Constrain(screen)
	}
	return c.Constrain(w.panelSize)
}

func (w *dockedOverlayWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	var at ggui.Point
	switch w.spec.side {
	case sheetRight:
		at = ggui.Pt(r.Origin.X+max(0, r.Size.W-w.panelSize.W), r.Origin.Y)
	case sheetLeft:
		at = r.Origin
	case sheetTop:
		at = r.Origin
	case sheetBottom:
		at = ggui.Pt(r.Origin.X, r.Origin.Y+max(0, r.Size.H-w.panelSize.H))
	}
	panelRect := ggui.Rct(at, w.panelSize)
	dst.Paint(w.surface, panelRect)
}

func (w *dockedOverlayWidget) paintPanel(dst *ggui.Canvas, panelRect ggui.Rect) {
	t := theme.Of(w.env)
	controlkit.PaintShadows(dst, panelRect, 0, t.OverlayShadow, t.OverlayContact)
	space, muted := t.Space, t.Muted
	dst.DescribeNode(panelRect, w, func(dst *ggui.Canvas) {
		sink := overlaySurfaceSink{owner: w, rtl: w.env.Direction() == ggui.DirRTL}
		dst.HitPointer(panelRect, sink)
		dst.HitWithin(panelRect, sink)
		dst.Paint(w.panel, panelRect)
		if w.spec.drawer && w.spec.side == sheetBottom && w.spec.handleBar {
			grip := ggui.Rct(
				ggui.Pt(panelRect.Origin.X+(panelRect.Size.W-drawerHandleWidth)/2, panelRect.Origin.Y+space),
				ggui.Sz(drawerHandleWidth, drawerHandleHeight),
			)
			dst.FillRoundRect(grip, drawerHandleHeight/2, muted)
		}
		if w.closeBtn != nil {
			inset := space * 1.5
			btnRect := ggui.Rct(
				ggui.Pt(panelRect.Origin.X+panelRect.Size.W-w.closeSize.W-inset, panelRect.Origin.Y+inset),
				w.closeSize,
			)
			dst.Paint(w.closeBtn, mirrorHorizontal(btnRect, panelRect, w.env.Direction() == ggui.DirRTL))
		}
	})
}

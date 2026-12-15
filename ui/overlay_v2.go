package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

var defaultOverlayScrim = color.NRGBA{A: 128}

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

// ModalOverlaySpec is an immutable, non-Widget ggui.Overlay describing a
// centered modal dialog hosted on LayerModal (30).
type ModalOverlaySpec struct {
	ggui.OverlaySeal
	title       string
	description string
	body        ggui.Widget
	footer      []ggui.Widget
	width       float64
	dismissible bool
	hideClose   bool
	onDismiss   func()
}

// ModalOverlay creates a non-Widget ggui.Overlay hosted on LayerModal (30) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=true.
func ModalOverlay(title string, body ggui.Widget) ModalOverlaySpec {
	return ModalOverlaySpec{
		title:       title,
		body:        body,
		width:       dialogWidth,
		dismissible: true,
	}
}

// Description adds muted supporting text under the modal title.
func (m ModalOverlaySpec) Description(s string) ModalOverlaySpec {
	m.description = s
	return m
}

// Footer adds action widgets along the modal's bottom band.
func (m ModalOverlaySpec) Footer(actions ...ggui.Widget) ModalOverlaySpec {
	m.footer = append([]ggui.Widget(nil), actions...)
	return m
}

// Width sets the maximum width of the modal panel.
func (m ModalOverlaySpec) Width(w float64) ModalOverlaySpec {
	m.width = max(w, 0)
	return m
}

// Dismissible controls whether clicking the backdrop scrim closes the modal.
func (m ModalOverlaySpec) Dismissible(v bool) ModalOverlaySpec {
	m.dismissible = v
	return m
}

// CloseButton controls whether the top-right close button is shown.
func (m ModalOverlaySpec) CloseButton(show bool) ModalOverlaySpec {
	m.hideClose = !show
	return m
}

// OnDismiss registers a callback invoked when the modal is dismissed.
func (m ModalOverlaySpec) OnDismiss(fn func()) ModalOverlaySpec {
	m.onDismiss = fn
	return m
}

// OverlaySpec implements ggui.Overlay.
func (m ModalOverlaySpec) OverlaySpec() ggui.OverlaySpec {
	spec := m
	return ggui.OverlaySpec{
		Layer:          ggui.LayerModal,
		Modal:          true,
		TrapFocus:      true,
		Scrim:          defaultOverlayScrim,
		DismissOnEsc:   true,
		DismissOnScrim: spec.dismissible,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			return newCenteredModalWidget(spec, close)
		},
	}
}

// AlertOverlaySpec is an immutable, non-Widget ggui.Overlay describing a
// confirmation alert hosted on LayerModal (30) that cannot be dismissed by
// clicking the scrim.
type AlertOverlaySpec struct {
	ggui.OverlaySeal
	title        string
	desc         string
	confirmLabel string
	onConfirm    func()
	cancelLabel  string
	onCancel     func()
	destructive  bool
	width        float64
	onDismiss    func()
}

// AlertOverlay creates a non-Widget ggui.Overlay hosted on LayerModal (30) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=false.
func AlertOverlay(title, desc string) AlertOverlaySpec {
	return AlertOverlaySpec{
		title: title,
		desc:  desc,
		width: dialogWidth,
	}
}

// Confirm configures the confirming action label and callback.
func (a AlertOverlaySpec) Confirm(label string, fn func()) AlertOverlaySpec {
	a.confirmLabel = label
	a.onConfirm = fn
	return a
}

// Destructive styles the confirming button using the theme's destructive variant.
func (a AlertOverlaySpec) Destructive() AlertOverlaySpec {
	a.destructive = true
	return a
}

// Cancel overrides the cancelling button label.
func (a AlertOverlaySpec) Cancel(label string) AlertOverlaySpec {
	a.cancelLabel = label
	return a
}

// OnCancel registers a callback invoked when the alert is cancelled.
func (a AlertOverlaySpec) OnCancel(fn func()) AlertOverlaySpec {
	a.onCancel = fn
	return a
}

// Width sets the maximum width of the alert panel.
func (a AlertOverlaySpec) Width(w float64) AlertOverlaySpec {
	a.width = max(w, 0)
	return a
}

// OnDismiss registers a callback invoked when the alert closes.
func (a AlertOverlaySpec) OnDismiss(fn func()) AlertOverlaySpec {
	a.onDismiss = fn
	return a
}

// OverlaySpec implements ggui.Overlay.
func (a AlertOverlaySpec) OverlaySpec() ggui.OverlaySpec {
	spec := a
	return ggui.OverlaySpec{
		Layer:          ggui.LayerModal,
		Modal:          true,
		TrapFocus:      true,
		Scrim:          defaultOverlayScrim,
		DismissOnEsc:   true,
		DismissOnScrim: false,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			return newAlertModalWidget(spec, close)
		},
	}
}

// SheetOverlaySpec is an immutable, non-Widget ggui.Overlay describing an
// edge-docked sheet hosted on LayerSheet (20).
type SheetOverlaySpec struct {
	ggui.OverlaySeal
	side        SheetSide
	content     ggui.Widget
	title       string
	description string
	extent      float64
	dismissible bool
	hideClose   bool
	onDismiss   func()
}

// SheetOverlay creates a non-Widget ggui.Overlay hosted on LayerSheet (20) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=true.
func SheetOverlay(side SheetSide, content ggui.Widget) SheetOverlaySpec {
	return SheetOverlaySpec{
		side:        side,
		content:     content,
		dismissible: true,
	}
}

// Title sets an optional heading and accessible name for the sheet.
func (s SheetOverlaySpec) Title(v string) SheetOverlaySpec {
	s.title = v
	return s
}

// Description adds optional muted text under the sheet heading.
func (s SheetOverlaySpec) Description(v string) SheetOverlaySpec {
	s.description = v
	return s
}

// Extent sets the width (left/right) or height (top/bottom) of the sheet.
func (s SheetOverlaySpec) Extent(v float64) SheetOverlaySpec {
	s.extent = max(v, 0)
	return s
}

// Dismissible controls whether clicking the scrim closes the sheet.
func (s SheetOverlaySpec) Dismissible(v bool) SheetOverlaySpec {
	s.dismissible = v
	return s
}

// CloseButton controls whether the sheet shows a close button.
func (s SheetOverlaySpec) CloseButton(show bool) SheetOverlaySpec {
	s.hideClose = !show
	return s
}

// OnDismiss registers a callback invoked when the sheet closes.
func (s SheetOverlaySpec) OnDismiss(fn func()) SheetOverlaySpec {
	s.onDismiss = fn
	return s
}

// OverlaySpec implements ggui.Overlay.
func (s SheetOverlaySpec) OverlaySpec() ggui.OverlaySpec {
	spec := s
	return ggui.OverlaySpec{
		Layer:          ggui.LayerSheet,
		Modal:          true,
		TrapFocus:      true,
		Scrim:          defaultOverlayScrim,
		DismissOnEsc:   true,
		DismissOnScrim: spec.dismissible,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			return newDockedOverlayWidget(dockSpec{
				side:        sheetSideToInternal(spec.side),
				content:     spec.content,
				title:       spec.title,
				description: spec.description,
				extent:      spec.extent,
				hideClose:   spec.hideClose,
				drawer:      false,
			}, close)
		},
	}
}

// DrawerOverlaySpec is an immutable, non-Widget ggui.Overlay describing an
// edge-docked drawer hosted on LayerSheet (20).
type DrawerOverlaySpec struct {
	ggui.OverlaySeal
	side        DrawerSide
	content     ggui.Widget
	title       string
	description string
	extent      float64
	dismissible bool
	hideClose   bool
	onDismiss   func()
}

// DrawerOverlay creates a non-Widget ggui.Overlay hosted on LayerSheet (20) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=true.
func DrawerOverlay(side DrawerSide, content ggui.Widget) DrawerOverlaySpec {
	return DrawerOverlaySpec{
		side:        side,
		content:     content,
		dismissible: true,
	}
}

// Title sets an optional heading and accessible name for the drawer.
func (d DrawerOverlaySpec) Title(v string) DrawerOverlaySpec {
	d.title = v
	return d
}

// Description adds optional muted text under the drawer heading.
func (d DrawerOverlaySpec) Description(v string) DrawerOverlaySpec {
	d.description = v
	return d
}

// Extent sets the height (bottom/top) or width (left/right) of the drawer.
func (d DrawerOverlaySpec) Extent(v float64) DrawerOverlaySpec {
	d.extent = max(v, 0)
	return d
}

// Dismissible controls whether clicking the scrim closes the drawer.
func (d DrawerOverlaySpec) Dismissible(v bool) DrawerOverlaySpec {
	d.dismissible = v
	return d
}

// CloseButton controls whether the drawer shows a close button.
func (d DrawerOverlaySpec) CloseButton(show bool) DrawerOverlaySpec {
	d.hideClose = !show
	return d
}

// OnDismiss registers a callback invoked when the drawer closes.
func (d DrawerOverlaySpec) OnDismiss(fn func()) DrawerOverlaySpec {
	d.onDismiss = fn
	return d
}

// OverlaySpec implements ggui.Overlay.
func (d DrawerOverlaySpec) OverlaySpec() ggui.OverlaySpec {
	spec := d
	return ggui.OverlaySpec{
		Layer:          ggui.LayerSheet,
		Modal:          true,
		TrapFocus:      true,
		Scrim:          defaultOverlayScrim,
		DismissOnEsc:   true,
		DismissOnScrim: spec.dismissible,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			return newDockedOverlayWidget(dockSpec{
				side:        drawerSideToInternal(spec.side),
				content:     spec.content,
				title:       spec.title,
				description: spec.description,
				extent:      spec.extent,
				hideClose:   spec.hideClose,
				drawer:      true,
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

type overlaySurfaceSink struct{}

func (overlaySurfaceSink) HandlePointer(ev ggui.PointerEvent) bool {
	ggui.NoRepaint()
	return ev.Kind != ggui.PointerScroll
}

type centeredModalWidget struct {
	name      string
	width     float64
	title     *widget.TextWidget
	desc      *widget.TextWidget
	closeBtn  *ButtonWidget
	hideClose bool
	body      ggui.Widget
	footer    []ggui.Widget
	panel     *widget.BoxWidget
	col       *widget.ColumnWidget
	header    *widget.ColumnWidget
	footerRow *widget.RowWidget
	panelSize ggui.Size
	closeSize ggui.Size
	env       ggui.Env
	theme     theme.Theme
}

func newCenteredModalWidget(spec ModalOverlaySpec, close func()) *centeredModalWidget {
	w := &centeredModalWidget{
		name:      spec.title,
		width:     spec.width,
		body:      spec.body,
		footer:    spec.footer,
		hideClose: spec.hideClose,
	}
	if w.width <= 0 {
		w.width = dialogWidth
	}
	var sections []ggui.Widget
	var headerLines []ggui.Widget
	if spec.title != "" {
		w.title = Heading(spec.title)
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
	if spec.body != nil {
		sections = append(sections, spec.body)
	}
	if len(spec.footer) > 0 {
		w.footerRow = widget.Row(spec.footer...).Align(widget.AlignCenter).Justify(widget.JustifyEnd)
		sections = append(sections, w.footerRow)
	}
	if !spec.hideClose {
		w.closeBtn = ButtonWith(Icon(icons.Close), close).Ghost().Size(ButtonIconSmall)
	}
	w.col = widget.Column(sections...).Align(widget.AlignStretch)
	w.panel = widget.Box(w.col)
	return w
}

func (w *centeredModalWidget) Semantics() (ggui.Role, string) {
	return ggui.RoleDialog, w.name
}

func (w *centeredModalWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	w.env = env
	w.theme = theme.Of(env)
	t := &w.theme
	if w.title != nil {
		w.title.Style(t.Heading).Color(t.PopoverFg)
	}
	if w.desc != nil {
		w.desc.Style(mutedText(t))
	}
	if w.header != nil {
		w.header.Gap(t.Space)
	}
	if w.footerRow != nil {
		w.footerRow.Gap(t.Space)
	}
	w.col.Gap(t.Space * 2)
	w.panel.Padding(t.CardPad).Fill(t.Popover).Radius(t.RadiusLg).Border(t.BorderWidth, fade(t.Fg, .1))

	margin := t.Space * 2
	hasViewport := c.MaxW < ggui.Unbounded && c.MaxH < ggui.Unbounded
	maxW := w.width
	maxH := ggui.Unbounded
	if hasViewport {
		maxW = min(w.width, max(0, c.MaxW-margin*2))
		maxH = max(0, c.MaxH-margin*2)
	}
	w.panelSize = w.panel.Layout(ggui.Constraints{MinW: maxW, MaxW: maxW, MaxH: maxH}, env.WithText(ggui.TextStyle{Color: t.PopoverFg}))
	if w.closeBtn != nil {
		w.closeBtn.Name(stringsOf(env).Close)
		w.closeSize = w.closeBtn.Layout(ggui.Loose(w.panelSize), env)
	}
	if hasViewport {
		return c.Constrain(c.Max())
	}
	return c.Constrain(w.panelSize)
}

func (w *centeredModalWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := &w.theme
	if t.ID() == 0 {
		th := theme.Of(w.env)
		t = &th
	}
	at := ggui.Pt(
		r.Origin.X+max(0, (r.Size.W-w.panelSize.W)/2),
		r.Origin.Y+max(0, (r.Size.H-w.panelSize.H)/2),
	)
	panelRect := ggui.Rct(at, w.panelSize)
	controlkit.PaintShadows(dst, panelRect, t.RadiusLg, t.OverlayShadow, t.OverlayContact)
	dst.DescribeNode(panelRect, w, func(dst *ggui.Canvas) {
		dst.HitPointer(panelRect, overlaySurfaceSink{})
		dst.Paint(w.panel, panelRect)
		if w.closeBtn != nil {
			inset := t.Space
			btnRect := ggui.Rct(
				ggui.Pt(panelRect.Origin.X+panelRect.Size.W-w.closeSize.W-inset, panelRect.Origin.Y+inset),
				w.closeSize,
			)
			dst.Paint(w.closeBtn, mirrorHorizontal(btnRect, panelRect, w.env.Direction() == ggui.DirRTL))
		}
	})
}

type alertModalWidget struct {
	spec       AlertOverlaySpec
	close      func()
	heading    *widget.TextWidget
	desc       *widget.TextWidget
	cancelBtn  *ButtonWidget
	confirmBtn *ButtonWidget
	inner      *centeredModalWidget
}

func newAlertModalWidget(spec AlertOverlaySpec, close func()) *alertModalWidget {
	a := &alertModalWidget{spec: spec, close: close}
	cancelLabel := spec.cancelLabel
	if cancelLabel == "" {
		cancelLabel = DefaultStrings().AlertCancel
	}
	confirmLabel := spec.confirmLabel
	if confirmLabel == "" {
		confirmLabel = DefaultStrings().AlertContinue
	}
	a.cancelBtn = Button(cancelLabel, func() {
		close()
		if spec.onCancel != nil {
			spec.onCancel()
		}
	}).Outline()
	a.confirmBtn = Button(confirmLabel, func() {
		close()
		if spec.onConfirm != nil {
			spec.onConfirm()
		}
	})
	if spec.destructive {
		a.confirmBtn.Destructive()
	}
	modalSpec := ModalOverlaySpec{
		title:       spec.title,
		description: spec.desc,
		footer:      []ggui.Widget{a.cancelBtn, a.confirmBtn},
		width:       spec.width,
		dismissible: false,
		hideClose:   true,
	}
	a.inner = newCenteredModalWidget(modalSpec, close)
	return a
}

func (a *alertModalWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	words := stringsOf(env)
	if a.spec.cancelLabel == "" {
		a.cancelBtn.relabel(words.AlertCancel)
	}
	if a.spec.confirmLabel == "" {
		a.confirmBtn.relabel(words.AlertContinue)
	}
	return a.inner.Layout(c, env)
}

func (a *alertModalWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if a.inner != nil {
		dst.Paint(a.inner, r)
	}
}

type dockSpec struct {
	side        sheetSide
	content     ggui.Widget
	title       string
	description string
	extent      float64
	hideClose   bool
	drawer      bool
}

type dockedOverlayWidget struct {
	spec      dockSpec
	title     *widget.TextWidget
	desc      *widget.TextWidget
	closeBtn  *ButtonWidget
	header    *widget.ColumnWidget
	col       *widget.ColumnWidget
	panel     *widget.BoxWidget
	panelSize ggui.Size
	closeSize ggui.Size
	env       ggui.Env
	theme     theme.Theme
}

func newDockedOverlayWidget(spec dockSpec, close func()) *dockedOverlayWidget {
	w := &dockedOverlayWidget{spec: spec}
	var sections []ggui.Widget
	var headerLines []ggui.Widget
	if spec.title != "" {
		w.title = Heading(spec.title)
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
	if spec.content != nil {
		sections = append(sections, spec.content)
	}
	if !spec.hideClose {
		w.closeBtn = ButtonWith(Icon(icons.Close), close).Ghost().Size(ButtonIconSmall)
	}
	w.col = widget.Column(sections...).Align(widget.AlignStretch)
	w.panel = widget.Box(w.col)
	return w
}

func (w *dockedOverlayWidget) Semantics() (ggui.Role, string) {
	name := w.spec.title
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
	w.theme = theme.Of(env)
	t := &w.theme
	if w.title != nil {
		w.title.Style(t.Heading).Color(t.PopoverFg)
	}
	if w.desc != nil {
		w.desc.Style(mutedText(t))
	}
	if w.header != nil {
		w.header.Gap(t.Space)
	}
	w.col.Gap(t.Space * 2)
	pad := t.CardPad
	if w.spec.drawer && w.spec.side == sheetBottom {
		pad.Top += drawerHandleStrip
	}
	w.panel.Padding(pad).Fill(t.Popover).Border(t.BorderWidth, t.Border)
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
		w.closeBtn.Name(stringsOf(env).Close)
		w.closeSize = w.closeBtn.Layout(ggui.Loose(w.panelSize), env)
	}
	if hasViewport {
		return c.Constrain(screen)
	}
	return c.Constrain(w.panelSize)
}

func (w *dockedOverlayWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := &w.theme
	if t.ID() == 0 {
		th := theme.Of(w.env)
		t = &th
	}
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
	controlkit.PaintShadows(dst, panelRect, 0, t.OverlayShadow, t.OverlayContact)
	dst.DescribeNode(panelRect, w, func(dst *ggui.Canvas) {
		dst.HitPointer(panelRect, overlaySurfaceSink{})
		dst.Paint(w.panel, panelRect)
		if w.spec.drawer && w.spec.side == sheetBottom {
			grip := ggui.Rct(
				ggui.Pt(panelRect.Origin.X+(panelRect.Size.W-drawerHandleWidth)/2, panelRect.Origin.Y+t.Space),
				ggui.Sz(drawerHandleWidth, drawerHandleHeight),
			)
			dst.FillRoundRect(grip, drawerHandleHeight/2, t.Muted)
		}
		if w.closeBtn != nil {
			inset := t.Space
			btnRect := ggui.Rct(
				ggui.Pt(panelRect.Origin.X+panelRect.Size.W-w.closeSize.W-inset, panelRect.Origin.Y+inset),
				w.closeSize,
			)
			dst.Paint(w.closeBtn, mirrorHorizontal(btnRect, panelRect, w.env.Direction() == ggui.DirRTL))
		}
	})
}

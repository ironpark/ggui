package ui

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// DialogOverlay is an immutable, non-Widget ggui.Overlay describing a centered
// modal dialog hosted on LayerModal (30). Present it declaratively with
// b.Present(open, ui.Dialog(...)) or imperatively with u.Present(ui.Dialog(...)).
type DialogOverlay struct {
	ggui.OverlaySeal
	title         string
	name          string
	defaultName   func(*Strings) string
	description   string
	header        ggui.Widget
	body          ggui.Widget
	footer        []ggui.Widget
	evenFooter    bool
	scrim         color.Color
	scrimSet      bool
	width         float64
	top           float64
	topAt         float64
	compact       bool
	dismissible   bool
	escapeDismiss bool
	hideClose     bool
	onDismiss     func()
	onBuild       func(close func())
	motion        overlayMotion
}

// Dialog creates a non-Widget ggui.Overlay hosted on LayerModal (30) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=true.
func Dialog(title string, body ggui.Widget) DialogOverlay {
	return DialogOverlay{
		title:         title,
		body:          body,
		width:         dialogWidth,
		dismissible:   true,
		escapeDismiss: true,
	}
}

// Description adds muted supporting text under the dialog title.
func (d DialogOverlay) Description(s string) DialogOverlay {
	d.description = s
	return d
}

// Header replaces the default title and description header band with w.
// Any title passed to Dialog is still kept as the fallback accessible name
// unless Name overrides it. The top-right close button stays shown unless
// CloseButton(false) is also called. Passing nil restores the default header.
func (d DialogOverlay) Header(w ggui.Widget) DialogOverlay {
	d.header = w
	return d
}

// Scrim sets the backdrop scrim color behind this dialog, overriding the
// theme's Scrim. Passing nil or color.Transparent omits the scrim fill while
// keeping modal backdrop dismissal controlled by Dismissible. Dynamic theme
// colors are resolved against the dialog's Env.
func (d DialogOverlay) Scrim(c color.Color) DialogOverlay {
	d.scrim = c
	d.scrimSet = true
	return d
}

// Footer adds action widgets along the dialog's bottom band.
func (d DialogOverlay) Footer(actions ...ggui.Widget) DialogOverlay {
	d.footer = append([]ggui.Widget(nil), actions...)
	return d
}

// Name sets an accessible name without adding a visible heading.
func (d DialogOverlay) Name(name string) DialogOverlay {
	d.name = name
	return d
}

// Width sets the maximum width of the dialog panel.
func (d DialogOverlay) Width(w float64) DialogOverlay {
	d.width = max(w, 0)
	return d
}

// Compact removes the outer panel padding for content that owns its spacing.
func (d DialogOverlay) Compact() DialogOverlay {
	d.compact = true
	return d
}

// Top pins the dialog's top edge y logical pixels below the window top instead
// of vertically centering it. Zero restores centering.
func (d DialogOverlay) Top(y float64) DialogOverlay {
	d.top = max(y, 0)
	return d
}

// TopAt pins the dialog's top edge at share (0..1) of the window height instead
// of vertically centering it. Top, when set, takes precedence; zero restores
// centering.
func (d DialogOverlay) TopAt(share float64) DialogOverlay {
	d.topAt = clamp(share, 0, 1)
	return d
}

// Dismissible controls whether clicking the backdrop scrim closes the dialog.
func (d DialogOverlay) Dismissible(v bool) DialogOverlay {
	d.dismissible = v
	return d
}

// EscapeDismiss controls whether pressing Escape closes the dialog (default
// true).
func (d DialogOverlay) EscapeDismiss(v bool) DialogOverlay {
	d.escapeDismiss = v
	return d
}

// CloseButton controls whether the top-right close button is shown.
func (d DialogOverlay) CloseButton(show bool) DialogOverlay {
	d.hideClose = !show
	return d
}

// OnDismiss registers a callback invoked when the dialog is dismissed.
func (d DialogOverlay) OnDismiss(fn func()) DialogOverlay {
	d.onDismiss = fn
	return d
}

// Animated enables the default modal enter and exit transitions (subtle scale
// and fade for the panel, direct alpha fade for the scrim).
func (d DialogOverlay) Animated() DialogOverlay {
	d.motion = dialogDefaultMotion()
	return d
}

// In sets the declarative enter transition for the dialog panel.
func (d DialogOverlay) In(tr ggui.Transition) DialogOverlay {
	d.motion = d.motion.withIn(tr)
	return d
}

// Out sets the declarative exit transition for the dialog panel.
func (d DialogOverlay) Out(tr ggui.Transition) DialogOverlay {
	d.motion = d.motion.withOut(tr)
	return d
}

// InOut sets the same declarative transition for both enter and exit of the
// dialog panel.
func (d DialogOverlay) InOut(tr ggui.Transition) DialogOverlay {
	d.motion = d.motion.withInOut(tr)
	return d
}

// ScrimOut overrides the exit transition used to fade the dialog backdrop
// scrim. When unset and an Out transition is active, the scrim fades over the
// panel's exit duration.
func (d DialogOverlay) ScrimOut(tr ggui.Transition) DialogOverlay {
	d.motion = d.motion.withScrimOut(tr)
	return d
}

func (d DialogOverlay) overlayScrim() color.Color {
	if d.scrimSet {
		return d.scrim
	}
	return themeScrimColor{}
}

// OverlaySpec implements ggui.Overlay.
func (d DialogOverlay) OverlaySpec() ggui.OverlaySpec {
	spec := d
	return ggui.OverlaySpec{
		Layer:          ggui.LayerModal,
		Modal:          true,
		TrapFocus:      true,
		DismissOnEsc:   spec.escapeDismiss,
		DismissOnScrim: spec.dismissible,
		Scrim:          spec.overlayScrim(),
		ScrimOut:       spec.motion.scrimOut,
		OnDismiss:      spec.onDismiss,
		Build: func(close func()) ggui.Widget {
			if spec.onBuild != nil {
				spec.onBuild(close)
			}
			return newCenteredModalWidget(spec, close)
		},
	}
}

type centeredModalWidget struct {
	widgetseal.Impl
	name         string
	defaultName  func(*Strings) string
	width        float64
	top          float64
	topAt        float64
	compact      bool
	title        *widget.TextWidget
	desc         *widget.TextWidget
	customHeader ggui.Widget
	closeBtn     *ButtonWidget
	hideClose    bool
	body         ggui.Widget
	footer       []ggui.Widget
	panel        *widget.BoxWidget
	col          *widget.ColumnWidget
	header       *widget.ColumnWidget
	footerRow    *widget.RowWidget
	surface      ggui.Widget
	panelSize    ggui.Size
	closeSize    ggui.Size
	env          ggui.Env
}

type modalPanelWidget struct {
	widgetseal.Impl
	w *centeredModalWidget
}

func (p *modalPanelWidget) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return c.Constrain(p.w.panelSize)
}

func (p *modalPanelWidget) Paint(dst *ggui.Canvas, panelRect ggui.Rect) {
	p.w.paintPanel(dst, panelRect)
}

func newCenteredModalWidget(spec DialogOverlay, close func()) *centeredModalWidget {
	name := spec.name
	if name == "" {
		name = spec.title
	}
	w := &centeredModalWidget{
		name:        name,
		defaultName: spec.defaultName,
		width:       spec.width,
		top:         spec.top,
		topAt:       spec.topAt,
		compact:     spec.compact,
		body:        spec.body,
		footer:      spec.footer,
		hideClose:   spec.hideClose,
	}
	if w.width <= 0 {
		w.width = dialogWidth
	}
	var sections []ggui.Widget
	if spec.header != nil {
		w.customHeader = spec.header
		sections = append(sections, w.customHeader)
	} else {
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
	}
	if spec.body != nil {
		sections = append(sections, spec.body)
	}
	if len(spec.footer) > 0 {
		if spec.evenFooter {
			actions := make([]ggui.Widget, len(spec.footer))
			for i, a := range spec.footer {
				actions[i] = widget.Expanded(a)
			}
			w.footerRow = widget.Row(actions...).Align(widget.AlignCenter)
		} else {
			w.footerRow = widget.Row(spec.footer...).Align(widget.AlignCenter).Justify(widget.JustifyEnd)
		}
		sections = append(sections, w.footerRow)
	}
	if !spec.hideClose {
		w.closeBtn = ButtonWith(Icon(icons.Close), func(ggui.UI) { close() }).Ghost().Size(ButtonIconSmall)
		w.closeBtn.defaultWords = func(s *Strings) string { return s.Close }
	}
	w.col = widget.Column(sections...).Align(widget.AlignStretch)
	w.panel = widget.Box(w.col)
	w.surface = spec.motion.wrap(&modalPanelWidget{w: w})
	return w
}

func (w *centeredModalWidget) Semantics() (ggui.Role, string) {
	if w.name == "" && w.defaultName != nil {
		return ggui.RoleDialog, w.defaultName(stringsOf(w.env))
	}
	return ggui.RoleDialog, w.name
}

func (w *centeredModalWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	w.env = env
	t := theme.Of(env)
	if w.title != nil {
		w.title.LineHeight(1).Color(t.PopoverFg)
	}
	if w.desc != nil {
		setTextStyle(w.desc, mutedText(&t))
	}
	if w.header != nil {
		w.header.Gap(t.Space)
	}
	if w.footerRow != nil {
		w.footerRow.Gap(t.Space)
	}
	w.col.Gap(t.Space * 2)
	pad := pick(w.compact, ggui.EdgeInsets{}, t.CardPad)
	w.panel.Padding(pad).Fill(t.Popover).Radius(t.RadiusLg).Outline(t.BorderWidth, fade(t.Fg, .1))

	margin := t.Space * 2
	hasViewport := c.MaxW < ggui.Unbounded && c.MaxH < ggui.Unbounded
	maxW := w.width
	maxH := ggui.Unbounded
	if hasViewport {
		maxW = min(w.width, max(0, c.MaxW-margin*2))
		maxH = max(0, c.MaxH-margin*2)
		if fixed := w.fixedTop(c.MaxH); fixed > 0 {
			top := max(fixed, margin)
			maxH = max(0, c.MaxH-top-margin)
		}
	}
	w.panelSize = w.panel.Layout(ggui.Constraints{MinW: maxW, MaxW: maxW, MaxH: maxH}, env.WithText(ggui.TextStyle{Color: t.PopoverFg}))
	if w.closeBtn != nil {
		w.closeSize = w.closeBtn.Layout(ggui.Loose(w.panelSize), env)
	}
	ggui.MeasureWidget(w.surface, ggui.Tight(w.panelSize), env)
	if hasViewport {
		return c.Constrain(c.Max())
	}
	return c.Constrain(w.panelSize)
}

func (w *centeredModalWidget) fixedTop(viewportH float64) float64 {
	if w.top > 0 {
		return w.top
	}
	if w.topAt > 0 && viewportH < ggui.Unbounded {
		return viewportH * w.topAt
	}
	return 0
}

func (w *centeredModalWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := theme.Of(w.env)
	margin := t.Space * 2
	y := r.Origin.Y + max(0, (r.Size.H-w.panelSize.H)/2)
	if fixed := w.fixedTop(r.Size.H); fixed > 0 {
		top := max(fixed, margin)
		y = r.Origin.Y + min(top, max(r.Size.H-margin-w.panelSize.H, margin))
	}
	at := ggui.Pt(
		r.Origin.X+max(0, (r.Size.W-w.panelSize.W)/2),
		y,
	)
	panelRect := ggui.Rct(at, w.panelSize)
	dst.Paint(w.surface, panelRect)
}

func (w *centeredModalWidget) paintPanel(dst *ggui.Canvas, panelRect ggui.Rect) {
	t := theme.Of(w.env)
	controlkit.PaintShadows(dst, panelRect, t.RadiusLg, t.OverlayShadow, t.OverlayContact)
	inset := t.Space
	dst.DescribeNode(panelRect, w, func(dst *ggui.Canvas) {
		sink := overlaySurfaceSink{owner: w, rtl: w.env.Direction() == ggui.DirRTL}
		dst.HitPointer(panelRect, sink)
		dst.HitWithin(panelRect, sink)
		dst.Paint(w.panel, panelRect)
		if w.closeBtn != nil {
			btnRect := ggui.Rct(
				ggui.Pt(panelRect.Origin.X+panelRect.Size.W-w.closeSize.W-inset, panelRect.Origin.Y+inset),
				w.closeSize,
			)
			dst.Paint(w.closeBtn, mirrorHorizontal(btnRect, panelRect, w.env.Direction() == ggui.DirRTL))
		}
	})
}

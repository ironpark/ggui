package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// AlertDialogOverlay is an immutable, non-Widget ggui.Overlay describing a
// confirmation alert hosted on LayerModal (30) that cannot be dismissed by
// clicking the scrim. Present it declaratively with
// b.Present(open, ui.AlertDialog(...)) or imperatively with
// u.Present(ui.AlertDialog(...)).
type AlertDialogOverlay struct {
	ggui.OverlaySeal
	title          string
	desc           string
	confirmLabel   string
	onConfirm      ggui.Action
	secondaryLabel string
	onSecondary    ggui.Action
	cancelLabel    string
	onCancel       ggui.Action
	destructive    bool
	small          bool
	media          ggui.Widget
	width          float64
	widthSet       bool
	onDismiss      func()
	motion         overlayMotion
}

// AlertDialog creates a non-Widget ggui.Overlay hosted on LayerModal (30) with
// Modal=true, TrapFocus=true, DismissOnEsc=true, and DismissOnScrim=false.
func AlertDialog(title, desc string) AlertDialogOverlay {
	return AlertDialogOverlay{
		title: title,
		desc:  desc,
		width: dialogWidth,
	}
}

// Confirm configures the confirming action label and callback. The dialog
// closes before fn runs, so fn may open another overlay.
func (a AlertDialogOverlay) Confirm(label string, fn ggui.Action) AlertDialogOverlay {
	a.confirmLabel = label
	a.onConfirm = fn
	return a
}

// Secondary adds an optional outline action button between Cancel and Confirm.
// Passing an empty label removes it.
func (a AlertDialogOverlay) Secondary(label string, fn ggui.Action) AlertDialogOverlay {
	a.secondaryLabel = label
	a.onSecondary = fn
	return a
}

// Destructive styles the confirming button using the theme's destructive variant.
func (a AlertDialogOverlay) Destructive() AlertDialogOverlay {
	a.destructive = true
	return a
}

// Cancel overrides the cancelling button label.
func (a AlertDialogOverlay) Cancel(label string) AlertDialogOverlay {
	a.cancelLabel = label
	return a
}

// OnCancel registers a callback invoked once when the alert is cancelled by the
// Cancel button or by pressing Escape.
func (a AlertDialogOverlay) OnCancel(fn ggui.Action) AlertDialogOverlay {
	a.onCancel = fn
	return a
}

// Small narrows the alert to 320px, centers its text, and gives its footer
// actions equal width.
func (a AlertDialogOverlay) Small() AlertDialogOverlay {
	a.small = true
	if !a.widthSet {
		a.width = alertDialogSmallWidth
	}
	return a
}

// Media displays w in a muted tile beside the text (or above it in a Small
// alert). An *icons.Widget is sized to 24px.
func (a AlertDialogOverlay) Media(w ggui.Widget) AlertDialogOverlay {
	if icon, ok := w.(*icons.Widget); ok {
		icon.Size(alertDialogMediaIcon)
	}
	a.media = w
	return a
}

// Width sets the maximum width of the alert panel.
func (a AlertDialogOverlay) Width(w float64) AlertDialogOverlay {
	a.width = max(w, 0)
	a.widthSet = true
	return a
}

// OnDismiss registers a callback invoked when the alert closes.
func (a AlertDialogOverlay) OnDismiss(fn func()) AlertDialogOverlay {
	a.onDismiss = fn
	return a
}

// Animated enables the default alert modal enter and exit transitions.
func (a AlertDialogOverlay) Animated() AlertDialogOverlay {
	a.motion = dialogDefaultMotion()
	return a
}

// In sets the declarative enter transition for the alert dialog panel.
func (a AlertDialogOverlay) In(tr ggui.Transition) AlertDialogOverlay {
	a.motion = a.motion.withIn(tr)
	return a
}

// Out sets the declarative exit transition for the alert dialog panel.
func (a AlertDialogOverlay) Out(tr ggui.Transition) AlertDialogOverlay {
	a.motion = a.motion.withOut(tr)
	return a
}

// InOut sets the same declarative transition for both enter and exit of the
// alert dialog panel.
func (a AlertDialogOverlay) InOut(tr ggui.Transition) AlertDialogOverlay {
	a.motion = a.motion.withInOut(tr)
	return a
}

// ScrimOut overrides the exit transition used to fade the alert backdrop scrim.
func (a AlertDialogOverlay) ScrimOut(tr ggui.Transition) AlertDialogOverlay {
	a.motion = a.motion.withScrimOut(tr)
	return a
}

// OverlaySpec implements ggui.Overlay.
func (a AlertDialogOverlay) OverlaySpec() ggui.OverlaySpec {
	spec := a
	answered := false
	return ggui.OverlaySpec{
		Layer:          ggui.LayerModal,
		Modal:          true,
		TrapFocus:      true,
		DismissOnEsc:   true,
		DismissOnScrim: false,
		Scrim:          themeScrimColor{},
		ScrimOut:       spec.motion.scrimOut,
		OnDismiss: func() {
			if !answered && spec.onCancel != nil {
				ggui.RunAction(spec.onCancel)
			}
			if spec.onDismiss != nil {
				spec.onDismiss()
			}
		},
		Build: func(close func()) ggui.Widget {
			answered = false
			finish := func(answer ggui.Action) {
				answered = true
				close()
				ggui.RunAction(answer)
			}
			cancel := func(ggui.UI) {
				// Let OnDismiss invoke spec.onCancel exactly once, matching
				// Escape dismissal order.
				close()
			}
			return newAlertModalWidget(spec, close, cancel, finish)
		},
	}
}

type alertModalWidget struct {
	widgetseal.Impl
	spec         AlertDialogOverlay
	tile         *widget.BoxWidget
	lines        *widget.ColumnWidget
	beside       *widget.RowWidget
	stacked      *widget.ColumnWidget
	text         *widget.TextWidget
	cancelBtn    *ButtonWidget
	secondaryBtn *ButtonWidget
	confirmBtn   *ButtonWidget
	inner        *centeredModalWidget
}

func newAlertModalWidget(spec AlertDialogOverlay, close func(), onCancel ggui.Action, onAnswer func(ggui.Action)) *alertModalWidget {
	a := &alertModalWidget{spec: spec}

	if spec.cancelLabel != "" {
		a.cancelBtn = Button(spec.cancelLabel, onCancel).Outline()
	} else {
		a.cancelBtn = ButtonWith(newLocalizedLabel(func(s *Strings) string { return s.AlertCancel }), onCancel).Outline()
		a.cancelBtn.defaultWords = func(s *Strings) string { return s.AlertCancel }
	}

	if spec.secondaryLabel != "" {
		a.secondaryBtn = Button(spec.secondaryLabel, func(ggui.UI) { onAnswer(spec.onSecondary) }).Outline()
	}

	if spec.confirmLabel != "" {
		a.confirmBtn = Button(spec.confirmLabel, func(ggui.UI) { onAnswer(spec.onConfirm) })
	} else {
		a.confirmBtn = ButtonWith(newLocalizedLabel(func(s *Strings) string { return s.AlertContinue }), func(ggui.UI) { onAnswer(spec.onConfirm) })
		a.confirmBtn.defaultWords = func(s *Strings) string { return s.AlertContinue }
	}
	if spec.destructive {
		a.confirmBtn.Destructive()
	}

	footer := []ggui.Widget{a.cancelBtn}
	if a.secondaryBtn != nil {
		footer = append(footer, a.secondaryBtn)
	}
	footer = append(footer, a.confirmBtn)

	modalSpec := DialogOverlay{
		name:        spec.title,
		footer:      footer,
		evenFooter:  spec.small,
		width:       spec.width,
		dismissible: false,
		hideClose:   true,
		motion:      spec.motion,
	}

	heading := Heading(spec.title).LineHeight(1.5)
	var lineParts []ggui.Widget
	if spec.title != "" {
		lineParts = append(lineParts, heading)
	}
	if spec.desc != "" {
		a.text = widget.Text(spec.desc)
		lineParts = append(lineParts, a.text)
	}
	a.lines = widget.Column(lineParts...)
	if spec.small {
		heading.Align(.5)
		if a.text != nil {
			a.text.Align(.5)
		}
		a.lines.Align(widget.AlignCenter)
	} else {
		a.lines.Align(widget.AlignStretch)
	}
	var header ggui.Widget = a.lines
	if spec.media != nil {
		a.tile = widget.Box(widget.Center(spec.media)).Size(alertDialogMediaSize, alertDialogMediaSize)
		if spec.small {
			a.stacked = widget.Column(a.tile, a.lines).Align(widget.AlignCenter)
			header = a.stacked
		} else {
			a.beside = widget.Row(a.tile, widget.Expanded(a.lines)).Align(widget.AlignStart)
			header = a.beside
		}
	}
	modalSpec.body = header

	a.inner = newCenteredModalWidget(modalSpec, close)
	return a
}

func (a *alertModalWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if a.lines != nil || a.tile != nil || a.beside != nil || a.stacked != nil || a.text != nil {
		t := theme.Of(env)
		if a.text != nil {
			setTextStyle(a.text, mutedText(&t))
		}
		if a.lines != nil {
			a.lines.Gap(t.Space * .75)
		}
		if a.tile != nil {
			a.tile.Fill(t.Muted).Radius(t.RadiusSm)
		}
		if a.beside != nil {
			a.beside.Gap(t.Space * 2)
		}
		if a.stacked != nil {
			a.stacked.Gap(t.Space * 1.75)
		}
	}
	return a.inner.Layout(c, env)
}

func (a *alertModalWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if a.inner != nil {
		dst.Paint(a.inner, r)
	}
}

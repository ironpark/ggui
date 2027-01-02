package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/icons/lucideset"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// ToastType is what a notification reports, which picks the icon it leads
// with.
type ToastType uint8

const (
	// ToastPlain is a notice with no icon, the default.
	ToastPlain ToastType = iota
	// ToastSuccess leads with a check.
	ToastSuccess
	// ToastInfo leads with an information mark.
	ToastInfo
	// ToastWarning leads with a warning mark.
	ToastWarning
	// ToastError leads with an error mark in the theme's Destructive color.
	ToastError
	// ToastLoading leads with a spinner.
	ToastLoading
)

// ToastPosition is the corner or edge of the window a toast stacks against.
type ToastPosition uint8

const (
	// ToastBottomRight stacks upward from the bottom right, the default.
	ToastBottomRight ToastPosition = iota
	// ToastBottomCenter stacks upward from the middle of the bottom edge.
	ToastBottomCenter
	// ToastBottomLeft stacks upward from the bottom left.
	ToastBottomLeft
	// ToastTopRight stacks downward from the top right.
	ToastTopRight
	// ToastTopCenter stacks downward from the middle of the top edge.
	ToastTopCenter
	// ToastTopLeft stacks downward from the top left.
	ToastTopLeft
)

// top reports whether the position hangs from the window's top edge.
func (p ToastPosition) top() bool { return p >= ToastTopRight }

// alignX is where the stack sits across the window: 0 left, 1 right.
func (p ToastPosition) alignX() float64 {
	switch p {
	case ToastBottomCenter, ToastTopCenter:
		return .5
	case ToastBottomLeft, ToastTopLeft:
		return 0
	}
	return 1
}

// toastWidth is the most a notice is wide, shadcn's max-w-sm.
const toastWidth = 384.0

// The roles a toast's type asks an icon set for first. The bundled set has
// none of them yet, so each falls back to the nearest shared role.
const (
	toastSuccessRole icons.Role = "success"
	toastWarningRole icons.Role = "warning"
	toastErrorRole   icons.Role = "error"
)

// ToastEntry is an immutable value description of one notification. It does
// not implement ggui.Widget. Build one with Toast and display it with Show(u)
// or Overlay().
//
//gguigen:fluent receiver=value
//gguigen:assert Duration(time.Duration)
//gguigen:assert Action(string, ggui.Action)
//gguigen:assert Position(ToastPosition)
//gguigen:assert Type(ToastType)
//gguigen:assert Success()
//gguigen:assert Info()
//gguigen:assert Warning()
//gguigen:assert Error()
//gguigen:assert Loading()
//gguigen:assert Destructive()
//gguigen:assert Countdown()
type ToastEntry struct {
	title, description string
	duration           time.Duration
	kind               ToastType
	position           ToastPosition
	countdown          bool
	actionLabel        string
	action             ggui.Action
	motion             overlayMotion
	defaultAnimated    bool
}

// ToastMessage is an alias for ToastEntry kept for compatibility.
type ToastMessage = ToastEntry

// Toast creates a notification lasting five seconds after Show.
func Toast(title, description string) ToastEntry {
	return ToastEntry{title: title, description: description, duration: 5 * time.Second}
}

// Duration sets the lifetime. Zero or negative durations require manual dismissal.
func (t ToastEntry) Duration(d time.Duration) ToastEntry { t.duration = d; return t }

// Position places the toast at p instead of the bottom right.
func (t ToastEntry) Position(p ToastPosition) ToastEntry { t.position = p; return t }

// Type sets what the notice reports, which picks its leading icon.
func (t ToastEntry) Type(k ToastType) ToastEntry { t.kind = k; return t }

// Success leads the notice with a check.
func (t ToastEntry) Success() ToastEntry { return t.Type(ToastSuccess) }

// Info leads the notice with an information mark.
func (t ToastEntry) Info() ToastEntry { return t.Type(ToastInfo) }

// Warning leads the notice with a warning mark.
func (t ToastEntry) Warning() ToastEntry { return t.Type(ToastWarning) }

// Error leads the notice with an error mark in the theme's Destructive color.
func (t ToastEntry) Error() ToastEntry { return t.Type(ToastError) }

// Loading leads the notice with a spinner and keeps it until dismissed, by
// its close button or the ToastHandle Show returned; a later Duration gives
// it a lifetime. Update the handle with the result when the work ends.
func (t ToastEntry) Loading() ToastEntry {
	t.duration = 0
	return t.Type(ToastLoading)
}

// Destructive marks the notice as an error, as Error does.
func (t ToastEntry) Destructive() ToastEntry { return t.Error() }

// Countdown draws a thin bar along the notice's bottom edge that empties
// as its lifetime runs out. When supported, the bar is offloaded to the OS
// compositor; otherwise it is painted each frame while it runs.
func (t ToastEntry) Countdown() ToastEntry { t.countdown = true; return t }

// Action adds a button that dismisses the toast before running fn.
func (t ToastEntry) Action(label string, fn ggui.Action) ToastEntry {
	t.actionLabel, t.action = label, fn
	return t
}

// Animated enables default enter and exit transitions (subtle edge-directed
// fly-in and fade-out) for this toast notification.
func (t ToastEntry) Animated() ToastEntry {
	t.defaultAnimated = true
	t.motion = toastDefaultMotion(t.position)
	return t
}

// In sets the declarative enter transition for the toast card.
func (t ToastEntry) In(tr ggui.Transition) ToastEntry {
	t.defaultAnimated = false
	t.motion = t.motion.withIn(tr)
	return t
}

// Out sets the declarative exit transition for the toast card.
func (t ToastEntry) Out(tr ggui.Transition) ToastEntry {
	t.defaultAnimated = false
	t.motion = t.motion.withOut(tr)
	return t
}

// InOut sets the same declarative transition for both enter and exit of the
// toast card.
func (t ToastEntry) InOut(tr ggui.Transition) ToastEntry {
	t.defaultAnimated = false
	t.motion = t.motion.withInOut(tr)
	return t
}

// Overlay returns a non-Widget ggui.Overlay hosted on LayerNotice (40) with
// FrameClock-driven auto-expiration when Duration > 0.
func (t ToastEntry) Overlay() ggui.Overlay {
	msg := t
	if msg.defaultAnimated {
		msg.motion = toastDefaultMotion(msg.position)
	}
	return ggui.NewOverlay(ggui.OverlaySpec{
		Layer:          ggui.LayerNotice,
		Modal:          false,
		TrapFocus:      false,
		DismissOnEsc:   false,
		DismissOnScrim: false,
		Duration:       msg.duration,
		Build: func(close func()) ggui.Widget {
			return newToastOverlayWidget(msg, close)
		},
	})
}

// Show pushes the toast directly onto the active Window or Probe's built-in
// OverlayHost on LayerNotice (40) with FrameClock-driven expiration — no
// tree mounting or separate host widget required. It returns a ToastHandle
// that changes the notice in place or dismisses it early.
func (t ToastEntry) Show(u ggui.UI) ToastHandle {
	return ToastHandle{overlay: u.Present(t.Overlay())}
}

// ToastHandle refers to a notice Show put up. The zero value refers to no
// notice: Update reports false and Dismiss does nothing. Copies refer to the
// same notice. Call its methods on the UI thread, from a ggui.UI.
//
//	notice := ui.Toast("Uploading", "0%").Loading().Show(u)
//	// ... as the work goes on:
//	notice.Update(u, ui.Toast("Uploading", "42%").Loading())
//	// ... when it ends:
//	notice.Update(u, ui.Toast("Uploaded", "The file is stored.").Success())
type ToastHandle struct {
	overlay ggui.OverlayHandle
}

// Update replaces the notice with entry where it stands, in its place in the
// stack, and starts its lifetime again: entry's Duration runs from now, and
// a Loading or zero-Duration entry stays until dismissed. A pointer over the
// notice or focus on its buttons stays where it was. It reports false, and
// shows nothing, when the notice has already gone: dismissed, expired, or
// its window closed.
func (h ToastHandle) Update(u ggui.UI, entry ToastEntry) bool {
	return h.overlay.Update(u, entry.Overlay())
}

// Dismiss takes the notice down. It is idempotent, and h.Dismiss is a
// ggui.Cleanup.
func (h ToastHandle) Dismiss() { h.overlay.Dismiss() }

// Active reports whether the notice is still up.
func (h ToastHandle) Active() bool { return h.overlay.Active() }

// toastClose is the close button of a notice: a ghost button whose mark
// is muted.
var toastClose = builtinVariant("toast-close", func(t theme.Theme) ButtonStyle {
	s := ButtonGhost.controlStyle(&t)
	s.Label = t.MutedFg
	return s
})

// toastPart names a button of a notice in its key.
type toastPart uint8

const (
	toastPartDismiss toastPart = iota + 1
	toastPartAction
)

// toastPartKey keys a notice's button by the notice's identity, so the
// button keeps its hover, press and focus when ToastHandle.Update rebuilds
// the notice, and buttons of different notices never share state.
type toastPartKey struct {
	id   *byte
	part toastPart
}

type toastOverlayWidget struct {
	widgetseal.Impl
	// id is the notice's identity: one per Show, carried to the widget an
	// Update builds by Adopt.
	id             *byte
	msg            ToastEntry
	close          func()
	title          *widget.TextWidget
	desc           *widget.TextWidget
	mark           *toastMark
	closeIcon      *icons.Widget
	dismissBtn     *ButtonWidget
	actionBtn      *ButtonWidget
	body           *widget.BoxWidget
	rowFlow        *widget.RowWidget
	column         *widget.ColumnWidget
	surface        ggui.Widget
	cardSize       ggui.Size
	env            ggui.Env
	countdownID    uint64
	countdownBarID uint64
}

type toastCardWidget struct {
	widgetseal.Impl
	w *toastOverlayWidget
}

func (c *toastCardWidget) Layout(cs ggui.Constraints, _ ggui.Env) ggui.Size {
	return cs.Constrain(c.w.cardSize)
}

func (c *toastCardWidget) Paint(dst *ggui.Canvas, card ggui.Rect) {
	c.w.paintCard(dst, card)
}

func newToastOverlayWidget(msg ToastEntry, close func()) *toastOverlayWidget {
	w := &toastOverlayWidget{
		id:        new(byte),
		msg:       msg,
		close:     close,
		title:     widget.Text(msg.title),
		closeIcon: Icon(icons.Close),
	}
	if msg.description != "" {
		w.desc = widget.Text(msg.description)
	}
	w.dismissBtn = ButtonWith(w.closeIcon, func(ggui.UI) { close() }).Variant(toastClose).Size(ButtonIconSmall)
	w.dismissBtn.defaultWords = func(s *Strings) string { return fmt.Sprintf(s.DismissFormat, msg.title) }
	if msg.actionLabel != "" {
		w.actionBtn = Button(msg.actionLabel, func(ggui.UI) {
			close()
			ggui.RunAction(msg.action)
		}).Outline().Size(ButtonSmall)
	}
	texts := []ggui.Widget{w.title}
	if w.desc != nil {
		texts = append(texts, w.desc)
	}
	w.column = widget.Column(texts...).Align(widget.AlignStretch)
	var parts []ggui.Widget
	if msg.kind != ToastPlain {
		w.mark = &toastMark{kind: msg.kind}
		parts = append(parts, w.mark)
	}
	parts = append(parts, widget.Expanded(w.column))
	if w.actionBtn != nil {
		parts = append(parts, w.actionBtn)
	}
	parts = append(parts, w.dismissBtn)
	w.rowFlow = widget.Row(parts...).Align(widget.AlignCenter)
	w.body = widget.Box(w.rowFlow)
	w.surface = msg.motion.wrap(&toastCardWidget{w: w})
	w.keyParts()
	return w
}

// keyParts keys the notice's buttons by its identity.
func (w *toastOverlayWidget) keyParts() {
	w.dismissBtn.inter.SetKey(toastPartKey{id: w.id, part: toastPartDismiss})
	if w.actionBtn != nil {
		w.actionBtn.inter.SetKey(toastPartKey{id: w.id, part: toastPartAction})
	}
}

// HitID implements ggui.Identified: the notice's identity, which an
// updated notice keeps.
func (w *toastOverlayWidget) HitID() any { return w.id }

// Adopt implements ggui.Adopter: a notice built by ToastHandle.Update takes
// the identity of the one it replaces, and its buttons their hover, press
// and focus.
func (w *toastOverlayWidget) Adopt(prev any) {
	p, ok := prev.(*toastOverlayWidget)
	if !ok || p == w {
		return
	}
	w.id = p.id
	// Overlay replacement and HitPointer can both call Adopt. Move each
	// set of IDs once so the second call preserves the first transfer.
	if p.countdownID != 0 {
		w.countdownID, w.countdownBarID = p.countdownID, p.countdownBarID
		p.countdownID, p.countdownBarID = 0, 0
	}
	if w.mark != nil && p.mark != nil && p.mark.loopID != 0 {
		w.mark.loopID, p.mark.loopID = p.mark.loopID, 0
	}
	w.keyParts()
	w.dismissBtn.Adopt(p.dismissBtn)
	if w.actionBtn != nil && p.actionBtn != nil {
		w.actionBtn.Adopt(p.actionBtn)
	}
	// An in-place Update keeps the toast where it stands instead of replaying
	// its enter transition, while preserving any configured exit transition.
	if tr, ok := w.surface.(*widget.TransitionWidget); ok {
		tr.In(ggui.Transition{})
	}
}

func (w *toastOverlayWidget) Semantics() (ggui.Role, string) {
	return ggui.RoleStatus, w.msg.title
}

func (w *toastOverlayWidget) HandlePointer(ev ggui.PointerEvent) bool {
	return ev.Kind != ggui.PointerScroll
}

// OverlayNoticeSize implements ggui.OverlayNoticeSizer so the OverlayHost can
// accumulate actual card heights across variable-height toasts without overlap.
func (w *toastOverlayWidget) OverlayNoticeSize() (height, gap float64) {
	gap = theme.Of(w.env).Space * 1.5
	if gap <= 0 {
		gap = 12
	}
	return w.cardSize.H, gap
}

func (w *toastOverlayWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	w.env = env
	t := theme.Of(env)
	setTextStyle(w.title, t.Text.Merge(t.Label)).Color(t.PopoverFg)
	if w.desc != nil {
		setTextStyle(w.desc, t.Text).Color(t.MutedFg)
	}
	w.closeIcon.Size(t.IconSize)
	w.column.Gap(t.Space / 2)
	w.rowFlow.Gap(t.Space * 1.5)
	w.body.Pad(t.Space * 2)

	margin := t.Space * 2
	maxW := float64(toastWidth)
	maxH := ggui.Unbounded
	hasViewport := c.MaxW < ggui.Unbounded && c.MaxH < ggui.Unbounded
	if hasViewport {
		maxW = min(maxW, max(0, c.MaxW-margin*2))
		maxH = max(0, c.MaxH-margin*2)
	}
	cs := ggui.Constraints{MinW: maxW, MaxW: maxW, MaxH: maxH}
	w.cardSize = w.body.Layout(cs, env.WithText(ggui.TextStyle{Color: t.PopoverFg}))
	ggui.MeasureWidget(w.surface, ggui.Tight(w.cardSize), env)
	if hasViewport {
		return c.Constrain(c.Max())
	}
	return c.Constrain(w.cardSize)
}

func (w *toastOverlayWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := theme.Of(w.env)
	curEnv := dst.Env()
	margin := t.Space * 2
	stackOffset := ggui.OverlayNoticeOffset(curEnv)
	x := r.Origin.X + margin + max(0, r.Size.W-margin*2-w.cardSize.W)*w.msg.position.alignX()
	var y float64
	if w.msg.position.top() {
		y = r.Origin.Y + margin + stackOffset
		if stackOffset > 0 && y+w.cardSize.H > r.Origin.Y+r.Size.H-margin {
			return
		}
	} else {
		y = r.Origin.Y + r.Size.H - margin - w.cardSize.H - stackOffset
		if stackOffset == 0 {
			y = max(r.Origin.Y, y)
		} else if y < r.Origin.Y+margin {
			return
		}
	}
	card := ggui.Rct(ggui.Pt(x, y), w.cardSize)
	dst.Paint(w.surface, card)
}

func (w *toastOverlayWidget) paintCard(dst *ggui.Canvas, card ggui.Rect) {
	t := theme.Of(w.env)
	curEnv := dst.Env()
	controlkit.PaintShadows(dst, card, t.RadiusXl, t.OverlayShadow, t.OverlayContact)
	dst.FillRoundRect(card, t.RadiusXl, t.Popover)
	dst.StrokeRoundRect(card, t.RadiusXl, t.BorderWidth, t.Border)
	dst.HitPointer(card, w)
	dst.HitCursor(card, ggui.CursorShapeDefault)
	barCol := pick(w.msg.kind == ToastError, t.Destructive, t.Primary)
	dst.DescribeNode(card, w, func(dst *ggui.Canvas) {
		dst.Paint(w.body, card)
		if w.offloadCountdownBar(dst, card, curEnv, barCol) {
			return
		}
		bar, ok := w.countdownBarRect(card, curEnv)
		if !ok {
			return
		}
		dst.FillRoundRect(bar, bar.Size.H/2, barCol)
	})
}

func (w *toastOverlayWidget) offloadCountdownBar(dst *ggui.Canvas, card ggui.Rect, env ggui.Env, col color.Color) bool {
	if !w.msg.countdown || !dst.SupportsOffload() {
		return false
	}
	expiresAt, duration := ggui.OverlayExpiry(env)
	if duration <= 0 || expiresAt.IsZero() {
		return false
	}
	if expiresAt.Sub(ggui.FrameTime()) <= 0 {
		return false
	}
	t := theme.Of(w.env)
	inset, thick := t.Space*2, t.BorderWidth*2
	fullW := max(0, card.Size.W-inset*2)
	if fullW <= 0 || thick <= 0 {
		return false
	}
	fullBar := ggui.Rct(card.Origin.Add(ggui.Pt(inset, card.Size.H-t.Space/2-thick)), ggui.Sz(fullW, thick))
	scale := dst.Scale()
	if !(scale > 0) || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return false
	}
	pxW := int(math.Ceil((fullBar.Origin.X+fullBar.Size.W)*scale)) - int(math.Floor(fullBar.Origin.X*scale))
	pxH := int(math.Ceil((fullBar.Origin.Y+fullBar.Size.H)*scale)) - int(math.Floor(fullBar.Origin.Y*scale))
	if pxW <= 0 || pxH <= 0 {
		return false
	}
	if w.countdownID == 0 {
		w.countdownID = ggui.NextNativeLoopID()
		w.countdownBarID = ggui.NextNativeLoopID()
	}
	radius := float32(pxH) / 2
	rect := image.Rect(0, 0, pxW, pxH)
	return dst.Offload(fullBar, ggui.OffloadSpec{
		ID: w.countdownID,
		Layers: []ggui.MotionLayer{
			{ID: w.countdownID},
			{
				ID:         w.countdownBarID,
				Parent:     w.countdownID,
				Frame:      rect,
				Clip:       rect,
				ClipRadius: radius,
				Content: ggui.MotionContent{
					Kind:         ggui.MotionRect,
					Color:        color.NRGBAModel.Convert(col).(color.NRGBA),
					CornerRadius: radius,
				},
				Tracks: []ggui.MotionTrack{{
					Property: ggui.MotionTranslateX,
					Values:   []float32{0, -float32(pxW)},
					Times:    []float32{0, 1},
					Duration: duration,
					Repeat:   1,
					Hold:     true,
					Begin:    expiresAt.Add(-duration),
				}},
			},
		},
	})
}

func (w *toastOverlayWidget) countdownBarRect(card ggui.Rect, env ggui.Env) (ggui.Rect, bool) {
	if !w.msg.countdown {
		return ggui.Rect{}, false
	}
	expiresAt, duration := ggui.OverlayExpiry(env)
	if duration <= 0 || expiresAt.IsZero() {
		return ggui.Rect{}, false
	}
	now := ggui.FrameTime()
	remaining := expiresAt.Sub(now)
	if remaining > 0 {
		ggui.Now()
	}
	fraction := clamp(float64(remaining)/float64(duration), 0, 1)
	t := theme.Of(w.env)
	inset, thick := t.Space*2, t.BorderWidth*2
	barW := max(0, card.Size.W-inset*2) * fraction
	if barW <= 0 {
		return ggui.Rect{}, false
	}
	return ggui.Rct(card.Origin.Add(ggui.Pt(inset, card.Size.H-t.Space/2-thick)), ggui.Sz(barW, thick)), true
}

// toastMark is the icon a typed notice leads with, at the theme's icon
// size in the notice's text color: a spinner for one that is loading.
type toastMark struct {
	widgetseal.Impl
	kind    ToastType
	role    icons.Role
	env     ggui.Env
	reduced bool
	loopID  uint64
}

func (m *toastMark) nativeLoopID() uint64 {
	if m.loopID == 0 {
		m.loopID = ggui.NextNativeLoopID()
	}
	return m.loopID
}

func (m *toastMark) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	m.env, m.reduced = env, env.ReducedMotion()
	t := theme.Of(env)
	want, fallback := icons.Info, icons.Info
	switch m.kind {
	case ToastSuccess:
		want, fallback = toastSuccessRole, icons.Check
	case ToastWarning:
		want, fallback = toastWarningRole, icons.Alert
	case ToastError:
		want, fallback = toastErrorRole, icons.Alert
	case ToastLoading:
		want, fallback = icons.Loader, icons.Loader
	}
	m.role = want
	if want != fallback && icons.Resolve(env, lucideset.Set(), want) == nil {
		m.role = fallback
	}
	return c.Constrain(ggui.Sz(t.IconSize, t.IconSize))
}

func (m *toastMark) Paint(dst *ggui.Canvas, r ggui.Rect) {
	th := theme.Of(m.env)
	col := pick(m.kind == ToastError, th.Destructive, th.PopoverFg)
	phase := 0.0
	if m.kind == ToastLoading && !m.reduced && !dst.Visible(r).Empty() {
		if dst.SupportsNativeLoop() {
			if at, spec, ok := spinnerLoopSpec(dst, m.env, r, col, func(ggui.Rect) uint64 { return m.nativeLoopID() }); ok && dst.NativeLoop(at, spec) {
				return
			}
		}
		phase = spinPhase()
	}
	PaintIcon(dst, m.env, m.role, r, col, phase)
}

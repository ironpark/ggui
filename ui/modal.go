package ui

import (
	"reflect"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

const (
	// dialogWidth is a dialog's default width until Width says otherwise:
	// shadcn's sm:max-w-sm.
	dialogWidth = 384

	// alertDialogSmallWidth is the width of a Small alert dialog: shadcn's
	// max-w-xs.
	alertDialogSmallWidth = 320
	// alertDialogMediaSize is the side of the tile Media sits in, and
	// alertDialogMediaIcon the size of an icon in it.
	alertDialogMediaSize = 40
	alertDialogMediaIcon = 24

	// sheetWidth is how wide a sheet on the left or right is, and
	// sheetWidthShare the most of the window it takes: shadcn's sm:max-w-sm
	// and w-3/4.
	sheetWidth      = 384
	sheetWidthShare = .75
	// drawerHeadroom is what a drawer as tall as its content leaves of the
	// window above it: shadcn's max-height of 100dvh - 6rem.
	drawerHeadroom = 96
	// drawerHandleStrip is the height of the strip the swipe handle sits in,
	// and the two after it the handle's own size.
	drawerHandleStrip  = 12
	drawerHandleWidth  = 96
	drawerHandleHeight = 4
)

// sheetSide is the internal edge representation shared by SheetOverlay and
// DrawerOverlay.
type sheetSide int

const (
	sheetRight sheetSide = iota
	sheetLeft
	sheetTop
	sheetBottom
)

// comparableKey reports whether v can be compared with == without panicking,
// including structs/arrays that contain non-comparable interface payloads.
func comparableKey(v any) bool {
	if v == nil {
		return true
	}
	return comparableValue(reflect.ValueOf(v))
}

func comparableValue(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	if !v.Type().Comparable() {
		return false
	}
	switch v.Kind() {
	case reflect.Interface:
		return v.IsNil() || comparableValue(v.Elem())
	case reflect.Array:
		for i := range v.Len() {
			if !comparableValue(v.Index(i)) {
				return false
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if !comparableValue(v.Field(i)) {
				return false
			}
		}
	}
	return true
}

// autoKey returns the current reactive owner's positional AutoID, or nil
// outside any keyed root.
func autoKey() any {
	var i ggui.Interactive
	i.AutoKey()
	return i.HitID()
}

// mutedText is the style of a description: the theme's body text in its
// muted color.
func mutedText(t *theme.Theme) ggui.TextStyle {
	s := t.Text
	s.Color = t.MutedFg
	return s
}

// overlaySurfaceSink blocks pointer presses on an overlay surface from reaching
// the scrim behind it, names the panel for hit queries, and lets bare arrow
// keys step focus within the overlay.
type overlaySurfaceSink struct {
	owner ggui.Semantic
	rtl   bool
}

func (s overlaySurfaceSink) Semantics() (ggui.Role, string) {
	if s.owner == nil {
		return "", ""
	}
	return s.owner.Semantics()
}

func (overlaySurfaceSink) HandlePointer(ev ggui.PointerEvent) bool {
	ggui.NoRepaint()
	return ev.Kind != ggui.PointerScroll
}

func (s overlaySurfaceSink) HandleKeyWithin(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress || ev.Mods != (ggui.Mods{}) {
		return false
	}
	switch controlkit.DirectionalKey(ev, s.rtl).Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowUp:
		ggui.MoveFocus(-1)
		return true
	case ggui.KeyArrowRight, ggui.KeyArrowDown:
		ggui.MoveFocus(1)
		return true
	}
	return false
}

// localizedLabel renders a single-line text label chosen from the current Env's
// Strings without mutating an enclosing ButtonWidget during Layout.
type localizedLabel struct {
	widgetseal.Impl
	pick func(*Strings) string
	text *widget.TextWidget
	last string
}

func newLocalizedLabel(pick func(*Strings) string) *localizedLabel {
	return &localizedLabel{pick: pick}
}

func (w *localizedLabel) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s := w.pick(stringsOf(env))
	if w.text == nil {
		w.text = widget.Text(s).NoWrap()
		w.last = s
	} else if s != w.last {
		w.text.Content(s)
		w.last = s
	}
	return w.text.Layout(c, env)
}

func (w *localizedLabel) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if w.text != nil {
		dst.Paint(w.text, r)
	}
}

func (w *localizedLabel) Baseline() (float64, bool) {
	return ggui.BaselineOf(w.text)
}

package ui

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// NumberInputWidget is a number field with − and + steppers: the number is
// typed into a text editor and committed on Enter or when the field loses
// focus, and stepped by the buttons, ArrowUp and ArrowDown (with Shift, ten
// steps at a time) or an assistive technology. A screen reader sees one
// spin button with its range, which is the editor: its caret and characters
// read as any field's do. Build one with NumberInput.
type NumberInputWidget struct {
	widgetseal.Impl
	props     property.Owner
	inter     ggui.Interactive
	value     ggui.Binding[float64]
	text      *ggui.StateValue[string]
	syncedVal float64 // last value synced into text
	synced    bool
	input     *widget.TextInputWidget
	lo, hi    float64
	step      float64
	digits    int // decimals shown; -1 follows the step
	onChange  func(float64)

	dec, inc    *numberStepper
	row         *widget.RowWidget
	box         *widget.BoxWidget
	theme       *theme.Theme
	disabled    bool                 // own or inherited, as of the last Layout
	invalidProp property.Value[bool] // set by Invalid or BindInvalid
	invalid     bool                 // Invalid, or inside a Field showing an error
	motion      time.Duration
	sides       JoinedSides // the sides a ButtonGroup joins it on
}

// NumberInput creates a number field bound to value, stepping by 1 with no
// bounds and showing as many decimals as the step has.
//
//	ui.Field("Quantity", ui.NumberInput(qty).Range(0, 99))
func NumberInput(value ggui.Binding[float64]) *NumberInputWidget {
	property.Require(value, "NumberInput")
	n := &NumberInputWidget{value: value, step: 1, digits: -1, lo: math.Inf(-1), hi: math.Inf(1)}
	initVal := reactive.Peek(value)
	n.text = ggui.State(n.format(initVal))
	n.syncedVal, n.synced = initVal, true
	n.input = widget.TextInput(n.text).MinWidth(64).Filter(numberChars).OnKey(n.key).OnCommit(func(string) { n.commit() }).
		OnDescribe(n.describe).OnAction(n.act)
	n.dec = &numberStepper{n: n, dir: -1}
	n.inc = &numberStepper{n: n, dir: 1}
	n.dec.Role, n.inc.Role = ggui.RoleButton, ggui.RoleButton
	return n
}

// Range bounds the value to [lo, hi]; typed and stepped values are clamped
// to it and the stepper that would leave it is disabled.
func (n *NumberInputWidget) Range(lo, hi float64) *NumberInputWidget {
	defer property.Watch(&n.props, &n.hi)()
	defer property.Watch(&n.props, &n.lo)()
	n.lo, n.hi = min(lo, hi), max(lo, hi)
	return n
}

// Step sets how far one step moves the value; the default is 1. Without a
// Precision the field shows as many decimals as the step has.
func (n *NumberInputWidget) Step(step float64) *NumberInputWidget {
	defer property.Watch(&n.props, &n.step)()
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		step = 1
	}
	n.step = step
	n.reformat()
	return n
}

// Precision sets how many decimals are shown, and what a committed value
// is rounded to.
func (n *NumberInputWidget) Precision(digits int) *NumberInputWidget {
	defer property.Watch(&n.props, &n.digits)()
	n.digits = max(digits, 0)
	n.reformat()
	return n
}

// Name names the field for Probe.Find and the inspector.
func (n *NumberInputWidget) Name(s string) *NumberInputWidget { n.input.Name(s); return n }

// SetName names the field, as a Field's label does.
func (n *NumberInputWidget) SetName(s string) { n.input.Name(s) }

// HasName reports whether the field has a name of its own.
func (n *NumberInputWidget) HasName() bool { return n.input.HasName() }

// BindName binds the field's name to r; see ggui.Interactive.BindName.
func (n *NumberInputWidget) BindName(r ggui.Readable[string]) *NumberInputWidget {
	n.input.BindName(r)
	return n
}

// Key gives the field an identity, so a rebuilt one that also moved keeps
// its caret and focus.
func (n *NumberInputWidget) Key(k any) *NumberInputWidget { n.input.Key(k); return n }

// HitID implements ggui.Identified.
func (n *NumberInputWidget) HitID() any { return n.input.HitID() }

// Semantics reports the same name and role as the editor.
func (n *NumberInputWidget) Semantics() (ggui.Role, string) {
	return ggui.RoleSpinButton, n.input.SemanticName()
}

// Disabled greys the field out and ignores input while v is true.
func (n *NumberInputWidget) Disabled(v bool) *NumberInputWidget { n.inter.SetInert(v); return n }

// BindDisabled follows r for Disabled without a rebuild.
func (n *NumberInputWidget) BindDisabled(r ggui.Readable[bool]) *NumberInputWidget {
	n.inter.BindInert(r)
	return n
}

// Invalid marks the field as failing validation: a Destructive border and ring.
// A field inside a Field holding an error is invalid without it.
func (n *NumberInputWidget) Invalid(v bool) *NumberInputWidget {
	property.Set(&n.props, &n.invalidProp, v)
	return n
}

// BindInvalid follows r for Invalid without a rebuild.
func (n *NumberInputWidget) BindInvalid(r ggui.Readable[bool]) *NumberInputWidget {
	property.Bind(&n.props, &n.invalidProp, r, "BindInvalid")
	return n
}

// OnChange fires with the new value after a commit or a step changed it.
func (n *NumberInputWidget) OnChange(fn func(float64)) *NumberInputWidget { n.onChange = fn; return n }

// Input returns the editor inside, for Focused and its text setters.
func (n *NumberInputWidget) Input() *widget.TextInputWidget { return n.input }

// precision is the number of decimals shown.
func (n *NumberInputWidget) precision() int {
	if n.digits >= 0 {
		return n.digits
	}
	s := strconv.FormatFloat(n.step, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return min(len(s)-i-1, 10)
	}
	return 0
}

// format writes v as the field shows it.
func (n *NumberInputWidget) format(v float64) string {
	s := strconv.FormatFloat(v, 'f', n.precision(), 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-") // no "-0"
	}
	return s
}

// reformat rewrites the text after the precision changed.
func (n *NumberInputWidget) reformat() {
	if n.text != nil {
		v := reactive.Peek(n.value)
		n.syncedVal, n.synced = v, true
		reactive.Set(n.text, n.format(v))
	}
}

// normalize rounds v to the precision shown and clamps it to the range.
func (n *NumberInputWidget) normalize(v float64) float64 {
	if r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', n.precision(), 64), 64); err == nil {
		v = r
	}
	return clamp(v, n.lo, n.hi) + 0 // + 0 turns -0 into 0
}

// parse reads typed text as a number, accepting a Unicode minus and a
// comma decimal separator.
func parseNumber(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "−", "-"))
	if !strings.Contains(s, ".") {
		s = strings.Replace(s, ",", ".", 1)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// numberChars drops what cannot be part of a number as it is typed.
func numberChars(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r == '.', r == ',', r == '-', r == '+', r == 'e', r == 'E', r == '−':
			return r
		}
		return -1
	}, s)
}

// set stores v, normalised, shows it and reports a change.
func (n *NumberInputWidget) set(v float64) {
	v = n.normalize(v)
	setChanged(n.value, v, n.onChange)
	n.syncedVal, n.synced = reactive.Peek(n.value), true
	reactive.Set(n.text, n.format(v))
}

// commit parses what was typed into the value; text that is not a number
// reverts to the value it replaced.
func (n *NumberInputWidget) commit() {
	if v, ok := parseNumber(reactive.Peek(n.text)); ok {
		n.set(v)
		return
	}
	n.reformat()
}

// current is the value a step starts from: what is typed, while it reads
// as a number, else the value.
func (n *NumberInputWidget) current() float64 {
	if v, ok := parseNumber(reactive.Peek(n.text)); ok {
		return v
	}
	return reactive.Peek(n.value)
}

// canStep reports whether a step in dir would move the value.
func (n *NumberInputWidget) canStep(dir int) bool {
	if n.disabled || n.inter.IsInert() {
		return false
	}
	v := reactive.Peek(n.value)
	if dir > 0 {
		return v < n.hi
	}
	return v > n.lo
}

// stepBy moves the value by k steps.
func (n *NumberInputWidget) stepBy(k float64) {
	n.set(n.current() + k*n.step)
}

// key steps on ArrowUp and ArrowDown, ten steps with Shift.
func (n *NumberInputWidget) key(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress || ev.Mods.Ctrl || ev.Mods.Alt || ev.Mods.Meta {
		return false
	}
	k := 1.0
	if ev.Mods.Shift {
		k = 10
	}
	switch ev.Key {
	case ggui.KeyArrowUp:
		n.stepBy(k)
	case ggui.KeyArrowDown:
		n.stepBy(-k)
	case ggui.KeyPageUp:
		n.stepBy(10)
	case ggui.KeyPageDown:
		n.stepBy(-10)
	default:
		return false
	}
	return true
}

// describe makes the editor's node a spin button carrying the range and
// the value; the text shown for it, the caret and the characters are the
// editor's. Min and Max are 0 without a Range.
func (n *NumberInputWidget) describe(node *ggui.SemanticsNode) {
	node.Role = ggui.RoleSpinButton
	node.Now = reactive.Peek(n.value)
	node.Actions |= ggui.ActionIncrement | ggui.ActionDecrement
	if !math.IsInf(n.lo, 0) || !math.IsInf(n.hi, 0) {
		node.Min, node.Max = n.lo, n.hi
	}
}

// act increments, decrements and sets the value, from a number or from
// text; moving the caret is the editor's.
func (n *NumberInputWidget) act(a ggui.SemanticsAction) bool {
	switch a.Kind {
	case ggui.ActionIncrement:
		n.stepBy(1)
	case ggui.ActionDecrement:
		n.stepBy(-1)
	case ggui.ActionSetValue:
		v := a.Num
		if a.Text != "" {
			var ok bool
			if v, ok = parseNumber(a.Text); !ok {
				return false
			}
		}
		n.set(v)
	default:
		return false
	}
	return true
}

// Layout implements ggui.Widget.
func (n *NumberInputWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer n.props.Layout().EndLayout()
	n.inter.Sync()
	if v := reactive.Get(n.value); !n.synced || (v != n.syncedVal && !(math.IsNaN(v) && math.IsNaN(n.syncedVal))) {
		n.syncedVal, n.synced = v, true
		if formatted := n.format(v); reactive.Peek(n.text) != formatted {
			reactive.Set(n.text, formatted)
		}
	}
	n.theme = themeOf(env)
	t := n.theme
	inherited := env.Inert()
	n.disabled = n.inter.IsInert() || inherited
	fieldInv, _ := env.Get(fieldInvalid)
	n.invalid = n.invalidProp.Get() || fieldInv
	n.motion = env.Motion(t.MotionFast)
	n.sides, env = takeJoinedSides(env)
	if n.row == nil {
		n.row = widget.Row(widget.Expanded(n.input), n.dec, n.inc)
		n.box = widget.Box(n.row)
	}
	n.row.Gap(t.Space / 2)
	// The colors follow the field's state in Paint; see fieldChromeJoined.
	fieldBoxShape(n.box, t, t.FieldPad)
	size := n.box.Layout(c, env.With(ggui.InputDisabledKey, n.disabled))
	n.disabled = n.disabled || n.input.IsDisabled()
	return size
}

// Baseline implements ggui.Baseliner: the editor's, inside the padding.
func (n *NumberInputWidget) Baseline() (float64, bool) { return n.box.Baseline() }

// Paint implements ggui.Widget.
func (n *NumberInputWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	n.inter.Sync()
	// The whole box, padding included, focuses and clicks into the editor,
	// which is the element: it describes itself as the spin button.
	if n.disabled {
		dst.Describe(r, n.input)
	} else {
		n.inter.Hit(dst, r, n.input, ggui.CursorShapeText)
	}
	at := ggui.Anchor{Rect: r, ID: n.input.HitID()}
	fieldChromeJoined(dst, at, n.box, r, fieldLook{theme: themeOrDefault(n.theme), focused: n.input.Focused(), invalid: n.invalid, inert: n.disabled, motion: n.motion, sides: n.sides.within(dst)})
	dst.Paint(n.box, r)
}

// numberStepper is the − or + button beside the editor. It takes the
// pointer only: the keyboard steps from the editor, and the spin button's
// actions are what an assistive technology uses, so it is not in the Tab
// order or the accessibility tree.
type numberStepper struct {
	widgetseal.Impl
	ggui.Interactive
	n   *NumberInputWidget
	dir int
	env ggui.Env
}

func (s *numberStepper) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s.env = env
	words := stringsOf(env)
	s.SetName(pick(s.dir < 0, words.NumberDecrement, words.NumberIncrement))
	side := themeOf(env).IconSize * 1.25
	return c.Constrain(ggui.Sz(side, side))
}

func (s *numberStepper) HandlePointer(ev ggui.PointerEvent) bool {
	return s.Pointer(ev, func() {
		if s.n.canStep(s.dir) {
			s.n.stepBy(float64(s.dir))
		}
	})
}

func (s *numberStepper) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(s.n.theme)
	enabled := s.n.canStep(s.dir)
	if enabled {
		dst.HitPointer(r, s)
		dst.HitCursor(r, ggui.CursorShapeDefault)
		if s.Hovered {
			dst.FillRoundRect(r, t.Radius/2, t.Accent)
		}
	} else {
		s.Hovered, s.Pressed = false, false
	}
	role := pick(s.dir < 0, icons.Minus, icons.Plus)
	col := pick(enabled, pick(s.Hovered, t.AccentFg, t.Fg), t.Disabled(t.MutedFg))
	controlkit.PaintIconAt(dst, s.env, controlkit.IconMark{Role: role, Center: r.Center(), Size: t.IconSize * .875, Color: col})
}

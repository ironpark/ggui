package ui

import (
	"fmt"
	"image/color"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// InputOTPPart describes a group of slots or a visual separator. Parts are
// presentation configuration; the whole OTP remains a single native editor.
type InputOTPPart interface{ otpPart() }
type InputOTPSlotSpec struct{ Index int }

func InputOTPSlot(index int) InputOTPSlotSpec { return InputOTPSlotSpec{index} }

type InputOTPGroupSpec struct{ slots []InputOTPSlotSpec }

func (InputOTPGroupSpec) otpPart() {}
func InputOTPGroup(slots ...InputOTPSlotSpec) InputOTPGroupSpec {
	return InputOTPGroupSpec{append([]InputOTPSlotSpec(nil), slots...)}
}

type InputOTPSeparatorSpec struct{}

func (InputOTPSeparatorSpec) otpPart()         {}
func InputOTPSeparator() InputOTPSeparatorSpec { return InputOTPSeparatorSpec{} }

type otpCell struct {
	index       int
	rect        ggui.Rect
	left, right bool // outer visual edges of its group
}
type otpGroup struct{ rect ggui.Rect }

// InputOTPWidget presents one editor as individually focused character slots.
// It retains native IME, clipboard, undo, selection and accessibility editing.
type InputOTPWidget struct {
	widgetseal.Impl
	props                property.Owner
	inter                ggui.Interactive
	input                *widget.TextInputWidget
	maxLength            int
	parts                []InputOTPPart
	accept               func(rune) bool
	invalid              bool
	invalidWhen          ggui.Readable[bool]
	disabled             bool
	rtl                  bool
	slotSize             float64 // set by SlotSize; zero follows the theme
	slot, gap, sepWidth  float64 // as of the last Layout
	motion               time.Duration
	anchors              []ggui.Anchor // one per slot, for its eased ring
	anchorOwner          any
	placeholder          []rune
	onChange, onComplete func(string)
	theme                *theme.Theme
	env                  ggui.Env
	cells                []otpCell
	groups               []otpGroup
	separators           []ggui.Rect
	labels               []*widget.TextWidget
	sizes                []ggui.Size
	lastText             string
	rect                 ggui.Rect
	blink                time.Time
	caretLayer           uint64
	caretAdopted         bool
	winBlurred           bool
	reduced              bool
	dragAnchor           int
}

// InputOTP creates a digits-only code field. Without explicit parts it draws
// one joined group. Values are limited to maxLength Unicode code points.
// Filtering removes disallowed characters, including separators in pasted codes.
func InputOTP(value ggui.Binding[string], maxLength int, parts ...InputOTPPart) *InputOTPWidget {
	property.Require(value, "InputOTP")
	o := &InputOTPWidget{maxLength: max(1, maxLength), parts: append([]InputOTPPart(nil), parts...), lastText: "\x00"}
	o.inter.Role = ggui.RoleTextField
	o.inter.AutoKey()
	o.accept = func(r rune) bool { return r >= '0' && r <= '9' }
	o.input = widget.TextInput(value).Filter(o.normalize).OnChange(func(s string) {
		o.blink = ggui.Now()
		if o.onChange != nil {
			o.onChange(s)
		}
		if utf8.RuneCountInString(s) == o.maxLength && o.onComplete != nil {
			o.onComplete(s)
		}
	})
	if len(o.parts) == 0 {
		o.Groups(o.maxLength)
	}
	return o
}
func (o *InputOTPWidget) normalize(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		if o.accept == nil || o.accept(r) {
			b.WriteRune(r)
			n++
			if n == o.maxLength {
				break
			}
		}
	}
	return b.String()
}

// Groups replaces composition with joined groups separated by a minus sign.
// Counts must add to MaxLength; invalid compositions panic during Layout.
func (o *InputOTPWidget) Groups(counts ...int) *InputOTPWidget {
	defer property.Watch(&o.props, &o.parts)()
	o.parts = nil
	index := 0
	for i, n := range counts {
		if i > 0 {
			o.parts = append(o.parts, InputOTPSeparator())
		}
		slots := make([]InputOTPSlotSpec, max(0, n))
		for j := range slots {
			slots[j] = InputOTPSlot(index)
			index++
		}
		o.parts = append(o.parts, InputOTPGroup(slots...))
	}
	return o
}
func (o *InputOTPWidget) Name(s string) *InputOTPWidget   { o.SetName(s); return o }
func (o *InputOTPWidget) SetName(s string)                { o.inter.SetName(s); o.input.Name(s) }
func (o *InputOTPWidget) HasName() bool                   { return o.inter.HasName() }
func (o *InputOTPWidget) HitID() any                      { return o.inter.HitID() }
func (o *InputOTPWidget) Disabled(v bool) *InputOTPWidget { o.inter.SetInert(v); return o }
func (o *InputOTPWidget) BindDisabled(r ggui.Readable[bool]) *InputOTPWidget {
	o.inter.BindInert(r)
	return o
}
func (o *InputOTPWidget) Invalid(v bool) *InputOTPWidget {
	defer property.Watch(&o.props, &o.invalid)()
	defer property.Watch(&o.props, &o.invalidWhen)()
	o.invalid = v
	o.invalidWhen = nil
	return o
}
func (o *InputOTPWidget) BindInvalid(r ggui.Readable[bool]) *InputOTPWidget {
	property.Require(r, "BindInvalid")
	if !property.Same(o.invalidWhen, r) {
		o.invalidWhen = r
		o.props.Changed()
	}
	return o
}
func (o *InputOTPWidget) RTL(v bool) *InputOTPWidget {
	defer property.Watch(&o.props, &o.rtl)()
	o.rtl = v
	return o
}

// SlotSize sets the side of one slot. Without it a slot is as tall as a
// text field under the theme: a line of text and the field's padding.
func (o *InputOTPWidget) SlotSize(s float64) *InputOTPWidget {
	defer property.Watch(&o.props, &o.slotSize)()
	o.slotSize = max(1, s)
	return o
}
func (o *InputOTPWidget) Placeholder(s string) *InputOTPWidget {
	defer property.Watch(&o.props, &o.placeholder)()
	o.placeholder = []rune(s)
	return o
}
func (o *InputOTPWidget) OnChange(fn func(string)) *InputOTPWidget   { o.onChange = fn; return o }
func (o *InputOTPWidget) OnComplete(fn func(string)) *InputOTPWidget { o.onComplete = fn; return o }
func (o *InputOTPWidget) OnSubmit(fn func(string)) *InputOTPWidget   { o.input.OnSubmit(fn); return o }

// Alphanumeric accepts ASCII letters and digits.
func (o *InputOTPWidget) Alphanumeric() *InputOTPWidget {
	defer property.Watch(&o.props, &o.accept)()
	o.accept = func(r rune) bool { return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }
	return o
}

// Pattern accepts a character only if the expression matches that whole rune.
func (o *InputOTPWidget) Pattern(pattern *regexp.Regexp) *InputOTPWidget {
	defer property.Watch(&o.props, &o.accept)()
	o.accept = func(r rune) bool {
		if pattern == nil {
			return true
		}
		s := string(r)
		loc := pattern.FindStringIndex(s)
		return loc != nil && loc[0] == 0 && loc[1] == len(s)
	}
	return o
}
func (o *InputOTPWidget) Accept(fn func(rune) bool) *InputOTPWidget { o.accept = fn; return o }

// Input exposes the native editor for selection, submission and advanced use.
func (o *InputOTPWidget) Input() *widget.TextInputWidget { return o.input }
func (o *InputOTPWidget) Layout(c ggui.Constraints, e ggui.Env) ggui.Size {
	defer o.props.Layout().EndLayout()
	o.inter.Sync()
	o.env, o.theme, o.reduced = e, themeOf(e), e.ReducedMotion()
	inherited := e.Inert()
	o.disabled = o.inter.IsInert() || inherited
	if o.invalidWhen != nil {
		o.invalid = reactive.Get(o.invalidWhen)
	}
	o.input.Layout(c, e.With(ggui.InputDisabledKey, o.disabled))
	t := o.theme
	o.motion = e.Motion(t.MotionFast)
	// shadcn's size-8 slot, gap-2 between parts and size-4 separator, from
	// the tokens a text field and an icon take theirs from.
	o.slot = pick(o.slotSize > 0, o.slotSize, 20+t.FieldPad.Top+t.FieldPad.Bottom)
	o.gap, o.sepWidth = t.Space, t.IconSize
	if owner := ownerOf(&o.inter, o); len(o.anchors) != o.maxLength || owner != o.anchorOwner {
		o.anchors, o.anchorOwner = make([]ggui.Anchor, o.maxLength), owner
		for i := range o.anchors {
			o.anchors[i] = ggui.Anchor{ID: childKey{owner, i}}
		}
	}
	x := o.arrange()
	size := c.Constrain(ggui.Sz(x, o.slot))
	scale := 1.
	if x > size.W && x > 0 {
		scale = size.W / x
	}
	adapt := func(r ggui.Rect) ggui.Rect {
		r.Origin.X *= scale
		r.Size.W *= scale
		r.Size.H = min(o.slot, size.H)
		if o.rtl {
			r.Origin.X = min(x, size.W) - r.Origin.X - r.Size.W
		}
		return r
	}
	for i := range o.cells {
		o.cells[i].rect = adapt(o.cells[i].rect)
	}
	for i := range o.groups {
		o.groups[i].rect = adapt(o.groups[i].rect)
	}
	for i := range o.separators {
		o.separators[i] = adapt(o.separators[i])
	}
	if len(o.labels) != o.maxLength {
		o.labels = make([]*widget.TextWidget, o.maxLength)
		o.sizes = make([]ggui.Size, o.maxLength)
		for i := range o.labels {
			o.labels[i] = widget.Text("").NoWrap()
		}
	}
	o.lastText = "\x00"
	return size
}

// arrange lays the parts out in one row from zero, a gap apart, and
// returns its width. A slot index out of range, repeated or left out
// panics.
func (o *InputOTPWidget) arrange() float64 {
	o.cells = o.cells[:0]
	o.groups = o.groups[:0]
	o.separators = o.separators[:0]
	x := 0.
	seen := make([]bool, o.maxLength)
	for p, part := range o.parts {
		if p > 0 {
			x += o.gap
		}
		switch part := part.(type) {
		case InputOTPGroupSpec:
			x = o.arrangeGroup(part, x, seen)
		case InputOTPSeparatorSpec:
			o.separators = append(o.separators, ggui.Rct(ggui.Pt(x, 0.), ggui.Sz(o.sepWidth, o.slot)))
			x += o.sepWidth
		}
	}
	for _, ok := range seen {
		if !ok {
			panic("ui.InputOTP: groups must cover every slot")
		}
	}
	return x
}

// arrangeGroup lays the slots of part out from x, marking each in seen,
// and returns where the group ends.
func (o *InputOTPWidget) arrangeGroup(part InputOTPGroupSpec, x float64, seen []bool) float64 {
	start := x
	last := len(part.slots) - 1
	for k, slot := range part.slots {
		if slot.Index < 0 || slot.Index >= o.maxLength || seen[slot.Index] {
			panic("ui.InputOTP: each slot index must occur exactly once")
		}
		seen[slot.Index] = true
		left, right := k == 0, k == last
		if o.rtl {
			left, right = right, left
		}
		o.cells = append(o.cells, otpCell{slot.Index, ggui.Rct(ggui.Pt(x, 0.), ggui.Sz(o.slot, o.slot)), left, right})
		x += o.slot
	}
	o.groups = append(o.groups, otpGroup{ggui.Rct(ggui.Pt(start, 0.), ggui.Sz(x-start, o.slot))})
	return x
}
func (o *InputOTPWidget) Semantics() (ggui.Role, string) {
	return ggui.RoleTextField, pick(o.inter.SemanticName() != "", o.inter.SemanticName(), stringsOf(o.env).OneTimePassword)
}
func (o *InputOTPWidget) Describe() ggui.SemanticsNode {
	n := o.input.Describe()
	n.Role, n.Name = o.Semantics()
	n.Disabled = o.disabled
	n.Runs = nil
	words := stringsOf(o.env)
	n.Description = fmt.Sprintf(words.CodeLengthFormat, o.maxLength)
	if o.invalid {
		n.Description += words.InvalidCode
	}
	return n
}
func (o *InputOTPWidget) Paint(d *ggui.Canvas, r ggui.Rect) {
	o.rect = r
	o.inter.Sync()
	if o.invalidWhen != nil {
		o.invalid = reactive.Get(o.invalidWhen)
	}
	d.Describe(r, o)
	if !o.disabled {
		d.HitPointer(r, o)
		d.HitKey(r, o)
		d.HitCursor(r, ggui.CursorShapeText)
	}
	o.input.PaintCustom(d, r, o.paintSlots)
}
func (o *InputOTPWidget) paintSlots(d *ggui.Canvas, r ggui.Rect, state widget.TextInputState) ggui.Rect {
	ink := o.ink(d, r)
	o.paintGroups(d, r.Origin, ink)
	runes := []rune(state.Text)
	active := min(utf8.RuneCountInString(state.Text[:state.Caret]), o.maxLength-1)
	lo, hi := min(state.Anchor, state.Caret), max(state.Anchor, state.Caret)
	start, end := utf8.RuneCountInString(state.Text[:lo]), utf8.RuneCountInString(state.Text[:hi])
	if start < end {
		active = start
	}
	if state.Text != o.lastText {
		o.lastText = state.Text
		o.blink = ggui.FrameTime()
		o.relabel(runes, ink.fg)
	}
	caret := r
	for _, cell := range o.cells {
		at := ggui.Rct(cell.rect.Origin.Add(r.Origin), cell.rect.Size)
		i := cell.index
		// Interior borders are straight; only the group's two outer ends are rounded.
		if !cell.left {
			d.FillRect(ggui.Rct(at.Origin, ggui.Sz(1, at.Size.H)), ink.border)
		}
		selected := state.Focused && !o.disabled && (i == active || (i >= start && i < end))
		o.paintSlotRing(d, cell, at, selected)
		if i == active {
			caret = ggui.Rct(at.Center().Add(ggui.Pt(-.5, -8)), ggui.Sz(1, 16))
		}
		o.paintSlotLabel(d, i, at, ink.fg, len(runes))
		if i == active && selected && i >= len(runes) && !state.Composing {
			o.paintCaret(d, caret, ink.fg)
		}
	}
	return caret
}

// slotInk is the colors the slots are painted in, and how far the look of
// an invalid code has eased in.
type slotInk struct {
	fg, border, fill color.Color
	invalid          float64
}

// ink eases the look of an invalid code in or out over the anchor of r and
// returns the colors it gives the slots, dimmed while disabled.
func (o *InputOTPWidget) ink(d *ggui.Canvas, r ggui.Rect) slotInk {
	t := themeOrDefault(o.theme)
	// The border and the halo of an invalid code ease in and out together.
	invalid := controlkit.Ease(d, t, o.inter.Anchor(r), fieldInvalidSlot, pick(o.invalid, 1.0, 0.0), o.motion)
	ink := slotInk{fg: t.Fg, border: mix(t.InputBorder, t.Destructive, invalid), fill: t.Input, invalid: invalid}
	if o.disabled {
		ink.fg, ink.border, ink.fill = t.Disabled(ink.fg), t.Disabled(ink.border), t.Disabled(ink.fill)
	}
	return ink
}

// paintGroups paints the box of every group of slots and the separators
// between the groups, offset by origin.
func (o *InputOTPWidget) paintGroups(d *ggui.Canvas, origin ggui.Point, ink slotInk) {
	t := themeOrDefault(o.theme)
	for _, group := range o.groups {
		at := ggui.Rct(group.rect.Origin.Add(origin), group.rect.Size)
		// An invalid group keeps its destructive halo, focused or not.
		if ink.invalid > 0 && !o.disabled {
			controlkit.HaloStroke(d, at, t.Radius, fade(t.Halo(destructiveRing(t)), ink.invalid))
		}
		d.FillRoundRect(at, t.Radius, ink.fill)
		d.StrokeRoundRect(at, t.Radius, t.BorderWidth, ink.border)
	}
	for _, sep := range o.separators {
		center := ggui.Rct(sep.Origin.Add(origin), sep.Size).Center()
		controlkit.PaintIconAt(d, o.env, controlkit.IconMark{Role: icons.Minus, Center: center, Size: o.sepWidth, Color: ink.fg})
	}
}

// relabel gives every slot's label its character in fg, from runes or
// past them from the placeholder, and measures it.
func (o *InputOTPWidget) relabel(runes []rune, fg color.Color) {
	t := themeOrDefault(o.theme)
	for i, l := range o.labels {
		s := ""
		if i < len(runes) {
			s = string(runes[i])
		} else if i < len(o.placeholder) {
			s = string(o.placeholder[i])
		}
		l.Content(s).Color(fg)
		o.sizes[i] = l.Layout(ggui.Loose(ggui.Sz(o.slot, o.slot)), o.env.WithText(t.Text))
	}
}

// paintSlotRing eases the ring of the slot in cell, painted at at, in
// while it is selected and out after, as the slot's transition-all does.
// An invalid one keeps the destructive line and takes the halo an invalid
// field has.
func (o *InputOTPWidget) paintSlotRing(d *ggui.Canvas, cell otpCell, at ggui.Rect, selected bool) {
	t := themeOrDefault(o.theme)
	k := controlkit.Ease(d, t, o.anchors[cell.index], focusRingSlot, pick(selected, 1.0, 0.0), o.motion)
	if k <= 0 {
		return
	}
	line, halo := t.Ring, t.Halo(t.Ring)
	if o.invalid {
		line, halo = t.Destructive, t.Halo(destructiveRing(t))
	}
	otpSlotBorder(d, slotBorderSpec{rect: ggui.Rct(at.Origin.Add(ggui.Pt(-1, -1)), ggui.Sz(at.Size.W+2, at.Size.H+2)), radius: t.Radius + 1, width: 3, color: fade(halo, k), left: cell.left, right: cell.right})
	otpSlotBorder(d, slotBorderSpec{rect: at, radius: t.Radius, width: 1, color: fade(line, k), left: cell.left, right: cell.right})
}

// paintSlotLabel paints slot i's character centred in at: one of the
// first typed slots in fg, and the placeholder's past them muted.
func (o *InputOTPWidget) paintSlotLabel(d *ggui.Canvas, i int, at ggui.Rect, fg color.Color, typed int) {
	th := themeOrDefault(o.theme)
	col := fg
	if i >= typed {
		col = th.MutedFg
		if o.disabled {
			col = th.Disabled(col)
		}
	}
	o.labels[i].Color(col)
	sz := o.sizes[i]
	d.Clip(at).Paint(o.labels[i], ggui.Rct(at.Center().Add(ggui.Pt(-sz.W/2, -sz.H/2)), sz))
}

const (
	otpCaretPeriod  = time.Second
	otpCaretTimeout = 10 * time.Second
)

// paintCaret draws the fake OTP caret, handing its fade-blink cycle to the OS
// compositor when supported so the window submits zero GPU frames while idle.
func (o *InputOTPWidget) paintCaret(d *ggui.Canvas, caret ggui.Rect, fg color.Color) {
	if o.reduced {
		d.FillRect(caret, fg)
		return
	}
	now := ggui.FrameTime()
	if !ggui.WindowFocused() {
		o.winBlurred = true
		d.FillRect(caret, fg)
		return
	}
	if o.winBlurred {
		o.winBlurred = false
		o.blink = now
	}
	if o.blink.IsZero() || now.Before(o.blink) {
		o.blink = now
	}
	if now.Sub(o.blink) >= otpCaretTimeout {
		d.FillRect(caret, fg)
		return
	}
	if d.SupportsOffload() {
		// Adopt runs during hit registration. The previous handler may
		// already have painted its caret elsewhere in this pass.
		if o.caretLayer == 0 || (o.caretAdopted && d.InternalOffloadSubmitted(o.caretLayer, widgetseal.Token{})) {
			o.caretLayer = ggui.NextNativeLoopID()
		}
		o.caretAdopted = false
		if d.Offload(caret, ggui.OffloadSpec{
			ID: o.caretLayer,
			Layers: []ggui.MotionLayer{{
				ID: o.caretLayer,
				Content: ggui.MotionContent{
					Kind:  ggui.MotionRect,
					Color: color.NRGBAModel.Convert(fg).(color.NRGBA),
				},
				Tracks: []ggui.MotionTrack{{
					Property: ggui.MotionOpacity,
					Values:   []float32{1, 0, 0, 1, 1},
					Times:    []float32{0, 0.2, 0.5, 0.7, 1},
					Eases: []ggui.MotionEase{
						{Kind: ggui.MotionLinear},
						{Kind: ggui.MotionLinear},
						{Kind: ggui.MotionLinear},
						{Kind: ggui.MotionLinear},
					},
					Duration: otpCaretPeriod,
					Repeat:   float64(otpCaretTimeout / otpCaretPeriod),
					Hold:     true,
					Begin:    o.blink,
				}},
			}},
		}) {
			return
		}
	}
	if alpha := o.caretAlpha(); alpha > 0 {
		d.FillRect(caret, fade(fg, alpha))
	}
}

// caretAlpha is the opacity of the fake caret now, and asks for the frame
// in which it next changes. It follows shadcn's caret-blink over one
// second: out over the first fifth, gone until the half, back in over the
// next fifth and solid for the rest. Under reduced motion it stays solid.
func (o *InputOTPWidget) caretAlpha() float64 {
	if o.reduced {
		return 1
	}
	now := ggui.FrameTime()
	if !ggui.WindowFocused() {
		o.winBlurred = true
		return 1
	}
	if o.winBlurred {
		o.winBlurred = false
		o.blink = now
	}
	if o.blink.IsZero() || now.Before(o.blink) {
		o.blink = now
	}
	since := now.Sub(o.blink)
	if since >= otpCaretTimeout {
		return 1
	}
	phase := since % otpCaretPeriod
	cycle := now.Add(-phase)
	const frame = time.Second / 60
	switch {
	case phase < otpCaretPeriod/5:
		ggui.WakeAt(now.Add(frame))
		return 1 - float64(phase)/float64(otpCaretPeriod/5)
	case phase < otpCaretPeriod/2:
		ggui.WakeAt(cycle.Add(otpCaretPeriod / 2))
		return 0
	case phase < otpCaretPeriod*7/10:
		ggui.WakeAt(now.Add(frame))
		return float64(phase-otpCaretPeriod/2) / float64(otpCaretPeriod/5)
	default:
		ggui.WakeAt(cycle.Add(otpCaretPeriod))
		return 1
	}
}
func (o *InputOTPWidget) byteAt(index int) int {
	s := o.input.EditingState().Text
	at := 0
	for i := 0; i < index && at < len(s); i++ {
		_, n := utf8.DecodeRuneInString(s[at:])
		at += n
	}
	return at
}
func (o *InputOTPWidget) slotAt(p ggui.Point) int {
	best := 0
	dist := 1e30
	for _, cell := range o.cells {
		at := cell.rect
		at.Origin = at.Origin.Add(o.rect.Origin)
		delta := p.X - at.Center().X
		if delta < 0 {
			delta = -delta
		}
		if delta < dist {
			best, dist = cell.index, delta
		}
	}
	return best
}
func (o *InputOTPWidget) HandlePointer(e ggui.PointerEvent) bool {
	if e.Kind == ggui.PointerCancel {
		o.dragAnchor = 0
		return o.inter.Pointer(e, nil)
	}
	if o.disabled {
		return false
	}
	switch e.Kind {
	case ggui.PointerDown:
		if e.Button != ggui.MouseButtonLeft {
			return false
		}
		i := o.slotAt(e.Pos)
		o.dragAnchor = i
		o.input.Select(o.byteAt(i), o.byteAt(i+1))
		o.blink = ggui.Now()
	case ggui.PointerDrag:
		if o.inter.Pressed {
			i := o.slotAt(e.Pos)
			o.input.Select(o.byteAt(min(i, o.dragAnchor)), o.byteAt(max(i, o.dragAnchor)+1))
		}
	}
	return o.inter.Pointer(e, nil)
}
func (o *InputOTPWidget) HandleKey(e ggui.KeyEvent) {
	o.inter.Keyboard(e, nil)
	if o.rtl && e.Kind == ggui.KeyPress {
		if e.Key == ggui.KeyArrowLeft {
			e.Key = ggui.KeyArrowRight
		} else if e.Key == ggui.KeyArrowRight {
			e.Key = ggui.KeyArrowLeft
		}
	}
	o.input.HandleKey(e)
	if e.Kind == ggui.KeyFocus {
		state := o.input.EditingState()
		if state.Anchor == state.Caret && utf8.RuneCountInString(state.Text) >= o.maxLength {
			o.input.Select(o.byteAt(o.maxLength-1), o.byteAt(o.maxLength))
		}
	}
	if e.Kind != ggui.KeyBlur {
		o.blink = ggui.Now()
	}
}
func (o *InputOTPWidget) HandleTick() bool                 { return o.input.HandleTick() }
func (o *InputOTPWidget) ConsumesKey(e ggui.KeyEvent) bool { return o.input.ConsumesKey(e) }
func (o *InputOTPWidget) ClaimsChord(e ggui.KeyEvent) bool { return o.input.ClaimsChord(e) }
func (o *InputOTPWidget) CaptureTouchDrag() bool           { return !o.disabled }

// CaptureDrag implements ggui.DragCapturer: a selection dragged across the
// slots is not a drag source's around it.
func (o *InputOTPWidget) CaptureDrag() bool               { return !o.disabled }
func (o *InputOTPWidget) Act(a ggui.SemanticsAction) bool { return o.input.Act(a) }
func (o *InputOTPWidget) Adopt(prev any) {
	p, ok := prev.(*InputOTPWidget)
	if !ok {
		o.inter.Adopt(prev)
		return
	}
	o.inter.Adopt(&p.inter)
	o.input.Adopt(p.input)
	o.dragAnchor = p.dragAnchor
	o.blink, o.winBlurred = p.blink, p.winBlurred
	if p != o && p.caretLayer != 0 {
		o.caretLayer, p.caretLayer = p.caretLayer, 0
		o.caretAdopted = true
	}
}

// slotBorderSpec is a line of width and color around one InputOTP slot in
// rect, rounded by radius only on the left and right ends that are the
// outer ends of the slot's group.
type slotBorderSpec struct {
	rect          ggui.Rect
	radius, width float64
	color         color.Color
	left, right   bool
}

// Clip the two halves independently so internal slot corners remain square.
func otpSlotBorder(d *ggui.Canvas, b slotBorderSpec) {
	for i, rounded := range []bool{b.left, b.right} {
		half := ggui.Rct(ggui.Pt(b.rect.Origin.X+float64(i)*b.rect.Size.W/2, b.rect.Origin.Y-b.width), ggui.Sz(b.rect.Size.W/2, b.rect.Size.H+2*b.width))
		if i == 0 {
			half.Origin.X -= b.width
			half.Size.W += b.width
		} else {
			half.Size.W += b.width
		}
		d.Clip(half).StrokeRoundRect(b.rect, pick(rounded, b.radius, 0.), b.width, b.color)
	}
}

// BindName follows the accessible name on the same targets as Name.
func (o *InputOTPWidget) BindName(r ggui.Readable[string]) *InputOTPWidget {
	o.inter.BindName(r)
	o.input.BindName(r)
	return o
}

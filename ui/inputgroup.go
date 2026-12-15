package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// GroupInput is a bare input control accepted by InputGroup. Framed controls
// such as *TextFieldWidget do not implement GroupInput and are rejected at
// compile time. Construct one with BareTextInput or GroupTextInput.
type GroupInput interface {
	ggui.Widget
	groupInput()
}

// GroupTextInputWidget is a bare text input implementing GroupInput for use
// inside InputGroup. Build one with BareTextInput or GroupTextInput.
type GroupTextInputWidget struct {
	widgetseal.Impl
	input *widget.TextInputWidget
}

// BareTextInput creates a bare text input bound to value for use inside
// InputGroup. It panics immediately if value is nil or a typed nil.
func BareTextInput(value ggui.Binding[string]) *GroupTextInputWidget {
	property.Require(value, "BareTextInput")
	return &GroupTextInputWidget{input: widget.TextInput(value)}
}

// GroupTextInput wraps an existing bare *widget.TextInputWidget as a GroupInput.
// It panics immediately if input is nil.
func GroupTextInput(input *widget.TextInputWidget) *GroupTextInputWidget {
	property.Require(input, "GroupTextInput")
	return &GroupTextInputWidget{input: input}
}

func (*GroupTextInputWidget) groupInput() {}

// Input returns the underlying bare *widget.TextInputWidget.
func (w *GroupTextInputWidget) Input() *widget.TextInputWidget { return w.input }

// Placeholder sets the muted text shown while the value is empty.
func (w *GroupTextInputWidget) Placeholder(s string) *GroupTextInputWidget {
	w.input.Placeholder(s)
	return w
}

// Name sets the accessible name of the editor.
func (w *GroupTextInputWidget) Name(s string) *GroupTextInputWidget {
	w.input.Name(s)
	return w
}

// BindName follows r for the editor's accessible name.
func (w *GroupTextInputWidget) BindName(r ggui.Readable[string]) *GroupTextInputWidget {
	w.input.BindName(r)
	return w
}

// Key assigns an identity that survives rebuilding.
func (w *GroupTextInputWidget) Key(k any) *GroupTextInputWidget {
	w.input.Key(k)
	return w
}

// Disabled disables the editor while v is true.
func (w *GroupTextInputWidget) Disabled(v bool) *GroupTextInputWidget {
	w.input.Disabled(v)
	return w
}

// BindDisabled follows r for Disabled without a rebuild.
func (w *GroupTextInputWidget) BindDisabled(r ggui.Readable[bool]) *GroupTextInputWidget {
	w.input.BindDisabled(r)
	return w
}

// MinWidth sets the minimum width requested by the editor.
func (w *GroupTextInputWidget) MinWidth(px float64) *GroupTextInputWidget {
	w.input.MinWidth(px)
	return w
}

// Password masks every rune with a bullet.
func (w *GroupTextInputWidget) Password() *GroupTextInputWidget {
	w.input.Password()
	return w
}

// Multiline wraps the text and grows by the line.
func (w *GroupTextInputWidget) Multiline() *GroupTextInputWidget {
	w.input.Multiline()
	return w
}

// Lines sets the minimum number of visible lines for a multiline input.
func (w *GroupTextInputWidget) Lines(n int) *GroupTextInputWidget {
	w.input.Lines(n)
	return w
}

// OnSubmit fires with the value when submitted.
func (w *GroupTextInputWidget) OnSubmit(fn func(string)) *GroupTextInputWidget {
	w.input.OnSubmit(fn)
	return w
}

// OnChange fires with the value after every edit.
func (w *GroupTextInputWidget) OnChange(fn func(string)) *GroupTextInputWidget {
	w.input.OnChange(fn)
	return w
}

// OnCommit fires with the value when committed.
func (w *GroupTextInputWidget) OnCommit(fn func(string)) *GroupTextInputWidget {
	w.input.OnCommit(fn)
	return w
}

// OnBlur fires with the value when focus leaves.
func (w *GroupTextInputWidget) OnBlur(fn func(string)) *GroupTextInputWidget {
	w.input.OnBlur(fn)
	return w
}

// OnKey handles non-composing key presses before the editor.
func (w *GroupTextInputWidget) OnKey(fn func(ggui.KeyEvent) bool) *GroupTextInputWidget {
	w.input.OnKey(fn)
	return w
}

func (w *GroupTextInputWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return w.input.Layout(c, env)
}
func (w *GroupTextInputWidget) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(w.input, r) }
func (w *GroupTextInputWidget) Baseline() (float64, bool)           { return w.input.Baseline() }
func (w *GroupTextInputWidget) SetName(s string)                    { w.input.SetName(s) }
func (w *GroupTextInputWidget) HasName() bool                       { return w.input.HasName() }
func (w *GroupTextInputWidget) Semantics() (ggui.Role, string)      { return w.input.Semantics() }
func (w *GroupTextInputWidget) Focused() bool                       { return w.input.Focused() }
func (w *GroupTextInputWidget) IsDisabled() bool                    { return w.input.IsDisabled() }
func (w *GroupTextInputWidget) HitID() any                          { return w.input.HitID() }
func (w *GroupTextInputWidget) setKey(k any)                        { w.input.Key(k) }
func (w *GroupTextInputWidget) HandlePointer(ev ggui.PointerEvent) bool {
	return w.input.HandlePointer(ev)
}
func (w *GroupTextInputWidget) HandleKey(ev ggui.KeyEvent)       { w.input.HandleKey(ev) }
func (w *GroupTextInputWidget) Describe() ggui.SemanticsNode     { return w.input.Describe() }
func (w *GroupTextInputWidget) Act(a ggui.SemanticsAction) bool  { return w.input.Act(a) }
func (w *GroupTextInputWidget) ConsumesKey(e ggui.KeyEvent) bool { return w.input.ConsumesKey(e) }

// InputGroupWidget draws one field chrome around a bare GroupInput and the
// small widgets that flank it: a prefix such as "https://", a unit such as
// "kg", a clear button, a search icon. Build one with InputGroup.
//
// The group owns the border, the fill, the padding and the focus ring, so it
// accepts only bare GroupInput controls (such as BareTextInput or
// GroupTextInput) rather than framed controls like ui.TextField. Addon buttons
// receive their default ghost/extra-small styling through Env without mutating
// child widgets in place.
type InputGroupWidget struct {
	widgetseal.Impl
	props             property.Owner
	nameChild         bool
	keyChild          bool // the editor's identity is the group's; see Layout
	inter             ggui.Interactive
	input             GroupInput
	leading, trailing ggui.Widget
	top, bottom       ggui.Widget
	multiline         bool
	row               *widget.RowWidget
	theme             *theme.Theme
	addonEnv          ggui.Env  // what the addons are laid out under
	rowRect           ggui.Rect // the editor's row, from the group's origin
	topRect, botRect  ggui.Rect
	motion            time.Duration
	sides             JoinedSides // the sides a ButtonGroup joins it on
	effectiveDisabled bool
	invalidProp       property.Value[bool]
	invalid           bool
	focused           func() bool
}

// InputGroup wraps a bare GroupInput in a shared field chrome.
//
//	ui.InputGroup(ui.BareTextInput(site).Placeholder("example.com")).
//		Leading(widget.Text("https://")).
//		Trailing(ui.Button("Go", visit))
func InputGroup(input GroupInput) *InputGroupWidget {
	property.Require(input, "InputGroup")
	g := &InputGroupWidget{input: input}
	g.inter.Role = ggui.RoleTextField
	if f, ok := input.(interface{ Focused() bool }); ok {
		g.focused = f.Focused
	}
	g.inter.AutoKey()
	return g
}

func rejectTypedNilWidget(w ggui.Widget, name string) {
	if w != nil {
		property.Require(w, name)
	}
}

// Leading places a widget before the editor. Pass untyped nil to clear; panics on a typed-nil widget.
func (g *InputGroupWidget) Leading(w ggui.Widget) *InputGroupWidget {
	rejectTypedNilWidget(w, "InputGroup.Leading")
	g.leading, g.row = w, nil
	g.props.Changed()
	return g
}

// Trailing places a widget after the editor. Pass untyped nil to clear; panics on a typed-nil widget.
func (g *InputGroupWidget) Trailing(w ggui.Widget) *InputGroupWidget {
	rejectTypedNilWidget(w, "InputGroup.Trailing")
	g.trailing, g.row = w, nil
	g.props.Changed()
	return g
}

// Top places a widget on a row of its own above the editor, starting at
// the group's leading edge: shadcn's block-start addon. Pass untyped nil to
// clear; panics on a typed-nil widget.
func (g *InputGroupWidget) Top(w ggui.Widget) *InputGroupWidget {
	rejectTypedNilWidget(w, "InputGroup.Top")
	g.top = w
	g.props.Changed()
	return g
}

// Bottom places a widget on a row of its own below the editor, starting at
// the group's leading edge: shadcn's block-end addon, where a composer
// keeps its actions. Pass untyped nil to clear; panics on a typed-nil widget.
func (g *InputGroupWidget) Bottom(w ggui.Widget) *InputGroupWidget {
	rejectTypedNilWidget(w, "InputGroup.Bottom")
	g.bottom = w
	g.props.Changed()
	return g
}

// Multiline makes the group a text area: the editor inside wraps and grows
// by the line, and the group is padded as shadcn's textarea is.
func (g *InputGroupWidget) Multiline() *InputGroupWidget {
	defer property.Watch(&g.props, &g.multiline)()
	g.multiline = true
	switch m := g.input.(type) {
	case *GroupTextInputWidget:
		m.input.Multiline()
	case interface {
		Multiline() *widget.TextInputWidget
	}:
		m.Multiline()
	}
	return g
}

// Invalid marks the group as failing validation: a Destructive border and ring.
// A group inside a Field holding an error is invalid without it.
func (g *InputGroupWidget) Invalid(v bool) *InputGroupWidget {
	property.Set(&g.props, &g.invalidProp, v)
	return g
}

// BindInvalid follows r for Invalid without a rebuild.
func (g *InputGroupWidget) BindInvalid(r ggui.Readable[bool]) *InputGroupWidget {
	property.Bind(&g.props, &g.invalidProp, r, "BindInvalid")
	return g
}

// Name names the group, and the editor inside it when that has no name.
func (g *InputGroupWidget) Name(s string) *InputGroupWidget {
	g.inter.SetName(s)
	if n, ok := g.input.(Named); ok {
		if g.nameChild || !n.HasName() {
			g.nameChild = true
			n.SetName(s)
		}
	}
	return g
}

// SetName is Name, for Field.
func (g *InputGroupWidget) SetName(s string) { g.Name(s) }

// HasName reports an explicit name on the group or its editor.
func (g *InputGroupWidget) HasName() bool {
	if n, ok := g.input.(Named); ok && n.HasName() {
		return true
	}
	return g.inter.HasName()
}

// HitID implements ggui.Identified.
func (g *InputGroupWidget) HitID() any { return g.inter.HitID() }

// Adopt implements ggui.Adopter.
func (g *InputGroupWidget) Adopt(prev any) {
	if p, ok := prev.(*InputGroupWidget); ok {
		g.inter.Adopt(&p.inter)
		return
	}
	g.inter.Adopt(prev)
}

// Semantics reports the editor's resolved name, including its placeholder.
func (g *InputGroupWidget) Semantics() (ggui.Role, string) {
	if s, ok := g.input.(ggui.Semantic); ok {
		return s.Semantics()
	}
	return g.inter.Semantics()
}

// Describe implements ggui.Describer.
func (g *InputGroupWidget) Describe() ggui.SemanticsNode {
	role, name := g.Semantics()
	return ggui.SemanticsNode{
		Role:     role,
		Name:     name,
		Disabled: g.effectiveDisabled || g.inter.IsInert(),
		Actions:  ggui.ActionPress | ggui.ActionFocus,
	}
}

// Disabled greys the group out and disables its editor. Addon controls remain
// independent. The editor's own Disabled and BindDisabled settings are preserved.
func (g *InputGroupWidget) Disabled(v bool) *InputGroupWidget { g.inter.SetInert(v); return g }

// BindDisabled follows r for Disabled without a rebuild.
func (g *InputGroupWidget) BindDisabled(r ggui.Readable[bool]) *InputGroupWidget {
	g.inter.BindInert(r)
	return g
}

// hasFocus reports whether the editor inside has the keyboard.
func (g *InputGroupWidget) hasFocus() bool { return g.focused != nil && g.focused() }

// Layout implements ggui.Widget.
func (g *InputGroupWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer g.props.Layout().EndLayout()
	if g.nameChild {
		if n, ok := g.input.(Named); ok {
			n.SetName(g.inter.SemanticName())
		}
	}
	// The editor takes the group's input, so it is the editor's identity
	// that keeps focus across a rebuild: one without its own takes the
	// group's.
	if in, ok := g.input.(keyed); ok {
		if id := g.HitID(); id != nil && (g.keyChild || in.HitID() == nil) {
			in.setKey(childKey{id, nil})
			g.keyChild = true
		}
	}

	g.inter.Sync()
	inherited := env.Inert()
	g.effectiveDisabled = g.inter.IsInert() || inherited
	g.theme = themeOf(env)
	t := g.theme
	g.motion = env.Motion(t.MotionFast)
	g.sides, env = takeJoinedSides(env)
	fieldInv, _ := env.Get(fieldInvalid)
	g.invalid = g.invalidProp.Get() || fieldInv
	if g.row == nil {
		parts := make([]ggui.Widget, 0, 3)
		if g.leading != nil {
			parts = append(parts, groupAddon{group: g, child: g.leading})
		}
		parts = append(parts, widget.Expanded(groupInput{group: g}))
		if g.trailing != nil {
			parts = append(parts, groupAddon{group: g, child: g.trailing})
		}
		g.row = widget.Row(parts...)
	}
	g.styleAddons(t, env)
	// A side with an addon is padded by the theme's Space, or by half of
	// it when the addon is a button, which brings its own padding; a side
	// without one keeps a field's. The editor sits three quarters of a
	// Space from an addon. These are shadcn's pl-2, its button offset and
	// pl-1.5.
	pad := g.padding(t, env)
	g.row.Gap(t.Space * .75)
	size := g.layoutRows(c, env, pad)

	if editor, ok := g.input.(interface{ IsDisabled() bool }); ok {
		g.effectiveDisabled = g.effectiveDisabled || editor.IsDisabled()
	}
	return size
}

// styleAddons builds the Env that addons are laid out under, supplying default
// button styling via Env tokens instead of mutating child buttons in place.
func (g *InputGroupWidget) styleAddons(t *theme.Theme, env ggui.Env) {
	// Addons are muted, medium text; a disabled group dims them.
	muted := t.MutedFg
	if g.effectiveDisabled {
		muted = t.Disabled(muted)
	}
	// shadcn's rounded-[calc(var(--radius)-3px)], ghost, extra small defaults
	// delivered through Env without mutating child ButtonWidgets.
	g.addonEnv = env.
		WithText(ggui.TextStyle{Color: muted, Weight: t.Label.Weight}).
		With(buttonDefaultsKey, buttonDefaults{
			variant:   ButtonGhost,
			size:      ButtonExtraSmall,
			iconSize:  ButtonIconExtraSmall,
			radius:    max(t.Radius-3, 0),
			hasRadius: true,
		})
}

// groupPadding is the room an InputGroup keeps around its editor's row and
// its rows of addons.
type groupPadding struct {
	left, right, top, bottom float64
	gapTop, gapBottom        float64
	band, block              float64
}

// addonPad is the padding on a side of an InputGroup that holds addon w,
// or none when w is nil.
func addonPad(t *theme.Theme, w ggui.Widget) float64 {
	switch w.(type) {
	case nil:
		return t.FieldPad.Left
	case *ButtonWidget:
		return t.Space / 2
	}
	return t.Space
}

// padding is the room around the editor's row and the rows of addons, and
// the band the editor's row is at least as tall as.
func (g *InputGroupWidget) padding(t *theme.Theme, env ggui.Env) groupPadding {
	p := groupPadding{left: addonPad(t, g.leading), right: addonPad(t, g.trailing), block: t.FieldPad.Left}
	if env.Direction() == ggui.DirRTL {
		p.left, p.right = p.right, p.left
	}
	// A single line is as tall as a text field, its row centered; a text
	// area and a group with rows of addons take a Space above and below.
	tall := g.multiline || g.top != nil || g.bottom != nil
	padY := pick(tall, t.Space, t.Space/2)
	p.band = pick(tall, 0, 20+t.FieldPad.Top+t.FieldPad.Bottom-2*padY)
	// A row of addons keeps three quarters of a Space on the editor's
	// side, shadcn's py-1.5, and a text area its own Space of padding
	// towards the row besides: the textarea's py-2.
	addonGap := t.Space * .75
	p.top, p.bottom, p.gapTop, p.gapBottom = padY, padY, addonGap+t.Space, addonGap+t.Space
	if !tall || g.multiline {
		return p
	}
	p.band = 20 // the line a field's height is made around
	// A single line stays a field's height, and its text moves away
	// from a row of addons within it: shadcn's pt-3 on the input over
	// a block-end addon and pb-3 under a block-start one, for the
	// half Space it has otherwise.
	slack := t.FieldPad.Top + t.FieldPad.Bottom
	pt, pb := pick(g.bottom != nil, t.Space*1.5, t.Space/2), pick(g.top != nil, t.Space*1.5, t.Space/2)
	above := (slack + pt - pb) / 2
	below := slack - above
	p.top, p.bottom, p.gapTop, p.gapBottom = above, below, addonGap+above, addonGap+below
	if g.top != nil {
		p.top = t.Space
	}
	if g.bottom != nil {
		p.bottom = t.Space
	}
	return p
}

// layoutRows lays out the editor's row and the rows of addons inside pad,
// keeps where each goes, and returns the group's size.
func (g *InputGroupWidget) layoutRows(c ggui.Constraints, env ggui.Env, pad groupPadding) ggui.Size {
	width := max(c.MaxW-pad.left-pad.right, 0)
	row := g.row.Layout(ggui.Constraints{MinW: clamp(c.MinW-pad.left-pad.right, 0, width), MaxW: width, MaxH: max(c.MaxH-pad.top-pad.bottom, 0)}, env)
	block := ggui.Loose(ggui.Sz(max(c.MaxW-2*pad.block, 0), c.MaxH))
	var top, bottom ggui.Size
	want := ggui.Sz(pad.left+row.W+pad.right, pad.top+pad.bottom+max(row.H, pad.band))
	if g.top != nil {
		top = ggui.MeasureWidget(g.top, block, g.addonEnv)
		want.W, want.H = max(want.W, top.W+2*pad.block), want.H+top.H+pad.gapTop
	}
	if g.bottom != nil {
		bottom = ggui.MeasureWidget(g.bottom, block, g.addonEnv)
		want.W, want.H = max(want.W, bottom.W+2*pad.block), want.H+bottom.H+pad.gapBottom
	}
	size := c.Constrain(want)
	// The rows of addons keep their heights at the two ends, and the
	// editor's row is centered in what is left between them.
	y, rest := pad.top, size.H-pad.top-pad.bottom
	rtl := env.Direction() == ggui.DirRTL
	if g.top != nil {
		g.topRect = ggui.Rct(ggui.Pt(pick(rtl, size.W-pad.block-top.W, pad.block), y), top)
		y, rest = y+top.H+pad.gapTop, rest-top.H-pad.gapTop
	}
	if g.bottom != nil {
		g.botRect = ggui.Rct(ggui.Pt(pick(rtl, size.W-pad.block-bottom.W, pad.block), size.H-pad.bottom-bottom.H), bottom)
		rest -= bottom.H + pad.gapBottom
	}
	g.rowRect = ggui.Rct(ggui.Pt(pad.left, y+max(rest-row.H, 0)/2), row)
	return size
}

// Paint implements ggui.Widget.
func (g *InputGroupWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(g.theme)
	// The chrome takes the click first so that the padding around the
	// editor focuses it, and the addons, painted after, sit on top.
	if h, ok := g.input.(ggui.Control); ok {
		if g.effectiveDisabled {
			dst.Describe(r, h)
		} else {
			g.inter.Hit(dst, r, h, ggui.CursorShapeText)
		}
	} else {
		dst.Describe(r, g)
	}
	fieldSurface(dst, g.inter.Anchor(r), r, fieldLook{theme: t, focused: g.hasFocus(), invalid: g.invalid, inert: g.effectiveDisabled, motion: g.motion, sides: g.sides.within(dst)})
	place := func(at ggui.Rect) ggui.Rect { at.Origin = at.Origin.Add(r.Origin); return at }
	if g.top != nil {
		dst.Paint(g.top, place(g.topRect))
	}
	dst.Paint(g.row, place(g.rowRect))
	if g.bottom != nil {
		dst.Paint(g.bottom, place(g.botRect))
	}
}

// groupInput applies inherited disabling only to the editor, not its addons.
type groupInput struct {
	widgetseal.Impl
	group *InputGroupWidget
}

func (w groupInput) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	return ggui.MeasureWidget(w.group.input, c, env.With(ggui.InputDisabledKey, w.group.effectiveDisabled))
}
func (w groupInput) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(w.group.input, r) }

// groupAddon lays an addon beside the editor out under the group's addon
// text style and button defaults.
type groupAddon struct {
	widgetseal.Impl
	group *InputGroupWidget
	child ggui.Widget
}

func (w groupAddon) Layout(c ggui.Constraints, _ ggui.Env) ggui.Size {
	return ggui.MeasureWidget(w.child, c, w.group.addonEnv)
}
func (w groupAddon) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(w.child, r) }

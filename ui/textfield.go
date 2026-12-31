package ui

import (
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// TextFieldWidget is a widget.TextInput in a themed box: Field background, a
// border that turns Accent while focused, the theme's padding and radius.
// Build one with TextField.
type TextFieldWidget struct {
	widgetseal.Impl
	props       property.Owner
	multiline   bool
	lines       int              // the fewest lines Lines asked for, or 0 for a textarea's least height
	inter       ggui.Interactive // only disabled is used; the editor tracks its own focus
	input       *widget.TextInputWidget
	line        *fieldLine // the editor in the box
	box         *widget.BoxWidget
	theme       *theme.Theme
	plain       bool
	ghost       bool
	invalidProp property.Value[bool]
	invalid     bool
	motion      time.Duration // MotionFast, or zero under reduced motion
	sides       JoinedSides   // the sides a ButtonGroup joins it on
}

// TextAreaWidget is a multiline TextFieldWidget. Build one with TextArea.
type TextAreaWidget = TextFieldWidget

// TextField creates a text field bound to value. Panics if value is nil.
func TextField(value ggui.Binding[string]) *TextFieldWidget {
	property.Require(value, "TextField")
	f := &TextFieldWidget{input: widget.TextInput(value)}
	f.line = &fieldLine{input: f.input}
	f.box = widget.Box(f.line)
	return f
}

// fieldLine holds a TextField's editor in the field's box. A one-line editor
// is as tall as its glyphs, less than the line the field keeps for it, and
// is centered in what the field has, as a Select's label is.
type fieldLine struct {
	widgetseal.Impl
	input *widget.TextInputWidget
	least float64 // the height to center the editor in, or 0 to leave it at the top
	size  ggui.Size
	top   float64 // the editor's offset
}

func (l *fieldLine) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	l.size = ggui.MeasureWidget(l.input, c, env)
	h := min(max(l.size.H, l.least), c.MaxH)
	l.top = max(h-l.size.H, 0) / 2
	return ggui.Sz(l.size.W, h)
}

func (l *fieldLine) Baseline() (float64, bool) {
	b, ok := l.input.Baseline()
	return l.top + b, ok
}

func (l *fieldLine) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(l.input, ggui.Rct(r.Origin.Add(ggui.Pt(0, l.top)), ggui.Sz(r.Size.W, min(l.size.H, r.Size.H))))
}

// TextArea creates a multiline text field bound to value. Panics if value is nil.
func TextArea(value ggui.Binding[string]) *TextAreaWidget {
	property.Require(value, "TextArea")
	return TextField(value).Multiline()
}

// Invalid marks the field as failing validation: a Destructive border and ring.
// A field inside a Field holding an error is invalid without it.
func (f *TextFieldWidget) Invalid(v bool) *TextFieldWidget {
	property.Set(&f.props, &f.invalidProp, v)
	return f
}

// BindInvalid follows r for Invalid without a rebuild.
func (f *TextFieldWidget) BindInvalid(r ggui.Readable[bool]) *TextFieldWidget {
	property.Bind(&f.props, &f.invalidProp, r, "BindInvalid")
	return f
}

// Disabled greys the field out and ignores input while v is true.
func (f *TextFieldWidget) Disabled(v bool) *TextFieldWidget {
	f.inter.SetInert(v)
	return f
}

// BindDisabled follows r for Disabled without a rebuild.
func (f *TextFieldWidget) BindDisabled(r ggui.Readable[bool]) *TextFieldWidget {
	f.inter.BindInert(r)
	return f
}

// Placeholder sets the muted text shown while the value is empty.
func (f *TextFieldWidget) Placeholder(s string) *TextFieldWidget { f.input.Placeholder(s); return f }

// BindPlaceholder follows r for Placeholder without a rebuild.
func (f *TextFieldWidget) BindPlaceholder(r ggui.Readable[string]) *TextFieldWidget {
	f.input.BindPlaceholder(r)
	return f
}

// Name names the field for Probe.Find and the inspector; the placeholder
// serves until one is set.
func (f *TextFieldWidget) Name(s string) *TextFieldWidget { f.input.Name(s); return f }

// BindName binds the field's name to r; see ggui.Interactive.BindName.
func (f *TextFieldWidget) BindName(r ggui.Readable[string]) *TextFieldWidget {
	f.input.BindName(r)
	return f
}

// SetName is Name, for Field.
func (f *TextFieldWidget) SetName(s string) { f.input.Name(s) }

// HasName reports whether the editor has an explicit name.
func (f *TextFieldWidget) HasName() bool { return f.input.HasName() }

// Semantics reports the same name and role as the editor.
func (f *TextFieldWidget) Semantics() (ggui.Role, string) { return f.input.Semantics() }

// Password masks every rune with a bullet.
func (f *TextFieldWidget) Password() *TextFieldWidget { f.input.Password(); return f }

// MinWidth sets the width the field asks for when its parent leaves the
// width to it.
func (f *TextFieldWidget) MinWidth(w float64) *TextFieldWidget { f.input.MinWidth(w); return f }

// Multiline wraps the text and grows the field by the line; Enter breaks
// the line and ⌘/Ctrl+Enter submits. The field is no shorter than a
// textarea, eight of the theme's Space, until Lines says how many lines it
// is at least.
func (f *TextFieldWidget) Multiline() *TextFieldWidget {
	defer property.Watch(&f.props, &f.multiline)()
	f.multiline = true
	if f.lines == 0 {
		f.input.Lines(1)
	}
	return f
}

// NoWrap makes the field Multiline with lines that do not wrap.
func (f *TextFieldWidget) NoWrap() *TextFieldWidget { f.Multiline(); f.input.NoWrap(); return f }

// Lines sets the fewest lines a Multiline field is tall, and makes the
// field Multiline. The field is then as tall as those lines and its padding,
// where Multiline alone keeps a textarea's least height: Lines(1) is one
// line that grows as the text wraps, as a chat's composer is.
func (f *TextFieldWidget) Lines(n int) *TextFieldWidget {
	defer property.Watch(&f.props, &f.multiline)()
	defer property.Watch(&f.props, &f.lines)()
	f.multiline, f.lines = true, max(n, 1)
	f.input.Lines(f.lines)
	return f
}

// OnKey handles non-composing key presses before the editor; return true to consume.
func (f *TextFieldWidget) OnKey(fn func(ggui.KeyEvent) bool) *TextFieldWidget {
	f.input.OnKey(fn)
	return f
}

// ClaimKeys keeps the keys fn reports with the field while it has the
// focus, ahead of Tab moving the focus and shortcuts; see
// widget.TextInputWidget.ClaimKeys.
func (f *TextFieldWidget) ClaimKeys(fn func(ggui.KeyEvent) bool) *TextFieldWidget {
	f.input.ClaimKeys(fn)
	return f
}

// OnPasteImage takes a paste of an image; see widget.TextInputWidget.OnPasteImage.
func (f *TextFieldWidget) OnPasteImage(fn func(png []byte) bool) *TextFieldWidget {
	f.input.OnPasteImage(fn)
	return f
}

// OnSubmit fires with the value when Enter is pressed, or ⌘/Ctrl+Enter
// when Multiline.
func (f *TextFieldWidget) OnSubmit(fn func(string)) *TextFieldWidget { f.input.OnSubmit(fn); return f }

// OnChange fires with the value after every edit.
func (f *TextFieldWidget) OnChange(fn func(string)) *TextFieldWidget { f.input.OnChange(fn); return f }

// OnCommit fires with the value when the field loses focus or submits.
func (f *TextFieldWidget) OnCommit(fn func(string)) *TextFieldWidget { f.input.OnCommit(fn); return f }

// OnBlur fires with the value when the field loses focus, without firing on Enter submit.
func (f *TextFieldWidget) OnBlur(fn func(string)) *TextFieldWidget { f.input.OnBlur(fn); return f }

// Ghost omits the field's background fill, border and focus halo so an inline
// editor blends cleanly into a surrounding card or composer.
func (f *TextFieldWidget) Ghost() *TextFieldWidget {
	defer property.Watch(&f.props, &f.ghost)()
	f.ghost = true
	return f
}

// OnDescribe amends the node the field describes; see
// widget.TextInputWidget.OnDescribe.
func (f *TextFieldWidget) OnDescribe(fn func(*ggui.SemanticsNode)) *TextFieldWidget {
	f.input.OnDescribe(fn)
	return f
}

// OnAction gives fn the first say on an assistive technology's action; see
// widget.TextInputWidget.OnAction.
func (f *TextFieldWidget) OnAction(fn func(ggui.SemanticsAction) bool) *TextFieldWidget {
	f.input.OnAction(fn)
	return f
}

// Key gives the editor an identity, so a rebuilt field that also moved
// keeps its caret and focus. The editor registers the field's regions, so
// its identity is the one that counts, not Interactive's.
func (f *TextFieldWidget) Key(k any) *TextFieldWidget { f.input.Key(k); return f }

// HitID implements ggui.Identified.
func (f *TextFieldWidget) HitID() any { return f.input.HitID() }

// Filter installs a prefix-preserving function every edit passes through;
// see widget.TextInputWidget.Filter.
func (f *TextFieldWidget) Filter(fn func(string) string) *TextFieldWidget {
	f.input.Filter(fn)
	return f
}

// Style merges ts onto the editor's text style.
func (f *TextFieldWidget) Style(ts ggui.TextStyle) *TextFieldWidget { f.input.Style(ts); return f }

// Atoms makes stretches of the text atoms, each shown and edited as one
// thing, as a mention or a picture is; see widget.TextInputWidget.Atoms.
func (f *TextFieldWidget) Atoms(fn func(text string) []widget.TextAtom) *TextFieldWidget {
	f.input.Atoms(fn)
	return f
}

// Colors colours stretches of the text; see widget.TextInputWidget.Colors.
func (f *TextFieldWidget) Colors(fn func(text string) []widget.TextColor) *TextFieldWidget {
	f.input.Colors(fn)
	return f
}

// Input returns the editor inside, for Focused and the editor's own setters.
func (f *TextFieldWidget) Input() *widget.TextInputWidget { return f.input }

// CaretRect returns the caret's visible rectangle from the last Paint, in
// window coordinates, and whether the caret was visible (not clipped or
// scrolled out of view).
func (f *TextFieldWidget) CaretRect() (ggui.Rect, bool) { return f.input.CaretRect() }

// Layout implements Widget.
func (f *TextFieldWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer f.props.Layout().EndLayout()
	f.inter.Sync()
	f.theme = themeOf(env)
	t := f.theme
	f.motion = env.Motion(t.MotionFast)
	f.sides, env = takeJoinedSides(env)
	fieldInv, _ := env.Get(fieldInvalid)
	f.invalid = f.invalidProp.Get() || fieldInv
	f.line.least = 0
	if f.plain {
		// A bare editor is padded by a field's side padding above and
		// below, and by the theme's Space left and right.
		f.box.Fill(nil).Padding(ggui.Insets(t.FieldPad.Left, t.Space)).Radius(t.Radius).Border(0, nil)
		return f.box.Layout(c, env.With(ggui.InputDisabledKey, f.inter.IsInert()))
	}
	pad := t.FieldPad
	if f.multiline {
		pad = ggui.Insets(t.Space, t.FieldPad.Left)
	}
	// Only the shape is set here: the colors follow the field's state in
	// Paint, where fieldChromeJoined eases them.
	fieldBoxShape(f.box, t, pad)
	if f.ghost {
		f.box.Fill(nil).Border(0, nil)
	}
	// A line of text and the padding, or shadcn's four-line minimum of a
	// textarea: eight of the theme's Space. A field told its Lines is as
	// tall as they are, which the editor sees to.
	switch {
	case !f.multiline:
		c.MinH = min(c.MaxH, max(c.MinH, 20+t.FieldPad.Top+t.FieldPad.Bottom))
		f.line.least = max(c.MinH-pad.Vertical(), 0)
	case f.lines == 0:
		c.MinH = min(c.MaxH, max(c.MinH, t.Space*8))
	}
	return f.box.Layout(c, env.With(ggui.InputDisabledKey, f.inter.IsInert()))
}

// Baseline implements ggui.Baseliner: the editor's, inside the padding.
func (f *TextFieldWidget) Baseline() (float64, bool) { return f.box.Baseline() }

// Paint implements Widget.
func (f *TextFieldWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	// The whole box, padding included, focuses and clicks into the editor.
	inert := f.input.IsDisabled()
	if inert {
		dst.Describe(r, f.input)
	} else {
		f.inter.Hit(dst, r, f.input, ggui.CursorShapeText)
	}
	if f.ghost {
		f.box.Fill(nil).Outline(0, nil)
	} else if !f.plain {
		at := ggui.Anchor{Rect: r, ID: f.input.HitID()}
		fieldChromeJoined(dst, at, f.box, r, fieldLook{theme: themeOrDefault(f.theme), focused: f.input.Focused(), invalid: f.invalid, inert: inert, motion: f.motion, sides: f.sides.within(dst)})
	}
	dst.Paint(f.box, r)
}

// DividerWidget is a one-pixel line in the theme's Border color. Build one

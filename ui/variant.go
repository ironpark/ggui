package ui

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

// Variant is a named look for a kind of control, worked out from the theme
// at layout: ButtonOutline is the look of an outline button, ButtonSmall
// the size of a small one. The built-in variants are package variables;
// NewVariant makes more, and Restyle changes one for every control under a
// theme, which is what editing a variant of a shadcn/ui component does.
type Variant[S any] struct {
	builtin bool
	name    string
	key     ggui.EnvKey[func(*theme.Theme) S]
	base    func(*theme.Theme) S
	baseVal func(theme.Theme) S
}

// NewVariant makes a variant called name whose look under a theme is
// style's:
//
//	var ButtonBrand = ui.NewVariant("brand", func(t *theme.Theme) ui.ButtonStyle {
//		s := ui.ButtonPrimary.Base(t)
//		s.Fill, s.Hover = brand, t.Hovered(brand)
//		return s
//	})
//	ui.Button("Upgrade", upgrade).Variant(ButtonBrand)
func NewVariant[S any](name string, style func(*theme.Theme) S) *Variant[S] {
	return &Variant[S]{
		name: name,
		key: ggui.NewEnvKeyFunc("ui variant "+name, func(a, b func(*theme.Theme) S) bool {
			return a == nil && b == nil
		}),
		base: style,
	}
}

// Style is v's look under t: the one Restyle gave it there, or its own.
func (v *Variant[S]) Style(t *theme.Theme) S {
	if style, ok := t.Get(v.key); ok && style != nil {
		return style(t)
	}
	return v.base(t)
}

// Base is v's own look under t, whatever Restyle did, for a restyle that
// changes the original rather than starting over.
func (v *Variant[S]) Base(t *theme.Theme) S { return v.base(t) }

// Restyle returns t with v drawn by style instead, for every control using
// v under the theme:
//
//	t = ui.ButtonPrimary.Restyle(t, func(t *theme.Theme) ui.ButtonStyle {
//		s := ui.ButtonPrimary.Base(t)
//		s.Shadow = false
//		return s
//	})
func (v *Variant[S]) Restyle(t *theme.Theme, style func(*theme.Theme) S) *theme.Theme {
	return t.Set(v.key, style)
}

// Patch returns t with v adjusted in place from its current look under t
// (preserving any earlier Restyle or Patch on t, and evaluating lazily against
// the effective theme so later color overrides still take effect). S is copied
// shallowly before patch runs.
//
//	t = ui.ButtonPrimary.Patch(t, func(th *theme.Theme, s *ui.ButtonStyle) {
//		s.Shadow = false
//	})
func (v *Variant[S]) Patch(t *theme.Theme, patch func(*theme.Theme, *S)) *theme.Theme {
	if patch == nil {
		return t
	}
	prev, ok := t.Get(v.key)
	if !ok || prev == nil {
		prev = v.base
	}
	return t.Set(v.key, func(th *theme.Theme) S {
		s := prev(th)
		patch(th, &s)
		return s
	})
}

// String returns the variant's name.
func (v *Variant[S]) String() string { return v.name }

// Built-in styles take theme.Theme by value so resolving them never escapes
// the caller's stack copy to the heap. User variants and Restyle/Patch
// callbacks still receive an isolated *theme.Theme copy.
func builtinVariant[S any](name string, style func(theme.Theme) S) *Variant[S] {
	v := NewVariant(name, func(t *theme.Theme) S { return style(*t) })
	v.builtin = true
	v.baseVal = style
	return v
}

func (v *Variant[S]) controlStyle(t *theme.Theme) S {
	if style, ok := t.Get(v.key); ok && style != nil {
		private := *t
		return style(&private)
	}
	if v.baseVal != nil {
		return v.baseVal(*t)
	}
	private := *t
	return v.base(&private)
}

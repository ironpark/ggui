package theme

import (
	"sync"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// key holds the applied theme by an unexported internal pointer. Themes
// compare by what they hold, so applying an equal theme again gives back the
// Env it gave before, caches under it included.
var key = ggui.NewEnvKeyFunc("ui theme", sameTheme)

// TitleKey, HeadingKey, LabelKey, CaptionKey and MonoKey hold the theme's
// named text styles for layout-time resolution, as TextWidget.StyleKey
// takes them.
var (
	TitleKey   = ggui.NewEnvKey[ggui.TextStyle]("ui title")
	HeadingKey = ggui.NewEnvKey[ggui.TextStyle]("ui heading")
	LabelKey   = ggui.NewEnvKey[ggui.TextStyle]("ui label")
	CaptionKey = ggui.NewEnvKey[ggui.TextStyle]("ui caption")
	MonoKey    = ggui.NewEnvKey[ggui.TextStyle]("ui mono")
)

// From returns a fresh copy of the theme inherited by env, or the default
// light theme, safe for the caller to customize. Use Of when reading tokens
// without needing a heap-allocated copy.
func From(env ggui.Env) *Theme { return ofPtr(env).Clone() }

// Of returns an immutable value copy of the theme inherited by env, or the
// default light theme. Because it returns Theme by value, callers cannot
// mutate the shared theme stored in env or the default singleton.
func Of(env ggui.Env) Theme { return *ofPtr(env) }

// InternalOf borrows the immutable theme for built-in controls only.
func InternalOf(env ggui.Env, token widgetseal.Token) *Theme {
	token.CheckBorrow()
	return ofPtr(env)
}

// InternalDefault borrows the immutable default for controls painted before layout.
func InternalDefault(token widgetseal.Token) *Theme {
	token.CheckBorrow()
	return defaultTheme()
}

// InternalMenu borrows the immutable menu theme without applying it to an Env.
func (t *Theme) InternalMenu(token widgetseal.Token) *Theme {
	token.CheckBorrow()

	if t == nil {
		return defaultTheme()
	}
	if t.menu != nil {
		return t.menu
	}
	return t
}

// ofPtr returns the internal resolved *Theme stored in env, or defaultTheme.
// Only sealed helpers may share it with built-in controls.
func ofPtr(env ggui.Env) *Theme {
	if t, ok := env.Get(key); ok {
		return t
	}
	return defaultTheme()
}

// scratch holds themes Apply copied for an Env that already had them.
var scratch = sync.Pool{New: func() any { return new(Theme) }}

// defaultTheme is Default made once, for an Env no theme was applied to.
var defaultTheme = sync.OnceValue(func() *Theme { return Default() })

// sameTheme reports whether a and b hold equal themes by value.
func sameTheme(a, b *Theme) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Equal(b)
}

// Apply supplies this theme, resolved, and the corresponding core styles to
// env. Unrelated environment values, including accessibility preferences,
// survive. Mutating t after Apply does not affect env.
func (t *Theme) Apply(env ggui.Env) ggui.Env {
	if t == nil {
		t = defaultTheme()
	}
	// The theme goes into the Env by an internal pointer. An equal theme
	// applied before under the same parent is found by value and its pointer
	// reused, so a copy is made for the Env only when none is: in a scratch
	// theme that goes back to the pool when it was not kept.
	p := scratch.Get().(*Theme)
	*p = *t
	p.resolveInPlace()
	env = env.With(key, p)
	applied := ofPtr(env)
	if applied != p {
		*p = Theme{}
		scratch.Put(p)
	}
	return applyThemeEnv(env, applied)
}

// applyResolved applies an already-resolved, private immutable *Theme to env
// without borrowing or copying a scratch Theme. Callers must ensure t is never
// exposed for external mutation.
func (t *Theme) applyResolved(env ggui.Env) ggui.Env {
	env = env.With(key, t)
	return applyThemeEnv(env, ofPtr(env))
}

func applyThemeEnv(env ggui.Env, applied *Theme) ggui.Env {
	return env.WithText(applied.Text).
		With(TitleKey, applied.Title).With(HeadingKey, applied.Heading).With(LabelKey, applied.Label).
		With(CaptionKey, applied.Caption).With(MonoKey, applied.Mono).
		With(ggui.BackgroundKey, applied.Bg).With(ggui.SpacingKey, applied.Space).
		With(ggui.CornerShapeKey, applied.CornerShape).
		With(ggui.EditorStyleKey, ggui.EditorStyle{Muted: applied.MutedFg, Selection: applied.Selection}).
		With(ggui.ScrollStyleKey, ggui.ScrollStyle{Color: applied.Border, HoverColor: applied.MutedFg, Thickness: 7, HoverThickness: 7, Margin: 1, Duration: applied.MotionFast}).
		With(ggui.PopupDurationKey, applied.MotionOverlay)
}

// Mode is which appearance an application draws in: the desktop's, or one
// of its own choosing, as shadcn/ui's light, dark and system modes are.
type Mode string

const (
	// ModeSystem follows the desktop's appearance. It is the zero Mode's
	// meaning too, so a setting never chosen follows the system.
	ModeSystem Mode = "system"
	// ModeLight is always light.
	ModeLight Mode = "light"
	// ModeDark is always dark.
	ModeDark Mode = "dark"
)

// Modes returns the modes in the order shadcn/ui's mode menu lists them:
// light, dark, system.
func Modes() []Mode { return []Mode{ModeLight, ModeDark, ModeSystem} }

// Dark reports whether the mode draws dark, given whether the desktop does.
func (m Mode) Dark(system bool) bool {
	switch m {
	case ModeLight:
		return false
	case ModeDark:
		return true
	}
	return system
}

// String is the mode's name with a capital, for a menu or a segmented
// control: "Light", "Dark" or "System".
func (m Mode) String() string {
	switch m {
	case ModeLight:
		return "Light"
	case ModeDark:
		return "Dark"
	}
	return "System"
}

// Provide reactively applies the theme from src to child's subtree at layout
// time. Changing src switches the subtree's theme without rebuilding child.
// The initial theme is snapshotted eagerly so mutating the caller's *Theme
// after Provide (for example with ggui.Const(th)) cannot affect child.
func Provide(src ggui.Readable[*Theme], child ggui.Widget) *ggui.EnvWidget {
	if src == nil {
		return ProvideStatic(nil, child)
	}
	lastPtr := reactive.Peek(src)
	var lastSnapshot *Theme
	if lastPtr != nil {
		lastSnapshot = lastPtr.Resolve()
	}
	return ggui.WithEnv(func(env ggui.Env) ggui.Env {
		t := reactive.Get(src)
		if t == nil {
			return defaultTheme().applyResolved(env)
		}
		if t == lastPtr && lastSnapshot != nil {
			return lastSnapshot.applyResolved(env)
		}
		lastPtr = t
		lastSnapshot = t.Resolve()
		return lastSnapshot.applyResolved(env)
	}, child)
}

// ProvideStatic applies a fixed theme t to child's subtree at layout time.
func ProvideStatic(t *Theme, child ggui.Widget) *ggui.EnvWidget {
	if t == nil {
		t = defaultTheme()
	}
	resolved := t.Resolve()
	return ggui.WithEnv(resolved.applyResolved, child)
}

// With applies a fixed theme t to child's subtree at layout time.
// It is equivalent to ProvideStatic.
func With(t *Theme, child ggui.Widget) *ggui.EnvWidget {
	return ProvideStatic(t, child)
}

// Override reactively changes tokens of the theme the subtree inherits, as a
// CSS variable set on an element does. Signals read inside fn are tracked
// automatically so changing them updates the subtree without rebuilding child.
// Tokens that follow the ones fn changes follow them here too, and explicit
// layout.Px(0) radii are preserved:
//
//	theme.Override(func(tk *theme.Tokens) {
//		tk.Primary = accent
//		tk.RadiusLg = layout.Px(0)
//	}, form)
func Override(fn func(*Tokens), child ggui.Widget) *ggui.EnvWidget {
	if fn == nil {
		return ggui.WithEnv(func(env ggui.Env) ggui.Env { return env }, child)
	}
	var from *Theme
	var derived *ggui.DerivedValue[*Theme]
	return ggui.WithEnv(func(env ggui.Env) ggui.Env {
		cur := ofPtr(env)
		if cur != from || derived == nil {
			parent := cur
			from = cur
			derived = ggui.Derived(func(ggui.Read) *Theme {
				return parent.Derive(fn)
			})
		}
		return reactive.Get(derived).applyResolved(env)
	}, child)
}

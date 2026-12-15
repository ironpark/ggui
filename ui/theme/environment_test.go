package theme_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

func TestProvideUpdatesCachedLayoutWithoutAffectingSiblings(t *testing.T) {
	t.Parallel()
	dark := ggui.State(true)
	active := ggui.Map(dark, func(d bool) *theme.Theme {
		if d {
			return theme.Dark()
		}
		return theme.Default()
	})
	var seen *theme.Theme
	layouts := 0
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		layouts++
		seen = theme.From(env)
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {})
	p := ggui.NewProbe(theme.Provide(active, ggui.Cached(child)), ggui.Sz(20, 20))
	defer p.Close()
	p.Frame()
	if seen.Bg != theme.Dark().Bg {
		t.Fatalf("initial theme: %v, want dark", seen.Bg)
	}
	initialLayouts := layouts
	p.Frame()
	if layouts != initialLayouts {
		t.Fatal("unchanged frame invalidated cached layout")
	}
	reactive.Set(dark, false)
	p.Frame()
	if seen.Bg != theme.Default().Bg || layouts != initialLayouts+1 {
		t.Fatalf("theme change: %v, layouts: %d", seen.Bg, layouts)
	}
	// Another probe with no theme provided must stay on Default independently.
	var siblingBg color.Color
	next := ggui.NewProbe(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		siblingBg = theme.Of(env).Bg
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {}), ggui.Sz(10, 10))
	defer next.Close()
	reactive.Set(dark, true)
	next.Frame()
	if siblingBg != theme.Default().Bg {
		t.Fatal("theme provided to one tree leaked into a sibling probe")
	}
}

func TestLocalThemeMapsCoreStylesAndPreservesPreferences(t *testing.T) {
	t.Parallel()
	local := theme.Dark()
	local.Space, local.MotionFast, local.MotionOverlay = 13, 97*time.Millisecond, 73*time.Millisecond
	local.Title.Size = 31
	custom := ggui.NewEnvKey[string]("custom")
	parent := theme.Default().Apply(ggui.Env{}).With(custom, "kept").With(ggui.ReducedMotionKey, true)
	var seen ggui.Env
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		seen = env
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {})
	tree := theme.ProvideStatic(local, child)
	tree.Layout(ggui.Loose(ggui.Sz(100, 100)), parent)
	if theme.From(seen).Bg != local.Bg || seen.Background() != local.Bg || seen.Spacing() != 13 {
		t.Fatal("subtree did not receive local theme and core settings")
	}
	if seen.Text().Color != local.Fg || seen.EditorStyle().Selection != local.Selection || seen.ScrollStyle().Color != local.Border || seen.PopupDuration() != local.MotionOverlay {
		t.Fatal("theme did not reach core text, editor, scrollbar, and popup styles")
	}
	if value, _ := seen.Get(custom); value != "kept" || !seen.ReducedMotion() || seen.Motion(seen.PopupDuration()) != 0 {
		t.Fatal("applying a theme lost inherited environment values")
	}
	if theme.From(parent).Bg != theme.Default().Bg || theme.Of(ggui.Env{}).Bg != theme.Default().Bg {
		t.Fatal("subtree theme changed its parent or default theme")
	}
	title := ui.Title("Heading")
	if localSize, plainSize := title.Layout(ggui.Loose(ggui.Sz(500, 100)), seen), title.Layout(ggui.Loose(ggui.Sz(500, 100)), parent); localSize.H <= plainSize.H {
		t.Fatal("prebuilt title did not resolve the local named style")
	}
}

func TestProvideSwitchResetsTextAndPreservesOtherEnvValues(t *testing.T) {
	t.Parallel()
	custom := ggui.NewEnvKey[int]("custom")
	first := theme.Default()
	first.Text.Font = new(ggui.Font) // only inspect identity; no font rendering
	first.Text.Color = color.Black
	active := ggui.State(first)
	var seen ggui.Env
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		seen = env
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {})
	tree := ggui.Provide(custom, 42, ggui.Provide(ggui.TextScaleKey, 1.5, theme.Provide(active, child)))
	p := ggui.NewProbe(tree, ggui.Sz(20, 20))
	defer p.Close()
	p.Frame()
	if seen.Text().Font == nil {
		t.Fatal("initial theme font was not applied")
	}
	reactive.Set(active, theme.Default())
	p.Frame()
	if seen.Text().Font != nil {
		t.Fatal("previous theme font leaked into the next theme")
	}
	if v, _ := seen.Get(custom); v != 42 || seen.TextScale() != 1.5 {
		t.Fatal("theme change erased inherited environment values")
	}
}

func TestLocalThemeKeepsCacheAcrossFrames(t *testing.T) {
	t.Parallel()
	layouts := 0
	child := ggui.Cached(ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size {
		layouts++
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {}))
	p := ggui.NewProbe(theme.ProvideStatic(theme.Dark(), child), ggui.Sz(20, 20))
	defer p.Close()
	p.Frame()
	// Force an unrelated layout without changing the environment.
	state := ggui.State(0)
	reactive.Set(state, 1)
	p.Frame()
	if layouts != 1 {
		t.Fatalf("local theme invalidated stable cached child %d times", layouts)
	}
}

func TestOverrideChangesTokensForASubtreeAndKeepsItsLayoutCached(t *testing.T) {
	t.Parallel()
	brand := color.NRGBA{0x25, 0x63, 0xeb, 0xff}
	var inside, outside *theme.Theme
	layouts := 0
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		layouts++
		inside = theme.From(env)
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {})
	probe := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		outside = theme.From(env)
		return ggui.Size{}
	}, func(*ggui.Canvas, ggui.Rect) {})
	tree := widget.Column(probe, theme.Override(func(t *theme.Tokens) { t.Primary = brand }, ggui.Cached(child)))
	p := ggui.NewProbe(tree, ggui.Sz(20, 20))
	defer p.Close()
	p.Frame()
	if inside.Primary != color.Color(brand) || outside.Primary == color.Color(brand) {
		t.Fatalf("Primary inside %v, outside %v: want the override only inside", inside.Primary, outside.Primary)
	}
	if inside.PrimaryHover == outside.PrimaryHover {
		t.Fatalf("PrimaryHover %v did not follow the overridden Primary", inside.PrimaryHover)
	}
	before := layouts
	p.Frame()
	p.Frame()
	if layouts != before {
		t.Fatalf("an unchanged override laid its cached subtree out %d more times", layouts-before)
	}
}

func TestOverrideCachesDerivedThemeAcrossLayouts(t *testing.T) {
	t.Parallel()
	brand := color.NRGBA{0x25, 0x63, 0xeb, 0xff}
	overrides := 0
	var seen theme.Theme
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		seen = theme.Of(env)
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {})
	tree := theme.Override(func(th *theme.Tokens) {
		overrides++
		th.Primary = brand
	}, child)
	env := theme.Default().Apply(ggui.Env{})
	c := ggui.Loose(ggui.Sz(40, 40))
	tree.Layout(c, env)
	first := seen
	if overrides != 1 || first.ID() == 0 || first.Primary != color.Color(brand) {
		t.Fatalf("initial override count=%d id=%d primary=%v", overrides, first.ID(), first.Primary)
	}
	tree.Layout(c, env)
	tree.Layout(c, env)
	if overrides != 1 || seen != first {
		t.Fatalf("repeated layout under same theme ran override %d times (same=%v)", overrides, seen == first)
	}
	// Switching parent theme must recompute the override.
	darkEnv := theme.Dark().Apply(ggui.Env{})
	tree.Layout(c, darkEnv)
	if overrides != 2 || seen == first || seen.Bg != theme.Dark().Bg {
		t.Fatalf("parent theme switch did not recompute override: count=%d bg=%v", overrides, seen.Bg)
	}
}

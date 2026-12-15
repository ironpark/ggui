package theme_test

import (
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// TestPhase3NoInitSideEffect verifies that importing ui/theme does not mutate
// ggui.UseEnv() or ggui.CurrentEnv() via a package init() side effect, while
// theme.Of, theme.Use, and ui text helpers still fall back cleanly.
func TestPhase3NoInitSideEffect(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("spawns clean go run process")
	}
	src := `package main

import (
	"fmt"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
)

func main() {
	useEnv := ggui.Untrack(ggui.UseEnv)
	curEnv := ggui.CurrentEnv()
	if useEnv != (ggui.Env{}) {
		panic("UseEnv was mutated by theme init()")
	}
	if curEnv != (ggui.Env{}) {
		panic("CurrentEnv was mutated by theme init()")
	}
	if _, ok := useEnv.Get(ggui.BackgroundKey); ok {
		panic("BackgroundKey populated by theme init()")
	}
	if _, ok := useEnv.Get(ggui.SpacingKey); ok {
		panic("SpacingKey populated by theme init()")
	}
	if _, ok := useEnv.Get(theme.TitleKey); ok {
		panic("TitleKey populated by theme init()")
	}
	if !theme.Of(useEnv).Equal(theme.Default()) {
		panic("theme.Of(zero Env) did not fall back to Default")
	}
	if !ggui.Untrack(theme.Use).Equal(theme.Default()) {
		panic("theme.Use() did not fall back to Default")
	}
	// UI named text helpers must lay out cleanly even when no theme was installed.
	for _, w := range []ggui.Widget{ui.Title("T"), ui.Heading("H"), ui.Caption("C"), ui.Mono("M")} {
		sz := w.Layout(ggui.Loose(ggui.Sz(300, 100)), useEnv)
		if sz.W <= 0 || sz.H <= 0 {
			panic(fmt.Sprintf("ui text helper failed to lay out with empty env: %+v", sz))
		}
	}
	fmt.Print("ok")
}
`
	file := filepath.Join(t.TempDir(), "no_init.go")
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "run", file).CombinedOutput()
	if err != nil || string(out) != "ok" {
		t.Fatalf("clean-process init check failed: %v\n%s", err, out)
	}
}

func TestPhase3DeriveImmutabilityAndEqual(t *testing.T) {
	t.Parallel()
	brand := color.NRGBA{0x25, 0x63, 0xeb, 0xff}
	base := theme.Default()
	origPrimary := base.Primary
	origHover := base.PrimaryHover
	origRadius := base.Radius
	origRadiusLg := base.RadiusLg

	derived := base.Derive(func(tk *theme.Tokens) {
		tk.Primary = brand
		tk.Radius = layout.Px(6)
		tk.Space = layout.Px(12)
	})

	// Base must remain completely untouched.
	if base.Primary != origPrimary || base.PrimaryHover != origHover || base.Radius != origRadius || base.RadiusLg != origRadiusLg {
		t.Fatalf("Derive mutated base theme: primary=%v radius=%v/%v", base.Primary, base.Radius, base.RadiusLg)
	}
	// Derived must reflect edits and update followers.
	if derived.Primary != color.Color(brand) {
		t.Fatalf("derived Primary = %v, want %v", derived.Primary, brand)
	}
	if derived.PrimaryHover == origHover {
		t.Fatal("derived PrimaryHover did not follow new Primary")
	}
	if derived.Radius != 6 || derived.RadiusLg != 8.4 || derived.Space != 12 {
		t.Fatalf("derived geometry = radius %v/%v space %v, want 6/8.4/12", derived.Radius, derived.RadiusLg, derived.Space)
	}
	// Distinct immutable IDs, accurate Equal.
	if base.ID() == 0 || derived.ID() == 0 || base.ID() == derived.ID() {
		t.Fatalf("expected distinct non-zero IDs: base=%d derived=%d", base.ID(), derived.ID())
	}
	if derived.Equal(base) || base.Equal(derived) {
		t.Fatal("modified derived theme compared Equal to base")
	}
	again := base.Derive(func(tk *theme.Tokens) {
		tk.Primary = brand
		tk.Radius = layout.Px(6)
		tk.Space = layout.Px(12)
	})
	if again.ID() == derived.ID() {
		t.Fatal("two independent Derive calls returned the same ID")
	}
	if !again.Equal(derived) {
		t.Fatal("two identical Derive calls did not compare Equal")
	}
	// Round-trip Tokens -> New preserves equality.
	roundTrip := theme.New(derived.Tokens())
	if roundTrip.ID() == derived.ID() || !roundTrip.Equal(derived) {
		t.Fatal("New(t.Tokens()) did not reproduce an Equal immutable Theme")
	}
	// No-op Derive produces Equal theme without mutating base.
	noop := base.Derive(nil)
	if noop == base || !noop.Equal(base) {
		t.Fatal("no-op Derive did not return a fresh Equal theme")
	}
}

func TestPhase3ZeroRadiusPreservedAcrossNewDeriveOverrideAndResolve(t *testing.T) {
	t.Parallel()
	// 1. New with explicit RadiusLg = Px(0) preserves 0px while other radii keep defaults.
	fromNew := theme.New(theme.Tokens{
		RadiusLg: layout.Px(0),
		Space:    layout.Px(0),
	})
	if fromNew.Radius != 10 || fromNew.RadiusSm != 8 || fromNew.RadiusLg != 0 || fromNew.RadiusXl != 18 || fromNew.Space != 0 {
		t.Fatalf("New(RadiusLg: Px(0), Space: Px(0)) got radius=%v sm=%v lg=%v xl=%v space=%v",
			fromNew.Radius, fromNew.RadiusSm, fromNew.RadiusLg, fromNew.RadiusXl, fromNew.Space)
	}
	if res := fromNew.Resolve(); res.RadiusLg != 0 || res.Space != 0 || !res.Equal(fromNew) {
		t.Fatalf("Resolve overwrote New's explicit 0px: lg=%v space=%v equal=%v", res.RadiusLg, res.Space, res.Equal(fromNew))
	}

	// 2. Derive with explicit RadiusLg = Px(0) preserves 0px across Resolve and further Derive.
	sharp := theme.Default().Derive(func(tk *theme.Tokens) {
		tk.RadiusLg = layout.Px(0)
	})
	if sharp.Radius != 10 || sharp.RadiusSm != 8 || sharp.RadiusLg != 0 {
		t.Fatalf("Derive(RadiusLg: Px(0)) got radius=%v sm=%v lg=%v", sharp.Radius, sharp.RadiusSm, sharp.RadiusLg)
	}
	if res := sharp.Resolve(); res.RadiusLg != 0 || !res.Equal(sharp) {
		t.Fatalf("Resolve overwrote Derive's RadiusLg=0: lg=%v equal=%v", res.RadiusLg, res.Equal(sharp))
	}
	// Subsequent Derive changing unrelated token or Radius keeps pinned RadiusLg=0.
	recolored := sharp.Derive(func(tk *theme.Tokens) {
		tk.Primary = color.NRGBA{0x10, 0xb9, 0x81, 0xff}
		tk.Radius = layout.Px(12)
	})
	if recolored.Radius != 12 || recolored.RadiusSm != 9.6 || recolored.RadiusLg != 0 {
		t.Fatalf("chained Derive lost pinned RadiusLg=0: radius=%v sm=%v lg=%v", recolored.Radius, recolored.RadiusSm, recolored.RadiusLg)
	}
	// Resetting RadiusLg to Auto unpins it so it follows Radius again.
	unpinned := recolored.Derive(func(tk *theme.Tokens) {
		tk.RadiusLg = layout.Auto
	})
	if unpinned.RadiusLg != 16.8 {
		t.Fatalf("unpinning RadiusLg with Auto got %v, want 16.8", unpinned.RadiusLg)
	}

	// 3. Explicit Radius = Px(0) zeroes all auto-following radii.
	allSquare := theme.New(theme.Tokens{Radius: layout.Px(0)})
	if allSquare.Radius != 0 || allSquare.RadiusXs != 0 || allSquare.RadiusSm != 0 || allSquare.RadiusLg != 0 || allSquare.RadiusXl != 0 {
		t.Fatalf("New(Radius: Px(0)) left non-zero corner: %v/%v/%v/%v/%v",
			allSquare.Radius, allSquare.RadiusXs, allSquare.RadiusSm, allSquare.RadiusLg, allSquare.RadiusXl)
	}
	if !allSquare.Resolve().Equal(allSquare) {
		t.Fatal("New(Radius: Px(0)).Resolve() was not idempotent")
	}

	// 4. Override with RadiusLg = Px(0) preserves 0px inside subtree.
	var seen *theme.Theme
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		seen = theme.Of(env)
		return c.Constrain(ggui.Sz(10, 10))
	}, func(*ggui.Canvas, ggui.Rect) {})
	tree := theme.Override(func(tk *theme.Tokens) {
		tk.RadiusLg = layout.Px(0)
	}, child)
	p := ggui.NewProbe(tree, ggui.Sz(20, 20))
	defer p.Close()
	p.Frame()
	if seen == nil || seen.Radius != 10 || seen.RadiusLg != 0 {
		t.Fatalf("Override(RadiusLg: Px(0)) saw radius=%v lg=%v, want 10/0", seen.Radius, seen.RadiusLg)
	}
}

func TestPhase3ResolveIdempotence(t *testing.T) {
	t.Parallel()
	cases := []*theme.Theme{
		theme.Default(),
		theme.Dark(),
		theme.New(theme.Tokens{}),
		theme.New(theme.Tokens{Primary: color.NRGBA{0x93, 0x33, 0xea, 0xff}, RadiusLg: layout.Px(0)}),
		theme.New(theme.Tokens{Radius: layout.Px(0), ControlSize: layout.Px(0), IconSize: layout.Px(0), MenuWidth: layout.Px(0)}),
		(theme.Config{MenuColor: theme.MenuColorInverted, Radius: theme.RadiusNone}).Light(),
	}
	for _, style := range theme.Styles() {
		cases = append(cases,
			(theme.Preset{Style: style}).Light(),
			(theme.Preset{Style: style}).Dark(),
			(theme.Preset{Style: style}).Light().Derive(func(tk *theme.Tokens) {
				tk.RadiusLg = layout.Px(0)
				tk.RadiusSm = layout.Px(0)
			}),
		)
	}
	for i, th := range cases {
		r1 := th.Resolve()
		r2 := r1.Resolve()
		if !r1.Equal(r2) {
			t.Errorf("case %d: Resolve().Resolve() differed from Resolve()", i)
		}
		if !th.Equal(r1) {
			t.Errorf("case %d: Resolve() changed already-resolved theme", i)
		}
	}
}

func TestPhase3MenuDoesNotExposeSharedMutableGlobalCache(t *testing.T) {
	t.Parallel()
	c := theme.Config{Preset: theme.Preset{Accent: theme.AccentBlue}, MenuColor: theme.MenuColorInverted}
	a := c.Light()
	b := c.Light()
	ma := a.Menu()
	mb := b.Menu()
	if ma == mb {
		t.Fatal("independent Config.Light().Menu() calls shared the same global pointer")
	}
	if !ma.Equal(mb) {
		t.Fatal("independent Config.Light().Menu() calls were not Equal")
	}
	// Mutating one returned menu pointer must never affect subsequent calls.
	origBg := mb.Bg
	ma.Bg = color.NRGBA{0xff, 0, 0, 0xff}
	if c.Light().Menu().Bg != origBg || mb.Bg != origBg {
		t.Fatal("mutating a returned Menu() corrupted subsequent Config.Light().Menu() calls")
	}
}

func TestPhase3ProvideReactiveWithoutRebuildingChild(t *testing.T) {
	t.Parallel()
	themeSig := ggui.State(theme.Default())
	builds := 0
	layouts := 0
	var seen *theme.Theme

	child := ggui.Component(func() ggui.Widget {
		builds++
		return ggui.Cached(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
			layouts++
			seen = theme.Of(env)
			return c.Constrain(ggui.Sz(20, 20))
		}, func(*ggui.Canvas, ggui.Rect) {}))
	})

	p := ggui.NewProbe(theme.Provide(themeSig, child), ggui.Sz(40, 40))
	defer p.Close()

	p.Frame()
	if builds != 1 || layouts != 1 || seen.Bg != theme.Default().Bg {
		t.Fatalf("initial frame: builds=%d layouts=%d bg=%v", builds, layouts, seen.Bg)
	}

	// Unchanged frame must stay cached.
	p.Frame()
	if builds != 1 || layouts != 1 {
		t.Fatalf("unchanged frame re-ran work: builds=%d layouts=%d", builds, layouts)
	}

	// Switching the source switches the subtree's theme without rebuilding child.
	themeSig.Set(theme.Dark())
	p.Frame()
	if builds != 1 {
		t.Fatalf("theme switch rebuilt child %d times, want 1", builds)
	}
	if layouts != 2 || seen.Bg != theme.Dark().Bg {
		t.Fatalf("after switch: layouts=%d bg=%v, want 2 and dark bg", layouts, seen.Bg)
	}

	// Switching to a custom derived theme also flows without rebuilding child.
	brand := color.NRGBA{0xe1, 0x1d, 0x48, 0xff}
	themeSig.Set(theme.Dark().Derive(func(tk *theme.Tokens) {
		tk.Primary = brand
		tk.RadiusLg = layout.Px(0)
	}))
	p.Frame()
	if builds != 1 || layouts != 3 || seen.Primary != color.Color(brand) || seen.RadiusLg != 0 {
		t.Fatalf("after custom switch: builds=%d layouts=%d primary=%v radiusLg=%v", builds, layouts, seen.Primary, seen.RadiusLg)
	}
}

func TestPhase3ReactiveOverrideTracksSignalsInsideCallback(t *testing.T) {
	t.Parallel()
	accent := ggui.State[color.Color](color.NRGBA{0x25, 0x63, 0xeb, 0xff})
	sharp := ggui.State(false)
	overrideCalls := 0
	builds := 0
	layouts := 0
	var seen *theme.Theme

	child := ggui.Component(func() ggui.Widget {
		builds++
		return ggui.Cached(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
			layouts++
			seen = theme.Of(env)
			return c.Constrain(ggui.Sz(20, 20))
		}, func(*ggui.Canvas, ggui.Rect) {}))
	})

	tree := theme.Override(func(tk *theme.Tokens) {
		overrideCalls++
		tk.Primary = accent.Get()
		if sharp.Get() {
			tk.RadiusLg = layout.Px(0)
		}
	}, child)

	p := ggui.NewProbe(widget.Box(tree), ggui.Sz(40, 40))
	defer p.Close()

	p.Frame()
	if builds != 1 || layouts != 1 || overrideCalls != 1 {
		t.Fatalf("initial: builds=%d layouts=%d overrides=%d", builds, layouts, overrideCalls)
	}
	if seen.Primary != color.Color(color.NRGBA{0x25, 0x63, 0xeb, 0xff}) || seen.RadiusLg != 14 {
		t.Fatalf("initial tokens: primary=%v radiusLg=%v", seen.Primary, seen.RadiusLg)
	}

	// Unchanged frame must keep cached derived theme without re-invoking callback.
	p.Frame()
	if overrideCalls != 1 || layouts != 1 {
		t.Fatalf("unchanged frame re-ran override=%d layouts=%d", overrideCalls, layouts)
	}

	// Updating signal read in callback recomputes theme without rebuilding child.
	rose := color.NRGBA{0xe1, 0x1d, 0x48, 0xff}
	accent.Set(rose)
	p.Frame()
	if builds != 1 || overrideCalls != 2 || layouts != 2 {
		t.Fatalf("after accent change: builds=%d overrides=%d layouts=%d", builds, overrideCalls, layouts)
	}
	if seen.Primary != color.Color(rose) || seen.RadiusLg != 14 {
		t.Fatalf("after accent change: primary=%v radiusLg=%v", seen.Primary, seen.RadiusLg)
	}

	// Toggling second signal pins RadiusLg = 0px reactively.
	sharp.Set(true)
	p.Frame()
	if builds != 1 || overrideCalls != 3 || layouts != 3 {
		t.Fatalf("after sharp toggle: builds=%d overrides=%d layouts=%d", builds, overrideCalls, layouts)
	}
	if seen.Primary != color.Color(rose) || seen.RadiusLg != 0 {
		t.Fatalf("after sharp toggle: primary=%v radiusLg=%v", seen.Primary, seen.RadiusLg)
	}

	// Toggling back unpins RadiusLg to default 14px.
	sharp.Set(false)
	p.Frame()
	if builds != 1 || overrideCalls != 4 || layouts != 4 || seen.RadiusLg != 14 {
		t.Fatalf("after sharp untoggle: builds=%d overrides=%d layouts=%d radiusLg=%v", builds, overrideCalls, layouts, seen.RadiusLg)
	}
}

package theme_test

import (
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// TestNoInitSideEffect verifies that importing ui/theme does not mutate
// ggui.UseEnv() or ggui.CurrentEnv() via a package init() side effect, while
// theme.Of and ui text helpers still fall back cleanly.
func TestNoInitSideEffect(t *testing.T) {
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
	"github.com/ironpark/ggui/widget"
)

func main() {
	p := ggui.NewProbe(widget.EmptyBox(), ggui.Sz(10, 10))
	defer p.Close()
	useEnv := p.Env()
	if useEnv != (ggui.Env{}) {
		panic("Probe Env was mutated by theme init()")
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
	// UI named text helpers must lay out cleanly even when no theme was installed.
	for _, w := range []ggui.Widget{ui.Title("T"), ui.Heading("H"), ui.Caption("C"), ui.Mono("M")} {
		sz := ggui.MeasureWidget(w, ggui.Loose(ggui.Sz(300, 100)), useEnv)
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

func TestDeriveImmutabilityAndEqual(t *testing.T) {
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

func TestZeroRadiusPreservedAcrossNewDeriveOverrideAndResolve(t *testing.T) {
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
	var seen theme.Theme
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
	if seen.ID() == 0 || seen.Radius != 10 || seen.RadiusLg != 0 {
		t.Fatalf("Override(RadiusLg: Px(0)) saw radius=%v lg=%v, want 10/0", seen.Radius, seen.RadiusLg)
	}
}

func TestResolveIdempotence(t *testing.T) {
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

func TestMenuDoesNotExposeSharedMutableGlobalCache(t *testing.T) {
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

func TestProvideReactiveWithoutRebuildingChild(t *testing.T) {
	t.Parallel()
	themeSig := ggui.State(theme.Default())
	builds := 0
	layouts := 0
	var seen theme.Theme

	child := ggui.Component(func(ggui.Build) ggui.Widget {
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
	reactive.Set(themeSig, theme.Dark())
	p.Frame()
	if builds != 1 {
		t.Fatalf("theme switch rebuilt child %d times, want 1", builds)
	}
	if layouts != 2 || seen.Bg != theme.Dark().Bg {
		t.Fatalf("after switch: layouts=%d bg=%v, want 2 and dark bg", layouts, seen.Bg)
	}

	// Switching to a custom derived theme also flows without rebuilding child.
	brand := color.NRGBA{0xe1, 0x1d, 0x48, 0xff}
	reactive.Set(themeSig, theme.Dark().Derive(func(tk *theme.Tokens) {
		tk.Primary = brand
		tk.RadiusLg = layout.Px(0)
	}))
	p.Frame()
	if builds != 1 || layouts != 3 || seen.Primary != color.Color(brand) || seen.RadiusLg != 0 {
		t.Fatalf("after custom switch: builds=%d layouts=%d primary=%v radiusLg=%v", builds, layouts, seen.Primary, seen.RadiusLg)
	}
}

func TestReactiveOverrideTracksSignalsInsideCallback(t *testing.T) {
	t.Parallel()
	accent := ggui.State[color.Color](color.NRGBA{0x25, 0x63, 0xeb, 0xff})
	sharp := ggui.State(false)
	overrideCalls := 0
	builds := 0
	layouts := 0
	var seen theme.Theme

	child := ggui.Component(func(ggui.Build) ggui.Widget {
		builds++
		return ggui.Cached(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
			layouts++
			seen = theme.Of(env)
			return c.Constrain(ggui.Sz(20, 20))
		}, func(*ggui.Canvas, ggui.Rect) {}))
	})

	tree := theme.Override(func(tk *theme.Tokens) {
		overrideCalls++
		tk.Primary = reactive.Get(accent)
		if reactive.Get(sharp) {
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
	reactive.Set[color.Color](accent, rose)
	p.Frame()
	if builds != 1 || overrideCalls != 2 || layouts != 2 {
		t.Fatalf("after accent change: builds=%d overrides=%d layouts=%d", builds, overrideCalls, layouts)
	}
	if seen.Primary != color.Color(rose) || seen.RadiusLg != 14 {
		t.Fatalf("after accent change: primary=%v radiusLg=%v", seen.Primary, seen.RadiusLg)
	}

	// Toggling second signal pins RadiusLg = 0px reactively.
	reactive.Set(sharp, true)
	p.Frame()
	if builds != 1 || overrideCalls != 3 || layouts != 3 {
		t.Fatalf("after sharp toggle: builds=%d overrides=%d layouts=%d", builds, overrideCalls, layouts)
	}
	if seen.Primary != color.Color(rose) || seen.RadiusLg != 0 {
		t.Fatalf("after sharp toggle: primary=%v radiusLg=%v", seen.Primary, seen.RadiusLg)
	}

	// Toggling back unpins RadiusLg to default 14px.
	reactive.Set(sharp, false)
	p.Frame()
	if builds != 1 || overrideCalls != 4 || layouts != 4 || seen.RadiusLg != 14 {
		t.Fatalf("after sharp untoggle: builds=%d overrides=%d layouts=%d radiusLg=%v", builds, overrideCalls, layouts, seen.RadiusLg)
	}
}

func TestOfReturnsUnaddressableValueCompileContract(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("spawns go build subprocesses")
	}
	cases := []struct {
		name    string
		src     string
		wantErr string
	}{
		{
			name: "assign_Of_field_fails",
			src: `package main

import (
	"image/color"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

func main() {
	theme.Of(ggui.Env{}).Primary = color.Black
}
`,
			wantErr: "cannot assign to theme.Of(ggui.Env{}).Primary",
		},
		{
			name: "global_Set_removed",
			src: `package main

import "github.com/ironpark/ggui/ui/theme"

func main() {
	theme.Set(theme.Default())
}
`,
			wantErr: "undefined: theme.Set",
		},
		{
			name: "global_Bind_removed",
			src: `package main

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)

func main() {
	_ = theme.Bind(ggui.State(false), theme.Dark(), theme.Default())
}
`,
			wantErr: "undefined: theme.Bind",
		},
		{
			name: "global_Use_removed",
			src: `package main

import "github.com/ironpark/ggui/ui/theme"

func main() {
	_ = theme.Use()
}
`,
			wantErr: "undefined: theme.Use",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			file := filepath.Join(t.TempDir(), tc.name+".go")
			if err := os.WriteFile(file, []byte(tc.src), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("go", "build", "-o", os.DevNull, file).CombinedOutput()
			if err == nil {
				t.Fatalf("expected compile error containing %q, but code compiled cleanly", tc.wantErr)
			}
			if !strings.Contains(string(out), tc.wantErr) {
				t.Fatalf("compile error mismatch:\ngot:\n%s\nwant substring: %q", out, tc.wantErr)
			}
		})
	}
}

func TestMutatingLocalOfCopyDoesNotAffectEnvOrSiblingWindows(t *testing.T) {
	t.Parallel()
	// 1. Mutating a local copy from the zero Env must not corrupt the default singleton.
	origDefault := theme.Of(ggui.Env{}).Primary
	localDefault := theme.Of(ggui.Env{})
	localDefault.Primary = color.Black
	if got := theme.Of(ggui.Env{}).Primary; got != origDefault {
		t.Fatalf("mutating local copy of default theme leaked: got %v, want %v", got, origDefault)
	}

	// 2. Mutating a local copy from an applied Env must not affect subsequent Of(env) calls.
	brand := color.Color(color.NRGBA{0x25, 0x63, 0xeb, 0xff})
	custom := theme.New(theme.Tokens{Primary: brand})
	env := custom.Apply(ggui.Env{})
	localApplied := theme.Of(env)
	localApplied.Primary = color.Black
	if got := theme.Of(env).Primary; got != brand {
		t.Fatalf("mutating local copy of applied theme leaked: got %v, want %v", got, brand)
	}

	// 3. Mutating Menu() on a theme from Of(env) must not corrupt the Env's inverted menu.
	inv := (theme.Config{MenuColor: theme.MenuColorInverted}).Light()
	invEnv := inv.Apply(ggui.Env{})
	origMenuBg := theme.Of(invEnv).Menu().Bg
	mutMenu := theme.Of(invEnv).Menu()
	mutMenu.Bg = color.Black
	if got := theme.Of(invEnv).Menu().Bg; got != origMenuBg {
		t.Fatalf("mutating Menu() leaked into Env: got %v, want %v", got, origMenuBg)
	}

	// 4. Two sibling probes reading the same provided theme stay isolated from local copy edits.
	var winAAfter, winB color.Color
	pA := ggui.NewProbe(theme.ProvideStatic(custom, ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		copyA := theme.Of(env)
		copyA.Primary = color.Black
		winAAfter = theme.Of(env).Primary
		return c.Constrain(ggui.Sz(20, 20))
	}, func(*ggui.Canvas, ggui.Rect) {})), ggui.Sz(40, 40))
	defer pA.Close()

	pB := ggui.NewProbe(theme.ProvideStatic(custom, ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		winB = theme.Of(env).Primary
		return c.Constrain(ggui.Sz(20, 20))
	}, func(*ggui.Canvas, ggui.Rect) {})), ggui.Sz(40, 40))
	defer pB.Close()

	pA.Frame()
	pB.Frame()
	if winAAfter != brand || winB != brand {
		t.Fatalf("local mutation leaked across reads/windows: winA=%v winB=%v want=%v", winAAfter, winB, brand)
	}
}

func TestMutatingThemeAfterProvideConstDoesNotAffectChild(t *testing.T) {
	t.Parallel()
	th := theme.Default()
	origPrimary := th.Primary

	var seen theme.Theme
	child := ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		seen = theme.Of(env)
		return c.Constrain(ggui.Sz(20, 20))
	}, func(*ggui.Canvas, ggui.Rect) {})

	tree := theme.Provide(ggui.Const(th), child)

	// Mutate caller's *Theme immediately after Provide, even before the first Frame.
	th.Primary = color.Black

	p := ggui.NewProbe(tree, ggui.Sz(40, 40))
	defer p.Close()
	p.Frame()
	if seen.Primary != origPrimary {
		t.Fatalf("mutating *Theme after Provide(Const(th)) leaked on first frame: got %v, want %v", seen.Primary, origPrimary)
	}

	// Mutate again and force another layout via Resize.
	th.Primary = color.White
	p.Resize(ggui.Sz(60, 60))
	p.Frame()
	if seen.Primary != origPrimary {
		t.Fatalf("mutating *Theme after Provide(Const(th)) leaked on relayout: got %v, want %v", seen.Primary, origPrimary)
	}
}

func TestEqualDetectsClonedAndMutatedFields(t *testing.T) {
	t.Parallel()
	a := theme.Default()
	b := a.Clone()
	if !a.Equal(b) || !b.Equal(a) {
		t.Fatal("fresh Clone did not compare Equal to original")
	}

	b.Primary = color.Black
	if a.Equal(b) || b.Equal(a) {
		t.Fatal("Equal returned true after mutating a field on a cloned *Theme")
	}

	// Mutating a *Theme in place after Apply must NOT cause Equal/Env reuse to
	// treat the mutated theme as identical to the previously applied snapshot.
	env1 := a.Apply(ggui.Env{})
	origPrimary := theme.Of(env1).Primary
	a.Primary = color.Black
	if theme.Of(env1).Equal(a) {
		t.Fatal("Env snapshot compared Equal to caller's subsequently mutated *Theme")
	}
	if theme.Of(env1).Primary != origPrimary {
		t.Fatal("mutating *Theme after Apply mutated the Env snapshot")
	}
	env2 := a.Apply(ggui.Env{})
	if theme.Of(env2).Primary != color.Color(color.Black) {
		t.Fatalf("re-applying mutated *Theme did not update Env: got %v, want Black", theme.Of(env2).Primary)
	}
}

func TestMenuEnvInvertedImmutabilityAndLayoutCache(t *testing.T) {
	t.Parallel()
	cfg := theme.Config{Preset: theme.Preset{Accent: theme.AccentBlue}, MenuColor: theme.MenuColorInverted}
	light := cfg.Light()
	dark := cfg.Dark()
	env := light.Apply(ggui.Env{})

	menuEnv1 := theme.MenuEnv(env)
	menuEnv2 := theme.MenuEnv(env)
	if !theme.Of(menuEnv1).Equal(dark) || theme.Of(menuEnv1) != theme.Of(menuEnv2) {
		t.Fatal("repeated MenuEnv calls did not yield the same dark menu theme")
	}
	// Nested MenuEnv (e.g. a submenu inside an inverted menu) stays on the dark theme.
	nested := theme.MenuEnv(menuEnv1)
	if theme.Of(nested) != theme.Of(menuEnv1) {
		t.Fatal("nested MenuEnv altered the already-inverted menu theme")
	}

	// Mutating local copies, From copies, Menu() clones, or the original *Theme
	// must never corrupt env or MenuEnv(env).
	localMenu := theme.Of(menuEnv1)
	localMenu.Bg = color.Black
	fromMenu := theme.From(menuEnv1)
	fromMenu.Popover = color.White
	clonedMenu := theme.Of(env).Menu()
	clonedMenu.Bg = color.NRGBA{0xff, 0, 0, 0xff}
	light.Bg = color.Black

	if got := theme.Of(theme.MenuEnv(env)); !got.Equal(dark) || got.Bg != dark.Bg || got.Popover != dark.Popover {
		t.Fatalf("external mutations leaked into MenuEnv: got bg=%v popover=%v, want dark", got.Bg, got.Popover)
	}

	// Cached content laid out under WithEnv(theme.MenuEnv, ...) must keep its
	// layout cache across unchanged frames.
	layouts := 0
	var seen theme.Theme
	child := ggui.Cached(ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
		layouts++
		seen = theme.Of(env)
		return c.Constrain(ggui.Sz(20, 20))
	}, func(*ggui.Canvas, ggui.Rect) {}))
	p := ggui.NewProbe(theme.ProvideStatic(cfg.Light(), ggui.WithEnv(theme.MenuEnv, child)), ggui.Sz(40, 40))
	defer p.Close()
	p.Frame()
	p.Frame()
	if layouts != 1 || !seen.Equal(dark) {
		t.Fatalf("cached MenuEnv child laid out %d times with dark=%v, want 1 and true", layouts, seen.Equal(dark))
	}
}

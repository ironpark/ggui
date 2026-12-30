package icons

import (
	"errors"
	"image/color"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

const squareSVG = `<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><rect width="24" height="24" fill="currentColor"/></svg>`

func TestIconIsDecorativeUnlessGivenAnAlt(t *testing.T) {
	t.Parallel()
	asset, err := Parse([]byte(squareSVG))
	if err != nil {
		t.Fatal(err)
	}
	p := ggui.NewProbe(widget.Row(
		New(asset).Size(20),
		New(asset).Alt("Saved").Color(color.Black).Rotate(1),
		Placeholder(Check).Fallback(Map{Check: asset}).Alt("Done"),
		Placeholder(Role("unknown")).Alt("Missing"), // resolves to nothing, still named
	), ggui.Sz(200, 40))
	defer p.Close()

	images := 0
	for _, n := range p.Semantics().Nodes(ggui.RoleImage) {
		images++
		if n.Name == "" {
			t.Errorf("an image node has no name: %+v", n)
		}
	}
	if images != 3 {
		t.Errorf("found %d image nodes, want 3: one per icon with an Alt", images)
	}
	for _, name := range []string{"Saved", "Done", "Missing"} {
		if _, ok := p.Semantics().Find(ggui.RoleImage, name); !ok {
			t.Errorf("no image named %q in the semantics tree", name)
		}
	}
}

func TestIconLayoutUsesItsSizeWithinConstraints(t *testing.T) {
	t.Parallel()
	loose := ggui.Loose(ggui.Sz(100, 100))
	cases := []struct {
		name string
		w    *Widget
		c    ggui.Constraints
		want ggui.Size
	}{
		{"default", Placeholder(Check), loose, ggui.Sz(16, 16)},
		{"explicit", New(nil).Size(24), loose, ggui.Sz(24, 24)},
		{"negative clamps to zero", New(nil).Size(-5), loose, ggui.Sz(0, 0)},
		{"larger than the space", New(nil).Size(300), ggui.Loose(ggui.Sz(50, 30)), ggui.Sz(50, 30)},
		{"smaller than the minimum", New(nil).Size(4), ggui.Constraints{MinW: 10, MinH: 10, MaxW: 50, MaxH: 50}, ggui.Sz(10, 10)},
	}
	for _, c := range cases {
		if got := c.w.Layout(c.c, ggui.Env{}); got != c.want {
			t.Errorf("%s: Layout = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPaintingWithoutASurfaceOrAssetIsSafe(t *testing.T) {
	t.Parallel()
	// A headless canvas has no image, and a role no set knows has no asset;
	// neither may panic.
	w := Placeholder(Role("unknown"))
	w.Layout(ggui.Loose(ggui.Sz(16, 16)), ggui.Env{})
	w.Paint(nil, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(16, 16)))
	var none *SVG
	none.Draw(nil, ggui.Rct(ggui.Pt(0, 0), ggui.Sz(16, 16)), color.White, 0)
}

func TestLoadReadsFromAFilesystem(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{
		"ok.svg":  {Data: []byte(squareSVG)},
		"bad.svg": {Data: []byte(`<svg/>`)},
	}
	if a, err := Load(files, "ok.svg"); err != nil || a == nil {
		t.Errorf("Load(ok.svg) = %v, %v; want an asset", a, err)
	}
	if _, err := Load(files, "missing.svg"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load(missing.svg) = %v, want fs.ErrNotExist", err)
	}
	if _, err := Load(files, "bad.svg"); err == nil || !strings.HasPrefix(err.Error(), "icons:") {
		t.Errorf("Load(bad.svg) = %v, want a parse error from icons", err)
	}
}

func TestIconInkFollowsColorBeforeAndAfterLayout(t *testing.T) {
	env := theme.Default().Apply(ggui.Env{})
	w := Placeholder("x")
	w.Layout(ggui.Loose(ggui.Sz(16, 16)), env)
	if w.ink != theme.Default().Fg {
		t.Fatalf("an unset color draws in %v, want the theme's Fg", w.ink)
	}
	red := color.RGBA{255, 0, 0, 255}
	if w.Color(red); w.ink != red {
		t.Fatal("Color after Layout is not what Paint draws in")
	}
	if w.Color(nil); w.ink != theme.Default().Fg {
		t.Fatal("clearing Color does not go back to the inherited color")
	}
}

func TestRolesReturnsFreshCompleteSlice(t *testing.T) {
	t.Parallel()
	got := Roles()
	if len(got) != 23 {
		t.Fatalf("len(Roles()) = %d, want 23", len(got))
	}
	seen := make(map[Role]bool, len(got))
	for _, r := range got {
		if r == "" {
			t.Fatal("Roles() contains an empty role")
		}
		if seen[r] {
			t.Fatalf("Roles() contains duplicate role %q", r)
		}
		seen[r] = true
	}
	for _, want := range []Role{Copy, ArrowDown, PanelLeft} {
		if !seen[want] {
			t.Fatalf("Roles() missing %q", want)
		}
	}
	first := got[0]
	got[0] = Role("mutated")
	if Roles()[0] != first {
		t.Fatal("Roles() did not return a fresh slice")
	}
}

func TestEmbeddedSet(t *testing.T) {
	t.Parallel()
	const customRole Role = "custom-square"
	files := fstest.MapFS{
		"svg/check.svg":  {Data: []byte(squareSVG)},
		"svg/custom.svg": {Data: []byte(squareSVG)},
	}
	s := NewEmbeddedSet("testset", files, map[Role]string{
		Check:      "check",
		customRole: "custom",
	})
	a1 := s.Resolve(Check)
	if a1 == nil {
		t.Fatal("Resolve(Check) = nil")
	}
	if a2 := s.Resolve(Check); a2 != a1 {
		t.Fatal("Resolve(Check) did not cache asset")
	}
	if s.Resolve(Close) != nil {
		t.Fatal("unmapped built-in role should return nil")
	}
	if s.Resolve(customRole) == nil {
		t.Fatal("Resolve(customRole) = nil")
	}
	if s.Resolve(Role("missing")) != nil {
		t.Fatal("unknown role should return nil")
	}
	if _, err := s.Asset("missing"); err == nil || !strings.HasPrefix(err.Error(), `testset "missing":`) {
		t.Fatalf("Asset(missing) err = %v, want testset prefix", err)
	}
	if s.Icon("check") == nil {
		t.Fatal("Icon(check) = nil")
	}
}

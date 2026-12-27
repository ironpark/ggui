package facet

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/icons"
)

func ink(m *image.RGBA) (n int) {
	for i := 3; i < len(m.Pix); i += 4 {
		n += int(m.Pix[i])
	}
	return n
}

// Every icon draws in every version, inside its grid, at the ends of every
// setting's range too, and no two versions of one are the same.
func TestEveryIconDrawsInEveryStyle(t *testing.T) {
	t.Parallel()
	styles := []Style{Outline, Fill, Duotone}
	for _, s := range styles[:3] {
		styles = append(styles,
			s.Stroke(-1).Corner(-1).Cut(-1).Tone(-1).Shade(-1),
			s.Stroke(99).Corner(99).Cut(99).Tone(99).Shade(99),
			s.Stroke(math.NaN()).Corner(math.NaN()).Cut(math.NaN()))
	}
	if n := len(All()); n < 100 {
		t.Fatalf("%d icons", n)
	}
	for _, i := range All() {
		t.Run(i.Name(), func(t *testing.T) {
			t.Parallel()
			sources := map[string]bool{}
			for n, s := range styles {
				src := i.Source(s)
				if strings.Contains(src, "NaN") || strings.Contains(src, "Inf") {
					t.Fatalf("style %d: %s", n, src)
				}
				if n < 3 {
					sources[src] = true
				}
				// SVG panics if the drawing does not parse.
				m := i.SVG(s).Image(48)
				if ink(m) == 0 {
					t.Errorf("style %d draws nothing", n)
				}
				if n >= 3 {
					continue
				}
				for p := range 48 {
					for _, at := range []image.Point{{p, 0}, {p, 47}, {0, p}, {47, p}} {
						if m.RGBAAt(at.X, at.Y).A != 0 {
							t.Fatalf("version %d reaches the edge of the grid at %v", n, at)
						}
					}
				}
			}
			if i != Minus && len(sources) != 3 {
				t.Errorf("only %d of the 3 versions differ", len(sources))
			}
		})
	}
}

func TestFillCutsMarksOutAndDuotoneShadesAwayFromTheCut(t *testing.T) {
	t.Parallel()
	at := func(s Style, i *Icon, x, y int) uint8 { return i.SVG(s).Image(24).RGBAAt(x, y).A }
	if a := at(Fill, PanelLeft, 9, 12); a > 80 {
		t.Errorf("Fill's divider has alpha %d, want it cut out", a)
	}
	if a := at(Fill, PanelLeft, 15, 12); a != 255 {
		t.Errorf("Fill's surface has alpha %d", a)
	}
	low, high := at(Duotone, Stop, 8, 16), at(Duotone, Stop, 14, 8)
	if low < 80 || low > 100 || high != 0 {
		t.Errorf("Duotone is %d away from the cut and %d by it, want about 89 and 0", low, high)
	}
	if a := at(Duotone.Tone(1).Shade(1), Stop, 14, 8); a != 255 {
		t.Errorf("a full shade has alpha %d", a)
	}
}

func TestSetServesControlsAndFacetIcons(t *testing.T) {
	t.Parallel()
	set := Set(Fill)
	for _, role := range icons.Roles() {
		if set.Resolve(role) == nil {
			t.Errorf("no icon for role %q", role)
		}
	}
	if set.Resolve("nothing") != nil {
		t.Error("an unknown role resolves")
	}
	if set.Resolve("facet/search") != Search.SVG(Fill) {
		t.Error("a facet icon does not follow the Set")
	}
	if Set(Style{}).Resolve(icons.Search) != Search.SVG(Outline) || Search.SVG(Style{}.Corner(0)) != Search.SVG(Outline.Corner(0)) {
		t.Error("the zero Style is not Outline")
	}
	p := ggui.NewProbe(ggui.Provide(icons.SetKey, icons.Set(set), Search.Icon().Alt("Search")), ggui.Sz(40, 40))
	defer p.Close()
	if _, ok := p.Semantics().Find(ggui.RoleImage, "Search"); !ok {
		t.Error("Icon does not draw")
	}
}

func TestNewRefusesATakenName(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("a second search icon does not panic")
		}
	}()
	New("search", func(*Pen) {})
}

func BenchmarkRestyle(b *testing.B) {
	for n := 0; b.Loop(); n++ {
		Settings.SVG(Duotone.Tone(float64(n%1000) / 1000))
	}
}

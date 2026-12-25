package fontsys

import (
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"

	gofont "github.com/ironpark/ggui/internal/third_party/typesetting/font"
	"github.com/ironpark/ggui/internal/third_party/typesetting/fontscan"

	"github.com/ironpark/ggui/internal/third_party/text"
)

// The platforms CI runs on have interface fonts to find: SF on macOS, which
// is variable and so draws every weight, Segoe UI on Windows, and on Linux
// whatever fontconfig matches, when it is installed.
func TestSystemUIFontsAreFound(t *testing.T) {
	switch runtime.GOOS {
	case "darwin", "windows":
	case "linux":
		if _, err := exec.LookPath("fc-match"); err != nil {
			t.Skip("no fontconfig")
		}
	default:
		t.Skip("no interface fonts to look for")
	}
	t.Parallel()
	sans, mono := SystemUI()
	if sans == nil || mono == nil {
		t.Fatalf("interface fonts %v, mono %v: want both found", sans, mono)
	}
	if runtime.GOOS == "darwin" {
		for _, f := range []*Font{sans, mono} {
			if _, axis := f.ForWeight(700); !axis {
				t.Fatal("a macOS interface font has no weight axis")
			}
		}
	}
}

// A collection's other weights join the family, so the Korean fallback
// draws bold.
func TestLoadFamilyTakesACollectionsWeights(t *testing.T) {
	const path = "/System/Library/Fonts/AppleSDGothicNeo.ttc"
	if !fileExists(path) {
		t.Skip("no " + path)
	}
	t.Parallel()
	f := loadFamily([]fontFile{{path: path}})
	if f == nil || len(f.weights) == 0 {
		t.Fatal("the collection loaded no other weights")
	}
	if got, _ := f.ForWeight(700); got.weight != 700 {
		t.Fatalf("bold drew weight %d", got.weight)
	}
}

// The symbols command-line programs print, which interface fonts lack, are
// in a system fallback on macOS: Claude Code's prompt and transcript.
func TestSystemFontsCoverTerminalSymbols(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the symbol fonts are only known to be installed on macOS")
	}
	t.Parallel()
	for _, r := range "❯⏵⏺⎿✳✻" {
		if !slices.ContainsFunc(SystemFonts(), func(f *Font) bool {
			face, ok := f.Source().UnsafeInternal().(*gofont.Face)
			if !ok {
				return false
			}
			_, has := face.NominalGlyph(r)
			return has
		}) {
			t.Errorf("no system fallback has %c %U", r, r)
		}
	}
}

// The italics of the interface fonts are found and are italic, and an
// italic family keeps to italic faces.
func TestSystemItalicFontsAreItalic(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("SF's italics are only known to be installed on macOS")
	}
	t.Parallel()
	sans, mono := SystemItalic()
	if sans == nil || mono == nil {
		t.Fatalf("italic interface font %v, mono %v: want both", sans, mono)
	}
	for _, f := range append([]*Font{sans, mono}, append(sans.weights, mono.weights...)...) {
		if f.Source().Metadata().Style != text.StyleItalic {
			t.Fatal("an italic family holds an upright face")
		}
	}
}

// TestOrderFallbackIndicesMatchesLinearScan verifies that pre-sorted
// orderFallbackIndices selects the exact same best footprint index as a full
// linear scan using the original pairwise better comparison.
func TestOrderFallbackIndicesMatchesLinearScan(t *testing.T) {
	t.Parallel()
	fps := systemIndex()
	if len(fps) == 0 {
		t.Skip("no system font index")
	}
	order := orderFallbackIndices(fps)
	runeLens := make([]int, len(fps))
	for i := range fps {
		runeLens[i] = fps[i].Runes.Len()
	}
	betterRef := func(i, j int) bool {
		a, b := &fps[i], &fps[j]
		if ua, ub := a.Aspect.Style == gofont.StyleNormal, b.Aspect.Style == gofont.StyleNormal; ua != ub {
			return ua
		}
		la, lb := runeLens[i], runeLens[j]
		if ra, rb := fallbackRank(a.Family, la), fallbackRank(b.Family, lb); ra != rb {
			return ra > rb
		}
		if la != lb {
			return la < lb
		}
		if a.Family != b.Family {
			return a.Family < b.Family
		}
		return weightDistance(a.Aspect.Weight) < weightDistance(b.Aspect.Weight)
	}
	pickRef := func(r rune) int {
		best := -1
		for i := range fps {
			fp := &fps[i]
			if !fp.Runes.Contains(r) || fp.Family == "lastresort" || strings.Contains(fp.Family, "emoji") || strings.HasPrefix(fp.Family, ".") {
				continue
			}
			if best < 0 || betterRef(i, best) {
				best = i
			}
		}
		return best
	}
	pickFast := func(r rune) int {
		for _, i := range order {
			if fps[i].Runes.Contains(r) {
				return i
			}
		}
		return -1
	}
	testRunes := []rune{
		'A', 'é', 'Ω', 'Д', 'ש', 'م', 'अ', 'ก', '한', '中', 'あ', 'ア',
		'ა', 'ሀ', 'Ꭰ', 'ᚠ', '𓀀', '❯', '→', '∑', 0x10FFFD,
	}
	for _, r := range testRunes {
		if got, want := pickFast(r), pickRef(r); got != want {
			t.Errorf("rune %U: orderFallbackIndices picked %d (%q), linear better picked %d (%q)",
				r, got, familyAt(fps, got), want, familyAt(fps, want))
		}
	}
}

func familyAt(fps []fontscan.Footprint, i int) string {
	if i < 0 {
		return "<none>"
	}
	return fps[i].Family
}

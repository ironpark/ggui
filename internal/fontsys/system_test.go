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
	serialFontConfig(t)
	if runtime.GOOS != "darwin" {
		t.Skip("SF's italics are only known to be installed on macOS")
	}
	sans, mono := SystemItalic()
	if sans == nil || mono == nil {
		t.Fatalf("italic interface font %v, mono %v: want both", sans, mono)
	}
	fonts := []*Font{sans, mono}
	for _, wf := range sans.weights {
		fonts = append(fonts, wf.font)
	}
	for _, wf := range mono.weights {
		fonts = append(fonts, wf.font)
	}
	for _, f := range fonts {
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

func TestSystemFallbackHandlesNonUprightAndVariantWeightFootprints(t *testing.T) {
	t.Parallel()
	const (
		rItalicOnly   = rune(0xE100)
		rUprightMixed = rune(0xE101)
		rItalicMixed  = rune(0xE102)
		rBoldOnly     = rune(0xE103)
		rRegularOnly  = rune(0xE104)
	)
	mkRunes := func(rs ...rune) fontscan.RuneSet {
		var s fontscan.RuneSet
		for _, r := range rs {
			s.Add(r)
		}
		return s
	}
	fps := []fontscan.Footprint{
		// 0: italic-only family (no upright face at all)
		{
			Location: fontscan.Location{File: "/fake/italic-only.ttf", Index: 0},
			Family:   "italiconly",
			Runes:    mkRunes(rItalicOnly),
			Aspect:   gofont.Aspect{Style: gofont.StyleItalic, Weight: gofont.WeightNormal},
		},
		// 1: mixed family upright face (lacks rItalicMixed)
		{
			Location: fontscan.Location{File: "/fake/mixed-regular.ttf", Index: 0},
			Family:   "mixedfam",
			Runes:    mkRunes(rUprightMixed),
			Aspect:   gofont.Aspect{Style: gofont.StyleNormal, Weight: gofont.WeightNormal},
		},
		// 2: mixed family italic face (covers rItalicMixed)
		{
			Location: fontscan.Location{File: "/fake/mixed-italic.ttf", Index: 0},
			Family:   "mixedfam",
			Runes:    mkRunes(rItalicMixed),
			Aspect:   gofont.Aspect{Style: gofont.StyleItalic, Weight: gofont.WeightNormal},
		},
		// 3: weight-split family upright regular (lacks rBoldOnly)
		{
			Location: fontscan.Location{File: "/fake/weight-regular.ttf", Index: 0},
			Family:   "weightfam",
			Runes:    mkRunes(rRegularOnly),
			Aspect:   gofont.Aspect{Style: gofont.StyleNormal, Weight: gofont.WeightNormal},
		},
		// 4: weight-split family upright bold (covers rBoldOnly)
		{
			Location: fontscan.Location{File: "/fake/weight-bold.ttf", Index: 0},
			Family:   "weightfam",
			Runes:    mkRunes(rBoldOnly),
			Aspect:   gofont.Aspect{Style: gofont.StyleNormal, Weight: gofont.WeightBold},
		},
	}

	// indexedFamily on an italic-only family must return a font instead of nil.
	if got := indexedFamily(fps, "italiconly"); got == nil {
		t.Fatal("indexedFamily(italic-only) = nil, want non-nil Font")
	}

	order := orderFallbackIndices(fps)
	choices := &fallbackChoices{
		families: map[familyStyleKey]cachedFallbackFamily{},
		files:    map[fontFile]*Font{},
		runes:    map[rune]*Font{},
	}

	// 1. Italic-only family returns non-nil fallback (not cached nil/tofu).
	fItalicOnly := selectFallback(fps, order, choices, rItalicOnly)
	if fItalicOnly == nil {
		t.Fatal("selectFallback(rItalicOnly) = nil, want italic font")
	}
	if !fItalicOnly.noFallback.Load() {
		t.Fatal("fallback font did not set noFallback")
	}

	// 2. Mixed family returns upright for rUprightMixed and distinct italic for rItalicMixed.
	fUp := selectFallback(fps, order, choices, rUprightMixed)
	fIt := selectFallback(fps, order, choices, rItalicMixed)
	if fUp == nil || fIt == nil {
		t.Fatalf("mixed family fallbacks: upright=%v italic=%v, want both non-nil", fUp, fIt)
	}
	if fUp == fIt {
		t.Fatal("selectFallback returned the upright font (lacking rItalicMixed) instead of the italic cut")
	}

	// 3. When only Bold covers rBoldOnly while Regular lacks it, selectFallback returns
	// a font whose base face is the Bold cut rather than the Regular face lacking the rune.
	fReg := selectFallback(fps, order, choices, rRegularOnly)
	fBold := selectFallback(fps, order, choices, rBoldOnly)
	if fReg == nil || fBold == nil {
		t.Fatalf("weight-split fallbacks: reg=%v bold=%v, want both non-nil", fReg, fBold)
	}
	if fBold == fReg || fBold.weight != Weight(gofont.WeightBold) {
		t.Fatalf("selectFallback(rBoldOnly) returned weight %d (same as reg=%v), want bold cut", fBold.weight, fBold == fReg)
	}

	// Verify buildFallbackTable matches selectFallback identically on all synthetic cases.
	tbl := buildFallbackTable(fps, order)
	tblChoices := &fallbackChoices{
		families: map[familyStyleKey]cachedFallbackFamily{},
		files:    map[fontFile]*Font{},
		runes:    map[rune]*Font{},
	}
	for _, tc := range []struct {
		r    rune
		want *Font
	}{
		{rItalicOnly, fItalicOnly},
		{rUprightMixed, fUp},
		{rItalicMixed, fIt},
		{rRegularOnly, fReg},
		{rBoldOnly, fBold},
		{0xE199, nil},
		{-1, nil},
		{0x110000, nil},
	} {
		got := tbl.resolve(tblChoices, tc.r)
		if (got == nil) != (tc.want == nil) {
			t.Fatalf("fallbackTable.resolve(%U) = %v, want %v", tc.r, got, tc.want)
		}
		if got != nil && got.weight != tc.want.weight {
			t.Fatalf("fallbackTable.resolve(%U) weight = %d, want %d", tc.r, got.weight, tc.want.weight)
		}
	}
}

// TestFallbackTableMatchesSelectFallback verifies the two-stage priority-merged
// coverage winner table resolves the exact same fallback font as selectFallback
// across a broad set of Unicode code points on the live system font index.
func TestFallbackTableMatchesSelectFallback(t *testing.T) {
	t.Parallel()
	fps := systemIndex()
	if len(fps) == 0 {
		t.Skip("no system font index")
	}
	order := systemFallbackOrder()
	tbl := buildFallbackTable(fps, order)
	if tbl.overflow {
		t.Fatalf("unexpected fallbackTable overflow on system index (%d footprints)", len(fps))
	}
	refChoices := &fallbackChoices{
		families: map[familyStyleKey]cachedFallbackFamily{},
		files:    map[fontFile]*Font{},
		runes:    map[rune]*Font{},
	}
	tblChoices := &fallbackChoices{
		families: map[familyStyleKey]cachedFallbackFamily{},
		files:    map[fontFile]*Font{},
		runes:    map[rune]*Font{},
	}
	// Sweep all BMP code points (step 7) plus SMP/SIP/boundary runes.
	for r := rune(0); r <= 0xFFFF; r += 7 {
		got := tbl.resolve(tblChoices, r)
		want := selectFallback(fps, order, refChoices, r)
		if (got == nil) != (want == nil) {
			t.Fatalf("rune %U: table=%v selectFallback=%v", r, got, want)
		}
		if got != nil && (got.weight != want.weight || len(got.weights) != len(want.weights)) {
			t.Fatalf("rune %U: table=(w=%d,nw=%d) selectFallback=(w=%d,nw=%d)",
				r, got.weight, len(got.weights), want.weight, len(want.weights))
		}
	}
	for _, r := range []rune{
		'A', 'é', 'Ω', 'Д', 'ש', 'م', 'अ', 'ก', '한', '中', 'あ', 'ア',
		'ა', 'ሀ', 'Ꭰ', 'ᚠ', '𓀀', '❯', '→', '∑', 0x1F600, 0x20000, 0x10FFFD, -1, 0x110000,
	} {
		got := SystemFallback(r)
		want := selectFallback(fps, order, refChoices, r)
		if (got == nil) != (want == nil) {
			t.Fatalf("SystemFallback(%U) = %v, selectFallback = %v", r, got, want)
		}
	}
}

func TestSystemFallbackZeroAllocs(t *testing.T) {
	if len(systemIndex()) == 0 {
		t.Skip("no system font index")
	}
	_ = SystemFallback('한')
	_ = SystemFallback(0x10FFFD)
	if allocs := testing.AllocsPerRun(100, func() {
		_ = SystemFallback('한')
		_ = SystemFallback(0x10FFFD)
	}); allocs != 0 {
		t.Fatalf("warm SystemFallback allocated %v times/op, want 0", allocs)
	}
}

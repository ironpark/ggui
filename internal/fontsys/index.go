package fontsys

import (
	"math/bits"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/third_party/typesetting/font"
	"github.com/ironpark/ggui/internal/third_party/typesetting/fontscan"

	"github.com/ironpark/ggui/internal/third_party/text"
)

// systemIndex is the index of the system's fonts that go-text's fontscan
// keeps: each face's family, aspect and the runes it covers. The first scan
// reads every font file and takes seconds; the index is cached on disk, so
// later ones take a fraction of that. Finding a font in it reads no font. A
// browser has no system fonts.
var systemIndex = sync.OnceValue(func() []fontscan.Footprint {
	if runtime.GOOS == "js" {
		return nil
	}
	fps, err := fontscan.SystemFonts(quietLogger{}, "")
	if err != nil {
		return nil
	}
	return fps
})

// quietLogger drops what fontscan warns about: fonts it cannot read are
// left out of the index, which is all ggui needs to know.
type quietLogger struct{}

func (quietLogger) Printf(string, ...any) {}

// systemFamilyFiles returns the upright faces of family among the system's
// fonts, one per file, the one nearest regular weight first; nil when the
// system has no such family.
func systemFamilyFiles(family string) []fontFile {
	return familyFiles(systemIndex(), font.NormalizeFamily(family))
}

// systemFamily returns family among the system's fonts as one Font, nil
// when the system has no such family; see indexedFamily.
func systemFamily(family string) *Font {
	return indexedFamily(systemIndex(), font.NormalizeFamily(family))
}

// indexedFamily returns the upright faces of the normalized family among
// fps as one Font, or its non-upright faces when the family has no upright
// face: the face nearest regular weight, with the faces of other weights as
// its weights; nil when fps has no such face. No font file is read until a
// face is asked about, as the index knows each face's weight.
func indexedFamily(fps []fontscan.Footprint, family string) *Font {
	return indexedFamilyFromFaces(familyFaces(fps, family))
}

func indexedFamilyFromFaces(faces []fontscan.Footprint) *Font {
	var base *Font
	for _, fp := range faces {
		w := Weight(fp.Aspect.Weight)
		if base != nil && (base.weight == w || slices.ContainsFunc(base.weights, func(wf weightFace) bool { return wf.weight == w })) {
			continue
		}
		f := indexedFont(fontFile{path: fp.Location.File, index: int(fp.Location.Index)}, w)
		if base == nil {
			base = f
		} else {
			base.weights = append(base.weights, weightFace{weight: w, font: f})
		}
	}
	return base
}

// familyFaces returns the upright faces of the normalized family among fps,
// or its non-upright faces when no upright face exists, the one nearest
// regular weight first.
func familyFaces(fps []fontscan.Footprint, family string) []fontscan.Footprint {
	if faces := familyFacesStyle(fps, family, font.StyleNormal); len(faces) > 0 {
		return faces
	}
	var faces []fontscan.Footprint
	for _, fp := range fps {
		if fp.Family == family {
			faces = append(faces, fp)
		}
	}
	slices.SortStableFunc(faces, func(a, b fontscan.Footprint) int {
		if a.Aspect.Style != b.Aspect.Style {
			return int(a.Aspect.Style) - int(b.Aspect.Style)
		}
		return weightDistance(a.Aspect.Weight) - weightDistance(b.Aspect.Weight)
	})
	return faces
}

// familyFacesStyle returns the faces of the normalized family matching style
// among fps, the one nearest regular weight first.
func familyFacesStyle(fps []fontscan.Footprint, family string, style font.Style) []fontscan.Footprint {
	var faces []fontscan.Footprint
	for _, fp := range fps {
		if fp.Family == family && fp.Aspect.Style == style {
			faces = append(faces, fp)
		}
	}
	slices.SortStableFunc(faces, func(a, b fontscan.Footprint) int {
		return weightDistance(a.Aspect.Weight) - weightDistance(b.Aspect.Weight)
	})
	return faces
}

// familyFacesStyleIndexed returns the faces of the normalized family matching
// style along with the fps index of the base (first) face.
func familyFacesStyleIndexed(fps []fontscan.Footprint, family string, style font.Style) ([]fontscan.Footprint, int) {
	type item struct {
		idx int
		fp  fontscan.Footprint
	}
	var items []item
	for i, fp := range fps {
		if fp.Family == family && fp.Aspect.Style == style {
			items = append(items, item{idx: i, fp: fp})
		}
	}
	if len(items) == 0 {
		return nil, -1
	}
	slices.SortStableFunc(items, func(a, b item) int {
		return weightDistance(a.fp.Aspect.Weight) - weightDistance(b.fp.Aspect.Weight)
	})
	faces := make([]fontscan.Footprint, len(items))
	for i, it := range items {
		faces[i] = it.fp
	}
	return faces, items[0].idx
}

// familyFiles returns the upright faces of the normalized family among
// fps, one per file, the one nearest regular weight first.
func familyFiles(fps []fontscan.Footprint, family string) []fontFile {
	var files []fontFile
	for _, fp := range familyFaces(fps, family) {
		// A collection is read whole, its other weights with it.
		if !slices.ContainsFunc(files, func(f fontFile) bool { return f.path == fp.Location.File }) {
			files = append(files, fontFile{path: fp.Location.File, index: int(fp.Location.Index)})
		}
	}
	return files
}

func weightDistance(w font.Weight) int {
	return int(max(w-font.WeightNormal, font.WeightNormal-w))
}

type familyStyleKey struct {
	family string
	style  font.Style
}

type cachedFallbackFamily struct {
	font    *Font
	baseIdx int
}

// fallbackChoices are the fonts SystemFallback chose, by normalized family
// and style, and its answer for each rune asked about.
type fallbackChoices struct {
	sync.Mutex
	families map[familyStyleKey]cachedFallbackFamily
	files    map[fontFile]*Font
	runes    map[rune]*Font
}

var systemFallbacks = fallbackChoices{
	families: map[familyStyleKey]cachedFallbackFamily{},
	files:    map[fontFile]*Font{},
	runes:    map[rune]*Font{},
}

// systemFallbackOrder holds the indices into systemIndex of eligible fallback
// footprints, pre-filtered and pre-sorted by fallback priority so that
// SystemFallback can return on the first matching footprint.
var systemFallbackOrder = sync.OnceValue(func() []int {
	return orderFallbackIndices(systemIndex())
})

// orderFallbackIndices filters fps to eligible fallback footprints and returns
// their indices in priority order: upright first, higher fallbackRank first,
// fewer covered runes first, lexicographically earlier family first, and
// weight closest to regular first, preserving original order on ties.
func orderFallbackIndices(fps []fontscan.Footprint) []int {
	type candidate struct {
		idx     int
		upright bool
		rank    int
		runeLen int
		family  string
		wdist   int
	}
	cands := make([]candidate, 0, len(fps))
	for i := range fps {
		fp := &fps[i]
		// A family starting with a dot is private to macOS: its own
		// interface faces, helpers such as .Keyboard, and script faces.
		if fp.Family == "lastresort" || strings.Contains(fp.Family, "emoji") || strings.HasPrefix(fp.Family, ".") {
			continue
		}
		rl := fp.Runes.Len()
		cands = append(cands, candidate{
			idx:     i,
			upright: fp.Aspect.Style == font.StyleNormal,
			rank:    fallbackRank(fp.Family, rl),
			runeLen: rl,
			family:  fp.Family,
			wdist:   weightDistance(fp.Aspect.Weight),
		})
	}
	slices.SortStableFunc(cands, func(a, b candidate) int {
		if a.upright != b.upright {
			if a.upright {
				return -1
			}
			return 1
		}
		if a.rank != b.rank {
			return b.rank - a.rank
		}
		if a.runeLen != b.runeLen {
			return a.runeLen - b.runeLen
		}
		if a.family != b.family {
			return strings.Compare(a.family, b.family)
		}
		return a.wdist - b.wdist
	})
	order := make([]int, len(cands))
	for i, c := range cands {
		order[i] = c.idx
	}
	return order
}

const (
	fbUnicodeBlocks = 0x110000 >> 6 // 17,408 64-rune blocks covering U+0000..U+10FFFF
	fbUniformBit    = uint16(0x8000)
	fbMaxOutcomes   = 0x7FFE
)

type fallbackOutcome struct {
	font     atomic.Pointer[Font]
	fpIdx    int32
	isFamily bool
}

// fallbackTable is a compact, read-only two-stage priority-merged coverage
// winner table built once from (systemIndex(), systemFallbackOrder()).
// Every Unicode code point resolves in 1-2 flat array loads + 1 atomic load
// with zero locks and zero allocations in steady state.
type fallbackTable struct {
	fps      []fontscan.Footprint
	stage1   [fbUnicodeBlocks]uint16 // 0=none, bit15=uniform(outcomeID), else 1-based stage2 block idx
	stage2   []uint16                // deduplicated 64-rune mixed blocks of 1-based outcomeIDs
	outcomes []fallbackOutcome       // indexed by outcomeID - 1
	overflow bool                    // set only if >32766 distinct outcomes
}

var systemFallbackTable = sync.OnceValue(func() *fallbackTable {
	return buildFallbackTable(systemIndex(), systemFallbackOrder())
})

func buildFallbackTable(fps []fontscan.Footprint, order []int) *fallbackTable {
	t := &fallbackTable{fps: fps}
	if len(fps) == 0 || len(order) == 0 {
		return t
	}

	type baseEntry struct {
		idx   int
		wdist int
	}
	familyBase := make(map[familyStyleKey]baseEntry, len(fps)/2+1)
	for i := range fps {
		fp := &fps[i]
		key := familyStyleKey{family: fp.Family, style: fp.Aspect.Style}
		wd := weightDistance(fp.Aspect.Weight)
		if cur, ok := familyBase[key]; !ok || wd < cur.wdist {
			familyBase[key] = baseEntry{idx: i, wdist: wd}
		}
	}

	type pageAccum struct {
		claimed [8]uint32
		winners [256]uint16
	}
	var pageIdx [0x1100]uint16
	var pages []pageAccum

	famOutcomeID := make(map[familyStyleKey]uint16, 128)
	fileOutcomeID := make(map[fontFile]uint16, 64)

	allocOutcome := func(fpIdx int, isFamily bool) (uint16, bool) {
		if len(t.outcomes) >= fbMaxOutcomes {
			t.overflow = true
			return 0, false
		}
		t.outcomes = append(t.outcomes, fallbackOutcome{
			fpIdx:    int32(fpIdx),
			isFamily: isFamily,
		})
		return uint16(len(t.outcomes)), true
	}

	for _, idx := range order {
		if t.overflow {
			return t
		}
		fp := &fps[idx]
		key := familyStyleKey{family: fp.Family, style: fp.Aspect.Style}
		baseIdx := familyBase[key].idx
		sameAsBase := baseIdx == idx

		var famID, fileID uint16
		getFamID := func() (uint16, bool) {
			if famID != 0 {
				return famID, true
			}
			if id, ok := famOutcomeID[key]; ok {
				famID = id
				return id, true
			}
			id, ok := allocOutcome(idx, true)
			if !ok {
				return 0, false
			}
			famOutcomeID[key] = id
			famID = id
			return id, true
		}
		getFileID := func() (uint16, bool) {
			if fileID != 0 {
				return fileID, true
			}
			file := fontFile{path: fp.Location.File, index: int(fp.Location.Index)}
			if id, ok := fileOutcomeID[file]; ok {
				fileID = id
				return id, true
			}
			id, ok := allocOutcome(idx, false)
			if !ok {
				return 0, false
			}
			fileOutcomeID[file] = id
			fileID = id
			return id, true
		}

		fp.Runes.ForEachPage(func(ref uint16, set [8]uint32) {
			if t.overflow || ref >= 0x1100 {
				return
			}
			pIdx := pageIdx[ref]
			var pa *pageAccum
			if pIdx != 0 {
				pa = &pages[pIdx-1]
			}
			for w := range 8 {
				var newly uint32
				if pa != nil {
					newly = set[w] &^ pa.claimed[w]
				} else {
					newly = set[w]
				}
				if newly == 0 {
					continue
				}
				if pa == nil {
					pages = append(pages, pageAccum{})
					pIdx = uint16(len(pages))
					pageIdx[ref] = pIdx
					pa = &pages[pIdx-1]
				}
				pa.claimed[w] |= newly
				if sameAsBase {
					id, ok := getFamID()
					if !ok {
						return
					}
					for newly != 0 {
						b := bits.TrailingZeros32(newly)
						newly &= newly - 1
						pa.winners[(w<<5)|b] = id
					}
				} else {
					baseRunes := fps[baseIdx].Runes
					for newly != 0 {
						b := bits.TrailingZeros32(newly)
						newly &= newly - 1
						off := (w << 5) | b
						r := rune(ref)<<8 | rune(off)
						var id uint16
						var ok bool
						if baseRunes.Contains(r) {
							id, ok = getFamID()
						} else {
							id, ok = getFileID()
						}
						if !ok {
							return
						}
						pa.winners[off] = id
					}
				}
			}
		})
	}

	if t.overflow {
		return t
	}

	blockMap := make(map[[64]uint16]uint16, len(pages))
	for ref := range 0x1100 {
		pIdx := pageIdx[ref]
		if pIdx == 0 {
			continue
		}
		pa := &pages[pIdx-1]
		for q := range 4 {
			blk := (*[64]uint16)(pa.winners[q*64 : (q+1)*64])
			v0 := blk[0]
			uniform := true
			for k := 1; k < 64; k++ {
				if blk[k] != v0 {
					uniform = false
					break
				}
			}
			if uniform {
				if v0 != 0 {
					t.stage1[ref*4+q] = fbUniformBit | v0
				}
				continue
			}
			bIdx, ok := blockMap[*blk]
			if !ok {
				bIdx = uint16(len(t.stage2)/64 + 1)
				t.stage2 = append(t.stage2, blk[:]...)
				blockMap[*blk] = bIdx
			}
			t.stage1[ref*4+q] = bIdx
		}
	}
	return t
}

func (t *fallbackTable) lookupID(r rune) uint16 {
	if uint32(r) > 0x10FFFF {
		return 0
	}
	e := t.stage1[uint32(r)>>6]
	if e == 0 {
		return 0
	}
	if e&fbUniformBit != 0 {
		return e &^ fbUniformBit
	}
	return t.stage2[int(e-1)*64+int(r&63)]
}

func (t *fallbackTable) resolve(s *fallbackChoices, r rune) *Font {
	id := t.lookupID(r)
	if id == 0 {
		return nil
	}
	out := &t.outcomes[id-1]
	if f := out.font.Load(); f != nil {
		return f
	}
	return t.materialize(s, out)
}

func (t *fallbackTable) materialize(s *fallbackChoices, out *fallbackOutcome) *Font {
	s.Lock()
	defer s.Unlock()
	if f := out.font.Load(); f != nil {
		return f
	}
	fp := &t.fps[out.fpIdx]
	var f *Font
	if out.isFamily {
		key := familyStyleKey{family: fp.Family, style: fp.Aspect.Style}
		cf, ok := s.families[key]
		if !ok {
			faces, baseIdx := familyFacesStyleIndexed(t.fps, fp.Family, fp.Aspect.Style)
			if fam := indexedFamilyFromFaces(faces); fam != nil {
				fam.noFallback.Store(true)
				cf = cachedFallbackFamily{font: fam, baseIdx: baseIdx}
			} else {
				cf = cachedFallbackFamily{baseIdx: -1}
			}
			s.families[key] = cf
		}
		f = cf.font
	} else {
		file := fontFile{path: fp.Location.File, index: int(fp.Location.Index)}
		var ok bool
		if f, ok = s.files[file]; !ok {
			f = indexedFont(file, Weight(fp.Aspect.Weight))
			f.noFallback.Store(true)
			s.files[file] = f
		}
	}
	if f != nil {
		out.font.Store(f)
	}
	return f
}

// SystemFallback returns a system font that has r, for text whose fonts
// lack it, or nil if none has. Of the fonts that have r it prefers an
// upright one, then one that reads as interface text (see fallbackRank),
// then the one covering the fewest runes, so that a font made for r's
// script wins over a font covering all of Unicode, which is also large to
// load. Placeholder fonts, emoji fonts, which have their own place, and
// fonts private to the platform are never chosen.
func SystemFallback(r rune) *Font {
	t := systemFallbackTable()
	if t.overflow {
		return selectFallback(systemIndex(), systemFallbackOrder(), &systemFallbacks, r)
	}
	return t.resolve(&systemFallbacks, r)
}

func selectFallback(fps []fontscan.Footprint, order []int, s *fallbackChoices, r rune) *Font {
	s.Lock()
	defer s.Unlock()
	if f, ok := s.runes[r]; ok {
		return f
	}
	best := -1
	for _, i := range order {
		if fps[i].Runes.Contains(r) {
			best = i
			break
		}
	}
	var f *Font
	if best >= 0 {
		fp := &fps[best]
		key := familyStyleKey{family: fp.Family, style: fp.Aspect.Style}
		cf, ok := s.families[key]
		if !ok {
			faces, baseIdx := familyFacesStyleIndexed(fps, fp.Family, fp.Aspect.Style)
			if fam := indexedFamilyFromFaces(faces); fam != nil {
				fam.noFallback.Store(true)
				cf = cachedFallbackFamily{font: fam, baseIdx: baseIdx}
			} else {
				cf = cachedFallbackFamily{baseIdx: -1}
			}
			s.families[key] = cf
		}
		if cf.font != nil && cf.baseIdx >= 0 && fps[cf.baseIdx].Runes.Contains(r) {
			f = cf.font
		} else {
			// The family's nearest-regular face lacks r (for example, only a
			// bold or variant cut covers it); return the matched face directly
			// so default-weight lookups resolve a face containing r.
			file := fontFile{path: fp.Location.File, index: int(fp.Location.Index)}
			if f, ok = s.files[file]; !ok {
				f = indexedFont(file, Weight(fp.Aspect.Weight))
				f.noFallback.Store(true)
				s.files[file] = f
			}
		}
	}
	s.runes[r] = f
	return f
}

// panUnicodeRunes is the coverage past which a font is taken to cover all
// of Unicode thinly, as Arial Unicode MS does with 38,000 runes in 22 MB:
// a font for one script, even CJK, holds fewer.
const panUnicodeRunes = 30000

// fallbackRank ranks a font of the normalized family covering runes runes
// as a fallback for interface text, higher first: the platform's own text
// family, then one made for interface text, then any other, then one whose
// name says it is serif, calligraphic, a symbol font or a variant such as a
// narrow or rounded cut, and one covering all of Unicode last. It goes by
// the name, since the index holds no font's classification.
func fallbackRank(family string, runes int) int {
	if runes > panUnicodeRunes {
		return -2
	}
	if slices.Contains(platformTextFamilies, family) {
		return 2
	}
	for _, word := range []string{
		"serif", "mincho", "myungjo", "batang", "song", "ming", "kai", "thuluth", "corsiva", "script",
		"symbol", "math", "size", "variants", "dingbat", "webdings", "wingdings", "braille", "brush",
		"hand", "chalk", "marker", "diwan", "farisi", "mishafi", "nastaliq", "chancery", "fraktur",
		"comic", "rounded", "narrow", "condensed", "compressed", "black", "mono",
	} {
		if strings.Contains(family, word) && !strings.Contains(family, "sans") {
			return -1
		}
	}
	for _, word := range []string{
		"sans", "gothic", "sangam", "kohinoor", "geeza", "arial", "helvetica", "verdana", "tahoma",
		"segoe", "dejavu", "liberation", "roboto", "hiragino", "pingfang", "thonburi", "ui",
	} {
		if strings.Contains(family, word) {
			return 1
		}
	}
	return 0
}

// platformTextFamilies are the normalized families each platform sets text
// in, which cover the scripts written with Latin letters, Greek and
// Cyrillic, and many symbols.
var platformTextFamilies = func() []string {
	var names []string
	switch runtime.GOOS {
	case "darwin":
		names = []string{"Helvetica Neue", "Helvetica", "Arial"}
	case "windows":
		names = []string{"Segoe UI", "Arial"}
	default:
		names = []string{"Noto Sans", "DejaVu Sans", "Liberation Sans"}
	}
	for i, n := range names {
		names[i] = font.NormalizeFamily(n)
	}
	return names
}()

// systemFallbackFace returns a FallbackFace that draws, at size and
// weight and with spacing after each letter, what the faces before it
// lack with SystemFallback's fonts, and what no font has with last.
func systemFallbackFace(size float64, weight Weight, spacing, slant float64, last text.Face) text.Face {
	return text.NewFallbackFace(func(r rune) text.Face {
		if f := SystemFallback(r); f != nil {
			return f.slantedFaceFor(size, weight, spacing, slant, nil)
		}
		return nil
	}, last)
}

package unicodeprop_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/grapheme"
	"github.com/ironpark/ggui/internal/third_party/typesetting/segmenter"
	"github.com/ironpark/ggui/internal/unicodeprop"
)

// --- Reference parser for unicodedata + emojiprops_data (exhaustive 0..0x10FFFF parity) ---

type ucdRefFile struct {
	u8     map[string][]uint8
	u16    map[string][]uint16
	funcs  map[string]*ast.FuncDecl
	consts map[string]uint64
}

func parseUCDRef(tb testing.TB, path string) *ucdRefFile {
	tb.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		tb.Fatalf("parse %s: %v", path, err)
	}
	u := &ucdRefFile{
		u8:     make(map[string][]uint8),
		u16:    make(map[string][]uint16),
		funcs:  make(map[string]*ast.FuncDecl),
		consts: make(map[string]uint64),
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.CONST:
				var last ast.Expr
				for iotaVal, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					if len(vs.Values) > 0 {
						last = vs.Values[0]
					}
					if last != nil {
						u.consts[vs.Names[0].Name] = evalRefConst(tb, last, uint64(iotaVal))
					}
				}
			case token.VAR:
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					name := vs.Names[0].Name
					cl, ok := vs.Values[0].(*ast.CompositeLit)
					if !ok {
						continue
					}
					at, ok := cl.Type.(*ast.ArrayType)
					if !ok {
						continue
					}
					ident, ok := at.Elt.(*ast.Ident)
					if !ok {
						continue
					}
					switch ident.Name {
					case "uint8":
						arr := make([]uint8, len(cl.Elts))
						for i, e := range cl.Elts {
							v, _ := strconv.ParseUint(e.(*ast.BasicLit).Value, 0, 8)
							arr[i] = uint8(v)
						}
						u.u8[name] = arr
					case "uint16":
						arr := make([]uint16, len(cl.Elts))
						for i, e := range cl.Elts {
							v, _ := strconv.ParseUint(e.(*ast.BasicLit).Value, 0, 16)
							arr[i] = uint16(v)
						}
						u.u16[name] = arr
					}
				}
			}
		case *ast.FuncDecl:
			u.funcs[d.Name.Name] = d
		}
	}
	return u
}

func evalRefConst(tb testing.TB, e ast.Expr, iotaVal uint64) uint64 {
	switch x := e.(type) {
	case *ast.Ident:
		if x.Name == "iota" {
			return iotaVal
		}
		tb.Fatalf("unexpected const ident %q", x.Name)
	case *ast.BasicLit:
		v, err := strconv.ParseUint(x.Value, 0, 64)
		if err != nil {
			tb.Fatal(err)
		}
		return v
	case *ast.BinaryExpr:
		if x.Op == token.SHL {
			return evalRefConst(tb, x.X, iotaVal) << evalRefConst(tb, x.Y, iotaVal)
		}
		tb.Fatalf("unexpected const op %v", x.Op)
	default:
		tb.Fatalf("unexpected const expr %T", e)
	}
	return 0
}

type refVal struct {
	i   int64
	b   bool
	u8  []uint8
	u16 []uint16
}

func (u *ucdRefFile) evalExpr(e ast.Expr, argName string, argVal int64, subA []uint8, subI int64) refVal {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return u.evalExpr(x.X, argName, argVal, subA, subI)
	case *ast.BasicLit:
		v, _ := strconv.ParseInt(x.Value, 0, 64)
		return refVal{i: v}
	case *ast.Ident:
		switch x.Name {
		case argName:
			return refVal{i: argVal}
		case "a":
			if subA != nil {
				return refVal{u8: subA}
			}
		case "i":
			if subA != nil {
				return refVal{i: subI}
			}
		}
		if a, ok := u.u8[x.Name]; ok {
			return refVal{u8: a}
		}
		return refVal{u16: u.u16[x.Name]}
	case *ast.BinaryExpr:
		l := u.evalExpr(x.X, argName, argVal, subA, subI)
		r := u.evalExpr(x.Y, argName, argVal, subA, subI)
		switch x.Op {
		case token.ADD:
			return refVal{i: l.i + r.i}
		case token.SUB:
			return refVal{i: l.i - r.i}
		case token.SHL:
			return refVal{i: l.i << uint(r.i)}
		case token.SHR:
			return refVal{i: l.i >> uint(r.i)}
		case token.AND:
			return refVal{i: l.i & r.i}
		case token.LEQ:
			return refVal{b: l.i <= r.i}
		case token.LSS:
			return refVal{b: l.i < r.i}
		case token.LAND:
			return refVal{b: l.b && r.b}
		}
	case *ast.IndexExpr:
		a := u.evalExpr(x.X, argName, argVal, subA, subI)
		idx := u.evalExpr(x.Index, argName, argVal, subA, subI).i
		if a.u8 != nil {
			return refVal{i: int64(a.u8[idx])}
		}
		return refVal{i: int64(a.u16[idx])}
	case *ast.SliceExpr:
		a := u.evalExpr(x.X, argName, argVal, subA, subI)
		lo := int64(0)
		if x.Low != nil {
			lo = u.evalExpr(x.Low, argName, argVal, subA, subI).i
		}
		if a.u8 != nil {
			return refVal{u8: a.u8[lo:]}
		}
		return refVal{u16: a.u16[lo:]}
	case *ast.CallExpr:
		fn := x.Fun.(*ast.Ident).Name
		if fn == "int" {
			return u.evalExpr(x.Args[0], argName, argVal, subA, subI)
		}
		fd := u.funcs[fn]
		ca := u.evalExpr(x.Args[0], argName, argVal, subA, subI).u8
		ci := u.evalExpr(x.Args[1], argName, argVal, subA, subI).i
		return u.execBlock(fd.Body, argName, argVal, ca, ci)
	}
	panic("unhandled AST node")
}

func (u *ucdRefFile) execBlock(b *ast.BlockStmt, argName string, argVal int64, subA []uint8, subI int64) refVal {
	for _, st := range b.List {
		switch s := st.(type) {
		case *ast.ReturnStmt:
			return u.evalExpr(s.Results[0], argName, argVal, subA, subI)
		case *ast.IfStmt:
			if u.evalExpr(s.Cond, argName, argVal, subA, subI).b {
				return u.execBlock(s.Body, argName, argVal, subA, subI)
			}
			if s.Else != nil {
				return u.execBlock(s.Else.(*ast.BlockStmt), argName, argVal, subA, subI)
			}
		}
	}
	panic("no return")
}

func (u *ucdRefFile) lookup(fnName string, r rune) uint8 {
	fd := u.funcs[fnName]
	paramName := fd.Type.Params.List[0].Names[0].Name
	return uint8(u.execBlock(fd.Body, paramName, int64(r), nil, 0).i)
}

func bitmaskNames(consts map[string]uint64) []string {
	maxIdx := 0
	for _, m := range consts {
		for bit := 0; bit < 64; bit++ {
			if m == uint64(1)<<bit && bit+1 > maxIdx {
				maxIdx = bit + 1
			}
		}
	}
	out := make([]string, maxIdx+1)
	for name, m := range consts {
		for bit := 0; bit < 64; bit++ {
			if m == uint64(1)<<bit {
				out[bit+1] = name
			}
		}
	}
	return out
}

func parseEmojiRefRanges(tb testing.TB, path string) (codepoints, presentation [][2]rune) {
	tb.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		tb.Fatalf("parse %s: %v", path, err)
	}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			cl, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			var out [][2]rune
			for _, e := range cl.Elts {
				pair := e.(*ast.CompositeLit)
				lo, _ := strconv.ParseInt(pair.Elts[0].(*ast.BasicLit).Value, 0, 32)
				hi, _ := strconv.ParseInt(pair.Elts[1].(*ast.BasicLit).Value, 0, 32)
				out = append(out, [2]rune{rune(lo), rune(hi)})
			}
			switch vs.Names[0].Name {
			case "codepoints":
				codepoints = out
			case "presentation":
				presentation = out
			}
		}
	}
	return codepoints, presentation
}

// Reference line break implementation matching internal/textlayout/linebreak.go.
func isHangulRef(r rune) bool {
	return r >= 0xAC00 && r <= 0xD7A3 || r >= 0x1100 && r <= 0x11FF || r >= 0x3130 && r <= 0x318F ||
		r >= 0xA960 && r <= 0xA97F || r >= 0xD7B0 && r <= 0xD7FF
}

func findLineBreaksRef(p string, keepAll bool) []int {
	if len(p) == 0 {
		return []int{0}
	}
	runes := make([]rune, 0, len(p))
	offsets := make([]int, 0, len(p)+1)
	for i := 0; i < len(p); {
		r, n := utf8.DecodeRuneInString(p[i:])
		runes = append(runes, r)
		offsets = append(offsets, i)
		i += n
	}
	offsets = append(offsets, len(p))

	var seg segmenter.Segmenter
	seg.Init(runes)
	var breaks []int
	var gbounds []int
	gi := 0
	for it := seg.LineIterator(); it.Next(); {
		l := it.Line()
		end := l.Offset + len(l.Text)
		if keepAll && end < len(runes) && isHangulRef(runes[end-1]) && isHangulRef(runes[end]) {
			continue
		}
		if b := offsets[end]; b < len(p) {
			if !(b > 0 && p[b-1] < utf8.RuneSelf && p[b] < utf8.RuneSelf && !(p[b-1] == '\r' && p[b] == '\n')) {
				if gbounds == nil {
					gbounds = grapheme.AppendBounds(nil, p)
				}
				for gi < len(gbounds) && gbounds[gi] < b {
					gi++
				}
				if gi >= len(gbounds) || gbounds[gi] != b {
					continue
				}
			}
		}
		breaks = append(breaks, offsets[end])
	}
	if len(breaks) == 0 || breaks[len(breaks)-1] != len(p) {
		breaks = append(breaks, len(p))
	}
	return breaks
}

// TestExhaustiveAllCodepointsParity verifies 100% codepoint-for-codepoint
// parity across all 1,114,112 Unicode code points (U+0000..U+10FFFF) plus
// out-of-range runes against the vendored unicodedata and emojiprops tables.
func TestExhaustiveAllCodepointsParity(t *testing.T) {
	t.Parallel()
	ucdDir := filepath.Join("..", "third_party", "typesetting", "internal", "unicodedata")
	gbF := parseUCDRef(t, filepath.Join(ucdDir, "grapheme_break.go"))
	lbF := parseUCDRef(t, filepath.Join(ucdDir, "line_break.go"))
	emF := parseUCDRef(t, filepath.Join(ucdDir, "emojis.go"))
	icbF := parseUCDRef(t, filepath.Join(ucdDir, "indic_conjunct_break.go"))
	eawF := parseUCDRef(t, filepath.Join(ucdDir, "east_asian_width.go"))
	gcF := parseUCDRef(t, filepath.Join(ucdDir, "general_category.go"))

	cpRanges, presRanges := parseEmojiRefRanges(t, filepath.Join("..", "fontsys", "emojiprops_data_test.go"))
	isCP := make([]bool, 0x110000)
	isPres := make([]bool, 0x110000)
	for _, p := range cpRanges {
		for r := p[0]; r <= p[1]; r++ {
			isCP[r] = true
		}
	}
	for _, p := range presRanges {
		for r := p[0]; r <= p[1]; r++ {
			isPres[r] = true
		}
	}

	gbNames := bitmaskNames(gbF.consts)
	lbNames := bitmaskNames(lbF.consts)
	icbNames := bitmaskNames(icbF.consts)
	gcUnassigned := uint8(gcF.consts["Unassigned"])
	gcMc := uint8(gcF.consts["Mc"])
	gcMn := uint8(gcF.consts["Mn"])
	gcPf := uint8(gcF.consts["Pf"])
	gcPi := uint8(gcF.consts["Pi"])

	wantGB := map[string]unicodeprop.GCB{
		"":                      unicodeprop.GCBOther,
		"GB_CR":                 unicodeprop.GCBCR,
		"GB_Control":            unicodeprop.GCBControl,
		"GB_Extend":             unicodeprop.GCBExtend,
		"GB_L":                  unicodeprop.GCBL,
		"GB_LF":                 unicodeprop.GCBLF,
		"GB_LV":                 unicodeprop.GCBLV,
		"GB_LVT":                unicodeprop.GCBLVT,
		"GB_Prepend":            unicodeprop.GCBPrepend,
		"GB_Regional_Indicator": unicodeprop.GCBRegionalIndicator,
		"GB_SpacingMark":        unicodeprop.GCBSpacingMark,
		"GB_T":                  unicodeprop.GCBT,
		"GB_V":                  unicodeprop.GCBV,
		"GB_ZWJ":                unicodeprop.GCBZWJ,
	}
	wantICB := map[string]unicodeprop.InCB{
		"":             unicodeprop.InCBNone,
		"ICBLinker":    unicodeprop.InCBLinker,
		"ICBConsonant": unicodeprop.InCBConsonant,
		"ICBExtend":    unicodeprop.InCBExtend,
	}
	wantLB := map[string]unicodeprop.LB{
		"LB_AK":  unicodeprop.LBAK,
		"LB_AL":  unicodeprop.LBAL,
		"LB_AP":  unicodeprop.LBAP,
		"LB_AS":  unicodeprop.LBAS,
		"LB_B2":  unicodeprop.LBB2,
		"LB_BA":  unicodeprop.LBBA,
		"LB_BB":  unicodeprop.LBBB,
		"LB_BK":  unicodeprop.LBBK,
		"LB_CB":  unicodeprop.LBCB,
		"LB_CL":  unicodeprop.LBCL,
		"LB_CM":  unicodeprop.LBCM,
		"LB_CP":  unicodeprop.LBCP,
		"LB_CR":  unicodeprop.LBCR,
		"LB_EB":  unicodeprop.LBEB,
		"LB_EM":  unicodeprop.LBEM,
		"LB_EX":  unicodeprop.LBEX,
		"LB_GL":  unicodeprop.LBGL,
		"LB_H2":  unicodeprop.LBH2,
		"LB_H3":  unicodeprop.LBH3,
		"LB_HH":  unicodeprop.LBHH,
		"LB_HL":  unicodeprop.LBHL,
		"LB_HY":  unicodeprop.LBHY,
		"LB_ID":  unicodeprop.LBID,
		"LB_IN":  unicodeprop.LBIN,
		"LB_IS":  unicodeprop.LBIS,
		"LB_JL":  unicodeprop.LBJL,
		"LB_JT":  unicodeprop.LBJT,
		"LB_JV":  unicodeprop.LBJV,
		"LB_LF":  unicodeprop.LBLF,
		"LB_NL":  unicodeprop.LBNL,
		"LB_NS":  unicodeprop.LBNS,
		"LB_NU":  unicodeprop.LBNU,
		"LB_OP":  unicodeprop.LBOP,
		"LB_PO":  unicodeprop.LBPO,
		"LB_PR":  unicodeprop.LBPR,
		"LB_QU":  unicodeprop.LBQU,
		"LB_RI":  unicodeprop.LBRI,
		"LB_SP":  unicodeprop.LBSP,
		"LB_SY":  unicodeprop.LBSY,
		"LB_VF":  unicodeprop.LBVF,
		"LB_VI":  unicodeprop.LBVI,
		"LB_WJ":  unicodeprop.LBWJ,
		"LB_ZW":  unicodeprop.LBZW,
		"LB_ZWJ": unicodeprop.LBZWJ,
	}

	for r := rune(0); r <= 0x10FFFF; r++ {
		p := unicodeprop.Lookup(r)

		rawGB := gbF.lookup("gbLookup", r)
		rawLB := lbF.lookup("lbLookup", r)
		extPict := emF.lookup("emojiLookup", r) == 1
		rawICB := icbF.lookup("indicCBLookup", r)
		largeEA := eawF.lookup("eastAsianWidthLookup", r) == 1
		gc := gcF.lookup("gcLookup", r)

		if got, want := p.GCB(), wantGB[gbNames[rawGB]]; got != want {
			t.Fatalf("U+%04X GCB = %d, want %d (%s)", r, got, want, gbNames[rawGB])
		}

		// Compute LB1-resolved wantLB.
		var wLB unicodeprop.LB
		lbName := lbNames[rawLB]
		switch lbName {
		case "", "LB_AI", "LB_SG":
			wLB = unicodeprop.LBAL
		case "LB_SA":
			if gc == gcMn || gc == gcMc {
				wLB = unicodeprop.LBCM
			} else {
				wLB = unicodeprop.LBAL
			}
		case "LB_CJ":
			wLB = unicodeprop.LBNS
		default:
			wLB = wantLB[lbName]
		}
		if got := p.LB(); got != wLB {
			t.Fatalf("U+%04X LB = %d, want %d (raw=%s gc=%d)", r, got, wLB, lbName, gc)
		}
		if got, want := p.InCB(), wantICB[icbNames[rawICB]]; got != want {
			t.Fatalf("U+%04X InCB = %d, want %d", r, got, want)
		}
		if got := p.IsExtendedPictographic(); got != extPict {
			t.Fatalf("U+%04X ExtPict = %v, want %v", r, got, extPict)
		}
		if got := p.IsLargeEastAsian(); got != largeEA {
			t.Fatalf("U+%04X LargeEA = %v, want %v", r, got, largeEA)
		}
		if got, want := p.IsInitialQuote(), lbName == "LB_QU" && gc == gcPi; got != want {
			t.Fatalf("U+%04X IsInitialQuote = %v, want %v", r, got, want)
		}
		if got, want := p.IsFinalQuote(), lbName == "LB_QU" && gc == gcPf; got != want {
			t.Fatalf("U+%04X IsFinalQuote = %v, want %v", r, got, want)
		}
		if got, want := p.IsUnassignedExtendedPictographic(), extPict && gc == gcUnassigned; got != want {
			t.Fatalf("U+%04X IsUnassignedExtPict = %v, want %v", r, got, want)
		}
		if got := p.IsEmojiCapable(); got != isCP[r] || unicodeprop.IsEmojiCapable(r) != isCP[r] {
			t.Fatalf("U+%04X IsEmojiCapable = %v, want %v", r, got, isCP[r])
		}
		if got := p.HasEmojiPresentation(); got != isPres[r] || unicodeprop.HasEmojiPresentation(r) != isPres[r] {
			t.Fatalf("U+%04X HasEmojiPresentation = %v, want %v", r, got, isPres[r])
		}
	}

	// Out-of-range / negative runes return zero Props cleanly.
	for _, r := range []rune{-1, -42, -1 << 30, 0x110000, 0x110001, 0x7FFFFFFF} {
		if got := unicodeprop.Lookup(r); got != 0 {
			t.Fatalf("Lookup(%d) = %#04x, want 0", r, got)
		}
	}
}

func TestEmojiParityWithFontsys(t *testing.T) {
	t.Parallel()
	clusters := []string{
		"", "a", "😀", "©", "©\ufe0f", "😀\ufe0e", "1\ufe0f\u20e3", "#\u20e3", "*\ufe0f\u20e3",
		"a\u20e3", "1\ufe0e\u20e3", "❤", "❤\ufe0f", "❤\ufe0e", "a\ufe0f",
		"\U0001F44D\U0001F3FD", "\U0001F1F0\U0001F1F7",
		"\U0001F468\u200d\U0001F469\u200d\U0001F467",
		"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F",
		"⌚", "™\ufe0f", "\xe2", "\xff\ufe0f", "한", "\u20e3", "\ufe0f", "\ufe0e",
		"\xef\xb8\x8f", "\xef\xb8\x8e", "\xe2\x83\xa3",
	}
	for _, s := range clusters {
		if got, want := unicodeprop.IsEmojiCluster(s), fontsys.IsEmojiCluster(s); got != want {
			t.Errorf("IsEmojiCluster(%q) = %v, want %v", s, got, want)
		}
		if got, want := unicodeprop.MayHoldEmoji(s), fontsys.MayHoldEmoji(s); got != want {
			t.Errorf("MayHoldEmoji(%q) = %v, want %v", s, got, want)
		}
	}

	// Exhaustive SWAR lane test across all 256 byte values at lanes 0..7.
	for _, fill := range []byte{'a', 0xEA, 0xEE, 0x80} {
		for lane := range 8 {
			for bv := range 256 {
				var buf [16]byte
				for k := range buf {
					buf[k] = fill
				}
				buf[lane] = byte(bv)
				for _, n := range []int{lane + 1, 8, 9, 15, 16} {
					s := string(buf[:n])
					if got, want := unicodeprop.MayHoldEmoji(s), fontsys.MayHoldEmoji(s); got != want {
						t.Fatalf("fill=%#02x lane=%d byte=%#02x len=%d: MayHoldEmoji=%v, want %v", fill, lane, bv, n, got, want)
					}
				}
			}
		}
	}
}

func TestGraphemeCanonicalCases(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		s    string
		want []string
	}{
		{"empty", "", nil},
		{"ascii", "abc", []string{"a", "b", "c"}},
		{"text variation selector", "❤\ufe0ex", []string{"❤\ufe0e", "x"}},
		{"ideographic variation selector", "葛\U000E0100x", []string{"葛\U000E0100", "x"}},
		{"skin tone", "\U0001F44D\U0001F3FDx", []string{"\U0001F44D\U0001F3FD", "x"}},
		{"tag flag", "\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007Fx",
			[]string{"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F", "x"}},
		{"zero-width non-joiner", "a\u200cb", []string{"a\u200c", "b"}},
		{"conjoining jamo", "각가", []string{"각", "가"}},
		{"keycap", "1\ufe0f\u20e3#", []string{"1\ufe0f\u20e3", "#"}},
		{"lone regional indicator", "\U0001F1F0x", []string{"\U0001F1F0", "x"}},
		{"odd regional indicators", "\U0001F1F0\U0001F1F7\U0001F1FA", []string{"\U0001F1F0\U0001F1F7", "\U0001F1FA"}},
		{"four regional indicators", "\U0001F1F0\U0001F1F7\U0001F1FA\U0001F1F8", []string{"\U0001F1F0\U0001F1F7", "\U0001F1FA\U0001F1F8"}},
		{"lone line feed", "a\nb", []string{"a", "\n", "b"}},
		{"CR then LF", "\r\r\n", []string{"\r", "\r\n"}},
		{"mark at start", "\u0301a", []string{"\u0301", "a"}},
		{"Devanagari conjunct", "क्षa", []string{"क्ष", "a"}},
		{"Devanagari conjunct with ZWJ", "क\u094d\u200dषa", []string{"क\u094d\u200dष", "a"}},
		{"Devanagari double linker", "क\u094d\u094dष", []string{"क\u094d\u094dष"}},
		{"leading and vowel jamo", "\u1100\u1161\u1100", []string{"\u1100\u1161", "\u1100"}},
		{"prepended concatenation mark", "\u0600١٢x", []string{"\u0600١", "٢", "x"}},
		{"prepended before ASCII", "\u0600ab", []string{"\u0600a", "b"}},
		{"spacing mark", "कि", []string{"कि"}},
		{"mark after tab", "\t\u0301", []string{"\t", "\u0301"}},
		{"ZWJ sequences in a row", "👩🏽\u200d💻👩🏽\u200d💻👨\u200d👩\u200d👧\u200d👦x",
			[]string{"👩🏽\u200d💻", "👩🏽\u200d💻", "👨\u200d👩\u200d👧\u200d👦", "x"}},
		{"double ZWJ breaks", "👨\u200d\u200d👩", []string{"👨\u200d\u200d", "👩"}},
		{"joiner after letter", "a\u200d💻", []string{"a\u200d", "💻"}},
		{"mega ZWJ chain", strings.Repeat("👩\u200d", 20) + "💻x",
			[]string{strings.Repeat("👩\u200d", 20) + "💻", "x"}},
		{"invalid UTF-8 with mark", "\xff\u0301z", []string{"\xff\u0301", "z"}},
		{"truncated UTF-8", "\xe2\x80z", []string{"\xe2", "\x80", "z"}},
	}
	for _, tc := range cases {
		bounds := unicodeprop.AppendGraphemeBounds(nil, tc.s)
		var got []string
		for k := 0; k+1 < len(bounds); k++ {
			got = append(got, tc.s[bounds[k]:bounds[k+1]])
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: AppendGraphemeBounds(%q) -> %q, want %q", tc.name, tc.s, got, tc.want)
		}
		// Exact parity with internal/grapheme at every byte offset (including mid-rune & out-of-bounds).
		wantBounds := grapheme.AppendBounds(nil, tc.s)
		if !slices.Equal(bounds, wantBounds) {
			t.Errorf("%s: bounds=%v != grapheme.AppendBounds=%v", tc.name, bounds, wantBounds)
		}
		for i := -2; i <= len(tc.s)+2; i++ {
			if gn, wn := unicodeprop.NextGrapheme(tc.s, i), grapheme.Next(tc.s, i); gn != wn {
				t.Errorf("%s: NextGrapheme(%q, %d) = %d, want %d", tc.name, tc.s, i, gn, wn)
			}
			if gp, wp := unicodeprop.PrevGrapheme(tc.s, i), grapheme.Prev(tc.s, i); gp != wp {
				t.Errorf("%s: PrevGrapheme(%q, %d) = %d, want %d", tc.name, tc.s, i, gp, wp)
			}
		}
	}
}

func TestLineBreaksASCIIExhaustive(t *testing.T) {
	t.Parallel()
	check := func(s string) {
		t.Helper()
		want := findLineBreaksRef(s, true)
		gotKeep := unicodeprop.AppendLineBreaks(nil, s, true)
		gotNorm := unicodeprop.AppendLineBreaks(nil, s, false)
		if !slices.Equal(gotKeep, want) {
			t.Fatalf("AppendLineBreaks(%q, true) = %v, want %v", s, gotKeep, want)
		}
		if !slices.Equal(gotNorm, want) {
			t.Fatalf("AppendLineBreaks(%q, false) = %v, want %v", s, gotNorm, want)
		}
	}

	check("")
	for b := range 128 {
		check(string([]byte{byte(b)}))
	}
	var pair [2]byte
	for a := range 128 {
		pair[0] = byte(a)
		for b := range 128 {
			pair[1] = byte(b)
			check(string(pair[:]))
		}
	}
	reps := []byte{
		0x00, '\t', '\n', '\v', '\r', ' ', '!', '"', 'a', '$', '%', '(', ')', '}', '.', '-', '/', '0',
	}
	var triple [3]byte
	for _, a := range reps {
		triple[0] = a
		for _, b := range reps {
			triple[1] = b
			for _, c := range reps {
				triple[2] = c
				check(string(triple[:]))
			}
		}
	}
	for _, s := range []string{
		"(  a", "[  1", "{ -a", " .5 ", " ,5 ", " :a", " ;a", " -a", "--a",
		"$100", "$(100)", "$-100", "100%", "(100)%", "1,000.50", "1/2", "100$",
		"100)%", "100}%", "+(5)", "-(5)", "/(5)", "1.2.3)a", "a(b)c", "1(2)3",
		"\"hello\" 'world'", "well-known and/or a|b\tc", "a\r\nb\rc\nd",
		"\x00-a", " \x00-a", "(\x00 a", "1\x00.5", "a\x7fb",
	} {
		check(s)
	}
}

func TestLineBreaksUnicodeEdgeCases(t *testing.T) {
	t.Parallel()
	cases := []string{
		"",
		"한글 텍스트 줄바꿈 테스트",
		"한글 자모",
		"The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 👍🏽 e\u0301",
		"“Hello, world!” — ‘subtract .5’ and «guillemets»",
		"中文“引号”测试「括弧」（全角）日本語っゃ",
		"“ a",
		" “a",
		"\u0301“a",
		"”\u0301a",
		"a” ",
		"a”",
		"\u200b  a",
		"\u200b\u0301 a",
		"\u200b\u0301a",
		"a\u200d\u200ba",
		"a\u2060b\u00a0c",
		"א-ב א/ב א-1 1-א",
		"क\u094dष ◌\u094dक ल\u093f ◌\u094d◌",
		"👩🏽\u200d💻👩🏽\u200d💻👨\u200d👩\u200d👧\u200d👦",
		"👍\u0301\U0001F3FDx",
		"\U0001FA60\U0001F3FDx",
		"🇰🇷🇺🇸🇰",
		"𠀀𠀁𠀂",
		"🏴\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F next",
		"a\r\nb\rc\nd\ve\ff\u0085g\u2028h\u2029i",
		"\xff\xfe\xe2\x80z",
		"กขค\u0e34ง",
		"100% (1,000.50)$ €500",
	}
	for _, s := range cases {
		for _, keepAll := range []bool{true, false} {
			got := unicodeprop.AppendLineBreaks(nil, s, keepAll)
			want := findLineBreaksRef(s, keepAll)
			if !slices.Equal(got, want) {
				t.Errorf("AppendLineBreaks(%q, keepAll=%v) = %v, want %v", s, keepAll, got, want)
			}
		}
	}
	// Verify keepAll specifically differs on multi-syllable Korean without spaces.
	korean := "안녕하세요"
	if got := unicodeprop.AppendLineBreaks(nil, korean, true); !slices.Equal(got, []int{len(korean)}) {
		t.Errorf("AppendLineBreaks(%q, keepAll=true) = %v, want [%d]", korean, got, len(korean))
	}
	if got := unicodeprop.AppendLineBreaks(nil, korean, false); len(got) != 5 {
		t.Errorf("AppendLineBreaks(%q, keepAll=false) = %v, want 5 syllable breaks", korean, got)
	}
}

func TestZeroAllocs(t *testing.T) {
	checkZero := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(100, fn); allocs != 0 {
			t.Errorf("%s allocated %v times/op, want 0", name, allocs)
		}
	}

	runes := []rune{'a', '\n', 'é', '한', '中', '—', '“', '😀', '🇰', 0x20000, 0xE0100, -1, 0x110000}
	checkZero("Lookup", func() {
		var acc unicodeprop.Props
		for _, r := range runes {
			acc ^= unicodeprop.Lookup(r)
		}
		if acc == 0xFFFF {
			t.Fatal("unreachable")
		}
	})

	checkZero("IsEmojiCapable/HasEmojiPresentation", func() {
		n := 0
		for _, r := range runes {
			if unicodeprop.IsEmojiCapable(r) {
				n++
			}
			if unicodeprop.HasEmojiPresentation(r) {
				n++
			}
		}
		if n < 0 {
			t.Fatal("unreachable")
		}
	})

	samples := []string{
		"The quick brown fox jumps over the lazy dog. 0123456789\r\n",
		"빠른 갈색 여우 — 素早い茶色の狐 — 👩🏽\u200d💻 🇰🇷 क्ष e\u0301",
		"한글 텍스트 1,000.50% “quoted”",
	}
	for idx, s := range samples {
		checkZero(fmt.Sprintf("MayHoldEmoji[%d]", idx), func() {
			_ = unicodeprop.MayHoldEmoji(s)
		})
		checkZero(fmt.Sprintf("IsEmojiCluster[%d]", idx), func() {
			_ = unicodeprop.IsEmojiCluster("👩🏽\u200d💻")
			_ = unicodeprop.IsEmojiCluster("❤\ufe0f")
			_ = unicodeprop.IsEmojiCluster("1\ufe0f\u20e3")
			_ = unicodeprop.IsEmojiCluster("한")
		})
		checkZero(fmt.Sprintf("NextGrapheme[%d]", idx), func() {
			for i := 0; i < len(s); {
				i = unicodeprop.NextGrapheme(s, i)
			}
		})
		checkZero(fmt.Sprintf("PrevGrapheme[%d]", idx), func() {
			for i := len(s); i > 0; {
				i = unicodeprop.PrevGrapheme(s, i)
			}
		})

		dst := make([]int, 0, len(s)+1)
		checkZero(fmt.Sprintf("AppendGraphemeBounds[%d]", idx), func() {
			dst = unicodeprop.AppendGraphemeBounds(dst[:0], s)
		})
		checkZero(fmt.Sprintf("AppendLineBreaks[%d]/keepAll=true", idx), func() {
			dst = unicodeprop.AppendLineBreaks(dst[:0], s, true)
		})
		checkZero(fmt.Sprintf("AppendLineBreaks[%d]/keepAll=false", idx), func() {
			dst = unicodeprop.AppendLineBreaks(dst[:0], s, false)
		})
	}
}

func TestConcurrentNoRace(t *testing.T) {
	t.Parallel()
	lines := make([]string, 32)
	wantGB := make([][]int, 32)
	wantLB := make([][]int, 32)
	for i := range lines {
		lines[i] = fmt.Sprintf("row-%02d: 빠른 갈색 여우 — 素早い茶色の狐 👩🏽\u200d💻 🇰🇷 क्ष e\u0301 %d", i, i*17)
		wantGB[i] = unicodeprop.AppendGraphemeBounds(nil, lines[i])
		wantLB[i] = unicodeprop.AppendLineBreaks(nil, lines[i], true)
	}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			gb := make([]int, 0, 128)
			lb := make([]int, 0, 128)
			for iter := range 32 {
				idx := (g + iter) % len(lines)
				s := lines[idx]
				gb = unicodeprop.AppendGraphemeBounds(gb[:0], s)
				if !slices.Equal(gb, wantGB[idx]) {
					t.Errorf("AppendGraphemeBounds mismatch on %d", idx)
				}
				lb = unicodeprop.AppendLineBreaks(lb[:0], s, true)
				if !slices.Equal(lb, wantLB[idx]) {
					t.Errorf("AppendLineBreaks mismatch on %d", idx)
				}
				for pos := 0; pos < len(s); {
					pos = unicodeprop.NextGrapheme(s, pos)
				}
				for pos := len(s); pos > 0; {
					pos = unicodeprop.PrevGrapheme(s, pos)
				}
				if !unicodeprop.MayHoldEmoji(s) {
					t.Errorf("MayHoldEmoji(%d) = false, want true", idx)
				}
			}
		})
	}
	wg.Wait()
}

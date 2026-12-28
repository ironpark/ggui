//go:build ignore

// gen_tables generates tables.go from the repository's vendored Unicode 17.0.0
// unicodedata tables (internal/third_party/typesetting/internal/unicodedata)
// and emoji presentation ranges (internal/fontsys/emojiprops_data_test.go).
//
// Run via: go generate ./internal/unicodeprop
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	numCodepoints = 0x110000
	trieLimit     = 0x20000 // BMP + SMP (0x0000..0x1FFFF)
	blockShift    = 5
	blockSize     = 1 << blockShift // 32 code points per block
	numBlocks     = trieLimit / blockSize
)

// Must match constants in props.go.
const (
	lbShift   = 4
	incbShift = 10

	flagPresOrCn     uint16 = 1 << 12
	flagEmojiCapable uint16 = 1 << 13
	flagExtPict      uint16 = 1 << 14
	flagLargeEA      uint16 = 1 << 15

	lbAL   = 0
	lbAK   = 1
	lbAP   = 2
	lbAS   = 3
	lbB2   = 4
	lbBA   = 5
	lbBB   = 6
	lbBK   = 7
	lbCB   = 8
	lbCL   = 9
	lbCM   = 10
	lbCP   = 11
	lbCR   = 12
	lbEB   = 13
	lbEM   = 14
	lbEX   = 15
	lbGL   = 16
	lbH2   = 17
	lbH3   = 18
	lbHH   = 19
	lbHL   = 20
	lbHY   = 21
	lbID   = 22
	lbIN   = 23
	lbIS   = 24
	lbJL   = 25
	lbJT   = 26
	lbJV   = 27
	lbLF   = 28
	lbNL   = 29
	lbNS   = 30
	lbNU   = 31
	lbOP   = 32
	lbPO   = 33
	lbPR   = 34
	lbRI   = 35
	lbSP   = 36
	lbSY   = 37
	lbVF   = 38
	lbVI   = 39
	lbWJ   = 40
	lbZW   = 41
	lbZWJ  = 42
	lbQU   = 43
	lbQUPi = 44
	lbQUPf = 45
)

// ucdFile holds parsed lookup tables and functions from a unicodedata/*.go file.
type ucdFile struct {
	u8      map[string][]uint8
	u16     map[string][]uint16
	funcs   map[string]*ast.FuncDecl
	consts  map[string]uint64
	version string
}

func parseUCDFile(path string) *ucdFile {
	src, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("read %s: %v", path, err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
	}
	u := &ucdFile{
		u8:     make(map[string][]uint8),
		u16:    make(map[string][]uint16),
		funcs:  make(map[string]*ast.FuncDecl),
		consts: make(map[string]uint64),
	}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if after, ok := strings.CutPrefix(strings.TrimSpace(c.Text), "// Unicode version:"); ok {
				u.version = strings.TrimSpace(after)
			}
		}
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.CONST:
				var lastExpr ast.Expr
				for iotaVal, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					if len(vs.Values) > 0 {
						lastExpr = vs.Values[0]
					}
					if lastExpr != nil {
						u.consts[vs.Names[0].Name] = evalConst(lastExpr, uint64(iotaVal))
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
							v, err := strconv.ParseUint(e.(*ast.BasicLit).Value, 0, 8)
							if err != nil {
								log.Fatalf("%s[%d]: %v", name, i, err)
							}
							arr[i] = uint8(v)
						}
						u.u8[name] = arr
					case "uint16":
						arr := make([]uint16, len(cl.Elts))
						for i, e := range cl.Elts {
							v, err := strconv.ParseUint(e.(*ast.BasicLit).Value, 0, 16)
							if err != nil {
								log.Fatalf("%s[%d]: %v", name, i, err)
							}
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

func evalConst(e ast.Expr, iotaVal uint64) uint64 {
	switch x := e.(type) {
	case *ast.Ident:
		if x.Name == "iota" {
			return iotaVal
		}
		log.Fatalf("unexpected const ident %q", x.Name)
	case *ast.BasicLit:
		v, err := strconv.ParseUint(x.Value, 0, 64)
		if err != nil {
			log.Fatalf("const lit %q: %v", x.Value, err)
		}
		return v
	case *ast.BinaryExpr:
		l := evalConst(x.X, iotaVal)
		r := evalConst(x.Y, iotaVal)
		if x.Op == token.SHL {
			return l << r
		}
		log.Fatalf("unexpected const op %v", x.Op)
	default:
		log.Fatalf("unexpected const expr %T", e)
	}
	return 0
}

type evalVal struct {
	i   int64
	b   bool
	u8  []uint8
	u16 []uint16
}

func (u *ucdFile) evalExpr(e ast.Expr, env map[string]evalVal) evalVal {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return u.evalExpr(x.X, env)
	case *ast.BasicLit:
		v, err := strconv.ParseInt(x.Value, 0, 64)
		if err != nil {
			log.Fatalf("lit %q: %v", x.Value, err)
		}
		return evalVal{i: v}
	case *ast.Ident:
		if v, ok := env[x.Name]; ok {
			return v
		}
		if a, ok := u.u8[x.Name]; ok {
			return evalVal{u8: a}
		}
		if a, ok := u.u16[x.Name]; ok {
			return evalVal{u16: a}
		}
		log.Fatalf("unknown ident %q", x.Name)
	case *ast.BinaryExpr:
		l := u.evalExpr(x.X, env)
		r := u.evalExpr(x.Y, env)
		switch x.Op {
		case token.ADD:
			return evalVal{i: l.i + r.i}
		case token.SUB:
			return evalVal{i: l.i - r.i}
		case token.SHL:
			return evalVal{i: l.i << uint(r.i)}
		case token.SHR:
			return evalVal{i: l.i >> uint(r.i)}
		case token.AND:
			return evalVal{i: l.i & r.i}
		case token.LEQ:
			return evalVal{b: l.i <= r.i}
		case token.LSS:
			return evalVal{b: l.i < r.i}
		case token.LAND:
			return evalVal{b: l.b && r.b}
		default:
			log.Fatalf("unhandled binary op %v", x.Op)
		}
	case *ast.IndexExpr:
		a := u.evalExpr(x.X, env)
		idx := u.evalExpr(x.Index, env).i
		if a.u8 != nil {
			return evalVal{i: int64(a.u8[idx])}
		}
		return evalVal{i: int64(a.u16[idx])}
	case *ast.SliceExpr:
		a := u.evalExpr(x.X, env)
		lo := int64(0)
		if x.Low != nil {
			lo = u.evalExpr(x.Low, env).i
		}
		if a.u8 != nil {
			return evalVal{u8: a.u8[lo:]}
		}
		return evalVal{u16: a.u16[lo:]}
	case *ast.CallExpr:
		fn := x.Fun.(*ast.Ident).Name
		if fn == "int" {
			return u.evalExpr(x.Args[0], env)
		}
		fd := u.funcs[fn]
		sub := make(map[string]evalVal, 2)
		ai := 0
		for _, field := range fd.Type.Params.List {
			for _, nm := range field.Names {
				sub[nm.Name] = u.evalExpr(x.Args[ai], env)
				ai++
			}
		}
		return u.execBlock(fd.Body, sub)
	default:
		log.Fatalf("unhandled expr %T", e)
	}
	return evalVal{}
}

func (u *ucdFile) execBlock(b *ast.BlockStmt, env map[string]evalVal) evalVal {
	for _, st := range b.List {
		switch s := st.(type) {
		case *ast.ReturnStmt:
			return u.evalExpr(s.Results[0], env)
		case *ast.IfStmt:
			if u.evalExpr(s.Cond, env).b {
				return u.execBlock(s.Body, env)
			}
			if s.Else != nil {
				return u.execBlock(s.Else.(*ast.BlockStmt), env)
			}
		default:
			log.Fatalf("unhandled stmt %T", st)
		}
	}
	log.Fatal("block missing return")
	return evalVal{}
}

func (u *ucdFile) lookup(fnName string, r rune) uint8 {
	fd := u.funcs[fnName]
	if fd == nil {
		log.Fatalf("missing function %q", fnName)
	}
	paramName := fd.Type.Params.List[0].Names[0].Name
	return uint8(u.execBlock(fd.Body, map[string]evalVal{paramName: {i: int64(r)}}).i)
}

func parseEmojiRanges(path string) (codepoints, presentation [][2]rune) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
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
				lo, err := strconv.ParseInt(pair.Elts[0].(*ast.BasicLit).Value, 0, 32)
				if err != nil {
					log.Fatal(err)
				}
				hi, err := strconv.ParseInt(pair.Elts[1].(*ast.BasicLit).Value, 0, 32)
				if err != nil {
					log.Fatal(err)
				}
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
	if len(codepoints) == 0 || len(presentation) == 0 {
		log.Fatalf("failed to parse emoji ranges from %s", path)
	}
	return codepoints, presentation
}

func mapUCDLineBreak(ucdLB uint8, ucdNameByIdx []string, gc uint8, gcUnassigned, gcMc, gcMn, gcPf, gcPi uint8) uint8 {
	if ucdLB == 0 {
		return lbAL // XX -> AL (LB1)
	}
	name := ucdNameByIdx[ucdLB]
	switch name {
	case "LB_AI", "LB_SG", "LB_AL":
		return lbAL
	case "LB_SA":
		if gc == gcMn || gc == gcMc {
			return lbCM
		}
		return lbAL
	case "LB_CJ", "LB_NS":
		return lbNS
	case "LB_AK":
		return lbAK
	case "LB_AP":
		return lbAP
	case "LB_AS":
		return lbAS
	case "LB_B2":
		return lbB2
	case "LB_BA":
		return lbBA
	case "LB_BB":
		return lbBB
	case "LB_BK":
		return lbBK
	case "LB_CB":
		return lbCB
	case "LB_CL":
		return lbCL
	case "LB_CM":
		return lbCM
	case "LB_CP":
		return lbCP
	case "LB_CR":
		return lbCR
	case "LB_EB":
		return lbEB
	case "LB_EM":
		return lbEM
	case "LB_EX":
		return lbEX
	case "LB_GL":
		return lbGL
	case "LB_H2":
		return lbH2
	case "LB_H3":
		return lbH3
	case "LB_HH":
		return lbHH
	case "LB_HL":
		return lbHL
	case "LB_HY":
		return lbHY
	case "LB_ID":
		return lbID
	case "LB_IN":
		return lbIN
	case "LB_IS":
		return lbIS
	case "LB_JL":
		return lbJL
	case "LB_JT":
		return lbJT
	case "LB_JV":
		return lbJV
	case "LB_LF":
		return lbLF
	case "LB_NL":
		return lbNL
	case "LB_NU":
		return lbNU
	case "LB_OP":
		return lbOP
	case "LB_PO":
		return lbPO
	case "LB_PR":
		return lbPR
	case "LB_QU":
		switch gc {
		case gcPi:
			return lbQUPi
		case gcPf:
			return lbQUPf
		default:
			return lbQU
		}
	case "LB_RI":
		return lbRI
	case "LB_SP":
		return lbSP
	case "LB_SY":
		return lbSY
	case "LB_VF":
		return lbVF
	case "LB_VI":
		return lbVI
	case "LB_WJ":
		return lbWJ
	case "LB_ZW":
		return lbZW
	case "LB_ZWJ":
		return lbZWJ
	default:
		log.Fatalf("unhandled UCD LineBreak %q (idx=%d)", name, ucdLB)
		return 0
	}
}

func mapUCDGB(ucdGB uint8, gbNameByIdx []string) uint8 {
	if ucdGB == 0 {
		return 0
	}
	switch gbNameByIdx[ucdGB] {
	case "GB_CR":
		return 1
	case "GB_Control":
		return 2
	case "GB_Extend":
		return 3
	case "GB_L":
		return 4
	case "GB_LF":
		return 5
	case "GB_LV":
		return 6
	case "GB_LVT":
		return 7
	case "GB_Prepend":
		return 8
	case "GB_Regional_Indicator":
		return 9
	case "GB_SpacingMark":
		return 10
	case "GB_T":
		return 11
	case "GB_V":
		return 12
	case "GB_ZWJ":
		return 13
	default:
		log.Fatalf("unhandled UCD GraphemeBreak %q", gbNameByIdx[ucdGB])
		return 0
	}
}

func mapUCDInCB(ucdICB uint8, icbNameByIdx []string) uint8 {
	if ucdICB == 0 {
		return 0
	}
	switch icbNameByIdx[ucdICB] {
	case "ICBLinker":
		return 1
	case "ICBConsonant":
		return 2
	case "ICBExtend":
		return 3
	default:
		log.Fatalf("unhandled UCD IndicConjunctBreak %q", icbNameByIdx[ucdICB])
		return 0
	}
}

func bitmaskNames(consts map[string]uint64) []string {
	var maxIdx int
	for _, mask := range consts {
		for bit := 0; bit < 64; bit++ {
			if mask == uint64(1)<<bit && bit+1 > maxIdx {
				maxIdx = bit + 1
			}
		}
	}
	out := make([]string, maxIdx+1)
	for name, mask := range consts {
		for bit := 0; bit < 64; bit++ {
			if mask == uint64(1)<<bit {
				out[bit+1] = name
			}
		}
	}
	return out
}

func containsSlice(hay, needle []uint16) int {
	n := len(needle)
	for i := 0; i <= len(hay)-n; i++ {
		if hay[i] != needle[0] {
			continue
		}
		if slices.Equal(hay[i:i+n], needle) {
			return i
		}
	}
	return -1
}

func overlapLen(a, b []uint16) int {
	maxOv := min(len(a), len(b)) - 1
	for ov := maxOv; ov > 0; ov-- {
		if slices.Equal(a[len(a)-ov:], b[:ov]) {
			return ov
		}
	}
	return 0
}

// packBlocks deduplicates 32-codepoint blocks and packs them with greedy
// shortest-common-superstring overlap while keeping ASCII (0..127) contiguous
// at stage2[0:128].
func packBlocks(props []uint16) (stage1 [numBlocks]uint16, stage2 []uint16) {
	// Keep ASCII (blocks 0..3, codepoints 0..127) as a pinned prefix chain so
	// stage2[b] directly serves ASCII bytes in one load.
	asciiPrefix := make([]uint16, 128)
	copy(asciiPrefix, props[:128])

	seen := make(map[string]bool)
	var chains [][]uint16
	chains = append(chains, asciiPrefix)

	for b := 0; b < numBlocks; b++ {
		blk := props[b*blockSize : (b+1)*blockSize]
		if b < 4 {
			continue
		}
		if containsSlice(asciiPrefix, blk) >= 0 {
			continue
		}
		key := make([]byte, blockSize*2)
		for k, v := range blk {
			key[k*2] = byte(v)
			key[k*2+1] = byte(v >> 8)
		}
		sk := string(key)
		if !seen[sk] {
			seen[sk] = true
			cp := make([]uint16, blockSize)
			copy(cp, blk)
			chains = append(chains, cp)
		}
	}

	// Greedy max-overlap merging. Chain 0 (asciiPrefix) may only have blocks
	// appended to its tail (never prepended) so stage2[0:128] stays pinned.
	for len(chains) > 1 {
		bestOv := 0
		bestI, bestJ := -1, -1
		for i := range chains {
			for j := range chains {
				if i == j || j == 0 {
					continue // never prepend before chain 0 (ASCII prefix)
				}
				ov := overlapLen(chains[i], chains[j])
				if ov > bestOv {
					bestOv = ov
					bestI, bestJ = i, j
				}
			}
		}
		if bestOv <= 0 {
			break
		}
		merged := append(chains[bestI], chains[bestJ][bestOv:]...)
		chains[bestI] = merged
		chains = slices.Delete(chains, bestJ, bestJ+1)
		if bestJ < bestI {
			bestI--
		}
		// Remove any other non-0 chain fully contained inside merged.
		for k := 1; k < len(chains); {
			if k != bestI && len(chains[k]) <= len(merged) && containsSlice(merged, chains[k]) >= 0 {
				chains = slices.Delete(chains, k, k+1)
				if k < bestI {
					bestI--
				}
				continue
			}
			k++
		}
	}

	for _, c := range chains {
		stage2 = append(stage2, c...)
	}

	// Compute stage1 offsets for every block.
	for b := 0; b < numBlocks; b++ {
		if b < 4 {
			stage1[b] = uint16(b * blockSize)
			continue
		}
		blk := props[b*blockSize : (b+1)*blockSize]
		off := containsSlice(stage2, blk)
		if off < 0 {
			log.Fatalf("block %d missing from packed stage2", b)
		}
		if off > 0xFFFF {
			log.Fatalf("stage2 offset %d overflows uint16", off)
		}
		stage1[b] = uint16(off)
	}
	return stage1, stage2
}

type highRun struct {
	lo, hi rune
	props  uint16
}

func main() {
	root := flag.String("root", "../..", "repository root directory")
	outPath := flag.String("out", "tables.go", "output file path")
	flag.Parse()

	ucdDir := filepath.Join(*root, "internal/third_party/typesetting/internal/unicodedata")
	gbF := parseUCDFile(filepath.Join(ucdDir, "grapheme_break.go"))
	lbF := parseUCDFile(filepath.Join(ucdDir, "line_break.go"))
	emF := parseUCDFile(filepath.Join(ucdDir, "emojis.go"))
	icbF := parseUCDFile(filepath.Join(ucdDir, "indic_conjunct_break.go"))
	eawF := parseUCDFile(filepath.Join(ucdDir, "east_asian_width.go"))
	gcF := parseUCDFile(filepath.Join(ucdDir, "general_category.go"))

	cpRanges, presRanges := parseEmojiRanges(filepath.Join(*root, "internal/fontsys/emojiprops_data_test.go"))

	isCP := make([]bool, numCodepoints)
	isPres := make([]bool, numCodepoints)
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

	props := make([]uint16, numCodepoints)
	for r := rune(0); r < numCodepoints; r++ {
		rawGB := gbF.lookup("gbLookup", r)
		rawLB := lbF.lookup("lbLookup", r)
		extPict := emF.lookup("emojiLookup", r) == 1
		rawICB := icbF.lookup("indicCBLookup", r)
		largeEA := eawF.lookup("eastAsianWidthLookup", r) == 1
		gc := gcF.lookup("gcLookup", r)

		// Verify invariants relied upon by bit packing and UAX #14 rules.
		if isPres[r] && !isCP[r] {
			log.Fatalf("U+%04X has Emoji_Presentation without Emoji_Capable", r)
		}
		cnExtPict := extPict && gc == gcUnassigned
		if cnExtPict && isCP[r] {
			log.Fatalf("U+%04X is both Unassigned+ExtPict and EmojiCapable", r)
		}
		if (gc == gcPf || gc == gcPi) && (rawLB == 0 || lbNames[rawLB] != "LB_QU") {
			log.Fatalf("U+%04X has GC Pi/Pf (%d) but LB=%q != LB_QU", r, gc, lbNames[rawLB])
		}

		gb := mapUCDGB(rawGB, gbNames)
		lb := mapUCDLineBreak(rawLB, lbNames, gc, gcUnassigned, gcMc, gcMn, gcPf, gcPi)
		icb := mapUCDInCB(rawICB, icbNames)

		var packed uint16
		packed |= uint16(gb)
		packed |= uint16(lb) << lbShift
		packed |= uint16(icb) << incbShift
		if extPict {
			packed |= flagExtPict
		}
		if isCP[r] {
			packed |= flagEmojiCapable
		}
		if isPres[r] || cnExtPict {
			packed |= flagPresOrCn
		}
		if largeEA {
			packed |= flagLargeEA
		}
		props[r] = packed
	}

	stage1, stage2 := packBlocks(props[:trieLimit])

	// Extract exact non-zero runs for r >= trieLimit (0x20000..0x10FFFF).
	var runs []highRun
	for r := rune(trieLimit); r < numCodepoints; {
		p := props[r]
		end := r + 1
		for end < numCodepoints && props[end] == p {
			end++
		}
		if p != 0 {
			runs = append(runs, highRun{lo: r, hi: end - 1, props: p})
		}
		r = end
	}

	// Self-verify all 1,114,112 codepoints against the packed trie + high runs.
	lookupSim := func(r rune) uint16 {
		if uint32(r) < trieLimit {
			return stage2[uint32(stage1[r>>blockShift])+uint32(r&(blockSize-1))]
		}
		for _, run := range runs {
			if r >= run.lo && r <= run.hi {
				return run.props
			}
		}
		return 0
	}
	for r := rune(0); r < numCodepoints; r++ {
		if got := lookupSim(r); got != props[r] {
			log.Fatalf("verification failed at U+%04X: got 0x%04X, want 0x%04X", r, got, props[r])
		}
	}

	totalBytes := len(stage1)*2 + len(stage2)*2

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "// Code generated by gen_tables.go; DO NOT EDIT.\n")
	fmt.Fprintf(&buf, "// Unicode version: %s\n", gbF.version)
	fmt.Fprintf(&buf, "// Table size: stage1=%d B (%d entries) + stage2=%d B (%d entries) = %d B (%.2f KiB)\n\n",
		len(stage1)*2, len(stage1), len(stage2)*2, len(stage2), totalBytes, float64(totalBytes)/1024)
	fmt.Fprintf(&buf, "package unicodeprop\n\n")

	fmt.Fprintf(&buf, "// stage1 maps 32-codepoint block indices for U+0000..U+1FFFF to starting offsets in stage2.\n")
	fmt.Fprintf(&buf, "var stage1 = [%d]uint16{\n", len(stage1))
	for i, v := range stage1 {
		if i%16 == 0 {
			buf.WriteByte('\t')
		}
		fmt.Fprintf(&buf, "%d,", v)
		if i%16 == 15 || i == len(stage1)-1 {
			buf.WriteByte('\n')
		} else {
			buf.WriteByte(' ')
		}
	}
	fmt.Fprintf(&buf, "}\n\n")

	fmt.Fprintf(&buf, "// stage2 stores overlap-packed 32-codepoint blocks of packed Props values.\n")
	fmt.Fprintf(&buf, "// Entries 0..127 correspond directly to ASCII code points U+0000..U+007F.\n")
	fmt.Fprintf(&buf, "var stage2 = [%d]Props{\n", len(stage2))
	for i, v := range stage2 {
		if i%12 == 0 {
			buf.WriteByte('\t')
		}
		fmt.Fprintf(&buf, "0x%04X,", v)
		if i%12 == 11 || i == len(stage2)-1 {
			buf.WriteByte('\n')
		} else {
			buf.WriteByte(' ')
		}
	}
	fmt.Fprintf(&buf, "}\n\n")

	fmt.Fprintf(&buf, "// lookupHigh resolves code points outside U+0000..U+1FFFF (Planes 2..16 and invalid runes).\n")
	fmt.Fprintf(&buf, "func lookupHigh(r rune) Props {\n")
	fmt.Fprintf(&buf, "\tswitch {\n")
	for _, run := range runs {
		if run.lo == run.hi {
			fmt.Fprintf(&buf, "\tcase r == 0x%X:\n\t\treturn 0x%04X\n", run.lo, run.props)
		} else {
			fmt.Fprintf(&buf, "\tcase r >= 0x%X && r <= 0x%X:\n\t\treturn 0x%04X\n", run.lo, run.hi, run.props)
		}
	}
	fmt.Fprintf(&buf, "\tdefault:\n\t\treturn 0\n")
	fmt.Fprintf(&buf, "\t}\n")
	fmt.Fprintf(&buf, "}\n")

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		log.Fatalf("gofmt generated tables.go: %v", err)
	}
	if err := os.WriteFile(*outPath, formatted, 0o644); err != nil {
		log.Fatalf("write %s: %v", *outPath, err)
	}
	fmt.Printf("generated %s: Unicode %s, stage1=%d B, stage2=%d B, total=%d B (%.2f KiB), highRuns=%d\n",
		*outPath, gbF.version, len(stage1)*2, len(stage2)*2, totalBytes, float64(totalBytes)/1024, len(runs))
}

package builtin

import (
	"bytes"
	"container/heap"
	"encoding/binary"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/ironpark/ggui/syntax"
	"github.com/ironpark/ggui/syntax/builtin/internal/tswasm"
)

type compiledQuery struct {
	ptr      int32 // TSQuery*
	names    []string
	tokens   []syntax.Token
	patterns []patternInfo
}

type patternInfo struct {
	preds []predicate
	props map[string]string
}

type predKind uint8

const (
	predEq predKind = iota
	predMatch
	predAnyOf
)

type predicate struct {
	kind    predKind
	neg     bool
	any     bool
	capture uint32
	other   int // capture id for #eq? @a @b, else -1
	value   string
	re      *regexp.Regexp
	set     map[string]bool
}

type predArg struct {
	capture bool
	id      uint32
	str     string
}

type rawCapture struct {
	start, end int
	index      int
	pattern    int
}

type rawMatch struct {
	pattern  int
	captures []rawCapture
}

type injectionRange struct {
	language   string
	start, end int
}

var queryErrorKinds = [...]string{"", "syntax", "node type", "field", "capture", "structure", "language"}

func (w *tsWorker) compileQuery(langPtr int32, source string) (*compiledQuery, error) {
	m := w.mod
	srcPtr := w.allocCopy([]byte(source))
	defer tswasm.ShimFree(m, srcPtr)
	outPtr := tswasm.ShimMalloc(m, 8)
	defer tswasm.ShimFree(m, outPtr)

	qPtr := tswasm.ShimQueryNew(m, langPtr, srcPtr, int32(len(source)), outPtr)
	if qPtr == 0 {
		off := int(w.readUint32(outPtr))
		code := int(w.readUint32(outPtr + 4))
		kind := "unknown"
		if code >= 0 && code < len(queryErrorKinds) {
			kind = queryErrorKinds[code]
		}
		return nil, fmt.Errorf("query %s error at byte %d", kind, off)
	}

	q := &compiledQuery{ptr: qPtr}
	if err := w.loadQueryMetadata(q); err != nil {
		tswasm.ShimQueryDelete(m, qPtr)
		return nil, err
	}
	return q, nil
}

func (w *tsWorker) loadQueryMetadata(q *compiledQuery) error {
	m := w.mod
	lenPtr := tswasm.ShimMalloc(m, 4)
	defer tswasm.ShimFree(m, lenPtr)

	readStr := func(fn func(*tsbaseModuleAlias, int32, int32, int32) int32, id uint32) string {
		p := fn(m, q.ptr, int32(id), lenPtr)
		n := w.readUint32(lenPtr)
		return w.readString(p, n)
	}

	nCaps := int(tswasm.ShimQueryCaptureCount(m, q.ptr))
	q.names = make([]string, nCaps)
	q.tokens = make([]syntax.Token, nCaps)
	for i := range nCaps {
		name := readStr(tswasm.ShimQueryCaptureName, uint32(i))
		q.names[i] = name
		q.tokens[i] = syntax.MapCapture(name)
	}

	nPats := int(tswasm.ShimQueryPatternCount(m, q.ptr))
	q.patterns = make([]patternInfo, nPats)
	for pat := range nPats {
		p := tswasm.ShimQueryPredicates(m, q.ptr, int32(pat), lenPtr)
		steps := int(w.readUint32(lenPtr))
		if steps == 0 || p == 0 {
			continue
		}
		raw := bytes.Clone(tswasm.Memory(m)[p : int(p)+steps*8])
		var args []predArg
		for s := range steps {
			typ := binary.LittleEndian.Uint32(raw[s*8:])
			val := binary.LittleEndian.Uint32(raw[s*8+4:])
			switch typ {
			case 0: // TSQueryPredicateStepTypeDone
				q.addPredicate(pat, args)
				args = args[:0]
			case 1: // TSQueryPredicateStepTypeCapture
				args = append(args, predArg{capture: true, id: val})
			case 2: // TSQueryPredicateStepTypeString
				args = append(args, predArg{id: val, str: readStr(tswasm.ShimQueryStringValue, val)})
			}
		}
	}
	return nil
}

func (q *compiledQuery) addPredicate(pattern int, args []predArg) {
	if len(args) == 0 || args[0].capture {
		return
	}
	op := args[0].str
	args = args[1:]
	pi := &q.patterns[pattern]

	if op == "set!" {
		if len(args) > 0 && args[0].capture {
			args = args[1:]
		}
		if len(args) == 0 {
			return
		}
		if pi.props == nil {
			pi.props = map[string]string{}
		}
		v := ""
		if len(args) > 1 && !args[1].capture {
			v = args[1].str
		}
		pi.props[args[0].str] = v
		return
	}

	p := predicate{other: -1}
	name := op
	if n, ok := strings.CutPrefix(name, "any-"); ok && n != "of?" {
		p.any, name = true, n
	}
	if n, ok := strings.CutPrefix(name, "not-"); ok {
		p.neg, name = true, n
	}
	switch name {
	case "eq?":
		p.kind = predEq
	case "match?":
		p.kind = predMatch
	case "any-of?":
		p.kind = predAnyOf
	default:
		return
	}
	if len(args) < 2 || !args[0].capture {
		return
	}
	p.capture = args[0].id
	switch p.kind {
	case predEq:
		if len(args) != 2 {
			return
		}
		if args[1].capture {
			p.other = int(args[1].id)
		} else {
			p.value = args[1].str
		}
	case predMatch:
		if len(args) != 2 || args[1].capture {
			return
		}
		re, err := regexp.Compile(args[1].str)
		if err != nil {
			// Skip PCRE-only regexes unsupported by Go RE2 rather than failing
			// the entire language's highlights.
			return
		}
		p.re = re
	case predAnyOf:
		p.set = make(map[string]bool, len(args)-1)
		for _, a := range args[1:] {
			if a.capture {
				return
			}
			p.set[a.str] = true
		}
	}
	pi.preds = append(pi.preds, p)
}

func (w *tsWorker) runMatches(q *compiledQuery, treePtr int32, src []byte, start, end int) []rawMatch {
	m := w.mod
	lenPtr := tswasm.ShimMalloc(m, 4)
	defer tswasm.ShimFree(m, lenPtr)

	bufPtr := tswasm.ShimQueryMatches(m, q.ptr, treePtr, int32(start), int32(end), int32(w.engine.cfg.matchLimit), lenPtr)
	n := int(w.readUint32(lenPtr))
	if n == 0 || bufPtr == 0 {
		return nil
	}
	raw := tswasm.Memory(m)[bufPtr : int(bufPtr)+n*4]

	var out []rawMatch
	var caps []rawCapture
	for i := 0; i+2 <= n; {
		pat := int(binary.LittleEndian.Uint32(raw[i*4:]))
		nc := int(binary.LittleEndian.Uint32(raw[(i+1)*4:]))
		i += 2
		if i+nc*3 > n {
			break
		}
		caps = caps[:0]
		for range nc {
			caps = append(caps, rawCapture{
				index:   int(binary.LittleEndian.Uint32(raw[i*4:])),
				start:   int(binary.LittleEndian.Uint32(raw[(i+1)*4:])),
				end:     int(binary.LittleEndian.Uint32(raw[(i+2)*4:])),
				pattern: pat,
			})
			i += 3
		}
		if pat < len(q.patterns) && !q.patterns[pat].holds(caps, src) {
			continue
		}
		out = append(out, rawMatch{pattern: pat, captures: slices.Clone(caps)})
	}
	return out
}

func (w *tsWorker) runCaptures(q *compiledQuery, treePtr int32, src []byte, start, end int) []rawCapture {
	ms := w.runMatches(q, treePtr, src, start, end)
	var out []rawCapture
	for _, m := range ms {
		for _, c := range m.captures {
			if c.index < 0 || c.index >= len(q.names) || strings.HasPrefix(q.names[c.index], "_") {
				continue
			}
			if c.end <= start || c.start >= end || c.end <= c.start {
				continue
			}
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, byPosition)
	return out
}

func (w *tsWorker) extractInjections(q *compiledQuery, treePtr int32, src []byte, start, end int) []injectionRange {
	contentIdx := slices.Index(q.names, "injection.content")
	if contentIdx < 0 {
		return nil
	}
	langIdx := slices.Index(q.names, "injection.language")
	ms := w.runMatches(q, treePtr, src, start, end)
	var out []injectionRange
	for _, m := range ms {
		lang := ""
		if m.pattern < len(q.patterns) {
			lang = q.patterns[m.pattern].props["injection.language"]
		}
		if lang == "" && langIdx >= 0 {
			for _, c := range m.captures {
				if c.index == langIdx {
					lang = strings.TrimSpace(string(captureBytes(src, c)))
					break
				}
			}
		}
		if lang == "" {
			continue
		}
		for _, c := range m.captures {
			if c.index == contentIdx && c.end > c.start && c.start >= 0 && c.end <= len(src) {
				out = append(out, injectionRange{language: lang, start: c.start, end: c.end})
			}
		}
	}
	return out
}

func byPosition(a, b rawCapture) int {
	if a.start != b.start {
		return a.start - b.start
	}
	if a.end != b.end {
		return b.end - a.end
	}
	return a.pattern - b.pattern
}

func (p *patternInfo) holds(caps []rawCapture, src []byte) bool {
	for i := range p.preds {
		if !p.preds[i].holds(caps, src) {
			return false
		}
	}
	return true
}

func captureBytes(src []byte, c rawCapture) []byte {
	if c.start < 0 || c.end > len(src) || c.start > c.end {
		return nil
	}
	return src[c.start:c.end]
}

func nodesOf(caps []rawCapture, id uint32) []rawCapture {
	var out []rawCapture
	for _, c := range caps {
		if c.index == int(id) {
			out = append(out, c)
		}
	}
	return out
}

func (p *predicate) holds(caps []rawCapture, src []byte) bool {
	nodes := nodesOf(caps, p.capture)
	if p.kind == predAnyOf {
		for _, c := range nodes {
			if p.set[string(captureBytes(src, c))] == p.neg {
				return false
			}
		}
		return true
	}
	var others []rawCapture
	if p.other >= 0 {
		others = nodesOf(caps, uint32(p.other))
	}
	for i, c := range nodes {
		var ok bool
		switch {
		case p.kind == predMatch:
			ok = p.re.Match(captureBytes(src, c))
		case p.other >= 0:
			if i >= len(others) {
				break
			}
			ok = bytes.Equal(captureBytes(src, c), captureBytes(src, others[i]))
		default:
			ok = string(captureBytes(src, c)) == p.value
		}
		ok = ok != p.neg
		if p.any && ok {
			return true
		}
		if !p.any && !ok {
			return false
		}
	}
	return !p.any || len(nodes) == 0
}

// resolveSpans collapses overlapping tree-sitter captures into non-overlapping
// syntax.Spans using tree-sitter's precedence rules (innermost wins, later
// pattern wins for equal ranges) and merges adjacent identical tokens.
func resolveSpans(caps []rawCapture, tokens []syntax.Token) []syntax.Span {
	if len(caps) == 0 {
		return nil
	}
	pts := make([]int, 0, len(caps)*2)
	for _, c := range caps {
		if c.end > c.start {
			pts = append(pts, c.start, c.end)
		}
	}
	if len(pts) < 2 {
		return nil
	}
	slices.Sort(pts)
	pts = slices.Compact(pts)

	var out []syntax.Span
	h := &activeHeap{}
	j := 0
	for k := 0; k+1 < len(pts); k++ {
		a, b := pts[k], pts[k+1]
		for j < len(caps) && caps[j].start <= a {
			if caps[j].end > caps[j].start {
				heap.Push(h, j)
			}
			j++
		}
		for h.Len() > 0 && caps[(*h)[0]].end <= a {
			heap.Pop(h)
		}
		if h.Len() == 0 {
			continue
		}
		w := caps[(*h)[0]]
		tok := syntax.TokenPlain
		if w.index >= 0 && w.index < len(tokens) {
			tok = tokens[w.index]
		}
		if tok == syntax.TokenPlain {
			continue
		}
		if n := len(out); n > 0 && out[n-1].End == a && out[n-1].Token == tok {
			out[n-1].End = b
			continue
		}
		out = append(out, syntax.Span{Start: a, End: b, Token: tok})
	}
	return out
}

type activeHeap []int

func (h activeHeap) Len() int           { return len(h) }
func (h activeHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h activeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *activeHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *activeHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

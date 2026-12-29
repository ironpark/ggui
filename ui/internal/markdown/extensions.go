package markdown

import (
	"html"
	"strconv"
	"strings"
	"unicode"
)

// Superscript renders digits in s using Unicode superscript numerals (0-9).
func Superscript(s string) string {
	const raised = "⁰¹²³⁴⁵⁶⁷⁸⁹"
	digits := []rune(raised)
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(digits[r-'0'])
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func mayHaveCrossBlock(src string, opts Options) bool {
	if opts.Details && (strings.Contains(src, "<details") || strings.Contains(src, "<DETAILS")) {
		return true
	}
	if opts.Footnotes && strings.Contains(src, "[^") {
		return true
	}
	if opts.SVG && (strings.Contains(src, "<svg") || strings.Contains(src, "<SVG")) {
		return true
	}
	return false
}

// parseWithOptions handles document-level extensions (<details>, footnotes)
// around the core CommonMark/GFM block parser.
func parseWithOptions(src string, stream bool, opts Options) []Block {
	var fnDefs map[string]string
	if opts.Footnotes && strings.Contains(src, "[^") {
		src, fnDefs = extractFootnoteDefs(src)
	}
	var blocks []Block
	if opts.Details && containsFold(src, "<details") {
		blocks = parseDetailsDocument(src, stream, opts)
	} else {
		blocks = parseOpts(src, stream, opts)
	}
	if len(fnDefs) > 0 {
		blocks = attachFootnotes(blocks, fnDefs, opts)
	}
	return blocks
}

// --- Drawn rules (`★ Title ─────`) ---

const minRuleDashes = 5

func parseDrawnRule(line string) (title string, ok bool) {
	line = strings.TrimSpace(line)
	if len(line) < 2 || line[0] != '`' || line[len(line)-1] != '`' {
		return "", false
	}
	body := strings.TrimSpace(line[1 : len(line)-1])
	head := strings.TrimRight(body, "─")
	if strings.IndexByte(body, '`') >= 0 || len(body)-len(head) < minRuleDashes*len("─") {
		return "", false
	}
	name := strings.TrimFunc(head, func(r rune) bool { return r == '─' || unicode.IsSpace(r) })
	if len(name) > 0 && strings.IndexFunc(name, notBoxDrawing) < 0 {
		return "", false
	}
	return name, true
}

func notBoxDrawing(r rune) bool {
	return !unicode.IsSpace(r) && (r < '\u2500' || r > '\u257f')
}

// --- TeX Math (block & inline) ---

var mathInlineFences = [...]struct {
	open, close string
	display     bool
}{
	{"$$", "$$", true},
	{`\[`, `\]`, true},
	{`\(`, `\)`, false},
	{"$", "$", false},
}

func (p *parser) mathBlockStart(s string) int {
	var open, closer string
	switch {
	case strings.HasPrefix(s, "$$"):
		open, closer = "$$", "$$"
	case strings.HasPrefix(s, `\[`):
		open, closer = `\[`, `\]`
	default:
		return 0
	}
	rest := strings.TrimRight(s[len(open):], " \t")
	if end := strings.Index(rest, closer); end >= 0 {
		if end+len(closer) < len(rest) {
			return 0 // trailing text on the same line -> let inline math handle it
		}
		p.closeUnmatched()
		m := p.addChild(MathBlock)
		m.info = closer
		m.closed = true
		m.lines = append(m.lines, rest[:end])
		return p.useLine()
	}
	p.closeUnmatched()
	m := p.addChild(MathBlock)
	m.info = closer
	m.closed = false
	if rest != "" {
		m.lines = append(m.lines, rest)
	}
	return p.useLine()
}

func (p *parser) continuesMath(c *node) int {
	if c.closed {
		return 1
	}
	if p.blank {
		return 1 // unclosed math stops at blank line
	}
	s := strings.TrimRight(p.ln[p.next:], " \t")
	closer := c.info
	if strings.HasSuffix(s, closer) {
		before := strings.TrimRight(s[:len(s)-len(closer)], " \t")
		if before != "" {
			c.lines = append(c.lines, before)
		}
		c.closed = true
		c.end = p.line
		p.finalize(c)
		return 2
	}
	return 0
}

func (p *inlineParser) scanInlineMath() bool {
	s := p.s[p.pos:]
	for _, f := range mathInlineFences {
		if !strings.HasPrefix(s, f.open) {
			continue
		}
		body := s[len(f.open):]
		end := closingMathFence(body, f.close)
		if end < 0 {
			continue
		}
		tex := body[:end]
		if f.open == "$" {
			after := body[end+1:]
			if len(tex) == 0 || isASCIIWhitespace(tex[0]) || isASCIIWhitespace(tex[len(tex)-1]) ||
				(len(after) > 0 && after[0] >= '0' && after[0] <= '9') {
				continue
			}
		}
		n := len(f.open) + end + len(f.close)
		nd := p.newInode(MathInline)
		nd.text = strings.TrimSpace(tex)
		nd.title = s[:n]
		if f.display {
			nd.url = "display"
		}
		p.append(nd)
		p.pos += n
		return true
	}
	return false
}

func closingMathFence(s, closer string) int {
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && !strings.HasPrefix(s[i:], closer):
			i++
		case i > 0 && strings.HasPrefix(s[i:], closer):
			return i
		}
	}
	return -1
}

func isASCIIWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// --- Inline/Block <svg>...</svg> ---

func (p *parser) svgBlockStart(s string) int {
	if !hasPrefixFold(s, "<svg") {
		return 0
	}
	if len(s) > 4 && !isTagBoundary(s[4]) {
		return 0
	}
	p.closeUnmatched()
	nd := p.addChild(SVGBlock)
	if idx := indexFold(s, "</svg>"); idx >= 0 {
		nd.lines = append(nd.lines, s[:idx+len("</svg>")])
		nd.closed = true
	} else {
		nd.lines = append(nd.lines, s)
		nd.closed = false
	}
	return p.useLine()
}

func (p *parser) continuesSVG(c *node) int {
	if c.closed {
		return 1
	}
	s := p.ln[p.off:]
	if idx := indexFold(s, "</svg>"); idx >= 0 {
		c.lines = append(c.lines, s[:idx+len("</svg>")])
		c.closed = true
		c.end = p.line
		p.finalize(c)
		return 2
	}
	return 0
}

// --- <details>/<summary> splitter (fenced-code aware) ---

func parseDetailsDocument(src string, stream bool, opts Options) []Block {
	var out []Block
	pos := 0
	for pos < len(src) {
		openStart, openEnd, isOpen, found := findNextDetailsOpen(src, pos)
		if !found {
			if tail := src[pos:]; strings.TrimSpace(tail) != "" {
				b := parseOpts(tail, stream, opts)
				shift(b, pos)
				out = append(out, b...)
			}
			break
		}
		if before := src[pos:openStart]; strings.TrimSpace(before) != "" {
			b := parseOpts(before, false, opts)
			shift(b, pos)
			out = append(out, b...)
		}
		closeStart, closeEnd, closed := findMatchingDetailsClose(src, openEnd)
		inner := src[openEnd:closeStart]
		title, bodySrc := extractSummary(inner)
		var children []Block
		if strings.TrimSpace(bodySrc) != "" {
			children = parseDetailsDocument(bodySrc, stream && !closed, opts)
		}
		out = append(out, Block{
			Kind:     Details,
			Info:     title,
			Open:     isOpen,
			Children: children,
			Pos:      openStart,
			End:      closeEnd,
		})
		pos = closeEnd
	}
	return out
}

func findNextDetailsOpen(src string, from int) (start, end int, openAttr bool, ok bool) {
	inFence := byte(0)
	fenceLen := 0
	for i := from; i < len(src); {
		lineEnd := i
		for lineEnd < len(src) && src[lineEnd] != '\n' {
			lineEnd++
		}
		line := src[i:lineEnd]
		trimmed := strings.TrimLeft(line, " \t")
		if inFence == 0 {
			if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
				n := run(trimmed, trimmed[0])
				if n >= 3 && (trimmed[0] != '`' || strings.IndexByte(trimmed[n:], '`') < 0) {
					inFence, fenceLen = trimmed[0], n
					i = min(lineEnd+1, len(src))
					continue
				}
			}
			if idx := indexDetailsOpenTag(line); idx >= 0 {
				tagStart := i + idx
				gt := strings.IndexByte(src[tagStart:], '>')
				if gt >= 0 {
					tag := src[tagStart : tagStart+gt+1]
					return tagStart, tagStart + gt + 1, hasOpenAttribute(tag), true
				}
			}
		} else {
			if len(trimmed) >= fenceLen && trimmed[0] == inFence && run(trimmed, inFence) >= fenceLen &&
				strings.TrimSpace(trimmed[run(trimmed, inFence):]) == "" {
				inFence, fenceLen = 0, 0
			}
		}
		i = min(lineEnd+1, len(src))
	}
	return 0, 0, false, false
}

func findMatchingDetailsClose(src string, from int) (closeStart, closeEnd int, closed bool) {
	depth := 1
	inFence := byte(0)
	fenceLen := 0
	for i := from; i < len(src); {
		lineEnd := i
		for lineEnd < len(src) && src[lineEnd] != '\n' {
			lineEnd++
		}
		line := src[i:lineEnd]
		trimmed := strings.TrimLeft(line, " \t")
		if inFence == 0 {
			if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
				n := run(trimmed, trimmed[0])
				if n >= 3 && (trimmed[0] != '`' || strings.IndexByte(trimmed[n:], '`') < 0) {
					inFence, fenceLen = trimmed[0], n
					i = min(lineEnd+1, len(src))
					continue
				}
			}
			for j := 0; j < len(line); {
				openIdx := indexDetailsOpenTag(line[j:])
				closeIdx := indexDetailsCloseTag(line[j:])
				if openIdx < 0 && closeIdx < 0 {
					break
				}
				if openIdx >= 0 && (closeIdx < 0 || openIdx < closeIdx) {
					depth++
					j += openIdx + len("<details")
				} else {
					depth--
					if depth == 0 {
						abs := i + j + closeIdx
						gt := strings.IndexByte(src[abs:], '>')
						if gt >= 0 {
							return abs, abs + gt + 1, true
						}
						return abs, len(src), true
					}
					j += closeIdx + len("</details")
				}
			}
		} else {
			if len(trimmed) >= fenceLen && trimmed[0] == inFence && run(trimmed, inFence) >= fenceLen &&
				strings.TrimSpace(trimmed[run(trimmed, inFence):]) == "" {
				inFence, fenceLen = 0, 0
			}
		}
		i = min(lineEnd+1, len(src))
	}
	return len(src), len(src), false
}

func extractSummary(inner string) (title, body string) {
	sIdx := indexTagOpen(inner, "summary")
	if sIdx < 0 {
		return "Details", strings.TrimSpace(inner)
	}
	gt := strings.IndexByte(inner[sIdx:], '>')
	if gt < 0 {
		return "Details", strings.TrimSpace(inner)
	}
	contentStart := sIdx + gt + 1
	endIdx := indexFold(inner[contentStart:], "</summary")
	if endIdx < 0 {
		return "Details", strings.TrimSpace(inner)
	}
	closeEnd := contentStart + endIdx
	closeGt := strings.IndexByte(inner[closeEnd:], '>')
	if closeGt < 0 {
		return "Details", strings.TrimSpace(inner)
	}
	rawTitle := stripHTMLTags(inner[contentStart:closeEnd])
	title = strings.Join(strings.Fields(html.UnescapeString(rawTitle)), " ")
	if title == "" {
		title = "Details"
	}
	body = strings.TrimSpace(inner[:sIdx] + inner[closeEnd+closeGt+1:])
	return title, body
}

func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		if s[i] == '<' {
			inTag = true
			b.WriteByte(' ')
			continue
		}
		if s[i] == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func indexDetailsOpenTag(s string) int  { return indexTagOpen(s, "details") }
func indexDetailsCloseTag(s string) int { return indexFold(s, "</details") }

func indexTagOpen(s, tag string) int {
	needle := "<" + tag
	for off := 0; off < len(s); {
		idx := indexFold(s[off:], needle)
		if idx < 0 {
			return -1
		}
		pos := off + idx
		after := pos + len(needle)
		if after < len(s) && isTagBoundary(s[after]) {
			return pos
		}
		off = after
	}
	return -1
}

func hasOpenAttribute(tag string) bool {
	lower := strings.ToLower(tag)
	for i := len("<details"); i < len(lower); i++ {
		if isASCIIWhitespace(lower[i]) && strings.HasPrefix(lower[i+1:], "open") {
			after := i + 1 + len("open")
			if after >= len(lower) || isASCIIWhitespace(lower[after]) || lower[after] == '>' || lower[after] == '=' || lower[after] == '/' {
				return true
			}
		}
	}
	return false
}

func isTagBoundary(b byte) bool {
	return b == '>' || b == '/' || b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// --- Footnotes ([^id] and [^id]: body) ---

func extractFootnoteDefs(src string) (cleaned string, defs map[string]string) {
	lines := strings.Split(src, "\n")
	var kept []string
	inFence := byte(0)
	fenceLen := 0
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimLeft(line, " \t")
		if inFence == 0 {
			if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
				n := run(trimmed, trimmed[0])
				if n >= 3 && (trimmed[0] != '`' || strings.IndexByte(trimmed[n:], '`') < 0) {
					inFence, fenceLen = trimmed[0], n
					kept = append(kept, line)
					continue
				}
			}
			if label, firstBody, ok := parseFootnoteDefLine(line); ok {
				if defs == nil {
					defs = make(map[string]string)
				}
				bodyLines := []string{firstBody}
				for i+1 < len(lines) {
					next := lines[i+1]
					if strings.HasPrefix(next, "    ") {
						bodyLines = append(bodyLines, next[4:])
						i++
					} else if strings.HasPrefix(next, "\t") {
						bodyLines = append(bodyLines, next[1:])
						i++
					} else if strings.TrimSpace(next) == "" && i+2 < len(lines) && (strings.HasPrefix(lines[i+2], "    ") || strings.HasPrefix(lines[i+2], "\t")) {
						bodyLines = append(bodyLines, "")
						i++
					} else {
						break
					}
				}
				defs[label] = strings.TrimSpace(strings.Join(bodyLines, "\n"))
				continue
			}
		} else {
			if len(trimmed) >= fenceLen && trimmed[0] == inFence && run(trimmed, inFence) >= fenceLen &&
				strings.TrimSpace(trimmed[run(trimmed, inFence):]) == "" {
				inFence, fenceLen = 0, 0
			}
		}
		kept = append(kept, line)
	}
	if len(defs) == 0 {
		return src, nil
	}
	return strings.Join(kept, "\n"), defs
}

func parseFootnoteDefLine(line string) (label, body string, ok bool) {
	if !strings.HasPrefix(line, "[^") {
		return "", "", false
	}
	end := strings.Index(line[2:], "]:")
	if end <= 0 {
		return "", "", false
	}
	label = line[2 : 2+end]
	if strings.ContainsAny(label, " \t\r\n[]") {
		return "", "", false
	}
	return label, strings.TrimSpace(line[2+end+2:]), true
}

func attachFootnotes(blocks []Block, defs map[string]string, opts Options) []Block {
	var order []string
	assigned := map[string]int{}
	assign := func(label string) (int, bool) {
		if _, exists := defs[label]; !exists {
			return 0, false
		}
		if n, ok := assigned[label]; ok {
			return n, true
		}
		n := len(order) + 1
		assigned[label] = n
		order = append(order, label)
		return n, true
	}

	var rewriteInlines func(inlines []Inline) []Inline
	rewriteInlines = func(inlines []Inline) []Inline {
		var out []Inline
		for _, in := range inlines {
			if in.Kind == Text && strings.Contains(in.Text, "[^") {
				s := in.Text
				for len(s) > 0 {
					idx := strings.Index(s, "[^")
					if idx < 0 {
						out = append(out, Inline{Kind: Text, Text: s})
						break
					}
					end := strings.IndexByte(s[idx+2:], ']')
					if end <= 0 {
						out = append(out, Inline{Kind: Text, Text: s})
						break
					}
					label := s[idx+2 : idx+2+end]
					if n, ok := assign(label); ok {
						if idx > 0 {
							out = append(out, Inline{Kind: Text, Text: s[:idx]})
						}
						out = append(out, Inline{Kind: FootnoteRef, Text: label, Title: strconv.Itoa(n)})
						s = s[idx+2+end+1:]
						continue
					}
					out = append(out, Inline{Kind: Text, Text: s[:idx+2+end+1]})
					s = s[idx+2+end+1:]
				}
				continue
			}
			if len(in.Children) > 0 {
				in.Children = rewriteInlines(in.Children)
			}
			out = append(out, in)
		}
		return out
	}

	var walkBlocks func(bs []Block)
	walkBlocks = func(bs []Block) {
		for i := range bs {
			if len(bs[i].Inlines) > 0 {
				bs[i].Inlines = rewriteInlines(bs[i].Inlines)
			}
			if len(bs[i].Header) > 0 {
				for c := range bs[i].Header {
					bs[i].Header[c] = rewriteInlines(bs[i].Header[c])
				}
			}
			for r := range bs[i].Rows {
				for c := range bs[i].Rows[r] {
					bs[i].Rows[r][c] = rewriteInlines(bs[i].Rows[r][c])
				}
			}
			if len(bs[i].Children) > 0 {
				walkBlocks(bs[i].Children)
			}
		}
	}
	walkBlocks(blocks)

	if len(order) == 0 {
		return blocks
	}
	subOpts := opts
	subOpts.Footnotes = false
	items := make([]Block, 0, len(order))
	for i, label := range order {
		items = append(items, Block{
			Kind:     FootnoteItem,
			Number:   int32(i + 1),
			Info:     label,
			Children: parseWithOptions(defs[label], false, subOpts),
		})
	}
	return append(blocks, Block{Kind: FootnoteList, Children: items})
}

func containsFold(s, sub string) bool { return indexFold(s, sub) >= 0 }
func hasPrefixFold(s, sub string) bool {
	return len(s) >= len(sub) && strings.EqualFold(s[:len(sub)], sub)
}

func indexFold(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	if len(sub) > len(s) {
		return -1
	}
	firstLo := sub[0] | 0x20
	for i := 0; i <= len(s)-len(sub); i++ {
		if (s[i]|0x20) == firstLo && strings.EqualFold(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

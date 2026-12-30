package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// The inline parser is CommonMark's: text goes into a list of nodes as it
// is read, a run of *, _ or ~ as a node of its own on a stack of
// delimiters, and [ and ![ on a stack of brackets. A ] closes the bracket
// on top as a link when a destination follows, and emphasis is matched
// among the delimiters left, from the innermost out, when the text ends.

// inode is an inline as the parser builds it, in a list it can cut and
// splice.
type inode struct {
	kind        InlineKind
	text        string
	url, title  string
	first, last *inode // children
	prev, next  *inode
}

// delim is a run of delimiters on the stack.
type delim struct {
	node      *inode
	char      byte
	n, orig   int // left of the run, and its length as written
	seq       int // monotonic position on the stack, for openersBottom bounds
	canOpen   bool
	canClose  bool
	prev, nxt *delim
}

// bracket is a [ or ![ on the stack, waiting for its ].
type bracket struct {
	node   *inode
	prev   *bracket
	delims *delim // the delimiter on top when it was read
	image  bool
	active bool // false once a link closes around it: links do not nest
}

type inodeArena struct {
	slabs []*[64]inode
	slab  int
	idx   int
}

func (a *inodeArena) alloc() *inode {
	if a.slab >= len(a.slabs) {
		a.slabs = append(a.slabs, new([64]inode))
	}
	n := &a.slabs[a.slab][a.idx]
	a.idx++
	if a.idx == len(a.slabs[0]) {
		a.slab++
		a.idx = 0
	}
	return n
}

func (a *inodeArena) reset(maxSlabs int) {
	for i := range a.slab {
		clear(a.slabs[i][:])
	}
	if a.slab < len(a.slabs) && a.idx > 0 {
		clear(a.slabs[a.slab][:a.idx])
	}
	if len(a.slabs) > maxSlabs {
		clear(a.slabs[maxSlabs:])
		a.slabs = a.slabs[:maxSlabs]
	}
	a.slab, a.idx = 0, 0
}

type delimArena struct {
	slabs []*[32]delim
	slab  int
	idx   int
}

func (a *delimArena) alloc() *delim {
	if a.slab >= len(a.slabs) {
		a.slabs = append(a.slabs, new([32]delim))
	}
	d := &a.slabs[a.slab][a.idx]
	a.idx++
	if a.idx == len(a.slabs[0]) {
		a.slab++
		a.idx = 0
	}
	return d
}

func (a *delimArena) reset(maxSlabs int) {
	for i := range a.slab {
		clear(a.slabs[i][:])
	}
	if a.slab < len(a.slabs) && a.idx > 0 {
		clear(a.slabs[a.slab][:a.idx])
	}
	if len(a.slabs) > maxSlabs {
		clear(a.slabs[maxSlabs:])
		a.slabs = a.slabs[:maxSlabs]
	}
	a.slab, a.idx = 0, 0
}

type bracketArena struct {
	slabs []*[16]bracket
	slab  int
	idx   int
}

func (a *bracketArena) alloc() *bracket {
	if a.slab >= len(a.slabs) {
		a.slabs = append(a.slabs, new([16]bracket))
	}
	b := &a.slabs[a.slab][a.idx]
	a.idx++
	if a.idx == len(a.slabs[0]) {
		a.slab++
		a.idx = 0
	}
	return b
}

func (a *bracketArena) reset(maxSlabs int) {
	for i := range a.slab {
		clear(a.slabs[i][:])
	}
	if a.slab < len(a.slabs) && a.idx > 0 {
		clear(a.slabs[a.slab][:a.idx])
	}
	if len(a.slabs) > maxSlabs {
		clear(a.slabs[maxSlabs:])
		a.slabs = a.slabs[:maxSlabs]
	}
	a.slab, a.idx = 0, 0
}

type inlineParser struct {
	s             string
	pos           int
	tail          bool // the end of s is where a stream was cut
	opts          Options
	root          inode
	delims        *delim
	nextDelimSeq  int
	brackets      *bracket
	noTicks       map[int]bool // backtick runs of a length with no closer left
	inodes        inodeArena
	delimsArena   delimArena
	bracketsArena bracketArena
}

func (p *inlineParser) newInode(kind InlineKind) *inode {
	n := p.inodes.alloc()
	n.kind = kind
	return n
}

func (p *inlineParser) newDelim(c byte, n, seq int, prev *delim) *delim {
	d := p.delimsArena.alloc()
	d.char = c
	d.n = n
	d.orig = n
	d.seq = seq
	d.prev = prev
	return d
}

func (p *inlineParser) newBracket(node *inode, prev *bracket, delims *delim, image bool) *bracket {
	b := p.bracketsArena.alloc()
	b.node = node
	b.prev = prev
	b.delims = delims
	b.image = image
	b.active = true
	return b
}

func (p *inlineParser) resetCall() {
	p.s = ""
	p.pos = 0
	p.tail = false
	p.root = inode{}
	p.delims = nil
	p.nextDelimSeq = 0
	p.brackets = nil
	if len(p.noTicks) > 0 {
		clear(p.noTicks)
	}
	p.inodes.reset(8)
	p.delimsArena.reset(4)
	p.bracketsArena.reset(4)
}

func (p *inlineParser) resetPool() {
	if len(p.noTicks) > 64 {
		p.noTicks = nil
	}
	p.resetCall()
}

// parse parses the inline content s of a block using p's reusable scratch
// arenas; tail says it ends where a stream was cut, as ParseStream's last
// block does.
func (p *inlineParser) parse(s string, tail bool) []Inline {
	if s == "" {
		return nil
	}
	p.s = s
	p.pos = 0
	p.tail = tail
	p.root = inode{}
	p.delims = nil
	p.nextDelimSeq = 0
	p.brackets = nil
	if len(p.noTicks) > 0 {
		clear(p.noTicks)
	}
	for p.pos < len(s) {
		p.step()
	}
	if tail {
		// An open bracket at the cut is a link on its way; unlink it before
		// processEmphasis so wrapping open delimiters does not move it under
		// another parent where unlink would sever following siblings.
		for b := p.brackets; b != nil; b = b.prev {
			p.unlink(b.node)
		}
	}
	p.processEmphasis(nil, tail)
	out := convert(p.root.first)
	p.resetCall()
	return out
}

// append adds n at the end of the list.
func (p *inlineParser) append(n *inode) {
	n.prev = p.root.last
	if p.root.last != nil {
		p.root.last.next = n
	} else {
		p.root.first = n
	}
	p.root.last = n
}

// unlink takes n out of the list.
func (p *inlineParser) unlink(n *inode) {
	if n.prev != nil {
		n.prev.next = n.next
	} else if p.root.first == n {
		p.root.first = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else if p.root.last == n {
		p.root.last = n.prev
	}
	n.prev, n.next = nil, nil
}

// wrap moves the nodes after from up to the end of the list, or up to
// before to, into n, and puts n after from.
func (p *inlineParser) wrap(n, from, to *inode) {
	first := from.next
	var last *inode
	if to != nil {
		last = to.prev
	} else {
		last = p.root.last
	}
	if first != nil && first != to {
		n.first, n.last = first, last
		first.prev = nil
		if to != nil {
			to.prev = n
		} else {
			p.root.last = n
		}
		n.next = to
		last.next = nil
	} else {
		n.next = from.next
		if from.next != nil {
			from.next.prev = n
		} else {
			p.root.last = n
		}
	}
	from.next = n
	n.prev = from
}

// text adds s as text. Text read in pieces stays in pieces until convert
// joins them, once: joining as it is read would copy a long paragraph of
// escapes and entities once for each.
func (p *inlineParser) text(s string) {
	n := p.newInode(Text)
	n.text = s
	p.append(n)
}

// step reads what is at the position.
func (p *inlineParser) step() {
	switch p.s[p.pos] {
	case '\n':
		p.lineBreak(false)
	case '\\':
		if p.opts.Math && p.scanInlineMath() {
			return
		}
		p.scanEscape()
	case '$':
		if p.opts.Math && p.scanInlineMath() {
			return
		}
		p.text("$")
		p.pos++
	case '`':
		p.codeSpan()
	case '*', '_', '~':
		p.delimiterRun(p.s[p.pos])
	case '[':
		p.openBracket(false, 1)
	case '!':
		p.scanBang()
	case ']':
		p.closeBracket()
	case '<':
		p.scanAngle()
	case '&':
		p.entity()
	default:
		p.scanText()
	}
}

// scanEscape reads a backslash: a hard break before a line ending, an
// escaped punctuation as itself, else the backslash as text.
func (p *inlineParser) scanEscape() {
	s := p.s
	switch {
	case p.pos+1 < len(s) && s[p.pos+1] == '\n':
		p.pos++
		p.lineBreak(true)
	case p.pos+1 < len(s) && isPunct(s[p.pos+1]):
		p.text(s[p.pos+1 : p.pos+2])
		p.pos += 2
	default:
		p.text(`\`)
		p.pos++
	}
}

// scanBang reads a !: an image bracket before [, else the ! as text.
func (p *inlineParser) scanBang() {
	if p.pos+1 < len(p.s) && p.s[p.pos+1] == '[' {
		p.openBracket(true, 2)
		return
	}
	p.text("!")
	p.pos++
}

// scanAngle reads a <: an autolink when one follows, else the < as text.
func (p *inlineParser) scanAngle() {
	if !p.autolink() {
		p.text("<")
		p.pos++
	}
}

// scanStop marks bytes where scanText must pause: 1 for inline syntax
// characters, 2 for 'w'/'h' where an extended autolink may start.
var scanStop = [256]uint8{
	'\n': 1, '\\': 1, '`': 1, '*': 1, '_': 1, '~': 1,
	'[': 1, '!': 1, ']': 1, '<': 1, '&': 1,
	'w': 2, 'h': 2,
	'$': 3,
}

// hasAutolinkPrefix reports whether s begins with an extended autolink prefix
// ("www.", "http://", or "https://"), matching autolinkPrefix.
func hasAutolinkPrefix(s string) bool {
	if len(s) < 4 {
		return false
	}
	if s[0] == 'w' {
		return s[1] == 'w' && s[2] == 'w' && s[3] == '.'
	}
	if s[0] == 'h' && len(s) >= 7 && s[1] == 't' && s[2] == 't' && s[3] == 'p' {
		return (s[4] == ':' && s[5] == '/' && s[6] == '/') ||
			(len(s) >= 8 && s[4] == 's' && s[5] == ':' && s[6] == '/' && s[7] == '/')
	}
	return false
}

// scanText reads a run of plain text, stopping where an extended autolink
// may start.
func (p *inlineParser) scanText() {
	s := p.s
	if scanStop[s[p.pos]] == 2 && p.wordStart(p.pos) && hasAutolinkPrefix(s[p.pos:]) && p.extendedAutolink() {
		return
	}
	j := p.pos + 1
	for j < len(s) {
		if k := scanStop[s[j]]; k != 0 {
			if k == 1 || (k == 3 && p.opts.Math) || (k == 2 && p.wordStart(j) && hasAutolinkPrefix(s[j:])) {
				break
			}
		}
		j++
	}
	p.text(s[p.pos:j])
	p.pos = j
}

// isPunct reports whether c is ASCII punctuation, which a backslash
// escapes.
func isPunct(c byte) bool {
	return c >= '!' && c <= '/' || c >= ':' && c <= '@' || c >= '[' && c <= '`' || c >= '{' && c <= '~'
}

// lineBreak reads a line ending: a hard break after a backslash or two
// spaces, else a soft one. The spaces around it are dropped.
func (p *inlineParser) lineBreak(hard bool) {
	if l := p.root.last; l != nil && l.kind == Text {
		trimmed := strings.TrimRight(l.text, " ")
		hard = hard || len(l.text)-len(trimmed) >= 2
		l.text = trimmed
	}
	kind := SoftBreak
	if hard {
		kind = HardBreak
	}
	p.append(p.newInode(kind))
	p.pos++
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}

// codeSpan reads a run of backticks: a code span up to the next run as
// long, or the run as text when none follows.
func (p *inlineParser) codeSpan() {
	s := p.s
	start := p.pos
	n := run(s[start:], '`')
	after := start + n
	if !p.noTicks[n] {
		for i := after; i < len(s); {
			if s[i] != '`' {
				i++
				continue
			}
			j := i + run(s[i:], '`')
			if j-i == n {
				cn := p.newInode(CodeSpan)
				cn.text = codeText(s[after:i])
				p.append(cn)
				p.pos = j
				return
			}
			i = j
		}
		if p.noTicks == nil {
			p.noTicks = map[int]bool{}
		}
		p.noTicks[n] = true
	}
	if p.tail {
		// A code span the stream has not closed yet runs to the cut.
		if after < len(s) {
			cn := p.newInode(CodeSpan)
			cn.text = strings.TrimPrefix(strings.ReplaceAll(s[after:], "\n", " "), " ")
			p.append(cn)
		}
		p.pos = len(s)
		return
	}
	p.text(s[start:after])
	p.pos = after
}

// codeText is a code span's content: line endings as spaces, and one space
// at each end stripped when both have one and it is not all spaces.
func codeText(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) >= 2 && s[0] == ' ' && s[len(s)-1] == ' ' && strings.Trim(s, " ") != "" {
		s = s[1 : len(s)-1]
	}
	return s
}

// delimiterRun reads a run of *, _ or ~ and puts it on the stack, with
// whether it may open or close emphasis by what is on either side of it.
func (p *inlineParser) delimiterRun(c byte) {
	s := p.s
	start := p.pos
	n := run(s[start:], c)
	if c == '~' && p.opts.DoubleTildeStrike && n != 2 {
		p.text(s[start : start+n])
		p.pos = start + n
		return
	}
	p.pos += n
	if c == '~' && n > 2 {
		p.text(s[start:p.pos])
		return
	}
	before, after := p.flanking(s, start)
	left := !isSpace(after) && (!isPunctuation(after) || isSpace(before) || isPunctuation(before))
	right := !isSpace(before) && (!isPunctuation(before) || isSpace(after) || isPunctuation(after))
	p.nextDelimSeq++
	d := p.newDelim(c, n, p.nextDelimSeq, p.delims)
	if c == '_' {
		d.canOpen = left && (!right || isPunctuation(before))
		d.canClose = right && (!left || isPunctuation(after))
	} else {
		d.canOpen, d.canClose = left, right
	}
	dn := p.newInode(Text)
	dn.text = s[start:p.pos]
	d.node = dn
	p.append(d.node)
	if p.delims != nil {
		p.delims.nxt = d
	}
	p.delims = d
}

// flanking reads the runes on either side of the delimiter run that ends
// the text before start.
func (p *inlineParser) flanking(s string, start int) (before, after rune) {
	before, after = ' ', ' '
	if start > 0 {
		before, _ = utf8.DecodeLastRuneInString(s[:start])
	}
	if p.pos < len(s) {
		after, _ = utf8.DecodeRuneInString(s[p.pos:])
	} else if p.tail {
		// What follows a run at the cut has not arrived; it may open.
		after = 'a'
	}
	return before, after
}

// isSpace reports whether r is Unicode whitespace, as the flanking rules
// read it.
func isSpace(r rune) bool { return unicode.IsSpace(r) }

// isPunctuation reports whether r is Unicode punctuation or a symbol, as
// the flanking rules read it.
func isPunctuation(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }

// removeDelim takes d off the stack; its node stays, as text.
func (p *inlineParser) removeDelim(d *delim) {
	if d.prev != nil {
		d.prev.nxt = d.nxt
	}
	if d.nxt != nil {
		d.nxt.prev = d.prev
	} else if p.delims == d {
		p.delims = d.prev
	}
	d.prev, d.nxt = nil, nil
}

// processEmphasis matches the delimiters above bottom on the stack into
// emphasis, strong emphasis and strikethrough, and takes them all off it.
// With closeOpen, those left open are closed at the end of the text, and
// a run with nothing after it is left out.
func (p *inlineParser) processEmphasis(bottom *delim, closeOpen bool) {
	// openersBottom remembers, for each kind of closer, the highest sequence
	// number down the stack where a search for its opener found none, so the
	// next search stops there even if earlier delimiters are removed or
	// spliced out: the matching stays linear rather than quadratic.
	var openersBottom [18]int
	bottomSeq := 0
	if bottom != nil {
		bottomSeq = bottom.seq
	}
	for i := range openersBottom {
		openersBottom[i] = bottomSeq
	}
	closer := p.delims
	if closer == bottom {
		closer = nil
	}
	for closer != nil && closer.prev != bottom {
		closer = closer.prev
	}
	for closer != nil {
		if !closer.canClose {
			closer = closer.nxt
			continue
		}
		idx := bottomIndex(closer)
		opener := p.findOpener(closer, openersBottom[idx])
		if opener == nil {
			if closer.prev != nil && closer.prev.seq > openersBottom[idx] {
				openersBottom[idx] = closer.prev.seq
			}
			next := closer.nxt
			if !closer.canOpen {
				p.removeDelim(closer)
			}
			closer = next
			continue
		}
		closer = p.matchPair(opener, closer)
	}
	if closeOpen {
		p.closeOpenDelims(bottom)
	}
	for p.delims != nil && p.delims != bottom {
		p.removeDelim(p.delims)
	}
}

// findOpener searches the stack above stop for a delimiter that pairs
// with closer.
func (p *inlineParser) findOpener(closer *delim, stop int) *delim {
	for o := closer.prev; o != nil && o.seq > stop; o = o.prev {
		if o.char != closer.char || !o.canOpen {
			continue
		}
		if closer.char == '~' {
			if o.n == closer.n {
				return o
			}
			continue
		}
		// The rule of three: a run that may both open and close does not
		// pair with one whose lengths would add to a multiple of three,
		// unless both are such multiples.
		if (o.canClose || closer.canOpen) && (o.orig+closer.orig)%3 == 0 && !(o.orig%3 == 0 && closer.orig%3 == 0) {
			continue
		}
		return o
	}
	return nil
}

// matchPair wraps the nodes between opener and closer in the emphasis
// their runs make, spends the delimiters used, and returns the closer to
// continue with.
func (p *inlineParser) matchPair(opener, closer *delim) *delim {
	use, kind := 1, Emphasis
	switch {
	case closer.char == '~':
		use, kind = closer.n, Strike
	case closer.n >= 2 && opener.n >= 2:
		use, kind = 2, Strong
	}
	opener.n -= use
	closer.n -= use
	opener.node.text = opener.node.text[:opener.n]
	closer.node.text = closer.node.text[:closer.n]
	p.wrap(p.newInode(kind), opener.node, closer.node)
	// The delimiters between are inside the emphasis now, as text.
	opener.nxt, closer.prev = closer, opener
	if opener.n == 0 {
		p.unlink(opener.node)
		p.removeDelim(opener)
	}
	if closer.n == 0 {
		next := closer.nxt
		p.unlink(closer.node)
		p.removeDelim(closer)
		return next
	}
	return closer
}

// closeOpenDelims closes what is still open at the end of the text, the
// innermost first.
func (p *inlineParser) closeOpenDelims(bottom *delim) {
	for d := p.delims; d != nil && d != bottom; d = d.prev {
		if !d.canOpen || d.n == 0 {
			continue
		}
		if d.node.next == nil {
			d.node.text = ""
			continue
		}
		switch {
		case d.char == '~':
			p.wrap(p.newInode(Strike), d.node, nil)
		case d.n == 1:
			p.wrap(p.newInode(Emphasis), d.node, nil)
		default:
			p.wrap(p.newInode(Strong), d.node, nil)
			if d.n >= 3 {
				p.wrap(p.newInode(Emphasis), d.node, nil)
			}
		}
		d.node.text = ""
	}
}

// bottomIndex is the slot of openersBottom for a closer like d.
func bottomIndex(d *delim) int {
	i := 0
	switch d.char {
	case '_':
		i = 6
	case '~':
		i = 12
	}
	if d.canOpen {
		i += 3
	}
	return i + d.orig%3
}

// openBracket reads a [ or ![, of width bytes.
func (p *inlineParser) openBracket(image bool, width int) {
	n := p.newInode(Text)
	n.text = p.s[p.pos : p.pos+width]
	p.append(n)
	p.brackets = p.newBracket(n, p.brackets, p.delims, image)
	p.pos += width
}

// closeBracket reads a ]: the bracket on top and what follows it become a
// link when a destination follows, else the ] is text.
func (p *inlineParser) closeBracket() {
	p.pos++
	b := p.brackets
	if b == nil {
		p.text("]")
		return
	}
	p.brackets = b.prev
	if !b.active {
		p.text("]")
		return
	}
	url, title, end, ok, cut := p.linkTail(p.pos)
	if !ok && !(cut && p.tail) {
		p.text("]")
		return
	}
	kind := Link
	if b.image {
		kind = Image
	}
	link := p.newInode(kind)
	link.url = url
	link.title = title
	p.processEmphasis(b.delims, false)
	p.wrap(link, b.node, nil)
	p.unlink(b.node)
	p.pos = end
	if !b.image {
		p.deactivateLinks()
	}
}

// deactivateLinks marks all open non-image brackets inactive: a link holds
// no other link, so the brackets before it cannot close around it.
func (p *inlineParser) deactivateLinks() {
	for o := p.brackets; o != nil; o = o.prev {
		if !o.image {
			o.active = false
		}
	}
}

// linkTail reads an inline link's (destination "title") at i. cut reports
// that the text ended inside it before anything made it not one.
func (p *inlineParser) linkTail(i int) (url, title string, end int, ok, cut bool) {
	s := p.s
	if i >= len(s) || s[i] != '(' {
		return
	}
	i = skipSpace(s, i+1)
	if i >= len(s) {
		return "", "", len(s), false, true
	}
	// The destination: in <angle brackets>, or up to a space with its
	// parentheses balanced.
	var cutDest bool
	url, i, cutDest = linkURL(s, i)
	if cutDest {
		return "", "", len(s), false, true
	}
	if url == "" && i == 0 {
		return
	}
	j := skipSpace(s, i)
	if j >= len(s) {
		return "", "", len(s), false, true
	}
	title, j, titleCut := linkTitle(s, i, j)
	if titleCut {
		return "", "", len(s), false, true
	}
	if j < 0 {
		return
	}
	if j >= len(s) {
		return "", "", len(s), false, true
	}
	if s[j] != ')' {
		return "", "", 0, false, false
	}
	return url, title, j + 1, true, false
}

// linkURL reads the destination of an inline link at i of s: its text and
// where it ends. It returns i == 0 when s does not start one.
func linkURL(s string, i int) (url string, next int, cut bool) {
	switch {
	case s[i] == '<':
		return angleURL(s, i)
	default:
		return plainURL(s, i)
	}
}

// angleURL reads a <destination>.
func angleURL(s string, i int) (url string, next int, cut bool) {
	j := i + 1
	for ; j < len(s) && s[j] != '>'; j++ {
		switch s[j] {
		case '\\':
			j++
		case '\n', '<':
			return "", 0, false
		}
	}
	if j >= len(s) {
		return "", 0, true
	}
	return unescape(s[i+1 : j]), j + 1, false
}

// plainURL reads a destination up to a space, its parentheses balanced.
func plainURL(s string, i int) (url string, next int, cut bool) {
	j, stopped := scanDest(s, i)
	if !stopped {
		if j >= len(s) {
			return "", 0, true
		}
		return "", 0, false
	}
	return unescape(s[i:j]), j, false
}

// scanDest scans a bare link destination from i: escapes and balanced
// parentheses are consumed, and it stops at a space or the ) that closes
// the link. stopped reports a stop that ends the destination.
func scanDest(s string, i int) (j int, stopped bool) {
	depth := 0
	j = i
	for ; j < len(s); j++ {
		switch c := s[j]; {
		case c == '\\' && j+1 < len(s) && isPunct(s[j+1]):
			j++
		case c == '(':
			depth++
			if depth > 32 {
				return 0, false
			}
		case c == ')':
			if depth == 0 {
				return j, true
			}
			depth--
		case c <= ' ':
			return j, true
		}
	}
	return j, false
}

// linkTitle reads the title after a destination, when a quote, 'quote' or
// (title) follows j, and returns where the title ends. It returns cut when
// the text ends inside the title, and next < 0 when it is malformed.
func linkTitle(s string, i, j int) (title string, next int, cut bool) {
	if j <= i || (s[j] != '"' && s[j] != '\'' && s[j] != '(') {
		return "", j, false
	}
	closing := s[j]
	if closing == '(' {
		closing = ')'
	}
	k := j + 1
	for ; k < len(s) && s[k] != closing; k++ {
		if s[k] == '\\' {
			k++
		} else if closing == ')' && s[k] == '(' {
			return "", -1, false
		}
	}
	if k >= len(s) {
		return "", -1, true
	}
	return unescape(s[j+1 : k]), skipSpace(s, k+1), false
}

// skipSpace skips spaces, tabs and at most one line ending.
func skipSpace(s string, i int) int {
	newline := false
	for i < len(s) {
		switch s[i] {
		case ' ', '\t':
		case '\n':
			if newline {
				return i
			}
			newline = true
		default:
			return i
		}
		i++
	}
	return i
}

// autolink reads <scheme:destination> or <address@example.com> as a link.
func (p *inlineParser) autolink() bool {
	s := p.s
	j := p.pos + 1
	for j < len(s) && s[j] != '>' && s[j] != '<' && s[j] > ' ' {
		j++
	}
	if j >= len(s) || s[j] != '>' {
		return false
	}
	inner := s[p.pos+1 : j]
	var url string
	switch {
	case isURI(inner):
		url = inner
	case isEmail(inner):
		url = "mailto:" + inner
	default:
		return false
	}
	link := p.newInode(Link)
	link.url = url
	tn := p.newInode(Text)
	tn.text = inner
	link.first = tn
	link.last = tn
	p.append(link)
	p.deactivateLinks()
	p.pos = j + 1
	return true
}

// isURI reports whether s is an absolute URI as an autolink takes one: a
// scheme of 2 to 32 characters, a colon, and no spaces or angle brackets.
func isURI(s string) bool {
	colon := strings.IndexByte(s, ':')
	if colon < 2 || colon > 32 {
		return false
	}
	for i := range colon {
		c := s[i]
		letter := c|0x20 >= 'a' && c|0x20 <= 'z'
		if i == 0 && !letter || !letter && !(c >= '0' && c <= '9') && c != '+' && c != '.' && c != '-' {
			return false
		}
	}
	return true
}

// isEmail reports whether s is an email address as an autolink takes one.
func isEmail(s string) bool {
	local, domain, ok := strings.Cut(s, "@")
	if !ok || local == "" || domain == "" {
		return false
	}
	for i := 0; i < len(local); i++ {
		c := local[i]
		if !(isAlnum(c) || strings.IndexByte(".!#$%&'*+/=?^_`{|}~-", c) >= 0) {
			return false
		}
	}
	for label := range strings.SplitSeq(domain, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			if !isAlnum(label[i]) && label[i] != '-' {
				return false
			}
		}
	}
	return true
}

func isAlnum(c byte) bool { return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z' }

// wordStart reports whether i of the text starts a word, where GitHub's
// extended autolinks may start: at the start, or after a space or one of
// *, _, ~ and (.
func (p *inlineParser) wordStart(i int) bool {
	if i == 0 {
		return true
	}
	switch p.s[i-1] {
	case ' ', '\t', '\n', '*', '_', '~', '(':
		return true
	}
	return false
}

// extendedAutolink reads a www. or http(s):// address that is not in
// angle brackets as a link, as GitHub does.
func (p *inlineParser) extendedAutolink() bool {
	s := p.s[p.pos:]
	prefix, scheme, ok := autolinkPrefix(s)
	if !ok {
		return false
	}
	end := 0
	for end < len(s) && s[end] > ' ' && s[end] != '<' && (p.brackets == nil || s[end] != ']') {
		end++
	}
	link := trimLinkEnd(s[:end])
	if len(link) <= scheme || !validDomain(autolinkHost(link[scheme:])) {
		return false
	}
	n := p.newInode(Link)
	n.url = prefix + link
	tn := p.newInode(Text)
	tn.text = link
	n.first = tn
	n.last = tn
	p.append(n)
	p.deactivateLinks()
	p.pos += len(link)
	return true
}

// autolinkPrefix is the scheme prefix an extended autolink starting s
// takes, and the length of the scheme in it.
func autolinkPrefix(s string) (prefix string, scheme int, ok bool) {
	switch {
	case strings.HasPrefix(s, "www."):
		return "http://", 0, true
	case strings.HasPrefix(s, "http://"):
		return "", len("http://"), true
	case strings.HasPrefix(s, "https://"):
		return "", len("https://"), true
	}
	return "", 0, false
}

// trimLinkEnd drops the punctuation at the end of an extended autolink
// that ends its sentence, not the address: trailing punctuation, a closing
// parenthesis the address did not open, and an entity.
func trimLinkEnd(link string) string {
	for {
		trimmed := strings.TrimRight(link, "?!.,:*_~'\"")
		if strings.HasSuffix(trimmed, ")") && strings.Count(trimmed, ")") > strings.Count(trimmed, "(") {
			trimmed = trimmed[:len(trimmed)-1]
		}
		if strings.HasSuffix(trimmed, ";") {
			if amp := strings.LastIndexByte(trimmed, '&'); amp >= 0 && isEntityName(trimmed[amp+1:len(trimmed)-1]) {
				trimmed = trimmed[:amp]
			}
		}
		if trimmed == link {
			return link
		}
		link = trimmed
	}
}

// autolinkHost is the host part of an extended autolink.
func autolinkHost(link string) string {
	if i := strings.IndexAny(link, "/?#:"); i >= 0 {
		return link[:i]
	}
	return link
}

// validDomain reports whether host is a domain an extended autolink may
// name: two or more labels of letters, digits, - and _, with no _ in the
// last two.
func validDomain(host string) bool {
	count := 0
	prevUnderscore, curUnderscore := false, false
	for l := range strings.SplitSeq(host, ".") {
		if l == "" {
			return false
		}
		hasUnderscore := false
		for j := 0; j < len(l); j++ {
			c := l[j]
			if !isAlnum(c) && c != '-' && c != '_' && c < 0x80 {
				return false
			}
			if c == '_' {
				hasUnderscore = true
			}
		}
		prevUnderscore, curUnderscore = curUnderscore, hasUnderscore
		count++
	}
	return count >= 2 && !prevUnderscore && !curUnderscore
}

// countInlines counts the Inline values convert will emit for the sibling list
// starting at first, so convert allocates the exact capacity once.
func countInlines(first *inode) int {
	count := 0
	for n := first; n != nil; n = n.next {
		if n.kind == Text {
			nonEmpty := n.text != ""
			for n.next != nil && n.next.kind == Text {
				n = n.next
				if n.text != "" {
					nonEmpty = true
				}
			}
			if nonEmpty {
				count++
			}
			continue
		}
		count++
	}
	return count
}

// convert makes Inlines of the list from first, joining text that ended
// up side by side and leaving out what ended up empty.
func convert(first *inode) []Inline {
	total := countInlines(first)
	if total == 0 {
		return nil
	}
	out := make([]Inline, 0, total)
	var b strings.Builder
	for n := first; n != nil; n = n.next {
		switch n.kind {
		case Text:
			n = convertText(n, &b, &out)
		case CodeSpan, SoftBreak, HardBreak:
			out = append(out, Inline{Kind: n.kind, Text: n.text})
		case MathInline:
			out = append(out, Inline{Kind: n.kind, Text: n.text, URL: n.url, Title: n.title})
		default:
			out = append(out, Inline{Kind: n.kind, URL: n.url, Title: n.title, Children: convert(n.first)})
		}
	}
	return out
}

// convertText appends the text of n and the text nodes after it, joined,
// and returns the last of them.
func convertText(n *inode, b *strings.Builder, out *[]Inline) *inode {
	if n.next == nil || n.next.kind != Text {
		if n.text != "" {
			*out = append(*out, Inline{Kind: Text, Text: n.text})
		}
		return n
	}
	b.Reset()
	for {
		b.WriteString(n.text)
		if n.next == nil || n.next.kind != Text {
			break
		}
		n = n.next
	}
	if b.Len() > 0 {
		*out = append(*out, Inline{Kind: Text, Text: b.String()})
	}
	return n
}

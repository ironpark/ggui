package i18n

import (
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/robustio"
)

// Change is what Write does to one catalog: the translations it sets and
// the keys it takes out.
type Change struct {
	Catalog *Catalog
	// Messages are the translations to set, by key: one the catalog has
	// is replaced, the rest are added. Plurals are the same for plural
	// messages, each holding every form the entry is to have.
	Messages map[string]string
	Plurals  map[string]Forms
	// Remove and RemovePlurals are the keys to take out.
	Remove, RemovePlurals []string

	// Unwritten and UnwrittenPlurals are the keys Write left as they
	// were, in a Go catalog: those whose translation is not a literal,
	// every key of a table that is not a literal itself, and a new key
	// of a table with keys that are not literals, which may be it.
	Unwritten, UnwrittenPlurals []string
}

// empty reports whether the change changes nothing.
func (ch *Change) empty() bool {
	return len(ch.Messages)+len(ch.Plurals)+len(ch.Remove)+len(ch.RemovePlurals) == 0
}

// Write applies changes to the catalogs' files and to the catalogs
// themselves. A JSON catalog is written again whole, its keys sorted. A
// Go catalog's file is edited where its literal is and formatted as gofmt
// does: an entry is added in the order of the keys when the table's keys
// are in order, else at its end, and everything else is left as written,
// comments included. A Go catalog's file is read again as it is now, so
// the catalogs must be those of a scan just made.
func Write(changes ...*Change) error {
	files := map[string][]*Change{}
	var paths []string
	for _, ch := range changes {
		if ch.empty() {
			continue
		}
		c := ch.Catalog
		if !c.Go {
			ch.apply()
			if err := c.WriteJSON(); err != nil {
				return err
			}
			continue
		}
		if files[c.Path] == nil {
			paths = append(paths, c.Path)
		}
		files[c.Path] = append(files[c.Path], ch)
	}
	for _, p := range paths {
		if err := writeGo(p, files[p]); err != nil {
			return err
		}
	}
	return nil
}

// apply makes the change to the catalog's tables in memory.
func (ch *Change) apply() {
	c := ch.Catalog
	if c.Messages == nil {
		c.Messages = map[string]string{}
	}
	if c.Plurals == nil {
		c.Plurals = map[string]Forms{}
	}
	left := func(keys []string) map[string]bool {
		m := make(map[string]bool, len(keys))
		for _, k := range keys {
			m[k] = true
		}
		return m
	}
	unwritten, unwrittenPlurals := left(ch.Unwritten), left(ch.UnwrittenPlurals)
	for k, v := range ch.Messages {
		if !unwritten[k] {
			c.Messages[k] = v
		}
	}
	for k, f := range ch.Plurals {
		if !unwrittenPlurals[k] {
			c.Plurals[k] = f
		}
	}
	for _, k := range ch.Remove {
		if !unwritten[k] {
			delete(c.Messages, k)
		}
	}
	for _, k := range ch.RemovePlurals {
		if !unwrittenPlurals[k] {
			delete(c.Plurals, k)
		}
	}
}

// writeGo edits the catalog literals of one Go file.
func writeGo(path string, changes []*Change) error {
	src, err := robustio.ReadFile(path)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return err
	}
	g := &goFile{src: src, fset: fset}
	lits := map[int]*ast.CompositeLit{}
	ast.Inspect(file, func(n ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok {
			lits[g.off(lit.Pos())] = lit
		}
		return true
	})
	for _, ch := range changes {
		lit := lits[ch.Catalog.off]
		if lit == nil {
			return fmt.Errorf("%s changed since it was read: the catalog at line %d is not there", path, ch.Catalog.Line)
		}
		// The same place may hold another catalog by now, or other
		// entries: what was read of it would be written over them.
		if string(src[g.off(lit.Pos()):g.off(lit.End())]) != ch.Catalog.text {
			return fmt.Errorf("%s changed since it was read: the catalog at line %d is not as it was", path, ch.Catalog.Line)
		}
		g.change(lit, ch)
	}
	out, err := g.result()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, ch := range changes {
		ch.apply()
	}
	if string(out) == string(src) {
		return nil
	}
	return replaceFile(path, out)
}

// replaceFile writes data to path whole, keeping its mode: a reader never
// sees half of it.
func replaceFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	if err := errors.Join(werr, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := robustio.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// goFile is a Go file being edited: its source and the edits to make,
// each replacing a range of it.
type goFile struct {
	src   []byte
	fset  *token.FileSet
	edits []goEdit
}

// goEdit replaces src[start:end] with text. seq keeps the edits that
// insert at one place in the order they were made.
type goEdit struct {
	start, end int
	text       string
	seq        int
}

func (g *goFile) off(p token.Pos) int { return g.fset.Position(p).Offset }

func (g *goFile) edit(start, end int, text string) {
	g.edits = append(g.edits, goEdit{start: start, end: end, text: text, seq: len(g.edits)})
}

// result applies the edits and formats the file.
func (g *goFile) result() ([]byte, error) {
	if len(g.edits) == 0 {
		return g.src, nil
	}
	// In the order of the source; of those at one place, what is put in
	// comes before what is replaced, in the order it was queued.
	slices.SortFunc(g.edits, func(a, b goEdit) int {
		if a.start != b.start {
			return a.start - b.start
		}
		if za, zb := a.end == a.start, b.end == b.start; za != zb {
			if za {
				return -1
			}
			return 1
		}
		return a.seq - b.seq
	})
	// Two removals may share the comma between two neighbours.
	edits := g.edits[:1]
	for _, e := range g.edits[1:] {
		last := &edits[len(edits)-1]
		if e.text == "" && last.text == "" && e.start < last.end {
			last.end = max(last.end, e.end)
			continue
		}
		edits = append(edits, e)
	}
	// In one pass: what is between the edits is copied once, however
	// many there are.
	size := len(g.src)
	for _, e := range edits {
		size += len(e.text)
	}
	out := make([]byte, 0, size)
	at := 0
	for _, e := range edits {
		if e.start < at {
			return nil, fmt.Errorf("two edits of the catalog overlap at byte %d", e.start)
		}
		out = append(out, g.src[at:e.start]...)
		out = append(out, e.text...)
		at = e.end
	}
	out = append(out, g.src[at:]...)
	formatted, err := format.Source(out)
	if err != nil {
		return nil, fmt.Errorf("the edited catalog does not parse: %w", err)
	}
	return formatted, nil
}

// change queues the edits of one catalog literal.
func (g *goFile) change(lit *ast.CompositeLit, ch *Change) {
	fields := map[string]*ast.KeyValueExpr{}
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				fields[id.Name] = kv
			}
		}
	}
	// The package's name in this file, for a table that has to be made.
	pkg := ""
	if sel, ok := lit.Type.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			pkg = id.Name + "."
		}
	}
	var newFields []string
	table(g, fields["Messages"], &ch.Unwritten, ch.Messages, ch.Remove, strconv.Quote,
		func(entries []string) {
			newFields = append(newFields, "Messages: map[string]string{\n"+strings.Join(entries, ",\n")+",\n}")
		})
	table(g, fields["Plurals"], &ch.UnwrittenPlurals, ch.Plurals, ch.RemovePlurals, formsLiteral,
		func(entries []string) {
			newFields = append(newFields, "Plurals: map[string]"+pkg+"Forms{\n"+strings.Join(entries, ",\n")+",\n}")
		})
	if len(newFields) > 0 {
		var last ast.Expr
		if len(lit.Elts) > 0 {
			last = lit.Elts[len(lit.Elts)-1]
		}
		g.insert(lit, last, newFields)
	}
}

// formsLiteral writes a plural message's forms as an i18n.Forms literal
// inside a table, the type left out, the forms that are set in CLDR's
// order; Other alone, empty, when none is.
func formsLiteral(f Forms) string {
	var parts []string
	for _, name := range FormNames {
		if v := f[name]; v != "" {
			parts = append(parts, strings.ToUpper(name[:1])+name[1:]+": "+strconv.Quote(v))
		}
	}
	if len(parts) == 0 {
		return `{Other: ""}`
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// table queues the edits of one table of a catalog literal, field, which
// is nil when the catalog has none: makeField is then given the entries
// of a new one. unwritten takes the keys it leaves as they were.
func table[V any](g *goFile, field *ast.KeyValueExpr, unwritten *[]string, set map[string]V, remove []string, value func(V) string, makeField func([]string)) {
	if len(set)+len(remove) == 0 {
		return
	}
	keys := sortedKeys(set)
	entry := func(k string) string { return strconv.Quote(k) + ": " + value(set[k]) }
	if field == nil {
		if len(keys) > 0 {
			entries := make([]string, len(keys))
			for i, k := range keys {
				entries[i] = entry(k)
			}
			makeField(entries)
		}
		return
	}
	lit, ok := ast.Unparen(field.Value).(*ast.CompositeLit)
	if !ok {
		// A table built elsewhere: nothing here to edit.
		*unwritten = append(*unwritten, keys...)
		*unwritten = append(*unwritten, remove...)
		return
	}
	// The entries the table has, by key, and whether its keys are in
	// order, which says where a new one goes.
	have := map[string]*ast.KeyValueExpr{}
	var order []string
	// A key that is not a literal, a constant say, may be any of the keys
	// to add: one written beside it could be the same key twice, which
	// does not compile.
	named := false
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if k, ok := literal(kv.Key); ok {
				have[k] = kv
				order = append(order, k)
			} else {
				named = true
			}
		}
	}
	sorted := slices.IsSorted(order)
	// An entry on its way out is no place to put one after: the lines it
	// takes with it would take the new entry's too.
	leaving := map[ast.Expr]bool{}
	for _, k := range remove {
		if kv := have[k]; kv != nil {
			if _, set := set[k]; !set {
				leaving[kv] = true
			}
		}
	}
	stays := func(e ast.Expr) bool { return !leaving[e] }
	added := map[ast.Expr][]string{} // by the entry each follows; nil for the first place
	var anchors []ast.Expr
	for _, k := range keys {
		if kv := have[k]; kv != nil {
			if !literalValue(kv.Value) {
				*unwritten = append(*unwritten, k)
				continue
			}
			g.edit(g.off(kv.Value.Pos()), g.off(kv.Value.End()), value(set[k]))
			continue
		}
		if named {
			*unwritten = append(*unwritten, k)
			continue
		}
		var prev ast.Expr
		if sorted {
			// After the last entry whose key comes before k: the
			// entries without a literal key stay where they are.
			for _, e := range lit.Elts {
				kv, ok := e.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if ek, ok := literal(kv.Key); ok && ek < k && stays(e) {
					prev = e
				}
			}
		} else if i := xlast(lit.Elts, stays); i >= 0 {
			prev = lit.Elts[i]
		}
		if _, seen := added[prev]; !seen {
			anchors = append(anchors, prev)
		}
		added[prev] = append(added[prev], entry(k))
	}
	for _, prev := range anchors {
		g.insert(lit, prev, added[prev])
	}
	// A key both set and taken out is set: the translation given is the
	// later word on it.
	for _, k := range remove {
		if kv := have[k]; kv != nil && leaving[kv] {
			g.remove(lit, kv)
		}
	}
}

// xlast is the index of the last of list that keep holds for, or -1.
func xlast[E any](list []E, keep func(E) bool) int {
	for i := len(list) - 1; i >= 0; i-- {
		if keep(list[i]) {
			return i
		}
	}
	return -1
}

// literalValue reports whether a translation is written out: a string of
// literals, or a Forms literal of them. One that is not is the program's
// to compute, and is left alone.
func literalValue(e ast.Expr) bool {
	if _, ok := literal(e); ok {
		return true
	}
	_, ok := goForms(e)
	return ok
}

// lineRest looks at what follows offset i on its line: whether only a
// comma, space and a line comment do, and where the line ends.
func (g *goFile) lineRest(i int) (eol int, alone bool) {
	j := i
	skipSpace := func() {
		for j < len(g.src) && (g.src[j] == ' ' || g.src[j] == '\t' || g.src[j] == '\r') {
			j++
		}
	}
	skipSpace()
	if j < len(g.src) && g.src[j] == ',' {
		j++
		skipSpace()
	}
	if j+1 < len(g.src) && g.src[j] == '/' && g.src[j+1] == '/' {
		for j < len(g.src) && g.src[j] != '\n' {
			j++
		}
	}
	if j < len(g.src) && g.src[j] != '\n' {
		return 0, false
	}
	return j, true
}

// insert queues entries, each "key: value" without its comma, into lit
// after its element prev, or as its first elements when prev is nil.
func (g *goFile) insert(lit *ast.CompositeLit, prev ast.Expr, entries []string) {
	at := g.off(lit.Lbrace) + 1
	if prev != nil {
		at = g.off(prev.End())
	}
	if eol, alone := g.lineRest(at); alone {
		// On lines of their own, after the line prev ends on: a comment
		// that follows it stays with it.
		g.edit(eol, eol, "\n"+strings.Join(entries, ",\n")+",")
		return
	}
	switch {
	case prev != nil:
		g.edit(at, at, ", "+strings.Join(entries, ", "))
	case len(lit.Elts) == 0:
		g.edit(at, at, "\n"+strings.Join(entries, ",\n")+",\n")
	default:
		g.edit(at, at, strings.Join(entries, ", ")+", ")
	}
}

// remove queues the removal of an element of lit: its lines, when it has
// them to itself, else the element and the comma that set it apart.
func (g *goFile) remove(lit *ast.CompositeLit, e ast.Expr) {
	start, end := g.off(e.Pos()), g.off(e.End())
	lineStart := start
	for lineStart > 0 && (g.src[lineStart-1] == ' ' || g.src[lineStart-1] == '\t') {
		lineStart--
	}
	ownLine := lineStart == 0 || g.src[lineStart-1] == '\n'
	if eol, alone := g.lineRest(end); alone && ownLine {
		if eol < len(g.src) {
			eol++ // its newline
		}
		g.edit(lineStart, eol, "")
		return
	}
	// Among others on a line: with the comma after it, or for the last
	// one the comma before.
	j := end
	for j < len(g.src) && (g.src[j] == ' ' || g.src[j] == '\t') {
		j++
	}
	if j < len(g.src) && g.src[j] == ',' {
		j++
		for j < len(g.src) && (g.src[j] == ' ' || g.src[j] == '\t') {
			j++
		}
		g.edit(start, j, "")
		return
	}
	i := start
	for i > 0 && (g.src[i-1] == ' ' || g.src[i-1] == '\t') {
		i--
	}
	if i > 0 && g.src[i-1] == ',' && i-1 > g.off(lit.Lbrace) {
		i--
	} else {
		i = start
	}
	g.edit(i, end, "")
}

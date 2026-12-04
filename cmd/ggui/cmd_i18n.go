package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/i18n"
	"github.com/ironpark/ggui/cmd/ggui/internal/project"
	"github.com/ironpark/ggui/cmd/ggui/internal/termui"
)

var i18nCmd = &command{
	name:    "i18n",
	args:    "check|extract|merge|prune [dir]",
	summary: "check the translation catalogs against the messages, add what they lack, merge translations in, or take out what is unused",
	help: `I18n compares the messages the Go sources pass to the ggui i18n
package with the catalogs that translate them. The project is dir, or
the directory of the ggui.toml found from the current directory, or the
current directory; its Go files are read but for tests, vendor and
testdata directories, and other modules nested inside.

A message is the string literal given to i18n.T, i18n.N (its singular
form, which keys a plural message) or a Localizer's S and N, followed by
" [context]" when the call is followed by .Context("context"). A method
called S or N counts in a file that imports the i18n package when its
message is a literal, whatever its type. A constant of the package, as
const msg = "Saved", counts as its literal. A message that is not a
literal cannot be extracted, and is listed.

The app's own functions that pass a message on, such as
func tr(key string, args ...any) string, are named with --func, and
those like i18n.N with --plural, or in ggui.toml's [i18n] funcs and
plurals; the flags add to the file's. tr matches a call of tr and of any
method called tr; ui.T, a call of T on an import of a package called ui,
or on anything called ui. --func tr:1 takes the message from the second
argument, --plural trn:0,1 the singular and plural forms from the first
two. A message the wrapper's own body passes on from its parameters is
not listed. A function that only returns its argument is named the same
way to mark the messages kept in a table or a variable and passed later:
func msg(s string) string { return s } and --func msg.

A package outside the project whose messages the app's catalogs
translate too, as ggui's ship/updater words its panel, is named with
--package, or in ggui.toml's [i18n] packages: its import path, found as
go list finds it from the project. Its messages count as the app's.

Catalogs are the i18n.Catalog composite literals in the Go files, and the
JSON files --catalog matches, by default any *.json in a directory called
i18n or locales: {"lang": "ko", "messages": {...}, "plurals": {...}}.

  check    prints a line for each catalog and each problem, as doctor
           does: missing translations, an empty translation among them,
           and translations whose format verbs differ from the source's,
           or whose plural forms lack other, are errors; unused keys and
           a difference in leading or trailing space are warnings. More
           than five unused keys of a catalog are counted in one line,
           and listed with --unused. A call that passes its message
           fewer arguments than it formats is an error, and one that
           passes more a warning. It exits with status 1 when there is
           an error. --allow-missing makes missing translations
           warnings.
  extract  adds each missing message to each catalog, with an empty
           translation: a JSON catalog is written again with its keys
           sorted, and a Go catalog's file is edited where its Messages
           and Plurals are, in the order of its keys when they are in
           order and else at the end, and formatted as gofmt does. With
           --print a Go catalog is left alone and the entries it lacks
           are printed, ready to paste, as they are for one whose table
           is not a literal. With --lang it makes a new JSON catalog of
           every message instead, at --out.
  merge    takes a JSON file, or - for standard input, before dir, and
           writes its translations into the catalogs of their languages,
           replacing the ones they have: a catalog as above, an array of
           them, or an object of them by language,
           {"ko": {"messages": {...}, "plurals": {...}}}. A key that is
           no message of the app nor in the catalog is left out, and said.
  prune    takes the unused keys out of each catalog. It refuses when a
           call passes a message that is not a literal, whose keys look
           unused, unless given --force.`,
	flags: func(fs *flag.FlagSet) func(context.Context, []string, []string) error {
		f := newI18nFlags(fs)
		return f.run
	},
}

// i18nFlags are the flags of ggui i18n, both subcommands'.
type i18nFlags struct {
	globs        globList
	funcs        globList
	plurals      globList
	packages     globList
	allowMissing *bool
	unused       *bool
	lang         *string
	out          *string
	print        *bool
	force        *bool
	isSet        func(string) bool
}

// i18nSubs are the subcommands, and i18nFlagOf the one each flag that is
// not for all of them belongs to.
var (
	i18nSubs   = []string{"check", "extract", "merge", "prune"}
	i18nFlagOf = map[string]string{
		"allow-missing": "check", "unused": "check",
		"lang": "extract", "out": "extract", "print": "extract",
		"force": "prune",
	}
)

func newI18nFlags(fs *flag.FlagSet) *i18nFlags {
	f := &i18nFlags{isSet: func(name string) bool { return isSet(fs, name) }}
	fs.Var(&f.funcs, "func", "read the calls of the app's own `function`, which passes its message on as i18n.T does: NAME, a function or any method called so, or pkg.Name, then :POS, the message argument's index, when it is not 0; repeat it for more, added to ggui.toml's i18n.funcs")
	fs.Var(&f.plurals, "plural", "read the calls of the app's own `function` as i18n.N's: NAME or pkg.Name, then :ONE,OTHER, the indexes of the singular and the plural form, when they are not 1,2; repeat it for more, added to ggui.toml's i18n.plurals")
	fs.Var(&f.globs, "catalog", "read the JSON catalogs matching `glob`, relative to the project, ** standing for any directories; repeat it for more (default **/i18n/*.json and **/locales/*.json)")
	fs.Var(&f.packages, "package", "read the messages of the `package` at this import path too, one outside the project that the app's catalogs translate, such as github.com/ironpark/ggui/ship/updater; repeat it for more, added to ggui.toml's i18n.packages")
	f.allowMissing = fs.Bool("allow-missing", false, "with check, count missing translations as warnings")
	f.unused = fs.Bool("unused", false, "with check, list every unused key rather than count those of a catalog with more than five")
	f.print = fs.Bool("print", false, "with extract, print the entries a Go catalog lacks rather than write them into its file")
	f.force = fs.Bool("force", false, "with prune, take the unused keys out though some call passes a message that is not a literal")
	f.lang = fs.String("lang", "", "with extract, make a new JSON catalog for the `language`, such as ko, holding every message")
	f.out = fs.String("out", "", "with extract --lang, the new catalog's `file`; locales/LANG.json in the project by default")
	return f
}

// run is the i18n command once its flags are parsed.
func (f *i18nFlags) run(ctx context.Context, pos, rest []string) error {
	sub, flagFuncs, err := f.check(pos, rest)
	if err != nil {
		return err
	}
	file := ""
	if sub == "merge" {
		// merge FILE [dir]: the rest read as the others' arguments are.
		file, pos = pos[1], append([]string{sub}, pos[2:]...)
	}
	src, err := f.find(ctx, pos, flagFuncs)
	if err != nil {
		return err
	}
	switch sub {
	case "check":
		if printCheck(os.Stdout, src, i18n.Options{AllowMissing: *f.allowMissing}, *f.unused) {
			return errFailed
		}
		return nil
	case "merge":
		return merge(src, file)
	case "prune":
		return prune(src, *f.force)
	}
	return extract(os.Stdout, src, *f.lang, *f.out, *f.print)
}

// check reads the arguments and flags, returning the subcommand and the
// message-passing functions they name.
func (f *i18nFlags) check(pos, rest []string) (string, []i18n.Func, error) {
	sub, err := f.checkArgs(pos, rest)
	if err != nil {
		return "", nil, err
	}
	if err := f.checkFlags(sub); err != nil {
		return "", nil, err
	}
	flagFuncs, err := i18n.ParseFuncs(f.funcs, f.plurals)
	if err != nil {
		return "", nil, fmt.Errorf("--func and --plural take NAME, pkg.Name, NAME:POS or for --plural NAME:ONE,OTHER:\n%w", err)
	}
	return sub, flagFuncs, nil
}

// checkArgs reads the arguments: the subcommand, for merge the file, and
// the directory.
func (f *i18nFlags) checkArgs(pos, rest []string) (string, error) {
	const subs = "check, extract, merge or prune"
	if len(pos) == 0 || len(rest) > 0 {
		fmt.Fprintln(os.Stderr, "ggui i18n: takes "+subs+", and a directory")
		return "", errUsage
	}
	sub := pos[0]
	if !slices.Contains(i18nSubs, sub) {
		fmt.Fprintf(os.Stderr, "ggui i18n: %q is not %s\n", sub, subs)
		return "", errUsage
	}
	if sub == "merge" {
		if len(pos) < 2 || len(pos) > 3 {
			fmt.Fprintln(os.Stderr, "ggui i18n merge: takes the JSON file of translations, or - for standard input, and a directory")
			return "", errUsage
		}
		return sub, nil
	}
	if len(pos) > 2 {
		fmt.Fprintf(os.Stderr, "ggui i18n %s: takes a directory\n", sub)
		return "", errUsage
	}
	return sub, nil
}

// checkFlags checks the flags against the subcommand and the catalog
// globs.
func (f *i18nFlags) checkFlags(sub string) error {
	if sub == "check" && (f.isSet("lang") || f.isSet("out")) {
		return errors.New("--lang and --out make a catalog: use them with ggui i18n extract")
	}
	for _, name := range []string{"allow-missing", "unused", "lang", "out", "print", "force"} {
		if of := i18nFlagOf[name]; of != sub && f.isSet(name) {
			return fmt.Errorf("--%s is for ggui i18n %s", name, of)
		}
	}
	if *f.out != "" && *f.lang == "" {
		return errors.New("--out names the catalog --lang makes: give --lang too")
	}
	if *f.lang != "" && *f.print {
		return errors.New("--print is for the catalogs there are: --lang makes a new one")
	}
	if *f.lang != "" && !validLang(*f.lang) {
		return fmt.Errorf("--lang %q must be a language tag using letters, digits, hyphens or underscores", *f.lang)
	}
	for _, g := range f.globs {
		if err := i18n.ValidGlob(g); err != nil {
			return fmt.Errorf("--catalog %w", err)
		}
	}
	if len(f.globs) == 0 {
		f.globs = i18n.DefaultGlobs
	}
	return nil
}

// find reads the sources of the project pos names, with the catalogs
// and the message-passing functions.
func (f *i18nFlags) find(ctx context.Context, pos []string, flagFuncs []i18n.Func) (*i18n.Sources, error) {
	dir := "."
	if len(pos) == 2 {
		dir = pos[1]
	}
	proj, err := project.Open(dir, "", "")
	if err != nil {
		return nil, err
	}
	// A directory given is the project, though its ggui.toml may
	// be above it.
	root := proj.Root
	if len(pos) == 2 {
		root = dir
	}
	// ggui.toml was checked as it was read.
	wrappers, _ := i18n.ParseFuncs(proj.Config.I18n.Funcs, proj.Config.I18n.Plurals)
	wrappers = append(wrappers, flagFuncs...)
	s := termui.Stderr.Step("Reading the sources", termui.QuietStart())
	src, err := i18n.Find(root, f.globs, wrappers...)
	s.Stop()
	if src == nil {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("the sources must parse to be read:\n%w", err)
	}
	pkgs := append(slices.Clone(proj.Config.I18n.Packages), f.packages...)
	if err := i18n.AddPackages(ctx, src, pkgs, wrappers); err != nil {
		return nil, err
	}
	return src, nil
}

// globList is a flag that may be given more than once.
type globList []string

func (g *globList) String() string     { return strings.Join(*g, ", ") }
func (g *globList) Set(v string) error { *g = append(*g, v); return nil }

// checkLine is a line of the report.
type checkLine struct {
	status, name, detail, fix string
}

// fixes say what to do about each kind of problem, once per catalog.
func fixFor(c *i18n.Catalog, k i18n.Kind) string {
	switch k {
	case i18n.Missing:
		return "ggui i18n extract adds them, empty, to translate there or with ggui i18n merge"
	case i18n.Verbs:
		return "a translation formats the arguments its source does, each with the same verb; %[2]s and %[1]d reorder them"
	case i18n.NoOther:
		return "add the other form, which every language's plural rules fall back to"
	case i18n.Unused:
		return "ggui i18n prune removes them, unless a message that is not a literal passes them"
	case i18n.Invalid:
		if c.Go {
			return "write the catalog's Lang as a string literal and its fields by name"
		}
		return `a JSON catalog is {"lang": "ko", "messages": {...}, "plurals": {...}}`
	}
	return ""
}

// foldUnused is how many unused keys of a catalog ggui i18n check lists
// before it counts them in one line instead.
const foldUnused = 5

// printCheck writes the report of ggui i18n check, in doctor's form, and
// reports whether there was an error. Unless listUnused, a catalog's
// unused keys take one line when there are more than foldUnused.
func printCheck(w io.Writer, src *i18n.Sources, o i18n.Options, listUnused bool) bool {
	var lines []checkLine
	for _, sk := range src.Skipped {
		lines = append(lines, checkLine{status: "warn", name: "sources",
			detail: fmt.Sprintf("%s at %s: the message is not a string literal, so it cannot be checked", sk.Call, sk.Pos)})
	}
	argLines, failed := argProblems(src.Args)
	lines = append(lines, argLines...)
	keys, pkeys := src.Keys()
	if len(src.Catalogs) == 0 {
		lines = append(lines, checkLine{status: "warn", name: "catalogs",
			detail: fmt.Sprintf("none found: no i18n.Catalog literal in the Go files and no JSON file matching the globs (%d messages, %d plural)", len(keys), len(pkeys)),
			fix:    "ggui i18n extract --lang ko makes one"})
	}
	for _, c := range src.Catalogs {
		ps := i18n.Check(c, src, o)
		if len(ps) == 0 {
			lines = append(lines, checkLine{status: "ok", name: c.String(),
				detail: fmt.Sprintf("%d messages and %d plural messages translated", len(keys), len(pkeys))})
			continue
		}
		// Unused keys come last, so the rest are the ones before them.
		unused := 0
		for _, p := range ps {
			if p.Kind == i18n.Unused {
				unused++
			}
		}
		if unused > foldUnused && !listUnused {
			ps = ps[:len(ps)-unused]
		} else {
			unused = 0
		}
		for i, p := range ps {
			l := checkLine{status: "warn", name: c.String(), detail: p.Detail}
			if p.Error {
				l.status = "fail"
				failed = true
			}
			// The fix comes once, under the last of its kind.
			if i == len(ps)-1 || ps[i+1].Kind != p.Kind {
				l.fix = fixFor(c, p.Kind)
			}
			lines = append(lines, l)
		}
		if unused > 0 {
			lines = append(lines, checkLine{status: "warn", name: c.String(),
				detail: fmt.Sprintf("%d keys are not used", unused),
				fix:    "ggui i18n check --unused lists them; ggui i18n prune removes them"})
		}
	}
	printLines(w, lines)
	return failed
}

// argProblems are the lines of the calls whose arguments are not those
// their messages format, the errors first, and whether there is one.
func argProblems(ps []i18n.ArgProblem) (lines []checkLine, failed bool) {
	ps = slices.Clone(ps)
	slices.SortStableFunc(ps, func(a, b i18n.ArgProblem) int {
		switch {
		case a.Error == b.Error:
			return 0
		case a.Error:
			return -1
		}
		return 1
	})
	for i, p := range ps {
		what := strconv.Quote(p.Key)
		passed := strconv.Itoa(p.Got)
		if p.Plural {
			what = "plural " + what
			passed += ", the count among them"
		}
		l := checkLine{status: "warn", name: "sources",
			detail: fmt.Sprintf("%s at %s: %s formats %s and is passed %s", p.Call, p.Pos, what, plural(p.Want, "argument"), passed)}
		if p.Error {
			l.status = "fail"
			failed = true
		}
		// The fix comes once, under the last of each.
		if i == len(ps)-1 || ps[i+1].Error != p.Error {
			l.fix = "drop the arguments the message does not format; a plural message's count is its first already"
			if p.Error {
				l.fix = "pass each verb its argument: fmt writes %!d(MISSING) for one without"
			}
		}
		lines = append(lines, l)
	}
	return lines, failed
}

// printLines writes lines as doctor writes its checks, with a count at
// the end.
func printLines(w io.Writer, lines []checkLine) {
	o := termui.For(w)
	statusWidth := 4
	status := func(s string) string { return fmt.Sprintf("%-4s", s) }
	if o.Terminal() {
		statusWidth = 6
		status = func(s string) string {
			text := fmt.Sprintf("%-4s", s)
			switch s {
			case "ok":
				return o.Green("✓ " + text)
			case "warn":
				return o.Yellow("! " + text)
			default:
				return o.Red("✗ " + text)
			}
		}
	}
	width := 0
	for _, l := range lines {
		width = max(width, len(l.name))
	}
	var fails, warns int
	for _, l := range lines {
		fmt.Fprintf(w, "%s  %-*s  %s\n", status(l.status), width, l.name, l.detail)
		if l.fix != "" {
			fmt.Fprintf(w, "%-*s  %-*s  %s %s\n", statusWidth, "", width, "", o.Cyan("→"), l.fix)
		}
		switch l.status {
		case "fail":
			fails++
		case "warn":
			warns++
		}
	}
	fmt.Fprintln(w)
	switch {
	case fails > 0:
		fmt.Fprintln(w, o.Red(fmt.Sprintf("%d errors, %d warnings.", fails, warns)))
	case warns > 0:
		fmt.Fprintln(w, o.Yellow(fmt.Sprintf("No errors; %d warnings.", warns)))
	default:
		fmt.Fprintln(w, o.Green("Every catalog translates every message."))
	}
}

// extract adds what each catalog lacks, or with lang makes a new one at
// out. The catalogs are written; with printGo the entries a Go catalog
// lacks are printed on w instead, as Go, for its author to paste.
func extract(w io.Writer, src *i18n.Sources, lang, out string, printGo bool) error {
	log := termui.Stderr
	for _, sk := range src.Skipped {
		log.Warn("cannot extract the message of %s at %s: it is not a string literal", sk.Call, sk.Pos)
	}
	keys, pkeys := src.Keys()
	if lang != "" {
		return extractLang(src, lang, out, len(keys), len(pkeys))
	}
	if len(src.Catalogs) == 0 {
		return errors.New("no catalogs found: no i18n.Catalog literal in the Go files and no JSON file matching the globs; ggui i18n extract --lang ko --out locales/ko.json makes one")
	}
	// Every Go catalog is written in one Write: two in one file are found
	// by where the scan saw them, which the first one written would move.
	var lacks []*lacking
	var changes []*i18n.Change
	for _, c := range src.Catalogs {
		if c.Err != nil {
			log.Warn("%s: %v; left as it is", c, c.Err)
			continue
		}
		added, padded := c.Add(src)
		switch {
		case len(added)+len(padded) == 0:
			log.Info("%s has every message", c)
		case !c.Go:
			if err := c.WriteJSON(); err != nil {
				return err
			}
			log.Success("Added %s to %s, to translate", count(len(added), len(padded)), log.Cyan(c.Name))
		default:
			l := &lacking{c: c, added: added, padded: padded}
			if !printGo {
				l.ch = &i18n.Change{Catalog: c, Messages: map[string]string{}, Plurals: map[string]i18n.Forms{}}
				for _, k := range added {
					l.ch.Messages[k] = ""
				}
				for _, k := range padded {
					l.ch.Plurals[k] = i18n.Forms{"other": ""}
				}
				changes = append(changes, l.ch)
			}
			lacks = append(lacks, l)
		}
	}
	if err := i18n.Write(changes...); err != nil {
		return err
	}
	for _, l := range lacks {
		l.report(w)
	}
	return nil
}

// extractLang makes a new JSON catalog for lang at out, holding every
// message, and says what it wrote.
func extractLang(src *i18n.Sources, lang, out string, messages, plurals int) error {
	if !validLang(lang) {
		return fmt.Errorf("--lang %q must be a language tag using letters, digits, hyphens or underscores", lang)
	}
	if out == "" {
		out = filepath.Join(src.Root, "locales", lang+".json")
	} else if abs, err := filepath.Abs(out); err == nil {
		out = abs
	}
	if _, err := os.Stat(out); err == nil { //nolint:gosec // G703: the path is the CLI user's own argument or build output
		return fmt.Errorf("%s exists; ggui i18n extract without --lang adds the messages it lacks", out)
	}
	c := &i18n.Catalog{Lang: lang, Path: out}
	c.Add(src)
	if err := c.WriteJSON(); err != nil {
		return err
	}
	termui.Stderr.Success("Wrote %s: %d messages and %d plural messages to translate into %s", termui.Stderr.Cyan(shortPath(out)), messages, plurals, lang)
	return nil
}

// lacking is a Go catalog and the messages it lacks: ch is how they are
// written into it, nil when they are only printed.
type lacking struct {
	c             *i18n.Catalog
	added, padded []string
	ch            *i18n.Change
}

// report says what was written of what the catalog lacked, and prints on
// w, to paste, the entries that were not: all of them without a Change,
// else those of a table that is not a literal, which there is no place to
// write into, or that has keys that are not literals, which may be the
// ones it seems to lack.
func (l *lacking) report(w io.Writer) {
	log := termui.Stderr
	c, added, padded := l.c, l.added, l.padded
	if l.ch == nil {
		log.Info("%s lacks %s; its entries follow, to paste", c, count(len(added), len(padded)))
	} else {
		left, pleft := l.ch.Unwritten, l.ch.UnwrittenPlurals
		if n, pn := len(added)-len(left), len(padded)-len(pleft); n+pn > 0 {
			log.Success("Added %s to %s, to translate", count(n, pn), log.Cyan(c.String()))
		}
		if len(left)+len(pleft) == 0 {
			return
		}
		added, padded = left, pleft
		log.Info("%s lacks %s where its table is not a literal or has keys that are not; its entries follow, to paste", c, count(len(added), len(padded)))
	}
	o := termui.For(w)
	fmt.Fprintln(w, o.Dim(fmt.Sprintf("// %s", c)))
	if len(added) > 0 {
		fmt.Fprintln(w, o.Dim("// Messages:"))
		for _, k := range added {
			fmt.Fprintf(w, "\t%s: \"\",\n", strconv.Quote(k))
		}
	}
	if len(padded) > 0 {
		fmt.Fprintln(w, o.Dim("// Plurals:"))
		for _, k := range padded {
			fmt.Fprintf(w, "\t%s: {Other: \"\"},\n", strconv.Quote(k))
		}
	}
}

// merge writes the translations of file, JSON, or of standard input for
// "-", into the catalogs of their languages.
func merge(src *i18n.Sources, file string) error {
	log := termui.Stderr
	var data []byte
	var err error
	if file == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(file) //nolint:gosec // G304: the path is the CLI user's own argument
	}
	if err != nil {
		return err
	}
	trs, err := i18n.ParseTranslations(data)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	var changes []*i18n.Change
	same := 0
	for _, tr := range trs {
		m := i18n.Merge(src, tr)
		if !m.Found {
			log.Warn("no catalog of %s to merge into; ggui i18n extract --lang %s makes one", tr.Lang, tr.Lang)
			continue
		}
		if len(m.Unknown) > 0 {
			log.Warn("%s: %s no message of the app nor in the catalog, and left out: %s", tr.Lang, isAre(len(m.Unknown), "key"), quoteList(m.Unknown, 5))
		}
		changes = append(changes, m.Changes...)
		same += m.Same
	}
	if err := i18n.Write(changes...); err != nil {
		return err
	}
	for _, ch := range changes {
		unwritten := leftKeys(ch)
		left := len(unwritten)
		if n := len(ch.Messages) + len(ch.Plurals) - left; n > 0 {
			log.Success("Merged %s into %s", plural(n, "translation"), log.Cyan(ch.Catalog.String()))
		}
		if left > 0 {
			log.Warn("%s: %s not written out there as a literal, and left as written: %s", ch.Catalog, isAre(left, "translation"), quoteList(unwritten, 5))
		}
	}
	if len(changes) == 0 && same > 0 {
		log.Info("nothing to merge: the catalogs have these translations")
	} else if len(changes) == 0 {
		log.Info("nothing merged: no translation given is for a message of a catalog here")
	}
	return nil
}

// leftKeys names the keys a Change left as they were, for a message: the
// plural messages' marked as such.
func leftKeys(ch *i18n.Change) []string {
	keys := slices.Clone(ch.Unwritten)
	for _, k := range ch.UnwrittenPlurals {
		keys = append(keys, "plural "+k)
	}
	return keys
}

// prune takes the keys no message has out of each catalog.
func prune(src *i18n.Sources, force bool) error {
	log := termui.Stderr
	// A call check leaves unreported may use a key all the same; see
	// Sources.Dynamic.
	if dynamic := append(slices.Clone(src.Skipped), src.Dynamic...); len(dynamic) > 0 && !force {
		for _, sk := range dynamic {
			log.Warn("%s at %s passes a message that is not a string literal", sk.Call, sk.Pos)
		}
		return fmt.Errorf("the keys of %s look unused, and would be taken out: mark them with a function named with --func, or prune with --force",
			plural(len(dynamic), "message")+" not passed as a literal")
	}
	var changes []*i18n.Change
	for _, c := range src.Catalogs {
		switch {
		case c.Err != nil:
			log.Warn("%s: %v; left as it is", c, c.Err)
			continue
		case c.Partial:
			log.Info("%s has keys that are not literals, which may be the ones that look unused; left as it is", c)
			continue
		}
		keys, pkeys := i18n.UnusedKeys(c, src)
		if len(keys)+len(pkeys) == 0 {
			log.Info("%s has no unused key", c)
			continue
		}
		changes = append(changes, &i18n.Change{Catalog: c, Remove: keys, RemovePlurals: pkeys})
	}
	if err := i18n.Write(changes...); err != nil {
		return err
	}
	for _, ch := range changes {
		unwritten := leftKeys(ch)
		left := len(unwritten)
		if n := len(ch.Remove) + len(ch.RemovePlurals) - left; n > 0 {
			log.Success("Removed %s from %s", plural(n, "unused key"), log.Cyan(ch.Catalog.String()))
		}
		if left > 0 {
			log.Warn("%s: %s in a table that is not a literal, and left there: %s", ch.Catalog, isAre(left, "unused key"), quoteList(unwritten, 5))
		}
	}
	return nil
}

// isAre is plural with its verb: "1 key is", "3 keys are".
func isAre(n int, what string) string {
	if n == 1 {
		return "1 " + what + " is"
	}
	return fmt.Sprintf("%d %ss are", n, what)
}

// quoteList lists the first limit of keys, quoted, and how many more
// there are.
func quoteList(keys []string, limit int) string {
	var parts []string
	for i, k := range keys {
		if i == limit {
			parts = append(parts, fmt.Sprintf("and %d more", len(keys)-limit))
			break
		}
		parts = append(parts, strconv.Quote(k))
	}
	return strings.Join(parts, ", ")
}

// count says how many messages and plural messages there are.
func count(messages, plurals int) string {
	var parts []string
	if messages > 0 {
		parts = append(parts, plural(messages, "message"))
	}
	if plurals > 0 {
		parts = append(parts, plural(plurals, "plural message"))
	}
	return strings.Join(parts, " and ")
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

// validLang reports whether s is a safe language tag for filenames like
// locales/<lang>.json: starts with an ASCII letter and contains only ASCII
// letters, digits, hyphens, and underscores.
func validLang(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		digit := c >= '0' && c <= '9'
		if i == 0 && !letter {
			return false
		}
		if !letter && !digit && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

package i18n

import (
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/ironpark/ggui"
)

// Localizer translates into the language a reactive value names, from the
// catalogs it was made with. Provide hands it to a subtree and Set to
// the application, where the Messages of T and N find it; S and N
// translate with it directly, for text off the tree.
type Localizer struct {
	lang ggui.Readable[string] // nil: the source language
	cats map[string]*Catalog   // by normalized tag
}

// New returns a Localizer translating into the language lang names, a BCP
// 47 tag such as "ko" or "pt-BR", from catalogs. lang is read each time
// something is translated, so setting it switches every Message shown,
// at the next layout. Catalogs of the same language are merged, a later
// one's translations winning; nil ones are skipped. The catalogs are copied:
// changing one later changes nothing.
//
// A language is looked up as its tag, then with its subtags dropped one
// by one ("pt-BR", then "pt"); a sentence none of those translate is shown
// in the source language. A nil lang is the source language.
//
//	lang := ggui.State("ko")
//	loc := i18n.New(lang, ko, ja)
func New(lang ggui.Readable[string], catalogs ...*Catalog) *Localizer {
	l := &Localizer{lang: lang, cats: map[string]*Catalog{}}
	for _, c := range catalogs {
		if c == nil {
			continue
		}
		tag := normalize(c.Lang)
		m := l.cats[tag]
		if m == nil {
			m = &Catalog{Lang: c.Lang, Messages: map[string]string{}, Plurals: map[string]Forms{}}
			l.cats[tag] = m
		}
		maps.Copy(m.Messages, c.Messages)
		maps.Copy(m.Plurals, c.Plurals)
	}
	return l
}

// source is the Localizer of an Env none was provided in: it shows every
// message in the source language.
var source = &Localizer{}

// Lang returns the language l translates into now, and subscribes the
// running builder or effect to it as reading lang does.
func (l *Localizer) Lang() string {
	if l == nil || l.lang == nil {
		return ""
	}
	return l.lang.Get()
}

// S returns key translated into l's language now, formatted with args as
// fmt.Sprintf formats; see T. It reads the language, so a builder or an
// effect calling it runs again when it changes. For text the tree shows,
// pass T's Message instead, which needs no rebuild.
//
//	tray.SetTooltip(loc.S("%d sandboxes running", n))
func (l *Localizer) S(key string, args ...any) string {
	return l.message(T(key, args...))
}

// N returns the plural message of N translated into l's language now; see
// N and S.
func (l *Localizer) N(n int, one, other string, args ...any) string {
	return l.message(N(n, one, other, args...))
}

// localizerKey holds the Localizer Provide or Set gave a subtree.
var localizerKey = ggui.NewEnvKey[*Localizer]("i18n localizer")

// Of returns the Localizer provided to the tree under env, or one
// showing every message in the source language when none was. A widget of
// your own that is handed an Env translates with it in Layout:
//
//	label := i18n.Of(env).S("Untitled")
func Of(env ggui.Env) *Localizer {
	if l, ok := env.Get(localizerKey); ok && l != nil {
		return l
	}
	return source
}

// with returns env with l and the language lang provided: the Localizer,
// ggui.LanguageKey and ggui.DirectionKey.
func with(env ggui.Env, l *Localizer, lang string) ggui.Env {
	return env.With(localizerKey, l).
		With(ggui.LanguageKey, lang).
		With(ggui.DirectionKey, Direction(lang))
}

// Provide gives the subtree under child the Localizer l: the Messages
// shown there are translated by it. It provides the language too, as
// ggui.LanguageKey, which text is shaped by, and its direction as
// ggui.DirectionKey, so an Arabic or Hebrew subtree reads right to left.
// All three follow l's language: when it changes the subtree is laid out
// again, and nothing is rebuilt.
//
//	root := i18n.Provide(loc, app)
//
// A subtree under it can Provide another Localizer, a preview of the app
// in another language say. Text read off the tree, in a menu or a window
// title, finds the application's Localizer instead: see Set.
func Provide(l *Localizer, child ggui.Widget) *ggui.EnvWidget {
	if l == nil {
		panic("i18n: Provide requires a non-nil Localizer")
	}
	return ggui.WithEnv(func(env ggui.Env) ggui.Env { return with(env, l, l.Lang()) }, child)
}

// Set makes l the application's Localizer: it puts l, its language and
// that language's direction in the application environment (ggui.SetEnv),
// and puts them there again whenever l's language changes. A Message read
// off the tree, by a menu, a tray, a toast or a window title, is translated
// by it, and so is every tree no Provide covers, popups included.
//
// Call it on the UI thread: in a builder or Setup, where it lasts as long
// as what is being built, or before the app runs, where it lasts as long
// as the program.
//
//	app.Setup(func() { i18n.Set(loc) })
func Set(l *Localizer) {
	if l == nil {
		panic("i18n: Set requires a non-nil Localizer")
	}
	apply := func(lang string) {
		ggui.UntrackDo(func() {
			env := ggui.UseEnv()
			if Of(env) != l || env.Language() != lang || env.Direction() != Direction(lang) {
				ggui.SetEnv(with(env, l, lang))
			}
		})
	}
	apply(ggui.Untrack(l.Lang))
	if l.lang != nil && ggui.CurrentScope() != (ggui.Scope{}) {
		ggui.Watch(l.lang, apply)
	}
}

// Watch runs fn with l now and again each time l's language changes, and
// returns a function to stop: for what is not a widget and takes strings,
// such as a menu bar or a tray, to be rebuilt in the new language. What fn
// reads besides l's language does not run it again.
//
//	stop := i18n.Watch(loc, func(loc *i18n.Localizer) {
//		app.SetMenu(menu(loc)) // built with loc.S("Quit"), …
//	})
func Watch(l *Localizer, fn func(*Localizer)) (dispose func()) {
	if l == nil || l.lang == nil {
		fn(l)
		return func() {}
	}
	return ggui.Watch(l.lang, func(string) { fn(l) })
}

// lookup returns the translation of key with context ctx in the language
// tag, from l's catalogs and then the built-in ones, and the tag of the
// language it was found in.
func (l *Localizer) lookup(tag, key, ctx string) (string, string, bool) {
	var cats map[string]*Catalog
	if l != nil {
		cats = l.cats
	}
	tags := fallbacks(tag)
	for _, k := range keys(key, ctx) {
		for _, t := range tags {
			if c := cats[t]; c != nil {
				if s, ok := c.Messages[k]; ok && s != "" {
					return s, t, true
				}
			}
			if c := builtin[t]; c != nil {
				if s, ok := c.Messages[k]; ok && s != "" {
					return s, t, true
				}
			}
		}
	}
	return "", "", false
}

// lookupPlural is lookup for a plural message, by its singular key and count.
// Entries whose selected form and Other fallback are empty are skipped so
// broader fallback catalogs still apply.
func (l *Localizer) lookupPlural(tag string, n int, key, ctx string) (string, string, bool) {
	tags := fallbacks(tag)
	for _, k := range keys(key, ctx) {
		for _, t := range tags {
			if s, ok := l.pluralIn(k, t, pluralOf(t, n)); ok {
				return s, t, true
			}
		}
	}
	return "", "", false
}

// pluralIn returns the plural message of key in tag t's catalogs, the
// localizer's then the built-in ones, for category cat.
func (l *Localizer) pluralIn(key, tag string, cat category) (string, bool) {
	var cats map[string]*Catalog
	if l != nil {
		cats = l.cats
	}
	if c := cats[tag]; c != nil {
		if s, ok := pickPlural(c, key, cat); ok {
			return s, true
		}
	}
	if c := builtin[tag]; c != nil {
		if s, ok := pickPlural(c, key, cat); ok {
			return s, true
		}
	}
	return "", false
}

// pickPlural returns the plural form of key in catalog c for category
// cat, when the catalog has a non-empty one.
func pickPlural(c *Catalog, key string, cat category) (string, bool) {
	if f, ok := c.Plurals[key]; ok {
		if s := f.pick(cat); s != "" {
			return s, true
		}
	}
	return "", false
}

// keys returns the keys a message is looked up under: with its context,
// then without.
func keys(key, ctx string) []string {
	if ctx == "" {
		return []string{key}
	}
	return []string{contextKey(key, ctx), key}
}

// text returns key with context ctx translated into tag, or key.
func (l *Localizer) text(tag, key, ctx string) string {
	if s, _, ok := l.lookup(tag, key, ctx); ok {
		return s
	}
	return key
}

func readSource[T any](r ggui.Read, hasRead bool, src ggui.Source[T]) T {
	if hasRead {
		return r.Get(src)
	}
	return src.Get()
}

func (l *Localizer) langIn(r ggui.Read, hasRead bool) string {
	if l == nil || l.lang == nil {
		return ""
	}
	if hasRead {
		if s, ok := l.lang.(ggui.Source[string]); ok {
			return r.Get(s)
		}
	}
	return l.lang.Get()
}

// message resolves m in l's language.
func (l *Localizer) message(m Message) string {
	return l.messageWith(ggui.Read{}, false, m.data)
}

// messageIn resolves data in l's language using r for tracked reactive reads.
func (l *Localizer) messageIn(r ggui.Read, data msgData) string {
	return l.messageWith(r, true, data)
}

func (l *Localizer) messageWith(r ggui.Read, hasRead bool, d msgData) string {
	tag := l.langIn(r, hasRead)
	switch d.kind {
	case kindText:
		s, found, ok := l.lookup(tag, d.key, d.ctx)
		if !ok {
			s = d.key
		}
		return l.format(r, hasRead, found, s, d.arguments())
	case kindPlural:
		return l.plural(r, hasRead, tag, d.n, d.key, d.other, d.ctx, d.arguments())
	case kindPluralOf:
		args := d.arguments()
		n := readSource(r, hasRead, args[0].(ggui.Source[int]))
		return l.plural(r, hasRead, tag, n, d.key, d.other, d.ctx, args[1:])
	case kindSince:
		return l.since(tag, d.value().(timeArg).t, hasRead || l != source)
	case kindSinceOf:
		t := readSource(r, hasRead, d.value().(ggui.Source[time.Time]))
		return l.since(tag, t, hasRead || l != source)
	case kindBytes:
		return l.bytes(tag, d.value().(int64))
	case kindBytesOf:
		return l.bytes(tag, readSource(r, hasRead, d.value().(ggui.Source[int64])))
	case kindNumber:
		return l.number(tag, d.value())
	case kindNumberOf:
		return l.number(tag, d.value().(numSource).readNumber(r, hasRead))
	case kindDate:
		da := d.value().(timeArg)
		return l.date(tag, da.t, da.style)
	case kindDateOf:
		da := d.value().(dateSourceArg)
		return l.date(tag, readSource(r, hasRead, da.t), da.style)
	}
	return d.key
}

// plural resolves a plural message: the form of n's category in the matched
// catalog's language, with n the first argument.
func (l *Localizer) plural(r ggui.Read, hasRead bool, tag string, n int, singular, plural, ctx string, args []any) string {
	all := append([]any{n}, args...)
	if f, found, ok := l.lookupPlural(tag, n, singular, ctx); ok {
		return l.format(r, hasRead, found, f, all)
	}
	if n == 1 || n == -1 {
		return l.format(r, hasRead, "", singular, all)
	}
	return l.format(r, hasRead, "", plural, all)
}

// format formats f, found in the language tag ("" for the source), with
// args, each Message or reader among them resolved first. A message with
// no arguments is shown as written.
func (l *Localizer) format(r ggui.Read, hasRead bool, tag, f string, args []any) string {
	if len(args) == 0 {
		return f
	}
	resolved := make([]any, len(args))
	for i, a := range args {
		resolved[i] = l.resolve(r, hasRead, a)
	}
	if base(tag) == "ko" {
		return sprintfKorean(f, resolved)
	}
	s := fmt.Sprintf(f, resolved...)
	// A translation may leave an argument out, as a plural's form for one
	// often leaves out the count ("a file"): fmt's note of it is dropped.
	if i := strings.LastIndex(s, "%!(EXTRA "); i >= 0 && strings.HasSuffix(s, ")") {
		s = s[:i]
	}
	return s
}

// resolve returns the value an argument stands for: a Message translated
// by l, a source/reader's value, or the argument itself.
func (l *Localizer) resolve(r ggui.Read, hasRead bool, a any) any {
	switch v := a.(type) {
	case Message:
		return l.messageWith(r, hasRead, v.data)
	case ggui.Readable[string]:
		if hasRead {
			if s, ok := a.(ggui.Source[string]); ok {
				return r.Get(s)
			}
		}
		return v.Get()
	}
	if hasRead {
		return ggui.ReadFormatArg(r, a)
	}
	if ar, ok := a.(interface{ GetAny() any }); ok {
		return ar.GetAny()
	}
	return a
}

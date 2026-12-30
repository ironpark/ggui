package i18n

import (
	"fmt"
	"maps"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

type planCatalog struct {
	cat    *Catalog
	plural func(uint) category
}

// langPlan is an immutable, pre-resolved lookup plan for one language tag
// against a Localizer's immutable catalogs and built-in catalogs.
type langPlan struct {
	rawTag       string              // exact unnormalized tag for fast-path equality
	tag          string              // normalized BCP 47 tag
	chain        []*Catalog          // fallback catalogs with Messages, most specific first
	pluralChain  []planCatalog       // fallback catalogs with Plurals and their tag's plural rule
	plural       func(uint) category // plural rule for tag
	singlePlural bool                // true when every entry in pluralChain uses plural
	isKo         bool
	dir          ggui.TextDirection
	groupSep     string
	decimalSep   string
}

const maxCachedPlans = 64

// Localizer translates into the language a reactive value names, from the
// catalogs it was made with. Provide hands it to a subtree and Set to
// the application, where the Messages of T and N find it; S and N
// translate with it directly, for text off the tree.
type Localizer struct {
	lang   ggui.Readable[string] // nil: the source language
	cats   map[string]*Catalog   // immutable after New, keyed by normalized tag
	active atomic.Pointer[langPlan]
	mu     sync.Mutex
	plans  map[string]*langPlan // bounded secondary cache keyed by rawTag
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
	return reactive.Get(l.lang)
}

// S returns key translated into l's language now, formatted with args as
// fmt.Sprintf formats; see T. It reads the language, so a builder or an
// effect calling it runs again when it changes. For text the tree shows,
// pass T's Message instead, which needs no rebuild.
//
//	tray.SetTooltip(loc.S("%d sandboxes running", n))
func (l *Localizer) S(key string, args ...any) string {
	if len(args) == 0 {
		return l.plan(l.Lang()).text(key, "")
	}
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
		With(ggui.DirectionKey, l.plan(lang).dir)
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

// Apply returns env with l, l's current language, and that language's text
// direction installed. Use it with ggui.AppConfig.Env or Probe.SetEnv to
// configure a root environment, or i18n.Provide for a reactive subtree.
func (l *Localizer) Apply(env ggui.Env) ggui.Env {
	if l == nil {
		panic("i18n: Apply requires a non-nil Localizer")
	}
	return with(env, l, l.Lang())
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
	return reactive.Watch(l.lang, func(string) { fn(l) })
}

// plan returns the immutable pre-resolved lookup plan for rawTag, fast-pathing
// the active language with a single atomic load and falling back to a bounded
// cache for other tags.
func (l *Localizer) plan(rawTag string) *langPlan {
	if l == nil {
		l = source
	}
	if p := l.active.Load(); p != nil && p.rawTag == rawTag {
		return p
	}
	l.mu.Lock()
	if p := l.plans[rawTag]; p != nil {
		l.mu.Unlock()
		l.active.Store(p)
		return p
	}
	p := resolvePlan(l.cats, rawTag)
	if l.plans == nil {
		l.plans = make(map[string]*langPlan, 4)
	} else if len(l.plans) >= maxCachedPlans {
		clear(l.plans)
	}
	l.plans[rawTag] = p
	l.mu.Unlock()
	l.active.Store(p)
	return p
}

func resolvePlan(cats map[string]*Catalog, rawTag string) *langPlan {
	norm := normalize(rawTag)
	topRule, topRuleTag := pluralRuleForNormalized(norm)
	p := &langPlan{
		rawTag:       rawTag,
		tag:          norm,
		plural:       topRule,
		singlePlural: true,
		isKo:         baseNormalized(norm) == "ko",
		dir:          directionNormalized(norm),
	}
	t := norm
	for t != "" {
		rule, ruleTag := pluralRuleForNormalized(t)
		if c := cats[t]; c != nil {
			if len(c.Messages) > 0 {
				p.chain = append(p.chain, c)
			}
			if len(c.Plurals) > 0 {
				p.pluralChain = append(p.pluralChain, planCatalog{cat: c, plural: rule})
				if ruleTag != topRuleTag {
					p.singlePlural = false
				}
			}
		}
		if c := builtin[t]; c != nil {
			if len(c.Messages) > 0 {
				p.chain = append(p.chain, c)
			}
			if len(c.Plurals) > 0 {
				p.pluralChain = append(p.pluralChain, planCatalog{cat: c, plural: rule})
				if ruleTag != topRuleTag {
					p.singlePlural = false
				}
			}
		}
		i := strings.LastIndexByte(t, '-')
		if i < 0 {
			break
		}
		t = t[:i]
	}
	p.groupSep = p.text(",", "group separator")
	p.decimalSep = p.text(".", "decimal separator")
	return p
}

// lookup returns the translation of key with context ctx from p's fallback
// catalog chain without allocating intermediate tag or key slices.
func (p *langPlan) lookup(key, ctx string) (string, bool) {
	if len(p.chain) == 0 {
		return "", false
	}
	if ctx != "" {
		ctxKey := key + " [" + ctx + "]"
		for _, c := range p.chain {
			if s, ok := c.Messages[ctxKey]; ok && s != "" {
				return s, true
			}
		}
	}
	for _, c := range p.chain {
		if s, ok := c.Messages[key]; ok && s != "" {
			return s, true
		}
	}
	return "", false
}

// lookupPlural resolves a plural message by its singular key and count.
// Entries whose selected form and Other fallback are empty are skipped so
// broader fallback catalogs still apply.
func (p *langPlan) lookupPlural(n int, key, ctx string) (string, bool) {
	if len(p.pluralChain) == 0 {
		return "", false
	}
	u := absUint(n)
	var ctxKey string
	if ctx != "" {
		ctxKey = key + " [" + ctx + "]"
	}
	if p.singlePlural {
		cat := p.plural(u)
		if ctxKey != "" {
			for _, pc := range p.pluralChain {
				if f, ok := pc.cat.Plurals[ctxKey]; ok {
					if s := f.pick(cat); s != "" {
						return s, true
					}
				}
			}
		}
		for _, pc := range p.pluralChain {
			if f, ok := pc.cat.Plurals[key]; ok {
				if s := f.pick(cat); s != "" {
					return s, true
				}
			}
		}
		return "", false
	}
	if ctxKey != "" {
		for _, pc := range p.pluralChain {
			if f, ok := pc.cat.Plurals[ctxKey]; ok {
				if s := f.pick(pc.plural(u)); s != "" {
					return s, true
				}
			}
		}
	}
	for _, pc := range p.pluralChain {
		if f, ok := pc.cat.Plurals[key]; ok {
			if s := f.pick(pc.plural(u)); s != "" {
				return s, true
			}
		}
	}
	return "", false
}

// text returns key with context ctx translated under p, or key.
func (p *langPlan) text(key, ctx string) string {
	if s, ok := p.lookup(key, ctx); ok {
		return s
	}
	return key
}

func readSource[T any](r ggui.Read, hasRead bool, src ggui.Source[T]) T {
	if hasRead {
		return r.Get(src)
	}
	return reactive.Get(src)
}

func (l *Localizer) langIn(r ggui.Read, hasRead bool) string {
	if l == nil || l.lang == nil {
		return ""
	}
	if hasRead {
		return r.Get(l.lang)
	}
	return reactive.Get(l.lang)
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
		p := l.plan(tag)
		s, ok := p.lookup(d.key, d.ctx)
		if !ok {
			s = d.key
		}
		if d.args == nil {
			return s
		}
		return l.format(r, hasRead, ok && p.isKo, s, *d.args)
	case kindPlural:
		return l.plural(r, hasRead, l.plan(tag), d.n, d.key, d.other, d.ctx, d.arguments())
	case kindPluralOf:
		args := d.arguments()
		n := readSource(r, hasRead, args[0].(ggui.Source[int]))
		return l.plural(r, hasRead, l.plan(tag), n, d.key, d.other, d.ctx, args[1:])
	case kindSince:
		return l.sincePlan(l.plan(tag), d.value().(timeArg).t, hasRead || l != source)
	case kindSinceOf:
		t := readSource(r, hasRead, d.value().(ggui.Source[time.Time]))
		return l.sincePlan(l.plan(tag), t, hasRead || l != source)
	case kindBytes:
		return l.bytes(l.plan(tag), d.value().(int64))
	case kindBytesOf:
		return l.bytes(l.plan(tag), readSource(r, hasRead, d.value().(ggui.Source[int64])))
	case kindNumber:
		return l.number(l.plan(tag), d.value())
	case kindNumberOf:
		return l.number(l.plan(tag), d.value().(numSource).readNumber(r, hasRead))
	case kindDate:
		da := d.value().(timeArg)
		return l.date(l.plan(tag), da.t, da.style)
	case kindDateOf:
		da := d.value().(dateSourceArg)
		return l.date(l.plan(tag), readSource(r, hasRead, da.t), da.style)
	}
	return d.key
}

// plural resolves a plural message: the form of n's category in the matched
// catalog's language, with n the first argument.
func (l *Localizer) plural(r ggui.Read, hasRead bool, p *langPlan, n int, singular, plural, ctx string, args []any) string {
	all := append([]any{n}, args...)
	if f, ok := p.lookupPlural(n, singular, ctx); ok {
		return l.format(r, hasRead, p.isKo, f, all)
	}
	if n == 1 || n == -1 {
		return l.format(r, hasRead, false, singular, all)
	}
	return l.format(r, hasRead, false, plural, all)
}

// format formats f, with isKo indicating whether f came from a Korean catalog,
// with args, each Message or reader among them resolved first. A message with
// no arguments is shown as written.
func (l *Localizer) format(r ggui.Read, hasRead bool, isKo bool, f string, args []any) string {
	if len(args) == 0 {
		return f
	}
	resolved := make([]any, len(args))
	for i, a := range args {
		resolved[i] = l.resolve(r, hasRead, a)
	}
	if isKo && strings.IndexByte(f, '{') >= 0 {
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
		return reactive.Get(v)
	}
	if hasRead {
		return ggui.ReadFormatArg(r, a)
	}
	if ar, ok := a.(reactive.AnyReader); ok {
		return reactive.GetAny(ar)
	}
	return a
}

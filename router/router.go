// Package router maps application URLs to pages rendered inside persistent
// layouts. Describe the whole route tree with Page, Layout, Group, NotFound
// and Redirect, pass it to New, and mount the Router's View once.
package router

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// ErrNotMounted is returned by navigation before the router's View mounts.
var ErrNotMounted = errors.New("router: View is not mounted")

const maxChain = 8

// ErrRedirectLoop is returned when navigation keeps triggering navigation
// without an intervening frame, or when redirects form a cycle.
var ErrRedirectLoop = fmt.Errorf("router: more than %d chained navigations without a frame", maxChain)

var routerEnvKey = ggui.NewEnvKey[*Router]("router")

// Provide stores r in Env for the subtree under child so any descendant can
// look it up with Of(env).
func Provide(r *Router, child ggui.Widget) ggui.Widget {
	return ggui.Provide(routerEnvKey, r, child)
}

// Of retrieves the nearest Router provided in env, or (nil, false) if none.
func Of(env ggui.Env) (*Router, bool) {
	r, ok := env.Get(routerEnvKey)
	if !ok || r == nil {
		return nil, false
	}
	return r, true
}

// Router matches locations, reconciles the mounted branch and drives history.
type Router struct {
	trie    routeTrie
	targets map[RouteID]*route
	builtin *route // the screen used when no NotFound applies

	history  History
	viewMade bool
	mounted  bool
	post     func(func())
	keep     string                   // the key Keep gave, or ""
	kept     *ggui.StateValue[string] // the URL ggui dev keeps, while mounted under it

	loc           *ggui.StateValue[Location]
	canonicalPath *ggui.StateValue[string] // cached canonicalDecoded(u.decoded), or "" for unparseable URL
	leaf          *ggui.StateValue[*route]
	pos           *ggui.StateValue[[2]int]
	root          *ggui.StateValue[*entry]

	current []*entry
	chain   int
}

// entry is one mounted level: an instance and, for a layout, the state its
// outlet follows.
type entry struct {
	inst  instance
	child *ggui.StateValue[*entry]
}

// New validates routes and returns their router. It panics on programmer
// errors such as ambiguous patterns, naming each effective path. New never
// mutates routes, so a []Route slice can be safely reused across routers.
func New(routes ...Route) *Router {
	r := &Router{
		targets:       map[RouteID]*route{},
		loc:           ggui.State(Location{Path: "/"}).WithEqual(Location.Equal),
		canonicalPath: ggui.State("/"),
		leaf:          ggui.State[*route](nil),
		pos:           ggui.State([2]int{0, 1}),
		root:          ggui.State[*entry](nil),
	}
	compile(r, routes)
	return r
}

// History replaces the default: memory history starting at "/" on native
// builds, Hash on js/wasm. Call it before View.
func (r *Router) History(h History) *Router {
	if r.viewMade {
		panic("router: History configured after View")
	}
	r.history = h
	return r
}

// DevKeep has ggui dev keep the router's location across the restart that
// follows each rebuild, under key. Call it before View.
//
//	r := router.New(routes...).DevKeep("router")
func (r *Router) DevKeep(key string) *Router {
	if r.viewMade {
		panic("router: DevKeep configured after View")
	}
	r.keep = key
	return r
}

// View returns the widget that renders the matched branch and automatically
// provides r in Env for all descendants. Mount it once; disposing it
// unsubscribes history and disposes every route.
func (r *Router) View() ggui.Widget {
	r.viewMade = true
	if r.history == nil {
		r.history = defaultHistory()
	}
	return Provide(r, ggui.Component(func(ggui.Build) ggui.Widget {
		if r.mounted {
			panic("router: View is already mounted")
		}
		r.mounted = true
		r.post = ggui.UIThread()
		if d, ok := r.history.(dispatched); ok {
			d.setDispatch(r.post)
		}
		stop := r.history.Subscribe(r.traverse)
		reactive.OnCleanup(func() {
			stop()
			r.mounted = false
			r.current = nil
			r.kept = nil
			reactive.Set(r.root, nil)
		})
		r.traverse(r.start())
		return ggui.Remount(r.root, r.build)
	}))
}

// start is the entry View mounts on: the history's current one, or, under
// ggui dev with a location kept by Keep, that location in its place.
func (r *Router) start() Entry {
	e := r.history.Current()
	if r.keep == "" || !ggui.DevKeepActive() {
		return e
	}
	r.kept = ggui.State(e.URL).DevKeep(r.keep)
	if url := reactive.Peek(r.kept); url != e.URL {
		if next, err := r.history.Replace(url); err == nil {
			e = next
		}
	}
	return e
}

// dispatched is implemented by adapters whose events arrive off the UI
// thread, such as browser callbacks; the router hands them its dispatcher.
type dispatched interface{ setDispatch(post func(func())) }

// match resolves redirects (including :param substitution and query
// preservation) with loop detection, and falls back to the NotFound of the
// most specific enclosing layout/section.
func (r *Router) match(u parsedURL) (parsedURL, *route, map[string]string, bool, error) {
	redirected := false
	var firstRaw []string
	var seen map[string]bool
	for hops := 0; ; hops++ {
		leaf, params := r.matchLeaf(u.decoded)
		if leaf == nil {
			break
		}
		if leaf.kind != kindRedirect {
			return u, leaf, params, redirected, nil
		}
		if hops >= maxChain {
			return parsedURL{}, nil, nil, false, ErrRedirectLoop
		}
		switch hops {
		case 0:
			firstRaw = u.raw
		case 1:
			if slices.Equal(u.raw, firstRaw) {
				return parsedURL{}, nil, nil, false, ErrRedirectLoop
			}
			seen = map[string]bool{
				"/" + strings.Join(firstRaw, "/"): true,
				u.path():                          true,
			}
		default:
			key := u.path()
			if seen[key] {
				return parsedURL{}, nil, nil, false, ErrRedirectLoop
			}
			seen[key] = true
		}
		next, err := expandRedirect(leaf, u, params)
		if err != nil {
			return parsedURL{}, nil, nil, false, err
		}
		u, redirected = next, true
	}
	if nf, params := r.matchNotFound(u.decoded); nf != nil {
		return u, nf, params, redirected, nil
	}
	return u, r.builtin, nil, redirected, nil
}

// traverse commits a history entry the router did not create itself: the
// initial entry or a Back/Forward event.
func (r *Router) traverse(e Entry) {
	u, err := parseURL(e.URL)
	if err != nil {
		loc := Location{Path: e.URL, Entry: e.ID}
		r.commit(loc, "", r.builtin, nil)
		return
	}
	origDecoded := u.decoded
	u, leaf, params, redirected, err := r.match(u)
	if err != nil {
		loc := Location{Path: e.URL, Entry: e.ID}
		r.commit(loc, canonicalDecoded(origDecoded), r.builtin, nil)
		return
	}
	loc := u.location()
	if redirected {
		if next, err := r.history.Replace(loc.String()); err == nil {
			e = next
		}
	}
	loc.Entry = e.ID
	r.commit(loc, canonicalDecoded(u.decoded), leaf, params)
}

// Navigate pushes an application-absolute URL such as /projects/1?tab=a.
// Unknown routes are valid and show a not-found screen.
func (r *Router) Navigate(url string) error {
	ggui.AssertUIThread("router.Navigate")
	return r.navigate(url, false)
}

// Replace is Navigate without a new history entry.
func (r *Router) Replace(url string) error {
	ggui.AssertUIThread("router.Replace")
	return r.navigate(url, true)
}

// URL builds the application-absolute URL for t in this router's compiled
// route table.
func (r *Router) URL(t Target, params Params) (string, error) {
	rt := r.targets[t.id]
	if rt == nil {
		return "", errUnattached
	}
	return buildURL(rt.pattern, params)
}

// NavigateTarget pushes the URL built for t with params.
func (r *Router) NavigateTarget(t Target, params Params) error {
	u, err := r.URL(t, params)
	if err != nil {
		return err
	}
	return r.Navigate(u)
}

// ReplaceTarget replaces the current entry with the URL built for t with params.
func (r *Router) ReplaceTarget(t Target, params Params) error {
	u, err := r.URL(t, params)
	if err != nil {
		return err
	}
	return r.Replace(u)
}

// navigate commits at once. A call from a page's setup runs during the
// frame's flush, after the commit that mounted the page, so it needs no
// queue; chain stops a page that keeps navigating.
func (r *Router) navigate(url string, replace bool) error {
	if !r.mounted {
		return ErrNotMounted
	}
	u, err := parseURL(url)
	if err != nil {
		return err
	}
	// A redirect's own URL never enters history: the destination is pushed
	// or replaced in its place.
	u, leaf, params, _, err := r.match(u)
	if err != nil {
		return err
	}
	loc := u.location()
	s := loc.String()
	if s == reactive.Peek(r.loc).String() {
		return nil
	}
	r.chain++
	if r.chain == 1 {
		r.post(func() { r.chain = 0 })
	}
	if r.chain > maxChain {
		return ErrRedirectLoop
	}
	var e Entry
	if replace {
		e, err = r.history.Replace(s)
	} else {
		e, err = r.history.Push(s)
	}
	if err != nil {
		return err
	}
	loc.Entry = e.ID
	r.commit(loc, canonicalDecoded(u.decoded), leaf, params)
	return nil
}

// commit publishes the location and match together, then reconciles.
func (r *Router) commit(loc Location, canonical string, leaf *route, params map[string]string) {
	index, length := r.history.Position()
	if r.kept != nil {
		reactive.Set(r.kept, loc.String())
	}
	reactive.Set(r.loc, loc)
	reactive.Set(r.canonicalPath, canonical)
	reactive.Set(r.leaf, leaf)
	reactive.Set(r.pos, [2]int{index, length})
	r.reconcile(branch(leaf, params))
}

// reconcile keeps the longest common instance prefix and writes only the
// outlet at the first diverging depth. Outlets below it are created fresh
// with their initial entry, so they never observe a location their
// ancestors are about to discard.
func (r *Router) reconcile(next []instance) {
	old := r.current
	d := 0
	for d < len(old) && d < len(next) && old[d].inst.key == next[d].key {
		d++
	}
	if d == len(old) && d == len(next) {
		return
	}
	fresh := make([]*entry, len(next))
	copy(fresh, old[:d])
	var first *entry
	for i := len(next) - 1; i >= d; i-- {
		e := &entry{inst: next[i]}
		if next[i].route.kind == kindLayout {
			e.child = ggui.State(first)
		}
		fresh[i], first = e, e
	}
	r.current = fresh
	if d == 0 {
		reactive.Set(r.root, first)
	} else {
		reactive.Set(old[d-1].child, first)
	}
}

// build mounts one entry under the Scope its outlet's Remount provides.
func (r *Router) build(_ ggui.Build, e *entry) ggui.Widget {
	if e == nil {
		return nil
	}
	c := &Context{r: r, inst: e.inst, scope: ggui.CurrentScope()}
	if !c.scope.IsZero() {
		reactive.OnCleanup(func() {
			c.disposed = true
			c.queries = nil
		})
	}
	rt := e.inst.route
	if rt.kind == kindLayout {
		return rt.layout(c, ggui.Remount(e.child, r.build))
	}
	return rt.page(c)
}

// Back moves one entry back; it is a no-op at the first entry.
func (r *Router) Back() {
	ggui.AssertUIThread("router.Back")
	r.traversal(-1)
}

// Forward moves one entry forward; it is a no-op at the last entry.
func (r *Router) Forward() {
	ggui.AssertUIThread("router.Forward")
	r.traversal(1)
}

func (r *Router) traversal(delta int) {
	if r.mounted {
		r.history.Go(delta)
	}
}

// Location returns a reactive Source for the current location.
func (r *Router) Location() ggui.Source[Location] { return r.loc }

var canBackLift = ggui.NewLift(func(rd ggui.Read, r *Router) bool {
	if r == nil {
		return false
	}
	return rd.Get(r.pos)[0] > 0
})

var canForwardLift = ggui.NewLift(func(rd ggui.Read, r *Router) bool {
	if r == nil {
		return false
	}
	p := rd.Get(r.pos)
	return p[0] < p[1]-1
})

// CanBack reports whether Back has an entry to move to.
func (r *Router) CanBack() ggui.Source[bool] {
	return canBackLift.Bind(r)
}

// CanForward reports whether Forward has an entry to move to.
func (r *Router) CanForward() ggui.Source[bool] {
	return canForwardLift.Bind(r)
}

type activeKey struct {
	r         *Router
	canonical string
	exact     bool
}

var activeLift = ggui.NewLift(func(rd ggui.Read, k activeKey) bool {
	curCanon := rd.Get(k.r.canonicalPath)
	if !k.exact && k.canonical == "/" {
		return true
	}
	if curCanon == "" {
		return false
	}
	if k.exact {
		return curCanon == k.canonical
	}
	return curCanon == k.canonical ||
		(len(curCanon) > len(k.canonical) && curCanon[len(k.canonical)] == '/' && strings.HasPrefix(curCanon, k.canonical))
})

// ActiveExact reports whether the normalized current path equals path exactly,
// comparing whole decoded segments and ignoring query and fragment. Unlike
// ActivePrefix("/"), ActiveExact("/") is true only at "/".
func (r *Router) ActiveExact(path string) ggui.Source[bool] {
	u, err := parseURL(path)
	if err != nil {
		panic(err)
	}
	return activeLift.Bind(activeKey{
		r:         r,
		canonical: canonicalDecoded(u.decoded),
		exact:     true,
	})
}

// ActivePrefix reports whether the normalized current path equals path or
// lies below it (starts with path + "/"), comparing whole decoded segments and
// ignoring query and fragment. For "/", it matches every path.
func (r *Router) ActivePrefix(path string) ggui.Source[bool] {
	u, err := parseURL(path)
	if err != nil {
		panic(err)
	}
	return activeLift.Bind(activeKey{
		r:         r,
		canonical: canonicalDecoded(u.decoded),
		exact:     false,
	})
}

type targetActiveKey struct {
	r  *Router
	id RouteID
}

var targetActiveLift = ggui.NewLift(func(rd ggui.Read, k targetActiveKey) bool {
	if k.r == nil || k.id == 0 {
		return false
	}
	l := rd.Get(k.r.leaf)
	return l != nil && l.target.id == k.id
})

// ActiveTarget reports whether t's page is the currently matched leaf in r.
func (r *Router) ActiveTarget(t Target) ggui.Source[bool] {
	return targetActiveLift.Bind(targetActiveKey{r: r, id: t.id})
}

var currentTargetLift = ggui.NewLift(func(rd ggui.Read, r *Router) Target {
	if r == nil {
		return Target{}
	}
	if l := rd.Get(r.leaf); l != nil {
		return l.target
	}
	return Target{}
})

// Current is the Target of the matched page, or the zero Target for a
// not-found screen or an unmounted router.
func (r *Router) Current() ggui.Source[Target] {
	return currentTargetLift.Bind(r)
}

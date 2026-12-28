package router

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// PageFunc builds a page or not-found screen once per mount.
type PageFunc func(*Context) ggui.Widget

// LayoutFunc builds persistent chrome around page, the layout's outlet.
// Place page exactly once in the returned tree.
type LayoutFunc func(c *Context, page ggui.Widget) ggui.Widget

// Params supplies path parameter values by name.
type Params map[string]string

// RouteID uniquely identifies a route definition across routers.
// It is an immutable value assigned when a Route is constructed.
type RouteID uint64

var nextRouteID atomic.Uint64

func allocRouteID() RouteID {
	return RouteID(nextRouteID.Add(1))
}

type nodeKind uint8

const (
	nodeZero nodeKind = iota
	nodePage
	nodeLayout
	nodeGroup
	nodeNotFound
	nodeRedirect
)

// Route is an immutable value describing a node of a route tree.
// A Route or []Route slice can be safely reused across multiple Routers
// and concurrent goroutines without mutation.
type Route struct {
	id          RouteID
	kind        nodeKind
	path        string
	to          string
	page        PageFunc
	layout      LayoutFunc
	notFound    PageFunc
	hasNotFound bool
	children    []Route
}

// ID returns the immutable RouteID assigned when this Route was constructed.
func (r Route) ID() RouteID { return r.id }

// Target returns an immutable Target handle for a page Route.
// For non-page routes it returns the zero Target.
func (r Route) Target() Target {
	if r.kind != nodePage {
		return Target{}
	}
	return Target{id: r.id}
}

// NotFound returns a modified copy of r with build registered as the
// not-found handler for this layout or group section. It does not mutate r.
func (r Route) NotFound(build func(*Context) ggui.Widget) Route {
	r.id = allocRouteID()
	r.notFound = build
	r.hasNotFound = true
	return r
}

// Page shows build at path, relative to the enclosing section. "/" is the
// section's own URL. Call Target() on the returned Route to obtain a reusable
// Target handle.
func Page(path string, build PageFunc) Route {
	return Route{
		id:   allocRouteID(),
		kind: nodePage,
		path: path,
		page: build,
	}
}

// Layout places children under path and renders them inside build. An
// empty path adds no URL segment.
func Layout(path string, build LayoutFunc, children ...Route) Route {
	return Route{
		id:       allocRouteID(),
		kind:     nodeLayout,
		path:     path,
		layout:   build,
		children: slices.Clone(children),
	}
}

// Group places children under path without adding UI.
func Group(path string, children ...Route) Route {
	return Route{
		id:       allocRouteID(),
		kind:     nodeGroup,
		path:     path,
		children: slices.Clone(children),
	}
}

// NotFound shows build for unknown URLs inside the enclosing section.
func NotFound(build PageFunc) Route {
	return Route{
		id:   allocRouteID(),
		kind: nodeNotFound,
		page: build,
	}
}

// Redirect replaces a visit to path with target before anything mounts.
// :param and *catchall segments in target are substituted from matched
// parameters (URL-escaped), and incoming query parameters are preserved
// unless target explicitly specifies its own query string.
func Redirect(path, target string) Route {
	return Route{
		id:   allocRouteID(),
		kind: nodeRedirect,
		path: path,
		to:   target,
	}
}

type routeKind uint8

const (
	kindLayout routeKind = iota
	kindPage
	kindNotFound
	kindRedirect
)

// route is one compiled node owned by a single Router instance.
type route struct {
	id         int
	kind       routeKind
	pattern    []seg    // full effective pattern; for NotFound, its section
	paramCount int      // number of :param / *catchall segments in pattern
	layouts    []*route // enclosing layouts, outermost first
	layout     LayoutFunc
	page       PageFunc
	target     Target
	to         parsedURL // parsed static destination or template query/fragment
	toPattern  []seg     // non-nil when redirect target contains :param/*catchall placeholders
	toHasQuery bool      // true when redirect target explicitly contains '?'
	toHasFrag  bool      // true when redirect target explicitly contains '#'
}

type notFoundKey struct {
	sig      string
	layoutID int
}

type compiler struct {
	r            *Router
	seen         map[RouteID]bool
	leaves       map[string]*route      // page and redirect signatures
	notFounds    map[notFoundKey]*route // (section signature, innermost layout ID)
	leafList     []*route
	notFoundList []*route
	count        int
}

func (c *compiler) fail(format string, args ...any) {
	panic(fmt.Sprintf("router: "+format, args...))
}

func (c *compiler) add(r *route) *route {
	r.id = c.count
	r.paramCount = countParams(r.pattern)
	c.count++
	return r
}

func (c *compiler) mark(n Route) {
	if n.id == 0 {
		return
	}
	if c.seen[n.id] {
		c.fail("a route node is placed twice in the tree")
	}
	c.seen[n.id] = true
}

// join appends a registration path to a section pattern and checks the
// section rules: unique parameter names and a catch-all only in a leaf.
func (c *compiler) join(section []seg, path string, leaf bool) []seg {
	own, err := parsePattern(path)
	if err != nil {
		c.fail("%v", err)
	}
	out := append(append([]seg(nil), section...), own...)
	for i, s := range out {
		if s.kind == segStatic {
			continue
		}
		if s.kind == segCatchAll && (!leaf || i != len(out)-1) {
			c.fail("catch-all *%s must be the final segment of a page or redirect in %s", s.text, patternString(out))
		}
		for _, t := range out[:i] {
			if t.kind != segStatic && t.text == s.text {
				c.fail("parameter %q declared twice in %s", s.text, patternString(out))
			}
		}
	}
	return out
}

func (c *compiler) walk(nodes []Route, section []seg, layouts []*route) {
	for _, n := range nodes {
		if n.kind == nodeZero {
			c.fail("zero route in %s", patternString(section))
		}
		c.mark(n)
		switch n.kind {
		case nodeLayout:
			c.walkLayout(n, section, layouts)
		case nodeGroup:
			c.walkGroup(n, section, layouts)
		case nodePage:
			c.walkPage(n, section, layouts)
		case nodeRedirect:
			c.walkRedirect(n, section, layouts)
		case nodeNotFound:
			c.walkNotFound(n, section, layouts)
		default:
			c.fail("unknown route node kind %d", n.kind)
		}
	}
}

// walkLayout registers the layout and walks its children within it.
func (c *compiler) walkLayout(n Route, section []seg, layouts []*route) {
	if n.layout == nil {
		c.fail("nil layout at %s", patternString(section))
	}
	p := c.join(section, n.path, false)
	l := c.add(&route{kind: kindLayout, pattern: p, layouts: layouts, layout: n.layout})
	childLayouts := append(slices.Clip(layouts), l)
	if n.hasNotFound {
		c.registerNotFound(n.notFound, p, childLayouts)
	}
	c.walk(n.children, p, childLayouts)
}

// walkGroup walks the group's children within its section.
func (c *compiler) walkGroup(n Route, section []seg, layouts []*route) {
	p := c.join(section, n.path, false)
	if n.hasNotFound {
		c.registerNotFound(n.notFound, p, layouts)
	}
	c.walk(n.children, p, layouts)
}

// walkPage registers the page on this router's compiled route table without
// mutating n.
func (c *compiler) walkPage(n Route, section []seg, layouts []*route) {
	if n.hasNotFound {
		c.fail("NotFound can only be attached to a Layout or Group")
	}
	if n.page == nil {
		c.fail("nil page at %s", n.path)
	}
	p := c.join(section, n.path, true)
	t := Target{id: n.id}
	rt := c.leaf(&route{kind: kindPage, pattern: p, layouts: layouts, page: n.page, target: t})
	c.r.targets[t.id] = rt
}

// walkRedirect registers the redirect's destination template.
func (c *compiler) walkRedirect(n Route, section []seg, layouts []*route) {
	if n.hasNotFound {
		c.fail("NotFound can only be attached to a Layout or Group")
	}
	p := c.join(section, n.path, true)
	to, err := parseURL(n.to)
	if err != nil {
		c.fail("redirect %s → %q: %v", patternString(p), n.to, err)
	}
	beforeFrag, _, hasFrag := strings.Cut(n.to, "#")
	_, _, hasQuery := strings.Cut(beforeFrag, "?")

	var toPattern []seg
	hasParams := false
	for _, rawSeg := range to.raw {
		switch {
		case strings.HasPrefix(rawSeg, ":"):
			if len(rawSeg) == 1 {
				c.fail("redirect %s → %q: unnamed parameter", patternString(p), n.to)
			}
			name := rawSeg[1:]
			kind, ok := paramKind(p, name)
			if !ok {
				c.fail("redirect %s → %q: unknown parameter %q", patternString(p), n.to, name)
			}
			if kind == segCatchAll {
				c.fail("redirect %s → %q: catch-all *%s cannot substitute into parameter :%s", patternString(p), n.to, name, name)
			}
			toPattern = append(toPattern, seg{kind: segParam, text: name})
			hasParams = true
		case strings.HasPrefix(rawSeg, "*"):
			if len(rawSeg) == 1 {
				c.fail("redirect %s → %q: unnamed catch-all", patternString(p), n.to)
			}
			name := rawSeg[1:]
			if _, ok := paramKind(p, name); !ok {
				c.fail("redirect %s → %q: unknown parameter %q", patternString(p), n.to, name)
			}
			toPattern = append(toPattern, seg{kind: segCatchAll, text: name})
			hasParams = true
		default:
			toPattern = append(toPattern, seg{kind: segStatic, text: rawSeg})
		}
	}
	if !hasParams {
		toPattern = nil
	}
	c.leaf(&route{
		kind:       kindRedirect,
		pattern:    p,
		layouts:    layouts,
		to:         to,
		toPattern:  toPattern,
		toHasQuery: hasQuery,
		toHasFrag:  hasFrag,
	})
}

// walkNotFound registers the section's not-found page, one at most.
func (c *compiler) walkNotFound(n Route, section []seg, layouts []*route) {
	if n.hasNotFound {
		c.fail("NotFound can only be attached to a Layout or Group")
	}
	c.registerNotFound(n.page, section, layouts)
}

func (c *compiler) registerNotFound(build PageFunc, section []seg, layouts []*route) {
	if build == nil {
		c.fail("nil not-found page at %s", patternString(section))
	}
	layoutID := -1
	if n := len(layouts); n > 0 {
		layoutID = layouts[n-1].id
	}
	key := notFoundKey{sig: signature(section), layoutID: layoutID}
	if c.notFounds[key] != nil {
		c.fail("two NotFound nodes for section %s", patternString(section))
	}
	rt := c.add(&route{kind: kindNotFound, pattern: section, layouts: layouts, page: build})
	c.notFounds[key] = rt
	c.notFoundList = append(c.notFoundList, rt)
}

func (c *compiler) leaf(r *route) *route {
	sig := signature(r.pattern)
	if prev := c.leaves[sig]; prev != nil {
		c.fail("ambiguous routes %s and %s", patternString(prev.pattern), patternString(r.pattern))
	}
	c.leaves[sig] = r
	rt := c.add(r)
	c.leafList = append(c.leafList, rt)
	return rt
}

// expandRedirect builds the redirected parsedURL by substituting any :param or
// *catchall placeholders in rt.toPattern and preserving incoming query/fragment
// unless the redirect target explicitly specified its own.
func expandRedirect(rt *route, in parsedURL, params map[string]string) (parsedURL, error) {
	var out parsedURL
	if rt.toPattern == nil {
		out = rt.to
	} else {
		out.raw = make([]string, 0, len(rt.toPattern))
		out.decoded = make([]string, 0, len(rt.toPattern))
		for i, s := range rt.toPattern {
			switch s.kind {
			case segStatic:
				out.raw = append(out.raw, rt.to.raw[i])
				out.decoded = append(out.decoded, rt.to.decoded[i])
			case segParam:
				v := params[s.text]
				if v == "" || strings.Contains(v, "/") {
					return parsedURL{}, fmt.Errorf("router: invalid redirect parameter %q", s.text)
				}
				out.raw = append(out.raw, url.PathEscape(v))
				out.decoded = append(out.decoded, v)
			case segCatchAll:
				v := params[s.text]
				if v == "" {
					return parsedURL{}, fmt.Errorf("router: empty redirect catch-all %q", s.text)
				}
				for part := range strings.SplitSeq(v, "/") {
					if part == "" {
						return parsedURL{}, fmt.Errorf("router: empty segment in redirect catch-all %q", s.text)
					}
					out.raw = append(out.raw, url.PathEscape(part))
					out.decoded = append(out.decoded, part)
				}
			}
		}
	}
	if rt.toHasQuery {
		out.rawQuery = rt.to.rawQuery
	} else {
		out.rawQuery = in.rawQuery
	}
	if rt.toHasFrag {
		out.fragment = rt.to.fragment
	} else {
		out.fragment = in.fragment
	}
	return out, nil
}

// compile validates the tree and fills r's route tables without mutating routes.
func compile(r *Router, routes []Route) {
	c := &compiler{
		r:         r,
		seen:      map[RouteID]bool{},
		leaves:    map[string]*route{},
		notFounds: map[notFoundKey]*route{},
	}
	c.walk(routes, nil, nil)
	// The screen used when no NotFound applies.
	r.builtin = c.add(&route{kind: kindNotFound, page: func(*Context) ggui.Widget { return widget.Text("Not found") }})
	// Build the compiled flat-arena segment radix trie before static redirect validation.
	trie := newRouteTrie()
	for _, rt := range c.leafList {
		trie.insertLeaf(rt)
	}
	for _, rt := range c.notFoundList {
		trie.insertNotFound(rt)
	}
	trie.finalize()
	r.trie = trie
	// Statically validate redirects whose destination has no :param/*catchall
	// placeholders. Dynamic redirect chains are validated for parameter names
	// and catch-all compatibility in walkRedirect and bounded by ErrRedirectLoop
	// at runtime.
	for _, rt := range c.leafList {
		if rt.kind != kindRedirect || rt.toPattern != nil {
			continue
		}
		seen := map[string]bool{}
		cur := rt
		nextURL := cur.to
		for hops := 0; ; hops++ {
			next, nextParams := r.matchLeaf(nextURL.decoded)
			if next == nil {
				c.fail("redirect %s → %q matches no page", patternString(cur.pattern), nextURL.location())
			}
			if next.kind != kindRedirect {
				break
			}
			key := canonicalDecoded(nextURL.decoded)
			if seen[key] || hops >= maxChain {
				c.fail("redirect loop through %s", patternString(rt.pattern))
			}
			seen[key] = true
			var err error
			nextURL, err = expandRedirect(next, parsedURL{}, nextParams)
			if err != nil {
				c.fail("redirect %s → %q: %v", patternString(next.pattern), next.to.location(), err)
			}
			cur = next
		}
	}
}

// matchLeaf finds the most specific page or redirect for path.
func (r *Router) matchLeaf(path []string) (*route, map[string]string) {
	return r.trie.matchLeaf(path)
}

// matchNotFound finds the NotFound of the most specific section containing
// path, breaking equal-section ties in favor of deeper layout nesting, or nil
// for the built-in screen.
func (r *Router) matchNotFound(path []string) (*route, map[string]string) {
	return r.trie.matchNotFound(path)
}

func bestMatch(routes []*route, path []string, prefix bool) (*route, map[string]string) {
	trie := newRouteTrie()
	for _, rt := range routes {
		rt.paramCount = countParams(rt.pattern)
		if prefix {
			trie.insertNotFound(rt)
		} else {
			trie.insertLeaf(rt)
		}
	}
	trie.finalize()
	if prefix {
		return trie.matchNotFound(path)
	}
	return trie.matchLeaf(path)
}

// instance is one level of a matched branch: a layout, page or not-found
// screen with the parameters matched through it.
type instance struct {
	route  *route
	params map[string]string
	key    string
}

func newInstance(rt *route, all map[string]string) instance {
	var own map[string]string
	var b strings.Builder
	var numBuf [20]byte
	b.Write(strconv.AppendInt(numBuf[:0], int64(rt.id), 10))
	for _, s := range rt.pattern {
		if s.kind == segStatic {
			continue
		}
		if own == nil {
			own = map[string]string{}
		}
		v := all[s.text]
		own[s.text] = v
		b.WriteByte(':')
		b.Write(strconv.AppendInt(numBuf[:0], int64(len(v)), 10))
		b.WriteByte(':')
		b.WriteString(v)
	}
	return instance{rt, own, b.String()}
}

// branch is the chain of instances a location mounts, outermost first.
func branch(leaf *route, params map[string]string) []instance {
	out := make([]instance, 0, len(leaf.layouts)+1)
	for _, l := range leaf.layouts {
		out = append(out, newInstance(l, params))
	}
	return append(out, newInstance(leaf, params))
}

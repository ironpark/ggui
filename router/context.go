package router

import (
	"errors"
	"net/url"

	"github.com/ironpark/ggui"
)

type queryKey struct {
	r    *Router
	name string
}

var queryLift = ggui.NewLift(func(rd ggui.Read, k queryKey) string {
	return rd.Get(k.r.loc).Query(k.name)
})

// Context is the route-scoped handle a page, layout or not-found factory
// receives. It is valid only while its route instance is mounted.
type Context struct {
	r        *Router
	inst     instance
	scope    ggui.Scope
	disposed bool
	queries  map[string]*ggui.DerivedValue[string]
}

// Param returns a path parameter matched through this route node, or "".
// It is constant for the Context's lifetime: a parameter change remounts
// the instance with a new Context.
func (c *Context) Param(name string) string { return c.inst.params[name] }

// Query returns the first value of a query parameter, or "". It is a
// tracked read that notifies only when this name's value changes.
func (c *Context) Query(name string) string { return c.query(name).Get() }

// query is the reactive Source behind Query and QuerySource, made on first use
// while the Context is mounted. After disposal it falls back to a stateless
// lifted Source so no derived computation is attached to a dead owner.
func (c *Context) query(name string) ggui.Source[string] {
	if d := c.queries[name]; d != nil {
		return d
	}
	if c.disposed || c.scope.IsZero() {
		return queryLift.Bind(queryKey{r: c.r, name: name})
	}
	var d *ggui.DerivedValue[string]
	c.scope.Run(func() {
		d = c.r.loc.Map(func(l Location) string { return l.Query(name) })
	})
	if c.queries == nil {
		c.queries = map[string]*ggui.DerivedValue[string]{}
	}
	c.queries[name] = d
	return d
}

// Location reads the current location; it is a tracked read.
func (c *Context) Location() Location { return c.r.loc.Get() }

// QuerySource returns a reactive Source for the first value of query parameter
// name. While the Context is mounted, it notifies only when name's value changes.
func (c *Context) QuerySource(name string) ggui.Source[string] { return c.query(name) }

// LocationSource returns a reactive Source for the current location.
func (c *Context) LocationSource() ggui.Source[Location] { return c.r.loc }

// QueryValue is Query as a value to bind, for a page that shows it: a page
// factory runs once, so what it reads with Query is never read again.
func (c *Context) QueryValue(name string) ggui.Readable[string] { return c.query(name) }

// LocationValue is Location as a value to bind; see QueryValue.
func (c *Context) LocationValue() ggui.Readable[Location] { return c.r.loc }

// Navigate is Router.Navigate.
func (c *Context) Navigate(url string) error { return c.r.Navigate(url) }

// Replace is Router.Replace.
func (c *Context) Replace(url string) error { return c.r.Replace(url) }

// Back is Router.Back.
func (c *Context) Back() { c.r.Back() }

// Router returns the router that mounted this route.
func (c *Context) Router() *Router { return c.r }

// Target is an immutable, comparable value handle identifying a page Route.
// Pass it to any Router that compiled the route to build URLs, navigate, or
// observe whether the page is active.
type Target struct {
	id RouteID
}

var errUnattached = errors.New("router: target does not belong to this router")

// ID returns the Target's immutable RouteID.
func (t Target) ID() RouteID { return t.id }

// IsZero reports whether t is the zero Target (no page).
func (t Target) IsZero() bool { return t.id == 0 }

// URL fills the target's effective path in r with params. Pass nil for a page
// without parameters. Every parameter must be supplied.
func (t Target) URL(r *Router, params Params) (string, error) {
	if r == nil {
		return "", errUnattached
	}
	return r.URL(t, params)
}

// Navigate pushes the target's URL on r.
func (t Target) Navigate(r *Router, params Params) error {
	if r == nil {
		return errUnattached
	}
	return r.NavigateTarget(t, params)
}

// Replace replaces the current entry with the target's URL on r.
func (t Target) Replace(r *Router, params Params) error {
	if r == nil {
		return errUnattached
	}
	return r.ReplaceTarget(t, params)
}

// Active reports whether this target's page is the matched leaf on r, for any
// parameter values and query.
func (t Target) Active(r *Router) ggui.Source[bool] {
	return targetActiveLift.Bind(targetActiveKey{r: r, id: t.id})
}

// Location is an immutable snapshot of an application URL.
type Location struct {
	Path     string // normalized, escaped
	RawQuery string
	Fragment string
	Entry    uint64 // history entry ID

	parsed *parsedQuery // cached parse of RawQuery; pointer keeps Location comparable
}

type parsedQuery struct {
	raw    string
	values url.Values
}

func (l Location) queryValues() url.Values {
	if l.RawQuery == "" {
		return nil
	}
	if l.parsed != nil && l.parsed.raw == l.RawQuery {
		return l.parsed.values
	}
	v, _ := url.ParseQuery(l.RawQuery)
	return v
}

// Query returns the first value of name, or "".
func (l Location) Query(name string) string {
	return l.queryValues().Get(name)
}

// HasQuery reports whether name is present, even with an empty value.
func (l Location) HasQuery(name string) bool {
	return l.queryValues().Has(name)
}

// QueryAll returns a copy of every value of name.
func (l Location) QueryAll(name string) []string {
	v := l.queryValues()
	return append([]string(nil), v[name]...)
}

// String returns the application-absolute URL.
func (l Location) String() string {
	s := l.Path
	if l.RawQuery != "" {
		s += "?" + l.RawQuery
	}
	if l.Fragment != "" {
		s += "#" + (&url.URL{Fragment: l.Fragment}).EscapedFragment()
	}
	return s
}

package router

import (
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

func TestContextForwardsToItsRouter(t *testing.T) {
	t.Parallel()
	var ctx *Context
	r := New(
		Page("/", text("home")),
		Page("/items/:id", func(c *Context) ggui.Widget {
			ctx = c
			return widget.Text(c.Param("id"))
		}),
		Page("/next", text("next")),
	)
	r.History(Memory("/items/7?sort=asc"))
	p := ggui.NewProbe(r.View(), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()

	if ctx == nil {
		t.Fatal("the item page was not built for its initial URL")
	}
	if ctx.Router() != r {
		t.Error("Context.Router is not the router that mounted the page")
	}
	if got := reactive.Get(ctx.Location()); got.Path != "/items/7" || got.RawQuery != "sort=asc" {
		t.Errorf("Context.Location = %+v, want /items/7?sort=asc", got)
	}
	if got := ctx.Param("missing"); got != "" {
		t.Errorf("Param of an undeclared name = %q, want empty", got)
	}
	if err := ctx.Navigate("/next"); err != nil {
		t.Fatalf("Context.Navigate: %v", err)
	}
	p.Frame()
	if got := reactive.Get(r.Location()).Path; got != "/next" {
		t.Fatalf("Context.Navigate landed on %s, want /next", got)
	}
	ctx.Back()
	p.Frame()
	if got := reactive.Get(r.Location()).String(); got != "/items/7?sort=asc" {
		t.Errorf("Context.Back landed on %s, want /items/7?sort=asc", got)
	}
}

func TestLocationQueryHelpers(t *testing.T) {
	t.Parallel()
	l := Location{Path: "/search", RawQuery: "q=go&tag=a&tag=b&flag&empty="}
	cases := []struct {
		name  string
		first string
		has   bool
		all   []string
	}{
		{"q", "go", true, []string{"go"}},
		{"tag", "a", true, []string{"a", "b"}},
		{"flag", "", true, []string{""}},
		{"empty", "", true, []string{""}},
		{"absent", "", false, nil},
	}
	for _, c := range cases {
		if got := l.Query(c.name); got != c.first {
			t.Errorf("Query(%q) = %q, want %q", c.name, got, c.first)
		}
		if got := l.HasQuery(c.name); got != c.has {
			t.Errorf("HasQuery(%q) = %v, want %v", c.name, got, c.has)
		}
		if got := l.QueryAll(c.name); !slices.Equal(got, c.all) {
			t.Errorf("QueryAll(%q) = %q, want %q", c.name, got, c.all)
		}
	}
	all := l.QueryAll("tag")
	all[0] = "changed"
	if l.Query("tag") != "a" {
		t.Error("QueryAll returned storage shared with the location")
	}
}

func TestLocationStringEscapesTheFragment(t *testing.T) {
	t.Parallel()
	cases := []struct {
		l    Location
		want string
	}{
		{Location{Path: "/"}, "/"},
		{Location{Path: "/a", RawQuery: "x=1"}, "/a?x=1"},
		{Location{Path: "/a", Fragment: "part two"}, "/a#part%20two"},
		{Location{Path: "/a", RawQuery: "x=1", Fragment: "top"}, "/a?x=1#top"},
	}
	for _, c := range cases {
		if got := c.l.String(); got != c.want {
			t.Errorf("%+v.String() = %q, want %q", c.l, got, c.want)
		}
	}
}

func TestDisposedContextQueryAndLocationCache(t *testing.T) {
	t.Parallel()
	var oldCtx *Context
	r := New(
		Page("/", func(c *Context) ggui.Widget {
			oldCtx = c
			_ = c.Query("q")
			return widget.Text("home")
		}),
		Page("/other", text("other")),
	)
	r.History(Memory("/?q=one&tag=x"))
	p := ggui.NewProbe(r.View(), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()

	// Location caches parsed query values and compares equal deterministically
	// via Location.Equal regardless of cached parsed pointer identity.
	loc := reactive.Get(r.Location())
	if loc.parsed == nil || loc.Query("q") != "one" || !loc.HasQuery("tag") {
		t.Fatalf("expected cached parsed query on Location: %+v", loc)
	}
	if !loc.Equal(reactive.Get(r.Location())) {
		t.Fatal("identical Location values did not compare equal")
	}
	manual := Location{Path: "/", RawQuery: "q=one&tag=x", Entry: loc.Entry}
	if !loc.Equal(manual) {
		t.Fatal("cached Location and literal Location with identical fields did not compare equal")
	}
	mut := loc
	mut.RawQuery = "q=two"
	if loc.Equal(mut) {
		t.Fatal("Locations with different RawQuery compared equal")
	}
	if got := mut.Query("q"); got != "two" {
		t.Fatalf("mutated RawQuery returned stale cache %q, want two", got)
	}

	if err := r.Navigate("/other?q=after"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if !oldCtx.disposed || oldCtx.queries != nil {
		t.Fatal("departed Context was not marked disposed and cleared")
	}
	if got := reactive.Get(oldCtx.Query("q")); got != "after" {
		t.Fatalf("disposed Context.Query = %q, want after", got)
	}
	if oldCtx.queries != nil {
		t.Fatal("disposed Context.Query attached a derived computation to a dead owner")
	}
}

func TestLocationEqualWithQueryAndNoSpuriousNotify(t *testing.T) {
	t.Parallel()

	u1, err := parseURL("/search?q=go&tag=a&tag=b#top")
	if err != nil {
		t.Fatal(err)
	}
	u2, err := parseURL("/search?q=go&tag=a&tag=b#top")
	if err != nil {
		t.Fatal(err)
	}
	l1 := u1.location()
	l2 := u2.location()
	l1.Entry = 3
	l2.Entry = 3
	if l1.parsed == l2.parsed {
		t.Fatal("expected distinct cached parsedQuery pointers for test setup")
	}
	if !l1.Equal(l2) {
		t.Fatalf("Location.Equal(%+v, %+v) = false, want true", l1, l2)
	}
	literal := Location{Path: "/search", RawQuery: "q=go&tag=a&tag=b", Fragment: "top", Entry: 3}
	if !l1.Equal(literal) || !literal.Equal(l1) {
		t.Fatal("Location.Equal must be symmetric and ignore cached parsed state")
	}
	if l1.Equal(Location{Path: "/other", RawQuery: "q=go&tag=a&tag=b", Fragment: "top", Entry: 3}) {
		t.Fatal("different Path compared equal")
	}
	if l1.Equal(Location{Path: "/search", RawQuery: "q=go&tag=a", Fragment: "top", Entry: 3}) {
		t.Fatal("different RawQuery compared equal")
	}
	if l1.Equal(Location{Path: "/search", RawQuery: "q=go&tag=a&tag=b", Fragment: "bot", Entry: 3}) {
		t.Fatal("different Fragment compared equal")
	}
	if l1.Equal(Location{Path: "/search", RawQuery: "q=go&tag=a&tag=b", Fragment: "top", Entry: 4}) {
		t.Fatal("different Entry compared equal")
	}

	// Verify r.loc uses WithEqual(Location.Equal) and drops redundant writes
	// with freshly parsed query caches for the same URL and entry.
	var runs int
	r := New(Page("/search", func(c *Context) ggui.Widget {
		txt := ggui.Derived(func(rd ggui.Read) string {
			runs++
			return rd.Get(c.Location()).String()
		})
		return widget.TextOf(txt)
	}))
	h := Memory("/search?q=go&tag=a")
	r.History(h)
	p := ggui.NewProbe(r.View(), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if runs != 1 {
		t.Fatalf("initial runs = %d, want 1", runs)
	}

	// Re-delivering the exact same entry via traverse creates a fresh parsedQuery
	// pointer, yet Location.Equal must suppress spurious re-notification.
	r.traverse(h.Current())
	p.Frame()
	if runs != 1 {
		t.Fatalf("redundant traverse re-notified subscribers: runs = %d, want 1", runs)
	}
}

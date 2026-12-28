package router

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

func TestTrieStaticFanoutRegimesAndBacktracking(t *testing.T) {
	t.Parallel()
	// Exercise <=4 (linear), 5..16 (binary search), and >16 (map index) fanouts
	// together with :param and *catchall backtracking.
	var routes []Route
	for i := range 24 {
		routes = append(routes,
			Page(fmt.Sprintf("/s%02d/exact", i), text(fmt.Sprintf("exact-%d", i))),
			Group(fmt.Sprintf("/s%02d", i), NotFound(text(fmt.Sprintf("nf-%d", i)))),
		)
	}
	// Medium fanout (10 children) under /med
	var med []Route
	for i := range 10 {
		med = append(med, Page(fmt.Sprintf("/m%02d", i), text(fmt.Sprintf("m-%d", i))))
	}
	routes = append(routes,
		Group("/med", med...),
		Page("/:section/fallback", text("param-fallback")),
		Page("/:section/*rest", text("param-catchall")),
		Group("/:section", NotFound(text("param-nf"))),
	)

	r := New(routes...)

	// Confirm the compiled trie uses both map (>16) and sorted slice (5..16).
	if r.trie.nodes[0].staticIndex == nil {
		t.Fatal("expected root staticIndex map for >16 static edges")
	}
	medNode := r.trie.nodes[0].findStatic("med")
	if medNode < 0 || r.trie.nodes[medNode].staticIndex != nil || len(r.trie.nodes[medNode].statics) != 10 {
		t.Fatalf("expected /med node to use sorted slice of len 10, got idx=%d", medNode)
	}

	cases := []struct {
		url      string
		wantPat  string
		wantP    map[string]string
		notFound bool
	}{
		{"/s00/exact", "/s00/exact", nil, false},
		{"/s23/exact", "/s23/exact", nil, false},
		{"/med/m00", "/med/m00", nil, false},
		{"/med/m09", "/med/m09", nil, false},
		// Static prefix /s05 exists, but /s05/fallback must backtrack to /:section/fallback.
		{"/s05/fallback", "/:section/fallback", map[string]string{"section": "s05"}, false},
		// Static prefix /s05 exists, /s05/a/b must backtrack to /:section/*rest.
		{"/s05/a/b", "/:section/*rest", map[string]string{"section": "s05", "rest": "a/b"}, false},
		// Static prefix /med exists, /med/unknown/extra backtracks to /:section/*rest.
		{"/med/unknown/extra", "/:section/*rest", map[string]string{"section": "med", "rest": "unknown/extra"}, false},
		// Encoded slash rejects :param and *catchall, falling back to static section NotFound /s05.
		{"/s05/a%2Fb", "/s05", nil, true},
		// Unknown section with encoded slash falls back to param section NotFound /:section.
		{"/other/a%2Fb", "/:section", map[string]string{"section": "other"}, true},
	}

	for _, tc := range cases {
		u, err := parseURL(tc.url)
		if err != nil {
			t.Fatalf("parseURL(%q): %v", tc.url, err)
		}
		leaf, params := r.matchLeaf(u.decoded)
		if tc.notFound {
			if leaf != nil {
				t.Fatalf("%s matched leaf %s, want notFound", tc.url, patternString(leaf.pattern))
			}
			nf, nfParams := r.matchNotFound(u.decoded)
			if nf == nil {
				t.Fatalf("%s matched no NotFound, want %s", tc.url, tc.wantPat)
			}
			if got := patternString(nf.pattern); got != tc.wantPat {
				t.Errorf("%s NotFound = %s, want %s", tc.url, got, tc.wantPat)
			}
			if fmt.Sprint(nfParams) != fmt.Sprint(tc.wantP) {
				t.Errorf("%s NotFound params = %v, want %v", tc.url, nfParams, tc.wantP)
			}
			continue
		}
		if leaf == nil {
			t.Fatalf("%s matched no leaf, want %s", tc.url, tc.wantPat)
		}
		if got := patternString(leaf.pattern); got != tc.wantPat {
			t.Errorf("%s leaf = %s, want %s", tc.url, got, tc.wantPat)
		}
		if tc.wantP == nil && params != nil {
			t.Errorf("%s expected nil params for static route, got %v", tc.url, params)
		}
		if fmt.Sprint(params) != fmt.Sprint(tc.wantP) {
			t.Errorf("%s params = %v, want %v", tc.url, params, tc.wantP)
		}
	}
}

func TestTrieNotFoundDeepestLayoutTieBreak(t *testing.T) {
	t.Parallel()
	// Two NotFounds on identical URL section /app with different layout depths:
	// deepest len(layouts) must win regardless of registration order.
	for _, deeperFirst := range []bool{false, true} {
		var routes []Route
		shallow := Layout("/app", passLayout, NotFound(text("shallow")))
		deep := Layout("/app", passLayout,
			Layout("", passLayout,
				Layout("", passLayout, NotFound(text("deep"))),
			),
		)
		if deeperFirst {
			routes = []Route{deep, shallow}
		} else {
			routes = []Route{shallow, deep}
		}
		r := New(routes...)
		u, _ := parseURL("/app/missing")
		nf, _ := r.matchNotFound(u.decoded)
		if nf == nil || len(nf.layouts) != 3 {
			t.Fatalf("deeperFirst=%v: got nf=%v layouts=%d, want 3", deeperFirst, nf, func() int {
				if nf == nil {
					return -1
				}
				return len(nf.layouts)
			}())
		}
	}

	// Verify equal-specificity static-vs-param NotFound ordering matches moreSpecific.
	pStatic, _ := parsePattern("/a")
	pParam, _ := parsePattern("/:x/b/c")
	if !moreSpecific(pStatic, pParam) {
		t.Fatal("sanity: /a must be more specific than /:x/b/c")
	}
	r := New(
		Group("/:x/b/c", NotFound(text("param-deep"))),
		Group("/a", NotFound(text("static-shallow"))),
	)
	u, _ := parseURL("/a/b/c/missing")
	nf, params := r.matchNotFound(u.decoded)
	if nf == nil || patternString(nf.pattern) != "/a" || params != nil {
		t.Fatalf("got nf=%v params=%v, want /a with nil params", nf, params)
	}
}

func TestActiveCachedCanonicalPathZeroAllocs(t *testing.T) {
	r := benchRouter(10)
	r.History(Memory("/section9/items/42/edit"))
	p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	exactHit := r.ActiveExact("/section9/items/42/edit")
	exactMiss := r.ActiveExact("/section9/items/42")
	prefixHit := r.ActivePrefix("/section9/items")
	prefixMiss := r.ActivePrefix("/section9/item")
	prefixRoot := r.ActivePrefix("/")

	if !reactive.Get(exactHit) || reactive.Get(exactMiss) || !reactive.Get(prefixHit) || reactive.Get(prefixMiss) || !reactive.Get(prefixRoot) {
		t.Fatal("unexpected ActiveExact/ActivePrefix result")
	}

	for name, src := range map[string]ggui.Source[bool]{
		"ActiveExact/hit":   exactHit,
		"ActiveExact/miss":  exactMiss,
		"ActivePrefix/hit":  prefixHit,
		"ActivePrefix/miss": prefixMiss,
		"ActivePrefix/root": prefixRoot,
	} {
		if allocs := testing.AllocsPerRun(100, func() { _ = reactive.Get(src) }); allocs != 0 {
			t.Errorf("%s allocated %.1f times per run, want 0", name, allocs)
		}
	}
}

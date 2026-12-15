package router

import (
	"errors"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// FuzzRouteAndClockJump exercises arbitrary URLs (including %2F, unicode,
// duplicate query parameters, :param redirect chains, and runtime cyclic
// redirects) interleaved with extreme Probe.Advance clock jumps and reduced
// motion toggles, verifying zero panics, deterministic ErrRedirectLoop
// convergence, clean query/param round-trips, and bounded animation callbacks.
func FuzzRouteAndClockJump(f *testing.F) {
	f.Add("/projects/42", "tab=2&tab=3&sort=asc", "top", []byte{0, 1, 2, 3, 4, 5, 6})
	f.Add("/old/hello%20world", "a=1&a=2&empty=", "sec%201", []byte{1, 3, 5, 2, 4, 0})
	f.Add("/v1/caf%C3%A9/%ED%95%9C%EA%B8%80", "k=%E2%9C%93&k=2", "", []byte{2, 4, 6, 1, 3})
	f.Add("/users/a%2Fb", "q=slash%2Ftest", "", []byte{0, 2, 4, 5})
	f.Add("/p/x/x", "loop=1&loop=2", "frag", []byte{3, 1, 2, 0})
	f.Add("/q/x/x", "", "", []byte{4, 5, 6})
	f.Add("/p/x/y", "k=v&k=w", "", []byte{5, 2, 1, 3})
	f.Add("relative", "x=1", "", []byte{0, 1})
	f.Add("//evil.test/a//b/%zz", "a=1", "", []byte{2, 3})
	f.Add("/projects/1/unknown-subtab", "dup=1&dup=2", "", []byte{1, 4, 2, 5})

	f.Fuzz(func(t *testing.T, rawPath, rawQuery, rawFrag string, ops []byte) {
		var tl *ggui.TimelineValue
		tlCallbacks := 0
		var lastParamID, lastParamOrg, lastQueryDup string

		reduced := len(ops) > 0 && ops[0]&1 != 0

		r := New(
			Layout("", func(c *Context, outlet ggui.Widget) ggui.Widget {
				tl = ggui.Timeline(50 * time.Millisecond).Repeat(-1).OnDone(func() {
					tlCallbacks++
				})
				tl.Play()
				return widget.Column(widget.Text("app"), outlet)
			},
				Page("/", func(c *Context) ggui.Widget {
					lastQueryDup = reactive.Get(c.Query("dup"))
					return widget.Text("home")
				}),
				Redirect("/old/:id", "/projects/:id"),
				Redirect("/v1/:org/:id", "/v2/:id/org/:org"),
				Redirect("/v2/:id/org/:org", "/orgs/:org/members/:id"),
				// Conditional cycle: /p/x/x and /q/x/x cycle forever unless caught by ErrRedirectLoop.
				Redirect("/p/:a/:b", "/q/:b/:a"),
				Redirect("/q/x/:z", "/p/x/:z"),
				Page("/q/:u/:v", func(c *Context) ggui.Widget {
					lastParamOrg = c.Param("u")
					lastParamID = c.Param("v")
					return widget.Text(lastParamOrg + ":" + lastParamID)
				}),
				Layout("/projects/:id", func(c *Context, outlet ggui.Widget) ggui.Widget {
					lastParamID = c.Param("id")
					return widget.Column(widget.Text("proj:"+lastParamID), outlet)
				},
					Page("/", func(c *Context) ggui.Widget {
						lastParamID = c.Param("id")
						lastQueryDup = reactive.Get(c.Query("dup"))
						return widget.Text("overview:" + lastParamID)
					}),
				).NotFound(func(c *Context) ggui.Widget {
					lastParamID = c.Param("id")
					return widget.Text("proj-nf:" + lastParamID)
				}),
				Page("/orgs/:org/members/:id", func(c *Context) ggui.Widget {
					lastParamOrg = c.Param("org")
					lastParamID = c.Param("id")
					return widget.Text(lastParamOrg + "/" + lastParamID)
				}),
			).NotFound(func(c *Context) ggui.Widget {
				return widget.Text("app-nf")
			}),
		)

		p := ggui.NewProbe(r.View(), ggui.Sz(200, 120)).SetReducedMotion(reduced)
		defer p.Close()
		p.Frame()

		// Build candidate URL from fuzzed parts.
		candidate := rawPath
		if rawQuery != "" {
			candidate += "?" + rawQuery
		}
		if rawFrag != "" {
			candidate += "#" + rawFrag
		}

		// Invariant 1: parseURL round-trips cleanly whenever accepted.
		if parsed, err := parseURL(candidate); err == nil {
			loc := parsed.location()
			reparsed, err := parseURL(loc.String())
			if err != nil {
				t.Fatalf("parseURL(%q) wrote %q which failed re-parse: %v", candidate, loc.String(), err)
			}
			if !slices.Equal(reparsed.raw, parsed.raw) ||
				!slices.Equal(reparsed.decoded, parsed.decoded) ||
				reparsed.rawQuery != parsed.rawQuery ||
				reparsed.fragment != parsed.fragment {
				t.Fatalf("Location round-trip mismatch for %q: %+v vs %+v", candidate, parsed, reparsed)
			}
			// Duplicate query params must round-trip faithfully.
			if vals, qerr := url.ParseQuery(loc.RawQuery); qerr == nil {
				for k, want := range vals {
					got := loc.QueryAll(k)
					if !slices.Equal(got, want) {
						t.Fatalf("QueryAll(%q) = %v, want %v", k, got, want)
					}
					if !loc.HasQuery(k) {
						t.Fatalf("HasQuery(%q) = false for present key", k)
					}
				}
			}
		}

		// Invariant 2: Navigate on arbitrary URL never panics.
		_ = r.Navigate(candidate)
		p.Frame()

		// Invariant 3: ActiveExact implies ActivePrefix for any valid path.
		for _, checkPath := range []string{"/", "/projects", "/projects/42", "/orgs"} {
			if reactive.Get(r.ActiveExact(checkPath)) && !reactive.Get(r.ActivePrefix(checkPath)) {
				t.Fatalf("ActiveExact(%q) is true while ActivePrefix(%q) is false at %q", checkPath, checkPath, reactive.Get(r.Location()).Path)
			}
		}

		// Invariant 4: Deterministic ErrRedirectLoop convergence on cyclic redirects.
		beforeLoop := reactive.Get(r.Location()).String()
		if err := r.Navigate("/p/x/x"); !errors.Is(err, ErrRedirectLoop) {
			t.Fatalf("Navigate(\"/p/x/x\") = %v, want ErrRedirectLoop", err)
		}
		if err := r.Navigate("/q/x/x?dup=1&dup=2"); !errors.Is(err, ErrRedirectLoop) {
			t.Fatalf("Navigate(\"/q/x/x?dup=1&dup=2\") = %v, want ErrRedirectLoop", err)
		}
		if got := reactive.Get(r.Location()).String(); got != beforeLoop {
			t.Fatalf("location changed after ErrRedirectLoop: %q -> %q", beforeLoop, got)
		}

		// Invariant 5: Clean :param redirect & duplicate query round-trip for sanitized non-slash segments.
		safeSeg := strings.Map(func(ch rune) rune {
			if ch == '/' || ch == 0 || ch == '\r' || ch == '\n' {
				return -1
			}
			return ch
		}, rawPath)
		if len(safeSeg) > 24 {
			safeSeg = safeSeg[:24]
		}
		if safeSeg != "" && !strings.Contains(safeSeg, "/") {
			esc := url.PathEscape(safeSeg)
			redirURL := "/old/" + esc + "?dup=first&dup=second"
			if err := r.Navigate(redirURL); err == nil {
				p.Frame()
				loc := reactive.Get(r.Location())
				if lastParamID != safeSeg {
					t.Fatalf("param redirect round-trip: got id=%q, want %q (url=%q)", lastParamID, safeSeg, loc.String())
				}
				if !slices.Equal(loc.QueryAll("dup"), []string{"first", "second"}) {
					t.Fatalf("redirect query preservation failed: QueryAll(dup)=%v (url=%q)", loc.QueryAll("dup"), loc.String())
				}
				if lastQueryDup != "first" {
					t.Fatalf("Context.Query(dup) = %q, want first", lastQueryDup)
				}
			}
		}

		// Invariant 6: Interleaved navigations, Back/Forward, and extreme clock jumps.
		steps := ops
		if len(steps) > 16 {
			steps = steps[:16]
		}
		for _, op := range steps {
			switch op % 8 {
			case 0:
				p.Advance(0)
			case 1:
				p.Advance(16 * time.Millisecond)
			case 2:
				p.Advance(24 * time.Hour)
			case 3:
				p.Advance(-5 * time.Second)
			case 4:
				p.Advance(time.Nanosecond)
			case 5:
				_ = r.Navigate("/v1/acme/7?dup=a&dup=b")
				p.Frame()
			case 6:
				r.Back()
				p.Frame()
			case 7:
				r.Forward()
				p.Frame()
			}
			if tl != nil {
				v := reactive.Peek(tl)
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("non-finite Timeline value after clock jump: %v", v)
				}
			}
		}

		// Infinite-repeat Timeline under huge clock jumps must remain O(1) bounded.
		if tlCallbacks > len(steps)*2+4 {
			t.Fatalf("callback storm under clock jumps: callbacks=%d for %d steps", tlCallbacks, len(steps))
		}
	})
}

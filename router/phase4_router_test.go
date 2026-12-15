package router_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/router"
	"github.com/ironpark/ggui/widget"
)

func textPage(s string) router.PageFunc {
	return func(*router.Context) ggui.Widget { return widget.Text(s) }
}

func envProbeWidget(dst **router.Router, found *bool) ggui.Widget {
	return ggui.FromFuncs(
		func(_ ggui.Constraints, env ggui.Env) ggui.Size {
			*dst, *found = router.Of(env)
			return ggui.Sz(10, 10)
		},
		func(*ggui.Canvas, ggui.Rect) {},
	)
}

func TestPhase4EnvProvideAndAutomaticViewProvision(t *testing.T) {
	t.Parallel()

	// Empty Env has no Router.
	if got, ok := router.Of(ggui.Env{}); ok || got != nil {
		t.Fatalf("Of(empty) = (%v, %v), want (nil, false)", got, ok)
	}

	// Explicit Provide(nil, ...) yields (nil, false).
	var nilGot *router.Router
	var nilOk bool
	pNil := ggui.NewProbe(router.Provide(nil, envProbeWidget(&nilGot, &nilOk)), ggui.Sz(100, 100))
	pNil.Frame()
	pNil.Close()
	if nilOk || nilGot != nil {
		t.Fatalf("Provide(nil) yielded (%v, %v), want (nil, false)", nilGot, nilOk)
	}

	// Explicit router.Provide(r, child) exposes r to descendants via router.Of(env).
	rExplicit := router.New(router.Page("/", textPage("home")))
	var explicitGot *router.Router
	var explicitOk bool
	pExp := ggui.NewProbe(router.Provide(rExplicit, envProbeWidget(&explicitGot, &explicitOk)), ggui.Sz(100, 100))
	pExp.Frame()
	pExp.Close()
	if !explicitOk || explicitGot != rExplicit {
		t.Fatalf("explicit Provide yielded (%v, %v), want (%p, true)", explicitGot, explicitOk, rExplicit)
	}

	// r.View() automatically provides r in Env for all layouts, pages, and descendants.
	var layoutGot, pageGot, notFoundGot *router.Router
	var layoutOk, pageOk, notFoundOk bool
	var r *router.Router
	r = router.New(
		router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
			return widget.Column(envProbeWidget(&layoutGot, &layoutOk), outlet)
		},
			router.Page("/", func(c *router.Context) ggui.Widget {
				return envProbeWidget(&pageGot, &pageOk)
			}),
			router.Page("/next", textPage("next")),
		).NotFound(func(c *router.Context) ggui.Widget {
			return envProbeWidget(&notFoundGot, &notFoundOk)
		}),
	)

	p := ggui.NewProbe(r.View(), ggui.Sz(200, 200))
	defer p.Close()
	p.Frame()

	if !layoutOk || layoutGot != r {
		t.Fatalf("layout Of(env) = (%v, %v), want (%p, true)", layoutGot, layoutOk, r)
	}
	if !pageOk || pageGot != r {
		t.Fatalf("page Of(env) = (%v, %v), want (%p, true)", pageGot, pageOk, r)
	}

	// Navigate using the Router discovered through Env.
	if err := pageGot.Navigate("/missing"); err != nil {
		t.Fatalf("Navigate via Env router: %v", err)
	}
	p.Frame()
	if !notFoundOk || notFoundGot != r {
		t.Fatalf("not-found Of(env) = (%v, %v), want (%p, true)", notFoundGot, notFoundOk, r)
	}
}

func TestPhase4ActiveExactAndActivePrefix(t *testing.T) {
	t.Parallel()

	r := router.New(
		router.Page("/", textPage("home")),
		router.Page("/projects", textPage("projects")),
		router.Page("/projects/:id", textPage("project")),
		router.Page("/projects/:id/tasks", textPage("tasks")),
		router.Page("/projects2", textPage("projects2")),
	)
	p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	// Compile-time ggui.Source[bool] verification.
	var exactRoot ggui.Source[bool] = r.ActiveExact("/")
	var prefixRoot ggui.Source[bool] = r.ActivePrefix("/")
	var exactProjects ggui.Source[bool] = r.ActiveExact("/projects")
	var prefixProjects ggui.Source[bool] = r.ActivePrefix("/projects")
	var exactProj1 ggui.Source[bool] = r.ActiveExact("/projects/1")

	// Reactive derived reading ActiveExact via Read.Get.
	derivedHome := ggui.Derived(func(rd ggui.Read) bool {
		return rd.Get(exactRoot)
	})

	check := func(loc string, wantExactRoot, wantPrefixRoot, wantExactProj, wantPrefixProj, wantExactProj1 bool) {
		t.Helper()
		if err := r.Navigate(loc); err != nil {
			t.Fatalf("Navigate(%q): %v", loc, err)
		}
		p.Frame()
		if got := reactive.Get(exactRoot); got != wantExactRoot {
			t.Errorf("at %q: ActiveExact(\"/\") = %v, want %v", loc, got, wantExactRoot)
		}
		if got := reactive.Get(derivedHome); got != wantExactRoot {
			t.Errorf("at %q: Derived(ActiveExact(\"/\")) = %v, want %v", loc, got, wantExactRoot)
		}
		if got := reactive.Get(prefixRoot); got != wantPrefixRoot {
			t.Errorf("at %q: ActivePrefix(\"/\") = %v, want %v", loc, got, wantPrefixRoot)
		}
		if got := reactive.Get(exactProjects); got != wantExactProj {
			t.Errorf("at %q: ActiveExact(\"/projects\") = %v, want %v", loc, got, wantExactProj)
		}
		if got := reactive.Get(prefixProjects); got != wantPrefixProj {
			t.Errorf("at %q: ActivePrefix(\"/projects\") = %v, want %v", loc, got, wantPrefixProj)
		}
		if got := reactive.Get(exactProj1); got != wantExactProj1 {
			t.Errorf("at %q: ActiveExact(\"/projects/1\") = %v, want %v", loc, got, wantExactProj1)
		}
	}

	check("/", true, true, false, false, false)
	check("/?tab=overview", true, true, false, false, false)
	check("/projects", false, true, true, true, false)
	check("/projects/1", false, true, false, true, true)
	check("/projects/1?tab=2#top", false, true, false, true, true)
	check("/projects/1/tasks", false, true, false, true, false)
	check("/projects2", false, true, false, false, false)
}

func TestPhase4LocationSourceAndQuerySource(t *testing.T) {
	t.Parallel()

	var ctx *router.Context
	var tabRuns int
	var lastTab string
	var lastLoc string

	r := router.New(
		router.Page("/search", func(c *router.Context) ggui.Widget {
			ctx = c
			var tabSrc ggui.Source[string] = c.Query("tab")
			var locSrc ggui.Source[router.Location] = c.Location()
			tabText := ggui.Derived(func(rd ggui.Read) string {
				tabRuns++
				lastTab = rd.Get(tabSrc)
				return "tab=" + lastTab
			})
			locText := ggui.Derived(func(rd ggui.Read) string {
				lastLoc = rd.Get(locSrc).String()
				return lastLoc
			})
			return widget.Column(widget.TextOf(tabText), widget.TextOf(locText))
		}),
		router.Page("/other", textPage("other")),
	)
	var rLocSrc ggui.Source[router.Location] = r.Location()
	r.History(router.Memory("/search?tab=all&sort=asc"))

	p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	if ctx == nil {
		t.Fatal("search page did not mount")
	}
	if got := reactive.Get(rLocSrc).String(); got != "/search?tab=all&sort=asc" {
		t.Fatalf("Router.Location = %q", got)
	}
	if lastTab != "all" || tabRuns != 1 {
		t.Fatalf("initial tab=%q runs=%d, want all/1", lastTab, tabRuns)
	}

	// Changing unrelated query param "sort" must NOT rerun tabSrc's dependent.
	if err := r.Navigate("/search?tab=all&sort=desc"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if tabRuns != 1 || lastLoc != "/search?tab=all&sort=desc" {
		t.Fatalf("after sort change: tabRuns=%d lastLoc=%q, want 1 and /search?tab=all&sort=desc", tabRuns, lastLoc)
	}

	// Changing "tab" notifies tabSrc.
	if err := r.Navigate("/search?tab=open&sort=desc"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if tabRuns != 2 || lastTab != "open" {
		t.Fatalf("after tab change: tabRuns=%d lastTab=%q, want 2 and open", tabRuns, lastTab)
	}

	// Disposed Context.Query still works as a stateless Source.
	if err := r.Navigate("/other?tab=closed"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	var afterSrc ggui.Source[string] = ctx.Query("tab")
	if got := reactive.Get(afterSrc); got != "closed" {
		t.Fatalf("disposed Query = %q, want closed", got)
	}
}

func TestPhase4ParamRedirectQueryPreservationAndLoop(t *testing.T) {
	t.Parallel()

	var gotOrg, gotID, gotRest string
	r := router.New(
		router.Page("/", textPage("home")),
		router.Redirect("/old/:id", "/projects/:id"),
		router.Redirect("/legacy/:id", "/projects/:id?view=summary"),
		router.Redirect("/users/:org/:id", "/orgs/:org/members/:id"),
		router.Redirect("/v1/:org/:id", "/v2/:id/org/:org"),
		router.Redirect("/v2/:id/org/:org", "/orgs/:org/members/:id"),
		router.Redirect("/files/*rest", "/assets/*rest"),
		// Conditional runtime redirect cycle: valid when a != "x" or b != "x", cycles on /p/x/x!
		router.Redirect("/p/:a/:b", "/q/:b/:a"),
		router.Redirect("/q/x/:z", "/p/x/:z"),
		router.Page("/q/:u/:v", textPage("qv")),
		router.Page("/projects/:id", func(c *router.Context) ggui.Widget {
			gotID = c.Param("id")
			return widget.Text("project:" + gotID)
		}),
		router.Page("/orgs/:org/members/:id", func(c *router.Context) ggui.Widget {
			gotOrg = c.Param("org")
			gotID = c.Param("id")
			return widget.Text(gotOrg + "/" + gotID)
		}),
		router.Page("/assets/*rest", func(c *router.Context) ggui.Widget {
			gotRest = c.Param("rest")
			return widget.Text(gotRest)
		}),
	)

	p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()

	// 1. Single :param redirect with query preservation + duplicate query params + fragment.
	if err := r.Navigate("/old/42?tab=2&sort=asc&tag=a&tag=b#details"); err != nil {
		t.Fatalf("Navigate /old/42: %v", err)
	}
	p.Frame()
	loc := reactive.Get(r.Location())
	if loc.String() != "/projects/42?tab=2&sort=asc&tag=a&tag=b#details" {
		t.Fatalf("redirected URL = %q", loc.String())
	}
	if gotID != "42" || loc.Query("tab") != "2" || loc.Query("sort") != "asc" || !slices.Equal(loc.QueryAll("tag"), []string{"a", "b"}) {
		t.Fatalf("param/query mismatch: id=%q loc=%+v", gotID, loc)
	}

	// 2. Escaped/unicode parameter value round-trip.
	if err := r.Navigate("/old/caf%C3%A9%20bar?q=1"); err != nil {
		t.Fatalf("Navigate unicode redirect: %v", err)
	}
	p.Frame()
	if gotID != "café bar" || reactive.Get(r.Location()).RawQuery != "q=1" {
		t.Fatalf("unicode redirect: id=%q loc=%q", gotID, reactive.Get(r.Location()).String())
	}

	// 3. Explicit query on target overrides incoming query.
	if err := r.Navigate("/legacy/7?tab=2"); err != nil {
		t.Fatalf("Navigate /legacy/7: %v", err)
	}
	p.Frame()
	if got := reactive.Get(r.Location()).String(); got != "/projects/7?view=summary" {
		t.Fatalf("explicit target query: got %q, want /projects/7?view=summary", got)
	}

	// 4. Multi-param and multi-hop redirect chain preserving query.
	if err := r.Navigate("/v1/acme/99?role=admin"); err != nil {
		t.Fatalf("Navigate /v1/acme/99: %v", err)
	}
	p.Frame()
	if got := reactive.Get(r.Location()).String(); got != "/orgs/acme/members/99?role=admin" {
		t.Fatalf("multi-hop redirect: got %q", got)
	}
	if gotOrg != "acme" || gotID != "99" {
		t.Fatalf("multi-hop params: org=%q id=%q", gotOrg, gotID)
	}

	// 5. Catch-all redirect.
	if err := r.Navigate("/files/dir/my%20doc.txt?dl=1"); err != nil {
		t.Fatalf("Navigate /files/*rest: %v", err)
	}
	p.Frame()
	if got := reactive.Get(r.Location()).String(); got != "/assets/dir/my%20doc.txt?dl=1" || gotRest != "dir/my doc.txt" {
		t.Fatalf("catch-all redirect: loc=%q rest=%q", got, gotRest)
	}

	// 6. Non-cyclic case on /p/:a/:b succeeds, cyclic case /p/x/x returns ErrRedirectLoop!
	if err := r.Navigate("/p/x/y?ok=1"); err != nil {
		t.Fatalf("Navigate /p/x/y: %v", err)
	}
	p.Frame()
	if got := reactive.Get(r.Location()).String(); got != "/q/y/x?ok=1" {
		t.Fatalf("non-cyclic /p/x/y landed on %q, want /q/y/x?ok=1", got)
	}
	if err := r.Navigate("/p/x/x"); !errors.Is(err, router.ErrRedirectLoop) {
		t.Fatalf("cyclic /p/x/x err = %v, want ErrRedirectLoop", err)
	}
	if err := r.Navigate("/q/x/x"); !errors.Is(err, router.ErrRedirectLoop) {
		t.Fatalf("cyclic /q/x/x err = %v, want ErrRedirectLoop", err)
	}
	// Router state must remain intact after ErrRedirectLoop.
	if got := reactive.Get(r.Location()).String(); got != "/q/y/x?ok=1" {
		t.Fatalf("location mutated after ErrRedirectLoop: %q", got)
	}
}

func TestPhase4ImmutableRouteTableReuseConcurrent(t *testing.T) {
	t.Parallel()

	homeRoute := router.Page("/", textPage("home"))
	userRoute := router.Page("/users/:id", func(c *router.Context) ggui.Widget {
		return widget.Text("user:" + c.Param("id"))
	})
	baseLayout := router.Layout("/projects/:id", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
		return widget.Column(widget.Text("proj:"+c.Param("id")), outlet)
	},
		router.Page("/", textPage("overview")),
	)
	layoutWithNF := baseLayout.NotFound(textPage("proj-nf"))

	// Value method NotFound must not mutate baseLayout.
	if baseLayout.ID() == layoutWithNF.ID() {
		t.Fatal("Route.NotFound did not return a distinct immutable copy")
	}

	shared := []router.Route{
		homeRoute,
		userRoute,
		layoutWithNF,
		router.Redirect("/u/:id", "/users/:id"),
	}

	// Immutable value types Target and RouteID.
	userTarget := userRoute.Target()
	if userTarget.IsZero() || userTarget.ID() != userRoute.ID() {
		t.Fatalf("unexpected Target/RouteID: target=%+v id=%d", userTarget, userRoute.ID())
	}

	// Compile the same shared []Route concurrently across many goroutines under -race.
	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			r := router.New(shared...)
			got, err := r.URL(userTarget, router.Params{"id": fmt.Sprint(id)})
			if err != nil {
				errs <- err
				return
			}
			want := fmt.Sprintf("/users/%d", id)
			if got != want {
				errs <- fmt.Errorf("got %q, want %q", got, want)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	// The exact same Route can even be mounted under different prefixes in two routers!
	rV1 := router.New(router.Group("/v1", userRoute))
	rV2 := router.New(router.Group("/v2", userRoute))
	u1, err := rV1.URL(userTarget, router.Params{"id": "7"})
	if err != nil || u1 != "/v1/users/7" {
		t.Fatalf("rV1.URL = %q, %v", u1, err)
	}
	u2, err := rV2.URL(userTarget, router.Params{"id": "7"})
	if err != nil || u2 != "/v2/users/7" {
		t.Fatalf("rV2.URL = %q, %v", u2, err)
	}

	// Mount two independent routers from the same shared []Route slice.
	rA := router.New(shared...)
	rB := router.New(shared...)
	pA := ggui.NewProbe(rA.View(), ggui.Sz(200, 100))
	pB := ggui.NewProbe(rB.View(), ggui.Sz(200, 100))
	defer pA.Close()
	defer pB.Close()
	pA.Frame()
	pB.Frame()

	if err := userTarget.Navigate(rA, router.Params{"id": "10"}); err != nil {
		t.Fatal(err)
	}
	pA.Frame()
	if reactive.Get(rA.Location()).Path != "/users/10" || reactive.Get(rB.Location()).Path != "/" {
		t.Fatalf("shared routes leaked state across routers: rA=%q rB=%q", reactive.Get(rA.Location()).Path, reactive.Get(rB.Location()).Path)
	}
	if !reactive.Get(userTarget.Active(rA)) || reactive.Get(userTarget.Active(rB)) {
		t.Fatal("Target.Active leaked across routers")
	}
}

func TestPhase4PerLayoutNodeNotFound(t *testing.T) {
	t.Parallel()

	var appMounts, projMounts, settingsMounts int

	r := router.New(
		router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
			appMounts++
			return widget.Column(widget.Text("app-chrome"), outlet)
		},
			router.Page("/", textPage("home")),
			router.Layout("/projects/:id", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
				projMounts++
				return widget.Column(widget.Text("project-chrome:"+c.Param("id")), outlet)
			},
				router.Page("/", textPage("project-overview")),
				router.Page("/tasks", textPage("project-tasks")),
				router.Layout("/settings", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
					settingsMounts++
					return widget.Column(widget.Text("settings-chrome"), outlet)
				},
					router.Page("/general", textPage("settings-general")),
				).NotFound(func(c *router.Context) ggui.Widget {
					return widget.TextOf(ggui.Map(c.Location(), func(l router.Location) string {
						return "settings-nf:" + c.Param("id") + ":" + l.Path
					}))
				}),
			).NotFound(func(c *router.Context) ggui.Widget {
				return widget.TextOf(ggui.Map(c.Location(), func(l router.Location) string {
					return "project-nf:" + c.Param("id") + ":" + l.Path
				}))
			}),
			router.Layout("/plain", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
				return widget.Column(widget.Text("plain-chrome"), outlet)
			},
				router.Page("/ok", textPage("plain-ok")),
			),
		).NotFound(func(c *router.Context) ggui.Widget {
			return widget.TextOf(ggui.Map(c.Location(), func(l router.Location) string {
				return "app-nf:" + l.Path
			}))
		}),
	)

	p := ggui.NewProbe(r.View(), ggui.Sz(400, 300))
	defer p.Close()
	p.Frame()

	// Navigate to a valid project route first.
	if err := r.Navigate("/projects/1"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if appMounts != 1 || projMounts != 1 {
		t.Fatalf("mounts = app:%d proj:%d", appMounts, projMounts)
	}

	// Unknown subtab under /projects/1 invokes projectLayout's NotFound inside projectLayout's outlet!
	if err := r.Navigate("/projects/1/unknown-subtab"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if appMounts != 1 || projMounts != 1 {
		t.Fatalf("project layout remounted on per-layout NotFound: app:%d proj:%d", appMounts, projMounts)
	}
	if _, ok := p.FindText("project-chrome:1"); !ok {
		t.Fatal("project layout chrome not rendered around project NotFound")
	}
	if _, ok := p.FindText("project-nf:1:/projects/1/unknown-subtab"); !ok {
		t.Fatal("project NotFound handler did not render inside project layout outlet")
	}

	// Deeper nested layout NotFound (/projects/1/settings/missing) takes precedence over /projects/:id NotFound.
	if err := r.Navigate("/projects/1/settings/missing"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if settingsMounts != 1 {
		t.Fatalf("settingsMounts = %d, want 1", settingsMounts)
	}
	if _, ok := p.FindText("settings-chrome"); !ok {
		t.Fatal("settings layout chrome missing around settings NotFound")
	}
	if _, ok := p.FindText("settings-nf:1:/projects/1/settings/missing"); !ok {
		t.Fatal("settings NotFound did not render")
	}

	// Layout without its own NotFound (/plain/missing) falls back to enclosing appLayout's NotFound.
	if err := r.Navigate("/plain/missing"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if _, ok := p.FindText("app-chrome"); !ok {
		t.Fatal("app chrome missing on fallback NotFound")
	}
	if _, ok := p.FindText("app-nf:/plain/missing"); !ok {
		t.Fatal("app NotFound did not render on /plain/missing")
	}
}

func TestPhase4CrossPlatformHistoryConstructors(t *testing.T) {
	t.Parallel()

	histories := []struct {
		name string
		h    router.History
	}{
		{"Browser()", router.Browser()},
		{"Browser(\"/app\")", router.Browser("/app")},
		{"Hash()", router.Hash()},
		{"Auto()", router.Auto()},
	}

	for _, tc := range histories {
		t.Run(tc.name, func(t *testing.T) {
			if tc.h == nil {
				t.Fatalf("%s returned nil", tc.name)
			}
			r := router.New(
				router.Page("/", textPage("home")),
				router.Page("/about", textPage("about")),
			).History(tc.h)
			p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
			defer p.Close()
			p.Frame()

			if err := r.Navigate("/about"); err != nil {
				t.Fatalf("%s Navigate: %v", tc.name, err)
			}
			p.Frame()
			if reactive.Get(r.Location()).Path != "/about" || !reactive.Get(r.CanBack()) {
				t.Fatalf("%s after Navigate: path=%q canBack=%v", tc.name, reactive.Get(r.Location()).Path, reactive.Get(r.CanBack()))
			}
			r.Back()
			p.Frame()
			if reactive.Get(r.Location()).Path != "/" || !reactive.Get(r.CanForward()) {
				t.Fatalf("%s after Back: path=%q canForward=%v", tc.name, reactive.Get(r.Location()).Path, reactive.Get(r.CanForward()))
			}
		})
	}

	// Browser validates invalid basePath even on native builds.
	func() {
		defer func() {
			v := recover()
			if v == nil {
				t.Fatal("Browser(\"invalid\") did not panic")
			}
			if msg, _ := v.(string); !strings.Contains(msg, "must be a path") {
				t.Fatalf("unexpected panic: %v", v)
			}
		}()
		router.Browser("invalid")
	}()
}

func TestStage23RedirectCompileValidationRegressions(t *testing.T) {
	t.Parallel()

	// (a) Static-target :param Redirect must not panic at compile time.
	t.Run("static-target-param-redirect", func(t *testing.T) {
		r := router.New(
			router.Page("/", textPage("home")),
			router.Page("/app/settings", textPage("settings")),
			router.Page("/app/billing", textPage("billing")),
			router.Redirect("/old/:section", "/app/:section"),
		)
		p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		if err := r.Navigate("/old/settings?tab=security"); err != nil {
			t.Fatalf("Navigate /old/settings: %v", err)
		}
		p.Frame()
		if got := reactive.Get(r.Location()).String(); got != "/app/settings?tab=security" {
			t.Fatalf("landed on %q, want /app/settings?tab=security", got)
		}
		if _, ok := p.FindText("settings"); !ok {
			t.Fatal("settings page did not render")
		}

		if err := r.Navigate("/old/billing"); err != nil {
			t.Fatalf("Navigate /old/billing: %v", err)
		}
		p.Frame()
		if got := reactive.Get(r.Location()).String(); got != "/app/billing" {
			t.Fatalf("landed on %q, want /app/billing", got)
		}

		// Non-matching static target falls through to NotFound cleanly.
		if err := r.Navigate("/old/unknown"); err != nil {
			t.Fatalf("Navigate /old/unknown: %v", err)
		}
		p.Frame()
		if got := reactive.Get(r.Location()).Path; got != "/app/unknown" {
			t.Fatalf("landed on %q, want /app/unknown", got)
		}
		if !reactive.Get(r.Current()).IsZero() {
			t.Fatal("expected NotFound (zero Target) for /old/unknown")
		}
	})

	// (b) Terminating dynamic Redirect chain must not falsely panic as a cycle.
	t.Run("terminating-dynamic-redirect-chain", func(t *testing.T) {
		r := router.New(
			router.Page("/", textPage("home")),
			router.Redirect("/a/:x/:y", "/a/:y/end"),
			router.Page("/a/end/end", textPage("reached-end")),
		)
		p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		if err := r.Navigate("/a/1/2?k=v"); err != nil {
			t.Fatalf("Navigate /a/1/2: %v", err)
		}
		p.Frame()
		if got := reactive.Get(r.Location()).String(); got != "/a/end/end?k=v" {
			t.Fatalf("landed on %q, want /a/end/end?k=v", got)
		}
		if _, ok := p.FindText("reached-end"); !ok {
			t.Fatal("reached-end page did not render")
		}
	})

	// (c) Wildcard Redirect("/legacy/*rest", "/*rest") must not panic at compile time.
	t.Run("wildcard-root-redirect", func(t *testing.T) {
		r := router.New(
			router.Page("/", textPage("home")),
			router.Page("/docs/guide", textPage("guide")),
			router.Page("/about", textPage("about")),
			router.Redirect("/legacy/*rest", "/*rest"),
		)
		p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()

		if err := r.Navigate("/legacy/docs/guide?v=2"); err != nil {
			t.Fatalf("Navigate /legacy/docs/guide: %v", err)
		}
		p.Frame()
		if got := reactive.Get(r.Location()).String(); got != "/docs/guide?v=2" {
			t.Fatalf("landed on %q, want /docs/guide?v=2", got)
		}
		if _, ok := p.FindText("guide"); !ok {
			t.Fatal("guide page did not render")
		}

		// Multi-hop wildcard stripping: /legacy/legacy/about -> /legacy/about -> /about.
		if err := r.Navigate("/legacy/legacy/about"); err != nil {
			t.Fatalf("Navigate /legacy/legacy/about: %v", err)
		}
		p.Frame()
		if got := reactive.Get(r.Location()).Path; got != "/about" {
			t.Fatalf("landed on %q, want /about", got)
		}
	})

	// (d) Wildcard-to-param mismatch, missing params, and static cycles panic at compile time;
	// dynamic cycles are caught at runtime via ErrRedirectLoop.
	t.Run("compile-rejects-invalid-redirects-and-runtime-catches-dynamic-loops", func(t *testing.T) {
		expectPanic := func(name, want string, fn func()) {
			t.Helper()
			defer func() {
				v := recover()
				if v == nil {
					t.Fatalf("%s: did not panic; want %q", name, want)
				}
				if msg, _ := v.(string); !strings.Contains(msg, want) {
					t.Fatalf("%s: panic %v; want %q", name, v, want)
				}
			}()
			fn()
		}
		expectPanic("wildcard-to-param", "cannot substitute into parameter", func() {
			router.New(router.Redirect("/a/*rest", "/b/:rest"), router.Page("/b/:rest", textPage("b")))
		})
		expectPanic("missing-param", "unknown parameter", func() {
			router.New(router.Redirect("/a/:x", "/b/:y"), router.Page("/b/:y", textPage("b")))
		})
		expectPanic("missing-catchall", "unknown parameter", func() {
			router.New(router.Redirect("/a/:x", "/b/*y"), router.Page("/b/*y", textPage("b")))
		})
		expectPanic("static-self-redirect", "redirect loop", func() {
			router.New(router.Redirect("/a", "/a"))
		})
		expectPanic("static-two-step-cycle", "redirect loop", func() {
			router.New(router.Redirect("/a", "/b"), router.Redirect("/b", "/a"))
		})

		// Dynamic self-redirect compiles and returns ErrRedirectLoop at runtime.
		r := router.New(
			router.Page("/", textPage("home")),
			router.Redirect("/loop/:x", "/loop/:x"),
		)
		p := ggui.NewProbe(r.View(), ggui.Sz(200, 100))
		defer p.Close()
		p.Frame()
		if err := r.Navigate("/loop/42"); !errors.Is(err, router.ErrRedirectLoop) {
			t.Fatalf("dynamic loop Navigate err = %v, want ErrRedirectLoop", err)
		}
	})
}

func TestStage23PathlessNestedLayoutNotFound(t *testing.T) {
	t.Parallel()

	// Nested pathless layouts can each declare their own NotFound without colliding.
	r := router.New(
		router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
			return widget.Column(widget.Text("outer-chrome"), outlet)
		},
			router.Page("/", textPage("home")),
			router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
				return widget.Column(widget.Text("inner-chrome"), outlet)
			},
				router.Page("/x", textPage("x")),
			).NotFound(func(c *router.Context) ggui.Widget {
				return widget.TextOf(ggui.Map(c.Location(), func(l router.Location) string {
					return "inner-nf:" + l.Path
				}))
			}),
			router.Layout("/app", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
				return widget.Column(widget.Text("app-chrome"), outlet)
			},
				router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget {
					return widget.Column(widget.Text("app-inner-chrome"), outlet)
				},
					router.Page("/ok", textPage("app-ok")),
				).NotFound(func(c *router.Context) ggui.Widget {
					return widget.TextOf(ggui.Map(c.Location(), func(l router.Location) string {
						return "app-inner-nf:" + l.Path
					}))
				}),
			).NotFound(textPage("app-outer-nf")),
		).NotFound(textPage("outer-nf")),
	)

	p := ggui.NewProbe(r.View(), ggui.Sz(300, 200))
	defer p.Close()
	p.Frame()

	// Root-level unknown URL resolves to deeper nested pathless layout's NotFound.
	if err := r.Navigate("/missing"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if _, ok := p.FindText("outer-chrome"); !ok {
		t.Fatal("outer-chrome missing")
	}
	if _, ok := p.FindText("inner-chrome"); !ok {
		t.Fatal("inner-chrome missing")
	}
	if _, ok := p.FindText("inner-nf:/missing"); !ok {
		t.Fatal("inner-nf did not render")
	}

	// /app/missing resolves to /app's nested pathless layout's NotFound.
	if err := r.Navigate("/app/missing"); err != nil {
		t.Fatal(err)
	}
	p.Frame()
	if _, ok := p.FindText("app-chrome"); !ok {
		t.Fatal("app-chrome missing")
	}
	if _, ok := p.FindText("app-inner-chrome"); !ok {
		t.Fatal("app-inner-chrome missing")
	}
	if _, ok := p.FindText("app-inner-nf:/app/missing"); !ok {
		t.Fatal("app-inner-nf did not render")
	}

	// Sibling pathless layouts can also each declare their own NotFound without colliding.
	_ = router.New(
		router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget { return outlet },
			router.Page("/a", textPage("a")),
		).NotFound(textPage("nf-a")),
		router.Layout("", func(c *router.Context, outlet ggui.Widget) ggui.Widget { return outlet },
			router.Page("/b", textPage("b")),
		).NotFound(textPage("nf-b")),
	)
}

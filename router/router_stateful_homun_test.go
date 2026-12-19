package router

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

var errGuardCanceled = errors.New("router test: navigation canceled by guard")

// guardHistory wraps MemoryHistory to simulate sync cancel guards and async
// (deferred) traversal events completed via flushPending.
type guardHistory struct {
	*MemoryHistory
	cancelNext bool
	asyncGo    bool
	pending    []Entry
	nextTarget int // index we intend to deliver when asyncGo is true
	hasPending bool
	sub        func(Entry)
}

func newGuardHistory(initial string) *guardHistory {
	return &guardHistory{MemoryHistory: Memory(initial)}
}

func (g *guardHistory) Push(u string) (Entry, error) {
	if g.cancelNext {
		g.cancelNext = false
		return Entry{}, errGuardCanceled
	}
	g.pending = nil
	g.hasPending = false
	return g.MemoryHistory.Push(u)
}

func (g *guardHistory) Replace(u string) (Entry, error) {
	if g.cancelNext {
		g.cancelNext = false
		return Entry{}, errGuardCanceled
	}
	g.pending = nil
	g.hasPending = false
	return g.MemoryHistory.Replace(u)
}

func (g *guardHistory) Go(delta int) {
	if !g.asyncGo {
		g.MemoryHistory.Go(delta)
		return
	}
	base := g.index
	if g.hasPending {
		base = g.nextTarget
	}
	next := base + delta
	if delta == 0 || next < 0 || next >= len(g.entries) {
		return
	}
	g.nextTarget = next
	g.hasPending = true
	g.pending = append(g.pending, g.entries[next])
}

func (g *guardHistory) flushAsyncGo() (Entry, bool) {
	if !g.hasPending || len(g.pending) == 0 {
		return Entry{}, false
	}
	e := g.pending[0]
	g.pending = g.pending[1:]
	// Look up the entry in current history; if stale/truncated, ignore it.
	idx := -1
	for i, cur := range g.entries {
		if cur.ID == e.ID {
			idx = i
			break
		}
	}
	if len(g.pending) == 0 {
		g.hasPending = false
	}
	if idx < 0 {
		return Entry{}, false
	}
	g.index = idx
	if g.sub != nil {
		g.sub(g.entries[idx])
	}
	return g.entries[idx], true
}

func (g *guardHistory) Subscribe(fn func(Entry)) (stop func()) {
	g.sub = fn
	origStop := g.MemoryHistory.Subscribe(fn)
	return func() {
		g.sub = nil
		origStop()
	}
}

type routerHomunSUT struct {
	p          *ggui.Probe
	r          *Router
	h          *guardHistory
	timeline   *ggui.TimelineValue
	callbacks  int
	homeTarget Target
	itemTarget Target
	fileTarget Target
	lastParam  string
	staleCtx   *Context
	reenterErr error
	reenterCnt int
}

func newRouterHomunSUT() *routerHomunSUT {
	s := &routerHomunSUT{h: newGuardHistory("/")}
	shell := func(_ *Context, out ggui.Widget) ggui.Widget {
		return widget.Column(widget.Text("shell"), out)
	}
	home := Page("/", func(c *Context) ggui.Widget {
		s.lastParam = ""
		return widget.Text("home")
	})
	item := Page("/items/:id", func(c *Context) ggui.Widget {
		id := c.Param("id")
		s.lastParam = id
		s.staleCtx = c
		return widget.Text("item:" + id)
	})
	files := Page("/assets/*rest", func(c *Context) ggui.Widget {
		rest := c.Param("rest")
		s.lastParam = rest
		return widget.Text("asset:" + rest)
	})
	// Re-entrant Replace guard page: replaces itself with /items/:id on mount.
	guardReplace := Page("/guard-replace/:id", func(c *Context) ggui.Widget {
		id := c.Param("id")
		s.reenterErr = c.Replace("/items/" + url.PathEscape(id))
		return widget.Text("guard-replace")
	})
	// Re-entrant Push guard page: pushes /items/:id on mount.
	guardPush := Page("/guard-push/:id", func(c *Context) ggui.Widget {
		id := c.Param("id")
		s.reenterErr = c.Navigate("/items/" + url.PathEscape(id))
		return widget.Text("guard-push")
	})
	// Re-entrant loop page: bounces between /bounce/a and /bounce/b until ErrRedirectLoop.
	bounceA := Page("/bounce/a", func(c *Context) ggui.Widget {
		s.reenterCnt++
		s.reenterErr = c.Navigate("/bounce/b")
		return widget.Text("bounce-a")
	})
	bounceB := Page("/bounce/b", func(c *Context) ggui.Widget {
		s.reenterCnt++
		s.reenterErr = c.Navigate("/bounce/a")
		return widget.Text("bounce-b")
	})
	s.homeTarget = home.Target()
	s.itemTarget = item.Target()
	s.fileTarget = files.Target()

	s.r = New(Layout("", func(c *Context, out ggui.Widget) ggui.Widget {
		s.timeline = ggui.Timeline(50 * time.Millisecond).Repeat(-1).OnDone(func() { s.callbacks++ })
		s.timeline.Play()
		return out
	},
		home,
		item,
		files,
		guardReplace,
		guardPush,
		bounceA,
		bounceB,
		Redirect("/legacy/:id", "/items/:id"),
		Redirect("/files/*rest", "/assets/*rest"),
		Redirect("/cyc-a/:x", "/cyc-b/:x"),
		Redirect("/cyc-b/:x", "/cyc-a/:x"),
		Layout("/nested", shell, Page("/:slug", func(c *Context) ggui.Widget {
			s.lastParam = c.Param("slug")
			return widget.Text("nested:" + c.Param("slug"))
		})).NotFound(func(*Context) ggui.Widget { return widget.Text("nested-missing") }),
	).NotFound(func(*Context) ggui.Widget { return widget.Text("missing") })).History(s.h)

	s.p = ggui.NewProbe(s.r.View(), ggui.Sz(320, 200))
	s.p.Advance(0)
	return s
}

type routerHomunEntry struct {
	url       string
	label     string
	param     string
	guardKind string // "", "guard_replace", "guard_push"
}

type routerHomunModel struct {
	entries    []routerHomunEntry
	index      int
	asyncGo    bool
	pendingIdx []int
	nextTarget int
	hasPending bool
}

var homunParamValues = []string{
	"42",
	"hello world",
	"a+b",
	"100%",
	"a%2Fb",
	"q?x=1&y=2#frag",
	"semi;colon:at@eq=1",
	"[bracket]",
	"..",
	"한글",
	"日本語",
	"🚀",
	"👩🏽‍💻",
	"e\u0301",
}

func genParamValue() homun.Gen[string] {
	return gen.OneOfSlice(homunParamValues)
}

func checkRouterHomunInvariant(s *routerHomunSUT, m routerHomunModel) error {
	want := m.entries[m.index]
	loc := reactive.Get(s.r.Location())
	if loc.String() != want.url {
		return homun.WithFailureID("router:loc_mismatch", fmt.Errorf("location %q != model %q", loc.String(), want.url))
	}
	if s.h.index != m.index || len(s.h.entries) != len(m.entries) {
		return homun.WithFailureID("router:history_mismatch", fmt.Errorf("history len=%d idx=%d != model len=%d idx=%d", len(s.h.entries), s.h.index, len(m.entries), m.index))
	}
	if reactive.Get(s.r.CanBack()) != (m.index > 0) || reactive.Get(s.r.CanForward()) != (m.index+1 < len(m.entries)) {
		return homun.WithFailureID("router:can_nav_mismatch", fmt.Errorf("CanBack/CanForward mismatch at %d/%d", m.index, len(m.entries)))
	}
	for i, e := range m.entries {
		if s.h.entries[i].URL != e.url {
			return homun.WithFailureID("router:entry_mismatch", fmt.Errorf("entry[%d]=%q != %q", i, s.h.entries[i].URL, e.url))
		}
	}
	if _, ok := s.p.Semantics().Find(ggui.RoleText, want.label); !ok {
		return homun.WithFailureID("router:label_missing", fmt.Errorf("missing label %q for %q in %s", want.label, want.url, s.p.Semantics()))
	}
	if want.param != "" && s.lastParam != want.param {
		return homun.WithFailureID("router:param_mismatch", fmt.Errorf("param %q != want %q at %q", s.lastParam, want.param, want.url))
	}
	if v := reactive.Peek(s.timeline); math.IsNaN(v) || math.IsInf(v, 0) || s.callbacks > 1 {
		return homun.WithFailureID("router:timeline_glitch", fmt.Errorf("timeline=%v callbacks=%d", v, s.callbacks))
	}
	// Reading Query on a potentially disposed Context must never panic.
	if s.staleCtx != nil {
		_ = reactive.Get(s.staleCtx.Query("tab"))
	}
	return nil
}

func applyLandingGuard(m *routerHomunModel) {
	cur := m.entries[m.index]
	switch cur.guardKind {
	case "guard_replace":
		m.entries[m.index] = routerHomunEntry{url: "/items/" + url.PathEscape(cur.param), label: "item:" + cur.param, param: cur.param}
		m.pendingIdx = nil
		m.hasPending = false
	case "guard_push":
		m.index++
		m.entries = append(m.entries[:m.index], routerHomunEntry{url: "/items/" + url.PathEscape(cur.param), label: "item:" + cur.param, param: cur.param})
		m.pendingIdx = nil
		m.hasPending = false
	}
}

func routerHomunConfig(tb testing.TB) stateful.Config[*routerHomunSUT, routerHomunModel] {
	type navArgs struct {
		replace bool
		kind    string
		param   string
		query   string
		cancel  bool
	}
	navGen := homun.Custom(func(src *homun.Source) navArgs {
		return navArgs{
			replace: src.Draw(gen.Bool()),
			kind:    src.Draw(gen.OneOf("home", "item", "legacy", "files", "nested", "missing", "guard_replace", "guard_push")),
			param:   src.Draw(genParamValue()),
			query:   src.Draw(gen.OneOf("", "?tab=a&tab=b#sec")),
			cancel:  src.Draw(gen.Chance(1, 5)),
		}
	})

	navRule := stateful.StaticRuleErr("Navigate", 8, navGen,
		func(s *routerHomunSUT, a navArgs) (error, error) {
			s.callbacks = 0
			s.reenterErr = nil
			var rawURL string
			switch a.kind {
			case "home":
				rawURL = "/" + a.query
			case "item":
				u, err := s.itemTarget.URL(s.r, Params{"id": a.param})
				if err != nil {
					return nil, err
				}
				rawURL = u + a.query
			case "legacy":
				rawURL = "/legacy/" + url.PathEscape(a.param) + a.query
			case "files":
				u, err := s.fileTarget.URL(s.r, Params{"rest": "dir/" + a.param})
				if err != nil {
					return nil, err
				}
				rawURL = u + a.query
			case "nested":
				rawURL = "/nested/" + url.PathEscape(a.param) + a.query
			case "missing":
				rawURL = "/nope/" + url.PathEscape(a.param) + a.query
			case "guard_replace":
				rawURL = "/guard-replace/" + url.PathEscape(a.param) + a.query
			case "guard_push":
				rawURL = "/guard-push/" + url.PathEscape(a.param) + a.query
			}
			s.h.cancelNext = a.cancel
			defer func() { s.h.cancelNext = false }()
			var err error
			if a.replace {
				err = s.r.Replace(rawURL)
			} else {
				err = s.r.Navigate(rawURL)
			}
			s.p.Advance(0)
			return err, nil
		},
		func(m *routerHomunModel, a navArgs, navErr, buildErr error) error {
			if buildErr != nil {
				return homun.WithFailureID("router:build_url_err", buildErr)
			}
			var want routerHomunEntry
			switch a.kind {
			case "home":
				want = routerHomunEntry{url: "/" + a.query, label: "home"}
			case "item", "legacy":
				want = routerHomunEntry{url: "/items/" + url.PathEscape(a.param) + a.query, label: "item:" + a.param, param: a.param}
			case "files":
				want = routerHomunEntry{url: "/assets/dir/" + url.PathEscape(a.param) + a.query, label: "asset:dir/" + a.param, param: "dir/" + a.param}
			case "nested":
				want = routerHomunEntry{url: "/nested/" + url.PathEscape(a.param) + a.query, label: "nested:" + a.param, param: a.param}
			case "missing":
				want = routerHomunEntry{url: "/nope/" + url.PathEscape(a.param) + a.query, label: "missing"}
			case "guard_replace":
				want = routerHomunEntry{url: "/guard-replace/" + url.PathEscape(a.param) + a.query, label: "guard-replace", param: a.param, guardKind: "guard_replace"}
			case "guard_push":
				want = routerHomunEntry{url: "/guard-push/" + url.PathEscape(a.param) + a.query, label: "guard-push", param: a.param, guardKind: "guard_push"}
			}
			cur := m.entries[m.index]
			if want.url == cur.url {
				if navErr != nil {
					return homun.WithFailureID("router:noop_err", navErr)
				}
				return nil
			}
			if a.cancel {
				if !errors.Is(navErr, errGuardCanceled) {
					return homun.WithFailureID("router:cancel_missed", fmt.Errorf("expected cancel error, got %v", navErr))
				}
				return nil
			}
			if navErr != nil {
				return homun.WithFailureID("router:nav_err", navErr)
			}
			m.pendingIdx = nil
			m.hasPending = false
			// Apply outer navigation.
			if a.replace {
				m.entries[m.index] = want
			} else {
				m.index++
				m.entries = append(m.entries[:m.index], want)
			}
			// Apply synchronous re-entrant guard navigation triggered in PageFunc during Advance(0).
			applyLandingGuard(m)
			return nil
		},
	)

	type historyResult struct {
		idx, length int
		flushed     bool
	}
	exactTraversalRule := stateful.StaticRule("History", 5, gen.OneOf("back", "forward", "toggle_async", "flush_async"),
		func(s *routerHomunSUT, op string) historyResult {
			s.callbacks = 0
			flushed := false
			switch op {
			case "back":
				s.r.Back()
			case "forward":
				s.r.Forward()
			case "toggle_async":
				s.h.asyncGo = !s.h.asyncGo
			case "flush_async":
				_, flushed = s.h.flushAsyncGo()
			}
			s.p.Advance(0)
			return historyResult{idx: s.h.index, length: len(s.h.entries), flushed: flushed}
		},
		func(m *routerHomunModel, op string, got historyResult) error {
			switch op {
			case "toggle_async":
				m.asyncGo = !m.asyncGo
				return nil
			case "back", "forward":
				delta := -1
				if op == "forward" {
					delta = 1
				}
				if !m.asyncGo {
					prev := m.index
					m.index = min(max(0, m.index+delta), len(m.entries)-1)
					if m.index != prev {
						applyLandingGuard(m)
					}
					return nil
				}
				base := m.index
				if m.hasPending {
					base = m.nextTarget
				}
				next := base + delta
				if next < 0 || next >= len(m.entries) {
					return nil
				}
				m.nextTarget = next
				m.hasPending = true
				m.pendingIdx = append(m.pendingIdx, next)
				return nil
			case "flush_async":
				if !m.hasPending || len(m.pendingIdx) == 0 {
					if got.flushed {
						return homun.WithFailureID("router:unexpected_async_flush", fmt.Errorf("flushed when model queue empty"))
					}
					return nil
				}
				wantIdx := m.pendingIdx[0]
				m.pendingIdx = m.pendingIdx[1:]
				if len(m.pendingIdx) == 0 {
					m.hasPending = false
				}
				if !got.flushed {
					return homun.WithFailureID("router:async_flush_missed", fmt.Errorf("want flushed idx=%d", wantIdx))
				}
				m.index = wantIdx
				applyLandingGuard(m)
				if got.idx != m.index {
					return homun.WithFailureID("router:async_idx_mismatch", fmt.Errorf("got idx=%d want idx=%d", got.idx, m.index))
				}
				return nil
			}
			return nil
		},
	)

	loopRule := stateful.NoArgRule("RedirectLoop", 1,
		func(s *routerHomunSUT) error {
			s.callbacks = 0
			err := s.r.Navigate("/cyc-a/x?k=1")
			s.p.Advance(0)
			return err
		},
		func(_ *routerHomunModel, err error) error {
			if !errors.Is(err, ErrRedirectLoop) {
				return homun.WithFailureID("router:loop_not_detected", fmt.Errorf("expected ErrRedirectLoop, got %v", err))
			}
			return nil
		},
	)

	clockRule := stateful.StaticRule("ClockJump", 3,
		gen.OneOf(0*time.Second, time.Nanosecond, 16*time.Millisecond, -5*time.Second, 24*time.Hour, 365*24*time.Hour),
		func(s *routerHomunSUT, dt time.Duration) error {
			s.callbacks = 0
			s.p.Advance(dt)
			return nil
		},
		func(_ *routerHomunModel, _ time.Duration, err error) error {
			return err
		},
	)

	return stateful.Config[*routerHomunSUT, routerHomunModel]{
		MaxSteps: 18,
		NewSUT:   newRouterHomunSUT,
		NewModel: func() routerHomunModel {
			return routerHomunModel{entries: []routerHomunEntry{{url: "/", label: "home"}}}
		},
		CloseSUT:       func(s *routerHomunSUT) { s.p.AssertCleanClose(tb) },
		CheckInvariant: checkRouterHomunInvariant,
		AfterStep: func(t *homun.T, s *routerHomunSUT, m routerHomunModel) {
			t.CoverBool("router:async_mode", 5, 10, m.asyncGo)
			t.CoverBool("router:has_history", 20, 5, len(m.entries) > 1)
			t.CoverBool("router:can_back", 10, 10, m.index > 0)
			t.CoverBool("router:can_forward", 3, 20, m.index+1 < len(m.entries))
		},
		Actions: []stateful.ActionSpec[*routerHomunSUT, routerHomunModel]{
			navRule,
			exactTraversalRule,
			loopRule,
			clockRule,
		},
	}
}

func TestRouterStatefulHomun(t *testing.T) {
	stateful.Run(t, routerHomunConfig(t), homun.WithPropID("router_stateful"), homun.WithChecks(60))
}

func TestRouterReentrantLoopRecoveryHomun(t *testing.T) {
	s := newRouterHomunSUT()
	defer s.p.AssertCleanClose(t)
	if err := s.r.Navigate("/bounce/a"); err != nil {
		t.Fatalf("initial /bounce/a failed: %v", err)
	}
	s.p.Advance(0)
	if !errors.Is(s.reenterErr, ErrRedirectLoop) {
		t.Fatalf("expected re-entrant loop ErrRedirectLoop, got %v (count=%d)", s.reenterErr, s.reenterCnt)
	}
	// After the frame settles, r.chain must reset so normal navigation succeeds again.
	s.p.Advance(0)
	if err := s.r.Navigate("/items/" + url.PathEscape("recovered 한글")); err != nil {
		t.Fatalf("post-loop recovery Navigate failed: %v", err)
	}
	s.p.Advance(0)
	if got := s.lastParam; got != "recovered 한글" {
		t.Fatalf("recovered param = %q, want %q", got, "recovered 한글")
	}
}

type routerHomunFuzzTB struct{ testing.TB }

func (*routerHomunFuzzTB) Helper()                           {}
func (*routerHomunFuzzTB) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }

func FuzzRouterStatefulHomun(f *testing.F) {
	cfg := routerHomunConfig(&routerHomunFuzzTB{TB: f})
	homun.Fuzz(f, stateful.Property(cfg), homun.WithPropID("router_stateful"))
}

package router

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type navigationSUT struct {
	p         *ggui.Probe
	r         *Router
	history   *MemoryHistory
	timeline  *ggui.TimelineValue
	callbacks int
	query     ggui.Source[string]
}

func newNavigationSUT() *navigationSUT {
	s := &navigationSUT{history: Memory("/")}
	shell := func(_ *Context, out ggui.Widget) ggui.Widget { return widget.Column(widget.Text("shell"), out) }
	page := func(label string) PageFunc { return func(*Context) ggui.Widget { return widget.Text(label) } }
	s.r = New(Layout("", func(c *Context, out ggui.Widget) ggui.Widget {
		s.query = c.Query("dup")
		s.timeline = ggui.Timeline(50 * time.Millisecond).Repeat(-1).OnDone(func() { s.callbacks++ })
		s.timeline.Play()
		return out
	},
		Page("/", page("home")),
		Redirect("/old/:id", "/v1/acme/:id"),
		Redirect("/v1/:org/:id", "/projects/:org/:id"),
		Redirect("/files/*rest", "/assets/*rest"),
		Redirect("/p/:a/:b", "/q/:b/:a"),
		Redirect("/q/x/:z", "/p/x/:z"),
		Page("/q/:u/:v", page("q")),
		Page("/assets/*rest", func(c *Context) ggui.Widget { return widget.Text("asset " + c.Param("rest")) }),
		Layout("/projects/:org", shell,
			Layout("", shell, Page("/:id", func(c *Context) ggui.Widget {
				return widget.Text(c.Param("org") + " " + c.Param("id"))
			})).NotFound(page("project missing")),
		).NotFound(page("outer missing")),
	).NotFound(page("missing"))).History(s.history)
	s.p = ggui.NewProbe(s.r.View(), ggui.Sz(400, 240))
	s.p.Advance(0)
	return s
}

// Each destination specifies the terminal URL and page independently of the matcher.
type destination struct{ path, label string }
type navigationModel struct {
	entries []destination
	index   int
}
type navigationAction struct {
	stateful.AlwaysPre[navigationModel]
	kind, input string
	want        destination
	dt          time.Duration
}

func (a navigationAction) String() string { return fmt.Sprintf("%s %q %v", a.kind, a.input, a.dt) }

func checkRouteRoundTrip(raw string) error {
	u, err := parseURL(raw)
	if err != nil {
		return nil
	}
	loc := u.location()
	again, err := parseURL(loc.String())
	if err != nil || !slices.Equal(u.raw, again.raw) || !slices.Equal(u.decoded, again.decoded) || u.rawQuery != again.rawQuery || u.fragment != again.fragment {
		return fmt.Errorf("round trip %q via %q failed: %v", raw, loc.String(), err)
	}
	return nil
}

func (a navigationAction) Invoke(s *navigationSUT) stateful.Observation[navigationModel] {
	var err error
	s.callbacks = 0 // Bound callbacks per action, regardless of the clock jump.
	switch a.kind {
	case "Push", "Loop":
		err = s.r.Navigate(a.input)
	case "Replace":
		err = s.r.Replace(a.input)
	case "Back":
		s.r.Back()
	case "Forward":
		s.r.Forward()
	case "Parse":
		err = checkRouteRoundTrip(a.input)
	case "Reduced":
		s.p.SetReducedMotion(a.input == "on")
	}
	s.p.Advance(a.dt)
	return stateful.Observe(a.String(), func(m *navigationModel) error {
		if a.kind == "Loop" {
			if !errors.Is(err, ErrRedirectLoop) {
				return fmt.Errorf("want redirect loop, got %v", err)
			}
			return nil
		}
		if err != nil {
			return err
		}
		switch a.kind {
		case "Push", "Replace":
			if m.entries[m.index] == a.want {
				return nil
			}
			if a.kind == "Push" {
				m.index++
				m.entries = append(m.entries[:m.index], a.want)
			} else {
				m.entries[m.index] = a.want
			}
		case "Back":
			m.index = max(0, m.index-1)
		case "Forward":
			m.index = min(len(m.entries)-1, m.index+1)
		}
		return nil
	})
}

func checkNavigation(s *navigationSUT, m navigationModel) error {
	want := m.entries[m.index]
	loc := reactive.Get(s.r.Location())
	if loc.String() != want.path {
		return fmt.Errorf("location %q want %q", loc.String(), want.path)
	}
	if s.history.index != m.index || len(s.history.entries) != len(m.entries) || reactive.Get(s.r.CanBack()) != (m.index > 0) || reactive.Get(s.r.CanForward()) != (m.index+1 < len(m.entries)) {
		return fmt.Errorf("history %v at %d, want %v at %d", s.history.entries, s.history.index, m.entries, m.index)
	}
	for i, e := range m.entries {
		if s.history.entries[i].URL != e.path {
			return fmt.Errorf("entry %d = %q want %q", i, s.history.entries[i].URL, e.path)
		}
	}
	if _, ok := s.p.Semantics().Find(ggui.RoleText, want.label); !ok {
		return fmt.Errorf("missing %q in %s", want.label, s.p.Semantics())
	}
	path, _, query := strings.Cut(want.path, "?")
	first := ""
	if query {
		first = "first"
	}
	if got := reactive.Get(s.query); got != first {
		return fmt.Errorf("Context.Query(dup)=%q want %q", got, first)
	}
	if query && (!loc.HasQuery("dup") || !slices.Equal(loc.QueryAll("dup"), []string{"first", "second"})) {
		return fmt.Errorf("lost duplicate query at %q", want.path)
	}
	for _, prefix := range []string{"/", "/projects", "/project", "/projects/acme", "/assets", path} {
		exact := path == prefix
		below := exact || prefix == "/" || strings.HasPrefix(path, prefix+"/")
		if reactive.Get(s.r.ActiveExact(prefix)) != exact || reactive.Get(s.r.ActivePrefix(prefix)) != below {
			return fmt.Errorf("active %q at %q want exact=%v prefix=%v", prefix, path, exact, below)
		}
	}
	if v := reactive.Peek(s.timeline); math.IsNaN(v) || math.IsInf(v, 0) || s.callbacks > 1 {
		return fmt.Errorf("timeline %v callbacks %d", v, s.callbacks)
	}
	return nil
}

func navigationConfig(t testing.TB) stateful.Config[*navigationSUT, navigationModel] {
	navigate := homun.Custom(func(src *homun.Source) navigationAction {
		id := src.Draw(gen.OneOf("42", "hello world", "한글", src.Draw(gen.StringAlphaNum(1, 10))))
		esc := url.PathEscape(id)
		target := src.Draw(gen.OneOf(
			[3]string{"/", "/", "home"},
			[3]string{"/old/" + esc, "/projects/acme/" + esc, "acme " + id},
			[3]string{"/v1/team/" + esc, "/projects/team/" + esc, "team " + id},
			[3]string{"/files/img/" + esc, "/assets/img/" + esc, "asset img/" + id},
			[3]string{"/projects/acme/a/b", "/projects/acme/a/b", "project missing"},
			[3]string{"/old/a%2Fb", "/old/a%2Fb", "missing"},
			[3]string{"/unknown", "/unknown", "missing"},
		))
		suffix := src.Draw(gen.OneOf("", "?dup=first&dup=second&empty=#top"))
		return navigationAction{kind: src.Draw(gen.OneOf("Push", "Push", "Replace")), input: target[0] + suffix, want: destination{target[1] + suffix, target[2]}}
	})
	return stateful.Config[*navigationSUT, navigationModel]{
		MaxSteps:       20,
		NewSUT:         newNavigationSUT,
		NewModel:       func() navigationModel { return navigationModel{entries: []destination{{"/", "home"}}} },
		CloseSUT:       func(s *navigationSUT) { s.p.AssertCleanClose(t) },
		CheckInvariant: checkNavigation,
		Actions: []stateful.ActionSpec[*navigationSUT, navigationModel]{
			stateful.StaticSpec[*navigationSUT, navigationModel]("Navigate", 7, navigate),
			stateful.StaticSpec[*navigationSUT, navigationModel]("History", 4, gen.OneOf(navigationAction{kind: "Back"}, navigationAction{kind: "Forward"})),
			stateful.StaticSpec[*navigationSUT, navigationModel]("Loop", 1, gen.OneOf("/p/x/x", "/q/x/x?dup=1&dup=2").Map(func(v string) navigationAction { return navigationAction{kind: "Loop", input: v} })),
			stateful.StaticSpec[*navigationSUT, navigationModel]("Clock", 3, gen.OneOf(0*time.Second, time.Nanosecond, 16*time.Millisecond, -5*time.Second, 24*time.Hour).Map(func(dt time.Duration) navigationAction { return navigationAction{kind: "Clock", dt: dt} })),
			stateful.StaticSpec[*navigationSUT, navigationModel]("Reduced", 1, gen.OneOf("on", "off").Map(func(v string) navigationAction { return navigationAction{kind: "Reduced", input: v} })),
			stateful.StaticSpec[*navigationSUT, navigationModel]("Parse", 1, gen.Bytes(0, 64).Map(func(raw []byte) navigationAction { return navigationAction{kind: "Parse", input: "/" + string(raw)} })),
		},
	}
}

func TestRouteNavigationStateful(t *testing.T) {
	stateful.Run(t, navigationConfig(t), homun.WithChecks(50))
}

// The fuzz target cannot call testing.F.Helper or Fatalf. Report cleanup
// failures as panics so Homun can shrink the failing sequence.
type routeFuzzTB struct{ testing.TB }

func (*routeFuzzTB) Helper()                           {}
func (*routeFuzzTB) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }

func FuzzRouteAndClockJump(f *testing.F) {
	f.Add([]byte{1, 0, 0, 0, 0, 1, 1, 0, 1, 1, 0, 1, 1, 1})
	f.Add([]byte{1, 2, 0, 1, 3, 4, 1, 2, 1, 1, 3, 3})
	cfg := navigationConfig(&routeFuzzTB{TB: f})
	homun.Fuzz(f, stateful.Property(cfg))
}

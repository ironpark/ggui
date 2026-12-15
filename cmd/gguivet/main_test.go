package main

import (
	"bytes"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkSrc(t *testing.T, src string) []diagnostic {
	t.Helper()
	fset := token.NewFileSet()
	diags, err := analyzeSource(fset, "sample.go", []byte(src))
	if err != nil {
		t.Fatalf("analyzeSource failed: %v", err)
	}
	return diags
}

func TestPaintDirect(t *testing.T) {
	t.Parallel()

	bad := `package p
import "github.com/ironpark/ggui"
type w struct{ child ggui.Widget }
func (x *w) Paint(dst *ggui.Canvas, r ggui.Rect) {
	x.child.Paint(dst, r)
}
`
	diags := checkSrc(t, bad)
	if len(diags) != 1 || diags[0].check != "paintdirect" {
		t.Fatalf("expected 1 paintdirect diagnostic, got %+v", diags)
	}

	good := `package p
import "github.com/ironpark/ggui"
type w struct{ child ggui.Widget }
func (x *w) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Paint(x.child, r)
}
`
	if diags := checkSrc(t, good); len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics for dst.Paint, got %+v", diags)
	}

	// Canvas's own Paint method is excluded.
	canvasSelf := `package ggui
type Canvas struct{}
func (c *Canvas) Paint(w Widget, r Rect) {
	w.Paint(c, r)
}
`
	if diags := checkSrc(t, canvasSelf); len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics for Canvas.Paint itself, got %+v", diags)
	}
}

func TestSnapshotRead(t *testing.T) {
	t.Parallel()

	bad := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(n *ggui.StateValue[int]) ggui.Widget {
	return widget.If(cond, func() ggui.Widget {
		return widget.Textf("%d", n.Get())
	})
}
`
	diags := checkSrc(t, bad)
	if len(diags) != 1 || diags[0].check != "snapshotread" {
		t.Fatalf("expected 1 snapshotread diagnostic, got %+v", diags)
	}

	good := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(n *ggui.StateValue[int]) ggui.Widget {
	return widget.If(cond, func() ggui.Widget {
		// Reactive Derived closure and event handler closure are allowed,
		// as is passing the signal directly to Textf or Untrack.
		label := ggui.Derived(func(ggui.Read) string { return fmt.Sprint(n.Get()) })
		_ = ggui.Untrack(func() int { return n.Get() })
		return widget.Tap(widget.Textf("%v", label), func() {
			_ = n.Get()
		})
	})
}
`
	if diags := checkSrc(t, good); len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics for tracked/handler reads, got %+v", diags)
	}
}

func TestOffThread(t *testing.T) {
	t.Parallel()

	bad := `package p
func fetch(count *StateValue[int]) {
	go func() {
		count.Set(42)
		count.Update(func(v int) int { return v + 1 })
	}()
}
`
	diags := checkSrc(t, bad)
	if len(diags) != 2 {
		t.Fatalf("expected 2 offthread diagnostics, got %+v", diags)
	}
	for _, d := range diags {
		if d.check != "offthread" {
			t.Fatalf("unexpected check %q", d.check)
		}
	}

	good := `package p
func fetch(app *App, post func(func()), count *StateValue[int]) {
	go func() {
		app.Post(func() {
			count.Set(42)
			count.Update(func(v int) int { return v + 1 })
		})
		post(func() {
			count.Set(99)
		})
	}()
}
`
	if diags := checkSrc(t, good); len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics inside Post(...), got %+v", diags)
	}
}

func TestRunCLI(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.go")
	src := `package p
func f(sig *StateValue[int]) {
	go func() {
		sig.Set(1)
	}()
}
`
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{dir}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (stderr=%q)", code, errOut.String())
	}
	if !strings.Contains(out.String(), "[offthread]") {
		t.Fatalf("stdout = %q, want [offthread]", out.String())
	}
}

func filterCheck(diags []diagnostic, check string) []diagnostic {
	var out []diagnostic
	for _, d := range diags {
		if d.check == check {
			out = append(out, d)
		}
	}
	return out
}

func TestCtxEscapePositive(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "goroutine closure captures UI",
			src: `package p
import "github.com/ironpark/ggui"
func handle(u ggui.UI, s *ggui.StateValue[int]) {
	go func() {
		u.Set(s, 1)
		u.Set(s, 2)
	}()
}
`,
			want: 1,
		},
		{
			name: "goroutine call passes UI arg",
			src: `package p
import "github.com/ironpark/ggui"
func worker(u ggui.UI) {}
func handle(u ggui.UI) {
	go worker(u)
}
`,
			want: 1,
		},
		{
			name: "goroutine method call on UI",
			src: `package p
import "github.com/ironpark/ggui"
func handle(u ggui.UI, s *ggui.StateValue[int]) {
	go u.Set(s, 1)
}
`,
			want: 1,
		},
		{
			name: "goroutine closure arg passes Read",
			src: `package p
import "github.com/ironpark/ggui"
func eval(r ggui.Read, s ggui.Source[int]) {
	go func(rr ggui.Read) {
		_ = rr.Get(s)
	}(r)
}
`,
			want: 1,
		},
		{
			name: "assign to struct field",
			src: `package p
import "github.com/ironpark/ggui"
type holder struct { b ggui.Build }
func setup(h *holder, b ggui.Build) {
	h.b = b
}
`,
			want: 1,
		},
		{
			name: "assign to package variable",
			src: `package p
import "github.com/ironpark/ggui"
var saved ggui.UI
func handle(u ggui.UI) {
	saved = u
}
`,
			want: 1,
		},
		{
			name: "assign to outer closure variable",
			src: `package p
import "github.com/ironpark/ggui"
func setup(b ggui.Build, s *ggui.StateValue[int]) {
	var saved ggui.UI
	b.Watch(s, func(u ggui.UI, v int) ggui.Cleanup {
		saved = u
		return nil
	})
}
`,
			want: 1,
		},
		{
			name: "assign to map and slice elements",
			src: `package p
import "github.com/ironpark/ggui"
func store(m map[string]ggui.Read, xs []ggui.Read, r ggui.Read) {
	m["k"] = r
	xs[0] = r
}
`,
			want: 2,
		},
		{
			name: "append to slice",
			src: `package p
import "github.com/ironpark/ggui"
func collect(xs []ggui.UI, u ggui.UI) []ggui.UI {
	xs = append(xs, u)
	return xs
}
`,
			want: 1,
		},
		{
			name: "send on channel",
			src: `package p
import "github.com/ironpark/ggui"
func send(ch chan ggui.UI, u ggui.UI) {
	ch <- u
}
`,
			want: 1,
		},
		{
			name: "return from function",
			src: `package p
import "github.com/ironpark/ggui"
func leak(u ggui.UI) ggui.UI {
	return u
}
`,
			want: 1,
		},
		{
			name: "naked return of capability",
			src: `package p
import "github.com/ironpark/ggui"
func leak(u ggui.UI) (out ggui.UI) {
	out = u
	return
}
`,
			want: 1,
		},
		{
			name: "composite literal struct and slice and map",
			src: `package p
import "github.com/ironpark/ggui"
type S struct { u ggui.UI }
func store(u ggui.UI) {
	_ = S{u: u}
	_ = []ggui.UI{u}
	_ = map[string]ggui.UI{"a": u}
}
`,
			want: 3,
		},
		{
			name: "pointer Layout and Paint capabilities",
			src: `package p
import "github.com/ironpark/ggui"
var savedL *ggui.Layout
func measure(l *ggui.Layout, p *ggui.Paint) {
	savedL = l
	go func() {
		_ = p
	}()
}
`,
			want: 2,
		},
		{
			name: "unqualified capabilities in package ggui",
			src: `package ggui
var saved UI
func leak(b Build, r Read, u UI) Build {
	saved = u
	go func() {
		_ = r
	}()
	return b
}
`,
			want: 3,
		},
		{
			name: "local alias escapes",
			src: `package p
import "github.com/ironpark/ggui"
var saved ggui.UI
func handle(u ggui.UI) {
	alias := u
	saved = alias
}
`,
			want: 1,
		},
		{
			name: "aliased ggui import",
			src: `package p
import g "github.com/ironpark/ggui"
func leak(u g.UI, ch chan g.UI) {
	ch <- u
}
`,
			want: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			diags := filterCheck(checkSrc(t, tc.src), "ctxescape")
			if len(diags) != tc.want {
				t.Fatalf("got %d ctxescape diagnostics (%+v), want %d", len(diags), diags, tc.want)
			}
		})
	}
}

func TestCtxEscapeNegative(t *testing.T) {
	t.Parallel()

	good := `package p
import "github.com/ironpark/ggui"

type otherStruct struct { u int }

func helper(u ggui.UI, r ggui.Read, b ggui.Build) {}

func validUsage(b ggui.Build, r ggui.Read, u ggui.UI, l *ggui.Layout, p *ggui.Paint, s *ggui.StateValue[int]) {
	// Synchronous method calls and helper calls.
	_ = r.Get(s)
	u.Set(s, 1)
	u.Update(s, func(v int) int { return v + 1 })
	helper(u, r, b)
	_ = l
	_ = p

	// Local alias that does not escape.
	u2 := u
	u2.Set(s, 2)

	// Synchronous Watch/Effect/Post with fresh inner capabilities.
	b.Watch(s, func(u ggui.UI, v int) ggui.Cleanup {
		u.Set(s, v+1)
		return nil
	})
	b.Effect(func(r ggui.Read) ggui.Cleanup {
		_ = r.Get(s)
		return nil
	})
	u.Post(func(u ggui.UI) {
		u.Set(s, 3)
	})

	// Port is goroutine-safe and fresh UI inside Post is not captured from outside.
	port := b.Port()
	go func() {
		port.Post(func(u ggui.UI) {
			u.Set(s, 4)
		})
	}()

	// Shadowed variable name inside goroutine is not the outer capability.
	go func() {
		u := 123
		_ = u
		x := otherStruct{u: 1}
		_ = x.u
	}()

	// Struct literal field key named 'u' does not reference local var u.
	_ = otherStruct{u: 42}
}
`
	if diags := filterCheck(checkSrc(t, good), "ctxescape"); len(diags) != 0 {
		t.Fatalf("expected 0 ctxescape diagnostics, got %+v", diags)
	}

	// Unqualified Build/Read/UI in a non-ggui package must not be treated as ggui capabilities.
	otherPkg := `package mypkg
type Build struct{}
type UI struct{}
var saved UI
func f(b Build, u UI) Build {
	saved = u
	go func() { _ = b }()
	return b
}
`
	if diags := filterCheck(checkSrc(t, otherPkg), "ctxescape"); len(diags) != 0 {
		t.Fatalf("expected 0 ctxescape diagnostics for non-ggui package types, got %+v", diags)
	}
}

func TestSourceFmtPositive(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "capability tokens passed to Textf and Sprintf",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f(b ggui.Build, r ggui.Read, u ggui.UI, port ggui.Port) {
	_ = widget.Textf("%v", b)
	_ = widget.Textf("%v", r)
	_ = widget.Textf("%s", u)
	_ = ggui.Sprintf("%v", port)
	_ = widget.Textf("%v", b.Port())
}
`,
			want: 5,
		},
		{
			name: "capability token with non-literal format",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f(fmtStr string, u ggui.UI) {
	_ = widget.Textf(fmtStr, u)
}
`,
			want: 1,
		},
		{
			name: "argument count mismatch too few and too many",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	n := ggui.State(1)
	_ = widget.Textf("%d %s", n)
	_ = widget.Textf("%d", n, n)
	_ = ggui.Sprintf("plain", n)
	_ = Captionf("%d")
}
`,
			want: 4,
		},
		{
			name: "explicit index out of range and unused arg",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	n := ggui.State(1)
	s := ggui.State("a")
	_ = widget.Textf("%[2]d", n)
	_ = widget.Textf("%[1]d", n, s)
}
`,
			want: 2,
		},
		{
			name: "int verbs with string, bool, float64",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	s := ggui.State("hello")
	b := ggui.State(true)
	f := ggui.State(1.5)
	_ = widget.Textf("%d %x %o %b", s, b, f, s)
}
`,
			want: 4,
		},
		{
			name: "float verbs with string, bool, int",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	s := ggui.Const("hi")
	b := ggui.Const(false)
	n := ggui.Const(42)
	_ = widget.Textf("%.2f %e %g", s, b, n)
}
`,
			want: 3,
		},
		{
			name: "string verbs with int, float64, bool",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	n := ggui.State(10)
	tw := ggui.Tween(0.0, 100)
	sp := ggui.Spring(0.0)
	b := ggui.State(true)
	_ = widget.Textf("%s %q %s %q", n, tw, sp, b)
}
`,
			want: 4,
		},
		{
			name: "bool verb with non-bool",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	n := ggui.State(1)
	s := ggui.State("yes")
	fl := ggui.Tween(1.0, 10)
	_ = widget.Textf("%t %t %t", n, s, fl)
}
`,
			want: 3,
		},
		{
			name: "i18n helpers and Message inferred as string",
			src: `package p
import (
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/widget"
)
func f(msg i18n.Message) {
	_ = widget.Textf("%d", i18n.T("hello"))
	_ = widget.Textf("%d", i18n.N("items", 3))
	_ = widget.Textf("%d", i18n.Since(t))
	_ = widget.Textf("%d", i18n.Bytes(1024))
	_ = widget.Textf("%d", i18n.Number(42))
	_ = widget.Textf("%d", i18n.Date(t))
	_ = widget.Textf("%d", msg)
}
`,
			want: 7,
		},
		{
			name: "Derived and Map inferred return types",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f(count *ggui.StateValue[int]) {
	d := ggui.Derived(func(r ggui.Read) string { return "x" })
	m1 := ggui.Map(count, func(v int) float64 { return float64(v) })
	m2 := count.Map(func(v int) bool { return v > 0 })
	_ = widget.Textf("%d", d)
	_ = widget.Textf("%d", m1)
	_ = widget.Textf("%s", m2)
}
`,
			want: 3,
		},
		{
			name: "typed reactive params unwrapped",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f(
	a *ggui.StateValue[string],
	b *ggui.DerivedValue[int],
	c ggui.Source[float64],
	d ggui.Readable[bool],
	e ggui.Binding[string],
	l ggui.Lens[int],
) {
	_ = widget.Textf("%d", a)
	_ = widget.Textf("%s", b)
	_ = widget.Textf("%d", c)
	_ = widget.Textf("%d", d)
	_ = widget.Textf("%f", e)
	_ = widget.Textf("%t", l)
}
`,
			want: 6,
		},
		{
			name: "explicit indexed verb type mismatch",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	n := ggui.State(1)
	s := ggui.State("hi")
	_ = widget.Textf("%[2]d %[1]s", n, s)
}
`,
			want: 2,
		},
		{
			name: "star width with non-int",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func f() {
	w := ggui.State("wide")
	n := ggui.State(42)
	_ = widget.Textf("%*d", w, n)
}
`,
			want: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			diags := filterCheck(checkSrc(t, tc.src), "sourcefmt")
			if len(diags) != tc.want {
				t.Fatalf("got %d sourcefmt diagnostics (%+v), want %d", len(diags), diags, tc.want)
			}
		})
	}
}

func TestSourceFmtNegative(t *testing.T) {
	t.Parallel()

	good := `package p
import (
	"fmt"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type customStringer struct{}

func f(
	s *ggui.StateValue[string],
	d *ggui.DerivedValue[int],
	src ggui.Source[float64],
	rd ggui.Readable[bool],
	bd ggui.Binding[string],
	ln ggui.Lens[int],
	msg i18n.Message,
	custom customStringer,
	args []any,
) {
	n := ggui.State(10)
	name := ggui.Const("alice")
	tw := ggui.Tween(0.0, 200)
	sp := ggui.Spring(1.0)
	flag := ggui.Derived(func(r ggui.Read) bool { return r.Get(n) > 0 })
	mapped := ggui.Map(n, func(v int) string { return fmt.Sprintf("%d", v) })
	methodMapped := n.Map(func(v int) float64 { return float64(v) })

	// Matching verbs across all tracked types.
	_ = widget.Textf("%s %q %s %s", s, name, bd, msg)
	_ = widget.Textf("%d %x %o %b %04d", d, n, ln, n, n)
	_ = widget.Textf("%.2f %e %g %2.0f", src, tw, sp, methodMapped)
	_ = widget.Textf("%t %t", rd, flag)
	_ = ui.Captionf("%s", mapped)
	_ = ggui.Sprintf("%s %s %s %s %s %s", i18n.T("a"), i18n.N("b", 1), i18n.Since(t), i18n.Bytes(1), i18n.Number(1), i18n.Date(t))

	// %v, %+v, %#v, %T allowed for any non-capability type.
	_ = widget.Textf("%v %+v %#v %T", n, name, flag, tw)

	// Escaped %% and explicit [n] indexing.
	_ = widget.Textf("%d%% complete", n)
	_ = widget.Textf("%[2]s: %[1]d (%[1]x)", n, name)
	_ = widget.Textf("plain literal with 100%%")

	// Width/precision '*' with int.
	_ = widget.Textf("%*.*f", n, d, tw)

	// Unknown/custom types (e.g. fmt.Stringer) are not falsely flagged.
	_ = widget.Textf("%s %v", custom, custom)

	// Variadic forwarding is skipped for count/verb checking.
	_ = widget.Textf("%d %s", args...)

	// stdlib fmt.Sprintf is not flagged by sourcefmt.
	_ = fmt.Sprintf("%d", n)
}
`
	if diags := filterCheck(checkSrc(t, good), "sourcefmt"); len(diags) != 0 {
		t.Fatalf("expected 0 sourcefmt diagnostics, got %+v", diags)
	}
}

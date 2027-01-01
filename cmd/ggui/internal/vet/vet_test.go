package vet

import (
	"go/parser"
	"go/token"
	"go/types"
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
	return ggui.If(cond, func() ggui.Widget {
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
	return ggui.If(cond, func() ggui.Widget {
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

func TestAnalyzePaths(t *testing.T) {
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
	diags, err := AnalyzePaths([]string{dir}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths error: %v", err)
	}
	if len(diags) != 1 || diags[0].Check != "offthread" {
		t.Fatalf("got %+v, want 1 offthread diagnostic", diags)
	}
	if !strings.Contains(diags[0].String(), "[offthread]") {
		t.Fatalf("String() = %q, want [offthread]", diags[0].String())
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

func TestDiscardedWidgetPositive(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "bare widget constructor chains",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(x ggui.Widget, fn func()) {
	widget.Box(x).Pad(16)
	widget.Text("hi").Bold()
	widget.Stack(x).Over(x)
	widget.Stack(x).Under(x)
	ui.Button("OK", fn).Outline()
	ui.Tab("General", x).Disabled(true)
	widget.Box(x)
}
`,
			want: 7,
		},
		{
			name: "fluent setters on value-type widget variable",
			src: `package p
import (
	"image/color"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(x ggui.Widget, c color.Color, fc ggui.Source[color.Color], fw ggui.Source[float64]) ggui.Widget {
	b := widget.Box(x)
	b.Pad(16)
	b.Padding(8)
	b.Fill(c)
	b.Border(1, c)
	b.Radius(6)
	b.Corners(ggui.AllCorners(4))
	b.Width(100)
	b.Height(40)
	b.Size(100, 40)
	b.MaxWidth(320)
	b.MaxHeight(240)
	b.MinWidth(50)
	b.MinHeight(20)
	b.BindFill(fc)
	b.BindWidth(fw)
	b.BindHeight(fw)
	b.Outline()
	return b
}
`,
			want: 17,
		},
		{
			name: "flow and text fluent methods on value variables",
			src: `package p
import (
	"image/color"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(a, b ggui.Widget, c color.Color, fc ggui.Source[color.Color]) ggui.Widget {
	row := widget.Row(a, b)
	row.Gap(8)
	row.Space(1)
	row.Align(widget.AlignCenter)
	row.Justify(widget.SpaceBetween)

	txt := widget.Text("hello")
	txt.Color(c)
	txt.BindColor(fc)
	txt.Bold()

	stk := widget.Stack(a)
	stk.Over(b)
	stk.Under(b)
	return widget.Column(row, txt, stk)
}
`,
			want: 9,
		},
		{
			name: "explicit value-type var, param, and composite literal",
			src: `package p
import (
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(param widget.BoxWidget, entry ui.TabEntry) {
	var b widget.BoxWidget
	b.Pad(12)
	param.Width(200)
	entry.Disabled(true)
	lit := widget.BoxWidget{}
	lit.Radius(8)
}
`,
			want: 4,
		},
		{
			name: "custom same-file value-receiver fluent struct",
			src: `package p
type CardBuilder struct{ elev int }
func (c CardBuilder) Elevate(n int) CardBuilder {
	c.elev = n
	return c
}
func build() CardBuilder {
	c := CardBuilder{}
	c.Elevate(3)
	return c
}
`,
			want: 1,
		},
		{
			name: "unqualified value widget in package widget",
			src: `package widget
type BoxWidget struct{}
func Box() BoxWidget { return BoxWidget{} }
func (b BoxWidget) Pad(n float64) BoxWidget { return b }
func demo() BoxWidget {
	b := Box()
	b.Pad(8)
	Box().Pad(4)
	return b
}
`,
			want: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			diags := filterCheck(checkSrc(t, tc.src), "discardedwidget")
			if len(diags) != tc.want {
				t.Fatalf("got %d discardedwidget diagnostics (%+v), want %d", len(diags), diags, tc.want)
			}
		})
	}
}

func TestDiscardedWidgetNegative(t *testing.T) {
	t.Parallel()

	good := `package p
import (
	"image/color"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type PixelBuffer struct{}
func (p *PixelBuffer) Fill(c color.Color) {}

func build(x ggui.Widget, ptr *widget.BoxWidget, img *PixelBuffer, u ggui.UI, c color.Color) ggui.Widget {
	// Assigned, reassigned, passed to containers, and returned.
	b := widget.Box(x).Pad(16)
	b = b.Fill(c).Radius(8)
	row := widget.Row(b, widget.Text("ok").Bold()).Gap(8)

	// Pointer-receiver widget mutation is allowed.
	ptr.Pad(16)
	ptr.Fill(c).Border(1, c)
	p2 := &widget.BoxWidget{}
	p2.Width(100)

	// Non-widget types with similar method names are ignored.
	img.Fill(c)

	// Terminal imperative actions on builders are allowed.
	ui.Toast("Saved", "Changes applied").Show(u)

	return widget.Column(row, p2)
}
`
	if diags := filterCheck(checkSrc(t, good), "discardedwidget"); len(diags) != 0 {
		t.Fatalf("expected 0 discardedwidget diagnostics, got %+v", diags)
	}

	// Non-ggui package without widget/ui imports must not be falsely flagged.
	otherPkg := `package other
type Box struct{}
func NewBox() *Box { return &Box{} }
func (b *Box) Pad(n int) *Box { return b }
func f() {
	b := NewBox()
	b.Pad(4)
}
`
	if diags := filterCheck(checkSrc(t, otherPkg), "discardedwidget"); len(diags) != 0 {
		t.Fatalf("expected 0 discardedwidget diagnostics for non-ggui package, got %+v", diags)
	}
}

func TestDiscardedWidgetModulePointerVsValue(t *testing.T) {
	t.Parallel()

	makeMod := func(t *testing.T, boxRetType string) string {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/ironpark/ggui\n\ngo 1.24\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		widgetDir := filepath.Join(dir, "widget")
		if err := os.MkdirAll(widgetDir, 0o755); err != nil {
			t.Fatal(err)
		}
		widgetSrc := "package widget\ntype BoxWidget struct{}\nfunc Box() " + boxRetType + " { return nil }\nfunc (b " + boxRetType + ") Pad(n float64) " + boxRetType + " { return b }\n"
		if boxRetType == "BoxWidget" {
			widgetSrc = "package widget\ntype BoxWidget struct{}\nfunc Box() BoxWidget { return BoxWidget{} }\nfunc (b BoxWidget) Pad(n float64) BoxWidget { return b }\n"
		}
		if err := os.WriteFile(filepath.Join(widgetDir, "box.go"), []byte(widgetSrc), 0o600); err != nil {
			t.Fatal(err)
		}
		appDir := filepath.Join(dir, "app")
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			t.Fatal(err)
		}
		appSrc := `package app
import "github.com/ironpark/ggui/widget"
func use() {
	b := widget.Box()
	b.Pad(16)
	_ = b
}
`
		if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte(appSrc), 0o600); err != nil {
			t.Fatal(err)
		}
		return appDir
	}

	// Pointer-returning widget.Box() -> b.Pad(16) is an in-place mutation (0 diagnostics).
	ptrAppDir := makeMod(t, "*BoxWidget")
	diags, err := analyzePath(ptrAppDir, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := filterCheck(diags, "discardedwidget"); len(got) != 0 {
		t.Fatalf("pointer widget.Box: expected 0 diagnostics, got %+v", got)
	}

	// Value-returning widget.Box() -> b.Pad(16) discards the returned copy (1 diagnostic).
	valAppDir := makeMod(t, "BoxWidget")
	diags, err = analyzePath(valAppDir, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := filterCheck(diags, "discardedwidget"); len(got) != 1 {
		t.Fatalf("value widget.Box: expected 1 diagnostic, got %+v", got)
	}
}

func TestMisplacedRolePositive(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "direct children of non-flow widget containers",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(x ggui.Widget) {
	_ = widget.Box(widget.Expanded(x))
	_ = widget.Stack(widget.Flexible(x))
	_ = widget.Wrap(widget.Flex(x, 2))
	_ = widget.Grid(2, widget.Shrinkable(x))
	_ = widget.Scroll(widget.Spacer())
	_ = widget.Align(widget.Expanded(x))
	_ = widget.Center(widget.Expanded(x))
	_ = widget.Padding(widget.Expanded(x), 8)
	_ = widget.Contain(widget.Spacer())
}
`,
			want: 9,
		},
		{
			name: "stack Over and Under methods",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(base, badge ggui.Widget) ggui.Widget {
	return widget.Stack(base).
		Over(widget.Expanded(badge)).
		Under(widget.Spacer())
}
`,
			want: 2,
		},
		{
			name: "non-flow ui containers",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(x, y ggui.Widget) {
	_ = ui.Card(widget.Expanded(x))
	_ = ui.Popover(widget.Expanded(x), widget.Spacer())
	_ = ui.Tooltip(widget.Flexible(x), "tip")
}
`,
			want: 4,
		},
		{
			name: "transparent proxy wrapped roles inside non-flow containers",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(cond ggui.Source[bool], key ggui.Source[int], envKey ggui.EnvKey[int], x ggui.Widget, fn func()) {
	_ = widget.Box(widget.Opacity(widget.Expanded(x), 0.5))
	_ = widget.Box(widget.Tap(widget.Spacer(), fn))
	_ = widget.Box(ggui.If(cond, func() ggui.Widget { return widget.Expanded(x) }))
	_ = widget.Box(ggui.If(cond, widget.Text("ok")).ElseIf(cond, widget.Flexible(x)).Else(widget.Spacer()))
	_ = widget.Box(ggui.Component(func(b ggui.Build) ggui.Widget { return widget.Flex(x, 1) }))
	_ = widget.Box(ggui.Remount(key, func(b ggui.Build, k int) ggui.Widget { return widget.Expanded(x) }))
	_ = widget.Box(ggui.Stable(widget.Expanded(x)))
	_ = widget.Box(widget.Hug(widget.Expanded(x)))
	_ = widget.Box(widget.HugX(widget.Expanded(x)))
	_ = widget.Box(widget.HugY(widget.Expanded(x)))
	_ = widget.Box(widget.FillX(widget.Flexible(x)))
	_ = widget.Box(ggui.Cached(widget.Expanded(x)))
	_ = widget.Box(ggui.Provide(envKey, 1, widget.Expanded(x)))
	_ = widget.Box(ggui.WithEnv(func(e ggui.Env) ggui.Env { return e }, widget.Expanded(x)))
}
`,
			want: 15,
		},
		{
			name: "nested proxies inside Padding",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(x ggui.Widget) ggui.Widget {
	return widget.Padding(
		ggui.WithEnv(func(e ggui.Env) ggui.Env { return e }, widget.Opacity(widget.Expanded(x), 0.8).Key("k")),
		12,
	)
}
`,
			want: 1,
		},
		{
			name: "unqualified inside package widget and aliased import",
			src: `package widget
func build(x any) {
	_ = Box(Expanded(x))
	_ = Center(Spacer())
}
`,
			want: 2,
		},
		{
			name: "aliased widget import",
			src: `package p
import w "github.com/ironpark/ggui/widget"
func build(x any) {
	_ = w.Box(w.Expanded(x))
}
`,
			want: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			diags := filterCheck(checkSrc(t, tc.src), "misplacedrole")
			if len(diags) != tc.want {
				t.Fatalf("got %d misplacedrole diagnostics (%+v), want %d", len(diags), diags, tc.want)
			}
		})
	}
}

func TestMisplacedRoleNegative(t *testing.T) {
	t.Parallel()

	good := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func flexHelper(w ggui.Widget) ggui.Widget {
	return widget.Expanded(w)
}

func build(cond ggui.Source[bool], key ggui.Source[int], envKey ggui.EnvKey[int], x, y ggui.Widget, fn func()) ggui.Widget {
	// Direct children of Row and Column.
	r := widget.Row(
		widget.Expanded(x),
		widget.Flexible(y),
		widget.Flex(x, 2),
		widget.Shrinkable(y),
		widget.Spacer(),
	)

	// Proxy-wrapped children inside Row and Column.
	c := widget.Column(
		ggui.If(cond, func() ggui.Widget { return widget.Expanded(x) }).
			ElseIf(cond, func() ggui.Widget { return widget.Flexible(y) }).
			Else(func() ggui.Widget { return widget.Spacer() }),
		widget.Opacity(widget.Expanded(x), 0.5),
		widget.Tap(widget.Expanded(y), fn),
		ggui.Component(func(b ggui.Build) ggui.Widget { return widget.Flex(x, 1) }),
		ggui.Remount(key, func(b ggui.Build, k int) ggui.Widget { return widget.Expanded(x) }),
		ggui.Stable(widget.Expanded(x)),
		widget.Hug(widget.Expanded(y)),
		widget.HugX(widget.Expanded(x)),
		widget.HugY(widget.Expanded(y)),
		widget.FillX(widget.Flexible(x)),
		ggui.Cached(widget.Expanded(x)),
		ggui.Provide(envKey, 1, widget.Expanded(x)),
		ggui.WithEnv(func(e ggui.Env) ggui.Env { return e }, widget.Expanded(y)),
	)

	// Row/Column inside non-Flow containers is valid (immediate parent is Row/Column).
	wrapped := widget.Box(widget.Row(widget.Expanded(x), widget.Spacer()))
	scrolled := widget.Scroll(widget.Column(widget.Expanded(x)))
	card := ui.Card(widget.Column(widget.Expanded(y)))

	// Non-Flow container inside Expanded (correct order).
	padded := widget.Column(widget.Expanded(widget.Padding(x, 8)), widget.Expanded(widget.Box(y)))

	// Local variable assignment and helper function return are allowed.
	item := widget.Expanded(x)
	_ = flexHelper(y)

	return widget.Column(r, c, wrapped, scrolled, card, padded, item)
}
`
	if diags := filterCheck(checkSrc(t, good), "misplacedrole"); len(diags) != 0 {
		t.Fatalf("expected 0 misplacedrole diagnostics, got %+v", diags)
	}

	// Non-ggui package defining its own Box/Expanded must not be flagged.
	otherPkg := `package other
func Box(x any) any { return x }
func Expanded(x any) any { return x }
func f(x any) any { return Box(Expanded(x)) }
`
	if diags := filterCheck(checkSrc(t, otherPkg), "misplacedrole"); len(diags) != 0 {
		t.Fatalf("expected 0 misplacedrole diagnostics for non-ggui package, got %+v", diags)
	}
}

func TestDiscardedFluentPositive(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "ui entry constructors and fluent chains",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
)
type Row struct{ Name string }
func f(w ggui.Widget, fn func()) {
	ui.Tab("General", w).Disabled(true)
	ui.CommandItem("Open", fn).Shortcut("cmd+o")
	ui.SidebarItem("home", "Home").Open(true)
	ui.AccordionItem("a", "Section", w).Disabled(true)
	ui.Col[Row]("Name", nil).Right()
	ui.Column[Row]("Name", nil).Sortable(nil)
	ui.Toast("Saved", "Changes applied").Success()
	ui.Toast("Saved", "Forgotten show")
	ui.MenuItem("Copy", fn).Disabled(true)
	ui.Submenu("More").Icon(w)
}
`,
			want: 10,
		},
		{
			name: "ui entry value variables and params",
			src: `package p
import "github.com/ironpark/ggui/ui"
type Row struct{}
func f(
	te ui.TabEntry,
	tp ui.TabPage,
	me ui.MenuEntry,
	ce ui.CommandEntry,
	se ui.SidebarEntry,
	ae ui.AccordionEntry,
	cole ui.ColumnEntry[Row],
	tc ui.TableColumn[Row],
	toe ui.ToastEntry,
	tm ui.ToastMessage,
) {
	te.Disabled(true)
	tp.Badge("3")
	me.Disabled(true)
	ce.Group("File")
	se.Collapsible()
	ae.Disabled(true)
	cole.Right()
	tc.Center()
	toe.Success()
	tm.Error()
}
`,
			want: 10,
		},
		{
			name: "theme Tokens and Theme Derive",
			src: `package p
import (
	"image/color"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)
func f(tk theme.Tokens, th *theme.Theme, env ggui.Env, k ggui.EnvKey[int], c color.Color) {
	tk.WithPrimary(c)
	theme.Default().Derive(func(t *theme.Tokens) {
		t.Bg = c
	})
	theme.Dark().Derive(func(t *theme.Tokens) {})
	th.Derive(func(t *theme.Tokens) {})
	th.Set(k, 1)
	th.SetColor(theme.Primary, c)
	th.Apply(env)
	theme.Default().Tokens().WithRadius(8)
	theme.Preset{}.Light().Derive(func(t *theme.Tokens) {})
}
`,
			want: 9,
		},
		{
			name: "i18n Message Context",
			src: `package p
import "github.com/ironpark/ggui/i18n"
func f(m i18n.Message, n int) {
	m.Context("verb")
	i18n.T("Open").Context("verb")
	i18n.N(n, "%d item", "%d items").Context("list")
	msg := i18n.T("Save")
	msg.Context("button")
}
`,
			want: 4,
		},
		{
			name: "ggui Env and Constraints and layout Constraints",
			src: `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/layout"
)
func f(env ggui.Env, gc ggui.Constraints, lc layout.Constraints, r ggui.Read, k ggui.EnvKey[int], ts ggui.TextStyle, sz ggui.Size) {
	env.With(k, 42)
	env.WithText(ts)
	env.WithTextReplaced(ts)
	r.Env().With(k, 1)
	r.Env().WithText(ts)
	gc.Hugging(ggui.AxisX)
	gc.Expanding(ggui.AxisY)
	gc.Loosen()
	lc.Hugging(layout.AxisBoth)
	lc.Expanding(layout.AxisX)
	lc.Loosen()
	ggui.Tight(sz).Loosen()
	layout.Loose(sz).Hugging(layout.AxisX)
}
`,
			want: 13,
		},
		{
			name: "aliased imports and nested closure",
			src: `package p
import (
	g "github.com/ironpark/ggui"
	tr "github.com/ironpark/ggui/i18n"
	l "github.com/ironpark/ggui/layout"
	u "github.com/ironpark/ggui/ui"
	th "github.com/ironpark/ggui/ui/theme"
)
func f(k g.EnvKey[int], sz l.Size) {
	fn := func(env g.Env, c l.Constraints) {
		env.With(k, 1)
		c.Loosen()
		tr.T("Open").Context("verb")
		th.Default().Derive(func(tk *th.Tokens) {})
		u.Toast("Hi", "Body").Warning()
	}
	_ = fn
}
`,
			want: 5,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			diags := filterCheck(checkSrc(t, tc.src), "discardedfluent")
			if len(diags) != tc.want {
				t.Fatalf("got %d discardedfluent diagnostics (%+v), want %d", len(diags), diags, tc.want)
			}
		})
	}
}

func TestDiscardedFluentNegative(t *testing.T) {
	t.Parallel()

	good := `package p
import (
	"image/color"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/layout"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
)

type httpReq struct{}
func (r *httpReq) Context() int { return 0 }

func derivedTheme(base *theme.Theme, c color.Color) *theme.Theme {
	return base.Derive(func(tk *theme.Tokens) {
		tk.Primary = c
	})
}

func useAll(
	u ggui.UI,
	w ggui.Widget,
	env ggui.Env,
	gc ggui.Constraints,
	lc layout.Constraints,
	m i18n.Message,
	k ggui.EnvKey[int],
	ts ggui.TextStyle,
	ptrEntry *ui.TabEntry,
	ptrTokens *theme.Tokens,
	req *httpReq,
) (ggui.Env, ggui.Constraints, i18n.Message) {
	// Assigned and reassigned calls.
	m = m.Context("verb")
	m2 := i18n.T("Open").Context("verb")
	_ = m2

	e := ui.Toast("a", "b").Success()
	e = e.Countdown()
	// Terminal imperative .Show(u) on Toast is allowed.
	e.Show(u)
	ui.Toast("a", "b").Show(u)
	ui.Toast("a", "b").Success().Show(u)

	tab := ui.Tab("General", w).Disabled(true)
	_ = tab

	th := theme.Default().Derive(func(tk *theme.Tokens) {
		tk.Radius = layout.Px(8)
	})
	// Package-level theme.Set is imperative and allowed.
	theme.Set(th)

	env = env.With(k, 1).WithText(ts)
	gc = gc.Loosen().Hugging(ggui.AxisX).Expanding(ggui.AxisY)
	lc = lc.Loosen()
	_ = lc

	// Pointer variables (mutable in place) are not flagged.
	ptrEntry.Disabled(true)
	_ = ptrTokens

	// Unrelated .Context() on non-i18n type is not flagged.
	req.Context()

	return env.With(k, 2), gc.Loosen(), m.Context("noun")
}
`
	if diags := filterCheck(checkSrc(t, good), "discardedfluent"); len(diags) != 0 {
		t.Fatalf("expected 0 discardedfluent diagnostics, got %+v", diags)
	}

	// Non-ggui package with identically named types must not be flagged.
	otherPkg := `package other
type Env struct{}
func (e Env) With(k, v int) Env { return e }
type Constraints struct{}
func (c Constraints) Loosen() Constraints { return c }
type Message struct{}
func (m Message) Context(s string) Message { return m }
type Tokens struct{}
func (t Tokens) Derive() Tokens { return t }
type TabEntry struct{}
func (e TabEntry) Disabled(v bool) TabEntry { return e }

func f(env Env, c Constraints, m Message, t Tokens, e TabEntry) {
	env.With(1, 2)
	c.Loosen()
	m.Context("x")
	t.Derive()
	e.Disabled(true)
}
`
	if diags := filterCheck(checkSrc(t, otherPkg), "discardedfluent"); len(diags) != 0 {
		t.Fatalf("expected 0 discardedfluent diagnostics for non-ggui package, got %+v", diags)
	}
}

func TestExternalModuleReplacePointerSetters(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	// Simulated ggui module with pointer-returning widget.Box.
	gguiDir := filepath.Join(root, "ggui")
	if err := os.MkdirAll(filepath.Join(gguiDir, "widget"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gguiDir, "go.mod"), []byte("module github.com/ironpark/ggui\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gguiDir, "ggui.go"), []byte("package ggui\ntype Widget interface{ Layout(); Paint() }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	widgetSrc := `package widget
import "github.com/ironpark/ggui"
type BoxWidget struct{}
func Box(child ggui.Widget) *BoxWidget { return &BoxWidget{} }
func (b *BoxWidget) Width(w float64) *BoxWidget { return b }
func (b *BoxWidget) Height(h float64) *BoxWidget { return b }
func (b *BoxWidget) Layout() {}
func (b *BoxWidget) Paint() {}
`
	if err := os.WriteFile(filepath.Join(gguiDir, "widget", "box.go"), []byte(widgetSrc), 0o600); err != nil {
		t.Fatal(err)
	}

	// External consumer module importing github.com/ironpark/ggui via replace.
	appDir := filepath.Join(root, "app")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	appGoMod := "module example.com/sqliteapp\n\ngo 1.24\n\nrequire github.com/ironpark/ggui v0.0.0\n\nreplace github.com/ironpark/ggui => ../ggui\n"
	if err := os.WriteFile(filepath.Join(appDir, "go.mod"), []byte(appGoMod), 0o600); err != nil {
		t.Fatal(err)
	}
	cleanAppSrc := `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(child ggui.Widget) ggui.Widget {
	box := widget.Box(child)
	box.Width(320)
	box.Height(240)
	return box
}
`
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte(cleanAppSrc), 0o600); err != nil {
		t.Fatal(err)
	}

	diags, err := AnalyzePaths([]string{appDir + "/..."}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("external replace module with *BoxWidget setters: expected 0 diagnostics, got %+v", diags)
	}

	// Bare discarded constructor call must still be flagged.
	bareSrc := `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(child ggui.Widget) {
	widget.Box(child)
}
`
	if err := os.WriteFile(filepath.Join(appDir, "bare.go"), []byte(bareSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	diags, err = AnalyzePaths([]string{appDir + "/..."}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths error: %v", err)
	}
	if len(diags) != 1 || diags[0].Check != "discardedwidget" {
		t.Fatalf("expected 1 discardedwidget diagnostic for bare widget.Box, got %+v", diags)
	}
}

func TestLocalInternalUIPackageNotTreatedAsGGUI(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/myapp\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	uiDir := filepath.Join(dir, "internal", "ui")
	if err := os.MkdirAll(uiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	uiSrc := `package ui
type TabEntry struct{}
func (t TabEntry) Disabled(v bool) TabEntry { return t }
func Alert(msg string) string { return msg }
func Tab(name string) TabEntry { return TabEntry{} }
func Card(x any) any { return x }
func Titlef(format string, args ...any) string { return format }
func useLocal() {
	Alert("hello")
	Tab("general")
	Titlef("%d", "not-an-int")
}
`
	if err := os.WriteFile(filepath.Join(uiDir, "ui.go"), []byte(uiSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	mainSrc := `package main
import "example.com/myapp/internal/ui"
func main() {
	ui.Alert("hello")
	ui.Tab("general").Disabled(true)
	ui.Titlef("%d", "not-an-int")
	_ = ui.Card("x")
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainSrc), 0o600); err != nil {
		t.Fatal(err)
	}

	diags, err := AnalyzePaths([]string{dir + "/..."}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("local example.com/myapp/internal/ui must produce 0 diagnostics, got %+v", diags)
	}
}

func TestMisplacedRoleProxiesStackAndLocalFlexItem(t *testing.T) {
	t.Parallel()

	// All transparent ProxyWidget wrappers around Expanded inside Row -> 0 diagnostics.
	validProxies := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
type myOverlay struct{}
func (m myOverlay) Over(x ggui.Widget) myOverlay { return m }
func (m myOverlay) Under(x ggui.Widget) myOverlay { return m }

func build(x ggui.Widget, cond ggui.Source[bool], k ggui.EnvKey[int], fn func(), o myOverlay) ggui.Widget {
	// Non-StackWidget .Over/.Under must not be false-positived.
	_ = o.Over(widget.Expanded(x)).Under(widget.Spacer())

	return widget.Row(
		widget.ClipRoundRect(widget.Expanded(x), 8),
		widget.ClipOval(widget.Expanded(x)),
		widget.ClipPath(widget.Expanded(x), nil),
		widget.Blur(widget.Expanded(x), 2),
		widget.BackdropBlur(widget.Expanded(x), 2),
		widget.Transform(widget.Expanded(x)),
		widget.Shortcut(widget.Expanded(x), nil, fn),
		widget.Styled(widget.Expanded(x)),
		widget.Focus(widget.Expanded(x)),
		widget.AutoFocus(widget.Expanded(x)),
		widget.FadeEdges(widget.Expanded(x), 4),
		widget.Semantics(widget.Expanded(x), 0, "g"),
		ggui.Provide(k, 1, widget.Expanded(x)),
		ggui.WithEnv(func(e ggui.Env) ggui.Env { return e }, widget.Expanded(x)),
		ggui.Stable(widget.Expanded(x)),
		ggui.Component(func(ggui.Build) ggui.Widget { return widget.Expanded(x) }),
		ggui.If(cond, func() ggui.Widget { return widget.Expanded(x) }),
		widget.Opacity(widget.Expanded(x), 0.5),
		widget.Tap(widget.Expanded(x), fn),
	)
}
`
	if diags := filterCheck(checkSrc(t, validProxies), "misplacedrole"); len(diags) != 0 {
		t.Fatalf("expected 0 misplacedrole diagnostics for transparent proxies in Row and non-Stack .Over/.Under, got %+v", diags)
	}

	// Local FlexItem variable and transparent-proxy-wrapped FlexItem inside Box -> flagged.
	badLocal := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(x ggui.Widget, explicit widget.FlexItem) {
	item := widget.Expanded(x)
	_ = widget.Box(item)
	_ = widget.Box(explicit)
	wrapped := widget.ClipRoundRect(item, 8)
	_ = widget.Box(wrapped)
	_ = widget.Box(widget.Blur(widget.Expanded(x), 2))
}
`
	if diags := filterCheck(checkSrc(t, badLocal), "misplacedrole"); len(diags) != 4 {
		t.Fatalf("expected 4 misplacedrole diagnostics for local FlexItem & proxy-wrapped roles in Box, got %d (%+v)", len(diags), diags)
	}
}

func TestCtxEscapeMountAndEscapingClosures(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "Mount escapes into goroutine and field",
			src: `package p
import "github.com/ironpark/ggui"
type holder struct { m *ggui.Mount }
func mount(m *ggui.Mount, h *holder) {
	h.m = m
	go func() {
		_ = m
	}()
}
`,
			want: 2,
		},
		{
			name: "time.AfterFunc captures UI",
			src: `package p
import (
	"time"
	"github.com/ironpark/ggui"
)
func handle(u ggui.UI, s *ggui.StateValue[int]) {
	time.AfterFunc(time.Second, func() {
		u.Set(s, 1)
	})
}
`,
			want: 1,
		},
		{
			name: "context.AfterFunc captures Mount",
			src: `package p
import (
	"context"
	"github.com/ironpark/ggui"
)
func mount(ctx context.Context, m *ggui.Mount) {
	context.AfterFunc(ctx, func() {
		_ = m
	})
}
`,
			want: 1,
		},
		{
			name: "closure capturing capability stored in field, slice, map, channel, and returned",
			src: `package p
import "github.com/ironpark/ggui"
type holder struct { cb func() }
func escape(u ggui.UI, b ggui.Build, h *holder, ch chan func(), xs []func(), mp map[string]func()) func() {
	h.cb = func() { _ = u }
	xs[0] = func() { _ = b }
	mp["k"] = func() { _ = u }
	ch <- func() { _ = u }
	cb := func() { _ = b }
	return cb
}
`,
			want: 5,
		},
		{
			name: "Post callback capturing outer UI instead of inner UI param",
			src: `package p
import "github.com/ironpark/ggui"
func handle(u ggui.UI, s *ggui.StateValue[int]) {
	u.Post(func(inner ggui.UI) {
		u.Set(s, 1)
	})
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

func TestOffThreadExpandedAndTypedReceivers(t *testing.T) {
	t.Parallel()

	bad := `package p
import "github.com/ironpark/ggui"
func postAnalytics(fn func()) { fn() }
func worker(s *ggui.StateValue[int]) {
	s.Set(7)
}
func f(s *ggui.StateValue[int], st *ggui.Store[int]) {
	go s.Set(1)
	go worker(s)
	go func() {
		st.Edit(func(m *int) { *m = 2 })
		postAnalytics(func() {
			s.Set(3)
		})
	}()
}
`
	diags := filterCheck(checkSrc(t, bad), "offthread")
	if len(diags) != 4 {
		t.Fatalf("expected 4 offthread diagnostics (go s.Set, go worker, Store.Edit, postAnalytics), got %d (%+v)", len(diags), diags)
	}

	// Non-ggui receivers (custom Set/Update/Edit, http.Header) inside goroutines must NOT be flagged.
	good := `package p
import "net/http"
type mySet struct{}
func (m *mySet) Set(v int) {}
func (m *mySet) Update(fn func(int) int) {}
func (m *mySet) Edit(fn func(*int)) {}
func f(hdr http.Header, ms *mySet) {
	go func() {
		hdr.Set("X-Test", "1")
		ms.Set(1)
		ms.Update(func(x int) int { return x })
		ms.Edit(func(x *int) {})
	}()
	go ms.Set(2)
}
`
	if diags := filterCheck(checkSrc(t, good), "offthread"); len(diags) != 0 {
		t.Fatalf("expected 0 offthread diagnostics for non-ggui Set/Update/Edit receivers, got %+v", diags)
	}
}

func TestSnapshotReadExpandedBuilders(t *testing.T) {
	t.Parallel()

	bad := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(app *ggui.App, cond ggui.Source[bool], n *ggui.StateValue[int]) {
	_ = ggui.If(cond, func() ggui.Widget { return widget.Text("a") }).
		ElseIf(cond, func() ggui.Widget { return widget.Textf("%d", n.Get()) }).
		Else(func() ggui.Widget { return widget.Textf("%d", n.Get()) })
	_, _ = app.OpenWindow(ggui.Config{}, func(b ggui.Build) ggui.Widget {
		return widget.Textf("%d", n.Get())
	})
}
`
	diags := filterCheck(checkSrc(t, bad), "snapshotread")
	if len(diags) != 3 {
		t.Fatalf("expected 3 snapshotread diagnostics (ElseIf, Else, OpenWindow), got %d (%+v)", len(diags), diags)
	}
}

func TestSourceFmtTypedFieldsArithmeticHexAndUITextFuncs(t *testing.T) {
	t.Parallel()

	// Typed struct fields, float arithmetic, %x with string, and ui.Titlef/Headingf/Monof.
	good := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
type model struct {
	total float64
	name  string
}
func ok(m model, strSrc ggui.Source[string]) {
	_ = widget.Textf("%.1f", m.total-1)
	_ = widget.Textf("%x %X", m.name, strSrc)
	_ = ui.Titlef("%s", m.name)
	_ = ui.Headingf("%.1f", m.total-1)
	_ = ui.Monof("%x", m.name)
}
`
	if diags := filterCheck(checkSrc(t, good), "sourcefmt"); len(diags) != 0 {
		t.Fatalf("expected 0 sourcefmt diagnostics for float arithmetic and %%x with string, got %+v", diags)
	}

	bad := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
type model struct {
	name string
}
func fail(m model, strSrc ggui.Source[string], mt *ggui.Mount) {
	_ = widget.Textf("%d", m.name)
	_ = ui.Titlef("%d", strSrc)
	_ = ui.Headingf("%d", strSrc)
	_ = ui.Monof("%d", strSrc)
	_ = widget.Textf("%v", mt)
}
`
	diags := filterCheck(checkSrc(t, bad), "sourcefmt")
	if len(diags) != 5 {
		t.Fatalf("expected 5 sourcefmt diagnostics, got %d (%+v)", len(diags), diags)
	}
}

func TestPaintDirectUnrelatedTypesNotFlagged(t *testing.T) {
	t.Parallel()

	// Unrelated non-ggui Canvas and non-Widget helper must not be flagged.
	src := `package p
type Canvas struct{}
type Brush struct{}
func (b *Brush) Paint(dst *Canvas, r int) {}
type Painter struct{ brush *Brush }
func (p *Painter) Paint(dst *Canvas, r int) {
	p.brush.Paint(dst, r)
}
`
	if diags := filterCheck(checkSrc(t, src), "paintdirect"); len(diags) != 0 {
		t.Fatalf("expected 0 paintdirect diagnostics for non-ggui Canvas/Brush, got %+v", diags)
	}
}

func TestDriverNonRecursiveHiddenAndBuildIgnore(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	badSrc := `package p
func f(sig *StateValue[int]) {
	go func() {
		sig.Set(1)
	}()
}
`
	// Direct file in root is clean.
	if err := os.WriteFile(filepath.Join(root, "ok.go"), []byte("package p\nfunc ok() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Subdirectory has a real issue (only discovered with /...).
	subDir := filepath.Join(root, "sub")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "bad.go"), []byte(badSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	// Hidden directory, vendor, testdata, third_party must all be skipped even with /...
	for _, skip := range []string{".hidden", "vendor", "testdata", "third_party"} {
		d := filepath.Join(root, skip)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "bad.go"), []byte(badSrc), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Files with //go:build ignore or // +build ignore must be skipped.
	if err := os.WriteFile(filepath.Join(root, "ignored1.go"), []byte("//go:build ignore\n\n"+badSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "ignored2.go"), []byte("// +build ignore\n\n"+badSrc), 0o600); err != nil {
		t.Fatal(err)
	}

	// Non-recursive root: does NOT descend into sub/, skips ignored files -> 0 diagnostics.
	diags, err := AnalyzePaths([]string{root}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths(non-recursive) error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("AnalyzePaths(non-recursive): expected 0 diagnostics, got %+v", diags)
	}

	// Recursive root/...: finds ONLY sub/bad.go (skips .hidden, vendor, testdata, third_party, build ignore).
	diags, err = AnalyzePaths([]string{root + "/..."}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths(recursive) error: %v", err)
	}
	if len(diags) != 1 || !strings.HasSuffix(diags[0].Pos.Filename, filepath.Join("sub", "bad.go")) {
		t.Fatalf("AnalyzePaths(recursive): expected 1 diagnostic in sub/bad.go, got %+v", diags)
	}
}

func TestMissingName(t *testing.T) {
	t.Parallel()

	bad := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(on *ggui.StateValue[bool]) ggui.Widget {
	a := ui.ButtonWith(widget.Text("x"), nil).Ghost()
	b := ui.ToggleWith(on, widget.Text("y")).Outline()
	c := ui.MenuWith(widget.Text("m"))
	d := ui.NavigationMenuLinkWith(widget.Text("n"), nil)
	return widget.Row(a, b, c, d)
}
`
	diags := checkSrc(t, bad)
	var missing []diagnostic
	for _, d := range diags {
		if d.check == "missingname" {
			missing = append(missing, d)
		}
	}
	if len(missing) != 4 {
		t.Fatalf("expected 4 missingname diagnostics, got %+v", diags)
	}

	good := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func iconBtn() *ui.ButtonWidget {
	return ui.ButtonWith(widget.Text("x"), nil).Ghost()
}
func build(on *ggui.StateValue[bool], label *ggui.StateValue[string]) ggui.Widget {
	a := ui.ButtonWith(widget.Text("x"), nil).Ghost().Name("Close")
	b := ui.ButtonWith(widget.Text("y"), nil).BindName(label)
	c := ui.ButtonWith(widget.Text("z"), nil)
	c.SetName("Later")
	d := ui.Field("Toggle", ui.ToggleWith(on, widget.Text("t")))
	e := widget.Semantics(ui.MenuWith(widget.Text("m"))).Label("Menu")
	f := ui.NavigationMenuLinkWith(widget.Text("n"), nil).Name("Docs")
	g := ui.Button("Plain", nil)
	return widget.Row(a, b, c, d, e, f, g, iconBtn().Name("Icon"))
}
`
	if diags := checkSrc(t, good); len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics for named controls and concrete factory, got %+v", diags)
	}

	// Internal ui package itself is exempt (uses defaultWords / wrapper delegation).
	internalUI := `package ui
import "github.com/ironpark/ggui"
func makeClose(child ggui.Widget) ggui.Widget {
	return ButtonWith(child, nil)
}
`
	if diags := checkSrc(t, internalUI); len(diags) != 0 {
		t.Fatalf("expected 0 diagnostics inside package ui, got %+v", diags)
	}

	// Struct field named in Layout (e.g. localized from Env) is clean, while an
	// unnamed struct field is still flagged.
	structFields := `package p
import (
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
type scroller struct {
	goodBtn *ui.ButtonWidget
	badBtn  *ui.ButtonWidget
}
func newScroller() *scroller {
	s := &scroller{}
	s.goodBtn = ui.ButtonWith(widget.Text("a"), nil)
	s.badBtn = ui.ButtonWith(widget.Text("b"), nil)
	return s
}
func (s *scroller) localize() {
	s.goodBtn.Name("Scroll")
}
`
	diags = checkSrc(t, structFields)
	if len(diags) != 1 || diags[0].check != "missingname" {
		t.Fatalf("expected 1 missingname diagnostic for badBtn only, got %+v", diags)
	}
}

func TestMissingNameFormLabelAndFieldCard(t *testing.T) {
	t.Parallel()

	good := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(lblParam *ui.FormLabelWidget, on *ggui.StateValue[bool]) ggui.Widget {
	a := ui.FormLabel("Save").For(ui.ButtonWith(widget.Text("x"), nil))
	b := ui.FormLabel("Mute").Disabled(true).For(ui.ToggleWith(on, widget.Text("m")))
	lbl := ui.FormLabel("Menu")
	c := lbl.For(ui.MenuWith(widget.Text("k")))
	d := lblParam.For(ui.NavigationMenuLinkWith(widget.Text("n"), nil))
	e := ui.FieldCard(ui.ButtonWith(widget.Text("fc"), nil), ui.FieldContent(ui.FieldTitle("Title")))
	return widget.Column(a, b, c, d, e)
}
`
	if diags := filterCheck(checkSrc(t, good), "missingname"); len(diags) != 0 {
		t.Fatalf("expected 0 missingname diagnostics for FormLabel.For and FieldCard, got %+v", diags)
	}

	// Arbitrary non-FormLabel .For(child) and wrong FieldCard argument slot must
	// still be flagged.
	bad := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
type animator struct{}
func (a *animator) For(w ggui.Widget) ggui.Widget { return w }
func build(anim *animator) ggui.Widget {
	a := anim.For(ui.ButtonWith(widget.Text("x"), nil))
	b := ui.FieldCard(ui.FieldContent(ui.FieldTitle("Title")), ui.ButtonWith(widget.Text("y"), nil))
	return widget.Row(a, b)
}
`
	if diags := filterCheck(checkSrc(t, bad), "missingname"); len(diags) != 2 {
		t.Fatalf("expected 2 missingname diagnostics (arbitrary .For and wrong FieldCard arg), got %d (%+v)", len(diags), diags)
	}
}

func TestUntypedFallbackUpdatedSymbols(t *testing.T) {
	t.Parallel()

	// Removed stale symbols must not be treated as real ggui/widget/ui/theme constructors.
	stale := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)
func build(x ggui.Widget) {
	ui.Label("removed")
	ui.CommandPalette()
	ui.ScrollArea(x)
	widget.Clip(x)
	widget.If(true, x)
	_ = widget.Positioned(widget.Expanded(x))
	theme.Use().Derive(nil)
}
`
	if diags := checkSrc(t, stale); len(diags) != 0 {
		t.Fatalf("removed stale symbols should produce 0 diagnostics in untyped fallback, got %+v", diags)
	}

	// Newly added real symbols must be recognized in untyped fallback.
	realDiscarded := `package p
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)
func build(m any, r any, q any, k any, f any) {
	ui.DataTable(m)
	ui.Tree(r, k, f, f)
	ui.Markdown("# hi")
	ui.Command(q)
	ui.ListBox(r, k, f)
	widget.Reorderable(r, k, f)
	widget.Switcher(k, f)
	widget.List(r, f)
	widget.Lines(r, f)
	widget.LinesKeyed(r, k, f)
}
`
	if diags := filterCheck(checkSrc(t, realDiscarded), "discardedwidget"); len(diags) != 10 {
		t.Fatalf("expected 10 discardedwidget diagnostics for updated constructors, got %d (%+v)", len(diags), diags)
	}

	realI18nFmt := `package p
import (
	"github.com/ironpark/ggui/i18n"
	"github.com/ironpark/ggui/widget"
)
func build(n any, tm any) {
	_ = widget.Textf("%d", i18n.NOf(n, "%d a", "%d b"))
	_ = widget.Textf("%d", i18n.SinceOf(tm))
	_ = widget.Textf("%d", i18n.BytesOf(n))
	_ = widget.Textf("%d", i18n.NumberOf(n))
	_ = widget.Textf("%d", i18n.DateOf(tm, 0))
}
`
	if diags := filterCheck(checkSrc(t, realI18nFmt), "sourcefmt"); len(diags) != 5 {
		t.Fatalf("expected 5 sourcefmt diagnostics for i18n *Of helpers, got %d (%+v)", len(diags), diags)
	}
}

func TestTypeDrivenDetectionWithoutAllowlist(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	files := map[string]string{
		"ggui/go.mod": "module github.com/ironpark/ggui\n\ngo 1.24\n",
		"ggui/internal/reactive/reactive.go": `package reactive
type Scope struct{}
type Source[T any] interface{ getIn(*Scope) T }
type CustomSignal[T any] struct{}
func (*CustomSignal[T]) getIn(*Scope) T { var z T; return z }
func (*CustomSignal[T]) Get() T { var z T; return z }
`,
		"ggui/ggui.go": `package ggui
import "github.com/ironpark/ggui/internal/reactive"
type Widget interface {
	Layout()
	Paint()
}
type OverlaySpec struct{}
type Overlay interface{ OverlaySpec() OverlaySpec }
type ProxyWidget interface{ ProxyChild() Widget }
type Read struct{}
type Env struct{}
func (e Env) WithFuture(k int) Env { return e }
type CustomSignal[T any] = reactive.CustomSignal[T]
func Reactive(build func() Widget) Widget { return nil }
func Derived[T any](fn func(Read) T) *CustomSignal[T] { return nil }
`,
		"ggui/widget/widget.go": `package widget
import "github.com/ironpark/ggui"
type LeafWidget struct{}
func (*LeafWidget) Layout() {}
func (*LeafWidget) Paint() {}
func Leaf() *LeafWidget { return &LeafWidget{} }

type RowWidget struct{}
func (*RowWidget) Layout() {}
func (*RowWidget) Paint() {}
func Row(children ...ggui.Widget) *RowWidget { return &RowWidget{} }

type BoxWidget struct{}
func (*BoxWidget) Layout() {}
func (*BoxWidget) Paint() {}

type FlexItem struct{}
func (FlexItem) Layout() {}
func (FlexItem) Paint() {}
func (FlexItem) ProxyChild() ggui.Widget { return nil }
func FutureFlex(child ggui.Widget) FlexItem { return FlexItem{} }

type FutureFrameWidget struct{}
func (*FutureFrameWidget) Layout() {}
func (*FutureFrameWidget) Paint() {}
func FutureFrame(child ggui.Widget) *FutureFrameWidget { return &FutureFrameWidget{} }

type FutureProxyWidget struct{}
func (*FutureProxyWidget) Layout() {}
func (*FutureProxyWidget) Paint() {}
func (*FutureProxyWidget) ProxyChild() ggui.Widget { return nil }
func FutureProxy(child ggui.Widget) *FutureProxyWidget { return &FutureProxyWidget{} }

type FutureValWidget struct{}
func (FutureValWidget) Layout() {}
func (FutureValWidget) Paint() {}
func (w FutureValWidget) CustomFluentOption(n int) FutureValWidget { return w }
func FutureVal() FutureValWidget { return FutureValWidget{} }

func FutureRepeater(build func() ggui.Widget) ggui.Widget { return nil }
func Textf(format string, args ...any) *LeafWidget { return &LeafWidget{} }
`,
		"ggui/ui/ui.go": `package ui
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
type FutureKanbanWidget struct{}
func (*FutureKanbanWidget) Layout() {}
func (*FutureKanbanWidget) Paint() {}
func FutureKanban() *FutureKanbanWidget { return &FutureKanbanWidget{} }

type FutureCardSpec struct{}
func (c FutureCardSpec) Pinned(v bool) FutureCardSpec { return c }
func FutureCard() FutureCardSpec { return FutureCardSpec{} }

func FutureMutator(b *widget.BoxWidget) *widget.BoxWidget { return b }
`,
		"ggui/ui/theme/theme.go": `package theme
type Theme struct{}
func (t *Theme) WithFutureAccent(n int) *Theme { return t }
func (t *Theme) Version() int { return 1 }
`,
		"app/go.mod": "module example.com/app\n\ngo 1.24\n\nreplace github.com/ironpark/ggui => ../ggui\n",
		"app/main.go": `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)
func defects(sig *ggui.CustomSignal[string], th *theme.Theme, env ggui.Env, b *widget.BoxWidget) {
	// 1. New widget constructor not in any allowlist -> discardedwidget.
	ui.FutureKanban()
	// 2. New value-type widget with non-allowlisted fluent method -> discardedwidget.
	fv := widget.FutureVal()
	fv.CustomFluentOption(5)
	_ = fv
	// 3. New value-fluent UI type not ending in Entry/Overlay -> discardedwidget + discardedfluent.
	fc := ui.FutureCard()
	fc.Pinned(true)
	_ = fc
	// 4. New non-Flow widget container + new ProxyWidget + new FlexItem ctor -> misplacedrole.
	_ = widget.FutureFrame(widget.FutureProxy(widget.FutureFlex(widget.Leaf())))
	// 5. New untracked builder taking func() ggui.Widget -> snapshotread.
	_ = widget.FutureRepeater(func() ggui.Widget {
		return widget.Textf("%s", sig.Get())
	})
	// 6. New immutable methods on Theme and Env -> discardedfluent.
	th.WithFutureAccent(2)
	env.WithFuture(3)
	// 7. New Source[string] implementation unwrapped via getIn -> sourcefmt.
	_ = widget.Textf("%d", sig)

	// Negative controls (must NOT be flagged):
	_ = widget.Row(widget.FutureProxy(widget.FutureFlex(widget.Leaf())))
	_ = ggui.Reactive(func() ggui.Widget { return widget.Textf("%s", sig.Get()) })
	_ = ggui.Derived(func(ggui.Read) ggui.Widget { return widget.Textf("%s", sig.Get()) })
	_ = th.Version()
	ui.FutureMutator(b)
}
`,
	}
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	ds, err := AnalyzePaths([]string{filepath.Join(root, "app")}, Options{})
	if err != nil {
		t.Fatalf("AnalyzePaths failed: %v", err)
	}
	counts := make(map[string]int)
	for _, d := range ds {
		counts[d.Check]++
	}
	want := map[string]int{
		"discardedwidget": 3, // ui.FutureKanban(), fv.CustomFluentOption(5), fc.Pinned(true)
		"discardedfluent": 3, // fc.Pinned(true), th.WithFutureAccent(2), env.WithFuture(3)
		"misplacedrole":   1, // FutureFrame(FutureProxy(FutureFlex(...)))
		"snapshotread":    1, // sig.Get() inside FutureRepeater
		"sourcefmt":       1, // %d with CustomSignal[string]
	}
	for check, wantN := range want {
		if counts[check] != wantN {
			t.Errorf("check %q: got %d diagnostics, want %d (all=%+v)", check, counts[check], wantN, ds)
		}
	}
	if len(ds) != 9 {
		t.Fatalf("expected 9 total diagnostics, got %d: %+v", len(ds), ds)
	}
}

func TestGoWorkResolution(t *testing.T) {
	writeTree := func(t *testing.T, root string, files map[string]string) {
		t.Helper()
		for rel, content := range files {
			full := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	t.Run("walk_up_use_modules", func(t *testing.T) {
		t.Setenv("GOWORK", "")
		root := t.TempDir()
		// Sibling modules wired ONLY by go.work `use` (no replace in app/go.mod).
		// Pointer-returning widget.Box() means box.Width(100) must NOT be flagged.
		writeTree(t, root, map[string]string{
			"go.work":         "go 1.24\n\nuse (\n\t./my ggui\n\t./app\n)\n",
			"my ggui/go.mod":  "module github.com/ironpark/ggui\n\ngo 1.24\n",
			"my ggui/ggui.go": "package ggui\ntype Widget interface{ Layout(); Paint() }\n",
			"my ggui/widget/box.go": `package widget
import "github.com/ironpark/ggui"
type BoxWidget struct{}
func Box(child ggui.Widget) *BoxWidget { return &BoxWidget{} }
func (b *BoxWidget) Width(w float64) *BoxWidget { return b }
func (b *BoxWidget) Layout() {}
func (b *BoxWidget) Paint() {}
`,
			"app/go.mod": "module example.com/app\n\ngo 1.24\n\nrequire github.com/ironpark/ggui v0.0.0\n",
			"app/main.go": `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(c ggui.Widget) ggui.Widget {
	box := widget.Box(c)
	box.Width(100)
	return box
}
`,
		})
		// Quote the spaced path in go.work.
		if err := os.WriteFile(filepath.Join(root, "go.work"), []byte("go 1.24\n\nuse (\n\t\"./my ggui\"\n\t./app\n)\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		ds, err := AnalyzePaths([]string{filepath.Join(root, "app")}, Options{})
		if err != nil {
			t.Fatalf("AnalyzePaths failed: %v", err)
		}
		if len(ds) != 0 {
			t.Fatalf("expected 0 diagnostics when go.work resolves *BoxWidget, got %+v", ds)
		}
	})

	t.Run("gowork_replace_and_explicit_env", func(t *testing.T) {
		root := t.TempDir()
		workFile := filepath.Join(root, "custom", "my.work")
		writeTree(t, root, map[string]string{
			"custom/my.work": `go 1.24
use ../app
replace github.com/ironpark/ggui => ../local-ggui
`,
			"local-ggui/go.mod":  "module github.com/ironpark/ggui\n\ngo 1.24\n",
			"local-ggui/ggui.go": "package ggui\ntype Widget interface{ Layout(); Paint() }\n",
			"local-ggui/widget/box.go": `package widget
import "github.com/ironpark/ggui"
type BoxWidget struct{}
func Box(child ggui.Widget) *BoxWidget { return &BoxWidget{} }
func (b *BoxWidget) Width(w float64) *BoxWidget { return b }
func (b *BoxWidget) Layout() {}
func (b *BoxWidget) Paint() {}
`,
			"app/go.mod": "module example.com/app\n\ngo 1.24\n",
			"app/main.go": `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(c ggui.Widget) ggui.Widget {
	box := widget.Box(c)
	box.Width(100)
	return box
}
`,
		})
		t.Setenv("GOWORK", workFile)
		ds, err := AnalyzePaths([]string{filepath.Join(root, "app")}, Options{})
		if err != nil {
			t.Fatalf("AnalyzePaths failed: %v", err)
		}
		if len(ds) != 0 {
			t.Fatalf("expected 0 diagnostics with explicit GOWORK=%s, got %+v", workFile, ds)
		}
	})

	t.Run("gowork_off_ignores_workspace", func(t *testing.T) {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			"go.work":      "go 1.24\n\nuse (\n\t./ggui\n\t./app\n)\n",
			"ggui/go.mod":  "module github.com/ironpark/ggui\n\ngo 1.24\n",
			"ggui/ggui.go": "package ggui\ntype Widget interface{ Layout(); Paint() }\n",
			"ggui/widget/box.go": `package widget
import "github.com/ironpark/ggui"
type BoxWidget struct{}
func Box(child ggui.Widget) *BoxWidget { return &BoxWidget{} }
func (b *BoxWidget) Width(w float64) *BoxWidget { return b }
func (b *BoxWidget) Layout() {}
func (b *BoxWidget) Paint() {}
`,
			"app/go.mod": "module example.com/app\n\ngo 1.24\n",
			"app/main.go": `package main
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)
func build(c ggui.Widget) ggui.Widget {
	box := widget.Box(c)
	box.Width(100)
	return box
}
`,
		})
		// With GOWORK=off, widget.Box is unresolved so untyped AST fallback treats
		// box := widget.Box(c); box.Width(100) as a value-type fluent call (1 diag).
		t.Setenv("GOWORK", "off")
		ds, err := AnalyzePaths([]string{filepath.Join(root, "app")}, Options{})
		if err != nil {
			t.Fatalf("AnalyzePaths failed: %v", err)
		}
		if len(ds) != 1 || ds[0].Check != "discardedwidget" {
			t.Fatalf("with GOWORK=off expected 1 untyped discardedwidget diagnostic, got %+v", ds)
		}
	})
}

func TestPruneDependencyFileMismatchedPackageNames(t *testing.T) {
	t.Parallel()

	t.Run("heuristic_version_and_hyphen_paths", func(t *testing.T) {
		t.Parallel()
		src := `package dep
import (
	"gopkg.in/yaml.v3"
	"example.com/foo/bar/v2"
	"example.com/go-super-kit"
	"example.com/go-alpha-beta"
	"example.com/go.uuid"
	"example.com/unused/heavy"
)
func Load() (yaml.Node, bar.Item, kit.Handle, alphabeta.Token, uuid.ID) {
	_ = heavy.DoWork()
	return yaml.Node{}, bar.Item{}, kit.Handle{}, alphabeta.Token{}, uuid.ID{}
}
`
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "dep.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		pruneDependencyFile(f)

		kept := make(map[string]bool)
		for _, imp := range f.Imports {
			kept[strings.Trim(imp.Path.Value, `"`)] = true
		}
		for _, want := range []string{
			"gopkg.in/yaml.v3",
			"example.com/foo/bar/v2",
			"example.com/go-super-kit",
			"example.com/go-alpha-beta",
			"example.com/go.uuid",
		} {
			if !kept[want] {
				t.Errorf("expected import %q to be preserved, kept=%v", want, kept)
			}
		}
		if kept["example.com/unused/heavy"] {
			t.Errorf("expected body-only import example.com/unused/heavy to be pruned, kept=%v", kept)
		}
	})

	t.Run("declared_package_name_differs_from_import_path", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		files := map[string]string{
			"mod/go.mod": "module github.com/ironpark/ggui\n\ngo 1.24\n",
			// Import path segment "weird-xyz-path" has ZERO overlap with `package actualpkg`.
			"mod/weird-xyz-path/lib.go": `package actualpkg
type BoxWidget struct{}
func (b *BoxWidget) Width(w float64) *BoxWidget { return b }
func (b *BoxWidget) Layout() {}
func (b *BoxWidget) Paint() {}
`,
			// Body-only dependency whose declared package name also differs from path.
			"mod/body-only-zzz/lib.go": `package bodyonly
func SideEffect() {}
`,
			"mod/widget/widget.go": `package widget
import (
	"github.com/ironpark/ggui/weird-xyz-path"
	"github.com/ironpark/ggui/body-only-zzz"
)
func Box() *actualpkg.BoxWidget {
	bodyonly.SideEffect()
	return &actualpkg.BoxWidget{}
}
`,
			"mod/app/main.go": `package app
import "github.com/ironpark/ggui/widget"
func build() {
	b := widget.Box()
	b.Width(100)
	_ = b
}
`,
		}
		for rel, content := range files {
			full := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		tc := newTypeChecker()
		ds, err := analyzeTargetDir(tc, &targetDir{dir: filepath.Join(root, "mod", "app"), scanDir: true}, false, make(map[string]bool))
		if err != nil {
			t.Fatalf("analyzeTargetDir failed: %v", err)
		}
		// If pruneDependencyFile preserved `weird-xyz-path` (package actualpkg),
		// go/types resolves `b` as `*actualpkg.BoxWidget` (pointer) -> 0 diagnostics!
		if len(ds) != 0 {
			t.Fatalf("expected 0 diagnostics when mismatched package name import is preserved, got %+v", ds)
		}
		// Verify body-only mismatched import was NOT loaded into dirCache.
		bodyDir, _ := filepath.Abs(filepath.Join(root, "mod", "body-only-zzz"))
		if _, loaded := tc.dirCache[bodyDir]; loaded {
			t.Fatalf("expected body-only import %s to be pruned and not type-checked", bodyDir)
		}
	})
}

func TestFallbackSymbolsExistInRootPackages(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.HasPrefix(string(goMod), "module "+pkgPathGGUI+"\n") {
		t.Skipf("not inside a ggui checkout: %s", root)
	}

	tc := newTypeChecker()
	loadPkg := func(t *testing.T, importPath string) *types.Package {
		t.Helper()
		rel := strings.TrimPrefix(importPath, pkgPathGGUI)
		rel = strings.TrimPrefix(rel, "/")
		dir := root
		if rel != "" {
			dir = filepath.Join(root, filepath.FromSlash(rel))
		}
		mod := tc.moduleForDir(root)
		pkg, err := tc.importPackage(mod, nil, importPath, dir)
		if err != nil || pkg == nil {
			t.Fatalf("failed to load %s from %s: %v", importPath, dir, err)
		}
		return pkg
	}

	pkgs := make(map[string]*types.Package)
	for pkgPath, syms := range FallbackSymbols() {
		pkg := loadPkg(t, pkgPath)
		pkgs[pkgPath] = pkg
		scope := pkg.Scope()
		for _, sym := range syms {
			obj := scope.Lookup(sym)
			if obj == nil || !obj.Exported() {
				t.Errorf("FallbackSymbols[%q] contains non-existent or unexported symbol %q", pkgPath, sym)
			}
		}
	}

	for pkgPath, byRecv := range FallbackMethods() {
		pkg, ok := pkgs[pkgPath]
		if !ok {
			pkg = loadPkg(t, pkgPath)
		}
		scope := pkg.Scope()
		for recvName, methods := range byRecv {
			obj := scope.Lookup(recvName)
			if obj == nil {
				t.Errorf("FallbackMethods[%q] references unknown receiver type %q", pkgPath, recvName)
				continue
			}
			for _, method := range methods {
				if !hasMethod(obj.Type(), method) {
					t.Errorf("FallbackMethods[%q][%q] contains non-existent method %q", pkgPath, recvName, method)
				}
			}
		}
	}
}

func TestAllChecks(t *testing.T) {
	t.Parallel()
	checks := AllChecks()
	if len(checks) == 0 {
		t.Fatal("no registered checks")
	}
	seen := make(map[string]bool)
	for _, check := range checks {
		if strings.TrimSpace(check.Name) == "" || seen[check.Name] {
			t.Errorf("empty or duplicate check name %q", check.Name)
		}
		seen[check.Name] = true
		if strings.TrimSpace(check.Summary) == "" || check.Run == nil {
			t.Errorf("check %q needs a summary and a run function", check.Name)
		}
	}
}

package vet

import (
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
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/testmod\n\ngo 1.24\n"), 0o600); err != nil {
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
import "example.com/testmod/widget"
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
	_ = widget.Clip(widget.Spacer())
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
	_ = widget.Box(widget.If(cond, func() ggui.Widget { return widget.Expanded(x) }))
	_ = widget.Box(widget.If(cond, widget.Text("ok")).ElseIf(cond, widget.Flexible(x)).Else(widget.Spacer()))
	_ = widget.Box(ggui.Component(func() ggui.Widget { return widget.Flex(x, 1) }))
	_ = widget.Box(ggui.ComponentB(func(b ggui.Build) ggui.Widget { return widget.Shrinkable(x) }))
	_ = widget.Box(ggui.Remount(key, func(k int) ggui.Widget { return widget.Expanded(x) }))
	_ = widget.Box(ggui.RemountB(key, func(b ggui.Build, k int) ggui.Widget { return widget.Expanded(x) }))
	_ = widget.Box(ggui.Stable(widget.Expanded(x)))
	_ = widget.Box(widget.Hug(widget.Expanded(x)))
	_ = widget.Box(widget.HugX(widget.Expanded(x)))
	_ = widget.Box(widget.HugY(widget.Expanded(x)))
	_ = widget.Box(ggui.Cached(widget.Expanded(x)))
	_ = widget.Box(ggui.Provide(envKey, 1, widget.Expanded(x)))
	_ = widget.Box(ggui.WithEnv(func(e ggui.Env) ggui.Env { return e }, widget.Expanded(x)))
}
`,
			want: 16,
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
		widget.If(cond, func() ggui.Widget { return widget.Expanded(x) }).
			ElseIf(cond, func() ggui.Widget { return widget.Flexible(y) }).
			Else(func() ggui.Widget { return widget.Spacer() }),
		widget.Opacity(widget.Expanded(x), 0.5),
		widget.Tap(widget.Expanded(y), fn),
		ggui.Component(func() ggui.Widget { return widget.Flex(x, 1) }),
		ggui.ComponentB(func(b ggui.Build) ggui.Widget { return widget.Shrinkable(y) }),
		ggui.Remount(key, func(k int) ggui.Widget { return widget.Expanded(x) }),
		ggui.RemountB(key, func(b ggui.Build, k int) ggui.Widget { return widget.Expanded(y) }),
		ggui.Stable(widget.Expanded(x)),
		widget.Hug(widget.Expanded(y)),
		widget.HugX(widget.Expanded(x)),
		widget.HugY(widget.Expanded(y)),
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
	ui.MenuEntryItem("Copy", fn).Disabled(true)
	ui.SubmenuEntry("More").Icon(w)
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
	ggui.UseEnv().With(k, 1)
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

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

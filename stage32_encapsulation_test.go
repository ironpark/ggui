package ggui_test

import (
	"fmt"
	"go/importer"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
)

func TestStage32SealedSignals(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeFor[ggui.Source[int]](), reflect.TypeFor[ggui.Binding[int]](),
		reflect.TypeFor[*ggui.StateValue[int]](), reflect.TypeFor[*ggui.DerivedValue[int]](),
		reflect.TypeFor[*ggui.Lens[int]](), reflect.TypeFor[ggui.Lifted[int, int]](),
		reflect.TypeFor[*ggui.DraftValue[int]](), reflect.TypeFor[*ggui.TweenValue[float64]](),
		reflect.TypeFor[*ggui.SpringValue[float64]](), reflect.TypeFor[*ggui.TimelineValue](),
		reflect.TypeFor[*ggui.Store[int]](), reflect.TypeOf(ggui.Const(1)),
	} {
		for _, name := range []string{"Get", "GetAny", "GetIn", "GetPrimary", "GetAnyIn", "Set", "Update", "Edit"} {
			if _, ok := typ.MethodByName(name); ok {
				t.Errorf("%v exposes %s", typ, name)
			}
		}
	}
}

func TestStage32PackageExports(t *testing.T) {
	// Check the compiled package as imported by an application, excluding test files.
	const path = "github.com/ironpark/ggui"
	out, err := exec.Command("go", "list", "-export", "-f", "{{.Export}}", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(string) (io.ReadCloser, error) { return os.Open(strings.TrimSpace(string(out))) })
	pkg, err := imp.Import(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Effect", "Watch", "OnCleanup", "Async", "Peek", "Add", "Toggle", "Append", "Remove", "Untrack"} {
		if obj := pkg.Scope().Lookup(name); obj != nil {
			t.Errorf("legacy helper still exported: %v", obj)
		}
	}
}

func TestStage32ProbeCapabilities(t *testing.T) {
	p := ggui.NewProbe(ggui.Empty(), ggui.Sz(40, 40))
	defer p.Close()
	n := ggui.State(1)
	store := ggui.NewStore(0)
	value := ggui.Select(store, func(m *int) int { return *m })
	binding := ggui.Bind(func(r ggui.Read) int { return r.Get(n) * 2 }, func(u ggui.UI, v int) { u.Set(n, v/2) })
	p.Set(binding, 8)
	p.Update(n, func(v int) int { return v + 1 })
	p.Edit(store, func(m *int) { *m = 2 })
	p.Do(ggui.AddBy(n, p.Read(value)))
	if got := p.Read(binding); got != 14 {
		t.Fatalf("got %d, want 14", got)
	}
	var escaped ggui.UI
	p.Do(func(u ggui.UI) { escaped = u; u.Post(ggui.SetTo(n, 42)) })
	p.Frame()
	if got := p.Read(n); got != 42 {
		t.Fatalf("posted action wrote %d, want 42", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("probe action retained a live UI after returning")
		}
	}()
	escaped.Set(n, 0)
}

func TestStage32ExternalConsumer(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", fmt.Sprintf("module example.com/consumer\n\ngo 1.27.0\nrequire github.com/ironpark/ggui v0.0.0\nreplace github.com/ironpark/ggui => %q\n", filepath.ToSlash(root)))
	reject := func(src string, want ...string) {
		t.Helper()
		write("consumer.go", "package consumer\n"+src)
		cmd := exec.Command("go", "build", "-mod=mod", ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatal("external consumer unexpectedly compiled")
		}
		for _, msg := range want {
			if !strings.Contains(string(out), msg) {
				t.Fatalf("expected %q in compiler diagnostics, got %s", msg, out)
			}
		}
	}
	reject(`import _ "github.com/ironpark/ggui/internal/reactive"`, "use of internal package github.com/ironpark/ggui/internal/reactive not allowed")
	reject(`import "github.com/ironpark/ggui"
 func bypass(s *ggui.StateValue[int]){
 s.Get()
 s.Set(1)
 s.Update(func(n int)int{return n+1})
 }`, "s.Get undefined", "s.Set undefined", "s.Update undefined")
}

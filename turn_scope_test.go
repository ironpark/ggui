package ggui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/reactive/goid"
)

func catchOffThreadPanic(fn func()) any {
	ch := make(chan any, 1)
	go func() {
		defer func() { ch <- recover() }()
		fn()
	}()
	return <-ch
}

func TestTurnTokenCrossGoroutinePanicsWhileOuterStillRunning(t *testing.T) {
	t.Parallel()

	s := State(0)

	// 1. UI capability: spawn goroutine and wait BEFORE outer UI callback returns.
	var uiPanic any
	RunAction(func(u UI) {
		uiPanic = catchOffThreadPanic(func() {
			u.Set(s, 1)
		})
	})
	if msg, _ := uiPanic.(string); msg != "ggui: cross-goroutine use of UI context" {
		t.Fatalf("UI off-thread panic = %v, want %q", uiPanic, "ggui: cross-goroutine use of UI context")
	}
	if got := reactive.Peek(s); got != 0 {
		t.Fatalf("off-thread UI.Set mutated state to %d, want 0", got)
	}

	// 2. Read capability: spawn goroutine and wait BEFORE outer Read callback returns.
	var readPanic any
	withRead(Env{}, true, func(r Read) struct{} {
		readPanic = catchOffThreadPanic(func() {
			_ = r.Get(s)
		})
		return struct{}{}
	})
	if msg, _ := readPanic.(string); msg != "ggui: cross-goroutine use of Read context" {
		t.Fatalf("Read off-thread panic = %v, want %q", readPanic, "ggui: cross-goroutine use of Read context")
	}

	// 3. Build capability: spawn goroutine and wait BEFORE outer Build callback returns.
	var buildPanic any
	rt := reactive.NewRuntime()
	dispose := rt.Root(func() {
		withBuild(reactive.CurrentOwner(), nil, func(b Build) struct{} {
			buildPanic = catchOffThreadPanic(func() {
				_ = b.Port()
			})
			return struct{}{}
		})
	})
	defer dispose()
	if msg, _ := buildPanic.(string); msg != "ggui: cross-goroutine use of Build context" {
		t.Fatalf("Build off-thread panic = %v, want %q", buildPanic, "ggui: cross-goroutine use of Build context")
	}

	// 4. Mount / Layout / Paint capabilities while still running inside a Probe frame.
	var mountPanic, layoutPanic, paintPanic any
	node := Custom(func(m *Mount) *turnScopeNode {
		mountPanic = catchOffThreadPanic(func() {
			_ = m.Port()
		})
		return &turnScopeNode{
			onLayout: func(lc *Layout) {
				layoutPanic = catchOffThreadPanic(func() {
					_ = lc.Env()
				})
			},
			onPaint: func(pc *Paint) {
				paintPanic = catchOffThreadPanic(func() {
					_ = pc.Env()
				})
			},
		}
	})
	p := NewProbe(node, Sz(40, 40))
	defer p.Close()
	p.Frame()

	if msg, _ := mountPanic.(string); msg != "ggui: cross-goroutine use of Mount context" {
		t.Fatalf("Mount off-thread panic = %v, want %q", mountPanic, "ggui: cross-goroutine use of Mount context")
	}
	if msg, _ := layoutPanic.(string); msg != "ggui: cross-goroutine use of Layout context" {
		t.Fatalf("Layout off-thread panic = %v, want %q", layoutPanic, "ggui: cross-goroutine use of Layout context")
	}
	if msg, _ := paintPanic.(string); msg != "ggui: cross-goroutine use of Paint context" {
		t.Fatalf("Paint off-thread panic = %v, want %q", paintPanic, "ggui: cross-goroutine use of Paint context")
	}
}

type turnScopeNode struct {
	onLayout func(*Layout)
	onPaint  func(*Paint)
	seenLCSc *reactive.Scope
	seenPCSc *reactive.Scope
}

func (n *turnScopeNode) Layout(lc *Layout, c Constraints) Size {
	n.seenLCSc = lc.sc
	if n.onLayout != nil {
		n.onLayout(lc)
	}
	lc.Present()
	return c.Constrain(Sz(20, 20))
}

func (n *turnScopeNode) Paint(pc *Paint) {
	n.seenPCSc = pc.sc
	if n.onPaint != nil {
		n.onPaint(pc)
	}
}

func TestExplicitScopeThreadedThroughContexts(t *testing.T) {
	t.Parallel()

	var (
		buildSc *reactive.Scope
		readSc  *reactive.Scope
		uiSc    *reactive.Scope
		mountSc *reactive.Scope
		node    *turnScopeNode
	)
	val := State(1)
	comp := Component(func(b Build) Widget {
		buildSc = b.sc
		b.Effect(func(r Read) Cleanup {
			readSc = r.sc
			_ = r.Get(val)
			return nil
		})
		b.Watch(val, func(u UI, _ int) Cleanup {
			uiSc = u.sc
			return nil
		})
		return Custom(func(m *Mount) *turnScopeNode {
			mountSc = m.sc
			node = &turnScopeNode{}
			return node
		})
	})

	p := NewProbe(comp, Sz(80, 40))
	defer p.Close()
	p.Frame()

	want := p.runtime().Scope()
	if want == nil {
		t.Fatal("probe runtime Scope() is nil")
	}
	if buildSc != want {
		t.Fatalf("Build.sc = %p, want %p", buildSc, want)
	}
	if readSc != want {
		t.Fatalf("Read.sc = %p, want %p", readSc, want)
	}
	if uiSc != want {
		t.Fatalf("UI.sc = %p, want %p", uiSc, want)
	}
	if mountSc != want {
		t.Fatalf("Mount.sc = %p, want %p", mountSc, want)
	}
	if node == nil || node.seenLCSc != want {
		t.Fatalf("Layout.sc = %p, want %p", node.seenLCSc, want)
	}
	if node.seenPCSc != want {
		t.Fatalf("Paint.sc = %p, want %p", node.seenPCSc, want)
	}
}

func TestProbesLeaveZeroActiveScopes(t *testing.T) {
	// Not t.Parallel: verifies closed Probes on short-lived goroutines add zero
	// permanent entries to the active scope table.
	before := reactive.ActiveScopeCount()
	const n = 16
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			s := State(1)
			p := NewProbe(Component(func(b Build) Widget {
				b.Effect(func(r Read) Cleanup {
					_ = r.Get(s)
					return nil
				})
				return Empty()
			}), Sz(40, 40))
			p.Frame()
			reactive.Set(s, 2)
			p.Frame()
			p.Close()
		}()
	}
	wg.Wait()
	if got := reactive.ActiveScopeCount(); got != before {
		t.Fatalf("ActiveScopeCount() after %d closed probes = %d (before=%d), leaked %d scopes", n, got, before, got-before)
	}
}

func TestFastGoidActiveOnlyScopesAndUnexportedAmbientEnvContract(t *testing.T) {
	// Other root tests may have attached standalone worlds. Run the global
	// zero-count assertion in a fresh process when there are existing bindings.
	if reactive.ActiveScopeCount() != 0 && os.Getenv("GGUI_SCOPE_TEST") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), "GGUI_SCOPE_TEST=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return
	}
	switch runtime.GOARCH {
	case "amd64", "arm64", "386", "arm", "wasm":
		if !goid.Fast() {
			t.Fatal("goroutine ID verification failed")
		}
	}
	var wg sync.WaitGroup
	for range 64 {
		wg.Go(func() { leave := reactive.EnterLayout(); leave() })
	}
	wg.Wait()
	if n := reactive.ActiveScopeCount(); n != 0 {
		t.Fatalf("%d scopes remain active", n)
	}

	// Keep assembly and unsafe confined to the verified goid package.
	entries, err := os.ReadDir(filepath.Join("internal", "reactive"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, ent := range entries {
		name := ent.Name()
		if strings.HasSuffix(name, ".s") {
			t.Fatalf("unexpected assembly file in internal/reactive: %s", name)
		}
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join("internal", "reactive", name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			if path == "unsafe" {
				t.Fatalf("internal/reactive/%s imports forbidden package %q", name, path)
			}
		}
	}

	// ggui.CurrentEnv, ggui.UseEnv, ggui.SetEnv must NOT be exported package functions.
	forbidden := map[string]bool{
		"CurrentEnv": true,
		"UseEnv":     true,
		"SetEnv":     true,
	}
	rootEntries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, ent := range rootEntries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			if forbidden[fn.Name.Name] {
				t.Fatalf("package ggui still exports ambient Env function %s in %s", fn.Name.Name, name)
			}
		}
	}
}

func TestTurnAllocs(t *testing.T) {
	s := State(0)
	i := 0
	if n := testing.AllocsPerRun(100, func() {
		i++
		withUI(nil, nil, func(u UI) { u.Set(s, i) })
		withRead(Env{}, true, func(r Read) int { return r.Get(s) })
	}); n != 0 {
		t.Fatalf("UI.Set and Read.Get allocated %g times per turn", n)
	}
}

func TestDerivedTurnAllocs(t *testing.T) {
	s := State(0)
	d := Derived(func(r Read) int { return r.Get(s) + 1 })
	i := 0
	if n := testing.AllocsPerRun(100, func() {
		i++
		reactive.Set(s, i)
		if reactive.Get(d) != i+1 {
			t.Fatal("stale derived value")
		}
	}); n != 0 {
		t.Fatalf("Derived recomputation allocated %g times per turn", n)
	}
}

func TestTurnGenerationReuse(t *testing.T) {
	rt := reactive.NewRuntime()
	var old turnToken
	for range 2 {
		dispose := rt.Root(func() {
			var stack [81]turnToken // 16 scope cells, 64 fallback cells and overflow
			for i := range stack {
				stack[i] = newTurnToken()
				if old.cell != nil && old.cell.Load() == old.gen {
					t.Fatal("expired generation revived")
				}
			}
			old.expire()
			for i := len(stack) - 1; i >= 0; i-- {
				stack[i].mustValid("Read")
				stack[i].expire()
			}
			old = stack[0]
		})
		dispose()
	}
}

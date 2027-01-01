package ggui

import (
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
)

func TestRoleOfInThreadsProvideEnvToComponentSetup(t *testing.T) {
	t.Parallel()

	k1 := NewEnvKey[int]("component-int")
	k2 := NewEnvKey[string]("component-string")
	role := NewRole[string]()

	var got1 int
	var got2 string
	w := Provide(k1, 42,
		Provide(k2, "hello",
			Component(func(Build) Widget {
				got1, _ = currentEnv().Get(k1)
				got2, _ = currentEnv().Get(k2)
				return WithRole(role, "found", Empty())
			}),
		),
	)

	p := NewProbe(Empty(), Sz(100, 100))
	defer p.Close()
	p.Frame()

	reactive.WithOwner(p.owner, func() {
		gotRole, ok := RoleOfIn(role, w, Env{})
		if !ok || gotRole != "found" {
			t.Fatalf("RoleOfIn = (%q, %v), want (\"found\", true)", gotRole, ok)
		}
	})
	if got1 != 42 || got2 != "hello" {
		t.Fatalf("Component setup saw (%d, %q), want (42, \"hello\")", got1, got2)
	}

	// RoleOf delegates via CurrentEnv() and also threads Provide env.
	var got3 int
	w2 := Provide(k1, 99, Component(func(Build) Widget {
		got3, _ = currentEnv().Get(k1)
		return WithRole(role, "via-roleof", Empty())
	}))
	gotRole2, ok := RoleOf(role, w2)
	if !ok || gotRole2 != "via-roleof" {
		t.Fatalf("RoleOf = (%q, %v), want (\"via-roleof\", true)", gotRole2, ok)
	}
	if got3 != 99 {
		t.Fatalf("RoleOf Component setup saw %d, want 99", got3)
	}
}

func TestBareComponentLayoutAndRoleOfDisposeEphemeralRuntime(t *testing.T) {
	t.Parallel()

	role := NewRole[int]()
	cleanups := 0
	setupRuns := 0

	comp := Component(func(Build) Widget {
		setupRuns++
		reactive.OnCleanup(func() { cleanups++ })
		_ = Derived(func(Read) int { return 7 })
		return WithRole(role, 123, sized(30, 15))
	})

	// Bare RoleOf outside any Probe/Window/Root mounts in an ephemeral runtime
	// and disposes it immediately so nothing leaks in liveTracker.
	gotRole, ok := RoleOf(role, comp)
	if !ok || gotRole != 123 {
		t.Fatalf("bare RoleOf = (%d, %v), want (123, true)", gotRole, ok)
	}
	if setupRuns != 1 || cleanups != 1 {
		t.Fatalf("after bare RoleOf: setupRuns=%d cleanups=%d, want 1 and 1", setupRuns, cleanups)
	}

	// Bare Layout outside any Probe/Window/Root also disposes its ephemeral runtime.
	gotSize := comp.Layout(Loose(Sz(100, 100)), Env{})
	if gotSize != Sz(30, 15) {
		t.Fatalf("bare Layout size = %v, want 30x15", gotSize)
	}
	if setupRuns != 2 || cleanups != 2 {
		t.Fatalf("after bare Layout: setupRuns=%d cleanups=%d, want 2 and 2", setupRuns, cleanups)
	}

	// Subsequent bare Layout reuses the built child without creating another runtime.
	gotSize2 := comp.Layout(Loose(Sz(100, 100)), Env{})
	if gotSize2 != Sz(30, 15) {
		t.Fatalf("second bare Layout size = %v, want 30x15", gotSize2)
	}
	if setupRuns != 2 || cleanups != 2 {
		t.Fatalf("after second bare Layout: setupRuns=%d cleanups=%d, want 2 and 2", setupRuns, cleanups)
	}

	// Bare If Layout also measures properly and disposes its ephemeral runtime.
	ifCleanups := 0
	ifW := If(Const(true), func() Widget {
		reactive.OnCleanup(func() { ifCleanups++ })
		return sized(45, 25)
	})
	ifSize := ifW.Layout(Loose(Sz(100, 100)), Env{})
	if ifSize != Sz(45, 25) {
		t.Fatalf("bare If Layout size = %v, want 45x25", ifSize)
	}
	if ifCleanups != 1 {
		t.Fatalf("bare If ephemeral cleanups = %d, want 1", ifCleanups)
	}

	// Mounting the previously bare-laid-out Component in a real ProbeApp mounts
	// under the Probe's owner and cleans up cleanly on AssertCleanClose.
	p := ProbeWidget(comp, Sz(100, 100))
	if sz := p.Frame(); sz != Sz(30, 15) {
		t.Fatalf("ProbeWidget Frame size = %v, want 30x15", sz)
	}
	if setupRuns != 3 || cleanups != 2 {
		t.Fatalf("while mounted in Probe: setupRuns=%d cleanups=%d, want 3 and 2", setupRuns, cleanups)
	}
	p.AssertCleanClose(t)
	if cleanups != 3 {
		t.Fatalf("after Probe close: cleanups=%d, want 3", cleanups)
	}
}

func TestComponentViewReactiveIfRemountAfterOwnerDispose(t *testing.T) {
	t.Parallel()

	count := State(1)
	show := State(true)
	remountKey := State("a")

	compSetups, compCleanups := 0, 0
	comp := Component(func(Build) Widget {
		compSetups++
		reactive.OnCleanup(func() { compCleanups++ })
		return View(count, func(n int) Widget { return sized(float64(n*10), 10) })
	})

	viewW := View(count, func(n int) Widget { return sized(float64(n*5), 10) })
	reactiveW := Reactive(func() Widget { return sized(float64(reactive.Get(count)*3), 10) })
	ifW := If(show, func() Widget { return sized(40, 10) }).Else(func() Widget { return sized(12, 10) })
	remountW := Remount(remountKey, func(_ Build, k string) Widget { return sized(float64(len(k)*10), 10) })

	root := column(comp, viewW, reactiveW, ifW, remountW)

	// First mount lifecycle (e.g. overlay opens).
	p1 := ProbeWidget(root, Sz(500, 500))
	if sz := p1.Frame(); sz != Sz(40, 50) {
		t.Fatalf("mount1 initial size = %v, want 40x50", sz)
	}
	reactive.Set(count, 2)
	reactive.Set(show, false)
	reactive.Set(remountKey, "bbb")
	if sz := p1.Frame(); sz != Sz(30, 50) {
		t.Fatalf("mount1 updated size = %v, want 30x50", sz)
	}
	if compSetups != 1 || compCleanups != 0 {
		t.Fatalf("mount1 counts: setups=%d cleanups=%d, want 1 and 0", compSetups, compCleanups)
	}

	// Dispose first owner (e.g. overlay closes).
	p1.AssertCleanClose(t)
	if compCleanups != 1 {
		t.Fatalf("after mount1 close: compCleanups=%d, want 1", compCleanups)
	}

	// Mutate signals while unmounted.
	reactive.Set(count, 6) // comp=60, view=30, reactive=18
	reactive.Set(show, true)
	reactive.Set(remountKey, "dddd") // 40

	// Second mount lifecycle (e.g. overlay reopens with the exact same widgets).
	p2 := ProbeWidget(root, Sz(500, 500))
	if sz := p2.Frame(); sz != Sz(60, 50) {
		t.Fatalf("mount2 initial size = %v, want 60x50", sz)
	}
	if compSetups != 2 {
		t.Fatalf("mount2 compSetups = %d, want 2", compSetups)
	}

	// Signal updates AFTER remount must still drive every rebuilt boundary.
	reactive.Set(count, 8) // comp=80, view=40, reactive=24
	if sz := p2.Frame(); sz != Sz(80, 50) {
		t.Fatalf("mount2 after count=8 size = %v, want 80x50", sz)
	}
	reactive.Set(show, false)
	reactive.Set(remountKey, "eeeeeeeee") // 90
	if sz := p2.Frame(); sz != Sz(90, 50) {
		t.Fatalf("mount2 after remountKey update size = %v, want 90x50", sz)
	}

	p2.AssertCleanClose(t)
	if compCleanups != 2 {
		t.Fatalf("after mount2 close: compCleanups=%d, want 2", compCleanups)
	}
}

// laidLeaf notes whether it was laid out.
type laidLeaf struct {
	*block
	laid bool
}

func (l *laidLeaf) Layout(c Constraints, env Env) Size {
	l.laid = true
	return l.block.Layout(c, env)
}

// A component measured without an owner, as a row that a list measures while
// it paints, is mounted again under the first owner there is. The child of
// that mount is laid out, however often the one before it was measured.
func TestComponentMountedUnderAnOwnerLaysOutItsNewChild(t *testing.T) {
	t.Parallel()

	leaf := func() Widget { return &laidLeaf{block: sized(30, 15)} }
	for name, w := range map[string]*ComponentWidget{
		"Component": Component(func(Build) Widget { return leaf() }),
		"Reactive":  Reactive(leaf),
	} {
		t.Run(name, func(t *testing.T) {
			cons := Loose(Sz(100, 100))
			w.Layout(cons, Env{})
			w.Layout(cons, Env{})
			bare := w.child

			p := NewProbe(Empty(), Sz(100, 100))
			defer p.Close()
			p.Frame()
			reactive.WithOwner(p.owner, func() { w.Layout(cons, Env{}) })
			if w.child == bare {
				t.Fatal("the component was not mounted again")
			}
			if !w.child.(*laidLeaf).laid {
				t.Error("the child of the second mount was not laid out")
			}
		})
	}
}

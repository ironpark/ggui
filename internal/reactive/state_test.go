package reactive

import (
	"slices"
	"testing"
	"time"
)

// counter observes r and counts the runs, for a test asking whether a write
// reached a reader. It is disposed when the test ends.
func counter[T any](t *testing.T, rt *Runtime, r Readable[T]) *int {
	t.Helper()
	runs := 0
	dispose := rt.Root(func() {
		Observe(func() { Get(r); runs++ })
	})
	t.Cleanup(dispose)
	runs = 0
	return &runs
}

func TestEqualWriteNotifiesNoOne(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(3)
	runs := counter(t, rt, s)
	state, layout := StateGen(), LayoutGen()
	Set(s, 3)
	rt.Flush()
	if *runs != 0 || StateGen() != state || LayoutGen() != layout {
		t.Fatalf("an equal write ran the reader %d times and moved the generations", *runs)
	}
	Set(s, 4)
	rt.Flush()
	if *runs != 1 || StateGen() == state || LayoutGen() == layout {
		t.Fatalf("a new value ran the reader %d times, want 1, and must advance both generations", *runs)
	}
}

// point declares its own equality, which Set prefers to ==.
type point struct {
	x, y int
	tags []string // makes point incomparable
}

func (p point) Equal(q point) bool { return p.x == q.x && p.y == q.y }

// ref is a pointer type declaring equality, to exercise the nil receiver.
type ref struct{ id int }

func (n *ref) Equal(o *ref) bool { return o != nil && n.id == o.id }

// shape is an interface that declares equality over itself.
type shape interface{ Equal(shape) bool }

type square int

func (s square) Equal(o shape) bool { q, ok := o.(square); return ok && q == s }

func TestSetDropsWritesTheTypeCallsEqual(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	p := State(point{1, 2, nil})
	pRuns := counter(t, rt, p)
	Set(p, point{1, 2, []string{"ignored by Equal"}})
	rt.Flush()
	if *pRuns != 0 {
		t.Fatal("a write its type's Equal accepts notified the reader")
	}

	at := time.Unix(100, 0)
	when := State(at.UTC())
	whenRuns := counter(t, rt, when)
	Set(when, at.In(time.FixedZone("X", 3600)))
	rt.Flush()
	if *whenRuns != 0 {
		t.Fatal("the same instant in another zone notified the reader")
	}

	n := State[*ref](nil)
	nRuns := counter(t, rt, n)
	Set(n, nil)
	rt.Flush()
	if *nRuns != 0 {
		t.Fatal("writing nil over nil notified the reader")
	}
	Set(n, &ref{1})
	Set(n, &ref{1})
	rt.Flush()
	if *nRuns != 1 {
		t.Fatalf("nil then two equal nodes ran the reader %d times, want 1", *nRuns)
	}

	sh := State[shape](nil)
	shRuns := counter(t, rt, sh)
	Set(sh, nil)
	Set[shape](sh, square(2))
	Set[shape](sh, square(2))
	rt.Flush()
	if *shRuns != 1 {
		t.Fatalf("an interface with Equal ran its reader %d times for nil, 2, 2; want 1", *shRuns)
	}
}

func TestIncomparableAndInterfaceValuesNotifyEveryWrite(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	list := State([]int{1})
	listRuns := counter(t, rt, list)
	Set(list, []int{1})
	rt.Flush()
	if *listRuns != 1 {
		t.Fatalf("an equal slice ran the reader %d times, want 1: slices have no equality", *listRuns)
	}

	// == on an interface panics for a dynamic value that is not comparable,
	// so an interface-typed state never compares.
	v := State[any](1)
	vRuns := counter(t, rt, v)
	Set(v, 1)
	Set[any](v, []int{1})
	Set[any](v, []int{1})
	rt.Flush()
	if *vRuns != 1 || Peek(v) == nil {
		t.Fatalf("interface writes ran the reader %d times, want once per flush", *vRuns)
	}
}

func TestWithEqualReplacesTheRedundantWriteTest(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	near := func(a, b float64) bool { return a-b < 0.5 && b-a < 0.5 }
	s := State(1.0).WithEqual(near)
	runs := counter(t, rt, s)
	Set(s, 1.2)
	rt.Flush()
	if *runs != 0 || Peek(s) != 1.0 {
		t.Fatalf("a write within tolerance ran %d times and stored %v", *runs, Peek(s))
	}
	s.WithEqual(nil)
	Set(s, 1.0)
	rt.Flush()
	if *runs != 1 {
		t.Fatalf("with no equality an equal write ran the reader %d times, want 1", *runs)
	}
}

func TestUpdateHelpersWriteThroughWritable(t *testing.T) {
	t.Parallel()
	on := State(false)
	Toggle(on)
	if !Peek(on) {
		t.Fatal("Toggle left false")
	}
	n := State(1.5)
	Add(n, 2)
	if Peek(n) != 3.5 {
		t.Fatalf("Add gave %v, want 3.5", Peek(n))
	}
	s := State("a")
	Update(s, func(v string) string { return v + "b" })
	if Peek(s) != "ab" {
		t.Fatalf("Update gave %q, want %q", Peek(s), "ab")
	}
}

// Append copies, so the old value a reader holds keeps its contents even
// when its backing array had room for the new items.
func TestAppendAndRemoveMakeNewSlices(t *testing.T) {
	t.Parallel()
	backing := make([]int, 2, 8)
	old := backing[:2]
	items := State(old)
	Append(items, 7, 8)
	if got := Peek(items); !slices.Equal(got, []int{0, 0, 7, 8}) {
		t.Fatalf("Append gave %v, want [0 0 7 8]", got)
	}
	if backing[:4][2] != 0 {
		t.Fatal("Append wrote into the old value's backing array")
	}

	cur := Peek(items)
	gen := StateGen()
	Remove(items, func(v int) bool { return v > 100 })
	if StateGen() != gen {
		t.Fatal("Remove matching nothing wrote the state")
	}
	Remove(items, func(v int) bool { return v == 0 })
	if got := Peek(items); !slices.Equal(got, []int{7, 8}) {
		t.Fatalf("Remove gave %v, want [7 8]", got)
	}
	if !slices.Equal(cur, []int{0, 0, 7, 8}) {
		t.Fatalf("Remove changed the old value to %v", cur)
	}
}

type form struct {
	Name string
	Age  int
}

func TestLensAndFieldReadAndWriteOnePart(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	f := State(form{Name: "ann", Age: 30})
	name := f.Lens(func(v form) string { return v.Name }, func(v form, n string) form { v.Name = n; return v })
	age := f.Field(func(v *form) *int { return &v.Age })

	var seen []string
	dispose := rt.Root(func() {
		Observe(func() { seen = append(seen, Get(name)) })
	})
	defer dispose()

	Set(name, "bob")
	age.update(func(a int) int { return a + 1 })
	rt.Flush()
	if got := Peek(f); got != (form{"bob", 31}) {
		t.Fatalf("the whole is %+v, want {bob 31}", got)
	}
	if !slices.Equal(seen, []string{"ann", "bob"}) {
		t.Fatalf("a reader of the lens saw %v, want [ann bob]", seen)
	}
	name.update(func(n string) string { return n + "!" })
	Set(age, 5)
	if got := Peek(f); got != (form{"bob!", 5}) {
		t.Fatalf("after Update and Set the whole is %+v, want {bob! 5}", got)
	}
	if GetAny(name) != "bob!" || GetAny(age) != 5 {
		t.Fatalf("GetAny read %v and %v", GetAny(name), GetAny(age))
	}
	var _ Writable[int] = age
}

func TestGetAnyAndConstReadTheValue(t *testing.T) {
	t.Parallel()
	s := State(2)
	d := s.Map(func(v int) string { return string(rune('a' + v)) })
	defer d.Dispose()
	c := Const([]int{1, 2})
	for name, tc := range map[string]struct {
		r    AnyReader
		want any
	}{
		"state":   {s, 2},
		"derived": {d, "c"},
	} {
		if got := GetAny(tc.r); got != tc.want {
			t.Errorf("%s: GetAny = %v, want %v", name, got, tc.want)
		}
	}
	if got := Get(c); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("Const.Get = %v, want [1 2]", got)
	}
	if got, ok := c.(AnyReader); !ok || !slices.Equal(GetAny(got).([]int), []int{1, 2}) {
		t.Fatal("Const is not an AnyReader of its value")
	}
}

type bucketInt int

func (a bucketInt) Equal(b bucketInt) bool { return a/10 == b/10 }

type plainNamedInt int

func TestComparableEqualFastPathsAndCache(t *testing.T) {
	// Named primitive with Equal method must NOT use built-in int == fast path.
	eqBucket := ComparableEqual[bucketInt]()
	if eqBucket == nil || !eqBucket(12, 19) || eqBucket(12, 20) {
		t.Fatal("named int with Equal did not use its Equal method")
	}

	// Named primitive without Equal uses safeComparable equality and caches it.
	eqPlain := ComparableEqual[plainNamedInt]()
	if eqPlain == nil || !eqPlain(5, 5) || eqPlain(5, 6) {
		t.Fatal("named int without Equal failed equality check")
	}

	// Built-in primitives work with zero allocations on lookup and invocation.
	eqInt := ComparableEqual[int]()
	eqStr := ComparableEqual[string]()
	eqF64 := ComparableEqual[float64]()
	eqBool := ComparableEqual[bool]()
	if !eqInt(7, 7) || eqInt(7, 8) || !eqStr("a", "a") || eqStr("a", "b") || !eqF64(1.5, 1.5) || eqF64(1.5, 2.5) || !eqBool(true, true) || eqBool(true, false) {
		t.Fatal("built-in primitive ComparableEqual returned wrong result")
	}
	if allocs := testing.AllocsPerRun(50, func() {
		f := ComparableEqual[string]()
		if !f("hello", "hello") {
			t.Fatal("expected equal")
		}
	}); allocs != 0 {
		t.Fatalf("ComparableEqual[string] + call allocated %v times, want 0", allocs)
	}

	// Non-comparable types cache nil cleanly (call twice: miss then cache hit).
	if first, second := ComparableEqual[[]int](), ComparableEqual[[]int](); first != nil || second != nil {
		t.Fatal("ComparableEqual[[]int] should return nil")
	}
	if first, second := ComparableEqual[any](), ComparableEqual[any](); first != nil || second != nil {
		t.Fatal("ComparableEqual[any] should return nil")
	}
}

func TestDerivedCreationSingleAlloc(t *testing.T) {
	if Debug {
		t.Skip("ggui_debug records caller origin strings on Derived creation")
	}
	s := State(1)
	fn := func() int { return Get(s) * 2 }
	// Warm up any one-time caches.
	_ = Derived(fn)
	if allocs := testing.AllocsPerRun(50, func() {
		_ = Derived(fn)
	}); allocs != 1 {
		t.Fatalf("Derived(fn) allocated %v times, want 1", allocs)
	}
}

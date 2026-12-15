package apitest_test

import (
	"bytes"
	"errors"
	"log"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
)

// A remembered value outlives the rebuilds of the View that asked for it,
// and of a View its parent rebuilt, and goes once no build asks for it.
func TestRememberKeepsValuesAcrossRebuilds(t *testing.T) {
	page, keys := ggui.State(0), ggui.State([]string{"a", "b"})
	made := map[string]int{}
	disposed := map[string]int{}
	values := map[string]*ggui.StateValue[string]{}
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(page, func(int) ggui.Widget {
			// The form is made again with every page, and asks again.
			return ggui.View(keys, func(ks []string) ggui.Widget {
				for _, k := range ks {
					values[k] = ggui.Remember(k, func() *ggui.StateValue[string] {
						made[k]++
						reactive.OnCleanup(func() { disposed[k]++ })
						return ggui.State(k)
					})
				}
				return widget.EmptyBox()
			})
		})
	}, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	reactive.Set(values["a"], "edited")

	reactive.Set(keys, []string{"a", "b"}) // equal: no rebuild
	reactive.Set(keys, []string{"b", "a"})
	p.Frame()
	reactive.Set(page, 1)
	p.Frame()
	if made["a"] != 1 || made["b"] != 1 {
		t.Fatalf("made %v, want each once", made)
	}
	if got := reactive.Peek(values["a"]); got != "edited" {
		t.Fatalf("a holds %q after rebuilds, want the edit", got)
	}
	reactive.Set(keys, []string{"b"})
	p.Frame()
	if disposed["a"] != 1 || disposed["b"] != 0 {
		t.Fatalf("disposed %v, want a once and b not", disposed)
	}
	reactive.Set(keys, []string{"a", "b"})
	p.Frame()
	if made["a"] != 2 || reactive.Peek(values["a"]) != "a" {
		t.Fatalf("a came back as %q after %d makes, want a fresh one", reactive.Peek(values["a"]), made["a"])
	}
}

// Keys belong to their Component, together with the type of the value, and
// a Component's values go when it does.
func TestRememberScopesByComponentAndType(t *testing.T) {
	show := ggui.State(true)
	var ints [2]*ggui.StateValue[int]
	var str *ggui.StateValue[string]
	gone := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		cell := func(i int) ggui.Widget {
			return ggui.Component(func(ggui.Build) ggui.Widget {
				ints[i] = ggui.Remember("k", func() *ggui.StateValue[int] {
					reactive.OnCleanup(func() { gone++ })
					return ggui.State(i)
				})
				if i == 0 {
					str = ggui.Remember("k", func() *ggui.StateValue[string] { return ggui.State("s") })
				}
				return widget.EmptyBox()
			})
		}
		return widget.Column(cell(0), ggui.If(show, func() ggui.Widget { return cell(1) }))
	}, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	if ints[0] == ints[1] || reactive.Peek(ints[1]) != 1 || reactive.Peek(str) != "s" {
		t.Fatal("components shared a key, or one key gave one value for two types")
	}
	reactive.Set(show, false)
	p.Frame()
	if gone != 1 {
		t.Fatalf("%d values went with their component, want 1", gone)
	}
}

// Outside every builder Remember makes a value each time.
func TestRememberOutsideABuilder(t *testing.T) {
	a := ggui.Remember(1, func() *int { return new(int) })
	b := ggui.Remember(1, func() *int { return new(int) })
	if a == b {
		t.Fatal("remembered with no builder around")
	}
}

// A text input bound to a Draft shows the model until edited, commits on
// Enter, keeps a refused edit with its error, and drops an edit on Escape.
func TestTextInputCommitsAndRevertsADraft(t *testing.T) {
	saved := ggui.State("ada")
	commits := 0
	d := ggui.Draft[string](saved, func(v string) error {
		commits++
		if v == "" {
			return errors.New("a name is required")
		}
		reactive.Set(saved, v)
		return nil
	})
	input := widget.TextInput(d)
	p := ggui.NewProbe(input, ggui.Sz(200, 30))
	defer p.Close()
	escape := ggui.KeyEvent{Kind: ggui.KeyPress, Key: ggui.KeyEscape}
	p.Click(ggui.Pt(10, 10))
	p.Key("end")
	p.Text("!")
	if reactive.Peek(saved) != "ada" || reactive.Peek(d) != "ada!" || !reactive.Peek(d.Dirty()) {
		t.Fatalf("while typing: saved %q, draft %q", reactive.Peek(saved), reactive.Peek(d))
	}
	p.Key("enter")
	if reactive.Peek(saved) != "ada!" || reactive.Peek(d.Dirty()) || commits != 1 {
		t.Fatalf("after Enter: saved %q, dirty %v, %d commits", reactive.Peek(saved), reactive.Peek(d.Dirty()), commits)
	}

	p.Key("cmd+a", "backspace", "enter")
	if reactive.Peek(d.Error()) != "a name is required" || reactive.Peek(d) != "" || reactive.Peek(saved) != "ada!" {
		t.Fatalf("refused: error %q, draft %q, saved %q", reactive.Peek(d.Error()), reactive.Peek(d), reactive.Peek(saved))
	}
	p.Key("escape")
	if reactive.Peek(d) != "ada!" || reactive.Peek(d.Error()) != "" || !input.ConsumesKey(escape) {
		t.Fatalf("after Escape: draft %q, error %q, Escape kept %v", reactive.Peek(d), reactive.Peek(d.Error()), input.ConsumesKey(escape))
	}
	p.Key("escape")
	if input.ConsumesKey(escape) {
		t.Fatal("Escape on a clean field stayed with it, so a dialog around it would not close")
	}

	// The model changing under a clean draft shows through.
	reactive.Set(saved, "grace")
	p.Frame()
	if reactive.Peek(d) != "grace" {
		t.Fatalf("draft %q after the model changed, want grace", reactive.Peek(d))
	}
}

type storeModel struct{ title string }

// SelectBind hands a control's edit to the model as an Update.
func TestSelectBindWritesThroughUpdate(t *testing.T) {
	store := ggui.NewStore(storeModel{title: "a"})
	b := ggui.SelectBind(store, func(m *storeModel) string { return m.title }, func(m *storeModel, v string) { m.title = v })
	reactive.Set(b, "z")
	if store.Model().title != "z" || reactive.Peek(b) != "z" {
		t.Fatalf("model %q, binding %q", store.Model().title, reactive.Peek(b))
	}
	ggui.RunAction(ggui.StoreAction(store, func(m *storeModel) { m.title = "w" }))
	if reactive.Peek(b) != "w" {
		t.Fatalf("after Action: %q", reactive.Peek(b))
	}
}

// A debug build reports a model changed with nothing published, once, and
// stays quiet about one changed through Update. The frame is what checks.
func TestStoreReportsAChangeLeftUnpublished(t *testing.T) {
	if !reactive.Debug {
		t.Skip("only a ggui_debug build checks a store")
	}
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	store := ggui.NewStore(storeModel{title: "a"})
	title := ggui.Select(store, func(m *storeModel) string { return m.title })
	p := ggui.ProbeBuilder(func() ggui.Widget { return widget.TextOf(title) }, ggui.Sz(100, 20))
	defer p.Close()
	p.Frame()
	reactive.Edit(store, func(m *storeModel) { m.title = "b" })
	p.Frame()
	if out.Len() != 0 {
		t.Fatalf("reported a published change:\n%s", out.String())
	}
	store.Model().title = "c"
	p.Frame()
	p.Frame()
	if n := strings.Count(out.String(), "changed without being published"); n != 1 {
		t.Fatalf("logged %d reports, want 1:\n%s", n, out.String())
	}
	if !strings.Contains(out.String(), "reactivity_test.go") {
		t.Errorf("the report does not name the Select:\n%s", out.String())
	}
}

func TestSignalGetSet(t *testing.T) {
	t.Parallel()
	s := ggui.State(1)
	if got := reactive.Get(s); got != 1 {
		t.Fatalf("Get() = %d, want 1", got)
	}
	reactive.Update(s, func(n int) int { return n + 41 })
	if got := reactive.Get(s); got != 42 {
		t.Fatalf("Get() = %d, want 42", got)
	}
}

func TestEffectRerunsOnChange(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State("a")
	var seen []string
	dispose := rt.Root(func() {
		reactive.Observe(func() { seen = append(seen, reactive.Get(s)) })
	})
	defer dispose()

	if len(seen) != 1 || seen[0] != "a" {
		t.Fatalf("effect did not run once on registration: %v", seen)
	}

	reactive.Set(s, "b")
	rt.Flush()
	rt.FlushUsers(nil)
	if len(seen) != 2 || seen[1] != "b" {
		t.Fatalf("effect did not re-run after Set: %v", seen)
	}

	// A flush with nothing dirty must not re-run the effect.
	rt.Flush()
	rt.FlushUsers(nil)
	if len(seen) != 2 {
		t.Fatalf("effect re-ran while clean: %v", seen)
	}
}

func TestIdleEffectFlushDoesNotAllocate(t *testing.T) {
	rt := reactive.NewRuntime()
	s := ggui.State(0)
	dispose := rt.Root(func() {
		for range 100 {
			reactive.Observe(func() { reactive.Get(s) })
		}
	})
	defer dispose()
	if !rt.Flush() {
		t.Fatal("initial flush did not settle")
	}
	if got := testing.AllocsPerRun(100, func() { rt.Flush() }); got != 0 {
		t.Fatalf("idle flush allocated %g times", got)
	}
}

func TestEffectFlushIncludesCleanupWrites(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	trigger, result := ggui.State(0), ggui.State(0)
	var seen []int
	dispose := rt.Root(func() {
		// The observer has already run when a later effect's cleanup
		// writes, so settling requires another pass in creation order.
		reactive.Observe(func() { seen = append(seen, reactive.Get(result)) })
		reactive.Observe(func() {
			reactive.Get(trigger)
			reactive.OnCleanup(func() { reactive.Set(result, reactive.Peek(trigger)) })
		})
	})
	defer dispose()
	rt.Flush()
	rt.FlushUsers(nil)
	for _, v := range []int{1, 2} {
		reactive.Set(trigger, v)
		if !rt.Flush() {
			t.Fatal("cleanup write did not settle")
		}
		rt.Flush()
		rt.FlushUsers(nil)
	}
	if !slices.Equal(seen, []int{0, 1, 2}) {
		t.Fatalf("observer saw %v, want [0 1 2]", seen)
	}
}

func TestEffectFlushIncludesWritesAfterNestedFlush(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	trigger, before, after := ggui.State(0), ggui.State(0), ggui.State(0)
	var seenBefore, seenAfter []int
	dispose := rt.Root(func() {
		reactive.Observe(func() { seenBefore = append(seenBefore, reactive.Get(before)) })
		reactive.Observe(func() { seenAfter = append(seenAfter, reactive.Get(after)) })
		reactive.Observe(func() {
			if v := reactive.Get(trigger); v != 0 {
				reactive.Set(before, v)
				if !rt.Flush() {
					t.Fatal("nested flush did not settle")
				}
				reactive.Set(after, v)
			}
		})
	})
	defer dispose()
	rt.Flush()
	rt.FlushUsers(nil)
	reactive.Set(trigger, 1)
	if !rt.Flush() {
		t.Fatal("outer flush did not settle")
	}
	if !slices.Equal(seenBefore, []int{0, 1}) || !slices.Equal(seenAfter, []int{0, 1}) {
		t.Fatalf("observers saw %v and %v, want [0 1] each", seenBefore, seenAfter)
	}
}

func TestEffectCycleIsNotRecordedAsSettled(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := ggui.State(0)
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Set(n, reactive.Get(n)+1) })
	})
	defer dispose()
	for range 2 {
		before := reactive.Peek(n)
		if rt.Flush() {
			t.Fatal("cyclic effect was considered settled")
		}
		if reactive.Peek(n) <= before {
			t.Fatal("flush skipped a cycle left pending by the previous flush")
		}
	}
}

func TestEffectDisposeStopsUpdates(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State(0)
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(s); runs++ })
	})
	dispose()

	reactive.Set(s, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 1 {
		t.Fatalf("runs = %d, want 1 after dispose", runs)
	}
}

func TestUntrackedReadDoesNotSubscribe(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State(0)
	reactive.Get(s) // outside any effect
	reactive.Set(s, 1)
	rt.Flush()
	rt.FlushUsers(nil) // must not panic on a nil subscriber
}

func TestSetSkipsEqualValue(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State(1)
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(s); runs++ })
	})
	defer dispose()

	reactive.Set(s, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 1 {
		t.Fatalf("runs = %d, want 1 after writing an equal value", runs)
	}
	reactive.Set(s, 2)
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 2 {
		t.Fatalf("runs = %d, want 2 after writing a new value", runs)
	}
}

func TestSetNotifiesForUncomparableValue(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State([]int{1})
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(s); runs++ })
	})
	defer dispose()

	reactive.Set(s, []int{1})
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 2 {
		t.Fatalf("runs = %d, want 2: slices have no default equality", runs)
	}
}

func TestWithEqualOverridesComparison(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State([]int{1}).WithEqual(slices.Equal)
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(s); runs++ })
	})
	defer dispose()

	reactive.Set(s, []int{1})
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 1 {
		t.Fatalf("runs = %d, want 1 with a custom equality", runs)
	}
}

func TestSignalMapDerivesValue(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := ggui.State(2)
	label := n.Map(func(v int) string { return strconv.Itoa(v * 10) })
	defer label.Dispose()

	if got := reactive.Get(label); got != "20" {
		t.Fatalf("Get() = %q, want %q", got, "20")
	}
	reactive.Set(n, 3)
	rt.Flush()
	rt.FlushUsers(nil)
	if got := reactive.Get(label); got != "30" {
		t.Fatalf("Get() = %q, want %q after Set", got, "30")
	}
}

func TestMemoChainSettlesInOneFlush(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := ggui.State(1)
	doubled := n.Map(func(v int) int { return v * 2 })
	defer doubled.Dispose()
	label := doubled.Map(func(v int) string { return strconv.Itoa(v) })
	defer label.Dispose()

	var seen []string
	dispose := rt.Root(func() {
		reactive.Observe(func() { seen = append(seen, reactive.Get(label)) })
	})
	defer dispose()

	reactive.Set(n, 21)
	rt.Flush()
	rt.FlushUsers(nil)
	if len(seen) != 2 || seen[1] != "42" {
		t.Fatalf("seen = %v, want the chain to settle in one flush", seen)
	}
}

func TestMemoRecomputesOnlyWhenSourceChanges(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := ggui.State(1)
	runs := 0
	m := n.Map(func(v int) int { runs++; return v % 2 })
	defer m.Dispose()

	var seen []int
	dispose := rt.Root(func() {
		reactive.Observe(func() { seen = append(seen, reactive.Get(m)) })
	})
	defer dispose()

	reactive.Set(n, 3) // different source, same result: the reader must not re-run
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 2 {
		t.Fatalf("runs = %d, want 2 recomputes", runs)
	}
	if len(seen) != 1 {
		t.Fatalf("seen = %v, want the reader left alone for an unchanged result", seen)
	}
}

func TestMemoDisposeStopsRecomputation(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := ggui.State(1)
	m := n.Map(func(v int) int { return v + 1 })
	reactive.Get(m)
	m.Dispose()

	reactive.Set(n, 10)
	rt.Flush()
	rt.FlushUsers(nil)
	if got := reactive.Get(m); got != 2 {
		t.Fatalf("Get() = %d, want the last value 2 after Dispose", got)
	}
}

func TestToggleAndAdd(t *testing.T) {
	t.Parallel()
	on := ggui.State(false)
	n := ggui.State(1.5)
	reactive.Toggle(on)
	reactive.Add(n, 2)
	if !reactive.Get(on) || reactive.Get(n) != 3.5 {
		t.Fatalf("on = %v, n = %v; want true, 3.5", reactive.Get(on), reactive.Get(n))
	}
}

func TestCombineDerivesFromTwoSources(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	a := ggui.State(2)
	b := ggui.State("x")
	joined := ggui.Combine(a, b, func(n int, s string) string { return strings.Repeat(s, n) })
	defer joined.Dispose()

	if got := reactive.Get(joined); got != "xx" {
		t.Fatalf("Get() = %q, want %q", got, "xx")
	}
	reactive.Set(b, "ab")
	rt.Flush()
	rt.FlushUsers(nil)
	if got := reactive.Get(joined); got != "abab" {
		t.Fatalf("Get() = %q, want %q", got, "abab")
	}
}

func TestWatchRunsOnChange(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State(0)
	var seen []int
	dispose := rt.Root(func() { reactive.Watch(s, func(v int) { seen = append(seen, v) }) })
	rt.FlushUsers(nil)
	defer dispose()

	reactive.Set(s, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	if len(seen) != 2 || seen[0] != 0 || seen[1] != 1 {
		t.Fatalf("seen = %v, want [0 1]", seen)
	}
}

func TestSignalWritesAdvanceTheLayoutGeneration(t *testing.T) {
	t.Parallel()
	s := ggui.State(1)
	before := reactive.LayoutGen()
	reactive.Set(s, 1)
	if reactive.LayoutGen() != before {
		t.Fatal("an equal write must not request layout")
	}
	reactive.Set(s, 2)
	written := reactive.LayoutGen()
	if written == before {
		t.Fatal("a write must request layout")
	}
	ggui.Invalidate(ggui.Env{})
	if reactive.LayoutGen() == written {
		t.Fatal("Invalidate must request layout")
	}
}

func TestAppendAndRemoveOnSliceSignals(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State([]int{1, 2, 3})
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(s); runs++ })
	})
	defer dispose()
	reactive.Append(s, 4, 5)
	rt.Flush()
	rt.FlushUsers(nil)
	reactive.Remove(s, func(n int) bool { return n%2 == 0 })
	rt.Flush()
	rt.FlushUsers(nil)
	if got := reactive.Peek(s); len(got) != 3 || got[0] != 1 || got[1] != 3 || got[2] != 5 {
		t.Fatalf("slice = %v, want [1 3 5]", got)
	}
	if runs != 3 {
		t.Fatalf("effect ran %d times, want 3 (initial, append, remove)", runs)
	}
	reactive.Remove(s, func(int) bool { return false })
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 3 {
		t.Fatalf("effect ran %d times after a Remove that matched nothing, want still 3", runs)
	}
}

func TestReaderSeesNoPartialUpdate(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State(0)
	var b *ggui.DerivedValue[int]
	var seen [][2]int

	a := ggui.Derived(func(ggui.Read) int { return reactive.Get(s) * 10 })
	defer a.Dispose()
	defer rt.Root(func() {
		reactive.Watch(a, func(av int) {
			if b != nil {
				seen = append(seen, [2]int{av, reactive.Get(b)})
			}
		})
	})()
	b = ggui.Derived(func(ggui.Read) int { return reactive.Get(s) * 100 })
	defer b.Dispose()

	reactive.Set(s, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	if len(seen) != 1 || seen[0] != [2]int{10, 100} {
		t.Fatalf("watch saw %v, want one call with [10 100]", seen)
	}
}

func TestReaderSeesNoPartialUpdateThroughChain(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	s := ggui.State(0)
	var far *ggui.DerivedValue[int]
	var seen [][2]int

	a := ggui.Derived(func(ggui.Read) int { return reactive.Get(s) * 10 })
	defer a.Dispose()
	defer rt.Root(func() {
		reactive.Watch(a, func(av int) {
			if far != nil {
				seen = append(seen, [2]int{av, reactive.Get(far)})
			}
		})
	})()
	near := ggui.Derived(func(ggui.Read) int { return reactive.Get(s) * 100 })
	defer near.Dispose()
	far = near.Map(func(v int) int { return v + 1 })
	defer far.Dispose()

	reactive.Set(s, 1)
	rt.Flush()
	rt.FlushUsers(nil)
	if len(seen) != 1 || seen[0] != [2]int{10, 101} {
		t.Fatalf("watch saw %v, want one call with [10 101]", seen)
	}
}

// A memo read from outside any effect, between writes, reports the value its
// inputs imply now rather than the one the last flush left behind.
func TestMemoReadOutsideEffectIsCurrent(t *testing.T) {
	t.Parallel()
	s := ggui.State(2)
	m := ggui.Derived(func(ggui.Read) int { return reactive.Get(s) * 3 })
	defer m.Dispose()
	if got := reactive.Get(m); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
	reactive.Set(s, 5)
	if got := reactive.Get(m); got != 15 {
		t.Fatalf("got %d before flush, want 15", got)
	}
}

type form struct {
	Name string
	Age  int
}

func TestLensReadsAndWritesThrough(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	f := ggui.State(form{Name: "a", Age: 1})
	name := f.Lens(func(v form) string { return v.Name }, func(v form, s string) form { v.Name = s; return v })
	var b ggui.Binding[string] = name
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { runs++; reactive.Get(b) })
	})
	defer dispose()
	reactive.Set(b, "bb")
	rt.Flush()
	rt.FlushUsers(nil)
	if got := reactive.Peek(f); got.Name != "bb" || got.Age != 1 {
		t.Fatalf("whole = %+v", got)
	}
	if runs != 2 || reactive.Peek(b) != "bb" {
		t.Fatalf("runs = %d, peek = %q", runs, reactive.Peek(b))
	}
}

func TestTweenIsABinding(t *testing.T) {
	t.Parallel()
	var b ggui.Binding[float64] = ggui.Tween(0.0, time.Millisecond)
	reactive.Set(b, 1)
	if reactive.Peek(b) != 0 {
		t.Fatalf("tween jumped: %v", reactive.Peek(b))
	}
}

func TestWritableHelpersOnSignalsLenses(t *testing.T) {
	t.Parallel()
	state := ggui.State(form{Name: "kept", Age: 1})
	age := state.Lens(func(f form) int { return f.Age }, func(f form, v int) form { f.Age = v; return f })

	for _, w := range []ggui.Writable[int]{ggui.State(1), age} {
		reactive.Add(w, 2)
		reactive.Add(w, 3)
		if reactive.Peek(w) != 6 {
			t.Fatalf("accumulated value=%d", reactive.Peek(w))
		}
	}
	if reactive.Peek(state).Name != "kept" {
		t.Fatal("update did not use writable contract")
	}
	boolState := ggui.State(struct{ On bool }{})
	flag := boolState.Lens(func(v struct{ On bool }) bool { return v.On }, func(v struct{ On bool }, b bool) struct{ On bool } { v.On = b; return v })
	reactive.Toggle(flag)
	if !reactive.Peek(boolState).On {
		t.Fatal("toggle did not write through lens")
	}
}

func TestWritableSlicesCopyAndSkipNoopRemoval(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	type model struct {
		Items []int
		Other int
	}
	items := make([]int, 2, 8)
	items[0], items[1] = 1, 2
	state := ggui.State(model{Items: items, Other: 7})
	lens := state.Lens(func(m model) []int { return m.Items }, func(m model, v []int) model { m.Items = v; return m })
	runs := 0
	dispose := rt.Root(func() {
		reactive.Observe(func() { reactive.Get(state); runs++ })
	})
	defer dispose()
	reactive.Remove(lens, func(v int) bool { return v == 9 })
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 1 {
		t.Fatal("no-op remove notified readers")
	}
	reactive.Append(lens, 3)
	rt.Flush()
	rt.FlushUsers(nil)
	if runs != 2 || items[:3][2] != 0 {
		t.Fatal("append reused backing storage or missed notification")
	}
	reactive.Remove(lens, func(v int) bool { return v == 2 })
	rt.Flush()
	rt.FlushUsers(nil)
	got := reactive.Peek(state)
	if runs != 3 || len(got.Items) != 2 || got.Items[0] != 1 || got.Items[1] != 3 || got.Other != 7 {
		t.Fatalf("result=%+v, runs=%d", got, runs)
	}
}

func TestAnimatedBindingsAreNotWritable(t *testing.T) {
	t.Parallel()
	for _, b := range []ggui.Binding[float64]{ggui.Tween(0.0, time.Second), ggui.Spring(0.0)} {
		if _, ok := b.(ggui.Writable[float64]); ok {
			t.Fatal("animated binding must not support immediate updates")
		}
	}
}

// Field is Lens with one closure instead of two: it reads and writes through
// a pointer into a copy of the whole.
func TestFieldLensReadsAndWritesThrough(t *testing.T) {
	t.Parallel()
	type form struct {
		Name string
		Age  int
	}
	f := ggui.State(form{Name: "a", Age: 1})
	name := f.Field(func(v *form) *string { return &v.Name })

	rt := reactive.NewRuntime()
	seen := ""
	defer rt.Root(func() { reactive.Watch(name, func(s string) { seen = s }) })()
	if reactive.Get(name) != "a" || reactive.Peek(name) != "a" {
		t.Fatalf("read %q/%q, want a", reactive.Get(name), reactive.Peek(name))
	}

	reactive.Set(name, "b")
	rt.Flush()
	rt.FlushUsers(nil)
	if got := reactive.Peek(f); got.Name != "b" || got.Age != 1 {
		t.Fatalf("writing the part left the whole as %+v", got)
	}
	if seen != "b" {
		t.Fatalf("the watcher saw %q", seen)
	}

	reactive.Set(name, reactive.Peek(name)+"!")
	if got := reactive.Peek(f).Name; got != "b!" {
		t.Fatalf("Update through the field gave %q", got)
	}

	// Writing the whole is seen through the field.
	reactive.Set(f, form{Name: "c", Age: 2})
	rt.Flush()
	rt.FlushUsers(nil)
	if reactive.Peek(name) != "c" || seen != "c" {
		t.Fatalf("peek %q, watcher %q after the whole was replaced", reactive.Peek(name), seen)
	}
}

// Controlled shows the value it was built with and hands a change to set,
// which may refuse it.
func TestControlledAsksSetForAChange(t *testing.T) {
	t.Parallel()
	var asked []int
	b := ggui.Controlled(1, func(v int) { asked = append(asked, v) })
	reactive.Set(b, 2)
	if reactive.Get(b) != 1 || !slices.Equal(asked, []int{2}) {
		t.Fatalf("Get = %d, asked %v; want 1 and [2]", reactive.Get(b), asked)
	}
}

func TestDerivedIsLazyPureAndUntrackIsFresh(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	n := ggui.State(1)
	calls := 0
	m := ggui.Derived(func(ggui.Read) int { calls++; return reactive.Get(n) * 2 })
	defer m.Dispose()
	if calls != 0 {
		t.Fatal("derived evaluated at construction")
	}
	if reactive.Peek(m) != 2 || calls != 1 {
		t.Fatal("first read")
	}
	reactive.Set(n, 2)
	rt.Flush()
	if calls != 1 {
		t.Fatal("unobserved derived evaluated during flush")
	}
	if reactive.Peek(m) != 4 || calls != 2 {
		t.Fatal("untracked read was stale")
	}
	bad := ggui.Derived(func(ggui.Read) int { reactive.Set(n, 9); return 0 })
	defer bad.Dispose()
	assertPanics(t, func() { reactive.Get(bad) })
	if reactive.Get(n) != 2 {
		t.Fatal("derived changed user state")
	}
	var cycle *ggui.DerivedValue[int]
	cycle = ggui.Derived(func(ggui.Read) int { return reactive.Get(cycle) })
	defer cycle.Dispose()
	assertPanics(t, func() { reactive.Get(cycle) })
}

func assertPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	fn()
}

func TestPublicEffectMountOrderCleanupAndDispose(t *testing.T) {
	t.Parallel()
	n, shown := ggui.State(0), ggui.State(true)
	var log []string
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.If(shown, func() ggui.Widget {
			reactive.Effect(func() ggui.Cleanup {
				reactive.Get(n)
				log = append(log, "effect")
				return func() { log = append(log, "cleanup") }
			})
			return ggui.FromFuncs(func(c ggui.Constraints, env ggui.Env) ggui.Size {
				log = append(log, "layout")
				return c.Constrain(ggui.Size{})
			}, func(*ggui.Canvas, ggui.Rect) { log = append(log, "paint") })
		})
	}, ggui.Sz(20, 20))
	p.Frame()
	if !reflect.DeepEqual(log, []string{"layout", "effect", "paint"}) {
		t.Fatalf("first frame: %v", log)
	}
	log = nil
	reactive.Set(n, 1)
	reactive.Set(n, 2)
	p.Frame()
	if !slices.Equal(log, []string{"layout", "cleanup", "effect", "paint"}) && !slices.Equal(log, []string{"cleanup", "effect", "paint"}) {
		t.Fatalf("update: %v", log)
	}
	log = nil
	reactive.Set(shown, false)
	p.Frame()
	if !slices.Equal(log, []string{"cleanup"}) {
		t.Fatalf("unmount: %v", log)
	}
	p.Close()
	if !slices.Equal(log, []string{"cleanup"}) {
		t.Fatal("cleanup repeated")
	}
	assertPanics(t, func() { reactive.Effect(func() ggui.Cleanup { return nil }) })
}

func TestEffectWriteSettlesBeforePaint(t *testing.T) {
	t.Parallel()
	n := ggui.State(0)
	painted := -1
	p := ggui.ProbeBuilder(func() ggui.Widget {
		reactive.Effect(func() ggui.Cleanup {
			if reactive.Get(n) == 0 {
				reactive.Set(n, 1)
			}
			return nil
		})
		return ggui.View(n, func(v int) ggui.Widget {
			return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Size{}) }, func(*ggui.Canvas, ggui.Rect) { painted = v })
		})
	}, ggui.Sz(10, 10))
	defer p.Close()
	p.Frame()
	if painted != 1 {
		t.Fatalf("painted stale value %d", painted)
	}
}

func TestEffectDisposedBeforeFirstRunAndUntrackedCleanup(t *testing.T) {
	t.Parallel()
	trigger, other := ggui.State(0), ggui.State(0)
	runs := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		stop := reactive.Effect(func() ggui.Cleanup { t.Error("disposed effect ran"); return nil })
		stop()
		stop()
		reactive.Effect(func() ggui.Cleanup { reactive.Get(trigger); runs++; return func() { reactive.Get(other) } })
		return widget.EmptyBox()
	}, ggui.Sz(10, 10))
	defer p.Close()
	p.Frame()
	reactive.Set(trigger, 1)
	p.Frame()
	reactive.Set(other, 1)
	p.Frame()
	if runs != 2 {
		t.Fatalf("cleanup subscribed: %d", runs)
	}
}

func TestIfFactoryLifetimeAndConfiguration(t *testing.T) {
	t.Parallel()
	shown := ggui.State(false)
	created, cleaned := 0, 0
	var local *ggui.StateValue[int]
	branch := ggui.If(shown, func() ggui.Widget {
		created++
		local = ggui.State(0)
		reactive.OnCleanup(func() { cleaned++ })
		return widget.Textf("%d", local)
	})
	p := ggui.NewProbe(branch, ggui.Sz(100, 30))
	defer p.Close()
	p.Frame()
	if created != 0 {
		t.Fatal("inactive branch constructed")
	}
	reactive.Set(shown, true)
	p.Frame()
	reactive.Set(local, 9)
	p.Frame()
	if created != 1 {
		t.Fatal("branch rebuilt on local write")
	}
	reactive.Set(shown, false)
	p.Frame()
	reactive.Set(shown, true)
	p.Frame()
	if created != 2 || cleaned != 1 || reactive.Get(local) != 0 {
		t.Fatal("branch lifetime incorrect")
	}
	assertPanics(t, func() { branch.Else(func() ggui.Widget { return widget.EmptyBox() }) })
}

func TestEachPositionKeyIndexAndEmptyLifetime(t *testing.T) {
	t.Parallel()
	type item struct {
		ID    int
		Label string
	}
	source := ggui.State([]item{{1, "a"}, {2, "b"}})
	var rows []ggui.Source[item]
	created, cleaned, empty := 0, 0, 0
	keyed := widget.EachKeyed(source, func(v item) int { return v.ID }, func(b ggui.Build, _ int, row ggui.Source[item]) ggui.Widget {
		rows = append(rows, row)
		created++
		b.OnCleanup(func() { cleaned++ })
		return widget.Textf("%v", row)
	}).Else(func() ggui.Widget { empty++; return widget.Text("empty") })
	p := ggui.NewProbe(keyed, ggui.Sz(200, 100))
	defer p.Close()
	p.Frame()
	reactive.Set(source, []item{{2, "B"}, {1, "A"}})
	p.Frame()
	if created != 2 || reactive.Get(rows[0]).Label != "A" {
		t.Fatal("key/value reuse incorrect")
	}
	reactive.Set(source, nil)
	p.Frame()
	if cleaned != 2 || empty != 1 {
		t.Fatal("rows not disposed or empty not mounted")
	}
	reactive.Set(source, nil)
	p.Frame()
	if empty != 1 {
		t.Fatal("empty branch remounted")
	}
	values := ggui.State([]string{"x", "x"})
	var positional []widget.EachItem[string]
	q := ggui.NewProbe(widget.Each(values, func(_ int, row widget.EachItem[string]) ggui.Widget {
		positional = append(positional, row)
		return widget.TextOf(row.Value)
	}), ggui.Sz(100, 50))
	defer q.Close()
	q.Frame()
	reactive.Set(values, []string{"y"})
	q.Frame()
	if len(positional) != 2 || reactive.Get(positional[0].Value) != "y" {
		t.Fatal("positional list not reused")
	}
}

func TestDerivedEqualityAndMeasurementTracking(t *testing.T) {
	t.Parallel()
	n := ggui.State(1)
	runs := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		v := ggui.Derived(func(ggui.Read) []int { return []int{reactive.Get(n) % 2} }).WithEqual(slices.Equal[[]int])
		return ggui.View(v, func([]int) ggui.Widget { runs++; return widget.EmptyBox() })
	}, ggui.Sz(10, 10))
	defer p.Close()
	p.Frame()
	reactive.Set(n, 3)
	p.Frame()
	if runs != 1 {
		t.Fatal("equal derived value propagated")
	}
}

func TestPublicEffectCycleReportsItsOrigin(t *testing.T) {
	t.Parallel()
	n := ggui.State(0)
	p := ggui.ProbeBuilder(func() ggui.Widget {
		reactive.Effect(func() ggui.Cleanup { reactive.Set(n, reactive.Get(n)+1); return nil })
		return widget.EmptyBox()
	}, ggui.Sz(10, 10))
	defer p.Close()
	defer func() {
		err, ok := recover().(error)
		if !ok || !errors.Is(err, ggui.ErrCycle) {
			t.Fatalf("expected ErrCycle, got %v", err)
		}
		if reactive.Debug && !strings.Contains(err.Error(), "reactivity_test.go:") {
			t.Fatalf("missing origin: %v", err)
		}
	}()
	p.Frame()
}

func TestEffectCanCloseAppBeforePaint(t *testing.T) {
	t.Parallel()
	var p *ggui.Probe
	painted := false
	cleaned := 0
	p = ggui.ProbeBuilder(func() ggui.Widget {
		reactive.Effect(func() ggui.Cleanup { p.Close(); return func() { cleaned++ } })
		return ggui.FromFuncs(func(c ggui.Constraints, _ ggui.Env) ggui.Size { return c.Constrain(ggui.Size{}) }, func(*ggui.Canvas, ggui.Rect) { painted = true })
	}, ggui.Sz(10, 10))
	p.Frame()
	if painted {
		t.Fatal("closed app painted")
	}
	if cleaned != 1 {
		t.Fatalf("cleanup after close: %d", cleaned)
	}
}

func TestEachEmptyBranchLaidOutAfterExitTransition(t *testing.T) {
	t.Parallel()
	items := ggui.State([]int{1})
	cleaned := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return widget.EachKeyed(items, func(n int) int { return n }, func(b ggui.Build, _ int, _ ggui.Source[int]) ggui.Widget {
			b.OnCleanup(func() { cleaned++ })
			return widget.EmptyBox().Size(10, 10)
		}).Transition(func(w ggui.Widget) *widget.TransitionWidget {
			return widget.Transition(w).Fade().Duration(time.Millisecond)
		}).
			Else(func() ggui.Widget { return widget.Column(widget.Text("empty"), widget.Text("list")) })
	}, ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	reactive.Set(items, nil)
	p.Frame()
	p.Advance(2 * time.Millisecond)
	if cleaned != 1 {
		t.Fatalf("exit cleanup count=%d", cleaned)
	}
	if _, ok := p.Semantics().Find(ggui.RoleText, "empty"); !ok {
		t.Fatal("empty branch not painted")
	}
}

// View rebuilds when its value changes, and not when a signal its builder
// happened to read does.
func TestViewFollowsOnlyItsValue(t *testing.T) {
	value, other := ggui.State(0), ggui.State(0)
	builds := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		return ggui.View(value, func(int) ggui.Widget { builds++; reactive.Get(other); return widget.EmptyBox() })
	}, ggui.Size{W: 100, H: 100})
	defer p.Close()
	p.Frame()
	reactive.Set(other, 1)
	p.Frame()
	if builds != 1 {
		t.Fatalf("built %d times after another signal changed, want 1", builds)
	}
	reactive.Set(value, 1)
	p.Frame()
	if builds != 2 {
		t.Fatalf("built %d times after the value changed, want 2", builds)
	}
}

// Peek reads a value without subscribing the computation that reads it.
func TestPeekDoesNotSubscribe(t *testing.T) {
	s := ggui.State(1)
	d := ggui.Map(s, func(v int) int { return v * 2 })
	runs := 0
	p := ggui.ProbeBuilder(func() ggui.Widget {
		reactive.Effect(func() ggui.Cleanup {
			runs++
			reactive.Peek(s)
			reactive.Peek(d)
			return nil
		})
		return widget.EmptyBox()
	}, ggui.Sz(10, 10))
	defer p.Close()
	p.Frame()
	reactive.Set(s, 2)
	p.Frame()
	if runs != 1 {
		t.Fatalf("the effect ran %d times after a peeked value changed, want 1", runs)
	}
	if reactive.Peek(d) != 4 {
		t.Fatalf("Peek gave %d, want the latest value 4", reactive.Peek(d))
	}
}

// Not and Or follow the flags they combine.
func TestBooleanCombinators(t *testing.T) {
	a, b := ggui.State(false), ggui.State(true)
	not, or := ggui.Not(a), ggui.Or(a, b)
	check := func(wantNot, wantOr bool) {
		t.Helper()
		if reactive.Peek(not) != wantNot || reactive.Peek(or) != wantOr {
			t.Fatalf("Not %v Or %v; want %v %v", reactive.Peek(not), reactive.Peek(or), wantNot, wantOr)
		}
	}
	check(true, true)
	reactive.Set(a, true)
	check(false, true)
	reactive.Set(a, false)
	reactive.Set(b, false)
	check(true, false)
	if reactive.Peek(ggui.Or()) {
		t.Fatal("Or of nothing should be false")
	}
}

// Responsive lays out the arrangement its width calls for, and the two may
// share a widget.
func TestResponsivePicksAnArrangementByWidth(t *testing.T) {
	shared := widget.EmptyBox().Size(40, 20)
	wide := widget.Row(shared, widget.EmptyBox().Size(40, 20))
	narrow := widget.Column(shared, widget.EmptyBox().Size(40, 20))
	r := widget.Responsive(100, wide, narrow)
	if got := r.Layout(ggui.Loose(ggui.Sz(200, 200)), ggui.Env{}); got != ggui.Sz(80, 20) {
		t.Fatalf("wide: %v, want the row's 80x20", got)
	}
	if got := r.Layout(ggui.Loose(ggui.Sz(90, 200)), ggui.Env{}); got != ggui.Sz(40, 40) {
		t.Fatalf("narrow: %v, want the column's 40x40", got)
	}
}

func TestAwaitRequestIdentityAndReactiveValue(t *testing.T) {
	t.Parallel()
	source := ggui.State(ggui.AsyncState[int]{RequestID: 1, Status: ggui.Ready, Value: 1})
	builds, cleanups := 0, 0
	var value ggui.Readable[int]
	view := ggui.Await(source).Then(func(v ggui.Readable[int]) ggui.Widget {
		builds++
		value = v
		reactive.OnCleanup(func() { cleanups++ })
		return widget.Textf("%d", v)
	})
	p := ggui.NewProbe(view, ggui.Sz(100, 30))
	defer p.Close()
	p.Frame()
	reactive.Set(source, ggui.AsyncState[int]{RequestID: 1, Status: ggui.Ready, Value: 2})
	p.Frame()
	if builds != 1 || reactive.Get(value) != 2 {
		t.Fatal("same request rebuilt or value froze")
	}
	reactive.Set(source, ggui.AsyncState[int]{RequestID: 2, Status: ggui.Ready, Value: 3})
	p.Frame()
	if builds != 2 || cleanups != 1 {
		t.Fatal("fast request failed to remount")
	}
	assertPanics(t, func() { view.Pending(func() ggui.Widget { return widget.EmptyBox() }) })
}

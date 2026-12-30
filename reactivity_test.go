package ggui

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui/internal/devstate"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// The reactive tests here read what only the package sees: the rows an
// Each keeps, a layout's alignment and what a Probe has posted but not yet
// run. Those that go through the public surface alone are in
// internal/apitest, and how often a Store published is in
// internal/reactive, with the Store.

type resourceReply struct {
	value int
	err   error
}
type resourceRequest struct {
	input int
	ctx   context.Context
	reply chan resourceReply
}

func receiveRequest(t *testing.T, requests <-chan resourceRequest) resourceRequest {
	t.Helper()
	select {
	case r := <-requests:
		return r
	case <-time.After(5 * time.Second):
		t.Fatal("resource did not start")
		return resourceRequest{}
	}
}
func waitResourcePost(t *testing.T, p *Probe) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		p.postMu.Lock()
		n := len(p.posted)
		p.postMu.Unlock()
		if n > 0 {
			return
		}
		runtime.Gosched()
	}
	t.Fatal("resource did not post completion")
}

func TestResourceCancellationLateResultsReloadAndErrors(t *testing.T) {
	t.Parallel()
	input := State(1)
	requests := make(chan resourceRequest, 10)
	var r *ResourceValue[int]
	p := ProbeBuilder(func() Widget {
		r = Resource(func(r Read) int { return r.Get(input) }, func(ctx context.Context, n int) (int, error) {
			req := resourceRequest{n, ctx, make(chan resourceReply, 1)}
			requests <- req
			result := <-req.reply // Deliberately ignore cancellation.
			return result.value, result.err
		})
		// What each state shows reads its value as it is laid out, as a
		// Textf of it does.
		return Await(r).Pending(func() Widget { return labelled("pending") }).Then(func(v Readable[int]) Widget { return readsAtLayout(v) }).Catch(func(e Readable[error]) Widget { return readsAtLayout(e) })
	}, Sz(200, 30))
	defer p.Close()
	p.Frame()
	a := receiveRequest(t, requests)
	reactive.Set(input, 2)
	p.Frame()
	b := receiveRequest(t, requests)
	if a.ctx.Err() != context.Canceled || b.input != 2 {
		t.Fatal("input change did not cancel/restart")
	}
	b.reply <- resourceReply{value: 0}
	waitResourcePost(t, p)
	p.Frame()
	if reactive.Get(r).Status != Ready || reactive.Get(r).Value != 0 {
		t.Fatal("zero value was not a success")
	}
	id := reactive.Get(r).RequestID
	a.reply <- resourceReply{value: 99}
	waitResourcePost(t, p)
	p.Frame()
	if reactive.Get(r).RequestID != id || reactive.Get(r).Value != 0 {
		t.Fatal("old completion overwrote latest")
	}
	r.Reload()
	p.Frame()
	c := receiveRequest(t, requests)
	if c.input != 2 || reactive.Get(r).RequestID == id {
		t.Fatal("reload did not start a new request")
	}
	c.reply <- resourceReply{err: errors.New("failed")}
	waitResourcePost(t, p)
	p.Frame()
	if reactive.Get(r).Status != Failed || reactive.Get(r).Err.Error() != "failed" {
		t.Fatal("error was not published")
	}
	r.Reload()
	p.Frame()
	d := receiveRequest(t, requests)
	p.Close()
	if d.ctx.Err() != context.Canceled {
		t.Fatal("dispose did not cancel")
	}
	// Completion after Close is dropped by the dispatcher; join the worker
	// through an independent channel in the disposal-specific test below.
	d.reply <- resourceReply{value: 7}
}

func TestResourceInputChangedBeforePostedCompletion(t *testing.T) {
	t.Parallel()
	input := State(1)
	requests := make(chan resourceRequest, 2)
	var r *ResourceValue[int]
	p := ProbeBuilder(func() Widget {
		r = Resource(func(r Read) int { return r.Get(input) }, func(ctx context.Context, n int) (int, error) {
			req := resourceRequest{n, ctx, make(chan resourceReply, 1)}
			requests <- req
			v := <-req.reply
			return v.value, v.err
		})
		return sized(0, 0)
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	a := receiveRequest(t, requests)
	a.reply <- resourceReply{value: 1}
	waitResourcePost(t, p)
	reactive.Set(input, 2)
	p.Frame()
	if reactive.Get(r).Status != Pending || reactive.Get(r).RequestID != 2 {
		t.Fatal("stale posted value committed")
	}
	b := receiveRequest(t, requests)
	b.reply <- resourceReply{value: 2}
	waitResourcePost(t, p)
	p.Frame()
	if reactive.Get(r).Value != 2 {
		t.Fatal("new result lost")
	}
}

func TestResourceEqualityAndSharedAwait(t *testing.T) {
	t.Parallel()
	input := State(1)
	requests := make(chan resourceRequest, 3)
	show := State(true)
	var r *ResourceValue[int]
	p := ProbeBuilder(func() Widget {
		r = Resource(func(r Read) int { return r.Get(input) }, func(ctx context.Context, n int) (int, error) {
			req := resourceRequest{n, ctx, make(chan resourceReply, 1)}
			requests <- req
			v := <-req.reply
			return v.value, v.err
		}, ResourceEqual(func(a, b int) bool { return a%2 == b%2 }))
		return column(If(show, func() Widget { return Await(r) }), Await(r))
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	a := receiveRequest(t, requests)
	reactive.Set(input, 3)
	reactive.Set(show, false)
	p.Frame()
	if a.ctx.Err() != nil || reactive.Get(r).RequestID != 1 {
		t.Fatal("equal input or consumer exit canceled shared resource")
	}
	a.reply <- resourceReply{value: 8}
	waitResourcePost(t, p)
	p.Frame()
	if reactive.Get(r).Value != 8 || len(requests) != 0 {
		t.Fatal("shared resource duplicated work")
	}
}

func TestResourceDisposedComponentIgnoresCompletionWhileAppLives(t *testing.T) {
	t.Parallel()
	shown := State(true)
	requests := make(chan resourceRequest, 1)
	var resource *ResourceValue[int]
	p := ProbeBuilder(func() Widget {
		return If(shown, func() Widget {
			resource = Resource(func(Read) int { return 1 }, func(ctx context.Context, n int) (int, error) {
				req := resourceRequest{n, ctx, make(chan resourceReply, 1)}
				requests <- req
				result := <-req.reply
				return result.value, result.err
			})
			return Await(resource)
		})
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	request := receiveRequest(t, requests)
	reactive.Set(shown, false)
	p.Frame()
	if request.ctx.Err() != context.Canceled {
		t.Fatal("component exit did not cancel")
	}
	before := reactive.Get(resource)
	request.reply <- resourceReply{value: 99}
	waitResourcePost(t, p)
	p.Frame()
	if reactive.Get(resource) != before {
		t.Fatal("disposed resource accepted a result")
	}
}

func TestRememberSupportsMultipleLiveHoldersAndPanicDrop(t *testing.T) {
	t.Parallel()
	showA, showB := State(true), State(true)
	inits, disposed := 0, 0
	var gotA, gotB *int
	p := ProbeBuilder(func() Widget {
		return column(
			View(showA, func(on bool) Widget {
				if on {
					gotA = Remember("shared", func() *int {
						inits++
						reactive.OnCleanup(func() { disposed++ })
						n := inits
						return &n
					})
				}
				return sized(1, 1)
			}),
			View(showB, func(on bool) Widget {
				if on {
					gotB = Remember("shared", func() *int {
						inits++
						reactive.OnCleanup(func() { disposed++ })
						n := inits
						return &n
					})
				}
				return sized(1, 1)
			}),
		)
	}, Sz(10, 10))
	defer p.Close()
	p.Frame()
	if inits != 1 || gotA != gotB || disposed != 0 {
		t.Fatalf("initial: inits=%d same=%v disposed=%d", inits, gotA == gotB, disposed)
	}

	// View B stops asking; View A still holds it, so it must not be disposed.
	reactive.Set(showB, false)
	p.Frame()
	if disposed != 0 {
		t.Fatalf("disposed shared Remember entry while View A still held it (disposed=%d)", disposed)
	}

	// Now View A also stops asking; entry must be disposed.
	reactive.Set(showA, false)
	p.Frame()
	if disposed != 1 {
		t.Fatalf("disposed=%d after all holders dropped, want 1", disposed)
	}

	// Panic inside boundary.build still drops stale entries via defer.
	droppedOnPanic := false
	rt := reactive.NewRuntime()
	disposeRoot := rt.Root(func() {
		remembering(func() int {
			b := newBoundary()
			b.build(func() Widget {
				Remember("stale", func() int {
					reactive.OnCleanup(func() { droppedOnPanic = true })
					return 1
				})
				return sized(1, 1)
			})
			func() {
				defer func() { recover() }()
				b.build(func() Widget { panic("build boom") })
			}()
			return 0
		})
	})
	defer disposeRoot()
	if !droppedOnPanic {
		t.Fatal("stale Remember entry was not dropped when boundary.build panicked")
	}
}

func TestRememberHandlesNilInterfaceAndTypedNilPointer(t *testing.T) {
	t.Parallel()
	tick := State(0)
	widgetInits, anyInits, ptrInits := 0, 0, 0
	var gotWidget Widget
	var gotAny any
	var gotPtr *int

	p := ProbeBuilder(func() Widget {
		return View(tick, func(int) Widget {
			gotWidget = Remember("nil-widget", func() Widget {
				widgetInits++
				return nil
			})
			gotAny = Remember("nil-any", func() any {
				anyInits++
				return nil
			})
			gotPtr = Remember("nil-ptr", func() *int {
				ptrInits++
				return nil
			})
			return sized(10, 10)
		})
	}, Sz(20, 20))
	defer p.Close()

	p.Frame()
	if gotWidget != nil || gotAny != nil || gotPtr != nil {
		t.Fatalf("got (%v, %v, %v), want all nil", gotWidget, gotAny, gotPtr)
	}
	reactive.Set(tick, 1)
	p.Frame()
	if widgetInits != 1 || anyInits != 1 || ptrInits != 1 {
		t.Fatalf("inits = (%d, %d, %d), want (1, 1, 1)", widgetInits, anyInits, ptrInits)
	}
	if gotWidget != nil || gotAny != nil || gotPtr != nil {
		t.Fatalf("after rebuild got (%v, %v, %v), want all nil", gotWidget, gotAny, gotPtr)
	}
}

type typedNilBox struct {
	widgetseal.Impl
}

func (*typedNilBox) Layout(c Constraints, _ Env) Size { return c.Constrain(Sz(10, 10)) }
func (*typedNilBox) Paint(*Canvas, Rect)              {}

func TestViewTypedNilReturnNormalizesToVacant(t *testing.T) {
	t.Parallel()
	show := State(false)
	v := View(show, func(on bool) *typedNilBox {
		if !on {
			return nil
		}
		return &typedNilBox{}
	})
	p := NewProbe(v, Sz(20, 20))
	defer p.Close()
	p.Frame()
	if !IsVacant(v) {
		t.Fatal("View returning typed-nil *typedNilBox should be Vacant")
	}
	reactive.Set(show, true)
	p.Frame()
	if IsVacant(v) {
		t.Fatal("View returning non-nil *typedNilBox should not be Vacant")
	}
}

func TestEmptyIsVacantAndPropagatesThroughViewAndIf(t *testing.T) {
	t.Parallel()
	if !IsVacant(Empty()) {
		t.Fatal("Empty() must report Vacant() == true")
	}
	if sz := MeasureWidget(Empty(), Loose(Sz(100, 100)), Env{}); sz != (Size{}) {
		t.Fatalf("Empty().Layout(Loose) = %v, want zero Size", sz)
	}
	if sz := MeasureWidget(Empty(), Tight(Sz(80, 60)), Env{}); sz != Sz(80, 60) {
		t.Fatalf("Empty().Layout(Tight(80x60)) = %v, want 80x60", sz)
	}

	show := State(false)
	v := View(show, func(on bool) Widget {
		if !on {
			return Empty()
		}
		return sized(12, 8)
	})
	iv := If(show, func() Widget { return sized(12, 8) }).Else(func() Widget { return Empty() })

	p := NewProbe(column(v, iv), Sz(100, 100))
	defer p.Close()
	p.Frame()
	if !IsVacant(v) {
		t.Fatal("View returning Empty() must propagate Vacant() == true")
	}
	if !IsVacant(iv) {
		t.Fatal("If whose active branch returns Empty() must propagate Vacant() == true")
	}
	reactive.Set(show, true)
	p.Frame()
	if IsVacant(v) || IsVacant(iv) {
		t.Fatalf("after show=true: View vacant=%v If vacant=%v, want false", IsVacant(v), IsVacant(iv))
	}
}

func TestUntrackDoRunsWithoutSubscribing(t *testing.T) {
	t.Parallel()
	rt := reactive.NewRuntime()
	a, b := State(0), State(0)
	runs := 0
	var seen int
	dispose := rt.Root(func() {
		reactive.Observe(func() {
			runs++
			_ = reactive.Get(a)
			reactive.UntrackDo(func() {
				seen = reactive.Get(b)
			})
		})
	})
	defer dispose()
	if runs != 1 || seen != 0 {
		t.Fatalf("initial runs=%d seen=%d, want 1, 0", runs, seen)
	}
	reactive.Set(b, 42)
	rt.Flush()
	if runs != 1 {
		t.Fatalf("b.Set triggered %d runs, want 1 (UntrackDo must not subscribe)", runs)
	}
	reactive.Set(a, 1)
	rt.Flush()
	if runs != 2 || seen != 42 {
		t.Fatalf("after a.Set: runs=%d seen=%d, want 2, 42", runs, seen)
	}
}

func TestWithHostInjectsActiveHost(t *testing.T) {
	t.Parallel()
	var got Host
	p := ProbeBuilder(WithHost(func(h Host) Widget {
		got = h
		return sized(10, 10)
	}), Sz(40, 40))
	defer p.Close()
	p.Frame()
	if got != Host(p) {
		t.Fatalf("WithHost passed %v, want active Probe %v", got, p)
	}
}

func TestTopLevelViewHasNonNilAutoKey(t *testing.T) {
	t.Parallel()
	var got any
	tick := State(0)
	p := ProbeBuilder(func() Widget {
		return View(tick, func(int) Widget {
			var i Interactive
			i.AutoKey()
			got = i.HitID()
			return sized(10, 10)
		})
	}, Sz(40, 40))
	defer p.Close()
	p.Frame()
	first := got
	if first == nil {
		t.Fatal("AutoKey inside top-level View returned nil HitID (root frameLoop keyRoot missing)")
	}
	reactive.Set(tick, 1)
	p.Frame()
	if got != first {
		t.Fatalf("AutoKey changed across top-level View rebuild: %v -> %v", first, got)
	}
}

func TestAssertUIThread(t *testing.T) {
	t.Parallel()
	var s Scope
	p := ProbeBuilder(func() Widget {
		s = CurrentScope()
		return sized(10, 10)
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()

	// On the UI goroutine, AssertUIThread succeeds in both debug and release builds.
	AssertUIThread("test.ui")
	s.Run(func() { AssertUIThread("test.ui.scoped") })

	// From another goroutine under the probe's Scope, AssertUIThread panics
	// under -tags ggui_debug and is a no-op otherwise.
	caught := make(chan any, 1)
	go func() {
		defer func() { caught <- recover() }()
		s.Run(func() { AssertUIThread("custom.op") })
	}()
	got := <-caught
	if reactive.Debug {
		msg, _ := got.(string)
		if !strings.Contains(msg, "custom.op") || !strings.Contains(msg, "App.Post") {
			t.Fatalf("off-thread AssertUIThread panic = %v, want message naming custom.op and App.Post", got)
		}
	} else if got != nil {
		t.Fatalf("off-thread AssertUIThread panicked without ggui_debug: %v", got)
	}
}

// Not parallel: devstate.Begin installs the process-wide dev state session.
func TestDevKeepActive(t *testing.T) {
	if DevKeepActive() {
		t.Fatal("DevKeepActive = true outside a ggui dev session")
	}
	end := devstate.Begin(devstate.State{})
	defer end()
	if !DevKeepActive() {
		t.Fatal("DevKeepActive = false while devstate session is active")
	}
	end()
	if DevKeepActive() {
		t.Fatal("DevKeepActive = true after devstate session ended")
	}
}

// Combine3 and Combine4 follow each of their sources.
func TestCombine3And4(t *testing.T) {
	t.Parallel()
	a, b, c, d := State(1), State("x"), State(true), State(2.5)
	three := Combine3(a, b, c, func(a int, b string, c bool) string { return fmt.Sprintf("%v %v %v", a, b, c) })
	four := Combine4(a, b, c, d, func(a int, b string, c bool, d float64) string { return fmt.Sprintf("%v %v %v %v", a, b, c, d) })
	if reactive.Get(three) != "1 x true" || reactive.Get(four) != "1 x true 2.5" {
		t.Fatalf("got %q and %q", reactive.Get(three), reactive.Get(four))
	}
	reactive.Set(c, false)
	reactive.Set(d, 4)
	if reactive.Get(three) != "1 x false" || reactive.Get(four) != "1 x false 4" {
		t.Fatalf("after the writes: %q and %q", reactive.Get(three), reactive.Get(four))
	}
}

// Distinct passes on a change that equal does not take for none.
func TestDistinctDropsEqualChanges(t *testing.T) {
	t.Parallel()
	type row struct {
		name string
		tags []string
	}
	src := State(row{name: "a"})
	shown := Distinct(src, func(a, b row) bool { return a.name == b.name })
	rt := reactive.NewRuntime()
	runs := 0
	defer rt.Root(func() { reactive.Observe(func() { reactive.Get(shown); runs++ }) })()
	settle := func() { rt.Flush() }
	settle()
	reactive.Set(src, row{name: "a", tags: []string{"x"}})
	settle()
	if runs != 1 {
		t.Fatalf("a change equal took for none ran the reader %d times, want 1", runs)
	}
	reactive.Set(src, row{name: "b"})
	settle()
	if runs != 2 || reactive.Get(shown).name != "b" {
		t.Fatalf("a real change: %d runs, value %q", runs, reactive.Get(shown).name)
	}
}

// The first value is the source's, not the zero one equal would take for
// it.
func TestDistinctPassesTheFirstValueOn(t *testing.T) {
	t.Parallel()
	type row struct {
		key string
		id  int
	}
	src := State(row{id: 7})
	shown := Distinct(src, func(a, b row) bool { return a.key == b.key })
	if got := reactive.Get(shown); got.id != 7 {
		t.Fatalf("the first value is %+v, want the source's with id 7", got)
	}
	ptr := State(&row{id: 1})
	deref := Distinct(ptr, func(a, b *row) bool { return a.key == b.key })
	if got := reactive.Get(deref); got.id != 1 {
		t.Fatalf("the first pointer is %+v", got)
	}
}

// The set helpers copy the map, delete what they take out and write
// nothing when nothing changes.
func TestSetKeysToggleKeyAndHasKey(t *testing.T) {
	t.Parallel()
	type picked map[string]bool
	rt := reactive.NewRuntime()
	set := State(picked(nil))
	writes := 0
	defer rt.Root(func() { reactive.Watch(set, func(picked) { writes++ }) })()
	flush := func() { rt.Flush() }
	has := HasKey(set, "b")
	reactive.ToggleKey(set, "a")
	first := reactive.Peek(set)
	reactive.SetKeys(set, true, "a", "b")
	if got := reactive.Peek(set); len(got) != 2 || !got["a"] || !got["b"] || len(first) != 1 {
		t.Fatalf("after adding: %v, and the map before it is now %v", got, first)
	}
	if !reactive.Get(has) {
		t.Fatal("HasKey does not see the key that was put in")
	}
	flush()
	before := writes
	reactive.SetKeys(set, true, "a")
	reactive.SetKeys(set, false, "zz")
	flush()
	if writes != before {
		t.Fatalf("writes that change nothing notified %d times", writes-before)
	}
	reactive.ToggleKey(set, "a")
	reactive.SetKeys(set, false, "b")
	if got := reactive.Peek(set); len(got) != 0 || reactive.Get(has) {
		t.Fatalf("after taking both out: %v, HasKey %v", got, reactive.Get(has))
	}
}

func TestDistinctRequiresEqual(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Fatal("Distinct took a nil equal, to fail at the second value")
		}
	}()
	Distinct(State(1), nil)
}

func TestValidateFormatArgsAndSprintf(t *testing.T) {
	t.Parallel()
	var nilState *StateValue[int]
	var nilDerived *DerivedValue[string]
	var nilLens *Lens[int]
	var nilDraft *DraftValue[string]
	var nilDebounced *DebouncedValue[string]
	var nilResource *ResourceValue[int]
	var nilStore *Store[int]
	var zeroLifted Lifted[string, int]
	var nilLifted *Lifted[string, int]
	var nilWidget *ComponentWidget
	realWidget := Component(func(Build) Widget { return nil })
	realStore := NewStore(42)

	badArgs := []struct {
		name string
		arg  any
	}{
		{"nil_state", nilState},
		{"nil_derived", nilDerived},
		{"nil_lens", nilLens},
		{"nil_draft", nilDraft},
		{"nil_debounced", nilDebounced},
		{"nil_resource", nilResource},
		{"resource_value", ResourceValue[int]{}},
		{"nil_store", nilStore},
		{"store", realStore},
		{"zero_lifted", zeroLifted},
		{"nil_lifted", nilLifted},
		{"nil_widget", nilWidget},
		{"widget", realWidget},
		{"build", Build{}},
		{"build_ptr", (*Build)(nil)},
		{"read", Read{}},
		{"read_ptr", (*Read)(nil)},
		{"ui", UI{}},
		{"ui_ptr", (*UI)(nil)},
		{"port", Port{}},
		{"port_ptr", (*Port)(nil)},
	}
	for _, tc := range badArgs {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("Sprintf(%s) did not panic", tc.name)
				}
			}()
			_ = Sprintf("%v", tc.arg)
		})
	}

	// Untyped nil and non-source typed-nil pointers are allowed by fmt.
	var plainNil *int
	if got := reactive.Get(Sprintf("%v %v", nil, plainNil)); got != "<nil> <nil>" {
		t.Fatalf("nil formatting = %q, want %q", got, "<nil> <nil>")
	}

	// Sprintf returns a stateless, comparable Source[string].
	count := State(3)
	var src Source[string] = Sprintf("count=%d", count)
	if got := reactive.Get(src); got != "count=3" {
		t.Fatalf("Sprintf.Get() = %q", got)
	}
	if Sprintf("static") != Sprintf("static") {
		t.Fatal("zero-arg Sprintf values should compare equal")
	}
	if src != src {
		t.Fatal("same Sprintf value should compare equal without panicking")
	}

	// FormatEnv passes env directly via Read.Env() without consulting CurrentEnv.
	tagKey := NewEnvKey[string]("format-env-tag")
	lift := NewLift(func(r Read, prefix string) string {
		tag, _ := r.Env().Get(tagKey)
		return fmt.Sprintf("%s:%s:%d", prefix, tag, r.Get(count))
	})
	nested := Sprintf("[%s]", lift.Bind("p"))
	envA := (Env{}).With(tagKey, "A")
	envB := (Env{}).With(tagKey, "B")
	if got := FormatEnv(envA, "out=%s", []any{nested}); got != "out=[p:A:3]" {
		t.Fatalf("FormatEnv(A) = %q, want %q", got, "out=[p:A:3]")
	}
	if got := FormatEnv(envB, "out=%s", []any{nested}); got != "out=[p:B:3]" {
		t.Fatalf("FormatEnv(B) = %q, want %q", got, "out=[p:B:3]")
	}
	reactive.Set(count, 7)
	if got := FormatEnv(envA, "out=%s", []any{nested}); got != "out=[p:A:7]" {
		t.Fatalf("FormatEnv(A) after update = %q, want %q", got, "out=[p:A:7]")
	}
}

func TestRememberSweepsOrphansAtEndLayoutPassWithUnmountedSibling(t *testing.T) {
	t.Parallel()
	// BUG-4: an unmounted lazy sibling View in the same Component must not block
	// orphan sweeping of disposed Views' Remember entries at endLayoutPass().
	showActive := State(true)
	disposed := 0
	p := ProbeBuilder(func() Widget {
		return Component(func(Build) Widget {
			// Lazy View created inside the Component's memory but never laid out
			// (e.g., an inactive tab), keeping mem.pending >= 1 forever.
			_ = View(State(0), func(int) Widget { return sized(1, 1) })
			return View(showActive, func(on bool) Widget {
				if !on {
					return sized(1, 1)
				}
				return View(State(1), func(int) Widget {
					_ = Remember("ephemeral", func() int {
						reactive.OnCleanup(func() { disposed++ })
						return 42
					})
					return sized(5, 5)
				})
			})
		})
	}, Sz(20, 20))
	defer p.Close()
	p.Frame()
	if disposed != 0 {
		t.Fatalf("disposed=%d before unmount, want 0", disposed)
	}
	reactive.Set(showActive, false)
	p.Frame()
	if disposed != 1 {
		t.Fatalf("disposed=%d after unmount with unmounted sibling View, want 1", disposed)
	}
}

func TestDistinctHasKeyOrPropagateEnvSensitivity(t *testing.T) {
	t.Parallel()
	// BUG-11: Distinct, HasKey, and Or must read via r.Get(src) so env-sensitive
	// Derived sources stay isolated across sibling Provide subtrees.
	key := NewEnvKey[string]("env-prop-key")
	baseStr := Derived(func(r Read) string {
		v, _ := r.Env().Get(key)
		return v
	})
	dist := Distinct(baseStr, func(a, b string) bool { return a == b })

	baseMap := Derived(func(r Read) map[string]bool {
		v, _ := r.Env().Get(key)
		return map[string]bool{v: true}
	})
	hasA := HasKey(baseMap, "A")

	isA := Derived(func(r Read) bool {
		v, _ := r.Env().Get(key)
		return v == "A"
	})
	anyA := Or(Const(false), isA)

	var dA, dB string
	var mA, mB, oA, oB bool
	probe := func(d *string, m, o *bool) Widget {
		return FromFuncs(func(c Constraints, env Env) Size {
			withRead(env, true, func(r Read) struct{} {
				*d = r.Get(dist)
				*m = r.Get(hasA)
				*o = r.Get(anyA)
				return struct{}{}
			})
			return c.Constrain(Sz(5, 5))
		}, func(*Canvas, Rect) {})
	}

	p := NewProbe(column(
		Provide(key, "A", probe(&dA, &mA, &oA)),
		Provide(key, "B", probe(&dB, &mB, &oB)),
	), Sz(20, 20))
	defer p.Close()
	p.Frame()

	if dA != "A" || dB != "B" {
		t.Fatalf("Distinct under Provide: got (%q, %q), want (A, B)", dA, dB)
	}
	if !mA || mB {
		t.Fatalf("HasKey under Provide: got (%v, %v), want (true, false)", mA, mB)
	}
	if !oA || oB {
		t.Fatalf("Or under Provide: got (%v, %v), want (true, false)", oA, oB)
	}
}

func TestDoAndDerivedHelpers(t *testing.T) {
	t.Parallel()

	called := 0
	RunAction(Do(func() { called++ }))
	if called != 1 {
		t.Fatalf("Do called = %d, want 1", called)
	}

	a := State(true)
	b := State(false)
	num := State(0)
	items := State([]string(nil))

	notA := Not(a)
	orSrcs := []Readable[bool]{a, b}
	orAB := Or(orSrcs...)
	andSrcs := []Readable[bool]{a, b}
	andAB := And(andSrcs...)
	// Mutating caller slices must not affect Or/And.
	orSrcs[0] = Const(false)
	andSrcs[1] = Const(true)

	eqZero := Equal(num, 0)
	neZero := NotEqual(num, 0)
	itemsLen := Len(items)
	itemsEmpty := IsEmpty(items)
	itemsNonEmpty := NonEmpty(items)

	// Track downstream notification dedup on Len when length stays equal.
	rt := reactive.NewRuntime()
	lenNotifies := 0
	RunAction(func(u UI) {
		if u.Peek(notA) != false {
			t.Fatalf("Not(true) = true, want false")
		}
		if u.Peek(orAB) != true {
			t.Fatalf("Or(true, false) = false, want true")
		}
		if u.Peek(andAB) != false {
			t.Fatalf("And(true, false) = true, want false")
		}
		if u.Peek(And()) != true {
			t.Fatalf("And() = false, want true")
		}
		if u.Peek(Or()) != false {
			t.Fatalf("Or() = true, want false")
		}
		if !u.Peek(eqZero) || u.Peek(neZero) {
			t.Fatalf("Equal/NotEqual(0, 0) = (%v, %v), want (true, false)", u.Peek(eqZero), u.Peek(neZero))
		}
		if u.Peek(itemsLen) != 0 || !u.Peek(itemsEmpty) || u.Peek(itemsNonEmpty) {
			t.Fatalf("empty slice helpers = (%d, %v, %v), want (0, true, false)", u.Peek(itemsLen), u.Peek(itemsEmpty), u.Peek(itemsNonEmpty))
		}
	})

	dispose := rt.Root(func() {
		reactive.Observe(func() {
			_ = reactive.Get(itemsLen)
			lenNotifies++
		})
	})
	defer dispose()
	rt.Flush()
	if lenNotifies != 1 {
		t.Fatalf("initial lenNotifies = %d, want 1", lenNotifies)
	}

	RunAction(func(u UI) {
		u.Set(b, true)
		u.Set(num, 3)
		u.Set(items, []string{"a", "b"})
	})
	rt.Flush()
	if lenNotifies != 2 {
		t.Fatalf("after 0->2 lenNotifies = %d, want 2", lenNotifies)
	}
	// Replace with another 2-element slice: Len stays 2 so downstream effect must not re-run.
	RunAction(func(u UI) {
		u.Set(items, []string{"x", "y"})
	})
	rt.Flush()
	if lenNotifies != 2 {
		t.Fatalf("after 2->2 lenNotifies = %d, want 2", lenNotifies)
	}

	RunAction(func(u UI) {
		if !u.Peek(andAB) {
			t.Fatalf("And(true, true) = false, want true")
		}
		if u.Peek(eqZero) || !u.Peek(neZero) {
			t.Fatalf("Equal/NotEqual(3, 0) = (%v, %v), want (false, true)", u.Peek(eqZero), u.Peek(neZero))
		}
		if u.Peek(itemsLen) != 2 || u.Peek(itemsEmpty) || !u.Peek(itemsNonEmpty) {
			t.Fatalf("2-item slice helpers = (%d, %v, %v), want (2, false, true)", u.Peek(itemsLen), u.Peek(itemsEmpty), u.Peek(itemsNonEmpty))
		}
	})
}

func TestDoAndDerivedHelpersPropagateEnvSensitivity(t *testing.T) {
	t.Parallel()
	key := NewEnvKey[string]("derived-helpers-env")
	envStr := Derived(func(r Read) string {
		v, _ := r.Env().Get(key)
		return v
	})
	envSlice := Derived(func(r Read) []string {
		v, _ := r.Env().Get(key)
		if v == "" {
			return nil
		}
		return []string{v}
	})
	isA := Equal(envStr, "A")
	notA := Not(isA)
	andA := And(Const(true), isA)
	neA := NotEqual(envStr, "A")
	sliceLen := Len(envSlice)
	sliceEmpty := IsEmpty(envSlice)
	sliceNonEmpty := NonEmpty(envSlice)

	type res struct {
		isA, notA, andA, neA bool
		n                    int
		empty, nonEmpty      bool
	}
	var gotA, gotB res
	probe := func(dst *res) Widget {
		return FromFuncs(func(c Constraints, env Env) Size {
			withRead(env, true, func(r Read) struct{} {
				*dst = res{
					isA:      r.Get(isA),
					notA:     r.Get(notA),
					andA:     r.Get(andA),
					neA:      r.Get(neA),
					n:        r.Get(sliceLen),
					empty:    r.Get(sliceEmpty),
					nonEmpty: r.Get(sliceNonEmpty),
				}
				return struct{}{}
			})
			return c.Constrain(Sz(5, 5))
		}, func(*Canvas, Rect) {})
	}

	p := NewProbe(column(
		Provide(key, "A", probe(&gotA)),
		Provide(key, "", probe(&gotB)),
	), Sz(20, 20))
	defer p.Close()
	p.Frame()

	wantA := res{isA: true, notA: false, andA: true, neA: false, n: 1, empty: false, nonEmpty: true}
	wantB := res{isA: false, notA: true, andA: false, neA: true, n: 0, empty: true, nonEmpty: false}
	if gotA != wantA {
		t.Fatalf("subtree A: got %+v, want %+v", gotA, wantA)
	}
	if gotB != wantB {
		t.Fatalf("subtree B: got %+v, want %+v", gotB, wantB)
	}
}

func TestDoAndDerivedHelpersPanicOnNil(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		fn   func()
	}{
		{"Do", func() { Do(nil) }},
		{"Not", func() { Not(nil) }},
		{"Or", func() { Or(Const(false), nil) }},
		{"And", func() { And(Const(true), nil) }},
		{"Equal", func() { Equal[int](nil, 0) }},
		{"NotEqual", func() { NotEqual[int](nil, 0) }},
		{"Len", func() { Len[[]int](nil) }},
		{"IsEmpty", func() { IsEmpty[[]int](nil) }},
		{"NonEmpty", func() { NonEmpty[[]int](nil) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s(nil) did not panic", tc.name)
				}
			}()
			tc.fn()
		})
	}
}

func TestDerivedGetNonSensitiveZeroAllocs(t *testing.T) {
	// PERF-1: Read.Get on a settled non-env-sensitive Derived must allocate 0 bytes.
	rt := reactive.NewRuntime()
	s := State(21)
	d := Derived(func(r Read) int { return r.Get(s) * 2 })
	env := Env{w: worldOf(rt), rev: nextRev()}
	withRead(env, true, func(r Read) int { return r.Get(d) })

	allocs := testing.AllocsPerRun(200, func() {
		withRead(env, true, func(r Read) int {
			if got := r.Get(d); got != 42 {
				t.Fatalf("got %d, want 42", got)
			}
			return 0
		})
	})
	if allocs != 0 {
		t.Fatalf("Read.Get(Derived) allocs = %v, want 0", allocs)
	}
}

func TestDerivedCleanGenFastPathRespectsGoroutineID(t *testing.T) {
	// PERF-1 correctness: cleanGen must also match cleanGID because LayoutGen()
	// is per-goroutine. If G1 evaluates a conditionally env-reading Derived at
	// LayoutGen()==0, mutates flag on G1, and G2 (still at LayoutGen()==0) reads
	// an enclosing Derived under Provide, G2 must NOT bypass getNonSensitive.
	tagKey := NewEnvKey[string]("cross-g-tag")
	var flag *StateValue[bool]
	var inner, outer *DerivedValue[string]

	g1Done := make(chan struct{})
	go func() {
		defer close(g1Done)
		flag = State(false)
		inner = Derived(func(r Read) string {
			if !r.Get(flag) {
				return "static"
			}
			v, _ := r.Env().Get(tagKey)
			return "env:" + v
		})
		outer = Derived(func(r Read) string {
			return "[" + r.Get(inner) + "]"
		})
		// Evaluate on G1 while G1 LayoutGen() == 0 (sets cleanGen=1, cleanGID=G1).
		if got := withRead(Env{}, false, func(r Read) string { return r.Get(inner) }); got != "static" {
			t.Errorf("G1 initial inner = %q, want static", got)
		}
		// Advance G1 LayoutGen() -> 1 and global genSeq.
		reactive.Set(flag, true)
	}()
	<-g1Done

	// Read on a fresh goroutine G2 whose own LayoutGen() is still 0.
	g2Done := make(chan struct{})
	go func() {
		defer close(g2Done)
		envA := (Env{}).With(tagKey, "A")
		envB := (Env{}).With(tagKey, "B")
		gotA := withRead(envA, true, func(r Read) string { return r.Get(outer) })
		gotB := withRead(envB, true, func(r Read) string { return r.Get(outer) })
		if gotA != "[env:A]" || gotB != "[env:B]" {
			t.Errorf("G2 cross-goroutine conditional env read got (%q, %q), want ([env:A], [env:B])", gotA, gotB)
		}
	}()
	<-g2Done
}

func TestRememberSharedSiblingHalfRemovalAndSingleDispose(t *testing.T) {
	t.Parallel()
	const total = 8
	asks := make([]*StateValue[bool], total)
	mounts := make([]*StateValue[bool], total)
	for i := range total {
		asks[i] = State(true)
		mounts[i] = State(true)
	}
	inits, disposed := 0, 0
	got := make([]*int, total)

	p := ProbeBuilder(func() Widget {
		kids := make([]Widget, total)
		for i := range total {
			idx := i
			kids[idx] = View(mounts[idx], func(mounted bool) Widget {
				if !mounted {
					return sized(1, 1)
				}
				return View(asks[idx], func(on bool) Widget {
					if on {
						got[idx] = Remember("shared-siblings", func() *int {
							inits++
							reactive.OnCleanup(func() { disposed++ })
							v := inits
							return &v
						})
					}
					return sized(1, 1)
				})
			})
		}
		return column(kids...)
	}, Sz(20, 20))
	defer p.Close()

	p.Frame()
	if inits != 1 || disposed != 0 {
		t.Fatalf("initial: inits=%d disposed=%d, want 1, 0", inits, disposed)
	}
	for i := 1; i < total; i++ {
		if got[i] != got[0] {
			t.Fatalf("sibling %d received distinct Remember instance", i)
		}
	}

	// Half of the siblings stop asking; entry must remain live.
	for i := range total / 2 {
		reactive.Set(asks[i], false)
	}
	p.Frame()
	if disposed != 0 {
		t.Fatalf("disposed=%d after removing half of siblings, want 0", disposed)
	}

	// Two more unmount while two remain live.
	reactive.Set(mounts[4], false)
	reactive.Set(mounts[5], false)
	p.Frame()
	if disposed != 0 {
		t.Fatalf("disposed=%d while 2 siblings still hold key, want 0", disposed)
	}

	// Final two unmount in the same frame; dispose must run strictly once even
	// though both append the shared key to orphans.
	reactive.Set(mounts[6], false)
	reactive.Set(mounts[7], false)
	p.Frame()
	if disposed != 1 {
		t.Fatalf("disposed=%d after last holders removed, want 1", disposed)
	}

	// Extra frame must not re-dispose.
	p.Frame()
	if disposed != 1 {
		t.Fatalf("disposed=%d after extra frame, want 1", disposed)
	}
}

func TestRememberScheduledOrphanSweepReleasesDisposedRefs(t *testing.T) {
	t.Parallel()
	const total = 6
	mounts := make([]*StateValue[bool], total)
	asks := make([]*StateValue[bool], total)
	for i := range total {
		mounts[i] = State(true)
		asks[i] = State(true)
	}
	disposed := 0
	var mem *memory

	p := ProbeBuilder(func() Widget {
		return Component(func(Build) Widget {
			// Unmounted lazy sibling keeps mem.pending > 0 so orphan cleanup
			// must flow through queueOrphanSweep -> endLayoutPass -> sweepOrphans.
			_ = View(State(0), func(int) Widget { return sized(1, 1) })
			kids := make([]Widget, total)
			for i := range total {
				idx := i
				kids[idx] = View(mounts[idx], func(mounted bool) Widget {
					if !mounted {
						return sized(1, 1)
					}
					return View(asks[idx], func(on bool) Widget {
						if mem == nil {
							if b, ok := reactive.Memory().(*boundary); ok {
								mem = b.mem
							}
						}
						if on {
							_ = Remember("shared-orphan", func() int {
								reactive.OnCleanup(func() { disposed++ })
								return 99
							})
						}
						return sized(1, 1)
					})
				})
			}
			return column(kids...)
		})
	}, Sz(20, 20))
	defer p.Close()

	p.Frame()
	if mem == nil || mem.pending == 0 {
		t.Fatalf("expected non-zero pending lazy boundary, got mem=%v", mem)
	}

	// Unmount 3 siblings and have 1 live sibling stop asking (triggering early-return
	// release while 2 live holders remain). Scheduled orphan sweep at endLayoutPass
	// must prune every disposed holder reference from e.holders.
	reactive.Set(mounts[0], false)
	reactive.Set(mounts[1], false)
	reactive.Set(mounts[2], false)
	reactive.Set(asks[3], false)
	p.Frame()

	if disposed != 0 {
		t.Fatalf("disposed=%d while 2 live holders remain, want 0", disposed)
	}
	entry := mem.entries[memoKey{"shared-orphan", reflect.TypeFor[int]()}]
	if entry == nil {
		t.Fatal("shared entry missing while live holders remain")
	}
	if len(entry.holders) != 2 {
		t.Fatalf("len(entry.holders) = %d after scheduled orphan sweep, want 2", len(entry.holders))
	}
	for h := range entry.holders {
		if h.disposed {
			t.Fatal("scheduled orphan sweep left a disposed boundary reference in entry.holders")
		}
	}

	// Drop remaining two holders; entry must be deleted and disposed once.
	reactive.Set(mounts[4], false)
	reactive.Set(asks[5], false)
	p.Frame()
	if disposed != 1 {
		t.Fatalf("disposed=%d after last holders dropped, want 1", disposed)
	}
	if _, ok := mem.entries[memoKey{"shared-orphan", reflect.TypeFor[int]()}]; ok {
		t.Fatal("entry still present in memory after disposal")
	}
}

func TestRememberSingleHolderFastPath(t *testing.T) {
	t.Parallel()
	var e memoEntry
	b1 := &boundary{gen: 1}
	if !e.hold(b1) {
		t.Fatal("first hold returned false")
	}
	if e.holders != nil || e.holder0 != b1 || e.gen0 != 1 {
		t.Fatalf("unexpected state after first hold: holders=%v holder0=%v gen0=%d", e.holders, e.holder0, e.gen0)
	}
	if e.hold(b1) {
		t.Fatal("duplicate hold in same gen returned true")
	}

	// Re-ask stays on inline fast path with no map allocation.
	b1.gen = 2
	if !e.hold(b1) {
		t.Fatal("re-ask hold in new gen returned false")
	}
	if e.release(b1, b1.gen) {
		t.Fatal("release returned true while single holder re-asked")
	}
	if e.holders != nil || e.holder0 != b1 {
		t.Fatal("single-holder fast path allocated map or lost holder0")
	}

	// Non-re-ask drops holder0 and reports gone.
	b1.gen = 3
	if !e.release(b1, b1.gen) {
		t.Fatal("release returned false when sole holder did not re-ask")
	}
	if e.holder0 != nil || e.gen0 != 0 {
		t.Fatalf("holder0 not cleared after non-re-ask release: %v %d", e.holder0, e.gen0)
	}

	// Disposed holder0 is reported gone by release and cleared by pruneDisposed,
	// and can be overwritten inline by a new holder without allocating a map.
	b2 := &boundary{gen: 1}
	e.hold(b2)
	b2.disposed = true
	if !e.release(b2, b2.gen) {
		t.Fatal("release returned false for disposed holder0")
	}
	if !e.pruneDisposed() || e.holder0 != nil {
		t.Fatalf("pruneDisposed did not clear disposed holder0: holder0=%v", e.holder0)
	}
	b3 := &boundary{gen: 1}
	e.hold(b3)
	b3.disposed = true
	b4 := &boundary{gen: 1}
	e.hold(b4)
	if e.holders != nil || e.holder0 != b4 {
		t.Fatal("holding over disposed holder0 allocated holders map")
	}
}

func TestRememberReleaseNotReaskedAndPruneDisposed(t *testing.T) {
	t.Parallel()
	var e memoEntry
	bs := make([]boundary, 12)
	for i := range bs {
		bs[i].gen = 1
		e.hold(&bs[i])
	}
	if e.holders == nil || len(e.holders) != 12 {
		t.Fatalf("expected 12 holders in map, got %d", len(e.holders))
	}

	// Re-asked live holder returns false immediately and stays in map.
	bs[0].gen = 2
	e.hold(&bs[0])
	if e.release(&bs[0], bs[0].gen) {
		t.Fatal("re-asked live holder reported gone")
	}
	if _, ok := e.holders[&bs[0]]; !ok {
		t.Fatal("re-asked live holder was deleted from map")
	}

	// Re-asked but disposed holder is deleted; live siblings keep entry alive.
	bs[0].disposed = true
	if e.release(&bs[0], bs[0].gen) {
		t.Fatal("disposed holder reported gone while live siblings remain")
	}
	if _, ok := e.holders[&bs[0]]; ok {
		t.Fatal("disposed holder was not removed on release")
	}

	// Non-re-asked holder is deleted; live siblings keep entry alive.
	bs[1].gen = 2
	if e.release(&bs[1], bs[1].gen) {
		t.Fatal("non-re-asked holder reported gone while live siblings remain")
	}
	if _, ok := e.holders[&bs[1]]; ok {
		t.Fatal("non-re-asked holder was not deleted from map")
	}

	// Dispose 8 holders while 2 remain live; pruneDisposed must clear every
	// disposed entry while preserving the 2 live holders.
	for i := 2; i < 10; i++ {
		bs[i].disposed = true
	}
	if e.pruneDisposed() {
		t.Fatal("pruneDisposed reported gone while 2 live holders remain")
	}
	if len(e.holders) != 2 {
		t.Fatalf("len(e.holders) = %d after pruneDisposed, want 2", len(e.holders))
	}
	for h := range e.holders {
		if h.disposed {
			t.Fatal("pruneDisposed left a disposed holder in e.holders")
		}
	}

	// Mark one of the remaining 2 disposed, and release the last live one
	// without re-asking: release must prune the disposed sibling and return true.
	bs[10].disposed = true
	bs[11].gen = 2
	if !e.release(&bs[11], bs[11].gen) {
		t.Fatal("release returned false when no live holders remained")
	}
	if len(e.holders) != 0 {
		t.Fatalf("len(e.holders) = %d after all holders gone, want 0", len(e.holders))
	}
}

func BenchmarkRememberSharedRelease(b *testing.B) {
	for _, n := range []int{1, 32, 256, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var e memoEntry
			bs := make([]boundary, n)
			for i := range bs {
				e.hold(&bs[i])
			}
			for b.Loop() {
				for i := range bs {
					h := &bs[i]
					h.gen++
					e.hold(h)
					if e.release(h, h.gen) {
						b.Fatal("lost live holder")
					}
				}
			}
		})
	}
}

func BenchmarkRememberSharedReleaseNotReasked(b *testing.B) {
	for _, n := range []int{1, 32, 256, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var e memoEntry
			bs := make([]boundary, n)
			for i := range bs {
				e.hold(&bs[i])
			}
			h := &bs[0]
			for b.Loop() {
				h.gen++
				gone := e.release(h, h.gen)
				if gone != (n == 1) {
					b.Fatalf("gone = %v, want %v", gone, n == 1)
				}
				e.hold(h)
			}
		})
	}
}

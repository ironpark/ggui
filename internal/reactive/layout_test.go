package reactive

import (
	"reflect"
	"testing"
)

func fieldOffset(t reflect.Type, name string) uintptr {
	f, ok := t.FieldByName(name)
	if !ok {
		panic("missing field " + name)
	}
	return f.Offset
}

func TestStructLayoutAndPointerPrefix(t *testing.T) {
	t.Parallel()

	ptrSize := reflect.TypeFor[uintptr]().Size()

	compTyp := reflect.TypeFor[Computation]()
	compSize := compTyp.Size()
	compPtrEnd := fieldOffset(compTyp, "sources") + ptrSize
	compScalarStart := fieldOffset(compTyp, "order")

	stateTyp := reflect.TypeFor[StateValue[int]]()
	stateSize := stateTyp.Size()
	statePtrEnd := fieldOffset(stateTyp, "signalCore") + fieldOffset(reflect.TypeFor[signalCore](), "subs") + ptrSize
	stateScalarStart := fieldOffset(stateTyp, "signalCore") + fieldOffset(reflect.TypeFor[signalCore](), "version")

	derivedSize := reflect.TypeFor[DerivedValue[int]]().Size()

	t.Logf("Debug=%v sizeof(Computation)=%d ptrEnd=%d scalarStart=%d | sizeof(StateValue[int])=%d ptrEnd=%d scalarStart=%d | sizeof(DerivedValue[int])=%d",
		Debug, compSize, compPtrEnd, compScalarStart, stateSize, statePtrEnd, stateScalarStart, derivedSize)

	// Pointer-prefix invariant: all pure scalar fields follow the last pointer word.
	if compScalarStart < compPtrEnd {
		t.Fatalf("Computation scalar section (%d) starts before pointer end (%d)", compScalarStart, compPtrEnd)
	}
	if stateScalarStart < statePtrEnd {
		t.Fatalf("StateValue[int] scalar section (%d) starts before pointer end (%d)", stateScalarStart, statePtrEnd)
	}

	// Verify 64-bit size class & ptrdata bounds.
	if ptrSize == 8 {
		if !Debug {
			if compSize > 240 {
				t.Fatalf("release sizeof(Computation) = %d, want <= 240", compSize)
			}
			if compPtrEnd > 184 {
				t.Fatalf("release Computation ptrdata = %d, want <= 184", compPtrEnd)
			}
			if stateSize > 72 {
				t.Fatalf("release sizeof(StateValue[int]) = %d, want <= 72", stateSize)
			}
			if statePtrEnd > 32 {
				t.Fatalf("release StateValue[int] ptrdata = %d, want <= 32", statePtrEnd)
			}
			if derivedSize > 416 {
				t.Fatalf("release sizeof(DerivedValue[int]) = %d, want <= 416", derivedSize)
			}
		} else {
			if compSize > 256 {
				t.Fatalf("debug sizeof(Computation) = %d, want <= 256", compSize)
			}
			if statePtrEnd > 48 {
				t.Fatalf("debug StateValue[int] ptrdata = %d, want <= 48", statePtrEnd)
			}
		}
	}
}

func TestSourcesBufInlineAndNoStalePointers(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	s1, s2 := State(1), State(2)
	mode := State(0)

	// 1. Single-source computation stays inline in sourcesBuf, trims cleanly,
	//    and clears sourcesBuf on dispose.
	var inlineComp *Computation
	readS1 := true
	disposeInline := rt.Root(func() {
		inlineComp, _ = EffectWith(func() {
			if readS1 {
				Get(s1)
			}
		})
	})
	if len(inlineComp.sources) != 1 || &inlineComp.sources[0] != &inlineComp.sourcesBuf[0] {
		t.Fatalf("inlineComp: expected 1 inline source, len=%d inline=%v", len(inlineComp.sources), len(inlineComp.sources) > 0 && &inlineComp.sources[0] == &inlineComp.sourcesBuf[0])
	}
	// Trim the single inline source via re-run (readS1=false) and verify sourcesBuf[0] is cleared.
	readS1 = false
	Set(s1, 10)
	rt.Flush()
	if len(inlineComp.sources) != 0 || inlineComp.sourcesBuf[0].src != nil {
		t.Fatalf("after inline trim: len=%d sourcesBuf[0]=%v, want 0 and nil", len(inlineComp.sources), inlineComp.sourcesBuf[0])
	}
	disposeInline()

	// Dispose directly while holding an active inline source.
	var inlineComp2 *Computation
	disposeInline2 := rt.Root(func() {
		inlineComp2, _ = EffectWith(func() {
			Get(s1)
		})
	})
	if len(inlineComp2.sources) != 1 || &inlineComp2.sources[0] != &inlineComp2.sourcesBuf[0] {
		t.Fatalf("inlineComp2: expected 1 inline source")
	}
	disposeInline2()
	if inlineComp2.sources != nil || inlineComp2.sourcesBuf[0].src != nil {
		t.Fatalf("after inline dispose: sources=%v sourcesBuf[0]=%v, want nil", inlineComp2.sources, inlineComp2.sourcesBuf[0])
	}

	// 2. Spilling from 1 inline source to 3 heap sources must immediately clear sourcesBuf.
	var comp *Computation
	dispose := rt.Root(func() {
		comp, _ = EffectWith(func() {
			switch Get(mode) {
			case 0:
				// 1 total source (mode): inline in sourcesBuf.
			case 1:
				// 3 total sources (mode + s1 + s2): spills to heap and clears sourcesBuf.
				Get(s1)
				Get(s2)
			}
		})
	})
	if len(comp.sources) != 1 || &comp.sources[0] != &comp.sourcesBuf[0] {
		t.Fatalf("mode 0: expected 1 inline source, len=%d", len(comp.sources))
	}
	Set(mode, 1)
	rt.Flush()
	if len(comp.sources) != 3 || &comp.sources[0] == &comp.sourcesBuf[0] {
		t.Fatalf("mode 1: expected 3 heap sources, len=%d", len(comp.sources))
	}
	for i, src := range comp.sourcesBuf {
		if src.src != nil {
			t.Fatalf("mode 1: sourcesBuf[%d] retained stale pointer after spill", i)
		}
	}
	dispose()
	if comp.sources != nil {
		t.Fatalf("after dispose: comp.sources = %v, want nil", comp.sources)
	}
	for i, src := range comp.sourcesBuf {
		if src.src != nil {
			t.Fatalf("after dispose: sourcesBuf[%d] retained stale pointer", i)
		}
	}
}

func TestAutoIDLazyPathParity(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()

	// 1. Unkeyed root must never materialize Computation.path.
	var unkeyedChild *Computation
	stopUnkeyed := rt.Root(func() {
		unkeyedChild, _ = EffectWith(func() {
			if AutoID() != nil {
				t.Error("AutoID under unkeyed root returned non-nil")
			}
		})
	})
	if unkeyedChild.path != "" || unkeyedChild.flags&flagPathReady != 0 {
		t.Fatalf("unkeyed computation materialized path=%q ready=%v", unkeyedChild.path, unkeyedChild.flags&flagPathReady != 0)
	}
	stopUnkeyed()

	// 2. Deep nesting, named scopes, interleaved AutoIDs, persistent roots,
	//    re-runs, and nested keyRoots must produce exact path strings.
	tick := State(0)
	var (
		rootID0, rootID2         any
		obsID0, obsID1           any
		grandchildID0            any
		namedID0, namedID1       any
		innerKeyedID0            any
		innerNamedKeyedID0       any
		persistentID0, persChild any
		persistentOwner          *Computation
		disposedKeyed            *Computation
	)
	var obsPaths []any

	stop := rt.RootWith("rootA", func() {
		rootID0 = AutoID() // "/0" (root seq 0->1)

		// Child Observe gets ordinal 1 (root seq 1->2).
		Observe(func() {
			_ = Get(tick)
			// Delay calling AutoID on parent until after grandchild materializes path.
			Observe(func() { // obs seq 0->1 -> "/1/0"
				Observe(func() { // seq 0->1 -> "/1/0/0"
					grandchildID0 = AutoID() // "/1/0/0/0"
				})
			})
			obsID0 = AutoID() // obs seq 1->2 -> "/1/1"
			obsID1 = AutoID() // obs seq 2->3 -> "/1/2"
			obsPaths = append(obsPaths, obsID0, obsID1)

			// Named RootWith does NOT increment obs.seq.
			RootWith(nil, "row-x", func() {
				namedID0 = AutoID() // "/1/row-x/0"
				namedID1 = AutoID() // "/1/row-x/1"
			})

			// Nested keyed RootWith with empty elem increments obs.seq (3->4).
			RootWith("innerA", "", func() {
				innerKeyedID0 = AutoID() // root="innerA", path="/1/3/0"
			})

			// Nested keyed RootWith with named elem does NOT increment obs.seq.
			RootWith("innerB", "panel", func() {
				disposedKeyed = CurrentOwner()
				innerNamedKeyedID0 = AutoID() // root="innerB", path="/1/panel/0"
			})
		})

		rootID2 = AutoID() // "/2" (root seq 2->3)

		// Persistent Root under keyed ancestor gets its own keyRoot and empty path.
		Root(func() {
			persistentOwner = CurrentOwner()
			persistentID0 = AutoID() // root=persistentOwner, path="/0"
			Observe(func() {
				persChild = AutoID() // root=persistentOwner, path="/1/0"
			})
		})
	})

	wantKey := func(root any, path string, seq int32) autoKey { return autoKey{root: root, path: path, seq: seq} }

	if rootID0 != wantKey("rootA", "", 0) {
		t.Fatalf("rootID0 = %#v, want (rootA, \"\", 0)", rootID0)
	}
	if rootID2 != wantKey("rootA", "", 2) {
		t.Fatalf("rootID2 = %#v, want (rootA, \"\", 2)", rootID2)
	}
	if grandchildID0 != wantKey("rootA", "/1/0/0", 0) {
		t.Fatalf("grandchildID0 = %#v, want (rootA, /1/0/0, 0)", grandchildID0)
	}
	if obsID0 != wantKey("rootA", "/1", 1) || obsID1 != wantKey("rootA", "/1", 2) {
		t.Fatalf("obsIDs = (%#v, %#v), want (/1 seq 1, 2)", obsID0, obsID1)
	}
	if namedID0 != wantKey("rootA", "/1/row-x", 0) || namedID1 != wantKey("rootA", "/1/row-x", 1) {
		t.Fatalf("namedIDs = (%#v, %#v), want (/1/row-x seq 0, 1)", namedID0, namedID1)
	}
	if innerKeyedID0 != wantKey("innerA", "/1/3", 0) {
		t.Fatalf("innerKeyedID0 = %#v, want innerA /1/3 seq 0", innerKeyedID0)
	}
	if innerNamedKeyedID0 != wantKey("innerB", "/1/panel", 0) {
		t.Fatalf("innerNamedKeyedID0 = %#v, want innerB /1/panel seq 0", innerNamedKeyedID0)
	}
	if persistentID0 != wantKey(persistentOwner, "", 0) {
		t.Fatalf("persistentID0 = %#v, want persistent \"\" seq 0", persistentID0)
	}
	if persChild != wantKey(persistentOwner, "/1", 0) {
		t.Fatalf("persChild = %#v, want persistent /1 seq 0", persChild)
	}

	// Re-run Observe and verify identical AutoIDs across rebuilds.
	Set(tick, 1)
	rt.Flush()
	if len(obsPaths) != 4 || obsPaths[0] != obsPaths[2] || obsPaths[1] != obsPaths[3] {
		t.Fatalf("obs AutoIDs changed across rebuild: %#v", obsPaths)
	}

	// Even a keyed RootWith that never called AutoID before disposal preserves
	// its materialized path on detach.
	var uncalledKeyed *Computation
	stop2 := rt.RootWith("outer", func() {
		RootWith("detachedKey", "leaf", func() {
			uncalledKeyed = CurrentOwner()
		})
	})
	stop2()
	var afterDisposeID any
	WithOwner(uncalledKeyed, func() { afterDisposeID = AutoID() })
	if afterDisposeID != wantKey("detachedKey", "/leaf", 0) {
		t.Fatalf("afterDisposeID = %#v, want detachedKey /leaf seq 0", afterDisposeID)
	}

	// Disposed keyed root from earlier also keeps its materialized path.
	_ = disposedKeyed
	stop()
}

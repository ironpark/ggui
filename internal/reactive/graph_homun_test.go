package reactive

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
)

const (
	dagStateCount = 3
	dagMaxDerived = 10
	dagMaxOwners  = 8
	dagMaxSubs    = 16
)

type eqMode int

const (
	eqDefault eqMode = iota
	eqMod3
	eqAlwaysNotify
)

func eqFunc(mode eqMode) func(a, b int) bool {
	switch mode {
	case eqMod3:
		return func(a, b int) bool { return a%3 == b%3 }
	case eqAlwaysNotify:
		return nil
	default:
		return func(a, b int) bool { return a == b }
	}
}

func eqAccepts(mode eqMode, cur, next int) bool {
	switch mode {
	case eqMod3:
		return cur%3 == next%3
	case eqAlwaysNotify:
		return false
	default:
		return cur == next
	}
}

type derivedKind int

const (
	derivedAdd derivedKind = iota
	derivedDiamondDiff
	derivedParityCutoff
	derivedClampMul
	derivedBranchIf
	derivedUntrackSecond
	derivedPeekSecond
)

func evalDerived(kind derivedKind, a, b, c int) int {
	switch kind {
	case derivedAdd:
		return a + b
	case derivedDiamondDiff:
		return a - b
	case derivedParityCutoff:
		return a & 1
	case derivedClampMul:
		return max(min(a, 2), -2) * b
	case derivedBranchIf:
		if (c & 1) == 0 {
			return a
		}
		return b
	case derivedUntrackSecond, derivedPeekSecond:
		return a + b
	default:
		return a
	}
}

type subKind int

const (
	subObserve subKind = iota
	subEffect
	subWatch
)

type hNode struct {
	isState bool
	sig     *StateValue[int]
	memo    *DerivedValue[int]
	eq      eqMode

	kind     derivedKind
	inA, inB int
	inC      int // branch selector for derivedBranchIf

	disposed    bool
	modelVal    int // latest committed value according to eqMode
	hasComputed bool
	computes    int
}

type hOwner struct {
	id         int
	comp       *Computation
	dispose    func()
	parent     int // -1 for root
	persistent bool
	disposed   bool
	children   []int
	subs       []int
}

type hSub struct {
	id            int
	ownerID       int
	nodeIdx       int
	kind          subKind
	dispose       func()
	disposed      bool
	hasSeen       bool
	seen          int
	runs          int
	pendingClears int
	cleanupLog    []int
	expectedClean int
	needsFlush    bool // true when mounted as Effect/Watch before first FlushUsers
}

type dagHarnessHomun struct {
	rt           *Runtime
	nodes        []*hNode
	owners       []*hOwner
	subs         []*hSub
	pulled       bool
	stateDirtied [dagStateCount]bool
}

func newDAGHarnessHomun(eqModes [dagStateCount]eqMode) *dagHarnessHomun {
	rt := NewRuntime()
	h := &dagHarnessHomun{rt: rt}
	for i := range dagStateCount {
		s := State(i)
		if eqModes[i] != eqDefault {
			s.WithEqual(eqFunc(eqModes[i]))
		}
		h.nodes = append(h.nodes, &hNode{
			isState:     true,
			sig:         s,
			eq:          eqModes[i],
			modelVal:    i,
			hasComputed: true,
		})
	}
	var rootComp *Computation
	dispose := rt.Root(func() {
		rootComp = CurrentOwner()
	})
	h.owners = append(h.owners, &hOwner{
		id:         0,
		comp:       rootComp,
		dispose:    dispose,
		parent:     -1,
		persistent: true,
	})
	return h
}

func (h *dagHarnessHomun) liveOwners() []*hOwner {
	var out []*hOwner
	for _, o := range h.owners {
		if !o.disposed {
			out = append(out, o)
		}
	}
	return out
}

func (h *dagHarnessHomun) markOwnerDisposed(ownerID int) {
	o := h.owners[ownerID]
	if o.disposed {
		return
	}
	o.disposed = true
	for _, subID := range o.subs {
		h.subs[subID].disposed = true
	}
	for _, childID := range o.children {
		h.markOwnerDisposed(childID)
	}
}

func (h *dagHarnessHomun) expectedLiveCount() int {
	total := 0
	for _, o := range h.owners {
		if !o.disposed {
			total++
		}
	}
	for _, s := range h.subs {
		if !s.disposed {
			total++
		}
	}
	return total
}

func (h *dagHarnessHomun) readNodeReactive(idx int) int {
	n := h.nodes[idx]
	if n.isState {
		return Get(n.sig)
	}
	return Get(n.memo)
}

func (h *dagHarnessHomun) peekNodeReactive(idx int) int {
	n := h.nodes[idx]
	if n.isState {
		return Peek(n.sig)
	}
	return Peek(n.memo)
}

func (h *dagHarnessHomun) checkFlush(t *homun.T) {
	t.Helper()
	before := make([]int, len(h.subs))
	for i, s := range h.subs {
		s.runs = 0
		before[i] = s.seen
	}
	if !h.rt.Flush() {
		t.FailureID("reactive:unsettled_acyclic")
		t.Fatalf("acyclic DAG did not settle")
	}
	h.rt.FlushUsers(nil)
	if h.rt.FlushUsers(nil) {
		t.FailureID("reactive:extra_user_pass")
		t.Fatalf("extra FlushUsers pass ran after settling")
	}
	if !h.rt.Settled() {
		t.FailureID("reactive:not_settled")
		t.Fatalf("runtime reports unsettled after Flush")
	}
	if got, want := h.rt.Live(), h.expectedLiveCount(); got != want {
		t.FailureID("reactive:live_count_mismatch")
		t.Fatalf("rt.Live() = %d, want %d", got, want)
	}
	for i, n := range h.nodes {
		if n.isState || n.disposed {
			continue
		}
		want := h.evalNodeModel(i)
		prevComputes := n.computes
		got := Peek(n.memo)
		if got != want {
			t.FailureID("reactive:value_mismatch")
			t.Fatalf("node %d (kind=%d eq=%d): Peek=%d want model=%d", i, n.kind, n.eq, got, want)
		}
		if n.memo.connected && n.computes != prevComputes {
			t.FailureID("reactive:recompute_after_flush")
			t.Fatalf("connected node %d recomputed on Peek after Flush", i)
		}
	}
	for i, s := range h.subs {
		if s.disposed {
			if s.runs != 0 {
				t.FailureID("reactive:disposed_sub_ran")
				t.Fatalf("disposed subscriber %d ran %d times", i, s.runs)
			}
			continue
		}
		if !s.hasSeen {
			t.FailureID("reactive:sub_never_ran")
			t.Fatalf("live subscriber %d never ran", i)
		}
		n := h.nodes[s.nodeIdx]
		if !n.isState && !n.disposed && n.memo.connected {
			if s.seen != n.modelVal {
				t.FailureID("reactive:sub_value_mismatch")
				t.Fatalf("subscriber %d (kind=%d node=%d): saw %d want %d", i, s.kind, s.nodeIdx, s.seen, n.modelVal)
			}
		}
		if n.isState && s.seen != n.modelVal {
			t.FailureID("reactive:sub_state_mismatch")
			t.Fatalf("subscriber %d on state %d: saw %d want %d", i, s.nodeIdx, s.seen, n.modelVal)
		}
		if !h.pulled && !s.needsFlush && s.runs == 1 && before[i] == s.seen && n.eq != eqAlwaysNotify {
			if n.isState && !h.stateDirtied[s.nodeIdx] {
				t.FailureID("reactive:spurious_rerun")
				t.Fatalf("subscriber %d spuriously re-ran on unchanged state value %d", i, s.seen)
			}
		}
		if s.runs > 1 {
			t.FailureID("reactive:double_run_in_flush")
			t.Fatalf("subscriber %d ran %d times in one acyclic flush", i, s.runs)
		}
		s.needsFlush = false
	}
	clear(h.stateDirtied[:])
	h.pulled = false
}

func (h *dagHarnessHomun) closeAll(t *homun.T) {
	t.Helper()
	h.owners[0].dispose()
	h.owners[0].dispose() // idempotent
	h.markOwnerDisposed(0)
	for i := len(h.nodes) - 1; i >= 0; i-- {
		n := h.nodes[i]
		if !n.isState && !n.disposed {
			n.memo.Dispose()
			n.memo.Dispose()
			n.disposed = true
		}
	}
	if got := h.rt.Count(); got != 0 {
		t.FailureID("reactive:leak_count")
		t.Fatalf("after closing root, rt.Count() = %d, want 0", got)
	}
	if got := h.rt.Live(); got != 0 {
		t.FailureID("reactive:leak_live")
		t.Fatalf("after closing root, rt.Live() = %d, want 0", got)
	}
	for i, n := range h.nodes {
		if n.isState && stateSubCount(n.sig) != 0 {
			t.FailureID("reactive:leak_state_subs")
			t.Fatalf("after closing root, state %d retained %d subs", i, stateSubCount(n.sig))
		}
		if !n.isState && (n.memo.connected || stateSubCount(n.memo.sig) != 0 || len(n.memo.eff.sources) != 0) {
			t.FailureID("reactive:leak_derived_subs")
			t.Fatalf("after closing root, derived %d stayed connected", i)
		}
	}
}

func checkCleanScope(t *homun.T, where string) {
	t.Helper()
	if CurrentOwner() != nil {
		t.FailureID("reactive:scope_owner_leak")
		t.Fatalf("%s: CurrentOwner leaked", where)
	}
	if LayoutDepth() != 0 || InLayout() {
		t.FailureID("reactive:layout_depth_leak")
		t.Fatalf("%s: LayoutDepth = %d, want 0", where, LayoutDepth())
	}
	if Recording() {
		t.FailureID("reactive:recorder_leak")
		t.Fatalf("%s: Measure recorder leaked", where)
	}
	if sc := CurrentScope(); sc != nil {
		t.FailureID("reactive:scope_leak")
		t.Fatalf("%s: CurrentScope not evicted after scope exit", where)
	}
}

// runDAGLifecycleProperty checks pure dynamic DAG invariants plus isolated
// panic recovery, nested cleanup LIFO, mid-Flush disposal, re-entrant Flush,
// and AfterLayout/Measure/LayoutGen isolation.
func runDAGLifecycleProperty(t *homun.T) {
	// Ensure clean entry state even if called across iterations.
	defer checkCleanScope(t, "property_exit")

	var eqModes [dagStateCount]eqMode
	for i := range dagStateCount {
		eqModes[i] = eqMode(t.Draw(fmt.Sprintf("state_eq_%d", i), gen.IntRange(0, 2)))
	}
	h := newDAGHarnessHomun(eqModes)
	defer h.closeAll(t)

	allOps := []string{
		"write",
		"add_derived",
		"add_sub",
		"add_root",
		"dispose_root",
		"dispose_derived",
		"flush",
		"peek_untrack",
		"panic_derived",
		"panic_cleanup",
		"panic_disconnect",
		"derived_disposes_listener",
		"reentrant_flush",
		"mid_flush_dispose",
		"after_layout",
	}

	opGen := gen.Weighted(
		gen.Weight(5, gen.Const("write")),
		gen.Weight(5, gen.Const("add_derived")),
		gen.Weight(5, gen.Const("add_sub")),
		gen.Weight(3, gen.Const("add_root")),
		gen.Weight(3, gen.Const("dispose_root")),
		gen.Weight(2, gen.Const("dispose_derived")),
		gen.Weight(4, gen.Const("flush")),
		gen.Weight(3, gen.Const("peek_untrack")),
		gen.Weight(2, gen.Const("panic_derived")),
		gen.Weight(2, gen.Const("panic_cleanup")),
		gen.Weight(2, gen.Const("panic_disconnect")),
		gen.Weight(2, gen.Const("derived_disposes_listener")),
		gen.Weight(2, gen.Const("reentrant_flush")),
		gen.Weight(2, gen.Const("mid_flush_dispose")),
		gen.Weight(2, gen.Const("after_layout")),
	)

	steps := t.Draw("steps", gen.IntRange(6, 28))
	// Track whether an unobserved derived might have been dirtied in a way our
	// simple pure-graph propagation intentionally resets on flush.
	dirtyModel := make([]bool, dagStateCount+dagMaxDerived)

	// Keep the pure DAG oracle tight: re-evaluate live deriveds lazily only when
	// needed; untrack/peek deriveds are verified with exact snapshot checks below.
	for step := range steps {
		op := t.Draw("op", opGen)
		t.CoverOneOf("op", 1, op, allOps...)
		_ = step

		switch op {
		case "write":
			idx := t.Draw("w_idx", gen.IntRange(0, dagStateCount-1))
			val := t.Draw("w_val", gen.IntRange(-8, 8))
			n := h.nodes[idx]
			beforeStateGen := StateGen()
			beforeLayoutGen := LayoutGen()
			Set(n.sig, val)
			if !eqAccepts(n.eq, n.modelVal, val) {
				n.modelVal = val
				h.stateDirtied[idx] = true
				if StateGen() == beforeStateGen || LayoutGen() == beforeLayoutGen {
					t.FailureID("reactive:gen_not_bumped")
					t.Fatalf("changing state %d did not advance StateGen/LayoutGen", idx)
				}
				dirtyModel[idx] = true
			} else {
				if StateGen() != beforeStateGen || LayoutGen() != beforeLayoutGen {
					t.FailureID("reactive:gen_bumped_equal")
					t.Fatalf("equal write to state %d bumped StateGen/LayoutGen", idx)
				}
			}

		case "add_derived":
			if len(h.nodes) >= dagStateCount+dagMaxDerived {
				continue
			}
			kind := derivedKind(t.Draw("d_kind", gen.IntRange(0, int(derivedPeekSecond))))
			eq := eqMode(t.Draw("d_eq", gen.IntRange(0, 2)))
			inA := t.Draw("d_a", gen.IntRange(0, len(h.nodes)-1))
			inB := t.Draw("d_b", gen.IntRange(0, len(h.nodes)-1))
			inC := t.Draw("d_c", gen.IntRange(0, len(h.nodes)-1))
			// Keep untrack/peek deriveds out of the pure DAG oracle's automatic flush check
			// by using them directly in deterministic snapshot verification below, or compute
			// only simple tracked combinations inside the main graph.
			if kind == derivedUntrackSecond || kind == derivedPeekSecond {
				checkUntrackPeekDerived(t, kind, inA == inB)
				continue
			}
			// Keep pure-model deriveds free of eqAlwaysNotify/eqMod3 interactions on uncomputed
			// upstream chains only by evaluating live nodes directly before attaching.
			node := &hNode{
				eq:   eq,
				kind: kind,
				inA:  inA,
				inB:  inB,
				inC:  inC,
			}
			nodes := h.nodes
			node.memo = Derived(func() int {
				node.computes++
				a := h.readNodeReactive(inA)
				var b, c int
				switch kind {
				case derivedAdd, derivedDiamondDiff, derivedClampMul:
					b = h.readNodeReactive(inB)
				case derivedBranchIf:
					c = h.readNodeReactive(inC)
					if (c & 1) == 0 {
						return a
					}
					return h.readNodeReactive(inB)
				}
				return evalDerived(kind, a, b, c)
			})
			_ = nodes
			if eq != eqDefault {
				node.memo.WithEqual(eqFunc(eq))
			}
			h.nodes = append(h.nodes, node)
			// Verify lazy creation: no computes and no upstream subscriptions.
			if node.computes != 0 || node.memo.connected {
				t.FailureID("reactive:eager_derived")
				t.Fatalf("new Derived computed eagerly or connected before observation")
			}

		case "add_sub":
			if len(h.subs) >= dagMaxSubs {
				continue
			}
			live := h.liveOwners()
			owner := live[t.Draw("sub_owner", gen.IntRange(0, len(live)-1))]
			nodeIdx := t.Draw("sub_node", gen.IntRange(0, len(h.nodes)-1))
			kind := subKind(t.Draw("sub_kind", gen.IntRange(0, int(subWatch))))
			numCleanups := t.Draw("sub_cleanups", gen.IntRange(0, 2))
			sub := &hSub{
				id:            len(h.subs),
				ownerID:       owner.id,
				nodeIdx:       nodeIdx,
				kind:          kind,
				expectedClean: numCleanups,
				needsFlush:    kind != subObserve,
			}
			record := func(v int) {
				if sub.disposed {
					t.FailureID("reactive:disposed_sub_ran")
					t.Fatalf("disposed sub %d ran with value %d", sub.id, v)
				}
				sub.hasSeen = true
				sub.seen = v
				sub.runs++
			}
			registerCleanups := func() {
				sub.cleanupLog = sub.cleanupLog[:0]
				for ci := range numCleanups {
					OnCleanup(func() {
						if CurrentOwner() != nil {
							t.FailureID("reactive:cleanup_has_owner")
							t.Fatalf("OnCleanup ran with non-nil CurrentOwner")
						}
						sub.cleanupLog = append(sub.cleanupLog, ci)
					})
				}
			}
			WithOwner(owner.comp, func() {
				switch kind {
				case subObserve:
					sub.dispose = Observe(func() {
						v := h.readNodeReactive(nodeIdx)
						record(v)
						registerCleanups()
					})
				case subEffect:
					sub.dispose = Effect(func() Cleanup {
						v := h.readNodeReactive(nodeIdx)
						record(v)
						registerCleanups()
						return func() { sub.pendingClears++ }
					})
				case subWatch:
					if h.nodes[nodeIdx].isState {
						sub.dispose = Watch(h.nodes[nodeIdx].sig, record)
					} else {
						sub.dispose = Watch(h.nodes[nodeIdx].memo, record)
					}
				}
			})
			owner.subs = append(owner.subs, sub.id)
			h.subs = append(h.subs, sub)
			h.pulled = true
			if kind == subObserve {
				h.evalNodeModel(nodeIdx)
			}
			clear(dirtyModel)

		case "add_root":
			if len(h.owners) >= dagMaxOwners {
				continue
			}
			live := h.liveOwners()
			parent := live[t.Draw("r_parent", gen.IntRange(0, len(live)-1))]
			persistent := t.Draw("r_persist", gen.Bool())
			var childComp *Computation
			var dispose func()
			WithOwner(parent.comp, func() {
				if persistent {
					dispose = Root(func() { childComp = CurrentOwner() })
				} else {
					dispose = RootWith(nil, fmt.Sprintf("r%d", len(h.owners)), func() { childComp = CurrentOwner() })
				}
			})
			child := &hOwner{
				id:         len(h.owners),
				comp:       childComp,
				dispose:    dispose,
				parent:     parent.id,
				persistent: persistent,
			}
			parent.children = append(parent.children, child.id)
			h.owners = append(h.owners, child)

		case "dispose_root":
			live := h.liveOwners()
			if len(live) <= 1 {
				continue
			}
			// Pick a non-root owner (index >= 1).
			target := live[t.Draw("dr_idx", gen.IntRange(1, len(live)-1))]
			target.dispose()
			target.dispose() // idempotent
			h.markOwnerDisposed(target.id)
			for _, subID := range target.subs {
				s := h.subs[subID]
				if s.kind != subWatch && s.expectedClean > 0 && s.hasSeen {
					want := make([]int, s.expectedClean)
					for i := range s.expectedClean {
						want[i] = s.expectedClean - 1 - i
					}
					if !slices.Equal(s.cleanupLog, want) {
						t.FailureID("reactive:cleanup_order")
						t.Fatalf("sub %d cleanup order = %v, want reverse %v", s.id, s.cleanupLog, want)
					}
				}
			}

		case "dispose_derived":
			if len(h.nodes) <= dagStateCount {
				continue
			}
			idx := t.Draw("dd_idx", gen.IntRange(dagStateCount, len(h.nodes)-1))
			n := h.nodes[idx]
			if n.disposed {
				continue
			}
			wantFrozen := h.evalNodeModel(idx)
			frozen := Peek(n.memo)
			if frozen != wantFrozen {
				t.FailureID("reactive:dispose_derived_value_mismatch")
				t.Fatalf("node %d before Dispose: Peek=%d want model=%d", idx, frozen, wantFrozen)
			}
			n.memo.Dispose()
			n.memo.Dispose()
			n.disposed = true
			n.modelVal = frozen
			n.hasComputed = true
			if n.memo.connected || len(n.memo.eff.sources) != 0 {
				t.FailureID("reactive:disposed_derived_connected")
				t.Fatalf("disposed derived %d remained connected", idx)
			}
			h.pulled = true

		case "flush":
			h.syncObservedModels()
			clear(dirtyModel)
			h.checkFlush(t)

		case "peek_untrack":
			idx := t.Draw("p_idx", gen.IntRange(0, len(h.nodes)-1))
			want := h.evalNodeModel(idx)
			val := h.peekNodeReactive(idx)
			if val != want {
				t.FailureID("reactive:peek_model_mismatch")
				t.Fatalf("node %d: Peek=%d want model=%d", idx, val, want)
			}
			gotU := Untrack(func() int { return h.readNodeReactive(idx) })
			if val != gotU {
				t.FailureID("reactive:peek_untrack_mismatch")
				t.Fatalf("node %d: Peek=%d != Untrack(Get)=%d", idx, val, gotU)
			}
			// Check Measure records Untrack(Get) without subscribing any listener.
			var measured int
			Measure(func(LayoutSource, uint64) { measured++ }, func() {
				_ = Untrack(func() int { return h.readNodeReactive(idx) })
			})
			if measured != 1 {
				t.FailureID("reactive:measure_untrack_missed")
				t.Fatalf("Measure saw %d reads for Untrack(Get(node %d)), want 1", measured, idx)
			}
			h.pulled = true

		case "panic_derived":
			panicTracked := t.Draw("pd_tracked", gen.Bool())
			panicOnRetry := t.Draw("pd_retry", gen.Bool())
			checkDerivedPanicRecovery(t, panicTracked, panicOnRetry)

		case "panic_cleanup":
			numCleanups := t.Draw("pc_cleanups", gen.IntRange(2, 4))
			panicIdx := t.Draw("pc_idx", gen.IntRange(0, numCleanups-1))
			withSibling := t.Draw("pc_sibling", gen.Bool())
			checkCleanupPanicResilience(t, numCleanups, panicIdx, withSibling)

		case "panic_disconnect":
			checkDisconnectPanicChain(t)

		case "derived_disposes_listener":
			checkDerivedDisposesListener(t)

		case "reentrant_flush":
			panicAfterInner := t.Draw("rf_panic", gen.Bool())
			checkReentrantFlush(t, panicAfterInner)

		case "mid_flush_dispose":
			disposeSelf := t.Draw("mfd_self", gen.Bool())
			checkMidFlushDispose(t, disposeSelf)

		case "after_layout":
			nestLayout := t.Draw("al_nest", gen.Bool())
			panicCommit := t.Draw("al_panic", gen.Bool())
			reenterCommit := t.Draw("al_reenter", gen.Bool())
			checkAfterLayoutIsolation(t, nestLayout, panicCommit, reenterCommit)
		}

		if h.rt.Live() != h.expectedLiveCount() {
			t.FailureID("reactive:live_count_drift")
			t.Fatalf("after op %q: rt.Live()=%d want %d", op, h.rt.Live(), h.expectedLiveCount())
		}
	}

	h.syncObservedModels()
	h.checkFlush(t)
}

func (h *dagHarnessHomun) evalNodeModel(idx int) int {
	n := h.nodes[idx]
	if n.isState || n.disposed {
		return n.modelVal
	}
	a := h.evalNodeModel(n.inA)
	var b, c int
	switch n.kind {
	case derivedAdd, derivedDiamondDiff, derivedClampMul:
		b = h.evalNodeModel(n.inB)
	case derivedBranchIf:
		c = h.evalNodeModel(n.inC)
		if (c & 1) == 0 {
			raw := a
			h.storeDerivedModel(n, raw)
			return n.modelVal
		}
		raw := h.evalNodeModel(n.inB)
		h.storeDerivedModel(n, raw)
		return n.modelVal
	}
	raw := evalDerived(n.kind, a, b, c)
	h.storeDerivedModel(n, raw)
	return n.modelVal
}

func (h *dagHarnessHomun) storeDerivedModel(n *hNode, raw int) {
	if !n.hasComputed {
		if eqAccepts(n.eq, 0, raw) {
			n.modelVal = 0
		} else {
			n.modelVal = raw
		}
		n.hasComputed = true
		return
	}
	if !eqAccepts(n.eq, n.modelVal, raw) {
		n.modelVal = raw
	}
}

func (h *dagHarnessHomun) syncObservedModels() {
	for i, n := range h.nodes {
		if !n.isState && !n.disposed && n.memo.connected {
			h.evalNodeModel(i)
		}
	}
	for _, s := range h.subs {
		if !s.disposed {
			h.evalNodeModel(s.nodeIdx)
		}
	}
}

func checkUntrackPeekDerived(t *homun.T, kind derivedKind, same bool) {
	t.Helper()
	rt := NewRuntime()
	a, b := State(1), State(10)
	if same {
		b = a
	}
	computes := 0
	d := Derived(func() int {
		computes++
		av := Get(a)
		var bv int
		if kind == derivedUntrackSecond {
			bv = Untrack(func() int { return Get(b) })
		} else {
			bv = Peek(b)
		}
		return av + bv
	})
	defer d.Dispose()

	var seen int
	dispose := rt.Root(func() {
		Observe(func() { seen = Get(d) })
	})
	defer dispose()

	wantInit := 1 + Peek(b)
	if seen != wantInit {
		t.FailureID("reactive:untrack_derived_init")
		t.Fatalf("initial seen=%d want %d", seen, wantInit)
	}
	if !same {
		prevC := computes
		Set(b, 25)
		if !rt.Flush() {
			t.FailureID("reactive:unsettled_acyclic")
			t.Fatalf("flush did not settle")
		}
		if computes != prevC || seen != wantInit {
			t.FailureID("reactive:untrack_derived_subscribed")
			t.Fatalf("untracked/peeked dependency triggered recompute: computes %d->%d seen=%d", prevC, computes, seen)
		}
		Set(a, 5)
		if !rt.Flush() {
			t.FailureID("reactive:unsettled_acyclic")
			t.Fatalf("flush did not settle")
		}
		if seen != 30 {
			t.FailureID("reactive:untrack_derived_stale_snap")
			t.Fatalf("after tracked input change, seen=%d want 30", seen)
		}
	} else {
		Set(a, 5)
		if !rt.Flush() {
			t.FailureID("reactive:unsettled_acyclic")
			t.Fatalf("flush did not settle")
		}
		if seen != 10 {
			t.FailureID("reactive:untrack_same_state")
			t.Fatalf("same-state untrack/peek derived saw %d want 10", seen)
		}
	}
}

func checkDerivedPanicRecovery(t *homun.T, tracked, panicOnRetry bool) {
	t.Helper()
	rt := NewRuntime()
	src := State(0)
	boom := true
	d := Derived(func() int {
		v := Get(src)
		if boom {
			panic("derived boom")
		}
		return v * 3
	})
	defer d.Dispose()

	if tracked {
		var seen int
		dispose := rt.Root(func() {
			func() {
				defer func() { _ = recover() }()
				Observe(func() {
					seen = Get(d)
				})
			}()
		})
		defer dispose()
		// After panicking on the first tracked read (before Observe subscribed to d.sig),
		// d.sig has zero subscribers so d must NOT remain connected to src.
		if stateSubCount(d.sig) == 0 && (d.connected || stateSubCount(src) != 0) {
			t.FailureID("reactive:panic_derived_leaked_connection")
			t.Fatalf("panicking first tracked Get(d) left d connected with 0 subs: connected=%v srcSubs=%d",
				d.connected, stateSubCount(src))
		}
		if panicOnRetry {
			_ = panicOf(func() { _ = Get(d) })
		}
		boom = false
		Set(src, 4)
		if !rt.Flush() {
			t.FailureID("reactive:unsettled_after_panic")
			t.Fatalf("flush did not settle after derived panic recovery")
		}
		if got := Get(d); got != 12 {
			t.FailureID("reactive:panic_derived_bad_recovery")
			t.Fatalf("after recovery Get(d)=%d want 12 (seen=%d)", got, seen)
		}
		return
	}

	_ = panicOf(func() { _ = Get(d) })
	if d.connected || stateSubCount(src) != 0 {
		t.FailureID("reactive:panic_derived_untracked_connected")
		t.Fatalf("untracked panicking Derived stayed connected: connected=%v srcSubs=%d",
			d.connected, stateSubCount(src))
	}
	boom = false
	Set(src, 5)
	if got := Get(d); got != 15 {
		t.FailureID("reactive:panic_derived_bad_recovery")
		t.Fatalf("untracked recovery Get(d)=%d want 15", got)
	}
}

func checkCleanupPanicResilience(t *homun.T, numCleanups, panicIdx int, withSibling bool) {
	t.Helper()
	rt := NewRuntime()
	s := State(0)
	var ran []int
	var sibComp *Computation
	sibRuns := 0

	dispose := rt.Root(func() {
		if withSibling {
			RootWith(nil, "sib1", func() {
				OnCleanup(func() { panic("child1 cleanup boom") })
			})
			RootWith(nil, "sib2", func() {
				sibComp = CurrentOwner()
				Observe(func() {
					_ = Get(s)
					sibRuns++
				})
			})
		}
		for i := range numCleanups {
			OnCleanup(func() {
				ran = append(ran, i)
				if i == panicIdx {
					panic("cleanup boom")
				}
			})
		}
	})

	_ = panicOf(dispose)

	if withSibling && sibComp != nil {
		if sibComp.Disposed() {
			before := sibRuns
			Set(s, 1)
			rt.Flush()
			if sibRuns != before || stateSubCount(s) != 0 || rt.Count() != 0 || rt.Live() != 0 {
				t.FailureID("reactive:panic_cleanup_sibling_leak")
				t.Fatalf("sibling marked Disposed=%v still leaked: runs %d->%d srcSubs=%d count=%d live=%d",
					sibComp.Disposed(), before, sibRuns, stateSubCount(s), rt.Count(), rt.Live())
			}
		}
	}
	if len(ran) != numCleanups {
		t.FailureID("reactive:panic_cleanup_dropped")
		t.Fatalf("panicking cleanup dropped remaining cleanups: ran=%v (len %d), want %d",
			ran, len(ran), numCleanups)
	}
	for i, got := range ran {
		want := numCleanups - 1 - i
		if got != want {
			t.FailureID("reactive:cleanup_order")
			t.Fatalf("cleanup ran %v, want reverse order", ran)
		}
	}
}

func checkDisconnectPanicChain(t *homun.T) {
	t.Helper()
	rt := NewRuntime()
	src := State(1)
	d1 := Derived(func() int { return Get(src) + 1 })
	d2 := Derived(func() int { return Get(d1) * 2 })
	defer func() {
		d2.Dispose()
		d1.Dispose()
	}()
	SetOnDisconnect(d2, func() { panic("d2 disconnect boom") })

	dispose := rt.Root(func() {
		Observe(func() { _ = Get(d2) })
	})
	_ = panicOf(dispose)
	if d1.connected || stateSubCount(src) != 0 {
		t.FailureID("reactive:panic_disconnect_chain_leak")
		t.Fatalf("panicking d2.onDisconnect left upstream d1 connected: d1.connected=%v srcSubs=%d",
			d1.connected, stateSubCount(src))
	}
}

func checkDerivedDisposesListener(t *homun.T) {
	t.Helper()
	rt := NewRuntime()
	src := State(1)
	var stop func()
	d := Derived(func() int {
		v := Get(src)
		if stop != nil {
			stop()
		}
		return v * 2
	})
	defer d.Dispose()

	rootDispose := rt.Root(func() {
		Observe(func() {
			obs := CurrentOwner()
			stop = obs.dispose
			_ = Get(d)
		})
	})
	rootDispose()
	if d.connected || stateSubCount(src) != 0 || stateSubCount(d.sig) != 0 {
		t.FailureID("reactive:derived_disposes_listener_leak")
		t.Fatalf("Derived that disposed its first listener stayed connected: connected=%v srcSubs=%d cellSubs=%d",
			d.connected, stateSubCount(src), stateSubCount(d.sig))
	}
}

func checkReentrantFlush(t *homun.T, panicAfterInner bool) {
	t.Helper()
	rt := NewRuntime()
	s := State(0)
	var obs2Runs int
	didReenter := false

	dispose := rt.Root(func() {
		Observe(func() {
			v := Get(s)
			if v == 1 && !didReenter {
				didReenter = true
				_ = rt.Flush()
				if panicAfterInner {
					panic("post-reentrant boom")
				}
			}
		})
		Observe(func() {
			if Get(s) == 1 {
				obs2Runs++
			}
		})
	})
	defer dispose()

	Set(s, 1)
	if panicAfterInner {
		_ = panicOf(func() { rt.Flush() })
	} else {
		rt.Flush()
	}
	if !rt.Flush() {
		t.FailureID("reactive:reentrant_flush_unsettled")
		t.Fatalf("Flush after reentrant Flush did not settle")
	}
	if obs2Runs != 1 {
		t.FailureID("reactive:reentrant_flush_dropped_observer")
		t.Fatalf("observer waiting in outer pass never ran after reentrant Flush (panic=%v): obs2Runs=%d settled=%v",
			panicAfterInner, obs2Runs, rt.Settled())
	}
}

func checkMidFlushDispose(t *homun.T, disposeSelf bool) {
	t.Helper()
	rt := NewRuntime()
	s := State(0)
	var stop1, stop2 func()
	obs2Runs := 0

	dispose := rt.Root(func() {
		stop1 = Observe(func() {
			if Get(s) == 1 {
				if disposeSelf {
					stop1()
				} else if stop2 != nil {
					stop2()
				}
			}
		})
		stop2 = Observe(func() {
			if Get(s) == 1 {
				obs2Runs++
			}
		})
	})
	defer dispose()

	Set(s, 1)
	if !rt.Flush() {
		t.FailureID("reactive:mid_flush_dispose_unsettled")
		t.Fatalf("mid-Flush dispose did not settle")
	}
	if !disposeSelf && obs2Runs != 0 {
		t.FailureID("reactive:disposed_sibling_ran_mid_flush")
		t.Fatalf("sibling disposed mid-Flush ran %d times", obs2Runs)
	}
	if disposeSelf && obs2Runs != 1 {
		t.FailureID("reactive:self_dispose_skipped_sibling")
		t.Fatalf("self-dispose mid-Flush prevented sibling from running: obs2Runs=%d", obs2Runs)
	}
}

func checkAfterLayoutIsolation(t *homun.T, nest, panicCommit, reenter bool) {
	t.Helper()
	baseState := StateGen()
	baseLayout := LayoutGen()
	var log []string
	s := State(0)

	run := func() {
		leave := EnterLayout()
		defer func() {
			// Ensure depth resets even if a commit panics.
			if r := recover(); r != nil {
				if LayoutDepth() != 0 {
					SetLayoutDepth(0)
				}
				panic(r)
			}
		}()
		AfterLayout("a", func() {
			log = append(log, "a1")
		})
		if nest {
			inner := EnterLayout()
			AfterLayout("b", func() {
				log = append(log, "b")
			})
			inner()
			if len(log) != 0 {
				t.FailureID("reactive:afterlayout_ran_early")
				t.Fatalf("inner layout exit ran commits %v", log)
			}
		}
		AfterLayout("a", func() {
			log = append(log, "a2")
			if reenter {
				inner := EnterLayout()
				AfterLayout("re", func() { log = append(log, "re") })
				inner()
			}
			if panicCommit {
				panic("commit boom")
			}
		})
		AfterLayout("c", func() {
			log = append(log, "c")
		})
		leave()
	}

	if panicCommit {
		_ = panicOf(run)
		if slices.Contains(log, "c") {
			t.FailureID("reactive:afterlayout_ran_after_panic")
			t.Fatalf("commit after panic ran: %v", log)
		}
	} else {
		run()
		if !slices.Contains(log, "a2") || slices.Contains(log, "a1") || !slices.Contains(log, "c") {
			t.FailureID("reactive:afterlayout_coalesce")
			t.Fatalf("unexpected AfterLayout log: %v", log)
		}
		if reenter && !slices.Contains(log, "re") {
			t.FailureID("reactive:afterlayout_reenter_dropped")
			t.Fatalf("reentrant AfterLayout commit dropped: %v", log)
		}
	}

	// Measure + RequestLayout isolation check: RequestLayout moves LayoutGen only.
	if StateGen() != baseState || LayoutGen() != baseLayout {
		t.FailureID("reactive:afterlayout_gen_drift")
		t.Fatalf("AfterLayout unexpectedly bumped gens")
	}
	var measured int
	Measure(func(LayoutSource, uint64) { measured++ }, func() {
		_ = Get(s)
		RequestLayout()
	})
	if measured != 1 {
		t.FailureID("reactive:measure_count")
		t.Fatalf("Measure saw %d reads, want 1", measured)
	}
	if StateGen() != baseState || LayoutGen() == baseLayout {
		t.FailureID("reactive:request_layout_gen")
		t.Fatalf("RequestLayout must bump LayoutGen only: state %d->%d layout %d->%d",
			baseState, StateGen(), baseLayout, LayoutGen())
	}
	// Verify Measure restores recorder even on panic.
	_ = panicOf(func() {
		Measure(func(LayoutSource, uint64) {}, func() { panic("measure boom") })
	})
	if Recording() {
		t.FailureID("reactive:measure_panic_leak")
		t.Fatalf("Measure recorder remained installed after panic")
	}
}

func TestReactiveDAGLifecycleHomun(t *testing.T) {
	homun.Check(t, runDAGLifecycleProperty,
		homun.WithPropID("reactive_dag_lifecycle"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithStrictCoverage(),
		homun.WithChecks(80),
	)
}

func FuzzReactiveDAGLifecycleHomun(f *testing.F) {
	homun.Fuzz(f, runDAGLifecycleProperty,
		homun.WithPropID("reactive_dag_lifecycle"),
	)
}

func TestReactiveMultiRuntimeSchedHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		nWorkers := t.Draw("workers", gen.IntRange(2, 4))
		writesPerWorker := t.Draw("writes", gen.IntRange(2, 6))
		sched.Run(t, sched.Config{
			PCTDepth:        2,
			DetectLockOrder: true,
			FailOnLockOrder: true,
		}, func(ctx context.Context) {
			var wg sched.WaitGroup
			var resMu sched.Mutex
			results := make([]error, nWorkers)
			tag := new(int)

			for w := range nWorkers {
				wg.Go(func() {
					defer func() {
						if r := recover(); r != nil {
							resMu.Lock()
							results[w] = fmt.Errorf("worker %d panicked: %v", w, r)
							resMu.Unlock()
						}
					}()
					rt := NewRuntime()
					MarkUIThread(rt)
					defer UnmarkUIThread(rt)

					SetRunningLoop(tag)
					defer ClearRunningLoop(tag)

					a := State(w * 10)
					b := State(1)
					d := Derived(func() int { return Get(a)*2 + Get(b) })
					defer d.Dispose()

					var obsSeen, effSeen, watchSeen, cleanups int
					var owner *Computation
					dispose := rt.Root(func() {
						owner = CurrentOwner()
						Observe(func() { obsSeen = Get(d) })
						Effect(func() Cleanup {
							effSeen = Get(d)
							return func() { cleanups++ }
						})
						Watch(d, func(v int) { watchSeen = v })
					})
					unreg := func() {}
					WithOwner(owner, func() {
						unreg = OnCleanupTicket(func() {})
					})
					defer unreg()

					for i := 1; i <= writesPerWorker; i++ {
						if ctx.Err() != nil {
							break
						}
						stGen := StateGen()
						Set(a, w*10+i)
						if StateGen() == stGen {
							resMu.Lock()
							results[w] = fmt.Errorf("worker %d: StateGen did not advance", w)
							resMu.Unlock()
							dispose()
							return
						}
						RequestLayout()
						layGen := LayoutGen()
						Measure(func(LayoutSource, uint64) {}, func() {
							_ = Get(d)
						})
						if LayoutGen() != layGen {
							resMu.Lock()
							results[w] = fmt.Errorf("worker %d: Measure/Derived bumped LayoutGen", w)
							resMu.Unlock()
							dispose()
							return
						}
						if !rt.Flush() {
							resMu.Lock()
							results[w] = fmt.Errorf("worker %d: Flush did not settle", w)
							resMu.Unlock()
							dispose()
							return
						}
						rt.FlushUsers(nil)
						want := (w*10+i)*2 + 1
						if obsSeen != want || effSeen != want || watchSeen != want {
							resMu.Lock()
							results[w] = fmt.Errorf("worker %d step %d: obs=%d eff=%d watch=%d want=%d",
								w, i, obsSeen, effSeen, watchSeen, want)
							resMu.Unlock()
							dispose()
							return
						}
						sched.Yield()
					}
					unreg()
					dispose()
					if rt.Count() != 0 || rt.Live() != 0 || stateSubCount(a) != 0 || stateSubCount(b) != 0 {
						resMu.Lock()
						results[w] = fmt.Errorf("worker %d leaked after dispose: count=%d live=%d subsA=%d subsB=%d",
							w, rt.Count(), rt.Live(), stateSubCount(a), stateSubCount(b))
						resMu.Unlock()
						return
					}
					if CurrentOwner() != nil || RunningLoop() != tag {
						resMu.Lock()
						results[w] = fmt.Errorf("worker %d scope mismatch: owner=%v loop=%v", w, CurrentOwner(), RunningLoop())
						resMu.Unlock()
						return
					}
					_ = cleanups
				})
			}
			wg.Wait()
			for _, err := range results {
				if err != nil {
					t.FailureID("reactive:sched_isolation")
					t.Fatalf("%v", err)
				}
			}
		})
		if got := ActiveScopeCount(); got != 0 {
			t.FailureID("reactive:sched_scope_leak")
			t.Fatalf("ActiveScopeCount() = %d after sched.Run, want 0", got)
		}
		t.CoverOneOf("sched_workers", 5, nWorkers, 2, 3, 4)
	}, homun.WithWorkers(1), homun.WithStrictCoverage(), homun.WithChecks(40))
}

func TestReactiveSubIndexLifecycleHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		rt := NewRuntime()
		s := State(0)
		d := Derived(func() int { return Get(s) * 2 })
		defer d.Dispose()

		type sub struct {
			stop     func()
			disposed bool
			seen     int
			runs     int
		}
		var subs []*sub
		rootDispose := rt.Root(func() {
			nInit := t.Draw("n_init", gen.IntRange(9, 18))
			for range nInit {
				item := &sub{}
				item.stop = Observe(func() {
					item.seen = Get(d)
					item.runs++
				})
				subs = append(subs, item)
			}
		})
		defer rootDispose()

		ops := t.Draw("ops", gen.IntRange(4, 24))
		curVal := 0
		for range ops {
			action := t.Draw("sub_op", gen.IntRange(0, 2))
			t.CoverOneOf("sub_op", 5, action, 0, 1, 2)
			switch action {
			case 0: // write
				curVal = t.Draw("val", gen.IntRange(-10, 10))
				Set(s, curVal)
				if !rt.Flush() {
					t.FailureID("reactive:subindex_unsettled")
					t.Fatal("flush did not settle")
				}
			case 1: // dispose one live sub (exercises subIndex swap-delete)
				var liveIdx []int
				for i, item := range subs {
					if !item.disposed {
						liveIdx = append(liveIdx, i)
					}
				}
				if len(liveIdx) == 0 {
					continue
				}
				pick := liveIdx[t.Draw("kill", gen.IntRange(0, len(liveIdx)-1))]
				subs[pick].stop()
				subs[pick].disposed = true
			case 2: // add a new sub
				if len(subs) >= 24 {
					continue
				}
				item := &sub{}
				rtDispose := rt.Root(func() {
					item.stop = Observe(func() {
						item.seen = Get(d)
						item.runs++
					})
				})
				item.stop = rtDispose
				subs = append(subs, item)
			}
			liveCount := 0
			for i, item := range subs {
				if item.disposed {
					continue
				}
				liveCount++
				if item.seen != curVal*2 {
					t.FailureID("reactive:subindex_mismatch")
					t.Fatalf("sub %d saw %d, want %d", i, item.seen, curVal*2)
				}
			}
			if got := stateSubCount(d.sig); got != liveCount {
				t.FailureID("reactive:subindex_count")
				t.Fatalf("cell subs=%d, want liveCount=%d", got, liveCount)
			}
		}

		for _, item := range subs {
			item.stop()
		}
		rootDispose()
		if stateSubCount(s) != 0 || stateSubCount(d.sig) != 0 || d.connected || rt.Count() != 0 {
			t.FailureID("reactive:subindex_leak")
			t.Fatalf("leak after teardown: stateSubs=%d cellSubs=%d connected=%v count=%d",
				stateSubCount(s), stateSubCount(d.sig), d.connected, rt.Count())
		}
	}, homun.WithStrictCoverage(), homun.WithChecks(60))
}

// Regression tests pinned from shrunk homun counterexamples mined in this package.

// Bug 1 (reactive:panic_cleanup_sibling_leak / reactive:panic_cleanup_dropped)
// Shrunk token pre-fix:
//
//	v1:94b47d32:11:ef5be2cf3ac0a9d5:0000000000000009000001
func TestRegressionCleanupPanicDisposesSiblingsAndRemainingCleanups(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(0)
	var ran []int
	var sibComp *Computation
	sibRuns := 0

	dispose := rt.Root(func() {
		RootWith(nil, "sib1", func() {
			OnCleanup(func() { panic("child1 cleanup boom") })
		})
		RootWith(nil, "sib2", func() {
			sibComp = CurrentOwner()
			Observe(func() {
				_ = Get(s)
				sibRuns++
			})
		})
		OnCleanup(func() { ran = append(ran, 0) })
		OnCleanup(func() {
			ran = append(ran, 1)
			panic("parent cleanup boom")
		})
	})

	if got := panicOf(dispose); got != "child1 cleanup boom" {
		t.Fatalf("dispose panic = %v, want first panic child1 cleanup boom", got)
	}
	if !sibComp.Disposed() {
		t.Fatal("expected sibling marked Disposed")
	}
	before := sibRuns
	Set(s, 1)
	rt.Flush()
	if sibRuns != before || stateSubCount(s) != 0 || rt.Count() != 0 || rt.Live() != 0 {
		t.Fatalf("sibling leaked after panicking cleanup: runs %d->%d srcSubs=%d count=%d live=%d",
			before, sibRuns, stateSubCount(s), rt.Count(), rt.Live())
	}
	if !slices.Equal(ran, []int{1, 0}) {
		t.Fatalf("parent cleanups ran %v, want [1 0]", ran)
	}
}

// Bug 2 (reactive:panic_derived_leaked_connection)
// Shrunk token pre-fix:
//
//	v1:94b47d32:16:c774f302dedd6807:00000000000000000000000000080100
func TestRegressionDerivedPanicFirstTrackedDisconnects(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	src := State(0)
	boom := true
	d := Derived(func() int {
		v := Get(src)
		if boom {
			panic("derived boom")
		}
		return v * 3
	})
	defer d.Dispose()

	dispose := rt.Root(func() {
		func() {
			defer func() { _ = recover() }()
			Observe(func() { _ = Get(d) })
		}()
	})
	defer dispose()

	if stateSubCount(d.sig) != 0 || d.connected || stateSubCount(src) != 0 {
		t.Fatalf("first tracked panic leaked connection: cellSubs=%d connected=%v srcSubs=%d",
			stateSubCount(d.sig), d.connected, stateSubCount(src))
	}
	boom = false
	Set(src, 4)
	if !rt.Flush() || Get(d) != 12 {
		t.Fatalf("recovery failed: Get(d)=%d, want 12", Get(d))
	}
}

// Bug 3 (reactive:reentrant_flush_dropped_observer)
// Shrunk token pre-fix:
//
//	v1:94b47d32:18:cb0dc5265388bc4f:000000000000000000000000000000000a01
func TestRegressionReentrantFlushPreservesOuterPass(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	s := State(0)
	obs2Runs := 0
	didReenter := false

	dispose := rt.Root(func() {
		Observe(func() {
			if Get(s) == 1 && !didReenter {
				didReenter = true
				_ = rt.Flush()
				panic("post-reentrant boom")
			}
		})
		Observe(func() {
			if Get(s) == 1 {
				obs2Runs++
			}
		})
	})
	defer dispose()

	Set(s, 1)
	if got := panicOf(func() { rt.Flush() }); got != "post-reentrant boom" {
		t.Fatalf("panic = %v, want post-reentrant boom", got)
	}
	if rt.Settled() {
		t.Fatal("rt.Settled() returned true while outer pass still held unrun observer")
	}
	if !rt.Flush() {
		t.Fatal("recovery Flush did not settle")
	}
	if obs2Runs != 1 {
		t.Fatalf("waiting observer ran %d times after recovery, want 1", obs2Runs)
	}
}

// Bug 4 (reactive:panic_disconnect_chain_leak)
// Shrunk token pre-fix:
//
//	v1:94b47d32:20:158477707b441795:000000000000000000000000000000000000000a
func TestRegressionDisconnectPanicDrainsUpstreamChain(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	src := State(1)
	d1 := Derived(func() int { return Get(src) + 1 })
	d2 := Derived(func() int { return Get(d1) * 2 })
	defer func() {
		d2.Dispose()
		d1.Dispose()
	}()
	SetOnDisconnect(d2, func() { panic("d2 disconnect boom") })

	dispose := rt.Root(func() {
		Observe(func() { _ = Get(d2) })
	})
	if got := panicOf(dispose); got != "d2 disconnect boom" {
		t.Fatalf("dispose panic = %v, want d2 disconnect boom", got)
	}
	if d1.connected || stateSubCount(src) != 0 {
		t.Fatalf("upstream d1 remained connected after d2.onDisconnect panic: d1.connected=%v srcSubs=%d",
			d1.connected, stateSubCount(src))
	}
}

// Bug 5 (reactive:derived_disposes_listener_leak)
// Shrunk token pre-fix:
//
//	v1:94b47d32:8:0538a11791068f29:000000000000000b
func TestRegressionDerivedDisposingFirstListenerDisconnects(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	src := State(1)
	var stop func()
	d := Derived(func() int {
		v := Get(src)
		if stop != nil {
			stop()
		}
		return v * 2
	})
	defer d.Dispose()

	dispose := rt.Root(func() {
		Observe(func() {
			stop = CurrentOwner().dispose
			_ = Get(d)
		})
	})
	dispose()

	if d.connected || stateSubCount(src) != 0 || stateSubCount(d.sig) != 0 {
		t.Fatalf("Derived stayed connected after disposing its first listener: connected=%v srcSubs=%d cellSubs=%d",
			d.connected, stateSubCount(src), stateSubCount(d.sig))
	}
}

// Bug 6 (reactive:not_settled)
// Shrunk token pre-fix:
//
//	v1:94b47d32:64:aeb935a68502c0f5:0000000e00000000000000000000000001000000000000000001000000000000000005010501020003010004060a000000000000000000000000000000000001
func TestRegressionFlushUsersDerivedDoesNotUnsettle(t *testing.T) {
	t.Parallel()
	rt := NewRuntime()
	src := State(0)
	d := Derived(func() int { return Get(src) * 2 })
	defer d.Dispose()

	var seen int
	dispose := rt.Root(func() {
		Effect(func() Cleanup {
			seen = Get(d)
			return nil
		})
	})
	defer dispose()

	if !rt.Flush() {
		t.Fatal("initial Flush did not settle")
	}
	rt.FlushUsers(nil)
	if !rt.Settled() || seen != 0 {
		t.Fatalf("after initial flush: settled=%v seen=%d", rt.Settled(), seen)
	}

	Set(src, 1)
	if !rt.Flush() {
		t.Fatal("Flush after Set did not settle")
	}
	rt.FlushUsers(nil)
	if !rt.Settled() {
		t.Fatal("rt.Settled() returned false after FlushUsers refreshed a Derived for a user Effect")
	}
	if seen != 2 {
		t.Fatalf("seen = %d, want 2", seen)
	}
}

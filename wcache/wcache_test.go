package wcache

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"unsafe"
)

func hasPointers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func, reflect.Slice, reflect.String, reflect.Interface:
		return true
	case reflect.Array:
		return t.Len() > 0 && hasPointers(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if hasPointers(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}

func TestMetadataLayoutsArePointerFree(t *testing.T) {
	t.Parallel()
	if hasPointers(reflect.TypeFor[ownerHead]()) {
		t.Fatal("ownerHead must be pointer-free")
	}
	if hasPointers(reflect.TypeFor[slot[uint64, uint64]]()) {
		t.Fatal("slot[uint64, uint64] must be pointer-free for GC noscan")
	}
	// Fixed metadata overhead of slot (excluding K and V) must be 48 bytes with zero padding.
	if sz := unsafe.Sizeof(slot[struct{}, struct{}]{}); sz != 48 {
		t.Errorf("sizeof(slot[struct{}, struct{}]) = %d, want 48", sz)
	}
	if sz := unsafe.Sizeof(slot[uint64, uint64]{}); sz != 64 {
		t.Errorf("sizeof(slot[uint64, uint64]) = %d, want 64", sz)
	}
	// Backing element types of small, main, and ghost must be pointer-free.
	if hasPointers(reflect.TypeFor[uint32]()) || hasPointers(reflect.TypeFor[uint64]()) {
		t.Fatal("ring element types must be pointer-free")
	}
}

func TestZeroValueCacheUsable(t *testing.T) {
	t.Parallel()
	var c Cache[string, int]
	if c.Len() != 0 || c.Bytes() != 0 || c.LiveBytes() != 0 || c.PinnedLen() != 0 || c.PinnedBytes() != 0 {
		t.Fatal("zero cache metrics non-zero")
	}
	if _, ok := c.Get("missing"); ok {
		t.Fatal("Get on empty cache returned hit")
	}
	if _, ok := c.Peek("missing"); ok {
		t.Fatal("Peek on empty cache returned hit")
	}
	if c.Has("missing") || c.Touch("missing") || c.Pin("missing") || c.Unpin("missing") || c.Refs("missing") != 0 {
		t.Fatal("missing key operations returned unexpected true")
	}
	if _, ok := c.Delete("missing"); ok {
		t.Fatal("Delete on empty cache returned true")
	}
	if c.DeleteOwner(1, nil) != 0 || c.DeleteUnpinnedOwner(1, nil) != 0 || c.OwnerLen(1) != 0 {
		t.Fatal("owner ops on empty cache returned non-zero")
	}
	if c.Trim() != 0 || c.TrimTo(0, 0) != 0 || c.EvictOlderThan(100) != 0 {
		t.Fatal("trim/age ops on empty cache returned non-zero")
	}
	if _, ok := c.Value(0); ok {
		t.Fatal("Value(0) must return false")
	}
	c.Clear()

	h := c.Put("alpha", 42, 16, 7)
	if !h.Valid() {
		t.Fatal("Put returned invalid handle")
	}
	if v, ok := c.Value(h); !ok || v != 42 {
		t.Fatalf("Value(%d) = (%d, %v), want (42, true)", h, v, ok)
	}
	if gh, ok := c.GetHandle("alpha"); !ok || gh != h {
		t.Fatalf("GetHandle = (%d, %v), want (%d, true)", gh, ok, h)
	}
	if v, ok := c.Get("alpha"); !ok || v != 42 {
		t.Fatalf("Get = (%d, %v), want (42, true)", v, ok)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestS3FIFOPromotionGhostAndClockSecondChance(t *testing.T) {
	t.Parallel()
	var evicted []int
	c := New(Config[int, int]{
		MaxEntries: 10,
		SmallRatio: 0.20, // small budget = 2 entries
		OnEvict:    func(k, _ int) { evicted = append(evicted, k) },
	})

	// Insert 10 entries (all start in Small).
	for i := range 10 {
		c.Put(i, i*10, 1, 0)
	}
	// Access keys 0 and 1 so freq > 0 (will promote to Main); leave 2..9 at freq == 0.
	c.Get(0)
	c.Get(0) // freq = 2
	c.Get(1) // freq = 1

	// Insert key 10 -> triggers Small eviction:
	// 0 and 1 promote to Main (with freq reset to 0), 2 is evicted to Ghost!
	c.Put(10, 100, 1, 0)
	if !c.Has(0) || !c.Has(1) {
		t.Fatal("accessed keys 0 and 1 should have promoted to Main")
	}
	if c.Has(2) {
		t.Fatal("unaccessed key 2 should have been evicted from Small")
	}
	if len(evicted) != 1 || evicted[0] != 2 {
		t.Fatalf("evicted = %v, want [2]", evicted)
	}
	if c.mainCount != 2 {
		t.Fatalf("mainCount = %d, want 2", c.mainCount)
	}

	// Re-inserting key 2 hits the Ghost filter -> enters Main directly!
	c.Put(2, 20, 1, 0)
	if !c.Has(2) {
		t.Fatal("re-inserted key 2 missing")
	}
	idx2 := c.index[2]
	if c.slots[idx2].loc != locMain {
		t.Fatalf("re-inserted ghost key 2 loc = %d, want locMain (%d)", c.slots[idx2].loc, locMain)
	}

	// Give key 0 max frequency (3) in Main and verify CLOCK second-chance keeps it
	// while key 1 (freq 0) is evicted first when Main is forced to evict.
	c.Get(0)
	c.Get(0)
	c.Get(0) // freq saturates at 3
	if got := c.slots[c.index[0]].freq; got != 3 {
		t.Fatalf("key 0 freq = %d, want 3", got)
	}
	c.Get(0) // extra Get must stay saturated at 3
	if got := c.slots[c.index[0]].freq; got != 3 {
		t.Fatalf("key 0 saturated freq = %d, want 3", got)
	}

	// TrimTo 2 entries: Small empties first, then Main CLOCK evicts freq==0 entries
	// before key 0 (which gets 3 second chances).
	c.TrimTo(-1, 2)
	if !c.Has(0) {
		t.Fatal("hot Main key 0 (freq=3) was evicted before colder entries")
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

// referenceLRU is a minimal classic LRU used strictly for comparing scan-burst
// hit rates against S3-FIFO in tests and benchmarks.
type referenceLRU struct {
	cap   int
	order []int
	set   map[int]struct{}
}

func newReferenceLRU(capacity int) *referenceLRU {
	return &referenceLRU{cap: capacity, set: make(map[int]struct{}, capacity)}
}

func (l *referenceLRU) get(k int) bool {
	if _, ok := l.set[k]; !ok {
		return false
	}
	for i, v := range l.order {
		if v == k {
			copy(l.order[i:], l.order[i+1:])
			l.order[len(l.order)-1] = k
			break
		}
	}
	return true
}

func (l *referenceLRU) put(k int) {
	if l.get(k) {
		return
	}
	if len(l.order) >= l.cap {
		old := l.order[0]
		copy(l.order, l.order[1:])
		l.order = l.order[:len(l.order)-1]
		delete(l.set, old)
	}
	l.order = append(l.order, k)
	l.set[k] = struct{}{}
}

func TestS3FIFOScanResistanceVsLRU(t *testing.T) {
	t.Parallel()
	const (
		capacity   = 100
		hotSetSize = 80
		scanSize   = 1000 // 10x cache capacity one-hit scan burst
	)

	s3 := New(Config[int, int]{
		MaxEntries: capacity,
		SmallRatio: 0.10,
	})
	lru := newReferenceLRU(capacity)

	// Warm hot working set (80 items accessed twice each).
	for i := range hotSetSize {
		s3.Put(i, i, 100, 0)
		lru.put(i)
	}
	for range 2 {
		for i := range hotSetSize {
			s3.Get(i)
			lru.get(i)
		}
	}

	// 10x one-hit scan burst of cold keys.
	for i := range scanSize {
		cold := 10_000 + i
		s3.Put(cold, cold, 100, 0)
		lru.put(cold)
	}

	s3Hits, lruHits := 0, 0
	for i := range hotSetSize {
		if _, ok := s3.Get(i); ok {
			s3Hits++
		}
		if lru.get(i) {
			lruHits++
		}
	}

	if lruHits != 0 {
		t.Fatalf("expected LRU to be wiped out by 10x scan, got %d/%d hits", lruHits, hotSetSize)
	}
	if s3Hits < hotSetSize*9/10 {
		t.Fatalf("S3-FIFO scan resistance too low: %d/%d hot keys survived (want >= %d)",
			s3Hits, hotSetSize, hotSetSize*9/10)
	}
	if err := s3.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	// Weighted byte-budget scan resistance (variable weights, MaxEntries=0).
	ws3 := New(Config[int, int]{
		MaxBytes:   10_000,
		SmallRatio: 0.10,
	})
	for i := range 70 {
		ws3.Put(i, i, 100, 0) // 7,000 bytes hot set
	}
	for i := range 70 {
		ws3.Get(i)
	}
	for i := range 1000 {
		ws3.Put(100_000+i, i, 100, 0) // 100,000 bytes (10x budget) scan burst
	}
	wHits := 0
	for i := range 70 {
		if ws3.Has(i) {
			wHits++
		}
	}
	if wHits < 60 {
		t.Fatalf("weighted S3-FIFO scan resistance: %d/70 survived (want >= 60)", wHits)
	}
	if ws3.Bytes() > 10_000 {
		t.Fatalf("weighted S3-FIFO exceeded budget: %d > 10000", ws3.Bytes())
	}
	if err := ws3.Validate(); err != nil {
		t.Fatalf("Validate weighted: %v", err)
	}
}

func TestPinningImmunityAndBudgetModes(t *testing.T) {
	t.Parallel()

	// Mode 1: Default (CountPinnedInBudget == false, like imgcache).
	// Pinned bytes do not shrink the unpinned budget.
	c := New(Config[string, int]{MaxBytes: 200})
	c.PutPinned("p1", 1, 500, 0) // 500 pinned bytes > MaxBytes (200)
	c.Put("u1", 2, 100, 0)
	c.Put("u2", 3, 100, 0)
	if c.PinnedLen() != 1 || c.PinnedBytes() != 500 {
		t.Fatalf("pinned = (%d, %d), want (1, 500)", c.PinnedLen(), c.PinnedBytes())
	}
	if c.UnpinnedLen() != 2 || c.Bytes() != 200 || c.LiveBytes() != 700 || c.Len() != 3 {
		t.Fatalf("metrics = unpinned:%d bytes:%d live:%d len:%d", c.UnpinnedLen(), c.Bytes(), c.LiveBytes(), c.Len())
	}

	// Pinning an existing unpinned entry moves its bytes to PinnedBytes and protects it.
	if v, ok := c.GetOrPin("u1"); !ok || v != 2 || c.Refs("u1") != 1 {
		t.Fatalf("GetOrPin(u1) failed: v=%d ok=%v refs=%d", v, ok, c.Refs("u1"))
	}
	if !c.Pin("u1") || c.Refs("u1") != 2 {
		t.Fatalf("second Pin(u1) failed: refs=%d", c.Refs("u1"))
	}
	// TrimTo(0, 0) must evict u2, but NEVER p1 or u1.
	if ev := c.TrimTo(0, 0); ev != 1 {
		t.Fatalf("TrimTo(0,0) evicted %d, want 1", ev)
	}
	if c.Has("u2") || !c.Has("p1") || !c.Has("u1") {
		t.Fatalf("TrimTo(0,0) corrupted pinned state: p1=%v u1=%v u2=%v", c.Has("p1"), c.Has("u1"), c.Has("u2"))
	}

	// First Unpin drops u1 refs 2 -> 1 (still pinned).
	if !c.Unpin("u1") || c.Refs("u1") != 1 || c.PinnedLen() != 2 {
		t.Fatalf("first Unpin(u1) unexpected state: refs=%d pinned=%d", c.Refs("u1"), c.PinnedLen())
	}
	// Second Unpin drops u1 refs 1 -> 0 (returns to eviction ring, fits in 200 budget).
	if !c.Unpin("u1") || c.Refs("u1") != 0 || c.PinnedLen() != 1 || !c.Has("u1") {
		t.Fatalf("second Unpin(u1) unexpected state: refs=%d pinned=%d has=%v", c.Refs("u1"), c.PinnedLen(), c.Has("u1"))
	}
	// Double Unpin returns false safely.
	if c.Unpin("u1") {
		t.Fatal("Unpin on unpinned key returned true")
	}
	// Unpinning p1 (weight 500 > MaxBytes 200) triggers immediate trim evicting p1 (and/or u1).
	if !c.Unpin("p1") {
		t.Fatal("Unpin(p1) returned false")
	}
	if c.Bytes() > 200 {
		t.Fatalf("after Unpin(p1): Bytes() = %d > 200", c.Bytes())
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate mode 1: %v", err)
	}

	// Mode 2: CountPinnedInBudget == true (like svgOffloadCache).
	// Pinned entries count against total budget, forcing unpinned entries out while sparing pinned ones.
	c2 := New(Config[string, int]{MaxBytes: 200, CountPinnedInBudget: true})
	c2.Put("a", 1, 100, 0)
	c2.Put("b", 2, 100, 0)
	c2.PutPinned("big", 3, 180, 0) // LiveBytes=380 -> evicts both a and b, keeps big!
	if c2.Len() != 1 || !c2.Has("big") || c2.PinnedBytes() != 180 || c2.Bytes() != 0 {
		t.Fatalf("CountPinnedInBudget state: len=%d hasBig=%v pinned=%d bytes=%d",
			c2.Len(), c2.Has("big"), c2.PinnedBytes(), c2.Bytes())
	}
	if err := c2.Validate(); err != nil {
		t.Fatalf("Validate mode 2: %v", err)
	}

	// Repeated Pin/Unpin loop must never grow ring buffers or duplicate entries.
	c3 := New(Config[int, int]{MaxEntries: 16})
	for i := range 8 {
		c3.Put(i, i, 10, 0)
	}
	for range 2000 {
		c3.Pin(3)
		c3.Unpin(3)
	}
	if c3.small.len()+c3.main.len() > 16 {
		t.Fatalf("Pin/Unpin loop grew rings to small=%d main=%d", c3.small.len(), c3.main.len())
	}
	if err := c3.Validate(); err != nil {
		t.Fatalf("Validate repeated Pin/Unpin: %v", err)
	}
}

func TestWeightAndValueUpdates(t *testing.T) {
	t.Parallel()
	var evicted []string
	c := New(Config[string, int]{
		MaxBytes: 100,
		OnEvict:  func(k string, _ int) { evicted = append(evicted, k) },
	})
	c.Put("a", 1, 40, 0)
	c.Put("b", 2, 40, 0)

	// Shrinking weight succeeds without eviction.
	if !c.UpdateWeight("a", 20) || c.Bytes() != 60 {
		t.Fatalf("UpdateWeight shrink: bytes=%d want 60", c.Bytes())
	}
	// Negative weight clamps to 0.
	if !c.UpdateWeight("a", -50) || c.Bytes() != 40 {
		t.Fatalf("UpdateWeight negative: bytes=%d want 40", c.Bytes())
	}
	// Growing weight triggers trim sparing updated entry "a", evicting "b".
	if !c.UpdateWeight("a", 90) || !c.Has("a") || c.Has("b") || c.Bytes() != 90 {
		t.Fatalf("UpdateWeight grow: hasA=%v hasB=%v bytes=%d", c.Has("a"), c.Has("b"), c.Bytes())
	}
	if len(evicted) != 1 || evicted[0] != "b" {
		t.Fatalf("evicted = %v, want [b]", evicted)
	}

	// UpdateValue updates value and weight in place WITHOUT calling OnEvict.
	evictedBefore := len(evicted)
	if !c.UpdateValue("a", 999, 50) {
		t.Fatal("UpdateValue(a) returned false")
	}
	if len(evicted) != evictedBefore {
		t.Fatalf("UpdateValue unexpectedly invoked OnEvict: %v", evicted)
	}
	if v, ok := c.Peek("a"); !ok || v != 999 || c.Bytes() != 50 {
		t.Fatalf("after UpdateValue: v=%d ok=%v bytes=%d", v, ok, c.Bytes())
	}
	if c.UpdateWeight("missing", 10) || c.UpdateValue("missing", 1, 10) {
		t.Fatal("updates on missing key returned true")
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestOwnerCapAndDeleteOwner(t *testing.T) {
	t.Parallel()
	var evicted []string
	c := New(Config[string, int]{
		MaxPerOwner: 3,
		OnEvict:     func(k string, _ int) { evicted = append(evicted, k) },
	})

	// Owner 0 is uncapped even when MaxPerOwner == 3.
	for i := range 10 {
		c.Put(fmt.Sprintf("unowned-%d", i), i, 10, 0)
	}
	if c.Len() != 10 || c.OwnerLen(0) != 0 {
		t.Fatalf("owner 0 capped unexpectedly: len=%d ownerLen=%d", c.Len(), c.OwnerLen(0))
	}
	if n := c.DeleteOwner(0, nil); n != 0 || c.Len() != 10 {
		t.Fatalf("DeleteOwner(0) removed %d entries", n)
	}

	// Owner 42 capped at 3: oldest unpinned entry evicted first, LRU updated by Get.
	c.Put("o1", 1, 10, 42)
	c.Put("o2", 2, 10, 42)
	c.Put("o3", 3, 10, 42)
	c.Get("o1") // moves o1 to tail (MRU); o2 is now oldest!
	c.Put("o4", 4, 10, 42)
	if c.Has("o2") || !c.Has("o1") || !c.Has("o3") || !c.Has("o4") {
		t.Fatalf("MaxPerOwner evicted wrong entry: o1=%v o2=%v o3=%v o4=%v",
			c.Has("o1"), c.Has("o2"), c.Has("o3"), c.Has("o4"))
	}
	if c.OwnerLen(42) != 3 {
		t.Fatalf("OwnerLen(42) = %d, want 3", c.OwnerLen(42))
	}

	// Pinning o3 and refreshing o1, o4 puts pinned o3 at the head of owner 42's
	// chain ([o3(pinned), o1, o4]). Inserting o5 must skip pinned head o3 and
	// evict the oldest unpinned entry (o1).
	c.Pin("o3")
	c.Get("o1")
	c.Get("o4")
	c.Put("o5", 5, 10, 42)
	if !c.Has("o3") || c.Has("o1") || !c.Has("o4") || !c.Has("o5") {
		t.Fatalf("MaxPerOwner with pinned head wrong: o1=%v o3=%v o4=%v o5=%v",
			c.Has("o1"), c.Has("o3"), c.Has("o4"), c.Has("o5"))
	}

	// DeleteUnpinnedOwner removes unpinned o4 and o5, preserving pinned o3.
	var customEvicted []string
	removed := c.DeleteUnpinnedOwner(42, func(k string, _ int) { customEvicted = append(customEvicted, k) })
	if removed != 2 || len(customEvicted) != 2 || !c.Has("o3") || c.OwnerLen(42) != 1 {
		t.Fatalf("DeleteUnpinnedOwner: removed=%d custom=%v hasO3=%v ownerLen=%d",
			removed, customEvicted, c.Has("o3"), c.OwnerLen(42))
	}

	// DeleteOwner removes even pinned o3 and invokes Config.OnEvict when cb == nil.
	evBefore := len(evicted)
	removedAll := c.DeleteOwner(42, nil)
	if removedAll != 1 || c.Has("o3") || c.OwnerLen(42) != 0 || len(evicted) != evBefore+1 {
		t.Fatalf("DeleteOwner: removed=%d hasO3=%v ownerLen=%d evictedDelta=%d",
			removedAll, c.Has("o3"), c.OwnerLen(42), len(evicted)-evBefore)
	}

	// Reassigning owner on Put overwrite updates both owner chains cleanly.
	c.Put("move", 1, 10, 100)
	c.Put("move", 2, 10, 200)
	if c.OwnerLen(100) != 0 || c.OwnerLen(200) != 1 {
		t.Fatalf("owner reassignment failed: 100=%d 200=%d", c.OwnerLen(100), c.OwnerLen(200))
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestTickMinEvictAgeAndEvictOlderThan(t *testing.T) {
	t.Parallel()
	c := New(Config[int, int]{
		MaxEntries:  2,
		MinEvictAge: 2, // protects atime >= tick - 1 (in-flight GPU frames!)
	})

	c.SetTick(10)
	c.Put(1, 1, 10, 0) // atime=10
	c.Put(2, 2, 10, 0) // atime=10

	// Same tick (10): all entries have atime=10 >= 9 -> protected!
	c.Put(3, 3, 10, 0)
	c.Put(4, 4, 10, 0)
	if c.Len() != 4 {
		t.Fatalf("tick 10 burst evicted in-flight entries: len=%d want 4", c.Len())
	}

	// Next tick (11): entries with atime=10 >= 10 are STILL protected!
	c.SetTick(11)
	c.Put(5, 5, 10, 0)
	if c.Len() != 5 {
		t.Fatalf("tick 11 evicted tick-10 in-flight entries: len=%d want 5", c.Len())
	}

	// Tick 12: entries with atime=10 are now age 2 (< 11) -> evictable!
	// Touch key 1 so it stays protected at tick 12.
	c.SetTick(12)
	c.Get(1) // atime=12
	if ev := c.Trim(); ev != 3 {
		t.Fatalf("tick 12 Trim evicted %d, want 3 (keys 2,3,4)", ev)
	}
	if !c.Has(1) || !c.Has(5) || c.Len() != 2 {
		t.Fatalf("after tick 12 Trim: len=%d has1=%v has5=%v", c.Len(), c.Has(1), c.Has(5))
	}

	// EvictOlderThan removes unpinned entries with atime < minAtime, sparing pinned entries.
	c.SetMaxEntries(10)
	c.PutPinned(99, 99, 10, 0) // atime=12, pinned
	c.SetTick(100)
	c.Put(6, 6, 10, 0) // atime=100
	if ev := c.EvictOlderThan(50); ev != 2 {
		t.Fatalf("EvictOlderThan(50) evicted %d, want 2 (keys 1 and 5)", ev)
	}
	if !c.Has(99) || !c.Has(6) || c.Has(1) || c.Has(5) {
		t.Fatalf("after EvictOlderThan: 99=%v 6=%v 1=%v 5=%v", c.Has(99), c.Has(6), c.Has(1), c.Has(5))
	}

	// Overflow guard near math.MinInt64.
	c.SetMaxEntries(2)
	c.SetTick(math.MinInt64)
	c.Put(7, 7, 10, 0)
	c.Put(8, 8, 10, 0)
	if c.Trim() != 0 {
		t.Fatal("MinInt64 tick should protect entries without underflow")
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestEdgeCases(t *testing.T) {
	t.Parallel()

	// 1. MaxBytes=0 with MaxEntries > 0 (entry-only limit, no div-by-zero).
	cEntries := New(Config[int, int]{MaxBytes: 0, MaxEntries: 4})
	for i := range 20 {
		cEntries.Put(i, i, 1000, 0)
	}
	if cEntries.Len() != 4 {
		t.Fatalf("MaxBytes=0 MaxEntries=4: len=%d want 4", cEntries.Len())
	}
	if err := cEntries.Validate(); err != nil {
		t.Fatalf("Validate entry-only: %v", err)
	}

	// 2. MaxBytes=0 and MaxEntries=0 (unbounded until explicit TrimTo).
	cUnbounded := New(Config[int, int]{MaxBytes: 0, MaxEntries: 0})
	for i := range 50 {
		cUnbounded.Put(i, i, 100, 0)
	}
	if cUnbounded.Len() != 50 || cUnbounded.Bytes() != 5000 {
		t.Fatalf("unbounded: len=%d bytes=%d", cUnbounded.Len(), cUnbounded.Bytes())
	}
	if ev := cUnbounded.TrimTo(0, -1); ev != 50 || cUnbounded.Len() != 0 {
		t.Fatalf("TrimTo(0,-1): ev=%d len=%d", ev, cUnbounded.Len())
	}
	if err := cUnbounded.Validate(); err != nil {
		t.Fatalf("Validate unbounded: %v", err)
	}

	// 3. Single giant item (weight > MaxBytes):
	// Put spares the just-inserted giant item while evicting older entries;
	// explicit Trim or next small Put evicts the giant item cleanly.
	var giantEvicts []string
	cGiant := New(Config[string, int]{
		MaxBytes: 100,
		OnEvict:  func(k string, _ int) { giantEvicts = append(giantEvicts, k) },
	})
	cGiant.Put("a", 1, 50, 0)
	cGiant.Put("b", 2, 50, 0)
	cGiant.Put("giant", 3, 250, 0)
	if !cGiant.Has("giant") || cGiant.Has("a") || cGiant.Has("b") || cGiant.Bytes() != 250 {
		t.Fatalf("after giant Put: hasGiant=%v len=%d bytes=%d", cGiant.Has("giant"), cGiant.Len(), cGiant.Bytes())
	}
	if ev := cGiant.Trim(); ev != 1 || cGiant.Len() != 0 || cGiant.Bytes() != 0 {
		t.Fatalf("Trim after giant: ev=%d len=%d bytes=%d", ev, cGiant.Len(), cGiant.Bytes())
	}
	cGiant.Put("giant2", 4, 250, 0)
	cGiant.Put("small", 5, 20, 0)
	if cGiant.Has("giant2") || !cGiant.Has("small") || cGiant.Bytes() != 20 {
		t.Fatalf("small Put after giant2: hasGiant2=%v hasSmall=%v bytes=%d",
			cGiant.Has("giant2"), cGiant.Has("small"), cGiant.Bytes())
	}
	if err := cGiant.Validate(); err != nil {
		t.Fatalf("Validate giant: %v", err)
	}

	// 4. Zero-weight items mixed with weighted items.
	cZero := New(Config[int, int]{MaxBytes: 100, MaxEntries: 0})
	for i := range 25 {
		cZero.Put(i, i, 0, 0)
	}
	if cZero.Len() != 25 || cZero.Bytes() != 0 {
		t.Fatalf("zero-weight items: len=%d bytes=%d", cZero.Len(), cZero.Bytes())
	}
	cZero.Put(100, 100, 60, 0)
	cZero.Put(101, 101, 60, 0) // exceeds 100 -> evicts zero-weight + 100 until <= 100
	if cZero.Bytes() > 100 || !cZero.Has(101) {
		t.Fatalf("zero-weight + weighted overflow: bytes=%d has101=%v", cZero.Bytes(), cZero.Has(101))
	}
	cZero.Put(200, 200, 0, 0)
	cZero.TrimTo(0, -1) // drops positive-weight items; zero-weight can remain
	if cZero.Bytes() != 0 {
		t.Fatalf("TrimTo(0,-1) left bytes=%d", cZero.Bytes())
	}
	cZero.TrimTo(0, 0) // drops all unpinned items including zero-weight
	if cZero.Len() != 0 {
		t.Fatalf("TrimTo(0,0) left len=%d", cZero.Len())
	}
	if err := cZero.Validate(); err != nil {
		t.Fatalf("Validate zero-weight: %v", err)
	}

	// 5. Overwrite OnEvict + Delete + Clear exact callback count.
	evCount := 0
	cEv := New(Config[int, int]{
		MaxEntries: 10,
		OnEvict:    func(_, _ int) { evCount++ },
	})
	cEv.Put(1, 10, 1, 0)
	cEv.Put(1, 20, 1, 0) // overwrite -> +1
	cEv.Put(2, 30, 1, 0)
	if v, ok := cEv.Delete(2); !ok || v != 30 { // delete -> +1
		t.Fatalf("Delete(2) = (%d, %v)", v, ok)
	}
	cEv.Put(3, 40, 1, 0)
	cEv.Clear() // clear keys 1 and 3 -> +2
	cEv.Clear() // idempotent -> +0
	if evCount != 4 || cEv.Len() != 0 {
		t.Fatalf("OnEvict count = %d, want 4 (len=%d)", evCount, cEv.Len())
	}
	if err := cEv.Validate(); err != nil {
		t.Fatalf("Validate clear: %v", err)
	}
}

func TestZeroAllocHotPaths(t *testing.T) {
	// Not parallel: testing.AllocsPerRun measures global goroutine allocations cleanly.
	const n = 256
	c := New(Config[int, int]{
		MaxBytes:    n * 64,
		MaxEntries:  n,
		MaxPerOwner: 16,
	})
	for i := range n {
		c.Put(i, i*2, 64, uint64(i%32+1))
	}
	// Warm up S3-FIFO rings and ghost set through steady-state churn.
	for i := n; i < n*6; i++ {
		c.Put(i, i*2, 64, uint64(i%32+1))
	}

	// Find a live key for Get/Peek/Pin/Unpin tests.
	liveKey := n*6 - 1
	if !c.Has(liveKey) {
		t.Fatalf("expected key %d to be live", liveKey)
	}

	if allocs := testing.AllocsPerRun(100, func() {
		if _, ok := c.Get(liveKey); !ok {
			t.Fatal("Get miss")
		}
	}); allocs != 0 {
		t.Fatalf("warm Get allocated %v times, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(100, func() {
		if _, ok := c.Peek(liveKey); !ok {
			t.Fatal("Peek miss")
		}
	}); allocs != 0 {
		t.Fatalf("warm Peek allocated %v times, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(100, func() {
		if !c.Pin(liveKey) || !c.Unpin(liveKey) {
			t.Fatal("Pin/Unpin failed")
		}
	}); allocs != 0 {
		t.Fatalf("warm Pin/Unpin allocated %v times, want 0", allocs)
	}

	// Steady-state Put with eviction (pre-warmed map, arena, rings, ghost).
	cChurn := New(Config[int, int]{
		MaxBytes:    256 * 64,
		MaxEntries:  256,
		MaxPerOwner: 16,
	})
	for i := range 2048 {
		cChurn.Put(i, i, 64, uint64(i%32+1))
	}
	nextKey := 100_000
	if allocs := testing.AllocsPerRun(100, func() {
		cChurn.Put(nextKey, nextKey, 64, uint64(nextKey%32+1))
		nextKey++
	}); allocs != 0 {
		t.Fatalf("steady-state Put with eviction allocated %v times, want 0", allocs)
	}

	// Zero-alloc EvictOlderThan on warm cache.
	cChurn.SetTick(10)
	if allocs := testing.AllocsPerRun(20, func() {
		cChurn.EvictOlderThan(0)
	}); allocs != 0 {
		t.Fatalf("EvictOlderThan allocated %v times, want 0", allocs)
	}
}

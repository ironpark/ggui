package wcache

import (
	"errors"
	"fmt"
	"hash/maphash"
	"math"
)

// Handle identifies a slot inside a [Cache] flat arena.
// The zero Handle is invalid.
type Handle uint32

// Valid reports whether h is a non-zero handle.
func (h Handle) Valid() bool { return h != 0 }

// Config configures a [Cache]. Zero fields use sensible defaults:
//   - MaxBytes <= 0 disables the byte budget limit.
//   - MaxEntries <= 0 disables the entry count limit.
//   - SmallRatio <= 0 or >= 1 defaults to 0.10 (10% probation queue).
//   - MaxPerOwner <= 0 disables per-owner capping.
//   - MinEvictAge <= 0 disables logical tick age protection.
type Config[K comparable, V any] struct {
	// MaxBytes is the maximum weight budget in bytes. Values <= 0 disable the
	// byte limit.
	MaxBytes int64

	// MaxEntries is the maximum number of entries. Values <= 0 disable the
	// entry count limit.
	MaxEntries int

	// SmallRatio is the fraction of budget dedicated to S3-FIFO's small
	// probation ring, in (0, 1). Values <= 0 or >= 1 default to 0.10.
	SmallRatio float64

	// MaxPerOwner caps the number of entries sharing the same non-zero owner
	// ID by evicting the oldest unpinned entry of that owner. Values <= 0
	// disable per-owner capping.
	MaxPerOwner int

	// MinEvictAge protects recently accessed entries from automatic eviction:
	// entries with atime > tick - MinEvictAge are spared by Put, Trim, TrimTo,
	// Unpin, UpdateWeight, UpdateValue, and MaxPerOwner eviction. Values <= 0
	// disable age protection.
	MinEvictAge int64

	// CountPinnedInBudget controls whether pinned entries count toward
	// MaxBytes and MaxEntries during trimming. When false (default), MaxBytes
	// bounds unpinned Bytes() and MaxEntries bounds UnpinnedLen(). When true,
	// MaxBytes bounds LiveBytes() (Bytes() + PinnedBytes()) and MaxEntries
	// bounds Len(). Pinned entries are never evicted in either mode.
	CountPinnedInBudget bool

	// OnEvict, when non-nil, is called once for each entry removed by
	// eviction, overwrite replacement in Put/PutPinned, Delete, Clear,
	// EvictOlderThan, or DeleteOwner/DeleteUnpinnedOwner when its per-call
	// callback is nil.
	OnEvict func(K, V)
}

const (
	defaultSmallRatio = 0.10
	maxFreq           = 3
	minGhostCap       = 16
	defaultMaxGhost   = 16384
	maxBoundedGhost   = 1 << 20
	minCompactRingLen = 16
)

const (
	locFree  uint8 = 0
	locSmall uint8 = 1
	locMain  uint8 = 2
	locPin   uint8 = 3
)

const (
	ringNone  uint8 = 0
	ringSmall uint8 = 1
	ringMain  uint8 = 2
)

const (
	flagWasInMain uint8 = 1 << 0
)

// slot is one flat-arena entry. Fixed metadata fields are packed to 48 bytes
// with zero internal padding; when K and V contain no pointers, the entire
// []slot backing array is allocated in GC noscan memory.
type slot[K comparable, V any] struct {
	key       K
	val       V
	weight    int64
	atime     int64
	owner     uint64
	hash      uint64
	refs      uint32
	ownerPrev uint32
	ownerNext uint32 // also free-list next when loc == locFree && ringState == ringNone
	loc       uint8
	ringState uint8
	freq      uint8
	flags     uint8
}

type ownerHead struct {
	head  uint32 // oldest / LRU entry for this owner
	tail  uint32 // newest / MRU entry for this owner
	count uint32
}

// u32Ring is a flat, power-of-2, pointer-free FIFO ring buffer of uint32 slot
// indices.
type u32Ring struct {
	buf   []uint32
	head  int
	count int
}

func (r *u32Ring) len() int     { return r.count }
func (r *u32Ring) peek() uint32 { return r.buf[r.head] }

func (r *u32Ring) push(v uint32) {
	if r.count == len(r.buf) {
		r.grow()
	}
	tail := (r.head + r.count) & (len(r.buf) - 1)
	r.buf[tail] = v
	r.count++
}

func (r *u32Ring) pop() uint32 {
	v := r.buf[r.head]
	r.head = (r.head + 1) & (len(r.buf) - 1)
	r.count--
	return v
}

func (r *u32Ring) grow() {
	n := len(r.buf) * 2
	if n < 16 {
		n = 16
	}
	nb := make([]uint32, n)
	if r.count > 0 {
		first := min(r.count, len(r.buf)-r.head)
		copy(nb, r.buf[r.head:r.head+first])
		if first < r.count {
			copy(nb[first:], r.buf[:r.count-first])
		}
	}
	r.buf = nb
	r.head = 0
}

func (r *u32Ring) reset() {
	r.head = 0
	r.count = 0
}

// ghostSet is a bounded, pointer-free FIFO set of non-zero 64-bit key hashes
// backed by a flat []uint64 ring buffer and an open-addressed []uint64 hash
// table with backward-shift deletion (load factor <= 0.50, zero tombstones).
type ghostSet struct {
	ring  []uint64 // power-of-2 length when initialized
	table []uint64 // 2 * len(ring) length when initialized
	head  int
	count int
}

func (g *ghostSet) contains(h uint64) bool {
	if g.count == 0 {
		return false
	}
	mask := uint64(len(g.table) - 1)
	i := h & mask
	for {
		cur := g.table[i]
		if cur == h {
			return true
		}
		if cur == 0 {
			return false
		}
		i = (i + 1) & mask
	}
}

func (g *ghostSet) add(h uint64, targetCap int) {
	if h == 0 {
		h = 1
	}
	if g.contains(h) {
		return
	}
	targetCap = nextPow2(max(targetCap, minGhostCap))
	if len(g.ring) == 0 {
		initCap := min(targetCap, 64)
		initCap = nextPow2(max(initCap, minGhostCap))
		g.ring = make([]uint64, initCap)
		g.table = make([]uint64, initCap*2)
	} else if g.count == len(g.ring) && len(g.ring) < targetCap {
		g.grow(min(len(g.ring)*2, targetCap))
	}

	if g.count == len(g.ring) {
		old := g.ring[g.head]
		g.removeTable(old)
		g.ring[g.head] = h
		g.head = (g.head + 1) & (len(g.ring) - 1)
		g.insertTable(h)
		return
	}
	tail := (g.head + g.count) & (len(g.ring) - 1)
	g.ring[tail] = h
	g.count++
	g.insertTable(h)
}

func (g *ghostSet) insertTable(h uint64) {
	mask := uint64(len(g.table) - 1)
	i := h & mask
	for g.table[i] != 0 {
		i = (i + 1) & mask
	}
	g.table[i] = h
}

func (g *ghostSet) removeTable(h uint64) bool {
	mask := uint64(len(g.table) - 1)
	i := h & mask
	for {
		cur := g.table[i]
		if cur == 0 {
			return false
		}
		if cur == h {
			j := i
			for {
				j = (j + 1) & mask
				next := g.table[j]
				if next == 0 {
					g.table[i] = 0
					return true
				}
				home := next & mask
				if ((i - home) & mask) < ((j - home) & mask) {
					g.table[i] = next
					i = j
				}
			}
		}
		i = (i + 1) & mask
	}
}

func (g *ghostSet) grow(newCap int) {
	newRing := make([]uint64, newCap)
	newTable := make([]uint64, newCap*2)
	if g.count > 0 {
		first := min(g.count, len(g.ring)-g.head)
		copy(newRing, g.ring[g.head:g.head+first])
		if first < g.count {
			copy(newRing[first:], g.ring[:g.count-first])
		}
	}
	g.ring = newRing
	g.table = newTable
	g.head = 0
	for i := range g.count {
		g.insertTable(g.ring[i])
	}
}

func (g *ghostSet) reset() {
	if g.count == 0 {
		return
	}
	clear(g.table)
	g.head = 0
	g.count = 0
}

func nextPow2(n int) int {
	if n <= 1 {
		return 1
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	n |= n >> 32
	return n + 1
}

// Cache is a weighted, pin-aware S3-FIFO cache backed by a flat slice arena.
//
// Its zero value is an unbounded empty Cache ready for use without calling
// [New]. Cache is not safe for concurrent use without external locking.
type Cache[K comparable, V any] struct {
	slots    []slot[K, V] // index 0 is reserved null sentinel
	index    map[K]uint32
	owners   map[uint64]ownerHead
	freeHead uint32

	small     u32Ring
	main      u32Ring
	ghost     ghostSet
	smallDead int
	mainDead  int

	smallBytes  int64
	mainBytes   int64
	pinnedBytes int64

	smallCount  int
	mainCount   int
	pinnedCount int

	maxBytes            int64
	maxEntries          int
	smallRatio          float64
	maxPerOwner         int
	minEvictAge         int64
	countPinnedInBudget bool
	onEvict             func(K, V)

	tick             int64
	ageExhausted     bool
	ageExhaustedTick int64

	seed   maphash.Seed
	seeded bool
}

// New creates a new [Cache] configured with cfg.
func New[K comparable, V any](cfg Config[K, V]) *Cache[K, V] {
	ratio := cfg.SmallRatio
	if ratio <= 0 || ratio >= 1 || math.IsNaN(ratio) {
		ratio = defaultSmallRatio
	}
	maxBytes := max(cfg.MaxBytes, 0)
	maxEntries := max(cfg.MaxEntries, 0)
	maxPerOwner := max(cfg.MaxPerOwner, 0)
	minEvictAge := max(cfg.MinEvictAge, 0)

	c := &Cache[K, V]{
		maxBytes:            maxBytes,
		maxEntries:          maxEntries,
		smallRatio:          ratio,
		maxPerOwner:         maxPerOwner,
		minEvictAge:         minEvictAge,
		countPinnedInBudget: cfg.CountPinnedInBudget,
		onEvict:             cfg.OnEvict,
		seed:                maphash.MakeSeed(),
		seeded:              true,
	}
	initCap := 16
	if maxEntries > 0 {
		initCap = min(maxEntries+1, 256)
	}
	c.slots = make([]slot[K, V], 1, max(initCap, 2))
	c.index = make(map[K]uint32, initCap-1)
	if maxPerOwner > 0 {
		c.owners = make(map[uint64]ownerHead)
	}
	return c
}

func (c *Cache[K, V]) effectiveSmallRatio() float64 {
	if c.smallRatio <= 0 || c.smallRatio >= 1 {
		return defaultSmallRatio
	}
	return c.smallRatio
}

func (c *Cache[K, V]) hashKey(key K) uint64 {
	if !c.seeded {
		c.seed = maphash.MakeSeed()
		c.seeded = true
	}
	h := maphash.Comparable(c.seed, key)
	if h == 0 {
		return 1
	}
	return h
}

func (c *Cache[K, V]) ghostTargetCap() int {
	if c.maxEntries > 0 {
		return min(max(c.maxEntries, minGhostCap), maxBoundedGhost)
	}
	live := c.smallCount + c.mainCount
	return min(max(2*live, 64), defaultMaxGhost)
}

// SetTick updates the logical clock used to stamp access times (atime) and
// evaluate MinEvictAge protection.
func (c *Cache[K, V]) SetTick(tick int64) {
	if tick != c.tick {
		c.tick = tick
		c.ageExhausted = false
	}
}

// Tick returns the current logical tick.
func (c *Cache[K, V]) Tick() int64 { return c.tick }

// AgeExhausted reports whether automatic eviction already determined that all
// unpinned entries are protected by MinEvictAge at the current tick.
func (c *Cache[K, V]) AgeExhausted() bool {
	return c.ageExhausted && c.minEvictAge > 0 && c.tick == c.ageExhaustedTick
}

// SetMaxBytes updates the configured byte budget (values <= 0 disable the byte
// limit) and immediately trims the cache if needed.
func (c *Cache[K, V]) SetMaxBytes(maxBytes int64) {
	c.maxBytes = max(maxBytes, 0)
	c.Trim()
}

// SetMaxEntries updates the configured entry count limit (values <= 0 disable
// the entry limit) and immediately trims the cache if needed.
func (c *Cache[K, V]) SetMaxEntries(maxEntries int) {
	c.maxEntries = max(maxEntries, 0)
	c.Trim()
}

// SetMinEvictAge updates the minimum logical-tick age required before an entry
// may be automatically evicted. Values <= 0 disable age protection.
func (c *Cache[K, V]) SetMinEvictAge(minAge int64) {
	c.minEvictAge = max(minAge, 0)
	c.ageExhausted = false
}

// Len returns the total number of resident entries (unpinned and pinned).
func (c *Cache[K, V]) Len() int { return c.smallCount + c.mainCount + c.pinnedCount }

// PinnedLen returns the number of pinned entries (refs > 0).
func (c *Cache[K, V]) PinnedLen() int { return c.pinnedCount }

// UnpinnedLen returns the number of unpinned (evictable) entries (refs == 0).
func (c *Cache[K, V]) UnpinnedLen() int { return c.smallCount + c.mainCount }

// Bytes returns the total weight of unpinned (evictable) entries managed by
// the S3-FIFO rings (small + main).
func (c *Cache[K, V]) Bytes() int64 { return c.smallBytes + c.mainBytes }

// PinnedBytes returns the total weight of pinned entries (refs > 0).
func (c *Cache[K, V]) PinnedBytes() int64 { return c.pinnedBytes }

// LiveBytes returns the total weight of all resident entries in the cache
// (Bytes() + PinnedBytes()).
func (c *Cache[K, V]) LiveBytes() int64 { return c.smallBytes + c.mainBytes + c.pinnedBytes }

// OwnerLen returns the number of cached entries currently associated with
// owner. Passing owner == 0 always returns 0.
func (c *Cache[K, V]) OwnerLen(owner uint64) int {
	if owner == 0 || c.owners == nil {
		return 0
	}
	return int(c.owners[owner].count)
}

// ForEachOwner calls fn for each entry currently associated with owner in
// oldest-to-newest order until fn returns false. Passing owner == 0 is a no-op.
func (c *Cache[K, V]) ForEachOwner(owner uint64, fn func(K, V) bool) {
	if owner == 0 || c.owners == nil {
		return
	}
	oh, ok := c.owners[owner]
	if !ok {
		return
	}
	for cur := oh.head; cur != 0; {
		s := &c.slots[cur]
		next := s.ownerNext
		if !fn(s.key, s.val) {
			return
		}
		cur = next
	}
}

// Has reports whether key is currently in the cache without updating its
// access frequency or timestamp.
func (c *Cache[K, V]) Has(key K) bool {
	if c.index == nil {
		return false
	}
	_, ok := c.index[key]
	return ok
}

// Peek returns the value associated with key without modifying its frequency,
// access timestamp, or per-owner recency order.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	if c.index == nil {
		var zero V
		return zero, false
	}
	idx, ok := c.index[key]
	if !ok {
		var zero V
		return zero, false
	}
	return c.slots[idx].val, true
}

// GetHandle returns the arena [Handle] for key without updating access
// metadata.
func (c *Cache[K, V]) GetHandle(key K) (Handle, bool) {
	if c.index == nil {
		return 0, false
	}
	idx, ok := c.index[key]
	if !ok {
		return 0, false
	}
	return Handle(idx), true
}

// Value returns the value stored at arena handle h without modifying access
// metadata. It returns false if h is invalid or freed.
func (c *Cache[K, V]) Value(h Handle) (V, bool) {
	idx := uint32(h)
	if idx == 0 || int(idx) >= len(c.slots) || c.slots[idx].loc == locFree {
		var zero V
		return zero, false
	}
	return c.slots[idx].val, true
}

// Get looks up key, updates its saturating access frequency and logical
// timestamp (and owner recency order when MaxPerOwner > 0), and returns its
// value. Warm hits allocate zero bytes.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	if c.index == nil {
		var zero V
		return zero, false
	}
	idx, ok := c.index[key]
	if !ok {
		var zero V
		return zero, false
	}
	s := &c.slots[idx]
	c.touchSlot(idx, s)
	return s.val, true
}

// Touch marks key as accessed without returning its value. Returns false if
// key is not present.
func (c *Cache[K, V]) Touch(key K) bool {
	if c.index == nil {
		return false
	}
	idx, ok := c.index[key]
	if !ok {
		return false
	}
	c.touchSlot(idx, &c.slots[idx])
	return true
}

func (c *Cache[K, V]) touchSlot(idx uint32, s *slot[K, V]) {
	if s.freq < maxFreq {
		s.freq++
	}
	s.atime = c.tick
	if s.owner != 0 && c.maxPerOwner > 0 && s.ownerNext != 0 {
		c.moveOwnerToTail(idx, s)
	}
}

// GetOrPin looks up key, marks it accessed, increments its pin reference
// count, and returns its value. Returns false if key is not present.
func (c *Cache[K, V]) GetOrPin(key K) (V, bool) {
	if c.index == nil {
		var zero V
		return zero, false
	}
	idx, ok := c.index[key]
	if !ok {
		var zero V
		return zero, false
	}
	s := &c.slots[idx]
	c.touchSlot(idx, s)
	c.pinSlot(s)
	return s.val, true
}

// Pin marks key as accessed and increments its pin reference count, protecting
// it from eviction until matching [Cache.Unpin] calls drop refs to 0.
func (c *Cache[K, V]) Pin(key K) bool {
	if c.index == nil {
		return false
	}
	idx, ok := c.index[key]
	if !ok {
		return false
	}
	s := &c.slots[idx]
	c.touchSlot(idx, s)
	c.pinSlot(s)
	return true
}

func (c *Cache[K, V]) pinSlot(s *slot[K, V]) {
	if s.refs == 0 {
		switch s.loc {
		case locSmall:
			c.smallCount--
			c.smallBytes -= s.weight
		case locMain:
			c.mainCount--
			c.mainBytes -= s.weight
		}
		s.loc = locPin
		c.pinnedCount++
		c.pinnedBytes += s.weight
	}
	s.refs++
}

// Unpin decrements the pin reference count for key. When refs drops to 0, the
// entry returns to the Main ring (if previously promoted or ghost-admitted) or
// the Small ring, enforces MaxPerOwner if applicable, and trims to budget.
// Returns false if key is missing or not currently pinned.
func (c *Cache[K, V]) Unpin(key K) bool {
	if c.index == nil {
		return false
	}
	idx, ok := c.index[key]
	if !ok {
		return false
	}
	s := &c.slots[idx]
	if s.refs == 0 {
		return false
	}
	s.refs--
	if s.refs > 0 {
		return true
	}

	c.pinnedCount--
	c.pinnedBytes -= s.weight
	if s.flags&flagWasInMain != 0 {
		s.loc = locMain
		c.mainCount++
		c.mainBytes += s.weight
		if s.ringState == ringNone {
			s.ringState = ringMain
			c.main.push(idx)
		}
	} else {
		s.loc = locSmall
		c.smallCount++
		c.smallBytes += s.weight
		if s.ringState == ringNone {
			s.ringState = ringSmall
			c.small.push(idx)
		}
	}
	c.ageExhausted = false

	owner := s.owner
	if owner != 0 && c.maxPerOwner > 0 {
		c.enforceOwnerCap(owner, 0)
	}
	c.trimConfig(0)
	return true
}

// Refs returns the current pin reference count for key, or 0 if key is absent
// or unpinned.
func (c *Cache[K, V]) Refs(key K) int {
	if c.index == nil {
		return 0
	}
	idx, ok := c.index[key]
	if !ok {
		return 0
	}
	return int(c.slots[idx].refs)
}

// Put inserts or replaces key with val, weight, and owner (0 = no owner).
// If key already exists, its previous value is passed to Config.OnEvict, its
// weight and owner are updated, its pin count is preserved, and its frequency
// and timestamp are refreshed. If key is new and its hash is present in the
// S3-FIFO ghost filter, it enters the Main ring directly; otherwise it enters
// the Small probation ring. Put spares the newly inserted/updated entry during
// its immediate trim so callers holding a freshly uploaded resource can use it
// before a later Trim or Put evicts it.
func (c *Cache[K, V]) Put(key K, val V, weight int64, owner uint64) Handle {
	return c.put(key, val, weight, owner, false)
}

// PutPinned inserts or replaces key like [Cache.Put] and pins it (incrementing
// refs by 1). Pinned entries are not placed on the eviction rings and are
// never evicted until unpinned.
func (c *Cache[K, V]) PutPinned(key K, val V, weight int64, owner uint64) Handle {
	return c.put(key, val, weight, owner, true)
}

func (c *Cache[K, V]) put(key K, val V, weight int64, owner uint64, pinned bool) Handle {
	if weight < 0 {
		weight = 0
	}
	if c.index == nil {
		c.index = make(map[K]uint32)
	}
	if idx, exists := c.index[key]; exists {
		s := &c.slots[idx]
		oldVal := s.val
		oldWeight := s.weight
		oldOwner := s.owner

		s.val = val
		s.weight = weight
		s.atime = c.tick
		if s.freq < maxFreq {
			s.freq++
		}
		delta := weight - oldWeight
		switch s.loc {
		case locSmall:
			c.smallBytes += delta
		case locMain:
			c.mainBytes += delta
		case locPin:
			c.pinnedBytes += delta
		}
		if pinned {
			c.pinSlot(s)
		}
		if oldOwner != owner {
			if oldOwner != 0 {
				c.unlinkOwner(idx, s)
			}
			s.owner = owner
			if owner != 0 {
				c.linkOwnerTail(idx, s)
			}
		} else if owner != 0 && c.maxPerOwner > 0 && s.ownerNext != 0 {
			c.moveOwnerToTail(idx, s)
		}

		if c.onEvict != nil {
			c.onEvict(key, oldVal)
		}
		if owner != 0 && c.maxPerOwner > 0 {
			c.enforceOwnerCap(owner, idx)
		}
		c.trimConfig(idx)
		return Handle(idx)
	}

	h := c.hashKey(key)
	inGhost := c.ghost.contains(h)
	idx := c.allocSlot()
	s := &c.slots[idx]
	s.key = key
	s.val = val
	s.weight = weight
	s.atime = c.tick
	s.owner = owner
	s.hash = h
	s.freq = 0
	s.ownerPrev = 0
	s.ownerNext = 0

	if pinned {
		s.refs = 1
		s.loc = locPin
		s.ringState = ringNone
		if inGhost {
			s.flags = flagWasInMain
		} else {
			s.flags = 0
		}
		c.pinnedCount++
		c.pinnedBytes += weight
	} else if inGhost {
		s.refs = 0
		s.loc = locMain
		s.ringState = ringMain
		s.flags = flagWasInMain
		c.mainCount++
		c.mainBytes += weight
		c.main.push(idx)
	} else {
		s.refs = 0
		s.loc = locSmall
		s.ringState = ringSmall
		s.flags = 0
		c.smallCount++
		c.smallBytes += weight
		c.small.push(idx)
	}

	c.index[key] = idx
	if owner != 0 {
		c.linkOwnerTail(idx, s)
		if c.maxPerOwner > 0 {
			c.enforceOwnerCap(owner, idx)
		}
	}
	c.trimConfig(idx)
	return Handle(idx)
}

// UpdateWeight adjusts the weight of an existing entry and trims if the weight
// increased, sparing the updated entry itself. Returns false if key is absent.
func (c *Cache[K, V]) UpdateWeight(key K, newWeight int64) bool {
	if c.index == nil {
		return false
	}
	idx, ok := c.index[key]
	if !ok {
		return false
	}
	if newWeight < 0 {
		newWeight = 0
	}
	s := &c.slots[idx]
	delta := newWeight - s.weight
	if delta == 0 {
		return true
	}
	s.weight = newWeight
	switch s.loc {
	case locSmall:
		c.smallBytes += delta
	case locMain:
		c.mainBytes += delta
	case locPin:
		c.pinnedBytes += delta
	}
	if delta > 0 {
		c.trimConfig(idx)
	}
	return true
}

// UpdateValue replaces an existing entry's value and weight in place without
// invoking Config.OnEvict, refreshing its access frequency and timestamp, and
// trimming if the weight increased (sparing the updated entry). Returns false
// if key is absent.
func (c *Cache[K, V]) UpdateValue(key K, newVal V, newWeight int64) bool {
	if c.index == nil {
		return false
	}
	idx, ok := c.index[key]
	if !ok {
		return false
	}
	if newWeight < 0 {
		newWeight = 0
	}
	s := &c.slots[idx]
	s.val = newVal
	delta := newWeight - s.weight
	s.weight = newWeight
	switch s.loc {
	case locSmall:
		c.smallBytes += delta
	case locMain:
		c.mainBytes += delta
	case locPin:
		c.pinnedBytes += delta
	}
	c.touchSlot(idx, s)
	if delta > 0 {
		c.trimConfig(idx)
	}
	return true
}

// Delete removes key from the cache (even if pinned), calls Config.OnEvict if
// configured, and returns the removed value. Returns false if key is absent.
func (c *Cache[K, V]) Delete(key K) (V, bool) {
	if c.index == nil {
		var zero V
		return zero, false
	}
	idx, ok := c.index[key]
	if !ok {
		var zero V
		return zero, false
	}
	val := c.slots[idx].val
	c.removeSlot(idx, false, c.onEvict)
	return val, true
}

// DeleteOwner removes all entries (pinned and unpinned) belonging to owner in
// O(owned) time and returns the number of removed entries. If onEvict is
// non-nil, it is invoked once per removed entry instead of Config.OnEvict;
// otherwise Config.OnEvict is invoked when set. Passing owner == 0 is a no-op.
func (c *Cache[K, V]) DeleteOwner(owner uint64, onEvict func(K, V)) int {
	if owner == 0 || c.owners == nil {
		return 0
	}
	oh, ok := c.owners[owner]
	if !ok {
		return 0
	}
	cb := onEvict
	if cb == nil {
		cb = c.onEvict
	}
	removed := 0
	for cur := oh.head; cur != 0; {
		next := c.slots[cur].ownerNext
		c.removeSlot(cur, false, cb)
		removed++
		cur = next
	}
	return removed
}

// DeleteUnpinnedOwner removes all unpinned (refs == 0) entries belonging to
// owner in O(owned) time, leaving pinned entries intact, and returns the
// number of removed entries. Callback selection matches [Cache.DeleteOwner].
func (c *Cache[K, V]) DeleteUnpinnedOwner(owner uint64, onEvict func(K, V)) int {
	if owner == 0 || c.owners == nil {
		return 0
	}
	oh, ok := c.owners[owner]
	if !ok {
		return 0
	}
	cb := onEvict
	if cb == nil {
		cb = c.onEvict
	}
	removed := 0
	for cur := oh.head; cur != 0; {
		next := c.slots[cur].ownerNext
		if c.slots[cur].refs == 0 {
			c.removeSlot(cur, false, cb)
			removed++
		}
		cur = next
	}
	return removed
}

// Trim evicts unpinned, non-age-protected entries until the cache satisfies
// Config.MaxBytes and Config.MaxEntries (or no evictable entries remain).
// Returns the number of evicted entries.
func (c *Cache[K, V]) Trim() int {
	return c.trimConfig(0)
}

// TrimTo evicts unpinned, non-age-protected entries until bytes <= maxBytes
// (when maxBytes >= 0) and entries <= maxEntries (when maxEntries >= 0), or
// until no evictable entries remain. Pass a negative value to ignore that
// dimension. Returns the number of evicted entries.
func (c *Cache[K, V]) TrimTo(maxBytes int64, maxEntries int) int {
	return c.trimTo(maxBytes, maxEntries, 0)
}

func (c *Cache[K, V]) trimConfig(keep uint32) int {
	mb := int64(-1)
	if c.maxBytes > 0 {
		mb = c.maxBytes
	}
	me := -1
	if c.maxEntries > 0 {
		me = c.maxEntries
	}
	if mb < 0 && me < 0 {
		return 0
	}
	return c.trimTo(mb, me, keep)
}

// EvictOlderThan removes all unpinned (refs == 0) entries whose last access
// timestamp is strictly less than minAtime, returning the number of evicted
// entries. Runs in O(small + main) with zero allocations.
func (c *Cache[K, V]) EvictOlderThan(minAtime int64) int {
	if c.smallCount == 0 && c.mainCount == 0 {
		return 0
	}
	evicted := 0

	nSmall := c.small.len()
	for range nSmall {
		if c.small.len() == 0 {
			break
		}
		idx := c.small.pop()
		s := &c.slots[idx]
		if s.loc == locFree {
			s.ringState = ringNone
			c.smallDead--
			c.pushFree(idx)
			continue
		}
		if s.loc == locPin {
			s.ringState = ringNone
			continue
		}
		if s.atime < minAtime {
			s.ringState = ringNone
			c.removeSlot(idx, false, c.onEvict)
			evicted++
			continue
		}
		c.small.push(idx)
	}

	nMain := c.main.len()
	for range nMain {
		if c.main.len() == 0 {
			break
		}
		idx := c.main.pop()
		s := &c.slots[idx]
		if s.loc == locFree {
			s.ringState = ringNone
			c.mainDead--
			c.pushFree(idx)
			continue
		}
		if s.loc == locPin {
			s.ringState = ringNone
			continue
		}
		if s.atime < minAtime {
			s.ringState = ringNone
			c.removeSlot(idx, false, c.onEvict)
			evicted++
			continue
		}
		c.main.push(idx)
	}

	if c.Len() == 0 {
		c.drainAllRingsOnEmpty()
	}
	return evicted
}

// Clear removes every entry from the cache (calling Config.OnEvict once per
// entry when set) and clears the ghost filter while retaining backing capacity
// for reuse.
func (c *Cache[K, V]) Clear() {
	if c.onEvict != nil && c.Len() > 0 {
		for idx := uint32(1); idx < uint32(len(c.slots)); idx++ {
			if c.slots[idx].loc != locFree {
				c.removeSlot(idx, false, c.onEvict)
			}
		}
	} else {
		if len(c.slots) > 1 {
			clear(c.slots[1:])
		}
		clear(c.index)
		clear(c.owners)
		c.smallBytes = 0
		c.mainBytes = 0
		c.pinnedBytes = 0
		c.smallCount = 0
		c.mainCount = 0
		c.pinnedCount = 0
	}
	if len(c.slots) > 1 {
		c.slots = c.slots[:1]
	}
	c.freeHead = 0
	c.small.reset()
	c.main.reset()
	c.smallDead = 0
	c.mainDead = 0
	c.ghost.reset()
	c.ageExhausted = false
}

func (c *Cache[K, V]) isAgeProtected(s *slot[K, V]) bool {
	if c.minEvictAge <= 0 {
		return false
	}
	if c.tick < math.MinInt64+c.minEvictAge {
		return true
	}
	return s.atime > c.tick-c.minEvictAge
}

func (c *Cache[K, V]) overBudget(maxBytes int64, maxEntries int) bool {
	if maxBytes >= 0 {
		b := c.smallBytes + c.mainBytes
		if c.countPinnedInBudget {
			b += c.pinnedBytes
		}
		if b > maxBytes {
			return true
		}
	}
	if maxEntries >= 0 {
		n := c.smallCount + c.mainCount
		if c.countPinnedInBudget {
			n += c.pinnedCount
		}
		if n > maxEntries {
			return true
		}
	}
	return false
}

func (c *Cache[K, V]) trimTo(maxBytes int64, maxEntries int, keep uint32) int {
	if !c.overBudget(maxBytes, maxEntries) {
		return 0
	}
	if c.smallCount == 0 && c.mainCount == 0 {
		return 0
	}
	if c.ageExhausted && c.minEvictAge > 0 && c.tick == c.ageExhaustedTick {
		return 0
	}

	ratio := c.effectiveSmallRatio()
	var smallMaxBytes int64
	if maxBytes > 0 {
		smallMaxBytes = max(1, int64(float64(maxBytes)*ratio))
	}
	var smallMaxEntries int
	if maxEntries > 0 {
		smallMaxEntries = max(1, int(float64(maxEntries)*ratio))
	}

	evicted := 0
	smallExhausted := c.smallCount == 0
	mainExhausted := c.mainCount == 0
	sparedByKeep := false

	for c.overBudget(maxBytes, maxEntries) && (!smallExhausted || !mainExhausted) {
		trySmall := false
		if !smallExhausted {
			if mainExhausted {
				trySmall = true
			} else if maxBytes == 0 || maxEntries == 0 {
				trySmall = true
			} else if maxBytes > 0 && c.smallBytes > smallMaxBytes {
				trySmall = true
			} else if maxEntries > 0 && c.smallCount > smallMaxEntries {
				trySmall = true
			}
		}

		if trySmall {
			ev, promotedEvictable, kept := c.evictOneSmall(keep)
			if kept {
				sparedByKeep = true
			}
			if promotedEvictable {
				mainExhausted = false
			}
			if ev {
				evicted++
				if c.smallCount == 0 {
					smallExhausted = true
				}
			} else {
				smallExhausted = true
			}
		} else {
			ev, kept := c.evictOneMain(keep)
			if kept {
				sparedByKeep = true
			}
			if ev {
				evicted++
				if c.mainCount == 0 {
					mainExhausted = true
				}
			} else {
				mainExhausted = true
			}
		}
	}

	if c.overBudget(maxBytes, maxEntries) && !sparedByKeep && c.minEvictAge > 0 && (c.smallCount > 0 || c.mainCount > 0) {
		c.ageExhausted = true
		c.ageExhaustedTick = c.tick
	}
	return evicted
}

// evictOneSmall pops from the Small probation ring until it evicts one entry
// (recording its hash in the ghost filter) or exhausts all active Small
// entries. Entries with freq > 0 are promoted to Main with freq = 0.
func (c *Cache[K, V]) evictOneSmall(keep uint32) (evicted bool, promotedEvictable bool, sparedByKeep bool) {
	protectedInRow := 0
	for c.small.len() > 0 && c.smallCount > 0 {
		idx := c.small.pop()
		s := &c.slots[idx]
		if s.loc == locFree {
			s.ringState = ringNone
			c.smallDead--
			c.pushFree(idx)
			continue
		}
		if s.loc == locPin {
			s.ringState = ringNone
			continue
		}
		// Active locSmall slot.
		if s.freq > 0 {
			// Promote to Main ring.
			c.smallCount--
			c.smallBytes -= s.weight
			c.mainCount++
			c.mainBytes += s.weight
			s.loc = locMain
			s.ringState = ringMain
			s.freq = 0
			s.flags |= flagWasInMain
			c.main.push(idx)
			if idx != keep && !c.isAgeProtected(s) {
				promotedEvictable = true
			}
			protectedInRow = 0
			continue
		}
		if idx == keep {
			sparedByKeep = true
			c.small.push(idx)
			protectedInRow++
			if protectedInRow >= c.smallCount {
				return false, promotedEvictable, sparedByKeep
			}
			continue
		}
		if c.isAgeProtected(s) {
			c.small.push(idx)
			protectedInRow++
			if protectedInRow >= c.smallCount {
				return false, promotedEvictable, sparedByKeep
			}
			continue
		}
		// Evict from Small and record key hash in Ghost.
		s.ringState = ringNone
		c.removeSlot(idx, true, c.onEvict)
		return true, promotedEvictable, sparedByKeep
	}
	return false, promotedEvictable, sparedByKeep
}

// evictOneMain pops from the Main CLOCK ring until it evicts one entry with
// freq == 0 or determines every remaining active entry is protected.
func (c *Cache[K, V]) evictOneMain(keep uint32) (evicted bool, sparedByKeep bool) {
	protectedInRow := 0
	for c.main.len() > 0 && c.mainCount > 0 {
		idx := c.main.pop()
		s := &c.slots[idx]
		if s.loc == locFree {
			s.ringState = ringNone
			c.mainDead--
			c.pushFree(idx)
			continue
		}
		if s.loc == locPin {
			s.ringState = ringNone
			continue
		}
		// Active locMain slot.
		if idx == keep {
			sparedByKeep = true
			c.main.push(idx)
			protectedInRow++
			if protectedInRow >= c.mainCount {
				return false, sparedByKeep
			}
			continue
		}
		if c.isAgeProtected(s) {
			c.main.push(idx)
			protectedInRow++
			if protectedInRow >= c.mainCount {
				return false, sparedByKeep
			}
			continue
		}
		if s.freq > 0 {
			s.freq--
			c.main.push(idx)
			protectedInRow = 0
			continue
		}
		// Evict from Main (does not enter Ghost in S3-FIFO).
		s.ringState = ringNone
		c.removeSlot(idx, false, c.onEvict)
		return true, sparedByKeep
	}
	return false, sparedByKeep
}

func (c *Cache[K, V]) enforceOwnerCap(owner uint64, keep uint32) {
	if owner == 0 || c.maxPerOwner <= 0 || c.owners == nil {
		return
	}
	capU32 := uint32(c.maxPerOwner)
	oh, ok := c.owners[owner]
	if !ok || oh.count <= capU32 {
		return
	}
	for cur := oh.head; cur != 0 && oh.count > capU32; {
		next := c.slots[cur].ownerNext
		s := &c.slots[cur]
		if cur != keep && s.refs == 0 && !c.isAgeProtected(s) {
			c.removeSlot(cur, false, c.onEvict)
			oh, ok = c.owners[owner]
			if !ok {
				return
			}
		}
		cur = next
	}
}

// removeSlot removes an active slot from index, owner chain, and byte/count
// accounting, transitions it to locFree (reclaiming immediately if off-ring or
// tracking as a ring tombstone), and invokes cb(key, val) after all cache
// invariants are restored.
func (c *Cache[K, V]) removeSlot(idx uint32, toGhost bool, cb func(K, V)) {
	s := &c.slots[idx]
	key := s.key
	val := s.val
	h := s.hash
	ringSt := s.ringState

	delete(c.index, key)
	if s.owner != 0 {
		c.unlinkOwner(idx, s)
	}
	switch s.loc {
	case locSmall:
		c.smallCount--
		c.smallBytes -= s.weight
	case locMain:
		c.mainCount--
		c.mainBytes -= s.weight
	case locPin:
		c.pinnedCount--
		c.pinnedBytes -= s.weight
	}

	if toGhost {
		c.ghost.add(h, c.ghostTargetCap())
	}

	var zeroK K
	var zeroV V
	s.key = zeroK
	s.val = zeroV
	s.weight = 0
	s.atime = 0
	s.owner = 0
	s.hash = 0
	s.refs = 0
	s.ownerPrev = 0
	s.ownerNext = 0
	s.loc = locFree
	s.freq = 0
	s.flags = 0

	switch ringSt {
	case ringNone:
		c.pushFree(idx)
	case ringSmall:
		c.smallDead++
		c.drainRing(&c.small, &c.smallDead, c.smallCount)
	case ringMain:
		c.mainDead++
		c.drainRing(&c.main, &c.mainDead, c.mainCount)
	}

	if c.Len() == 0 {
		c.drainAllRingsOnEmpty()
	}

	if cb != nil {
		cb(key, val)
	}
}

func (c *Cache[K, V]) allocSlot() uint32 {
	if len(c.slots) == 0 {
		c.slots = append(c.slots, slot[K, V]{})
	}
	if c.freeHead == 0 {
		if c.smallDead > 0 && c.smallDead >= max(1, c.small.len()/4) {
			c.compactRing(&c.small, &c.smallDead)
		}
		if c.freeHead == 0 && c.mainDead > 0 && c.mainDead >= max(1, c.main.len()/4) {
			c.compactRing(&c.main, &c.mainDead)
		}
	}
	if c.freeHead != 0 {
		idx := c.freeHead
		c.freeHead = c.slots[idx].ownerNext
		c.slots[idx].ownerNext = 0
		return idx
	}
	idx := uint32(len(c.slots))
	c.slots = append(c.slots, slot[K, V]{})
	return idx
}

func (c *Cache[K, V]) pushFree(idx uint32) {
	c.slots[idx].ownerNext = c.freeHead
	c.freeHead = idx
}

// drainRing pops dead/pinned entries from the ring head and compacts in-place
// whenever tombstones exceed half of a non-trivial ring.
func (c *Cache[K, V]) drainRing(r *u32Ring, dead *int, live int) {
	for r.len() > 0 {
		head := r.peek()
		s := &c.slots[head]
		if s.loc == locFree {
			r.pop()
			s.ringState = ringNone
			*dead--
			c.pushFree(head)
			continue
		}
		if s.loc == locPin {
			r.pop()
			s.ringState = ringNone
			continue
		}
		break
	}
	if *dead > 0 && r.len() >= minCompactRingLen && *dead >= live {
		c.compactRing(r, dead)
	}
}

func (c *Cache[K, V]) compactRing(r *u32Ring, dead *int) {
	n := r.len()
	for range n {
		idx := r.pop()
		s := &c.slots[idx]
		if s.loc == locFree {
			s.ringState = ringNone
			*dead--
			c.pushFree(idx)
			continue
		}
		if s.loc == locPin {
			s.ringState = ringNone
			continue
		}
		r.push(idx)
	}
}

func (c *Cache[K, V]) drainAllRingsOnEmpty() {
	for c.small.len() > 0 {
		idx := c.small.pop()
		s := &c.slots[idx]
		s.ringState = ringNone
		if s.loc == locFree {
			c.smallDead--
			c.pushFree(idx)
		}
	}
	for c.main.len() > 0 {
		idx := c.main.pop()
		s := &c.slots[idx]
		s.ringState = ringNone
		if s.loc == locFree {
			c.mainDead--
			c.pushFree(idx)
		}
	}
	c.ageExhausted = false
}

func (c *Cache[K, V]) linkOwnerTail(idx uint32, s *slot[K, V]) {
	if c.owners == nil {
		c.owners = make(map[uint64]ownerHead)
	}
	oh := c.owners[s.owner]
	s.ownerPrev = oh.tail
	s.ownerNext = 0
	if oh.tail != 0 {
		c.slots[oh.tail].ownerNext = idx
	} else {
		oh.head = idx
	}
	oh.tail = idx
	oh.count++
	c.owners[s.owner] = oh
}

func (c *Cache[K, V]) unlinkOwner(idx uint32, s *slot[K, V]) {
	owner := s.owner
	oh := c.owners[owner]
	prev := s.ownerPrev
	next := s.ownerNext
	if prev != 0 {
		c.slots[prev].ownerNext = next
	} else {
		oh.head = next
	}
	if next != 0 {
		c.slots[next].ownerPrev = prev
	} else {
		oh.tail = prev
	}
	s.ownerPrev = 0
	s.ownerNext = 0
	oh.count--
	if oh.count == 0 {
		delete(c.owners, owner)
	} else {
		c.owners[owner] = oh
	}
}

func (c *Cache[K, V]) moveOwnerToTail(idx uint32, s *slot[K, V]) {
	oh := c.owners[s.owner]
	if oh.tail == idx {
		return
	}
	prev := s.ownerPrev
	next := s.ownerNext
	if prev != 0 {
		c.slots[prev].ownerNext = next
	} else {
		oh.head = next
	}
	if next != 0 {
		c.slots[next].ownerPrev = prev
	}
	s.ownerPrev = oh.tail
	s.ownerNext = 0
	c.slots[oh.tail].ownerNext = idx
	oh.tail = idx
	c.owners[s.owner] = oh
}

// Validate checks every internal invariant of the cache and returns a
// descriptive error if any structural corruption is detected. Intended for
// tests and property-based verification.
func (c *Cache[K, V]) Validate() error {
	if len(c.slots) > 0 {
		s0 := &c.slots[0]
		if s0.loc != locFree || s0.ringState != ringNone || s0.refs != 0 || s0.owner != 0 {
			return errors.New("wcache: sentinel slot 0 corrupted")
		}
	}

	if c.smallCount < 0 || c.mainCount < 0 || c.pinnedCount < 0 {
		return fmt.Errorf("wcache: negative counts small=%d main=%d pinned=%d", c.smallCount, c.mainCount, c.pinnedCount)
	}
	if c.smallBytes < 0 || c.mainBytes < 0 || c.pinnedBytes < 0 {
		return fmt.Errorf("wcache: negative bytes small=%d main=%d pinned=%d", c.smallBytes, c.mainBytes, c.pinnedBytes)
	}
	if len(c.index) != c.Len() {
		return fmt.Errorf("wcache: len(index)=%d != Len()=%d", len(c.index), c.Len())
	}

	// Verify index -> slot mapping.
	for k, idx := range c.index {
		if idx == 0 || int(idx) >= len(c.slots) {
			return fmt.Errorf("wcache: index points out of bounds: idx=%d len=%d", idx, len(c.slots))
		}
		s := &c.slots[idx]
		if s.loc == locFree {
			return fmt.Errorf("wcache: index points to free slot %d", idx)
		}
		if s.key != k {
			return fmt.Errorf("wcache: slot %d key mismatch", idx)
		}
		if wantHash := c.hashKey(k); s.hash != wantHash {
			return fmt.Errorf("wcache: slot %d hash=%d want %d", idx, s.hash, wantHash)
		}
	}

	// Scan all arena slots.
	var (
		smallCnt, mainCnt, pinCnt      int
		smallB, mainB, pinB            int64
		smallDeadCnt, mainDeadCnt      int
		freeOffRingCnt, ownedActiveCnt int
	)
	for idx := uint32(1); idx < uint32(len(c.slots)); idx++ {
		s := &c.slots[idx]
		if s.weight < 0 {
			return fmt.Errorf("wcache: slot %d negative weight %d", idx, s.weight)
		}
		if s.freq > maxFreq {
			return fmt.Errorf("wcache: slot %d freq=%d > %d", idx, s.freq, maxFreq)
		}
		switch s.loc {
		case locFree:
			if s.refs != 0 || s.owner != 0 {
				return fmt.Errorf("wcache: free slot %d has refs=%d owner=%d", idx, s.refs, s.owner)
			}
			switch s.ringState {
			case ringNone:
				freeOffRingCnt++
			case ringSmall:
				smallDeadCnt++
			case ringMain:
				mainDeadCnt++
			default:
				return fmt.Errorf("wcache: free slot %d invalid ringState=%d", idx, s.ringState)
			}
		case locSmall:
			if s.refs != 0 || s.ringState != ringSmall || s.flags&flagWasInMain != 0 {
				return fmt.Errorf("wcache: small slot %d bad state refs=%d ring=%d flags=%d", idx, s.refs, s.ringState, s.flags)
			}
			if gotIdx, ok := c.index[s.key]; !ok || gotIdx != idx {
				return fmt.Errorf("wcache: small slot %d missing from index", idx)
			}
			smallCnt++
			smallB += s.weight
		case locMain:
			if s.refs != 0 || s.ringState != ringMain || s.flags&flagWasInMain == 0 {
				return fmt.Errorf("wcache: main slot %d bad state refs=%d ring=%d flags=%d", idx, s.refs, s.ringState, s.flags)
			}
			if gotIdx, ok := c.index[s.key]; !ok || gotIdx != idx {
				return fmt.Errorf("wcache: main slot %d missing from index", idx)
			}
			mainCnt++
			mainB += s.weight
		case locPin:
			if s.refs == 0 {
				return fmt.Errorf("wcache: pinned slot %d has refs=0", idx)
			}
			if s.ringState == ringSmall && s.flags&flagWasInMain != 0 {
				return fmt.Errorf("wcache: pinned slot %d in small ring with flagWasInMain", idx)
			}
			if s.ringState == ringMain && s.flags&flagWasInMain == 0 {
				return fmt.Errorf("wcache: pinned slot %d in main ring without flagWasInMain", idx)
			}
			if gotIdx, ok := c.index[s.key]; !ok || gotIdx != idx {
				return fmt.Errorf("wcache: pinned slot %d missing from index", idx)
			}
			pinCnt++
			pinB += s.weight
		default:
			return fmt.Errorf("wcache: slot %d invalid loc=%d", idx, s.loc)
		}

		if s.loc != locFree {
			if s.owner != 0 {
				ownedActiveCnt++
			} else if s.ownerPrev != 0 || s.ownerNext != 0 {
				return fmt.Errorf("wcache: unowned slot %d has owner links prev=%d next=%d", idx, s.ownerPrev, s.ownerNext)
			}
		}
	}

	if smallCnt != c.smallCount || mainCnt != c.mainCount || pinCnt != c.pinnedCount {
		return fmt.Errorf("wcache: count mismatch small=%d/%d main=%d/%d pin=%d/%d",
			smallCnt, c.smallCount, mainCnt, c.mainCount, pinCnt, c.pinnedCount)
	}
	if smallB != c.smallBytes || mainB != c.mainBytes || pinB != c.pinnedBytes {
		return fmt.Errorf("wcache: bytes mismatch small=%d/%d main=%d/%d pin=%d/%d",
			smallB, c.smallBytes, mainB, c.mainBytes, pinB, c.pinnedBytes)
	}
	if smallDeadCnt != c.smallDead || mainDeadCnt != c.mainDead {
		return fmt.Errorf("wcache: dead count mismatch small=%d/%d main=%d/%d",
			smallDeadCnt, c.smallDead, mainDeadCnt, c.mainDead)
	}

	// Verify free list.
	seenFree := make([]bool, len(c.slots))
	freeWalk := 0
	for cur := c.freeHead; cur != 0; {
		if int(cur) >= len(c.slots) {
			return fmt.Errorf("wcache: free list out of bounds: %d", cur)
		}
		if seenFree[cur] {
			return fmt.Errorf("wcache: cycle in free list at %d", cur)
		}
		seenFree[cur] = true
		s := &c.slots[cur]
		if s.loc != locFree || s.ringState != ringNone {
			return fmt.Errorf("wcache: free list slot %d has loc=%d ring=%d", cur, s.loc, s.ringState)
		}
		freeWalk++
		cur = s.ownerNext
	}
	if freeWalk != freeOffRingCnt {
		return fmt.Errorf("wcache: free list len=%d != off-ring free slots=%d", freeWalk, freeOffRingCnt)
	}

	// Verify small and main rings: no duplicates, disjoint, exact counts.
	seenRing := make([]uint8, len(c.slots))
	var ringSmallLive, ringSmallDead int
	for i := range c.small.count {
		idx := c.small.buf[(c.small.head+i)&(len(c.small.buf)-1)]
		if idx == 0 || int(idx) >= len(c.slots) {
			return fmt.Errorf("wcache: small ring out of bounds idx=%d", idx)
		}
		if seenRing[idx] != 0 {
			return fmt.Errorf("wcache: duplicate ring slot %d in small", idx)
		}
		seenRing[idx] = ringSmall
		s := &c.slots[idx]
		if s.ringState != ringSmall {
			return fmt.Errorf("wcache: small ring slot %d has ringState=%d", idx, s.ringState)
		}
		switch s.loc {
		case locSmall:
			ringSmallLive++
		case locFree:
			ringSmallDead++
		case locPin:
		default:
			return fmt.Errorf("wcache: small ring slot %d has invalid loc=%d", idx, s.loc)
		}
	}
	if ringSmallLive != c.smallCount || ringSmallDead != c.smallDead {
		return fmt.Errorf("wcache: small ring mismatch live=%d/%d dead=%d/%d",
			ringSmallLive, c.smallCount, ringSmallDead, c.smallDead)
	}

	var ringMainLive, ringMainDead int
	for i := range c.main.count {
		idx := c.main.buf[(c.main.head+i)&(len(c.main.buf)-1)]
		if idx == 0 || int(idx) >= len(c.slots) {
			return fmt.Errorf("wcache: main ring out of bounds idx=%d", idx)
		}
		if seenRing[idx] != 0 {
			return fmt.Errorf("wcache: duplicate ring slot %d (already in ring %d)", idx, seenRing[idx])
		}
		seenRing[idx] = ringMain
		s := &c.slots[idx]
		if s.ringState != ringMain {
			return fmt.Errorf("wcache: main ring slot %d has ringState=%d", idx, s.ringState)
		}
		switch s.loc {
		case locMain:
			ringMainLive++
		case locFree:
			ringMainDead++
		case locPin:
		default:
			return fmt.Errorf("wcache: main ring slot %d has invalid loc=%d", idx, s.loc)
		}
	}
	if ringMainLive != c.mainCount || ringMainDead != c.mainDead {
		return fmt.Errorf("wcache: main ring mismatch live=%d/%d dead=%d/%d",
			ringMainLive, c.mainCount, ringMainDead, c.mainDead)
	}

	// Verify every slot's ringState matches seenRing.
	for idx := uint32(1); idx < uint32(len(c.slots)); idx++ {
		if c.slots[idx].ringState != seenRing[idx] {
			return fmt.Errorf("wcache: slot %d ringState=%d != actual ring=%d", idx, c.slots[idx].ringState, seenRing[idx])
		}
	}

	// Verify owner chains.
	ownerWalkTotal := 0
	for owner, oh := range c.owners {
		if owner == 0 {
			return errors.New("wcache: owner 0 present in owners map")
		}
		if oh.count == 0 || oh.head == 0 || oh.tail == 0 {
			return fmt.Errorf("wcache: owner %d invalid head=%+v", owner, oh)
		}
		var prev uint32
		var n uint32
		for cur := oh.head; cur != 0; {
			if int(cur) >= len(c.slots) {
				return fmt.Errorf("wcache: owner %d chain out of bounds %d", owner, cur)
			}
			s := &c.slots[cur]
			if s.loc == locFree || s.owner != owner {
				return fmt.Errorf("wcache: owner %d chain slot %d has loc=%d owner=%d", owner, cur, s.loc, s.owner)
			}
			if s.ownerPrev != prev {
				return fmt.Errorf("wcache: owner %d slot %d prev=%d want %d", owner, cur, s.ownerPrev, prev)
			}
			n++
			if n > oh.count {
				return fmt.Errorf("wcache: owner %d chain cycle or excess count > %d", owner, oh.count)
			}
			prev = cur
			cur = s.ownerNext
		}
		if n != oh.count || prev != oh.tail {
			return fmt.Errorf("wcache: owner %d walk count=%d/%d tail=%d/%d", owner, n, oh.count, prev, oh.tail)
		}
		ownerWalkTotal += int(n)
	}
	if ownerWalkTotal != ownedActiveCnt {
		return fmt.Errorf("wcache: owner walk total=%d != owned active slots=%d", ownerWalkTotal, ownedActiveCnt)
	}

	// Verify ghost set bijection.
	if len(c.ghost.ring) > 0 {
		if len(c.ghost.table) != 2*len(c.ghost.ring) {
			return fmt.Errorf("wcache: ghost table len=%d != 2*ring=%d", len(c.ghost.table), 2*len(c.ghost.ring))
		}
		seenGhost := make(map[uint64]struct{}, c.ghost.count)
		for i := range c.ghost.count {
			h := c.ghost.ring[(c.ghost.head+i)&(len(c.ghost.ring)-1)]
			if h == 0 {
				return errors.New("wcache: ghost ring contains zero hash")
			}
			if _, dup := seenGhost[h]; dup {
				return fmt.Errorf("wcache: ghost ring duplicate hash %x", h)
			}
			seenGhost[h] = struct{}{}
			if !c.ghost.contains(h) {
				return fmt.Errorf("wcache: ghost ring hash %x missing from table", h)
			}
		}
		nonZeroTable := 0
		for _, h := range c.ghost.table {
			if h != 0 {
				nonZeroTable++
			}
		}
		if nonZeroTable != c.ghost.count {
			return fmt.Errorf("wcache: ghost table count=%d != ring count=%d", nonZeroTable, c.ghost.count)
		}
	}

	return nil
}

package wcache

import (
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

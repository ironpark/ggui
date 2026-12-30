package wcache

import "math"

const (
	minGhostCap       = 16
	defaultMaxGhost   = 16384
	maxBoundedGhost   = 1 << 20
	minCompactRingLen = 16
)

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

func (c *Cache[K, V]) effectiveSmallRatio() float64 {
	if c.smallRatio <= 0 || c.smallRatio >= 1 {
		return defaultSmallRatio
	}
	return c.smallRatio
}

func (c *Cache[K, V]) ghostTargetCap() int {
	if c.maxEntries > 0 {
		return min(max(c.maxEntries, minGhostCap), maxBoundedGhost)
	}
	live := c.smallCount + c.mainCount
	return min(max(2*live, 64), defaultMaxGhost)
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

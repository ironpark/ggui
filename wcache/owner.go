package wcache

type ownerHead struct {
	head  uint32 // oldest / LRU entry for this owner
	tail  uint32 // newest / MRU entry for this owner
	count uint32
}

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

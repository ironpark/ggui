package wcache

import (
	"errors"
	"fmt"
)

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

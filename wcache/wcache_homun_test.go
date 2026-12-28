package wcache

import (
	"fmt"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

type modelEntry struct {
	valID  int
	weight int64
	owner  uint64
	refs   int
	atime  int64
}

// evictRecorder captures every OnEvict callback during a single SUT call so
// the reference model can verify exact-once eviction semantics and reconcile
// S3-FIFO's legal victim choices.
type evictEvent struct {
	key   int
	valID int
}

type wcacheSUT struct {
	cache    *Cache[int, int]
	evicted  []evictEvent
	nextVal  int
	minAge   int64
	maxBytes int64
	maxEnts  int
	maxOwn   int
	cntPin   bool
}

func (s *wcacheSUT) drainEvents() []evictEvent {
	out := append([]evictEvent(nil), s.evicted...)
	s.evicted = s.evicted[:0]
	return out
}

type wcacheModel struct {
	entries  map[int]modelEntry
	evicted  map[int]int // valID -> eviction count (must always be 1)
	liveVals map[int]int // valID -> key
	tick     int64
	minAge   int64
	maxBytes int64
	maxEnts  int
	maxOwn   int
	cntPin   bool
	nextVal  int
}

func newWCacheModel(maxBytes int64, maxEnts, maxOwn int, minAge int64, cntPin bool) wcacheModel {
	return wcacheModel{
		entries:  make(map[int]modelEntry),
		evicted:  make(map[int]int),
		liveVals: make(map[int]int),
		minAge:   minAge,
		maxBytes: maxBytes,
		maxEnts:  maxEnts,
		maxOwn:   maxOwn,
		cntPin:   cntPin,
	}
}

func (m *wcacheModel) isAgeProtected(atime int64) bool {
	if m.minAge <= 0 {
		return false
	}
	return atime > m.tick-m.minAge
}

func (m *wcacheModel) recordEviction(ev evictEvent, allowPinned, allowAgeProtected bool) error {
	if prev := m.evicted[ev.valID]; prev != 0 {
		return homun.WithFailureID("wcache:double_evict",
			fmt.Errorf("valID %d (key %d) evicted more than once", ev.valID, ev.key))
	}
	ent, ok := m.entries[ev.key]
	if !ok || ent.valID != ev.valID {
		return homun.WithFailureID("wcache:unknown_evict",
			fmt.Errorf("evicted unexpected (key=%d, valID=%d); model has %+v (ok=%v)", ev.key, ev.valID, ent, ok))
	}
	if !allowPinned && ent.refs > 0 {
		return homun.WithFailureID("wcache:pinned_evicted",
			fmt.Errorf("pinned key %d (refs=%d) was evicted", ev.key, ent.refs))
	}
	if !allowAgeProtected && m.isAgeProtected(ent.atime) {
		return homun.WithFailureID("wcache:age_protected_evicted",
			fmt.Errorf("age-protected key %d (atime=%d, tick=%d, minAge=%d) was evicted",
				ev.key, ent.atime, m.tick, m.minAge))
	}
	delete(m.entries, ev.key)
	delete(m.liveVals, ev.valID)
	m.evicted[ev.valID] = 1
	return nil
}

func hashWCacheModel(m wcacheModel) uint64 {
	h := stateful.NewModelHasher()
	h.WriteInt64(m.tick)
	h.WriteInt(len(m.entries))
	stateful.HashMap(h, m.entries,
		func(h *stateful.ModelHasher, k int) { h.WriteInt(k) },
		func(h *stateful.ModelHasher, e modelEntry) {
			h.WriteInt64(e.weight)
			h.WriteUint64(e.owner)
			h.WriteInt(e.refs)
			h.WriteInt64(e.atime)
		},
	)
	return h.Sum64()
}

type putArgs struct {
	key    int
	weight int64
	owner  uint64
}

type trimToArgs struct {
	maxBytes   int64
	maxEntries int
}

type updateWeightArgs struct {
	key    int
	weight int64
}

type putResult struct {
	handle Handle
	valID  int
	events []evictEvent
}

type boolEventsResult struct {
	ok     bool
	events []evictEvent
}

type countEventsResult struct {
	count  int
	events []evictEvent
}

type getResult struct {
	valID int
	ok    bool
}

func TestCacheStatefulHomun(t *testing.T) {
	t.Parallel()

	keyGen := gen.IntRange(0, 24)
	ownerGen := gen.UintRange[uint64](0, 5)
	weightGen := gen.OneOf[int64](0, 1, 10, 25, 60, 120)

	putArgsGen := homun.Custom(func(s *homun.Source) putArgs {
		return putArgs{
			key:    s.Draw(keyGen),
			weight: s.Draw(weightGen),
			owner:  s.Draw(ownerGen),
		}
	})

	updWeightGen := homun.Custom(func(s *homun.Source) updateWeightArgs {
		return updateWeightArgs{
			key:    s.Draw(keyGen),
			weight: s.Draw(weightGen),
		}
	})

	trimToGen := homun.Custom(func(s *homun.Source) trimToArgs {
		return trimToArgs{
			maxBytes:   s.Draw(gen.OneOf[int64](-1, 0, 50, 150)),
			maxEntries: s.Draw(gen.OneOf(-1, 0, 3, 8)),
		}
	})

	applyPut := func(m *wcacheModel, a putArgs, res putResult, pinned bool) error {
		if !res.handle.Valid() {
			return homun.WithFailureID("wcache:invalid_handle", fmt.Errorf("Put returned invalid handle"))
		}
		m.nextVal++
		if res.valID != m.nextVal {
			return fmt.Errorf("valID desync: got %d want %d", res.valID, m.nextVal)
		}
		events := res.events
		if old, exists := m.entries[a.key]; exists {
			// Overwrite must fire OnEvict on old value first.
			if len(events) == 0 || events[0].key != a.key || events[0].valID != old.valID {
				return homun.WithFailureID("wcache:overwrite_evict_missing",
					fmt.Errorf("overwrite key %d (old valID=%d) missing leading OnEvict; got %+v", a.key, old.valID, events))
			}
			if m.evicted[old.valID] != 0 {
				return homun.WithFailureID("wcache:double_evict", fmt.Errorf("double evict on overwrite valID %d", old.valID))
			}
			delete(m.liveVals, old.valID)
			m.evicted[old.valID] = 1
			events = events[1:]

			refs := old.refs
			if pinned {
				refs++
			}
			m.entries[a.key] = modelEntry{
				valID:  res.valID,
				weight: a.weight,
				owner:  a.owner,
				refs:   refs,
				atime:  m.tick,
			}
		} else {
			refs := 0
			if pinned {
				refs = 1
			}
			m.entries[a.key] = modelEntry{
				valID:  res.valID,
				weight: a.weight,
				owner:  a.owner,
				refs:   refs,
				atime:  m.tick,
			}
		}
		m.liveVals[res.valID] = a.key

		// Any subsequent events during Put must be legal evictions (not pinned, not age-protected, not the newly put key).
		for _, ev := range events {
			if ev.key == a.key {
				return homun.WithFailureID("wcache:put_evicted_self",
					fmt.Errorf("Put evicted its own just-inserted key %d", a.key))
			}
			if err := m.recordEviction(ev, false, false); err != nil {
				return err
			}
		}
		return nil
	}

	putRule := stateful.StaticRule("Put", 12, putArgsGen,
		func(sut *wcacheSUT, a putArgs) putResult {
			sut.nextVal++
			vid := sut.nextVal
			h := sut.cache.Put(a.key, vid, a.weight, a.owner)
			return putResult{handle: h, valID: vid, events: sut.drainEvents()}
		},
		func(m *wcacheModel, a putArgs, res putResult) error {
			return applyPut(m, a, res, false)
		},
	)

	putPinnedRule := stateful.StaticRule("PutPinned", 6, putArgsGen,
		func(sut *wcacheSUT, a putArgs) putResult {
			sut.nextVal++
			vid := sut.nextVal
			h := sut.cache.PutPinned(a.key, vid, a.weight, a.owner)
			return putResult{handle: h, valID: vid, events: sut.drainEvents()}
		},
		func(m *wcacheModel, a putArgs, res putResult) error {
			return applyPut(m, a, res, true)
		},
	)

	getRule := stateful.StaticRule("Get", 10, keyGen,
		func(sut *wcacheSUT, k int) getResult {
			v, ok := sut.cache.Get(k)
			return getResult{valID: v, ok: ok}
		},
		func(m *wcacheModel, k int, got getResult) error {
			ent, ok := m.entries[k]
			if got.ok != ok || (ok && got.valID != ent.valID) {
				return fmt.Errorf("Get(%d) = (%d,%v), want (%d,%v)", k, got.valID, got.ok, ent.valID, ok)
			}
			if ok {
				ent.atime = m.tick
				m.entries[k] = ent
			}
			return nil
		},
	)

	peekRule := stateful.StaticRule("Peek", 4, keyGen,
		func(sut *wcacheSUT, k int) getResult {
			v, ok := sut.cache.Peek(k)
			return getResult{valID: v, ok: ok}
		},
		func(m *wcacheModel, k int, got getResult) error {
			ent, ok := m.entries[k]
			if got.ok != ok || (ok && got.valID != ent.valID) {
				return fmt.Errorf("Peek(%d) = (%d,%v), want (%d,%v)", k, got.valID, got.ok, ent.valID, ok)
			}
			return nil
		},
	)

	getOrPinRule := stateful.StaticRule("GetOrPin", 5, keyGen,
		func(sut *wcacheSUT, k int) getResult {
			v, ok := sut.cache.GetOrPin(k)
			return getResult{valID: v, ok: ok}
		},
		func(m *wcacheModel, k int, got getResult) error {
			ent, ok := m.entries[k]
			if got.ok != ok || (ok && got.valID != ent.valID) {
				return fmt.Errorf("GetOrPin(%d) = (%d,%v), want (%d,%v)", k, got.valID, got.ok, ent.valID, ok)
			}
			if ok {
				ent.refs++
				ent.atime = m.tick
				m.entries[k] = ent
			}
			return nil
		},
	)

	pinRule := stateful.StaticRule("Pin", 6, keyGen,
		func(sut *wcacheSUT, k int) bool {
			return sut.cache.Pin(k)
		},
		func(m *wcacheModel, k int, got bool) error {
			ent, ok := m.entries[k]
			if got != ok {
				return fmt.Errorf("Pin(%d) = %v, want %v", k, got, ok)
			}
			if ok {
				ent.refs++
				ent.atime = m.tick
				m.entries[k] = ent
			}
			return nil
		},
	)

	unpinRule := stateful.StaticRule("Unpin", 8, keyGen,
		func(sut *wcacheSUT, k int) boolEventsResult {
			ok := sut.cache.Unpin(k)
			return boolEventsResult{ok: ok, events: sut.drainEvents()}
		},
		func(m *wcacheModel, k int, res boolEventsResult) error {
			ent, ok := m.entries[k]
			want := ok && ent.refs > 0
			if res.ok != want {
				return fmt.Errorf("Unpin(%d) = %v, want %v", k, res.ok, want)
			}
			if want {
				ent.refs--
				m.entries[k] = ent
			}
			for _, ev := range res.events {
				if err := m.recordEviction(ev, false, false); err != nil {
					return err
				}
			}
			return nil
		},
	)

	updateWeightRule := stateful.StaticRule("UpdateWeight", 6, updWeightGen,
		func(sut *wcacheSUT, a updateWeightArgs) boolEventsResult {
			ok := sut.cache.UpdateWeight(a.key, a.weight)
			return boolEventsResult{ok: ok, events: sut.drainEvents()}
		},
		func(m *wcacheModel, a updateWeightArgs, res boolEventsResult) error {
			ent, ok := m.entries[a.key]
			if res.ok != ok {
				return fmt.Errorf("UpdateWeight(%d) = %v, want %v", a.key, res.ok, ok)
			}
			if ok {
				ent.weight = a.weight
				m.entries[a.key] = ent
			}
			for _, ev := range res.events {
				if ev.key == a.key {
					return fmt.Errorf("UpdateWeight evicted updated key %d itself", a.key)
				}
				if err := m.recordEviction(ev, false, false); err != nil {
					return err
				}
			}
			return nil
		},
	)

	updateValueRule := stateful.StaticRule("UpdateValue", 5, updWeightGen,
		func(sut *wcacheSUT, a updateWeightArgs) boolEventsResult {
			// Mutate weight and stamp new value in-place (preserving valID so conservation accounting stays exact).
			v, _ := sut.cache.Peek(a.key)
			ok := sut.cache.UpdateValue(a.key, v, a.weight)
			return boolEventsResult{ok: ok, events: sut.drainEvents()}
		},
		func(m *wcacheModel, a updateWeightArgs, res boolEventsResult) error {
			ent, ok := m.entries[a.key]
			if res.ok != ok {
				return fmt.Errorf("UpdateValue(%d) = %v, want %v", a.key, res.ok, ok)
			}
			if ok {
				ent.weight = a.weight
				ent.atime = m.tick
				m.entries[a.key] = ent
			}
			for _, ev := range res.events {
				if ev.key == a.key {
					return fmt.Errorf("UpdateValue evicted updated key %d itself", a.key)
				}
				if err := m.recordEviction(ev, false, false); err != nil {
					return err
				}
			}
			return nil
		},
	)

	deleteRule := stateful.StaticRule("Delete", 5, keyGen,
		func(sut *wcacheSUT, k int) boolEventsResult {
			_, ok := sut.cache.Delete(k)
			return boolEventsResult{ok: ok, events: sut.drainEvents()}
		},
		func(m *wcacheModel, k int, res boolEventsResult) error {
			ent, ok := m.entries[k]
			if res.ok != ok {
				return fmt.Errorf("Delete(%d) = %v, want %v", k, res.ok, ok)
			}
			if !ok {
				if len(res.events) != 0 {
					return fmt.Errorf("Delete missing key fired events: %+v", res.events)
				}
				return nil
			}
			if len(res.events) != 1 || res.events[0].key != k || res.events[0].valID != ent.valID {
				return fmt.Errorf("Delete(%d) events = %+v, want single (%d,%d)", k, res.events, k, ent.valID)
			}
			return m.recordEviction(res.events[0], true, true)
		},
	)

	deleteOwnerRule := stateful.StaticRule("DeleteOwner", 4, ownerGen,
		func(sut *wcacheSUT, owner uint64) countEventsResult {
			n := sut.cache.DeleteOwner(owner, nil)
			return countEventsResult{count: n, events: sut.drainEvents()}
		},
		func(m *wcacheModel, owner uint64, res countEventsResult) error {
			want := 0
			if owner != 0 {
				for _, e := range m.entries {
					if e.owner == owner {
						want++
					}
				}
			}
			if res.count != want || len(res.events) != want {
				return fmt.Errorf("DeleteOwner(%d): count=%d events=%d want %d", owner, res.count, len(res.events), want)
			}
			for _, ev := range res.events {
				if m.entries[ev.key].owner != owner {
					return fmt.Errorf("DeleteOwner(%d) evicted key %d of owner %d", owner, ev.key, m.entries[ev.key].owner)
				}
				if err := m.recordEviction(ev, true, true); err != nil {
					return err
				}
			}
			return nil
		},
	)

	deleteUnpinnedOwnerRule := stateful.StaticRule("DeleteUnpinnedOwner", 4, ownerGen,
		func(sut *wcacheSUT, owner uint64) countEventsResult {
			n := sut.cache.DeleteUnpinnedOwner(owner, nil)
			return countEventsResult{count: n, events: sut.drainEvents()}
		},
		func(m *wcacheModel, owner uint64, res countEventsResult) error {
			want := 0
			if owner != 0 {
				for _, e := range m.entries {
					if e.owner == owner && e.refs == 0 {
						want++
					}
				}
			}
			if res.count != want || len(res.events) != want {
				return fmt.Errorf("DeleteUnpinnedOwner(%d): count=%d events=%d want %d", owner, res.count, len(res.events), want)
			}
			for _, ev := range res.events {
				if m.entries[ev.key].owner != owner {
					return fmt.Errorf("DeleteUnpinnedOwner(%d) evicted wrong owner", owner)
				}
				if err := m.recordEviction(ev, false, true); err != nil {
					return err
				}
			}
			return nil
		},
	)

	trimRule := stateful.NoArgRule("Trim", 4,
		func(sut *wcacheSUT) countEventsResult {
			n := sut.cache.Trim()
			return countEventsResult{count: n, events: sut.drainEvents()}
		},
		func(m *wcacheModel, res countEventsResult) error {
			if res.count != len(res.events) {
				return fmt.Errorf("Trim returned %d != %d events", res.count, len(res.events))
			}
			for _, ev := range res.events {
				if err := m.recordEviction(ev, false, false); err != nil {
					return err
				}
			}
			return nil
		},
	)

	trimToRule := stateful.StaticRule("TrimTo", 3, trimToGen,
		func(sut *wcacheSUT, a trimToArgs) countEventsResult {
			n := sut.cache.TrimTo(a.maxBytes, a.maxEntries)
			return countEventsResult{count: n, events: sut.drainEvents()}
		},
		func(m *wcacheModel, _ trimToArgs, res countEventsResult) error {
			if res.count != len(res.events) {
				return fmt.Errorf("TrimTo returned %d != %d events", res.count, len(res.events))
			}
			for _, ev := range res.events {
				if err := m.recordEviction(ev, false, false); err != nil {
					return err
				}
			}
			return nil
		},
	)

	advanceTickRule := stateful.StaticRule("AdvanceTick", 5, gen.IntRange[int64](1, 5),
		func(sut *wcacheSUT, delta int64) int64 {
			next := sut.cache.Tick() + delta
			sut.cache.SetTick(next)
			return next
		},
		func(m *wcacheModel, delta int64, got int64) error {
			m.tick += delta
			if got != m.tick {
				return fmt.Errorf("Tick = %d, want %d", got, m.tick)
			}
			return nil
		},
	)

	evictOlderThanRule := stateful.StaticRule("EvictOlderThan", 4, gen.IntRange[int64](0, 4),
		func(sut *wcacheSUT, ageBack int64) countEventsResult {
			cutoff := sut.cache.Tick() - ageBack
			n := sut.cache.EvictOlderThan(cutoff)
			return countEventsResult{count: n, events: sut.drainEvents()}
		},
		func(m *wcacheModel, ageBack int64, res countEventsResult) error {
			cutoff := m.tick - ageBack
			want := 0
			for _, e := range m.entries {
				if e.refs == 0 && e.atime < cutoff {
					want++
				}
			}
			if res.count != want || len(res.events) != want {
				return fmt.Errorf("EvictOlderThan(%d): count=%d events=%d want %d", cutoff, res.count, len(res.events), want)
			}
			for _, ev := range res.events {
				if m.entries[ev.key].atime >= cutoff {
					return fmt.Errorf("EvictOlderThan(%d) evicted key %d with atime=%d", cutoff, ev.key, m.entries[ev.key].atime)
				}
				if err := m.recordEviction(ev, false, true); err != nil {
					return err
				}
			}
			return nil
		},
	)

	clearRule := stateful.NoArgRule("Clear", 2,
		func(sut *wcacheSUT) []evictEvent {
			sut.cache.Clear()
			return sut.drainEvents()
		},
		func(m *wcacheModel, events []evictEvent) error {
			if len(events) != len(m.entries) {
				return fmt.Errorf("Clear fired %d events, want %d", len(events), len(m.entries))
			}
			for _, ev := range events {
				if err := m.recordEviction(ev, true, true); err != nil {
					return err
				}
			}
			return nil
		},
	)

	stateful.Run(t, stateful.Config[*wcacheSUT, wcacheModel]{
		Init: func(t *homun.T) (*wcacheSUT, wcacheModel) {
			maxBytes := t.Draw("maxBytes", gen.OneOf[int64](0, 50, 120, 300))
			maxEnts := t.Draw("maxEntries", gen.OneOf(0, 4, 8, 16))
			maxOwn := t.Draw("maxPerOwner", gen.OneOf(0, 2, 4))
			minAge := t.Draw("minEvictAge", gen.OneOf[int64](0, 1, 2, 3))
			ratio := t.Draw("smallRatio", gen.OneOf(0.10, 0.25, 0.50))
			cntPin := t.Draw("countPinned", gen.Bool())

			sut := &wcacheSUT{
				maxBytes: maxBytes,
				maxEnts:  maxEnts,
				maxOwn:   maxOwn,
				minAge:   minAge,
				cntPin:   cntPin,
			}
			sut.cache = New(Config[int, int]{
				MaxBytes:            maxBytes,
				MaxEntries:          maxEnts,
				SmallRatio:          ratio,
				MaxPerOwner:         maxOwn,
				MinEvictAge:         minAge,
				CountPinnedInBudget: cntPin,
				OnEvict: func(k, v int) {
					sut.evicted = append(sut.evicted, evictEvent{key: k, valID: v})
				},
			})
			return sut, newWCacheModel(maxBytes, maxEnts, maxOwn, minAge, cntPin)
		},
		HashModel: hashWCacheModel,
		Actions: []stateful.ActionSpec[*wcacheSUT, wcacheModel]{
			putRule,
			putPinnedRule,
			getRule,
			peekRule,
			getOrPinRule,
			pinRule,
			unpinRule,
			updateWeightRule,
			updateValueRule,
			deleteRule,
			deleteOwnerRule,
			deleteUnpinnedOwnerRule,
			trimRule,
			trimToRule,
			advanceTickRule,
			evictOlderThanRule,
			clearRule,
		},
		CheckInvariant: func(sut *wcacheSUT, m wcacheModel) error {
			if err := sut.cache.Validate(); err != nil {
				return homun.WithFailureID("wcache:validate", err)
			}
			if sut.cache.Len() != len(m.entries) {
				return fmt.Errorf("Len()=%d, model=%d", sut.cache.Len(), len(m.entries))
			}

			var wantBytes, wantPinnedBytes int64
			var wantPinnedLen int
			ownerCounts := make(map[uint64]int)
			for k, ent := range m.entries {
				gotV, ok := sut.cache.Peek(k)
				if !ok || gotV != ent.valID {
					return fmt.Errorf("key %d: Peek=(%d,%v), want (%d,true)", k, gotV, ok, ent.valID)
				}
				if gotRefs := sut.cache.Refs(k); gotRefs != ent.refs {
					return fmt.Errorf("key %d: Refs=%d, want %d", k, gotRefs, ent.refs)
				}
				if ent.refs > 0 {
					wantPinnedLen++
					wantPinnedBytes += ent.weight
				} else {
					wantBytes += ent.weight
				}
				if ent.owner != 0 {
					ownerCounts[ent.owner]++
				}
			}

			if sut.cache.PinnedLen() != wantPinnedLen {
				return fmt.Errorf("PinnedLen=%d, want %d", sut.cache.PinnedLen(), wantPinnedLen)
			}
			if sut.cache.UnpinnedLen() != len(m.entries)-wantPinnedLen {
				return fmt.Errorf("UnpinnedLen=%d, want %d", sut.cache.UnpinnedLen(), len(m.entries)-wantPinnedLen)
			}
			if sut.cache.Bytes() != wantBytes {
				return fmt.Errorf("Bytes=%d, want %d", sut.cache.Bytes(), wantBytes)
			}
			if sut.cache.PinnedBytes() != wantPinnedBytes {
				return fmt.Errorf("PinnedBytes=%d, want %d", sut.cache.PinnedBytes(), wantPinnedBytes)
			}
			if sut.cache.LiveBytes() != wantBytes+wantPinnedBytes {
				return fmt.Errorf("LiveBytes=%d, want %d", sut.cache.LiveBytes(), wantBytes+wantPinnedBytes)
			}

			// Exact owner counts across all owners 0..5.
			for o := uint64(0); o <= 5; o++ {
				if got := sut.cache.OwnerLen(o); got != ownerCounts[o] {
					return fmt.Errorf("OwnerLen(%d)=%d, want %d", o, got, ownerCounts[o])
				}
			}

			// Exact-once conservation law: every value ever put is either live OR evicted once.
			if len(m.liveVals)+len(m.evicted) != m.nextVal {
				return homun.WithFailureID("wcache:conservation",
					fmt.Errorf("live(%d)+evicted(%d) != totalPuts(%d)", len(m.liveVals), len(m.evicted), m.nextVal))
			}
			return nil
		},
		MaxSteps: 80,
	}, homun.WithChecks(200))
}

func TestCacheTrimStrictBudgetHomun(t *testing.T) {
	t.Parallel()
	homun.Check(t, func(t *homun.T) {
		maxBytes := t.Draw("maxBytes", gen.IntRange[int64](0, 500))
		maxEnts := t.Draw("maxEntries", gen.IntRange(0, 20))
		cntPin := t.Draw("countPinned", gen.Bool())
		allowPins := t.Draw("allowPins", gen.BoolP(0.65))
		nOps := t.Draw("nOps", gen.IntRange(1, 50))

		evicted := 0
		c := New(Config[int, int]{
			MaxBytes:            maxBytes,
			MaxEntries:          maxEnts,
			CountPinnedInBudget: cntPin,
			OnEvict:             func(_, _ int) { evicted++ },
		})

		puts := 0
		for range nOps {
			k := t.Draw("k", gen.IntRange(0, 30))
			w := t.Draw("w", gen.IntRange[int64](0, 200))
			pin := allowPins && t.Draw("pin", gen.Chance(1, 5))
			puts++
			if pin {
				c.PutPinned(k, puts, w, 0)
			} else {
				c.Put(k, puts, w, 0)
			}
		}

		c.Trim()
		if err := c.Validate(); err != nil {
			t.Fatalf("Validate after Trim: %v", err)
		}
		if c.Len()+evicted != puts {
			t.Fatalf("conservation violated: len=%d + evicted=%d != puts=%d", c.Len(), evicted, puts)
		}

		t.CoverBool("has_pinned", 20, 20, c.PinnedLen() > 0)
		t.CoverBool("has_byte_limit", 50, 1, maxBytes > 0)

		// After explicit Trim() with MinEvictAge==0, if any unpinned entries remain,
		// the cache MUST be strictly within both MaxBytes and MaxEntries.
		if c.UnpinnedLen() > 0 {
			if maxBytes > 0 {
				metric := c.Bytes()
				if cntPin {
					metric = c.LiveBytes()
				}
				if metric > maxBytes {
					t.Fatalf("after Trim with unpinned remaining: bytes=%d > maxBytes=%d", metric, maxBytes)
				}
			}
			if maxEnts > 0 {
				metric := c.UnpinnedLen()
				if cntPin {
					metric = c.Len()
				}
				if metric > maxEnts {
					t.Fatalf("after Trim with unpinned remaining: entries=%d > maxEntries=%d", metric, maxEnts)
				}
			}
		}
	}, homun.WithChecks(200), homun.WithStrictCoverage())
}

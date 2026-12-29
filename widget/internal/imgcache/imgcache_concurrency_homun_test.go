package imgcache

import (
	"context"
	"errors"
	"fmt"
	"image"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/sched"
	"github.com/ironpark/homun/stateful"
)

type trackedTex struct {
	id        int64
	w, h      int
	bytes     int64
	freeCount atomic.Int64
}

type texTracker struct {
	mu           sync.Mutex
	nextID       int64
	all          []*trackedTex
	doubleFrees  int64
	nilFrees     int64
	badImageType int64
	badPixelLen  int64
	freedCount   int64
	uploaded     int64
}

func (tr *texTracker) upload(img image.Image) (*trackedTex, int64) {
	m, ok := img.(*image.RGBA)
	b := img.Bounds()
	bytes := int64(b.Dx() * b.Dy() * 4)
	tr.mu.Lock()
	if !ok {
		tr.badImageType++
	} else if len(m.Pix) != int(bytes) {
		tr.badPixelLen++
	}
	tr.nextID++
	tx := &trackedTex{
		id:    tr.nextID,
		w:     b.Dx(),
		h:     b.Dy(),
		bytes: bytes,
	}
	tr.all = append(tr.all, tx)
	tr.uploaded++
	tr.mu.Unlock()
	return tx, bytes
}

func (tr *texTracker) free(tx *trackedTex) {
	if tx == nil {
		tr.mu.Lock()
		tr.nilFrees++
		tr.mu.Unlock()
		return
	}
	n := tx.freeCount.Add(1)
	tr.mu.Lock()
	if n != 1 {
		tr.doubleFrees++
	} else {
		tr.freedCount++
	}
	tr.mu.Unlock()
}

func (tr *texTracker) verifyNoAnomalies() error {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if tr.nilFrees > 0 {
		return homun.WithFailureID("imgcache:nil_free", fmt.Errorf("nil free calls: %d", tr.nilFrees))
	}
	if tr.doubleFrees > 0 {
		return homun.WithFailureID("imgcache:double_free", fmt.Errorf("double free calls: %d", tr.doubleFrees))
	}
	if tr.badImageType > 0 {
		return homun.WithFailureID("imgcache:upload_not_rgba", fmt.Errorf("non-RGBA uploads: %d", tr.badImageType))
	}
	if tr.badPixelLen > 0 {
		return homun.WithFailureID("imgcache:upload_bad_pixlen", fmt.Errorf("bad RGBA pixel length uploads: %d", tr.badPixelLen))
	}
	return nil
}

func (tr *texTracker) verifyAllFreed() error {
	if err := tr.verifyNoAnomalies(); err != nil {
		return err
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	leaked := 0
	for _, tx := range tr.all {
		if fc := tx.freeCount.Load(); fc != 1 {
			leaked++
		}
	}
	if leaked > 0 || tr.freedCount != tr.uploaded {
		return homun.WithFailureID("imgcache:texture_leak",
			fmt.Errorf("uploaded=%d freed=%d leaked=%d", tr.uploaded, tr.freedCount, leaked))
	}
	return nil
}

func checkCacheStructuralInvariants(c *Cache[*trackedTex]) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	idleCount := 0
	var idleSum int64
	for k, e := range c.entries {
		if e == nil {
			return homun.WithFailureID("imgcache:nil_entry", fmt.Errorf("nil entry for key %v", k))
		}
		if e.key != k {
			return homun.WithFailureID("imgcache:key_mismatch", fmt.Errorf("entry key %v != map key %v", e.key, k))
		}
		if e.dead {
			return homun.WithFailureID("imgcache:dead_in_map", fmt.Errorf("dead entry still in cache for key %v", k))
		}
		if e.refs < 0 {
			return homun.WithFailureID("imgcache:negative_refs", fmt.Errorf("entry %v has negative refs %d", k, e.refs))
		}
		if e.refs == 0 && !e.idle {
			return homun.WithFailureID("imgcache:zero_ref_not_idle", fmt.Errorf("entry %v has refs=0 but idle=false (status=%d)", k, e.status))
		}
		if e.refs > 0 && e.idle {
			return homun.WithFailureID("imgcache:live_ref_idle", fmt.Errorf("entry %v has refs=%d but idle=true", k, e.refs))
		}
		if e.status == Ready {
			if e.tex == nil {
				return homun.WithFailureID("imgcache:ready_nil_tex", fmt.Errorf("ready entry %v has nil tex", k))
			}
			if fc := e.tex.freeCount.Load(); fc != 0 {
				return homun.WithFailureID("imgcache:live_tex_freed", fmt.Errorf("live ready entry %v has tex freeCount=%d", k, fc))
			}
		}
		if e.idle {
			if e.status != Ready {
				return homun.WithFailureID("imgcache:idle_not_ready", fmt.Errorf("idle entry %v has status=%d", k, e.status))
			}
			if e.uploading || e.decoded != nil {
				return homun.WithFailureID("imgcache:idle_pending_upload", fmt.Errorf("idle entry %v still uploading=%v decoded=%v", k, e.uploading, e.decoded != nil))
			}
			idleCount++
			idleSum += e.bytes
		}
	}

	if idleSum != c.idleSum {
		return homun.WithFailureID("imgcache:idle_sum_mismatch",
			fmt.Errorf("computed idleSum=%d != cached c.idleSum=%d", idleSum, c.idleSum))
	}
	if c.idleSum > c.limit {
		return homun.WithFailureID("imgcache:idle_over_limit",
			fmt.Errorf("idleSum=%d > limit=%d", c.idleSum, c.limit))
	}
	if c.store.Bytes() != c.idleSum {
		return homun.WithFailureID("imgcache:store_bytes_mismatch",
			fmt.Errorf("store.Bytes()=%d != idleSum=%d", c.store.Bytes(), c.idleSum))
	}
	if c.store.Len() != len(c.entries) {
		return homun.WithFailureID("imgcache:store_len_mismatch",
			fmt.Errorf("store.Len()=%d != entries=%d", c.store.Len(), len(c.entries)))
	}
	if c.store.UnpinnedLen() != idleCount || c.store.PinnedLen() != len(c.entries)-idleCount {
		return homun.WithFailureID("imgcache:store_pin_mismatch",
			fmt.Errorf("store unpinned=%d pinned=%d, want %d %d",
				c.store.UnpinnedLen(), c.store.PinnedLen(), idleCount, len(c.entries)-idleCount))
	}
	return nil
}

// --- Stateful Parallel Linearizability Suite ---

type parKeySpec struct {
	key  Key
	side int // image side (bytes = side*side*4)
}

var parKeys = []parKeySpec{
	{key: Key{Src: "a"}, side: 2},             // 16 B
	{key: Key{Src: "b"}, side: 3},             // 36 B
	{key: Key{Src: "c"}, side: 4},             // 64 B
	{key: Key{Src: "d", W: 2, H: 2}, side: 2}, // 16 B
}

func parKeyBytes(idx int) int64 {
	s := parKeys[idx].side
	return int64(s * s * 4)
}

type parModel struct {
	limit     int64
	idleSum   int64
	holds     [4]int
	present   [4]bool
	freq      [4]uint8
	wasInMain [4]bool
	inGhost   [4]bool
	small     []int    // head (evicted first) -> tail (newest)
	main      []int    // head (evicted first) -> tail (newest)
	ringOf    [4]uint8 // 0=none, 1=small, 2=main (tracks lazy ring membership like wcache)
}

func newParModel(limit int64) parModel {
	return parModel{limit: max(limit, 0)}
}

func cloneParModel(m parModel) parModel {
	m.small = slices.Clone(m.small)
	m.main = slices.Clone(m.main)
	return m
}

func equalParModel(a, b parModel) bool {
	return a.limit == b.limit &&
		a.idleSum == b.idleSum &&
		a.holds == b.holds &&
		a.present == b.present &&
		a.freq == b.freq &&
		a.wasInMain == b.wasInMain &&
		a.inGhost == b.inGhost &&
		a.ringOf == b.ringOf &&
		slices.Equal(a.small, b.small) &&
		slices.Equal(a.main, b.main)
}

func hashParModel(m parModel) uint64 {
	h := stateful.NewModelHasher()
	h.WriteInt64(m.limit)
	h.WriteInt64(m.idleSum)
	for i := range m.holds {
		h.WriteInt(m.holds[i])
		h.WriteBool(m.present[i])
		h.WriteInt(int(m.freq[i]))
		h.WriteBool(m.wasInMain[i])
		h.WriteBool(m.inGhost[i])
		h.WriteInt(int(m.ringOf[i]))
	}
	stateful.HashSlice(h, m.small, func(h *stateful.ModelHasher, v int) { h.WriteInt(v) })
	stateful.HashSlice(h, m.main, func(h *stateful.ModelHasher, v int) { h.WriteInt(v) })
	return h.Sum64()
}

func (m *parModel) smallBytes() int64 {
	var b int64
	for i := range 4 {
		if m.present[i] && m.holds[i] == 0 && !m.wasInMain[i] {
			b += parKeyBytes(i)
		}
	}
	return b
}

func (m *parModel) smallCount() int {
	n := 0
	for i := range 4 {
		if m.present[i] && m.holds[i] == 0 && !m.wasInMain[i] {
			n++
		}
	}
	return n
}

func (m *parModel) mainCount() int {
	n := 0
	for i := range 4 {
		if m.present[i] && m.holds[i] == 0 && m.wasInMain[i] {
			n++
		}
	}
	return n
}

func (m *parModel) hold(idx int) {
	if !m.present[idx] {
		m.present[idx] = true
		m.holds[idx] = 1
		m.freq[idx] = 0
		m.wasInMain[idx] = m.inGhost[idx]
		m.ringOf[idx] = 0
		return
	}
	if m.freq[idx] < 3 {
		m.freq[idx]++
	}
	if m.holds[idx] == 0 {
		m.idleSum -= parKeyBytes(idx)
	}
	m.holds[idx]++
}

func (m *parModel) unpin(idx int) {
	m.holds[idx]--
	if m.holds[idx] > 0 {
		return
	}
	m.idleSum += parKeyBytes(idx)
	if m.wasInMain[idx] {
		if m.ringOf[idx] == 0 {
			m.ringOf[idx] = 2
			m.main = append(m.main, idx)
		}
	} else {
		if m.ringOf[idx] == 0 {
			m.ringOf[idx] = 1
			m.small = append(m.small, idx)
		}
	}
	m.evict()
}

func (m *parModel) evict() {
	if m.idleSum <= m.limit {
		return
	}
	var smallMaxBytes int64
	if m.limit > 0 {
		smallMaxBytes = max(1, int64(float64(m.limit)*0.10))
	}
	for m.idleSum > m.limit && (m.smallCount() > 0 || m.mainCount() > 0) {
		trySmall := false
		if m.smallCount() > 0 {
			if m.mainCount() == 0 || m.limit == 0 || m.smallBytes() > smallMaxBytes {
				trySmall = true
			}
		}
		if trySmall {
			for len(m.small) > 0 {
				idx := m.small[0]
				m.small = m.small[1:]
				if !m.present[idx] || m.holds[idx] > 0 {
					m.ringOf[idx] = 0
					continue
				}
				if m.freq[idx] > 0 {
					m.freq[idx] = 0
					m.wasInMain[idx] = true
					m.ringOf[idx] = 2
					m.main = append(m.main, idx)
					continue
				}
				m.ringOf[idx] = 0
				m.present[idx] = false
				m.idleSum -= parKeyBytes(idx)
				m.inGhost[idx] = true
				break
			}
		} else {
			for len(m.main) > 0 {
				idx := m.main[0]
				m.main = m.main[1:]
				if !m.present[idx] || m.holds[idx] > 0 {
					m.ringOf[idx] = 0
					continue
				}
				if m.freq[idx] > 0 {
					m.freq[idx]--
					m.main = append(m.main, idx)
					continue
				}
				m.ringOf[idx] = 0
				m.present[idx] = false
				m.idleSum -= parKeyBytes(idx)
				break
			}
		}
	}
	if m.entryCount() == 0 {
		m.small = nil
		m.main = nil
		m.ringOf = [4]uint8{}
	}
}

func (m *parModel) entryCount() int {
	n := 0
	for _, p := range m.present {
		if p {
			n++
		}
	}
	return n
}

type dropResult uint8

const (
	dropOK dropResult = iota
	dropEmpty
	dropHoldInFlight
)

type parCacheSUT struct {
	c             *Cache[*trackedTex]
	tr            *texTracker
	loaderWG      sync.WaitGroup
	bagMu         sync.Mutex
	held          [4][]*Entry[*trackedTex]
	inFlightHolds [4]int
	inFlightDrops [4]int // out of held, and not released yet
}

func newParCacheSUT(limit int64) *parCacheSUT {
	tr := &texTracker{}
	s := &parCacheSUT{tr: tr}
	s.c = New(limit, tr.upload, tr.free)
	return s
}

func (s *parCacheSUT) hold(idx int) bool {
	s.bagMu.Lock()
	s.inFlightHolds[idx]++
	s.bagMu.Unlock()

	spec := parKeys[idx]
	load := func(ctx context.Context, _ string) (image.Image, error) {
		s.loaderWG.Add(1)
		defer s.loaderWG.Done()
		return image.NewRGBA(image.Rect(0, 0, spec.side, spec.side)), nil
	}
	// Run Waiter.Post synchronously so the entry becomes Ready once loaded.
	// Note: uploadEntry runs safely outside c.mu when posted from run().
	done := make(chan struct{}, 1)
	w := Waiter{
		Post: func(fn func()) {
			fn()
			select {
			case done <- struct{}{}:
			default:
			}
		},
		Notify: func() {},
	}
	e := s.c.acquire(spec.key, load, w)
	// Wait until the entry reaches Ready (if we started the load or joined
	// while another worker's load is still running).
	for {
		s.c.mu.Lock()
		st := e.status
		dec := e.decoded != nil
		s.c.mu.Unlock()
		if st != Pending {
			break
		}
		if dec {
			s.c.uploadEntry(e, w)
			continue
		}
		select {
		case <-done:
		case <-time.After(time.Millisecond):
			runtime.Gosched()
		}
	}
	s.bagMu.Lock()
	s.held[idx] = append(s.held[idx], e)
	s.inFlightHolds[idx]--
	s.bagMu.Unlock()
	return true
}

func (s *parCacheSUT) drop(idx int) dropResult {
	s.bagMu.Lock()
	list := s.held[idx]
	if len(list) == 0 {
		inFlight := s.inFlightHolds[idx] > 0 || s.inFlightDrops[idx] > 0
		s.bagMu.Unlock()
		if inFlight {
			return dropHoldInFlight
		}
		return dropEmpty
	}
	e := list[len(list)-1]
	s.held[idx] = list[:len(list)-1]
	s.inFlightDrops[idx]++
	s.bagMu.Unlock()
	s.c.release(e)
	s.bagMu.Lock()
	s.inFlightDrops[idx]--
	s.bagMu.Unlock()
	return dropOK
}

type parSnap struct {
	has  bool
	len  int
	idle int64
}

func (s *parCacheSUT) snapshot(idx int) parSnap {
	k := parKeys[idx].key
	s.c.mu.Lock()
	_, ok := s.c.entries[k]
	n := len(s.c.entries)
	idle := s.c.idleSum
	s.c.mu.Unlock()
	return parSnap{has: ok, len: n, idle: idle}
}

func (s *parCacheSUT) closeAndVerify() error {
	s.bagMu.Lock()
	var remaining []*Entry[*trackedTex]
	for i := range s.held {
		remaining = append(remaining, s.held[i]...)
		s.held[i] = nil
	}
	s.bagMu.Unlock()
	for _, e := range remaining {
		s.c.release(e)
	}
	s.loaderWG.Wait()
	if err := checkCacheStructuralInvariants(s.c); err != nil {
		return err
	}
	s.c.SetLimit(0)
	if err := checkCacheStructuralInvariants(s.c); err != nil {
		return err
	}
	s.c.mu.Lock()
	n, idle, sn := len(s.c.entries), s.c.idleSum, s.c.store.Len()
	s.c.mu.Unlock()
	if n != 0 || idle != 0 || sn != 0 {
		return homun.WithFailureID("imgcache:not_empty_after_purge",
			fmt.Errorf("after purge: len=%d idle=%d storeLen=%d", n, idle, sn))
	}
	return s.tr.verifyAllFreed()
}

func TestImgCacheParallelLinearizableHomun(t *testing.T) {
	keyGen := gen.IntRange(0, len(parKeys)-1)
	limitGen := gen.OneOf(int64(-16), 0, 16, 52, 64, 100, 256)

	stateful.RunParallel(t, stateful.ParallelConfig[*parCacheSUT, parModel]{
		Config: stateful.Config[*parCacheSUT, parModel]{
			Init: func(t *homun.T) (*parCacheSUT, parModel) {
				lim := t.Draw("initLimit", limitGen)
				return newParCacheSUT(lim), newParModel(lim)
			},
			CloseSUTErr: func(s *parCacheSUT) error {
				return s.closeAndVerify()
			},
			Actions: []stateful.ActionSpec[*parCacheSUT, parModel]{
				stateful.StaticRule("Hold", 6, keyGen,
					func(s *parCacheSUT, idx int) bool { return s.hold(idx) },
					func(m *parModel, idx int, got bool) error {
						if !got {
							return homun.WithFailureID("imgcache:hold_failed", errors.New("hold returned false"))
						}
						m.hold(idx)
						return nil
					},
				),
				stateful.Rule("Drop", 5,
					func(m parModel) homun.Gen[int] {
						var held []int
						for i, h := range m.holds {
							if h > 0 {
								held = append(held, i)
							}
						}
						if len(held) == 0 {
							return keyGen
						}
						return gen.OneOf(held...)
					},
					func(s *parCacheSUT, idx int) dropResult { return s.drop(idx) },
					func(m *parModel, idx int, got dropResult) error {
						// Total under RunParallel: another worker may have dropped the last hold
						// or be on its way with one: from the cache to s.held, or back.
						if got == dropHoldInFlight {
							return nil
						}
						if m.holds[idx] == 0 {
							if got == dropOK {
								return homun.WithFailureID("imgcache:extra_drop", fmt.Errorf("dropped unheld key %d", idx))
							}
							return nil
						}
						if got != dropOK {
							return homun.WithFailureID("imgcache:missing_drop", fmt.Errorf("failed to drop held key %d", idx))
						}
						m.unpin(idx)
						return nil
					},
					stateful.RuleOpts[parModel, int]{
						Pre: func(m parModel, idx int) bool { return m.holds[idx] > 0 },
					},
				),
				stateful.VoidRule("SetLimit", 3, limitGen,
					func(s *parCacheSUT, lim int64) {
						s.c.SetLimit(lim)
					},
					func(m *parModel, lim int64) error {
						m.limit = max(lim, 0)
						m.evict()
						return nil
					},
				),
				stateful.StaticRule("Snapshot", 2, keyGen,
					func(s *parCacheSUT, idx int) parSnap { return s.snapshot(idx) },
					func(m *parModel, idx int, got parSnap) error {
						if got.has != m.present[idx] {
							return homun.WithFailureID("imgcache:has_mismatch",
								fmt.Errorf("Has(%d)=%v want=%v", idx, got.has, m.present[idx]))
						}
						if got.len != m.entryCount() {
							return homun.WithFailureID("imgcache:len_mismatch",
								fmt.Errorf("Len()=%d want=%d", got.len, m.entryCount()))
						}
						if got.idle != m.idleSum {
							return homun.WithFailureID("imgcache:idle_sum_mismatch",
								fmt.Errorf("idleSum=%d want=%d", got.idle, m.idleSum))
						}
						return nil
					},
				),
			},
			AfterStep: func(t *homun.T, _ *parCacheSUT, m parModel) {
				t.Sometimes("idle_nonempty", m.idleSum > 0)
				t.Sometimes("limit_zero", m.limit == 0)
			},
		},
		Workers:          3,
		MaxPrefixSteps:   6,
		MaxParallelSteps: 4,
		ParallelRetries:  2,
		AttemptTimeout:   2 * time.Second,
		CloneModel:       cloneParModel,
		EqualModel:       equalParModel,
		HashModel:        hashParModel,
		FinalSnapshot: func(s *parCacheSUT) func(parModel) error {
			s.c.mu.Lock()
			idle := s.c.idleSum
			n := len(s.c.entries)
			s.c.mu.Unlock()
			return func(finalM parModel) error {
				m := cloneParModel(finalM)
				if idle != m.idleSum || n != m.entryCount() {
					return homun.WithFailureID("imgcache:final_snapshot_mismatch",
						fmt.Errorf("final idle=%d (want %d) len=%d (want %d)", idle, m.idleSum, n, m.entryCount()))
				}
				return nil
			}
		},
	}, homun.WithChecks(140), homun.WithPropID("imgcache_parallel_linearizable"))
}

// --- Controlled Scheduling Suite (sched.Run + PCTDepth: 2 + Goodlock) ---

type schedOpKind uint8

const (
	opAcquire schedOpKind = iota
	opRelease
	opAcquireReady
	opGet
	opSource
	opSetLimit
	opPurge
	opPumpUI
)

type schedOp struct {
	kind       schedOpKind
	handleIdx  int
	keyIdx     int
	uiIdx      int
	loadMode   uint8 // 0=fast, 1=slow-cancel, 2=fail, 3=empty, 4=late-success-after-cancel
	limit      int64
	pickAccept bool
	useWaiter  bool
	noNotify   bool
}

type schedUI struct {
	mu   sync.Mutex
	jobs []func()
}

func (u *schedUI) post(fn func()) {
	u.mu.Lock()
	u.jobs = append(u.jobs, fn)
	u.mu.Unlock()
}

func (u *schedUI) pumpOne() bool {
	u.mu.Lock()
	if len(u.jobs) == 0 {
		u.mu.Unlock()
		return false
	}
	fn := u.jobs[0]
	u.jobs = u.jobs[1:]
	u.mu.Unlock()
	fn()
	return true
}

func (u *schedUI) pumpAll() {
	for u.pumpOne() {
	}
}

func drawSchedOps(t *homun.T, prefix string, nHandles, nKeys, nUIs int, count int) []schedOp {
	ops := make([]schedOp, count)
	for i := range count {
		kind := schedOpKind(t.Draw(fmt.Sprintf("%s.k%d", prefix, i), gen.IntRange(0, int(opPumpUI))))
		ops[i] = schedOp{
			kind:       kind,
			handleIdx:  t.Draw(fmt.Sprintf("%s.h%d", prefix, i), gen.IntRange(0, nHandles-1)),
			keyIdx:     t.Draw(fmt.Sprintf("%s.key%d", prefix, i), gen.IntRange(0, nKeys-1)),
			uiIdx:      t.Draw(fmt.Sprintf("%s.ui%d", prefix, i), gen.IntRange(0, nUIs-1)),
			loadMode:   uint8(t.Draw(fmt.Sprintf("%s.lm%d", prefix, i), gen.OneOf(0, 0, 0, 1, 2, 3, 4))),
			limit:      t.Draw(fmt.Sprintf("%s.lim%d", prefix, i), gen.OneOf(int64(-1), 0, 16, 64, 256)),
			pickAccept: t.Draw(fmt.Sprintf("%s.pa%d", prefix, i), gen.Bool()),
			useWaiter:  t.Draw(fmt.Sprintf("%s.uw%d", prefix, i), gen.BoolP(0.8)),
			noNotify:   t.Draw(fmt.Sprintf("%s.nn%d", prefix, i), gen.BoolP(0.2)),
		}
	}
	return ops
}

func TestImgCacheSchedConcurrencyHomun(t *testing.T) {
	keys := []Key{
		{Src: "a"},
		{Src: "b"},
		{Src: "c"},
		{Src: "a", W: 2, H: 2},
	}

	homun.Check(t, func(t *homun.T) {
		nWorkers := t.Draw("workers", gen.IntRange(2, 4))
		nHandles := t.Draw("handles", gen.IntRange(2, 4))
		nUIs := 2
		initLim := t.Draw("initLimit", gen.OneOf(int64(0), 16, 64, 128))
		opsPerWorker := t.Draw("opsPerWorker", gen.IntRange(4, 7))
		workerOps := make([][]schedOp, nWorkers)
		for w := range nWorkers {
			workerOps[w] = drawSchedOps(t, fmt.Sprintf("w%d", w), nHandles, len(keys), nUIs, opsPerWorker)
		}

		sawCancel := false
		sawFail := false
		sawAcquireReadyHit := false
		sawEvict := false
		sawUpload := false

		var runErr error
		sched.Run(t, sched.Config{
			PCTDepth:        2,
			DetectLockOrder: true,
			FailOnLockOrder: true,
			MaxSteps:        20_000,
		}, func(ctx context.Context) {
			tr := &texTracker{}
			c := New(initLim, tr.upload, tr.free)
			handles := make([]*Handle[*trackedTex], nHandles)
			for i := range handles {
				handles[i] = &Handle[*trackedTex]{}
			}
			uis := make([]*schedUI, nUIs)
			for i := range uis {
				uis[i] = &schedUI{}
			}
			var errMu sync.Mutex
			recordErr := func(err error) {
				if err == nil {
					return
				}
				errMu.Lock()
				if runErr == nil {
					runErr = err
				}
				errMu.Unlock()
			}

			var loaderWG sync.WaitGroup
			cancelCh := make(chan struct{})

			// Warm keys[0] when initLim >= 16 so AcquireReady reliably races
			// against live/idle entries and concurrent eviction.
			if initLim >= 16 {
				var warm Handle[*trackedTex]
				warmDone := make(chan struct{}, 1)
				warm.Acquire(c, keys[0], func(context.Context, string) (image.Image, error) {
					loaderWG.Add(1)
					defer loaderWG.Done()
					return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
				}, Waiter{
					Post: func(fn func()) {
						fn()
						select {
						case warmDone <- struct{}{}:
						default:
						}
					},
					Notify: func() {},
				})
				<-warmDone
				loaderWG.Wait()
				warm.Release()
			}

			makeLoader := func(mode uint8) Loader {
				return func(lctx context.Context, _ string) (image.Image, error) {
					loaderWG.Add(1)
					defer loaderWG.Done()
					switch mode {
					case 0: // fast
						return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
					case 1: // slow, cancels on ctx.Done or teardown cancelCh
						select {
						case <-lctx.Done():
							errMu.Lock()
							sawCancel = true
							errMu.Unlock()
							return nil, lctx.Err()
						case <-cancelCh:
							return nil, errors.New("teardown")
						}
					case 2: // fails immediately
						errMu.Lock()
						sawFail = true
						errMu.Unlock()
						return nil, errors.New("decode failed")
					case 3: // empty image
						errMu.Lock()
						sawFail = true
						errMu.Unlock()
						return image.NewRGBA(image.Rectangle{}), nil
					default: // yields then returns image even if canceled (tests ctx.Err race in run)
						runtime.Gosched()
						return image.NewRGBA(image.Rect(0, 0, 4, 4)), nil
					}
				}
			}

			var workerWG sched.WaitGroup
			var pumpWG sched.WaitGroup
			pumpDone := make(chan struct{})
			pumpWG.Go(func() {
				for {
					did := false
					for _, u := range uis {
						if u.pumpOne() {
							did = true
						}
					}
					select {
					case <-pumpDone:
						return
					default:
					}
					if !did {
						sched.Yield()
					}
				}
			})

			for w := range nWorkers {
				ops := workerOps[w]
				workerWG.Go(func() {
					for _, op := range ops {
						sched.Point()
						h := handles[op.handleIdx]
						k := keys[op.keyIdx]
						switch op.kind {
						case opAcquire:
							var wt Waiter
							if op.useWaiter {
								u := uis[op.uiIdx]
								wt.Post = u.post
								if !op.noNotify {
									wt.Notify = func() {}
								}
							}
							st, tx, _ := h.Acquire(c, k, makeLoader(op.loadMode), wt)
							if st == Ready && tx == nil {
								recordErr(homun.WithFailureID("imgcache:acquire_ready_nil_tex",
									fmt.Errorf("Handle.Acquire(%v) returned Ready with nil texture", k)))
							}
						case opRelease:
							h.Release()
						case opAcquireReady:
							if rk, ok := h.AcquireReady(c, k.Src, func(Key) bool { return op.pickAccept }); ok {
								errMu.Lock()
								sawAcquireReadyHit = true
								errMu.Unlock()
								if rk.Src != k.Src {
									recordErr(homun.WithFailureID("imgcache:acquire_ready_wrong_src",
										fmt.Errorf("AcquireReady(%q) returned key %v", k.Src, rk)))
								}
							}
						case opGet:
							st, tx, _, ok := h.Get(c, k)
							if ok && st == Ready && tx == nil {
								recordErr(homun.WithFailureID("imgcache:get_ready_nil_tex",
									fmt.Errorf("Handle.Get(%v) returned ok=true Ready nil tex", k)))
							}
						case opSource:
							_ = h.Source()
						case opSetLimit:
							c.SetLimit(op.limit)
						case opPurge:
							c.SetLimit(0)
						case opPumpUI:
							uis[op.uiIdx].pumpOne()
						}
						if err := checkCacheStructuralInvariants(c); err != nil {
							recordErr(err)
							return
						}
					}
				})
			}

			workerWG.Wait()
			close(pumpDone)
			pumpWG.Wait()

			// Quiescence teardown: release all handles, drain all UI jobs,
			// unblock any slow loaders, purge cache, and verify zero leaks / double-frees.
			close(cancelCh)
			for _, h := range handles {
				h.Release()
			}
			for _, u := range uis {
				u.pumpAll()
			}
			loaderWG.Wait()
			for _, u := range uis {
				u.pumpAll()
			}
			recordErr(checkCacheStructuralInvariants(c))
			c.SetLimit(0)
			recordErr(checkCacheStructuralInvariants(c))
			tr.mu.Lock()
			if tr.uploaded > 0 {
				sawUpload = true
			}
			if tr.freedCount > 0 {
				sawEvict = true
			}
			tr.mu.Unlock()
			c.mu.Lock()
			n, idle := len(c.entries), c.idleSum
			c.mu.Unlock()
			if n != 0 || idle != 0 {
				recordErr(homun.WithFailureID("imgcache:not_empty_after_purge",
					fmt.Errorf("after purge: len=%d idle=%d", n, idle)))
			}
			recordErr(tr.verifyAllFreed())
		})

		if runErr != nil {
			t.Fatal(runErr)
		}
		t.Sometimes("saw_upload", sawUpload)
		t.Sometimes("saw_evict", sawEvict)
		t.Sometimes("saw_cancel", sawCancel)
		t.Sometimes("saw_fail", sawFail)
		t.Sometimes("saw_acquire_ready_hit", sawAcquireReadyHit)
	}, homun.WithChecks(45), homun.WithWorkers(1), homun.WithPropID("imgcache_sched_concurrency"))
}

// sharedHandleRaceProp focuses specifically on goroutines racing
// Handle.Acquire / Handle.Release / Handle.Get / SetLimit(0) on the SAME Handle
// to catch status/texture anomalies (e.g. Acquire returning Ready+nil).
func sharedHandleRaceProp(t *homun.T) {
	k := Key{Src: "shared"}
	secondKey := Key{Src: "other"}
	order := t.Draw("order", gen.IntRange(0, 3))
	var runErr error

	sched.Run(t, sched.Config{
		PCTDepth:        2,
		DetectLockOrder: true,
		FailOnLockOrder: true,
		MaxSteps:        10_000,
	}, func(ctx context.Context) {
		tr := &texTracker{}
		c := New(0, tr.upload, tr.free)
		var h Handle[*trackedTex]
		var u schedUI
		var loaderWG sync.WaitGroup
		fastLoad := func(context.Context, string) (image.Image, error) {
			loaderWG.Add(1)
			defer loaderWG.Done()
			return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
		}
		// Pre-populate entry so Acquire takes the Ready cached path or Pending path.
		if order%2 == 0 {
			c.SetLimit(64)
			var warm Handle[*trackedTex]
			notified := make(chan struct{}, 1)
			warm.Acquire(c, k, fastLoad, Waiter{
				Post: func(fn func()) {
					fn()
					select {
					case notified <- struct{}{}:
					default:
					}
				},
				Notify: func() {},
			})
			<-notified
			loaderWG.Wait()
			warm.Release()
		}
		// Pre-hold secondKey with limit=0 on h when order>=2 so h.hold releases
		// and frees old outside locks right before Acquire re-locks c.mu.
		if order >= 2 {
			notified := make(chan struct{}, 1)
			h.Acquire(c, secondKey, fastLoad, Waiter{
				Post: func(fn func()) {
					fn()
					select {
					case notified <- struct{}{}:
					default:
					}
				},
				Notify: func() {},
			})
			<-notified
			loaderWG.Wait()
			c.SetLimit(0)
		}

		var errMu sync.Mutex
		setErr := func(err error) {
			if err == nil {
				return
			}
			errMu.Lock()
			if runErr == nil {
				runErr = err
			}
			errMu.Unlock()
		}

		var wg sched.WaitGroup
		wg.Go(func() {
			sched.Point()
			st, tx, _ := h.Acquire(c, k, fastLoad, Waiter{Post: u.post, Notify: func() {}})
			if st == Ready && tx == nil {
				setErr(homun.WithFailureID("imgcache:acquire_ready_nil_tex",
					fmt.Errorf("Handle.Acquire(%v) returned Ready with nil texture", k)))
			}
		})
		wg.Go(func() {
			sched.Point()
			h.Release()
			c.SetLimit(0)
		})
		wg.Go(func() {
			sched.Point()
			u.pumpAll()
			st, tx, _, ok := h.Get(c, k)
			if ok && st == Ready && tx == nil {
				setErr(homun.WithFailureID("imgcache:get_ready_nil_tex",
					fmt.Errorf("Handle.Get(%v) returned ok=true Ready nil tex", k)))
			}
		})
		wg.Wait()
		h.Release()
		u.pumpAll()
		loaderWG.Wait()
		u.pumpAll()
		c.SetLimit(0)
		setErr(checkCacheStructuralInvariants(c))
		setErr(tr.verifyAllFreed())
	})

	if runErr != nil {
		t.Fatal(runErr)
	}
	t.CoverOneOf("order", 10, order, 0, 1, 2, 3)
}

func TestImgCacheSchedSharedHandleRaceHomun(t *testing.T) {
	homun.Check(t, sharedHandleRaceProp,
		homun.WithChecks(60), homun.WithWorkers(1), homun.WithPropID("imgcache_sched_shared_handle"))
}

// TestImgCacheSchedSharedHandleRaceRegressionHomun replays the shrunk PCT
// schedule that previously caused Handle.Acquire to return (Ready, nil, nil)
// when another goroutine released and evicted the entry between h.hold and
// Acquire's trailing lock acquisition.
func TestImgCacheSchedSharedHandleRaceRegressionHomun(t *testing.T) {
	homun.Replay(t, "v1:00b63245:21:19fdadd7b42db28a:010000000000000000000001000100000001030000",
		sharedHandleRaceProp, homun.WithPropID("imgcache_sched_shared_handle"))
}

// TestImgCacheSchedUploadVsEvictAndPanicHomun stresses UI-thread upload racing
// with concurrent waiters, Release, SetLimit(0)/Purge, and upload panics.
func TestImgCacheSchedUploadVsEvictAndPanicHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		releaseMidUpload := t.Draw("releaseMidUpload", gen.Bool())
		joinMidUpload := t.Draw("joinMidUpload", gen.Bool())
		purgeMidUpload := t.Draw("purgeMidUpload", gen.Bool())
		panicOnUpload := t.Draw("panicOnUpload", gen.BoolP(0.25))
		secondRelease := t.Draw("secondRelease", gen.Bool())
		var runErr error

		sched.Run(t, sched.Config{
			PCTDepth:        2,
			DetectLockOrder: true,
			FailOnLockOrder: true,
			MaxSteps:        10_000,
		}, func(ctx context.Context) {
			tr := &texTracker{}
			var panicked atomic.Bool
			var uploadedCount atomic.Int32
			c := New(16, func(img image.Image) (*trackedTex, int64) {
				if panicOnUpload && uploadedCount.Add(1) == 1 {
					panicked.Store(true)
					panic("synthetic upload panic")
				}
				return tr.upload(img)
			}, tr.free)

			var h1, h2 Handle[*trackedTex]
			var u1, u2 schedUI
			var n1, n2 atomic.Int32
			var postCount1 atomic.Int32
			post1 := func(fn func()) {
				u1.post(fn)
				postCount1.Add(1)
			}
			loadDone := make(chan struct{})
			var loadOnce sync.Once
			k := Key{Src: "upload-race"}
			load := func(lctx context.Context, _ string) (image.Image, error) {
				defer loadOnce.Do(func() { close(loadDone) })
				return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
			}
			h1.Acquire(c, k, load, Waiter{Post: post1, Notify: func() { n1.Add(1) }})
			var errMu sync.Mutex
			setErr := func(err error) {
				if err == nil {
					return
				}
				errMu.Lock()
				if runErr == nil {
					runErr = err
				}
				errMu.Unlock()
			}

			if joinMidUpload {
				func() {
					defer func() {
						if r := recover(); r != nil && !panicOnUpload {
							setErr(homun.WithFailureID("imgcache:unexpected_panic", fmt.Errorf("unexpected panic on h2.Acquire: %v", r)))
						}
					}()
					h2.Acquire(c, k, load, Waiter{Post: u2.post, Notify: func() { n2.Add(1) }})
				}()
			}

			var wg sched.WaitGroup
			wg.Go(func() {
				sched.Point()
				defer func() {
					if r := recover(); r != nil && !panicOnUpload {
						setErr(homun.WithFailureID("imgcache:unexpected_panic", fmt.Errorf("unexpected panic: %v", r)))
					}
				}()
				u1.pumpAll()
			})
			if joinMidUpload {
				wg.Go(func() {
					sched.Point()
					defer func() {
						if r := recover(); r != nil && !panicOnUpload {
							setErr(homun.WithFailureID("imgcache:unexpected_panic", fmt.Errorf("unexpected panic: %v", r)))
						}
					}()
					u2.pumpAll()
				})
			}
			if releaseMidUpload {
				wg.Go(func() {
					sched.Point()
					h1.Release()
				})
			}
			if secondRelease && joinMidUpload {
				wg.Go(func() {
					sched.Point()
					h2.Release()
				})
			}
			if purgeMidUpload {
				wg.Go(func() {
					sched.Point()
					c.SetLimit(0)
				})
			}
			wg.Wait()
			// Wait for the load goroutine to finish (or bail once entry is dead).
			for {
				c.mu.Lock()
				e := c.entries[k]
				dead := e == nil || e.dead
				c.mu.Unlock()
				if dead {
					break
				}
				select {
				case <-loadDone:
					goto drained
				default:
					sched.Yield()
				}
			}
		drained:
			<-loadDone
			if !releaseMidUpload && !panicOnUpload {
				for range 64 {
					if postCount1.Load() > 0 {
						break
					}
					sched.Yield()
				}
			}
			// Final drain catching any panics if u1/u2 still held the upload job.
			for progress := true; progress; {
				progress = false
				for _, u := range []*schedUI{&u1, &u2} {
					func() {
						defer func() {
							if r := recover(); r != nil && !panicOnUpload {
								setErr(homun.WithFailureID("imgcache:unexpected_panic", fmt.Errorf("unexpected panic: %v", r)))
							}
						}()
						if u.pumpOne() {
							progress = true
						}
					}()
				}
			}
			// A holder that never released before upload completed (and without upload panic)
			// must be notified exactly once before release.
			if !releaseMidUpload && !panicOnUpload {
				if got := n1.Load(); got != 1 {
					setErr(homun.WithFailureID("imgcache:waiter_notify_count",
						fmt.Errorf("h1 notifications=%d, want 1", got)))
				}
			}
			h1.Release()
			h2.Release()
			setErr(checkCacheStructuralInvariants(c))
			c.SetLimit(0)
			setErr(checkCacheStructuralInvariants(c))
			c.mu.Lock()
			n, idle := len(c.entries), c.idleSum
			c.mu.Unlock()
			if n != 0 || idle != 0 {
				setErr(homun.WithFailureID("imgcache:not_empty_after_purge",
					fmt.Errorf("after purge: len=%d idle=%d", n, idle)))
			}
			setErr(tr.verifyAllFreed())
		})

		if runErr != nil {
			t.Fatal(runErr)
		}
		t.CoverBool("release_mid_upload", 20, 20, releaseMidUpload)
		t.CoverBool("join_mid_upload", 20, 20, joinMidUpload)
		t.CoverBool("purge_mid_upload", 20, 20, purgeMidUpload)
		t.CoverBool("panic_on_upload", 5, 40, panicOnUpload)
	}, homun.WithChecks(60), homun.WithWorkers(1), homun.WithPropID("imgcache_sched_upload_race"))
}

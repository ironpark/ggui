package ggui_test

import (
	"cmp"
	"errors"
	"fmt"
	xmaps "maps"
	"math"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

// A stateful property over EachKeyed and VirtualList rows that are Views
// of a stateful Custom node, in a Scroll, under every way a list lays its
// rows out: rows are inserted, deleted, shuffled, swapped and edited, the
// window scrolls and time passes as rows leave. After every step the rows
// painted, the Custom mount registry, each row's Mount.Keep state and the
// View cache are checked against a reference model of the list.

const (
	ecW, ecH     = 300, 200 // the window
	ecExtent     = 20       // ItemExtent, EstimatedExtent
	ecLeave      = 60 * time.Millisecond
	ecMinH       = 12
	ecMaxH       = 40
	ecMaxItems   = 32
	ecGoneMemory = 8
	ecEps        = 0.01
)

var ecModes = []string{"every", "transition", "fixed", "estimated", "sticky"}

// ecRow is one item: Ver changes rebuild its View, H is its node's height
// (but under ItemExtent), Header makes it a section header in sticky mode.
type ecRow struct {
	Key    string
	Ver    int
	H      int
	Header bool
}

func ecRowKey(r ecRow) string { return r.Key }

// ecKeep is the Mount.Keep state of a row's node: the key and the row
// instance (one run of the row's build) it started for.
type ecKeep struct {
	key  string
	inst int
}

type ecPaint struct {
	rect ggui.Rect
	n    int
}

// ecSUT is the list under test and the record of what its nodes did.
type ecSUT struct {
	mode    string
	p       *ggui.Probe
	items   *ggui.StateValue[[]ecRow]
	now     time.Time
	restore func()

	insts      int            // row instances built
	instKey    map[int]string // the key of each row instance
	inits      map[int]int    // Keep inits per row instance
	aliveInst  map[int]int    // live nodes per row instance
	liveInst   map[string]int // the row instance whose node is live, per key
	alive      int            // live nodes
	layouts    map[string]int // node layouts per key, this step
	painted    map[string]ecPaint
	violations []string
	pinnedSeen bool            // sticky: a header was drawn pinned in the last frame
	scrolled   bool            // the list was painted scrolled off its start
	cleanedKey map[string]bool // keys whose node was cleaned up this step
}

func newECSUT(mode string, retain int, start []ecRow) *ecSUT {
	s := &ecSUT{
		mode: mode, now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		instKey: map[int]string{}, inits: map[int]int{}, aliveInst: map[int]int{},
		liveInst: map[string]int{}, layouts: map[string]int{}, painted: map[string]ecPaint{},
		cleanedKey: map[string]bool{},
	}
	s.restore = ggui.SetClock(func() time.Time { return s.now })
	s.items = ggui.State(slices.Clone(start))
	var list ggui.Widget
	switch mode {
	case "every":
		list = widget.EachKeyed(s.items, ecRowKey, s.row)
	case "transition":
		list = widget.EachKeyed(s.items, ecRowKey, s.row).Transition(func(w ggui.Widget) *widget.TransitionWidget {
			return widget.Transition(w).Fade().Easing(ggui.EaseLinear).Duration(ecLeave)
		})
	case "sticky":
		list = widget.EachKeyed(s.items, ecRowKey, s.row).StickyHeaders(func(r ecRow) bool { return r.Header })
	case "fixed":
		list = widget.VirtualList(s.items, ecRowKey, s.row).ItemExtent(ecExtent).Retain(retain)
	case "estimated":
		list = widget.VirtualList(s.items, ecRowKey, s.row).EstimatedExtent(ecExtent).Retain(retain)
	default:
		panic("unknown mode " + mode)
	}
	s.p = ggui.NewProbe(widget.Scroll(list), ggui.Sz(ecW, ecH))
	s.frames()
	return s
}

func (s *ecSUT) close() {
	s.p.Close()
	s.restore()
}

// row is the row of #47: a View of the item whose content is the node.
func (s *ecSUT) row(_ ggui.Build, key string, item ggui.Source[ecRow]) ggui.Widget {
	s.insts++
	inst := s.insts
	s.instKey[inst] = key
	return ggui.View(item, func(r ecRow) ggui.Widget { return s.node(r, inst) })
}

func (s *ecSUT) violate(format string, args ...any) {
	s.violations = append(s.violations, fmt.Sprintf(format, args...))
}

func (s *ecSUT) node(r ecRow, inst int) ggui.Widget {
	return ggui.Custom(func(m *ggui.Mount) *ecNode {
		if r.Key != s.instKey[inst] {
			s.violate("row instance %d of %q built a node for %q", inst, s.instKey[inst], r.Key)
		}
		if old, ok := s.liveInst[r.Key]; ok && old != inst && s.aliveInst[old] > 0 {
			s.violate("key %q mounted a node of instance %d while instance %d still has %d live", r.Key, inst, old, s.aliveInst[old])
		}
		s.alive++
		s.aliveInst[inst]++
		s.liveInst[r.Key] = inst
		m.OnCleanup(func() {
			s.alive--
			s.aliveInst[inst]--
			s.cleanedKey[r.Key] = true
			if s.aliveInst[inst] < 0 {
				s.violate("instance %d of %q cleaned up more nodes than it mounted", inst, r.Key)
			}
			if s.aliveInst[inst] == 0 && s.liveInst[r.Key] == inst {
				delete(s.liveInst, r.Key)
			}
		})
		keep := m.Keep(func() ecKeep {
			s.inits[inst]++
			if s.inits[inst] > 1 {
				s.violate("row %q (instance %d) lost its Keep state: started %d times", r.Key, inst, s.inits[inst])
			}
			return ecKeep{key: r.Key, inst: inst}
		})
		if *keep != (ecKeep{key: r.Key, inst: inst}) {
			s.violate("row %q (instance %d) mounted with the Keep state of %+v", r.Key, inst, *keep)
		}
		return &ecNode{s: s, key: r.Key, inst: inst, h: float64(r.H), keep: keep, child: m.Slot(widget.Text(r.Key))}
	})
}

type ecNode struct {
	s     *ecSUT
	key   string
	inst  int
	h     float64
	keep  *ecKeep
	child ggui.ChildSlot
}

func (n *ecNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	n.s.layouts[n.key]++
	lc.Measure(n.child, ggui.Loose(c.Max()))
	lc.Place(n.child, ggui.Point{})
	return c.Constrain(ggui.Sz(100, n.h))
}

func (n *ecNode) Paint(pc *ggui.Paint) {
	s := n.s
	if *n.keep != (ecKeep{key: n.key, inst: n.inst}) {
		s.violate("row %q (instance %d) painted with the Keep state of %+v", n.key, n.inst, *n.keep)
	}
	if s.aliveInst[n.inst] == 0 {
		s.violate("row %q (instance %d) painted after its node was cleaned up", n.key, n.inst)
	}
	p := s.painted[n.key]
	p.rect, p.n = pc.Rect(), p.n+1
	s.painted[n.key] = p
	pc.Child(n.child)
}

// frames runs the frames a step settles in, the paint record keeping the
// last one's.
func (s *ecSUT) frames() {
	for range 2 {
		clear(s.painted)
		s.p.Frame()
	}
}

// ecObs is what one step's call saw.
type ecObs struct {
	list       []ecRow
	layouts    map[string]int
	instBefore map[string]int
	instAfter  map[string]int
	cleaned    map[string]bool
}

// step runs one change of the list or the window, then the frames after it.
func (s *ecSUT) step(change func()) *ecObs {
	clear(s.layouts)
	clear(s.cleanedKey)
	before := xmaps.Clone(s.liveInst)
	change()
	s.frames()
	return &ecObs{
		list: slices.Clone(s.p.Read(s.items)), layouts: xmaps.Clone(s.layouts),
		instBefore: before, instAfter: xmaps.Clone(s.liveInst), cleaned: xmaps.Clone(s.cleanedKey),
	}
}

func (o *ecObs) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "list=%v laidOut=%v", ecKeys(o.list), o.layouts)
	for k, inst := range o.instAfter {
		if was, ok := o.instBefore[k]; ok && was != inst {
			fmt.Fprintf(&b, " rebuilt[%s %d->%d]", k, was, inst)
		}
	}
	if len(o.cleaned) > 0 {
		fmt.Fprintf(&b, " cleaned=%v", slices.Sorted(xmaps.Keys(o.cleaned)))
	}
	return b.String()
}

func (s *ecSUT) edit(fn func([]ecRow) []ecRow) *ecObs {
	return s.step(func() { s.p.Set(s.items, fn(slices.Clone(s.p.Read(s.items)))) })
}

// ecLeaving is a row on its way out under Transition, and since when.
type ecLeaving struct {
	row   ecRow
	since time.Duration
}

// ecModel is the reference list.
type ecModel struct {
	mode    string
	retain  int
	items   []ecRow
	next    int
	elapsed time.Duration
	leaving map[string]ecLeaving // transition: rows playing their leave
	gone    []ecRow              // rows deleted, which Insert may bring back

	// What the last step showed, for Cover and Target.
	cacheHitOnShift bool
	reinsertedLive  bool
	evicted         int
	heightChanged   bool
	evictedEver     int
}

func (m ecModel) virtual() bool { return m.mode == "fixed" || m.mode == "estimated" }

// h is the height row r is laid out at.
func (m ecModel) h(r ecRow) float64 {
	if m.mode == "fixed" {
		return ecExtent
	}
	return float64(r.H)
}

func (m *ecModel) clone() ecModel {
	c := *m
	c.items = slices.Clone(m.items)
	c.leaving = xmaps.Clone(m.leaving)
	c.gone = slices.Clone(m.gone)
	return c
}

// expire drops the rows whose leave has played out by now.
func (m *ecModel) expire() {
	for k, l := range m.leaving {
		if m.elapsed-l.since >= ecLeave {
			delete(m.leaving, k)
		}
	}
}

// mounted is every key whose node the model says is live: in a list that
// lays every row out, its items and the rows leaving.
func (m ecModel) mounted() map[string]bool {
	out := make(map[string]bool, len(m.items)+len(m.leaving))
	for _, r := range m.items {
		out[r.Key] = true
	}
	for k := range m.leaving {
		out[k] = true
	}
	return out
}

func (m *ecModel) remember(r ecRow) {
	m.gone = slices.DeleteFunc(m.gone, func(g ecRow) bool { return g.Key == r.Key })
	m.gone = append(m.gone, r)
	if len(m.gone) > ecGoneMemory {
		m.gone = m.gone[len(m.gone)-ecGoneMemory:]
	}
}

// settle checks what a step's call saw against the model before (prev) and
// after it (m): the list itself, rows keeping their row instance, and on
// the every path the View cache holding for every row that only moved.
func (m *ecModel) settle(prev ecModel, o *ecObs) error {
	m.expire()
	if !slices.Equal(o.list, m.items) {
		return fmt.Errorf("list is %v, model %v", ecKeys(o.list), ecKeys(m.items))
	}
	m.cacheHitOnShift, m.evicted, m.heightChanged = false, 0, false
	if !m.virtual() {
		// Every row laid out: the live nodes are exactly the model's, and
		// a row live before and after is the same row instance.
		want := m.mounted()
		if got := slices.Sorted(xmaps.Keys(o.instAfter)); !slices.Equal(got, slices.Sorted(xmaps.Keys(want))) {
			return fmt.Errorf("live nodes for %v, want %v", got, slices.Sorted(xmaps.Keys(want)))
		}
		was := prev.mounted()
		for k := range want {
			if was[k] && o.instBefore[k] != o.instAfter[k] {
				return fmt.Errorf("row %q stayed mounted yet its row was built again (instance %d -> %d)", k, o.instBefore[k], o.instAfter[k])
			}
		}
	} else {
		in := make(map[string]bool, len(m.items))
		for _, r := range m.items {
			in[r.Key] = true
		}
		for k := range o.instAfter {
			if !in[k] {
				return fmt.Errorf("virtual list keeps a node for %q, which is not an item", k)
			}
		}
		for k, inst := range o.instBefore {
			if in[k] && o.instAfter[k] != inst && o.cleaned[k] {
				m.evicted++
			}
		}
		m.evictedEver += m.evicted
	}
	if m.mode == "every" {
		// The View cache: a row whose item is unchanged lays nothing out,
		// wherever it moved to.
		old := make(map[string]int, len(prev.items))
		for i, r := range prev.items {
			old[r.Key] = i
		}
		for i, r := range m.items {
			j, ok := old[r.Key]
			if !ok || prev.items[j] != r {
				continue
			}
			if n := o.layouts[r.Key]; n != 0 {
				return fmt.Errorf("row %q only moved (%d -> %d) yet its node was laid out %d times; the View cache should hold", r.Key, j, i, n)
			}
			if i != j {
				m.cacheHitOnShift = true
			}
		}
	}
	return nil
}

func ecKeys(rows []ecRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Key
	}
	return out
}

// --- Rules ---

type ecInsert struct {
	At   int
	Rows []ecRow
}

func cloneECInsert(a ecInsert) ecInsert { a.Rows = slices.Clone(a.Rows); return a }

func ecInsertGen(m ecModel) homun.Gen[ecInsert] {
	return homun.Custom(func(s *homun.Source) ecInsert {
		a := ecInsert{At: s.Draw(gen.IntRange(0, len(m.items)))}
		n := s.Draw(gen.IntRange(1, 3))
		next := m.next
		gone := slices.Clone(m.gone)
		for range n {
			var r ecRow
			// Bring back a row deleted before, the latest first, while it
			// may still be leaving, or make a new one.
			if len(gone) > 0 && s.Draw(gen.IntRange(0, 2)) > 0 {
				i := len(gone) - 1 - s.Draw(gen.IntRange(0, len(gone)-1))
				r = gone[i]
				gone = slices.Delete(gone, i, i+1)
				if s.Draw(gen.Bool()) {
					r.Ver++
				}
			} else {
				next++
				r = ecRow{Key: fmt.Sprintf("k%d", next), H: s.Draw(gen.IntRange(ecMinH, ecMaxH)), Header: s.Draw(gen.Bool())}
			}
			a.Rows = append(a.Rows, r)
		}
		return a
	})
}

func ecFormatInsert(a ecInsert) string {
	return fmt.Sprintf("Insert(at=%d, %v)", a.At, a.Rows)
}

type ecSpan struct{ At, N int }

type ecPair struct{ I, J int }

type ecMutate struct {
	I, H   int
	Header bool
}

func ecRules(mode string) []stateful.ActionSpec[*ecSUT, ecModel] {
	// Weigh what each mode has to show: scrolling where rows are
	// virtualized, rows coming and going where they leave.
	scroll, clock := 3, 2
	switch mode {
	case "fixed", "estimated":
		scroll = 6
	case "transition":
		clock = 3
	case "every", "sticky":
		scroll = 4
	}
	return []stateful.ActionSpec[*ecSUT, ecModel]{
		stateful.Rule("Insert", 5, ecInsertGen,
			func(s *ecSUT, a ecInsert) *ecObs {
				return s.edit(func(l []ecRow) []ecRow { return slices.Insert(l, min(a.At, len(l)), a.Rows...) })
			},
			func(m *ecModel, a ecInsert, o *ecObs) error {
				prev := m.clone()
				m.reinsertedLive = false
				for _, r := range a.Rows {
					if _, ok := m.leaving[r.Key]; ok {
						m.reinsertedLive = true
						delete(m.leaving, r.Key)
					}
					same := func(g ecRow) bool { return g.Key == r.Key }
					if !slices.ContainsFunc(m.gone, same) {
						m.next++ // a new row, not one brought back
					}
					m.gone = slices.DeleteFunc(m.gone, same)
				}
				m.items = slices.Insert(m.items, a.At, a.Rows...)
				return m.settle(prev, o)
			},
			stateful.RuleOpts[ecModel, ecInsert]{
				Pre:       func(m ecModel, a ecInsert) bool { return len(m.items)+len(a.Rows) <= ecMaxItems },
				CloneArgs: cloneECInsert,
				Format:    ecFormatInsert,
			},
		),
		stateful.Rule("Delete", 4,
			func(m ecModel) homun.Gen[ecSpan] {
				return homun.Custom(func(s *homun.Source) ecSpan {
					at := s.Draw(gen.IntRange(0, max(len(m.items)-1, 0)))
					return ecSpan{At: at, N: s.Draw(gen.IntRange(1, max(min(3, len(m.items)-at), 1)))}
				})
			},
			func(s *ecSUT, a ecSpan) *ecObs {
				return s.edit(func(l []ecRow) []ecRow { return slices.Delete(l, a.At, a.At+a.N) })
			},
			func(m *ecModel, a ecSpan, o *ecObs) error {
				prev := m.clone()
				for _, r := range m.items[a.At : a.At+a.N] {
					m.remember(r)
					if m.mode == "transition" {
						m.leaving[r.Key] = ecLeaving{row: r, since: m.elapsed}
					}
				}
				m.items = slices.Delete(m.items, a.At, a.At+a.N)
				return m.settle(prev, o)
			},
			stateful.RuleOpts[ecModel, ecSpan]{
				Pre: func(m ecModel, a ecSpan) bool { return a.At+a.N <= len(m.items) && a.N > 0 },
			},
		),
		stateful.Rule("Shuffle", 2,
			func(m ecModel) homun.Gen[[]int] {
				idx := make([]int, len(m.items))
				for i := range idx {
					idx[i] = i
				}
				return gen.Permutation(idx)
			},
			func(s *ecSUT, perm []int) *ecObs {
				return s.edit(func(l []ecRow) []ecRow { return ecPermute(l, perm) })
			},
			func(m *ecModel, perm []int, o *ecObs) error {
				prev := m.clone()
				m.items = ecPermute(m.items, perm)
				return m.settle(prev, o)
			},
			stateful.RuleOpts[ecModel, []int]{
				Pre:       func(m ecModel, perm []int) bool { return len(m.items) >= 2 && len(perm) == len(m.items) },
				CloneArgs: slices.Clone[[]int],
			},
		),
		stateful.Rule("Swap", 3,
			func(m ecModel) homun.Gen[ecPair] {
				i := gen.IntRange(0, max(len(m.items)-1, 0))
				return homun.Custom(func(s *homun.Source) ecPair { return ecPair{s.Draw(i), s.Draw(i)} })
			},
			func(s *ecSUT, a ecPair) *ecObs {
				return s.edit(func(l []ecRow) []ecRow { l[a.I], l[a.J] = l[a.J], l[a.I]; return l })
			},
			func(m *ecModel, a ecPair, o *ecObs) error {
				prev := m.clone()
				m.items[a.I], m.items[a.J] = m.items[a.J], m.items[a.I]
				return m.settle(prev, o)
			},
			stateful.RuleOpts[ecModel, ecPair]{
				Pre: func(m ecModel, a ecPair) bool { return len(m.items) >= 2 && max(a.I, a.J) < len(m.items) },
			},
		),
		stateful.Rule("MutateItem", 4,
			func(m ecModel) homun.Gen[ecMutate] {
				return homun.Custom(func(s *homun.Source) ecMutate {
					return ecMutate{
						I: s.Draw(gen.IntRange(0, max(len(m.items)-1, 0))),
						H: s.Draw(gen.IntRange(ecMinH, ecMaxH)), Header: s.Draw(gen.Bool()),
					}
				})
			},
			func(s *ecSUT, a ecMutate) *ecObs {
				return s.edit(func(l []ecRow) []ecRow { l[a.I] = ecMutated(l[a.I], a); return l })
			},
			func(m *ecModel, a ecMutate, o *ecObs) error {
				prev := m.clone()
				m.items[a.I] = ecMutated(m.items[a.I], a)
				if err := m.settle(prev, o); err != nil {
					return err
				}
				// The edited row is built again: its node is laid out anew
				// wherever it is laid out at all, in its own row instance.
				k := m.items[a.I].Key
				if !m.virtual() && o.layouts[k] == 0 {
					return fmt.Errorf("row %q was edited yet its node was not laid out again", k)
				}
				m.heightChanged = m.mode == "estimated" && o.layouts[k] > 0 && prev.items[a.I].H != a.H
				return nil
			},
			stateful.RuleOpts[ecModel, ecMutate]{
				Pre: func(m ecModel, a ecMutate) bool { return a.I < len(m.items) },
			},
		),
		stateful.StaticRule("ScrollPixels", scroll, gen.IntRange(-260, 260),
			func(s *ecSUT, dy int) *ecObs {
				return s.step(func() { s.p.ScrollPixels(ggui.Pt(150, 100), ggui.Pt(0, float64(dy)), ggui.Mods{}) })
			},
			func(m *ecModel, _ int, o *ecObs) error {
				prev := m.clone()
				return m.settle(prev, o)
			},
		),
		stateful.StaticRule("AdvanceClock", clock,
			// Into a leave, onto its very end (alone or in steps that sum
			// to it), or past it.
			gen.OneOfGen(
				gen.IntRange(1, int(ecLeave/time.Millisecond)-1),
				gen.OneOf(20, 30, 40, 59, 60, 61),
				gen.IntRange(int(ecLeave/time.Millisecond), 200),
			),
			func(s *ecSUT, ms int) *ecObs {
				return s.step(func() { s.now = s.now.Add(time.Duration(ms) * time.Millisecond) })
			},
			func(m *ecModel, ms int, o *ecObs) error {
				prev := m.clone()
				m.elapsed += time.Duration(ms) * time.Millisecond
				return m.settle(prev, o)
			},
		),
	}
}

func ecPermute(l []ecRow, perm []int) []ecRow {
	out := make([]ecRow, len(l))
	for i, j := range perm {
		out[i] = l[j]
	}
	return out
}

func ecMutated(r ecRow, a ecMutate) ecRow {
	r.Ver++
	r.H = a.H
	r.Header = a.Header
	return r
}

// --- Invariants ---

// ecTB lets Probe.StrictDiagnostics report into an error rather than
// through the outer *testing.T, which would bypass shrinking.
type ecTB struct {
	testing.TB
	err error
}

func (*ecTB) Helper() {}

func (tb *ecTB) Fatalf(format string, args ...any) {
	tb.err = fmt.Errorf(format, args...)
	panic(tb)
}

func strictDiagnostics(p *ggui.Probe) (err error) {
	tb := &ecTB{}
	defer func() {
		if r := recover(); r != nil {
			if r != tb {
				panic(r)
			}
			err = tb.err
		}
	}()
	p.StrictDiagnostics(tb)
	return nil
}

func (s *ecSUT) checkRegistry() error {
	mounts, parents, visits := ggui.CustomRegistryCounts(s.p)
	if mounts != s.alive || parents != s.alive || visits != s.alive {
		return fmt.Errorf("custom registry holds %d mounts, %d parents, %d visit records; want %d each, one per live node", mounts, parents, visits, s.alive)
	}
	return nil
}

func (s *ecSUT) check(m ecModel) error {
	if len(s.violations) > 0 {
		return errors.New(strings.Join(s.violations, "; "))
	}
	if err := strictDiagnostics(s.p); err != nil {
		return err
	}
	if err := s.checkRegistry(); err != nil {
		return err
	}
	if len(s.liveInst) > s.alive {
		return fmt.Errorf("%d keys live on %d nodes", len(s.liveInst), s.alive)
	}
	for k, inst := range s.liveInst {
		if s.aliveInst[inst] != 1 {
			return fmt.Errorf("row %q (instance %d) has %d live nodes, want 1", k, inst, s.aliveInst[inst])
		}
	}
	if len(s.liveInst) != s.alive {
		return fmt.Errorf("%d live nodes for %d keys: some key holds two", s.alive, len(s.liveInst))
	}
	return s.checkPaint(m)
}

type ecPainted struct {
	key  string
	idx  int // in the items, or -1 for a row leaving
	rect ggui.Rect
	h    float64
}

// checkPaint checks the rows painted in the last frame against the model:
// each once, a live node, at its height, in the list's order, stacked
// without gaps, and on the paths with an exact reference, each at its
// exact place, covering the window.
func (s *ecSUT) checkPaint(m ecModel) error {
	idx := make(map[string]int, len(m.items))
	for i, r := range m.items {
		idx[r.Key] = i
	}
	var rows []ecPainted
	for k, p := range s.painted {
		if p.n != 1 {
			return fmt.Errorf("row %q painted %d times in a frame", k, p.n)
		}
		e := ecPainted{key: k, idx: -1, rect: p.rect}
		if i, ok := idx[k]; ok {
			e.idx, e.h = i, m.h(m.items[i])
		} else if l, ok := m.leaving[k]; ok {
			e.h = m.h(l.row)
		} else {
			return fmt.Errorf("row %q painted, which is neither an item nor leaving", k)
		}
		if _, ok := s.liveInst[k]; !ok {
			return fmt.Errorf("row %q painted without a live node", k)
		}
		if math.Abs(e.rect.Size.H-e.h) > ecEps {
			return fmt.Errorf("row %q painted %v high, want %v", k, e.rect.Size.H, e.h)
		}
		rows = append(rows, e)
	}
	if len(rows) == 0 {
		if len(m.items)+len(m.leaving) > 0 {
			return fmt.Errorf("nothing painted for %d items, %d leaving", len(m.items), len(m.leaving))
		}
		return nil
	}
	slices.SortFunc(rows, func(a, b ecPainted) int {
		return cmp.Or(cmp.Compare(a.rect.Origin.Y, b.rect.Origin.Y), cmp.Compare(a.key, b.key))
	})

	switch m.mode {
	case "transition":
		// Rows leaving keep their places among the others: everything
		// painted stacks without gaps, the items in their order.
		return ecStacked(rows, true)
	case "estimated":
		if err := ecStacked(rows, false); err != nil {
			return err
		}
		// No gap at either end of the window: the rows painted reach past
		// its start and its end, or the list does.
		first, last := rows[0], rows[len(rows)-1]
		s.scrolled = first.idx > 0 || first.rect.Origin.Y < -ecEps
		if first.idx > 0 && first.rect.Origin.Y > ecEps {
			return fmt.Errorf("item %d %q is the first painted, at y %v: the window's start is blank: %v", first.idx, first.key, first.rect.Origin.Y, ecDescribe(rows))
		}
		if last.idx < len(m.items)-1 && last.rect.Origin.Y+last.h < ecH-ecEps {
			return fmt.Errorf("item %d %q is the last painted, ending at y %v: the window's end is blank: %v", last.idx, last.key, last.rect.Origin.Y+last.h, ecDescribe(rows))
		}
		return nil
	}
	// every, sticky, fixed: the exact reference places every item.
	prefix := make([]float64, len(m.items)+1)
	for i, r := range m.items {
		prefix[i+1] = prefix[i] + m.h(r)
	}
	total := prefix[len(m.items)]
	// The list's top is where most rows say it is.
	votes := map[float64]int{}
	for _, r := range rows {
		votes[math.Round((r.rect.Origin.Y-prefix[r.idx])*100)/100]++
	}
	top, most := 0.0, 0
	for at, n := range votes {
		if n > most || n == most && at > top {
			top, most = at, n
		}
	}
	var pinned *ecPainted
	for i := range rows {
		r := &rows[i]
		if math.Abs(r.rect.Origin.Y-prefix[r.idx]-top) <= ecEps {
			continue
		}
		// Sticky: one header may be drawn pinned at the window's start
		// rather than in its place.
		if m.mode == "sticky" && m.items[r.idx].Header && pinned == nil {
			pinned = r
			continue
		}
		return fmt.Errorf("row %q (item %d) painted at y %v, want %v (top %v): %v", r.key, r.idx, r.rect.Origin.Y, top+prefix[r.idx], top, ecDescribe(rows))
	}
	s.pinnedSeen, s.scrolled = pinned != nil, top < -ecEps
	if pinned != nil {
		if y := pinned.rect.Origin.Y; y > ecEps || y < -pinned.h-ecEps {
			return fmt.Errorf("header %q pinned at y %v, not at the window's start", pinned.key, y)
		}
	}
	if off := -top; off < -ecEps || off > max(total-ecH, 0)+ecEps {
		return fmt.Errorf("list painted from y %v: offset %v outside [0, %v]", top, off, max(total-ecH, 0))
	}
	// Every item the window shows is painted.
	for i, r := range m.items {
		y0, y1 := top+prefix[i], top+prefix[i+1]
		if y1 <= ecEps || y0 >= ecH-ecEps {
			continue
		}
		if _, ok := s.painted[r.Key]; !ok {
			return fmt.Errorf("item %d %q at y %v..%v is in the window but was not painted: %v", i, r.Key, y0, y1, ecDescribe(rows))
		}
	}
	return nil
}

// ecStacked checks rows, sorted by y, stack edge to edge in the order of
// their items, a run of consecutive items (leaving rows anywhere among
// them when leaving).
func ecStacked(rows []ecPainted, leaving bool) error {
	last := -1
	for i, r := range rows {
		if i > 0 {
			p := rows[i-1]
			if want := p.rect.Origin.Y + p.h; math.Abs(r.rect.Origin.Y-want) > ecEps {
				return fmt.Errorf("row %q painted at y %v, want right below %q at %v: %v", r.key, r.rect.Origin.Y, p.key, want, ecDescribe(rows))
			}
		}
		if r.idx < 0 {
			if !leaving {
				return fmt.Errorf("row %q painted leaving", r.key)
			}
			continue
		}
		if last >= 0 && r.idx != last+1 {
			return fmt.Errorf("item %d %q painted after item %d: %v", r.idx, r.key, last, ecDescribe(rows))
		}
		last = r.idx
	}
	return nil
}

func ecDescribe(rows []ecPainted) string {
	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b, "[%s#%d y=%v h=%v] ", r.key, r.idx, r.rect.Origin.Y, r.rect.Size.H)
	}
	return b.String()
}

// --- The property ---

func ecConfig(mode string, retain int, start []ecRow, sut **ecSUT) stateful.Config[*ecSUT, ecModel] {
	return stateful.Config[*ecSUT, ecModel]{
		MaxSteps: 28,
		NewSUT: func() *ecSUT {
			*sut = newECSUT(mode, retain, start)
			return *sut
		},
		CloseSUT: func(s *ecSUT) { s.close() },
		NewModel: func() ecModel {
			return ecModel{mode: mode, retain: retain, items: slices.Clone(start), next: len(start), leaving: map[string]ecLeaving{}}
		},
		Actions:        ecRules(mode),
		CheckInvariant: func(s *ecSUT, m ecModel) error { return s.check(m) },
		AfterStep: func(t *homun.T, s *ecSUT, m ecModel) {
			t.Classify("mode:"+m.mode, true)
			t.Cover("cache_hit_on_shift", 5, m.cacheHitOnShift)
			t.Cover("leaving_reinserted", 2, m.reinsertedLive)
			t.Cover("virtual_evicted", 5, m.evicted > 0)
			t.Cover("estimated_height_change", 3, m.heightChanged)
			t.Classify("leaving_rows", len(m.leaving) > 0)
			t.Classify("sticky_pinned", s.pinnedSeen)
			t.Classify("scrolled:"+m.mode, s.scrolled)
			// One target per mode, so that climbing one does not starve
			// the others of runs.
			t.TargetNamed("complexity:"+m.mode, float64(len(m.items)+3*len(m.leaving)+2*m.evictedEver))
		},
	}
}

func ecProp(t *homun.T) {
	mode := t.Draw("mode", gen.OneOf(ecModes...))
	retain := t.Draw("retain", gen.IntRange(0, 4))
	// Lists start long enough to scroll; virtualized ones longer, so that
	// rows go off screen far enough to be evicted.
	most := 16
	if mode == "fixed" || mode == "estimated" {
		most = 28
	}
	heights := t.Draw("start", gen.SliceOf(gen.IntRange(ecMinH, ecMaxH), 0, most))
	start := make([]ecRow, len(heights))
	for i, h := range heights {
		start[i] = ecRow{Key: fmt.Sprintf("k%d", i+1), H: h, Header: i%4 == 0}
	}
	var s *ecSUT
	stateful.Property(ecConfig(mode, retain, start, &s))(t)
	if t.Failed() || s == nil {
		return
	}
	// The final snapshot: once the list is empty and every row has left,
	// no node, mount, parent or visit record is left behind, and each row
	// instance started its Keep state exactly once.
	s.p.Set(s.items, nil)
	for range 3 {
		s.now = s.now.Add(time.Second)
		s.frames()
	}
	if err := s.check(ecModel{mode: mode}); err != nil {
		t.Fatalf("after clearing: %v", err)
	}
	if mounts, parents, visits := ggui.CustomRegistryCounts(s.p); mounts+parents+visits != 0 || s.alive != 0 || len(s.liveInst) != 0 {
		t.Fatalf("an empty list left %d mounts, %d parents, %d visit records, %d nodes alive", mounts, parents, visits, s.alive)
	}
	for inst := 1; inst <= s.insts; inst++ {
		if s.inits[inst] != 1 {
			t.Fatalf("row instance %d of %q started its Keep state %d times", inst, s.instKey[inst], s.inits[inst])
		}
	}
	keys := slices.Collect(xmaps.Values(s.instKey))
	sort.Strings(keys)
	t.Classify("rebuilt_rows", s.insts > len(slices.Compact(keys)))
}

func TestEachCustomViewStatefulHomun(t *testing.T) {
	homun.Check(t, ecProp, homun.WithPropID("each_custom_view_stateful"), homun.WithChecks(60))
}

func FuzzEachCustomViewStatefulHomun(f *testing.F) {
	homun.Fuzz(f, ecProp, homun.WithPropID("each_custom_view_stateful"))
}

func TestEachCustomEstimatedFillsWindowTheScrollCannotMove(t *testing.T) {
	// Found by TestEachCustomViewStatefulHomun and its fuzz target. The
	// row the window started on moves, in a list shorter than the window:
	// the layout placed the window where that row went, for the Scroll to
	// follow it, but the Scroll cannot move past either end of its
	// content. The rows the window stayed on were never laid out and,
	// with no move to lay them out again, their places stayed blank.
	row := func(k string, h int) ecRow { return ecRow{Key: k, H: h} }
	for _, tc := range []struct {
		name    string
		start   []ecRow
		shuffle [][]int
		painted string // a row that must be painted, at want
		want    float64
	}{
		{
			// The anchor moves to the end: the window would pass the
			// list's end. HOMUN_REPLAY=v1:79553c47:19:dd8a735a35e283a0:030001000108011c0100011c00010203000001
			"anchor moves down", []ecRow{row("k1", 12), row("k2", 20), row("k3", 40), row("k4", 12), row("k5", 40)},
			[][]int{{3, 1, 2, 4, 0}}, "k4", 0,
		},
		{
			// It moves to the end and back: the window would pass the
			// list's start. HOMUN_REPLAY=v1:79553c47:33:a90434698ba4850b:030001000100010001160113011c01120001020600000000000102060000000000
			"anchor moves up", []ecRow{row("k1", 12), row("k2", 12), row("k3", 12), row("k4", 34), row("k5", 31), row("k6", 40), row("k7", 30)},
			[][]int{{6, 1, 2, 3, 4, 5, 0}, {6, 1, 2, 3, 4, 5, 0}}, "k7", 141,
		},
	} {
		for _, retain := range []int{0, 4} {
			t.Run(fmt.Sprintf("%s/retain=%d", tc.name, retain), func(t *testing.T) {
				s := newECSUT("estimated", retain, tc.start)
				defer s.close()
				list := tc.start
				for _, perm := range tc.shuffle {
					list = ecPermute(list, perm)
					s.p.Set(s.items, list)
					s.frames()
					if err := s.check(ecModel{mode: "estimated", items: list}); err != nil {
						t.Fatal(err)
					}
				}
				if p, ok := s.painted[tc.painted]; !ok || p.rect.Origin.Y != tc.want {
					t.Fatalf("row %s painted at %+v (%v), want at y %v", tc.painted, p.rect, ok, tc.want)
				}
			})
		}
	}
}

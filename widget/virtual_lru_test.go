package widget_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/widget"
	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
	"github.com/ironpark/homun/stateful"
)

const viewRows = 4

type rowCounts struct{ mounts, cleanups int }
type listScene struct {
	p                *ggui.Probe
	items            *ggui.StateValue[[]int]
	offset           *ggui.StateValue[float64]
	counts           map[int]rowCounts
	duplicateCleanup bool
}

func initialKeys() []int { return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12} }

func (s *listScene) mount(limit int) {
	s.items = ggui.State(initialKeys())
	s.offset = ggui.State(0.)
	counts := map[int]rowCounts{}
	s.counts = counts
	vl := widget.VirtualList(s.items, func(v int) int { return v }, func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
		c := counts[k]
		c.mounts++
		counts[k] = c
		cleaned := false
		reactive.OnCleanup(func() {
			if cleaned {
				s.duplicateCleanup = true
			}
			cleaned = true
			c := counts[k]
			c.cleanups++
			counts[k] = c
		})
		return widget.EmptyBox().Size(100, 20)
	}).ItemExtent(20)
	if limit < 0 {
		vl.RetainAll()
	} else {
		vl.Retain(limit)
	}
	s.p = ggui.NewProbe(widget.Scroll(vl).BindOffset(s.offset), ggui.Sz(120, 20*viewRows))
	s.p.ExpectDiagnostics("duplicate-key")
	s.p.Frame()
}

type listModel struct {
	keys               []int
	first, next, limit int
	duplicates         int
	lru                []int // oldest first, including visible keys at the end
	counts             map[int]rowCounts
}

func (m *listModel) refresh() {
	var unique []int
	for _, k := range m.keys {
		if !slices.Contains(unique, k) {
			unique = append(unique, k)
		}
	}
	m.duplicates = len(m.keys) - len(unique)
	m.first = min(m.first, max(0, len(unique)-viewRows))
	visible := unique[m.first:min(len(unique), m.first+viewRows)]
	limit := m.limit
	var live []int
	for _, k := range m.lru {
		if slices.Contains(unique, k) && !slices.Contains(visible, k) {
			live = append(live, k)
		}
	}
	if limit >= 0 && len(live) > limit {
		live = live[len(live)-limit:]
	}
	live = append(live, visible...)
	for _, k := range m.lru {
		if !slices.Contains(live, k) {
			c := m.counts[k]
			c.cleanups++
			m.counts[k] = c
		}
	}
	for _, k := range live {
		if !slices.Contains(m.lru, k) {
			c := m.counts[k]
			c.mounts++
			m.counts[k] = c
		}
	}
	m.lru = live
}

type listAction struct {
	stateful.AlwaysPre[listModel]
	op           string
	keys         []int
	first, limit int
}

func (a listAction) String() string {
	return fmt.Sprintf("%s retain=%d keys=%v first=%d", a.op, a.limit, a.keys, a.first)
}

// Retention must be chosen before mounting. Later commands keep that policy
// and generate the next raw input independently of the retained key set.
func listActions(m listModel) homun.Gen[listAction] {
	return homun.Custom(func(s *homun.Source) listAction {
		if m.keys == nil {
			return listAction{op: "mount", keys: initialKeys(), limit: s.Draw(gen.OneOf(-1, 0, 1, 2, 3, 5))}
		}
		a := listAction{keys: slices.Clone(m.keys), first: m.first, limit: m.limit}
		n := len(a.keys)
		a.op = s.Draw(gen.OneOf("insert", "delete", "swap", "duplicate", "permute", "jump", "jump", "jump"))
		if n == 0 {
			a.op = "insert"
		}
		index := func() int { return s.Draw(gen.IntRange(0, n-1)) }
		switch a.op {
		case "insert":
			a.keys = slices.Insert(a.keys, s.Draw(gen.IntRange(0, n)), m.next)
		case "delete":
			i := index()
			a.keys = slices.Delete(a.keys, i, i+1)
		case "swap":
			i, j := index(), index()
			a.keys[i], a.keys[j] = a.keys[j], a.keys[i]
		case "duplicate":
			a.keys = slices.Insert(a.keys, s.Draw(gen.IntRange(0, n)), a.keys[index()])
		case "permute":
			// Reorder every key at once: rows keep their mounts wherever they
			// land, and the ones that leave the viewport are retained in the
			// order they were last seen.
			a.keys = s.Draw(gen.Permutation(a.keys))
		case "jump":
			a.first = index()
		}
		return a
	})
}

func (a listAction) Invoke(s *listScene) stateful.Observation[listModel] {
	if a.op == "mount" {
		s.mount(a.limit)
	} else {
		if a.op != "jump" {
			s.p.Set(s.items, a.keys)
		}
		// Keep the offset in range even after deleting a row at the end.
		distinct := map[int]bool{}
		for _, k := range a.keys {
			distinct[k] = true
		}
		s.p.Set(s.offset, float64(min(a.first, max(0, len(distinct)-viewRows))*20))
		s.p.Frame()
	}
	return stateful.Observe("row lifecycle", func(m *listModel) error {
		m.keys, m.first, m.limit = a.keys, a.first, a.limit
		if a.op == "insert" {
			m.next++
		}
		m.refresh()
		return nil
	})
}

func listConfig() stateful.Config[*listScene, listModel] {
	return stateful.Config[*listScene, listModel]{
		MaxSteps: 20,
		NewSUT:   func() *listScene { return &listScene{} },
		NewModel: func() listModel { return listModel{next: 13, counts: map[int]rowCounts{}} },
		Actions:  []stateful.ActionSpec[*listScene, listModel]{stateful.Spec[*listScene, listModel]("list", 1, listActions)},
		AfterStep: func(t *homun.T, _ *listScene, m listModel) {
			t.TargetNamed("retained_lru", float64(len(m.lru)))
			t.TargetNamed("duplicates", float64(m.duplicates))
		},
		CheckInvariant: func(s *listScene, m listModel) error {
			if s.duplicateCleanup {
				return fmt.Errorf("row cleaned up twice")
			}
			if !maps.Equal(s.counts, m.counts) {
				return fmt.Errorf("LRU=%v mounts/cleanups=%v want %v", m.lru, s.counts, m.counts)
			}
			return nil
		},
		CloseSUT: func(s *listScene) {
			if s.p == nil {
				return
			}
			defer s.p.Close()
			s.p.Set(s.items, nil)
			s.p.Frame()
			for k, c := range s.counts {
				if c.mounts != c.cleanups || s.duplicateCleanup {
					panic(fmt.Sprintf("row %d after clearing: %+v", k, c))
				}
			}
		},
	}
}

func TestVirtualListExactLRUStateful(t *testing.T) {
	stateful.Run(t, listConfig(), homun.WithChecks(40))
}
func FuzzEachKeyedVirtualization(f *testing.F) { homun.Fuzz(f, stateful.Property(listConfig())) }

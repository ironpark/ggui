package widget

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
)

// keyedItem is an item whose key stays as its name and height change.
type keyedItem struct {
	id     float64
	name   string
	height float64
	header bool
}

// keyedItems are n items 10 tall, named by their IDs from 0.
func keyedItems(n int) []keyedItem {
	list := make([]keyedItem, n)
	for i := range list {
		list[i] = keyedItem{id: float64(i), name: fmt.Sprint(i), height: 10}
	}
	return list
}

// shown are the rows a list painted, as their names by where they start.
type shown map[float64]string

// keyedList is a list of items whose rows note in rows what they show.
func keyedList(items *ggui.StateValue[[]keyedItem], rows shown, mounts *int) *EachWidget[keyedItem, float64] {
	return EachKeyed(items, func(e keyedItem) float64 { return e.id }, func(_ ggui.Build, _ float64, item ggui.Source[keyedItem]) ggui.Widget {
		*mounts++
		return ggui.Component(func(ggui.Build) ggui.Widget {
			return ggui.FromFuncs(
				func(c ggui.Constraints, _ ggui.Env) ggui.Size {
					return c.Constrain(ggui.Sz(50, reactive.Get(item).height))
				},
				func(_ *ggui.Canvas, r ggui.Rect) { rows[r.Origin.Y] = reactive.Get(item).name },
			)
		})
	})
}

// edited returns a copy of items with what fn did to it.
func edited(items *ggui.StateValue[[]keyedItem], fn func([]keyedItem)) []keyedItem {
	list := slices.Clone(reactive.Peek(items))
	fn(list)
	return list
}

func (s shown) want(t *testing.T, when string, names ...string) {
	t.Helper()
	for i, name := range names {
		if got := s[float64(10*i)]; got != name {
			t.Fatalf("%s: row %d shows %q, want %q: %v", when, i, got, name, s)
		}
	}
}

// Items that change under the same keys reach their own rows, and none
// that is leaving, after rows went, moved and came back.
func TestItemsChangedUnderTheSameKeysReachTheirRows(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	defer ggui.SetClock(func() time.Time { return now })()
	items, rows, mounts := ggui.State(keyedItems(5)), shown{}, 0
	list := keyedList(items, rows, &mounts).Transition(func(w ggui.Widget) *TransitionWidget {
		return Transition(w).Slide(-20, 0).Duration(100 * time.Millisecond)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 200))
	defer p.Close()
	set := func(next []keyedItem) {
		clear(rows)
		reactive.Set(items, next)
		p.Frame()
	}
	name := func(at int, to string) []keyedItem { return edited(items, func(l []keyedItem) { l[at].name = to }) }
	p.Frame()

	set(name(4, "4a"))
	rows.want(t, "an item changed", "0", "1", "2", "3", "4a")

	// Rows 1 and 4 leave: the list is shorter than where row 4 was.
	set(slices.DeleteFunc(slices.Clone(reactive.Peek(items)), func(e keyedItem) bool { return e.id == 1 || e.id == 4 }))
	rows.want(t, "two leaving", "0", "1", "2", "3", "4a")
	set(name(1, "2a"))
	rows.want(t, "changed as they leave", "0", "1", "2a", "3", "4a")

	// Row 4 returns as row 1 goes on leaving, and the rest turn around.
	now = now.Add(20 * time.Millisecond)
	set([]keyedItem{{id: 4, name: "4b", height: 10}, {id: 3, name: "3", height: 10}, {id: 2, name: "2a", height: 10}, {id: 0, name: "0", height: 10}})
	set(name(0, "4c"))
	now = now.Add(time.Second)
	set(name(3, "0a"))
	rows.want(t, "changed after they moved", "4c", "3", "2a", "0a")
	if mounts != 5 {
		t.Fatalf("%d rows mounted, want the 5 there were", mounts)
	}
}

// Items that change under the same keys leave the list's rows as they were
// filled, and one that comes, goes or moves has them filled again.
func TestTheSameKeysLeaveTheListFilled(t *testing.T) {
	list := EachKeyed(ggui.State(keyedItems(20)), func(e keyedItem) float64 { return e.id }, func(ggui.Build, float64, ggui.Source[keyedItem]) ggui.Widget {
		return EmptyBox().Size(50, 10)
	})
	p := ggui.NewProbe(list, ggui.Sz(100, 300))
	defer p.Close()
	p.Frame()
	changed, swapped := keyedItems(20), keyedItems(20)
	changed[7].name = "7a"
	swapped[2], swapped[3] = swapped[3], swapped[2]
	for _, tc := range []struct {
		name  string
		items []keyedItem
		stale bool
	}{
		{"an item changed", changed, false},
		{"two swapped", swapped, true},
		{"one gone", keyedItems(19), true},
		{"one more", keyedItems(20), true},
	} {
		list.stale = false
		list.setItems(tc.items)
		if list.stale != tc.stale {
			t.Errorf("%s: the rows are to be filled again: %v, want %v", tc.name, list.stale, tc.stale)
		}
	}
}

// The rows a virtualized list keeps out of view, and those it has let go,
// show their items as they are when they are back.
func TestItemsChangedOutOfViewShowAsTheyComeIn(t *testing.T) {
	for _, estimated := range []bool{false, true} {
		t.Run(fmt.Sprint("estimated ", estimated), func(t *testing.T) {
			items, rows, mounts := ggui.State(keyedItems(200)), shown{}, 0
			offset := ggui.State(0.)
			list := keyedList(items, rows, &mounts).setRetain(4)
			if estimated {
				list.setEstimatedExtent(10)
			} else {
				list.setItemExtent(10)
			}
			p := ggui.NewProbe(Scroll(list).BindOffset(offset), ggui.Sz(100, 50))
			defer p.Close()
			p.Frame()
			for _, at := range []float64{30, 80, 300, 600} { // rows mount, are kept and let go
				reactive.Set(offset, at)
				p.Frame()
			}
			reactive.Set(items, edited(items, func(l []keyedItem) {
				for i := range l {
					l[i].name += "a"
				}
			}))
			for _, at := range []float64{600, 550, 300, 0} {
				clear(rows)
				reactive.Set(offset, at)
				p.Frame()
				p.Frame()
				var want []string
				for i := range 5 {
					want = append(want, fmt.Sprint(int(at)/10+i, "a"))
				}
				rows.want(t, fmt.Sprint("at ", at), want...)
			}
		})
	}
}

// What a list works out from its items is worked out again under the same
// keys: which rows are headers, and how tall the measured ones are. An item
// edited in the slice the list holds reaches its row too.
func TestTheSameKeysRefreshHeadersAndSizes(t *testing.T) {
	items, rows, mounts := ggui.State(keyedItems(40)), shown{}, 0
	list := keyedList(items, rows, &mounts).setEstimatedExtent(10).StickyHeaders(func(e keyedItem) bool { return e.header })
	p := ggui.NewProbe(Scroll(list), ggui.Sz(100, 100))
	defer p.Close()
	p.Frame()
	clear(rows)
	reactive.Set(items, edited(items, func(l []keyedItem) { l[0].height, l[3].header = 30, true }))
	p.Frame()
	if rows[0] != "0" || rows[30] != "1" || rows[40] != "2" {
		t.Fatalf("after the first row grew to 30: %v", rows)
	}
	if h := list.headerBefore(39); h != 3 {
		t.Fatalf("the last header is row %d, want 3", h)
	}
	held := reactive.Peek(items)
	held[1].name = "in place"
	clear(rows)
	reactive.Set(items, held)
	p.Frame()
	if rows[30] != "in place" {
		t.Fatalf("an item edited in place shows as %v", rows)
	}
}

// Keys that repeat are reported each time a list holds them, though the
// ones kept are the same; a key that is not equal to itself is never the
// same; and with nothing repeated the list is as long as it says.
func TestTheSameKeysAreTheSameKeys(t *testing.T) {
	items, rows, mounts := ggui.State([]keyedItem{{0, "a", 10, false}, {0, "b", 10, false}, {1, "c", 10, false}}), shown{}, 0
	list := keyedList(items, rows, &mounts)
	p := ggui.NewProbe(list, ggui.Sz(100, 100)).ExpectDiagnostics("duplicate-key")
	defer p.Close()
	p.Frame()
	set := func(next ...keyedItem) {
		clear(rows)
		p.ClearDiagnostics()
		reactive.Set(items, next)
		p.Frame()
	}
	set(keyedItem{0, "a", 10, false}, keyedItem{0, "b", 10, false}, keyedItem{1, "d", 10, false})
	rows.want(t, "with a key repeated", "a", "d")
	if d := p.Diagnostics(); len(d) != 1 || list.Len() != 2 {
		t.Fatalf("%d items, diagnostics %v; want 2 and the repeated key reported again", list.Len(), d)
	}
	set(keyedItem{0, "b", 10, false}, keyedItem{1, "e", 10, false})
	rows.want(t, "with none", "b", "e")
	if d := p.Diagnostics(); len(d) != 0 {
		t.Fatalf("diagnostics %v for keys that do not repeat", d)
	}
	nan := keyedItem{math.NaN(), "x", 10, false}
	set(nan, keyedItem{1, "e", 10, false})
	set(nan, keyedItem{1, "f", 10, false})
	if rows[10] != "f" {
		t.Fatalf("beside a key that is no number: %v", rows)
	}
}

// A list put up again after the window it was in closed builds its rows
// afresh, though its keys are those it had.
func TestAListPutUpAgainWithTheSameKeysBuildsItsRows(t *testing.T) {
	items, rows, mounts := ggui.State(keyedItems(3)), shown{}, 0
	list := keyedList(items, rows, &mounts)
	for i := range 2 {
		p := ggui.NewProbe(list, ggui.Sz(100, 100))
		p.Frame()
		reactive.Set(items, edited(items, func(l []keyedItem) { l[1].name = fmt.Sprint("1 of ", i) }))
		clear(rows)
		p.Frame()
		rows.want(t, fmt.Sprint("window ", i), "0", fmt.Sprint("1 of ", i), "2")
		p.Close()
		if mounts != 3*(i+1) {
			t.Fatalf("%d rows mounted by window %d, want 3 each", mounts, i)
		}
	}
}

package shape

import (
	"cmp"
	"slices"
)

// CoverRegions is the Rect around every Rect of sets that is not empty.
// An empty rectangle is no region and drops out of every union.
func CoverRegions(sets ...[]Rect) Rect {
	var all Rect
	for _, rs := range sets {
		for _, r := range rs {
			all = all.Cover(r)
		}
	}
	return all
}

// MergeRegions returns rs as a frame paints them: each grown by slack and
// cut to window, those that come within slack of one another merged, and,
// while more than most are left, the two whose Rect around them adds the
// least area merged, so that regions far apart stay apart and a frame
// paints little more than changed. rs is not changed.
func MergeRegions(rs []Rect, window Rect, slack float64, most int) []Rect {
	out := make([]Rect, 0, len(rs))
	for _, r := range rs {
		if r = r.Grow(slack).Intersect(window); !r.Empty() {
			out = append(out, r)
		}
	}
	// Merging only grows regions, so any order of merges ends at the same
	// regions: each takes in all it reaches, looking again at those it
	// passed whenever it grew, and a pass that merged any is followed by
	// another, for a region that grew into one before it.
	for merged := true; merged; {
		merged = false
		for i := 0; i < len(out); i++ {
			if absorb(&out, i, slack) {
				merged = true
			}
		}
	}
	most = max(most, 1)
	// Many regions are first halved a round at a time, each merged with
	// the one it adds least to, which costs a pass over the pairs where
	// the exact search below costs one for every merge.
	for len(out) > max(2*most, mostExact) {
		out = pairUp(out, slack)
	}
	for len(out) > most {
		i, j := cheapestPair(out)
		out[i] = out[i].Cover(out[j])
		out[j] = out[len(out)-1]
		out = out[:len(out)-1]
		// The rest were apart from one another and stay so: only what
		// grew may now reach some of them.
		absorb(&out, i, slack)
	}
	return out
}

// mostExact is how many regions MergeRegions merges a pair at a time,
// finding the cheapest of all pairs for each.
const mostExact = 16

// pairUp merges each region of rs with the region it adds least to, the
// cheapest pairs first and each region once, then lets what grew take in
// what it reaches; about half the regions are left.
func pairUp(rs []Rect, slack float64) []Rect {
	type pair struct {
		i, j  int
		added float64
	}
	best := make([]pair, len(rs))
	for i := range rs {
		best[i] = pair{i: i, j: -1}
		for j := range rs {
			if j == i {
				continue
			}
			if a := added(rs[i], rs[j]); best[i].j < 0 || a < best[i].added {
				best[i].j, best[i].added = j, a
			}
		}
	}
	slices.SortFunc(best, func(a, b pair) int { return cmp.Compare(a.added, b.added) })
	used := make([]bool, len(rs))
	out := rs[:0:0]
	for _, p := range best {
		if p.j < 0 || used[p.i] || used[p.j] {
			continue
		}
		used[p.i], used[p.j] = true, true
		out = append(out, rs[p.i].Cover(rs[p.j]))
	}
	for i, r := range rs {
		if !used[i] {
			out = append(out, r)
		}
	}
	for merged := true; merged; {
		merged = false
		for k := 0; k < len(out); k++ {
			if absorb(&out, k, slack) {
				merged = true
			}
		}
	}
	return out
}

// absorb merges into (*out)[i] every region within slack of it, looking
// again at all of them whenever it grows, and reports whether it took any.
func absorb(out *[]Rect, i int, slack float64) bool {
	rs := *out
	took := false
	reach := rs[i].Grow(slack)
	for j := 0; j < len(rs); {
		if j == i || !reach.Overlaps(rs[j]) {
			j++
			continue
		}
		rs[i] = rs[i].Cover(rs[j])
		last := len(rs) - 1
		rs[j] = rs[last]
		rs = rs[:last]
		if i == last {
			i = j
		}
		took = true
		reach, j = rs[i].Grow(slack), 0
	}
	*out = rs
	return took
}

// cheapestPair returns the two regions of rs, i < j, that the Rect around
// them adds least to: the area merging them paints that neither did.
func cheapestPair(rs []Rect) (int, int) {
	bi, bj, best := 0, 1, -1.0
	for i := range rs {
		for j := i + 1; j < len(rs); j++ {
			if a := added(rs[i], rs[j]); best < 0 || a < best {
				bi, bj, best = i, j, a
			}
		}
	}
	return bi, bj
}

// added is the area the Rect around a and b paints that neither does.
func added(a, b Rect) float64 {
	return area(a.Cover(b)) - area(a) - area(b) + area(a.Intersect(b))
}

func area(r Rect) float64 {
	if r.Empty() {
		return 0
	}
	return r.Size.W * r.Size.H
}

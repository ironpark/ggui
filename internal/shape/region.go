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
	return MergeRegionsInto(make([]Rect, 0, len(rs)), rs, window, slack, most)
}

// MergeRegionsInto is MergeRegions reusing dst's backing array when it has
// enough capacity. rs must not alias dst's backing array.
func MergeRegionsInto(dst, rs []Rect, window Rect, slack float64, most int) []Rect {
	out := dst[:0]
	for _, r := range rs {
		if r = r.Grow(slack).Intersect(window); !r.Empty() {
			out = append(out, r)
		}
	}
	// Merging only grows regions, so any order of merges ends at the same
	// regions: incrementally insert each rect into the pairwise-separated
	// prefix out[:k], absorbing every prefix rect within slack in one pass.
	out = absorbFrom(out, 0, slack)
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

type regionBox struct {
	x0, y0, x1, y1, area float64
}

func makeBox(r Rect) regionBox {
	a := 0.0
	if r.Size.W > 0 && r.Size.H > 0 {
		a = r.Size.W * r.Size.H
	}
	return regionBox{
		x0:   r.Origin.X,
		y0:   r.Origin.Y,
		x1:   r.Origin.X + r.Size.W,
		y1:   r.Origin.Y + r.Size.H,
		area: a,
	}
}

func addedBox(a, b regionBox) float64 {
	cx0 := min(a.x0, b.x0)
	cy0 := min(a.y0, b.y0)
	cx1 := max(a.x1, b.x1)
	cy1 := max(a.y1, b.y1)
	cover := 0.0
	if cw, ch := cx1-cx0, cy1-cy0; cw > 0 && ch > 0 {
		cover = cw * ch
	}
	ix0 := max(a.x0, b.x0)
	iy0 := max(a.y0, b.y0)
	ix1 := min(a.x1, b.x1)
	iy1 := min(a.y1, b.y1)
	inter := 0.0
	if iw, ih := ix1-ix0, iy1-iy0; iw > 0 && ih > 0 {
		inter = iw * ih
	}
	return cover - a.area - b.area + inter
}

// pairUp merges each region of rs with the region it adds least to, the
// cheapest pairs first and each region once, then lets what grew take in
// what it reaches; about half the regions are left.
func pairUp(rs []Rect, slack float64) []Rect {
	type pair struct {
		i, j  int
		added float64
	}
	n := len(rs)
	boxes := make([]regionBox, n)
	best := make([]pair, n)
	for i, r := range rs {
		boxes[i] = makeBox(r)
		best[i] = pair{i: i, j: -1}
	}
	for i := 0; i < n; i++ {
		bi := boxes[i]
		for j := i + 1; j < n; j++ {
			a := addedBox(bi, boxes[j])
			if best[i].j < 0 || a < best[i].added {
				best[i].j, best[i].added = j, a
			}
			if best[j].j < 0 || a < best[j].added {
				best[j].j, best[j].added = i, a
			}
		}
	}
	slices.SortFunc(best, func(a, b pair) int { return cmp.Compare(a.added, b.added) })
	used := make([]bool, n)
	merged := make([]Rect, 0, n/2+1)
	for _, p := range best {
		if p.j < 0 || used[p.i] || used[p.j] {
			continue
		}
		used[p.i], used[p.j] = true, true
		merged = append(merged, rs[p.i].Cover(rs[p.j]))
	}
	// Place unmerged rects first (already pairwise separated by > slack), then
	// newly merged rects, so absorbFrom only checks newly merged rects.
	out := make([]Rect, 0, len(merged)+(n-2*len(merged)))
	for i, r := range rs {
		if !used[i] {
			out = append(out, r)
		}
	}
	unmerged := len(out)
	out = append(out, merged...)
	return absorbFrom(out, unmerged, slack)
}

// absorbFrom merges rs[start:] into the already pairwise-separated prefix
// rs[:start] so that no two returned regions are within slack of one another.
func absorbFrom(rs []Rect, start int, slack float64) []Rect {
	k := start
	for i := start; i < len(rs); i++ {
		cur := rs[i]
		reach := cur.Grow(slack)
		for j := 0; j < k; {
			if !reach.Overlaps(rs[j]) {
				j++
				continue
			}
			cur = cur.Cover(rs[j])
			k--
			rs[j] = rs[k]
			reach = cur.Grow(slack)
			j = 0
		}
		rs[k] = cur
		k++
	}
	return rs[:k]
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
	var boxBuf [mostExact * 2]regionBox
	boxes := boxBuf[:0]
	if len(rs) > len(boxBuf) {
		boxes = make([]regionBox, 0, len(rs))
	}
	for _, r := range rs {
		boxes = append(boxes, makeBox(r))
	}
	bi, bj, best := 0, 1, -1.0
	for i := range boxes {
		b := boxes[i]
		for j := i + 1; j < len(boxes); j++ {
			if a := addedBox(b, boxes[j]); best < 0 || a < best {
				bi, bj, best = i, j, a
			}
		}
	}
	return bi, bj
}

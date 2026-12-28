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
	if len(out) > max(2*most, mostExact) {
		var scratch pairScratch
		for len(out) > max(2*most, mostExact) {
			out = pairUp(out, slack, &scratch)
		}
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
const (
	mostExact       = 16
	sweepThreshold  = 32
	pairStackBuffer = 128
)

type regionBox struct {
	x0, y0, x1, y1, area float64
}

type regionPair struct {
	i, j  int
	added float64
}

type pairScratch struct {
	boxBuf   [pairStackBuffer]regionBox
	pairBuf  [pairStackBuffer]regionPair
	usedBuf  [pairStackBuffer]uint8
	prefBuf  [pairStackBuffer]float64
	boxes    []regionBox
	best     []regionPair
	used     []uint8
	prefMaxX []float64
}

func (s *pairScratch) prepare(n int) ([]regionBox, []regionPair, []uint8, []float64) {
	if n <= pairStackBuffer {
		return s.boxBuf[:n], s.pairBuf[:n], s.usedBuf[:n], s.prefBuf[:n]
	}
	if cap(s.boxes) < n {
		s.boxes = make([]regionBox, n)
		s.best = make([]regionPair, n)
		s.used = make([]uint8, n)
		s.prefMaxX = make([]float64, n)
	}
	return s.boxes[:n], s.best[:n], s.used[:n], s.prefMaxX[:n]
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

// addedBoxDisjoint is addedBox for two non-empty, non-overlapping boxes.
func addedBoxDisjoint(a, b regionBox) float64 {
	cw := max(a.x1, b.x1) - min(a.x0, b.x0)
	ch := max(a.y1, b.y1) - min(a.y0, b.y0)
	return cw*ch - a.area - b.area
}

// pairUp merges each region of rs with the region it adds least to, the
// cheapest pairs first and each region once, then lets what grew take in
// what it reaches; about half the regions are left.
func pairUp(rs []Rect, slack float64, scratch *pairScratch) []Rect {
	n := len(rs)
	boxes, best, used, prefMaxX := scratch.prepare(n)
	if slack >= 0 && n > sweepThreshold {
		if preferYSweep(rs) {
			if !sortedByY(rs) {
				slices.SortFunc(rs, func(a, b Rect) int { return cmp.Compare(a.Origin.Y, b.Origin.Y) })
			}
			maxY := rs[0].Origin.Y + rs[0].Size.H
			for i, r := range rs {
				b := makeBox(r)
				boxes[i] = b
				if b.y1 > maxY {
					maxY = b.y1
				}
				prefMaxX[i] = maxY
				best[i] = regionPair{i: i, j: -1}
			}
			for i := 0; i < n; i++ {
				bi := boxes[i]
				bw := bi.x1 - bi.x0
				bestJ, bestA := -1, 0.0
				for j := i + 1; j < n; j++ {
					bj := boxes[j]
					if bestJ >= 0 && bj.y0 > bi.y1 && (bj.y0-bi.y1)*bw >= bestA {
						break
					}
					if a := addedBoxDisjoint(bi, bj); bestJ < 0 || a < bestA {
						bestJ, bestA = j, a
					}
				}
				for j := i - 1; j >= 0; j-- {
					if bestJ >= 0 && bi.y0 > prefMaxX[j] && (bi.y0-prefMaxX[j])*bw >= bestA {
						break
					}
					if a := addedBoxDisjoint(bi, boxes[j]); bestJ < 0 || a < bestA {
						bestJ, bestA = j, a
					}
				}
				best[i] = regionPair{i: i, j: bestJ, added: bestA}
			}
		} else {
			// Sort by X (if not already sorted by absorbSweep) so each region's
			// nearest partner can be found with horizontal lower-bound pruning.
			if !sortedByX(rs) {
				slices.SortFunc(rs, func(a, b Rect) int { return cmp.Compare(a.Origin.X, b.Origin.X) })
			}
			maxX := rs[0].Origin.X + rs[0].Size.W
			for i, r := range rs {
				b := makeBox(r)
				boxes[i] = b
				if b.x1 > maxX {
					maxX = b.x1
				}
				prefMaxX[i] = maxX
				best[i] = regionPair{i: i, j: -1}
			}
			for i := 0; i < n; i++ {
				bi := boxes[i]
				bh := bi.y1 - bi.y0
				bestJ, bestA := -1, 0.0
				for j := i + 1; j < n; j++ {
					bj := boxes[j]
					if bestJ >= 0 && bj.x0 > bi.x1 && (bj.x0-bi.x1)*bh >= bestA {
						break
					}
					if a := addedBoxDisjoint(bi, bj); bestJ < 0 || a < bestA {
						bestJ, bestA = j, a
					}
				}
				for j := i - 1; j >= 0; j-- {
					if bestJ >= 0 && bi.x0 > prefMaxX[j] && (bi.x0-prefMaxX[j])*bh >= bestA {
						break
					}
					if a := addedBoxDisjoint(bi, boxes[j]); bestJ < 0 || a < bestA {
						bestJ, bestA = j, a
					}
				}
				best[i] = regionPair{i: i, j: bestJ, added: bestA}
			}
		}
	} else {
		for i, r := range rs {
			boxes[i] = makeBox(r)
			best[i] = regionPair{i: i, j: -1}
		}
		if slack >= 0 {
			for i := 0; i < n; i++ {
				bi := boxes[i]
				for j := i + 1; j < n; j++ {
					a := addedBoxDisjoint(bi, boxes[j])
					if best[i].j < 0 || a < best[i].added {
						best[i].j, best[i].added = j, a
					}
					if best[j].j < 0 || a < best[j].added {
						best[j].j, best[j].added = i, a
					}
				}
			}
		} else {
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
		}
	}
	slices.SortFunc(best, func(a, b regionPair) int { return cmp.Compare(a.added, b.added) })
	clear(used)
	// used[k]: 0 = unmerged, 1 = absorbed into partner, 2 = merged survivor.
	for _, p := range best {
		if p.j < 0 || used[p.i] != 0 || used[p.j] != 0 {
			continue
		}
		used[p.i], used[p.j] = 2, 1
		rs[p.i] = rs[p.i].Cover(rs[p.j])
	}
	// Partition in place: unmerged rects first (already pairwise separated
	// by > slack), then newly merged rects, so absorbFrom only checks newly
	// merged rects.
	unmerged := 0
	for i := 0; i < n; i++ {
		if used[i] == 0 {
			rs[unmerged], rs[i] = rs[i], rs[unmerged]
			used[unmerged], used[i] = used[i], used[unmerged]
			unmerged++
		}
	}
	total := unmerged
	for i := unmerged; i < n; i++ {
		if used[i] == 2 {
			rs[total] = rs[i]
			total++
		}
	}
	rs = rs[:total]
	return absorbFrom(rs, unmerged, slack)
}

// absorbFrom merges rs[start:] into the already pairwise-separated prefix
// rs[:start] so that no two returned regions are within slack of one another.
func absorbFrom(rs []Rect, start int, slack float64) []Rect {
	if slack >= 0 && len(rs) > sweepThreshold {
		return absorbSweep(rs, slack)
	}
	k := start
	for i := start; i < len(rs); i++ {
		cx0 := rs[i].Origin.X
		cy0 := rs[i].Origin.Y
		cx1 := cx0 + rs[i].Size.W
		cy1 := cy0 + rs[i].Size.H
		rx0, ry0, rx1, ry1 := cx0-slack, cy0-slack, cx1+slack, cy1+slack
		if rx0 >= rx1 || ry0 >= ry1 {
			rs[k] = rs[i]
			k++
			continue
		}
		for j := 0; j < k; {
			ox0 := rs[j].Origin.X
			oy0 := rs[j].Origin.Y
			ox1 := ox0 + rs[j].Size.W
			oy1 := oy0 + rs[j].Size.H
			if !(rx0 < ox1 && ox0 < rx1 && ry0 < oy1 && oy0 < ry1) {
				j++
				continue
			}
			grew := ox0 < cx0 || oy0 < cy0 || ox1 > cx1 || oy1 > cy1
			if ox0 < cx0 {
				cx0 = ox0
			}
			if oy0 < cy0 {
				cy0 = oy0
			}
			if ox1 > cx1 {
				cx1 = ox1
			}
			if oy1 > cy1 {
				cy1 = oy1
			}
			k--
			rs[j] = rs[k]
			if grew {
				rx0, ry0, rx1, ry1 = cx0-slack, cy0-slack, cx1+slack, cy1+slack
				j = 0
			}
		}
		rs[k] = Rect{Origin: Point{X: cx0, Y: cy0}, Size: Size{W: cx1 - cx0, H: cy1 - cy0}}
		k++
	}
	return rs[:k]
}

func sortedByX(rs []Rect) bool {
	for i := 1; i < len(rs); i++ {
		if rs[i].Origin.X < rs[i-1].Origin.X {
			return false
		}
	}
	return true
}

// preferYSweep reports whether rs has wider spread / lower overlap along Y
// than along X (e.g. stacked list/table/log rows sharing full width X=[0,W]),
// so sorting and sweeping along Y prunes cleanly instead of degrading to O(N^2).
func preferYSweep(rs []Rect) bool {
	if len(rs) < 2 {
		return false
	}
	minX, maxX := rs[0].Origin.X, rs[0].Origin.X
	minY, maxY := rs[0].Origin.Y, rs[0].Origin.Y
	var sumW, sumH float64
	for i := range rs {
		r := &rs[i]
		if r.Origin.X < minX {
			minX = r.Origin.X
		}
		if r.Origin.X > maxX {
			maxX = r.Origin.X
		}
		if r.Origin.Y < minY {
			minY = r.Origin.Y
		}
		if r.Origin.Y > maxY {
			maxY = r.Origin.Y
		}
		sumW += r.Size.W
		sumH += r.Size.H
	}
	spanX := maxX - minX
	spanY := maxY - minY
	// Compare average normalized gap ratio: spanY / sumH > spanX / sumW
	// <=> spanY * sumW > spanX * sumH.
	return spanY*sumW > spanX*sumH
}

func sortedByY(rs []Rect) bool {
	for i := 1; i < len(rs); i++ {
		if rs[i].Origin.Y < rs[i-1].Origin.Y {
			return false
		}
	}
	return true
}

// absorbSweepY is absorbSweep along the Y axis for vertical UI layouts.
func absorbSweepY(rs []Rect, slack float64) []Rect {
	if !sortedByY(rs) {
		slices.SortFunc(rs, func(a, b Rect) int { return cmp.Compare(a.Origin.Y, b.Origin.Y) })
	}
	for {
		anyMerged := false
		n := len(rs)
		for i := 0; i < n; i++ {
			if rs[i].Size.W <= 0 {
				continue
			}
			ax0 := rs[i].Origin.X
			ay0 := rs[i].Origin.Y
			ax1 := ax0 + rs[i].Size.W
			ay1 := ay0 + rs[i].Size.H
			rx0 := ax0 - slack
			rx1 := ax1 + slack
			ry1 := ay1 + slack
			for j := i + 1; j < n; j++ {
				oy0 := rs[j].Origin.Y
				if oy0 >= ry1 {
					break
				}
				ow := rs[j].Size.W
				if ow <= 0 {
					continue
				}
				ox0 := rs[j].Origin.X
				ox1 := ox0 + ow
				if !(rx0 < ox1 && ox0 < rx1) {
					continue
				}
				oy1 := oy0 + rs[j].Size.H
				if oy1 > ay1 {
					ay1 = oy1
					ry1 = ay1 + slack
				}
				if ox0 < ax0 {
					ax0 = ox0
					rx0 = ax0 - slack
				}
				if ox1 > ax1 {
					ax1 = ox1
					rx1 = ax1 + slack
				}
				rs[j].Size.W = 0
				anyMerged = true
			}
			rs[i].Origin.X = ax0
			rs[i].Size.W = ax1 - ax0
			rs[i].Size.H = ay1 - ay0
		}
		if !anyMerged {
			return rs
		}
		k := 0
		for i := 0; i < n; i++ {
			if rs[i].Size.W > 0 {
				rs[k] = rs[i]
				k++
			}
		}
		rs = rs[:k]
		if len(rs) <= sweepThreshold {
			return absorbFrom(rs, 0, slack)
		}
	}
}

// absorbSweep merges every pair of rects in rs within slack using an in-place
// sort-and-sweep along the better-separated axis (X or Y), repeating while any
// bounding box grows. Requires slack >= 0 and non-empty rects.
func absorbSweep(rs []Rect, slack float64) []Rect {
	if preferYSweep(rs) {
		return absorbSweepY(rs, slack)
	}
	if !sortedByX(rs) {
		slices.SortFunc(rs, func(a, b Rect) int { return cmp.Compare(a.Origin.X, b.Origin.X) })
	}
	for {
		anyMerged := false
		n := len(rs)
		for i := 0; i < n; i++ {
			if rs[i].Size.W <= 0 {
				continue
			}
			ax0 := rs[i].Origin.X
			ay0 := rs[i].Origin.Y
			ax1 := ax0 + rs[i].Size.W
			ay1 := ay0 + rs[i].Size.H
			rx1 := ax1 + slack
			ry0 := ay0 - slack
			ry1 := ay1 + slack
			for j := i + 1; j < n; j++ {
				ox0 := rs[j].Origin.X
				if ox0 >= rx1 {
					break
				}
				ow := rs[j].Size.W
				if ow <= 0 {
					continue
				}
				oy0 := rs[j].Origin.Y
				oy1 := oy0 + rs[j].Size.H
				if !(ry0 < oy1 && oy0 < ry1) {
					continue
				}
				ox1 := ox0 + ow
				if ox1 > ax1 {
					ax1 = ox1
					rx1 = ax1 + slack
				}
				if oy0 < ay0 {
					ay0 = oy0
					ry0 = ay0 - slack
				}
				if oy1 > ay1 {
					ay1 = oy1
					ry1 = ay1 + slack
				}
				rs[j].Size.W = 0
				anyMerged = true
			}
			rs[i].Origin.Y = ay0
			rs[i].Size.W = ax1 - ax0
			rs[i].Size.H = ay1 - ay0
		}
		if !anyMerged {
			return rs
		}
		// Compact surviving rects; order by Origin.X is preserved because
		// ax0 never decreases.
		k := 0
		for i := 0; i < n; i++ {
			if rs[i].Size.W > 0 {
				rs[k] = rs[i]
				k++
			}
		}
		rs = rs[:k]
		if len(rs) <= sweepThreshold {
			return absorbFrom(rs, 0, slack)
		}
	}
}

// absorb merges into (*out)[i] every region within slack of it, looking
// again at all of them whenever it grows, and reports whether it took any.
func absorb(out *[]Rect, i int, slack float64) bool {
	rs := *out
	took := false
	cx0 := rs[i].Origin.X
	cy0 := rs[i].Origin.Y
	cx1 := cx0 + rs[i].Size.W
	cy1 := cy0 + rs[i].Size.H
	rx0, ry0, rx1, ry1 := cx0-slack, cy0-slack, cx1+slack, cy1+slack
	if rx0 >= rx1 || ry0 >= ry1 {
		return false
	}
	for j := 0; j < len(rs); {
		if j == i {
			j++
			continue
		}
		ox0 := rs[j].Origin.X
		oy0 := rs[j].Origin.Y
		ox1 := ox0 + rs[j].Size.W
		oy1 := oy0 + rs[j].Size.H
		if !(rx0 < ox1 && ox0 < rx1 && ry0 < oy1 && oy0 < ry1) {
			j++
			continue
		}
		grew := ox0 < cx0 || oy0 < cy0 || ox1 > cx1 || oy1 > cy1
		if ox0 < cx0 {
			cx0 = ox0
		}
		if oy0 < cy0 {
			cy0 = oy0
		}
		if ox1 > cx1 {
			cx1 = ox1
		}
		if oy1 > cy1 {
			cy1 = oy1
		}
		last := len(rs) - 1
		rs[j] = rs[last]
		rs = rs[:last]
		if i == last {
			i = j
		}
		took = true
		if grew {
			rx0, ry0, rx1, ry1 = cx0-slack, cy0-slack, cx1+slack, cy1+slack
			j = 0
		}
	}
	if took {
		rs[i] = Rect{Origin: Point{X: cx0, Y: cy0}, Size: Size{W: cx1 - cx0, H: cy1 - cy0}}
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

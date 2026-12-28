package record

import "math"

const kdLeafSize = 8

// kdPoint is a 32-byte pointer-free point entry stored contiguously by leaf.
type kdPoint struct {
	c   [3]float64
	idx int32
	_   int32
}

// kdNode is a 24-byte pointer-free node in a flat-arena 3D Oklab KD-tree.
// Internal nodes have count == 0 and split along axis at splitVal into
// children [left, right]. Leaf nodes have count > 0 and index points[left:right].
// For <= 256 palette centers, points (<= 8 KiB) + nodes (<= 1.5 KiB) fit
// comfortably inside L1d cache.
type kdNode struct {
	splitVal float64
	left     int32
	right    int32
	count    int16
	axis     uint8
	_        [5]byte
}

type kdStackEntry struct {
	node   int32
	diffSq float64
}

// kdTree is a pointer-free flat-arena 3D Oklab KD-tree over palette centers.
// Queries return exact nearest neighbors with identical smaller-index
// tie-breaking to a linear scan over centers.
type kdTree struct {
	nodes  []kdNode
	points []kdPoint
}

func (t *kdTree) build(centers [][3]float64) {
	n := len(centers)
	if cap(t.points) < n {
		t.points = make([]kdPoint, n)
	} else {
		t.points = t.points[:n]
	}
	maxNodes := max(2*((n+kdLeafSize-1)/kdLeafSize)+1, 1)
	if cap(t.nodes) < maxNodes {
		t.nodes = make([]kdNode, 0, maxNodes)
	} else {
		t.nodes = t.nodes[:0]
	}
	if n == 0 {
		return
	}
	for i, c := range centers {
		t.points[i] = kdPoint{c: c, idx: int32(i)}
	}
	t.buildNode(0, n)
}

func (t *kdTree) buildNode(lo, hi int) int32 {
	id := int32(len(t.nodes))
	if hi-lo <= kdLeafSize {
		t.nodes = append(t.nodes, kdNode{
			left:  int32(lo),
			right: int32(hi),
			count: int16(hi - lo),
		})
		return id
	}
	pts := t.points[lo:hi]
	minC, maxC := pts[0].c, pts[0].c
	for i := 1; i < len(pts); i++ {
		c := pts[i].c
		if c[0] < minC[0] {
			minC[0] = c[0]
		} else if c[0] > maxC[0] {
			maxC[0] = c[0]
		}
		if c[1] < minC[1] {
			minC[1] = c[1]
		} else if c[1] > maxC[1] {
			maxC[1] = c[1]
		}
		if c[2] < minC[2] {
			minC[2] = c[2]
		} else if c[2] > maxC[2] {
			maxC[2] = c[2]
		}
	}
	axis := uint8(0)
	spread := maxC[0] - minC[0]
	if s1 := maxC[1] - minC[1]; s1 > spread {
		axis, spread = 1, s1
	}
	if s2 := maxC[2] - minC[2]; s2 > spread {
		axis = 2
	}
	midOff := len(pts) / 2
	nthElement(pts, midOff, axis)
	mid := lo + midOff
	splitVal := t.points[mid].c[axis]

	t.nodes = append(t.nodes, kdNode{
		splitVal: splitVal,
		axis:     axis,
	})
	left := t.buildNode(lo, mid)
	right := t.buildNode(mid, hi)
	t.nodes[id].left = left
	t.nodes[id].right = right
	return id
}

// nthElement partitions items around index k along axis using deterministic
// 3-way quickselect so items[:k] <= items[k] <= items[k+1:] along axis.
func nthElement(items []kdPoint, k int, axis uint8) {
	lo, hi := 0, len(items)-1
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		a, b, c := items[lo].c[axis], items[mid].c[axis], items[hi].c[axis]
		var pivot float64
		if (a <= b && b <= c) || (c <= b && b <= a) {
			pivot = b
		} else if (b <= a && a <= c) || (c <= a && a <= b) {
			pivot = a
		} else {
			pivot = c
		}
		lt, i, gt := lo, lo, hi
		for i <= gt {
			v := items[i].c[axis]
			if v < pivot {
				items[lt], items[i] = items[i], items[lt]
				lt++
				i++
			} else if v > pivot {
				items[i], items[gt] = items[gt], items[i]
				gt--
			} else {
				i++
			}
		}
		if k < lt {
			hi = lt - 1
		} else if k > gt {
			lo = gt + 1
		} else {
			return
		}
	}
}

// nearest returns the index of the closest center to c (breaking ties by
// smaller center index) and its squared Oklab distance.
func (t *kdTree) nearest(c [3]float64) (int, float64) {
	nodes := t.nodes
	if len(nodes) == 0 {
		return 0, 0
	}
	points := t.points
	c0, c1, c2 := c[0], c[1], c[2]
	bestIdx := math.MaxInt
	bestDist := math.Inf(1)

	var stack [64]kdStackEntry
	sp := 0
	cur := int32(0)

	for {
		for {
			n := &nodes[cur]
			if n.count > 0 {
				for _, p := range points[n.left:n.right] {
					d0 := p.c[0] - c0
					d1 := p.c[1] - c1
					d2 := p.c[2] - c2
					d := d0*d0 + d1*d1 + d2*d2
					if d < bestDist || (d == bestDist && int(p.idx) < bestIdx) {
						bestDist = d
						bestIdx = int(p.idx)
					}
				}
				break
			}
			var diff float64
			switch n.axis {
			case 0:
				diff = c0 - n.splitVal
			case 1:
				diff = c1 - n.splitVal
			default:
				diff = c2 - n.splitVal
			}
			diffSq := diff * diff
			var near, far int32
			if diff <= 0 {
				near, far = n.left, n.right
			} else {
				near, far = n.right, n.left
			}
			if diffSq <= bestDist {
				stack[sp] = kdStackEntry{node: far, diffSq: diffSq}
				sp++
			}
			cur = near
		}
		cur = -1
		for sp > 0 {
			sp--
			if stack[sp].diffSq <= bestDist {
				cur = stack[sp].node
				break
			}
		}
		if cur < 0 {
			return bestIdx, bestDist
		}
	}
}

// nearest2 returns the closest center index (breaking ties by smaller center
// index), its squared distance, and the squared distance to the second-closest
// center (or +Inf when the tree has fewer than 2 centers).
func (t *kdTree) nearest2(c [3]float64) (bestIdx int, bestDist, secondDist float64) {
	nodes := t.nodes
	if len(nodes) == 0 {
		return 0, 0, math.Inf(1)
	}
	points := t.points
	c0, c1, c2 := c[0], c[1], c[2]
	bestIdx = math.MaxInt
	bestDist = math.Inf(1)
	secondDist = math.Inf(1)

	var stack [64]kdStackEntry
	sp := 0
	cur := int32(0)

	for {
		for {
			n := &nodes[cur]
			if n.count > 0 {
				for _, p := range points[n.left:n.right] {
					d0 := p.c[0] - c0
					d1 := p.c[1] - c1
					d2 := p.c[2] - c2
					d := d0*d0 + d1*d1 + d2*d2
					if d < bestDist || (d == bestDist && int(p.idx) < bestIdx) {
						if bestIdx != math.MaxInt {
							secondDist = bestDist
						}
						bestDist = d
						bestIdx = int(p.idx)
					} else if d < secondDist {
						secondDist = d
					}
				}
				break
			}
			var diff float64
			switch n.axis {
			case 0:
				diff = c0 - n.splitVal
			case 1:
				diff = c1 - n.splitVal
			default:
				diff = c2 - n.splitVal
			}
			diffSq := diff * diff
			var near, far int32
			if diff <= 0 {
				near, far = n.left, n.right
			} else {
				near, far = n.right, n.left
			}
			if diffSq <= secondDist {
				stack[sp] = kdStackEntry{node: far, diffSq: diffSq}
				sp++
			}
			cur = near
		}
		cur = -1
		for sp > 0 {
			sp--
			if stack[sp].diffSq <= secondDist {
				cur = stack[sp].node
				break
			}
		}
		if cur < 0 {
			return bestIdx, bestDist, secondDist
		}
	}
}

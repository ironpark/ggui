package chart

import (
	"math"

	"github.com/ironpark/ggui"
)

const (
	m4LeafShift = 3 // 8 leaves per Level-1 summary node (matches bvh.OrderedIndex)
	m4LeafSize  = 1 << m4LeafShift
	m4FanShift  = 2 // 4 children per Level-2+ internal node
	m4Fanout    = 1 << m4FanShift
	m4MaxLevels = 16 // supports > 2 billion points without dynamic stack

	m4HasValid   uint8 = 1 << 0
	m4HasInvalid uint8 = 1 << 1
	m4Slow       uint8 = 1 << 2 // set if any leaf has NaN Y or non-finite/huge X
)

// m4Node summarizes a contiguous range of points with exact tie-breaking
// (smallest index wins on equal minY/maxY) and validity/X-range homogeneity
// flags. Pointer-free (48 bytes) so []m4Node lives in GC noscan memory.
type m4Node struct {
	minY   float64
	maxY   float64
	minX   float64
	maxX   float64
	minIdx uint32
	maxIdx uint32
	flags  uint8
}

func mergeM4(a, b m4Node) m4Node {
	out := a
	if b.minY < out.minY {
		out.minY = b.minY
		out.minIdx = b.minIdx
	}
	if b.maxY > out.maxY {
		out.maxY = b.maxY
		out.maxIdx = b.maxIdx
	}
	if b.minX < out.minX {
		out.minX = b.minX
	}
	if b.maxX > out.maxX {
		out.maxX = b.maxX
	}
	out.flags |= b.flags
	return out
}

// m4Tree is a flat, pointer-free, bottom-up 4-wide Min-Max M4 segment tree
// over a series' points and validity flags. Built once in O(N) per data
// revision and queried in O(buckets * log4(N/buckets)) with zero allocations
// on resize.
type m4Tree struct {
	nodes  []m4Node // internal levels 1..levels-1; level 0 is the caller's points/valid slices
	off    [m4MaxLevels]int32
	cnt    [m4MaxLevels]int32
	n      int32
	levels int32
}

// build constructs the flat 4-wide hierarchy over points and valid in O(N)
// time, reusing the backing slice across revisions.
func (t *m4Tree) build(points []ggui.Point, valid []bool) {
	n := len(points)
	t.n = int32(n)
	if n == 0 {
		t.levels = 0
		t.nodes = t.nodes[:0]
		return
	}

	t.off[0] = 0
	t.cnt[0] = int32(n)
	total := 0
	lvl := 1
	c := (n + m4LeafSize - 1) >> m4LeafShift
	for {
		t.off[lvl] = int32(total)
		t.cnt[lvl] = int32(c)
		total += c
		lvl++
		if c == 1 {
			break
		}
		c = (c + m4Fanout - 1) >> m4FanShift
	}
	t.levels = int32(lvl)

	if cap(t.nodes) < total {
		t.nodes = make([]m4Node, total)
	} else {
		t.nodes = t.nodes[:total]
	}

	nodes := t.nodes
	full := n >> m4LeafShift
	for k := range full {
		base := k << m4LeafShift
		pts := points[base : base+m4LeafSize : base+m4LeafSize]
		val := valid[base : base+m4LeafSize : base+m4LeafSize]

		p0 := pts[0]
		nd := m4Node{
			minY:   p0.Y,
			maxY:   p0.Y,
			minX:   p0.X,
			maxX:   p0.X,
			minIdx: uint32(base),
			maxIdx: uint32(base),
		}
		if val[0] {
			nd.flags = m4HasValid
		} else {
			nd.flags = m4HasInvalid
		}
		if !finite(p0.X) || math.Abs(p0.X) > 1e12 || math.IsNaN(p0.Y) {
			nd.flags |= m4Slow
		}
		for j := 1; j < m4LeafSize; j++ {
			p := pts[j]
			if p.Y < nd.minY {
				nd.minY = p.Y
				nd.minIdx = uint32(base + j)
			}
			if p.Y > nd.maxY {
				nd.maxY = p.Y
				nd.maxIdx = uint32(base + j)
			}
			if p.X < nd.minX {
				nd.minX = p.X
			}
			if p.X > nd.maxX {
				nd.maxX = p.X
			}
			if val[j] {
				nd.flags |= m4HasValid
			} else {
				nd.flags |= m4HasInvalid
			}
			if !finite(p.X) || math.Abs(p.X) > 1e12 || math.IsNaN(p.Y) {
				nd.flags |= m4Slow
			}
		}
		nodes[k] = nd
	}
	if remStart := full << m4LeafShift; remStart < n {
		p0 := points[remStart]
		nd := m4Node{
			minY:   p0.Y,
			maxY:   p0.Y,
			minX:   p0.X,
			maxX:   p0.X,
			minIdx: uint32(remStart),
			maxIdx: uint32(remStart),
		}
		if valid[remStart] {
			nd.flags = m4HasValid
		} else {
			nd.flags = m4HasInvalid
		}
		if !finite(p0.X) || math.Abs(p0.X) > 1e12 || math.IsNaN(p0.Y) {
			nd.flags |= m4Slow
		}
		for i := remStart + 1; i < n; i++ {
			p := points[i]
			if p.Y < nd.minY {
				nd.minY = p.Y
				nd.minIdx = uint32(i)
			}
			if p.Y > nd.maxY {
				nd.maxY = p.Y
				nd.maxIdx = uint32(i)
			}
			if p.X < nd.minX {
				nd.minX = p.X
			}
			if p.X > nd.maxX {
				nd.maxX = p.X
			}
			if valid[i] {
				nd.flags |= m4HasValid
			} else {
				nd.flags |= m4HasInvalid
			}
			if !finite(p.X) || math.Abs(p.X) > 1e12 || math.IsNaN(p.Y) {
				nd.flags |= m4Slow
			}
		}
		nodes[full] = nd
	}

	// Level 1 -> Level 2 -> ... -> Root: 4-wide pairwise reduction.
	for l := 2; l < lvl; l++ {
		srcOff := int(t.off[l-1])
		srcCnt := int(t.cnt[l-1])
		dstOff := int(t.off[l])
		full4 := srcCnt >> m4FanShift
		for k := range full4 {
			base := srcOff + k<<m4FanShift
			s := nodes[base : base+m4Fanout : base+m4Fanout]
			nodes[dstOff+k] = mergeM4(mergeM4(s[0], s[1]), mergeM4(s[2], s[3]))
		}
		if remStart := full4 << m4FanShift; remStart < srcCnt {
			acc := nodes[srcOff+remStart]
			for i := remStart + 1; i < srcCnt; i++ {
				acc = mergeM4(acc, nodes[srcOff+i])
			}
			nodes[dstOff+full4] = acc
		}
	}
}

// samplesInto produces the exact same M4 downsampled index sequence as
// chartSamplesInto (preserving first, min, max, last per contiguous
// (pixel-bucket, validity) run with identical tie-breaking), but strides over
// homogeneous blocks in O(log4(run_len)) with zero allocations.
func (t *m4Tree) samplesInto(dst []int, points []ggui.Point, valid []bool, width int) []int {
	n := len(points)
	if n <= width*4 {
		dst = resizeSlice(dst, n)
		for i := range dst {
			dst[i] = i
		}
		return dst
	}
	wantCap := width*4 + 2
	if cap(dst) < wantCap {
		dst = make([]int, 0, wantCap)
	} else {
		dst = dst[:0]
	}
	fw := float64(width)
	nodes := t.nodes
	levels := int(t.levels)

	for start := 0; start < n; {
		bucket := int(points[start].X * fw)
		v0 := valid[start]
		wantFlag := m4HasInvalid
		if v0 {
			wantFlag = m4HasValid
		}
		minY, maxY := points[start].Y, points[start].Y
		minIdx, maxIdx := start, start
		cur := start + 1

		// 1. Align cur up to the next 8-leaf boundary via scalar checks.
		remEnd := min((cur+m4LeafSize-1)&^(m4LeafSize-1), n)
		for cur < remEnd && valid[cur] == v0 && int(points[cur].X*fw) == bucket {
			y := points[cur].Y
			if y < minY {
				minY = y
				minIdx = cur
			}
			if y > maxY {
				maxY = y
				maxIdx = cur
			}
			cur++
		}

		// 2. Stride across full homogeneous 4-wide internal blocks.
		if cur == remEnd && cur < n && levels > 1 {
			l := 1
			canClimb := true
			for cur < n && l >= 1 {
				shift := uint(m4LeafShift + m4FanShift*(l-1))
				var nd *m4Node
				if canClimb {
					for l+1 < levels {
						pShift := shift + m4FanShift
						if cur&((1<<pShift)-1) != 0 {
							break
						}
						pNode := &nodes[int(t.off[l+1])+(cur>>pShift)]
						if pNode.flags == wantFlag && int(pNode.minX*fw) == bucket && int(pNode.maxX*fw) == bucket {
							l++
							shift = pShift
							nd = pNode
						} else {
							break
						}
					}
				}
				if nd == nil {
					cand := &nodes[int(t.off[l])+(cur>>shift)]
					if cand.flags == wantFlag && int(cand.minX*fw) == bucket && int(cand.maxX*fw) == bucket {
						nd = cand
					}
				}
				if nd != nil {
					if nd.minY < minY {
						minY = nd.minY
						minIdx = int(nd.minIdx)
					}
					if nd.maxY > maxY {
						maxY = nd.maxY
						maxIdx = int(nd.maxIdx)
					}
					cur = min(cur+(1<<shift), n)
					canClimb = true
				} else {
					l--
					canClimb = false
				}
			}

			// 3. Finish any trailing matching leaves in the final partial block.
			for cur < n && valid[cur] == v0 && int(points[cur].X*fw) == bucket {
				y := points[cur].Y
				if y < minY {
					minY = y
					minIdx = cur
				}
				if y > maxY {
					maxY = y
					maxIdx = cur
				}
				cur++
			}
		}

		early, late := min(minIdx, maxIdx), max(minIdx, maxIdx)
		last := -1
		for _, i := range [4]int{start, early, late, cur - 1} {
			if i != last {
				dst = append(dst, i)
				last = i
			}
		}
		start = cur
	}
	return dst
}

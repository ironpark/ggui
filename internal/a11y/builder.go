package a11y

import "slices"

// Source is the next tree as Builder.Build reads it: its nodes in paint
// order, each one's parent, and a way to tell whether a node of the tree
// before is still right.
type Source interface {
	// Len is the number of nodes.
	Len() int
	// Parent is the index of node i's parent, below i, or -1 for a root.
	Parent(i int) int
	// Same reports whether old already says everything node i would: every
	// field but Parent and Children, which Build compares itself.
	Same(i int, old *SemNode) bool
	// Fill writes node i into dst, which is zero. Build sets Parent and
	// Children afterwards. Nothing dst holds may be written again once Fill
	// returns: the tree is published to other goroutines.
	Fill(i int, dst *SemNode)
}

// Builder publishes trees that share every unchanged page of nodes with
// the tree before, so a frame that changed little allocates little. It
// keeps scratch from one build to the next and is for one goroutine; the
// trees it returns are frozen and are for any.
type Builder struct {
	parents []int // node i's parent, as src.Parent gave it
	start   []int // node i's children are kids[start[i]:start[i+1]]
	next    []int // where the next child of node i goes in kids
	kids    []int
	roots   []int
}

// Build assembles the tree src describes, focused naming the focused node
// or -1. Every page of prev whose nodes src calls Same, and whose links are
// unchanged, is shared rather than copied; when that is every page, and
// the roots and focus are unchanged too, Build returns prev itself. Pages
// are never written once a tree holding them has been returned, so prev
// and every tree before it stay exactly as they were.
func (b *Builder) Build(prev *SemTree, src Source, focused int) *SemTree {
	n := src.Len()
	if n == 0 && focused == -1 {
		return emptySemTree
	}
	if prev != nil && prev.n == n {
		if t, ok := b.buildSameTopology(prev, src, n, focused); ok {
			return t
		}
	}
	b.link(src, n)
	np := (n + pageMask) >> pageShift
	// pages is made only at the first page that differs from prev's, so
	// an unchanged frame allocates nothing.
	var pages [][]SemNode
	for k := range np {
		lo, hi := k<<pageShift, min(n, (k+1)<<pageShift)
		var oldPage []SemNode
		firstDiff, sameAtDiff := 0, false
		if prev != nil && k < len(prev.pages) {
			oldPage = prev.pages[k]
			if len(oldPage) == hi-lo {
				firstDiff, sameAtDiff = b.samePage(oldPage, src, lo)
				if firstDiff == len(oldPage) {
					if pages != nil {
						pages[k] = oldPage
					}
					continue
				}
			}
		}
		if pages == nil {
			pages = b.sharePages(prev, np, k)
		}
		pages[k] = b.page(src, k, hi, oldPage, firstDiff, sameAtDiff)
	}
	sameRoots := prev != nil && slices.Equal(prev.roots, b.roots)
	if pages == nil {
		if sameRoots && prev.n == n && prev.focused == focused {
			return prev
		}
		pages = b.sharePages(prev, np, np)
	}
	t := &SemTree{n: n, focused: focused, pages: pages}
	if sameRoots {
		t.roots = prev.roots
	} else if len(b.roots) > 0 {
		t.roots = slices.Clone(b.roots)
	}
	return t
}

// sharePages makes the page table of np pages, sharing prev's first
// upto.
func (b *Builder) sharePages(prev *SemTree, np, upto int) [][]SemNode {
	pages := make([][]SemNode, np)
	if prev != nil {
		copy(pages, prev.pages[:upto])
	}
	return pages
}

// buildSameTopology verifies in a single pass over prev.pages that every node
// kept the same Parent index (which implies identical Parent, Children, and
// roots) while simultaneously locating pages whose payload changed. If any
// parent differs it returns (nil, false) so Build falls back to b.link.
func (b *Builder) buildSameTopology(prev *SemTree, src Source, n, focused int) (*SemTree, bool) {
	type dirtyPage struct {
		k         int
		firstDiff int
	}
	var dirtyBuf [16]dirtyPage
	dirty := dirtyBuf[:0]
	for k, oldPage := range prev.pages {
		lo := k << pageShift
		firstDiff := -1
		for j := range oldPage {
			i := lo + j
			if src.Parent(i) != oldPage[j].Parent {
				return nil, false
			}
			if firstDiff < 0 && !src.Same(i, &oldPage[j]) {
				firstDiff = j
			}
		}
		if firstDiff >= 0 {
			dirty = append(dirty, dirtyPage{k: k, firstDiff: firstDiff})
		}
	}
	if len(dirty) == 0 {
		if prev.focused == focused {
			return prev, true
		}
		pages := b.sharePages(prev, len(prev.pages), len(prev.pages))
		return &SemTree{n: n, focused: focused, pages: pages, roots: prev.roots}, true
	}
	pages := b.sharePages(prev, len(prev.pages), len(prev.pages))
	for _, d := range dirty {
		oldPage := prev.pages[d.k]
		lo := d.k << pageShift
		page := make([]SemNode, len(oldPage))
		copy(page[:d.firstDiff], oldPage[:d.firstDiff])
		for j := d.firstDiff; j < len(oldPage); j++ {
			i := lo + j
			if j > d.firstDiff && src.Same(i, &oldPage[j]) {
				page[j] = oldPage[j]
				continue
			}
			dst := &page[j]
			src.Fill(i, dst)
			if len(dst.Runs) > 0 {
				dst.indexRuns()
			}
			dst.Parent = oldPage[j].Parent
			dst.Children = oldPage[j].Children
		}
		pages[d.k] = page
	}
	return &SemTree{n: n, focused: focused, pages: pages, roots: prev.roots}, true
}

// link records every node's parent, counts and lists its children, in
// paint order, and the roots, into the builder's scratch.
func (b *Builder) link(src Source, n int) {
	b.parents = slices.Grow(b.parents[:0], n)[:n]
	b.start = slices.Grow(b.start[:0], n+1)[:n+1]
	clear(b.start)
	b.roots = b.roots[:0]
	for i := range n {
		p := src.Parent(i)
		b.parents[i] = p
		if p >= 0 {
			b.start[p+1]++
		} else {
			b.roots = append(b.roots, i)
		}
	}
	for i := range n {
		b.start[i+1] += b.start[i]
	}
	b.next = append(b.next[:0], b.start[:n]...)
	b.kids = slices.Grow(b.kids[:0], b.start[n])[:b.start[n]]
	for i, p := range b.parents {
		if p >= 0 {
			b.kids[b.next[p]] = i
			b.next[p]++
		}
	}
}

// samePage returns the index of the first node in page (from lo) that differs
// from src, or len(page) when every node and its links match. sameAtDiff
// reports whether src.Same already succeeded for firstDiff (meaning only
// Parent or Children differed, so its immutable payload can still be reused).
func (b *Builder) samePage(page []SemNode, src Source, lo int) (firstDiff int, sameAtDiff bool) {
	for j := range page {
		i, old := lo+j, &page[j]
		if old.Parent != b.parents[i] || !slices.Equal(old.Children, b.kids[b.start[i]:b.start[i+1]]) {
			return j, src.Same(i, old)
		}
		if !src.Same(i, old) {
			return j, false
		}
	}
	return len(page), true
}

// page makes a fresh page of nodes lo to hi, reusing immutable fields and
// unchanged Children slices from oldPage so src.Fill, indexRuns, and child
// slice allocations only happen for nodes that actually changed.
func (b *Builder) page(src Source, k, hi int, oldPage []SemNode, firstDiff int, sameAtDiff bool) []SemNode {
	lo := k << pageShift
	count := hi - lo
	page := make([]SemNode, count)

	// Determine per node whether oldPage[j].Children is identical (already
	// frozen and immutable) so a large unchanged parent such as a 10,000-row
	// RoleList on Page 0 does not re-clone its Children slice when a sibling
	// on the same page changes.
	var reuseKids uint64
	needKids := 0
	for j := range count {
		i := lo + j
		s, e := b.start[i], b.start[i+1]
		if e == s {
			continue
		}
		if j < len(oldPage) && (j < firstDiff || slices.Equal(oldPage[j].Children, b.kids[s:e])) {
			reuseKids |= uint64(1) << j
		} else {
			needKids += e - s
		}
	}

	var kids []int
	if needKids > 0 {
		kids = make([]int, needKids)
	}
	at := 0
	for j := range count {
		i, n := lo+j, &page[j]
		reuse := false
		if j < len(oldPage) {
			if j < firstDiff {
				reuse = true
			} else if j == firstDiff {
				reuse = sameAtDiff
			} else {
				reuse = src.Same(i, &oldPage[j])
			}
		}
		if reuse {
			*n = oldPage[j]
		} else {
			src.Fill(i, n)
			if len(n.Runs) > 0 {
				n.indexRuns()
			}
		}
		n.Parent = b.parents[i]
		s, e := b.start[i], b.start[i+1]
		if e == s {
			n.Children = nil
		} else if reuseKids&(uint64(1)<<j) != 0 {
			n.Children = oldPage[j].Children
		} else {
			m := e - s
			copy(kids[at:at+m], b.kids[s:e])
			n.Children = kids[at : at+m : at+m]
			at += m
		}
	}
	return page
}

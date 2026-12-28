package router

import (
	"slices"
	"strings"
)

const staticMapThreshold = 16

type staticEdge struct {
	text  string
	child int32
}

// trieNode is one node in a compiled flat-arena segment radix trie.
type trieNode struct {
	statics     []staticEdge     // sorted by text after finalize
	staticIndex map[string]int32 // non-nil when len(statics) > staticMapThreshold
	paramChild  int32            // -1 if none
	catchAll    *route
	leaf        *route
	notFound    *route
	hasLeaf     bool
	hasNotFound bool
}

// routeTrie stores all compiled leaf and NotFound routes in a flat arena
// for O(D) greedy-priority DFS matching with zero allocations during traversal.
type routeTrie struct {
	nodes []trieNode
}

func newRouteTrie() routeTrie {
	return routeTrie{
		nodes: []trieNode{{paramChild: -1}},
	}
}

func (t *routeTrie) addNode() int32 {
	idx := int32(len(t.nodes))
	t.nodes = append(t.nodes, trieNode{paramChild: -1})
	return idx
}

func (t *routeTrie) findOrAddStatic(nodeIdx int32, text string) int32 {
	n := &t.nodes[nodeIdx]
	if n.staticIndex != nil {
		if child, ok := n.staticIndex[text]; ok {
			return child
		}
	} else {
		for i := range n.statics {
			if n.statics[i].text == text {
				return n.statics[i].child
			}
		}
	}
	child := t.addNode()
	n = &t.nodes[nodeIdx]
	n.statics = append(n.statics, staticEdge{text: text, child: child})
	if n.staticIndex != nil {
		n.staticIndex[text] = child
	} else if len(n.statics) > staticMapThreshold {
		idx := make(map[string]int32, len(n.statics)*2)
		for _, e := range n.statics {
			idx[e.text] = e.child
		}
		n.staticIndex = idx
	}
	return child
}

func (t *routeTrie) findOrAddParam(nodeIdx int32) int32 {
	if child := t.nodes[nodeIdx].paramChild; child >= 0 {
		return child
	}
	child := t.addNode()
	t.nodes[nodeIdx].paramChild = child
	return child
}

func (t *routeTrie) insertLeaf(rt *route) {
	cur := int32(0)
	t.nodes[cur].hasLeaf = true
	for _, s := range rt.pattern {
		switch s.kind {
		case segStatic:
			cur = t.findOrAddStatic(cur, s.text)
			t.nodes[cur].hasLeaf = true
		case segParam:
			cur = t.findOrAddParam(cur)
			t.nodes[cur].hasLeaf = true
		case segCatchAll:
			t.nodes[cur].catchAll = rt
			return
		}
	}
	t.nodes[cur].leaf = rt
}

func (t *routeTrie) insertNotFound(rt *route) {
	cur := int32(0)
	t.nodes[cur].hasNotFound = true
	for _, s := range rt.pattern {
		switch s.kind {
		case segStatic:
			cur = t.findOrAddStatic(cur, s.text)
			t.nodes[cur].hasNotFound = true
		case segParam:
			cur = t.findOrAddParam(cur)
			t.nodes[cur].hasNotFound = true
		}
	}
	n := &t.nodes[cur]
	if n.notFound == nil || len(rt.layouts) > len(n.notFound.layouts) {
		n.notFound = rt
	}
}

func (t *routeTrie) finalize() {
	for i := range t.nodes {
		edges := t.nodes[i].statics
		if len(edges) > 1 {
			slices.SortFunc(edges, func(a, b staticEdge) int {
				return strings.Compare(a.text, b.text)
			})
		}
	}
}

func (n *trieNode) findStatic(seg string) int32 {
	if n.staticIndex != nil {
		if child, ok := n.staticIndex[seg]; ok {
			return child
		}
		return -1
	}
	edges := n.statics
	if len(edges) <= 4 {
		for i := range edges {
			if edges[i].text == seg {
				return edges[i].child
			}
		}
		return -1
	}
	lo, hi := 0, len(edges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if edges[mid].text < seg {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(edges) && edges[lo].text == seg {
		return edges[lo].child
	}
	return -1
}

// matchLeaf finds the most specific page or redirect for path using greedy
// priority DFS (static -> :param -> *catchall). Parameters are extracted only
// once for the winning route.
func (t *routeTrie) matchLeaf(path []string) (*route, map[string]string) {
	if len(t.nodes) == 0 || !t.nodes[0].hasLeaf {
		return nil, nil
	}
	rt := t.searchLeaf(0, path, 0)
	if rt == nil {
		return nil, nil
	}
	return rt, extractParams(rt, path)
}

func (t *routeTrie) searchLeaf(nodeIdx int32, path []string, depth int) *route {
	n := &t.nodes[nodeIdx]
	if depth == len(path) {
		return n.leaf
	}
	s := path[depth]
	if child := n.findStatic(s); child >= 0 && t.nodes[child].hasLeaf {
		if rt := t.searchLeaf(child, path, depth+1); rt != nil {
			return rt
		}
	}
	if n.paramChild >= 0 && t.nodes[n.paramChild].hasLeaf && s != "" && strings.IndexByte(s, '/') < 0 {
		if rt := t.searchLeaf(n.paramChild, path, depth+1); rt != nil {
			return rt
		}
	}
	if n.catchAll != nil && validCatchAll(path[depth:]) {
		return n.catchAll
	}
	return nil
}

// matchNotFound finds the most specific section NotFound matching a prefix of
// path via deepest-first priority DFS (static -> :param -> self).
func (t *routeTrie) matchNotFound(path []string) (*route, map[string]string) {
	if len(t.nodes) == 0 || !t.nodes[0].hasNotFound {
		return nil, nil
	}
	rt := t.searchNotFound(0, path, 0)
	if rt == nil {
		return nil, nil
	}
	return rt, extractParams(rt, path)
}

func (t *routeTrie) searchNotFound(nodeIdx int32, path []string, depth int) *route {
	n := &t.nodes[nodeIdx]
	if depth < len(path) {
		s := path[depth]
		if child := n.findStatic(s); child >= 0 && t.nodes[child].hasNotFound {
			if rt := t.searchNotFound(child, path, depth+1); rt != nil {
				return rt
			}
		}
		if n.paramChild >= 0 && t.nodes[n.paramChild].hasNotFound && s != "" && strings.IndexByte(s, '/') < 0 {
			if rt := t.searchNotFound(n.paramChild, path, depth+1); rt != nil {
				return rt
			}
		}
	}
	return n.notFound
}

func validCatchAll(rest []string) bool {
	for _, v := range rest {
		if strings.IndexByte(v, '/') >= 0 {
			return false
		}
	}
	return true
}

func countParams(p []seg) int {
	n := 0
	for _, s := range p {
		if s.kind != segStatic {
			n++
		}
	}
	return n
}

func extractParams(rt *route, path []string) map[string]string {
	if rt.paramCount == 0 {
		return nil
	}
	params := make(map[string]string, rt.paramCount)
	for i, s := range rt.pattern {
		switch s.kind {
		case segParam:
			params[s.text] = path[i]
		case segCatchAll:
			params[s.text] = strings.Join(path[i:], "/")
		}
	}
	return params
}

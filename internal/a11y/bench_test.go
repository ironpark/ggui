package a11y

import (
	"fmt"
	"strings"
	"testing"
)

// A window's tree as a long list publishes it: a root, rows under it, and
// a few leaves in each, in paint order.
func benchNodes(rows int) []SemNode {
	nodes := []SemNode{{Role: RoleWindow, Name: "Main", Parent: -1}}
	for range rows {
		row := len(nodes)
		nodes = append(nodes, SemNode{Role: RoleGroup, Parent: 0})
		for _, role := range []Role{RoleText, RoleButton, RoleCheckbox} {
			nodes = append(nodes, SemNode{Role: role, Name: "item", Parent: row})
		}
	}
	return nodes
}

func BenchmarkBuild(b *testing.B) {
	for _, rows := range []int{100, 2500} {
		b.Run(fmt.Sprint(rows*4+1), func(b *testing.B) {
			nodes := benchNodes(rows)
			b.ReportAllocs()
			for b.Loop() {
				Build(nodes, len(nodes)-1)
			}
		})
	}
}

// A text area of mixed scripts, 64 KiB over 1000 lines, as a screen
// reader reading it line by line asks of it: the line of an offset, and
// the range of a line.
func benchTextNode() Node {
	line := "The quick brown fox — 빠른 갈색 여우 — 素早い茶色の狐 😀\n"
	var b strings.Builder
	var runs []TextRun
	for b.Len() < 64<<10 {
		start := b.Len()
		b.WriteString(line)
		runs = append(runs, TextRun{Start: start, End: b.Len()})
	}
	return Node{Role: RoleTextField, Value: b.String(), Runs: runs}
}

// Each as a node fresh from Build answers, with its lines indexed, and as
// one made without it, which walks from the start of the text.
func benchTextNodes() map[string]Node {
	walk := benchTextNode()
	indexed := walk
	indexed.indexRuns()
	return map[string]Node{"indexed": indexed, "walk": walk}
}

func BenchmarkLineForIndex(b *testing.B) {
	for name, n := range benchTextNodes() {
		b.Run(name, func(b *testing.B) {
			end := CharCount(n)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				LineForIndex(n, i*7919%end)
				i++
			}
		})
	}
}

func BenchmarkRangeForLine(b *testing.B) {
	for name, n := range benchTextNodes() {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				RangeForLine(n, i%len(n.Runs))
				i++
			}
		})
	}
}

// Indexing a node's lines, which Build does once per frame for each text
// node that froze its layout.
func BenchmarkIndexRuns(b *testing.B) {
	n := benchTextNode()
	b.ReportAllocs()
	for b.Loop() {
		m := n
		m.indexRuns()
	}
}

func BenchmarkTextRunAt(b *testing.B) {
	stops := make([]TextStop, 200)
	for i := range stops {
		stops[i] = TextStop{Byte: i * 3, X: float64(i) * 8.5}
	}
	r := TextRun{Start: 0, End: 600, Stops: stops}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		_ = r.At((i * 37) % 600)
		i++
	}
}

func BenchmarkRectForRange(b *testing.B) {
	n := benchTextNode()
	for i := range n.Runs {
		r := &n.Runs[i]
		r.Rect = Rct(Pt(0, float64(i)*20), Sz(400, 20))
		stops := make([]TextStop, 0, r.End-r.Start+1)
		for off := r.Start; off <= r.End; off += 4 {
			stops = append(stops, TextStop{Byte: off, X: float64(off-r.Start) * 7})
		}
		r.Stops = stops
	}
	n.indexRuns()
	sn := SemNode{Node: n, Full: Rct(Pt(0, 0), Sz(400, float64(len(n.Runs))*20))}
	end := CharCount(n)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		_ = RectForRange(sn, (i*7919)%end, 5)
		i++
	}
}

func BenchmarkSelected(b *testing.B) {
	n := benchTextNode()
	n.SelStart = len(n.Value) / 2
	n.SelEnd = n.SelStart + 24
	b.ReportAllocs()
	for b.Loop() {
		_ = Selected(n)
	}
}

func BenchmarkBuilderOneChangeWithTextNodes(b *testing.B) {
	nodes := benchNodes(250)
	txt := benchTextNode()
	// Make several nodes on page 0 text nodes with Runs.
	for i := 1; i < pageSize && i < len(nodes); i += 4 {
		nodes[i].Node = txt
	}
	var bl Builder
	names := [2]string{"a", "b"}
	prev := bl.Build(nil, nodeSource(nodes), -1)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		nodes[2].Name = names[i&1] // one non-text sibling on page 0 changes
		prev = bl.Build(prev, nodeSource(nodes), -1)
		i++
	}
}

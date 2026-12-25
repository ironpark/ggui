package a11y

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

// nodeSource is a Source over finished nodes, as a test writes them.
type nodeSource []SemNode

func (s nodeSource) Len() int         { return len(s) }
func (s nodeSource) Parent(i int) int { return s[i].Parent }
func (s nodeSource) Same(i int, old *SemNode) bool {
	return s[i].Node.Role == old.Role && s[i].Name == old.Name && s[i].Value == old.Value && reflect.DeepEqual(s[i].Runs, old.Runs)
}
func (s nodeSource) Fill(i int, dst *SemNode) {
	dst.Node = s[i].Node
	dst.Node.Runs = slices.Clone(s[i].Runs)
}

func randomNodes(r *rand.Rand, n int) []SemNode {
	nodes := make([]SemNode, n)
	for i := range nodes {
		nodes[i] = SemNode{Role: RoleButton, Name: fmt.Sprint(r.IntN(3)), Parent: -1}
		if i > 0 && r.IntN(8) != 0 {
			nodes[i].Parent = r.IntN(i)
		}
		if r.IntN(16) == 0 {
			nodes[i].Value = "ab"
			nodes[i].Runs = []TextRun{{Start: 0, End: 1}, {Start: 1, End: 2}}
		}
	}
	return nodes
}

func snapshot(t *SemTree) []SemNode {
	var out []SemNode
	for _, n := range t.All() {
		out = append(out, n)
	}
	return out
}

// Every tree the builder makes equals one Build makes from scratch, and no
// tree before it changes as the builder shares and replaces its pages.
func TestBuilderMatchesBuildAndNeverWritesAPublishedTree(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(1, 2))
	var b Builder
	var prev *SemTree
	type held struct {
		tree  *SemTree
		nodes []SemNode
		roots []int
	}
	var trees []held
	nodes := randomNodes(r, 300)
	for step := range 200 {
		switch r.IntN(4) {
		case 0: // one name changes
			nodes[r.IntN(len(nodes))].Name = fmt.Sprint(step)
		case 1: // a node moves to another parent
			if len(nodes) > 1 {
				i := 1 + r.IntN(len(nodes)-1)
				nodes[i].Parent = r.IntN(i)
			}
		case 2: // the list grows or shrinks
			nodes = randomNodes(r, 1+r.IntN(500))
		}
		focus := r.IntN(len(nodes)+1) - 1
		got := b.Build(prev, nodeSource(nodes), focus)
		want := Build(slices.Clone(nodes), focus)
		if got.String() != want.String() || !slices.Equal(got.Roots(), want.Roots()) || got.FocusIndex() != focus {
			t.Fatalf("step %d: builder's tree\n%s\nwant\n%s", step, got, want)
		}
		for i := range want.Len() {
			if g, w := got.At(i), want.At(i); !reflect.DeepEqual(g.Node, w.Node) || g.Parent != w.Parent || !slices.Equal(g.Children, w.Children) {
				t.Fatalf("step %d node %d = %+v, want %+v", step, i, g, w)
			}
		}
		trees = append(trees, held{got, snapshot(got), slices.Clone(got.Roots())})
		prev = got
	}
	for k, h := range trees {
		if !reflect.DeepEqual(snapshot(h.tree), h.nodes) || !slices.Equal(h.tree.Roots(), h.roots) {
			t.Fatalf("tree %d changed after it was published", k)
		}
	}
}

func TestBuilderSharesUnchangedPages(t *testing.T) {
	t.Parallel()
	nodes := benchNodes(1000)
	var b Builder
	first := b.Build(nil, nodeSource(nodes), -1)
	if again := b.Build(first, nodeSource(nodes), -1); again != first {
		t.Fatal("an unchanged tree was rebuilt")
	}
	focused := b.Build(first, nodeSource(nodes), 3)
	if focused == first || focused.Ref(5) != first.Ref(5) {
		t.Fatal("a change of focus copied nodes")
	}
	nodes[2*pageSize+1].Name = "changed"
	next := b.Build(focused, nodeSource(nodes), 3)
	for i := range next.Len() {
		if shared := next.Ref(i) == focused.Ref(i); shared == (i>>pageShift == 2) {
			t.Fatalf("node %d shared=%t", i, shared)
		}
	}
	if focused.At(2*pageSize+1).Name == "changed" {
		t.Fatal("the earlier tree saw the change")
	}
}

type countingSource struct {
	nodeSource
	fills int
}

func (c *countingSource) Fill(i int, dst *SemNode) {
	c.fills++
	c.nodeSource.Fill(i, dst)
}

// When one node on a page changes, Builder reuses the immutable payloads of
// the other nodes on that page without calling Fill again for them.
func TestBuilderReusesUnchangedNodesWithinDirtyPage(t *testing.T) {
	t.Parallel()
	nodes := benchNodes(100)
	src := &countingSource{nodeSource: nodeSource(nodes)}
	var b Builder
	first := b.Build(nil, src, -1)
	src.fills = 0
	nodes[5].Name = "updated"
	next := b.Build(first, src, -1)
	if src.fills != 1 {
		t.Fatalf("changing 1 node called Fill %d times, want 1", src.fills)
	}
	if next.At(5).Name != "updated" || first.At(5).Name == "updated" {
		t.Fatal("updated node mismatch or mutated previous tree")
	}
}

func TestSelectedMatchesUTF16RoundTrip(t *testing.T) {
	t.Parallel()
	samples := []string{
		"", "hello", "héllo € world", "a😀b👍🏽c", "\x80\xe2\x82X\xff\xf0\x9f",
		"한글 텍스트 😀 end",
	}
	for _, s := range samples {
		for a := -2; a <= len(s)+2; a++ {
			for b := -2; b <= len(s)+2; b++ {
				n := Node{Value: s, SelStart: a, SelEnd: b}
				got := Selected(n)
				loc, length := Selection(n)
				want := StringForRange(n, loc, length)
				if got != want {
					t.Fatalf("Selected(%q, %d..%d) = %q, want %q", s, a, b, got, want)
				}
			}
		}
	}
}

// One changed node in a long list, as a frame that changed one row asks.
func BenchmarkBuilderOneChange(b *testing.B) {
	for _, rows := range []int{250, 2500} {
		b.Run(fmt.Sprint(rows*4+1), func(b *testing.B) {
			nodes := benchNodes(rows)
			var bl Builder
			names := [2]string{"a", "b"}
			prev := bl.Build(nil, nodeSource(nodes), -1)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				nodes[i%len(nodes)].Name = names[i&1]
				prev = bl.Build(prev, nodeSource(nodes), -1)
				i++
			}
		})
	}
}

// Rebuilding Page 0 when Node 0 (RoleList) has 10,000 direct children and row 1
// changes must reuse Node 0's frozen Children slice instead of cloning 80 KB.
func TestBuilderPage0ReusesLargeParentChildren(t *testing.T) {
	const childCount = 10000
	nodes := make([]SemNode, childCount+1)
	nodes[0] = SemNode{Node: Node{Role: RoleList, Name: "items"}, Parent: -1}
	for i := 1; i <= childCount; i++ {
		nodes[i] = SemNode{Node: Node{Role: RoleListItem, Name: "row"}, Parent: 0}
	}

	var bl Builder
	first := bl.Build(nil, nodeSource(nodes), -1)
	if got := len(first.Ref(0).Children); got != childCount {
		t.Fatalf("len(Children) = %d, want %d", got, childCount)
	}

	// Mutate row 1 on Page 0; Node 0's Children backing array must be reused.
	nodes[1].Name = "row-updated"
	second := bl.Build(first, nodeSource(nodes), -1)
	if &second.Ref(0).Children[0] != &first.Ref(0).Children[0] {
		t.Fatal("Page 0 rebuild cloned unchanged 10,000-element Children slice")
	}
	if second.At(1).Name != "row-updated" || first.At(1).Name != "row" {
		t.Fatal("updated node mismatch or mutated previous tree")
	}

	// Mutating Node 0's own payload (Name) while keeping its children identical
	// must also reuse Node 0's Children slice.
	nodes[0].Name = "items-renamed"
	third := bl.Build(second, nodeSource(nodes), -1)
	if &third.Ref(0).Children[0] != &first.Ref(0).Children[0] {
		t.Fatal("Page 0 rebuild cloned unchanged Children when parent Name changed")
	}
	if third.At(0).Name != "items-renamed" || second.At(0).Name != "items" {
		t.Fatal("renamed parent mismatch or mutated previous tree")
	}

	// Measure allocs for Page 0 rebuild with 10,000-child parent: must be well
	// below the 80 KB Children slice size (only the 64-node page + page table).
	names := [2]string{"a", "b"}
	prev := third
	step := 0
	res := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			nodes[1].Name = names[step&1]
			prev = bl.Build(prev, nodeSource(nodes), -1)
			step++
		}
	})
	if bpo := res.AllocedBytesPerOp(); bpo > 32*1024 {
		t.Fatalf("Page 0 rebuild allocated %d B/op (expected <= 32 KiB, not 80 KiB Children clone)", bpo)
	}
}

func BenchmarkBuilderPage0LargeParent(b *testing.B) {
	const childCount = 10000
	nodes := make([]SemNode, childCount+1)
	nodes[0] = SemNode{Node: Node{Role: RoleList, Name: "items"}, Parent: -1}
	for i := 1; i <= childCount; i++ {
		nodes[i] = SemNode{Node: Node{Role: RoleListItem, Name: "row"}, Parent: 0}
	}
	var bl Builder
	names := [2]string{"a", "b"}
	prev := bl.Build(nil, nodeSource(nodes), -1)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		nodes[1].Name = names[i&1]
		prev = bl.Build(prev, nodeSource(nodes), -1)
		i++
	}
}

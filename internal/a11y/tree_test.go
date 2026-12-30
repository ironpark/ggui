package a11y

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

// sampleTree builds a window holding a toolbar with two buttons and a
// focused text field, followed by a second root, in paint order.
func sampleTree() *SemTree {
	return Build([]SemNode{
		{Role: RoleWindow, Name: "Main", Parent: -1},                      // 0
		{Role: RoleToolbar, Parent: 0},                                    // 1
		{Role: RoleButton, Name: "Save", Parent: 1},                       // 2
		{Role: RoleButton, Name: "Open", Disabled: true, Parent: 1},       // 3
		{Role: RoleTextField, Name: "Title", Value: "draft", Parent: 0},   // 4
		{Role: RoleDialog, Name: "About", Parent: -1},                     // 5
		{Role: RoleButton, Name: "OK", Actions: ActionPress, Parent: 5},   // 6
		{Role: RoleCheckbox, Name: "Agree", Checked: TriMixed, Parent: 5}, // 7
	}, 4)
}

func TestBuildLinksRootsAndChildrenInPaintOrder(t *testing.T) {
	t.Parallel()
	tr := sampleTree()
	if tr.Len() != 8 {
		t.Fatalf("Len = %d, want 8", tr.Len())
	}
	if got := tr.Roots(); !slices.Equal(got, []int{0, 5}) {
		t.Errorf("Roots = %v, want [0 5]", got)
	}
	want := map[int][]int{0: {1, 4}, 1: {2, 3}, 5: {6, 7}}
	for i := range tr.Len() {
		if got := tr.At(i).Children; !slices.Equal(got, want[i]) {
			t.Errorf("node %d has children %v, want %v", i, got, want[i])
		}
		for _, c := range tr.At(i).Children {
			if tr.At(c).Parent != i {
				t.Errorf("child %d of %d names parent %d", c, i, tr.At(c).Parent)
			}
		}
	}
	// The children slices share one backing array, so appending to one must
	// not have spilled into its neighbour's.
	if cap(tr.At(1).Children) != 2 {
		t.Errorf("toolbar's children have capacity %d, want exactly its 2 children", cap(tr.At(1).Children))
	}
	if ref := tr.Ref(2); ref != tr.Ref(2) || ref.Name != "Save" {
		t.Error("Ref should point into the tree's own storage")
	}
}

func TestBuildHandlesEmptyAndFlatTrees(t *testing.T) {
	t.Parallel()
	empty := Build(nil, -1)
	if empty.Len() != 0 || len(empty.Roots()) != 0 || empty.String() != "" {
		t.Errorf("empty tree: Len=%d Roots=%v String=%q", empty.Len(), empty.Roots(), empty.String())
	}
	if _, ok := empty.Focused(); ok || empty.FocusIndex() != -1 {
		t.Error("an empty tree reports focus")
	}
	if _, ok := empty.Find("", ""); ok {
		t.Error("Find matched in an empty tree")
	}
	flat := Build([]SemNode{{Parent: -1}, {Parent: -1}, {Parent: -1}}, -1)
	if got := flat.Roots(); !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("flat roots = %v, want [0 1 2]", got)
	}
	for i := range flat.Len() {
		if len(flat.At(i).Children) != 0 {
			t.Errorf("flat node %d has children %v", i, flat.At(i).Children)
		}
	}
}

func TestFocusedMirrorsTheFocusIndex(t *testing.T) {
	t.Parallel()
	tr := sampleTree()
	n, ok := tr.Focused()
	if !ok || n.Name != "Title" || tr.FocusIndex() != 4 {
		t.Errorf("Focused = %q, %v at %d; want the Title field at 4", n.Name, ok, tr.FocusIndex())
	}
}

func TestFindAndNodesFilterByRoleAndName(t *testing.T) {
	t.Parallel()
	tr := sampleTree()
	cases := []struct {
		role Role
		name string
		want string
		ok   bool
	}{
		{RoleButton, "", "Save", true},
		{RoleButton, "OK", "OK", true},
		{"", "Agree", "Agree", true},
		{"", "", "Main", true},
		{RoleButton, "Agree", "", false},
		{RoleSlider, "", "", false},
	}
	for _, c := range cases {
		n, ok := tr.Find(c.role, c.name)
		if ok != c.ok || n.Name != c.want {
			t.Errorf("Find(%q, %q) = %q, %v; want %q, %v", c.role, c.name, n.Name, ok, c.want, c.ok)
		}
	}
	var buttons []int
	for i, n := range tr.Nodes(RoleButton) {
		if n.Role != RoleButton {
			t.Errorf("Nodes(button) yielded a %s", n.Role)
		}
		buttons = append(buttons, i)
	}
	if !slices.Equal(buttons, []int{2, 3, 6}) {
		t.Errorf("buttons at %v, want [2 3 6]", buttons)
	}
	var all []int
	for i := range tr.Nodes("") {
		all = append(all, i)
	}
	var viaAll []int
	for i, n := range tr.All() {
		if n.Name != tr.At(i).Name {
			t.Errorf("All yielded node %d as %q, want %q", i, n.Name, tr.At(i).Name)
		}
		viaAll = append(viaAll, i)
	}
	if !slices.Equal(all, viaAll) || len(all) != tr.Len() {
		t.Errorf("Nodes(\"\") = %v and All = %v; want every index once", all, viaAll)
	}
}

func TestIteratorsStopWhenTheLoopBreaks(t *testing.T) {
	t.Parallel()
	tr := sampleTree()
	count := func(seq func(func(int, SemNode) bool)) int {
		n := 0
		for range seq {
			n++
			break
		}
		return n
	}
	if count(tr.All()) != 1 || count(tr.Nodes(RoleButton)) != 1 || count(tr.Ancestors(3)) != 1 {
		t.Error("a node iterator kept yielding after the loop broke")
	}
	n := 0
	for i := range tr.Walk(0) {
		n++
		if i == 2 {
			break
		}
	}
	if n != 3 {
		t.Errorf("Walk yielded %d nodes before breaking at the first button, want 3", n)
	}
}

func TestAncestorsAndWalkFollowTheHierarchy(t *testing.T) {
	t.Parallel()
	tr := sampleTree()
	var chain []int
	for i := range tr.Ancestors(3) {
		chain = append(chain, i)
	}
	if !slices.Equal(chain, []int{3, 1, 0}) {
		t.Errorf("Ancestors(3) = %v, want [3 1 0]", chain)
	}
	type step struct{ i, depth int }
	var walked []step
	for i, d := range tr.Walk(0) {
		walked = append(walked, step{i, d})
	}
	want := []step{{0, 0}, {1, 1}, {2, 2}, {3, 2}, {4, 1}}
	if !slices.Equal(walked, want) {
		t.Errorf("Walk(0) = %v, want %v", walked, want)
	}
	walked = walked[:0]
	for i, d := range tr.Walk(1) {
		walked = append(walked, step{i, d})
	}
	if !slices.Equal(walked, []step{{1, 0}, {2, 1}, {3, 1}}) {
		t.Errorf("Walk(1) = %v, want depths measured from the toolbar", walked)
	}
}

func TestStringRendersIndentedNodesWithFlags(t *testing.T) {
	t.Parallel()
	want := `window "Main"
  toolbar
    button "Save"
    button "Open" disabled
  textfield "Title" value="draft"
dialog "About"
  button "OK"
  checkbox "Agree" mixed
`
	if got := sampleTree().String(); got != want {
		t.Errorf("String =\n%s\nwant\n%s", got, want)
	}
}

func TestFlagsReportOnlyMeaningfulState(t *testing.T) {
	t.Parallel()
	cases := []struct {
		n    Node
		want string
	}{
		{Node{Role: RoleText}, ""},
		{Node{Checked: TriOff}, " unchecked"},
		{Node{Checked: TriOn}, " checked"},
		{Node{Expanded: Expandable(true)}, " expanded"},
		{Node{Expanded: Expandable(false)}, " collapsed"},
		{Node{Selected: true, Offscreen: true}, " selected offscreen"},
		{Node{Min: 0, Max: 10, Now: 2.5}, " 2.5 of 0..10"},
		{Node{Min: 5}, ""}, // a range with neither end nor position set is not shown
		{Node{Value: `say "hi"`, Checked: TriOn, Disabled: true}, ` value="say \"hi\"" checked disabled`},
	}
	for _, c := range cases {
		n := SemNode{Node: c.n}
		if got := n.Flags(); got != c.want {
			t.Errorf("Flags(%+v) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestPageSharingAccessors(t *testing.T) {
	t.Parallel()
	empty := Build(nil, -1)
	if empty.PageCount() != 0 {
		t.Fatalf("empty PageCount = %d, want 0", empty.PageCount())
	}
	if empty.SamePage(empty, 0) || empty.SamePageAt(empty, 0) || empty.SamePageAt(empty, -1) {
		t.Fatal("empty tree reported a shared page")
	}

	const n = pageSize*3 + 7
	nodes := make([]SemNode, n)
	for i := range nodes {
		nodes[i] = SemNode{Node: Node{Role: RoleButton, Name: "b"}, Parent: -1}
	}
	var bl Builder
	t0 := bl.Build(nil, nodeSource(nodes), -1)
	if t0.PageCount() != 4 {
		t.Fatalf("PageCount = %d, want 4", t0.PageCount())
	}
	if lo, hi := t0.PageRange(0); lo != 0 || hi != pageSize {
		t.Fatalf("PageRange(0) = [%d, %d), want [0, %d)", lo, hi, pageSize)
	}
	if lo, hi := t0.PageRange(3); lo != 3*pageSize || hi != n {
		t.Fatalf("PageRange(3) = [%d, %d), want [%d, %d)", lo, hi, 3*pageSize, n)
	}

	// Mutate one node on page 1; pages 0, 2, 3 must remain pointer-identical.
	nodes[pageSize+5].Name = "changed"
	t1 := bl.Build(t0, nodeSource(nodes), -1)
	for p := range t1.PageCount() {
		want := p != 1
		if got := t1.SamePage(t0, p); got != want {
			t.Errorf("SamePage(t0, %d) = %v, want %v", p, got, want)
		}
	}
	if !t1.SamePageAt(t0, 0) || t1.SamePageAt(t0, pageSize+5) || !t1.SamePageAt(t0, n-1) {
		t.Error("SamePageAt did not match page sharing")
	}
	if t1.SamePage(nil, 0) || (*SemTree)(nil).SamePage(t1, 0) || t1.SamePage(t0, -1) || t1.SamePage(t0, 99) {
		t.Error("SamePage returned true for nil or out-of-range page")
	}
}

func TestBuildEmptyReturnsSingletonZeroAlloc(t *testing.T) {
	a := Build(nil, -1)
	b := Build([]SemNode{}, -1)
	if a != b || a != emptySemTree {
		t.Fatal("Build(nil, -1) did not return shared emptySemTree singleton")
	}
	if a.Len() != 0 || a.FocusIndex() != -1 || len(a.Roots()) != 0 {
		t.Fatalf("unexpected emptySemTree state: len=%d focus=%d roots=%v", a.Len(), a.FocusIndex(), a.Roots())
	}
	if allocs := testing.AllocsPerRun(100, func() { _ = Build(nil, -1) }); allocs != 0 {
		t.Fatalf("Build(nil, -1) allocated %v times, want 0", allocs)
	}
}

func a11yPtrData(t reflect.Type) uintptr {
	ptrSize := unsafe.Sizeof(uintptr(0))
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Map, reflect.Func:
		return ptrSize
	case reflect.Interface:
		return 2 * ptrSize
	case reflect.String, reflect.Slice:
		return ptrSize
	case reflect.Array:
		if t.Len() == 0 {
			return 0
		}
		if elem := a11yPtrData(t.Elem()); elem > 0 {
			return uintptr(t.Len()-1)*t.Elem().Size() + elem
		}
		return 0
	case reflect.Struct:
		var maxEnd uintptr
		for i := range t.NumField() {
			f := t.Field(i)
			if fp := a11yPtrData(f.Type); fp > 0 {
				if end := f.Offset + fp; end > maxEnd {
					maxEnd = end
				}
			}
		}
		return maxEnd
	default:
		return 0
	}
}

func TestA11yStructSizesAndPtrData(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit layout expectations")
	}
	cases := []struct {
		name       string
		typ        reflect.Type
		maxSize    uintptr
		maxPtrData uintptr
	}{
		{"NodeID", reflect.TypeFor[NodeID](), 64, 24},
		{"TextRun", reflect.TypeFor[TextRun](), 72, 8},
		{"Node", reflect.TypeFor[Node](), 176, 96},
		{"SemNode", reflect.TypeFor[SemNode](), 336, 184},
	}
	for _, tc := range cases {
		sz := tc.typ.Size()
		pd := a11yPtrData(tc.typ)
		t.Logf("%s: size=%d ptrdata=%d", tc.name, sz, pd)
		if sz > tc.maxSize {
			t.Errorf("%s: size=%d > max %d", tc.name, sz, tc.maxSize)
		}
		if pd > tc.maxPtrData {
			t.Errorf("%s: ptrdata=%d > max %d", tc.name, pd, tc.maxPtrData)
		}
	}
}

func TestSemTreeDeferredBVHParity(t *testing.T) {
	t.Parallel()
	const n = 64
	nodes := make([]SemNode, n)
	for i := range n {
		r := Rct(Pt(float64((i%8)*15), float64((i/8)*15)), Sz(20, 20))
		nodes[i] = SemNode{
			Node:   Node{Role: RoleButton, Name: "b"},
			Parent: -1,
			Rect:   r,
			Full:   r,
		}
	}
	tree := Build(nodes, -1)
	p := Pt(18, 18) // overlaps nodes 0, 1, 8, 9 -> topmost is 9
	// Queries 1 & 2 take linear path; query 3+ builds and uses BVH; all must match.
	q1 := tree.HitTest(p)
	q2 := tree.HitTest(p)
	q3 := tree.HitTest(p)
	q4 := tree.HitTest(p)
	if q1 != 9 || q2 != q1 || q3 != q1 || q4 != q1 {
		t.Fatalf("HitTest across deferred BVH boundary = (%d,%d,%d,%d), want all 9", q1, q2, q3, q4)
	}
	r1 := tree.HitTestRect(p)
	r2 := tree.HitTestRect(p)
	r3 := tree.HitTestRect(p)
	r4 := tree.HitTestRect(p)
	if r1 != 9 || r2 != r1 || r3 != r1 || r4 != r1 {
		t.Fatalf("HitTestRect across deferred BVH boundary = (%d,%d,%d,%d), want all 9", r1, r2, r3, r4)
	}
}

package a11ybridge

import (
	"fmt"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/bridge"
	"github.com/ironpark/ggwd"
)

// axFake is an axPlatform that makes numbers instead of objects, so that
// everything above the platform seam can be tested without an assistive
// technology, a window, or Objective-C.
type axFake struct {
	on       bool
	next     uintptr
	made     []int64
	retained []uintptr
	onRetain func(uintptr)
	freed    []uintptr
	asked    int
	notes    []axNote
	flushes  int
	handles  map[uintptr]int64
}

func newAXFake(on bool) *axFake {
	return &axFake{on: on, handles: map[uintptr]int64{}}
}

func (f *axFake) active() bool { f.asked++; return f.on }

func (f *axFake) setWindow(*Bridge, *ggwd.Window) {}
func (f *axFake) close()                          {}

func (f *axFake) element(handle int64) uintptr {
	f.next++
	f.made = append(f.made, handle)
	f.handles[f.next] = handle
	return f.next
}

func (f *axFake) retain(elem uintptr) {
	f.retained = append(f.retained, elem)
	if f.onRetain != nil {
		f.onRetain(elem)
	}
}

func (f *axFake) release(elems []uintptr) { f.freed = append(f.freed, elems...) }

func (f *axFake) notify(notes []axNote) { f.notes = append(f.notes, notes...); f.flushes++ }

// axRoots builds a tree of unnested nodes, which is all the element cache
// and the gating care about.
func axRoots(nodes ...a11y.SemNode) *a11y.SemTree {
	out := make([]a11y.SemNode, 0, len(nodes))
	for _, n := range nodes {
		n.Parent = -1
		if n.ID.Role == "" {
			n.ID.Role = n.Role
		}
		out = append(out, n)
	}
	return a11y.Build(out, -1)
}

func axNode(role a11y.Role, name string, id any, r a11y.Rect) a11y.SemNode {
	return a11y.SemNode{
		Role: role, Name: name,
		ID:   a11y.NodeID{ID: id, Rect: r, Role: role},
		Rect: r,
		Full: r,
	}
}

func TestAXKeyFollowsIdentityNotPosition(t *testing.T) {
	// A control that was rebuilt somewhere else is the same element, or
	// VoiceOver loses its place every time a list reflows.
	before := axKeyOf(a11y.NodeID{ID: "save", Rect: a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)), Role: a11y.RoleButton})
	after := axKeyOf(a11y.NodeID{ID: "save", Rect: a11y.Rct(a11y.Pt(0, 40), a11y.Sz(10, 10)), Role: a11y.RoleButton})
	if before != after {
		t.Error("an identified node changed key by moving")
	}
	// Without an identity there is nothing to go on but where it painted.
	anon := axKeyOf(a11y.NodeID{Rect: a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)), Role: a11y.RoleButton})
	moved := axKeyOf(a11y.NodeID{Rect: a11y.Rct(a11y.Pt(0, 40), a11y.Sz(10, 10)), Role: a11y.RoleButton})
	if anon == moved {
		t.Error("an unidentified node kept its key across a move")
	}
	// The role separates a container from the one child that fills it.
	if axKeyOf(a11y.NodeID{Rect: a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)), Role: a11y.RoleRow}) == anon {
		t.Error("two roles at the same bounds share a key")
	}
	// An identity that cannot be a map key must not panic the lookup.
	k := axKeyOf(a11y.NodeID{ID: []int{1}, Rect: a11y.Rct(a11y.Pt(1, 2), a11y.Sz(3, 4)), Role: a11y.RoleText})
	if k.id != nil || k.rect != a11y.Rct(a11y.Pt(1, 2), a11y.Sz(3, 4)) {
		t.Errorf("uncomparable identity = %v, want a fall back to the bounds", k)
	}
}

func TestAXElementsAreStableAndSweptByLiveness(t *testing.T) {
	f := newAXFake(true)
	b := &Bridge{plat: f, mode: a11y.Always}
	defer b.Close()
	keep := axNode(a11y.RoleButton, "keep", "keep", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	goes := axNode(a11y.RoleButton, "goes", "goes", a11y.Rct(a11y.Pt(0, 20), a11y.Sz(10, 10)))
	b.Publish(axRoots(keep, goes), nil)

	e1 := b.element(axKeyOf(keep.ID))
	e2 := b.element(axKeyOf(goes.ID))
	if e1 == 0 || e2 == 0 || e1 == e2 {
		t.Fatalf("elements = %d, %d; want two distinct objects", e1, e2)
	}
	if again := b.element(axKeyOf(keep.ID)); again != e1 {
		t.Errorf("element = %d, want the same object %d as last time", again, e1)
	}

	// The node changed everything but its identity: no new object, and
	// nothing released. Only liveness is diffed.
	moved := keep
	moved.Name, moved.Full, moved.ID.Rect = "renamed", a11y.Rct(a11y.Pt(5, 5), a11y.Sz(20, 20)), a11y.Rct(a11y.Pt(5, 5), a11y.Sz(20, 20))
	b.Publish(axRoots(moved), nil)
	if len(f.freed) != 1 || f.freed[0] != e2 {
		t.Errorf("freed = %v, want just the node that disappeared (%d)", f.freed, e2)
	}
	if again := b.element(axKeyOf(moved.ID)); again != e1 {
		t.Errorf("element = %d, want the surviving object %d", again, e1)
	}
	if b.element(axKeyOf(goes.ID)) != 0 {
		t.Error("a node that left the tree still has an element")
	}
}

func TestAXStaleHandleResolvesToNothing(t *testing.T) {
	// An assistive technology keeps the elements it is given, so a handle
	// can outlive its node and even its slot. It must answer nothing
	// rather than whatever moved in.
	f := newAXFake(true)
	b := &Bridge{plat: f, mode: a11y.Always}
	defer b.Close()
	gone := axNode(a11y.RoleButton, "gone", "gone", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	b.Publish(axRoots(gone), nil)
	e := b.element(axKeyOf(gone.ID))
	stale := f.handles[e]

	b.Publish(axRoots(), nil)
	next := axNode(a11y.RoleButton, "next", "next", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	b.Publish(axRoots(next), nil)
	if b.element(axKeyOf(next.ID)) == 0 {
		t.Fatal("the new node got no element")
	}
	if n, ok := b.node(stale); ok {
		t.Errorf("a retired handle resolved to %v", n.Name)
	}
}

func TestAXGatingCostsNothingWhileNobodyIsListening(t *testing.T) {
	f := newAXFake(false)
	b := &Bridge{plat: f, mode: a11y.Auto}
	n := axNode(a11y.RoleButton, "x", "x", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	for range axPollFrames * 2 {
		b.Publish(axRoots(n), nil)
	}
	if b.frame() != nil {
		t.Error("a tree was published while no assistive technology was attached")
	}
	if f.asked != 2 {
		t.Errorf("asked the platform %d times in %d frames, want 2", f.asked, axPollFrames*2)
	}

	// Attaching turns it on at the next poll, and detaching drops every
	// element rather than holding them for a listener that has gone.
	f.on = true
	for range axPollFrames + 1 {
		b.Publish(axRoots(n), nil)
	}
	if b.frame() == nil {
		t.Fatal("nothing was published after VoiceOver attached")
	}
	e := b.element(axKeyOf(n.ID))
	f.on = false
	for range axPollFrames + 1 {
		b.Publish(axRoots(n), nil)
	}
	if len(f.freed) != 1 || f.freed[0] != e {
		t.Errorf("freed = %v, want the one element (%d) dropped on detach", f.freed, e)
	}
}

func TestAXOffNeverTouchesThePlatform(t *testing.T) {
	b := &Bridge{mode: a11y.Off}
	b.Start(nil, a11y.Off)
	if b.plat != nil {
		t.Fatal("Off built a platform bridge")
	}
	b.Publish(axRoots(axNode(a11y.RoleButton, "x", "x", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))), nil)
	if b.frame() != nil {
		t.Error("Off published a tree")
	}
}

func TestAXValuesFollowTheRole(t *testing.T) {
	for _, c := range []struct {
		name string
		node a11y.Node
		want float64
		num  bool
	}{
		{"unticked", a11y.Node{Role: a11y.RoleCheckbox, Checked: a11y.TriOff}, 0, true},
		{"ticked", a11y.Node{Role: a11y.RoleCheckbox, Checked: a11y.TriOn}, 1, true},
		{"mixed", a11y.Node{Role: a11y.RoleCheckbox, Checked: a11y.TriMixed}, 2, true},
		{"slider", a11y.Node{Role: a11y.RoleSlider, Now: 7}, 7, true},
		{"progress", a11y.Node{Role: a11y.RoleProgress, Now: 0.5}, 0.5, true},
		{"text", a11y.Node{Role: a11y.RoleTextField, Value: "hi"}, 0, false},
		{"plain", a11y.Node{Role: a11y.RoleButton}, 0, false},
	} {
		got, num := axNumber(c.node)
		if got != c.want || num != c.num {
			t.Errorf("%s: axNumber = %g, %v; want %g, %v", c.name, got, num, c.want, c.num)
		}
	}
	if _, _, ok := axRange(a11y.Node{Role: a11y.RoleButton, Min: 1, Max: 2}); ok {
		t.Error("a button reported a range")
	}
	if _, _, ok := axRange(a11y.Node{Role: a11y.RoleSlider}); ok {
		t.Error("a slider that gave no range reported one anyway")
	}
	if lo, hi, ok := axRange(a11y.Node{Role: a11y.RoleSlider, Min: 1, Max: 9}); !ok || lo != 1 || hi != 9 {
		t.Errorf("slider range = %g..%g, %v; want 1..9", lo, hi, ok)
	}
}

func TestAXHitTestFindsTheDeepestNode(t *testing.T) {
	// The array is in paint order, so a scan would answer with the last
	// node painted; a hit test must answer with the innermost one.
	tree := axHitTree()
	if got := axHitTest(tree, a11y.Pt(30, 30)); got != 1 {
		t.Errorf("hit at 30,30 = %d, want the child (1)", got)
	}
	if got := axHitTest(tree, a11y.Pt(90, 90)); got != 0 {
		t.Errorf("hit at 90,90 = %d, want the group (0)", got)
	}
	if got := axHitTest(tree, a11y.Pt(500, 500)); got != -1 {
		t.Errorf("hit outside everything = %d, want -1", got)
	}
	if got := axHitTest(tree, a11y.Pt(30, 130)); got != -1 {
		t.Errorf("hit on the offscreen node = %d; it is not where it says it is", got)
	}
}

// axHitTree is a group with a visible child and a clipped one.
func axHitTree() *a11y.SemTree {
	return a11y.Build([]a11y.SemNode{
		{Role: a11y.RoleGroup, Full: a11y.Rct(a11y.Pt(0, 0), a11y.Sz(100, 100)), Parent: -1},
		{Role: a11y.RoleButton, Full: a11y.Rct(a11y.Pt(10, 10), a11y.Sz(50, 50)), Parent: 0},
		{Role: a11y.RoleButton, Offscreen: true, Full: a11y.Rct(a11y.Pt(10, 110), a11y.Sz(50, 50)), Parent: 0},
	}, -1)
}

// axParent builds a container holding the given children, which is what the
// selection notification needs: it says which of a container's children is
// now the chosen one, so it goes to the container.
func axParent(parent a11y.SemNode, kids ...a11y.SemNode) *a11y.SemTree {
	return axParentFocus(-1, parent, kids...)
}

// axParentFocus is axParent with one of the nodes holding keyboard focus,
// named by its index in the tree.
func axParentFocus(focus int, parent a11y.SemNode, kids ...a11y.SemNode) *a11y.SemTree {
	parent.Parent = -1
	for i := range kids {
		kids[i].Parent = 0
	}
	return a11y.Build(append([]a11y.SemNode{parent}, kids...), focus)
}

func axKinds(notes []axNote) []axNotice {
	out := make([]axNotice, len(notes))
	for i, n := range notes {
		out[i] = n.kind
	}
	return out
}

func axFrameOf(t *a11y.SemTree) *axFrame { return newAXFrame(t) }

func TestAXDiffSaysOnlyWhatChanged(t *testing.T) {
	one := axNode(a11y.RoleCheckbox, "a", "a", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	one.Checked = a11y.TriOff
	two := axNode(a11y.RoleCheckbox, "b", "b", a11y.Rct(a11y.Pt(0, 20), a11y.Sz(10, 10)))
	first := axFrameOf(axRoots(one, two))

	if got := axKinds(axDiff(nil, first)); len(got) != 1 || got[0] != axLayoutChanged {
		t.Errorf("the first tree = %v, want one layout change", got)
	}
	// A frame in which nothing moved says nothing. This is the common case
	// and the one that must not chatter at sixty frames a second.
	if got := axDiff(first, axFrameOf(axRoots(one, two))); len(got) != 0 {
		t.Errorf("an unchanged tree = %v, want nothing", got)
	}

	ticked := one
	ticked.Checked = a11y.TriOn
	notes := axDiff(first, axFrameOf(axRoots(ticked, two)))
	if len(notes) != 1 || notes[0].kind != axValueChanged || notes[0].key != axKeyOf(one.ID) {
		t.Errorf("ticking = %v, want one value change on the check box", notes)
	}
	// A rename is not spoken: the node is read again when it is reached,
	// and a rebuild that rewrote every label would talk over the user.
	renamed := one
	renamed.Name = "different"
	if got := axDiff(first, axFrameOf(axRoots(renamed, two))); len(got) != 0 {
		t.Errorf("renaming = %v, want nothing", got)
	}

	if got := axKinds(axDiff(first, axFrameOf(axRoots(one)))); len(got) != 1 || got[0] != axLayoutChanged {
		t.Errorf("removing a node = %v, want one layout change", got)
	}
}

func TestAXDiffReportsFocusAndSelection(t *testing.T) {
	list := axNode(a11y.RoleList, "", "list", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(50, 50)))
	a := axNode(a11y.RoleOption, "a", "a", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(50, 20)))
	b := axNode(a11y.RoleOption, "b", "b", a11y.Rct(a11y.Pt(0, 20), a11y.Sz(50, 20)))
	a.Selected = true
	before := axFrameOf(axParent(list, a, b))

	a.Selected, b.Selected = false, true
	notes := axDiff(before, axFrameOf(axParent(list, a, b)))
	if len(notes) != 2 {
		t.Fatalf("notes = %v, want one per option whose selection moved", notes)
	}
	for _, n := range notes {
		if n.kind != axSelectionChanged || n.key != axKeyOf(list.ID) {
			t.Errorf("note = %v, want a selection change addressed to the list", n)
		}
	}

	// Focus is compared by identity, so a rebuild that shifted every node
	// along is not a focus move.
	focused := axParentFocus(1, list, a, b)
	moved := axDiff(before, axFrameOf(focused))
	if len(moved) == 0 || moved[len(moved)-1].kind != axFocusChanged {
		t.Fatalf("notes = %v, want a focus change last", moved)
	}
	same := axParentFocus(1, list, a, b)
	if got := axDiff(axFrameOf(focused), axFrameOf(same)); len(got) != 0 {
		t.Errorf("focus that stayed put = %v, want nothing", got)
	}
}

func TestAXNotifiesOncePerFrameAndOnlyWhenThereIsNews(t *testing.T) {
	f := newAXFake(true)
	b := &Bridge{plat: f, mode: a11y.Always}
	defer b.Close()
	n := axNode(a11y.RoleSlider, "vol", "vol", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	b.Publish(axRoots(n), nil)
	if f.flushes != 1 {
		t.Fatalf("flushes = %d, want the first tree to be announced once", f.flushes)
	}
	for range 10 {
		b.Publish(axRoots(n), nil)
	}
	if f.flushes != 1 {
		t.Errorf("flushes = %d after ten still frames, want 1", f.flushes)
	}
	n.Now = 5
	b.Publish(axRoots(n), []a11y.Announcement{{Text: "muted", Politeness: a11y.Assertive}})
	if f.flushes != 2 {
		t.Fatalf("flushes = %d, want one hop for the frame that changed", f.flushes)
	}
	last := f.notes[len(f.notes)-1]
	if last.kind != axAnnouncement || last.text != "muted" || !last.loud || !last.root {
		t.Errorf("announcement = %v, want an assertive one addressed to the window", last)
	}
}

func TestAXReusedSnapshotStillAnnouncesAndPolls(t *testing.T) {
	oldDetail := a11y.WantsDetail()
	defer a11y.SetWantsDetail(oldDetail)
	f := newAXFake(true)
	b := &Bridge{plat: f, mode: a11y.Auto}
	defer b.Close()
	tree := axRoots(axNode(a11y.RoleButton, "save", "save", a11y.Rect{}))
	b.Publish(tree, nil)
	first := b.frame()
	elem := b.element(axKeyOf(tree.At(0).ID))
	b.Publish(tree, []a11y.Announcement{{Text: "saved", Politeness: a11y.Polite}})
	if b.frame() != first || f.flushes != 2 || f.notes[len(f.notes)-1].text != "saved" {
		t.Fatal("reused tree rebuilt the index or lost an announcement")
	}
	f.on, b.poll = false, 0
	b.Publish(tree, nil)
	if b.frame() != nil || len(f.freed) != 1 || f.freed[0] != elem {
		t.Fatal("reused tree prevented detach cleanup")
	}
	f.on, b.poll = true, 0
	b.Publish(tree, nil)
	if b.frame() == nil || b.frame() == first || b.frame().tree != tree {
		t.Fatal("same tree did not republish on reattach")
	}
}

func TestAXActionsAreOnlyWhatTheNodeClaims(t *testing.T) {
	slider := a11y.Node{Role: a11y.RoleSlider, Actions: a11y.ActionIncrement | a11y.ActionDecrement | a11y.ActionFocus}
	if axAllows(slider, axPress) {
		t.Error("a slider offered a press it never claimed")
	}
	if !axAllows(slider, axIncrement) || !axAllows(slider, axDecrement) {
		t.Error("a slider withheld the actions it claimed")
	}
	// A disabled control is in the tree to be read out, not to be worked:
	// everything but looking at it is refused.
	off := a11y.Node{Role: a11y.RoleButton, Actions: a11y.ActionPress | a11y.ActionFocus, Disabled: true}
	if axAllows(off, axPress) || axAllows(off, axConfirm) {
		t.Error("a disabled button could be pressed")
	}
	if !axAllows(off, axSetFocus) {
		t.Error("a disabled button could not even be focused")
	}
	if axActOf(axConfirm) != a11y.ActionPress || axActOf(axShowMenu) != a11y.ActionExpand {
		t.Error("the AppKit actions map onto the wrong ggui ones")
	}
}

func TestAXPressReachesTheApp(t *testing.T) {
	// The bridge's half of the round trip: an element resolves its node
	// out of the published tree and asks the app to press it. What the app
	// then does to the widget is the other half, and is tested where the
	// widgets are; see TestAXPressRingsTheWidget in the ggui package.
	var got []a11y.Action
	var at []a11y.NodeID
	b := &Bridge{plat: newAXFake(true), mode: a11y.Always,
		act: func(id a11y.NodeID, a a11y.Action) { at, got = append(at, id), append(got, a) }}
	defer b.Close()
	button := axNode(a11y.RoleButton, "ring", "bell", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(40, 20)))
	button.Actions = a11y.ActionPress | a11y.ActionFocus
	b.Publish(axRoots(button), nil)

	node, ok := b.frame().tree.Find(a11y.RoleButton, "ring")
	if !ok {
		t.Fatal("the button is not in the published tree")
	}
	if !axAllows(node.Node, axPress) {
		t.Fatal("the button does not offer a press")
	}
	b.perform(node.ID, a11y.Action{Kind: a11y.ActionPress})
	if len(got) != 1 || got[0].Kind != a11y.ActionPress {
		t.Fatalf("actions = %v, want one press", got)
	}
	if len(at) != 1 || at[0].ID != "bell" {
		t.Errorf("press aimed at %v, want the button", at)
	}
}

func TestAXElementRetainsUnderLock(t *testing.T) {
	f := newAXFake(true)
	b := &Bridge{plat: f, mode: a11y.Always}
	defer b.Close()
	heldLock := false
	f.onRetain = func(uintptr) {
		if b.mu.TryLock() {
			b.mu.Unlock()
			t.Error("retain called without holding b.mu")
		} else {
			heldLock = true
		}
	}
	btn := axNode(a11y.RoleButton, "ok", "ok", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	b.Publish(axRoots(btn), nil)
	e := b.element(axKeyOf(btn.ID))
	if !heldLock || len(f.retained) != 1 || f.retained[0] != e {
		t.Fatalf("retain not invoked under lock: heldLock=%v retained=%v elem=%d", heldLock, f.retained, e)
	}
}

func TestAXListeningAutoPollsWithoutForcingTreeBuild(t *testing.T) {
	f := newAXFake(false)
	b := &Bridge{plat: f, mode: a11y.Auto}
	defer b.Close()
	n := axNode(a11y.RoleButton, "x", "x", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
	for range axPollFrames * 2 {
		if b.Listening() {
			t.Fatal("Listening returned true while no assistive technology was attached")
		}
		b.Publish(axRoots(n), nil)
	}
	if f.asked != 2 {
		t.Fatalf("asked = %d in %d frames, want 2 (no double polling)", f.asked, axPollFrames*2)
	}
	f.on = true
	attached := false
	for range axPollFrames + 1 {
		if b.Listening() {
			attached = true
			b.Publish(axRoots(n), nil)
			break
		}
		b.Publish(axRoots(n), nil)
	}
	if !attached || b.frame() == nil {
		t.Fatalf("attached=%v frame=%v, want immediate publish when AT attaches", attached, b.frame())
	}
}

func TestAXMultiWindowDetailRefcount(t *testing.T) {
	a11y.SetWantsDetail(false)
	f1, f2 := newAXFake(true), newAXFake(true)
	b1 := &Bridge{plat: f1, mode: a11y.Always}
	b2 := &Bridge{plat: f2, mode: a11y.Always}
	t.Cleanup(func() {
		b1.Close()
		b2.Close()
	})
	if bridge.A11yDetailClaimed() || a11y.WantsDetail() {
		t.Fatal("detail already claimed before any bridge published")
	}
	tree := axRoots(axNode(a11y.RoleButton, "x", "x", a11y.Rect{}))
	b1.Publish(tree, nil)
	b2.Publish(tree, nil)
	if !bridge.A11yDetailClaimed() || !a11y.WantsDetail() {
		t.Fatal("WantsDetail/A11yDetailClaimed = false with two active bridges")
	}
	b1.Close()
	// Closing an already-closed bridge must not drop another bridge's claim.
	b1.Close()
	if !bridge.A11yDetailClaimed() || !a11y.WantsDetail() {
		t.Fatal("closing first bridge clobbered WantsDetail for second bridge")
	}
	b2.Close()
	if bridge.A11yDetailClaimed() || a11y.WantsDetail() {
		t.Fatal("WantsDetail/A11yDetailClaimed = true after closing all bridges")
	}

	// Auto-mode detach on one window must preserve the claim of another active window.
	fa, fb := newAXFake(true), newAXFake(true)
	ba := &Bridge{plat: fa, mode: a11y.Auto}
	bb := &Bridge{plat: fb, mode: a11y.Auto}
	t.Cleanup(func() {
		ba.Close()
		bb.Close()
	})
	ba.Publish(tree, nil)
	bb.Publish(tree, nil)
	if !bridge.A11yDetailClaimed() || !a11y.WantsDetail() {
		t.Fatal("Auto bridges did not claim detail on attach")
	}
	fa.on, ba.poll = false, 0
	ba.Publish(tree, nil)
	if !bridge.A11yDetailClaimed() || !a11y.WantsDetail() {
		t.Fatal("detaching first Auto bridge clobbered second Auto bridge's detail claim")
	}
	fb.on, bb.poll = false, 0
	bb.Publish(tree, nil)
	if bridge.A11yDetailClaimed() || a11y.WantsDetail() {
		t.Fatal("detail remained claimed after all Auto bridges detached")
	}
}

type benchNodeSource []a11y.SemNode

func (s benchNodeSource) Len() int         { return len(s) }
func (s benchNodeSource) Parent(i int) int { return s[i].Parent }
func (s benchNodeSource) Same(i int, old *a11y.SemNode) bool {
	cur := &s[i]
	return cur.ID == old.ID &&
		cur.Rect == old.Rect &&
		cur.Full == old.Full &&
		cur.Role == old.Role &&
		cur.Name == old.Name &&
		cur.Value == old.Value &&
		cur.Checked == old.Checked &&
		cur.Expanded == old.Expanded &&
		cur.Selected == old.Selected &&
		cur.Disabled == old.Disabled &&
		cur.Now == old.Now
}
func (s benchNodeSource) Fill(i int, dst *a11y.SemNode) { *dst = s[i] }

func BenchmarkPublishOneChange(b *testing.B) {
	const n = 10000
	nodes := make([]a11y.SemNode, n)
	nodes[0] = axNode(a11y.RoleWindow, "Main", "root", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(800, 600)))
	nodes[0].Parent = -1
	for i := 1; i < n; i++ {
		r := a11y.Rct(a11y.Pt(0, float64(i)*20), a11y.Sz(200, 20))
		nodes[i] = axNode(a11y.RoleCheckbox, "item", i, r)
		nodes[i].Parent = 0
		nodes[i].Checked = a11y.TriOff
	}
	var bl a11y.Builder
	t0 := bl.Build(nil, benchNodeSource(nodes), 1)
	nodes[5000].Checked = a11y.TriOn
	t1 := bl.Build(t0, benchNodeSource(nodes), 1)

	fake := newAXFake(true)
	br := &Bridge{plat: fake, mode: a11y.Always}
	defer br.Close()
	br.Publish(t0, nil)
	trees := [2]*a11y.SemTree{t1, t0}

	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		fake.notes = fake.notes[:0]
		br.Publish(trees[i&1], nil)
		i++
	}
}

// axDiffReference is the ground-truth O(N) diff against fresh full frames,
// used to verify that incremental frames and page-skipping axDiff match bit-for-bit.
func axDiffReference(prevTree, nextTree *a11y.SemTree) []axNote {
	prev := newAXFrameFull(prevTree)
	next := newAXFrameFull(nextTree)
	var layout bool
	var values, selections []axNote
	for i := range next.tree.Len() {
		n := next.tree.Ref(i)
		k := axKeyOf(n.ID)
		j, was := prev.base[k]
		if !was || next.base[k] != int32(i) {
			layout = layout || !was
			continue
		}
		o := prev.tree.Ref(int(j))
		if axSpeaks(o.Node, n.Node) {
			values = append(values, axNote{kind: axValueChanged, key: k})
		}
		if o.Selected != n.Selected {
			selections = append(selections, axParentNote(next, n))
		}
	}
	layout = layout || len(prev.base) != len(next.base)
	var out []axNote
	if layout {
		out = append(out, axNote{kind: axLayoutChanged, root: true})
	}
	out = append(out, values...)
	out = append(out, selections...)
	if before, now := axFocusKey(prev), axFocusKey(next); before != now {
		if _, ok := next.tree.Focused(); ok {
			out = append(out, axNote{kind: axFocusChanged, key: now})
		}
	}
	return out
}

func assertFrameMatchesFull(t *testing.T, label string, got *axFrame) {
	t.Helper()
	ref := newAXFrameFull(got.tree)
	if got.count != len(ref.base) {
		t.Fatalf("%s: count=%d, want %d", label, got.count, len(ref.base))
	}
	for k, wantIdx := range ref.base {
		gotIdx, ok := got.lookup(k)
		if !ok || gotIdx != wantIdx {
			t.Fatalf("%s: lookup(%v) = (%d, %v), want (%d, true)", label, k, gotIdx, ok, wantIdx)
		}
	}
	// Also verify removed keys in delta do not leak back as live.
	for k, v := range got.delta {
		_, inRef := ref.base[k]
		_, inGot := got.lookup(k)
		if inGot != inRef {
			t.Fatalf("%s: delta key %v (val=%d): lookup=%v, ref=%v", label, k, v, inGot, inRef)
		}
	}
}

func TestAXIncrementalFrameAndPageSkipDiff(t *testing.T) {
	t.Parallel()
	const n = 500
	nodes := make([]a11y.SemNode, n)
	nodes[0] = axNode(a11y.RoleList, "Root", "root", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(400, 10000)))
	nodes[0].Parent = -1
	for i := 1; i < n; i++ {
		r := a11y.Rct(a11y.Pt(0, float64(i)*20), a11y.Sz(200, 20))
		nodes[i] = axNode(a11y.RoleOption, fmt.Sprintf("item-%d", i), fmt.Sprintf("k-%d", i), r)
		nodes[i].Parent = 0
	}

	var bl a11y.Builder
	fake := newAXFake(true)
	br := &Bridge{plat: fake, mode: a11y.Always}
	defer br.Close()

	focus := 1
	prevTree := bl.Build(nil, benchNodeSource(nodes), focus)
	br.Publish(prevTree, nil)
	assertFrameMatchesFull(t, "initial", br.frame())

	// Intern elements across pages so sweep/sweepKeys are exercised too.
	e1 := br.element(axKeyOf(nodes[1].ID))
	e200 := br.element(axKeyOf(nodes[200].ID))
	if e1 == 0 || e200 == 0 {
		t.Fatal("failed to intern elements")
	}

	step := func(name string, nextFocus int) {
		t.Helper()
		fake.notes = nil
		nextTree := bl.Build(prevTree, benchNodeSource(nodes), nextFocus)
		want := axDiffReference(prevTree, nextTree)
		br.Publish(nextTree, nil)
		assertFrameMatchesFull(t, name, br.frame())
		if !slices.Equal(fake.notes, want) {
			t.Fatalf("%s: notes =\n  %v\nwant\n  %v", name, fake.notes, want)
		}
		prevTree = nextTree
		focus = nextFocus
	}

	// 1. Value + Selected change on 1 node (keys unchanged -> zero delta).
	nodes[200].Value = "updated"
	nodes[200].Selected = true
	step("value+selected change", focus)
	if br.frame().delta != nil {
		t.Fatalf("expected nil delta when no keys changed, got len=%d", len(br.frame().delta))
	}

	// 2. Focus-only change (0 changed pages).
	step("focus only", 200)

	// 3. Replace key of node 1 (removes old key, sweeps e1 via sweepKeys).
	oldKey1 := axKeyOf(nodes[1].ID)
	nodes[1].ID.ID = "k-1-renamed"
	step("replace key 1", focus)
	if len(fake.freed) != 1 || fake.freed[0] != e1 {
		t.Fatalf("freed = %v, want [%d]", fake.freed, e1)
	}
	if br.element(oldKey1) != 0 {
		t.Fatal("old key 1 still resolves after removal")
	}

	// 4. Restore key of node 1 back to base key (delta should clean up to nil).
	nodes[1].ID.ID = "k-1"
	step("restore key 1", focus)

	// 5. Collision across changed page 0 and shared page 3 (node 200):
	//    Give node 2 (page 0) the SAME key as node 200 (page 3), with different Value and Selected.
	nodes[2].ID.ID = nodes[200].ID.ID
	nodes[2].Value = "shadow"
	nodes[2].Selected = false
	step("introduce earlier collision on page 0", focus)
	if idx, ok := br.frame().lookup(axKeyOf(nodes[200].ID)); !ok || idx != 2 {
		t.Fatalf("collision winner = (%d, %v), want (2, true)", idx, ok)
	}

	// 6. Now unmask the collision on page 0 while page 3 stays SHARED!
	//    Node 2 changes away from k-200 -> node 200 on shared page 3 becomes winner again
	//    and its Value ("updated") and Selected (true) differ from old winner node 2 ("shadow", false)!
	nodes[2].ID.ID = "k-2-restored"
	step("unmask collision into shared page 3", focus)
	if idx, ok := br.frame().lookup(axKeyOf(nodes[200].ID)); !ok || idx != 200 {
		t.Fatalf("unmasked winner = (%d, %v), want (200, true)", idx, ok)
	}

	// 7. Introduce a later collision on page 5 (node 350) colliding with shared page 3 (node 200).
	nodes[350].ID.ID = nodes[200].ID.ID
	step("introduce later collision on page 5", focus)
	if idx, ok := br.frame().lookup(axKeyOf(nodes[200].ID)); !ok || idx != 200 {
		t.Fatalf("later collision should keep winner 200, got (%d, %v)", idx, ok)
	}
	nodes[350].ID.ID = "k-350"
	step("remove later collision on page 5", focus)

	// 8. Delta compaction: mutate > axDeltaLimit distinct keys one by one.
	for i := 1; i <= axDeltaLimit+10; i++ {
		nodes[i].ID.ID = fmt.Sprintf("k-%d-v2", i)
		step(fmt.Sprintf("compact-%d", i), focus)
	}
	if len(br.frame().delta) > axDeltaLimit {
		t.Fatalf("delta exceeded limit: %d > %d", len(br.frame().delta), axDeltaLimit)
	}

	// 9. Node insert/remove/shift (length changes).
	extra := axNode(a11y.RoleOption, "extra", "extra", a11y.Rct(a11y.Pt(0, 99999), a11y.Sz(200, 20)))
	extra.Parent = 0
	nodes = append(nodes, extra)
	step("append node", focus)
	nodes = nodes[:len(nodes)-2]
	step("remove two nodes", focus)
}

func TestAXConcurrentReadersDuringIncrementalPublish(t *testing.T) {
	t.Parallel()
	const n = 300
	nodes := make([]a11y.SemNode, n)
	nodes[0] = axNode(a11y.RoleWindow, "Main", "root", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(400, 400)))
	nodes[0].Parent = -1
	for i := 1; i < n; i++ {
		r := a11y.Rct(a11y.Pt(0, float64(i)*10), a11y.Sz(100, 10))
		nodes[i] = axNode(a11y.RoleButton, "b", i, r)
		nodes[i].Parent = 0
	}

	var bl a11y.Builder
	fake := newAXFake(true)
	br := &Bridge{plat: fake, mode: a11y.Always}
	defer br.Close()

	prev := bl.Build(nil, benchNodeSource(nodes), 1)
	br.Publish(prev, nil)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for r := range 4 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				f := br.frame()
				if f == nil {
					continue
				}
				k := axKey{id: (i+id*17)%n + 1, role: a11y.RoleButton}
				_, _ = f.at(k)
				_ = br.element(k)
			}
		}(r)
	}

	for step := range 200 {
		idx := (step % (n - 1)) + 1
		if step%3 == 0 {
			nodes[idx].Now = float64(step)
		} else {
			nodes[idx].ID.ID = n + step
		}
		next := bl.Build(prev, benchNodeSource(nodes), idx)
		br.Publish(next, nil)
		prev = next
	}
	close(stop)
	wg.Wait()
}

func TestAXElementRechecksTreeUnderLockOnRemoveAndClose(t *testing.T) {
	for _, closeMode := range []bool{false, true} {
		name := "incremental-remove"
		if closeMode {
			name = "close"
		}
		t.Run(name, func(t *testing.T) {
			fake := newAXFake(true)
			b := &Bridge{plat: fake, mode: a11y.Always}
			defer b.Close()

			n1 := axNode(a11y.RoleButton, "keep", "keep", a11y.Rct(a11y.Pt(0, 0), a11y.Sz(10, 10)))
			n2 := axNode(a11y.RoleButton, "gone", "gone", a11y.Rct(a11y.Pt(0, 20), a11y.Sz(10, 10)))
			k := axKeyOf(n2.ID)
			b.Publish(axRoots(n1, n2), nil)

			// Hold b.mu so element(k) passes the outer f.lookup(k) check and blocks
			// waiting for b.mu.Lock(), then swap b.cur to a frame without k (or nil)
			// before unlocking b.mu.
			b.mu.Lock()
			resCh := make(chan uintptr, 1)
			go func() {
				resCh <- b.element(k)
			}()
			for range 16 {
				runtime.Gosched()
			}
			if closeMode {
				b.cur.Store(nil)
			} else {
				f2 := newAXFrame(axRoots(n1))
				b.cur.Store(f2)
			}
			b.mu.Unlock()

			if got := <-resCh; got != 0 {
				t.Fatalf("element(k) = %d after %s before lock, want 0", got, name)
			}
			b.mu.Lock()
			leaked := len(b.elems.byKey)
			b.mu.Unlock()
			if leaked != 0 || len(fake.made) != 0 {
				t.Fatalf("leaked native element: byKey=%d made=%d", leaked, len(fake.made))
			}
		})
	}

	// Concurrent stress under -race: element(k) racing with incremental Publish
	// removals and Close must never leave leaked elements after Close.
	var mu sync.Mutex
	fake := newAXFake(true)
	safeFake := &syncAXFake{inner: fake, mu: &mu}
	b := &Bridge{plat: safeFake, mode: a11y.Always}
	const n = 32
	nodes := make([]a11y.SemNode, n)
	for i := range n {
		nodes[i] = axNode(a11y.RoleButton, fmt.Sprintf("b%d", i), i+1, a11y.Rct(a11y.Pt(0, float64(i)*10), a11y.Sz(50, 10)))
	}
	var bl a11y.Builder
	prev := bl.Build(nil, benchNodeSource(nodes), -1)
	b.Publish(prev, nil)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			_ = b.element(axKey{id: (i % n) + 1, role: a11y.RoleButton})
		}
	}()
	for step := range 100 {
		idx := step % n
		nodes[idx].ID.ID = n + step + 1
		next := bl.Build(prev, benchNodeSource(nodes), -1)
		b.Publish(next, nil)
		prev = next
	}
	b.Close()
	close(stop)
	wg.Wait()

	b.mu.Lock()
	remaining := len(b.elems.byKey)
	b.mu.Unlock()
	mu.Lock()
	made, freed := len(fake.made), len(fake.freed)
	mu.Unlock()
	if remaining != 0 || made != freed {
		t.Fatalf("leaked elements after concurrent Publish/Close: remaining=%d made=%d freed=%d", remaining, made, freed)
	}
}

type syncAXFake struct {
	inner *axFake
	mu    *sync.Mutex
}

func (s *syncAXFake) setWindow(b *Bridge, w *ggwd.Window) { s.inner.setWindow(b, w) }
func (s *syncAXFake) close()                              { s.inner.close() }
func (s *syncAXFake) active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inner.active()
}
func (s *syncAXFake) element(handle int64) uintptr {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inner.element(handle)
}
func (s *syncAXFake) retain(elem uintptr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inner.retain(elem)
}
func (s *syncAXFake) release(elems []uintptr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inner.release(elems)
}
func (s *syncAXFake) notify(notes []axNote) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inner.notify(notes)
}

// Package a11ybridge hands the tree a ggui frame publishes, in the a11y
// package's vocabulary, to the platform's accessibility API: macOS through
// NSAccessibility and Windows through UI Automation, both without cgo.
// Everywhere else the bridge is absent and costs nothing.
//
// A new platform is a new file in this package. The seam it fills is the
// axPlatform interface in bridge.go, which is unexported: the bridge and its
// platform halves are one unit, so a platform is added here rather than
// implemented from outside.
package a11ybridge

import (
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ggstaxx/ggwd"
	"github.com/ironpark/ggui/internal/a11y"
	"github.com/ironpark/ggui/internal/bridge"
	"github.com/ironpark/ggui/internal/platform/remotedisplay"
)

// A platform accessibility bridge is the far side of the tree semantics.go
// builds: VoiceOver, and every other assistive technology, does not read
// widgets, it reads a tree of platform objects that answer questions about
// themselves. This file is the half of that bridge which is plain Go --
// which node an object stands for, what role it claims, where it sits on
// screen, and which objects a frame created or retired -- so that all of it
// can be tested without an assistive technology running, or indeed a
// window. The platform half lives behind axPlatform, one file per platform,
// and does nothing but make objects and hand them notifications.
//
// Two rules shape everything here. The first is that queries arrive on the
// operating system's main thread, synchronously, while ggfx runs
// frames on a goroutine of its own, so an answer must come from the last
// published SemTree and never from work posted to the frame. The second is
// that an assistive technology holds onto the objects it is given and
// compares them: a node that is still there must hand back the same object
// it did last frame, or focus and the reading position jump. Hence the
// element cache below, which is keyed by identity and swept once a frame.

// axKey identifies a node from frame to frame, as NodeID does, but as
// something a map will take: NodeID.ID is whatever a widget's Key setter
// took and may be a slice, which would panic a lookup. A node with an identity
// is keyed by it alone, so that moving does not make it a different
// element; one without is keyed by the bounds it painted, which is the only
// handle on it there is.
type axKey struct {
	id   any
	rect a11y.Rect
	role a11y.Role
}

// axKeyOf reduces a NodeID to a cache key.
func axKeyOf(id a11y.NodeID) axKey {
	if k := a11y.Key(id.ID); k != nil {
		return axKey{id: k, role: id.Role}
	}
	return axKey{rect: id.Rect, role: id.Role}
}

// axDeltaLimit bounds how many entries an incremental overlay may hold before
// compacting into a fresh base map.
const axDeltaLimit = 256

// axFrame is one published tree together with the lookup the bridge needs
// to answer a query about it: element to node, in one step rather than a
// scan. Like the tree, it is finished when it is stored and never written
// again, so the main thread may read it without a lock.
//
// Incremental frames share base (and delta/dups when unchanged) with their
// predecessor, storing only changed keys in a small immutable delta overlay
// where a negative index marks a removed key.
type axFrame struct {
	tree  *a11y.SemTree
	base  map[axKey]int32
	delta map[axKey]int32
	count int
	dups  map[axKey]struct{} // conservative superset of keys appearing >= 2 times in tree
}

// newAXFrame indexes a tree by cache key. Two nodes can collide -- an
// unidentified node keys on its bounds, and a container exactly filling its
// one child shares them -- in which case the first, which is the outer one,
// wins; the loser is simply not reachable as an element of its own.
func newAXFrame(t *a11y.SemTree) *axFrame {
	return newAXFrameFull(t)
}

func newAXFrameFull(t *a11y.SemTree) *axFrame {
	n := t.Len()
	base := make(map[axKey]int32, n)
	var dups map[axKey]struct{}
	for i := range n {
		k := axKeyOf(t.Ref(i).ID)
		if _, dup := base[k]; !dup {
			base[k] = int32(i)
		} else {
			if dups == nil {
				dups = make(map[axKey]struct{})
			}
			dups[k] = struct{}{}
		}
	}
	return &axFrame{tree: t, base: base, count: len(base), dups: dups}
}

// newAXFrameFrom builds an immutable frame for next, reusing prev's base index
// when next shares most pages with prev.tree. When incremental is true, removed
// holds the exact set of keys that were live in prev and absent from next.
func newAXFrameFrom(prev *axFrame, next *a11y.SemTree) (f *axFrame, removed []axKey, incremental bool) {
	if prev == nil || prev.tree.Len() != next.Len() || prev.tree.PageCount() != next.PageCount() {
		return newAXFrameFull(next), nil, false
	}
	np := next.PageCount()
	maxChanged := max(1, np/4)
	var changedBuf [16]int
	changed := changedBuf[:0]
	for p := range np {
		if !next.SamePage(prev.tree, p) {
			changed = append(changed, p)
			if len(changed) > maxChanged {
				return newAXFrameFull(next), nil, false
			}
		}
	}
	if len(changed) == 0 {
		return &axFrame{
			tree:  next,
			base:  prev.base,
			delta: prev.delta,
			count: prev.count,
			dups:  prev.dups,
		}, nil, true
	}

	// Fast path: if every node on every changed page kept the exact same key
	// (e.g. a value, checked, expanded, selected, or name update), the entire
	// key index is unchanged and requires zero map allocations.
	keysUnchanged := true
	for _, p := range changed {
		lo, hi := next.PageRange(p)
		for i := lo; i < hi; i++ {
			if axKeyOf(prev.tree.Ref(i).ID) != axKeyOf(next.Ref(i).ID) {
				keysUnchanged = false
				break
			}
		}
		if !keysUnchanged {
			break
		}
	}
	if keysUnchanged {
		return &axFrame{
			tree:  next,
			base:  prev.base,
			delta: prev.delta,
			count: prev.count,
			dups:  prev.dups,
		}, nil, true
	}

	newInChanged := make(map[axKey]int32, len(changed)*8)
	var newDups []axKey
	for _, p := range changed {
		lo, hi := next.PageRange(p)
		for i := lo; i < hi; i++ {
			k := axKeyOf(next.Ref(i).ID)
			if _, dup := newInChanged[k]; !dup {
				newInChanged[k] = int32(i)
			} else {
				newDups = append(newDups, k)
			}
		}
	}

	var delta map[axKey]int32
	ensureDelta := func() {
		if delta == nil {
			delta = make(map[axKey]int32, len(prev.delta)+8)
			for k, v := range prev.delta {
				delta[k] = v
			}
		}
	}
	count := prev.count

	processKey := func(k axKey, newIdx int32, inNewChanged bool) bool {
		oldIdx, hadOld := prev.lookup(k)
		var wantIdx int32
		var wantPresent bool
		switch {
		case !hadOld:
			wantIdx, wantPresent = newIdx, true
		case next.SamePageAt(prev.tree, int(oldIdx)):
			if inNewChanged {
				newDups = append(newDups, k)
				wantIdx, wantPresent = min(oldIdx, newIdx), true
			} else {
				wantIdx, wantPresent = oldIdx, true
			}
		default:
			if inNewChanged && newIdx <= oldIdx {
				wantIdx, wantPresent = newIdx, true
			} else {
				if _, wasDup := prev.dups[k]; wasDup {
					return false
				}
				if inNewChanged {
					wantIdx, wantPresent = newIdx, true
				} else {
					wantIdx, wantPresent = -1, false
				}
			}
		}
		if wantPresent == hadOld && (!wantPresent || wantIdx == oldIdx) {
			return true
		}
		ensureDelta()
		if wantPresent {
			if !hadOld {
				count++
			}
			if baseIdx, inBase := prev.base[k]; inBase && baseIdx == wantIdx {
				delete(delta, k)
			} else {
				delta[k] = wantIdx
			}
		} else {
			count--
			removed = append(removed, k)
			if _, inBase := prev.base[k]; inBase {
				delta[k] = -1
			} else {
				delete(delta, k)
			}
		}
		return true
	}

	for k, newIdx := range newInChanged {
		if !processKey(k, newIdx, true) {
			return newAXFrameFull(next), nil, false
		}
	}
	var seenOld map[axKey]struct{}
	for _, p := range changed {
		lo, hi := prev.tree.PageRange(p)
		for i := lo; i < hi; i++ {
			k := axKeyOf(prev.tree.Ref(i).ID)
			if _, inNew := newInChanged[k]; inNew {
				continue
			}
			if _, done := seenOld[k]; done {
				continue
			}
			if seenOld == nil {
				seenOld = make(map[axKey]struct{}, 8)
			}
			seenOld[k] = struct{}{}
			if !processKey(k, -1, false) {
				return newAXFrameFull(next), nil, false
			}
		}
	}
	if len(delta) > axDeltaLimit {
		return newAXFrameFull(next), nil, false
	}

	dups := prev.dups
	clonedDups := false
	for _, k := range newDups {
		if _, ok := dups[k]; !ok {
			if !clonedDups {
				dups = make(map[axKey]struct{}, len(prev.dups)+len(newDups))
				for dk := range prev.dups {
					dups[dk] = struct{}{}
				}
				clonedDups = true
			}
			dups[k] = struct{}{}
		}
	}
	outDelta := prev.delta
	if delta != nil {
		if len(delta) == 0 {
			outDelta = nil
		} else {
			outDelta = delta
		}
	}
	return &axFrame{
		tree:  next,
		base:  prev.base,
		delta: outDelta,
		count: count,
		dups:  dups,
	}, removed, true
}

func (f *axFrame) lookup(k axKey) (int32, bool) {
	if f.delta != nil {
		if i, ok := f.delta[k]; ok {
			if i < 0 {
				return 0, false
			}
			return i, true
		}
	}
	i, ok := f.base[k]
	return i, ok
}

// at returns the node a key names, if the frame still holds one.
func (f *axFrame) at(k axKey) (a11y.SemNode, bool) {
	i, ok := f.lookup(k)
	if !ok {
		return a11y.SemNode{}, false
	}
	return f.tree.At(int(i)), true
}

// axPlatform is everything the bridge needs from the operating system.
// Nothing above this line knows what an Objective-C object is, and nothing
// below it knows what a widget is.
type axPlatform interface {
	// setWindow attaches the platform tree to w's native window, and close
	// detaches it before the window goes away.
	setWindow(b *Bridge, w *ggwd.Window)
	close()
	// active reports whether an assistive technology is attached. It is
	// asked once a second rather than once a frame, since it is the one
	// call the bridge makes while nothing is listening.
	active() bool
	// element makes a fresh accessibility object standing for handle, and
	// returns it retained by the bridge cache. It is only ever called from the
	// platform's own thread, in the middle of answering a query, so that no
	// object is created off it.
	element(handle int64) uintptr
	// retain takes a caller-owned (or platform-autoreleased) reference to elem
	// while the bridge holds b.mu, preventing a concurrent sweep+release on the
	// frame goroutine from freeing elem before the caller uses it.
	retain(elem uintptr)
	// release drops the bridge's reference to elements whose nodes are
	// gone. It may be called from the frame goroutine and must marshal
	// itself to wherever the platform requires.
	release(elems []uintptr)
	// notify delivers a frame's worth of notifications. It is called from
	// the frame goroutine, at most once a frame and never with an empty
	// list, so a platform that must hop to a particular thread to post
	// them pays for exactly one hop per frame that had something to say.
	notify(notes []axNote)
}

// axPollFrames is how often Auto asks whether an assistive
// technology has attached: once a second at sixty frames, which is far
// cheaper than asking every frame and far quicker than the user can notice.
const axPollFrames = 60

// Bridge holds the published tree and the element cache between the frame
// goroutine, which writes them, and the platform's thread, which reads
// them. The tree goes through an atomic pointer because a query must never
// wait for a frame; the cache goes behind a mutex because both sides change
// it, and the critical sections are short and call nothing that could block.
type Bridge struct {
	plat   axPlatform
	remote *remoteAX
	mode   a11y.Mode
	on     bool
	polled bool
	poll   int

	cur atomic.Pointer[axFrame]

	// prev is last frame's, for the diff. Only the frame goroutine
	// touches it, so it needs neither the lock nor the atomic.
	prev *axFrame
	act  func(a11y.NodeID, a11y.Action)

	mu    sync.Mutex
	elems axElems

	onQuery atomic.Pointer[func()]
}

// Start binds the bridge to its platform (or to the remote semantics channel
// when running under a remote viewer). It is called once, from the first
// frame, because the platform half needs a window to attach to and there is
// none before Run. act is what an assistive technology's request to press or
// focus something ends up calling; the bridge takes the function rather than
// the App so that nothing here has to know what an App is.
func (b *Bridge) Start(act func(a11y.NodeID, a11y.Action), mode a11y.Mode) {
	b.mode = mode
	if mode == a11y.Off {
		return
	}
	if remotedisplay.On() {
		b.act = act
		b.remote = newRemoteAX(b)
		return
	}
	b.plat = newAXPlatform()
	if b.plat != nil {
		b.act = act
	}
}

// SetWindow binds this bridge to its owning window. Call after Start and before
// publishing its first tree.
func (b *Bridge) SetWindow(w *ggwd.Window) {
	if b.remote != nil {
		b.remote.setWindow(w)
		return
	}
	if b.plat != nil {
		b.plat.setWindow(b, w)
	}
}

// Close detaches native callbacks and retires the tree before its window closes.
func (b *Bridge) Close() {
	b.setOn(false)
	b.clear()
	if b.remote != nil {
		b.remote.close()
	}
	if b.plat != nil {
		b.plat.close()
	}
}

// Reset clears the published tree and retired elements without detaching the
// window's platform accessibility handlers, for reusing a host window across
// attached remote apps.
func (b *Bridge) Reset() {
	b.clear()
	if b.remote != nil {
		b.remote.clear()
	}
}

// Publish makes t the tree every query is answered from, retires the
// elements of the nodes that are no longer in it, and hands the platform
// what changed along with whatever Announce queued. It runs at the end of a
// frame, on the frame goroutine, and returns without waiting for anything.
//
// notices is drained by the caller whether or not the bridge is listening,
// so that an app nobody is reading does not accumulate a queue of things it
// will never say.
func (b *Bridge) Publish(t *a11y.SemTree, notices []a11y.Announcement) {
	if b.remote != nil {
		if !b.Listening() {
			b.remote.clear()
			return
		}
		b.remote.publish(t, notices, b.mode == a11y.Always)
		return
	}
	if b.plat == nil || !b.enabled() {
		b.prev = nil
		return
	}
	b.publishLocal(t, notices)
}

// PublishForced publishes t and notices directly into the local platform
// bridge even when mode is Auto and no screen reader is active. Used by the
// remote viewer when an attached app explicitly runs in a11y.Always mode.
func (b *Bridge) PublishForced(t *a11y.SemTree, notices []a11y.Announcement) {
	if b.plat == nil {
		return
	}
	b.publishLocal(t, notices)
}

func (b *Bridge) publishLocal(t *a11y.SemTree, notices []a11y.Announcement) {
	// Still poll for attach/detach above and deliver announcements below:
	// neither depends on whether the semantic description changed.
	if b.prev != nil && b.prev.tree == t {
		if notes := axSpeak(notices); len(notes) > 0 {
			b.plat.notify(notes)
		}
		return
	}
	f, removed, incremental := newAXFrameFrom(b.prev, t)
	notes := append(axDiff(b.prev, f), axSpeak(notices)...)
	b.cur.Store(f)
	b.prev = f
	var gone []uintptr
	if !incremental {
		b.mu.Lock()
		gone = b.elems.sweep(f)
		b.mu.Unlock()
	} else if len(removed) > 0 {
		b.mu.Lock()
		gone = b.elems.sweepKeys(removed)
		b.mu.Unlock()
	}
	if len(gone) > 0 {
		b.plat.release(gone)
	}
	if len(notes) > 0 {
		b.plat.notify(notes)
	}
}

// Listening reports whether the next Publish will use its tree: an
// assistive technology is attached, or mode is Always. In Auto mode while
// quiet, it checks active() every axPollFrames frames directly rather than
// forcing a full SemTree build when nothing is listening.
func (b *Bridge) Listening() bool {
	if b.remote != nil {
		on := b.remote.listening(b.mode)
		b.setOn(on)
		return on
	}
	if b.plat == nil || b.mode == a11y.Off {
		return false
	}
	if b.mode == a11y.Always {
		return true
	}
	if b.on {
		return true
	}
	b.polled = true
	if b.poll > 0 {
		b.poll--
		return false
	}
	b.poll = axPollFrames
	b.setOn(b.plat.active())
	return b.on
}

// SetOnQuery registers an optional callback invoked when the platform queries
// the host window's accessibility tree while no tree has been published yet.
// Used by the remote viewer to wake an idle app and request semantics on
// demand when an assistive technology attaches.
func (b *Bridge) SetOnQuery(fn func()) {
	if fn == nil {
		b.onQuery.Store(nil)
		return
	}
	b.onQuery.Store(&fn)
}

func (b *Bridge) notifyQuery() {
	if p := b.onQuery.Load(); p != nil && *p != nil {
		(*p)()
	}
}

// PollActive reports whether a local assistive technology is attached,
// re-checking the platform every axPollFrames calls regardless of whether it
// was previously active or idle. Used by the remote viewer to emit both
// SemanticsWanted(true) and SemanticsWanted(false) transitions even while an
// attached app is idle.
func (b *Bridge) PollActive() bool {
	if b.plat == nil || b.mode == a11y.Off {
		return false
	}
	if b.poll > 0 {
		b.poll--
		return b.on
	}
	b.poll = axPollFrames
	b.setOn(b.plat.active())
	return b.on
}

// PollActiveNow immediately checks whether a local assistive technology is
// attached, bypassing the axPollFrames cooldown.
func (b *Bridge) PollActiveNow() bool {
	if b.plat == nil || b.mode == a11y.Off {
		return false
	}
	b.poll = axPollFrames
	b.setOn(b.plat.active())
	return b.on
}

// enabled reports whether the bridge should do the frame's work, asking the
// platform every axPollFrames frames rather than every frame. Turning off
// drops the tree and every element with it, so that nothing is held once
// the last assistive technology detaches.
func (b *Bridge) enabled() bool {
	if b.mode == a11y.Off {
		return false
	}
	if b.polled {
		b.polled = false
		return b.on
	}
	if b.poll > 0 {
		b.poll--
		return b.on
	}
	// The poll runs in Always too, and its answer is thrown
	// away: asking is also what gives the platform half its chance to
	// attach itself to the window, which it can only do from the thread
	// that owns one.
	b.poll = axPollFrames
	b.setOn(b.plat.active() || b.mode == a11y.Always)
	return b.on
}

// setOn transitions b.on, keeping the process-wide text detail reference count
// balanced across multiple windows and clearing retired elements on detach.
func (b *Bridge) setOn(on bool) {
	if on == b.on {
		return
	}
	b.on = on
	if on {
		bridge.AcquireA11yDetail()
	} else {
		bridge.ReleaseA11yDetail()
		b.clear()
		if b.remote != nil {
			b.remote.clear()
		}
	}
}

// clear retires every element and forgets the tree, for when the bridge
// goes quiet.
func (b *Bridge) clear() {
	b.cur.Store(nil)
	b.prev = nil
	b.mu.Lock()
	gone := b.elems.sweep(nil)
	b.mu.Unlock()
	if b.plat != nil && len(gone) > 0 {
		b.plat.release(gone)
	}
}

// frame returns the tree queries are being answered from, or nil before the
// first one.
func (b *Bridge) frame() *axFrame { return b.cur.Load() }

// element returns the platform object standing for the node key names,
// making it on the spot if this is the first time it has been asked for,
// and 0 when the node is no longer in the tree. The platform retains the
// object while b.mu is held so a concurrent sweep cannot free it before the
// caller uses it. It is called from the platform's thread, which is where
// an object may be made.
func (b *Bridge) element(k axKey) uintptr {
	f := b.cur.Load()
	if f == nil || b.plat == nil {
		return 0
	}
	if _, ok := f.lookup(k); !ok {
		return 0
	}
	b.mu.Lock()
	f = b.cur.Load()
	if f == nil || b.plat == nil {
		b.mu.Unlock()
		return 0
	}
	if _, ok := f.lookup(k); !ok {
		b.mu.Unlock()
		return 0
	}
	e := b.elems.intern(k, b.plat.element)
	if e != 0 {
		b.plat.retain(e)
	}
	b.mu.Unlock()
	return e
}

// node returns the node an element handle stands for, as the tree last
// published it. An element an assistive technology kept past the life of
// its node resolves to nothing, which is the honest answer.
func (b *Bridge) node(handle int64) (a11y.SemNode, bool) {
	f := b.frame()
	if f == nil {
		return a11y.SemNode{}, false
	}
	b.mu.Lock()
	k, ok := b.elems.keyOf(handle)
	b.mu.Unlock()
	if !ok {
		return a11y.SemNode{}, false
	}
	return f.at(k)
}

// perform hands an action to the app, which queues it onto the frame
// goroutine and returns at once. Nothing here waits for it: see the note on
// actions in semantics.go for why waiting is the one thing that deadlocks.
func (b *Bridge) perform(id a11y.NodeID, a a11y.Action) {
	if b.act != nil {
		b.act(id, a)
	}
}

// axElems is the element cache: one platform object per live node, held
// across frames so that an unchanged node hands back the object it handed
// back last time. Objects are addressed by a handle rather than a pointer,
// so that the platform side can carry an integer in an instance variable
// and nothing has to pin a Go value for the operating system.
//
// A handle is a slot index and a generation. Slots are reused, because a
// long-lived window builds and discards elements without end, and the
// generation is what keeps a handle from an element the bridge released --
// which the assistive technology may still be holding -- from resolving to
// whatever node took the slot afterwards.
type axElems struct {
	slots []axSlot
	free  []int32
	byKey map[axKey]int64
}

type axSlot struct {
	gen  uint32
	key  axKey
	elem uintptr
	live bool
}

// axPack and axUnpack convert between a handle and the slot and generation
// inside it.
func axPack(slot int32, gen uint32) int64 { return int64(gen)<<32 | int64(uint32(slot)) }

func axUnpack(handle int64) (slot int32, gen uint32) {
	return int32(uint32(handle)), uint32(handle >> 32)
}

// intern returns the element for key, calling build to make one the first
// time. build is given the handle the element must carry, so that the
// object can be born knowing which node it is.
func (e *axElems) intern(key axKey, build func(handle int64) uintptr) uintptr {
	if h, ok := e.byKey[key]; ok {
		slot, _ := axUnpack(h)
		return e.slots[slot].elem
	}
	var slot int32
	if n := len(e.free); n > 0 {
		slot, e.free = e.free[n-1], e.free[:n-1]
		e.slots[slot].gen++
	} else {
		slot = int32(len(e.slots))
		e.slots = append(e.slots, axSlot{gen: 1})
	}
	s := &e.slots[slot]
	s.key, s.live = key, true
	h := axPack(slot, s.gen)
	s.elem = build(h)
	if e.byKey == nil {
		e.byKey = make(map[axKey]int64)
	}
	e.byKey[key] = h
	return s.elem
}

// keyOf returns the node key a handle names, or false when the element has
// been retired or the handle was never one of ours.
func (e *axElems) keyOf(handle int64) (axKey, bool) {
	slot, gen := axUnpack(handle)
	if slot < 0 || int(slot) >= len(e.slots) {
		return axKey{}, false
	}
	s := &e.slots[slot]
	if !s.live || s.gen != gen {
		return axKey{}, false
	}
	return s.key, true
}

// sweep retires every element whose node is not in live and returns them
// for the platform to release. Nothing is compared but liveness: an
// element answers from the published tree every time it is asked, so a node
// whose name, value or bounds changed needs no new object and no update.
func (e *axElems) sweep(live *axFrame) []uintptr {
	if len(e.byKey) == 0 {
		return nil
	}
	var gone []uintptr
	for key, h := range e.byKey {
		if live != nil {
			if _, ok := live.lookup(key); ok {
				continue
			}
		}
		slot, _ := axUnpack(h)
		s := &e.slots[slot]
		gone = append(gone, s.elem)
		s.key, s.elem, s.live = axKey{}, 0, false
		e.free = append(e.free, slot)
		delete(e.byKey, key)
	}
	return gone
}

// sweepKeys retires only the elements named in removed, used when an
// incremental publish knows the exact set of keys that left the tree.
func (e *axElems) sweepKeys(removed []axKey) []uintptr {
	if len(e.byKey) == 0 {
		return nil
	}
	var gone []uintptr
	for _, key := range removed {
		h, ok := e.byKey[key]
		if !ok {
			continue
		}
		slot, _ := axUnpack(h)
		s := &e.slots[slot]
		gone = append(gone, s.elem)
		s.key, s.elem, s.live = axKey{}, 0, false
		e.free = append(e.free, slot)
		delete(e.byKey, key)
	}
	return gone
}

// axNumber is the number an element reports as its AXValue, for the roles
// whose value is one: a check box reports its tick as 0, 1 or 2, where 2 is
// the mixed state AppKit expects from a check box with mixed children, and
// a slider or a progress bar reports where it sits in its range. The second
// result is false for a node whose value is text, or none.
func axNumber(n a11y.Node) (float64, bool) {
	if n.Checked != a11y.TriNone {
		switch n.Checked {
		case a11y.TriOn:
			return 1, true
		case a11y.TriMixed:
			return 2, true
		}
		return 0, true
	}
	switch n.Role {
	case a11y.RoleSlider, a11y.RoleProgress:
		return n.Now, true
	}
	return 0, false
}

// axRange is the range a slider or a progress bar reports as AXMinValue and
// AXMaxValue. A node that gave neither a minimum nor a maximum reports no
// range at all, rather than a range of nothing to nothing, which VoiceOver
// would read out.
func axRange(n a11y.Node) (lo, hi float64, ok bool) {
	switch n.Role {
	case a11y.RoleSlider, a11y.RoleProgress:
		if n.Min == 0 && n.Max == 0 {
			return 0, 0, false
		}
		return n.Min, n.Max, true
	}
	return 0, 0, false
}

// axHitTest returns the deepest node containing p, in the window's
// coordinates with the y axis already flipped back, or -1 for none. It
// walks the tree rather than the node array because the array is in paint
// order, and the deepest hit is wanted, not the last painted: a query comes
// from the pointer, and an assistive technology follows it into containers.
//
// An offscreen node is never hit: it is not where it says it is.
func axHitTest(t *a11y.SemTree, p a11y.Point) int {
	return t.HitTest(p)
}

// axNotice is the kind of thing that happened, which the platform turns
// into whatever notification it posts for it.
type axNotice uint8

const (
	axLayoutChanged    axNotice = iota // elements came or went
	axValueChanged                     // a node that stayed reports something else
	axSelectionChanged                 // a child of some container became the chosen one
	axFocusChanged                     // keyboard focus moved
	axAnnouncement                     // something to say out loud, from Announce
)

// axNote is one notification waiting to be posted. It names a node by key
// rather than by element, so that the whole diff can be worked out on the
// frame goroutine and only turned into platform objects at the moment it is
// delivered, on the thread that may make them.
type axNote struct {
	kind axNotice
	key  axKey  // the node it is about, when root is false
	root bool   // post on the container instead: the change is the window's
	text string // what to say, for axAnnouncement
	loud bool   // interrupt rather than wait, for axAnnouncement
}

// axDiff works out what an assistive technology must be told about the step
// from one published tree to the next. It is deliberately shallow: an
// element answers every question from the current tree whenever it is
// asked, so nothing has to be pushed except the fact that an answer would
// now be different, and only for the handful of things a screen reader acts
// on rather than re-reads.
//
// The notes come back in paint order within a kind, and layout before
// values before focus, so that VoiceOver has the new tree before it is told
// where to go in it.
func axDiff(prev, next *axFrame) []axNote {
	if next == nil {
		return nil
	}
	if prev == nil {
		return []axNote{{kind: axLayoutChanged, root: true}}
	}
	var layout bool
	var values, selections []axNote

	diffNode := func(i int) {
		n := next.tree.Ref(i)
		k := axKeyOf(n.ID)
		j, was := prev.lookup(k)
		if !was {
			layout = true
			return
		}
		if cur, ok := next.lookup(k); !ok || cur != int32(i) {
			return
		}
		o := prev.tree.Ref(int(j))
		if axSpeaks(o.Node, n.Node) {
			values = append(values, axNote{kind: axValueChanged, key: k})
		}
		if o.Selected != n.Selected {
			selections = append(selections, axParentNote(next, n))
		}
	}

	if prev.tree.Len() == next.tree.Len() && prev.tree.PageCount() == next.tree.PageCount() {
		np := next.tree.PageCount()
		var changedBuf [16]int
		changed := changedBuf[:0]
		for p := range np {
			if !next.tree.SamePage(prev.tree, p) {
				changed = append(changed, p)
			}
		}
		// When prev had colliding keys, removing a key from a changed page can
		// unmask a duplicate in a shared page whose state differs from the old
		// winner. Collect any such promoted shared-page indices in paint order.
		var promoted []int
		if len(prev.dups) > 0 {
			for _, p := range changed {
				lo, hi := prev.tree.PageRange(p)
				for i := lo; i < hi; i++ {
					k := axKeyOf(prev.tree.Ref(i).ID)
					if nextIdx, ok := next.lookup(k); ok && next.tree.SamePageAt(prev.tree, int(nextIdx)) {
						if prevIdx, was := prev.lookup(k); was && prevIdx != nextIdx {
							promoted = append(promoted, int(nextIdx))
						}
					}
				}
			}
			if len(promoted) > 1 {
				slices.Sort(promoted)
				promoted = slices.Compact(promoted)
			}
		}
		pi := 0
		for _, p := range changed {
			lo, hi := next.tree.PageRange(p)
			for pi < len(promoted) && promoted[pi] < lo {
				diffNode(promoted[pi])
				pi++
			}
			for i := lo; i < hi; i++ {
				diffNode(i)
			}
		}
		for pi < len(promoted) {
			diffNode(promoted[pi])
			pi++
		}
	} else {
		for i := range next.tree.Len() {
			diffNode(i)
		}
	}
	layout = layout || prev.count != next.count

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

// axSpeaks reports whether what a node says about itself changed in a way a
// screen reader would repeat. The name is not among them: a node that is
// renamed is read again the next time it is reached, and announcing every
// label that a rebuild happened to rewrite would talk over the user.
func axSpeaks(before, after a11y.Node) bool {
	if before.Value != after.Value || before.Checked != after.Checked || before.Now != after.Now {
		return true
	}
	return before.Expanded != after.Expanded
}

// axParentNote is the selection note for a node: it goes to whatever
// contains it, since the notification says which of a container's children
// is now the chosen one, and to the container itself for a root.
func axParentNote(f *axFrame, n *a11y.SemNode) axNote {
	if n.Parent < 0 {
		return axNote{kind: axSelectionChanged, root: true}
	}
	return axNote{kind: axSelectionChanged, key: axKeyOf(f.tree.Ref(n.Parent).ID)}
}

// axFocusKey is the key of the focused node, or the zero key when nothing
// is focused. Comparing the keys rather than the indices is what keeps a
// rebuild that shifted everything along from looking like a focus move.
func axFocusKey(f *axFrame) axKey {
	n, ok := f.tree.Focused()
	if !ok {
		return axKey{}
	}
	return axKeyOf(n.ID)
}

// axSpeak turns the queue Announce filled into notes. Politeness survives
// as loud, which the platform half maps onto whatever priority it has.
func axSpeak(notices []a11y.Announcement) []axNote {
	out := make([]axNote, 0, len(notices))
	for _, a := range notices {
		out = append(out, axNote{kind: axAnnouncement, root: true, text: a.Text, loud: a.Politeness == a11y.Assertive})
	}
	return out
}

// axAct is one of the actions a platform accessibility API asks an element
// to carry out, named here rather than by its selector so that which
// actions a node offers is decided in plain Go.
type axAct uint8

const (
	axPress axAct = iota
	axIncrement
	axDecrement
	axShowMenu
	axPick
	axConfirm
	axSetValue
	axSetFocus
	axSetSelection
	axCollapse
)

// axActOf is the ggui action an AppKit action asks for. Confirm is a press:
// it is what Return does to the focused element, which is what Space
// already does to every ggui control. Show menu is an expansion, which is
// what opening a combobox or a select is.
func axActOf(a axAct) a11y.ActionSet {
	switch a {
	case axPress, axConfirm:
		return a11y.ActionPress
	case axIncrement:
		return a11y.ActionIncrement
	case axDecrement:
		return a11y.ActionDecrement
	case axShowMenu:
		return a11y.ActionExpand
	case axCollapse:
		return a11y.ActionCollapse
	case axPick:
		return a11y.ActionSelect
	case axSetValue:
		return a11y.ActionSetValue
	case axSetFocus:
		return a11y.ActionFocus
	case axSetSelection:
		return a11y.ActionSetSelection
	}
	return 0
}

// axAllows reports whether a node offers an action, which is what decides
// the list an assistive technology shows the user: only what Node.Actions
// claims, and nothing at all on a disabled control except being looked at.
func axAllows(n a11y.Node, a axAct) bool {
	kind := axActOf(a)
	if kind == 0 || !n.Actions.Has(kind) {
		return false
	}
	return !n.Disabled || kind == a11y.ActionFocus
}

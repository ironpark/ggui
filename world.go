package ggui

import (
	"iter"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	"github.com/ironpark/ggui/internal/fontsys"
	"github.com/ironpark/ggui/internal/reactive"
)

// A world is what the frame loops of one reactive runtime share beside the
// graph itself: the animations their frames step, the clock those frames
// read, and the groups their input holds busy. It is kept on the runtime,
// so the App's windows share the App's world, each Probe has one of its
// own, and what is made outside every tree lands in the world of its
// goroutine's Base runtime. A probe's animations step in its frames alone
// and Advance moves its clock without moving anyone else's.
//
// A world also holds the settings SetClock, SetDefaultFont, SetEmojiFont
// and SetIME make. One it has not set is its parent's: the world of the
// Base its runtime was made beside. Set on the goroutine
// before any App or Probe runs, a setting reaches every one made there;
// set during their frames, it is theirs alone.
type world struct {
	parent     *world            // nil for a Base's own
	appPost    func(func())      // posts to the App owning this runtime, if any
	appTryPost func(func()) bool // try-posts to the App owning this runtime, if any

	anims animator
	frame frameClock
	// naming, while set, is where what is written or laid out is counted
	// as asked for; see naming.
	naming          *callStack
	timers          []*clockTimer // what Debounced waits for; see fireTimers
	nextTimerDue    time.Time     // conservative lower bound on earliest due in timers
	nextTimerDueSet bool          // whether nextTimerDue is valid for non-empty timers
	busy            map[any]bool  // see inputState.markBusyGroups
	// delivered counts the events handed to this world's widgets; see
	// RepaintAll.
	delivered uint64
	// noRepaint is set by NoRepaint as a pointer handler runs.
	noRepaint bool
	mods      Mods // held during the input frame being dispatched; see CurrentMods

	env     *StateValue[Env] // see UseEnv; nil until first read
	envMemo envMemo
	envAt   Env  // see CurrentEnv: the Env of the innermost EnvWidget laying out or painting
	envSet  bool // whether envAt is set
	// Per-goroutine non-Env-sensitive Derived evaluation context stack (avoids
	// per-Derived mutex locks and closure captures in derivedHost.GetIn).
	derivedParents     []*readFrame
	derivedDetectedEnv bool

	font        *Font                // see SetDefaultFont; nil inherits
	mono        *Font                // see SetDefaultMonoFont; nil inherits
	nativeFonts bool                 // an App's: defaults to the platform's fonts
	emoji       *fontsys.EmojiChoice // see SetEmojiFont; nil inherits
	fontGen     uint64               // counts this world's font and emoji settings
	ime         func(IMEHandler) IME // see SetIME; nil inherits

	// Diagnostic sink for structured runtime warnings (see diagnostic.go).
	diagMu   sync.Mutex
	diags    []Diagnostic
	diagSink bool

	// CustomNode mount/keep registry and per-pass traversal state (see custom.go).
	custom             *customRegistry
	inLayoutPass       bool
	inputsPass         uint64 // non-zero pass ID while inside settle/layout for CachedWidget.inputsEqual memo
	paintPass          paintPassToken
	layoutCache        *CachedWidget
	bareSlots          slotStates
	layoutSlots        []activeSlot
	paintSlots         []activeSlot
	lastSlotParents    [2]any
	lastSlotParentHash [2]uint64

	// Remember orphan memories queued to sweep at endLayoutPass (see reactivity.go).
	orphanMems []*memory

	// Bound inline widgets may move between paragraphs in one layout.
	spanCollector   *InternalSpanSlots
	spanSlots       map[spanKey]*dynamicSlot
	cachedSlots     map[weak.Pointer[CachedWidget]][]*dynamicSlot
	sweepSpanCaches bool
	orphanSlots     []*dynamicSlot

	// Owner-keyed outro groups for Svelte-style local exit transitions (see outro.go).
	outros        map[*reactive.Computation]*outroGroup
	leavingOutros []*outroGroup

	// Reusable per-world Read frames for zero-alloc Read.Get (see context.go).
	readFrames     *[16]readFrame
	readFrameDepth int
}

var inputsPassSeq atomic.Uint64

func (w *world) beginInputsPass() uint64 {
	prev := w.inputsPass
	w.inputsPass = inputsPassSeq.Add(1)
	return prev
}

func (w *world) endInputsPass(prev uint64) {
	w.inputsPass = prev
}

var defaultWorld = &world{busy: map[any]bool{}, env: State(Env{}).WithEqual(nil)}

func unattachedWorld() *world {
	return reactive.DefaultWorld(func() any {
		return &world{busy: map[any]bool{}, parent: defaultWorld}
	}).(*world)
}

// worldOf returns rt's world, making it on first use. A runtime is used by
// one goroutine at a time, so making it needs no lock.
func worldOf(rt *reactive.Runtime) *world {
	if rt == nil {
		return unattachedWorld()
	}
	if w, ok := rt.Host.(*world); ok {
		return w
	}
	parent, _ := reactive.PeekDefaultWorld().(*world)
	if parent == nil {
		parent = defaultWorld
	}
	w := &world{busy: map[any]bool{}, parent: parent}
	w.frame.parent = &parent.frame
	rt.Host = w
	return w
}

// unattachedParent returns this world's per-goroutine unattached parent world
// if one exists, either pinned at creation time or lazily created later on the
// current goroutine (e.g. a Tween created before NewProbe).
func (w *world) unattachedParent() *world {
	if w.parent != nil && w.parent != defaultWorld {
		return w.parent
	}
	if uw, _ := reactive.PeekDefaultWorld().(*world); uw != nil && uw != w {
		return uw
	}
	return nil
}

// chain yields w and then its parents, nearest first: where a setting w
// has not made is looked up.
func (w *world) chain() iter.Seq[*world] {
	return func(yield func(*world) bool) {
		for ; w != nil && yield(w); w = w.parent {
		}
	}
}

// activeWorld is the world of the loop whose frame the running goroutine
// runs, or ran last: what Now, WakeAt and a painting widget reach. Before
// any frame on the goroutine, it is its Base runtime's.
func activeWorld() *world { return runningLoop().world() }

// boundWorld returns the world of the active owner's loop or currently running
// loop, or nil when called outside any owner or frame loop.
func boundWorld() *world {
	if l := loopOf(reactive.CurrentOwner()); l != nil {
		return l.world()
	}
	if o := reactive.CurrentOwner(); o != nil {
		return worldOf(o.Runtime())
	}
	if l := runningLoop(); l != nil {
		return l.world()
	}
	return nil
}

// ownerWorld is the world of the tree being built now, for something that
// keeps its world from creation on, as an animation does: the current
// owner's loop's, else the active one.
func ownerWorld() *world {
	if w := boundWorld(); w != nil {
		return w
	}
	return activeWorld()
}

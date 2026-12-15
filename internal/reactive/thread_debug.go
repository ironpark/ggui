//go:build ggui_debug

package reactive

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Signals, effects, layout and paint all belong to the UI goroutine, and a
// write from another one races the frame however carefully StateValue locks its
// own value: the dirty marks it leaves are not guarded at all, and the frame
// may already have laid out the tree that write should have changed. A
// goroutine hands its result back with App.Post instead.
//
// Nothing enforced that. This build does, at the access rather than at
// whatever the race later corrupts. Build or test with -tags ggui_debug.
//
// A signal made under an owner follows its runtime. Ownerless signals
// made before a probe or app starts follow the creating goroutine while
// it runs at least one loop. Keep only live UI threads in this table.
var uiThreads = struct {
	sync.Mutex
	count map[int64]int
}{count: make(map[int64]int)}

// runtimeThread is the goroutine running a runtime's frames, or 0 while
// none does.
type runtimeThread struct{ ui atomic.Int64 }

// valueThread is the runtime a signal was made in.
type valueThread struct {
	rt      *Runtime
	creator int64
}

// madeHere is the valueThread of a signal made now: in the current owner's
// runtime, or nil when ownerless.
func madeHere() valueThread { return valueThread{peekCurrent().runtime(), goroutineID()} }

// runtime is the runtime what the goroutine makes now belongs to, or nil.
func (s *Scope) runtime() *Runtime {
	if s != nil && s.owner != nil && s.owner.rt != nil {
		return s.owner.rt
	}
	return nil
}

// checkThread panics when op is happening on a goroutine that is not the
// one running the frames of the runtime the signal was made in.
func (v *valueThread) checkThread(op string) {
	if v.rt != nil {
		checkRuntime(op, v.rt)
		return
	}
	if v.creator == goroutineID() {
		return
	}
	uiThreads.Lock()
	active := uiThreads.count[v.creator] > 0
	uiThreads.Unlock()
	if active {
		checkGID(op, v.creator)
	}
}

// MarkUIThread records that the running goroutine runs rt's frames.
func MarkUIThread(rt *Runtime) {
	id := goroutineID()
	if rt.ui.Load() != id {
		setThread(rt, id)
	}
}

// UnmarkUIThread disarms rt's check when the loop running it closes.
func UnmarkUIThread(rt *Runtime) {
	setThread(rt, 0)
}

func setThread(rt *Runtime, id int64) {
	uiThreads.Lock()
	defer uiThreads.Unlock()
	if old := rt.ui.Swap(id); old != 0 {
		uiThreads.count[old]--
		if uiThreads.count[old] == 0 {
			delete(uiThreads.count, old)
		}
	}
	if id != 0 {
		uiThreads.count[id]++
	}
}

// CheckUIThread panics when op is happening on a goroutine that is not the
// one running the frames of the current owner's runtime.
func CheckUIThread(op string) {
	if sc := peekCurrent(); sc != nil && sc.owner != nil && sc.owner.rt != nil {
		checkRuntime(op, sc.owner.rt)
	}
}

func checkRuntime(op string, rt *Runtime) {
	if rt == nil {
		return
	}
	ui := rt.ui.Load()
	if ui == 0 {
		return
	}
	checkGID(op, ui)
}
func checkGID(op string, ui int64) {
	if me := goroutineID(); me != ui {
		panic(fmt.Sprintf("ggui: %s from goroutine %d; frames run on %d. "+
			"Do the work off the UI goroutine and hand the result back with App.Post.",
			op, me, ui))
	}
}

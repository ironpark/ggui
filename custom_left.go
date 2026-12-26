package ggui

import (
	"fmt"
	"maps"
	"runtime"
	"slices"

	"github.com/ironpark/ggui/internal/reactive"
)

// A Custom node belongs to the scope it is mounted in, not to the container
// it is laid out in: a View that builds a container anew at each run leaves
// the nodes of the last one mounted until the scope around the View goes.
// The runtime cannot end them itself. A container that was not laid out may
// be a hidden tab, a hover card's content or a widget another View still
// shows, and only the app knows whether it will show it again. So a
// ggui_debug build counts them, and says where they come from.

// mostNodesLeft is how many nodes earlier runs of one build may leave
// mounted, neither laid out nor painted since, before it is reported: more
// than a build that shows some of its widgets by turns is likely to hold.
const mostNodesLeft = 100

// madeNodes are the nodes mounted from the Customs one build made, in a
// scope that outlives the build's run.
type madeNodes struct {
	nodes    []*customMount
	watched  bool // whether the build's next run is to call countLeft
	reported bool
}

// watchMaker counts cm among the nodes of the build that made its Custom,
// unless cm goes with that build's run anyway.
func (w *world) watchMaker(maker *reactive.Computation, cm *customMount) {
	if maker == nil || maker.Disposed() || cm.scopeOwner.HasAncestor(maker) {
		return
	}
	r := w.custom
	made := r.made[maker]
	if made == nil {
		if r.made == nil {
			r.made = make(map[*reactive.Computation]*madeNodes)
		}
		made = &madeNodes{}
		r.made[maker] = made
	}
	if made.reported {
		return
	}
	made.nodes = append(made.nodes, cm)
	if !made.watched {
		made.watched = true
		reactive.WithOwner(maker, func() {
			reactive.OnCleanup(func() { r.countLeft(maker, made) })
		})
	}
}

// countLeft runs as maker is about to run again, or goes. A node it finds
// marked was neither laid out nor painted since the run before.
func (r *customRegistry) countLeft(maker *reactive.Computation, made *madeNodes) {
	if maker.Disposed() {
		delete(r.made, maker)
		return
	}
	made.watched = false
	made.nodes = slices.DeleteFunc(made.nodes, func(cm *customMount) bool { return r.mounts[cm.key] != cm })
	var last *customMount
	left := 0
	for _, cm := range made.nodes {
		if cm.left {
			last = cm
			left++
		}
		cm.left = true
	}
	if left <= mostNodesLeft {
		return
	}
	made.reported, made.nodes = true, nil
	origin := ""
	if fn := runtime.FuncForPC(last.funcPC); fn != nil {
		file, line := fn.FileLine(last.funcPC)
		origin = fmt.Sprintf("%s:%d", file, line)
	}
	ReportDiagnostic(Diagnostic{
		Kind: "custom-nodes-left",
		Message: fmt.Sprintf("ggui: a View or Reactive has left %d Custom nodes of its earlier builds mounted, their effects running; "+
			"return a ggui.Component from its build, so that they end with it", left),
		Origin: origin,
	})
}

// forgetMakers drops the counts of builds that went with a scope.
func (r *customRegistry) forgetMakers() {
	maps.DeleteFunc(r.made, func(maker *reactive.Computation, _ *madeNodes) bool { return maker.Disposed() })
}

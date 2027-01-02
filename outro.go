package ggui

import (
	"slices"
	"time"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/internal/xutil"
)

// outroGroup coordinates all local exit transitions registered under one
// removable host root Computation (such as an overlay build, If branch, or
// list row). It is allocated lazily on the host's world only when at least
// one widget inside the subtree registers an Out transition.
type outroGroup struct {
	world        *world
	root         *reactive.Computation
	participants []*OutroParticipant
	leaving      bool
	done         bool
	tracked      bool
	start        time.Time
	maxDur       time.Duration
	onDone       func()
}

func (w *world) ensureOutroGroup(root *reactive.Computation) *outroGroup {
	if w == nil || root == nil || root.Disposed() {
		return nil
	}
	if g := w.outros[root]; g != nil {
		return g
	}
	if w.outros == nil {
		w.outros = make(map[*reactive.Computation]*outroGroup)
	}
	g := &outroGroup{world: w, root: root}
	w.outros[root] = g
	reactive.WithOwner(root, func() {
		reactive.OnCleanup(func() {
			w.untrackLeavingOutro(g)
			if w.outros[root] == g {
				delete(w.outros, root)
			}
			for _, p := range g.participants {
				p.group = nil
				p.hostRoot = nil
				p.world = nil
			}
			clear(g.participants)
			g.participants = nil
		})
	})
	return g
}

func (w *world) outroGroupFor(root *reactive.Computation) *outroGroup {
	if w == nil || root == nil || w.outros == nil {
		return nil
	}
	return w.outros[root]
}

func (w *world) trackLeavingOutro(g *outroGroup, onDone func()) {
	if w == nil || g == nil {
		return
	}
	g.onDone = onDone
	if g.tracked {
		return
	}
	g.tracked = true
	w.leavingOutros = append(w.leavingOutros, g)
}

func (w *world) untrackLeavingOutro(g *outroGroup) {
	if w == nil || g == nil {
		return
	}
	g.onDone = nil
	if !g.tracked {
		return
	}
	g.tracked = false
	w.leavingOutros = slices.DeleteFunc(w.leavingOutros, func(x *outroGroup) bool { return x == g })
}

func (w *world) stepLeavingOutros(now time.Time) bool {
	if w == nil || len(w.leavingOutros) == 0 {
		return false
	}
	var finished []*outroGroup
	kept := 0
	for _, g := range w.leavingOutros {
		if g == nil || !g.tracked {
			continue
		}
		if g.step(now) {
			g.done = true
			g.tracked = false
			finished = append(finished, g)
			continue
		}
		w.leavingOutros[kept] = g
		kept++
	}
	clear(w.leavingOutros[kept:])
	w.leavingOutros = w.leavingOutros[:kept]
	for _, g := range finished {
		if cb := g.onDone; cb != nil {
			g.onDone = nil
			cb()
		}
	}
	return len(finished) > 0
}

func (w *world) dropLeavingOutros() {
	if w == nil || len(w.leavingOutros) == 0 {
		return
	}
	all := slices.Clone(w.leavingOutros)
	clear(w.leavingOutros)
	w.leavingOutros = w.leavingOutros[:0]
	for _, g := range all {
		if g == nil {
			continue
		}
		g.done = true
		g.tracked = false
		if cb := g.onDone; cb != nil {
			g.onDone = nil
			cb()
		}
	}
}

func (w *world) nextLeavingOutroExpiry() time.Time {
	if w == nil || len(w.leavingOutros) == 0 {
		return time.Time{}
	}
	var earliest time.Time
	for _, g := range w.leavingOutros {
		if g == nil || !g.tracked || g.start.IsZero() {
			continue
		}
		end := g.start.Add(g.maxDur)
		if earliest.IsZero() || end.Before(earliest) {
			earliest = end
		}
	}
	return earliest
}

func (w *world) hasUnstartedLeavingOutros() bool {
	if w == nil || len(w.leavingOutros) == 0 {
		return false
	}
	for _, g := range w.leavingOutros {
		if g != nil && g.tracked && g.start.IsZero() {
			return true
		}
	}
	return false
}

// OutroHandle represents a host-owned exit transition started via
// InternalBeginOutro for widget-package containers such as EachWidget.
type OutroHandle struct {
	w *world
	g *outroGroup
}

// Done reports whether the exit transition has finished or been cancelled.
func (h *OutroHandle) Done(_ widgetseal.Token) bool {
	return h == nil || h.g == nil || h.g.done
}

// Cancel stops tracking the exit transition without invoking onDone.
func (h *OutroHandle) Cancel(_ widgetseal.Token) {
	if h == nil || h.g == nil {
		return
	}
	h.g.done = true
	h.w.untrackLeavingOutro(h.g)
	h.g = nil
}

// InternalBeginOutro starts any local Out transitions registered under
// hostRoot, halts hostRoot and drops any nested presented overlays under it,
// and tracks completion on the unified FrameClock. Returns (nil, false) with
// zero allocations when no Out transition is registered under hostRoot.
func InternalBeginOutro(_ widgetseal.Token, env Env, hostRoot *reactive.Computation, onDone func()) (*OutroHandle, bool) {
	if hostRoot == nil || hostRoot.Stopped() {
		return nil, false
	}
	w := env.world()
	g := w.outroGroupFor(hostRoot)
	if g == nil {
		return nil, false
	}
	dur, ok := g.begin()
	if !ok || dur <= 0 {
		return nil, false
	}
	hostRoot.Halt()
	if l := loopOf(hostRoot); l != nil {
		l.overlays.removePresentedBy(hostRoot)
	}
	w.trackLeavingOutro(g, onDone)
	return &OutroHandle{w: w, g: g}, true
}

// begin transitions all active participants in g into leaving state and
// returns the maximum exit duration (including per-participant delays).
// Participant start timestamps remain pending until the first tick step so
// animations start cleanly on the FrameClock domain even after an idle pause.
func (g *outroGroup) begin() (time.Duration, bool) {
	if g == nil || len(g.participants) == 0 {
		return 0, false
	}
	var maxDur time.Duration
	active := 0
	for _, p := range g.participants {
		if p == nil || p.out.IsZero() {
			continue
		}
		p.leaving = true
		p.start = time.Time{}
		delay := max(p.out.Delay, 0)
		var effDur time.Duration
		if p.hasEnter && p.lastEnterT < 1 {
			p.fromT = xutil.Clamp(p.lastEnterT, 0, 1)
			if p.sameCurve {
				p.asymBlend = false
				effDur = delay + time.Duration(p.fromT*float64(p.out.Duration))
			} else {
				// Asymmetric Out interrupting an in-progress In blends from
				// the current sampled frame to the Out endpoint over Duration.
				p.asymBlend = true
				p.fromFrame = p.lastEnterFrame
				effDur = delay + p.out.Duration
			}
		} else {
			p.fromT = 1
			p.asymBlend = false
			effDur = delay + p.out.Duration
		}
		if effDur > 0 {
			active++
			maxDur = max(maxDur, effDur)
		}
	}
	if active == 0 || maxDur <= 0 {
		return 0, false
	}
	g.leaving = true
	g.start = time.Time{}
	g.maxDur = maxDur
	return maxDur, true
}

// step advances g on the FrameClock at now. On the first step after begin,
// start timestamps are stamped at now. Returns true once all participants
// have finished their exit transitions.
func (g *outroGroup) step(now time.Time) bool {
	if g == nil || !g.leaving {
		return true
	}
	if g.start.IsZero() {
		g.start = now
		for _, p := range g.participants {
			if p != nil && p.leaving {
				p.start = now
			}
		}
		return g.maxDur <= 0
	}
	return !now.Before(g.start.Add(g.maxDur))
}

// OutroParticipant connects a TransitionWidget with an Out transition to its
// nearest enclosing outro host (such as an Overlay or If branch) via the
// reactive owner chain, without adding an EnvKey or per-row Env derivation.
type OutroParticipant struct {
	world      *world
	hostRoot   *reactive.Computation
	group      *outroGroup
	unregister func()

	out       Transition
	sameCurve bool

	// Latest in-progress entrance state, recorded during Paint so an exit
	// starting mid-entrance reverses smoothly without jumping.
	lastEnterT     float64
	lastEnterFrame TransitionFrame
	hasEnter       bool

	// Active exit state driven by the enclosing outroGroup.
	leaving   bool
	start     time.Time
	fromT     float64
	fromFrame TransitionFrame
	asymBlend bool
}

// Sync registers or updates p under the nearest enclosing outro host in env.
// Passing a zero out unregisters p. createdOwner is the owner active when the
// widget was constructed (for unregistering on View/Reactive rebuilds).
func (p *OutroParticipant) Sync(_ widgetseal.Token, env Env, createdOwner *reactive.Computation, out Transition, sameCurve bool) {
	if p == nil {
		return
	}
	if p.leaving {
		return
	}
	if out.IsZero() {
		p.Unregister(widgetseal.Token{})
		return
	}
	p.out = out
	p.sameCurve = sameCurve

	w := env.world()
	_, scopeOwner := w.resolveScopeOwner(env)
	var hostRoot *reactive.Computation
	if scopeOwner != nil {
		hostRoot = scopeOwner.FindOutroHost()
	}
	if hostRoot == nil || hostRoot.Stopped() {
		p.Unregister(widgetseal.Token{})
		return
	}
	if p.hostRoot == hostRoot && p.world == w && p.group != nil {
		return
	}
	p.Unregister(widgetseal.Token{})

	g := w.ensureOutroGroup(hostRoot)
	if g == nil {
		return
	}
	g.participants = append(g.participants, p)
	p.world = w
	p.hostRoot = hostRoot
	p.group = g

	cleanupOwner := scopeOwner
	if createdOwner != nil && !createdOwner.Stopped() && createdOwner.HasAncestor(hostRoot) {
		cleanupOwner = createdOwner
	}
	if cleanupOwner != nil && !cleanupOwner.Stopped() {
		reactive.WithOwner(cleanupOwner, func() {
			p.unregister = reactive.OnCleanupTicket(func() {
				p.unregister = nil
				p.detach()
			})
		})
	}
}

// Unregister detaches p from its outro host and releases its cleanup ticket.
func (p *OutroParticipant) Unregister(_ widgetseal.Token) {
	if p == nil {
		return
	}
	if p.unregister != nil {
		stop := p.unregister
		p.unregister = nil
		stop()
	}
	p.detach()
}

func (p *OutroParticipant) detach() {
	if g := p.group; g != nil {
		g.participants = slices.DeleteFunc(g.participants, func(x *OutroParticipant) bool { return x == p })
	}
	p.group = nil
	p.hostRoot = nil
	p.world = nil
}

// RecordEnter saves the participant's latest entrance progress and sampled
// frame so an exit triggered mid-entrance can reverse cleanly.
func (p *OutroParticipant) RecordEnter(_ widgetseal.Token, rawT float64, frame TransitionFrame) {
	if p == nil || p.leaving {
		return
	}
	p.lastEnterT = xutil.Clamp(rawT, 0, 1)
	p.lastEnterFrame = frame
	p.hasEnter = rawT < 1
}

// Leaving reports whether the enclosing host has started p's exit transition.
func (p *OutroParticipant) Leaving(_ widgetseal.Token) bool {
	return p != nil && p.leaving
}

// Active reports whether p's exit transition still has remaining time at now.
func (p *OutroParticipant) Active(_ widgetseal.Token, now time.Time) bool {
	if p == nil || !p.leaving {
		return false
	}
	if p.start.IsZero() {
		return true
	}
	delay := max(p.out.Delay, 0)
	dur := p.out.Duration
	if !p.asymBlend {
		dur = time.Duration(p.fromT * float64(dur))
	}
	return now.Before(p.start.Add(delay + dur))
}

// Sample evaluates p's current exit TransitionFrame at now for a widget of
// logical size.
func (p *OutroParticipant) Sample(_ widgetseal.Token, now time.Time, size Size) TransitionFrame {
	if p == nil || !p.leaving || p.out.IsZero() {
		return TransitionFrame{}
	}
	if p.start.IsZero() {
		if p.asymBlend {
			return p.fromFrame
		}
		return p.out.Sample(p.fromT, size)
	}
	elapsed := now.Sub(p.start)
	delay := max(p.out.Delay, 0)
	if elapsed <= delay {
		if p.asymBlend {
			return p.fromFrame
		}
		return p.out.Sample(p.fromT, size)
	}
	move := elapsed - delay
	if p.asymBlend {
		k := xutil.Clamp(float64(move)/float64(p.out.Duration), 0, 1)
		if p.out.Easing != nil {
			k = p.out.Easing(k)
		}
		return p.fromFrame.Lerp(p.out.Sample(0, size), k)
	}
	frac := float64(move) / float64(p.out.Duration)
	rawT := xutil.Clamp(p.fromT-frac, 0, 1)
	return p.out.Sample(rawT, size)
}

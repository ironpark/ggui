package ggui

import (
	"fmt"
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

func TestComponentFirstMeasuredInPaintKeepsItsOwner(t *testing.T) {
	t.Parallel()
	shown := State(true)
	made, ended := 0, 0
	child := Component(func(b Build) Widget {
		made++
		b.OnCleanup(func() { ended++ })
		return Empty()
	})
	var env Env
	var painted, laidAgain bool
	host := FromFuncs(func(cs Constraints, e Env) Size {
		env = e
		if painted {
			MeasureWidget(child, cs, e)
			laidAgain = true
		}
		return cs.Max()
	}, func(dst *Canvas, r Rect) {
		if !painted {
			dst.InternalMeasureChild(widgetseal.Token{}, child, Tight(r.Size), env)
			painted = true
		}
		dst.Paint(child, r)
	})
	p := NewProbe(If(shown, func() Widget { return Cached(host) }), Sz(100, 50))
	defer p.Close()
	p.Frame()
	owner := child.cw.scopeOwner
	if !painted || made != 1 || ended != 0 || child.ephemeral || owner == nil || owner.Disposed() {
		t.Fatalf("painted=%v mounts=%d cleanups=%d ephemeral=%v owner=%p", painted, made, ended, child.ephemeral, owner)
	}
	p.Resize(Sz(120, 60))
	p.Frame()
	if !laidAgain || made != 1 || ended != 0 || child.cw.scopeOwner != owner {
		t.Fatalf("laid again=%v mounts=%d cleanups=%d owner changed=%v", laidAgain, made, ended, child.cw.scopeOwner != owner)
	}
	p.Do(SetTo(shown, false))
	p.Frame()
	if ended != 1 || !owner.Disposed() {
		t.Fatalf("after unmount cleanups=%d disposed=%v", ended, owner.Disposed())
	}
}

func TestPaintMeasurementKeepsLayoutReadsOutOfPaint(t *testing.T) {
	t.Parallel()
	direct, nested, paint := State(1), State(2), State(3)
	var env Env
	var layouts, sum int
	cached := Cached(FromFuncs(func(cs Constraints, e Env) Size {
		return Sz(float64(reactive.Get(nested)), 1)
	}, func(*Canvas, Rect) {}))
	child := FromFuncs(func(cs Constraints, e Env) Size {
		sum = reactive.Get(direct) + int(MeasureWidget(cached, cs, e).W)
		return cs.Max()
	}, func(*Canvas, Rect) {})
	p := NewProbe(FromFuncs(func(cs Constraints, e Env) Size {
		layouts++
		env = e
		return cs.Max()
	}, func(dst *Canvas, r Rect) {
		dst.InternalMeasureChild(widgetseal.Token{}, child, Tight(r.Size), env)
		reactive.Get(paint)
	}), Sz(100, 50))
	defer p.Close()
	p.Frame()
	if len(p.rootCache.kids) != 1 || p.rootCache.kids[0].c != cached {
		t.Fatal("nested cache did not report to its outer cache")
	}
	recorded := false
	for _, d := range p.paintDeps {
		if d.src == direct || d.src == nested {
			t.Fatal("child layout read escaped into paint dependencies")
		}
		recorded = recorded || d.src == paint
	}
	if !recorded {
		t.Fatal("parent paint recorder was not restored")
	}
	for i, src := range []*StateValue[int]{direct, nested} {
		before := layouts
		p.Do(SetTo(src, 10))
		p.Frame()
		if layouts == before || sum != []int{12, 20}[i] {
			t.Fatalf("write %d did not remeasure child: layouts=%d sum=%d", i, layouts, sum)
		}
	}
}

func TestMeasureChildRestoresSlotsAfterPanic(t *testing.T) {
	t.Parallel()
	w := activeWorld()
	env := Env{w: w}
	cache := Cached(Empty())
	prev := w.beginPaintPass(cache)
	defer w.endPaintPass(prev)
	id := &stableID{}
	w.paintSlots = append(w.paintSlots, activeSlot{parent: id, isStable: true, outerCache: cache})
	defer w.popPaintSlot()
	defer EnterLayoutSlotIn(env, t, 4).Leave()
	dst := &Canvas{}
	dst.fs().world = w
	inner := FromFuncs(func(_ Constraints, e Env) Size {
		if e.world() != w || len(w.layoutSlots) != 1 || !w.layoutSlots[0].isStable || w.layoutSlots[0].outerCache != cache || w.layoutCache != cache {
			t.Fatal("measurement did not mirror Stable in the canvas world")
		}
		panic("stop")
	}, func(*Canvas, Rect) {})
	func() {
		defer func() {
			if recover() != "stop" {
				t.Fatal("missing child panic")
			}
		}()
		dst.InternalMeasureChild(widgetseal.Token{}, inner, Constraints{}, Env{w: &world{}})
	}()
	if w.inLayoutPass || w.layoutCache != nil || len(w.layoutSlots) != 1 || w.layoutSlots[0].parent != t || w.layoutSlots[0].slot != 4 {
		t.Fatal("measurement did not restore the previous layout context")
	}
}

func TestResolveOwnerInUsesExplicitBoundaries(t *testing.T) {
	t.Parallel()
	child := Component(func(Build) Widget { return Empty() })
	var captured *ComponentWidget
	var dead *reactive.Computation
	end := reactive.NewRuntime().Root(func() {
		dead = reactive.CurrentOwner()
		captured = Component(func(Build) Widget { return Empty() })
	})
	end()
	if got, blocked := captured.resolveOwnerIn(Env{}); got != nil || !blocked {
		t.Fatal("a disposed construction owner must block a bare mount")
	}
	defer reactive.NewRuntime().Root(func() {
		parent := reactive.CurrentOwner()
		cache := &CachedWidget{scopeOwner: dead, outer: &CachedWidget{scopeOwner: parent}}
		env := Env{}.With(cacheOwner, cache)
		defer reactive.Root(func() {
			if got, blocked := captured.resolveOwnerIn(Env{}); got != reactive.CurrentOwner() || blocked {
				t.Fatal("a new live owner could not adopt the deferred mount")
			}
			captured.Layout(Constraints{}, env)
			if captured.cw.scopeOwner == nil || !captured.cw.scopeOwner.HasAncestor(parent) || captured.ephemeral {
				t.Fatal("a live layout scope did not adopt the deferred mount")
			}
			if got, blocked := child.resolveOwnerIn(env); got != parent || blocked {
				t.Fatal("did not skip the disposed cache owner")
			}
			stable := env.With(stableEnvKey, stableEnvVal{id: &stableID{}, owner: reactive.CurrentOwner(), outerCache: cache})
			if got, _ := child.resolveOwnerIn(stable); got != reactive.CurrentOwner() {
				t.Fatal("walked out of the Stable boundary")
			}
			child.ProxyChildIn(env)
		})()
		if child.cw.scopeOwner == nil || child.cw.scopeOwner.Disposed() {
			t.Fatal("proxy mounted under the ambient owner")
		}
	})()
}

func TestLateLayoutReadsStayBounded(t *testing.T) {
	t.Parallel()
	sources := make([]*StateValue[int], 2*mostScannedReads)
	for i := range sources {
		sources[i] = State(i)
	}
	child := FromFuncs(func(cs Constraints, _ Env) Size {
		for _, src := range sources {
			reactive.Get(src)
		}
		return cs.Max()
	}, func(*Canvas, Rect) {})
	var env Env
	p := NewProbe(FromFuncs(func(cs Constraints, e Env) Size {
		env = e
		return cs.Max()
	}, func(dst *Canvas, r Rect) {
		dst.InternalMeasureChild(widgetseal.Token{}, child, Tight(r.Size), env)
	}), Sz(100, 50))
	defer p.Close()
	p.Frame()
	reads := len(p.rootCache.sources)
	for range 5 {
		p.Frame()
	}
	if got := len(p.rootCache.sources); reads < len(sources) || got != reads {
		t.Fatalf("late layout reads grew from %d to %d", reads, got)
	}
}

// A late read may see a write that the geometry of its enclosing cache
// has yet to see. Preserve the old version until that cache measures again.
func TestPaintMeasurementCannotHideStaleLayout(t *testing.T) {
	t.Parallel()
	for _, extra := range []int{0, 1, mostScannedReads + 1} {
		t.Run(fmt.Sprint("other reads ", extra), func(t *testing.T) {
			signal := State(1)
			others := make([]*StateValue[int], extra)
			for i := range others {
				others[i] = State(i)
			}
			var env Env
			var layouts, parent, late int
			child := FromFuncs(func(cs Constraints, _ Env) Size {
				late = reactive.Get(signal)
				return cs.Max()
			}, func(*Canvas, Rect) {})
			host := Cached(FromFuncs(func(cs Constraints, e Env) Size {
				env = e
				layouts++
				parent = reactive.Get(signal)
				for _, s := range others {
					reactive.Get(s)
				}
				return cs.Max()
			}, func(dst *Canvas, r Rect) {
				reactive.Set(signal, 2)
				dst.InternalMeasureChild(widgetseal.Token{}, child, Tight(r.Size), env)
			}))
			p := NewProbe(host, Sz(100, 100))
			defer p.Close()
			p.Frame()
			if parent != 1 || late != 2 {
				t.Fatalf("expected a write between reads, got %d and %d", parent, late)
			}
			for range 4 {
				p.Frame()
			}
			if parent != 2 || layouts != 2 {
				t.Fatalf("parent still saw %d after %d layouts, want 2 after two layouts", parent, layouts)
			}
		})
	}
}

// A bare child of an overlay can still be measured in a component's
// environment. The root paint cursor must not displace the component's
// first Custom, even when its layout was skipped for this frame.
func TestOverlayMeasurementKeepsEnclosingCustom(t *testing.T) {
	t.Parallel()
	var mounts [2]int
	makeChild := func(i int) Widget {
		return Custom(func(*Mount) *leafNode {
			mounts[i]++
			return &leafNode{layout: func(_ *Layout, cs Constraints) Size { return cs.Max() }}
		})
	}
	original, overlay := makeChild(0), makeChild(1)
	var env Env
	root := Component(func(Build) Widget {
		return FromFuncs(func(cs Constraints, e Env) Size {
			env = e
			return MeasureWidget(original, cs, e)
		}, func(dst *Canvas, r Rect) {
			dst.Paint(original, r)
			dst.Overlay(func(dst *Canvas) {
				dst.InternalMeasureChild(widgetseal.Token{}, overlay, Tight(r.Size), env)
				dst.Paint(overlay, r)
			})
		})
	})
	p := NewProbe(root, Sz(100, 100))
	defer p.Close()
	for range 3 {
		p.Frame()
	}
	if mounts != [2]int{1, 1} {
		t.Fatalf("mounts for component and overlay = %v, want one each", mounts)
	}
}

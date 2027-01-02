package ggui

import (
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
)

type scopeTestNode struct {
	size Size
}

func (n *scopeTestNode) Layout(_ *Layout, c Constraints) Size { return c.Constrain(n.size) }
func (n *scopeTestNode) Paint(*Paint)                         {}

// A direct Scope.Mount list disposes Custom nodes, effects, and Mount.Keep
// entries as soon as a row's Cleanup runs, without remounting surviving rows
// even when the container does not manage layout slots itself.
func TestScopeMountDisposesCustomNodesAndKeepsSiblings(t *testing.T) {
	t.Parallel()
	type row struct {
		w       Widget
		dispose Cleanup
	}
	var rows []row
	made, gone, ticks := 0, 0, 0
	sig := State(0)
	var listComp *ComponentWidget
	var listScope Scope

	addRow := func() {
		w, dispose := listScope.Mount(func() Widget {
			return Custom(func(m *Mount) *scopeTestNode {
				made++
				m.Keep(func() int { return made })
				m.Build().Effect(func(r Read) Cleanup {
					_ = r.Get(sig)
					ticks++
					return nil
				})
				m.OnCleanup(func() { gone++ })
				return &scopeTestNode{size: Sz(40, 20)}
			})
		})
		rows = append(rows, row{w, dispose})
	}

	listComp = Component(func(Build) Widget {
		listScope = CurrentScope()
		addRow()
		addRow()
		addRow()
		return FromFuncs(
			func(c Constraints, env Env) Size {
				for _, r := range rows {
					MeasureWidget(r.w, c.Loosen(), env)
				}
				return c.Constrain(Sz(100, 100))
			},
			func(dst *Canvas, _ Rect) {
				for i, row := range rows {
					dst.Paint(row.w, Rct(Pt(0, float64(i*20)), Sz(40, 20)))
				}
			},
		)
	})
	p := NewProbe(listComp, Sz(100, 100))
	defer p.Close()
	p.Frame()

	if made != 3 || gone != 0 {
		t.Fatalf("initial: made=%d gone=%d, want 3/0", made, gone)
	}

	// Remove the front row and dispose its scope: only row 0 ends, and
	// surviving rows 1 and 2 must NOT remount despite shifting indices.
	rows[0].dispose()
	rows = rows[1:]
	listComp.Invalidate()
	p.Frame()

	if made != 3 || gone != 1 {
		t.Fatalf("after front removal: made=%d gone=%d, want 3/1", made, gone)
	}

	// Effects inside the disposed Custom must no longer run.
	ticksBefore := ticks
	p.Do(SetTo(sig, 1))
	p.Frame()
	if got := ticks - ticksBefore; got != 2 {
		t.Fatalf("effect ticks after front removal = %d, want 2 (only live rows)", got)
	}

	// Dispose remaining rows.
	for _, r := range rows {
		r.dispose()
	}
	rows = nil
	listComp.Invalidate()
	p.Frame()
	if made != 3 || gone != 3 {
		t.Fatalf("after clearing all rows: made=%d gone=%d, want 3/3", made, gone)
	}
	mounts, parents, visits := CustomRegistryCounts(p)
	if mounts != 0 || parents != 0 || visits != 0 {
		t.Fatalf("custom registry leaked: mounts=%d parents=%d visits=%d", mounts, parents, visits)
	}
}

// Inside a slotless container under Scope.Mount, rebuilding one View must not
// remount a sibling View's Custom node whose cache hit.
func TestScopeMountSlotlessSiblingViewsDoNotRemount(t *testing.T) {
	t.Parallel()
	aSig := State(0)
	bSig := State(0)
	madeA, goneA, madeB, goneB := 0, 0, 0, 0

	var child Widget
	var dispose Cleanup
	p := NewProbe(Component(func(Build) Widget {
		scope := CurrentScope()
		child, dispose = scope.Mount(func() Widget {
			va := View(aSig, func(int) Widget {
				return Custom(func(m *Mount) *scopeTestNode {
					madeA++
					m.OnCleanup(func() { goneA++ })
					return &scopeTestNode{size: Sz(30, 20)}
				})
			})
			vb := View(bSig, func(int) Widget {
				return Custom(func(m *Mount) *scopeTestNode {
					madeB++
					m.OnCleanup(func() { goneB++ })
					return &scopeTestNode{size: Sz(30, 20)}
				})
			})
			return FromFuncs(
				func(c Constraints, env Env) Size {
					MeasureWidget(va, c.Loosen(), env)
					MeasureWidget(vb, c.Loosen(), env)
					return c.Constrain(Sz(80, 40))
				},
				func(dst *Canvas, _ Rect) {
					dst.Paint(va, Rct(Pt(0, 0), Sz(30, 20)))
					dst.Paint(vb, Rct(Pt(0, 20), Sz(30, 20)))
				},
			)
		})
		reactive.OnCleanup(func() {
			if dispose != nil {
				dispose()
			}
		})
		return FromFuncs(
			func(c Constraints, env Env) Size { return MeasureWidget(child, c, env) },
			func(dst *Canvas, r Rect) { dst.Paint(child, r) },
		)
	}), Sz(100, 100))
	defer p.Close()
	p.Frame()

	if madeA != 1 || goneA != 0 || madeB != 1 || goneB != 0 {
		t.Fatalf("initial: A=%d/%d B=%d/%d", madeA, goneA, madeB, goneB)
	}
	p.Do(SetTo(bSig, 1))
	p.Frame()
	if madeA != 1 || goneA != 0 {
		t.Fatalf("rebuilding B disturbed A: A=%d/%d, want 1/0", madeA, goneA)
	}
	dispose()
	dispose = nil
	if goneA != 1 || goneB != madeB {
		t.Fatalf("after dispose: A=%d/%d B=%d/%d", madeA, goneA, madeB, goneB)
	}
}

// An overlay that borrows a widget built via Scope.Mount outside the overlay
// must still unmount both Components and Custom nodes when the overlay closes.
func TestOverlayAdoptsBorrowedScopeMountOnClose(t *testing.T) {
	t.Parallel()
	open := State(true)
	compUp, compDown := 0, 0
	customUp, customDown := 0, 0

	var borrowed Widget
	var borrowedDispose Cleanup
	p := NewProbe(Component(func(b Build) Widget {
		scope := CurrentScope()
		borrowed, borrowedDispose = scope.Mount(func() Widget {
			c := Component(func(cb Build) Widget {
				compUp++
				cb.OnCleanup(func() { compDown++ })
				return sized(20, 20)
			})
			cust := Custom(func(m *Mount) *scopeTestNode {
				customUp++
				m.OnCleanup(func() { customDown++ })
				return &scopeTestNode{size: Sz(20, 20)}
			})
			return FromFuncs(
				func(cs Constraints, env Env) Size {
					MeasureWidget(c, cs.Loosen(), env)
					MeasureWidget(cust, cs.Loosen(), env)
					return cs.Constrain(Sz(40, 20))
				},
				func(dst *Canvas, _ Rect) {
					dst.Paint(c, Rct(Pt(0, 0), Sz(20, 20)))
					dst.Paint(cust, Rct(Pt(20, 0), Sz(20, 20)))
				},
			)
		})
		b.OnCleanup(func() { borrowedDispose() })
		b.Present(open, NewOverlay(OverlaySpec{
			Layer: LayerPopover,
			Build: func(func()) Widget { return borrowed },
		}))
		return sized(100, 100)
	}), Sz(100, 100))
	defer p.Close()
	p.Frame()

	if compUp != 1 || compDown != 0 || customUp != 1 || customDown != 0 {
		t.Fatalf("overlay open: comp=%d/%d custom=%d/%d, want 1/0 1/0", compUp, compDown, customUp, customDown)
	}

	p.Do(SetTo(open, false))
	p.Frame()

	if compDown != 1 || customDown != 1 {
		t.Fatalf("overlay closed: compDown=%d customDown=%d, want 1/1", compDown, customDown)
	}
}

// A Scope.Mount created inside an overlay still disposes its Custom nodes
// immediately when its own Cleanup runs while the overlay stays open.
func TestScopeMountInsideOverlayDisposesBeforeOverlayCloses(t *testing.T) {
	t.Parallel()
	open := State(true)
	made, gone := 0, 0
	var row Widget
	var rowDispose Cleanup
	var ovComp *ComponentWidget

	p := NewProbe(Component(func(b Build) Widget {
		b.Present(open, NewOverlay(OverlaySpec{
			Layer: LayerPopover,
			Build: func(func()) Widget {
				ovComp = Component(func(Build) Widget {
					scope := CurrentScope()
					row, rowDispose = scope.Mount(func() Widget {
						return Custom(func(m *Mount) *scopeTestNode {
							made++
							m.OnCleanup(func() { gone++ })
							return &scopeTestNode{size: Sz(30, 20)}
						})
					})
					return FromFuncs(
						func(c Constraints, env Env) Size {
							if row == nil {
								return c.Constrain(Sz(30, 20))
							}
							return MeasureWidget(row, c, env)
						},
						func(dst *Canvas, r Rect) {
							if row != nil {
								dst.Paint(row, r)
							}
						},
					)
				})
				return ovComp
			},
		}))
		return sized(100, 100)
	}), Sz(100, 100))
	defer p.Close()
	p.Frame()

	if made != 1 || gone != 0 {
		t.Fatalf("open: made=%d gone=%d, want 1/0", made, gone)
	}
	rowDispose()
	row, rowDispose = nil, nil
	ovComp.Invalidate()
	p.Frame()

	if made != 1 || gone != 1 {
		t.Fatalf("row disposed while overlay open: made=%d gone=%d, want 1/1", made, gone)
	}
}

// Scope.Mount threads its scope boundary into ScopeIn(env), ownerless
// Components, Paint dst.Env(), RoleOfIn, Baseline, and Vacant.
func TestScopeMountTransparencyAndEnvPropagation(t *testing.T) {
	t.Parallel()
	tag := NewRole[string]()
	ownerlessUp, ownerlessDown := 0, 0
	ownerless := Component(func(b Build) Widget {
		ownerlessUp++
		b.OnCleanup(func() { ownerlessDown++ })
		return sized(20, 12)
	})
	var layoutScope, paintScope Scope

	var mounted Widget
	var dispose Cleanup
	host := Component(func(Build) Widget {
		scope := CurrentScope()
		mounted, dispose = scope.Mount(func() Widget {
			return WithRole(tag, "ok", FromFuncs(
				func(c Constraints, env Env) Size {
					layoutScope = ScopeIn(env)
					return MeasureWidget(ownerless, c, env)
				},
				func(dst *Canvas, r Rect) {
					paintScope = ScopeIn(dst.Env())
					dst.Paint(ownerless, r)
				},
			))
		})
		return FromFuncs(
			func(c Constraints, env Env) Size {
				if mounted == nil {
					return Size{}
				}
				if got, ok := RoleOfIn(tag, mounted, env); !ok || got != "ok" {
					t.Errorf("RoleOfIn = (%q, %v), want (ok, true)", got, ok)
				}
				return MeasureWidget(mounted, c, env)
			},
			func(dst *Canvas, r Rect) {
				if mounted != nil {
					dst.Paint(mounted, r)
				}
			},
		)
	})
	p := NewProbe(host, Sz(100, 100))
	defer p.Close()
	p.Frame()

	if ownerlessUp != 1 || ownerlessDown != 0 {
		t.Fatalf("ownerless before dispose: up=%d down=%d, want 1/0", ownerlessUp, ownerlessDown)
	}
	if layoutScope.IsZero() || layoutScope != paintScope {
		t.Fatalf("ScopeIn mismatch: layout=%v paint=%v", layoutScope, paintScope)
	}

	dispose()
	mounted = nil
	host.Invalidate()
	p.Frame()
	if ownerlessDown != 1 {
		t.Fatalf("ownerless after dispose: down=%d, want 1", ownerlessDown)
	}

	// Nil build returns nil widget (unwrapped) and a live dispose.
	rt := reactive.NewRuntime()
	var s Scope
	end := rt.Root(func() { s = CurrentScope() })
	defer end()
	w, done := s.Mount(func() Widget { return nil })
	if w != nil {
		t.Fatalf("Mount(nil) returned non-nil %T", w)
	}
	done()
}

// Moving a keyed Custom between slots of the same parent must remove its stale
// lastBySlot entry so disposal leaves zero references in lastBySlot.
func TestKeyedCustomSlotMoveClearsStaleLastBySlot(t *testing.T) {
	t.Parallel()
	slotIdx := State(0)
	parent := new(int)
	gone := 0

	var child Widget
	var dispose Cleanup
	host := Component(func(Build) Widget {
		scope := CurrentScope()
		child, dispose = scope.Mount(func() Widget {
			cust := Custom(func(m *Mount) *scopeTestNode {
				m.OnCleanup(func() { gone++ })
				return &scopeTestNode{size: Sz(20, 20)}
			}).Key("moved")
			return FromFuncs(
				func(c Constraints, env Env) Size {
					s := reactive.Get(slotIdx)
					defer EndParentLayoutIn(env, parent)
					defer EnterLayoutSlotIn(env, parent, s).Leave()
					return MeasureWidget(cust, c, env)
				},
				func(*Canvas, Rect) {},
			)
		})
		return FromFuncs(
			func(c Constraints, env Env) Size {
				if child == nil {
					return Size{}
				}
				return MeasureWidget(child, c, env)
			},
			func(*Canvas, Rect) {},
		)
	})

	p := NewProbe(host, Sz(100, 100))
	defer p.Close()
	p.Frame()

	p.Do(SetTo(slotIdx, 1))
	p.Frame()

	if n := len(p.world().custom.lastBySlot); n != 1 {
		t.Fatalf("lastBySlot len after slot 0->1 move = %d, want 1", n)
	}

	dispose()
	child = nil
	host.Invalidate()
	p.Frame()

	if gone != 1 {
		t.Fatalf("gone = %d, want 1", gone)
	}
	if n := len(p.world().custom.lastBySlot); n != 0 {
		t.Fatalf("stale lastBySlot entries after dispose: %d", n)
	}
}

// Two distinct envTables with identical values (such as a scroll A->B->A
// returning to an earlier Env revision) must be considered cache-equivalent.
func TestOnlyUnreadViewportChangedAcceptsEqualDistinctTables(t *testing.T) {
	t.Parallel()
	w := activeWorld()
	k := NewEnvKey[int]("k")
	vpKey := NewEnvKey[benchViewport]("vp")
	base := Env{w: w, rev: nextRev()}.With(vpKey, benchViewport(1))
	// Two distinct tables carrying the exact same values and viewport pointer.
	a := base.With(k, 7)
	b := base.With(k, 7)
	b.vals = withEnvTable(base.vals, k.id, k.mask, 7, false)
	b.rev = nextRev()
	if !a.onlyUnreadViewportChanged(b) {
		t.Fatal("distinct envTables with identical values should match cache")
	}
	// Even after reading the viewport, identical viewport pointers still match.
	_, _ = a.Get(vpKey)
	if !a.onlyUnreadViewportChanged(b) {
		t.Fatal("identical read viewport pointer across distinct envTables should still match")
	}
}

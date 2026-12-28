package ggui

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// TestDirectCustomInOverlayDisposesImmediatelyAndMountBuildEnv verifies:
//   - A direct Custom widget mounted inside UI.Present(overlay) belongs to the
//     overlay's entryOwner and is immediately destroyed when the overlay closes
//     (cleanup == 1, m.Port().Post(...) == false).
//   - Mount.Build() threads the custom node's live subtree Env so Effects and
//     Present overlays created from Mount.Build() inherit subtree Env values.
func TestDirectCustomInOverlayDisposesImmediatelyAndMountBuildEnv(t *testing.T) {
	t.Parallel()

	themeTagKey := NewEnvKey[string]("mount-theme-tag")

	t.Run("DirectCustomInPresentOverlay", func(t *testing.T) {
		var (
			mounts   int
			cleanups int
			port     Port
			dismiss  Cleanup
		)

		customInOverlay := Custom(func(m *Mount) *leafNode {
			mounts++
			port = m.Port()
			m.OnCleanup(func() { cleanups++ })
			return &leafNode{
				layout: func(lc *Layout, c Constraints) Size {
					lc.Present()
					return c.Constrain(Sz(60, 30))
				},
			}
		})

		root := Component(func(b Build) Widget {
			open := State(true)
			b.Present(open, NewOverlay(OverlaySpec{
				Layer: LayerModal,
				Build: func(close func()) Widget {
					dismiss = close
					return customInOverlay
				},
			}))
			return sized(120, 80)
		})

		p := NewProbe(root, Sz(200, 120))
		defer p.Close()

		p.Frame()
		if mounts != 1 || cleanups != 0 {
			t.Fatalf("after open: mounts=%d cleanups=%d, want 1, 0", mounts, cleanups)
		}
		if !port.Post(func(UI) {}) {
			t.Fatal("expected Port.Post == true while overlay is open")
		}

		// Dismiss overlay directly -> direct Custom inside overlay must dispose IMMEDIATELY.
		dismiss()
		if cleanups != 1 {
			t.Fatalf("after overlay close: cleanups=%d, want 1 immediately", cleanups)
		}
		if port.Post(func(UI) {}) {
			t.Fatal("expected Port.Post == false immediately after overlay closed")
		}

		// Subsequent frame does not remount or double-cleanup.
		p.Frame()
		if mounts != 1 || cleanups != 1 {
			t.Fatalf("after next frame: mounts=%d cleanups=%d, want 1, 1", mounts, cleanups)
		}
	})

	t.Run("MountBuildInheritsSubtreeEnv", func(t *testing.T) {
		var (
			effectSawEnv  string
			overlaySawEnv string
		)
		open := State(true)
		sig := State(1)

		host := Custom(func(m *Mount) *leafNode {
			m.Build().Effect(func(r Read) Cleanup {
				_ = r.Get(sig)
				effectSawEnv, _ = r.Env().Get(themeTagKey)
				return nil
			})
			m.Build().Present(open, NewOverlay(OverlaySpec{
				Layer: LayerModal,
				Build: func(func()) Widget {
					return FromFuncs(
						func(c Constraints, env Env) Size {
							overlaySawEnv, _ = env.Get(themeTagKey)
							return c.Constrain(Sz(40, 20))
						},
						func(*Canvas, Rect) {},
					)
				},
			}))
			return &leafNode{
				layout: func(lc *Layout, c Constraints) Size {
					lc.Present()
					return c.Constrain(Sz(40, 20))
				},
			}
		})

		p := NewProbe(Provide(themeTagKey, "custom-subtree", host), Sz(200, 100))
		defer p.Close()

		p.Frame()
		if effectSawEnv != "custom-subtree" {
			t.Fatalf("Mount.Build().Effect Env = %q, want %q", effectSawEnv, "custom-subtree")
		}
		if overlaySawEnv != "custom-subtree" {
			t.Fatalf("Mount.Build().Present Env = %q, want %q", overlaySawEnv, "custom-subtree")
		}
	})
}

// TestStableSiblingComponentCacheHitPreservesCustomMount verifies that
// inside Stable, when sibling Component 0 hits its layout cache while sibling
// Component 1 re-measures, sibling 1 NEVER collides with or destroys sibling 0's
// Custom mount (even inside an unslotted container).
func TestStableSiblingComponentCacheHitPreservesCustomMount(t *testing.T) {
	t.Parallel()

	var (
		mountsA, cleanupsA int
		mountsB, cleanupsB int
	)
	sigB := State(10.0)

	customA := Custom(func(m *Mount) *leafNode {
		mountsA++
		m.OnCleanup(func() { cleanupsA++ })
		return &leafNode{
			layout: func(lc *Layout, c Constraints) Size {
				lc.Present()
				return c.Constrain(Sz(30, 20))
			},
			paint: func(pc *Paint) {
				pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: 200, A: 255})
			},
		}
	})

	customB := Custom(func(m *Mount) *leafNode {
		mountsB++
		m.OnCleanup(func() { cleanupsB++ })
		return &leafNode{
			layout: func(lc *Layout, c Constraints) Size {
				lc.Present()
				w := lc.Get(sigB)
				return c.Constrain(Sz(w, 20))
			},
			paint: func(pc *Paint) {
				pc.Canvas().FillRect(pc.Rect(), color.NRGBA{B: 200, A: 255})
			},
		}
	})

	compA := Component(func(Build) Widget { return customA })
	compB := Component(func(Build) Widget { return customB })
	// Deliberately use unslotted legacyRowWidget inside Stable to test the hardest case.
	scene := Stable(&legacyRowWidget{gap: 8, children: []Widget{compA, compB}})

	p := NewProbe(scene, Sz(200, 100)).Loose().Strict()
	defer p.Close()

	p.Frame()
	if mountsA != 1 || cleanupsA != 0 || mountsB != 1 || cleanupsB != 0 {
		t.Fatalf("frame 1: A=(%d,%d) B=(%d,%d)", mountsA, cleanupsA, mountsB, cleanupsB)
	}

	// Only compB invalidates; compA hits its layout cache!
	reactive.Set(sigB, 55.0)
	p.Frame()
	if mountsA != 1 || cleanupsA != 0 {
		t.Fatalf("sibling A mount was disturbed when only sibling B re-laid out: mountsA=%d cleanupsA=%d", mountsA, cleanupsA)
	}
	if mountsB != 1 || cleanupsB != 0 {
		t.Fatalf("sibling B remounted unexpectedly: mountsB=%d cleanupsB=%d", mountsB, cleanupsB)
	}
}

// dynamicSlotRow is a slotted container whose children can shrink/shift in place
// to test EndParentLayout unvisited mount sweeping and m.Keep non-bleed.
type dynamicSlotRow struct {
	widgetseal.Impl
	children []Widget
	rects    []Rect
}

func (r *dynamicSlotRow) Layout(c Constraints, env Env) Size {
	defer EndParentLayout(r)
	r.rects = r.rects[:0]
	x := 0.0
	maxH := 0.0
	for i, ch := range r.children {
		leave := EnterLayoutSlot(r, i)
		sz := MeasureWidget(ch, Loose(c.Max()), env)
		leave()
		r.rects = append(r.rects, Rct(Pt(x, 0), sz))
		x += sz.W
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	return c.Constrain(Sz(x, maxH))
}

func (r *dynamicSlotRow) Paint(dst *Canvas, rect Rect) {
	for i, ch := range r.children {
		cr := r.rects[i]
		cr.Origin = cr.Origin.Add(rect.Origin)
		dst.PaintSlot(r, i, ch, cr)
	}
}

// TestUnvisitedMountSweepAndKeepNonBleed verifies:
//   - When a parent stops visiting a child slot, EndParentLayout immediately
//     destroys the unvisited Custom mount (cleanups run, Port rejects posts).
//   - When sibling 0 disappears and sibling 1 shifts into slot 0, sibling 1
//     NEVER inherits sibling 0's Mount.Keep state (both for distinct Custom
//     literals AND for blueprints made by a shared helper closure).
//   - CustomWidget.Key(k) preserves mount identity and Keep state across shifts.
func TestUnvisitedMountSweepAndKeepNonBleed(t *testing.T) {
	t.Parallel()

	t.Run("SweepAndKeepNonBleedDistinctBlueprints", func(t *testing.T) {
		type boxState struct{ tag string }
		var (
			cleanupsA, cleanupsB int
			portA                Port
			keptB                *boxState
		)

		makeShared := func(tag string, cleanups *int, portOut *Port, keptOut **boxState) CustomWidget {
			return Custom(func(m *Mount) *leafNode {
				st := m.Keep(func() boxState { return boxState{tag: tag} })
				if keptOut != nil {
					*keptOut = st
				}
				if portOut != nil {
					*portOut = m.Port()
				}
				m.OnCleanup(func() { *cleanups++ })
				return &leafNode{
					layout: func(lc *Layout, c Constraints) Size {
						lc.Present()
						return c.Constrain(Sz(30, 20))
					},
				}
			})
		}

		childA := makeShared("A", &cleanupsA, &portA, nil)
		childB := makeShared("B", &cleanupsB, nil, &keptB)

		row := &dynamicSlotRow{children: []Widget{childA, childB}}
		rev := State(0)
		root := FromFuncs(
			func(c Constraints, env Env) Size {
				_ = reactive.Get(rev)
				return row.Layout(c, env)
			},
			func(dst *Canvas, r Rect) { dst.Paint(row, r) },
		)

		p := NewProbe(root, Sz(200, 100)).Loose()
		defer p.Close()

		p.Frame()
		if cleanupsA != 0 || cleanupsB != 0 || keptB == nil || keptB.tag != "B" {
			t.Fatalf("frame 1: cleanups=(%d,%d) keptB=%+v", cleanupsA, cleanupsB, keptB)
		}

		// Remove childA -> childB shifts from slot 1 to slot 0; slot 1 becomes unvisited.
		row.children = []Widget{childB}
		reactive.Set(rev, 1)
		p.Frame()

		if cleanupsA != 1 {
			t.Fatalf("expected childA cleanup == 1 after removal, got %d", cleanupsA)
		}
		if portA.Post(func(UI) {}) {
			t.Fatal("expected removed childA Port.Post == false")
		}
		if cleanupsB != 1 {
			t.Fatalf("expected unvisited slot 1 old childB mount to be swept (cleanupsB=1), got %d", cleanupsB)
		}
		if keptB.tag != "B" {
			t.Fatalf("m.Keep bleed! shifted childB inherited tag=%q, want \"B\"", keptB.tag)
		}
	})

	t.Run("ExplicitKeyPreservesIdentityAcrossShift", func(t *testing.T) {
		type boxState struct{ count int }
		var (
			mountsA, cleanupsA int
			mountsB, cleanupsB int
			keptB              *boxState
		)

		childA := Custom(func(m *Mount) *leafNode {
			mountsA++
			m.OnCleanup(func() { cleanupsA++ })
			return &leafNode{layout: func(lc *Layout, c Constraints) Size { lc.Present(); return c.Constrain(Sz(30, 20)) }}
		}).Key("key-a")

		childB := Custom(func(m *Mount) *leafNode {
			mountsB++
			keptB = m.Keep(func() boxState { return boxState{count: 1} })
			m.OnCleanup(func() { cleanupsB++ })
			return &leafNode{layout: func(lc *Layout, c Constraints) Size { lc.Present(); return c.Constrain(Sz(30, 20)) }}
		}).Key("key-b")

		row := &dynamicSlotRow{children: []Widget{childA, childB}}
		rev := State(0)
		root := FromFuncs(
			func(c Constraints, env Env) Size {
				_ = reactive.Get(rev)
				return row.Layout(c, env)
			},
			func(dst *Canvas, r Rect) { dst.Paint(row, r) },
		)

		p := NewProbe(root, Sz(200, 100)).Loose()
		defer p.Close()

		p.Frame()
		keptB.count = 77

		// Shift childB from slot 1 to slot 0 while removing childA.
		row.children = []Widget{childB}
		reactive.Set(rev, 1)
		p.Frame()

		if cleanupsA != 1 {
			t.Fatalf("expected keyed childA swept (cleanupsA=1), got %d", cleanupsA)
		}
		if mountsB != 1 || cleanupsB != 0 || keptB.count != 77 {
			t.Fatalf("keyed childB should survive shift intact: mountsB=%d cleanupsB=%d count=%d",
				mountsB, cleanupsB, keptB.count)
		}
	})
}

// TestZeroBoundsPaintOnlyStillRunsUserEffect verifies that when a 0x0
// bounds widget's Paint-only signal changes, user Effect callbacks attached to
// that signal STILL run in both Probe.Frame and Window.frameOn.
func TestZeroBoundsPaintOnlyStillRunsUserEffect(t *testing.T) {
	t.Parallel()

	t.Run("Probe", func(t *testing.T) {
		sig := State(1)
		var effectSeen []int

		zeroWidget := Leaf(
			func(lc *Layout, c Constraints) Size {
				lc.Present()
				return Size{} // 0x0 bounds -> empty paintDamage!
			},
			func(pc *Paint) {
				_ = pc.Get(sig)
			},
		)

		root := Component(func(b Build) Widget {
			b.Effect(func(r Read) Cleanup {
				effectSeen = append(effectSeen, r.Get(sig))
				return nil
			})
			return zeroWidget
		})

		p := NewProbe(root, Sz(100, 100)).Loose().Strict()
		defer p.Close()

		p.Frame()
		if len(effectSeen) != 1 || effectSeen[0] != 1 {
			t.Fatalf("frame 1 effectSeen=%v, want [1]", effectSeen)
		}

		reactive.Set(sig, 2)
		p.Frame()
		if len(effectSeen) != 2 || effectSeen[1] != 2 {
			t.Fatalf("0x0 paint-only change skipped user Effect in Probe! effectSeen=%v, want [1 2]", effectSeen)
		}
		if p.LayoutCount() != 1 {
			t.Fatalf("expected 0 extra layouts on 0x0 paint-only change, got %d", p.LayoutCount())
		}
	})

	t.Run("Window", func(t *testing.T) {
		sig := State(10)
		var effectSeen []int

		zeroWidget := Leaf(
			func(lc *Layout, c Constraints) Size {
				lc.Present()
				return Size{} // 0x0 bounds
			},
			func(pc *Paint) {
				_ = pc.Get(sig)
			},
		)

		wp := NewWindowProbe(func() Widget {
			return Component(func(b Build) Widget {
				b.Effect(func(r Read) Cleanup {
					effectSeen = append(effectSeen, r.Get(sig))
					return nil
				})
				return FromFuncs(
					func(c Constraints, env Env) Size {
						_ = zeroWidget.Layout(Loose(c.Max()), env)
						return c.Max()
					},
					func(dst *Canvas, r Rect) {
						dst.Paint(zeroWidget, Rect{Origin: r.Origin})
					},
				)
			})
		}, Sz(100, 100))
		defer wp.Close()

		wp.Step(0)
		if len(effectSeen) != 1 || effectSeen[0] != 10 {
			t.Fatalf("frame 1 effectSeen=%v, want [10]", effectSeen)
		}

		// Mutate Paint-only signal on 0x0 widget: user Effect MUST STILL run
		// without triggering extra layout, and because an Effect ran (which may
		// have mutated a plain field painted by a visible widget) Window paints
		// whole rather than skipping.
		reactive.Set(sig, 20)
		f2 := wp.Step(0)
		if len(effectSeen) != 2 || effectSeen[1] != 20 {
			t.Fatalf("0x0 paint-only change skipped user Effect in Window! effectSeen=%v, want [10 20] (painted=%v)", effectSeen, f2.Painted)
		}
		if wp.w.layoutCount != 1 {
			t.Fatalf("expected 0 extra layouts on 0x0 paint-only change, got %d", wp.w.layoutCount)
		}
		if f2.Painted != FrameWhole {
			t.Fatalf("expected whole repaint after non-animation Effect ran on 0x0 paint-only change, got %v", f2.Painted)
		}
	})

	t.Run("WindowSkipsWithoutEffect", func(t *testing.T) {
		sig := State(10)
		zeroWidget := Leaf(
			func(lc *Layout, c Constraints) Size {
				lc.Present()
				return Size{} // 0x0 bounds
			},
			func(pc *Paint) {
				_ = pc.Get(sig)
			},
		)
		wp := NewWindowProbe(func() Widget {
			return FromFuncs(
				func(c Constraints, env Env) Size {
					_ = zeroWidget.Layout(Loose(c.Max()), env)
					return c.Max()
				},
				func(dst *Canvas, r Rect) {
					dst.Paint(zeroWidget, Rect{Origin: r.Origin})
				},
			)
		}, Sz(100, 100))
		defer wp.Close()

		wp.Step(0)
		reactive.Set(sig, 20)
		f2 := wp.Step(0)
		if wp.w.layoutCount != 1 {
			t.Fatalf("expected 0 extra layouts on 0x0 paint-only change, got %d", wp.w.layoutCount)
		}
		if f2.Painted != FrameSkipped {
			t.Fatalf("expected 0x0 paint-only change with no Effect to skip GPU paint, got %v", f2.Painted)
		}
	})
}

// TestProbeStrictIncrementalLayoutAndZOrder verifies:
//   - Probe.Strict() catches a stale incremental-layout bug even on a frame
//     where p.laidThisFrame == true (root re-laid out, nested cache was stale).
//   - diffStrictDraws catches z-order inversions on overlapping draws
//     (red-over-blue vs blue-over-red) while still allowing disjoint reorderings.
func TestProbeStrictIncrementalLayoutAndZOrder(t *testing.T) {
	t.Parallel()

	t.Run("CatchesStaleIncrementalLayoutOnLaidFrame", func(t *testing.T) {
		buggyW := 40.0
		siblingSig := State(30.0)

		staleCached := Component(func(Build) Widget {
			return Leaf(
				func(lc *Layout, c Constraints) Size {
					lc.Present()
					return c.Constrain(Sz(buggyW, 20))
				},
				func(pc *Paint) {
					pc.Canvas().FillRect(pc.Rect(), color.NRGBA{R: 200, A: 255})
				},
			)
		})
		goodSibling := Leaf(
			func(lc *Layout, c Constraints) Size {
				lc.Present()
				return c.Constrain(Sz(lc.Get(siblingSig), 20))
			},
			func(pc *Paint) {
				pc.Canvas().FillRect(pc.Rect(), color.NRGBA{B: 200, A: 255})
			},
		)

		row := &dynamicSlotRow{children: []Widget{staleCached, goodSibling}}
		p := NewProbe(row, Sz(300, 100)).Loose().Strict()
		defer p.Close()

		p.Frame()
		if p.LayoutCount() != 1 {
			t.Fatalf("frame 1 LayoutCount=%d, want 1", p.LayoutCount())
		}

		// Mutate siblingSig so root lays out (laidThisFrame == true!) AND silently
		// mutate buggyW inside staleCached without invalidating its cache.
		reactive.Set(siblingSig, 60.0)
		buggyW = 110.0

		msg := expectPanicMsg(t, "Strict stale incremental layout", func() {
			p.Frame()
		})
		if !strings.Contains(msg, "Probe.Strict") {
			t.Fatalf("expected Probe.Strict mismatch panic, got %q", msg)
		}
	})

	t.Run("CatchesZOrderInversionOnOverlappingDraws", func(t *testing.T) {
		red := packColorRGBA(color.NRGBA{R: 255, A: 255})
		blue := packColorRGBA(color.NRGBA{B: 255, A: 255})
		opRed := strictDrawOp{kind: strictDrawFillRect, rect: Rct(Pt(10, 10), Sz(50, 50)), rgba: red}
		opBlue := strictDrawOp{kind: strictDrawFillRect, rect: Rct(Pt(20, 20), Sz(50, 50)), rgba: blue}

		// Overlapping red-over-blue vs blue-over-red MUST fail!
		err := diffStrictDraws([]strictDrawOp{opRed, opBlue}, []strictDrawOp{opBlue, opRed})
		if err == "" || !strings.Contains(err, "z-order mismatch") {
			t.Fatalf("expected z-order mismatch for inverted overlapping draws, got %q", err)
		}

		// Same order MUST pass!
		if err := diffStrictDraws([]strictDrawOp{opRed, opBlue}, []strictDrawOp{opRed, opBlue}); err != "" {
			t.Fatalf("expected matching order to pass, got %q", err)
		}

		// Disjoint non-overlapping draws may reorder (e.g. across partial merge).
		opFar := strictDrawOp{kind: strictDrawFillRect, rect: Rct(Pt(200, 10), Sz(40, 40)), rgba: blue}
		if err := diffStrictDraws([]strictDrawOp{opFar, opRed}, []strictDrawOp{opRed, opFar}); err != "" {
			t.Fatalf("expected disjoint draws in different order to pass, got %q", err)
		}
	})
}

func TestEndParentLayoutSweepsRemovedCachedCustomMount(t *testing.T) {
	t.Parallel()
	// BUG-6: replacing a Cached/Component wrapping a CustomNode inside a parent
	// slot with another widget must sweep & destroy the removed CustomNode in
	// EndParentLayoutIn, while a genuine Cached hit preserves it.
	cleanups := 0
	mounts := 0
	cust := Custom(func(m *Mount) *leafNode {
		mounts++
		m.OnCleanup(func() { cleanups++ })
		return &leafNode{
			layout: func(lc *Layout, c Constraints) Size {
				lc.Present()
				return c.Constrain(Sz(20, 20))
			},
			paint: func(*Paint) {},
		}
	})
	wrapped := Cached(cust)
	useCached := State(true)
	bump := State(0)

	row := &dynamicSlotRow{children: []Widget{wrapped}}
	p := ProbeBuilder(func() Widget {
		return FromFuncs(func(c Constraints, env Env) Size {
			_ = reactive.Get(bump)
			if reactive.Get(useCached) {
				row.children = []Widget{wrapped}
			} else {
				row.children = []Widget{sized(20, 20)}
			}
			return MeasureWidget(row, c, env)
		}, func(dst *Canvas, r Rect) {
			dst.Paint(row, r)
		})
	}, Sz(100, 40))
	defer p.Close()

	p.Frame()
	if mounts != 1 || cleanups != 0 {
		t.Fatalf("initial: mounts=%d cleanups=%d, want 1 and 0", mounts, cleanups)
	}

	// Re-layout row while wrapped hits its cache: mount must survive.
	reactive.Set(bump, 1)
	p.Frame()
	if mounts != 1 || cleanups != 0 {
		t.Fatalf("after cache hit: mounts=%d cleanups=%d, want 1 and 0", mounts, cleanups)
	}

	// Replace wrapped in slot 0 with a plain widget: CustomNode must be swept immediately.
	reactive.Set(useCached, false)
	p.Frame()
	if cleanups != 1 {
		t.Fatalf("removed Cached CustomNode leaked: cleanups=%d, want 1", cleanups)
	}
}

type twoInOneSlot struct {
	widgetseal.Impl
	SlotScope
	a, b Widget
}

func (s *twoInOneSlot) Layout(c Constraints, env Env) Size {
	defer EndParentLayoutIn(env, s)
	defer EnterLayoutSlotIn(env, s, 0).Leave()
	MeasureWidget(s.a, Loose(Sz(40, 20)), env)
	MeasureWidget(s.b, Loose(Sz(40, 20)), env)
	return c.Constrain(Sz(200, 40))
}

func (s *twoInOneSlot) Paint(dst *Canvas, r Rect) {
	defer EnterPaintSlot(s, 0)()
	dst.Paint(s.a, Rct(Pt(0, 0), Sz(40, 20)))
	dst.Paint(s.b, Rct(Pt(150, 0), Sz(40, 20)))
}

func TestPartialPaintResolvesSlottedAndStableCustomMountsByRect(t *testing.T) {
	// BUG-9: partial paint skipping earlier sibling must resolve the second
	// CustomWidget by lastWinRect inside both a multi-sibling slot and a
	// Stable wrapping an inner CachedWidget.
	makeNode := func(paintedIDs *[]int) CustomWidget {
		nextID := 0
		return Custom(func(*Mount) *leafNode {
			nextID++
			id := nextID
			return &leafNode{
				layout: func(lc *Layout, c Constraints) Size {
					lc.Present()
					return c.Constrain(Sz(40, 20))
				},
				paint: func(*Paint) {
					*paintedIDs = append(*paintedIDs, id)
				},
			}
		})
	}

	t.Run("slotted_multi_sibling", func(t *testing.T) {
		var painted []int
		bp := makeNode(&painted)
		wp := NewWindowProbe(func() Widget { return &twoInOneSlot{a: bp, b: bp} }, Sz(200, 40))
		defer wp.Close()
		wp.Step(0)
		painted = painted[:0]

		// Partial repaint touching only the right sibling (x=150..190): left
		// sibling (x=0..40) is > damageReach (48px) away and skipped!
		wp.Window().RepaintRect(Rct(Pt(150, 0), Sz(40, 20)))
		fr := wp.Step(0)
		if fr.Painted != FramePartial {
			t.Fatalf("expected FramePartial, got %v", fr.Painted)
		}
		if len(painted) != 1 || painted[0] != 2 {
			t.Fatalf("slotted partial paint resolved mounts %v, want [2]", painted)
		}
	})

	t.Run("stable_inner_cached", func(t *testing.T) {
		var painted []int
		bp := makeNode(&painted)
		inner := Cached(FromFuncs(
			func(c Constraints, env Env) Size {
				MeasureWidget(bp, Loose(Sz(40, 20)), env)
				MeasureWidget(bp, Loose(Sz(40, 20)), env)
				return c.Constrain(Sz(200, 40))
			},
			func(dst *Canvas, _ Rect) {
				dst.Paint(bp, Rct(Pt(0, 0), Sz(40, 20)))
				dst.Paint(bp, Rct(Pt(150, 0), Sz(40, 20)))
			},
		))
		wp := NewWindowProbe(func() Widget { return Stable(inner) }, Sz(200, 40))
		defer wp.Close()
		wp.Step(0)
		painted = painted[:0]

		wp.Window().RepaintRect(Rct(Pt(150, 0), Sz(40, 20)))
		fr := wp.Step(0)
		if fr.Painted != FramePartial {
			t.Fatalf("expected FramePartial, got %v", fr.Painted)
		}
		if len(painted) != 1 || painted[0] != 2 {
			t.Fatalf("Stable+Cached partial paint resolved mounts %v, want [2]", painted)
		}
	})
}

func TestCustomMountSteadyLayoutAndPaintZeroAllocs(t *testing.T) {
	// PERF-16: embedded lc/pc/paintRecordFn/rtScope on customMount keep steady
	// CustomNode Layout + Paint + Paint.Get allocation-free.
	sig := State(7)
	bp := Leaf(
		func(lc *Layout, c Constraints) Size {
			lc.Present()
			_ = lc.Get(sig)
			return c.Constrain(Sz(20, 20))
		},
		func(pc *Paint) {
			_ = pc.Get(sig)
		},
	)
	p := NewProbe(bp, Sz(40, 40))
	defer p.Close()
	p.Frame()

	w := p.world()
	cm := w.lookupCustom(bp.id, nil)
	if cm == nil {
		t.Fatal("missing custom mount")
	}
	env := p.layoutEnv()
	cs := Tight(Sz(20, 20))
	c := &p.canvas
	r := Rct(Pt(0, 0), Sz(20, 20))
	// Warm once.
	cm.layout(cs, env)
	cm.paint(c, r)

	allocs, where := allocsPerRun(100, func() {
		cm.layout(cs, env)
		cm.paint(c, r)
	})
	if allocs != 0 {
		t.Fatalf("steady CustomNode layout+paint allocs = %v, want 0\n%s", allocs, where)
	}
}

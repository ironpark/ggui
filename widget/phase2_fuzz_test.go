package widget_test

import (
	"image/color"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// FuzzTreeLayoutMetamorphic verifies the metamorphic invariant (L-3, L-1):
// inserting transparent proxies (If(true), Opacity(1), Tap, Component, Stable)
// at arbitrary positions in a widget tree (including around Flex/Expanded items
// inside Row/Column) produces IDENTICAL layout rects for every leaf and keeps
// every measured Viewport.Extent finite.
func FuzzTreeLayoutMetamorphic(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
	f.Add([]byte{0, 15, 255, 80, 40, 2, 1, 3, 4, 5, 6, 7})
	f.Add([]byte{3, 1, 2, 0, 10, 20, 30, 40, 50, 60, 70, 80})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 6 {
			return
		}
		winW := float64(120 + int(data[0])*2)
		winH := float64(120 + int(data[1])*2)
		isRow := data[2]&1 != 0
		n := int(data[3]%6) + 1
		gap := float64(data[4] % 16)
		proxyMask := data[5]

		wrapProxy := func(w ggui.Widget, kind byte) ggui.Widget {
			switch kind % 5 {
			case 0:
				return ggui.If(ggui.Const(true), func() ggui.Widget { return w })
			case 1:
				return widget.Opacity(w, 1)
			case 2:
				return widget.Tap(w, func(ggui.UI) {})
			case 3:
				return ggui.Component(func(ggui.Build) ggui.Widget { return w })
			default:
				return ggui.Stable(w)
			}
		}

		buildTree := func(withProxies bool) (ggui.Widget, []ggui.Rect) {
			rects := make([]ggui.Rect, n)
			children := make([]ggui.Widget, n)
			for i := range n {
				idx := i
				b0 := byte(i*17 + 3)
				b1 := byte(i*31 + 7)
				if 6+i*2+1 < len(data) {
					b0 = data[6+i*2]
					b1 = data[6+i*2+1]
				}
				w := float64(10 + int(b0%60))
				h := float64(10 + int(b1%60))
				leaf := ggui.FromFuncs(
					func(c ggui.Constraints, _ ggui.Env) ggui.Size {
						return c.Constrain(ggui.Sz(w, h))
					},
					func(_ *ggui.Canvas, r ggui.Rect) {
						rects[idx] = r
					},
				)
				var item ggui.Widget = leaf
				switch (b0 >> 5) % 4 {
				case 1:
					item = widget.Expanded(leaf)
				case 2:
					item = widget.Flexible(leaf)
				case 3:
					item = widget.Shrinkable(leaf)
				}
				if withProxies && (proxyMask&(1<<uint(i%8))) != 0 {
					item = wrapProxy(item, b1)
					if b1&8 != 0 {
						item = wrapProxy(item, b1+1)
					}
				}
				children[i] = item
			}
			var root ggui.Widget
			if isRow {
				root = widget.Row(children...).Gap(gap)
			} else {
				root = widget.Column(children...).Gap(gap)
			}
			return root, rects
		}

		baseTree, baseRects := buildTree(false)
		pBase := ggui.NewProbe(baseTree, ggui.Sz(winW, winH))
		defer pBase.Close()
		pBase.Frame()

		proxyTree, proxyRects := buildTree(true)
		pProxy := ggui.NewProbe(proxyTree, ggui.Sz(winW, winH))
		defer pProxy.Close()
		pProxy.Frame()

		for i := range n {
			r1, r2 := baseRects[i], proxyRects[i]
			if !isFinite(r1.Origin.X) || !isFinite(r1.Origin.Y) || !isFinite(r1.Size.W) || !isFinite(r1.Size.H) {
				t.Fatalf("leaf %d non-finite base rect: %+v", i, r1)
			}
			if math.Abs(r1.Origin.X-r2.Origin.X) > 1e-4 ||
				math.Abs(r1.Origin.Y-r2.Origin.Y) > 1e-4 ||
				math.Abs(r1.Size.W-r2.Size.W) > 1e-4 ||
				math.Abs(r1.Size.H-r2.Size.H) > 1e-4 {
				t.Fatalf("metamorphic proxy mismatch on leaf %d: base=%+v proxy=%+v", i, r1, r2)
			}
		}

		// Also verify ScrollViewport.Extent stays finite under arbitrary sizes.
		var extent float64
		scrollLeaf := ggui.FromFuncs(
			func(c ggui.Constraints, env ggui.Env) ggui.Size {
				if vp, ok := widget.ScrollViewportOf(env); ok {
					extent = vp.Extent
				}
				return c.Constrain(ggui.Sz(winW, winH*2))
			},
			func(*ggui.Canvas, ggui.Rect) {},
		)
		pScroll := ggui.NewProbe(widget.Scroll(scrollLeaf), ggui.Sz(winW, winH))
		defer pScroll.Close()
		pScroll.Frame()
		if !isFinite(extent) || extent < 0 {
			t.Fatalf("non-finite ScrollViewport.Extent: %v", extent)
		}
	})
}

// FuzzEachKeyedVirtualization verifies VirtualList invariants under arbitrary
// insert/delete/move/duplicate-key mutations and scroll jumps:
//   - 0 panics (including on duplicate keys, which report Diagnostic instead)
//   - live mounted rows <= visible + overscan + retain
//   - every removed/evicted row runs OnCleanup exactly once
//   - emptying the list leaves 0 live mounted rows
func FuzzEachKeyedVirtualization(f *testing.F) {
	f.Add([]byte{4, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
	f.Add([]byte{2, 0, 0, 1, 1, 2, 2, 3, 3, 4, 5, 6})
	f.Add([]byte{8, 255, 128, 64, 32, 16, 8, 4, 2, 1, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 4 {
			return
		}
		retain := int(data[0] % 6)
		useEstimated := data[1]&1 != 0
		const rowH = 20.0
		const viewH = 100.0

		items := ggui.State([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
		offset := ggui.State(0.0)
		var live atomic.Int64
		var cleanups atomic.Int64
		var mounts atomic.Int64

		vl := widget.VirtualList(items, func(v int) int { return v }, func(_ ggui.Build, k int, _ ggui.Source[int]) ggui.Widget {
			mounts.Add(1)
			live.Add(1)
			var once atomic.Bool
			reactive.OnCleanup(func() {
				if !once.CompareAndSwap(false, true) {
					t.Errorf("key %d cleanup ran more than once", k)
				}
				live.Add(-1)
				cleanups.Add(1)
			})
			h := rowH
			if useEstimated {
				h = rowH + float64((k&3)*5)
			}
			return widget.EmptyBox().Size(100, h)
		}).Retain(retain)
		if useEstimated {
			vl.EstimatedExtent(rowH)
		} else {
			vl.ItemExtent(rowH)
		}

		p := ggui.NewProbe(widget.Scroll(vl).BindOffset(offset), ggui.Sz(120, viewH))
		p.ExpectDiagnostics("duplicate-key")
		defer p.Close()
		p.Frame()

		cur := append([]int(nil), reactive.Peek(items)...)
		nextKey := 100
		for i := 2; i+1 < len(data); i += 2 {
			op := data[i] % 5
			arg := int(data[i+1])
			switch op {
			case 0: // append unique
				if len(cur) < 60 {
					nextKey++
					cur = append(cur, nextKey)
				}
			case 1: // delete
				if len(cur) > 0 {
					idx := arg % len(cur)
					cur = append(cur[:idx], cur[idx+1:]...)
				}
			case 2: // move / swap
				if len(cur) > 1 {
					a := arg % len(cur)
					b := (arg / 7) % len(cur)
					cur[a], cur[b] = cur[b], cur[a]
				}
			case 3: // inject duplicate key (must isolate without panic)
				if len(cur) > 0 && len(cur) < 60 {
					dup := cur[arg%len(cur)]
					cur = append(cur, dup)
				}
			case 4: // scroll jump
				maxOff := max(float64(len(cur))*rowH-viewH, 0)
				if maxOff > 0 {
					reactive.Set(offset, float64(arg%100)/100.0*maxOff)
				} else {
					reactive.Set(offset, 0)
				}
			}
			reactive.Set(items, append([]int(nil), cur...))
			p.Frame()

			// Bound check: visible (~viewH/rowH + overscan) + retain.
			// Overscan in virtual list can include viewport rows plus buffer;
			// generous upper bound catches unbounded retention leaks cleanly.
			maxAllowed := int64(viewH/rowH) + 20 + int64(retain)
			if len(cur) > int(maxAllowed) && live.Load() > maxAllowed {
				t.Fatalf("live mounted rows %d exceeded bound %d (len=%d retain=%d)", live.Load(), maxAllowed, len(cur), retain)
			}
		}

		// Emptying list must dispose every mounted row cleanly.
		reactive.Set(items, nil)
		p.Frame()
		if got := live.Load(); got != 0 {
			t.Fatalf("after emptying list, live=%d, want 0 (mounts=%d cleanups=%d)", got, mounts.Load(), cleanups.Load())
		}
		if mounts.Load() != cleanups.Load() {
			t.Fatalf("mounts=%d != cleanups=%d after emptying", mounts.Load(), cleanups.Load())
		}
	})
}

// FuzzMountedSettersAndDamage verifies the differential rendering oracle
// (Probe.Strict()) across arbitrary sequences of Paint-channel signal changes,
// Layout-channel signal changes, pointer events, and clock advances:
//   - Incremental / skipped / partial-damage frames MUST match a fresh full
//     layout + paint pass (M-1, M-2).
//   - Pure Paint-channel updates (Box.BindFill / Text.BindColor) MUST trigger
//     0 layouts!
func FuzzMountedSettersAndDamage(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{1, 1, 1, 2, 2, 3, 0, 4, 1, 2})
	f.Add([]byte{3, 4, 0, 1, 2, 3, 4, 0, 1, 2})

	f.Add([]byte{7, 5, 6, 8, 0, 1, 7, 7, 5, 7})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			return
		}
		palette := []color.Color{
			color.NRGBA{R: 220, G: 40, B: 40, A: 255},
			color.NRGBA{R: 40, G: 180, B: 60, A: 255},
			color.NRGBA{R: 40, G: 90, B: 220, A: 255},
			color.NRGBA{R: 230, G: 180, B: 30, A: 255},
		}
		fillSig := ggui.State[color.Color](palette[0])
		textColSig := ggui.State[color.Color](palette[1])
		radiusSig := ggui.State(4.0)
		widthSig := ggui.State(80.0)
		pad := ggui.State(ggui.Insets(8))
		progress := ggui.State(0.25)
		translated := ggui.State[color.Color](palette[1])
		dx, dy := float64(int8(data[0]))/2, float64(int8(data[1]))/3
		open := ggui.State(false)
		mounts, cleanups, expected := 0, 0, 0
		content := ggui.Custom(func(m *ggui.Mount) *widthProbeNode {
			mounts++
			m.OnCleanup(func() { cleanups++ })
			return &widthProbeNode{id: 1}
		})
		// A hidden Popup retains its content. Give it an explicit lifetime
		// so that each close disposes both instances of the same blueprint.
		rev := ggui.State(0)
		popup := widget.Popup(widget.Textf("anchor %d", rev), ggui.If(open, func() ggui.Widget { return widget.Row(content, content) })).BindOpen(open).Animated(false)
		pp := ggui.NewProbe(popup, ggui.Sz(240, 160)).Loose()
		defer pp.Close()
		pp.Frame()
		tr := ggui.NewProbe(widget.Center(widget.Transform(widget.EmptyBox().Size(24, 12).BindFill(translated)).Translate(dx, dy)), ggui.Sz(240, 160)).Strict()
		defer tr.Close()
		tr.Frame()
		clicks := ggui.State(0)

		p := ggui.ProbeBuilder(func() ggui.Widget {
			card := widget.Box(
				widget.Column(
					widget.Textf("n=%d", clicks).BindColor(textColSig),
					widget.EmptyBox().BindWidth(widthSig).Height(20).BindFill(fillSig).BindRadius(radiusSig),
				).Gap(6),
			).BindPadding(pad).Border(1, color.NRGBA{R: 80, G: 80, B: 80, A: 255}).BindFill(fillSig).BindRadius(radiusSig)
			return widget.Column(widget.Expanded(widget.Center(widget.Tap(card, ggui.AddBy(clicks, 1)))), ui.Progress(progress))
		}, ggui.Sz(240, 160)).Strict()
		defer p.Close()
		p.Frame()

		checkPopup := func() {
			live := 0
			if pp.Read(open) {
				live = 2
			}
			if mounts != expected || cleanups != expected-live {
				t.Fatalf("popup mounts=%d cleanups=%d want %d/%d", mounts, cleanups, expected, expected-live)
			}
		}
		for _, b := range data[:min(len(data), 64)] {
			switch b % 9 {
			case 0: // Paint-only fill change -> 0 layouts!
				before := p.LayoutCount()
				p.Set(fillSig, palette[int(b>>3)%len(palette)])
				p.Frame()
				if p.LayoutCount() != before {
					t.Fatalf("Paint-only BindFill change triggered layout: before=%d after=%d", before, p.LayoutCount())
				}
			case 1: // Paint-only text color + radius change -> 0 layouts!
				before := p.LayoutCount()
				p.Set(textColSig, palette[int(b>>3)%len(palette)])
				p.Set(radiusSig, float64((b>>3)%12+1))
				p.Frame()
				if p.LayoutCount() != before {
					t.Fatalf("Paint-only BindColor/BindRadius change triggered layout: before=%d after=%d", before, p.LayoutCount())
				}
			case 2: // Layout-channel width change
				p.Set(widthSig, float64(40+int(b>>3)*4))
				p.Frame()
			case 3: // Pointer click on center
				p.Click(ggui.Pt(120, 80))
			case 4: // Clock advance
				p.Advance(16 * time.Millisecond)
			case 5, 8: // Legacy Paint read with and without explicit layout changes.
				before := p.LayoutCount()
				next := int(b/9) % len(palette)
				if palette[next] == p.Read(fillSig) {
					next = (next + 1) % len(palette)
				}
				p.Set(fillSig, palette[next])
				p.Set(textColSig, palette[(int(b)/9+2)%4])
				value := float64(b) / 255
				if value == p.Read(progress) {
					value = 1 - value
				}
				p.Set(progress, value)
				if b%9 == 5 {
					p.Set(pad, ggui.Insets(float64(b%12+1)))
					width := float64(50 + b%100)
					if width == p.Read(widthSig) {
						width++
					}
					p.Set(widthSig, width)
				}
				p.Frame()
				if b%9 == 5 && p.LayoutCount() == before {
					t.Fatal("mixed update skipped layout")
				}
				if sem, ok := p.Semantics().Find(ggui.RoleProgress, ""); !ok || sem.Node.Now != p.Read(progress) {
					t.Fatal("stale progress after mixed update")
				}
			case 6:
				before := tr.LayoutCount()
				tr.Set(translated, palette[int(b/9)%4])
				tr.Frame()
				if tr.LayoutCount() != before {
					t.Fatal("translated fill triggered layout")
				}
			case 7:
				if !pp.Read(open) {
					expected += 2
				}
				pp.Set(open, !pp.Read(open))
			}
			pp.Update(rev, func(v int) int { return v + 1 })
			pp.Frame()
			checkPopup()
		}
		pp.Set(open, false)
		pp.Update(rev, func(v int) int { return v + 1 })
		pp.Frame()
		checkPopup()
		pp.AssertCleanClose(t)
		tr.AssertCleanClose(t)
		p.AssertCleanClose(t)
	})
}

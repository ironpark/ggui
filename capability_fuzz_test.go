package ggui_test

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

func FuzzCapabilityLifecycle(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 7, 6, 5, 4})
	f.Add([]byte{8, 6, 4, 7, 2, 5, 7, 4, 6, 9, 10})
	tag := ggui.NewEnvKey[int]("capability-offset")
	f.Fuzz(func(t *testing.T, ops []byte) {
		visible, open := ggui.State(true), ggui.State(false)
		key, n := ggui.State(0), ggui.State(0)
		store := ggui.NewStore(0)
		extra := ggui.Select(store, func(v *int) int { return *v })
		twice := ggui.Derived(func(r ggui.Read) int { return 2 * r.Get(n) })
		sum := ggui.Derived(func(r ggui.Read) int { return r.Get(twice) + r.Get(n) + r.Get(extra) })
		scoped := ggui.Derived(func(r ggui.Read) int {
			offset, _ := r.Env().Get(tag)
			return offset + r.Get(sum)
		})
		var effects, watches [2]int
		observer := func(i int) ggui.Widget {
			offset := (i + 1) * 1000
			return ggui.Provide(tag, offset, ggui.Component(func(b ggui.Build) ggui.Widget {
				effects[i], watches[i] = -1, -1
				b.Effect(func(r ggui.Read) ggui.Cleanup {
					effects[i] = r.Get(scoped)
					if want := offset + 3*r.Get(n) + r.Get(extra); effects[i] != want {
						t.Errorf("subtree %d observed glitch: got %d want %d", i, effects[i], want)
					}
					return nil
				})
				b.Watch(scoped, func(_ ggui.UI, v int) ggui.Cleanup { watches[i] = v; return nil })
				return widget.EmptyBox().Size(20, 20)
			}))
		}
		overlay := func() ggui.Overlay {
			return ggui.NewOverlay(ggui.OverlaySpec{Layer: ggui.LayerNotice, Duration: 20 * time.Millisecond, Build: func(func()) ggui.Widget { return widget.EmptyBox().Size(10, 10) }})
		}
		var port ggui.Port
		var disposed []ggui.Port
		mounts, cleanups := 0, 0
		root := ggui.If(visible, func() ggui.Widget {
			return ggui.Remount(key, func(b ggui.Build, k int) ggui.Widget {
				mounts++
				port = b.Port()
				own := port
				cleaned := false
				b.OnCleanup(func() {
					if cleaned {
						t.Errorf("key %d cleaned twice", k)
					}
					cleaned = true
					cleanups++
					disposed = append(disposed, own)
				})
				b.Present(open, overlay())
				return widget.Row(observer(0), observer(1))
			})
		})
		p := ggui.NewProbe(root, ggui.Sz(160, 100))
		defer p.Close()
		count, edits, wantMounts := 0, 0, 1
		mounted := true
		check := func() {
			t.Helper()
			live := 0
			if mounted {
				live = 1
			}
			if mounts != wantMounts || cleanups != wantMounts-live {
				t.Fatalf("mounts/cleanups %d/%d want %d/%d", mounts, cleanups, wantMounts, wantMounts-live)
			}
			for _, old := range disposed {
				if old.Post(func(ggui.UI) { t.Error("disposed post ran") }) {
					t.Fatal("disposed port accepted post")
				}
			}
			disposed = nil
		}
		p.Frame()
		check()
		for step, op := range ops[:min(len(ops), 64)] {
			delta := int(op)/11 + 1
			switch op % 11 {
			case 0:
				count = delta
				p.Set(n, count)
			case 1:
				count += delta
				p.Update(n, func(v int) int { return v + delta })
			case 2:
				p.Do(func(u ggui.UI) {
					if u.Peek(n) != count {
						t.Error("stale UI snapshot")
					}
					u.Set(n, delta)
					u.Update(n, func(v int) int { return v + 1 })
					u.Edit(store, func(v *int) { *v += delta })
				})
				count = delta + 1
				edits += delta
			case 3:
				p.Do(func(u ggui.UI) { u.Post(ggui.AddBy(n, delta)) })
				count += delta
			case 4:
				if mounted {
					if !port.Post(ggui.AddBy(n, delta)) {
						t.Fatal("live port rejected post")
					}
					count += delta
				}
			case 5:
				p.Update(key, func(k int) int { return k + 1 })
				if mounted {
					wantMounts++
				}
			case 6:
				mounted = !mounted
				p.Set(visible, mounted)
				if mounted {
					wantMounts++
				}
			case 7:
				p.Set(open, !p.Read(open))
			case 8:
				p.Do(func(u ggui.UI) { u.Present(overlay()) })
			case 9:
				p.Advance(time.Duration(delta) * time.Millisecond)
			case 10:
				p.Frame()
			}
			p.Frame()
			check()
			want := 3*count + edits
			if got := p.Read(sum); got != want {
				t.Fatalf("step %d sum=%d want %d", step, got, want)
			}
			if mounted {
				expected := [2]int{1000 + want, 2000 + want}
				if effects != expected || watches != expected {
					t.Fatalf("step %d effects=%v watches=%v want %v", step, effects, watches, expected)
				}
			}
		}
		p.AssertCleanClose(t)
		mounted = false
		check()
	})
}

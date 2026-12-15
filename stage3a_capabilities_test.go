package ggui_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func expectPanic3A(t *testing.T, label, wantSubstr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("%s: expected panic containing %q, got no panic", label, wantSubstr)
		}
		got := ""
		switch v := r.(type) {
		case string:
			got = v
		case error:
			got = v.Error()
		}
		if wantSubstr != "" && !strings.Contains(got, wantSubstr) {
			t.Fatalf("%s: panic = %v, want substring %q", label, r, wantSubstr)
		}
	}()
	fn()
}

func TestStage3AButtonDeclarativeHelpersAndAllUICapabilities(t *testing.T) {
	t.Parallel()

	count := ggui.State(0)
	flag := ggui.State(false)
	store := ggui.NewStore(struct{ Val int }{Val: 10})
	peeked := 0
	posted := false
	asyncOut := ""
	confirmed := ggui.State(false)
	toastUndone := ggui.State(false)

	root := widget.Column(
		ui.Button("+1", ggui.AddBy(count, 1)),
		ui.Button("Toggle", ggui.ToggleOn(flag)),
		ui.Button("EditStore", ggui.StoreAction(store, func(m *struct{ Val int }) { m.Val += 5 })),
		ui.Button("NilSafe", nil),
		ui.Button("AllCaps", func(u ggui.UI) {
			peeked = u.Peek(count)
			u.Set(flag, true)
			u.Update(count, func(n int) int { return n + 10 })
			u.Edit(store, func(m *struct{ Val int }) { m.Val += 1 })
			u.Post(func(u2 ggui.UI) {
				posted = true
				u2.Update(count, func(n int) int { return n + 1 })
			})
			u.Async("ping", func(_ context.Context, in string) (string, error) {
				return in + "-pong", nil
			}, func(u2 ggui.UI, out string, err error) {
				if err == nil {
					asyncOut = out
					u2.Set(flag, false)
				}
			})
		}),
		ui.Button("Open", func(u ggui.UI) {
			u.Present(ui.AlertDialog("Sure?", "Desc").
				Confirm("Yes", func(u2 ggui.UI) {
					u2.Set(confirmed, true)
					ui.Toast("Confirmed", "").Show(u2)
				}))
			ui.Toast("Opened", "").
				Action("Undo", func(u2 ggui.UI) {
					u2.Set(toastUndone, true)
					ui.Toast("Undone", "").Show(u2)
				}).
				Show(u)
		}),
	).Space(1)

	p := ggui.NewProbe(root, ggui.Sz(640, 480))
	defer p.Close()
	p.Frame()

	// Declarative helpers: AddBy, ToggleOn, StoreAction, nil safety.
	p.Tap("+1")
	p.Tap("+1")
	if got := reactive.Peek(count); got != 2 {
		t.Fatalf("after 2x AddBy(count, 1): count = %d, want 2", got)
	}
	p.Tap("Toggle")
	if !reactive.Peek(flag) {
		t.Fatal("ToggleOn did not flip flag to true")
	}
	p.Tap("EditStore")
	if got := store.Model().Val; got != 15 {
		t.Fatalf("StoreAction: Val = %d, want 15", got)
	}
	p.Tap("NilSafe") // must not panic

	// All UI capabilities inside a single Button click.
	p.Tap("AllCaps")
	p.Frame()
	if peeked != 2 {
		t.Fatalf("u.Peek(count) = %d, want 2", peeked)
	}
	if !posted {
		t.Fatal("u.Post did not execute on subsequent frame")
	}
	if got := reactive.Peek(count); got != 13 {
		t.Fatalf("after Update(+10) and Post(+1): count = %d, want 13", got)
	}
	if got := store.Model().Val; got != 16 {
		t.Fatalf("after u.Edit(+1): Val = %d, want 16", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	for asyncOut == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		p.Frame()
	}
	if asyncOut != "ping-pong" || reactive.Peek(flag) {
		t.Fatalf("u.Async completion: out=%q flag=%v, want ping-pong and false", asyncOut, reactive.Peek(flag))
	}

	// Open button presents AlertDialog AND shows Toast with Action.
	p.Tap("Open")
	p.Frame()
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Opened"); !ok {
		t.Fatal("expected Opened toast on LayerNotice after tapping Open")
	}
	if _, ok := p.FindText("Sure?"); !ok {
		t.Fatal("expected Sure? AlertDialog on LayerModal after tapping Open")
	}

	// Clicking Confirm inside AlertDialog closes AlertDialog and runs its ggui.Action with live UI.
	p.Tap("Yes")
	p.Frame()
	if !reactive.Peek(confirmed) {
		t.Fatal("AlertDialog.Confirm did not set confirmed=true")
	}
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Confirmed"); !ok {
		t.Fatal("expected Confirmed toast presented from AlertDialog.Confirm")
	}

	// Clicking Undo on the Opened toast closes it and runs its ggui.Action with live UI.
	p.Tap("Undo")
	p.Frame()
	if !reactive.Peek(toastUndone) {
		t.Fatal("Toast.Action did not set toastUndone=true")
	}
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Undone"); !ok {
		t.Fatal("expected Undone toast presented from Toast.Action")
	}
}

func TestStage3AInteractiveCallbacksAndCustomHandlersDeliverUI(t *testing.T) {
	t.Parallel()

	tapped := ggui.State(0)
	menuPicked := ggui.State(false)
	cmdRan := ggui.State(false)
	customPointer := ggui.State(0)
	customActivated := ggui.State(0)
	customKey := ggui.State(0)

	customNode := ggui.Custom(func(m *ggui.Mount) *stage3ACustomNode {
		m.Handle(ggui.Handlers{
			Pointer: func(u ggui.UI, ev ggui.PointerEvent) bool {
				if ev.Kind == ggui.PointerDown {
					u.Update(customPointer, func(n int) int { return n + 1 })
				}
				return false // let Activate handle PointerTap
			},
			Key: func(u ggui.UI, ev ggui.KeyEvent) bool {
				if ev.Kind == ggui.KeyPress && ev.Key == ggui.KeyA {
					u.Update(customKey, func(n int) int { return n + 1 })
					return true
				}
				return false
			},
			Activate: func(u ggui.UI) {
				u.Update(customActivated, func(n int) int { return n + 1 })
				ui.Toast("Activated", "").Show(u)
			},
			Describe: func() ggui.Semantics {
				return ggui.Semantics{Role: ggui.RoleButton, Name: "CustomAct"}
			},
		})
		return &stage3ACustomNode{}
	})

	query := ggui.State("")
	cmd := ui.Command(query,
		ui.CommandItem("RunCmd", func(u ggui.UI) {
			u.Set(cmdRan, true)
			ui.Toast("CmdToast", "").Show(u)
		}),
	)

	root := widget.Column(
		widget.Tap(widget.Box(widget.Text("TapMe")).Size(80, 28), ggui.AddBy(tapped, 1)),
		widget.Tap(widget.Box(widget.Text("NilTap")).Size(80, 28), nil),
		ui.Menu("Actions",
			ui.MenuItem("DoMenu", func(u ggui.UI) {
				u.Set(menuPicked, true)
				ui.Toast("MenuToast", "").Show(u)
			}),
		),
		customNode,
		cmd,
	).Space(1)

	p := ggui.NewProbe(root, ggui.Sz(480, 480))
	defer p.Close()
	p.Frame()

	// widget.Tap
	if r, ok := p.FindText("TapMe"); !ok {
		t.Fatal("missing TapMe")
	} else {
		p.Click(r.Rect.Center())
	}
	if r, ok := p.FindText("NilTap"); ok {
		p.Click(r.Rect.Center()) // nil callback must not panic
	}
	if reactive.Peek(tapped) != 1 {
		t.Fatalf("widget.Tap count = %d, want 1", reactive.Peek(tapped))
	}

	// ui.MenuItem
	p.Tap("Actions")
	p.Frame()
	p.Tap("DoMenu")
	p.Frame()
	if !reactive.Peek(menuPicked) {
		t.Fatal("ui.MenuItem did not run")
	}
	if _, ok := p.FindSemantics(ggui.RoleStatus, "MenuToast"); !ok {
		t.Fatal("expected MenuToast from MenuItem action")
	}

	// Custom Handlers: Pointer + Activate + Key
	node, ok := p.FindSemantics(ggui.RoleButton, "CustomAct")
	if !ok {
		t.Fatal("missing CustomAct node")
	}
	p.Click(node.Rect.Center())
	p.Frame()
	if reactive.Peek(customPointer) != 1 || reactive.Peek(customActivated) != 1 {
		t.Fatalf("custom click: pointer=%d activated=%d, want 1, 1", reactive.Peek(customPointer), reactive.Peek(customActivated))
	}
	if _, ok := p.FindSemantics(ggui.RoleStatus, "Activated"); !ok {
		t.Fatal("expected Activated toast from Handlers.Activate")
	}
	p.PerformAction(node.ID, ggui.SemanticsAction{Kind: ggui.ActionFocus})
	p.Type(ggui.Mods{}, ggui.KeyA)
	p.Type(ggui.Mods{}, ggui.KeyEnter)
	if reactive.Peek(customKey) != 1 || reactive.Peek(customActivated) != 2 {
		t.Fatalf("custom key: key=%d activated=%d, want 1, 2", reactive.Peek(customKey), reactive.Peek(customActivated))
	}

	// ui.CommandItem
	p.Tap("RunCmd")
	p.Frame()
	if !reactive.Peek(cmdRan) {
		t.Fatal("ui.CommandItem did not run")
	}
	if _, ok := p.FindSemantics(ggui.RoleStatus, "CmdToast"); !ok {
		t.Fatal("expected CmdToast from CommandItem action")
	}
}

type stage3ACustomNode struct{}

func (*stage3ACustomNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.Present()
	return c.Constrain(ggui.Sz(100, 28))
}

func (*stage3ACustomNode) Paint(*ggui.Paint) {}

func TestStage3ANewAppRequiresNonEmptyIDAndPassesBuild(t *testing.T) {
	t.Parallel()

	expectPanic3A(t, "empty ID", "ID", func() {
		_ = ggui.NewApp(ggui.AppConfig{}, func(b ggui.Build) ggui.Widget { return ggui.Empty() })
	})
	expectPanic3A(t, "whitespace ID", "ID", func() {
		_ = ggui.NewApp(ggui.AppConfig{ID: "   \t\n  "}, func(b ggui.Build) ggui.Widget { return ggui.Empty() })
	})
	expectPanic3A(t, "nil build", "non-nil build", func() {
		_ = ggui.NewApp(ggui.AppConfig{ID: "com.example.ok"}, nil)
	})

	app := ggui.NewApp(ggui.AppConfig{
		ID:    "com.example.stage3a",
		Title: "Stage 3A",
		Width: 400,
	}, func(b ggui.Build) ggui.Widget {
		return widget.Text("ok")
	})
	defer app.Close()
	if app.MainWindow() == nil {
		t.Fatal("NewApp returned nil MainWindow")
	}
}

func TestStage3ACanonicalBuildersPassLiveBuildWithUnmountCleanups(t *testing.T) {
	t.Parallel()

	t.Run("Component and Remount", func(t *testing.T) {
		t.Parallel()
		sig := ggui.State(1)
		key := ggui.State("a")
		showModal := ggui.State(false)

		var (
			compEffectRuns, compEffectCleanups int
			compWatchRuns, compWatchCleanups   int
			compCleanups                       int
			remountCleanups                    map[string]int = map[string]int{}
			remountWatchRuns                   map[string]int = map[string]int{}
			compPort                           ggui.Port
			capturedBuild                      ggui.Build
		)

		root := ggui.Component(func(b ggui.Build) ggui.Widget {
			capturedBuild = b
			compPort = b.Port()
			b.OnCleanup(func() { compCleanups++ })
			b.Effect(func(r ggui.Read) ggui.Cleanup {
				_ = r.Get(sig)
				compEffectRuns++
				return func() { compEffectCleanups++ }
			})
			b.Watch(sig, func(u ggui.UI, v int) ggui.Cleanup {
				compWatchRuns++
				return func() { compWatchCleanups++ }
			})
			b.Present(showModal, ui.Dialog("FromBuild", widget.Text("dialog body")))
			return ggui.Remount(key, func(rb ggui.Build, k string) ggui.Widget {
				rb.OnCleanup(func() { remountCleanups[k]++ })
				rb.Watch(sig, func(u ggui.UI, _ int) ggui.Cleanup {
					remountWatchRuns[k]++
					return nil
				})
				return widget.Text("key:" + k)
			})
		})

		p := ggui.NewProbe(root, ggui.Sz(320, 240))
		p.Frame()

		// Captured Build expired after setup returned.
		expectPanic3A(t, "expired Build", "expired Build", func() {
			capturedBuild.OnCleanup(func() {})
		})

		if compEffectRuns != 1 || compWatchRuns != 1 || remountWatchRuns["a"] != 1 {
			t.Fatalf("initial runs: effect=%d watch=%d remountWatch[a]=%d", compEffectRuns, compWatchRuns, remountWatchRuns["a"])
		}

		// Port.Post works while mounted.
		if !compPort.Post(ggui.AddBy(sig, 1)) {
			t.Fatal("b.Port().Post returned false while mounted")
		}
		p.Frame()
		if reactive.Peek(sig) != 2 || compEffectRuns != 2 || compEffectCleanups != 1 || compWatchRuns != 2 || compWatchCleanups != 1 {
			t.Fatalf("after Port.Post: sig=%d effect=%d/%d watch=%d/%d",
				reactive.Peek(sig), compEffectRuns, compEffectCleanups, compWatchRuns, compWatchCleanups)
		}

		// b.Present works.
		reactive.Set(showModal, true)
		p.Frame()
		if _, ok := p.FindText("dialog body"); !ok {
			t.Fatal("b.Present dialog not rendered")
		}
		reactive.Set(showModal, false)
		p.Frame()

		// Remount cleans up old key "a" and mounts "b".
		reactive.Set(key, "b")
		p.Frame()
		if remountCleanups["a"] != 1 || remountWatchRuns["b"] != 1 {
			t.Fatalf("remount transition: cleanups=%v watchRuns=%v", remountCleanups, remountWatchRuns)
		}

		// Closing probe runs all remaining cleanups and disables Port.
		p.Close()
		if compCleanups != 1 || remountCleanups["b"] != 1 || compEffectCleanups != 2 || compWatchCleanups != 2 {
			t.Fatalf("after close: compCleanups=%d remountB=%d effClean=%d watchClean=%d",
				compCleanups, remountCleanups["b"], compEffectCleanups, compWatchCleanups)
		}
		if compPort.Post(func(ggui.UI) {}) {
			t.Fatal("b.Port().Post returned true after unmount")
		}
	})

	t.Run("EachKeyed and VirtualList row Build cleanups", func(t *testing.T) {
		t.Parallel()
		for _, virtual := range []bool{false, true} {
			items := ggui.State([]string{"r1", "r2", "r3"})
			watchRuns := map[string]int{}
			effectCleanups := map[string]int{}
			rowCleanups := map[string]int{}
			rowPorts := map[string]ggui.Port{}
			modalOpen := ggui.State(false)

			buildRow := func(b ggui.Build, key string, item ggui.Source[string]) ggui.Widget {
				rowPorts[key] = b.Port()
				b.OnCleanup(func() { rowCleanups[key]++ })
				b.Effect(func(r ggui.Read) ggui.Cleanup {
					_ = r.Get(item)
					return func() { effectCleanups[key]++ }
				})
				b.Watch(item, func(u ggui.UI, v string) ggui.Cleanup {
					watchRuns[key]++
					return nil
				})
				if key == "r1" {
					b.Present(modalOpen, ui.Dialog("RowModal", widget.Text("from row r1")))
				}
				return widget.Box(widget.TextOf(item)).Size(120, 24)
			}

			var listWidget ggui.Widget
			if virtual {
				listWidget = widget.Scroll(widget.VirtualList(items, func(s string) string { return s }, buildRow).ItemExtent(24))
			} else {
				listWidget = widget.EachKeyed(items, func(s string) string { return s }, buildRow)
			}

			p := ggui.NewProbe(listWidget, ggui.Sz(200, 200))
			p.Frame()

			if watchRuns["r1"] != 1 || watchRuns["r2"] != 1 || watchRuns["r3"] != 1 {
				t.Fatalf("virtual=%v: initial watchRuns=%v", virtual, watchRuns)
			}

			// Row r1's b.Present works while r1 is mounted, and dismisses when r1 unmounts.
			reactive.Set(modalOpen, true)
			p.Frame()
			if _, ok := p.FindText("from row r1"); !ok {
				t.Fatalf("virtual=%v: expected r1's b.Present dialog", virtual)
			}

			// Remove r1: its cleanups run, its dialog closes, and its Port stops accepting posts.
			reactive.Set(items, []string{"r2", "r3"})
			p.Frame()
			if rowCleanups["r1"] != 1 || effectCleanups["r1"] != 1 {
				t.Fatalf("virtual=%v: r1 cleanups=%d effectCleanups=%d, want 1, 1", virtual, rowCleanups["r1"], effectCleanups["r1"])
			}
			if _, ok := p.FindText("from row r1"); ok {
				t.Fatalf("virtual=%v: r1's b.Present dialog leaked after row unmount", virtual)
			}
			if rowPorts["r1"].Post(func(ggui.UI) {}) {
				t.Fatalf("virtual=%v: r1 Port accepted post after unmount", virtual)
			}

			p.Close()
			if rowCleanups["r2"] != 1 || rowCleanups["r3"] != 1 {
				t.Fatalf("virtual=%v: after close cleanups=%v, want 1 each", virtual, rowCleanups)
			}
		}
	})
}

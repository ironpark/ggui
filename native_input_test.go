package ggui

import "testing"

type mockNativeView struct {
	mode     nativeMode
	focused  []bool
	keys     []nativeKey
	texts    []string
	pointers []nativePointer
}

func (v *mockNativeView) nativeAttach(nativeAttachment) (nativeMode, error) { return v.mode, nil }
func (v *mockNativeView) nativePlace(nativePlacement)                       {}
func (v *mockNativeView) nativeDetach()                                     {}
func (v *mockNativeView) nativeSetFocused(f bool)                           { v.focused = append(v.focused, f) }
func (v *mockNativeView) nativeKeySink() nativeKeySink                      { return v }
func (v *mockNativeView) nativePointerSink() nativePointerSink              { return v }
func (v *mockNativeView) sendKey(k nativeKey) bool                          { v.keys = append(v.keys, k); return true }
func (v *mockNativeView) sendText(s string)                                 { v.texts = append(v.texts, s) }
func (v *mockNativeView) sendPointer(p nativePointer)                       { v.pointers = append(v.pointers, p) }
func (v *mockNativeView) sendWheel(nativeWheel)                             {}

func runInWindowLoop(w *Window, fn func()) {
	prev := runningLoop()
	setRunning(&w.frameLoop)
	defer restoreRunning(prev, &w.frameLoop)
	fn()
}

func TestNativeInputOutlivedGuardsKeyAndFocus(t *testing.T) {
	t.Parallel()
	appA := New(Config{}, func() Widget { return sized(100, 100) })
	defer appA.Close()
	appB := New(Config{}, func() Widget { return sized(100, 100) })
	defer appB.Close()
	winA := appA.MainWindow()
	winB := appB.MainWindow()

	v := &mockNativeView{mode: nativeTexture}
	host := newNativeHost(v)

	// Attach to winA and deliver initial key press.
	if _, _, _, ok := host.attach(winA, nativeTarget{}, false); !ok {
		t.Fatal("failed to attach native view to winA")
	}
	runInWindowLoop(winA, func() {
		if !host.input.ConsumesKey(KeyEvent{Kind: KeyPress, Key: KeyA}) {
			t.Fatal("winA should consume keys while owning texture view")
		}
		host.input.HandleKey(KeyEvent{Kind: KeyFocus})
		host.input.HandleKey(KeyEvent{Kind: KeyPress, Key: KeyA})
		host.input.HandleKey(KeyEvent{Kind: KeyText, Text: "a"})
	})
	if len(v.focused) != 1 || !v.focused[0] || len(v.keys) != 1 || len(v.texts) != 1 {
		t.Fatalf("winA delivery failed: focused=%v keys=%v texts=%v", v.focused, v.keys, v.texts)
	}

	// Reparent to winB; winA still holds stale hit region to host.input.
	if _, _, _, ok := host.attach(winB, nativeTarget{}, false); !ok {
		t.Fatal("failed to attach native view to winB")
	}
	v.focused, v.keys, v.texts, v.pointers = nil, nil, nil, nil

	// Press KeyC on winB so winB owns held=[KeyC].
	runInWindowLoop(winB, func() {
		host.input.HandleKey(KeyEvent{Kind: KeyPress, Key: KeyC})
	})
	if len(v.keys) != 1 || v.keys[0].key != KeyC || !v.keys[0].pressed {
		t.Fatalf("winB key press failed: %+v", v.keys)
	}
	v.keys = nil

	// Stale events delivered from winA must be completely ignored.
	runInWindowLoop(winA, func() {
		if host.input.ConsumesKey(KeyEvent{Kind: KeyPress, Key: KeyB}) {
			t.Fatal("outlived winA reported ConsumesKey=true")
		}
		host.input.HandleKey(KeyEvent{Kind: KeyFocus})
		host.input.HandleKey(KeyEvent{Kind: KeyPress, Key: KeyB})
		host.input.HandleKey(KeyEvent{Kind: KeyText, Text: "stale"})
		host.input.HandleKeyRelease(KeyEvent{Kind: KeyRelease, Key: KeyC})
		if host.input.HandlePointer(PointerEvent{Kind: PointerDown, Pos: Pt(5, 5), Button: MouseButtonLeft}) {
			t.Fatal("outlived winA consumed pointer event")
		}
	})
	if len(v.focused) != 0 || len(v.keys) != 0 || len(v.texts) != 0 || len(v.pointers) != 0 {
		t.Fatalf("outlived winA leaked input to winB: focused=%v keys=%v texts=%v ptrs=%v",
			v.focused, v.keys, v.texts, v.pointers)
	}
	if len(host.input.held) != 1 || host.input.held[0] != KeyC {
		t.Fatalf("outlived winA mutated winB held keys: %v", host.input.held)
	}

	// After detaching from winB (owner==nil), winB must not focus or forward keys either.
	host.detachLease(winB)
	v.focused, v.keys, v.texts = nil, nil, nil
	runInWindowLoop(winB, func() {
		if host.input.ConsumesKey(KeyEvent{Kind: KeyPress, Key: KeyD}) {
			t.Fatal("detached winB reported ConsumesKey=true")
		}
		host.input.HandleKey(KeyEvent{Kind: KeyFocus})
		host.input.HandleKey(KeyEvent{Kind: KeyPress, Key: KeyD})
		host.input.HandleKey(KeyEvent{Kind: KeyText, Text: "detached"})
	})
	if len(v.focused) != 0 || len(v.keys) != 0 || len(v.texts) != 0 {
		t.Fatalf("detached winB leaked input: focused=%v keys=%v texts=%v", v.focused, v.keys, v.texts)
	}
}

func TestNativeInputMultiButtonReleaseOutsideSlot(t *testing.T) {
	t.Parallel()
	r := Rct(Pt(0, 0), Sz(100, 100))

	t.Run("left+right down inside, drag outside, right up outside, left up outside", func(t *testing.T) {
		app := New(Config{}, func() Widget { return sized(200, 200) })
		defer app.Close()
		w := app.MainWindow()
		v := &mockNativeView{mode: nativeTexture}
		host := newNativeHost(v)
		if _, _, _, ok := host.attach(w, nativeTarget{}, false); !ok {
			t.Fatal("attach failed")
		}
		w.input.setRegions([]hitRegion{{rect: r, full: r, pointer: host.input, key: host.input}}, nil, regionIndex{scopeAt: -1})

		runInWindowLoop(w, func() {
			// Press Left then Right inside slot.
			w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonLeft}})
			w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonRight}})
			// Move outside slot: secondary Right button is released on exit while Left stays captured.
			w.input.dispatch(frameInput{pos: Pt(150, 20)})
			if !host.input.inside || host.input.buttons != nativeButtonLeft.mask() {
				t.Fatalf("while dragging Left outside: inside=%v buttons=%b, want true / Left", host.input.inside, host.input.buttons)
			}
			// Release Right outside (not routed to slot), then release Left outside.
			w.input.dispatch(frameInput{pos: Pt(150, 20), up: []MouseButton{MouseButtonRight}})
			w.input.dispatch(frameInput{pos: Pt(150, 20), up: []MouseButton{MouseButtonLeft}})
		})

		if host.input.buttons != 0 {
			t.Fatalf("orphaned h.buttons = %b, want 0", host.input.buttons)
		}
		if host.input.inside {
			t.Fatal("h.inside remained true after all buttons released outside")
		}
		var leftUps, rightUps, leaves int
		for _, p := range v.pointers {
			switch p.kind {
			case nativePointerUp:
				if p.button == nativeButtonLeft {
					leftUps++
				} else if p.button == nativeButtonRight {
					rightUps++
				}
			case nativePointerLeave:
				leaves++
			}
		}
		if leftUps != 1 || rightUps != 1 || leaves != 1 {
			t.Fatalf("leftUps=%d rightUps=%d leaves=%d, want 1/1/1 (events=%+v)", leftUps, rightUps, leaves, v.pointers)
		}
	})

	t.Run("left+right down inside, left up inside, move outside, right up outside", func(t *testing.T) {
		app := New(Config{}, func() Widget { return sized(200, 200) })
		defer app.Close()
		w := app.MainWindow()
		v := &mockNativeView{mode: nativeTexture}
		host := newNativeHost(v)
		if _, _, _, ok := host.attach(w, nativeTarget{}, false); !ok {
			t.Fatal("attach failed")
		}
		w.input.setRegions([]hitRegion{{rect: r, full: r, pointer: host.input, key: host.input}}, nil, regionIndex{scopeAt: -1})

		runInWindowLoop(w, func() {
			w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonLeft}})
			w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonRight}})
			// Release capturing Left inside slot (in.pressed becomes nil); Right is still down.
			w.input.dispatch(frameInput{pos: Pt(20, 20), up: []MouseButton{MouseButtonLeft}})
			if host.input.buttons != nativeButtonRight.mask() {
				t.Fatalf("after Left up inside: buttons=%b, want Right", host.input.buttons)
			}
			// Move outside slot: Right is not captured by ggui so it must be released and view left.
			w.input.dispatch(frameInput{pos: Pt(150, 20)})
			w.input.dispatch(frameInput{pos: Pt(150, 20), up: []MouseButton{MouseButtonRight}})
		})

		if host.input.buttons != 0 || host.input.inside {
			t.Fatalf("after leaving with uncaptured Right: buttons=%b inside=%v, want 0 / false",
				host.input.buttons, host.input.inside)
		}
	})

	t.Run("single-button drag outside retains capture until release", func(t *testing.T) {
		app := New(Config{}, func() Widget { return sized(200, 200) })
		defer app.Close()
		w := app.MainWindow()
		v := &mockNativeView{mode: nativeTexture}
		host := newNativeHost(v)
		if _, _, _, ok := host.attach(w, nativeTarget{}, false); !ok {
			t.Fatal("attach failed")
		}
		w.input.setRegions([]hitRegion{{rect: r, full: r, pointer: host.input, key: host.input}}, nil, regionIndex{scopeAt: -1})

		runInWindowLoop(w, func() {
			w.input.dispatch(frameInput{pos: Pt(20, 20), down: []MouseButton{MouseButtonLeft}})
			w.input.dispatch(frameInput{pos: Pt(150, 20)})
			if !host.input.inside || host.input.buttons != nativeButtonLeft.mask() {
				t.Fatalf("during single-button drag outside: inside=%v buttons=%b", host.input.inside, host.input.buttons)
			}
			w.input.dispatch(frameInput{pos: Pt(150, 20), up: []MouseButton{MouseButtonLeft}})
		})

		if host.input.inside || host.input.buttons != 0 {
			t.Fatalf("after single-button drag release: inside=%v buttons=%b", host.input.inside, host.input.buttons)
		}
	})
}

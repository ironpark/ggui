//go:build (unix && !ios && !android) || windows

package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/remote"
	"github.com/ironpark/ggwd/remote/viewer"
)

// TestMultiWindowEndToEnd exercises multi-window rendering, per-window routed
// input, dynamic App.OpenWindow during Run, closing secondary windows without
// dropping the app or terminating ggviewer, hot-restart reuse by Identity with
// 250ms reaping of unclaimed secondary windows, App.Quit preserving mainWin,
// and real host multi-monitor reporting via ggui.Screens().
func TestMultiWindowEndToEnd(t *testing.T) {
	if os.Getenv("GGUI_E2E") == "" {
		t.Skip("GGUI_E2E is not set")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" &&
		os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("WAYLAND_SOCKET") == "" {
		t.Skip("no display (DISPLAY, WAYLAND_DISPLAY and WAYLAND_SOCKET are not set)")
	}

	bin := t.TempDir()
	exe := func(name string) string {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return filepath.Join(bin, name)
	}
	viewerExe, appExe := exe("ggviewer"), exe("multiapp")
	build(t, "-o", viewerExe, ".")
	build(t, "-tags", "ggwd_remote", "-o", appExe, "./testdata/multiapp")

	dir, err := os.MkdirTemp("", "ggvm")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })

	v := startViewer(t, viewerExe, filepath.Join(dir, "v.sock"))
	ready := v.expect("ready", 0)
	if ready.Socket == "" {
		t.Fatal("ready named no socket")
	}

	// 1. Pre-Run 2 windows open and render independently in distinct colors.
	app := v.startAppEnv(appExe, ready.Socket, "MULTIAPP_MODE=two")
	w1 := v.dumpWindowUntil(filepath.Join(bin, "w1_blue.png"), 1, "window 1 blue", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0x20, 0x50, 0xd0, 0xff})
	})
	checkDrawn(t, "window 1 initial frame", w1)
	w2 := v.dumpWindowUntil(filepath.Join(bin, "w2_red.png"), 2, "window 2 red", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0xd8, 0x38, 0x20, 0xff})
	})
	checkDrawn(t, "window 2 initial frame", w2)

	// 2. Verify ggui.Screens() AND Window.Screen() on both opened windows report real host monitors.
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyS, Pressed: true})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyS})
	deadline := time.Now().Add(5 * time.Second)
	for {
		v.logMu.Lock()
		logs := v.stderr.String()
		v.logMu.Unlock()
		if strings.Contains(logs, "MULTIAPP_SCREENS count=") {
			if strings.Contains(logs, "MULTIAPP_SCREENS count=0") {
				t.Fatalf("ggui.Screens() returned 0 monitors:\n%s", logs)
			}
			if strings.Contains(logs, `main=""`) || strings.Contains(logs, `insp=""`) {
				t.Fatalf("Window.Screen().ID was empty on an opened window:\n%s", logs)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for MULTIAPP_SCREENS log:\n%s", logs)
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 3. Per-window routed input: pressing C on window 2 turns ONLY window 2 yellow.
	v.inputWindow(2, ggwd.KeyEvent{Key: ggwd.KeyC, Pressed: true})
	v.inputWindow(2, ggwd.KeyEvent{Key: ggwd.KeyC})
	v.dumpWindowUntil(filepath.Join(bin, "w2_yellow.png"), 2, "window 2 yellow", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0xe8, 0xc8, 0x20, 0xff})
	})
	if m := v.dumpWindow(filepath.Join(bin, "w1_still_blue.png"), 1); !cornerClose(m, color.NRGBA{0x20, 0x50, 0xd0, 0xff}) {
		t.Fatal("input to window 2 leaked to window 1")
	}

	// Pressing C on window 1 turns window 1 green while window 2 stays yellow.
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyC, Pressed: true})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyC})
	v.dumpWindowUntil(filepath.Join(bin, "w1_green.png"), 1, "window 1 green", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0x20, 0xc0, 0x40, 0xff})
	})

	// 4. Dynamic App.OpenWindow during Run opens window 3 (purple).
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyD, Pressed: true})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyD})
	w3 := v.dumpWindowUntil(filepath.Join(bin, "w3_purple.png"), 3, "window 3 purple", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0x90, 0x28, 0xc8, 0xff})
	})
	checkDrawn(t, "dynamic window 3", w3)

	// 5. Closing secondary windows (programmatically via w2.Close() and via
	// user close request on window 3) must NOT drop the app or emit window-closed.
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyX, Pressed: true})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyX})
	v.send(command{Type: cmdDebugWindow, WindowID: 3, Action: "close"})

	// Verify window 1 still responds to resize while the app stays alive.
	beforeSize := w1.Bounds().Size()
	v.send(command{Type: cmdDebugWindow, WindowID: 1, Action: "resize", Width: 480, Height: 340})
	resized := v.dumpWindowUntil(filepath.Join(bin, "w1_resized.png"), 1, "window 1 resized", func(m image.Image) bool {
		return m.Bounds().Size() != beforeSize
	})
	checkDrawn(t, "window 1 after secondary closes and resize", resized)
	v.assertNoEvent(evWindowClosed)

	// 6. Hot-restart: reopen 2 windows, then hot-restart with only main-win (mode=one).
	// main-win must reuse the resized 480x340 window, and insp-win must be reaped
	// after the 250ms grace delay without emitting window-closed.
	v.restartEnv(app, appExe, ready.Socket, "MULTIAPP_MODE=two")
	app = v.cur
	v.dumpWindowUntil(filepath.Join(bin, "w2_reopened.png"), 2, "restarted window 2 red", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0xd8, 0x38, 0x20, 0xff})
	})
	v.restartEnv(app, appExe, ready.Socket, "MULTIAPP_MODE=one")
	app = v.cur
	teal := v.dumpWindowUntil(filepath.Join(bin, "w1_teal.png"), 1, "rebuilt window 1 teal", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0x18, 0xa8, 0xb8, 0xff})
	})
	if teal.Bounds().Size() != resized.Bounds().Size() {
		t.Errorf("reused main-win size = %v, want %v", teal.Bounds().Size(), resized.Bounds().Size())
	}
	// Let the 250ms reaper fire and close unclaimed insp-win.
	time.Sleep(500 * time.Millisecond)
	v.assertNoEvent(evWindowClosed)

	// 7. Close secondary window via [X] (user close) and THEN call App.Quit() in the
	// SAME app session: closing secondary [X] must NOT poison closeAskedIDs, so App.Quit()
	// must keep mainWin open (no window-closed event).
	v.restartEnv(app, appExe, ready.Socket, "MULTIAPP_MODE=two")
	app = v.cur
	v.dumpWindowUntil(filepath.Join(bin, "w2_before_close_then_quit.png"), 2, "window 2 before [X] then Quit", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0xd8, 0x38, 0x20, 0xff})
	})
	v.send(command{Type: cmdDebugWindow, WindowID: 2, Action: "close"})
	time.Sleep(200 * time.Millisecond)
	v.assertNoEvent(evWindowClosed)
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyQ, Pressed: true})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyQ})
	v.expect(evAppDetached, app.Process.Pid)
	time.Sleep(250 * time.Millisecond)
	v.assertNoEvent(evWindowClosed)

	// 8. App.Quit() with 2 live windows must actually close secondary window 2 while
	// keeping mainWin alive (no window-closed event).
	app = v.startAppEnv(appExe, ready.Socket, "MULTIAPP_MODE=two")
	v.dumpWindowUntil(filepath.Join(bin, "w2_before_quit.png"), 2, "window 2 before App.Quit", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0xd8, 0x38, 0x20, 0xff})
	})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyQ, Pressed: true})
	v.inputWindow(1, ggwd.KeyEvent{Key: ggwd.KeyQ})
	v.expect(evAppDetached, app.Process.Pid)
	time.Sleep(300 * time.Millisecond)
	v.assertNoEvent(evWindowClosed)
	// Dumping window_id=2 after App.Quit must fail (no file written) because window 2 closed.
	w2GonePath := filepath.Join(bin, "w2_after_quit.png")
	if m := v.dumpWindow(w2GonePath, 2); m != nil {
		t.Fatal("window 2 remained open after App.Quit()")
	}

	// 9. User closing the FINAL window via [X] (debug-window close on the sole window)
	// must emit evWindowClosed and shut down the viewer cleanly without needing cmdQuit.
	app = v.startAppEnv(appExe, ready.Socket, "MULTIAPP_MODE=one")
	v.dumpWindowUntil(filepath.Join(bin, "w1_final_close.png"), 1, "window 1 before final [X] close", func(m image.Image) bool {
		return cornerClose(m, color.NRGBA{0x18, 0xa8, 0xb8, 0xff})
	})
	v.send(command{Type: cmdDebugWindow, WindowID: 1, Action: "close"})
	v.expect(evWindowClosed, 0)
	v.wait()
}

func (v *e2eViewer) startAppEnv(exe, socket string, extraEnv ...string) *exec.Cmd {
	v.t.Helper()
	cmd := exec.Command(exe)
	cmd.Env = append(append(os.Environ(), remote.EnvSocket+"="+socket), extraEnv...)
	log := &lockedWriter{mu: &v.logMu, w: v.stderr}
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		v.t.Fatal(err)
	}
	v.apps = append(v.apps, cmd)
	v.cur = cmd
	v.expect("app-attached", cmd.Process.Pid)
	v.expect("first-frame", cmd.Process.Pid)
	return cmd
}

func (v *e2eViewer) restartEnv(app *exec.Cmd, exe, socket string, extraEnv ...string) {
	v.t.Helper()
	_ = app.Process.Kill()
	_, _ = app.Process.Wait()
	v.expect("app-detached", app.Process.Pid)
	v.startAppEnv(exe, socket, extraEnv...)
}

func (v *e2eViewer) inputWindow(windowID uint32, ev ggwd.Event) {
	v.t.Helper()
	in, ok := viewer.Input(ev)
	if !ok {
		v.t.Fatalf("%T is not input", ev)
	}
	v.send(command{Type: cmdDebugInput, WindowID: windowID, Input: &in})
}

func (v *e2eViewer) dumpWindow(path string, windowID uint32) image.Image {
	v.t.Helper()
	v.send(command{Type: cmdDebugDump, Path: path, WindowID: windowID})
	for {
		if ev := v.expect("dumped", 0); ev.Path == path {
			break
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		return nil
	}
	return m
}

func (v *e2eViewer) dumpWindowUntil(path string, windowID uint32, what string, ok func(image.Image) bool) image.Image {
	v.t.Helper()
	deadline := time.Now().Add(e2eTimeout)
	for {
		if m := v.dumpWindow(path, windowID); m != nil && ok(m) {
			return m
		}
		if time.Now().After(deadline) {
			v.t.Fatalf("no dump of window %d showed %s in %v (last %s)", windowID, what, e2eTimeout, path)
		}
		time.Sleep(150 * time.Millisecond)
	}
}

func (v *e2eViewer) assertNoEvent(typ string) {
	v.t.Helper()
	for {
		select {
		case ev := <-v.events:
			if ev.Type == typ {
				v.t.Fatalf("unexpected %s event: %+v", typ, ev)
			}
		default:
			return
		}
	}
}

func cornerClose(m image.Image, want color.NRGBA) bool {
	if m == nil {
		return false
	}
	b := m.Bounds()
	if b.Dx() < 20 || b.Dy() < 20 {
		return false
	}
	r, g, bl, a := m.At(b.Min.X+8, b.Min.Y+8).RGBA()
	dr := int(r>>8) - int(want.R)
	dg := int(g>>8) - int(want.G)
	db := int(bl>>8) - int(want.B)
	da := int(a>>8) - int(want.A)
	return absInt(dr) <= 16 && absInt(dg) <= 16 && absInt(db) <= 16 && absInt(da) <= 16
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

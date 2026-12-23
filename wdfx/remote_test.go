// Copyright 2026 The ggwd Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build ggwd_remote && ((unix && !ios && !android) || windows)

package wdfx_test

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"testing"
	"time"

	ggfxremote "github.com/ironpark/ggfx/remote"
	"github.com/ironpark/ggui/wdfx"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/remote"
)

func runWindowApp() error {
	var windows []*ggwd.Window
	return wdfx.Run(ggwd.HandlerFunc(func(ev ggwd.Event) error {
		switch ev := ev.(type) {
		case ggwd.StartEvent:
			for _, size := range []image.Point{{120, 80}, {200, 100}} {
				w, err := ggwd.NewWindow(&ggwd.WindowOptions{Width: float64(size.X), Height: float64(size.Y), Resizable: true})
				if err != nil {
					return err
				}
				windows = append(windows, w)
			}
		case ggwd.FrameEvent:
			v, ok := wdfx.Frame(ev)
			if !ok || v.Screen.Bounds().Size() != image.Pt(ev.Width, ev.Height) {
				return fmt.Errorf("invalid screen for %dx%d", ev.Width, ev.Height)
			}
			v.Screen.Fill(color.RGBA{0x11, 0x22, 0x33, 0xff})
		case ggwd.KeyEvent:
			for _, w := range windows {
				w.RequestFrame()
			}
		}
		return nil
	}), nil, nil)
}

// TestRemoteScreens runs the real ggfx remote driver in a child process.
// The viewer reads the driver's screen descriptions from shared memory.
func TestRemoteScreens(t *testing.T) {
	cmd, conn := startRemoteApp(t)
	send := func(m remote.Message) {
		t.Helper()
		if err := conn.Send(m); err != nil {
			t.Fatal(err)
		}
	}
	var shm []byte
	receive := func() remote.Message {
		t.Helper()
		for {
			m, err := conn.Receive()
			if err != nil {
				t.Fatal(err)
			}
			sm, ok := m.(*remote.SharedMemory)
			if !ok {
				return m
			}
			b, err := sm.Map()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { remote.Unmap(b) })
			shm = b
		}
	}

	info, err := (ggfxremote.Info{A8: true, MaxImageSize: 4096}).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	send(&remote.Welcome{Version: remote.Version, Driver: info})
	m := receive()
	if _, ok := m.(*remote.Hello); !ok {
		t.Fatalf("expected Hello, got %T", m)
	}
	send(&remote.Monitors{Monitors: []remote.Monitor{{ID: "primary", Width: 1440, Height: 900, Scale: 2, RefreshRate: 60}}})
	send(&remote.SystemColorMode{})
	for id := uint32(1); id <= 2; id++ {
		m := receive()
		if o, ok := m.(*remote.OpenWindow); !ok || o.WindowID != id {
			t.Fatalf("expected OpenWindow %d, got %+v", id, m)
		}
	}
	batch := func() (*remote.Batch, []byte) {
		t.Helper()
		m := receive()
		b, ok := m.(*remote.Batch)
		if !ok || !b.Present {
			t.Fatalf("expected a presenting batch, got %+v", m)
		}
		return b, shm[b.Offset : b.Offset+b.Length]
	}
	first := remote.Config{WindowID: 1, Scale: 2, Visible: true, Focused: true, MonitorID: "primary"}
	for _, size := range []image.Point{{120, 80}, {130, 90}} {
		first.Width, first.Height = float64(size.X), float64(size.Y)
		first.PixelWidth, first.PixelHeight = size.X*2, size.Y*2
		send(&first)
		b, data := batch()
		if w, h, err := ggfxremote.ScreenSize(data); err != nil || w != first.PixelWidth || h != first.PixelHeight {
			t.Fatalf("screen %dx%d, want %dx%d: %v", w, h, first.PixelWidth, first.PixelHeight, err)
		}
		send(&remote.Ack{Seq: b.Seq})
	}
	// A minimized surface consumes input without presenting. Restore it
	// before configuring the second window.
	minimized := first
	minimized.PixelWidth, minimized.PixelHeight = 0, 0
	minimized.State = uint8(ggwd.WindowStateMinimized)
	send(&minimized)
	send(&remote.Input{WindowID: 1, Seq: 1, Kind: remote.InputMouseMove, X: 1, Y: 1})
	for {
		m := receive()
		if b, ok := m.(*remote.Batch); ok && !b.Present {
			send(&remote.Ack{Seq: b.Seq})
			continue
		}
		if idle, ok := m.(*remote.Idle); !ok || idle.InputSeq != 1 {
			t.Fatalf("expected idle while minimized, got %+v", m)
		}
		break
	}
	send(&first)
	restored, _ := batch()
	send(&remote.Ack{Seq: restored.Seq})

	send(&remote.Config{WindowID: 2, Width: 200, Height: 100, PixelWidth: 200, PixelHeight: 100, Scale: 1, Visible: true, MonitorID: "primary"})
	b, _ := batch()
	// An input while a batch is in flight can draw both windows in the other slot.
	send(&remote.Input{WindowID: 1, Seq: 2, Kind: remote.InputKey, Key: int(ggwd.KeyA), Pressed: true})
	both, data := batch()
	if both.InputSeq != 2 || both.Offset == b.Offset || both.Seq != b.Seq+1 {
		t.Fatalf("in-flight batches %+v and %+v", b, both)
	}
	screens, err := ggfxremote.ScreenSizes(data)
	if err != nil || len(screens) != 2 {
		t.Fatalf("screens %+v: %v", screens, err)
	}
	for i, want := range []image.Point{{260, 180}, {200, 100}} {
		s := screens[i]
		if s.SurfaceID != uint32(i+1) || image.Pt(s.Width, s.Height) != want {
			t.Errorf("screen %+v, want surface %d at %v", s, i+1, want)
		}
	}
	send(&remote.Ack{Seq: b.Seq})
	send(&remote.Ack{Seq: both.Seq})
	send(&remote.Close{WindowID: 1})
	send(&remote.Close{WindowID: 2})
	for {
		switch m := receive().(type) {
		case *remote.Batch:
			// The app may already have sent Closed and exited behind this
			// batch, so the ack can meet a closed socket; Closed is still
			// to be read.
			_ = conn.Send(&remote.Ack{Seq: m.Seq})
		case *remote.Closed:
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
}

func startRemoteApp(t *testing.T) (*exec.Cmd, *remote.Conn) {
	t.Helper()
	// Keep the Unix socket name short even with a long test name.
	dir, err := os.MkdirTemp("", "wdfx")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "s")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "WDFX_WINDOW_CHILD=1", remote.EnvSocket+"="+path)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	})
	deadline, _ := ctx.Deadline()
	if err := ln.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	c, err := ln.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	conn := remote.NewConn(c)
	t.Cleanup(func() { conn.Close() })
	if err := c.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	return cmd, conn
}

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

//go:build !ggwd_remote && ((unix && !ios && !android) || windows)

package wdfx_test

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"os"
	"os/exec"

	"testing"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/wdfx"
	"github.com/ironpark/ggwd"
)

func TestBackgroundFrames(t *testing.T) {
	if os.Getenv("GGUI_E2E") == "" {
		t.Skip("set GGUI_E2E=1 to open a native window")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0])
	cmd.Env = append(os.Environ(), "WDFX_WINDOW_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("background frames: %v\n%s", err, out)
	}
}

// Hide and later minimize the only window. Ordinary frames should wait
// while the viewer can still draw and read pixels in background frames.
func runWindowApp() error {
	var w *ggwd.Window
	var img *ggfx.Image
	phase := 0 // 0 shown, 1 hidden, 2 shown again, 3 minimized
	backgrounds := 0
	framesWhileAway := map[int]int{} // by phase
	deadline := time.Now().Add(10 * time.Second)
	next := func() {
		backgrounds = 0
		switch phase {
		case 1:
			w.Hide()
		case 2:
			w.Show()
		case 3:
			w.Minimize()
		}
		w.RequestFrame()
		ggwd.RequestBackgroundFrame()
	}
	err := wdfx.Run(ggwd.HandlerFunc(func(ev ggwd.Event) error {
		if time.Now().After(deadline) {
			return fmt.Errorf("phase %d: %d background frames in 10s", phase, backgrounds)
		}
		switch ev := ev.(type) {
		case ggwd.StartEvent:
			var err error
			w, err = ggwd.NewWindow(&ggwd.WindowOptions{Title: "ggwd background frames", Width: 160, Height: 120})
			if err != nil {
				return err
			}
			img = ggfx.NewImage(4, 4)
		case ggwd.FrameEvent:
			view, ok := wdfx.Frame(ev)
			if !ok {
				return errors.New("missing ggfx view")
			}
			view.Screen.Fill(color.Black)
			if phase == 1 || phase == 3 {
				framesWhileAway[phase]++
			}
			if phase == 0 || phase == 2 {
				phase++
				next()
			}
		case ggwd.BackgroundFrameEvent:
			want := color.RGBA{byte(backgrounds), 0x80, 0, 0xff}
			img.Fill(want)
			if got := img.At(1, 1).(color.RGBA); got != want {
				return fmt.Errorf("a background frame read %v back", got)
			}
			backgrounds++
			if backgrounds < 10 {
				ggwd.RequestBackgroundFrame()
				return nil
			}
			if phase == 1 {
				// The loop shows a window itself once its first frame is presented, which
				// must not undo the Hide that frame's handler asked for.
				if w.IsVisible() {
					return errors.New("phase 1: the window is visible after Hide")
				}
				phase = 2
				next()
				return nil
			}
			if phase == 3 {
				return ggwd.Termination
			}
		}
		return nil
	}), nil, nil)
	if err != nil {
		return err
	}
	if phase != 3 || backgrounds != 10 {
		return fmt.Errorf("stopped in phase %d after %d background frames", phase, backgrounds)
	}
	for phase, n := range framesWhileAway {
		// One frame may already be on its way when the window goes.
		if n > 1 {
			return fmt.Errorf("phase %d: %d window frames ran while the window was hidden or minimized", phase, n)
		}
	}
	return nil
}

package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/examples/internal/offscreen"
	"github.com/ironpark/ggui/ui/theme"
)

// Render the same widgets and interactions as the app at desktop and narrow
// widths. Run with -render-dir to review layout changes without screen capture.
type workspaceRender struct {
	directory string
}

func (r *workspaceRender) render() error {
	now := time.Unix(100, 0)
	restore := ggui.SetClock(func() time.Time { return now })
	defer restore()
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		for _, width := range []int{1040, 760, 480} {
			var m *model
			var activeTheme ggui.Source[*theme.Theme]
			p := ggui.ProbeBuilder(func() ggui.Widget {
				m = newModel()
				m.Dark = ggui.State(dark)
				activeTheme = workspaceTheme(m)
				return ggui.Provide(ggui.ReducedMotionKey, true, theme.Provide(activeTheme, build(m)))
			}, ggui.Sz(float64(width), 800))
			p.Frame()
			img := ggfx.NewImage(width, 800)
			save := func(name string) error {
				p.Frame()
				now = now.Add(time.Second)
				img.Fill(p.Read(activeTheme).Bg)
				p.Draw(img)
				file, err := os.Create(filepath.Join(r.directory, fmt.Sprintf("%s-%d-%s.png", mode, width, name)))
				if err != nil {
					return err
				}
				err = png.Encode(file, img)
				closeErr := file.Close()
				if err != nil {
					return err
				}
				return closeErr
			}
			var err error
			for index, name := range []string{"tasks", "insights", "settings"} {
				p.Set(m.Tab, index)
				if err = save(name); err != nil {
					break
				}
			}
			if err == nil {
				p.Set(m.Tab, 0)
				m.create()
				err = save("editor")
			}
			img.Deallocate()
			p.Close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}
func renderWorkspace(directory string) error {
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	r := &workspaceRender{directory: directory}
	return offscreen.Run(func() (bool, error) { return true, r.render() })
}

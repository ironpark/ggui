# Draw ggwd windows with ggfx

[Documentation](README.md) · [Multi-window example](../examples/windowing/multiwindow) · [Native hooks example](../examples/windowing/nativehooks)

Use `github.com/ironpark/ggui/wdfx` when you own the ggwd event handler and
want to draw with ggfx. The package works without importing the ggui widget
toolkit. If you use `ggui.App.Run`, ggui already installs the renderer.

## Migrating to ggui v0.24.0 and ggwd v0.7.0

ggwd now requires an explicit renderer. Calling `ggwd.Run` with nil options
or a nil `Renderer` returns `ggwd.ErrNoRenderer`. This also applies to
hidden windows used only to get frames for offscreen rendering.

| Previous use | Replacement |
| --- | --- |
| `ggwd.Run(h, nil)` | `wdfx.Run(h, nil, nil)` |
| `ggwd.Run(h, opts)` with ggfx defaults | `wdfx.Run(h, opts, nil)` |
| `ggwd.RunOptions.GraphicsLibrary`, `ColorSpace` | Set the same fields on `wdfx.Options` and pass it as the third argument |
| `ev.Screen`, `ev.Kept`, `ev.SetDamage`, `ev.SetMotion` | Call `view, ok := wdfx.Frame(ev)` and use those fields on `view` when `ok` is true |

`wdfx.Run` copies the ggwd options and keeps any renderer you already set.
To install ggfx yourself, set `opts.Renderer = wdfx.New(nil)` before
`ggwd.Run(h, opts)`. For local windows that need no drawing, ggwd also
accepts `renderer.None` from `github.com/ironpark/ggwd/renderer`.

## A window with a solid background

Call Run from the main thread. The initial frame and resize events come
from ggwd. For animation, call `ev.Window.RequestFrame()` after drawing.

```go
package main

import (
	"errors"
	"image/color"
	"log"

	"github.com/ironpark/ggui/wdfx"
	"github.com/ironpark/ggwd"
)

func main() {
	if err := wdfx.Run(ggwd.HandlerFunc(handle), nil, nil); err != nil {
		log.Fatal(err)
	}
}

func handle(event ggwd.Event) error {
	switch ev := event.(type) {
	case ggwd.StartEvent:
		_, err := ggwd.NewWindow(&ggwd.WindowOptions{
			Title: "Paint", Width: 640, Height: 480, Resizable: true,
		})
		return err
	case ggwd.FrameEvent:
		view, ok := wdfx.Frame(ev)
		if !ok {
			return errors.New("missing ggfx screen")
		}
		view.Screen.Fill(color.RGBA{R: 32, G: 48, B: 80, A: 255})
	}
	return nil
}
```

## Frame lifetime and rendering options

- Use the view and its callbacks only during the frame event. Each window
  has its own view. `ev.Width` and `ev.Height` are physical pixels.
  Multiply device-independent coordinates by `ev.Scale` to draw in pixels.
- Draw the entire image when `view.Kept` is false. When it is true, the
  image contains the last presented frame. You can redraw changed regions
  and pass their pixel rectangles to `view.SetDamage`. Omitting that call
  presents the full frame.
- Check `view.SetMotion != nil` before giving the compositor motion layers.
  It takes the whole list of `host.MotionLayer` and when to show it.
- A `ggwd.BackgroundFrameEvent` lets you draw and read offscreen images
  while windows are hidden or minimized. Request one with
  `ggwd.RequestBackgroundFrame()`. It has no window screen.
- `wdfx.New(nil)` uses ggfx defaults, including `GGFX_GRAPHICS_LIBRARY`.
  For explicit choices, pass a `wdfx.Options` with `GraphicsLibrary` and
  `ColorSpace` from `github.com/ironpark/ggfx/host`. ggwd supplies native
  handles and any GL contexts the selected driver needs.
- With the `ggwd_remote` build tag and a viewer socket, the same handler
  draws through the ggfx remote driver. The viewer supplies driver
  capabilities and presents the resulting frames. See
  [the viewer protocol](development.md#the-dev-viewer).

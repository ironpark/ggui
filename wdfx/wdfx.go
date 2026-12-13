package wdfx

import (
	"image"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggwd"
)

// Run calls [ggwd.Run] with [New](g) as the renderer unless o already
// specifies one. Both options may be nil. Run leaves o unchanged.
func Run(h ggwd.Handler, o *ggwd.RunOptions, g *Options) error {
	var opts ggwd.RunOptions
	if o != nil {
		opts = *o
	}
	if opts.Renderer == nil {
		opts.Renderer = New(g)
	}
	return ggwd.Run(h, &opts)
}

// View is the drawing target for a [ggwd.FrameEvent]. Its fields are valid
// only while handling the event.
type View struct {
	// Screen is the window's drawable image in physical pixels.
	Screen *ggfx.Image
	// Kept reports whether Screen starts with the last presented frame.
	Kept bool
	// SetDamage reports changed rectangles in pixels. By default the whole
	// screen is presented.
	SetDamage func(rects []image.Rectangle)
	// SetMotion gives the OS compositor the layers it moves over the
	// surface. It is nil when the surface's compositor runs none.
	SetMotion func(layers []host.MotionLayer, commit host.MotionCommit) bool
	// Motion is what of motion SetMotion takes.
	Motion host.MotionCaps
}

// Frame returns the view prepared for ev. It returns a zero View and false
// if ev has no drawable surface from [New].
func Frame(ev ggwd.FrameEvent) (View, bool) {
	s, ok := ev.Surface.(*surface)
	if !ok || s.screen == nil {
		return View{}, false
	}
	return View{Screen: s.screen, Kept: s.hs.Kept(), SetDamage: s.setDamage, SetMotion: s.setMotion, Motion: s.motion}, true
}

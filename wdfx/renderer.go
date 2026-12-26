// Package wdfx draws ggwd windows with ggfx. Use Run to start the window
// loop and Frame to get the screen for each ggwd.FrameEvent.
package wdfx

import (
	"fmt"
	"image"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	ggfxremote "github.com/ironpark/ggfx/remote"
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggwd/renderer"
)

// Options selects the graphics library and screen color space. The zero value
// uses ggfx defaults, including the GGFX_GRAPHICS_LIBRARY environment variable.
type Options struct {
	GraphicsLibrary host.GraphicsLibrary
	ColorSpace      host.ColorSpace
}

// New returns ggfx as a ggwd renderer. It copies o, using defaults if o is nil.
func New(o *Options) renderer.Renderer {
	g := &gfx{}
	if o != nil {
		g.opts = *o
	}
	return g
}

type gfx struct {
	opts     Options
	frame    frame
	prepared []*surface
}

func (g *gfx) Start(env renderer.Env) (renderer.Needs, error) {
	if l := env.Remote; l != nil {
		var info ggfxremote.Info
		if err := info.UnmarshalBinary(l.DriverInfo); err != nil {
			return renderer.Needs{}, err
		}
		if err := ggfxremote.Install(info, l.Transport); err != nil {
			return renderer.Needs{}, err
		}
	}
	if err := host.Init(&host.Options{
		GraphicsLibrary: g.opts.GraphicsLibrary,
		ColorSpace:      g.opts.ColorSpace,
		SingleThread:    env.SingleThread,
		MainThread:      env.MainThread,
	}); err != nil {
		return renderer.Needs{}, err
	}
	d := host.CurrentDriver()
	n := renderer.Needs{NoRedirectionBitmap: d.DirectComposition, Name: "ggfx/" + d.Library.String()}
	if d.Library == host.GraphicsLibraryOpenGL {
		n.GL = renderer.GLDesktop
		if d.OpenGLES {
			n.GL = renderer.GLES
		}
	}
	return n, nil
}

func (g *gfx) UseGLContext(c renderer.GLContext) error { host.SetGLContext(c); return nil }

func (g *gfx) NewSurface(t renderer.Target, transparent bool) (renderer.Surface, error) {
	var ht host.SurfaceTarget
	switch {
	case t.GL != nil:
		ht = host.GLWindow{Context: t.GL}
	case t.Platform == renderer.PlatformCocoa:
		ht = host.NSView(t.NSView)
	case t.Platform == renderer.PlatformWin32:
		ht = host.HWND(t.HWND)
	case t.Platform == renderer.PlatformX11:
		ht = host.X11Window{Display: t.Display, Window: t.Window}
	case t.Platform == renderer.PlatformWayland:
		ht = host.WaylandSurface{Display: t.Display, Surface: t.Surface}
	case t.Platform == renderer.PlatformRemote:
		ht = host.RemoteTarget{ID: t.RemoteID}
	case t.Platform == renderer.PlatformBrowser:
		ht = canvasTarget(t.Canvas)
	}
	if ht == nil {
		return nil, fmt.Errorf("wdfx: unsupported ggfx target for %s", t.Platform)
	}
	hs, err := host.NewSurface(ht, transparent)
	if err != nil {
		return nil, err
	}
	s := &surface{hs: hs}
	s.setDamage = hs.SetDamage
	if caps := hs.MotionCaps(); caps.Tracks {
		s.setMotion, s.motion = hs.SetMotionLayers, caps
		if caps.ResidentSprites {
			s.hasMotionSprite = hs.HasMotionSprite
		}
	}
	if hs.SupportsUnderlay() {
		s.supportsUnderlay = true
		s.setOpaque = hs.SetOpaque
		s.syncNextPresent = hs.SyncNextPresent
	}
	registerDCompSurface(t, s)
	return s, nil
}

type frame struct {
	g  *gfx
	hf host.Frame
}

func (f frame) Prepare(rs renderer.Surface, w, h int) bool {
	s := rs.(*surface)
	img, ok := f.hf.Screen(s.hs, w, h)
	s.screen = img // nil when !ok
	f.g.prepared = append(f.g.prepared, s)
	return ok
}

func (f frame) End() error {
	for _, s := range f.g.prepared {
		s.screen = nil
	}
	clear(f.g.prepared)
	f.g.prepared = f.g.prepared[:0]
	return f.hf.End()
}

type surface struct {
	hs               *host.Surface
	screen           *ggfx.Image
	setDamage        func([]image.Rectangle)
	setMotion        func([]host.MotionLayer, host.MotionCommit) bool
	hasMotionSprite  func(id, version uint64) bool
	motion           host.MotionCaps
	supportsUnderlay bool
	setOpaque        func(bool)
	syncNextPresent  func(func()) bool
	dcompMu          sync.Mutex
	dcompHWND        uintptr
	dcompHost        webview.DCompHost
}

func (s *surface) SetState(state renderer.WindowState) { s.hs.SetWindowState(host.WindowState(state)) }
func (s *surface) DrawableSize() (int, int, bool)      { return s.hs.FramebufferSize() }
func (s *surface) Release()                            { s.unregisterDComp(); s.hs.Dispose() }
func (s *surface) ReleaseSync() error                  { s.unregisterDComp(); return s.hs.DisposeSync() }

func (g *gfx) BeginFrame() (renderer.Frame, error) {
	hf, err := host.BeginFrame()
	if err != nil {
		return nil, err
	}
	// Frames never overlap. Reuse the wrapper to avoid a per-frame allocation.
	g.frame = frame{g: g, hf: hf}
	return &g.frame, nil
}

func (g *gfx) Submit(present bool) (renderer.SubmitResult, error) {
	result, err := host.Flush(present)
	return renderer.SubmitResult{Occluded: result.Occluded}, err
}

func (g *gfx) FinishForcedFrame() error { return host.FinishForcedFrame() }
func (g *gfx) Idle() error              { return host.Trim() }
func (g *gfx) Stop() error              { return host.Terminate() }

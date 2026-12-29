//go:build darwin && !ios

package main

import (
	"errors"
	"image"
	"structs"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggwd"
)

// player is an AVPlayerView as a ggui.NativeView.
type player struct {
	host  *ggui.NativeHost
	ready atomic.Bool // there is a picture to show

	// What follows is used on the main thread only.
	content objc.ID // the window's view that clip is in
	clip    objc.ID // cuts off what of view is scrolled out of its slot
	view    objc.ID
	player  objc.ID
	watcher objc.ID // hears of view having a picture
	closed  bool
}

func newPlayer() *player {
	p := &player{}
	p.host = ggui.NewNativeHost(p)
	return p
}

// make makes the views, the first time they are needed.
func (p *player) make() {
	if p.view != 0 {
		return
	}
	watcher := watcherClass()
	p.player = class("AVPlayer").Send(sel("new"))
	p.clip = class("NSView").Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{})
	p.clip.Send(sel("setWantsLayer:"), true)
	p.clip.Send(sel("layer")).Send(sel("setMasksToBounds:"), true)
	// AppKit counts from the bottom: as the window grows, stay at the top
	// until the next Place.
	p.clip.Send(sel("setAutoresizingMask:"), 8) // NSViewMinYMargin
	p.clip.Send(sel("setHidden:"), true)
	p.view = class("AVPlayerView").Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{})
	p.view.Send(sel("setPlayer:"), p.player)
	p.clip.Send(sel("addSubview:"), p.view)
	p.watcher = watcher.Send(sel("new"))
	watched.Store(p.watcher, p)
	p.view.Send(sel("addObserver:forKeyPath:options:context:"), p.watcher, str("readyForDisplay"), 0, uintptr(0))
}

// Attach implements ggui.NativeView.
func (p *player) Attach(at ggui.NativeAttachment) error {
	err := errors.New("the player is closed")
	ggwd.RunOnMainThread(func() {
		if p.closed {
			return
		}
		err = nil
		p.make()
		p.content = objc.ID(at.ContentView)
		p.content.Send(sel("addSubview:positioned:relativeTo:"), p.clip, -1, objc.ID(at.RenderView)) // NSWindowBelow
	})
	return err
}

// Place implements ggui.NativeView.
func (p *player) Place(at ggui.NativePlacement) {
	if p.closed || p.view == 0 {
		return
	}
	if at.Visible {
		height := objc.Send[nsRect](p.content, sel("bounds")).H
		p.clip.Send(sel("setFrame:"), frame(at.Clip, height))
		p.view.Send(sel("setFrame:"), frame(at.Bounds.Sub(at.Clip.Min), float64(at.Clip.Dy())))
	}
	p.clip.Send(sel("setHidden:"), !at.Visible)
}

// frame is r, measured from the top, in a view of a height, measured from the
// bottom.
func frame(r image.Rectangle, height float64) nsRect {
	return nsRect{X: float64(r.Min.X), Y: height - float64(r.Max.Y), W: float64(r.Dx()), H: float64(r.Dy())}
}

// Detach implements ggui.NativeView. The video plays on, unseen.
func (p *player) Detach() {}

// Presentable implements ggui.NativePresenter.
func (p *player) Presentable() bool { return p.ready.Load() }

// Open plays the file at path.
func (p *player) Open(path string) {
	ggwd.RunOnMainThread(func() {
		if p.closed {
			return
		}
		p.make()
		item := class("AVPlayerItem").Send(sel("playerItemWithURL:"), class("NSURL").Send(sel("fileURLWithPath:"), str(path)))
		p.player.Send(sel("replaceCurrentItemWithPlayerItem:"), item)
		p.player.Send(sel("play"))
	})
}

func (p *player) SetMuted(muted bool) {
	ggwd.RunOnMainThread(func() {
		if p.closed {
			return
		}
		p.make()
		p.player.Send(sel("setMuted:"), muted)
	})
}

// Close ends the player: ggui lets go of the view first.
func (p *player) Close() {
	p.host.Close()
	ggwd.RunOnMainThread(func() {
		if p.closed {
			return
		}
		p.closed = true
		if p.view == 0 {
			return
		}
		p.player.Send(sel("pause"))
		p.view.Send(sel("removeObserver:forKeyPath:"), p.watcher, str("readyForDisplay"))
		watched.Delete(p.watcher)
		p.clip.Send(sel("removeFromSuperview"))
		for _, o := range []objc.ID{p.view, p.clip, p.player, p.watcher} {
			o.Send(sel("release"))
		}
	})
}

// watched is the player of each watcher.
var watched sync.Map

// watcherClass loads AVKit and returns a class whose objects tell their
// player when its view has a picture, and when it has none any more.
var watcherClass = sync.OnceValue(func() objc.ID {
	for _, f := range []string{"AVFoundation", "AVKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+f+".framework/"+f, purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
			panic(err)
		}
	}
	c, err := objc.RegisterClass("GguiExamplePlayerWatcher", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("observeValueForKeyPath:ofObject:change:context:"),
		Fn: func(self objc.ID, _ objc.SEL, _, view, _ objc.ID, _ uintptr) {
			if v, ok := watched.Load(self); ok {
				p := v.(*player)
				p.ready.Store(objc.Send[bool](view, sel("isReadyForDisplay")))
				p.host.Invalidate()
			}
		},
	}})
	if err != nil {
		panic(err)
	}
	return objc.ID(c)
})

type nsRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}

func sel(name string) objc.SEL  { return objc.RegisterName(name) }
func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
func str(s string) objc.ID      { return class("NSString").Send(sel("stringWithUTF8String:"), s) }

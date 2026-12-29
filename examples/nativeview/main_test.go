package main

import (
	"testing"
	"time"

	"github.com/ironpark/ggui"
)

// The window is built, and closed, where there is no AppKit to show the view.
func TestNativeView(t *testing.T) {
	p := ggui.NewWindowProbe(func() ggui.Widget {
		return ggui.Component(func(b ggui.Build) ggui.Widget { return build(b, nil, "") })
	}, ggui.Sz(400, 320))
	defer p.Close()
	p.SetSupportsUnderlay(true)
	p.Run(16*time.Millisecond, 4)
	if newPlayer() == nil {
		return
	}
	mute, ok := p.Find("Mute")
	if !ok {
		t.Fatal("no switch over the video")
	}
	p.Click(mute.Center())
	p.Step(16 * time.Millisecond)
	if len(p.WebViewPassThrough()) != 0 {
		t.Error("the pointer goes to a view that is not there")
	}
}

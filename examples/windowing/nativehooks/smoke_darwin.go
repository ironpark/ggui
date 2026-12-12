// Copyright 2026 The ggfx Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"
	"structs"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

type nsRange struct {
	_                structs.HostLayout
	location, length uintptr
}

var dragPasteboards = map[objc.ID]objc.ID{}
var dragClass = sync.OnceValue(func() objc.Class {
	c, err := objc.RegisterClass("GGWDSmokeDraggingInfo", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: objc.RegisterName("draggingPasteboard"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return dragPasteboards[self] }},
		{Cmd: objc.RegisterName("draggingLocation"), Fn: func(objc.ID, objc.SEL) cocoa.Point { return cocoa.Point{X: 30, Y: 160} }},
	})
	if err != nil {
		panic(err)
	}
	return c
})

func injectNative(w *ggwd.Window) (err error) {
	handle, container := native.Handle(w), native.AccessibilityView(w)
	if handle == 0 || container == 0 {
		return fmt.Errorf("missing native window or accessibility container")
	}
	marker := handle
	native.SetAccessibilityHandlers(w, func() uintptr { return marker }, func(x, y float64) uintptr { return marker })
	defer native.SetAccessibilityHandlers(w, nil, nil)
	ggwd.RunOnMainThread(func() {
		win := objc.ID(handle)
		view := win.Send(objc.RegisterName("contentView"))
		ax := objc.ID(container)
		if ax.Send(objc.RegisterName("window")) != win {
			err = fmt.Errorf("accessibility view belongs to a different window")
			return
		}
		if uintptr(ax.Send(objc.RegisterName("accessibilityChildren"))) != marker {
			err = fmt.Errorf("accessibility callback crossed windows")
			return
		}
		if ax.Send(objc.RegisterName("hitTest:"), cocoa.Point{X: 1, Y: 1}) != 0 {
			err = fmt.Errorf("accessibility view intercepted the mouse")
			return
		}
		noRange := nsRange{location: math.MaxInt}
		view.Send(objc.RegisterName("setMarkedText:selectedRange:replacementRange:"), cocoa.String("한😀"), nsRange{location: 1, length: 2}, noRange)
		marked := objc.Send[nsRange](view, objc.RegisterName("markedRange"))
		if marked.length != 3 {
			err = fmt.Errorf("markedRange length = %d, want 3", marked.length)
			return
		}
		rect := objc.Send[cocoa.Rect](view, objc.RegisterName("firstRectForCharacterRange:actualRange:"), noRange, uintptr(0))
		if rect.Size.W != 2 || rect.Size.H != 20 {
			err = fmt.Errorf("candidate rectangle: %+v", rect)
			return
		}
		view.Send(objc.RegisterName("insertText:replacementRange:"), cocoa.String("한"), noRange)
		view.Send(objc.RegisterName("setMarkedText:selectedRange:replacementRange:"), cocoa.String("ㄱ"), nsRange{location: 1}, noRange)
		view.Send(objc.RegisterName("unmarkText"))
	})
	if err != nil {
		return err
	}
	w.SetTextInputContext("a", "z")
	ggwd.RunOnMainThread(func() {
		view := objc.ID(handle).Send(objc.RegisterName("contentView"))
		text := cocoa.String("é")
		view.Send(objc.RegisterName("insertText:replacementRange:"), text, nsRange{location: 0, length: 1})

		pb := objc.ID(objc.GetClass("NSPasteboard")).Send(objc.RegisterName("pasteboardWithUniqueName"))
		path := cocoa.String("/tmp")
		url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:"), path)

		array := objc.ID(objc.GetClass("NSArray")).Send(objc.RegisterName("arrayWithObject:"), url)
		pb.Send(objc.RegisterName("writeObjects:"), array)
		sender := objc.ID(dragClass()).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
		dragPasteboards[sender] = pb
		for _, sel := range []string{"draggingEntered:", "draggingUpdated:", "draggingExited:", "draggingEntered:", "performDragOperation:", "draggingEnded:"} {
			view.Send(objc.RegisterName(sel), sender)
		}
		delete(dragPasteboards, sender)
		sender.Send(objc.RegisterName("release"))
		pb.Send(objc.RegisterName("releaseGlobally"))
	})
	return err
}

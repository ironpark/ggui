//go:build darwin && !ios

package filedrag

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggui/internal/platform/platerr"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

const nsDragOperationCopy uint = 1

var (
	selPressedMouseButtons      = objc.RegisterName("pressedMouseButtons")
	selContentView              = objc.RegisterName("contentView")
	selBackingScaleFactor       = objc.RegisterName("backingScaleFactor")
	selLocationInWindow         = objc.RegisterName("locationInWindow")
	selConvertPointFromView     = objc.RegisterName("convertPoint:fromView:")
	selFileURLWithPath          = objc.RegisterName("fileURLWithPath:")
	selInitWithPasteboardWriter = objc.RegisterName("initWithPasteboardWriter:")
	selSetDraggingFrameContents = objc.RegisterName("setDraggingFrame:contents:")
	selIconForFile              = objc.RegisterName("iconForFile:")
	selSize                     = objc.RegisterName("size")
	selSetSize                  = objc.RegisterName("setSize:")
	selDataWithBytesLength      = objc.RegisterName("dataWithBytes:length:")
	selInitWithData             = objc.RegisterName("initWithData:")
	selBeginDraggingSession     = objc.RegisterName("beginDraggingSessionWithItems:event:source:")

	selSourceOperationMask = objc.RegisterName("draggingSession:sourceOperationMaskForDraggingContext:")
	selEndedAtPoint        = objc.RegisterName("draggingSession:endedAtPoint:operation:")

	dragSourceOnce  sync.Once
	dragSourceClass objc.Class
	dragSourceErr   error

	dragSourcesMu sync.Mutex
	dragSources   = map[objc.ID]func(dropped bool){}
)

func initDragSourceClass() (objc.Class, error) {
	dragSourceOnce.Do(func() {
		var protocols []*objc.Protocol
		if p := objc.GetProtocol("NSDraggingSource"); p != nil {
			protocols = []*objc.Protocol{p}
		}
		cls, err := objc.RegisterClass(
			"GguiDraggingSource",
			objc.GetClass("NSObject"),
			protocols,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selSourceOperationMask,
					Fn: func(self objc.ID, _ objc.SEL, session objc.ID, context int) uint {
						return nsDragOperationCopy
					},
				},
				{
					Cmd: selEndedAtPoint,
					Fn: func(self objc.ID, _ objc.SEL, session objc.ID, screenPoint cocoa.Point, operation uint) {
						dragSourcesMu.Lock()
						onEnd, ok := dragSources[self]
						delete(dragSources, self)
						dragSourcesMu.Unlock()
						if ok {
							self.Send(cocoa.SelAutorelease)
						}
						if onEnd != nil {
							onEnd(operation != 0)
						}
					},
				},
			},
		)
		if err != nil {
			dragSourceErr = err
			return
		}
		dragSourceClass = cls
	})
	return dragSourceClass, dragSourceErr
}

func startPlatform(nw *ggwd.Window, paths []string, icon image.Image, onEnd func(dropped bool)) error {
	if nw == nil {
		return platerr.ErrNotRunning
	}
	cls, err := initDragSourceClass()
	if err != nil {
		return err
	}

	var pngBytes []byte
	var iconSize image.Point
	if icon != nil {
		b := icon.Bounds()
		if b.Dx() > 0 && b.Dy() > 0 {
			var buf bytes.Buffer
			if encErr := png.Encode(&buf, icon); encErr == nil {
				pngBytes = buf.Bytes()
				iconSize = b.Size()
			}
		}
	}

	var startErr error
	ran := false
	ggwd.RunOnMainThread(func() {
		ran = true
		cocoa.WithAutoreleasePool(func() {
			startErr = beginCocoaFileDrag(cls, nw, paths, pngBytes, iconSize, onEnd)
		})
	})
	if !ran {
		return platerr.ErrNotRunning
	}
	return startErr
}

func beginCocoaFileDrag(
	cls objc.Class,
	nw *ggwd.Window,
	paths []string,
	pngBytes []byte,
	iconSize image.Point,
	onEnd func(dropped bool),
) error {
	classNSEvent := objc.ID(objc.GetClass("NSEvent"))
	if objc.Send[uint](classNSEvent, selPressedMouseButtons)&1 == 0 {
		return ErrNoDragGesture
	}

	ev := objc.ID(native.MouseDownEvent(nw))
	if ev == 0 {
		return ErrNoDragGesture
	}
	// Retain ev across beginDraggingSession and CancelMousePress so ggwd
	// clearing its cached mouse-down event cannot free ev prematurely.
	ev.Send(cocoa.SelRetain)
	defer ev.Send(cocoa.SelRelease)

	nsWin := objc.ID(native.Handle(nw))
	if nsWin == 0 {
		return platerr.ErrNotRunning
	}
	view := nsWin.Send(selContentView)
	if view == 0 {
		return platerr.ErrNotRunning
	}

	scale := objc.Send[float64](nsWin, selBackingScaleFactor)
	if scale <= 0 {
		scale = 1
	}

	winPt := objc.Send[cocoa.Point](ev, selLocationInWindow)
	viewPt := objc.Send[cocoa.Point](view, selConvertPointFromView, winPt, objc.ID(0))

	var customImg objc.ID
	var customSz cocoa.Size
	if len(pngBytes) > 0 {
		classNSData := objc.ID(objc.GetClass("NSData"))
		classNSImage := objc.ID(objc.GetClass("NSImage"))
		data := classNSData.Send(selDataWithBytesLength, unsafe.Pointer(&pngBytes[0]), uint(len(pngBytes)))
		runtime.KeepAlive(pngBytes)
		if data != 0 {
			customImg = classNSImage.Send(cocoa.SelAlloc).Send(selInitWithData, data)
			if customImg != 0 {
				customSz = cocoa.Size{
					W: float64(iconSize.X) / scale,
					H: float64(iconSize.Y) / scale,
				}
				if customSz.W <= 0 || customSz.H <= 0 {
					customSz = cocoa.Size{W: 32, H: 32}
				}
				customImg.Send(selSetSize, customSz)
				defer customImg.Send(cocoa.SelRelease)
			}
		}
	}

	classNSURL := objc.ID(objc.GetClass("NSURL"))
	classNSDraggingItem := objc.ID(objc.GetClass("NSDraggingItem"))
	ws := objc.ID(objc.GetClass("NSWorkspace")).Send(cocoa.SelSharedWorkspace)

	items := make([]objc.ID, 0, len(paths))
	defer func() {
		for _, item := range items {
			item.Send(cocoa.SelRelease)
		}
	}()

	for i, path := range paths {
		nsPath := cocoa.String(path)
		url := classNSURL.Send(selFileURLWithPath, nsPath)
		if url == 0 {
			return errors.New("filedrag: failed to create NSURL for path")
		}
		item := classNSDraggingItem.Send(cocoa.SelAlloc).Send(selInitWithPasteboardWriter, url)
		if item == 0 {
			return errors.New("filedrag: failed to create NSDraggingItem")
		}
		preview := customImg
		sz := customSz
		if preview == 0 && ws != 0 {
			preview = ws.Send(selIconForFile, nsPath)
			if preview != 0 {
				sz = objc.Send[cocoa.Size](preview, selSize)
			}
		}
		if sz.W <= 0 || sz.H <= 0 {
			sz = cocoa.Size{W: 32, H: 32}
		}
		fan := float64(i) * 4
		frame := cocoa.Rect{
			Origin: cocoa.Point{
				X: viewPt.X - sz.W/2 + fan,
				Y: viewPt.Y - sz.H/2 - fan,
			},
			Size: sz,
		}
		item.Send(selSetDraggingFrameContents, frame, preview)
		items = append(items, item)
	}

	src := objc.ID(cls).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	if src == 0 {
		return errors.New("filedrag: failed to allocate GguiDraggingSource")
	}
	dragSourcesMu.Lock()
	dragSources[src] = onEnd
	dragSourcesMu.Unlock()

	session := view.Send(selBeginDraggingSession, cocoa.Array(items), ev, src)
	if session == 0 {
		dragSourcesMu.Lock()
		_, stillRegistered := dragSources[src]
		delete(dragSources, src)
		dragSourcesMu.Unlock()
		if stillRegistered {
			src.Send(cocoa.SelRelease)
		}
		return errors.New("filedrag: AppKit refused to begin dragging session")
	}

	native.CancelMousePress(nw)
	return nil
}

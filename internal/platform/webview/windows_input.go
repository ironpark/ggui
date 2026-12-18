package webview

import (
	"image"
	"math"

	"github.com/ironpark/ggwd"
)

// WebView2 COREWEBVIEW2_MOUSE_EVENT_KIND values (WebView2.h).
const (
	WV2MouseEventMove              uint32 = 512
	WV2MouseEventLeftDown          uint32 = 513
	WV2MouseEventLeftUp            uint32 = 514
	WV2MouseEventLeftDoubleClick   uint32 = 515
	WV2MouseEventRightDown         uint32 = 516
	WV2MouseEventRightUp           uint32 = 517
	WV2MouseEventRightDoubleClick  uint32 = 518
	WV2MouseEventMiddleDown        uint32 = 519
	WV2MouseEventMiddleUp          uint32 = 520
	WV2MouseEventMiddleDoubleClick uint32 = 521
	WV2MouseEventWheel             uint32 = 522
	WV2MouseEventHorizontalWheel   uint32 = 526
	WV2MouseEventLeave             uint32 = 675
)

// WebView2 COREWEBVIEW2_MOUSE_EVENT_VIRTUAL_KEYS flags (MK_* from winuser.h).
const (
	wv2MKLeftButton   uint32 = 0x0001
	wv2MKRightButton  uint32 = 0x0002
	wv2MKShift        uint32 = 0x0004
	wv2MKControl      uint32 = 0x0008
	wv2MKMiddleButton uint32 = 0x0010
)

// Standard Win32 system cursor resource IDs (IDC_* from winuser.h) returned by
// ICoreWebView2CompositionController::get_SystemCursorId.
const (
	idcArrow    uint32 = 32512
	idcIBeam    uint32 = 32513
	idcCross    uint32 = 32515
	idcSizeNWSE uint32 = 32642
	idcSizeNESW uint32 = 32643
	idcSizeWE   uint32 = 32644
	idcSizeNS   uint32 = 32645
	idcSizeAll  uint32 = 32646
	idcNo       uint32 = 32648
	idcHand     uint32 = 32649
)

// wv2MouseEvent is a translated WebView2 SendMouseInput call.
type wv2MouseEvent struct {
	Kind        uint32
	VirtualKeys uint32
	MouseData   uint32
	Point       image.Point
	Focus       bool
}

func scalePointToPhys(x, y, scale float64) image.Point {
	if scale <= 0 {
		scale = 1
	}
	return image.Pt(int(math.Round(x*scale)), int(math.Round(y*scale)))
}

func scaleRectToPhys(r image.Rectangle, scale float64) image.Rectangle {
	if scale <= 0 {
		scale = 1
	}
	return image.Rect(
		int(math.Round(float64(r.Min.X)*scale)),
		int(math.Round(float64(r.Min.Y)*scale)),
		int(math.Round(float64(r.Max.X)*scale)),
		int(math.Round(float64(r.Max.Y)*scale)),
	)
}

func wv2MouseVirtualKeys(buttons uint8, mods ggwd.Mods) uint32 {
	var vk uint32
	if buttons&PointerButtonLeft.Mask() != 0 {
		vk |= wv2MKLeftButton
	}
	if buttons&PointerButtonRight.Mask() != 0 {
		vk |= wv2MKRightButton
	}
	if buttons&PointerButtonMiddle.Mask() != 0 {
		vk |= wv2MKMiddleButton
	}
	if mods.Shift {
		vk |= wv2MKShift
	}
	if mods.Ctrl {
		vk |= wv2MKControl
	}
	return vk
}

// mapPointerInputToWV2 converts a ggui PointerInput (in logical view-local
// pixels) into a WebView2 SendMouseInput event (in physical view-local pixels).
func mapPointerInputToWV2(ev PointerInput, scale float64) (wv2MouseEvent, bool) {
	pt := scalePointToPhys(ev.X, ev.Y, scale)
	vk := wv2MouseVirtualKeys(ev.Buttons, ev.Mods)
	switch ev.Kind {
	case PointerEnter, PointerMove:
		return wv2MouseEvent{
			Kind:        WV2MouseEventMove,
			VirtualKeys: vk,
			Point:       pt,
		}, true
	case PointerLeave:
		return wv2MouseEvent{
			Kind:        WV2MouseEventLeave,
			VirtualKeys: vk,
			Point:       pt,
		}, true
	case PointerDown:
		dbl := ev.ClickCount >= 2 && ev.ClickCount%2 == 0
		var kind uint32
		switch ev.Button {
		case PointerButtonLeft:
			if dbl {
				kind = WV2MouseEventLeftDoubleClick
			} else {
				kind = WV2MouseEventLeftDown
			}
		case PointerButtonRight:
			if dbl {
				kind = WV2MouseEventRightDoubleClick
			} else {
				kind = WV2MouseEventRightDown
			}
		case PointerButtonMiddle:
			if dbl {
				kind = WV2MouseEventMiddleDoubleClick
			} else {
				kind = WV2MouseEventMiddleDown
			}
		default:
			return wv2MouseEvent{}, false
		}
		return wv2MouseEvent{
			Kind:        kind,
			VirtualKeys: vk,
			Point:       pt,
			Focus:       true,
		}, true
	case PointerUp:
		var kind uint32
		switch ev.Button {
		case PointerButtonLeft:
			kind = WV2MouseEventLeftUp
		case PointerButtonRight:
			kind = WV2MouseEventRightUp
		case PointerButtonMiddle:
			kind = WV2MouseEventMiddleUp
		default:
			return wv2MouseEvent{}, false
		}
		return wv2MouseEvent{
			Kind:        kind,
			VirtualKeys: vk,
			Point:       pt,
		}, true
	default:
		return wv2MouseEvent{}, false
	}
}

// mapWheelInputToWV2 converts a ggui WheelInput into up to two WebView2
// SendMouseInput wheel events (vertical and/or horizontal).
//
// Per ICoreWebView2CompositionController::SendMouseInput, mouseData carries
// the raw signed 32-bit wheel delta (WHEEL_DELTA = 120 per notch) directly in
// uint32(int32(delta)), WITHOUT bit-shifting into the high word.
// On Windows, 1 wheel notch (120) corresponds to 100 logical pixels in ggwd;
// positive DeltaY scrolls down (negative WM_MOUSEWHEEL delta), while positive
// DeltaX scrolls right (positive WM_MOUSEHWHEEL delta).
func mapWheelInputToWV2(ev WheelInput, scale float64) []wv2MouseEvent {
	pt := scalePointToPhys(ev.X, ev.Y, scale)
	vk := wv2MouseVirtualKeys(ev.Buttons, ev.Mods)
	var out []wv2MouseEvent
	if ev.DeltaY != 0 {
		// Positive DeltaY moves viewport down -> negative WM_MOUSEWHEEL delta.
		d := -wheelPixelsToDelta(ev.DeltaY)
		out = append(out, wv2MouseEvent{
			Kind:        WV2MouseEventWheel,
			VirtualKeys: vk,
			MouseData:   uint32(d),
			Point:       pt,
		})
	}
	if ev.DeltaX != 0 {
		// Positive DeltaX moves viewport right -> positive WM_MOUSEHWHEEL delta.
		d := wheelPixelsToDelta(ev.DeltaX)
		out = append(out, wv2MouseEvent{
			Kind:        WV2MouseEventHorizontalWheel,
			VirtualKeys: vk,
			MouseData:   uint32(d),
			Point:       pt,
		})
	}
	return out
}

func wheelPixelsToDelta(px float64) int32 {
	const (
		winWheelDelta = 120.0
		winNotchPx    = 100.0
	)
	d := int32(math.Round(px * winWheelDelta / winNotchPx))
	if d == 0 {
		if px > 0 {
			return 1
		}
		return -1
	}
	return d
}

// mapWin32CursorIDToShape translates a Win32 IDC_* system cursor resource ID
// from ICoreWebView2CompositionController::get_SystemCursorId to ggwd.CursorShape.
func mapWin32CursorIDToShape(cursorID uint32) ggwd.CursorShape {
	switch cursorID {
	case idcIBeam:
		return ggwd.CursorShapeText
	case idcCross:
		return ggwd.CursorShapeCrosshair
	case idcHand:
		return ggwd.CursorShapePointer
	case idcSizeWE:
		return ggwd.CursorShapeEWResize
	case idcSizeNS:
		return ggwd.CursorShapeNSResize
	case idcSizeNESW:
		return ggwd.CursorShapeNESWResize
	case idcSizeNWSE:
		return ggwd.CursorShapeNWSEResize
	case idcSizeAll:
		return ggwd.CursorShapeMove
	case idcNo:
		return ggwd.CursorShapeNotAllowed
	case idcArrow:
		return ggwd.CursorShapeDefault
	default:
		return ggwd.CursorShapeDefault
	}
}

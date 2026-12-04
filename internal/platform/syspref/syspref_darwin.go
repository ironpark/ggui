//go:build darwin && !ios

package syspref

import (
	"image/color"
	"math"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

var (
	selRespondsToSelector   = objc.RegisterName("respondsToSelector:")
	selReduceMotion         = objc.RegisterName("accessibilityDisplayShouldReduceMotion")
	selIncreaseContrast     = objc.RegisterName("accessibilityDisplayShouldIncreaseContrast")
	selControlAccentColor   = objc.RegisterName("controlAccentColor")
	selSRGBColorSpace       = objc.RegisterName("sRGBColorSpace")
	selColorUsingColorSpace = objc.RegisterName("colorUsingColorSpace:")
	selRedComponent         = objc.RegisterName("redComponent")
	selGreenComponent       = objc.RegisterName("greenComponent")
	selBlueComponent        = objc.RegisterName("blueComponent")
	selAlphaComponent       = objc.RegisterName("alphaComponent")
)

func hasSyncRead() bool { return true }

func readSnapshot() Snapshot {
	var snap Snapshot
	cocoa.WithAutoreleasePool(func() {
		if wsCls := objc.GetClass("NSWorkspace"); wsCls != 0 {
			if ws := objc.ID(wsCls).Send(cocoa.SelSharedWorkspace); ws != 0 {
				if objc.Send[bool](ws, selRespondsToSelector, selReduceMotion) {
					snap.ReducedMotion = objc.Send[bool](ws, selReduceMotion)
				}
				if objc.Send[bool](ws, selRespondsToSelector, selIncreaseContrast) {
					snap.HighContrast = objc.Send[bool](ws, selIncreaseContrast)
				}
			}
		}
		snap.AccentColor = readAccentColor()
	})
	return snap
}

func readAccentColor() color.NRGBA {
	colorCls := objc.ID(objc.GetClass("NSColor"))
	spaceCls := objc.ID(objc.GetClass("NSColorSpace"))
	if colorCls == 0 || spaceCls == 0 {
		return color.NRGBA{}
	}
	if !objc.Send[bool](colorCls, selRespondsToSelector, selControlAccentColor) {
		return color.NRGBA{}
	}
	accent := colorCls.Send(selControlAccentColor)
	if accent == 0 {
		return color.NRGBA{}
	}
	srgbSpace := spaceCls.Send(selSRGBColorSpace)
	if srgbSpace == 0 {
		return color.NRGBA{}
	}
	// Convert catalog NSColor into sRGB before reading components; reading
	// redComponent/etc. directly on a catalog color raises an ObjC exception.
	srgb := accent.Send(selColorUsingColorSpace, srgbSpace)
	if srgb == 0 {
		return color.NRGBA{}
	}
	r := objc.Send[float64](srgb, selRedComponent)
	g := objc.Send[float64](srgb, selGreenComponent)
	b := objc.Send[float64](srgb, selBlueComponent)
	a := objc.Send[float64](srgb, selAlphaComponent)
	return nrgbaFromCGFloats(r, g, b, a)
}

func nrgbaFromCGFloats(r, g, b, a float64) color.NRGBA {
	for _, v := range [4]float64{r, g, b, a} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return color.NRGBA{}
		}
	}
	return color.NRGBA{
		R: clampByte(r),
		G: clampByte(g),
		B: clampByte(b),
		A: clampByte(a),
	}
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(math.Round(v * 255))
}

func watch(onChange func(Snapshot)) func() {
	emit := func(objc.ID) {
		onChange(readSnapshot())
	}
	cancelA11y := cocoa.ObserveNotification(
		cocoa.CenterWorkspace,
		"NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification",
		0,
		emit,
	)
	cancelColor := cocoa.ObserveNotification(
		cocoa.CenterDefault,
		"NSSystemColorsDidChangeNotification",
		0,
		emit,
	)
	var once sync.Once
	return func() {
		once.Do(func() {
			cancelA11y()
			cancelColor()
		})
	}
}

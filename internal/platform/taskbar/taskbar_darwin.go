//go:build darwin && !ios

package taskbar

import (
	"image"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd"
)

const (
	dockTilePixels                = 128
	nsCompositingSourceOver uint  = 2
	indeterminateFrameInterval    = 120 * time.Millisecond
)

var (
	selDockTile                         = objc.RegisterName("dockTile")
	selSetBadgeLabel                    = objc.RegisterName("setBadgeLabel:")
	selSetContentView                   = objc.RegisterName("setContentView:")
	selDisplay                          = objc.RegisterName("display")
	selApplicationIconImage             = objc.RegisterName("applicationIconImage")
	selInitWithBitmapDataPlanes         = objc.RegisterName("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:")
	selBitmapData                       = objc.RegisterName("bitmapData")
	selGraphicsContextWithBitmapRep     = objc.RegisterName("graphicsContextWithBitmapImageRep:")
	selSaveGraphicsState                = objc.RegisterName("saveGraphicsState")
	selRestoreGraphicsState             = objc.RegisterName("restoreGraphicsState")
	selSetCurrentContext                = objc.RegisterName("setCurrentContext:")
	selDrawInRectFromRectOpFraction     = objc.RegisterName("drawInRect:fromRect:operation:fraction:")
	selInitWithSize                     = objc.RegisterName("initWithSize:")
	selAddRepresentation                = objc.RegisterName("addRepresentation:")
	selInitWithFrame                    = objc.RegisterName("initWithFrame:")
	selSetImage                         = objc.RegisterName("setImage:")

	classNSBitmapImageRep  objc.ID
	classNSGraphicsContext objc.ID
	classNSImage           objc.ID
	classNSImageView       objc.ID
	darwinClassesOnce      sync.Once
)

func initDarwinClasses() {
	darwinClassesOnce.Do(func() {
		classNSBitmapImageRep = objc.ID(objc.GetClass("NSBitmapImageRep"))
		classNSGraphicsContext = objc.ID(objc.GetClass("NSGraphicsContext"))
		classNSImage = objc.ID(objc.GetClass("NSImage"))
		classNSImageView = objc.ID(objc.GetClass("NSImageView"))
	})
}

var (
	darwinMu       sync.Mutex
	darwinBaseIcon *image.RGBA
	darwinState    ProgressState
	darwinValue    float64
	darwinAnimStop chan struct{}
	darwinAnimGen  uint64
)

func setAppID(string) {}

func setBadge(label string) {
	ggwd.RunOnMainThread(func() {
		cocoa.WithAutoreleasePool(func() {
			tile := cocoa.App().Send(selDockTile)
			if tile == 0 {
				return
			}
			var nsStr objc.ID
			if label != "" {
				nsStr = cocoa.String(label)
			}
			tile.Send(selSetBadgeLabel, nsStr)
			tile.Send(selDisplay)
		})
	})
}

func setSharedProgress(state ProgressState, value float64) {
	darwinMu.Lock()
	if darwinAnimStop != nil {
		close(darwinAnimStop)
		darwinAnimStop = nil
	}
	darwinState = state
	darwinValue = value
	darwinAnimGen++
	gen := darwinAnimGen
	var stopCh chan struct{}
	if state == ProgressIndeterminate {
		stopCh = make(chan struct{})
		darwinAnimStop = stopCh
	}
	darwinMu.Unlock()

	applyDarwinDockProgress(gen, state, value, 0)

	if stopCh != nil {
		go runDarwinIndeterminateAnim(stopCh, gen)
	}
}

func runDarwinIndeterminateAnim(stop <-chan struct{}, gen uint64) {
	ticker := time.NewTicker(indeterminateFrameInterval)
	defer ticker.Stop()
	var step int
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			darwinMu.Lock()
			active := darwinAnimGen == gen && darwinState == ProgressIndeterminate
			darwinMu.Unlock()
			if !active {
				return
			}
			step = (step + 1) % 8
			applyDarwinDockProgress(gen, ProgressIndeterminate, 0, float64(step)/8.0)
		}
	}
}

func isDarwinGenCurrent(gen uint64) bool {
	darwinMu.Lock()
	ok := darwinAnimGen == gen
	darwinMu.Unlock()
	return ok
}

func applyDarwinDockProgress(gen uint64, state ProgressState, value float64, phase float64) {
	ggwd.RunOnMainThread(func() {
		if !isDarwinGenCurrent(gen) {
			return
		}
		cocoa.WithAutoreleasePool(func() {
			initDarwinClasses()
			app := cocoa.App()
			if app == 0 {
				return
			}
			tile := app.Send(selDockTile)
			if tile == 0 {
				return
			}
			if !isDarwinGenCurrent(gen) {
				return
			}
			if state == ProgressNone {
				tile.Send(selSetContentView, objc.ID(0))
				tile.Send(selDisplay)
				return
			}

			base := loadDarwinBaseIconOnMain(app)
			composed := RenderDockProgress(base, state, value, phase)
			nsImg := rgbaToNSImage(composed)
			if nsImg == 0 {
				return
			}
			defer nsImg.Send(cocoa.SelRelease)

			frame := cocoa.Rect{Size: cocoa.Size{W: dockTilePixels, H: dockTilePixels}}
			imgView := classNSImageView.Send(cocoa.SelAlloc).Send(selInitWithFrame, frame)
			if imgView == 0 {
				return
			}
			defer imgView.Send(cocoa.SelRelease)

			if !isDarwinGenCurrent(gen) {
				return
			}
			imgView.Send(selSetImage, nsImg)
			tile.Send(selSetContentView, imgView)
			tile.Send(selDisplay)
		})
	})
}

func loadDarwinBaseIconOnMain(app objc.ID) *image.RGBA {
	darwinMu.Lock()
	cached := darwinBaseIcon
	darwinMu.Unlock()
	if cached != nil {
		return cached
	}

	base := image.NewRGBA(image.Rect(0, 0, dockTilePixels, dockTilePixels))
	icon := app.Send(selApplicationIconImage)
	if icon != 0 {
		rep := allocBitmapRepRGBA(dockTilePixels, dockTilePixels)
		if rep != 0 {
			ctx := classNSGraphicsContext.Send(selGraphicsContextWithBitmapRep, rep)
			if ctx != 0 {
				classNSGraphicsContext.Send(selSaveGraphicsState)
				classNSGraphicsContext.Send(selSetCurrentContext, ctx)
				dstRect := cocoa.Rect{Size: cocoa.Size{W: dockTilePixels, H: dockTilePixels}}
				icon.Send(selDrawInRectFromRectOpFraction, dstRect, cocoa.Rect{}, nsCompositingSourceOver, float64(1.0))
				classNSGraphicsContext.Send(selRestoreGraphicsState)

				if ptr := objc.Send[*byte](rep, selBitmapData); ptr != nil {
					src := unsafe.Slice(ptr, dockTilePixels*dockTilePixels*4)
					copy(base.Pix, src)
				}
			}
			rep.Send(cocoa.SelRelease)
		}
	}

	darwinMu.Lock()
	if darwinBaseIcon == nil {
		darwinBaseIcon = base
	}
	res := darwinBaseIcon
	darwinMu.Unlock()
	return res
}

func allocBitmapRepRGBA(w, h int) objc.ID {
	initDarwinClasses()
	return classNSBitmapImageRep.Send(cocoa.SelAlloc).Send(
		selInitWithBitmapDataPlanes,
		uintptr(0),
		w,
		h,
		8,
		4,
		true,
		false,
		cocoa.String("NSCalibratedRGBColorSpace"),
		w*4,
		32,
	)
}

// rgbaToNSImage wraps img in a retained NSBitmapImageRep + NSImage (caller owns
// the returned NSImage and must release it).
func rgbaToNSImage(img *image.RGBA) objc.ID {
	if img == nil {
		return 0
	}
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	rep := allocBitmapRepRGBA(w, h)
	if rep == 0 {
		return 0
	}
	ptr := objc.Send[*byte](rep, selBitmapData)
	if ptr == nil {
		rep.Send(cocoa.SelRelease)
		return 0
	}
	dst := unsafe.Slice(ptr, w*h*4)
	copy(dst, img.Pix)

	nsImg := classNSImage.Send(cocoa.SelAlloc).Send(selInitWithSize, cocoa.Size{W: float64(w), H: float64(h)})
	if nsImg == 0 {
		rep.Send(cocoa.SelRelease)
		return 0
	}
	nsImg.Send(selAddRepresentation, rep)
	rep.Send(cocoa.SelRelease)
	return nsImg
}

func setWindowProgress(uintptr, ProgressState, float64) {}
func windowOpened(uintptr, ProgressState, float64)      {}
func windowClosed(uintptr)                              {}

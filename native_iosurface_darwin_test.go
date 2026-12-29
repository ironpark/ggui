package ggui

import (
	"image"
	"image/color"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
)

// ioSurfaces makes IOSurfaces as a camera's or decoder's pixel buffers hold.
type ioSurfaces struct {
	create, lock, unlock, base, stride       func(...uintptr) uintptr
	release, dict, set, number               func(...uintptr) uintptr
	keys, values                             uintptr
	width, height, bytesPerElement, pixelFmt uintptr
}

func loadIOSurfaces(t *testing.T) *ioSurfaces {
	t.Helper()
	open := func(name string) uintptr {
		lib, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			t.Fatal(err)
		}
		return lib
	}
	sym := func(lib uintptr, name string) uintptr {
		p, err := purego.Dlsym(lib, name)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	fn := func(lib uintptr, name string) func(...uintptr) uintptr {
		p := sym(lib, name)
		return func(a ...uintptr) uintptr { r, _, _ := purego.SyscallN(p, a...); return r }
	}
	value := func(lib uintptr, name string) uintptr {
		p := sym(lib, name)
		return **(**uintptr)(unsafe.Pointer(&p))
	}
	io, cf := open("IOSurface"), open("CoreFoundation")
	return &ioSurfaces{
		create: fn(io, "IOSurfaceCreate"), lock: fn(io, "IOSurfaceLock"), unlock: fn(io, "IOSurfaceUnlock"),
		base: fn(io, "IOSurfaceGetBaseAddress"), stride: fn(io, "IOSurfaceGetBytesPerRow"),
		release: fn(cf, "CFRelease"), dict: fn(cf, "CFDictionaryCreateMutable"),
		set: fn(cf, "CFDictionarySetValue"), number: fn(cf, "CFNumberCreate"),
		keys: sym(cf, "kCFTypeDictionaryKeyCallBacks"), values: sym(cf, "kCFTypeDictionaryValueCallBacks"),
		width: value(io, "kIOSurfaceWidth"), height: value(io, "kIOSurfaceHeight"),
		bytesPerElement: value(io, "kIOSurfaceBytesPerElement"), pixelFmt: value(io, "kIOSurfacePixelFormat"),
	}
}

// filled returns a BGRA surface of size, all of it c. The caller releases it.
func (s *ioSurfaces) filled(t *testing.T, size image.Point, c color.RGBA) uintptr {
	t.Helper()
	d := s.dict(0, 0, s.keys, s.values)
	defer s.release(d)
	for _, kv := range [...]struct {
		key uintptr
		v   int32
	}{{s.width, int32(size.X)}, {s.height, int32(size.Y)}, {s.bytesPerElement, 4}, {s.pixelFmt, 'B'<<24 | 'G'<<16 | 'R'<<8 | 'A'}} {
		n := s.number(0, 3, uintptr(unsafe.Pointer(&kv.v))) // kCFNumberSInt32Type
		s.set(d, kv.key, n)
		s.release(n)
	}
	surf := s.create(d)
	if surf == 0 {
		t.Fatal("IOSurfaceCreate failed")
	}
	s.lock(surf, 0, 0)
	base, stride := s.base(surf), int(s.stride(surf))
	mem := unsafe.Slice(*(**byte)(unsafe.Pointer(&base)), stride*size.Y)
	for y := range size.Y {
		for x := range size.X {
			copy(mem[y*stride+x*4:], []byte{c.B, c.G, c.R, c.A})
		}
	}
	s.unlock(surf, 0, 0)
	return surf
}

// produceExternal stages an image that is ready to draw. Any goroutine.
func (b *textureBoard) produceExternal(img *ggfx.Image) {
	b.mu.Lock()
	old := b.stagedX
	b.stagedX = img
	if b.closed {
		old, b.stagedX = img, nil
	}
	l := b.lease
	b.mu.Unlock()
	if old != nil {
		old.Deallocate() // never taken up
	}
	l.frameReady()
}

// A view that shows a camera's surfaces shows each without copying it, in its
// slot alone, and gives every one back: those replaced, the one shown last.
func TestRenderedNativeTextureOfIOSurfaces(t *testing.T) {
	needRenderer(t)
	if !host.QueryIOSurfaceInfo().Available {
		t.Skip("the renderer imports no IOSurface")
	}
	surfaces := loadIOSurfaces(t)
	b := newTextureBoard()
	p := NewWindowProbe(func() Widget {
		return FromFuncs(func(c Constraints, _ Env) Size { return c.Max() }, func(c *Canvas, r Rect) {
			c.Paint(b.widget(), Rct(Pt(10, 10), Sz(64, 48)))
		})
	}, Sz(320, 260))
	defer p.Close()
	p.Step(0)
	const frames = 6
	var released atomic.Int32
	for i := range frames {
		want := color.RGBA{R: uint8(40 * i), G: 90, B: uint8(255 - 40*i), A: 255}
		surf := surfaces.filled(t, b.placed().pixels, want)
		img, err := ggfx.NewExternalIOSurfaceImage(ggfx.IOSurfaceDesc{Surface: surf}, func() { released.Add(1) })
		surfaces.release(surf)
		if err != nil {
			t.Fatal(err)
		}
		b.produceExternal(img)
		fr := p.Step(16 * time.Millisecond)
		if i > 0 && fr.Painted != FramePartial {
			t.Errorf("surface %d was painted %v, want in part", i, fr.Painted)
		}
		if i == 0 {
			settle(t, p) // the placeholder gives way in whole frames
		}
		if got := shownBy(p).RGBAAt(40, 30); got != want {
			t.Errorf("surface %d shows as %v, want %v", i, got, want)
		}
	}
	givenBack := func(want int32) {
		t.Helper()
		for wait := time.Now(); released.Load() < want && time.Since(wait) < 20*time.Second; {
			_ = shownBy(p) // runs the commands queued, the disposals among them
			time.Sleep(5 * time.Millisecond)
		}
		if n := released.Load(); n != want {
			t.Errorf("%d surfaces were given back, want %d", n, want)
		}
	}
	p.w.Repaint()
	settle(t, p)
	givenBack(frames - 1) // all but the one shown, with the view at work
	b.Close()
	p.Step(16 * time.Millisecond)
	givenBack(frames)
}

// So does a TextureView, through what an application has of it.
func TestRenderedTextureViewOfIOSurfaces(t *testing.T) {
	needRenderer(t)
	if !host.QueryIOSurfaceInfo().Available {
		t.Skip("the renderer imports no IOSurface")
	}
	surfaces := loadIOSurfaces(t)
	ctrl := NewTextureViewController(TextureViewConfig{})
	p := NewWindowProbe(func() Widget { return TextureView(ctrl) }, Sz(64, 48))
	defer p.Close()
	p.Step(0)
	const frames = 6
	var released atomic.Int32
	for i := range frames {
		want := color.RGBA{R: uint8(40 * i), G: 90, B: uint8(255 - 40*i), A: 255}
		surf := surfaces.filled(t, ctrl.Slot().Pixels, want)
		img, err := ggfx.NewExternalIOSurfaceImage(ggfx.IOSurfaceDesc{Surface: surf}, func() { released.Add(1) })
		surfaces.release(surf)
		if err != nil {
			t.Fatal(err)
		}
		ctrl.Show(img, nil)
		p.Step(16 * time.Millisecond)
		if got := shownBy(p).RGBAAt(40, 30); got != want {
			t.Errorf("surface %d shows as %v, want %v", i, got, want)
		}
	}
	ctrl.Close()
	for wait := time.Now(); released.Load() < frames && time.Since(wait) < 20*time.Second; {
		// The window paints no more. Drawing anything else runs the commands
		// queued, the disposal among them.
		other := ggfx.NewImage(1, 1)
		other.Fill(color.White)
		_ = other.At(0, 0)
		other.Deallocate()
		time.Sleep(5 * time.Millisecond)
	}
	if n := released.Load(); n != frames {
		t.Errorf("%d surfaces were given back, want %d", n, frames)
	}
}

package main

import (
	"errors"
	"fmt"
	"image"
	"log"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggwd"
	"golang.org/x/sys/windows"
)

// player is an IMFMediaEngine as a ggui.NativeView. The engine draws into a
// swap chain of its own, which the visual that ggui made shows.
type player struct {
	host  *ggui.NativeHost
	ready atomic.Bool // there is a picture to show
	stale atomic.Bool // the visual does not show the engine's swap chain yet

	// What follows is used on the main thread only.
	visual, device *object // ggui's, from Attach to Detach
	engine         *object // an IMFMediaEngineEx, from the first Open
	size           image.Point
	muted, closed  bool
}

func newPlayer() *player {
	p := &player{}
	p.host = ggui.NewNativeHost(p)
	return p
}

// Attach implements ggui.NativeView. The visual gets its content in Place:
// the engine may have no swap chain yet.
func (p *player) Attach(at ggui.NativeAttachment) error {
	err := errors.New("the player is closed, or the window composes no visuals")
	ggwd.RunOnMainThread(func() {
		if p.closed || at.Visual == 0 {
			return
		}
		err = nil
		p.leave()
		// Close lets ggui drop them while a Place may be on its way.
		p.visual, p.device = objectAt(at.Visual), objectAt(at.Device)
		p.visual.do(addRef)
		p.device.do(addRef)
		p.stale.Store(true)
	})
	return err
}

// leave lets go of what Attach took.
func (p *player) leave() {
	p.visual.release()
	p.device.release()
	p.visual, p.device = nil, nil
}

// Place implements ggui.NativeView. ggui moves the visual, cuts it and commits
// what changes in it here.
func (p *player) Place(at ggui.NativePlacement) {
	if !at.Visible || p.visual == nil || p.engine == nil {
		return
	}
	stale := p.stale.Swap(false)
	if size := at.Pixels.Size(); stale || size != p.size {
		p.size = size
		to := windows.Rect{Right: int32(size.X), Bottom: int32(size.Y)}
		if err := p.engine.call(updateVideoStream, 0, uintptr(unsafe.Pointer(&to)), 0); err != nil {
			log.Print("the video keeps its size: ", err)
		}
	}
	if stale {
		if err := p.show(); err != nil {
			log.Print("the video does not show: ", err)
		}
	}
}

// show puts the engine's swap chain in the visual.
func (p *player) show() error {
	var swapChain windows.Handle // another at each call, ours to close
	if err := p.engine.call(getVideoSwapchainHandle, uintptr(unsafe.Pointer(&swapChain))); err != nil {
		return err
	}
	defer windows.CloseHandle(swapChain)
	var surface *object
	if err := p.device.call(createSurfaceFromHandle, uintptr(swapChain), uintptr(unsafe.Pointer(&surface))); err != nil {
		return err
	}
	defer surface.release()
	return p.visual.call(setContent, uintptr(unsafe.Pointer(surface)))
}

// Detach implements ggui.NativeView. The video plays on, unseen.
func (p *player) Detach() { ggwd.RunOnMainThread(p.leave) }

// Presentable implements ggui.NativePresenter.
func (p *player) Presentable() bool { return p.ready.Load() }

// Open plays the file at path.
func (p *player) Open(path string) {
	ggwd.RunOnMainThread(func() {
		if p.closed {
			return
		}
		if err := p.open(path); err != nil {
			log.Printf("%s does not open: %v", path, err)
		}
	})
}

func (p *player) open(path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if p.engine == nil {
		if p.engine, err = newEngine(p); err != nil {
			return err
		}
		p.mute()
	}
	p.ready.Store(false)
	p.host.Invalidate()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	source, _, _ := sysAllocString.Call(uintptr(unsafe.Pointer(name)))
	defer sysFreeString.Call(source)
	if err := p.engine.call(setSource, source); err != nil {
		return err
	}
	return p.engine.call(play)
}

// happened hears from the engine, on a thread of Media Foundation's.
func (p *player) happened(event, _, result uintptr) {
	switch event {
	case firstFrameReady:
		p.stale.Store(true)
		p.ready.Store(true)
		p.host.Invalidate()
	case failed:
		log.Print("the video does not play: ", hresult(result))
	}
}

// Toggle pauses the video, or plays it on.
func (p *player) Toggle() {
	ggwd.RunOnMainThread(func() {
		if p.engine == nil {
			return
		}
		do := pause
		if p.engine.do(isPaused) != 0 || p.engine.do(isEnded) != 0 {
			do = play
		}
		if err := p.engine.call(do); err != nil {
			log.Print(err)
		}
	})
}

func (p *player) SetMuted(muted bool) {
	ggwd.RunOnMainThread(func() {
		p.muted = muted
		p.mute()
	})
}

func (p *player) mute() {
	if p.engine == nil {
		return
	}
	muted := uintptr(0)
	if p.muted {
		muted = 1
	}
	if err := p.engine.call(setMuted, muted); err != nil {
		log.Print(err)
	}
}

// Close ends the player: ggui lets go of the view first.
func (p *player) Close() {
	p.host.Close()
	ggwd.RunOnMainThread(func() {
		p.closed = true
		p.leave()
		if p.engine == nil {
			return
		}
		p.engine.do(shutdown)
		p.engine.release()
		p.engine = nil
		mfShutdown.Call()
	})
}

// newEngine starts Media Foundation and returns an engine that draws on the
// GPU and tells p what happens. Whoever ends it calls MFShutdown.
func newEngine(p *player) (engine *object, err error) {
	// The main thread is in an apartment already, for ggwd's drag and drop.
	if err := call(mfStartup, mfVersion, 0); err != nil {
		return nil, err
	}
	var factory, attributes, manager, plain *object
	defer func() {
		// The engine has references of its own to what it uses.
		for _, o := range []*object{factory, attributes, manager, plain} {
			o.release()
		}
		if err != nil {
			engine.release()
			engine = nil
			mfShutdown.Call()
		}
	}()

	device, err := newVideoDevice()
	if err != nil {
		return nil, err
	}
	defer device.release()
	var token uint32
	if err := call(mfCreateDXGIDeviceManager, uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&manager))); err != nil {
		return nil, err
	}
	if err := manager.call(resetDevice, uintptr(unsafe.Pointer(device)), uintptr(token)); err != nil {
		return nil, err
	}

	if err := call(mfCreateAttributes, uintptr(unsafe.Pointer(&attributes)), 3); err != nil {
		return nil, err
	}
	hears := newNotify(p)
	defer hears.release()
	if err := errors.Join(
		attributes.call(setUnknown, uintptr(unsafe.Pointer(&engineCallback)), uintptr(unsafe.Pointer(hears))),
		attributes.call(setUnknown, uintptr(unsafe.Pointer(&engineDXGIManager)), uintptr(unsafe.Pointer(manager))),
		attributes.call(setUINT32, uintptr(unsafe.Pointer(&engineOutputFormat)), formatB8G8R8A8),
	); err != nil {
		return nil, err
	}
	if err := call(coCreateInstance, uintptr(unsafe.Pointer(&clsidEngineFactory)), 0, 1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidEngineFactory)), uintptr(unsafe.Pointer(&factory))); err != nil {
		return nil, err
	}
	if err := factory.call(createInstance, 0, uintptr(unsafe.Pointer(attributes)), uintptr(unsafe.Pointer(&plain))); err != nil {
		return nil, err
	}
	if engine, err = plain.as(&iidEngineEx); err != nil {
		return nil, err
	}
	return engine, engine.call(enableWindowlessSwapchainMode, 1)
}

// newVideoDevice returns an ID3D11Device that the engine's threads can share.
func newVideoDevice() (device *object, err error) {
	create := func(driver, flags uintptr) error {
		return call(d3d11CreateDevice, 0, driver, 0, flags, 0, 0, 7, // D3D11_SDK_VERSION
			uintptr(unsafe.Pointer(&device)), 0, 0)
	}
	const hardware, warp, bgra, video = 1, 5, 0x20, 0x800
	if err := create(hardware, bgra|video); err != nil {
		// Without a GPU that decodes, Windows draws and decodes on the CPU.
		if err := create(warp, bgra); err != nil {
			return nil, err
		}
	}
	threads, err := device.as(&iidMultithread)
	if err != nil {
		device.release()
		return nil, err
	}
	defer threads.release()
	threads.do(setMultithreadProtected, 1)
	return device, nil
}

// notify is the IMFMediaEngineNotify that an engine calls.
type notify struct {
	methods *[4]uintptr
	refs    atomic.Int32
	p       *player
}

// notified keeps what the engines hold from the garbage collector.
var notified sync.Map

func newNotify(p *player) *object {
	n := &notify{methods: notifyMethods(), p: p}
	n.refs.Store(1)
	notified.Store(n, true)
	return (*object)(unsafe.Pointer(n))
}

var notifyMethods = sync.OnceValue(func() *[4]uintptr {
	return &[4]uintptr{
		syscall.NewCallback(func(n *notify, iid *windows.GUID, out *uintptr) uintptr {
			if *iid != iidUnknown && *iid != iidEngineNotify {
				*out = 0
				return uintptr(windows.E_NOINTERFACE)
			}
			n.refs.Add(1)
			*out = uintptr(unsafe.Pointer(n))
			return 0
		}),
		syscall.NewCallback(func(n *notify) uintptr { return uintptr(n.refs.Add(1)) }),
		syscall.NewCallback(func(n *notify) uintptr {
			left := n.refs.Add(-1)
			if left == 0 {
				notified.Delete(n)
			}
			return uintptr(left)
		}),
		syscall.NewCallback(func(n *notify, event, param1, param2 uintptr) uintptr {
			n.p.happened(event, param1, param2)
			return 0
		}),
	}
})

// object is a COM object: a pointer to its methods comes first.
type object struct{ methods *[82]uintptr }

func objectAt(p uintptr) *object { return *(**object)(unsafe.Pointer(&p)) }

// do calls a method of o by its place among them.
//
//go:uintptrescapes
func (o *object) do(method int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return r
}

// call is do for a method that returns an HRESULT.
//
//go:uintptrescapes
func (o *object) call(method int, args ...uintptr) error { return failure(o.do(method, args...)) }

func (o *object) as(iid *windows.GUID) (as *object, err error) {
	err = o.call(queryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&as)))
	return as, err
}

func (o *object) release() {
	if o != nil {
		o.do(release)
	}
}

// call calls a function that returns an HRESULT, if Windows has it: some
// editions come without Media Foundation.
//
//go:uintptrescapes
func call(f *windows.LazyProc, args ...uintptr) error {
	if err := f.Find(); err != nil {
		return err
	}
	r, _, _ := syscall.SyscallN(f.Addr(), args...)
	return failure(r)
}

// hresult is an HRESULT as an error.
type hresult uint32

func (h hresult) Error() string { return fmt.Sprintf("%v (%#x)", syscall.Errno(h), uint32(h)) }

func failure(r uintptr) error {
	if int32(r) < 0 {
		return hresult(r)
	}
	return nil
}

var (
	ole32    = windows.NewLazySystemDLL("ole32.dll")
	oleaut32 = windows.NewLazySystemDLL("oleaut32.dll")
	d3d11    = windows.NewLazySystemDLL("d3d11.dll")
	mfplat   = windows.NewLazySystemDLL("mfplat.dll")

	coCreateInstance          = ole32.NewProc("CoCreateInstance")
	sysAllocString            = oleaut32.NewProc("SysAllocString")
	sysFreeString             = oleaut32.NewProc("SysFreeString")
	d3d11CreateDevice         = d3d11.NewProc("D3D11CreateDevice")
	mfStartup                 = mfplat.NewProc("MFStartup")
	mfShutdown                = mfplat.NewProc("MFShutdown")
	mfCreateAttributes        = mfplat.NewProc("MFCreateAttributes")
	mfCreateDXGIDeviceManager = mfplat.NewProc("MFCreateDXGIDeviceManager")

	iidUnknown         = guid("{00000000-0000-0000-C000-000000000046}")
	iidEngineNotify    = guid("{FEE7C112-E776-42B5-9BBF-0048524E2BD5}")
	iidEngineEx        = guid("{83015EAD-B1E6-40D0-A98A-37145FFE1AD1}")
	iidEngineFactory   = guid("{4D645ACE-26AA-4688-9BE1-DF3516990B93}")
	clsidEngineFactory = guid("{B44392DA-499B-446B-A4CB-005FEAD0E6D5}")
	iidMultithread     = guid("{9B7E4E00-342C-4106-A19F-4F2704F689F0}")
	// The attributes of a new engine.
	engineCallback     = guid("{C60381B8-83A4-41F8-A3D0-DE05076849A9}")
	engineDXGIManager  = guid("{065702DA-1094-486D-8617-EE7CC4EE4648}")
	engineOutputFormat = guid("{5066893C-8CF9-42BC-8B8A-472212E52726}")
)

func guid(s string) windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return g
}

const (
	mfVersion      = 0x20070
	formatB8G8R8A8 = 87
	// Events of an engine.
	failed          = 5
	firstFrameReady = 1009
)

// The places of the methods used, as the headers of the Windows SDK have them.
const (
	queryInterface, addRef, release = 0, 1, 2 // IUnknown
	setUINT32, setUnknown           = 21, 27  // IMFAttributes
	resetDevice                     = 7       // IMFDXGIDeviceManager
	setMultithreadProtected         = 5       // ID3D10Multithread
	createInstance                  = 3       // IMFMediaEngineClassFactory
	createSurfaceFromHandle         = 10      // IDCompositionDevice
	setContent                      = 15      // IDCompositionVisual

	// IMFMediaEngineEx
	setSource                     = 6
	isPaused                      = 20
	isEnded                       = 27
	play                          = 32
	pause                         = 33
	setMuted                      = 35
	shutdown                      = 42
	updateVideoStream             = 47
	enableWindowlessSwapchainMode = 71
	getVideoSwapchainHandle       = 72
)

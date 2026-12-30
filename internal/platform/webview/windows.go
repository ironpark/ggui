//go:build windows

package webview

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/a11ybridge"
	"github.com/ironpark/ggui/internal/platform/win32"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
	"golang.org/x/sys/windows"
)

func init() {
	RegisterDefault(newWindowsDriver())
}

const (
	// webRTCHardeningScript is injected via AddScriptToExecuteOnDocumentCreated
	// whenever DisableWebRTC or Restricted is enabled, providing defense-in-depth
	// on top of Chromium's --force-webrtc-ip-handling-policy=disable_non_proxied_udp.
	webRTCHardeningScript = `(function(){
  const deny = function(){ throw new DOMException("WebRTC disabled by security policy", "SecurityError"); };
  for (const name of ["RTCPeerConnection", "webkitRTCPeerConnection", "mozRTCPeerConnection", "RTCDataChannel"]) {
    try { Object.defineProperty(window, name, { value: deny, configurable: false, writable: false }); } catch (_) {}
  }
  try {
    if (navigator && navigator.mediaDevices) {
      Object.defineProperty(navigator.mediaDevices, "getUserMedia", {
        value: function(){ return Promise.reject(new DOMException("Media capture disabled by security policy", "NotAllowedError")); },
        configurable: false, writable: false
      });
    }
  } catch (_) {}
})();`

	maxCustomSchemeReqBody = 16 << 20
	maxSnapshotPNGBytes    = 64 << 20
)

type windowsDriver struct {
	mu           sync.Mutex
	sweepOnce    sync.Once
	sweepRoots   sync.Map // dir -> struct{}
	availChecked bool
	availOK      bool
	availNegAt   time.Time
	availGen     uint64
	availErr     error

	backend *winWV2Backend
	mgr     *wv2Manager
}

func newWindowsDriver() *windowsDriver {
	backend := newWinWV2Backend()
	d := &windowsDriver{
		backend: backend,
		mgr:     newWV2Manager(backend),
	}
	return d
}

func (d *windowsDriver) Available() bool {
	if native.CurrentPlatform() == native.PlatformRemote {
		return false
	}
	gen := loaderConfigGen.Load()
	d.mu.Lock()
	if d.availChecked && d.availOK {
		d.mu.Unlock()
		return true
	}
	if d.availChecked && !d.availOK && d.availGen == gen && time.Since(d.availNegAt) < loaderNegCacheTTL {
		d.mu.Unlock()
		return false
	}
	d.mu.Unlock()

	loader, err := loadWebView2Loader()
	if err == nil {
		_, err = loader.availableBrowserVersion()
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.availChecked = true
	d.availGen = gen
	d.availOK = err == nil
	d.availErr = err
	if err != nil {
		d.availNegAt = time.Now()
	}
	return d.availOK
}

// UnavailableReason implements UnavailableReasoner: why the last Available
// reported false, such as ErrLoaderNotFound.
func (d *windowsDriver) UnavailableReason() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.availOK {
		return nil
	}
	return d.availErr
}

func (d *windowsDriver) RenderMode() RenderMode {
	if !d.Available() {
		return RenderNone
	}
	return RenderUnderlay
}

func (d *windowsDriver) sweepEphemeralRootOnce(root string) {
	if root == "" {
		return
	}
	if _, loaded := d.sweepRoots.LoadOrStore(root, struct{}{}); loaded {
		return
	}
	go func() {
		_, _ = sweepStaleEphemeralUDFs(root, os.Getpid(), osProcessAlive)
	}()
}

func (d *windowsDriver) Create(cfg Config, target HostTarget, cb Callbacks) (View, error) {
	if native.CurrentPlatform() == native.PlatformRemote || target.Platform == native.PlatformRemote {
		return nil, ErrUnavailable
	}
	if !d.Available() {
		return nil, ErrUnavailable
	}

	d.sweepOnce.Do(func() {
		d.sweepEphemeralRootOnce(os.TempDir())
	})
	if cfg.DataDir != "" {
		d.sweepEphemeralRootOnce(ephemeralUDFRoot(cfg))
	}

	vs, err := d.mgr.Create(cfg, target, cb, resolveUserDataFolder)
	if err != nil {
		return nil, err
	}
	return &windowsView{wv2ViewState: vs}, nil
}

// windowsView wraps the portable wv2ViewState with Windows-specific direct
// helpers (ForwardPointer, SystemCursorID, UIAProvider).
type windowsView struct {
	*wv2ViewState
}

// ForwardPointer forwards a touch or pen pointer event via
// ICoreWebView2Environment3::CreateCoreWebView2PointerInfo and
// ICoreWebView2CompositionController::SendPointerInput.
func (v *windowsView) ForwardPointer(info *WebView2PointerInfo) error {
	if info == nil {
		return errors.New("webview: nil pointer info")
	}
	var callErr error
	v.mgr.backend.RunMain(func() {
		v.mu.Lock()
		ctrl, _ := v.ctrl.(*winControllerHandle)
		ready := v.state == wv2StateReady
		v.mu.Unlock()
		if !ready || ctrl == nil || ctrl.compCtrl == 0 || ctrl.env == nil || ctrl.env.env3 == 0 {
			callErr = errors.New("webview: view closed")
			return
		}
		var pi uintptr
		hr := win32.ComCall(ctrl.env.env3, vtblEnv3CreatePointerInfo, uintptr(unsafe.Pointer(&pi)))
		if win32.HResultFailed(hr) || pi == 0 {
			callErr = fmt.Errorf("webview: CreateCoreWebView2PointerInfo failed: 0x%08x", uint32(hr))
			return
		}
		defer win32.ComRelease(pi)

		_ = win32.ComCall(pi, vtblPointerInfoPutPointerKind, uintptr(info.PointerKind))
		_ = win32.ComCall(pi, vtblPointerInfoPutPointerId, uintptr(info.PointerID))
		_ = win32.ComCall(pi, vtblPointerInfoPutFrameId, uintptr(info.FrameID))
		_ = win32.ComCall(pi, vtblPointerInfoPutPointerFlags, uintptr(info.PointerFlags))
		_ = comCallPointerPutDeviceRect(pi, win32Rect{
			Left:   int32(info.PointerDeviceRect.Min.X),
			Top:    int32(info.PointerDeviceRect.Min.Y),
			Right:  int32(info.PointerDeviceRect.Max.X),
			Bottom: int32(info.PointerDeviceRect.Max.Y),
		})
		_ = comCallPointerPutDisplayRect(pi, win32Rect{
			Left:   int32(info.DisplayRect.Min.X),
			Top:    int32(info.DisplayRect.Min.Y),
			Right:  int32(info.DisplayRect.Max.X),
			Bottom: int32(info.DisplayRect.Max.Y),
		})
		_ = comCallPointerPutPixelLocation(pi, win32Point{X: info.PixelX, Y: info.PixelY})
		_ = comCallPointerPutHimetricLocation(pi, win32Point{X: info.HimetricX, Y: info.HimetricY})
		_ = win32.ComCall(pi, vtblPointerInfoPutTime, uintptr(info.Time))
		_ = win32.ComCall(pi, vtblPointerInfoPutButtonChangeKind, uintptr(info.ButtonChangeKind))

		hr = win32.ComCall(ctrl.compCtrl, vtblCompSendPointerInput, uintptr(info.EventKind), pi)
		if win32.HResultFailed(hr) {
			callErr = fmt.Errorf("webview: SendPointerInput failed: 0x%08x", uint32(hr))
		}
	})
	return callErr
}

// SystemCursorID returns the most recent Win32 system cursor resource ID
// reported by ICoreWebView2CompositionController::add_CursorChanged.
func (v *windowsView) SystemCursorID() uint32 {
	return v.cursorID.Load()
}

// UIAProvider returns a caller-owned COM reference to WebView2's UI Automation
// provider (or 0 if unavailable). Callers must release non-zero pointers via
// IUnknown::Release.
func (v *windowsView) UIAProvider() uintptr {
	v.mu.Lock()
	ctrl, _ := v.ctrl.(*winControllerHandle)
	ready := v.state == wv2StateReady
	v.mu.Unlock()
	if !ready || ctrl == nil {
		return 0
	}
	var p uintptr
	v.mgr.backend.RunMain(func() {
		if ctrl.uiaProvider != 0 {
			win32.ComCall(ctrl.uiaProvider, 1) // AddRef
			p = ctrl.uiaProvider
		}
	})
	return p
}

// --- Live Windows wv2Backend implementation ---

type winWV2Backend struct {
	staTID    atomic.Uint32
	staMu     sync.Mutex
	staInited bool
	staErr    error

	postOnce  sync.Once
	postMu    sync.Mutex
	postCond  *sync.Cond
	postQueue []func()
}

func newWinWV2Backend() *winWV2Backend {
	b := &winWV2Backend{}
	b.postCond = sync.NewCond(&b.postMu)
	return b
}

func (b *winWV2Backend) postLoop() {
	for {
		b.postMu.Lock()
		for len(b.postQueue) == 0 {
			b.postCond.Wait()
		}
		fn := b.postQueue[0]
		b.postQueue[0] = nil
		b.postQueue = b.postQueue[1:]
		if len(b.postQueue) == 0 {
			b.postQueue = nil
		}
		b.postMu.Unlock()
		ggwd.RunOnMainThread(fn)
	}
}

func (b *winWV2Backend) PostMain(fn func()) {
	if fn == nil {
		return
	}
	b.postOnce.Do(func() { go b.postLoop() })
	b.postMu.Lock()
	b.postQueue = append(b.postQueue, fn)
	b.postCond.Signal()
	b.postMu.Unlock()
}

func (b *winWV2Backend) RunMain(fn func()) {
	if fn == nil {
		return
	}
	ggwd.RunOnMainThread(fn)
}

func (b *winWV2Backend) IsMainThread() bool {
	tid := b.staTID.Load()
	return tid != 0 && currentWin32ThreadID() == tid
}

// EnsureSTA initializes COM STA via OleInitialize(0) on the ggwd main thread
// and records its OS thread ID for fast main-thread deadlock checks.
func (b *winWV2Backend) EnsureSTA() error {
	b.staMu.Lock()
	if b.staInited {
		err := b.staErr
		b.staMu.Unlock()
		return err
	}
	b.staMu.Unlock()

	tid := currentWin32ThreadID()
	hr, _, _ := win32.ProcOleInitialize.Call(0)
	var err error
	switch hr {
	case win32.SOK, win32.SFalse:
		b.staTID.Store(tid)
	case win32.RPC_E_CHANGED_MODE:
		err = fmt.Errorf("%w: OleInitialize returned RPC_E_CHANGED_MODE (0x%08x)", win32.ErrChangedMode, uint32(hr))
	default:
		if win32.HResultFailed(hr) {
			err = fmt.Errorf("webview: OleInitialize failed: 0x%08x", uint32(hr))
		} else {
			b.staTID.Store(tid)
		}
	}

	b.staMu.Lock()
	if !b.staInited {
		b.staInited = true
		b.staErr = err
	}
	out := b.staErr
	b.staMu.Unlock()
	return out
}

func (b *winWV2Backend) StartCreateEnvironment(
	udfDir, browserArgs string,
	customSchemes []string,
	ephemeral bool,
	onBrowserExited func(),
	done func(wv2EnvHandle, error),
) {
	loader, err := loadWebView2Loader()
	if err != nil {
		done(nil, fmt.Errorf("%w: %v", ErrUnavailable, err))
		return
	}
	udfPtr, err := windows.UTF16PtrFromString(udfDir)
	if err != nil {
		done(nil, err)
		return
	}
	opts := newWV2EnvOptions(browserArgs, customSchemes)
	if opts == 0 {
		done(nil, errors.New("webview: failed to allocate WebView2 environment options"))
		return
	}
	defer win32.ComRelease(opts)

	var once sync.Once
	finish := func(h wv2EnvHandle, err error) {
		once.Do(func() { done(h, err) })
	}

	handler := newWV2Handler2(iidWV2CreateEnvironmentCompleted, func(hr, envPtr uintptr) uintptr {
		if win32.HResultFailed(hr) || envPtr == 0 {
			finish(nil, fmt.Errorf("webview: CreateCoreWebView2EnvironmentWithOptions failed: 0x%08x", uint32(hr)))
			return win32.SOK
		}
		// Retain envPtr across callback return.
		win32.ComCall(envPtr, 1)

		env3, hr3 := win32.ComQueryInterface(envPtr, &iidWV2Environment3)
		if win32.HResultFailed(hr3) || env3 == 0 {
			win32.ComRelease(envPtr)
			finish(nil, fmt.Errorf("%w: ICoreWebView2Environment3 unavailable (0x%08x)", ErrUnavailable, uint32(hr3)))
			return win32.SOK
		}

		eh := &winEnvHandle{
			env:  envPtr,
			env3: env3,
		}
		if env5, hr5 := win32.ComQueryInterface(envPtr, &iidWV2Environment5); !win32.HResultFailed(hr5) && env5 != 0 {
			eh.env5 = env5
			if onBrowserExited != nil {
				exitH := newWV2Handler2(iidWV2BrowserProcessExitedHandler, func(_, _ uintptr) uintptr {
					onBrowserExited()
					return win32.SOK
				})
				if exitH != 0 {
					var tok int64
					if hrE := win32.ComCall(env5, vtblEnv5AddBrowserProcessExited, exitH, uintptr(unsafe.Pointer(&tok))); !win32.HResultFailed(hrE) {
						eh.exitToken = tok
						eh.hasExitToken = true
					}
					win32.ComRelease(exitH)
				}
			}
		}
		if env10, hr10 := win32.ComQueryInterface(envPtr, &iidWV2Environment10); !win32.HResultFailed(hr10) && env10 != 0 {
			eh.env10 = env10
		}

		finish(eh, nil)
		return win32.SOK
	})
	if handler == 0 {
		finish(nil, errors.New("webview: failed to allocate environment completion handler"))
		return
	}
	defer win32.ComRelease(handler)

	hr := win32.StdCall(
		loader.procCreateEnv,
		0, // browserExecutableFolder (installed WebView2 Runtime)
		uintptr(unsafe.Pointer(udfPtr)),
		opts,
		handler,
	)
	runtime.KeepAlive(udfPtr)
	if win32.HResultFailed(hr) {
		finish(nil, fmt.Errorf("webview: CreateCoreWebView2EnvironmentWithOptions call failed: 0x%08x", uint32(hr)))
	}
}

func (b *winWV2Backend) StartCreateController(
	env wv2EnvHandle,
	hwnd uintptr,
	ephemeral bool,
	done func(wv2ControllerHandle, error),
) {
	eh, _ := env.(*winEnvHandle)
	if eh == nil || eh.env3 == 0 {
		done(nil, errors.New("webview: invalid WebView2 environment"))
		return
	}

	var once sync.Once
	finish := func(c wv2ControllerHandle, err error) {
		once.Do(func() { done(c, err) })
	}

	handler := newWV2Handler2(iidWV2CreateCompositionCtrlCompleted, func(hr, compPtr uintptr) uintptr {
		if win32.HResultFailed(hr) || compPtr == 0 {
			finish(nil, fmt.Errorf("webview: CreateCoreWebView2CompositionController failed: 0x%08x", uint32(hr)))
			return win32.SOK
		}
		// Retain compPtr for sole ownership by winControllerHandle.
		win32.ComCall(compPtr, 1)
		finish(&winControllerHandle{
			env:      eh,
			compCtrl: compPtr,
		}, nil)
		return win32.SOK
	})
	if handler == 0 {
		finish(nil, errors.New("webview: failed to allocate controller completion handler"))
		return
	}
	defer win32.ComRelease(handler)

	var hr uintptr
	if ephemeral && eh.env10 != 0 {
		var opts uintptr
		hrOpts := win32.ComCall(eh.env10, vtblEnv10CreateControllerOptions, uintptr(unsafe.Pointer(&opts)))
		if !win32.HResultFailed(hrOpts) && opts != 0 {
			_ = win32.ComCall(opts, vtblCtrlOptsPutIsInPrivateMode, 1)
			hr = win32.ComCall(eh.env10, vtblEnv10CreateCompositionControllerWithOptions, hwnd, opts, handler)
			win32.ComRelease(opts)
		} else {
			hr = win32.ComCall(eh.env3, vtblEnv3CreateCompositionController, hwnd, handler)
		}
	} else {
		hr = win32.ComCall(eh.env3, vtblEnv3CreateCompositionController, hwnd, handler)
	}
	if win32.HResultFailed(hr) {
		finish(nil, fmt.Errorf("webview: CreateCoreWebView2CompositionController call failed: 0x%08x", uint32(hr)))
	}
}

func (b *winWV2Backend) RemoveDir(path string) {
	if path == "" {
		return
	}
	// Retry briefly in case Chromium is still closing final file handles.
	for range 10 {
		if err := os.RemoveAll(path); err == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// --- winEnvHandle (STA main thread owned) ---

type winEnvHandle struct {
	env          uintptr // ICoreWebView2Environment*
	env3         uintptr // ICoreWebView2Environment3*
	env5         uintptr // ICoreWebView2Environment5* (optional)
	env10        uintptr // ICoreWebView2Environment10* (optional)
	exitToken    int64
	hasExitToken bool
}

func (e *winEnvHandle) ReleaseNonExitRefs() {
	if e.env10 != 0 {
		win32.ComRelease(e.env10)
		e.env10 = 0
	}
	if e.env3 != 0 {
		win32.ComRelease(e.env3)
		e.env3 = 0
	}
	if e.env != 0 {
		win32.ComRelease(e.env)
		e.env = 0
	}
}

func (e *winEnvHandle) FinishCleanup() {
	e.ReleaseNonExitRefs()
	if e.env5 != 0 {
		if e.hasExitToken {
			_ = comCallRemoveEventHandler(e.env5, vtblEnv5RemoveBrowserProcessExited, e.exitToken)
			e.hasExitToken = false
		}
		win32.ComRelease(e.env5)
		e.env5 = 0
	}
}

// --- winControllerHandle (STA main thread owned) ---

type registeredEventToken struct {
	obj        uintptr // AddRef'd COM interface pointer
	removeSlot int
	token      int64
}

type winControllerHandle struct {
	env         *winEnvHandle
	compCtrl    uintptr // ICoreWebView2CompositionController*
	compCtrl2   uintptr // ICoreWebView2CompositionController2* (optional)
	ctrl        uintptr // ICoreWebView2Controller*
	core        uintptr // ICoreWebView2*
	core10      uintptr // ICoreWebView2_10* (optional)
	core22      uintptr // ICoreWebView2_22* (optional)
	uiaProvider uintptr // IUnknown* (optional)
	tokens      []registeredEventToken
	tornDown    bool
}

func (c *winControllerHandle) registerEvent(obj uintptr, addSlot, removeSlot int, handler uintptr) error {
	if obj == 0 || handler == 0 {
		return errors.New("webview: nil COM object or handler")
	}
	var tok int64
	hr := win32.ComCall(obj, addSlot, handler, uintptr(unsafe.Pointer(&tok)))
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: register COM event (slot %d) failed: 0x%08x", addSlot, uint32(hr))
	}
	win32.ComCall(obj, 1) // retain obj until remove_* runs in Teardown
	c.tokens = append(c.tokens, registeredEventToken{
		obj:        obj,
		removeSlot: removeSlot,
		token:      tok,
	})
	return nil
}

func (c *winControllerHandle) SetupInit(v *wv2ViewState, onReady func(err error)) {
	ctrl, hr := win32.ComQueryInterface(c.compCtrl, &iidWV2Controller)
	if win32.HResultFailed(hr) || ctrl == 0 {
		onReady(fmt.Errorf("webview: QI(ICoreWebView2Controller) failed: 0x%08x", uint32(hr)))
		return
	}
	c.ctrl = ctrl

	var core uintptr
	hr = win32.ComCall(ctrl, vtblControllerGetCoreWebView2, uintptr(unsafe.Pointer(&core)))
	if win32.HResultFailed(hr) || core == 0 {
		onReady(fmt.Errorf("webview: get_CoreWebView2 failed: 0x%08x", uint32(hr)))
		return
	}
	c.core = core

	if comp2, hr2 := win32.ComQueryInterface(c.compCtrl, &iidWV2CompositionController2); !win32.HResultFailed(hr2) && comp2 != 0 {
		c.compCtrl2 = comp2
		var uia uintptr
		if hrU := win32.ComCall(comp2, vtblComp2GetAutomationProvider, uintptr(unsafe.Pointer(&uia))); !win32.HResultFailed(hrU) && uia != 0 {
			c.uiaProvider = uia
		}
	}

	// Configure settings.
	if err := c.configureSettingsMain(v.cfg); err != nil {
		onReady(err)
		return
	}

	// Register ALL handlers BEFORE any navigation or popup attachment,
	// checking mandatory security HRESULTs (fail closed).
	if err := c.installHandlersMain(v); err != nil {
		onReady(err)
		return
	}

	// Await AddScriptToExecuteOnDocumentCreated completion BEFORE signaling
	// ready so initial navigation and popup put_NewWindow never race WebRTC hardening.
	if v.cfg.DisableWebRTC || v.cfg.Restricted {
		script, err := windows.UTF16PtrFromString(webRTCHardeningScript)
		if err != nil {
			onReady(err)
			return
		}
		var scriptOnce sync.Once
		finishScript := func(sErr error) {
			scriptOnce.Do(func() { onReady(sErr) })
		}
		doneH := newWV2Handler2(iidWV2AddScriptOnDocumentCreatedCompleted, func(hrScript, _ uintptr) uintptr {
			if win32.HResultFailed(hrScript) {
				finishScript(fmt.Errorf("webview: AddScriptToExecuteOnDocumentCreated failed: 0x%08x", uint32(hrScript)))
				return win32.SOK
			}
			finishScript(nil)
			return win32.SOK
		})
		if doneH == 0 {
			finishScript(errors.New("webview: failed to allocate script completion handler"))
			return
		}
		defer win32.ComRelease(doneH)
		hrAdd := win32.ComCall(c.core, vtblWV2AddScriptOnDocumentCreated, uintptr(unsafe.Pointer(script)), doneH)
		runtime.KeepAlive(script)
		if win32.HResultFailed(hrAdd) {
			finishScript(fmt.Errorf("webview: AddScriptToExecuteOnDocumentCreated call failed: 0x%08x", uint32(hrAdd)))
		}
		return
	}

	onReady(nil)
}

func (c *winControllerHandle) configureSettingsMain(cfg Config) error {
	var settings uintptr
	hr := win32.ComCall(c.core, vtblWV2GetSettings, uintptr(unsafe.Pointer(&settings)))
	if win32.HResultFailed(hr) || settings == 0 {
		return fmt.Errorf("webview: get_Settings failed: 0x%08x", uint32(hr))
	}
	defer win32.ComRelease(settings)

	devTools := uintptr(0)
	if cfg.DevTools && !cfg.Restricted {
		devTools = 1
	}
	if hr := win32.ComCall(settings, vtblSettingsPutAreDevToolsEnabled, devTools); win32.HResultFailed(hr) && cfg.Restricted {
		return fmt.Errorf("webview: put_AreDevToolsEnabled failed: 0x%08x", uint32(hr))
	}
	_ = win32.ComCall(settings, vtblSettingsPutIsStatusBarEnabled, 0)
	if hr := win32.ComCall(settings, vtblSettingsPutAreHostObjectsAllowed, 0); win32.HResultFailed(hr) && cfg.Restricted {
		return fmt.Errorf("webview: put_AreHostObjectsAllowed failed: 0x%08x", uint32(hr))
	}
	ctxMenu := uintptr(1)
	if cfg.Restricted {
		ctxMenu = 0
	}
	_ = win32.ComCall(settings, vtblSettingsPutAreDefaultContextMenusEnabled, ctxMenu)

	if cfg.UserAgent != "" {
		if settings2, hr2 := win32.ComQueryInterface(settings, &iidWV2Settings2); !win32.HResultFailed(hr2) && settings2 != 0 {
			if ua, err := windows.UTF16PtrFromString(cfg.UserAgent); err == nil {
				_ = win32.ComCall(settings2, vtblSettings2PutUserAgent, uintptr(unsafe.Pointer(ua)))
				runtime.KeepAlive(ua)
			}
			win32.ComRelease(settings2)
		}
	}
	return nil
}

func (c *winControllerHandle) installHandlersMain(v *wv2ViewState) error {
	// 1. BasicAuthenticationRequested — mandatory when ProxyURL != "" or Restricted.
	core10, hr10 := win32.ComQueryInterface(c.core, &iidWV2Core10)
	if !win32.HResultFailed(hr10) && core10 != 0 {
		c.core10 = core10
		h := newWV2Handler2(iidWV2BasicAuthRequestedHandler, func(_, args uintptr) uintptr {
			c.onBasicAuthRequested(v, args)
			return win32.SOK
		})
		err := c.registerEvent(core10, vtblWV2_10AddBasicAuthenticationRequested, vtblWV2_10RemoveBasicAuthenticationRequested, h)
		win32.ComRelease(h)
		if err != nil && (v.cfg.ProxyURL != "" || v.cfg.Restricted) {
			return fmt.Errorf("webview: mandatory BasicAuthenticationRequested failed: %w", err)
		}
	} else if v.cfg.ProxyURL != "" || v.cfg.Restricted {
		return fmt.Errorf("webview: ICoreWebView2_10 unavailable for proxy/restricted auth isolation (0x%08x)", uint32(hr10))
	}

	// 2. NavigationStarting & FrameNavigationStarting (mandatory).
	navStartH := newWV2Handler2(iidWV2NavigationStartingHandler, func(_, args uintptr) uintptr {
		c.onNavigationStarting(v, args, true)
		return win32.SOK
	})
	err := c.registerEvent(c.core, vtblWV2AddNavigationStarting, vtblWV2RemoveNavigationStarting, navStartH)
	win32.ComRelease(navStartH)
	if err != nil {
		return err
	}

	frameStartH := newWV2Handler2(iidWV2NavigationStartingHandler, func(_, args uintptr) uintptr {
		c.onNavigationStarting(v, args, false)
		return win32.SOK
	})
	err = c.registerEvent(c.core, vtblWV2AddFrameNavigationStarting, vtblWV2RemoveFrameNavigationStarting, frameStartH)
	win32.ComRelease(frameStartH)
	if err != nil {
		return err
	}

	// 3. WebResourceRequested (loopback/file/custom-scheme interception, mandatory when needed).
	patterns := webResourceFilterPatterns(v.cfg)
	if len(patterns) > 0 {
		core22, hr22 := win32.ComQueryInterface(c.core, &iidWV2Core22)
		if !win32.HResultFailed(hr22) && core22 != 0 {
			c.core22 = core22
		} else if v.cfg.Restricted {
			return fmt.Errorf("webview: ICoreWebView2_22 unavailable for Restricted worker/subresource isolation (0x%08x)", uint32(hr22))
		}
		for _, pat := range patterns {
			uPat, pErr := windows.UTF16PtrFromString(pat)
			if pErr != nil {
				return pErr
			}
			var fHR uintptr
			if c.core22 != 0 {
				fHR = win32.ComCall(
					c.core22,
					vtblWV2_22AddWebResourceRequestedFilterWithRequestSourceKinds,
					uintptr(unsafe.Pointer(uPat)),
					uintptr(wv2WebResourceContextAll),
					uintptr(wv2WebResourceRequestSourceKindsAll),
				)
			} else {
				fHR = win32.ComCall(
					c.core,
					vtblWV2AddWebResourceRequestedFilter,
					uintptr(unsafe.Pointer(uPat)),
					uintptr(wv2WebResourceContextAll),
				)
			}
			runtime.KeepAlive(uPat)
			if win32.HResultFailed(fHR) {
				return fmt.Errorf("webview: AddWebResourceRequestedFilter(%q) failed: 0x%08x", pat, uint32(fHR))
			}
		}
		resH := newWV2Handler2(iidWV2WebResourceRequestedHandler, func(_, args uintptr) uintptr {
			c.onWebResourceRequested(v, args)
			return win32.SOK
		})
		err = c.registerEvent(c.core, vtblWV2AddWebResourceRequested, vtblWV2RemoveWebResourceRequested, resH)
		win32.ComRelease(resH)
		if err != nil {
			return err
		}
	}

	// 4. PermissionRequested (mandatory).
	permH := newWV2Handler2(iidWV2PermissionRequestedHandler, func(_, args uintptr) uintptr {
		if !v.isClosedOrFailed() && args != 0 {
			_ = win32.ComCall(args, vtblPermArgsPutState, uintptr(evaluateWebViewPermission(v.cfg)))
		}
		return win32.SOK
	})
	err = c.registerEvent(c.core, vtblWV2AddPermissionRequested, vtblWV2RemovePermissionRequested, permH)
	win32.ComRelease(permH)
	if err != nil {
		return err
	}

	// 5. NewWindowRequested (mandatory so WebView2 never escapes into unmanaged windows).
	newWinH := newWV2Handler2(iidWV2NewWindowRequestedHandler, func(_, args uintptr) uintptr {
		c.onNewWindowRequested(v, args)
		return win32.SOK
	})
	err = c.registerEvent(c.core, vtblWV2AddNewWindowRequested, vtblWV2RemoveNewWindowRequested, newWinH)
	win32.ComRelease(newWinH)
	if err != nil {
		return err
	}

	// 6. ProcessFailed (mandatory for crash recovery and avoiding desktop holes).
	procFailH := newWV2Handler2(iidWV2ProcessFailedHandler, func(_, args uintptr) uintptr {
		var kind uint32
		if args != 0 {
			_ = win32.ComCall(args, vtblProcessFailedGetKind, uintptr(unsafe.Pointer(&kind)))
		}
		v.handleProcessFailedMain(kind)
		return win32.SOK
	})
	err = c.registerEvent(c.core, vtblWV2AddProcessFailed, vtblWV2RemoveProcessFailed, procFailH)
	win32.ComRelease(procFailH)
	if err != nil {
		return err
	}

	// 7. NavigationCompleted, DocumentTitleChanged, SourceChanged, HistoryChanged, WindowCloseRequested.
	navCompH := newWV2Handler2(iidWV2NavigationCompletedHandler, func(_, args uintptr) uintptr {
		c.onNavigationCompleted(v, args)
		return win32.SOK
	})
	_ = c.registerEvent(c.core, vtblWV2AddNavigationCompleted, vtblWV2RemoveNavigationCompleted, navCompH)
	win32.ComRelease(navCompH)

	titleH := newWV2Handler2(iidWV2DocumentTitleChangedHandler, func(_, _ uintptr) uintptr {
		c.emitTitleMain(v)
		return win32.SOK
	})
	_ = c.registerEvent(c.core, vtblWV2AddDocumentTitleChanged, vtblWV2RemoveDocumentTitleChanged, titleH)
	win32.ComRelease(titleH)

	srcH := newWV2Handler2(iidWV2SourceChangedHandler, func(_, _ uintptr) uintptr {
		c.emitSourceMain(v)
		return win32.SOK
	})
	_ = c.registerEvent(c.core, vtblWV2AddSourceChanged, vtblWV2RemoveSourceChanged, srcH)
	win32.ComRelease(srcH)

	histH := newWV2Handler2(iidWV2HistoryChangedHandler, func(_, _ uintptr) uintptr {
		c.emitNavStateMain(v)
		return win32.SOK
	})
	_ = c.registerEvent(c.core, vtblWV2AddHistoryChanged, vtblWV2RemoveHistoryChanged, histH)
	win32.ComRelease(histH)

	closeH := newWV2Handler2(iidWV2WindowCloseRequestedHandler, func(_, _ uintptr) uintptr {
		v.handleWindowCloseRequested()
		return win32.SOK
	})
	_ = c.registerEvent(c.core, vtblWV2AddWindowCloseRequested, vtblWV2RemoveWindowCloseRequested, closeH)
	win32.ComRelease(closeH)

	// 8. CursorChanged, GotFocus, LostFocus, AcceleratorKeyPressed.
	cursorH := newWV2Handler2(iidWV2CursorChangedHandler, func(_, _ uintptr) uintptr {
		if v.isClosedOrFailed() || c.compCtrl == 0 {
			return win32.SOK
		}
		var cid uint32
		if hr := win32.ComCall(c.compCtrl, vtblCompGetSystemCursorId, uintptr(unsafe.Pointer(&cid))); !win32.HResultFailed(hr) {
			v.handleCursorChanged(cid)
		}
		return win32.SOK
	})
	_ = c.registerEvent(c.compCtrl, vtblCompAddCursorChanged, vtblCompRemoveCursorChanged, cursorH)
	win32.ComRelease(cursorH)

	gotFocusH := newWV2Handler2(iidWV2FocusChangedHandler, func(_, _ uintptr) uintptr {
		v.handleFocusChanged(true)
		return win32.SOK
	})
	_ = c.registerEvent(c.ctrl, vtblControllerAddGotFocus, vtblControllerRemoveGotFocus, gotFocusH)
	win32.ComRelease(gotFocusH)

	lostFocusH := newWV2Handler2(iidWV2FocusChangedHandler, func(_, _ uintptr) uintptr {
		v.handleFocusChanged(false)
		return win32.SOK
	})
	_ = c.registerEvent(c.ctrl, vtblControllerAddLostFocus, vtblControllerRemoveLostFocus, lostFocusH)
	win32.ComRelease(lostFocusH)

	accelH := newWV2Handler2(iidWV2AcceleratorKeyPressedHandler, func(_, args uintptr) uintptr {
		c.onAcceleratorKeyPressed(v, args)
		return win32.SOK
	})
	_ = c.registerEvent(c.ctrl, vtblControllerAddAcceleratorKeyPressed, vtblControllerRemoveAcceleratorKeyPressed, accelH)
	win32.ComRelease(accelH)

	return nil
}

func (c *winControllerHandle) onBasicAuthRequested(v *wv2ViewState, args uintptr) {
	if args == 0 || v.isClosedOrFailed() {
		if args != 0 {
			_ = win32.ComCall(args, vtblBasicAuthArgsPutCancel, 1)
		}
		return
	}
	var uriPtr uintptr
	_ = win32.ComCall(args, vtblBasicAuthArgsGetUri, uintptr(unsafe.Pointer(&uriPtr)))
	uri := coTaskMemReadAndFreeString(uriPtr)

	decision := v.authGuard.evaluate(uri)
	if !decision.Respond || decision.Cancel {
		_ = win32.ComCall(args, vtblBasicAuthArgsPutCancel, 1)
		return
	}
	var resp uintptr
	hr := win32.ComCall(args, vtblBasicAuthArgsGetResponse, uintptr(unsafe.Pointer(&resp)))
	if win32.HResultFailed(hr) || resp == 0 {
		_ = win32.ComCall(args, vtblBasicAuthArgsPutCancel, 1)
		return
	}
	defer win32.ComRelease(resp)

	uPtr, uErr := windows.UTF16PtrFromString(decision.User)
	pPtr, pErr := windows.UTF16PtrFromString(decision.Pass)
	if uErr != nil || pErr != nil {
		_ = win32.ComCall(args, vtblBasicAuthArgsPutCancel, 1)
		return
	}
	_ = win32.ComCall(resp, vtblBasicAuthRespPutUserName, uintptr(unsafe.Pointer(uPtr)))
	_ = win32.ComCall(resp, vtblBasicAuthRespPutPassword, uintptr(unsafe.Pointer(pPtr)))
	runtime.KeepAlive(uPtr)
	runtime.KeepAlive(pPtr)
	_ = win32.ComCall(args, vtblBasicAuthArgsPutCancel, 0)
}

func (c *winControllerHandle) onNavigationStarting(v *wv2ViewState, args uintptr, isMainFrame bool) {
	if args == 0 {
		return
	}
	var uriPtr uintptr
	_ = win32.ComCall(args, vtblNavStartGetUri, uintptr(unsafe.Pointer(&uriPtr)))
	uri := coTaskMemReadAndFreeString(uriPtr)

	if v.handleNavigationStarting(uri, isMainFrame) {
		_ = win32.ComCall(args, vtblNavStartPutCancel, 1)
	}
}

func (c *winControllerHandle) onNavigationCompleted(v *wv2ViewState, args uintptr) {
	if args == 0 || v.isClosedOrFailed() {
		return
	}
	var okBool int32
	var errStatus uint32
	_ = win32.ComCall(args, vtblNavCompletedGetIsSuccess, uintptr(unsafe.Pointer(&okBool)))
	_ = win32.ComCall(args, vtblNavCompletedGetWebErrorStatus, uintptr(unsafe.Pointer(&errStatus)))
	v.handleNavigationCompleted(okBool != 0, errStatus)
	c.emitSourceMain(v)
	c.emitNavStateMain(v)
}

func (c *winControllerHandle) onAcceleratorKeyPressed(v *wv2ViewState, args uintptr) {
	if args == 0 || v.isClosedOrFailed() {
		return
	}
	var kind uint32
	var vk uint32
	var phys wv2PhysicalKeyStatus
	_ = win32.ComCall(args, vtblAccelGetKeyEventKind, uintptr(unsafe.Pointer(&kind)))
	_ = win32.ComCall(args, vtblAccelGetVirtualKey, uintptr(unsafe.Pointer(&vk)))
	_ = win32.ComCall(args, vtblAccelGetPhysicalKeyStatus, uintptr(unsafe.Pointer(&phys)))

	keyDown := func(vkCode uint32) bool {
		st, _, _ := procGetKeyState.Call(uintptr(vkCode))
		return uint16(st)&0x8000 != 0
	}
	mods := ggwd.Mods{
		Shift: keyDown(vkShift),
		Ctrl:  keyDown(vkControl),
		Alt:   keyDown(vkMenu) || phys.IsMenuKeyDown != 0,
		Meta:  keyDown(vkLWin) || keyDown(vkRWin),
	}
	repeat := phys.WasKeyDown != 0
	if v.handleAcceleratorKeyPressed(kind, vk, mods, repeat) {
		_ = win32.ComCall(args, vtblAccelPutHandled, 1)
	}
}

func (c *winControllerHandle) readRequestHeadersMain(req uintptr) http.Header {
	out := make(http.Header)
	if req == 0 {
		return out
	}
	var hdrs uintptr
	if hr := win32.ComCall(req, vtblWebResReqGetHeaders, uintptr(unsafe.Pointer(&hdrs))); win32.HResultFailed(hr) || hdrs == 0 {
		return out
	}
	defer win32.ComRelease(hdrs)

	var iter uintptr
	if hr := win32.ComCall(hdrs, vtblHttpReqHeadersGetIterator, uintptr(unsafe.Pointer(&iter))); win32.HResultFailed(hr) || iter == 0 {
		return out
	}
	defer win32.ComRelease(iter)

	for {
		var hasCurrent int32
		if hr := win32.ComCall(iter, vtblHttpHdrIterGetHasCurrentHeader, uintptr(unsafe.Pointer(&hasCurrent))); win32.HResultFailed(hr) || hasCurrent == 0 {
			break
		}
		var namePtr, valPtr uintptr
		if hr := win32.ComCall(iter, vtblHttpHdrIterGetCurrentHeader, uintptr(unsafe.Pointer(&namePtr)), uintptr(unsafe.Pointer(&valPtr))); !win32.HResultFailed(hr) {
			name := coTaskMemReadAndFreeString(namePtr)
			val := coTaskMemReadAndFreeString(valPtr)
			if name != "" {
				out.Add(name, val)
			}
		} else {
			coTaskMemReadAndFreeString(namePtr)
			coTaskMemReadAndFreeString(valPtr)
		}
		var hasNext int32
		if hr := win32.ComCall(iter, vtblHttpHdrIterMoveNext, uintptr(unsafe.Pointer(&hasNext))); win32.HResultFailed(hr) || hasNext == 0 {
			break
		}
	}
	return out
}

func (c *winControllerHandle) onWebResourceRequested(v *wv2ViewState, args uintptr) {
	if args == 0 || v.isClosedOrFailed() {
		return
	}
	var req uintptr
	hr := win32.ComCall(args, vtblWebResArgsGetRequest, uintptr(unsafe.Pointer(&req)))
	if win32.HResultFailed(hr) || req == 0 {
		return
	}
	defer win32.ComRelease(req)

	var uriPtr uintptr
	_ = win32.ComCall(req, vtblWebResReqGetUri, uintptr(unsafe.Pointer(&uriPtr)))
	uri := coTaskMemReadAndFreeString(uriPtr)

	block, handler := evaluateWebViewResource(v.cfg, uri)
	if block {
		c.setWebResourceResponseMain(args, http.StatusForbidden, "Forbidden", "Content-Type: text/plain; charset=utf-8\r\n", nil)
		return
	}
	if handler == nil {
		return
	}

	var methodPtr uintptr
	_ = win32.ComCall(req, vtblWebResReqGetMethod, uintptr(unsafe.Pointer(&methodPtr)))
	method := coTaskMemReadAndFreeString(methodPtr)
	if method == "" {
		method = http.MethodGet
	}

	reqHeaders := c.readRequestHeadersMain(req)
	var bodyBytes []byte
	var contentStream uintptr
	if hrC := win32.ComCall(req, vtblWebResReqGetContent, uintptr(unsafe.Pointer(&contentStream))); !win32.HResultFailed(hrC) && contentStream != 0 {
		b, rErr := readAllFromIStream(contentStream, maxCustomSchemeReqBody)
		win32.ComRelease(contentStream)
		if rErr != nil {
			c.setWebResourceResponseMain(args, http.StatusRequestEntityTooLarge, "Request Entity Too Large", "Content-Type: text/plain; charset=utf-8\r\n", nil)
			return
		}
		bodyBytes = b
	}

	httpReq, err := http.NewRequest(method, uri, bytes.NewReader(bodyBytes))
	if err != nil {
		c.setWebResourceResponseMain(args, http.StatusBadRequest, "Bad Request", "Content-Type: text/plain; charset=utf-8\r\n", nil)
		return
	}
	httpReq.Header = reqHeaders
	httpReq.ContentLength = int64(len(bodyBytes))

	// Acquire WebView2 deferral and run handler.ServeHTTP off the STA main thread
	// so custom scheme handlers never block the Win32 message loop.
	var deferral uintptr
	if hrD := win32.ComCall(args, vtblWebResArgsGetDeferral, uintptr(unsafe.Pointer(&deferral))); win32.HResultFailed(hrD) || deferral == 0 {
		c.setWebResourceResponseMain(args, http.StatusInternalServerError, "Internal Server Error", "Content-Type: text/plain; charset=utf-8\r\n", nil)
		return
	}
	win32.ComCall(args, 1) // retain args across deferral

	dispatchCustomSchemeOffSTA(v.mgr.backend.PostMain, handler, httpReq, func(status int, reason, headers string, body []byte) {
		defer func() {
			_ = win32.ComCall(deferral, vtblDeferralComplete)
			win32.ComRelease(deferral)
			win32.ComRelease(args)
		}()
		if v.isClosedOrFailed() || c.tornDown {
			return
		}
		c.setWebResourceResponseMain(args, status, reason, headers, body)
	})
}

func (c *winControllerHandle) setWebResourceResponseMain(args uintptr, status int, reason, headers string, body []byte) {
	if c.env == nil || c.env.env == 0 {
		return
	}
	var stream uintptr
	if len(body) > 0 {
		stream = createMemStream(body)
		if stream != 0 {
			defer win32.ComRelease(stream)
		}
	}
	reasonPtr, _ := windows.UTF16PtrFromString(reason)
	hdrPtr, _ := windows.UTF16PtrFromString(headers)
	var resp uintptr
	hr := win32.ComCall(
		c.env.env,
		vtblEnvCreateWebResourceResponse,
		stream,
		uintptr(status),
		uintptr(unsafe.Pointer(reasonPtr)),
		uintptr(unsafe.Pointer(hdrPtr)),
		uintptr(unsafe.Pointer(&resp)),
	)
	runtime.KeepAlive(reasonPtr)
	runtime.KeepAlive(hdrPtr)
	if win32.HResultFailed(hr) || resp == 0 {
		return
	}
	defer win32.ComRelease(resp)
	_ = win32.ComCall(args, vtblWebResArgsPutResponse, resp)
}

func (c *winControllerHandle) onNewWindowRequested(v *wv2ViewState, args uintptr) {
	if args == 0 || v.isClosedOrFailed() {
		return
	}
	var uriPtr uintptr
	_ = win32.ComCall(args, vtblNewWinGetUri, uintptr(unsafe.Pointer(&uriPtr)))
	uri := coTaskMemReadAndFreeString(uriPtr)

	// Always mark handled so WebView2 never spawns an unmanaged system browser window.
	_ = win32.ComCall(args, vtblNewWinPutHandled, 1)

	if uri != "" && !evaluateWebViewNavigation(v.cfg, uri, true, true) {
		return
	}

	v.mu.Lock()
	cb := v.cb
	target := v.target
	envEntry := v.envEntry
	closed := v.state == wv2StateClosed || v.state == wv2StateFailed
	v.mu.Unlock()

	if closed || cb.OnPopup == nil || target.WindowHandle == 0 || envEntry == nil {
		return
	}

	var deferral uintptr
	hr := win32.ComCall(args, vtblNewWinGetDeferral, uintptr(unsafe.Pointer(&deferral)))
	if win32.HResultFailed(hr) || deferral == 0 {
		return
	}

	// Retain args and lease an env ref BEFORE starting async popup creation so
	// closing the opener while the popup is creating cannot tear down the env.
	win32.ComCall(args, 1)
	envEntry.addViewRef()
	envRefTransferred := false

	var doneOnce sync.Once
	completeDeferral := func() {
		doneOnce.Do(func() {
			_ = win32.ComCall(deferral, vtblDeferralComplete)
			win32.ComRelease(deferral)
			win32.ComRelease(args)
			if !envRefTransferred {
				envEntry.releaseViewRef()
			}
		})
	}

	childCfg := v.cfg
	childCfg.InitialURL = ""

	v.mgr.backend.StartCreateController(envEntry.handle, target.WindowHandle, v.cfg.Ephemeral, func(childCtrl wv2ControllerHandle, cErr error) {
		if cErr != nil || childCtrl == nil {
			completeDeferral()
			return
		}
		// Transfer the env ref to the child view (finishPopupMain assumes ownership
		// and releases it in teardownMain on any failure). Resolve the live
		// DCompHost here rather than before async controller creation so a
		// disposed host from before the callback is never installed.
		envRefTransferred = true
		liveDComp := LookupDCompHost(target.WindowHandle)
		if liveDComp != nil && liveDComp.DCompDevice() == 0 {
			liveDComp = nil
		}
		v.mgr.finishPopupMain(envEntry, childCtrl, childCfg, target, liveDComp, func(child *wv2ViewState, initErr error) {
			defer completeDeferral()
			if initErr != nil || child == nil {
				return
			}
			winCtrl, _ := childCtrl.(*winControllerHandle)
			if winCtrl == nil || winCtrl.core == 0 {
				child.Close()
				return
			}
			// Attach unnavigated child CoreWebView2 (already armed with ALL
			// security handlers and document-created scripts!) before completing deferral.
			_ = win32.ComCall(args, vtblNewWinPutNewWindow, winCtrl.core)
			_ = win32.ComCall(args, vtblNewWinPutHandled, 1)
			childView := &windowsView{wv2ViewState: child}
			v.cbQueue.enqueue(func() {
				cb.OnPopup(target.Generation, childView, uri)
			})
		})
	})
}

func (c *winControllerHandle) emitTitleMain(v *wv2ViewState) {
	if c.core == 0 || v.isClosedOrFailed() {
		return
	}
	var ptr uintptr
	if hr := win32.ComCall(c.core, vtblWV2GetDocumentTitle, uintptr(unsafe.Pointer(&ptr))); win32.HResultFailed(hr) {
		return
	}
	v.handleTitleChanged(coTaskMemReadAndFreeString(ptr))
}

func (c *winControllerHandle) emitSourceMain(v *wv2ViewState) {
	if c.core == 0 || v.isClosedOrFailed() {
		return
	}
	var ptr uintptr
	if hr := win32.ComCall(c.core, vtblWV2GetSource, uintptr(unsafe.Pointer(&ptr))); win32.HResultFailed(hr) {
		return
	}
	v.handleSourceChanged(coTaskMemReadAndFreeString(ptr))
}

func (c *winControllerHandle) emitNavStateMain(v *wv2ViewState) {
	if c.core == 0 || v.isClosedOrFailed() {
		return
	}
	var canBack, canFwd int32
	_ = win32.ComCall(c.core, vtblWV2GetCanGoBack, uintptr(unsafe.Pointer(&canBack)))
	_ = win32.ComCall(c.core, vtblWV2GetCanGoForward, uintptr(unsafe.Pointer(&canFwd)))
	v.handleNavStateChanged(canBack != 0, canFwd != 0)
}

func (c *winControllerHandle) SetRootVisual(visual uintptr) error {
	if c.compCtrl == 0 {
		return errors.New("webview: nil composition controller")
	}
	hr := win32.ComCall(c.compCtrl, vtblCompPutRootVisualTarget, visual)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: put_RootVisualTarget failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) PutBounds(physBounds image.Rectangle) error {
	if c.ctrl == 0 {
		return errors.New("webview: nil controller")
	}
	r := win32Rect{
		Left:   int32(physBounds.Min.X),
		Top:    int32(physBounds.Min.Y),
		Right:  int32(physBounds.Max.X),
		Bottom: int32(physBounds.Max.Y),
	}
	hr := comCallPutBounds(c.ctrl, r)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: put_Bounds failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) PutIsVisible(visible bool) error {
	if c.ctrl == 0 {
		return errors.New("webview: nil controller")
	}
	vis := uintptr(0)
	if visible {
		vis = 1
	}
	hr := win32.ComCall(c.ctrl, vtblControllerPutIsVisible, vis)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: put_IsVisible failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) PutParentWindow(hwnd uintptr) error {
	if c.ctrl == 0 {
		return errors.New("webview: nil controller")
	}
	hr := win32.ComCall(c.ctrl, vtblControllerPutParentWindow, hwnd)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: put_ParentWindow failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) NotifyParentWindowPositionChanged() error {
	if c.ctrl == 0 {
		return errors.New("webview: nil controller")
	}
	hr := win32.ComCall(c.ctrl, vtblControllerNotifyParentMoved)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: NotifyParentWindowPositionChanged failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) Navigate(rawURL string) error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	u, err := windows.UTF16PtrFromString(rawURL)
	if err != nil {
		return err
	}
	hr := win32.ComCall(c.core, vtblWV2Navigate, uintptr(unsafe.Pointer(u)))
	runtime.KeepAlive(u)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: Navigate failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) NavigateToString(html string) error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	h, err := windows.UTF16PtrFromString(html)
	if err != nil {
		return err
	}
	hr := win32.ComCall(c.core, vtblWV2NavigateToString, uintptr(unsafe.Pointer(h)))
	runtime.KeepAlive(h)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: NavigateToString failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) Reload() error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	hr := win32.ComCall(c.core, vtblWV2Reload)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: Reload failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) Stop() error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	hr := win32.ComCall(c.core, vtblWV2Stop)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: Stop failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) GoBack() error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	hr := win32.ComCall(c.core, vtblWV2GoBack)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: GoBack failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) GoForward() error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	hr := win32.ComCall(c.core, vtblWV2GoForward)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: GoForward failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) PutZoomFactor(factor float64) error {
	if c.ctrl == 0 {
		return errors.New("webview: nil controller")
	}
	hr := comCallPutZoomFactor(c.ctrl, factor)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: put_ZoomFactor failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) OpenDevTools() error {
	if c.core == 0 {
		return errors.New("webview: nil core webview")
	}
	hr := win32.ComCall(c.core, vtblWV2OpenDevToolsWindow)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: OpenDevToolsWindow failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) MoveFocus() error {
	if c.ctrl == 0 {
		return errors.New("webview: nil controller")
	}
	hr := win32.ComCall(c.ctrl, vtblControllerMoveFocus, uintptr(wv2MoveFocusProgrammatic))
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: MoveFocus failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) BlurFocus(hostHWND uintptr) {
	if hostHWND == 0 {
		return
	}
	focused, _, _ := procGetFocus.Call()
	if focused != 0 && focused != hostHWND {
		isChild, _, _ := procIsChild.Call(hostHWND, focused)
		if isChild != 0 {
			procSetFocus.Call(hostHWND)
		}
	}
}

func (c *winControllerHandle) SendMouse(ev wv2MouseEvent) error {
	if c.compCtrl == 0 {
		return errors.New("webview: nil composition controller")
	}
	hr := comCallSendMouseInput(c.compCtrl, ev.Kind, ev.VirtualKeys, ev.MouseData, win32Point{X: int32(ev.Point.X), Y: int32(ev.Point.Y)})
	if win32.HResultFailed(hr) {
		return fmt.Errorf("webview: SendMouseInput failed: 0x%08x", uint32(hr))
	}
	return nil
}

func (c *winControllerHandle) EvalJS(script string, done func(string, error)) {
	if c.core == 0 {
		done("", errors.New("webview: view closed"))
		return
	}
	sPtr, err := windows.UTF16PtrFromString(script)
	if err != nil {
		done("", err)
		return
	}
	h := newWV2Handler2(iidWV2ExecuteScriptCompletedHandler, func(hr, jsonPtr uintptr) uintptr {
		if win32.HResultFailed(hr) {
			done("", fmt.Errorf("webview: ExecuteScript failed: 0x%08x", uint32(hr)))
			return win32.SOK
		}
		raw := "null"
		if jsonPtr != 0 {
			if s := windows.UTF16PtrToString((*uint16)(win32.Ptr(jsonPtr))); s != "" {
				raw = s
			}
		}
		done(raw, nil)
		return win32.SOK
	})
	if h == 0 {
		done("", errors.New("webview: failed to allocate ExecuteScript handler"))
		return
	}
	defer win32.ComRelease(h)
	hr := win32.ComCall(c.core, vtblWV2ExecuteScript, uintptr(unsafe.Pointer(sPtr)), h)
	runtime.KeepAlive(sPtr)
	if win32.HResultFailed(hr) {
		done("", fmt.Errorf("webview: ExecuteScript call failed: 0x%08x", uint32(hr)))
	}
}

func (c *winControllerHandle) CapturePreview(done func(*image.RGBA, error)) {
	if c.core == 0 {
		done(nil, errors.New("webview: view closed"))
		return
	}
	stream := createMemStream(nil)
	if stream == 0 {
		done(nil, errors.New("webview: SHCreateMemStream failed"))
		return
	}
	var releaseOnce sync.Once
	releaseStream := func() {
		releaseOnce.Do(func() { win32.ComRelease(stream) })
	}
	h := newWV2Handler1(iidWV2CapturePreviewCompletedHandler, func(hr uintptr) uintptr {
		defer releaseStream()
		if win32.HResultFailed(hr) {
			done(nil, fmt.Errorf("webview: CapturePreview failed: 0x%08x", uint32(hr)))
			return win32.SOK
		}
		data, err := readAllFromIStream(stream, maxSnapshotPNGBytes)
		if err != nil {
			done(nil, err)
			return win32.SOK
		}
		go func(pngBytes []byte) {
			img, err := png.Decode(bytes.NewReader(pngBytes))
			if err != nil {
				done(nil, fmt.Errorf("webview: decode CapturePreview PNG: %w", err))
				return
			}
			if rgba, ok := img.(*image.RGBA); ok {
				done(rgba, nil)
				return
			}
			b := img.Bounds()
			out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					out.Set(x-b.Min.X, y-b.Min.Y, img.At(x, y))
				}
			}
			done(out, nil)
		}(data)
		return win32.SOK
	})
	if h == 0 {
		releaseStream()
		done(nil, errors.New("webview: failed to allocate CapturePreview handler"))
		return
	}
	defer win32.ComRelease(h)
	hr := win32.ComCall(c.core, vtblWV2CapturePreview, uintptr(wv2CaptureFormatPNG), stream, h)
	if win32.HResultFailed(hr) {
		releaseStream()
		done(nil, fmt.Errorf("webview: CapturePreview call failed: 0x%08x", uint32(hr)))
	}
}

func (c *winControllerHandle) RegisterUIA(hwnd uintptr, viewID uint64) {
	if hwnd != 0 && c.uiaProvider != 0 {
		a11ybridge.RegisterWebViewUIAProvider(hwnd, viewID, c.uiaProvider)
	}
}

func (c *winControllerHandle) UpdateUIA(hwnd uintptr, viewID uint64, physClip image.Rectangle, physVisibleRects []image.Rectangle, visible, focused bool) {
	if hwnd == 0 {
		return
	}
	origin := win32Point{}
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	off := image.Pt(int(origin.X), int(origin.Y))
	screenRect := physClip.Add(off)
	var screenVisible []image.Rectangle
	if physVisibleRects != nil {
		screenVisible = make([]image.Rectangle, len(physVisibleRects))
		for i, r := range physVisibleRects {
			screenVisible[i] = r.Add(off)
		}
	}
	a11ybridge.UpdateWebViewUIAState(hwnd, viewID, screenRect, screenVisible, visible, focused)
}

func (c *winControllerHandle) UnregisterUIA(hwnd uintptr, viewID uint64) {
	if hwnd != 0 {
		a11ybridge.UnregisterWebViewUIAProvider(hwnd, viewID)
	}
}

func (c *winControllerHandle) Teardown() {
	if c.tornDown {
		return
	}
	c.tornDown = true

	// Unregister ALL event handlers in reverse registration order BEFORE
	// Controller::Close() so no late COM callbacks fire during shutdown.
	for i := len(c.tokens) - 1; i >= 0; i-- {
		t := c.tokens[i]
		if t.obj != 0 {
			_ = comCallRemoveEventHandler(t.obj, t.removeSlot, t.token)
			win32.ComRelease(t.obj)
		}
	}
	c.tokens = nil

	if c.ctrl != 0 {
		_ = win32.ComCall(c.ctrl, vtblControllerClose)
	}
	if c.uiaProvider != 0 {
		win32.ComRelease(c.uiaProvider)
		c.uiaProvider = 0
	}
	if c.core22 != 0 {
		win32.ComRelease(c.core22)
		c.core22 = 0
	}
	if c.core10 != 0 {
		win32.ComRelease(c.core10)
		c.core10 = 0
	}
	if c.core != 0 {
		win32.ComRelease(c.core)
		c.core = 0
	}
	if c.ctrl != 0 {
		win32.ComRelease(c.ctrl)
		c.ctrl = 0
	}
	if c.compCtrl2 != 0 {
		win32.ComRelease(c.compCtrl2)
		c.compCtrl2 = 0
	}
	if c.compCtrl != 0 {
		win32.ComRelease(c.compCtrl)
		c.compCtrl = 0
	}
}

//go:build windows

package webview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ironpark/ggfx"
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
	wv2CreateTimeout  = 15 * time.Second
	wv2EvalTimeout    = 10 * time.Second
	wv2CaptureTimeout = 10 * time.Second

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
)

type windowsDriver struct {
	mu           sync.Mutex
	sweepOnce    sync.Once
	sweepRoots   sync.Map // dir -> struct{}
	envs         map[string]*wv2EnvEntry
	nextViewID   atomic.Uint64
	availChecked bool
	availOK      bool
}

func newWindowsDriver() *windowsDriver {
	return &windowsDriver{
		envs: make(map[string]*wv2EnvEntry),
	}
}

func (d *windowsDriver) Available() bool {
	if native.CurrentPlatform() == native.PlatformRemote {
		return false
	}
	d.mu.Lock()
	if d.availChecked && d.availOK {
		d.mu.Unlock()
		return true
	}
	d.mu.Unlock()

	loader, err := loadWebView2Loader()
	if err != nil {
		return false
	}
	if _, err := loader.availableBrowserVersion(); err != nil {
		return false
	}
	d.mu.Lock()
	d.availChecked = true
	d.availOK = true
	d.mu.Unlock()
	return true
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

// wv2EnvEntry tracks a live ICoreWebView2Environment bound to a specific UDF.
type wv2EnvEntry struct {
	driver    *windowsDriver
	udfDir    string
	ephemeral bool
	env       uintptr // ICoreWebView2Environment*
	env3      uintptr // ICoreWebView2Environment3*
	env5      uintptr // ICoreWebView2Environment5* (optional)
	env10     uintptr // ICoreWebView2Environment10* (optional)

	mu         sync.Mutex
	activeRefs int
	released   bool
}

func (e *wv2EnvEntry) addViewRef() {
	e.mu.Lock()
	e.activeRefs++
	e.mu.Unlock()
}

func (e *wv2EnvEntry) releaseViewRef() {
	e.mu.Lock()
	e.activeRefs--
	shouldDrop := e.ephemeral && e.activeRefs <= 0 && !e.released
	if shouldDrop {
		e.released = true
	}
	e.mu.Unlock()
	if !shouldDrop {
		return
	}
	// Release COM references on the main thread so the browser process can exit
	// and trigger BrowserProcessExited cleanup for the ephemeral UDF.
	ggwd.RunOnMainThread(func() {
		if e.env10 != 0 {
			win32.ComRelease(e.env10)
			e.env10 = 0
		}
		if e.env5 != 0 {
			win32.ComRelease(e.env5)
			e.env5 = 0
		}
		if e.env3 != 0 {
			win32.ComRelease(e.env3)
			e.env3 = 0
		}
		if e.env != 0 {
			win32.ComRelease(e.env)
			e.env = 0
		}
	})
}

func (d *windowsDriver) getOrCreateEnvironment(cfg Config) (*wv2EnvEntry, error) {
	loader, err := loadWebView2Loader()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	browserArgs, err := buildWebView2BrowserArgs(cfg)
	if err != nil {
		return nil, err
	}
	udfDir, err := resolveUserDataFolder(cfg)
	if err != nil {
		return nil, err
	}

	if !cfg.Ephemeral {
		d.mu.Lock()
		if existing, ok := d.envs[udfDir]; ok {
			d.mu.Unlock()
			return existing, nil
		}
		d.mu.Unlock()
	}

	var customSchemes []string
	if len(cfg.CustomSchemes) > 0 {
		customSchemes = make([]string, 0, len(cfg.CustomSchemes))
		for k := range cfg.CustomSchemes {
			customSchemes = append(customSchemes, strings.ToLower(k))
		}
		sort.Strings(customSchemes)
	}

	type envResult struct {
		env uintptr
		hr  uintptr
	}
	resCh := make(chan envResult, 1)

	ggwd.RunOnMainThread(func() {
		udfPtr, uErr := windows.UTF16PtrFromString(udfDir)
		if uErr != nil {
			resCh <- envResult{hr: comEInvalidArg}
			return
		}
		opts := newWV2EnvOptions(browserArgs, customSchemes)
		defer win32.ComRelease(opts)

		handler := newWV2Handler2(iidWV2CreateEnvironmentCompleted, func(hr, envPtr uintptr) uintptr {
			if !win32.HResultFailed(hr) && envPtr != 0 {
				win32.ComCall(envPtr, 1) // retain across callback return
			}
			resCh <- envResult{env: envPtr, hr: hr}
			return win32.SOK
		})
		defer win32.ComRelease(handler)

		hr, _, _ := syscall.SyscallN(
			loader.procCreateEnv,
			0, // browserExecutableFolder (use installed WebView2 Runtime)
			uintptr(unsafe.Pointer(udfPtr)),
			opts,
			handler,
		)
		if win32.HResultFailed(hr) {
			resCh <- envResult{hr: hr}
		}
	})

	var res envResult
	select {
	case res = <-resCh:
	case <-time.After(wv2CreateTimeout):
		if cfg.Ephemeral {
			_ = os.RemoveAll(udfDir)
		}
		return nil, errors.New("webview: timed out creating WebView2 environment")
	}

	if win32.HResultFailed(res.hr) || res.env == 0 {
		if cfg.Ephemeral {
			_ = os.RemoveAll(udfDir)
		}
		return nil, fmt.Errorf("webview: CreateCoreWebView2EnvironmentWithOptions failed: 0x%08x", uint32(res.hr))
	}

	entry := &wv2EnvEntry{
		driver:    d,
		udfDir:    udfDir,
		ephemeral: cfg.Ephemeral,
		env:       res.env,
	}

	var qiErr error
	ggwd.RunOnMainThread(func() {
		env3, hr := win32.ComQueryInterface(entry.env, &iidWV2Environment3)
		if win32.HResultFailed(hr) || env3 == 0 {
			qiErr = fmt.Errorf("%w: ICoreWebView2Environment3 unavailable (0x%08x)", ErrUnavailable, uint32(hr))
			win32.ComRelease(entry.env)
			entry.env = 0
			return
		}
		entry.env3 = env3

		if env5, hr5 := win32.ComQueryInterface(entry.env, &iidWV2Environment5); !win32.HResultFailed(hr5) && env5 != 0 {
			entry.env5 = env5
			if entry.ephemeral {
				dirToClean := entry.udfDir
				exitHandler := newWV2Handler2(iidWV2BrowserProcessExitedHandler, func(_, _ uintptr) uintptr {
					go func(path string) {
						// Brief retry loop in case the browser process is still releasing final file handles.
						for range 10 {
							if err := os.RemoveAll(path); err == nil {
								return
							}
							time.Sleep(100 * time.Millisecond)
						}
					}(dirToClean)
					return win32.SOK
				})
				var token int64
				_ = win32.ComCall(env5, vtblEnv5AddBrowserProcessExited, exitHandler, uintptr(unsafe.Pointer(&token)))
				win32.ComRelease(exitHandler)
			}
		}

		if env10, hr10 := win32.ComQueryInterface(entry.env, &iidWV2Environment10); !win32.HResultFailed(hr10) && env10 != 0 {
			entry.env10 = env10
		}
	})
	if qiErr != nil {
		if cfg.Ephemeral {
			_ = os.RemoveAll(udfDir)
		}
		return nil, qiErr
	}

	if !cfg.Ephemeral {
		d.mu.Lock()
		if existing, ok := d.envs[udfDir]; ok {
			d.mu.Unlock()
			// Release duplicate environment on main thread and reuse cached one.
			ggwd.RunOnMainThread(func() {
				win32.ComRelease(entry.env10)
				win32.ComRelease(entry.env5)
				win32.ComRelease(entry.env3)
				win32.ComRelease(entry.env)
			})
			return existing, nil
		}
		d.envs[udfDir] = entry
		d.mu.Unlock()
	}
	return entry, nil
}

func (d *windowsDriver) Create(cfg Config, target HostTarget, cb Callbacks) (View, error) {
	if native.CurrentPlatform() == native.PlatformRemote || target.Platform == native.PlatformRemote {
		return nil, ErrUnavailable
	}
	if !d.Available() {
		return nil, ErrUnavailable
	}
	if target.WindowHandle == 0 {
		return nil, ErrUnavailable
	}
	dcomp := LookupDCompHost(target.WindowHandle)
	if dcomp == nil || dcomp.DCompDevice() == 0 {
		return nil, ErrUnavailable
	}

	d.sweepOnce.Do(func() {
		d.sweepEphemeralRootOnce(os.TempDir())
	})
	if cfg.DataDir != "" {
		d.sweepEphemeralRootOnce(ephemeralUDFRoot(cfg))
	}

	envEntry, err := d.getOrCreateEnvironment(cfg)
	if err != nil {
		return nil, err
	}

	compCtrl, err := d.createCompositionController(envEntry, target.WindowHandle, cfg.Ephemeral)
	if err != nil {
		if cfg.Ephemeral {
			envEntry.releaseViewRef()
		}
		return nil, err
	}

	v, err := d.initWindowsView(envEntry, compCtrl, cfg, target, dcomp, cb, true)
	if err != nil {
		ggwd.RunOnMainThread(func() {
			if ctrl, hr := win32.ComQueryInterface(compCtrl, &iidWV2Controller); !win32.HResultFailed(hr) && ctrl != 0 {
				_ = win32.ComCall(ctrl, vtblControllerClose)
				win32.ComRelease(ctrl)
			}
			win32.ComRelease(compCtrl)
		})
		return nil, err
	}
	return v, nil
}

// createCompositionController creates an ICoreWebView2CompositionController on
// the main thread and returns a caller-owned COM reference.
func (d *windowsDriver) createCompositionController(envEntry *wv2EnvEntry, hwnd uintptr, ephemeral bool) (uintptr, error) {
	type ctrlRes struct {
		comp uintptr
		hr   uintptr
	}
	resCh := make(chan ctrlRes, 1)

	ggwd.RunOnMainThread(func() {
		handler := newWV2Handler2(iidWV2CreateCompositionCtrlCompleted, func(hr, compPtr uintptr) uintptr {
			if !win32.HResultFailed(hr) && compPtr != 0 {
				win32.ComCall(compPtr, 1) // retain across callback
			}
			resCh <- ctrlRes{comp: compPtr, hr: hr}
			return win32.SOK
		})
		defer win32.ComRelease(handler)

		hr := startCreateCompositionController(envEntry, hwnd, ephemeral, handler)
		if win32.HResultFailed(hr) {
			resCh <- ctrlRes{hr: hr}
		}
	})

	select {
	case r := <-resCh:
		if win32.HResultFailed(r.hr) || r.comp == 0 {
			return 0, fmt.Errorf("webview: CreateCoreWebView2CompositionController failed: 0x%08x", uint32(r.hr))
		}
		return r.comp, nil
	case <-time.After(wv2CreateTimeout):
		return 0, errors.New("webview: timed out creating WebView2 composition controller")
	}
}

// startCreateCompositionController must be called on the main thread.
func startCreateCompositionController(envEntry *wv2EnvEntry, hwnd uintptr, ephemeral bool, handler uintptr) uintptr {
	if ephemeral && envEntry.env10 != 0 {
		var opts uintptr
		hr := win32.ComCall(envEntry.env10, vtblEnv10CreateControllerOptions, uintptr(unsafe.Pointer(&opts)))
		if !win32.HResultFailed(hr) && opts != 0 {
			defer win32.ComRelease(opts)
			_ = win32.ComCall(opts, vtblCtrlOptsPutIsInPrivateMode, 1)
			return win32.ComCall(envEntry.env10, vtblEnv10CreateCompositionControllerWithOptions, hwnd, opts, handler)
		}
	}
	return win32.ComCall(envEntry.env3, vtblEnv3CreateCompositionController, hwnd, handler)
}

// windowsView is a live WebView2 DirectComposition underlay View.
type windowsView struct {
	id        uint64
	driver    *windowsDriver
	envEntry  *wv2EnvEntry
	cfg       Config
	authGuard *proxyAuthGuard

	mu            sync.Mutex
	target        HostTarget
	cb            Callbacks
	dcomp         DCompHost
	visual        uintptr
	compCtrl      uintptr // ICoreWebView2CompositionController*
	compCtrl2     uintptr // ICoreWebView2CompositionController2* (optional)
	ctrl          uintptr // ICoreWebView2Controller*
	core          uintptr // ICoreWebView2*
	uiaProvider   uintptr // IUnknown* (optional)
	bounds        image.Rectangle
	clip          image.Rectangle
	scale         float64
	visible       bool
	focused       bool
	closed        bool
	processFailed bool
	cursorID      atomic.Uint32
}

// initWindowsView finishes initializing a newly created composition controller.
// Must NOT block if called from the main thread (attachOnMain == false when
// already on the main thread inside NewWindowRequested).
func (d *windowsDriver) initWindowsView(
	envEntry *wv2EnvEntry,
	compCtrl uintptr,
	cfg Config,
	target HostTarget,
	dcomp DCompHost,
	cb Callbacks,
	hopToMain bool,
) (*windowsView, error) {
	v := &windowsView{
		id:        d.nextViewID.Add(1),
		driver:    d,
		envEntry:  envEntry,
		cfg:       cfg,
		authGuard: newProxyAuthGuard(cfg),
		target:    target,
		cb:        cb,
		dcomp:     dcomp,
		compCtrl:  compCtrl,
		scale:     target.Scale,
	}
	if v.scale <= 0 {
		v.scale = 1
	}

	var initErr error
	setup := func() {
		ctrl, hr := win32.ComQueryInterface(compCtrl, &iidWV2Controller)
		if win32.HResultFailed(hr) || ctrl == 0 {
			initErr = fmt.Errorf("webview: QI(ICoreWebView2Controller) failed: 0x%08x", uint32(hr))
			return
		}
		v.ctrl = ctrl

		var core uintptr
		hr = win32.ComCall(ctrl, vtblControllerGetCoreWebView2, uintptr(unsafe.Pointer(&core)))
		if win32.HResultFailed(hr) || core == 0 {
			initErr = fmt.Errorf("webview: get_CoreWebView2 failed: 0x%08x", uint32(hr))
			win32.ComRelease(ctrl)
			v.ctrl = 0
			return
		}
		v.core = core

		if comp2, hr2 := win32.ComQueryInterface(compCtrl, &iidWV2CompositionController2); !win32.HResultFailed(hr2) && comp2 != 0 {
			v.compCtrl2 = comp2
			var uia uintptr
			if hrU := win32.ComCall(comp2, vtblComp2GetAutomationProvider, uintptr(unsafe.Pointer(&uia))); !win32.HResultFailed(hrU) && uia != 0 {
				v.uiaProvider = uia
				if target.WindowHandle != 0 {
					a11ybridge.RegisterWebViewUIAProvider(target.WindowHandle, v.id, uia)
				}
			}
		}

		if dcomp != nil {
			visual, vErr := dcomp.CreateUnderlayVisual()
			if vErr != nil {
				initErr = fmt.Errorf("webview: CreateUnderlayVisual: %w", vErr)
				v.releaseCOMLocked()
				return
			}
			v.visual = visual
			_ = win32.ComCall(compCtrl, vtblCompPutRootVisualTarget, visual)
			_ = dcomp.CommitDComp()
		}

		// Configure settings and install ALL security handlers BEFORE any navigation.
		v.configureSettingsMain()
		v.installHandlersMain()
	}

	if hopToMain {
		ggwd.RunOnMainThread(setup)
	} else {
		setup()
	}
	if initErr != nil {
		return nil, initErr
	}

	envEntry.addViewRef()
	if cfg.InitialURL != "" && hopToMain {
		v.LoadURL(cfg.InitialURL)
	}
	return v, nil
}

func (v *windowsView) configureSettingsMain() {
	var settings uintptr
	hr := win32.ComCall(v.core, vtblWV2GetSettings, uintptr(unsafe.Pointer(&settings)))
	if win32.HResultFailed(hr) || settings == 0 {
		return
	}
	defer win32.ComRelease(settings)

	devTools := uintptr(0)
	if v.cfg.DevTools && !v.cfg.Restricted {
		devTools = 1
	}
	_ = win32.ComCall(settings, vtblSettingsPutAreDevToolsEnabled, devTools)
	_ = win32.ComCall(settings, vtblSettingsPutIsStatusBarEnabled, 0)
	_ = win32.ComCall(settings, vtblSettingsPutAreHostObjectsAllowed, 0)
	ctxMenu := uintptr(1)
	if v.cfg.Restricted {
		ctxMenu = 0
	}
	_ = win32.ComCall(settings, vtblSettingsPutAreDefaultContextMenusEnabled, ctxMenu)

	if v.cfg.UserAgent != "" {
		if settings2, hr2 := win32.ComQueryInterface(settings, &iidWV2Settings2); !win32.HResultFailed(hr2) && settings2 != 0 {
			if ua, err := windows.UTF16PtrFromString(v.cfg.UserAgent); err == nil {
				_ = win32.ComCall(settings2, vtblSettings2PutUserAgent, uintptr(unsafe.Pointer(ua)))
			}
			win32.ComRelease(settings2)
		}
	}

	// Defense-in-depth JS WebRTC blocking when DisableWebRTC or Restricted is set.
	if v.cfg.DisableWebRTC || v.cfg.Restricted {
		if script, err := windows.UTF16PtrFromString(webRTCHardeningScript); err == nil {
			done := newWV2Handler2(iidWV2AddScriptOnDocumentCreatedCompleted, func(_, _ uintptr) uintptr {
				return win32.SOK
			})
			_ = win32.ComCall(v.core, vtblWV2AddScriptOnDocumentCreated, uintptr(unsafe.Pointer(script)), done)
			win32.ComRelease(done)
		}
	}
}

func (v *windowsView) installHandlersMain() {
	var tok int64

	// 1. BasicAuthenticationRequested — registered BEFORE any navigation.
	if core10, hr := win32.ComQueryInterface(v.core, &iidWV2Core10); !win32.HResultFailed(hr) && core10 != 0 {
		h := newWV2Handler2(iidWV2BasicAuthRequestedHandler, func(_, args uintptr) uintptr {
			v.onBasicAuthRequested(args)
			return win32.SOK
		})
		_ = win32.ComCall(core10, vtblWV2_10AddBasicAuthenticationRequested, h, uintptr(unsafe.Pointer(&tok)))
		win32.ComRelease(h)
		win32.ComRelease(core10)
	}

	// 2. NavigationStarting & FrameNavigationStarting.
	navStartH := newWV2Handler2(iidWV2NavigationStartingHandler, func(_, args uintptr) uintptr {
		v.onNavigationStarting(args, true)
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddNavigationStarting, navStartH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(navStartH)

	frameStartH := newWV2Handler2(iidWV2NavigationStartingHandler, func(_, args uintptr) uintptr {
		v.onNavigationStarting(args, false)
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddFrameNavigationStarting, frameStartH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(frameStartH)

	// 3. WebResourceRequested (loopback blocking, file:// blocking, custom schemes).
	if v.cfg.BlockDirectLoopback || v.cfg.Restricted || !v.cfg.AllowFileURLs || len(v.cfg.CustomSchemes) > 0 {
		if star, err := windows.UTF16PtrFromString("*"); err == nil {
			_ = win32.ComCall(v.core, vtblWV2AddWebResourceRequestedFilter, uintptr(unsafe.Pointer(star)), uintptr(wv2WebResourceContextAll))
		}
		resH := newWV2Handler2(iidWV2WebResourceRequestedHandler, func(_, args uintptr) uintptr {
			v.onWebResourceRequested(args)
			return win32.SOK
		})
		_ = win32.ComCall(v.core, vtblWV2AddWebResourceRequested, resH, uintptr(unsafe.Pointer(&tok)))
		win32.ComRelease(resH)
	}

	// 4. PermissionRequested.
	permH := newWV2Handler2(iidWV2PermissionRequestedHandler, func(_, args uintptr) uintptr {
		if args != 0 {
			_ = win32.ComCall(args, vtblPermArgsPutState, uintptr(evaluateWebViewPermission(v.cfg)))
		}
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddPermissionRequested, permH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(permH)

	// 5. NewWindowRequested (deferred popup creation preserving window.opener).
	newWinH := newWV2Handler2(iidWV2NewWindowRequestedHandler, func(_, args uintptr) uintptr {
		v.onNewWindowRequested(args)
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddNewWindowRequested, newWinH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(newWinH)

	// 6. NavigationCompleted, DocumentTitleChanged, SourceChanged, HistoryChanged, WindowCloseRequested.
	navCompH := newWV2Handler2(iidWV2NavigationCompletedHandler, func(_, args uintptr) uintptr {
		v.onNavigationCompleted(args)
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddNavigationCompleted, navCompH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(navCompH)

	titleH := newWV2Handler2(iidWV2DocumentTitleChangedHandler, func(_, _ uintptr) uintptr {
		v.emitTitleMain()
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddDocumentTitleChanged, titleH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(titleH)

	srcH := newWV2Handler2(iidWV2SourceChangedHandler, func(_, _ uintptr) uintptr {
		v.emitSourceMain()
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddSourceChanged, srcH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(srcH)

	histH := newWV2Handler2(iidWV2HistoryChangedHandler, func(_, _ uintptr) uintptr {
		v.emitNavStateMain()
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddHistoryChanged, histH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(histH)

	closeH := newWV2Handler2(iidWV2WindowCloseRequestedHandler, func(_, _ uintptr) uintptr {
		cb, gen := v.snapshotCallbacks()
		if cb.OnClosed != nil {
			go cb.OnClosed(gen)
		}
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddWindowCloseRequested, closeH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(closeH)

	// 7. ProcessFailed — immediately close the underlay hole so desktop never shows through.
	procFailH := newWV2Handler2(iidWV2ProcessFailedHandler, func(_, args uintptr) uintptr {
		v.onProcessFailed(args)
		return win32.SOK
	})
	_ = win32.ComCall(v.core, vtblWV2AddProcessFailed, procFailH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(procFailH)

	// 8. CursorChanged + GotFocus / LostFocus.
	cursorH := newWV2Handler2(iidWV2CursorChangedHandler, func(_, _ uintptr) uintptr {
		var cid uint32
		if hr := win32.ComCall(v.compCtrl, vtblCompGetSystemCursorId, uintptr(unsafe.Pointer(&cid))); !win32.HResultFailed(hr) {
			v.cursorID.Store(cid)
		}
		return win32.SOK
	})
	_ = win32.ComCall(v.compCtrl, vtblCompAddCursorChanged, cursorH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(cursorH)

	gotFocusH := newWV2Handler2(iidWV2FocusChangedHandler, func(_, _ uintptr) uintptr {
		v.mu.Lock()
		v.focused = true
		cb, gen := v.cb, v.target.Generation
		v.mu.Unlock()
		v.syncUIAStateMain()
		if cb.OnFocus != nil {
			go cb.OnFocus(gen)
		}
		return win32.SOK
	})
	_ = win32.ComCall(v.ctrl, vtblControllerAddGotFocus, gotFocusH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(gotFocusH)

	lostFocusH := newWV2Handler2(iidWV2FocusChangedHandler, func(_, _ uintptr) uintptr {
		v.mu.Lock()
		v.focused = false
		cb, gen := v.cb, v.target.Generation
		v.mu.Unlock()
		v.syncUIAStateMain()
		if cb.OnBlur != nil {
			go cb.OnBlur(gen)
		}
		return win32.SOK
	})
	_ = win32.ComCall(v.ctrl, vtblControllerAddLostFocus, lostFocusH, uintptr(unsafe.Pointer(&tok)))
	win32.ComRelease(lostFocusH)
}

func (v *windowsView) snapshotCallbacks() (Callbacks, uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.cb, v.target.Generation
}

func (v *windowsView) onBasicAuthRequested(args uintptr) {
	if args == 0 {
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
	_ = win32.ComCall(args, vtblBasicAuthArgsPutCancel, 0)
}

func (v *windowsView) onNavigationStarting(args uintptr, isMainFrame bool) {
	if args == 0 {
		return
	}
	var uriPtr uintptr
	_ = win32.ComCall(args, vtblNavStartGetUri, uintptr(unsafe.Pointer(&uriPtr)))
	uri := coTaskMemReadAndFreeString(uriPtr)

	if !evaluateWebViewNavigation(v.cfg, uri, isMainFrame, false) {
		_ = win32.ComCall(args, vtblNavStartPutCancel, 1)
		return
	}
	if isMainFrame {
		cb, gen := v.snapshotCallbacks()
		if cb.OnLoading != nil {
			go cb.OnLoading(gen, true)
		}
		if cb.OnProgress != nil {
			go cb.OnProgress(gen, 0.1)
		}
	}
}

func (v *windowsView) onWebResourceRequested(args uintptr) {
	if args == 0 {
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
		v.setWebResourceResponse(args, http.StatusForbidden, "Forbidden", "Content-Type: text/plain; charset=utf-8\r\n", nil)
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

	httpReq, err := http.NewRequest(method, uri, nil)
	if err != nil {
		v.setWebResourceResponse(args, http.StatusBadRequest, "Bad Request", "Content-Type: text/plain; charset=utf-8\r\n", nil)
		return
	}
	rec := newMemResponseWriter()
	handler.ServeHTTP(rec, httpReq)

	status := rec.status
	if status == 0 {
		status = http.StatusOK
	}
	reason := http.StatusText(status)
	if reason == "" {
		reason = "OK"
	}
	var hdrs strings.Builder
	for k, vals := range rec.header {
		for _, val := range vals {
			hdrs.WriteString(k)
			hdrs.WriteString(": ")
			hdrs.WriteString(val)
			hdrs.WriteString("\r\n")
		}
	}
	v.setWebResourceResponse(args, status, reason, hdrs.String(), rec.body.Bytes())
}

func (v *windowsView) setWebResourceResponse(args uintptr, status int, reason, headers string, body []byte) {
	env := v.envEntry.env
	if env == 0 {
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
		env,
		vtblEnvCreateWebResourceResponse,
		stream,
		uintptr(status),
		uintptr(unsafe.Pointer(reasonPtr)),
		uintptr(unsafe.Pointer(hdrPtr)),
		uintptr(unsafe.Pointer(&resp)),
	)
	if win32.HResultFailed(hr) || resp == 0 {
		return
	}
	defer win32.ComRelease(resp)
	_ = win32.ComCall(args, vtblWebResArgsPutResponse, resp)
}

type memResponseWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func newMemResponseWriter() *memResponseWriter {
	return &memResponseWriter{header: make(http.Header)}
}

func (w *memResponseWriter) Header() http.Header { return w.header }
func (w *memResponseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}
func (w *memResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(p)
}

func (v *windowsView) onNewWindowRequested(args uintptr) {
	if args == 0 {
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
	dcomp := v.dcomp
	closed := v.closed
	v.mu.Unlock()

	if closed || cb.OnPopup == nil || target.WindowHandle == 0 {
		return
	}

	var deferral uintptr
	hr := win32.ComCall(args, vtblNewWinGetDeferral, uintptr(unsafe.Pointer(&deferral)))
	if win32.HResultFailed(hr) || deferral == 0 {
		return
	}

	// Retain args across the async composition controller creation.
	win32.ComCall(args, 1)

	completeDeferral := func() {
		_ = win32.ComCall(deferral, vtblDeferralComplete)
		win32.ComRelease(deferral)
		win32.ComRelease(args)
	}

	childCfg := v.cfg
	childCfg.InitialURL = ""

	handler := newWV2Handler2(iidWV2CreateCompositionCtrlCompleted, func(hrCreate, compPtr uintptr) uintptr {
		defer completeDeferral()
		if win32.HResultFailed(hrCreate) || compPtr == 0 {
			return win32.SOK
		}
		// Retain compPtr for ownership by the child windowsView.
		win32.ComCall(compPtr, 1)

		child, err := v.driver.initWindowsView(v.envEntry, compPtr, childCfg, target, dcomp, Callbacks{}, false)
		if err != nil {
			win32.ComRelease(compPtr)
			return win32.SOK
		}
		// Attach unnavigated child CoreWebView2 (already armed with all security
		// handlers!) so WebView2 preserves window.opener and navigates it.
		_ = win32.ComCall(args, vtblNewWinPutNewWindow, child.core)
		_ = win32.ComCall(args, vtblNewWinPutHandled, 1)
		go cb.OnPopup(target.Generation, child, uri)
		return win32.SOK
	})
	defer win32.ComRelease(handler)

	hrStart := startCreateCompositionController(v.envEntry, target.WindowHandle, v.cfg.Ephemeral, handler)
	if win32.HResultFailed(hrStart) {
		completeDeferral()
	}
}

func (v *windowsView) onNavigationCompleted(args uintptr) {
	if args == 0 {
		return
	}
	var okBool int32
	var errStatus uint32
	_ = win32.ComCall(args, vtblNavCompletedGetIsSuccess, uintptr(unsafe.Pointer(&okBool)))
	_ = win32.ComCall(args, vtblNavCompletedGetWebErrorStatus, uintptr(unsafe.Pointer(&errStatus)))

	cb, gen := v.snapshotCallbacks()
	if okBool != 0 {
		v.authGuard.reset()
		if cb.OnProgress != nil {
			go cb.OnProgress(gen, 1.0)
		}
	} else if cb.OnError != nil {
		go cb.OnError(gen, fmt.Sprintf("navigation failed (status %d)", errStatus))
	}
	if cb.OnLoading != nil {
		go cb.OnLoading(gen, false)
	}
	v.emitSourceMain()
	v.emitNavStateMain()
}

func (v *windowsView) onProcessFailed(args uintptr) {
	var kind uint32
	if args != 0 {
		_ = win32.ComCall(args, vtblProcessFailedGetKind, uintptr(unsafe.Pointer(&kind)))
	}
	// Immediately hide and close the underlay visual so the desktop never shows
	// through a transparent hole after a renderer/browser crash.
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	v.processFailed = true
	v.visible = false
	dcomp := v.dcomp
	visual := v.visual
	ctrl := v.ctrl
	cb := v.cb
	gen := v.target.Generation
	v.mu.Unlock()

	if ctrl != 0 {
		_ = win32.ComCall(ctrl, vtblControllerPutIsVisible, 0)
	}
	if dcomp != nil && visual != 0 {
		_ = dcomp.SetUnderlayVisualBounds(visual, image.Rectangle{}, image.Rectangle{}, false)
		_ = dcomp.CommitDComp()
	}
	v.syncUIAStateMain()
	if cb.OnError != nil {
		go cb.OnError(gen, fmt.Sprintf("webview2 process failed (kind %d)", kind))
	}
}

func (v *windowsView) emitTitleMain() {
	if v.core == 0 {
		return
	}
	var ptr uintptr
	if hr := win32.ComCall(v.core, vtblWV2GetDocumentTitle, uintptr(unsafe.Pointer(&ptr))); win32.HResultFailed(hr) {
		return
	}
	title := coTaskMemReadAndFreeString(ptr)
	cb, gen := v.snapshotCallbacks()
	if cb.OnTitle != nil {
		go cb.OnTitle(gen, title)
	}
}

func (v *windowsView) emitSourceMain() {
	if v.core == 0 {
		return
	}
	var ptr uintptr
	if hr := win32.ComCall(v.core, vtblWV2GetSource, uintptr(unsafe.Pointer(&ptr))); win32.HResultFailed(hr) {
		return
	}
	src := coTaskMemReadAndFreeString(ptr)
	cb, gen := v.snapshotCallbacks()
	if cb.OnURL != nil {
		go cb.OnURL(gen, src)
	}
}

func (v *windowsView) emitNavStateMain() {
	if v.core == 0 {
		return
	}
	var canBack, canFwd int32
	_ = win32.ComCall(v.core, vtblWV2GetCanGoBack, uintptr(unsafe.Pointer(&canBack)))
	_ = win32.ComCall(v.core, vtblWV2GetCanGoForward, uintptr(unsafe.Pointer(&canFwd)))
	cb, gen := v.snapshotCallbacks()
	if cb.OnNavState != nil {
		go cb.OnNavState(gen, canBack != 0, canFwd != 0)
	}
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

func (v *windowsView) syncUIAStateMain() {
	v.mu.Lock()
	hwnd := v.target.WindowHandle
	clip := v.clip
	scale := v.scale
	visible := v.visible && !v.closed && !v.processFailed
	focused := v.focused && visible
	v.mu.Unlock()

	if hwnd == 0 {
		return
	}
	physClip := scaleRectToPhys(clip, scale)
	pt := win32Point{X: int32(physClip.Min.X), Y: int32(physClip.Min.Y)}
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	screenRect := image.Rect(
		int(pt.X),
		int(pt.Y),
		int(pt.X)+physClip.Dx(),
		int(pt.Y)+physClip.Dy(),
	)
	a11ybridge.UpdateWebViewUIAState(hwnd, v.id, screenRect, visible, focused)
}

// --- View interface implementation ---

func (v *windowsView) SetBounds(bounds, clip image.Rectangle, scale float64) {
	if scale <= 0 {
		scale = 1
	}
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	v.bounds = bounds
	v.clip = clip
	v.scale = scale
	v.mu.Unlock()

	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		b := v.bounds
		c := v.clip
		s := v.scale
		visible := v.visible && !v.processFailed
		dcomp := v.dcomp
		visual := v.visual
		ctrl := v.ctrl
		v.mu.Unlock()

		physBounds := scaleRectToPhys(b, s)
		physClip := scaleRectToPhys(c, s)

		if ctrl != 0 {
			localRect := win32Rect{
				Left:   0,
				Top:    0,
				Right:  int32(max(0, physBounds.Dx())),
				Bottom: int32(max(0, physBounds.Dy())),
			}
			_ = comCallPutBounds(ctrl, localRect)
		}
		if dcomp != nil && visual != 0 {
			// Windows DirectComposition SyncNextPresent always returns false;
			// update visual bounds and commit back-to-back on the main thread.
			_ = dcomp.SetUnderlayVisualBounds(visual, physBounds, physClip, visible)
			_ = dcomp.CommitDComp()
		}
		v.syncUIAStateMain()
	})
}

func (v *windowsView) SetVisible(visible bool) {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	if v.processFailed {
		visible = false
	}
	v.visible = visible
	v.mu.Unlock()

	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		b := v.bounds
		c := v.clip
		s := v.scale
		visNow := v.visible && !v.processFailed
		dcomp := v.dcomp
		visual := v.visual
		ctrl := v.ctrl
		v.mu.Unlock()

		physBounds := scaleRectToPhys(b, s)
		physClip := scaleRectToPhys(c, s)

		if ctrl != 0 {
			vis := uintptr(0)
			if visNow {
				vis = 1
			}
			_ = win32.ComCall(ctrl, vtblControllerPutIsVisible, vis)
		}
		if dcomp != nil && visual != 0 {
			_ = dcomp.SetUnderlayVisualBounds(visual, physBounds, physClip, visNow)
			_ = dcomp.CommitDComp()
		}
		v.syncUIAStateMain()
	})
}

func (v *windowsView) Reparent(target HostTarget, cb Callbacks) error {
	if target.WindowHandle == 0 {
		return ErrUnavailable
	}
	newDComp := LookupDCompHost(target.WindowHandle)
	if newDComp == nil || newDComp.DCompDevice() == 0 {
		return ErrUnavailable
	}

	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	oldTarget := v.target
	oldDComp := v.dcomp
	v.target = target
	v.cb = cb
	if target.Scale > 0 {
		v.scale = target.Scale
	}
	v.mu.Unlock()

	if oldTarget.WindowHandle == target.WindowHandle && oldDComp == newDComp {
		return nil
	}

	var reparentErr error
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			reparentErr = errors.New("webview: view closed")
			return
		}
		// Clear visual/dcomp before removing the old visual so no subsequent
		// operation can ever reuse a removed visual handle (which ggfx may
		// recycle on a later CreateUnderlayVisual).
		curDComp := v.dcomp
		curVisual := v.visual
		v.dcomp = nil
		v.visual = 0
		ctrl := v.ctrl
		compCtrl := v.compCtrl
		uia := v.uiaProvider
		v.mu.Unlock()

		if oldTarget.WindowHandle != 0 {
			a11ybridge.UnregisterWebViewUIAProvider(oldTarget.WindowHandle, v.id)
		}
		if compCtrl != 0 {
			_ = win32.ComCall(compCtrl, vtblCompPutRootVisualTarget, 0)
		}
		if curDComp != nil && curVisual != 0 {
			curDComp.RemoveUnderlayVisual(curVisual)
			_ = curDComp.CommitDComp()
		}

		newVisual, err := newDComp.CreateUnderlayVisual()
		if err != nil {
			reparentErr = err
			return
		}

		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			newDComp.RemoveUnderlayVisual(newVisual)
			_ = newDComp.CommitDComp()
			reparentErr = errors.New("webview: view closed")
			return
		}
		v.dcomp = newDComp
		v.visual = newVisual
		b := v.bounds
		c := v.clip
		s := v.scale
		visNow := v.visible && !v.processFailed
		v.mu.Unlock()

		if ctrl != 0 {
			_ = win32.ComCall(ctrl, vtblControllerPutParentWindow, target.WindowHandle)
		}
		if compCtrl != 0 {
			_ = win32.ComCall(compCtrl, vtblCompPutRootVisualTarget, newVisual)
		}
		if !b.Empty() || visNow {
			physBounds := scaleRectToPhys(b, s)
			physClip := scaleRectToPhys(c, s)
			_ = newDComp.SetUnderlayVisualBounds(newVisual, physBounds, physClip, visNow)
		}
		_ = newDComp.CommitDComp()

		if uia != 0 {
			a11ybridge.RegisterWebViewUIAProvider(target.WindowHandle, v.id, uia)
			v.syncUIAStateMain()
		}
	})
	return reparentErr
}

func (v *windowsView) LoadURL(rawURL string) {
	if !evaluateWebViewNavigation(v.cfg, rawURL, true, false) {
		return
	}
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if closed || core == 0 {
			return
		}
		if u, err := windows.UTF16PtrFromString(rawURL); err == nil {
			_ = win32.ComCall(core, vtblWV2Navigate, uintptr(unsafe.Pointer(u)))
		}
	})
}

func (v *windowsView) LoadHTML(html, _ string) {
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if closed || core == 0 {
			return
		}
		if h, err := windows.UTF16PtrFromString(html); err == nil {
			_ = win32.ComCall(core, vtblWV2NavigateToString, uintptr(unsafe.Pointer(h)))
		}
	})
}

func (v *windowsView) Reload() {
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if !closed && core != 0 {
			_ = win32.ComCall(core, vtblWV2Reload)
		}
	})
}

func (v *windowsView) Stop() {
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if !closed && core != 0 {
			_ = win32.ComCall(core, vtblWV2Stop)
		}
	})
}

func (v *windowsView) Back() {
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if !closed && core != 0 {
			_ = win32.ComCall(core, vtblWV2GoBack)
		}
	})
}

func (v *windowsView) Forward() {
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if !closed && core != 0 {
			_ = win32.ComCall(core, vtblWV2GoForward)
		}
	})
}

func (v *windowsView) SetZoom(factor float64) {
	if factor <= 0 {
		factor = 1
	}
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		closed := v.closed
		v.mu.Unlock()
		if !closed && ctrl != 0 {
			_ = comCallPutZoomFactor(ctrl, factor)
		}
	})
}

func (v *windowsView) EvalJS(ctx context.Context, script string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	type evalRes struct {
		val string
		err error
	}
	resCh := make(chan evalRes, 1)

	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if closed || core == 0 {
			resCh <- evalRes{err: errors.New("webview: view closed")}
			return
		}
		sPtr, err := windows.UTF16PtrFromString(script)
		if err != nil {
			resCh <- evalRes{err: err}
			return
		}
		h := newWV2Handler2(iidWV2ExecuteScriptCompletedHandler, func(hr, jsonPtr uintptr) uintptr {
			if win32.HResultFailed(hr) {
				resCh <- evalRes{err: fmt.Errorf("webview: ExecuteScript failed: 0x%08x", uint32(hr))}
				return win32.SOK
			}
			raw := ""
			if jsonPtr != 0 {
				raw = windows.UTF16PtrToString((*uint16)(win32.Ptr(jsonPtr)))
			}
			// ExecuteScript returns JSON-encoded results; unwrap string literals cleanly.
			var s string
			if err := json.Unmarshal([]byte(raw), &s); err == nil {
				resCh <- evalRes{val: s}
				return win32.SOK
			}
			resCh <- evalRes{val: raw}
			return win32.SOK
		})
		defer win32.ComRelease(h)
		hr := win32.ComCall(core, vtblWV2ExecuteScript, uintptr(unsafe.Pointer(sPtr)), h)
		if win32.HResultFailed(hr) {
			resCh <- evalRes{err: fmt.Errorf("webview: ExecuteScript call failed: 0x%08x", uint32(hr))}
		}
	})

	timer := time.NewTimer(wv2EvalTimeout)
	defer timer.Stop()
	select {
	case r := <-resCh:
		return r.val, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		return "", errors.New("webview: ExecuteScript timed out")
	}
}

func (v *windowsView) Snapshot(ctx context.Context) (*image.RGBA, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	type capRes struct {
		data []byte
		err  error
	}
	resCh := make(chan capRes, 1)

	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if closed || core == 0 {
			resCh <- capRes{err: errors.New("webview: view closed")}
			return
		}
		stream := createMemStream(nil)
		if stream == 0 {
			resCh <- capRes{err: errors.New("webview: SHCreateMemStream failed")}
			return
		}
		h := newWV2Handler1(iidWV2CapturePreviewCompletedHandler, func(hr uintptr) uintptr {
			defer win32.ComRelease(stream)
			if win32.HResultFailed(hr) {
				resCh <- capRes{err: fmt.Errorf("webview: CapturePreview failed: 0x%08x", uint32(hr))}
				return win32.SOK
			}
			data, err := readAllFromIStream(stream)
			resCh <- capRes{data: data, err: err}
			return win32.SOK
		})
		defer win32.ComRelease(h)
		hr := win32.ComCall(core, vtblWV2CapturePreview, uintptr(wv2CaptureFormatPNG), stream, h)
		if win32.HResultFailed(hr) {
			win32.ComRelease(stream)
			resCh <- capRes{err: fmt.Errorf("webview: CapturePreview call failed: 0x%08x", uint32(hr))}
		}
	})

	timer := time.NewTimer(wv2CaptureTimeout)
	defer timer.Stop()
	var res capRes
	select {
	case res = <-resCh:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, errors.New("webview: CapturePreview timed out")
	}
	if res.err != nil {
		return nil, res.err
	}
	img, err := png.Decode(bytes.NewReader(res.data))
	if err != nil {
		return nil, fmt.Errorf("webview: decode CapturePreview PNG: %w", err)
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba, nil
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(x-b.Min.X, y-b.Min.Y, img.At(x, y))
		}
	}
	return out, nil
}

func (v *windowsView) OpenDevTools() {
	if !v.cfg.DevTools || v.cfg.Restricted {
		return
	}
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		core := v.core
		closed := v.closed
		v.mu.Unlock()
		if !closed && core != 0 {
			_ = win32.ComCall(core, vtblWV2OpenDevToolsWindow)
		}
	})
}

func (v *windowsView) Focus() {
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		closed := v.closed
		v.mu.Unlock()
		if !closed && ctrl != 0 {
			_ = win32.ComCall(ctrl, vtblControllerMoveFocus, uintptr(wv2MoveFocusProgrammatic))
		}
	})
}

func (v *windowsView) Blur() {
	v.mu.Lock()
	v.focused = false
	v.mu.Unlock()
	ggwd.RunOnMainThread(func() {
		v.syncUIAStateMain()
	})
}

func (v *windowsView) Texture() *ggfx.Image { return nil }

func (v *windowsView) Close() {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	v.closed = true
	v.visible = false
	v.focused = false
	hwnd := v.target.WindowHandle
	dcomp := v.dcomp
	visual := v.visual
	v.visual = 0
	v.dcomp = nil
	v.mu.Unlock()

	ggwd.RunOnMainThread(func() {
		if hwnd != 0 {
			a11ybridge.UnregisterWebViewUIAProvider(hwnd, v.id)
		}
		if v.compCtrl != 0 {
			_ = win32.ComCall(v.compCtrl, vtblCompPutRootVisualTarget, 0)
		}
		if dcomp != nil && visual != 0 {
			dcomp.RemoveUnderlayVisual(visual)
			_ = dcomp.CommitDComp()
		}
		if v.ctrl != 0 {
			_ = win32.ComCall(v.ctrl, vtblControllerClose)
		}
		v.releaseCOMLocked()
	})

	if v.envEntry != nil {
		v.envEntry.releaseViewRef()
	}
}

func (v *windowsView) releaseCOMLocked() {
	if v.uiaProvider != 0 {
		win32.ComRelease(v.uiaProvider)
		v.uiaProvider = 0
	}
	if v.core != 0 {
		win32.ComRelease(v.core)
		v.core = 0
	}
	if v.ctrl != 0 {
		win32.ComRelease(v.ctrl)
		v.ctrl = 0
	}
	if v.compCtrl2 != 0 {
		win32.ComRelease(v.compCtrl2)
		v.compCtrl2 = 0
	}
	if v.compCtrl != 0 {
		win32.ComRelease(v.compCtrl)
		v.compCtrl = 0
	}
}

// --- Windows DirectComposition Input & Accessibility Forwarding ---

// ForwardMouse forwards a mouse event (move, leave, down, up, double-click)
// in WebView-local physical coordinates via ICoreWebView2CompositionController::SendMouseInput.
func (v *windowsView) ForwardMouse(kind, virtualKeys, mouseData uint32, pt image.Point) error {
	var callErr error
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		comp := v.compCtrl
		closed := v.closed
		v.mu.Unlock()
		if closed || comp == 0 {
			callErr = errors.New("webview: view closed")
			return
		}
		hr := comCallSendMouseInput(comp, kind, virtualKeys, mouseData, win32Point{X: int32(pt.X), Y: int32(pt.Y)})
		if win32.HResultFailed(hr) {
			callErr = fmt.Errorf("webview: SendMouseInput failed: 0x%08x", uint32(hr))
		}
	})
	return callErr
}

// ForwardWheel forwards a vertical or horizontal mouse wheel event to WebView2.
func (v *windowsView) ForwardWheel(delta int32, horizontal bool, virtualKeys uint32, pt image.Point) error {
	kind := WV2MouseEventWheel
	if horizontal {
		kind = WV2MouseEventHorizontalWheel
	}
	return v.ForwardMouse(kind, virtualKeys, uint32(delta), pt)
}

// ForwardPointer forwards a touch or pen pointer event via
// ICoreWebView2Environment3::CreateCoreWebView2PointerInfo and
// ICoreWebView2CompositionController::SendPointerInput.
func (v *windowsView) ForwardPointer(info *WebView2PointerInfo) error {
	if info == nil {
		return errors.New("webview: nil pointer info")
	}
	var callErr error
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		comp := v.compCtrl
		closed := v.closed
		v.mu.Unlock()
		if closed || comp == 0 || v.envEntry == nil || v.envEntry.env3 == 0 {
			callErr = errors.New("webview: view closed")
			return
		}
		var pi uintptr
		hr := win32.ComCall(v.envEntry.env3, vtblEnv3CreatePointerInfo, uintptr(unsafe.Pointer(&pi)))
		if win32.HResultFailed(hr) || pi == 0 {
			callErr = fmt.Errorf("webview: CreateCoreWebView2PointerInfo failed: 0x%08x", uint32(hr))
			return
		}
		defer win32.ComRelease(pi)

		_ = win32.ComCall(pi, vtblPointerInfoPutPointerKind, uintptr(info.PointerKind))
		_ = win32.ComCall(pi, vtblPointerInfoPutPointerId, uintptr(info.PointerID))
		_ = win32.ComCall(pi, vtblPointerInfoPutFrameId, uintptr(info.FrameID))
		_ = win32.ComCall(pi, vtblPointerInfoPutPointerFlags, uintptr(info.PointerFlags))
		_ = comCallPointerPutPixelLocation(pi, win32Point{X: info.PixelX, Y: info.PixelY})
		_ = win32.ComCall(pi, vtblPointerInfoPutButtonChangeKind, uintptr(info.ButtonChangeKind))

		hr = win32.ComCall(comp, vtblCompSendPointerInput, uintptr(info.EventKind), pi)
		if win32.HResultFailed(hr) {
			callErr = fmt.Errorf("webview: SendPointerInput failed: 0x%08x", uint32(hr))
		}
	})
	return callErr
}

// NotifyWindowMoved notifies WebView2 that its parent window moved so popups,
// dropdown menus, and IME candidate windows stay aligned.
func (v *windowsView) NotifyWindowMoved() error {
	var callErr error
	ggwd.RunOnMainThread(func() {
		v.mu.Lock()
		ctrl := v.ctrl
		closed := v.closed
		v.mu.Unlock()
		if closed || ctrl == 0 {
			callErr = errors.New("webview: view closed")
			return
		}
		hr := win32.ComCall(ctrl, vtblControllerNotifyParentMoved)
		if win32.HResultFailed(hr) {
			callErr = fmt.Errorf("webview: NotifyParentWindowPositionChanged failed: 0x%08x", uint32(hr))
		}
		v.syncUIAStateMain()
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
	p := v.uiaProvider
	if p != 0 && !v.closed {
		win32.ComCall(p, 1) // AddRef
	} else {
		p = 0
	}
	v.mu.Unlock()
	return p
}

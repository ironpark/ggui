//go:build linux

package webview

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

// RunLinuxHelper executes the process-isolated Linux WPEPlatform 2.0 WebView
// helper process using the inherited Unix socketpair (GGUI_WEBVIEW_HELPER_FD).
// It locks the calling goroutine to the OS thread, runs the GLib main loop,
// serializes all WPE/GLib calls via g_idle_add_full, and exits immediately on
// parent socket EOF.
func RunLinuxHelper() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	libs, err := loadWPELibs()
	if err != nil {
		return err
	}
	conn, err := openInheritedIPCConn()
	if err != nil {
		return err
	}
	defer conn.Close()

	h := newWPEHelper(libs, conn)
	return h.run()
}

// Pinned static C callback trampolines (created once, never moved by GC).
type wpeTrampolineTable struct {
	idle           uintptr
	bufferRendered uintptr
	notifyURI      uintptr
	notifyTitle    uintptr
	notifyLoading  uintptr
	notifyProgress uintptr
	loadChanged    uintptr
	loadFailed     uintptr
	viewClose      uintptr
	viewCreate     uintptr
	authenticate   uintptr
	decidePolicy   uintptr
	evalFinished   uintptr
	schemeRequest  uintptr
}

var (
	wpeTrampOnce sync.Once
	wpeTramps    wpeTrampolineTable

	wpeActiveHelperMu sync.RWMutex
	wpeActiveHelper   *wpeHelper
)

func initWPETrampolines() wpeTrampolineTable {
	wpeTrampOnce.Do(func() {
		wpeTramps = wpeTrampolineTable{
			idle: purego.NewCallback(func(userData uintptr) int32 {
				if h := getActiveWPEHelper(); h != nil {
					h.runIdle(userData)
				}
				return gSourceRemove
			}),
			bufferRendered: purego.NewCallback(func(wpeView, wpeBuf, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onBufferRendered(userData, wpeView, wpeBuf)
				}
			}),
			notifyURI: purego.NewCallback(func(wv, pspec, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onNotifyURI(userData, wv)
				}
			}),
			notifyTitle: purego.NewCallback(func(wv, pspec, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onNotifyTitle(userData, wv)
				}
			}),
			notifyLoading: purego.NewCallback(func(wv, pspec, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onNotifyLoading(userData, wv)
				}
			}),
			notifyProgress: purego.NewCallback(func(wv, pspec, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onNotifyProgress(userData, wv)
				}
			}),
			loadChanged: purego.NewCallback(func(wv uintptr, loadEvent int32, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onLoadChanged(userData, wv)
				}
			}),
			loadFailed: purego.NewCallback(func(wv uintptr, loadEvent int32, failingURI *byte, gerr uintptr, userData uintptr) int32 {
				if h := getActiveWPEHelper(); h != nil {
					h.onLoadFailed(userData, goStringFromC(failingURI))
				}
				return 0
			}),
			viewClose: purego.NewCallback(func(wv, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onViewClosed(userData)
				}
			}),
			viewCreate: purego.NewCallback(func(wv, navAction, userData uintptr) uintptr {
				if h := getActiveWPEHelper(); h != nil {
					return h.onViewCreatePopup(userData, wv, navAction)
				}
				return 0
			}),
			authenticate: purego.NewCallback(func(wv, authReq, userData uintptr) int32 {
				if h := getActiveWPEHelper(); h != nil {
					return h.onAuthenticate(userData, authReq)
				}
				return 0
			}),
			decidePolicy: purego.NewCallback(func(wv, decision uintptr, decisionType int32, userData uintptr) int32 {
				if h := getActiveWPEHelper(); h != nil {
					return h.onDecidePolicy(userData, decision, decisionType)
				}
				return 0
			}),
			evalFinished: purego.NewCallback(func(sourceObj, asyncRes, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onEvalFinished(userData, sourceObj, asyncRes)
				}
			}),
			schemeRequest: purego.NewCallback(func(req, userData uintptr) {
				if h := getActiveWPEHelper(); h != nil {
					h.onSchemeRequest(userData, req)
				}
			}),
		}
	})
	return wpeTramps
}

func getActiveWPEHelper() *wpeHelper {
	wpeActiveHelperMu.RLock()
	h := wpeActiveHelper
	wpeActiveHelperMu.RUnlock()
	return h
}

type wpeHeldBuffer struct {
	wpeView uintptr
	wpeBuf  uintptr
	key     bufferKey
}

type wpeHelperView struct {
	viewID      uint64
	cfg         IPCCreateView
	webView     uintptr
	wpeView     uintptr
	netSession  uintptr
	webContext  uintptr
	settings    uintptr
	ucm         uintptr
	authFails   int
	width       int
	height      int
	scale       float64
	nextBufID   uint64
	bufPtrToID  map[uintptr]uint64
	bufIDToGen  map[uint64]uint64
	liveBuffers map[bufferKey]*wpeHeldBuffer
	lastSHM     []byte
	lastWidth   int
	lastHeight  int
	lastStride  int
	lastFormat  uint32
}

type wpeHelper struct {
	libs     *wpeLibs
	tramps   wpeTrampolineTable
	conn     *ipcConn
	loop     uintptr
	quitting atomic.Bool

	// Main-thread idle dispatch queue (handle table pinned in Go memory).
	idleMu     sync.Mutex
	idleNextID uintptr
	idleFuncs  map[uintptr]func()

	// All fields below are accessed exclusively on the locked GLib main thread.
	display       uintptr
	gpuInfo       IPCInitGPU
	preferSHM     bool
	views         map[uint64]*wpeHelperView
	nextPopupID   uint64
	pendingEval   map[uintptr]struct{ viewID, reqID uint64 }
	pendingScheme map[uint64]uintptr // reqID -> ref'd WebKitURISchemeRequest
	pendingNav    map[uint64]uintptr // reqID -> ref'd WebKitPolicyDecision
	nextReqID     uint64
}

func newWPEHelper(libs *wpeLibs, conn *ipcConn) *wpeHelper {
	return &wpeHelper{
		libs:          libs,
		tramps:        initWPETrampolines(),
		conn:          conn,
		idleFuncs:     make(map[uintptr]func()),
		views:         make(map[uint64]*wpeHelperView),
		nextPopupID:   1 << 32,
		pendingEval:   make(map[uintptr]struct{ viewID, reqID uint64 }),
		pendingScheme: make(map[uint64]uintptr),
		pendingNav:    make(map[uint64]uintptr),
	}
}

func (h *wpeHelper) run() error {
	wpeActiveHelperMu.Lock()
	wpeActiveHelper = h
	wpeActiveHelperMu.Unlock()
	defer func() {
		wpeActiveHelperMu.Lock()
		if wpeActiveHelper == h {
			wpeActiveHelper = nil
		}
		wpeActiveHelperMu.Unlock()
	}()

	ctx := h.libs.gMainContextDefault()
	h.loop = h.libs.gMainLoopNew(ctx, 0)
	defer func() {
		h.cleanupMainThread()
		if h.loop != 0 {
			h.libs.gMainLoopUnref(h.loop)
			h.loop = 0
		}
	}()

	readErrCh := make(chan error, 1)
	go func() {
		for {
			msg, fds, err := h.conn.Recv()
			if err != nil {
				// Parent exited (EOF) or socket broke: immediately terminate GLib loop.
				h.quit()
				readErrCh <- err
				return
			}
			m := msg
			f := fds
			h.postToMain(func() {
				h.handleRPC(m, f)
			})
		}
	}()

	h.libs.gMainLoopRun(h.loop)

	select {
	case err := <-readErrCh:
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	default:
		return nil
	}
}

func (h *wpeHelper) quit() {
	if h.quitting.Swap(true) {
		return
	}
	if h.loop != 0 {
		h.libs.gMainLoopQuit(h.loop)
	}
}

func (h *wpeHelper) postToMain(fn func()) {
	if h.quitting.Load() {
		return
	}
	h.idleMu.Lock()
	h.idleNextID++
	id := h.idleNextID
	h.idleFuncs[id] = fn
	h.idleMu.Unlock()

	h.libs.gIdleAddFull(gPriorityDefaultIdle, h.tramps.idle, id, 0)
}

func (h *wpeHelper) runIdle(id uintptr) {
	h.idleMu.Lock()
	fn := h.idleFuncs[id]
	delete(h.idleFuncs, id)
	h.idleMu.Unlock()
	if fn != nil {
		fn()
	}
}

func (h *wpeHelper) ensureDisplay() error {
	if h.display != 0 {
		return nil
	}
	// Match parent Vulkan DRM render node when available so hybrid-GPU laptops
	// allocate DMA-BUFs on the exact same GPU.
	if h.gpuInfo.Available && h.gpuInfo.RenderNode != "" {
		_ = os.Setenv("WPE_DRM_DEVICE", h.gpuInfo.RenderNode)
	}
	disp := h.libs.wpeDisplayHeadlessNew()
	if disp == 0 {
		return errors.New("webview/wpe: wpe_display_headless_new returned NULL")
	}
	var gerr uintptr
	if h.libs.wpeDisplayConnect(disp, &gerr) == 0 {
		if gerr != 0 {
			h.libs.gErrorFree(gerr)
		}
		h.libs.gObjectUnref(disp)
		return errors.New("webview/wpe: wpe_display_connect failed")
	}
	h.display = disp
	return nil
}

func (h *wpeHelper) sendEvent(method string, params any, fds []int) {
	msg, err := makeIPCMessage(method, 0, params)
	if err != nil {
		return
	}
	_ = h.conn.Send(msg, fds)
}

func (h *wpeHelper) handleRPC(msg IPCMessage, fds []int) {
	defer closeFDs(fds)

	switch msg.Method {
	case MethodInitGPU:
		p, err := decodeIPCParams[IPCInitGPU](msg)
		if err != nil {
			return
		}
		h.gpuInfo = p
		h.preferSHM = p.PreferSHM || !hasUsableDMABufModifiers(VulkanDRMInfo{
			Available: p.Available,
			Formats:   p.Formats,
			Modifiers: p.Modifiers,
		})
		_ = h.ensureDisplay()

	case MethodCreateView:
		p, err := decodeIPCParams[IPCCreateView](msg)
		if err != nil {
			return
		}
		if err := h.createView(p, 0); err != nil {
			h.sendEvent(EventError, IPCError{ViewID: p.ViewID, Message: err.Error()}, nil)
		}

	case MethodResize:
		p, err := decodeIPCParams[IPCResize](msg)
		if err != nil {
			return
		}
		if v := h.views[p.ViewID]; v != nil {
			v.width, v.height, v.scale = p.Width, p.Height, p.Scale
			if v.wpeView != 0 {
				if p.Scale > 0 && h.libs.wpeViewSetScale != nil {
					h.libs.wpeViewSetScale(v.wpeView, p.Scale)
				}
				if p.Width > 0 && p.Height > 0 {
					h.libs.wpeViewResized(v.wpeView, int32(p.Width), int32(p.Height))
				}
			}
		}

	case MethodSetVisible:
		p, err := decodeIPCParams[IPCSetVisible](msg)
		if err != nil {
			return
		}
		if v := h.views[p.ViewID]; v != nil && v.wpeView != 0 {
			if p.Visible && h.libs.wpeViewMap != nil {
				h.libs.wpeViewMap(v.wpeView)
			} else if !p.Visible && h.libs.wpeViewUnmap != nil {
				h.libs.wpeViewUnmap(v.wpeView)
			}
		}

	case MethodLoadURL:
		p, err := decodeIPCParams[IPCLoadURL](msg)
		if err != nil {
			return
		}
		if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
			if block, reason := shouldBlockNavigation(v.cfg.AllowFileURLs, v.cfg.BlockDirectLoopback, v.cfg.CustomSchemes, p.URL); block {
				h.sendEvent(EventError, IPCError{ViewID: v.viewID, Message: reason}, nil)
				return
			}
			uri := cStringBytes(p.URL)
			h.libs.webkitWebViewLoadURI(v.webView, &uri[0])
			runtime.KeepAlive(uri)
		}

	case MethodLoadHTML:
		p, err := decodeIPCParams[IPCLoadHTML](msg)
		if err != nil {
			return
		}
		if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
			html := cStringBytes(p.HTML)
			var basePtr *byte
			var base []byte
			if p.BaseURL != "" {
				base = cStringBytes(p.BaseURL)
				basePtr = &base[0]
			}
			h.libs.webkitWebViewLoadHTML(v.webView, &html[0], basePtr)
			runtime.KeepAlive(html)
			runtime.KeepAlive(base)
		}

	case MethodReload:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
				h.libs.webkitWebViewReload(v.webView)
			}
		}

	case MethodStop:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
				h.libs.webkitWebViewStopLoading(v.webView)
			}
		}

	case MethodBack:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
				h.libs.webkitWebViewGoBack(v.webView)
			}
		}

	case MethodForward:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
				h.libs.webkitWebViewGoForward(v.webView)
			}
		}

	case MethodSetZoom:
		if p, err := decodeIPCParams[IPCSetZoom](msg); err == nil && p.Factor > 0 {
			if v := h.views[p.ViewID]; v != nil && v.webView != 0 {
				h.libs.webkitWebViewSetZoomLevel(v.webView, p.Factor)
			}
		}

	case MethodEvalJS:
		if p, err := decodeIPCParams[IPCEvalJS](msg); err == nil {
			h.handleEvalJS(p)
		}

	case MethodSnapshot:
		if p, err := decodeIPCParams[IPCSnapshot](msg); err == nil {
			h.handleSnapshot(p)
		}

	case MethodOpenDevTools:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.webView != 0 && h.libs.webkitWebViewGetInspector != nil && h.libs.webkitWebInspectorShow != nil {
				if insp := h.libs.webkitWebViewGetInspector(v.webView); insp != 0 {
					h.libs.webkitWebInspectorShow(insp)
				}
			}
		}

	case MethodFocus:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.wpeView != 0 && h.libs.wpeViewFocusIn != nil {
				h.libs.wpeViewFocusIn(v.wpeView)
				h.sendEvent(EventFocus, IPCViewID{ViewID: v.viewID}, nil)
			}
		}

	case MethodBlur:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := h.views[p.ViewID]; v != nil && v.wpeView != 0 && h.libs.wpeViewFocusOut != nil {
				h.libs.wpeViewFocusOut(v.wpeView)
				h.sendEvent(EventBlur, IPCViewID{ViewID: v.viewID}, nil)
			}
		}

	case MethodInputPointer:
		if p, err := decodeIPCParams[IPCInputPointer](msg); err == nil {
			h.handleInputPointer(p)
		}

	case MethodInputWheel:
		if p, err := decodeIPCParams[IPCInputWheel](msg); err == nil {
			h.handleInputWheel(p)
		}

	case MethodInputKey:
		if p, err := decodeIPCParams[IPCInputKey](msg); err == nil {
			h.handleInputKey(p)
		}

	case MethodReleaseBuffer:
		if p, err := decodeIPCParams[IPCReleaseBuffer](msg); err == nil {
			h.handleReleaseBuffer(p)
		}

	case MethodSchemeResponse:
		if p, err := decodeIPCParams[IPCSchemeResponse](msg); err == nil {
			h.handleSchemeResponse(p)
		}

	case MethodNavCheckResponse:
		if p, err := decodeIPCParams[IPCNavCheckResponse](msg); err == nil {
			h.handleNavCheckResponse(p)
		}

	case MethodCloseView:
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			h.destroyView(p.ViewID)
		}
	}
}

func (h *wpeHelper) createView(cfg IPCCreateView, relatedWebView uintptr) error {
	if err := h.ensureDisplay(); err != nil {
		return err
	}

	// Build isolated WebKitNetworkSession with CUSTOM proxy settings BEFORE any load.
	var session uintptr
	if relatedWebView == 0 {
		if cfg.Ephemeral || cfg.DataDir == "" {
			session = h.libs.webkitNetSessionNewEphemeral()
		} else {
			dataDir, cacheDir := sanitizeStoreDirs(cfg.DataDir, cfg.StoreID)
			_ = os.MkdirAll(dataDir, 0o700)
			_ = os.MkdirAll(cacheDir, 0o700)
			dBytes := cStringBytes(dataDir)
			cBytes := cStringBytes(cacheDir)
			session = h.libs.webkitNetSessionNew(&dBytes[0], &cBytes[0])
			runtime.KeepAlive(dBytes)
			runtime.KeepAlive(cBytes)
		}
		if session == 0 {
			return errors.New("webview/wpe: failed to create WebKitNetworkSession")
		}
		if cfg.ProxyURL != "" {
			cleanProxy, _, _, err := parseProxyEndpoint(cfg.ProxyURL)
			if err != nil {
				h.libs.gObjectUnref(session)
				return err
			}
			proxyBytes := cStringBytes(cleanProxy)
			// Empty NULL-terminated ignore list so no host bypasses the configured proxy.
			ignoreList := [1]*byte{nil}
			proxySettings := h.libs.webkitNetProxySettingsNew(&proxyBytes[0], &ignoreList[0])
			runtime.KeepAlive(proxyBytes)
			runtime.KeepAlive(ignoreList)
			if proxySettings != 0 {
				h.libs.webkitNetSessionSetProxy(session, webkitNetworkProxyModeCustom, proxySettings)
				h.libs.webkitNetProxySettingsFree(proxySettings)
			}
		}
	}

	settings := h.libs.webkitSettingsNew()
	if cfg.UserAgent != "" {
		ua := cStringBytes(cfg.UserAgent)
		h.libs.webkitSettingsSetUserAgent(settings, &ua[0])
		runtime.KeepAlive(ua)
	}
	if cfg.DevTools {
		h.libs.webkitSettingsSetDevExtras(settings, 1)
	}
	if cfg.DisableWebRTC && h.libs.webkitSettingsSetEnableWebRTC != nil {
		h.libs.webkitSettingsSetEnableWebRTC(settings, 0)
	}

	ucm := h.libs.webkitUCMNew()
	if cfg.DisableWebRTC && ucm != 0 {
		src := cStringBytes(disableWebRTCUserScript)
		script := h.libs.webkitUserScriptNew(&src[0], webkitUserContentInjectAllFrames, webkitUserScriptInjectAtDocStart, 0, 0)
		runtime.KeepAlive(src)
		if script != 0 {
			h.libs.webkitUCMAddScript(ucm, script)
			h.libs.webkitUserScriptUnref(script)
		}
	}

	var webCtx uintptr
	if relatedWebView == 0 {
		webCtx = h.libs.webkitWebContextNew()
		for _, scheme := range cfg.CustomSchemes {
			sb := cStringBytes(scheme)
			h.libs.webkitWebContextRegisterScheme(webCtx, &sb[0], h.tramps.schemeRequest, uintptr(cfg.ViewID), 0)
			runtime.KeepAlive(sb)
		}
	}

	props := []gObjectProp{
		{name: "display", kind: gTypeObject, obj: h.display},
		{name: "settings", kind: gTypeObject, obj: settings},
		{name: "user-content-manager", kind: gTypeObject, obj: ucm},
	}
	if relatedWebView != 0 {
		props = append(props, gObjectProp{name: "related-view", kind: gTypeObject, obj: relatedWebView})
	} else {
		props = append(props,
			gObjectProp{name: "network-session", kind: gTypeObject, obj: session},
			gObjectProp{name: "web-context", kind: gTypeObject, obj: webCtx},
		)
	}

	wv := h.libs.newGObjectWithProps(h.libs.webkitWebViewGetType(), props)
	if wv == 0 {
		if session != 0 {
			h.libs.gObjectUnref(session)
		}
		if webCtx != 0 {
			h.libs.gObjectUnref(webCtx)
		}
		if settings != 0 {
			h.libs.gObjectUnref(settings)
		}
		if ucm != 0 {
			h.libs.gObjectUnref(ucm)
		}
		return errors.New("webview/wpe: g_object_new_with_properties(WebKitWebView) returned NULL")
	}

	wpeView := h.libs.webkitWebViewGetWPEView(wv)
	v := &wpeHelperView{
		viewID:      cfg.ViewID,
		cfg:         cfg,
		webView:     wv,
		wpeView:     wpeView,
		netSession:  session,
		webContext:  webCtx,
		settings:    settings,
		ucm:         ucm,
		scale:       1.0,
		bufPtrToID:  make(map[uintptr]uint64),
		bufIDToGen:  make(map[uint64]uint64),
		liveBuffers: make(map[bufferKey]*wpeHeldBuffer),
	}
	h.views[cfg.ViewID] = v

	connect := func(obj uintptr, sig string, cb uintptr) {
		if obj == 0 || cb == 0 {
			return
		}
		s := cStringBytes(sig)
		h.libs.gSignalConnectData(obj, &s[0], cb, uintptr(cfg.ViewID), 0, 0)
		runtime.KeepAlive(s)
	}

	connect(wpeView, "buffer-rendered", h.tramps.bufferRendered)
	connect(wv, "notify::uri", h.tramps.notifyURI)
	connect(wv, "notify::title", h.tramps.notifyTitle)
	connect(wv, "notify::is-loading", h.tramps.notifyLoading)
	connect(wv, "notify::estimated-load-progress", h.tramps.notifyProgress)
	connect(wv, "load-changed", h.tramps.loadChanged)
	connect(wv, "load-failed", h.tramps.loadFailed)
	connect(wv, "close", h.tramps.viewClose)
	connect(wv, "create", h.tramps.viewCreate)
	connect(wv, "authenticate", h.tramps.authenticate)
	connect(wv, "decide-policy", h.tramps.decidePolicy)

	if cfg.InitialURL != "" && relatedWebView == 0 {
		if block, reason := shouldBlockNavigation(cfg.AllowFileURLs, cfg.BlockDirectLoopback, cfg.CustomSchemes, cfg.InitialURL); block {
			h.sendEvent(EventError, IPCError{ViewID: cfg.ViewID, Message: reason}, nil)
		} else {
			u := cStringBytes(cfg.InitialURL)
			h.libs.webkitWebViewLoadURI(wv, &u[0])
			runtime.KeepAlive(u)
		}
	}
	return nil
}

func (h *wpeHelper) onBufferRendered(userData, wpeView, wpeBuf uintptr) {
	v := h.views[uint64(userData)]
	if v == nil || wpeBuf == 0 {
		if wpeView != 0 && wpeBuf != 0 {
			h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
			h.libs.wpeViewBufferReleased(wpeView, wpeBuf)
		}
		return
	}

	width := int(h.libs.wpeBufferGetWidth(wpeBuf))
	height := int(h.libs.wpeBufferGetHeight(wpeBuf))
	if width <= 0 || height <= 0 {
		h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
		h.libs.wpeViewBufferReleased(wpeView, wpeBuf)
		return
	}

	bufID, ok := v.bufPtrToID[wpeBuf]
	if !ok {
		v.nextBufID++
		bufID = v.nextBufID
		v.bufPtrToID[wpeBuf] = bufID
	}
	gen := v.bufIDToGen[bufID]
	if gen == 0 {
		gen = 1
		v.bufIDToGen[bufID] = gen
	}
	key := bufferKey{bufferID: bufID, gen: gen}

	isDMABuf := !h.preferSHM && h.libs.gTypeCheckInstanceIsA(wpeBuf, h.libs.wpeBufferDMABufGetType()) != 0
	if isDMABuf {
		if h.exportDMABuf(v, wpeView, wpeBuf, key, width, height) {
			return
		}
	}

	// SHM fallback path (WPEBufferSHM or wpe_buffer_import_to_pixels).
	if h.exportSHMBuf(v, wpeView, wpeBuf, key, width, height) {
		return
	}

	// Could not export either way: acknowledge and release immediately so WPE never stalls.
	h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
	h.libs.wpeViewBufferReleased(wpeView, wpeBuf)
}

func (h *wpeHelper) exportDMABuf(v *wpeHelperView, wpeView, wpeBuf uintptr, key bufferKey, width, height int) bool {
	nPlanes := int(h.libs.wpeBufferDMABufGetNPlanes(wpeBuf))
	if nPlanes <= 0 || nPlanes > maxIPCPlanes {
		return false
	}
	fourcc := h.libs.wpeBufferDMABufGetFormat(wpeBuf)
	modifier := h.libs.wpeBufferDMABufGetMod(wpeBuf)
	// ggfx v0.15.0 refuses DRM_FORMAT_MOD_INVALID (implicit modifiers) and any
	// modifier not advertised by host.QueryVulkanDRMInfo(); fall back to SHM.
	if !isDMABufModifierSupported(h.gpuInfo.Modifiers, fourcc, modifier) {
		return false
	}

	minRowBytes := uint64(width) * 4
	rawFDs := make([]int, nPlanes)
	planes := make([]IPCPlaneMeta, nPlanes)
	for i := range nPlanes {
		rawFD := int(h.libs.wpeBufferDMABufGetFD(wpeBuf, uint32(i)))
		if rawFD < 0 {
			return false
		}
		stride := h.libs.wpeBufferDMABufGetStride(wpeBuf, uint32(i))
		if i == 0 && uint64(stride) < minRowBytes {
			return false
		}
		if i > 0 {
			if stride == 0 {
				return false
			}
			// ggfx v0.15.0 refuses disjoint multi-object planes; fall back to SHM.
			same, err := sameOSFDObject(rawFDs[0], rawFD)
			if err != nil || !same {
				return false
			}
		}
		rawFDs[i] = rawFD
		planes[i] = IPCPlaneMeta{
			Stride:   stride,
			Offset:   h.libs.wpeBufferDMABufGetOffset(wpeBuf, uint32(i)),
			Modifier: modifier,
		}
	}

	sendFDs := make([]int, 0, nPlanes+1)
	defer func() {
		// Always close our dup'd copies once Send returns (or on any early exit).
		closeFDs(sendFDs)
	}()

	for _, rawFD := range rawFDs {
		dup, err := dupFD(rawFD)
		if err != nil {
			return false
		}
		sendFDs = append(sendFDs, dup)
	}

	// Export producer -> consumer read fence via DMA_BUF_IOCTL_EXPORT_SYNC_FILE
	// (falling back to poll(POLLIN) on kernels without sync_file export).
	hasSync := false
	if syncFD, ok := exportDMABufSyncFile(sendFDs[0]); ok {
		sendFDs = append(sendFDs, syncFD)
		hasSync = true
	}

	// Keep WPEBuffer alive until parent sends MethodReleaseBuffer(bufferID, gen).
	h.libs.gObjectRef(wpeBuf)
	v.liveBuffers[key] = &wpeHeldBuffer{
		wpeView: wpeView,
		wpeBuf:  wpeBuf,
		key:     key,
	}

	msg, err := makeIPCMessage(EventFrameDMABuf, 0, IPCFrameDMABuf{
		ViewID:      v.viewID,
		BufferID:    key.bufferID,
		Gen:         key.gen,
		Width:       width,
		Height:      height,
		FourCC:      fourcc,
		Planes:      planes,
		HasSyncFile: hasSync,
	})
	if err != nil || h.conn.Send(msg, sendFDs) != nil {
		delete(v.liveBuffers, key)
		h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
		h.libs.wpeViewBufferReleased(wpeView, wpeBuf)
		h.libs.gObjectUnref(wpeBuf)
		return true
	}

	h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
	return true
}

func (h *wpeHelper) exportSHMBuf(v *wpeHelperView, wpeView, wpeBuf uintptr, key bufferKey, width, height int) bool {
	var (
		src    []byte
		stride int
		format uint32 = DRMFormatARGB8888
		gbytes uintptr
	)

	if h.libs.wpeBufferSHMGetType != nil && h.libs.wpeBufferSHMGetData != nil &&
		h.libs.gTypeCheckInstanceIsA(wpeBuf, h.libs.wpeBufferSHMGetType()) != 0 {
		stride = int(h.libs.wpeBufferSHMGetStride(wpeBuf))
		if h.libs.wpeBufferSHMGetFormat != nil {
			format = h.libs.wpeBufferSHMGetFormat(wpeBuf)
		}
		if stride < width*4 {
			stride = width * 4
		}
		dataPtr := h.libs.wpeBufferSHMGetData(wpeBuf)
		if dataPtr == nil {
			return false
		}
		src = unsafe.Slice(dataPtr, stride*height)
	} else if h.libs.wpeBufferImportToPixels != nil {
		var gerr uintptr
		gbytes = h.libs.wpeBufferImportToPixels(wpeBuf, &gerr)
		if gerr != 0 {
			h.libs.gErrorFree(gerr)
		}
		if gbytes == 0 {
			return false
		}
		defer h.libs.gBytesUnref(gbytes)
		var size uintptr
		dataPtr := h.libs.gBytesGetData(gbytes, &size)
		if dataPtr == nil || int(size) < width*height*4 {
			return false
		}
		stride = int(size) / height
		src = unsafe.Slice(dataPtr, int(size))
	} else {
		return false
	}

	// Retain a CPU copy for fast Snapshot RPCs.
	if len(v.lastSHM) != len(src) {
		v.lastSHM = make([]byte, len(src))
	}
	copy(v.lastSHM, src)
	v.lastWidth, v.lastHeight, v.lastStride, v.lastFormat = width, height, stride, format

	fd, err := createSHMMemfd(src)
	if err != nil {
		return false
	}
	defer closeOSFD(fd)

	h.libs.gObjectRef(wpeBuf)
	v.liveBuffers[key] = &wpeHeldBuffer{
		wpeView: wpeView,
		wpeBuf:  wpeBuf,
		key:     key,
	}

	msg, err := makeIPCMessage(EventFrameSHM, 0, IPCFrameSHM{
		ViewID:   v.viewID,
		BufferID: key.bufferID,
		Gen:      key.gen,
		Width:    width,
		Height:   height,
		Stride:   stride,
		Format:   format,
		SHMSize:  int64(len(src)),
	})
	if err != nil || h.conn.Send(msg, []int{fd}) != nil {
		delete(v.liveBuffers, key)
		h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
		h.libs.wpeViewBufferReleased(wpeView, wpeBuf)
		h.libs.gObjectUnref(wpeBuf)
		return true
	}

	h.libs.wpeViewBufferRendered(wpeView, wpeBuf)
	return true
}

func (h *wpeHelper) handleReleaseBuffer(p IPCReleaseBuffer) {
	v := h.views[p.ViewID]
	if v == nil {
		return
	}
	key := bufferKey{bufferID: p.BufferID, gen: p.Gen}
	held := v.liveBuffers[key]
	if held == nil {
		return
	}
	delete(v.liveBuffers, key)
	// Bump generation so the next export of this buffer slot gets a fresh generation
	// once WPE reuses the backing buffer.
	v.bufIDToGen[p.BufferID] = p.Gen + 1
	h.libs.wpeViewBufferReleased(held.wpeView, held.wpeBuf)
	h.libs.gObjectUnref(held.wpeBuf)
}

func (h *wpeHelper) onNotifyURI(userData, wv uintptr) {
	v := h.views[uint64(userData)]
	if v == nil {
		return
	}
	h.sendEvent(EventURL, IPCURL{
		ViewID: v.viewID,
		URL:    goStringFromC(h.libs.webkitWebViewGetURI(wv)),
	}, nil)
}

func (h *wpeHelper) onNotifyTitle(userData, wv uintptr) {
	v := h.views[uint64(userData)]
	if v == nil {
		return
	}
	h.sendEvent(EventTitle, IPCTitle{
		ViewID: v.viewID,
		Title:  goStringFromC(h.libs.webkitWebViewGetTitle(wv)),
	}, nil)
}

func (h *wpeHelper) onNotifyLoading(userData, wv uintptr) {
	v := h.views[uint64(userData)]
	if v == nil {
		return
	}
	h.sendEvent(EventLoading, IPCLoading{
		ViewID:  v.viewID,
		Loading: h.libs.webkitWebViewIsLoading(wv) != 0,
	}, nil)
}

func (h *wpeHelper) onNotifyProgress(userData, wv uintptr) {
	v := h.views[uint64(userData)]
	if v == nil {
		return
	}
	h.sendEvent(EventProgress, IPCProgress{
		ViewID:   v.viewID,
		Progress: h.libs.webkitWebViewGetProgress(wv),
	}, nil)
}

func (h *wpeHelper) onLoadChanged(userData, wv uintptr) {
	v := h.views[uint64(userData)]
	if v == nil {
		return
	}
	h.sendEvent(EventNavState, IPCNavState{
		ViewID:  v.viewID,
		CanBack: h.libs.webkitWebViewCanGoBack(wv) != 0,
		CanFwd:  h.libs.webkitWebViewCanGoForward(wv) != 0,
	}, nil)
}

func (h *wpeHelper) onLoadFailed(userData uintptr, failingURI string) {
	v := h.views[uint64(userData)]
	if v == nil {
		return
	}
	h.sendEvent(EventError, IPCError{
		ViewID:  v.viewID,
		Message: fmt.Sprintf("load failed: %s", failingURI),
	}, nil)
}

func (h *wpeHelper) onViewClosed(userData uintptr) {
	viewID := uint64(userData)
	if h.views[viewID] == nil {
		return
	}
	h.sendEvent(EventClosed, IPCViewID{ViewID: viewID}, nil)
	h.destroyView(viewID)
}

func (h *wpeHelper) onViewCreatePopup(userData, parentWV, navAction uintptr) uintptr {
	parent := h.views[uint64(userData)]
	if parent == nil {
		return 0
	}
	var popupURL string
	if navAction != 0 {
		if req := h.libs.webkitNavActionGetRequest(navAction); req != 0 {
			popupURL = goStringFromC(h.libs.webkitURIRequestGetURI(req))
		}
	}
	if popupURL != "" {
		if block, _ := shouldBlockNavigation(parent.cfg.AllowFileURLs, parent.cfg.BlockDirectLoopback, parent.cfg.CustomSchemes, popupURL); block {
			return 0
		}
	}

	h.nextPopupID++
	childCfg := parent.cfg
	childCfg.ViewID = h.nextPopupID
	childCfg.InitialURL = popupURL
	if err := h.createView(childCfg, parentWV); err != nil {
		return 0
	}
	child := h.views[childCfg.ViewID]
	if child == nil {
		return 0
	}
	h.sendEvent(EventPopup, IPCPopup{
		ViewID:      parent.viewID,
		ChildViewID: child.viewID,
		URL:         popupURL,
	}, nil)
	return child.webView
}

func (h *wpeHelper) onAuthenticate(userData, authReq uintptr) int32 {
	v := h.views[uint64(userData)]
	if v == nil || authReq == 0 {
		return 0
	}
	isForProxy := h.libs.webkitAuthReqIsForProxy(authReq) != 0
	host := goStringFromC(h.libs.webkitAuthReqGetHost(authReq))
	port := int(h.libs.webkitAuthReqGetPort(authReq))

	if shouldRespondToProxyAuth(v.cfg.ProxyURL, v.cfg.ProxyUser, isForProxy, host, port, v.authFails) {
		v.authFails++
		uBytes := cStringBytes(v.cfg.ProxyUser)
		pBytes := cStringBytes(v.cfg.ProxyPass)
		cred := h.libs.webkitCredentialNew(&uBytes[0], &pBytes[0], webkitCredentialPersistenceForSession)
		runtime.KeepAlive(uBytes)
		runtime.KeepAlive(pBytes)
		if cred != 0 {
			h.libs.webkitAuthReqAuthenticate(authReq, cred)
			h.libs.webkitCredentialFree(cred)
			return 1
		}
	}

	// Never leak proxy credentials to origin 401 or mismatched hosts; cancel cleanly
	// so headless WPE never stalls waiting for an interactive dialog.
	h.libs.webkitAuthReqCancel(authReq)
	return 1
}

func (h *wpeHelper) onDecidePolicy(userData, decision uintptr, decisionType int32) int32 {
	v := h.views[uint64(userData)]
	if v == nil || decision == 0 {
		return 0
	}
	if decisionType != webkitPolicyDecisionTypeNavigationAction && decisionType != webkitPolicyDecisionTypeNewWindowAction {
		return 0
	}
	if h.libs.gTypeCheckInstanceIsA(decision, h.libs.webkitNavPolicyDecisionGetType()) == 0 {
		return 0
	}
	action := h.libs.webkitNavPolicyDecisionGetAct(decision)
	if action == 0 {
		return 0
	}
	req := h.libs.webkitNavActionGetRequest(action)
	if req == 0 {
		return 0
	}
	uri := goStringFromC(h.libs.webkitURIRequestGetURI(req))
	if block, reason := shouldBlockNavigation(v.cfg.AllowFileURLs, v.cfg.BlockDirectLoopback, v.cfg.CustomSchemes, uri); block {
		h.libs.webkitPolicyDecisionIgnore(decision)
		h.sendEvent(EventError, IPCError{ViewID: v.viewID, Message: reason}, nil)
		return 1
	}

	if v.cfg.HasNavCheck {
		h.nextReqID++
		reqID := h.nextReqID
		h.libs.gObjectRef(decision)
		h.pendingNav[reqID] = decision
		h.sendEvent(EventNavCheck, IPCNavCheck{
			ReqID:            reqID,
			ViewID:           v.viewID,
			URL:              uri,
			IsMainFrame:      true,
			IsExternalScheme: isExternalScheme(uri, v.cfg.CustomSchemes),
			IsPopup:          decisionType == webkitPolicyDecisionTypeNewWindowAction,
		}, nil)
		return 1
	}
	return 0
}

func (h *wpeHelper) handleNavCheckResponse(p IPCNavCheckResponse) {
	decision := h.pendingNav[p.ReqID]
	if decision == 0 {
		return
	}
	delete(h.pendingNav, p.ReqID)
	if p.Allow {
		h.libs.webkitPolicyDecisionUse(decision)
	} else {
		h.libs.webkitPolicyDecisionIgnore(decision)
	}
	h.libs.gObjectUnref(decision)
}

func (h *wpeHelper) handleEvalJS(p IPCEvalJS) {
	v := h.views[p.ViewID]
	if v == nil || v.webView == 0 {
		h.sendEvent(EventEvalResult, IPCEvalResult{ReqID: p.ReqID, ViewID: p.ViewID, Error: "view not found"}, nil)
		return
	}
	h.nextReqID++
	token := uintptr(h.nextReqID)
	h.pendingEval[token] = struct{ viewID, reqID uint64 }{viewID: p.ViewID, reqID: p.ReqID}

	sb := cStringBytes(p.Script)
	h.libs.webkitWebViewEvalJS(v.webView, &sb[0], int64(len(p.Script)), nil, nil, 0, h.tramps.evalFinished, token)
	runtime.KeepAlive(sb)
}

func (h *wpeHelper) onEvalFinished(userData, sourceObj, asyncRes uintptr) {
	meta, ok := h.pendingEval[userData]
	if !ok {
		return
	}
	delete(h.pendingEval, userData)

	var gerr uintptr
	val := h.libs.webkitWebViewEvalJSFinish(sourceObj, asyncRes, &gerr)
	if gerr != 0 {
		h.libs.gErrorFree(gerr)
		h.sendEvent(EventEvalResult, IPCEvalResult{
			ReqID:  meta.reqID,
			ViewID: meta.viewID,
			Error:  "javascript evaluation failed",
		}, nil)
		return
	}
	var out string
	if val != 0 {
		if h.libs.jscValueToString != nil {
			if cstr := h.libs.jscValueToString(val); cstr != nil {
				out = goStringFromC(cstr)
				h.libs.gFree(uintptr(unsafe.Pointer(cstr)))
			}
		}
		h.libs.gObjectUnref(val)
	}
	h.sendEvent(EventEvalResult, IPCEvalResult{
		ReqID:  meta.reqID,
		ViewID: meta.viewID,
		Result: out,
	}, nil)
}

func (h *wpeHelper) handleSnapshot(p IPCSnapshot) {
	v := h.views[p.ViewID]
	if v == nil || len(v.lastSHM) == 0 || v.lastWidth <= 0 || v.lastHeight <= 0 {
		h.sendEvent(EventSnapshotResult, IPCSnapshotResult{
			ReqID:  p.ReqID,
			ViewID: p.ViewID,
			Error:  "no rendered frame available for snapshot",
		}, nil)
		return
	}
	fd, err := createSHMMemfd(v.lastSHM)
	if err != nil {
		h.sendEvent(EventSnapshotResult, IPCSnapshotResult{
			ReqID:  p.ReqID,
			ViewID: p.ViewID,
			Error:  err.Error(),
		}, nil)
		return
	}
	defer closeOSFD(fd)

	h.sendEvent(EventSnapshotResult, IPCSnapshotResult{
		ReqID:   p.ReqID,
		ViewID:  p.ViewID,
		Width:   v.lastWidth,
		Height:  v.lastHeight,
		Stride:  v.lastStride,
		Format:  v.lastFormat,
		SHMSize: int64(len(v.lastSHM)),
	}, []int{fd})
}

func (h *wpeHelper) onSchemeRequest(userData, req uintptr) {
	v := h.views[uint64(userData)]
	if v == nil || req == 0 {
		return
	}
	h.nextReqID++
	reqID := h.nextReqID
	h.libs.gObjectRef(req)
	h.pendingScheme[reqID] = req

	method := http.MethodGet
	if h.libs.webkitSchemeReqGetHTTPMethod != nil {
		if m := goStringFromC(h.libs.webkitSchemeReqGetHTTPMethod(req)); m != "" {
			method = m
		}
	}
	h.sendEvent(EventSchemeRequest, IPCSchemeRequest{
		ReqID:  reqID,
		ViewID: v.viewID,
		Method: method,
		URL:    goStringFromC(h.libs.webkitSchemeReqGetURI(req)),
	}, nil)
}

func (h *wpeHelper) handleSchemeResponse(p IPCSchemeResponse) {
	req := h.pendingScheme[p.ReqID]
	if req == 0 {
		return
	}
	delete(h.pendingScheme, p.ReqID)
	defer h.libs.gObjectUnref(req)

	if p.Error != "" {
		dom := cStringBytes("ggui-webview-scheme")
		msg := cStringBytes(p.Error)
		quark := h.libs.gQuarkFromStatic(&dom[0])
		gerr := h.libs.gErrorNewLiteral(quark, 1, &msg[0])
		runtime.KeepAlive(dom)
		runtime.KeepAlive(msg)
		h.libs.webkitSchemeReqFinishError(req, gerr)
		h.libs.gErrorFree(gerr)
		return
	}

	var dataPtr *byte
	if len(p.Body) > 0 {
		dataPtr = &p.Body[0]
	}
	gbytes := h.libs.gBytesNew(dataPtr, uintptr(len(p.Body)))
	runtime.KeepAlive(p.Body)
	stream := h.libs.gMemoryInputStreamNewFromBytes(gbytes)
	h.libs.gBytesUnref(gbytes)

	resp := h.libs.webkitSchemeRespNew(stream, int64(len(p.Body)))
	h.libs.gObjectUnref(stream)

	status := p.Status
	if status <= 0 {
		status = http.StatusOK
	}
	reason := cStringBytes(http.StatusText(status))
	h.libs.webkitSchemeRespSetStatus(resp, uint32(status), &reason[0])
	runtime.KeepAlive(reason)

	ct := "application/octet-stream"
	for k, vals := range p.Headers {
		if len(vals) > 0 && (k == "Content-Type" || k == "content-type") {
			ct = vals[0]
			break
		}
	}
	ctBytes := cStringBytes(ct)
	h.libs.webkitSchemeRespSetContentType(resp, &ctBytes[0])
	runtime.KeepAlive(ctBytes)

	h.libs.webkitSchemeReqFinishWithResp(req, resp)
	h.libs.gObjectUnref(resp)
}

func (h *wpeHelper) handleInputPointer(p IPCInputPointer) {
	v := h.views[p.ViewID]
	if v == nil || v.wpeView == 0 || h.libs.wpeViewEvent == nil || h.libs.wpeEventUnref == nil {
		return
	}
	var ev uintptr
	switch p.Kind {
	case "move":
		if h.libs.wpeEventPointerMoveNew != nil {
			ev = h.libs.wpeEventPointerMoveNew(3 /* WPE_EVENT_POINTER_MOVE */, v.wpeView, 0, 0, p.Modifiers, p.X, p.Y, 0, 0)
		}
	case "down":
		if h.libs.wpeEventPointerButtonNew != nil {
			ev = h.libs.wpeEventPointerButtonNew(1 /* WPE_EVENT_POINTER_DOWN */, v.wpeView, 0, 0, p.Modifiers, p.Button, p.X, p.Y, 1)
		}
	case "up":
		if h.libs.wpeEventPointerButtonNew != nil {
			ev = h.libs.wpeEventPointerButtonNew(2 /* WPE_EVENT_POINTER_UP */, v.wpeView, 0, 0, p.Modifiers, p.Button, p.X, p.Y, 0)
		}
	}
	if ev != 0 {
		h.libs.wpeViewEvent(v.wpeView, ev)
		h.libs.wpeEventUnref(ev)
	}
}

func (h *wpeHelper) handleInputWheel(p IPCInputWheel) {
	v := h.views[p.ViewID]
	if v == nil || v.wpeView == 0 || h.libs.wpeViewEvent == nil || h.libs.wpeEventScrollNew == nil || h.libs.wpeEventUnref == nil {
		return
	}
	ev := h.libs.wpeEventScrollNew(v.wpeView, 0, 0, p.Modifiers, p.DeltaX, p.DeltaY, 1, 0, p.X, p.Y)
	if ev != 0 {
		h.libs.wpeViewEvent(v.wpeView, ev)
		h.libs.wpeEventUnref(ev)
	}
}

func (h *wpeHelper) handleInputKey(p IPCInputKey) {
	v := h.views[p.ViewID]
	if v == nil || v.wpeView == 0 || h.libs.wpeViewEvent == nil || h.libs.wpeEventKeyboardNew == nil || h.libs.wpeEventUnref == nil {
		return
	}
	kind := uint32(7) // WPE_EVENT_KEYBOARD_KEY_DOWN
	if p.Kind == "up" {
		kind = 8 // WPE_EVENT_KEYBOARD_KEY_UP
	}
	ev := h.libs.wpeEventKeyboardNew(kind, v.wpeView, 0, 0, p.Modifiers, p.KeyCode, p.KeyVal)
	if ev != 0 {
		h.libs.wpeViewEvent(v.wpeView, ev)
		h.libs.wpeEventUnref(ev)
	}
}

func (h *wpeHelper) destroyView(viewID uint64) {
	v := h.views[viewID]
	if v == nil {
		return
	}
	delete(h.views, viewID)

	for k, held := range v.liveBuffers {
		delete(v.liveBuffers, k)
		h.libs.wpeViewBufferReleased(held.wpeView, held.wpeBuf)
		h.libs.gObjectUnref(held.wpeBuf)
	}
	if v.webView != 0 {
		h.libs.gObjectUnref(v.webView)
		v.webView = 0
	}
	if v.netSession != 0 {
		h.libs.gObjectUnref(v.netSession)
		v.netSession = 0
	}
	if v.webContext != 0 {
		h.libs.gObjectUnref(v.webContext)
		v.webContext = 0
	}
	if v.settings != 0 {
		h.libs.gObjectUnref(v.settings)
		v.settings = 0
	}
	if v.ucm != 0 {
		h.libs.gObjectUnref(v.ucm)
		v.ucm = 0
	}
}

func (h *wpeHelper) cleanupMainThread() {
	for id := range h.views {
		h.destroyView(id)
	}
	for reqID, req := range h.pendingScheme {
		delete(h.pendingScheme, reqID)
		h.libs.gObjectUnref(req)
	}
	for reqID, dec := range h.pendingNav {
		delete(h.pendingNav, reqID)
		h.libs.gObjectUnref(dec)
	}
	if h.display != 0 {
		h.libs.gObjectUnref(h.display)
		h.display = 0
	}
}

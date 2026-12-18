//go:build darwin && !ios

package webview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd/native"
)

func init() {
	RegisterDefault(newDarwinDriver())
}

// darwinDriver implements Driver for macOS WKWebView underlay hosting (CGO_ENABLED=0).
type darwinDriver struct {
	rt *darwinRuntime
}

func newDarwinDriver() *darwinDriver {
	return &darwinDriver{rt: loadDarwinRuntime()}
}

func (d *darwinDriver) Available() bool {
	if native.CurrentPlatform() == native.PlatformRemote {
		return false
	}
	return d != nil && d.rt != nil && d.rt.available
}

func (d *darwinDriver) RenderMode() RenderMode {
	if !d.Available() {
		return RenderNone
	}
	return RenderUnderlay
}

// Class registration & object registries.
var (
	darwinClassesOnce sync.Once
	darwinClassesErr  error
	clsGguiClipView   objc.Class
	clsGguiWKWebView  objc.Class
	clsGguiWKDelegate objc.Class
	clsGguiSchemeHdlr objc.Class

	darwinRegMu     sync.RWMutex
	viewsByWebView  = map[objc.ID]*darwinView{}
	viewsByDelegate = map[objc.ID]*darwinView{}
	schemeHandlers  = map[objc.ID]*darwinSchemeHandler{}

	// Process-wide compiled WKContentRuleList cache for direct loopback blocking.
	ruleListMu        sync.Mutex
	ruleListCompiled  objc.ID
	ruleListCompiling bool
	ruleListFailed    error
	ruleListWaiters   []*darwinView
)

var kvoKeyPaths = []string{
	"URL",
	"title",
	"loading",
	"estimatedProgress",
	"canGoBack",
	"canGoForward",
}

// disableWebRTCScript is injected at DocumentStart into all frames (including
// about:blank and srcdoc iframes) when DisableWebRTC or Restricted is enabled,
// preventing non-proxied STUN/TURN UDP leaks.
const disableWebRTCScript = `(function() {
  'use strict';
  var blocked = function() {
    throw new DOMException('WebRTC is disabled in this browser profile', 'NotAllowedError');
  };
  var names = [
    'RTCPeerConnection',
    'webkitRTCPeerConnection',
    'mozRTCPeerConnection',
    'RTCDataChannel',
    'RTCSessionDescription',
    'RTCIceCandidate'
  ];
  for (var i = 0; i < names.length; i++) {
    try {
      Object.defineProperty(window, names[i], {
        value: blocked,
        writable: false,
        configurable: false
      });
    } catch (e) {}
  }
  try {
    if (navigator && navigator.mediaDevices) {
      Object.defineProperty(navigator.mediaDevices, 'getUserMedia', {
        value: function() { return Promise.reject(new DOMException('Media capture disabled', 'NotAllowedError')); },
        writable: false,
        configurable: false
      });
    }
  } catch (e) {}
})();`

func ensureDarwinClasses() error {
	darwinClassesOnce.Do(func() {
		r := loadDarwinRuntime()
		if !r.available {
			darwinClassesErr = ErrUnavailable
			return
		}

		// 1. GguiWebClipView: flipped NSView container with CALayer masksToBounds
		// so clipping a partially scrolled WebView never resizes/reflows the page.
		clsGguiClipView, darwinClassesErr = objc.RegisterClass(
			"GguiWebClipView",
			r.clsNSView,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selIsFlipped,
					Fn:  func(_ objc.ID, _ objc.SEL) bool { return true },
				},
				{
					Cmd: selDraggingEntered,
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) uint64 { return 0 },
				},
			},
		)
		if darwinClassesErr != nil {
			return
		}

		// 2. GguiWKWebView: WKWebView subclass intercepting registered ggui shortcuts
		// (Cmd chords via performKeyEquivalent:, non-Cmd/F12/Escape via keyDown:),
		// focus transitions, and blocking OS file drag-and-drop navigation.
		clsGguiWKWebView, darwinClassesErr = objc.RegisterClass(
			"GguiWKWebView",
			r.clsWKWebView,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selPerformKeyEquivalent,
					Fn: func(self objc.ID, sel objc.SEL, ev objc.ID) bool {
						if v := lookupViewByWebView(self); v != nil && v.tryInterceptKey(ev) {
							return true
						}
						ret, _, _ := purego.SyscallN(r.impWKPerformKeyEquivalent, uintptr(self), uintptr(sel), uintptr(ev))
						return byte(ret) != 0
					},
				},
				{
					Cmd: selKeyDown,
					Fn: func(self objc.ID, sel objc.SEL, ev objc.ID) {
						if v := lookupViewByWebView(self); v != nil && v.tryInterceptKey(ev) {
							return
						}
						purego.SyscallN(r.impWKKeyDown, uintptr(self), uintptr(sel), uintptr(ev))
					},
				},
				{
					Cmd: selBecomeFirstResponder,
					Fn: func(self objc.ID, sel objc.SEL) bool {
						ret, _, _ := purego.SyscallN(r.impWKBecomeFirstResponder, uintptr(self), uintptr(sel))
						ok := byte(ret) != 0
						if ok {
							if v := lookupViewByWebView(self); v != nil {
								v.emitFocus()
							}
						}
						return ok
					},
				},
				{
					Cmd: selResignFirstResponder,
					Fn: func(self objc.ID, sel objc.SEL) bool {
						ret, _, _ := purego.SyscallN(r.impWKResignFirstResponder, uintptr(self), uintptr(sel))
						ok := byte(ret) != 0
						if ok {
							if v := lookupViewByWebView(self); v != nil {
								v.emitBlur()
							}
						}
						return ok
					},
				},
				{
					Cmd: selDraggingEntered,
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) uint64 { return 0 },
				},
			},
		)
		if darwinClassesErr != nil {
			return
		}

		// 3. GguiWKDelegate: WKNavigationDelegate + WKUIDelegate + KVO observer.
		clsGguiWKDelegate, darwinClassesErr = objc.RegisterClass(
			"GguiWKDelegate",
			r.clsNSObject,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selObserveValueForKeyPath,
					Fn: func(self objc.ID, _ objc.SEL, keyPath, obj, _, _ objc.ID) {
						if v := lookupViewByDelegate(self); v != nil {
							v.onKVO(cocoa.GoString(keyPath), obj)
						}
					},
				},
				{
					Cmd: selDecidePolicyForNav,
					Fn: func(self objc.ID, _ objc.SEL, _, navAction objc.ID, decisionHandler objc.Block) {
						v := lookupViewByDelegate(self)
						if v == nil {
							callBlock(decisionHandler, uintptr(wkNavigationActionPolicyCancel))
							return
						}
						v.handleDecidePolicy(navAction, decisionHandler)
					},
				},
				{
					Cmd: selDidFailProvisionalNav,
					Fn: func(self objc.ID, _ objc.SEL, _, _, errID objc.ID) {
						if v := lookupViewByDelegate(self); v != nil {
							v.handleNavError(errID)
						}
					},
				},
				{
					Cmd: selDidFailNav,
					Fn: func(self objc.ID, _ objc.SEL, _, _, errID objc.ID) {
						if v := lookupViewByDelegate(self); v != nil {
							v.handleNavError(errID)
						}
					},
				},
				{
					Cmd: selDidReceiveAuthChallenge,
					Fn: func(self objc.ID, _ objc.SEL, _, challenge objc.ID, completionHandler objc.Block) {
						v := lookupViewByDelegate(self)
						if v == nil {
							callBlock(completionHandler, uintptr(nsURLSessionAuthChallengeCancelChallenge), 0)
							return
						}
						v.handleAuthChallenge(challenge, completionHandler)
					},
				},
				{
					Cmd: selCreateWebViewWithConfig,
					Fn: func(self objc.ID, _ objc.SEL, _, wkConfig, navAction, _ objc.ID) objc.ID {
						v := lookupViewByDelegate(self)
						if v == nil {
							return 0
						}
						return v.handleCreatePopup(wkConfig, navAction)
					},
				},
				{
					Cmd: selWebViewDidClose,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
						if v := lookupViewByDelegate(self); v != nil {
							v.emitClosed()
						}
					},
				},
				{
					Cmd: selRequestMediaPermission,
					Fn: func(self objc.ID, _ objc.SEL, _, _, _, _ objc.ID, decisionHandler objc.Block) {
						v := lookupViewByDelegate(self)
						if v == nil || v.cfg.DisableWebRTC || v.cfg.Restricted {
							callBlock(decisionHandler, uintptr(wkPermissionDecisionDeny))
							return
						}
						callBlock(decisionHandler, uintptr(wkPermissionDecisionPrompt))
					},
				},
			},
		)
		if darwinClassesErr != nil {
			return
		}

		// 4. GguiURLSchemeHandler: WKURLSchemeHandler bridge to Go http.Handler.
		clsGguiSchemeHdlr, darwinClassesErr = objc.RegisterClass(
			"GguiURLSchemeHandler",
			r.clsNSObject,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selStartURLSchemeTask,
					Fn: func(self objc.ID, _ objc.SEL, _, task objc.ID) {
						if h := lookupSchemeHandler(self); h != nil {
							h.startTask(task)
						}
					},
				},
				{
					Cmd: selStopURLSchemeTask,
					Fn: func(self objc.ID, _ objc.SEL, _, task objc.ID) {
						if h := lookupSchemeHandler(self); h != nil {
							h.stopTask(task)
						}
					},
				},
			},
		)
	})
	return darwinClassesErr
}

func lookupViewByWebView(id objc.ID) *darwinView {
	darwinRegMu.RLock()
	v := viewsByWebView[id]
	darwinRegMu.RUnlock()
	return v
}

func lookupViewByDelegate(id objc.ID) *darwinView {
	darwinRegMu.RLock()
	v := viewsByDelegate[id]
	darwinRegMu.RUnlock()
	return v
}

func lookupSchemeHandler(id objc.ID) *darwinSchemeHandler {
	darwinRegMu.RLock()
	h := schemeHandlers[id]
	darwinRegMu.RUnlock()
	return h
}

type pendingLoadKind uint8

const (
	pendingLoadNone pendingLoadKind = iota
	pendingLoadURL
	pendingLoadHTML
)

type pendingLoad struct {
	kind    pendingLoadKind
	rawURL  string
	html    string
	baseURL string
}

type darwinView struct {
	rt  *darwinRuntime
	cfg Config

	mu            sync.Mutex
	target        HostTarget
	cb            Callbacks
	closed        bool
	rulesPending  bool
	rulesFailed   bool
	queuedLoad    pendingLoad
	ucc           objc.ID // retained only while rulesPending
	clipView      objc.ID // retained GguiWebClipView
	webView       objc.ID // retained GguiWKWebView
	delegate      objc.ID // retained GguiWKDelegate
	schemeObjs    []*darwinSchemeHandler
	attachedSuper objc.ID
}

func (d *darwinDriver) Create(cfg Config, target HostTarget, cb Callbacks) (View, error) {
	if !d.Available() {
		return nil, ErrUnavailable
	}
	if err := ensureDarwinClasses(); err != nil {
		return nil, err
	}

	// Fail closed on macOS < 14 when per-view proxy or restricted isolation is required.
	needsProxy := cfg.ProxyURL != ""
	needsIsolation := cfg.Restricted || cfg.BlockDirectLoopback || needsProxy
	if needsProxy && !d.rt.supportsPerViewProxy {
		return nil, errors.New("webview: per-view proxy requires macOS 14 or newer")
	}
	if cfg.Restricted && !d.rt.supportsPerViewProxy {
		return nil, errors.New("webview: restricted browser profiles require macOS 14 or newer")
	}
	if !cfg.Ephemeral && cfg.StoreID != "" && needsIsolation && !d.rt.supportsDataStoreID {
		return nil, errors.New("webview: per-node persistent data stores require macOS 14 or newer")
	}

	var proxyHost, proxyPort string
	if needsProxy {
		var err error
		proxyHost, proxyPort, err = parseProxyHostPort(cfg.ProxyURL)
		if err != nil {
			return nil, err
		}
	}

	var (
		v         *darwinView
		createErr error
	)
	runOnMain(func() {
		v, createErr = d.createOnMain(cfg, target, cb, proxyHost, proxyPort)
	})
	if createErr != nil {
		return nil, createErr
	}
	return v, nil
}

func (d *darwinDriver) createOnMain(cfg Config, target HostTarget, cb Callbacks, proxyHost, proxyPort string) (*darwinView, error) {
	r := d.rt
	wkConfig := r.clsWKWebViewConfiguration.Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	defer wkConfig.Send(cocoa.SelRelease)

	// 1. Data store (ephemeral non-persistent vs UUIDv5-identified persistent store).
	var store objc.ID
	switch {
	case cfg.Ephemeral:
		store = r.clsWKWebsiteDataStore.Send(selNonPersistentDataStore)
	case cfg.StoreID != "" && r.supportsDataStoreID:
		uuidBytes := storeUUIDBytes(cfg.StoreID)
		nsUUID := r.clsNSUUID.Send(cocoa.SelAlloc).Send(selInitWithUUIDBytes, unsafe.Pointer(&uuidBytes[0]))
		store = r.clsWKWebsiteDataStore.Send(selDataStoreForIdentifier, nsUUID)
		nsUUID.Send(cocoa.SelRelease)
	default:
		store = r.clsWKWebsiteDataStore.Send(selDefaultDataStore)
	}
	if store == 0 {
		return nil, errors.New("webview: failed to obtain WKWebsiteDataStore")
	}

	// 2. Per-view HTTP CONNECT proxy via Network.framework (macOS 14+).
	if proxyHost != "" {
		if err := applyProxyConfig(r, store, proxyHost, proxyPort, cfg.ProxyUser, cfg.ProxyPass); err != nil {
			return nil, err
		}
	}
	wkConfig.Send(selSetWebsiteDataStore, store)

	// 3. Preferences: file URL access, DevTools, WebRTC hardening.
	prefs := wkConfig.Send(selPreferences)
	if prefs != 0 {
		setBoolKVC(r, prefs, "allowFileAccessFromFileURLs", cfg.AllowFileURLs)
		if cfg.DevTools {
			setBoolKVC(r, prefs, "developerExtrasEnabled", true)
		}
		if cfg.DisableWebRTC || cfg.Restricted {
			setBoolKVC(r, prefs, "peerConnectionEnabled", false)
		}
	}

	// 4. UserContentController: WebRTC DocumentStart script & loopback rule list.
	ucc := wkConfig.Send(selUserContentController)
	if (cfg.DisableWebRTC || cfg.Restricted) && ucc != 0 {
		script := r.clsWKUserScript.Send(cocoa.SelAlloc).Send(
			selInitUserScript,
			cocoa.String(disableWebRTCScript),
			wkUserScriptInjectionTimeAtDocumentStart,
			false, // allFrames = true (forMainFrameOnly = NO)
		)
		ucc.Send(selAddUserScript, script)
		script.Send(cocoa.SelRelease)
	}

	// 5. Custom URL schemes (e.g. mako-artifact://).
	var schemeObjs []*darwinSchemeHandler
	for rawScheme, handler := range cfg.CustomSchemes {
		if handler == nil {
			continue
		}
		scheme := strings.ToLower(strings.TrimSpace(rawScheme))
		if scheme == "" {
			continue
		}
		sh := newDarwinSchemeHandler(handler)
		wkConfig.Send(selSetURLSchemeHandler, sh.obj, cocoa.String(scheme))
		schemeObjs = append(schemeObjs, sh)
	}

	// 6. Construct view, clip container, delegate, KVO, and optional loopback rule list.
	needRules := cfg.BlockDirectLoopback || cfg.Restricted
	v, err := buildDarwinViewOnMain(r, cfg, target, cb, wkConfig, schemeObjs, needRules, ucc)
	if err != nil {
		for _, sh := range schemeObjs {
			sh.close()
		}
		return nil, err
	}

	if cfg.InitialURL != "" {
		v.loadURLOnMain(cfg.InitialURL)
	}
	return v, nil
}

func buildDarwinViewOnMain(
	r *darwinRuntime,
	cfg Config,
	target HostTarget,
	cb Callbacks,
	wkConfig objc.ID,
	schemeObjs []*darwinSchemeHandler,
	needRules bool,
	ucc objc.ID,
) (*darwinView, error) {
	zeroRect := cocoa.Rect{}
	clipView := objc.ID(clsGguiClipView).Send(cocoa.SelAlloc).Send(selInitWithFrame, zeroRect)
	if clipView == 0 {
		return nil, errors.New("webview: failed to allocate GguiWebClipView")
	}
	clipView.Send(selSetWantsLayer, true)
	if layer := clipView.Send(selLayer); layer != 0 {
		layer.Send(selSetMasksToBounds, true)
	}
	clipView.Send(selSetHidden, true)
	clipView.Send(selUnregisterDraggedTypes)

	webView := objc.ID(clsGguiWKWebView).Send(cocoa.SelAlloc).Send(selInitWithFrameConfig, zeroRect, wkConfig)
	if webView == 0 {
		clipView.Send(cocoa.SelRelease)
		return nil, errors.New("webview: failed to allocate GguiWKWebView")
	}
	webView.Send(selUnregisterDraggedTypes)
	if r.supportsInspectable {
		webView.Send(selSetInspectable, cfg.DevTools)
	}
	if cfg.UserAgent != "" {
		webView.Send(selSetCustomUserAgent, cocoa.String(cfg.UserAgent))
	}
	clipView.Send(selAddSubview, webView)

	delegate := objc.ID(clsGguiWKDelegate).Send(cocoa.SelAlloc).Send(cocoa.SelInit)

	v := &darwinView{
		rt:         r,
		cfg:        cfg,
		target:     target,
		cb:         cb,
		clipView:   clipView,
		webView:    webView,
		delegate:   delegate,
		schemeObjs: schemeObjs,
	}

	darwinRegMu.Lock()
	viewsByWebView[webView] = v
	viewsByDelegate[delegate] = v
	darwinRegMu.Unlock()

	webView.Send(selSetNavigationDelegate, delegate)
	webView.Send(selSetUIDelegate, delegate)
	for _, kp := range kvoKeyPaths {
		webView.Send(selAddObserverForKeyPath, delegate, cocoa.String(kp), nsKeyValueObservingOptionNew, uintptr(0))
	}

	if needRules && ucc != 0 {
		attachOrCompileLoopbackRuleList(r, v, ucc)
	}

	v.attachToTargetOnMain(target)
	return v, nil
}

var selInitWithFrame = objc.RegisterName("initWithFrame:")

func applyProxyConfig(r *darwinRuntime, store objc.ID, host, port, user, pass string) error {
	hBytes := cstr(host)
	pBytes := cstr(port)
	ep := r.nwEndpointCreateHost(&hBytes[0], &pBytes[0])
	runtime.KeepAlive(hBytes)
	runtime.KeepAlive(pBytes)
	if ep == 0 {
		return errors.New("webview: nw_endpoint_create_host failed")
	}
	defer r.nwRelease(ep)

	pc := r.nwProxyConfigCreateHTTP(ep, 0)
	if pc == 0 {
		return errors.New("webview: nw_proxy_config_create_http_connect failed")
	}
	defer r.nwRelease(pc)

	if user != "" || pass != "" {
		uBytes := cstr(user)
		pwBytes := cstr(pass)
		r.nwProxyConfigSetUserPass(pc, &uBytes[0], &pwBytes[0])
		runtime.KeepAlive(uBytes)
		runtime.KeepAlive(pwBytes)
	}
	r.nwProxyConfigSetFailover(pc, false)
	r.nwProxyConfigClearExcluded(pc)

	arr := cocoa.Array([]objc.ID{objc.ID(pc)})
	store.Send(selSetProxyConfigurations, arr)
	return nil
}

func setBoolKVC(r *darwinRuntime, obj objc.ID, key string, val bool) {
	num := r.clsNSNumber.Send(selNumberWithBool, val)
	obj.Send(selSetValueForKey, num, cocoa.String(key))
}

func attachOrCompileLoopbackRuleList(r *darwinRuntime, v *darwinView, ucc objc.ID) {
	ruleListMu.Lock()
	if ruleListCompiled != 0 {
		rl := ruleListCompiled
		ruleListMu.Unlock()
		ucc.Send(selAddContentRuleList, rl)
		return
	}
	if ruleListFailed != nil {
		err := ruleListFailed
		ruleListMu.Unlock()
		v.mu.Lock()
		v.rulesFailed = true
		v.mu.Unlock()
		v.emitError("content rule list failed: " + err.Error())
		return
	}
	v.mu.Lock()
	v.rulesPending = true
	v.ucc = ucc.Send(cocoa.SelRetain)
	v.mu.Unlock()
	ruleListWaiters = append(ruleListWaiters, v)
	startCompile := !ruleListCompiling
	ruleListCompiling = true
	ruleListMu.Unlock()

	if !startCompile {
		return
	}

	store := r.clsWKContentRuleListStore.Send(selDefaultRuleStore)
	if store == 0 {
		finishRuleListCompile(0, errors.New("WKContentRuleListStore unavailable"))
		return
	}
	jsonRules := loopbackBlockRuleListJSON()
	var blk objc.Block
	blk = objc.NewBlock(func(_ objc.Block, list objc.ID, errID objc.ID) {
		defer blk.Release()
		var err error
		if errID != 0 {
			err = errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))
		} else if list == 0 {
			err = errors.New("WKContentRuleList compilation returned nil")
		}
		finishRuleListCompile(list, err)
	})
	store.Send(selCompileContentRuleList, cocoa.String("ggui.block-direct-loopback.v1"), cocoa.String(jsonRules), blk)
}

func finishRuleListCompile(list objc.ID, err error) {
	ruleListMu.Lock()
	if err == nil && list != 0 {
		ruleListCompiled = list.Send(cocoa.SelRetain)
	} else if err != nil {
		ruleListFailed = err
	}
	ruleListCompiling = false
	waiters := ruleListWaiters
	ruleListWaiters = nil
	rl := ruleListCompiled
	ruleListMu.Unlock()

	for _, w := range waiters {
		w.onRuleListReady(rl, err)
	}
}

func (v *darwinView) onRuleListReady(rl objc.ID, err error) {
	v.mu.Lock()
	closed := v.closed
	ucc := v.ucc
	v.ucc = 0
	v.rulesPending = false
	if err != nil || rl == 0 {
		v.rulesFailed = true
	}
	queued := v.queuedLoad
	v.queuedLoad = pendingLoad{}
	v.mu.Unlock()

	if ucc != 0 {
		if !closed && rl != 0 {
			ucc.Send(selAddContentRuleList, rl)
		}
		ucc.Send(cocoa.SelRelease)
	}
	if closed {
		return
	}
	if err != nil || rl == 0 {
		msg := "failed to compile loopback content rule list"
		if err != nil {
			msg += ": " + err.Error()
		}
		v.emitError(msg)
		return
	}
	switch queued.kind {
	case pendingLoadURL:
		v.loadURLOnMain(queued.rawURL)
	case pendingLoadHTML:
		v.loadHTMLOnMain(queued.html, queued.baseURL)
	}
}

func (v *darwinView) attachToTargetOnMain(target HostTarget) {
	contentView := objc.ID(target.ContentView)
	renderView := objc.ID(target.RenderView)
	if contentView == 0 {
		return
	}
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	clipView := v.clipView
	prevSuper := v.attachedSuper
	v.attachedSuper = contentView
	v.mu.Unlock()

	if prevSuper != 0 && prevSuper != contentView {
		clipView.Send(selRemoveFromSuperview)
	}
	if renderView != 0 {
		contentView.Send(selAddSubviewPositioned, clipView, nsWindowBelow, renderView)
	} else {
		contentView.Send(selAddSubview, clipView)
	}
}

func (v *darwinView) SetBounds(bounds, clip image.Rectangle, _ float64) {
	runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		clipView := v.clipView
		webView := v.webView
		contentView := objc.ID(v.target.ContentView)
		v.mu.Unlock()

		if clipView == 0 || webView == 0 {
			return
		}
		var containerH float64
		if contentView != 0 {
			containerH = objc.Send[cocoa.Rect](contentView, cocoa.SelBounds).Size.H
		}
		if clip.Empty() {
			clip = bounds
		}
		clipOriginY := containerH - float64(clip.Max.Y)
		if contentView == 0 {
			clipOriginY = float64(clip.Min.Y)
		}
		clipFrame := cocoa.Rect{
			Origin: cocoa.Point{X: float64(clip.Min.X), Y: clipOriginY},
			Size:   cocoa.Size{W: float64(clip.Dx()), H: float64(clip.Dy())},
		}
		webFrame := cocoa.Rect{
			Origin: cocoa.Point{
				X: float64(bounds.Min.X - clip.Min.X),
				Y: float64(bounds.Min.Y - clip.Min.Y),
			},
			Size: cocoa.Size{W: float64(bounds.Dx()), H: float64(bounds.Dy())},
		}
		clipView.Send(selSetFrame, clipFrame)
		webView.Send(selSetFrame, webFrame)
	})
}

func (v *darwinView) SetVisible(visible bool) {
	runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		clipView := v.clipView
		v.mu.Unlock()
		if clipView != 0 {
			clipView.Send(selSetHidden, !visible)
		}
	})
}

func (v *darwinView) Reparent(target HostTarget, cb Callbacks) error {
	var err error
	runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			err = errors.New("webview: view closed")
			return
		}
		v.target = target
		v.cb = cb
		v.mu.Unlock()
		v.attachToTargetOnMain(target)
	})
	return err
}

func (v *darwinView) LoadURL(rawURL string) {
	runOnMain(func() { v.loadURLOnMain(rawURL) })
}

func (v *darwinView) loadURLOnMain(rawURL string) {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	if v.rulesFailed {
		v.mu.Unlock()
		return
	}
	if v.rulesPending {
		v.queuedLoad = pendingLoad{kind: pendingLoadURL, rawURL: rawURL}
		v.mu.Unlock()
		return
	}
	webView := v.webView
	v.mu.Unlock()

	if webView == 0 {
		return
	}
	nsURL := v.rt.clsNSURL.Send(selURLWithString, cocoa.String(rawURL))
	if nsURL == 0 {
		v.emitError("invalid URL: " + rawURL)
		return
	}
	req := v.rt.clsNSURLRequest.Send(selRequestWithURL, nsURL)
	webView.Send(selLoadRequest, req)
}

func (v *darwinView) LoadHTML(html, baseURL string) {
	runOnMain(func() { v.loadHTMLOnMain(html, baseURL) })
}

func (v *darwinView) loadHTMLOnMain(html, baseURL string) {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	if v.rulesFailed {
		v.mu.Unlock()
		return
	}
	if v.rulesPending {
		v.queuedLoad = pendingLoad{kind: pendingLoadHTML, html: html, baseURL: baseURL}
		v.mu.Unlock()
		return
	}
	webView := v.webView
	v.mu.Unlock()

	if webView == 0 {
		return
	}
	var nsBase objc.ID
	if baseURL != "" {
		nsBase = v.rt.clsNSURL.Send(selURLWithString, cocoa.String(baseURL))
	}
	webView.Send(selLoadHTMLStringBaseURL, cocoa.String(html), nsBase)
}

func (v *darwinView) Reload() {
	runOnMain(func() {
		if wv := v.liveWebView(); wv != 0 {
			wv.Send(selReload)
		}
	})
}

func (v *darwinView) Stop() {
	runOnMain(func() {
		if wv := v.liveWebView(); wv != 0 {
			wv.Send(selStopLoading)
		}
	})
}

func (v *darwinView) Back() {
	runOnMain(func() {
		if wv := v.liveWebView(); wv != 0 {
			wv.Send(selGoBack)
		}
	})
}

func (v *darwinView) Forward() {
	runOnMain(func() {
		if wv := v.liveWebView(); wv != 0 {
			wv.Send(selGoForward)
		}
	})
}

func (v *darwinView) SetZoom(factor float64) {
	if factor <= 0 {
		return
	}
	runOnMain(func() {
		if wv := v.liveWebView(); wv != 0 {
			wv.Send(selSetPageZoom, factor)
		}
	})
}

func (v *darwinView) EvalJS(ctx context.Context, script string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	type evalRes struct {
		val string
		err error
	}
	ch := make(chan evalRes, 1)
	var done atomic.Bool
	runOnMain(func() {
		wv := v.liveWebView()
		if wv == 0 {
			if done.CompareAndSwap(false, true) {
				ch <- evalRes{err: errors.New("webview: view closed")}
			}
			return
		}
		var blk objc.Block
		blk = objc.NewBlock(func(_ objc.Block, res objc.ID, errID objc.ID) {
			defer blk.Release()
			if !done.CompareAndSwap(false, true) {
				return
			}
			if errID != 0 {
				ch <- evalRes{err: errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))}
				return
			}
			ch <- evalRes{val: nsObjectToJSString(res)}
		})
		wv.Send(selEvaluateJavaScript, cocoa.String(script), blk)
	})
	select {
	case <-ctx.Done():
		done.Store(true)
		return "", ctx.Err()
	case r := <-ch:
		return r.val, r.err
	}
}

func (v *darwinView) Snapshot(ctx context.Context) (*image.RGBA, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	type snapRes struct {
		img *image.RGBA
		err error
	}
	ch := make(chan snapRes, 1)
	var done atomic.Bool
	runOnMain(func() {
		wv := v.liveWebView()
		if wv == 0 {
			if done.CompareAndSwap(false, true) {
				ch <- snapRes{err: errors.New("webview: view closed")}
			}
			return
		}
		var blk objc.Block
		blk = objc.NewBlock(func(_ objc.Block, nsImg objc.ID, errID objc.ID) {
			defer blk.Release()
			if !done.CompareAndSwap(false, true) {
				return
			}
			if errID != 0 {
				ch <- snapRes{err: errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))}
				return
			}
			rgba, err := nsImageToRGBA(nsImg)
			ch <- snapRes{img: rgba, err: err}
		})
		wv.Send(selTakeSnapshotWithConfig, uintptr(0), blk)
	})
	select {
	case <-ctx.Done():
		done.Store(true)
		return nil, ctx.Err()
	case r := <-ch:
		return r.img, r.err
	}
}

func (v *darwinView) OpenDevTools() {
	runOnMain(func() {
		wv := v.liveWebView()
		if wv == 0 {
			return
		}
		if v.rt.supportsInspectable {
			wv.Send(selSetInspectable, true)
		}
	})
}

func (v *darwinView) Focus() {
	runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		wv := v.webView
		win := objc.ID(v.target.WindowHandle)
		v.mu.Unlock()
		if wv == 0 {
			return
		}
		if win == 0 {
			win = wv.Send(cocoa.SelWindow)
		}
		if win != 0 {
			win.Send(selMakeFirstResponder, wv)
		}
	})
}

func (v *darwinView) Blur() {
	runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		wv := v.webView
		win := objc.ID(v.target.WindowHandle)
		renderView := objc.ID(v.target.RenderView)
		v.mu.Unlock()
		if wv == 0 {
			return
		}
		if win == 0 {
			win = wv.Send(cocoa.SelWindow)
		}
		if win != 0 && win.Send(selFirstResponder) == wv {
			if renderView != 0 {
				win.Send(selMakeFirstResponder, renderView)
			} else {
				win.Send(selMakeFirstResponder, uintptr(0))
			}
		}
	})
}

func (v *darwinView) Texture() *ggfx.Image { return nil }

func (v *darwinView) Close() {
	runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		v.closed = true
		clipView := v.clipView
		webView := v.webView
		delegate := v.delegate
		ucc := v.ucc
		schemes := v.schemeObjs
		v.clipView = 0
		v.webView = 0
		v.delegate = 0
		v.ucc = 0
		v.schemeObjs = nil
		v.attachedSuper = 0
		v.mu.Unlock()

		darwinRegMu.Lock()
		delete(viewsByWebView, webView)
		delete(viewsByDelegate, delegate)
		darwinRegMu.Unlock()

		for _, sh := range schemes {
			sh.close()
		}
		if ucc != 0 {
			ucc.Send(cocoa.SelRelease)
		}
		if webView != 0 {
			if delegate != 0 {
				for _, kp := range kvoKeyPaths {
					webView.Send(selRemoveObserverForKeyPath, delegate, cocoa.String(kp))
				}
			}
			webView.Send(selSetNavigationDelegate, uintptr(0))
			webView.Send(selSetUIDelegate, uintptr(0))
			webView.Send(selStopLoading)
			webView.Send(selRemoveFromSuperview)
			webView.Send(cocoa.SelRelease)
		}
		if clipView != 0 {
			clipView.Send(selRemoveFromSuperview)
			clipView.Send(cocoa.SelRelease)
		}
		if delegate != 0 {
			delegate.Send(cocoa.SelRelease)
		}
	})
}

func (v *darwinView) liveWebView() objc.ID {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return 0
	}
	return v.webView
}

func (v *darwinView) isClosed() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.closed
}

func (v *darwinView) snapshotCallbacks() (Callbacks, uint64, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.cb, v.target.Generation, !v.closed
}

// tryInterceptKey checks whether a Cocoa NSEvent arriving in performKeyEquivalent:
// or keyDown: matches a registered ggui shortcut and, if so, forwards it to ggui.
func (v *darwinView) tryInterceptKey(nsEvent objc.ID) bool {
	if nsEvent == 0 {
		return false
	}
	cb, gen, ok := v.snapshotCallbacks()
	if !ok || cb.ShouldInterceptKey == nil {
		return false
	}
	keyCode := objc.Send[uint16](nsEvent, selKeyCode)
	flags := objc.Send[uintptr](nsEvent, selModifierFlags)
	repeat := objc.Send[bool](nsEvent, selIsARepeat)

	key := translateCocoaKey(keyCode)
	if key == 0 {
		return false
	}
	ev := KeyEvent{
		Key:    key,
		Mods:   translateCocoaMods(flags),
		Repeat: repeat,
	}
	if !cb.ShouldInterceptKey(ev) {
		return false
	}
	if cb.OnKey != nil {
		cb.OnKey(gen, ev)
	}
	return true
}

func (v *darwinView) emitFocus() {
	cb, gen, ok := v.snapshotCallbacks()
	if ok && cb.OnFocus != nil {
		cb.OnFocus(gen)
	}
}

func (v *darwinView) emitBlur() {
	cb, gen, ok := v.snapshotCallbacks()
	if ok && cb.OnBlur != nil {
		cb.OnBlur(gen)
	}
}

func (v *darwinView) emitClosed() {
	cb, gen, ok := v.snapshotCallbacks()
	if ok && cb.OnClosed != nil {
		cb.OnClosed(gen)
	}
}

func (v *darwinView) emitError(msg string) {
	cb, gen, ok := v.snapshotCallbacks()
	if ok && cb.OnError != nil {
		cb.OnError(gen, msg)
	}
}

func (v *darwinView) onKVO(keyPath string, obj objc.ID) {
	if obj == 0 {
		return
	}
	cb, gen, ok := v.snapshotCallbacks()
	if !ok {
		return
	}
	switch keyPath {
	case "URL":
		if cb.OnURL != nil {
			u := obj.Send(selURL)
			raw := ""
			if u != 0 {
				raw = cocoa.GoString(u.Send(selAbsoluteString))
			}
			cb.OnURL(gen, raw)
		}
	case "title":
		if cb.OnTitle != nil {
			cb.OnTitle(gen, cocoa.GoString(obj.Send(selTitle)))
		}
	case "loading":
		if cb.OnLoading != nil {
			cb.OnLoading(gen, objc.Send[bool](obj, selIsLoading))
		}
	case "estimatedProgress":
		if cb.OnProgress != nil {
			cb.OnProgress(gen, objc.Send[float64](obj, selEstimatedProgress))
		}
	case "canGoBack", "canGoForward":
		if cb.OnNavState != nil {
			back := objc.Send[bool](obj, selCanGoBack)
			fwd := objc.Send[bool](obj, selCanGoForward)
			cb.OnNavState(gen, back, fwd)
		}
	}
}

func (v *darwinView) handleDecidePolicy(navAction objc.ID, decisionHandler objc.Block) {
	cb, gen, ok := v.snapshotCallbacks()
	if !ok || navAction == 0 {
		callBlock(decisionHandler, uintptr(wkNavigationActionPolicyCancel))
		return
	}
	req := navAction.Send(selRequest)
	rawURL := ""
	if req != 0 {
		if u := req.Send(selURL); u != 0 {
			rawURL = cocoa.GoString(u.Send(selAbsoluteString))
		}
	}
	targetFrame := navAction.Send(selTargetFrame)
	isPopup := targetFrame == 0
	isMainFrame := isPopup || objc.Send[bool](targetFrame, selIsMainFrame)
	extScheme := isExternalScheme(rawURL, v.cfg.CustomSchemes)

	cancelNav := func(errMsg string) {
		callBlock(decisionHandler, uintptr(wkNavigationActionPolicyCancel))
		// Gate 0A finding #2: cancelling a direct load() in decidePolicyFor does
		// NOT invoke didFailProvisionalNavigation, so settle loading/error immediately.
		if isMainFrame {
			if cb.OnLoading != nil {
				cb.OnLoading(gen, false)
			}
			if errMsg != "" && cb.OnError != nil {
				cb.OnError(gen, errMsg)
			}
		}
	}

	if (v.cfg.BlockDirectLoopback || v.cfg.Restricted) && isDirectLoopbackURL(rawURL) {
		cancelNav("blocked direct loopback navigation: " + hostFromURL(rawURL))
		return
	}
	if !v.cfg.AllowFileURLs && isFileScheme(rawURL) {
		cancelNav("file URLs are disabled in this browser profile")
		return
	}
	if v.cfg.CheckNavigate != nil {
		allowed := v.cfg.CheckNavigate(NavigationRequest{
			URL:              rawURL,
			IsMainFrame:      isMainFrame,
			IsExternalScheme: extScheme,
			IsPopup:          isPopup,
		})
		if !allowed {
			cancelNav("")
			return
		}
	}
	callBlock(decisionHandler, uintptr(wkNavigationActionPolicyAllow))
}

func (v *darwinView) handleNavError(errID objc.ID) {
	if errID == 0 {
		return
	}
	if objc.Send[int64](errID, selCode) == nsURLErrorCancelled {
		return
	}
	cb, gen, ok := v.snapshotCallbacks()
	if !ok {
		return
	}
	if cb.OnLoading != nil {
		cb.OnLoading(gen, false)
	}
	if cb.OnError != nil {
		cb.OnError(gen, cocoa.GoString(errID.Send(selLocalizedDescription)))
	}
}

func (v *darwinView) handleAuthChallenge(challenge objc.ID, completionHandler objc.Block) {
	if challenge == 0 {
		callBlock(completionHandler, uintptr(nsURLSessionAuthChallengePerformDefaultHandling), 0)
		return
	}
	space := challenge.Send(selProtectionSpace)
	if space == 0 {
		callBlock(completionHandler, uintptr(nsURLSessionAuthChallengePerformDefaultHandling), 0)
		return
	}
	method := cocoa.GoString(space.Send(selAuthenticationMethod))
	// Non-TLS challenges (including HTTPBasic/Proxy 407) MUST use default handling
	// so WKWebsiteDataStore.proxyConfigurations answers 407 automatically and
	// origin 401 never receives proxy credentials.
	if method != "NSURLAuthenticationMethodServerTrust" || v.cfg.CheckCertError == nil {
		callBlock(completionHandler, uintptr(nsURLSessionAuthChallengePerformDefaultHandling), 0)
		return
	}

	serverTrust := space.Send(selServerTrust)
	if serverTrust == 0 || v.rt.secTrustEvaluateWithError == nil {
		callBlock(completionHandler, uintptr(nsURLSessionAuthChallengePerformDefaultHandling), 0)
		return
	}
	var cfErr uintptr
	if v.rt.secTrustEvaluateWithError(uintptr(serverTrust), &cfErr) {
		if cfErr != 0 && v.rt.cfRelease != nil {
			v.rt.cfRelease(cfErr)
		}
		callBlock(completionHandler, uintptr(nsURLSessionAuthChallengePerformDefaultHandling), 0)
		return
	}
	errMsg := "untrusted TLS certificate"
	if cfErr != 0 {
		if desc := cocoa.GoString(objc.ID(cfErr).Send(selLocalizedDescription)); desc != "" {
			errMsg = desc
		}
		if v.rt.cfRelease != nil {
			v.rt.cfRelease(cfErr)
		}
	}
	host := cocoa.GoString(space.Send(selHost))
	checkCert := v.cfg.CheckCertError

	// Retain challenge and copy completionHandler before leaving the main thread.
	challenge.Send(cocoa.SelRetain)
	copiedHandler := completionHandler.Copy()
	go func() {
		allow := checkCert(host, errMsg)
		dispatchAsyncMain(func() {
			defer copiedHandler.Release()
			defer challenge.Send(cocoa.SelRelease)
			if allow && !v.isClosed() {
				cred := v.rt.clsNSURLCredential.Send(selCredentialForTrust, serverTrust)
				callBlock(copiedHandler, uintptr(nsURLSessionAuthChallengeUseCredential), uintptr(cred))
			} else {
				callBlock(copiedHandler, uintptr(nsURLSessionAuthChallengeCancelChallenge), 0)
			}
		})
	}()
}

func (v *darwinView) handleCreatePopup(wkConfig, navAction objc.ID) objc.ID {
	cb, gen, ok := v.snapshotCallbacks()
	if !ok || wkConfig == 0 || cb.OnPopup == nil {
		return 0
	}
	rawURL := ""
	if navAction != 0 {
		if req := navAction.Send(selRequest); req != 0 {
			if u := req.Send(selURL); u != 0 {
				rawURL = cocoa.GoString(u.Send(selAbsoluteString))
			}
		}
	}
	if (v.cfg.BlockDirectLoopback || v.cfg.Restricted) && isDirectLoopbackURL(rawURL) {
		return 0
	}
	if !v.cfg.AllowFileURLs && isFileScheme(rawURL) {
		return 0
	}

	// Preserve WebKit's supplied configuration (opener relationship, store, proxy,
	// content rule list, and user scripts) without re-allocating a new config.
	childTarget := HostTarget{Platform: v.target.Platform, Scale: v.target.Scale}
	child, err := buildDarwinViewOnMain(v.rt, v.cfg, childTarget, Callbacks{}, wkConfig, nil, false, 0)
	if err != nil {
		return 0
	}
	cb.OnPopup(gen, child, rawURL)
	if child.isClosed() {
		return 0
	}
	return child.liveWebView()
}

// darwinSchemeHandler bridges a Go http.Handler to WKURLSchemeHandler safely off
// the main thread while honoring stopURLSchemeTask cancellation.
type darwinSchemeHandler struct {
	handler http.Handler
	obj     objc.ID

	mu     sync.Mutex
	closed bool
	tasks  map[objc.ID]context.CancelFunc
}

func newDarwinSchemeHandler(h http.Handler) *darwinSchemeHandler {
	obj := objc.ID(clsGguiSchemeHdlr).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	sh := &darwinSchemeHandler{
		handler: h,
		obj:     obj,
		tasks:   make(map[objc.ID]context.CancelFunc),
	}
	darwinRegMu.Lock()
	schemeHandlers[obj] = sh
	darwinRegMu.Unlock()
	return sh
}

func (sh *darwinSchemeHandler) close() {
	sh.mu.Lock()
	if sh.closed {
		sh.mu.Unlock()
		return
	}
	sh.closed = true
	cancels := make([]context.CancelFunc, 0, len(sh.tasks))
	for _, cancel := range sh.tasks {
		cancels = append(cancels, cancel)
	}
	clear(sh.tasks)
	obj := sh.obj
	sh.obj = 0
	sh.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
	darwinRegMu.Lock()
	delete(schemeHandlers, obj)
	darwinRegMu.Unlock()
	if obj != 0 {
		obj.Send(cocoa.SelRelease)
	}
}

func (sh *darwinSchemeHandler) startTask(task objc.ID) {
	if task == 0 {
		return
	}
	nsReq := task.Send(selRequest)
	if nsReq == 0 {
		return
	}
	nsURL := nsReq.Send(selURL)
	rawURL := ""
	if nsURL != 0 {
		rawURL = cocoa.GoString(nsURL.Send(selAbsoluteString))
	}
	method := cocoa.GoString(nsReq.Send(selHTTPMethod))
	if method == "" {
		method = http.MethodGet
	}
	bodyBytes := goBytesFromNSData(nsReq.Send(selHTTPBody))

	hdr := make(http.Header)
	if fields := nsReq.Send(selAllHTTPHeaderFields); fields != 0 {
		keys := fields.Send(selAllKeys)
		for k := range cocoa.Objects(keys) {
			ks := cocoa.GoString(k)
			vs := cocoa.GoString(fields.Send(selObjectForKey, k))
			if ks != "" {
				hdr.Add(ks, vs)
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	sh.mu.Lock()
	if sh.closed {
		sh.mu.Unlock()
		cancel()
		return
	}
	sh.tasks[task] = cancel
	sh.mu.Unlock()

	// Retain task and nsURL until the completion callback finishes on the main thread.
	task.Send(cocoa.SelRetain)
	if nsURL != 0 {
		nsURL.Send(cocoa.SelRetain)
	}

	go func() {
		defer cancel()
		status := http.StatusOK
		respHdr := make(http.Header)
		var respBody bytes.Buffer
		var serveErr error

		u, parseErr := url.Parse(rawURL)
		if parseErr != nil {
			serveErr = parseErr
		} else {
			req := (&http.Request{
				Method:        method,
				URL:           u,
				Proto:         "HTTP/1.1",
				ProtoMajor:    1,
				ProtoMinor:    1,
				Header:        hdr,
				Body:          io.NopCloser(bytes.NewReader(bodyBytes)),
				ContentLength: int64(len(bodyBytes)),
				Host:          u.Host,
				RequestURI:    u.RequestURI(),
			}).WithContext(ctx)

			rw := &schemeResponseWriter{header: respHdr, buf: &respBody}
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						serveErr = fmt.Errorf("custom scheme handler panic: %v", rec)
					}
				}()
				sh.handler.ServeHTTP(rw, req)
			}()
			if rw.status != 0 {
				status = rw.status
			}
		}

		dispatchAsyncMain(func() {
			defer func() {
				if nsURL != 0 {
					nsURL.Send(cocoa.SelRelease)
				}
				task.Send(cocoa.SelRelease)
			}()

			sh.mu.Lock()
			_, active := sh.tasks[task]
			delete(sh.tasks, task)
			sh.mu.Unlock()
			if !active {
				return
			}

			r := loadDarwinRuntime()
			if serveErr != nil {
				nsErr := r.clsNSError.Send(selErrorWithDomainCodeUserInfo, cocoa.String("ggui.webview.scheme"), int64(-1), uintptr(0))
				task.Send(selDidFailWithError, nsErr)
				return
			}

			var keys, vals []objc.ID
			for k, vs := range respHdr {
				if len(vs) == 0 {
					continue
				}
				keys = append(keys, cocoa.String(k))
				vals = append(vals, cocoa.String(strings.Join(vs, ", ")))
			}
			var headerDict objc.ID
			if len(keys) > 0 {
				headerDict = r.clsNSDictionary.Send(
					selDictionaryWithObjectsForKeys,
					unsafe.Pointer(&vals[0]),
					unsafe.Pointer(&keys[0]),
					uint(len(keys)),
				)
				runtime.KeepAlive(keys)
				runtime.KeepAlive(vals)
			}

			resp := r.clsNSHTTPURLResponse.Send(cocoa.SelAlloc).Send(
				selInitHTTPResponse,
				nsURL,
				int64(status),
				cocoa.String("HTTP/1.1"),
				headerDict,
			)
			task.Send(selDidReceiveResponse, resp)
			resp.Send(cocoa.SelRelease)

			if respBody.Len() > 0 {
				task.Send(selDidReceiveData, nsDataFromBytes(respBody.Bytes()))
			}
			task.Send(selDidFinish)
		})
	}()
}

func (sh *darwinSchemeHandler) stopTask(task objc.ID) {
	sh.mu.Lock()
	cancel, ok := sh.tasks[task]
	delete(sh.tasks, task)
	sh.mu.Unlock()
	if ok && cancel != nil {
		cancel()
	}
}

type schemeResponseWriter struct {
	header http.Header
	buf    *bytes.Buffer
	status int
}

func (w *schemeResponseWriter) Header() http.Header  { return w.header }
func (w *schemeResponseWriter) WriteHeader(code int) { w.status = code }
func (w *schemeResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.buf.Write(p)
}

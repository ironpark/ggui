//go:build darwin && !ios

package webview

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ggstaxx/ggfx"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

func init() {
	// Register only: WebKit and the other frameworks load on the first
	// Available or Create, not in every macOS ggui process that never shows
	// a WebView.
	RegisterDefault(&darwinDriver{})
}

// darwinDriver implements Driver for macOS WKWebView underlay hosting (CGO_ENABLED=0).
type darwinDriver struct{}

func (d *darwinDriver) Available() bool {
	if native.CurrentPlatform() == native.PlatformRemote {
		return false
	}
	return loadDarwinRuntime().available
}

func (d *darwinDriver) RenderMode() RenderMode {
	if !d.Available() {
		return RenderNone
	}
	return RenderUnderlay
}

const (
	// NSAutoresizingMaskOptions: the bottom margin stretches, so a view in
	// an unflipped container keeps its distance from the container's top.
	nsViewMinYMargin uint64 = 1 << 3
	// NSEventType.
	nsEventTypeKeyDown uint64 = 10
	// crashRetryWindow: a web content process that dies again this soon
	// after the reload that followed its last death is not reloaded again.
	crashRetryWindow = 10 * time.Second
)

var (
	selType                          = objc.RegisterName("type")
	selCharactersIgnoringModifiers   = objc.RegisterName("charactersIgnoringModifiers")
	selHasMarkedText                 = objc.RegisterName("hasMarkedText")
	selIsDescendantOf                = objc.RegisterName("isDescendantOf:")
	selSendActionToFrom              = objc.RegisterName("sendAction:to:from:")
	selTryToPerformWith              = objc.RegisterName("tryToPerform:with:")
	selSetAutoresizingMask           = objc.RegisterName("setAutoresizingMask:")
	selHandlesURLScheme              = objc.RegisterName("handlesURLScheme:")
	selWebContentProcessDidTerminate = objc.RegisterName("webViewWebContentProcessDidTerminate:")
	selDictionaryWithObjectForKey    = objc.RegisterName("dictionaryWithObject:forKey:")
	selPrivateInspector              = objc.RegisterName("_inspector")
	selShow                          = objc.RegisterName("show")
	selInitWithFrame                 = objc.RegisterName("initWithFrame:")
	selSuperview                     = objc.RegisterName("superview")
	clsNSViewForChecks               = objc.ID(objc.GetClass("NSView"))
)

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

	// Process-wide compiled WKContentRuleLists for direct loopback blocking,
	// one per policy: [0] without a proxy, [1] behind one.
	ruleListMu sync.Mutex
	ruleLists  [2]ruleListState
)

type ruleListState struct {
	compiled  objc.ID // retained
	compiling bool
	waiters   []*darwinView
}

func ruleListIndex(proxied bool) int {
	if proxied {
		return 1
	}
	return 0
}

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

func superBool(imp uintptr, self objc.ID, sel objc.SEL, args ...uintptr) bool {
	ret, _, _ := purego.SyscallN(imp, append([]uintptr{uintptr(self), uintptr(sel)}, args...)...)
	return byte(ret) != 0
}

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
		// sending the standard Edit actions, focus transitions, and blocking OS
		// file drag-and-drop navigation.
		clsGguiWKWebView, darwinClassesErr = objc.RegisterClass(
			"GguiWKWebView",
			r.clsWKWebView,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selPerformKeyEquivalent,
					Fn: func(self objc.ID, sel objc.SEL, ev objc.ID) bool {
						v := lookupViewByWebView(self)
						if v == nil {
							return superBool(r.impWKPerformKeyEquivalent, self, sel, uintptr(ev))
						}
						return v.performKeyEquivalent(self, sel, ev)
					},
				},
				{
					Cmd: selKeyDown,
					Fn: func(self objc.ID, sel objc.SEL, ev objc.ID) {
						if v := lookupViewByWebView(self); v != nil && !hasMarkedText(self) && v.tryInterceptKey(ev) {
							return
						}
						purego.SyscallN(r.impWKKeyDown, uintptr(self), uintptr(sel), uintptr(ev))
					},
				},
				{
					Cmd: selBecomeFirstResponder,
					Fn: func(self objc.ID, sel objc.SEL) bool {
						ok := superBool(r.impWKBecomeFirstResponder, self, sel)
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
						ok := superBool(r.impWKResignFirstResponder, self, sel)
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
					Cmd: selWebContentProcessDidTerminate,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
						if v := lookupViewByDelegate(self); v != nil {
							v.handleContentProcessTerminated()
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
				{
					Cmd: selRunOpenPanel,
					Fn: func(self objc.ID, _ objc.SEL, webView, params, _ objc.ID, completionHandler objc.Block) {
						v := lookupViewByDelegate(self)
						if v == nil {
							callBlock(completionHandler, 0)
							return
						}
						v.handleRunOpenPanel(webView, params, completionHandler)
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
							return
						}
						// The views that registered the handler have all
						// closed: fail the load rather than leave it hanging.
						failSchemeTask(task, "custom scheme handler is closed")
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
	// normSchemes is cfg.CustomSchemes as NormalizeCustomSchemes returned it.
	normSchemes map[string]http.Handler

	mu             sync.Mutex
	target         HostTarget
	cb             Callbacks
	closed         bool
	rulesPending   bool
	rulesFailed    bool
	cookiesPending bool
	queuedLoad     pendingLoad
	ucc            objc.ID // retained only while rulesPending
	clipView       objc.ID // retained GguiWebClipView
	webView        objc.ID // retained GguiWKWebView
	delegate       objc.ID // retained GguiWKDelegate
	store          viewStore
	schemes        *darwinSchemeSet
	extProfile     *darwinExtProfile
	extTab         *darwinExtTab
	// popupURL is the URL a popup was opened for, which CheckNavigate
	// approved (IsPopup) before the popup existed: its first navigation
	// there is not asked about again.
	popupURL string
	// pageClosed is set once the page closed the view (window.close()).
	// closedUnheard is set when that happened while no OnClosed could hear
	// it, for Reparent to replay. closeFn is the PopupCloseBinder's.
	pageClosed    bool
	closedUnheard bool
	closeFn       func()
	closeFnCalled bool
	lastCrash     time.Time
	openPanels    []*darwinOpenPanel
}

type darwinOpenPanel struct {
	panel   objc.ID
	handler objc.Block
	cancel  func()
}

func (d *darwinDriver) Create(cfg Config, target HostTarget, cb Callbacks) (View, error) {
	if !d.Available() {
		return nil, ErrUnavailable
	}
	if err := ensureDarwinClasses(); err != nil {
		return nil, err
	}
	r := loadDarwinRuntime()
	plan, err := resolveStorePlan(cfg, darwinCaps{
		perViewProxy: r.supportsPerViewProxy,
		tlsProxy:     r.nwTLSCreateOptions != nil,
		dataStoreID:  r.supportsDataStoreID,
	})
	if err != nil {
		return nil, err
	}
	schemes, err := NormalizeCustomSchemes(cfg.CustomSchemes)
	if err != nil {
		return nil, err
	}

	var (
		v         *darwinView
		createErr error
	)
	if !runOnMain(func() {
		v, createErr = createOnMain(r, cfg, plan, schemes, target, cb)
	}) {
		return nil, errMainThreadGone
	}
	if createErr != nil {
		return nil, createErr
	}
	return v, nil
}

func createOnMain(r *darwinRuntime, cfg Config, plan storePlan, schemes map[string]http.Handler, target HostTarget, cb Callbacks) (*darwinView, error) {
	// Every scheme is checked before any handler is registered:
	// setURLSchemeHandler:forURLScheme: throws for one WebKit handles itself.
	for scheme := range schemes {
		if objc.Send[bool](objc.ID(r.clsWKWebView), selHandlesURLScheme, cocoa.String(scheme)) {
			return nil, fmt.Errorf("%w: %q is a scheme WebKit handles itself", ErrInvalidCustomScheme, scheme)
		}
	}

	store, err := acquireStoreOnMain(r, plan)
	if err != nil {
		return nil, err
	}

	wkConfig := r.clsWKWebViewConfiguration.Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	defer wkConfig.Send(cocoa.SelRelease)
	wkConfig.Send(selSetWebsiteDataStore, store.store)

	var extProfile *darwinExtProfile
	if cfg.ExtensionProfile != "" && r.supportsWebExtensions {
		if ep, epErr := getOrCreateExtProfileOnMain(r, cfg.ExtensionProfile); epErr == nil && ep != nil {
			wkConfig.Send(selSetWebExtensionController, ep.controller)
			extProfile = ep
		}
	}

	// Preferences: file URL access, DevTools, WebRTC hardening.
	devTools := cfg.DevTools && !cfg.Restricted
	if prefs := wkConfig.Send(selPreferences); prefs != 0 {
		setBoolKVC(r, prefs, "allowFileAccessFromFileURLs", cfg.AllowFileURLs && !cfg.Restricted)
		if devTools {
			setBoolKVC(r, prefs, "developerExtrasEnabled", true)
		}
		if cfg.DisableWebRTC || cfg.Restricted {
			setBoolKVC(r, prefs, "peerConnectionEnabled", false)
		}
	}

	// UserContentController: WebRTC DocumentStart script & loopback rule list.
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

	// Custom URL schemes (e.g. mako-artifact://).
	handlers := make([]*darwinSchemeHandler, 0, len(schemes))
	for scheme, handler := range schemes {
		sh := newDarwinSchemeHandler(handler)
		wkConfig.Send(selSetURLSchemeHandler, sh.obj, cocoa.String(scheme))
		handlers = append(handlers, sh)
	}
	set := newDarwinSchemeSet(handlers)

	v, err := buildDarwinViewOnMain(r, viewParts{
		cfg:         cfg,
		normSchemes: schemes,
		target:      target,
		cb:          cb,
		wkConfig:    wkConfig,
		store:       store,
		schemes:     set,
		devTools:    devTools,
	})
	if err != nil {
		set.release()
		store.releaseOnMain(r)
		return nil, err
	}
	if cfg.BlockDirectLoopback || cfg.Restricted {
		if ucc != 0 {
			attachOrCompileLoopbackRuleList(r, v, ucc, cfg.ProxyURL != "")
		}
	}
	if len(cfg.InitialCookies) > 0 {
		v.installInitialCookiesOnMain(cfg.InitialCookies)
	}
	if extProfile != nil {
		v.attachExtensionTabOnMain(extProfile)
	}
	v.attachToTargetOnMain(target)
	if cfg.InitialURL != "" {
		v.loadURLOnMain(cfg.InitialURL)
	}
	return v, nil
}

// viewParts is what buildDarwinViewOnMain makes a view of. The view takes
// over store and schemes, which the caller has retained for it.
type viewParts struct {
	cfg         Config
	normSchemes map[string]http.Handler
	target      HostTarget
	cb          Callbacks
	wkConfig    objc.ID
	store       viewStore
	schemes     *darwinSchemeSet
	devTools    bool
	popupURL    string
}

func buildDarwinViewOnMain(r *darwinRuntime, p viewParts) (*darwinView, error) {
	zeroRect := cocoa.Rect{}
	clipView := objc.ID(clsGguiClipView).Send(cocoa.SelAlloc).Send(selInitWithFrame, zeroRect)
	if clipView == 0 {
		return nil, errors.New("webview: failed to allocate GguiWebClipView")
	}
	clipView.Send(selSetWantsLayer, true)
	if layer := clipView.Send(selLayer); layer != 0 {
		layer.Send(selSetMasksToBounds, true)
	}
	// The host's content view is unflipped, so a frame is kept from its
	// bottom edge; pin the top edge instead, so a window resized taller or
	// shorter keeps the view where SetBounds put it until the next one.
	clipView.Send(selSetAutoresizingMask, nsViewMinYMargin)
	clipView.Send(selSetHidden, true)
	clipView.Send(selUnregisterDraggedTypes)

	webView := objc.ID(clsGguiWKWebView).Send(cocoa.SelAlloc).Send(selInitWithFrameConfig, zeroRect, p.wkConfig)
	if webView == 0 {
		clipView.Send(cocoa.SelRelease)
		return nil, errors.New("webview: failed to allocate GguiWKWebView")
	}
	webView.Send(selUnregisterDraggedTypes)
	if r.supportsInspectable {
		webView.Send(selSetInspectable, p.devTools)
	}
	if p.cfg.UserAgent != "" {
		webView.Send(selSetCustomUserAgent, cocoa.String(p.cfg.UserAgent))
	}
	clipView.Send(selAddSubview, webView)

	delegate := objc.ID(clsGguiWKDelegate).Send(cocoa.SelAlloc).Send(cocoa.SelInit)

	v := &darwinView{
		rt:          r,
		cfg:         p.cfg,
		normSchemes: p.normSchemes,
		target:      p.target,
		cb:          p.cb,
		clipView:    clipView,
		webView:     webView,
		delegate:    delegate,
		store:       p.store,
		schemes:     p.schemes,
		popupURL:    p.popupURL,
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
	return v, nil
}

// setBoolKVC sets a WKPreferences key, private ones among them. Setting a key
// the object does not have throws NSUnknownKeyException, which would end the
// process, so a key WebKit no longer has is skipped.
func setBoolKVC(r *darwinRuntime, obj objc.ID, key string, val bool) bool {
	setter := "set" + string(key[0]-'a'+'A') + key[1:] + ":"
	if !objc.Send[bool](obj, selRespondsToSelector, objc.RegisterName(setter)) &&
		!objc.Send[bool](obj, selRespondsToSelector, objc.RegisterName("_"+setter)) {
		return false
	}
	num := r.clsNSNumber.Send(selNumberWithBool, val)
	obj.Send(selSetValueForKey, num, cocoa.String(key))
	return true
}

func attachOrCompileLoopbackRuleList(r *darwinRuntime, v *darwinView, ucc objc.ID, proxied bool) {
	idx := ruleListIndex(proxied)
	ruleListMu.Lock()
	st := &ruleLists[idx]
	if st.compiled != 0 {
		rl := st.compiled
		ruleListMu.Unlock()
		ucc.Send(selAddContentRuleList, rl)
		return
	}
	v.mu.Lock()
	v.rulesPending = true
	v.ucc = ucc.Send(cocoa.SelRetain)
	v.mu.Unlock()
	st.waiters = append(st.waiters, v)
	startCompile := !st.compiling
	st.compiling = true
	ruleListMu.Unlock()

	if !startCompile {
		return
	}

	store := r.clsWKContentRuleListStore.Send(selDefaultRuleStore)
	if store == 0 {
		finishRuleListCompile(idx, 0, errors.New("WKContentRuleListStore unavailable"))
		return
	}
	blk := objc.NewBlock(func(_ objc.Block, list objc.ID, errID objc.ID) {
		var err error
		if errID != 0 {
			err = errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))
		} else if list == 0 {
			err = errors.New("WKContentRuleList compilation returned nil")
		}
		finishRuleListCompile(idx, list, err)
	})
	store.Send(selCompileContentRuleList, cocoa.String(loopbackRuleListID(proxied)), cocoa.String(loopbackBlockRuleListJSON(proxied)), blk)
	blk.Release() // WebKit copied the block; its copy keeps the Go function alive
}

// finishRuleListCompile hands the compiled list to the views waiting for it.
// A failure is not kept: the next view that needs the list compiles it again.
func finishRuleListCompile(idx int, list objc.ID, err error) {
	ruleListMu.Lock()
	st := &ruleLists[idx]
	if err == nil && list != 0 {
		st.compiled = list.Send(cocoa.SelRetain)
	}
	st.compiling = false
	waiters := st.waiters
	st.waiters = nil
	rl := st.compiled
	ruleListMu.Unlock()

	for _, w := range waiters {
		w.onRuleListReady(rl, err)
	}
}

func (v *darwinView) takeReadyQueuedLoadLocked() pendingLoad {
	if v.closed || v.rulesFailed || v.rulesPending || v.cookiesPending {
		return pendingLoad{}
	}
	queued := v.queuedLoad
	v.queuedLoad = pendingLoad{}
	return queued
}

func (v *darwinView) dispatchQueuedLoadOnMain(queued pendingLoad) {
	switch queued.kind {
	case pendingLoadURL:
		v.loadURLOnMain(queued.rawURL)
	case pendingLoadHTML:
		v.loadHTMLOnMain(queued.html, queued.baseURL)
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
		v.queuedLoad = pendingLoad{}
	}
	queued := v.takeReadyQueuedLoadLocked()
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
	v.dispatchQueuedLoadOnMain(queued)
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
	v.mu.Unlock()

	if sv := clipView.Send(selSuperview); sv != 0 && sv != contentView {
		clipView.Send(selRemoveFromSuperview)
	}
	if renderView != 0 {
		contentView.Send(selAddSubviewPositioned, clipView, nsWindowBelow, renderView)
	} else {
		contentView.Send(selAddSubview, clipView)
	}
}

// isFirstResponderWithin reports whether win's first responder is view or
// one of its descendants.
func isFirstResponderWithin(win, view objc.ID) bool {
	if win == 0 || view == 0 {
		return false
	}
	fr := win.Send(selFirstResponder)
	if fr == 0 {
		return false
	}
	if fr == view {
		return true
	}
	return objc.Send[bool](fr, cocoa.SelIsKindOfClass, clsNSViewForChecks) &&
		objc.Send[bool](fr, selIsDescendantOf, view)
}

// restoreRenderViewFocusIfNeededOnMain gives the keyboard back to ggui's
// render view when the WebView, about to be hidden, removed or moved, holds
// it: otherwise the window's first responder is left on a view the user can
// no longer see or reach, and ggui hears no keys until something is clicked.
func restoreRenderViewFocusIfNeededOnMain(win, wv, renderView objc.ID) {
	if wv == 0 {
		return
	}
	if win == 0 {
		win = wv.Send(cocoa.SelWindow)
	}
	if !isFirstResponderWithin(win, wv) {
		return
	}
	if renderView != 0 && renderView.Send(cocoa.SelWindow) == win &&
		objc.Send[bool](win, selMakeFirstResponder, renderView) {
		return
	}
	win.Send(selMakeFirstResponder, uintptr(0))
}

// hasMarkedText reports whether an input method is composing text in wv:
// its keys then belong to the input method, not to shortcuts.
func hasMarkedText(wv objc.ID) bool {
	return objc.Send[bool](wv, selRespondsToSelector, selHasMarkedText) &&
		objc.Send[bool](wv, selHasMarkedText)
}

func isKeyDownEvent(ev objc.ID) bool {
	return ev != 0 && objc.Send[uint64](ev, selType) == nsEventTypeKeyDown
}

// performKeyEquivalent implements -[GguiWKWebView performKeyEquivalent:].
// NSWindow offers a key equivalent to every view in the window, focused or
// not, and the WebView is the first subview of ggui's content view: so a
// WebView that does not hold the keyboard declines, leaving the chord to
// ggui's own view. One that does runs, in order, ggui's shortcuts, WebKit's
// own handling, and then the standard Edit actions, which ggwd's menu bar
// does not send since it has no Edit menu.
func (v *darwinView) performKeyEquivalent(self objc.ID, sel objc.SEL, ev objc.ID) bool {
	// AppKit offers key equivalents for key-down events only; anything else
	// is no chord, and WebKit would throw asking it for its characters.
	if !isKeyDownEvent(ev) || !isFirstResponderWithin(self.Send(cocoa.SelWindow), self) {
		return false
	}
	if hasMarkedText(self) {
		return superBool(v.rt.impWKPerformKeyEquivalent, self, sel, uintptr(ev))
	}
	if v.tryInterceptKey(ev) {
		return true
	}
	if superBool(v.rt.impWKPerformKeyEquivalent, self, sel, uintptr(ev)) {
		return true
	}
	key, hasKey := translateCocoaKey(objc.Send[uint16](ev, selKeyCode))
	action := editActionFor(cocoa.GoString(ev.Send(selCharactersIgnoringModifiers)), key, hasKey, objc.Send[uintptr](ev, selModifierFlags))
	if action == "" {
		return false
	}
	return sendEditAction(self, objc.RegisterName(action))
}

// sendEditAction sends an Edit action down the responder chain from the
// focused WebView, as an Edit menu item would.
func sendEditAction(wv objc.ID, action objc.SEL) bool {
	if objc.Send[bool](cocoa.App(), selSendActionToFrom, action, uintptr(0), wv) {
		return true
	}
	// sendAction:to:nil starts from the key window, which the WebView's
	// window need not be (a panel, a test): start from its own focus.
	fr := objc.ID(0)
	if win := wv.Send(cocoa.SelWindow); win != 0 {
		fr = win.Send(selFirstResponder)
	}
	if fr == 0 {
		fr = wv
	}
	return objc.Send[bool](fr, selTryToPerformWith, action, wv)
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
		wv := v.webView
		win := objc.ID(v.target.WindowHandle)
		renderView := objc.ID(v.target.RenderView)
		v.mu.Unlock()
		if clipView == 0 {
			return
		}
		if !visible {
			restoreRenderViewFocusIfNeededOnMain(win, wv, renderView)
		}
		clipView.Send(selSetHidden, !visible)
	})
}

func (v *darwinView) Reparent(target HostTarget, cb Callbacks) error {
	var err error
	if !runOnMain(func() {
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			err = errors.New("webview: view closed")
			return
		}
		old := v.target
		v.target = target
		v.cb = cb
		replayClosed := v.closedUnheard && cb.OnClosed != nil
		if replayClosed {
			v.closedUnheard = false
		}
		wv := v.webView
		clipView := v.clipView
		v.mu.Unlock()

		if sv := clipView.Send(selSuperview); sv != 0 && sv != objc.ID(target.ContentView) {
			restoreRenderViewFocusIfNeededOnMain(objc.ID(old.WindowHandle), wv, objc.ID(old.RenderView))
		}
		v.attachToTargetOnMain(target)
		v.replayStateOnMain(wv, cb, target.Generation)
		if replayClosed {
			cb.OnClosed(target.Generation)
		}
	}) {
		return errMainThreadGone
	}
	return err
}

// replayStateOnMain tells cb, which has heard nothing of the view yet, the
// state KVO reported to whoever held the view before: Reparent's contract.
func (v *darwinView) replayStateOnMain(wv objc.ID, cb Callbacks, gen uint64) {
	if wv == 0 {
		return
	}
	if cb.OnURL != nil {
		raw := ""
		if u := wv.Send(selURL); u != 0 {
			raw = cocoa.GoString(u.Send(selAbsoluteString))
		}
		cb.OnURL(gen, raw)
	}
	if cb.OnTitle != nil {
		cb.OnTitle(gen, cocoa.GoString(wv.Send(selTitle)))
	}
	if cb.OnLoading != nil {
		cb.OnLoading(gen, objc.Send[bool](wv, selIsLoading))
	}
	if cb.OnProgress != nil {
		cb.OnProgress(gen, objc.Send[float64](wv, selEstimatedProgress))
	}
	if cb.OnNavState != nil {
		cb.OnNavState(gen, objc.Send[bool](wv, selCanGoBack), objc.Send[bool](wv, selCanGoForward))
	}
}

// BindPopupClose implements PopupCloseBinder.
func (v *darwinView) BindPopupClose(fn func()) {
	if fn == nil {
		return
	}
	v.mu.Lock()
	if v.closeFnCalled {
		v.mu.Unlock()
		return
	}
	if v.pageClosed {
		v.closeFnCalled = true
		v.mu.Unlock()
		fn()
		return
	}
	v.closeFn = fn
	v.mu.Unlock()
}

func (v *darwinView) LoadURL(rawURL string) {
	runOnMain(func() { v.loadURLOnMain(rawURL) })
}

func (v *darwinView) loadURLOnMain(rawURL string) {
	v.mu.Lock()
	if v.closed || v.rulesFailed {
		v.mu.Unlock()
		return
	}
	if v.rulesPending || v.cookiesPending {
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
	if v.closed || v.rulesFailed {
		v.mu.Unlock()
		return
	}
	if v.rulesPending || v.cookiesPending {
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
		v.mu.Lock()
		// A load queued behind the rule list compiling is stopped too.
		v.queuedLoad = pendingLoad{}
		v.mu.Unlock()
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

var errViewClosed = errors.New("webview: view closed")

func (v *darwinView) EvalJS(ctx context.Context, script string) (string, error) {
	if isMainThread() {
		return "", errOnMainThread
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()
	type evalRes struct {
		val string
		err error
	}
	// Buffered: the block may answer after EvalJS has given up waiting.
	ch := make(chan evalRes, 1)
	err := callOnMainCtx(ctx, func() {
		wv := v.liveWebView()
		if wv == 0 {
			ch <- evalRes{err: errViewClosed}
			return
		}
		blk := objc.NewBlock(func(_ objc.Block, res objc.ID, errID objc.ID) {
			if errID != 0 {
				ch <- evalRes{err: errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))}
				return
			}
			ch <- evalRes{val: nsObjectToJSON(res)}
		})
		wv.Send(selEvaluateJavaScript, cocoa.String(script), blk)
		blk.Release() // WebKit copied the block; its copy keeps the Go function alive
	})
	if err != nil {
		return "", err
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-ch:
		return r.val, r.err
	}
}

func (v *darwinView) Snapshot(ctx context.Context) (*image.RGBA, error) {
	if isMainThread() {
		return nil, errOnMainThread
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()
	type snapRes struct {
		img *image.RGBA
		err error
	}
	ch := make(chan snapRes, 1)
	err := callOnMainCtx(ctx, func() {
		wv := v.liveWebView()
		if wv == 0 {
			ch <- snapRes{err: errViewClosed}
			return
		}
		blk := objc.NewBlock(func(_ objc.Block, nsImg objc.ID, errID objc.ID) {
			if errID != 0 {
				ch <- snapRes{err: errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))}
				return
			}
			rgba, err := nsImageToRGBA(nsImg)
			ch <- snapRes{img: rgba, err: err}
		})
		wv.Send(selTakeSnapshotWithConfig, uintptr(0), blk)
		blk.Release() // WebKit copied the block; its copy keeps the Go function alive
	})
	if err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		return r.img, r.err
	}
}

// OpenDevTools shows Web Inspector for a view whose Config allows it
// (DevTools, and not Restricted); for any other it does nothing.
func (v *darwinView) OpenDevTools() {
	if !v.cfg.DevTools || v.cfg.Restricted {
		return
	}
	runOnMain(func() {
		wv := v.liveWebView()
		if wv == 0 {
			return
		}
		if v.rt.supportsInspectable {
			wv.Send(selSetInspectable, true)
		}
		// _inspector is WebKit SPI; without it the view stays inspectable
		// from Safari's Develop menu.
		if objc.Send[bool](wv, selRespondsToSelector, selPrivateInspector) {
			if insp := wv.Send(selPrivateInspector); insp != 0 && objc.Send[bool](insp, selRespondsToSelector, selShow) {
				insp.Send(selShow)
			}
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
		restoreRenderViewFocusIfNeededOnMain(win, wv, renderView)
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
		schemes := v.schemes
		store := v.store
		win := objc.ID(v.target.WindowHandle)
		renderView := objc.ID(v.target.RenderView)
		openPanels := v.openPanels
		v.clipView = 0
		v.webView = 0
		v.delegate = 0
		v.ucc = 0
		v.schemes = nil
		v.store = viewStore{}
		v.queuedLoad = pendingLoad{}
		v.closeFn = nil
		v.openPanels = nil
		v.mu.Unlock()

		// Complete any in-flight file open panel completionHandlers with nil
		// and dismiss their panels before releasing webView.
		for _, op := range openPanels {
			if op.cancel != nil {
				op.cancel()
			}
		}

		restoreRenderViewFocusIfNeededOnMain(win, webView, renderView)
		v.detachExtensionTabOnMain()

		darwinRegMu.Lock()
		delete(viewsByWebView, webView)
		delete(viewsByDelegate, delegate)
		darwinRegMu.Unlock()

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
		// Popups opened from this view may still use its scheme handlers
		// and its data store: each holds its own reference to both.
		schemes.release()
		store.releaseOnMain(v.rt)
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
	key, known := translateCocoaKey(objc.Send[uint16](nsEvent, selKeyCode))
	if !known {
		return false
	}
	ev := KeyEvent{
		Key:    key,
		Mods:   translateCocoaMods(objc.Send[uintptr](nsEvent, selModifierFlags)),
		Repeat: objc.Send[bool](nsEvent, selIsARepeat),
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
	v.activateExtensionTabOnMain()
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

// emitClosed reports that the page closed the view (webViewDidClose:). A
// popup hears it before the application has mounted it, if ever: the close
// binder hears it at once, and OnClosed, if none is bound yet, from Reparent.
func (v *darwinView) emitClosed() {
	v.mu.Lock()
	if v.closed || v.pageClosed {
		v.mu.Unlock()
		return
	}
	v.pageClosed = true
	cb, gen := v.cb, v.target.Generation
	if cb.OnClosed == nil {
		v.closedUnheard = true
	}
	fn := v.closeFn
	v.closeFn = nil
	if fn != nil {
		v.closeFnCalled = true
	}
	v.mu.Unlock()

	if fn != nil {
		fn()
	}
	if cb.OnClosed != nil {
		cb.OnClosed(gen)
	}
}

func (v *darwinView) emitError(msg string) {
	cb, gen, ok := v.snapshotCallbacks()
	if ok && cb.OnError != nil {
		cb.OnError(gen, msg)
	}
}

// handleContentProcessTerminated answers webViewWebContentProcessDidTerminate:.
// WebKit leaves the view blank; it is reloaded once, a recoverable crash. A
// view whose content dies again soon after is reported dead, for the host to
// replace.
func (v *darwinView) handleContentProcessTerminated() {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	now := time.Now()
	fatal := !v.lastCrash.IsZero() && now.Sub(v.lastCrash) < crashRetryWindow
	v.lastCrash = now
	wv := v.webView
	cb, gen := v.cb, v.target.Generation
	v.mu.Unlock()

	if fatal {
		const msg = "webview: the web content process terminated again after a reload"
		switch {
		case cb.OnCrashed != nil:
			cb.OnCrashed(gen, true, msg)
		case cb.OnError != nil:
			cb.OnError(gen, msg)
		}
		return
	}
	if wv != 0 {
		wv.Send(selReload)
	}
	if cb.OnCrashed != nil {
		cb.OnCrashed(gen, false, "webview: the web content process terminated; reloading")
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

// staticNavBlock returns why the view's Config refuses rawURL whatever
// CheckNavigate says, or "" when it does not.
func (v *darwinView) staticNavBlock(rawURL string) string {
	if (v.cfg.BlockDirectLoopback || v.cfg.Restricted) && IsDirectLoopbackURL(rawURL, v.cfg.ProxyURL != "") {
		return "blocked direct loopback navigation: " + hostFromURL(rawURL)
	}
	if (!v.cfg.AllowFileURLs || v.cfg.Restricted) && isFileScheme(rawURL) {
		return "file URLs are disabled in this browser profile"
	}
	return ""
}

func navActionURL(navAction objc.ID) string {
	if navAction == 0 {
		return ""
	}
	if req := navAction.Send(selRequest); req != 0 {
		if u := req.Send(selURL); u != 0 {
			return cocoa.GoString(u.Send(selAbsoluteString))
		}
	}
	return ""
}

func (v *darwinView) handleDecidePolicy(navAction objc.ID, decisionHandler objc.Block) {
	cb, gen, ok := v.snapshotCallbacks()
	if !ok || navAction == 0 {
		callBlock(decisionHandler, uintptr(wkNavigationActionPolicyCancel))
		return
	}
	rawURL := navActionURL(navAction)
	targetFrame := navAction.Send(selTargetFrame)
	// A navigation with no target frame opens a new window (<a
	// target="_blank">): WebKit asks webView:createWebViewWithConfiguration:
	// next, which runs CheckNavigate with IsPopup. Nothing loads here, so a
	// refusal settles nothing of this view's own loading state.
	isPopup := targetFrame == 0
	isMainFrame := isPopup || objc.Send[bool](targetFrame, selIsMainFrame)

	cancelNav := func(errMsg string) {
		callBlock(decisionHandler, uintptr(wkNavigationActionPolicyCancel))
		if isPopup {
			if errMsg != "" && cb.OnError != nil {
				cb.OnError(gen, errMsg)
			}
			return
		}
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

	if msg := v.staticNavBlock(rawURL); msg != "" {
		cancelNav(msg)
		return
	}
	if isPopup {
		callBlock(decisionHandler, uintptr(wkNavigationActionPolicyAllow))
		return
	}
	// A popup's first navigation, to the URL CheckNavigate approved when the
	// popup was asked for, is not asked about twice.
	preApproved := false
	if isMainFrame {
		v.mu.Lock()
		preApproved = v.popupURL != "" && v.popupURL == rawURL
		v.popupURL = ""
		v.mu.Unlock()
	}
	if v.cfg.CheckNavigate != nil && !preApproved {
		allowed := callCheckNavigate(v.cfg.CheckNavigate, NavigationRequest{
			URL:              rawURL,
			IsMainFrame:      isMainFrame,
			IsExternalScheme: IsExternalScheme(rawURL, v.normSchemes),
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

// testHookPresentOpenPanel, when non-nil in tests, intercepts presenting an
// NSOpenPanel so unit tests can inspect the configured panel and host window
// and drive OK / Cancel / early-Close completion paths without showing a
// modal OS file dialog.
var testHookPresentOpenPanel atomic.Pointer[func(panel, win objc.ID, complete func(resp int64)) (dismiss func())]

func (v *darwinView) removeOpenPanel(target *darwinOpenPanel) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for i, op := range v.openPanels {
		if op == target {
			v.openPanels[i] = v.openPanels[len(v.openPanels)-1]
			v.openPanels[len(v.openPanels)-1] = nil
			v.openPanels = v.openPanels[:len(v.openPanels)-1]
			return
		}
	}
}

// handleRunOpenPanel answers WKUIDelegate's
// webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler: for
// HTML <input type="file"> pickers. Must run on the main thread.
func (v *darwinView) handleRunOpenPanel(webView, params objc.ID, completionHandler objc.Block) {
	r := v.rt
	v.mu.Lock()
	closed := v.closed
	targetWin := objc.ID(v.target.WindowHandle)
	v.mu.Unlock()
	if closed || r.clsNSOpenPanel == 0 {
		callBlock(completionHandler, 0)
		return
	}

	var allowsMultiple, allowsDirs bool
	if params != 0 {
		allowsMultiple = objc.Send[bool](params, selAllowsMultipleSelection)
		allowsDirs = objc.Send[bool](params, selAllowsDirectories)
	}

	panel := r.clsNSOpenPanel.Send(selOpenPanel)
	if panel == 0 {
		callBlock(completionHandler, 0)
		return
	}
	panel.Send(selSetCanChooseFiles, true)
	panel.Send(selSetCanChooseDirectories, allowsDirs)
	panel.Send(selSetAllowsMultipleSelection, allowsMultiple)

	win := objc.ID(0)
	if webView != 0 {
		win = webView.Send(selWindow)
	}
	if win == 0 {
		win = targetWin
	}

	// Retain panel and copy WebKit's completionHandler for the async lifetime
	// of the open panel so neither is released before we answer WebKit.
	panel.Send(cocoa.SelRetain)
	op := &darwinOpenPanel{
		panel:   panel,
		handler: completionHandler.Copy(),
	}

	var (
		finishOnce   sync.Once
		dismissPanel func()
	)
	finish := func(resp int64) {
		finishOnce.Do(func() {
			v.removeOpenPanel(op)
			var urls objc.ID
			if resp == nsModalResponseOK && !v.isClosed() {
				urls = panel.Send(selURLs)
			}
			callBlock(op.handler, uintptr(urls))
			op.handler.Release()
			op.handler = 0
			panel.Send(cocoa.SelRelease)
		})
	}
	op.cancel = func() {
		var dismissed bool
		finishOnce.Do(func() {
			dismissed = true
			callBlock(op.handler, 0)
			op.handler.Release()
			op.handler = 0
		})
		if dismissed {
			if dismissPanel != nil {
				dismissPanel()
			} else {
				panel.Send(selCancel, uintptr(0))
			}
			panel.Send(cocoa.SelRelease)
		}
	}

	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		op.cancel()
		return
	}
	v.openPanels = append(v.openPanels, op)
	v.mu.Unlock()

	if hook := testHookPresentOpenPanel.Load(); hook != nil {
		dismissPanel = (*hook)(panel, win, finish)
		return
	}

	blk := objc.NewBlock(func(_ objc.Block, resp int64) {
		finish(resp)
	})
	if win != 0 {
		panel.Send(selBeginSheetModalForWindow, win, blk)
	} else {
		panel.Send(selBeginWithCompletionHandler, blk)
	}
	blk.Release() // AppKit copied the block; its copy keeps the Go function alive
}

// testHookCertDecided, when set by a test, hears each server-trust challenge
// completed by CheckCertError's decision, on the main thread.
var testHookCertDecided atomic.Pointer[func(allowed bool)]

// handleAuthChallenge answers webView:didReceiveAuthenticationChallenge:.
// Only server-trust challenges are ggui's, and only when Config has a
// CheckCertError; the rest take WebKit's default handling, which answers a
// proxy's 407 from proxyConfigurations and never hands proxy credentials to
// an origin's 401. Evaluating trust may do network I/O (OCSP, CRLs, fetching
// intermediates), so it runs off the main thread, as CheckCertError does.
func (v *darwinView) handleAuthChallenge(challenge objc.ID, completionHandler objc.Block) {
	r := v.rt
	defaultHandling := func() {
		callBlock(completionHandler, uintptr(nsURLSessionAuthChallengePerformDefaultHandling), 0)
	}
	if challenge == 0 {
		defaultHandling()
		return
	}
	space := challenge.Send(selProtectionSpace)
	if space == 0 {
		defaultHandling()
		return
	}
	checkCert := v.cfg.CheckCertError
	if checkCert == nil || cocoa.GoString(space.Send(selAuthenticationMethod)) != "NSURLAuthenticationMethodServerTrust" {
		defaultHandling()
		return
	}
	trust := space.Send(selServerTrust)
	if trust == 0 || r.secTrustEvaluateWithError == nil || r.cfRetain == nil || r.cfRelease == nil {
		defaultHandling()
		return
	}
	host := cocoa.GoString(space.Send(selHost))

	// Keep what the decision needs alive across the trip off the main thread
	// and back, and let go of it on every path, answered or not.
	challenge.Send(cocoa.SelRetain)
	r.cfRetain(uintptr(trust))
	handler := completionHandler.Copy()
	var once sync.Once
	release := func() {
		handler.Release()
		r.cfRelease(uintptr(trust))
		challenge.Send(cocoa.SelRelease)
	}

	go func() {
		disposition := nsURLSessionAuthChallengeCancelChallenge
		useCredential := false
		cocoa.WithAutoreleasePool(func() {
			defer func() {
				if recover() != nil {
					// A panicking CheckCertError denies.
					disposition, useCredential = nsURLSessionAuthChallengeCancelChallenge, false
				}
			}()
			var cfErr uintptr
			trusted := r.secTrustEvaluateWithError(uintptr(trust), &cfErr)
			certErr := errors.New("untrusted TLS certificate")
			if cfErr != 0 {
				if desc := cocoa.GoString(objc.ID(cfErr).Send(selLocalizedDescription)); desc != "" {
					certErr = errors.New(desc)
				}
				r.cfRelease(cfErr)
			}
			if trusted {
				disposition = nsURLSessionAuthChallengePerformDefaultHandling
				return
			}
			if checkCert(host, certErr) {
				disposition, useCredential = nsURLSessionAuthChallengeUseCredential, true
			}
		})
		postMain(func() {
			once.Do(func() {
				defer release()
				allowed := useCredential && !v.isClosed()
				switch {
				case allowed:
					cred := r.clsNSURLCredential.Send(selCredentialForTrust, trust)
					callBlock(handler, uintptr(nsURLSessionAuthChallengeUseCredential), uintptr(cred))
				case useCredential:
					callBlock(handler, uintptr(nsURLSessionAuthChallengeCancelChallenge), 0)
				default:
					callBlock(handler, uintptr(disposition), 0)
				}
				if h := testHookCertDecided.Load(); h != nil && disposition != nsURLSessionAuthChallengePerformDefaultHandling {
					(*h)(allowed)
				}
			})
		}, func() {
			// No main thread will run again (ggwd ended). WebKit raises if
			// the handler is freed uncalled, so refuse the challenge here
			// before letting go of it.
			once.Do(func() {
				callBlock(handler, uintptr(nsURLSessionAuthChallengeCancelChallenge), 0)
				release()
			})
		})
	}()
}

// handleCreatePopup answers webView:createWebViewWithConfiguration:...: a
// page asked for a new window (window.open, <a target="_blank">). The
// request is put to the Config's policy, CheckNavigate with IsPopup among
// it, before any view exists; a refusal returns nil and nothing opens.
func (v *darwinView) handleCreatePopup(wkConfig, navAction objc.ID) objc.ID {
	v.mu.Lock()
	closed := v.closed
	cb, target := v.cb, v.target
	rulesPending := v.rulesPending
	v.mu.Unlock()
	// While the loopback rule list compiles, a popup could load before the
	// list reaches the configuration it shares: open none until it has.
	if closed || rulesPending || wkConfig == 0 || cb.OnPopup == nil {
		return 0
	}
	rawURL := navActionURL(navAction)
	if v.staticNavBlock(rawURL) != "" {
		return 0
	}
	if v.cfg.CheckNavigate != nil && !callCheckNavigate(v.cfg.CheckNavigate, NavigationRequest{
		URL:              rawURL,
		IsMainFrame:      true,
		IsExternalScheme: IsExternalScheme(rawURL, v.normSchemes),
		IsPopup:          true,
	}) {
		return 0
	}

	// WebKit's configuration carries the opener's store, proxy, rule list,
	// scripts and scheme handlers: the popup uses it as it is, and shares
	// the opener's references to the store and the handlers.
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return 0
	}
	schemes := v.schemes.retain()
	store := v.store.retainOnMain()
	v.mu.Unlock()
	child, err := buildDarwinViewOnMain(v.rt, viewParts{
		cfg:         v.cfg,
		normSchemes: v.normSchemes,
		target:      HostTarget{Platform: target.Platform, Scale: target.Scale},
		wkConfig:    wkConfig,
		store:       store,
		schemes:     schemes,
		devTools:    v.cfg.DevTools && !v.cfg.Restricted,
		popupURL:    rawURL,
	})
	if err != nil {
		schemes.release()
		store.releaseOnMain(v.rt)
		return 0
	}
	cb.OnPopup(target.Generation, child, rawURL)
	if child.isClosed() {
		return 0
	}
	return child.liveWebView()
}

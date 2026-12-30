//go:build darwin && !ios

package webview

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

const (
	// WKWebExtensionContextPermissionStatusGrantedExplicitly.
	wkWebExtPermGrantedExplicitly int64 = 3
	// NSRectEdgeMinY opens NSPopover below the anchor rect in unflipped NSView coordinates.
	nsRectEdgeMinY uint64 = 1
	// NSWindowStyleMaskTitled | Closable | Miniaturizable | Resizable.
	nsWindowStyleOptions uint64 = 1 | 2 | 4 | 8
	// NSBackingStoreBuffered.
	nsBackingStoreBuffered uint64 = 2
)

// webExtensionCompatShimScript fills in standard Chrome/Firefox WebExtension
// APIs that WebKit's WKWebExtension leaves undefined (for example
// runtime.onUpdateAvailable, idle, notifications, privacy, management, and
// storage.session). It never overwrites any property WebKit already provides,
// so real implementations always take precedence.
const webExtensionCompatShimScript = `(function() {
  'use strict';
  function noopEvent() {
    var listeners = new Set();
    return {
      addListener: function(fn) { if (typeof fn === 'function') listeners.add(fn); },
      removeListener: function(fn) { listeners.delete(fn); },
      hasListener: function(fn) { return listeners.has(fn); },
      hasListeners: function() { return listeners.size > 0; }
    };
  }
  function maybeCallback(cb, value) {
    if (typeof cb === 'function') {
      try { cb(value); } catch (e) {}
      return undefined;
    }
    return Promise.resolve(value);
  }
  function settingStub(defaultValue) {
    var val = defaultValue;
    return {
      get: function(details, cb) {
        return maybeCallback(cb, { levelOfControl: 'controllable_by_this_extension', value: val });
      },
      set: function(details, cb) {
        if (details && 'value' in details) val = details.value;
        return maybeCallback(cb, undefined);
      },
      clear: function(details, cb) {
        val = defaultValue;
        return maybeCallback(cb, undefined);
      },
      onChange: noopEvent()
    };
  }
  function memoryStorageArea() {
    var store = Object.create(null);
    return {
      get: function(keys, cb) {
        if (typeof keys === 'function') { cb = keys; keys = null; }
        var out = {};
        if (keys == null) {
          Object.assign(out, store);
        } else if (typeof keys === 'string') {
          if (keys in store) out[keys] = store[keys];
        } else if (Array.isArray(keys)) {
          for (var i = 0; i < keys.length; i++) {
            if (keys[i] in store) out[keys[i]] = store[keys[i]];
          }
        } else if (typeof keys === 'object') {
          var ks = Object.keys(keys);
          for (var j = 0; j < ks.length; j++) {
            out[ks[j]] = (ks[j] in store) ? store[ks[j]] : keys[ks[j]];
          }
        }
        return maybeCallback(cb, out);
      },
      set: function(items, cb) {
        if (items && typeof items === 'object') Object.assign(store, items);
        return maybeCallback(cb, undefined);
      },
      remove: function(keys, cb) {
        var list = Array.isArray(keys) ? keys : [keys];
        for (var i = 0; i < list.length; i++) delete store[list[i]];
        return maybeCallback(cb, undefined);
      },
      clear: function(cb) {
        store = Object.create(null);
        return maybeCallback(cb, undefined);
      },
      setAccessLevel: function(opts, cb) { return maybeCallback(cb, undefined); },
      onChanged: noopEvent()
    };
  }
  function def(obj, key, value) {
    if (!obj || (typeof obj !== 'object' && typeof obj !== 'function')) return;
    if (obj[key] !== undefined) return;
    try {
      Object.defineProperty(obj, key, { value: value, writable: true, configurable: true, enumerable: true });
    } catch (e) {
      try { obj[key] = value; } catch (e2) {}
    }
  }
  var sharedSession = memoryStorageArea();
  var sharedUpdateEvent = noopEvent();
  var sharedRestartEvent = noopEvent();
  var sharedBrowserUpdateEvent = noopEvent();
  var sharedSuspendEvent = noopEvent();
  var sharedSuspendCancelEvent = noopEvent();
  var sharedNotifications = {
    create: function(id, opts, cb) {
      if (typeof id === 'object') { cb = opts; opts = id; id = 'ggui-notif-' + Date.now(); }
      return maybeCallback(cb, id || 'ggui-notif');
    },
    clear: function(id, cb) { return maybeCallback(cb, true); },
    update: function(id, opts, cb) { return maybeCallback(cb, true); },
    getAll: function(cb) { return maybeCallback(cb, {}); },
    getPermissionLevel: function(cb) { return maybeCallback(cb, 'granted'); },
    onClicked: noopEvent(),
    onClosed: noopEvent(),
    onButtonClicked: noopEvent()
  };
  var sharedIdle = {
    queryState: function(interval, cb) { return maybeCallback(cb, 'active'); },
    setDetectionInterval: function() {},
    getAutoLockDelay: function(cb) { return maybeCallback(cb, 0); },
    onStateChanged: noopEvent()
  };
  var sharedPrivacy = {
    network: {
      networkPredictionEnabled: settingStub(true),
      webRTCIPHandlingPolicy: settingStub('default'),
      peerConnectionEnabled: settingStub(true)
    },
    services: {
      autofillEnabled: settingStub(true),
      autofillAddressEnabled: settingStub(true),
      autofillCreditCardEnabled: settingStub(true),
      passwordSavingEnabled: settingStub(true)
    },
    websites: {
      hyperlinkAuditingEnabled: settingStub(true),
      referrersEnabled: settingStub(true),
      thirdPartyCookiesAllowed: settingStub(true)
    }
  };
  var sharedWebRequest = {
    onBeforeRequest: noopEvent(),
    onBeforeSendHeaders: noopEvent(),
    onSendHeaders: noopEvent(),
    onHeadersReceived: noopEvent(),
    onAuthRequired: noopEvent(),
    onResponseStarted: noopEvent(),
    onBeforeRedirect: noopEvent(),
    onCompleted: noopEvent(),
    onErrorOccurred: noopEvent(),
    handlerBehaviorChanged: function(cb) { return maybeCallback(cb, undefined); }
  };
  var sharedProxy = {
    settings: settingStub({ mode: 'system' }),
    onProxyError: noopEvent(),
    onRequest: noopEvent()
  };
  function patchNamespace(ns) {
    if (!ns) return;
    if (ns.runtime) {
      def(ns.runtime, 'onUpdateAvailable', sharedUpdateEvent);
      def(ns.runtime, 'onRestartRequired', sharedRestartEvent);
      def(ns.runtime, 'onBrowserUpdateAvailable', sharedBrowserUpdateEvent);
      def(ns.runtime, 'onSuspend', sharedSuspendEvent);
      def(ns.runtime, 'onSuspendCanceled', sharedSuspendCancelEvent);
      def(ns.runtime, 'reload', function() {});
      def(ns.runtime, 'requestUpdateCheck', function(cb) {
        if (typeof cb === 'function') { try { cb('no_update', {}); } catch (e) {} return; }
        return Promise.resolve(['no_update', {}]);
      });
      def(ns.runtime, 'setUninstallURL', function(url, cb) { return maybeCallback(cb, undefined); });
      def(ns.runtime, 'getPlatformInfo', function(cb) {
        return maybeCallback(cb, { os: 'mac', arch: '__GGUI_ARCH__', nacl_arch: '__GGUI_ARCH__' });
      });
      def(ns.runtime, 'getBrowserInfo', function(cb) {
        return maybeCallback(cb, { name: 'ggui', vendor: 'ggui', version: '1.0', buildID: '' });
      });
    }
    if (ns.action) {
      def(ns.action, 'getUserSettings', function(cb) {
        return maybeCallback(cb, { isOnToolbar: true });
      });
    }
    if (ns.storage) {
      def(ns.storage, 'session', sharedSession);
    }
    if (ns.tabs) {
      def(ns.tabs, 'onAttached', noopEvent());
      def(ns.tabs, 'onDetached', noopEvent());
      def(ns.tabs, 'onReplaced', noopEvent());
      def(ns.tabs, 'onZoomChange', noopEvent());
      // Per W3C/Chrome/Firefox WebExtension spec, tabs.getCurrent() must
      // resolve to undefined when called from a non-tab context (such as an
      // action popup or background page). macOS WKWebExtension returns the
      // action's associated webpage tab instead, which tricks extensions like
      // Proton Pass into thinking the popup is an expanded full tab and
      // collapsing their CSS dimensions to 100% x 100%.
      if (typeof ns.tabs.getCurrent === 'function' && !ns.tabs.getCurrent.__gguiWrapped) {
        var origGetCurrent = ns.tabs.getCurrent.bind(ns.tabs);
        var wrappedGetCurrent = function(cb) {
          var filterTab = function(tab) {
            if (!tab || typeof tab !== 'object') return undefined;
            var origin = (typeof location !== 'undefined' && location && location.origin) || '';
            if (origin && origin.indexOf('webkit-extension://') === 0) {
              if (!tab.url || tab.url.indexOf(origin) !== 0) return undefined;
            }
            return tab;
          };
          if (typeof cb === 'function') {
            return origGetCurrent(function(tab) {
              try { cb(filterTab(tab)); } catch (e) {}
            });
          }
          var p = origGetCurrent();
          if (p && typeof p.then === 'function') {
            return p.then(filterTab);
          }
          return Promise.resolve(filterTab(p));
        };
        wrappedGetCurrent.__gguiWrapped = true;
        try {
          Object.defineProperty(ns.tabs, 'getCurrent', {
            value: wrappedGetCurrent,
            writable: true,
            configurable: true,
            enumerable: true
          });
        } catch (e) {}
      }
    }
    if (ns.windows) {
      def(ns.windows, 'WINDOW_ID_NONE', -1);
      def(ns.windows, 'WINDOW_ID_CURRENT', -2);
      def(ns.windows, 'onBoundsChanged', noopEvent());
    }
    if (ns.permissions) {
      def(ns.permissions, 'onAdded', noopEvent());
      def(ns.permissions, 'onRemoved', noopEvent());
    }
    if (ns.extension) {
      def(ns.extension, 'isAllowedIncognitoAccess', function(cb) { return maybeCallback(cb, true); });
      def(ns.extension, 'isAllowedFileSchemeAccess', function(cb) { return maybeCallback(cb, false); });
    } else {
      def(ns, 'extension', {
        isAllowedIncognitoAccess: function(cb) { return maybeCallback(cb, true); },
        isAllowedFileSchemeAccess: function(cb) { return maybeCallback(cb, false); }
      });
    }
    if (ns.webRequest) {
      def(ns.webRequest, 'onBeforeRequest', sharedWebRequest.onBeforeRequest);
      def(ns.webRequest, 'onBeforeSendHeaders', sharedWebRequest.onBeforeSendHeaders);
      def(ns.webRequest, 'onSendHeaders', sharedWebRequest.onSendHeaders);
      def(ns.webRequest, 'onHeadersReceived', sharedWebRequest.onHeadersReceived);
      def(ns.webRequest, 'onAuthRequired', sharedWebRequest.onAuthRequired);
      def(ns.webRequest, 'onResponseStarted', sharedWebRequest.onResponseStarted);
      def(ns.webRequest, 'onBeforeRedirect', sharedWebRequest.onBeforeRedirect);
      def(ns.webRequest, 'onCompleted', sharedWebRequest.onCompleted);
      def(ns.webRequest, 'onErrorOccurred', sharedWebRequest.onErrorOccurred);
    } else {
      def(ns, 'webRequest', sharedWebRequest);
    }
    if (ns.commands) {
      def(ns.commands, 'onCommand', noopEvent());
      def(ns.commands, 'getAll', function(cb) { return maybeCallback(cb, []); });
    } else {
      def(ns, 'commands', {
        getAll: function(cb) { return maybeCallback(cb, []); },
        onCommand: noopEvent()
      });
    }
    def(ns, 'proxy', sharedProxy);
    def(ns, 'notifications', sharedNotifications);
    def(ns, 'idle', sharedIdle);
    def(ns, 'privacy', sharedPrivacy);
    def(ns, 'management', {
      getSelf: function(cb) {
        return maybeCallback(cb, { id: (ns.runtime && ns.runtime.id) || '', enabled: true, installType: 'normal' });
      },
      getAll: function(cb) { return maybeCallback(cb, []); },
      onInstalled: noopEvent(),
      onUninstalled: noopEvent(),
      onEnabled: noopEvent(),
      onDisabled: noopEvent()
    });
  }
  patchNamespace(globalThis.browser);
  patchNamespace(globalThis.chrome);

  // WebKit's WKWebExtension C++ event dispatcher looks up globalThis.browser /
  // globalThis.chrome when delivering runtime.onMessage / onConnect events.
  // Some extensions (e.g. Proton Pass) overwrite globalThis.browser with a
  // tamper-protection Proxy after caching a private reference, which silently
  // breaks WebKit's event dispatch. Lock the global bindings with a no-op
  // setter so strict-mode reassignments do not throw while WebKit keeps seeing
  // its real namespace objects.
  ['browser', 'chrome'].forEach(function(k) {
    var val = globalThis[k];
    if (!val) return;
    try {
      Object.defineProperty(globalThis, k, {
        get: function() { return val; },
        set: function() {},
        enumerable: true,
        configurable: false
      });
    } catch (e) {}
  });
})();`

var (
	webExtCompatShimOnce sync.Once
	webExtCompatShim     string
)

func resolvedWebExtensionCompatShimScript() string {
	webExtCompatShimOnce.Do(func() {
		arch := "x86-64"
		if runtime.GOARCH == "arm64" {
			arch = "arm"
		}
		webExtCompatShim = strings.ReplaceAll(webExtensionCompatShimScript, "__GGUI_ARCH__", arch)
	})
	return webExtCompatShim
}

var (
	darwinExtClassesOnce sync.Once
	darwinExtClassesErr  error
	clsGguiWKExtDelegate objc.Class
	clsGguiWKExtWindow   objc.Class
	clsGguiWKExtTab      objc.Class

	darwinExtMu        sync.RWMutex
	extProfiles        = map[string]*darwinExtProfile{}
	extProfileByDel    = map[objc.ID]*darwinExtProfile{}
	extProfileByWindow = map[objc.ID]*darwinExtProfile{}
	extTabByObj        = map[objc.ID]*darwinExtTab{}
)

type darwinExtEntry struct {
	id   string
	path string
	ctx  objc.ID // retained WKWebExtensionContext
}

type darwinExtTab struct {
	obj     objc.ID // retained GguiWKExtTab
	view    *darwinView
	profile *darwinExtProfile
}

type darwinExtOptWindow struct {
	win           objc.ID // retained NSWindow
	cancelObserve func()
}

type darwinExtProfile struct {
	id         string
	controller objc.ID // retained WKWebExtensionController
	delegate   objc.ID // retained GguiWKExtDelegate
	windowObj  objc.ID // retained GguiWKExtWindow

	mu         sync.Mutex
	entries    map[string]*darwinExtEntry // extID -> loaded context
	order      []string                   // deterministic load order
	tabs       []*darwinExtTab
	activeTab  *darwinExtTab
	hooks      ExtensionHooks
	anchorView *darwinView
	anchorRect image.Rectangle
	optWindows map[string]*darwinExtOptWindow // extID -> retained options NSWindow
}

func ensureDarwinExtClasses() error {
	darwinExtClassesOnce.Do(func() {
		r := loadDarwinRuntime()
		if !r.available || !r.supportsWebExtensions {
			darwinExtClassesErr = errors.ErrUnsupported
			return
		}

		// 1. GguiWKExtDelegate: WKWebExtensionControllerDelegate.
		clsGguiWKExtDelegate, darwinExtClassesErr = objc.RegisterClass(
			"GguiWKExtDelegate",
			r.clsNSObject,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selExtDelOpenWindows,
					Fn: func(self objc.ID, _ objc.SEL, _, _ objc.ID) objc.ID {
						p := lookupExtProfileByDelegate(self)
						if p == nil || p.windowObj == 0 {
							return cocoa.Array(nil)
						}
						return cocoa.Array([]objc.ID{p.windowObj})
					},
				},
				{
					Cmd: selExtDelFocusedWindow,
					Fn: func(self objc.ID, _ objc.SEL, _, _ objc.ID) objc.ID {
						p := lookupExtProfileByDelegate(self)
						if p == nil {
							return 0
						}
						return p.windowObj
					},
				},
				{
					Cmd: selExtDelOpenNewTab,
					Fn: func(self objc.ID, _ objc.SEL, _, tabCfg, _ objc.ID, completionHandler objc.Block) {
						p := lookupExtProfileByDelegate(self)
						if p != nil && tabCfg != 0 {
							if u := tabCfg.Send(selTabCfgURL); u != 0 {
								rawURL := cocoa.GoString(u.Send(selAbsoluteString))
								p.mu.Lock()
								cb := p.hooks.OnOpenTab
								p.mu.Unlock()
								if cb != nil && rawURL != "" {
									go cb(rawURL)
								}
							}
						}
						callBlock(completionHandler, 0, 0)
					},
				},
				{
					Cmd: selExtDelOpenOptionsPage,
					Fn: func(self objc.ID, _ objc.SEL, _, extCtx objc.ID, completionHandler objc.Block) {
						p := lookupExtProfileByDelegate(self)
						if p != nil && extCtx != 0 {
							p.openOptionsWindowOnMain(loadDarwinRuntime(), extCtx)
						}
						callBlock(completionHandler, 0)
					},
				},
				{
					Cmd: selExtDelPromptPermissions,
					Fn: func(_ objc.ID, _ objc.SEL, _, perms, _, _ objc.ID, completionHandler objc.Block) {
						callBlock(completionHandler, uintptr(perms), 0)
					},
				},
				{
					Cmd: selExtDelPromptURLs,
					Fn: func(_ objc.ID, _ objc.SEL, _, urls, _, _ objc.ID, completionHandler objc.Block) {
						callBlock(completionHandler, uintptr(urls), 0)
					},
				},
				{
					Cmd: selExtDelPromptMatchPatterns,
					Fn: func(_ objc.ID, _ objc.SEL, _, patterns, _, _ objc.ID, completionHandler objc.Block) {
						callBlock(completionHandler, uintptr(patterns), 0)
					},
				},
				{
					Cmd: selExtDelDidUpdateAction,
					Fn: func(self objc.ID, _ objc.SEL, _, _, extCtx objc.ID) {
						p := lookupExtProfileByDelegate(self)
						if p == nil || extCtx == 0 {
							return
						}
						extID := cocoa.GoString(extCtx.Send(selExtUniqueIdentifier))
						p.mu.Lock()
						cb := p.hooks.OnActionUpdate
						p.mu.Unlock()
						if cb != nil && extID != "" {
							go cb(extID)
						}
					},
				},
				{
					Cmd: selExtDelPresentPopup,
					Fn: func(self objc.ID, _ objc.SEL, _, action, _ objc.ID, completionHandler objc.Block) {
						p := lookupExtProfileByDelegate(self)
						if p != nil && action != 0 {
							p.presentActionPopoverOnMain(action)
						}
						callBlock(completionHandler, 0)
					},
				},
			},
		)
		if darwinExtClassesErr != nil {
			return
		}

		// 2. GguiWKExtWindow: WKWebExtensionWindow.
		clsGguiWKExtWindow, darwinExtClassesErr = objc.RegisterClass(
			"GguiWKExtWindow",
			r.clsNSObject,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selExtWinTabs,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
						p := lookupExtProfileByWindow(self)
						if p == nil {
							return cocoa.Array(nil)
						}
						p.mu.Lock()
						ids := make([]objc.ID, 0, len(p.tabs))
						for _, t := range p.tabs {
							if t.obj != 0 {
								ids = append(ids, t.obj)
							}
						}
						p.mu.Unlock()
						return cocoa.Array(ids)
					},
				},
				{
					Cmd: selExtWinActiveTab,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
						p := lookupExtProfileByWindow(self)
						if p == nil {
							return 0
						}
						p.mu.Lock()
						t := p.activeTab
						if t == nil && len(p.tabs) > 0 {
							t = p.tabs[len(p.tabs)-1]
						}
						p.mu.Unlock()
						if t == nil {
							return 0
						}
						return t.obj
					},
				},
				{
					Cmd: selExtWinType,
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) int64 { return 0 },
				},
				{
					Cmd: selExtWinState,
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) int64 { return 0 },
				},
				{
					Cmd: selExtWinIsPrivate,
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return false },
				},
			},
		)
		if darwinExtClassesErr != nil {
			return
		}

		// 3. GguiWKExtTab: WKWebExtensionTab.
		clsGguiWKExtTab, darwinExtClassesErr = objc.RegisterClass(
			"GguiWKExtTab",
			r.clsNSObject,
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selExtTabWebView,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
						tab := lookupExtTab(self)
						if tab == nil || tab.view == nil {
							return 0
						}
						return tab.view.liveWebView()
					},
				},
				{
					Cmd: selExtTabWindow,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
						tab := lookupExtTab(self)
						if tab == nil || tab.profile == nil {
							return 0
						}
						return tab.profile.windowObj
					},
				},
				{
					Cmd: selExtTabIsSelected,
					Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) bool {
						tab := lookupExtTab(self)
						if tab == nil || tab.profile == nil {
							return false
						}
						tab.profile.mu.Lock()
						sel := tab.profile.activeTab == tab
						tab.profile.mu.Unlock()
						return sel
					},
				},
				{
					Cmd: selExtTabShouldGrantOnGesture,
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return true },
				},
			},
		)
	})
	return darwinExtClassesErr
}

func lookupExtProfileByDelegate(id objc.ID) *darwinExtProfile {
	darwinExtMu.RLock()
	p := extProfileByDel[id]
	darwinExtMu.RUnlock()
	return p
}

func lookupExtProfileByWindow(id objc.ID) *darwinExtProfile {
	darwinExtMu.RLock()
	p := extProfileByWindow[id]
	darwinExtMu.RUnlock()
	return p
}

func lookupExtTab(id objc.ID) *darwinExtTab {
	darwinExtMu.RLock()
	t := extTabByObj[id]
	darwinExtMu.RUnlock()
	return t
}

func getOrCreateExtProfileOnMain(r *darwinRuntime, profileID string) (*darwinExtProfile, error) {
	if profileID == "" {
		return nil, errors.New("webview: empty extension profile ID")
	}
	if err := ensureDarwinExtClasses(); err != nil {
		return nil, err
	}
	darwinExtMu.Lock()
	if existing, ok := extProfiles[profileID]; ok {
		darwinExtMu.Unlock()
		return existing, nil
	}
	darwinExtMu.Unlock()

	uuidBytes := storeUUIDBytes("ext-profile:" + profileID)
	nsUUID := r.clsNSUUID.Send(cocoa.SelAlloc).Send(selInitWithUUIDBytes, unsafe.Pointer(&uuidBytes[0]))
	if nsUUID == 0 {
		return nil, errors.New("webview: failed to allocate NSUUID for extension profile")
	}
	defer nsUUID.Send(cocoa.SelRelease)

	cfg := r.clsWKWebExtensionCtrlCfg.Send(selExtCtrlCfgWithIdentifier, nsUUID)
	if cfg == 0 {
		return nil, errors.New("webview: failed to create WKWebExtensionControllerConfiguration")
	}
	// Inject the Chrome/Firefox compatibility shim at DocumentStart into all
	// extension-owned WebViews (background scripts, popups, options pages).
	if baseWVCfg := cfg.Send(selExtWebViewConfiguration); baseWVCfg != 0 {
		if ucc := baseWVCfg.Send(selUserContentController); ucc != 0 {
			script := r.clsWKUserScript.Send(cocoa.SelAlloc).Send(
				selInitUserScript,
				cocoa.String(resolvedWebExtensionCompatShimScript()),
				wkUserScriptInjectionTimeAtDocumentStart,
				false,
			)
			ucc.Send(selAddUserScript, script)
			script.Send(cocoa.SelRelease)
		}
		cfg.Send(selExtSetWebViewConfiguration, baseWVCfg)
	}
	ctrl := r.clsWKWebExtensionCtrl.Send(cocoa.SelAlloc).Send(selExtCtrlInitWithCfg, cfg)
	if ctrl == 0 {
		return nil, errors.New("webview: failed to allocate WKWebExtensionController")
	}
	del := objc.ID(clsGguiWKExtDelegate).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	winObj := objc.ID(clsGguiWKExtWindow).Send(cocoa.SelAlloc).Send(cocoa.SelInit)

	p := &darwinExtProfile{
		id:         profileID,
		controller: ctrl,
		delegate:   del,
		windowObj:  winObj,
		entries:    map[string]*darwinExtEntry{},
		optWindows: map[string]*darwinExtOptWindow{},
	}

	darwinExtMu.Lock()
	if existing, ok := extProfiles[profileID]; ok {
		darwinExtMu.Unlock()
		ctrl.Send(cocoa.SelRelease)
		del.Send(cocoa.SelRelease)
		winObj.Send(cocoa.SelRelease)
		return existing, nil
	}
	extProfiles[profileID] = p
	extProfileByDel[del] = p
	extProfileByWindow[winObj] = p
	darwinExtMu.Unlock()

	ctrl.Send(selExtCtrlSetDelegate, del)
	ctrl.Send(selExtCtrlDidOpenWindow, winObj)
	ctrl.Send(selExtCtrlDidFocusWindow, winObj)
	return p, nil
}

func (p *darwinExtProfile) presentActionPopoverOnMain(action objc.ID) {
	if p == nil || action == 0 || !objc.Send[bool](action, selExtActionPresentsPopup) {
		return
	}
	popover := action.Send(selExtActionPopupPopover)
	if popover == 0 {
		return
	}

	p.mu.Lock()
	v := p.anchorView
	anchor := p.anchorRect
	if v == nil && p.activeTab != nil {
		v = p.activeTab.view
	}
	p.mu.Unlock()

	if v == nil {
		if assocTabObj := action.Send(selExtActionAssociatedTab); assocTabObj != 0 {
			if tab := lookupExtTab(assocTabObj); tab != nil {
				v = tab.view
			}
		}
	}
	if v == nil {
		return
	}

	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	contentView := objc.ID(v.target.ContentView)
	clipView := v.clipView
	v.mu.Unlock()

	targetView := contentView
	if targetView == 0 {
		targetView = clipView
	}
	if targetView == 0 {
		return
	}

	bounds := objc.Send[cocoa.Rect](targetView, cocoa.SelBounds)
	var rect cocoa.Rect
	if !anchor.Empty() && targetView == contentView {
		rect = cocoa.Rect{
			Origin: cocoa.Point{
				X: float64(anchor.Min.X),
				Y: bounds.Size.H - float64(anchor.Max.Y),
			},
			Size: cocoa.Size{
				W: float64(anchor.Dx()),
				H: float64(anchor.Dy()),
			},
		}
	} else {
		// Fallback anchor near the top-right corner of the target view.
		rect = cocoa.Rect{
			Origin: cocoa.Point{X: max(0, bounds.Size.W-48), Y: max(0, bounds.Size.H-36)},
			Size:   cocoa.Size{W: 32, H: 28},
		}
	}
	popover.Send(selPopoverShowRelativeToRect, rect, targetView, nsRectEdgeMinY)
}

func (p *darwinExtProfile) openOptionsWindowOnMain(r *darwinRuntime, extCtx objc.ID) {
	if p == nil || r == nil || extCtx == 0 || r.clsNSWindow == 0 {
		return
	}
	extID := cocoa.GoString(extCtx.Send(selExtUniqueIdentifier))
	if extID == "" {
		extID = fmt.Sprintf("ctx:%#x", extCtx)
	}
	p.mu.Lock()
	existing := p.optWindows[extID]
	p.mu.Unlock()
	if existing != nil && existing.win != 0 {
		existing.win.Send(selWindowMakeKeyAndOrderFront, uintptr(0))
		return
	}

	optURL := extCtx.Send(selExtOptionsPageURL)
	wkCfg := extCtx.Send(selExtWebViewConfiguration)
	if optURL == 0 || wkCfg == 0 {
		return
	}
	rect := cocoa.Rect{Size: cocoa.Size{W: 720, H: 540}}
	win := r.clsNSWindow.Send(cocoa.SelAlloc).Send(
		selWindowInitContentRectStyle,
		rect,
		nsWindowStyleOptions,
		nsBackingStoreBuffered,
		false,
	)
	if win == 0 {
		return
	}
	win.Send(selWindowSetReleasedWhenClosed, false)
	title := "Extension Options"
	if ext := extCtx.Send(selExtWebExtension); ext != 0 {
		if dn := cocoa.GoString(ext.Send(selExtDisplayName)); dn != "" {
			title = dn + " — Options"
		}
	}
	win.Send(selWindowSetTitle, cocoa.String(title))

	wv := objc.ID(r.clsWKWebView).Send(cocoa.SelAlloc).Send(selInitWithFrameConfig, rect, wkCfg)
	if wv == 0 {
		win.Send(cocoa.SelRelease)
		return
	}
	if r.supportsInspectable {
		wv.Send(selSetInspectable, true)
	}
	win.Send(selWindowSetContentView, wv)
	wv.Send(cocoa.SelRelease) // retained by win's contentView
	req := r.clsNSURLRequest.Send(selRequestWithURL, optURL)
	wv.Send(selLoadRequest, req)

	entry := &darwinExtOptWindow{win: win}
	entry.cancelObserve = cocoa.ObserveNotification(
		cocoa.CenterDefault,
		"NSWindowWillCloseNotification",
		win,
		func(_ objc.ID) {
			p.releaseOptionsWindowOnMain(extID, entry)
		},
	)

	p.mu.Lock()
	if p.optWindows == nil {
		p.optWindows = map[string]*darwinExtOptWindow{}
	}
	p.optWindows[extID] = entry
	p.mu.Unlock()

	win.Send(selWindowCenter)
	win.Send(selWindowMakeKeyAndOrderFront, uintptr(0))
}

func (p *darwinExtProfile) releaseOptionsWindowOnMain(extID string, entry *darwinExtOptWindow) {
	if p == nil || entry == nil {
		return
	}
	p.mu.Lock()
	if cur, ok := p.optWindows[extID]; ok && cur == entry {
		delete(p.optWindows, extID)
	}
	win := entry.win
	entry.win = 0
	cancel := entry.cancelObserve
	entry.cancelObserve = nil
	p.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if win != 0 {
		// Autorelease rather than synchronous release so NSWindow stays alive
		// while [NSWindow close] unwinds on the stack.
		win.Send(cocoa.SelAutorelease)
	}
}

func (p *darwinExtProfile) closeOptionsWindowOnMain(extID string) {
	if p == nil || extID == "" {
		return
	}
	p.mu.Lock()
	entry := p.optWindows[extID]
	var win objc.ID
	if entry != nil {
		win = entry.win
	}
	p.mu.Unlock()
	if entry == nil {
		return
	}
	if win != 0 {
		win.Send(selWindowClose)
	}
	p.releaseOptionsWindowOnMain(extID, entry)
}

// ExtensionsAvailable implements ExtensionDriver on darwinDriver.
func (d *darwinDriver) ExtensionsAvailable() bool {
	return d.Available() && loadDarwinRuntime().supportsWebExtensions
}

// SetExtensionHooks implements ExtensionDriver on darwinDriver.
func (d *darwinDriver) SetExtensionHooks(profileID string, hooks ExtensionHooks) {
	if !d.ExtensionsAvailable() || profileID == "" {
		return
	}
	runOnMain(func() {
		p, err := getOrCreateExtProfileOnMain(loadDarwinRuntime(), profileID)
		if err != nil {
			return
		}
		p.mu.Lock()
		p.hooks = hooks
		p.mu.Unlock()
	})
}

// SyncExtensions implements ExtensionDriver on darwinDriver.
func (d *darwinDriver) SyncExtensions(ctx context.Context, profileID string, specs []ExtensionSpec) ([]ExtensionInfo, error) {
	if isMainThread() {
		return nil, errOnMainThread
	}
	if !d.ExtensionsAvailable() {
		return nil, errors.ErrUnsupported
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()

	// Normalize specs and build lookup map.
	wantByID := make(map[string]ExtensionSpec, len(specs))
	wantOrder := make([]string, 0, len(specs))
	for _, s := range specs {
		id := strings.TrimSpace(s.ID)
		p := filepath.Clean(strings.TrimSpace(s.Path))
		if id == "" || p == "" {
			continue
		}
		if _, dup := wantByID[id]; dup {
			continue
		}
		wantByID[id] = ExtensionSpec{ID: id, Path: p}
		wantOrder = append(wantOrder, id)
	}

	var (
		profile    *darwinExtProfile
		profileErr error
		toLoad     []ExtensionSpec
	)
	err := callOnMainCtx(ctx, func() {
		r := loadDarwinRuntime()
		p, perr := getOrCreateExtProfileOnMain(r, profileID)
		if perr != nil {
			profileErr = perr
			return
		}
		profile = p

		// Unload extensions that were removed or whose path changed.
		p.mu.Lock()
		var unload []*darwinExtEntry
		for id, ent := range p.entries {
			want, keep := wantByID[id]
			if !keep || want.Path != ent.path {
				unload = append(unload, ent)
				delete(p.entries, id)
			}
		}
		for _, id := range wantOrder {
			if _, loaded := p.entries[id]; !loaded {
				toLoad = append(toLoad, wantByID[id])
			}
		}
		p.order = slices.Clone(wantOrder)
		p.mu.Unlock()

		for _, ent := range unload {
			p.closeOptionsWindowOnMain(ent.id)
			var errID objc.ID
			p.controller.Send(selExtCtrlUnloadContextError, ent.ctx, unsafe.Pointer(&errID))
			ent.ctx.Send(cocoa.SelRelease)
		}
	})
	if err != nil {
		return nil, err
	}
	if profileErr != nil {
		return nil, profileErr
	}

	// Load each new/changed extension asynchronously via WKWebExtension.
	r := loadDarwinRuntime()
	var loadErrs []string
	for _, spec := range toLoad {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := loadOneDarwinExtension(ctx, r, profile, spec); err != nil {
			loadErrs = append(loadErrs, fmt.Sprintf("%s: %v", spec.ID, err))
		}
	}

	infos, err := d.LoadedExtensions(ctx, profileID)
	if err != nil {
		return nil, err
	}
	if len(loadErrs) > 0 {
		return infos, errors.New(strings.Join(loadErrs, "; "))
	}
	return infos, nil
}

func releaseDarwinExtObj(id objc.ID) {
	if id == 0 {
		return
	}
	postMain(
		func() { id.Send(cocoa.SelRelease) },
		func() { id.Send(cocoa.SelRelease) },
	)
}

func loadOneDarwinExtension(ctx context.Context, r *darwinRuntime, profile *darwinExtProfile, spec ExtensionSpec) error {
	st, statErr := os.Stat(spec.Path)
	if statErr != nil {
		return statErr
	}
	isDir := st.IsDir()

	type loadResult struct {
		ext objc.ID // retained
		err error
	}
	var (
		handoffMu sync.Mutex
		abandoned bool
		delivered bool
	)
	ch := make(chan loadResult, 1)
	if err := callOnMainCtx(ctx, func() {
		fileURL := r.clsNSURL.Send(selFileURLWithPathIsDir, cocoa.String(spec.Path), isDir)
		if fileURL == 0 {
			handoffMu.Lock()
			if !abandoned && !delivered {
				delivered = true
				ch <- loadResult{err: fmt.Errorf("invalid extension path %q", spec.Path)}
			}
			handoffMu.Unlock()
			return
		}
		blk := objc.NewBlock(func(_ objc.Block, ext objc.ID, errID objc.ID) {
			handoffMu.Lock()
			if abandoned || delivered {
				handoffMu.Unlock()
				// Caller cancelled before completion; do not retain ext.
				return
			}
			delivered = true
			var lr loadResult
			if errID != 0 {
				lr.err = errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))
			} else if ext == 0 {
				lr.err = errors.New("WKWebExtension returned nil")
			} else {
				lr.ext = ext.Send(cocoa.SelRetain)
			}
			ch <- lr
			handoffMu.Unlock()
		})
		r.clsWKWebExtension.Send(selExtWithResourceBaseURL, fileURL, blk)
		blk.Release()
	}); err != nil {
		return err
	}

	var res loadResult
	select {
	case <-ctx.Done():
		handoffMu.Lock()
		abandoned = true
		wasDelivered := delivered
		handoffMu.Unlock()
		if wasDelivered {
			if lr := <-ch; lr.ext != 0 {
				releaseDarwinExtObj(lr.ext)
			}
		}
		return ctx.Err()
	case res = <-ch:
	}
	if res.err != nil {
		return res.err
	}

	var (
		released   atomic.Bool
		installErr error
	)
	if err := callOnMainCtx(ctx, func() {
		defer func() {
			if released.CompareAndSwap(false, true) {
				res.ext.Send(cocoa.SelRelease)
			}
		}()
		extCtx := r.clsWKWebExtensionContext.Send(selExtContextForExtension, res.ext)
		if extCtx == 0 {
			installErr = errors.New("WKWebExtensionContext allocation failed")
			return
		}
		extCtx.Send(selExtSetUniqueIdentifier, cocoa.String(spec.ID))
		if r.supportsInspectable {
			extCtx.Send(selSetInspectable, true)
		}
		extCtx.Send(selExtSetHasAccessToPrivateData, true)

		grantExtensionPermissionsOnMain(res.ext, extCtx)

		var errID objc.ID
		ok := objc.Send[bool](profile.controller, selExtCtrlLoadContextError, extCtx, unsafe.Pointer(&errID))
		if !ok {
			if errID != 0 {
				installErr = errors.New(cocoa.GoString(errID.Send(selLocalizedDescription)))
			} else {
				installErr = errors.New("WKWebExtensionController loadExtensionContext failed")
			}
			return
		}
		extCtx.Send(cocoa.SelRetain)
		profile.mu.Lock()
		old := profile.entries[spec.ID]
		profile.entries[spec.ID] = &darwinExtEntry{
			id:   spec.ID,
			path: spec.Path,
			ctx:  extCtx,
		}
		profile.mu.Unlock()
		if old != nil {
			profile.closeOptionsWindowOnMain(spec.ID)
			var uErr objc.ID
			profile.controller.Send(selExtCtrlUnloadContextError, old.ctx, unsafe.Pointer(&uErr))
			old.ctx.Send(cocoa.SelRelease)
		}
	}); err != nil {
		if released.CompareAndSwap(false, true) {
			releaseDarwinExtObj(res.ext)
		}
		return err
	}
	return installErr
}

func grantExtensionPermissionsOnMain(ext, extCtx objc.ID) {
	if ext == 0 || extCtx == 0 {
		return
	}
	grantSet := func(set objc.ID, sel objc.SEL) {
		if set == 0 {
			return
		}
		arr := set.Send(selAllObjects)
		if arr == 0 {
			return
		}
		n := objc.Send[uint](arr, selArrayCount)
		for i := range n {
			item := arr.Send(selArrayObjectAtIndex, i)
			if item != 0 {
				extCtx.Send(sel, wkWebExtPermGrantedExplicitly, item)
			}
		}
	}
	grantSet(ext.Send(selExtRequestedPermissions), selExtSetPermStatusForPerm)
	grantSet(ext.Send(selExtRequestedPermMatchPatterns), selExtSetPermStatusForMatchPattern)
	grantSet(ext.Send(selExtAllRequestedMatchPatterns), selExtSetPermStatusForMatchPattern)
}

// LoadedExtensions implements ExtensionDriver on darwinDriver.
func (d *darwinDriver) LoadedExtensions(ctx context.Context, profileID string) ([]ExtensionInfo, error) {
	if isMainThread() {
		return nil, errOnMainThread
	}
	if !d.ExtensionsAvailable() {
		return nil, errors.ErrUnsupported
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()

	var infos []ExtensionInfo
	err := callOnMainCtx(ctx, func() {
		darwinExtMu.RLock()
		p := extProfiles[profileID]
		darwinExtMu.RUnlock()
		if p == nil {
			return
		}
		p.mu.Lock()
		entries := make([]*darwinExtEntry, 0, len(p.entries))
		seen := map[string]bool{}
		for _, id := range p.order {
			if ent, ok := p.entries[id]; ok {
				entries = append(entries, ent)
				seen[id] = true
			}
		}
		for id, ent := range p.entries {
			if !seen[id] {
				entries = append(entries, ent)
			}
		}
		activeTab := p.activeTab
		p.mu.Unlock()

		var tabObj objc.ID
		if activeTab != nil {
			tabObj = activeTab.obj
		}
		for _, ent := range entries {
			infos = append(infos, inspectDarwinExtEntryOnMain(ent, tabObj))
		}
	})
	if err != nil {
		return nil, err
	}
	return infos, nil
}

func inspectDarwinExtEntryOnMain(ent *darwinExtEntry, tabObj objc.ID) ExtensionInfo {
	info := ExtensionInfo{
		ID:   ent.id,
		Path: ent.path,
	}
	ext := ent.ctx.Send(selExtWebExtension)
	if ext != 0 {
		info.Name = cocoa.GoString(ext.Send(selExtDisplayName))
		info.Version = cocoa.GoString(ext.Send(selExtVersion))
		info.Description = cocoa.GoString(ext.Send(selExtDisplayDescription))
		info.ActionLabel = cocoa.GoString(ext.Send(selExtDisplayActionLabel))
		info.HasOptionsPage = objc.Send[bool](ext, selExtHasOptionsPage)

		iconSize := cocoa.Size{W: 32, H: 32}
		nsImg := ext.Send(selExtActionIconForSize, iconSize)
		if nsImg == 0 {
			nsImg = ext.Send(selExtIconForSize, iconSize)
		}
		if nsImg != 0 {
			if rgba, err := nsImageToRGBA(nsImg); err == nil {
				info.Icon = rgba
			}
		}

		info.Permissions = nsSetStrings(ext.Send(selExtRequestedPermissions), false)
		info.HostPatterns = nsSetStrings(ext.Send(selExtAllRequestedMatchPatterns), true)
	}
	if optURL := ent.ctx.Send(selExtOptionsPageURL); optURL != 0 {
		info.OptionsURL = cocoa.GoString(optURL.Send(selAbsoluteString))
	}
	if action := ent.ctx.Send(selExtActionForTab, tabObj); action != 0 {
		if lbl := cocoa.GoString(action.Send(selExtActionLabel)); lbl != "" {
			info.ActionLabel = lbl
		}
		info.BadgeText = cocoa.GoString(action.Send(selExtActionBadgeText))
		info.HasPopup = objc.Send[bool](action, selExtActionPresentsPopup)
		if info.Icon == nil {
			if nsImg := action.Send(selExtIconForSize, cocoa.Size{W: 32, H: 32}); nsImg != 0 {
				if rgba, err := nsImageToRGBA(nsImg); err == nil {
					info.Icon = rgba
				}
			}
		}
	}
	if errArr := ent.ctx.Send(selExtErrors); errArr != 0 {
		n := objc.Send[uint](errArr, selArrayCount)
		for i := range n {
			if e := errArr.Send(selArrayObjectAtIndex, i); e != 0 {
				if msg := cocoa.GoString(e.Send(selLocalizedDescription)); msg != "" {
					info.Errors = append(info.Errors, msg)
				}
			}
		}
	}
	return info
}

func nsSetStrings(set objc.ID, viaStringMethod bool) []string {
	if set == 0 {
		return nil
	}
	arr := set.Send(selAllObjects)
	if arr == 0 {
		return nil
	}
	n := objc.Send[uint](arr, selArrayCount)
	out := make([]string, 0, n)
	for i := range n {
		item := arr.Send(selArrayObjectAtIndex, i)
		if item == 0 {
			continue
		}
		var s string
		if viaStringMethod {
			s = cocoa.GoString(item.Send(selString))
		} else {
			s = cocoa.GoString(item)
		}
		if s != "" {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

func (v *darwinView) attachExtensionTabOnMain(p *darwinExtProfile) {
	if p == nil || clsGguiWKExtTab == 0 {
		return
	}
	obj := objc.ID(clsGguiWKExtTab).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	if obj == 0 {
		return
	}
	tab := &darwinExtTab{
		obj:     obj,
		view:    v,
		profile: p,
	}
	darwinExtMu.Lock()
	extTabByObj[obj] = tab
	darwinExtMu.Unlock()

	p.mu.Lock()
	prev := p.activeTab
	p.tabs = append(p.tabs, tab)
	p.activeTab = tab
	p.mu.Unlock()

	v.mu.Lock()
	v.extProfile = p
	v.extTab = tab
	v.mu.Unlock()

	p.controller.Send(selExtCtrlDidOpenTab, obj)
	var prevObj objc.ID
	if prev != nil {
		prevObj = prev.obj
	}
	p.controller.Send(selExtCtrlDidActivateTabPrev, obj, prevObj)
}

func (v *darwinView) activateExtensionTabOnMain() {
	v.mu.Lock()
	p := v.extProfile
	tab := v.extTab
	closed := v.closed
	v.mu.Unlock()
	if closed || p == nil || tab == nil {
		return
	}
	p.mu.Lock()
	prev := p.activeTab
	if prev == tab {
		p.mu.Unlock()
		return
	}
	p.activeTab = tab
	p.mu.Unlock()

	var prevObj objc.ID
	if prev != nil {
		prevObj = prev.obj
	}
	p.controller.Send(selExtCtrlDidActivateTabPrev, tab.obj, prevObj)
}

func (v *darwinView) detachExtensionTabOnMain() {
	v.mu.Lock()
	p := v.extProfile
	tab := v.extTab
	v.extProfile = nil
	v.extTab = nil
	v.mu.Unlock()
	if p == nil || tab == nil {
		return
	}
	p.mu.Lock()
	p.tabs = slices.DeleteFunc(p.tabs, func(t *darwinExtTab) bool { return t == tab })
	if p.activeTab == tab {
		if len(p.tabs) > 0 {
			p.activeTab = p.tabs[len(p.tabs)-1]
		} else {
			p.activeTab = nil
		}
	}
	if p.anchorView == v {
		p.anchorView = nil
	}
	p.mu.Unlock()

	p.controller.Send(selExtCtrlDidCloseTabWindowIsClosing, tab.obj, false)

	darwinExtMu.Lock()
	delete(extTabByObj, tab.obj)
	darwinExtMu.Unlock()

	tab.obj.Send(cocoa.SelRelease)
	tab.obj = 0
}

// TriggerExtensionAction implements ExtensionActionView on *darwinView.
func (v *darwinView) TriggerExtensionAction(ctx context.Context, extensionID string, anchorRect image.Rectangle) error {
	if isMainThread() {
		return errOnMainThread
	}
	if !v.rt.supportsWebExtensions {
		return errors.ErrUnsupported
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()

	var actErr error
	err := callOnMainCtx(ctx, func() {
		v.mu.Lock()
		closed := v.closed
		p := v.extProfile
		tab := v.extTab
		v.mu.Unlock()
		if closed {
			actErr = errViewClosed
			return
		}
		if p == nil || tab == nil {
			actErr = errors.New("webview: view has no active extension profile")
			return
		}
		p.mu.Lock()
		ent := p.entries[extensionID]
		p.anchorView = v
		p.anchorRect = anchorRect
		p.mu.Unlock()
		if ent == nil || ent.ctx == 0 {
			actErr = fmt.Errorf("webview: extension %q is not loaded", extensionID)
			return
		}
		v.activateExtensionTabOnMain()
		ent.ctx.Send(selExtUserGesturePerformedInTab, tab.obj)
		action := ent.ctx.Send(selExtActionForTab, tab.obj)
		if action != 0 && objc.Send[bool](action, selExtActionPresentsPopup) {
			p.presentActionPopoverOnMain(action)
			return
		}
		ent.ctx.Send(selExtPerformActionForTab, tab.obj)
	})
	if err != nil {
		return err
	}
	return actErr
}

// OpenExtensionOptions implements ExtensionActionView on *darwinView.
func (v *darwinView) OpenExtensionOptions(ctx context.Context, extensionID string) error {
	if isMainThread() {
		return errOnMainThread
	}
	if !v.rt.supportsWebExtensions {
		return errors.ErrUnsupported
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()

	var optErr error
	err := callOnMainCtx(ctx, func() {
		v.mu.Lock()
		closed := v.closed
		p := v.extProfile
		v.mu.Unlock()
		if closed {
			optErr = errViewClosed
			return
		}
		if p == nil {
			optErr = errors.New("webview: view has no active extension profile")
			return
		}
		p.mu.Lock()
		ent := p.entries[extensionID]
		p.mu.Unlock()
		if ent == nil || ent.ctx == 0 {
			optErr = fmt.Errorf("webview: extension %q is not loaded", extensionID)
			return
		}
		if ent.ctx.Send(selExtOptionsPageURL) == 0 {
			optErr = fmt.Errorf("webview: extension %q has no options page", extensionID)
			return
		}
		p.openOptionsWindowOnMain(v.rt, ent.ctx)
	})
	if err != nil {
		return err
	}
	return optErr
}

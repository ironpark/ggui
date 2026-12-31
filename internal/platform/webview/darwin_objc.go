//go:build darwin && !ios

package webview

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

const (
	// NSWindowOrderingMode.
	nsWindowBelow int64 = -1

	// WKNavigationActionPolicy.
	wkNavigationActionPolicyCancel int64 = 0
	wkNavigationActionPolicyAllow  int64 = 1

	// WKPermissionDecision.
	wkPermissionDecisionPrompt int64 = 0
	wkPermissionDecisionGrant  int64 = 1
	wkPermissionDecisionDeny   int64 = 2

	// WKUserScriptInjectionTime.
	wkUserScriptInjectionTimeAtDocumentStart int64 = 0

	// NSURLSessionAuthChallengeDisposition.
	nsURLSessionAuthChallengeUseCredential          int64 = 0
	nsURLSessionAuthChallengePerformDefaultHandling int64 = 1
	nsURLSessionAuthChallengeCancelChallenge        int64 = 2

	// NSKeyValueObservingOptions.
	nsKeyValueObservingOptionNew uint64 = 1 << 0

	// NSURLErrorCancelled.
	nsURLErrorCancelled int64 = -999

	// NSModalResponse.
	nsModalResponseCancel int64 = 0
	nsModalResponseOK     int64 = 1

	// CGBitmapInfo for premultiplied RGBA8 big-endian (matches Go image.RGBA).
	cgImageAlphaPremultipliedLast uint32 = 1
	cgBitmapByteOrder32Big        uint32 = 4 << 12
)

type darwinRuntime struct {
	available             bool
	supportsPerViewProxy  bool
	supportsDataStoreID   bool
	supportsInspectable   bool
	supportsWebExtensions bool

	// Framework classes.
	clsNSObject               objc.Class
	clsNSView                 objc.Class
	clsNSWindow               objc.ID
	clsNSOpenPanel            objc.ID
	clsNSUUID                 objc.ID
	clsNSURL                  objc.ID
	clsNSURLRequest           objc.ID
	clsNSHTTPURLResponse      objc.ID
	clsNSData                 objc.ID
	clsNSDate                 objc.ID
	clsNSDictionary           objc.ID
	clsNSHTTPCookie           objc.ID
	clsNSNumber               objc.ID
	clsNSNull                 objc.ID
	clsNSString               objc.ID
	clsNSError                objc.ID
	clsNSURLCredential        objc.ID
	clsNSJSONSerialization    objc.ID
	clsWKWebView              objc.Class
	clsWKWebViewConfiguration objc.ID
	clsWKWebsiteDataStore     objc.ID
	clsWKUserScript           objc.ID
	clsWKContentRuleListStore objc.ID
	clsWKNavigationAction     objc.ID
	clsWKWebExtension         objc.ID
	clsWKWebExtensionContext  objc.ID
	clsWKWebExtensionCtrl     objc.ID
	clsWKWebExtensionCtrlCfg  objc.ID

	// Superclass IMPs on WKWebView (bypasses KVO dynamic subclass recursion).
	impWKPerformKeyEquivalent uintptr
	impWKKeyDown              uintptr
	impWKBecomeFirstResponder uintptr
	impWKResignFirstResponder uintptr

	// Network.framework C functions (macOS 14+ per-view proxy).
	nwEndpointCreateHost       func(host, port *byte) uintptr
	nwProxyConfigCreateHTTP    func(endpoint, tlsOpts uintptr) uintptr
	nwTLSCreateOptions         func() uintptr
	nwProxyConfigSetUserPass   func(cfg uintptr, user, pass *byte)
	nwProxyConfigSetFailover   func(cfg uintptr, allow bool)
	nwProxyConfigClearExcluded func(cfg uintptr)
	nwRelease                  func(obj uintptr)

	// Security.framework & CoreFoundation C functions.
	secTrustEvaluateWithError func(trust uintptr, errOut *uintptr) bool
	cfRetain                  func(cf uintptr) uintptr
	cfRelease                 func(cf uintptr)

	// CoreGraphics C functions (Snapshot).
	cgImageGetWidth       func(img uintptr) uint64
	cgImageGetHeight      func(img uintptr) uint64
	cgColorSpaceCreateRGB func() uintptr
	cgColorSpaceRelease   func(cs uintptr)
	cgBitmapContextCreate func(data unsafe.Pointer, w, h, bpc, bpr uint64, cs uintptr, info uint32) uintptr
	cgContextDrawImage    func(ctx uintptr, rect cocoa.Rect, img uintptr)
	cgContextRelease      func(ctx uintptr)
}

var (
	// Common selectors.
	selRespondsToSelector         = objc.RegisterName("respondsToSelector:")
	selInstancesRespondToSelector = objc.RegisterName("instancesRespondToSelector:")
	selSetWantsLayer              = objc.RegisterName("setWantsLayer:")
	selLayer                      = objc.RegisterName("layer")
	selSetMasksToBounds           = objc.RegisterName("setMasksToBounds:")
	selSetFrame                   = objc.RegisterName("setFrame:")
	selSetHidden                  = objc.RegisterName("setHidden:")
	selAddSubview                 = objc.RegisterName("addSubview:")
	selAddSubviewPositioned       = objc.RegisterName("addSubview:positioned:relativeTo:")
	selRemoveFromSuperview        = objc.RegisterName("removeFromSuperview")
	selUnregisterDraggedTypes     = objc.RegisterName("unregisterDraggedTypes")
	selMakeFirstResponder         = objc.RegisterName("makeFirstResponder:")
	selFirstResponder             = objc.RegisterName("firstResponder")
	selIsFlipped                  = objc.RegisterName("isFlipped")
	selDraggingEntered            = objc.RegisterName("draggingEntered:")
	selPerformKeyEquivalent       = objc.RegisterName("performKeyEquivalent:")
	selKeyDown                    = objc.RegisterName("keyDown:")
	selBecomeFirstResponder       = objc.RegisterName("becomeFirstResponder")
	selResignFirstResponder       = objc.RegisterName("resignFirstResponder")
	selKeyCode                    = objc.RegisterName("keyCode")
	selModifierFlags              = objc.RegisterName("modifierFlags")
	selIsARepeat                  = objc.RegisterName("isARepeat")
	selDescription                = objc.RegisterName("description")
	selLocalizedDescription       = objc.RegisterName("localizedDescription")
	selCode                       = objc.RegisterName("code")
	selNumberWithBool             = objc.RegisterName("numberWithBool:")
	selSetValueForKey             = objc.RegisterName("setValue:forKey:")
	selAddObserverForKeyPath      = objc.RegisterName("addObserver:forKeyPath:options:context:")
	selRemoveObserverForKeyPath   = objc.RegisterName("removeObserver:forKeyPath:")
	selObserveValueForKeyPath     = objc.RegisterName("observeValueForKeyPath:ofObject:change:context:")

	// NSUUID / NSURL / NSURLRequest / NSData / NSDictionary / NSJSONSerialization.
	selInitWithUUIDBytes            = objc.RegisterName("initWithUUIDBytes:")
	selURLWithString                = objc.RegisterName("URLWithString:")
	selAbsoluteString               = objc.RegisterName("absoluteString")
	selRequestWithURL               = objc.RegisterName("requestWithURL:")
	selURL                          = objc.RegisterName("URL")
	selHTTPMethod                   = objc.RegisterName("HTTPMethod")
	selHTTPBody                     = objc.RegisterName("HTTPBody")
	selAllHTTPHeaderFields          = objc.RegisterName("allHTTPHeaderFields")
	selAllKeys                      = objc.RegisterName("allKeys")
	selObjectForKey                 = objc.RegisterName("objectForKey:")
	selDataWithBytesLength          = objc.RegisterName("dataWithBytes:length:")
	selBytes                        = objc.RegisterName("bytes")
	selLength                       = objc.RegisterName("length")
	selDictionaryWithObjectsForKeys = objc.RegisterName("dictionaryWithObjects:forKeys:count:")
	selInitHTTPResponse             = objc.RegisterName("initWithURL:statusCode:HTTPVersion:headerFields:")
	selIsValidJSONObject            = objc.RegisterName("isValidJSONObject:")
	selDataWithJSONObject           = objc.RegisterName("dataWithJSONObject:options:error:")
	selErrorWithDomainCodeUserInfo  = objc.RegisterName("errorWithDomain:code:userInfo:")

	// NSImage -> CGImage.
	selCGImageForProposedRect = objc.RegisterName("CGImageForProposedRect:context:hints:")

	// NSDate / NSHTTPCookie / WKHTTPCookieStore selectors.
	selDateWithTimeIntervalSince1970 = objc.RegisterName("dateWithTimeIntervalSince1970:")
	selCookieWithProperties          = objc.RegisterName("cookieWithProperties:")
	selHTTPCookieStore               = objc.RegisterName("httpCookieStore")
	selSetCookieCompletion           = objc.RegisterName("setCookie:completionHandler:")
	selSetCookiesCompletion          = objc.RegisterName("setCookies:completionHandler:")
	selGetAllCookies                 = objc.RegisterName("getAllCookies:")
	selDeleteCookieCompletion        = objc.RegisterName("deleteCookie:completionHandler:")
	selArrayCount                    = objc.RegisterName("count")
	selArrayObjectAtIndex            = objc.RegisterName("objectAtIndex:")
	selAllObjects                    = objc.RegisterName("allObjects")
	selFileURLWithPathIsDir          = objc.RegisterName("fileURLWithPath:isDirectory:")
	selString                        = objc.RegisterName("string")

	// WebExtension selectors (macOS 15.4+).
	selSetWebExtensionController         = objc.RegisterName("setWebExtensionController:")
	selExtWithResourceBaseURL            = objc.RegisterName("extensionWithResourceBaseURL:completionHandler:")
	selExtDisplayName                    = objc.RegisterName("displayName")
	selExtVersion                        = objc.RegisterName("version")
	selExtDisplayDescription             = objc.RegisterName("displayDescription")
	selExtDisplayActionLabel             = objc.RegisterName("displayActionLabel")
	selExtHasOptionsPage                 = objc.RegisterName("hasOptionsPage")
	selExtIconForSize                    = objc.RegisterName("iconForSize:")
	selExtActionIconForSize              = objc.RegisterName("actionIconForSize:")
	selExtRequestedPermissions           = objc.RegisterName("requestedPermissions")
	selExtRequestedPermMatchPatterns     = objc.RegisterName("requestedPermissionMatchPatterns")
	selExtAllRequestedMatchPatterns      = objc.RegisterName("allRequestedMatchPatterns")
	selExtErrors                         = objc.RegisterName("errors")
	selExtContextForExtension            = objc.RegisterName("contextForExtension:")
	selExtSetUniqueIdentifier            = objc.RegisterName("setUniqueIdentifier:")
	selExtUniqueIdentifier               = objc.RegisterName("uniqueIdentifier")
	selExtSetHasAccessToPrivateData      = objc.RegisterName("setHasAccessToPrivateData:")
	selExtSetPermStatusForPerm           = objc.RegisterName("setPermissionStatus:forPermission:")
	selExtSetPermStatusForMatchPattern   = objc.RegisterName("setPermissionStatus:forMatchPattern:")
	selExtWebExtension                   = objc.RegisterName("webExtension")
	selExtOptionsPageURL                 = objc.RegisterName("optionsPageURL")
	selExtWebViewConfiguration           = objc.RegisterName("webViewConfiguration")
	selExtSetWebViewConfiguration        = objc.RegisterName("setWebViewConfiguration:")
	selExtActionForTab                   = objc.RegisterName("actionForTab:")
	selExtPerformActionForTab            = objc.RegisterName("performActionForTab:")
	selExtUserGesturePerformedInTab      = objc.RegisterName("userGesturePerformedInTab:")
	selExtCtrlCfgWithIdentifier          = objc.RegisterName("configurationWithIdentifier:")
	selExtCtrlInitWithCfg                = objc.RegisterName("initWithConfiguration:")
	selExtCtrlSetDelegate                = objc.RegisterName("setDelegate:")
	selExtCtrlLoadContextError           = objc.RegisterName("loadExtensionContext:error:")
	selExtCtrlUnloadContextError         = objc.RegisterName("unloadExtensionContext:error:")
	selExtCtrlDidOpenWindow              = objc.RegisterName("didOpenWindow:")
	selExtCtrlDidFocusWindow             = objc.RegisterName("didFocusWindow:")
	selExtCtrlDidOpenTab                 = objc.RegisterName("didOpenTab:")
	selExtCtrlDidCloseTabWindowIsClosing = objc.RegisterName("didCloseTab:windowIsClosing:")
	selExtCtrlDidActivateTabPrev         = objc.RegisterName("didActivateTab:previousActiveTab:")
	selExtActionLabel                    = objc.RegisterName("label")
	selExtActionBadgeText                = objc.RegisterName("badgeText")
	selExtActionPresentsPopup            = objc.RegisterName("presentsPopup")
	selExtActionPopupPopover             = objc.RegisterName("popupPopover")
	selExtActionAssociatedTab            = objc.RegisterName("associatedTab")
	selPopoverShowRelativeToRect         = objc.RegisterName("showRelativeToRect:ofView:preferredEdge:")
	selTabCfgURL                         = objc.RegisterName("url")
	selWindowInitContentRectStyle        = objc.RegisterName("initWithContentRect:styleMask:backing:defer:")
	selWindowSetTitle                    = objc.RegisterName("setTitle:")
	selWindowSetContentView              = objc.RegisterName("setContentView:")
	selWindowSetReleasedWhenClosed       = objc.RegisterName("setReleasedWhenClosed:")
	selWindowMakeKeyAndOrderFront        = objc.RegisterName("makeKeyAndOrderFront:")
	selWindowCenter                      = objc.RegisterName("center")
	selWindowClose                       = objc.RegisterName("close")

	// WebExtension delegate / window / tab protocol selectors.
	selExtDelOpenWindows          = objc.RegisterName("webExtensionController:openWindowsForExtensionContext:")
	selExtDelFocusedWindow        = objc.RegisterName("webExtensionController:focusedWindowForExtensionContext:")
	selExtDelOpenNewTab           = objc.RegisterName("webExtensionController:openNewTabUsingConfiguration:forExtensionContext:completionHandler:")
	selExtDelOpenOptionsPage      = objc.RegisterName("webExtensionController:openOptionsPageForExtensionContext:completionHandler:")
	selExtDelPromptPermissions    = objc.RegisterName("webExtensionController:promptForPermissions:inTab:forExtensionContext:completionHandler:")
	selExtDelPromptURLs           = objc.RegisterName("webExtensionController:promptForPermissionToAccessURLs:inTab:forExtensionContext:completionHandler:")
	selExtDelPromptMatchPatterns  = objc.RegisterName("webExtensionController:promptForPermissionMatchPatterns:inTab:forExtensionContext:completionHandler:")
	selExtDelDidUpdateAction      = objc.RegisterName("webExtensionController:didUpdateAction:forExtensionContext:")
	selExtDelPresentPopup         = objc.RegisterName("webExtensionController:presentPopupForAction:forExtensionContext:completionHandler:")
	selExtWinTabs                 = objc.RegisterName("tabsForWebExtensionContext:")
	selExtWinActiveTab            = objc.RegisterName("activeTabForWebExtensionContext:")
	selExtWinType                 = objc.RegisterName("windowTypeForWebExtensionContext:")
	selExtWinState                = objc.RegisterName("windowStateForWebExtensionContext:")
	selExtWinIsPrivate            = objc.RegisterName("isPrivateForWebExtensionContext:")
	selExtTabWebView              = objc.RegisterName("webViewForWebExtensionContext:")
	selExtTabWindow               = objc.RegisterName("windowForWebExtensionContext:")
	selExtTabIsSelected           = objc.RegisterName("isSelectedForWebExtensionContext:")
	selExtTabShouldGrantOnGesture = objc.RegisterName("shouldGrantPermissionsOnUserGestureForWebExtensionContext:")

	// WebKit selectors.
	selInitWithFrameConfig    = objc.RegisterName("initWithFrame:configuration:")
	selPreferences            = objc.RegisterName("preferences")
	selUserContentController  = objc.RegisterName("userContentController")
	selSetWebsiteDataStore    = objc.RegisterName("setWebsiteDataStore:")
	selDefaultDataStore       = objc.RegisterName("defaultDataStore")
	selNonPersistentDataStore = objc.RegisterName("nonPersistentDataStore")
	selDataStoreForIdentifier = objc.RegisterName("dataStoreForIdentifier:")
	selSetProxyConfigurations = objc.RegisterName("setProxyConfigurations:")
	selSetURLSchemeHandler    = objc.RegisterName("setURLSchemeHandler:forURLScheme:")
	selInitUserScript         = objc.RegisterName("initWithSource:injectionTime:forMainFrameOnly:")
	selAddUserScript          = objc.RegisterName("addUserScript:")
	selDefaultRuleStore       = objc.RegisterName("defaultStore")
	selCompileContentRuleList = objc.RegisterName("compileContentRuleListForIdentifier:encodedContentRuleList:completionHandler:")
	selAddContentRuleList     = objc.RegisterName("addContentRuleList:")
	selSetNavigationDelegate  = objc.RegisterName("setNavigationDelegate:")
	selSetUIDelegate          = objc.RegisterName("setUIDelegate:")
	selSetInspectable         = objc.RegisterName("setInspectable:")
	selSetCustomUserAgent     = objc.RegisterName("setCustomUserAgent:")
	selLoadRequest            = objc.RegisterName("loadRequest:")
	selLoadHTMLStringBaseURL  = objc.RegisterName("loadHTMLString:baseURL:")
	selReload                 = objc.RegisterName("reload")
	selStopLoading            = objc.RegisterName("stopLoading")
	selGoBack                 = objc.RegisterName("goBack")
	selGoForward              = objc.RegisterName("goForward")
	selSetPageZoom            = objc.RegisterName("setPageZoom:")
	selEvaluateJavaScript     = objc.RegisterName("evaluateJavaScript:completionHandler:")
	selTakeSnapshotWithConfig = objc.RegisterName("takeSnapshotWithConfiguration:completionHandler:")
	selTitle                  = objc.RegisterName("title")
	selIsLoading              = objc.RegisterName("isLoading")
	selEstimatedProgress      = objc.RegisterName("estimatedProgress")
	selCanGoBack              = objc.RegisterName("canGoBack")
	selCanGoForward           = objc.RegisterName("canGoForward")
	selRequest                = objc.RegisterName("request")
	selTargetFrame            = objc.RegisterName("targetFrame")
	selIsMainFrame            = objc.RegisterName("isMainFrame")
	selProtectionSpace        = objc.RegisterName("protectionSpace")
	selAuthenticationMethod   = objc.RegisterName("authenticationMethod")
	selServerTrust            = objc.RegisterName("serverTrust")
	selHost                   = objc.RegisterName("host")
	selCredentialForTrust     = objc.RegisterName("credentialForTrust:")
	selDidReceiveResponse     = objc.RegisterName("didReceiveResponse:")
	selDidReceiveData         = objc.RegisterName("didReceiveData:")
	selDidFinish              = objc.RegisterName("didFinish")
	selDidFailWithError       = objc.RegisterName("didFailWithError:")

	// Delegate method selectors.
	selDecidePolicyForNav      = objc.RegisterName("webView:decidePolicyForNavigationAction:decisionHandler:")
	selDidFailProvisionalNav   = objc.RegisterName("webView:didFailProvisionalNavigation:withError:")
	selDidFailNav              = objc.RegisterName("webView:didFailNavigation:withError:")
	selDidReceiveAuthChallenge = objc.RegisterName("webView:didReceiveAuthenticationChallenge:completionHandler:")
	selCreateWebViewWithConfig = objc.RegisterName("webView:createWebViewWithConfiguration:forNavigationAction:windowFeatures:")
	selWebViewDidClose         = objc.RegisterName("webViewDidClose:")
	selRequestMediaPermission  = objc.RegisterName("webView:requestMediaCapturePermissionForOrigin:initiatedByFrame:type:decisionHandler:")
	selRunOpenPanel            = objc.RegisterName("webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:")
	selStartURLSchemeTask      = objc.RegisterName("webView:startURLSchemeTask:")
	selStopURLSchemeTask       = objc.RegisterName("webView:stopURLSchemeTask:")

	// Open panel (WKOpenPanelParameters / NSOpenPanel) selectors.
	selAllowsMultipleSelection    = objc.RegisterName("allowsMultipleSelection")
	selAllowsDirectories          = objc.RegisterName("allowsDirectories")
	selOpenPanel                  = objc.RegisterName("openPanel")
	selSetCanChooseFiles          = objc.RegisterName("setCanChooseFiles:")
	selSetCanChooseDirectories    = objc.RegisterName("setCanChooseDirectories:")
	selSetAllowsMultipleSelection = objc.RegisterName("setAllowsMultipleSelection:")
	selBeginSheetModalForWindow   = objc.RegisterName("beginSheetModalForWindow:completionHandler:")
	selBeginWithCompletionHandler = objc.RegisterName("beginWithCompletionHandler:")
	selURLs                       = objc.RegisterName("URLs")
	selWindow                     = objc.RegisterName("window")
	selCancel                     = objc.RegisterName("cancel:")
)

var (
	rtOnce sync.Once
	rt     darwinRuntime
)

func loadDarwinRuntime() *darwinRuntime {
	rtOnce.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/WebKit.framework/WebKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
			return
		}
		nwLib, nwErr := purego.Dlopen("/System/Library/Frameworks/Network.framework/Network", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		secLib, _ := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		cfLib, _ := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		cgLib, _ := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		objcLib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}

		rt.clsNSObject = objc.GetClass("NSObject")
		rt.clsNSView = objc.GetClass("NSView")
		rt.clsNSWindow = objc.ID(objc.GetClass("NSWindow"))
		rt.clsNSOpenPanel = objc.ID(objc.GetClass("NSOpenPanel"))
		rt.clsNSUUID = objc.ID(objc.GetClass("NSUUID"))
		rt.clsNSURL = objc.ID(objc.GetClass("NSURL"))
		rt.clsNSURLRequest = objc.ID(objc.GetClass("NSURLRequest"))
		rt.clsNSHTTPURLResponse = objc.ID(objc.GetClass("NSHTTPURLResponse"))
		rt.clsNSData = objc.ID(objc.GetClass("NSData"))
		rt.clsNSDate = objc.ID(objc.GetClass("NSDate"))
		rt.clsNSDictionary = objc.ID(objc.GetClass("NSDictionary"))
		rt.clsNSHTTPCookie = objc.ID(objc.GetClass("NSHTTPCookie"))
		rt.clsNSNumber = objc.ID(objc.GetClass("NSNumber"))
		rt.clsNSNull = objc.ID(objc.GetClass("NSNull"))
		rt.clsNSString = objc.ID(objc.GetClass("NSString"))
		rt.clsNSError = objc.ID(objc.GetClass("NSError"))
		rt.clsNSURLCredential = objc.ID(objc.GetClass("NSURLCredential"))
		rt.clsNSJSONSerialization = objc.ID(objc.GetClass("NSJSONSerialization"))
		rt.clsWKWebView = objc.GetClass("WKWebView")
		rt.clsWKWebViewConfiguration = objc.ID(objc.GetClass("WKWebViewConfiguration"))
		rt.clsWKWebsiteDataStore = objc.ID(objc.GetClass("WKWebsiteDataStore"))
		rt.clsWKUserScript = objc.ID(objc.GetClass("WKUserScript"))
		rt.clsWKContentRuleListStore = objc.ID(objc.GetClass("WKContentRuleListStore"))
		rt.clsWKNavigationAction = objc.ID(objc.GetClass("WKNavigationAction"))
		rt.clsWKWebExtension = objc.ID(objc.GetClass("WKWebExtension"))
		rt.clsWKWebExtensionContext = objc.ID(objc.GetClass("WKWebExtensionContext"))
		rt.clsWKWebExtensionCtrl = objc.ID(objc.GetClass("WKWebExtensionController"))
		rt.clsWKWebExtensionCtrlCfg = objc.ID(objc.GetClass("WKWebExtensionControllerConfiguration"))
		if rt.clsWKWebView == 0 || rt.clsWKWebViewConfiguration == 0 {
			return
		}
		rt.supportsWebExtensions = rt.clsWKWebExtension != 0 &&
			rt.clsWKWebExtensionContext != 0 &&
			rt.clsWKWebExtensionCtrl != 0 &&
			rt.clsWKWebExtensionCtrlCfg != 0 &&
			objc.Send[bool](rt.clsWKWebViewConfiguration, selInstancesRespondToSelector, selSetWebExtensionController)

		var classGetMethodImpl func(cls objc.Class, sel objc.SEL) uintptr
		purego.RegisterLibFunc(&classGetMethodImpl, objcLib, "class_getMethodImplementation")
		rt.impWKPerformKeyEquivalent = classGetMethodImpl(rt.clsWKWebView, selPerformKeyEquivalent)
		rt.impWKKeyDown = classGetMethodImpl(rt.clsWKWebView, selKeyDown)
		rt.impWKBecomeFirstResponder = classGetMethodImpl(rt.clsWKWebView, selBecomeFirstResponder)
		rt.impWKResignFirstResponder = classGetMethodImpl(rt.clsWKWebView, selResignFirstResponder)

		rt.supportsDataStoreID = objc.Send[bool](rt.clsWKWebsiteDataStore, selRespondsToSelector, selDataStoreForIdentifier)
		rt.supportsInspectable = objc.Send[bool](objc.ID(rt.clsWKWebView), selInstancesRespondToSelector, selSetInspectable)
		hasProxySel := objc.Send[bool](rt.clsWKWebsiteDataStore, selInstancesRespondToSelector, selSetProxyConfigurations)

		if nwErr == nil && nwLib != 0 && hasProxySel {
			if sym, err := purego.Dlsym(nwLib, "nw_proxy_config_create_http_connect"); err == nil && sym != 0 {
				purego.RegisterLibFunc(&rt.nwEndpointCreateHost, nwLib, "nw_endpoint_create_host")
				purego.RegisterLibFunc(&rt.nwProxyConfigCreateHTTP, nwLib, "nw_proxy_config_create_http_connect")
				purego.RegisterLibFunc(&rt.nwProxyConfigSetUserPass, nwLib, "nw_proxy_config_set_username_and_password")
				purego.RegisterLibFunc(&rt.nwProxyConfigSetFailover, nwLib, "nw_proxy_config_set_failover_allowed")
				purego.RegisterLibFunc(&rt.nwProxyConfigClearExcluded, nwLib, "nw_proxy_config_clear_excluded_domains")
				purego.RegisterLibFunc(&rt.nwRelease, nwLib, "nw_release")
				if sym, err := purego.Dlsym(nwLib, "nw_tls_create_options"); err == nil && sym != 0 {
					purego.RegisterLibFunc(&rt.nwTLSCreateOptions, nwLib, "nw_tls_create_options")
				}
				rt.supportsPerViewProxy = true
			}
		}

		if secLib != 0 {
			if sym, err := purego.Dlsym(secLib, "SecTrustEvaluateWithError"); err == nil && sym != 0 {
				purego.RegisterLibFunc(&rt.secTrustEvaluateWithError, secLib, "SecTrustEvaluateWithError")
			}
		}
		if cfLib != 0 {
			if sym, err := purego.Dlsym(cfLib, "CFRelease"); err == nil && sym != 0 {
				purego.RegisterLibFunc(&rt.cfRelease, cfLib, "CFRelease")
			}
			if sym, err := purego.Dlsym(cfLib, "CFRetain"); err == nil && sym != 0 {
				purego.RegisterLibFunc(&rt.cfRetain, cfLib, "CFRetain")
			}
		}
		if cgLib != 0 {
			purego.RegisterLibFunc(&rt.cgImageGetWidth, cgLib, "CGImageGetWidth")
			purego.RegisterLibFunc(&rt.cgImageGetHeight, cgLib, "CGImageGetHeight")
			purego.RegisterLibFunc(&rt.cgColorSpaceCreateRGB, cgLib, "CGColorSpaceCreateDeviceRGB")
			purego.RegisterLibFunc(&rt.cgColorSpaceRelease, cgLib, "CGColorSpaceRelease")
			purego.RegisterLibFunc(&rt.cgBitmapContextCreate, cgLib, "CGBitmapContextCreate")
			purego.RegisterLibFunc(&rt.cgContextDrawImage, cgLib, "CGContextDrawImage")
			purego.RegisterLibFunc(&rt.cgContextRelease, cgLib, "CGContextRelease")
		}

		rt.available = true
	})
	return &rt
}

// callBlock invokes an Objective-C block passed from WebKit (e.g. a decision or
// completion handler) via its invoke function pointer at word offset 2.
func callBlock(block objc.Block, args ...uintptr) {
	if block == 0 {
		return
	}
	layout := *(**[3]uintptr)(unsafe.Pointer(&block))
	purego.SyscallN(layout[2], append([]uintptr{uintptr(block)}, args...)...)
	runtime.KeepAlive(block)
}

func cstr(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func nsDataFromBytes(b []byte) objc.ID {
	r := loadDarwinRuntime()
	if len(b) == 0 {
		return r.clsNSData.Send(cocoa.SelNew).Send(cocoa.SelAutorelease)
	}
	id := r.clsNSData.Send(selDataWithBytesLength, unsafe.Pointer(&b[0]), uint(len(b)))
	runtime.KeepAlive(b)
	return id
}

func goBytesFromNSData(data objc.ID) []byte {
	if data == 0 {
		return nil
	}
	n := objc.Send[uint](data, selLength)
	if n == 0 {
		return nil
	}
	p := objc.Send[*byte](data, selBytes)
	if p == nil {
		return nil
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(p, n))
	return out
}

// NSJSONWritingOptions.
const (
	nsJSONWritingFragmentsAllowed       uint = 1 << 2
	nsJSONWritingWithoutEscapingSlashes uint = 1 << 3
)

// nsObjectToJSON serializes an evaluateJavaScript: result as JSON text, as
// View.EvalJS promises: a string quoted, a number or boolean as its literal,
// an array or object serialized, and nil (undefined) or NSNull as "null".
func nsObjectToJSON(obj objc.ID) string {
	if obj == 0 {
		return "null"
	}
	r := loadDarwinRuntime()
	if objc.Send[bool](obj, cocoa.SelIsKindOfClass, r.clsNSNull) {
		return "null"
	}
	// NSJSONSerialization throws, which nothing here could catch, for an
	// object it cannot write (an NSDate, a NaN): ask first. isValidJSONObject:
	// wants an array or a dictionary at the top, so it is asked of [obj].
	if objc.Send[bool](r.clsNSJSONSerialization, selIsValidJSONObject, cocoa.Array([]objc.ID{obj})) {
		var errID objc.ID
		data := r.clsNSJSONSerialization.Send(selDataWithJSONObject, obj,
			nsJSONWritingFragmentsAllowed|nsJSONWritingWithoutEscapingSlashes, unsafe.Pointer(&errID))
		if data != 0 && errID == 0 {
			return string(goBytesFromNSData(data))
		}
	}
	if objc.Send[bool](obj, cocoa.SelIsKindOfClass, r.clsNSNumber) {
		return "null" // NaN and the infinities, as JSON.stringify writes them
	}
	b, err := json.Marshal(cocoa.GoString(obj.Send(selDescription)))
	if err != nil {
		return "null"
	}
	return string(b)
}

func nsImageToRGBA(nsImg objc.ID) (*image.RGBA, error) {
	if nsImg == 0 {
		return nil, errors.New("webview: empty snapshot image")
	}
	r := loadDarwinRuntime()
	if r.cgBitmapContextCreate == nil {
		return nil, errors.New("webview: CoreGraphics unavailable")
	}
	cgImg := uintptr(nsImg.Send(selCGImageForProposedRect, uintptr(0), uintptr(0), uintptr(0)))
	if cgImg == 0 {
		return nil, errors.New("webview: failed to extract CGImage from NSImage")
	}
	w := r.cgImageGetWidth(cgImg)
	h := r.cgImageGetHeight(cgImg)
	if w == 0 || h == 0 || w > 16384 || h > 16384 {
		return nil, fmt.Errorf("webview: invalid snapshot dimensions %dx%d", w, h)
	}
	rgba := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	cs := r.cgColorSpaceCreateRGB()
	if cs == 0 {
		return nil, errors.New("webview: failed to create RGB color space")
	}
	defer r.cgColorSpaceRelease(cs)

	ctx := r.cgBitmapContextCreate(
		unsafe.Pointer(&rgba.Pix[0]),
		w, h, 8, uint64(rgba.Stride),
		cs,
		cgImageAlphaPremultipliedLast|cgBitmapByteOrder32Big,
	)
	if ctx == 0 {
		return nil, errors.New("webview: failed to create bitmap context")
	}
	defer r.cgContextRelease(ctx)

	r.cgContextDrawImage(ctx, cocoa.Rect{
		Origin: cocoa.Point{X: 0, Y: 0},
		Size:   cocoa.Size{W: float64(w), H: float64(h)},
	}, cgImg)
	runtime.KeepAlive(rgba.Pix)
	return rgba, nil
}

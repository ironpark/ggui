//go:build darwin && !ios

package webview

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd"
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

	// CGBitmapInfo for premultiplied RGBA8 big-endian (matches Go image.RGBA).
	cgImageAlphaPremultipliedLast uint32 = 1
	cgBitmapByteOrder32Big        uint32 = 4 << 12
)

type darwinRuntime struct {
	available            bool
	supportsPerViewProxy bool
	supportsDataStoreID  bool
	supportsInspectable  bool

	// Framework classes.
	clsNSObject               objc.Class
	clsNSView                 objc.Class
	clsNSThread               objc.ID
	clsNSUUID                 objc.ID
	clsNSURL                  objc.ID
	clsNSURLRequest           objc.ID
	clsNSHTTPURLResponse      objc.ID
	clsNSData                 objc.ID
	clsNSDictionary           objc.ID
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

	// Superclass IMPs on WKWebView (bypasses KVO dynamic subclass recursion).
	impWKPerformKeyEquivalent uintptr
	impWKKeyDown              uintptr
	impWKBecomeFirstResponder uintptr
	impWKResignFirstResponder uintptr

	// Network.framework C functions (macOS 14+ per-view proxy).
	nwEndpointCreateHost       func(host, port *byte) uintptr
	nwProxyConfigCreateHTTP    func(endpoint, tlsOpts uintptr) uintptr
	nwProxyConfigSetUserPass   func(cfg uintptr, user, pass *byte)
	nwProxyConfigSetFailover   func(cfg uintptr, allow bool)
	nwProxyConfigClearExcluded func(cfg uintptr)
	nwRelease                  func(obj uintptr)

	// Security.framework & CoreFoundation C functions.
	secTrustEvaluateWithError func(trust uintptr, errOut *uintptr) bool
	cfRelease                 func(cf uintptr)

	// CoreGraphics C functions (Snapshot).
	cgImageGetWidth       func(img uintptr) uint64
	cgImageGetHeight      func(img uintptr) uint64
	cgColorSpaceCreateRGB func() uintptr
	cgColorSpaceRelease   func(cs uintptr)
	cgBitmapContextCreate func(data unsafe.Pointer, w, h, bpc, bpr uint64, cs uintptr, info uint32) uintptr
	cgContextDrawImage    func(ctx uintptr, rect cocoa.Rect, img uintptr)
	cgContextRelease      func(ctx uintptr)

	// libSystem GCD main-queue async dispatch (works in both ggwd.Run and NSRunLoop tests).
	dispatchMainQ uintptr
	dispatchAsync func(queue uintptr, block objc.Block)
}

var (
	// Common selectors.
	selIsMainThread               = objc.RegisterName("isMainThread")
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
	selInitWithDataEncoding         = objc.RegisterName("initWithData:encoding:")
	selErrorWithDomainCodeUserInfo  = objc.RegisterName("errorWithDomain:code:userInfo:")

	// NSImage -> CGImage.
	selCGImageForProposedRect = objc.RegisterName("CGImageForProposedRect:context:hints:")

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
	selStartURLSchemeTask      = objc.RegisterName("webView:startURLSchemeTask:")
	selStopURLSchemeTask       = objc.RegisterName("webView:stopURLSchemeTask:")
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
		rt.clsNSThread = objc.ID(objc.GetClass("NSThread"))
		rt.clsNSUUID = objc.ID(objc.GetClass("NSUUID"))
		rt.clsNSURL = objc.ID(objc.GetClass("NSURL"))
		rt.clsNSURLRequest = objc.ID(objc.GetClass("NSURLRequest"))
		rt.clsNSHTTPURLResponse = objc.ID(objc.GetClass("NSHTTPURLResponse"))
		rt.clsNSData = objc.ID(objc.GetClass("NSData"))
		rt.clsNSDictionary = objc.ID(objc.GetClass("NSDictionary"))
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
		if rt.clsWKWebView == 0 || rt.clsWKWebViewConfiguration == 0 {
			return
		}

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
		if sysLib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err == nil && sysLib != 0 {
			if q, err := purego.Dlsym(sysLib, "_dispatch_main_q"); err == nil && q != 0 {
				rt.dispatchMainQ = q
				purego.RegisterLibFunc(&rt.dispatchAsync, sysLib, "dispatch_async")
			}
		}

		rt.available = true
	})
	return &rt
}

// dispatchAsyncMain schedules fn asynchronously on macOS's main dispatch queue.
func dispatchAsyncMain(fn func()) {
	if fn == nil {
		return
	}
	r := loadDarwinRuntime()
	if r.dispatchMainQ == 0 || r.dispatchAsync == nil {
		go runOnMain(fn)
		return
	}
	blk := objc.NewBlock(func(_ objc.Block) {
		cocoa.WithAutoreleasePool(fn)
	})
	r.dispatchAsync(r.dispatchMainQ, blk)
	blk.Release()
}

// runOnMain executes fn synchronously on the macOS main thread.
// If already on the main thread (for example inside ggfx's SyncNextPresent hook
// or a main-thread test), fn runs inline inside a local autorelease pool without
// hopping through ggwd.RunOnMainThread.
func runOnMain(fn func()) {
	if fn == nil {
		return
	}
	r := loadDarwinRuntime()
	if r.clsNSThread != 0 && objc.Send[bool](r.clsNSThread, selIsMainThread) {
		cocoa.WithAutoreleasePool(fn)
		return
	}
	ran := false
	ggwd.RunOnMainThread(func() {
		ran = true
		cocoa.WithAutoreleasePool(fn)
	})
	if !ran && r.dispatchMainQ != 0 && r.dispatchAsync != nil {
		done := make(chan struct{})
		dispatchAsyncMain(func() {
			defer close(done)
			fn()
		})
		<-done
	}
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

func nsObjectToJSString(obj objc.ID) string {
	if obj == 0 {
		return ""
	}
	r := loadDarwinRuntime()
	if objc.Send[bool](obj, cocoa.SelIsKindOfClass, r.clsNSNull) {
		return ""
	}
	if objc.Send[bool](obj, cocoa.SelIsKindOfClass, r.clsNSString) {
		return cocoa.GoString(obj)
	}
	if objc.Send[bool](r.clsNSJSONSerialization, selIsValidJSONObject, obj) {
		var errID objc.ID
		data := r.clsNSJSONSerialization.Send(selDataWithJSONObject, obj, uint(0), unsafe.Pointer(&errID))
		if data != 0 && errID == 0 {
			return string(goBytesFromNSData(data))
		}
	}
	return cocoa.GoString(obj.Send(selDescription))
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

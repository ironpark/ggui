//go:build darwin && !ios

package webview

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
	"github.com/ironpark/ggwd"
	"github.com/ironpark/ggwd/native"
)

var (
	selMainRunLoop             = objc.RegisterName("mainRunLoop")
	selRunModeBeforeDate       = objc.RegisterName("runMode:beforeDate:")
	selDateWithTimeIntervalNow = objc.RegisterName("dateWithTimeIntervalSinceNow:")
	selSetActivationPolicy     = objc.RegisterName("setActivationPolicy:")
	selInitContentRectStyle    = objc.RegisterName("initWithContentRect:styleMask:backing:defer:")
	selSetContentView          = objc.RegisterName("setContentView:")
	selContentView             = objc.RegisterName("contentView")
	selFrame                   = objc.RegisterName("frame")
	selSuperview               = objc.RegisterName("superview")
	selSetReleasedWhenClosed   = objc.RegisterName("setReleasedWhenClosed:")
	selCloseWindow             = objc.RegisterName("close")
	selEventWithCGEvent        = objc.RegisterName("eventWithCGEvent:")
	classNSRunLoop             = objc.ID(objc.GetClass("NSRunLoop"))
	classNSDate                = objc.ID(objc.GetClass("NSDate"))
	classNSWindow              = objc.ID(objc.GetClass("NSWindow"))
	classNSViewTest            = objc.ID(objc.GetClass("NSView"))
	classNSEvent               = objc.ID(objc.GetClass("NSEvent"))
)

// TestMain locks the process main thread and pumps NSRunLoop.mainRunLoop while
// tests run on a worker goroutine, matching real AppKit execution on macOS.
func TestMain(m *testing.M) {
	runtime.LockOSThread()
	cocoa.WithAutoreleasePool(func() {
		app := cocoa.App()
		// NSApplicationActivationPolicyProhibited (2): headless test process without Dock icon.
		app.Send(selSetActivationPolicy, int64(2))
	})

	done := make(chan int, 1)
	go func() {
		done <- m.Run()
	}()

	mode := cocoa.String("kCFRunLoopDefaultMode")
	for {
		select {
		case code := <-done:
			os.Exit(code)
		default:
			cocoa.WithAutoreleasePool(func() {
				rl := classNSRunLoop.Send(selMainRunLoop)
				until := classNSDate.Send(selDateWithTimeIntervalNow, float64(0.01))
				rl.Send(selRunModeBeforeDate, mode, until)
			})
		}
	}
}

type testNSWindow struct {
	win        objc.ID
	container  objc.ID
	renderView objc.ID
}

func newTestNSWindow(w, h float64) *testNSWindow {
	tw := &testNSWindow{}
	runOnMain(func() {
		rect := cocoa.Rect{Size: cocoa.Size{W: w, H: h}}
		// NSWindowStyleMaskTitled (1), NSBackingStoreBuffered (2)
		tw.win = classNSWindow.Send(cocoa.SelAlloc).Send(selInitContentRectStyle, rect, uint64(1), uint64(2), false)
		tw.win.Send(selSetReleasedWhenClosed, false)
		tw.container = classNSViewTest.Send(cocoa.SelAlloc).Send(selInitWithFrame, rect)
		tw.container.Send(selSetWantsLayer, true)
		tw.renderView = classNSViewTest.Send(cocoa.SelAlloc).Send(selInitWithFrame, rect)
		tw.container.Send(selAddSubview, tw.renderView)
		tw.win.Send(selSetContentView, tw.container)
	})
	return tw
}

func (tw *testNSWindow) target(gen uint64) HostTarget {
	return HostTarget{
		Platform:     native.PlatformCocoa,
		WindowHandle: uintptr(tw.win),
		ContentView:  uintptr(tw.container),
		RenderView:   uintptr(tw.renderView),
		Scale:        2.0,
		Generation:   gen,
	}
}

func (tw *testNSWindow) close() {
	runOnMain(func() {
		if tw.win != 0 {
			tw.win.Send(selCloseWindow)
			tw.win.Send(cocoa.SelRelease)
			tw.win = 0
		}
		if tw.renderView != 0 {
			tw.renderView.Send(cocoa.SelRelease)
			tw.renderView = 0
		}
		if tw.container != 0 {
			tw.container.Send(cocoa.SelRelease)
			tw.container = 0
		}
	})
}

func waitFor(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func TestDarwinDriverAvailability(t *testing.T) {
	drv := DefaultDriver()
	if !drv.Available() {
		t.Fatal("expected Darwin WebView driver to be available on macOS")
	}
	if drv.RenderMode() != RenderUnderlay {
		t.Fatalf("RenderMode() = %v, want RenderUnderlay", drv.RenderMode())
	}
	r := loadDarwinRuntime()
	if !r.supportsPerViewProxy || !r.supportsDataStoreID {
		t.Fatalf("expected macOS 14+ capabilities (proxy=%v, storeID=%v)", r.supportsPerViewProxy, r.supportsDataStoreID)
	}
}

func TestDarwinWKWebViewHTMLLoadEvalClipReparentAndSnapshot(t *testing.T) {
	drv := DefaultDriver()
	win1 := newTestNSWindow(400, 300)
	defer win1.close()
	win2 := newTestNSWindow(500, 400)
	defer win2.close()

	var (
		mu      sync.Mutex
		title   string
		lastURL string
	)
	cb1 := Callbacks{
		OnTitle: func(_ uint64, s string) {
			mu.Lock()
			title = s
			mu.Unlock()
		},
		OnURL: func(_ uint64, s string) {
			mu.Lock()
			lastURL = s
			mu.Unlock()
		},
	}

	view, err := drv.Create(Config{
		StoreID:   "test-html-reparent",
		Ephemeral: true,
		DevTools:  true,
	}, win1.target(1), cb1)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	defer view.Close()

	// Partial clip: full viewport 200x300, visible clip 200x100 starting at y=120.
	full := image.Rect(10, 20, 210, 320)
	clip := image.Rect(10, 120, 210, 220)
	view.SetBounds(full, clip, 2.0)
	view.SetVisible(true)

	dv := view.(*darwinView)
	runOnMain(func() {
		cf := objc.Send[cocoa.Rect](dv.clipView, selFrame)
		wf := objc.Send[cocoa.Rect](dv.webView, selFrame)
		// win1 container height = 300; clip.Max.Y = 220 -> bottom-left Origin.Y = 80.
		if cf.Origin.X != 10 || cf.Origin.Y != 80 || cf.Size.W != 200 || cf.Size.H != 100 {
			t.Errorf("clipView frame = %+v, want origin=(10,80) size=(200,100)", cf)
		}
		// Inside flipped clipView: webView shifted up by -100, keeping full 200x300 viewport (no reflow).
		if wf.Origin.X != 0 || wf.Origin.Y != -100 || wf.Size.W != 200 || wf.Size.H != 300 {
			t.Errorf("webView frame = %+v, want origin=(0,-100) size=(200,300)", wf)
		}
	})

	view.LoadHTML(`<!doctype html><html><head><title>Hello Mako</title></head><body style="background:#224466;color:#fff"><h1 id="h">OK</h1></body></html>`, "https://example.invalid/")
	waitFor(t, 10*time.Second, "HTML title KVO", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return title == "Hello Mako"
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got, err := view.EvalJS(ctx, `document.getElementById('h').textContent`)
	if err != nil {
		t.Fatalf("EvalJS failed: %v", err)
	}
	if got != "OK" {
		t.Fatalf("EvalJS = %q, want %q", got, "OK")
	}

	// Set JS state, reparent to win2, and confirm DOM/JS state survives intact.
	if _, err := view.EvalJS(ctx, `window.__reparentToken = 'alive-42'`); err != nil {
		t.Fatalf("EvalJS set token failed: %v", err)
	}
	if err := view.Reparent(win2.target(2), cb1); err != nil {
		t.Fatalf("Reparent failed: %v", err)
	}
	runOnMain(func() {
		if sv := dv.clipView.Send(selSuperview); sv != win2.container {
			t.Errorf("after Reparent superview = %#x, want win2 container %#x", sv, win2.container)
		}
	})
	tok, err := view.EvalJS(ctx, `window.__reparentToken`)
	if err != nil || tok != "alive-42" {
		t.Fatalf("after Reparent token = %q (err=%v), want alive-42", tok, err)
	}

	// Set non-empty visible bounds and take a real Snapshot.
	view.SetBounds(image.Rect(0, 0, 200, 150), image.Rect(0, 0, 200, 150), 2.0)
	img, err := view.Snapshot(ctx)
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if img == nil || img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		t.Fatalf("unexpected Snapshot image: %v", img)
	}

	mu.Lock()
	_ = lastURL
	mu.Unlock()
}

func TestDarwinWKWebViewProxy407LoopbackBlockAndWebRTC(t *testing.T) {
	// 1. Direct loopback canary server: MUST receive 0 requests from the hardened WebView.
	var canaryHits atomic.Int32
	canary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		canaryHits.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("CANARY_LEAK"))
	}))
	defer canary.Close()

	// 2. Authenticated HTTP CONNECT proxy requiring 407 -> Basic auth.
	const proxyUser, proxyPass = "mako-u", "mako-p-secret"
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(proxyUser+":"+proxyPass))
	var (
		proxy407Count  atomic.Int32
		proxyAuthCount atomic.Int32
	)
	proxyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen proxy: %v", err)
	}
	defer proxyLn.Close()

	// Origin server served behind the proxy tunnel for n-nodea.localhost:3000.
	originHTML := `<!doctype html><html><head><title>ProxiedNodeA</title></head><body>via-proxy</body></html>`
	go func() {
		for {
			conn, err := proxyLn.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				br := bufio.NewReader(c)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				if req.Method != http.MethodConnect {
					_, _ = io.WriteString(c, "HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\n\r\n")
					return
				}
				if req.Header.Get("Proxy-Authorization") != wantAuth {
					proxy407Count.Add(1)
					_, _ = io.WriteString(c, "HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"mako\"\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
					return
				}
				proxyAuthCount.Add(1)
				_, _ = io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n")
				// Serve HTTP inside the established CONNECT tunnel.
				for {
					innerReq, err := http.ReadRequest(br)
					if err != nil {
						return
					}
					_ = innerReq.Body.Close()
					resp := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(originHTML), originHTML)
					_, _ = io.WriteString(c, resp)
					return
				}
			}(conn)
		}
	}()

	win := newTestNSWindow(400, 300)
	defer win.close()

	var (
		mu      sync.Mutex
		title   string
		lastErr string
		loading bool
	)
	view, err := DefaultDriver().Create(Config{
		StoreID:             "test-proxy-nodea",
		Ephemeral:           true,
		ProxyURL:            "http://" + proxyLn.Addr().String(),
		ProxyUser:           proxyUser,
		ProxyPass:           proxyPass,
		BlockDirectLoopback: true,
		DisableWebRTC:       true,
	}, win.target(1), Callbacks{
		OnTitle:   func(_ uint64, s string) { mu.Lock(); title = s; mu.Unlock() },
		OnError:   func(_ uint64, s string) { mu.Lock(); lastErr = s; mu.Unlock() },
		OnLoading: func(_ uint64, l bool) { mu.Lock(); loading = l; mu.Unlock() },
	})
	if err != nil {
		t.Fatalf("Create with proxy failed: %v", err)
	}
	defer view.Close()
	view.SetBounds(image.Rect(0, 0, 400, 300), image.Rect(0, 0, 400, 300), 2.0)
	view.SetVisible(true)

	// (a) Synthetic node authority routes through proxy with automatic 407 Basic auth.
	view.LoadURL("http://n-nodea.localhost:3000/")
	waitFor(t, 12*time.Second, "proxied title", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return title == "ProxiedNodeA"
	})
	if proxyAuthCount.Load() == 0 {
		t.Fatalf("expected authenticated CONNECT through proxy (407s=%d, auths=%d)", proxy407Count.Load(), proxyAuthCount.Load())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Verify n-nodea.localhost is a Secure Context.
	secCtx, err := view.EvalJS(ctx, `String(window.isSecureContext)`)
	if err != nil || secCtx != "true" {
		t.Fatalf("window.isSecureContext = %q (err=%v), want true", secCtx, err)
	}

	// (b) Verify WebRTC is blocked at DocumentStart.
	rtcRes, err := view.EvalJS(ctx, `(function(){ try { new RTCPeerConnection(); return 'ALLOWED'; } catch(e) { return e.name; } })()`)
	if err != nil || rtcRes != "NotAllowedError" {
		t.Fatalf("RTCPeerConnection result = %q (err=%v), want NotAllowedError", rtcRes, err)
	}

	// (c) Attempt subresource fetch to literal 127.0.0.1 canary -> WKContentRuleList MUST block it.
	_, _ = view.EvalJS(ctx, fmt.Sprintf(`fetch(%q).catch(function(){}); 'sent'`, canary.URL+"/sub"))
	time.Sleep(250 * time.Millisecond)

	// (d) Attempt main-frame navigation to literal 127.0.0.1 canary -> decidePolicyFor MUST block & settle loading=false.
	view.LoadURL(canary.URL + "/main")
	waitFor(t, 5*time.Second, "direct loopback block error", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return strings.Contains(lastErr, "blocked direct loopback") && !loading
	})
	if hits := canaryHits.Load(); hits != 0 {
		t.Fatalf("direct loopback canary received %d hits, want 0", hits)
	}
}

func TestDarwinWKWebViewCustomSchemeAndFileBlocking(t *testing.T) {
	win := newTestNSWindow(300, 200)
	defer win.close()

	var (
		mu      sync.Mutex
		title   string
		lastErr string
	)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `<!doctype html><html><head><title>SchemeOK</title></head><body>path=%s</body></html>`, r.URL.Path)
	})

	view, err := DefaultDriver().Create(Config{
		StoreID:       "test-custom-scheme",
		Ephemeral:     true,
		AllowFileURLs: false,
		CustomSchemes: map[string]http.Handler{"mako-test": handler},
	}, win.target(1), Callbacks{
		OnTitle: func(_ uint64, s string) { mu.Lock(); title = s; mu.Unlock() },
		OnError: func(_ uint64, s string) { mu.Lock(); lastErr = s; mu.Unlock() },
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	defer view.Close()
	view.SetBounds(image.Rect(0, 0, 300, 200), image.Rect(0, 0, 300, 200), 2.0)
	view.SetVisible(true)

	view.LoadURL("mako-test://demo/hello")
	waitFor(t, 10*time.Second, "custom scheme title", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return title == "SchemeOK"
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	body, err := view.EvalJS(ctx, `document.body.textContent`)
	if err != nil || body != "path=/hello" {
		t.Fatalf("custom scheme body = %q (err=%v), want path=/hello", body, err)
	}

	// file:// must be blocked when AllowFileURLs == false.
	view.LoadURL("file:///etc/hosts")
	waitFor(t, 5*time.Second, "file URL rejection", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return strings.Contains(lastErr, "file URLs are disabled")
	})
}

func TestDarwinWKWebViewShortcutInterceptionNoKVORecursion(t *testing.T) {
	win := newTestNSWindow(300, 200)
	defer win.close()

	var (
		mu          sync.Mutex
		intercepted []KeyEvent
	)
	view, err := DefaultDriver().Create(Config{
		StoreID:   "test-keys",
		Ephemeral: true,
	}, win.target(1), Callbacks{
		ShouldInterceptKey: func(ev KeyEvent) bool {
			// Intercept Cmd+K and F12; pass through bare 'a' and bare Escape.
			if ev.Key == ggwd.KeyK && ev.Mods.Meta {
				return true
			}
			if ev.Key == ggwd.KeyF12 && ev.Mods == (ggwd.Mods{}) {
				return true
			}
			return false
		},
		OnKey: func(_ uint64, ev KeyEvent) {
			mu.Lock()
			intercepted = append(intercepted, ev)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	defer view.Close()

	dv := view.(*darwinView)
	cgLib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatalf("dlopen CoreGraphics: %v", err)
	}
	var (
		cgEventCreateKeyboard func(src uintptr, keyCode uint16, keyDown bool) uintptr
		cgEventSetFlags       func(ev uintptr, flags uint64)
	)
	purego.RegisterLibFunc(&cgEventCreateKeyboard, cgLib, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&cgEventSetFlags, cgLib, "CGEventSetFlags")
	r := loadDarwinRuntime()

	runOnMain(func() {
		makeKeyEvent := func(keyCode uint16, mods uintptr) objc.ID {
			cgEv := cgEventCreateKeyboard(0, keyCode, true)
			cgEventSetFlags(cgEv, uint64(mods))
			nsEv := classNSEvent.Send(selEventWithCGEvent, cgEv)
			r.cfRelease(cgEv)
			return nsEv
		}

		// 1. Cmd+K (keyCode 0x28) intercepted by performKeyEquivalent:
		cmdK := makeKeyEvent(0x28, nsEventModifierFlagCommand)
		if !objc.Send[bool](dv.webView, selPerformKeyEquivalent, cmdK) {
			t.Errorf("expected Cmd+K to be intercepted by performKeyEquivalent:")
		}

		// 2. Bare 'a' (keyCode 0x00) NOT intercepted; must call WKWebView super without KVO recursion!
		bareA := makeKeyEvent(0x00, 0)
		_ = objc.Send[bool](dv.webView, selPerformKeyEquivalent, bareA)

		// 3. F12 (keyCode 0x6F) intercepted by keyDown:
		f12 := makeKeyEvent(0x6F, 0)
		dv.webView.Send(selKeyDown, f12)

		// 4. Bare Escape (keyCode 0x35) NOT intercepted by keyDown:
		esc := makeKeyEvent(0x35, 0)
		dv.webView.Send(selKeyDown, esc)
	})

	mu.Lock()
	defer mu.Unlock()
	if len(intercepted) != 2 {
		t.Fatalf("intercepted = %+v, want exactly [Cmd+K, F12]", intercepted)
	}
	if intercepted[0].Key != ggwd.KeyK || !intercepted[0].Mods.Meta {
		t.Fatalf("first intercepted = %+v, want Cmd+K", intercepted[0])
	}
	if intercepted[1].Key != ggwd.KeyF12 || intercepted[1].Mods != (ggwd.Mods{}) {
		t.Fatalf("second intercepted = %+v, want F12", intercepted[1])
	}
}

func TestDarwinWKWebViewPopupOpenerAndClose(t *testing.T) {
	win := newTestNSWindow(400, 300)
	defer win.close()

	// Serve parent and popup pages over custom scheme so window.open shares origin and tests opener.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/popup":
			_, _ = io.WriteString(w, `<!doctype html><html><head><title>PopupPage</title></head><body><script>
				if (window.opener) { window.opener.postMessage('oauth-ok', '*'); }
			</script></body></html>`)
		default:
			_, _ = io.WriteString(w, `<!doctype html><html><head><title>ParentPage</title></head><body><script>
				window.__msg = '';
				window.addEventListener('message', function(e) { window.__msg = e.data; });
			</script></body></html>`)
		}
	})

	var (
		mu          sync.Mutex
		parentReady bool
		popupChild  View
		popupClosed bool
	)
	parent, err := DefaultDriver().Create(Config{
		StoreID:       "test-popup-opener",
		Ephemeral:     true,
		CustomSchemes: map[string]http.Handler{"mako-pop": handler},
	}, win.target(1), Callbacks{
		OnTitle: func(_ uint64, s string) {
			if s == "ParentPage" {
				mu.Lock()
				parentReady = true
				mu.Unlock()
			}
		},
		OnPopup: func(_ uint64, child View, _ string) {
			mu.Lock()
			popupChild = child
			mu.Unlock()
			_ = child.Reparent(win.target(2), Callbacks{
				OnClosed: func(_ uint64) {
					mu.Lock()
					popupClosed = true
					mu.Unlock()
				},
			})
			child.SetBounds(image.Rect(0, 0, 200, 200), image.Rect(0, 0, 200, 200), 2.0)
			child.SetVisible(true)
		},
	})
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}
	defer parent.Close()
	parent.SetBounds(image.Rect(0, 0, 400, 300), image.Rect(0, 0, 400, 300), 2.0)
	parent.SetVisible(true)

	parent.LoadURL("mako-pop://app/parent")
	waitFor(t, 10*time.Second, "parent loaded", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return parentReady
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Open popup via JS window.open (WebKit enables JS window.open with default preferences on user/eval call).
	if _, err := parent.EvalJS(ctx, `window.open('mako-pop://app/popup', '_blank'); 'opened'`); err != nil {
		t.Fatalf("EvalJS window.open failed: %v", err)
	}
	waitFor(t, 10*time.Second, "popup created via WKUIDelegate", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return popupChild != nil
	})
	mu.Lock()
	child := popupChild
	mu.Unlock()
	defer child.Close()

	// Verify popup's window.opener.postMessage reached parent!
	waitFor(t, 10*time.Second, "opener postMessage delivered", func() bool {
		msg, err := parent.EvalJS(ctx, `window.__msg`)
		return err == nil && msg == "oauth-ok"
	})

	// Trigger JS window.close() inside popup -> webViewDidClose: -> OnClosed.
	_, _ = child.EvalJS(ctx, `window.close(); 'closing'`)
	waitFor(t, 10*time.Second, "popup OnClosed callback", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return popupClosed
	})
}

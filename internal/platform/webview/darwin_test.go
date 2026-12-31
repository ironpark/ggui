//go:build darwin && !ios

package webview

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/ggstaxx/ggwd"
	"github.com/ggstaxx/ggwd/native"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

var (
	selInitContentRectStyle  = objc.RegisterName("initWithContentRect:styleMask:backing:defer:")
	selSetContentView        = objc.RegisterName("setContentView:")
	selSetContentSize        = objc.RegisterName("setContentSize:")
	selFrame                 = objc.RegisterName("frame")
	selSetReleasedWhenClosed = objc.RegisterName("setReleasedWhenClosed:")
	selCloseWindow           = objc.RegisterName("close")
	selEventWithCGEvent      = objc.RegisterName("eventWithCGEvent:")
	selAcceptsFirstResponder = objc.RegisterName("acceptsFirstResponder")
	selProxyConfigurations   = objc.RegisterName("proxyConfigurations")
	selRemoveDataStoreForID  = objc.RegisterName("removeDataStoreForIdentifier:completionHandler:")
	classNSWindow            = objc.ID(objc.GetClass("NSWindow"))
	classNSViewTest          = objc.ID(objc.GetClass("NSView"))
	classNSEvent             = objc.ID(objc.GetClass("NSEvent"))

	testRenderViewOnce sync.Once
	clsTestRenderView  objc.Class
)

// testRenderView stands for ggwd's GLFWContentView: an NSView that takes
// the keyboard, as ggui's render view does.
func testRenderViewClass(t *testing.T) objc.Class {
	t.Helper()
	testRenderViewOnce.Do(func() {
		var err error
		clsTestRenderView, err = objc.RegisterClass("GguiTestRenderView", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{{
			Cmd: selAcceptsFirstResponder,
			Fn:  func(_ objc.ID, _ objc.SEL) bool { return true },
		}})
		if err != nil {
			panic(err)
		}
	})
	return clsTestRenderView
}

type testNSWindow struct {
	win        objc.ID
	container  objc.ID
	renderView objc.ID
}

func newTestNSWindow(t *testing.T, w, h float64) *testNSWindow {
	t.Helper()
	cls := testRenderViewClass(t)
	tw := &testNSWindow{}
	runOnMain(func() {
		rect := cocoa.Rect{Size: cocoa.Size{W: w, H: h}}
		// NSWindowStyleMaskTitled|Resizable (1|8), NSBackingStoreBuffered (2)
		tw.win = classNSWindow.Send(cocoa.SelAlloc).Send(selInitContentRectStyle, rect, uint64(1|8), uint64(2), false)
		tw.win.Send(selSetReleasedWhenClosed, false)
		tw.container = classNSViewTest.Send(cocoa.SelAlloc).Send(selInitWithFrame, rect)
		tw.container.Send(selSetWantsLayer, true)
		tw.renderView = objc.ID(cls).Send(cocoa.SelAlloc).Send(selInitWithFrame, rect)
		tw.container.Send(selAddSubview, tw.renderView)
		tw.win.Send(selSetContentView, tw.container)
		tw.win.Send(selMakeFirstResponder, tw.renderView)
	})
	t.Cleanup(tw.close)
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

func (tw *testNSWindow) firstResponder() objc.ID {
	var fr objc.ID
	runOnMain(func() { fr = tw.win.Send(selFirstResponder) })
	return fr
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

// recState is what a view's Callbacks heard.
type recState struct {
	title   string
	url     string
	lastErr string
	loading bool
	loaded  bool // loading has been true at least once
	closed  int
	crashes []bool
	keys    []KeyEvent
	asked   []KeyEvent
}

// recorder keeps what a view's Callbacks hear.
type recorder struct {
	mu sync.Mutex
	recState
	intercept func(KeyEvent) bool
}

func (r *recorder) callbacks() Callbacks {
	return Callbacks{
		OnTitle: func(_ uint64, s string) { r.mu.Lock(); r.title = s; r.mu.Unlock() },
		OnURL:   func(_ uint64, s string) { r.mu.Lock(); r.url = s; r.mu.Unlock() },
		OnError: func(_ uint64, s string) { r.mu.Lock(); r.lastErr = s; r.mu.Unlock() },
		OnLoading: func(_ uint64, l bool) {
			r.mu.Lock()
			r.loading = l
			if l {
				r.loaded = true
			}
			r.mu.Unlock()
		},
		OnClosed:  func(uint64) { r.mu.Lock(); r.closed++; r.mu.Unlock() },
		OnCrashed: func(_ uint64, fatal bool, _ string) { r.mu.Lock(); r.crashes = append(r.crashes, fatal); r.mu.Unlock() },
		ShouldInterceptKey: func(ev KeyEvent) bool {
			r.mu.Lock()
			r.asked = append(r.asked, ev)
			f := r.intercept
			r.mu.Unlock()
			return f != nil && f(ev)
		},
		OnKey: func(_ uint64, ev KeyEvent) { r.mu.Lock(); r.keys = append(r.keys, ev); r.mu.Unlock() },
	}
}

func (r *recorder) get() recState {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := r.recState
	st.crashes = append([]bool(nil), r.crashes...)
	st.keys = append([]KeyEvent(nil), r.keys...)
	st.asked = append([]KeyEvent(nil), r.asked...)
	return st
}

func (r *recorder) waitTitle(t *testing.T, want string) {
	t.Helper()
	waitFor(t, 10*time.Second, "title "+want, func() bool { return r.get().title == want })
}

func newTestView(t *testing.T, tw *testNSWindow, cfg Config, cb Callbacks) *darwinView {
	t.Helper()
	v, err := DefaultDriver().Create(cfg, tw.target(1), cb)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	t.Cleanup(v.Close)
	dv := v.(*darwinView)
	dv.SetBounds(image.Rect(0, 0, 300, 200), image.Rect(0, 0, 300, 200), 2)
	dv.SetVisible(true)
	return dv
}

func evalJS(t *testing.T, v View, script string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got, err := v.EvalJS(ctx, script)
	if err != nil {
		t.Fatalf("EvalJS(%q) failed: %v", script, err)
	}
	return got
}

var (
	cgEventOnce           sync.Once
	cgEventCreateKeyboard func(src uintptr, keyCode uint16, keyDown bool) uintptr
	cgEventSetFlags       func(ev uintptr, flags uint64)
)

// keyEvent makes an NSEvent for a key going down, on the main thread.
func keyEvent(t *testing.T, keyCode uint16, flags uintptr) objc.ID {
	t.Helper()
	cgEventOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			panic(err)
		}
		purego.RegisterLibFunc(&cgEventCreateKeyboard, lib, "CGEventCreateKeyboardEvent")
		purego.RegisterLibFunc(&cgEventSetFlags, lib, "CGEventSetFlags")
	})
	cgEv := cgEventCreateKeyboard(0, keyCode, true)
	cgEventSetFlags(cgEv, uint64(flags))
	nsEv := classNSEvent.Send(selEventWithCGEvent, cgEv)
	loadDarwinRuntime().cfRelease(cgEv)
	return nsEv
}

func performKeyEquivalent(t *testing.T, wv objc.ID, keyCode uint16, flags uintptr) bool {
	t.Helper()
	var handled bool
	runOnMain(func() { handled = objc.Send[bool](wv, selPerformKeyEquivalent, keyEvent(t, keyCode, flags)) })
	return handled
}

func focusWebView(t *testing.T, tw *testNSWindow, dv *darwinView) {
	t.Helper()
	runOnMain(func() { tw.win.Send(selMakeFirstResponder, dv.webView) })
	if fr := tw.firstResponder(); !isFirstResponderWithinOnMain(tw.win, dv.webView) {
		t.Fatalf("first responder = %#x, want the WebView %#x", fr, dv.webView)
	}
}

func isFirstResponderWithinOnMain(win, view objc.ID) bool {
	var ok bool
	runOnMain(func() { ok = isFirstResponderWithin(win, view) })
	return ok
}

func atLeastMacOS(major int) bool {
	v, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return false
	}
	n, err := strconv.Atoi(strings.SplitN(v, ".", 2)[0])
	return err == nil && n >= major
}

func TestDarwinDriverAvailability(t *testing.T) {
	if !atLeastMacOS(14) {
		t.Skip("the WKWebView backend's isolation features need macOS 14")
	}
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
	var v View = &darwinView{}
	if _, ok := v.(PointerInputView); ok {
		t.Fatal("the macOS view implements PointerInputView; AppKit delivers its pointer input")
	}
	if _, ok := v.(PopupCloseBinder); !ok {
		t.Fatal("the macOS view does not implement PopupCloseBinder")
	}
}

func TestDarwinWKWebViewHTMLLoadEvalClipReparentAndSnapshot(t *testing.T) {
	win1 := newTestNSWindow(t, 400, 300)
	win2 := newTestNSWindow(t, 500, 400)
	rec := &recorder{}
	view, err := DefaultDriver().Create(Config{StoreID: "test-html-reparent", Ephemeral: true, DevTools: true}, win1.target(1), rec.callbacks())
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
	rec.waitTitle(t, "Hello Mako")

	if got := evalJS(t, view, `document.getElementById('h').textContent`); got != `"OK"` {
		t.Fatalf("EvalJS = %q, want %q", got, `"OK"`)
	}

	// Set JS state, reparent to win2, and confirm DOM/JS state survives intact.
	evalJS(t, view, `window.__reparentToken = 'alive-42'`)
	rec2 := &recorder{}
	if err := view.Reparent(win2.target(2), rec2.callbacks()); err != nil {
		t.Fatalf("Reparent failed: %v", err)
	}
	runOnMain(func() {
		if sv := dv.clipView.Send(selSuperview); sv != win2.container {
			t.Errorf("after Reparent superview = %#x, want win2 container %#x", sv, win2.container)
		}
	})
	// Reparent replays the state the new callbacks have not heard.
	if got := rec2.get(); got.title != "Hello Mako" || got.url != "https://example.invalid/" {
		t.Fatalf("Reparent replayed title=%q url=%q, want Hello Mako at https://example.invalid/", got.title, got.url)
	}
	if tok := evalJS(t, view, `window.__reparentToken`); tok != `"alive-42"` {
		t.Fatalf("after Reparent token = %q, want \"alive-42\"", tok)
	}

	// Set non-empty visible bounds and take a real Snapshot.
	view.SetBounds(image.Rect(0, 0, 200, 150), image.Rect(0, 0, 200, 150), 2.0)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	img, err := view.Snapshot(ctx)
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if img == nil || img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		t.Fatalf("unexpected Snapshot image: %v", img)
	}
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
				innerReq, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				_ = innerReq.Body.Close()
				resp := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(originHTML), originHTML)
				_, _ = io.WriteString(c, resp)
			}(conn)
		}
	}()

	win := newTestNSWindow(t, 400, 300)
	rec := &recorder{}
	view := newTestView(t, win, Config{
		StoreID:             "test-proxy-nodea",
		Ephemeral:           true,
		ProxyURL:            "http://" + proxyLn.Addr().String(),
		ProxyUser:           proxyUser,
		ProxyPass:           proxyPass,
		BlockDirectLoopback: true,
		DisableWebRTC:       true,
	}, rec.callbacks())

	// (a) Synthetic node authority routes through proxy with automatic 407 Basic auth.
	view.LoadURL("http://n-nodea.localhost:3000/")
	waitFor(t, 12*time.Second, "proxied title", func() bool { return rec.get().title == "ProxiedNodeA" })
	if proxyAuthCount.Load() == 0 {
		t.Fatalf("expected authenticated CONNECT through proxy (407s=%d, auths=%d)", proxy407Count.Load(), proxyAuthCount.Load())
	}

	// Verify n-nodea.localhost is a Secure Context.
	if got := evalJS(t, view, `window.isSecureContext`); got != "true" {
		t.Fatalf("window.isSecureContext = %q, want true", got)
	}

	// (b) Verify WebRTC is blocked at DocumentStart.
	rtcRes := evalJS(t, view, `(function(){ try { new RTCPeerConnection(); return 'ALLOWED'; } catch(e) { return e.name; } })()`)
	if rtcRes != `"NotAllowedError"` {
		t.Fatalf("RTCPeerConnection result = %q, want \"NotAllowedError\"", rtcRes)
	}

	// (c) Attempt subresource fetches to the canary, by literal and legacy
	// loopback forms -> WKContentRuleList MUST block them.
	port := canary.Listener.Addr().(*net.TCPAddr).Port
	for _, u := range []string{canary.URL + "/sub", fmt.Sprintf("http://0x7f000001:%d/sub", port), fmt.Sprintf("http://2130706433:%d/sub", port)} {
		evalJS(t, view, fmt.Sprintf(`fetch(%q).catch(function(){}); 'sent'`, u))
	}
	time.Sleep(300 * time.Millisecond)

	// (d) Attempt main-frame navigation to literal 127.0.0.1 canary -> decidePolicyFor MUST block & settle loading=false.
	view.LoadURL(canary.URL + "/main")
	waitFor(t, 5*time.Second, "direct loopback block error", func() bool {
		r := rec.get()
		return strings.Contains(r.lastErr, "blocked direct loopback") && !r.loading
	})
	if hits := canaryHits.Load(); hits != 0 {
		t.Fatalf("direct loopback canary received %d hits, want 0", hits)
	}
}

func TestDarwinBlockDirectLoopbackWithoutProxyBlocksLocalhostSubdomains(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	view := newTestView(t, win, Config{Ephemeral: true, BlockDirectLoopback: true}, rec.callbacks())
	view.LoadURL("http://evil.localhost:3000/")
	waitFor(t, 5*time.Second, "*.localhost blocked", func() bool {
		return strings.Contains(rec.get().lastErr, "blocked direct loopback navigation: evil.localhost")
	})
	if u := rec.get().url; strings.Contains(u, "localhost") {
		t.Fatalf("view committed %q", u)
	}
}

func TestDarwinWKWebViewCustomSchemeAndFileBlocking(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `<!doctype html><html><head><title>SchemeOK</title></head><body>path=%s</body></html>`, r.URL.Path)
	})
	view := newTestView(t, win, Config{
		StoreID:       "test-custom-scheme",
		Ephemeral:     true,
		AllowFileURLs: false,
		// Registered by a name in another case: the scheme is lowercased.
		CustomSchemes: map[string]http.Handler{"Mako-Test": handler},
	}, rec.callbacks())

	view.LoadURL("mako-test://demo/hello")
	rec.waitTitle(t, "SchemeOK")
	if body := evalJS(t, view, `document.body.textContent`); body != `"path=/hello"` {
		t.Fatalf("custom scheme body = %q, want \"path=/hello\"", body)
	}

	// file:// must be blocked when AllowFileURLs == false.
	view.LoadURL("file:///etc/hosts")
	waitFor(t, 5*time.Second, "file URL rejection", func() bool {
		return strings.Contains(rec.get().lastErr, "file URLs are disabled")
	})
}

func TestDarwinCustomSchemesValidatedBeforeRegistration(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	h := http.NotFoundHandler()
	countHandlers := func() int {
		darwinRegMu.RLock()
		defer darwinRegMu.RUnlock()
		return len(schemeHandlers)
	}
	before := countHandlers()
	for name, schemes := range map[string]map[string]http.Handler{
		"invalid":               {"good-one": h, "bad scheme!": h},
		"built-in":              {"good-one": h, "https": h},
		"duplicate case-folded": {"Mako-X": h, "mako-x": h},
		"nil handler":           {"good-one": h, "mako-nil": nil},
	} {
		_, err := DefaultDriver().Create(Config{Ephemeral: true, CustomSchemes: schemes}, win.target(1), Callbacks{})
		if !errors.Is(err, ErrInvalidCustomScheme) {
			t.Errorf("%s: Create err = %v, want ErrInvalidCustomScheme", name, err)
		}
		if n := countHandlers(); n != before {
			t.Errorf("%s: %d scheme handlers registered by a refused Create", name, n-before)
		}
	}

	// A scheme NormalizeCustomSchemes allows but WebKit handles itself must
	// be refused before setURLSchemeHandler:forURLScheme: throws for it.
	var builtin string
	runOnMain(func() {
		for _, s := range []string{"applewebdata", "webkit-fake-url", "x-apple-data-detectors", "webkit-attachment", "blob", "about"} {
			if _, err := NormalizeCustomSchemes(map[string]http.Handler{s: h}); err != nil {
				continue
			}
			if objc.Send[bool](objc.ID(loadDarwinRuntime().clsWKWebView), selHandlesURLScheme, cocoa.String(s)) {
				builtin = s
				return
			}
		}
	})
	if builtin == "" {
		t.Log("found no scheme WebKit handles that NormalizeCustomSchemes allows; +handlesURLScheme: check not exercised")
		return
	}
	_, err := DefaultDriver().Create(Config{Ephemeral: true, CustomSchemes: map[string]http.Handler{"good-one": h, builtin: h}}, win.target(1), Callbacks{})
	if !errors.Is(err, ErrInvalidCustomScheme) || !strings.Contains(err.Error(), "WebKit handles") {
		t.Fatalf("%s: Create err = %v, want ErrInvalidCustomScheme from +handlesURLScheme:", builtin, err)
	}
	if n := countHandlers(); n != before {
		t.Fatalf("%d scheme handlers registered by a refused Create", n-before)
	}
}

func TestDarwinWKWebViewShortcutInterceptionNoKVORecursion(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{intercept: func(ev KeyEvent) bool {
		switch {
		case ev.Key == ggwd.KeyK && ev.Mods.Meta, ev.Key == ggwd.KeyA && ev.Mods == (ggwd.Mods{Meta: true}):
			return true
		case ev.Key == ggwd.KeyF12 && ev.Mods == (ggwd.Mods{}):
			return true
		}
		return false
	}}
	dv := newTestView(t, win, Config{StoreID: "test-keys", Ephemeral: true}, rec.callbacks())
	focusWebView(t, win, dv)

	// Cmd+K (0x28) and Cmd+A (0x00, KeyA: ggwd's zero Key) intercepted by performKeyEquivalent:.
	if !performKeyEquivalent(t, dv.webView, 0x28, nsEventModifierFlagCommand) {
		t.Error("Cmd+K was not intercepted")
	}
	if !performKeyEquivalent(t, dv.webView, 0x00, nsEventModifierFlagCommand) {
		t.Error("Cmd+A was not intercepted")
	}
	// Cmd+Fn (0x3F) is no key ggwd names: never offered to ggui, so never mistaken for Cmd+A.
	_ = performKeyEquivalent(t, dv.webView, 0x3F, nsEventModifierFlagCommand)
	// Bare 'a' is not intercepted, and goes to WKWebView's own handler without KVO recursion.
	_ = performKeyEquivalent(t, dv.webView, 0x00, 0)
	runOnMain(func() {
		dv.webView.Send(selKeyDown, keyEvent(t, 0x6F, 0)) // F12: intercepted by keyDown:
		dv.webView.Send(selKeyDown, keyEvent(t, 0x35, 0)) // Escape: passed through
	})

	got := rec.get()
	want := []KeyEvent{{Key: ggwd.KeyK, Mods: ggwd.Mods{Meta: true}}, {Key: ggwd.KeyA, Mods: ggwd.Mods{Meta: true}}, {Key: ggwd.KeyF12}}
	if len(got.keys) != len(want) {
		t.Fatalf("intercepted = %+v, want %+v", got.keys, want)
	}
	for i := range want {
		if got.keys[i] != want[i] {
			t.Fatalf("intercepted[%d] = %+v, want %+v", i, got.keys[i], want[i])
		}
	}
	nCmdA := 0
	for _, ev := range got.asked {
		if ev.Key == ggwd.KeyA && ev.Mods.Meta {
			nCmdA++
		}
	}
	if nCmdA != 1 {
		t.Fatalf("Cmd+A asked about %d times, want once: Fn (0x3F) must not read as KeyA (asked %+v)", nCmdA, got.asked)
	}
}

func TestDarwinUnfocusedWebViewDoesNotStealKeyEquivalents(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{intercept: func(KeyEvent) bool { return true }}
	dv := newTestView(t, win, Config{Ephemeral: true}, rec.callbacks())

	runOnMain(func() { win.win.Send(selMakeFirstResponder, win.renderView) })
	if fr := win.firstResponder(); fr != win.renderView {
		t.Fatalf("first responder = %#x, want the render view", fr)
	}
	if performKeyEquivalent(t, dv.webView, 0x28, nsEventModifierFlagCommand) {
		t.Fatal("an unfocused WebView took Cmd+K ahead of the render view")
	}
	if got := rec.get(); len(got.asked) != 0 || len(got.keys) != 0 {
		t.Fatalf("an unfocused WebView offered keys to ggui: asked %+v, intercepted %+v", got.asked, got.keys)
	}

	focusWebView(t, win, dv)
	if !performKeyEquivalent(t, dv.webView, 0x28, nsEventModifierFlagCommand) {
		t.Fatal("the focused WebView did not intercept Cmd+K")
	}
}

var (
	forceMarkedOnce sync.Once
	forceMarked     atomic.Bool
)

// installMarkedTextOverride gives GguiWKWebView a hasMarkedText that
// reports marked text while forceMarked is set, and asks WKWebView's own
// otherwise. WebKit learns of a composition from the web process's editor
// state, which it does not send for a page in a window that is not key,
// and the test process cannot make a key window: so a test cannot reach
// real marked text, and stands in for it here.
func installMarkedTextOverride(t *testing.T) {
	t.Helper()
	if err := ensureDarwinClasses(); err != nil {
		t.Fatal(err)
	}
	forceMarkedOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			panic(err)
		}
		var (
			classGetMethodImpl func(cls objc.Class, sel objc.SEL) uintptr
			classAddMethod     func(cls objc.Class, sel objc.SEL, imp uintptr, types string) bool
		)
		purego.RegisterLibFunc(&classGetMethodImpl, lib, "class_getMethodImplementation")
		purego.RegisterLibFunc(&classAddMethod, lib, "class_addMethod")
		superIMP := classGetMethodImpl(loadDarwinRuntime().clsWKWebView, selHasMarkedText)
		imp := purego.NewCallback(func(self objc.ID, cmd objc.SEL) bool {
			if forceMarked.Load() {
				return true
			}
			return superBool(superIMP, self, cmd)
		})
		if !classAddMethod(clsGguiWKWebView, selHasMarkedText, imp, "B@:") {
			panic("class_addMethod(hasMarkedText) failed")
		}
	})
}

func TestDarwinMarkedTextSkipsInterception(t *testing.T) {
	installMarkedTextOverride(t)
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{intercept: func(KeyEvent) bool { return true }}
	dv := newTestView(t, win, Config{Ephemeral: true}, rec.callbacks())
	dv.LoadHTML(`<!doctype html><title>IME</title><input id=i>`, "https://ime.invalid/")
	rec.waitTitle(t, "IME")
	focusWebView(t, win, dv)
	evalJS(t, dv, `document.getElementById('i').focus(); 1`)

	var marked bool
	runOnMain(func() { marked = hasMarkedText(dv.webView) })
	if marked {
		t.Fatal("marked text reported with no composition")
	}

	forceMarked.Store(true)
	defer forceMarked.Store(false)
	_ = performKeyEquivalent(t, dv.webView, 0x28, nsEventModifierFlagCommand) // Cmd+K
	_ = performKeyEquivalent(t, dv.webView, 0x00, nsEventModifierFlagCommand) // Cmd+A: no Edit fallback either
	runOnMain(func() { dv.webView.Send(selKeyDown, keyEvent(t, 0x6F, 0)) })   // F12
	if got := rec.get(); len(got.asked) != 0 || len(got.keys) != 0 {
		t.Fatalf("keys offered to ggui while composing: asked %+v, intercepted %+v", got.asked, got.keys)
	}

	forceMarked.Store(false)
	if !performKeyEquivalent(t, dv.webView, 0x28, nsEventModifierFlagCommand) {
		t.Fatal("Cmd+K not intercepted once the composition ended")
	}
}

func TestDarwinEditActionsInFocusedInput(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	dv := newTestView(t, win, Config{Ephemeral: true}, rec.callbacks())
	dv.LoadHTML(`<!doctype html><title>Edit</title><input id=i value="hello">`, "https://edit.invalid/")
	rec.waitTitle(t, "Edit")
	focusWebView(t, win, dv)
	evalJS(t, dv, `var i = document.getElementById('i'); i.focus(); i.setSelectionRange(0, 0); 1`)

	// A focused WKWebView takes every key equivalent and hands it to the
	// page; one the page leaves alone comes back by [NSApp sendEvent:] to the
	// key window, where WKWebView's performKeyEquivalent: declines it, and
	// the fallback runs. The test window is never key (the test process may
	// not activate), so the re-sent event would go nowhere: have WebKit
	// decline at once instead, as it does a re-sent event.
	ignore := objc.RegisterName("_setIgnoresNonWheelEvents:")
	var canIgnore bool
	runOnMain(func() {
		if canIgnore = objc.Send[bool](dv.webView, selRespondsToSelector, ignore); canIgnore {
			dv.webView.Send(ignore, true)
		}
	})
	if !canIgnore {
		t.Skip("WKWebView lacks _setIgnoresNonWheelEvents:; cannot make WebKit decline a chord here")
	}

	// Cmd+A: selectAll:
	if !performKeyEquivalent(t, dv.webView, 0x00, nsEventModifierFlagCommand) {
		t.Fatal("Cmd+A was not handled in a focused input")
	}
	waitFor(t, 3*time.Second, "Cmd+A selects the input's text", func() bool {
		return evalJS(t, dv, `[i.selectionStart, i.selectionEnd]`) == "[0,5]"
	})

	// Type through the editor, then Cmd+Z: undo:, and Cmd+Shift+Z: redo:.
	evalJS(t, dv, `i.setSelectionRange(5, 5); document.execCommand('insertText', false, '!'); 1`)
	if got := evalJS(t, dv, `i.value`); got != `"hello!"` {
		t.Fatalf("value after insertText = %s", got)
	}
	if !performKeyEquivalent(t, dv.webView, 0x06, nsEventModifierFlagCommand) {
		t.Fatal("Cmd+Z was not handled in a focused input")
	}
	waitFor(t, 3*time.Second, "Cmd+Z undoes the edit", func() bool { return evalJS(t, dv, `i.value`) == `"hello"` })
	if !performKeyEquivalent(t, dv.webView, 0x06, nsEventModifierFlagCommand|nsEventModifierFlagShift) {
		t.Fatal("Cmd+Shift+Z was not handled in a focused input")
	}
	waitFor(t, 3*time.Second, "Cmd+Shift+Z redoes the edit", func() bool { return evalJS(t, dv, `i.value`) == `"hello!"` })
}

func TestDarwinVerticalWindowResizeKeepsTopLeftPinned(t *testing.T) {
	win := newTestNSWindow(t, 400, 300)
	dv := newTestView(t, win, Config{Ephemeral: true}, Callbacks{})
	dv.SetBounds(image.Rect(10, 20, 210, 120), image.Rect(10, 20, 210, 120), 2)

	topOf := func() (top, containerH float64) {
		runOnMain(func() {
			containerH = objc.Send[cocoa.Rect](win.container, cocoa.SelBounds).Size.H
			f := objc.Send[cocoa.Rect](dv.clipView, selFrame)
			top = containerH - (f.Origin.Y + f.Size.H)
		})
		return
	}
	if top, h := topOf(); top != 20 || h != 300 {
		t.Fatalf("before resize: top = %v in a %v-high container, want 20 in 300", top, h)
	}
	for _, h := range []float64{500, 250} {
		runOnMain(func() { win.win.Send(selSetContentSize, cocoa.Size{W: 400, H: h}) })
		// No SetBounds: the host sees no change of logical bounds.
		if top, ch := topOf(); top != 20 || ch != h {
			t.Fatalf("after resize to %v: top = %v in a %v-high container, want 20", h, top, ch)
		}
	}
}

func TestDarwinFocusReturnsToRenderView(t *testing.T) {
	win1 := newTestNSWindow(t, 300, 200)
	win2 := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	dv := newTestView(t, win1, Config{Ephemeral: true}, rec.callbacks())

	focusWebView(t, win1, dv)
	dv.Blur()
	if fr := win1.firstResponder(); fr != win1.renderView {
		t.Fatalf("after Blur first responder = %#x, want the render view %#x", fr, win1.renderView)
	}

	focusWebView(t, win1, dv)
	dv.SetVisible(false)
	if fr := win1.firstResponder(); fr != win1.renderView {
		t.Fatalf("after SetVisible(false) first responder = %#x, want the render view", fr)
	}
	dv.SetVisible(true)

	focusWebView(t, win1, dv)
	if err := dv.Reparent(win2.target(2), rec.callbacks()); err != nil {
		t.Fatal(err)
	}
	if fr := win1.firstResponder(); fr != win1.renderView {
		t.Fatalf("after Reparent the old window's first responder = %#x, want its render view", fr)
	}

	dv.SetVisible(true)
	focusWebView(t, win2, dv)
	dv.Close()
	if fr := win2.firstResponder(); fr != win2.renderView {
		t.Fatalf("after Close first responder = %#x, want the render view", fr)
	}
}

// dataStoreForStoreID returns the store WebKit keeps for storeID, retained
// for the test.
func dataStoreForStoreID(t *testing.T, storeID string) objc.ID {
	r := loadDarwinRuntime()
	var store objc.ID
	runOnMain(func() {
		id := storeUUIDBytes(storeID)
		u := r.clsNSUUID.Send(cocoa.SelAlloc).Send(selInitWithUUIDBytes, unsafe.Pointer(&id[0]))
		store = r.clsWKWebsiteDataStore.Send(selDataStoreForIdentifier, u).Send(cocoa.SelRetain)
		u.Send(cocoa.SelRelease)
	})
	t.Cleanup(func() { runOnMain(func() { store.Send(cocoa.SelRelease) }) })
	return store
}

func proxyCount(store objc.ID) int {
	var n int
	runOnMain(func() {
		if arr := store.Send(selProxyConfigurations); arr != 0 {
			n = int(objc.Send[uint64](arr, cocoa.SelCount))
		}
	})
	return n
}

// removeTestStores deletes the on-disk stores a test made, once no view uses them.
func removeTestStores(t *testing.T, ids ...string) {
	r := loadDarwinRuntime()
	for _, sid := range ids {
		done := make(chan struct{})
		runOnMain(func() {
			id := storeUUIDBytes(sid)
			u := r.clsNSUUID.Send(cocoa.SelAlloc).Send(selInitWithUUIDBytes, unsafe.Pointer(&id[0]))
			blk := objc.NewBlock(func(_ objc.Block, _ objc.ID) { close(done) })
			r.clsWKWebsiteDataStore.Send(selRemoveDataStoreForID, u, blk)
			blk.Release()
			u.Send(cocoa.SelRelease)
		})
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Logf("removing test store %q timed out", sid)
		}
	}
}

func TestDarwinStoreIsolationAndProxyLeases(t *testing.T) {
	if !loadDarwinRuntime().supportsDataStoreID {
		t.Skip("needs macOS 14 dataStoreForIdentifier:")
	}
	win := newTestNSWindow(t, 300, 200)
	r := loadDarwinRuntime()
	var defaultStore objc.ID
	runOnMain(func() { defaultStore = r.clsWKWebsiteDataStore.Send(selDefaultDataStore) })
	defaultProxies := proxyCount(defaultStore)

	// The shared default store takes no proxy and no restricted profile.
	for _, cfg := range []Config{{ProxyURL: "http://127.0.0.1:9"}, {Restricted: true}} {
		if v, err := DefaultDriver().Create(cfg, win.target(1), Callbacks{}); err == nil {
			v.Close()
			t.Fatalf("Create(%+v) on the default store succeeded", cfg)
		}
	}
	if n := proxyCount(defaultStore); n != defaultProxies {
		t.Fatalf("defaultDataStore proxyConfigurations went from %d to %d", defaultProxies, n)
	}

	const idA, idB, idP = "ggui-test-iso-a", "ggui-test-iso-b", "ggui-test-proxy-lease"
	t.Cleanup(func() { removeTestStores(t, idA, idB, idP) })

	// Two StoreIDs are two stores, neither the default one.
	ra, rb := &recorder{}, &recorder{}
	a, err := DefaultDriver().Create(Config{StoreID: idA}, win.target(1), ra.callbacks())
	if err != nil {
		t.Fatal(err)
	}
	b, err := DefaultDriver().Create(Config{StoreID: idB}, win.target(1), rb.callbacks())
	if err != nil {
		a.Close()
		t.Fatal(err)
	}
	da, db := a.(*darwinView), b.(*darwinView)
	if da.store.store == db.store.store || da.store.store == defaultStore || db.store.store == defaultStore {
		t.Fatalf("stores not isolated: a=%#x b=%#x default=%#x", da.store.store, db.store.store, defaultStore)
	}
	page := `<!doctype html><title>Iso</title>`
	a.LoadHTML(page, "https://iso.invalid/")
	b.LoadHTML(page, "https://iso.invalid/")
	ra.waitTitle(t, "Iso")
	rb.waitTitle(t, "Iso")
	evalJS(t, a, `localStorage.setItem('k', 'from-a'); 1`)
	if got := evalJS(t, b, `localStorage.getItem('k')`); got != "null" {
		t.Fatalf("store B sees store A's localStorage: %s", got)
	}
	if got := evalJS(t, a, `localStorage.getItem('k')`); got != `"from-a"` {
		t.Fatalf("store A lost its localStorage: %s", got)
	}
	a.Close()
	b.Close()

	// One StoreID, one proxy: a second view must agree, and the last to close clears it.
	p1, err := DefaultDriver().Create(Config{StoreID: idP, ProxyURL: "http://127.0.0.1:1"}, win.target(1), Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DefaultDriver().Create(Config{StoreID: idP, ProxyURL: "http://127.0.0.1:2"}, win.target(1), Callbacks{}); err == nil || !strings.Contains(err.Error(), "different proxy") {
		t.Fatalf("conflicting proxy on one StoreID: err = %v, want a refusal", err)
	}
	if _, err := DefaultDriver().Create(Config{StoreID: idP}, win.target(1), Callbacks{}); err == nil {
		t.Fatal("a direct view joined a proxied StoreID")
	}
	p2, err := DefaultDriver().Create(Config{StoreID: idP, ProxyURL: "http://127.0.0.1:1"}, win.target(1), Callbacks{})
	if err != nil {
		t.Fatalf("same proxy on one StoreID refused: %v", err)
	}
	store := dataStoreForStoreID(t, idP)
	if n := proxyCount(store); n != 1 {
		t.Fatalf("proxyConfigurations = %d entries, want 1", n)
	}
	p1.Close()
	if n := proxyCount(store); n != 1 {
		t.Fatalf("proxy cleared while a view still uses the store (%d entries)", n)
	}
	p2.Close()
	if n := proxyCount(store); n != 0 {
		t.Fatalf("proxyConfigurations = %d entries after the last view closed, want 0", n)
	}
	runOnMain(func() {
		if l := storeLeases[storeUUIDBytes(idP)]; l != nil {
			t.Errorf("lease left behind: %+v", l)
		}
	})
	// The store is free again for another proxy.
	p3, err := DefaultDriver().Create(Config{StoreID: idP, ProxyURL: "http://127.0.0.1:3"}, win.target(1), Callbacks{})
	if err != nil {
		t.Fatalf("StoreID not reusable after its views closed: %v", err)
	}
	p3.Close()
}

func TestDarwinHTTPSProxySpeaksTLSToTheProxy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	first := make(chan byte, 8)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
				var b [1]byte
				if _, err := io.ReadFull(c, b[:]); err == nil {
					first <- b[0]
				}
			}(c)
		}
	}()

	win := newTestNSWindow(t, 300, 200)
	dv := newTestView(t, win, Config{Ephemeral: true, ProxyURL: "https://" + ln.Addr().String(), ProxyUser: "u", ProxyPass: "secret"}, Callbacks{})
	dv.LoadURL("http://through-tls-proxy.invalid/")
	select {
	case b := <-first:
		switch b {
		case 0x16:
			// A TLS handshake record: the ClientHello.
		case 'C':
			t.Fatal("an https:// proxy was sent a plaintext CONNECT (credentials in clear)")
		default:
			t.Fatalf("proxy's first byte = %#x, want 0x16 (TLS handshake)", b)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("WebKit never connected to the https:// proxy")
	}
}

func TestDarwinPopupCheckNavigateDeniedBeforeAllocation(t *testing.T) {
	win := newTestNSWindow(t, 400, 300)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<!doctype html><title>Opener</title>`)
	})
	var (
		mu     sync.Mutex
		asked  []NavigationRequest
		popups atomic.Int32
	)
	rec := &recorder{}
	cb := rec.callbacks()
	cb.OnPopup = func(_ uint64, child View, _ string) { popups.Add(1); child.Close() }
	parent := newTestView(t, win, Config{
		Ephemeral:     true,
		CustomSchemes: map[string]http.Handler{"mako-deny": handler},
		CheckNavigate: func(req NavigationRequest) bool {
			mu.Lock()
			asked = append(asked, req)
			mu.Unlock()
			return !req.IsPopup
		},
	}, cb)
	parent.LoadURL("mako-deny://app/")
	rec.waitTitle(t, "Opener")

	darwinRegMu.RLock()
	viewsBefore := len(viewsByWebView)
	darwinRegMu.RUnlock()
	if got := evalJS(t, parent, `String(window.open('mako-deny://app/popup', '_blank'))`); got != `"null"` {
		t.Fatalf("window.open returned %s, want null for a refused popup", got)
	}
	waitFor(t, 5*time.Second, "CheckNavigate asked about the popup", func() bool {
		mu.Lock()
		defer mu.Unlock()
		for _, r := range asked {
			if r.IsPopup && r.IsMainFrame && r.URL == "mako-deny://app/popup" && !r.IsExternalScheme {
				return true
			}
		}
		return false
	})
	time.Sleep(200 * time.Millisecond)
	if n := popups.Load(); n != 0 {
		t.Fatalf("OnPopup ran %d times for a refused popup", n)
	}
	darwinRegMu.RLock()
	viewsAfter := len(viewsByWebView)
	darwinRegMu.RUnlock()
	if viewsAfter != viewsBefore {
		t.Fatalf("a refused popup allocated a WebView (%d -> %d)", viewsBefore, viewsAfter)
	}
	if r := rec.get(); r.title != "Opener" || strings.Contains(r.url, "popup") {
		t.Fatalf("the opener navigated: %+v", r)
	}
}

func TestDarwinPopupLifecycle(t *testing.T) {
	win := newTestNSWindow(t, 400, 300)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/closer":
			_, _ = io.WriteString(w, `<!doctype html><title>Closer</title><script>window.close()</script>`)
		case "/popup":
			_, _ = io.WriteString(w, `<!doctype html><title>PopupPage</title><script>
				if (window.opener) { window.opener.postMessage('oauth-ok', '*'); }
			</script>`)
		case "/popup2":
			_, _ = io.WriteString(w, `<!doctype html><title>PopupTwo</title>`)
		default:
			_, _ = io.WriteString(w, `<!doctype html><title>ParentPage</title><script>
				window.__msg = '';
				window.addEventListener('message', function(e) { window.__msg = e.data; });
			</script>`)
		}
	})

	var (
		mu       sync.Mutex
		children []View
		bound    atomic.Int32
	)
	prec := &recorder{}
	pcb := prec.callbacks()
	pcb.OnPopup = func(_ uint64, child View, _ string) {
		// Like the host: bind the close at once; mount (Reparent) later.
		child.(PopupCloseBinder).BindPopupClose(func() { bound.Add(1) })
		mu.Lock()
		children = append(children, child)
		mu.Unlock()
	}
	parent, err := DefaultDriver().Create(Config{
		Ephemeral:     true,
		CustomSchemes: map[string]http.Handler{"mako-pop": handler},
	}, win.target(1), pcb)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	parent.LoadURL("mako-pop://app/parent")
	prec.waitTitle(t, "ParentPage")
	childN := func(i int) View {
		waitFor(t, 10*time.Second, "popup created", func() bool {
			mu.Lock()
			defer mu.Unlock()
			return len(children) > i
		})
		mu.Lock()
		defer mu.Unlock()
		return children[i]
	}

	// 1. A popup that closes itself before it is mounted: the binder hears
	// it, and so does the OnClosed the first Reparent brings.
	evalJS(t, parent, `window.open('mako-pop://app/closer'); 1`)
	closer := childN(0)
	defer closer.Close()
	waitFor(t, 10*time.Second, "close binder fired", func() bool { return bound.Load() == 1 })
	crec := &recorder{}
	if err := closer.Reparent(win.target(2), crec.callbacks()); err != nil {
		t.Fatal(err)
	}
	if n := crec.get().closed; n != 1 {
		t.Fatalf("OnClosed after Reparent ran %d times, want 1", n)
	}
	if err := closer.Reparent(win.target(3), crec.callbacks()); err != nil {
		t.Fatal(err)
	}
	if n := crec.get().closed; n != 1 {
		t.Fatalf("OnClosed replayed again on a second Reparent (%d)", n)
	}
	closer.(PopupCloseBinder).BindPopupClose(func() { bound.Add(1) })
	if n := bound.Load(); n != 1 {
		t.Fatalf("close binder ran %d times, want once", n)
	}

	// 2. A popup that loaded before it was mounted: Reparent replays its state.
	evalJS(t, parent, `window.open('mako-pop://app/popup', '_blank'); 1`)
	popup := childN(1)
	defer popup.Close()
	dpop := popup.(*darwinView)
	waitFor(t, 10*time.Second, "popup loaded unmounted", func() bool {
		var title string
		runOnMain(func() { title = cocoa.GoString(dpop.webView.Send(selTitle)) })
		return title == "PopupPage"
	})
	waitFor(t, 10*time.Second, "opener postMessage delivered", func() bool {
		return evalJS(t, parent, `window.__msg`) == `"oauth-ok"`
	})
	rec := &recorder{}
	if err := popup.Reparent(win.target(4), rec.callbacks()); err != nil {
		t.Fatal(err)
	}
	if got := rec.get(); got.title != "PopupPage" || got.url != "mako-pop://app/popup" || got.loading {
		t.Fatalf("Reparent replayed title=%q url=%q loading=%v", got.title, got.url, got.loading)
	}
	popup.SetBounds(image.Rect(0, 0, 200, 200), image.Rect(0, 0, 200, 200), 2)
	popup.SetVisible(true)

	// 3. The popup's custom scheme outlives its opener.
	parent.Close()
	popup.LoadURL("mako-pop://app/popup2")
	rec.waitTitle(t, "PopupTwo")

	// 4. window.close() in a mounted popup reports OnClosed.
	evalJS(t, popup, `window.close(); 1`)
	waitFor(t, 10*time.Second, "popup OnClosed", func() bool { return rec.get().closed == 1 })
	if n := bound.Load(); n != 2 {
		t.Fatalf("close binder ran %d times in all, want 2", n)
	}
}

func TestDarwinSchemeHandlerClosedFailsLoad(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	dv := newTestView(t, win, Config{Ephemeral: true, CustomSchemes: map[string]http.Handler{"mako-gone": http.NotFoundHandler()}}, rec.callbacks())
	// Close the handlers under a live view, as the last close of a shared
	// set would: a load must fail, not hang.
	runOnMain(func() {
		dv.schemes.mu.Lock()
		hs := dv.schemes.handlers
		dv.schemes.mu.Unlock()
		for _, h := range hs {
			h.close()
		}
	})
	dv.LoadURL("mako-gone://x/")
	waitFor(t, 5*time.Second, "a closed scheme handler fails the load", func() bool {
		r := rec.get()
		return r.lastErr != "" && !r.loading
	})
}

func TestDarwinServerTrustOffMainAndPanicSafe(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<!doctype html><title>TLSOK</title>`)
	}))
	defer srv.Close()

	var (
		decMu     sync.Mutex
		decisions []bool
	)
	hook := func(allowed bool) { decMu.Lock(); decisions = append(decisions, allowed); decMu.Unlock() }
	testHookCertDecided.Store(&hook)
	defer testHookCertDecided.Store(nil)
	getDecisions := func() []bool { decMu.Lock(); defer decMu.Unlock(); return append([]bool(nil), decisions...) }

	win := newTestNSWindow(t, 300, 200)
	var calls, onMain atomic.Int32
	rec := &recorder{}
	view := newTestView(t, win, Config{Ephemeral: true, CheckCertError: func(host string, err error) bool {
		calls.Add(1)
		if isMainThread() {
			onMain.Add(1)
		}
		if host != "127.0.0.1" || err == nil {
			t.Errorf("CheckCertError(%q, %v)", host, err)
		}
		panic("boom")
	}}, rec.callbacks())
	view.LoadURL(srv.URL + "/")
	waitFor(t, 10*time.Second, "certificate decision", func() bool { return len(getDecisions()) > 0 })
	waitFor(t, 10*time.Second, "load settled", func() bool { r := rec.get(); return r.loaded && !r.loading })
	time.Sleep(200 * time.Millisecond)
	if d := getDecisions(); len(d) != int(calls.Load()) {
		t.Fatalf("%d decisions for %d CheckCertError calls: each challenge must complete exactly once", len(d), calls.Load())
	}
	for _, allowed := range getDecisions() {
		if allowed {
			t.Fatal("a panicking CheckCertError allowed the certificate")
		}
	}
	if rec.get().title == "TLSOK" {
		t.Fatal("the page loaded despite the refused certificate")
	}

	rec2 := &recorder{}
	view2 := newTestView(t, win, Config{Ephemeral: true, CheckCertError: func(string, error) bool {
		calls.Add(1)
		if isMainThread() {
			onMain.Add(1)
		}
		return true
	}}, rec2.callbacks())
	view2.LoadURL(srv.URL + "/")
	rec2.waitTitle(t, "TLSOK")
	if n := onMain.Load(); n != 0 {
		t.Fatalf("CheckCertError ran on the main thread %d times", n)
	}
}

func TestDarwinEvalJSThreadingCancellationAndJSON(t *testing.T) {
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	dv := newTestView(t, win, Config{Ephemeral: true}, rec.callbacks())
	dv.LoadHTML(`<!doctype html><title>JS</title>`, "https://js.invalid/")
	rec.waitTitle(t, "JS")

	var evalErr, snapErr error
	runOnMain(func() {
		_, evalErr = dv.EvalJS(context.Background(), "1")
		_, snapErr = dv.Snapshot(context.Background())
	})
	if !errors.Is(evalErr, errOnMainThread) || !errors.Is(snapErr, errOnMainThread) {
		t.Fatalf("on the main thread EvalJS err = %v, Snapshot err = %v; want errOnMainThread", evalErr, snapErr)
	}

	for script, want := range map[string]string{
		`true`:                     "true",
		`false`:                    "false",
		`'s'`:                      `"s"`,
		`'a/b "q"'`:                `"a/b \"q\""`,
		`({a:1})`:                  `{"a":1}`,
		`[1,'x',null]`:             `[1,"x",null]`,
		`null`:                     "null",
		`undefined`:                "null",
		`1.5`:                      "1.5",
		`42`:                       "42",
		`NaN`:                      "null",
		`document.title`:           `"JS"`,
		`(function(){ return })()`: "null",
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		got, err := dv.EvalJS(ctx, script)
		cancel()
		if err != nil {
			t.Errorf("EvalJS(%s) err = %v", script, err)
			continue
		}
		if got != want {
			t.Errorf("EvalJS(%s) = %s, want %s", script, got, want)
		}
	}
	if got := evalJS(t, dv, `new Date(0)`); !strings.HasPrefix(got, `"`) {
		t.Errorf("EvalJS(new Date(0)) = %s, want a JSON string", got)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := dv.EvalJS(ctx, `var t = Date.now() + 1500; while (Date.now() < t) {}; 'late'`)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("EvalJS err = %v, want context.DeadlineExceeded", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("EvalJS returned %v after its context ended", d)
	}
	// An already-ended context never reaches the page.
	done, cancelDone := context.WithCancel(context.Background())
	cancelDone()
	if _, err := dv.EvalJS(done, `window.__ran = 1`); !errors.Is(err, context.Canceled) {
		t.Fatalf("EvalJS with a cancelled context err = %v", err)
	}
	waitFor(t, 5*time.Second, "page responsive again", func() bool { return evalJS(t, dv, `1`) == "1" })
}

func TestDarwinStopCancelsLoadQueuedBehindRuleCompile(t *testing.T) {
	// Forget the compiled lists so the next view waits for a compile.
	var stale []objc.ID
	ruleListMu.Lock()
	for i := range ruleLists {
		if ruleLists[i].compiled != 0 {
			stale = append(stale, ruleLists[i].compiled)
			ruleLists[i].compiled = 0
		}
	}
	ruleListMu.Unlock()
	runOnMain(func() {
		for _, id := range stale {
			id.Send(cocoa.SelRelease)
		}
	})

	var hits atomic.Int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = io.WriteString(w, `<!doctype html><title>Loaded</title>`)
	})
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	var (
		view    View
		err     error
		pending bool
	)
	// All on the main thread in one turn, so the compile cannot finish between.
	runOnMain(func() {
		view, err = DefaultDriver().Create(Config{Ephemeral: true, BlockDirectLoopback: true, CustomSchemes: map[string]http.Handler{"mako-stop": handler}}, win.target(1), rec.callbacks())
		if err != nil {
			return
		}
		dv := view.(*darwinView)
		dv.mu.Lock()
		pending = dv.rulesPending
		dv.mu.Unlock()
		view.LoadURL("mako-stop://x/")
		view.Stop()
	})
	if err != nil {
		t.Fatal(err)
	}
	defer view.Close()
	if !pending {
		t.Fatal("the rule list was not compiling; cannot exercise the queued load")
	}
	dv := view.(*darwinView)
	waitFor(t, 10*time.Second, "rule list compiled", func() bool {
		dv.mu.Lock()
		defer dv.mu.Unlock()
		return !dv.rulesPending
	})
	time.Sleep(300 * time.Millisecond)
	if n := hits.Load(); n != 0 {
		t.Fatalf("a load stopped while queued ran anyway (%d hits)", n)
	}
	view.LoadURL("mako-stop://x/")
	rec.waitTitle(t, "Loaded")
}

func TestDarwinWebContentProcessCrashReloadsOnce(t *testing.T) {
	pidSel := objc.RegisterName("_webProcessIdentifier")
	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	var served atomic.Int32
	page := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		served.Add(1)
		_, _ = io.WriteString(w, `<!doctype html><title>Alive</title>`)
	})
	dv := newTestView(t, win, Config{Ephemeral: true, CustomSchemes: map[string]http.Handler{"mako-crash": page}}, rec.callbacks())
	var canKill bool
	runOnMain(func() { canKill = objc.Send[bool](dv.webView, selRespondsToSelector, pidSel) })
	if !canKill {
		t.Skip("WKWebView lacks _webProcessIdentifier; cannot crash its content process here")
	}
	dv.LoadURL("mako-crash://app/")
	rec.waitTitle(t, "Alive")
	// SIGKILL the page's web content process, as a crash would end it.
	kill := func() {
		t.Helper()
		var pid int32
		runOnMain(func() { pid = objc.Send[int32](dv.webView, pidSel) })
		if pid <= 0 {
			t.Fatalf("web content pid = %d", pid)
		}
		if err := syscall.Kill(int(pid), syscall.SIGKILL); err != nil {
			t.Fatalf("kill %d: %v", pid, err)
		}
	}

	kill()
	waitFor(t, 10*time.Second, "recoverable crash reported", func() bool { return len(rec.get().crashes) == 1 })
	if c := rec.get().crashes; c[0] {
		t.Fatal("the first crash was reported fatal")
	}
	waitFor(t, 10*time.Second, "page reloaded after the crash", func() bool {
		return served.Load() == 2 && evalJSOK(dv, `document.title`) == `"Alive"`
	})

	// Dying again soon after the reload is reported fatal, for the host to replace the view.
	kill()
	waitFor(t, 10*time.Second, "fatal crash reported", func() bool { return len(rec.get().crashes) == 2 })
	if c := rec.get().crashes; !c[1] {
		t.Fatal("a second crash right after the reload was not reported fatal")
	}
}

func evalJSOK(v View, script string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got, err := v.EvalJS(ctx, script)
	if err != nil {
		return ""
	}
	return got
}

func TestDarwinWKWebViewCookiesInitialSetAndDelete(t *testing.T) {
	if !atLeastMacOS(14) {
		t.Skip("WKWebView cookie test requires macOS 14+")
	}
	var (
		mu      sync.Mutex
		cookies = map[string]string{}
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		cookies[r.URL.Path] = r.Header.Get("Cookie")
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<!doctype html><html><head><title>%s</title></head><body>ok</body></html>`, strings.TrimPrefix(r.URL.Path, "/"))
	}))
	defer srv.Close()

	cookieFor := func(path string) string {
		mu.Lock()
		defer mu.Unlock()
		return cookies[path]
	}

	win := newTestNSWindow(t, 300, 200)
	rec := &recorder{}
	dv := newTestView(t, win, Config{
		Ephemeral:  true,
		InitialURL: srv.URL + "/first",
		InitialCookies: []Cookie{
			{
				Name:     "session",
				Value:    "secret-http-only",
				Domain:   "127.0.0.1",
				Path:     "/",
				Expires:  time.Now().Add(time.Hour),
				HTTPOnly: true,
				SameSite: CookieSameSiteLax,
			},
			{
				Name:   "ui",
				Value:  "dark",
				Domain: "127.0.0.1",
				Path:   "/",
			},
		},
	}, rec.callbacks())

	rec.waitTitle(t, "first")
	firstHdr := cookieFor("/first")
	if !strings.Contains(firstHdr, "session=secret-http-only") || !strings.Contains(firstHdr, "ui=dark") {
		t.Fatalf("/first Cookie header = %q, want both session=secret-http-only and ui=dark", firstHdr)
	}

	// HttpOnly cookie must NOT be readable from document.cookie, while ui=dark must be.
	docCookie := evalJS(t, dv, `document.cookie`)
	if !strings.Contains(docCookie, "ui=dark") {
		t.Fatalf("document.cookie = %s, want ui=dark", docCookie)
	}
	if strings.Contains(docCookie, "secret-http-only") {
		t.Fatalf("HttpOnly cookie leaked into document.cookie: %s", docCookie)
	}

	// Live SetCookies updates an existing view's store.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := dv.SetCookies(ctx, []Cookie{
		{
			Name:     "live",
			Value:    "token-2",
			Domain:   "127.0.0.1",
			Path:     "/",
			HTTPOnly: true,
		},
	}); err != nil {
		t.Fatalf("SetCookies failed: %v", err)
	}
	dv.LoadURL(srv.URL + "/second")
	rec.waitTitle(t, "second")
	secondHdr := cookieFor("/second")
	if !strings.Contains(secondHdr, "live=token-2") || !strings.Contains(secondHdr, "session=secret-http-only") {
		t.Fatalf("/second Cookie header = %q, want live=token-2 and session=secret-http-only", secondHdr)
	}

	// DeleteAllCookies clears all cookies from the store.
	if err := dv.DeleteAllCookies(ctx); err != nil {
		t.Fatalf("DeleteAllCookies failed: %v", err)
	}
	dv.LoadURL(srv.URL + "/third")
	rec.waitTitle(t, "third")
	if thirdHdr := cookieFor("/third"); thirdHdr != "" {
		t.Fatalf("/third Cookie header after DeleteAllCookies = %q, want empty", thirdHdr)
	}
}

func TestDarwinWKWebExtensionMV3ContentScriptAndUnload(t *testing.T) {
	ed, ok := DefaultDriver().(ExtensionDriver)
	if !ok || !ed.ExtensionsAvailable() {
		t.Skip("WKWebExtension requires macOS 15.4+")
	}

	extDir := t.TempDir()
	manifest := `{
		"manifest_version": 3,
		"name": "Mako Test Extension",
		"version": "1.2.3",
		"description": "Injects a test marker into pages",
		"permissions": ["storage"],
		"host_permissions": ["http://127.0.0.1/*"],
		"action": {
			"default_title": "Mako Test Action",
			"default_popup": "popup.html"
		},
		"content_scripts": [{
			"matches": ["http://127.0.0.1/*"],
			"js": ["content.js"],
			"run_at": "document_idle"
		}]
	}`
	if err := os.WriteFile(filepath.Join(extDir, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	contentJS := `
		var el = document.createElement('div');
		el.id = 'mako-ext-marker';
		el.textContent = 'injected-ok';
		document.body.appendChild(el);
	`
	if err := os.WriteFile(filepath.Join(extDir, "content.js"), []byte(contentJS), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "popup.html"), []byte(`<!doctype html><html><body>Popup OK</body></html>`), 0o600); err != nil {
		t.Fatal(err)
	}

	const profileID = "test-ext-mv3"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = ed.SyncExtensions(cleanCtx, profileID, nil)
	})

	infos, err := ed.SyncExtensions(ctx, profileID, []ExtensionSpec{{ID: "mako.test.ext", Path: extDir}})
	if err != nil {
		t.Fatalf("SyncExtensions failed: %v", err)
	}
	if len(infos) != 1 {
		t.Fatalf("len(infos) = %d, want 1", len(infos))
	}
	if infos[0].Name != "Mako Test Extension" || infos[0].Version != "1.2.3" || !infos[0].HasPopup || infos[0].ActionLabel != "Mako Test Action" {
		t.Fatalf("unexpected ExtensionInfo: %+v", infos[0])
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<!doctype html><html><head><title>ExtPage</title></head><body>hello</body></html>`)
	}))
	defer srv.Close()

	win := newTestNSWindow(t, 320, 240)
	rec := &recorder{}
	dv := newTestView(t, win, Config{
		Ephemeral:        true,
		ExtensionProfile: profileID,
		InitialURL:       srv.URL + "/page",
	}, rec.callbacks())
	rec.waitTitle(t, "ExtPage")

	// Wait for the MV3 content script to inject #mako-ext-marker into the DOM.
	waitFor(t, 5*time.Second, "content script injection", func() bool {
		return evalJSOK(dv, `(document.getElementById('mako-ext-marker') || {}).textContent || ''`) == `"injected-ok"`
	})

	// Unload extension and confirm a fresh page does not get the marker.
	after, err := ed.SyncExtensions(ctx, profileID, nil)
	if err != nil {
		t.Fatalf("unload SyncExtensions failed: %v", err)
	}
	if len(after) != 0 {
		t.Fatalf("expected 0 loaded extensions after unload, got %d", len(after))
	}
	dv.LoadURL(srv.URL + "/after-unload")
	waitFor(t, 5*time.Second, "after-unload navigation", func() bool {
		return strings.HasSuffix(evalJSOK(dv, `location.pathname`), `/after-unload"`)
	})
	time.Sleep(150 * time.Millisecond)
	if got := evalJSOK(dv, `(document.getElementById('mako-ext-marker') || {}).textContent || ''`); got != `""` {
		t.Fatalf("marker unexpectedly present after unload: %s", got)
	}
}

func TestDarwinWKWebExtensionCompatShimBackgroundScript(t *testing.T) {
	ed, ok := DefaultDriver().(ExtensionDriver)
	if !ok || !ed.ExtensionsAvailable() {
		t.Skip("WKWebExtension requires macOS 15.4+")
	}

	extDir := t.TempDir()
	manifest := `{
		"manifest_version": 3,
		"name": "Compat Shim Test",
		"description": "Verifies WebExtension compatibility shim",
		"version": "1.0.0",
		"background": {
			"scripts": ["background.js"]
		},
		"permissions": ["storage"],
		"action": {
			"default_title": "Compat"
		}
	}`
	if err := os.WriteFile(filepath.Join(extDir, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	// Exercises APIs missing from stock WebKit (such as Proton Pass's
	// browser.runtime.onUpdateAvailable.addListener and storage.session) AND
	// verifies overwriting globalThis.browser in strict mode does not break
	// WebKit's runtime.onMessage dispatch.
	bgJS := `
		'use strict';
		const ext = globalThis.browser;
		ext.runtime.onUpdateAvailable.addListener(() => {});
		chrome.runtime.onUpdateAvailable.addListener(() => {});
		ext.idle.onStateChanged.addListener(() => {});
		ext.notifications.onClicked.addListener(() => {});
		globalThis.browser = new Proxy(ext, { get() { return undefined; } });
		ext.storage.session.set({ ok: true }).then(() => {
			ext.action.setBadgeText({ text: "OK" });
		});
	`
	if err := os.WriteFile(filepath.Join(extDir, "background.js"), []byte(bgJS), 0o600); err != nil {
		t.Fatal(err)
	}

	const profileID = "test-ext-compat-shim"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = ed.SyncExtensions(cleanCtx, profileID, nil)
	})

	if _, err := ed.SyncExtensions(ctx, profileID, []ExtensionSpec{{ID: "mako.compat.test", Path: extDir}}); err != nil {
		t.Fatalf("SyncExtensions failed: %v", err)
	}

	// Wait until background.js runs cleanly through the shim and sets badge "OK" with zero errors.
	waitFor(t, 6*time.Second, "background script sets badge OK via compat shim", func() bool {
		infos, err := ed.LoadedExtensions(ctx, profileID)
		return err == nil && len(infos) == 1 && infos[0].BadgeText == "OK"
	})
	infos, err := ed.LoadedExtensions(ctx, profileID)
	if err != nil {
		t.Fatalf("LoadedExtensions: %v", err)
	}
	if len(infos[0].Errors) > 0 {
		t.Fatalf("unexpected extension runtime errors: %v", infos[0].Errors)
	}
}

func TestDarwinWKWebExtensionPopupTabsGetCurrentUndefined(t *testing.T) {
	ed, ok := DefaultDriver().(ExtensionDriver)
	if !ok || !ed.ExtensionsAvailable() {
		t.Skip("WKWebExtension requires macOS 15.4+")
	}

	extDir := t.TempDir()
	manifest := `{
		"manifest_version": 3,
		"name": "Popup Size Test",
		"description": "Verifies tabs.getCurrent() returns undefined in action popups",
		"version": "1.0.0",
		"permissions": ["tabs"],
		"action": {
			"default_popup": "popup.html"
		}
	}`
	popupHTML := `<!doctype html><html><head><style>
		:root { --w: 520px; --h: 410px; }
		html, body { margin: 0; width: var(--w); height: var(--h); }
	</style></head><body><div id="state">pending</div><script src="popup.js"></script></body></html>`
	popupJS := `(async () => {
		const tab = await browser.tabs.getCurrent();
		if (tab !== undefined) {
			document.documentElement.style.setProperty('--w', '100%');
			document.documentElement.style.setProperty('--h', '100%');
		}
		document.getElementById('state').textContent = tab === undefined ? 'undefined' : 'defined';
	})();`
	if err := os.WriteFile(filepath.Join(extDir, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "popup.html"), []byte(popupHTML), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "popup.js"), []byte(popupJS), 0o600); err != nil {
		t.Fatal(err)
	}

	const profileID = "test-ext-popup-getcurrent"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = ed.SyncExtensions(cleanCtx, profileID, nil)
	})

	if _, err := ed.SyncExtensions(ctx, profileID, []ExtensionSpec{{ID: "mako.popup.size", Path: extDir}}); err != nil {
		t.Fatalf("SyncExtensions failed: %v", err)
	}

	win := newTestNSWindow(t, 800, 600)
	rec := &recorder{}
	dv := newTestView(t, win, Config{Ephemeral: true, ExtensionProfile: profileID}, rec.callbacks())
	dv.LoadHTML(`<!doctype html><title>Host</title><body>host</body>`, "https://example.com/")
	rec.waitTitle(t, "Host")

	var action, pop, popupWV objc.ID
	runOnMain(func() {
		prof := extProfiles[profileID]
		ent := prof.entries["mako.popup.size"]
		action = ent.ctx.Send(selExtActionForTab, dv.extTab.obj).Send(cocoa.SelRetain)
		pop = action.Send(selExtActionPopupPopover).Send(cocoa.SelRetain)
		popupWV = action.Send(objc.RegisterName("popupWebView")).Send(cocoa.SelRetain)
		pop.Send(selPopoverShowRelativeToRect, cocoa.Rect{
			Origin: cocoa.Point{X: 400, Y: 540},
			Size:   cocoa.Size{W: 32, H: 28},
		}, win.container, nsRectEdgeMinY)
	})
	defer runOnMain(func() {
		if pop != 0 {
			pop.Send(objc.RegisterName("close"))
			pop.Send(cocoa.SelRelease)
		}
		if popupWV != 0 {
			popupWV.Send(cocoa.SelRelease)
		}
		if action != 0 {
			action.Send(cocoa.SelRelease)
		}
	})

	waitFor(t, 5*time.Second, "popup tabs.getCurrent() resolves to undefined", func() bool {
		ch := make(chan string, 1)
		runOnMain(func() {
			blk := objc.NewBlock(func(_ objc.Block, res, errID objc.ID) {
				if errID != 0 {
					ch <- ""
					return
				}
				ch <- nsObjectToJSON(res)
			})
			popupWV.Send(selEvaluateJavaScript, cocoa.String(`(document.getElementById('state') || {}).textContent || ''`), blk)
			blk.Release()
		})
		return <-ch == `"undefined"`
	})

	waitFor(t, 3*time.Second, "popover preferredContentSize matches 520x410", func() bool {
		var sz cocoa.Size
		runOnMain(func() {
			vc := pop.Send(objc.RegisterName("contentViewController"))
			if vc != 0 {
				sz = objc.Send[cocoa.Size](vc, objc.RegisterName("preferredContentSize"))
			}
		})
		return sz.W == 520 && sz.H == 410
	})
}

func TestDarwinWKWebExtensionCancelAndOptionsWindowCleanup(t *testing.T) {
	ed, ok := DefaultDriver().(ExtensionDriver)
	if !ok || !ed.ExtensionsAvailable() {
		t.Skip("WKWebExtension requires macOS 15.4+")
	}

	extDir := t.TempDir()
	manifest := `{
		"manifest_version": 3,
		"name": "Options Cleanup Test",
		"description": "Verifies options window reuse and close cleanup",
		"version": "1.0.0",
		"options_ui": {
			"page": "options.html",
			"open_in_tab": false
		}
	}`
	if err := os.WriteFile(filepath.Join(extDir, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "options.html"), []byte(`<!doctype html><html><body>Options OK</body></html>`), 0o600); err != nil {
		t.Fatal(err)
	}

	const profileID = "test-ext-opt-cleanup"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		_, _ = ed.SyncExtensions(cleanCtx, profileID, nil)
	})

	// 1. Pre-cancelled context in loadOneDarwinExtension returns context.Canceled cleanly.
	if _, err := ed.SyncExtensions(ctx, profileID, nil); err != nil {
		t.Fatalf("init profile: %v", err)
	}
	darwinExtMu.RLock()
	prof := extProfiles[profileID]
	darwinExtMu.RUnlock()
	if prof == nil {
		t.Fatal("extension profile not created")
	}
	canceledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	if err := loadOneDarwinExtension(canceledCtx, loadDarwinRuntime(), prof, ExtensionSpec{ID: "mako.opt.cancel", Path: extDir}); !errors.Is(err, context.Canceled) {
		t.Fatalf("loadOneDarwinExtension(canceled) = %v, want context.Canceled", err)
	}

	// 2. Load the extension and open its options window twice -> must reuse one window.
	if _, err := ed.SyncExtensions(ctx, profileID, []ExtensionSpec{{ID: "mako.opt.test", Path: extDir}}); err != nil {
		t.Fatalf("SyncExtensions failed: %v", err)
	}
	win := newTestNSWindow(t, 400, 300)
	rec := &recorder{}
	dv := newTestView(t, win, Config{Ephemeral: true, ExtensionProfile: profileID}, rec.callbacks())

	if err := dv.OpenExtensionOptions(ctx, "mako.opt.test"); err != nil {
		t.Fatalf("first OpenExtensionOptions failed: %v", err)
	}
	prof.mu.Lock()
	firstEntry := prof.optWindows["mako.opt.test"]
	firstCount := len(prof.optWindows)
	var firstWin objc.ID
	if firstEntry != nil {
		firstWin = firstEntry.win
	}
	prof.mu.Unlock()
	if firstCount != 1 || firstWin == 0 {
		t.Fatalf("after first open: optWindows=%d win=%#x, want 1 non-zero", firstCount, firstWin)
	}

	if err := dv.OpenExtensionOptions(ctx, "mako.opt.test"); err != nil {
		t.Fatalf("second OpenExtensionOptions failed: %v", err)
	}
	prof.mu.Lock()
	secondEntry := prof.optWindows["mako.opt.test"]
	secondCount := len(prof.optWindows)
	var secondWin objc.ID
	if secondEntry != nil {
		secondWin = secondEntry.win
	}
	prof.mu.Unlock()
	if secondCount != 1 || secondWin != firstWin {
		t.Fatalf("second open did not reuse options window: count=%d win=%#x want=%#x", secondCount, secondWin, firstWin)
	}

	// 3. Closing the options NSWindow triggers NSWindowWillCloseNotification and cleans up optWindows.
	runOnMain(func() {
		firstWin.Send(selWindowClose)
	})
	prof.mu.Lock()
	afterCloseCount := len(prof.optWindows)
	prof.mu.Unlock()
	if afterCloseCount != 0 {
		t.Fatalf("after closing options window: len(optWindows) = %d, want 0", afterCloseCount)
	}

	// 4. Reopening creates a fresh window, and unloading the extension closes & removes it.
	if err := dv.OpenExtensionOptions(ctx, "mako.opt.test"); err != nil {
		t.Fatalf("third OpenExtensionOptions failed: %v", err)
	}
	prof.mu.Lock()
	reopenCount := len(prof.optWindows)
	prof.mu.Unlock()
	if reopenCount != 1 {
		t.Fatalf("after reopen: len(optWindows) = %d, want 1", reopenCount)
	}
	if _, err := ed.SyncExtensions(ctx, profileID, nil); err != nil {
		t.Fatalf("unload SyncExtensions failed: %v", err)
	}
	prof.mu.Lock()
	afterUnloadCount := len(prof.optWindows)
	prof.mu.Unlock()
	if afterUnloadCount != 0 {
		t.Fatalf("after unload: len(optWindows) = %d, want 0", afterUnloadCount)
	}
}

var (
	testOpenPanelParamsOnce sync.Once
	clsTestOpenPanelParams  objc.Class
	testParamsAllowMultiple atomic.Bool
	testParamsAllowDirs     atomic.Bool
)

func testOpenPanelParamsClass(t *testing.T) objc.Class {
	t.Helper()
	testOpenPanelParamsOnce.Do(func() {
		var err error
		clsTestOpenPanelParams, err = objc.RegisterClass(
			"GguiTestOpenPanelParams",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selAllowsMultipleSelection,
					Fn:  func(_ objc.ID, _ objc.SEL) bool { return testParamsAllowMultiple.Load() },
				},
				{
					Cmd: selAllowsDirectories,
					Fn:  func(_ objc.ID, _ objc.SEL) bool { return testParamsAllowDirs.Load() },
				},
			},
		)
		if err != nil {
			panic(err)
		}
	})
	return clsTestOpenPanelParams
}

func TestDarwinRunOpenPanelParametersLifecycleAndClose(t *testing.T) {
	if !(&darwinDriver{}).Available() {
		t.Skip("WebKit unavailable")
	}

	selCanChooseFiles := objc.RegisterName("canChooseFiles")
	selCanChooseDirs := objc.RegisterName("canChooseDirectories")
	paramsCls := testOpenPanelParamsClass(t)

	tw := newTestNSWindow(t, 400, 300)
	v, err := (&darwinDriver{}).Create(Config{Restricted: true, Ephemeral: true}, tw.target(1), Callbacks{})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	dv := v.(*darwinView)

	var (
		delegate objc.ID
		wv       objc.ID
	)
	runOnMain(func() {
		dv.mu.Lock()
		delegate = dv.delegate
		wv = dv.webView
		dv.mu.Unlock()
		if !objc.Send[bool](delegate, selRespondsToSelector, selRunOpenPanel) {
			t.Errorf("GguiWKDelegate does not respond to %s", "webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:")
		}
	})

	type presentedPanel struct {
		panel     objc.ID
		win       objc.ID
		canFiles  bool
		canDirs   bool
		multi     bool
		complete  func(int64)
		dismissed atomic.Int32
	}
	var current atomic.Pointer[presentedPanel]
	var presentCount atomic.Int32

	hook := func(panel, win objc.ID, complete func(int64)) func() {
		presentCount.Add(1)
		p := &presentedPanel{
			panel:    panel,
			win:      win,
			canFiles: objc.Send[bool](panel, selCanChooseFiles),
			canDirs:  objc.Send[bool](panel, selCanChooseDirs),
			multi:    objc.Send[bool](panel, selAllowsMultipleSelection),
			complete: complete,
		}
		current.Store(p)
		return func() {
			p.dismissed.Add(1)
		}
	}
	prevHook := testHookPresentOpenPanel.Swap(&hook)
	t.Cleanup(func() { testHookPresentOpenPanel.Store(prevHook) })

	invokeOpenPanel := func(multi, dirs bool) (calls *atomic.Int32, gotURLs *atomic.Uintptr) {
		calls = &atomic.Int32{}
		gotURLs = &atomic.Uintptr{}
		testParamsAllowMultiple.Store(multi)
		testParamsAllowDirs.Store(dirs)
		runOnMain(func() {
			params := objc.ID(paramsCls).Send(cocoa.SelNew)
			defer params.Send(cocoa.SelRelease)
			blk := objc.NewBlock(func(_ objc.Block, urls objc.ID) {
				calls.Add(1)
				gotURLs.Store(uintptr(urls))
			})
			defer blk.Release()
			delegate.Send(selRunOpenPanel, wv, params, uintptr(0), blk)
		})
		return calls, gotURLs
	}

	// 1. Single file selection + OK response passes panel.URLs once and ignores duplicate completion.
	calls1, urls1 := invokeOpenPanel(false, false)
	p1 := current.Load()
	if p1 == nil {
		t.Fatal("expected open panel to be presented for single file")
	}
	if !p1.canFiles || p1.canDirs || p1.multi {
		t.Fatalf("single file panel flags = (files=%v, dirs=%v, multi=%v), want (true, false, false)", p1.canFiles, p1.canDirs, p1.multi)
	}
	if p1.win != tw.win {
		t.Fatalf("panel host window = %#x, want %#x", p1.win, tw.win)
	}
	if calls1.Load() != 0 {
		t.Fatalf("completionHandler called prematurely: %d", calls1.Load())
	}
	runOnMain(func() {
		p1.complete(nsModalResponseOK)
		p1.complete(nsModalResponseCancel) // must be ignored
	})
	if calls1.Load() != 1 {
		t.Fatalf("OK completion count = %d, want 1", calls1.Load())
	}
	if urls1.Load() == 0 {
		t.Fatal("OK completion passed nil URLs, want non-nil NSArray from NSOpenPanel.URLs")
	}

	// 2. Multiple + directory selection + Cancel response passes nil once.
	calls2, urls2 := invokeOpenPanel(true, true)
	p2 := current.Load()
	if !p2.canFiles || !p2.canDirs || !p2.multi {
		t.Fatalf("multi+dir panel flags = (files=%v, dirs=%v, multi=%v), want (true, true, true)", p2.canFiles, p2.canDirs, p2.multi)
	}
	runOnMain(func() {
		p2.complete(nsModalResponseCancel)
	})
	if calls2.Load() != 1 {
		t.Fatalf("Cancel completion count = %d, want 1", calls2.Load())
	}
	if urls2.Load() != 0 {
		t.Fatalf("Cancel completion passed %#x, want nil (0)", urls2.Load())
	}

	// 3. Closing the view while an open panel is still open completes the
	// handler with nil before Close returns, dismisses the panel, and ignores
	// any subsequent late panel completion.
	calls3, urls3 := invokeOpenPanel(false, false)
	p3 := current.Load()
	v.Close()
	if calls3.Load() != 1 {
		t.Fatalf("Close completion count = %d, want 1", calls3.Load())
	}
	if urls3.Load() != 0 {
		t.Fatalf("Close completion passed %#x, want nil (0)", urls3.Load())
	}
	if p3.dismissed.Load() != 1 {
		t.Fatalf("Close dismiss count = %d, want 1", p3.dismissed.Load())
	}
	runOnMain(func() {
		p3.complete(nsModalResponseOK) // late completion after Close must be a no-op
	})
	if calls3.Load() != 1 {
		t.Fatalf("late completion after Close invoked handler again: count=%d", calls3.Load())
	}

	// 4. Invoking the delegate after Close immediately calls completionHandler(nil)
	// without presenting a new panel.
	beforeCount := presentCount.Load()
	runOnMain(func() {
		// Retain a detached GguiWKDelegate instance (not registered in viewsByDelegate)
		// to exercise the nil-view delegate guard safely.
		detached := objc.ID(clsGguiWKDelegate).Send(cocoa.SelNew)
		defer detached.Send(cocoa.SelRelease)
		var calls4 atomic.Int32
		var urls4 atomic.Uintptr
		urls4.Store(1)
		blk := objc.NewBlock(func(_ objc.Block, urls objc.ID) {
			calls4.Add(1)
			urls4.Store(uintptr(urls))
		})
		defer blk.Release()
		detached.Send(selRunOpenPanel, uintptr(0), uintptr(0), uintptr(0), blk)
		if calls4.Load() != 1 || urls4.Load() != 0 {
			t.Fatalf("detached delegate completion = (calls=%d, urls=%#x), want (1, 0)", calls4.Load(), urls4.Load())
		}
	})
	if presentCount.Load() != beforeCount {
		t.Fatalf("detached delegate unexpectedly presented a panel")
	}
}

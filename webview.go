package ggui

import (
	"context"
	"errors"
	"image"
	"image/color"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
)

// ErrWebViewUnavailable reports that no native web engine is available on the
// active platform or backend (e.g. PlatformRemote or missing OS runtime).
var ErrWebViewUnavailable = webview.ErrUnavailable

// ErrWebViewClosed reports that an operation was attempted on a permanently
// closed WebViewController.
var ErrWebViewClosed = errors.New("ggui: webview controller closed")

// ErrWebViewUIThread reports that WebViewController.EvalJS or Snapshot was
// called on the UI goroutine. Both wait for an answer the web engine delivers
// through the very loop that goroutine runs, so waiting there would never
// end: call them from another goroutine, and Post the result back.
var ErrWebViewUIThread = errors.New("ggui: WebViewController.EvalJS and Snapshot wait for the web engine and must not be called on the UI goroutine; call them from another goroutine")

// NavigationRequest describes a pending navigation passed to WebViewConfig.CheckNavigate.
type NavigationRequest = webview.NavigationRequest

// WebViewCookie describes an HTTP cookie that can be installed into a WebView's
// cookie store, including HttpOnly, Secure, and SameSite cookies.
type WebViewCookie = webview.Cookie

// WebViewCookieSameSite specifies the SameSite attribute of an HTTP cookie.
type WebViewCookieSameSite = webview.CookieSameSite

const (
	WebViewCookieSameSiteDefault = webview.CookieSameSiteDefault
	WebViewCookieSameSiteNone    = webview.CookieSameSiteNone
	WebViewCookieSameSiteLax     = webview.CookieSameSiteLax
	WebViewCookieSameSiteStrict  = webview.CookieSameSiteStrict
)

// WebViewExtensionSpec describes an unpacked directory or .zip/.xpi archive
// containing a WebExtension manifest.json to load into a WebView profile.
type WebViewExtensionSpec = webview.ExtensionSpec

// WebViewExtensionInfo describes a loaded WebExtension's metadata and action state.
type WebViewExtensionInfo = webview.ExtensionInfo

// WebViewExtensionHooks receives notifications from a loaded WebExtension profile.
type WebViewExtensionHooks = webview.ExtensionHooks

// WebViewExtensionsAvailable reports whether the active platform WebView driver
// supports loading native WebExtensions (e.g. WKWebExtension on macOS 15.4+).
func WebViewExtensionsAvailable() bool {
	if ed, ok := webview.DefaultDriver().(webview.ExtensionDriver); ok {
		return ed.ExtensionsAvailable()
	}
	return false
}

// SyncWebViewExtensions reconciles the loaded WebExtensions for profileID so
// that exactly specs are active. Must not be called on the UI goroutine.
func SyncWebViewExtensions(ctx context.Context, profileID string, specs []WebViewExtensionSpec) ([]WebViewExtensionInfo, error) {
	if onUIGoroutine() {
		return nil, ErrWebViewUIThread
	}
	ed, ok := webview.DefaultDriver().(webview.ExtensionDriver)
	if !ok || !ed.ExtensionsAvailable() {
		return nil, errors.ErrUnsupported
	}
	return ed.SyncExtensions(ctx, profileID, specs)
}

// LoadedWebViewExtensions returns metadata and current toolbar action state for
// every extension loaded in profileID. Must not be called on the UI goroutine.
func LoadedWebViewExtensions(ctx context.Context, profileID string) ([]WebViewExtensionInfo, error) {
	if onUIGoroutine() {
		return nil, ErrWebViewUIThread
	}
	ed, ok := webview.DefaultDriver().(webview.ExtensionDriver)
	if !ok || !ed.ExtensionsAvailable() {
		return nil, errors.ErrUnsupported
	}
	return ed.LoadedExtensions(ctx, profileID)
}

// SetWebViewExtensionHooks registers callbacks for extension-initiated events
// (such as opening tabs or updating toolbar badges) on profileID.
func SetWebViewExtensionHooks(profileID string, hooks WebViewExtensionHooks) {
	if ed, ok := webview.DefaultDriver().(webview.ExtensionDriver); ok && ed.ExtensionsAvailable() {
		ed.SetExtensionHooks(profileID, hooks)
	}
}

// WebViewConfig configures a logical WebViewController's storage, proxy, and
// security boundaries. StoreID maps 1:1 to an immutable (node, policy, session)
// combination; even when Ephemeral is true, distinct sessions must use distinct
// StoreIDs so stores and proxy credentials are never shared.
type WebViewConfig struct {
	StoreID             string
	Ephemeral           bool
	DataDir             string
	InitialURL          string
	InitialCookies      []WebViewCookie
	ExtensionProfile    string
	UserAgent           string
	DevTools            bool
	AllowFileURLs       bool
	ProxyURL            string
	ProxyUser           string
	ProxyPass           string
	Restricted          bool
	BlockDirectLoopback bool
	DisableWebRTC       bool
	CustomSchemes       map[string]http.Handler
	CheckNavigate       func(NavigationRequest) bool
	// CheckCertError is invoked, off the UI thread, when a TLS server
	// certificate for host fails system validation with err. Returning true
	// accepts the certificate for that one challenge. When it is nil every
	// invalid certificate is rejected.
	CheckCertError func(host string, err error) bool

	// OnPopup is invoked on the owning window's UI thread when the web page opens
	// a child popup window (e.g. OAuth window.open) so the host application can
	// mount the child controller while preserving window.opener. If OnPopup is nil,
	// popup views are closed immediately.
	OnPopup func(child *WebViewController, url string)
}

func (c WebViewConfig) toDriver() webview.Config {
	return webview.Config{
		StoreID:             c.StoreID,
		Ephemeral:           c.Ephemeral,
		DataDir:             c.DataDir,
		InitialURL:          c.InitialURL,
		InitialCookies:      slices.Clone(c.InitialCookies),
		ExtensionProfile:    c.ExtensionProfile,
		UserAgent:           c.UserAgent,
		DevTools:            c.DevTools,
		AllowFileURLs:       c.AllowFileURLs,
		ProxyURL:            c.ProxyURL,
		ProxyUser:           c.ProxyUser,
		ProxyPass:           c.ProxyPass,
		Restricted:          c.Restricted,
		BlockDirectLoopback: c.BlockDirectLoopback,
		DisableWebRTC:       c.DisableWebRTC,
		CustomSchemes:       c.CustomSchemes,
		CheckNavigate:       c.CheckNavigate,
		CheckCertError:      c.CheckCertError,
	}
}

// WebViewController owns the logical lifetime and reactive state of a WebView
// independently of any single ggui.Window. Mounting the same controller in
// another window transfers its lease and reparents the underlying native view;
// closing or hiding a window detaches and hides the native view without calling
// Close(). Only explicit Close() permanently tears down the controller.
//
// Control methods (LoadURL, LoadHTML, Suspend, Close) are safe to call from the
// UI thread; if invoked while owned by a live Window, window-local bookkeeping
// and reactive state updates are marshaled to the owning window's UI thread.
type WebViewController struct {
	cfg WebViewConfig

	url       *StateValue[string]
	title     *StateValue[string]
	loading   *StateValue[bool]
	progress  *StateValue[float64]
	canGoBack *StateValue[bool]
	canGoFwd  *StateValue[bool]
	lastError *StateValue[string]
	available *StateValue[bool]
	focused   *StateValue[bool]

	mu                sync.Mutex
	owner             *Window
	lastOwner         *Window
	gen               uint64
	view              webview.View
	mode              webview.RenderMode
	pendingURL        string
	pendingHTML       string
	pendingBase       string
	pendingCookies    []webview.Cookie
	hasHTML           bool
	zoom              float64
	suspended         bool
	inputStale        bool // Suspend's reset of keyProxy and focus has yet to run
	closed            bool
	hasOpener         bool
	parent            *WebViewController
	releaseParentOnce sync.Once
	openChildren      int
	pendingPopups     []*WebViewController
	keyProxy          *webViewKeyHandler

	// pageClosed is set when the page closed a popup's view before the
	// application's OnPopup took the controller: nothing is left to adopt.
	pageClosed bool

	// What a fatal crash of the web content process leaves behind; see crashed.
	crashes     []time.Time      // the fatal crashes of the last webViewCrashWindow
	retryAt     time.Time        // attach makes no view before this
	crashHold   bool             // too many crashes: attach makes none until asked to load
	crashWindow *Window          // the window to wake when a view may be made again
	crashTimer  *time.Timer      // wakes it when retryAt comes
	now         func() time.Time // time.Now, but for a test's clock
}

// A view whose web content process died is made again after
// webViewCrashBackoff, doubled for each crash still within
// webViewCrashWindow, and no more than webViewCrashMax times in that window:
// a page that kills its process on load would otherwise be loaded forever.
const (
	webViewCrashWindow  = 60 * time.Second
	webViewCrashMax     = 3
	webViewCrashBackoff = 250 * time.Millisecond
)

// clock is the time crash recovery and click counting go by.
func (c *WebViewController) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// NewWebViewController creates a new logical WebViewController with cfg.
// No OS WebView is allocated until the controller is painted in a window.
func NewWebViewController(cfg WebViewConfig) *WebViewController {
	c := &WebViewController{
		cfg:            cfg,
		url:            State(cfg.InitialURL),
		title:          State(""),
		loading:        State(false),
		progress:       State(0.0),
		canGoBack:      State(false),
		canGoFwd:       State(false),
		lastError:      State(""),
		available:      State(false),
		focused:        State(false),
		pendingURL:     cfg.InitialURL,
		pendingCookies: slices.Clone(cfg.InitialCookies),
		zoom:           1.0,
	}
	c.keyProxy = &webViewKeyHandler{ctrl: c}
	if l := runningLoop(); l != nil && !l.closed {
		if w, ok := l.host.(*Window); ok && w != nil {
			c.lastOwner = w
		}
	}
	return c
}

// Reactive state accessors.
func (c *WebViewController) URL() Readable[string]       { return c.url }
func (c *WebViewController) Title() Readable[string]     { return c.title }
func (c *WebViewController) Loading() Readable[bool]     { return c.loading }
func (c *WebViewController) Progress() Readable[float64] { return c.progress }
func (c *WebViewController) CanGoBack() Readable[bool]   { return c.canGoBack }
func (c *WebViewController) CanGoFwd() Readable[bool]    { return c.canGoFwd }
func (c *WebViewController) LastError() Readable[string] { return c.lastError }
func (c *WebViewController) Available() Readable[bool]   { return c.available }
func (c *WebViewController) Focused() Readable[bool]     { return c.focused }

// HasOpener reports whether this controller is a popup with an active opener or
// currently owns open child popups, which protects it from idle Suspend().
func (c *WebViewController) HasOpener() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hasOpener || c.openChildren > 0
}

// SetHasOpener marks whether this controller participates in an active opener relationship.
func (c *WebViewController) SetHasOpener(v bool) {
	c.mu.Lock()
	c.hasOpener = v
	c.mu.Unlock()
}

// Suspended reports whether the controller's native view is currently suspended.
func (c *WebViewController) Suspended() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.suspended
}

// Closed reports whether Close() has permanently terminated this controller.
func (c *WebViewController) Closed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// isLiveOn reports whether c currently owns a native view leased to w that
// has something to show: a view still being created, or one that stopped
// being presentable, is not live, and its slot keeps the opaque placeholder.
func (c *WebViewController) isLiveOn(w *Window) bool {
	if w == nil {
		return false
	}
	c.mu.Lock()
	v := c.view
	ok := !c.closed && !c.suspended && c.owner == w && v != nil
	c.mu.Unlock()
	return ok && viewPresentable(v)
}

// viewPresentable reports whether v may be shown: a view that does not say
// (webview.Presenter) always may.
func viewPresentable(v webview.View) bool {
	if v == nil {
		return false
	}
	if p, ok := v.(webview.Presenter); ok {
		return p.Presentable()
	}
	return true
}

// onUIGoroutine reports whether the caller runs on a live UI loop's
// goroutine, where waiting for the web engine would wait forever.
func onUIGoroutine() bool {
	l := runningLoop()
	return l != nil && !l.closed
}

// runOnOwnerUI executes fn on w's UI thread (inline if already running inside
// w's frame/UI loop, or posted to w if called from another goroutine). If w is
// nil, fn runs directly; if w is already closed, fn is dropped when dropIfClosed
// is true.
func runOnOwnerUI(w *Window, dropIfClosed bool, fn func()) {
	if w == nil {
		if !dropIfClosed {
			fn()
		}
		return
	}
	if w.Closed() {
		return
	}
	if runningLoop() == &w.frameLoop {
		fn()
		return
	}
	w.Post(fn)
}

// dispatchUI executes fn on owner's (or lastOwner's) UI thread so reactive
// signal writes and UI-only keyProxy mutations never run on a worker goroutine
// after detachLease clears c.owner. If called off the UI goroutine and the
// target window (and its App, if any) is already closed or mid-close, fn is
// dropped because detachFrom/detachLease already ran on the UI thread.
func (c *WebViewController) dispatchUI(owner, lastOwner *Window, fn func()) {
	target := owner
	if target == nil {
		target = lastOwner
	}
	if onUIGoroutine() {
		if target == nil || target.Closed() || runningLoop() == &target.frameLoop {
			fn()
			return
		}
		if target.tryPost(fn) {
			return
		}
		fn()
		return
	}
	if target != nil {
		if !target.Closed() && target.tryPost(fn) {
			return
		}
		if target.app != nil && target.app.tryPostApp(fn) {
			return
		}
		return
	}
	fn()
}

// LoadURL navigates to rawURL (or updates the initial URL to load on next mount/resume).
func (c *WebViewController) LoadURL(rawURL string) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.pendingURL = rawURL
	c.hasHTML = false
	c.suspended = false
	v := c.view
	owner := c.owner
	lastOwner := c.lastOwner
	wake := c.clearCrashLocked()
	c.mu.Unlock()
	wakeWindow(wake)

	c.dispatchUI(owner, lastOwner, func() {
		reactive.Set(c.url, rawURL)
		reactive.Set(c.lastError, "")
		if owner != nil {
			owner.markDirty(dirtyOther)
		}
	})
	if v != nil {
		v.LoadURL(rawURL)
	}
}

// LoadHTML loads raw HTML content with baseURL.
func (c *WebViewController) LoadHTML(html, baseURL string) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.pendingHTML = html
	c.pendingBase = baseURL
	c.pendingURL = baseURL
	c.hasHTML = true
	c.suspended = false
	v := c.view
	owner := c.owner
	lastOwner := c.lastOwner
	wake := c.clearCrashLocked()
	c.mu.Unlock()
	wakeWindow(wake)

	c.dispatchUI(owner, lastOwner, func() {
		reactive.Set(c.url, baseURL)
		reactive.Set(c.lastError, "")
		if owner != nil {
			owner.markDirty(dirtyOther)
		}
	})
	if v != nil {
		v.LoadHTML(html, baseURL)
	}
}

// Reload loads the current page again. After a crash that left the
// controller on its placeholder it makes a view again, as LoadURL does.
func (c *WebViewController) Reload() {
	if v := c.liveView(); v != nil {
		v.Reload()
		return
	}
	c.mu.Lock()
	wake := c.clearCrashLocked()
	c.mu.Unlock()
	wakeWindow(wake)
}

func (c *WebViewController) Stop() {
	if v := c.liveView(); v != nil {
		v.Stop()
	}
}

func (c *WebViewController) Back() {
	if v := c.liveView(); v != nil {
		v.Back()
	}
}

func (c *WebViewController) Forward() {
	if v := c.liveView(); v != nil {
		v.Forward()
	}
}

func (c *WebViewController) SetZoom(factor float64) {
	if factor <= 0 {
		return
	}
	c.mu.Lock()
	c.zoom = factor
	v := c.view
	c.mu.Unlock()
	if v != nil {
		v.SetZoom(factor)
	}
}

// EvalJS evaluates script in the page's main frame and returns its
// completion value as JSON text: a string quoted, a number or boolean as its
// literal, an object or array serialized, and undefined, like null, as
// "null". It waits for the web engine, so it must be called from a goroutine
// other than the UI goroutine, where it returns ErrWebViewUIThread at once
// rather than deadlock.
func (c *WebViewController) EvalJS(ctx context.Context, script string) (string, error) {
	if onUIGoroutine() {
		return "", ErrWebViewUIThread
	}
	c.mu.Lock()
	closed := c.closed
	v := c.view
	c.mu.Unlock()
	if closed {
		return "", ErrWebViewClosed
	}
	if v == nil {
		return "", ErrWebViewUnavailable
	}
	return v.EvalJS(ctx, script)
}

// Snapshot captures what the page shows. Like EvalJS it waits for the web
// engine, and returns ErrWebViewUIThread when called on the UI goroutine.
func (c *WebViewController) Snapshot(ctx context.Context) (*image.RGBA, error) {
	if onUIGoroutine() {
		return nil, ErrWebViewUIThread
	}
	c.mu.Lock()
	closed := c.closed
	v := c.view
	c.mu.Unlock()
	if closed {
		return nil, ErrWebViewClosed
	}
	if v == nil {
		return nil, ErrWebViewUnavailable
	}
	return v.Snapshot(ctx)
}

// SetCookies installs cookies into the controller's WebView cookie store
// (including HttpOnly cookies). If no native view is attached yet, cookies are
// buffered and applied before the first navigation on attach. Like EvalJS, it
// waits for the web engine when attached and returns ErrWebViewUIThread if
// called on the UI goroutine.
func (c *WebViewController) SetCookies(ctx context.Context, cookies []WebViewCookie) error {
	if onUIGoroutine() {
		return ErrWebViewUIThread
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrWebViewClosed
	}
	v := c.view
	if v == nil {
		c.pendingCookies = upsertWebViewCookies(c.pendingCookies, cookies)
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	cv, ok := v.(webview.CookieView)
	if !ok {
		return errors.ErrUnsupported
	}
	if err := cv.SetCookies(ctx, cookies); err != nil {
		return err
	}
	c.mu.Lock()
	if !c.closed {
		c.pendingCookies = upsertWebViewCookies(c.pendingCookies, cookies)
	}
	c.mu.Unlock()
	return nil
}

// DeleteAllCookies removes all cookies from the controller's WebView cookie
// store and clears any buffered initial cookies. Like EvalJS, it waits for the
// web engine when attached and returns ErrWebViewUIThread if called on the UI
// goroutine.
func (c *WebViewController) DeleteAllCookies(ctx context.Context) error {
	if onUIGoroutine() {
		return ErrWebViewUIThread
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrWebViewClosed
	}
	c.pendingCookies = nil
	v := c.view
	c.mu.Unlock()
	if v == nil {
		return nil
	}
	cv, ok := v.(webview.CookieView)
	if !ok {
		return errors.ErrUnsupported
	}
	return cv.DeleteAllCookies(ctx)
}

func upsertWebViewCookies(dst, incoming []webview.Cookie) []webview.Cookie {
	for _, ck := range incoming {
		idx := -1
		for i := range dst {
			if dst[i].Name == ck.Name && dst[i].Domain == ck.Domain && dst[i].Path == ck.Path {
				idx = i
				break
			}
		}
		if idx >= 0 {
			dst[idx] = ck
		} else {
			dst = append(dst, ck)
		}
	}
	return dst
}

func (c *WebViewController) OpenDevTools() {
	if v := c.liveView(); v != nil {
		v.OpenDevTools()
	}
}

// TriggerExtensionAction invokes a loaded WebExtension's toolbar action (or
// presents its popup popover anchored at anchorRect in logical window
// coordinates) for this controller's WebView. Must not be called on the UI
// goroutine.
func (c *WebViewController) TriggerExtensionAction(ctx context.Context, extensionID string, anchorRect Rect) error {
	if onUIGoroutine() {
		return ErrWebViewUIThread
	}
	c.mu.Lock()
	closed := c.closed
	v := c.view
	c.mu.Unlock()
	if closed {
		return ErrWebViewClosed
	}
	if v == nil {
		return ErrWebViewUnavailable
	}
	av, ok := v.(webview.ExtensionActionView)
	if !ok {
		return errors.ErrUnsupported
	}
	return av.TriggerExtensionAction(ctx, extensionID, rectToImageRect(anchorRect))
}

// OpenExtensionOptions opens the options page of a loaded WebExtension in a
// dedicated extension-privileged window. Must not be called on the UI goroutine.
func (c *WebViewController) OpenExtensionOptions(ctx context.Context, extensionID string) error {
	if onUIGoroutine() {
		return ErrWebViewUIThread
	}
	c.mu.Lock()
	closed := c.closed
	v := c.view
	c.mu.Unlock()
	if closed {
		return ErrWebViewClosed
	}
	if v == nil {
		return ErrWebViewUnavailable
	}
	av, ok := v.(webview.ExtensionActionView)
	if !ok {
		return errors.ErrUnsupported
	}
	return av.OpenExtensionOptions(ctx, extensionID)
}

// releaseParentLink idempotently releases this popup's reference to its opener
// parent (called on either logical Close or native OnClosed / window.close()).
func (c *WebViewController) releaseParentLink() {
	c.releaseParentOnce.Do(func() {
		c.mu.Lock()
		parent := c.parent
		c.parent = nil
		c.hasOpener = false
		c.mu.Unlock()
		if parent != nil {
			parent.mu.Lock()
			if parent.openChildren > 0 {
				parent.openChildren--
			}
			parent.mu.Unlock()
		}
	})
}

// Suspend releases the native WebView instance to reclaim memory while keeping
// the logical URL and controller alive. It is a no-op (returns false) when the
// controller has an active window.opener or open child popups, or is closed.
// Remounting the controller in a window automatically resumes it from its saved URL.
func (c *WebViewController) Suspend() bool {
	c.mu.Lock()
	if c.closed || c.hasOpener || c.openChildren > 0 {
		c.mu.Unlock()
		return false
	}
	c.suspended = true
	c.inputStale = true
	c.gen++
	v := c.view
	c.view = nil
	owner := c.owner
	lastOwner := c.lastOwner
	c.owner = nil
	c.mu.Unlock()

	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	c.dispatchUI(owner, lastOwner, func() {
		if owner != nil {
			owner.web.forgetAndInvalidate(c)
			owner.markDirty(dirtyOther)
		}
		c.resetStaleInput()
	})
	return true
}

// resetStaleInput forgets the input state of the view Suspend closed, once.
// Suspend posts it to the window that had the view, which may run it only
// after another window has resumed c: attach does it first then, and the late
// one leaves the new view's pointer, keys and focus alone. UI thread only.
func (c *WebViewController) resetStaleInput() {
	c.mu.Lock()
	stale := c.inputStale
	c.inputStale = false
	c.mu.Unlock()
	if !stale {
		return
	}
	c.keyProxy.resetInput()
	reactive.Set(c.focused, false)
	reactive.Set(c.loading, false)
}

// Close permanently tears down the controller and its underlying native WebView.
// Call this only when the logical tab is permanently deleted (never on window
// close or hide).
func (c *WebViewController) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.gen++
	v := c.view
	c.view = nil
	owner := c.owner
	lastOwner := c.lastOwner
	c.owner = nil
	pendingPopups := c.takePendingPopupsLocked()
	c.clearCrashLocked()
	c.mu.Unlock()

	closePendingPopups(pendingPopups)
	c.releaseParentLink()
	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	c.dispatchUI(owner, lastOwner, func() {
		c.keyProxy.resetInput()
		if owner != nil {
			owner.web.forgetAndInvalidate(c)
			owner.markDirty(dirtyOther)
		}
		reactive.Set(c.focused, false)
		reactive.Set(c.loading, false)
		reactive.Set(c.available, false)
	})
}

func (c *WebViewController) liveView() webview.View {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	return c.view
}

// ownsView reports whether c still holds the exact lease generation gen for v
// on an active window. Used to guard window-level notifications (such as
// WindowMoved) against views that have already reparented, detached, or closed.
func (c *WebViewController) ownsView(gen uint64, v webview.View) bool {
	if c == nil || v == nil {
		return false
	}
	c.mu.Lock()
	ok := !c.closed && !c.suspended && c.gen == gen && c.view == v && c.owner != nil
	c.mu.Unlock()
	return ok
}

func (c *WebViewController) takePendingPopupsLocked() []*WebViewController {
	if len(c.pendingPopups) == 0 {
		return nil
	}
	out := c.pendingPopups
	c.pendingPopups = nil
	return out
}

func (c *WebViewController) removePendingPopupLocked(child *WebViewController) {
	if i := slices.Index(c.pendingPopups, child); i >= 0 {
		c.pendingPopups = slices.Delete(c.pendingPopups, i, i+1)
	}
}

func closePendingPopups(popups []*WebViewController) {
	for _, p := range popups {
		p.Close()
	}
}

// applyNativeShow applies bounds, clip, scale, and visibility on the main thread
// ONLY if c still owns v under the exact lease generation gen. Safe to run inside
// a synchronized presentation hook without touching UI-thread reactive state.
//
// reveal is false for a view the frame did not show: one not presentable
// yet, whose slot holds the opaque placeholder. It is still given its bounds,
// which a view being created needs to be created at, but it is kept hidden.
// region is the part of clip nothing covers, for a webview.VisibleRegionView.
func (c *WebViewController) applyNativeShow(gen uint64, v webview.View, bounds, clip image.Rectangle, scale float64, reveal bool, region []image.Rectangle) {
	if v == nil {
		return
	}
	c.mu.Lock()
	valid := !c.closed && c.gen == gen && c.view == v && c.owner != nil
	c.mu.Unlock()
	if !valid {
		return
	}
	v.SetBounds(bounds, clip, scale)
	if !reveal {
		v.SetVisible(false)
		return
	}
	if rv, ok := v.(webview.VisibleRegionView); ok {
		rv.SetVisibleRegion(region)
	}
	v.SetVisible(true)
}

// applyNativeHide hides v on the main thread ONLY if c no longer has an active
// owner for v (so a late unmount hook from Window A can NEVER hide a view that
// Window B already reparented and showed).
func (c *WebViewController) applyNativeHide(v webview.View) {
	if v == nil {
		return
	}
	c.mu.Lock()
	shouldHide := c.view == v && (c.owner == nil || c.closed)
	c.mu.Unlock()
	if !shouldHide {
		return
	}
	v.SetVisible(false)
}

func (c *WebViewController) callbacksFor(w *Window) webview.Callbacks {
	run := func(gen uint64, fn func()) {
		if w == nil || w.Closed() {
			// Drop callbacks for closed windows instead of running UI-only state
			// mutations inline on an arbitrary thread.
			return
		}
		c.mu.Lock()
		valid := !c.closed && c.gen == gen && c.owner == w
		c.mu.Unlock()
		if !valid {
			return
		}
		w.Post(func() {
			c.mu.Lock()
			still := !c.closed && c.gen == gen && c.owner == w
			c.mu.Unlock()
			if still {
				fn()
			}
		})
	}

	return webview.Callbacks{
		OnURL: func(gen uint64, rawURL string) {
			run(gen, func() {
				c.mu.Lock()
				c.pendingURL = rawURL
				c.mu.Unlock()
				reactive.Set(c.url, rawURL)
			})
		},
		OnTitle: func(gen uint64, title string) {
			run(gen, func() { reactive.Set(c.title, title) })
		},
		OnLoading: func(gen uint64, loading bool) {
			run(gen, func() { reactive.Set(c.loading, loading) })
		},
		OnProgress: func(gen uint64, progress float64) {
			run(gen, func() { reactive.Set(c.progress, progress) })
		},
		OnNavState: func(gen uint64, canBack, canFwd bool) {
			run(gen, func() {
				reactive.Set(c.canGoBack, canBack)
				reactive.Set(c.canGoFwd, canFwd)
			})
		},
		OnError: func(gen uint64, msg string) {
			run(gen, func() { reactive.Set(c.lastError, msg) })
		},
		OnFocus: func(gen uint64) {
			run(gen, func() {
				reactive.Set(c.focused, true)
				w.onWebViewFocused(c)
			})
		},
		OnBlur: func(gen uint64) {
			run(gen, func() {
				reactive.Set(c.focused, false)
			})
		},
		OnPopup: func(gen uint64, childView webview.View, rawURL string) {
			if childView == nil {
				return
			}
			// Reject immediately if no handler, closed window, or stale generation;
			// always close rejected childView so no native popup leaks.
			if c.cfg.OnPopup == nil || w == nil || w.Closed() {
				childView.Close()
				return
			}
			child := NewWebViewController(c.cfg)
			child.hasOpener = true
			child.parent = c
			child.view = childView
			child.pendingURL = rawURL

			c.mu.Lock()
			valid := !c.closed && c.gen == gen && c.owner == w
			if valid {
				// Reserve openChildren synchronously so Suspend() cannot race adoption,
				// and track child so detach/close/crash never leaks it if w.posted is dropped.
				c.openChildren++
				c.pendingPopups = append(c.pendingPopups, child)
			}
			c.mu.Unlock()
			if !valid {
				childView.Close()
				return
			}

			// The child has no callbacks of its own until the application mounts
			// it, which comes a UI turn from now at the soonest and may never
			// come. Hear of the page closing it (an OAuth popup that redirects
			// and closes at once) from this moment, so that it cannot go on
			// counting among its opener's open children.
			if b, ok := childView.(webview.PopupCloseBinder); ok {
				b.BindPopupClose(child.popupClosedByPage)
			}

			// Post adoption to the owning window's UI thread; if the window closed
			// before the post is accepted, roll back openChildren and close childView.
			if !w.tryPost(func() {
				c.mu.Lock()
				c.removePendingPopupLocked(child)
				still := !c.closed && c.gen == gen && c.owner == w
				c.mu.Unlock()
				child.mu.Lock()
				gone := child.pageClosed || child.closed
				child.mu.Unlock()
				if !still || gone {
					// A popup already closed is not one to hand the application.
					child.Close()
					return
				}
				reactive.Set(child.url, rawURL)
				c.cfg.OnPopup(child, rawURL)
			}) {
				c.mu.Lock()
				c.removePendingPopupLocked(child)
				c.mu.Unlock()
				child.Close()
			}
		},
		OnClosed: func(gen uint64) {
			// Native page closed itself (e.g. JS window.close()): release parent
			// openChildren link immediately and idempotently even if owner closed.
			c.mu.Lock()
			validGen := !c.closed && c.gen == gen
			c.mu.Unlock()
			if validGen {
				c.releaseParentLink()
			}
			run(gen, func() {
				reactive.Set(c.focused, false)
				reactive.Set(c.loading, false)
			})
		},
		ShouldInterceptKey: func(ev webview.KeyEvent) bool {
			// On the platform main thread, inside the native key handler:
			// nothing here may block. The snapshot is an atomic load.
			if w == nil {
				return false
			}
			return w.ShortcutSnapshot().ShouldIntercept(ev.Key, ev.Mods)
		},
		OnKey: func(gen uint64, ev webview.KeyEvent) {
			run(gen, func() {
				w.onWebViewKey(ev)
			})
		},
		OnInvalidate: func(gen uint64) {
			// From any goroutine, the engine's render thread among them, and
			// as often as once a frame: mark and wake, nothing more. A call
			// the window has not painted for yet is dropped before any lock.
			if w == nil || w.web.invalidated.Load() {
				return
			}
			c.mu.Lock()
			valid := !c.closed && c.gen == gen && c.owner == w
			c.mu.Unlock()
			if valid {
				w.web.invalidate(w)
			}
		},
		OnCrashed: func(gen uint64, fatal bool, msg string) {
			if msg == "" {
				msg = "webview: web content process crashed"
			}
			run(gen, func() {
				if fatal {
					c.crashed(w, msg)
					return
				}
				reactive.Set(c.lastError, msg)
			})
		},
	}
}

// popupClosedByPage is what a popup's view calls, from any goroutine, when
// the page closes it before or after the application took the controller.
func (c *WebViewController) popupClosedByPage() {
	c.mu.Lock()
	c.pageClosed = true
	c.mu.Unlock()
	c.releaseParentLink()
}

// crashed takes c's view away after its web content process died, on the UI
// thread of w, which owns it: the view is closed, the slot goes back to the
// opaque placeholder with the next frame, and attach makes another view once
// the backoff has passed, or none at all when the view keeps crashing, until
// LoadURL, LoadHTML or Reload asks for one.
func (c *WebViewController) crashed(w *Window, msg string) {
	now := c.clock()
	c.mu.Lock()
	if c.closed || c.owner != w {
		c.mu.Unlock()
		return
	}
	since := now.Add(-webViewCrashWindow)
	c.crashes = append(slices.DeleteFunc(c.crashes, func(t time.Time) bool { return !t.After(since) }), now)
	if c.crashTimer != nil {
		c.crashTimer.Stop()
		c.crashTimer = nil
	}
	c.crashWindow = w
	if n := len(c.crashes); n > webViewCrashMax {
		c.crashHold = true
	} else {
		delay := webViewCrashBackoff << (n - 1)
		c.retryAt = now.Add(delay)
		// Nothing else would paint the window when the backoff ends. Read
		// crashWindow when the timer fires so a controller moved to another
		// window during backoff wakes the window now showing its placeholder.
		c.crashTimer = time.AfterFunc(delay, func() {
			c.mu.Lock()
			cw := c.crashWindow
			c.mu.Unlock()
			wakeWindow(cw)
		})
	}
	c.gen++ // what the dead view still reports is stale
	v := c.view
	c.view = nil
	c.owner = nil
	pendingPopups := c.takePendingPopupsLocked()
	c.mu.Unlock()

	closePendingPopups(pendingPopups)
	c.keyProxy.resetInput()
	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	w.web.forgetAndInvalidate(c)
	w.markDirty(dirtyOther)
	reactive.Set(c.focused, false)
	reactive.Set(c.loading, false)
	reactive.Set(c.available, false)
	reactive.Set(c.lastError, msg)
}

// crashGateLocked reports whether attach must make no view now: after too
// many crashes, or before the backoff of the last one has passed.
func (c *WebViewController) crashGateLocked() bool {
	return c.crashHold || (!c.retryAt.IsZero() && c.clock().Before(c.retryAt))
}

// clearCrashLocked forgets the crashes, as asking for a load does and as
// closing does, and returns the window to wake if a view was being withheld.
func (c *WebViewController) clearCrashLocked() *Window {
	withheld := c.crashHold || !c.retryAt.IsZero()
	w := c.crashWindow
	c.crashes, c.retryAt, c.crashHold, c.crashWindow = nil, time.Time{}, false, nil
	if c.crashTimer != nil {
		c.crashTimer.Stop()
		c.crashTimer = nil
	}
	if !withheld {
		return nil
	}
	return w
}

// wakeWindow asks w, if any and still open, for a whole frame. It is safe
// from any goroutine.
func wakeWindow(w *Window) {
	if w != nil && !w.Closed() {
		w.markDirty(dirtyOther)
	}
}

// attach leases c to w on w's UI thread (creating or reparenting the native view
// as needed, and automatically resuming a Suspended controller from pendingURL).
// Returns (renderMode, view, gen, newlyAttached, ok).
func (c *WebViewController) attach(w *Window, drv webview.Driver, target webview.HostTarget) (webview.RenderMode, webview.View, uint64, bool, bool) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return webview.RenderNone, nil, 0, false, false
	}
	if drv == nil || !drv.Available() {
		c.mu.Unlock()
		reactive.Set(c.available, false)
		reportWebViewUnavailable(c, drv)
		return webview.RenderNone, nil, 0, false, false
	}
	// A view that crashed is not made again before its backoff has passed.
	if c.view == nil && c.crashGateLocked() {
		// Remember the window now showing the placeholder so backoff expiry or
		// LoadURL/LoadHTML/Reload wakes it even after a window switch or reopen.
		c.crashWindow = w
		if w != nil {
			c.lastOwner = w
		}
		c.mu.Unlock()
		return webview.RenderNone, nil, 0, false, false
	}
	// Already leased to this window with a live native view.
	if c.owner == w && c.view != nil && !c.suspended {
		v, mode, gen := c.view, c.mode, c.gen
		c.mu.Unlock()
		return mode, v, gen, false, true
	}

	oldOwner := c.owner
	existingView := c.view
	c.gen++
	gen := c.gen
	c.owner = w
	if w != nil {
		c.lastOwner = w
	}
	c.suspended = false
	pendingPopups := c.takePendingPopupsLocked()
	cfg := c.cfg.toDriver()
	cfg.InitialCookies = slices.Clone(c.pendingCookies)
	pendingURL := c.pendingURL
	if pendingURL != "" {
		cfg.InitialURL = pendingURL
	}
	hasHTML, html, base := c.hasHTML, c.pendingHTML, c.pendingBase
	zoom := c.zoom
	c.mu.Unlock()

	closePendingPopups(pendingPopups)
	c.resetStaleInput()

	// Marshal old-window cleanup onto oldOwner's UI thread (never mutate another
	// window's mounted map directly!). Release any held keys and leave pointer
	// cleanly before moving the view to w so input state never sticks across
	// windows when w attaches before oldOwner runs detachLease.
	if oldOwner != nil && oldOwner != w {
		c.keyProxy.releaseKeys()
		c.keyProxy.leavePointer()
		// Nor does the focus follow the view: w gives it when it focuses the slot.
		if existingView != nil {
			existingView.Blur()
		}
		reactive.Set(c.focused, false)
		old := oldOwner
		runOnOwnerUI(old, true, func() {
			old.web.forgetAndInvalidate(c)
			old.markDirty(dirtyOther)
		})
	}

	target.Generation = gen
	cb := c.callbacksFor(w)
	mode := drv.RenderMode()

	if existingView != nil {
		if err := existingView.Reparent(target, cb); err == nil {
			c.mu.Lock()
			if c.closed || c.gen != gen {
				c.mu.Unlock()
				return webview.RenderNone, nil, 0, false, false
			}
			c.mode = mode
			c.mu.Unlock()
			if hasHTML {
				reactive.Set(c.url, base)
			} else if pendingURL != "" {
				reactive.Set(c.url, pendingURL)
			}
			reactive.Set(c.available, true)
			return mode, existingView, gen, true, true
		}
		// Reparent failed: close old instance and recreate cleanly on the new target.
		existingView.Close()
	}

	v, err := drv.Create(cfg, target, cb)
	if err != nil {
		c.mu.Lock()
		if c.gen == gen {
			c.owner = nil
			c.view = nil
		}
		c.mu.Unlock()
		reactive.Set(c.available, false)
		reactive.Set(c.lastError, err.Error())
		return webview.RenderNone, nil, 0, false, false
	}

	c.mu.Lock()
	if c.closed || c.gen != gen {
		c.mu.Unlock()
		v.Close()
		return webview.RenderNone, nil, 0, false, false
	}
	c.view = v
	c.mode = mode
	// The backoff is spent; the crashes still count toward the next one.
	c.retryAt = time.Time{}
	c.mu.Unlock()

	if zoom != 1.0 && zoom > 0 {
		v.SetZoom(zoom)
	}
	if hasHTML {
		v.LoadHTML(html, base)
		reactive.Set(c.url, base)
	} else if pendingURL != "" {
		reactive.Set(c.url, pendingURL)
	}
	reactive.Set(c.available, true)
	return mode, v, gen, true, true
}

// reportWebViewUnavailable puts why drv has no web engine, when it says, in
// c's LastError, and reports it once as a diagnostic: a WebView that stays
// blank otherwise gives no hint, such as of a WebView2Loader.dll missing
// beside a Windows program.
func reportWebViewUnavailable(c *WebViewController, drv webview.Driver) {
	r, ok := drv.(webview.UnavailableReasoner)
	if !ok {
		return
	}
	err := r.UnavailableReason()
	if err == nil {
		return
	}
	msg := err.Error()
	if reactive.Peek(c.lastError) == msg {
		return
	}
	reactive.Set(c.lastError, msg)
	ReportDiagnostic(Diagnostic{Kind: "webview-unavailable", Message: msg})
}

// detachLease releases w's lease on c strictly on w's UI thread (bumping gen
// and clearing reactive focus) and returns the detached native view to be hidden
// on the main thread WITHOUT calling Close().
func (c *WebViewController) detachLease(w *Window) webview.View {
	c.mu.Lock()
	if c.owner != w {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	// Release any held keys and leave pointer cleanly before dropping the lease
	// so the view does not carry stuck keys or hover/buttons to another window.
	c.keyProxy.releaseKeys()
	c.keyProxy.leavePointer()

	c.mu.Lock()
	if c.owner != w {
		c.mu.Unlock()
		return nil
	}
	c.owner = nil
	c.gen++ // invalidate any late callbacks from the old window
	v := c.view
	pendingPopups := c.takePendingPopupsLocked()
	c.mu.Unlock()

	closePendingPopups(pendingPopups)
	reactive.Set(c.focused, false)
	return v
}

// detachFrom releases w's lease on c and immediately hides its native view
// WITHOUT closing c (used on synchronous window close/hide).
func (c *WebViewController) detachFrom(w *Window) {
	if v := c.detachLease(w); v != nil {
		v.Blur()
		c.applyNativeHide(v)
	}
}

// webViewKeyHandler bridges ggui's focus, keyboard and pointer routing to a
// WebViewController. It is the handler of the slot's hit region: always its
// key handler, so that Tab and a click focus the WebView, and its pointer
// handler when the native view takes its pointer input from ggui
// (webview.PointerInputView). Everything but inFlight belongs to the UI thread.
type webViewKeyHandler struct {
	ctrl     *WebViewController
	inFlight atomic.Bool

	origin  Point                    // the slot's corner, in the coordinates pointer events arrive in
	ptrView webview.PointerInputView // the native view current pointer state belongs to
	keyTgt  webview.KeyInputView     // the native view current held keys belong to
	buttons uint8                    // the buttons held, as webview.PointerButton masks
	at      Point                    // the last position forwarded, in the view
	hasAt   bool
	hover   bool // ggui has the pointer over the slot
	inside  bool // the page was told the pointer is over it
	click   webViewClick
	held    []KeyboardKey // the keys forwarded down and not yet up
}

// outlived reports whether the window whose input is being delivered has lost
// the view to another one, and still has the region of its last frame.
func (h *webViewKeyHandler) outlived() bool {
	l := runningLoop()
	if l == nil {
		return false
	}
	w, ok := l.host.(*Window)
	if !ok || w == nil {
		return false
	}
	h.ctrl.mu.Lock()
	owner := h.ctrl.owner
	h.ctrl.mu.Unlock()
	return owner != nil && owner != w
}

func (h *webViewKeyHandler) resetPointer() {
	h.ptrView = nil
	h.buttons = 0
	h.at = Point{}
	h.hasAt = false
	h.hover = false
	h.inside = false
	h.click = webViewClick{}
}

func (h *webViewKeyHandler) resetInput() {
	h.resetPointer()
	h.keyTgt = nil
	h.held = h.held[:0]
}

// leavePointer releases any buttons still held and reports PointerLeave to
// h.ptrView before detaching from a window so a reparented view starts clean.
func (h *webViewKeyHandler) leavePointer() {
	pv := h.ptrView
	if pv != nil && h.inside {
		ts := h.timeMS()
		for _, btn := range [...]webview.PointerButton{
			webview.PointerButtonLeft,
			webview.PointerButtonMiddle,
			webview.PointerButtonRight,
		} {
			if h.buttons&btn.Mask() != 0 {
				h.buttons &^= btn.Mask()
				pv.SendPointer(webview.PointerInput{
					Kind:       webview.PointerUp,
					X:          h.at.X,
					Y:          h.at.Y,
					Button:     btn,
					Buttons:    h.buttons,
					ClickCount: 1,
					TimeMS:     ts,
				})
			}
		}
		pv.SendPointer(webview.PointerInput{
			Kind:   webview.PointerLeave,
			X:      h.at.X,
			Y:      h.at.Y,
			TimeMS: ts,
		})
	}
	h.resetPointer()
}

// webViewClick counts the presses of a multiple click: the same button, soon
// after the last and close to it.
type webViewClick struct {
	button webview.PointerButton
	at     time.Time
	pos    Point
	count  int
}

// What makes a press the next of a multiple click, as the platforms' own
// defaults have it.
const (
	webViewClickInterval = 500 * time.Millisecond
	webViewClickSlop     = 4.0
)

// webInputEpoch is what the timestamps of forwarded input count from.
var webInputEpoch = time.Now()

func (h *webViewKeyHandler) timeMS() uint32 {
	return uint32(h.ctrl.clock().Sub(webInputEpoch).Milliseconds())
}

func (h *webViewKeyHandler) HandleKey(ev KeyEvent) {
	if !h.inFlight.CompareAndSwap(false, true) {
		return
	}
	defer h.inFlight.Store(false)
	switch ev.Kind {
	case KeyFocus:
		if v := h.ctrl.liveView(); v != nil && !reactive.Peek(h.ctrl.focused) {
			v.Focus()
		}
	case KeyBlur:
		if h.outlived() {
			return // the view, and its focus, are another window's
		}
		h.releaseKeys()
		if v := h.ctrl.liveView(); v != nil {
			v.Blur()
		}
	case KeyPress:
		kv := h.keyView()
		if kv == nil || h.hostTakes(ev) {
			return
		}
		if h.keyTgt != kv {
			h.held = h.held[:0]
			h.keyTgt = kv
		}
		repeat := slices.Contains(h.held, ev.Key)
		if !repeat {
			h.held = append(h.held, ev.Key)
		}
		kv.SendKey(webview.KeyInput{Key: ev.Key, Mods: ev.Mods, Pressed: true, Repeat: repeat, TimeMS: h.timeMS()})
	case KeyText:
		if kv := h.keyView(); kv != nil && ev.Text != "" {
			kv.SendText(ev.Text)
		}
	}
}

// HandleKeyRelease forwards the release of a key whose press was forwarded.
func (h *webViewKeyHandler) HandleKeyRelease(ev KeyEvent) {
	i := slices.Index(h.held, ev.Key)
	if i < 0 {
		return
	}
	h.held = slices.Delete(h.held, i, i+1)
	if kv := h.keyView(); kv != nil && kv == h.keyTgt {
		kv.SendKey(webview.KeyInput{Key: ev.Key, Mods: ev.Mods, TimeMS: h.timeMS()})
	}
}

// ConsumesKey reports that a key forwarded to the page is the page's: a
// bare-key shortcut does not also run, and Escape closes what the page has
// open rather than the dialog around it. The keys ggui takes ahead of web
// content are not forwarded and not consumed.
func (h *webViewKeyHandler) ConsumesKey(ev KeyEvent) bool {
	return ev.Kind == KeyPress && h.keyView() != nil && !h.hostTakes(ev)
}

// releaseKeys lets go, in the page, of every key it still holds down, as
// focus leaves it: the releases will go elsewhere.
func (h *webViewKeyHandler) releaseKeys() {
	if len(h.held) == 0 {
		return
	}
	kv := h.keyView()
	for _, k := range h.held {
		if kv != nil && kv == h.keyTgt {
			kv.SendKey(webview.KeyInput{Key: k, TimeMS: h.timeMS()})
		}
	}
	h.held = h.held[:0]
}

// hostTakes reports whether ev is a key ggui runs ahead of web content: the
// same rule a native view asks of ShortcutSnapshot through ShouldInterceptKey.
func (h *webViewKeyHandler) hostTakes(ev KeyEvent) bool {
	h.ctrl.mu.Lock()
	w := h.ctrl.owner
	h.ctrl.mu.Unlock()
	return w != nil && w.ShortcutSnapshot().ShouldIntercept(ev.Key, ev.Mods)
}

// keyView is the view keys are forwarded to: a live one drawn as a texture,
// which has no native surface to hold the OS focus and read the keyboard.
func (h *webViewKeyHandler) keyView() webview.KeyInputView {
	c := h.ctrl
	c.mu.Lock()
	v, mode, ok := c.view, c.mode, !c.closed && !c.suspended && c.owner != nil
	c.mu.Unlock()
	if !ok || mode != webview.RenderTexture {
		return nil
	}
	kv, _ := v.(webview.KeyInputView)
	return kv
}

// pointerView is the view pointer input is forwarded to, if c's takes it
// from ggui and is showing in w.
func (c *WebViewController) pointerView(w *Window) webview.PointerInputView {
	c.mu.Lock()
	v, ok := c.view, !c.closed && !c.suspended && c.owner != nil && (w == nil || c.owner == w)
	c.mu.Unlock()
	if !ok {
		return nil
	}
	pv, _ := v.(webview.PointerInputView)
	if pv == nil || !viewPresentable(v) {
		return nil
	}
	return pv
}

func webPointerButton(b MouseButton) webview.PointerButton {
	switch b {
	case MouseButtonLeft:
		return webview.PointerButtonLeft
	case MouseButtonMiddle:
		return webview.PointerButtonMiddle
	case MouseButtonRight:
		return webview.PointerButtonRight
	}
	return webview.PointerButtonNone
}

// HandlePointer forwards what ggui's hit-testing routes to the slot, in the
// view's own coordinates. Only what reaches the region is forwarded, so
// whatever is painted over the slot occludes the page with nothing more to
// do, and a press the slot took is followed to its release wherever the
// pointer goes.
func (h *webViewKeyHandler) HandlePointer(ev PointerEvent) bool {
	pv := h.ctrl.pointerView(nil)
	if pv == nil || h.outlived() {
		return false
	}
	if h.ptrView != pv {
		h.resetPointer()
		h.ptrView = pv
	}
	pos := Pt(ev.Pos.X-h.origin.X, ev.Pos.Y-h.origin.Y)
	in := webview.PointerInput{X: pos.X, Y: pos.Y, Mods: ev.Mods, TimeMS: h.timeMS()}
	// enter tells the page the pointer came over it, once, before anything
	// else it hears there: ggui reports a region's first move ahead of its
	// enter, and a press may come with neither.
	enter := func() bool {
		if h.inside {
			return false
		}
		h.inside = true
		h.at, h.hasAt = pos, true
		e := in
		e.Kind, e.Buttons = webview.PointerEnter, h.buttons
		pv.SendPointer(e)
		return true
	}
	// leave tells the page the pointer left, from the last place it heard of.
	leave := func() {
		if !h.inside {
			return
		}
		h.inside = false
		l := webview.PointerInput{Kind: webview.PointerLeave, X: h.at.X, Y: h.at.Y, Mods: ev.Mods, TimeMS: in.TimeMS}
		h.hasAt = false
		pv.SendPointer(l)
	}
	switch ev.Kind {
	case PointerEnter:
		h.hover = true
		enter()
		return true
	case PointerMove:
		h.hover = true
		// It comes every frame the pointer is over the slot, moved or not.
		if enter() || (h.hasAt && h.at == pos) {
			return true
		}
		in.Kind = webview.PointerMove
		h.at, h.hasAt = pos, true
	case PointerDrag:
		// And this every frame a button pressed in the slot stays down,
		// wherever the pointer is by then.
		if h.hasAt && h.at == pos {
			return true
		}
		in.Kind = webview.PointerMove
		h.at, h.hasAt = pos, true
	case PointerDown:
		enter()
		in.Kind, in.Button = webview.PointerDown, webPointerButton(ev.Button)
		h.buttons |= in.Button.Mask()
		in.ClickCount = h.click.press(in.Button, pos, h.ctrl.clock())
		h.at, h.hasAt = pos, true
	case PointerUp:
		in.Kind, in.Button = webview.PointerUp, webPointerButton(ev.Button)
		mask := in.Button.Mask()
		if mask == 0 || h.buttons&mask == 0 {
			return true
		}
		h.buttons &^= mask
		h.at, h.hasAt = pos, true
		if in.Button == h.click.button {
			in.ClickCount = h.click.count
		} else {
			in.ClickCount = 1
		}
		in.Buttons = h.buttons
		pv.SendPointer(in)
		if h.buttons == 0 && !h.hover {
			// Released outside the slot: the leave that was held back.
			leave()
		}
		return true
	case PointerExit:
		h.hover = false
		// While a button pressed in the slot is down the page keeps the
		// pointer, as it would under the OS's capture: it hears the moves
		// outside, and of the pointer leaving once the button is up.
		if h.buttons == 0 {
			leave()
		}
		return true
	case PointerScroll:
		by := ev.ScrollBy()
		pv.SendWheel(webview.WheelInput{
			X: pos.X, Y: pos.Y, DeltaX: by.X, DeltaY: by.Y,
			Precise: ev.ScrollPixels, Mods: ev.Mods, Buttons: h.buttons, TimeMS: in.TimeMS,
		})
		return true
	default:
		// A tap is the press and the release the page has already heard.
		return true
	}
	in.Buttons = h.buttons
	pv.SendPointer(in)
	return true
}

// press counts a press of button at pos and at now, and returns which of a
// multiple click it is.
func (k *webViewClick) press(button webview.PointerButton, pos Point, now time.Time) int {
	dx, dy := pos.X-k.pos.X, pos.Y-k.pos.Y
	if k.count > 0 && button == k.button && now.Sub(k.at) <= webViewClickInterval &&
		dx*dx+dy*dy <= webViewClickSlop*webViewClickSlop {
		k.count++
	} else {
		k.count = 1
	}
	k.button, k.at, k.pos = button, now, pos
	return k.count
}

// WebView returns a Widget that hosts ctrl in the window's layout.
// In RenderUnderlay mode (macOS/Windows) it punches a transparent hole in the
// ggfx surface and aligns the OS WebView underneath; in RenderTexture mode
// (Linux DMA-BUF/SHM) it draws the WebView texture directly onto the Canvas.
func WebView(ctrl *WebViewController) Widget {
	webViewMarked = webViewMarker
	return &webViewWidget{ctrl: ctrl}
}

// webViewMarker is in a program's data only when the program calls WebView:
// nothing in ggui calls it, so the linker drops it, and the marker with it,
// from a program that shows no WebView. ggui build and ggui dev look for it in
// a Windows program to ship WebView2Loader.dll beside it. It must match
// cmd/ggui/internal/webview2.Marker.
const webViewMarker = "ggui:webview2-loader:v1"

// webViewMarked holds webViewMarker so that the store, and the string, stay.
//
//lint:ignore U1000 written only, to keep webViewMarker in the program's data
var webViewMarked string

type webViewWidget struct {
	ctrl *WebViewController
}

func (*webViewWidget) GGUIWidget(widgetseal.Token) {}

func (w *webViewWidget) Layout(c Constraints, _ Env) Size {
	width := c.MaxW
	if width <= 0 || width > 1e9 {
		width = c.MinW
	}
	height := c.MaxH
	if height <= 0 || height > 1e9 {
		height = c.MinH
	}
	return c.Constrain(Sz(width, height))
}

func (w *webViewWidget) Paint(c *Canvas, r Rect) {
	if c == nil || w.ctrl == nil || r.Empty() {
		return
	}
	clipRect := c.visibleWindowRect(r)
	if clipRect.Empty() {
		return
	}
	fullRect := r
	if c.space != nil {
		fullRect = c.space.window(r, false)
	}

	f := c.fs()
	mode := f.webRenderMode
	view := w.ctrl.liveView()
	hitStart := len(f.hits)
	// Register a focusable hit region so Tab traversal and ggui focus tracking
	// see the WebView slot and deliver KeyFocus/KeyBlur to webViewKeyHandler.
	c.HitKey(r, w.ctrl.keyProxy)
	// A view that takes its pointer input from ggui gets what ggui's own
	// hit-testing routes to the slot: the same region takes the pointer, and
	// asks for the cursor the page wants, the OS having no surface to ask.
	if mode != webview.RenderNone && w.ctrl.pointerView(f.webWindow) != nil {
		w.ctrl.keyProxy.origin = r.Origin
		c.HitPointer(r, w.ctrl.keyProxy)
		if cv, ok := view.(webview.CursorView); ok {
			c.HitCursor(r, cv.Cursor())
		}
	}
	hitEnd := len(f.hits)

	// Paint the texture, transparent hole, or opaque placeholder BEFORE appending
	// the paintedWebSlot so the widget's own placeholder/texture draw never records
	// itself as an occluder via noteCover.
	punched := false
	switch {
	case mode == webview.RenderTexture:
		var tex *ggfx.Image
		if viewPresentable(view) {
			tex = view.Texture()
		}
		if tex != nil {
			c.DrawImage(tex, r, ImageOptions{Fit: FitFill})
		} else {
			c.FillRect(r, color.NRGBA{R: 24, G: 26, B: 30, A: 255})
		}
	case mode == webview.RenderUnderlay && w.ctrl.isLiveOn(f.webWindow):
		c.punchHole(r, clipRect)
		punched = true
	default:
		// Fallback opaque placeholder: unavailable, PlatformRemote, pre-attach,
		// a failed Create, or a view that is not presentable (still being
		// created, or crashed). No alpha-0 hole is ever punched over one.
		c.FillRect(r, color.NRGBA{R: 24, G: 26, B: 30, A: 255})
	}

	// Record the slot (both unclipped viewport bounds and clipped visible rect)
	// AFTER painting this widget so only subsequent overlapping draws occlude it.
	f.webSlots = append(f.webSlots, paintedWebSlot{
		ctrl:        w.ctrl,
		bounds:      fullRect,
		clip:        clipRect,
		hitStart:    hitStart,
		hitEnd:      hitEnd,
		holePunched: punched,
	})
}

// punchHole clears physical pixels to premultiplied alpha 0 so an OS underlay
// view behind the ggfx surface shows through. When painting inside an offscreen
// Canvas.Layer (c.Image != c.root().Image), it clears BOTH the offscreen layer
// (local coords) and the root window image (window coords) so compositing the
// layer source-over preserves the transparent hole.
func (c *Canvas) punchHole(localRect, clipWinRect Rect) {
	if c == nil || c.Image == nil || clipWinRect.Empty() {
		return
	}
	scale := c.Scale()
	root := c.root()
	if root != nil && root.Image != nil {
		px := snapDeviceRect(clipWinRect, scale).Intersect(root.Image.Bounds())
		if !px.Empty() {
			if sub, ok := root.Image.SubImage(px).(*ggfx.Image); ok {
				sub.Clear()
			}
		}
	}
	if root == nil || c.Image != root.Image {
		clippedLocal := localRect
		if c.clipped {
			clippedLocal = clippedLocal.Intersect(c.clip)
		}
		px := snapDeviceRect(clippedLocal, scale).Intersect(c.Image.Bounds())
		if !px.Empty() {
			if sub, ok := c.Image.SubImage(px).(*ggfx.Image); ok {
				sub.Clear()
			}
		}
	}
}

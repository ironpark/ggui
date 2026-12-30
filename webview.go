package ggui

import (
	"context"
	"errors"
	"image"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui/internal/platform/webview"
	"github.com/ironpark/ggui/internal/reactive"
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
//
// The controller is a native view (see nativeView): the core holds it in a
// window under a lease, and the controller makes, moves and ends the engine's
// view within that lease.
type WebViewController struct {
	cfg  WebViewConfig
	host *nativeHost

	url       *StateValue[string]
	title     *StateValue[string]
	loading   *StateValue[bool]
	progress  *StateValue[float64]
	canGoBack *StateValue[bool]
	canGoFwd  *StateValue[bool]
	lastError *StateValue[string]
	available *StateValue[bool]

	// mu is taken before host.mu, never after: what the controller checks
	// of its lease under mu holds for as long as mu does.
	mu                sync.Mutex
	view              webview.View
	pendingURL        string
	pendingHTML       string
	pendingBase       string
	pendingCookies    []webview.Cookie
	hasHTML           bool
	zoom              float64
	suspended         bool
	loadingStale      bool // Suspend's reset of loading has yet to run
	closed            bool
	hasOpener         bool
	parent            *WebViewController
	releaseParentOnce sync.Once
	openChildren      int
	pendingPopups     []*WebViewController

	// pageClosed is set when the page closed a popup's view before the
	// application's OnPopup took the controller: nothing is left to adopt.
	pageClosed bool

	// What a fatal crash of the web content process leaves behind; see crashed.
	crashes     []time.Time // the fatal crashes of the last webViewCrashWindow
	retryAt     time.Time   // attach makes no view before this
	crashHold   bool        // too many crashes: attach makes none until asked to load
	crashWindow *Window     // the window to wake when a view may be made again
	crashTimer  *time.Timer // wakes it when retryAt comes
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

// errWebViewDeclined is what nativeAttach returns when it makes no view now,
// having said why in LastError where there is something to say.
var errWebViewDeclined = errors.New("ggui: webview: no view now")

// clock is the time crash recovery and click counting go by.
func (c *WebViewController) clock() time.Time { return c.host.clock() }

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
		pendingURL:     cfg.InitialURL,
		pendingCookies: slices.Clone(cfg.InitialCookies),
		zoom:           1.0,
	}
	c.host = newNativeHost(c)
	return c
}

func (c *WebViewController) URL() Readable[string]       { return c.url }
func (c *WebViewController) Title() Readable[string]     { return c.title }
func (c *WebViewController) Loading() Readable[bool]     { return c.loading }
func (c *WebViewController) Progress() Readable[float64] { return c.progress }
func (c *WebViewController) CanGoBack() Readable[bool]   { return c.canGoBack }
func (c *WebViewController) CanGoFwd() Readable[bool]    { return c.canGoFwd }
func (c *WebViewController) LastError() Readable[string] { return c.lastError }
func (c *WebViewController) Available() Readable[bool]   { return c.available }
func (c *WebViewController) Focused() Readable[bool]     { return c.host.focused }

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

// webViewDriverFor is the driver the WebViews in w are made by: a test's,
// or the platform's.
func webViewDriverFor(w *Window) webview.Driver {
	if w != nil && w.webDriver != nil {
		return w.webDriver
	}
	return webview.DefaultDriver()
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
	owner, lastOwner := c.host.owners()
	wake := c.clearCrashLocked()
	c.mu.Unlock()
	wakeWindow(wake)

	c.host.dispatchUI(owner, lastOwner, func() {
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
	owner, lastOwner := c.host.owners()
	wake := c.clearCrashLocked()
	c.mu.Unlock()
	wakeWindow(wake)

	c.host.dispatchUI(owner, lastOwner, func() {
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
	c.loadingStale = true
	v := c.view
	c.view = nil
	owner, lastOwner := c.host.endLease()
	c.mu.Unlock()

	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	c.host.dispatchUI(owner, lastOwner, func() {
		if owner != nil {
			owner.natives.forget(c.host)
			owner.markDirty(dirtyOther)
		}
		c.host.resetStaleInput()
		c.resetStaleLoading()
	})
	return true
}

// resetStaleLoading forgets, once, the loading state of the view Suspend
// closed: by the window that had it, or by the next to attach the
// controller, whichever comes first, as nativeHost.resetStaleInput does.
func (c *WebViewController) resetStaleLoading() {
	c.mu.Lock()
	stale := c.loadingStale
	c.loadingStale = false
	c.mu.Unlock()
	if stale {
		reactive.Set(c.loading, false)
	}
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
	v := c.view
	c.view = nil
	owner, lastOwner, _ := c.host.release()
	pendingPopups := c.takePendingPopupsLocked()
	c.clearCrashLocked()
	c.mu.Unlock()

	closePendingPopups(pendingPopups)
	c.releaseParentLink()
	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	c.host.dispatchUI(owner, lastOwner, func() {
		c.host.input.resetInput()
		if owner != nil {
			owner.natives.forget(c.host)
			owner.markDirty(dirtyOther)
		}
		reactive.Set(c.host.focused, false)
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

// nativeAttach puts the controller in at's window: it moves the engine's view
// there, or makes one when it has none (the first time, after Suspend, after
// a crash, or when moving it failed), resuming from the saved URL. It makes
// none when the engine is unavailable, the window cannot show the driver's
// kind of view, or a crash's backoff has not passed.
func (c *WebViewController) nativeAttach(at nativeAttachment) (nativeMode, error) {
	lease := at.lease
	w := lease.w
	drv := webViewDriverFor(w)
	mode, ok := webViewMode(drv, at.underlay)
	if !ok {
		return nativeNone, errWebViewDeclined
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nativeNone, ErrWebViewClosed
	}

	existingView := c.view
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
	c.resetStaleLoading()

	target := webview.HostTarget{
		Platform:     at.target.platform,
		WindowHandle: at.target.windowHandle,
		ContentView:  at.target.contentView,
		RenderView:   at.target.renderView,
		Scale:        at.target.scale,
		Generation:   lease.gen,
	}
	cb := c.callbacksFor(lease)

	if existingView != nil {
		if err := existingView.Reparent(target, cb); err == nil {
			c.mu.Lock()
			stale := c.closed || !lease.live()
			c.mu.Unlock()
			if stale {
				return nativeNone, errWebViewDeclined
			}
			if hasHTML {
				reactive.Set(c.url, base)
			} else if pendingURL != "" {
				reactive.Set(c.url, pendingURL)
			}
			reactive.Set(c.available, true)
			return mode, nil
		}
		// Reparent failed: detach existingView under lock before closing so
		// concurrent callers cannot observe or double-close it, and abort
		// before drv.Create if the controller was closed or the lease ended.
		var toClose webview.View
		c.mu.Lock()
		if c.view == existingView {
			c.view = nil
			toClose = existingView
		}
		stale := c.closed || !lease.live()
		c.mu.Unlock()
		if toClose != nil {
			toClose.Close()
		}
		if stale {
			return nativeNone, errWebViewDeclined
		}
	}

	v, err := drv.Create(cfg, target, cb)
	if err != nil {
		c.mu.Lock()
		if lease.live() {
			c.view = nil
		}
		c.mu.Unlock()
		reactive.Set(c.available, false)
		reactive.Set(c.lastError, err.Error())
		return nativeNone, err
	}

	c.mu.Lock()
	if c.closed || !lease.live() {
		c.mu.Unlock()
		v.Close()
		return nativeNone, errWebViewDeclined
	}
	c.view = v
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
	return mode, nil
}

// webViewMode is how the views drv makes show in a window that can show an
// underlay or not, and whether they can show there at all.
func webViewMode(drv webview.Driver, underlay bool) (nativeMode, bool) {
	if drv == nil || !drv.Available() {
		return nativeNone, false
	}
	switch drv.RenderMode() {
	case webview.RenderUnderlay:
		return nativeUnderlay, underlay
	case webview.RenderTexture:
		return nativeTexture, true
	}
	return nativeNone, false
}

// nativeCanAttach reports whether nativeAttach would make or move a view in
// w now. It makes none when the engine is unavailable, when w cannot show
// the driver's kind of view, or before a crash's backoff has passed; the
// slot keeps its placeholder, and LastError says why when the driver can.
func (c *WebViewController) nativeCanAttach(w *Window, underlay bool) bool {
	drv := webViewDriverFor(w)
	if _, ok := webViewMode(drv, underlay); !ok {
		if drv == nil || !drv.Available() {
			reactive.Set(c.available, false)
		}
		reportWebViewUnavailable(c, drv)
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	// A view that crashed is not made again before its backoff has passed.
	if c.view == nil && c.crashGateLocked() {
		// Remember the window now showing the placeholder so backoff expiry or
		// LoadURL/LoadHTML/Reload wakes it even after a window switch or reopen.
		c.crashWindow = w
		return false
	}
	return true
}

// nativePlace applies bounds, clip, scale, and visibility on the main thread.
// The core calls it only while the lease the placement was made under
// holds. Safe to run inside a synchronized presentation hook without touching
// UI-thread reactive state.
//
// A view the frame did not show (one not presentable yet, whose slot holds
// the opaque placeholder) is still given its bounds, which a view being
// created needs to be created at, but it is kept hidden.
func (c *WebViewController) nativePlace(p nativePlacement) {
	v := c.liveView()
	if v == nil {
		return
	}
	if !p.visible && p.bounds.Empty() {
		v.SetVisible(false)
		return
	}
	v.SetBounds(p.bounds, p.clip, p.scale)
	if !p.visible {
		v.SetVisible(false)
		return
	}
	if rv, ok := v.(webview.VisibleRegionView); ok {
		rv.SetVisibleRegion(p.region)
	}
	v.SetVisible(true)
}

// nativeDetach closes the popups the page opened that the application has
// not taken yet: the window that would hand them to OnPopup let c go.
func (c *WebViewController) nativeDetach() {
	c.mu.Lock()
	pendingPopups := c.takePendingPopupsLocked()
	c.mu.Unlock()
	closePendingPopups(pendingPopups)
}

// nativePresentable reports whether the controller has a view to show: one
// still being created, or one that stopped being presentable, has not.
func (c *WebViewController) nativePresentable() bool {
	c.mu.Lock()
	v, ok := c.view, !c.closed && !c.suspended
	c.mu.Unlock()
	return ok && viewPresentable(v)
}

func (c *WebViewController) nativeTexture() *ggfx.Image {
	if v := c.liveView(); v != nil {
		return v.Texture()
	}
	return nil
}

func (c *WebViewController) nativeSetFocused(focused bool) {
	v := c.liveView()
	if v == nil {
		return
	}
	if focused {
		v.Focus()
	} else {
		v.Blur()
	}
}

func (c *WebViewController) nativeWindowMoved() {
	if mv, ok := c.liveView().(webview.WindowMoveView); ok {
		mv.WindowMoved()
	}
}

func (c *WebViewController) nativeCursor() (CursorShape, bool) {
	if cv, ok := c.liveView().(webview.CursorView); ok {
		return cv.Cursor(), true
	}
	return CursorShapeDefault, false
}

func (c *WebViewController) nativePointerSink() nativePointerSink {
	c.mu.Lock()
	v, ok := c.view, !c.closed && !c.suspended
	c.mu.Unlock()
	if !ok {
		return nil
	}
	if pv, isPV := v.(webview.PointerInputView); isPV {
		return webPointerSink{pv}
	}
	return nil
}

func (c *WebViewController) nativeKeySink() nativeKeySink {
	c.mu.Lock()
	v, ok := c.view, !c.closed && !c.suspended
	c.mu.Unlock()
	if !ok {
		return nil
	}
	if kv, isKV := v.(webview.KeyInputView); isKV {
		return webKeySink{kv}
	}
	return nil
}

// nativeFrameDrainer is the driver of w's WebViews, which stages the frames
// of all of them.
func (c *WebViewController) nativeFrameDrainer(w *Window) nativeDrainer {
	if d, ok := webViewDriverFor(w).(webview.PaintDrainer); ok {
		return webDrainer{d}
	}
	return nil
}

// webPointerSink forwards a slot's pointer to an engine view. Two for the
// same view are equal.
type webPointerSink struct{ v webview.PointerInputView }

func (s webPointerSink) sendPointer(p nativePointer) {
	s.v.SendPointer(webview.PointerInput{
		Kind:       webview.PointerKind(p.kind),
		X:          p.x,
		Y:          p.y,
		Button:     webview.PointerButton(p.button),
		Buttons:    p.buttons,
		ClickCount: p.clickCount,
		Mods:       p.mods,
		TimeMS:     p.timeMS,
	})
}

func (s webPointerSink) sendWheel(e nativeWheel) {
	s.v.SendWheel(webview.WheelInput{
		X: e.x, Y: e.y, DeltaX: e.dx, DeltaY: e.dy,
		Precise: e.precise, Mods: e.mods, Buttons: e.buttons, TimeMS: e.timeMS,
	})
}

// webKeySink forwards a focused slot's keys to an engine view.
type webKeySink struct{ v webview.KeyInputView }

func (s webKeySink) sendKey(k nativeKey) bool {
	return s.v.SendKey(webview.KeyInput{Key: k.key, Mods: k.mods, Pressed: k.pressed, Repeat: k.repeat, TimeMS: k.timeMS})
}

func (s webKeySink) sendText(text string) { s.v.SendText(text) }

type webDrainer struct{ d webview.PaintDrainer }

func (d webDrainer) drainFrame() { d.d.DrainOnPaint() }

// The core's pointer kinds and buttons are the engine's, value for value.
var (
	_ = [1]struct{}{}[webview.PointerMove-webview.PointerKind(nativePointerMove)]
	_ = [1]struct{}{}[webview.PointerDown-webview.PointerKind(nativePointerDown)]
	_ = [1]struct{}{}[webview.PointerUp-webview.PointerKind(nativePointerUp)]
	_ = [1]struct{}{}[webview.PointerEnter-webview.PointerKind(nativePointerEnter)]
	_ = [1]struct{}{}[webview.PointerLeave-webview.PointerKind(nativePointerLeave)]
	_ = [1]struct{}{}[webview.PointerButtonLeft-webview.PointerButton(nativeButtonLeft)]
	_ = [1]struct{}{}[webview.PointerButtonMiddle-webview.PointerButton(nativeButtonMiddle)]
	_ = [1]struct{}{}[webview.PointerButtonRight-webview.PointerButton(nativeButtonRight)]
)

// callbacksFor is what the engine's view reports to under lease l: what it
// says under another generation, or after l ended, is dropped.
func (c *WebViewController) callbacksFor(l nativeLease) webview.Callbacks {
	w := l.w
	run := func(gen uint64, fn func()) {
		if gen != l.gen || c.Closed() {
			return
		}
		l.post(func() {
			if !c.Closed() {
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
			if gen == l.gen && !c.Closed() {
				l.focusChanged(true)
			}
		},
		OnBlur: func(gen uint64) {
			if gen == l.gen && !c.Closed() {
				l.focusChanged(false)
			}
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
			valid := !c.closed && gen == l.gen && l.live()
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
				still := !c.closed && l.live()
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
			if gen == l.gen && !c.Closed() && c.host.genIs(gen) {
				c.releaseParentLink()
			}
			run(gen, func() {
				reactive.Set(c.host.focused, false)
				reactive.Set(c.loading, false)
			})
		},
		ShouldInterceptKey: func(ev webview.KeyEvent) bool {
			// On the platform main thread, inside the native key handler:
			// nothing here may block. The snapshot is an atomic load.
			return l.takesKey(ev.Key, ev.Mods)
		},
		OnKey: func(gen uint64, ev webview.KeyEvent) {
			if gen == l.gen && !c.Closed() {
				l.sendKey(ev.Key, ev.Mods, ev.Repeat)
			}
		},
		OnInvalidate: func(gen uint64) {
			// From any goroutine, the engine's render thread among them, and
			// as often as once a frame: mark and wake, nothing more.
			if gen == l.gen {
				l.invalidate()
			}
		},
		OnCrashed: func(gen uint64, fatal bool, msg string) {
			if msg == "" {
				msg = "webview: web content process crashed"
			}
			run(gen, func() {
				if fatal {
					c.crashed(l, msg)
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
// thread of the window that holds it under l: the view is closed, the slot
// goes back to the opaque placeholder with the next frame, and attach makes
// another view once the backoff has passed, or none at all when the view
// keeps crashing, until LoadURL, LoadHTML or Reload asks for one.
func (c *WebViewController) crashed(l nativeLease, msg string) {
	w := l.w
	now := c.clock()
	c.mu.Lock()
	if c.closed || !l.live() {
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
	v := c.view
	c.view = nil
	c.host.endLeaseIf(l) // what the dead view still reports is stale
	pendingPopups := c.takePendingPopupsLocked()
	c.mu.Unlock()

	closePendingPopups(pendingPopups)
	c.host.input.resetInput()
	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	w.natives.forget(c.host)
	w.markDirty(dirtyOther)
	reactive.Set(c.host.focused, false)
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

// WebView returns a Widget that hosts ctrl in the window's layout.
// In RenderUnderlay mode (macOS/Windows) it punches a transparent hole in the
// ggfx surface and aligns the OS WebView underneath; in RenderTexture mode
// (Linux DMA-BUF/SHM) it draws the WebView texture directly onto the Canvas.
func WebView(ctrl *WebViewController) Widget {
	if webViewMarked.Load() == nil {
		s := webViewMarker
		webViewMarked.Store(&s)
	}
	if ctrl == nil {
		return &nativeWidget{}
	}
	return &nativeWidget{host: ctrl.host}
}

// webViewMarker is in a program's data only when the program calls WebView:
// nothing in ggui calls it, so the linker drops it, and the marker with it,
// from a program that shows no WebView. ggui build and ggui dev look for it in
// a Windows program to ship WebView2Loader.dll beside it. It must match
// cmd/ggui/internal/webview2.Marker.
const webViewMarker = "ggui:webview2-loader:v1"

// webViewMarked holds webViewMarker so that the store, and the string, stay.
var webViewMarked atomic.Pointer[string]

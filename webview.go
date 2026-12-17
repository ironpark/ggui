package ggui

import (
	"context"
	"errors"
	"image"
	"image/color"
	"net/http"
	"sync"
	"sync/atomic"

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

// NavigationRequest describes a pending navigation passed to WebViewConfig.CheckNavigate.
type NavigationRequest = webview.NavigationRequest

// WebViewConfig configures a logical WebViewController's storage, proxy, and
// security boundaries. StoreID maps 1:1 to an immutable (node, policy, session)
// combination; even when Ephemeral is true, distinct sessions must use distinct
// StoreIDs so stores and proxy credentials are never shared.
type WebViewConfig struct {
	StoreID             string
	Ephemeral           bool
	DataDir             string
	InitialURL          string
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
	gen               uint64
	view              webview.View
	mode              webview.RenderMode
	pendingURL        string
	pendingHTML       string
	pendingBase       string
	hasHTML           bool
	zoom              float64
	suspended         bool
	closed            bool
	hasOpener         bool
	parent            *WebViewController
	releaseParentOnce sync.Once
	openChildren      int
	keyProxy          *webViewKeyHandler
}

// NewWebViewController creates a new logical WebViewController with cfg.
// No OS WebView is allocated until the controller is painted in a window.
func NewWebViewController(cfg WebViewConfig) *WebViewController {
	c := &WebViewController{
		cfg:        cfg,
		url:        State(cfg.InitialURL),
		title:      State(""),
		loading:    State(false),
		progress:   State(0.0),
		canGoBack:  State(false),
		canGoFwd:   State(false),
		lastError:  State(""),
		available:  State(false),
		focused:    State(false),
		pendingURL: cfg.InitialURL,
		zoom:       1.0,
	}
	c.keyProxy = &webViewKeyHandler{ctrl: c}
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

// isLiveOn reports whether c currently owns a live native view leased to w.
func (c *WebViewController) isLiveOn(w *Window) bool {
	if w == nil {
		return false
	}
	c.mu.Lock()
	ok := !c.closed && !c.suspended && c.owner == w && c.view != nil
	c.mu.Unlock()
	return ok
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
	c.mu.Unlock()

	runOnOwnerUI(owner, false, func() {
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
	c.mu.Unlock()

	runOnOwnerUI(owner, false, func() {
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

func (c *WebViewController) Reload() {
	if v := c.liveView(); v != nil {
		v.Reload()
	}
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

func (c *WebViewController) EvalJS(ctx context.Context, script string) (string, error) {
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

func (c *WebViewController) Snapshot(ctx context.Context) (*image.RGBA, error) {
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

func (c *WebViewController) OpenDevTools() {
	if v := c.liveView(); v != nil {
		v.OpenDevTools()
	}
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
	c.gen++
	v := c.view
	c.view = nil
	owner := c.owner
	c.owner = nil
	c.mu.Unlock()

	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	runOnOwnerUI(owner, false, func() {
		if owner != nil {
			owner.web.forgetAndInvalidate(c)
			owner.markDirty(dirtyOther)
		}
		reactive.Set(c.focused, false)
		reactive.Set(c.loading, false)
	})
	return true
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
	c.owner = nil
	c.mu.Unlock()

	c.releaseParentLink()
	if v != nil {
		v.SetVisible(false)
		v.Close()
	}
	runOnOwnerUI(owner, false, func() {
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

// applyNativeShow applies bounds, clip, scale, and visibility on the main thread
// ONLY if c still owns v under the exact lease generation gen. Safe to run inside
// a synchronized presentation hook without touching UI-thread reactive state.
func (c *WebViewController) applyNativeShow(gen uint64, v webview.View, bounds, clip image.Rectangle, scale float64) {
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
			c.mu.Lock()
			valid := !c.closed && c.gen == gen && c.owner == w
			if valid {
				// Reserve openChildren synchronously so Suspend() cannot race adoption.
				c.openChildren++
			}
			c.mu.Unlock()
			if !valid {
				childView.Close()
				return
			}

			child := NewWebViewController(c.cfg)
			child.mu.Lock()
			child.hasOpener = true
			child.parent = c
			child.view = childView
			child.pendingURL = rawURL
			child.mu.Unlock()

			// Post adoption to the owning window's UI thread; if the window closed
			// before the post is accepted, roll back openChildren and close childView.
			if !w.tryPost(func() {
				c.mu.Lock()
				still := !c.closed && c.gen == gen && c.owner == w
				c.mu.Unlock()
				if !still {
					child.Close()
					return
				}
				reactive.Set(child.url, rawURL)
				c.cfg.OnPopup(child, rawURL)
			}) {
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
	c.suspended = false
	cfg := c.cfg.toDriver()
	if c.pendingURL != "" {
		cfg.InitialURL = c.pendingURL
	}
	hasHTML, html, base := c.hasHTML, c.pendingHTML, c.pendingBase
	zoom := c.zoom
	c.mu.Unlock()

	// Marshal old-window cleanup onto oldOwner's UI thread (never mutate another
	// window's mounted map directly!).
	if oldOwner != nil && oldOwner != w {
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
	c.mu.Unlock()

	if zoom != 1.0 && zoom > 0 {
		v.SetZoom(zoom)
	}
	if hasHTML {
		v.LoadHTML(html, base)
	}
	reactive.Set(c.available, true)
	return mode, v, gen, true, true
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
	c.owner = nil
	c.gen++ // invalidate any late callbacks from the old window
	v := c.view
	c.mu.Unlock()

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

// webViewKeyHandler bridges ggui focus / keyboard routing to a WebViewController.
type webViewKeyHandler struct {
	ctrl     *WebViewController
	inFlight atomic.Bool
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
		if v := h.ctrl.liveView(); v != nil && reactive.Peek(h.ctrl.focused) {
			v.Blur()
		}
	}
}

// WebView returns a Widget that hosts ctrl in the window's layout.
// In RenderUnderlay mode (macOS/Windows) it punches a transparent hole in the
// ggfx surface and aligns the OS WebView underneath; in RenderTexture mode
// (Linux DMA-BUF/SHM) it draws the WebView texture directly onto the Canvas.
func WebView(ctrl *WebViewController) Widget {
	return &webViewWidget{ctrl: ctrl}
}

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
	hitStart := len(f.hits)
	// Register a focusable hit region so Tab traversal and ggui focus tracking
	// see the WebView slot and deliver KeyFocus/KeyBlur to webViewKeyHandler.
	c.HitKey(r, w.ctrl.keyProxy)
	hitEnd := len(f.hits)

	// Paint the texture, transparent hole, or opaque placeholder BEFORE appending
	// the paintedWebSlot so the widget's own placeholder/texture draw never records
	// itself as an occluder via noteCover.
	mode := f.webRenderMode
	punched := false
	switch {
	case mode == webview.RenderTexture:
		if v := w.ctrl.liveView(); v != nil {
			if tex := v.Texture(); tex != nil {
				c.DrawImage(tex, r, ImageOptions{Fit: FitFill})
			} else {
				c.FillRect(r, color.NRGBA{R: 24, G: 26, B: 30, A: 255})
			}
		} else {
			c.FillRect(r, color.NRGBA{R: 24, G: 26, B: 30, A: 255})
		}
	case mode == webview.RenderUnderlay && w.ctrl.isLiveOn(f.webWindow):
		c.punchHole(r, clipRect)
		punched = true
	default:
		// Fallback opaque placeholder (unavailable, PlatformRemote, pre-attach, or failed Create).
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

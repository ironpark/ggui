// Package webview defines the platform driver contract for native WebView hosting
// (macOS WKWebView underlay, Windows WebView2 DirectComposition underlay, Linux
// WPEPlatform 2.0 DMA-BUF/SHM texture) and a deterministic MockDriver for tests.
package webview

import (
	"context"
	"errors"
	"image"
	"net/http"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd/native"
)

// ErrUnavailable is returned when no native web engine is available on the active
// platform or display backend (for example PlatformRemote or missing OS runtime).
var ErrUnavailable = errors.New("webview: native web engine unavailable")

// RenderMode describes how a platform WebView composites with ggui.
type RenderMode uint8

const (
	// RenderNone means no native WebView backend is available.
	RenderNone RenderMode = iota
	// RenderUnderlay composites the native WebView behind a transparent hole
	// punched in ggfx's top surface (macOS WKWebView, Windows WebView2 DComp).
	RenderUnderlay
	// RenderTexture draws the WebView's frame as a *ggfx.Image directly inside
	// ggui's canvas (Linux WPEPlatform 2.0 DMA-BUF->Vulkan or SHM).
	RenderTexture
)

func (m RenderMode) String() string {
	switch m {
	case RenderUnderlay:
		return "underlay"
	case RenderTexture:
		return "texture"
	default:
		return "none"
	}
}

// NavigationRequest describes a pending navigation passed to Config.CheckNavigate.
type NavigationRequest struct {
	URL              string
	IsMainFrame      bool
	IsExternalScheme bool
	IsPopup          bool
}

// Config configures a native WebView instance's storage, proxy, and security boundaries.
type Config struct {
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
}

// HostTarget identifies the host window surfaces a WebView attaches to.
type HostTarget struct {
	Platform     native.Platform
	WindowHandle uintptr
	ContentView  uintptr
	RenderView   uintptr
	Scale        float64
	Generation   uint64
}

// KeyEvent carries a keyboard chord intercepted or forwarded from a focused native WebView.
type KeyEvent struct {
	KeyCode uint32
	Shift   bool
	Ctrl    bool
	Alt     bool
	Meta    bool
	Repeat  bool
}

// Callbacks receives asynchronous state updates from a native View.
// Every callback carries the HostTarget.Generation under which it was installed
// so the logical controller can discard stale callbacks after reparenting.
type Callbacks struct {
	OnURL      func(gen uint64, rawURL string)
	OnTitle    func(gen uint64, title string)
	OnLoading  func(gen uint64, loading bool)
	OnProgress func(gen uint64, progress float64)
	OnNavState func(gen uint64, canBack, canFwd bool)
	OnError    func(gen uint64, msg string)
	OnFocus    func(gen uint64)
	OnBlur     func(gen uint64)
	OnPopup    func(gen uint64, child View, url string)
	OnClosed   func(gen uint64)
}

// View is a live OS-level WebView instance owned by a logical WebViewController.
// SetBounds and SetVisible are invoked on the platform main thread inside the
// host surface's synchronized presentation transaction when supported.
type View interface {
	// SetBounds positions the WebView's full layout viewport at bounds (logical
	// window coordinates, top-left origin) clipped to clip without reflowing the
	// web document when clip is smaller than bounds (e.g. inside a scroll view).
	SetBounds(bounds, clip image.Rectangle, scale float64)
	SetVisible(visible bool)
	Reparent(target HostTarget, cb Callbacks) error

	LoadURL(rawURL string)
	LoadHTML(html, baseURL string)
	Reload()
	Stop()
	Back()
	Forward()
	SetZoom(factor float64)
	EvalJS(ctx context.Context, script string) (string, error)
	Snapshot(ctx context.Context) (*image.RGBA, error)
	OpenDevTools()
	Focus()
	Blur()

	// Texture returns the current GPU image in RenderTexture mode, or nil in RenderUnderlay mode.
	Texture() *ggfx.Image
	Close()
}

// Driver creates platform WebView instances.
type Driver interface {
	Available() bool
	RenderMode() RenderMode
	Create(cfg Config, target HostTarget, cb Callbacks) (View, error)
}

type unavailableDriver struct{}

func (unavailableDriver) Available() bool        { return false }
func (unavailableDriver) RenderMode() RenderMode { return RenderNone }
func (unavailableDriver) Create(Config, HostTarget, Callbacks) (View, error) {
	return nil, ErrUnavailable
}

var (
	defaultMu     sync.RWMutex
	defaultDriver Driver = unavailableDriver{}
)

// RegisterDefault sets the process-wide default platform WebView driver.
func RegisterDefault(d Driver) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	if d == nil {
		defaultDriver = unavailableDriver{}
		return
	}
	defaultDriver = d
}

// DefaultDriver returns the active platform WebView driver.
// PlatformRemote always returns an unavailable driver regardless of OS.
func DefaultDriver() Driver {
	if native.CurrentPlatform() == native.PlatformRemote {
		return unavailableDriver{}
	}
	defaultMu.RLock()
	d := defaultDriver
	defaultMu.RUnlock()
	return d
}

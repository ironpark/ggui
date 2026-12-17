package webview

import (
	"context"
	"errors"
	"image"
	"image/color"
	"sync"

	"github.com/ironpark/ggfx"
)

// MockOp records a lifecycle or geometry call made against MockDriver/MockView.
type MockOp struct {
	Kind       string
	ViewID     int
	Bounds     image.Rectangle
	Clip       image.Rectangle
	Scale      float64
	Visible    bool
	Generation uint64
	URL        string
}

// MockDriver is a deterministic in-memory Driver for WindowProbe and unit tests.
type MockDriver struct {
	mu       sync.Mutex
	Mode     RenderMode
	Disabled bool
	FailErr  error

	nextID int
	Views  []*MockView
	Ops    []MockOp

	EvalHook     func(ctx context.Context, view *MockView, script string) (string, error)
	SnapshotHook func(ctx context.Context, view *MockView) (*image.RGBA, error)
}

// NewMockDriver creates a MockDriver with the given RenderMode (default RenderUnderlay).
func NewMockDriver(mode RenderMode) *MockDriver {
	if mode == RenderNone {
		mode = RenderUnderlay
	}
	return &MockDriver{Mode: mode}
}

func (d *MockDriver) Available() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !d.Disabled && d.Mode != RenderNone
}

func (d *MockDriver) RenderMode() RenderMode {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Disabled {
		return RenderNone
	}
	return d.Mode
}

func (d *MockDriver) Create(cfg Config, target HostTarget, cb Callbacks) (View, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Disabled || d.Mode == RenderNone {
		return nil, ErrUnavailable
	}
	if d.FailErr != nil {
		return nil, d.FailErr
	}
	d.nextID++
	v := &MockView{
		ID:     d.nextID,
		driver: d,
		Cfg:    cfg,
		Target: target,
		cb:     cb,
		URL:    cfg.InitialURL,
	}
	d.Views = append(d.Views, v)
	d.Ops = append(d.Ops, MockOp{Kind: "create", ViewID: v.ID, Generation: target.Generation, URL: cfg.InitialURL})
	return v, nil
}

// SnapshotOps returns a copy of all recorded operations.
func (d *MockDriver) SnapshotOps() []MockOp {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]MockOp, len(d.Ops))
	copy(out, d.Ops)
	return out
}

// ResetOps clears the recorded operation log.
func (d *MockDriver) ResetOps() {
	d.mu.Lock()
	d.Ops = d.Ops[:0]
	d.mu.Unlock()
}

// MockView is an in-memory View created by MockDriver.
type MockView struct {
	ID     int
	driver *MockDriver

	mu       sync.Mutex
	Cfg      Config
	Target   HostTarget
	cb       Callbacks
	Bounds   image.Rectangle
	Clip     image.Rectangle
	Scale    float64
	Visible  bool
	Focused  bool
	Closed   bool
	URL      string
	HTML     string
	Zoom     float64
	DevTools int
	Tex      *ggfx.Image
}

func (v *MockView) record(op MockOp) {
	op.ViewID = v.ID
	v.driver.mu.Lock()
	v.driver.Ops = append(v.driver.Ops, op)
	v.driver.mu.Unlock()
}

func (v *MockView) SetBounds(bounds, clip image.Rectangle, scale float64) {
	v.mu.Lock()
	v.Bounds = bounds
	v.Clip = clip
	v.Scale = scale
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "bounds", Bounds: bounds, Clip: clip, Scale: scale, Generation: gen})
}

func (v *MockView) SetVisible(visible bool) {
	v.mu.Lock()
	v.Visible = visible
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "visible", Visible: visible, Generation: gen})
}

func (v *MockView) Reparent(target HostTarget, cb Callbacks) error {
	v.mu.Lock()
	if v.Closed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	v.Target = target
	v.cb = cb
	v.mu.Unlock()
	v.record(MockOp{Kind: "reparent", Generation: target.Generation})
	return nil
}

func (v *MockView) LoadURL(rawURL string) {
	v.mu.Lock()
	v.URL = rawURL
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "load_url", URL: rawURL, Generation: gen})
	if cb.OnURL != nil {
		cb.OnURL(gen, rawURL)
	}
}

func (v *MockView) LoadHTML(html, baseURL string) {
	v.mu.Lock()
	v.HTML = html
	v.URL = baseURL
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "load_html", URL: baseURL, Generation: gen})
	if cb.OnURL != nil {
		cb.OnURL(gen, baseURL)
	}
}

func (v *MockView) Reload() {
	v.record(MockOp{Kind: "reload"})
}

func (v *MockView) Stop() {
	v.record(MockOp{Kind: "stop"})
}

func (v *MockView) Back() {
	v.record(MockOp{Kind: "back"})
}

func (v *MockView) Forward() {
	v.record(MockOp{Kind: "forward"})
}

func (v *MockView) SetZoom(factor float64) {
	v.mu.Lock()
	v.Zoom = factor
	v.mu.Unlock()
	v.record(MockOp{Kind: "zoom"})
}

func (v *MockView) EvalJS(ctx context.Context, script string) (string, error) {
	v.record(MockOp{Kind: "eval_js"})
	if v.driver.EvalHook != nil {
		return v.driver.EvalHook(ctx, v, script)
	}
	return "", nil
}

func (v *MockView) Snapshot(ctx context.Context) (*image.RGBA, error) {
	v.record(MockOp{Kind: "snapshot"})
	if v.driver.SnapshotHook != nil {
		return v.driver.SnapshotHook(ctx, v)
	}
	v.mu.Lock()
	b := v.Bounds
	v.mu.Unlock()
	w, h := max(1, b.Dx()), max(1, b.Dy())
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, color.RGBA{R: 0x20, G: 0x80, B: 0x40, A: 0xff})
		}
	}
	return img, nil
}

func (v *MockView) OpenDevTools() {
	v.mu.Lock()
	v.DevTools++
	v.mu.Unlock()
	v.record(MockOp{Kind: "devtools"})
}

func (v *MockView) Focus() {
	v.mu.Lock()
	v.Focused = true
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "focus", Generation: gen})
	if cb.OnFocus != nil {
		cb.OnFocus(gen)
	}
}

func (v *MockView) Blur() {
	v.mu.Lock()
	v.Focused = false
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "blur", Generation: gen})
	if cb.OnBlur != nil {
		cb.OnBlur(gen)
	}
}

func (v *MockView) Texture() *ggfx.Image {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.Tex
}

func (v *MockView) Close() {
	v.mu.Lock()
	if v.Closed {
		v.mu.Unlock()
		return
	}
	v.Closed = true
	v.Visible = false
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "close", Generation: gen})
	if cb.OnClosed != nil {
		cb.OnClosed(gen)
	}
}

// SimulateURL emits an OnURL callback tagged with the given generation (use an old
// generation to test stale-callback rejection after reparenting).
func (v *MockView) SimulateURL(gen uint64, rawURL string) {
	v.mu.Lock()
	cb := v.cb
	v.mu.Unlock()
	if cb.OnURL != nil {
		cb.OnURL(gen, rawURL)
	}
}

// SimulateTitle emits an OnTitle callback tagged with gen.
func (v *MockView) SimulateTitle(gen uint64, title string) {
	v.mu.Lock()
	cb := v.cb
	v.mu.Unlock()
	if cb.OnTitle != nil {
		cb.OnTitle(gen, title)
	}
}

// SimulateFocus emits an OnFocus callback tagged with gen.
func (v *MockView) SimulateFocus(gen uint64) {
	v.mu.Lock()
	v.Focused = true
	cb := v.cb
	v.mu.Unlock()
	if cb.OnFocus != nil {
		cb.OnFocus(gen)
	}
}

// SimulateBlur emits an OnBlur callback tagged with gen.
func (v *MockView) SimulateBlur(gen uint64) {
	v.mu.Lock()
	v.Focused = false
	cb := v.cb
	v.mu.Unlock()
	if cb.OnBlur != nil {
		cb.OnBlur(gen)
	}
}

// SimulatePopup creates a child MockView and delivers OnPopup tagged with gen.
func (v *MockView) SimulatePopup(gen uint64, url string) *MockView {
	v.driver.mu.Lock()
	v.driver.nextID++
	child := &MockView{
		ID:     v.driver.nextID,
		driver: v.driver,
		Cfg:    v.Cfg,
		URL:    url,
	}
	v.driver.Views = append(v.driver.Views, child)
	v.driver.mu.Unlock()

	v.mu.Lock()
	cb := v.cb
	v.mu.Unlock()
	if cb.OnPopup != nil {
		cb.OnPopup(gen, child, url)
	}
	return child
}

// SimulateClosed emits OnClosed tagged with gen (e.g. JS window.close()).
func (v *MockView) SimulateClosed(gen uint64) {
	v.mu.Lock()
	cb := v.cb
	v.mu.Unlock()
	if cb.OnClosed != nil {
		cb.OnClosed(gen)
	}
}

// State returns a thread-safe snapshot of MockView's current fields.
func (v *MockView) State() (bounds image.Rectangle, visible, focused, closed bool, gen uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.Bounds, v.Visible, v.Focused, v.Closed, v.Target.Generation
}

// ClipRect returns the most recent clip rectangle passed to SetBounds.
func (v *MockView) ClipRect() image.Rectangle {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.Clip
}

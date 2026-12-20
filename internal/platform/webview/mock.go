package webview

import (
	"context"
	"errors"
	"image"
	"image/color"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd"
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

	// PointerInput makes the views Create returns implement PointerInputView,
	// so the host forwards pointer and wheel input to them (recorded on the
	// MockView) instead of publishing OS pass-through rectangles. It is read
	// when a view is created.
	PointerInput bool
	// CreatePending makes Create return views that are not Presentable, as a
	// backend creating its view asynchronously does; MockView.SetPresentable
	// finishes one.
	CreatePending bool
	// ReplayOnReparent makes Reparent replay the view's URL, title, loading,
	// progress and navigation state into the new callbacks, as the View
	// contract asks of a real backend. A buffered OnClosed is replayed
	// whether or not it is set.
	ReplayOnReparent bool

	nextID int
	Views  []*MockView
	Ops    []MockOp

	EvalHook     func(ctx context.Context, view *MockView, script string) (string, error)
	SnapshotHook func(ctx context.Context, view *MockView) (*image.RGBA, error)

	ExtensionsDisabled bool
	extProfiles        map[string][]ExtensionInfo
	extHooks           map[string]ExtensionHooks

	drains int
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
		ID:           d.nextID,
		driver:       d,
		Cfg:          cfg,
		Target:       target,
		cb:           cb,
		URL:          cfg.InitialURL,
		cookies:      append([]Cookie(nil), cfg.InitialCookies...),
		pending:      d.CreatePending,
		pointerInput: d.PointerInput,
	}
	d.Views = append(d.Views, v)
	d.Ops = append(d.Ops, MockOp{Kind: "create", ViewID: v.ID, Generation: target.Generation, URL: cfg.InitialURL})
	return v.asView(), nil
}

// DrainOnPaint implements PaintDrainer, counting the calls.
func (d *MockDriver) DrainOnPaint() {
	d.mu.Lock()
	d.drains++
	d.mu.Unlock()
}

// Drains returns how many times the host called DrainOnPaint.
func (d *MockDriver) Drains() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.drains
}

// ExtensionsAvailable implements ExtensionDriver on MockDriver.
func (d *MockDriver) ExtensionsAvailable() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !d.Disabled && d.Mode != RenderNone && !d.ExtensionsDisabled
}

// SyncExtensions implements ExtensionDriver on MockDriver.
func (d *MockDriver) SyncExtensions(ctx context.Context, profileID string, specs []ExtensionSpec) ([]ExtensionInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Disabled || d.Mode == RenderNone || d.ExtensionsDisabled {
		return nil, errors.ErrUnsupported
	}
	if d.extProfiles == nil {
		d.extProfiles = map[string][]ExtensionInfo{}
	}
	infos := make([]ExtensionInfo, 0, len(specs))
	for _, s := range specs {
		infos = append(infos, ExtensionInfo{
			ID:             s.ID,
			Path:           s.Path,
			Name:           s.ID,
			HasPopup:       true,
			HasOptionsPage: true,
		})
	}
	d.extProfiles[profileID] = infos
	return append([]ExtensionInfo(nil), infos...), nil
}

// LoadedExtensions implements ExtensionDriver on MockDriver.
func (d *MockDriver) LoadedExtensions(ctx context.Context, profileID string) ([]ExtensionInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Disabled || d.Mode == RenderNone || d.ExtensionsDisabled {
		return nil, errors.ErrUnsupported
	}
	return append([]ExtensionInfo(nil), d.extProfiles[profileID]...), nil
}

// SetExtensionHooks implements ExtensionDriver on MockDriver.
func (d *MockDriver) SetExtensionHooks(profileID string, hooks ExtensionHooks) {
	d.mu.Lock()
	if d.extHooks == nil {
		d.extHooks = map[string]ExtensionHooks{}
	}
	d.extHooks[profileID] = hooks
	d.mu.Unlock()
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

// MockView is an in-memory View created by MockDriver. Besides View it
// implements Presenter, KeyInputView, CursorView, WindowMoveView,
// VisibleRegionView and PopupCloseBinder, each recording what the host asked
// of it. It implements PointerInputView only when its driver's PointerInput
// was set as it was created, since merely implementing that interface changes
// how the host routes the pointer: see MockPointerView.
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

	// Title, Loading, Progress, CanBack and CanFwd are what Reparent replays
	// when the driver's ReplayOnReparent is set.
	Title    string
	Loading  bool
	Progress float64
	CanBack  bool
	CanFwd   bool

	pending       bool // not Presentable
	pointerInput  bool
	cursor        ggwd.CursorShape
	cookies       []Cookie
	pointers      []PointerInput
	wheels        []WheelInput
	keys          []KeyInput
	texts         []string
	rejectKeys    bool
	windowMoves   int
	visibleRegion []image.Rectangle
	regionSets    int
	textureReads  int
	popupClose    func()
	pageClosed    bool // the page closed the view
	closeBuffered bool // ... while no OnClosed could hear it: Reparent replays it
}

// MockPointerView is the View a MockDriver with PointerInput set creates: a
// MockView that also implements PointerInputView.
type MockPointerView struct {
	*MockView
}

// SendPointer implements PointerInputView, recording ev.
func (v MockPointerView) SendPointer(ev PointerInput) {
	v.mu.Lock()
	v.pointers = append(v.pointers, ev)
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "pointer", Generation: gen})
}

// SendWheel implements PointerInputView, recording ev.
func (v MockPointerView) SendWheel(ev WheelInput) {
	v.mu.Lock()
	v.wheels = append(v.wheels, ev)
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "wheel", Generation: gen})
}

// asView returns v as the host is to see it: itself, or with pointer input.
func (v *MockView) asView() View {
	if v.pointerInput {
		return MockPointerView{v}
	}
	return v
}

// Presentable implements Presenter.
func (v *MockView) Presentable() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return !v.pending && !v.Closed
}

// SetPresentable changes what Presentable reports and, as the Presenter
// contract asks, tells the host with OnInvalidate when that changed.
func (v *MockView) SetPresentable(ok bool) {
	v.mu.Lock()
	changed := v.pending == ok
	v.pending = !ok
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	if changed && cb.OnInvalidate != nil {
		cb.OnInvalidate(gen)
	}
}

// Cursor implements CursorView.
func (v *MockView) Cursor() ggwd.CursorShape {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.cursor
}

// SetCursor changes what Cursor reports and tells the host with OnInvalidate
// when that changed.
func (v *MockView) SetCursor(shape ggwd.CursorShape) {
	v.mu.Lock()
	changed := v.cursor != shape
	v.cursor = shape
	cb, gen := v.cb, v.Target.Generation
	v.mu.Unlock()
	if changed && cb.OnInvalidate != nil {
		cb.OnInvalidate(gen)
	}
}

// SendKey implements KeyInputView, recording ev. It reports false for a
// closed view and after RejectKeys(true).
func (v *MockView) SendKey(ev KeyInput) bool {
	v.mu.Lock()
	v.keys = append(v.keys, ev)
	ok := !v.Closed && !v.rejectKeys
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "key", Generation: gen})
	return ok
}

// SendText implements KeyInputView, recording text.
func (v *MockView) SendText(text string) {
	v.mu.Lock()
	v.texts = append(v.texts, text)
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "text", Generation: gen})
}

// RejectKeys makes SendKey report that the view did not take the key.
func (v *MockView) RejectKeys(reject bool) {
	v.mu.Lock()
	v.rejectKeys = reject
	v.mu.Unlock()
}

// WindowMoved implements WindowMoveView, counting the calls.
func (v *MockView) WindowMoved() {
	v.mu.Lock()
	v.windowMoves++
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "window_moved", Generation: gen})
}

// SetVisibleRegion implements VisibleRegionView, keeping the last region.
func (v *MockView) SetVisibleRegion(rects []image.Rectangle) {
	v.mu.Lock()
	v.visibleRegion = append(v.visibleRegion[:0], rects...)
	v.regionSets++
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "visible_region", Generation: gen})
}

// BindPopupClose implements PopupCloseBinder.
func (v *MockView) BindPopupClose(fn func()) {
	v.mu.Lock()
	already := v.pageClosed
	if !already {
		v.popupClose = fn
	}
	v.mu.Unlock()
	if already && fn != nil {
		fn()
	}
}

// SetCookies implements CookieView, storing cookies in memory on the MockView.
func (v *MockView) SetCookies(ctx context.Context, cookies []Cookie) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	v.mu.Lock()
	if v.Closed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	v.cookies = upsertMockCookies(v.cookies, cookies)
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "set_cookies", Generation: gen})
	return nil
}

// DeleteAllCookies implements CookieView, clearing all stored cookies on the MockView.
func (v *MockView) DeleteAllCookies(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	v.mu.Lock()
	if v.Closed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	v.cookies = nil
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "delete_all_cookies", Generation: gen})
	return nil
}

// Cookies returns a copy of the cookies currently installed in the MockView.
func (v *MockView) Cookies() []Cookie {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]Cookie(nil), v.cookies...)
}

// TriggerExtensionAction implements ExtensionActionView on MockView.
func (v *MockView) TriggerExtensionAction(ctx context.Context, extensionID string, anchorRect image.Rectangle) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	v.mu.Lock()
	if v.Closed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "ext_action", URL: extensionID, Bounds: anchorRect, Generation: gen})
	return nil
}

// OpenExtensionOptions implements ExtensionActionView on MockView.
func (v *MockView) OpenExtensionOptions(ctx context.Context, extensionID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	v.mu.Lock()
	if v.Closed {
		v.mu.Unlock()
		return errors.New("webview: view closed")
	}
	gen := v.Target.Generation
	v.mu.Unlock()
	v.record(MockOp{Kind: "ext_options", URL: extensionID, Generation: gen})
	return nil
}

func upsertMockCookies(dst, incoming []Cookie) []Cookie {
	for _, c := range incoming {
		idx := -1
		for i := range dst {
			if dst[i].Name == c.Name && dst[i].Domain == c.Domain && dst[i].Path == c.Path {
				idx = i
				break
			}
		}
		if idx >= 0 {
			dst[idx] = c
		} else {
			dst = append(dst, c)
		}
	}
	return dst
}

// PointerInputs returns a copy of the pointer events the host forwarded.
func (v *MockView) PointerInputs() []PointerInput {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]PointerInput(nil), v.pointers...)
}

// WheelInputs returns a copy of the wheel events the host forwarded.
func (v *MockView) WheelInputs() []WheelInput {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]WheelInput(nil), v.wheels...)
}

// KeyInputs returns a copy of the key events the host forwarded.
func (v *MockView) KeyInputs() []KeyInput {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]KeyInput(nil), v.keys...)
}

// TextInputs returns a copy of the committed text the host forwarded.
func (v *MockView) TextInputs() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]string(nil), v.texts...)
}

// ResetInputs forgets the pointer, wheel, key and text input recorded so far.
func (v *MockView) ResetInputs() {
	v.mu.Lock()
	v.pointers, v.wheels, v.keys, v.texts = nil, nil, nil, nil
	v.mu.Unlock()
}

// WindowMoves returns how many times the host called WindowMoved.
func (v *MockView) WindowMoves() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.windowMoves
}

// VisibleRegion returns a copy of the last region the host set and how many
// times it set one.
func (v *MockView) VisibleRegion() (rects []image.Rectangle, sets int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]image.Rectangle(nil), v.visibleRegion...), v.regionSets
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
	replayClosed := v.closeBuffered
	v.closeBuffered = false
	url, title, loading, progress, canBack, canFwd := v.URL, v.Title, v.Loading, v.Progress, v.CanBack, v.CanFwd
	v.mu.Unlock()
	v.record(MockOp{Kind: "reparent", Generation: target.Generation})
	v.driver.mu.Lock()
	replay := v.driver.ReplayOnReparent
	v.driver.mu.Unlock()
	gen := target.Generation
	if replay {
		if cb.OnURL != nil {
			cb.OnURL(gen, url)
		}
		if cb.OnTitle != nil {
			cb.OnTitle(gen, title)
		}
		if cb.OnLoading != nil {
			cb.OnLoading(gen, loading)
		}
		if cb.OnProgress != nil {
			cb.OnProgress(gen, progress)
		}
		if cb.OnNavState != nil {
			cb.OnNavState(gen, canBack, canFwd)
		}
	}
	if replayClosed && cb.OnClosed != nil {
		cb.OnClosed(gen)
	}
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
	v.textureReads++
	return v.Tex
}

// TextureReads returns how many times the host asked for the Texture, which
// it does once each time it paints the view's slot in RenderTexture mode.
func (v *MockView) TextureReads() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.textureReads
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
	v.Title = title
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
		ID:           v.driver.nextID,
		driver:       v.driver,
		Cfg:          v.Cfg,
		URL:          url,
		pointerInput: v.driver.PointerInput,
	}
	v.driver.Views = append(v.driver.Views, child)
	v.driver.mu.Unlock()

	v.mu.Lock()
	cb := v.cb
	v.mu.Unlock()
	if cb.OnPopup != nil {
		cb.OnPopup(gen, child.asView(), url)
	}
	return child
}

// SimulateClosed has the page close the view (e.g. JS window.close()): it
// emits OnClosed tagged with gen and calls the function BindPopupClose bound,
// once. A view that has no OnClosed callback yet, as a popup has none before
// its first Reparent, buffers the close for Reparent to replay.
func (v *MockView) SimulateClosed(gen uint64) {
	v.mu.Lock()
	cb := v.cb
	v.pageClosed = true
	if cb.OnClosed == nil {
		v.closeBuffered = true
	}
	popupClose := v.popupClose
	v.popupClose = nil
	v.mu.Unlock()
	if popupClose != nil {
		popupClose()
	}
	if cb.OnClosed != nil {
		cb.OnClosed(gen)
	}
}

// SimulateKey tests ShouldInterceptKey and, if intercepted, invokes OnKey with
// the current generation. Returns true when the host intercepted the chord.
func (v *MockView) SimulateKey(ev KeyEvent) bool {
	v.mu.Lock()
	cb := v.cb
	gen := v.Target.Generation
	v.mu.Unlock()
	if cb.ShouldInterceptKey != nil && cb.ShouldInterceptKey(ev) {
		if cb.OnKey != nil {
			cb.OnKey(gen, ev)
		}
		return true
	}
	return false
}

// SimulateInvalidate emits OnInvalidate tagged with gen, as a view with a new
// frame to show does. It may be called from any goroutine.
func (v *MockView) SimulateInvalidate(gen uint64) {
	v.mu.Lock()
	cb := v.cb
	v.mu.Unlock()
	if cb.OnInvalidate != nil {
		cb.OnInvalidate(gen)
	}
}

// SimulateCrash emits OnCrashed tagged with gen. A fatal crash leaves the
// view unpresentable, as a dead one is.
func (v *MockView) SimulateCrash(gen uint64, fatal bool, msg string) {
	v.mu.Lock()
	if fatal {
		v.pending = true
	}
	cb := v.cb
	v.mu.Unlock()
	if cb.OnCrashed != nil {
		cb.OnCrashed(gen, fatal, msg)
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

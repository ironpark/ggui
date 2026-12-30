//go:build unix && !js

package webview

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd/native"
)

const helperMarker = "GGUI_WEBVIEW_HELPER"

type linuxIPC interface {
	Send(IPCMessage, []int) error
	Recv() (IPCMessage, []int, error)
	Close() error
}
type linuxDriver struct {
	mu                sync.Mutex
	probe             func() bool
	spawn             func(string) (linuxIPC, func(), error)
	timeout           time.Duration
	helper            *linuxHelperClient
	failures          int
	lastFailure       time.Time
	paintMu           sync.Mutex
	staged            map[*linuxView]struct{}
	retiring, retired []*ggfx.Image
	upload            func(existing *ggfx.Image, frame *image.RGBA) *ggfx.Image
	release           func(*ggfx.Image)
}

func (d *linuxDriver) Available() bool {
	if os.Getenv(helperMarker) == "1" || native.CurrentPlatform() == native.PlatformRemote || !d.probe() {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.failures < 3
}

// ErrWPENotFound is why the Linux driver is unavailable on a machine where
// the WPE WebKit library was not found.
var ErrWPENotFound = errors.New("webview: WPE WebKit (libWPEWebKit-2.0.so.1) was not found on this system")

// errLinuxHelperFailed is why the Linux driver is unavailable once its helper
// process has failed to become ready too many times in a row.
var errLinuxHelperFailed = errors.New("webview: the web view helper process keeps failing to start")

// UnavailableReason implements UnavailableReasoner: why Available reports
// false, where there is something to tell the user. The helper process itself
// and a remote window have no engine by design, and give no reason.
func (d *linuxDriver) UnavailableReason() error {
	if os.Getenv(helperMarker) == "1" || native.CurrentPlatform() == native.PlatformRemote {
		return nil
	}
	if !d.probe() {
		return ErrWPENotFound
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.failures >= 3 {
		return errLinuxHelperFailed
	}
	return nil
}

func (d *linuxDriver) RenderMode() RenderMode {
	if !d.Available() {
		return RenderNone
	}
	return RenderTexture
}

func (d *linuxDriver) Create(cfg Config, target HostTarget, cb Callbacks) (View, error) {
	if !d.Available() {
		return nil, ErrUnavailable
	}
	schemes, err := NormalizeCustomSchemes(cfg.CustomSchemes)
	if err != nil {
		return nil, err
	}
	cfg.CustomSchemes = schemes
	if cfg.ProxyURL != "" {
		if _, _, _, err = parseProxyEndpoint(cfg.ProxyURL); err != nil {
			return nil, err
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.failures >= 3 {
		return nil, ErrUnavailable
	}
	start := d.helper == nil || d.helper.dead.Load()
	if start {
		var token [16]byte
		rand.Read(token[:])
		d.helper = &linuxHelperClient{driver: d, nonce: hex.EncodeToString(token[:]), out: make(chan IPCMessage, 1024), done: make(chan struct{}), views: make(map[uint64]*linuxView), evals: make(map[uint64]evalWaiter)}
	}
	v, err := d.helper.createView(cfg, target, cb)
	if err != nil {
		if start {
			d.helper = nil
		}
		return nil, err
	}
	if start {
		go d.helper.run()
	}
	return v, nil
}

type evalWaiter struct {
	viewID uint64
	ch     chan IPCEvalResult
}
type linuxHelperClient struct {
	driver                *linuxDriver
	conn                  linuxIPC
	kill                  func()
	nonce                 string
	out                   chan IPCMessage
	done                  chan struct{}
	dead, ready           atomic.Bool
	nextViewID, nextReqID atomic.Uint64
	mu                    sync.RWMutex
	views                 map[uint64]*linuxView
	evals                 map[uint64]evalWaiter
}

func (c *linuxHelperClient) run() {
	conn, kill, err := c.driver.spawn(c.nonce)
	if err != nil {
		c.onDisconnect(err.Error())
		return
	}
	// The outbound queue can overflow even while exec is starting.
	c.driver.mu.Lock()
	if c.dead.Load() {
		c.driver.mu.Unlock()
		if kill != nil {
			kill()
		}
		conn.Close()
		return
	}
	c.conn, c.kill = conn, kill
	c.driver.mu.Unlock()
	timer := time.AfterFunc(c.driver.timeout, func() { c.onDisconnect("helper ready timeout") })
	msg, fds, err := c.conn.Recv()
	closeFDs(fds)
	if !timer.Stop() {
		return
	}
	p, decodeErr := decodeIPCParams[IPCReady](msg)
	if err != nil || decodeErr != nil || msg.Method != EventReady || p.Proto != ipcVersion || p.Nonce != c.nonce || p.WebKitVersion == "" {
		c.onDisconnect("invalid helper handshake")
		return
	}
	c.ready.Store(true)
	go c.readLoop()
	for {
		select {
		case <-c.done:
			return
		case m := <-c.out:
			if err := c.conn.Send(m, nil); err != nil {
				c.onDisconnect(err.Error())
				return
			}
		}
	}
}

func (c *linuxHelperClient) send(method string, params any) error {
	if c.dead.Load() {
		return ErrUnavailable
	}
	m, err := makeIPCMessage(method, 0, params)
	if err != nil {
		return err
	}
	if len(m.Params) > maxIPCFramePayload-128 {
		return errIPCFrameTooLarge
	}
	select {
	case c.out <- m:
		return nil
	default:
		go c.onDisconnect("helper queue overflow")
		return ErrUnavailable
	}
}

func (c *linuxHelperClient) createView(cfg Config, target HostTarget, cb Callbacks) (*linuxView, error) {
	viewID := c.nextViewID.Add(1)
	v := c.registerView(viewID, cfg, target, cb)

	schemes := make([]string, 0, len(cfg.CustomSchemes))
	for s := range cfg.CustomSchemes {
		schemes = append(schemes, s)
	}
	slices.Sort(schemes)

	req := IPCCreateView{
		ViewID:              viewID,
		StoreID:             cfg.StoreID,
		Ephemeral:           cfg.Ephemeral,
		DataDir:             cfg.DataDir,
		InitialURL:          cfg.InitialURL,
		ProxyURL:            cfg.ProxyURL,
		ProxyUser:           cfg.ProxyUser,
		ProxyPass:           cfg.ProxyPass,
		Restricted:          cfg.Restricted,
		BlockDirectLoopback: cfg.BlockDirectLoopback,
		DisableWebRTC:       cfg.DisableWebRTC || cfg.Restricted,
		AllowFileURLs:       cfg.AllowFileURLs,
		UserAgent:           cfg.UserAgent,
		DevTools:            cfg.DevTools,
		CustomSchemes:       schemes,
		HasNavCheck:         cfg.CheckNavigate != nil,
	}
	if err := c.send(MethodCreateView, req); err != nil {
		c.unregisterView(viewID)
		return nil, err
	}
	return v, nil
}

func (c *linuxHelperClient) registerView(viewID uint64, cfg Config, target HostTarget, cb Callbacks) *linuxView {
	v := &linuxView{
		id:     viewID,
		helper: c,
		cfg:    cfg,
		target: target,
		cb:     cb,
		first:  make(chan struct{}),
		state:  make(map[string]func(Callbacks, uint64)),
	}
	c.mu.Lock()
	c.views[viewID] = v
	c.mu.Unlock()
	return v
}

func (c *linuxHelperClient) registerViewIfAbsent(viewID uint64, cfg Config, target HostTarget, cb Callbacks) (*linuxView, bool) {
	if viewID == 0 {
		return nil, false
	}
	v := &linuxView{
		id:     viewID,
		helper: c,
		cfg:    cfg,
		target: target,
		cb:     cb,
		first:  make(chan struct{}),
		state:  make(map[string]func(Callbacks, uint64)),
	}
	c.mu.Lock()
	if c.dead.Load() {
		c.mu.Unlock()
		return nil, false
	}
	if _, exists := c.views[viewID]; exists {
		c.mu.Unlock()
		return nil, false
	}
	c.views[viewID] = v
	c.mu.Unlock()
	return v, true
}

func (c *linuxHelperClient) failViewEvals(viewID uint64, errMsg string) {
	c.mu.Lock()
	for id, w := range c.evals {
		if w.viewID == viewID {
			delete(c.evals, id)
			w.ch <- IPCEvalResult{ReqID: id, ViewID: viewID, Error: errMsg}
		}
	}
	c.mu.Unlock()
}

func (c *linuxHelperClient) unregisterView(viewID uint64) {
	c.mu.Lock()
	delete(c.views, viewID)
	c.mu.Unlock()
}

func (c *linuxHelperClient) getView(viewID uint64) *linuxView {
	c.mu.RLock()
	v := c.views[viewID]
	c.mu.RUnlock()
	return v
}

func (c *linuxHelperClient) readLoop() {
	defer c.onDisconnect("helper disconnected")
	for {
		msg, fds, err := c.conn.Recv()
		if err != nil {
			return
		}
		c.dispatchEvent(msg, fds)
	}
}

func (c *linuxHelperClient) onDisconnect(reason string) {
	d := c.driver
	d.mu.Lock()
	if c.dead.Swap(true) {
		d.mu.Unlock()
		return
	}
	if !c.ready.Load() {
		if time.Since(d.lastFailure) > time.Minute {
			d.failures = 0
		}
		d.lastFailure = time.Now()
		d.failures++
	} else {
		d.failures = 0
	}
	kill, conn := c.kill, c.conn
	d.mu.Unlock()
	close(c.done)
	if kill != nil {
		kill()
	}
	if conn != nil {
		_ = conn.Close()
	}
	c.mu.Lock()
	views := make([]*linuxView, 0, len(c.views))
	for id, v := range c.views {
		views = append(views, v)
		delete(c.views, id)
	}
	for id, w := range c.evals {
		delete(c.evals, id)
		w.ch <- IPCEvalResult{ReqID: id, Error: "webview helper disconnected"}
	}
	c.mu.Unlock()
	for _, v := range views {
		if closed, cb, gen := v.closeLocalWithCallbacks(); closed && cb.OnCrashed != nil {
			cb.OnCrashed(gen, true, reason)
		}
	}
}

func (c *linuxHelperClient) dispatchEvent(msg IPCMessage, fds []int) {
	switch msg.Method {
	case EventFrameSHM:
		p, err := decodeIPCParams[IPCFrameSHM](msg)
		if err != nil || len(fds) != 1 {
			closeFDs(fds)
			c.onDisconnect("invalid frame")
			return
		}
		v := c.getView(p.ViewID)
		if v == nil {
			closeFDs(fds)
			return
		}
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			closeFDs(fds)
			return
		}
		dst := v.spare
		v.spare = nil
		v.mu.Unlock()
		frame, err := readSHMFDIntoRGBA(dst, fds[0], p.Width, p.Height, p.Stride, p.Format, p.SHMSize)
		if err != nil {
			c.onDisconnect(err.Error())
			return
		}
		v.mu.Lock()
		if v.closed {
			v.mu.Unlock()
			return
		}
		if v.frame == nil {
			close(v.first)
		}
		prev := v.frame
		v.frame = frame
		if prev != nil && prev != v.uploading {
			v.spare = prev
		}
		v.seq = p.Seq
		v.pending = true
		v.mu.Unlock()
		v.schedule()
	case EventURL:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCURL](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnURL != nil {
						cb.OnURL(gen, p.URL)
					}
				})
			}
		}

	case EventTitle:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCTitle](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnTitle != nil {
						cb.OnTitle(gen, p.Title)
					}
				})
			}
		}

	case EventLoading:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCLoading](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnLoading != nil {
						cb.OnLoading(gen, p.Loading)
					}
				})
			}
		}

	case EventProgress:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCProgress](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnProgress != nil {
						cb.OnProgress(gen, p.Progress)
					}
				})
			}
		}

	case EventNavState:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCNavState](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnNavState != nil {
						cb.OnNavState(gen, p.CanBack, p.CanFwd)
					}
				})
			}
		}

	case EventError:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCError](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnError != nil {
						cb.OnError(gen, p.Message)
					}
				})
			}
		}

	case EventFocus:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnFocus != nil {
						cb.OnFocus(gen)
					}
				})
			}
		}

	case EventBlur:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				v.record(msg.Method, func(cb Callbacks, gen uint64) {
					if cb.OnBlur != nil {
						cb.OnBlur(gen)
					}
				})
			}
		}

	case EventPopup:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCPopup](msg); err == nil {
			parent := c.getView(p.ViewID)
			if parent != nil {
				parent.mu.Lock()
				target, closed, cb := parent.target, parent.closed, parent.cb
				parent.mu.Unlock()
				if !closed {
					gen := target.Generation
					child, ok := c.registerViewIfAbsent(p.ChildViewID, parent.cfg, target, Callbacks{})
					if !ok {
						return
					}
					if cb.OnPopup != nil {
						cb.OnPopup(gen, child, p.URL)
					} else {
						child.Close()
					}
					return
				}
			}
			_ = c.send(MethodCloseView, IPCViewID{ViewID: p.ChildViewID})
		}

	case EventClosed:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				c.unregisterView(p.ViewID)
				if closed, cb, gen := v.closeLocalWithCallbacks(); closed && cb.OnClosed != nil {
					cb.OnClosed(gen)
				}
			}
		}

	case EventEvalResult:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCEvalResult](msg); err == nil {
			c.mu.Lock()
			w, ok := c.evals[p.ReqID]
			delete(c.evals, p.ReqID)
			c.mu.Unlock()
			if ok {
				w.ch <- p
			}
		}

	case EventSchemeRequest:
		defer closeFDs(fds)
		p, err := decodeIPCParams[IPCSchemeRequest](msg)
		if err != nil {
			return
		}
		if p.BodySize > 0 {
			if len(fds) != 1 {
				c.respond(IPCSchemeResponse{ReqID: p.ReqID, Error: "invalid body"})
				return
			}
			p.Body, err = readPayload(fds[0], p.BodySize)
			if err != nil {
				c.respond(IPCSchemeResponse{ReqID: p.ReqID, Error: "invalid body"})
				return
			}
		}
		go c.serveSchemeRequest(p)
	case EventNavCheck:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCNavCheck](msg); err == nil {
			go c.serveNavCheck(p)
		}

	default:
		closeFDs(fds)
	}
}

func (c *linuxHelperClient) serveSchemeRequest(p IPCSchemeRequest) {
	v := c.getView(p.ViewID)
	if v == nil {
		c.respond(IPCSchemeResponse{ReqID: p.ReqID, Error: "view closed"})
		return
	}
	req, err := http.NewRequest(p.Method, p.URL, bytes.NewReader(p.Body))
	if err != nil {
		c.respond(IPCSchemeResponse{ReqID: p.ReqID, Error: "invalid scheme URL"})
		return
	}
	handler := v.cfg.CustomSchemes[req.URL.Scheme]
	if handler == nil {
		c.respond(IPCSchemeResponse{ReqID: p.ReqID, Status: http.StatusNotFound, Error: "scheme not registered"})
		return
	}
	for k, vals := range p.Headers {
		for _, val := range vals {
			req.Header.Add(k, val)
		}
	}
	rec := newSchemeResponseRecorder()
	defer func() {
		if recover() != nil {
			c.respond(IPCSchemeResponse{ReqID: p.ReqID, Status: 500})
		}
	}()
	handler.ServeHTTP(rec, req)
	c.respond(IPCSchemeResponse{
		ReqID:   p.ReqID,
		Status:  rec.status,
		Headers: rec.header,
		Body:    rec.body.Bytes(),
	})
}

func (c *linuxHelperClient) serveNavCheck(p IPCNavCheck) {
	allow := true
	if v := c.getView(p.ViewID); v != nil && v.cfg.CheckNavigate != nil {
		allow = callCheckNavigate(v.cfg.CheckNavigate, NavigationRequest{
			URL:              p.URL,
			IsMainFrame:      p.IsMainFrame,
			IsExternalScheme: p.IsExternalScheme,
			IsPopup:          p.IsPopup,
		})
	}
	_ = c.send(MethodNavCheckResponse, IPCNavCheckResponse{ReqID: p.ReqID, Allow: allow})
}

func (c *linuxHelperClient) connSnapshot() linuxIPC {
	if c.driver == nil {
		return c.conn
	}
	c.driver.mu.Lock()
	conn := c.conn
	c.driver.mu.Unlock()
	return conn
}

func (c *linuxHelperClient) respond(p IPCSchemeResponse) {
	fds, err := encodeBody(&p.Body, &p.BodySize)
	defer closeFDs(fds)
	if err == nil {
		var msg IPCMessage
		msg, err = makeIPCMessage(MethodSchemeResponse, 0, p)
		if err == nil {
			if conn := c.connSnapshot(); conn == nil {
				err = ErrUnavailable
			} else {
				err = conn.Send(msg, fds)
			}
		}
	}
	if err != nil {
		_ = c.send(MethodSchemeResponse, IPCSchemeResponse{ReqID: p.ReqID, Error: "scheme response failed"})
	}
}

type schemeResponseRecorder struct {
	wrote  bool
	header http.Header
	body   bytes.Buffer
	status int
}

func newSchemeResponseRecorder() *schemeResponseRecorder {
	return &schemeResponseRecorder{
		header: make(http.Header),
		status: http.StatusOK,
	}
}

func (r *schemeResponseRecorder) Header() http.Header { return r.header }

func (r *schemeResponseRecorder) WriteHeader(statusCode int) {
	if !r.wrote {
		r.wrote = true
		r.status = statusCode
	}
}

func (r *schemeResponseRecorder) Write(b []byte) (int, error) {
	r.WriteHeader(200)
	return r.body.Write(b)
}

// linuxView implements webview.View backed by the process-isolated WPE helper.
type linuxView struct {
	id     uint64
	helper *linuxHelperClient
	cfg    Config

	mu        sync.Mutex
	target    HostTarget
	cb        Callbacks
	lastW     int
	lastH     int
	lastScale float64
	closed    bool

	frame      *image.RGBA
	spare      *image.RGBA
	uploading  *image.RGBA
	first      chan struct{}
	pending    bool
	seq        uint64
	texture    *ggfx.Image
	popupClose func()
	keyText    string
	state      map[string]func(Callbacks, uint64)
}

func (v *linuxView) record(kind string, fn func(Callbacks, uint64)) {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	switch kind {
	case EventURL, EventTitle, EventLoading, EventProgress, EventNavState:
		v.state[kind] = fn
	}
	cb, g := v.cb, v.target.Generation
	v.mu.Unlock()
	fn(cb, g)
}

func (v *linuxView) BindPopupClose(fn func()) {
	v.mu.Lock()
	closed := v.closed
	if !closed {
		v.popupClose = fn
	}
	v.mu.Unlock()
	if closed && fn != nil {
		fn()
	}
}

func (v *linuxView) callbacks() (Callbacks, uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.cb, v.target.Generation
}

func (v *linuxView) SetBounds(bounds, _ image.Rectangle, scale float64) {
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	if scale <= 0 {
		scale = 1.0
	}
	v.mu.Lock()
	if v.closed || (v.lastW == w && v.lastH == h && v.lastScale == scale) {
		v.mu.Unlock()
		return
	}
	v.lastW, v.lastH, v.lastScale = w, h, scale
	v.mu.Unlock()

	_ = v.helper.send(MethodResize, IPCResize{
		ViewID: v.id,
		Width:  w,
		Height: h,
		Scale:  scale,
	})
}

func (v *linuxView) SetVisible(visible bool) {
	// The host hides an unpresentable slot. A headless view must still render
	// its first frame for the slot to become presentable.
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	visible = visible || v.texture == nil
	v.mu.Unlock()
	_ = v.helper.send(MethodSetVisible, IPCSetVisible{ViewID: v.id, Visible: visible})
}

func (v *linuxView) Reparent(target HostTarget, cb Callbacks) error {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		if cb.OnClosed != nil {
			cb.OnClosed(target.Generation)
		}
		return ErrUnavailable
	}
	v.target = target
	v.cb = cb
	var replay []func(Callbacks, uint64)
	for _, kind := range []string{EventURL, EventTitle, EventLoading, EventProgress, EventNavState} {
		if fn := v.state[kind]; fn != nil {
			replay = append(replay, fn)
		}
	}
	v.mu.Unlock()
	for _, fn := range replay {
		fn(cb, target.Generation)
	}
	if cb.OnInvalidate != nil {
		cb.OnInvalidate(target.Generation)
	}
	return nil
}

func (v *linuxView) LoadURL(rawURL string) {
	_ = v.helper.send(MethodLoadURL, IPCLoadURL{ViewID: v.id, URL: rawURL})
}

func (v *linuxView) LoadHTML(html, baseURL string) {
	_ = v.helper.send(MethodLoadHTML, IPCLoadHTML{ViewID: v.id, HTML: html, BaseURL: baseURL})
}

func (v *linuxView) Reload() { _ = v.helper.send(MethodReload, IPCViewID{ViewID: v.id}) }

func (v *linuxView) Stop() { _ = v.helper.send(MethodStop, IPCViewID{ViewID: v.id}) }

func (v *linuxView) Back() { _ = v.helper.send(MethodBack, IPCViewID{ViewID: v.id}) }

func (v *linuxView) Forward() { _ = v.helper.send(MethodForward, IPCViewID{ViewID: v.id}) }

func (v *linuxView) SetZoom(factor float64) {
	_ = v.helper.send(MethodSetZoom, IPCSetZoom{ViewID: v.id, Factor: factor})
}

func (v *linuxView) OpenDevTools() { _ = v.helper.send(MethodOpenDevTools, IPCViewID{ViewID: v.id}) }

func (v *linuxView) Focus() { _ = v.helper.send(MethodFocus, IPCViewID{ViewID: v.id}) }

func (v *linuxView) Blur() { _ = v.helper.send(MethodBlur, IPCViewID{ViewID: v.id}) }

func (v *linuxView) EvalJS(ctx context.Context, script string) (string, error) {
	v.mu.Lock()
	closed := v.closed
	v.mu.Unlock()
	if closed {
		return "", ErrUnavailable
	}
	reqID := v.helper.nextReqID.Add(1)
	ch := make(chan IPCEvalResult, 1)
	v.helper.mu.Lock()
	v.helper.evals[reqID] = evalWaiter{viewID: v.id, ch: ch}
	v.helper.mu.Unlock()

	v.mu.Lock()
	closed = v.closed
	v.mu.Unlock()
	if closed {
		v.helper.mu.Lock()
		delete(v.helper.evals, reqID)
		v.helper.mu.Unlock()
		return "", ErrUnavailable
	}

	if err := v.helper.send(MethodEvalJS, IPCEvalJS{ViewID: v.id, ReqID: reqID, Script: script}); err != nil {
		v.helper.mu.Lock()
		delete(v.helper.evals, reqID)
		v.helper.mu.Unlock()
		return "", err
	}
	select {
	case res := <-ch:
		if res.Error != "" {
			return "", errors.New(res.Error)
		}
		return res.Result, nil
	case <-ctx.Done():
		v.helper.mu.Lock()
		delete(v.helper.evals, reqID)
		v.helper.mu.Unlock()
		return "", ctx.Err()
	}
}

func (v *linuxView) Snapshot(ctx context.Context) (*image.RGBA, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-v.first:
	}
	v.mu.Lock()
	frame := v.frame
	if frame == nil {
		v.mu.Unlock()
		return nil, ErrUnavailable
	}
	out := *frame
	out.Pix = slices.Clone(frame.Pix)
	v.mu.Unlock()
	return &out, nil
}

func (v *linuxView) Texture() *ggfx.Image {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return nil
	}
	return v.texture
}

func (v *linuxView) Presentable() bool { return v.Texture() != nil }

func (v *linuxView) schedule() {
	d := v.helper.driver
	d.paintMu.Lock()
	if d.staged == nil {
		d.staged = make(map[*linuxView]struct{})
	}
	d.staged[v] = struct{}{}
	d.paintMu.Unlock()
	if cb, g := v.callbacks(); cb.OnInvalidate != nil {
		cb.OnInvalidate(g)
	}
}

// A texture returned before the post-paint drain is still referenced by
// unsubmitted draws. Keep it through the next drain before retiring it.
func (d *linuxDriver) DrainOnPaint() {
	d.paintMu.Lock()
	staged := d.staged
	d.staged = nil
	d.paintMu.Unlock()
	for _, img := range d.retired {
		d.release(img)
	}
	clear(d.retired)
	d.retired, d.retiring = d.retiring, d.retired[:0]
	for v := range staged {
		v.mu.Lock()
		frame, seq, pending, existing := v.frame, v.seq, v.pending && !v.closed, v.texture
		v.pending = false
		if pending {
			v.uploading = frame
		}
		v.mu.Unlock()
		var img *ggfx.Image
		if pending {
			img = d.upload(existing, frame)
		}
		v.mu.Lock()
		if v.uploading == frame {
			v.uploading = nil
		}
		if pending && frame != nil && frame != v.frame && v.spare == nil {
			v.spare = frame
		}
		old := v.texture
		if v.closed {
			v.texture = nil
			if img != nil && img != old {
				d.release(img)
			}
		} else if pending {
			if img != nil {
				v.texture = img
			}
			_ = v.helper.send(MethodFrameAck, IPCFrameAck{ViewID: v.id, Seq: seq})
		}
		if old != nil && old != v.texture {
			d.retiring = append(d.retiring, old)
		}
		v.mu.Unlock()
	}
}

func (v *linuxView) closeLocalWithCallbacks() (bool, Callbacks, uint64) {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return false, Callbacks{}, 0
	}
	v.closed = true
	cb, gen := v.cb, v.target.Generation
	if v.frame == nil {
		close(v.first)
	}
	v.frame = nil
	v.spare = nil
	fn := v.popupClose
	v.popupClose = nil
	v.mu.Unlock()
	v.helper.failViewEvals(v.id, "webview closed")
	v.schedule()
	if fn != nil {
		fn()
	}
	return true, cb, gen
}

func (v *linuxView) closeLocal() bool {
	closed, _, _ := v.closeLocalWithCallbacks()
	return closed
}

func (v *linuxView) Close() {
	v.helper.unregisterView(v.id)
	if v.closeLocal() {
		_ = v.helper.send(MethodCloseView, IPCViewID{ViewID: v.id})
	}
}

func (v *linuxView) input(method string, p any) bool {
	v.mu.Lock()
	ok := !v.closed && v.helper.ready.Load()
	v.mu.Unlock()
	return ok && v.helper.send(method, p) == nil
}

func (v *linuxView) SendPointer(e PointerInput) {
	v.input(MethodInputPointer, IPCInputPointer{ViewID: v.id, Kind: e.Kind.String(), X: e.X, Y: e.Y, Button: uint32(e.Button), ClickCount: uint32(max(e.ClickCount, 1)), Modifiers: linuxMods(e.Mods, e.Buttons), TimeMS: e.TimeMS})
}

func (v *linuxView) SendWheel(e WheelInput) {
	v.input(MethodInputWheel, IPCInputWheel{ViewID: v.id, X: e.X, Y: e.Y, DeltaX: e.DeltaX, DeltaY: e.DeltaY, Precise: e.Precise, Modifiers: linuxMods(e.Mods, e.Buttons), TimeMS: e.TimeMS})
}

func (v *linuxView) SendKey(e KeyInput) bool {
	key, ok := linuxKeysym(e.Key)
	if !ok {
		return false
	}
	if e.Mods.Shift {
		key = linuxShiftedKeysym(key)
	}
	kind := "up"
	if e.Pressed {
		kind = "down"
	}
	// WPE inserts printable keysyms itself. Suppress only the matching
	// text commit that follows this physical press.
	v.mu.Lock()
	v.keyText = ""
	if e.Pressed && key >= 32 && key < 127 && !e.Mods.Ctrl && !e.Mods.Alt && !e.Mods.Meta {
		v.keyText = string(rune(key))
	}
	v.mu.Unlock()
	return v.input(MethodInputKey, IPCInputKey{ViewID: v.id, Kind: kind, KeyVal: key, KeyCode: uint32(e.Key), Modifiers: linuxMods(e.Mods, 0), Repeat: e.Repeat, TimeMS: e.TimeMS})
}

func (v *linuxView) SendText(text string) {
	v.mu.Lock()
	text = strings.TrimPrefix(text, v.keyText)
	v.keyText = ""
	v.mu.Unlock()
	for _, r := range text {
		for _, kind := range []string{"down", "up"} {
			if !v.input(MethodInputKey, IPCInputKey{ViewID: v.id, Kind: kind, KeyVal: 0x01000000 | uint32(r), Unicode: r}) {
				return
			}
		}
	}
}

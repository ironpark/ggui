//go:build linux

package webview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggwd/native"
)

func init() {
	RegisterDefault(newLinuxDriver())
}

type linuxDriver struct {
	mu     sync.Mutex
	helper *linuxHelperClient
}

func newLinuxDriver() *linuxDriver {
	return &linuxDriver{}
}

func (d *linuxDriver) Available() bool {
	if native.CurrentPlatform() == native.PlatformRemote {
		return false
	}
	return wpeLibrariesAvailable()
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
	h, err := d.ensureHelper()
	if err != nil {
		return nil, err
	}
	return h.createView(cfg, target, cb)
}

func (d *linuxDriver) ensureHelper() (*linuxHelperClient, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.helper != nil && !d.helper.dead.Load() {
		return d.helper, nil
	}
	h, err := startLinuxHelperClient()
	if err != nil {
		return nil, err
	}
	d.helper = h
	return h, nil
}

type evalWaiter struct {
	ch chan IPCEvalResult
}

type snapshotWaiter struct {
	ch chan snapshotReply
}

type snapshotReply struct {
	img *image.RGBA
	err error
}

// linuxHelperClient manages the child `--webview-helper` process and its
// Unix socketpair IPC session.
type linuxHelperClient struct {
	cmd  *exec.Cmd
	conn *ipcConn
	dead atomic.Bool

	nextViewID atomic.Uint64
	nextReqID  atomic.Uint64

	mu        sync.RWMutex
	views     map[uint64]*linuxView
	evals     map[uint64]evalWaiter
	snapshots map[uint64]snapshotWaiter
}

func startLinuxHelperClient() (*linuxHelperClient, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("webview/linux: os.Executable: %w", err)
	}
	parentConn, childFile, err := newUnixSocketPair()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(exe, "--webview-helper")
	cmd.ExtraFiles = []*os.File{childFile}
	cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%d", HelperFDEnv, DefaultHelperFD))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		_ = childFile.Close()
		_ = parentConn.Close()
		return nil, fmt.Errorf("webview/linux: start helper: %w", err)
	}
	// Parent closes its copy of the child socket end immediately after fork/exec.
	_ = childFile.Close()

	client := &linuxHelperClient{
		cmd:       cmd,
		conn:      parentConn,
		views:     make(map[uint64]*linuxView),
		evals:     make(map[uint64]evalWaiter),
		snapshots: make(map[uint64]snapshotWaiter),
	}

	// Negotiate GPU DRM render node + formats/modifiers (or SHM fallback).
	gpuMsg := IPCInitGPU{Available: false, PreferSHM: true}
	if imp := activeDMABufImporter(); imp != nil {
		if info := imp.DRMInfo(); hasUsableDMABufModifiers(info) {
			gpuMsg = IPCInitGPU{
				Available:   true,
				RenderNode:  info.RenderNode,
				RenderMajor: info.RenderMajor,
				RenderMinor: info.RenderMinor,
				Formats:     slices.Clone(info.Formats),
				Modifiers:   info.Modifiers,
				PreferSHM:   false,
			}
		}
	}
	if err := client.send(MethodInitGPU, gpuMsg); err != nil {
		_ = parentConn.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, err
	}

	go client.readLoop()
	go func() {
		_ = cmd.Wait()
	}()
	return client, nil
}

func (c *linuxHelperClient) send(method string, params any) error {
	if c.dead.Load() {
		return ErrUnavailable
	}
	msg, err := makeIPCMessage(method, 0, params)
	if err != nil {
		return err
	}
	return c.conn.Send(msg, nil)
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
		DisableWebRTC:       cfg.DisableWebRTC,
		AllowFileURLs:       cfg.AllowFileURLs,
		UserAgent:           cfg.UserAgent,
		DevTools:            cfg.DevTools,
		CustomSchemes:       schemes,
		HasNavCheck:         cfg.CheckNavigate != nil,
	}
	if err := c.send(MethodCreateView, req); err != nil {
		c.unregisterView(viewID)
		v.closeLocal()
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
		shm:    newSHMSurface(),
	}
	if imp := activeDMABufImporter(); imp != nil && hasUsableDMABufModifiers(imp.DRMInfo()) {
		v.dmabuf = newBufferCache(imp, func(bufferID, gen uint64) {
			_ = c.send(MethodReleaseBuffer, IPCReleaseBuffer{
				ViewID:   viewID,
				BufferID: bufferID,
				Gen:      gen,
			})
		})
	}
	c.mu.Lock()
	c.views[viewID] = v
	c.mu.Unlock()
	return v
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
	defer c.onDisconnect()
	for {
		msg, fds, err := c.conn.Recv()
		if err != nil {
			return
		}
		c.dispatchEvent(msg, fds)
	}
}

func (c *linuxHelperClient) onDisconnect() {
	if c.dead.Swap(true) {
		return
	}
	_ = c.conn.Close()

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
	for id, w := range c.snapshots {
		delete(c.snapshots, id)
		w.ch <- snapshotReply{err: errors.New("webview helper disconnected")}
	}
	c.mu.Unlock()

	for _, v := range views {
		cb, gen := v.callbacks()
		v.closeLocal()
		if cb.OnClosed != nil {
			cb.OnClosed(gen)
		}
	}
}

func (c *linuxHelperClient) dispatchEvent(msg IPCMessage, fds []int) {
	switch msg.Method {
	case EventFrameDMABuf:
		p, err := decodeIPCParams[IPCFrameDMABuf](msg)
		if err != nil {
			closeFDs(fds)
			return
		}
		v := c.getView(p.ViewID)
		if v == nil || v.dmabuf == nil {
			closeFDs(fds)
			return
		}
		desc := DMABufDesc{
			Width:      p.Width,
			Height:     p.Height,
			FourCC:     p.FourCC,
			SyncFileFD: -1,
			Planes:     make([]DMABufPlane, len(p.Planes)),
		}
		for i, pm := range p.Planes {
			desc.Planes[i] = DMABufPlane{
				FD:       fds[i],
				Stride:   pm.Stride,
				Offset:   pm.Offset,
				Modifier: pm.Modifier,
			}
		}
		if p.HasSyncFile {
			desc.SyncFileFD = fds[len(p.Planes)]
		}
		if _, err := v.dmabuf.Present(p.BufferID, p.Gen, desc); err != nil {
			// bufferCache closed desc's FDs; release helper buffer so producer doesn't stall.
			_ = c.send(MethodReleaseBuffer, IPCReleaseBuffer{
				ViewID:   p.ViewID,
				BufferID: p.BufferID,
				Gen:      p.Gen,
			})
		} else {
			v.lastFrameSHM.Store(false)
		}

	case EventFrameSHM:
		p, err := decodeIPCParams[IPCFrameSHM](msg)
		if err != nil {
			closeFDs(fds)
			return
		}
		v := c.getView(p.ViewID)
		if v == nil {
			closeFDs(fds)
			return
		}
		// UploadFD always closes fds[0].
		if _, err := v.shm.UploadFD(fds[0], p.Width, p.Height, p.Stride, p.Format, p.SHMSize); err == nil {
			v.lastFrameSHM.Store(true)
		}
		// CPU copy is complete; immediately return SHM buffer slot to helper.
		_ = c.send(MethodReleaseBuffer, IPCReleaseBuffer{
			ViewID:   p.ViewID,
			BufferID: p.BufferID,
			Gen:      p.Gen,
		})

	case EventURL:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCURL](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnURL != nil {
					cb.OnURL(gen, p.URL)
				}
			}
		}

	case EventTitle:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCTitle](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnTitle != nil {
					cb.OnTitle(gen, p.Title)
				}
			}
		}

	case EventLoading:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCLoading](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnLoading != nil {
					cb.OnLoading(gen, p.Loading)
				}
			}
		}

	case EventProgress:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCProgress](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnProgress != nil {
					cb.OnProgress(gen, p.Progress)
				}
			}
		}

	case EventNavState:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCNavState](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnNavState != nil {
					cb.OnNavState(gen, p.CanBack, p.CanFwd)
				}
			}
		}

	case EventError:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCError](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnError != nil {
					cb.OnError(gen, p.Message)
				}
			}
		}

	case EventFocus:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnFocus != nil {
					cb.OnFocus(gen)
				}
			}
		}

	case EventBlur:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				if cb, gen := v.callbacks(); cb.OnBlur != nil {
					cb.OnBlur(gen)
				}
			}
		}

	case EventPopup:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCPopup](msg); err == nil {
			if parent := c.getView(p.ViewID); parent != nil {
				cb, gen := parent.callbacks()
				child := c.registerView(p.ChildViewID, parent.cfg, parent.target, Callbacks{})
				if cb.OnPopup != nil {
					cb.OnPopup(gen, child, p.URL)
				} else {
					child.Close()
				}
			}
		}

	case EventClosed:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCViewID](msg); err == nil {
			if v := c.getView(p.ViewID); v != nil {
				cb, gen := v.callbacks()
				c.unregisterView(p.ViewID)
				v.closeLocal()
				if cb.OnClosed != nil {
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

	case EventSnapshotResult:
		p, err := decodeIPCParams[IPCSnapshotResult](msg)
		if err != nil {
			closeFDs(fds)
			return
		}
		var reply snapshotReply
		if p.Error != "" {
			closeFDs(fds)
			reply.err = errors.New(p.Error)
		} else if len(fds) == 1 {
			reply.img, reply.err = readSHMFDToRGBA(fds[0], p.Width, p.Height, p.Stride, p.Format, p.SHMSize)
		} else {
			closeFDs(fds)
			reply.err = errors.New("webview/linux: snapshot missing shm fd")
		}
		c.mu.Lock()
		w, ok := c.snapshots[p.ReqID]
		delete(c.snapshots, p.ReqID)
		c.mu.Unlock()
		if ok {
			w.ch <- reply
		}

	case EventSchemeRequest:
		closeFDs(fds)
		if p, err := decodeIPCParams[IPCSchemeRequest](msg); err == nil {
			go c.serveSchemeRequest(p)
		}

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
		_ = c.send(MethodSchemeResponse, IPCSchemeResponse{ReqID: p.ReqID, Error: "view closed"})
		return
	}
	u, err := url.Parse(p.URL)
	if err != nil {
		_ = c.send(MethodSchemeResponse, IPCSchemeResponse{ReqID: p.ReqID, Error: err.Error()})
		return
	}
	var handler http.Handler
	for scheme, h := range v.cfg.CustomSchemes {
		if h != nil && (scheme == u.Scheme || scheme == u.Scheme+":") {
			handler = h
			break
		}
	}
	if handler == nil {
		_ = c.send(MethodSchemeResponse, IPCSchemeResponse{ReqID: p.ReqID, Status: http.StatusNotFound, Error: "scheme not registered"})
		return
	}
	req, err := http.NewRequest(p.Method, p.URL, bytes.NewReader(p.Body))
	if err != nil {
		_ = c.send(MethodSchemeResponse, IPCSchemeResponse{ReqID: p.ReqID, Error: err.Error()})
		return
	}
	for k, vals := range p.Headers {
		for _, val := range vals {
			req.Header.Add(k, val)
		}
	}
	rec := newSchemeResponseRecorder()
	handler.ServeHTTP(rec, req)
	_ = c.send(MethodSchemeResponse, IPCSchemeResponse{
		ReqID:   p.ReqID,
		Status:  rec.status,
		Headers: rec.header,
		Body:    rec.body.Bytes(),
	})
}

func (c *linuxHelperClient) serveNavCheck(p IPCNavCheck) {
	allow := true
	if v := c.getView(p.ViewID); v != nil && v.cfg.CheckNavigate != nil {
		allow = v.cfg.CheckNavigate(NavigationRequest{
			URL:              p.URL,
			IsMainFrame:      p.IsMainFrame,
			IsExternalScheme: p.IsExternalScheme,
			IsPopup:          p.IsPopup,
		})
	}
	_ = c.send(MethodNavCheckResponse, IPCNavCheckResponse{ReqID: p.ReqID, Allow: allow})
}

type schemeResponseRecorder struct {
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

func (r *schemeResponseRecorder) Header() http.Header         { return r.header }
func (r *schemeResponseRecorder) WriteHeader(statusCode int)  { r.status = statusCode }
func (r *schemeResponseRecorder) Write(b []byte) (int, error) { return r.body.Write(b) }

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

	dmabuf       *bufferCache
	shm          *shmSurface
	lastFrameSHM atomic.Bool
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
	_ = v.helper.send(MethodSetVisible, IPCSetVisible{ViewID: v.id, Visible: visible})
}

func (v *linuxView) Reparent(target HostTarget, cb Callbacks) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("webview/linux: view closed")
	}
	v.target = target
	v.cb = cb
	return nil
}

func (v *linuxView) LoadURL(rawURL string) {
	_ = v.helper.send(MethodLoadURL, IPCLoadURL{ViewID: v.id, URL: rawURL})
}

func (v *linuxView) LoadHTML(html, baseURL string) {
	_ = v.helper.send(MethodLoadHTML, IPCLoadHTML{ViewID: v.id, HTML: html, BaseURL: baseURL})
}

func (v *linuxView) Reload()  { _ = v.helper.send(MethodReload, IPCViewID{ViewID: v.id}) }
func (v *linuxView) Stop()    { _ = v.helper.send(MethodStop, IPCViewID{ViewID: v.id}) }
func (v *linuxView) Back()    { _ = v.helper.send(MethodBack, IPCViewID{ViewID: v.id}) }
func (v *linuxView) Forward() { _ = v.helper.send(MethodForward, IPCViewID{ViewID: v.id}) }
func (v *linuxView) SetZoom(factor float64) {
	_ = v.helper.send(MethodSetZoom, IPCSetZoom{ViewID: v.id, Factor: factor})
}
func (v *linuxView) OpenDevTools() { _ = v.helper.send(MethodOpenDevTools, IPCViewID{ViewID: v.id}) }
func (v *linuxView) Focus()        { _ = v.helper.send(MethodFocus, IPCViewID{ViewID: v.id}) }
func (v *linuxView) Blur()         { _ = v.helper.send(MethodBlur, IPCViewID{ViewID: v.id}) }

func (v *linuxView) EvalJS(ctx context.Context, script string) (string, error) {
	reqID := v.helper.nextReqID.Add(1)
	ch := make(chan IPCEvalResult, 1)
	v.helper.mu.Lock()
	v.helper.evals[reqID] = evalWaiter{ch: ch}
	v.helper.mu.Unlock()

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
	if snap := v.shm.SnapshotRGBA(); snap != nil {
		return snap, nil
	}
	reqID := v.helper.nextReqID.Add(1)
	ch := make(chan snapshotReply, 1)
	v.helper.mu.Lock()
	v.helper.snapshots[reqID] = snapshotWaiter{ch: ch}
	v.helper.mu.Unlock()

	if err := v.helper.send(MethodSnapshot, IPCSnapshot{ViewID: v.id, ReqID: reqID}); err != nil {
		v.helper.mu.Lock()
		delete(v.helper.snapshots, reqID)
		v.helper.mu.Unlock()
		return nil, err
	}
	select {
	case rep := <-ch:
		return rep.img, rep.err
	case <-ctx.Done():
		v.helper.mu.Lock()
		delete(v.helper.snapshots, reqID)
		v.helper.mu.Unlock()
		return nil, ctx.Err()
	}
}

func (v *linuxView) Texture() *ggfx.Image {
	if v.lastFrameSHM.Load() {
		if img := v.shm.Current(); img != nil {
			return img
		}
	}
	if v.dmabuf != nil {
		if img := v.dmabuf.Current(); img != nil {
			return img
		}
	}
	return v.shm.Current()
}

func (v *linuxView) closeLocal() {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	v.closed = true
	v.mu.Unlock()

	if v.dmabuf != nil {
		v.dmabuf.Close()
	}
	if v.shm != nil {
		v.shm.Close()
	}
}

func (v *linuxView) Close() {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	v.mu.Unlock()

	v.helper.unregisterView(v.id)
	_ = v.helper.send(MethodCloseView, IPCViewID{ViewID: v.id})
	v.closeLocal()
}

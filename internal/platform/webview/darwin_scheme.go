//go:build darwin && !ios

package webview

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

// darwinSchemeSet is the custom-scheme handlers of one WKWebViewConfiguration,
// shared by the view made with it and by every popup WebKit opens from it
// (a popup's configuration carries its opener's handlers). It is counted so
// that the handlers stay served until the last of those views closes.
type darwinSchemeSet struct {
	mu       sync.Mutex
	handlers []*darwinSchemeHandler
	refs     int
}

func newDarwinSchemeSet(handlers []*darwinSchemeHandler) *darwinSchemeSet {
	return &darwinSchemeSet{handlers: handlers, refs: 1}
}

// retain adds a view to the set's users and returns the set.
func (s *darwinSchemeSet) retain() *darwinSchemeSet {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	s.refs++
	s.mu.Unlock()
	return s
}

// release drops a view from the set's users and closes the handlers once
// none is left.
func (s *darwinSchemeSet) release() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.refs--
	if s.refs > 0 {
		s.mu.Unlock()
		return
	}
	hs := s.handlers
	s.handlers = nil
	s.mu.Unlock()
	for _, h := range hs {
		h.close()
	}
}

// darwinSchemeHandler bridges a Go http.Handler to WKURLSchemeHandler safely off
// the main thread while honoring stopURLSchemeTask cancellation.
type darwinSchemeHandler struct {
	handler http.Handler
	obj     objc.ID

	mu     sync.Mutex
	closed bool
	tasks  map[objc.ID]context.CancelFunc
}

func newDarwinSchemeHandler(h http.Handler) *darwinSchemeHandler {
	obj := objc.ID(clsGguiSchemeHdlr).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	sh := &darwinSchemeHandler{
		handler: h,
		obj:     obj,
		tasks:   make(map[objc.ID]context.CancelFunc),
	}
	darwinRegMu.Lock()
	schemeHandlers[obj] = sh
	darwinRegMu.Unlock()
	return sh
}

func (sh *darwinSchemeHandler) close() {
	sh.mu.Lock()
	if sh.closed {
		sh.mu.Unlock()
		return
	}
	sh.closed = true
	cancels := make([]context.CancelFunc, 0, len(sh.tasks))
	for _, cancel := range sh.tasks {
		cancels = append(cancels, cancel)
	}
	clear(sh.tasks)
	obj := sh.obj
	sh.obj = 0
	sh.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
	darwinRegMu.Lock()
	delete(schemeHandlers, obj)
	darwinRegMu.Unlock()
	if obj != 0 {
		obj.Send(cocoa.SelRelease)
	}
}

// failSchemeTask ends task with an error. WebKit throws if a task it already
// stopped is answered, so only a task still active may be failed.
func failSchemeTask(task objc.ID, msg string) {
	if task == 0 {
		return
	}
	r := loadDarwinRuntime()
	info := r.clsNSDictionary.Send(selDictionaryWithObjectForKey, cocoa.String(msg), cocoa.String("NSLocalizedDescription"))
	nsErr := r.clsNSError.Send(selErrorWithDomainCodeUserInfo, cocoa.String("ggui.webview.scheme"), int64(-1), info)
	task.Send(selDidFailWithError, nsErr)
}

// startTask runs on the main thread, from webView:startURLSchemeTask:.
func (sh *darwinSchemeHandler) startTask(task objc.ID) {
	if task == 0 {
		return
	}
	nsReq := task.Send(selRequest)
	if nsReq == 0 {
		failSchemeTask(task, "custom scheme request is missing")
		return
	}
	nsURL := nsReq.Send(selURL)
	if nsURL == 0 {
		failSchemeTask(task, "custom scheme request has no URL")
		return
	}
	rawURL := cocoa.GoString(nsURL.Send(selAbsoluteString))
	method := cocoa.GoString(nsReq.Send(selHTTPMethod))
	if method == "" {
		method = http.MethodGet
	}
	bodyBytes := goBytesFromNSData(nsReq.Send(selHTTPBody))

	hdr := make(http.Header)
	if fields := nsReq.Send(selAllHTTPHeaderFields); fields != 0 {
		keys := fields.Send(selAllKeys)
		for k := range cocoa.Objects(keys) {
			ks := cocoa.GoString(k)
			vs := cocoa.GoString(fields.Send(selObjectForKey, k))
			if ks != "" {
				hdr.Add(ks, vs)
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	sh.mu.Lock()
	if sh.closed {
		sh.mu.Unlock()
		cancel()
		failSchemeTask(task, "custom scheme handler is closed")
		return
	}
	sh.tasks[task] = cancel
	sh.mu.Unlock()

	// Retain task and nsURL until the completion callback finishes on the main thread.
	task.Send(cocoa.SelRetain)
	nsURL.Send(cocoa.SelRetain)
	releaseRefs := func() {
		nsURL.Send(cocoa.SelRelease)
		task.Send(cocoa.SelRelease)
	}

	go func() {
		defer cancel()
		rw := &schemeResponseWriter{header: make(http.Header)}
		var serveErr error

		u, parseErr := url.Parse(rawURL)
		if parseErr != nil {
			serveErr = parseErr
		} else {
			req := (&http.Request{
				Method:        method,
				URL:           u,
				Proto:         "HTTP/1.1",
				ProtoMajor:    1,
				ProtoMinor:    1,
				Header:        hdr,
				Body:          io.NopCloser(bytes.NewReader(bodyBytes)),
				ContentLength: int64(len(bodyBytes)),
				Host:          u.Host,
				RequestURI:    u.RequestURI(),
			}).WithContext(ctx)
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						serveErr = fmt.Errorf("custom scheme handler panic: %v", rec)
					}
				}()
				sh.handler.ServeHTTP(rw, req)
			}()
		}
		status, respHdr, body := rw.result()

		postMain(func() {
			defer releaseRefs()
			sh.mu.Lock()
			_, active := sh.tasks[task]
			delete(sh.tasks, task)
			sh.mu.Unlock()
			if !active {
				return // stopped by WebKit, or the handler closed: not to be answered
			}
			if serveErr != nil {
				failSchemeTask(task, serveErr.Error())
				return
			}
			r := loadDarwinRuntime()
			var keys, vals []objc.ID
			for k, vs := range respHdr {
				if len(vs) == 0 {
					continue
				}
				keys = append(keys, cocoa.String(k))
				vals = append(vals, cocoa.String(strings.Join(vs, ", ")))
			}
			var headerDict objc.ID
			if len(keys) > 0 {
				headerDict = r.clsNSDictionary.Send(
					selDictionaryWithObjectsForKeys,
					unsafe.Pointer(&vals[0]),
					unsafe.Pointer(&keys[0]),
					uint(len(keys)),
				)
				runtime.KeepAlive(keys)
				runtime.KeepAlive(vals)
			}
			resp := r.clsNSHTTPURLResponse.Send(cocoa.SelAlloc).Send(
				selInitHTTPResponse,
				nsURL,
				int64(status),
				cocoa.String("HTTP/1.1"),
				headerDict,
			)
			if resp == 0 {
				failSchemeTask(task, fmt.Sprintf("custom scheme handler: cannot build a response with status %d", status))
				return
			}
			task.Send(selDidReceiveResponse, resp)
			resp.Send(cocoa.SelRelease)
			if len(body) > 0 {
				task.Send(selDidReceiveData, nsDataFromBytes(body))
			}
			task.Send(selDidFinish)
		}, releaseRefs)
	}()
}

func (sh *darwinSchemeHandler) stopTask(task objc.ID) {
	sh.mu.Lock()
	cancel, ok := sh.tasks[task]
	delete(sh.tasks, task)
	sh.mu.Unlock()
	if ok && cancel != nil {
		cancel()
	}
}

// schemeResponseWriter buffers a custom-scheme response with net/http's
// rules: the first WriteHeader (or Write) fixes the status and the header,
// and later changes to either are ignored.
type schemeResponseWriter struct {
	header http.Header
	sent   http.Header
	buf    bytes.Buffer
	status int
}

func (w *schemeResponseWriter) Header() http.Header { return w.header }

func (w *schemeResponseWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	if code < 100 || code > 999 {
		code = http.StatusInternalServerError
	}
	w.status = code
	w.sent = w.header.Clone()
}

func (w *schemeResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.buf.Write(p)
}

// result returns what the handler wrote: a handler that wrote nothing
// answers 200 with an empty body, and a body without a Content-Type gets the
// one http.DetectContentType sniffs, as net/http's server would.
func (w *schemeResponseWriter) result() (int, http.Header, []byte) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	body := w.buf.Bytes()
	if len(body) > 0 && w.sent.Get("Content-Type") == "" {
		if _, set := w.sent["Content-Type"]; !set {
			w.sent.Set("Content-Type", http.DetectContentType(body))
		}
	}
	return w.status, w.sent, body
}

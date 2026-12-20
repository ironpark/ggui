//go:build darwin && !ios

package webview

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

// buildNSHTTPCookieOnMain constructs an autoreleased NSHTTPCookie from c on the
// AppKit main thread, returning 0 if c lacks required fields or WebKit rejects
// its properties.
func buildNSHTTPCookieOnMain(r *darwinRuntime, c Cookie) objc.ID {
	if r == nil || r.clsNSHTTPCookie == 0 || r.clsNSDictionary == 0 {
		return 0
	}
	name := strings.TrimSpace(c.Name)
	domain := strings.TrimSpace(c.Domain)
	if name == "" || domain == "" {
		return 0
	}
	path := c.Path
	if path == "" {
		path = "/"
	}

	keys := make([]objc.ID, 0, 8)
	vals := make([]objc.ID, 0, 8)
	add := func(k string, v objc.ID) {
		if v == 0 {
			return
		}
		keys = append(keys, cocoa.String(k))
		vals = append(vals, v)
	}

	add("Name", cocoa.String(name))
	add("Value", cocoa.String(c.Value))
	add("Domain", cocoa.String(domain))
	add("Path", cocoa.String(path))
	if !c.Expires.IsZero() && r.clsNSDate != 0 {
		secs := float64(c.Expires.UnixNano()) / 1e9
		if dt := r.clsNSDate.Send(selDateWithTimeIntervalSince1970, secs); dt != 0 {
			add("Expires", dt)
		}
	}
	if c.Secure {
		add("Secure", cocoa.String("TRUE"))
	}
	if c.HTTPOnly {
		add("HttpOnly", cocoa.String("TRUE"))
	}
	switch c.SameSite {
	case CookieSameSiteLax:
		add("SameSite", cocoa.String("Lax"))
	case CookieSameSiteStrict:
		add("SameSite", cocoa.String("Strict"))
	}

	dict := r.clsNSDictionary.Send(
		selDictionaryWithObjectsForKeys,
		unsafe.Pointer(&vals[0]),
		unsafe.Pointer(&keys[0]),
		uint(len(keys)),
	)
	if dict == 0 {
		return 0
	}
	return r.clsNSHTTPCookie.Send(selCookieWithProperties, dict)
}

func buildNSHTTPCookiesOnMain(r *darwinRuntime, cookies []Cookie) []objc.ID {
	out := make([]objc.ID, 0, len(cookies))
	for _, c := range cookies {
		if id := buildNSHTTPCookieOnMain(r, c); id != 0 {
			out = append(out, id)
		}
	}
	return out
}

func (v *darwinView) cookieStoreOnMain() objc.ID {
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return 0
	}
	ds := v.store.store
	v.mu.Unlock()
	if ds == 0 {
		return 0
	}
	return ds.Send(selHTTPCookieStore)
}

// setCookiesOnMain installs nsCookies into cookieStore and invokes done once
// all asynchronous WebKit cookie-store writes have completed.
func setCookiesOnMain(cookieStore objc.ID, nsCookies []objc.ID, done func()) {
	if cookieStore == 0 || len(nsCookies) == 0 {
		done()
		return
	}
	// macOS 26+ provides a single batched IPC call.
	if objc.Send[bool](cookieStore, selRespondsToSelector, selSetCookiesCompletion) {
		arr := cocoa.Array(nsCookies)
		blk := objc.NewBlock(func(_ objc.Block) {
			done()
		})
		cookieStore.Send(selSetCookiesCompletion, arr, blk)
		blk.Release()
		return
	}

	var remaining atomic.Int64
	remaining.Store(int64(len(nsCookies)))
	for _, ck := range nsCookies {
		blk := objc.NewBlock(func(_ objc.Block) {
			if remaining.Add(-1) == 0 {
				done()
			}
		})
		cookieStore.Send(selSetCookieCompletion, ck, blk)
		blk.Release()
	}
}

// installInitialCookiesOnMain stages cfg.InitialCookies into the view's
// WKHTTPCookieStore before the initial navigation starts so the very first
// HTTP request carries them.
func (v *darwinView) installInitialCookiesOnMain(cookies []Cookie) {
	cookieStore := v.cookieStoreOnMain()
	if cookieStore == 0 {
		return
	}
	nsCookies := buildNSHTTPCookiesOnMain(v.rt, cookies)
	if len(nsCookies) == 0 {
		return
	}
	v.mu.Lock()
	if v.closed {
		v.mu.Unlock()
		return
	}
	v.cookiesPending = true
	v.mu.Unlock()

	setCookiesOnMain(cookieStore, nsCookies, func() {
		v.onInitialCookiesReady()
	})
}

func (v *darwinView) onInitialCookiesReady() {
	v.mu.Lock()
	v.cookiesPending = false
	queued := v.takeReadyQueuedLoadLocked()
	v.mu.Unlock()
	v.dispatchQueuedLoadOnMain(queued)
}

// SetCookies implements CookieView, installing cookies directly into the
// view's WKHTTPCookieStore (including HttpOnly cookies).
func (v *darwinView) SetCookies(ctx context.Context, cookies []Cookie) error {
	if isMainThread() {
		return errOnMainThread
	}
	if len(cookies) == 0 {
		if v.isClosed() {
			return errViewClosed
		}
		return nil
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()

	ch := make(chan error, 1)
	err := callOnMainCtx(ctx, func() {
		if v.isClosed() {
			ch <- errViewClosed
			return
		}
		cookieStore := v.cookieStoreOnMain()
		if cookieStore == 0 {
			ch <- errors.New("webview: WKHTTPCookieStore unavailable")
			return
		}
		nsCookies := buildNSHTTPCookiesOnMain(v.rt, cookies)
		if len(nsCookies) == 0 {
			ch <- nil
			return
		}
		setCookiesOnMain(cookieStore, nsCookies, func() {
			ch <- nil
		})
	})
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		return err
	}
}

// DeleteAllCookies implements CookieView, deleting every cookie currently
// stored in the view's WKHTTPCookieStore.
func (v *darwinView) DeleteAllCookies(ctx context.Context) error {
	if isMainThread() {
		return errOnMainThread
	}
	ctx, cancel := withMainWait(ctx)
	defer cancel()

	ch := make(chan error, 1)
	err := callOnMainCtx(ctx, func() {
		if v.isClosed() {
			ch <- errViewClosed
			return
		}
		cookieStore := v.cookieStoreOnMain()
		if cookieStore == 0 {
			ch <- errors.New("webview: WKHTTPCookieStore unavailable")
			return
		}
		getBlk := objc.NewBlock(func(_ objc.Block, arr objc.ID) {
			if arr == 0 {
				ch <- nil
				return
			}
			n := objc.Send[uint](arr, selArrayCount)
			if n == 0 {
				ch <- nil
				return
			}
			var remaining atomic.Int64
			remaining.Store(int64(n))
			for i := range n {
				ck := arr.Send(selArrayObjectAtIndex, i)
				delBlk := objc.NewBlock(func(_ objc.Block) {
					if remaining.Add(-1) == 0 {
						ch <- nil
					}
				})
				cookieStore.Send(selDeleteCookieCompletion, ck, delBlk)
				delBlk.Release()
			}
		})
		cookieStore.Send(selGetAllCookies, getBlk)
		getBlk.Release()
	})
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		return err
	}
}

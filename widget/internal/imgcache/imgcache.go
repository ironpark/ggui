// Package imgcache keeps the images an app loads off its UI thread: each
// loaded once however many widgets show it, decoded, scaled and turned
// into RGBA pixels on a goroutine, uploaded on the UI thread, and kept
// while nothing shows it only within a budget of bytes under S3-FIFO
// scan-resistant eviction.
//
// It is generic in the texture an image is uploaded to, so that it can be
// tested and measured with no GPU behind it.
package imgcache

import (
	"context"
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/ironpark/ggui/internal/pixelconv"
	"github.com/ironpark/ggui/wcache"
	"golang.org/x/image/draw"
)

// Status is where an entry's image is: loading, ready to show, or failed.
type Status uint8

const (
	Pending Status = iota
	Ready
	Failed
)

// Key is what an entry is decoded for: a source, and the box of pixels it
// is scaled to.
//
// Without Cover the image is shrunk, keeping its aspect ratio, until it
// fits inside W×H, and a side of 0 sets no limit. With Cover it is shrunk
// only as far as it still covers W×H, and a side of 0 asks for nothing.
// An image already within the box keeps its size: it is never enlarged.
type Key struct {
	Src   string
	W, H  int
	Cover bool
}

// Max is the Key of src no larger than side pixels on its larger side, 0
// for its full size.
func Max(src string, side int) Key { return Key{Src: src, W: side, H: side} }

// Loader produces the image for src. It runs on a goroutine of its own and
// should give up when ctx is cancelled.
type Loader func(ctx context.Context, src string) (image.Image, error)

// Keeper is an image a Loader returns that has something for the cache to
// keep with its entry, for what the entry's holders do besides showing it:
// an animated image is one, keeping its file for the frames after its
// first.
type Keeper interface {
	image.Image
	// Keep returns the image the cache scales and uploads, what it keeps
	// with the entry after that, and what keeping it costs in bytes,
	// which counts as the entry's with its texture's. The cache lets go
	// of the image once it is uploaded.
	Keep() (still image.Image, kept any, bytes int64)
}

// Waiter is a holder waiting for an entry to load: how to reach its UI
// thread, and what to tell it there.
type Waiter struct {
	Post   func(func())
	Notify func()
}

// readySnap is an immutable snapshot published atomically once an Entry
// becomes Ready. While a Handle holds a reference (refs > 0), the entry cannot
// be evicted or freed, so Handle.Get and Handle.Source read readySnap without
// acquiring Cache.mu.
type readySnap[T any] struct {
	tex    T
	kept   any
	source image.Point
}

// Entry is one image in the cache, from the moment it is asked for.
type Entry[T any] struct {
	key       Key
	status    Status
	decoded   image.Image // handed over by the loader, until it is uploaded
	source    image.Point // the loaded image's size, before it was scaled
	kept      any         // what the loaded image had to keep
	keptBytes int64       // and what keeping it costs
	tex       T
	ready     atomic.Pointer[readySnap[T]]
	err       error
	bytes     int64
	refs      int
	cancel    context.CancelFunc
	waiters   []Waiter
	idle      bool
	uploading bool // upload is running on a UI thread
	dead      bool // evicted or abandoned; a holder must ask again

	// shared is what Handle.Shared made for the entry's holders, and
	// closeShared what lets go of it once the last of them has.
	shared      any
	closeShared func()
}

// Cache holds images by Key, with those nothing holds kept within a byte
// budget under S3-FIFO eviction backed by wcache.
type Cache[T any] struct {
	mu      sync.Mutex
	limit   int64
	idleSum int64 // bytes of the idle entries, mirrors store.Bytes()
	store   *wcache.Cache[Key, *Entry[T]]
	entries map[Key]*Entry[T]
	bySrc   map[string][]*Entry[T] // secondary index for O(1) AcquireReady lookups
	evicted []T                    // victims collected under mu, freed outside mu
	upload  func(image.Image) (T, int64)
	free    func(T)
	sem     chan struct{} // bounds concurrent decode/scale goroutines
}

// New returns a cache that keeps up to limit bytes of images nothing
// holds. upload turns a decoded image into a texture on the UI thread and
// says how many bytes it costs; the image it is given is always an
// *image.RGBA holding exactly its own pixels, so that it has only to copy
// them. free lets go of a texture the cache drops.
func New[T any](limit int64, upload func(image.Image) (T, int64), free func(T)) *Cache[T] {
	c := &Cache[T]{
		limit:   max(limit, 0),
		entries: map[Key]*Entry[T]{},
		bySrc:   map[string][]*Entry[T]{},
		upload:  upload,
		free:    free,
		sem:     make(chan struct{}, max(runtime.GOMAXPROCS(0), 4)),
	}
	c.store = wcache.New(wcache.Config[Key, *Entry[T]]{
		CountPinnedInBudget: false,
		OnEvict: func(_ Key, e *Entry[T]) {
			if e.dead {
				return
			}
			e.dead = true
			e.idle = false
			c.forget(e)
			if e.status == Ready {
				c.evicted = append(c.evicted, e.tex)
				var zero T
				e.tex = zero
			}
		},
	})
	return c
}

// SetLimit changes the budget, dropping what no longer fits.
func (c *Cache[T]) SetLimit(bytes int64) {
	c.mu.Lock()
	c.limit = max(bytes, 0)
	victims := c.evictLocked()
	c.mu.Unlock()
	c.freeAll(victims)
}

// Has reports whether the cache has an entry for k.
func (c *Cache[T]) Has(k Key) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.entries[k]
	return ok
}

// Len is the count of entries, held or idle.
func (c *Cache[T]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// acquire returns the entry for k with one more holder, starting its load
// when there is none.
func (c *Cache[T]) acquire(k Key, load Loader, w Waiter) *Entry[T] {
	c.mu.Lock()
	e := c.entries[k]
	if e == nil {
		ctx, cancel := context.WithCancel(context.Background())
		e = &Entry[T]{key: k, status: Pending, cancel: cancel}
		c.entries[k] = e
		c.bySrc[k.Src] = append(c.bySrc[k.Src], e)
		c.store.PutPinned(k, e, 0, 0)
		go c.run(ctx, e, load)
	} else {
		e.idle = false
		c.store.Pin(k)
		c.idleSum = c.store.Bytes()
	}
	e.refs++
	if e.status == Pending && e.decoded == nil && w.Post != nil {
		e.waiters = append(e.waiters, w)
	}
	decoded := e.decoded != nil
	c.mu.Unlock()
	if decoded { // loaded while nothing waited on its UI thread
		c.uploadEntry(e, w)
	}
	return e
}

// forget takes e out of the cache's secondary lookup maps.
func (c *Cache[T]) forget(e *Entry[T]) {
	delete(c.entries, e.key)
	list := c.bySrc[e.key.Src]
	for i, o := range list {
		if o == e {
			last := len(list) - 1
			list[i] = list[last]
			list[last] = nil
			list = list[:last]
			if len(list) == 0 {
				delete(c.bySrc, e.key.Src)
			} else {
				c.bySrc[e.key.Src] = list
			}
			break
		}
	}
}

// release drops one holder. An entry nothing holds is cancelled while it
// loads, forgotten when it failed and kept, within the budget, when it is
// ready.
func (c *Cache[T]) release(e *Entry[T]) {
	c.mu.Lock()
	e.refs--
	var victims []T
	var closeShared func()
	if e.refs <= 0 {
		closeShared, e.shared, e.closeShared = e.closeShared, nil, nil
	}
	if e.refs > 0 {
		if !e.dead {
			c.store.Unpin(e.key)
		}
	} else if !e.dead {
		e.refs = 0
		if e.status == Ready {
			e.idle = true
			c.store.Unpin(e.key)
			victims = c.evictLocked()
		} else {
			e.dead = true
			e.decoded = nil
			e.waiters = nil
			e.cancel()
			c.forget(e)
			c.store.Delete(e.key)
			c.idleSum = c.store.Bytes()
		}
	}
	c.mu.Unlock()
	if closeShared != nil {
		closeShared()
	}
	c.freeAll(victims)
}

// run loads and prepares an entry's image on a goroutine of its own,
// bounded by c.sem so bursts of concurrent image loads do not exhaust CPU
// or memory decoding every image at once.
func (c *Cache[T]) run(ctx context.Context, e *Entry[T], load Loader) {
	var img image.Image
	var kept any
	var keptBytes int64
	var err error
	var source image.Point
	acquired := false
	waited := false
	select {
	case c.sem <- struct{}{}:
		acquired = true
	default:
		waited = true
		select {
		case c.sem <- struct{}{}:
			acquired = true
		case <-ctx.Done():
			err = ctx.Err()
		}
	}
	if acquired {
		defer func() { <-c.sem }()
		if waited {
			err = ctx.Err()
		}
		if err == nil {
			func() {
				defer func() {
					if r := recover(); r != nil {
						img = nil
						kept = nil
						keptBytes = 0
						err = fmt.Errorf("ggui: load image: panic: %v", r)
					}
				}()
				img, err = load(ctx, e.key.Src)
				if err == nil && (img == nil || img.Bounds().Empty()) {
					err = errors.New("ggui: load image: the image has no pixels")
				}
				if err == nil {
					source = img.Bounds().Size()
					if k, ok := img.(Keeper); ok {
						img, kept, keptBytes = k.Keep()
					}
					img = RGBA(Fit(img, e.key.W, e.key.H, e.key.Cover))
					err = ctx.Err()
				}
			}()
		}
	}
	c.mu.Lock()
	if e.dead {
		c.mu.Unlock()
		return
	}
	if err != nil {
		e.status, e.err = Failed, err
	} else {
		e.decoded, e.source, e.kept, e.keptBytes = img, source, kept, keptBytes
	}
	waiters := e.waiters
	e.waiters = nil
	c.mu.Unlock()
	for _, w := range waiters {
		w.Post(func() {
			if c.uploadEntry(e, w) && w.Notify != nil {
				w.Notify()
			}
		})
	}
}

// uploadEntry turns a decoded image into a texture, on the UI thread. It
// returns false when another UI thread is currently uploading e and w has been
// queued to be notified once that upload completes.
func (c *Cache[T]) uploadEntry(e *Entry[T], w Waiter) bool {
	c.mu.Lock()
	if e.dead {
		c.mu.Unlock()
		return true
	}
	if e.decoded == nil {
		if e.uploading {
			if w.Post != nil && w.Notify != nil {
				e.waiters = append(e.waiters, w)
			}
			c.mu.Unlock()
			return false
		}
		c.mu.Unlock()
		return true
	}
	src := e.decoded
	e.decoded = nil
	e.uploading = true
	c.mu.Unlock()

	done := false
	defer func() {
		if done {
			return
		}
		c.mu.Lock()
		e.uploading = false
		if !e.dead {
			e.dead = true
			c.forget(e)
			c.store.Delete(e.key)
			c.idleSum = c.store.Bytes()
		}
		waiters := e.waiters
		e.waiters = nil
		c.mu.Unlock()
		notifyWaiters(waiters)
	}()

	tex, bytes := c.upload(src)

	c.mu.Lock()
	done = true
	e.uploading = false
	waiters := e.waiters
	e.waiters = nil
	if e.dead {
		c.mu.Unlock()
		c.free(tex)
		notifyWaiters(waiters)
		return true
	}
	bytes += e.keptBytes
	e.tex, e.status, e.bytes = tex, Ready, bytes
	e.ready.Store(&readySnap[T]{tex: tex, kept: e.kept, source: e.source})
	c.store.UpdateWeight(e.key, bytes)
	if e.refs == 0 && !e.idle {
		e.idle = true
		c.store.Unpin(e.key)
	}
	victims := c.evictLocked()
	c.mu.Unlock()

	c.freeAll(victims)
	notifyWaiters(waiters)
	return true
}

func notifyWaiters(waiters []Waiter) {
	for _, w := range waiters {
		if w.Post != nil && w.Notify != nil {
			w.Post(w.Notify)
		}
	}
}

// evictLocked drops idle entries until the idle bytes fit c.limit, and returns
// their textures to free once c.mu is released.
func (c *Cache[T]) evictLocked() []T {
	c.store.TrimTo(c.limit, -1)
	c.idleSum = c.store.Bytes()
	if len(c.evicted) == 0 {
		return nil
	}
	victims := c.evicted
	c.evicted = nil
	return victims
}

func (c *Cache[T]) freeAll(texs []T) {
	for _, t := range texs {
		c.free(t)
	}
}

// Handle is one holder's hold on an entry. It is apart from the holder so
// that collecting the holder can release it.
type Handle[T any] struct {
	mu    sync.Mutex
	cache *Cache[T]
	entry *Entry[T]
}

// Get returns what the entry h holds for k of c has to show, and false
// when it holds none: nothing, another key or cache, or an entry evicted
// since, which the holder must Acquire again.
func (h *Handle[T]) Get(c *Cache[T], k Key) (st Status, tex T, err error, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.entry
	if e == nil || h.cache != c || e.key != k {
		return Pending, tex, nil, false
	}
	// While h.mu is held, h pins e (refs >= 1), so a Ready entry cannot be
	// evicted or become dead; read the immutable readySnap without c.mu.
	if rs := e.ready.Load(); rs != nil {
		return Ready, rs.tex, nil, true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.dead {
		return Pending, tex, nil, false
	}
	return e.status, e.tex, e.err, true
}

// Shared is the value the entry h holds for k of c has for all its
// holders, made by make from what the entry keeps when it has none yet,
// and nil when the entry is not ready or keeps nothing. The cache
// calls close, on whatever goroutine lets go, once the last holder has:
// the next one to ask has another made. make runs under the cache's lock.
func (h *Handle[T]) Shared(c *Cache[T], k Key, make func(kept any) (v any, close func())) any {
	h.mu.Lock()
	defer h.mu.Unlock()
	e := h.entry
	if e == nil || h.cache != c || e.key != k {
		return nil
	}
	// As in Get, h pins e while h.mu is held.
	rs := e.ready.Load()
	if rs == nil || rs.kept == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.shared == nil {
		e.shared, e.closeShared = make(rs.kept)
	}
	return e.shared
}

// Source is the size the held entry's image was loaded at, before it was
// scaled to its Key; zero until it has loaded.
func (h *Handle[T]) Source() image.Point {
	h.mu.Lock()
	defer h.mu.Unlock()
	c, e := h.cache, h.entry
	if e == nil {
		return image.Point{}
	}
	if rs := e.ready.Load(); rs != nil {
		return rs.source
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return e.source
}

// Acquire holds the entry of c for k in place of the one held before,
// starting its load with load when there is none. The new one is taken
// first, so that going back to an idle image cannot evict it to make room
// for the one being let go. w is told on its UI thread when the load ends.
// It returns what the entry has to show now, as Get does.
func (h *Handle[T]) Acquire(c *Cache[T], k Key, load Loader, w Waiter) (Status, T, error) {
	e := c.acquire(k, load, w)
	h.hold(c, e)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.entry != e || h.cache != c {
		var zero T
		return Pending, zero, nil
	}
	if rs := e.ready.Load(); rs != nil {
		return Ready, rs.tex, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.dead {
		var zero T
		return Pending, zero, nil
	}
	return e.status, e.tex, e.err
}

// AcquireReady holds, in place of the entry held before, an entry of c for
// src whose image is ready to show, for a holder with nothing to show while
// the size it wants loads: one that pick accepts when there is one, else
// the one of the most bytes. It returns the entry's Key, and false, holding
// what it held, when c has none ready. pick runs under the cache's lock.
//
// It looks through every entry, which is fine for what a holder does once
// when it is first given a src.
func (h *Handle[T]) AcquireReady(c *Cache[T], src string, pick func(Key) bool) (Key, bool) {
	c.mu.Lock()
	var e *Entry[T]
	for _, o := range c.bySrc[src] {
		if o.status != Ready || o.dead {
			continue
		}
		if pick(o.key) {
			e = o
			break
		}
		if e == nil || o.bytes > e.bytes {
			e = o
		}
	}
	if e == nil {
		c.mu.Unlock()
		return Key{}, false
	}
	e.idle = false
	c.store.Pin(e.key)
	c.idleSum = c.store.Bytes()
	e.refs++
	c.mu.Unlock()
	h.hold(c, e)
	return e.key, true
}

// hold puts e, which the caller has taken a hold on, in place of what h
// held, and lets go of that.
func (h *Handle[T]) hold(c *Cache[T], e *Entry[T]) {
	h.mu.Lock()
	oldCache, old := h.cache, h.entry
	h.cache, h.entry = c, e
	h.mu.Unlock()
	if old != nil {
		oldCache.release(old)
	}
}

// Release lets go of the entry h holds.
func (h *Handle[T]) Release() {
	h.mu.Lock()
	c, e := h.cache, h.entry
	h.cache, h.entry = nil, nil
	h.mu.Unlock()
	if e != nil {
		c.release(e)
	}
}

const maxFitScratchBytes = 4 << 20

var fitScratchPool = sync.Pool{New: func() any { return new(image.RGBA) }}

func getFitScratch(w, h int) *image.RGBA {
	img := fitScratchPool.Get().(*image.RGBA)
	n := 4 * w * h
	if cap(img.Pix) < n {
		img.Pix = make([]byte, n)
	} else {
		img.Pix = img.Pix[:n]
	}
	img.Stride = 4 * w
	img.Rect = image.Rect(0, 0, w, h)
	return img
}

func putFitScratch(img *image.RGBA) {
	if cap(img.Pix) <= maxFitScratchBytes {
		fitScratchPool.Put(img)
	}
}

// Fit scales img down to the box w×h as a Key with those sides and cover
// says, keeping its aspect ratio; an image already within it is returned as
// it is. A scaled image is an *image.RGBA.
//
// CatmullRom costs in proportion to the pixels it reads, so an image many
// times larger than the box is first brought to twice its size by the
// cheap ApproxBiLinear, which costs in proportion to the pixels it writes,
// and CatmullRom smooths that last step: a 6000×4000 photo fitted to 512
// takes a fifteenth of the time.
func Fit(img image.Image, w, h int, cover bool) image.Image {
	b := img.Bounds()
	dw, dh := FitSize(b.Dx(), b.Dy(), w, h, cover)
	if dw <= 0 || dh <= 0 || (dw == b.Dx() && dh == b.Dy()) {
		return img
	}
	var mid *image.RGBA
	if b.Dx() > 4*dw && b.Dy() > 4*dh {
		mid = getFitScratch(2*dw, 2*dh)
		defer putFitScratch(mid)
		draw.ApproxBiLinear.Scale(mid, mid.Bounds(), img, b, draw.Src, nil)
		img, b = mid, mid.Bounds()
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// FitSize is the size Fit scales an iw×ih image to.
func FitSize(iw, ih, w, h int, cover bool) (int, int) {
	if iw <= 0 || ih <= 0 {
		return 0, 0
	}
	// The image is scaled by w/iw, to the box's width, or by h/ih, to its
	// height: for a box to fit inside, the smaller of the two; to cover,
	// the larger. A side of 0 does not take part.
	var byWidth bool
	switch {
	case w > 0 && h > 0:
		wide := int64(w)*int64(ih) <= int64(h)*int64(iw) // w/iw <= h/ih
		byWidth = wide != cover
		if int64(w)*int64(ih) == int64(h)*int64(iw) {
			byWidth = true
		}
	case w > 0:
		byWidth = true
	case h > 0:
		byWidth = false
	default:
		return iw, ih
	}
	// Covering rounds the other side up, so that it still covers.
	scale := func(other, side, of int) int {
		n := int64(other) * int64(side)
		q := n / int64(of)
		if cover && n%int64(of) != 0 {
			q++
		}
		return max(1, int(q))
	}
	if byWidth {
		if w >= iw {
			return iw, ih
		}
		return w, scale(ih, w, iw)
	}
	if h >= ih {
		return iw, ih
	}
	return scale(iw, h, ih), h
}

// RGBA returns img as an *image.RGBA of exactly its pixels, converting it
// when it is another kind -- a JPEG's YCbCr, a PNG's NRGBA, a GIF's
// palette -- or a part of a larger one.
func RGBA(img image.Image) *image.RGBA {
	b := img.Bounds()
	if m, ok := img.(*image.RGBA); ok && len(m.Pix) == 4*b.Dx()*b.Dy() {
		return m
	}
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	pixelconv.DrawToRGBA(dst, img)
	return dst
}

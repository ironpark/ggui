package webview

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ironpark/ggfx"
)

// Common DRM fourcc pixel format codes and modifier sentinels.
const (
	DRMFormatARGB8888 uint32 = 0x34325241 // 'A','R','2','4' (BGRA in little-endian memory)
	DRMFormatXRGB8888 uint32 = 0x34325258 // 'X','R','2','4' (BGRX in little-endian memory)
	DRMFormatABGR8888 uint32 = 0x34324241 // 'A','B','2','4' (RGBA in little-endian memory)
	DRMFormatXBGR8888 uint32 = 0x34324258 // 'X','B','2','4' (RGBX in little-endian memory)

	DRMFormatModLinear  uint64 = 0
	DRMFormatModInvalid uint64 = 0x00ffffffffffffff
)

// DMABufPlane describes one memory plane of an exported Linux DMA-BUF.
type DMABufPlane struct {
	FD       int
	Stride   uint32
	Offset   uint32
	Modifier uint64
}

// DMABufDesc carries DMA-BUF metadata and descriptors for zero-copy Vulkan import.
// SyncFileFD is -1 when no explicit producer sync_file fence was exported.
type DMABufDesc struct {
	Width      int
	Height     int
	FourCC     uint32
	SyncFileFD int
	Planes     []DMABufPlane
}

// VulkanDRMInfo advertises the Vulkan physical device's DRM render node and
// supported DMA-BUF formats/modifiers so the WPE helper matches the exact GPU.
type VulkanDRMInfo struct {
	Available   bool
	RenderNode  string
	RenderMajor int64
	RenderMinor int64
	Formats     []uint32
	Modifiers   map[uint32][]uint64
}

// DMABufImporter is the optional zero-copy Vulkan DMA-BUF importer interface
// matching ggfx's Phase 5 DMA-BUF API. When registered and DRMInfo().Available
// is true, the Linux WPE driver imports DMA-BUF frames directly as *ggfx.Image;
// otherwise it falls back cleanly to SHM WritePixels.
//
// FD ownership contract: on nil error, ImportDMABuf takes ownership of all
// non-negative FDs in desc (planes and SyncFileFD). On non-nil error, the caller
// (bufferCache) closes all non-negative FDs in desc.
type DMABufImporter interface {
	DRMInfo() VulkanDRMInfo
	ImportDMABuf(desc DMABufDesc, onRelease func()) (*ggfx.Image, error)
}

var (
	dmabufImporterMu sync.RWMutex
	dmabufImporter   DMABufImporter
)

// RegisterDMABufImporter registers (or clears, when nil) the process-wide
// Vulkan DMA-BUF importer used by the Linux WPE backend.
func RegisterDMABufImporter(imp DMABufImporter) {
	dmabufImporterMu.Lock()
	dmabufImporter = imp
	dmabufImporterMu.Unlock()
}

func activeDMABufImporter() DMABufImporter {
	dmabufImporterMu.RLock()
	imp := dmabufImporter
	dmabufImporterMu.RUnlock()
	return imp
}

var (
	errBufferCacheClosed = errors.New("webview/dmabuf: buffer cache closed")
	errNoDMABufImporter  = errors.New("webview/dmabuf: no DMA-BUF importer registered")
	errInvalidDMABufDesc = errors.New("webview/dmabuf: invalid DMA-BUF descriptor")
	errImportReturnedNil = errors.New("webview/dmabuf: importer returned nil image")
)

type bufferKey struct {
	bufferID uint64
	gen      uint64
}

type cachedDMABuf struct {
	key      bufferKey
	img      *ggfx.Image
	retiring bool
	gpuDone  bool
	released bool
}

// bufferCache caches imported DMA-BUF *ggfx.Image handles keyed by (bufferID, gen)
// and enforces safe consumer -> producer buffer release:
//
//   - Re-presenting the same (bufferID, gen) reuses the cached *ggfx.Image without
//     re-importing a VkImage, closing any redundant incoming FDs.
//   - When a newer (newBufID, newGen) becomes active, the previous image is
//     deallocated via img.Deallocate(), and onBufferRelease(oldBufID, oldGen) is
//     invoked ONLY after the importer's GPU onRelease callback fires (guaranteeing
//     all GPU command buffers referencing oldImg have retired).
//   - Import failures close all FDs in desc and preserve the currently active image.
//   - Close is idempotent and guarantees zero double-deallocate and zero double-release.
type bufferCache struct {
	mu              sync.Mutex
	importer        DMABufImporter
	onBufferRelease func(bufferID, gen uint64)
	deallocate      func(*ggfx.Image)
	closeFD         func(int) error

	closed    bool
	hasActive bool
	activeKey bufferKey
	entries   map[bufferKey]*cachedDMABuf
	retiring  map[*cachedDMABuf]struct{}
}

func newBufferCache(importer DMABufImporter, onBufferRelease func(bufferID, gen uint64)) *bufferCache {
	return &bufferCache{
		importer:        importer,
		onBufferRelease: onBufferRelease,
		deallocate: func(img *ggfx.Image) {
			if img != nil {
				img.Deallocate()
			}
		},
		closeFD:  closeOSFD,
		entries:  make(map[bufferKey]*cachedDMABuf),
		retiring: make(map[*cachedDMABuf]struct{}),
	}
}

func (c *bufferCache) closeDescFDs(desc DMABufDesc) {
	seen := make(map[int]struct{}, len(desc.Planes)+1)
	for _, p := range desc.Planes {
		if p.FD >= 0 {
			if _, dup := seen[p.FD]; !dup {
				seen[p.FD] = struct{}{}
				_ = c.closeFD(p.FD)
			}
		}
	}
	if desc.SyncFileFD >= 0 {
		if _, dup := seen[desc.SyncFileFD]; !dup {
			_ = c.closeFD(desc.SyncFileFD)
		}
	}
}

// Present activates the DMA-BUF identified by (bufferID, gen).
func (c *bufferCache) Present(bufferID, gen uint64, desc DMABufDesc) (*ggfx.Image, error) {
	if c.importer == nil {
		c.closeDescFDs(desc)
		return nil, errNoDMABufImporter
	}
	if desc.Width <= 0 || desc.Height <= 0 || desc.Width > maxIPCFrameDim || desc.Height > maxIPCFrameDim ||
		len(desc.Planes) == 0 || len(desc.Planes) > maxIPCPlanes {
		c.closeDescFDs(desc)
		return nil, fmt.Errorf("%w: %dx%d planes=%d", errInvalidDMABufDesc, desc.Width, desc.Height, len(desc.Planes))
	}

	key := bufferKey{bufferID: bufferID, gen: gen}

	// Fast path: check closed state and cache hit under lock.
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		c.closeDescFDs(desc)
		return nil, errBufferCacheClosed
	}
	if existing, ok := c.entries[key]; ok {
		var (
			oldImg     *ggfx.Image
			releaseOld *cachedDMABuf
		)
		if c.hasActive && c.activeKey != key {
			if old, ok := c.entries[c.activeKey]; ok {
				delete(c.entries, c.activeKey)
				old.retiring = true
				oldImg = old.img
				if old.gpuDone && !old.released {
					old.released = true
					releaseOld = old
				} else if !old.released {
					c.retiring[old] = struct{}{}
				}
			}
		}
		c.activeKey = key
		c.hasActive = true
		img := existing.img
		c.mu.Unlock()

		// Incoming FDs are redundant because the cached VkImage backs (bufferID, gen).
		c.closeDescFDs(desc)
		if oldImg != nil {
			c.deallocate(oldImg)
		}
		if releaseOld != nil && c.onBufferRelease != nil {
			c.onBufferRelease(releaseOld.key.bufferID, releaseOld.key.gen)
		}
		return img, nil
	}
	c.mu.Unlock()

	// Cache miss: import outside c.mu so ImportDMABuf / synchronous onRelease
	// callbacks can never deadlock with cache operations.
	entry := &cachedDMABuf{key: key}
	img, err := c.importer.ImportDMABuf(desc, func() {
		c.handleGPURelease(entry)
	})
	if err != nil {
		c.closeDescFDs(desc)
		return nil, err
	}
	if img == nil {
		c.closeDescFDs(desc)
		return nil, errImportReturnedNil
	}

	var (
		toDealloc *ggfx.Image
		toRelease *cachedDMABuf
	)

	c.mu.Lock()
	if c.closed {
		entry.img = img
		entry.retiring = true
		toDealloc = img
		if entry.gpuDone && !entry.released {
			entry.released = true
			toRelease = entry
		} else if !entry.released {
			c.retiring[entry] = struct{}{}
		}
		c.mu.Unlock()

		c.deallocate(toDealloc)
		if toRelease != nil && c.onBufferRelease != nil {
			c.onBufferRelease(toRelease.key.bufferID, toRelease.key.gen)
		}
		return nil, errBufferCacheClosed
	}

	entry.img = img
	if prevSame, dup := c.entries[key]; dup {
		// Concurrent Present of the same key: retire the newly imported duplicate
		// and keep the existing cached entry active.
		entry.retiring = true
		toDealloc = img
		if entry.gpuDone && !entry.released {
			entry.released = true
			toRelease = entry
		} else if !entry.released {
			c.retiring[entry] = struct{}{}
		}
		keepImg := prevSame.img
		c.mu.Unlock()

		c.deallocate(toDealloc)
		if toRelease != nil && c.onBufferRelease != nil {
			c.onBufferRelease(toRelease.key.bufferID, toRelease.key.gen)
		}
		return keepImg, nil
	}

	c.entries[key] = entry
	if c.hasActive && c.activeKey != key {
		if old, ok := c.entries[c.activeKey]; ok {
			delete(c.entries, c.activeKey)
			old.retiring = true
			toDealloc = old.img
			if old.gpuDone && !old.released {
				old.released = true
				toRelease = old
			} else if !old.released {
				c.retiring[old] = struct{}{}
			}
		}
	}
	c.activeKey = key
	c.hasActive = true
	c.mu.Unlock()

	if toDealloc != nil {
		c.deallocate(toDealloc)
	}
	if toRelease != nil && c.onBufferRelease != nil {
		c.onBufferRelease(toRelease.key.bufferID, toRelease.key.gen)
	}
	return img, nil
}

// handleGPURelease is invoked by the Vulkan importer once all GPU command buffers
// referencing entry.img have retired.
func (c *bufferCache) handleGPURelease(entry *cachedDMABuf) {
	c.mu.Lock()
	entry.gpuDone = true
	fire := false
	if entry.retiring && !entry.released {
		entry.released = true
		delete(c.retiring, entry)
		fire = true
	}
	cb := c.onBufferRelease
	c.mu.Unlock()

	if fire && cb != nil {
		cb(entry.key.bufferID, entry.key.gen)
	}
}

// Current returns the currently active GPU image, or nil if none has been imported.
func (c *bufferCache) Current() *ggfx.Image {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || !c.hasActive {
		return nil
	}
	if e, ok := c.entries[c.activeKey]; ok {
		return e.img
	}
	return nil
}

// PendingRetireCount returns the number of deallocated buffers still awaiting
// GPU completion callbacks.
func (c *bufferCache) PendingRetireCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.retiring)
}

// Close retires all active cached buffers cleanly without double-deallocating
// already-retiring buffers or double-firing release callbacks.
func (c *bufferCache) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.hasActive = false

	toDealloc := make([]*ggfx.Image, 0, len(c.entries))
	toRelease := make([]*cachedDMABuf, 0, len(c.entries))
	for key, entry := range c.entries {
		delete(c.entries, key)
		entry.retiring = true
		if entry.img != nil {
			toDealloc = append(toDealloc, entry.img)
		}
		if entry.gpuDone && !entry.released {
			entry.released = true
			toRelease = append(toRelease, entry)
		} else if !entry.released {
			c.retiring[entry] = struct{}{}
		}
	}
	cb := c.onBufferRelease
	c.mu.Unlock()

	for _, img := range toDealloc {
		c.deallocate(img)
	}
	if cb != nil {
		for _, entry := range toRelease {
			cb(entry.key.bufferID, entry.key.gen)
		}
	}
}

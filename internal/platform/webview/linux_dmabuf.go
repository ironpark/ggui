package webview

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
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
// matching ggfx v0.15.0's DMA-BUF API. When registered and DRMInfo() advertises
// at least one supported format with an explicit modifier, the Linux WPE driver
// imports DMA-BUF frames directly as *ggfx.Image; otherwise it falls back
// cleanly to SHM WritePixels.
//
// FD ownership contract (matching ggfx.NewExternalDMABufImage): the caller
// (bufferCache) retains ownership of all file descriptors in desc (Planes and
// SyncFileFD) and closes them once ImportDMABuf returns, on both success and
// error.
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
	errBufferCacheClosed    = errors.New("webview/dmabuf: buffer cache closed")
	errNoDMABufImporter     = errors.New("webview/dmabuf: no DMA-BUF importer registered")
	errInvalidDMABufDesc    = errors.New("webview/dmabuf: invalid DMA-BUF descriptor")
	errUnsupportedDMABufMod = errors.New("webview/dmabuf: unsupported or implicit DRM format modifier")
	errDisjointDMABufPlanes = errors.New("webview/dmabuf: disjoint multi-object planes are not supported")
	errImportReturnedNil    = errors.New("webview/dmabuf: importer returned nil image")
)

func isSupportedDMABufFourCC(fourcc uint32) bool {
	switch fourcc {
	case DRMFormatARGB8888, DRMFormatXRGB8888, DRMFormatABGR8888, DRMFormatXBGR8888:
		return true
	default:
		return false
	}
}

func isDMABufModifierSupported(modifiers map[uint32][]uint64, fourcc uint32, modifier uint64) bool {
	if !isSupportedDMABufFourCC(fourcc) || modifier == DRMFormatModInvalid {
		return false
	}
	return slices.Contains(modifiers[fourcc], modifier)
}

func hasUsableDMABufModifiers(info VulkanDRMInfo) bool {
	if !info.Available {
		return false
	}
	for _, f := range info.Formats {
		if !isSupportedDMABufFourCC(f) {
			continue
		}
		for _, m := range info.Modifiers[f] {
			if m != DRMFormatModInvalid {
				return true
			}
		}
	}
	return false
}

// vulkanDRMInfoFromHost converts ggfx/host.VulkanDRMInfo into VulkanDRMInfo,
// filtering out unsupported FourCCs and implicit DRM_FORMAT_MOD_INVALID entries.
// When no supported format has an explicit modifier (e.g. Vulkan device lacks
// VK_EXT_image_drm_format_modifier or VK_EXT_queue_family_foreign), Available is
// returned as false so callers fall back cleanly to SHM.
func vulkanDRMInfoFromHost(info host.VulkanDRMInfo) VulkanDRMInfo {
	if !info.Available || len(info.Formats) == 0 || len(info.Modifiers) == 0 {
		return VulkanDRMInfo{}
	}
	mods := make(map[uint32][]uint64, len(info.Modifiers))
	for fourcc, list := range info.Modifiers {
		if !isSupportedDMABufFourCC(fourcc) {
			continue
		}
		explicit := make([]uint64, 0, len(list))
		for _, m := range list {
			if m != DRMFormatModInvalid {
				explicit = append(explicit, m)
			}
		}
		if len(explicit) > 0 {
			mods[fourcc] = explicit
		}
	}
	formats := make([]uint32, 0, len(info.Formats))
	for _, f := range info.Formats {
		if isSupportedDMABufFourCC(f) && len(mods[f]) > 0 {
			formats = append(formats, f)
		}
	}
	if len(formats) == 0 {
		return VulkanDRMInfo{}
	}
	return VulkanDRMInfo{
		Available:   true,
		RenderNode:  info.RenderNode,
		RenderMajor: info.RenderMajor,
		RenderMinor: info.RenderMinor,
		Formats:     formats,
		Modifiers:   mods,
	}
}

// prepareGGFXDMABufDesc validates desc against ggfx v0.15.0 invariants and
// converts it into a ggfx.DMABufDesc:
//   - Dimensions, FourCC, plane count, and strides are valid.
//   - Every plane carries the same explicit DRM format modifier listed by
//     info.Modifiers[desc.FourCC] (DRM_FORMAT_MOD_INVALID is refused).
//   - Multi-plane buffers live in a single DMA-BUF object (disjoint planes are refused).
//   - SyncFileFD <= 0 is normalized to -1 (meaning no sync_file).
func prepareGGFXDMABufDesc(desc DMABufDesc, info VulkanDRMInfo, sameFD func(int, int) (bool, error)) (ggfx.DMABufDesc, error) {
	if desc.Width <= 0 || desc.Height <= 0 || desc.Width > maxIPCFrameDim || desc.Height > maxIPCFrameDim ||
		len(desc.Planes) == 0 || len(desc.Planes) > maxIPCPlanes {
		return ggfx.DMABufDesc{}, fmt.Errorf("%w: %dx%d planes=%d", errInvalidDMABufDesc, desc.Width, desc.Height, len(desc.Planes))
	}
	if !isSupportedDMABufFourCC(desc.FourCC) {
		return ggfx.DMABufDesc{}, fmt.Errorf("%w: unsupported fourcc 0x%08x", errInvalidDMABufDesc, desc.FourCC)
	}
	mod0 := desc.Planes[0].Modifier
	if mod0 == DRMFormatModInvalid {
		return ggfx.DMABufDesc{}, fmt.Errorf("%w: DRM_FORMAT_MOD_INVALID", errUnsupportedDMABufMod)
	}
	if !info.Available || !isDMABufModifierSupported(info.Modifiers, desc.FourCC, mod0) {
		return ggfx.DMABufDesc{}, fmt.Errorf("%w: fourcc=0x%08x mod=0x%x", errUnsupportedDMABufMod, desc.FourCC, mod0)
	}
	if sameFD == nil {
		sameFD = sameOSFDObject
	}

	minRowBytes := uint64(desc.Width) * 4
	planes := make([]ggfx.DMABufPlane, len(desc.Planes))
	for i, p := range desc.Planes {
		if p.FD < 0 {
			return ggfx.DMABufDesc{}, fmt.Errorf("%w: plane %d negative fd %d", errInvalidDMABufDesc, i, p.FD)
		}
		if p.Modifier != mod0 {
			return ggfx.DMABufDesc{}, fmt.Errorf("%w: plane %d modifier 0x%x != plane 0 modifier 0x%x", errUnsupportedDMABufMod, i, p.Modifier, mod0)
		}
		if i == 0 {
			if uint64(p.Stride) < minRowBytes {
				return ggfx.DMABufDesc{}, fmt.Errorf("%w: plane 0 stride %d < row bytes %d", errInvalidDMABufDesc, p.Stride, minRowBytes)
			}
		} else {
			if p.Stride == 0 {
				return ggfx.DMABufDesc{}, fmt.Errorf("%w: plane %d stride is zero", errInvalidDMABufDesc, i)
			}
			same, err := sameFD(desc.Planes[0].FD, p.FD)
			if err != nil {
				return ggfx.DMABufDesc{}, fmt.Errorf("%w: plane %d fd check failed: %v", errDisjointDMABufPlanes, i, err)
			}
			if !same {
				return ggfx.DMABufDesc{}, fmt.Errorf("%w: plane %d fd %d differs from plane 0 fd %d", errDisjointDMABufPlanes, i, p.FD, desc.Planes[0].FD)
			}
		}
		planes[i] = ggfx.DMABufPlane{
			FD:       p.FD,
			Stride:   p.Stride,
			Offset:   p.Offset,
			Modifier: p.Modifier,
		}
	}

	syncFD := desc.SyncFileFD
	if syncFD <= 0 {
		syncFD = -1
	}
	return ggfx.DMABufDesc{
		Width:      desc.Width,
		Height:     desc.Height,
		FourCC:     desc.FourCC,
		SyncFileFD: syncFD,
		Planes:     planes,
	}, nil
}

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
	sameFD          func(int, int) (bool, error)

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
		sameFD:   sameOSFDObject,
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
	// SyncFileFD <= 0 means none (ggfx never accepts descriptor 0 as a sync_file);
	// never close FD 0 (stdin).
	if desc.SyncFileFD > 0 {
		if _, dup := seen[desc.SyncFileFD]; !dup {
			_ = c.closeFD(desc.SyncFileFD)
		}
	}
}

// Present activates the DMA-BUF identified by (bufferID, gen).
// Matching ggfx.NewExternalDMABufImage, Present always closes all unique FDs in
// desc before returning (on cache hit, import success, and any error).
func (c *bufferCache) Present(bufferID, gen uint64, desc DMABufDesc) (*ggfx.Image, error) {
	defer c.closeDescFDs(desc)

	if c.importer == nil {
		return nil, errNoDMABufImporter
	}

	key := bufferKey{bufferID: bufferID, gen: gen}

	// Fast path: check closed state and cache hit under lock.
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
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

		if oldImg != nil {
			c.deallocate(oldImg)
		}
		if releaseOld != nil && c.onBufferRelease != nil {
			c.onBufferRelease(releaseOld.key.bufferID, releaseOld.key.gen)
		}
		return img, nil
	}
	c.mu.Unlock()

	// Validate ggfx v0.15.0 DMA-BUF invariants (explicit supported modifier,
	// non-disjoint planes, geometry/strides) before calling ImportDMABuf.
	if _, err := prepareGGFXDMABufDesc(desc, c.importer.DRMInfo(), c.sameFD); err != nil {
		return nil, err
	}

	// Cache miss: import outside c.mu so ImportDMABuf / synchronous onRelease
	// callbacks can never deadlock with cache operations.
	// Normalize SyncFileFD <= 0 to -1 before passing to the importer.
	importDesc := desc
	if importDesc.SyncFileFD <= 0 {
		importDesc.SyncFileFD = -1
	}
	entry := &cachedDMABuf{key: key}
	img, err := c.importer.ImportDMABuf(importDesc, func() {
		c.handleGPURelease(entry)
	})
	if err != nil {
		return nil, err
	}
	if img == nil {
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

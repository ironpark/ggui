//go:build linux

package webview

import (
	"sync"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
)

const linuxZeroCopy = false

func init() {
	if linuxZeroCopy {
		RegisterDMABufImporter(newGGFXDMABufImporter())
	}
}

// ggfxDMABufImporter bridges the Linux WPE backend directly to ggfx v0.15.0's
// Vulkan DMA-BUF capability query and external image import API.
type ggfxDMABufImporter struct {
	once sync.Once
	info VulkanDRMInfo
}

func newGGFXDMABufImporter() *ggfxDMABufImporter {
	return &ggfxDMABufImporter{}
}

func (g *ggfxDMABufImporter) DRMInfo() VulkanDRMInfo {
	g.once.Do(func() { g.info = vulkanDRMInfoFromHost(host.QueryVulkanDRMInfo()) })
	return g.info
}

// ImportDMABuf validates desc against ggfx v0.15.0 invariants (explicit supported
// DRM format modifier, uniform plane modifiers, single-object non-disjoint planes,
// normalized SyncFileFD) and imports it via ggfx.NewExternalDMABufImage.
//
// Matching ggfx.NewExternalDMABufImage, the caller retains ownership of all FDs
// in desc and must close them once ImportDMABuf returns.
func (g *ggfxDMABufImporter) ImportDMABuf(desc DMABufDesc, onRelease func()) (*ggfx.Image, error) {
	ggfxDesc, err := prepareGGFXDMABufDesc(desc, g.DRMInfo(), sameOSFDObject)
	if err != nil {
		return nil, err
	}
	return ggfx.NewExternalDMABufImage(ggfxDesc, onRelease)
}

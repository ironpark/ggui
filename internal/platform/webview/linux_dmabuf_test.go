package webview

import (
	"bytes"
	"errors"
	"os"
	"os/exec"

	"reflect"
	"sync"
	"testing"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggfx/host"
	"github.com/ironpark/ggui/internal/headless"
)

// startTestGPU starts a headless GPU and a frame for t, or skips t when the
// machine cannot start one: a CI runner whose EGL refuses a context leaves
// ggfx terminated, where every NewImage panics.
func startTestGPU(t *testing.T) {
	t.Helper()
	stop, err := headless.Start()
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	t.Cleanup(func() { _ = stop() })
	f, err := host.BeginFrame()
	if err != nil {
		t.Skipf("no GPU frame: %v", err)
	}
	t.Cleanup(func() { _ = f.End(); _, _ = host.Flush(false) })
}

// runGPUTestIsolated runs t again in a process of its own, since
// ggfx.Terminate is process-wide and irreversible, and reports whether the
// caller is that process, which runs the test's body. A skip there skips t.
func runGPUTestIsolated(t *testing.T) bool {
	t.Helper()
	if os.Getenv("GGUI_TEST_GPU") == "1" {
		return true
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), "GGUI_TEST_GPU=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if bytes.Contains(out, []byte("--- SKIP: "+t.Name())) {
		t.Skipf("%s", bytes.TrimSpace(out))
	}
	return false
}

type fakeDMABufImporter struct {
	mu           sync.Mutex
	info         VulkanDRMInfo
	importCalls  int
	lastDesc     DMABufDesc
	failNextErr  error
	releaseHooks map[*ggfx.Image]func()
}

func newFakeDMABufImporter() *fakeDMABufImporter {
	return &fakeDMABufImporter{
		info: VulkanDRMInfo{
			Available:   true,
			RenderNode:  "/dev/dri/renderD128",
			RenderMajor: 226,
			RenderMinor: 128,
			Formats:     []uint32{DRMFormatARGB8888, DRMFormatXRGB8888},
			Modifiers: map[uint32][]uint64{
				DRMFormatARGB8888: {DRMFormatModLinear},
			},
		},
		releaseHooks: make(map[*ggfx.Image]func()),
	}
}

func (f *fakeDMABufImporter) DRMInfo() VulkanDRMInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.info
}

func (f *fakeDMABufImporter) ImportDMABuf(desc DMABufDesc, onRelease func()) (*ggfx.Image, error) {
	f.mu.Lock()
	f.importCalls++
	f.lastDesc = desc
	if f.failNextErr != nil {
		err := f.failNextErr
		f.failNextErr = nil
		f.mu.Unlock()
		return nil, err
	}
	f.mu.Unlock()

	img := ggfx.NewImage(desc.Width, desc.Height)
	f.mu.Lock()
	f.releaseHooks[img] = onRelease
	f.mu.Unlock()
	return img, nil
}

func (f *fakeDMABufImporter) fireGPURelease(img *ggfx.Image) {
	f.mu.Lock()
	cb := f.releaseHooks[img]
	f.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func TestBufferCacheReuseDelayedReleaseFailureAndClose(t *testing.T) {
	imp := newFakeDMABufImporter()

	var (
		mu          sync.Mutex
		released    []bufferKey
		deallocated []*ggfx.Image
		closedFDs   []int
	)
	cache := newBufferCache(imp, func(bufferID, gen uint64) {
		mu.Lock()
		released = append(released, bufferKey{bufferID: bufferID, gen: gen})
		mu.Unlock()
	})
	cache.deallocate = func(img *ggfx.Image) {
		mu.Lock()
		deallocated = append(deallocated, img)
		mu.Unlock()
		if img != nil {
			img.Deallocate()
		}
	}
	cache.closeFD = func(fd int) error {
		mu.Lock()
		closedFDs = append(closedFDs, fd)
		mu.Unlock()
		return nil
	}

	makeDesc := func(fd, syncFD int) DMABufDesc {
		return DMABufDesc{
			Width:      16,
			Height:     16,
			FourCC:     DRMFormatARGB8888,
			SyncFileFD: syncFD,
			Planes:     []DMABufPlane{{FD: fd, Stride: 64, Offset: 0, Modifier: DRMFormatModLinear}},
		}
	}

	// 1. First import of (1, 1): imports once and closes caller FDs upon return
	//    (matching ggfx.NewExternalDMABufImage caller-retains-ownership semantics).
	img1, err := cache.Present(1, 1, makeDesc(100, 101))
	if err != nil || img1 == nil {
		t.Fatalf("Present(1,1) = (%v, %v)", img1, err)
	}
	if imp.importCalls != 1 {
		t.Fatalf("importCalls = %d, want 1", imp.importCalls)
	}
	if cache.Current() != img1 {
		t.Fatalf("Current() != img1")
	}
	if !reflect.DeepEqual(closedFDs, []int{100, 101}) {
		t.Fatalf("closedFDs after first import = %v, want [100 101]", closedFDs)
	}

	// 2. Re-presenting the SAME (1, 1): MUST hit cache (no VkImage recreation) and close redundant FDs!
	img1Again, err := cache.Present(1, 1, makeDesc(102, 103))
	if err != nil || img1Again != img1 {
		t.Fatalf("Present(1,1) repeat = (%v, %v), want same img1", img1Again, err)
	}
	if imp.importCalls != 1 {
		t.Fatalf("importCalls after cache hit = %d, want 1", imp.importCalls)
	}
	if !reflect.DeepEqual(closedFDs, []int{100, 101, 102, 103}) {
		t.Fatalf("closedFDs after cache hit = %v, want [100 101 102 103]", closedFDs)
	}
	if len(released) != 0 || len(deallocated) != 0 {
		t.Fatalf("unexpected release/dealloc on cache hit: rel=%v dealloc=%v", released, deallocated)
	}

	// 3. Import failure on (9, 1): MUST close ALL incoming FDs and preserve img1!
	imp.failNextErr = errors.New("vkAllocateMemory failed")
	if _, err := cache.Present(9, 1, makeDesc(200, 201)); err == nil {
		t.Fatal("expected import error")
	}
	if !reflect.DeepEqual(closedFDs, []int{100, 101, 102, 103, 200, 201}) {
		t.Fatalf("closedFDs after failed import = %v, want [100 101 102 103 200 201]", closedFDs)
	}
	if cache.Current() != img1 {
		t.Fatal("failed import clobbered active img1")
	}
	if len(released) != 0 || len(deallocated) != 0 {
		t.Fatalf("failed import unexpectedly retired img1: rel=%v dealloc=%v", released, deallocated)
	}

	// 4. Newer buffer (2, 1) arrives and replaces (1, 1):
	//    - img1.Deallocate() MUST be called.
	//    - onBufferRelease(1, 1) MUST NOT fire until GPU onRelease fires!
	//    - Incoming FDs [300, 301] MUST be closed once ImportDMABuf returns.
	img2, err := cache.Present(2, 1, makeDesc(300, 301))
	if err != nil || img2 == nil || img2 == img1 {
		t.Fatalf("Present(2,1) = (%v, %v)", img2, err)
	}
	if !reflect.DeepEqual(closedFDs, []int{100, 101, 102, 103, 200, 201, 300, 301}) {
		t.Fatalf("closedFDs after second import = %v", closedFDs)
	}
	if cache.Current() != img2 {
		t.Fatal("Current() != img2")
	}
	if len(deallocated) != 1 || deallocated[0] != img1 {
		t.Fatalf("deallocated = %v, want [img1]", deallocated)
	}
	if len(released) != 0 {
		t.Fatalf("release_buffer fired prematurely before GPU onRelease: %v", released)
	}
	if cache.PendingRetireCount() != 1 {
		t.Fatalf("PendingRetireCount = %d, want 1", cache.PendingRetireCount())
	}

	// 5. GPU command buffer retires img1 -> onBufferRelease(1, 1) fires ONCE!
	imp.fireGPURelease(img1)
	if !reflect.DeepEqual(released, []bufferKey{{1, 1}}) {
		t.Fatalf("released after GPU completion = %v, want [{1 1}]", released)
	}
	if cache.PendingRetireCount() != 0 {
		t.Fatalf("PendingRetireCount = %d, want 0", cache.PendingRetireCount())
	}

	// Duplicate GPU callback MUST NOT double-release.
	imp.fireGPURelease(img1)
	if len(released) != 1 {
		t.Fatalf("duplicate GPU callback caused double release: %v", released)
	}

	// 6. Close cache: deallocates active img2 once; second Close is a no-op;
	//    GPU completion for img2 fires release(2, 1) exactly once; post-Close Present closes FDs.
	cache.Close()
	cache.Close()
	if len(deallocated) != 2 || deallocated[1] != img2 {
		t.Fatalf("deallocated after Close = %d, want 2", len(deallocated))
	}
	if cache.Current() != nil {
		t.Fatal("Current() non-nil after Close")
	}
	imp.fireGPURelease(img2)
	imp.fireGPURelease(img2)
	if !reflect.DeepEqual(released, []bufferKey{{1, 1}, {2, 1}}) {
		t.Fatalf("released after Close + GPU done = %v, want [{1 1} {2 1}]", released)
	}

	if _, err := cache.Present(3, 1, makeDesc(400, 401)); !errors.Is(err, errBufferCacheClosed) {
		t.Fatalf("Present after Close = %v, want errBufferCacheClosed", err)
	}
	if !reflect.DeepEqual(closedFDs, []int{100, 101, 102, 103, 200, 201, 300, 301, 400, 401}) {
		t.Fatalf("closedFDs after post-Close Present = %v", closedFDs)
	}
}

func TestVulkanDRMInfoFromHostAndUsableModifiers(t *testing.T) {
	// Unavailable host DRMInfo -> zero VulkanDRMInfo.
	if got := vulkanDRMInfoFromHost(host.VulkanDRMInfo{Available: false}); got.Available {
		t.Fatalf("expected unavailable when host reports Available=false, got %+v", got)
	}

	// Available host DRMInfo with NO modifiers (e.g. missing VK_EXT_image_drm_format_modifier)
	// MUST report Available=false so WPE falls back cleanly to SHM.
	noMods := host.VulkanDRMInfo{
		Available:   true,
		RenderNode:  "/dev/dri/renderD128",
		RenderMajor: 226,
		RenderMinor: 128,
		Formats:     []uint32{DRMFormatARGB8888},
	}
	if got := vulkanDRMInfoFromHost(noMods); got.Available || hasUsableDMABufModifiers(got) {
		t.Fatalf("expected unavailable when no modifiers listed, got %+v", got)
	}

	// Host advertising only DRM_FORMAT_MOD_INVALID MUST report Available=false.
	onlyInvalid := host.VulkanDRMInfo{
		Available: true,
		Formats:   []uint32{DRMFormatARGB8888},
		Modifiers: map[uint32][]uint64{
			DRMFormatARGB8888: {DRMFormatModInvalid},
		},
	}
	if got := vulkanDRMInfoFromHost(onlyInvalid); got.Available || hasUsableDMABufModifiers(got) {
		t.Fatalf("expected unavailable for implicit-only modifiers, got %+v", got)
	}

	// Mixed valid/invalid modifiers and unsupported fourcc: strips invalid entries cleanly.
	const tiledMod uint64 = 0x0100000000000001
	const bogusFourCC uint32 = 0x3132564e // NV12
	mixed := host.VulkanDRMInfo{
		Available:   true,
		RenderNode:  "/dev/dri/renderD128",
		RenderMajor: 226,
		RenderMinor: 128,
		Formats:     []uint32{bogusFourCC, DRMFormatARGB8888, DRMFormatXRGB8888},
		Modifiers: map[uint32][]uint64{
			bogusFourCC:       {DRMFormatModLinear},
			DRMFormatARGB8888: {DRMFormatModInvalid, DRMFormatModLinear, tiledMod},
			DRMFormatXRGB8888: {DRMFormatModInvalid},
		},
	}
	got := vulkanDRMInfoFromHost(mixed)
	if !got.Available || !hasUsableDMABufModifiers(got) {
		t.Fatalf("expected usable DRMInfo, got %+v", got)
	}
	if got.RenderNode != "/dev/dri/renderD128" || got.RenderMajor != 226 || got.RenderMinor != 128 {
		t.Fatalf("render node metadata lost: %+v", got)
	}
	if !reflect.DeepEqual(got.Formats, []uint32{DRMFormatARGB8888}) {
		t.Fatalf("Formats = %x, want [%x]", got.Formats, DRMFormatARGB8888)
	}
	if !reflect.DeepEqual(got.Modifiers[DRMFormatARGB8888], []uint64{DRMFormatModLinear, tiledMod}) {
		t.Fatalf("Modifiers[ARGB8888] = %x", got.Modifiers[DRMFormatARGB8888])
	}
}

func TestPrepareGGFXDMABufDescInvariants(t *testing.T) {
	const tiledMod uint64 = 0x0100000000000001
	info := VulkanDRMInfo{
		Available: true,
		Formats:   []uint32{DRMFormatARGB8888},
		Modifiers: map[uint32][]uint64{
			DRMFormatARGB8888: {DRMFormatModLinear, tiledMod},
		},
	}
	sameObj := func(a, b int) (bool, error) { return a == b || (a == 10 && b == 11), nil }
	disjointObj := func(a, b int) (bool, error) { return false, nil }

	// 1. Valid single-plane with explicit modifier and positive SyncFileFD.
	got, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:      16,
		Height:     8,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: 25,
		Planes:     []DMABufPlane{{FD: 10, Stride: 64, Offset: 0, Modifier: DRMFormatModLinear}},
	}, info, sameObj)
	if err != nil {
		t.Fatalf("valid single-plane failed: %v", err)
	}
	if got.Width != 16 || got.Height != 8 || got.FourCC != DRMFormatARGB8888 || got.SyncFileFD != 25 || len(got.Planes) != 1 {
		t.Fatalf("unexpected converted desc: %+v", got)
	}

	// 2. SyncFileFD <= 0 (both 0 and negative) MUST normalize to -1.
	for _, rawSync := range []int{0, -1, -7} {
		g, err := prepareGGFXDMABufDesc(DMABufDesc{
			Width:      8,
			Height:     8,
			FourCC:     DRMFormatARGB8888,
			SyncFileFD: rawSync,
			Planes:     []DMABufPlane{{FD: 10, Stride: 32, Modifier: DRMFormatModLinear}},
		}, info, sameObj)
		if err != nil {
			t.Fatalf("SyncFileFD=%d unexpectedly failed: %v", rawSync, err)
		}
		if g.SyncFileFD != -1 {
			t.Fatalf("SyncFileFD=%d converted to %d, want -1", rawSync, g.SyncFileFD)
		}
	}

	// 3. Valid multi-plane sharing ONE DMA-BUF object and the SAME explicit modifier.
	gotMulti, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:      16,
		Height:     16,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: -1,
		Planes: []DMABufPlane{
			{FD: 10, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: 11, Stride: 16, Offset: 1024, Modifier: tiledMod},
		},
	}, info, sameObj)
	if err != nil {
		t.Fatalf("valid non-disjoint multi-plane failed: %v", err)
	}
	if len(gotMulti.Planes) != 2 || gotMulti.Planes[1].Offset != 1024 || gotMulti.Planes[1].Modifier != tiledMod {
		t.Fatalf("unexpected multi-plane desc: %+v", gotMulti)
	}

	// 4. Reject DRM_FORMAT_MOD_INVALID (implicit modifier).
	if _, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:  16,
		Height: 16,
		FourCC: DRMFormatARGB8888,
		Planes: []DMABufPlane{{FD: 10, Stride: 64, Modifier: DRMFormatModInvalid}},
	}, info, sameObj); !errors.Is(err, errUnsupportedDMABufMod) {
		t.Fatalf("implicit modifier err = %v, want errUnsupportedDMABufMod", err)
	}

	// 5. Reject modifier not listed in info.Modifiers[fourcc].
	if _, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:  16,
		Height: 16,
		FourCC: DRMFormatARGB8888,
		Planes: []DMABufPlane{{FD: 10, Stride: 64, Modifier: 0x0200000000000099}},
	}, info, sameObj); !errors.Is(err, errUnsupportedDMABufMod) {
		t.Fatalf("unlisted modifier err = %v, want errUnsupportedDMABufMod", err)
	}

	// 6. Reject multi-plane with mismatched plane modifiers.
	if _, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:  16,
		Height: 16,
		FourCC: DRMFormatARGB8888,
		Planes: []DMABufPlane{
			{FD: 10, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: 10, Stride: 16, Offset: 1024, Modifier: DRMFormatModLinear},
		},
	}, info, sameObj); !errors.Is(err, errUnsupportedDMABufMod) {
		t.Fatalf("mismatched plane modifier err = %v, want errUnsupportedDMABufMod", err)
	}

	// 7. Reject disjoint multi-object planes.
	if _, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:  16,
		Height: 16,
		FourCC: DRMFormatARGB8888,
		Planes: []DMABufPlane{
			{FD: 10, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: 12, Stride: 16, Offset: 0, Modifier: tiledMod},
		},
	}, info, disjointObj); !errors.Is(err, errDisjointDMABufPlanes) {
		t.Fatalf("disjoint planes err = %v, want errDisjointDMABufPlanes", err)
	}

	// 8. Reject too-small stride on plane 0 and zero stride on plane 1.
	if _, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:  16,
		Height: 16,
		FourCC: DRMFormatARGB8888,
		Planes: []DMABufPlane{{FD: 10, Stride: 32, Modifier: DRMFormatModLinear}},
	}, info, sameObj); !errors.Is(err, errInvalidDMABufDesc) {
		t.Fatalf("short plane 0 stride err = %v, want errInvalidDMABufDesc", err)
	}
	if _, err := prepareGGFXDMABufDesc(DMABufDesc{
		Width:  16,
		Height: 16,
		FourCC: DRMFormatARGB8888,
		Planes: []DMABufPlane{
			{FD: 10, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: 10, Stride: 0, Offset: 1024, Modifier: tiledMod},
		},
	}, info, sameObj); !errors.Is(err, errInvalidDMABufDesc) {
		t.Fatalf("zero plane 1 stride err = %v, want errInvalidDMABufDesc", err)
	}
}

func TestBufferCacheRejectsInvalidModifiersDisjointPlanesAndNeverClosesStdin(t *testing.T) {
	imp := newFakeDMABufImporter()
	const tiledMod uint64 = 0x0100000000000001
	imp.info.Modifiers[DRMFormatARGB8888] = []uint64{DRMFormatModLinear, tiledMod}

	var closedFDs []int
	cache := newBufferCache(imp, nil)
	defer cache.Close()
	cache.closeFD = func(fd int) error {
		closedFDs = append(closedFDs, fd)
		return nil
	}
	cache.sameFD = func(a, b int) (bool, error) {
		return a == b, nil
	}

	// Implicit modifier: rejected BEFORE calling importer, FDs still closed.
	_, err := cache.Present(1, 1, DMABufDesc{
		Width:      16,
		Height:     16,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: 71,
		Planes:     []DMABufPlane{{FD: 70, Stride: 64, Modifier: DRMFormatModInvalid}},
	})
	if !errors.Is(err, errUnsupportedDMABufMod) {
		t.Fatalf("implicit modifier err = %v, want errUnsupportedDMABufMod", err)
	}
	if imp.importCalls != 0 {
		t.Fatalf("importer called for implicit modifier: %d", imp.importCalls)
	}
	if !reflect.DeepEqual(closedFDs, []int{70, 71}) {
		t.Fatalf("closedFDs after implicit modifier = %v, want [70 71]", closedFDs)
	}

	// Disjoint multi-plane: rejected BEFORE calling importer, all FDs closed.
	closedFDs = nil
	_, err = cache.Present(2, 1, DMABufDesc{
		Width:      16,
		Height:     16,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: 82,
		Planes: []DMABufPlane{
			{FD: 80, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: 81, Stride: 16, Offset: 0, Modifier: tiledMod},
		},
	})
	if !errors.Is(err, errDisjointDMABufPlanes) {
		t.Fatalf("disjoint planes err = %v, want errDisjointDMABufPlanes", err)
	}
	if imp.importCalls != 0 {
		t.Fatalf("importer called for disjoint planes: %d", imp.importCalls)
	}
	if !reflect.DeepEqual(closedFDs, []int{80, 81, 82}) {
		t.Fatalf("closedFDs after disjoint planes = %v, want [80 81 82]", closedFDs)
	}

	// Valid multi-plane sharing same FD + zero SyncFileFD:
	//   - SyncFileFD=0 normalized to -1 when passed to importer
	//   - FD 90 closed EXACTLY ONCE (deduplicated) and FD 0 (stdin) NEVER closed!
	closedFDs = nil
	img, err := cache.Present(3, 1, DMABufDesc{
		Width:      16,
		Height:     16,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: 0,
		Planes: []DMABufPlane{
			{FD: 90, Stride: 64, Offset: 0, Modifier: tiledMod},
			{FD: 90, Stride: 16, Offset: 1024, Modifier: tiledMod},
		},
	})
	if err != nil || img == nil {
		t.Fatalf("valid single-object multi-plane Present = (%v, %v)", img, err)
	}
	if imp.lastDesc.SyncFileFD != -1 {
		t.Fatalf("importer received SyncFileFD = %d, want -1", imp.lastDesc.SyncFileFD)
	}
	if !reflect.DeepEqual(closedFDs, []int{90}) {
		t.Fatalf("closedFDs = %v, want [90] (deduped, never closing FD 0)", closedFDs)
	}
}

func TestBufferCacheSynchronousReleaseInsideDeallocate(t *testing.T) {
	imp := newFakeDMABufImporter()
	var released []bufferKey
	cache := newBufferCache(imp, func(bufferID, gen uint64) {
		released = append(released, bufferKey{bufferID, gen})
	})
	// Simulate an importer whose Deallocate synchronously invokes onRelease.
	cache.deallocate = func(img *ggfx.Image) {
		if img != nil {
			img.Deallocate()
			imp.fireGPURelease(img)
		}
	}
	cache.closeFD = func(int) error { return nil }

	desc := DMABufDesc{
		Width:      8,
		Height:     8,
		FourCC:     DRMFormatARGB8888,
		SyncFileFD: -1,
		Planes:     []DMABufPlane{{FD: 10, Stride: 32}},
	}
	if _, err := cache.Present(1, 1, desc); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Present(2, 1, desc); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(released, []bufferKey{{1, 1}}) {
		t.Fatalf("released = %v, want [{1 1}]", released)
	}
	cache.Close()
	if !reflect.DeepEqual(released, []bufferKey{{1, 1}, {2, 1}}) {
		t.Fatalf("released after Close = %v, want [{1 1} {2 1}]", released)
	}
}

func TestRegisterDMABufImporter(t *testing.T) {
	prev := activeDMABufImporter()
	t.Cleanup(func() { RegisterDMABufImporter(prev) })

	imp := newFakeDMABufImporter()
	RegisterDMABufImporter(imp)
	if got := activeDMABufImporter(); got != imp {
		t.Fatalf("activeDMABufImporter = %v, want %v", got, imp)
	}
	RegisterDMABufImporter(nil)
	if got := activeDMABufImporter(); got != nil {
		t.Fatalf("activeDMABufImporter after clear = %v, want nil", got)
	}
}

func TestSHMFallbackWritePixelsPixelForPixel(t *testing.T) {
	if !runGPUTestIsolated(t) {
		return
	}
	startTestGPU(t)
	surf := newSHMSurface()
	defer surf.Close()

	// 4x2 ARGB8888 (little-endian BGRA) with padded stride = 24 bytes (> 4*4 = 16).
	const (
		w      = 4
		h      = 2
		stride = 24
	)
	src := make([]byte, stride*h)
	wantRGBA := make([]byte, w*h*4)
	for y := range h {
		for x := range w {
			r := byte(0x10 + x*0x30 + y*0x05)
			g := byte(0x20 + x*0x20 + y*0x10)
			b := byte(0x40 + x*0x10 + y*0x20)
			a := byte(0xff)
			// ARGB8888 little-endian memory order: B, G, R, A.
			so := y*stride + x*4
			src[so+0] = b
			src[so+1] = g
			src[so+2] = r
			src[so+3] = a

			do := (y*w + x) * 4
			wantRGBA[do+0] = r
			wantRGBA[do+1] = g
			wantRGBA[do+2] = b
			wantRGBA[do+3] = a
		}
		// Sentinel padding bytes that must be ignored.
		for p := w * 4; p < stride; p++ {
			src[y*stride+p] = 0xee
		}
	}

	img, err := surf.UploadBytes(w, h, stride, DRMFormatARGB8888, src)
	if err != nil {
		t.Fatalf("UploadBytes(ARGB8888): %v", err)
	}
	if img.Bounds().Dx() != w || img.Bounds().Dy() != h {
		t.Fatalf("bounds = %v, want %dx%d", img.Bounds(), w, h)
	}

	// Verify CPU snapshot matches pixel-for-pixel.
	snap := surf.SnapshotRGBA()
	if snap == nil || !bytes.Equal(snap.Pix, wantRGBA) {
		t.Fatalf("SnapshotRGBA mismatch:\ngot  %x\nwant %x", snap.Pix, wantRGBA)
	}

	// Verify GPU *ggfx.Image pixels via ReadPixels pixel-for-pixel when headless frame is active!
	if headless.Running() {
		got := make([]byte, w*h*4)
		img.ReadPixels(got)
		if !bytes.Equal(got, wantRGBA) {
			t.Fatalf("ggfx.Image.ReadPixels mismatch:\ngot  %x\nwant %x", got, wantRGBA)
		}
	}

	// Uploading same dimensions with XRGB8888 (zero alpha byte) must reuse *ggfx.Image
	// and force alpha=0xff.
	for y := range h {
		for x := range w {
			src[y*stride+x*4+3] = 0x00 // X channel ignored
		}
	}
	imgSame, err := surf.UploadBytes(w, h, stride, DRMFormatXRGB8888, src)
	if err != nil {
		t.Fatalf("UploadBytes(XRGB8888): %v", err)
	}
	if imgSame != img {
		t.Fatal("expected shmSurface to reuse *ggfx.Image for identical dimensions")
	}
	if headless.Running() {
		got := make([]byte, w*h*4)
		imgSame.ReadPixels(got)
		if !bytes.Equal(got, wantRGBA) {
			t.Fatalf("XRGB8888 ReadPixels mismatch:\ngot  %x\nwant %x", got, wantRGBA)
		}
	}

	// Uploading ABGR8888 at new dimensions must allocate a new *ggfx.Image and verify pixel-for-pixel.
	abgr := []byte{
		0xaa, 0xbb, 0xcc, 0xff, 0x11, 0x22, 0x33, 0xff,
		0x44, 0x55, 0x66, 0xff, 0x77, 0x88, 0x99, 0xff,
	}
	img2, err := surf.UploadBytes(2, 2, 8, DRMFormatABGR8888, abgr)
	if err != nil {
		t.Fatalf("UploadBytes(ABGR8888 resize): %v", err)
	}
	if img2 == img || img2.Bounds().Dx() != 2 || img2.Bounds().Dy() != 2 {
		t.Fatalf("expected new 2x2 image on resize, got %v", img2.Bounds())
	}
	if headless.Running() {
		got := make([]byte, 2*2*4)
		img2.ReadPixels(got)
		if !bytes.Equal(got, abgr) {
			t.Fatalf("ABGR8888 ReadPixels mismatch:\ngot  %x\nwant %x", got, abgr)
		}
	}
}

func TestBufferCacheConcurrentDuplicate(t *testing.T) {
	imp := newFakeDMABufImporter()
	released := 0
	c := newBufferCache(imp, func(uint64, uint64) { released++ })
	c.closeFD = func(int) error { return nil }
	c.deallocate = func(img *ggfx.Image) { img.Deallocate(); imp.fireGPURelease(img) }
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			_, err := c.Present(1, 1, DMABufDesc{Width: 8, Height: 8, FourCC: DRMFormatARGB8888, SyncFileFD: -1, Planes: []DMABufPlane{{FD: i + 10, Stride: 32}}})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if released != 0 || imp.importCalls != 1 {
		t.Fatal(released, imp.importCalls)
	}
	c.Close()
	if released != 1 {
		t.Fatal(released)
	}
}
